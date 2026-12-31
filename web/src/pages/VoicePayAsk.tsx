// A payment said with one thing missing or in doubt (docs/spec/voice.md
// §39), in the payment's own dialog (VoicePay.tsx): only that is asked, the
// rest kept. How much airtime, which bank, a digit lost or misheard:
// tapped, typed or said. And, once an account said is paid, the offer to
// keep it by a name.

import { useState, type FormEvent, type ReactNode } from "react";
import { ApiError, post } from "../api";
import { Icon } from "../icons";
import { KitField } from "../kit";
import { networkKey } from "../lib/billbuy";
import { naira } from "../lib/invoices";
import { payeeName, type Payment } from "../lib/payments";
import { cleanName, nameProblem, type SavedThing } from "../lib/saved";
import { VOICE_MAX_SECONDS, accountProblem, buyNumberName, groupedNumber, nameWritten, numberProblem, payAskWords, type PayAsk, type VoiceCommand } from "../lib/voice";
import { ErrorBox, Items, errorText } from "../ui";
import { NetworkMark } from "./NetworkMark";
import { BankPicker } from "./PaySheet";
import { RecordingBar, useVoiceNote } from "./VoiceNote";

/** An answer: one of the choices, words typed, or a recording. */
export type PayAnswer = { value: string } | { words: string } | { file: File };

function Row({ icon, title, disabled, onClick }: { icon: string; title: string; disabled: boolean; onClick: () => void }) {
  return (
    <li>
      <button type="button" className="item which-row" disabled={disabled} onClick={onClick}>
        <span className="list-icon" aria-hidden="true">
          <Icon name={icon} />
        </span>
        <span className="grow">
          <span className="title">{title}</span>
        </span>
      </button>
    </li>
  );
}

export function VoicePayAsk({ c, ask, wallet, busy, error, onAnswer }: { c: VoiceCommand; ask: PayAsk; wallet: string; busy: boolean; error: unknown; onAnswer: (a: PayAnswer) => void }) {
  const choices = (c.choices ?? []).filter((x) => x.value !== "continue");
  const [typed, setTyped] = useState(ask.need === "number" ? groupedNumber(ask.number ?? "") : "");
  const [other, setOther] = useState(ask.need === "amount" && choices.length === 0);
  const [problem, setProblem] = useState<string>();
  const [micError, setMicError] = useState<unknown>();
  const note = useVoiceNote((file) => onAnswer({ file }), setMicError, { maxSecs: VOICE_MAX_SECONDS });
  const say = () => {
    setMicError(undefined);
    void note.start();
  };
  const w = payAskWords(ask);
  const what = buyNumberName(ask.category) ?? "account number";
  const numberLabel = what.charAt(0).toUpperCase() + what.slice(1);
  // A refusal of the answer is said under its field; anything else below.
  const refused = error instanceof ApiError && error.status === 400 ? errorText(error) : undefined;
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (busy) return;
    if (ask.need === "number") {
      const d = typed.replace(/\D/g, "");
      const wrong = numberProblem(d, ask.category);
      if (wrong) return setProblem(wrong);
      return onAnswer({ words: d });
    }
    if (!/[1-9]/.test(typed)) return setProblem("Type how much, like 500.");
    onAnswer({ words: typed.replace(/[₦,\s]/g, "") });
  };
  const type = (v: string) => {
    setTyped(v);
    setProblem(undefined);
  };
  const sayRow = (title: string) => note.can && <Row icon="mic" title={title} disabled={busy} onClick={say} />;
  const sayLink = (title: string) =>
    note.can && (
      <button type="button" disabled={busy} onClick={say}>
        {title}
      </button>
    );

  let body: ReactNode;
  if (note.secs !== undefined) body = <RecordingBar voice={note} />;
  else if (ask.need === "bank")
    body = other ? (
      <BankPicker label="Bank" value="" onChange={(b) => onAnswer({ words: b })} />
    ) : (
      <>
        <Items label="Banks">
          {choices.map((ch) => (
            <Row key={ch.value} icon="bank" title={ch.label} disabled={busy} onClick={() => onAnswer({ value: ch.value })} />
          ))}
          <Row icon="search" title="Another bank" disabled={busy} onClick={() => setOther(true)} />
          {sayRow("Say the bank")}
        </Items>
        {choices.length > 0 && <p className="hint">The likeliest banks.</p>}
      </>
    );
  else if (ask.need === "amount" && !other)
    body = (
      <>
        <div className="voice-pay-amounts" role="group" aria-label="Amounts">
          {choices.map((ch) => (
            <button key={ch.value} type="button" disabled={busy} onClick={() => onAnswer({ value: ch.value })}>
              {ch.label}
            </button>
          ))}
        </div>
        <Items label="Other ways to answer">
          <Row icon="money" title="Another amount" disabled={busy} onClick={() => setOther(true)} />
          {sayRow("Say the amount")}
        </Items>
      </>
    );
  else
    body = (
      <form className="voice-pay-form" onSubmit={submit} noValidate>
        {ask.need === "number" ? (
          <>
            <KitField label={numberLabel} error={problem ?? refused}>
              <input inputMode="numeric" autoComplete="off" maxLength={24} value={typed} onChange={(e) => type(e.target.value)} data-testid="voice-pay-number" />
            </KitField>
            <p className="voice-pay-heard">
              <Icon name="mic" />
              <span>Heard: “{c.words}”</span>
            </p>
          </>
        ) : (
          <KitField label="Amount" error={problem ?? refused}>
            <span className="tk-money">
              <span aria-hidden="true">₦</span>
              <input inputMode="decimal" autoComplete="off" autoFocus aria-label="Amount in naira" value={typed} onChange={(e) => type(e.target.value)} data-testid="voice-pay-typed" />
            </span>
          </KitField>
        )}
        <div className="toolbar">
          <button type="submit" className="primary" disabled={busy}>
            {busy ? "Checking…" : ask.need === "number" ? "Check the number" : "Continue"}
          </button>
          {sayLink(ask.need === "number" ? "Say the number again" : "Say the amount")}
        </div>
      </form>
    );
  const inField = refused && (ask.need === "number" || (ask.need === "amount" && other));
  return (
    <div className="voice-pay" data-testid="voice-pay-ask">
      {(ask.need === "amount" ? wallet : w.sub) && <p className="hint">{ask.need === "amount" ? wallet : w.sub}</p>}
      {/* The last answer could not be prepared: why, then asked again. */}
      {ask.problem && !refused && (
        <p className="pay-warn danger" role="alert">
          {ask.problem}
        </p>
      )}
      {w.why && <p>{w.why}</p>}
      {ask.need === "amount" && ask.number && (
        <div className="voice-pay-to">
          {ask.network && <NetworkMark network={networkKey({ id: "", name: ask.network, short_name: ask.network })} label={ask.network} />}
          <strong className="voice-pay-number">{groupedNumber(ask.number)}</strong>
          {(ask.network || ask.bank) && <span className={ask.network ? "sr-only" : "hint"}>{ask.network || ask.bank}</span>}
        </div>
      )}
      {body}
      <ErrorBox error={micError ?? (inField ? undefined : error)} />
    </div>
  );
}

/** Someone not saved ("Who is Tunde?"): their account typed, or said. */
export function PayWhoAnswer({ busy, onAnswer }: { busy: boolean; onAnswer: (a: PayAnswer) => void }) {
  const [typed, setTyped] = useState("");
  const [problem, setProblem] = useState<string>();
  const [micError, setMicError] = useState<unknown>();
  const note = useVoiceNote((file) => onAnswer({ file }), setMicError, { maxSecs: VOICE_MAX_SECONDS });
  if (note.secs !== undefined) return <RecordingBar voice={note} />;
  const submit = (e: FormEvent) => {
    e.preventDefault();
    if (busy) return;
    const wrong = accountProblem(typed);
    if (wrong) return setProblem(wrong);
    onAnswer({ words: typed.trim() });
  };
  return (
    <form className="voice-pay-form" onSubmit={submit} noValidate>
      <KitField label="Account number and bank" error={problem} hint="Like 0123456789 GTBank">
        <input
          autoComplete="off"
          maxLength={80}
          value={typed}
          onChange={(e) => {
            setTyped(e.target.value);
            setProblem(undefined);
          }}
          data-testid="voice-pay-account"
        />
      </KitField>
      <div className="toolbar">
        <button type="submit" className="primary" disabled={busy}>
          {busy ? "Checking…" : "Continue"}
        </button>
        {note.can && (
          <button
            type="button"
            disabled={busy}
            onClick={() => {
              setMicError(undefined);
              void note.start();
            }}
          >
            Say it
          </button>
        )}
      </div>
      <ErrorBox error={micError} />
    </form>
  );
}

/** An account said, just paid: kept by a name, so next time the name is
 * said. */
export function SaveAccountAsk({ x, account, name: offered, onClose }: { x: Payment; account: string; name: string; onClose: () => void }) {
  const [name, setName] = useState(`@${offered}`);
  const [problem, setProblem] = useState<string>();
  const [error, setError] = useState<unknown>();
  const [busy, setBusy] = useState(false);
  const [saved, setSaved] = useState<string>();
  const k = x.amount_kobo % 100_000 === 0 ? `${x.amount_kobo / 100_000}k` : `${Math.trunc(x.amount_kobo / 100)}`;
  if (saved)
    return (
      <p role="status" data-testid="voice-pay-saved">
        Saved as @{saved}
      </p>
    );
  const save = async (e: FormEvent) => {
    e.preventDefault();
    const wrong = nameProblem(name);
    if (wrong || busy) return setProblem(wrong ?? undefined);
    setBusy(true);
    setError(undefined);
    try {
      const out = await post<{ saved: SavedThing }>("/v1/saved", {
        kind: "bank_account",
        name: cleanName(name),
        title: nameWritten(payeeName(x)),
        bank_name: x.bank_name,
        account_number: account,
      });
      setSaved(out.saved.name);
    } catch (err) {
      if (err instanceof ApiError && err.body.name_taken) setProblem("That name is taken: choose another.");
      else setError(err);
    } finally {
      setBusy(false);
    }
  };
  return (
    <form className="voice-pay-form voice-pay-save" onSubmit={(e) => void save(e)} noValidate data-testid="voice-pay-save">
      <h3>Save this account?</h3>
      <div className="pay-check">
        <strong>{payeeName(x)}</strong>
        <span className="pay-check-sub">
          {x.bank_name} · {groupedNumber(account)}
        </span>
      </div>
      <KitField label="Name to call it up by" error={problem} hint={cleanName(name) ? `Next time, say “send ${k} to ${nameWritten(cleanName(name).toUpperCase())}”.` : undefined}>
        <input
          value={name}
          maxLength={33}
          autoCapitalize="none"
          autoComplete="off"
          onChange={(e) => {
            setName(e.target.value);
            setProblem(undefined);
          }}
        />
      </KitField>
      <div className="toolbar">
        <button type="submit" className="primary" disabled={busy}>
          {busy ? "Saving…" : "Save"}
        </button>
        <button type="button" disabled={busy} onClick={onClose}>
          Not now
        </button>
      </div>
      <ErrorBox error={error} />
    </form>
  );
}

/** "From your wallet · ₦186,500". */
export const walletWords = (from: string, available?: number | null) => `From ${from}${available != null ? ` · ${naira(available)}` : ""}`;
