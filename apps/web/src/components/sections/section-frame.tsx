"use client";

import type { ReactNode } from "react";
import { PageHeader } from "@/components/layout/page-header";

/** Wraps extracted section bodies with a shared PageHeader. */
export function SectionFrame({
  title,
  description,
  badge,
  actions,
  children,
}: {
  title: string;
  description: string;
  badge?: ReactNode;
  actions?: ReactNode;
  children: ReactNode;
}) {
  return (
    <div>
      <PageHeader
        title={title}
        description={description}
        badge={badge}
        actions={actions}
      />
      {children}
    </div>
  );
}
