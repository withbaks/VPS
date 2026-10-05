"use client";

import { ChevronDownIcon, DatabaseIcon, PlusIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { EmptyState } from "@/components/ui/empty-state";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";
import { StatusPill } from "@/components/dashboard/status-pill";

export function AddonsSection() {
  const {
    apps,
    addons,
    addonBusy,
    selectedApp,
    appAddons,
    revealed,
    onCreateAddon,
    onDestroyAddon,
    onReveal,
    onAttachAddon,
    onDetachAddon,
  } = useDashboard();

  const appOptions = (
    apps as { id: string; slug: string; name: string }[]
  ).map((a) => ({
    value: a.slug,
    label: a.name,
    description: a.slug,
  }));

  const attachedBySlug = new Map(
    appAddons.map(
      (att: {
        addonId: string;
        envKey: string;
        addon?: { slug?: string; id?: string };
      }) => [
        att.addon?.slug || att.addonId,
        att,
      ],
    ),
  );

  const namePreview = selectedApp
    ? `${selectedApp.slug}-postgres`
    : "postgres";

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Addons"
        description={
          selectedApp
            ? `Creates as ${selectedApp.slug}-postgres / ${selectedApp.slug}-redis. Connect to an app from the card.`
            : "Creates as postgres / redis until you pick an app. Then names follow the app."
        }
        appSelect
        badge={
          <Badge variant="outline" className="rounded-sm font-mono text-[11px]">
            {addons.length} total
          </Badge>
        }
      />

      <section className="glass-panel overflow-hidden rounded-[1.35rem]">
        <div className="flex flex-col gap-2 border-b border-hairline px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
          <p className="text-xs text-muted-foreground">
            New addon name{" "}
            <span className="font-mono text-foreground">{namePreview}</span>
            {selectedApp ? (
              <span className="text-muted-foreground">
                {" "}
                or {selectedApp.slug}-redis
              </span>
            ) : null}
          </p>
          <div className="flex flex-wrap gap-1.5">
            <Button
              size="sm"
              disabled={addonBusy}
              onClick={() => void onCreateAddon("postgres")}
            >
              <PlusIcon aria-hidden="true" className="size-3.5" />
              Postgres
            </Button>
            <Button
              size="sm"
              variant="outline"
              disabled={addonBusy}
              onClick={() => void onCreateAddon("redis")}
            >
              <PlusIcon aria-hidden="true" className="size-3.5" />
              Redis
            </Button>
          </div>
        </div>

        {addons.length === 0 ? (
          <EmptyState
            compact
            icon={DatabaseIcon}
            title="No addons yet"
            description="Create Postgres or Redis above. Connect each one to an app from its card."
          />
        ) : (
          <ul className="divide-y divide-hairline">
            {addons.map(
              (addon: {
                id: string;
                slug: string;
                name: string;
                type: string;
                status: string;
                envKey?: string;
                hostPort?: number;
                urlMasked?: string;
                message?: string;
                passwordMask?: string;
              }) => {
                const creds = revealed[addon.slug];
                const attachment =
                  attachedBySlug.get(addon.slug) ||
                  attachedBySlug.get(addon.id);
                const attached = Boolean(attachment);

                return (
                  <li key={addon.id} className="space-y-2.5 px-4 py-3.5">
                    <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
                      <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-2">
                          <p className="font-medium text-foreground">
                            {addon.name}
                          </p>
                          <Badge
                            variant="outline"
                            className="rounded-sm capitalize"
                          >
                            {addon.type}
                          </Badge>
                          <StatusPill status={addon.status} />
                          {attached ? (
                            <Badge
                              variant="outline"
                              className="rounded-sm font-mono text-[10px]"
                            >
                              on {selectedApp?.slug || "app"}
                            </Badge>
                          ) : null}
                        </div>
                        <p className="mt-0.5 truncate font-mono text-[11px] text-muted-foreground">
                          {addon.slug}
                          {addon.envKey ? ` · ${addon.envKey}` : ""}
                          {addon.hostPort ? ` · :${addon.hostPort}` : ""}
                        </p>
                        <p className="mt-0.5 truncate font-mono text-[11px] text-muted-foreground">
                          {creds?.url ||
                            addon.urlMasked ||
                            addon.message ||
                            "…"}
                        </p>
                        {creds ? (
                          <p className="mt-0.5 font-mono text-[11px] text-foreground">
                            password: {creds.password}
                            {creds.username
                              ? ` · user: ${creds.username}`
                              : ""}
                          </p>
                        ) : null}
                        {attached && attachment?.envKey ? (
                          <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                            Injects {attachment.envKey}
                          </p>
                        ) : null}
                      </div>

                      <div className="flex shrink-0 flex-wrap gap-1.5">
                        {attached && attachment ? (
                          <Button
                            size="sm"
                            variant="outline"
                            disabled={addonBusy || !selectedApp}
                            onClick={() =>
                              void onDetachAddon(
                                attachment.addonId,
                                addon.slug,
                              )
                            }
                          >
                            Disconnect
                          </Button>
                        ) : (
                          <Combobox
                            options={appOptions}
                            clearOnSelect
                            disabled={addonBusy || appOptions.length === 0}
                            placeholder="Connect to app"
                            searchPlaceholder="Search apps…"
                            emptyText="No apps found."
                            aria-label={`Connect ${addon.name} to an app`}
                            align="end"
                            contentClassName="min-w-56"
                            onValueChange={(appSlug) =>
                              void onAttachAddon(addon.slug, appSlug)
                            }
                            trigger={
                              <Button
                                type="button"
                                size="sm"
                                disabled={
                                  addonBusy || appOptions.length === 0
                                }
                                role="combobox"
                              >
                                Connect to app
                                <ChevronDownIcon
                                  aria-hidden="true"
                                  className="size-3.5 opacity-60"
                                />
                              </Button>
                            }
                          />
                        )}
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={addonBusy}
                          onClick={() => void onReveal(addon.slug)}
                        >
                          Reveal
                        </Button>
                        <Button
                          size="sm"
                          variant="outline"
                          className="text-destructive"
                          disabled={addonBusy}
                          onClick={() => void onDestroyAddon(addon.slug)}
                        >
                          Destroy
                        </Button>
                      </div>
                    </div>
                  </li>
                );
              },
            )}
          </ul>
        )}
      </section>

      {!appOptions.length && addons.length > 0 ? (
        <p className="text-xs text-muted-foreground">
          Deploy an app first, then connect addons from each card.
        </p>
      ) : null}
    </div>
  );
}
