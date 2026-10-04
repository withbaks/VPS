"use client";

import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";

export function SecretsSection() {
  const {
    selectedApp, status, secrets, secretBusy, secretKey, setSecretKey, secretValue, setSecretValue, revealedSecrets, onSetSecret, onRevealSecret, onUnsetSecret,
  } = useDashboard();

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Secrets"
        description="AES-256-GCM at rest via BAKS_SECRETS_KEY. List masks values; reveal is audited."
      />
          <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
            
          </div>

          <div className="mt-5 flex flex-col gap-2 sm:flex-row sm:items-center">
            <input
              type="text"
              value={secretKey}
              onChange={(e) => setSecretKey(e.target.value)}
              placeholder="KEY"
              className="w-full rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px] sm:w-40"
            />
            <input
              type="password"
              value={secretValue}
              onChange={(e) => setSecretValue(e.target.value)}
              placeholder="value"
              className="w-full flex-1 rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px]"
            />
            <Button
              className="rounded-none bg-primary text-primary-foreground hover:bg-primary/90"
              disabled={!selectedApp || !secretKey.trim() || !secretValue || secretBusy}
              onClick={() => void onSetSecret()}
            >
              Set & restart
            </Button>
          </div>

          {!selectedApp ? (
            <p className="mt-4 font-mono text-[11px] text-muted-foreground">
              Select an app above to manage secrets.
            </p>
          ) : secrets.length === 0 ? (
            <div className="mt-5 rounded-lg border border-dashed border-border bg-muted px-5 py-6">
              <p className="text-sm text-muted-foreground">
                No secrets for{" "}
                <code className="font-mono text-xs">{selectedApp.slug}</code> yet.
                Try{" "}
                <code className="font-mono text-xs">
                  baks secret set --app {selectedApp.slug} GREETING=&apos;…&apos;
                </code>
                .
              </p>
            </div>
          ) : (
            <ul className="mt-5 divide-y divide-border">
              {secrets.map((sec) => (
                <li
                  key={sec.key}
                  className="flex flex-col gap-3 py-4 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="min-w-0">
                    <p className="font-mono text-sm text-foreground">{sec.key}</p>
                    <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                      {revealedSecrets[sec.key] || sec.valueMask}
                    </p>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <Button
                      variant="outline"
                      className="rounded-none"
                      disabled={secretBusy}
                      onClick={() => void onRevealSecret(sec.key)}
                    >
                      Reveal
                    </Button>
                    <Button
                      variant="outline"
                      className="rounded-none text-destructive"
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
    </div>
  );
}
