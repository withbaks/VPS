import type { PlatformStatus } from "@/lib/api";

export type FirstRunPhase =
  | "loading"
  | "stack_down"
  | "agent_down"
  | "ready_to_deploy"
  | "wrong_team"
  | "open_url"
  | "has_apps";

export type PrimaryCta = {
  label: string;
  action: "deploy" | "copy_bootstrap" | "copy_agent" | "open_url" | "none";
  disabled?: boolean;
  href?: string;
};

export type FirstRunState = {
  phase: FirstRunPhase;
  hasApps: boolean;
  stepIndex: number; // 1-4 for checklist emphasis
  stepLabel: string;
  primaryCta: PrimaryCta;
  title: string;
  description: string;
};

const BOOTSTRAP_HINT = "make bootstrap && ./bin/baks doctor";
const AGENT_HINT =
  "./bin/baks init   # or restart the agent: go run ./cmd/agent";

export { BOOTSTRAP_HINT, AGENT_HINT };

export function deriveFirstRunState(input: {
  loadState: "loading" | "ready" | "error";
  agentConnected: boolean;
  appsCount: number;
  status: PlatformStatus | null;
  deploySuccessUrl?: string | null;
  currentTeam?: string;
}): FirstRunState {
  const { loadState, agentConnected, appsCount, status, deploySuccessUrl } =
    input;

  if (loadState === "loading") {
    return {
      phase: "loading",
      hasApps: false,
      stepIndex: 1,
      stepLabel: "Checking control plane",
      primaryCta: { label: "Please wait", action: "none", disabled: true },
      title: "Getting ready",
      description: "Checking the control plane and agent.",
    };
  }

  if (loadState === "error" || !status) {
    return {
      phase: "stack_down",
      hasApps: false,
      stepIndex: 1,
      stepLabel: "Start the control plane",
      primaryCta: { label: "Copy bootstrap command", action: "copy_bootstrap" },
      title: "Control plane is offline",
      description:
        "The dashboard cannot reach the API. Start the stack on this machine, then refresh.",
    };
  }

  if (!agentConnected) {
    return {
      phase: "agent_down",
      hasApps: appsCount > 0,
      stepIndex: 2,
      stepLabel: "Connect the agent",
      primaryCta: { label: "Copy agent hint", action: "copy_agent" },
      title: "Agent not connected",
      description:
        "The control plane is up, but the agent is not connected. Deploys need the agent.",
    };
  }

  if (appsCount > 0) {
    if (deploySuccessUrl) {
      return {
        phase: "open_url",
        hasApps: true,
        stepIndex: 4,
        stepLabel: "Open your app",
        primaryCta: {
          label: "Open app URL",
          action: "open_url",
          href: deploySuccessUrl,
        },
        title: "Your app is live",
        description: "Open the HTTP URL to confirm the deploy worked.",
      };
    }
    return {
      phase: "has_apps",
      hasApps: true,
      stepIndex: 4,
      stepLabel: "Ops ready",
      primaryCta: { label: "Deploy another app", action: "deploy" },
      title: "You are set up",
      description: "Pick an app in the header to view logs, secrets, and metrics.",
    };
  }

  // Healthy, zero apps. Prefer wrong_team when we have a team context and
  // the stack is otherwise ready (same signal as today's healthyEmpty).
  const wrongTeam =
    Boolean(status) && agentConnected && Boolean(input.currentTeam);

  if (wrongTeam) {
    // Still ready_to_deploy as the primary action; wrong_team is a hint phase
    // that surfaces team-switch copy. Plan lists both; we use wrong_team when
    // healthy empty so Overview can show the team note.
    return {
      phase: "wrong_team",
      hasApps: false,
      stepIndex: 3,
      stepLabel: "Deploy a test sample",
      primaryCta: { label: "Deploy test sample", action: "deploy" },
      title: "Deploy your first app",
      description:
        "No apps on this team yet. Run a test deployment of the bundled hello sample, link GitHub for your real project, or switch team in the header if you expected existing apps.",
    };
  }

  return {
    phase: "ready_to_deploy",
    hasApps: false,
    stepIndex: 3,
    stepLabel: "Deploy a test sample",
    primaryCta: { label: "Deploy test sample", action: "deploy" },
    title: "Deploy your first app",
    description:
      "Use Deploy to ship from GitHub or a folder. Or run a test deployment of the bundled hello sample, then open the HTTP URL.",
  };
}
