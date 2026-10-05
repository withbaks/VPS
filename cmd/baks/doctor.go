package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type checkLevel string

const (
	levelPass checkLevel = "pass"
	levelFail checkLevel = "fail"
	levelWarn checkLevel = "warn"
	levelSkip checkLevel = "skip"
)

type doctorCheck struct {
	Name    string
	Level   checkLevel
	Detail  string
	Hint    string
	Fixable bool
}

func runDoctor(args []string) error {
	jsonOut := false
	quiet := false
	for _, a := range args {
		switch a {
		case "--json":
			jsonOut = true
		case "--quiet", "-q":
			quiet = true
		case "--help", "-h":
			fmt.Print(`Usage:
  baks doctor [--json] [--quiet]

Checks local prerequisites for a fresh VPS / laptop install:
  Docker Engine, BuildKit/buildx, Compose, host ports, Postgres,
  API + agent connectivity, TLS mode, and common CLI tools.

Exit code 1 if any check fails.
`)
			return nil
		}
	}

	checks := collectDoctorChecks()
	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(checks)
	}

	if !quiet {
		fmt.Println("Cloud with Baks - doctor")
		fmt.Println()
	}

	pass, fail, warn := 0, 0, 0
	for _, c := range checks {
		switch c.Level {
		case levelPass:
			pass++
		case levelFail:
			fail++
		case levelWarn:
			warn++
		}
		mark := string(c.Level)
		switch c.Level {
		case levelPass:
			mark = "pass"
		case levelFail:
			mark = "FAIL"
		case levelWarn:
			mark = "warn"
		case levelSkip:
			mark = "skip"
		}
		line := fmt.Sprintf("  [%s] %-18s %s", mark, c.Name, c.Detail)
		fmt.Println(line)
		// Every FAIL/warn with a fix gets one actionable line under the check.
		if c.Hint != "" && c.Level != levelPass {
			fmt.Printf("         -> %s\n", c.Hint)
		}
	}

	if !quiet {
		fmt.Println()
		fmt.Printf("Summary: %d pass, %d fail, %d warn\n", pass, fail, warn)
		if fail > 0 {
			fmt.Println("Fix each FAIL line above, then re-run: baks doctor")
			fmt.Println("Or bootstrap: baks init   (or: make bootstrap / scripts/install.sh)")
		} else if warn > 0 {
			fmt.Println("Ready enough to run. Address warnings when you can.")
			printDoctorNextCommands()
		} else {
			fmt.Println("All checks passed.")
			printDoctorNextCommands()
		}
	}

	if fail > 0 {
		return fmt.Errorf("doctor: %d check(s) failed", fail)
	}
	return nil
}

func printDoctorNextCommands() {
	fmt.Println("Next:")
	fmt.Println("  1. Open dashboard http://127.0.0.1:43121 and Sign in (email + name)")
	fmt.Println("     or: baks login --email you@example.com --name You")
	fmt.Println("  2. Deploy example hello from the dashboard (or: baks deploy --name hello --dir examples/hello)")
	fmt.Println("  3. open http://hello.localhost:43181   # HTTP demo, no cert warning")
	fmt.Println("     HTTPS: https://hello.localhost:43180  (curl -k, or trust local Caddy CA)")
}

func collectDoctorChecks() []doctorCheck {
	var out []doctorCheck
	out = append(out, checkBinary("go", "go", true, "Install Go 1.22+ from https://go.dev/dl/")...)
	out = append(out, checkBinary("git", "git", true, "Install git (apt install git)")...)
	out = append(out, checkBinary("node", "node", false, "Optional for dashboard: Node.js 20+ (nvm / nodesource)")...)
	out = append(out, checkBinary("npm", "npm", false, "Optional for dashboard: npm with Node.js 20+")...)
	out = append(out, checkBinary("caddy", "caddy", true, "Install Caddy: https://caddyserver.com/docs/install")...)
	out = append(out, checkDocker()...)
	out = append(out, checkBuildx()...)
	out = append(out, checkCompose()...)
	out = append(out, checkInsecureRegistry()...)
	out = append(out, checkPorts()...)
	out = append(out, checkPostgres()...)
	out = append(out, checkAgentToken()...)
	out = append(out, checkACME()...)
	out = append(out, checkAPIAndAgent()...)
	return out
}

func checkACME() []doctorCheck {
	mode := strings.ToLower(strings.TrimSpace(envOr("BAKS_TLS_MODE", "internal")))
	if mode != "acme" && mode != "letsencrypt" && mode != "le" {
		return nil
	}
	var out []doctorCheck
	domain := strings.TrimSpace(envOr("BAKS_BASE_DOMAIN", ""))
	switch {
	case domain == "":
		out = append(out, doctorCheck{
			Name: "acme domain", Level: levelFail,
			Detail: "BAKS_BASE_DOMAIN unset",
			Hint:   "Set a public DNS name: baks init --tls acme --domain example.com",
		})
	case domain == "localhost" || strings.HasSuffix(domain, ".localhost"):
		out = append(out, doctorCheck{
			Name: "acme domain", Level: levelFail,
			Detail: domain + " is not a public DNS name",
			Hint:   "Use --domain with a real hostname pointing at this VPS",
		})
	default:
		out = append(out, doctorCheck{
			Name: "acme domain", Level: levelPass,
			Detail: domain + " (ensure A/AAAA for *." + domain + " or each app slug)",
		})
	}
	email := strings.TrimSpace(os.Getenv("BAKS_ACME_EMAIL"))
	if email == "" {
		dataDir := envOr("BAKS_DATA_DIR", defaultAPIDataDir())
		email = readEnvFileValue(filepath.Join(dataDir, "baks.env"), "BAKS_ACME_EMAIL")
	}
	if email == "" {
		out = append(out, doctorCheck{
			Name: "acme email", Level: levelWarn,
			Detail: "BAKS_ACME_EMAIL unset",
			Hint:   "Set BAKS_ACME_EMAIL for Let's Encrypt account recovery",
		})
	} else {
		out = append(out, doctorCheck{Name: "acme email", Level: levelPass, Detail: email})
	}
	for _, item := range []struct {
		name string
		port string
	}{
		{"acme https port", envOr("BAKS_PROXY_PORT", "443")},
		{"acme http port", envOr("BAKS_HTTP_PORT", "80")},
	} {
		detail := ":" + item.port
		if c, err := net.Listen("tcp", "127.0.0.1:"+item.port); err == nil {
			_ = c.Close()
			out = append(out, doctorCheck{
				Name: item.name, Level: levelWarn,
				Detail: detail + " appears free (Caddy may not be bound yet)",
				Hint:   "Start the agent after DNS points here; open firewall for inbound " + item.port,
			})
		} else {
			out = append(out, doctorCheck{
				Name: item.name, Level: levelPass,
				Detail: detail + " in use (likely Caddy or another listener)",
			})
		}
	}
	return out
}

func checkAgentToken() []doctorCheck {
	token := strings.TrimSpace(os.Getenv("BAKS_AGENT_TOKEN"))
	if token == "" {
		// Try common env file locations.
		dataDir := envOr("BAKS_DATA_DIR", defaultAPIDataDir())
		token = readEnvFileValue(filepath.Join(dataDir, "baks.env"), "BAKS_AGENT_TOKEN")
	}
	if token == "" {
		return []doctorCheck{{
			Name:   "agent token",
			Level:  levelFail,
			Detail: "BAKS_AGENT_TOKEN unset",
			Hint:   "Run baks init to generate a shared agent token, then source the env file",
		}}
	}
	return []doctorCheck{{
		Name:   "agent token",
		Level:  levelPass,
		Detail: "BAKS_AGENT_TOKEN configured (" + strconv.Itoa(len(token)) + " chars)",
	}}
}

func checkBinary(name, bin string, required bool, hint string) []doctorCheck {
	path, err := exec.LookPath(bin)
	if err != nil {
		lvl := levelWarn
		if required {
			lvl = levelFail
		}
		return []doctorCheck{{Name: name, Level: lvl, Detail: "not found on PATH", Hint: hint}}
	}
	ver := ""
	cmd := exec.Command(bin, "version")
	if bin == "node" || bin == "npm" || bin == "caddy" || bin == "git" {
		cmd = exec.Command(bin, "--version")
	}
	if out, err := cmd.CombinedOutput(); err == nil {
		ver = strings.TrimSpace(string(out))
		if i := strings.IndexByte(ver, '\n'); i >= 0 {
			ver = ver[:i]
		}
		if len(ver) > 80 {
			ver = ver[:80] + "..."
		}
	}
	detail := path
	if ver != "" {
		detail = ver
	}
	return []doctorCheck{{Name: name, Level: levelPass, Detail: detail}}
}

func checkDocker() []doctorCheck {
	path, err := exec.LookPath("docker")
	if err != nil {
		return []doctorCheck{{
			Name: "docker", Level: levelFail,
			Detail: "docker CLI not found",
			Hint:   "Install Docker Engine (apt install docker.io) or Docker CE, then start dockerd",
		}}
	}
	out := []doctorCheck{{Name: "docker", Level: levelPass, Detail: path}}

	infoCmd := exec.Command("docker", "info", "--format", "{{.ServerVersion}}")
	raw, err := infoCmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(raw))
		if msg == "" {
			msg = err.Error()
		}
		low := strings.ToLower(msg)
		if strings.Contains(low, "permission denied") {
			out = append(out, doctorCheck{
				Name: "docker daemon", Level: levelFail,
				Detail: "socket permission denied",
				Hint:   "sudo usermod -aG docker $USER && newgrp docker   (or: sudo chmod 666 /var/run/docker.sock). baks init tries to fix this.",
			})
			return out
		}
		if len(msg) > 120 {
			msg = msg[:120] + "..."
		}
		out = append(out, doctorCheck{
			Name: "docker daemon", Level: levelFail,
			Detail: "not reachable - " + msg,
			Hint:   "Start the daemon: sudo dockerd >/tmp/dockerd.log 2>&1 &   (or: sudo systemctl start docker)",
		})
		return out
	}
	ver := strings.TrimSpace(string(raw))
	if ver == "" {
		ver = "running"
	}
	out = append(out, doctorCheck{Name: "docker daemon", Level: levelPass, Detail: "Engine " + ver})
	return out
}

func checkBuildx() []doctorCheck {
	if _, err := exec.LookPath("docker"); err != nil {
		return []doctorCheck{{Name: "buildx", Level: levelSkip, Detail: "skipped (no docker)"}}
	}
	// docker buildx version
	if out, err := exec.Command("docker", "buildx", "version").CombinedOutput(); err == nil {
		line := strings.TrimSpace(string(out))
		if i := strings.IndexByte(line, '\n'); i >= 0 {
			line = line[:i]
		}
		return []doctorCheck{{Name: "buildx", Level: levelPass, Detail: line}}
	}
	// Fallback: BuildKit via DOCKER_BUILDKIT=1 docker build --help still works on many installs
	if out, err := exec.Command("docker", "build", "--help").CombinedOutput(); err == nil && strings.Contains(string(out), "buildx") {
		return []doctorCheck{{
			Name: "buildx", Level: levelWarn,
			Detail: "buildx plugin missing; classic builder may work with DOCKER_BUILDKIT=1",
			Hint:   "Install: mkdir -p ~/.docker/cli-plugins && curl -fsSL .../buildx-... -o ~/.docker/cli-plugins/docker-buildx",
		}}
	}
	return []doctorCheck{{
		Name: "buildx", Level: levelFail,
		Detail: "docker buildx unavailable",
		Hint:   "Install the buildx CLI plugin (see README Prerequisites)",
	}}
}

func checkCompose() []doctorCheck {
	if _, err := exec.LookPath("docker"); err != nil {
		return []doctorCheck{{Name: "compose", Level: levelSkip, Detail: "skipped (no docker)"}}
	}
	if out, err := exec.Command("docker", "compose", "version").CombinedOutput(); err == nil {
		line := strings.TrimSpace(string(out))
		if i := strings.IndexByte(line, '\n'); i >= 0 {
			line = line[:i]
		}
		return []doctorCheck{{Name: "compose", Level: levelPass, Detail: line}}
	}
	if path, err := exec.LookPath("docker-compose"); err == nil {
		ver := ""
		if out, err := exec.Command(path, "version").CombinedOutput(); err == nil {
			ver = strings.TrimSpace(string(out))
		}
		detail := path
		if ver != "" {
			detail = ver
		}
		return []doctorCheck{{Name: "compose", Level: levelPass, Detail: detail + " (legacy binary)"}}
	}
	return []doctorCheck{{
		Name: "compose", Level: levelFail,
		Detail: "docker compose not available",
		Hint:   "Install Docker Compose v2 plugin (docker-compose-v2 / docker-compose-plugin)",
	}}
}

func checkInsecureRegistry() []doctorCheck {
	reg := envOr("BAKS_REGISTRY", "127.0.0.1:43125")
	if _, err := exec.LookPath("docker"); err != nil {
		return []doctorCheck{{Name: "insecure-registry", Level: levelSkip, Detail: "skipped (no docker)"}}
	}
	raw, err := exec.Command("docker", "info", "--format", "{{json .RegistryConfig.InsecureRegistryCIDRs}} {{json .RegistryConfig.IndexConfigs}}").CombinedOutput()
	if err != nil {
		// daemon down - already failed above
		return []doctorCheck{{Name: "insecure-registry", Level: levelSkip, Detail: "skipped (daemon unreachable)"}}
	}
	s := string(raw)
	host := strings.Split(reg, ":")[0]
	if strings.Contains(s, reg) || strings.Contains(s, host+":") || strings.Contains(s, `"127.0.0.0/8"`) {
		return []doctorCheck{{Name: "insecure-registry", Level: levelPass, Detail: reg + " allowed (or loopback CIDR)"}}
	}
	// Also try docker info JSON
	infoRaw, err := exec.Command("docker", "info", "--format", "{{json .}}").CombinedOutput()
	if err == nil {
		var info map[string]any
		if json.Unmarshal(infoRaw, &info) == nil {
			if rc, ok := info["RegistryConfig"].(map[string]any); ok {
				if idxs, ok := rc["IndexConfigs"].(map[string]any); ok {
					if _, ok := idxs[host]; ok {
						return []doctorCheck{{Name: "insecure-registry", Level: levelPass, Detail: reg + " configured"}}
					}
					if _, ok := idxs[reg]; ok {
						return []doctorCheck{{Name: "insecure-registry", Level: levelPass, Detail: reg + " configured"}}
					}
				}
			}
		}
	}
	return []doctorCheck{{
		Name: "insecure-registry", Level: levelWarn,
		Detail: fmt.Sprintf("%s not listed - local registry push may fail", reg),
		Hint:   `Add to /etc/docker/daemon.json: {"insecure-registries":["127.0.0.1:43125","localhost:43125"]} then restart dockerd (baks init does this)`,
	}}
}

func checkPorts() []doctorCheck {
	type portSpec struct {
		name string
		port int
		role string // service | free-ok
	}
	specs := []portSpec{
		{"port api", 43122, "service"},
		{"port agent", 43123, "service"},
		{"port postgres", 43132, "service"},
		{"port proxy", 43180, "service"},
		{"port http demo", 43181, "service"},
		{"port registry", 43125, "service"},
		{"port dashboard", 43121, "service"},
	}
	// Allow override from env for api
	if v := os.Getenv("BAKS_API_ADDR"); strings.HasPrefix(v, ":") {
		if p, err := strconv.Atoi(strings.TrimPrefix(v, ":")); err == nil {
			specs[0].port = p
		}
	}
	if v := os.Getenv("BAKS_PROXY_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			specs[3].port = p
			if os.Getenv("BAKS_HTTP_PORT") == "" {
				specs[4].port = p + 1
			}
		}
	}
	if v := os.Getenv("BAKS_HTTP_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			specs[4].port = p
		}
	}

	var out []doctorCheck
	for _, sp := range specs {
		addr := fmt.Sprintf("127.0.0.1:%d", sp.port)
		conn, err := net.DialTimeout("tcp", addr, 400*time.Millisecond)
		if err != nil {
			out = append(out, doctorCheck{
				Name:   sp.name,
				Level:  levelWarn,
				Detail: fmt.Sprintf(":%d free (service not listening yet)", sp.port),
				Hint:   "baks init starts control-plane services on these ports",
			})
			continue
		}
		_ = conn.Close()
		out = append(out, doctorCheck{
			Name:   sp.name,
			Level:  levelPass,
			Detail: fmt.Sprintf(":%d listening", sp.port),
		})
	}
	return out
}

func checkPostgres() []doctorCheck {
	hostPort := "127.0.0.1:43132"
	dbURL := envOr("BAKS_DATABASE_URL", envOr("DATABASE_URL", "postgres://baks:baks@127.0.0.1:43132/baks?sslmode=disable"))
	if u := dbURL; strings.Contains(u, "@") {
		// crude host:port extract
		rest := u[strings.Index(u, "@")+1:]
		rest = strings.Split(rest, "/")[0]
		if rest != "" {
			hostPort = rest
			if !strings.Contains(hostPort, ":") {
				hostPort += ":5432"
			}
		}
	}

	conn, err := net.DialTimeout("tcp", hostPort, 800*time.Millisecond)
	if err != nil {
		return []doctorCheck{{
			Name: "postgres", Level: levelFail,
			Detail: fmt.Sprintf("not reachable at %s", hostPort),
			Hint:   "Start control-plane DB: docker compose up -d postgres   (or: baks init)",
		}}
	}
	_ = conn.Close()

	// Prefer docker health if compose stack is used
	if _, err := exec.LookPath("docker"); err == nil {
		if out, err := exec.Command("docker", "inspect", "-f", "{{.State.Health.Status}}", "baks-postgres").CombinedOutput(); err == nil {
			st := strings.TrimSpace(string(out))
			if st == "healthy" {
				return []doctorCheck{{Name: "postgres", Level: levelPass, Detail: hostPort + " (baks-postgres healthy)"}}
			}
			if st != "" && st != "<no value>" {
				return []doctorCheck{{
					Name: "postgres", Level: levelWarn,
					Detail: fmt.Sprintf("%s listening; container health=%s", hostPort, st),
				}}
			}
		}
	}
	return []doctorCheck{{Name: "postgres", Level: levelPass, Detail: hostPort + " accepting TCP"}}
}

func checkAPIAndAgent() []doctorCheck {
	var out []doctorCheck
	api := apiBase()

	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(api + "/health")
	if err != nil {
		out = append(out, doctorCheck{
			Name: "api", Level: levelFail,
			Detail: fmt.Sprintf("unreachable at %s/health", api),
			Hint:   "Start API: baks init   (or: go run ./cmd/api)",
		})
		out = append(out, doctorCheck{
			Name: "agent", Level: levelFail,
			Detail: "skipped - API down",
			Hint:   "Start agent after API is up: baks init   (or: go run ./cmd/agent)",
		})
		out = append(out, doctorCheck{
			Name: "tls mode", Level: levelFail,
			Detail: "unknown - API down",
			Hint:   "Bring API up with baks init, then re-run doctor for TLS mode + trust tip",
		})
		return out
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		out = append(out, doctorCheck{
			Name: "api", Level: levelFail,
			Detail: fmt.Sprintf("HTTP %d from %s/health", resp.StatusCode, api),
			Hint:   "Check API logs under $BAKS_DATA_DIR/logs/api.log, then: baks init --force",
		})
	} else {
		detail := "healthy"
		if strings.Contains(string(body), "ok") || strings.Contains(string(body), "postgres") {
			detail = strings.TrimSpace(string(body))
			if len(detail) > 100 {
				detail = detail[:100] + "..."
			}
		}
		out = append(out, doctorCheck{Name: "api", Level: levelPass, Detail: detail})
	}

	stResp, err := client.Get(api + "/v1/status")
	if err != nil {
		out = append(out,
			doctorCheck{
				Name: "agent", Level: levelFail, Detail: "could not read /v1/status",
				Hint: "API is up but /v1/status failed - check API logs, then restart: baks init --force",
			},
			doctorCheck{
				Name: "tls mode", Level: levelFail, Detail: "could not read /v1/status",
				Hint: "Fix API status endpoint, then re-run doctor for TLS trust tip",
			},
		)
		return out
	}
	defer stResp.Body.Close()
	var st struct {
		Agent   string `json:"agent"`
		TLSMode string `json:"tlsMode"`
		TLSNote string `json:"tlsNote"`
		Store   string `json:"store"`
		Phase   string `json:"phase"`
	}
	if err := json.NewDecoder(stResp.Body).Decode(&st); err != nil {
		out = append(out,
			doctorCheck{
				Name: "agent", Level: levelFail, Detail: "invalid /v1/status JSON",
				Hint: "API returned bad status JSON - restart API: baks init --force",
			},
			doctorCheck{
				Name: "tls mode", Level: levelFail, Detail: "invalid /v1/status JSON",
				Hint: "Restart API (baks init --force), then re-run doctor",
			},
		)
		return out
	}

	agentOK := strings.EqualFold(st.Agent, "connected") || strings.Contains(strings.ToLower(st.Agent), "connected")
	if agentOK {
		out = append(out, doctorCheck{Name: "agent", Level: levelPass, Detail: st.Agent})
	} else {
		detail := st.Agent
		if detail == "" {
			detail = "not connected"
		}
		out = append(out, doctorCheck{
			Name: "agent", Level: levelFail,
			Detail: detail,
			Hint:   "Start agent: baks init   (or: go run ./cmd/agent). Ensure BAKS_API_URL and BAKS_AGENT_TOKEN match the API.",
		})
	}

	mode := st.TLSMode
	if mode == "" {
		mode = envOr("BAKS_TLS_MODE", "internal")
	}
	detail := mode
	if st.TLSNote != "" {
		// Collapse em dashes from status note into ASCII for CLI copy.
		note := strings.ReplaceAll(st.TLSNote, "\u2014", "-")
		detail += " - " + note
	}
	lvl := levelPass
	tlsHint := ""
	if mode == "acme" {
		lvl = levelWarn
		detail += " (needs public DNS + inbound 80/443)"
		tlsHint = "Point DNS at this host, set BAKS_ACME_EMAIL, open firewall 80/443. Laptop demos: BAKS_TLS_MODE=internal"
	}
	out = append(out, doctorCheck{Name: "tls mode", Level: lvl, Detail: detail, Hint: tlsHint})

	if st.Store != "" {
		out = append(out, doctorCheck{Name: "store", Level: levelPass, Detail: st.Store})
	}
	return out
}

func findRepoRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir := cwd
	for {
		if fileExists(filepath.Join(dir, "go.mod")) && fileExists(filepath.Join(dir, "docker-compose.yml")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	// Also try executable-relative (when installed from repo build)
	if exe, err := os.Executable(); err == nil {
		dir = filepath.Dir(exe)
		for i := 0; i < 4; i++ {
			if fileExists(filepath.Join(dir, "go.mod")) && fileExists(filepath.Join(dir, "docker-compose.yml")) {
				return dir, nil
			}
			dir = filepath.Dir(dir)
		}
	}
	return "", fmt.Errorf("could not find repo root (go.mod + docker-compose.yml) from %s", cwd)
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
