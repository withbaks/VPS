package paths

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultDirsUnderXDGOrHome(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/tmp/xdg-test-data")
	api := DefaultAPIDataDir()
	agent := DefaultAgentHome()
	if api != filepath.Join("/tmp/xdg-test-data", "baks", "api") {
		t.Fatalf("api=%q", api)
	}
	if agent != filepath.Join("/tmp/xdg-test-data", "baks", "agent") {
		t.Fatalf("agent=%q", agent)
	}

	t.Setenv("XDG_DATA_HOME", "")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	api = DefaultAPIDataDir()
	if !strings.HasPrefix(api, filepath.Join(home, ".local", "share", "baks")) {
		t.Fatalf("expected home-based api dir, got %q", api)
	}
}
