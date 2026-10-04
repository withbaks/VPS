"use client";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";

export function GithubSection() {
  const {
    github, repos, githubBusy, patInput, setPatInput, linkRepo, setLinkRepo, linkBranch, setLinkBranch, linkAppName, setLinkAppName, deployBusy, actionMsg, onConnectDev, onConnectPAT, onDisconnectGitHub, onLinkAndDeploy, githubOAuthStartURL,
  } = useDashboard();

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="GitHub"
        description="Connect OAuth, a personal access token, or fixture (dev) mode, then link a repo and deploy."
      />
          <div className="mb-4 flex justify-end"><Badge variant="outline" className="w-fit rounded-md font-mono text-[11px]">
              {github?.connected
                ? `${github.mode} · @${github.login}`
                : "not connected"}
            </Badge>
          </div>

          {github?.note ? (
            <p className="mt-3 text-xs leading-relaxed text-muted-foreground">
              {github.note}
            </p>
          ) : null}

          <div className="mt-4 flex flex-wrap items-center gap-2">
            <Button
              className="rounded-none bg-primary text-primary-foreground hover:bg-primary/90"
              disabled={githubBusy}
              onClick={() => void onConnectDev()}
            >
              {githubBusy ? "Working…" : "Connect fixture (dev)"}
            </Button>
            {github?.oauthConfigured ? (
              <Button
                variant="outline"
                className="rounded-none"
                onClick={() => {
                  window.location.href = githubOAuthStartURL();
                }}
              >
                OAuth with GitHub
              </Button>
            ) : null}
            {github?.connected ? (
              <Button
                variant="outline"
                className="rounded-none"
                disabled={githubBusy}
                onClick={() => void onDisconnectGitHub()}
              >
                Disconnect
              </Button>
            ) : null}
          </div>

          <div className="mt-4 flex flex-col gap-2 sm:flex-row sm:items-center">
            <input
              type="password"
              value={patInput}
              onChange={(e) => setPatInput(e.target.value)}
              placeholder="ghp_… personal access token"
              disabled={githubBusy}
              className="w-full rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px] sm:max-w-md"
            />
            <Button
              variant="outline"
              className="rounded-none"
              disabled={githubBusy || !patInput.trim()}
              onClick={() => void onConnectPAT()}
            >
              Connect PAT
            </Button>
          </div>

          {github?.connected ? (
            <div className="mt-6 border-t border-border pt-5">
              <p className="text-sm font-medium text-foreground">Link repo & deploy</p>
              <div className="mt-3 grid gap-2 sm:grid-cols-[1fr_8rem_8rem_auto]">
                <select
                  value={linkRepo}
                  onChange={(e) => {
                    setLinkRepo(e.target.value);
                    const found = repos.find((r) => r.full_name === e.target.value);
                    if (found?.default_branch) setLinkBranch(found.default_branch);
                  }}
                  className="rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px]"
                >
                  {repos.length === 0 ? (
                    <option value="">No repos</option>
                  ) : (
                    repos.map((r) => (
                      <option key={r.id} value={r.full_name}>
                        {r.full_name}
                        {r.fixture ? " (fixture)" : ""}
                      </option>
                    ))
                  )}
                </select>
                <input
                  type="text"
                  value={linkBranch}
                  onChange={(e) => setLinkBranch(e.target.value)}
                  placeholder="branch"
                  className="rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px]"
                />
                <input
                  type="text"
                  value={linkAppName}
                  onChange={(e) => setLinkAppName(e.target.value)}
                  placeholder="app name"
                  className="rounded-none border border-border bg-background px-3 py-2 font-mono text-sm text-foreground outline-none ring-ring/50 focus:ring-[3px]"
                />
                <Button
                  className="rounded-none bg-primary text-primary-foreground hover:bg-primary/90"
                  disabled={deployBusy || !linkRepo}
                  onClick={() => void onLinkAndDeploy()}
                >
                  {deployBusy ? "Deploying…" : "Link & deploy"}
                </Button>
              </div>
              {github.webhookURL ? (
                <p className="mt-3 font-mono text-[11px] text-muted-foreground">
                  webhook: {github.webhookURL}
                </p>
              ) : null}
            </div>
          ) : null}

          {actionMsg ? (
            <p className="mt-3 font-mono text-xs text-foreground">{actionMsg}</p>
          ) : null}
    </div>
  );
}
