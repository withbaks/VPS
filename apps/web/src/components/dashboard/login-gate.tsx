"use client";

import * as React from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export function LoginGate({
  email,
  name,
  onEmailChange,
  onNameChange,
  onContinue,
  busy,
  error,
  storedEmail,
  onContinueAsStored,
}: {
  email: string;
  name: string;
  onEmailChange: (v: string) => void;
  onNameChange: (v: string) => void;
  onContinue: () => void;
  busy?: boolean;
  error?: string;
  storedEmail?: string;
  onContinueAsStored?: () => void;
}) {
  return (
    <div className="flex min-h-screen items-center justify-center bg-canvas px-4 py-10 text-foreground">
      <main
        className="w-full max-w-md rounded-xl bg-card p-6 ring-1 ring-foreground/10 sm:p-8"
        aria-labelledby="login-gate-title"
      >
        <p className="text-[11px] font-semibold uppercase tracking-[0.14em] text-muted-foreground">
          Cloud with Baks
        </p>
        <h1
          id="login-gate-title"
          className="mt-2 text-2xl font-medium tracking-tight text-foreground"
        >
          Sign in to continue
        </h1>
        <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
          Soft-auth alone can leave you on an empty personal team. Sign in so
          the dashboard uses your session and default team.
        </p>

        {storedEmail && onContinueAsStored ? (
          <div className="mt-5 rounded-md border border-border bg-muted/50 px-3 py-3">
            <p className="text-sm text-foreground">
              Continue as{" "}
              <span className="font-mono text-xs">{storedEmail}</span>?
            </p>
            <Button
              type="button"
              className="mt-3 w-full rounded-none"
              disabled={busy}
              onClick={onContinueAsStored}
            >
              {busy ? "Signing in..." : `Continue as ${storedEmail}`}
            </Button>
          </div>
        ) : null}

        <form
          className="mt-5 space-y-4"
          onSubmit={(e) => {
            e.preventDefault();
            onContinue();
          }}
        >
          <div className="space-y-1.5">
            <label
              htmlFor="login-email"
              className="text-xs font-medium text-muted-foreground"
            >
              Email
            </label>
            <Input
              id="login-email"
              type="email"
              autoComplete="email"
              required
              value={email}
              onChange={(e) => onEmailChange(e.target.value)}
              placeholder="you@example.com"
              aria-required="true"
            />
          </div>
          <div className="space-y-1.5">
            <label
              htmlFor="login-name"
              className="text-xs font-medium text-muted-foreground"
            >
              Name
            </label>
            <Input
              id="login-name"
              type="text"
              autoComplete="name"
              required
              value={name}
              onChange={(e) => onNameChange(e.target.value)}
              placeholder="You"
              aria-required="true"
            />
          </div>

          {error ? (
            <p
              className="rounded-none border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm text-destructive"
              role="alert"
            >
              {error}
            </p>
          ) : null}

          <Button
            type="submit"
            className="w-full rounded-none"
            disabled={busy || !email.trim() || !name.trim()}
          >
            {busy ? "Signing in..." : "Sign in"}
          </Button>
        </form>

        <p className="mt-4 font-mono text-[11px] leading-relaxed text-muted-foreground">
          Session is stored in localStorage (same as Teams login). CLI: baks
          login --email you@example.com --name You
        </p>
      </main>
    </div>
  );
}
