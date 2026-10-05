package agent

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// TLS modes for the edge proxy.
const (
	TLSModeInternal = "internal" // Caddy local CA (default for demos / single-host)
	TLSModeOff      = "off"      // plain HTTP
	TLSModeACME     = "acme"     // public Let's Encrypt (needs public DNS + inbound 80/443)
)

type route struct {
	Slug          string
	HostPorts     []int
	CustomDomains []string
}

type Proxy struct {
	mu         sync.Mutex
	dir        string
	dataDir    string
	listenPort int
	httpPort   int
	baseDomain string
	tlsMode    string
	acmeEmail  string
	routes     map[string]route
	cmd        *exec.Cmd
}

func NewProxy(dir string, listenPort, httpPort int, baseDomain, tlsMode string) *Proxy {
	return NewProxyOpts(ProxyOpts{
		Dir:        dir,
		ListenPort: listenPort,
		HTTPPort:   httpPort,
		BaseDomain: baseDomain,
		TLSMode:    tlsMode,
	})
}

type ProxyOpts struct {
	Dir        string
	ListenPort int
	HTTPPort   int
	BaseDomain string
	TLSMode    string
	ACMEEmail  string
}

func NewProxyOpts(opts ProxyOpts) *Proxy {
	tlsMode := normalizeTLSMode(opts.TLSMode)
	listenPort := opts.ListenPort
	httpPort := opts.HTTPPort
	if tlsMode == TLSModeACME {
		if listenPort == 0 {
			listenPort = 443
		}
		if httpPort == 0 {
			httpPort = 80
		}
	} else if httpPort == 0 && tlsMode != TLSModeOff {
		if listenPort == 0 {
			listenPort = 43180
		}
		httpPort = listenPort + 1
	} else if listenPort == 0 {
		listenPort = 43180
	}
	return &Proxy{
		dir:        opts.Dir,
		dataDir:    filepath.Join(opts.Dir, "data"),
		listenPort: listenPort,
		httpPort:   httpPort,
		baseDomain: opts.BaseDomain,
		tlsMode:    tlsMode,
		acmeEmail:  strings.TrimSpace(opts.ACMEEmail),
		routes:     make(map[string]route),
	}
}

func normalizeTLSMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case TLSModeOff, "http", "disabled", "none":
		return TLSModeOff
	case TLSModeACME, "letsencrypt", "le":
		return TLSModeACME
	default:
		return TLSModeInternal
	}
}

// ValidateACMEBaseDomain rejects empty/localhost domains for public LE.
func ValidateACMEBaseDomain(domain string) error {
	d := strings.ToLower(strings.TrimSpace(domain))
	if d == "" {
		return fmt.Errorf("BAKS_BASE_DOMAIN required for TLS mode=acme")
	}
	if d == "localhost" || strings.HasSuffix(d, ".localhost") || d == "127.0.0.1" || d == "::1" {
		return fmt.Errorf("BAKS_BASE_DOMAIN %q is not valid for TLS mode=acme (need a public DNS name)", domain)
	}
	return nil
}

func (p *Proxy) TLSMode() string { return p.tlsMode }

func (p *Proxy) CARootPath() string {
	return filepath.Join(p.dataDir, "caddy", "pki", "authorities", "local", "root.crt")
}

// SetRoute installs or updates a host route with one or more upstream host ports (round-robin LB).
func (p *Proxy) SetRoute(slug string, hostPorts []int, customDomains []string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	ports := normalizePorts(hostPorts)
	if len(ports) == 0 {
		return fmt.Errorf("SetRoute %s: no host ports", slug)
	}
	domains := dedupeHostnames(customDomains)
	if prev, ok := p.routes[slug]; ok && sameInts(prev.HostPorts, ports) && sameStrings(prev.CustomDomains, domains) {
		return nil
	}
	p.routes[slug] = route{
		Slug:          slug,
		HostPorts:     ports,
		CustomDomains: domains,
	}
	return p.rewriteAndReloadLocked()
}

func (p *Proxy) RemoveRoute(slug string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.routes[slug]; !ok {
		return nil
	}
	delete(p.routes, slug)
	return p.rewriteAndReloadLocked()
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sameInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func normalizePorts(in []int) []int {
	seen := map[int]struct{}{}
	var out []int
	for _, p := range in {
		if p <= 0 {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	sort.Ints(out)
	return out
}

func (p *Proxy) AppURL(slug string) string {
	return p.hostURL(fmt.Sprintf("%s.%s", slug, p.baseDomain))
}

// AppHTTPURL returns the plaintext HTTP demo URL (no browser cert warning).
// Empty when TLS is off (AppURL is already HTTP) or when no HTTP port is configured.
func (p *Proxy) AppHTTPURL(slug string) string {
	if p.tlsMode == TLSModeOff || p.httpPort <= 0 {
		return ""
	}
	host := fmt.Sprintf("%s.%s", slug, p.baseDomain)
	if p.httpPort == 80 {
		return fmt.Sprintf("http://%s", host)
	}
	return fmt.Sprintf("http://%s:%d", host, p.httpPort)
}

func (p *Proxy) HTTPPort() int { return p.httpPort }

func (p *Proxy) hostURL(host string) string {
	scheme := "http"
	if p.tlsMode != TLSModeOff {
		scheme = "https"
	}
	port := p.listenPort
	if (scheme == "https" && port == 443) || (scheme == "http" && port == 80) {
		return fmt.Sprintf("%s://%s", scheme, host)
	}
	return fmt.Sprintf("%s://%s:%d", scheme, host, port)
}

func (p *Proxy) Ensure() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := os.MkdirAll(p.dir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(p.dataDir, 0o755); err != nil {
		return err
	}
	if err := p.writeCaddyfileLocked(); err != nil {
		return err
	}
	if p.cmd != nil && p.cmd.Process != nil {
		return nil
	}
	return p.EnsureUnlocked()
}

func (p *Proxy) rewriteAndReloadLocked() error {
	if err := p.writeCaddyfileLocked(); err != nil {
		return err
	}
	cfg := filepath.Join(p.dir, "Caddyfile")
	if p.cmd == nil || p.cmd.Process == nil {
		return p.EnsureUnlocked()
	}
	_, err := runCmd("caddy", "reload", "--config", cfg, "--adapter", "caddyfile")
	if err != nil {
		_ = p.cmd.Process.Kill()
		p.cmd = nil
		return p.EnsureUnlocked()
	}
	return nil
}

func (p *Proxy) EnsureUnlocked() error {
	if err := os.MkdirAll(p.dir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(p.dataDir, 0o755); err != nil {
		return err
	}
	if err := p.writeCaddyfileLocked(); err != nil {
		return err
	}
	cfg := filepath.Join(p.dir, "Caddyfile")
	cmd := exec.Command("caddy", "run", "--config", cfg, "--adapter", "caddyfile")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(),
		"XDG_DATA_HOME="+p.dataDir,
		"XDG_CONFIG_HOME="+filepath.Join(p.dir, "config"),
	)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start caddy: %w", err)
	}
	p.cmd = cmd
	go func() { _ = cmd.Wait() }()
	return nil
}

func (p *Proxy) writeCaddyfileLocked() error {
	if err := os.MkdirAll(p.dir, 0o755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("# Managed by Cloud with Baks agent - do not edit by hand\n")
	b.WriteString("{\n")
	if p.tlsMode == TLSModeACME && p.acmeEmail != "" {
		b.WriteString(fmt.Sprintf("\temail %s\n", p.acmeEmail))
	}
	switch p.tlsMode {
	case TLSModeOff:
		b.WriteString("\tauto_https off\n")
		b.WriteString(fmt.Sprintf("\thttp_port %d\n", p.listenPort))
	case TLSModeACME:
		b.WriteString("\tauto_https disable_redirects\n")
		b.WriteString(fmt.Sprintf("\thttps_port %d\n", p.listenPort))
		if p.httpPort > 0 {
			b.WriteString(fmt.Sprintf("\thttp_port %d\n", p.httpPort))
		}
	default: // internal
		// Host-based sites + https_port (no port in site address) - reliable on custom ports.
		b.WriteString("\tauto_https disable_redirects\n")
		b.WriteString(fmt.Sprintf("\thttps_port %d\n", p.listenPort))
		if p.httpPort > 0 {
			b.WriteString(fmt.Sprintf("\thttp_port %d\n", p.httpPort))
		}
		b.WriteString("\tlocal_certs\n")
	}
	b.WriteString("\tservers {\n")
	b.WriteString("\t\tprotocols h1 h2\n")
	b.WriteString("\t}\n")
	b.WriteString("}\n\n")

	// Default catch-all / edge landing
	if p.tlsMode == TLSModeOff {
		b.WriteString(fmt.Sprintf(":%d {\n", p.listenPort))
		b.WriteString("\trespond \"Cloud with Baks edge - deploy an app with baks deploy\" 200\n")
		b.WriteString("}\n\n")
	} else {
		// Use base domain host so SNI + internal certs work (avoid bare :port TLS pitfalls).
		b.WriteString(fmt.Sprintf("%s {\n", p.baseDomain))
		if p.tlsMode == TLSModeInternal {
			b.WriteString("\ttls internal\n")
		}
		b.WriteString("\trespond \"Cloud with Baks edge - deploy an app with baks deploy\" 200\n")
		b.WriteString("}\n\n")
		// Explicit HTTP landing so juniors can open without a cert scare.
		if p.httpPort > 0 {
			b.WriteString(fmt.Sprintf("%s {\n", p.httpSiteAddr(p.baseDomain)))
			b.WriteString("\trespond \"Cloud with Baks edge - deploy an app with baks deploy\" 200\n")
			b.WriteString("}\n\n")
		}
	}

	slugs := make([]string, 0, len(p.routes))
	for slug := range p.routes {
		slugs = append(slugs, slug)
	}
	sort.Strings(slugs)
	for _, slug := range slugs {
		rt := p.routes[slug]
		hosts := []string{fmt.Sprintf("%s.%s", slug, p.baseDomain)}
		hosts = append(hosts, rt.CustomDomains...)
		for _, host := range hosts {
			b.WriteString(p.siteBlock(host, rt.HostPorts))
		}
	}

	return os.WriteFile(filepath.Join(p.dir, "Caddyfile"), []byte(b.String()), 0o644)
}

func (p *Proxy) httpSiteAddr(host string) string {
	if p.httpPort == 80 {
		return fmt.Sprintf("http://%s", host)
	}
	return fmt.Sprintf("http://%s:%d", host, p.httpPort)
}

func (p *Proxy) siteBlock(host string, hostPorts []int) string {
	var b strings.Builder
	upstreams := make([]string, 0, len(hostPorts))
	for _, port := range hostPorts {
		upstreams = append(upstreams, fmt.Sprintf("127.0.0.1:%d", port))
	}
	proxyLine := "\treverse_proxy " + strings.Join(upstreams, " ")
	if len(upstreams) > 1 {
		proxyLine += " {\n\t\tlb_policy round_robin\n\t}"
	}
	proxyLine += "\n"

	switch p.tlsMode {
	case TLSModeOff:
		b.WriteString(fmt.Sprintf("http://%s:%d {\n", host, p.listenPort))
		b.WriteString(proxyLine)
		b.WriteString("}\n\n")
	case TLSModeACME:
		// Hostname only - Caddy binds https_port; obtains Let's Encrypt when DNS allows.
		b.WriteString(fmt.Sprintf("%s {\n", host))
		b.WriteString(proxyLine)
		b.WriteString("}\n\n")
		if p.httpPort > 0 {
			b.WriteString(fmt.Sprintf("%s {\n", p.httpSiteAddr(host)))
			b.WriteString(proxyLine)
			b.WriteString("}\n\n")
		}
	default:
		b.WriteString(fmt.Sprintf("%s {\n", host))
		b.WriteString("\ttls internal\n")
		b.WriteString(proxyLine)
		b.WriteString("}\n\n")
		// Parallel HTTP site for demo browsing without trusting the local CA.
		if p.httpPort > 0 {
			b.WriteString(fmt.Sprintf("%s {\n", p.httpSiteAddr(host)))
			b.WriteString(proxyLine)
			b.WriteString("}\n\n")
		}
	}
	return b.String()
}

func dedupeHostnames(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, h := range in {
		h = strings.ToLower(strings.TrimSpace(h))
		if h == "" {
			continue
		}
		if _, ok := seen[h]; ok {
			continue
		}
		seen[h] = struct{}{}
		out = append(out, h)
	}
	sort.Strings(out)
	return out
}
