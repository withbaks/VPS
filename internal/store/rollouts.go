package store

import "strings"

const (
	StrategyRolling  = "rolling"
	StrategyRecreate = "recreate"
)

// NormalizeStrategy returns rolling, recreate, or "" if unrecognized/empty.
func NormalizeStrategy(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case StrategyRolling, "roll":
		return StrategyRolling
	case StrategyRecreate, "replace", "all-at-once", "recreate-all":
		return StrategyRecreate
	default:
		return ""
	}
}

// DefaultStrategy chooses rolling when replicas > 1 for image-changing jobs.
// Scale/destroy keep recreate (scale already drains; destroy tears down).
func DefaultStrategy(replicas int, kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "scale", "destroy":
		return StrategyRecreate
	}
	if EffectiveReplicas(replicas) > 1 {
		return StrategyRolling
	}
	return StrategyRecreate
}

// ResolveStrategy prefers an explicit strategy, else DefaultStrategy.
func ResolveStrategy(explicit string, replicas int, kind string) string {
	if s := NormalizeStrategy(explicit); s != "" {
		return s
	}
	return DefaultStrategy(replicas, kind)
}

// RolloutsStatusPayload is embedded in GET /v1/status.
func (s *Store) RolloutsStatusPayload() map[string]any {
	deploys, err := s.ListDeploys()
	active := 0
	rolling := 0
	if err == nil {
		for _, d := range deploys {
			switch d.Status {
			case "queued", "building", "starting":
				active++
				if NormalizeStrategy(d.Strategy) == StrategyRolling || d.Strategy == StrategyRolling {
					rolling++
				}
			}
		}
	}
	return map[string]any{
		"strategies":     []string{StrategyRolling, StrategyRecreate},
		"defaultWhenN":   StrategyRolling,
		"defaultWhenOne": StrategyRecreate,
		"batchDefault":   1,
		"activeDeploys":  active,
		"activeRolling":  rolling,
		"note":           "Rolling deploy drains each replica from Caddy, replaces it, health-gates, then promotes. Failed health aborts and restores the previous image on updated replicas.",
	}
}
