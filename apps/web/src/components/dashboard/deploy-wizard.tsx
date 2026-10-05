"use client";

import * as React from "react";
import {
  AppWindowIcon,
  CheckCircle2,
  ChevronDownIcon,
  PlusIcon,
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
  HAPPY_PATH_DEPLOY,
  HAPPY_PATH_TRUST,
  copyText,
} from "@/components/dashboard/happy-path";
import { useDashboard } from "@/components/dashboard/provider";
import {
  deployExample,
  fetchDeploy,
  preferredOpenURL,
  type DeployRecord,
} from "@/lib/api";
import { StatusPill } from "@/components/dashboard/status-pill";
import { PercentMeter } from "@/components/dashboard/percent-meter";
import { cn } from "cn";

const PROGRESS_STEPS = ["queued", "building", "running"] as const;
const NEW_APP = "__new__";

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

export function DeployWizard({
  open,
  onOpenChange,
  onSuccess,
  disabled,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSuccess?: (result: DeployWizardResult) => void;
  disabled?: boolean;
}) {
  const { apps } = useDashboard();
  const appRows = apps as { id: string; slug: string; name: string }[];

  const [pick, setPick] = React.useState<string>(NEW_APP);
  const [appName, setAppName] = React.useState("hello");
  const [envText, setEnvText] = React.useState("");
  const [cliOpen, setCliOpen] = React.useState(false);
  const [tlsOpen, setTlsOpen] = React.useState(false);
  const [busy, setBusy] = React.useState(false);
  const [error, setError] = React.useState("");
  const [deploy, setDeploy] = React.useState<DeployRecord | null>(null);
  const [url, setUrl] = React.useState("");
  const [httpUrl, setHttpUrl] = React.useState("");
  const [trustTip, setTrustTip] = React.useState(HAPPY_PATH_TRUST);
  const [phase, setPhase] = React.useState<"form" | "progress" | "done">(
    "form",
  );
  const nameInputRef = React.useRef<HTMLInputElement>(null);

  const isNew = pick === NEW_APP;
  const selectedExisting = appRows.find((a) => a.slug === pick);
  const resolvedName = isNew
    ? appName.trim() || "hello"
    : selectedExisting?.slug || pick;

  React.useEffect(() => {
    if (!open) {
      setBusy(false);
      setError("");
      setDeploy(null);
      setUrl("");
      setHttpUrl("");
      setTrustTip(HAPPY_PATH_TRUST);
      setPhase("form");
      setEnvText("");
      setCliOpen(false);
      setTlsOpen(false);
      if (appRows.length > 0) {
        setPick(appRows[0].slug);
        setAppName(appRows[0].slug);
      } else {
        setPick(NEW_APP);
        setAppName("hello");
      }
    }
    // Reset only when dialog opens/closes; ignore apps churn mid-open.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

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
            next.httpUrl ||
            httpUrl ||
            `http://${slug}.localhost:43181`;
          setUrl(httpsUrl);
          setHttpUrl(plainUrl);
          setTrustTip(`curl -k ${httpsUrl}`);
          setPhase("done");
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
          setPhase("form");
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
  }, [phase, deploy?.id, resolvedName, onSuccess, url, httpUrl]);

  function chooseExisting(slug: string) {
    setPick(slug);
    setAppName(slug);
    setError("");
  }

  function chooseNew() {
    setPick(NEW_APP);
    setAppName("hello");
    setError("");
    window.setTimeout(() => nameInputRef.current?.focus(), 0);
  }

  async function onDeploy() {
    setBusy(true);
    setError("");
    try {
      const res = await deployExample({
        appName: resolvedName,
        env: parseEnvLines(envText),
      });
      setDeploy(res.deploy);
      setUrl(res.url || "");
      setHttpUrl(res.httpUrl || preferredOpenURL(res.deploy) || "");
      setTrustTip(res.trustTip || `curl -k ${res.url || ""}`);
      setPhase("progress");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Deploy failed");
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
  const ctaLabel = busy
    ? "Starting..."
    : isNew
      ? "Deploy"
      : "Redeploy";
  const pickTitle = isNew
    ? "New app"
    : selectedExisting?.name || selectedExisting?.slug || pick;
  const pickMeta = isNew
    ? "Enter a name below"
    : selectedExisting?.slug || pick;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-lg" aria-describedby="deploy-wizard-desc">
        <DialogHeader>
          <DialogTitle>Deploy an app</DialogTitle>
          <DialogDescription id="deploy-wizard-desc">
            Pick an app to ship, or create a new one. Uses the bundled hello
            sample under the hood.
          </DialogDescription>
        </DialogHeader>

        {phase === "form" ? (
          <div className="space-y-4">
            <div className="space-y-1.5">
              <label
                id="deploy-app-label"
                className="text-xs font-medium text-muted-foreground"
              >
                App
              </label>
              <Combobox
                options={[
                  ...appRows.map((a) => ({
                    value: a.slug,
                    label: a.name,
                    description: a.slug,
                  })),
                  {
                    value: NEW_APP,
                    label: "New app",
                    description: "Create with a fresh name",
                  },
                ]}
                value={pick}
                onValueChange={(next) => {
                  if (next === NEW_APP) chooseNew();
                  else chooseExisting(next);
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
                    className="h-auto w-full justify-start gap-2.5 rounded-lg px-2.5 py-2 font-normal"
                    aria-labelledby="deploy-app-label"
                  >
                    <span
                      className="flex size-7 shrink-0 items-center justify-center rounded-md bg-secondary text-muted-foreground"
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
                        {pickTitle}
                      </span>
                      <span className="block truncate font-mono text-[10px] text-muted-foreground">
                        {pickMeta}
                      </span>
                    </span>
                    <ChevronDownIcon
                      aria-hidden="true"
                      className="size-3.5 shrink-0 opacity-50"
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
                  placeholder="hello"
                  autoComplete="off"
                  aria-label="New app name"
                  className="mt-1"
                />
              ) : null}

              <p className="text-[11px] text-muted-foreground">
                Source:{" "}
                <span className="font-mono">examples/hello</span>
                <span className="text-muted-foreground/80"> · sample</span>
              </p>
            </div>

            <div className="space-y-1.5">
              <label
                htmlFor="deploy-env"
                className="text-xs font-medium text-muted-foreground"
              >
                Env vars (optional, KEY=VALUE per line)
              </label>
              <textarea
                id="deploy-env"
                value={envText}
                onChange={(e) => setEnvText(e.target.value)}
                rows={3}
                placeholder={"GREETING=shipped from dashboard"}
                className="flex w-full rounded-md border border-input bg-secondary/80 px-3 py-2 font-mono text-sm text-foreground outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50"
              />
            </div>

            <div>
              <button
                type="button"
                className="inline-flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground"
                aria-expanded={cliOpen}
                onClick={() => setCliOpen((v) => !v)}
              >
                <ChevronDownIcon
                  aria-hidden="true"
                  className={cn(
                    "size-3.5 transition-transform",
                    cliOpen ? "rotate-0" : "-rotate-90",
                  )}
                />
                Prefer CLI?
              </button>
              {cliOpen ? (
                <div className="mt-2 rounded-md border border-dashed border-hairline px-3 py-2">
                  <code className="block font-mono text-[11px] text-muted-foreground">
                    {HAPPY_PATH_DEPLOY}
                  </code>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    className="mt-2 rounded-md"
                    onClick={() => copyText(HAPPY_PATH_DEPLOY)}
                  >
                    Copy CLI deploy
                  </Button>
                </div>
              ) : null}
            </div>

            {error ? (
              <div className="space-y-2 rounded-md border border-status-critical/40 bg-status-critical/40 px-3 py-2">
                <StatusPill status="failed" label="failed" />
                <p className="text-sm text-status-critical-fg">{error}</p>
              </div>
            ) : null}

            <div className="flex flex-wrap justify-end gap-2 pt-1">
              <Button
                type="button"
                variant="outline"
                className="rounded-md"
                onClick={() => onOpenChange(false)}
              >
                Cancel
              </Button>
              <Button
                type="button"
                className="rounded-md"
                disabled={disabled || busy || !resolvedName}
                onClick={() => void onDeploy()}
              >
                {ctaLabel}
              </Button>
            </div>
          </div>
        ) : null}

        {phase === "progress" || phase === "done" ? (
          <div className="space-y-4">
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
                Building the example image. This usually takes under a minute.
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
