import { useState } from "react";
import { post } from "../api";
import { SchemaForm } from "../forms/SchemaForm";
import { Icon } from "../icons";
import { KitField, Sheet } from "../kit";
import { appPath, linkHost, parseAppCard, type AppCard, type AppPin } from "../lib/bizapps";
import { lockPin } from "../lib/lockpin";
import { inTelegram } from "../lib/miniapp";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { ErrorBox, useAction } from "../ui";
import { AppMark, Pairs } from "./BizAppCard";

// Business apps, a two-way line (docs/spec/business-apps.md §9.4 and §10.3):
// the company's own PIN, the code it sends to bring an account, and one more
// thing it asks. Taskiem draws all three; the phone's biz_app_turns.dart is
// the same.

type Said = { messages: TaskiemMessage[] };

/** The app card among what the server answered. */
export const appCardOf = (m: TaskiemMessage[]): AppCard | null => {
  const last = m.filter((x) => x.kind === "app").at(-1);
  return last ? parseAppCard(last.text) : null;
};

export const requestPath = (c: AppCard, what: string) => `/v1/me/app-requests/${encodeURIComponent(c.request ?? "")}/${what}`;

const left = (n?: number) => (n === undefined ? "" : n === 1 ? " 1 try left." : ` ${n} tries left.`);

interface Turn {
  card: AppCard;
  onClose: () => void;
  onSaid: (m: TaskiemMessage[]) => void;
  onChanged: () => void;
}

/** The company's own PIN: never Taskiem's, and never looking like it. */
export function AppPinSheet({ card, onClose, onSaid, onChanged, onAsk }: Turn & { onAsk: (command: string) => void }) {
  const [now, setNow] = useState(card);
  const [pin, setPin] = useState("");
  const act = useAction();
  const p: AppPin = now.pin ?? { digits: 4, key: { kty: "", crv: "", x: "", y: "" }, key_id: "", request: "" };
  const name = now.name;
  // Leaving is a no.
  const leave = () => {
    onClose();
    void post(requestPath(now, "cancel"))
      .catch(() => undefined)
      .then(onChanged);
  };
  const go = (typed: string) =>
    void act.run(async () => {
      const locked = await lockPin(typed, p.key, p.key_id, p.request);
      setPin("");
      const r = await post<Said>(requestPath(now, "pin"), { pin: locked });
      onSaid(r.messages);
      onChanged();
      const next = appCardOf(r.messages);
      if (next?.view === "pin") setNow(next);
      else onClose();
    }, false);
  const forgot = p.forgot;
  return (
    <Sheet
      title={`Enter your ${name} PIN`}
      sub="Not your Taskiem PIN"
      lead={<AppMark name={name} colour={now.colour} size={46} />}
      onClose={leave}
      testid="app-pin"
      footer={
        <button type="button" className="tk-cta" disabled={act.busy || pin.length !== p.digits} onClick={() => go(pin)}>
          {act.busy ? `Asking ${name}…` : "Go on"}
        </button>
      }
    >
      <div className="ba-sheet">
        {p.for && <h3 className="ba-which">{p.for}</h3>}
        {!!p.pairs?.length && <Pairs pairs={p.pairs} />}
        <KitField label={`Your ${name} PIN`} hint={`${name} checks this PIN`} error={p.wrong && !act.busy ? `${name} says that is not it.${left(p.tries_left)}` : undefined}>
          <input
            type="password"
            className="ba-pin"
            inputMode="numeric"
            autoComplete="off"
            autoFocus
            maxLength={p.digits}
            value={pin}
            onChange={(e) => setPin(e.target.value.replace(/\D/g, ""))}
            onKeyDown={(e) => e.key === "Enter" && pin.length === p.digits && !act.busy && go(pin)}
          />
        </KitField>
        <p className="ba-sub ba-lock">
          <Icon name="lock" />
          <span>
            Locked on this device. Only {name} can open it.{inTelegram() && " Telegram does not see it, and it is not in the chat."}
          </span>
        </p>
        <ErrorBox error={act.error} />
        {forgot?.command ? (
          <button
            type="button"
            className="link"
            onClick={() => {
              leave();
              onAsk(forgot.command ?? "");
            }}
          >
            Forgot your {name} PIN?
          </button>
        ) : forgot?.link && /^https:\/\//.test(forgot.link) ? (
          <a className="link" href={forgot.link} target="_blank" rel="noopener noreferrer">
            Forgot your {name} PIN? <span className="ba-link-host">{linkHost(forgot.link)}</span>
          </a>
        ) : null}
      </div>
    </Sheet>
  );
}

/** The code a company sent, to bring the account someone has there. */
export function AppCodeSheet({ card, onClose, onSaid, onChanged }: Turn) {
  const [now, setNow] = useState(card);
  const [code, setCode] = useState("");
  const act = useAction();
  const name = now.name;
  const c = now.code ?? { digits: 6 };
  const go = () =>
    void act.run(async () => {
      const r = await post<Said>(requestPath(now, "code"), { code });
      setCode("");
      onSaid(r.messages);
      onChanged();
      const next = appCardOf(r.messages);
      if (next?.view === "code") setNow(next);
      else onClose();
    }, false);
  const notMine = () =>
    void act.run(async () => {
      await post(requestPath(now, "cancel"));
      onChanged();
      onClose();
    }, false);
  return (
    <Sheet
      title={`You have a ${name} account`}
      sub="Bring it into Taskiem?"
      lead={<AppMark name={name} colour={now.colour} size={46} />}
      onClose={onClose}
      testid="app-code"
      footer={
        <button type="button" className="tk-cta" disabled={act.busy || code.length !== c.digits} onClick={go}>
          {act.busy ? `Asking ${name}…` : "Bring it here"}
        </button>
      }
    >
      <div className="ba-sheet">
        {!!c.pairs?.length && <Pairs pairs={c.pairs} />}
        <KitField
          label="The code"
          hint={c.sent_to ? `${name} sent a code to ${c.sent_to}, which it has for you.` : `${name} sent you a code.`}
          error={c.wrong && !act.busy ? `${name} says that is not it.${left(c.tries_left)}` : undefined}
        >
          <input
            className="ba-pin"
            inputMode="numeric"
            autoComplete="one-time-code"
            autoFocus
            maxLength={c.digits}
            value={code}
            onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
            onKeyDown={(e) => e.key === "Enter" && code.length === c.digits && !act.busy && go()}
          />
        </KitField>
        <p className="ba-sub ba-lock">
          <Icon name="lock" />
          Type it only here. Nobody from {name} or Taskiem will ask you for it.
        </p>
        <ErrorBox error={act.error} />
        <button type="button" className="link" disabled={act.busy} onClick={notMine}>
          This is not mine
        </button>
      </div>
    </Sheet>
  );
}

/** One more thing a company asks, typed. */
export function AppAskSheet({ card: c, onClose, onSaid, onChanged }: Turn) {
  const [input, setInput] = useState<Record<string, unknown>>();
  const act = useAction();
  const field = c.ask?.name ?? "";
  const value = input?.[field];
  const go = () =>
    void act.run(async () => {
      const r = await post<Said>(requestPath(c, "answer"), { value });
      onSaid(r.messages);
      onChanged();
      onClose();
    }, false);
  return (
    <Sheet
      title={c.title ?? c.name}
      sub={c.name}
      lead={<AppMark name={c.name} colour={c.colour} size={46} />}
      onClose={onClose}
      testid="app-ask"
      footer={
        <button type="button" className="tk-cta" disabled={act.busy || value === undefined || value === ""} onClick={go}>
          {act.busy ? `Asking ${c.name}…` : "Go on"}
        </button>
      }
    >
      <div className="ba-sheet tk-form-body">
        <p className="ba-sub">{c.ask?.text}</p>
        <SchemaForm schema={c.ask?.form} value={input} expressions={false} person onChange={setInput} />
        <ErrorBox error={act.error} />
      </div>
    </Sheet>
  );
}

/** Has the company find the account and send its code. */
export const bringAccount = (handle: string, request?: string) => post<Said>(appPath(handle, "link"), request ? { request } : {}).then((r) => r.messages);
