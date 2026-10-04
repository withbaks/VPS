// Package manifest parses baks.toml / baks.yaml app definitions.
package manifest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

// File names looked up in a project root (first match wins).
var FileNames = []string{"baks.toml", "baks.yaml", "baks.yml"}

// Manifest describes an app and its services.
type Manifest struct {
	Name     string          `toml:"name" yaml:"name"`
	Services []ServiceSpec   `toml:"services" yaml:"services"`
}

// ServiceSpec is the desired build/run config for one process in an app group.
type ServiceSpec struct {
	Name       string `toml:"name" yaml:"name" json:"name"`
	Path       string `toml:"path" yaml:"path" json:"path"`
	Dockerfile string `toml:"dockerfile" yaml:"dockerfile" json:"dockerfile,omitempty"`
	Port       int    `toml:"port" yaml:"port" json:"port"`
	Public     *bool  `toml:"public" yaml:"public" json:"public"`
	Health     string `toml:"health" yaml:"health" json:"healthPath,omitempty"`
	Primary    bool   `toml:"primary" yaml:"primary" json:"primary,omitempty"`
}

// Find returns the path to a manifest in dir, or "".
func Find(dir string) string {
	for _, name := range FileNames {
		p := filepath.Join(dir, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

// Load reads and validates a manifest from path.
func Load(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m Manifest
	switch strings.ToLower(filepath.Ext(path)) {
	case ".toml":
		if err := toml.Unmarshal(data, &m); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &m); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
	default:
		return nil, fmt.Errorf("unsupported manifest %s", path)
	}
	if err := m.Normalize(); err != nil {
		return nil, err
	}
	return &m, nil
}

// LoadFromDir finds and loads a manifest under dir. Returns (nil, nil) if none.
func LoadFromDir(dir string) (*Manifest, error) {
	p := Find(dir)
	if p == "" {
		return nil, nil
	}
	return Load(p)
}

// Normalize fills defaults and validates.
func (m *Manifest) Normalize() error {
	if m == nil {
		return fmt.Errorf("nil manifest")
	}
	if len(m.Services) == 0 {
		return fmt.Errorf("manifest needs at least one [[services]] entry")
	}
	seen := map[string]struct{}{}
	primaryCount := 0
	for i := range m.Services {
		svc := &m.Services[i]
		svc.Name = slugify(svc.Name)
		if svc.Name == "" {
			return fmt.Errorf("service[%d]: name required", i)
		}
		if _, ok := seen[svc.Name]; ok {
			return fmt.Errorf("duplicate service name %q", svc.Name)
		}
		seen[svc.Name] = struct{}{}
		if svc.Path == "" {
			svc.Path = "."
		}
		svc.Path = filepath.Clean(svc.Path)
		if svc.Dockerfile == "" {
			svc.Dockerfile = "Dockerfile"
		}
		if svc.Port <= 0 {
			svc.Port = 8080
		}
		if svc.Health == "" {
			svc.Health = "/health"
		}
		if svc.Public == nil {
			// Default: first service public, others private.
			pub := i == 0
			svc.Public = &pub
		}
		if svc.Primary {
			primaryCount++
		}
	}
	if primaryCount == 0 {
		// Prefer first public service as primary for app URL.
		for i := range m.Services {
			if m.Services[i].Public != nil && *m.Services[i].Public {
				m.Services[i].Primary = true
				break
			}
		}
		if !m.Services[0].Primary {
			m.Services[0].Primary = true
			pub := true
			m.Services[0].Public = &pub
		}
	}
	if primaryCount > 1 {
		return fmt.Errorf("only one service may be primary=true")
	}
	return nil
}

// IsPublic reports whether the service is exposed via Caddy.
func (s ServiceSpec) IsPublic() bool {
	return s.Public != nil && *s.Public
}

func slugify(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	prevDash := false
	for _, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
