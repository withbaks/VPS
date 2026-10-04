"use client";

import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";

export function LogsSection() {
  const {
    selectedApp, selectedSlug, canRollback, rollbackBusy, onRollback, actionMsg, domainInput, setDomainInput, domainBusy, onAttachDomain, logService, setLogService, logs, logsHint, logsError, logsLoading,
  } = useDashboard();

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Logs"
        description="Tail container logs through the agent and restore the previous image when needed."
      />
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            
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
            <p className="mt-3 font-mono text-xs text-foreground">{actionMsg}</p>
          ) : null}

          <div className="mt-4 flex flex-col gap-2 sm:flex-row sm:items-center">
            <input
              type="text"
              value={domainInput}
              onChange={(e) => setDomainInput(e.target.value)}
              placeholder="custom.example.com"
              disabled={!selectedApp || domainBusy}
              className="w-full rounded-md border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/30 focus:ring-2 sm:max-w-xs"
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
                className="rounded-md border border-border bg-background px-2 py-1.5 font-mono text-xs text-foreground"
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

          <div className="mt-4 overflow-hidden rounded-lg border border-border bg-foreground">
            <div className="flex items-center justify-between border-b border-background/10 px-3 py-2">
              <span className="font-mono text-xs text-background/70">
                {selectedSlug
                  ? logService
                    ? `baks-${selectedSlug}-${logService}`
                    : selectedApp?.container || `baks-${selectedSlug}`
                  : "no app selected"}
              </span>
              <span className="font-mono text-[11px] text-background/40">
                {logsLoading ? "loading…" : "live poll"}
              </span>
            </div>
            <pre className="max-h-72 overflow-auto p-3 font-mono text-xs leading-relaxed text-background whitespace-pre-wrap">
              {logsError
                ? logsError
                : logs ||
                  logsHint ||
                  (selectedSlug
                    ? "Waiting for log lines…"
                    : "Select an app to view logs.")}
            </pre>
          </div>
    </div>
  );
}
