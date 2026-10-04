"use client";

import * as React from "react";
import { useRouter } from "next/navigation";
import { useTheme } from "next-themes";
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

type CommandMenuProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
};

export function CommandMenu({ open, onOpenChange }: CommandMenuProps) {
  const router = useRouter();
  const { setTheme, resolvedTheme } = useTheme();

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

  const nextTheme = resolvedTheme === "dark" ? "light" : "dark";

  return (
    <CommandDialog open={open} onOpenChange={onOpenChange}>
      <CommandInput
        placeholder="Search pages and actions..."
        aria-label="Search pages and actions"
      />
      <CommandList aria-label="Command results">
        <CommandEmpty>No matches.</CommandEmpty>
        {navGroups.map((group) => (
          <CommandGroup key={group.title} heading={group.title}>
            {group.items.map((item) => (
              <CommandItem
                key={item.href}
                value={`${item.title} ${item.description ?? ""} ${group.title}`}
                onSelect={() => runCommand(() => router.push(item.href))}
                aria-label={`Go to ${item.title}`}
              >
                <item.icon aria-hidden="true" />
                <span>{item.title}</span>
              </CommandItem>
            ))}
          </CommandGroup>
        ))}
        <CommandGroup heading="Utilities">
          <CommandItem
            aria-label={`Switch to ${nextTheme} theme`}
            onSelect={() => runCommand(() => setTheme(nextTheme))}
          >
            Switch to {nextTheme} theme
            <CommandShortcut>T</CommandShortcut>
          </CommandItem>
          <CommandItem
            aria-label="Go to overview"
            onSelect={() =>
              runCommand(() => {
                const first = flattenNavItems()[0];
                if (first) router.push(first.href);
              })
            }
          >
            Go to overview
          </CommandItem>
        </CommandGroup>
      </CommandList>
    </CommandDialog>
  );
}
