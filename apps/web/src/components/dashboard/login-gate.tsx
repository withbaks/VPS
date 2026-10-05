"use client";

import * as React from "react";
import { MonitorIcon, MoonIcon, SunIcon } from "lucide-react";
import { useTheme } from "next-themes";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { cn } from "cn";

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
  const { theme, setTheme, resolvedTheme } = useTheme();
  const [mounted, setMounted] = React.useState(false);
  React.useEffect(() => setMounted(true), []);

  return (
    <div className="relative flex h-dvh overflow-hidden bg-canvas text-foreground">
      <div className="absolute top-4 right-4 z-30">
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              variant="ghost"
              size="icon-sm"
              className="rounded-full bg-card/50 text-muted-foreground backdrop-blur-md hover:text-foreground"
              aria-label="Color theme"
              title="Color theme"
            >
              {!mounted ? (
                <MonitorIcon aria-hidden="true" />
              ) : resolvedTheme === "dark" ? (
                <MoonIcon aria-hidden="true" />
              ) : (
                <SunIcon aria-hidden="true" />
              )}
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="min-w-40">
            <DropdownMenuLabel>Theme</DropdownMenuLabel>
            {(
              [
                { id: "system", label: "System", icon: MonitorIcon },
                { id: "light", label: "Light", icon: SunIcon },
                { id: "dark", label: "Dark", icon: MoonIcon },
              ] as const
            ).map((opt) => (
              <DropdownMenuItem
                key={opt.id}
                onClick={() => setTheme(opt.id)}
                className={cn(theme === opt.id && "bg-secondary")}
              >
                <opt.icon aria-hidden="true" />
                <span className="flex-1">{opt.label}</span>
                {theme === opt.id ? (
                  <span className="text-[10px] text-muted-foreground">
                    active
                  </span>
                ) : null}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      <aside className="relative hidden w-[42%] flex-col justify-between overflow-hidden border-r border-hairline bg-background px-10 py-12 lg:flex">
        <div
          className="pointer-events-none absolute inset-0"
          style={{
            background:
              "linear-gradient(to bottom, var(--atmosphere-from) 0%, var(--atmosphere-mid) 40%, var(--atmosphere-to) 70%)",
          }}
          aria-hidden="true"
        />
        <div
          className="atmosphere-grain pointer-events-none absolute inset-0"
          aria-hidden="true"
        />
        <div className="relative">
          <p className="text-sm font-medium text-muted-foreground">
            Cloud with Baks
          </p>
          <h1 className="mt-6 max-w-sm text-4xl font-semibold tracking-tight text-foreground">
            Ops for your own VPS.
          </h1>
          <p className="mt-4 max-w-sm text-sm leading-relaxed text-muted-foreground">
            Deploy apps, attach addons, and watch logs from one calm console.
            Your machines, your data.
          </p>
        </div>
        <p className="relative font-mono text-[11px] text-muted-foreground/80">
          Sign in to bind the dashboard to your session and default team.
        </p>
      </aside>

      <main
        className="atmosphere-workspace relative flex flex-1 items-center justify-center overflow-y-auto px-4 py-10"
        aria-labelledby="login-gate-title"
      >
        <div className="glass-panel animate-sheet relative z-10 w-full max-w-md min-w-0 rounded-2xl p-5 sm:p-8">
          <p className="text-xs text-muted-foreground lg:hidden">
            Cloud with Baks
          </p>
          <h1
            id="login-gate-title"
            className="mt-1 text-2xl font-semibold tracking-tight text-foreground"
          >
            Sign in to continue
          </h1>
          <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
            Sign in with any email and name to create your session and team.
          </p>

          {storedEmail && onContinueAsStored ? (
            <div className="mt-5 rounded-xl border border-hairline/60 bg-secondary px-3 py-3">
              <p className="text-sm text-foreground">
                Continue as{" "}
                <span className="font-mono text-xs">{storedEmail}</span>?
              </p>
              <Button
                type="button"
                className="mt-3 w-full"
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
                className="rounded-md border border-destructive/30 bg-status-critical px-3 py-2 text-sm text-status-critical-fg"
                role="alert"
                aria-live="assertive"
              >
                {error}
              </p>
            ) : null}

            <Button
              type="submit"
              className="w-full"
              disabled={busy || !email.trim() || !name.trim()}
            >
              {busy ? "Signing in..." : "Sign in"}
            </Button>
          </form>

          <p className="mt-4 font-mono text-[11px] leading-relaxed text-muted-foreground">
            Session is stored in localStorage (same as Teams login). CLI: baks
            login --email you@example.com --name You
          </p>
        </div>
      </main>
    </div>
  );
}
