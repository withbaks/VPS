"use client";

import {
  AlertCircle,
  AlertTriangle,
  CheckCircle2,
  CircleDashed,
  Loader2,
  XCircle,
  type LucideIcon,
} from "lucide-react";
import { cn } from "cn";

export type StatusTone = "good" | "warn" | "serious" | "critical" | "neutral";

type StatusPillProps = {
  status: string;
  label?: string;
  tone?: StatusTone;
  className?: string;
  spinning?: boolean;
};

/** Quiet solid chrome; tone lives on the icon only. */
const PILL_BASE =
  "bg-secondary text-muted-foreground ring-1 ring-hairline/70";

const TONE_ICON: Record<StatusTone, string> = {
  good: "text-status-good-fg",
  warn: "text-status-warn-fg",
  serious: "text-status-serious-fg",
  critical: "text-status-critical-fg",
  neutral: "text-muted-foreground",
};

function normalizeStatus(status: string): string {
  return status.trim().toLowerCase().replace(/[\s_]+/g, "-");
}

export function resolveStatusTone(status: string): StatusTone {
  const s = normalizeStatus(status);
  if (
    [
      "running",
      "healthy",
      "ok",
      "ready",
      "connected",
      "succeeded",
      "success",
      "live",
      "active",
      "done",
      "available",
    ].includes(s)
  ) {
    return "good";
  }
  if (
    [
      "failed",
      "error",
      "critical",
      "down",
      "crashed",
      "unreachable",
    ].includes(s)
  ) {
    return "critical";
  }
  if (
    [
      "not-connected",
      "disconnected",
      "offline",
      "unavailable",
      "stopped",
      "degraded",
      "missing",
    ].includes(s)
  ) {
    return "serious";
  }
  if (
    [
      "building",
      "deploying",
      "queued",
      "pulling",
      "starting",
      "rolling",
      "pending",
      "progress",
      "warning",
      "warn",
      "collecting",
      "waiting",
    ].includes(s)
  ) {
    return "warn";
  }
  return "neutral";
}

function resolveIcon(
  status: string,
  tone: StatusTone,
): { Icon: LucideIcon; spin: boolean } {
  const s = normalizeStatus(status);
  if (
    [
      "building",
      "deploying",
      "queued",
      "pulling",
      "starting",
      "rolling",
      "pending",
      "progress",
      "collecting",
      "waiting",
    ].includes(s)
  ) {
    return { Icon: Loader2, spin: true };
  }
  if (tone === "good") return { Icon: CheckCircle2, spin: false };
  if (tone === "critical") return { Icon: XCircle, spin: false };
  if (tone === "serious") return { Icon: AlertCircle, spin: false };
  if (tone === "warn") return { Icon: AlertTriangle, spin: false };
  return { Icon: CircleDashed, spin: false };
}

export function formatStatusLabel(status: string): string {
  const s = normalizeStatus(status);
  if (!s) return "unknown";
  return s.replace(/-/g, " ");
}

export function StatusPill({
  status,
  label,
  tone,
  className,
  spinning,
}: StatusPillProps) {
  const resolvedTone = tone ?? resolveStatusTone(status);
  const display = label ?? formatStatusLabel(status);
  const { Icon, spin } = resolveIcon(status, resolvedTone);
  const shouldSpin = spinning ?? spin;

  return (
    <span
      className={cn(
        "inline-flex h-6 w-fit max-w-full items-center gap-1.5 rounded-md px-2 py-0.5 text-xs font-medium capitalize",
        PILL_BASE,
        className,
      )}
    >
      <Icon
        className={cn(
          "size-3.5 shrink-0",
          TONE_ICON[resolvedTone],
          shouldSpin && "motion-safe:animate-spin",
        )}
        aria-hidden
      />
      <span className="truncate text-foreground/80">{display}</span>
    </span>
  );
}
