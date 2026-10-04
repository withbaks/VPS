"use client";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";

export function ScaleSection() {
  const {
    selectedApp, status, scaleInput, setScaleInput, scaleService, setScaleService, scaleBusy, agentConnected, onScale,
  } = useDashboard();

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Scale"
        description="Run N container replicas on this host. Caddy round-robins public traffic across upstream ports."
      />
          <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
            
            {selectedApp ? (
              <Badge variant="outline" className="rounded-md font-mono text-[11px]">
                {selectedApp.slug} · ×
                {selectedApp.replicas && selectedApp.replicas > 0
                  ? selectedApp.replicas
                  : 1}
              </Badge>
            ) : null}
          </div>

          <div className="mt-5 flex flex-col gap-2 sm:flex-row sm:items-center">
            <input
              type="number"
              min={1}
              max={status?.scaling?.maxReplicas ?? 16}
              value={scaleInput}
              onChange={(e) => setScaleInput(e.target.value)}
              className="w-full rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px] sm:w-28"
              aria-label="Replica count"
            />
            {selectedApp?.services && selectedApp.services.length > 0 ? (
              <select
                value={scaleService}
                onChange={(e) => setScaleService(e.target.value)}
                className="w-full rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px] sm:w-40"
              >
                {selectedApp.services.map((svc) => (
                  <option key={svc.name} value={svc.name}>
                    {svc.name}
                    {svc.primary ? " ★" : ""}
                  </option>
                ))}
              </select>
            ) : null}
            <Button
              className="rounded-none bg-primary text-primary-foreground hover:bg-primary/90"
              disabled={!selectedApp || scaleBusy || !agentConnected}
              onClick={() => void onScale()}
            >
              {scaleBusy ? "Scaling…" : "Scale"}
            </Button>
          </div>

          {!selectedApp ? (
            <p className="mt-4 font-mono text-[11px] text-muted-foreground">
              Select an app above to scale replicas.
            </p>
          ) : (
            <div className="mt-4 space-y-2 font-mono text-[11px] text-muted-foreground">
              <p>
                Current: ×
                {selectedApp.replicas && selectedApp.replicas > 0
                  ? selectedApp.replicas
                  : 1}
                {selectedApp.replicaPorts && selectedApp.replicaPorts.length > 0
                  ? ` · upstreams ${selectedApp.replicaPorts.join(", ")}`
                  : selectedApp.hostPort
                    ? ` · port ${selectedApp.hostPort}`
                    : ""}
              </p>
              <p>
                CLI:{" "}
                <code className="text-foreground">
                  baks scale {selectedApp.slug} --replicas {scaleInput || "N"}
                  {scaleService ? ` --service ${scaleService}` : ""}
                </code>
              </p>
            </div>
          )}
    </div>
  );
}
