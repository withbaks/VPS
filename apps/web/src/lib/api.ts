const API_BASE =
  typeof window === "undefined"
    ? process.env.BAKS_API_URL?.replace(/\/$/, "") ||
      process.env.NEXT_PUBLIC_BAKS_API_URL?.replace(/\/$/, "") ||
      "http://127.0.0.1:43122"
    : "/api/baks";

const AUTH_TOKEN_KEY = "baks_api_token";
const AUTH_TEAM_KEY = "baks_team";
const AUTH_EMAIL_KEY = "baks_email";

export type AuthUser = {
  id: string;
  email: string;
  name: string;
  githubLogin?: string;
};

export type TeamRecord = {
  id: string;
  name: string;
  slug: string;
  role?: string;
  createdAt?: string;
};

export type TeamMember = {
  teamId: string;
  userId: string;
  role: string;
  email?: string;
  name?: string;
  createdAt?: string;
};

export function getStoredToken(): string {
  if (typeof window === "undefined") return "";
  return localStorage.getItem(AUTH_TOKEN_KEY) || "";
}

export function getStoredTeam(): string {
  if (typeof window === "undefined") return "";
  return localStorage.getItem(AUTH_TEAM_KEY) || "";
}

export function getStoredEmail(): string {
  if (typeof window === "undefined") return "";
  return localStorage.getItem(AUTH_EMAIL_KEY) || "";
}

export function setAuthSession(token: string, email: string, team?: string) {
  if (typeof window === "undefined") return;
  localStorage.setItem(AUTH_TOKEN_KEY, token);
  localStorage.setItem(AUTH_EMAIL_KEY, email);
  if (team) localStorage.setItem(AUTH_TEAM_KEY, team);
}

export function setStoredTeam(team: string) {
  if (typeof window === "undefined") return;
  localStorage.setItem(AUTH_TEAM_KEY, team);
}

export function clearAuthSession(opts?: { keepEmail?: boolean }) {
  if (typeof window === "undefined") return;
  localStorage.removeItem(AUTH_TOKEN_KEY);
  localStorage.removeItem(AUTH_TEAM_KEY);
  if (!opts?.keepEmail) {
    localStorage.removeItem(AUTH_EMAIL_KEY);
  }
}

function authHeaders(extra?: HeadersInit): HeadersInit {
  const headers: Record<string, string> = {
    Accept: "application/json",
  };
  if (extra) {
    const e = new Headers(extra);
    e.forEach((v, k) => {
      headers[k] = v;
    });
  }
  const token = getStoredToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  const team = getStoredTeam();
  if (team) headers["X-Baks-Team"] = team;
  return headers;
}

export type AppService = {
  name: string;
  path?: string;
  dockerfile?: string;
  port: number;
  hostPort?: number;
  public: boolean;
  primary?: boolean;
  healthPath?: string;
  status?: string;
  image?: string;
  previousImage?: string;
  container?: string;
  containers?: string[];
  url?: string;
  httpUrl?: string;
  networkAlias?: string;
  replicas?: number;
  replicaPorts?: number[];
};

export type AppRecord = {
  id: string;
  name: string;
  slug: string;
  status: string;
  kind?: string;
  url?: string;
  httpUrl?: string;
  port?: number;
  hostPort?: number;
  healthPath?: string;
  image?: string;
  previousImage?: string;
  container?: string;
  containers?: string[];
  replicas?: number;
  replicaPorts?: number[];
  services?: AppService[];
  customDomains?: string[];
  githubRepo?: string;
  githubBranch?: string;
  hasWebhookSecret?: boolean;
  parentAppId?: string;
  parentSlug?: string;
  previewKey?: string;
  previewRef?: string;
  expiresAt?: string;
  createdAt?: string;
  updatedAt?: string;
};

export type DeployPolicy = {
  productionBranches: string[];
  previewPullRequests: boolean;
  previewNonProductionBranches: boolean;
  previewTTLHours: number;
};

export type GitHubStatus = {
  connected: boolean;
  mode: string;
  login?: string;
  avatarUrl?: string;
  tokenSet?: boolean;
  oauthConfigured?: boolean;
  webhookURL?: string;
  fixtureRepo?: string;
  note?: string;
};

export type GitHubRepo = {
  id: number;
  full_name: string;
  name: string;
  private: boolean;
  default_branch: string;
  html_url?: string;
  description?: string;
  fixture?: boolean;
};

export type DeployRecord = {
  id: string;
  appId: string;
  appName?: string;
  status: string;
  kind?: string;
  commit?: string;
  createdAt: string;
  updatedAt?: string;
  message: string;
  url?: string;
  httpUrl?: string;
  image?: string;
  strategy?: string;
  replicasUpdated?: number;
  replicasTotal?: number;
  step?: string;
};

/** Prefer plaintext HTTP demo URL so browsers do not warn on the local CA. */
export function preferredOpenURL(target?: {
  httpUrl?: string;
  url?: string;
} | null): string {
  if (!target) return "";
  return target.httpUrl || target.url || "";
}

export type AddonRecord = {
  id: string;
  name: string;
  slug: string;
  type: string;
  status: string;
  container?: string;
  hostPort?: number;
  username?: string;
  passwordSet?: boolean;
  passwordMask?: string;
  database?: string;
  image?: string;
  message?: string;
  envKey?: string;
  urlMasked?: string;
  endpointInternal?: string;
  endpointHost?: string;
  endpointPublic?: string;
  routeSlug?: string;
  createdAt?: string;
  updatedAt?: string;
};

export type ModelRecord = AddonRecord & {
  endpointInternal?: string;
  endpointHost?: string;
  endpointPublic?: string;
  demo?: boolean;
  note?: string;
};

export type AddonCredentials = {
  id: string;
  type: string;
  username?: string;
  password?: string;
  database?: string;
  envKey?: string;
  url?: string;
  hostPort?: number;
  note?: string;
};

export type SecretRecord = {
  appId: string;
  key: string;
  valueMask: string;
  createdAt?: string;
  updatedAt?: string;
};

export type SecretReveal = {
  appId: string;
  key: string;
  value: string;
  valueMask?: string;
  note?: string;
};

export type MetricSample = {
  appId?: string;
  appSlug?: string;
  service?: string;
  container: string;
  cpuPercent: number;
  memUsageBytes: number;
  memLimitBytes: number;
  memPercent: number;
  restartCount: number;
  collectedAt: string;
};

export type MetricSeries = {
  appId: string;
  appSlug: string;
  service?: string;
  container: string;
  current?: MetricSample;
  history: MetricSample[];
  sampleCount: number;
  oldestAt?: string;
  newestAt?: string;
};

export type MetricsStatus = {
  collecting?: boolean;
  recentSamples?: number;
  intervalHint?: string;
  retention?: string;
  newestAt?: string;
  note?: string;
};

export type PlatformStatus = {
  product: string;
  cli: string;
  phase: string;
  controlPlane: string;
  store?: string;
  agent: string;
  message: string;
  proxyPort?: number;
  httpPort?: number;
  baseDomain?: string;
  tlsMode?: string;
  tlsNote?: string;
  exampleAppURL?: string;
  exampleAppHTTPURL?: string;
  github?: GitHubStatus;
  addons?: { count?: number; running?: number; byType?: Record<string, number>; note?: string };
  models?: {
    count?: number;
    running?: number;
    envKey?: string;
    demo?: boolean;
    note?: string;
  };
  secrets?: { configured?: boolean; cipher?: string; keySource?: string; note?: string };
  metrics?: MetricsStatus;
  previews?: {
    productionBranches?: string[];
    previewPullRequests?: boolean;
    previewNonProdBranches?: boolean;
    previewTTLHours?: number;
    activePreviews?: number;
    note?: string;
  };
  scaling?: {
    singleHost?: boolean;
    maxReplicas?: number;
    totalReplicas?: number;
    scaledApps?: number;
    multiNode?: boolean;
    multiNodeNote?: string;
    note?: string;
  };
  rollouts?: {
    strategies?: string[];
    defaultWhenN?: string;
    defaultWhenOne?: string;
    batchDefault?: number;
    activeDeploys?: number;
    activeRolling?: number;
    note?: string;
  };
  teams?: {
    users?: number;
    teams?: number;
    memberships?: number;
    defaultTeam?: string;
    defaultEmail?: string;
    note?: string;
  };
  auth?: {
    required?: boolean;
    defaultToken?: string;
    note?: string;
  };
  currentUser?: AuthUser;
  currentTeam?: TeamRecord;
  currentRole?: string;
};

async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    cache: "no-store",
    headers: authHeaders(),
  });
  if (!res.ok) {
    throw new Error(`API ${path} failed: ${res.status} ${res.statusText}`);
  }
  return res.json() as Promise<T>;
}

export async function devLogin(email: string, name?: string) {
  const res = await fetch(`${API_BASE}/v1/auth/dev-login`, {
    method: "POST",
    cache: "no-store",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify({ email, name }),
  });
  const body = await res.text();
  if (!res.ok) {
    let message = body || `login failed: ${res.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain */
    }
    throw new Error(message);
  }
  const data = JSON.parse(body) as {
    user: AuthUser;
    token: string;
    team: TeamRecord;
    teams: TeamRecord[];
    note?: string;
  };
  setAuthSession(data.token, data.user.email, data.team?.slug);
  return data;
}

export async function fetchMe() {
  return getJSON<{
    user: AuthUser;
    team?: TeamRecord;
    role?: string;
    teams: TeamRecord[];
    explicit?: boolean;
  }>("/v1/auth/me");
}

export async function fetchTeams() {
  return getJSON<{ teams: TeamRecord[]; current?: TeamRecord; role?: string }>(
    "/v1/teams",
  );
}

export async function createTeam(name: string) {
  return postJSON<{ team: TeamRecord }>("/v1/teams", { name });
}

export async function fetchTeamMembers(teamIdOrSlug: string) {
  return getJSON<{ members: TeamMember[] }>(
    `/v1/teams/${encodeURIComponent(teamIdOrSlug)}/members`,
  );
}

export async function inviteTeamMember(
  teamIdOrSlug: string,
  email: string,
  role = "member",
) {
  return postJSON<{ member: TeamMember; note?: string }>(
    `/v1/teams/${encodeURIComponent(teamIdOrSlug)}/members`,
    { email, role },
  );
}

export function getApiBase() {
  return (
    process.env.NEXT_PUBLIC_BAKS_API_URL?.replace(/\/$/, "") ||
    "http://127.0.0.1:43122"
  );
}

export async function fetchApps() {
  return getJSON<{ apps: AppRecord[] }>("/v1/apps");
}

export async function fetchDeploys() {
  return getJSON<{ deploys: DeployRecord[]; hint?: string }>("/v1/deploys");
}

export async function fetchStatus() {
  return getJSON<PlatformStatus>("/v1/status");
}

export async function fetchAppLogs(
  appIdOrSlug: string,
  tail = 120,
  service?: string,
) {
  const q = new URLSearchParams({ tail: String(tail) });
  if (service) q.set("service", service);
  const res = await fetch(
    `${API_BASE}/v1/apps/${encodeURIComponent(appIdOrSlug)}/logs?${q}`,
    { cache: "no-store", headers: authHeaders() },
  );
  const text = await res.text();
  if (!res.ok) {
    let message = text || `logs failed: ${res.status}`;
    try {
      const parsed = JSON.parse(text) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain text error */
    }
    throw new Error(message);
  }
  const ct = res.headers.get("Content-Type") || "";
  if (ct.includes("application/json")) {
    const data = JSON.parse(text) as {
      lines?: string[];
      hint?: string;
      error?: string;
    };
    if (data.error) throw new Error(data.error);
    return {
      text: (data.lines ?? []).join("\n"),
      hint: data.hint ?? "",
    };
  }
  return { text, hint: "" };
}

export async function rollbackApp(appIdOrSlug: string) {
  const res = await fetch(
    `${API_BASE}/v1/apps/${encodeURIComponent(appIdOrSlug)}/rollback`,
    { method: "POST", cache: "no-store", headers: authHeaders() },
  );
  const body = await res.text();
  if (!res.ok) {
    let message = body || `rollback failed: ${res.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain text */
    }
    throw new Error(message);
  }
  return JSON.parse(body) as { deploy: DeployRecord; app: AppRecord };
}

export async function scaleApp(
  appIdOrSlug: string,
  replicas: number,
  service?: string,
) {
  const res = await fetch(
    `${API_BASE}/v1/apps/${encodeURIComponent(appIdOrSlug)}/scale`,
    {
      method: "POST",
      cache: "no-store",
      headers: authHeaders({ "Content-Type": "application/json" }),
      body: JSON.stringify({
        replicas,
        ...(service ? { service } : {}),
      }),
    },
  );
  const body = await res.text();
  if (!res.ok) {
    let message = body || `scale failed: ${res.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain text */
    }
    throw new Error(message);
  }
  return JSON.parse(body) as {
    deploy: DeployRecord;
    app: AppRecord;
    note?: string;
  };
}

export async function attachDomain(appIdOrSlug: string, hostname: string) {
  const res = await fetch(
    `${API_BASE}/v1/apps/${encodeURIComponent(appIdOrSlug)}/domains`,
    {
      method: "POST",
      cache: "no-store",
      headers: authHeaders({ "Content-Type": "application/json" }),
      body: JSON.stringify({ hostname }),
    },
  );
  const body = await res.text();
  if (!res.ok) {
    let message = body || `attach domain failed: ${res.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain text */
    }
    throw new Error(message);
  }
  return JSON.parse(body) as {
    app: AppRecord;
    hostname: string;
    url: string;
    note?: string;
  };
}

async function postJSON<T>(path: string, payload: unknown): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    method: "POST",
    cache: "no-store",
    headers: authHeaders({ "Content-Type": "application/json" }),
    body: JSON.stringify(payload),
  });
  const body = await res.text();
  if (!res.ok) {
    let message = body || `request failed: ${res.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain */
    }
    throw new Error(message);
  }
  return JSON.parse(body) as T;
}

export async function fetchGitHubStatus() {
  return getJSON<GitHubStatus>("/v1/github/status");
}

export async function connectGitHubDev() {
  return postJSON<{ connection: GitHubStatus; note?: string }>(
    "/v1/github/connect",
    { mode: "dev" },
  );
}

export async function connectGitHubPAT(token: string) {
  return postJSON<{ connection: GitHubStatus; note?: string }>(
    "/v1/github/connect",
    { mode: "pat", token },
  );
}

export async function disconnectGitHub() {
  const res = await fetch(`${API_BASE}/v1/github/connect`, {
    method: "DELETE",
    cache: "no-store",
    headers: authHeaders(),
  });
  if (!res.ok) {
    const body = await res.text();
    throw new Error(body || `disconnect failed: ${res.status}`);
  }
  return res.json() as Promise<{ disconnected: boolean }>;
}

export async function fetchGitHubRepos() {
  return getJSON<{ repos: GitHubRepo[]; mode?: string }>("/v1/github/repos");
}

export async function linkAppRepo(
  appIdOrSlug: string,
  repo: string,
  branch: string,
) {
  return postJSON<{ app: AppRecord; webhookURL?: string; note?: string }>(
    `/v1/apps/${encodeURIComponent(appIdOrSlug)}/repo`,
    { repo, branch },
  );
}

export async function deployFromRepo(appIdOrSlug: string) {
  return postJSON<{ deploy: DeployRecord; app: AppRecord }>(
    `/v1/apps/${encodeURIComponent(appIdOrSlug)}/deploy`,
    {},
  );
}

export async function deployExample(opts?: {
  appName?: string;
  env?: Record<string, string>;
  port?: number;
  healthPath?: string;
}) {
  return postJSON<{
    id: string;
    status: string;
    message: string;
    url?: string;
    httpUrl?: string;
    deploy: DeployRecord;
    app: AppRecord;
    trustTip?: string;
    tlsNote?: string;
    note?: string;
    example?: string;
  }>("/v1/deploys/example", {
    appName: opts?.appName || "hello",
    env: opts?.env || {},
    ...(opts?.port ? { port: opts.port } : {}),
    ...(opts?.healthPath ? { healthPath: opts.healthPath } : {}),
  });
}

export async function fetchDeploy(id: string) {
  return getJSON<DeployRecord>(`/v1/deploys/${encodeURIComponent(id)}`);
}

export function githubOAuthStartURL() {
  return `${getApiBase()}/v1/github/oauth/start`;
}

export async function fetchAddons() {
  return getJSON<{ addons: AddonRecord[] }>("/v1/addons");
}

export async function createAddon(
  type: "postgres" | "redis" | "model",
  name?: string,
) {
  return postJSON<{ addon: AddonRecord; note?: string }>("/v1/addons", {
    type,
    name: name || type,
  });
}

export async function fetchModels() {
  return getJSON<{ models: ModelRecord[]; note?: string }>("/v1/models");
}

export async function createModel(name?: string) {
  return postJSON<{ model: ModelRecord; note?: string }>("/v1/models", {
    name: name || "model",
  });
}

export async function stopModel(idOrSlug: string) {
  const res = await fetch(
    `${API_BASE}/v1/models/${encodeURIComponent(idOrSlug)}`,
    { method: "DELETE", cache: "no-store", headers: authHeaders() },
  );
  const body = await res.text();
  if (!res.ok) {
    let message = body || `stop failed: ${res.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain */
    }
    throw new Error(message);
  }
  return JSON.parse(body) as { model: ModelRecord; note?: string };
}

export async function fetchAppModels(appIdOrSlug: string) {
  return getJSON<{
    models: Array<{
      appId: string;
      modelId: string;
      envKey: string;
      model?: ModelRecord;
    }>;
  }>(`/v1/apps/${encodeURIComponent(appIdOrSlug)}/models`);
}

export async function attachModel(appIdOrSlug: string, modelId: string) {
  return postJSON<{
    attachment: unknown;
    envKey?: string;
    note?: string;
    restart?: DeployRecord;
    model?: ModelRecord;
  }>(`/v1/apps/${encodeURIComponent(appIdOrSlug)}/models`, { modelId });
}

export async function detachModel(appIdOrSlug: string, modelId: string) {
  const res = await fetch(
    `${API_BASE}/v1/apps/${encodeURIComponent(appIdOrSlug)}/models/${encodeURIComponent(modelId)}`,
    { method: "DELETE", cache: "no-store", headers: authHeaders() },
  );
  const body = await res.text();
  if (!res.ok) {
    let message = body || `detach failed: ${res.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain */
    }
    throw new Error(message);
  }
  return JSON.parse(body) as { detached: boolean; restart?: DeployRecord };
}

export async function destroyAddon(idOrSlug: string) {
  const res = await fetch(
    `${API_BASE}/v1/addons/${encodeURIComponent(idOrSlug)}`,
    { method: "DELETE", cache: "no-store", headers: authHeaders() },
  );
  const body = await res.text();
  if (!res.ok) {
    let message = body || `destroy failed: ${res.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain */
    }
    throw new Error(message);
  }
  return JSON.parse(body) as { addon: AddonRecord; note?: string };
}

export async function fetchAppAddons(appIdOrSlug: string) {
  return getJSON<{
    addons: Array<{
      appId: string;
      addonId: string;
      envKey: string;
      addon?: AddonRecord;
    }>;
  }>(`/v1/apps/${encodeURIComponent(appIdOrSlug)}/addons`);
}

export async function attachAddon(appIdOrSlug: string, addonId: string) {
  return postJSON<{
    attachment: unknown;
    envKey?: string;
    note?: string;
    restart?: DeployRecord;
  }>(`/v1/apps/${encodeURIComponent(appIdOrSlug)}/addons`, { addonId });
}

export async function detachAddon(appIdOrSlug: string, addonId: string) {
  const res = await fetch(
    `${API_BASE}/v1/apps/${encodeURIComponent(appIdOrSlug)}/addons/${encodeURIComponent(addonId)}`,
    { method: "DELETE", cache: "no-store", headers: authHeaders() },
  );
  const body = await res.text();
  if (!res.ok) {
    let message = body || `detach failed: ${res.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain */
    }
    throw new Error(message);
  }
  return JSON.parse(body) as { detached: boolean; restart?: DeployRecord };
}

export async function revealAddonCredentials(idOrSlug: string) {
  return getJSON<AddonCredentials>(
    `/v1/addons/${encodeURIComponent(idOrSlug)}/credentials`,
  );
}

export async function fetchAppSecrets(appIdOrSlug: string) {
  return getJSON<{ secrets: SecretRecord[]; note?: string }>(
    `/v1/apps/${encodeURIComponent(appIdOrSlug)}/secrets`,
  );
}

export async function setAppSecret(
  appIdOrSlug: string,
  key: string,
  value: string,
  restart = true,
) {
  return postJSON<{ secret: SecretRecord; note?: string; restart?: DeployRecord }>(
    `/v1/apps/${encodeURIComponent(appIdOrSlug)}/secrets`,
    { key, value, restart },
  );
}

export async function unsetAppSecret(appIdOrSlug: string, key: string) {
  const res = await fetch(
    `${API_BASE}/v1/apps/${encodeURIComponent(appIdOrSlug)}/secrets/${encodeURIComponent(key)}`,
    { method: "DELETE", cache: "no-store", headers: authHeaders() },
  );
  const body = await res.text();
  if (!res.ok) {
    let message = body || `unset failed: ${res.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain */
    }
    throw new Error(message);
  }
  return JSON.parse(body) as { unset: boolean; key: string; restart?: DeployRecord };
}

export async function revealAppSecret(appIdOrSlug: string, key: string) {
  return getJSON<SecretReveal>(
    `/v1/apps/${encodeURIComponent(appIdOrSlug)}/secrets/${encodeURIComponent(key)}`,
  );
}

export async function fetchAppMetrics(appIdOrSlug: string, limit = 60) {
  return getJSON<{
    app: string;
    series: MetricSeries[];
    metrics?: MetricsStatus;
    note?: string;
  }>(`/v1/apps/${encodeURIComponent(appIdOrSlug)}/metrics?limit=${limit}`);
}

export async function fetchPreviews() {
  return getJSON<{
    previews: AppRecord[];
    policy?: DeployPolicy;
    hint?: string;
  }>("/v1/previews");
}

export async function fetchPolicy() {
  return getJSON<{
    policy: DeployPolicy;
    defaults?: DeployPolicy;
    note?: string;
  }>("/v1/policy");
}

export async function destroyPreview(idOrSlug: string) {
  const res = await fetch(
    `${API_BASE}/v1/previews/${encodeURIComponent(idOrSlug)}`,
    { method: "DELETE", cache: "no-store", headers: authHeaders() },
  );
  const body = await res.text();
  if (!res.ok) {
    let message = body || `destroy failed: ${res.status}`;
    try {
      const parsed = JSON.parse(body) as { error?: string };
      if (parsed.error) message = parsed.error;
    } catch {
      /* plain */
    }
    throw new Error(message);
  }
  return JSON.parse(body) as {
    deploy: DeployRecord;
    preview: AppRecord;
    message?: string;
  };
}

export function formatBytes(n: number | undefined) {
  if (!n || n <= 0) return "0B";
  const units = ["B", "KiB", "MiB", "GiB", "TiB"];
  let v = n;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v.toFixed(i === 0 ? 0 : 1)}${units[i]}`;
}
