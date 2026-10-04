package agent

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/cloudwithbaks/baks/internal/store"
)

func replicaContainerName(slug, service string, n int) string {
	if service == "" {
		return fmt.Sprintf("baks-%s-r%d", slug, n)
	}
	return fmt.Sprintf("baks-%s-%s-r%d", slug, service, n)
}

func legacyContainerName(slug, service string) string {
	if service == "" {
		return "baks-" + slug
	}
	return fmt.Sprintf("baks-%s-%s", slug, service)
}

func portKey(slug, service string, n int) string {
	if service == "" {
		return fmt.Sprintf("%s/r%d", slug, n)
	}
	return fmt.Sprintf("%s/%s/r%d", slug, service, n)
}

func jobReplicas(job *deployJob) int {
	n := store.EffectiveReplicas(job.Replicas)
	if n < 1 {
		n = 1
	}
	if n > store.MaxReplicas {
		n = store.MaxReplicas
	}
	return n
}

func jobStrategy(job *deployJob) string {
	return store.ResolveStrategy(job.Strategy, jobReplicas(job), job.Kind)
}

func (d *Daemon) handleScale(job *deployJob) error {
	if len(job.Services) > 0 {
		return d.handleMultiScale(job)
	}
	slug := d.jobSlug(job)
	replicas := jobReplicas(job)
	image := job.Image
	if image == "" {
		return fmt.Errorf("scale missing image")
	}
	_ = d.report(job.ID, map[string]any{
		"status":         "starting",
		"message":        fmt.Sprintf("Scaling %s to %d replica(s)", slug, replicas),
		"image":          image,
		"strategy":       store.StrategyRecreate,
		"replicasTotal":  replicas,
		"replicasUpdated": 0,
		"step":           "scaling",
	})
	if err := dockerPull(image); err != nil {
		log.Printf("pull warning: %v", err)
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
		ContainerPort: job.Port,
		HealthPath:    health,
		Env:           job.Env,
		Replicas:      replicas,
		Public:        true,
		Primary:       true,
		Domains:       d.fetchCustomDomains(slug),
		Strategy:      store.StrategyRecreate,
		DeployID:      job.ID,
	})
	if err != nil {
		return err
	}
	publicURL := d.proxy.AppURL(slug)
	msg := fmt.Sprintf("Scaled %s to %d replica(s) — live at %s (ports %v)", slug, replicas, publicURL, result.Ports)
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
		"strategy":        store.StrategyRecreate,
		"replicasUpdated": replicas,
		"replicasTotal":   replicas,
		"step":            "complete",
	})
}

func (d *Daemon) handleMultiScale(job *deployJob) error {
	slug := d.jobSlug(job)
	target := strings.TrimSpace(job.ScaleService)
	if target == "" {
		if primary := store.PrimaryService(job.Services); primary != nil {
			target = primary.Name
		}
	}
	_ = d.report(job.ID, map[string]any{
		"status":  "starting",
		"message": fmt.Sprintf("Scaling multi-service app %s (focus=%s)", slug, target),
	})
	if err := ensureDockerNetwork(dockerNetwork); err != nil {
		return err
	}
	domains := d.fetchCustomDomains(slug)
	results := make([]store.AppService, 0, len(job.Services))
	var primaryURL, primaryContainer, primaryImage string
	var primaryHostPort, primaryReplicas int
	var primaryPorts []int
	var primaryContainers []string

	for _, svc := range job.Services {
		replicas := store.EffectiveReplicas(svc.Replicas)
		if target != "" && svc.Name == target {
			replicas = jobReplicas(job)
		} else if target != "" && svc.Name != target {
			// Keep existing desired count for non-target services.
			replicas = store.EffectiveReplicas(svc.Replicas)
		}
		image := svc.Image
		if image == "" {
			image = job.Image
		}
		if image == "" {
			return fmt.Errorf("service %s missing image for scale", svc.Name)
		}
		if err := dockerPull(image); err != nil {
			log.Printf("pull warning %s: %v", image, err)
		}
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
			Image:         image,
			ContainerPort: svc.Port,
			HealthPath:    health,
			Env:           multiServiceEnv(job.Env, job.Services, svc),
			Replicas:      replicas,
			Public:        svc.Public,
			Primary:       svc.Primary,
			Domains:       routeDomains,
			Strategy:      store.StrategyRecreate,
			DeployID:      job.ID,
		})
		if err != nil {
			return fmt.Errorf("service %s: %w", svc.Name, err)
		}
		out := svc
		out.Replicas = replicas
		out.ReplicaPorts = result.Ports
		out.Containers = result.Containers
		out.Container = result.Containers[0]
		out.HostPort = result.Ports[0]
		out.Image = image
		out.Status = "running"
		out.HealthPath = health
		out.NetworkAlias = svc.Name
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

	msg := fmt.Sprintf("Scaled multi-service app — primary %d replica(s)", primaryReplicas)
	if primaryURL != "" {
		msg += " at " + primaryURL
	}
	return d.report(job.ID, map[string]any{
		"status":       "running",
		"message":      msg,
		"url":          primaryURL,
		"image":        primaryImage,
		"container":    primaryContainer,
		"hostPort":     primaryHostPort,
		"replicas":     primaryReplicas,
		"replicaPorts": primaryPorts,
		"containers":   primaryContainers,
		"services":     results,
		"strategy":     store.StrategyRecreate,
		"step":         "complete",
	})
}

type replicaPlan struct {
	Slug          string
	Service       string
	Image         string
	PreviousImage string
	ContainerPort int
	HealthPath    string
	Env           map[string]string
	Replicas      int
	Public        bool
	Primary       bool
	Domains       []string
	Strategy      string
	BatchSize     int
	DeployID      string
}

type replicaResult struct {
	Ports      []int
	Containers []string
}

func multiServiceEnv(base map[string]string, services []store.AppService, current store.AppService) map[string]string {
	env := map[string]string{}
	for k, v := range base {
		env[k] = v
	}
	if _, ok := env["PORT"]; !ok {
		env["PORT"] = fmt.Sprintf("%d", current.Port)
	}
	for _, sibling := range services {
		key := strings.ToUpper(strings.ReplaceAll(sibling.Name, "-", "_")) + "_URL"
		env[key] = fmt.Sprintf("http://%s:%d", sibling.Name, sibling.Port)
	}
	return env
}

func (d *Daemon) reconcileReplicas(plan replicaPlan) (replicaResult, error) {
	n := store.EffectiveReplicas(plan.Replicas)
	strategy := store.NormalizeStrategy(plan.Strategy)
	if strategy == "" {
		strategy = store.DefaultStrategy(n, "deploy")
	}
	batch := plan.BatchSize
	if batch < 1 {
		batch = 1
	}
	if batch > n {
		batch = n
	}

	// Rolling only helps when replacing more than one replica; otherwise recreate.
	if strategy == store.StrategyRolling && n > 1 {
		return d.reconcileReplicasRolling(plan, n, batch)
	}
	return d.reconcileReplicasRecreate(plan, n)
}

func (d *Daemon) reconcileReplicasRecreate(plan replicaPlan, n int) (replicaResult, error) {
	ports := make([]int, 0, n)
	containers := make([]string, 0, n)

	for i := 1; i <= n; i++ {
		d.reportProgress(plan, i-1, n, fmt.Sprintf("recreate r%d", i))
		hostPort, name, err := d.startReplica(plan, i, n)
		if err != nil {
			return replicaResult{}, err
		}
		ports = append(ports, hostPort)
		containers = append(containers, name)
		d.reportProgress(plan, i, n, fmt.Sprintf("healthy r%d", i))
	}

	if err := d.publishRoute(plan, ports); err != nil {
		return replicaResult{}, err
	}
	d.drainExtraReplicas(plan.Slug, plan.Service, n)
	return replicaResult{Ports: ports, Containers: containers}, nil
}

func (d *Daemon) reconcileReplicasRolling(plan replicaPlan, n, batch int) (replicaResult, error) {
	ports := make([]int, n)
	containers := make([]string, n)

	// Pre-allocate host ports so drain/promote can reference stable upstreams.
	for i := 1; i <= n; i++ {
		key := portKey(plan.Slug, plan.Service, i)
		ports[i-1] = d.allocatePort(key)
		containers[i-1] = replicaContainerName(plan.Slug, plan.Service, i)
	}

	// Live upstream set starts as whatever is already running (may be empty on first deploy).
	live := map[int]bool{}
	for i := 1; i <= n; i++ {
		if containerRunning(containers[i-1]) {
			live[ports[i-1]] = true
		}
	}
	// Also keep any extra already-published ports temporarily out of the way via drain later.

	updated := 0
	d.reportProgress(plan, 0, n, "rolling start")

	for start := 1; start <= n; start += batch {
		end := start + batch - 1
		if end > n {
			end = n
		}
		batchIdx := make([]int, 0, end-start+1)
		for i := start; i <= end; i++ {
			batchIdx = append(batchIdx, i)
		}

		// Drain batch from the edge before stopping containers.
		for _, i := range batchIdx {
			delete(live, ports[i-1])
		}
		if err := d.publishRoutePorts(plan, mapKeys(live)); err != nil {
			return replicaResult{}, err
		}
		d.reportProgress(plan, updated, n, fmt.Sprintf("drained r%d–r%d", start, end))

		for _, i := range batchIdx {
			d.reportProgress(plan, updated, n, fmt.Sprintf("replacing r%d", i))
			hostPort, name, err := d.startReplica(plan, i, n)
			if err != nil {
				abortErr := d.abortRolling(plan, ports, containers, updated, n, i, err)
				if abortErr != nil {
					return replicaResult{}, abortErr
				}
				return replicaResult{}, fmt.Errorf("rolling aborted at replica %d: %w", i, err)
			}
			ports[i-1] = hostPort
			containers[i-1] = name
			updated++
			d.reportProgress(plan, updated, n, fmt.Sprintf("healthy r%d", i))
		}

		// Promote healthy batch back into the load balancer.
		for _, i := range batchIdx {
			live[ports[i-1]] = true
		}
		if err := d.publishRoutePorts(plan, mapKeys(live)); err != nil {
			return replicaResult{}, err
		}
		d.reportProgress(plan, updated, n, fmt.Sprintf("promoted r%d–r%d", start, end))
	}

	if err := d.publishRoute(plan, ports); err != nil {
		return replicaResult{}, err
	}
	d.drainExtraReplicas(plan.Slug, plan.Service, n)
	d.reportProgress(plan, n, n, "complete")
	return replicaResult{Ports: ports, Containers: containers}, nil
}

// abortRolling restores previously updated replicas to PreviousImage and republishes the route.
func (d *Daemon) abortRolling(plan replicaPlan, ports []int, containers []string, updated, total, failedAt int, cause error) error {
	log.Printf("rolling abort at r%d (%d/%d updated): %v", failedAt, updated, total, cause)
	restoreImage := strings.TrimSpace(plan.PreviousImage)
	live := map[int]bool{}

	if restoreImage == "" {
		// First deploy: leave already-healthy new replicas in the pool, drop the failed one.
		for i := 1; i <= updated; i++ {
			live[ports[i-1]] = true
		}
		_ = d.publishRoutePorts(plan, mapKeys(live))
		d.reportProgress(plan, updated, total, fmt.Sprintf("aborted at r%d — no previous image", failedAt))
		return fmt.Errorf("health check failed on replica %d; aborted rollout (%d/%d updated, no previous image to restore): %w", failedAt, updated, total, cause)
	}

	// Restore replicas that already moved to the new image.
	for i := 1; i <= updated; i++ {
		restorePlan := plan
		restorePlan.Image = restoreImage
		hostPort, name, err := d.startReplica(restorePlan, i, total)
		if err != nil {
			log.Printf("rolling abort: restore r%d failed: %v", i, err)
			continue
		}
		ports[i-1] = hostPort
		containers[i-1] = name
		live[hostPort] = true
	}
	// Untouched replicas should still be on the previous image — keep them if running.
	for i := updated + 1; i <= total; i++ {
		if i == failedAt {
			// Failed attempt may have left a bad container; remove it from the pool.
			dockerStopRemove(containers[i-1])
			continue
		}
		if containerRunning(containers[i-1]) {
			live[ports[i-1]] = true
		}
	}
	_ = d.publishRoutePorts(plan, mapKeys(live))
	d.reportProgress(plan, updated, total, fmt.Sprintf("aborted at r%d — restored previous image", failedAt))
	return fmt.Errorf("health check failed on replica %d; aborted and restored previous image on %d replica(s): %w", failedAt, updated, cause)
}

func (d *Daemon) startReplica(plan replicaPlan, i, n int) (hostPort int, name string, err error) {
	name = replicaContainerName(plan.Slug, plan.Service, i)
	key := portKey(plan.Slug, plan.Service, i)
	hostPort = d.allocatePort(key)

	env := map[string]string{}
	for k, v := range plan.Env {
		env[k] = v
	}
	if _, ok := env["PORT"]; !ok {
		env["PORT"] = fmt.Sprintf("%d", plan.ContainerPort)
	}
	env["BAKS_REPLICA"] = fmt.Sprintf("%d", i)
	env["BAKS_REPLICAS"] = fmt.Sprintf("%d", n)
	env["BAKS_APP"] = plan.Slug
	if plan.Service != "" {
		env["BAKS_SERVICE"] = plan.Service
	}

	aliases := []string{}
	if plan.Service != "" {
		// Only r1 owns the private DNS alias so sibling services keep a stable name.
		if i == 1 {
			aliases = []string{plan.Service, plan.Service + "." + plan.Slug}
		} else {
			aliases = []string{fmt.Sprintf("%s-r%d", plan.Service, i)}
		}
	}

	if err := dockerRun(runOpts{
		Name:          name,
		Slug:          plan.Slug,
		Image:         plan.Image,
		HostPort:      hostPort,
		ContainerPort: plan.ContainerPort,
		Env:           env,
		HealthPath:    plan.HealthPath,
		NetworkAlias:  aliases,
		Service:       plan.Service,
		Replica:       i,
	}); err != nil {
		return 0, "", err
	}
	directURL := fmt.Sprintf("http://127.0.0.1:%d%s", hostPort, plan.HealthPath)
	if err := waitHealthy(name, 45*time.Second); err != nil {
		if probeErr := httpProbe(directURL, 20*time.Second); probeErr != nil {
			return 0, "", fmt.Errorf("replica %d: %v; probe: %v", i, err, probeErr)
		}
	}
	return hostPort, name, nil
}

func (d *Daemon) publishRoute(plan replicaPlan, ports []int) error {
	return d.publishRoutePorts(plan, ports)
}

func (d *Daemon) publishRoutePorts(plan replicaPlan, ports []int) error {
	if !plan.Public {
		return nil
	}
	routeSlug := plan.Slug
	if plan.Service != "" {
		routeSlug = publicRouteSlug(plan.Slug, store.AppService{Name: plan.Service, Primary: plan.Primary})
	}
	if len(ports) == 0 {
		_ = d.proxy.RemoveRoute(routeSlug)
		return nil
	}
	if err := d.proxy.SetRoute(routeSlug, ports, plan.Domains); err != nil {
		return fmt.Errorf("caddy route: %w", err)
	}
	return nil
}

func (d *Daemon) reportProgress(plan replicaPlan, updated, total int, step string) {
	if plan.DeployID == "" {
		return
	}
	strategy := store.NormalizeStrategy(plan.Strategy)
	if strategy == "" {
		strategy = store.StrategyRecreate
	}
	msg := step
	if total > 0 {
		msg = fmt.Sprintf("Rolling %d/%d — %s", updated, total, step)
		if strategy != store.StrategyRolling {
			msg = fmt.Sprintf("Updating %d/%d — %s", updated, total, step)
		}
	}
	_ = d.report(plan.DeployID, map[string]any{
		"status":          "starting",
		"message":         msg,
		"strategy":        strategy,
		"replicasUpdated": updated,
		"replicasTotal":   total,
		"step":            step,
		"image":           plan.Image,
	})
}

func mapKeys(m map[int]bool) []int {
	out := make([]int, 0, len(m))
	for k, ok := range m {
		if ok {
			out = append(out, k)
		}
	}
	return out
}

func containerRunning(name string) bool {
	out, err := runCmd("docker", "inspect", "-f", "{{.State.Running}}", name)
	return err == nil && strings.TrimSpace(out) == "true"
}

func (d *Daemon) drainExtraReplicas(slug, service string, keep int) {
	// Legacy single-container name from pre-scale deploys.
	legacy := legacyContainerName(slug, service)
	dockerStopGraceful(legacy, 8*time.Second)
	delete(d.hostPort, slug)
	if service != "" {
		delete(d.hostPort, slug+"/"+service)
	}

	for i := keep + 1; i <= store.MaxReplicas+4; i++ {
		name := replicaContainerName(slug, service, i)
		key := portKey(slug, service, i)
		if !containerExists(name) && d.hostPort[key] == 0 {
			// Stop scanning once we are past known allocations with no containers.
			if i > keep+2 {
				break
			}
			continue
		}
		log.Printf("drain: stopping replica %s", name)
		dockerStopGraceful(name, 10*time.Second)
		delete(d.hostPort, key)
	}
}

func containerExists(name string) bool {
	out, err := runCmd("docker", "inspect", "-f", "{{.State.Status}}", name)
	return err == nil && strings.TrimSpace(out) != ""
}

func dockerStopGraceful(name string, grace time.Duration) {
	if !containerExists(name) {
		return
	}
	secs := int(grace.Seconds())
	if secs < 1 {
		secs = 1
	}
	_, _ = runCmd("docker", "stop", "-t", fmt.Sprintf("%d", secs), name)
	_, _ = runCmd("docker", "rm", "-f", name)
}
