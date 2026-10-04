"use client";

import Link from "next/link";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";

export function PreviewsSection() {
  const {
    previews, policy, status, previewBusy, onDestroyPreview,
  } = useDashboard();

  const branches = (
    policy?.productionBranches ??
    status?.previews?.productionBranches ??
    ["main"]
  ).join(", ");

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Previews"
        description="Ephemeral URLs for PRs and baks deploy --preview. Production branches stay untouched."
      />
          <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
            <p className="font-mono text-[11px] text-muted-foreground">
              Production branches: {branches}.{" "}
              <Link
                href="/policy"
                className="text-avni underline-offset-2 hover:underline"
              >
                Policy rules
              </Link>
            </p>
            <Badge variant="outline" className="w-fit rounded-md font-mono text-[11px]">
              {previews.length} active
            </Badge>
          </div>

          {previews.length === 0 ? (
            <p className="mt-4 text-sm text-muted-foreground">
              No previews yet. Try{" "}
              <code className="font-mono text-[0.9em]">
                baks deploy --preview --pr 12 --name hello --dir examples/hello
              </code>{" "}
              or open a PR against a linked repo.
            </p>
          ) : (
            <ul className="mt-4 divide-y divide-border/70">
              {previews.map((p) => (
                <li
                  key={p.id}
                  className="flex flex-col gap-3 py-4 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-mono text-sm text-foreground">{p.slug}</span>
                      <Badge
                        variant="secondary"
                        className="rounded-none font-mono text-[10px]"
                      >
                        {p.status}
                      </Badge>
                      {p.previewKey ? (
                        <Badge
                          variant="outline"
                          className="rounded-none font-mono text-[10px]"
                        >
                          {p.previewKey}
                        </Badge>
                      ) : null}
                    </div>
                    <p className="mt-1 truncate font-mono text-xs text-foreground">
                      {p.url || "…"}
                    </p>
                    <p className="mt-1 text-xs text-muted-foreground">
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
                        className="rounded-none font-mono text-xs"
                        onClick={() => window.open(p.url, "_blank", "noopener")}
                      >
                        Open
                      </Button>
                    ) : null}
                    <Button
                      variant="outline"
                      size="sm"
                      className="rounded-none text-xs text-foreground"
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
