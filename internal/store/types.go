package store

import "time"

type App struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Slug          string            `json:"slug"`
	Status        string            `json:"status"`
	URL           string            `json:"url,omitempty"`
	Port          int               `json:"port"`
	HostPort      int               `json:"hostPort,omitempty"`
	HealthPath    string            `json:"healthPath"`
	Env           map[string]string `json:"env,omitempty"`
	PreviousEnv   map[string]string `json:"previousEnv,omitempty"`
	Image         string            `json:"image,omitempty"`
	PreviousImage string            `json:"previousImage,omitempty"`
	Container     string            `json:"container,omitempty"`
	CustomDomains []string          `json:"customDomains,omitempty"`
	CreatedAt     time.Time         `json:"createdAt"`
	UpdatedAt     time.Time         `json:"updatedAt"`
}

type Deploy struct {
	ID         string            `json:"id"`
	AppID      string            `json:"appId"`
	AppName    string            `json:"appName"`
	Status     string            `json:"status"`
	Kind       string            `json:"kind"` // deploy | rollback
	Commit     string            `json:"commit,omitempty"`
	CreatedAt  time.Time         `json:"createdAt"`
	UpdatedAt  time.Time         `json:"updatedAt"`
	Message    string            `json:"message"`
	URL        string            `json:"url,omitempty"`
	Image      string            `json:"image,omitempty"`
	ArtifactID string            `json:"artifactId,omitempty"`
	Port       int               `json:"port"`
	HealthPath string            `json:"healthPath"`
	Env        map[string]string `json:"env,omitempty"`
}

type Artifact struct {
	ID       string
	Filename string
	Path     string
	Bytes    []byte // populated when reading for download
}

type AgentInfo struct {
	ID        string    `json:"id"`
	Hostname  string    `json:"hostname"`
	Version   string    `json:"version"`
	ListenURL string    `json:"listenUrl,omitempty"`
	LastSeen  time.Time `json:"lastSeen"`
	Connected bool      `json:"connected"`
}

type DeployUpdate struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	URL       string `json:"url"`
	Image     string `json:"image"`
	Container string `json:"container"`
	HostPort  int    `json:"hostPort"`
}
