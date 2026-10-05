import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";
import { EmptyState } from "@/components/ui/empty-state";
import { Badge } from "@/components/ui/badge";

/** @deprecated Prefer EmptyState. Kept for PhaseEmptyState and older call sites. */
export function Placeholder({
  title,
  description,
  actions,
  sample,
  children,
  className,
  icon,
}: {
  title: string;
  description?: string;
  actions?: ReactNode;
  sample?: boolean;
  children?: ReactNode;
  className?: string;
  icon?: LucideIcon;
}) {
  return (
    <EmptyState
      icon={icon}
      title={title}
      description={description}
      actions={actions}
      className={className}
    >
      {sample ? (
        <Badge variant="secondary" className="mt-2 rounded-sm">
          Sample data
        </Badge>
      ) : null}
      {children}
    </EmptyState>
  );
}
