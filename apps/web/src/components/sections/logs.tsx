"use client";

import {
  RotateCcwIcon,
  TerminalIcon,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";
import { PhaseEmptyState } from "@/components/dashboard/happy-path";
import { cn } from "cn";

const fieldClass =
  "h-8 rounded-md border border-hairline-strong bg-card px-2.5 font-mono text-sm text-foreground outline-none focus-visible:ring-[3px] focus-visible:ring-ring/40";

function isOpsActionMsg(msg: string) {
  return !/^Signed in as /i.test(msg);
}

export function LogsSection() {
  const {
    selectedApp,
    selectedSlug,
    canRollback,
    rollbackBusy,
    onRollback,
    actionMsg,
    logService,
    setLogService,
    logs,
    logsHint,
    logsError,
    logsLoading,
    firstRun,
    setWizardOpen,
    agentConnected,
  } = useDashboard();

  const containerLabel = selectedSlug
    ? logService
      ? `baks-${selectedSlug}-${logService}`
      : selectedApp?.container || `baks-${selectedSlug}`
    : "no app selected";

  const emptyBody =
    !logsError &&
    !logs &&
    (logsHint ||
      (selectedSlug
        ? "Waiting for log lines…"
        : "Pick an app in the header, or deploy one from Apps."));

  const showEmptyPanel =
    Boolean(emptyBody) &&
    /no container|deploy the app|waiting for log|pick an app/i.test(
      String(emptyBody),
    );

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Logs"
        description="Live container output and one-click rollback to the previous image."
        appSelect
      />

      {!selectedApp ? (
        <PhaseEmptyState
          firstRun={firstRun}
          onDeployClick={() => setWizardOpen(true)}
          deployDisabled={!agentConnected}
        />
      ) : (
        <section className="glass-panel overflow-hidden rounded-xl">
          <div className="flex flex-col gap-2 border-b border-hairline bg-well/50 px-3 py-2.5 sm:flex-row sm:flex-wrap sm:items-center">
            {selectedApp.services && selectedApp.services.length > 0 ? (
              <div className="flex min-w-0 flex-1 items-center gap-2">
                <label
                  htmlFor="log-service"
                  className="shrink-0 text-xs font-medium text-muted-foreground"
                >
                  Service
                </label>
                <select
                  id="log-service"
                  value={logService}
                  onChange={(e) => setLogService(e.target.value)}
                  className={cn(fieldClass, "min-w-0 flex-1 sm:max-w-[14rem]")}
                >
                  <option value="">
                    primary ({selectedApp.container || "default"})
                  </option>
                  {selectedApp.services.map((svc) => (
                    <option key={svc.name} value={svc.name}>
                      {svc.name}
                      {svc.public ? " · public" : " · private"}
                    </option>
                  ))}
                </select>
              </div>
            ) : (
              <span className="min-w-0 truncate font-mono text-[11px] text-muted-foreground">
                {containerLabel}
              </span>
            )}

            <div className="flex flex-wrap items-center gap-2 sm:ml-auto">
              <span className="text-xs text-muted-foreground">
                {canRollback
                  ? "Previous image ready"
                  : "Deploy twice to unlock rollback"}
              </span>
              <Button
                size="sm"
                variant="outline"
                disabled={!canRollback || rollbackBusy}
                onClick={() => void onRollback()}
              >
                <RotateCcwIcon aria-hidden="true" className="size-3.5" />
                {rollbackBusy ? "Rolling back…" : "Rollback"}
              </Button>
            </div>
          </div>

          {actionMsg && isOpsActionMsg(actionMsg) ? (
            <p
              className="border-b border-hairline px-3 py-2 font-mono text-[11px] text-foreground"
              role="status"
              aria-live="polite"
            >
              {actionMsg}
            </p>
          ) : null}

          <div className="bg-[#141414] text-[#e8e4df]">
            <div className="flex items-center justify-between border-b border-white/10 px-3 py-2">
              <span className="inline-flex min-w-0 items-center gap-1.5 truncate font-mono text-[11px] text-white/55">
                <TerminalIcon aria-hidden="true" className="size-3.5 shrink-0" />
                <span className="truncate">{containerLabel}</span>
              </span>
              <span className="font-mono text-[11px] text-white/35">
                {logsLoading ? "loading…" : "live poll"}
              </span>
            </div>

            {logsError ? (
              <pre
                className="max-h-[28rem] overflow-auto p-4 font-mono text-xs leading-relaxed text-red-300 whitespace-pre-wrap"
                role="alert"
                aria-live="assertive"
              >
                {logsError}
              </pre>
            ) : showEmptyPanel ? (
              <div className="flex min-h-48 flex-col items-center justify-center gap-3 px-4 py-10 text-center">
                <span className="flex size-10 items-center justify-center rounded-xl bg-white/8 ring-1 ring-white/10">
                  <TerminalIcon
                    aria-hidden="true"
                    className="size-5 text-white/55"
                  />
                </span>
                <div className="max-w-sm space-y-1">
                  <p className="text-sm font-semibold text-white">
                    No logs yet
                  </p>
                  <p className="text-xs leading-relaxed text-white/55">
                    {/no container|deploy the app/i.test(String(emptyBody))
                      ? "This app has no running container. Deploy or fix the last rollout, then logs will stream here."
                      : "Waiting for the first log lines from the agent."}
                  </p>
                </div>
                {/no container|deploy the app/i.test(String(emptyBody)) ? (
                  <Button
                    size="sm"
                    disabled={!agentConnected}
                    onClick={() => setWizardOpen(true)}
                  >
                    Deploy app
                  </Button>
                ) : null}
              </div>
            ) : (
              <pre className="max-h-[28rem] min-h-48 overflow-auto p-4 font-mono text-xs leading-relaxed whitespace-pre-wrap text-[#e8e4df]">
                {logs || emptyBody}
              </pre>
            )}
          </div>
        </section>
      )}
    </div>
  );
}
