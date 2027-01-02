import { useEffect, useRef, useState, type FormEvent, type MouseEvent, type ReactNode } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { ApiError, get, post, put } from "../api";
import { SchemaForm } from "../forms/SchemaForm";
import { Icon } from "../icons";
import {
  APP_TAB_WORDS,
  APP_GROUPS,
  appGroupOf,
  appPaymentWords,
  appRefundWords,
  appTabOf,
  commandLabel,
  commandNameFrom,
  FIELD_KINDS,
  formFields,
  formInput,
  homeChoices,
  newField,
  problemsAt,
  problemTab,
  readsOnly,
  requestTitle,
  requestWords,
  seesWord,
  tookWords,
  waitsWords,
  type AppTab,
  type AppDoc,
  type AppDocCommand,
  type AppPayment,
  type AppProblem,
  type AppRequest,
  type AppTried,
  type AppTry,
  type BizApp,
  type FieldKind,
  readPinKey,
} from "../lib/appmaker";
import type { AppButton, AppFull } from "../lib/bizapps";
import { dateLabel, naira } from "../lib/invoices";
import { useLeaveWarning } from "../lib/leave";
import { useStepUp } from "../stepup";
import { toast } from "../toast";
import { ErrorBox, errorText, Field, fmtTime, Items, Modal, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";
import { AppButtons, AppFacts, AppHead, AppMark } from "./BizAppCard";
import { AppSlow } from "./BizAppPay";
import { AppBegin } from "./AppStart";
import { DiscoverListingTab } from "./AppDiscover";
import { PlansTab } from "./AppPlans";
import { isRepeatPage, RepeatPage } from "./AppRepeats";
import { ShareTab } from "./AppShare";
import { PublishTo, VersionsTab } from "./AppVersions";
import { SlipAct } from "./ChatBuySlip";
import { useConfirm } from "./ConfirmSheet";
import { Copy } from "./Forms";

// Your app (docs/spec/business-apps.md §6.8, §8, §9): a business's own
// /name in people's Taskiem chat. Its commands, the card people see first,
// where its own system answers, who it is and what it sees, who uses it
// and what was asked. Nothing of the service is kept here: what a person
// sees comes from the business's own system each time.

/** Saved over the draft as it was at rev, the one shown unless said. */
type Save = (d: AppDoc, rev?: number) => Promise<boolean>;

const UNSAVED = "Leave without saving? Your unsaved changes will be lost.";

export function AppMakerPage() {
  const app = useLoad(() => get<BizApp>("/v1/app"), []);
  const [params] = useSearchParams();
  const [now, setNow] = useState<BizApp>();
  // Why the workflows it was made with are still drafts, until they are looked at.
  const [drafts, setDrafts] = useState<string>();
  const a = now ?? app.data;
  if (!a) return app.error ? <ErrorBox error={app.error} /> : <Skeleton rows={5} />;
  if (a.status === "none" || !a.document) return <AppBegin onMade={(made, waiting) => (setNow(made), setDrafts(waiting))} />;
  if (isRepeatPage(params)) return <RepeatPage a={a} d={a.document} params={params} onNow={setNow} />;
  return <Maker a={a} doc={a.document} onNow={setNow} drafts={drafts} />;
}

interface Checked {
  ok: boolean;
  problems: AppProblem[];
  tried: AppTried[];
}

/** How many things on a tab are to be put right. */
const ToMend = ({ n }: { n: number }) =>
  n > 0 ? (
    <span className="tab-count">
      {n}
      <span className="sr-only"> to put right</span>
    </span>
  ) : null;

function Maker({ a, doc: d, onNow, drafts }: { a: BizApp; doc: AppDoc; onNow: (a: BizApp) => void; drafts?: string }) {
  const [params, setParams] = useSearchParams();
  const tab = appTabOf(params.get("tab"));
  const act = useAction();
  const step = useStepUp();
  const [checked, setChecked] = useState<Checked>();
  // It passed, and waits for whom it goes to.
  const [to, setTo] = useState<string>();
  // A form of this tab holds what is not saved yet.
  const [dirty, setDirty] = useState(false);
  // Someone else changed the app since: what is here cannot be saved on it.
  const [behind, setBehind] = useState<"" | "save" | "publish">("");
  // The command open in its sheet: its place, or -1 for a new one.
  const [editing, setEditing] = useState<number>();
  // A new key is shown this once: kept over the tabs and a save.
  const [key, setKey] = useState("");
  useLeaveWarning(dirty || !!key, key && !dirty ? "Leave this page? Your new key is not shown again." : UNSAVED);
  const closed = a.status === "closed";
  // Kept in Git: read here, changed there.
  const kept = !!a.git;
  const may = a.can_publish && a.plan_ok;
  const save: Save = (doc, rev = a.rev) =>
    act.run(async () => {
      try {
        onNow(await put<BizApp>("/v1/app", { document: doc, rev }));
        setDirty(false);
        setBehind("");
      } catch (e) {
        if (e instanceof ApiError && e.status === 409) setBehind("save");
        throw e;
      }
    }, "Saved");
  // Read again, but never over what is being written
  // here, by when it comes.
  const held = useRef({ dirty, rev: a.rev });
  held.current = { dirty, rev: a.rev };
  const refresh = () => get<BizApp>("/v1/app").then((n) => (held.current.dirty && n.rev !== held.current.rev ? undefined : onNow(n)));
  const publish = (to?: string) =>
    act.run(async () => {
      if (dirty) throw new Error("Save what you changed first, or it is left out.");
      // Once people use it, it is tried first, and then: whom is it for?
      // A new word is everyone's at once.
      const asks = may && !to && a.live && (a.live.handle ?? d.handle) === d.handle;
      if (!may || asks) {
        const c = await post<Checked>("/v1/app/check");
        if (asks && c.ok) setTo("everyone");
        else setChecked(c);
        return;
      }
      try {
        const next = await step.request("change your app’s word or its address", (p) => post<BizApp>("/v1/app/publish", { ...p, ...(to ? { to } : {}), rev: a.rev }));
        onNow(next);
        setBehind("");
        setTo(undefined);
        toast(next.waiting ? "Sent to Taskiem to look at" : to === "team" ? "Your own people have it" : to === "some" ? "Some people have it" : "Published");
      } catch (e) {
        if (e instanceof ApiError && e.status === 409) {
          // Not the one shown here any more, or a word they cannot have: the
          // second is put right on the sheet.
          const newest = await get<BizApp>("/v1/app").catch(() => undefined);
          if (newest?.rev !== a.rev) {
            setTo(undefined);
            setBehind("publish");
          }
        }
        if (!(e instanceof ApiError) || e.body.code !== "app_not_ready") throw e;
        setTo(undefined);
        setChecked({ ok: false, problems: (e.body.problems as AppProblem[] | undefined) ?? [], tried: (e.body.tried as AppTried[] | undefined) ?? [] });
        await refresh();
      }
    }, false);
  const go = (t: string) => {
    setDirty(false);
    setParams({ tab: t }, { replace: true });
  };
  /** Another tab opened: what is not saved here is asked about first. */
  const leave = (t: string) => (e: MouseEvent) => {
    if (t === tab) return;
    if (dirty && !window.confirm(UNSAVED)) return e.preventDefault();
    setDirty(false);
  };
  const touched = () => setDirty(true);
  const newest = behind && (
    <p>
      {behind === "save" && "Someone else changed your app while you wrote. "}
      <button
        type="button"
        className="link"
        onClick={() =>
          void act.run(async () => {
            onNow(await get<BizApp>("/v1/app"));
            setDirty(false);
            setBehind("");
            setEditing(undefined);
          }, false)
        }
      >
        {behind === "save" ? "See the newest, without what you wrote here" : "See the newest"}
      </button>
    </p>
  );
  const live = a.live?.handle ?? d.handle;
  const tabProblems = a.problems.filter((p) => problemTab(p.path) === tab);
  const wide = tab !== "share" && tab !== "discover" && tab !== "people" && tab !== "payments" && tab !== "versions" && tab !== "activity" && tab !== "plans" && !closed;
  // What people see of it, beside the payments it has not answered for.
  const heldPay = tab === "payments" && !!a.not_confirming;
  const group = appGroupOf(tab);
  const problems = (tabs: readonly AppTab[]) => (closed ? 0 : a.problems.filter((p) => tabs.includes(problemTab(p.path))).length);
  return (
    <>
      {step.modal}
      <div className="am-top">
        <PageHeader
          title="Your app"
          description="Your service, in people’s Taskiem chat. Your system answers and Taskiem draws it."
          actions={
            !closed && (
              <button className="primary" disabled={act.busy || (may && !a.changed && !dirty)} onClick={() => void publish()} data-testid="app-publish">
                {act.busy ? "One moment…" : may ? "Check and publish" : "Check it"}
              </button>
            )
          }
        />
        <p className="am-word">
          {a.status === "live" || a.status === "paused" ? "People use it in their Taskiem chat by typing " : "People will use it in their Taskiem chat by typing "}
          <strong>/{live}</strong>
          {a.live && live !== d.handle && <>. It becomes /{d.handle} once you publish and Taskiem has looked.</>}
        </p>
      </div>
      <Stands a={a} versions={tab === "versions"} onLeave={leave("versions")} />
      {a.not_confirming && !a.stopped_at && tab !== "payments" && (
        <div className="am-note bad" role="status">
          <Icon name="clock" />
          <p>
            Your system is not confirming payments: {a.not_confirming.unanswered === 1 ? "1 waits" : `${a.not_confirming.unanswered} wait`} for it. <Link to="?tab=payments" onClick={leave("payments")}>See why</Link>
          </p>
        </div>
      )}
      {drafts && a.status === "draft" && (
        <div className="am-note" role="status">
          <Icon name="workflows" />
          <p>
            {drafts} <Link to="/workflows">See your workflows</Link>
          </p>
        </div>
      )}
      <nav className="am-nav" aria-label="Your app">
        <div className="tabs am-tabs">
          {APP_GROUPS.map((g) => {
            const on = g === group;
            const first = g.tabs[0] ?? "commands";
            const n = problems(g.tabs);
            return (
              <Link
                key={g.name}
                to={`?tab=${first}`}
                replace
                onClick={leave(first)}
                // In large text the words scroll: the one shown is in sight.
                ref={on ? seen : undefined}
                className={on ? "active" : ""}
                aria-current={on ? (g.tabs.length > 1 ? "true" : "page") : undefined}
              >
                {g.name}
                <ToMend n={n} />
              </Link>
            );
          })}
        </div>
        {group.tabs.length > 1 && (
          <div className="am-sub">
            {group.tabs.map((t) => (
              <Link key={t} to={`?tab=${t}`} replace onClick={leave(t)} className={t === tab ? "active" : ""} aria-current={t === tab ? "page" : undefined}>
                {APP_TAB_WORDS[t]}
                {t !== tab && <ToMend n={problems([t])} />}
              </Link>
            ))}
          </div>
        )}
      </nav>
      {/* On the sheet of a command while one is open: the page is under it. */}
      {to === undefined && editing === undefined && <ErrorBox error={act.error} />}
      {editing === undefined && newest}
      <div className={wide || heldPay ? "am-two" : undefined}>
        <div className="am-main">
          {!closed && tab !== "commands" && <ToPutRight problems={tabProblems} />}
          {tab === "commands" && <CommandsTab a={a} d={d} save={save} busy={act.busy} closed={closed} locked={closed || kept} open={editing} onOpen={(i) => (act.clear(), setEditing(i))} wrong={<><ErrorBox error={act.error} />{newest}</>} />}
          {tab === "home" && <HomeTab key={a.rev} a={a} d={d} save={save} busy={act.busy || kept} />}
          {tab === "connection" && <ConnectionTab key={a.rev} a={a} d={d} save={save} busy={act.busy || kept} onNow={onNow} newKey={key} onKey={setKey} onTouched={touched} />}
          {tab === "trust" && <TrustTab key={a.rev} a={a} d={d} save={save} busy={act.busy || kept} onNow={onNow} onTouched={touched} />}
          {tab === "plans" && <PlansTab key={a.rev} a={a} d={d} save={save} busy={act.busy} locked={closed || kept} onTouched={touched} onClean={() => setDirty(false)} />}
          {tab === "share" && <ShareTab a={a} onNow={onNow} />}
          {tab === "discover" && <DiscoverListingTab a={a} onTouched={touched} onClean={() => setDirty(false)} />}
          {tab === "people" && <PeopleTab />}
          {tab === "payments" && <PaymentsTab pays={!!d.pays} a={a} onLook={() => void refresh().catch(() => undefined)} />}
          {tab === "versions" && <VersionsTab key={`${a.live?.version}-${a.some?.version}-${a.some_to}-${a.waiting?.version}`} a={a} onNow={onNow} />}
          {tab === "activity" && <ActivityTab d={d} />}
        </div>
        {heldPay && <SlowSeen d={d} />}
        {wide && <TryIt a={a} d={d} raw={tab === "connection"} onTried={() => void refresh().catch(() => undefined)} />}
      </div>
      {/* Not under the sheet that confirms it is them: both would hold the keyboard. */}
      {to !== undefined && !step.modal && <PublishTo to={to} onTo={setTo} busy={act.busy} error={act.error} onClose={() => setTo(undefined)} onPublish={() => void publish(to)} />}
      {checked && (
        <CheckedSheet
          c={checked}
          d={d}
          onClose={() => setChecked(undefined)}
          onGo={(t) => {
            setChecked(undefined);
            go(t);
          }}
        />
      )}
    </>
  );
}

/** Where the app stands, when there is something to say. */
function Stands({ a, versions, onLeave }: { a: BizApp; versions: boolean; onLeave: (e: MouseEvent) => void }) {
  const note = (icon: string, words: ReactNode, tone = "") => (
    <div className={`am-note ${tone}`} role="status">
      <Icon name={icon} />
      <p>{words}</p>
    </div>
  );
  if (a.stopped_at) return note("warn", <>Taskiem stopped your app{a.stopped_note ? `: ${a.stopped_note}` : "."} People cannot use it until we start it again.</>, "bad");
  if (a.status === "closed") return note("info", "This app is closed. People who had it are told so.");
  return (
    <>
      {a.waiting && note("clock", <>Taskiem is looking at your app. {waitsWords(a.waiting.why)} We tell you when it is live{a.live ? "; until then people use the version before it." : "."}</>)}
      {a.refused && !a.waiting && note("warn", <>We could not publish the last version{a.refused.note ? `: ${a.refused.note}` : "."} Put it right and publish again.</>, "bad")}
      {a.closes_on && note("calendar", <>Your app closes at the end of {dateLabel(a.closes_on)}. People who have it are told. <Link to="?tab=versions" onClick={onLeave}>Change it</Link></>)}
      {a.some && !versions && note("members", <>Version {a.some.version} is with {a.some_to === "team" ? "your own people" : a.some_to === "half" ? "half of your people" : "1 in 10 people"} first. <Link to="?tab=versions" onClick={onLeave}>See how it is doing</Link></>)}
      {a.status === "paused" && note("info", "Your app is paused. People are told so when they use it.")}
      {a.git && note("workflows", <>Your app is kept in Git. Change <code>{a.git.path}</code> in {a.git.repo} and push: it comes here, and you publish it.</>)}
      {!a.plan_ok && note("info", <>You can make and try your app now. Publishing it needs a paid plan. <Link to="/settings/billing">See plans</Link></>)}
      {(a.connection?.fails ?? 0) >= 5 && note("warn", <>Your system has not answered since {fmtTime(a.connection?.failing_since)}. People are told it is down, and we try it again every minute.</>, "bad")}
      {a.status === "live" && a.changed && !a.waiting && note("info", "You changed your app since you published it. People see the version before until you publish.")}
    </>
  );
}

function ToPutRight({ problems }: { problems: AppProblem[] }) {
  if (problems.length === 0) return null;
  return (
    <ul className="am-problems" aria-label="To put right">
      {problems.map((p, i) => (
        <li key={i}>{p.message}</li>
      ))}
    </ul>
  );
}

function CheckedSheet({ c, d, onClose, onGo }: { c: Checked; d: AppDoc; onClose: () => void; onGo: (tab: string) => void }) {
  return (
    <Modal title={c.ok ? "Everything works" : "A few things to put right"} onClose={onClose}>
      {c.problems.length > 0 && (
        <ul className="am-list">
          {c.problems.map((p, i) => {
            const at = /^\/commands\/(\d+)/.exec(p.path);
            const cmd = at ? d.commands[Number(at[1])] : undefined;
            return (
              <li key={i}>
                <span>
                  {cmd && <strong>{commandLabel(cmd)}: </strong>}
                  {p.message}
                </span>
                <button type="button" className="small" onClick={() => onGo(problemTab(p.path))}>
                  Go there<span className="sr-only"> ({APP_TAB_WORDS[problemTab(p.path)]})</span>
                </button>
              </li>
            );
          })}
        </ul>
      )}
      {c.tried.length > 0 && (
        <ul className="am-tried">
          {c.tried.map((t, i) => (
            <li key={i} className={t.ok ? "ok" : "bad"}>
              <Icon name={t.ok ? "check" : "warn"} />
              <span>
                {t.what}
                <span className="sr-only">{t.ok ? ", works" : ", does not work"}</span>
                {t.problem && <span className="ba-row-sub">{t.problem}</span>}
                {t.got && <span className="ba-row-sub">What came back: {t.got}</span>}
              </span>
            </li>
          ))}
        </ul>
      )}
      <div className="row-actions">
        <button type="button" className="primary" onClick={onClose}>
          Close
        </button>
      </div>
    </Modal>
  );
}

// --- commands ---

function CommandsTab({ a, d, save, busy, closed, locked, open, onOpen: setOpen, wrong }: { a: BizApp; d: AppDoc; save: Save; busy: boolean; closed: boolean; locked: boolean; /** The one open: its place, or -1 for a new one. */ open?: number; onOpen: (i?: number) => void; /** Why it could not be saved. */ wrong: ReactNode }) {
  const shut = useRef(setOpen);
  shut.current = setOpen;
  useEffect(() => () => shut.current(undefined), []);
  const general = a.problems.filter((p) => p.path === "/commands");
  const conn = a.connection;
  const host = d.connection ? /^https:\/\/([^/:]+)/.exec(d.connection.url)?.[1] : undefined;
  return (
    <>
      {!closed && d.commands.length > 0 && <ToPutRight problems={general} />}
      {d.commands.length === 0 && <p className="hint">A command is one thing people can ask for, like balance. Add the first.</p>}
      <ul className="am-commands" aria-label="Commands">
        {d.commands.map((c, i) => {
          const tool = a.tools.find((t) => t.id === c.workflow);
          const faults = problemsAt(a.problems, `/commands/${i}`);
          const reads = readsOnly(c, a.tools);
          return (
            <li key={i} data-testid="app-command" data-name={c.name}>
              <button type="button" disabled={locked} onClick={() => setOpen(i)}>
                <strong>{c.name || "No word yet"}</strong>
                <span className="am-does">{c.about || c.title}</span>
                <span className="am-by">{c.plan ? "A repeated payment" : c.workflow ? (tool?.name ?? "A workflow") : "Your system"}</span>
                <span className={`am-chip ${faults.length ? "bad" : reads ? "good" : "warn"}`}>{faults.length ? "To put right" : reads ? "Answers at once" : c.plan ? "Asks their PIN" : "Asks yes"}</span>
              </button>
              {!closed && <ToPutRight problems={faults} />}
            </li>
          );
        })}
      </ul>
      {!locked && d.commands.length < 24 && (
        <button type="button" className="link am-add" onClick={() => setOpen(-1)}>
          <Icon name="plus" /> Add a command
        </button>
      )}
      {host && conn?.last_ok_at && conn.fails === 0 && (
        <div className="am-note">
          <Icon name="connections" />
          <p>
            <strong>Connected to {host}.</strong> Last answer: {fmtTime(conn.last_ok_at)}.
          </p>
        </div>
      )}
      {open !== undefined && (
        <CommandSheet
          key={open}
          c={d.commands[open]}
          a={a}
          d={d}
          busy={busy}
          onClose={() => setOpen(undefined)}
          wrong={wrong}
          onSave={async (c, rev) => {
            const commands = open < 0 ? [...d.commands, c] : d.commands.map((x, i) => (i === open ? c : x));
            const old = d.commands[open]?.name;
            // The home card follows a command whose word changed.
            const home = d.home && d.home.command === old ? { command: c.name } : d.home;
            if (await save({ ...d, commands, home }, rev)) setOpen(undefined);
          }}
          onRemove={
            open < 0
              ? undefined
              : async (rev) => {
                  const gone = d.commands[open]?.name;
                  if (await save({ ...d, commands: d.commands.filter((_, i) => i !== open), home: d.home?.command === gone ? undefined : d.home }, rev)) setOpen(undefined);
                }
          }
        />
      )}
    </>
  );
}

function CommandSheet({
  c,
  a,
  d,
  busy,
  wrong,
  onClose,
  onSave,
  onRemove,
}: {
  c?: AppDocCommand;
  a: BizApp;
  d: AppDoc;
  busy: boolean;
  onClose: () => void;
  wrong: ReactNode;
  onSave: (c: AppDocCommand, rev: number) => Promise<void>;
  onRemove?: (rev: number) => Promise<void>;
}) {
  // What is written here is for the app as it was when this opened: one
  // changed since (a try that was still on its way reads it again) is never
  // written over.
  const [rev] = useState(a.rev);
  const [title, setTitle] = useState(c ? commandLabel(c) : "");
  const [word, setWord] = useState<string | undefined>(c?.name);
  const [about, setAbout] = useState(c?.about ?? "");
  const [says, setSays] = useState((c?.says ?? []).join("\n"));
  const [by, setBy] = useState(c?.plan ? `plan:${c.plan}` : (c?.workflow ?? ""));
  const [reads, setReads] = useState(c?.answers_at_once ?? false);
  const [fields, setFields] = useState(() => formFields(c?.input));
  const sure = useConfirm();
  const [touched, setTouched] = useState(false);
  useLeaveWarning(touched);
  const close = () => (touched && !window.confirm(UNSAVED) ? undefined : onClose());
  const name = word ?? commandNameFrom(title);
  const tool = a.tools.find((t) => t.id === by);
  const plan = by.startsWith("plan:") ? by.slice(5) : "";
  const set = (key: number, x: Partial<(typeof fields)[number]>) => setFields((fs) => fs.map((f) => (f.key === key ? { ...f, ...x } : f)));
  const submit = (e: FormEvent) => {
    e.preventDefault();
    const words = says
      .split("\n")
      .map((x) => x.trim())
      .filter(Boolean);
    void onSave(
      {
        name,
        title: title.trim(),
        about: about.trim(),
        ...(words.length ? { says: words } : {}),
        ...(plan ? { plan } : by ? { workflow: by } : { input: formInput(fields, !!a.live), ...(reads ? { answers_at_once: true } : {}) }),
      },
      rev,
    );
  };
  return (
    <Modal title={c ? commandLabel(c) : "Add a command"} onClose={close} hold={busy}>
      {sure.node}
      <form onSubmit={submit} onChange={() => setTouched(true)} className="am-form">
        <Field label="What people see">
          <input required maxLength={40} value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Balance" />
        </Field>
        <Field label="The word they can type" hint={`/${d.handle} ${name || "balance"}`}>
          <input required maxLength={24} autoCapitalize="none" spellCheck={false} value={name} onChange={(e) => setWord(e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, ""))} />
        </Field>
        <Field label="What it does, in one line">
          <input required maxLength={120} value={about} onChange={(e) => setAbout(e.target.value)} placeholder="What they have saved with you" />
        </Field>
        <Field label="How people ask for it" hint="One on each line. Taskiem understands other words too.">
          <textarea rows={3} value={says} onChange={(e) => setSays(e.target.value)} placeholder={"how much have I saved\nmy balance"} />
        </Field>
        <Field label="Answered by">
          <select value={by} onChange={(e) => setBy(e.target.value)}>
            <option value="">Your own system</option>
            {a.tools.map((t) => (
              <option key={t.id} value={t.id}>
                {t.name} (a workflow)
              </option>
            ))}
            {(d.plans ?? []).map((p) => (
              <option key={p.name} value={`plan:${p.name}`}>
                {p.for || p.name} (a repeated payment)
              </option>
            ))}
            {by && !tool && !d.plans?.some((p) => p.name === plan) && <option value={by}>{plan ? "A repeated payment" : "A workflow"} that is gone</option>}
          </select>
        </Field>
        {by ? (
          <p className="hint">{plan ? "People are shown what they agree to, and agree with their Taskiem PIN." : tool?.problem ?? (tool?.reads ? "It only reads, so it is answered at once." : "It does something, so people are asked for a yes first. Its questions are the workflow’s own.")}</p>
        ) : (
          <>
            <label className="inline">
              <input type="checkbox" checked={reads} onChange={(e) => setReads(e.target.checked)} /> It only shows something, so answer at once
            </label>
            {!reads && <p className="hint">People are shown what will happen and asked for a yes first.</p>}
            <fieldset className="am-fields">
              <legend>What it asks them first</legend>
              {fields.length === 0 && <p className="hint">Nothing. Your system is told who is asking, so never ask for a phone number or an account to know them.</p>}
              {fields.map((f, i) => (
                <div key={f.key} className="am-field">
                  <input required aria-label={`Question ${i + 1}`} maxLength={40} placeholder="How much" value={f.title} onChange={(e) => set(f.key, { title: e.target.value })} />
                  <select aria-label={`What kind of answer ${i + 1} is`} value={f.kind} onChange={(e) => set(f.key, { kind: e.target.value as FieldKind })}>
                    {FIELD_KINDS.map(([k, w]) => (
                      <option key={k} value={k}>
                        {w}
                      </option>
                    ))}
                  </select>
                  {f.kind === "choice" && (
                    <textarea required aria-label={`Choices of question ${i + 1}, one on each line`} rows={3} placeholder={"One on each line"} value={f.choices} onChange={(e) => set(f.key, { choices: e.target.value })} />
                  )}
                  {f.kind === "live" && (
                    <>
                      <input required aria-label={`The name of the list of question ${i + 1}, as your system knows it`} maxLength={40} pattern="[a-z][a-z0-9_\-]*" placeholder="The list’s name, like parcels" value={f.choices} onChange={(e) => set(f.key, { choices: e.target.value })} />
                      <select aria-label={`What the list of question ${i + 1} depends on`} value={f.after[0] ?? ""} onChange={(e) => set(f.key, { after: e.target.value ? [Number(e.target.value)] : [] })}>
                        <option value="">It is always the same list</option>
                        {fields
                          .filter((x) => x.key !== f.key && x.title.trim())
                          .map((x) => (
                            <option key={x.key} value={x.key}>
                              It depends on “{x.title.trim()}”
                            </option>
                          ))}
                      </select>
                    </>
                  )}
                  <label className="inline">
                    <input type="checkbox" checked={f.required} onChange={(e) => set(f.key, { required: e.target.checked })} /> They must answer
                  </label>
                  <button type="button" className="link" onClick={() => (setTouched(true), setFields((fs) => fs.filter((x) => x.key !== f.key)))}>
                    Remove<span className="sr-only"> question {i + 1}</span>
                  </button>
                </div>
              ))}
              {fields.length < 10 && (
                <button type="button" className="small" onClick={() => (setTouched(true), setFields((fs) => [...fs, newField()]))}>
                  Add a question
                </button>
              )}
            </fieldset>
          </>
        )}
        {wrong}
        <div className="row-actions">
          <button className="primary" disabled={busy}>
            Save
          </button>
          {onRemove && (
            <button
              type="button"
              className="danger"
              disabled={busy}
              onClick={() =>
                void sure
                  .confirm({ title: `Remove ${title || "this command"}?`, body: "People can use it until you publish again.", ok: "Remove", danger: true })
                  .then((yes) => (yes ? onRemove(rev) : undefined))
              }
            >
              Remove
            </button>
          )}
        </div>
      </form>
    </Modal>
  );
}

// --- the home card ---

function HomeTab({ a, d, save, busy }: { a: BizApp; d: AppDoc; save: Save; busy: boolean }) {
  const can = homeChoices(d, a.tools);
  const now = d.home?.command ?? "";
  return (
    <section aria-labelledby="am-home-h">
      <h2 id="am-home-h">When they type only /{d.handle}</h2>
      <p>Show the answer of one command as your app’s first card: up to four figures and a few buttons. It is asked again each time, so it is always yours and up to date.</p>
      <Field label="The card shows" hint={can.length === 0 ? "Add a command that only shows something and asks nothing first." : undefined}>
        <select value={now} disabled={busy} onChange={(e) => void save({ ...d, home: e.target.value ? { command: e.target.value } : undefined })}>
          <option value="">Your list of commands</option>
          {can.map((c) => (
            <option key={c.name} value={c.name}>
              {commandLabel(c)}
            </option>
          ))}
          {now && !can.some((c) => c.name === now) && <option value={now}>{commandLabel(d.commands.find((c) => c.name === now) ?? { name: now })}</option>}
        </select>
      </Field>
    </section>
  );
}

// --- the connection ---

function ConnectionTab({
  a,
  d,
  save,
  busy,
  onNow,
  newKey: key,
  onKey,
  onTouched,
}: {
  a: BizApp;
  d: AppDoc;
  save: Save;
  busy: boolean;
  onNow: (a: BizApp) => void;
  newKey: string;
  onKey: (k: string) => void;
  onTouched: () => void;
}) {
  const [url, setUrl] = useState(d.connection?.url ?? "");
  const [test, setTest] = useState(d.connection?.test_url ?? "");
  const [added, setAdded] = useState(d.on?.added ?? false);
  const [removed, setRemoved] = useState(d.on?.removed ?? false);
  const [accounts, setAccounts] = useState(d.accounts ?? false);
  const [pays, setPays] = useState(d.pays ?? false);
  const [asksPin, setAsksPin] = useState(!!d.pin);
  const [why, setWhy] = useState(d.pin?.why ?? "");
  const [digits, setDigits] = useState(d.pin?.digits ?? 4);
  const [forgot, setForgot] = useState(d.pin?.forgot?.command ?? d.pin?.forgot?.link ?? "");
  const [pinKey, setPinKey] = useState(d.pin ? JSON.stringify(d.pin.key) : "");
  const [pinTrouble, setPinTrouble] = useState("");
  const step = useStepUp();
  const act = useAction();
  const sure = useConfirm();
  const day = useLoad(() => get<{ day: { asked: number; troubles: number; p95_ms: number } }>("/v1/app/requests").then((r) => r.day), []);
  const c = a.connection;
  const closed = a.status === "closed";
  const change = (action: "new" | "finish" | "cancel", title: string) =>
    act.run(async () => {
      const r = await step.request(title, (p) => put<BizApp & { key?: string }>("/v1/app/connection", { action, ...p }));
      if (r.key) onKey(r.key);
      // The address typed and not saved stays: this tab is drawn anew only when the app's words change.
      onNow(r);
    }, false);
  return (
    <>
      {step.modal}
      {sure.node}
      <p>Taskiem asks your own system here each time someone uses your app, and your system answers. If you have no system, choose a workflow for each command and leave this empty. <Link to="/app/developers">How to connect your system</Link></p>
      <form
        className="am-form"
        onChange={onTouched}
        onSubmit={(e) => {
          e.preventDefault();
          void (async () => {
            let pin: AppDoc["pin"];
            setPinTrouble("");
            if (asksPin) {
              try {
                pin = { why: why.trim(), digits, key: await readPinKey(pinKey), ...(forgot.trim() ? { forgot: /^https?:/.test(forgot.trim()) ? { link: forgot.trim() } : { command: forgot.trim() } } : {}) };
              } catch (x) {
                setPinTrouble(errorText(x));
                return;
              }
            }
            await save({
            ...d,
            pin,
            accounts: accounts || undefined,
            pays: pays || undefined,
            connection: url.trim() ? { url: url.trim(), ...(test.trim() ? { test_url: test.trim() } : {}) } : undefined,
            on: added || removed ? { ...(added ? { added } : {}), ...(removed ? { removed } : {}) } : undefined,
            });
          })();
        }}
      >
        <Field
          label="Your system’s address"
          hint={
            a.hosts.length ? (
              <>It must be on a website you proved is yours: {a.hosts.join(", ")}.</>
            ) : (
              <>
                It must be on a website you proved is yours. <Link to="/storefront#on-your-website">Prove your website</Link>
              </>
            )
          }
        >
          <input type="url" inputMode="url" maxLength={500} placeholder="https://" value={url} onChange={(e) => setUrl(e.target.value)} />
        </Field>
        <Field label="For testing (optional)" hint="Your tries and our checks go here. Without it they go to the address above, marked as a test.">
          <input type="url" inputMode="url" maxLength={500} placeholder="https://" value={test} onChange={(e) => setTest(e.target.value)} />
        </Field>
        <label className="inline">
          <input type="checkbox" checked={added} onChange={(e) => setAdded(e.target.checked)} /> Tell your system when someone adds your app
        </label>
        <label className="inline">
          <input type="checkbox" checked={removed} onChange={(e) => setRemoved(e.target.checked)} /> Tell your system when someone removes it
        </label>
        <label className="inline">
          <input type="checkbox" checked={accounts} onChange={(e) => setAccounts(e.target.checked)} /> People may have an account with us already, and bring it
        </label>
        {accounts && <p className="hint">Your system finds the account and sends its own code to where you reach them. They type it in Taskiem.</p>}
        <label className="inline">
          <input type="checkbox" checked={pays} onChange={(e) => setPays(e.target.checked)} /> People can pay us in it
        </label>
        {pays && (
          <p className="hint">
            Your system asks, they pay on Taskiem’s own payment screen, and it comes to your Taskiem wallet at once, with no fee. We tell your system until it answers. To send money back, your system asks us, and it goes from your wallet.
          </p>
        )}
        <label className="inline">
          <input type="checkbox" checked={asksPin} onChange={(e) => setAsksPin(e.target.checked)} /> Our system asks for a PIN of our own
        </label>
        {asksPin && (
          <fieldset className="am-fields" data-testid="app-own-pin">
            <legend>Your PIN</legend>
            <p className="hint">The PIN people have with you, never their Taskiem PIN. Their phone locks it with your key, and only your system can open it. We never see it.</p>
            <Field label="Why you ask for it" hint="A person at Taskiem reads this.">
              <input required maxLength={120} value={why} placeholder="To take money out" onChange={(e) => setWhy(e.target.value)} />
            </Field>
            <Field label="How many digits">
              <select value={digits} onChange={(e) => setDigits(Number(e.target.value))}>
                {[4, 5, 6, 7, 8].map((n) => (
                  <option key={n}>{n}</option>
                ))}
              </select>
            </Field>
            <Field label="Your public key" hint="The public half of a P-256 key, as PEM or JWK. Keep the private half in your system only.">
              <textarea required rows={4} spellCheck={false} autoComplete="off" value={pinKey} onChange={(e) => setPinKey(e.target.value)} />
            </Field>
            <ErrorBox error={pinTrouble} />
            <Field label="If they forgot it (optional)" hint="One of your commands, or a page on your website.">
              <input maxLength={500} value={forgot} list="am-forgot" onChange={(e) => setForgot(e.target.value)} />
            </Field>
            <datalist id="am-forgot">
              {d.commands.map((x) => (
                <option key={x.name} value={x.name} />
              ))}
            </datalist>
          </fieldset>
        )}
        <div className="row-actions">
          <button className="primary" disabled={busy || closed}>
            Save
          </button>
        </div>
      </form>

      <section aria-labelledby="am-key-h" className="am-part">
        <h2 id="am-key-h">The key that proves it is Taskiem</h2>
        <p className="hint">Every request we send is signed with it. Your system checks the signature and refuses anything else.</p>
        <ErrorBox error={act.error} />
        {key && (
          <div className="am-key" role="status">
            <p>
              <strong>Your new key. It is shown this once.</strong> Keep it where your system keeps its secrets, never in a message.
            </p>
            <div className="row">
              <code data-testid="app-key">{key}</code>
              <Copy text={key} label="Copy the key" />
            </div>
            <button type="button" className="small" onClick={() => onKey("")}>
              I have kept it
            </button>
          </div>
        )}
        {c && (
        <Items label="Keys">
          <Row icon="keys" title={<code>•••• {c.key_hint.replace("…", "")}</code>} sub={<p className="sub">{`Since ${fmtTime(c.key_at)}`}</p>} />
          {c.next_hint && (
            <Row icon="keys" tone="warn" title={<code>•••• {c.next_hint.replace("…", "")}</code>} side={<span className="item-tag">New</span>} sub={<p className="sub">We sign with both until your system knows the new one.</p>}>
              <button
                className="small primary"
                disabled={act.busy || !a.can_publish}
                onClick={() =>
                  void sure
                    .confirm({ title: "Stop signing with the old key?", body: "Do this once your system checks with the new one. Otherwise it will refuse our requests.", ok: "Use only the new key" })
                    .then((yes) => (yes ? change("finish", "stop using the old key") : undefined))
                }
              >
                Use only the new key
              </button>
              <button className="small" disabled={act.busy || !a.can_publish} onClick={() => void change("cancel", "drop the new key")}>
                Drop the new key
              </button>
            </Row>
          )}
        </Items>
        )}
        {!c?.next_hint && !closed && (
          <button disabled={act.busy || !a.can_publish} onClick={() => void change("new", c ? "make a new key" : "make your key")} data-testid="app-new-key">
            {c ? "New key" : "Make the key"}
          </button>
        )}
        {!a.can_publish && <p className="hint">Only someone who may publish the app can change its key.</p>}
      </section>

      {day.data && (
        <section aria-labelledby="am-day-h" className="am-part">
          <h2 id="am-day-h">The last 24 hours</h2>
          <dl className="ba-pairs">
            <div>
              <dt>Requests</dt>
              <dd>{day.data.asked.toLocaleString("en-NG")}</dd>
            </div>
            {day.data.asked > 0 && (
              <div>
                <dt>Answered in</dt>
                <dd>{tookWords(day.data.p95_ms)} or less, nearly all</dd>
              </div>
            )}
            <div>
              <dt>Did not work</dt>
              <dd>{day.data.troubles.toLocaleString("en-NG")}</dd>
            </div>
          </dl>
        </section>
      )}
    </>
  );
}

// --- who and trust ---

function TrustTab({ a, d, save, busy, onNow, onTouched }: { a: BizApp; d: AppDoc; save: Save; busy: boolean; onNow: (a: BizApp) => void; onTouched: () => void }) {
  const [f, setF] = useState<AppDoc>(d);
  const act = useAction();
  const sure = useConfirm();
  const [closing, setClosing] = useState(false);
  const closed = a.status === "closed";
  const help = f.help ?? {};
  const sees = f.sees ?? [];
  const trimmed = (s?: string) => s?.trim() || undefined;
  return (
    <>
      {sure.node}
      {(a.status === "live" || a.status === "paused") && (
        <div className="am-note">
          <Icon name="approvals" />
          <p>
            <strong>Checked by Taskiem{a.checked_as ? ` as ${a.checked_as}` : ""}.</strong>
          </p>
        </div>
      )}
      <form
        className="am-form"
        onChange={onTouched}
        onSubmit={(e) => {
          e.preventDefault();
          void save({ ...f, name: f.name.trim(), about: f.about.trim(), help: { phone: trimmed(help.phone), email: trimmed(help.email), hours: trimmed(help.hours) } });
        }}
      >
        <Field label="Your app’s name">
          <input required maxLength={40} value={f.name} onChange={(e) => setF({ ...f, name: e.target.value })} />
        </Field>
        <Field label="The word people type after the slash" hint="Once it is live you can change it once a year. A new word is checked by Taskiem.">
          <input required maxLength={20} autoCapitalize="none" spellCheck={false} value={f.handle} onChange={(e) => setF({ ...f, handle: e.target.value.toLowerCase().replace(/[^a-z0-9]/g, "") })} />
        </Field>
        <Field label="What it does, in one line">
          <input required maxLength={120} value={f.about} onChange={(e) => setF({ ...f, about: e.target.value })} />
        </Field>
        <fieldset className="am-colours">
          <legend>Its colour</legend>
          {a.colours.map((c) => (
            <label key={c}>
              <input type="radio" name="colour" className="sr-only" checked={(f.colour || "green") === c} onChange={() => setF({ ...f, colour: c })} />
              <AppMark name={f.name} colour={c} size={40} />
              <span className="sr-only">{c}</span>
            </label>
          ))}
        </fieldset>
        <WhoFor d={f} set={(who) => (setF({ ...f, for: who }), onTouched())} />
        <fieldset className="am-fields">
          <legend>What it sees of a person</legend>
          <p className="hint">People agree to each when they add your app, and can take any back later, so your system must do without one it is not sent. Ask only for what your service needs. Your system always gets an id of its own for each person.</p>
          {a.sees.map((s) => (
            <label key={s} className="inline">
              <input type="checkbox" checked={sees.includes(s)} onChange={(e) => setF({ ...f, sees: a.sees.filter((x) => (x === s ? e.target.checked : sees.includes(x))) })} /> {seesWord(s)}
            </label>
          ))}
        </fieldset>
        <fieldset className="am-fields">
          <legend>How people reach you</legend>
          <Field label="Phone">
            <input type="tel" value={help.phone ?? ""} onChange={(e) => setF({ ...f, help: { ...help, phone: e.target.value } })} placeholder="+234 803 123 4567" />
          </Field>
          <Field label="Email">
            <input type="email" value={help.email ?? ""} onChange={(e) => setF({ ...f, help: { ...help, email: e.target.value } })} />
          </Field>
          <Field label="When (optional)">
            <input maxLength={80} value={help.hours ?? ""} onChange={(e) => setF({ ...f, help: { ...help, hours: e.target.value } })} placeholder="Monday to Friday, 9 to 5" />
          </Field>
        </fieldset>
        <div className="row-actions">
          <button className="primary" disabled={busy || closed}>
            Save
          </button>
        </div>
      </form>
      {a.can_publish && !closed && (
        <section aria-labelledby="am-stop-h" className="am-part">
          <h2 id="am-stop-h">Pause or close</h2>
          <ErrorBox error={act.error} />
          <div className="row-actions">
            {(a.status === "live" || a.status === "paused") && (
              <button
                disabled={act.busy}
                onClick={() => void act.run(async () => onNow(await post<BizApp>("/v1/app/pause", { paused: a.status === "live" })), a.status === "live" ? "Paused" : "Your app answers again")}
              >
                {a.status === "live" ? "Pause it" : "Start it again"}
              </button>
            )}
            <button className="danger" disabled={act.busy} onClick={() => setClosing(true)}>
              Close it for good
            </button>
          </div>
        </section>
      )}
      {closing && <CloseSheet a={a} word={a.live?.handle ?? d.handle} onClose={() => setClosing(false)} onNow={onNow} />}
    </>
  );
}

function CloseSheet({ a, word: want, onClose, onNow }: { a: BizApp; word: string; onClose: () => void; onNow: (a: BizApp) => void }) {
  const [word, setWord] = useState("");
  const act = useAction();
  const step = useStepUp();
  return (
    <Modal title="Close your app for good?" onClose={onClose} hold={act.busy}>
      {step.modal}
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            onNow(await step.request("close your app for good", (p) => post<BizApp>("/v1/app/close", { handle: word, ...p })));
            onClose();
          }, "Your app is closed");
        }}
      >
        <p>{a.people > 0 ? `${a.people.toLocaleString("en-NG")} ${a.people === 1 ? "person has" : "people have"} it. They are told it is closed. ` : ""}It cannot be opened again.</p>
        <Field label={`Type ${want} to close it`}>
          <input required autoCapitalize="none" spellCheck={false} value={word} onChange={(e) => setWord(e.target.value)} />
        </Field>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Keep it
          </button>
          <button className="danger" disabled={act.busy}>
            Close it
          </button>
        </div>
      </form>
    </Modal>
  );
}

// --- people ---

interface People {
  people: { customer: string; added_at: string; last_used_at?: string; removed_at?: string }[];
  months: { month: string; used: number }[];
  added: number;
  removed: number;
}

const monthWords = (m: string) => new Date(`${m}-15T12:00:00Z`).toLocaleDateString("en-GB", { month: "long", year: "numeric" });

function PeopleTab() {
  const p = useLoad(() => get<People>("/v1/app/people"), []);
  const x = p.data;
  if (!x) return p.error ? <ErrorBox error={p.error} /> : <Skeleton rows={3} />;
  return (
    <>
      <div className="ba-title">
        <span className="ba-figure">{x.added.toLocaleString("en-NG")}</span>
      </div>
      <p className="ba-sub">
        {x.added === 1 ? "person has your app now" : "people have your app now"}
        {x.removed > 0 && ` · ${x.removed.toLocaleString("en-NG")} removed it`}
      </p>
      {x.months.length > 0 && (
        <section aria-labelledby="am-months-h" className="am-part">
          <h2 id="am-months-h">Used it</h2>
          <dl className="ba-pairs">
            {x.months.map((m) => (
              <div key={m.month}>
                <dt>{monthWords(m.month)}</dt>
                <dd>{m.used.toLocaleString("en-NG")}</dd>
              </div>
            ))}
          </dl>
        </section>
      )}
      <section aria-labelledby="am-who-h" className="am-part">
        <h2 id="am-who-h">Who</h2>
        <p className="hint">By the id your own system knows them by. Who pays you again and again is under Repeated payments, by name when they share it with you.</p>
        {x.people.length === 0 ? (
          <p className="hint">Nobody has added it yet.</p>
        ) : (
          <Items label="People">
            {x.people.map((c) => (
              <Row
                key={c.customer}
                icon="members"
                title={<code>{c.customer}</code>}
                sub={<p className="sub">{c.removed_at ? `Removed it ${fmtTime(c.removed_at)}` : c.last_used_at ? `Last used it ${fmtTime(c.last_used_at)}` : `Added it ${fmtTime(c.added_at)}`}</p>}
              />
            ))}
          </Items>
        )}
        {x.people.length >= 200 && <p className="hint">These are the 200 who used it last.</p>}
      </section>
    </>
  );
}

// --- activity ---

/** What people paid in the app, and what their payments still wait for. */
/** "Friday 8 January". */
const stopDay = (at: string) => new Date(at).toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "long" });

/** What people see while the app's system confirms nothing. */
function SlowSeen({ d }: { d: AppDoc }) {
  return (
    <aside className="am-try" aria-labelledby="am-held-h">
      <h2 id="am-held-h">What people see when they try to pay</h2>
      <article className="tk-approval tk-slip ba-card">
        <AppHead c={{ name: d.name, colour: d.colour ?? "" }} />
        <AppSlow name={d.name} />
      </article>
      <p className="hint">They can still pay, or choose Not now.</p>
    </aside>
  );
}

function PaymentsTab({ pays, a, onLook }: { pays: boolean; a: BizApp; onLook: () => void }) {
  const held = a.not_confirming;
  const [open, setOpen] = useState(!!held);
  const [older, setOlder] = useState<AppPayment[]>([]);
  const [more, setMore] = useState<boolean>();
  const act = useAction();
  type Page = { payments: AppPayment[]; more: boolean; unanswered: number };
  const path = (before = "") => `/v1/app/payments?${open ? "open=1&" : ""}${before ? `before=${encodeURIComponent(before)}` : ""}`;
  // An older page of the list before this one is not this list's.
  const turn = useRef(0);
  const first = useLoad(() => {
    turn.current++;
    setOlder([]);
    setMore(undefined);
    return get<Page>(path());
  }, [open]);
  const all = [...(first.data?.payments ?? []), ...older];
  const waiting = first.data?.unanswered ?? 0;
  const askAgain = () =>
    void act.run(async () => {
      await post<{ asked: number }>("/v1/app/payments/ask");
      const p = await get<Page>(path());
      toast(p.unanswered === 0 ? "Your system confirmed them all." : p.unanswered < waiting ? `Your system confirmed ${waiting - p.unanswered}. ${p.unanswered} still wait.` : "Your system still does not confirm them.", p.unanswered < waiting ? "success" : "error");
      onLook();
      first.reload();
    }, false);
  return (
    <>
      {held && (
        <div className="am-note bad" role="status" data-testid="app-held">
          <Icon name="clock" />
          <div>
            <h2>{held.stops_at ? "Your system is not confirming payments" : "Your app has stopped"}</h2>
            <p>
              {held.unanswered === 1 ? "1 payment waits" : `${held.unanswered} payments wait`} for it. The money is in your wallet.{" "}
              {held.stops_at ? "People can still pay, and we tell them it may take longer. This ends with the first payment your system confirms." : "Confirm them, and talk to us to open your app again."}
            </p>
            {held.stops_at && (
              <p>
                <strong>If it confirms none by {stopDay(held.stops_at)}, your app stops.</strong>
              </p>
            )}
          </div>
        </div>
      )}
      {waiting > 0 && (
        <div className="am-waiting">
          <h2>Waiting for your system</h2>
          <button type="button" className="primary" disabled={act.busy} onClick={askAgain} data-testid="app-ask-again">
            {act.busy ? "Asking…" : "Ask it again now"}
          </button>
        </div>
      )}
      {waiting > 0 && !held && (
        <p className="notice" data-testid="app-unanswered">
          {waiting === 1 ? "One payment was" : `${waiting} payments were`} made and your system has not said it has {waiting === 1 ? "it" : "them"}. The money is in your wallet; the {waiting === 1 ? "person waits" : "people wait"} for your answer.
        </p>
      )}
      <label className="inline">
        <input type="checkbox" checked={open} onChange={(e) => setOpen(e.target.checked)} /> Only those your system has not answered
      </label>
      <ErrorBox error={first.error ?? act.error} />
      {!first.data && !first.error && <Skeleton rows={4} />}
      {first.data && all.length === 0 && (
        <p className="hint">{open ? "Your system answered every payment." : pays ? "Nobody was asked to pay yet." : "Nothing yet. To be paid in your app, turn on “People can pay us in it” under Connection."}</p>
      )}
      {all.length > 0 && (
        <Items label="Payments">
          {all.map((p) => {
            const paid = p.state === "paid";
            return (
              <Row
                key={p.payment}
                icon={paid ? (p.answered_at ? "check" : "warn") : "clock"}
                title={p.for}
                testid="app-payment"
                side={<strong>{naira(p.paid_kobo ?? p.amount_kobo)}</strong>}
                sub={
                  <>
                    <div className="sub">
                      {appPaymentWords(p)} · {fmtTime(p.paid_at ?? p.created_at)}
                      {p.how === "transfer" && " · Bank transfer"}
                    </div>
                    <div className="sub">
                      Your number: <code>{p.ref}</code>
                    </div>
                    {paid && !p.answered_at && p.tries > 0 && (
                      <div className="sub">
                        Asked {p.tries === 1 ? "once" : `${p.tries} times`}
                        {p.why && `. ${p.why}`}
                      </div>
                    )}
                    {p.refunds.map((r) => (
                      <div key={r.ref} className="sub">
                        {appRefundWords(r, naira(r.amount_kobo))}
                        {r.reason === "twice" ? ": they paid twice" : r.reason === "wrong_amount" ? ": it was not the amount asked" : r.reason === "late" ? ": they paid after the time was over" : ""}
                      </div>
                    ))}
                  </>
                }
              />
            );
          })}
        </Items>
      )}
      {(more ?? first.data?.more) && (
        <button
          disabled={act.busy}
          onClick={() =>
            void act.run(async () => {
              const mine = turn.current;
              const p = await get<Page>(path(all[all.length - 1]?.payment));
              if (mine !== turn.current) return;
              setOlder((o) => [...o, ...p.payments]);
              setMore(p.more);
            }, false)
          }
        >
          See older
        </button>
      )}
    </>
  );
}

function ActivityTab({ d }: { d: AppDoc }) {
  const [only, setOnly] = useState(false);
  const [older, setOlder] = useState<AppRequest[]>([]);
  const [more, setMore] = useState<boolean>();
  const [open, setOpen] = useState<string>();
  const act = useAction();
  const path = (before = "") => `/v1/app/requests?${only ? "troubles=1&" : ""}${before ? `before=${before}` : ""}`;
  type Page = { requests: AppRequest[]; more: boolean };
  // An older page of the list before this one is not this list's.
  const turn = useRef(0);
  const first = useLoad(() => {
    turn.current++;
    setOlder([]);
    setMore(undefined);
    return get<Page>(path());
  }, [only]);
  const all = [...(first.data?.requests ?? []), ...older];
  return (
    <>
      <label className="inline">
        <input type="checkbox" checked={only} onChange={(e) => setOnly(e.target.checked)} /> Only what went wrong
      </label>
      <ErrorBox error={first.error ?? act.error} />
      {!first.data && !first.error && <Skeleton rows={4} />}
      {first.data && all.length === 0 && <p className="hint">{only ? "Nothing went wrong." : "Nothing was asked yet. Try a command to see it here."}</p>}
      <ul className="am-asked" aria-label="What was asked">
        {all.map((r) => (
          <li key={r.id} data-testid="app-request" data-state={r.state}>
            <button type="button" aria-expanded={open === r.id} onClick={() => setOpen(open === r.id ? undefined : r.id)}>
              <span className="grow">
                <strong>{requestTitle(r, d)}</strong>
                <span className={`ba-row-sub ${r.state === "trouble" || r.state === "unknown" ? "bad" : ""}`}>{requestWords(r)}</span>
              </span>
              <span className="am-when">
                {fmtTime(r.created_at)}
                {!!r.took_ms && <span className="ba-row-sub">{tookWords(r.took_ms)}</span>}
              </span>
            </button>
            {open === r.id && <Asked id={r.id} />}
          </li>
        ))}
      </ul>
      {(more ?? first.data?.more) && (
        <button
          disabled={act.busy}
          onClick={() =>
            void act.run(async () => {
              const mine = turn.current;
              const p = await get<Page>(path(all[all.length - 1]?.id));
              if (mine !== turn.current) return;
              setOlder((o) => [...o, ...p.requests]);
              setMore(p.more);
            }, false)
          }
        >
          See older
        </button>
      )}
    </>
  );
}

/** One thing asked, opened: that is written down, since it is a customer's. */
function Asked({ id }: { id: string }) {
  const r = useLoad(() => get<AppRequest & { input?: unknown; answer?: unknown; kept: boolean; hidden?: boolean }>(`/v1/app/requests/${id}`), [id]);
  const x = r.data;
  if (!x) return r.error ? <ErrorBox error={r.error} /> : <Skeleton rows={1} />;
  return (
    <div className="am-asked-in">
      {x.why && <p>{x.why}</p>}
      <dl className="ba-pairs">
        <div>
          <dt>Our number for it</dt>
          <dd>
            <code>{x.request}</code>
          </dd>
        </div>
        {x.customer && (
          <div>
            <dt>Who asked</dt>
            <dd>
              <code>{x.customer}</code>
            </dd>
          </div>
        )}
      </dl>
      {x.run_id && <Link to={`/runs/${x.run_id}`}>See the workflow’s work</Link>}
      {x.kept ? (
        <>
          {x.input !== undefined && <Raw label="They filled in" value={x.input} />}
          {x.input === undefined && (x.state === "asking" || x.state === "cancelled") && <p className="hint">They have not said yes, so what they filled in is not shown.</p>}
          {x.hidden && <p className="hint">Customers’ details are hidden from you. An owner can let you see them.</p>}
          {x.answer !== undefined && <Raw label="Your system answered" value={notShown(x.answer) ?? x.answer} />}
          <p className="hint">Kept for 7 days so you can find faults. That you opened it is written in your audit log.</p>
        </>
      ) : (
        <p className="hint">What was sent and answered is kept for 7 days only.</p>
      )}
    </div>
  );
}

/** Who can add it: people, each with their own account, and businesses, one
 * account for the whole shop (docs/spec/business-apps.md §14.6). Turning
 * businesses on says what changes for the company's system. */
function WhoFor({ d, set }: { d: AppDoc; set: (who: string[]) => void }) {
  const who = d.for?.length ? d.for : ["people"];
  const shops = who.includes("businesses");
  const row = (id: string, title: string, sub: string) => (
    <div className="am-for">
      <span id={`app-for-${id}`}>
        <b>{title}</b>
        <span className="ba-row-sub">{sub}</span>
      </span>
      <button
        type="button"
        role="switch"
        className="tk-switch"
        aria-checked={who.includes(id)}
        aria-labelledby={`app-for-${id}`}
        // At least one of the two stays on.
        disabled={who.length === 1 && who[0] === id}
        onClick={() => set(["people", "businesses"].filter((x) => who.includes(x) !== (x === id)))}
        data-testid={`app-for-${id}`}
      >
        <span aria-hidden="true" />
      </button>
    </div>
  );
  return (
    <>
      <fieldset className="am-fields">
        <legend>Who can add your app?</legend>
        {row("people", "People", "On their own side, each with their own account.")}
        {row("businesses", "Businesses can use this too", "A shop adds it for its staff, with one account for the shop.")}
      </fieldset>
      {shops && (
        <section className="am-changes" aria-labelledby="am-changes-h" data-testid="app-for-changes">
          <h2 id="am-changes-h">What changes for your system</h2>
          <dl>
            <dt>The customer is the shop</dt>
            <dd>One number for it, whoever asks. Its name and phone, if you ask for them.</dd>
            <dt>You are told who asked</dt>
            <dd>The name of the staff member, and nothing else of theirs.</dd>
            {d.pays && (
              <>
                <dt>Payments may take longer</dt>
                <dd>Some wait for an owner to approve. You hear only once it is paid.</dd>
              </>
            )}
            {d.pin && (
              <>
                <dt>Your own PIN</dt>
                <dd>The same for everyone at the shop.</dd>
              </>
            )}
          </dl>
          <Raw label="What your system gets when a shop asks" value={shopAsks(d)} />
          {who.includes("people") && (
            <div className="am-note">
              <p>Nothing changes for people who have your app already.</p>
            </div>
          )}
        </section>
      )}
    </>
  );
}

/** An example of what comes when a shop asks, as the contract has it. */
function shopAsks(d: AppDoc) {
  const sees = d.sees ?? [];
  return {
    kind: "command",
    command: d.commands[0]?.name ?? "send",
    customer: { id: "cus_4mz8…", type: "business", ...(sees.includes("name") && { name: "Mama Bee Foods" }), ...(sees.includes("phone") && { phone: "+2348031234567" }) },
    asked_by: { id: "mem_7kq2…", name: "Tunde Bello" },
  };
}

/** What came back and could not be shown, kept as it came. */
const notShown = (v: unknown) => (v && typeof v === "object" && "not_shown" in v ? String((v as { not_shown: unknown }).not_shown) : undefined);

function Raw({ label, value, side }: { label: string; value: unknown; side?: ReactNode }) {
  let words = typeof value === "string" ? value : JSON.stringify(value, null, 2);
  if (typeof value === "string") {
    try {
      words = JSON.stringify(JSON.parse(value), null, 2);
    } catch {
      // Not the shape we ask for: shown as it came.
    }
  }
  return (
    <div className="am-raw">
      <p>
        {label}
        {side}
      </p>
      <pre tabIndex={0} aria-label={label}>
        {words}
      </pre>
    </div>
  );
}

const seen = (el: HTMLElement | null) => {
  const row = el?.parentElement;
  if (el && row && row.scrollWidth > row.clientWidth) row.scrollLeft = el.offsetLeft - row.offsetLeft - 16;
};

// --- try it ---

/** What a person would see, asked of the business's test system. */
function TryIt({ a, d, raw, onTried }: { a: BizApp; d: AppDoc; raw: boolean; onTried: () => void }) {
  const own = d.commands.filter((c) => !c.workflow && !c.plan && c.name);
  const first = own.find((c) => c.name === d.home?.command) ?? own[0];
  const [pick, setPick] = useState<string>();
  const [input, setInput] = useState<Record<string, unknown>>();
  const [got, setGot] = useState<AppTry & { command: string; input: Record<string, unknown>; preview: boolean }>();
  const act = useAction();
  const c = own.find((x) => x.name === pick) ?? first;
  const send = (command: string, values: Record<string, unknown>, preview: boolean, full = false) =>
    act.run(async () => {
      const r = await post<AppTry>("/v1/app/try", { command, input: values, preview, ...(full ? { full } : {}) });
      setGot({ ...r, command, input: values, preview });
      onTried();
    }, false);
  const of = (name: string) => own.find((x) => x.name === name);
  const press = (b: AppButton & { command?: string; input?: Record<string, unknown> }) => {
    const to = b.command ? of(b.command) : undefined;
    if (!to) return;
    setPick(to.name);
    setInput(b.input);
    const missing = to.input?.required?.some((k) => b.input?.[k] === undefined);
    // One that needs more is filled in here first.
    if (!missing) void send(to.name, b.input ?? {}, !to.answers_at_once);
  };
  const ran = got ? of(got.command) : undefined;
  const ready = !!a.connection && !!d.connection?.url;
  return (
    <aside className="am-try" aria-labelledby="am-try-h">
      <h2 id="am-try-h">{raw ? "Try a request" : "What people see · test"}</h2>
      {own.length === 0 || !ready || !c ? (
        <p className="hint">
          {own.length === 0 ? "Add a command that your own system answers to try it here. Try one that a workflow answers from its workflow." : "Write your system’s address and make its key under Connection to try it here."}
        </p>
      ) : (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            void send(c.name, input ?? {}, !c.answers_at_once);
          }}
        >
          <div className="am-ask">
            <select
              aria-label="Command to try"
              value={c.name}
              onChange={(e) => {
                setPick(e.target.value);
                setInput(undefined);
              }}
            >
              {own.map((x) => (
                <option key={x.name} value={x.name}>
                  /{d.handle} {x.name}
                </option>
              ))}
            </select>
            <button disabled={act.busy} data-testid="app-try">
              {act.busy ? "Asking…" : "Send"}
            </button>
          </div>
          {c.input && <SchemaForm key={c.name} schema={c.input} value={input} expressions={false} person onChange={setInput} />}
        </form>
      )}
      <ErrorBox error={act.error} />
      {got && (
        <>
          <div className="am-wall">
            <article className="tk-approval tk-slip ba-card" aria-label="What people see" data-testid="app-tried">
              <AppHead c={{ name: d.name, colour: d.colour ?? "" }} big={got.answer?.type === "home"} line={got.preview ? (ran && commandLabel(ran)) : got.answer?.type === "home" ? got.answer.title : undefined} />
              {got.answer?.photo && <p className="ba-sub">With a photo: {got.answer.photo.words}</p>}
              {got.answer ? (
                <AppFacts a={got.answer} onButton={press} busy={act.busy} />
              ) : got.full ? (
                <TriedFull f={got.full} onButton={press} busy={act.busy} />
              ) : got.sorry ? (
                <p className="ba-says">{got.sorry.text}</p>
              ) : got.trouble ? (
                <p className="ba-note">
                  <Icon name="warn" />
                  {d.name} did not answer.
                </p>
              ) : got.more ? (
                <TriedMore more={got.more} name={d.name} />
              ) : (
                <p className="ba-sub">Your system had nothing to say.</p>
              )}
              {got.more ? null : got.preview && !got.trouble && !got.sorry ? (
                <AppButtons all={[{ label: "No" }, { label: "Yes" }]} busy={act.busy} onButton={(b) => (b.label === "Yes" ? void send(got.command, got.input, false) : setGot(undefined))} />
              ) : (
                <AppButtons home={got.answer?.type === "home"} all={got.answer?.buttons ?? got.full?.buttons ?? got.sorry?.buttons ?? []} onButton={press} busy={act.busy} />
              )}
              {got.answer?.open && ran?.answers_at_once && (
                <div className="tk-slip-acts ba-one">
                  <SlipAct disabled={act.busy} what=" its longer answer" onClick={() => void send(got.command, got.input, false, true)}>
                    Open
                  </SlipAct>
                </div>
              )}
            </article>
          </div>
          {got.why && <p className="am-problems one">{got.why}</p>}
          {raw ? (
            <>
              <Raw label="Taskiem asks" value={got.sent} />
              <Raw label="Your system answers" value={got.got || "Nothing came back"} side={<span className={`am-chip ${got.trouble ? "bad" : "good"}`}>{tookWords(got.took_ms)}</span>} />
            </>
          ) : (
            <p className="hint">Press a button to try it. It asks your test system, never the real one when you have both.</p>
          )}
        </>
      )}
    </aside>
  );
}

/** A longer answer, as a person opens it. */
function TriedFull({ f, onButton, busy }: { f: AppFull; onButton: (b: AppButton) => void; busy: boolean }) {
  return (
    <div className="ba-full">
      {f.title && (
        <h3>
          {f.title}
          {f.sub && <span className="ba-row-sub">{f.sub}</span>}
        </h3>
      )}
      {f.sections.map((s, i) => (
        <section key={i}>
          {s.photo && <p className="ba-sub">With a photo: {s.photo.words}</p>}
          <AppFacts a={s} onButton={onButton} busy={busy} />
        </section>
      ))}
    </div>
  );
}

/** What a person would be asked next. A try stops there: the next turn is theirs. */
function TriedMore({ more: m, name }: { more: NonNullable<AppTry["more"]>; name: string }) {
  const choices = m.ask?.field?.choices ?? [];
  if (m.pay)
    return (
      <>
        <p className="ba-says">
          Pay {naira(m.pay.amount_kobo)} to {name}
        </p>
        <dl className="ba-pairs">
          <div>
            <dt>For</dt>
            <dd>{m.pay.for}</dd>
          </div>
          <div>
            <dt>Your number</dt>
            <dd>{m.pay.ref}</dd>
          </div>
        </dl>
        <p className="ba-sub">A try stops here. Nothing is paid.</p>
      </>
    );
  return (
    <>
      <p className="ba-says">{m.ask?.text ?? m.wait?.text ?? (m.pin ? `Enter your ${name} PIN${m.pin.for ? `: ${m.pin.for}` : ""}` : `Bring the account you have with ${name}`)}</p>
      {choices.length > 0 && (
        <ul className="ba-rows">
          {choices.map((x) => (
            <li key={x.value}>
              <span className="ba-row-words">
                <span className="ba-row-title">{x.label}</span>
                {x.sub && <span className="ba-row-sub">{x.sub}</span>}
              </span>
              {x.note && <span className="ba-row-side ba-row-sub">{x.note}</span>}
            </li>
          ))}
        </ul>
      )}
      <p className="ba-sub">{m.wait ? "They are told when you answer." : "A try stops here."}</p>
    </>
  );
}
