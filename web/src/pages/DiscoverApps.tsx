import { useEffect, useRef, useState } from "react";
import { Link, useNavigate, useParams, useSearchParams } from "react-router-dom";
import { ApiError } from "../api";
import { Icon } from "../icons";
import { appSeesWords, appStands, findApp, type PersonApp } from "../lib/bizapps";
import { appInDiscover, appSections, findApps, type AppExample, type FoundApp, type FoundApps } from "../lib/discoverapps";
import { inTelegram } from "../lib/miniapp";
import { ErrorBox, PageHeader, Skeleton, useAction, useLoad } from "../ui";
import { AddAppSheet, AppFacts, AppMark, AppName, AppReportSheet } from "./BizAppCard";
import { Copy } from "./Forms";

// Companies' apps in Discover, on You (docs/spec/business-apps.md §6.10; the
// phone's discover_apps.dart draws the same): the strip on its start, what a
// search finds, the Apps page and one app's page.

const QUIET_MS = 350;
// Inside Telegram, the pages of pages/TelegramApps.tsx.
const page = (handle: string) => `${inTelegram() ? "/tg/find" : "/you/discover/apps"}/${encodeURIComponent(handle)}`;
const chat = (handle: string) => (inTelegram() ? `/tg/app/${encodeURIComponent(handle)}` : `/you/taskiem?app=${encodeURIComponent(handle)}`);

/** Adds an app: read whole first (what it sees), then its sheet, then the
 * Taskiem chat, where its first card is. */
function useAdding() {
  const nav = useNavigate();
  const act = useAction();
  const [app, setApp] = useState<PersonApp>();
  const [report, setReport] = useState(false);
  const add = (handle: string) =>
    void act.run(async () => {
      const a = await findApp(handle);
      if (a.added) nav(chat(handle));
      else setApp(a);
    }, false);
  const sheets = app && (report ? <AppReportSheet app={app} onClose={() => (setReport(false), setApp(undefined))} /> : <AddAppSheet app={app} onClose={() => setApp(undefined)} onReport={() => setReport(true)} onAdded={() => nav(inTelegram() ? chat(app.handle) : "/you/taskiem")} />);
  return { add, sheets, busy: act.busy, error: act.error };
}

function AddOrOpen({ a, adding }: { a: Pick<FoundApp, "handle" | "name" | "added">; adding: ReturnType<typeof useAdding> }) {
  return a.added ? (
    <Link className="da-act quiet" to={chat(a.handle)}>
      Open<span className="sr-only"> {a.name}</span>
    </Link>
  ) : (
    <button type="button" className="da-act" disabled={adding.busy} onClick={() => adding.add(a.handle)}>
      Add<span className="sr-only"> {a.name}</span>
    </button>
  );
}

function AppList({ apps, label, adding, strip = false }: { apps: FoundApp[]; label: string; adding: ReturnType<typeof useAdding>; strip?: boolean }) {
  return (
    <ul className={strip ? "da-strip" : "da-rows"} aria-label={label} tabIndex={strip ? 0 : undefined}>
      {apps.map((a) => (
        <li key={a.handle} data-testid="found-app" data-handle={a.handle}>
          <AppMark name={a.name} colour={a.colour ?? ""} size={strip ? 50 : 46} />
          <span className="da-words">
            <Link to={page(a.handle)}>
              <AppName name={a.name} />
            </Link>
            <span className="ba-row-sub">{a.line}</span>
          </span>
          <AddOrOpen a={a} adding={adding} />
        </li>
      ))}
    </ul>
  );
}

/** On Discover's page: with words, the apps they find; with none, a few to
 * begin with. Nothing at all until Discover shows apps. */
export function DiscoverAppsPart({ q }: { q: string }) {
  const [got, setGot] = useState<{ q: string } & FoundApps>();
  const adding = useAdding();
  useEffect(() => {
    let live = true;
    // Businesses are the page; apps not read are not said.
    findApps({ q }).then(
      (r) => live && setGot({ q, ...r }),
      () => live && setGot(undefined),
    );
    return () => {
      live = false;
    };
  }, [q]);
  if (!got || got.q !== q || !got.shown || got.apps.length === 0) return null;
  const all = q ? `/you/discover/apps?q=${encodeURIComponent(q)}` : "/you/discover/apps";
  return (
    <section className="da-part" aria-labelledby="da-part-h" data-testid="discover-apps-part">
      <div className="da-part-top">
        <h2 id="da-part-h">{q ? "Apps" : "Apps for your chat"}</h2>
        {(!q || got.apps.length > 3) && (
          <Link to={all}>
            See all<span className="sr-only"> apps</span>
          </Link>
        )}
      </div>
      <ErrorBox error={adding.error} />
      <AppList apps={got.apps.slice(0, q ? 3 : 8)} label={q ? "Apps found" : "Apps for your chat"} adding={adding} strip={!q} />
      {adding.sheets}
    </section>
  );
}

const crumb = () => !inTelegram() && (
  <p className="crumbs">
    <Link to="/you/discover">Back to Discover</Link>
  </p>
);

/** /you/discover/apps. */
export function DiscoverAppsPage() {
  const [params, setParams] = useSearchParams();
  const q = params.get("q") ?? "";
  const kind = params.get("kind") ?? "";
  const [typed, setTyped] = useState(q);
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const [got, setGot] = useState<FoundApps>();
  const [error, setError] = useState<unknown>();
  const [busy, setBusy] = useState(false);
  const seq = useRef(0);
  const adding = useAdding();
  const settle = (next: { q: string; kind: string }) => {
    clearTimeout(timer.current);
    setParams({ ...(next.q.trim() ? { q: next.q.trim() } : {}), ...(next.kind ? { kind: next.kind } : {}) }, { replace: true });
  };
  useEffect(() => () => clearTimeout(timer.current), []);
  const load = () => {
    const n = ++seq.current;
    setError(undefined);
    findApps({ q, kind }).then(
      (r) => n === seq.current && setGot(r),
      (e: unknown) => n === seq.current && setError(e),
    );
  };
  useEffect(load, [q, kind]);
  const more = () => {
    if (!got || busy) return;
    const n = seq.current;
    setBusy(true);
    findApps({ q, kind, offset: got.apps.length })
      .then(
        (r) => {
          if (n !== seq.current) return;
          const seen = new Set(got.apps.map((a) => a.handle));
          setGot({ ...r, apps: [...got.apps, ...r.apps.filter((a) => !seen.has(a.handle))], more: r.more && r.apps.length > 0 });
        },
        (e: unknown) => n === seq.current && setError(e),
      )
      .finally(() => setBusy(false));
  };
  return (
    <div className="tk-x da-page" data-testid="discover-apps">
      {crumb()}
      <PageHeader title="Apps" description="Companies you can use from your Taskiem chat." />
      <div className="tk-x-search" role="search">
        <label>
          <span className="sr-only">Search apps</span>
          <Icon name="search" />
          <input
            type="search"
            value={typed}
            maxLength={100}
            placeholder="Search apps"
            onChange={(e) => {
              const v = e.target.value;
              setTyped(v);
              clearTimeout(timer.current);
              timer.current = setTimeout(() => settle({ q: v, kind }), QUIET_MS);
            }}
          />
        </label>
      </div>
      {got?.shown && (
        <div className="tk-x-chips" role="group" aria-label="Kind">
          {[{ key: "", name: "All" }, ...got.kinds].map((k) => (
            <button key={k.key} type="button" className="tk-x-chip" aria-pressed={kind === k.key} onClick={() => settle({ q: typed, kind: k.key })}>
              {k.name}
            </button>
          ))}
        </div>
      )}
      <ErrorBox error={error ?? adding.error} />
      {error ? (
        <button type="button" className="small" onClick={load}>
          Try again
        </button>
      ) : null}
      {!got && !error && <Skeleton rows={4} label="Finding apps…" />}
      {got && got.apps.length === 0 && (
        <div className="empty" data-testid="discover-apps-none">
          <Icon name="storefront" />
          <p>{got.shown ? "No app found. Try another word, or All." : "No apps yet. When a company gives you its word for Taskiem, type it after / in your Taskiem chat."}</p>
        </div>
      )}
      {got &&
        appSections(got.apps).map((s) => (
          <section key={s.title} className="da-part">
            <h2>{s.title}</h2>
            <AppList apps={s.apps} label={s.title} adding={adding} />
          </section>
        ))}
      {got?.more && (
        <button type="button" className="discover-more" disabled={busy} onClick={more}>
          {busy ? "Loading…" : "Show more apps"}
        </button>
      )}
      {adding.sheets}
    </div>
  );
}

/** Examples of its cards on the chat's wallpaper: made-up figures, and
 * nothing on them can be pressed. */
export function AppExamples({ name, examples }: { name: string; examples: AppExample[] }) {
  if (examples.length === 0) return null;
  return (
    <figure className="da-examples">
      <ul tabIndex={0} aria-label={`Examples from ${name}`}>
        {examples.map((e) => (
          <li key={e.command} className="ba-card" data-testid="app-example">
            {/* A home card has its title by its mark, which an example has not. */}
            {e.answer.type === "home" && e.answer.title && <div className="ba-title">{e.answer.title}</div>}
            <AppFacts a={e.answer} />
          </li>
        ))}
      </ul>
      <figcaption>Examples from {name}</figcaption>
    </figure>
  );
}

/** Its mark, name and line, as its page and a business's preview start. */
export function AppTop({ name, colour, line, checked = true, h1 = false }: { name: string; colour: string; line: string; checked?: boolean; h1?: boolean }) {
  const Name = h1 ? "h1" : "strong";
  return (
    <div className="da-top">
      <AppMark name={name} colour={colour} size={64} />
      <div>
        <Name className="da-name">
          <AppName name={name} checked={checked} />
        </Name>
        <p>{line}</p>
      </div>
    </div>
  );
}

/** /you/discover/apps/:handle. */
export function DiscoverAppPage() {
  const { handle = "" } = useParams();
  const got = useLoad(() => appInDiscover(handle), [handle]);
  const adding = useAdding();
  const [reporting, setReporting] = useState(false);
  const d = got.data;
  const back = !inTelegram() && (
    <p className="crumbs">
      <Link to="/you/discover/apps">Back to Apps</Link>
    </p>
  );
  if (!d)
    return (
      <>
        {back}
        {got.error instanceof ApiError && got.error.status === 404 ? (
          <section className="card" data-testid="discover-app-gone">
            <h1>Not in Discover</h1>
            <p>This app is not in Discover now.</p>
          </section>
        ) : got.error ? (
          <ErrorBox error={got.error} />
        ) : (
          <Skeleton rows={4} label="Loading the app…" />
        )}
      </>
    );
  const a = d.app;
  const stands = appStands(a);
  const sees = appSeesWords(a.asks);
  const row = (icon: string, title: string, sub = "") => (
    <li>
      <Icon name={icon} />
      <span>
        <b>{title}</b>
        {sub && <span className="ba-row-sub">{sub}</span>}
      </span>
    </li>
  );
  return (
    <div className="da-one" data-testid="discover-app">
      {back}
      <AppTop name={a.name} colour={a.colour} line={d.line || a.about} checked={!!a.checked_at} h1 />
      {stands && (
        <p className="ba-note" role="status">
          <Icon name="warn" />
          {stands}
        </p>
      )}
      <AppExamples name={a.name} examples={d.examples} />
      <ErrorBox error={adding.error} />
      <div className="row-actions">
        {a.added ? (
          <>
            <Link className="button primary" to={chat(a.handle)}>
              Open {a.name}
            </Link>
            {!inTelegram() && (
              <Link className="button" to={`/you/apps/${encodeURIComponent(a.handle)}`}>
                Your settings for {a.name}
              </Link>
            )}
          </>
        ) : (
          <button type="button" className="primary" disabled={adding.busy || !!stands} onClick={() => adding.add(a.handle)} data-testid="discover-app-add">
            Add {a.name}
          </button>
        )}
        <Copy text={`${window.location.origin}/a/${a.handle}`} label={`Copy link to ${a.name}`} words="Copy link" />
      </div>
      <section aria-labelledby="da-ask">
        <h2 id="da-ask">What you can ask</h2>
        <ul className="ba-about">{a.commands?.map((c) => <CommandRow key={c.name} title={c.title ?? c.name} about={c.about ?? ""} />)}</ul>
      </section>
      <section aria-labelledby="da-who">
        <h2 id="da-who">Who runs it</h2>
        <ul className="ba-about">
          {row("approvals", a.company, a.checked_at ? "Checked by Taskiem" : "")}
          {(a.asks ?? []).length > 0 ? row("members", `It asks for ${sees.charAt(0).toLowerCase()}${sees.slice(1)}`, "You agree when you add it") : row("members", "It asks for none of your details")}
          {row("storefront", `${a.name} runs this, not Taskiem`, `What you have there is with ${a.name}`)}
        </ul>
      </section>
      <p>
        <button type="button" className="link" onClick={() => setReporting(true)}>
          Report this app
        </button>
      </p>
      {reporting && <AppReportSheet app={a} onClose={() => setReporting(false)} />}
      {adding.sheets}
    </div>
  );
}

function CommandRow({ title, about }: { title: string; about: string }) {
  return (
    <li>
      <Icon name="chat" />
      <span>
        <b>{title}</b>
        {about && <span className="ba-row-sub">{about}</span>}
      </span>
    </li>
  );
}

/** On a business's page: its app for the Taskiem chat. */
export function BusinessAppLine({ app: a }: { app: { handle: string; name: string; about: string; added: boolean } }) {
  const adding = useAdding();
  return (
    <section className="card da-line" data-testid="discover-business-app">
      <Icon name="chat" />
      <span className="da-words">
        <Link to={page(a.handle)}>{a.name} in your Taskiem chat</Link>
        <span className="ba-row-sub">{a.about}</span>
      </span>
      <AddOrOpen a={a} adding={adding} />
      <ErrorBox error={adding.error} />
      {adding.sheets}
    </section>
  );
}
