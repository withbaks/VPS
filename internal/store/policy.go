package store

import (
	"encoding/json"
	"fmt"
	"strings"
)

const metaDeployPolicyKey = "deploy_policy"

// DefaultDeployPolicy: main/master → production, PRs → preview.
func DefaultDeployPolicy() DeployPolicy {
	return DeployPolicy{
		ProductionBranches:     []string{"main", "master"},
		PreviewPullRequests:    true,
		PreviewNonProdBranches: false,
		PreviewTTLHours:        72,
	}
}

func (s *Store) GetDeployPolicy() (DeployPolicy, error) {
	var raw string
	err := s.db.QueryRow(`SELECT value FROM meta WHERE key = $1`, metaDeployPolicyKey).Scan(&raw)
	if err != nil {
		// Missing row → defaults (not an error for callers).
		return DefaultDeployPolicy(), nil
	}
	p := DefaultDeployPolicy()
	if strings.TrimSpace(raw) == "" {
		return p, nil
	}
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return DefaultDeployPolicy(), fmt.Errorf("parse deploy policy: %w", err)
	}
	p = normalizeDeployPolicy(p)
	return p, nil
}

func (s *Store) SetDeployPolicy(p DeployPolicy) (DeployPolicy, error) {
	p = normalizeDeployPolicy(p)
	raw, err := json.Marshal(p)
	if err != nil {
		return DeployPolicy{}, err
	}
	_, err = s.db.Exec(`
INSERT INTO meta(key, value) VALUES ($1, $2)
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value
`, metaDeployPolicyKey, string(raw))
	if err != nil {
		return DeployPolicy{}, err
	}
	return p, nil
}

func normalizeDeployPolicy(p DeployPolicy) DeployPolicy {
	if len(p.ProductionBranches) == 0 {
		p.ProductionBranches = []string{"main", "master"}
	}
	cleaned := make([]string, 0, len(p.ProductionBranches))
	seen := map[string]struct{}{}
	for _, b := range p.ProductionBranches {
		b = strings.TrimSpace(b)
		if b == "" {
			continue
		}
		key := strings.ToLower(b)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		cleaned = append(cleaned, b)
	}
	if len(cleaned) == 0 {
		cleaned = []string{"main", "master"}
	}
	p.ProductionBranches = cleaned
	if p.PreviewTTLHours <= 0 {
		p.PreviewTTLHours = 72
	}
	if p.PreviewTTLHours > 24*30 {
		p.PreviewTTLHours = 24 * 30
	}
	return p
}

func (p DeployPolicy) IsProductionBranch(branch string) bool {
	branch = strings.TrimSpace(branch)
	for _, b := range p.ProductionBranches {
		if strings.EqualFold(b, branch) {
			return true
		}
	}
	return false
}
