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
	if job.AppSlug != "" {
		slug = slugify(job.AppSlug)
	}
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
	var primaryHostPort, primaryReplicas int
	var primaryImage string
	var primaryPorts []int
	var primaryContainers []string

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

	strategy := jobStrategy(job)
	for _, svc := range built {
		replicas := store.EffectiveReplicas(svc.Replicas)
		if svc.Primary && job.Replicas > 1 {
			replicas = jobReplicas(job)
		}
		prevImg := svc.PreviousImage
		if prevImg == "" {
			prevImg = job.PreviousImage
		}
		_ = d.report(job.ID, map[string]any{
			"status":          "starting",
			"message":         fmt.Sprintf("Starting service %s ×%d (%s, public=%v)", svc.Name, replicas, strategy, svc.Public),
			"image":           svc.Image,
			"strategy":        strategy,
			"replicasTotal":   replicas,
			"replicasUpdated": 0,
			"step":            "starting " + svc.Name,
		})

		health := svc.HealthPath
		if health == "" {
			health = "/health"
		}
		var routeDomains []string
		if svc.Primary {
			routeDomains = domains
		}
		result, err := d.reconcileReplicas(replicaPlan{
			Slug:          slug,
			Service:       svc.Name,
			Image:         svc.Image,
			PreviousImage: prevImg,
			ContainerPort: svc.Port,
			HealthPath:    health,
			Env:           multiServiceEnv(job.Env, built, svc),
			Replicas:      replicas,
			Public:        svc.Public,
			Primary:       svc.Primary,
			Domains:       routeDomains,
			Strategy:      strategy,
			BatchSize:     job.BatchSize,
			DeployID:      job.ID,
		})
		if err != nil {
			return fmt.Errorf("service %s: %w", svc.Name, err)
		}

		out := svc
		out.Container = result.Containers[0]
		out.Containers = result.Containers
		out.HostPort = result.Ports[0]
		out.ReplicaPorts = result.Ports
		out.Replicas = replicas
		out.NetworkAlias = svc.Name
		out.Status = "running"
		out.HealthPath = health
		if svc.Public {
			out.URL = d.proxy.AppURL(publicRouteSlug(slug, svc))
			proxyHealth := out.URL + health
			insecureTLS := d.cfg.TLSMode == TLSModeInternal
			if err := httpProbe(proxyHealth, 15*time.Second, insecureTLS); err != nil {
				log.Printf("warning: proxy probe %s: %v", publicRouteSlug(slug, svc), err)
			}
		}

		results = append(results, out)
		if svc.Primary || (primaryURL == "" && svc.Public) {
			primaryURL = out.URL
			primaryContainer = out.Container
			primaryHostPort = out.HostPort
			primaryImage = svc.Image
			primaryReplicas = replicas
			primaryPorts = result.Ports
			primaryContainers = result.Containers
		}
	}

	if primaryURL == "" && len(results) > 0 {
		primaryContainer = results[0].Container
		primaryHostPort = results[0].HostPort
		primaryImage = results[0].Image
		primaryURL = results[0].URL
		primaryReplicas = store.EffectiveReplicas(results[0].Replicas)
		primaryPorts = results[0].ReplicaPorts
		primaryContainers = results[0].Containers
	}

	msg := "Multi-service deploy live"
	if primaryURL != "" {
		msg = "Multi-service deploy live at " + primaryURL
	}
	for _, r := range results {
		if r.Public {
			msg += fmt.Sprintf(" | %s=%s ×%d", r.Name, r.URL, store.EffectiveReplicas(r.Replicas))
		} else {
			msg += fmt.Sprintf(" | %s=private dns=%s:%d ×%d", r.Name, r.NetworkAlias, r.Port, store.EffectiveReplicas(r.Replicas))
		}
	}

	return d.report(job.ID, map[string]any{
		"status":          "running",
		"message":         msg,
		"url":             primaryURL,
		"image":           primaryImage,
		"container":       primaryContainer,
		"hostPort":        primaryHostPort,
		"replicas":        primaryReplicas,
		"replicaPorts":    primaryPorts,
		"containers":      primaryContainers,
		"services":        results,
		"strategy":        strategy,
		"replicasUpdated": primaryReplicas,
		"replicasTotal":   primaryReplicas,
		"step":            "complete",
	})
}

func (d *Daemon) handleMultiRollback(job *deployJob) error {
	slug := slugify(job.AppName)
	if job.AppSlug != "" {
		slug = slugify(job.AppSlug)
	}
	if err := ensureDockerNetwork(dockerNetwork); err != nil {
		return err
	}
	domains := d.fetchCustomDomains(slug)
	results := make([]store.AppService, 0, len(job.Services))
	var primaryURL, primaryContainer, primaryImage string
	var primaryHostPort, primaryReplicas int
	var primaryPorts []int
	var primaryContainers []string

	action := "Rolling back"
	doneMsg := "Rolled back"
	if job.Kind == "restart" {
		action = "Restarting"
		doneMsg = "Restarted"
	}
	strategy := jobStrategy(job)
	_ = d.report(job.ID, map[string]any{
		"status":   "starting",
		"message":  action + " multi-service app (" + strategy + ")",
		"strategy": strategy,
	})

	for _, svc := range job.Services {
		image := svc.Image
		if image == "" {
			return fmt.Errorf("service %s missing image for rollback/restart", svc.Name)
		}
		if err := dockerPull(image); err != nil {
			log.Printf("pull warning %s: %v", image, err)
		}
		replicas := store.EffectiveReplicas(svc.Replicas)
		health := svc.HealthPath
		if health == "" {
			health = "/health"
		}
		var routeDomains []string
		if svc.Primary {
			routeDomains = domains
		}
		prevImg := svc.PreviousImage
		if prevImg == "" {
			prevImg = job.PreviousImage
		}
		result, err := d.reconcileReplicas(replicaPlan{
			Slug:          slug,
			Service:       svc.Name,
			Image:         image,
			PreviousImage: prevImg,
			ContainerPort: svc.Port,
			HealthPath:    health,
			Env:           multiServiceEnv(job.Env, job.Services, svc),
			Replicas:      replicas,
			Public:        svc.Public,
			Primary:       svc.Primary,
			Domains:       routeDomains,
			Strategy:      strategy,
			BatchSize:     job.BatchSize,
			DeployID:      job.ID,
		})
		if err != nil {
			return err
		}
		out := svc
		out.Container = result.Containers[0]
		out.Containers = result.Containers
		out.HostPort = result.Ports[0]
		out.ReplicaPorts = result.Ports
		out.Replicas = replicas
		out.NetworkAlias = svc.Name
		out.Status = "running"
		out.Image = image
		if svc.Public {
			out.URL = d.proxy.AppURL(publicRouteSlug(slug, svc))
		}
		results = append(results, out)
		if svc.Primary || (primaryContainer == "" && svc.Public) {
			primaryURL = out.URL
			primaryContainer = out.Container
			primaryHostPort = out.HostPort
			primaryImage = image
			primaryReplicas = replicas
			primaryPorts = result.Ports
			primaryContainers = result.Containers
		}
	}

	return d.report(job.ID, map[string]any{
		"status":          "running",
		"message":         doneMsg + " multi-service app — live at " + primaryURL,
		"url":             primaryURL,
		"image":           primaryImage,
		"container":       primaryContainer,
		"hostPort":        primaryHostPort,
		"replicas":        primaryReplicas,
		"replicaPorts":    primaryPorts,
		"containers":      primaryContainers,
		"services":        results,
		"strategy":        strategy,
		"replicasUpdated": primaryReplicas,
		"replicasTotal":   primaryReplicas,
		"step":            "complete",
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
