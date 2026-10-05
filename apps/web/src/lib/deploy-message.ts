/** Make deploy/rollout error strings readable in the UI. */
export function shortenDeployMessage(raw?: string): string | null {
  if (!raw) return null;
  const text = raw.replace(/\\u003c/g, "<").replace(/\\u003e/g, ">");
  if (/401|authorization required|baks login/i.test(text)) {
    return "Unauthorized. Sign in again with baks login.";
  }
  if (/ECONNREFUSED|connection refused/i.test(text)) {
    return "Could not reach the agent or control plane.";
  }
  if (/timeout/i.test(text)) {
    return "Timed out waiting for the deploy.";
  }
  const withoutJson = text.replace(/\s*\{[\s\S]*\}\s*$/, "").trim();
  if (withoutJson.length > 120) return `${withoutJson.slice(0, 117)}…`;
  return withoutJson || text.slice(0, 120);
}
