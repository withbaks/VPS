"use client";

import { Button } from "@/components/ui/button";

/** Shared day-one ladder used by Overview + Apps empty states. */
export const HAPPY_PATH_LOGIN =
  "baks login --email you@example.com --name You";
export const HAPPY_PATH_DEPLOY =
  "baks deploy --name hello --dir examples/hello";
export const HAPPY_PATH_OPEN = "open http://hello.localhost:43181";
export const HAPPY_PATH_OPEN_HTTPS = "https://hello.localhost:43180";
export const HAPPY_PATH_TRUST =
  "curl -k https://hello.localhost:43180";

export const HAPPY_PATH_STEPS = [
  "make bootstrap   # or: baks init",
  "baks doctor",
  "Sign in on the dashboard (email + name)",
  "Deploy example hello from Apps (or CLI)",
  `${HAPPY_PATH_OPEN}   # HTTP, no cert warning`,
] as const;

export function copyText(text: string) {
  return navigator.clipboard?.writeText(text).catch(() => undefined);
}

export function HappyPathLadder({
  title = "No apps yet",
  teamSlug,
  showWrongTeamHint,
  onDeployClick,
}: {
  title?: string;
  teamSlug?: string;
  showWrongTeamHint?: boolean;
  onDeployClick?: () => void;
}) {
  return (
    <div className="rounded-lg border border-dashed border-border bg-muted px-5 py-8">
      <p className="text-lg font-medium text-foreground">{title}</p>
      <p className="mt-2 max-w-md text-sm leading-relaxed text-muted-foreground">
        Bootstrap once, sign in with email + name, then deploy the sample app
        from the dashboard. Open the HTTP demo URL to avoid browser cert
        warnings.
      </p>
      {showWrongTeamHint ? (
        <p className="mt-3 max-w-lg rounded-none border border-border bg-card px-3 py-2 text-sm text-foreground">
          You are viewing team{" "}
          <span className="font-mono">{teamSlug || "personal"}</span>. Apps may
          live on another team - switch with the team control in the header, or
          sign in again / run{" "}
          <code className="font-mono text-xs">{HAPPY_PATH_LOGIN}</code>.
        </p>
      ) : null}
      <ol className="mt-5 space-y-2 font-mono text-xs text-muted-foreground">
        {HAPPY_PATH_STEPS.map((step, i) => (
          <li key={step}>
            {i + 1}. {step}
          </li>
        ))}
      </ol>
      <div className="mt-4 flex flex-wrap gap-2">
        {onDeployClick ? (
          <Button
            size="sm"
            className="rounded-none"
            onClick={onDeployClick}
          >
            Deploy example hello
          </Button>
        ) : null}
        <Button
          size="sm"
          variant="outline"
          className="rounded-none"
          onClick={() => copyText(HAPPY_PATH_LOGIN)}
        >
          Copy login
        </Button>
        <Button
          size="sm"
          variant="outline"
          className="rounded-none"
          onClick={() => copyText(HAPPY_PATH_DEPLOY)}
        >
          Copy CLI deploy
        </Button>
      </div>
    </div>
  );
}

export function CopyTeamLoginButton() {
  return (
    <Button
      size="sm"
      className="rounded-none"
      onClick={() => copyText(HAPPY_PATH_LOGIN)}
    >
      Copy team login
    </Button>
  );
}
