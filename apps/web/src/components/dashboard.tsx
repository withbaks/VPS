"use client";

import { useEffect, useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  attachDomain,
  fetchAppLogs,
  fetchApps,
  fetchDeploys,
  fetchStatus,
  getApiBase,
  rollbackApp,
  type AppRecord,
  type DeployRecord,
  type PlatformStatus,
} from "@/lib/api";

type LoadState = "loading" | "ready" | "error";

export function Dashboard() {
  const [apps, setApps] = useState<AppRecord[]>([]);
  const [deploys, setDeploys] = useState<DeployRecord[]>([]);
  const [hint, setHint] = useState<string>("");
  const [status, setStatus] = useState<PlatformStatus | null>(null);
  const [state, setState] = useState<LoadState>("loading");
  const [error, setError] = useState<string>("");
  const [selectedSlug, setSelectedSlug] = useState<string>("");
  const [logs, setLogs] = useState<string>("");
  const [logsHint, setLogsHint] = useState<string>("");
  const [logsError, setLogsError] = useState<string>("");
  const [logsLoading, setLogsLoading] = useState(false);
  const [rollbackBusy, setRollbackBusy] = useState(false);
  const [domainBusy, setDomainBusy] = useState(false);
  const [domainInput, setDomainInput] = useState("");
  const [actionMsg, setActionMsg] = useState<string>("");

  useEffect(() => {
    let cancelled = false;

    async function load(initial: boolean) {
      if (initial) {
        setState("loading");
        setError("");
      }
      try {
        const [appsRes, deploysRes, statusRes] = await Promise.all([
          fetchApps(),
          fetchDeploys(),
          fetchStatus(),
        ]);
        if (cancelled) return;
        setApps(appsRes.apps);
        setDeploys(deploysRes.deploys);
        setHint(deploysRes.hint ?? "");
        setStatus(statusRes);
        setState("ready");
        setSelectedSlug((prev) => prev || appsRes.apps[0]?.slug || "");
      } catch (err) {
        if (cancelled) return;
        setState("error");
        setError(
          err instanceof Error
            ? err.message
            : "Could not reach the Cloud with Baks API.",
        );
      }
    }

    void load(true);
    const id = window.setInterval(() => {
      void load(false);
    }, 3000);
    return () => {
      cancelled = true;
      window.clearInterval(id);
    };
  }, []);

  useEffect(() => {
    if (!selectedSlug) {
      setLogs("");
      setLogsHint("");
      setLogsError("");
      return;
    }
    let cancelled = false;

    async function loadLogs(initial: boolean) {
      if (initial) setLogsLoading(true);
      try {
        const res = await fetchAppLogs(selectedSlug, 120);
        if (cancelled) return;
        setLogs(res.text);
        setLogsHint(res.hint);
        setLogsError("");
      } catch (err) {
        if (cancelled) return;
        setLogsError(err instanceof Error ? err.message : "Could not load logs");
      } finally {
        if (!cancelled) setLogsLoading(false);
      }
    }

    void loadLogs(true);
    const id = window.setInterval(() => {
      void loadLogs(false);
    }, 4000);
    return () => {
      cancelled = true;
      window.clearInterval(id);
    };
  }, [selectedSlug]);

  const agentConnected = status?.agent === "connected";
  const selectedApp = apps.find((a) => a.slug === selectedSlug) ?? null;

  async function onRollback() {
    if (!selectedApp) return;
    setRollbackBusy(true);
    setActionMsg("");
    try {
      const res = await rollbackApp(selectedApp.slug);
      setActionMsg(`Rollback queued: ${res.deploy.id}`);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Rollback failed");
    } finally {
      setRollbackBusy(false);
    }
  }

  async function onAttachDomain() {
    if (!selectedApp || !domainInput.trim()) return;
    setDomainBusy(true);
    setActionMsg("");
    try {
      const res = await attachDomain(selectedApp.slug, domainInput.trim());
      setActionMsg(
        `Domain attached: ${res.url}${res.note ? ` — ${res.note}` : ""}`,
      );
      setDomainInput("");
      const appsRes = await fetchApps();
      setApps(appsRes.apps);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Attach domain failed");
    } finally {
      setDomainBusy(false);
    }
  }

  return (
    <div className="harbor-shell relative min-h-screen overflow-hidden">
      <div className="harbor-grid pointer-events-none absolute inset-0" />
      <div
        aria-hidden
        className="animate-drift pointer-events-none absolute -right-16 top-24 h-64 w-64 rounded-full bg-[radial-gradient(circle_at_center,rgba(196,106,27,0.22),transparent_68%)]"
      />
      <div
        aria-hidden
        className="animate-pulse-soft pointer-events-none absolute -left-10 bottom-10 h-72 w-72 rounded-full bg-[radial-gradient(circle_at_center,rgba(31,77,69,0.18),transparent_70%)]"
      />

      <header className="relative z-10 mx-auto flex w-full max-w-5xl items-center justify-between px-6 py-6">
        <div className="flex items-baseline gap-3">
          <span className="font-display text-2xl tracking-tight text-ink sm:text-3xl">
            Cloud with Baks
          </span>
          <span className="hidden font-mono text-xs tracking-wide text-muted-foreground sm:inline">
            cloudwithbaks
          </span>
        </div>
        <Badge variant="secondary" className="rounded-md font-mono text-[11px]">
          https · postgres · rollback
        </Badge>
      </header>

      <main className="relative z-10 mx-auto flex w-full max-w-5xl flex-1 flex-col gap-10 px-6 pb-16 pt-4">
        <section className="animate-rise max-w-2xl">
          <h1 className="font-display text-4xl leading-[1.05] tracking-tight text-ink sm:text-5xl">
            Your VPS.
            <br />
            Your cloud bill, gone quiet.
          </h1>
          <p className="mt-4 max-w-xl text-base leading-relaxed text-muted-foreground sm:text-lg">
            Deploy side projects with{" "}
            <code className="rounded bg-secondary px-1.5 py-0.5 font-mono text-[0.9em] text-harbor">
              baks deploy
            </code>
            . Get an HTTPS URL on your base domain via Caddy; keep metadata in
            Postgres; roll back and tail logs from here.
          </p>
          <div className="mt-6 flex flex-wrap items-center gap-3">
            <Button
              size="lg"
              className="rounded-md bg-harbor px-4 text-primary-foreground hover:bg-harbor/90"
              onClick={() =>
                navigator.clipboard
                  ?.writeText(
                    "baks deploy --name hello --dir examples/hello --env GREETING='Shipped on my VPS'",
                  )
                  .catch(() => undefined)
              }
            >
              Copy deploy command
            </Button>
            <p className="font-mono text-xs text-muted-foreground">
              API {getApiBase()} · store {status?.store ?? "…"}
            </p>
          </div>
        </section>

        <section className="animate-rise-delay grid gap-6 md:grid-cols-[1.35fr_1fr]">
          <div className="rounded-xl border border-border/80 bg-card/80 p-6 backdrop-blur-sm">
            <div className="mb-4 flex items-center justify-between gap-3">
              <h2 className="font-display text-2xl text-ink">Apps</h2>
              <span className="font-mono text-xs text-muted-foreground">
                {state === "loading" ? "…" : `${apps.length} connected`}
              </span>
            </div>

            {state === "loading" && (
              <p className="text-sm text-muted-foreground">
                Checking the control plane…
              </p>
            )}

            {state === "error" && (
              <div className="rounded-lg border border-destructive/30 bg-destructive/5 p-4">
                <p className="text-sm font-medium text-destructive">
                  Control plane unreachable
                </p>
                <p className="mt-1 text-sm text-muted-foreground">{error}</p>
                <p className="mt-3 font-mono text-xs text-muted-foreground">
                  Start Postgres + API: docker compose up -d postgres && go run
                  ./cmd/api
                </p>
              </div>
            )}

            {state === "ready" && apps.length === 0 && (
              <div className="rounded-lg border border-dashed border-harbor/35 bg-fog/50 px-5 py-8">
                <p className="font-display text-xl text-ink">No apps yet</p>
                <p className="mt-2 max-w-md text-sm leading-relaxed text-muted-foreground">
                  Start Postgres, the API, and agent, then ship the sample app.
                </p>
                <ol className="mt-5 space-y-2 font-mono text-xs text-harbor">
                  <li>1. docker compose up -d postgres</li>
                  <li>2. go run ./cmd/api</li>
                  <li>3. go run ./cmd/agent</li>
                  <li>4. baks deploy --name hello --dir examples/hello</li>
                </ol>
              </div>
            )}

            {state === "ready" && apps.length > 0 && (
              <ul className="divide-y divide-border">
                {apps.map((app) => {
                  const active = app.slug === selectedSlug;
                  return (
                    <li key={app.id} className="py-4">
                      <button
                        type="button"
                        onClick={() => setSelectedSlug(app.slug)}
                        className={`flex w-full flex-col gap-2 rounded-lg text-left transition sm:flex-row sm:items-center sm:justify-between ${
                          active ? "bg-secondary/70 px-3 py-2" : "px-0"
                        }`}
                      >
                        <div className="min-w-0">
                          <p className="font-medium text-ink">{app.name}</p>
                          <p className="font-mono text-xs text-muted-foreground">
                            {app.slug}
                            {app.image ? ` · ${app.image}` : ""}
                          </p>
                          {app.url ? (
                            <a
                              href={app.url}
                              target="_blank"
                              rel="noreferrer"
                              onClick={(e) => e.stopPropagation()}
                              className="mt-1 inline-block truncate font-mono text-sm text-signal underline-offset-2 hover:underline"
                            >
                              {app.url}
                            </a>
                          ) : (
                            <p className="mt-1 text-sm text-muted-foreground">
                              HTTPS URL pending…
                            </p>
                          )}
                          {app.customDomains && app.customDomains.length > 0 ? (
                            <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                              custom: {app.customDomains.join(", ")}
                            </p>
                          ) : null}
                          {app.previousImage ? (
                            <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                              prev: {app.previousImage}
                            </p>
                          ) : null}
                        </div>
                        <Badge
                          variant="outline"
                          className="w-fit rounded-md capitalize"
                        >
                          {app.status}
                        </Badge>
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>

          <div className="animate-rise-delay-2 space-y-6">
            <div className="rounded-xl border border-border/80 bg-card/80 p-6 backdrop-blur-sm">
              <h2 className="font-display text-2xl text-ink">Deploy status</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                Live activity from Postgres-backed control plane.
              </p>

              {state === "loading" && (
                <p className="mt-4 text-sm text-muted-foreground">Loading…</p>
              )}

              {state === "ready" && deploys.length === 0 && (
                <div className="mt-4 rounded-lg bg-secondary/70 px-4 py-5">
                  <p className="text-sm font-medium text-ink">Idle</p>
                  <p className="mt-1 text-sm text-muted-foreground">
                    {hint ||
                      "No deploys queued. Run baks deploy when you are ready."}
                  </p>
                </div>
              )}

              {state === "ready" && deploys.length > 0 && (
                <ul className="mt-4 space-y-3">
                  {deploys.slice(0, 8).map((deploy) => (
                    <li key={deploy.id} className="rounded-lg bg-secondary/60 p-3">
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-mono text-xs text-muted-foreground">
                          {deploy.kind === "rollback" ? "rollback · " : ""}
                          {deploy.appName || deploy.id}
                        </span>
                        <Badge className="rounded-md capitalize">
                          {deploy.status}
                        </Badge>
                      </div>
                      <p className="mt-2 text-sm text-muted-foreground">
                        {deploy.message}
                      </p>
                      {deploy.url ? (
                        <a
                          href={deploy.url}
                          target="_blank"
                          rel="noreferrer"
                          className="mt-2 inline-block font-mono text-xs text-signal underline-offset-2 hover:underline"
                        >
                          {deploy.url}
                        </a>
                      ) : null}
                    </li>
                  ))}
                </ul>
              )}
            </div>

            <div className="rounded-xl border border-border/80 bg-card/80 p-6 backdrop-blur-sm">
              <h2 className="font-display text-xl text-ink">Platform</h2>
              {status ? (
                <dl className="mt-4 space-y-2 text-sm">
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Control plane</dt>
                    <dd className="font-mono text-harbor">{status.controlPlane}</dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Store</dt>
                    <dd className="font-mono text-harbor">
                      {status.store ?? "unknown"}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Agent</dt>
                    <dd
                      className={`font-mono ${agentConnected ? "text-harbor" : "text-signal"}`}
                    >
                      {status.agent}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Phase</dt>
                    <dd className="font-mono">{status.phase}</dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Base domain</dt>
                    <dd className="font-mono">{status.baseDomain ?? "…"}</dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">TLS</dt>
                    <dd className="font-mono text-harbor">
                      {status.tlsMode ?? "…"}
                    </dd>
                  </div>
                  {status.exampleAppURL ? (
                    <div className="flex justify-between gap-3">
                      <dt className="text-muted-foreground">App URL</dt>
                      <dd className="truncate font-mono text-signal">
                        {status.exampleAppURL}
                      </dd>
                    </div>
                  ) : null}
                  {status.tlsNote ? (
                    <p className="pt-2 text-xs leading-relaxed text-muted-foreground">
                      {status.tlsNote}
                    </p>
                  ) : null}
                  <p className="pt-2 text-sm leading-relaxed text-muted-foreground">
                    {status.message}
                  </p>
                </dl>
              ) : (
                <p className="mt-4 text-sm text-muted-foreground">
                  Status unavailable until the API is reachable.
                </p>
              )}
            </div>
          </div>
        </section>

        <section className="animate-rise-delay-2 rounded-xl border border-border/80 bg-card/80 p-6 backdrop-blur-sm">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <h2 className="font-display text-2xl text-ink">Logs & rollback</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                Tail container logs through the agent; restore the previous image.
              </p>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <Button
                variant="outline"
                className="rounded-md"
                disabled={!selectedApp?.previousImage || rollbackBusy}
                onClick={() => void onRollback()}
              >
                {rollbackBusy ? "Rolling back…" : "Rollback"}
              </Button>
              <span className="font-mono text-xs text-muted-foreground">
                {selectedApp
                  ? selectedApp.previousImage
                    ? "previous image ready"
                    : "deploy twice to enable rollback"
                  : "select an app"}
              </span>
            </div>
          </div>

          {actionMsg ? (
            <p className="mt-3 font-mono text-xs text-harbor">{actionMsg}</p>
          ) : null}

          <div className="mt-4 flex flex-col gap-2 sm:flex-row sm:items-center">
            <input
              type="text"
              value={domainInput}
              onChange={(e) => setDomainInput(e.target.value)}
              placeholder="custom.example.com"
              disabled={!selectedApp || domainBusy}
              className="w-full rounded-md border border-border bg-background px-3 py-2 font-mono text-sm text-ink outline-none ring-harbor/30 focus:ring-2 sm:max-w-xs"
            />
            <Button
              variant="outline"
              className="rounded-md"
              disabled={!selectedApp || !domainInput.trim() || domainBusy}
              onClick={() => void onAttachDomain()}
            >
              {domainBusy ? "Attaching…" : "Attach domain"}
            </Button>
            <span className="font-mono text-[11px] text-muted-foreground">
              stub route + local-CA TLS
            </span>
          </div>

          <div className="mt-4 overflow-hidden rounded-lg border border-border bg-[#0f1c18]">
            <div className="flex items-center justify-between border-b border-white/10 px-3 py-2">
              <span className="font-mono text-xs text-white/70">
                {selectedSlug ? `baks-${selectedSlug}` : "no app selected"}
              </span>
              <span className="font-mono text-[11px] text-white/40">
                {logsLoading ? "loading…" : "live poll"}
              </span>
            </div>
            <pre className="max-h-72 overflow-auto p-3 font-mono text-xs leading-relaxed text-[#d7ebe3] whitespace-pre-wrap">
              {logsError
                ? logsError
                : logs ||
                  logsHint ||
                  (selectedSlug
                    ? "Waiting for log lines…"
                    : "Select an app to view logs.")}
            </pre>
          </div>
        </section>
      </main>
    </div>
  );
}
