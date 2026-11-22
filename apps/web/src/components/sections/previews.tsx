"use client";

import Link from "next/link";
import { EyeIcon, GitPullRequestIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";
import { copyText } from "@/components/dashboard/happy-path";

export function PreviewsSection() {
  const { previews, policy, status, previewBusy, onDestroyPreview } =
    useDashboard();

  const branches = (
    policy?.productionBranches ??
    status?.previews?.productionBranches ??
    ["main"]
  ).join(", ");

  const previewHint =
    "./bin/baks deploy --preview --pr 12 --name hello --dir examples/hello";

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Previews"
        description="Ephemeral URLs for PRs. Production branches stay untouched."
        badge={
          <Badge variant="outline" className="rounded-sm font-mono text-[11px]">
            {previews.length} active
          </Badge>
        }
        actions={
          <p className="text-xs text-muted-foreground">
            Prod: <span className="font-mono">{branches}</span>
            {" · "}
            <Link
              href="/policy"
              className="text-muted-foreground underline-offset-2 hover:underline"
            >
              Policy
            </Link>
          </p>
        }
      />

      {previews.length === 0 ? (
        <EmptyState
          icon={GitPullRequestIcon}
          title="No previews yet"
          description="Ship a PR preview from the CLI, or open a PR against a linked GitHub repo."
          hint={previewHint}
          actions={
            <Button
              size="sm"
              variant="outline"
              onClick={() => void copyText(previewHint)}
            >
              Copy CLI
            </Button>
          }
        />
      ) : (
        <ul className="divide-y divide-hairline glass-panel overflow-hidden rounded-xl">
          {previews.map((p) => (
            <li
              key={p.id}
              className="flex flex-col gap-3 px-3 py-3 sm:flex-row sm:items-center sm:justify-between"
            >
              <div className="min-w-0">
                <div className="flex flex-wrap items-center gap-2">
                  <EyeIcon
                    aria-hidden="true"
                    className="size-3.5 text-muted-foreground"
                  />
                  <span className="font-mono text-sm text-foreground">
                    {p.slug}
                  </span>
                  <Badge
                    variant="secondary"
                    className="rounded-sm font-mono text-[10px]"
                  >
                    {p.status}
                  </Badge>
                  {p.previewKey ? (
                    <Badge
                      variant="outline"
                      className="rounded-sm font-mono text-[10px]"
                    >
                      {p.previewKey}
                    </Badge>
                  ) : null}
                </div>
                <p className="mt-1 truncate font-mono text-xs text-foreground">
                  {p.url || "…"}
                </p>
                <p className="mt-0.5 text-xs text-muted-foreground">
                  parent {p.parentSlug || "-"}
                  {p.previewRef ? ` · ref ${p.previewRef.slice(0, 12)}` : ""}
                  {p.expiresAt
                    ? ` · expires ${new Date(p.expiresAt).toLocaleString()}`
                    : ""}
                </p>
              </div>
              <div className="flex flex-wrap gap-2">
                {p.url ? (
                  <Button
                    variant="outline"
                    size="sm"
                    className="font-mono text-xs"
                    onClick={() => window.open(p.url, "_blank", "noopener")}
                  >
                    Open
                  </Button>
                ) : null}
                <Button
                  variant="outline"
                  size="sm"
                  disabled={previewBusy || p.status === "destroying"}
                  onClick={() => void onDestroyPreview(p.slug)}
                >
                  {p.status === "destroying" ? "Tearing down…" : "Tear down"}
                </Button>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
