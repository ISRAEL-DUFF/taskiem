import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { ApiError, get, post, put } from "../api";
import { Icon } from "../icons";
import { choiceKey, choiceLines, handleFrom, startMakesWords, startYoursWords, type AppBuild, type AppDoc, type AppMakes, type AppStart, type BizApp } from "../lib/appmaker";
import { toast } from "../toast";
import { ErrorBox, errorText, Field, PageHeader, Skeleton, useAction, useLoad } from "../ui";
import { VoiceTextarea } from "../voiceType";

// Making your app (docs/spec/business-apps.md §6.8, §9.6): from a sentence,
// from a ready-made one, or empty. What it makes is shown first, and
// nothing is made before Make the app.

const ICONS: Record<string, string> = { person: "members", money: "bank" };

export function AppBegin({ onMade }: { onMade: (a: BizApp, waiting?: string) => void }) {
  const starts = useLoad(() => get<{ starts: AppStart[]; describe: boolean }>("/v1/app/starts"), []);
  const [goal, setGoal] = useState("");
  const [build, setBuild] = useState<AppBuild>();
  /** A start's id, "build" for the one described, or "" for an empty one. */
  const [picked, setPicked] = useState<string>();
  // What they wrote for it, kept whichever they look at.
  const [wrote, setWrote] = useState<Wrote>({ name: "", about: "", who: {}, choices: {} });
  const act = useAction();
  const misses = useRef(0);
  useEffect(() => {
    if (build?.status !== "running") return;
    const t = setTimeout(
      () =>
        void get<AppBuild>(`/v1/app/builds/${build.id}`).then(
          (b) => {
            setBuild(b);
            misses.current = 0;
            // What they picked meanwhile stays: the one written is offered above.
            if (b.makes && b.problems.length === 0) setPicked((p) => p ?? "build");
          },
          (e: unknown) => {
            // A moment without the network is tried again, not for ever.
            if ((e instanceof ApiError && e.status < 500) || ++misses.current > 5) setBuild({ ...build, status: "failed", error: errorText(e) });
            else setBuild({ ...build });
          },
        ),
      1200,
    );
    return () => clearTimeout(t);
  }, [build]);
  const s = starts.data;
  if (!s) return starts.error ? <ErrorBox error={starts.error} /> : <Skeleton rows={5} />;
  const drafted = build?.makes && build.problems.length === 0 ? build : undefined;
  const start = s.starts.find((x) => x.id === picked);
  const one = (picked === "build" ? build?.id : picked) ?? "";
  const makes: AppMakes | undefined = picked === "build" ? drafted?.makes : start;
  return (
    <>
      <PageHeader title="Make your app" description="People type its word in their Taskiem chat, and get what your business answers." />
      <div className="am-two">
        <div className="am-main">
          {s.describe && (
            <form
              className="am-say"
              onSubmit={(e) => {
                e.preventDefault();
                void act.run(async () => {
                  const r = await post<{ id: string }>("/v1/app/builds", { goal });
                  setPicked((p) => (p === "build" ? undefined : p));
                  setBuild({ id: r.id, status: "running", problems: [] });
                }, false);
              }}
            >
              <Field label="Say what it should do">
                <VoiceTextarea value={goal} rows={3} maxLength={4000} required placeholder="An app for my salon. People book a time, see their booking and cancel it." onChange={(e) => setGoal(e.target.value)} />
              </Field>
              <button className="primary" disabled={act.busy || build?.status === "running" || !goal.trim()}>
                {build ? "Write it again" : "Write it for me"}
              </button>
              {build && (
                <p className={build.status === "failed" ? "error" : "hint"} role="status">
                  {build.status === "running" ? "Writing it. This can take a minute." : build.status === "failed" ? build.error : build.problems[0] ? "We could not make an app of that yet. Say it another way, or start from one below." : build.summary || "It is written. Look at it before you make it."}
                </p>
              )}
              {drafted && picked !== "build" && (
                <button type="button" className="link" onClick={() => setPicked("build")}>
                  See the one we wrote
                </button>
              )}
              <ErrorBox error={act.error} />
            </form>
          )}
          <h2 id="am-starts-h">{s.describe ? "Or start from one" : "Start from one"}</h2>
          <div className="am-starts" role="group" aria-labelledby="am-starts-h">
            {[...s.starts, { id: "", title: "Empty", line: "Write every command yourself", icon: "plus" }].map((x) => (
              <button key={x.id} type="button" aria-pressed={picked === x.id} onClick={() => setPicked(x.id)}>
                <Icon name={ICONS[x.icon] ?? x.icon} />
                <span>
                  <strong>{x.title}</strong>
                  <span className="ba-row-sub">{x.line}</span>
                </span>
              </button>
            ))}
          </div>
        </div>
        {picked !== undefined && (makes || picked === "") && (
          <MakeIt key={one} one={one} wrote={wrote} onWrote={(x) => setWrote((w) => ({ ...w, ...x }))} title={picked === "build" ? "Your app" : (start?.title ?? "Empty")} makes={makes} from={picked === "build" ? { build: build?.id } : { start: picked }} onMade={onMade} />
        )}
      </div>
    </>
  );
}

/** Its name, its word and its line, and for each start who answers and its lists. */
interface Wrote {
  name: string;
  word?: string;
  about: string;
  who: Record<string, string>;
  choices: Record<string, Record<string, string>>;
}

/** What it makes, who answers it, and its name. */
function MakeIt({ one, wrote, onWrote, title, makes: m, from, onMade }: { /** Which it is. */ one: string; wrote: Wrote; onWrote: (x: Partial<Wrote>) => void; title: string; makes?: AppMakes; from: { build?: string; start?: string }; onMade: (a: BizApp, waiting?: string) => void }) {
  const { name, word, about } = wrote;
  const who = wrote.who[one] ?? (m?.system ? "system" : "tables");
  const setWho = (x: string) => onWrote({ who: { ...wrote.who, [one]: x } });
  const choices = wrote.choices[one] ?? Object.fromEntries((m?.asks ?? []).map((a) => [choiceKey(a), a.now.join("\n")]));
  const act = useAction();
  const box = useRef<HTMLElement>(null);
  // Under the choices on a phone: brought to where they look.
  useEffect(() => {
    if (window.matchMedia("(max-width: 1099px)").matches) box.current?.scrollIntoView({ block: "start" });
  }, []);
  const handle = word ?? handleFrom(name);
  const make = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      if (!m) {
        const d: AppDoc = { app: "app/v1", handle, name: name.trim(), about: about.trim(), commands: [] };
        onMade(await put<BizApp>("/v1/app", { document: d, rev: 0 }));
        return;
      }
      const made = await post<{ app: BizApp; waiting?: string }>("/v1/app/start", {
        ...from,
        handle,
        name: name.trim(),
        who,
        choices: Object.fromEntries(Object.entries(choices).map(([k, v]) => [k, choiceLines(v)])),
      });
      toast("Your app is made. Only you see it until you publish it.");
      onMade(made.app, made.waiting);
    }, false);
  };
  return (
    <section ref={box} className="am-try am-make" aria-labelledby="am-make-h" data-testid="app-make">
      <h2 id="am-make-h">{title}</h2>
      {m && (
        <>
          <p className="hint">What it makes. You change anything after.</p>
          <ul className="am-list">
            {m.commands.map((c) => (
              <li key={c.name}>
                <span>
                  <strong>{c.title}</strong>
                  <span className="ba-row-sub">{c.about}</span>
                </span>
                <span className={`am-chip ${c.reads ? "good" : "warn"}`}>{c.reads ? "Answers at once" : "Asks yes"}</span>
              </li>
            ))}
          </ul>
        </>
      )}
      <form className="am-form" onSubmit={make}>
        {m && !m.system && (
          <fieldset className="am-who">
            <legend>Who answers</legend>
            <label>
              <input type="radio" name="am-who" checked={who === "tables"} onChange={() => setWho("tables")} />
              <span>
                <strong>Taskiem, from a table</strong>
                <span className="ba-row-sub">
                  {startMakesWords(m)} {startYoursWords(m)}
                </span>
              </span>
            </label>
            <label>
              <input type="radio" name="am-who" checked={who === "system"} onChange={() => setWho("system")} />
              <span>
                <strong>Our own system</strong>
                <span className="ba-row-sub">You give its address next.</span>
              </span>
            </label>
          </fieldset>
        )}
        {m?.system && (
          <div className="am-note">
            <Icon name="connections" />
            <p>Your own system answers this one, because it holds other people’s money. You give its address next. No system yet? See <Link to="/app/developers">how to connect one</Link>.</p>
          </div>
        )}
        {m?.asks.map((a) => (
          <Field key={choiceKey(a)} label={a.title} hint="One on each line.">
            <textarea required rows={3} value={choices[choiceKey(a)] ?? ""} onChange={(e) => onWrote({ choices: { ...wrote.choices, [one]: { ...choices, [choiceKey(a)]: e.target.value } } })} />
          </Field>
        ))}
        <Field label="Your app’s name">
          <input required maxLength={40} value={name} onChange={(e) => onWrote({ name: e.target.value })} />
        </Field>
        <Field label="The word people type after the slash" hint={`They type /${handle || "yourname"}. Small letters and digits, no spaces.`}>
          <input required maxLength={20} autoCapitalize="none" spellCheck={false} value={handle} onChange={(e) => onWrote({ word: e.target.value.toLowerCase().replace(/[^a-z0-9]/g, "") })} />
        </Field>
        {!m && (
          <Field label="What it does, in one line">
            <input required maxLength={120} value={about} onChange={(e) => onWrote({ about: e.target.value })} />
          </Field>
        )}
        <ErrorBox error={act.error} />
        <button className="primary" disabled={act.busy}>
          {act.busy ? "Making it…" : "Make the app"}
        </button>
      </form>
    </section>
  );
}
