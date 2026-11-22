"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { createPortal } from "react-dom";
import { XIcon } from "lucide-react";
import { cn } from "cn";

type ToastTone = "default" | "good" | "critical";

type ToastItem = {
  id: string;
  message: string;
  tone: ToastTone;
};

type ToastOptions = {
  tone?: ToastTone;
  durationMs?: number;
};

type ToastContextValue = {
  toast: (message: string, options?: ToastOptions) => void;
};

const ToastContext = createContext<ToastContextValue | null>(null);

const DEFAULT_DURATION = 2600;

export function ToastProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<ToastItem[]>([]);
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  const dismiss = useCallback((id: string) => {
    setItems((prev) => prev.filter((t) => t.id !== id));
  }, []);

  const toast = useCallback(
    (message: string, options?: ToastOptions) => {
      const id = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
      const tone = options?.tone ?? "default";
      const durationMs = options?.durationMs ?? DEFAULT_DURATION;
      setItems((prev) => [...prev.slice(-3), { id, message, tone }]);
      window.setTimeout(() => dismiss(id), durationMs);
    },
    [dismiss],
  );

  const value = useMemo(() => ({ toast }), [toast]);

  return (
    <ToastContext.Provider value={value}>
      {children}
      {mounted
        ? createPortal(
            <div
              className="pointer-events-none fixed inset-x-0 bottom-0 z-[200] flex flex-col items-center gap-2 p-4 sm:items-end"
              aria-live="polite"
              aria-relevant="additions"
            >
              {items.map((item) => (
                <div
                  key={item.id}
                  role="status"
                  className={cn(
                    "pointer-events-auto flex max-w-sm items-start gap-3 rounded-xl border px-3.5 py-2.5 text-sm shadow-lg animate-rise",
                    item.tone === "good" &&
                      "border-status-good/40 bg-status-good text-status-good-fg",
                    item.tone === "critical" &&
                      "border-status-critical/40 bg-status-critical text-status-critical-fg",
                    item.tone === "default" &&
                      "border-hairline bg-card text-foreground",
                  )}
                >
                  <p className="min-w-0 flex-1 leading-snug">{item.message}</p>
                  <button
                    type="button"
                    aria-label="Dismiss"
                    className="shrink-0 rounded-md p-0.5 opacity-60 hover:opacity-100"
                    onClick={() => dismiss(item.id)}
                  >
                    <XIcon className="size-3.5" aria-hidden="true" />
                  </button>
                </div>
              ))}
            </div>,
            document.body,
          )
        : null}
    </ToastContext.Provider>
  );
}

export function useToast() {
  const ctx = useContext(ToastContext);
  if (!ctx) {
    throw new Error("useToast must be used within ToastProvider");
  }
  return ctx;
}
