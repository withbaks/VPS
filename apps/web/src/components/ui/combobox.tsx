"use client";

import * as React from "react";
import { CheckIcon, ChevronDownIcon } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { cn } from "cn";

export type ComboboxOption = {
  value: string;
  label: string;
  description?: string;
  /** Extra text included in search matching */
  keywords?: string;
};

type ComboboxProps = {
  options: ComboboxOption[];
  value?: string;
  onValueChange: (value: string) => void;
  placeholder?: string;
  searchPlaceholder?: string;
  emptyText?: string;
  disabled?: boolean;
  className?: string;
  /** Override the default trigger button */
  trigger?: React.ReactNode;
  align?: "start" | "center" | "end";
  /** When true, selecting does not keep a selected checkmark state (action menus) */
  clearOnSelect?: boolean;
  contentClassName?: string;
  footer?: React.ReactNode;
  "aria-label"?: string;
};

/** Searchable select built from Popover + Command (shadcn combobox). */
export function Combobox({
  options,
  value,
  onValueChange,
  placeholder = "Select…",
  searchPlaceholder = "Search…",
  emptyText = "No matches.",
  disabled,
  className,
  trigger,
  align = "start",
  clearOnSelect = false,
  contentClassName,
  footer,
  "aria-label": ariaLabel,
}: ComboboxProps) {
  const [open, setOpen] = React.useState(false);
  const selected = options.find((o) => o.value === value);

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        {trigger ? (
          trigger
        ) : (
          <Button
            type="button"
            variant="outline"
            size="sm"
            role="combobox"
            aria-expanded={open}
            aria-label={ariaLabel || placeholder}
            disabled={disabled}
            className={cn(
              "h-8 w-full justify-between gap-2 font-normal",
              className,
            )}
          >
            <span className="min-w-0 truncate text-left">
              {selected ? (
                <span className="text-foreground">{selected.label}</span>
              ) : (
                <span className="text-muted-foreground">{placeholder}</span>
              )}
            </span>
            <ChevronDownIcon
              aria-hidden="true"
              className="size-3.5 shrink-0 opacity-50"
            />
          </Button>
        )}
      </PopoverTrigger>
      <PopoverContent
        align={align}
        className={cn(
          "w-[var(--radix-popover-trigger-width)] min-w-56 p-0",
          contentClassName,
        )}
      >
        <Command
          filter={(val, search, keywords) => {
            const hay = `${val} ${keywords || ""}`.toLowerCase();
            return hay.includes(search.toLowerCase().trim()) ? 1 : 0;
          }}
        >
          <CommandInput placeholder={searchPlaceholder} className="h-9" />
          <CommandList>
            <CommandEmpty>{emptyText}</CommandEmpty>
            <CommandGroup>
              {options.map((opt) => {
                const active = !clearOnSelect && opt.value === value;
                return (
                  <CommandItem
                    key={opt.value}
                    value={opt.label}
                    keywords={[opt.value, opt.description, opt.keywords]
                      .filter(Boolean)
                      .join(" ")
                      .split(/\s+/)}
                    onSelect={() => {
                      onValueChange(opt.value);
                      setOpen(false);
                    }}
                    className="gap-2"
                  >
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-sm">{opt.label}</span>
                      {opt.description ? (
                        <span className="block truncate font-mono text-[10px] text-muted-foreground">
                          {opt.description}
                        </span>
                      ) : null}
                    </span>
                    <CheckIcon
                      className={cn(
                        "size-3.5 shrink-0",
                        active ? "opacity-100" : "opacity-0",
                      )}
                    />
                  </CommandItem>
                );
              })}
            </CommandGroup>
          </CommandList>
          {footer ? (
            <div className="border-t border-hairline p-1">{footer}</div>
          ) : null}
        </Command>
      </PopoverContent>
    </Popover>
  );
}
