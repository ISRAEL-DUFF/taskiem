import { useState, type ReactNode } from "react";
import { Link } from "react-router-dom";
import { patch, post } from "../api";
import { Icon } from "../icons";
import { KitField, Sheet } from "../kit";
import { appPath, appPayFacts, appPayWho, appsAt, orWords, appPaySays, appPayStamp, appPaySteps, appOld, type AppButton, type AppCard, type AppPay, type PersonApp } from "../lib/bizapps";
import { naira, toKobo } from "../lib/invoices";
import { clock } from "../lib/linkchat";
import { inTelegram } from "../lib/miniapp";
import { pageLink, youMoneyOn } from "../lib/youMoney";
import { ErrorBox, useAction } from "../ui";
import { AppButtons, AppFacts, AppHead, Pairs } from "./BizAppCard";
import { SlipAct } from "./ChatBuySlip";
import { AskOwner } from "./BizAppInside";
import { CopyLine } from "./PayByTransfer";
import { TelegramReceipt } from "./PaySheet";
import { WalletPay } from "./WalletPay";

// A payment a company's app asks for (docs/spec/business-apps.md §14),
// one card from the asking to the company's word that it has it. It is paid
// on Taskiem's own payment screen (WalletPay); the company names no account.
// The phone app's biz_app_pay.dart draws the same.

interface Account {
  account_number: string;
  bank_name: string;
  account_name: string;
  amount_kobo: number;
  expires_at?: string | null;
}

export function AppPayCard({ c, p, busy, onButton, onNumber, onNotNow, onChanged, call }: { c: AppCard; p: AppPay; busy: boolean; onButton: (b: AppButton) => void; /** An account number is shown. */ onNumber: () => void; onNotNow: () => void; onChanged: () => void; call: (quiet: boolean) => ReactNode }) {
  const [account, setAccount] = useState<Account>();
  const [copied, setCopied] = useState("");
  /** When it was tried again, and the company still took no payments. */
  const [tried, setTried] = useState("");
  const act = useAction();
  const amount = naira(p.amount_kobo);
  // One stamp: the company's own word, when its answer has one.
  const stamp = c.state === "paid" && c.answer?.state?.text ? undefined : appPayStamp(c.state);
  const head = <AppHead c={c} line={c.title} end={stamp && <span className={`tk-slip-stamp ${stamp.tone}`}>{stamp.word}</span>} />;
  const receipt = p.payment && (inTelegram() ? <TelegramReceipt payment={p.payment} /> : (
    <Link className="tk-slip-act quiet" to={pageLink(`/payments/${encodeURIComponent(p.payment)}`)}>
      Receipt<span className="sr-only"> for {amount}</span>
    </Link>
  ));
  if (c.state === "asked") {
    const byBank = () => void act.run(async () => (setAccount(await post<Account>(appsAt("app-payments", p.id, "transfer"))), onNumber()), false);
    return (
      <>
        {head}
        {c.answer ? (
          <AppFacts a={c.answer} />
        ) : (
          <div className="ba-title">
            <span className="ba-figure">{amount}</span>
          </div>
        )}
        <Pairs pairs={appPayFacts(p, !!c.answer)} />
        {c.note && (
          <p className="ba-note" role="status">
            <Icon name="file" />
            {c.note}
          </p>
        )}
        {account && (
          <div className="ba-transfer" data-testid="app-pay-account">
            <p className="ba-sub">Send exactly {amount} from your bank. This number is for this payment only.</p>
            <dl>
              <CopyLine label="Account number" shown={account.account_number} value={account.account_number} onCopied={setCopied} />
            </dl>
            <Pairs
              pairs={[
                { label: "Bank", value: account.bank_name },
                { label: "Name", value: account.account_name },
              ]}
            />
            <p className="ba-sub" role="status">
              {copied ? `Copied the ${copied}. ` : ""}This card says when the money comes.
            </p>
          </div>
        )}
        {p.from_wallet && !p.shop && !account && (
          <button type="button" className="link ba-other-way" disabled={busy || act.busy} onClick={byBank} data-testid="app-pay-bank">
            {act.busy ? "One moment…" : "Pay by bank transfer instead"}
          </button>
        )}
        <ErrorBox error={act.error} />
        <div className="tk-slip-acts">
          <SlipAct quiet disabled={busy || act.busy} what={`: ${amount} to ${c.name}`} onClick={onNotNow}>
            Not now
          </SlipAct>
          {p.shop && !p.may_pay ? (
            <AskOwner path={appsAt("app-payments", p.id, "ask-owner")} what={`to pay ${amount} to ${c.name}`} />
          ) : p.from_wallet || p.shop ? (
            <WalletPay pays={{ app: { payment_id: p.id } }} amountKobo={p.amount_kobo} words={`Pay ${amount}`} to={p.to} what={p.for} className="tk-slip-act" onPaid={onChanged} onChanged={onChanged} />
          ) : (
            !account && (
              <SlipAct disabled={busy || act.busy} onClick={byBank} testid="app-pay-bank">
                {act.busy ? "One moment…" : "Pay by bank transfer"}
              </SlipAct>
            )
          )}
        </div>
      </>
    );
  }
  // A business's, sent by someone whose payments an owner approves.
  if (c.state === "approval")
    return (
      <>
        {head}
        <div className="ba-title">
          <span className="ba-figure">{amount}</span>
        </div>
        <p className="ba-sub">{p.for}</p>
        <p className="ba-note" role="status">
          <Icon name="clock" />
          <span className="ba-plain">We have asked {orWords(p.waits_for ?? []) || "the owner"} to approve this. Nothing is paid yet.</span>
        </p>
        <Pairs pairs={appPayWho(p)} />
        <div className="tk-slip-acts ba-one">
          <SlipAct disabled={busy} what={`: ${amount} to ${c.name}`} onClick={onNotNow} testid="app-pay-cancel">
            Cancel it
          </SlipAct>
        </div>
      </>
    );
  if (c.state === "held")
    return (
      <>
        {head}
        <p className="ba-note" role="status">
          <Icon name="clock" />
          <span>
            {c.name} isn’t receiving payments right now. <span className="ba-plain">You have not been charged.</span>
          </span>
        </p>
        <Pairs
          pairs={[
            { label: "You wanted to pay", value: amount },
            { label: "For", value: p.for },
          ]}
        />
        {tried && (
          <p className="ba-sub" role="status">
            Still not receiving payments at {clock(tried)}.
          </p>
        )}
        <div className={`tk-slip-acts${call(true) ? "" : " ba-one"}`}>
          {call(true)}
          <SlipAct disabled={busy} what={`: ${amount} to ${c.name}`} onClick={() => (setTried(new Date().toISOString()), onChanged())} testid="app-pay-retry">
            Try again
          </SlipAct>
        </div>
      </>
    );
  if (c.state === "checking")
    return (
      <>
        {head}
        <div className="ba-title">
          <span className="ba-figure">{amount}</span>
        </div>
        <p className="ba-sub">{p.shop ? "Paid" : "You paid"}, for {p.for}</p>
        <p className="ba-note" role="status">
          <Icon name="clock" />
          <span className="ba-plain">{c.name} has your money and has not confirmed it yet. We keep asking. You will not pay twice.</span>
        </p>
        {p.back_kobo ? <p className="ba-sub">{naira(p.back_kobo)} was sent back.</p> : null}
        {(receipt || call(false)) && (
          <div className={`tk-slip-acts${receipt && call(false) ? "" : " ba-one"}`}>
            {receipt}
            {call(false)}
          </div>
        )}
      </>
    );
  const words = appPaySays(c, p);
  // Said by the company, once it has it.
  if (c.state === "paid")
    return (
      <>
        {head}
        {c.answer ? <AppFacts a={c.answer} onButton={appOld(c) ? undefined : onButton} busy={busy} /> : c.sorry && <p className="ba-says">{c.sorry}</p>}
        <p className="ba-sub">{words}</p>
        {p.shop && <Pairs pairs={appPayWho(p)} />}
        <AppButtons all={(c.answer?.buttons ?? c.buttons ?? []).filter((b) => !b.token || !appOld(c))} onButton={onButton} busy={busy} />
        {receipt && <div className="tk-slip-acts ba-one">{receipt}</div>}
      </>
    );
  const steps = appPaySteps(c, p);
  return (
    <>
      {head}
      <div className="ba-title">
        <span className="ba-figure">{amount}</span>
      </div>
      <p className="ba-sub">For {p.for}</p>
      {p.shop && <Pairs pairs={appPayWho(p)} />}
      {steps.length > 0 && <AppFacts a={{ type: "steps", steps }} />}
      {words && (
        <p className="ba-note" role="status">
          <Icon name={c.state === "untold" ? "warn" : c.state === "paying" ? "clock" : "file"} />
          {words}
        </p>
      )}
      {c.state === "expired" && c.note && <p className="ba-sub">{c.note}</p>}
      {(receipt || (steps.length > 0 && call(false))) && (
        <div className={`tk-slip-acts${receipt && steps.length > 0 && c.state !== "telling" && call(false) ? "" : " ba-one"}`}>
          {receipt}
          {steps.length > 0 && c.state !== "telling" && call(false)}
        </div>
      )}
    </>
  );
}

/** The most an app may be paid in a day, changed. */
export function AppDaySheet({ app: a, onClose, onSaved }: { app: PersonApp; onClose: () => void; onSaved: () => void }) {
  const [text, setText] = useState(String((a.day_limit_kobo ?? 0) / 100));
  const act = useAction();
  const kobo = toKobo(text);
  const good = kobo !== undefined && Number.isFinite(kobo) && kobo >= 0;
  const save = () =>
    void act.run(async () => {
      await patch(appPath(a.handle), { day_limit_kobo: kobo });
      onSaved();
      onClose();
    }, "Saved");
  return (
    <Sheet
      title={youMoneyOn() ? `Most you can pay ${a.name} in a day` : `The most to pay ${a.name} in a day`}
      onClose={onClose}
      testid="app-day"
      footer={
        <button type="button" className="tk-cta" disabled={!good || act.busy} onClick={save} data-testid="app-day-save">
          {act.busy ? "Saving…" : "Save"}
        </button>
      }
    >
      <div className="ba-sheet">
        <p className="ba-sub">{youMoneyOn() ? "Your own daily limit counts too. At ₦0, it can be paid nothing from your wallet." : "This is for the whole business. Your usual limits and approvals count too. At ₦0, it can be paid nothing from the business wallet."}</p>
        <KitField label="How much, in naira">
          <input inputMode="decimal" autoComplete="off" value={text} onChange={(e) => setText(e.target.value)} />
        </KitField>
        <ErrorBox error={act.error} />
      </div>
    </Sheet>
  );
}
