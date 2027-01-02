import { Fragment, useRef, useState, type ReactNode } from "react";
import { Link, useParams } from "react-router-dom";
import { ApiError, get, post } from "../api";
import { brandFile } from "../brand";
import { Icon } from "../icons";
import { KitField, Sheet, useSheetHold } from "../kit";
import {
  agreeFacts,
  agreeFigure,
  agreementFacts,
  agreementLine,
  agreementNeeds,
  agreementPath,
  agreePromise,
  agreeSheet,
  asksEach,
  endedWords,
  howOften,
  lastDay,
  low,
  priceWaits,
  repeatReason,
  repeatStands,
  soon,
  upTo,
  type AppAgreement,
  type AppPrice,
  type AppRepeat,
  type AppRepeatMoment,
  agreementPayPath,
} from "../lib/apprepeat";
import { appDay, appsAt, type AppCard } from "../lib/bizapps";
import { lagosDay } from "../lib/bookings";
import { naira } from "../lib/invoices";
import { clock } from "../lib/linkchat";
import { useLookAgain } from "../lib/lookagain";
import { inTelegram } from "../lib/miniapp";
import { PIN_DIGITS } from "../lib/pin";
import { pageLink, youMoneyOn, type YouWalletView } from "../lib/youMoney";
import { passkeysSupported, stepUpAssert } from "../passkeys";
import { toast } from "../toast";
import { EmptyState, ErrorBox, errorText, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";
import { NoVoice } from "../voice";
import { AppHead, AppMark, AppName, Pairs, type AppSheetOf } from "./BizAppCard";
import { AppSlow } from "./BizAppPay";
import { SlipAct } from "./ChatBuySlip";
import { AskOwner } from "./BizAppInside";
import { useConfirm } from "./ConfirmSheet";
import { TelegramReceipt } from "./PaySheet";
import { AddMoney } from "./Wallet";

// Repeated payments (docs/spec/business-apps.md §14.5; the server's
// api/person_apps_repeat.go): what a person agreed to pay a business app
// again and again from their wallet. The cards of it in the Taskiem chat
// (asked to agree, the day before, paid, not paid, a new price), the yes
// with their PIN or passkey, and the pages "Repeated payments". The phone
// app's biz_app_repeat.dart says the same.

const today = () => lagosDay(new Date().toISOString());
export const agreementPage = (id: string) => `${inTelegram() ? "/tg/plan" : repeatsPage()}/${encodeURIComponent(id)}`;
/** Repeated payments: a person's on You, or the business's. */
export const repeatsPage = () => (youMoneyOn() ? "/you/repeated-payments" : "/apps/repeated-payments");
/** A business's is agreed to, skipped and stopped by its owners alone. */
const mayAgree = (g: AppAgreement) => !g.shop || !!g.may_agree;

// --- the yes ---

/** How a yes may be proved, as the server's refusal says. */
export interface AgreeAsk {
  g: AppAgreement;
  pin: boolean;
  /** What a passkey is asked for; "" where this browser or the server takes none. */
  passkey: string;
}

const sendYes = (g: AppAgreement, proof: { pin?: string; passkey?: unknown }) =>
  g.price ? post<{ agreement: AppAgreement }>(agreementPath(g.id, "price"), { agree: true, amount_kobo: g.price.amount_kobo, ...proof }) : post<{ agreement: AppAgreement }>(agreementPath(g.id, "agree"), proof);

/** Asks the server to agree: how it is to be proved, or nothing when it is done. */
export async function startAgree(g: AppAgreement): Promise<AgreeAsk | undefined> {
  try {
    await sendYes(g, {});
    return undefined;
  } catch (e) {
    if (!(e instanceof ApiError) || e.status !== 403 || e.body.step_up !== "required") throw e;
    const methods = Array.isArray(e.body.methods) ? (e.body.methods as string[]) : [];
    const pin = methods.includes("pin");
    const passkey = methods.includes("passkey") && passkeysSupported() && !inTelegram() && typeof e.body.target === "string" ? e.body.target : "";
    if (!pin && !passkey) throw e;
    return { g, pin, passkey };
  }
}

/** Whom, how much and until when, and the PIN. The later ones ask for none. */
export function AgreeSheet({ ask, onClose, onDone }: { ask: AgreeAsk; onClose: () => void; onDone: () => void }) {
  const { g } = ask;
  const [pin, setPin] = useState("");
  const [wrong, setWrong] = useState("");
  const act = useAction();
  const { title, pairs } = agreeSheet(g);
  const go = (way: "pin" | "passkey") =>
    void act.run(async () => {
      setWrong("");
      try {
        await sendYes(g, way === "pin" ? { pin } : { passkey: await stepUpAssert("money.pay", ask.passkey) });
      } catch (e) {
        setPin("");
        if (e instanceof ApiError && e.body.code === "pin_wrong") return setWrong(e.message);
        if (e instanceof ApiError && e.status === 409) {
          // Another price, or it is over: what is shown is not what is so.
          toast(e.message, "error");
          onClose();
          onDone();
          return;
        }
        throw e;
      }
      toast(`Agreed with ${g.app}`, "success");
      onClose();
      onDone();
    }, false);
  return (
    <Sheet
      title={title}
      sub={<AppName name={g.to} />}
      lead={<AppMark name={g.app} colour={g.colour ?? ""} size={46} />}
      onClose={onClose}
      testid="app-agree"
      footer={
        <button type="button" className="tk-cta" disabled={act.busy || (ask.pin && pin.length !== PIN_DIGITS)} onClick={() => go(ask.pin ? "pin" : "passkey")} data-testid="app-agree-go">
          {act.busy ? "One moment…" : ask.pin ? "Agree" : "Agree with my passkey"}
        </button>
      }
    >
      <div className="ba-sheet">
        <Hold busy={act.busy} />
        <Pairs pairs={pairs} />
        <p className="ba-note ba-later">
          <Icon name="bell" />
          <span className="ba-plain">Later payments go by themselves, without your PIN.</span>
        </p>
        {ask.pin && (
          <>
            {/* No microphone while the PIN is asked. */}
            <NoVoice />
            <KitField label="Your Taskiem PIN" hint={inTelegram() ? "Telegram does not see it, and it is not in the chat." : "Taskiem never asks for your PIN in a message."} error={wrong && !act.busy ? wrong : undefined}>
              <input
                type="password"
                className="ba-pin"
                inputMode="numeric"
                autoComplete="off"
                autoFocus
                maxLength={PIN_DIGITS}
                value={pin}
                onChange={(e) => setPin(e.target.value.replace(/\D/g, ""))}
                onKeyDown={(e) => e.key === "Enter" && pin.length === PIN_DIGITS && !act.busy && go("pin")}
              />
            </KitField>
            {ask.passkey && (
              <button type="button" className="link" disabled={act.busy} onClick={() => go("passkey")}>
                Use my passkey instead
              </button>
            )}
          </>
        )}
        <ErrorBox error={act.error} />
      </div>
    </Sheet>
  );
}

/** Its answer is shown: a yes on its way is not cut off. */
function Hold({ busy }: { busy: boolean }) {
  useSheetHold(busy);
  return null;
}

/** Their wallet's own number, to send money to from any bank. */
export function AddMoneySheet({ onClose }: { onClose: () => void }) {
  const you = youMoneyOn();
  const w = useLoad<{ account_number: string | null; bank_name: string; account_name: string } | null>(
    () => (you ? get<YouWalletView>("/v1/me/wallet").then((v) => v.wallet) : get<{ add_money?: { account_number: string; bank_name: string; account_name: string } }>("/v1/payments/balance").then((b) => b.add_money ?? null)),
    [you],
  );
  return (
    <Sheet title="Add money" onClose={onClose} testid="app-add-money">
      <div className="ba-sheet">
        <ErrorBox error={w.error} />
        {w.data === undefined && !w.error && <Skeleton rows={2} />}
        {w.data?.account_number ? <AddMoney number={w.data.account_number} bank={w.data.bank_name} name={w.data.account_name} /> : w.data !== undefined && <p>Your account number is on its way. Try again in a minute.</p>}
        <p className="ba-sub">We try the payment again by ourselves.</p>
      </div>
    </Sheet>
  );
}

// --- the cards ---

const Figure = ({ of: [big, under] }: { of: [string, string] }) => (
  <>
    <div className="ba-title">
      <span className="ba-figure">{big}</span>
    </div>
    <p className="ba-sub">{under}</p>
  </>
);
const Says = ({ icon, bold, children, good }: { icon: string; bold: string; children?: ReactNode; good?: boolean }) => (
  <p className={`ba-note${good ? " ba-good" : ""}`} role="status">
    <Icon name={icon} />
    <span>
      {bold} <span className="ba-plain">{children}</span>
    </span>
  </p>
);
const Stamp = ({ tone, children }: { tone: string; children: ReactNode }) => <span className={`tk-slip-stamp ${tone}`}>{children}</span>;

/** What someone is asked to agree to; the company's own page draws it too. */
export const AgreeAsked = ({ g, day = today() }: { g: AppAgreement; day?: string }) => (
  <>
    <AppHead c={{ name: g.app, colour: g.colour ?? "" }} big line={g.for} />
    <Figure of={agreeFigure(g)} />
    <Pairs pairs={agreeFacts(g, day)} />
    <p className="ba-sub">{agreePromise(g)}</p>
  </>
);

/** A card of it in the Taskiem chat. */
export function AppAgreeCard({ c, g, r, onChanged, onSheet }: { c: AppCard; g: AppAgreement; r?: AppRepeatMoment; onChanged: () => void; onSheet: (s: AppSheetOf) => void }) {
  const [busy, setBusy] = useState(false);
  /** When one held off was tried again. */
  const [tried, setTried] = useState("");
  const box = useRef<HTMLElement>(null);
  const moving = r?.payment?.state === "paying" || (c.view === "agree" && g.first?.state === "paying");
  useLookAgain(box, moving ? "quick" : "", !moving && !(c.view === "agree" && g.state === "asked"), onChanged);
  const run = (what: () => Promise<unknown>) => {
    if (busy) return;
    setBusy(true);
    void what()
      .catch((e: unknown) => toast(errorText(e), "error"))
      .then(() => {
        setBusy(false);
        // Done or refused, the card is what the server says it is now.
        onChanged();
      });
  };
  const agree = () =>
    run(async () => {
      const ask = await startAgree(g);
      if (ask) onSheet({ k: "agree", ask });
    });
  const plan = (quiet = false) => (
    <Link className={`tk-slip-act${quiet ? " quiet" : ""}`} to={agreementPage(g.id)}>
      See the plan<span className="sr-only"> with {g.app}</span>
    </Link>
  );
  const acts = (...all: ReactNode[]) => {
    const on = all.filter(Boolean);
    return on.length > 0 && <div className={`tk-slip-acts${on.length === 1 ? " ba-one" : ""}`}>{on.map((x, i) => <Fragment key={i}>{x}</Fragment>)}</div>;
  };
  const receipt = (d: AppRepeat) =>
    d.payment &&
    (inTelegram() ? (
      <TelegramReceipt payment={d.payment} />
    ) : (
      <Link className="tk-slip-act quiet" to={pageLink(`/payments/${encodeURIComponent(d.payment)}`)}>
        Receipt<span className="sr-only"> for {naira(d.amount_kobo)}</span>
      </Link>
    ));
  const skip = (d: AppRepeat) =>
    d.can_skip && (
      <SlipAct quiet disabled={busy} what={`: ${appDay(d.on)}, ${g.app}`} onClick={() => run(() => post(agreementPayPath(d.id ?? "", "skip")))} testid="app-skip">
        Skip this one
      </SlipAct>
    );
  const add = (
    <SlipAct disabled={busy} what="to your wallet" onClick={() => onSheet({ k: "money" })}>
      Add money
    </SlipAct>
  );
  const head = (line = g.for, end?: ReactNode) => <AppHead c={{ name: g.app, colour: g.colour || c.colour }} big line={line} end={end} />;
  const frame = (state: string, inside: ReactNode) => (
    <article ref={box} className="tk-approval tk-slip ba-card" aria-label={`${g.app}, ${g.for}`} data-testid="app-card" data-view={c.view} data-state={state}>
      {inside}
    </article>
  );

  if (c.view === "agree" || !r) {
    const figure = <Figure of={agreeFigure(g)} />;
    const f = g.first;
    switch (g.state) {
      case "asked":
        return frame(
          "asked",
          <>
            <AgreeAsked g={{ ...g, colour: g.colour || c.colour }} />
            {g.slow && <AppSlow name={g.app} />}
            {acts(
              <SlipAct quiet disabled={busy} what={`: ${g.for}, ${g.app}`} onClick={() => run(() => post(agreementPath(g.id, "decline")))}>
                Not now
              </SlipAct>,
              mayAgree(g) ? (
                <SlipAct disabled={busy} what={`to pay ${g.app}`} onClick={agree} testid="app-agree-open">
                  {busy ? "One moment…" : "Agree"}
                </SlipAct>
              ) : (
                <AskOwner path={agreementPath(g.id, "ask-owner")} what={`to agree to pay ${g.app}`} />
              ),
            )}
          </>,
        );
      case "held":
        return frame(
          "held",
          <>
            {head()}
            {figure}
            <Says icon="clock" bold={`${g.app} isn’t receiving payments right now.`}>
              You have not been charged.
            </Says>
            {tried && (
              <p className="ba-sub" role="status">
                Still not receiving payments at {clock(tried)}.
              </p>
            )}
            {acts(
              <SlipAct disabled={busy} what={`: ${g.app}`} onClick={() => (setTried(new Date().toISOString()), onChanged())}>
                Try again
              </SlipAct>,
            )}
          </>,
        );
      case "agreed":
        return frame(
          "agreed",
          <>
            {head(g.for, <Stamp tone="ok">Agreed</Stamp>)}
            {figure}
            <Pairs
              pairs={[
                ...(f
                  ? [{ label: "Today", value: { paid: `${naira(f.amount_kobo)} paid`, paying: `${naira(f.amount_kobo)}, on its way`, skipped: "Not paid", missed: "Not paid", cancelled: "Not paid", unpaid: "Not paid yet" }[f.state ?? ""] ?? naira(f.amount_kobo) }]
                  : []),
                ...(g.next ? [{ label: "Next", value: appDay(g.next.on) }] : []),
                { label: "Until", value: lastDay(g) },
              ]}
            />
            {f?.state === "unpaid" && (
              <p className="ba-sub">
                {repeatReason(f, g.app, undefined, g.shop)} Nothing was taken.{f.try_until ? ` We try again until ${appDay(f.try_until)}.` : ""}
              </p>
            )}
            {acts(f?.state === "paid" && receipt(f), plan())}
          </>,
        );
      case "ended":
        return frame(
          "ended",
          <>
            {head()}
            {figure}
            <p className="ba-sub">{endedWords(g)}. Nothing more is taken.</p>
            {acts(plan())}
          </>,
        );
    }
    return frame(
      g.state,
      <>
        {head()}
        {figure}
        <p className="ba-sub">
          {{ declined: `${g.shop ? "Not now was said to this." : "You said not now."} Nothing was paid.`, cancelled: `${g.app} is not asking for this any more. Nothing was paid.` }[g.state] ?? "The time to agree to this is over. Ask again if you still want it."}
        </p>
      </>,
    );
  }

  const d = r.payment, p = g.price;
  if (r.moment === "price" && p) return frame(priceWaits(g) ? "asked" : "", <PriceSays g={g} p={p} head={head} acts={acts} agree={agree} plan={plan()} busy={busy} onNo={() => run(() => post(agreementPath(g.id, "price"), { agree: false, amount_kobo: p.amount_kobo }))} />);
  if (r.moment === "ended" && g.ended_why === "company") {
    const h = c.help;
    return frame(
      "ended",
      <>
        {head()}
        <Says icon="info" bold={`${g.app} ended ${g.shop ? "the" : "your"} ${g.every}ly payments.`}>
          Nothing more will be taken from {g.shop ? "the business" : "your"} wallet.
        </Says>
        {!!g.paid_times && (
          <Pairs
            pairs={[
              { label: g.shop ? "Paid" : "You paid", value: `${g.paid_times === 1 ? "Once" : `${g.paid_times} times`}, ${naira(g.paid_kobo ?? 0)}` },
              ...(g.last_paid ? [{ label: "Last one", value: appDay(g.last_paid) }] : []),
            ]}
          />
        )}
        <p className="ba-sub">Your plan at {g.app} may end too. Ask them.</p>
        {acts(
          <Link className={`tk-slip-act${h?.phone || h?.email ? " quiet" : ""}`} to={agreementPage(g.id)}>
            See payments<span className="sr-only"> to {g.app}</span>
          </Link>,
          (h?.phone || h?.email) && (
            <a className="tk-slip-act" href={h.phone ? `tel:${h.phone}` : `mailto:${h.email}`}>
              Talk to {g.app}
            </a>
          ),
        )}
      </>,
    );
  }
  if (r.moment === "ended" || !d)
    return frame(
      "ended",
      <>
        {head()}
        <p className="ba-sub">{g.shop ? "These" : "Your"} payments have ended. {endedWords(g)}. Nothing more is taken.</p>
        {acts(plan())}
      </>,
    );
  const amount = naira(d.amount_kobo);
  const next = g.state === "agreed" && g.next && <Pairs pairs={[{ label: "Next", value: `${naira(g.next.amount_kobo)} on ${appDay(g.next.on)}` }]} />;
  const covers = `${d.for || g.for}, to ${appDay(d.covers ?? d.on)}`;
  if ((d.state === "told" || d.state === "planned") && g.state === "agreed") {
    const has = r.wallet_kobo;
    const short = has !== undefined && has < d.amount_kobo;
    return frame(
      "told",
      <>
        {/* From Taskiem itself, not from the company. */}
        <div className="ba-head">
          <img src={brandFile("mark.svg")} alt="" width={26} height={26} />
          <span className="ba-head-words">
            <b>Taskiem</b>
          </span>
        </div>
        <Figure of={[amount, `To ${g.app} ${soon(d.on, today())}, for your ${low(d.for || g.for)}`]} />
        {has !== undefined && <Pairs pairs={[{ label: g.shop ? "The business wallet has" : "Your wallet has", value: naira(has) }, ...(short ? [] : [{ label: "After this", value: naira(has - d.amount_kobo) }])]} />}
        {short && (
          <Says icon="warn" bold={`You need ${naira(d.amount_kobo - has)} more`}>
            in {g.shop ? "the business wallet" : "your wallet"} by then.
          </Says>
        )}
        {g.waiting && (
          <Says icon="clock" bold={`${g.app} can’t confirm payments right now.`}>
            This waits until it can.
          </Says>
        )}
        {acts(skip(d), short ? add : plan())}
      </>,
    );
  }
  switch (d.state) {
    case "paying":
      return frame(
        "paying",
        <>
          {head(g.for, <Stamp tone="warn">On its way</Stamp>)}
          <Figure of={[amount, covers]} />
          {acts(plan())}
        </>,
      );
    case "paid":
      return frame(
        "paid",
        <>
          <div className="ba-head">
            <span className="ba-head-words">
              <span className="ba-row-sub">{g.app}</span>
            </span>
            <Stamp tone="ok">Paid</Stamp>
          </div>
          <Figure of={[amount, covers]} />
          {g.next && g.state === "agreed" && <Pairs pairs={[{ label: "Next", value: appDay(g.next.on) }]} />}
          {acts(receipt(d), plan())}
        </>,
      );
    case "skipped":
      return frame(
        "skipped",
        <>
          {head()}
          <Says icon="check" good bold={g.shop ? `${appDay(d.on)} was skipped.` : `You skipped ${appDay(d.on)}.`}>
            Nothing will be taken. We have told {g.app}.
          </Says>
          {next}
          {acts(
            d.can_undo && (
              <SlipAct quiet disabled={busy} what={`skipping ${appDay(d.on)}, ${g.app}`} onClick={() => run(() => post(agreementPayPath(d.id ?? "", "unskip")))}>
                Undo
              </SlipAct>
            ),
            plan(),
          )}
        </>,
      );
    case "unpaid":
      return frame(
        "unpaid",
        <>
          {head()}
          <Says icon="clock" bold={`${amount} was not paid.`}>
            {repeatReason(d, g.app, r.wallet_kobo, g.shop)} Nothing was taken.
          </Says>
          {d.try_until && (
            <p className="ba-sub">
              We try again until {appDay(d.try_until)}, then tell you and {g.app}.
            </p>
          )}
          {acts(skip(d), !d.why || d.why === "no_money" ? add : plan())}
        </>,
      );
    case "missed":
      return frame(
        "missed",
        <>
          {head()}
          <Says icon="warn" bold={`${amount} was not paid,`}>
            and we stopped trying. Nothing was taken. We have told {g.app}.
          </Says>
          {next}
          {acts(plan())}
        </>,
      );
  }
  return frame(
    d.state ?? "",
    <>
      {head()}
      <p className="ba-sub">
        {amount} for {appDay(d.on)} will not be taken.
      </p>
      {acts(plan())}
    </>,
  );
}

function PriceSays({ g, p, head, acts, agree, plan, busy, onNo }: { g: AppAgreement; p: AppPrice; head: (line: string) => ReactNode; acts: (...all: ReactNode[]) => ReactNode; agree: () => void; plan: ReactNode; busy: boolean; onNo: () => void }) {
  const n = naira(p.amount_kobo), less = p.amount_kobo < g.amount_kobo;
  const open = priceWaits(g) && mayAgree(g);
  if (p.kept)
    return (
      <>
        {head("The old price stays")}
        <Figure of={[`${asksEach(g) ? "Up to " : ""}${n} a ${g.every}`, "The new price is off."]} />
        <p className="ba-sub">{p.over ? `You pay ${naira(g.amount_kobo)} now.` : "You pay what you paid before. There is nothing to do."}</p>
        {acts(plan)}
      </>
    );
  return (
    <>
      {head("New price")}
      <Figure of={[`${asksEach(g) ? "Up to " : ""}${n} a ${g.every}`, `From ${appDay(p.from)}.${p.over || p.amount_kobo === g.amount_kobo ? "" : ` You pay ${naira(g.amount_kobo)} now.`}`]} />
      {p.why && <Pairs pairs={[{ label: `${g.app} says`, value: p.why }]} />}
      <p className="ba-sub">
        {open
          ? `Nothing changes unless you agree. If you don’t, your payments end after ${appDay(p.before)}.`
          : p.started
            ? "This is what you pay now."
          : p.over
            ? `This price is off. You pay ${naira(g.amount_kobo)}.`
          : less
            ? "You pay less, so there is nothing to agree to."
            : p.agreed
              ? "You agreed to this."
              : g.state === "ended"
                ? "Your payments have ended. Nothing more is taken."
                : p.agreed === undefined
                  ? `An owner answers this. If nobody agrees, the payments end after ${appDay(p.before)}.`
                  : `${g.shop ? "No owner agreed." : "You did not agree."} Your payments end after ${appDay(p.before)}.`}
      </p>
      {acts(
        open && (
          <SlipAct quiet disabled={busy} what={`to ${n}, ${g.app}`} onClick={onNo}>
            Don’t agree
          </SlipAct>
        ),
        open || (p.agreed === false && g.state === "agreed" && mayAgree(g)) ? (
          <SlipAct disabled={busy} onClick={agree} testid="app-agree-open">
            {busy ? "One moment…" : `Agree to ${n}`}
          </SlipAct>
        ) : (
          plan
        ),
      )}
    </>
  );
}

/** A new price as a person is asked about it: what the company is shown before it asks. */
export function PriceAsked({ g }: { g: AppAgreement }) {
  if (!g.price) return null;
  const acts = (...all: ReactNode[]) => (
    <div className="tk-slip-acts" aria-hidden="true" inert>
      {all.filter(Boolean).map((x, i) => (
        <Fragment key={i}>{x}</Fragment>
      ))}
    </div>
  );
  return <PriceSays g={g} p={g.price} head={(line) => <AppHead c={{ name: g.app, colour: g.colour ?? "" }} big line={line} />} acts={acts} agree={() => undefined} plan={<span className="tk-slip-act">See the plan</span>} busy={false} onNo={() => undefined} />;
}

// --- the pages ---

/** Repeated payments: what they agreed to, and what has ended. */
export function AgreementsPage() {
  const got = useLoad(() => get<{ agreements: AppAgreement[] }>(appsAt("app-agreements")).then((r) => r.agreements ?? []), []);
  const all = got.data ?? [];
  const list = (label: string, gs: AppAgreement[]) =>
    gs.length > 0 && (
      <ul className="items" aria-label={label}>
        {gs.map((g) => {
          const needs = agreementNeeds(g);
          return (
            <li key={g.id} data-testid="agreement">
              <Link className="item" to={agreementPage(g.id)}>
                <AppMark name={g.app} colour={g.colour ?? ""} size={40} />
                <span className="grow">
                  <span className="item-top">
                    <span className="title">{g.app}</span>
                    <strong>{upTo(g)}</strong>
                  </span>
                  <span className="sub">{agreementLine(g, today())}</span>
                  {(needs || (asksEach(g) && g.state !== "ended")) && <span className={`ba-row-sub${needs ? " warn" : ""}`}>{needs || "It asks for each payment"}</span>}
                </span>
              </Link>
            </li>
          );
        })}
      </ul>
    );
  const over = all.filter((g) => g.state === "ended");
  return (
    <>
      <p className="crumbs">
        {youMoneyOn() ? <Link to="/you/settings">Back to Settings</Link> : <Link to="/apps">Back to Apps</Link>}
      </p>
      <PageHeader title="Repeated payments" description={youMoneyOn() ? "What you agreed to pay companies’ apps, paid from your wallet." : "What the business agreed to pay companies’ apps, paid from its wallet."} />
      <ErrorBox error={got.error} />
      {!got.data && !got.error && <Skeleton rows={3} />}
      {got.data && all.length === 0 && <EmptyState icon="calendar">No repeated payments. When {youMoneyOn() ? "you agree" : "an owner agrees"} to pay an app every month, it shows here, and here {youMoneyOn() ? "you stop" : "they stop"} it.</EmptyState>}
      {list("What you agreed to", all.filter((g) => g.state !== "ended"))}
      {over.length > 0 && <h2>Ended</h2>}
      {list("Ended", over)}
    </>
  );
}

const SKIPPED = new Set(["skipped", "cancelled"]);

/** One of them: how it stands, each payment, and the way out. */
export function AgreementPage() {
  const { id = "" } = useParams();
  const got = useLoad(() => get<{ agreement: AppAgreement }>(agreementPath(id)).then((r) => r.agreement), [id]);
  const act = useAction();
  const sure = useConfirm();
  const [ask, setAsk] = useState<AgreeAsk>();
  const g = got.data;
  const back = (
    <p className="crumbs">
      <Link to={inTelegram() ? "/tg/apps" : repeatsPage()}>{inTelegram() ? "Back to Your apps" : "Back to Repeated payments"}</Link>
    </p>
  );
  if (!g)
    return (
      <>
        {back}
        {got.error ? got.error instanceof ApiError && got.error.status === 404 ? <p className="notice">This is not one of your repeated payments.</p> : <ErrorBox error={got.error} /> : <Skeleton rows={4} />}
      </>
    );
  const run = (what: () => Promise<unknown>, done: string | false = false) =>
    void act.run(async () => {
      await what();
      got.reload();
    }, done);
  const on = g.state === "agreed", p = g.price;
  const turn = (d: AppRepeat, way: "skip" | "unskip") => () => run(() => post(agreementPayPath(d.id ?? "", way)));
  const near = [g.now, g.next].filter((d): d is AppRepeat => !!d);
  const undo = near.find((d) => d.can_undo), skip = near.find((d) => d.can_skip);
  const answer = on && p && p.agreed !== true && p.amount_kobo > g.amount_kobo;
  const stop = async () => {
    const yes = await sure.confirm({ title: `Stop paying ${g.app}?`, body: `Nothing more is taken from ${g.shop ? "the business wallet" : "your wallet"}. Your plan at ${g.app} may end too. Ask them.`, ok: "Stop these payments", cancel: "Keep them", danger: true });
    if (yes) run(() => post(agreementPath(g.id, "stop")), "Stopped");
  };
  const made = (g.payments ?? []).filter((d) => d.state !== "planned");
  return (
    <>
      {back}
      <header className="ba-top">
        <AppMark name={g.app} colour={g.colour ?? ""} size={54} />
        <div>
          <h1>{g.app}</h1>
          <p className="sub">
            <AppName name={g.to} />
          </p>
          <p className="sub">{g.for}</p>
        </div>
      </header>
      <section className="card ba-plan" data-testid="agreement-page">
        <div className="ba-title">
          <span className="ba-figure">{upTo(g)}</span>
        </div>
        <p className="ba-sub">{howOften(g)}</p>
        <Pairs pairs={agreementFacts(g, today())} />
        {g.state === "ended" && <p className="ba-sub">{endedWords(g)}. Nothing more is taken.</p>}
        {on && g.waiting && <p className="ba-sub">{g.app} can’t confirm payments right now. These wait until it can.</p>}
        {on && asksEach(g) && <p className="ba-sub">{agreePromise(g)}</p>}
        {on && p && (
          <p className="ba-sub" data-testid="agreement-price">
            {naira(p.amount_kobo)} a {g.every} from {appDay(p.from)}.{p.why ? ` ${g.app} says: ${p.why}.` : ""}
            {answer ? (p.agreed === undefined ? ` If ${g.shop ? "no owner agrees" : "you don’t agree"}, your payments end after ${appDay(p.before)}.` : ` ${g.shop ? "No owner agreed" : "You did not agree"}, so your payments end after ${appDay(p.before)}.`) : ""}
          </p>
        )}
        {answer && mayAgree(g) && (
          <div className="row-actions">
            <button type="button" className="primary" disabled={act.busy} onClick={() =>
                void act.run(async () => {
                  try {
                    const how = await startAgree(g);
                    setAsk(how);
                    if (!how) got.reload(); // agreed to already, here or by another owner
                  } catch (e) {
                    got.reload(); // another price, or it ended
                    throw e;
                  }
                }, false)
              }>
              Agree to {naira(p.amount_kobo)}
            </button>
          </div>
        )}
        <h2>Payments</h2>
        {made.length === 0 && <p className="hint">None yet.</p>}
        {made.length > 0 && (
          <ul className="items" aria-label="Payments">
            {made.map((d, i) => (
              <Row
                key={d.id ?? i}
                icon={d.state === "paid" ? "check" : d.state === "missed" || d.state === "unpaid" ? "warn" : SKIPPED.has(d.state ?? "") ? "close" : "clock"}
                title={appDay(d.on)}
                testid="agreement-payment"
                side={<strong>{naira(d.amount_kobo)}</strong>}
                sub={
                  <div className="sub">
                    {repeatStands(d, g.app, g.shop)}
                    {d.payment && !inTelegram() && (
                      <>
                        {" · "}
                        <Link to={pageLink(`/payments/${encodeURIComponent(d.payment)}`)}>
                          Receipt<span className="sr-only"> for {appDay(d.on)}</span>
                        </Link>
                      </>
                    )}
                  </div>
                }
              />
            ))}
          </ul>
        )}
        <ErrorBox error={act.error} />
        {on && !mayAgree(g) && <p className="hint">An owner of the business can skip one or stop these payments.</p>}
        {on && mayAgree(g) && (
          <>
            <div className="row-actions">
              {undo ? (
                <button type="button" disabled={act.busy} onClick={turn(undo, "unskip")}>
                  Pay {appDay(undo.on)} after all
                </button>
              ) : (
                skip && (
                  <button type="button" disabled={act.busy} onClick={turn(skip, "skip")}>
                    Skip {appDay(skip.on)}
                  </button>
                )
              )}
              <button type="button" className="danger" disabled={act.busy} onClick={() => void stop()} data-testid="agreement-stop">
                Stop these payments
              </button>
            </div>
            <p className="hint">Your plan at {g.app} may end too. Ask them.</p>
          </>
        )}
      </section>
      {ask && <AgreeSheet ask={ask} onClose={() => setAsk(undefined)} onDone={() => got.reload()} />}
      {sure.node}
    </>
  );
}
