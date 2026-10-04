"use client";

import * as React from "react";
import { Button } from "@/components/ui/button";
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
import {
  deployExample,
  fetchDeploy,
  preferredOpenURL,
  type DeployRecord,
} from "@/lib/api";

const PROGRESS_STEPS = ["queued", "building", "running"] as const;

function progressIndex(status: string): number {
  const s = status.toLowerCase();
  if (s === "running" || s === "succeeded" || s === "success" || s === "live") {
    return 2;
  }
  if (s === "building" || s === "deploying" || s === "pulling" || s === "starting") {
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
  const [appName, setAppName] = React.useState("hello");
  const [envText, setEnvText] = React.useState("");
  const [busy, setBusy] = React.useState(false);
  const [error, setError] = React.useState("");
  const [deploy, setDeploy] = React.useState<DeployRecord | null>(null);
  const [url, setUrl] = React.useState("");
  const [httpUrl, setHttpUrl] = React.useState("");
  const [trustTip, setTrustTip] = React.useState(HAPPY_PATH_TRUST);
  const [phase, setPhase] = React.useState<"form" | "progress" | "done">("form");

  React.useEffect(() => {
    if (!open) {
      setBusy(false);
      setError("");
      setDeploy(null);
      setUrl("");
      setHttpUrl("");
      setTrustTip(HAPPY_PATH_TRUST);
      setPhase("form");
      setAppName("hello");
      setEnvText("");
    }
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
          const slug = appName.trim() || "hello";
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
          setError(err instanceof Error ? err.message : "Could not poll deploy");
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
  }, [phase, deploy?.id, appName, onSuccess, url, httpUrl]);

  async function onDeploy() {
    setBusy(true);
    setError("");
    try {
      const res = await deployExample({
        appName: appName.trim() || "hello",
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

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-lg" aria-describedby="deploy-wizard-desc">
        <DialogHeader>
          <DialogTitle>Deploy an app</DialogTitle>
          <DialogDescription id="deploy-wizard-desc">
            Ship the bundled hello example from the dashboard. No CLI upload
            required for this path.
          </DialogDescription>
        </DialogHeader>

        {phase === "form" ? (
          <div className="space-y-4">
            <fieldset className="space-y-2">
              <legend className="text-xs font-medium text-muted-foreground">
                Source
              </legend>
              <div className="rounded-md border border-border bg-muted/40 px-3 py-2">
                <p className="text-sm font-medium text-foreground">
                  Example hello (one click)
                </p>
                <p className="mt-0.5 font-mono text-[11px] text-muted-foreground">
                  examples/hello · bundled on the control plane
                </p>
              </div>
              <div className="rounded-md border border-dashed border-border px-3 py-2">
                <p className="text-xs font-medium text-foreground">
                  Deploy from CLI (fallback)
                </p>
                <code className="mt-1 block font-mono text-[11px] text-muted-foreground">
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
            </fieldset>

            <div className="space-y-1.5">
              <label
                htmlFor="deploy-app-name"
                className="text-xs font-medium text-muted-foreground"
              >
                App name
              </label>
              <Input
                id="deploy-app-name"
                value={appName}
                onChange={(e) => setAppName(e.target.value)}
                placeholder="hello"
                autoComplete="off"
                aria-required="true"
              />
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
                className="flex w-full rounded-md border border-input bg-card px-3 py-2 font-mono text-sm text-foreground outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30"
              />
            </div>

            {error ? (
              <p className="rounded-md border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm text-destructive">
                {error}
              </p>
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
                disabled={disabled || busy || !appName.trim()}
                onClick={() => void onDeploy()}
              >
                {busy ? "Starting..." : "Deploy example hello"}
              </Button>
            </div>
          </div>
        ) : null}

        {phase === "progress" || phase === "done" ? (
          <div className="space-y-4">
            <ol className="space-y-2" aria-label="Deploy progress">
              {PROGRESS_STEPS.map((label, i) => {
                const active = step === i && phase === "progress";
                const done = step > i || phase === "done";
                return (
                  <li
                    key={label}
                    className={`flex items-center gap-3 rounded-md px-3 py-2 text-sm ${
                      done
                        ? "bg-secondary text-foreground"
                        : active
                          ? "border border-border bg-muted text-foreground"
                          : "text-muted-foreground"
                    }`}
                  >
                    <span className="font-mono text-[11px] uppercase tracking-wide">
                      {done ? "done" : active ? "now" : "next"}
                    </span>
                    <span className="capitalize">{label}</span>
                    {label === "running" && phase === "done" ? (
                      <span className="ml-auto font-mono text-[11px]">live</span>
                    ) : null}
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
              <div className="space-y-3 rounded-lg border border-border bg-muted/50 p-4">
                <p className="text-base font-medium text-foreground">
                  App is live
                </p>
                <Button asChild size="lg" className="w-full rounded-md">
                  <a href={openPrimary} target="_blank" rel="noreferrer">
                    Open URL
                  </a>
                </Button>
                <p className="font-mono text-[11px] text-muted-foreground">
                  {openPrimary}
                </p>
                {httpUrl && url && httpUrl !== url ? (
                  <div className="space-y-2 border-t border-border pt-3">
                    <Button asChild size="sm" variant="outline" className="rounded-md">
                      <a href={url} target="_blank" rel="noreferrer">
                        Open HTTPS
                      </a>
                    </Button>
                    <p className="text-xs leading-relaxed text-muted-foreground">
                      HTTP opens without a browser cert warning. HTTPS uses the
                      local Caddy CA - probe with{" "}
                      <code className="font-mono">{trustTip}</code> or trust
                      the CA under BAKS_AGENT_HOME.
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
                ) : (
                  <p className="text-xs leading-relaxed text-muted-foreground">
                    Browsers may warn on the demo certificate. Probe with{" "}
                    <code className="font-mono">{trustTip}</code>.
                  </p>
                )}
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
