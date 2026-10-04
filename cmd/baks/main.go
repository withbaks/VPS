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
)

const version = "0.4.0-dev"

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
  deploy     Build & ship an app via the control plane + VPS agent
  rollback   Restore the previous healthy image for an app
  logs       Tail container logs via the control plane / agent
  domain     Attach a custom hostname stub to an app
  status     Show control plane + agent + TLS status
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

	appsResp, err := http.Get(apiBase() + "/v1/apps")
	if err != nil {
		return nil
	}
	defer appsResp.Body.Close()
	var appsBody struct {
		Apps []struct {
			Name          string   `json:"name"`
			Slug          string   `json:"slug"`
			Status        string   `json:"status"`
			URL           string   `json:"url"`
			CustomDomains []string `json:"customDomains"`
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
		for _, d := range a.CustomDomains {
			fmt.Printf("        custom: %s\n", d)
		}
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
	ref := "local"
	dir := "."
	port := 8080
	healthPath := "/health"
	envVars := map[string]string{}
	wait := true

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
		case "--health":
			i++
			if i >= len(args) {
				return fmt.Errorf("--health requires a value")
			}
			healthPath = args[i]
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
  baks deploy [--name <app>] [--dir <path>] [--ref <label>] [--port 8080]
              [--health /health] [--env KEY=VALUE] [--no-wait]

Creates/updates an app, uploads a source tarball to the control plane, and
waits for the VPS agent to build, run, and publish an HTTPS URL via Caddy
(local CA by default). Previous healthy images are retained for baks rollback.
`)
			return nil
		default:
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if appName == "" {
		appName = filepath.Base(absDir)
	}
	if _, err := os.Stat(filepath.Join(absDir, "Dockerfile")); err != nil {
		return fmt.Errorf("no Dockerfile in %s — add one before deploying", absDir)
	}

	fmt.Println("Cloud with Baks — deploy")
	fmt.Printf("  app:    %s\n", appName)
	fmt.Printf("  dir:    %s\n", absDir)
	fmt.Printf("  ref:    %s\n", ref)
	fmt.Printf("  port:   %d\n", port)
	fmt.Printf("  health: %s\n", healthPath)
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

	client := &http.Client{Timeout: 120 * time.Second}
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
			fmt.Print("Usage: baks logs --name <app> [--tail 100] [-f|--follow]\n")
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
