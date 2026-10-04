package github

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const apiBase = "https://api.github.com"

type User struct {
	Login     string `json:"login"`
	AvatarURL string `json:"avatar_url"`
	Name      string `json:"name"`
}

type Repo struct {
	ID            int64  `json:"id"`
	FullName      string `json:"full_name"`
	Name          string `json:"name"`
	Private       bool   `json:"private"`
	DefaultBranch string `json:"default_branch"`
	HTMLURL       string `json:"html_url"`
	CloneURL      string `json:"clone_url"`
	Description   string `json:"description"`
	Fixture       bool   `json:"fixture,omitempty"`
}

type Client struct {
	Token  string
	HTTP   *http.Client
	APIURL string
}

func NewClient(token string) *Client {
	return &Client{
		Token:  token,
		HTTP:   &http.Client{Timeout: 30 * time.Second},
		APIURL: apiBase,
	}
}

func (c *Client) GetUser() (*User, error) {
	var u User
	if err := c.get("/user", &u); err != nil {
		return nil, err
	}
	if u.Login == "" {
		return nil, fmt.Errorf("github user response missing login")
	}
	return &u, nil
}

func (c *Client) ListRepos() ([]Repo, error) {
	var repos []Repo
	// Affinity: recently pushed first; cap for MVP UI.
	if err := c.get("/user/repos?per_page=50&sort=pushed&affiliation=owner,collaborator,organization_member", &repos); err != nil {
		return nil, err
	}
	return repos, nil
}

func (c *Client) get(path string, dest any) error {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(c.APIURL, "/")+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("github API %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	if dest == nil {
		return nil
	}
	return json.Unmarshal(body, dest)
}

type TokenExchange struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
	ErrorDesc   string `json:"error_description"`
}

func ExchangeCode(clientID, clientSecret, code, redirectURI string) (string, error) {
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("code", code)
	if redirectURI != "" {
		form.Set("redirect_uri", redirectURI)
	}
	req, err := http.NewRequest(http.MethodPost, "https://github.com/login/oauth/access_token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out TokenExchange
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", err
	}
	if out.Error != "" {
		return "", fmt.Errorf("%s: %s", out.Error, out.ErrorDesc)
	}
	if out.AccessToken == "" {
		return "", fmt.Errorf("empty access_token from GitHub")
	}
	return out.AccessToken, nil
}

func AuthenticatedCloneURL(cloneURL, token string) string {
	if token == "" || cloneURL == "" {
		return cloneURL
	}
	u, err := url.Parse(cloneURL)
	if err != nil {
		return cloneURL
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return cloneURL
	}
	u.User = url.UserPassword("x-access-token", token)
	return u.String()
}

func ParseRepoFullName(full string) (owner, repo string, err error) {
	full = strings.TrimSpace(strings.TrimPrefix(full, "https://github.com/"))
	full = strings.TrimSuffix(full, ".git")
	parts := strings.Split(full, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("repo must look like owner/name")
	}
	return parts[0], parts[1], nil
}
