"use client";

import * as React from "react";
import { useRouter } from "next/navigation";
import { useTheme } from "next-themes";
import type { LucideIcon } from "lucide-react";
import {
  BoxesIcon,
  DatabaseIcon,
  EyeIcon,
  FileTextIcon,
  GitBranchIcon,
  GlobeIcon,
  KeyRoundIcon,
  LayoutDashboardIcon,
  MonitorIcon,
  MoonIcon,
  RefreshCwIcon,
  RocketIcon,
  ScalingIcon,
  ShieldIcon,
  SparklesIcon,
  SunIcon,
  UsersIcon,
} from "lucide-react";
import {
  CommandDialog,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandShortcut,
} from "@/components/ui/command";
import { flattenNavItems, navGroups } from "@/components/layout/nav-config";
import { useDashboard } from "@/components/dashboard/provider";

type CommandMenuProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
};

type FeatureAction = {
  id: string;
  title: string;
  description: string;
  keywords: string;
  icon: LucideIcon;
  href?: string;
  run?: (ctx: {
    setWizardOpen: (open: boolean) => void;
    setTheme: (theme: string) => void;
    setSelectedSlug: (slug: string) => void;
    apps: Array<{ slug: string; name: string }>;
    router: ReturnType<typeof useRouter>;
  }) => void;
};

const FEATURES: FeatureAction[] = [
  {
    id: "deploy",
    title: "Deploy app",
    description: "Open the deploy wizard",
    keywords: "deploy ship release new app github upload test sample rollout",
    icon: RocketIcon,
    href: "/apps",
    run: ({ setWizardOpen }) => setWizardOpen(true),
  },
  {
    id: "apps",
    title: "Browse apps",
    description: "Search and manage your fleet",
    keywords: "apps fleet list services containers",
    icon: BoxesIcon,
    href: "/apps",
  },
  {
    id: "logs",
    title: "View logs",
    description: "Live container output",
    keywords: "logs stdout stderr debug crash output terminal",
    icon: FileTextIcon,
    href: "/logs",
  },
  {
    id: "rollback",
    title: "Rollback app",
    description: "Restore the previous image",
    keywords: "rollback revert previous image undo failed deploy",
    icon: RefreshCwIcon,
    href: "/logs",
  },
  {
    id: "rollouts",
    title: "Watch rollouts",
    description: "Deploy and rollback progress",
    keywords: "rollouts deployments progress rolling update",
    icon: RefreshCwIcon,
    href: "/rollouts",
  },
  {
    id: "scale",
    title: "Scale replicas",
    description: "Change replica count on this host",
    keywords: "scale replicas instances capacity horizontal",
    icon: ScalingIcon,
    href: "/scale",
  },
  {
    id: "domain",
    title: "Manage custom domains",
    description: "Attach, edit, or remove app hostnames",
    keywords: "domain dns custom hostname tls https url attach edit remove",
    icon: GlobeIcon,
    run: ({ apps, setSelectedSlug, router }) => {
      const first = apps[0];
      if (first) {
        setSelectedSlug(first.slug);
        router.push(`/apps?domains=${encodeURIComponent(first.slug)}`);
      } else {
        router.push("/apps");
      }
    },
  },
  {
    id: "addons",
    title: "Connect addon",
    description: "Attach Postgres or Redis",
    keywords: "addon postgres redis database sidecar connect attach",
    icon: DatabaseIcon,
    href: "/addons",
  },
  {
    id: "secrets",
    title: "Manage secrets",
    description: "Encrypted app environment values",
    keywords: "secrets env environment variables keys credentials",
    icon: KeyRoundIcon,
    href: "/secrets",
  },
  {
    id: "models",
    title: "Host a model",
    description: "Open-source model endpoints",
    keywords: "models llm ai ollama inference hosting",
    icon: SparklesIcon,
    href: "/models",
  },
  {
    id: "github",
    title: "Connect GitHub",
    description: "Link repos and auto-deploy",
    keywords: "github git repo repository webhook ci",
    icon: GitBranchIcon,
    href: "/github",
  },
  {
    id: "previews",
    title: "Preview apps",
    description: "Ephemeral PR environments",
    keywords: "previews pr pull request ephemeral preview",
    icon: EyeIcon,
    href: "/previews",
  },
  {
    id: "teams",
    title: "Invite teammates",
    description: "Members, roles, and invites",
    keywords: "teams invite members roles access collaborators",
    icon: UsersIcon,
    href: "/teams",
  },
  {
    id: "policy",
    title: "Edit policy",
    description: "Production branch and preview rules",
    keywords: "policy rules branch production preview settings",
    icon: ShieldIcon,
    href: "/policy",
  },
  {
    id: "dashboard",
    title: "Platform overview",
    description: "Health, chart, and continue strip",
    keywords: "dashboard overview status health home",
    icon: LayoutDashboardIcon,
    href: "/",
  },
  {
    id: "theme-system",
    title: "System theme",
    description: "Follow OS light or dark",
    keywords: "theme system appearance auto",
    icon: MonitorIcon,
    run: ({ setTheme }) => setTheme("system"),
  },
  {
    id: "theme-light",
    title: "Light theme",
    description: "Use light appearance",
    keywords: "theme light appearance day",
    icon: SunIcon,
    run: ({ setTheme }) => setTheme("light"),
  },
  {
    id: "theme-dark",
    title: "Dark theme",
    description: "Use dark appearance",
    keywords: "theme dark appearance night",
    icon: MoonIcon,
    run: ({ setTheme }) => setTheme("dark"),
  },
];

export function CommandMenu({ open, onOpenChange }: CommandMenuProps) {
  const router = useRouter();
  const { setTheme } = useTheme();
  const { apps, setWizardOpen, setSelectedSlug } = useDashboard();

  React.useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        onOpenChange(!open);
      }
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [open, onOpenChange]);

  function runCommand(command: () => void) {
    onOpenChange(false);
    command();
  }

  return (
    <CommandDialog open={open} onOpenChange={onOpenChange}>
      <CommandInput
        placeholder="Search features, pages, and apps..."
        aria-label="Search features, pages, and apps"
      />
      <CommandList aria-label="Command results">
        <CommandEmpty>No matches.</CommandEmpty>

        <CommandGroup heading="Features">
          {FEATURES.map((feature) => (
            <CommandItem
              key={feature.id}
              value={`${feature.title} ${feature.description} ${feature.keywords}`}
              onSelect={() =>
                runCommand(() => {
                  const ctx = {
                    setWizardOpen,
                    setTheme,
                    setSelectedSlug,
                    apps,
                    router,
                  };
                  if (feature.run) {
                    feature.run(ctx);
                    return;
                  }
                  if (feature.href) router.push(feature.href);
                })
              }
              aria-label={feature.title}
            >
              <feature.icon
                className="size-4 text-muted-foreground"
                aria-hidden="true"
              />
              <span className="flex min-w-0 flex-col">
                <span>{feature.title}</span>
                <span className="truncate text-xs text-muted-foreground">
                  {feature.description}
                </span>
              </span>
            </CommandItem>
          ))}
        </CommandGroup>

        {apps.length > 0 ? (
          <CommandGroup heading="Apps">
            {apps.map((app) => (
              <CommandItem
                key={app.id}
                value={`${app.name} ${app.slug} app open logs deploy ${app.status}`}
                onSelect={() =>
                  runCommand(() => {
                    setSelectedSlug(app.slug);
                    router.push("/apps");
                  })
                }
                aria-label={`Open ${app.name}`}
              >
                <BoxesIcon
                  className="size-4 text-muted-foreground"
                  aria-hidden="true"
                />
                <span className="flex min-w-0 flex-col">
                  <span>{app.name}</span>
                  <span className="truncate font-mono text-xs text-muted-foreground">
                    {app.slug}
                    {app.status ? ` · ${app.status}` : ""}
                  </span>
                </span>
              </CommandItem>
            ))}
          </CommandGroup>
        ) : null}

        {navGroups.map((group) => (
          <CommandGroup key={group.title} heading={`Pages · ${group.title}`}>
            {group.items.map((item) => (
              <CommandItem
                key={item.href}
                value={`${item.title} ${item.description ?? ""} ${group.title} page navigate`}
                onSelect={() => runCommand(() => router.push(item.href))}
                aria-label={`Go to ${item.title}`}
              >
                <item.icon
                  className="size-4 text-muted-foreground"
                  aria-hidden="true"
                />
                <span className="flex min-w-0 flex-col">
                  <span>{item.title}</span>
                  {item.description ? (
                    <span className="truncate text-xs text-muted-foreground">
                      {item.description}
                    </span>
                  ) : null}
                </span>
                <CommandShortcut>↵</CommandShortcut>
              </CommandItem>
            ))}
          </CommandGroup>
        ))}

        <CommandGroup heading="Utilities">
          <CommandItem
            aria-label="Go to dashboard"
            value="go to dashboard home overview utility"
            onSelect={() =>
              runCommand(() => {
                const first = flattenNavItems()[0];
                if (first) router.push(first.href);
              })
            }
          >
            <LayoutDashboardIcon
              className="size-4 text-muted-foreground"
              aria-hidden="true"
            />
            Go to dashboard
          </CommandItem>
        </CommandGroup>
      </CommandList>
    </CommandDialog>
  );
}
