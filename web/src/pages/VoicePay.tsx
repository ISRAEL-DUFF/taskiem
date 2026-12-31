// Paying by voice on the web (docs/spec/voice.md §38): "send 2k to @mum"
// said, one dialog to check it (the amount, the bank's name for the
// account, the words heard) and confirm it with the passkey or the PIN.
// The voice never pays. It opens by itself only on the page it was said
// on, within half a minute (voice.tsx); later the payment's own page does
// the same. Two accounts saved: asked which first. Its hour up: prepared
// again. Closed, nothing is sent and it waits in To sort.

import { useCallback, useEffect, useState } from "react";
import { ApiError, get, post, upload } from "../api";
import { Icon } from "../icons";
import { billWhat, guessWords, isBill } from "../lib/billbuy";
import { naira } from "../lib/invoices";
import { messageFill, type PayReading } from "../lib/paymessage";
import { PAY_FIELDS, payeeName, payWarnings, purposeOf, type PayBalance, type Payment } from "../lib/payments";
import type { SavedThing } from "../lib/saved";
import { VOICE_API, groupedNumber, nameWritten, payAskOf, payAskWords, reading, voicePayChoices, type VoiceCommand, type VoiceList } from "../lib/voice";
import { ErrorBox, fmtTime, Items, Modal, Skeleton } from "../ui";
import { PaySheet, payWords, Sent, usePayConfirm } from "./PaySheet";
import { PayWhoAnswer, SaveAccountAsk, VoicePayAsk, walletWords, type PayAnswer } from "./VoicePayAsk";

const paymentPath = (id: string) => `/v1/payments/${encodeURIComponent(id)}`;

/** The words heard, with Change: on the dialog and the payment's page. */
export function HeardRow({ x, onChange }: { x: Payment; onChange?: () => void }) {
  if (!x.voice) return null;
  return (
    <>
      {x.voice.check && (
        <p className="pay-warn warn voice-pay-check" data-testid="voice-pay-check">
          {x.voice.check}
        </p>
      )}
      <p className="voice-pay-heard" data-testid="voice-pay-heard">
        <Icon name="mic" />
        <span>Heard: “{x.voice.heard}”</span>
        {onChange && (
          <button type="button" className="link" onClick={onChange} aria-label="Change this payment">
            Change
          </button>
        )}
      </p>
    </>
  );
}

/** What the usual Pay form starts with, from a payment said: the saved
 * name, or the number read again from the words heard (the payment shows
 * only its last digits). */
async function filled(x: Payment): Promise<PayReading> {
  const pay_for = PAY_FIELDS.person.find((f) => f.key === "for")?.choices?.find((c) => purposeOf(c) === x.purpose && x.purpose !== "other");
  let payee = x.smart?.name;
  if (!payee && x.saved_id) payee = (await get<{ saved: SavedThing[] }>("/v1/saved")).saved.find((s) => s.id === x.saved_id)?.name;
  if (payee) return { found: true, payee, amount_kobo: x.amount_kobo, pay_for };
  // A number said: the payment has it in full.
  if (x.voice?.account) return { found: true, account_number: x.voice.account, bank_name: x.bank_name, amount_kobo: x.amount_kobo, pay_for };
  const read = await post<PayReading>("/v1/payments/read", { text: x.voice?.heard ?? "" });
  return { found: true, account_number: read.account_number, bank_name: read.bank_name ?? x.bank_name, amount_kobo: x.amount_kobo, pay_for };
}

export function VoicePay({ command, onClose }: { command: VoiceCommand; onClose: () => void }) {
  const [c, setC] = useState(command);
  const [x, setX] = useState<Payment>();
  const [balance, setBalance] = useState<PayBalance>();
  const [sent, setSent] = useState<Payment>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [form, setForm] = useState<PayReading>();
  const [asked, setAsked] = useState(0);
  const made = c.state === "ready_to_pay" ? c.made_id : undefined;

  const read = useCallback(
    (id: string) =>
      get<{ payment: Payment }>(paymentPath(id)).then(
        (r) => setX(r.payment),
        (e: unknown) => setError(e),
      ),
    [],
  );
  useEffect(() => {
    if (made) void read(made);
  }, [made, read]);
  useEffect(() => {
    get<PayBalance>("/v1/payments/balance").then(setBalance, () => undefined);
  }, []);

  const pay = usePayConfirm(x, setSent);
  // Refused as its hour ended: read again, so it says so.
  const ended = pay.error instanceof ApiError && pay.error.body.code === "ran_out";
  useEffect(() => {
    if (ended && x && !x.ran_out) void read(x.id);
  }, [ended, x, read]);

  const act = async (fn: () => Promise<void>) => {
    setBusy(true);
    setError(undefined);
    try {
      await fn();
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  };

  if (form && x) {
    const fill = messageFill(form);
    return (
      <PaySheet
        title="Change this payment"
        actionId={fill.way === "person" ? "pay.person" : "pay.account"}
        fields={fill.fields}
        initial={fill.initial}
        from="tools"
        onClose={onClose}
        // The one said is let go once this one is sent.
        onPaid={() => void post(`${paymentPath(x.id)}/cancel`).catch(() => undefined)}
      />
    );
  }

  // One answer: what the command came to, still asking or ready to pay.
  const answer = (a: PayAnswer) =>
    void act(async () => {
      const at = `${VOICE_API}/${encodeURIComponent(c.id)}/answer`;
      let now: VoiceCommand;
      if ("file" in a) {
        const form = new FormData();
        form.append("file", a.file, a.file.name);
        now = await upload<VoiceCommand>(at, form);
      } else now = await post<VoiceCommand>(at, a);
      // An answer still being read is followed for a while.
      for (let i = 0; reading(now) && i < 15; i++) {
        await new Promise((r) => setTimeout(r, 1000));
        now = (await get<VoiceList>(`${VOICE_API}?ids=${c.id}`)).commands[0] ?? now;
      }
      if (now.state !== "ready_to_pay" && voicePayChoices(now).length === 0 && !payAskOf(now)) throw new Error(now.line || now.question || now.reason || "It could not be prepared. Say it again.");
      setC(now);
      setAsked((n) => n + 1);
    });

  // What it still needs (§39).
  const ask = payAskOf(c);
  if (!made && ask)
    return (
      <Modal title={payAskWords(ask).title} onClose={onClose} hold={busy}>
        <VoicePayAsk key={asked} c={c} ask={ask} wallet={walletWords(!balance || balance.wallet ? "your wallet" : balance.from, balance?.available_kobo)} busy={busy} error={error} onAnswer={answer} />
      </Modal>
    );

  // Which account first.
  if (!made) {
    const choices = voicePayChoices(c);
    return (
      <Modal title={c.question ?? "Which account?"} onClose={onClose} hold={busy}>
        <div data-testid="voice-pay-which">
          <Items label="Accounts">
            {choices.map((ch) => {
              const i = ch.label.indexOf(": ");
              return (
                <li key={ch.value}>
                  <button
                    type="button"
                    className="item which-row"
                    disabled={busy}
                    onClick={() => answer({ value: ch.value })}
                  >
                    <span className="list-icon" aria-hidden="true">
                      <Icon name="money" />
                    </span>
                    <span className="grow">
                      <span className="title">{i > 0 ? ch.label.slice(0, i) : ch.label}</span>
                      {i > 0 && <span className="sub">{ch.label.slice(i + 2)}</span>}
                    </span>
                  </button>
                </li>
              );
            })}
          </Items>
          {!!c.amount_kobo && <p className="hint">Sending {naira(c.amount_kobo)}.</p>}
          {c.ask === "chat" && <PayWhoAnswer key={asked} busy={busy} onAnswer={answer} />}
          <ErrorBox error={error} />
        </div>
      </Modal>
    );
  }

  const bill = isBill(x);
  const title = !x ? "Payment" : x.ran_out ? "This payment ran out" : bill ? `Buy ${billWhat(x)}` : `Send to ${nameWritten(x.payee)}`;
  const available = balance?.available_kobo ?? x?.balance_kobo;
  const guess = guessWords(x?.bill);
  return (
    <Modal title={title} onClose={onClose} hold={busy || pay.busy}>
      <div className="voice-pay" data-testid="voice-pay">
        {!x && !error && <Skeleton rows={3} label="Loading the payment…" />}
        {x && sent && <Sent x={sent} />}
        {x && sent && !["waiting_ok", "failed", "rejected", "reversed", "cancelled"].includes(sent.status) && x.voice?.account && x.voice.save_as && <SaveAccountAsk x={x} account={x.voice.account} name={x.voice.save_as} onClose={onClose} />}
        {x && !sent && x.ran_out && (
          <>
            <p>
              {bill ? billWhat(x) : `${naira(x.amount_kobo)} to ${x.payee}`}, said {fmtTime(x.voice?.said_at ?? x.created_at)}. A payment you say waits 1 hour. Nothing was sent.
            </p>
            <div className="toolbar">
              <button
                type="button"
                className="primary"
                disabled={busy}
                data-testid="voice-pay-again"
                onClick={() => void act(async () => setX((await post<{ payment: Payment }>(`${paymentPath(x.id)}/again`)).payment))}
              >
                {busy ? "Preparing…" : "Prepare it again"}
              </button>
            </div>
          </>
        )}
        {x && !sent && !x.ran_out && x.status !== "prepared" && <Sent x={x} />}
        {x && !sent && !x.ran_out && x.status === "prepared" && (
          <>
            <p className="hint">
              From {!balance || balance.wallet ? "your wallet" : balance.from}
              {available != null && ` · ${naira(available)}`}
              {x.route !== "wallet" && !!x.fee_quote_kobo && ` · ${naira(x.fee_quote_kobo)} fee`}
            </p>
            <strong className="voice-pay-amount" data-testid="voice-pay-amount">
              {naira(x.amount_kobo)}
            </strong>
            <div className="pay-check voice-pay-who">
              <strong data-testid="pay-name">{bill && x.voice?.account && !x.account_name ? x.bank_name : payeeName(x)}</strong>
              <span className="pay-check-sub">{x.voice?.account ? (bill && !x.account_name ? "" : x.bank_name) : [payeeName(x) !== x.payee && !x.payee.includes(x.account) ? x.payee : "", x.bank_name, x.account].filter(Boolean).join(" · ")}</span>
              {/* A number said: in full and large, to check by eye. */}
              {x.voice?.account && (
                <strong className="voice-pay-number" data-testid="voice-pay-account">
                  {groupedNumber(x.voice.account)}
                </strong>
              )}
            </div>
            {guess && <p className="pay-warn warn">{guess}</p>}
            {payWarnings(x).map((w) => (
              <p key={w.key} className={`pay-warn ${w.tone}`}>
                {w.words}
              </p>
            ))}
            <HeardRow x={x} onChange={bill ? undefined : () => void act(async () => setForm(await filled(x)))} />
            {!ended && pay.view}
            <div className="toolbar">
              {!pay.asking && !pay.lost && (
                <button type="button" className="primary" disabled={pay.busy || busy} onClick={() => void pay.confirm(pay.again)} data-testid="voice-pay-confirm">
                  {pay.busy ? "Confirming…" : payWords(x, pay.again)}
                </button>
              )}
              <button type="button" disabled={pay.busy || busy} onClick={onClose}>
                Not now
              </button>
            </div>
          </>
        )}
        <ErrorBox error={error} />
      </div>
    </Modal>
  );
}
