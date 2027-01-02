import { useEffect, useState, type FormEvent, type ReactNode } from "react";
import { Link, useNavigate } from "react-router-dom";
import { get, post } from "../api";
import { Icon } from "../icons";
import { useMediaQuery } from "../kit";
import type { AppDoc, BizApp } from "../lib/appmaker";
import {
  bizPaymentWords,
  bizPays,
  bizStands,
  dayBefore,
  firstPriceDay,
  homePhone,
  ownRef,
  peopleCount,
  repeatAt,
  shortWho,
  whoPays,
  type AppAgreement,
  type BizAgreement,
  type BizPlan,
  type BizPlanPrice,
  type BizRepeats,
} from "../lib/apprepeat";
import { appDay } from "../lib/bizapps";
import { lagosDay } from "../lib/bookings";
import { faceClass, faceLetters, titleClass } from "../lib/face";
import { dateLabel, naira, toKobo } from "../lib/invoices";
import { useLeaveWarning } from "../lib/leave";
import { toast } from "../toast";
import { ErrorBox, Field, Modal, Skeleton, useAction, useLoad } from "../ui";
import { PriceAsked } from "./BizAppRepeat";
import { useConfirm } from "./ConfirmSheet";

// Your app › Repeated payments, who pays (docs/spec/business-apps.md §14.5,
// "The company's screens"): each person by the name they share or the
// company's own number, a new price for a plan or for one of them with what
// they will read, what each answered, and one person's payments with the way
// to end them.

const today = () => lagosDay(new Date().toISOString());
const WHY_MOST = 60;

/** The list, asked as it is shown: 50 at a time. */
function useRepeats(query: Record<string, string>) {
  const path = (before?: string) => `/v1/app/agreements?${new URLSearchParams({ ...Object.fromEntries(Object.entries(query).filter(([, v]) => v)), ...(before ? { before } : {}) })}`;
  const key = path();
  const first = useLoad(() => get<BizRepeats>(key).then((r) => ({ key, r })), [key]);
  const [older, setOlder] = useState<{ key: string; all: BizAgreement[]; more: boolean }>();
  const act = useAction();
  const mine = older?.key === key ? older : undefined;
  // The counts stay as another list is asked for; its rows do not.
  const fresh = first.data?.key === key;
  const rows = fresh ? [...(first.data?.r.agreements ?? []), ...(mine?.all ?? [])] : undefined;
  const more = fresh && (mine ? mine.more : !!first.data?.r.more);
  return {
    page: first.data?.r,
    rows,
    error: first.error ?? act.error,
    older: more ? (
      <button
        className="rp-more"
        disabled={act.busy}
        onClick={() =>
          void act.run(async () => {
            const p = await get<BizRepeats>(path(rows?.at(-1)?.agreement));
            setOlder({ key, all: [...(mine?.all ?? []), ...p.agreements], more: p.more });
          }, false)
        }
      >
        See older
      </button>
    ) : null,
  };
}

function Chips<T extends string>({ label, of, on, onPick }: { label: string; of: [T, string, number | undefined][]; on: T; onPick: (v: T) => void }) {
  return (
    <div className="rp-chips" role="group" aria-label={label}>
      {of.map(([v, words, n]) => (
        <button key={v} type="button" aria-pressed={v === on} onClick={() => onPick(v)}>
          {words} {(n ?? 0).toLocaleString("en-NG")}
        </button>
      ))}
    </div>
  );
}

const Crumb = ({ to, children }: { to: string; children: string }) => (
  <p className="crumbs">
    <Link to={to} aria-label={`Back to ${children}`}>
      {children}
    </Link>
  </p>
);

// --- who pays ---

/** How a plan stands: how many pay it, its price, and a new one asked for. */
export function PlanStands({ p, of, can }: { p?: BizPlan; of: string; can: boolean }) {
  const x = p?.price;
  return (
    <>
      <span className="rp-count">{p ? peopleCount(p.paying) : "Nobody yet"}</span>
      {can && p && (
        <Link className="button rp-change" to={repeatAt("price", p.plan)}>
          <span>
            Change<span className="rp-wide"> the price</span>
            <span className="sr-only">: {of}</span>
          </span>
        </Link>
      )}
      {p && x && (
        <p className="rp-asked">
          {x.lower ? (
            <>
              {naira(x.amount_kobo)} from {appDay(x.from)}
            </>
          ) : (
            <Link to={repeatAt("answers", p.plan)}>
              {x.agreed.toLocaleString("en-NG")} of {peopleCount(x.agreed + x.waiting + x.no)} agreed to {naira(x.amount_kobo)}, from {appDay(x.from)}
            </Link>
          )}
        </p>
      )}
    </>
  );
}

type Shown = "active" | "unpaid" | "ended";

/** Who pays, the newest first. */
export function WhoPays({ can }: { can: boolean }) {
  const [shown, setShown] = useState<Shown>("active");
  const [typed, setTyped] = useState("");
  const [q, setQ] = useState("");
  useEffect(() => {
    const t = window.setTimeout(() => setQ(typed.trim()), 300);
    return () => window.clearTimeout(t);
  }, [typed]);
  const { page, rows, error, older } = useRepeats({ status: shown, q });
  const none = !!page && page.active + (page.ended ?? 0) === 0;
  return (
    <section aria-labelledby="rp-who-h" className="rp-who">
      <div className="rp-top">
        <h2 id="rp-who-h">Who pays</h2>
        {!none && <input type="search" aria-label="Find who pays" placeholder="Name, phone or your number" maxLength={80} value={typed} onChange={(e) => setTyped(e.target.value)} />}
      </div>
      <ErrorBox error={error} />
      {none ? (
        <p className="hint">Nobody yet.</p>
      ) : (
        <>
          {page && (
            <Chips<Shown>
              label="Which"
              on={shown}
              onPick={setShown}
              of={[
                ["active", "Paying", page.active],
                ["unpaid", "Not paid", page.unpaid],
                ["ended", "Ended", page.ended],
              ]}
            />
          )}
          {!rows && !error && <Skeleton rows={4} />}
          {rows && rows.length === 0 && (
            <p className="hint" role="status">
              {q ? "Nobody here by that name, phone or number." : shown === "unpaid" ? "Everyone’s last payment was made." : "Nobody."}
            </p>
          )}
          {rows && rows.length > 0 && (
            <>
              <p className="rp-row rp-heads" aria-hidden="true">
                <span>Who</span>
                <span>Pays</span>
                <span>How it stands</span>
              </p>
              <ul className="rp-rows" aria-label="Who pays">
                {rows.map((g) => (
                  <li key={g.agreement} data-testid="app-agreed">
                    {can ? (
                      <Link className="rp-row" to={repeatAt("pays", g.agreement)}>
                        <PaysRow g={g} />
                        <Icon name="chevron" />
                      </Link>
                    ) : (
                      <div className="rp-row">
                        <PaysRow g={g} />
                      </div>
                    )}
                  </li>
                ))}
              </ul>
              {older}
            </>
          )}
        </>
      )}
    </section>
  );
}

function PaysRow({ g }: { g: BizAgreement }) {
  const s = bizStands(g), ref = ownRef(g);
  return (
    <>
      <span className="rp-name">
        <strong>{whoPays(g)}</strong>
        <span className="rp-sub">
          <span className="rp-wide">{[g.for, g.name ? ref : "did not share a name"].filter(Boolean).join(" · ")}</span>
          {/* On a phone: how it stands, in the place of what it is for. */}
          <span className={`rp-narrow${s.bad ? " warn" : ""}`}>{s.bad ? s.words : [g.name && ref, s.words].filter(Boolean).join(" · ")}</span>
        </span>
      </span>
      <span className="rp-pays">
        <span className="rp-wide">{bizPays(g)}</span>
        <span className="rp-narrow">{bizPays({ ...g, every: "" }).replace(/ a $/, "")}</span>
      </span>
      <span className={`rp-stands rp-wide${s.bad ? " warn" : ""}`}>{s.words}</span>
    </>
  );
}

// --- a new price ---

/** Why the price people who join see cannot be changed here; "" when it can. */
function joinersNot(a: BizApp, d: AppDoc, plan: string): string {
  if (!(d.plans ?? []).some((p) => p.name === plan)) return "People who join are not offered this plan any more.";
  if (!a.can_publish) return "People who join still see the old price. Someone who may publish your app can change it.";
  if (a.git) return `People who join still see the old price, until you change it in ${a.git.path}.`;
  if (a.waiting || a.some) return "Another version of your app is waiting, or is with some people first. Until that is done, people who join see the old price.";
  if (!a.live) return "Your app is not live, so nobody can join.";
  return "";
}

function PriceForm({ a, d, of, onNow }: { a: BizApp; d: AppDoc; of: string; onNow: (a: BizApp) => void }) {
  const one = of.startsWith("agr_");
  const go = useNavigate();
  const wide = useMediaQuery("(min-width: 1100px)");
  const got = useLoad(
    (): Promise<{ g?: BizAgreement; p?: BizPlan }> =>
      one
        ? get<BizAgreement>(`/v1/app/agreements/${encodeURIComponent(of)}`).then((g) => ({ g }))
        : get<BizRepeats>(`/v1/app/agreements?plan=${encodeURIComponent(of)}`).then((r) => ({ p: r.plans?.find((x) => x.plan === of) })),
    [of],
  );
  const first = firstPriceDay(today());
  const [price, setPrice] = useState("");
  const [from, setFrom] = useState(first);
  const [why, setWhy] = useState("");
  const [now, setNow] = useState(true);
  const [joiners, setJoiners] = useState(true);
  const [seen, setSeen] = useState(false);
  const [tried, setTried] = useState(false);
  const act = useAction();
  useLeaveWarning(!!(price || why) && !act.busy, "Leave without asking for the new price?");
  const back = one ? repeatAt("pays", of) : repeatAt();
  if (!got.data)
    return (
      <>
        <Crumb to={back}>{one ? "Their payments" : "Repeated payments"}</Crumb>
        {got.error ? <ErrorBox error={got.error} /> : <Skeleton rows={4} />}
      </>
    );
  const { g, p } = got.data;
  const t = g ?? p;
  if (!t || g?.status === "ended")
    return (
      <>
        <Crumb to={back}>{one ? "Their payments" : "Repeated payments"}</Crumb>
        <h1>Change the price</h1>
        <p className="hint">{g ? "This has ended, so its price cannot change." : "Nobody pays this plan now. Open it under Plans to change what people who join see."}</p>
      </>
    );
  const kobo = toKobo(price);
  const pays = t.amount_kobo; // none when they do not all pay the same
  const not = one ? "one" : joinersNot(a, d, of);
  const asksNow = one || now, asksNext = !not && joiners;
  const less = !!kobo && !!pays && kobo < pays;
  const up = t.by === "ask" ? "Up to " : "";
  const who = g ? shortWho(g) || "them" : peopleCount(p?.paying ?? 0);
  const late = asksNow && (!from || from < first);
  const wrong = !kobo || kobo < 100 ? "Write the new price, in naira." : one && kobo === pays ? "They pay that now." : "";
  const nobody = !asksNow && !asksNext;
  const submit = (e: FormEvent) => {
    e.preventDefault();
    setTried(true);
    if (wrong || late || nobody || !kobo) return;
    void act.run(async () => {
      const out = await post<{ asked: number; lower: number; joiners?: boolean }>("/v1/app/agreements/price", {
        ...(one ? { agreement: of } : { plan: of, who: asksNow && asksNext ? "both" : asksNow ? "now" : "joiners" }),
        amount_kobo: kobo,
        ...(asksNow ? { from, why: why.trim() } : {}),
      });
      toast(out.asked > 0 ? `Asked ${one ? who : peopleCount(out.asked)}` : out.lower > 0 ? `${one ? who : peopleCount(out.lower)} will be told` : out.joiners ? `People who join see ${naira(kobo)}` : "Nothing changed: they have that price already");
      // What the plan costs changed in the app itself.
      if (out.joiners) onNow(await get<BizApp>("/v1/app"));
      setPrice("");
      setWhy("");
      go(out.asked > 0 && !one ? repeatAt("answers", of) : back, { replace: true });
    }, false);
  };
  const shown: AppAgreement = {
    id: "",
    handle: d.handle,
    app: d.name,
    colour: d.colour,
    for: t.for,
    to: d.name,
    by: t.by,
    amount_kobo: pays ?? 0,
    every: t.every,
    often: "",
    state: "agreed",
    last: "",
    price: { amount_kobo: kobo || 0, from: from || first, before: dayBefore(from || first), why: why.trim() || undefined, ...(less ? { agreed: true } : {}) },
  };
  const preview = (
    <>
      {kobo ? (
        <div className="am-wall">
          <p className="rp-day">{appDay(today())}</p>
          <article className="tk-approval tk-slip ba-card" data-testid="app-price-seen">
            <PriceAsked g={shown} />
          </article>
        </div>
      ) : (
        <p className="hint">Write the new price to see it here.</p>
      )}
      <p className="hint">A lower price needs no answer: they are only told.</p>
    </>
  );
  return (
    <div className="am-two rp-price">
      <div>
        <Crumb to={back}>{g ? whoPays(g) : "Repeated payments"}</Crumb>
        <h1>Change the price</h1>
        <p className="rp-lead">
          {t.for} · {g ? `pays ${bizPays(g)}` : pays ? `${who} ${p?.paying === 1 ? "pays" : "pay"} ${up.toLowerCase()}${naira(pays)} a ${t.every}` : who}
        </p>
        <form className="am-form" onSubmit={submit} noValidate>
          <div className="rp-two">
            <Field label={t.by === "ask" ? "New most, in naira" : "New price, in naira"}>
              <input inputMode="decimal" autoComplete="off" className="rp-amount" value={price} placeholder={pays ? naira(pays).replace("₦", "") : ""} onChange={(e) => setPrice(e.target.value)} aria-invalid={tried && !!wrong} aria-describedby={tried && wrong ? "rp-wrong" : undefined} />
            </Field>
            {asksNow && (
              <Field label="From">
                <input type="date" min={first} value={from} onChange={(e) => setFrom(e.target.value)} aria-invalid={tried && late} aria-describedby="rp-from" />
              </Field>
            )}
          </div>
          {tried && wrong && (
            <p className="error" id="rp-wrong" role="alert">
              {wrong}
            </p>
          )}
          {asksNow && (
            <p className={late ? "hint warn" : "hint"} id="rp-from">
              At least 7 days from today, so people have time to answer.
            </p>
          )}
          {asksNow && (
            <Field label="Why? (optional)" hint="They see these words, and your name.">
              <input maxLength={WHY_MOST} value={why} onChange={(e) => setWhy(e.target.value)} />
            </Field>
          )}
          {!one && (
            <fieldset className="am-who">
              <legend>Who</legend>
              <label>
                <input type="checkbox" checked={now} onChange={(e) => setNow(e.target.checked)} />
                <span>
                  <strong>{p?.paying === 1 ? "The 1 person who pays now" : `The ${who} who pay now`}</strong>
                  {less ? `They are told, and pay less from ${appDay(from || first)}.` : `Each one is asked. Someone who doesn’t agree by ${appDay(from || first)} stops paying.`}
                </span>
              </label>
              {not ? (
                <p className="hint">{not}</p>
              ) : (
                <label>
                  <input type="checkbox" checked={joiners} onChange={(e) => setJoiners(e.target.checked)} />
                  <span>
                    <strong>People who join from now on</strong>
                    They see {kobo ? naira(kobo) : "the new price"} from the start.
                  </span>
                </label>
              )}
              {tried && nobody && (
                <p className="error" role="alert">
                  Tick who the new price is for.
                </p>
              )}
            </fieldset>
          )}
          {!wide && asksNow && (
            <button type="button" className="link rp-see" onClick={() => setSeen(true)}>
              See what they get
            </button>
          )}
          <ErrorBox error={act.error} />
          <div className="row-actions rp-acts">
            <Link className="button" to={back}>
              Cancel
            </Link>
            <button className="primary" disabled={act.busy} data-testid="app-price-ask">
              {act.busy ? "One moment…" : !asksNow ? "Change the price" : `${less ? "Tell" : "Ask"} ${who}`}
            </button>
          </div>
        </form>
      </div>
      {wide && asksNow && (
        <aside className="am-try" aria-labelledby="rp-seen-h">
          <h2 id="rp-seen-h">What {one ? "they see" : "each of them sees"}</h2>
          {preview}
        </aside>
      )}
      {seen && !wide && (
        <Modal title={one ? "What they see" : "What each of them sees"} onClose={() => setSeen(false)}>
          {preview}
          <div className="row-actions">
            <button type="button" onClick={() => setSeen(false)}>
              Close
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}

/** Asks first, then keeps the old price: a plan's, or one person's. */
function useKeep(onDone: () => void): { keep: (of: { plan?: string; agreement?: string }, x: Pick<BizPlanPrice, "amount_kobo" | "was_kobo">, body: string) => void; node: ReactNode; busy: boolean; error: unknown } {
  const sure = useConfirm();
  const act = useAction();
  return {
    busy: act.busy,
    error: act.error,
    node: sure.node,
    keep: (of, x, body) =>
      void (async () => {
        if (!(await sure.confirm({ title: `Keep ${naira(x.was_kobo)}?`, body, ok: "Keep the old price", cancel: "Go back" }))) return;
        await act.run(async () => {
          await post("/v1/app/agreements/price/keep", of);
          onDone();
        }, `${naira(x.was_kobo)} stays`);
      })(),
  };
}

// --- what they answered ---

type Answer = "waiting" | "agreed" | "no";

function Answers({ d, plan, can }: { d: AppDoc; plan: string; can: boolean }) {
  const go = useNavigate();
  const [shown, setShown] = useState<Answer>("waiting");
  const { page, rows, error, older } = useRepeats({ plan, answer: shown });
  const back = repeatAt();
  const { keep, node, busy, error: unkept } = useKeep(() => go(back, { replace: true }));
  const p = page?.plans?.find((x) => x.plan === plan);
  const x = p?.price;
  if (!page)
    return (
      <>
        <Crumb to={back}>Repeated payments</Crumb>
        {error ? <ErrorBox error={error} /> : <Skeleton rows={5} />}
      </>
    );
  if (!p || !x || x.lower)
    return (
      <>
        <Crumb to={back}>Repeated payments</Crumb>
        <h1 className={titleClass(p?.for ?? "")}>{p?.for ?? "Repeated payment"}</h1>
        <p className="hint">{x ? `The new price is lower, ${naira(x.amount_kobo)} from ${appDay(x.from)}, so there is nothing to answer.` : "No new price waits for an answer."}</p>
      </>
    );
  const up = p.by === "ask" ? "up to " : "";
  const parts: [Answer, number, string, string][] = [
    ["agreed", x.agreed, `agreed${" "}`, `to ${naira(x.amount_kobo)}`],
    ["waiting", x.waiting, x.waiting === 1 ? "has not answered" : "have not answered", ""],
    ["no", x.no, "said no", ""],
  ];
  const joins = d.plans?.find((y) => y.name === plan)?.amount_kobo === x.amount_kobo;
  const old = can && (
    <button
      type="button"
      className="rp-keep"
      disabled={busy}
      onClick={() => keep({ plan }, x, `Everyone who was asked is told that they pay ${naira(x.was_kobo)} as before${x.agreed > 0 ? ", those who agreed too" : ""}.${joins ? ` People who join still see ${naira(x.amount_kobo)}: open the plan to change it.` : ""}`)}
    >
      Keep the old price
    </button>
  );
  return (
    <>
      {node}
      <Crumb to={back}>Repeated payments</Crumb>
      <div className="rp-top">
        <h1 className={titleClass(p.for)}>{p.for}</h1>
        {old}
      </div>
      <p className="rp-lead">
        New price: {up}
        {naira(x.was_kobo)} to {naira(x.amount_kobo)} a {p.every}, from {appDay(x.from)}
      </p>
      <ErrorBox error={unkept} />
      <div className="rp-bar" aria-hidden="true">
        {parts.map(([k, n]) => n > 0 && <i key={k} data-answer={k} style={{ flexGrow: n }} />)}
      </div>
      <ul className="rp-counts" aria-label="Answers">
        {parts.map(([k, n, words, wide]) => (
          <li key={k} data-answer={k}>
            <strong>{n.toLocaleString("en-NG")}</strong>{" "}
            <span>
              {words}
              {wide && <span className="rp-wide">{wide}</span>}
            </span>
          </li>
        ))}
      </ul>
      <p className="rp-note">
        <strong>On {appDay(x.from)}, at 9:00 in the morning,</strong> the payments of everyone who has not agreed end. Until then they pay {naira(x.was_kobo)}, and can still change their answer.
      </p>
      <section aria-labelledby="rp-answers-h" className="rp-who">
        <div className="rp-top">
          <h2 id="rp-answers-h">Answers</h2>
          <Chips<Answer>
            label="Which answers"
            on={shown}
            onPick={setShown}
            of={[
              ["waiting", "Not answered", x.waiting],
              ["agreed", "Agreed", x.agreed],
              ["no", "Said no", x.no],
            ]}
          />
        </div>
        <ErrorBox error={error} />
        {!rows && !error && <Skeleton rows={4} />}
        {rows && rows.length === 0 && <p className="hint">{shown === "waiting" ? "Everyone has answered." : "Nobody."}</p>}
        {rows && rows.length > 0 && (
          <>
            <p className="rp-row rp-heads rp-answer" aria-hidden="true">
              <span>Who</span>
              <span>Phone</span>
              <span>Asked</span>
            </p>
            <ul className="rp-rows" aria-label="Who answered so">
              {rows.map((g) => {
                const asked = g.price_asked_at ? appDay(lagosDay(g.price_asked_at)) : "";
                const row = (
                  <>
                    <span className="rp-name">
                      <strong>{whoPays(g)}</strong>
                      <span className="rp-sub">
                        <span className="rp-wide">{g.name ? ownRef(g) : g.phone ? "did not share a name" : "did not share a name or phone"}</span>
                        <span className="rp-narrow">{[g.name && ownRef(g), asked && `asked ${asked}`].filter(Boolean).join(" · ")}</span>
                      </span>
                    </span>
                    <span className="rp-wide">{g.phone ? homePhone(g.phone) : <span className="rp-sub">Not shared</span>}</span>
                    <span className="rp-wide rp-sub">{asked || "Soon"}</span>
                  </>
                );
                return (
                  <li key={g.agreement} data-testid="app-answer">
                    {can ? (
                      <Link className="rp-row rp-answer" to={repeatAt("pays", g.agreement)}>
                        {row}
                      </Link>
                    ) : (
                      <div className="rp-row rp-answer">{row}</div>
                    )}
                  </li>
                );
              })}
            </ul>
            {older}
          </>
        )}
      </section>
    </>
  );
}

// --- one person ---

function OnePays({ of }: { of: string }) {
  const got = useLoad(() => get<BizAgreement>(`/v1/app/agreements/${encodeURIComponent(of)}`), [of]);
  const [ended, setEnded] = useState<BizAgreement>();
  const [ending, setEnding] = useState(false);
  const act = useAction();
  const { keep, node, busy, error: unkept } = useKeep(got.reload);
  const g = ended?.agreement === of ? ended : got.data;
  if (!g)
    return (
      <>
        <Crumb to={repeatAt()}>Repeated payments</Crumb>
        {got.error ? <ErrorBox error={got.error} /> : <Skeleton rows={5} />}
      </>
    );
  const who = whoPays(g), short = shortWho(g), ref = ownRef(g), s = bizStands(g);
  const on = g.status === "active";
  const next = g.next && g.next.status !== "skipped" ? g.next : undefined;
  const x = g.price;
  const higher = !!x && x.amount_kobo > g.amount_kobo;
  const all = (g.payments ?? []).filter((p) => p.status !== "planned" && p.status !== "told");
  const whose = short ? `${short}’s` : "these";
  const end = () =>
    void act.run(async () => {
      setEnded(await post<BizAgreement>(`/v1/app/agreements/${encodeURIComponent(of)}/end`, {}));
      setEnding(false);
    }, "Ended. We told them");
  return (
    <>
      {node}
      <Crumb to={repeatAt()}>Repeated payments</Crumb>
      <div className="rp-top rp-person">
        <span className={`list-icon ${faceClass(who)}`} aria-hidden="true">
          {faceLetters(who)}
        </span>
        <div>
          <h1 className={titleClass(who)}>{who}</h1>
          <p className="rp-lead">{[g.for, g.name ? ref && `your number ${ref}` : "did not share a name", g.phone && homePhone(g.phone)].filter(Boolean).join(" · ")}</p>
        </div>
        {on && (
          <Link className="button" to={repeatAt("price", g.agreement)}>
            Change the price
          </Link>
        )}
      </div>
      <ErrorBox error={unkept} />
      <dl className="rp-facts">
        <div>
          <dt>{on ? "Pays" : "Paid"}</dt>
          <dd>{bizPays(g)}</dd>
        </div>
        <div>
          <dt>{on ? "Next" : "Ended"}</dt>
          <dd className={s.bad ? "warn" : undefined}>{!on ? (g.ended_at ? appDay(lagosDay(g.ended_at)) : "") : s.bad ? s.words : next ? appDay(next.on) : g.by === "ask" ? "When your system asks" : g.next ? `${appDay(g.next.on)} is skipped` : "None"}</dd>
        </div>
        <div>
          <dt>Until</dt>
          <dd>{dateLabel(g.last)}</dd>
        </div>
        <div>
          <dt>Paid so far</dt>
          <dd>{naira(g.paid_kobo)}</dd>
        </div>
      </dl>
      {!on && <p className="rp-note">{s.words}. Nothing more is taken.</p>}
      {on && x && (
        <p className="rp-note">
          <strong>
            {naira(x.amount_kobo)} from {appDay(x.from)}:
          </strong>{" "}
          {!higher ? "lower, so they need not answer." : x.agreed ? "they agreed." : `${x.agreed === false ? "they said no" : "they have not answered"}. Without a yes, their payments end after ${appDay(x.before)}.`}{" "}
          {higher && (
            <button type="button" className="link" disabled={busy} onClick={() => keep({ agreement: g.agreement }, { amount_kobo: x.amount_kobo, was_kobo: g.amount_kobo }, `We tell them that they pay ${naira(g.amount_kobo)} as before.`)}>
              Keep the old price
            </button>
          )}
        </p>
      )}
      <section aria-labelledby="rp-payments-h" className="rp-who">
        <h2 id="rp-payments-h">Payments</h2>
        {all.length === 0 ? (
          <p className="hint">None yet.</p>
        ) : (
          <ul className="rp-rows" aria-label="Payments">
            {all.map((d) => {
              const w = bizPaymentWords(d, short);
              return (
                <li key={`${d.ref}${d.on}`} className="rp-pay" data-testid="app-one-payment">
                  <span>{appDay(d.on)}</span>
                  <strong>{naira(d.amount_kobo)}</strong>
                  <span>
                    <span className={w.tone ? `rp-word ${w.tone}` : "rp-sub"}>{w.word}</span>
                    {w.rest && <span className="rp-sub"> · {w.rest}</span>}
                  </span>
                </li>
              );
            })}
          </ul>
        )}
      </section>
      {on && (
        <div className="rp-end">
          <button type="button" className="link danger" onClick={() => (act.clear(), setEnding(true))} data-testid="app-end">
            End {whose} payments
          </button>
          <p className="hint">Nothing more is taken. It does not give any money back.</p>
        </div>
      )}
      <p className="hint rp-ours">
        {g.untold && <>Your system has not answered us about this{g.untold.why ? `: ${g.untold.why}` : ""}. </>}
        Our number for it: <code className="am-number">{g.agreement}</code>
      </p>
      {ending && (
        <Modal title={`End ${whose} payments?`} onClose={() => setEnding(false)} hold={act.busy}>
          <p>
            {bizPays(g)} stops now.{next && ` The payment on ${appDay(next.on)} will not be taken.`}
          </p>
          <dl className="ba-pairs">
            <div>
              <dt>Paid so far</dt>
              <dd>{naira(g.paid_kobo)}, kept</dd>
            </div>
            <div>
              <dt>To start again</dt>
              <dd>{short || "They"} must agree again</dd>
            </div>
          </dl>
          <p className="hint">We tell {short || "them"}. To give money back, refund a payment under Payments.</p>
          <ErrorBox error={act.error} />
          <div className="row-actions">
            <button type="button" disabled={act.busy} onClick={() => setEnding(false)}>
              Keep them
            </button>
            <button type="button" className="danger" disabled={act.busy} onClick={end} data-testid="app-end-yes">
              {act.busy ? "One moment…" : "End the payments"}
            </button>
          </div>
        </Modal>
      )}
    </>
  );
}

/** One of those pages, by its address; nothing when it is none of them. */
export function RepeatPage({ a, d, params, onNow }: { a: BizApp; d: AppDoc; params: URLSearchParams; onNow: (a: BizApp) => void }) {
  const price = params.get("price"), answers = params.get("answers"), pays = params.get("pays");
  return <div className="rp-page">{price ? <PriceForm key={price} a={a} d={d} of={price} onNow={onNow} /> : answers ? <Answers key={answers} d={d} plan={answers} can={!!a.can_answer} /> : pays ? <OnePays key={pays} of={pays} /> : null}</div>;
}
export const isRepeatPage = (params: URLSearchParams) => params.get("tab") === "plans" && ["price", "answers", "pays"].some((k) => params.get(k));
