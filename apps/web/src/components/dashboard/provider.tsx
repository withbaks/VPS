"use client";

import {
  createContext,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import {
  attachAddon,
  attachDomain,
  attachModel,
  clearAuthSession,
  connectGitHubDev,
  connectGitHubPAT,
  changePassword,
  createAddon,
  createModel,
  createTeam,
  renameTeam,
  deployExample,
  deployFromRepo,
  destroyAddon,
  destroyApp,
  detachAddon,
  detachModel,
  passwordLogin,
  registerAccount,
  disconnectGitHub,
  fetchAddons,
  fetchAppAddons,
  fetchAppLogs,
  fetchAppMetrics,
  fetchAppModels,
  fetchAppSecrets,
  fetchApps,
  fetchDeploys,
  fetchGitHubRepos,
  fetchGitHubStatus,
  fetchMe,
  fetchModels,
  fetchPreviews,
  fetchStatus,
  fetchTeamMembers,
  fetchTeamRoles,
  fetchTeams,
  formatBytes,
  getApiBase,
  getStoredEmail,
  getStoredTeam,
  getStoredToken,
  preferredOpenURL,
  githubOAuthStartURL,
  startGitHubOAuth,
  inviteTeamMember,
  linkAppRepo,
  destroyPreview,
  removeTeamMember,
  revealAddonCredentials,
  revealAppSecret,
  rollbackApp,
  scaleApp,
  setAppSecret,
  setStoredTeam,
  stopModel,
  unsetAppSecret,
  updateTeamMemberRole,
  updateTeamRoles,
  type AddonCredentials,
  type AddonRecord,
  type AppRecord,
  type AuthUser,
  type ModelRecord,
  type DeployPolicy,
  type DeployRecord,
  type GitHubRepo,
  type GitHubStatus,
  type MetricSeries,
  type PlatformStatus,
  type SecretRecord,
  type TeamMember,
  type TeamRecord,
  type TeamRolesPayload,
} from "@/lib/api";
import { deriveFirstRunState } from "@/components/dashboard/first-run";

type LoadState = "loading" | "ready" | "error";

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type DashboardContextValue = any;

const DashboardContext = createContext<DashboardContextValue>(null);

function useDashboardState() {
  const [apps, setApps] = useState<AppRecord[]>([]);
  const [deploys, setDeploys] = useState<DeployRecord[]>([]);
  const [hint, setHint] = useState<string>("");
  const [status, setStatus] = useState<PlatformStatus | null>(null);
  const [github, setGithub] = useState<GitHubStatus | null>(null);
  const [repos, setRepos] = useState<GitHubRepo[]>([]);
  const [state, setState] = useState<LoadState>("loading");
  const [error, setError] = useState<string>("");
  const [selectedSlug, setSelectedSlug] = useState<string>("");
  const [logs, setLogs] = useState<string>("");
  const [logsHint, setLogsHint] = useState<string>("");
  const [logsError, setLogsError] = useState<string>("");
  const [logsLoading, setLogsLoading] = useState(false);
  const [rollbackBusy, setRollbackBusy] = useState(false);
  const [domainBusy, setDomainBusy] = useState(false);
  const [domainInput, setDomainInput] = useState("");
  const [actionMsg, setActionMsg] = useState<string>("");
  const [patInput, setPatInput] = useState("");
  const [githubBusy, setGithubBusy] = useState(false);
  const [linkRepo, setLinkRepo] = useState("");
  const [linkBranch, setLinkBranch] = useState("main");
  const [linkAppName, setLinkAppName] = useState("hello");
  const [deployBusy, setDeployBusy] = useState(false);
  const [addons, setAddons] = useState<AddonRecord[]>([]);
  const [models, setModels] = useState<ModelRecord[]>([]);
  const [appAddons, setAppAddons] = useState<
    Array<{ appId: string; addonId: string; envKey: string; addon?: AddonRecord }>
  >([]);
  const [appModels, setAppModels] = useState<
    Array<{ appId: string; modelId: string; envKey: string; model?: ModelRecord }>
  >([]);
  const [addonBusy, setAddonBusy] = useState(false);
  const [modelBusy, setModelBusy] = useState(false);
  const [addonName, setAddonName] = useState("appdb");
  const [modelName, setModelName] = useState("demo");
  const [attachAddonSlug, setAttachAddonSlug] = useState("");
  const [attachModelSlug, setAttachModelSlug] = useState("");
  const [revealed, setRevealed] = useState<Record<string, AddonCredentials>>({});
  const [logService, setLogService] = useState<string>("");
  const [secrets, setSecrets] = useState<SecretRecord[]>([]);
  const [secretBusy, setSecretBusy] = useState(false);
  const [secretKey, setSecretKey] = useState("GREETING");
  const [secretValue, setSecretValue] = useState("");
  const [revealedSecrets, setRevealedSecrets] = useState<Record<string, string>>(
    {},
  );
  const [metricsSeries, setMetricsSeries] = useState<MetricSeries[]>([]);
  const [metricsError, setMetricsError] = useState("");
  const [previews, setPreviews] = useState<AppRecord[]>([]);
  const [policy, setPolicy] = useState<DeployPolicy | null>(null);
  const [previewBusy, setPreviewBusy] = useState(false);
  const [scaleBusy, setScaleBusy] = useState(false);
  const [scaleInput, setScaleInput] = useState("1");
  const [scaleService, setScaleService] = useState("");
  const [authUser, setAuthUser] = useState<AuthUser | null>(null);
  const [teams, setTeams] = useState<TeamRecord[]>([]);
  const [currentTeam, setCurrentTeam] = useState<string>("");
  const [members, setMembers] = useState<TeamMember[]>([]);
  const [teamRoles, setTeamRoles] = useState<TeamRolesPayload | null>(null);
  const [loginEmail, setLoginEmail] = useState(() => getStoredEmail() || "");
  const [loginName, setLoginName] = useState("");
  const [loginPassword, setLoginPassword] = useState("");
  const [inviteEmail, setInviteEmail] = useState("");
  const [newTeamName, setNewTeamName] = useState("");
  const [teamBusy, setTeamBusy] = useState(false);
  const [sessionReady, setSessionReady] = useState(false);
  const [needsLogin, setNeedsLogin] = useState(false);
  const [mustChangePassword, setMustChangePassword] = useState(false);
  const [loginError, setLoginError] = useState("");
  const [wizardOpen, setWizardOpen] = useState(false);
  const [wizardPrefill, setWizardPrefill] = useState<{
    appSlug?: string;
    source?: "github" | "upload" | "cli" | "sample";
  } | null>(null);
  const [deploySuccess, setDeploySuccess] = useState<{
    url: string;
    httpUrl?: string;
    slug: string;
    trustTip: string;
  } | null>(null);

  function pickDefaultTeam(
    teamsList: TeamRecord[],
    preferred?: TeamRecord | null,
  ): string {
    const stored = getStoredTeam();
    if (stored && teamsList.some((t) => t.slug === stored)) {
      return stored;
    }
    const personal =
      teamsList.find((t) => t.slug === "personal") ||
      preferred ||
      teamsList[0];
    const slug = personal?.slug || "";
    if (slug) setStoredTeam(slug);
    return slug;
  }

  useEffect(() => {
    let cancelled = false;

    async function ensureSession(): Promise<boolean> {
      if (getStoredToken()) {
        try {
          const me = await fetchMe();
          if (cancelled) return false;
          setAuthUser(me.user);
          setTeams(me.teams ?? []);
          setMustChangePassword(
            !!(me.mustChangePassword || me.user.mustChangePassword),
          );
          const team = pickDefaultTeam(me.teams ?? [], me.team);
          setCurrentTeam(team);
          setLoginEmail(me.user.email);
          if (me.user.name) setLoginName(me.user.name);
          setNeedsLogin(false);
          if (team) {
            const [mem, roles] = await Promise.all([
              fetchTeamMembers(team).catch(() => ({
                members: [] as TeamMember[],
              })),
              fetchTeamRoles(team).catch(() => null),
            ]);
            if (!cancelled) {
              setMembers(mem.members ?? []);
              setTeamRoles(roles);
            }
          }
          return true;
        } catch {
          clearAuthSession({ keepEmail: true });
        }
      }
      // Do not soft-login automatically - juniors must Sign in explicitly.
      if (!cancelled) {
        setAuthUser(null);
        setNeedsLogin(true);
        const remembered = getStoredEmail();
        if (remembered) setLoginEmail(remembered);
      }
      return false;
    }

    async function load(initial: boolean) {
      if (initial) {
        setState("loading");
        setError("");
        const ok = await ensureSession();
        if (cancelled) return;
        setSessionReady(true);
        if (!ok) {
          // Still probe control plane health for the login gate.
          try {
            const statusRes = await fetchStatus();
            if (!cancelled) {
              setStatus(statusRes);
              setState("ready");
            }
          } catch (err) {
            if (!cancelled) {
              setError(err instanceof Error ? err.message : "API unreachable");
              setState("error");
            }
          }
          return;
        }
      }
      if (!getStoredToken()) {
        return;
      }
      try {
        const [appsRes, deploysRes, statusRes, ghRes, addonsRes, modelsRes, previewRes] =
          await Promise.all([
            fetchApps(),
            fetchDeploys(),
            fetchStatus(),
            fetchGitHubStatus().catch(() => null),
            fetchAddons().catch(() => ({ addons: [] as AddonRecord[] })),
            fetchModels().catch(() => ({ models: [] as ModelRecord[] })),
            fetchPreviews().catch(() => ({
              previews: [] as AppRecord[],
              policy: undefined,
            })),
          ]);
        if (cancelled) return;
        setApps(appsRes.apps);
        setDeploys(deploysRes.deploys);
        setHint(deploysRes.hint ?? "");
        setStatus(statusRes);
        const dataAddons = addonsRes.addons.filter((a) => a.type !== "model");
        setAddons(dataAddons);
        setModels(modelsRes.models);
        setPreviews(previewRes.previews ?? []);
        if (previewRes.policy) setPolicy(previewRes.policy);
        if (ghRes) setGithub(ghRes);
        else if (statusRes.github) setGithub(statusRes.github);
        if (statusRes.currentUser) setAuthUser(statusRes.currentUser);
        if (statusRes.currentTeam?.slug) {
          setCurrentTeam((prev) => prev || statusRes.currentTeam!.slug);
        }
        setState("ready");
        setSelectedSlug((prev) => {
          if (prev && appsRes.apps.some((a) => a.slug === prev)) return prev;
          return appsRes.apps[0]?.slug || "";
        });
        setAttachAddonSlug((prev) => prev || dataAddons[0]?.slug || "");
        setAttachModelSlug((prev) => prev || modelsRes.models[0]?.slug || "");
        if (ghRes?.connected) {
          try {
            const repoRes = await fetchGitHubRepos();
            if (!cancelled) {
              setRepos(repoRes.repos);
              setLinkRepo((prev) => prev || repoRes.repos[0]?.full_name || "");
              setLinkBranch((prev) =>
                prev && prev !== "main"
                  ? prev
                  : repoRes.repos[0]?.default_branch || "main",
              );
            }
          } catch {
            /* repos optional while polling */
          }
        }
      } catch (err) {
        if (cancelled) return;
        setState("error");
        setError(
          err instanceof Error
            ? err.message
            : "Could not reach the Cloud with Baks API.",
        );
      }
    }

    void load(true);
    const id = window.setInterval(() => {
      void load(false);
    }, 3000);
    return () => {
      cancelled = true;
      window.clearInterval(id);
    };
  }, []);

  useEffect(() => {
    if (!selectedSlug) {
      setLogs("");
      setLogsHint("");
      setLogsError("");
      setAppAddons([]);
      setSecrets([]);
      setRevealedSecrets({});
      setMetricsSeries([]);
      setMetricsError("");
      return;
    }
    let cancelled = false;

    async function loadLogs(initial: boolean) {
      if (initial) setLogsLoading(true);
      try {
        const res = await fetchAppLogs(selectedSlug, 120, logService || undefined);
        if (cancelled) return;
        setLogs(res.text);
        setLogsHint(res.hint);
        setLogsError("");
      } catch (err) {
        if (cancelled) return;
        setLogsError(err instanceof Error ? err.message : "Could not load logs");
      } finally {
        if (!cancelled) setLogsLoading(false);
      }
    }

    async function loadAppAddons() {
      try {
        const res = await fetchAppAddons(selectedSlug);
        if (!cancelled) {
          setAppAddons(res.addons.filter((a) => a.addon?.type !== "model"));
        }
      } catch {
        if (!cancelled) setAppAddons([]);
      }
    }

    async function loadAppModels() {
      try {
        const res = await fetchAppModels(selectedSlug);
        if (!cancelled) setAppModels(res.models);
      } catch {
        if (!cancelled) setAppModels([]);
      }
    }

    async function loadSecrets() {
      try {
        const res = await fetchAppSecrets(selectedSlug);
        if (!cancelled) setSecrets(res.secrets);
      } catch {
        if (!cancelled) setSecrets([]);
      }
    }

    async function loadMetrics() {
      try {
        const res = await fetchAppMetrics(selectedSlug, 60);
        if (!cancelled) {
          setMetricsSeries(res.series);
          setMetricsError("");
        }
      } catch (err) {
        if (!cancelled) {
          setMetricsSeries([]);
          setMetricsError(
            err instanceof Error ? err.message : "Could not load metrics",
          );
        }
      }
    }

    void loadLogs(true);
    void loadAppAddons();
    void loadAppModels();
    void loadSecrets();
    void loadMetrics();
    const id = window.setInterval(() => {
      void loadLogs(false);
      void loadAppAddons();
      void loadSecrets();
      void loadMetrics();
    }, 4000);
    return () => {
      cancelled = true;
      window.clearInterval(id);
    };
  }, [selectedSlug, logService]);

  const agentConnected = status?.agent === "connected";
  const selectedApp = apps.find((a) => a.slug === selectedSlug) ?? null;
  const canRollback =
    !!selectedApp?.previousImage ||
    !!selectedApp?.services?.some((s) => s.previousImage);

  const deployOpenUrl = deploySuccess
    ? preferredOpenURL(deploySuccess) || deploySuccess.url || null
    : null;
  const firstRun = deriveFirstRunState({
    loadState: state,
    agentConnected,
    appsCount: apps.length,
    status,
    deploySuccessUrl: deployOpenUrl,
    currentTeam,
  });
  const firstRunPhase = firstRun.phase;
  const primaryCta = firstRun.primaryCta;
  const hasApps = firstRun.hasApps;

  useEffect(() => {
    if (!selectedApp) return;
    const n = selectedApp.replicas && selectedApp.replicas > 0 ? selectedApp.replicas : 1;
    setScaleInput(String(n));
    if (selectedApp.services && selectedApp.services.length > 0) {
      const primary =
        selectedApp.services.find((s) => s.primary) ||
        selectedApp.services.find((s) => s.public) ||
        selectedApp.services[0];
      setScaleService(primary?.name || "");
    } else {
      setScaleService("");
    }
  }, [selectedApp?.slug, selectedApp?.replicas]);

  async function onRollback() {
    if (!selectedApp) return;
    setRollbackBusy(true);
    setActionMsg("");
    try {
      const res = await rollbackApp(selectedApp.slug);
      setActionMsg(`Rollback queued: ${res.deploy.id}`);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Rollback failed");
    } finally {
      setRollbackBusy(false);
    }
  }

  async function onScale() {
    if (!selectedApp) return;
    const n = Number.parseInt(scaleInput, 10);
    if (!Number.isFinite(n) || n < 1) {
      setActionMsg("Replicas must be an integer >= 1");
      return;
    }
    setScaleBusy(true);
    setActionMsg("");
    try {
      const res = await scaleApp(
        selectedApp.slug,
        n,
        scaleService.trim() || undefined,
      );
      setActionMsg(
        `Scale queued: ${res.deploy.id} → ${n} replica(s)${res.note ? ` - ${res.note}` : ""}`,
      );
      const appsRes = await fetchApps();
      setApps(appsRes.apps);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Scale failed");
    } finally {
      setScaleBusy(false);
    }
  }

  async function onAttachDomain() {
    if (!selectedApp || !domainInput.trim()) return;
    setDomainBusy(true);
    setActionMsg("");
    try {
      const res = await attachDomain(selectedApp.slug, domainInput.trim());
      setActionMsg(
        `Domain attached: ${res.url}${res.note ? ` - ${res.note}` : ""}`,
      );
      setDomainInput("");
      const appsRes = await fetchApps();
      setApps(appsRes.apps);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Attach domain failed");
    } finally {
      setDomainBusy(false);
    }
  }

  async function refreshGitHub() {
    const gh = await fetchGitHubStatus();
    setGithub(gh);
    if (gh.connected) {
      const repoRes = await fetchGitHubRepos();
      setRepos(repoRes.repos);
      if (repoRes.repos[0] && !linkRepo) {
        setLinkRepo(repoRes.repos[0].full_name);
        setLinkBranch(repoRes.repos[0].default_branch || "main");
      }
    } else {
      setRepos([]);
    }
  }

  async function onConnectDev() {
    setGithubBusy(true);
    setActionMsg("");
    try {
      const res = await connectGitHubDev();
      setActionMsg(res.note || "Connected fixture (dev) mode");
      await refreshGitHub();
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Connect failed");
    } finally {
      setGithubBusy(false);
    }
  }

  async function onConnectPAT() {
    if (!patInput.trim()) return;
    setGithubBusy(true);
    setActionMsg("");
    try {
      const res = await connectGitHubPAT(patInput.trim());
      setPatInput("");
      setActionMsg(res.note || "Connected via PAT");
      await refreshGitHub();
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "PAT connect failed");
    } finally {
      setGithubBusy(false);
    }
  }

  async function onDisconnectGitHub() {
    setGithubBusy(true);
    setActionMsg("");
    try {
      await disconnectGitHub();
      setActionMsg("GitHub disconnected");
      await refreshGitHub();
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Disconnect failed");
    } finally {
      setGithubBusy(false);
    }
  }

  async function onLinkAndDeploy() {
    const repo = linkRepo.trim();
    const appSlug = linkAppName.trim() || "hello";
    if (!repo) return;
    setDeployBusy(true);
    setActionMsg("");
    try {
      const linked = await linkAppRepo(appSlug, repo, linkBranch.trim() || "main");
      setActionMsg(linked.note || `Linked ${repo}`);
      const dep = await deployFromRepo(appSlug);
      setActionMsg(`Deploy queued from ${repo}: ${dep.deploy.id}`);
      setSelectedSlug(appSlug);
      const appsRes = await fetchApps();
      setApps(appsRes.apps);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Link/deploy failed");
    } finally {
      setDeployBusy(false);
    }
  }

  async function onDestroyPreview(slug: string) {
    setPreviewBusy(true);
    setActionMsg("");
    try {
      const res = await destroyPreview(slug);
      setActionMsg(res.message || `Teardown queued for ${slug}`);
      const previewRes = await fetchPreviews();
      setPreviews(previewRes.previews ?? []);
      if (previewRes.policy) setPolicy(previewRes.policy);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Teardown failed");
    } finally {
      setPreviewBusy(false);
    }
  }

  async function onDestroyApp(slug: string): Promise<boolean> {
    setDeployBusy(true);
    setActionMsg("");
    try {
      const res = await destroyApp(slug);
      setActionMsg(res.message || `Delete queued for ${slug}`);
      const list = await refreshAppsAndDeploys();
      if (selectedSlug === slug) {
        setSelectedSlug(list[0]?.slug || "");
      }
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Delete failed");
      return false;
    } finally {
      setDeployBusy(false);
    }
  }

  async function onCreateAddon(type: "postgres" | "redis", name?: string) {
    setAddonBusy(true);
    setActionMsg("");
    try {
      const base =
        name?.trim() ||
        (selectedApp
          ? `${selectedApp.slug}-${type}`
          : type);
      const res = await createAddon(type, base);
      setActionMsg(
        `Created ${res.addon.type} addon ${res.addon.slug} [${res.addon.status}]`,
      );
      setAttachAddonSlug(res.addon.slug);
      setAddonName("");
      const list = await fetchAddons();
      setAddons(list.addons.filter((a) => a.type !== "model"));
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Create addon failed");
    } finally {
      setAddonBusy(false);
    }
  }

  async function onDestroyAddon(slug: string) {
    setAddonBusy(true);
    setActionMsg("");
    try {
      await destroyAddon(slug);
      setActionMsg(`Destroying addon ${slug}`);
      setRevealed((prev) => {
        const next = { ...prev };
        delete next[slug];
        return next;
      });
      const list = await fetchAddons();
      setAddons(list.addons.filter((a) => a.type !== "model"));
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Destroy failed");
    } finally {
      setAddonBusy(false);
    }
  }

  async function onCreateModel() {
    setModelBusy(true);
    setActionMsg("");
    try {
      const res = await createModel(modelName.trim() || "model");
      setActionMsg(
        `Created model ${res.model.slug} [${res.model.status}] - ${res.model.endpointPublic || "provisioning"}`,
      );
      setAttachModelSlug(res.model.slug);
      setModelName("");
      const list = await fetchModels();
      setModels(list.models);
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Create model failed");
      return false;
    } finally {
      setModelBusy(false);
    }
  }

  async function onStopModel(slug: string) {
    setModelBusy(true);
    setActionMsg("");
    try {
      await stopModel(slug);
      setActionMsg(`Stopping model ${slug}`);
      const list = await fetchModels();
      setModels(list.models);
      if (selectedApp) {
        const att = await fetchAppModels(selectedApp.slug);
        setAppModels(att.models);
      }
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Stop model failed");
      return false;
    } finally {
      setModelBusy(false);
    }
  }

  async function onAttachModel(modelSlug?: string, appSlug?: string) {
    const targetModel = (modelSlug || attachModelSlug).trim();
    const targetApp = (appSlug || selectedApp?.slug || "").trim();
    if (!targetApp || !targetModel) return false;
    setModelBusy(true);
    setActionMsg("");
    try {
      if (appSlug && appSlug !== selectedSlug) {
        setSelectedSlug(appSlug);
        setLogService("");
      }
      const res = await attachModel(targetApp, targetModel);
      setActionMsg(res.note || `Attached model ${targetModel}`);
      const att = await fetchAppModels(targetApp);
      setAppModels(att.models);
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Attach model failed");
      return false;
    } finally {
      setModelBusy(false);
    }
  }

  async function onDetachModel(
    modelId: string,
    slug: string,
    appSlug?: string,
  ) {
    const targetApp = (appSlug || selectedApp?.slug || "").trim();
    if (!targetApp) return false;
    setModelBusy(true);
    setActionMsg("");
    try {
      await detachModel(targetApp, modelId);
      setActionMsg(`Detached model ${slug}`);
      const att = await fetchAppModels(targetApp);
      setAppModels(att.models);
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Detach model failed");
      return false;
    } finally {
      setModelBusy(false);
    }
  }

  async function onAttachAddon(addonSlug?: string, appSlug?: string) {
    const targetAddon = (addonSlug || attachAddonSlug).trim();
    const targetApp = (appSlug || selectedApp?.slug || "").trim();
    if (!targetApp || !targetAddon) return;
    setAddonBusy(true);
    setActionMsg("");
    try {
      if (appSlug && appSlug !== selectedSlug) {
        setSelectedSlug(appSlug);
        setLogService("");
      }
      const res = await attachAddon(targetApp, targetAddon);
      setActionMsg(res.note || `Attached ${targetAddon} to ${targetApp}`);
      setAttachAddonSlug(targetAddon);
      const att = await fetchAppAddons(targetApp);
      setAppAddons(att.addons);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Attach failed");
    } finally {
      setAddonBusy(false);
    }
  }

  async function onDetachAddon(addonId: string, slug: string) {
    if (!selectedApp) return;
    setAddonBusy(true);
    setActionMsg("");
    try {
      await detachAddon(selectedApp.slug, addonId);
      setActionMsg(`Detached ${slug}`);
      const att = await fetchAppAddons(selectedApp.slug);
      setAppAddons(att.addons);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Detach failed");
    } finally {
      setAddonBusy(false);
    }
  }

  async function onReveal(slug: string) {
    setAddonBusy(true);
    setActionMsg("");
    try {
      const creds = await revealAddonCredentials(slug);
      setRevealed((prev) => ({ ...prev, [slug]: creds }));
      setActionMsg(`Revealed credentials for ${slug}`);
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Reveal failed");
    } finally {
      setAddonBusy(false);
    }
  }

  async function onSetSecret() {
    if (!selectedApp || !secretKey.trim() || !secretValue) return false;
    setSecretBusy(true);
    setActionMsg("");
    try {
      const res = await setAppSecret(
        selectedApp.slug,
        secretKey.trim(),
        secretValue,
        true,
      );
      setActionMsg(res.note || `Secret ${res.secret.key} encrypted`);
      setSecretValue("");
      setRevealedSecrets((prev) => {
        const next = { ...prev };
        delete next[res.secret.key];
        return next;
      });
      const list = await fetchAppSecrets(selectedApp.slug);
      setSecrets(list.secrets);
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Set secret failed");
      return false;
    } finally {
      setSecretBusy(false);
    }
  }

  async function onRevealSecret(key: string) {
    if (!selectedApp) return false;
    setSecretBusy(true);
    setActionMsg("");
    try {
      const res = await revealAppSecret(selectedApp.slug, key);
      setRevealedSecrets((prev) => ({ ...prev, [key]: res.value }));
      setActionMsg(`Revealed ${key} (audited)`);
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Reveal secret failed");
      return false;
    } finally {
      setSecretBusy(false);
    }
  }

  async function onUnsetSecret(key: string) {
    if (!selectedApp) return false;
    setSecretBusy(true);
    setActionMsg("");
    try {
      await unsetAppSecret(selectedApp.slug, key);
      setActionMsg(`Unset ${key}`);
      setRevealedSecrets((prev) => {
        const next = { ...prev };
        delete next[key];
        return next;
      });
      const list = await fetchAppSecrets(selectedApp.slug);
      setSecrets(list.secrets);
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Unset secret failed");
      return false;
    } finally {
      setSecretBusy(false);
    }
  }

  async function applyAuthSession(login: {
    user: AuthUser;
    team?: TeamRecord;
    teams?: TeamRecord[];
    mustChangePassword?: boolean;
  }): Promise<boolean> {
    setAuthUser(login.user);
    setTeams(login.teams ?? []);
    setLoginEmail(login.user.email);
    if (login.user.name) setLoginName(login.user.name);
    setMustChangePassword(
      !!(login.mustChangePassword || login.user.mustChangePassword),
    );
    const personal =
      (login.teams ?? []).find((t) => t.slug === "personal") || login.team;
    const teamSlug = personal?.slug || login.team?.slug || "";
    if (teamSlug) setStoredTeam(teamSlug);
    setCurrentTeam(teamSlug);
    setNeedsLogin(false);
    setLoginPassword("");
    setActionMsg(`Signed in as ${login.user.email}`);
    const teamKey = teamSlug || "personal";
    const [mem, roles] = await Promise.all([
      fetchTeamMembers(teamKey).catch(() => ({ members: [] as TeamMember[] })),
      fetchTeamRoles(teamKey).catch(() => null),
    ]);
    setMembers(mem.members ?? []);
    setTeamRoles(roles);
    setSelectedSlug("");
    setDeploySuccess(null);
    try {
      const [appsRes, deploysRes, statusRes] = await Promise.all([
        fetchApps(),
        fetchDeploys(),
        fetchStatus(),
      ]);
      setApps(appsRes.apps);
      setDeploys(deploysRes.deploys);
      setHint(deploysRes.hint ?? "");
      setStatus(statusRes);
      setSelectedSlug(appsRes.apps[0]?.slug || "");
      setState("ready");
    } catch {
      /* apps may load after */
    }
    return true;
  }

  async function handlePasswordLogin(opts?: {
    email?: string;
    password?: string;
  }): Promise<boolean> {
    const email = (opts?.email ?? loginEmail).trim();
    const password = opts?.password ?? loginPassword;
    setTeamBusy(true);
    setLoginError("");
    try {
      const login = await passwordLogin(email, password);
      await applyAuthSession(login);
      return true;
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Sign in failed";
      setLoginError(msg);
      setActionMsg(msg);
      return false;
    } finally {
      setTeamBusy(false);
    }
  }

  async function handleRegister(opts?: {
    email?: string;
    name?: string;
    password?: string;
  }): Promise<boolean> {
    const email = (opts?.email ?? loginEmail).trim();
    const name =
      (opts?.name ?? loginName).trim() || email.split("@")[0] || "You";
    const password = opts?.password ?? loginPassword;
    setTeamBusy(true);
    setLoginError("");
    try {
      const login = await registerAccount(email, name, password);
      await applyAuthSession(login);
      return true;
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Register failed";
      setLoginError(msg);
      setActionMsg(msg);
      return false;
    } finally {
      setTeamBusy(false);
    }
  }

  async function handleCompleteOnboarding(payload: {
    name: string;
    newPassword: string;
  }): Promise<boolean> {
    setTeamBusy(true);
    setLoginError("");
    try {
      const res = await changePassword({
        newPassword: payload.newPassword,
        name: payload.name || undefined,
      });
      if (res.user) setAuthUser(res.user);
      setMustChangePassword(false);
      setActionMsg("Password updated");
      return true;
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Update failed";
      setLoginError(msg);
      setActionMsg(msg);
      return false;
    } finally {
      setTeamBusy(false);
    }
  }

  async function handleDevLogin(opts?: {
    email?: string;
    name?: string;
  }): Promise<boolean> {
    const email = (opts?.email ?? loginEmail).trim();
    const name =
      (opts?.name ?? loginName).trim() ||
      email.split("@")[0] ||
      "You";
    setTeamBusy(true);
    setLoginError("");
    try {
      const { devLogin } = await import("@/lib/api");
      const login = await devLogin(email, name);
      await applyAuthSession(login);
      return true;
    } catch (err) {
      const msg = err instanceof Error ? err.message : "Login failed";
      setLoginError(msg);
      setActionMsg(msg);
      return false;
    } finally {
      setTeamBusy(false);
    }
  }

  async function refreshAppsAndDeploys() {
    const [appsRes, deploysRes] = await Promise.all([
      fetchApps(),
      fetchDeploys(),
    ]);
    setApps(appsRes.apps);
    setDeploys(deploysRes.deploys);
    setHint(deploysRes.hint ?? "");
    return appsRes.apps;
  }

  async function onWizardSuccess(result: {
    deployId: string;
    appSlug: string;
    url: string;
    httpUrl?: string;
    trustTip: string;
  }) {
    const open = preferredOpenURL(result) || result.url;
    setDeploySuccess({
      url: result.url,
      httpUrl: result.httpUrl,
      slug: result.appSlug,
      trustTip: result.trustTip,
    });
    setSelectedSlug(result.appSlug);
    setActionMsg(`Deployed ${result.appSlug} - ${open}`);
    try {
      const list = await refreshAppsAndDeploys();
      if (list.some((a) => a.slug === result.appSlug)) {
        setSelectedSlug(result.appSlug);
      }
    } catch {
      /* polling load will catch up */
    }
  }

  async function onDeployExampleQuick(appName = "hello") {
    setDeployBusy(true);
    setActionMsg("");
    try {
      const res = await deployExample({ appName });
      const open = preferredOpenURL(res) || res.url || "";
      setSelectedSlug(res.app?.slug || appName);
      setDeploySuccess({
        url: res.url || "",
        httpUrl: res.httpUrl,
        slug: res.app?.slug || appName,
        trustTip: res.trustTip || `curl -k ${res.url || ""}`,
      });
      setActionMsg(res.note || `Deploy queued: ${open}`);
      await refreshAppsAndDeploys();
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Test deployment failed");
    } finally {
      setDeployBusy(false);
    }
  }

  async function handleSwitchTeam(slug: string) {
    setTeamBusy(true);
    try {
      setStoredTeam(slug);
      setCurrentTeam(slug);
      const [mem, rolesRes, appsRes, addonsRes, modelsRes] = await Promise.all([
        fetchTeamMembers(slug),
        fetchTeamRoles(slug)
          .then((roles) => ({ roles, error: null as string | null }))
          .catch((err) => ({
            roles: null,
            error: err instanceof Error ? err.message : "Load roles failed",
          })),
        fetchApps(),
        fetchAddons().catch(() => ({ addons: [] as AddonRecord[] })),
        fetchModels().catch(() => ({ models: [] as ModelRecord[] })),
      ]);
      setMembers(mem.members ?? []);
      setTeamRoles(rolesRes.roles);
      if (rolesRes.error) {
        setActionMsg(rolesRes.error);
      }
      setApps(appsRes.apps);
      setSelectedSlug(appsRes.apps[0]?.slug || "");
      setAddons(addonsRes.addons.filter((a) => a.type !== "model"));
      setModels(modelsRes.models);
      setActionMsg(`Switched to team ${slug}`);
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Switch team failed");
      return false;
    } finally {
      setTeamBusy(false);
    }
  }

  async function handleInviteMember(emailArg?: string, roleArg = "member") {
    const email = (emailArg ?? inviteEmail).trim();
    if (!currentTeam || !email) {
      return { ok: false as const };
    }
    setTeamBusy(true);
    try {
      const res = await inviteTeamMember(currentTeam, email, roleArg);
      setActionMsg(res.note || `Invited ${email}`);
      setInviteEmail("");
      const mem = await fetchTeamMembers(currentTeam);
      setMembers(mem.members ?? []);
      return {
        ok: true as const,
        note: res.note || `Invited ${email}`,
        tempPassword: res.tempPassword,
        emailSent: res.emailSent,
      };
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Invite failed");
      return { ok: false as const };
    } finally {
      setTeamBusy(false);
    }
  }

  async function handleUpdateMemberRole(userId: string, role: string) {
    if (!currentTeam || !userId || !role) return false;
    setTeamBusy(true);
    try {
      await updateTeamMemberRole(currentTeam, userId, role);
      const mem = await fetchTeamMembers(currentTeam);
      setMembers(mem.members ?? []);
      setActionMsg(`Updated role to ${role}`);
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Role update failed");
      return false;
    } finally {
      setTeamBusy(false);
    }
  }

  async function handleRemoveMember(userId: string) {
    if (!currentTeam || !userId) return false;
    setTeamBusy(true);
    try {
      await removeTeamMember(currentTeam, userId);
      const mem = await fetchTeamMembers(currentTeam);
      setMembers(mem.members ?? []);
      setActionMsg("Member removed");
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Remove failed");
      return false;
    } finally {
      setTeamBusy(false);
    }
  }

  async function handleSaveTeamRoles(
    rolePermissions: Record<string, string[]>,
  ) {
    if (!currentTeam) return false;
    setTeamBusy(true);
    try {
      const res = await updateTeamRoles(currentTeam, rolePermissions);
      const roles = await fetchTeamRoles(currentTeam).catch(() => null);
      setTeamRoles(roles);
      setActionMsg(res.note || "Role permissions saved");
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Save roles failed");
      return false;
    } finally {
      setTeamBusy(false);
    }
  }

  async function handleRefreshTeamRoles(): Promise<TeamRolesPayload | null> {
    if (!currentTeam) return null;
    try {
      const roles = await fetchTeamRoles(currentTeam);
      setTeamRoles(roles);
      return roles;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Load roles failed");
      return null;
    }
  }

  async function handleRenameTeam(nameArg: string) {
    const name = nameArg.trim();
    if (!currentTeam || !name) return false;
    setTeamBusy(true);
    try {
      const res = await renameTeam(currentTeam, name);
      const list = await fetchTeams();
      setTeams(list.teams ?? []);
      setActionMsg(res.note || `Renamed team to ${name}`);
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Rename failed");
      return false;
    } finally {
      setTeamBusy(false);
    }
  }

  async function handleCreateTeam(nameArg?: string) {
    const name = (nameArg ?? newTeamName).trim();
    if (!name) return false;
    setTeamBusy(true);
    try {
      const res = await createTeam(name);
      setNewTeamName("");
      const list = await fetchTeams();
      setTeams(list.teams ?? []);
      await handleSwitchTeam(res.team.slug);
      setActionMsg(`Created team ${res.team.slug}`);
      return true;
    } catch (err) {
      setActionMsg(err instanceof Error ? err.message : "Create team failed");
      return false;
    } finally {
      setTeamBusy(false);
    }
  }

  function handleLogout() {
    clearAuthSession({ keepEmail: true });
    setAuthUser(null);
    setTeams([]);
    setMembers([]);
    setTeamRoles(null);
    setCurrentTeam("");
    setApps([]);
    setDeploys([]);
    setMustChangePassword(false);
    setLoginPassword("");
    setNeedsLogin(true);
    setActionMsg("Signed out. Sign in again to use your team.");
  }


  return {
    apps, setApps, deploys, hint, status, github, repos, state, error,
    selectedSlug, setSelectedSlug, logs, logsHint, logsError, logsLoading,
    rollbackBusy, domainBusy, domainInput, setDomainInput, actionMsg,
    patInput, setPatInput, githubBusy, linkRepo, setLinkRepo, linkBranch, setLinkBranch,
    linkAppName, setLinkAppName, deployBusy, addons, models, appAddons, appModels,
    addonBusy, modelBusy, addonName, setAddonName, modelName, setModelName,
    attachAddonSlug, setAttachAddonSlug, attachModelSlug, setAttachModelSlug,
    revealed, logService, setLogService, secrets, secretBusy, secretKey, setSecretKey,
    secretValue, setSecretValue, revealedSecrets, metricsSeries, metricsError,
    previews, policy, previewBusy, scaleBusy, scaleInput, setScaleInput,
    scaleService, setScaleService, authUser, teams, currentTeam, members,
    teamRoles, loginEmail, setLoginEmail, loginName, setLoginName,
    loginPassword, setLoginPassword, inviteEmail, setInviteEmail,
    newTeamName, setNewTeamName, teamBusy, selectedApp, agentConnected, canRollback,
    sessionReady, needsLogin, mustChangePassword, loginError, wizardOpen, setWizardOpen, wizardPrefill, setWizardPrefill, deploySuccess,
    setDeploySuccess, onWizardSuccess, onDeployExampleQuick, refreshAppsAndDeploys,
    firstRun, firstRunPhase, primaryCta, hasApps,
    onRollback, onScale, onAttachDomain, onConnectDev, onConnectPAT,
    onDisconnectGitHub, onLinkAndDeploy, onDestroyPreview, onDestroyApp, onCreateAddon, onDestroyAddon,
    onCreateModel, onStopModel, onAttachModel, onDetachModel, onAttachAddon, onDetachAddon,
    onReveal, onSetSecret, onRevealSecret, onUnsetSecret,
    handlePasswordLogin, handleRegister, handleCompleteOnboarding, handleDevLogin,
    handleSwitchTeam, handleInviteMember, handleUpdateMemberRole, handleRemoveMember,
    handleSaveTeamRoles, handleRefreshTeamRoles, handleCreateTeam, handleRenameTeam,
    handleLogout, formatBytes, getApiBase, getStoredToken, getStoredEmail, githubOAuthStartURL, startGitHubOAuth,
  };
}

export function DashboardProvider({ children }: { children: ReactNode }) {
  const value = useDashboardState();
  return (
    <DashboardContext.Provider value={value}>{children}</DashboardContext.Provider>
  );
}

export function useDashboard() {
  const ctx = useContext(DashboardContext);
  if (!ctx) throw new Error("useDashboard must be used within DashboardProvider");
  return ctx as ReturnType<typeof useDashboardState>;
}
