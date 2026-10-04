package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCaddyfileMultiUpstream(t *testing.T) {
	dir := t.TempDir()
	p := NewProxy(dir, 43180, 43181, "localhost", TLSModeInternal)
	p.mu.Lock()
	p.routes["hello"] = route{
		Slug:      "hello",
		HostPorts: []int{43201, 43202, 43203},
	}
	err := p.writeCaddyfileLocked()
	p.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "Caddyfile"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if !strings.Contains(body, "reverse_proxy 127.0.0.1:43201 127.0.0.1:43202 127.0.0.1:43203") {
		t.Fatalf("missing multi upstream reverse_proxy:\n%s", body)
	}
	if !strings.Contains(body, "lb_policy round_robin") {
		t.Fatalf("missing lb_policy:\n%s", body)
	}
	if !strings.Contains(body, "http://hello.localhost:43181") {
		t.Fatalf("missing HTTP demo site block:\n%s", body)
	}
}

func TestCaddyfileSingleUpstreamNoLBBlock(t *testing.T) {
	dir := t.TempDir()
	p := NewProxy(dir, 43180, 43181, "localhost", TLSModeInternal)
	p.mu.Lock()
	p.routes["hello"] = route{
		Slug:      "hello",
		HostPorts: []int{43200},
	}
	err := p.writeCaddyfileLocked()
	p.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "Caddyfile"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if strings.Contains(body, "lb_policy") {
		t.Fatalf("single upstream should not set lb_policy:\n%s", body)
	}
	if !strings.Contains(body, "reverse_proxy 127.0.0.1:43200\n") {
		t.Fatalf("missing single upstream:\n%s", body)
	}
}
