package agent

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudwithbaks/baks/internal/store"
)

// handleMultiDeploy builds and runs every service in a multi-service app group.
func (d *Daemon) handleMultiDeploy(job *deployJob, srcDir string) error {
	slug := slugify(job.AppName)
	tag := strings.TrimPrefix(job.ID, "dep_")
	if len(tag) > 12 {
		tag = tag[:12]
	}
	if err := ensureRegistry(d.cfg.Registry); err != nil {
		return fmt.Errorf("registry: %w", err)
	}
	if err := ensureDockerNetwork(dockerNetwork); err != nil {
		return fmt.Errorf("network: %w", err)
	}

	results := make([]store.AppService, 0, len(job.Services))
	var primaryURL, primaryContainer string
	var primaryHostPort int
	var primaryImage string

	// Build all images first so a failed build doesn't leave a half-replaced group.
	built := make([]store.AppService, len(job.Services))
	for i, svc := range job.Services {
		built[i] = svc
		ctx := filepath.Join(srcDir, filepath.Clean(svc.Path))
		if svc.Path == "" || svc.Path == "." {
			ctx = srcDir
		}
		df := svc.Dockerfile
		if df == "" {
			df = "Dockerfile"
		}
		if _, err := os.Stat(filepath.Join(ctx, df)); err != nil {
			return fmt.Errorf("service %s: no %s in %s", svc.Name, df, svc.Path)
		}
		image := fmt.Sprintf("%s/baks/%s-%s:%s", d.cfg.Registry, slug, svc.Name, tag)
		_ = d.report(job.ID, map[string]any{
			"status":  "building",
			"message": fmt.Sprintf("Building service %s → %s", svc.Name, image),
		})
		if err := dockerBuildWithDockerfile(ctx, df, image); err != nil {
			return fmt.Errorf("service %s build: %w", svc.Name, err)
		}
		if err := dockerPush(image); err != nil {
			return fmt.Errorf("service %s push: %w", svc.Name, err)
		}
		built[i].Image = image
		built[i].Status = "built"
	}

	domains := d.fetchCustomDomains(slug)

	for _, svc := range built {
		containerName := fmt.Sprintf("baks-%s-%s", slug, svc.Name)
		portKey := slug + "/" + svc.Name
		hostPort := d.allocatePort(portKey)

		_ = d.report(job.ID, map[string]any{
			"status":  "starting",
			"message": fmt.Sprintf("Starting service %s on host port %d (public=%v)", svc.Name, hostPort, svc.Public),
			"image":   svc.Image,
		})

		env := map[string]string{}
		for k, v := range job.Env {
			env[k] = v
		}
		if _, ok := env["PORT"]; !ok {
			env["PORT"] = fmt.Sprintf("%d", svc.Port)
		}
		// Inject sibling service private URLs (API_URL, WEB_URL, …).
		for _, sibling := range built {
			key := strings.ToUpper(strings.ReplaceAll(sibling.Name, "-", "_")) + "_URL"
			env[key] = fmt.Sprintf("http://%s:%d", sibling.Name, sibling.Port)
		}

		aliases := []string{svc.Name, svc.Name + "." + slug}
		if err := dockerRun(runOpts{
			Name:          containerName,
			Slug:          slug,
			Image:         svc.Image,
			HostPort:      hostPort,
			ContainerPort: svc.Port,
			Env:           env,
			HealthPath:    svc.HealthPath,
			NetworkAlias:  aliases,
			Service:       svc.Name,
		}); err != nil {
			return fmt.Errorf("service %s run: %w", svc.Name, err)
		}

		health := svc.HealthPath
		if health == "" {
			health = "/health"
		}
		directURL := fmt.Sprintf("http://127.0.0.1:%d%s", hostPort, health)
		if err := waitHealthy(containerName, 45*time.Second); err != nil {
			if probeErr := httpProbe(directURL, 20*time.Second); probeErr != nil {
				return fmt.Errorf("service %s: %v; probe: %v", svc.Name, err, probeErr)
			}
		}

		out := svc
		out.Container = containerName
		out.HostPort = hostPort
		out.NetworkAlias = svc.Name
		out.Status = "running"
		out.HealthPath = health

		if svc.Public {
			routeSlug := publicRouteSlug(slug, svc)
			var routeDomains []string
			if svc.Primary {
				routeDomains = domains
			}
			if err := d.proxy.SetRoute(routeSlug, hostPort, routeDomains); err != nil {
				return fmt.Errorf("caddy route %s: %w", routeSlug, err)
			}
			out.URL = d.proxy.AppURL(routeSlug)
			proxyHealth := out.URL + health
			insecureTLS := d.cfg.TLSMode == TLSModeInternal
			if err := httpProbe(proxyHealth, 15*time.Second, insecureTLS); err != nil {
				log.Printf("warning: proxy probe %s: %v", routeSlug, err)
			}
		}

		results = append(results, out)
		if svc.Primary || (primaryURL == "" && svc.Public) {
			primaryURL = out.URL
			primaryContainer = containerName
			primaryHostPort = hostPort
			primaryImage = svc.Image
		}
	}

	if primaryURL == "" && len(results) > 0 {
		primaryContainer = results[0].Container
		primaryHostPort = results[0].HostPort
		primaryImage = results[0].Image
		primaryURL = results[0].URL
	}

	msg := "Multi-service deploy live"
	if primaryURL != "" {
		msg = "Multi-service deploy live at " + primaryURL
	}
	for _, r := range results {
		vis := "private"
		if r.Public {
			vis = "public " + r.URL
		}
		if r.Public {
			msg += fmt.Sprintf(" | %s=%s", r.Name, vis)
		} else {
			msg += fmt.Sprintf(" | %s=private dns=%s:%d", r.Name, r.NetworkAlias, r.Port)
		}
	}

	return d.report(job.ID, map[string]any{
		"status":    "running",
		"message":   msg,
		"url":       primaryURL,
		"image":     primaryImage,
		"container": primaryContainer,
		"hostPort":  primaryHostPort,
		"services":  results,
	})
}

func (d *Daemon) handleMultiRollback(job *deployJob) error {
	slug := slugify(job.AppName)
	if err := ensureDockerNetwork(dockerNetwork); err != nil {
		return err
	}
	domains := d.fetchCustomDomains(slug)
	results := make([]store.AppService, 0, len(job.Services))
	var primaryURL, primaryContainer, primaryImage string
	var primaryHostPort int

	action := "Rolling back"
	doneMsg := "Rolled back"
	if job.Kind == "restart" {
		action = "Restarting"
		doneMsg = "Restarted"
	}
	_ = d.report(job.ID, map[string]any{
		"status":  "starting",
		"message": action + " multi-service app",
	})

	for _, svc := range job.Services {
		image := svc.Image
		if image == "" {
			return fmt.Errorf("service %s missing image for rollback/restart", svc.Name)
		}
		if err := dockerPull(image); err != nil {
			log.Printf("pull warning %s: %v", image, err)
		}
		containerName := fmt.Sprintf("baks-%s-%s", slug, svc.Name)
		portKey := slug + "/" + svc.Name
		hostPort := d.allocatePort(portKey)

		env := map[string]string{}
		for k, v := range job.Env {
			env[k] = v
		}
		if _, ok := env["PORT"]; !ok {
			env["PORT"] = fmt.Sprintf("%d", svc.Port)
		}
		for _, sibling := range job.Services {
			key := strings.ToUpper(strings.ReplaceAll(sibling.Name, "-", "_")) + "_URL"
			env[key] = fmt.Sprintf("http://%s:%d", sibling.Name, sibling.Port)
		}

		aliases := []string{svc.Name, svc.Name + "." + slug}
		if err := dockerRun(runOpts{
			Name:          containerName,
			Slug:          slug,
			Image:         image,
			HostPort:      hostPort,
			ContainerPort: svc.Port,
			Env:           env,
			HealthPath:    svc.HealthPath,
			NetworkAlias:  aliases,
			Service:       svc.Name,
		}); err != nil {
			return err
		}
		health := svc.HealthPath
		if health == "" {
			health = "/health"
		}
		directURL := fmt.Sprintf("http://127.0.0.1:%d%s", hostPort, health)
		if err := waitHealthy(containerName, 45*time.Second); err != nil {
			if probeErr := httpProbe(directURL, 20*time.Second); probeErr != nil {
				return fmt.Errorf("service %s: %v; probe: %v", svc.Name, err, probeErr)
			}
		}
		out := svc
		out.Container = containerName
		out.HostPort = hostPort
		out.NetworkAlias = svc.Name
		out.Status = "running"
		out.Image = image
		if svc.Public {
			routeSlug := publicRouteSlug(slug, svc)
			var routeDomains []string
			if svc.Primary {
				routeDomains = domains
			}
			if err := d.proxy.SetRoute(routeSlug, hostPort, routeDomains); err != nil {
				return err
			}
			out.URL = d.proxy.AppURL(routeSlug)
		}
		results = append(results, out)
		if svc.Primary || (primaryContainer == "" && svc.Public) {
			primaryURL = out.URL
			primaryContainer = containerName
			primaryHostPort = hostPort
			primaryImage = image
		}
	}

	return d.report(job.ID, map[string]any{
		"status":    "running",
		"message":   doneMsg + " multi-service app — live at " + primaryURL,
		"url":       primaryURL,
		"image":     primaryImage,
		"container": primaryContainer,
		"hostPort":  primaryHostPort,
		"services":  results,
	})
}

func publicRouteSlug(appSlug string, svc store.AppService) string {
	if svc.Primary {
		return appSlug
	}
	return svc.Name + "-" + appSlug
}

func dockerBuildWithDockerfile(contextDir, dockerfile, image string) error {
	args := []string{"build", "-t", image}
	if dockerfile != "" && dockerfile != "Dockerfile" {
		args = append(args, "-f", filepath.Join(contextDir, dockerfile))
	}
	args = append(args, contextDir)
	cmd := newDockerCmd(args...)
	cmd.Env = append(os.Environ(), "DOCKER_BUILDKIT=1")
	var stderr strings.Builder
	cmd.Stdout = os.Stdout
	cmd.Stderr = &stderrTee{b: &stderr}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker build: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

type stderrTee struct{ b *strings.Builder }

func (w *stderrTee) Write(p []byte) (int, error) {
	_, _ = w.b.Write(p)
	return os.Stderr.Write(p)
}
