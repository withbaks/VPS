"use client";

import Link from "next/link";
import { GitBranchIcon, HourglassIcon, LayersIcon, EyeIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { PageHeader } from "@/components/layout/page-header";
import { useDashboard } from "@/components/dashboard/provider";

const rows = [
  {
    key: "branches",
    label: "Production branches",
    hint: "Refs that deploy to production",
    icon: GitBranchIcon,
  },
  {
    key: "pattern",
    label: "Preview pattern",
    hint: "Slug shape for PR previews",
    icon: EyeIcon,
  },
  {
    key: "ttl",
    label: "Preview TTL",
    hint: "Auto-teardown after idle time",
    icon: HourglassIcon,
  },
  {
    key: "rollout",
    label: "Rollout default",
    hint: "Strategy when replicas > 1",
    icon: LayersIcon,
  },
] as const;

export function PolicySection() {
  const { policy, status, previews } = useDashboard();

  const branches =
    policy?.productionBranches ??
    status?.previews?.productionBranches ??
    ["main", "master"];
  const ttl =
    policy?.previewTTLHours ?? status?.previews?.previewTTLHours ?? 72;
  const strategy = status?.rollouts?.defaultWhenN ?? "rolling";

  const values: Record<(typeof rows)[number]["key"], string> = {
    branches: branches.join(", "),
    pattern: "pr-N-app",
    ttl: `${ttl}h`,
    rollout: `${strategy} when N>1`,
  };

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Policy"
        description="Production branch rules and preview defaults for this control plane."
        badge={
          <Badge variant="outline" className="rounded-sm font-mono text-[11px]">
            {previews.length} active previews
          </Badge>
        }
        actions={
          <Link
            href="/previews"
            className="text-sm text-muted-foreground underline-offset-2 hover:underline"
          >
            View previews
          </Link>
        }
      />

      <section className="max-w-xl glass-panel overflow-hidden rounded-xl">
        <ul className="divide-y divide-hairline">
          {rows.map((row) => (
            <li
              key={row.key}
              className="flex items-start justify-between gap-4 px-3 py-3"
            >
              <div className="flex min-w-0 items-start gap-2.5">
                <span className="mt-0.5 flex size-7 shrink-0 items-center justify-center rounded-md bg-well ring-1 ring-hairline">
                  <row.icon
                    aria-hidden="true"
                    className="size-3.5 text-muted-foreground"
                  />
                </span>
                <div className="min-w-0">
                  <p className="text-sm font-medium text-foreground">
                    {row.label}
                  </p>
                  <p className="mt-0.5 text-xs text-muted-foreground">
                    {row.hint}
                  </p>
                </div>
              </div>
              <p className="shrink-0 pt-0.5 text-right font-mono text-xs text-foreground">
                {values[row.key]}
              </p>
            </li>
          ))}
        </ul>
        <div className="border-t border-hairline bg-well/60 px-3 py-2.5 text-xs leading-relaxed text-muted-foreground">
          Listed branches go to production. Other refs and{" "}
          <code className="font-mono text-[0.95em] text-foreground">
            ./bin/baks deploy --preview
          </code>{" "}
          land on ephemeral preview apps.
        </div>
      </section>
    </div>
  );
}
