"use client";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";

export function AddonsSection() {
  const {
    addons, addonName, setAddonName, addonBusy, selectedApp, attachAddonSlug, setAttachAddonSlug, appAddons, revealed, onCreateAddon, onDestroyAddon, onReveal, onAttachAddon, onDetachAddon,
  } = useDashboard();

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Addons"
        description="Postgres and Redis sidecars on your VPS. Attach to inject DATABASE_URL / REDIS_URL."
      />
          <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
            
            <div className="flex flex-wrap items-center gap-2">
              <input
                type="text"
                value={addonName}
                onChange={(e) => setAddonName(e.target.value)}
                placeholder="addon name"
                className="w-36 rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px]"
              />
              <Button
                className="rounded-none bg-primary text-primary-foreground hover:bg-primary/90"
                disabled={addonBusy}
                onClick={() => void onCreateAddon("postgres")}
              >
                + Postgres
              </Button>
              <Button
                variant="outline"
                className="rounded-none"
                disabled={addonBusy}
                onClick={() => void onCreateAddon("redis")}
              >
                + Redis
              </Button>
            </div>
          </div>

          {addons.length === 0 ? (
            <div className="mt-5 rounded-lg border border-dashed border-border bg-muted px-5 py-6">
              <p className="text-sm text-muted-foreground">
                No addons yet. Create Postgres or Redis, then attach to an app and
                redeploy <code className="font-mono text-xs">examples/data-demo</code>.
              </p>
            </div>
          ) : (
            <ul className="mt-5 divide-y divide-border">
              {addons.map((addon) => {
                const creds = revealed[addon.slug];
                return (
                  <li
                    key={addon.id}
                    className="flex flex-col gap-3 py-4 sm:flex-row sm:items-start sm:justify-between"
                  >
                    <div className="min-w-0">
                      <div className="flex flex-wrap items-center gap-2">
                        <p className="font-medium text-foreground">{addon.name}</p>
                        <Badge variant="outline" className="rounded-md capitalize">
                          {addon.type}
                        </Badge>
                        <Badge className="rounded-md capitalize">{addon.status}</Badge>
                      </div>
                      <p className="mt-1 font-mono text-xs text-muted-foreground">
                        {addon.slug}
                        {addon.envKey ? ` · ${addon.envKey}` : ""}
                        {addon.hostPort ? ` · host :${addon.hostPort}` : ""}
                      </p>
                      <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                        {creds?.url || addon.urlMasked || addon.message || "…"}
                      </p>
                      {creds ? (
                        <p className="mt-1 font-mono text-[11px] text-foreground">
                          password: {creds.password}
                          {creds.username ? ` · user: ${creds.username}` : ""}
                        </p>
                      ) : addon.passwordMask ? (
                        <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                          password: {addon.passwordMask}
                        </p>
                      ) : null}
                    </div>
                    <div className="flex flex-wrap gap-2">
                      <Button
                        variant="outline"
                        className="rounded-none"
                        disabled={addonBusy}
                        onClick={() => void onReveal(addon.slug)}
                      >
                        Reveal
                      </Button>
                      <Button
                        variant="outline"
                        className="rounded-none text-destructive"
                        disabled={addonBusy}
                        onClick={() => void onDestroyAddon(addon.slug)}
                      >
                        Destroy
                      </Button>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}

          <div className="mt-6 border-t border-border pt-5">
            <p className="text-sm font-medium text-foreground">
              Attach to {selectedApp ? selectedApp.name : "an app"}
            </p>
            <div className="mt-3 flex flex-col gap-2 sm:flex-row sm:items-center">
              <select
                value={attachAddonSlug}
                onChange={(e) => setAttachAddonSlug(e.target.value)}
                disabled={!selectedApp || addons.length === 0}
                className="rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px] sm:min-w-[12rem]"
              >
                {addons.length === 0 ? (
                  <option value="">No addons</option>
                ) : (
                  addons.map((a) => (
                    <option key={a.id} value={a.slug}>
                      {a.slug} ({a.type})
                    </option>
                  ))
                )}
              </select>
              <Button
                className="rounded-none bg-primary text-primary-foreground hover:bg-primary/90"
                disabled={!selectedApp || !attachAddonSlug || addonBusy}
                onClick={() => void onAttachAddon()}
              >
                Attach & restart
              </Button>
            </div>
            {appAddons.length > 0 ? (
              <ul className="mt-4 space-y-2">
                {appAddons.map((att) => (
                  <li
                    key={att.addonId}
                    className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-secondary/60 px-3 py-2"
                  >
                    <span className="font-mono text-xs text-foreground">
                      {att.addon?.slug || att.addonId} → {att.envKey}
                      {att.addon?.status ? ` [${att.addon.status}]` : ""}
                    </span>
                    <Button
                      variant="outline"
                      className="rounded-none h-8 px-2 text-xs"
                      disabled={addonBusy}
                      onClick={() =>
                        void onDetachAddon(
                          att.addonId,
                          att.addon?.slug || att.addonId,
                        )
                      }
                    >
                      Detach
                    </Button>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="mt-3 font-mono text-[11px] text-muted-foreground">
                {selectedApp
                  ? "No addons attached to this app yet."
                  : "Select an app above, then attach."}
              </p>
            )}
          </div>
    </div>
  );
}
