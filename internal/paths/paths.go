package paths

import (
	"os"
	"path/filepath"
)

// DefaultAPIDataDir returns ~/.local/share/baks/api (or $XDG_DATA_HOME/baks/api).
func DefaultAPIDataDir() string {
	return filepath.Join(xdgDataHome(), "baks", "api")
}

// DefaultAgentHome returns ~/.local/share/baks/agent (or $XDG_DATA_HOME/baks/agent).
func DefaultAgentHome() string {
	return filepath.Join(xdgDataHome(), "baks", "agent")
}

func xdgDataHome() string {
	if v := os.Getenv("XDG_DATA_HOME"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(os.TempDir(), "baks-xdg-data")
	}
	return filepath.Join(home, ".local", "share")
}
