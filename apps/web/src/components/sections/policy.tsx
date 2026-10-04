"use client";

import { Badge } from "@/components/ui/badge";
import { PageHeader } from "@/components/layout/page-header";
import { useDashboard } from "@/components/dashboard/provider";

export function PolicySection() {
  const { policy, status, previews } = useDashboard();

  const branches =
    policy?.productionBranches ??
    status?.previews?.productionBranches ?? ["main", "master"];
  const ttl =
    policy?.previewTTLHours ?? status?.previews?.previewTTLHours ?? 72;

  return (
    <div className="animate-rise">
      <PageHeader
        title="Policy"
        description="Production branch rules and preview defaults for this control plane."
        badge={
          <Badge variant="outline" className="rounded-md font-mono text-[11px]">
            {previews.length} active previews
          </Badge>
        }
      />

      <dl className="max-w-xl space-y-4 rounded-lg border border-border p-5 text-sm">
        <div className="flex justify-between gap-3">
          <dt className="text-muted-foreground">Production branches</dt>
          <dd className="font-mono">{branches.join(", ")}</dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt className="text-muted-foreground">Preview pattern</dt>
          <dd className="font-mono">pr-N-app</dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt className="text-muted-foreground">Preview TTL</dt>
          <dd className="font-mono">{ttl}h</dd>
        </div>
        <div className="flex justify-between gap-3">
          <dt className="text-muted-foreground">Rollout default</dt>
          <dd className="font-mono">
            {status?.rollouts?.defaultWhenN ?? "rolling"} when N&gt;1
          </dd>
        </div>
        <p className="pt-2 text-sm leading-relaxed text-muted-foreground">
          Branches listed above deploy to production. Other refs and{" "}
          <code className="font-mono text-[0.9em]">baks deploy --preview</code>{" "}
          land on ephemeral preview apps.
        </p>
      </dl>
    </div>
  );
}
