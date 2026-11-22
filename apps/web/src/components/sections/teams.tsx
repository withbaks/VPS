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
  CheckIcon,
  ChevronRightIcon,
  LogOutIcon,
  PencilIcon,
  PlusIcon,
  ShieldIcon,
  Trash2Icon,
  UserPlusIcon,
  UsersIcon,
  XIcon,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { EmptyState } from "@/components/ui/empty-state";
import { SearchField } from "@/components/ui/search-field";
import { useToast } from "@/components/ui/toast";
import { useDashboard } from "@/components/dashboard/provider";
import { PageHeader } from "@/components/layout/page-header";
import type {
  PermissionDef,
  RoleDef,
  TeamMember,
  TeamRolesPayload,
} from "@/lib/api";
import { cn } from "cn";

const SHEET_WIDTH = "sm:w-[min(100%,24rem)]";
const ROLES_SHEET_WIDTH = "sm:w-[min(100%,42rem)]";

const fieldClass =
  "h-10 w-full rounded-lg border border-hairline-strong bg-card px-3 text-sm text-foreground outline-none focus-visible:ring-[3px] focus-visible:ring-ring/40";

type ViewKind = "browse" | "hub";
type SheetKind = "create" | "invite" | "roles" | "member" | "rename" | null;

function initials(name?: string, email?: string): string {
  const source = (name || email || "?").trim();
  const parts = source.split(/[\s@._-]+/).filter(Boolean);
  if (parts.length >= 2) {
    return `${parts[0]![0] ?? ""}${parts[1]![0] ?? ""}`.toUpperCase();
  }
  return source.slice(0, 2).toUpperCase() || "?";
}

function SideSheet({
  label,
  onClose,
  children,
  wide,
}: {
  label: string;
  onClose: () => void;
  children: ReactNode;
  wide?: boolean;
}) {
  const [ready, setReady] = useState(false);

  useEffect(() => {
    setReady(true);
  }, []);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") onClose();
    }
    window.addEventListener("keydown", onKey);
    const prev = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      window.removeEventListener("keydown", onKey);
      document.body.style.overflow = prev;
    };
  }, [onClose]);

  if (!ready) return null;

  return createPortal(
    <div className="fixed inset-0 z-[100] flex justify-end">
      <button
        type="button"
        className="absolute inset-0 animate-overlay-fade bg-black/45"
        aria-label="Close panel"
        onClick={onClose}
      />
      <aside
        role="dialog"
        aria-modal="true"
        aria-label={label}
        className={cn(
          "relative flex h-full w-full flex-col border-l border-hairline bg-background shadow-xl animate-sheet-slide",
          wide ? ROLES_SHEET_WIDTH : SHEET_WIDTH,
        )}
      >
        {children}
      </aside>
    </div>,
    document.body,
  );
}

function SheetHeader({
  eyebrow,
  title,
  description,
  onClose,
}: {
  eyebrow: string;
  title: string;
  description?: string;
  onClose: () => void;
}) {
  return (
    <div className="flex items-start justify-between gap-3 border-b border-hairline px-4 py-3.5">
      <div className="min-w-0">
        <p className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
          {eyebrow}
        </p>
        <h2 className="mt-0.5 text-base font-semibold text-foreground">
          {title}
        </h2>
        {description ? (
          <p className="mt-0.5 truncate text-xs text-muted-foreground">
            {description}
          </p>
        ) : null}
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
  );
}

function SheetFooter({ children }: { children: ReactNode }) {
  return (
    <div className="flex items-center gap-2 border-t border-hairline px-4 py-3">
      {children}
    </div>
  );
}

function CreateTeamSheet({
  busy,
  onClose,
  onCreate,
}: {
  busy: boolean;
  onClose: () => void;
  onCreate: (name: string) => Promise<boolean>;
}) {
  const inputId = useId();
  const inputRef = useRef<HTMLInputElement>(null);
  const [name, setName] = useState("");
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    const t = window.setTimeout(() => inputRef.current?.focus(), 40);
    return () => window.clearTimeout(t);
  }, []);

  async function submit() {
    const value = name.trim();
    if (!value || saving || busy) return;
    setSaving(true);
    const ok = await onCreate(value);
    setSaving(false);
    if (ok) onClose();
  }

  return (
    <SideSheet label="Create team" onClose={onClose}>
      <SheetHeader
        eyebrow="New team"
        title="Create team"
        description="One account can own or join many teams. Apps stay scoped to each team."
        onClose={onClose}
      />
      <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-4 py-4">
        <div className="space-y-1.5">
          <label
            htmlFor={inputId}
            className="text-xs font-medium text-muted-foreground"
          >
            Team name
          </label>
          <input
            ref={inputRef}
            id={inputId}
            value={name}
            onChange={(e) => setName(e.target.value)}
            className={fieldClass}
            placeholder="Acme"
            disabled={saving || busy}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                void submit();
              }
            }}
          />
        </div>
      </div>
      <SheetFooter>
        <Button
          size="sm"
          variant="outline"
          className="flex-1"
          disabled={saving || busy}
          onClick={onClose}
        >
          Cancel
        </Button>
        <Button
          size="sm"
          className="flex-1"
          disabled={saving || busy || !name.trim()}
          onClick={() => void submit()}
        >
          {saving || busy ? "Creating…" : "Create team"}
        </Button>
      </SheetFooter>
    </SideSheet>
  );
}

function RenameTeamSheet({
  currentName,
  slug,
  busy,
  onClose,
  onRename,
}: {
  currentName: string;
  slug: string;
  busy: boolean;
  onClose: () => void;
  onRename: (name: string) => Promise<boolean>;
}) {
  const inputId = useId();
  const inputRef = useRef<HTMLInputElement>(null);
  const [name, setName] = useState(currentName);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    setName(currentName);
  }, [currentName]);

  useEffect(() => {
    const t = window.setTimeout(() => {
      inputRef.current?.focus();
      inputRef.current?.select();
    }, 40);
    return () => window.clearTimeout(t);
  }, []);

  async function submit() {
    const value = name.trim();
    if (!value || value === currentName || saving || busy) return;
    setSaving(true);
    const ok = await onRename(value);
    setSaving(false);
    if (ok) onClose();
  }

  return (
    <SideSheet label="Rename team" onClose={onClose}>
      <SheetHeader
        eyebrow="Settings"
        title="Rename team"
        description={`Slug stays ${slug}.`}
        onClose={onClose}
      />
      <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-4 py-4">
        <div className="space-y-1.5">
          <label
            htmlFor={inputId}
            className="text-xs font-medium text-muted-foreground"
          >
            Display name
          </label>
          <input
            ref={inputRef}
            id={inputId}
            value={name}
            onChange={(e) => setName(e.target.value)}
            className={fieldClass}
            placeholder="Acme"
            disabled={saving || busy}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                void submit();
              }
            }}
          />
        </div>
      </div>
      <SheetFooter>
        <Button
          size="sm"
          variant="outline"
          className="flex-1"
          disabled={saving || busy}
          onClick={onClose}
        >
          Cancel
        </Button>
        <Button
          size="sm"
          className="flex-1"
          disabled={
            saving || busy || !name.trim() || name.trim() === currentName
          }
          onClick={() => void submit()}
        >
          {saving || busy ? "Saving…" : "Save name"}
        </Button>
      </SheetFooter>
    </SideSheet>
  );
}

function InviteSheet({
  teamName,
  roles,
  myRole,
  busy,
  onClose,
  onInvite,
}: {
  teamName: string;
  roles: RoleDef[];
  myRole: string;
  busy: boolean;
  onClose: () => void;
  onInvite: (email: string, role: string) => Promise<boolean>;
}) {
  const inputId = useId();
  const roleId = useId();
  const inputRef = useRef<HTMLInputElement>(null);
  const [email, setEmail] = useState("");
  const [role, setRole] = useState("member");
  const [saving, setSaving] = useState(false);

  const assignable = useMemo(
    () =>
      roles.filter((r) => {
        if (r.id === "owner" && myRole !== "owner") return false;
        return true;
      }),
    [roles, myRole],
  );

  useEffect(() => {
    const t = window.setTimeout(() => inputRef.current?.focus(), 40);
    return () => window.clearTimeout(t);
  }, []);

  async function submit() {
    const value = email.trim();
    if (!value || saving || busy) return;
    setSaving(true);
    const ok = await onInvite(value, role);
    setSaving(false);
    if (ok) onClose();
  }

  return (
    <SideSheet label="Invite member" onClose={onClose}>
      <SheetHeader
        eyebrow="Invite"
        title="Invite member"
        description={`To ${teamName}`}
        onClose={onClose}
      />
      <div className="min-h-0 flex-1 space-y-4 overflow-y-auto px-4 py-4">
        <div className="space-y-1.5">
          <label
            htmlFor={inputId}
            className="text-xs font-medium text-muted-foreground"
          >
            Email
          </label>
          <input
            ref={inputRef}
            id={inputId}
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            className={cn(fieldClass, "font-mono")}
            placeholder="teammate@example.com"
            disabled={saving || busy}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                void submit();
              }
            }}
          />
        </div>
        <div className="space-y-1.5">
          <label
            htmlFor={roleId}
            className="text-xs font-medium text-muted-foreground"
          >
            Role
          </label>
          <select
            id={roleId}
            value={role}
            onChange={(e) => setRole(e.target.value)}
            className={fieldClass}
            disabled={saving || busy}
          >
            {assignable.map((r) => (
              <option key={r.id} value={r.id}>
                {r.label}
              </option>
            ))}
          </select>
          <p className="text-[11px] leading-relaxed text-muted-foreground">
            {assignable.find((r) => r.id === role)?.description ||
              "Pick what this person can do on the team."}
          </p>
        </div>
        <p className="text-[11px] leading-relaxed text-muted-foreground">
          New people get an email with a temporary password. They sign in,
          set their name, and choose a new password. Without SMTP, the temp
          password is shown here and in the API log.
        </p>
      </div>
      <SheetFooter>
        <Button
          size="sm"
          variant="outline"
          className="flex-1"
          disabled={saving || busy}
          onClick={onClose}
        >
          Cancel
        </Button>
        <Button
          size="sm"
          className="flex-1"
          disabled={saving || busy || !email.trim()}
          onClick={() => void submit()}
        >
          {saving || busy ? "Sending…" : "Send invite"}
        </Button>
      </SheetFooter>
    </SideSheet>
  );
}

function MemberSheet({
  member,
  roles,
  myRole,
  canChangeRoles,
  canRemove,
  isSelf,
  busy,
  onClose,
  onChangeRole,
  onRemove,
}: {
  member: TeamMember;
  roles: RoleDef[];
  myRole: string;
  canChangeRoles: boolean;
  canRemove: boolean;
  isSelf: boolean;
  busy: boolean;
  onClose: () => void;
  onChangeRole: (userId: string, role: string) => Promise<boolean>;
  onRemove: (userId: string, label: string) => Promise<boolean>;
}) {
  const roleId = useId();
  const label = member.name || member.email || member.userId;
  const [role, setRole] = useState(member.role);
  const [saving, setSaving] = useState(false);

  const assignable = useMemo(
    () =>
      roles.filter((r) => {
        if (r.id === "owner" && myRole !== "owner") return false;
        return true;
      }),
    [roles, myRole],
  );

  useEffect(() => {
    setRole(member.role);
  }, [member.role, member.userId]);

  async function saveRole() {
    if (isSelf || !canChangeRoles || role === member.role || saving || busy) {
      return;
    }
    setSaving(true);
    const ok = await onChangeRole(member.userId, role);
    setSaving(false);
    if (ok) onClose();
  }

  async function remove() {
    if (!canRemove || isSelf || saving || busy) return;
    setSaving(true);
    const ok = await onRemove(member.userId, label);
    setSaving(false);
    if (ok) onClose();
  }

  return (
    <SideSheet label={`Member ${label}`} onClose={onClose}>
      <SheetHeader
        eyebrow="Member"
        title={label}
        description={member.email || member.userId}
        onClose={onClose}
      />
      <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-4 py-4">
        <div className="flex items-center gap-3 rounded-xl border border-hairline bg-well/40 px-3 py-3">
          <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-card font-mono text-xs font-semibold text-foreground ring-1 ring-hairline">
            {initials(member.name, member.email)}
          </span>
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold text-foreground">
              {label}
              {isSelf ? (
                <span className="ml-1.5 font-mono text-[10px] font-normal text-muted-foreground">
                  you
                </span>
              ) : null}
            </p>
            <p className="truncate font-mono text-[11px] text-muted-foreground">
              {member.email || "no email"}
            </p>
          </div>
        </div>

        {canChangeRoles && !isSelf && assignable.length > 0 ? (
          <div className="space-y-1.5">
            <label
              htmlFor={roleId}
              className="text-xs font-medium text-muted-foreground"
            >
              Role
            </label>
            <select
              id={roleId}
              value={role}
              onChange={(e) => setRole(e.target.value)}
              className={fieldClass}
              disabled={saving || busy}
            >
              {assignable.map((r) => (
                <option key={r.id} value={r.id}>
                  {r.label}
                </option>
              ))}
              {!assignable.some((r) => r.id === role) ? (
                <option value={role}>{role}</option>
              ) : null}
            </select>
            <p className="text-[11px] leading-relaxed text-muted-foreground">
              {assignable.find((r) => r.id === role)?.description ||
                "Controls what this person can do."}
            </p>
          </div>
        ) : (
          <div className="space-y-1.5">
            <p className="text-xs font-medium text-muted-foreground">Role</p>
            <Badge variant="outline" className="rounded-sm capitalize">
              {member.role}
            </Badge>
            {isSelf ? (
              <p className="text-[11px] leading-relaxed text-muted-foreground">
                You cannot change or demote your own role. Ask another owner if
                you need a transfer.
              </p>
            ) : null}
          </div>
        )}

        {canRemove && !isSelf ? (
          <div className="rounded-xl border border-hairline px-3 py-3">
            <p className="text-sm font-medium text-foreground">Remove member</p>
            <p className="mt-0.5 text-[11px] leading-relaxed text-muted-foreground">
              They lose access to this team&apos;s apps and secrets.
            </p>
            <Button
              size="sm"
              variant="outline"
              className="mt-3"
              disabled={saving || busy}
              onClick={() => void remove()}
            >
              <Trash2Icon aria-hidden="true" className="size-3.5" />
              Remove from team
            </Button>
          </div>
        ) : null}
      </div>
      <SheetFooter>
        <Button
          size="sm"
          variant="outline"
          className="flex-1"
          disabled={saving || busy}
          onClick={onClose}
        >
          Close
        </Button>
        {canChangeRoles && !isSelf && role !== member.role ? (
          <Button
            size="sm"
            className="flex-1"
            disabled={saving || busy}
            onClick={() => void saveRole()}
          >
            {saving || busy ? "Saving…" : "Save role"}
          </Button>
        ) : null}
      </SheetFooter>
    </SideSheet>
  );
}

function cloneMatrix(
  source: Record<string, string[]> | undefined,
): Record<string, string[]> {
  const out: Record<string, string[]> = {};
  if (!source) return out;
  for (const [role, perms] of Object.entries(source)) {
    out[role] = [...perms];
  }
  return out;
}

function hasPerm(matrix: Record<string, string[]>, role: string, perm: string) {
  if (role === "owner") return true;
  return (matrix[role] || []).includes(perm);
}

function togglePerm(
  matrix: Record<string, string[]>,
  role: string,
  perm: string,
): Record<string, string[]> {
  if (role === "owner") return matrix;
  const next = cloneMatrix(matrix);
  const list = new Set(next[role] || []);
  if (list.has(perm)) list.delete(perm);
  else list.add(perm);
  next[role] = Array.from(list).sort();
  return next;
}

function RolesSheet({
  teamName,
  rolesPayload,
  busy,
  onClose,
  onSave,
}: {
  teamName: string;
  rolesPayload: TeamRolesPayload;
  busy: boolean;
  onClose: () => void;
  onSave: (matrix: Record<string, string[]>) => Promise<boolean>;
}) {
  const [matrix, setMatrix] = useState(() =>
    cloneMatrix(rolesPayload.rolePermissions),
  );
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    setMatrix(cloneMatrix(rolesPayload.rolePermissions));
  }, [rolesPayload.rolePermissions]);

  const editableRoles = useMemo(
    () => rolesPayload.roles.filter((r) => !r.immutable),
    [rolesPayload.roles],
  );

  const groups = useMemo(() => {
    const map = new Map<string, PermissionDef[]>();
    for (const p of rolesPayload.permissions) {
      const list = map.get(p.group) || [];
      list.push(p);
      map.set(p.group, list);
    }
    return Array.from(map.entries());
  }, [rolesPayload.permissions]);

  const canEdit = rolesPayload.canManageRoles;

  async function submit() {
    if (!canEdit || saving || busy) return;
    setSaving(true);
    const ok = await onSave(matrix);
    setSaving(false);
    if (ok) onClose();
  }

  return (
    <SideSheet label="Roles and permissions" onClose={onClose} wide>
      <SheetHeader
        eyebrow="Access"
        title="Roles and permissions"
        description={
          canEdit
            ? `${teamName}. Toggle what each role can do.`
            : `${teamName}. View only for your role.`
        }
        onClose={onClose}
      />
      <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-4 py-4">
        <div className="flex flex-wrap gap-2">
          {rolesPayload.roles.map((r) => (
            <div
              key={r.id}
              className="rounded-lg border border-hairline bg-well/40 px-3 py-2"
            >
              <p className="text-xs font-semibold capitalize text-foreground">
                {r.label}
                {r.immutable ? (
                  <span className="ml-1.5 font-mono text-[10px] font-normal text-muted-foreground">
                    locked
                  </span>
                ) : null}
              </p>
              <p className="mt-0.5 max-w-[12rem] text-[11px] leading-snug text-muted-foreground">
                {r.description}
              </p>
            </div>
          ))}
        </div>

        <div className="overflow-x-auto rounded-xl border border-hairline">
          <table className="w-full min-w-[34rem] border-collapse text-left">
            <thead>
              <tr className="border-b border-hairline bg-well/50">
                <th className="px-3 py-2.5 text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
                  Permission
                </th>
                {rolesPayload.roles.map((r) => (
                  <th
                    key={r.id}
                    className="px-2 py-2.5 text-center text-[11px] font-medium capitalize text-muted-foreground"
                  >
                    {r.label}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {groups.map(([group, perms]) => (
                <PermissionGroupRows
                  key={group}
                  group={group}
                  perms={perms}
                  roles={rolesPayload.roles}
                  editableRoles={editableRoles}
                  matrix={matrix}
                  canEdit={canEdit}
                  disabled={saving || busy}
                  onToggle={(role, perm) =>
                    setMatrix((prev) => togglePerm(prev, role, perm))
                  }
                />
              ))}
            </tbody>
          </table>
        </div>
      </div>
      <SheetFooter>
        <Button
          size="sm"
          variant="outline"
          className="flex-1"
          disabled={saving || busy}
          onClick={onClose}
        >
          {canEdit ? "Cancel" : "Close"}
        </Button>
        {canEdit ? (
          <Button
            size="sm"
            className="flex-1"
            disabled={saving || busy}
            onClick={() => void submit()}
          >
            {saving || busy ? "Saving…" : "Save permissions"}
          </Button>
        ) : null}
      </SheetFooter>
    </SideSheet>
  );
}

function PermissionGroupRows({
  group,
  perms,
  roles,
  editableRoles,
  matrix,
  canEdit,
  disabled,
  onToggle,
}: {
  group: string;
  perms: PermissionDef[];
  roles: RoleDef[];
  editableRoles: RoleDef[];
  matrix: Record<string, string[]>;
  canEdit: boolean;
  disabled: boolean;
  onToggle: (role: string, perm: string) => void;
}) {
  const editableIds = new Set(editableRoles.map((r) => r.id));
  return (
    <>
      <tr className="border-b border-hairline bg-muted/20">
        <td
          colSpan={1 + roles.length}
          className="px-3 py-1.5 text-[10px] font-medium tracking-wide text-muted-foreground uppercase"
        >
          {group}
        </td>
      </tr>
      {perms.map((p) => (
        <tr key={p.id} className="border-b border-hairline last:border-b-0">
          <td className="px-3 py-2.5 align-top">
            <p className="text-sm font-medium text-foreground">{p.label}</p>
            <p className="mt-0.5 text-[11px] leading-snug text-muted-foreground">
              {p.description}
            </p>
          </td>
          {roles.map((r) => {
            const checked = hasPerm(matrix, r.id, p.id);
            const editable = canEdit && editableIds.has(r.id);
            return (
              <td key={r.id} className="px-2 py-2.5 text-center align-middle">
                {editable ? (
                  <input
                    type="checkbox"
                    className="size-4 cursor-pointer accent-foreground"
                    checked={checked}
                    disabled={disabled}
                    aria-label={`${r.label}: ${p.label}`}
                    onChange={() => onToggle(r.id, p.id)}
                  />
                ) : (
                  <span
                    className={cn(
                      "inline-flex size-5 items-center justify-center rounded-md text-[11px]",
                      checked
                        ? "bg-foreground/10 text-foreground"
                        : "text-muted-foreground/50",
                    )}
                    aria-label={
                      checked
                        ? `${r.label} has ${p.label}`
                        : `${r.label} lacks ${p.label}`
                    }
                  >
                    {checked ? (
                      <CheckIcon className="size-3.5" aria-hidden="true" />
                    ) : (
                      "·"
                    )}
                  </span>
                )}
              </td>
            );
          })}
        </tr>
      ))}
    </>
  );
}

function TeamCard({
  name,
  slug,
  role,
  isActive,
  disabled,
  onSelect,
}: {
  name: string;
  slug: string;
  role?: string;
  isActive: boolean;
  disabled?: boolean;
  onSelect: () => void;
}) {
  return (
    <button
      type="button"
      disabled={disabled}
      onClick={onSelect}
      className={cn(
        "group flex w-full flex-col gap-3 rounded-2xl border border-hairline bg-card/60 p-4 text-left transition-colors",
        "hover:border-hairline-strong hover:bg-well/50",
        "focus-visible:outline-none focus-visible:ring-[3px] focus-visible:ring-ring/40",
        isActive && "border-hairline-strong bg-well/60 ring-1 ring-hairline",
        disabled && "opacity-60",
      )}
    >
      <div className="flex items-start justify-between gap-3">
        <span className="flex size-10 shrink-0 items-center justify-center rounded-xl bg-well ring-1 ring-hairline">
          {isActive ? (
            <CheckIcon className="size-4 text-foreground" aria-hidden="true" />
          ) : (
            <UsersIcon
              className="size-4 text-muted-foreground"
              aria-hidden="true"
            />
          )}
        </span>
        <ChevronRightIcon
          className="size-4 text-muted-foreground/60 transition-transform group-hover:translate-x-0.5"
          aria-hidden="true"
        />
      </div>
      <div className="min-w-0 space-y-1.5">
        <div className="flex flex-wrap items-center gap-2">
          <p className="truncate text-sm font-semibold text-foreground">
            {name}
          </p>
          {isActive ? (
            <Badge
              variant="outline"
              className="rounded-sm font-mono text-[10px]"
            >
              active
            </Badge>
          ) : null}
        </div>
        <p className="truncate font-mono text-[11px] text-muted-foreground">
          {slug}
        </p>
        {role ? (
          <Badge variant="outline" className="rounded-sm capitalize">
            {role}
          </Badge>
        ) : null}
      </div>
    </button>
  );
}

function MemberRow({
  member,
  isSelf,
  onOpen,
}: {
  member: TeamMember;
  isSelf: boolean;
  onOpen: () => void;
}) {
  const label = member.name || member.email || member.userId;
  return (
    <button
      type="button"
      onClick={onOpen}
      className="flex w-full items-center gap-3 px-4 py-3.5 text-left transition-colors hover:bg-muted/30 focus-visible:bg-muted/30 focus-visible:outline-none"
    >
      <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-card font-mono text-[11px] font-semibold text-foreground ring-1 ring-hairline">
        {initials(member.name, member.email)}
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex flex-wrap items-center gap-1.5">
          <span className="truncate text-sm font-medium text-foreground">
            {label}
          </span>
          {isSelf ? (
            <span className="font-mono text-[10px] text-muted-foreground">
              you
            </span>
          ) : null}
        </span>
        <span className="mt-0.5 block truncate font-mono text-[11px] text-muted-foreground">
          {member.email || "no email"}
        </span>
      </span>
      <Badge
        variant="outline"
        className="shrink-0 rounded-sm capitalize"
      >
        {member.role}
      </Badge>
      <ChevronRightIcon
        className="size-3.5 shrink-0 text-muted-foreground/50"
        aria-hidden="true"
      />
    </button>
  );
}

export function TeamsSection() {
  const {
    authUser,
    currentTeam,
    members,
    teamBusy,
    teams,
    teamRoles,
    handleSwitchTeam,
    handleInviteMember,
    handleUpdateMemberRole,
    handleRemoveMember,
    handleSaveTeamRoles,
    handleRefreshTeamRoles,
    handleCreateTeam,
    handleRenameTeam,
    handleLogout,
  } = useDashboard();
  const { toast } = useToast();

  const [view, setView] = useState<ViewKind>("browse");
  const [query, setQuery] = useState("");
  const [sheet, setSheet] = useState<SheetKind>(null);
  const [selectedMemberId, setSelectedMemberId] = useState<string | null>(null);
  const [openingSlug, setOpeningSlug] = useState("");
  const [sheetRoles, setSheetRoles] = useState<TeamRolesPayload | null>(null);

  const active =
    teams.find((t: { slug: string }) => t.slug === currentTeam) || null;

  const filteredTeams = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return teams;
    return teams.filter((t: { name: string; slug: string; role?: string }) => {
      const hay = `${t.name} ${t.slug} ${t.role || ""}`.toLowerCase();
      return hay.includes(q);
    });
  }, [teams, query]);

  const selectedMember = useMemo(
    () => members.find((m) => m.userId === selectedMemberId) || null,
    [members, selectedMemberId],
  );

  const rolesForUi = sheetRoles || teamRoles;

  const canInvite = rolesForUi?.canInvite ?? false;
  const canChangeRoles = rolesForUi?.canChangeRoles ?? false;
  const canRemove = rolesForUi?.canRemove ?? false;
  const canManageRoles = rolesForUi?.canManageRoles ?? false;
  const canManageSettings = rolesForUi?.canManageSettings ?? false;

  useEffect(() => {
    if (view === "hub" && !active) {
      setView("browse");
    }
  }, [view, active]);

  async function ensureRoles(): Promise<TeamRolesPayload | null> {
    const roles = await handleRefreshTeamRoles();
    if (roles) setSheetRoles(roles);
    return roles;
  }

  async function openTeam(slug: string) {
    setOpeningSlug(slug);
    try {
      if (slug !== currentTeam) {
        const ok = await handleSwitchTeam(slug);
        if (!ok) {
          toast("Could not open team", { tone: "critical" });
          return;
        }
        toast(`Switched to ${slug}`);
      }
      const roles = await ensureRoles();
      if (!roles) {
        toast("Could not load team roles", { tone: "critical" });
      }
      setView("hub");
    } finally {
      setOpeningSlug("");
    }
  }

  function backToBrowse() {
    setSheet(null);
    setSelectedMemberId(null);
    setSheetRoles(null);
    setView("browse");
  }

  async function createTeam(name: string) {
    const ok = await handleCreateTeam(name);
    if (ok) {
      toast("Team created", { tone: "good" });
      await ensureRoles();
      setView("hub");
    } else {
      toast("Create failed", { tone: "critical" });
    }
    return ok;
  }

  async function renameTeamName(name: string) {
    const ok = await handleRenameTeam(name);
    if (ok) toast("Team renamed", { tone: "good" });
    else toast("Rename failed", { tone: "critical" });
    return ok;
  }

  async function invite(email: string, role: string) {
    const result = await handleInviteMember(email, role);
    if (result?.ok) {
      toast(result.note || "Invite sent", { tone: "good" });
      if (result.tempPassword) {
        toast(`Temp password: ${result.tempPassword}`, { tone: "default" });
      }
      return true;
    }
    toast("Invite failed", { tone: "critical" });
    return false;
  }

  async function openRoles() {
    const roles = await ensureRoles();
    if (!roles) {
      toast("Could not load roles", { tone: "critical" });
      return;
    }
    setSheet("roles");
  }

  async function openInvite() {
    const roles = await ensureRoles();
    if (!roles) {
      toast("Could not load roles", { tone: "critical" });
      return;
    }
    if (!roles.canInvite) {
      toast("You do not have permission to invite", { tone: "critical" });
      return;
    }
    setSheet("invite");
  }

  async function saveRoles(matrix: Record<string, string[]>) {
    const ok = await handleSaveTeamRoles(matrix);
    if (ok) {
      const refreshed = await ensureRoles();
      if (refreshed) setSheetRoles(refreshed);
      toast("Permissions saved", { tone: "good" });
    } else {
      toast("Could not save permissions", { tone: "critical" });
    }
    return ok;
  }

  async function changeRole(userId: string, role: string) {
    const ok = await handleUpdateMemberRole(userId, role);
    if (ok) toast(`Role set to ${role}`, { tone: "good" });
    else toast("Could not change role", { tone: "critical" });
    return ok;
  }

  async function removeMember(userId: string, label: string) {
    if (!window.confirm(`Remove ${label} from this team?`)) return false;
    const ok = await handleRemoveMember(userId);
    if (ok) toast("Member removed", { tone: "good" });
    else toast("Could not remove member", { tone: "critical" });
    return ok;
  }

  async function openMember(userId: string) {
    if (!rolesForUi) {
      const roles = await ensureRoles();
      if (!roles) {
        toast("Could not load roles", { tone: "critical" });
        return;
      }
    }
    setSelectedMemberId(userId);
    setSheet("member");
  }

  if (view === "hub" && active) {
    return (
      <div className="animate-rise space-y-4">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="min-w-0 space-y-2">
            <Button
              type="button"
              size="sm"
              variant="ghost"
              className="-ml-2 text-muted-foreground"
              onClick={backToBrowse}
            >
              <ArrowLeftIcon aria-hidden="true" className="size-3.5" />
              All teams
            </Button>
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <h1 className="text-2xl font-semibold tracking-tight text-foreground sm:text-[1.65rem]">
                  {active.name}
                </h1>
                {active.role ? (
                  <Badge
                    variant="outline"
                    className="rounded-sm capitalize"
                  >
                    {active.role}
                  </Badge>
                ) : null}
              </div>
              <p className="mt-1 font-mono text-[11px] text-muted-foreground">
                {active.slug}
                {authUser ? ` · signed in as ${authUser.email}` : ""}
              </p>
            </div>
          </div>
          <div className="flex flex-wrap gap-2">
            {canManageSettings ? (
              <Button
                size="sm"
                variant="outline"
                disabled={teamBusy}
                onClick={() => setSheet("rename")}
              >
                <PencilIcon aria-hidden="true" className="size-3.5" />
                Rename
              </Button>
            ) : null}
            <Button
              size="sm"
              variant="outline"
              disabled={teamBusy}
              onClick={() => void openRoles()}
            >
              <ShieldIcon aria-hidden="true" className="size-3.5" />
              Roles
            </Button>
            <Button
              size="sm"
              disabled={teamBusy || (rolesForUi !== null && !canInvite)}
              onClick={() => void openInvite()}
              title={
                rolesForUi !== null && !canInvite
                  ? "You need invite_members permission"
                  : undefined
              }
            >
              <UserPlusIcon aria-hidden="true" className="size-3.5" />
              Invite
            </Button>
          </div>
        </div>

        <section className="glass-panel overflow-hidden rounded-[1.35rem]">
          <div className="border-b border-hairline px-4 py-3">
            <h2 className="text-sm font-semibold text-foreground">Members</h2>
            <p className="mt-0.5 text-xs text-muted-foreground">
              People on this team. Open someone to change their role or remove
              them.
            </p>
          </div>

          {members.length === 0 ? (
            <EmptyState
              compact
              icon={UserPlusIcon}
              title="No members yet"
              description="Invite someone to collaborate on this team."
              actions={
                rolesForUi === null || canInvite ? (
                  <Button size="sm" onClick={() => void openInvite()}>
                    <UserPlusIcon aria-hidden="true" className="size-3.5" />
                    Invite member
                  </Button>
                ) : null
              }
            />
          ) : (
            <ul className="divide-y divide-hairline">
              {members.map((m) => (
                <li key={m.userId}>
                  <MemberRow
                    member={m}
                    isSelf={authUser?.id === m.userId}
                    onOpen={() => openMember(m.userId)}
                  />
                </li>
              ))}
            </ul>
          )}

          <div className="border-t border-hairline px-4 py-2.5">
            <p className="font-mono text-[11px] text-muted-foreground">
              {members.length} member{members.length === 1 ? "" : "s"}
              {` · ${active.slug}`}
              {rolesForUi?.myRole ? ` · you are ${rolesForUi.myRole}` : ""}
              {canManageRoles ? " · can edit roles" : ""}
            </p>
          </div>
        </section>

        {sheet === "invite" && rolesForUi ? (
          <InviteSheet
            teamName={active.name}
            roles={rolesForUi.roles}
            myRole={rolesForUi.myRole}
            busy={teamBusy}
            onClose={() => setSheet(null)}
            onInvite={invite}
          />
        ) : null}

        {sheet === "roles" && rolesForUi ? (
          <RolesSheet
            teamName={active.name}
            rolesPayload={rolesForUi}
            busy={teamBusy}
            onClose={() => setSheet(null)}
            onSave={saveRoles}
          />
        ) : null}

        {sheet === "member" && selectedMember && rolesForUi ? (
          <MemberSheet
            member={selectedMember}
            roles={rolesForUi.roles}
            myRole={rolesForUi.myRole}
            canChangeRoles={canChangeRoles}
            canRemove={canRemove}
            isSelf={authUser?.id === selectedMember.userId}
            busy={teamBusy}
            onClose={() => {
              setSheet(null);
              setSelectedMemberId(null);
            }}
            onChangeRole={changeRole}
            onRemove={removeMember}
          />
        ) : null}

        {sheet === "rename" ? (
          <RenameTeamSheet
            currentName={active.name}
            slug={active.slug}
            busy={teamBusy}
            onClose={() => setSheet(null)}
            onRename={renameTeamName}
          />
        ) : null}
      </div>
    );
  }

  return (
    <div className="animate-rise space-y-4">
      <PageHeader
        title="Teams"
        description="One email can create teams and join others. Switch anytime from the header."
        badge={
          <Badge variant="outline" className="rounded-sm font-mono text-[11px]">
            {teams.length} team{teams.length === 1 ? "" : "s"}
          </Badge>
        }
        actions={
          <div className="flex flex-wrap gap-2">
            <Button size="sm" onClick={() => setSheet("create")}>
              <PlusIcon aria-hidden="true" className="size-3.5" />
              New team
            </Button>
            {authUser ? (
              <Button size="sm" variant="outline" onClick={handleLogout}>
                <LogOutIcon aria-hidden="true" className="size-3.5" />
                Sign out
              </Button>
            ) : null}
          </div>
        }
      />

      {authUser ? (
        <p className="font-mono text-[11px] text-muted-foreground">
          Signed in as {authUser.email}
          {currentTeam ? ` · active ${currentTeam}` : ""}
        </p>
      ) : null}

      <div className="space-y-3">
        <SearchField
          value={query}
          onChange={setQuery}
          placeholder="Filter by name or slug"
          aria-label="Filter teams"
        />

        {teams.length === 0 ? (
          <div className="glass-panel overflow-hidden rounded-[1.35rem]">
            <EmptyState
              compact
              icon={UsersIcon}
              title="No teams yet"
              description="Create a team to invite people and scope apps."
              actions={
                <Button size="sm" onClick={() => setSheet("create")}>
                  <PlusIcon aria-hidden="true" className="size-3.5" />
                  New team
                </Button>
              }
            />
          </div>
        ) : filteredTeams.length === 0 ? (
          <div className="glass-panel overflow-hidden rounded-[1.35rem]">
            <EmptyState
              compact
              icon={UsersIcon}
              title="No matching teams"
              description="Clear the search or create a new team."
            />
          </div>
        ) : (
          <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
            {filteredTeams.map(
              (team: {
                id: string;
                slug: string;
                name: string;
                role?: string;
              }) => (
                <TeamCard
                  key={team.id}
                  name={team.name}
                  slug={team.slug}
                  role={team.role}
                  isActive={team.slug === currentTeam}
                  disabled={teamBusy || openingSlug === team.slug}
                  onSelect={() => void openTeam(team.slug)}
                />
              ),
            )}
          </div>
        )}
      </div>

      {sheet === "create" ? (
        <CreateTeamSheet
          busy={teamBusy}
          onClose={() => setSheet(null)}
          onCreate={createTeam}
        />
      ) : null}
    </div>
  );
}
