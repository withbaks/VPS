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

func TestNormalizeTLSMode(t *testing.T) {
	cases := map[string]string{
		"":            TLSModeInternal,
		"internal":    TLSModeInternal,
		"off":         TLSModeOff,
		"http":        TLSModeOff,
		"acme":        TLSModeACME,
		"letsencrypt": TLSModeACME,
		"LE":          TLSModeACME,
	}
	for in, want := range cases {
		if got := normalizeTLSMode(in); got != want {
			t.Errorf("normalizeTLSMode(%q)=%q want %q", in, got, want)
		}
	}
}

func TestValidateACMEBaseDomain(t *testing.T) {
	if err := ValidateACMEBaseDomain("example.com"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "localhost", "app.localhost", "127.0.0.1"} {
		if err := ValidateACMEBaseDomain(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestNewProxyOptsACMEDefaults(t *testing.T) {
	p := NewProxyOpts(ProxyOpts{
		Dir:        t.TempDir(),
		BaseDomain: "example.com",
		TLSMode:    TLSModeACME,
		ACMEEmail:  "ops@example.com",
	})
	if p.listenPort != 443 || p.httpPort != 80 {
		t.Fatalf("ports https=%d http=%d", p.listenPort, p.httpPort)
	}
	if p.acmeEmail != "ops@example.com" {
		t.Fatalf("email=%q", p.acmeEmail)
	}
}

func TestCaddyfileACME(t *testing.T) {
	dir := t.TempDir()
	p := NewProxyOpts(ProxyOpts{
		Dir:        dir,
		BaseDomain: "example.com",
		TLSMode:    TLSModeACME,
		ACMEEmail:  "ops@example.com",
	})
	p.mu.Lock()
	p.routes["hello"] = route{Slug: "hello", HostPorts: []int{43200}}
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
	if !strings.Contains(body, "email ops@example.com") {
		t.Fatalf("missing acme email:\n%s", body)
	}
	if !strings.Contains(body, "https_port 443") || !strings.Contains(body, "http_port 80") {
		t.Fatalf("missing public ports:\n%s", body)
	}
	if strings.Contains(body, "tls internal") || strings.Contains(body, "local_certs") {
		t.Fatalf("acme mode must not use internal CA:\n%s", body)
	}
	if !strings.Contains(body, "hello.example.com {\n") {
		t.Fatalf("missing host-only site block:\n%s", body)
	}
	if !strings.Contains(body, "http://hello.example.com {\n") {
		t.Fatalf("missing http://host (port 80) site:\n%s", body)
	}
}
