"use client";

import { FolderGit2Icon, KeyRoundIcon, Link2Icon } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Combobox } from "@/components/ui/combobox";
import { EmptyState } from "@/components/ui/empty-state";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";

const fieldClass =
  "h-8 w-full rounded-md border border-hairline-strong bg-card px-2.5 font-mono text-sm text-foreground outline-none focus-visible:ring-[3px] focus-visible:ring-ring/40";

export function GithubSection() {
  const {
    github,
    repos,
    githubBusy,
    patInput,
    setPatInput,
    linkRepo,
    setLinkRepo,
    linkBranch,
    setLinkBranch,
    linkAppName,
    setLinkAppName,
    deployBusy,
    actionMsg,
    onConnectDev,
    onConnectPAT,
    onDisconnectGitHub,
    onLinkAndDeploy,
    githubOAuthStartURL,
    startGitHubOAuth,
  } = useDashboard();

  const connected = Boolean(github?.connected);

  async function onOAuthConnect() {
    try {
      const url = await startGitHubOAuth();
      window.location.href = url;
    } catch {
      // Fall back only if somehow start fails without oauthConfigured
      window.location.href = githubOAuthStartURL();
    }
  }

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="GitHub"
        description="Connect your GitHub account, link a repo, then deploy from the control plane."
        badge={
          <Badge
            variant="outline"
            className="rounded-sm font-mono text-[11px]"
          >
            {connected ? `${github?.mode} · @${github?.login}` : "not connected"}
          </Badge>
        }
      />

      <div className="grid min-w-0 gap-4 md:grid-cols-[1.2fr_1fr]">
        <section className="glass-panel overflow-hidden rounded-xl">
          <div className="flex items-center gap-2 border-b border-hairline px-3 py-2.5">
            <FolderGit2Icon
              aria-hidden="true"
              className="size-4 text-muted-foreground"
            />
            <p className="text-sm font-medium text-foreground">Connection</p>
          </div>

          {!connected ? (
            <div className="space-y-4 p-3">
              {github?.note ? (
                <p className="rounded-md bg-well px-2.5 py-2 text-xs leading-relaxed text-muted-foreground ring-1 ring-hairline">
                  {github.note}
                </p>
              ) : null}

              <div className="flex flex-wrap gap-2">
                {github?.oauthConfigured ? (
                  <Button
                    size="sm"
                    disabled={githubBusy}
                    onClick={() => void onOAuthConnect()}
                  >
                    Connect with GitHub
                  </Button>
                ) : null}
                <Button
                  size="sm"
                  variant={github?.oauthConfigured ? "outline" : "default"}
                  disabled={githubBusy}
                  onClick={() => void onConnectDev()}
                >
                  {githubBusy ? "Working…" : "Connect fixture (dev)"}
                </Button>
              </div>

              <div className="space-y-1.5 border-t border-hairline pt-3">
                <label
                  htmlFor="github-pat"
                  className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground"
                >
                  <KeyRoundIcon aria-hidden="true" className="size-3.5" />
                  Personal access token
                </label>
                <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                  <input
                    id="github-pat"
                    type="password"
                    value={patInput}
                    onChange={(e) => setPatInput(e.target.value)}
                    placeholder="ghp_…"
                    disabled={githubBusy}
                    autoComplete="off"
                    className={fieldClass}
                  />
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={githubBusy || !patInput.trim()}
                    onClick={() => void onConnectPAT()}
                  >
                    Connect PAT
                  </Button>
                </div>
              </div>
            </div>
          ) : (
            <div className="space-y-3 p-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-sm text-muted-foreground">
                  Signed in as{" "}
                  <span className="font-mono text-foreground">
                    @{github?.login}
                  </span>
                  {github?.mode ? (
                    <span className="text-muted-foreground">
                      {" "}
                      · {github.mode}
                    </span>
                  ) : null}
                </p>
                <Button
                  size="sm"
                  variant="outline"
                  disabled={githubBusy}
                  onClick={() => void onDisconnectGitHub()}
                >
                  Disconnect
                </Button>
              </div>
              {github?.note ? (
                <p className="text-xs text-muted-foreground">{github.note}</p>
              ) : null}
              {github?.webhookURL ? (
                <p className="break-all font-mono text-[11px] text-muted-foreground">
                  webhook: {github.webhookURL}
                </p>
              ) : null}
            </div>
          )}
        </section>

        <section className="glass-panel overflow-hidden rounded-xl">
          <div className="flex items-center gap-2 border-b border-hairline px-3 py-2.5">
            <Link2Icon
              aria-hidden="true"
              className="size-4 text-muted-foreground"
            />
            <p className="text-sm font-medium text-foreground">
              Link & deploy
            </p>
          </div>

          {!connected ? (
            <EmptyState
              compact
              icon={Link2Icon}
              title="Connect GitHub first"
              description="OAuth, PAT, or fixture mode unlocks repo linking."
            />
          ) : (
            <div className="space-y-3 p-3">
              <div className="space-y-1">
                <label
                  htmlFor="link-repo"
                  className="text-xs font-medium text-muted-foreground"
                >
                  Repository
                </label>
                <Combobox
                  options={repos.map(
                    (r: {
                      id: string | number;
                      full_name: string;
                      fixture?: boolean;
                      default_branch?: string;
                    }) => ({
                      value: r.full_name,
                      label: r.full_name,
                      description: r.fixture ? "fixture" : undefined,
                    }),
                  )}
                  value={linkRepo || undefined}
                  onValueChange={(fullName) => {
                    setLinkRepo(fullName);
                    const found = repos.find(
                      (r: { full_name: string; default_branch?: string }) =>
                        r.full_name === fullName,
                    );
                    if (found?.default_branch)
                      setLinkBranch(found.default_branch);
                  }}
                  disabled={repos.length === 0}
                  placeholder="Select repository"
                  searchPlaceholder="Search repos…"
                  emptyText="No repos found."
                  aria-label="Repository"
                />
              </div>
              <div className="grid gap-2 sm:grid-cols-2">
                <div className="space-y-1">
                  <label
                    htmlFor="link-branch"
                    className="text-xs font-medium text-muted-foreground"
                  >
                    Branch
                  </label>
                  <input
                    id="link-branch"
                    type="text"
                    value={linkBranch}
                    onChange={(e) => setLinkBranch(e.target.value)}
                    placeholder="main"
                    className={fieldClass}
                  />
                </div>
                <div className="space-y-1">
                  <label
                    htmlFor="link-app-name"
                    className="text-xs font-medium text-muted-foreground"
                  >
                    App name
                  </label>
                  <input
                    id="link-app-name"
                    type="text"
                    value={linkAppName}
                    onChange={(e) => setLinkAppName(e.target.value)}
                    placeholder="hello"
                    className={fieldClass}
                  />
                </div>
              </div>
              <Button
                size="sm"
                className="w-full sm:w-auto"
                disabled={deployBusy || !linkRepo}
                onClick={() => void onLinkAndDeploy()}
              >
                {deployBusy ? "Deploying…" : "Link & deploy"}
              </Button>
            </div>
          )}
        </section>
      </div>

      {actionMsg ? (
        <p
          className="font-mono text-xs text-foreground"
          role="status"
          aria-live="polite"
        >
          {actionMsg}
        </p>
      ) : null}
    </div>
  );
}
