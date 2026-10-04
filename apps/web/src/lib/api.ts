const API_BASE =
  typeof window === "undefined"
    ? process.env.BAKS_API_URL?.replace(/\/$/, "") ||
      process.env.NEXT_PUBLIC_BAKS_API_URL?.replace(/\/$/, "") ||
      "http://127.0.0.1:43122"
    : "/api/baks";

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
  url?: string;
  networkAlias?: string;
};

export type AppRecord = {
  id: string;
  name: string;
  slug: string;
  status: string;
  url?: string;
  port?: number;
  hostPort?: number;
  healthPath?: string;
  image?: string;
  previousImage?: string;
  container?: string;
  services?: AppService[];
  customDomains?: string[];
  githubRepo?: string;
  githubBranch?: string;
  hasWebhookSecret?: boolean;
  createdAt?: string;
  updatedAt?: string;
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
  image?: string;
};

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
  createdAt?: string;
  updatedAt?: string;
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

export type PlatformStatus = {
  product: string;
  cli: string;
  phase: string;
  controlPlane: string;
  store?: string;
  agent: string;
  message: string;
  proxyPort?: number;
  baseDomain?: string;
  tlsMode?: string;
  tlsNote?: string;
  exampleAppURL?: string;
  github?: GitHubStatus;
  addons?: { count?: number; running?: number; byType?: Record<string, number>; note?: string };
};

async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    cache: "no-store",
    headers: { Accept: "application/json" },
  });
  if (!res.ok) {
    throw new Error(`API ${path} failed: ${res.status} ${res.statusText}`);
  }
  return res.json() as Promise<T>;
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
    { cache: "no-store" },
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
    { method: "POST", cache: "no-store" },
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

export async function attachDomain(appIdOrSlug: string, hostname: string) {
  const res = await fetch(
    `${API_BASE}/v1/apps/${encodeURIComponent(appIdOrSlug)}/domains`,
    {
      method: "POST",
      cache: "no-store",
      headers: { "Content-Type": "application/json" },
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
    headers: { "Content-Type": "application/json", Accept: "application/json" },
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

export function githubOAuthStartURL() {
  return `${getApiBase()}/v1/github/oauth/start`;
}

export async function fetchAddons() {
  return getJSON<{ addons: AddonRecord[] }>("/v1/addons");
}

export async function createAddon(type: "postgres" | "redis", name?: string) {
  return postJSON<{ addon: AddonRecord; note?: string }>("/v1/addons", {
    type,
    name: name || type,
  });
}

export async function destroyAddon(idOrSlug: string) {
  const res = await fetch(
    `${API_BASE}/v1/addons/${encodeURIComponent(idOrSlug)}`,
    { method: "DELETE", cache: "no-store" },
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
    { method: "DELETE", cache: "no-store" },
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
