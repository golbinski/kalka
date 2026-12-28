import { useEffect, useState } from "react";
import { act } from "./actions";
import { api, guideURL, type Agents, type AgentTool } from "./api";

const STATE: Record<AgentTool["state"], string> = {
  "not-found": "Not found on this computer",
  "not-connected": "Not connected",
  connected: "Connected",
  unknown: "Did not answer",
};

// AgentsSection is Settings, Agents (docs/agents.md): the tools that read
// kalka's agent guide, the check after each edit, and the guide to take
// elsewhere.
export function AgentsSection({ tick }: { tick: number }) {
  const [a, setA] = useState<Agents | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  // The tool whose commands are shown before they run.
  const [asking, setAsking] = useState("");
  const [copied, setCopied] = useState("");
  useEffect(() => {
    api.agents().then(setA, (e: Error) => setErr(e.message));
  }, [tick]);
  const run = async (what: Promise<Agents>) => {
    setBusy(true);
    setErr("");
    try {
      setA(await what);
    } catch (e) {
      setErr((e as Error).message);
      api.agents().then(setA, () => {});
    }
    setAsking("");
    setBusy(false);
  };
  const connected = a?.tools.some((t) => t.state === "connected") ?? false;
  return (
    <>
      <p className="small">
        Connect a tool, and its agents know how to write, check and review
        kalka plans. An update of kalka updates what they know. Open sessions
        follow after a restart.
      </p>
      {err && <pre className="error-box agents-error">{err}</pre>}
      {!a && !err && <p className="muted small">Asking the tools…</p>}
      {a && (
        <>
          {a.tools.map((t) => (
            <section key={t.id} className="agent-tool" data-setting={t.name} aria-label={t.name}>
              <div className="row center">
                <b>{t.name}</b>
                <span className="muted small">
                  {STATE[t.state]}
                  {t.problem && `: ${t.problem}`}
                </span>
                {t.state === "connected" || t.state === "unknown" ? (
                  <button type="button" {...act("agents.disconnect")} disabled={busy} onClick={() => run(api.disconnectAgent(t.id))}>
                    Disconnect
                  </button>
                ) : (
                  t.state === "not-connected" &&
                  asking !== t.id && (
                    <button type="button" disabled={busy} onClick={() => setAsking(t.id)}>
                      Connect
                    </button>
                  )
                )}
              </div>
              {asking === t.id && (
                <div className="agent-ask">
                  <p className="small">kalka writes {a.folder} and runs:</p>
                  <pre>{t.connect.join("\n")}</pre>
                  <div className="row">
                    <button type="button" className="primary" {...act("agents.connect")} disabled={busy} onClick={() => run(api.connectAgent(t.id))}>
                      {busy ? "Connecting…" : "Connect"}
                    </button>
                    <button type="button" disabled={busy} onClick={() => setAsking("")}>
                      Cancel
                    </button>
                  </div>
                </div>
              )}
            </section>
          ))}
          {a.problem && (
            <p className="small warn-text">
              {a.problem.replaceAll("`", "")}. To fix it, {a.fix?.replaceAll("`", "")}.
            </p>
          )}
          <label className="setting" data-setting="Check files after each edit">
            <input
              type="checkbox"
              checked={a.check_after_edit}
              {...act("agents.check")}
              disabled={busy || (!connected && !a.check_after_edit)}
              onChange={(e) => run(api.checkAfterEdit(e.target.checked))}
            />
            <span>
              <b>Check files after each edit</b>
              <span className="muted small">
                When an agent saves a kalka file, it is told the errors at once.
                {!connected && " Connect a tool first."}
              </span>
            </span>
          </label>
        </>
      )}
      <p className="small" data-setting="Agent guide">
        For agents elsewhere, the agent guide as a file:{" "}
        <a href={guideURL} download {...act("agents.guide")}>
          Save a copy
        </a>
        {" · "}
        <button
          type="button"
          className="link"
          onClick={() =>
            api
              .agentGuide()
              .then((t) => navigator.clipboard?.writeText(t))
              .then(
                () => setCopied("Copied."),
                () => setCopied("Could not copy; use kalka agents guide."),
              )
          }
        >
          Copy
        </button>{" "}
        <span className="muted">{copied}</span>
      </p>
    </>
  );
}
