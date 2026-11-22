"use client";

import { AppWindowIcon, RocketIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { StatusPill } from "@/components/dashboard/status-pill";
import {
  AGENT_HINT,
  BOOTSTRAP_HINT,
  type FirstRunState,
} from "@/components/dashboard/first-run";
import { cn } from "cn";

/** Shared day-one ladder used by Overview + Apps empty states. */
export const HAPPY_PATH_LOGIN =
  "./bin/baks login --email you@example.com --name You";
export const HAPPY_PATH_BOOTSTRAP = "make bootstrap";
export const HAPPY_PATH_DEPLOY =
  "./bin/baks deploy --name hello --dir examples/hello";
export const HAPPY_PATH_DEPLOY_CLI =
  "./bin/baks deploy --name my-app --dir .";
export const HAPPY_PATH_OPEN = "open http://hello.localhost:43181";
export const HAPPY_PATH_OPEN_HTTPS = "https://hello.localhost:43180";
export const HAPPY_PATH_TRUST =
  "curl -k https://hello.localhost:43180";

export function copyText(text: string) {
  return navigator.clipboard?.writeText(text).catch(() => undefined);
}

const CHECKLIST = [
  {
    id: 1,
    title: "Control plane",
    hint: BOOTSTRAP_HINT,
  },
  {
    id: 2,
    title: "Agent connected",
    hint: AGENT_HINT,
  },
  {
    id: 3,
    title: "Deploy test sample (hello)",
    hint: HAPPY_PATH_DEPLOY,
  },
  {
    id: 4,
    title: "Open app URL",
    hint: HAPPY_PATH_OPEN,
  },
] as const;

export function FirstRunChecklist({
  firstRun,
  teamSlug,
  onDeployClick,
  deployDisabled,
  openUrl,
}: {
  firstRun: FirstRunState;
  teamSlug?: string;
  onDeployClick?: () => void;
  deployDisabled?: boolean;
  openUrl?: string | null;
}) {
  function runPrimary() {
    const cta = firstRun.primaryCta;
    if (cta.action === "deploy") {
      onDeployClick?.();
      return;
    }
    if (cta.action === "copy_bootstrap") {
      void copyText(BOOTSTRAP_HINT);
      return;
    }
    if (cta.action === "copy_agent") {
      void copyText(AGENT_HINT);
      return;
    }
    if (cta.action === "open_url" && (cta.href || openUrl)) {
      window.open(cta.href || openUrl || "", "_blank", "noopener,noreferrer");
    }
  }

  const primaryDisabled =
    firstRun.primaryCta.disabled ||
    (firstRun.primaryCta.action === "deploy" && deployDisabled);

  return (
    <div className="grid min-w-0 gap-4 md:grid-cols-[1.2fr_1fr]">
      <div className="glass-panel rounded-xl px-4 py-4">
        <div className="flex items-center gap-2">
          <p className="text-xs font-medium text-muted-foreground">Next step</p>
          <span className="rounded-sm bg-card px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground ring-1 ring-hairline">
            {firstRun.stepIndex}/4
          </span>
        </div>
        <h2 className="mt-1 text-xl font-semibold tracking-tight text-foreground">
          {firstRun.title}
        </h2>
        <p className="mt-2 max-w-xl text-sm leading-relaxed text-muted-foreground">
          {firstRun.description}
        </p>
        {firstRun.phase === "wrong_team" && teamSlug ? (
          <p className="mt-3 max-w-xl rounded-lg border border-hairline bg-card px-3 py-2 text-sm text-foreground">
            Viewing team{" "}
            <span className="font-mono text-xs">{teamSlug}</span>. Switch team
            in the header if your apps live elsewhere.
          </p>
        ) : null}
        <div className="mt-4 flex flex-wrap gap-2">
          {firstRun.primaryCta.action !== "none" ? (
            <Button onClick={runPrimary} disabled={primaryDisabled}>
              {firstRun.primaryCta.label}
            </Button>
          ) : null}
          {firstRun.phase === "ready_to_deploy" ||
          firstRun.phase === "wrong_team" ? (
            <Button
              variant="outline"
              onClick={() => void copyText(HAPPY_PATH_DEPLOY)}
            >
              Copy CLI deploy
            </Button>
          ) : null}
          {firstRun.phase === "stack_down" ? (
            <Button
              variant="outline"
              onClick={() => void copyText(BOOTSTRAP_HINT)}
            >
              Copy doctor hint
            </Button>
          ) : null}
        </div>
      </div>

      <ol className="space-y-2">
        {CHECKLIST.map((step) => {
          const done = firstRun.stepIndex > step.id;
          const current = firstRun.stepIndex === step.id;
          return (
            <li
              key={step.id}
              className={cn(
                "flex items-start gap-3 rounded-lg border px-3 py-2.5",
                current
                  ? "border-brand/30 bg-brand-soft/50 backdrop-blur-sm"
                  : "glass-panel",
              )}
            >
              <span
                className={cn(
                  "mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-sm text-[11px] font-semibold",
                  done
                    ? "bg-status-good text-status-good-fg"
                    : current
                      ? "bg-primary text-primary-foreground"
                      : "bg-muted text-muted-foreground",
                )}
              >
                {done ? "✓" : step.id}
              </span>
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <p
                    className={cn(
                      "text-sm",
                      current
                        ? "font-semibold text-foreground"
                        : "font-medium text-foreground",
                    )}
                  >
                    {step.title}
                  </p>
                  {done ? <StatusPill status="ok" label="done" /> : null}
                  {current ? (
                    <StatusPill status="pending" label="now" tone="warn" />
                  ) : null}
                </div>
                {current ? (
                  <p className="mt-1 break-all font-mono text-[11px] text-muted-foreground">
                    {step.hint}
                  </p>
                ) : null}
              </div>
            </li>
          );
        })}
      </ol>
    </div>
  );
}

/** Compact phase placeholder for secondary pages (Logs, Secrets, …). */
export function PhaseEmptyState({
  firstRun,
  onDeployClick,
  deployDisabled,
}: {
  firstRun: FirstRunState;
  onDeployClick?: () => void;
  deployDisabled?: boolean;
}) {
  if (firstRun.hasApps) {
    return (
      <EmptyState
        icon={AppWindowIcon}
        title="Pick an app"
        description="Choose an app in the header, or open Apps to deploy another one."
        actions={
          onDeployClick ? (
            <Button
              size="sm"
              disabled={deployDisabled}
              onClick={onDeployClick}
            >
              Deploy app
            </Button>
          ) : null
        }
      />
    );
  }

  return (
    <EmptyState
      icon={RocketIcon}
      title={firstRun.title}
      description={firstRun.description}
      actions={
        <>
          {firstRun.primaryCta.action === "deploy" ? (
            <Button
              size="sm"
              disabled={deployDisabled}
              onClick={onDeployClick}
            >
              {firstRun.primaryCta.label}
            </Button>
          ) : null}
          {firstRun.primaryCta.action === "copy_bootstrap" ? (
            <Button
              size="sm"
              onClick={() => void copyText(BOOTSTRAP_HINT)}
            >
              {firstRun.primaryCta.label}
            </Button>
          ) : null}
          {firstRun.primaryCta.action === "copy_agent" ? (
            <Button size="sm" onClick={() => void copyText(AGENT_HINT)}>
              {firstRun.primaryCta.label}
            </Button>
          ) : null}
        </>
      }
    />
  );
}

/** @deprecated Prefer FirstRunChecklist. Kept for any remaining call sites. */
export function HappyPathLadder({
  title = "No apps yet",
  teamSlug,
  showWrongTeamHint,
  onDeployClick,
}: {
  title?: string;
  teamSlug?: string;
  showWrongTeamHint?: boolean;
  onDeployClick?: () => void;
}) {
  return (
    <EmptyState
      icon={RocketIcon}
      title={title}
      description="Deploy a test sample (bundled hello), or ship your own code from GitHub / CLI."
      actions={
        <>
          {onDeployClick ? (
            <Button size="sm" onClick={onDeployClick}>
              Deploy test sample
            </Button>
          ) : null}
          <Button
            size="sm"
            variant="outline"
            onClick={() => void copyText(HAPPY_PATH_DEPLOY)}
          >
            Copy CLI deploy
          </Button>
        </>
      }
    >
      {showWrongTeamHint ? (
        <p className="mt-3 max-w-lg rounded-lg border border-hairline bg-card px-3 py-2 text-left text-sm text-foreground">
          You are viewing team{" "}
          <span className="font-mono">{teamSlug || "personal"}</span>. Switch
          team in the header if apps live elsewhere.
        </p>
      ) : null}
    </EmptyState>
  );
}
