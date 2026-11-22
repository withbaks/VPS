"use client";

import { useMemo, useState } from "react";
import { HistoryIcon, RocketIcon, SearchIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { EmptyState } from "@/components/ui/empty-state";
import { SearchField } from "@/components/ui/search-field";
import { PageHeader } from "@/components/layout/page-header";
import { useDashboard } from "@/components/dashboard/provider";
import {
  DeployListItem,
  deployFailed,
  type DeployListApp,
  type DeployListRow,
} from "@/components/dashboard/deploy-list-item";

type DeployOutcome = "all" | "ok" | "failed";

export function RolloutsSection() {
  const {
    apps,
    deploys,
    state,
    hint,
    status,
    agentConnected,
    setSelectedSlug,
    setLogService,
    setWizardOpen,
  } = useDashboard();

  const [query, setQuery] = useState("");
  const [appFilter, setAppFilter] = useState("all");
  const [outcome, setOutcome] = useState<DeployOutcome>("all");

  const strategy = status?.rollouts?.defaultWhenN ?? "rolling";
  const appRows = apps as DeployListApp[];
  const deployRows = deploys as DeployListRow[];

  const appOptions = useMemo(() => {
    const names = new Set<string>();
    for (const d of deployRows) {
      if (d.appName) names.add(d.appName);
    }
    for (const a of appRows) names.add(a.name);
    return [
      { value: "all", label: "All apps" },
      ...[...names].sort().map((name) => ({
        value: name,
        label: name,
      })),
    ];
  }, [deployRows, appRows]);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    return deployRows.filter((deploy) => {
      if (appFilter !== "all") {
        const name = (deploy.appName || "").toLowerCase();
        if (name !== appFilter.toLowerCase()) return false;
      }
      if (outcome === "failed" && !deployFailed(deploy.status)) return false;
      if (outcome === "ok" && deployFailed(deploy.status)) return false;
      if (!q) return true;
      const hay = [
        deploy.appName,
        deploy.id,
        deploy.status,
        deploy.message,
        deploy.strategy,
        deploy.kind,
      ]
        .filter(Boolean)
        .join(" ")
        .toLowerCase();
      return hay.includes(q);
    });
  }, [deployRows, query, appFilter, outcome]);

  function selectApp(slug: string) {
    setSelectedSlug(slug);
    setLogService("");
  }

  function redeployApp(slug: string) {
    selectApp(slug);
    setWizardOpen(true);
  }

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Rollouts"
        description="Search live deploys and rollbacks across apps."
        badge={
          <Badge variant="outline" className="rounded-sm font-mono text-[11px]">
            {strategy} when N&gt;1
          </Badge>
        }
        actions={
          <Button
            size="sm"
            disabled={!agentConnected}
            onClick={() => setWizardOpen(true)}
          >
            <RocketIcon aria-hidden="true" className="size-3.5" />
            Deploy app
          </Button>
        }
      />

      {state === "loading" ? (
        <p className="text-sm text-muted-foreground">Loading…</p>
      ) : null}

      {state === "ready" && deploys.length === 0 ? (
        <EmptyState
          icon={HistoryIcon}
          title="No rollouts yet"
          description={
            hint || "Deploy an app to see rolling updates and rollbacks here."
          }
          hint="./bin/baks deploy --name my-app --dir ."
          actions={
            <Button
              size="sm"
              disabled={!agentConnected}
              onClick={() => setWizardOpen(true)}
            >
              Deploy app
            </Button>
          }
        />
      ) : null}

      {state === "ready" && deploys.length > 0 ? (
        <section className="space-y-3" aria-label="Rollouts">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <div className="min-w-0 flex-1">
              <SearchField
                value={query}
                onChange={setQuery}
                placeholder="Search deploys by app, status, or message"
                aria-label="Search rollouts"
              />
            </div>
            <div className="flex flex-wrap gap-2 sm:w-auto">
              <Combobox
                options={appOptions}
                value={appFilter}
                onValueChange={setAppFilter}
                placeholder="All apps"
                searchPlaceholder="Filter by app…"
                emptyText="No apps found."
                aria-label="Filter rollouts by app"
                className="min-w-[9rem]"
                contentClassName="min-w-48"
              />
              <Combobox
                options={[
                  { value: "all", label: "All outcomes" },
                  { value: "ok", label: "Succeeded" },
                  { value: "failed", label: "Failed" },
                ]}
                value={outcome}
                onValueChange={(v) => setOutcome(v as DeployOutcome)}
                placeholder="Outcome"
                searchPlaceholder="Filter outcome…"
                aria-label="Filter rollouts by outcome"
                className="min-w-[8.5rem]"
                contentClassName="min-w-40"
              />
            </div>
          </div>

          <p className="font-mono text-[11px] text-muted-foreground">
            {filtered.length} shown
            {filtered.length !== deploys.length
              ? ` · ${deploys.length} total`
              : ""}
          </p>

          <div className="glass-panel overflow-hidden rounded-[1.35rem]">
            {filtered.length === 0 ? (
              <EmptyState
                compact
                icon={SearchIcon}
                title="No matching rollouts"
                description="Clear filters or try another search."
              />
            ) : (
              <ul className="divide-y divide-hairline">
                {filtered.map((deploy) => (
                  <DeployListItem
                    key={deploy.id}
                    deploy={deploy}
                    apps={appRows}
                    onSelectApp={selectApp}
                    onRedeploy={redeployApp}
                  />
                ))}
              </ul>
            )}
          </div>
        </section>
      ) : null}
    </div>
  );
}
