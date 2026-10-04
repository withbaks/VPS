package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/cloudwithbaks/baks/internal/manifest"
	"github.com/cloudwithbaks/baks/internal/store"
)

const version = "0.7.0-dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "version", "--version", "-v":
		fmt.Printf("baks %s\n", version)
	case "deploy":
		if err := runDeploy(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "rollback":
		if err := runRollback(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "logs":
		if err := runLogs(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "domain":
		if err := runDomain(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "addon", "addons":
		if err := runAddon(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "github":
		if err := runGitHub(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "status":
		if err := runStatus(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Print(`Cloud with Baks — personal PaaS CLI

Usage:
  baks <command>

Commands:
  version    Print CLI version
  deploy     Build & ship an app (local --dir, baks.toml multi-service, or GitHub)
  rollback   Restore the previous healthy image for an app
  logs       Tail container logs via the control plane / agent (--service for multi)
  domain     Attach a custom hostname stub to an app
  addon      Create / list / attach / destroy managed Postgres & Redis
  github     Connect GitHub (OAuth / PAT / fixture dev) and list repos
  status     Show control plane + agent + TLS + GitHub + addons status
  help       Show this help

Environment:
  BAKS_API_URL   Control plane base URL (default http://127.0.0.1:43122)
`)
}

func apiBase() string {
	return strings.TrimRight(envOr("BAKS_API_URL", "http://127.0.0.1:43122"), "/")
}

func runStatus() error {
	resp, err := http.Get(apiBase() + "/v1/status")
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w", apiBase(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out struct {
		Product       string `json:"product"`
		Phase         string `json:"phase"`
		ControlPlane  string `json:"controlPlane"`
		Store         string `json:"store"`
		Agent         string `json:"agent"`
		BaseDomain    string `json:"baseDomain"`
		ProxyPort     int    `json:"proxyPort"`
		TLSMode       string `json:"tlsMode"`
		TLSNote       string `json:"tlsNote"`
		ExampleAppURL string `json:"exampleAppURL"`
		Message       string `json:"message"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		fmt.Println(string(raw))
		return nil
	}
	fmt.Printf("Cloud with Baks — status\n")
	fmt.Printf("  control plane: %s\n", out.ControlPlane)
	fmt.Printf("  store:         %s\n", out.Store)
	fmt.Printf("  agent:         %s\n", out.Agent)
	fmt.Printf("  phase:         %s\n", out.Phase)
	fmt.Printf("  base domain:   %s\n", out.BaseDomain)
	fmt.Printf("  proxy port:    %d\n", out.ProxyPort)
	fmt.Printf("  tls mode:      %s\n", out.TLSMode)
	if out.ExampleAppURL != "" {
		fmt.Printf("  app URL form:  %s\n", out.ExampleAppURL)
	}
	if out.TLSNote != "" {
		fmt.Printf("  tls note:      %s\n", out.TLSNote)
	}
	if out.Message != "" {
		fmt.Printf("  message:       %s\n", out.Message)
	}

	ghResp, err := http.Get(apiBase() + "/v1/github/status")
	if err == nil {
		defer ghResp.Body.Close()
		var gh struct {
			Connected bool   `json:"connected"`
			Mode      string `json:"mode"`
			Login     string `json:"login"`
			Note      string `json:"note"`
		}
		if json.NewDecoder(ghResp.Body).Decode(&gh) == nil {
			if gh.Connected {
				fmt.Printf("  github:        connected (%s) @%s\n", gh.Mode, gh.Login)
			} else {
				fmt.Printf("  github:        not connected\n")
			}
		}
	}

	appsResp, err := http.Get(apiBase() + "/v1/apps")
	if err != nil {
		return nil
	}
	defer appsResp.Body.Close()
	var appsBody struct {
		Apps []struct {
			Name          string             `json:"name"`
			Slug          string             `json:"slug"`
			Status        string             `json:"status"`
			URL           string             `json:"url"`
			CustomDomains []string           `json:"customDomains"`
			GitHubRepo    string             `json:"githubRepo"`
			GitHubBranch  string             `json:"githubBranch"`
			Services      []store.AppService `json:"services"`
		} `json:"apps"`
	}
	if err := json.NewDecoder(appsResp.Body).Decode(&appsBody); err != nil {
		return nil
	}
	if len(appsBody.Apps) == 0 {
		return nil
	}
	fmt.Println("  apps:")
	for _, a := range appsBody.Apps {
		url := a.URL
		if url == "" {
			url = "(pending)"
		}
		fmt.Printf("    - %s [%s] %s\n", a.Slug, a.Status, url)
		if a.GitHubRepo != "" {
			fmt.Printf("        repo: %s@%s\n", a.GitHubRepo, a.GitHubBranch)
		}
		for _, d := range a.CustomDomains {
			fmt.Printf("        custom: %s\n", d)
		}
		for _, svc := range a.Services {
			vis := "private"
			if svc.Public {
				vis = "public"
			}
			svcURL := svc.URL
			if svcURL == "" && !svc.Public {
				svcURL = fmt.Sprintf("dns://%s:%d", svc.NetworkAlias, svc.Port)
			}
			fmt.Printf("        service: %s [%s/%s] %s\n", svc.Name, svc.Status, vis, svcURL)
		}
	}

	addonsResp, err := http.Get(apiBase() + "/v1/addons")
	if err != nil {
		return nil
	}
	defer addonsResp.Body.Close()
	var addonsBody struct {
		Addons []struct {
			Slug   string `json:"slug"`
			Type   string `json:"type"`
			Status string `json:"status"`
			EnvKey string `json:"envKey"`
		} `json:"addons"`
	}
	if err := json.NewDecoder(addonsResp.Body).Decode(&addonsBody); err != nil {
		return nil
	}
	if len(addonsBody.Addons) == 0 {
		fmt.Println("  addons:        none")
		return nil
	}
	fmt.Println("  addons:")
	for _, a := range addonsBody.Addons {
		fmt.Printf("    - %s (%s) [%s] → %s\n", a.Slug, a.Type, a.Status, a.EnvKey)
	}
	return nil
}

func runAddon(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: baks addon <create|list|destroy|attach|detach|creds> …")
	}
	switch args[0] {
	case "create":
		return runAddonCreate(args[1:])
	case "list", "ls":
		return runAddonList()
	case "destroy", "rm", "delete":
		return runAddonDestroy(args[1:])
	case "attach":
		return runAddonAttach(args[1:])
	case "detach":
		return runAddonDetach(args[1:])
	case "creds", "credentials", "reveal":
		return runAddonCreds(args[1:])
	case "help", "--help", "-h":
		fmt.Print(`Usage:
  baks addon create <postgres|redis> [--name <name>]
  baks addon list
  baks addon destroy <slug>
  baks addon attach --app <app> --addon <slug>
  baks addon detach --app <app> --addon <slug>
  baks addon creds <slug>

Managed Postgres/Redis sidecars run on the VPS (Docker network baks-net).
Attach to an app to inject DATABASE_URL or REDIS_URL on deploy/restart.
`)
		return nil
	default:
		return fmt.Errorf("unknown addon subcommand: %s", args[0])
	}
}

func runAddonCreate(args []string) error {
	typ := ""
	name := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--name", "-n":
			i++
			if i >= len(args) {
				return fmt.Errorf("--name requires a value")
			}
			name = args[i]
		case "--type", "-t":
			i++
			if i >= len(args) {
				return fmt.Errorf("--type requires a value")
			}
			typ = args[i]
		default:
			if !strings.HasPrefix(args[i], "-") && typ == "" {
				typ = args[i]
				continue
			}
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}
	if typ == "" {
		return fmt.Errorf("usage: baks addon create <postgres|redis> [--name <name>]")
	}
	if name == "" {
		name = typ
	}
	body, _ := json.Marshal(map[string]string{"name": name, "type": typ})
	req, err := http.NewRequest(http.MethodPost, apiBase()+"/v1/addons", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w", apiBase(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Addon map[string]any `json:"addon"`
		Note  string         `json:"note"`
	}
	_ = json.Unmarshal(raw, &out)
	slug, _ := out.Addon["slug"].(string)
	status, _ := out.Addon["status"].(string)
	envKey, _ := out.Addon["envKey"].(string)
	fmt.Printf("addon created: %s (%s) [%s]\n", slug, typ, status)
	if envKey != "" {
		fmt.Printf("  injects: %s\n", envKey)
	}
	if out.Note != "" {
		fmt.Printf("  note: %s\n", out.Note)
	}
	fmt.Printf("  wait:   baks addon list   # until status=running\n")
	return nil
}

func runAddonList() error {
	resp, err := http.Get(apiBase() + "/v1/addons")
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w", apiBase(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Addons []struct {
			Slug         string `json:"slug"`
			Type         string `json:"type"`
			Status       string `json:"status"`
			EnvKey       string `json:"envKey"`
			URLMasked    string `json:"urlMasked"`
			PasswordMask string `json:"passwordMask"`
			HostPort     int    `json:"hostPort"`
			Message      string `json:"message"`
		} `json:"addons"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		fmt.Println(string(raw))
		return nil
	}
	if len(out.Addons) == 0 {
		fmt.Println("No addons. Create one with: baks addon create postgres --name mydb")
		return nil
	}
	for _, a := range out.Addons {
		fmt.Printf("%-16s %-8s %-12s %s\n", a.Slug, a.Type, a.Status, a.EnvKey)
		if a.URLMasked != "" {
			fmt.Printf("  url: %s\n", a.URLMasked)
		}
		if a.HostPort > 0 {
			fmt.Printf("  host port: %d (127.0.0.1 only)\n", a.HostPort)
		}
		if a.Message != "" {
			fmt.Printf("  %s\n", a.Message)
		}
	}
	return nil
}

func runAddonDestroy(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: baks addon destroy <slug>")
	}
	slug := args[0]
	req, err := http.NewRequest(http.MethodDelete, apiBase()+"/v1/addons/"+slug, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	fmt.Printf("addon %s destroying\n", slug)
	return nil
}

func runAddonAttach(args []string) error {
	app, addon := "", ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--app", "-a", "--name", "-n":
			i++
			if i >= len(args) {
				return fmt.Errorf("%s requires a value", args[i-1])
			}
			app = args[i]
		case "--addon":
			i++
			if i >= len(args) {
				return fmt.Errorf("--addon requires a value")
			}
			addon = args[i]
		default:
			if !strings.HasPrefix(args[i], "-") {
				if app == "" {
					app = args[i]
				} else if addon == "" {
					addon = args[i]
				}
				continue
			}
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}
	if app == "" || addon == "" {
		return fmt.Errorf("usage: baks addon attach --app <app> --addon <slug>")
	}
	body, _ := json.Marshal(map[string]string{"addonId": addon})
	req, err := http.NewRequest(http.MethodPost, apiBase()+"/v1/apps/"+slugify(app)+"/addons", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var out struct {
		EnvKey string `json:"envKey"`
		Note   string `json:"note"`
	}
	_ = json.Unmarshal(raw, &out)
	fmt.Printf("attached %s → app %s (%s)\n", addon, slugify(app), out.EnvKey)
	if out.Note != "" {
		fmt.Printf("  %s\n", out.Note)
	}
	return nil
}

func runAddonDetach(args []string) error {
	app, addon := "", ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--app", "-a", "--name", "-n":
			i++
			if i >= len(args) {
				return fmt.Errorf("%s requires a value", args[i-1])
			}
			app = args[i]
		case "--addon":
			i++
			if i >= len(args) {
				return fmt.Errorf("--addon requires a value")
			}
			addon = args[i]
		default:
			if !strings.HasPrefix(args[i], "-") {
				if app == "" {
					app = args[i]
				} else if addon == "" {
					addon = args[i]
				}
				continue
			}
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}
	if app == "" || addon == "" {
		return fmt.Errorf("usage: baks addon detach --app <app> --addon <slug>")
	}
	req, err := http.NewRequest(http.MethodDelete, apiBase()+"/v1/apps/"+slugify(app)+"/addons/"+addon, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	fmt.Printf("detached %s from %s\n", addon, slugify(app))
	return nil
}

func runAddonCreds(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: baks addon creds <slug>")
	}
	resp, err := http.Get(apiBase() + "/v1/addons/" + args[0] + "/credentials")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Type     string `json:"type"`
		Username string `json:"username"`
		Password string `json:"password"`
		Database string `json:"database"`
		EnvKey   string `json:"envKey"`
		URL      string `json:"url"`
		HostPort int    `json:"hostPort"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		fmt.Println(string(raw))
		return nil
	}
	fmt.Printf("type:     %s\n", out.Type)
	if out.Username != "" {
		fmt.Printf("username: %s\n", out.Username)
	}
	fmt.Printf("password: %s\n", out.Password)
	if out.Database != "" {
		fmt.Printf("database: %s\n", out.Database)
	}
	fmt.Printf("env:      %s\n", out.EnvKey)
	fmt.Printf("url:      %s\n", out.URL)
	if out.HostPort > 0 {
		fmt.Printf("hostPort: %d\n", out.HostPort)
	}
	return nil
}

func runDomain(args []string) error {
	name := ""
	hostname := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--name", "-n":
			i++
			if i >= len(args) {
				return fmt.Errorf("--name requires a value")
			}
			name = args[i]
		case "--host", "--hostname", "-H":
			i++
			if i >= len(args) {
				return fmt.Errorf("--host requires a value")
			}
			hostname = args[i]
		case "add":
			// subcommand sugar: baks domain add --name hello --host app.example.com
		case "--help", "-h":
			fmt.Print(`Usage:
  baks domain --name <app> --host <hostname>

Attaches a custom hostname to an app. The agent adds a Caddy route.
With BAKS_TLS_MODE=internal (default), certs use Caddy's local CA — not public Let's Encrypt.
`)
			return nil
		default:
			if hostname == "" && !strings.HasPrefix(args[i], "-") && strings.Contains(args[i], ".") {
				hostname = args[i]
				continue
			}
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}
	if name == "" || hostname == "" {
		return fmt.Errorf("usage: baks domain --name <app> --host <hostname>")
	}
	body, _ := json.Marshal(map[string]string{"hostname": hostname})
	req, err := http.NewRequest(http.MethodPost, apiBase()+"/v1/apps/"+slugify(name)+"/domains", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w", apiBase(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var out struct {
		URL      string `json:"url"`
		Hostname string `json:"hostname"`
		Note     string `json:"note"`
	}
	_ = json.Unmarshal(raw, &out)
	fmt.Printf("Attached custom domain %s\n", out.Hostname)
	if out.URL != "" {
		fmt.Printf("URL: %s\n", out.URL)
	}
	if out.Note != "" {
		fmt.Println(out.Note)
	}
	return nil
}

func runDeploy(args []string) error {
	apiURL := apiBase()
	appName := ""
	ref := ""
	dir := ""
	repo := ""
	branch := ""
	port := 8080
	healthPath := "/health"
	envVars := map[string]string{}
	wait := true
	dirSet := false
	portSet := false
	healthSet := false

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--name", "-n":
			i++
			if i >= len(args) {
				return fmt.Errorf("--name requires a value")
			}
			appName = args[i]
		case "--ref", "-r":
			i++
			if i >= len(args) {
				return fmt.Errorf("--ref requires a value")
			}
			ref = args[i]
		case "--dir", "-d":
			i++
			if i >= len(args) {
				return fmt.Errorf("--dir requires a value")
			}
			dir = args[i]
			dirSet = true
		case "--repo":
			i++
			if i >= len(args) {
				return fmt.Errorf("--repo requires owner/name")
			}
			repo = args[i]
		case "--branch", "-b":
			i++
			if i >= len(args) {
				return fmt.Errorf("--branch requires a value")
			}
			branch = args[i]
		case "--port":
			i++
			if i >= len(args) {
				return fmt.Errorf("--port requires a value")
			}
			p, err := strconv.Atoi(args[i])
			if err != nil {
				return fmt.Errorf("invalid --port")
			}
			port = p
			portSet = true
		case "--health":
			i++
			if i >= len(args) {
				return fmt.Errorf("--health requires a value")
			}
			healthPath = args[i]
			healthSet = true
		case "--env", "-e":
			i++
			if i >= len(args) {
				return fmt.Errorf("--env requires KEY=VALUE")
			}
			k, v, ok := strings.Cut(args[i], "=")
			if !ok || k == "" {
				return fmt.Errorf("invalid --env %q (want KEY=VALUE)", args[i])
			}
			envVars[k] = v
		case "--no-wait":
			wait = false
		case "--help", "-h":
			fmt.Print(`Usage:
  baks deploy --name <app> --dir <path> [options]          # local upload
  baks deploy --name <app> --repo owner/name [--branch main]
  baks deploy --name <app>                                 # linked repo

Options:
  --ref <label|sha>   Commit / branch label recorded on the deploy
  --port 8080         Container listen port (primary service)
  --health /health    Health check path (primary service)
  --env KEY=VALUE     Env var (repeatable)
  --no-wait           Do not wait for the agent

Local --dir uploads a tarball. If the directory contains baks.toml or
baks.yaml, every [[services]] entry is built and wired on baks-net.
Repo deploys clone on the agent and use the same BuildKit → registry → Caddy path.
`)
			return nil
		default:
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}

	client := &http.Client{Timeout: 120 * time.Second}

	// Repo-backed deploy when --repo is set, or --dir omitted and app is linked / name given.
	useGit := repo != "" || !dirSet
	if useGit && repo == "" && appName != "" {
		// Prefer linked repo when app exists; otherwise fall back to local dir default.
		if app, ok := fetchApp(client, apiURL, slugify(appName)); ok && app.GitHubRepo != "" {
			repo = app.GitHubRepo
			if branch == "" {
				branch = app.GitHubBranch
			}
		} else if !dirSet {
			// No link and no --dir: try default "." when Dockerfile or baks manifest present.
			if _, err := os.Stat(filepath.Join(".", "Dockerfile")); err == nil || manifest.Find(".") != "" {
				useGit = false
				dir = "."
				dirSet = true
			} else {
				return fmt.Errorf("app %q has no linked repo — pass --repo owner/name, or --dir <path>", appName)
			}
		}
	}
	if useGit && repo == "" && appName == "" {
		useGit = false
		dir = "."
		dirSet = true
	}

	if useGit {
		if appName == "" {
			if parts := strings.Split(repo, "/"); len(parts) == 2 {
				appName = parts[1]
			} else {
				appName = "app"
			}
		}
		if branch == "" {
			branch = "main"
		}
		if ref == "" {
			ref = branch
		}
		fmt.Println("Cloud with Baks — deploy (GitHub)")
		fmt.Printf("  app:    %s\n", appName)
		fmt.Printf("  repo:   %s@%s\n", repo, branch)
		fmt.Printf("  ref:    %s\n", ref)
		fmt.Printf("  port:   %d\n", port)
		fmt.Printf("  health: %s\n", healthPath)
		fmt.Printf("  api:    %s\n", apiURL)
		fmt.Println()

		payload := map[string]any{
			"appName":    appName,
			"source":     "github",
			"repo":       repo,
			"branch":     branch,
			"ref":        ref,
			"port":       port,
			"healthPath": healthPath,
			"env":        envVars,
		}
		rawBody, _ := json.Marshal(payload)
		req, err := http.NewRequest(http.MethodPost, apiURL+"/v1/deploys", bytes.NewReader(rawBody))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("could not reach API at %s: %w\nIs the control plane running? (go run ./cmd/api)", apiURL, err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 300 {
			return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
		}
		var dep struct {
			ID      string `json:"id"`
			Status  string `json:"status"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(raw, &dep); err != nil {
			return fmt.Errorf("decode deploy response: %w", err)
		}
		fmt.Printf("Queued %s — %s\n", dep.ID, dep.Message)
		if !wait {
			return nil
		}
		return waitForDeploy(client, apiURL, dep.ID)
	}

	if dir == "" {
		dir = "."
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if appName == "" {
		appName = filepath.Base(absDir)
	}
	if ref == "" {
		ref = "local"
	}

	var services []store.AppService
	mf, err := manifest.LoadFromDir(absDir)
	if err != nil {
		return err
	}
	if mf != nil {
		if mf.Name != "" && (appName == "" || appName == filepath.Base(absDir)) {
			appName = mf.Name
		}
		services = servicesFromManifest(mf)
		if primary := store.PrimaryService(services); primary != nil {
			if !portSet {
				port = primary.Port
			}
			if !healthSet {
				healthPath = primary.HealthPath
			}
		}
	} else if _, err := os.Stat(filepath.Join(absDir, "Dockerfile")); err != nil {
		return fmt.Errorf("no Dockerfile or baks.toml/yaml in %s", absDir)
	}

	fmt.Println("Cloud with Baks — deploy")
	fmt.Printf("  app:    %s\n", appName)
	fmt.Printf("  dir:    %s\n", absDir)
	fmt.Printf("  ref:    %s\n", ref)
	fmt.Printf("  port:   %d\n", port)
	fmt.Printf("  health: %s\n", healthPath)
	if len(services) > 0 {
		fmt.Printf("  services (%d):\n", len(services))
		for _, svc := range services {
			vis := "private"
			if svc.Public {
				vis = "public"
			}
			fmt.Printf("    - %s  path=%s  port=%d  %s\n", svc.Name, svc.Path, svc.Port, vis)
		}
	}
	fmt.Printf("  api:    %s\n", apiURL)
	fmt.Println()

	tarPath, err := packSource(absDir)
	if err != nil {
		return err
	}
	defer os.Remove(tarPath)

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("appName", appName)
	_ = w.WriteField("ref", ref)
	_ = w.WriteField("port", strconv.Itoa(port))
	_ = w.WriteField("healthPath", healthPath)
	envJSON, _ := json.Marshal(envVars)
	_ = w.WriteField("env", string(envJSON))
	if len(services) > 0 {
		svcJSON, _ := json.Marshal(services)
		_ = w.WriteField("services", string(svcJSON))
	}
	part, err := w.CreateFormFile("source", filepath.Base(tarPath))
	if err != nil {
		return err
	}
	f, err := os.Open(tarPath)
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, f); err != nil {
		f.Close()
		return err
	}
	f.Close()
	if err := w.Close(); err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, apiURL+"/v1/deploys", &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w\nIs the control plane running? (go run ./cmd/api)", apiURL, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}

	var dep struct {
		ID      string `json:"id"`
		Status  string `json:"status"`
		Message string `json:"message"`
		URL     string `json:"url"`
	}
	if err := json.Unmarshal(raw, &dep); err != nil {
		return fmt.Errorf("decode deploy response: %w", err)
	}
	fmt.Printf("Queued %s — %s\n", dep.ID, dep.Message)

	if !wait {
		return nil
	}
	return waitForDeploy(client, apiURL, dep.ID)
}

func fetchApp(client *http.Client, apiURL, slug string) (struct {
	GitHubRepo   string `json:"githubRepo"`
	GitHubBranch string `json:"githubBranch"`
}, bool) {
	var out struct {
		GitHubRepo   string `json:"githubRepo"`
		GitHubBranch string `json:"githubBranch"`
	}
	resp, err := client.Get(apiURL + "/v1/apps/" + slug)
	if err != nil {
		return out, false
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return out, false
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, false
	}
	return out, true
}

func runGitHub(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: baks github <status|connect|disconnect|repos>")
	}
	apiURL := apiBase()
	client := &http.Client{Timeout: 60 * time.Second}
	switch args[0] {
	case "status":
		resp, err := client.Get(apiURL + "/v1/github/status")
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		fmt.Println(string(raw))
		return nil
	case "connect":
		mode := "dev"
		token := ""
		for i := 1; i < len(args); i++ {
			switch args[i] {
			case "--dev":
				mode = "dev"
			case "--token", "-t":
				i++
				if i >= len(args) {
					return fmt.Errorf("--token requires a value")
				}
				token = args[i]
				mode = "pat"
			case "--help", "-h":
				fmt.Print(`Usage:
  baks github connect --dev              # local fixture repo (examples/hello)
  baks github connect --token <ghp_…>    # personal access token
`)
				return nil
			default:
				return fmt.Errorf("unknown flag: %s", args[i])
			}
		}
		body, _ := json.Marshal(map[string]string{"mode": mode, "token": token})
		req, err := http.NewRequest(http.MethodPost, apiURL+"/v1/github/connect", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 300 {
			return fmt.Errorf("API %s: %s", resp.Status, strings.TrimSpace(string(raw)))
		}
		fmt.Println(string(raw))
		return nil
	case "disconnect":
		req, err := http.NewRequest(http.MethodDelete, apiURL+"/v1/github/connect", nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		fmt.Println(string(raw))
		return nil
	case "repos":
		resp, err := client.Get(apiURL + "/v1/github/repos")
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 300 {
			return fmt.Errorf("API %s: %s", resp.Status, strings.TrimSpace(string(raw)))
		}
		fmt.Println(string(raw))
		return nil
	case "help", "--help", "-h":
		fmt.Print(`Usage:
  baks github status
  baks github connect --dev
  baks github connect --token <ghp_…>
  baks github disconnect
  baks github repos
`)
		return nil
	default:
		return fmt.Errorf("unknown github subcommand: %s", args[0])
	}
}

func runRollback(args []string) error {
	name := ""
	wait := true
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--name", "-n":
			i++
			if i >= len(args) {
				return fmt.Errorf("--name requires a value")
			}
			name = args[i]
		case "--no-wait":
			wait = false
		case "--help", "-h":
			fmt.Print(`Usage:
  baks rollback --name <app> [--no-wait]

Restores the previous healthy image for an app (no rebuild).
`)
			return nil
		default:
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}
	if name == "" {
		return fmt.Errorf("--name is required")
	}

	apiURL := apiBase()
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest(http.MethodPost, apiURL+"/v1/apps/"+slugify(name)+"/rollback", nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w", apiURL, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}

	var out struct {
		Deploy struct {
			ID      string `json:"id"`
			Status  string `json:"status"`
			Message string `json:"message"`
			Image   string `json:"image"`
		} `json:"deploy"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return fmt.Errorf("decode rollback response: %w", err)
	}
	fmt.Println("Cloud with Baks — rollback")
	fmt.Printf("  app:   %s\n", name)
	fmt.Printf("  image: %s\n", out.Deploy.Image)
	fmt.Printf("Queued %s — %s\n", out.Deploy.ID, out.Deploy.Message)
	if !wait {
		return nil
	}
	return waitForDeploy(client, apiURL, out.Deploy.ID)
}

func waitForDeploy(client *http.Client, apiURL, id string) error {
	fmt.Println("Waiting for agent…")
	deadline := time.Now().Add(10 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		st, err := getDeploy(client, apiURL, id)
		if err != nil {
			fmt.Printf("  poll error: %v\n", err)
			continue
		}
		fmt.Printf("  [%s] %s\n", st.Status, st.Message)
		switch st.Status {
		case "running":
			fmt.Println()
			fmt.Printf("Live: %s\n", st.URL)
			return nil
		case "failed":
			return fmt.Errorf("deploy failed: %s", st.Message)
		}
	}
	return fmt.Errorf("timed out waiting for deploy %s", id)
}

func getDeploy(client *http.Client, apiURL, id string) (*struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message"`
	URL     string `json:"url"`
}, error) {
	resp, err := client.Get(apiURL + "/v1/deploys/" + id)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%s: %s", resp.Status, string(raw))
	}
	var st struct {
		ID      string `json:"id"`
		Status  string `json:"status"`
		Message string `json:"message"`
		URL     string `json:"url"`
	}
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

func packSource(dir string) (string, error) {
	tmp, err := os.CreateTemp("", "baks-src-*.tar.gz")
	if err != nil {
		return "", err
	}
	path := tmp.Name()
	tmp.Close()

	cmd := exec.Command("tar", "-czf", path,
		"--exclude=.git",
		"--exclude=node_modules",
		"--exclude=.next",
		"--exclude=bin",
		"-C", dir,
		".",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		os.Remove(path)
		return "", fmt.Errorf("tar: %w: %s", err, string(out))
	}
	return path, nil
}

func runLogs(args []string) error {
	name := ""
	service := ""
	tail := 100
	follow := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--name", "-n":
			i++
			if i >= len(args) {
				return fmt.Errorf("--name requires a value")
			}
			name = args[i]
		case "--service", "-s":
			i++
			if i >= len(args) {
				return fmt.Errorf("--service requires a value")
			}
			service = args[i]
		case "--tail":
			i++
			if i >= len(args) {
				return fmt.Errorf("--tail requires a value")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return err
			}
			tail = n
		case "-f", "--follow":
			follow = true
		case "--help", "-h":
			fmt.Print("Usage: baks logs --name <app> [--service <name>] [--tail 100] [-f|--follow]\n")
			return nil
		default:
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}
	if name == "" {
		return fmt.Errorf("--name is required")
	}

	apiURL := apiBase()
	q := fmt.Sprintf("?tail=%d", tail)
	if follow {
		q += "&follow=1"
	}
	if service != "" {
		q += "&service=" + service
	}
	client := &http.Client{Timeout: 0}
	if !follow {
		client.Timeout = 30 * time.Second
	}
	resp, err := client.Get(apiURL + "/v1/apps/" + slugify(name) + "/logs" + q)
	if err != nil {
		return fmt.Errorf("could not reach API: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(resp.Body)
		// Fallback: if agent path fails with JSON, surface it.
		return fmt.Errorf("API %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	ct := resp.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		raw, _ := io.ReadAll(resp.Body)
		var parsed struct {
			Lines []string `json:"lines"`
			Hint  string   `json:"hint"`
			Error string   `json:"error"`
		}
		if err := json.Unmarshal(raw, &parsed); err == nil {
			if parsed.Error != "" {
				return fmt.Errorf("%s", parsed.Error)
			}
			for _, line := range parsed.Lines {
				fmt.Println(line)
			}
			if len(parsed.Lines) == 0 && parsed.Hint != "" {
				fmt.Fprintln(os.Stderr, parsed.Hint)
			}
			return nil
		}
		fmt.Print(string(raw))
		return nil
	}
	_, err = io.Copy(os.Stdout, resp.Body)
	return err
}

func servicesFromManifest(mf *manifest.Manifest) []store.AppService {
	if mf == nil {
		return nil
	}
	out := make([]store.AppService, 0, len(mf.Services))
	for _, svc := range mf.Services {
		out = append(out, store.AppService{
			Name:       svc.Name,
			Path:       svc.Path,
			Dockerfile: svc.Dockerfile,
			Port:       svc.Port,
			Public:     svc.IsPublic(),
			Primary:    svc.Primary,
			HealthPath: svc.Health,
		})
	}
	return out
}

func slugify(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	prev := false
	for _, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			prev = false
			continue
		}
		if !prev {
			b.WriteByte('-')
			prev = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return "app"
	}
	return s
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
