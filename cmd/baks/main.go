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

const version = "0.14.0-dev"

func main() {
	installAuthTransport()
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "version", "--version", "-v":
		fmt.Printf("baks %s\n", version)
	case "login":
		if err := runLogin(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "logout":
		if err := runLogout(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "whoami":
		if err := runWhoami(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "team", "teams":
		if err := runTeam(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "deploy":
		if err := runDeploy(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "preview", "previews":
		if err := runPreview(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "policy":
		if err := runPolicy(os.Args[2:]); err != nil {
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
	case "model", "models":
		if err := runModel(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "secret", "secrets":
		if err := runSecret(os.Args[2:]); err != nil {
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
	case "doctor":
		if err := runDoctor(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "init", "bootstrap":
		if err := runInit(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "metrics", "metric":
		if err := runMetrics(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	case "scale":
		if err := runScale(os.Args[2:]); err != nil {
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
  doctor     Check Docker, Compose, ports, Postgres, API/agent, TLS (fresh box)
  init       Bootstrap Postgres + build/run API & agent (alias: bootstrap)
  login      Dev email login or API token → store in ~/.config/baks/config.json
  logout     Clear stored API token
  whoami     Show current user + team
  team       List / switch / create teams; invite members
  deploy     Build & ship an app (local --dir, baks.toml multi-service, or GitHub)
  preview    List / destroy ephemeral preview deploys (or deploy --preview)
  policy     Show or set CI/CD deploy policy (prod branches vs preview)
  rollback   Restore the previous healthy image for an app
  logs       Tail container logs via the control plane / agent (--service for multi)
  domain     Attach a custom hostname stub to an app
  addon      Create / list / attach / destroy managed Postgres & Redis
  model      Create / list / stop / attach OSS model services (MODEL_URL)
  secret     Set / list / unset / reveal encrypted app secrets
  metrics    Show CPU / memory / restart metrics for an app (or all)
  scale      Set replica count for an app (single-host horizontal scale)
  github     Connect GitHub (OAuth / PAT / fixture dev) and list repos
  status     Show control plane + agent + TLS + GitHub + addons + models + metrics + previews + scaling + teams
  help       Show this help

Environment:
  BAKS_API_URL     Control plane base URL (default http://127.0.0.1:43122)
  BAKS_API_TOKEN   API token (overrides config file)
  BAKS_TEAM        Team slug/id for X-Baks-Team (overrides config)

Fresh VPS / laptop:
  scripts/install.sh   # or: make bootstrap
  baks doctor
  baks login && baks deploy --dir examples/hello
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
		ProxyPort          int    `json:"proxyPort"`
		HTTPPort           int    `json:"httpPort"`
		TLSMode            string `json:"tlsMode"`
		TLSNote            string `json:"tlsNote"`
		ExampleAppURL      string `json:"exampleAppURL"`
		ExampleAppHTTPURL  string `json:"exampleAppHTTPURL"`
		Message            string `json:"message"`
		Secrets       struct {
			Configured bool   `json:"configured"`
			Cipher     string `json:"cipher"`
			KeySource  string `json:"keySource"`
		} `json:"secrets"`
		Metrics struct {
			Collecting    bool   `json:"collecting"`
			RecentSamples int    `json:"recentSamples"`
			IntervalHint  string `json:"intervalHint"`
			NewestAt      string `json:"newestAt"`
		} `json:"metrics"`
		Previews struct {
			ProductionBranches     []string `json:"productionBranches"`
			PreviewPullRequests    bool     `json:"previewPullRequests"`
			PreviewNonProdBranches bool     `json:"previewNonProdBranches"`
			PreviewTTLHours        int      `json:"previewTTLHours"`
			ActivePreviews         int      `json:"activePreviews"`
		} `json:"previews"`
		Scaling struct {
			SingleHost    bool   `json:"singleHost"`
			MaxReplicas   int    `json:"maxReplicas"`
			TotalReplicas int    `json:"totalReplicas"`
			ScaledApps    int    `json:"scaledApps"`
			MultiNode     bool   `json:"multiNode"`
			Note          string `json:"note"`
		} `json:"scaling"`
		Models struct {
			Count   int  `json:"count"`
			Running int  `json:"running"`
			Demo    bool `json:"demo"`
		} `json:"models"`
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
	if out.HTTPPort > 0 {
		fmt.Printf("  http port:     %d\n", out.HTTPPort)
	}
	fmt.Printf("  tls mode:      %s\n", out.TLSMode)
	if out.Secrets.Configured {
		fmt.Printf("  secrets:       %s (key=%s)\n", out.Secrets.Cipher, out.Secrets.KeySource)
	} else {
		fmt.Printf("  secrets:       not configured\n")
	}
	if out.Metrics.Collecting {
		fmt.Printf("  metrics:       collecting (%d samples / %s)\n", out.Metrics.RecentSamples, out.Metrics.IntervalHint)
	} else {
		fmt.Printf("  metrics:       waiting for agent samples\n")
	}
	if len(out.Previews.ProductionBranches) > 0 {
		fmt.Printf("  policy:        prod=%v · PR previews=%v · ttl=%dh · active=%d\n",
			out.Previews.ProductionBranches, out.Previews.PreviewPullRequests,
			out.Previews.PreviewTTLHours, out.Previews.ActivePreviews)
	}
	if out.Scaling.MaxReplicas > 0 {
		fmt.Printf("  scaling:       single-host · %d replica(s) across apps · max %d/app\n",
			out.Scaling.TotalReplicas, out.Scaling.MaxReplicas)
	}
	fmt.Printf("  models:        %d/%d running (demo stub)\n", out.Models.Running, out.Models.Count)
	if out.ExampleAppHTTPURL != "" {
		fmt.Printf("  app HTTP form: %s\n", out.ExampleAppHTTPURL)
	}
	if out.ExampleAppURL != "" {
		fmt.Printf("  app HTTPS:     %s\n", out.ExampleAppURL)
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
			Replicas      int                `json:"replicas"`
			ReplicaPorts  []int              `json:"replicaPorts"`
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
		reps := a.Replicas
		if reps < 1 {
			reps = 1
		}
		fmt.Printf("    - %s [%s] ×%d %s\n", a.Slug, a.Status, reps, url)
		if len(a.ReplicaPorts) > 1 {
			fmt.Printf("        upstreams: %v\n", a.ReplicaPorts)
		}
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
			svcReps := svc.Replicas
			if svcReps < 1 {
				svcReps = 1
			}
			fmt.Printf("        service: %s ×%d [%s/%s] %s\n", svc.Name, svcReps, svc.Status, vis, svcURL)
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
	} else {
		fmt.Println("  addons:")
		for _, a := range addonsBody.Addons {
			fmt.Printf("    - %s (%s) [%s] → %s\n", a.Slug, a.Type, a.Status, a.EnvKey)
		}
	}

	modelsResp, err := http.Get(apiBase() + "/v1/models")
	if err != nil {
		return nil
	}
	defer modelsResp.Body.Close()
	var modelsBody struct {
		Models []struct {
			Slug            string `json:"slug"`
			Status          string `json:"status"`
			EnvKey          string `json:"envKey"`
			EndpointPublic  string `json:"endpointPublic"`
			EndpointInternal string `json:"endpointInternal"`
		} `json:"models"`
	}
	if err := json.NewDecoder(modelsResp.Body).Decode(&modelsBody); err != nil {
		return nil
	}
	if len(modelsBody.Models) == 0 {
		fmt.Println("  models:        none")
		return nil
	}
	fmt.Println("  model services:")
	for _, m := range modelsBody.Models {
		ep := m.EndpointPublic
		if ep == "" {
			ep = m.EndpointInternal
		}
		fmt.Printf("    - %s [%s] → %s · %s\n", m.Slug, m.Status, m.EnvKey, ep)
	}
	return nil
}

func runScale(args []string) error {
	app := ""
	replicas := 0
	service := ""
	noWait := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--replicas", "-r":
			if i+1 >= len(args) {
				return fmt.Errorf("%s requires a value", args[i])
			}
			n, err := strconv.Atoi(args[i+1])
			if err != nil {
				return fmt.Errorf("invalid --replicas")
			}
			replicas = n
			i++
		case "--app", "--name", "-n", "-a":
			if i+1 >= len(args) {
				return fmt.Errorf("%s requires a value", args[i])
			}
			app = args[i+1]
			i++
		case "--service", "-s":
			if i+1 >= len(args) {
				return fmt.Errorf("%s requires a value", args[i])
			}
			service = args[i+1]
			i++
		case "--no-wait":
			noWait = true
		case "--help", "-h":
			fmt.Print(`Usage:
  baks scale <app> --replicas N [--service <name>] [--no-wait]

Scale a running app to N container replicas on this host.
Caddy load-balances public traffic across replica upstreams.
For multi-service apps, pass --service to target one process
(defaults to the primary/public service).

Examples:
  baks scale hello --replicas 3
  baks scale shop --replicas 2 --service api
`)
			return nil
		default:
			if strings.HasPrefix(args[i], "-") {
				return fmt.Errorf("unknown flag %s", args[i])
			}
			if app == "" {
				app = args[i]
			} else if replicas == 0 {
				n, err := strconv.Atoi(args[i])
				if err != nil {
					return fmt.Errorf("unexpected argument %s", args[i])
				}
				replicas = n
			}
		}
	}
	if app == "" {
		return fmt.Errorf("app name required")
	}
	if replicas < 1 {
		return fmt.Errorf("--replicas N required (N >= 1)")
	}

	body := map[string]any{"replicas": replicas}
	if service != "" {
		body["service"] = service
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := http.Post(apiBase()+"/v1/apps/"+app+"/scale", "application/json", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	payload, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("scale failed: %s", strings.TrimSpace(string(payload)))
	}
	var out struct {
		Deploy struct {
			ID      string `json:"id"`
			Status  string `json:"status"`
			Message string `json:"message"`
			URL     string `json:"url"`
		} `json:"deploy"`
		App struct {
			Slug         string `json:"slug"`
			Replicas     int    `json:"replicas"`
			ReplicaPorts []int  `json:"replicaPorts"`
			URL          string `json:"url"`
		} `json:"app"`
		Note string `json:"note"`
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		fmt.Println(string(payload))
		return nil
	}
	fmt.Printf("scale queued for %s → %d replica(s)\n", out.App.Slug, replicas)
	if service != "" {
		fmt.Printf("  service: %s\n", service)
	}
	fmt.Printf("  deploy:  %s\n", out.Deploy.ID)
	if out.Note != "" {
		fmt.Printf("  note:    %s\n", out.Note)
	}
	if noWait {
		return nil
	}
	client := &http.Client{Timeout: 60 * time.Second}
	return waitForDeploy(client, apiBase(), out.Deploy.ID)
}

func runMetrics(args []string) error {
	app := ""
	limit := 12
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--app", "--name", "-n", "-a":
			if i+1 >= len(args) {
				return fmt.Errorf("%s requires a value", args[i])
			}
			app = args[i+1]
			i++
		case "--limit", "-l":
			if i+1 >= len(args) {
				return fmt.Errorf("%s requires a value", args[i])
			}
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n <= 0 {
				return fmt.Errorf("invalid --limit")
			}
			limit = n
			i++
		case "--help", "-h":
			fmt.Print(`Usage:
  baks metrics [--app <slug>] [--limit N]

Show current CPU, memory, and restart counts (plus a short history)
collected by the VPS agent from Docker stats.
`)
			return nil
		default:
			if strings.HasPrefix(args[i], "-") {
				return fmt.Errorf("unknown flag %s", args[i])
			}
			if app == "" {
				app = args[i]
			}
		}
	}

	path := "/v1/metrics"
	if app != "" {
		path = fmt.Sprintf("/v1/apps/%s/metrics?limit=%d", urlPathEscape(app), limit)
	} else {
		path = fmt.Sprintf("/v1/metrics?limit=%d", limit)
	}
	resp, err := http.Get(apiBase() + path)
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w", apiBase(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("metrics failed: %s", strings.TrimSpace(string(raw)))
	}

	if app != "" {
		var body struct {
			App    string `json:"app"`
			Series []struct {
				Service   string `json:"service"`
				Container string `json:"container"`
				Current   *struct {
					CPUPercent    float64 `json:"cpuPercent"`
					MemUsageBytes int64   `json:"memUsageBytes"`
					MemLimitBytes int64   `json:"memLimitBytes"`
					MemPercent    float64 `json:"memPercent"`
					RestartCount  int     `json:"restartCount"`
					CollectedAt   string  `json:"collectedAt"`
				} `json:"current"`
				History []struct {
					CPUPercent   float64 `json:"cpuPercent"`
					MemPercent   float64 `json:"memPercent"`
					RestartCount int     `json:"restartCount"`
				} `json:"history"`
				SampleCount int `json:"sampleCount"`
			} `json:"series"`
			Note string `json:"note"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			fmt.Println(string(raw))
			return nil
		}
		fmt.Printf("Cloud with Baks — metrics for %s\n", body.App)
		if len(body.Series) == 0 {
			fmt.Println("  (no samples yet — is the agent running and the app deployed?)")
			return nil
		}
		for _, s := range body.Series {
			label := s.Container
			if s.Service != "" {
				label = s.Service + " (" + s.Container + ")"
			}
			fmt.Printf("  %s\n", label)
			if s.Current == nil {
				fmt.Println("    current: (waiting for first sample)")
				continue
			}
			fmt.Printf("    cpu:      %.2f%%\n", s.Current.CPUPercent)
			fmt.Printf("    memory:   %s / %s (%.1f%%)\n",
				formatBytes(s.Current.MemUsageBytes),
				formatBytes(s.Current.MemLimitBytes),
				s.Current.MemPercent,
			)
			fmt.Printf("    restarts: %d\n", s.Current.RestartCount)
			fmt.Printf("    samples:  %d\n", s.SampleCount)
			if len(s.History) > 1 {
				fmt.Print("    cpu hist: ")
				start := 0
				if len(s.History) > limit {
					start = len(s.History) - limit
				}
				for i, h := range s.History[start:] {
					if i > 0 {
						fmt.Print(" ")
					}
					fmt.Printf("%.1f", h.CPUPercent)
				}
				fmt.Println("%")
			}
		}
		return nil
	}

	var body struct {
		Apps []struct {
			App struct {
				Slug   string `json:"slug"`
				Status string `json:"status"`
			} `json:"app"`
			Series []struct {
				Service  string `json:"service"`
				Current  *struct {
					CPUPercent   float64 `json:"cpuPercent"`
					MemPercent   float64 `json:"memPercent"`
					RestartCount int     `json:"restartCount"`
				} `json:"current"`
			} `json:"series"`
		} `json:"apps"`
		Metrics struct {
			Collecting bool `json:"collecting"`
		} `json:"metrics"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		fmt.Println(string(raw))
		return nil
	}
	fmt.Println("Cloud with Baks — metrics")
	if !body.Metrics.Collecting {
		fmt.Println("  collector: idle (start agent + deploy an app)")
	} else {
		fmt.Println("  collector: active")
	}
	if len(body.Apps) == 0 {
		fmt.Println("  (no apps)")
		return nil
	}
	for _, a := range body.Apps {
		fmt.Printf("  %s [%s]\n", a.App.Slug, a.App.Status)
		if len(a.Series) == 0 {
			fmt.Println("    (no samples)")
			continue
		}
		for _, s := range a.Series {
			prefix := "    "
			if s.Service != "" {
				prefix = "    " + s.Service + ": "
			}
			if s.Current == nil {
				fmt.Printf("%s(waiting)\n", prefix)
				continue
			}
			fmt.Printf("%scpu %.2f%%  mem %.1f%%  restarts %d\n",
				prefix, s.Current.CPUPercent, s.Current.MemPercent, s.Current.RestartCount)
		}
	}
	return nil
}

func formatBytes(n int64) string {
	if n <= 0 {
		return "0B"
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%dB", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f%ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

func urlPathEscape(s string) string {
	return strings.ReplaceAll(s, " ", "%20")
}

func runSecret(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: baks secret <set|list|unset|reveal> …")
	}
	switch args[0] {
	case "set":
		return runSecretSet(args[1:])
	case "list", "ls":
		return runSecretList(args[1:])
	case "unset", "rm", "delete":
		return runSecretUnset(args[1:])
	case "reveal", "get":
		return runSecretReveal(args[1:])
	case "help", "--help", "-h":
		fmt.Print(`Usage:
  baks secret set --app <app> KEY=VALUE [--no-restart]
  baks secret list --app <app>
  baks secret unset --app <app> KEY [--no-restart]
  baks secret reveal --app <app> KEY

Secrets are AES-256-GCM encrypted in the control-plane DB (never plaintext).
List masks values. Reveal is audited. Values inject into containers on deploy/restart.
Plain --env on deploy stays separate; addon DATABASE_URL / REDIS_URL still win on conflict.
`)
		return nil
	default:
		return fmt.Errorf("unknown secret subcommand: %s", args[0])
	}
}

func parseSecretAppArgs(args []string) (app string, rest []string, noRestart bool, err error) {
	rest = []string{}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--app", "-a", "--name", "-n":
			i++
			if i >= len(args) {
				return "", nil, false, fmt.Errorf("%s requires a value", args[i-1])
			}
			app = args[i]
		case "--no-restart":
			noRestart = true
		default:
			rest = append(rest, args[i])
		}
	}
	return app, rest, noRestart, nil
}

func runSecretSet(args []string) error {
	app, rest, noRestart, err := parseSecretAppArgs(args)
	if err != nil {
		return err
	}
	if app == "" || len(rest) == 0 {
		return fmt.Errorf("usage: baks secret set --app <app> KEY=VALUE")
	}
	pair := rest[0]
	eq := strings.IndexByte(pair, '=')
	if eq <= 0 {
		return fmt.Errorf("expected KEY=VALUE, got %q", pair)
	}
	key, value := pair[:eq], pair[eq+1:]
	body := map[string]any{"key": key, "value": value}
	if noRestart {
		body["restart"] = false
	}
	rawBody, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, apiBase()+"/v1/apps/"+slugify(app)+"/secrets", bytes.NewReader(rawBody))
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
		Secret map[string]any `json:"secret"`
		Note   string         `json:"note"`
	}
	_ = json.Unmarshal(raw, &out)
	mask, _ := out.Secret["valueMask"].(string)
	fmt.Printf("secret set: %s=%s (encrypted at rest)\n", key, mask)
	if out.Note != "" {
		fmt.Printf("  %s\n", out.Note)
	}
	return nil
}

func runSecretList(args []string) error {
	app, _, _, err := parseSecretAppArgs(args)
	if err != nil {
		return err
	}
	if app == "" {
		return fmt.Errorf("usage: baks secret list --app <app>")
	}
	resp, err := http.Get(apiBase() + "/v1/apps/" + slugify(app) + "/secrets")
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w", apiBase(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Secrets []struct {
			Key       string `json:"key"`
			ValueMask string `json:"valueMask"`
			UpdatedAt string `json:"updatedAt"`
		} `json:"secrets"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		fmt.Println(string(raw))
		return nil
	}
	if len(out.Secrets) == 0 {
		fmt.Printf("No secrets for %s. Set one with: baks secret set --app %s KEY=VALUE\n", slugify(app), slugify(app))
		return nil
	}
	for _, sec := range out.Secrets {
		fmt.Printf("%-24s %s\n", sec.Key, sec.ValueMask)
	}
	return nil
}

func runSecretUnset(args []string) error {
	app, rest, noRestart, err := parseSecretAppArgs(args)
	if err != nil {
		return err
	}
	if app == "" || len(rest) == 0 {
		return fmt.Errorf("usage: baks secret unset --app <app> KEY")
	}
	key := rest[0]
	url := apiBase() + "/v1/apps/" + slugify(app) + "/secrets/" + key
	if noRestart {
		url += "?restart=false"
	}
	req, err := http.NewRequest(http.MethodDelete, url, nil)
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
	fmt.Printf("secret unset: %s\n", key)
	return nil
}

func runSecretReveal(args []string) error {
	app, rest, _, err := parseSecretAppArgs(args)
	if err != nil {
		return err
	}
	if app == "" || len(rest) == 0 {
		return fmt.Errorf("usage: baks secret reveal --app <app> KEY")
	}
	key := rest[0]
	req, err := http.NewRequest(http.MethodGet, apiBase()+"/v1/apps/"+slugify(app)+"/secrets/"+key, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Baks-Actor", "cli")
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
		Key   string `json:"key"`
		Value string `json:"value"`
		Note  string `json:"note"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		fmt.Println(string(raw))
		return nil
	}
	fmt.Printf("%s=%s\n", out.Key, out.Value)
	if out.Note != "" {
		fmt.Printf("  (%s)\n", out.Note)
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
  baks addon create <postgres|redis|model> [--name <name>]
  baks addon list
  baks addon destroy <slug>
  baks addon attach --app <app> --addon <slug>
  baks addon detach --app <app> --addon <slug>
  baks addon creds <slug>

Managed Postgres/Redis/model sidecars run on the VPS (Docker network baks-net).
Attach to an app to inject DATABASE_URL, REDIS_URL, or MODEL_URL on deploy/restart.
Prefer "baks model" for first-class model hosting commands.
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
		return fmt.Errorf("usage: baks addon create <postgres|redis|model> [--name <name>]")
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

func runModel(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: baks model <create|list|stop|attach|detach|url> …")
	}
	switch args[0] {
	case "create":
		return runModelCreate(args[1:])
	case "list", "ls":
		return runModelList()
	case "stop", "destroy", "rm", "delete":
		return runModelStop(args[1:])
	case "attach":
		return runModelAttach(args[1:])
	case "detach":
		return runModelDetach(args[1:])
	case "url", "endpoint", "creds", "info":
		return runModelURL(args[1:])
	case "help", "--help", "-h":
		fmt.Print(`Usage:
  baks model create [--name <name>]
  baks model list
  baks model stop <slug>
  baks model attach --app <app> --model <slug>
  baks model detach --app <app> --model <slug>
  baks model url <slug>

Runs an OpenAI-compatible inference service on the VPS (demo stub by default —
CPU-friendly, no large weights). Attach to inject MODEL_URL into apps.
Public URL: https://model-<slug>.<base-domain>:<proxy-port>
`)
		return nil
	default:
		return fmt.Errorf("unknown model subcommand: %s", args[0])
	}
}

func runModelCreate(args []string) error {
	name := "model"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--name", "-n":
			i++
			if i >= len(args) {
				return fmt.Errorf("--name requires a value")
			}
			name = args[i]
		default:
			if !strings.HasPrefix(args[i], "-") {
				name = args[i]
				continue
			}
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}
	body, _ := json.Marshal(map[string]string{"name": name})
	req, err := http.NewRequest(http.MethodPost, apiBase()+"/v1/models", bytes.NewReader(body))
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
		Model map[string]any `json:"model"`
		Note  string         `json:"note"`
	}
	_ = json.Unmarshal(raw, &out)
	slug, _ := out.Model["slug"].(string)
	status, _ := out.Model["status"].(string)
	pub, _ := out.Model["endpointPublic"].(string)
	fmt.Printf("model created: %s [%s]\n", slug, status)
	fmt.Printf("  injects: MODEL_URL\n")
	if pub != "" {
		fmt.Printf("  public:  %s\n", pub)
	}
	if out.Note != "" {
		fmt.Printf("  note: %s\n", out.Note)
	}
	return nil
}

func runModelList() error {
	resp, err := http.Get(apiBase() + "/v1/models")
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w", apiBase(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Models []struct {
			Slug             string `json:"slug"`
			Name             string `json:"name"`
			Status           string `json:"status"`
			Image            string `json:"image"`
			EndpointPublic   string `json:"endpointPublic"`
			EndpointInternal string `json:"endpointInternal"`
			EndpointHost     string `json:"endpointHost"`
			Message          string `json:"message"`
		} `json:"models"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		fmt.Println(string(raw))
		return nil
	}
	if len(out.Models) == 0 {
		fmt.Println("No models. Create one with: baks model create --name demo")
		return nil
	}
	for _, m := range out.Models {
		fmt.Printf("%-16s %-12s %-22s %s\n", m.Slug, m.Status, m.Image, m.EndpointPublic)
		if m.EndpointInternal != "" {
			fmt.Printf("  internal: %s\n", m.EndpointInternal)
		}
		if m.EndpointHost != "" {
			fmt.Printf("  host:     %s\n", m.EndpointHost)
		}
		if m.Message != "" {
			fmt.Printf("  %s\n", m.Message)
		}
	}
	return nil
}

func runModelStop(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: baks model stop <slug>")
	}
	slug := args[0]
	req, err := http.NewRequest(http.MethodDelete, apiBase()+"/v1/models/"+slug, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w", apiBase(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	fmt.Printf("model stopping: %s\n", slug)
	return nil
}

func runModelAttach(args []string) error {
	app := ""
	model := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--app", "-a":
			i++
			if i >= len(args) {
				return fmt.Errorf("--app requires a value")
			}
			app = args[i]
		case "--model", "-m":
			i++
			if i >= len(args) {
				return fmt.Errorf("--model requires a value")
			}
			model = args[i]
		default:
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}
	if app == "" || model == "" {
		return fmt.Errorf("usage: baks model attach --app <app> --model <slug>")
	}
	body, _ := json.Marshal(map[string]string{"modelId": model})
	req, err := http.NewRequest(http.MethodPost, apiBase()+"/v1/apps/"+slugify(app)+"/models", bytes.NewReader(body))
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
		EnvKey string `json:"envKey"`
		Note   string `json:"note"`
	}
	_ = json.Unmarshal(raw, &out)
	fmt.Printf("attached model %s → app %s (%s)\n", model, app, out.EnvKey)
	if out.Note != "" {
		fmt.Printf("  %s\n", out.Note)
	}
	return nil
}

func runModelDetach(args []string) error {
	app := ""
	model := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--app", "-a":
			i++
			if i >= len(args) {
				return fmt.Errorf("--app requires a value")
			}
			app = args[i]
		case "--model", "-m":
			i++
			if i >= len(args) {
				return fmt.Errorf("--model requires a value")
			}
			model = args[i]
		default:
			return fmt.Errorf("unknown flag: %s", args[i])
		}
	}
	if app == "" || model == "" {
		return fmt.Errorf("usage: baks model detach --app <app> --model <slug>")
	}
	req, err := http.NewRequest(http.MethodDelete, apiBase()+"/v1/apps/"+slugify(app)+"/models/"+model, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w", apiBase(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	fmt.Printf("detached model %s from app %s\n", model, app)
	return nil
}

func runModelURL(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: baks model url <slug>")
	}
	resp, err := http.Get(apiBase() + "/v1/models/" + args[0])
	if err != nil {
		return fmt.Errorf("could not reach API at %s: %w", apiBase(), err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("API returned %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		fmt.Println(string(raw))
		return nil
	}
	fmt.Printf("slug:      %v\n", out["slug"])
	fmt.Printf("status:    %v\n", out["status"])
	fmt.Printf("env:       %v\n", out["envKey"])
	fmt.Printf("internal:  %v\n", out["endpointInternal"])
	fmt.Printf("host:      %v\n", out["endpointHost"])
	fmt.Printf("public:    %v\n", out["endpointPublic"])
	if img, ok := out["image"]; ok {
		fmt.Printf("image:     %v\n", img)
	}
	if note, ok := out["note"].(string); ok && note != "" {
		fmt.Printf("note:      %s\n", note)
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
	preview := false
	previewKey := ""
	strategy := ""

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
		case "--preview":
			preview = true
		case "--pr":
			i++
			if i >= len(args) {
				return fmt.Errorf("--pr requires a PR number or key")
			}
			preview = true
			previewKey = args[i]
		case "--preview-key":
			i++
			if i >= len(args) {
				return fmt.Errorf("--preview-key requires a value")
			}
			preview = true
			previewKey = args[i]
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
		case "--strategy":
			i++
			if i >= len(args) {
				return fmt.Errorf("--strategy requires rolling|recreate")
			}
			strategy = store.NormalizeStrategy(args[i])
			if strategy == "" {
				return fmt.Errorf("invalid --strategy %q (want rolling|recreate)", args[i])
			}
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
  baks deploy --preview --pr 12 --name <app> --dir <path>  # ephemeral preview

Options:
  --ref <label|sha>   Commit / branch label recorded on the deploy
  --preview           Ship to an ephemeral URL (does not replace production)
  --pr <n|key>        Preview key (pr-12). Implies --preview
  --preview-key <k>   Explicit preview key. Implies --preview
  --port 8080         Container listen port (primary service)
  --health /health    Health check path (primary service)
  --strategy rolling|recreate
                      Rolling (default when replicas>1): drain → replace →
                      health-gate → promote one replica at a time.
                      Recreate: replace all then update the edge.
  --env KEY=VALUE     Env var (repeatable)
  --no-wait           Do not wait for the agent

Local --dir uploads a tarball. If the directory contains baks.toml or
baks.yaml, every [[services]] entry is built and wired on baks-net.
Repo deploys clone on the agent and use the same BuildKit → registry → Caddy path.
Preview URLs look like https://pr-12-<app>.<base-domain>.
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

	if preview && previewKey == "" {
		previewKey = fmt.Sprintf("manual-%d", time.Now().UTC().Unix()%100000)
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
		if preview {
			fmt.Println("Cloud with Baks — preview deploy (GitHub)")
			fmt.Printf("  parent: %s\n", appName)
			fmt.Printf("  key:    %s\n", store.NormalizePreviewKey(previewKey))
			fmt.Printf("  slug:   %s\n", store.PreviewSlug(previewKey, slugify(appName)))
		} else {
			fmt.Println("Cloud with Baks — deploy (GitHub)")
			fmt.Printf("  app:    %s\n", appName)
		}
		fmt.Printf("  repo:   %s@%s\n", repo, branch)
		fmt.Printf("  ref:    %s\n", ref)
		fmt.Printf("  port:   %d\n", port)
		fmt.Printf("  health: %s\n", healthPath)
		if strategy != "" {
			fmt.Printf("  strategy: %s\n", strategy)
		}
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
			"preview":    preview,
			"previewKey": previewKey,
		}
		if strategy != "" {
			payload["strategy"] = strategy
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
			URL     string `json:"url"`
			Deploy  *struct {
				ID string `json:"id"`
			} `json:"deploy"`
		}
		if err := json.Unmarshal(raw, &dep); err != nil {
			return fmt.Errorf("decode deploy response: %w", err)
		}
		id := dep.ID
		if id == "" && dep.Deploy != nil {
			id = dep.Deploy.ID
		}
		fmt.Printf("Queued %s — %s\n", id, dep.Message)
		if dep.URL != "" {
			fmt.Printf("Preview URL: %s\n", dep.URL)
		}
		if !wait {
			return nil
		}
		return waitForDeploy(client, apiURL, id)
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

	if preview {
		fmt.Println("Cloud with Baks — preview deploy")
		fmt.Printf("  parent: %s\n", appName)
		fmt.Printf("  key:    %s\n", store.NormalizePreviewKey(previewKey))
		fmt.Printf("  slug:   %s\n", store.PreviewSlug(previewKey, slugify(appName)))
	} else {
		fmt.Println("Cloud with Baks — deploy")
		fmt.Printf("  app:    %s\n", appName)
	}
	fmt.Printf("  dir:    %s\n", absDir)
	fmt.Printf("  ref:    %s\n", ref)
	fmt.Printf("  port:   %d\n", port)
	fmt.Printf("  health: %s\n", healthPath)
	if strategy != "" {
		fmt.Printf("  strategy: %s\n", strategy)
	}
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
	if strategy != "" {
		_ = w.WriteField("strategy", strategy)
	}
	envJSON, _ := json.Marshal(envVars)
	_ = w.WriteField("env", string(envJSON))
	if preview {
		_ = w.WriteField("preview", "true")
		_ = w.WriteField("previewKey", previewKey)
		_ = w.WriteField("pr", previewKey)
	}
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
		Deploy  *struct {
			ID string `json:"id"`
		} `json:"deploy"`
	}
	if err := json.Unmarshal(raw, &dep); err != nil {
		return fmt.Errorf("decode deploy response: %w", err)
	}
	id := dep.ID
	if id == "" && dep.Deploy != nil {
		id = dep.Deploy.ID
	}
	fmt.Printf("Queued %s — %s\n", id, dep.Message)
	if dep.URL != "" {
		fmt.Printf("Preview URL: %s\n", dep.URL)
	}

	if !wait {
		return nil
	}
	return waitForDeploy(client, apiURL, id)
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
	lastLine := ""
	for time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		st, err := getDeploy(client, apiURL, id)
		if err != nil {
			fmt.Printf("  poll error: %v\n", err)
			continue
		}
		line := fmt.Sprintf("[%s] %s", st.Status, st.Message)
		if st.Strategy != "" || st.ReplicasTotal > 0 {
			prog := ""
			if st.ReplicasTotal > 0 {
				prog = fmt.Sprintf(" %d/%d", st.ReplicasUpdated, st.ReplicasTotal)
			}
			strat := st.Strategy
			if strat == "" {
				strat = "-"
			}
			line = fmt.Sprintf("[%s|%s%s] %s", st.Status, strat, prog, st.Message)
		}
		if line != lastLine {
			fmt.Printf("  %s\n", line)
			lastLine = line
		}
		switch st.Status {
		case "running":
			fmt.Println()
			fmt.Printf("Live: %s\n", st.URL)
			if st.Strategy != "" {
				fmt.Printf("Strategy: %s\n", st.Strategy)
			}
			return nil
		case "destroyed":
			fmt.Println()
			fmt.Println("Destroyed.")
			return nil
		case "failed":
			return fmt.Errorf("deploy failed: %s", st.Message)
		}
	}
	return fmt.Errorf("timed out waiting for deploy %s", id)
}

func runPreview(args []string) error {
	apiURL := apiBase()
	client := &http.Client{Timeout: 60 * time.Second}
	if len(args) == 0 {
		args = []string{"list"}
	}
	switch args[0] {
	case "list", "ls":
		resp, err := client.Get(apiURL + "/v1/previews")
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 300 {
			return fmt.Errorf("API %s: %s", resp.Status, strings.TrimSpace(string(raw)))
		}
		var out struct {
			Previews []struct {
				Slug       string  `json:"slug"`
				Status     string  `json:"status"`
				URL        string  `json:"url"`
				ParentSlug string  `json:"parentSlug"`
				PreviewKey string  `json:"previewKey"`
				PreviewRef string  `json:"previewRef"`
				ExpiresAt  *string `json:"expiresAt"`
			} `json:"previews"`
			Policy store.DeployPolicy `json:"policy"`
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			fmt.Println(string(raw))
			return nil
		}
		fmt.Println("Cloud with Baks — preview deploys")
		fmt.Printf("  policy: prod=%v · PR previews=%v · ttl=%dh\n",
			out.Policy.ProductionBranches, out.Policy.PreviewPullRequests, out.Policy.PreviewTTLHours)
		if len(out.Previews) == 0 {
			fmt.Println("  (none)")
			return nil
		}
		for _, p := range out.Previews {
			exp := ""
			if p.ExpiresAt != nil {
				exp = " expires=" + *p.ExpiresAt
			}
			fmt.Printf("  • %s  parent=%s  key=%s  %s\n    %s%s\n",
				p.Slug, p.ParentSlug, p.PreviewKey, p.Status, p.URL, exp)
		}
		return nil
	case "destroy", "rm", "delete", "teardown":
		if len(args) < 2 {
			return fmt.Errorf("usage: baks preview destroy <slug|id>")
		}
		id := args[1]
		req, err := http.NewRequest(http.MethodDelete, apiURL+"/v1/previews/"+id, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 300 {
			return fmt.Errorf("API %s: %s", resp.Status, strings.TrimSpace(string(raw)))
		}
		var out struct {
			Deploy struct {
				ID      string `json:"id"`
				Message string `json:"message"`
			} `json:"deploy"`
			Message string `json:"message"`
		}
		_ = json.Unmarshal(raw, &out)
		fmt.Printf("Teardown queued: %s — %s\n", out.Deploy.ID, out.Deploy.Message)
		if out.Deploy.ID != "" {
			return waitForDeploy(client, apiURL, out.Deploy.ID)
		}
		return nil
	case "help", "--help", "-h":
		fmt.Print(`Usage:
  baks preview list
  baks preview destroy <slug|id>
  baks deploy --preview --pr 12 --name <app> --dir <path>
`)
		return nil
	default:
		return fmt.Errorf("unknown preview subcommand %q (list|destroy)", args[0])
	}
}

func runPolicy(args []string) error {
	apiURL := apiBase()
	client := &http.Client{Timeout: 30 * time.Second}
	if len(args) == 0 || args[0] == "show" || args[0] == "get" {
		resp, err := client.Get(apiURL + "/v1/policy")
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 300 {
			return fmt.Errorf("API %s: %s", resp.Status, strings.TrimSpace(string(raw)))
		}
		var out struct {
			Policy store.DeployPolicy `json:"policy"`
			Note   string             `json:"note"`
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			fmt.Println(string(raw))
			return nil
		}
		fmt.Println("Cloud with Baks — deploy policy")
		fmt.Printf("  productionBranches:          %v\n", out.Policy.ProductionBranches)
		fmt.Printf("  previewPullRequests:         %v\n", out.Policy.PreviewPullRequests)
		fmt.Printf("  previewNonProductionBranches:%v\n", out.Policy.PreviewNonProdBranches)
		fmt.Printf("  previewTTLHours:             %d\n", out.Policy.PreviewTTLHours)
		if out.Note != "" {
			fmt.Printf("  note: %s\n", out.Note)
		}
		return nil
	}
	if args[0] == "set" {
		// baks policy set --prod main,master --preview-pr true --ttl 72
		p := store.DefaultDeployPolicy()
		// Start from current
		if resp, err := client.Get(apiURL + "/v1/policy"); err == nil {
			defer resp.Body.Close()
			var cur struct {
				Policy store.DeployPolicy `json:"policy"`
			}
			if json.NewDecoder(resp.Body).Decode(&cur) == nil {
				p = cur.Policy
			}
		}
		for i := 1; i < len(args); i++ {
			switch args[i] {
			case "--prod", "--production-branches":
				i++
				if i >= len(args) {
					return fmt.Errorf("--prod requires comma-separated branches")
				}
				parts := strings.Split(args[i], ",")
				p.ProductionBranches = nil
				for _, b := range parts {
					b = strings.TrimSpace(b)
					if b != "" {
						p.ProductionBranches = append(p.ProductionBranches, b)
					}
				}
			case "--preview-pr":
				i++
				if i >= len(args) {
					return fmt.Errorf("--preview-pr requires true|false")
				}
				p.PreviewPullRequests = strings.EqualFold(args[i], "true") || args[i] == "1"
			case "--preview-branches":
				i++
				if i >= len(args) {
					return fmt.Errorf("--preview-branches requires true|false")
				}
				p.PreviewNonProdBranches = strings.EqualFold(args[i], "true") || args[i] == "1"
			case "--ttl":
				i++
				if i >= len(args) {
					return fmt.Errorf("--ttl requires hours")
				}
				h, err := strconv.Atoi(args[i])
				if err != nil {
					return fmt.Errorf("invalid --ttl")
				}
				p.PreviewTTLHours = h
			case "--help", "-h":
				fmt.Print(`Usage:
  baks policy show
  baks policy set --prod main,master --preview-pr true --preview-branches false --ttl 72
`)
				return nil
			default:
				return fmt.Errorf("unknown flag: %s", args[i])
			}
		}
		rawBody, _ := json.Marshal(p)
		req, err := http.NewRequest(http.MethodPut, apiURL+"/v1/policy", bytes.NewReader(rawBody))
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
		fmt.Println("Policy updated.")
		return runPolicy([]string{"show"})
	}
	if args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Print(`Usage:
  baks policy show
  baks policy set --prod main,master --preview-pr true --preview-branches false --ttl 72
`)
		return nil
	}
	return fmt.Errorf("usage: baks policy [show|set …]")
}

func getDeploy(client *http.Client, apiURL, id string) (*struct {
	ID              string `json:"id"`
	Status          string `json:"status"`
	Message         string `json:"message"`
	URL             string `json:"url"`
	Strategy        string `json:"strategy"`
	ReplicasUpdated int    `json:"replicasUpdated"`
	ReplicasTotal   int    `json:"replicasTotal"`
	Step            string `json:"step"`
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
		ID              string `json:"id"`
		Status          string `json:"status"`
		Message         string `json:"message"`
		URL             string `json:"url"`
		Strategy        string `json:"strategy"`
		ReplicasUpdated int    `json:"replicasUpdated"`
		ReplicasTotal   int    `json:"replicasTotal"`
		Step            string `json:"step"`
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
