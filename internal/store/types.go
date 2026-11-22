package store

import "time"

// AppService is one process in a multi-service app group.
type AppService struct {
	Name          string `json:"name"`
	Path          string `json:"path,omitempty"`
	Dockerfile    string `json:"dockerfile,omitempty"`
	Port          int    `json:"port"`
	HostPort      int    `json:"hostPort,omitempty"`
	Public        bool   `json:"public"`
	Primary       bool   `json:"primary,omitempty"`
	HealthPath    string `json:"healthPath,omitempty"`
	Status        string `json:"status,omitempty"`
	Image         string `json:"image,omitempty"`
	PreviousImage string `json:"previousImage,omitempty"`
	Container     string `json:"container,omitempty"`
	URL           string `json:"url,omitempty"`
	HTTPURL       string `json:"httpUrl,omitempty"` // plaintext demo URL (Caddy HTTP port); no cert warning
	NetworkAlias  string `json:"networkAlias,omitempty"` // private DNS name on baks-net
	Replicas      int    `json:"replicas,omitempty"`     // desired replicas for this service (default 1)
	ReplicaPorts  []int  `json:"replicaPorts,omitempty"` // host ports for each replica (LB upstreams)
	Containers    []string `json:"containers,omitempty"`  // container names for replicas
}

type App struct {
	ID                  string            `json:"id"`
	Name                string            `json:"name"`
	Slug                string            `json:"slug"`
	Status              string            `json:"status"`
	Kind                string            `json:"kind,omitempty"` // production | preview
	TeamID              string            `json:"teamId,omitempty"`
	URL                 string            `json:"url,omitempty"`
	HTTPURL             string            `json:"httpUrl,omitempty"` // plaintext demo URL when TLS is on
	Port                int               `json:"port"`
	HostPort            int               `json:"hostPort,omitempty"`
	HealthPath          string            `json:"healthPath"`
	Env                 map[string]string `json:"env,omitempty"`
	PreviousEnv         map[string]string `json:"previousEnv,omitempty"`
	Image               string            `json:"image,omitempty"`
	PreviousImage       string            `json:"previousImage,omitempty"`
	Container           string            `json:"container,omitempty"`
	Replicas            int               `json:"replicas"`               // desired container replicas (single-service; default 1)
	ReplicaPorts        []int             `json:"replicaPorts,omitempty"` // host ports for LB upstreams
	Containers          []string          `json:"containers,omitempty"`   // replica container names
	Services            []AppService      `json:"services,omitempty"`
	CustomDomains       []string          `json:"customDomains,omitempty"`
	GitHubRepo          string            `json:"githubRepo,omitempty"`
	GitHubBranch        string            `json:"githubBranch,omitempty"`
	GitHubLinkedBy      string            `json:"githubLinkedBy,omitempty"`
	GitHubWebhookSecret string            `json:"-"` // never expose raw secret in JSON
	HasWebhookSecret    bool              `json:"hasWebhookSecret,omitempty"`
	ParentAppID         string            `json:"parentAppId,omitempty"`
	ParentSlug          string            `json:"parentSlug,omitempty"`
	PreviewKey          string            `json:"previewKey,omitempty"` // e.g. pr-12, branch-feat-x
	PreviewRef          string            `json:"previewRef,omitempty"` // git ref / SHA
	ExpiresAt           *time.Time        `json:"expiresAt,omitempty"`
	CreatedAt           time.Time         `json:"createdAt"`
	UpdatedAt           time.Time         `json:"updatedAt"`
}

// DeployPolicy controls which refs ship to production vs ephemeral previews.
type DeployPolicy struct {
	ProductionBranches       []string `json:"productionBranches"`
	PreviewPullRequests      bool     `json:"previewPullRequests"`
	PreviewNonProdBranches   bool     `json:"previewNonProductionBranches"`
	PreviewTTLHours          int      `json:"previewTTLHours"`
}

// GitHubConnection is a per-user GitHub link (OAuth, PAT, or fixture/dev).
type GitHubConnection struct {
	UserID      string    `json:"userId,omitempty"`
	Mode        string    `json:"mode"` // oauth | pat | dev
	Login       string    `json:"login"`
	AvatarURL   string    `json:"avatarUrl,omitempty"`
	Connected   bool      `json:"connected"`
	ConnectedAt time.Time `json:"connectedAt,omitempty"`
	TokenSet    bool      `json:"tokenSet"`
	Token       string    `json:"-"` // internal only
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
	HTTPURL    string            `json:"httpUrl,omitempty"` // plaintext demo URL when TLS is on
	Image      string            `json:"image,omitempty"`
	ArtifactID string            `json:"artifactId,omitempty"`
	Port       int               `json:"port"`
	HealthPath string            `json:"healthPath"`
	Env        map[string]string `json:"env,omitempty"`
	Services   []AppService      `json:"services,omitempty"`
	Replicas   int               `json:"replicas,omitempty"`
	ScaleService string          `json:"scaleService,omitempty"` // optional named service for multi-service scale
	Strategy         string `json:"strategy,omitempty"`         // rolling | recreate
	ReplicasUpdated  int    `json:"replicasUpdated,omitempty"`  // rollout progress
	ReplicasTotal    int    `json:"replicasTotal,omitempty"`
	Step             string `json:"step,omitempty"` // human-readable current step
	PreviousImage    string `json:"previousImage,omitempty"` // agent payload only (not persisted)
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
	Status       string       `json:"status"`
	Message      string       `json:"message"`
	URL          string       `json:"url"`
	Image        string       `json:"image"`
	Container    string       `json:"container"`
	HostPort     int          `json:"hostPort"`
	Replicas     int          `json:"replicas,omitempty"`
	ReplicaPorts []int        `json:"replicaPorts,omitempty"`
	Containers   []string     `json:"containers,omitempty"`
	Services     []AppService `json:"services,omitempty"`
	Strategy         string `json:"strategy,omitempty"`
	ReplicasUpdated  int    `json:"replicasUpdated,omitempty"`
	ReplicasTotal    int    `json:"replicasTotal,omitempty"`
	Step             string `json:"step,omitempty"`
}

// Addon is a managed Postgres, Redis, or model sidecar on the VPS.
type Addon struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	Type         string    `json:"type"` // postgres | redis | model
	Status       string    `json:"status"`
	TeamID       string    `json:"teamId,omitempty"`
	Container    string    `json:"container,omitempty"`
	HostPort     int       `json:"hostPort,omitempty"`
	Username     string    `json:"username,omitempty"`
	Password     string    `json:"-"` // never serialize raw
	PasswordSet  bool      `json:"passwordSet"`
	PasswordMask string    `json:"passwordMask,omitempty"`
	Database     string    `json:"database,omitempty"`
	Image        string    `json:"image,omitempty"`
	Message      string    `json:"message,omitempty"`
	EnvKey       string    `json:"envKey,omitempty"` // DATABASE_URL | REDIS_URL | MODEL_URL
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// AddonAttachment links an addon to an app (injects env on deploy/restart).
type AddonAttachment struct {
	AppID     string    `json:"appId"`
	AddonID   string    `json:"addonId"`
	EnvKey    string    `json:"envKey"`
	CreatedAt time.Time `json:"createdAt"`
	Addon     *Addon    `json:"addon,omitempty"`
}

type AddonUpdate struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	Container string `json:"container"`
	HostPort  int    `json:"hostPort"`
	Image     string `json:"image"`
}
