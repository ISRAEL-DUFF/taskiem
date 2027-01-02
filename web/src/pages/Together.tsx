import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { ApiError, get, post, postOnce, put, upload } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { KitEmpty, KitField, KitLoading, Pill, Sheet } from "../kit";
import { groupFileURL, type GroupMember } from "../lib/groups";
import { naira, toKobo } from "../lib/invoices";
import { clock } from "../lib/linkchat";
import type { NameAnswer } from "../lib/paymessage";
import type { BankList } from "../lib/saved";
import {
  dayAfter,
  lagosDay,
  MONTHS,
  TOGETHER_MOST_FLATS,
  togetherAskBody,
  togetherBackWords,
  togetherCareful,
  togetherCount,
  togetherDay,
  togetherEach,
  togetherHomes,
  togetherIcon,
  togetherKept,
  togetherLabels,
  togetherLeft,
  togetherLike,
  togetherMine,
  togetherNames,
  togetherOver,
  togetherPayers,
  togetherPlaceOf,
  togetherSays,
  togetherShares,
  togetherStamp,
  togetherUnder,
  togetherUnitsPlace,
  togetherWhatsFor,
  togetherWhere,
  togetherWho,
  togetherWrong,
  type GroupMoney,
  type GroupUnits,
  type Together,
  type TogetherHome,
} from "../lib/together";
import { ErrorBox, fmtTime, useAction, useLoad } from "../ui";
import { ChatAvatar } from "./ChatAvatar";
import { useConfirm } from "./ConfirmSheet";
import { BankPicker } from "./PaySheet";
import { livePoll, usePeopleLive } from "./PeopleLive";
import { useYouProof } from "./Wallet";
import { WalletPay } from "./WalletPay";

// Paying together (docs/spec/pay-together.md, phase 2): the card of a bill
// in its group (who has paid, the second yes, what came of it) and "Which
// flat is yours?", the bill's sheet, asking for one from the group's Share
// menu (the first time: who pays a share, the flats, shops or houses, the
// group's wallet), and
// the flats in the group's info. Each pays from their own wallet
// (WalletPay); a yes is proved with the PIN or a passkey (useYouProof).

const baseOf = (group: string) => `/v1/me/groups/${encodeURIComponent(group)}`;
const billOf = (group: string, id: string) => `${baseOf(group)}/togethers/${encodeURIComponent(id)}`;

/** The bill as it is now: read, then kept up by the live connection
 * (polling as the fallback, until nothing of it changes any more). */
function useTogether(group: string, id: string) {
  const live = usePeopleLive();
  const load = useLoad(() => get<{ together: Together }>(billOf(group, id)), [group, id]);
  const [b, setB] = useState<Together>();
  useEffect(() => setB(load.data?.together), [load.data]);
  useEffect(() => live.subscribe((e) => (e.type === "together" && e.data.together.id === id ? setB(e.data.together) : undefined)), [live.subscribe, id]);
  const gone = load.error instanceof ApiError && load.error.status === 404;
  const over = gone || togetherOver(b);
  const reload = useRef(load.reload);
  reload.current = load.reload;
  useEffect(() => {
    if (over) return;
    const t = window.setInterval(() => document.visibilityState === "visible" && reload.current(), livePoll(live.connected, 12_000));
    return () => window.clearInterval(t);
  }, [live.connected, over]);
  return { b, gone, error: gone ? undefined : load.error, set: setB, reload: load.reload };
}

/** What a person may do with a bill, each asked first where it cannot be
 * taken back. */
function useTogetherActs(b: Together | undefined, set: (b: Together) => void) {
  const act = useAction();
  const sure = useConfirm();
  const proof = useYouProof();
  const at = b ? billOf(b.group_id, b.id) : "";
  const to = b?.payee?.name ?? "them";
  const send = (what: string, body: unknown, said: string) => act.run(async () => set((await post<{ together: Together }>(`${at}/${what}`, body)).together), said);
  return {
    act,
    nodes: (
      <>
        {sure.node}
        {proof.modal}
      </>
    ),
    yes: () =>
      b &&
      void act.run(async () => {
        const r = await proof.request(`Send ${naira(b.amount_kobo)} to ${to}`, (p) => post<{ together: Together }>(`${at}/yes`, { yes: true, ...p }), { operation: "together.yes", target: `together:${b.id}` });
        set(r.together);
      }, "You agreed"),
    no: async () => {
      if (await sure.confirm({ title: "Say no to this?", body: "The group sees that you said no. You can still change it until the money is sent.", ok: "Say no", danger: true })) await send("yes", { yes: false }, "You said no");
    },
    choose: (choice: "more_days" | "share_gap", said: string) => send("choose", { choice }, said),
    giveBack: async () => {
      if (!b) return false;
      const yes = await sure.confirm({ title: "Give the money back?", body: `Everyone who paid gets what they paid, ${naira(b.paid_kobo)} in all, back in the wallet it came from.`, ok: "Give it back" });
      return yes ? send("choose", { choice: "give_back" }, "The money is going back") : false;
    },
    remind: () => void send("remind", {}, "Reminded, each in their own chat"),
    again: () => void send("again", {}, "Trying again"),
    cant: async () => {
      if (await sure.confirm({ title: "Can't pay yet?", body: `Only ${b?.asked_by} is told, and you are not reminded about this again. You can still pay.`, ok: `Tell ${b?.asked_by}` })) await send("cant", {}, `${b?.asked_by} is told, no one else`);
    },
    cancel: async () => {
      const paid = (b?.paid_kobo ?? 0) > 0;
      const yes = await sure.confirm({
        title: "Cancel this?",
        body: paid ? `Everyone who paid gets their money back, ${naira(b?.paid_kobo ?? 0)} in all, in the wallet it came from.` : "Nobody is asked to pay it any more.",
        ok: paid ? "Cancel and give it back" : "Cancel it",
        danger: true,
      });
      if (yes) await send("cancel", {}, "Cancelled");
    },
  };
}

const mayYes = (b: Together) => b.can.includes("yes") && !b.yeses.some((y) => y.mine && y.yes);

/** How much of it is in. */
function Bar({ b }: { b: Together }) {
  return (
    <span className="tk-ref-bar tog-bar" data-short={b.state === "short" || undefined} aria-hidden="true">
      <span style={{ width: `${b.total_kobo ? Math.min(100, (b.paid_kobo / b.total_kobo) * 100) : 0}%` }} />
    </span>
  );
}

/** A person's face: one's own by their name, which the API says as "You". */
function Face({ home }: { home: TogetherHome }) {
  const own = useAuth().me?.user?.name;
  const p = home.people[0];
  if (!p) return <Icon name="home" />;
  return <ChatAvatar name={home.mine && p.name === "You" && own ? own : p.name} />;
}

/** Who a bill asks, a face each with a tick once paid; +N for the rest. */
function Faces({ homes, building }: { homes: TogetherHome[]; building: boolean }) {
  const shown = homes.length > 8 ? homes.slice(0, 7) : homes;
  const paid = homes.filter((h) => h.paid).map((h) => (building ? h.name : h.mine ? "You" : h.name));
  return (
    <span className="tog-faces" role="img" aria-label={paid.length ? `Paid: ${paid.join(", ")}` : "Nobody has paid yet"}>
      {shown.map((h) => (
        <span key={h.unit} className={h.paid ? "tog-face paid" : "tog-face"} aria-hidden="true">
          <Face home={h} />
          {h.paid && (
            <span className="tog-tick">
              <Icon name="tick" />
            </span>
          )}
        </span>
      ))}
      {homes.length > shown.length && (
        <span className="tog-face more" aria-hidden="true">
          +{homes.length - shown.length}
        </span>
      )}
    </span>
  );
}

/** Who agreed to send it, and who is waited for. */
function Yeses({ b }: { b: Together }) {
  const mine = mayYes(b);
  const others = b.yes_needed - (mine ? 1 : 0);
  return (
    <ul className="tog-yeses" data-testid="together-yeses">
      {b.yeses.map((y) => (
        <li key={y.person_id}>
          <span className="grow">
            <strong>{y.mine ? "You" : y.name}</strong>
            <span className="sub">
              {y.yes ? "Agreed" : "Said no"}, {clock(y.at)}
            </span>
          </span>
          <span className={y.yes ? "tog-good" : "tog-bad"} aria-hidden="true">
            <Icon name={y.yes ? "tick" : "close"} />
          </span>
        </li>
      ))}
      {mine && (
        <li>
          <span className="grow">
            <strong>You</strong>
            <span className="sub">Waiting for you</span>
          </span>
          <span className="tog-wait" aria-hidden="true">
            <Icon name="clock" />
          </span>
        </li>
      )}
      {others > 0 && (
        <li>
          <span className="grow">
            <strong>{others === 1 ? "One more" : "Two people"}</strong>
            <span className="sub">{b.building ? `Anyone else whose ${togetherPlaceOf(b)} has paid` : "Anyone else who has paid"}</span>
          </span>
          <span className="tog-wait" aria-hidden="true">
            <Icon name="clock" />
          </span>
        </li>
      )}
    </ul>
  );
}

/** Paying one's share (or another's) from the wallet, with what to know
 * first said on the check. */
function PayShare({ b, home, inline, primary, words, onPaid }: { b: Together; home: TogetherHome; inline?: boolean; primary?: boolean; words: string; onPaid: () => void }) {
  if (!home.next) return null;
  return (
    <WalletPay
      pays={{ together: { group_id: b.group_id, id: b.id, unit_id: home.unit } }}
      amountKobo={home.next.amount_kobo}
      what={home.mine ? b.title : `${b.title}, for ${home.name}`}
      words={words}
      className={primary ? "tk-btn primary" : "tk-btn soft"}
      inline={inline}
      careful={togetherCareful(b)}
      note={togetherKept(b)}
      onPaid={onPaid}
      onChanged={onPaid}
    />
  );
}

/** The card of a bill in its group, as the bill is now. */
export function TogetherCardBody({ group, id, title }: { group: string; id: string; title: string }) {
  const { b, gone, set, reload } = useTogether(group, id);
  const [open, setOpen] = useState<"bill" | "choose">();
  const acts = useTogetherActs(b, set);
  const name = b?.title ?? title.replace(/^Pay together: /, "");
  const stamp = b && togetherStamp(b);
  const homes = b ? togetherHomes(b) : [];
  const live = b && (b.state === "collecting" || b.state === "short");
  const mine = b?.can.includes("pay") ? togetherMine(b) : undefined;
  const asking = b?.state === "waiting_yes";
  const says = b ? togetherSays(b) : "";
  const back = b ? togetherBackWords(b.back) : "";
  const each = b ? togetherEach(live ? homes.map((h) => h.shares[0]?.amount_kobo ?? 0) : homes.map((h) => h.kobo)) : "";
  return (
    <>
      <span className="tk-ref-top">
        <span className="tk-ref-tile bill" aria-hidden="true">
          <Icon name={togetherIcon(b?.what ?? "")} />
        </span>
        <span className="tk-ref-words">
          <span className="tk-kicker">Pay together</span>
          <span className="tk-ref-name">{name}</span>
          {(b || gone) && (
            <span className="tk-ref-sub" data-testid="together-line">
              {b ? togetherUnder(b, new Date()) : "Asked before you joined"}
            </span>
          )}
        </span>
        {stamp && (
          <span className="tk-ref-pill" data-testid="together-state">
            <Pill tone={stamp.tone}>{stamp.label}</Pill>
          </span>
        )}
      </span>
      {b && (
        <span className="tk-ref-money">
          {asking && <span className="tog-whole">Send to {b.payee?.name ?? "them"}?</span>}
          <b>{naira(asking ? b.amount_kobo : b.total_kobo)}</b>
          {live && each && <span>{each}</span>}
        </span>
      )}
      {b && !asking && b.state !== "returning" && b.state !== "returned" && <Faces homes={homes} building={b.building} />}
      {b && live && (
        <>
          <span className="tk-ref-paid">
            <Bar b={b} />
          </span>
          <span className="tk-ref-paid tog-count" data-testid="together-count">
            <strong>
              {homes.filter((h) => h.paid).length} of {homes.length} paid
            </strong>
            <span>{naira(togetherLeft(b))} left</span>
          </span>
        </>
      )}
      {b && asking && (
        <>
          <ul className="tk-ref-lines">
            {b.payee && (
              <li>
                <span>{b.payee.kind === "wallet" ? "To their" : "Bank"}</span>
                <b>{togetherWhere(b.payee)}</b>
              </li>
            )}
            {each && (
              <li>
                <span>{b.building ? `Each ${togetherPlaceOf(b)} paid` : "Each paid"}</span>
                <b>{each.replace(" each", "")}</b>
              </li>
            )}
            {b.photo_message_id && (
              <li>
                <span>The bill or quote</span>
                <a href={groupFileURL(group, b.photo_message_id)} target="_blank" rel="noopener noreferrer" data-testid="together-photo">
                  See the photo<span className="sr-only"> (opens in a new tab)</span>
                </a>
              </li>
            )}
          </ul>
          <Yeses b={b} />
          <span className="tk-ref-sub people-split-note">{b.payee?.asker ? `This goes to ${b.mine ? "you" : b.payee.name}, who asked. Two others must agree.` : "Money to a person needs two yeses."}</span>
        </>
      )}
      {says && (
        <span className="tk-ref-sub people-split-note" data-testid="together-says">
          {says}
        </span>
      )}
      {back && (
        <span className="tk-ref-sub people-split-note tog-back" data-testid="together-back">
          {back}
        </span>
      )}
      {acts.act.error ? <ErrorBox error={acts.act.error} /> : null}
      {!gone && (
        <span className="tk-ref-foot">
          {b && asking && mayYes(b) ? (
            <>
              {b.can.includes("no") && (
                <button type="button" className="tk-btn soft" disabled={acts.act.busy} onClick={() => void acts.no()} data-testid="together-no">
                  No<span className="sr-only">, don't send {name}</span>
                </button>
              )}
              <button type="button" className="tk-btn primary" disabled={acts.act.busy} onClick={acts.yes} data-testid="together-yes">
                Agree and send
              </button>
            </>
          ) : (
            <>
              <button type="button" className="tk-btn soft" onClick={() => setOpen("bill")} data-testid="together-open">
                See everyone<span className="sr-only"> who has paid {name}</span>
              </button>
              {b?.state === "short" && b.can.includes("give_back") ? (
                <button type="button" className="tk-btn primary" onClick={() => setOpen("choose")} data-testid="together-choose">
                  Choose what to do
                </button>
              ) : b?.can.includes("again") ? (
                <button type="button" className="tk-btn primary" disabled={acts.act.busy} onClick={acts.again}>
                  Try again
                </button>
              ) : b && mine?.next ? (
                <PayShare b={b} home={mine} primary words={`Pay my ${naira(mine.next.amount_kobo)}`} onPaid={reload} />
              ) : null}
            </>
          )}
        </span>
      )}
      {acts.nodes}
      {open && <TogetherSheet group={group} id={id} step={open} onClose={() => (setOpen(undefined), reload())} />}
    </>
  );
}

/** One fact of a bill. */
function Fact({ label, children, sub }: { label: string; children: ReactNode; sub?: string }) {
  return (
    <li>
      <span>{label}</span>
      <span className="tog-fact">
        <b>{children}</b>
        {sub && <span className="sub">{sub}</span>}
      </span>
    </li>
  );
}

/** The bill whole: who has not paid, who agreed, who has, and what it is;
 * with what the person may do about it. */
export function TogetherSheet({ group, id, step: first = "bill", onClose }: { group: string; id: string; step?: "bill" | "choose"; onClose: () => void }) {
  const { b, gone, error, set, reload } = useTogether(group, id);
  const [step, setStep] = useState(first);
  const acts = useTogetherActs(b, set);
  const choosing = step === "choose" && b?.state === "short" && b.can.includes("give_back");
  return (
    <Sheet title={choosing ? "Not everyone has paid" : (b?.title ?? "Pay together")} sub={choosing ? "The group sees what you choose" : undefined} onClose={onClose} onBack={choosing ? () => setStep("bill") : undefined} testid="together-sheet">
      <div className="tk-form-body tog">
        <ErrorBox error={error ?? acts.act.error} />
        {!b && !gone && !error && <KitLoading label="Loading the bill…" />}
        {gone && (
          <KitEmpty icon="members" title="Not yours to see">
            This was asked before you joined, or is no longer here.
          </KitEmpty>
        )}
        {b && (choosing ? <Choices b={b} acts={acts} onDone={() => setStep("bill")} /> : <BillView b={b} group={group} acts={acts} onChoose={() => setStep("choose")} onPaid={reload} />)}
      </div>
      {acts.nodes}
    </Sheet>
  );
}

type Acts = ReturnType<typeof useTogetherActs>;

/** What who asked chooses once the day passed (S10). */
function Choices({ b, acts, onDone }: { b: Together; acts: Acts; onDone: () => void }) {
  const homes = togetherHomes(b);
  const not = homes.filter((h) => !h.paid);
  const g = b.gap;
  const gone = b.ends_at ? togetherDay(lagosDay(new Date(b.ends_at)), new Date()) : "";
  const row = (key: string, icon: string, title: string, sub: string, go: () => Promise<boolean>) => (
    <li key={key}>
      <button type="button" className="tog-choice" disabled={acts.act.busy} onClick={() => void go().then((ok) => ok && onDone())} data-testid={`together-${key}`}>
        <Icon name={icon} />
        <span className="grow">
          <strong>{title}</strong>
          <span className="sub">{sub}</span>
        </span>
        <Icon name="chevron" />
      </button>
    </li>
  );
  return (
    <>
      <p className="tog-figure">
        {naira(b.total_kobo - b.paid_kobo)} short{" "}
        <span className="sub">
          {homes.length - not.length} of {homes.length} paid
        </span>
      </p>
      <Bar b={b} />
      <ul className="tog-choices">
        {b.can.includes("more_days") &&
          row("more_days", "calendar", "Give it 2 more days", `${togetherNames(not.map((h) => h.name))} ${not.length === 1 ? "is" : "are"} told${b.more_days_left === 1 ? ". This is the last time" : ""}`, () => acts.choose("more_days", "2 more days"))}
        {b.can.includes("share_gap") &&
          g &&
          row("share_gap", "members", `Share the ${naira(g.kobo)}`, `${naira(g.each_kobo)} more from each of the ${g.payers}. Each one must pay it themselves`, () => acts.choose("share_gap", "Each is asked for their part"))}
        {row("give_back", "refund", "Give the money back", `All ${naira(b.paid_kobo)} goes back to those who paid`, acts.giveBack)}
      </ul>
      {gone && <p className="hint">If nothing is done by {gone}, the money goes back by itself.</p>}
    </>
  );
}

/** The bill's own page, in the sheet. */
function BillView({ b, group, acts, onChoose, onPaid }: { b: Together; group: string; acts: Acts; onChoose: () => void; onPaid: () => void }) {
  const now = new Date();
  const homes = togetherHomes(b);
  const not = homes.filter((h) => !h.paid);
  const paid = homes.filter((h) => h.paid);
  const live = b.state === "collecting" || b.state === "short";
  const over = b.state === "returning" || b.state === "returned";
  const pays = b.can.includes("pay");
  const mine = pays ? togetherMine(b) : undefined;
  const says = togetherSays(b);
  const back = togetherBackWords(b.back);
  const busy = acts.act.busy;
  const title = (h: TogetherHome) => (!b.building ? (h.mine ? "You" : h.name) : h.who ? `${h.name} · ${h.mine ? "You" : h.who}` : h.name);
  const face = (h: TogetherHome) => <span className="tog-face"><Face home={h} /></span>;
  const paidLine = (h: TogetherHome) => {
    const s = [...h.shares].reverse().find((x) => x.paid_at);
    if (!s?.paid_at) return "";
    const own = !s.paid_by || h.people.some((p) => p.name === s.paid_by) || (h.mine && s.paid_by === "You");
    return own ? fmtTime(s.paid_at) : `Paid by ${s.paid_by} · ${fmtTime(s.paid_at)}`;
  };
  const state =
    b.state === "collecting"
      ? `${paid.length} of ${togetherCount(homes.length, togetherPlaceOf(b))} ${homes.length === 1 ? "has" : "have"} paid`
      : b.state === "short"
        ? `Not complete: ${paid.length} of ${togetherCount(homes.length, togetherPlaceOf(b))} paid`
        : b.state === "waiting_yes"
          ? b.yes_needed === 1
            ? "One more must agree"
            : "Two must agree before it is sent"
          : (togetherStamp(b)?.label ?? "");
  return (
    <>
      <section className="tog-head" aria-label="How it stands">
        <p className="tog-figure">{naira(b.total_kobo)}</p>
        <p className="tog-state" data-state={b.state} role="status" data-testid="together-stands">
          {state}
        </p>
        {live && (
          <>
            <Bar b={b} />
            <p className="hint">
              {naira(b.paid_kobo)} in · {naira(b.total_kobo - b.paid_kobo)} left · {b.state === "short" ? `it was due ${togetherDay(b.due_on, now)}` : `by ${togetherDay(b.due_on, now)}`}
            </p>
          </>
        )}
        {says && <p className="hint">{says}</p>}
        {back && <p>{back}</p>}
        {b.ends_at && !over && <p className="hint">If nothing is done by {togetherDay(lagosDay(new Date(b.ends_at)), now)}, the money goes back by itself.</p>}
        <div className="tog-acts">
          {b.state === "short" && b.can.includes("give_back") && (
            <button type="button" className="tk-btn primary" onClick={onChoose}>
              Choose what to do
            </button>
          )}
          {mine?.next && <PayShare b={b} home={mine} inline primary words={`Pay my ${naira(mine.next.amount_kobo)}`} onPaid={onPaid} />}
          {mayYes(b) && (
            <button type="button" className="tk-btn primary" disabled={busy} onClick={acts.yes}>
              Agree and send
            </button>
          )}
          {b.can.includes("again") && (
            <button type="button" className="tk-btn primary" disabled={busy} onClick={acts.again}>
              Try again
            </button>
          )}
          {b.can.includes("remind") && not.length > 0 && (
            <button type="button" className="tk-btn soft" disabled={busy} onClick={acts.remind} data-testid="together-remind">
              Remind {togetherCount(not.length, togetherPlaceOf(b))}
            </button>
          )}
          {b.state === "stuck" && b.can.includes("give_back") && (
            <button type="button" className="tk-btn soft" disabled={busy} onClick={() => void acts.giveBack()}>
              Give the money back
            </button>
          )}
        </div>
      </section>
      {not.length > 0 && (
        <section aria-labelledby="tog-not">
          <h3 id="tog-not">
            {over ? "Did not pay" : "Not yet"} <span className="sub">{not.length}</span>
          </h3>
          <ul className="tog-rows" data-testid="together-not-yet">
            {not.map((h) => (
              <li key={h.unit}>
                {face(h)}
                <span className="grow">
                  <strong>{title(h)}</strong>
                  <span className="sub">{h.cant ? "Can't pay yet" : h.shares.some((s) => s.state === "paid") ? "The rest of what was missing" : "Not paid yet"}</span>
                </span>
                {pays && !h.mine && h.next ? <PayShare b={b} home={h} inline words={`Pay ${naira(h.next.amount_kobo)}`} onPaid={onPaid} /> : <b>{naira(h.next?.amount_kobo ?? h.kobo)}</b>}
              </li>
            ))}
          </ul>
        </section>
      )}
      {(b.yeses.length > 0 || b.state === "waiting_yes") && (
        <section aria-labelledby="tog-agreed">
          <h3 id="tog-agreed">Who agreed</h3>
          <Yeses b={b} />
        </section>
      )}
      {paid.length > 0 && (
        <section aria-labelledby="tog-paid">
          <h3 id="tog-paid">
            Paid <span className="sub">{paid.length}</span>
          </h3>
          <ul className="tog-rows" data-testid="together-paid">
            {paid.map((h) => (
              <li key={h.unit}>
                {face(h)}
                <span className="grow">
                  <strong>{title(h)}</strong>
                  <span className="sub">{paidLine(h)}</span>
                </span>
                <b>{naira(h.kobo)}</b>
                <span className="tog-good" aria-hidden="true">
                  <Icon name="tick" />
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}
      <section aria-labelledby="tog-about">
        <h3 id="tog-about">About it</h3>
        <ul className="tk-ref-lines tog-facts">
          {b.payee && (
            <Fact label="Goes to" sub={togetherWhere(b.payee)}>
              {b.payee.name}
            </Fact>
          )}
          {b.fee_kobo > 0 && <Fact label="They get">{naira(b.amount_kobo)}</Fact>}
          {b.fee_kobo > 0 && (
            <Fact label="The bank takes" sub="To send it. What is not used comes back to you all.">
              {naira(b.fee_kobo)}
            </Fact>
          )}
          {b.photo_message_id && (
            <li>
              <span>The bill or the quote</span>
              <a href={groupFileURL(group, b.photo_message_id)} target="_blank" rel="noopener noreferrer">
                See the photo<span className="sr-only"> (opens in a new tab)</span>
              </a>
            </li>
          )}
          <Fact label="Asked by" sub={fmtTime(b.created_at)}>
            {b.mine ? "You" : b.asked_by}
          </Fact>
          {b.sent_at && <Fact label="Sent">{fmtTime(b.sent_at)}</Fact>}
        </ul>
      </section>
      <div className="tog-acts">
        {b.can.includes("cant") && mine && (
          <button type="button" className="tk-btn soft" disabled={busy} onClick={() => void acts.cant()} data-testid="together-cant">
            I can't pay yet
          </button>
        )}
        {b.can.includes("no") && b.can.includes("yes") && (
          <button type="button" className="tk-btn soft" disabled={busy} onClick={() => void acts.no()}>
            Say no
          </button>
        )}
        {b.can.includes("cancel") && (
          <button type="button" className="tk-btn soft" disabled={busy} onClick={() => void acts.cancel()} data-testid="together-cancel">
            Cancel this
          </button>
        )}
      </div>
    </>
  );
}

// --- which flat is yours? ---

/** A building's flats to tap; the person's own pressed. */
function FlatTiles({ flats, mine, disabled, onPick, label }: { flats: { id: string; label: string; who: string }[]; mine: Set<string>; disabled?: boolean; onPick: (id: string) => void; label: string }) {
  return (
    <span className="tog-flats" role="group" aria-label={label}>
      {flats.map((f) => (
        <button key={f.id} type="button" aria-pressed={mine.has(f.id)} disabled={disabled} onClick={() => onPick(f.id)} data-testid="together-flat">
          <strong>{f.label}</strong> <span className="sub">{mine.has(f.id) ? "You" : f.who || "No one yet"}</span>
        </button>
      ))}
    </span>
  );
}

const flatsOf = (u: GroupUnits | undefined) => (u?.units ?? []).map((x) => ({ id: x.id, label: x.label, who: x.people.length > 1 ? `${x.people.length} people` : (x.people[0]?.name.split(" ")[0] ?? "") }));
const toggled = (s: Set<string>, id: string) => {
  const next = new Set(s);
  if (!next.delete(id)) next.add(id);
  return next;
};

/** The card that asks the others which flat is theirs. */
export function TogetherUnitsBody({ group }: { group: string }) {
  const load = useLoad(() => get<GroupUnits>(`${baseOf(group)}/units`), [group]);
  const [fresh, setFresh] = useState<GroupUnits>();
  useEffect(() => setFresh(undefined), [load.data]);
  const [picked, setPicked] = useState<Set<string>>();
  const act = useAction();
  const u = fresh ?? load.data;
  const place = togetherUnitsPlace(u) || "place";
  const was = useMemo(() => new Set((u?.units ?? []).filter((x) => x.mine).map((x) => x.id)), [u]);
  const mine = picked ?? was;
  const changed = mine.size !== was.size || [...mine].some((x) => !was.has(x));
  const save = (ids: Set<string>) =>
    void act.run(
      async () => {
        setFresh(await put<GroupUnits>(`${baseOf(group)}/units/mine`, { unit_ids: [...ids] }));
        setPicked(undefined);
      },
      ids.size ? "Saved" : `You are not in a ${place}`,
    );
  return (
    <>
      <span className="tk-ref-top">
        <span className="tk-ref-tile bill" aria-hidden="true">
          <Icon name="home" />
        </span>
        <span className="tk-ref-words">
          <span className="tk-kicker">Pay together</span>
          <span className="tk-ref-name">Which {place} is yours?</span>
          <span className="tk-ref-sub">So each {place} is asked once</span>
        </span>
      </span>
      {u && <FlatTiles label={`Your ${place}`} flats={flatsOf(u)} mine={mine} disabled={act.busy} onPick={(id) => setPicked(toggled(mine, id))} />}
      {act.error ? <ErrorBox error={act.error} /> : null}
      {u && u.units.length > 0 && (
        <span className="tk-ref-foot">
          {(was.size === 0 || changed) && (
            <button type="button" className="tk-btn soft" disabled={act.busy} onClick={() => save(new Set())}>
              Not in a {place}
            </button>
          )}
          <button type="button" className="tk-btn primary" disabled={act.busy || !changed} onClick={() => save(mine)} data-testid="together-flats-done">
            {changed || was.size === 0 ? "Done" : "Saved"}
          </button>
        </span>
      )}
    </>
  );
}

// --- asking for a bill ---

const CALLED = ["Flat", "Shop", "Room", "House", "Unit"];
const calledPlace = (called: string) => called.toLowerCase() || "place";

/** What they are called, how many, and which is yours. */
function CountFields({ n, called, mine, onN, onCalled, onMine }: { n: string; called: string; mine: Set<string>; onN: (v: string) => void; onCalled: (v: string) => void; onMine: (v: Set<string>) => void }) {
  const count = Number(n);
  const bad = !Number.isInteger(count) || count < 2 || count > TOGETHER_MOST_FLATS;
  const labels = bad ? [] : togetherLabels(called, count);
  return (
    <>
      <KitField label="What you call them" hint={labels.length ? `${labels.slice(0, 3).join(", ")}${labels.length > 3 ? " and so on" : ""}. You can change each one's name later.` : undefined}>
        <select value={called} data-testid="together-called" onChange={(e) => onCalled(e.target.value)}>
          {CALLED.map((c) => (
            <option key={c}>{c}</option>
          ))}
          <option value="">Only a number</option>
        </select>
      </KitField>
      <KitField label={`How many ${calledPlace(called)}s?`} error={n !== "" && bad ? `From 2 to ${TOGETHER_MOST_FLATS}` : undefined}>
        <input inputMode="numeric" value={n} maxLength={3} onChange={(e) => onN(e.target.value.replace(/\D/g, ""))} data-testid="together-flats-count" />
      </KitField>
      {labels.length > 0 &&
        (labels.length <= 24 ? (
          <div className="tk-field">
            <span className="tk-field-label">Which is yours?</span>
            <FlatTiles label="Which is yours?" flats={labels.map((l, i) => ({ id: String(i), label: l, who: "" }))} mine={mine} onPick={(id) => onMine(toggled(mine, id))} />
          </div>
        ) : (
          <KitField label="Which is yours?">
            <select value={[...mine][0] ?? ""} onChange={(e) => onMine(new Set(e.target.value ? [e.target.value] : []))}>
              <option value="">None of them</option>
              {labels.map((l, i) => (
                <option key={l} value={String(i)}>
                  {l}
                </option>
              ))}
            </select>
          </KitField>
        ))}
    </>
  );
}

const countOK = (n: string) => Number(n) >= 2 && Number(n) <= TOGETHER_MOST_FLATS;
const unitsBody = (building: boolean, n: string, called: string, mine: Set<string>) => ({
  building,
  units: building ? togetherLabels(called, Number(n)).map((label) => ({ label })) : [],
  mine: building ? [...mine].map(Number).filter((i) => i < Number(n)).sort((a, b) => a - b) : [],
});

type AskStep = "building" | "flats" | "wallet" | "ask" | "to" | "who";

/** "Pay together" from the group's Share menu: the first time, who
 * pays a share, the flats, shops or houses, and its wallet; then the bill. */
export function TogetherAskSheet({ group, name, admin, members, onClose }: { group: string; name: string; admin: boolean; members: GroupMember[]; onClose: () => void }) {
  const base = baseOf(group);
  const me = useAuth().me;
  const money = useLoad(() => get<GroupMoney>(`${base}/money`), [base]);
  const units = useLoad(() => (money.data?.open ? get<GroupUnits>(`${base}/units`) : Promise.resolve(undefined)), [base, money.data?.open]);
  const [saved, setSaved] = useState<GroupUnits>();
  const [went, setWent] = useState<AskStep>();
  const act = useAction();
  const m = money.data;
  const u = saved ?? units.data;
  const ready = !!m && (!m.open || !!units.data);
  const step: AskStep | undefined = went ?? (ready ? (typeof u?.building === "boolean" ? "ask" : "building") : undefined);

  // The first time.
  // Nothing is picked before the person does: two in one flat would owe two
  // shares where the wrong one was left on.
  const [chosen, setBuilding] = useState<boolean>();
  const building = chosen === true;
  const [n, setN] = useState("6");
  const [called, setCalled] = useState("Flat");
  const [mine, setMine] = useState<Set<string>>(new Set());
  const [wallet, setWallet] = useState<string>();
  const [email, setEmail] = useState<string>();
  const opened = useRef(false);
  const walletName = wallet ?? m?.suggested_name ?? name;
  const mail = email ?? (me?.user?.email_placeholder ? "" : (me?.user?.email ?? ""));
  const saveUnits = async () => {
    setSaved(await put<GroupUnits>(`${base}/units`, unitsBody(building, n, called, mine)));
    setWent("ask");
  };
  const afterWhat = () => (m?.open ? void act.run(saveUnits, false) : setWent("wallet"));
  const openWallet = () =>
    void act.run(async () => {
      if (!opened.current) {
        if (walletName.trim().length < 3) throw new Error("Say what people's banks should show, like Unity House.");
        if (!/^\S+@\S+\.\S+$/.test(mail.trim())) throw new Error("Give your email, like ada@example.com.");
        await post(`${base}/money`, { name: walletName.trim(), email: mail.trim() });
        opened.current = true;
      }
      await saveUnits();
    }, false);

  // The bill.
  const payers = useMemo(() => (u ? togetherPayers(u, members) : []), [u, members]);
  const isBuilding = u?.building === true;
  const [picked, setWhat] = useState<Together["what"]>();
  const what = picked ?? (isBuilding ? "repair" : "event");
  const place = togetherUnitsPlace(u);
  const [title, setTitle] = useState("");
  const [named, setNamed] = useState(false);
  const [amount, setAmount] = useState("");
  const [due, setDue] = useState(() => dayAfter(lagosDay(new Date()), 7));
  const [to, setTo] = useState<Payee>();
  const [photo, setPhoto] = useState<File>();
  const sent = useRef<{ file: File; id: string } | undefined>(undefined);
  const key = useRef<{ key: string; as: string }>({ key: "", as: "" });
  const [out, setOut] = useState<Set<string>>(new Set());
  const [typed, setTyped] = useState<Map<string, string>>();
  const kobo = toKobo(amount) || 0;
  const fee = !to || to.kind === "bank" ? (m?.bank_fee_kobo ?? 0) : 0;
  const total = kobo ? kobo + fee : 0;
  const inn = useMemo(() => new Set(payers.filter((p) => !out.has(p.id)).map((p) => p.id)), [payers, out]);
  const shares = togetherShares(payers, inn, total, typed);
  const who = togetherCount(inn.size, place);
  const each = typed ? "different amounts" : togetherEach([...shares.values()].filter((k) => k > 0));
  const pickWhat = (w: Together["what"]) => {
    setWhat(w);
    if (named && title.trim()) return;
    setNamed(false);
    const month = MONTHS[Number(lagosDay(new Date()).slice(5, 7)) - 1];
    setTitle(w === "water" ? `Water for ${month}` : w === "security" ? `Security for ${month}` : "");
  };
  const ask = () =>
    void act
      .run(async () => {
        if (kobo < 100) throw new Error("Say how much, like 35,000.");
        if (kobo % 100 !== 0) throw new Error("Give the whole amount, in naira.");
        if (!title.trim()) throw new Error(`Say what it is, like ${togetherLike(what)}.`);
        if (!to) throw new Error("Say who it pays.");
        const wrong = togetherWrong(shares, total, !!typed);
        if (wrong) throw new Error(wrong);
        if (photo && sent.current?.file !== photo) {
          const form = new FormData();
          form.append("file", photo);
          form.append("client_id", `tog-${Date.now()}`);
          sent.current = { file: photo, id: (await upload<{ id: string }>(`${base}/files`, form)).id };
        }
        const body = togetherAskBody({
          what,
          title,
          kobo,
          due,
          payee: to.kind === "bank" ? { bank_code: to.code, account_number: to.number } : { person_id: to.id },
          photo: photo ? sent.current?.id : undefined,
          building: isBuilding,
          payers,
          shares,
          typed: !!typed,
        });
        // Asked once: the same bill pressed again keeps its key.
        const as = JSON.stringify(body);
        if (key.current.as !== as) key.current = { key: `tog-${Date.now().toString(36)}${Math.random().toString(36).slice(2, 8)}`, as };
        await postOnce(`${base}/togethers`, key.current.key, body);
      }, `Asked in ${name}`)
      .then((ok) => ok && onClose());

  const refused = !m ? "" : !m.available ? "Paying together is not available here yet." : m.on_hold ? "This group's wallet is on hold. Write to Taskiem's support to know why." : u?.only_admins_ask && !admin ? "Only an admin of this group asks for money." : "";
  const go = (s: AskStep) => {
    act.clear();
    setWent(s);
  };
  const titles: Record<AskStep, string> = { building: "Who pays a share?", flats: `Your ${calledPlace(called)}s`, wallet: "Open the group's wallet", ask: "Pay together", to: "Who it pays", who: "Who pays" };
  const subs: Record<AskStep, string> = { building: `Asked once, for ${name}`, flats: `In ${name}`, wallet: `Once, for everyone in ${name}`, ask: `In ${name}`, to: "Everyone sees this before they pay", who: each ? each[0]?.toUpperCase() + each.slice(1) : "" };
  const backs: Partial<Record<AskStep, AskStep>> = { flats: "building", wallet: building ? "flats" : "building", to: "ask", who: "ask" };
  const back = step && !act.busy ? backs[step] : undefined;
  const foot = (words: string, onClick: () => void, disabled = false, testid = "together-next") => (
    <button type="button" className="tk-cta" disabled={act.busy || disabled} onClick={onClick} data-testid={testid}>
      {words}
    </button>
  );
  const footer = refused || !step
    ? undefined
    : step === "building"
      ? foot("Continue", () => (building ? go("flats") : afterWhat()), chosen === undefined)
      : step === "flats"
        ? foot("Continue", afterWhat, !countOK(n))
        : step === "wallet"
          ? foot(act.busy ? "Opening…" : "Open it", openWallet)
          : step === "ask"
            ? foot(act.busy ? "Asking…" : `Ask ${who}`, ask, false, "together-ask")
            : step === "who"
              ? foot("Done", () => go("ask"), !!togetherWrong(shares, total, !!typed))
              : undefined;
  return (
    <Sheet title={step ? titles[step] : "Pay together"} sub={step && !refused ? subs[step] : undefined} onClose={onClose} onBack={back ? () => go(back) : undefined} footer={footer} testid="together-ask-sheet">
      <div className="tk-form-body tog">
        <ErrorBox error={money.error ?? units.error} />
        {!step && !money.error && !units.error && <KitLoading label="Loading…" />}
        {refused && (
          <p className="notice" role="status" data-testid="together-refused">
            {refused}
          </p>
        )}
        {!refused && step === "building" && (
          <fieldset className="pc-choice tog-building">
            <legend className="sr-only">Who pays a share?</legend>
            {[
              { v: false, icon: "members", t: "Each person", s: "Friends, family, a class, an office" },
              { v: true, icon: "home", t: "Each flat, shop or house", s: "One share each, whoever is in it" },
            ].map((c) => (
              <label key={String(c.v)} className="tog-option">
                <Icon name={c.icon} />
                <span className="grow">
                  <strong>{c.t}</strong>
                  <span className="sub">{c.s}</span>
                </span>
                <input type="radio" name="together-building" checked={chosen === c.v} onChange={() => setBuilding(c.v)} />
              </label>
            ))}
          </fieldset>
        )}
        {!refused && step === "flats" && <CountFields n={n} called={called} mine={mine} onN={setN} onCalled={setCalled} onMine={setMine} />}
        {!refused && step === "wallet" && (
          <>
            <KitField label="The name people's banks will show">
              <input value={walletName} maxLength={40} onChange={(e) => setWallet(e.target.value)} data-testid="together-wallet-name" />
            </KitField>
            <KitField label="Your email">
              <input type="email" autoComplete="email" value={mail} onChange={(e) => setEmail(e.target.value)} data-testid="together-wallet-email" />
            </KitField>
            <p className="hint">It is the group's wallet, not yours. Money in it can only pay the bill it came for, or go back to who paid.</p>
          </>
        )}
        {!refused && step === "ask" && (
          <>
            <span className="tk-chips tk-form-chips" role="group" aria-label="What for">
              {togetherWhatsFor(isBuilding).map((w) => (
                <button key={w.key} type="button" aria-pressed={what === w.key} onClick={() => pickWhat(w.key)}>
                  {w.words}
                </button>
              ))}
            </span>
            <KitField label="How much altogether (₦)" hint={kobo && fee ? `And ${naira(fee)} the bank takes to send it: ${naira(total)}` : undefined}>
              <input inputMode="decimal" value={amount} maxLength={15} onChange={(e) => setAmount(e.target.value)} data-testid="together-amount" />
            </KitField>
            <KitField label="What it is">
              <input
                value={title}
                maxLength={60}
                placeholder={togetherLike(what)}
                onChange={(e) => {
                  setTitle(e.target.value);
                  setNamed(true);
                }}
                data-testid="together-title"
              />
            </KitField>
            <PickLine label="Who it pays" value={to ? to.name : "A bank account, or someone here"} sub={to ? (to.kind === "bank" ? `${to.bank} ••${to.number.slice(-4)}` : "Taskiem wallet") : undefined} empty={!to} onClick={() => go("to")} testid="together-to" />
            <div className="tk-field">
              <span className="tk-field-label" id="tog-photo-l">
                The bill or the quote, if you have it
              </span>
              <label className={photo ? "tog-pick tog-photo" : "tog-pick tog-photo tog-unset"}>
                <span className="grow">{photo?.name ?? "Add a photo"}</span>
                <Icon name="camera" />
                <input className="sr-only" type="file" accept="image/jpeg,image/png,image/webp" aria-describedby="tog-photo-l" onChange={(e) => (setPhoto(e.target.files?.[0]), (e.target.value = ""))} data-testid="together-photo-input" />
              </label>
              {photo && (
                <button type="button" className="link tog-off" onClick={() => setPhoto(undefined)}>
                  Take it off
                </button>
              )}
            </div>
            <PickLine label="Who pays" value={[who, each].filter(Boolean).join(", ")} onClick={() => go("who")} testid="together-who" />
            <KitField label="Pay by">
              <input type="date" value={due} min={lagosDay(new Date())} max={dayAfter(lagosDay(new Date()), 60)} onChange={(e) => e.target.value && setDue(e.target.value)} data-testid="together-due" />
            </KitField>
            <p className="hint">{m?.test ? "This is a test: no real money moves." : to?.kind === "person" && to.you ? "It pays you, so two others must agree before it is sent." : "Once everyone has paid, you and one other must agree before it is sent."}</p>
          </>
        )}
        {!refused && step === "to" && (
          <PayeeFields
            was={to}
            members={members}
            onDone={(p) => {
              setTo(p);
              go("ask");
            }}
          />
        )}
        {!refused && step === "who" && (
          <>
            <span className="tk-chips tk-form-chips" role="group" aria-label="How it is shared">
              <button type="button" aria-pressed={!typed} onClick={() => setTyped(undefined)}>
                Equal
              </button>
              <button type="button" aria-pressed={!!typed} onClick={() => setTyped(typed ?? new Map([...shares].map(([id, k]) => [id, k ? String(k / 100) : ""])))}>
                Different amounts
              </button>
            </span>
            <p className="hint" role="status">
              {inn.size} of {togetherCount(payers.length, place)}. {togetherWrong(shares, total, !!typed)}
            </p>
            <ul className="tog-rows">
              {payers.map((p) => (
                <li key={p.id}>
                  <label className="grow tog-payer">
                    <input type="checkbox" checked={inn.has(p.id)} onChange={() => setOut(toggled(out, p.id))} />
                    <span className="grow">
                      <strong>{p.name}</strong>
                      <span className="sub">{inn.has(p.id) ? p.who : "Left out"}</span>
                    </span>
                  </label>
                  {typed && inn.has(p.id) ? (
                    <input className="tog-amount" inputMode="decimal" aria-label={`${p.name} pays (₦)`} value={typed.get(p.id) ?? ""} onChange={(e) => setTyped(new Map(typed).set(p.id, e.target.value))} />
                  ) : (
                    inn.has(p.id) && <b>{naira(shares.get(p.id) ?? 0)}</b>
                  )}
                </li>
              ))}
            </ul>
          </>
        )}
        {/* By the button that was pressed. */}
        <ErrorBox error={act.error} />
      </div>
    </Sheet>
  );
}

/** A field that opens a step of its own. */
function PickLine({ label, value, sub, empty, onClick, testid }: { label: string; value: string; sub?: string; empty?: boolean; onClick: () => void; testid: string }) {
  return (
    <div className="tk-field">
      <span className="tk-field-label" id={`${testid}-l`}>
        {label}
      </span>
      <button type="button" className={empty ? "tog-pick tog-unset" : "tog-pick"} onClick={onClick} aria-describedby={`${testid}-l`} data-testid={testid}>
        <span className="grow">{value}</span>
        <Icon name="chevron" />
      </button>
      {sub && <span className="tk-field-hint">{sub}</span>}
    </div>
  );
}

type Payee = { kind: "bank"; bank: string; code: string; number: string; name: string } | { kind: "person"; id: string; name: string; you: boolean };

/** Who it pays: a bank account (the bank's own name for it checked), or
 * someone in the group, into their wallet. */
function PayeeFields({ was, members, onDone }: { was?: Payee; members: GroupMember[]; onDone: (p: Payee) => void }) {
  const [way, setWay] = useState<Payee["kind"]>(was?.kind ?? "bank");
  const [number, setNumber] = useState(was?.kind === "bank" ? was.number : "");
  const [bank, setBank] = useState(was?.kind === "bank" ? was.bank : "");
  const [list, setList] = useState<BankList | null>();
  const [answer, setAnswer] = useState<{ for: string; name: string; none: boolean }>();
  const [checking, setChecking] = useState(false);
  const act = useAction();
  const whole = /^\d{10}$/.test(number);
  const code = list?.banks.find((b) => b.name === bank)?.code ?? (was?.kind === "bank" && was.bank === bank ? was.code : "");
  const asked = `${code}/${number}`;
  const now = answer?.for === asked ? answer : undefined;
  const check = useCallback(async () => {
    const r = await post<{ banks: NameAnswer[] }>("/v1/payments/name-check", { account_number: number, bank_codes: [code] });
    const a = r.banks.find((x) => x.bank_code === code);
    return { for: asked, name: a?.account_name ?? "", none: !!a && !a.account_name && (a.problem ?? "").startsWith("No account") };
  }, [asked, code, number]);
  useEffect(() => {
    if (!whole || !code) return;
    let on = true;
    setChecking(true);
    check()
      .then((a) => on && setAnswer(a))
      .catch(() => undefined)
      .finally(() => on && setChecking(false));
    return () => {
      on = false;
    };
  }, [check, whole, code]);
  const done = () =>
    void act.run(async () => {
      if (!whole) throw new Error("An account number is 10 digits.");
      if (!code) throw new Error(bank ? "That bank can't be paid from here yet." : "Choose the bank.");
      if (now?.none) throw new Error("The bank has no account with that number. Check the number and the bank.");
      onDone({ kind: "bank", bank, code, number, name: now?.name || `${bank} ${number}` });
    }, false);
  return (
    <>
      <span className="tk-chips tk-form-chips" role="group" aria-label="How it is paid">
        <button type="button" aria-pressed={way === "bank"} onClick={() => setWay("bank")}>
          A bank account
        </button>
        <button type="button" aria-pressed={way === "person"} onClick={() => setWay("person")} data-testid="together-to-person">
          Someone here
        </button>
      </span>
      {way === "bank" ? (
        <>
          <KitField label="Account number">
            <input inputMode="numeric" maxLength={10} value={number} onChange={(e) => setNumber(e.target.value.replace(/\D/g, ""))} data-testid="together-account" />
          </KitField>
          <BankPicker label="Bank" value={bank} account={number} onChange={setBank} onList={setList} />
          <p role="status" className={now?.none ? "tk-field-error" : "tog-checked"} data-testid="together-name">
            {checking ? "Checking the name…" : now?.none ? "The bank has no account with that number. Check the number and the bank." : (now?.name ?? "")}
          </p>
          <ErrorBox error={act.error} />
          <button type="button" className="tk-cta" disabled={checking} onClick={done} data-testid="together-to-done">
            Done
          </button>
        </>
      ) : (
        <>
          <p className="hint">It goes to their Taskiem wallet, and the bank takes nothing.</p>
          <ul className="tog-rows">
            {members.map((m) => (
              <li key={m.person_id}>
                <button type="button" className="tog-choice" onClick={() => onDone({ kind: "person", id: m.person_id, name: m.you ? "You" : m.name, you: m.you })}>
                  <span className="tog-face" aria-hidden="true">
                    <ChatAvatar name={m.name} logo={m.person?.photo?.url} />
                  </span>
                  <strong className="grow">{m.you ? "You" : m.name}</strong>
                  <Icon name="chevron" />
                </button>
              </li>
            ))}
          </ul>
        </>
      )}
    </>
  );
}

// --- the flats, in the group's info ---

/** "Pay together" in the group's info, once the group has a wallet: its
 * flats, which are yours, and who may ask. */
export function TogetherFlats({ group, admin }: { group: string; admin: boolean }) {
  const base = baseOf(group);
  const load = useLoad(() => get<GroupUnits>(`${base}/units`).catch((e: unknown) => (e instanceof ApiError && e.status < 500 ? undefined : Promise.reject(e))), [base]);
  const [fresh, setFresh] = useState<GroupUnits>();
  useEffect(() => setFresh(undefined), [load.data]);
  const [sheet, setSheet] = useState<{ k: "count" } | { k: "name"; id?: string; was: string } | undefined>();
  const [name, setName] = useState("");
  const [n, setN] = useState("6");
  const [called, setCalled] = useState("Flat");
  const [mine, setMine] = useState<Set<string>>(new Set());
  const act = useAction();
  const sure = useConfirm();
  const u = fresh ?? load.data;
  if (!u) return null;
  const now = u.units.map((x) => ({ id: x.id as string | undefined, label: x.label }));
  const save = (body: Record<string, unknown>, said: string) => act.run(async () => setFresh(await put<GroupUnits>(`${base}/units`, body)), said);
  const own = (id: string, label: string, was: boolean) =>
    void act.run(async () => setFresh(await put<GroupUnits>(`${base}/units/mine`, { unit_ids: u.units.filter((x) => (x.id === id ? !was : x.mine)).map((x) => x.id) })), was ? `${label} is not yours` : `${label} is yours`);
  const remove = async (id: string, label: string) => {
    if (await sure.confirm({ title: `Take ${label} off?`, body: "It is not asked for the next bills. One it was asked for already stays as it is.", ok: "Take it off", danger: true })) await save({ building: true, units: now.filter((x) => x.id !== id) }, `${label} is off`);
  };
  const open = (id: string | undefined, was: string) => {
    setName(was);
    setSheet({ k: "name", id, was });
  };
  return (
    <section className="card" aria-labelledby="group-together-h" data-testid="group-together">
      <h2 id="group-together-h">Pay together</h2>
      <ErrorBox error={act.error} />
      <p className="hint">{u.building ? `${togetherCount(u.units.length, togetherUnitsPlace(u))}. Each ${togetherUnitsPlace(u)} has one share of a bill.` : "Each person has one share of a bill."}</p>
      {u.building && (
        <ul className="tog-rows tog-units">
          {u.units.map((x) => (
            <li key={x.id}>
              <span className="grow">
                <strong>{x.label}</strong>
                <span className="sub">{x.mine ? (x.people.length > 1 ? `You and ${x.people.length - 1} more` : "You") : togetherWho(x.people) || "No one yet"}</span>
              </span>
              <span className="row-actions">
                <button type="button" className="small" disabled={act.busy} onClick={() => own(x.id, x.label, x.mine)}>
                  {x.mine ? "Not mine" : "It is mine"}
                  <span className="sr-only">: {x.label}</span>
                </button>
                {u.can_edit && (
                  <button type="button" className="small" disabled={act.busy} onClick={() => open(x.id, x.label)}>
                    Change<span className="sr-only"> {x.label}</span>
                  </button>
                )}
              </span>
            </li>
          ))}
        </ul>
      )}
      {u.can_edit && (
        <div className="row-actions">
          <button type="button" className="small" disabled={act.busy} onClick={() => (u.building ? open(undefined, "") : setSheet({ k: "count" }))} data-testid="together-add-flat">
            {u.building ? `Add a ${togetherUnitsPlace(u)}` : "Share by flat, shop or house"}
          </button>
        </div>
      )}
      {admin && typeof u.building === "boolean" && (
        <label className="switch-line tog-switch">
          <input
            type="checkbox"
            role="switch"
            checked={u.only_admins_ask}
            disabled={act.busy}
            onChange={(e) => void save({ building: u.building, units: now, only_admins_ask: e.target.checked }, e.target.checked ? "Only admins may ask" : "Anyone here may ask")}
            data-testid="together-only-admins"
          />{" "}
          <span>
            Only admins may ask
            <span className="hint block">Off: anyone here may ask the group to pay for something.</span>
          </span>
        </label>
      )}
      {sheet?.k === "name" && (
        <Sheet
          title={sheet.id ? sheet.was : `Add a ${togetherUnitsPlace(u)}`}
          onClose={() => setSheet(undefined)}
          footer={
            <button
              type="button"
              className="tk-cta"
              disabled={act.busy || !name.trim()}
              onClick={() => {
                const label = name.trim();
                setSheet(undefined);
                void save({ building: true, units: sheet.id ? now.map((x) => (x.id === sheet.id ? { ...x, label } : x)) : [...now, { label }] }, "Saved");
              }}
            >
              Save
            </button>
          }
        >
          <div className="tk-form-body">
            <KitField label="What it is called">
              <input value={name} maxLength={40} onChange={(e) => setName(e.target.value)} data-testid="together-flat-name" />
            </KitField>
            {sheet.id && u.units.length > 2 && (
              <button
                type="button"
                className="tk-btn soft danger"
                onClick={() => {
                  setSheet(undefined);
                  void remove(sheet.id ?? "", sheet.was);
                }}
                data-testid="together-flat-off"
              >
                Take {sheet.was} off
              </button>
            )}
          </div>
        </Sheet>
      )}
      {sheet?.k === "count" && (
        <Sheet
          title={`Your ${calledPlace(called)}s`}
          onClose={() => setSheet(undefined)}
          footer={
            <button
              type="button"
              className="tk-cta"
              disabled={act.busy || !countOK(n)}
              onClick={() => {
                setSheet(undefined);
                void save(unitsBody(true, n, called, mine), "Saved");
              }}
            >
              Save
            </button>
          }
        >
          <div className="tk-form-body">
            <CountFields n={n} called={called} mine={mine} onN={setN} onCalled={setCalled} onMine={setMine} />
          </div>
        </Sheet>
      )}
      {sure.node}
    </section>
  );
}

