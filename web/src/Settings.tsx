import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { act } from "./actions";
import { ApiError, api, type About, type DoctorReport, type Settings, type Status, type Summary, type UpdateStatus } from "./api";
import { localTime, plural, settingsHref, settingsSections, type SettingsSection } from "./util";
import { OpenFolder } from "./Views";
import { inDesktopWindow } from "./shell";
import { PluginsSection } from "./Plugins";
import { AgentsSection } from "./Agents";
import { Modal } from "./Modal";
import { Unreachable } from "./Sync";
import { useWide } from "./Tree";
import { Arrived } from "./Updating";

const SECTIONS: Record<SettingsSection, string> = { general: "General", sync: "Team sync", storage: "Storage", plugins: "Plugins", agents: "Agents" };

// Hit is a setting the search found.
interface Hit {
  section: SettingsSection;
  name: string;
}

// Row is one setting: its name, one sentence, its control, and behind More
// what only a special case needs. The search finds it by data-setting.
function Row({ name, says, more, children }: { name: string; says?: ReactNode; more?: ReactNode; children?: ReactNode }) {
  return (
    <div className="set-row" data-setting={name}>
      <div className="set-text">
        <b>{name}</b>
        {says && <div className="muted small">{says}</div>}
        {more && <More>{more}</More>}
      </div>
      {children && <div className="set-control">{children}</div>}
    </div>
  );
}

function More({ children }: { children: ReactNode }) {
  return (
    <details className="small set-more">
      <summary>More</summary>
      <div className="muted">{children}</div>
    </details>
  );
}

// Switch is a setting that is on or off.
function Switch({
  name,
  says,
  more,
  checked,
  disabled,
  action = act("settings.save"),
  onChange,
}: {
  name: string;
  says: ReactNode;
  more?: ReactNode;
  checked: boolean;
  disabled: boolean;
  action?: ReturnType<typeof act>;
  onChange: (on: boolean) => void;
}) {
  return (
    <div className="set-row" data-setting={name}>
      <div className="set-text">
        <label className="setting">
          <input type="checkbox" checked={checked} {...action} disabled={disabled} onChange={(e) => onChange(e.target.checked)} />
          <span>
            <b>{name}</b>
            <span className="muted small">{says}</span>
          </span>
        </label>
        {more && <More>{more}</More>}
      </div>
    </div>
  );
}

// search finds the settings whose name and text have every word that was
// typed. It reads the page itself, so it knows every setting there is.
function search(root: HTMLElement, text: string): Hit[] {
  const words = text.toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return [];
  return [...root.querySelectorAll<HTMLElement>("[data-setting]")].flatMap((el) => {
    const name = el.dataset.setting!;
    const all = (name + "\n" + el.textContent).toLowerCase();
    const section = el.closest<HTMLElement>("[data-section]")!.dataset.section as SettingsSection;
    return words.every((w) => all.includes(w)) ? [{ section, name }] : [];
  });
}

const typing = (el: Element | null) => !!el?.closest("textarea, select, input:not([type=checkbox]):not([type=radio])");

// SettingsPage is the Settings view (spec 11.1, 22.2): a menu of sections,
// and one of them. The daemon keeps the values in state.yaml; start at login
// is the system's own entry. back is the address that was open before.
export function SettingsPage({ tick, status, section, back, update: told }: { tick: number; status: Status; section?: SettingsSection; back: string; update?: UpdateStatus | null }) {
  const [s, setS] = useState<Settings | null>(null);
  const [sum, setSum] = useState<Summary | null>(null);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [about, setAbout] = useState<About | null>(null);
  const [update, setUpdate] = useState<UpdateStatus | null>(null);
  // What the daemon tells while it downloads.
  useEffect(() => void (told && setUpdate(told)), [told]);
  const [failing, setFailing] = useState<ReadonlySet<string>>(new Set());
  // A change the daemon wants confirmed, with its sentence.
  const [confirm, setConfirm] = useState<{ patch: Settings; text: string } | null>(null);
  const load = useCallback(() => {
    api.settings().then(setS, (e: Error) => setErr(e.message));
    api.summary().then(setSum, () => {});
    api.about().then(setAbout, () => {});
    api.update().then(setUpdate, () => {});
  }, []);
  useEffect(() => {
    load();
  }, [load, tick]);
  // A control is off while its change is on its way; then it has the focus
  // back, for whoever uses the keyboard.
  const used = useRef<HTMLElement | null>(null);
  useEffect(() => {
    if (busy || !used.current) return;
    if (document.activeElement === document.body) used.current.focus({ preventScroll: true });
    used.current = null;
  }, [busy]);
  const change = async (patch: Settings) => {
    used.current = document.activeElement as HTMLElement | null;
    setBusy(true);
    setErr("");
    try {
      setS(await api.applySettings(patch));
      api.summary().then(setSum, () => {});
      setConfirm(null);
    } catch (e) {
      if (e instanceof ApiError && e.kind === "needs-yes" && !patch.yes) setConfirm({ patch, text: e.message });
      else {
        setConfirm(null);
        setErr((e as Error).message);
      }
    }
    setBusy(false);
  };
  const onFailing = useCallback(
    (scheme: string, failed: boolean) =>
      setFailing((l) => {
        if (l.has(scheme) === failed) return l;
        const next = new Set(l);
        if (failed) next.add(scheme);
        else next.delete(scheme);
        return next;
      }),
    [],
  );

  // The sections: one is shown, and the search reads them all.
  const wide = useWide();
  const shown = section ?? (wide ? "general" : undefined);
  const page = useRef<HTMLDivElement>(null);
  const body = useRef<HTMLDivElement>(null);
  const [text, setText] = useState("");
  const [hits, setHits] = useState<Hit[]>([]);
  useEffect(() => {
    const el = body.current;
    if (!el || !text.trim()) return setHits([]);
    const look = () => setHits(search(el, text));
    look();
    // What a plugin or a tool says comes later.
    const o = new MutationObserver(look);
    o.observe(el, { childList: true, subtree: true, characterData: true });
    return () => o.disconnect();
  }, [text]);

  // A hit that was chosen: brought into sight, marked for a moment, and its
  // control has the focus.
  const [target, setTarget] = useState<Hit | null>(null);
  useEffect(() => {
    if (!target || shown !== target.section) return;
    const el = [...(body.current?.querySelectorAll<HTMLElement>("[data-setting]") ?? [])].find((x) => x.dataset.setting === target.name && x.closest(`[data-section="${target.section}"]`));
    setTarget(null);
    if (!el) return;
    const words = text.toLowerCase().split(/\s+/).filter(Boolean);
    el.querySelectorAll<HTMLDetailsElement>("details.set-more").forEach((d) => {
      const more = d.textContent!.toLowerCase();
      if (words.some((w) => more.includes(w) && !target.name.toLowerCase().includes(w))) d.open = true;
    });
    el.scrollIntoView?.({ block: "center" });
    el.querySelector<HTMLElement>("input:enabled, select:enabled, button:enabled, a[href], summary")?.focus({ preventScroll: true });
    el.classList.add("found");
    setTimeout(() => el.classList.remove("found"), 2000);
  }, [target, shown, text]);

  // Escape goes back when no field and no dialog has the focus.
  useEffect(() => {
    const on = (e: KeyboardEvent) => {
      const at = document.activeElement;
      if (e.key !== "Escape" || e.defaultPrevented || typing(at) || document.querySelector("dialog[open]")) return;
      if (at && at !== document.body && !page.current?.contains(at)) return;
      location.hash = back;
    };
    document.addEventListener("keydown", on);
    return () => document.removeEventListener("keydown", on);
  }, [back]);

  const down = !status.online && !status.paused && !!status.error;
  const needs: Partial<Record<SettingsSection, string>> = {
    general: update?.state === "ready" ? "an update is ready" : undefined,
    sync: down ? "the server cannot be reached" : undefined,
    plugins: failing.size > 0 ? "a plugin has a problem" : undefined,
  };
  const link = (x: SettingsSection) => (
    <a key={x} href={settingsHref(x)} aria-current={shown === x ? "page" : undefined}>
      {SECTIONS[x]}
      {needs[x] && (
        <span className="set-dot">
          <span className="sr-only">: {needs[x]}</span>
        </span>
      )}
    </a>
  );
  const searching = text.trim() !== "";
  const part = (x: SettingsSection, children: ReactNode) => (
    <section data-section={x} hidden={shown !== x} aria-labelledby={"set-" + x}>
      <h2 id={"set-" + x}>{SECTIONS[x]}</h2>
      {children}
    </section>
  );
  return (
    <div className={"settings-page" + (wide ? "" : " narrow")} ref={page}>
      <div className="set-menu" hidden={!wide && !!shown}>
        <div className="row center">
          <h1 className="grow">Settings</h1>
          {!wide && <Close back={back} />}
        </div>
        <input
          type="search"
          value={text}
          placeholder="Find a setting"
          aria-label="Find a setting"
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            if (e.key !== "Escape") return;
            e.preventDefault();
            setText("");
          }}
        />
        <nav aria-label="Sections of Settings" hidden={searching}>
          {settingsSections.map(link)}
        </nav>
        {searching && (
          <div className="set-hits" role="region" aria-label="Settings found">
            {settingsSections
              .filter((x) => hits.some((h) => h.section === x))
              .map((x) => (
                <div key={x}>
                  <div className="muted small">{SECTIONS[x]}</div>
                  {hits
                    .filter((h) => h.section === x)
                    .map((h) => (
                      <a key={h.name} href={settingsHref(x)} onClick={() => setTarget({ ...h })}>
                        {h.name}
                      </a>
                    ))}
                </div>
              ))}
            <p className={"small muted" + (hits.length > 0 ? " sr-only" : "")} role="status">
              {hits.length > 0 ? plural(hits.length, "setting") : "No setting has this in its name or its text."}
            </p>
          </div>
        )}
      </div>
      <div className="set-body" ref={body} hidden={!shown}>
        <div className="row center set-top">
          {!wide && <a href={settingsHref()}>Back to Settings</a>}
          <span className="grow" />
          <Close back={back} />
        </div>
        {err && <div className="error-box">{err}</div>}
        {!s ? (
          !err && <p className="muted">Loading…</p>
        ) : (
          <>
            {part(
              "general",
              <>
                <Row name="Email" says={<>How teammates find you. It is changed with <code>kalka setup</code>, and then they have to invite you again.</>}>
                  <span className="small">{status.email}</span>
                </Row>
                <Row name="Folder" says={<>Where your blueprints are. It is changed with <code>kalka setup</code>.</>}>
                  <span className="small set-path">{status.folder}</span> <OpenFolder />
                </Row>
                <div className="set-row" data-setting="Check setup">
                  <CheckSetup />
                </div>
                <Switch
                  name="Notifications"
                  says="New comments on your blueprints, joins, newer domain versions."
                  checked={!!s.notifications}
                  disabled={busy}
                  onChange={(on) => change({ notifications: on })}
                />
                <Switch
                  name="Start at login"
                  says={
                    <>
                      {s.start_at_login_available
                        ? "kalka syncs only while teammates are online at the same time, so it runs in the background from login."
                        : "This kalka cannot change its login entry; use kalka autostart on in a terminal."}
                      {s.start_at_login_error && <> ({s.start_at_login_error})</>}
                    </>
                  }
                  action={act("settings.autostart")}
                  checked={!!s.start_at_login}
                  disabled={busy || !s.start_at_login_available}
                  onChange={(on) => change({ start_at_login: on })}
                />
                {inDesktopWindow() && (
                  <Switch
                    name="Keep running when the window is closed"
                    says="Closing this window hides it, and kalka keeps syncing. Off, closing it quits kalka."
                    checked={!!s.keep_running_on_close}
                    disabled={busy}
                    onChange={(on) => change({ keep_running_on_close: on })}
                  />
                )}
                <Updates s={s} u={update} setU={setUpdate} busy={busy} change={change} />
                {about && (
                  <Row
                    name="Version"
                    says={"kalka " + about.version}
                    more={
                      <>
                        Wire protocol {about.wire_protocol} · plugin protocol {about.plugin_protocol}
                        {status.fingerprint && <> · your key {status.fingerprint}</>}
                      </>
                    }
                  />
                )}
              </>,
            )}
            {part(
              "sync",
              <>
                <div className="set-row">
                  <SyncState sum={sum} status={status} down={down} />
                </div>
                <Switch
                  name="Pause sync"
                  says="kalka goes offline: no syncs and no joins."
                  more="Your own comments, seeds and releases are kept and sent after you resume. The pause lasts across restarts."
                  action={act("sync.pause")}
                  checked={!!s.paused}
                  disabled={busy}
                  onChange={(on) => change({ paused: on })}
                />
                <div className="set-row" data-setting="Server">
                  <div className="set-text">
                    <b>Server</b>
                    <div className="muted small">Introduces your team&apos;s computers to each other. The whole team uses the same one.</div>
                    <div className="small">
                      {status.rendezvous === "peerjs-cloud" ? "The public demo server" : status.rendezvous}
                      <ChangeServer current={status.rendezvous} />
                    </div>
                  </div>
                </div>
              </>,
            )}
            {part(
              "storage",
              <>
                <KeepCopies value={s.keep_copies ?? "30"} busy={busy} onChange={(v) => change({ keep_copies: v })} />
                <Switch
                  name="Keep released versions in one archive per document"
                  says="kalka keeps every released version of your teams' documents on this computer, in one zip file per document."
                  more="They are in .kalka/snapshots, a hidden folder in the team's. Off, each version is a plain file. kalka reads both."
                  checked={s.snapshot_zip !== false}
                  disabled={busy}
                  onChange={(on) => change({ snapshot_zip: on })}
                />
              </>,
            )}
          </>
        )}
        {part(
          "plugins",
          <>
            {s && (
              <Switch
                name="Mark my plans as implemented when their ticket is done"
                says="Off, kalka asks you when the ticket of a plan you own is closed."
                more="kalka asks your trackers once an hour, with your credentials. It marks an approved plan only when the tracker says that the work is done, tells you, and you can undo it. For any other closed ticket it asks. You can choose otherwise for one plan, in its menu. The setting stays on this computer."
                checked={!!s.mark_when_done}
                disabled={busy}
                onChange={(on) => change({ mark_when_done: on })}
              />
            )}
            <PluginsSection tick={tick} onFailing={onFailing} />
          </>,
        )}
        {part("agents", <AgentsSection tick={tick} />)}
      </div>
      {confirm && (
        <Modal title="Remove copies?" busy={busy} onClose={() => setConfirm(null)}>
          <p>{confirm.text}.</p>
          <div className="row end">
            <button type="button" onClick={() => setConfirm(null)}>
              Cancel
            </button>
            <button type="button" className="danger" {...act("settings.save")} disabled={busy} onClick={() => change({ ...confirm.patch, yes: true })}>
              Remove them
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}

function Close({ back }: { back: string }) {
  return (
    <a className="set-close" href={back} aria-label="Close Settings" title="Close Settings">
      ×
    </a>
  );
}

// SyncState says how the sync is, in one sentence and what it counts.
function SyncState({ sum, status, down }: { sum: Summary | null; status: Status; down: boolean }) {
  return (
    <div className="set-text">
      {down ? (
        <Unreachable server={status.rendezvous} error={status.error} />
      ) : (
        <p>{status.paused ? "Paused: nothing is sent or received until you resume." : status.online ? "Online." : "Connecting to the server…"}</p>
      )}
      {sum && (
        <p className="muted small">
          {sum.peers_online} of {sum.peers_known} members reachable · last sync {sum.last_sync ? localTime(sum.last_sync) : "none since start"}
          {sum.waiting.total > 0 && <> · {sum.waiting.total} waiting for you</>}
          {sum.pushes > 0 && <> · {plural(sum.pushes, "team push", "team pushes")} queued</>}
        </p>
      )}
    </div>
  );
}

const KEEP = ["7", "30", "90", "365", "forever", "off"];

// KeepCopies is how long copies and the Trash are kept (spec 14.2).
function KeepCopies({ value, busy, onChange }: { value: string; busy: boolean; onChange: (v: string) => void }) {
  const options = KEEP.includes(value) ? KEEP : [value, ...KEEP];
  return (
    <Row name="Keep copies for" says="Earlier copies and the Trash are on this computer only.">
      <select value={value} aria-label="Keep copies for" {...act("settings.save")} disabled={busy} onChange={(e) => onChange(e.target.value)}>
        {options.map((v) => (
          <option key={v} value={v}>
            {v === "forever" || v === "off" ? v : `${v} days`}
          </option>
        ))}
      </select>
    </Row>
  );
}

// ChangeServer switches the rendezvous server while kalka runs (spec 11.1).
// A server that does not answer is refused until the person insists.
function ChangeServer({ current }: { current: string }) {
  const [open, setOpen] = useState(false);
  const [cloud, setCloud] = useState(current === "peerjs-cloud");
  const [url, setUrl] = useState(current === "peerjs-cloud" ? "" : current);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const [silent, setSilent] = useState(false);
  const value = cloud ? "peerjs-cloud" : url.trim();
  const apply = async (force: boolean) => {
    setBusy(true);
    setErr("");
    setSilent(false);
    try {
      await api.setRendezvous(value, force);
      setOpen(false);
    } catch (e) {
      setErr((e as Error).message);
      setSilent(e instanceof ApiError && e.kind === "rendezvous-silent");
    }
    setBusy(false);
  };
  if (!open) {
    return (
      <>
        {" "}
        <button type="button" {...act("settings.server")} onClick={() => setOpen(true)}>
          Change…
        </button>
      </>
    );
  }
  return (
    <div className="check-setup">
      <label className="setting">
        <input type="radio" name="server" checked={cloud} onChange={() => setCloud(true)} />
        <span>
          <b>The public demo server (peerjs-cloud)</b>
        </span>
      </label>
      <label className="setting">
        <input type="radio" name="server" checked={!cloud} onChange={() => setCloud(false)} />
        <span>
          <b>A kalka server</b>
          <input
            type="text"
            value={url}
            placeholder="wss://kalka.example.org"
            disabled={cloud}
            onChange={(e) => setUrl(e.target.value)}
          />
        </span>
      </label>
      <ul className="small">
        <li>
          Teammates reach you only when they use the same server, so the team
          moves together: each member changes it here.
        </li>
        <li>
          Invites you created that are still open name the old server and stop
          working; create new ones.
        </li>
        <li>
          A join still waiting for someone on the old server will not complete
          until they move too.
        </li>
      </ul>
      {err && <div className="error-box">{err}</div>}
      <div className="row center">
        <button type="button" disabled={busy || !value} onClick={() => apply(false)}>
          {busy ? "Switching…" : "Switch server"}
        </button>
        {silent && (
          <button type="button" disabled={busy} onClick={() => apply(true)}>
            Switch anyway
          </button>
        )}
        <button type="button" disabled={busy} onClick={() => setOpen(false)}>
          Cancel
        </button>
      </div>
    </div>
  );
}

const STATE: Record<string, string> = { ok: "ok", warn: "check", fail: "problem", skip: "not checked" };

// CheckSetup runs kalka doctor's checks (spec 12.5) and lists them, each
// with what to do about it.
function CheckSetup() {
  const [r, setR] = useState<DoctorReport | null>(null);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const run = async () => {
    setBusy(true);
    setErr("");
    try {
      setR(await api.doctor());
    } catch (e) {
      setErr((e as Error).message);
    }
    setBusy(false);
  };
  const bad = r ? r.summary.warn + r.summary.fail : 0;
  return (
    <div className="check-setup">
      <div className="row center">
        <button type="button" onClick={run} disabled={busy}>
          {busy ? "Checking…" : r ? "Check again" : "Check setup"}
        </button>
        <span className="muted small">
          {r
            ? bad
              ? `${bad} to look at, as kalka doctor reports them`
              : "Everything works."
            : "The key, the daemon, the server, the clock, the folder and links, as kalka doctor checks them."}
        </span>
      </div>
      {err && <div className="error-box">{err}</div>}
      {r && (
        <ul className="plain doctor-list">
          {r.results.map((x) => (
            <li key={x.check} className={"doctor-" + x.state}>
              <span className="doctor-state">{STATE[x.state] ?? x.state}</span>{" "}
              <span className="mono small muted">{x.check}</span> {x.detail}
              {x.fix && <div className="small doctor-fix">{x.fix}</div>}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

// Updates is the update check and install (spec 24): the checkbox
// picks whether a compatible update downloads on its own; nothing restarts
// without a click.
function Updates({ s, u, setU, busy, change }: { s: Settings; u: UpdateStatus | null; setU: (u: UpdateStatus) => void; busy: boolean; change: (p: Settings) => void }) {
  const [working, setWorking] = useState(false);
  const [err, setErr] = useState("");
  const run = async (f: () => Promise<unknown>) => {
    setWorking(true);
    setErr("");
    try {
      await f();
    } catch (e) {
      setErr((e as Error).message);
    }
    api.update().then(setU, () => {});
    setWorking(false);
  };
  if (!u) return null;
  const notes = u.notes_url && (
    <>
      {" "}
      <a href={u.notes_url} target="_blank" rel="noopener noreferrer">
        Release notes
      </a>
    </>
  );
  let line: React.ReactNode;
  if (!u.checks) line = "This is a development build; it does not check for updates.";
  else if (u.state === "ready") line = <>kalka {u.latest} is ready.{notes}</>;
  else if (u.state === "downloading") line = <>Downloading kalka {u.latest}… <Arrived u={u} /></>;
  else if (u.state === "available")
    line = (
      <>
        kalka {u.latest} is available.{notes}
        {!u.can_install && " This installation does not update itself; download it from the release page."}
      </>
    );
  else if (u.state === "error") line = <>The last check failed: {u.error}</>;
  else line = <>kalka {u.current} is up to date.</>;
  return (
    <div className="set-update">
      <Switch
        name="Install updates automatically"
        says="An update that is compatible is downloaded and verified in the background; kalka restarts only when you click Restart to update."
        more="Compatible is the same major version, before 1.0 the same minor version. For any other, and with this off, kalka shows that there is an update and downloads it when you ask."
        checked={!!s.auto_update}
        disabled={busy}
        onChange={(on) => change({ auto_update: on })}
      />
      <p className="small">{line}</p>
      {err && <div className="error-box">{err}</div>}
      <p className="row center">
        {u.can_install && (u.state === "ready" || u.state === "available") && (
          <button
            type="button"
            {...act("update.install")}
            disabled={working}
            onClick={() => run(() => api.installUpdate())}
          >
            {u.state === "ready" ? "Restart to update" : "Download and restart"}
          </button>
        )}
        {u.checks && (
          <button type="button" disabled={working || u.state === "downloading"} onClick={() => run(() => api.checkUpdate())}>
            Check for updates
          </button>
        )}
        {u.checks && u.checked_at && <span className="muted small">Last checked {localTime(u.checked_at)}</span>}
      </p>
    </div>
  );
}
