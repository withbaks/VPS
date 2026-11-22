package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudwithbaks/baks/internal/paths"
	"github.com/cloudwithbaks/baks/internal/store"
)

const Version = "0.14.0"

type Config struct {
	APIURL       string
	AgentID      string
	AgentToken   string
	WorkDir      string
	Registry     string // 127.0.0.1:43125
	ProxyPort    int
	HTTPPort     int // optional plaintext port when TLS enabled
	BaseDomain   string
	TLSMode      string // internal | off | acme
	ACMEEmail    string
	ListenAddr   string // local HTTP for logs, e.g. :43123
	PollInterval time.Duration
}

type Daemon struct {
	cfg      Config
	client   *http.Client
	proxy    *Proxy
	hostPort map[string]int
	nextPort int
}

type deployJob struct {
	ID         string             `json:"id"`
	AppID      string             `json:"appId"`
	AppName    string             `json:"appName"`
	AppSlug    string             `json:"appSlug"`
	Status     string             `json:"status"`
	Kind       string             `json:"kind"`
	Commit     string             `json:"commit"`
	Message    string             `json:"message"`
	ArtifactID string             `json:"artifactId"`
	Image      string             `json:"image"`
	Port       int                `json:"port"`
	HealthPath string             `json:"healthPath"`
	Env          map[string]string  `json:"env"`
	Services     []store.AppService `json:"services,omitempty"`
	Replicas     int                `json:"replicas,omitempty"`
	ScaleService string             `json:"scaleService,omitempty"`
	Strategy      string    `json:"strategy,omitempty"`
	PreviousImage string    `json:"previousImage,omitempty"`
	BatchSize     int       `json:"batchSize,omitempty"`
	Git           *gitSource `json:"git,omitempty"`
}

type gitSource struct {
	Repo     string `json:"repo"`
	Ref      string `json:"ref"`
	CloneURL string `json:"cloneURL"`
	Fixture  bool   `json:"fixture"`
}

func Banner() string {
	return "Cloud with Baks agent " + Version
}

func Status() string {
	return "ready — Docker + Caddy reconciliation enabled"
}

func Run(cfg Config) error {
	if cfg.APIURL == "" {
		cfg.APIURL = "http://127.0.0.1:43122"
	}
	cfg.APIURL = strings.TrimRight(cfg.APIURL, "/")
	if cfg.AgentID == "" {
		cfg.AgentID = "agent_local"
	}
	if cfg.WorkDir == "" {
		cfg.WorkDir = paths.DefaultAgentHome()
	}
	if cfg.Registry == "" {
		cfg.Registry = "127.0.0.1:43125"
	}
	cfg.TLSMode = normalizeTLSMode(cfg.TLSMode)
	if cfg.TLSMode == TLSModeACME {
		if err := ValidateACMEBaseDomain(cfg.BaseDomain); err != nil {
			return err
		}
		if cfg.ProxyPort == 0 {
			cfg.ProxyPort = 443
		}
		if cfg.HTTPPort == 0 {
			cfg.HTTPPort = 80
		}
	} else {
		if cfg.BaseDomain == "" {
			cfg.BaseDomain = "localhost"
		}
		if cfg.ProxyPort == 0 {
			cfg.ProxyPort = 43180
		}
		if cfg.HTTPPort == 0 && cfg.TLSMode != TLSModeOff {
			cfg.HTTPPort = cfg.ProxyPort + 1
		}
	}
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = ":43123"
	}
	if cfg.PollInterval == 0 {
		cfg.PollInterval = 2 * time.Second
	}

	if err := os.MkdirAll(cfg.WorkDir, 0o755); err != nil {
		return err
	}

	d := &Daemon{
		cfg:    cfg,
		client: &http.Client{Timeout: 60 * time.Second},
		proxy: NewProxyOpts(ProxyOpts{
			Dir:        filepath.Join(cfg.WorkDir, "caddy"),
			ListenPort: cfg.ProxyPort,
			HTTPPort:   cfg.HTTPPort,
			BaseDomain: cfg.BaseDomain,
			TLSMode:    cfg.TLSMode,
			ACMEEmail:  cfg.ACMEEmail,
		}),
		hostPort: make(map[string]int),
		nextPort: 43200,
	}

	log.Println(Banner())
	log.Printf("control plane: %s", cfg.APIURL)
	log.Printf("work dir: %s", cfg.WorkDir)
	log.Printf("registry: %s (local, HTTP)", cfg.Registry)
	switch cfg.TLSMode {
	case TLSModeOff:
		log.Printf("edge: http://*.%s:%d (TLS off)", cfg.BaseDomain, cfg.ProxyPort)
	case TLSModeACME:
		log.Printf("edge: https://*.%s (TLS mode=acme, https=%d http=%d)", cfg.BaseDomain, cfg.ProxyPort, cfg.HTTPPort)
		if cfg.ACMEEmail != "" {
			log.Printf("acme email: %s", cfg.ACMEEmail)
		} else {
			log.Printf("warning: BAKS_ACME_EMAIL unset - set it for Let's Encrypt account recovery")
		}
	default:
		log.Printf("edge: https://*.%s:%d (TLS mode=internal - Caddy local CA)", cfg.BaseDomain, cfg.ProxyPort)
		log.Printf("trust CA: curl --cacert %s …  (or curl -k for demos)", d.proxy.CARootPath())
	}
	log.Printf("agent HTTP (logs): %s", cfg.ListenAddr)

	if err := ensureRegistry(cfg.Registry); err != nil {
		log.Printf("warning: local registry not ready yet: %v (will retry on deploy)", err)
	}
	if err := d.proxy.Ensure(); err != nil {
		return fmt.Errorf("caddy: %w", err)
	}

	go d.serveLocalHTTP()

	hostname, _ := os.Hostname()
	go d.heartbeatLoop(hostname)

	// Restore / refresh proxy routes (incl. custom domains) from control plane.
	go d.reconcileRoutesLoop()
	// Provision / destroy managed Postgres + Redis + model sidecars.
	go d.reconcileAddonsLoop()
	// Sample Docker CPU / memory / restarts for managed apps.
	go d.metricsLoop()

	log.Println("agent online — polling for deploy jobs")
	for {
		job, err := d.nextJob()
		if err != nil {
			log.Printf("poll error: %v", err)
			time.Sleep(cfg.PollInterval)
			continue
		}
		if job == nil {
			time.Sleep(cfg.PollInterval)
			continue
		}
		log.Printf("claimed %s %s for app %s", job.Kind, job.ID, job.AppName)
		if err := d.handleJob(job); err != nil {
			log.Printf("deploy %s failed: %v", job.ID, err)
			_ = d.report(job.ID, map[string]any{
				"status":  "failed",
				"message": err.Error(),
			})
		}
	}
}

func (d *Daemon) listenURL() string {
	addr := d.cfg.ListenAddr
	if strings.HasPrefix(addr, ":") {
		return "http://127.0.0.1" + addr
	}
	return "http://" + addr
}

func (d *Daemon) serveLocalHTTP() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","service":"baks-agent"}`))
	})
	mux.HandleFunc("GET /v1/logs", d.handleLogs)
	mux.HandleFunc("GET /v1/metrics", d.handleLocalMetrics)
	log.Printf("agent log server listening on %s", d.cfg.ListenAddr)
	if err := http.ListenAndServe(d.cfg.ListenAddr, mux); err != nil {
		log.Printf("agent log server error: %v", err)
	}
}

func (d *Daemon) handleLocalMetrics(w http.ResponseWriter, r *http.Request) {
	samples, err := collectDockerMetrics()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"samples":  samples,
		"interval": metricsInterval.String(),
		"note":     "Live Docker stats from this agent (also posted to the control plane).",
	})
}

func (d *Daemon) handleLogs(w http.ResponseWriter, r *http.Request) {
	container := r.URL.Query().Get("container")
	if container == "" {
		http.Error(w, "container query required", http.StatusBadRequest)
		return
	}
	tail := r.URL.Query().Get("tail")
	if tail == "" {
		tail = "100"
	}
	follow := r.URL.Query().Get("follow") == "1" || r.URL.Query().Get("follow") == "true"

	args := []string{"logs", "--tail", tail}
	if follow {
		args = append(args, "-f")
	}
	args = append(args, container)

	cmd := newDockerCmd(args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 4096)
	for {
		n, readErr := stdout.Read(buf)
		if n > 0 {
			_, _ = w.Write(buf[:n])
			if flusher != nil {
				flusher.Flush()
			}
		}
		if readErr != nil {
			break
		}
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
}

func (d *Daemon) reconcileRoutesLoop() {
	time.Sleep(1 * time.Second)
	t := time.NewTicker(8 * time.Second)
	defer t.Stop()
	for {
		d.reconcileRoutes()
		<-t.C
	}
}

func (d *Daemon) reconcileRoutes() {
	resp, err := d.doJSON(http.MethodGet, "/v1/agent/apps?previews=1", nil)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return
	}
	var body struct {
		Apps []struct {
			Slug          string             `json:"slug"`
			HostPort      int                `json:"hostPort"`
			ReplicaPorts  []int              `json:"replicaPorts"`
			Replicas      int                `json:"replicas"`
			Status        string             `json:"status"`
			CustomDomains []string           `json:"customDomains"`
			Services      []store.AppService `json:"services"`
		} `json:"apps"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return
	}
	for _, app := range body.Apps {
		if app.Status == "destroyed" || app.Status == "destroying" {
			continue
		}
		// Only reconcile when running. During deploy/scale the DB still has the
		// previous replicaPorts; rewriting Caddy from that would undo drain.
		if app.Status != "running" {
			continue
		}
		if len(app.Services) > 0 {
			for _, svc := range app.Services {
				ports := svc.ReplicaPorts
				if len(ports) == 0 && svc.HostPort > 0 {
					ports = []int{svc.HostPort}
				}
				for i, p := range ports {
					key := portKey(app.Slug, svc.Name, i+1)
					d.hostPort[key] = p
					if p >= d.nextPort {
						d.nextPort = p + 1
					}
				}
				if !svc.Public || len(ports) == 0 {
					continue
				}
				routeSlug := publicRouteSlug(app.Slug, svc)
				var domains []string
				if svc.Primary {
					domains = app.CustomDomains
				}
				if err := d.proxy.SetRoute(routeSlug, ports, domains); err != nil {
					log.Printf("reconcile route %s: %v", routeSlug, err)
				}
			}
			continue
		}
		ports := app.ReplicaPorts
		if len(ports) == 0 && app.HostPort > 0 {
			ports = []int{app.HostPort}
		}
		for i, p := range ports {
			key := portKey(app.Slug, "", i+1)
			d.hostPort[key] = p
			if p >= d.nextPort {
				d.nextPort = p + 1
			}
		}
		if len(ports) > 0 {
			if err := d.proxy.SetRoute(app.Slug, ports, app.CustomDomains); err != nil {
				log.Printf("reconcile route %s: %v", app.Slug, err)
			}
		}
	}
}

func (d *Daemon) authorize(req *http.Request) {
	if d.cfg.AgentToken != "" {
		req.Header.Set("Authorization", "Bearer "+d.cfg.AgentToken)
	}
}

func (d *Daemon) doJSON(method, path string, body []byte) (*http.Response, error) {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, d.cfg.APIURL+path, rdr)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	d.authorize(req)
	return d.client.Do(req)
}

func (d *Daemon) heartbeatLoop(hostname string) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for {
		body, _ := json.Marshal(map[string]string{
			"id":        d.cfg.AgentID,
			"hostname":  hostname,
			"version":   Version,
			"listenUrl": d.listenURL(),
		})
		resp, err := d.doJSON(http.MethodPost, "/v1/agent/heartbeat", body)
		if err != nil {
			log.Printf("heartbeat failed: %v", err)
		} else {
			resp.Body.Close()
		}
		<-t.C
	}
}

func (d *Daemon) nextJob() (*deployJob, error) {
	resp, err := d.doJSON(http.MethodGet, "/v1/agent/jobs/next", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("next job: %s %s", resp.Status, string(b))
	}
	var job deployJob
	if err := json.NewDecoder(resp.Body).Decode(&job); err != nil {
		return nil, err
	}
	if job.Kind == "" {
		job.Kind = "deploy"
	}
	return &job, nil
}

func (d *Daemon) report(deployID string, payload map[string]any) error {
	body, _ := json.Marshal(payload)
	resp, err := d.doJSON(http.MethodPost, "/v1/agent/deploys/"+deployID+"/events", body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("report: %s %s", resp.Status, string(b))
	}
	return nil
}

func (d *Daemon) handleJob(job *deployJob) error {
	switch job.Kind {
	case "rollback", "restart":
		return d.handleRollback(job)
	case "scale":
		return d.handleScale(job)
	case "destroy":
		return d.handleDestroy(job)
	default:
		return d.handleDeploy(job)
	}
}

func (d *Daemon) jobSlug(job *deployJob) string {
	if job.AppSlug != "" {
		return slugify(job.AppSlug)
	}
	return slugify(job.AppName)
}

func (d *Daemon) handleDestroy(job *deployJob) error {
	slug := d.jobSlug(job)
	_ = d.report(job.ID, map[string]any{
		"status":  "starting",
		"message": "Tearing down preview containers and routes for " + slug,
	})

	// Multi-service: stop replica + legacy containers and remove public routes.
	if len(job.Services) > 0 {
		for _, svc := range job.Services {
			d.drainExtraReplicas(slug, svc.Name, 0)
			dockerStopRemove(legacyContainerName(slug, svc.Name))
			routeSlug := publicRouteSlug(slug, svc)
			_ = d.proxy.RemoveRoute(routeSlug)
			delete(d.hostPort, slug+"/"+svc.Name)
		}
	} else {
		d.drainExtraReplicas(slug, "", 0)
		dockerStopRemove(legacyContainerName(slug, ""))
		_ = d.proxy.RemoveRoute(slug)
		delete(d.hostPort, slug)
	}

	// Also sweep any leftover containers labeled for this app slug.
	_, _ = runCmd("bash", "-lc", fmt.Sprintf(
		`docker ps -aq --filter label=baks.app=%s --filter label=baks.managed=true | xargs -r docker rm -f`,
		slug,
	))

	return d.report(job.ID, map[string]any{
		"status":  "destroyed",
		"message": "Destroyed " + slug + " — routes and containers removed",
		"url":     "",
	})
}

func (d *Daemon) handleRollback(job *deployJob) error {
	if len(job.Services) > 0 {
		return d.handleMultiRollback(job)
	}
	slug := d.jobSlug(job)
	image := job.Image
	if image == "" {
		return fmt.Errorf("rollback missing previous image")
	}

	action := "Rolling back"
	doneMsg := "Rolled back — live at "
	if job.Kind == "restart" {
		action = "Restarting"
		doneMsg = "Restarted with updated env — live at "
	}
	replicas := jobReplicas(job)
	strategy := jobStrategy(job)
	_ = d.report(job.ID, map[string]any{
		"status":          "starting",
		"message":         fmt.Sprintf("%s image %s (%d replica(s), %s)", action, image, replicas, strategy),
		"image":           image,
		"strategy":        strategy,
		"replicasTotal":   replicas,
		"replicasUpdated": 0,
		"step":            "starting",
	})

	if err := dockerPull(image); err != nil {
		log.Printf("pull warning (may already be local): %v", err)
	}
	if err := ensureDockerNetwork(dockerNetwork); err != nil {
		return err
	}

	health := job.HealthPath
	if health == "" {
		health = "/health"
	}
	result, err := d.reconcileReplicas(replicaPlan{
		Slug:          slug,
		Service:       "",
		Image:         image,
		PreviousImage: job.PreviousImage,
		ContainerPort: job.Port,
		HealthPath:    health,
		Env:           job.Env,
		Replicas:      replicas,
		Public:        true,
		Primary:       true,
		Domains:       d.fetchCustomDomains(slug),
		Strategy:      strategy,
		BatchSize:     job.BatchSize,
		DeployID:      job.ID,
	})
	if err != nil {
		return err
	}
	publicURL := d.proxy.AppURL(slug)
	return d.report(job.ID, map[string]any{
		"status":          "running",
		"message":         doneMsg + publicURL,
		"url":             publicURL,
		"image":           image,
		"container":       result.Containers[0],
		"hostPort":        result.Ports[0],
		"replicas":        replicas,
		"replicaPorts":    result.Ports,
		"containers":      result.Containers,
		"strategy":        strategy,
		"replicasUpdated": replicas,
		"replicasTotal":   replicas,
		"step":            "complete",
	})
}

func (d *Daemon) fetchCustomDomains(slug string) []string {
	resp, err := d.doJSON(http.MethodGet, "/v1/agent/apps/"+slug, nil)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil
	}
	var app struct {
		CustomDomains []string `json:"customDomains"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&app); err != nil {
		return nil
	}
	return app.CustomDomains
}

func (d *Daemon) handleDeploy(job *deployJob) error {
	slug := d.jobSlug(job)
	tag := strings.TrimPrefix(job.ID, "dep_")
	if len(tag) > 12 {
		tag = tag[:12]
	}
	image := fmt.Sprintf("%s/baks/%s:%s", d.cfg.Registry, slug, tag)

	_ = d.report(job.ID, map[string]any{
		"status":  "building",
		"message": "Preparing build context",
	})

	srcDir, err := d.materializeSource(job)
	if err != nil {
		return err
	}

	if len(job.Services) > 0 {
		return d.handleMultiDeploy(job, srcDir)
	}

	_ = d.report(job.ID, map[string]any{
		"status":  "building",
		"message": "Building image with BuildKit: " + image,
	})

	if err := ensureRegistry(d.cfg.Registry); err != nil {
		return fmt.Errorf("registry: %w", err)
	}
	if err := dockerBuild(srcDir, image); err != nil {
		return err
	}
	if err := dockerPush(image); err != nil {
		return fmt.Errorf("push to local registry: %w", err)
	}

	replicas := jobReplicas(job)
	strategy := jobStrategy(job)
	_ = d.report(job.ID, map[string]any{
		"status":          "starting",
		"message":         fmt.Sprintf("Starting %d replica(s) (%s)", replicas, strategy),
		"image":           image,
		"strategy":        strategy,
		"replicasTotal":   replicas,
		"replicasUpdated": 0,
		"step":            "starting",
	})

	health := job.HealthPath
	if health == "" {
		health = "/health"
	}
	result, err := d.reconcileReplicas(replicaPlan{
		Slug:          slug,
		Service:       "",
		Image:         image,
		PreviousImage: job.PreviousImage,
		ContainerPort: job.Port,
		HealthPath:    health,
		Env:           job.Env,
		Replicas:      replicas,
		Public:        true,
		Primary:       true,
		Domains:       d.fetchCustomDomains(slug),
		Strategy:      strategy,
		BatchSize:     job.BatchSize,
		DeployID:      job.ID,
	})
	if err != nil {
		return err
	}
	publicURL := d.proxy.AppURL(slug)

	proxyHealth := publicURL + health
	insecureTLS := d.cfg.TLSMode == TLSModeInternal
	if err := httpProbe(proxyHealth, 15*time.Second, insecureTLS); err != nil {
		log.Printf("warning: proxy probe: %v (direct container OK)", err)
	}

	msg := "Deploy live at " + publicURL
	if replicas > 1 {
		msg = fmt.Sprintf("Deploy live at %s (%d replicas, %s)", publicURL, replicas, strategy)
	}
	return d.report(job.ID, map[string]any{
		"status":          "running",
		"message":         msg,
		"url":             publicURL,
		"image":           image,
		"container":       result.Containers[0],
		"hostPort":        result.Ports[0],
		"replicas":        replicas,
		"replicaPorts":    result.Ports,
		"containers":      result.Containers,
		"strategy":        strategy,
		"replicasUpdated": replicas,
		"replicasTotal":   replicas,
		"step":            "complete",
	})
}

func (d *Daemon) allocatePort(slug string) int {
	if p, ok := d.hostPort[slug]; ok {
		return p
	}
	p := d.nextPort
	d.nextPort++
	d.hostPort[slug] = p
	return p
}

func (d *Daemon) materializeSource(job *deployJob) (string, error) {
	dest := filepath.Join(d.cfg.WorkDir, "builds", job.ID)
	_ = os.RemoveAll(dest)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", err
	}

	if job.Git != nil && job.Git.CloneURL != "" {
		return d.cloneGitSource(job, dest)
	}
	if strings.HasPrefix(job.ArtifactID, "git:") {
		return "", fmt.Errorf("git deploy missing clone instructions from control plane")
	}

	if strings.HasPrefix(job.ArtifactID, "path:") {
		src := strings.TrimPrefix(job.ArtifactID, "path:")
		if err := copyDir(src, dest); err != nil {
			return "", err
		}
		return dest, nil
	}

	req, err := http.NewRequest(http.MethodGet, d.cfg.APIURL+"/v1/artifacts/"+job.ArtifactID, nil)
	if err != nil {
		return "", err
	}
	d.authorize(req)
	resp, err := d.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("download artifact: %s %s", resp.Status, string(b))
	}
	tarPath := filepath.Join(d.cfg.WorkDir, job.ID+".tar.gz")
	f, err := os.Create(tarPath)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return "", err
	}
	f.Close()

	if _, err := runCmd("tar", "-xzf", tarPath, "-C", dest); err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(dest, "Dockerfile")); err != nil {
		entries, _ := os.ReadDir(dest)
		if len(entries) == 1 && entries[0].IsDir() {
			dest = filepath.Join(dest, entries[0].Name())
		}
	}
	// Multi-service manifests may omit a root Dockerfile.
	hasManifest := false
	for _, name := range []string{"baks.toml", "baks.yaml", "baks.yml"} {
		if _, err := os.Stat(filepath.Join(dest, name)); err == nil {
			hasManifest = true
			break
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "Dockerfile")); err != nil && !hasManifest {
		return "", fmt.Errorf("no Dockerfile found in uploaded source")
	}
	return dest, nil
}

func (d *Daemon) cloneGitSource(job *deployJob, dest string) (string, error) {
	_ = d.report(job.ID, map[string]any{
		"status":  "building",
		"message": fmt.Sprintf("Cloning %s @ %s", job.Git.Repo, job.Git.Ref),
	})
	cloneURL := job.Git.CloneURL
	ref := job.Git.Ref
	if ref == "" {
		ref = "main"
	}

	// Shallow clone then checkout ref (branch or SHA).
	if _, err := runCmd("git", "clone", "--depth", "1", "--no-single-branch", cloneURL, dest); err != nil {
		// Retry without depth for arbitrary SHAs / bare fixture quirks.
		_ = os.RemoveAll(dest)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return "", err
		}
		if _, err := runCmd("git", "clone", cloneURL, dest); err != nil {
			return "", fmt.Errorf("git clone: %w", err)
		}
	}
	if _, err := runCmd("git", "-C", dest, "fetch", "--depth", "1", "origin", ref); err != nil {
		// fetch may fail for already-present default branch; try checkout anyway
		log.Printf("git fetch warning: %v", err)
	}
	if _, err := runCmd("git", "-C", dest, "checkout", ref); err != nil {
		// For SHA after shallow clone, try unshallow + checkout
		_, _ = runCmd("git", "-C", dest, "fetch", "--unshallow")
		if _, err2 := runCmd("git", "-C", dest, "checkout", ref); err2 != nil {
			if job.Git.Fixture {
				log.Printf("fixture: checkout %s failed (%v); falling back to HEAD", ref, err2)
				_ = d.report(job.ID, map[string]any{
					"status":  "building",
					"message": fmt.Sprintf("Fixture fallback: ref %s missing, using HEAD", ref),
				})
			} else {
				return "", fmt.Errorf("git checkout %s: %v (also: %v)", ref, err, err2)
			}
		}
	}
	hasManifest := false
	for _, name := range []string{"baks.toml", "baks.yaml", "baks.yml"} {
		if _, err := os.Stat(filepath.Join(dest, name)); err == nil {
			hasManifest = true
			break
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "Dockerfile")); err != nil && !hasManifest {
		return "", fmt.Errorf("no Dockerfile found in cloned repo %s", job.Git.Repo)
	}
	return dest, nil
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == ".git" || strings.HasPrefix(rel, ".git"+string(os.PathSeparator)) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
}

func slugify(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	prevDash := false
	for _, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return "app"
	}
	if len(s) > 48 {
		s = s[:48]
	}
	return s
}
