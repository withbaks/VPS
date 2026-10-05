"use client";

import { KeyRoundIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";
import { PhaseEmptyState } from "@/components/dashboard/happy-path";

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

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Secrets"
        description="Encrypted at rest. List masks values; reveal is audited."
        appSelect
      />

      {!selectedApp ? (
        <PhaseEmptyState
          firstRun={firstRun}
          onDeployClick={() => setWizardOpen(true)}
          deployDisabled={!agentConnected}
        />
      ) : (
        <section className="glass-panel overflow-hidden rounded-xl">
          <div className="flex flex-wrap items-end gap-2 border-b border-hairline px-3 py-3">
            <div className="w-36 space-y-1">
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
                placeholder="KEY"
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
                placeholder="value"
                className={fieldClass}
              />
            </div>
            <Button
              size="sm"
              disabled={!secretKey.trim() || !secretValue || secretBusy}
              onClick={() => void onSetSecret()}
            >
              Set & restart
            </Button>
          </div>

          {secrets.length === 0 ? (
            <EmptyState
              compact
              icon={KeyRoundIcon}
              title={`No secrets for ${selectedApp.slug}`}
              description="Add a key above, or use the CLI."
              hint={`baks secret set --app ${selectedApp.slug} GREETING='hello'`}
            />
          ) : (
            <ul className="divide-y divide-hairline">
              {secrets.map((sec: { key: string; valueMask?: string }) => (
                <li
                  key={sec.key}
                  className="flex flex-col gap-2 px-3 py-2.5 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="min-w-0">
                    <p className="font-mono text-sm text-foreground">
                      {sec.key}
                    </p>
                    <p className="mt-0.5 font-mono text-[11px] text-muted-foreground">
                      {revealedSecrets[sec.key] || sec.valueMask}
                    </p>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      disabled={secretBusy}
                      onClick={() => void onRevealSecret(sec.key)}
                    >
                      Reveal
                    </Button>
                    <Button
                      variant="outline"
                      size="sm"
                      className="text-destructive"
                      disabled={secretBusy}
                      onClick={() => void onUnsetSecret(sec.key)}
                    >
                      Unset
                    </Button>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </section>
      )}
    </div>
  );
}
