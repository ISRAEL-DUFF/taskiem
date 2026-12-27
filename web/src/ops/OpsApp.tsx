// The operator console (/ops, docs/operator-console.md): Taskiem's own
// operators, signed in with a passkey (or single sign-on) to a session of
// their own. Its own minimal layout over the same design tokens.

import { useCallback, useContext, useEffect, useRef, useState } from "react";
import { BrowserRouter, Navigate, NavLink, Route, Routes, useLocation, useNavigate } from "react-router-dom";
import { ApiError } from "../api";
import { Icon } from "../icons";
import { passkeysSupported } from "../passkeys";
import { ErrorBox, Field, useAction, useFocusTrap, useScrollableTables } from "../ui";
import { opsEnrol, opsGet, opsPasskeySignIn, opsPost, type OpsMe } from "./client";
import { CanContext } from "./can";
import { menuFor, opens, PAGES } from "./menu";
import { roleNames } from "./roles";
import { Toaster } from "../toast";
import { brandFile } from "../brand";

export function OpsApp() {
  return (
    <BrowserRouter>
      <OpsShell />
      <Toaster />
    </BrowserRouter>
  );
}

function OpsShell() {
  const loc = useLocation();
  const [me, setMe] = useState<OpsMe | null | undefined>(undefined);
  const refresh = useCallback(async () => {
    try {
      setMe(await opsGet<OpsMe>("/me"));
    } catch (e) {
      if (e instanceof ApiError && (e.status === 401 || e.status === 404)) setMe(null);
      else throw e;
    }
  }, []);
  // Again with each page: a role changed since, or an account turned off,
  // shows with the next click.
  useEffect(() => {
    refresh().catch(() => undefined);
  }, [refresh, loc.pathname]);
  useEffect(() => {
    const onOut = () => setMe(null);
    window.addEventListener("taskiem:ops-unauthorised", onOut);
    return () => window.removeEventListener("taskiem:ops-unauthorised", onOut);
  }, []);

  if (loc.pathname === "/ops/enrol") return <Enrol onDone={refresh} />;
  if (me === undefined) return <div className="empty">Loading…</div>;
  if (me === null) {
    return loc.pathname === "/ops/login" ? <OpsLogin onDone={refresh} /> : <Navigate to="/ops/login" replace />;
  }
  if (loc.pathname === "/ops/login") return <Navigate to="/ops" replace />;
  return <SignedIn me={me} onSignOut={() => setMe(null)} />;
}

/** A session's length as a person says it: 4 hours, 90 minutes. */
export function stay(minutes: number): string {
  const h = minutes / 60;
  return Number.isInteger(h) ? `${h} ${h === 1 ? "hour" : "hours"}` : `${minutes} minutes`;
}

function OpsLogin({ onDone }: { onDone: () => Promise<void> }) {
  const act = useAction();
  const [config, setConfig] = useState<{ passkeys: boolean; sso: boolean; sso_name?: string; session_minutes: number } | null>(null);
  const ssoError = new URLSearchParams(window.location.search).get("sso_error");
  useEffect(() => {
    opsGet<{ passkeys: boolean; sso: boolean; sso_name?: string; session_minutes: number }>("/auth/config").then(setConfig, () => setConfig(null));
  }, []);
  return (
    <div className="login card">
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
          <button style={{ width: "100%" }} onClick={() => window.location.assign("/v1/ops/auth/sso/start")}>
            Continue with {config.sso_name || "single sign-on"}
          </button>
        </p>
      )}
      {config && (
        <p className="hint">You stay signed in for {stay(config.session_minutes)}. Every change asks for your passkey again.</p>
      )}
    </div>
  );
}

/** Enrolment from the one-time link `taskiem operators add|enrol` prints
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
    <div className="login card">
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
    </div>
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
          {menu.map((g) => (
            <div key={g.group} role="group" aria-label={g.group} style={{ display: "contents" }}>
              <div className="section" aria-hidden="true">
                {g.group}
              </div>
              {g.pages.map((p) => (
                <NavLink key={p.path} to={p.path}>
                  <Icon name={p.menu?.icon ?? ""} />
                  {p.menu?.label}
                </NavLink>
              ))}
            </div>
          ))}
          <div className="spacer" />
          <div className="who">
            <span className="avatar" aria-hidden="true">
              {who.slice(0, 2)}
            </span>
            <div>
              <span style={{ color: "var(--text)", fontWeight: 500, overflowWrap: "anywhere" }}>{who}</span>
              <div>{[roleNames(me.operator.roles), me.reviewer ? "Connector reviewer" : ""].filter(Boolean).join(", ")}</div>
              <div>Signed in until {new Date(me.operator.expires_at).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}</div>
            </div>
          </div>
          <button className="signout" onClick={() => void signOut()}>
            Sign out
          </button>
        </nav>
        <main id="main" className="main" ref={mainRef} tabIndex={-1} inert={drawer || undefined}>
          <Routes>
            {PAGES.map((p) => (
              <Route key={p.path} path={p.path} element={opens(me.can, p) ? p.element(me) : <Closed />} />
            ))}
            <Route path="*" element={start} />
          </Routes>
        </main>
      </div>
    </CanContext.Provider>
  );
}

/** A page the person's role does not include, or a role with no page yet. */
function Closed() {
  const some = menuFor(useContext(CanContext)).length > 0;
  return (
    <>
      <h1>{some ? "Not in your role" : "Nothing to open yet"}</h1>
      <p className="hint">
        {some
          ? "Your role does not include this page. An Owner can change your role."
          : "Your role is for totals, and those are not here yet. An Owner can give you another role."}
      </p>
    </>
  );
}
