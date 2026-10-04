const API_BASE =
  typeof window === "undefined"
    ? process.env.BAKS_API_URL?.replace(/\/$/, "") ||
      process.env.NEXT_PUBLIC_BAKS_API_URL?.replace(/\/$/, "") ||
      "http://127.0.0.1:43122"
    : "/api/baks";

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
  customDomains?: string[];
  createdAt?: string;
  updatedAt?: string;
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

export async function fetchAppLogs(appIdOrSlug: string, tail = 120) {
  const res = await fetch(
    `${API_BASE}/v1/apps/${encodeURIComponent(appIdOrSlug)}/logs?tail=${tail}`,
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
