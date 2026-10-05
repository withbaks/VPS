import type { LucideIcon } from "lucide-react";
import {
  Boxes,
  FileText,
  Activity,
  Scaling,
  RefreshCw,
  GitBranch,
  Eye,
  Shield,
  Database,
  KeyRound,
  Sparkles,
  Users,
  LayoutDashboard,
} from "lucide-react";

export type NavItem = {
  title: string;
  href: string;
  icon: LucideIcon;
  description?: string;
};

export type NavGroup = {
  title: string;
  items: NavItem[];
  /** When true, group starts collapsed in the sidebar */
  collapsible?: boolean;
  defaultOpen?: boolean;
};

/** Ordered by how often ops opens it. */
export const navGroups: NavGroup[] = [
  {
    title: "Overview",
    items: [
      {
        title: "Dashboard",
        href: "/",
        icon: LayoutDashboard,
        description: "Platform status and apps summary",
      },
    ],
  },
  {
    title: "Monitoring",
    items: [
      {
        title: "Apps",
        href: "/apps",
        icon: Boxes,
        description: "Apps list and deploy status",
      },
      {
        title: "Logs",
        href: "/logs",
        icon: FileText,
        description: "Container logs and rollback",
      },
      {
        title: "Metrics",
        href: "/metrics",
        icon: Activity,
        description: "CPU, memory, and restarts",
      },
    ],
  },
  {
    title: "Data",
    items: [
      {
        title: "Addons",
        href: "/addons",
        icon: Database,
        description: "Postgres and Redis sidecars",
      },
      {
        title: "Secrets",
        href: "/secrets",
        icon: KeyRound,
        description: "Encrypted app secrets",
      },
      {
        title: "Models",
        href: "/models",
        icon: Sparkles,
        description: "Open-source model hosting",
      },
    ],
  },
  {
    title: "Access",
    items: [
      {
        title: "Teams",
        href: "/teams",
        icon: Users,
        description: "Members, roles, and invites",
      },
    ],
  },
  {
    title: "Platform",
    collapsible: true,
    defaultOpen: false,
    items: [
      {
        title: "GitHub",
        href: "/github",
        icon: GitBranch,
        description: "Connect repos and deploy",
      },
      {
        title: "Previews",
        href: "/previews",
        icon: Eye,
        description: "Ephemeral PR preview apps",
      },
      {
        title: "Scale",
        href: "/scale",
        icon: Scaling,
        description: "Horizontal replicas on this host",
      },
      {
        title: "Rollouts",
        href: "/rollouts",
        icon: RefreshCw,
        description: "Rolling deploy progress",
      },
      {
        title: "Policy",
        href: "/policy",
        icon: Shield,
        description: "Production branch and preview rules",
      },
    ],
  },
];

export function flattenNavItems(): NavItem[] {
  return navGroups.flatMap((g) => g.items);
}

export function findNavItem(pathname: string): NavItem | undefined {
  const items = flattenNavItems();
  if (pathname === "/") {
    return items.find((i) => i.href === "/");
  }
  return items.find(
    (i) => i.href !== "/" && (pathname === i.href || pathname.startsWith(`${i.href}/`)),
  );
}

export function breadcrumbsFor(pathname: string): { title: string; href?: string }[] {
  const item = findNavItem(pathname);
  if (!item) {
    return [{ title: "Dashboard", href: "/" }];
  }
  const group = navGroups.find((g) => g.items.some((i) => i.href === item.href));
  if (!group || group.title === "Overview") {
    return [{ title: item.title }];
  }
  return [{ title: group.title }, { title: item.title }];
}
