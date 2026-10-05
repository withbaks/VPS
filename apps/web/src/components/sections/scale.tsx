"use client";

import { LayersIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";
import { PhaseEmptyState } from "@/components/dashboard/happy-path";

const fieldClass =
  "h-8 w-full rounded-md border border-hairline-strong bg-card px-2.5 font-mono text-sm text-foreground outline-none focus-visible:ring-[3px] focus-visible:ring-ring/40";

export function ScaleSection() {
  const {
    selectedApp,
    status,
    scaleInput,
    setScaleInput,
    scaleService,
    setScaleService,
    scaleBusy,
    agentConnected,
    onScale,
    firstRun,
    setWizardOpen,
  } = useDashboard();

  const replicas =
    selectedApp?.replicas && selectedApp.replicas > 0
      ? selectedApp.replicas
      : 1;

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Scale"
        description="Run N container replicas. Caddy round-robins traffic across upstream ports."
        appSelect
        badge={
          selectedApp ? (
            <Badge
              variant="outline"
              className="rounded-sm font-mono text-[11px]"
            >
              ×{replicas}
            </Badge>
          ) : null
        }
      />

      {!selectedApp ? (
        <PhaseEmptyState
          firstRun={firstRun}
          onDeployClick={() => setWizardOpen(true)}
          deployDisabled={!agentConnected}
        />
      ) : (
        <section className="max-w-lg glass-panel overflow-hidden rounded-xl">
          <div className="flex items-center gap-2 border-b border-hairline px-3 py-2.5">
            <LayersIcon
              aria-hidden="true"
              className="size-4 text-muted-foreground"
            />
            <p className="text-sm font-medium text-foreground">Replicas</p>
          </div>

          <div className="space-y-4 p-3">
            <div className="flex flex-wrap items-end gap-2">
              <div className="w-24 space-y-1">
                <label
                  htmlFor="scale-replicas"
                  className="text-xs font-medium text-muted-foreground"
                >
                  Count
                </label>
                <input
                  id="scale-replicas"
                  type="number"
                  min={1}
                  max={status?.scaling?.maxReplicas ?? 16}
                  value={scaleInput}
                  onChange={(e) => setScaleInput(e.target.value)}
                  className={fieldClass}
                />
              </div>
              {selectedApp.services && selectedApp.services.length > 0 ? (
                <div className="min-w-[8rem] flex-1 space-y-1">
                  <label
                    htmlFor="scale-service"
                    className="text-xs font-medium text-muted-foreground"
                  >
                    Service
                  </label>
                  <select
                    id="scale-service"
                    value={scaleService}
                    onChange={(e) => setScaleService(e.target.value)}
                    className={fieldClass}
                  >
                    {selectedApp.services.map(
                      (svc: { name: string; primary?: boolean }) => (
                        <option key={svc.name} value={svc.name}>
                          {svc.name}
                          {svc.primary ? " ★" : ""}
                        </option>
                      ),
                    )}
                  </select>
                </div>
              ) : null}
              <Button
                size="sm"
                disabled={scaleBusy || !agentConnected}
                onClick={() => void onScale()}
              >
                {scaleBusy ? "Scaling…" : "Apply"}
              </Button>
            </div>

            <dl className="space-y-1.5 rounded-lg bg-well px-3 py-2.5 text-xs ring-1 ring-hairline">
              <div className="flex justify-between gap-3">
                <dt className="text-muted-foreground">Current</dt>
                <dd className="font-mono text-foreground">×{replicas}</dd>
              </div>
              {selectedApp.replicaPorts &&
              selectedApp.replicaPorts.length > 0 ? (
                <div className="flex justify-between gap-3">
                  <dt className="text-muted-foreground">Upstreams</dt>
                  <dd className="font-mono text-foreground">
                    {selectedApp.replicaPorts.join(", ")}
                  </dd>
                </div>
              ) : selectedApp.hostPort ? (
                <div className="flex justify-between gap-3">
                  <dt className="text-muted-foreground">Port</dt>
                  <dd className="font-mono text-foreground">
                    {selectedApp.hostPort}
                  </dd>
                </div>
              ) : null}
              <div className="flex justify-between gap-3 border-t border-hairline pt-1.5">
                <dt className="text-muted-foreground">CLI</dt>
                <dd className="truncate font-mono text-foreground">
                  baks scale {selectedApp.slug} --replicas {scaleInput || "N"}
                  {scaleService ? ` --service ${scaleService}` : ""}
                </dd>
              </div>
            </dl>
          </div>
        </section>
      )}
    </div>
  );
}
