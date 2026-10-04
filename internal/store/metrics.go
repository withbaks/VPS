package store

import (
	"fmt"
	"time"
)

const (
	defaultMetricRetention = 15 * time.Minute
	defaultMetricLimit     = 120
)

func metricSchemaStatements() []string {
	return []string{
		`CREATE TABLE IF NOT EXISTS metric_samples (
  id BIGSERIAL PRIMARY KEY,
  app_id TEXT NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
  app_slug TEXT NOT NULL,
  service TEXT NOT NULL DEFAULT '',
  container TEXT NOT NULL,
  cpu_percent DOUBLE PRECISION NOT NULL DEFAULT 0,
  mem_usage_bytes BIGINT NOT NULL DEFAULT 0,
  mem_limit_bytes BIGINT NOT NULL DEFAULT 0,
  mem_percent DOUBLE PRECISION NOT NULL DEFAULT 0,
  restart_count INT NOT NULL DEFAULT 0,
  collected_at TIMESTAMPTZ NOT NULL
)`,
		`CREATE INDEX IF NOT EXISTS metric_samples_app_collected_idx
  ON metric_samples (app_id, collected_at DESC)`,
		`CREATE INDEX IF NOT EXISTS metric_samples_app_service_collected_idx
  ON metric_samples (app_id, service, collected_at DESC)`,
	}
}

func init() {
	schemaStatements = append(schemaStatements, metricSchemaStatements()...)
}

// MetricSample is one Docker stats snapshot for an app/service container.
type MetricSample struct {
	AppID          string    `json:"appId"`
	AppSlug        string    `json:"appSlug"`
	Service        string    `json:"service,omitempty"`
	Container      string    `json:"container"`
	CPUPercent     float64   `json:"cpuPercent"`
	MemUsageBytes  int64     `json:"memUsageBytes"`
	MemLimitBytes  int64     `json:"memLimitBytes"`
	MemPercent     float64   `json:"memPercent"`
	RestartCount   int       `json:"restartCount"`
	CollectedAt    time.Time `json:"collectedAt"`
}

// MetricSeries groups recent samples for one container/service.
type MetricSeries struct {
	AppID        string         `json:"appId"`
	AppSlug      string         `json:"appSlug"`
	Service      string         `json:"service,omitempty"`
	Container    string         `json:"container"`
	Current      *MetricSample  `json:"current,omitempty"`
	History      []MetricSample `json:"history"`
	SampleCount  int            `json:"sampleCount"`
	OldestAt     *time.Time     `json:"oldestAt,omitempty"`
	NewestAt     *time.Time     `json:"newestAt,omitempty"`
}

// IngestMetricSamples stores a batch of agent-collected samples and prunes old rows.
func (s *Store) IngestMetricSamples(samples []MetricSample) (int, error) {
	if len(samples) == 0 {
		return 0, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`
INSERT INTO metric_samples (
  app_id, app_slug, service, container,
  cpu_percent, mem_usage_bytes, mem_limit_bytes, mem_percent,
  restart_count, collected_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	n := 0
	for _, sample := range samples {
		if sample.AppID == "" || sample.Container == "" {
			continue
		}
		collected := sample.CollectedAt.UTC()
		if collected.IsZero() {
			collected = time.Now().UTC()
		}
		if _, err := stmt.Exec(
			sample.AppID,
			sample.AppSlug,
			sample.Service,
			sample.Container,
			sample.CPUPercent,
			sample.MemUsageBytes,
			sample.MemLimitBytes,
			sample.MemPercent,
			sample.RestartCount,
			collected,
		); err != nil {
			return 0, fmt.Errorf("insert metric sample: %w", err)
		}
		n++
	}

	cutoff := time.Now().UTC().Add(-defaultMetricRetention)
	if _, err := tx.Exec(`DELETE FROM metric_samples WHERE collected_at < $1`, cutoff); err != nil {
		return 0, fmt.Errorf("prune metrics: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return n, nil
}

// ListAppMetrics returns current + recent history for an app (by id or slug).
func (s *Store) ListAppMetrics(appIDOrSlug string, limit int) ([]MetricSeries, error) {
	app, ok := s.resolveAppRef(appIDOrSlug)
	if !ok {
		return nil, fmt.Errorf("app not found")
	}
	if limit <= 0 || limit > 500 {
		limit = defaultMetricLimit
	}

	rows, err := s.db.Query(`
SELECT app_id, app_slug, service, container,
       cpu_percent, mem_usage_bytes, mem_limit_bytes, mem_percent,
       restart_count, collected_at
FROM metric_samples
WHERE app_id = $1
ORDER BY collected_at DESC
LIMIT $2
`, app.ID, limit*8) // over-fetch then group per service/container
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byKey := map[string]*MetricSeries{}
	order := []string{}
	for rows.Next() {
		var sample MetricSample
		if err := rows.Scan(
			&sample.AppID, &sample.AppSlug, &sample.Service, &sample.Container,
			&sample.CPUPercent, &sample.MemUsageBytes, &sample.MemLimitBytes, &sample.MemPercent,
			&sample.RestartCount, &sample.CollectedAt,
		); err != nil {
			return nil, err
		}
		key := sample.Service + "\x00" + sample.Container
		series, exists := byKey[key]
		if !exists {
			series = &MetricSeries{
				AppID:     sample.AppID,
				AppSlug:   sample.AppSlug,
				Service:   sample.Service,
				Container: sample.Container,
				History:   []MetricSample{},
			}
			byKey[key] = series
			order = append(order, key)
		}
		if len(series.History) >= limit {
			continue
		}
		series.History = append(series.History, sample)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]MetricSeries, 0, len(order))
	for _, key := range order {
		series := byKey[key]
		// History is newest-first from SQL; reverse to oldest→newest for charts.
		for i, j := 0, len(series.History)-1; i < j; i, j = i+1, j-1 {
			series.History[i], series.History[j] = series.History[j], series.History[i]
		}
		series.SampleCount = len(series.History)
		if series.SampleCount > 0 {
			cur := series.History[series.SampleCount-1]
			series.Current = &cur
			oldest := series.History[0].CollectedAt
			newest := cur.CollectedAt
			series.OldestAt = &oldest
			series.NewestAt = &newest
		}
		out = append(out, *series)
	}

	// If no samples yet but app has known containers, return empty series stubs.
	if len(out) == 0 {
		if len(app.Services) > 0 {
			for _, svc := range app.Services {
				if svc.Container == "" {
					continue
				}
				out = append(out, MetricSeries{
					AppID:     app.ID,
					AppSlug:   app.Slug,
					Service:   svc.Name,
					Container: svc.Container,
					History:   []MetricSample{},
				})
			}
		} else if app.Container != "" {
			out = append(out, MetricSeries{
				AppID:     app.ID,
				AppSlug:   app.Slug,
				Container: app.Container,
				History:   []MetricSample{},
			})
		}
	}
	return out, nil
}

// MetricsStatusPayload summarizes whether the agent has reported samples recently.
func (s *Store) MetricsStatusPayload() map[string]any {
	var newest time.Time
	var count int
	err := s.db.QueryRow(`
SELECT COUNT(*), COALESCE(MAX(collected_at), TIMESTAMPTZ 'epoch')
FROM metric_samples
WHERE collected_at > NOW() - INTERVAL '2 minutes'
`).Scan(&count, &newest)
	if err != nil {
		return map[string]any{"collecting": false, "error": err.Error()}
	}
	collecting := count > 0 && time.Since(newest) < 30*time.Second
	payload := map[string]any{
		"collecting": collecting,
		"recentSamples": count,
		"intervalHint":  "5s",
		"retention":     "15m",
		"note":          "CPU, memory, and restart counts from Docker stats on the VPS agent.",
	}
	if !newest.IsZero() && newest.Unix() > 0 {
		payload["newestAt"] = newest.UTC().Format(time.RFC3339)
	}
	return payload
}
