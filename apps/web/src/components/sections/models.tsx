"use client";

import { PlusIcon, SparklesIcon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { EmptyState } from "@/components/ui/empty-state";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";
import { StatusPill } from "@/components/dashboard/status-pill";

const fieldClass =
  "h-8 w-full rounded-md border border-hairline-strong bg-card px-2.5 font-mono text-sm text-foreground outline-none focus-visible:ring-[3px] focus-visible:ring-ring/40";

export function ModelsSection() {
  const {
    models,
    modelName,
    setModelName,
    modelBusy,
    selectedApp,
    attachModelSlug,
    setAttachModelSlug,
    appModels,
    onCreateModel,
    onStopModel,
    onAttachModel,
    onDetachModel,
  } = useDashboard();

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Models"
        description="OpenAI-compatible inference on this host. Attach to inject MODEL_URL."
        appSelect
      />

      <div className="grid min-w-0 gap-4 md:grid-cols-[1.4fr_1fr]">
        <section className="glass-panel overflow-hidden rounded-xl">
          <div className="flex flex-wrap items-end gap-2 border-b border-hairline px-3 py-3">
            <div className="min-w-[8rem] flex-1 space-y-1">
              <label
                htmlFor="model-name"
                className="text-xs font-medium text-muted-foreground"
              >
                Name
              </label>
              <input
                id="model-name"
                type="text"
                value={modelName}
                onChange={(e) => setModelName(e.target.value)}
                placeholder="demo"
                className={fieldClass}
              />
            </div>
            <Button
              size="sm"
              disabled={modelBusy || !modelName.trim()}
              onClick={() => void onCreateModel()}
            >
              <PlusIcon aria-hidden="true" className="size-3.5" />
              Model service
            </Button>
          </div>

          {models.length === 0 ? (
            <EmptyState
              compact
              icon={SparklesIcon}
              title="No model services yet"
              description="Create a demo stub, wait until running, then attach on the right."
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
                }) => (
                  <li
                    key={model.id}
                    className="flex flex-col gap-2 px-3 py-2.5 sm:flex-row sm:items-center sm:justify-between"
                  >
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
                    </div>
                    <Button
                      size="sm"
                      variant="outline"
                      className="shrink-0 text-destructive"
                      disabled={modelBusy}
                      onClick={() => void onStopModel(model.slug)}
                    >
                      Stop
                    </Button>
                  </li>
                ),
              )}
            </ul>
          )}
        </section>

        <section className="glass-panel rounded-xl px-3 py-3">
          <h2 className="text-sm font-semibold text-foreground">
            Attach to {selectedApp ? selectedApp.name : "an app"}
          </h2>
          <p className="mt-0.5 text-xs text-muted-foreground">
            {selectedApp
              ? "Running models can be wired in as MODEL_URL."
              : "Choose an app in the header first."}
          </p>

          <div className="mt-3 space-y-1">
            <label
              htmlFor="attach-model"
              className="text-xs font-medium text-muted-foreground"
            >
              Model
            </label>
            <Combobox
              options={models.map(
                (m: { id: string; slug: string; status: string }) => ({
                  value: m.slug,
                  label: m.slug,
                  description: m.status,
                }),
              )}
              value={attachModelSlug || undefined}
              onValueChange={setAttachModelSlug}
              disabled={!selectedApp || models.length === 0}
              placeholder="Select model"
              searchPlaceholder="Search models…"
              emptyText="No models found."
              aria-label="Model to attach"
            />
          </div>
          <Button
            className="mt-2 w-full"
            size="sm"
            disabled={!selectedApp || !attachModelSlug || modelBusy}
            onClick={() => void onAttachModel()}
          >
            Attach & restart
          </Button>

          <div className="mt-3 border-t border-hairline pt-2.5">
            {appModels.length > 0 ? (
              <ul className="space-y-1.5">
                {appModels.map(
                  (att: {
                    modelId: string;
                    envKey: string;
                    model?: { slug?: string; status?: string };
                  }) => (
                    <li
                      key={att.modelId}
                      className="flex items-center justify-between gap-2 rounded-md bg-card px-2.5 py-1.5"
                    >
                      <span className="truncate font-mono text-[11px] text-foreground">
                        {att.model?.slug || att.modelId} → {att.envKey}
                      </span>
                      <Button
                        size="sm"
                        variant="ghost"
                        className="h-7 px-2 text-xs"
                        disabled={modelBusy}
                        onClick={() =>
                          void onDetachModel(
                            att.modelId,
                            att.model?.slug || att.modelId,
                          )
                        }
                      >
                        Detach
                      </Button>
                    </li>
                  ),
                )}
              </ul>
            ) : (
              <p className="text-xs text-muted-foreground">
                Nothing attached yet.
              </p>
            )}
          </div>
        </section>
      </div>
    </div>
  );
}
