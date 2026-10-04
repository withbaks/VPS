package store

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	MinReplicas = 1
	MaxReplicas = 16
)

func ClampReplicas(n int) (int, error) {
	if n < MinReplicas {
		return 0, fmt.Errorf("replicas must be >= %d", MinReplicas)
	}
	if n > MaxReplicas {
		return 0, fmt.Errorf("replicas must be <= %d (single-host demo limit)", MaxReplicas)
	}
	return n, nil
}

func EffectiveReplicas(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

// ScaleApp sets desired replica count and queues a scale job for the agent.
// For multi-service apps, pass serviceName to target one service (empty = primary/public).
func (s *Store) ScaleApp(idOrSlug string, replicas int, serviceName string) (*Deploy, *App, error) {
	replicas, err := ClampReplicas(replicas)
	if err != nil {
		return nil, nil, err
	}
	app, ok := s.GetApp(idOrSlug)
	if !ok {
		app, ok = s.GetAppBySlug(idOrSlug)
	}
	if !ok || app == nil {
		return nil, nil, fmt.Errorf("app not found")
	}
	if app.Status == "destroyed" || app.Status == "destroying" {
		return nil, nil, fmt.Errorf("app is destroyed")
	}
	if app.Image == "" && (len(app.Services) == 0 || PrimaryService(app.Services) == nil || PrimaryService(app.Services).Image == "") {
		return nil, nil, fmt.Errorf("app has no running image — deploy first")
	}

	now := time.Now().UTC()
	work := cloneApp(app)

	if len(work.Services) > 0 {
		idx := -1
		if serviceName != "" {
			for i := range work.Services {
				if work.Services[i].Name == serviceName {
					idx = i
					break
				}
			}
			if idx < 0 {
				return nil, nil, fmt.Errorf("service %q not found", serviceName)
			}
		} else if primary := PrimaryService(work.Services); primary != nil {
			for i := range work.Services {
				if work.Services[i].Name == primary.Name {
					idx = i
					break
				}
			}
		}
		if idx < 0 {
			return nil, nil, fmt.Errorf("no scalable service found")
		}
		work.Services[idx].Replicas = replicas
		serviceName = work.Services[idx].Name
		// App-level replicas mirrors the primary service for status/dashboard.
		if work.Services[idx].Primary || PrimaryService(work.Services).Name == work.Services[idx].Name {
			work.Replicas = replicas
		}
	} else {
		work.Replicas = replicas
		serviceName = ""
	}

	svcJSON, err := json.Marshal(work.Services)
	if err != nil {
		return nil, nil, err
	}
	if svcJSON == nil {
		svcJSON = []byte("[]")
	}
	_, err = s.db.Exec(`
UPDATE apps SET replicas = $1, services = $2::jsonb, status = 'deploying', updated_at = $3
WHERE id = $4
`, EffectiveReplicas(work.Replicas), string(svcJSON), now, work.ID)
	if err != nil {
		return nil, nil, err
	}
	work.Status = "deploying"
	work.UpdatedAt = now

	commit := fmt.Sprintf("scale:%d", replicas)
	if serviceName != "" {
		commit = fmt.Sprintf("scale:%d:%s", replicas, serviceName)
	}
	d, err := s.CreateDeploy(work, commit, "", "scale")
	if err != nil {
		return nil, nil, err
	}
	d.Replicas = replicas
	d.ScaleService = serviceName
	d.Message = fmt.Sprintf("Queued scale to %d replica(s)", replicas)
	if serviceName != "" {
		d.Message = fmt.Sprintf("Queued scale of service %s to %d replica(s)", serviceName, replicas)
	}
	_, _ = s.db.Exec(`UPDATE deploys SET message = $1 WHERE id = $2`, d.Message, d.ID)

	fresh, _ := s.GetApp(work.ID)
	if fresh == nil {
		fresh = work
	}
	return d, fresh, nil
}

// ParseScaleCommit extracts replicas and optional service from commit refs like scale:3 or scale:3:api.
func ParseScaleCommit(commit string) (replicas int, service string, ok bool) {
	commit = strings.TrimSpace(commit)
	if !strings.HasPrefix(commit, "scale:") {
		return 0, "", false
	}
	rest := strings.TrimPrefix(commit, "scale:")
	parts := strings.SplitN(rest, ":", 2)
	if len(parts) == 0 || parts[0] == "" {
		return 0, "", false
	}
	n, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", false
	}
	if len(parts) == 2 {
		service = parts[1]
	}
	return n, service, true
}

// MergeServiceReplicas copies desired replica counts from desired onto the image-bearing job services.
func MergeServiceReplicas(desired, job []AppService) []AppService {
	out := cloneServices(job)
	byName := map[string]AppService{}
	for _, s := range desired {
		byName[s.Name] = s
	}
	for i := range out {
		if d, ok := byName[out[i].Name]; ok {
			out[i].Replicas = EffectiveReplicas(d.Replicas)
			if len(d.ReplicaPorts) > 0 {
				out[i].ReplicaPorts = append([]int(nil), d.ReplicaPorts...)
			}
			if len(d.Containers) > 0 {
				out[i].Containers = append([]string(nil), d.Containers...)
			}
		}
		if out[i].Replicas < 1 {
			out[i].Replicas = 1
		}
	}
	return out
}

// ScalingStatusPayload summarizes replica counts across apps.
func (s *Store) ScalingStatusPayload() map[string]any {
	apps, err := s.ListApps()
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	totalReplicas := 0
	scaledApps := 0
	for _, a := range apps {
		if a.Status == "destroyed" || a.Kind == "preview" {
			continue
		}
		n := EffectiveReplicas(a.Replicas)
		if len(a.Services) > 0 {
			n = 0
			for _, svc := range a.Services {
				n += EffectiveReplicas(svc.Replicas)
			}
			if n == 0 {
				n = len(a.Services)
			}
		}
		totalReplicas += n
		if EffectiveReplicas(a.Replicas) > 1 {
			scaledApps++
		}
		for _, svc := range a.Services {
			if EffectiveReplicas(svc.Replicas) > 1 {
				scaledApps++
				break
			}
		}
	}
	return map[string]any{
		"singleHost":     true,
		"maxReplicas":    MaxReplicas,
		"totalReplicas":  totalReplicas,
		"scaledApps":     scaledApps,
		"multiNode":      false,
		"multiNodeNote":  "Multi-node / second VPS is not implemented yet — scale N replicas on one host; path notes live in the README.",
		"note":           "Horizontal scale on a single host: Caddy load-balances replica upstreams.",
	}
}
