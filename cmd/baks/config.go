package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type cliConfig struct {
	APIURL string `json:"apiUrl,omitempty"`
	Token  string `json:"token,omitempty"`
	Team   string `json:"team,omitempty"`
	Email  string `json:"email,omitempty"`
}

func configPath() string {
	if v := os.Getenv("BAKS_CONFIG"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(os.TempDir(), "baks-config.json")
	}
	return filepath.Join(home, ".config", "baks", "config.json")
}

func loadConfig() cliConfig {
	var cfg cliConfig
	raw, err := os.ReadFile(configPath())
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(raw, &cfg)
	return cfg
}

func saveConfig(cfg cliConfig) error {
	path := configPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

func currentToken() string {
	if v := os.Getenv("BAKS_API_TOKEN"); v != "" {
		return v
	}
	return loadConfig().Token
}

func currentTeam() string {
	if v := os.Getenv("BAKS_TEAM"); v != "" {
		return v
	}
	return loadConfig().Team
}

func authorizeRequest(req *http.Request) {
	if req == nil {
		return
	}
	base := apiBase()
	if !strings.HasPrefix(req.URL.String(), base) && req.URL.Host != "" {
		// Still authorize if host matches API host
		if u := strings.TrimPrefix(strings.TrimPrefix(base, "http://"), "https://"); !strings.HasPrefix(req.URL.Host, strings.Split(u, "/")[0]) {
			return
		}
	}
	if tok := currentToken(); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	if team := currentTeam(); team != "" {
		req.Header.Set("X-Baks-Team", team)
	}
}

type authRoundTripper struct {
	base http.RoundTripper
}

func (t authRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	// Clone to avoid mutating caller's request unexpectedly across retries.
	r2 := req.Clone(req.Context())
	authorizeRequest(r2)
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(r2)
}

func installAuthTransport() {
	base := http.DefaultTransport
	http.DefaultTransport = authRoundTripper{base: base}
	if http.DefaultClient != nil {
		http.DefaultClient.Transport = http.DefaultTransport
	}
}

func runLogin(args []string) error {
	email := ""
	token := ""
	name := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--email", "-e":
			i++
			if i < len(args) {
				email = args[i]
			}
		case "--token", "-t":
			i++
			if i < len(args) {
				token = args[i]
			}
		case "--name":
			i++
			if i < len(args) {
				name = args[i]
			}
		case "--help", "-h":
			fmt.Print(`Usage:
  baks login --email you@example.com [--name "You"]
  baks login --token baks_...

Stores token + default team in ~/.config/baks/config.json
Env overrides: BAKS_API_TOKEN, BAKS_TEAM, BAKS_API_URL
`)
			return nil
		default:
			if !strings.HasPrefix(args[i], "-") && email == "" && token == "" {
				email = args[i]
			}
		}
	}

	cfg := loadConfig()
	if token != "" {
		resp, err := http.Post(apiBase()+"/v1/auth/token-login", "application/json",
			strings.NewReader(fmt.Sprintf(`{"token":%q}`, token)))
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		var out struct {
			User  struct{ Email, Name, ID string } `json:"user"`
			Team  struct{ Slug, Name, ID string }  `json:"team"`
			Error string                          `json:"error"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			return err
		}
		if resp.StatusCode >= 300 {
			return fmt.Errorf("%s", firstNonEmpty(out.Error, resp.Status))
		}
		cfg.Token = token
		cfg.Email = out.User.Email
		if out.Team.Slug != "" {
			cfg.Team = out.Team.Slug
		}
		cfg.APIURL = apiBase()
		if err := saveConfig(cfg); err != nil {
			return err
		}
		fmt.Printf("Logged in as %s\n", out.User.Email)
		if cfg.Team != "" {
			fmt.Printf("Team: %s\n", cfg.Team)
		}
		fmt.Printf("Config: %s\n", configPath())
		return nil
	}

	if email == "" {
		return fmt.Errorf("pass --email or --token (see baks login --help)")
	}
	payload := map[string]string{"email": email}
	if name != "" {
		payload["name"] = name
	}
	raw, _ := json.Marshal(payload)
	resp, err := http.Post(apiBase()+"/v1/auth/dev-login", "application/json", strings.NewReader(string(raw)))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var out struct {
		User  struct{ Email, Name, ID string } `json:"user"`
		Team  struct{ Slug, Name, ID string }  `json:"team"`
		Token string                          `json:"token"`
		Error string                          `json:"error"`
		Note  string                          `json:"note"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("%s", firstNonEmpty(out.Error, resp.Status))
	}
	cfg.Token = out.Token
	cfg.Email = out.User.Email
	cfg.Team = out.Team.Slug
	cfg.APIURL = apiBase()
	if err := saveConfig(cfg); err != nil {
		return err
	}
	fmt.Printf("Logged in as %s (%s)\n", out.User.Email, out.User.Name)
	fmt.Printf("Team: %s\n", out.Team.Slug)
	fmt.Printf("Token stored in %s\n", configPath())
	if out.Note != "" {
		fmt.Println(out.Note)
	}
	return nil
}

func runLogout(_ []string) error {
	cfg := loadConfig()
	cfg.Token = ""
	cfg.Email = ""
	// keep team preference
	if err := saveConfig(cfg); err != nil {
		return err
	}
	fmt.Println("Logged out (token cleared)")
	return nil
}

func runWhoami(_ []string) error {
	req, err := http.NewRequest(http.MethodGet, apiBase()+"/v1/auth/me", nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("%v", out["error"])
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func runTeam(args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	switch args[0] {
	case "list", "ls":
		req, _ := http.NewRequest(http.MethodGet, apiBase()+"/v1/teams", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		var out struct {
			Teams   []struct{ ID, Name, Slug, Role string } `json:"teams"`
			Current struct{ Slug, Name string }             `json:"current"`
			Error   string                                 `json:"error"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			return err
		}
		if resp.StatusCode >= 300 {
			return fmt.Errorf("%s", out.Error)
		}
		fmt.Printf("Current team: %s\n", firstNonEmpty(currentTeam(), out.Current.Slug))
		for _, t := range out.Teams {
			mark := " "
			if t.Slug == currentTeam() || (currentTeam() == "" && t.Slug == out.Current.Slug) {
				mark = "*"
			}
			fmt.Printf("%s %-20s %-12s %s\n", mark, t.Slug, t.Role, t.Name)
		}
		return nil
	case "use", "switch":
		if len(args) < 2 {
			return fmt.Errorf("usage: baks team use <slug>")
		}
		slug := args[1]
		req, _ := http.NewRequest(http.MethodGet, apiBase()+"/v1/teams/"+slug, nil)
		req.Header.Set("X-Baks-Team", slug)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 300 {
			var out struct{ Error string `json:"error"` }
			_ = json.NewDecoder(resp.Body).Decode(&out)
			return fmt.Errorf("%s", firstNonEmpty(out.Error, resp.Status))
		}
		cfg := loadConfig()
		cfg.Team = slug
		if err := saveConfig(cfg); err != nil {
			return err
		}
		fmt.Printf("Using team %s\n", slug)
		return nil
	case "create":
		if len(args) < 2 {
			return fmt.Errorf("usage: baks team create <name>")
		}
		name := strings.Join(args[1:], " ")
		raw, _ := json.Marshal(map[string]string{"name": name})
		resp, err := http.Post(apiBase()+"/v1/teams", "application/json", strings.NewReader(string(raw)))
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		var out struct {
			Team  struct{ Slug, Name, ID string } `json:"team"`
			Error string                         `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		if resp.StatusCode >= 300 {
			return fmt.Errorf("%s", out.Error)
		}
		cfg := loadConfig()
		cfg.Team = out.Team.Slug
		_ = saveConfig(cfg)
		fmt.Printf("Created team %s (%s) and switched to it\n", out.Team.Slug, out.Team.Name)
		return nil
	case "invite", "add":
		if len(args) < 2 {
			return fmt.Errorf("usage: baks team invite <email> [--role member|owner] [--team slug]")
		}
		email := args[1]
		role := "member"
		team := currentTeam()
		for i := 2; i < len(args); i++ {
			switch args[i] {
			case "--role":
				i++
				if i < len(args) {
					role = args[i]
				}
			case "--team":
				i++
				if i < len(args) {
					team = args[i]
				}
			}
		}
		if team == "" {
			return fmt.Errorf("no team selected — baks team use <slug>")
		}
		raw, _ := json.Marshal(map[string]string{"email": email, "role": role})
		req, _ := http.NewRequest(http.MethodPost, apiBase()+"/v1/teams/"+team+"/members", strings.NewReader(string(raw)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Baks-Team", team)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		if resp.StatusCode >= 300 {
			return fmt.Errorf("%v", out["error"])
		}
		fmt.Printf("Invited %s to %s as %s\n", email, team, role)
		if note, ok := out["note"].(string); ok && note != "" {
			fmt.Println(note)
		}
		return nil
	case "members":
		team := currentTeam()
		if len(args) > 1 {
			team = args[1]
		}
		if team == "" {
			return fmt.Errorf("no team selected")
		}
		req, _ := http.NewRequest(http.MethodGet, apiBase()+"/v1/teams/"+team+"/members", nil)
		req.Header.Set("X-Baks-Team", team)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		var out struct {
			Members []struct {
				Email string `json:"email"`
				Name  string `json:"name"`
				Role  string `json:"role"`
			} `json:"members"`
			Error string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		if resp.StatusCode >= 300 {
			return fmt.Errorf("%s", out.Error)
		}
		fmt.Printf("Members of %s:\n", team)
		for _, m := range out.Members {
			fmt.Printf("  %-28s %-8s %s\n", m.Email, m.Role, m.Name)
		}
		return nil
	case "help", "--help", "-h":
		fmt.Print(`Usage:
  baks team list
  baks team use <slug>
  baks team create <name>
  baks team invite <email> [--role member|owner]
  baks team members [slug]
`)
		return nil
	default:
		return fmt.Errorf("unknown team subcommand %q", args[0])
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
