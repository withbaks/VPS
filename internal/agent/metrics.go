package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cloudwithbaks/baks/internal/store"
)

const metricsInterval = 5 * time.Second

type containerMeta struct {
	Name         string
	AppSlug      string
	Service      string
	RestartCount int
}

func (d *Daemon) metricsLoop() {
	// Small delay so the control plane is up before the first push.
	time.Sleep(2 * time.Second)
	t := time.NewTicker(metricsInterval)
	defer t.Stop()
	for {
		if err := d.collectAndReportMetrics(); err != nil {
			log.Printf("metrics: %v", err)
		}
		<-t.C
	}
}

func (d *Daemon) collectAndReportMetrics() error {
	samples, err := collectDockerMetrics()
	if err != nil {
		return err
	}
	if len(samples) == 0 {
		return nil
	}

	// Resolve app IDs from control plane so samples land under the right app.
	apps, err := d.listAppsForMetrics()
	if err != nil {
		return err
	}
	bySlug := map[string]string{}
	for _, a := range apps {
		bySlug[a.Slug] = a.ID
	}

	out := make([]store.MetricSample, 0, len(samples))
	now := time.Now().UTC()
	for _, sample := range samples {
		appID := bySlug[sample.AppSlug]
		if appID == "" {
			continue
		}
		sample.AppID = appID
		if sample.CollectedAt.IsZero() {
			sample.CollectedAt = now
		}
		out = append(out, sample)
	}
	if len(out) == 0 {
		return nil
	}

	body, err := json.Marshal(map[string]any{
		"agentId": d.cfg.AgentID,
		"samples": out,
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, d.cfg.APIURL+"/v1/agent/metrics", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	d.authorize(req)
	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("POST /v1/agent/metrics → %s", resp.Status)
	}
	return nil
}

func (d *Daemon) listAppsForMetrics() ([]store.App, error) {
	resp, err := d.doJSON(http.MethodGet, "/v1/agent/apps", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("GET /v1/apps → %s", resp.Status)
	}
	var body struct {
		Apps []store.App `json:"apps"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}
	return body.Apps, nil
}

func collectDockerMetrics() ([]store.MetricSample, error) {
	metas, err := listManagedContainers()
	if err != nil {
		return nil, err
	}
	if len(metas) == 0 {
		return nil, nil
	}

	names := make([]string, 0, len(metas))
	byName := map[string]containerMeta{}
	for _, m := range metas {
		names = append(names, m.Name)
		byName[m.Name] = m
		// docker stats may use name without leading slash; inspect uses /name
		byName[strings.TrimPrefix(m.Name, "/")] = m
	}

	statsArgs := append([]string{
		"stats", "--no-stream", "--format",
		"{{.Name}}|{{.CPUPerc}}|{{.MemUsage}}|{{.MemPerc}}",
	}, names...)
	statsOut, err := runCmd("docker", statsArgs...)
	if err != nil {
		// Retry with trimmed names (no leading slash)
		trimmed := make([]string, len(names))
		for i, n := range names {
			trimmed[i] = strings.TrimPrefix(n, "/")
		}
		statsArgs = append([]string{
			"stats", "--no-stream", "--format",
			"{{.Name}}|{{.CPUPerc}}|{{.MemUsage}}|{{.MemPerc}}",
		}, trimmed...)
		statsOut, err = runCmd("docker", statsArgs...)
		if err != nil {
			return nil, err
		}
	}

	now := time.Now().UTC()
	samples := []store.MetricSample{}
	for _, line := range strings.Split(statsOut, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) < 4 {
			continue
		}
		name := strings.TrimPrefix(strings.TrimSpace(parts[0]), "/")
		meta, ok := byName[name]
		if !ok {
			meta, ok = byName["/"+name]
		}
		if !ok || meta.AppSlug == "" {
			continue
		}
		cpu := parsePercent(parts[1])
		memUsage, memLimit := parseMemUsage(parts[2])
		memPct := parsePercent(parts[3])
		if memPct == 0 && memLimit > 0 {
			memPct = (float64(memUsage) / float64(memLimit)) * 100
		}
		samples = append(samples, store.MetricSample{
			AppSlug:       meta.AppSlug,
			Service:       meta.Service,
			Container:     name,
			CPUPercent:    cpu,
			MemUsageBytes: memUsage,
			MemLimitBytes: memLimit,
			MemPercent:    memPct,
			RestartCount:  meta.RestartCount,
			CollectedAt:   now,
		})
	}
	return samples, nil
}

func listManagedContainers() ([]containerMeta, error) {
	out, err := runCmd(
		"docker", "ps", "-a", "--filter", "label=baks.managed=true",
		"--format", "{{.Names}}",
	)
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			names = append(names, line)
		}
	}
	if len(names) == 0 {
		return nil, nil
	}

	metas := make([]containerMeta, 0, len(names))
	for _, name := range names {
		raw, err := runCmd(
			"docker", "inspect", "-f",
			`{{.Name}}|{{.RestartCount}}|{{index .Config.Labels "baks.app"}}|{{index .Config.Labels "baks.service"}}`,
			name,
		)
		if err != nil {
			continue
		}
		parts := strings.Split(strings.TrimSpace(raw), "|")
		if len(parts) < 4 {
			continue
		}
		restarts, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
		metas = append(metas, containerMeta{
			Name:         strings.TrimPrefix(strings.TrimSpace(parts[0]), "/"),
			RestartCount: restarts,
			AppSlug:      strings.TrimSpace(parts[2]),
			Service:      strings.TrimSpace(parts[3]),
		})
	}
	return metas, nil
}

func parsePercent(s string) float64 {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "%"))
	if s == "" || s == "--" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}

func parseMemUsage(s string) (used, limit int64) {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, "/")
	if len(parts) == 0 {
		return 0, 0
	}
	used = parseByteSize(parts[0])
	if len(parts) > 1 {
		limit = parseByteSize(parts[1])
	}
	return used, limit
}

func parseByteSize(s string) int64 {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" || s == "--" {
		return 0
	}
	// e.g. 45.23mib, 1.2gib, 512kib, 100b
	mult := int64(1)
	switch {
	case strings.HasSuffix(s, "gib"):
		mult = 1 << 30
		s = strings.TrimSuffix(s, "gib")
	case strings.HasSuffix(s, "gb"):
		mult = 1e9
		s = strings.TrimSuffix(s, "gb")
	case strings.HasSuffix(s, "mib"):
		mult = 1 << 20
		s = strings.TrimSuffix(s, "mib")
	case strings.HasSuffix(s, "mb"):
		mult = 1e6
		s = strings.TrimSuffix(s, "mb")
	case strings.HasSuffix(s, "kib"):
		mult = 1 << 10
		s = strings.TrimSuffix(s, "kib")
	case strings.HasSuffix(s, "kb"):
		mult = 1e3
		s = strings.TrimSuffix(s, "kb")
	case strings.HasSuffix(s, "b"):
		s = strings.TrimSuffix(s, "b")
	}
	s = strings.TrimSpace(s)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return int64(v * float64(mult))
}
