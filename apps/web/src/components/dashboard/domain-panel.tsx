"use client";

import {
  useEffect,
  useId,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { createPortal } from "react-dom";
import {
  ArrowLeftIcon,
  ChevronDownIcon,
  CopyIcon,
  ExternalLinkIcon,
  GlobeIcon,
  PencilIcon,
  PlusIcon,
  Trash2Icon,
  XIcon,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { useToast } from "@/components/ui/toast";
import { copyText } from "@/components/dashboard/happy-path";
import {
  attachDomain,
  removeDomain,
  type PlatformStatus,
} from "@/lib/api";
import { cn } from "cn";

export type DomainApp = {
  slug: string;
  name: string;
  customDomains?: string[];
  url?: string;
  httpUrl?: string;
};

type EditorState =
  | { mode: "create" }
  | { mode: "edit"; hostname: string }
  | null;

const SHEET_WIDTH = "sm:w-[min(100%,26rem)]";

const fieldClass =
  "h-9 w-full rounded-md border border-hairline-strong bg-card px-2.5 font-mono text-sm text-foreground outline-none focus-visible:ring-[3px] focus-visible:ring-ring/40";

function normalizeHostname(raw: string): string {
  return raw
    .trim()
    .toLowerCase()
    .replace(/^https?:\/\//, "")
    .replace(/\/.*$/, "")
    .replace(/:\d+$/, "");
}

function validateHostname(hostname: string): string | null {
  if (!hostname) return "Enter a hostname like app.example.com";
  if (
    hostname.includes(" ") ||
    hostname.includes("/") ||
    hostname.includes(":")
  ) {
    return "Hostname only. No scheme, path, or port.";
  }
  if (!hostname.includes(".")) {
    return "Use a full hostname with a dot (e.g. blog.example.com)";
  }
  if (
    !/^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$/.test(
      hostname,
    )
  ) {
    return "Hostname looks invalid";
  }
  return null;
}

function domainURL(
  hostname: string,
  status: PlatformStatus | null | undefined,
): string {
  const tlsMode = (status?.tlsMode || "internal").toLowerCase();
  const scheme = tlsMode === "off" ? "http" : "https";
  const port =
    scheme === "https" ? (status?.proxyPort ?? 443) : (status?.httpPort ?? 80);
  if (
    (scheme === "https" && port === 443) ||
    (scheme === "http" && port === 80)
  ) {
    return `${scheme}://${hostname}`;
  }
  return `${scheme}://${hostname}:${port}`;
}

function SheetShell({
  label,
  onBackdrop,
  children,
  layer,
}: {
  label: string;
  onBackdrop?: () => void;
  children: ReactNode;
  layer: "base" | "nested";
}) {
  return (
    <div
      className={cn(
        "fixed inset-0 flex justify-end",
        layer === "base" ? "z-[100]" : "z-[110]",
      )}
    >
      <button
        type="button"
        className={cn(
          "absolute inset-0 animate-overlay-fade",
          layer === "base" ? "bg-black/45" : "bg-black/30",
        )}
        aria-label={
          layer === "base" ? "Close domains panel" : "Close domain editor"
        }
        onClick={onBackdrop}
      />
      <aside
        role="dialog"
        aria-modal="true"
        aria-label={label}
        className={cn(
          "relative flex h-full w-full flex-col border-l border-hairline bg-background shadow-xl animate-sheet-slide",
          SHEET_WIDTH,
        )}
      >
        {children}
      </aside>
    </div>
  );
}

function DomainEditorSheet({
  app,
  status,
  editor,
  existing,
  busy,
  onClose,
  onSave,
}: {
  app: DomainApp;
  status?: PlatformStatus | null;
  editor: Exclude<EditorState, null>;
  existing: string[];
  busy: boolean;
  onClose: () => void;
  onSave: (hostname: string, replacing: string | null) => Promise<void>;
}) {
  const inputId = useId();
  const inputRef = useRef<HTMLInputElement>(null);
  const [value, setValue] = useState(
    editor.mode === "edit" ? editor.hostname : "",
  );

  const normalized = useMemo(() => normalizeHostname(value), [value]);
  const validationError = useMemo(() => {
    if (!value.trim()) return null;
    const base = validateHostname(normalized);
    if (base) return base;
    const replacing = editor.mode === "edit" ? editor.hostname : null;
    if (
      existing.some(
        (d) => d === normalized && d !== normalizeHostname(replacing || ""),
      )
    ) {
      return "That hostname is already attached";
    }
    return null;
  }, [value, normalized, existing, editor]);

  const preview =
    normalized && !validationError ? domainURL(normalized, status) : null;

  useEffect(() => {
    const t = window.setTimeout(() => inputRef.current?.focus(), 40);
    return () => window.clearTimeout(t);
  }, []);

  const isEdit = editor.mode === "edit";
  const title = isEdit ? "Edit domain" : "Add domain";

  return (
    <SheetShell label={title} layer="nested" onBackdrop={onClose}>
      <div className="flex items-center gap-2 border-b border-hairline px-4 py-3">
        <Button
          type="button"
          size="icon-sm"
          variant="ghost"
          aria-label="Back"
          onClick={onClose}
        >
          <ArrowLeftIcon aria-hidden="true" />
        </Button>
        <div className="min-w-0 flex-1">
          <h2 className="truncate text-sm font-semibold text-foreground">
            {title}
          </h2>
          <p className="truncate font-mono text-[11px] text-muted-foreground">
            {isEdit ? editor.hostname : app.name}
          </p>
        </div>
      </div>

      <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-4 py-4">
        <div className="space-y-1.5">
          <label
            htmlFor={inputId}
            className="text-xs font-medium text-muted-foreground"
          >
            Hostname
          </label>
          <input
            ref={inputRef}
            id={inputId}
            type="text"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                if (!busy && value.trim() && !validationError) {
                  void onSave(normalized, isEdit ? editor.hostname : null);
                }
              }
            }}
            placeholder="blog.example.com"
            disabled={busy}
            autoComplete="off"
            spellCheck={false}
            className={cn(
              fieldClass,
              validationError && "border-status-critical-fg/45",
            )}
          />
          {validationError ? (
            <p className="text-[11px] text-status-critical-fg">
              {validationError}
            </p>
          ) : preview ? (
            <p className="truncate font-mono text-[11px] text-muted-foreground">
              {preview}
            </p>
          ) : (
            <p className="text-[11px] text-muted-foreground">
              No scheme or path. Example{" "}
              <span className="font-mono">app.example.com</span>
            </p>
          )}
        </div>

        <p className="text-[11px] leading-relaxed text-muted-foreground">
          {isEdit
            ? "Saves by attaching the new hostname, then removing the old one."
            : "Point DNS at this VPS. Caddy picks up the route within a few seconds."}
        </p>
      </div>

      <div className="flex items-center gap-2 border-t border-hairline px-4 py-3">
        <Button
          type="button"
          size="sm"
          variant="outline"
          className="flex-1"
          disabled={busy}
          onClick={onClose}
        >
          Cancel
        </Button>
        <Button
          type="button"
          size="sm"
          className="flex-1"
          disabled={busy || !value.trim() || Boolean(validationError)}
          onClick={() =>
            void onSave(normalized, isEdit ? editor.hostname : null)
          }
        >
          {busy ? "Saving…" : isEdit ? "Save" : "Attach"}
        </Button>
      </div>
    </SheetShell>
  );
}

const CA_ROOT_PATH =
  "BAKS_AGENT_HOME/caddy/data/caddy/pki/authorities/local/root.crt";

function SetupGuide({
  appSlug,
  baseDomain,
  tlsMode,
  proxyPort,
  open,
  onToggle,
  onCopy,
}: {
  appSlug: string;
  baseDomain: string;
  tlsMode: string;
  proxyPort?: number;
  open: boolean;
  onToggle: () => void;
  onCopy: (value: string, label: string) => void;
}) {
  const defaultHost = `${appSlug}.${baseDomain}`;
  const httpsPort = proxyPort && proxyPort !== 443 ? `:${proxyPort}` : "";
  const curlTip = `curl -k https://${defaultHost}${httpsPort}`;

  return (
    <div className="border-b border-hairline">
      <button
        type="button"
        className="flex w-full items-center gap-1.5 px-4 py-2 text-left text-xs text-muted-foreground hover:bg-well/40 hover:text-foreground"
        aria-expanded={open}
        onClick={onToggle}
      >
        <ChevronDownIcon
          className={cn(
            "size-3.5 shrink-0 transition-transform",
            open ? "rotate-0" : "-rotate-90",
          )}
          aria-hidden="true"
        />
        Setup guide
        <Badge
          variant="outline"
          className="ml-auto rounded-sm font-mono text-[10px] capitalize"
        >
          tls {tlsMode}
        </Badge>
      </button>

      {open ? (
        <div className="space-y-3 border-t border-hairline bg-well/25 px-4 py-3">
          <div className="space-y-1.5">
            <p className="text-[10px] font-medium tracking-wide text-muted-foreground uppercase">
              DNS
            </p>
            <p className="text-[11px] leading-snug text-foreground/85">
              Point an A/AAAA or CNAME record at this VPS.
            </p>
            <div className="flex items-center gap-1.5 rounded-md border border-hairline bg-card/70 px-2 py-1.5">
              <span className="min-w-0 flex-1 truncate font-mono text-[11px] text-foreground">
                {defaultHost}
              </span>
              <span className="shrink-0 text-[10px] text-muted-foreground">
                default
              </span>
              <Button
                type="button"
                size="icon-xs"
                variant="ghost"
                aria-label="Copy default host"
                onClick={() => onCopy(defaultHost, "Default host")}
              >
                <CopyIcon aria-hidden="true" />
              </Button>
            </div>
          </div>

          <div className="space-y-1.5">
            <p className="text-[10px] font-medium tracking-wide text-muted-foreground uppercase">
              TLS
            </p>
            {tlsMode === "acme" ? (
              <p className="text-[11px] leading-snug text-foreground/85">
                Public Let&apos;s Encrypt certs after DNS resolves here. Keep
                ports 80 and 443 open.
              </p>
            ) : tlsMode === "off" ? (
              <p className="text-[11px] leading-snug text-foreground/85">
                TLS is off. Custom domains serve over HTTP only.
              </p>
            ) : (
              <>
                <p className="text-[11px] leading-snug text-foreground/85">
                  Internal CA. Browsers may warn until you trust the local Caddy
                  root. Not public Let&apos;s Encrypt.
                </p>
                <div className="space-y-1">
                  <p className="text-[10px] text-muted-foreground">
                    Trust this CA
                  </p>
                  <div className="flex items-start gap-1.5 rounded-md border border-hairline bg-card/70 px-2 py-1.5">
                    <code className="min-w-0 flex-1 break-all font-mono text-[10px] leading-snug text-foreground">
                      {CA_ROOT_PATH}
                    </code>
                    <Button
                      type="button"
                      size="icon-xs"
                      variant="ghost"
                      className="shrink-0"
                      aria-label="Copy CA path"
                      onClick={() => onCopy(CA_ROOT_PATH, "CA path")}
                    >
                      <CopyIcon aria-hidden="true" />
                    </Button>
                  </div>
                </div>
                <div className="space-y-1">
                  <p className="text-[10px] text-muted-foreground">
                    Or skip trust for a quick check
                  </p>
                  <div className="flex items-center gap-1.5 rounded-md border border-hairline bg-card/70 px-2 py-1.5">
                    <code className="min-w-0 flex-1 truncate font-mono text-[11px] text-foreground">
                      {curlTip}
                    </code>
                    <Button
                      type="button"
                      size="icon-xs"
                      variant="ghost"
                      aria-label="Copy curl command"
                      onClick={() => onCopy(curlTip, "Curl command")}
                    >
                      <CopyIcon aria-hidden="true" />
                    </Button>
                  </div>
                </div>
              </>
            )}
          </div>
        </div>
      ) : null}
    </div>
  );
}

export function DomainPanel({
  app,
  status,
  onClose,
  onChanged,
}: {
  app: DomainApp;
  status?: PlatformStatus | null;
  onClose: () => void;
  onChanged: () => Promise<unknown> | unknown;
}) {
  const { toast } = useToast();
  const [portalReady, setPortalReady] = useState(false);
  const [editor, setEditor] = useState<EditorState>(null);
  const [confirmRemove, setConfirmRemove] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [setupOpen, setSetupOpen] = useState(false);

  const domains = app.customDomains ?? [];
  const tlsMode = (status?.tlsMode || "internal").toLowerCase();
  const baseDomain = status?.baseDomain || "localhost";

  useEffect(() => {
    setPortalReady(true);
  }, []);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key !== "Escape") return;
      if (editor) {
        setEditor(null);
        return;
      }
      onClose();
    }
    window.addEventListener("keydown", onKey);
    const prev = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      window.removeEventListener("keydown", onKey);
      document.body.style.overflow = prev;
    };
  }, [editor, onClose]);

  async function handleSave(hostname: string, replacing: string | null) {
    if (busy) return;
    setBusy(true);
    try {
      if (replacing) {
        const old = normalizeHostname(replacing);
        if (old === hostname) {
          toast("No changes to save");
          setEditor(null);
          return;
        }
        await attachDomain(app.slug, hostname);
        await removeDomain(app.slug, old);
        toast(`Updated to ${hostname}`, { tone: "good" });
      } else {
        await attachDomain(app.slug, hostname);
        toast(`Attached ${hostname}`, { tone: "good" });
      }
      setEditor(null);
      await onChanged();
    } catch (err) {
      toast(err instanceof Error ? err.message : "Domain update failed", {
        tone: "critical",
      });
    } finally {
      setBusy(false);
    }
  }

  async function handleRemove(domain: string) {
    if (busy) return;
    setBusy(true);
    try {
      await removeDomain(app.slug, domain);
      toast(`Removed ${domain}`, { tone: "good" });
      setConfirmRemove(null);
      await onChanged();
    } catch (err) {
      toast(err instanceof Error ? err.message : "Remove domain failed", {
        tone: "critical",
      });
    } finally {
      setBusy(false);
    }
  }

  async function handleCopy(value: string, label = "Value") {
    await copyText(value);
    toast(`${label} copied`);
  }

  if (!portalReady) return null;

  return createPortal(
    <>
      <SheetShell
        label={`Domains for ${app.name}`}
        layer="base"
        onBackdrop={editor ? undefined : onClose}
      >
        <div className="flex items-start justify-between gap-3 border-b border-hairline px-4 py-3.5">
          <div className="min-w-0">
            <p className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
              Domains
            </p>
            <h2 className="mt-0.5 truncate text-base font-semibold text-foreground">
              {app.name}
            </h2>
            <p className="mt-0.5 font-mono text-[11px] text-muted-foreground">
              {domains.length} custom
              {status?.tlsMode ? ` · tls ${status.tlsMode}` : ""}
            </p>
          </div>
          <Button
            type="button"
            size="icon-sm"
            variant="ghost"
            aria-label="Close"
            onClick={onClose}
          >
            <XIcon aria-hidden="true" />
          </Button>
        </div>

        <div className="min-h-0 flex-1 overflow-y-auto">
          <SetupGuide
            appSlug={app.slug}
            baseDomain={baseDomain}
            tlsMode={tlsMode}
            proxyPort={status?.proxyPort}
            open={setupOpen}
            onToggle={() => setSetupOpen((v) => !v)}
            onCopy={(value, label) => void handleCopy(value, label)}
          />

          {domains.length === 0 ? (
            <EmptyState
              compact
              icon={GlobeIcon}
              title="No custom domains"
              description="Attach a hostname to serve this app on your own domain."
              className="px-4"
            />
          ) : (
            <ul className="divide-y divide-hairline">
              {domains.map((domain) => {
                const url = domainURL(domain, status);
                const confirming = confirmRemove === domain;
                return (
                  <li key={domain} className="px-4 py-3">
                    <div className="flex items-start justify-between gap-2">
                      <div className="min-w-0">
                        <p className="truncate font-mono text-sm text-foreground">
                          {domain}
                        </p>
                        <a
                          href={url}
                          target="_blank"
                          rel="noreferrer"
                          className="mt-0.5 block truncate font-mono text-[11px] text-muted-foreground underline-offset-2 hover:text-foreground hover:underline"
                        >
                          {url}
                        </a>
                      </div>
                    </div>

                    {confirming ? (
                      <div className="mt-2 flex flex-wrap items-center gap-1.5">
                        <p className="mr-auto text-[11px] text-status-critical-fg">
                          Remove this domain?
                        </p>
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={busy}
                          onClick={() => setConfirmRemove(null)}
                        >
                          Keep
                        </Button>
                        <Button
                          size="sm"
                          variant="destructive"
                          disabled={busy}
                          onClick={() => void handleRemove(domain)}
                        >
                          {busy ? "Removing…" : "Remove"}
                        </Button>
                      </div>
                    ) : (
                      <div className="mt-2 flex flex-wrap gap-1">
                        <Button asChild size="sm" variant="outline">
                          <a href={url} target="_blank" rel="noreferrer">
                            <ExternalLinkIcon
                              aria-hidden="true"
                              className="size-3.5"
                            />
                            Open
                          </a>
                        </Button>
                        <Button
                          size="sm"
                          variant="ghost"
                          onClick={() => void handleCopy(domain, "Hostname")}
                        >
                          <CopyIcon aria-hidden="true" className="size-3.5" />
                          Copy
                        </Button>
                        <Button
                          size="sm"
                          variant="ghost"
                          disabled={busy}
                          onClick={() => {
                            setConfirmRemove(null);
                            setEditor({ mode: "edit", hostname: domain });
                          }}
                        >
                          <PencilIcon
                            aria-hidden="true"
                            className="size-3.5"
                          />
                          Edit
                        </Button>
                        <Button
                          size="sm"
                          variant="ghost"
                          disabled={busy}
                          onClick={() => setConfirmRemove(domain)}
                        >
                          <Trash2Icon
                            aria-hidden="true"
                            className="size-3.5"
                          />
                          Remove
                        </Button>
                      </div>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
        </div>

        <div className="border-t border-hairline px-4 py-3">
          <Button
            size="sm"
            className="w-full"
            onClick={() => {
              setConfirmRemove(null);
              setEditor({ mode: "create" });
            }}
          >
            <PlusIcon aria-hidden="true" className="size-3.5" />
            Add domain
          </Button>
        </div>
      </SheetShell>

      {editor ? (
        <DomainEditorSheet
          app={app}
          status={status}
          editor={editor}
          existing={domains}
          busy={busy}
          onClose={() => setEditor(null)}
          onSave={handleSave}
        />
      ) : null}
    </>,
    document.body,
  );
}
