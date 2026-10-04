"use client";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";

export function ModelsSection() {
  const {
    models, modelName, setModelName, modelBusy, selectedApp, attachModelSlug, setAttachModelSlug, appModels, onCreateModel, onStopModel, onAttachModel, onDetachModel,
  } = useDashboard();

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Models"
        description="Open-source inference on your VPS. Demo uses a tiny OpenAI-compatible stub. Attach to inject MODEL_URL."
      />
          <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
            
            <div className="flex flex-wrap items-center gap-2">
              <input
                type="text"
                value={modelName}
                onChange={(e) => setModelName(e.target.value)}
                placeholder="model name"
                className="w-36 rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px]"
              />
              <Button
                className="rounded-none bg-primary text-primary-foreground hover:bg-primary/90"
                disabled={modelBusy}
                onClick={() => void onCreateModel()}
              >
                + Model service
              </Button>
            </div>
          </div>

          {models.length === 0 ? (
            <div className="mt-5 rounded-lg border border-dashed border-border bg-muted px-5 py-6">
              <p className="text-sm text-muted-foreground">
                No model services yet. Create one, wait until running, then attach to{" "}
                <code className="font-mono text-xs">examples/chat-demo</code>.
              </p>
            </div>
          ) : (
            <ul className="mt-5 divide-y divide-border">
              {models.map((model) => (
                <li
                  key={model.id}
                  className="flex flex-col gap-3 py-4 sm:flex-row sm:items-start sm:justify-between"
                >
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <p className="font-medium text-foreground">{model.name}</p>
                      <Badge variant="outline" className="rounded-md border-foreground/15 text-foreground">
                        model
                      </Badge>
                      <Badge className="rounded-md capitalize">{model.status}</Badge>
                      {model.demo ? (
                        <Badge variant="outline" className="rounded-md border-foreground/15 text-foreground">
                          demo stub
                        </Badge>
                      ) : null}
                    </div>
                    <p className="mt-1 font-mono text-xs text-muted-foreground">
                      {model.slug}
                      {model.envKey ? ` · ${model.envKey}` : ""}
                      {model.hostPort ? ` · host :${model.hostPort}` : ""}
                    </p>
                    <p className="mt-1 break-all font-mono text-[11px] text-muted-foreground">
                      {model.endpointPublic ||
                        model.endpointInternal ||
                        model.message ||
                        "…"}
                    </p>
                    {model.endpointInternal ? (
                      <p className="mt-1 font-mono text-[11px] text-foreground">
                        internal: {model.endpointInternal}
                      </p>
                    ) : null}
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <Button
                      variant="outline"
                      className="rounded-none text-destructive"
                      disabled={modelBusy}
                      onClick={() => void onStopModel(model.slug)}
                    >
                      Stop
                    </Button>
                  </div>
                </li>
              ))}
            </ul>
          )}

          <div className="mt-6 border-t border-border pt-5">
            <p className="text-sm font-medium text-foreground">
              Attach to {selectedApp ? selectedApp.name : "an app"}
            </p>
            <div className="mt-3 flex flex-col gap-2 sm:flex-row sm:items-center">
              <select
                value={attachModelSlug}
                onChange={(e) => setAttachModelSlug(e.target.value)}
                disabled={!selectedApp || models.length === 0}
                className="rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px] sm:min-w-[12rem]"
              >
                {models.length === 0 ? (
                  <option value="">No models</option>
                ) : (
                  models.map((m) => (
                    <option key={m.id} value={m.slug}>
                      {m.slug} [{m.status}]
                    </option>
                  ))
                )}
              </select>
              <Button
                className="rounded-none bg-primary text-primary-foreground hover:bg-primary/90"
                disabled={!selectedApp || !attachModelSlug || modelBusy}
                onClick={() => void onAttachModel()}
              >
                Attach & restart
              </Button>
            </div>
            {appModels.length > 0 ? (
              <ul className="mt-4 space-y-2">
                {appModels.map((att) => (
                  <li
                    key={att.modelId}
                    className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-secondary/60 px-3 py-2"
                  >
                    <span className="font-mono text-xs text-foreground">
                      {att.model?.slug || att.modelId} → {att.envKey}
                      {att.model?.status ? ` [${att.model.status}]` : ""}
                    </span>
                    <Button
                      variant="outline"
                      className="rounded-none h-8 px-2 text-xs"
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
                ))}
              </ul>
            ) : (
              <p className="mt-3 font-mono text-[11px] text-muted-foreground">
                {selectedApp
                  ? "No models attached to this app yet."
                  : "Select an app above, then attach."}
              </p>
            )}
          </div>
    </div>
  );
}
