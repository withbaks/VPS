"use client";

import * as React from "react";
import {
  AppWindowIcon,
  CheckCircle2,
  ChevronDownIcon,
  FolderGit2Icon,
  FolderUpIcon,
  PlusIcon,
  TerminalIcon,
  FlaskConicalIcon,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { Input } from "@/components/ui/input";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  HAPPY_PATH_BOOTSTRAP,
  HAPPY_PATH_DEPLOY_CLI,
  HAPPY_PATH_TRUST,
  copyText,
} from "@/components/dashboard/happy-path";
import { useDashboard } from "@/components/dashboard/provider";
import {
  deployExample,
  deployFromRepo,
  deployUpload,
  fetchDeploy,
  fetchGitHubRepos,
  linkAppRepo,
  preferredOpenURL,
  startGitHubOAuth,
  type DeployRecord,
  type GitHubRepo,
} from "@/lib/api";
import {
  DEPLOY_UPLOAD_MAX_BYTES,
  folderHasDeployRoot,
  isTarGzFile,
  packFilesToTarGz,
} from "@/lib/pack-tar";
import { StatusPill } from "@/components/dashboard/status-pill";
import { PercentMeter } from "@/components/dashboard/percent-meter";
import { cn } from "cn";

const PROGRESS_STEPS = ["queued", "building", "running"] as const;
const NEW_APP = "__new__";

export type DeploySource = "github" | "upload" | "cli" | "sample";

export type DeployWizardPrefill = {
  appSlug?: string;
  source?: DeploySource;
};

function progressIndex(status: string): number {
  const s = status.toLowerCase();
  if (s === "running" || s === "succeeded" || s === "success" || s === "live") {
    return 2;
  }
  if (
    s === "building" ||
    s === "deploying" ||
    s === "pulling" ||
    s === "starting"
  ) {
    return 1;
  }
  if (s === "failed" || s === "error") {
    return -1;
  }
  return 0;
}

function parseEnvLines(text: string): Record<string, string> {
  const env: Record<string, string> = {};
  for (const raw of text.split("\n")) {
    const line = raw.trim();
    if (!line || line.startsWith("#")) continue;
    const eq = line.indexOf("=");
    if (eq <= 0) continue;
    const key = line.slice(0, eq).trim();
    const value = line.slice(eq + 1).trim();
    if (key) env[key] = value;
  }
  return env;
}

export type DeployWizardResult = {
  deployId: string;
  appSlug: string;
  url: string;
  httpUrl?: string;
  trustTip: string;
};

type Phase = "source" | "configure" | "progress" | "done";

export function DeployWizard({
  open,
  onOpenChange,
  onSuccess,
  disabled,
  prefill,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSuccess?: (result: DeployWizardResult) => void;
  disabled?: boolean;
  prefill?: DeployWizardPrefill | null;
}) {
  const {
    apps,
    github,
    onConnectDev,
    onConnectPAT,
    patInput,
    setPatInput,
    githubBusy,
    refreshAppsAndDeploys,
  } = useDashboard();
  const appRows = apps as {
    id: string;
    slug: string;
    name: string;
    githubRepo?: string;
    githubBranch?: string;
  }[];

  const [source, setSource] = React.useState<DeploySource | null>(null);
  const [phase, setPhase] = React.useState<Phase>("source");
  const [pick, setPick] = React.useState<string>(NEW_APP);
  const [appName, setAppName] = React.useState("my-app");
  const [envText, setEnvText] = React.useState("");
  const [tlsOpen, setTlsOpen] = React.useState(false);
  const [busy, setBusy] = React.useState(false);
  const [error, setError] = React.useState("");
  const [deploy, setDeploy] = React.useState<DeployRecord | null>(null);
  const [url, setUrl] = React.useState("");
  const [httpUrl, setHttpUrl] = React.useState("");
  const [trustTip, setTrustTip] = React.useState(HAPPY_PATH_TRUST);
  const [isTestDeploy, setIsTestDeploy] = React.useState(false);

  const [repos, setRepos] = React.useState<GitHubRepo[]>([]);
  const [linkRepo, setLinkRepo] = React.useState("");
  const [linkBranch, setLinkBranch] = React.useState("main");
  const [oauthBusy, setOauthBusy] = React.useState(false);
  const [uploadLabel, setUploadLabel] = React.useState("");
  const [uploadBlob, setUploadBlob] = React.useState<Blob | null>(null);
  const [packBusy, setPackBusy] = React.useState(false);
  const folderInputRef = React.useRef<HTMLInputElement>(null);
  const archiveInputRef = React.useRef<HTMLInputElement>(null);
  const nameInputRef = React.useRef<HTMLInputElement>(null);

  const isNew = pick === NEW_APP;
  const selectedExisting = appRows.find((a) => a.slug === pick);
  const resolvedName = isNew
    ? appName.trim() || "my-app"
    : selectedExisting?.slug || pick;
  const connected = Boolean(github?.connected);

  React.useEffect(() => {
    if (!open) {
      setBusy(false);
      setError("");
      setDeploy(null);
      setUrl("");
      setHttpUrl("");
      setTrustTip(HAPPY_PATH_TRUST);
      setPhase("source");
      setSource(null);
      setEnvText("");
      setTlsOpen(false);
      setIsTestDeploy(false);
      setUploadBlob(null);
      setUploadLabel("");
      setRepos([]);
      setLinkRepo("");
      setLinkBranch("main");
      setPick(NEW_APP);
      setAppName("my-app");
      return;
    }

    const prefSource = prefill?.source;
    const prefSlug = prefill?.appSlug?.trim();
    if (prefSlug) {
      const existing = appRows.find((a) => a.slug === prefSlug);
      if (existing) {
        setPick(existing.slug);
        setAppName(existing.slug);
        if (existing.githubRepo) {
          setLinkRepo(existing.githubRepo);
          setLinkBranch(existing.githubBranch || "main");
        }
      } else {
        setPick(NEW_APP);
        setAppName(prefSlug);
      }
    } else if (appRows.length > 0) {
      setPick(NEW_APP);
      setAppName("my-app");
    }

    if (prefSource) {
      setSource(prefSource);
      setPhase(prefSource === "cli" ? "source" : "configure");
      if (prefSource === "sample") setIsTestDeploy(true);
    }
    // Reset only when dialog opens/closes.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  React.useEffect(() => {
    if (!open || source !== "github" || !connected) return;
    let cancelled = false;
    void (async () => {
      try {
        const res = await fetchGitHubRepos();
        if (cancelled) return;
        setRepos(res.repos || []);
        if (!linkRepo && res.repos?.[0]?.full_name) {
          setLinkRepo(res.repos[0].full_name);
          setLinkBranch(res.repos[0].default_branch || "main");
        }
      } catch (err) {
        if (!cancelled) {
          setError(
            err instanceof Error ? err.message : "Could not load GitHub repos",
          );
        }
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [open, source, connected, linkRepo]);

  React.useEffect(() => {
    if (phase !== "progress" || !deploy?.id) return;
    let cancelled = false;

    async function poll() {
      try {
        const next = await fetchDeploy(deploy!.id);
        if (cancelled) return;
        setDeploy(next);
        if (next.url) setUrl(next.url);
        if (next.httpUrl) setHttpUrl(next.httpUrl);
        const idx = progressIndex(next.status);
        if (idx === 2) {
          const slug = resolvedName;
          const httpsUrl =
            next.url || url || `https://${slug}.localhost:43180`;
          const plainUrl =
            next.httpUrl || httpUrl || `http://${slug}.localhost:43181`;
          setUrl(httpsUrl);
          setHttpUrl(plainUrl);
          setTrustTip(`curl -k ${httpsUrl}`);
          setPhase("done");
          void refreshAppsAndDeploys?.();
          onSuccess?.({
            deployId: next.id,
            appSlug: slug,
            url: httpsUrl,
            httpUrl: plainUrl,
            trustTip: `curl -k ${httpsUrl}`,
          });
          return;
        }
        if (idx < 0) {
          setError(next.message || `Deploy ${next.status}`);
          setPhase("configure");
          setBusy(false);
        }
      } catch (err) {
        if (!cancelled) {
          setError(
            err instanceof Error ? err.message : "Could not poll deploy",
          );
        }
      }
    }

    void poll();
    const id = window.setInterval(() => {
      void poll();
    }, 2000);
    return () => {
      cancelled = true;
      window.clearInterval(id);
    };
  }, [phase, deploy?.id, resolvedName, onSuccess, url, httpUrl, refreshAppsAndDeploys]);

  function chooseSource(next: DeploySource) {
    setSource(next);
    setError("");
    setIsTestDeploy(next === "sample");
    if (next === "cli") {
      setPhase("source");
      return;
    }
    if (next === "sample") {
      setAppName("hello");
      setPick(NEW_APP);
    }
    setPhase("configure");
  }

  function beginPoll(d: DeployRecord, tip?: string) {
    setDeploy(d);
    setUrl(d.url || "");
    setHttpUrl(d.httpUrl || preferredOpenURL(d) || "");
    setTrustTip(tip || `curl -k ${d.url || ""}`);
    setPhase("progress");
  }

  async function onOAuth() {
    setOauthBusy(true);
    setError("");
    try {
      const authorizeUrl = await startGitHubOAuth();
      window.location.href = authorizeUrl;
    } catch (err) {
      setError(err instanceof Error ? err.message : "OAuth start failed");
      setOauthBusy(false);
    }
  }

  async function onFolderPicked(files: FileList | null) {
    if (!files || files.length === 0) return;
    setPackBusy(true);
    setError("");
    setUploadBlob(null);
    setUploadLabel("");
    try {
      const check = folderHasDeployRoot(files);
      if (!check.ok) {
        throw new Error(check.reason || "Folder is not deployable");
      }
      const blob = await packFilesToTarGz(files);
      setUploadBlob(blob);
      setUploadLabel(
        `${check.rootLabel}/ (${files.length} files, ${(blob.size / 1024).toFixed(0)} KiB)`,
      );
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not pack folder");
      setUploadBlob(null);
      setUploadLabel("");
    } finally {
      setPackBusy(false);
    }
  }

  async function onArchivePicked(file: File | null) {
    if (!file) return;
    if (!isTarGzFile(file)) {
      setError("Upload a .tar.gz or .tgz archive (or choose a folder).");
      return;
    }
    if (file.size > DEPLOY_UPLOAD_MAX_BYTES) {
      setError(`Archive exceeds ${DEPLOY_UPLOAD_MAX_BYTES / (1024 * 1024)} MiB limit`);
      return;
    }
    setUploadBlob(file);
    setUploadLabel(file.name);
    setError("");
  }

  async function onDeployGitHub() {
    setBusy(true);
    setError("");
    try {
      const repo = linkRepo.trim();
      if (!repo) throw new Error("Choose a repository");
      await linkAppRepo(resolvedName, repo, linkBranch.trim() || "main");
      const res = await deployFromRepo(resolvedName);
      beginPoll(res.deploy);
    } catch (err) {
      setError(err instanceof Error ? err.message : "GitHub deploy failed");
      setBusy(false);
    }
  }

  async function onDeployUpload() {
    setBusy(true);
    setError("");
    try {
      if (!uploadBlob) throw new Error("Choose a folder or .tar.gz first");
      const d = await deployUpload({
        appName: resolvedName,
        file: uploadBlob,
        env: parseEnvLines(envText),
      });
      beginPoll(d);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Upload deploy failed");
      setBusy(false);
    }
  }

  async function onDeploySample() {
    setBusy(true);
    setError("");
    setIsTestDeploy(true);
    try {
      const res = await deployExample({
        appName: resolvedName || "hello",
        env: parseEnvLines(envText),
      });
      beginPoll(res.deploy, res.trustTip);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Test deploy failed");
      setBusy(false);
    }
  }

  const step = deploy ? progressIndex(deploy.status) : 0;
  const openPrimary = httpUrl || preferredOpenURL({ httpUrl, url }) || url;
  const overallPercent =
    phase === "done"
      ? 100
      : Math.min(
          100,
          Math.round(
            ((Math.max(step, 0) + (phase === "progress" ? 0.35 : 0)) /
              PROGRESS_STEPS.length) *
              100,
          ),
        );

  const appPicker = (
    <div className="space-y-2">
      {!isNew ? (
        <div className="rounded-xl border border-hairline-strong bg-muted px-3 py-2.5">
          <p className="text-[11px] font-medium tracking-wide text-ember uppercase">
            Redeploying existing app
          </p>
          <p className="mt-1 text-sm font-semibold text-foreground">
            {selectedExisting?.name || pick}
            <span className="ml-2 font-mono text-xs font-normal text-foreground/70">
              {selectedExisting?.slug || pick}
            </span>
          </p>
          <p className="mt-1 text-[11px] leading-relaxed text-foreground/70">
            New build replaces the current one. Switch to{" "}
            <span className="font-medium text-foreground">New app</span> in the
            picker only if you want a separate project.
          </p>
        </div>
      ) : null}
      <div className="space-y-1.5">
        <label
          id="deploy-app-label"
          className="text-xs font-medium text-foreground/80"
        >
          {isNew ? "New app name" : "Switch target"}
        </label>
        <Combobox
          options={[
            ...appRows.map((a) => ({
              value: a.slug,
              label: a.name,
              description: a.githubRepo
                ? `${a.slug} · ${a.githubRepo}`
                : a.slug,
            })),
            {
              value: NEW_APP,
              label: "New app",
              description: "Create with a fresh name",
            },
          ]}
          value={pick}
          onValueChange={(next) => {
            if (next === NEW_APP) {
              setPick(NEW_APP);
              setAppName(source === "sample" ? "hello" : "my-app");
              window.setTimeout(() => nameInputRef.current?.focus(), 0);
            } else {
              setPick(next);
              setAppName(next);
              const existing = appRows.find((a) => a.slug === next);
              if (existing?.githubRepo) {
                setLinkRepo(existing.githubRepo);
                setLinkBranch(existing.githubBranch || "main");
              }
            }
          }}
          searchPlaceholder="Search apps…"
          emptyText="No apps found."
          aria-label="Choose app"
          contentClassName="min-w-[var(--radix-popover-trigger-width)]"
          trigger={
            <Button
              type="button"
              variant="outline"
              role="combobox"
              className="h-auto w-full justify-start gap-2.5 rounded-lg border-hairline-strong bg-muted px-2.5 py-2.5 font-normal hover:bg-muted/80"
              aria-labelledby="deploy-app-label"
            >
              <span
                className="flex size-7 shrink-0 items-center justify-center rounded-md bg-background text-foreground/80 ring-1 ring-hairline"
                aria-hidden="true"
              >
                {isNew ? (
                  <PlusIcon className="size-3.5" />
                ) : (
                  <AppWindowIcon className="size-3.5" />
                )}
              </span>
              <span className="min-w-0 flex-1 text-left">
                <span className="block truncate text-sm font-medium text-foreground">
                  {isNew
                    ? "New app"
                    : selectedExisting?.name || selectedExisting?.slug || pick}
                </span>
                <span className="block truncate font-mono text-[10px] text-foreground/65">
                  {isNew ? "Enter a name below" : selectedExisting?.slug || pick}
                </span>
              </span>
              <ChevronDownIcon
                aria-hidden="true"
                className="size-3.5 shrink-0 text-foreground/50"
              />
            </Button>
          }
        />
        {isNew ? (
          <Input
            ref={nameInputRef}
            id="deploy-app-name"
            value={appName}
            onChange={(e) => setAppName(e.target.value)}
            placeholder={source === "sample" ? "hello" : "my-app"}
            autoComplete="off"
            aria-label="New app name"
            className="mt-1 border-hairline-strong bg-muted"
          />
        ) : null}
      </div>
    </div>
  );

  const configureTitle = (() => {
    if (source === "sample") return "Test deployment";
    if (!isNew && resolvedName) {
      if (source === "github") return `Redeploy ${resolvedName} from GitHub`;
      if (source === "upload") return `Redeploy ${resolvedName} from folder`;
      return `Redeploy ${resolvedName}`;
    }
    if (source === "github") return "Deploy from GitHub";
    if (source === "upload") return "Deploy from folder";
    return "Deploy";
  })();

  const configureDescription = (() => {
    if (source === "sample") {
      return "This ships the bundled examples/hello sample. It is a test deployment, not your project.";
    }
    if (!isNew) {
      return `You already have “${selectedExisting?.name || resolvedName}”. This ships a new build into that app.`;
    }
    if (source === "cli") {
      return "The CLI is built with the control plane; it is not installed globally.";
    }
    return "Requires a Dockerfile (or baks.toml) at the project root.";
  })();

  const primaryCta = busy
    ? "Starting…"
    : !isNew
      ? `Redeploy ${resolvedName}`
      : source === "sample"
        ? "Run test deployment"
        : "Deploy";

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className="max-w-xl"
        aria-describedby="deploy-wizard-desc"
      >
        <DialogHeader>
          <DialogTitle>
            {phase === "source" ? "Deploy an app" : configureTitle}
          </DialogTitle>
          <DialogDescription
            id="deploy-wizard-desc"
            className="text-foreground/70"
          >
            {phase === "source"
              ? "Ship your own code from GitHub, a local folder, or the CLI. The hello sample is only for a test deployment."
              : configureDescription}
          </DialogDescription>
        </DialogHeader>

        {phase === "source" ? (
          <div className="space-y-4">
            <div className="grid gap-2 sm:grid-cols-3">
              <SourceCard
                icon={FolderGit2Icon}
                title="GitHub"
                description="Authorize, pick a repo, deploy."
                onClick={() => chooseSource("github")}
                disabled={disabled}
              />
              <SourceCard
                icon={FolderUpIcon}
                title="Upload"
                description="Folder or .tar.gz, up to 64 MiB."
                onClick={() => chooseSource("upload")}
                disabled={disabled}
              />
              <SourceCard
                icon={TerminalIcon}
                title="CLI"
                description="From this machine after bootstrap."
                onClick={() => chooseSource("cli")}
                disabled={disabled}
                selected={source === "cli"}
              />
            </div>

            {source === "cli" ? (
              <div className="space-y-3 rounded-xl border border-hairline bg-well/80 p-3">
                <p className="text-xs leading-relaxed text-muted-foreground">
                  <code className="font-mono text-[11px]">baks</code> is not on
                  PATH for everyone. Build it with the control plane, then deploy
                  from a directory that has a Dockerfile.
                </p>
                <CliBlock
                  label="Bootstrap (once)"
                  command={HAPPY_PATH_BOOTSTRAP}
                />
                <CliBlock
                  label="Deploy a local folder"
                  command={HAPPY_PATH_DEPLOY_CLI}
                />
              </div>
            ) : null}

            <button
              type="button"
              disabled={disabled}
              onClick={() => chooseSource("sample")}
              className="flex w-full items-center gap-3 rounded-xl border border-dashed border-hairline px-3 py-2.5 text-left transition-colors hover:bg-muted/40 disabled:opacity-50"
            >
              <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-secondary text-muted-foreground">
                <FlaskConicalIcon className="size-3.5" aria-hidden />
              </span>
              <span className="min-w-0 flex-1">
                <span className="block text-sm font-medium text-foreground">
                  Try test sample
                </span>
                <span className="block text-[11px] text-muted-foreground">
                  Test deployment of{" "}
                  <span className="font-mono">examples/hello</span> — not your
                  project
                </span>
              </span>
            </button>

            {error ? (
              <p className="text-sm text-status-critical-fg">{error}</p>
            ) : null}

            <div className="flex justify-end">
              <Button
                type="button"
                variant="outline"
                className="rounded-md"
                onClick={() => onOpenChange(false)}
              >
                Cancel
              </Button>
            </div>
          </div>
        ) : null}

        {phase === "configure" && source === "github" ? (
          <div className="space-y-4">
            <button
              type="button"
              className="text-xs text-muted-foreground hover:text-foreground"
              onClick={() => {
                setPhase("source");
                setSource(null);
              }}
            >
              ← Change source
            </button>
            {appPicker}

            {!connected ? (
              <div className="space-y-3 rounded-xl border border-hairline bg-well/80 p-3">
                <p className="text-sm text-foreground">
                  Connect your GitHub account to list repos and deploy.
                </p>
                <div className="flex flex-wrap gap-2">
                  {github?.oauthConfigured ? (
                    <Button
                      size="sm"
                      disabled={oauthBusy || githubBusy}
                      onClick={() => void onOAuth()}
                    >
                      {oauthBusy ? "Redirecting…" : "Connect GitHub"}
                    </Button>
                  ) : null}
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={githubBusy}
                    onClick={() => void onConnectDev()}
                  >
                    Fixture (dev)
                  </Button>
                </div>
                <div className="space-y-1.5 border-t border-hairline pt-3">
                  <label
                    htmlFor="wizard-gh-pat"
                    className="text-xs font-medium text-muted-foreground"
                  >
                    Or paste a personal access token
                  </label>
                  <div className="flex flex-col gap-2 sm:flex-row">
                    <Input
                      id="wizard-gh-pat"
                      type="password"
                      value={patInput}
                      onChange={(e) => setPatInput(e.target.value)}
                      placeholder="ghp_…"
                      autoComplete="off"
                    />
                    <Button
                      size="sm"
                      variant="outline"
                      disabled={githubBusy || !patInput.trim()}
                      onClick={() => void onConnectPAT()}
                    >
                      Connect PAT
                    </Button>
                  </div>
                </div>
              </div>
            ) : (
              <div className="space-y-3">
                <p className="text-xs text-muted-foreground">
                  Connected as{" "}
                  <span className="font-mono text-foreground">
                    @{github?.login}
                  </span>
                  {github?.mode === "dev" ? " · fixture (dev)" : null}
                </p>
                <div className="space-y-1.5">
                  <label className="text-xs font-medium text-muted-foreground">
                    Repository
                  </label>
                  <Combobox
                    options={repos.map((r) => ({
                      value: r.full_name,
                      label: r.full_name,
                      description: r.private ? "private" : "public",
                    }))}
                    value={linkRepo}
                    onValueChange={(fullName) => {
                      setLinkRepo(fullName);
                      const found = repos.find((r) => r.full_name === fullName);
                      if (found?.default_branch) {
                        setLinkBranch(found.default_branch);
                      }
                    }}
                    searchPlaceholder="Search repos…"
                    emptyText="No repos found."
                    aria-label="Repository"
                    trigger={
                      <Button
                        type="button"
                        variant="outline"
                        className="h-9 w-full justify-between font-mono text-xs"
                      >
                        <span className="truncate">
                          {linkRepo || "Select repo"}
                        </span>
                        <ChevronDownIcon className="size-3.5 opacity-50" />
                      </Button>
                    }
                  />
                </div>
                <div className="space-y-1.5">
                  <label
                    htmlFor="wizard-branch"
                    className="text-xs font-medium text-muted-foreground"
                  >
                    Branch
                  </label>
                  <Input
                    id="wizard-branch"
                    value={linkBranch}
                    onChange={(e) => setLinkBranch(e.target.value)}
                    className="font-mono text-xs"
                  />
                </div>
              </div>
            )}

            {error ? (
              <div className="rounded-md border border-status-critical/40 bg-status-critical/40 px-3 py-2 text-sm text-status-critical-fg">
                {error}
              </div>
            ) : null}

            <div className="flex flex-wrap justify-end gap-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
              >
                Cancel
              </Button>
              <Button
                type="button"
                disabled={
                  disabled || busy || !connected || !linkRepo || !resolvedName
                }
                onClick={() => void onDeployGitHub()}
              >
                {busy ? "Starting…" : primaryCta}
              </Button>
            </div>
          </div>
        ) : null}

        {phase === "configure" && source === "upload" ? (
          <div className="space-y-4">
            <button
              type="button"
              className="text-xs text-muted-foreground hover:text-foreground"
              onClick={() => {
                setPhase("source");
                setSource(null);
              }}
            >
              ← Change source
            </button>
            {appPicker}

            <div className="space-y-2 rounded-xl border border-hairline-strong bg-muted/40 p-4">
              <p className="text-sm text-foreground">
                Choose the app folder that contains a{" "}
                <span className="font-mono text-xs">Dockerfile</span> (or{" "}
                <span className="font-mono text-xs">baks.toml</span>), not the
                whole repo.
              </p>
              <p className="text-[11px] text-foreground/70">
                Example: <span className="font-mono">examples/hello</span>. Max{" "}
                {DEPLOY_UPLOAD_MAX_BYTES / (1024 * 1024)} MiB. Skips{" "}
                <span className="font-mono">.git</span>,{" "}
                <span className="font-mono">node_modules</span>,{" "}
                <span className="font-mono">.next</span>,{" "}
                <span className="font-mono">bin</span>.
              </p>
              <div className="flex flex-wrap gap-2 pt-1">
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  className="border-hairline-strong bg-card"
                  disabled={packBusy}
                  onClick={() => folderInputRef.current?.click()}
                >
                  {packBusy ? "Packing…" : "Choose folder"}
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  className="border-hairline-strong bg-card"
                  onClick={() => archiveInputRef.current?.click()}
                >
                  Choose .tar.gz
                </Button>
              </div>
              <input
                ref={folderInputRef}
                type="file"
                className="hidden"
                multiple
                {...({
                  webkitdirectory: "",
                  directory: "",
                } as React.InputHTMLAttributes<HTMLInputElement>)}
                onChange={(e) => void onFolderPicked(e.target.files)}
              />
              <input
                ref={archiveInputRef}
                type="file"
                className="hidden"
                accept=".tar.gz,.tgz,application/gzip"
                onChange={(e) =>
                  void onArchivePicked(e.target.files?.[0] || null)
                }
              />
              {uploadLabel ? (
                <p className="rounded-md border border-status-good/40 bg-status-good/30 px-2.5 py-1.5 font-mono text-[11px] text-foreground">
                  Ready · {uploadLabel}
                </p>
              ) : null}
            </div>

            <div className="space-y-1.5">
              <label
                htmlFor="deploy-env-upload"
                className="text-xs font-medium text-foreground/80"
              >
                Env vars (optional)
              </label>
              <textarea
                id="deploy-env-upload"
                value={envText}
                onChange={(e) => setEnvText(e.target.value)}
                rows={2}
                placeholder={"KEY=value"}
                className="flex w-full rounded-md border border-hairline-strong bg-muted/60 px-3 py-2 font-mono text-sm text-foreground outline-none placeholder:text-foreground/40 focus-visible:ring-[3px] focus-visible:ring-ring/50"
              />
            </div>

            {error ? (
              <div className="rounded-md border border-status-critical/40 bg-status-critical/40 px-3 py-2 text-sm text-status-critical-fg">
                {error}
              </div>
            ) : null}

            <div className="flex flex-wrap justify-end gap-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
              >
                Cancel
              </Button>
              <Button
                type="button"
                disabled={
                  disabled || busy || packBusy || !uploadBlob || !resolvedName
                }
                onClick={() => void onDeployUpload()}
              >
                {busy ? "Uploading…" : primaryCta}
              </Button>
            </div>
          </div>
        ) : null}

        {phase === "configure" && source === "sample" ? (
          <div className="space-y-4">
            <button
              type="button"
              className="text-xs text-muted-foreground hover:text-foreground"
              onClick={() => {
                setPhase("source");
                setSource(null);
                setIsTestDeploy(false);
              }}
            >
              ← Change source
            </button>
            <div className="rounded-xl border border-hairline bg-well/80 px-3 py-2.5">
              <p className="text-sm font-medium text-foreground">
                Test deployment
              </p>
              <p className="mt-1 text-xs leading-relaxed text-muted-foreground">
                Ships the bundled{" "}
                <span className="font-mono">examples/hello</span> Go sample.
                Use GitHub or Upload for your real project.
              </p>
            </div>
            {appPicker}
            <div className="space-y-1.5">
              <label
                htmlFor="deploy-env-sample"
                className="text-xs font-medium text-muted-foreground"
              >
                Env vars (optional)
              </label>
              <textarea
                id="deploy-env-sample"
                value={envText}
                onChange={(e) => setEnvText(e.target.value)}
                rows={2}
                placeholder={"GREETING=test deploy"}
                className="flex w-full rounded-md border border-input bg-secondary/80 px-3 py-2 font-mono text-sm outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
              />
            </div>
            {error ? (
              <div className="rounded-md border border-status-critical/40 bg-status-critical/40 px-3 py-2 text-sm text-status-critical-fg">
                {error}
              </div>
            ) : null}
            <div className="flex flex-wrap justify-end gap-2">
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
              >
                Cancel
              </Button>
              <Button
                type="button"
                disabled={disabled || busy || !resolvedName}
                onClick={() => void onDeploySample()}
              >
                {busy ? "Starting…" : primaryCta}
              </Button>
            </div>
          </div>
        ) : null}

        {phase === "progress" || phase === "done" ? (
          <div className="space-y-4">
            {isTestDeploy ? (
              <p className="rounded-md bg-well px-2.5 py-1.5 text-[11px] text-muted-foreground ring-1 ring-hairline">
                Test deployment · sample{" "}
                <span className="font-mono">examples/hello</span>
              </p>
            ) : null}
            <PercentMeter
              value={overallPercent}
              label="Deploy progress"
              detail={
                deploy?.status
                  ? `step ${Math.min(step + 1, PROGRESS_STEPS.length)} of ${PROGRESS_STEPS.length}`
                  : "starting"
              }
              tone={phase === "done" ? "good" : "warn"}
            />

            <ol className="space-y-2" aria-label="Deploy progress">
              {PROGRESS_STEPS.map((label, i) => {
                const active = step === i && phase === "progress";
                const done = step > i || phase === "done";
                const pillStatus = done ? "done" : active ? label : "queued";
                return (
                  <li
                    key={label}
                    className={`flex items-center gap-3 rounded-md px-3 py-2 text-sm ${
                      done
                        ? "bg-status-good/60 text-foreground"
                        : active
                          ? "border border-hairline bg-muted text-foreground"
                          : "text-muted-foreground"
                    }`}
                  >
                    {done ? (
                      <CheckCircle2
                        className="size-4 shrink-0 text-status-good-fg motion-safe:animate-check-pop"
                        aria-hidden
                      />
                    ) : (
                      <span
                        className="inline-flex size-4 shrink-0"
                        aria-hidden
                      />
                    )}
                    <span className="capitalize">{label}</span>
                    <span className="ml-auto">
                      <StatusPill
                        status={pillStatus}
                        label={
                          done
                            ? label === "running" && phase === "done"
                              ? "live"
                              : "done"
                            : active
                              ? "now"
                              : "next"
                        }
                        tone={done ? "good" : active ? "warn" : "neutral"}
                        spinning={active}
                      />
                    </span>
                  </li>
                );
              })}
            </ol>

            {deploy?.message ? (
              <p className="font-mono text-xs text-muted-foreground">
                {deploy.message}
              </p>
            ) : null}

            {phase === "done" && openPrimary ? (
              <div className="space-y-3 rounded-lg border border-status-good/50 bg-status-good/40 p-4">
                <div className="flex items-center gap-2">
                  <StatusPill status="live" label="live" />
                  <p className="text-base font-medium text-foreground">
                    {resolvedName} is live
                    {isTestDeploy ? " (test)" : ""}
                  </p>
                </div>
                <Button asChild size="lg" className="w-full rounded-md">
                  <a href={openPrimary} target="_blank" rel="noreferrer">
                    Open URL
                  </a>
                </Button>
                <p className="font-mono text-[11px] text-muted-foreground">
                  {openPrimary}
                </p>
                <div>
                  <button
                    type="button"
                    className="inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground"
                    aria-expanded={tlsOpen}
                    onClick={() => setTlsOpen((v) => !v)}
                  >
                    <ChevronDownIcon
                      aria-hidden="true"
                      className={cn(
                        "size-3.5 transition-transform",
                        tlsOpen ? "rotate-0" : "-rotate-90",
                      )}
                    />
                    HTTPS / TLS tip
                  </button>
                  {tlsOpen ? (
                    <div className="mt-2 space-y-2 border-t border-hairline pt-3">
                      {httpUrl && url && httpUrl !== url ? (
                        <Button
                          asChild
                          size="sm"
                          variant="outline"
                          className="rounded-md"
                        >
                          <a href={url} target="_blank" rel="noreferrer">
                            Open HTTPS
                          </a>
                        </Button>
                      ) : null}
                      <p className="text-xs leading-relaxed text-muted-foreground">
                        HTTP opens without a browser cert warning. HTTPS uses
                        the local Caddy CA - probe with{" "}
                        <code className="font-mono">{trustTip}</code>.
                      </p>
                      <Button
                        type="button"
                        size="sm"
                        variant="ghost"
                        className="rounded-md"
                        onClick={() => copyText(trustTip)}
                      >
                        Copy TLS tip
                      </Button>
                    </div>
                  ) : null}
                </div>
              </div>
            ) : (
              <p className="text-sm text-muted-foreground">
                {isTestDeploy
                  ? "Building the test sample image. Usually under a minute."
                  : "Building your image. This usually takes under a minute."}
              </p>
            )}

            <div className="flex justify-end">
              <Button
                type="button"
                variant="outline"
                className="rounded-md"
                onClick={() => onOpenChange(false)}
              >
                {phase === "done" ? "Close" : "Hide"}
              </Button>
            </div>
          </div>
        ) : null}
      </DialogContent>
    </Dialog>
  );
}

function SourceCard({
  icon: Icon,
  title,
  description,
  onClick,
  disabled,
  selected,
}: {
  icon: React.ComponentType<{ className?: string; "aria-hidden"?: boolean }>;
  title: string;
  description: string;
  onClick: () => void;
  disabled?: boolean;
  selected?: boolean;
}) {
  return (
    <button
      type="button"
      disabled={disabled}
      onClick={onClick}
      className={cn(
        "flex flex-col items-start gap-2 rounded-xl border border-hairline-strong bg-muted/50 p-3 text-left transition-colors hover:bg-muted/80 disabled:opacity-50",
        selected && "ring-1 ring-hairline-strong bg-muted/80",
      )}
    >
      <span className="flex size-8 items-center justify-center rounded-md bg-card text-foreground/80 ring-1 ring-hairline">
        <Icon className="size-3.5" aria-hidden />
      </span>
      <span className="text-sm font-medium text-foreground">{title}</span>
      <span className="text-[11px] leading-snug text-foreground/65">
        {description}
      </span>
    </button>
  );
}

function CliBlock({ label, command }: { label: string; command: string }) {
  return (
    <div>
      <p className="mb-1 text-[11px] font-medium text-muted-foreground">
        {label}
      </p>
      <div className="flex items-start gap-2 rounded-md border border-hairline bg-card px-2.5 py-2">
        <code className="min-w-0 flex-1 break-all font-mono text-[11px] text-foreground">
          {command}
        </code>
        <Button
          type="button"
          size="sm"
          variant="ghost"
          className="h-7 shrink-0"
          onClick={() => copyText(command)}
        >
          Copy
        </Button>
      </div>
    </div>
  );
}
