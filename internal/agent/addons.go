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
)

const dockerNetwork = "baks-net"

type agentAddon struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	Container string `json:"container"`
	HostPort  int    `json:"hostPort"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Database  string `json:"database"`
	Image     string `json:"image"`
	Message   string `json:"message"`
}

func ensureDockerNetwork(name string) error {
	// Some cloud / nftables hosts drop bridge ICC when bridge-nf-call-iptables=1.
	// Disable that filter so app containers can reach addon sidecars on baks-net.
	ensureBridgeICC()
	if _, err := runCmd("docker", "network", "inspect", name); err == nil {
		return nil
	}
	_, err := runCmd("docker", "network", "create",
		"--opt", "com.docker.network.bridge.enable_icc=true",
		name,
	)
	return err
}

func ensureBridgeICC() {
	// Best-effort: disable bridge→iptables filtering that blocks same-bridge ICC.
	if _, err := runCmd("sysctl", "-w", "net.bridge.bridge-nf-call-iptables=0"); err != nil {
		_, _ = runCmd("sudo", "sysctl", "-w", "net.bridge.bridge-nf-call-iptables=0")
	}
}

func (d *Daemon) reconcileAddonsLoop() {
	time.Sleep(2 * time.Second)
	t := time.NewTicker(4 * time.Second)
	defer t.Stop()
	for {
		d.reconcileAddons()
		<-t.C
	}
}

func (d *Daemon) reconcileAddons() {
	if err := ensureDockerNetwork(dockerNetwork); err != nil {
		log.Printf("addon network: %v", err)
		return
	}
	resp, err := d.client.Get(d.cfg.APIURL + "/v1/agent/addons")
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return
	}
	var body struct {
		Addons  []agentAddon `json:"addons"`
		Network string       `json:"network"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return
	}
	for _, a := range body.Addons {
		switch a.Status {
		case "destroying":
			d.destroyAddon(a)
		case "pending", "provisioning", "running", "failed":
			if err := d.ensureAddon(a); err != nil {
				log.Printf("addon %s: %v", a.Slug, err)
				_ = d.reportAddon(a.ID, map[string]any{
					"status":  "failed",
					"message": err.Error(),
				})
			}
		}
	}
}

func (d *Daemon) reportAddon(id string, payload map[string]any) error {
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, d.cfg.APIURL+"/v1/agent/addons/"+id+"/events", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("addon report: %s %s", resp.Status, string(b))
	}
	return nil
}

func (d *Daemon) destroyAddon(a agentAddon) {
	name := a.Container
	if name == "" {
		name = "baks-addon-" + a.Slug
	}
	dockerStopRemove(name)
	vol := name + "-data"
	_, _ = runCmd("docker", "volume", "rm", "-f", vol)
	if a.Type == "model" {
		_ = d.proxy.RemoveRoute("model-" + a.Slug)
	}
	_ = d.reportAddon(a.ID, map[string]any{
		"status":    "destroyed",
		"message":   "Sidecar removed",
		"container": "",
	})
	log.Printf("destroyed addon %s (%s)", a.Slug, a.Type)
}

func (d *Daemon) ensureAddon(a agentAddon) error {
	name := a.Container
	if name == "" {
		name = "baks-addon-" + a.Slug
	}
	image := a.Image
	if image == "" {
		switch a.Type {
		case "postgres":
			image = "postgres:16-alpine"
		case "redis":
			image = "redis:7-alpine"
		case "model":
			image = "baks-model-stub:local"
		default:
			return fmt.Errorf("unknown addon type %s", a.Type)
		}
	}

	running, _ := runCmd("docker", "inspect", "-f", "{{.State.Running}}", name)
	if strings.TrimSpace(running) == "true" {
		if a.Type == "model" && a.HostPort > 0 {
			_ = d.proxy.SetRoute("model-"+a.Slug, []int{a.HostPort}, nil)
		}
		if a.Status != "running" {
			_ = d.reportAddon(a.ID, map[string]any{
				"status":    "running",
				"message":   "Sidecar healthy",
				"container": name,
				"hostPort":  a.HostPort,
				"image":     image,
			})
		}
		return nil
	}

	_ = d.reportAddon(a.ID, map[string]any{
		"status":  "provisioning",
		"message": "Pulling " + image,
		"image":   image,
	})

	if a.Type == "model" {
		if err := ensureModelImage(image); err != nil {
			return err
		}
	} else if err := dockerPull(image); err != nil {
		log.Printf("addon pull warning: %v", err)
	}

	dockerStopRemove(name)
	vol := name + "-data"
	_, _ = runCmd("docker", "volume", "create", vol)

	args := []string{
		"run", "-d",
		"--name", name,
		"--restart", "unless-stopped",
		"--network", dockerNetwork,
		"--network-alias", name,
		"--label", "baks.addon=" + a.Slug,
		"--label", "baks.addon.type=" + a.Type,
		"--label", "baks.managed=true",
		"-v", vol + ":/data",
	}

	switch a.Type {
	case "postgres":
		db := a.Database
		if db == "" {
			db = "app"
		}
		user := a.Username
		if user == "" {
			user = "baks"
		}
		args = append(args,
			"-e", "POSTGRES_USER="+user,
			"-e", "POSTGRES_PASSWORD="+a.Password,
			"-e", "POSTGRES_DB="+db,
			"-e", "PGDATA=/data/pgdata",
			"-p", fmt.Sprintf("127.0.0.1:%d:5432", a.HostPort),
			image,
		)
	case "redis":
		args = append(args,
			"-p", fmt.Sprintf("127.0.0.1:%d:6379", a.HostPort),
			image,
			"redis-server", "--requirepass", a.Password, "--dir", "/data",
		)
	case "model":
		args = append(args,
			"-e", "PORT=8080",
			"-e", "BAKS_MODEL_NAME=baks-demo-tiny",
			"-p", fmt.Sprintf("127.0.0.1:%d:8080", a.HostPort),
			image,
		)
	default:
		return fmt.Errorf("unsupported addon type %s", a.Type)
	}

	if _, err := runCmd("docker", args...); err != nil {
		return err
	}

	if err := waitAddonReady(a.Type, name, a.Username, a.Password, a.Database, 60*time.Second); err != nil {
		logs, _ := dockerLogs(name, 40)
		return fmt.Errorf("%w\n%s", err, logs)
	}

	if a.Type == "model" && a.HostPort > 0 {
		if err := d.proxy.SetRoute("model-"+a.Slug, []int{a.HostPort}, nil); err != nil {
			log.Printf("model route warning: %v", err)
		}
	}

	msg := fmt.Sprintf("%s sidecar ready on baks-net as %s", a.Type, name)
	if a.Type == "model" {
		msg = fmt.Sprintf("Model stub ready — internal http://%s:8080, public via model-%s.%s", name, a.Slug, d.cfg.BaseDomain)
	}
	_ = d.reportAddon(a.ID, map[string]any{
		"status":    "running",
		"message":   msg,
		"container": name,
		"hostPort":  a.HostPort,
		"image":     image,
	})
	log.Printf("addon %s (%s) running", a.Slug, a.Type)
	return nil
}

func ensureModelImage(image string) error {
	if _, err := runCmd("docker", "image", "inspect", image); err == nil {
		return nil
	}
	ctx := modelStubContext()
	if ctx == "" {
		return fmt.Errorf("model image %s not found locally and no model-stub Dockerfile context (set BAKS_MODEL_STUB_DIR)", image)
	}
	log.Printf("building model image %s from %s", image, ctx)
	_, err := runCmd("docker", "build", "-t", image, ctx)
	return err
}

func modelStubContext() string {
	if v := strings.TrimSpace(os.Getenv("BAKS_MODEL_STUB_DIR")); v != "" {
		if _, err := os.Stat(filepath.Join(v, "Dockerfile")); err == nil {
			return v
		}
	}
	candidates := []string{
		"examples/model-stub",
		filepath.Join("..", "examples", "model-stub"),
		"/workspace/examples/model-stub",
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append([]string{
			filepath.Join(wd, "examples", "model-stub"),
			filepath.Join(wd, "..", "examples", "model-stub"),
		}, candidates...)
	}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "Dockerfile")); err == nil {
			abs, err := filepath.Abs(c)
			if err == nil {
				return abs
			}
			return c
		}
	}
	return ""
}

func waitAddonReady(addonType, container, user, password, database string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var last error
	for time.Now().Before(deadline) {
		running, _ := runCmd("docker", "inspect", "-f", "{{.State.Running}}", container)
		if running != "true" {
			last = fmt.Errorf("container not running")
			time.Sleep(1 * time.Second)
			continue
		}
		switch addonType {
		case "postgres":
			if database == "" {
				database = "app"
			}
			if user == "" {
				user = "baks"
			}
			_, err := runCmd("docker", "exec", container, "pg_isready", "-U", user, "-d", database)
			if err == nil {
				return nil
			}
			last = err
		case "redis":
			args := []string{"exec", container, "redis-cli"}
			if password != "" {
				args = append(args, "-a", password)
			}
			args = append(args, "ping")
			out, err := runCmd("docker", args...)
			if err == nil && strings.Contains(out, "PONG") {
				return nil
			}
			last = err
		case "model":
			_, err := runCmd("docker", "exec", container, "curl", "-fsS", "http://127.0.0.1:8080/health")
			if err == nil {
				return nil
			}
			last = err
		default:
			return nil
		}
		time.Sleep(1 * time.Second)
	}
	if last == nil {
		last = fmt.Errorf("timed out waiting for %s", addonType)
	}
	return last
}
