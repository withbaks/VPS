package agent

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func runCmd(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	out := strings.TrimSpace(stdout.String())
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = out
		}
		return out, fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, msg)
	}
	return out, nil
}

func ensureRegistry(registryAddr string) error {
	// registryAddr like 127.0.0.1:43125
	name := "baks-registry"
	if out, _ := runCmd("docker", "inspect", "-f", "{{.State.Running}}", name); out == "true" {
		return nil
	}
	_, _ = runCmd("docker", "rm", "-f", name)
	port := "5000"
	if parts := strings.Split(registryAddr, ":"); len(parts) == 2 {
		port = parts[1]
	}
	_, err := runCmd("docker", "run", "-d", "--restart", "unless-stopped",
		"--name", name, "-p", port+":5000", "registry:2")
	return err
}

func dockerBuild(contextDir, image string) error {
	// Prefer BuildKit
	cmd := exec.Command("docker", "build", "-t", image, contextDir)
	cmd.Env = append(os.Environ(), "DOCKER_BUILDKIT=1")
	var stderr bytes.Buffer
	cmd.Stdout = os.Stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker build: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func dockerPush(image string) error {
	_, err := runCmd("docker", "push", image)
	return err
}

func dockerPull(image string) error {
	_, err := runCmd("docker", "pull", image)
	return err
}

func newDockerCmd(args ...string) *exec.Cmd {
	return exec.Command("docker", args...)
}

func dockerStopRemove(name string) {
	_, _ = runCmd("docker", "rm", "-f", name)
}

func dockerRun(opts runOpts) error {
	dockerStopRemove(opts.Name)
	_ = ensureDockerNetwork(dockerNetwork)
	args := []string{
		"run", "-d",
		"--name", opts.Name,
		"--restart", "unless-stopped",
		"--network", dockerNetwork,
		"-p", fmt.Sprintf("127.0.0.1:%d:%d", opts.HostPort, opts.ContainerPort),
		"--label", "baks.app="+opts.Slug,
		"--label", "baks.managed=true",
	}
	if opts.Service != "" {
		args = append(args, "--label", "baks.service="+opts.Service)
	}
	if opts.Replica > 0 {
		args = append(args, "--label", fmt.Sprintf("baks.replica=%d", opts.Replica))
	}
	for _, alias := range opts.NetworkAlias {
		alias = strings.TrimSpace(alias)
		if alias == "" {
			continue
		}
		args = append(args, "--network-alias", alias)
	}
	for k, v := range opts.Env {
		args = append(args, "-e", k+"="+v)
	}
	// Prefer HEALTHCHECK from the image Dockerfile; agent also HTTP-probes the published port.
	args = append(args, opts.Image)
	_, err := runCmd("docker", args...)
	return err
}

type runOpts struct {
	Name          string
	Slug          string
	Image         string
	HostPort      int
	ContainerPort int
	Env           map[string]string
	HealthPath    string
	NetworkAlias  []string
	Service       string
	Replica       int
}

func waitHealthy(container string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		status, err := runCmd("docker", "inspect", "-f", "{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}", container)
		if err == nil {
			status = strings.TrimSpace(status)
			if status == "healthy" || status == "running" {
				// If no healthcheck, "running" is enough after a short settle
				if status == "healthy" {
					return nil
				}
				// probe once more after brief wait when no HEALTHCHECK
				time.Sleep(1 * time.Second)
				running, _ := runCmd("docker", "inspect", "-f", "{{.State.Running}}", container)
				if running == "true" {
					return nil
				}
			}
			if status == "unhealthy" {
				logs, _ := dockerLogs(container, 40)
				return fmt.Errorf("container unhealthy:\n%s", logs)
			}
		}
		time.Sleep(1 * time.Second)
	}
	logs, _ := dockerLogs(container, 40)
	return fmt.Errorf("health check timed out:\n%s", logs)
}

func dockerLogs(container string, tail int) (string, error) {
	return runCmd("docker", "logs", "--tail", fmt.Sprintf("%d", tail), container)
}

func httpProbe(url string, timeout time.Duration, insecureTLS ...bool) error {
	deadline := time.Now().Add(timeout)
	var last error
	insecure := len(insecureTLS) > 0 && insecureTLS[0]
	for time.Now().Before(deadline) {
		args := []string{"-fsS", "-m", "2"}
		if insecure {
			args = append(args, "-k")
		}
		args = append(args, url)
		cmd := exec.Command("curl", args...)
		if err := cmd.Run(); err == nil {
			return nil
		} else {
			last = err
		}
		time.Sleep(500 * time.Millisecond)
	}
	if last == nil {
		last = fmt.Errorf("probe failed")
	}
	return last
}
