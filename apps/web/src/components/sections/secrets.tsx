"use client";

import { CopyIcon, EyeIcon, KeyRoundIcon, PlusIcon, Trash2Icon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { useToast } from "@/components/ui/toast";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";
import { PhaseEmptyState, copyText } from "@/components/dashboard/happy-path";

const fieldClass =
  "h-8 w-full rounded-md border border-hairline-strong bg-card px-2.5 font-mono text-sm text-foreground outline-none focus-visible:ring-[3px] focus-visible:ring-ring/40";

export function SecretsSection() {
  const {
    selectedApp,
    secrets,
    secretBusy,
    secretKey,
    setSecretKey,
    secretValue,
    setSecretValue,
    revealedSecrets,
    onSetSecret,
    onRevealSecret,
    onUnsetSecret,
    firstRun,
    setWizardOpen,
    agentConnected,
  } = useDashboard();
  const { toast } = useToast();

  async function saveSecret() {
    const key = secretKey.trim();
    const ok = await onSetSecret();
    if (ok) toast(`Saved ${key || "secret"}`, { tone: "good" });
    else toast("Could not save secret", { tone: "critical" });
  }

  async function reveal(key: string) {
    const ok = await onRevealSecret(key);
    if (ok) toast(`Revealed ${key} (audited)`);
    else toast("Reveal failed", { tone: "critical" });
  }

  async function unset(key: string) {
    const ok = await onUnsetSecret(key);
    if (ok) toast(`Unset ${key}`, { tone: "good" });
    else toast("Unset failed", { tone: "critical" });
  }

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Secrets"
        description={
          selectedApp
            ? `Encrypted env for ${selectedApp.name}. Values stay masked until you reveal.`
            : "Encrypted app env. Pick an app to manage secrets."
        }
        appSelect
        badge={
          selectedApp ? (
            <Badge
              variant="outline"
              className="rounded-sm font-mono text-[11px]"
            >
              {secrets.length} key{secrets.length === 1 ? "" : "s"}
            </Badge>
          ) : null
        }
      />

      {!selectedApp ? (
        <PhaseEmptyState
          firstRun={firstRun}
          onDeployClick={() => setWizardOpen(true)}
          deployDisabled={!agentConnected}
        />
      ) : (
        <section className="glass-panel overflow-hidden rounded-[1.35rem]">
          <div className="border-b border-hairline px-4 py-3">
            <div className="mb-2 flex items-center gap-1.5">
              <PlusIcon
                aria-hidden="true"
                className="size-3.5 text-muted-foreground"
              />
              <p className="text-xs font-medium text-foreground">Add secret</p>
            </div>
            <div className="flex flex-col gap-2 sm:flex-row sm:items-end">
              <div className="w-full space-y-1 sm:w-40">
                <label
                  htmlFor="secret-key"
                  className="text-xs font-medium text-muted-foreground"
                >
                  Key
                </label>
                <input
                  id="secret-key"
                  type="text"
                  value={secretKey}
                  onChange={(e) => setSecretKey(e.target.value)}
                  placeholder="GREETING"
                  className={fieldClass}
                />
              </div>
              <div className="min-w-0 flex-1 space-y-1">
                <label
                  htmlFor="secret-value"
                  className="text-xs font-medium text-muted-foreground"
                >
                  Value
                </label>
                <input
                  id="secret-value"
                  type="password"
                  value={secretValue}
                  onChange={(e) => setSecretValue(e.target.value)}
                  placeholder="secret value"
                  className={fieldClass}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") {
                      e.preventDefault();
                      void saveSecret();
                    }
                  }}
                />
              </div>
              <Button
                size="sm"
                disabled={!secretKey.trim() || !secretValue || secretBusy}
                onClick={() => void saveSecret()}
              >
                Set & restart
              </Button>
            </div>
            <p className="mt-2 text-[11px] text-muted-foreground">
              Writes encrypted at rest, then restarts the app so env reloads.
            </p>
          </div>

          {secrets.length === 0 ? (
            <EmptyState
              compact
              icon={KeyRoundIcon}
              title={`No secrets for ${selectedApp.slug}`}
              description="Add a key above, or use the CLI."
              hint={`./bin/baks secret set --app ${selectedApp.slug} GREETING='hello'`}
            />
          ) : (
            <ul className="divide-y divide-hairline">
              {secrets.map((sec: { key: string; valueMask?: string }) => {
                const revealed = revealedSecrets[sec.key];
                return (
                  <li
                    key={sec.key}
                    className="flex flex-col gap-2.5 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
                  >
                    <div className="min-w-0">
                      <p className="font-mono text-sm font-medium text-foreground">
                        {sec.key}
                      </p>
                      <p className="mt-0.5 break-all font-mono text-[11px] text-muted-foreground">
                        {revealed || sec.valueMask || "••••"}
                      </p>
                    </div>
                    <div className="flex flex-wrap gap-1.5">
                      {revealed ? (
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() =>
                            void copyText(revealed).then(() =>
                              toast("Value copied"),
                            )
                          }
                        >
                          <CopyIcon aria-hidden="true" className="size-3.5" />
                          Copy
                        </Button>
                      ) : (
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={secretBusy}
                          onClick={() => void reveal(sec.key)}
                        >
                          <EyeIcon aria-hidden="true" className="size-3.5" />
                          Reveal
                        </Button>
                      )}
                      <Button
                        size="sm"
                        variant="ghost"
                        className="text-destructive"
                        disabled={secretBusy}
                        onClick={() => void unset(sec.key)}
                      >
                        <Trash2Icon aria-hidden="true" className="size-3.5" />
                        Unset
                      </Button>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </section>
      )}
    </div>
  );
}
