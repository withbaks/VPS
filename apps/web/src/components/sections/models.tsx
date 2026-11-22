"use client";

import { ChevronDownIcon, PlusIcon, SparklesIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { EmptyState } from "@/components/ui/empty-state";
import { useToast } from "@/components/ui/toast";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";
import { StatusPill } from "@/components/dashboard/status-pill";

const fieldClass =
  "h-8 w-full rounded-md border border-hairline-strong bg-card px-2.5 font-mono text-sm text-foreground outline-none focus-visible:ring-[3px] focus-visible:ring-ring/40";

export function ModelsSection() {
  const {
    apps,
    models,
    modelName,
    setModelName,
    modelBusy,
    selectedApp,
    appModels,
    onCreateModel,
    onStopModel,
    onAttachModel,
    onDetachModel,
  } = useDashboard();
  const { toast } = useToast();

  const appOptions = (
    apps as { id: string; slug: string; name: string }[]
  ).map((a) => ({
    value: a.slug,
    label: a.name,
    description: a.slug,
  }));

  const attachedByModel = new Map(
    appModels.map(
      (att: {
        modelId: string;
        envKey: string;
        model?: { slug?: string; id?: string };
      }) => [att.model?.slug || att.modelId, att],
    ),
  );

  async function create() {
    const ok = await onCreateModel();
    if (ok) toast("Model service created", { tone: "good" });
    else toast("Create failed", { tone: "critical" });
  }

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Models"
        description="OpenAI-compatible inference on this host. Connect a model to inject MODEL_URL into an app."
        appSelect
        badge={
          <Badge variant="outline" className="rounded-sm font-mono text-[11px]">
            {models.length} total
          </Badge>
        }
      />

      <section className="glass-panel overflow-hidden rounded-[1.35rem]">
        <div className="flex flex-col gap-2 border-b border-hairline px-4 py-3 sm:flex-row sm:items-end sm:justify-between">
          <div className="min-w-0 flex-1 space-y-1 sm:max-w-xs">
            <label
              htmlFor="model-name"
              className="text-xs font-medium text-muted-foreground"
            >
              New model name
            </label>
            <input
              id="model-name"
              type="text"
              value={modelName}
              onChange={(e) => setModelName(e.target.value)}
              placeholder="demo"
              className={fieldClass}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault();
                  void create();
                }
              }}
            />
          </div>
          <Button
            size="sm"
            disabled={modelBusy || !modelName.trim()}
            onClick={() => void create()}
          >
            <PlusIcon aria-hidden="true" className="size-3.5" />
            Create model
          </Button>
        </div>

        {models.length === 0 ? (
          <EmptyState
            compact
            icon={SparklesIcon}
            title="No model services yet"
            description="Create a demo stub, wait until running, then connect it to an app."
          />
        ) : (
          <ul className="divide-y divide-hairline">
            {models.map(
              (model: {
                id: string;
                slug: string;
                name: string;
                status: string;
                demo?: boolean;
                envKey?: string;
                hostPort?: number;
                endpointPublic?: string;
                endpointInternal?: string;
                message?: string;
              }) => {
                const attachment =
                  attachedByModel.get(model.slug) ||
                  attachedByModel.get(model.id);
                const attached = Boolean(attachment);

                return (
                  <li key={model.id} className="space-y-2.5 px-4 py-3.5">
                    <div className="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
                      <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-2">
                          <p className="font-medium text-foreground">
                            {model.name}
                          </p>
                          <StatusPill status={model.status} />
                          {model.demo ? (
                            <Badge variant="outline" className="rounded-sm">
                              demo stub
                            </Badge>
                          ) : null}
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
                          {model.slug}
                          {model.envKey ? ` · ${model.envKey}` : ""}
                          {model.hostPort ? ` · :${model.hostPort}` : ""}
                        </p>
                        <p className="mt-0.5 break-all font-mono text-[11px] text-muted-foreground">
                          {model.endpointPublic ||
                            model.endpointInternal ||
                            model.message ||
                            "…"}
                        </p>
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
                            disabled={modelBusy || !selectedApp}
                            onClick={() =>
                              void onDetachModel(
                                attachment.modelId,
                                model.slug,
                              ).then((ok) =>
                                toast(
                                  ok ? "Model detached" : "Detach failed",
                                  ok ? { tone: "good" } : { tone: "critical" },
                                ),
                              )
                            }
                          >
                            Disconnect
                          </Button>
                        ) : (
                          <Combobox
                            options={appOptions}
                            clearOnSelect
                            disabled={modelBusy || appOptions.length === 0}
                            placeholder="Connect to app"
                            searchPlaceholder="Search apps…"
                            emptyText="No apps found."
                            aria-label={`Connect ${model.name} to an app`}
                            align="end"
                            contentClassName="min-w-56"
                            onValueChange={(appSlug) =>
                              void onAttachModel(model.slug, appSlug).then(
                                (ok) =>
                                  toast(
                                    ok
                                      ? `Connected to ${appSlug}`
                                      : "Connect failed",
                                    ok
                                      ? { tone: "good" }
                                      : { tone: "critical" },
                                  ),
                              )
                            }
                            trigger={
                              <Button
                                type="button"
                                size="sm"
                                disabled={
                                  modelBusy || appOptions.length === 0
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
                          className="text-destructive"
                          disabled={modelBusy}
                          onClick={() =>
                            void onStopModel(model.slug).then((ok) =>
                              toast(
                                ok
                                  ? `Stopping ${model.slug}`
                                  : "Stop failed",
                                ok ? undefined : { tone: "critical" },
                              ),
                            )
                          }
                        >
                          Stop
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

      {!appOptions.length && models.length > 0 ? (
        <p className="text-xs text-muted-foreground">
          Deploy an app first, then connect models from each card.
        </p>
      ) : selectedApp && appModels.length === 0 && models.length > 0 ? (
        <p className="text-xs text-muted-foreground">
          Nothing attached to {selectedApp.name} yet. Use Connect to app on a
          running model.
        </p>
      ) : null}
    </div>
  );
}
