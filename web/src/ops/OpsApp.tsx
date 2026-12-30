// The operator console (/ops, docs/operator-console.md): Taskiem's own
// operators, signed in with a passkey (or single sign-on) to a session of
// their own. Its own minimal layout over the same design tokens.

import { useCallback, useEffect, useRef, useState } from "react";
import { BrowserRouter, Link, Navigate, Route, Routes, useLocation, useNavigate } from "react-router-dom";
import { ApiError } from "../api";
import { Icon } from "../icons";
import { passkeysSupported } from "../passkeys";
import { ErrorBox, Field, useAction, useFocusTrap, useScrollableTables } from "../ui";
import { opsEnrol, opsGet, opsPasskeySignIn, opsPost, type OpsMe } from "./client";
import { AloneContext, CanContext } from "./can";
import { LockScreen, useIdleLock } from "./Lock";
import { landing, menuFor, opens, PAGES } from "./menu";
import { roleNames } from "./roles";
import { Toaster } from "../toast";
import { brandFile } from "../brand";
import { Jump } from "./Jump";
import { OpsMenu } from "./OpsMenu";
import "@fontsource-variable/inter-tight";
import "./ops.css";

/** The page to open once single sign-on, which leaves the console, is back. */
const AFTER_SSO = "taskiem-ops-after-sso";

export function OpsApp() {
  return (
    <BrowserRouter>
      <div className="ops-ui">
        <OpsShell />
      </div>
      <Toaster />
    </BrowserRouter>
  );
}

function OpsShell() {
  const loc = useLocation();
  const navigate = useNavigate();
  const from: unknown = (loc.state as { from?: unknown } | null)?.from;
  const [me, setMe] = useState<OpsMe | null | undefined>(undefined);
  const [failed, setFailed] = useState<unknown>();
  const refresh = useCallback(async () => {
    try {
      setMe(await opsGet<OpsMe>("/me"));
      setFailed(undefined);
    } catch (e) {
      if (e instanceof ApiError && (e.status === 401 || e.status === 404)) setMe(null);
      else throw e;
    }
  }, []);
  // Again with each page: a role changed since, or an account turned off,
  // shows with the next click.
  useEffect(() => {
    refresh().catch(setFailed);
  }, [refresh, loc.pathname]);
  useEffect(() => {
    const next = sessionStorage.getItem(AFTER_SSO);
    if (!me || !next) return;
    sessionStorage.removeItem(AFTER_SSO);
    if (loc.pathname === "/ops") void navigate(landing(next, me.can), { replace: true });
  }, [me, loc.pathname, navigate]);
  useEffect(() => {
    const onOut = () => setMe(null);
    window.addEventListener("taskiem:ops-unauthorised", onOut);
    return () => window.removeEventListener("taskiem:ops-unauthorised", onOut);
  }, []);

  // Locked: null when open, else who is signed in ("" when that is not known).
  const [locked, setLocked] = useState<string | null>(null);
  useEffect(() => {
    const onLock = (e: Event) => setLocked((was) => (e as CustomEvent<string>).detail || was || "");
    const onOpen = () => setLocked(null);
    window.addEventListener("taskiem:ops-locked", onLock);
    window.addEventListener("taskiem:ops-unlocked", onOpen);
    return () => {
      window.removeEventListener("taskiem:ops-locked", onLock);
      window.removeEventListener("taskiem:ops-unlocked", onOpen);
    };
  }, []);
  useIdleLock(me?.lock_minutes ?? 30, !!me && locked === null);

  if (loc.pathname === "/ops/enrol") return <Enrol onDone={refresh} />;
  if (loc.pathname === "/ops/recover") return <Recover />;
  const lock = locked !== null && <LockScreen email={locked || me?.operator.email || ""} onSignOut={() => setMe(null)} />;
  if (lock && !me) return lock;
  if (me === undefined && failed) {
    return (
      <main className="login card">
        <h1>The console did not open</h1>
        <ErrorBox error={failed} />
        <button className="primary" onClick={() => (setFailed(undefined), void refresh().catch(setFailed))}>
          Try again
        </button>
      </main>
    );
  }
  if (me === undefined) return <div className="empty">Loading…</div>;
  if (me === null) {
    return loc.pathname === "/ops/login" ? <OpsLogin onDone={refresh} from={from} /> : <Navigate to="/ops/login" replace state={{ from: loc.pathname + loc.search }} />;
  }
  if (loc.pathname === "/ops/login") return <Navigate to={landing(from, me.can)} replace />;
  // What was open stays as it was, out of sight, until the passkey is proved.
  return (
    <>
      {lock}
      <div style={{ display: lock ? "none" : "contents" }}>
        <SignedIn me={me} onSignOut={() => setMe(null)} />
      </div>
    </>
  );
}

/** A session's length as a person says it: 4 hours, 90 minutes. */
export function stay(minutes: number): string {
  const h = minutes / 60;
  return Number.isInteger(h) ? `${h} ${h === 1 ? "hour" : "hours"}` : `${minutes} minutes`;
}

function OpsLogin({ onDone, from }: { onDone: () => Promise<void>; from: unknown }) {
  const act = useAction();
  const [config, setConfig] = useState<{ passkeys: boolean; sso: boolean; sso_name?: string; session_minutes: number } | null>(null);
  const ssoError = new URLSearchParams(window.location.search).get("sso_error");
  useEffect(() => {
    opsGet<{ passkeys: boolean; sso: boolean; sso_name?: string; session_minutes: number }>("/auth/config").then(setConfig, () => setConfig(null));
  }, []);
  return (
    <main className="login card">
      <h1>Taskiem operator console</h1>
      <p className="hint">For Taskiem's own operators. Organisations sign in at <a href="/login">/login</a>.</p>
      {ssoError && <div className="error">{ssoError}</div>}
      <ErrorBox error={act.error} />
      {passkeysSupported() && (
        <button
          className="primary"
          style={{ width: "100%" }}
          disabled={act.busy}
          onClick={() =>
            void act.run(async () => {
              await opsPasskeySignIn();
              await onDone();
            }, false)
          }
        >
          Sign in with your passkey
        </button>
      )}
      {config?.sso && (
        <p>
          <button style={{ width: "100%" }} onClick={() => {
              if (typeof from === "string") sessionStorage.setItem(AFTER_SSO, from);
              window.location.assign("/v1/ops/auth/sso/start");
            }}>
            Continue with {config.sso_name || "single sign-on"}
          </button>
        </p>
      )}
      {config && (
        <p className="hint">You stay signed in for {stay(config.session_minutes)}. Every change asks for your passkey again.</p>
      )}
      <p className="hint">
        Lost your passkey? Ask an Owner to replace it, or <Link to="/ops/recover">use a recovery code</Link> if you are one.
      </p>
    </main>
  );
}

/** An Owner's way back when every passkey is lost: a code, for a new one. */
function Recover() {
  const navigate = useNavigate();
  const [f, setF] = useState({ email: "", code: "" });
  const act = useAction();
  return (
    <main className="login card">
      <h1>Use a recovery code</h1>
      <p>Owners make these codes on Your account. One code lets you make one new passkey, and then it is used up.</p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            const { token } = await opsPost<{ token: string }>("/auth/recover", { email: f.email.trim(), code: f.code });
            navigate(`/ops/enrol#${token}`, { replace: true });
          }, false);
        }}
      >
        <Field label="Work email">
          <input type="email" value={f.email} onChange={(e) => setF({ ...f, email: e.target.value })} maxLength={254} required autoComplete="username" />
        </Field>
        <Field label="Recovery code">
          <input value={f.code} onChange={(e) => setF({ ...f, code: e.target.value })} maxLength={40} required autoComplete="off" autoCapitalize="characters" spellCheck={false} placeholder="ABCD-EFGH-IJKL-MNOP" />
        </Field>
        <ErrorBox error={act.error} />
        <button className="primary" type="submit" disabled={act.busy || !f.email.trim() || !f.code.trim()} style={{ width: "100%" }}>
          Continue
        </button>
      </form>
      <p className="hint">
        Not an Owner? Ask one to replace your passkey. <Link to="/ops/login">Back to signing in</Link>
      </p>
    </main>
  );
}

/** Enrolment from a one-time link, or a recovery code
 * (the token is in the URL fragment, never sent to a server by itself). */
function Enrol({ onDone }: { onDone: () => Promise<void> }) {
  const navigate = useNavigate();
  const [token] = useState(() => window.location.hash.replace(/^#/, ""));
  const [name, setName] = useState("Passkey");
  const act = useAction();
  useEffect(() => {
    // Take the token out of the address bar and history.
    if (window.location.hash) window.history.replaceState(null, "", window.location.pathname);
  }, []);
  return (
    <main className="login card">
      <h1>Enrol your passkey</h1>
      <p>This link adds a passkey to your Taskiem operator account. It works once.</p>
      {!token && <div className="error">This page needs the link from your enrolment message (it ends with #…).</div>}
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            await opsEnrol(token, name);
            await onDone();
            navigate("/ops", { replace: true });
          }, false);
        }}
      >
        <Field label="Name for this passkey">
          <input value={name} onChange={(e) => setName(e.target.value)} maxLength={64} required />
        </Field>
        <ErrorBox error={act.error} />
        <button className="primary" type="submit" disabled={act.busy || !token || !passkeysSupported()} style={{ width: "100%" }}>
          Create passkey
        </button>
      </form>
    </main>
  );
}

function SignedIn({ me, onSignOut }: { me: OpsMe; onSignOut: () => void }) {
  const { pathname } = useLocation();
  // On a phone the menu is a drawer, as in the app: it closes on navigation
  // and on Escape, and keeps Tab inside while open.
  const [drawer, setDrawer] = useState(false);
  const navRef = useRef<HTMLElement>(null);
  const mainRef = useRef<HTMLElement>(null);
  useScrollableTables(mainRef);
  useFocusTrap(navRef, drawer, () => setDrawer(false));
  useEffect(() => setDrawer(false), [pathname]);
  useEffect(() => {
    const wide = window.matchMedia("(min-width: 861px)");
    const close = () => wide.matches && setDrawer(false);
    wide.addEventListener("change", close);
    return () => wide.removeEventListener("change", close);
  }, []);
  const [jump, setJump] = useState(false);
  useEffect(() => {
    const keys = (e: KeyboardEvent) => {
      if (e.key.toLowerCase() !== "k" || !(e.ctrlKey || e.metaKey) || e.shiftKey || e.altKey) return;
      if (document.querySelector('.modal, [role="dialog"]')) return; // something else asks for an answer first
      e.preventDefault();
      setDrawer(false);
      setJump(true);
    };
    window.addEventListener("keydown", keys);
    return () => window.removeEventListener("keydown", keys);
  }, []);
  const signOut = async () => {
    try {
      await opsPost("/auth/logout");
    } finally {
      onSignOut();
    }
  };
  const menu = menuFor(me.can);
  const first = menu[0]?.pages[0]?.path;
  const start = first ? <Navigate to={first} replace /> : <Closed />;
  const who = me.operator.email;
  return (
    <CanContext.Provider value={me.can}>
    <AloneContext.Provider value={me.alone}>
      <div className="shell">
        <a className="skip-link" href="#main">
          Skip to content
        </a>
        <header className="topbar" inert={drawer || undefined}>
          <button type="button" className="icon-button" aria-label="Open menu" aria-expanded={drawer} aria-controls="ops-nav" onClick={() => setDrawer(true)}>
            <Icon name="menu" />
          </button>
          <span className="brand">
            <img className="brand-mark" src={brandFile("mark.svg")} alt="" width={26} height={26} />
            <span>Operator console</span>
          </span>
          <button type="button" className="icon-button" aria-label="Jump to a page" onClick={() => setJump(true)}>
            <Icon name="search" />
          </button>
        </header>
        {drawer && <div className="nav-scrim" aria-hidden="true" onClick={() => setDrawer(false)} />}
        <nav id="ops-nav" ref={navRef} className={`nav drawer${drawer ? " open" : ""}`} aria-label="Operator console" tabIndex={-1}>
          <div className="brand">
            <img className="brand-mark" src={brandFile("mark.svg")} alt="" width={26} height={26} />
            Operator console
            <button type="button" className="nav-close" aria-label="Close menu" onClick={() => setDrawer(false)}>
              <Icon name="close" />
            </button>
          </div>
          <button type="button" className="jump-open" onClick={() => (setDrawer(false), setJump(true))}>
            <Icon name="search" />
            <span>Jump to…</span>
            <kbd aria-hidden="true">{/Mac|iPhone|iPad/.test(navigator.userAgent) ? "⌘K" : "Ctrl K"}</kbd>
          </button>
          <div className="ops-groups">
            <OpsMenu menu={menu} pathname={pathname} />
          </div>
          <div className="who">
            <span className="avatar" aria-hidden="true">
              {who.slice(0, 2)}
            </span>
            <div>
              <span style={{ color: "var(--text)", fontWeight: 500, overflowWrap: "anywhere" }}>{who}</span>
              <div>
                <Link to="/ops/account">Your account</Link>
              </div>
              <div>{[roleNames(me.operator.roles), me.reviewer ? "Connector reviewer" : ""].filter(Boolean).join(", ")}</div>
              <div>Signed in until {new Date(me.operator.expires_at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}</div>
            </div>
          </div>
          <button className="signout" onClick={() => void signOut()}>
            Sign out
          </button>
        </nav>
        {jump && <Jump can={me.can} onClose={() => setJump(false)} />}
        <main id="main" className="main" ref={mainRef} tabIndex={-1} inert={drawer || undefined}>
          <Routes>
            {PAGES.map((p) => (
              <Route key={p.path} path={p.path} element={opens(me.can, p) ? p.element(me) : <Closed />} />
            ))}
            <Route path="*" element={start} />
          </Routes>
        </main>
      </div>
    </AloneContext.Provider>
    </CanContext.Provider>
  );
}

/** A page the person's role does not include. */
function Closed() {
  return (
    <>
      <h1>Not in your role</h1>
      <p className="hint">Your role does not include this page. An Owner can change your role.</p>
    </>
  );
}
