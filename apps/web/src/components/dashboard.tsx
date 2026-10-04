"use client";

import { useEffect, useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  attachAddon,
  attachDomain,
  connectGitHubDev,
  connectGitHubPAT,
  createAddon,
  deployFromRepo,
  destroyAddon,
  detachAddon,
  disconnectGitHub,
  fetchAddons,
  fetchAppAddons,
  fetchAppLogs,
  fetchApps,
  fetchDeploys,
  fetchGitHubRepos,
  fetchGitHubStatus,
  fetchStatus,
  getApiBase,
  githubOAuthStartURL,
  linkAppRepo,
  revealAddonCredentials,
  rollbackApp,
  type AddonCredentials,
  type AddonRecord,
  type AppRecord,
  type DeployRecord,
  type GitHubRepo,
  type GitHubStatus,
  type PlatformStatus,
} from "@/lib/api";

type LoadState = "loading" | "ready" | "error";

export function Dashboard() {
  const [apps, setApps] = useState<AppRecord[]>([]);
  const [deploys, setDeploys] = useState<DeployRecord[]>([]);
  const [hint, setHint] = useState<string>("");
  const [status, setStatus] = useState<PlatformStatus | null>(null);
  const [github, setGithub] = useState<GitHubStatus | null>(null);
  const [repos, setRepos] = useState<GitHubRepo[]>([]);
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
  const [patInput, setPatInput] = useState("");
  const [githubBusy, setGithubBusy] = useState(false);
  const [linkRepo, setLinkRepo] = useState("");
  const [linkBranch, setLinkBranch] = useState("main");
  const [linkAppName, setLinkAppName] = useState("hello");
  const [deployBusy, setDeployBusy] = useState(false);
  const [addons, setAddons] = useState<AddonRecord[]>([]);
  const [appAddons, setAppAddons] = useState<
    Array<{ appId: string; addonId: string; envKey: string; addon?: AddonRecord }>
  >([]);
  const [addonBusy, setAddonBusy] = useState(false);
  const [addonName, setAddonName] = useState("appdb");
  const [attachAddonSlug, setAttachAddonSlug] = useState("");
  const [revealed, setRevealed] = useState<Record<string, AddonCredentials>>({});
  const [logService, setLogService] = useState<string>("");

  useEffect(() => {
    let cancelled = false;

    async function load(initial: boolean) {
      if (initial) {
        setState("loading");
        setError("");
      }
      try {
        const [appsRes, deploysRes, statusRes, ghRes, addonsRes] =
          await Promise.all([
            fetchApps(),
            fetchDeploys(),
            fetchStatus(),
            fetchGitHubStatus().catch(() => null),
            fetchAddons().catch(() => ({ addons: [] as AddonRecord[] })),
          ]);
        if (cancelled) return;
        setApps(appsRes.apps);
        setDeploys(deploysRes.deploys);
        setHint(deploysRes.hint ?? "");
        setStatus(statusRes);
        setAddons(addonsRes.addons);
        if (ghRes) setGithub(ghRes);
        else if (statusRes.github) setGithub(statusRes.github);
        setState("ready");
        setSelectedSlug((prev) => prev || appsRes.apps[0]?.slug || "");
        setAttachAddonSlug((prev) => prev || addonsRes.addons[0]?.slug || "");
        if (ghRes?.connected) {
          try {
            const repoRes = await fetchGitHubRepos();
            if (!cancelled) {
              setRepos(repoRes.repos);
              setLinkRepo((prev) => prev || repoRes.repos[0]?.full_name || "");
              setLinkBranch((prev) =>
                prev && prev !== "main"
                  ? prev
                  : repoRes.repos[0]?.default_branch || "main",
              );
            }
          } catch {
            /* repos optional while polling */
          }
        }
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
      setAppAddons([]);
      return;
    }
    let cancelled = false;

    async function loadLogs(initial: boolean) {
      if (initial) setLogsLoading(true);
      try {
        const res = await fetchAppLogs(selectedSlug, 120, logService || undefined);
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

    async function loadAppAddons() {
      try {
        const res = await fetchAppAddons(selectedSlug);
        if (!cancelled) setAppAddons(res.addons);
      } catch {
        if (!cancelled) setAppAddons([]);
      }
    }

    void loadLogs(true);
    void loadAppAddons();
    const id = window.setInterval(() => {
      void loadLogs(false);
      void loadAppAddons();
    }, 4000);
    return () => {
      cancelled = true;
      window.clearInterval(id);
    };
  }, [selectedSlug, logService]);

  const agentConnected = status?.agent === "connected";
  const selectedApp = apps.find((a) => a.slug === selectedSlug) ?? null;
  const canRollback =
    !!selectedApp?.previousImage ||
    !!selectedApp?.services?.some((s) => s.previousImage);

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

  async function refreshGitHub() {
    const gh = await fetchGitHubStatus();
    setGithub(gh);
    if (gh.connected) {
      const repoRes = await fetchGitHubRepos();
      setRepos(repoRes.repos);
      if (repoRes.repos[0] && !linkRepo) {
        setLinkRepo(repoRes.repos[0].full_name);
        setLinkBranch(repoRes.repos[0].default_branch || "main");
      }
    } else {
      setRepos([]);
    }
  }

  async function onConnectDev() {
    setGithubBusy(true);
    setActionMsg("");
    try {
      const res = await connectGitHubDev();
      setActionMsg(res.note || "Connected fixture (dev) mode");
      await refreshGitHub();
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Connect failed");
    } finally {
      setGithubBusy(false);
    }
  }

  async function onConnectPAT() {
    if (!patInput.trim()) return;
    setGithubBusy(true);
    setActionMsg("");
    try {
      const res = await connectGitHubPAT(patInput.trim());
      setPatInput("");
      setActionMsg(res.note || "Connected via PAT");
      await refreshGitHub();
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "PAT connect failed");
    } finally {
      setGithubBusy(false);
    }
  }

  async function onDisconnectGitHub() {
    setGithubBusy(true);
    setActionMsg("");
    try {
      await disconnectGitHub();
      setActionMsg("GitHub disconnected");
      await refreshGitHub();
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Disconnect failed");
    } finally {
      setGithubBusy(false);
    }
  }

  async function onLinkAndDeploy() {
    const repo = linkRepo.trim();
    const appSlug = linkAppName.trim() || "hello";
    if (!repo) return;
    setDeployBusy(true);
    setActionMsg("");
    try {
      const linked = await linkAppRepo(appSlug, repo, linkBranch.trim() || "main");
      setActionMsg(linked.note || `Linked ${repo}`);
      const dep = await deployFromRepo(appSlug);
      setActionMsg(`Deploy queued from ${repo}: ${dep.deploy.id}`);
      setSelectedSlug(appSlug);
      const appsRes = await fetchApps();
      setApps(appsRes.apps);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Link/deploy failed");
    } finally {
      setDeployBusy(false);
    }
  }

  async function onCreateAddon(type: "postgres" | "redis") {
    setAddonBusy(true);
    setActionMsg("");
    try {
      const res = await createAddon(type, addonName.trim() || type);
      setActionMsg(
        `Created ${res.addon.type} addon ${res.addon.slug} [${res.addon.status}]`,
      );
      setAttachAddonSlug(res.addon.slug);
      const list = await fetchAddons();
      setAddons(list.addons);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Create addon failed");
    } finally {
      setAddonBusy(false);
    }
  }

  async function onDestroyAddon(slug: string) {
    setAddonBusy(true);
    setActionMsg("");
    try {
      await destroyAddon(slug);
      setActionMsg(`Destroying addon ${slug}`);
      setRevealed((prev) => {
        const next = { ...prev };
        delete next[slug];
        return next;
      });
      const list = await fetchAddons();
      setAddons(list.addons);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Destroy failed");
    } finally {
      setAddonBusy(false);
    }
  }

  async function onAttachAddon() {
    if (!selectedApp || !attachAddonSlug) return;
    setAddonBusy(true);
    setActionMsg("");
    try {
      const res = await attachAddon(selectedApp.slug, attachAddonSlug);
      setActionMsg(res.note || `Attached ${attachAddonSlug}`);
      const att = await fetchAppAddons(selectedApp.slug);
      setAppAddons(att.addons);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Attach failed");
    } finally {
      setAddonBusy(false);
    }
  }

  async function onDetachAddon(addonId: string, slug: string) {
    if (!selectedApp) return;
    setAddonBusy(true);
    setActionMsg("");
    try {
      await detachAddon(selectedApp.slug, addonId);
      setActionMsg(`Detached ${slug}`);
      const att = await fetchAppAddons(selectedApp.slug);
      setAppAddons(att.addons);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Detach failed");
    } finally {
      setAddonBusy(false);
    }
  }

  async function onReveal(slug: string) {
    setAddonBusy(true);
    setActionMsg("");
    try {
      const creds = await revealAddonCredentials(slug);
      setRevealed((prev) => ({ ...prev, [slug]: creds }));
      setActionMsg(`Revealed credentials for ${slug}`);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Reveal failed");
    } finally {
      setAddonBusy(false);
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
          addons · github · https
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
            Connect GitHub (or a local fixture), link a repo, and ship with{" "}
            <code className="rounded bg-secondary px-1.5 py-0.5 font-mono text-[0.9em] text-harbor">
              baks deploy
            </code>
            — HTTPS on your base domain, Postgres metadata, rollback and logs.
          </p>
          <div className="mt-6 flex flex-wrap items-center gap-3">
            <Button
              size="lg"
              className="rounded-md bg-harbor px-4 text-primary-foreground hover:bg-harbor/90"
              onClick={() =>
                navigator.clipboard
                  ?.writeText(
                    "baks github connect --dev && baks deploy --name hello --repo dev/hello",
                  )
                  .catch(() => undefined)
              }
            >
              Copy GitHub deploy
            </Button>
            <p className="font-mono text-xs text-muted-foreground">
              API {getApiBase()} · store {status?.store ?? "…"}
            </p>
          </div>
        </section>

        <section className="animate-rise-delay rounded-xl border border-border/80 bg-card/80 p-6 backdrop-blur-sm">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
            <div>
              <h2 className="font-display text-2xl text-ink">GitHub</h2>
              <p className="mt-1 max-w-xl text-sm text-muted-foreground">
                Connect OAuth, a personal access token, or fixture (dev) mode —
                then link a repo and deploy without a local{" "}
                <code className="font-mono text-[0.9em]">--dir</code> upload.
              </p>
            </div>
            <Badge variant="outline" className="w-fit rounded-md font-mono text-[11px]">
              {github?.connected
                ? `${github.mode} · @${github.login}`
                : "not connected"}
            </Badge>
          </div>

          {github?.note ? (
            <p className="mt-3 text-xs leading-relaxed text-muted-foreground">
              {github.note}
            </p>
          ) : null}

          <div className="mt-4 flex flex-wrap items-center gap-2">
            <Button
              className="rounded-md bg-harbor text-primary-foreground hover:bg-harbor/90"
              disabled={githubBusy}
              onClick={() => void onConnectDev()}
            >
              {githubBusy ? "Working…" : "Connect fixture (dev)"}
            </Button>
            {github?.oauthConfigured ? (
              <Button
                variant="outline"
                className="rounded-md"
                onClick={() => {
                  window.location.href = githubOAuthStartURL();
                }}
              >
                OAuth with GitHub
              </Button>
            ) : null}
            {github?.connected ? (
              <Button
                variant="outline"
                className="rounded-md"
                disabled={githubBusy}
                onClick={() => void onDisconnectGitHub()}
              >
                Disconnect
              </Button>
            ) : null}
          </div>

          <div className="mt-4 flex flex-col gap-2 sm:flex-row sm:items-center">
            <input
              type="password"
              value={patInput}
              onChange={(e) => setPatInput(e.target.value)}
              placeholder="ghp_… personal access token"
              disabled={githubBusy}
              className="w-full rounded-md border border-border bg-background px-3 py-2 font-mono text-sm text-ink outline-none ring-harbor/30 focus:ring-2 sm:max-w-md"
            />
            <Button
              variant="outline"
              className="rounded-md"
              disabled={githubBusy || !patInput.trim()}
              onClick={() => void onConnectPAT()}
            >
              Connect PAT
            </Button>
          </div>

          {github?.connected ? (
            <div className="mt-6 border-t border-border/70 pt-5">
              <p className="text-sm font-medium text-ink">Link repo & deploy</p>
              <div className="mt-3 grid gap-2 sm:grid-cols-[1fr_8rem_8rem_auto]">
                <select
                  value={linkRepo}
                  onChange={(e) => {
                    setLinkRepo(e.target.value);
                    const found = repos.find((r) => r.full_name === e.target.value);
                    if (found?.default_branch) setLinkBranch(found.default_branch);
                  }}
                  className="rounded-md border border-border bg-background px-3 py-2 font-mono text-sm text-ink outline-none ring-harbor/30 focus:ring-2"
                >
                  {repos.length === 0 ? (
                    <option value="">No repos</option>
                  ) : (
                    repos.map((r) => (
                      <option key={r.id} value={r.full_name}>
                        {r.full_name}
                        {r.fixture ? " (fixture)" : ""}
                      </option>
                    ))
                  )}
                </select>
                <input
                  type="text"
                  value={linkBranch}
                  onChange={(e) => setLinkBranch(e.target.value)}
                  placeholder="branch"
                  className="rounded-md border border-border bg-background px-3 py-2 font-mono text-sm text-ink outline-none ring-harbor/30 focus:ring-2"
                />
                <input
                  type="text"
                  value={linkAppName}
                  onChange={(e) => setLinkAppName(e.target.value)}
                  placeholder="app name"
                  className="rounded-md border border-border bg-background px-3 py-2 font-mono text-sm text-ink outline-none ring-harbor/30 focus:ring-2"
                />
                <Button
                  className="rounded-md bg-signal text-primary-foreground hover:bg-signal/90"
                  disabled={deployBusy || !linkRepo}
                  onClick={() => void onLinkAndDeploy()}
                >
                  {deployBusy ? "Deploying…" : "Link & deploy"}
                </Button>
              </div>
              {github.webhookURL ? (
                <p className="mt-3 font-mono text-[11px] text-muted-foreground">
                  webhook: {github.webhookURL}
                </p>
              ) : null}
            </div>
          ) : null}

          {actionMsg ? (
            <p className="mt-3 font-mono text-xs text-harbor">{actionMsg}</p>
          ) : null}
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
                        onClick={() => {
                          setSelectedSlug(app.slug);
                          setLogService("");
                        }}
                        className={`flex w-full flex-col gap-2 rounded-lg text-left transition sm:flex-row sm:items-center sm:justify-between ${
                          active ? "bg-secondary/70 px-3 py-2" : "px-0"
                        }`}
                      >
                        <div className="min-w-0">
                          <p className="font-medium text-ink">{app.name}</p>
                          <p className="font-mono text-xs text-muted-foreground">
                            {app.slug}
                            {app.services && app.services.length > 0
                              ? ` · ${app.services.length} services`
                              : app.image
                                ? ` · ${app.image}`
                                : ""}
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
                          {app.services && app.services.length > 0 ? (
                            <ul className="mt-2 space-y-1">
                              {app.services.map((svc) => (
                                <li
                                  key={svc.name}
                                  className="font-mono text-[11px] text-harbor"
                                >
                                  {svc.name}
                                  {svc.primary ? " ★" : ""} ·{" "}
                                  {svc.public ? "public" : "private"}
                                  {svc.status ? ` · ${svc.status}` : ""}
                                  {svc.url ? (
                                    <>
                                      {" · "}
                                      <a
                                        href={svc.url}
                                        target="_blank"
                                        rel="noreferrer"
                                        onClick={(e) => e.stopPropagation()}
                                        className="text-signal underline-offset-2 hover:underline"
                                      >
                                        {svc.url}
                                      </a>
                                    </>
                                  ) : !svc.public && svc.networkAlias ? (
                                    <> · dns://{svc.networkAlias}:{svc.port}</>
                                  ) : null}
                                </li>
                              ))}
                            </ul>
                          ) : null}
                          {app.githubRepo ? (
                            <p className="mt-1 font-mono text-[11px] text-harbor">
                              repo: {app.githubRepo}@{app.githubBranch || "main"}
                            </p>
                          ) : null}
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
                    <dt className="text-muted-foreground">GitHub</dt>
                    <dd className="font-mono text-harbor">
                      {github?.connected
                        ? `${github.mode}@${github.login}`
                        : "offline"}
                    </dd>
                  </div>
                  <div className="flex justify-between gap-3">
                    <dt className="text-muted-foreground">Addons</dt>
                    <dd className="font-mono text-harbor">
                      {status.addons
                        ? `${status.addons.running ?? 0}/${status.addons.count ?? 0} running`
                        : `${addons.filter((a) => a.status === "running").length}/${addons.length}`}
                    </dd>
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

        <section className="animate-rise-delay rounded-xl border border-border/80 bg-card/80 p-6 backdrop-blur-sm">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
            <div>
              <h2 className="font-display text-2xl text-ink">Managed addons</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                Postgres and Redis sidecars on your VPS. Attach to inject{" "}
                <code className="font-mono text-xs">DATABASE_URL</code> /{" "}
                <code className="font-mono text-xs">REDIS_URL</code>. Secrets stay
                masked until revealed.
              </p>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <input
                type="text"
                value={addonName}
                onChange={(e) => setAddonName(e.target.value)}
                placeholder="addon name"
                className="w-36 rounded-md border border-border bg-background px-3 py-2 font-mono text-sm text-ink outline-none ring-harbor/30 focus:ring-2"
              />
              <Button
                className="rounded-md bg-signal text-primary-foreground hover:bg-signal/90"
                disabled={addonBusy}
                onClick={() => void onCreateAddon("postgres")}
              >
                + Postgres
              </Button>
              <Button
                variant="outline"
                className="rounded-md"
                disabled={addonBusy}
                onClick={() => void onCreateAddon("redis")}
              >
                + Redis
              </Button>
            </div>
          </div>

          {addons.length === 0 ? (
            <div className="mt-5 rounded-lg border border-dashed border-harbor/35 bg-fog/50 px-5 py-6">
              <p className="text-sm text-muted-foreground">
                No addons yet. Create Postgres or Redis, then attach to an app and
                redeploy <code className="font-mono text-xs">examples/data-demo</code>.
              </p>
            </div>
          ) : (
            <ul className="mt-5 divide-y divide-border">
              {addons.map((addon) => {
                const creds = revealed[addon.slug];
                return (
                  <li
                    key={addon.id}
                    className="flex flex-col gap-3 py-4 sm:flex-row sm:items-start sm:justify-between"
                  >
                    <div className="min-w-0">
                      <div className="flex flex-wrap items-center gap-2">
                        <p className="font-medium text-ink">{addon.name}</p>
                        <Badge variant="outline" className="rounded-md capitalize">
                          {addon.type}
                        </Badge>
                        <Badge className="rounded-md capitalize">{addon.status}</Badge>
                      </div>
                      <p className="mt-1 font-mono text-xs text-muted-foreground">
                        {addon.slug}
                        {addon.envKey ? ` · ${addon.envKey}` : ""}
                        {addon.hostPort ? ` · host :${addon.hostPort}` : ""}
                      </p>
                      <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                        {creds?.url || addon.urlMasked || addon.message || "…"}
                      </p>
                      {creds ? (
                        <p className="mt-1 font-mono text-[11px] text-harbor">
                          password: {creds.password}
                          {creds.username ? ` · user: ${creds.username}` : ""}
                        </p>
                      ) : addon.passwordMask ? (
                        <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                          password: {addon.passwordMask}
                        </p>
                      ) : null}
                    </div>
                    <div className="flex flex-wrap gap-2">
                      <Button
                        variant="outline"
                        className="rounded-md"
                        disabled={addonBusy}
                        onClick={() => void onReveal(addon.slug)}
                      >
                        Reveal
                      </Button>
                      <Button
                        variant="outline"
                        className="rounded-md text-destructive"
                        disabled={addonBusy}
                        onClick={() => void onDestroyAddon(addon.slug)}
                      >
                        Destroy
                      </Button>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}

          <div className="mt-6 border-t border-border/70 pt-5">
            <p className="text-sm font-medium text-ink">
              Attach to {selectedApp ? selectedApp.name : "an app"}
            </p>
            <div className="mt-3 flex flex-col gap-2 sm:flex-row sm:items-center">
              <select
                value={attachAddonSlug}
                onChange={(e) => setAttachAddonSlug(e.target.value)}
                disabled={!selectedApp || addons.length === 0}
                className="rounded-md border border-border bg-background px-3 py-2 font-mono text-sm text-ink outline-none ring-harbor/30 focus:ring-2 sm:min-w-[12rem]"
              >
                {addons.length === 0 ? (
                  <option value="">No addons</option>
                ) : (
                  addons.map((a) => (
                    <option key={a.id} value={a.slug}>
                      {a.slug} ({a.type})
                    </option>
                  ))
                )}
              </select>
              <Button
                className="rounded-md bg-harbor text-primary-foreground hover:bg-harbor/90"
                disabled={!selectedApp || !attachAddonSlug || addonBusy}
                onClick={() => void onAttachAddon()}
              >
                Attach & restart
              </Button>
            </div>
            {appAddons.length > 0 ? (
              <ul className="mt-4 space-y-2">
                {appAddons.map((att) => (
                  <li
                    key={att.addonId}
                    className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-secondary/60 px-3 py-2"
                  >
                    <span className="font-mono text-xs text-ink">
                      {att.addon?.slug || att.addonId} → {att.envKey}
                      {att.addon?.status ? ` [${att.addon.status}]` : ""}
                    </span>
                    <Button
                      variant="outline"
                      className="rounded-md h-8 px-2 text-xs"
                      disabled={addonBusy}
                      onClick={() =>
                        void onDetachAddon(
                          att.addonId,
                          att.addon?.slug || att.addonId,
                        )
                      }
                    >
                      Detach
                    </Button>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="mt-3 font-mono text-[11px] text-muted-foreground">
                {selectedApp
                  ? "No addons attached to this app yet."
                  : "Select an app above, then attach."}
              </p>
            )}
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
                disabled={!canRollback || rollbackBusy}
                onClick={() => void onRollback()}
              >
                {rollbackBusy ? "Rolling back…" : "Rollback"}
              </Button>
              <span className="font-mono text-xs text-muted-foreground">
                {selectedApp
                  ? canRollback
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

          {selectedApp?.services && selectedApp.services.length > 0 ? (
            <div className="mt-4 flex flex-wrap items-center gap-2">
              <label className="font-mono text-xs text-muted-foreground">
                Log service
              </label>
              <select
                value={logService}
                onChange={(e) => setLogService(e.target.value)}
                className="rounded-md border border-border bg-background px-2 py-1.5 font-mono text-xs text-ink"
              >
                <option value="">primary ({selectedApp.container || "default"})</option>
                {selectedApp.services.map((svc) => (
                  <option key={svc.name} value={svc.name}>
                    {svc.name}
                    {svc.public ? " · public" : " · private"}
                  </option>
                ))}
              </select>
            </div>
          ) : null}

          <div className="mt-4 overflow-hidden rounded-lg border border-border bg-[#0f1c18]">
            <div className="flex items-center justify-between border-b border-white/10 px-3 py-2">
              <span className="font-mono text-xs text-white/70">
                {selectedSlug
                  ? logService
                    ? `baks-${selectedSlug}-${logService}`
                    : selectedApp?.container || `baks-${selectedSlug}`
                  : "no app selected"}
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
