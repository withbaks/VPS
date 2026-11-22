"use client";

import { useId, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export function OnboardingGate({
  email,
  initialName,
  requireName,
  busy,
  error,
  onSubmit,
}: {
  email: string;
  initialName?: string;
  requireName?: boolean;
  busy?: boolean;
  error?: string;
  onSubmit: (payload: {
    name: string;
    newPassword: string;
  }) => Promise<boolean>;
}) {
  const nameId = useId();
  const passId = useId();
  const confirmId = useId();
  const [name, setName] = useState(initialName || "");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [localError, setLocalError] = useState("");
  const [saving, setSaving] = useState(false);

  async function submit() {
    setLocalError("");
    if (requireName && !name.trim()) {
      setLocalError("Add your name to continue.");
      return;
    }
    if (password.length < 8) {
      setLocalError("Password must be at least 8 characters.");
      return;
    }
    if (password !== confirm) {
      setLocalError("Passwords do not match.");
      return;
    }
    setSaving(true);
    const ok = await onSubmit({ name: name.trim(), newPassword: password });
    setSaving(false);
    if (!ok) return;
  }

  return (
    <div className="atmosphere-workspace flex h-dvh items-center justify-center overflow-y-auto px-4 py-10 text-foreground">
      <div className="glass-panel w-full max-w-md rounded-2xl p-5 sm:p-8">
        <p className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
          Welcome
        </p>
        <h1 className="mt-1 text-2xl font-semibold tracking-tight text-foreground">
          Finish setting up
        </h1>
        <p className="mt-2 text-sm leading-relaxed text-muted-foreground">
          Signed in as{" "}
          <span className="font-mono text-xs text-foreground">{email}</span>.
          Choose a new password
          {requireName ? " and confirm your name" : ""}.
        </p>

        <form
          className="mt-5 space-y-4"
          onSubmit={(e) => {
            e.preventDefault();
            void submit();
          }}
        >
          {requireName ? (
            <div className="space-y-1.5">
              <label
                htmlFor={nameId}
                className="text-xs font-medium text-muted-foreground"
              >
                Name
              </label>
              <Input
                id={nameId}
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Your name"
                autoComplete="name"
                required
              />
            </div>
          ) : null}

          <div className="space-y-1.5">
            <label
              htmlFor={passId}
              className="text-xs font-medium text-muted-foreground"
            >
              New password
            </label>
            <Input
              id={passId}
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="At least 8 characters"
              autoComplete="new-password"
              minLength={8}
              required
            />
          </div>

          <div className="space-y-1.5">
            <label
              htmlFor={confirmId}
              className="text-xs font-medium text-muted-foreground"
            >
              Confirm password
            </label>
            <Input
              id={confirmId}
              type="password"
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
              placeholder="Repeat password"
              autoComplete="new-password"
              minLength={8}
              required
            />
          </div>

          {localError || error ? (
            <p
              className="rounded-md border border-destructive/30 bg-status-critical px-3 py-2 text-sm text-status-critical-fg"
              role="alert"
            >
              {localError || error}
            </p>
          ) : null}

          <Button
            type="submit"
            className="w-full"
            disabled={saving || busy}
          >
            {saving || busy ? "Saving..." : "Save and continue"}
          </Button>
        </form>
      </div>
    </div>
  );
}
