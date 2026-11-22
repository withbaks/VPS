package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"text/template"
	"time"

	"github.com/cloudwithbaks/baks/internal/paths"
)

type initOptions struct {
	Root       string
	DataDir    string
	AgentHome  string
	EnvFile    string
	SkipWeb    bool
	SkipDoctor bool
	NoStart    bool
	Force      bool
	Mode       string // dev | systemd
	TLSMode    string
	BaseDomain string
	ACMEEmail  string
}

func runInit(args []string) error {
	opts := initOptions{
		DataDir:    envOr("BAKS_DATA_DIR", defaultAPIDataDir()),
		AgentHome:  envOr("BAKS_AGENT_HOME", defaultAgentHome()),
		Mode:       "dev",
		TLSMode:    envOr("BAKS_TLS_MODE", "internal"),
		BaseDomain: envOr("BAKS_BASE_DOMAIN", "localhost"),
		ACMEEmail:  strings.TrimSpace(os.Getenv("BAKS_ACME_EMAIL")),
	}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--help", "-h":
			fmt.Printf(`Usage:
  baks init [flags]

One-command bootstrap for a fresh VPS / laptop:
  • writes env defaults (ports, BAKS_* , data dirs)
  • ensures Docker insecure-registries for the local registry
  • starts control-plane Postgres (docker compose)
  • builds api / baks / agent into ./bin
  • starts API + agent in dev mode (background, PID + logs)
  • optionally starts the Next.js dashboard
  • prints next steps (login, deploy, URLs)

Flags:
  --data-dir DIR     API data dir (default %s)
  --agent-home DIR   Agent work dir (default %s)
  --env-file PATH    Where to write sourced env (default $data-dir/baks.env)
  --tls MODE         internal | off | acme (default internal)
  --domain HOST      BAKS_BASE_DOMAIN (required public DNS name when --tls acme)
  --acme-email ADDR  Let's Encrypt account email (recommended with --tls acme)
  --skip-web         Do not start the dashboard
  --skip-doctor      Skip post-bootstrap doctor run
  --no-start         Only write env + build; do not start processes
  --systemd          Write example systemd unit files under $data-dir/systemd
  --force            Restart API/agent even if already running
  --root DIR         Repo root (auto-detected)

Also: make bootstrap   or   scripts/install.sh
`, defaultAPIDataDir(), defaultAgentHome())
			return nil
		case "--data-dir":
			i++
			if i < len(args) {
				opts.DataDir = args[i]
			}
		case "--agent-home":
			i++
			if i < len(args) {
				opts.AgentHome = args[i]
			}
		case "--env-file":
			i++
			if i < len(args) {
				opts.EnvFile = args[i]
			}
		case "--root":
			i++
			if i < len(args) {
				opts.Root = args[i]
			}
		case "--tls":
			i++
			if i < len(args) {
				opts.TLSMode = args[i]
			}
		case "--domain":
			i++
			if i < len(args) {
				opts.BaseDomain = args[i]
			}
		case "--acme-email":
			i++
			if i < len(args) {
				opts.ACMEEmail = args[i]
			}
		case "--skip-web":
			opts.SkipWeb = true
		case "--skip-doctor":
			opts.SkipDoctor = true
		case "--no-start":
			opts.NoStart = true
		case "--force":
			opts.Force = true
		case "--systemd":
			opts.Mode = "systemd"
		}
	}

	opts.TLSMode = normalizeInitTLSMode(opts.TLSMode)
	if opts.TLSMode == "acme" {
		if err := validateInitACMEDomain(opts.BaseDomain); err != nil {
			return err
		}
	}

	if opts.Root == "" {
		root, err := findRepoRoot()
		if err != nil {
			return err
		}
		opts.Root = root
	}
	if opts.EnvFile == "" {
		opts.EnvFile = filepath.Join(opts.DataDir, "baks.env")
	}

	fmt.Println("Cloud with Baks - init")
	fmt.Printf("  repo:       %s\n", opts.Root)
	fmt.Printf("  data dir:   %s\n", opts.DataDir)
	fmt.Printf("  agent home: %s\n", opts.AgentHome)
	fmt.Printf("  env file:   %s\n", opts.EnvFile)
	fmt.Println()

	if err := os.MkdirAll(opts.DataDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(opts.AgentHome, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(opts.DataDir, "logs"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(opts.DataDir, "run"), 0o755); err != nil {
		return err
	}

	if err := writeEnvFile(opts); err != nil {
		return fmt.Errorf("write env: %w", err)
	}
	fmt.Printf("  [ok] wrote %s\n", opts.EnvFile)

	if err := ensureDockerReady(opts); err != nil {
		return err
	}

	if err := ensureInsecureRegistries(); err != nil {
		fmt.Printf("  [warn] insecure-registries: %v\n", err)
	} else {
		fmt.Println("  [ok] docker insecure-registries configured for 127.0.0.1:43125")
	}

	if err := startPostgres(opts.Root); err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	fmt.Println("  [ok] postgres (compose) up on 127.0.0.1:43132")

	if err := buildBinaries(opts.Root); err != nil {
		return fmt.Errorf("build: %w", err)
	}
	fmt.Println("  [ok] built bin/api bin/baks bin/agent")

	if opts.Mode == "systemd" {
		if err := writeSystemdUnits(opts); err != nil {
			return err
		}
		fmt.Printf("  [ok] wrote systemd units under %s/systemd\n", opts.DataDir)
		printNextSteps(opts, false)
		return nil
	}

	if opts.NoStart {
		printNextSteps(opts, false)
		return nil
	}

	if err := startDevProcess(opts, "api", filepath.Join(opts.Root, "bin", "api")); err != nil {
		return fmt.Errorf("start api: %w", err)
	}
	fmt.Println("  [ok] API listening on :43122")

	// Brief wait so agent can connect
	time.Sleep(500 * time.Millisecond)

	if err := startDevProcess(opts, "agent", filepath.Join(opts.Root, "bin", "agent")); err != nil {
		return fmt.Errorf("start agent: %w", err)
	}
	fmt.Println("  [ok] agent started")
	if opts.TLSMode == "acme" {
		fmt.Printf("  [ok] edge TLS=acme on :%s / :%s (base %s)\n",
			envOr("BAKS_PROXY_PORT", "443"), envOr("BAKS_HTTP_PORT", "80"), opts.BaseDomain)
	} else {
		fmt.Println("  [ok] edge HTTPS :43180 (internal CA)")
	}

	webStarted := false
	if !opts.SkipWeb {
		if _, err := exec.LookPath("npm"); err != nil {
			fmt.Println("  [warn] npm not found - skip dashboard (install Node 20+ and re-run without --skip-web)")
		} else {
			if err := ensureWebDeps(opts.Root); err != nil {
				fmt.Printf("  [warn] dashboard deps: %v\n", err)
			} else if err := startWeb(opts); err != nil {
				fmt.Printf("  [warn] dashboard: %v\n", err)
			} else {
				fmt.Println("  [ok] dashboard on http://127.0.0.1:43121")
				webStarted = true
			}
		}
	}

	// Wait for agent heartbeat
	waitForAgent(12 * time.Second)

	if !opts.SkipDoctor {
		fmt.Println()
		fmt.Println("--- post-bootstrap doctor ---")
		if err := runDoctor(nil); err != nil {
			fmt.Printf("doctor still reporting issues: %v\n", err)
			fmt.Println("(stack may still be usable - check logs under the data dir)")
		}
	}

	printNextSteps(opts, webStarted)
	return nil
}

func writeEnvFile(opts initOptions) error {
	dbURL := envOr("BAKS_DATABASE_URL", "postgres://baks:baks@127.0.0.1:43132/baks?sslmode=disable")
	tlsMode := opts.TLSMode
	if tlsMode == "" {
		tlsMode = envOr("BAKS_TLS_MODE", "internal")
	}
	tlsMode = normalizeInitTLSMode(tlsMode)
	baseDomain := opts.BaseDomain
	if baseDomain == "" {
		baseDomain = envOr("BAKS_BASE_DOMAIN", "localhost")
	}
	acmeEmail := opts.ACMEEmail
	if acmeEmail == "" {
		acmeEmail = strings.TrimSpace(os.Getenv("BAKS_ACME_EMAIL"))
	}
	if acmeEmail == "" {
		acmeEmail = readEnvFileValue(opts.EnvFile, "BAKS_ACME_EMAIL")
	}

	proxyPort := "43180"
	httpPort := "43181"
	if tlsMode == "acme" {
		proxyPort = envOr("BAKS_PROXY_PORT", "443")
		httpPort = envOr("BAKS_HTTP_PORT", "80")
	} else {
		proxyPort = envOr("BAKS_PROXY_PORT", "43180")
		httpPort = envOr("BAKS_HTTP_PORT", "43181")
	}

	agentToken := strings.TrimSpace(os.Getenv("BAKS_AGENT_TOKEN"))
	if agentToken == "" {
		agentToken = readEnvFileValue(opts.EnvFile, "BAKS_AGENT_TOKEN")
	}
	if agentToken == "" {
		tok, err := generateAgentToken()
		if err != nil {
			return err
		}
		agentToken = tok
	}
	webhookSecret := strings.TrimSpace(os.Getenv("BAKS_GITHUB_WEBHOOK_SECRET"))
	if webhookSecret == "" {
		webhookSecret = readEnvFileValue(opts.EnvFile, "BAKS_GITHUB_WEBHOOK_SECRET")
	}
	if webhookSecret == "" {
		tok, err := generateWebhookSecret()
		if err != nil {
			return err
		}
		webhookSecret = tok
	}
	authRequired := envOr("BAKS_AUTH_REQUIRED", "true")
	allowDevLogin := envOr("BAKS_ALLOW_DEV_LOGIN", "true")
	dashboardURL := envOr("BAKS_DASHBOARD_URL", "http://127.0.0.1:43121")
	content := fmt.Sprintf(`# Cloud with Baks - generated by baks init
# Source:  set -a; source %s; set +a

export BAKS_DATABASE_URL=%q
export BAKS_DATA_DIR=%q
export BAKS_AGENT_HOME=%q
export BAKS_API_ADDR=':43122'
export BAKS_API_URL='http://127.0.0.1:43122'
export BAKS_PUBLIC_URL='http://127.0.0.1:43122'
export BAKS_DASHBOARD_URL=%q
export BAKS_AGENT_ADDR=':43123'
export BAKS_REGISTRY='127.0.0.1:43125'
export BAKS_PROXY_PORT=%q
export BAKS_HTTP_PORT=%q
export BAKS_BASE_DOMAIN=%q
export BAKS_TLS_MODE=%q
export BAKS_ACME_EMAIL=%q
export BAKS_MODEL_STUB_DIR=%q
export BAKS_AGENT_TOKEN=%q
export BAKS_AUTH_REQUIRED=%q
export BAKS_ALLOW_DEV_LOGIN=%q
export BAKS_GITHUB_WEBHOOK_SECRET=%q
export NEXT_PUBLIC_BAKS_API_URL='http://127.0.0.1:43122'
`, opts.EnvFile, dbURL, opts.DataDir, opts.AgentHome, dashboardURL, proxyPort, httpPort, baseDomain, tlsMode, acmeEmail, filepath.Join(opts.Root, "examples", "model-stub"), agentToken, authRequired, allowDevLogin, webhookSecret)

	return os.WriteFile(opts.EnvFile, []byte(content), 0o600)
}

func normalizeInitTLSMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "off", "http", "disabled", "none":
		return "off"
	case "acme", "letsencrypt", "le":
		return "acme"
	default:
		return "internal"
	}
}

func validateInitACMEDomain(domain string) error {
	d := strings.ToLower(strings.TrimSpace(domain))
	if d == "" {
		return fmt.Errorf("--domain / BAKS_BASE_DOMAIN required for --tls acme")
	}
	if d == "localhost" || strings.HasSuffix(d, ".localhost") || d == "127.0.0.1" || d == "::1" {
		return fmt.Errorf("domain %q is not valid for --tls acme (need a public DNS name)", domain)
	}
	return nil
}

func generateAgentToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "baks_agent_" + hex.EncodeToString(b), nil
}

func generateWebhookSecret() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "whsec_" + hex.EncodeToString(b), nil
}

func defaultAPIDataDir() string { return paths.DefaultAPIDataDir() }
func defaultAgentHome() string  { return paths.DefaultAgentHome() }

func readEnvFileValue(path, key string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	prefix := "export " + key + "="
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		val := strings.TrimPrefix(line, prefix)
		if u, err := strconv.Unquote(val); err == nil {
			return u
		}
		return strings.Trim(val, `"'`)
	}
	return ""
}

func dockerInfoOK() bool {
	if exec.Command("docker", "info").Run() == nil {
		return true
	}
	// Permission on socket - try sudo
	if exec.Command("sudo", "-n", "docker", "info").Run() == nil {
		return true
	}
	return false
}

func ensureDockerGroupAccess() {
	// Best-effort: add current user to docker group + loosen socket for this session.
	user := os.Getenv("USER")
	if user == "" {
		if u, err := os.UserHomeDir(); err == nil {
			user = filepath.Base(u)
		}
	}
	if user != "" && user != "root" {
		_ = exec.Command("sudo", "-n", "usermod", "-aG", "docker", user).Run()
	}
	_ = exec.Command("sudo", "-n", "chmod", "666", "/var/run/docker.sock").Run()
}

func ensureDockerReady(opts initOptions) error {
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("docker not installed - install Docker Engine, then re-run baks init")
	}
	if dockerInfoOK() {
		ensureDockerGroupAccess()
		if dockerInfoOK() {
			return nil
		}
	}

	// Distinguish permission vs daemon-down
	out, err := exec.Command("docker", "info").CombinedOutput()
	msg := strings.ToLower(string(out) + " " + fmt.Sprint(err))
	if strings.Contains(msg, "permission denied") {
		fmt.Println("  [...] docker socket permission denied - fixing group/socket access")
		ensureDockerGroupAccess()
		if dockerInfoOK() {
			fmt.Println("  [ok] docker accessible")
			return nil
		}
		return fmt.Errorf("docker socket permission denied - run: sudo usermod -aG docker $USER && newgrp docker  (or: sudo chmod 666 /var/run/docker.sock)")
	}

	fmt.Println("  [...] docker daemon not running - trying to start dockerd")
	logPath := filepath.Join(opts.DataDir, "logs", "dockerd.log")
	// Avoid starting a second daemon if one is already up but inaccessible
	if _, statErr := os.Stat("/var/run/docker.sock"); statErr == nil {
		ensureDockerGroupAccess()
		if dockerInfoOK() {
			fmt.Println("  [ok] docker accessible")
			return nil
		}
	}
	cmd := exec.Command("sudo", "dockerd")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err == nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("cannot start dockerd: %v - start manually with: sudo dockerd >%s 2>&1 &", err, logPath)
	}
	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		ensureDockerGroupAccess()
		if dockerInfoOK() {
			fmt.Println("  [ok] dockerd started")
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("dockerd did not become ready; see %s", logPath)
}

func ensureInsecureRegistries() error {
	const daemonPath = "/etc/docker/daemon.json"
	wanted := []string{"127.0.0.1:43125", "localhost:43125"}

	existing := map[string]any{}
	if raw, err := os.ReadFile(daemonPath); err == nil {
		_ = json.Unmarshal(raw, &existing)
	}
	regs := []string{}
	if v, ok := existing["insecure-registries"].([]any); ok {
		for _, x := range v {
			if s, ok := x.(string); ok {
				regs = append(regs, s)
			}
		}
	}
	changed := false
	for _, w := range wanted {
		found := false
		for _, r := range regs {
			if r == w {
				found = true
				break
			}
		}
		if !found {
			regs = append(regs, w)
			changed = true
		}
	}
	if !changed && len(existing) > 0 {
		// still verify docker sees it
		if out, err := exec.Command("docker", "info", "--format", "{{json .RegistryConfig.IndexConfigs}}").CombinedOutput(); err == nil {
			s := string(out)
			if strings.Contains(s, "43125") || strings.Contains(s, "127.0.0.0/8") {
				return nil
			}
		}
	}

	existing["insecure-registries"] = regs
	raw, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(os.TempDir(), "baks-daemon.json")
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	// Need root to write /etc/docker
	mkdir := exec.Command("sudo", "mkdir", "-p", "/etc/docker")
	_ = mkdir.Run()
	cp := exec.Command("sudo", "cp", tmp, daemonPath)
	if out, err := cp.CombinedOutput(); err != nil {
		return fmt.Errorf("write %s: %v (%s)", daemonPath, err, strings.TrimSpace(string(out)))
	}

	// Reload dockerd if possible - kill -HUP or restart
	_ = exec.Command("sudo", "killall", "-HUP", "dockerd").Run()
	time.Sleep(1 * time.Second)
	// If HUP isn't enough, try restarting dockerd we may have started
	if out, err := exec.Command("docker", "info", "--format", "{{json .RegistryConfig.IndexConfigs}}").CombinedOutput(); err == nil {
		if strings.Contains(string(out), "43125") || strings.Contains(string(out), "127.0.0.0/8") {
			return nil
		}
	}
	fmt.Println("  [...] restarting dockerd to pick up insecure-registries")
	_ = exec.Command("sudo", "killall", "dockerd").Run()
	time.Sleep(1 * time.Second)
	logPath := "/tmp/dockerd.log"
	cmd := exec.Command("sudo", "dockerd")
	lf, _ := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if lf != nil {
		cmd.Stdout = lf
		cmd.Stderr = lf
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("restart dockerd: %w", err)
	}
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if exec.Command("docker", "info").Run() == nil {
			return nil
		}
		time.Sleep(400 * time.Millisecond)
	}
	return fmt.Errorf("dockerd restart timed out")
}

func startPostgres(root string) error {
	cmd := exec.Command("docker", "compose", "up", "-d", "postgres")
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		// legacy binary
		cmd = exec.Command("docker-compose", "up", "-d", "postgres")
		cmd.Dir = root
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err2 := cmd.Run(); err2 != nil {
			return fmt.Errorf("docker compose up: %v", err)
		}
	}
	// wait healthy, fall back to TCP
	deadline := time.Now().Add(45 * time.Second)
	tcpOKSince := time.Time{}
	for time.Now().Before(deadline) {
		out, err := exec.Command("docker", "inspect", "-f", "{{.State.Health.Status}}", "baks-postgres").CombinedOutput()
		if err == nil && strings.TrimSpace(string(out)) == "healthy" {
			return nil
		}
		if c, err := dialTCP("127.0.0.1:43132"); err == nil {
			_ = c.Close()
			if tcpOKSince.IsZero() {
				tcpOKSince = time.Now()
			}
			// Accept TCP after 2s even if healthcheck lagging
			if time.Since(tcpOKSince) > 2*time.Second {
				return nil
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	if c, err := dialTCP("127.0.0.1:43132"); err == nil {
		_ = c.Close()
		return nil
	}
	return fmt.Errorf("postgres did not become ready")
}

func buildBinaries(root string) error {
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return err
	}
	targets := []struct {
		out string
		pkg string
	}{
		{"api", "./cmd/api"},
		{"baks", "./cmd/baks"},
		{"agent", "./cmd/agent"},
	}
	for _, t := range targets {
		cmd := exec.Command("go", "build", "-o", filepath.Join(binDir, t.out), t.pkg)
		cmd.Dir = root
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("go build %s: %w", t.pkg, err)
		}
	}
	return nil
}

func pidFile(opts initOptions, name string) string {
	return filepath.Join(opts.DataDir, "run", name+".pid")
}

func logFilePath(opts initOptions, name string) string {
	return filepath.Join(opts.DataDir, "logs", name+".log")
}

func readPID(path string) int {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(raw)))
	return n
}

func startDevProcess(opts initOptions, name, bin string) error {
	pf := pidFile(opts, name)
	if pid := readPID(pf); pid > 0 && processAlive(pid) {
		if !opts.Force {
			fmt.Printf("  [...] %s already running (pid %d)\n", name, pid)
			return nil
		}
		_ = killPID(pid)
		time.Sleep(300 * time.Millisecond)
	}

	lf := logFilePath(opts, name)
	logF, err := os.OpenFile(lf, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}

	cmd := exec.Command(bin)
	cmd.Dir = opts.Root
	cmd.Stdout = logF
	cmd.Stderr = logF
	// New process group so the child survives when the parent shell exits
	// (e.g. agent / CI wrappers that tear down the process group).
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	authRequired := envOr("BAKS_AUTH_REQUIRED", "")
	if authRequired == "" {
		authRequired = readEnvFileValue(opts.EnvFile, "BAKS_AUTH_REQUIRED")
	}
	if authRequired == "" {
		authRequired = "true"
	}
	agentToken := envOr("BAKS_AGENT_TOKEN", "")
	if agentToken == "" {
		agentToken = readEnvFileValue(opts.EnvFile, "BAKS_AGENT_TOKEN")
	}
	allowDevLogin := envOr("BAKS_ALLOW_DEV_LOGIN", "")
	if allowDevLogin == "" {
		allowDevLogin = readEnvFileValue(opts.EnvFile, "BAKS_ALLOW_DEV_LOGIN")
	}
	if allowDevLogin == "" {
		allowDevLogin = "true"
	}
	webhookSecret := envOr("BAKS_GITHUB_WEBHOOK_SECRET", "")
	if webhookSecret == "" {
		webhookSecret = readEnvFileValue(opts.EnvFile, "BAKS_GITHUB_WEBHOOK_SECRET")
	}
	tlsMode := opts.TLSMode
	if tlsMode == "" {
		tlsMode = readEnvFileValue(opts.EnvFile, "BAKS_TLS_MODE")
	}
	if tlsMode == "" {
		tlsMode = "internal"
	}
	baseDomain := opts.BaseDomain
	if baseDomain == "" {
		baseDomain = readEnvFileValue(opts.EnvFile, "BAKS_BASE_DOMAIN")
	}
	if baseDomain == "" {
		baseDomain = "localhost"
	}
	proxyPort := readEnvFileValue(opts.EnvFile, "BAKS_PROXY_PORT")
	httpPort := readEnvFileValue(opts.EnvFile, "BAKS_HTTP_PORT")
	if proxyPort == "" {
		if tlsMode == "acme" {
			proxyPort = "443"
		} else {
			proxyPort = "43180"
		}
	}
	if httpPort == "" {
		if tlsMode == "acme" {
			httpPort = "80"
		} else {
			httpPort = "43181"
		}
	}
	acmeEmail := opts.ACMEEmail
	if acmeEmail == "" {
		acmeEmail = readEnvFileValue(opts.EnvFile, "BAKS_ACME_EMAIL")
	}
	cmd.Env = append(os.Environ(),
		"BAKS_DATABASE_URL="+envOr("BAKS_DATABASE_URL", "postgres://baks:baks@127.0.0.1:43132/baks?sslmode=disable"),
		"BAKS_DATA_DIR="+opts.DataDir,
		"BAKS_AGENT_HOME="+opts.AgentHome,
		"BAKS_API_URL=http://127.0.0.1:43122",
		"BAKS_API_ADDR=:43122",
		"BAKS_AGENT_ADDR=:43123",
		"BAKS_REGISTRY=127.0.0.1:43125",
		"BAKS_PROXY_PORT="+proxyPort,
		"BAKS_HTTP_PORT="+httpPort,
		"BAKS_BASE_DOMAIN="+baseDomain,
		"BAKS_TLS_MODE="+tlsMode,
		"BAKS_ACME_EMAIL="+acmeEmail,
		"BAKS_PUBLIC_URL=http://127.0.0.1:43122",
		"BAKS_DASHBOARD_URL=http://127.0.0.1:43121",
		"BAKS_MODEL_STUB_DIR="+filepath.Join(opts.Root, "examples", "model-stub"),
		"BAKS_AGENT_TOKEN="+agentToken,
		"BAKS_AUTH_REQUIRED="+authRequired,
		"BAKS_ALLOW_DEV_LOGIN="+allowDevLogin,
		"BAKS_GITHUB_WEBHOOK_SECRET="+webhookSecret,
		"DOCKER_BUILDKIT=1",
	)
	if err := cmd.Start(); err != nil {
		_ = logF.Close()
		return err
	}
	if err := os.WriteFile(pf, []byte(strconv.Itoa(cmd.Process.Pid)+"\n"), 0o644); err != nil {
		return err
	}
	// Detach: don't wait; close our log handle (child keeps FD)
	go func() {
		_ = cmd.Wait()
		_ = logF.Close()
	}()

	// Wait until port opens for api/agent
	port := 0
	switch name {
	case "api":
		port = 43122
	case "agent":
		port = 43123
	}
	if port > 0 {
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			if c, err := dialTCP(fmt.Sprintf("127.0.0.1:%d", port)); err == nil {
				_ = c.Close()
				return nil
			}
			time.Sleep(200 * time.Millisecond)
		}
		return fmt.Errorf("%s did not open :%d - see %s", name, port, lf)
	}
	return nil
}

func ensureWebDeps(root string) error {
	web := filepath.Join(root, "apps", "web")
	if _, err := os.Stat(filepath.Join(web, "node_modules")); err == nil {
		return nil
	}
	cmd := exec.Command("npm", "install")
	cmd.Dir = web
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func startWeb(opts initOptions) error {
	pf := pidFile(opts, "web")
	if pid := readPID(pf); pid > 0 && processAlive(pid) {
		if !opts.Force {
			fmt.Printf("  [...] web already running (pid %d)\n", pid)
			return nil
		}
		_ = killPID(pid)
	}
	lf := logFilePath(opts, "web")
	logF, err := os.OpenFile(lf, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	cmd := exec.Command("npm", "run", "dev", "--", "-p", "43121", "-H", "127.0.0.1")
	cmd.Dir = filepath.Join(opts.Root, "apps", "web")
	cmd.Stdout = logF
	cmd.Stderr = logF
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Env = append(os.Environ(), "NEXT_PUBLIC_BAKS_API_URL=http://127.0.0.1:43122")
	if err := cmd.Start(); err != nil {
		_ = logF.Close()
		return err
	}
	_ = os.WriteFile(pf, []byte(strconv.Itoa(cmd.Process.Pid)+"\n"), 0o644)
	go func() {
		_ = cmd.Wait()
		_ = logF.Close()
	}()
	return nil
}

func waitForAgent(timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	client := httpClient(2 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get("http://127.0.0.1:43122/v1/status")
		if err == nil {
			var st struct {
				Agent string `json:"agent"`
			}
			_ = json.NewDecoder(resp.Body).Decode(&st)
			resp.Body.Close()
			if strings.Contains(strings.ToLower(st.Agent), "connected") {
				fmt.Println("  [ok] agent connected to control plane")
				return
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	fmt.Println("  [warn] agent not yet connected - check logs in data dir")
}

func writeSystemdUnits(opts initOptions) error {
	dir := filepath.Join(opts.DataDir, "systemd")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	type unitData struct {
		Root, DataDir, AgentHome, Bin string
	}
	apiUnit := `[Unit]
Description=Cloud with Baks API
After=network.target docker.service
Wants=docker.service

[Service]
Type=simple
WorkingDirectory={{.Root}}
EnvironmentFile=-{{.DataDir}}/baks.env
ExecStart={{.Bin}}/api
Restart=on-failure
RestartSec=2

[Install]
WantedBy=multi-user.target
`
	agentUnit := `[Unit]
Description=Cloud with Baks Agent
After=network.target docker.service baks-api.service
Wants=docker.service
Requires=baks-api.service

[Service]
Type=simple
WorkingDirectory={{.Root}}
EnvironmentFile=-{{.DataDir}}/baks.env
Environment=DOCKER_BUILDKIT=1
ExecStart={{.Bin}}/agent
Restart=on-failure
RestartSec=2

[Install]
WantedBy=multi-user.target
`
	data := unitData{Root: opts.Root, DataDir: opts.DataDir, AgentHome: opts.AgentHome, Bin: filepath.Join(opts.Root, "bin")}
	for _, item := range []struct {
		name string
		tmpl string
	}{
		{"baks-api.service", apiUnit},
		{"baks-agent.service", agentUnit},
	} {
		t, err := template.New("u").Parse(item.tmpl)
		if err != nil {
			return err
		}
		f, err := os.Create(filepath.Join(dir, item.name))
		if err != nil {
			return err
		}
		if err := t.Execute(f, data); err != nil {
			f.Close()
			return err
		}
		f.Close()
	}
	readme := fmt.Sprintf(`# systemd (optional production-ish mode)

Units written by: baks init --systemd

  sudo cp %s/*.service /etc/systemd/system/
  sudo systemctl daemon-reload
  sudo systemctl enable --now baks-api baks-agent

Dev mode (default baks init) uses background PIDs under %s/run instead.
`, dir, opts.DataDir)
	return os.WriteFile(filepath.Join(dir, "README.md"), []byte(readme), 0o644)
}

func printNextSteps(opts initOptions, webStarted bool) {
	cli := filepath.Join(opts.Root, "bin", "baks")
	caPath := filepath.Join(opts.AgentHome, "caddy", "data", "caddy", "pki", "authorities", "local", "root.crt")
	fmt.Println()
	fmt.Println("Next steps")
	fmt.Println("----------")
	fmt.Printf("  source %s\n", opts.EnvFile)
	fmt.Printf("  %s doctor\n", cli)
	fmt.Println("  Open dashboard http://127.0.0.1:43121 and Sign in (email + name)")
	fmt.Printf("  or: %s login --email you@example.com --name You\n", cli)
	fmt.Println("  Deploy example hello from the dashboard")
	fmt.Printf("  or: %s deploy --name hello --dir examples/hello\n", cli)
	fmt.Println("  open http://hello.localhost:43181   # HTTP demo, no cert warning")
	fmt.Println()
	fmt.Println("URLs")
	fmt.Println("----")
	fmt.Println("  API health:  http://127.0.0.1:43122/health")
	fmt.Println("  API status:  http://127.0.0.1:43122/v1/status")
	if webStarted {
		fmt.Println("  Dashboard:   http://127.0.0.1:43121")
	} else {
		fmt.Println("  Dashboard:   http://127.0.0.1:43121  (start: cd apps/web && npm run dev -- -p 43121)")
	}
	fmt.Println("  App HTTP:    http://<slug>.localhost:43181  (open this; no cert warning)")
	fmt.Println("  App HTTPS:   https://<slug>.localhost:43180")
	fmt.Println()
	fmt.Println("Trust the demo certificate (HTTPS only)")
	fmt.Println("---------------------------------------")
	fmt.Println("  Prefer the HTTP demo URL above for day-one browsing.")
	fmt.Println("  Browsers may warn on HTTPS (local CA, not Let's Encrypt).")
	fmt.Println("  Quick probe:  curl -k https://hello.localhost:43180")
	fmt.Printf("  Or trust CA:  %s\n", caPath)
	fmt.Println()
	fmt.Printf("Logs: %s/logs/{api,agent,web}.log\n", opts.DataDir)
	fmt.Printf("PIDs: %s/run/*.pid\n", opts.DataDir)
	if opts.Mode == "systemd" {
		fmt.Printf("Units: %s/systemd/ (see README there)\n", opts.DataDir)
	}
}
