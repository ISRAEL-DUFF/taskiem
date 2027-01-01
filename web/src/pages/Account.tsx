import { PhoneSetting } from "./ChangeNumber";
import { useEffect, useRef, useState } from "react";
import { SectionIndex } from "../frame";
import { useMediaQuery } from "../kit";
import { SPLIT_FROM } from "../lib/frame";

/** What linking a chat is for, when it is not the owner's: the start of the
 * sentence, before the bot or number, and what follows it. */
export interface ChatAbout {
  lead: string;
  tail: string;
}
import { ApiError, del, get, post, put, type Invitation, type InvitationAccepted } from "../api";
import { useAuth } from "../auth";
import { roleWords } from "../lib/team";
import { NoVoice } from "../voice";
import { addPasskey, passkeysSupported, proof, stepUpAssert } from "../passkeys";
import { ErrorBox, Field, Items, PageHeader, Row, fmtTime, useAction, useLoad, PasswordInput } from "../ui";
import { ChangePassword } from "./Password";
import { FingerprintPhones } from "./PayFingerprint";
import { savedTheme, setTheme, type Theme } from "../theme";
import { pinProblem } from "../lib/pin";
import { sentToWords, testModeVia } from "../lib/phone";
import { TestCode } from "./WayIn";
import { SignInAgain } from "./SignInAgain";
import { SignInWayCallout } from "./SignInWay";

interface Passkey {
  id: string;
  name: string;
  synced: boolean;
  created_at: string;
  last_used_at: string | null;
}

/** What the member types to prove it is them before changing a factor:
 * nothing when they have a passkey (the browser asks for it), else their
 * authenticator code or password. */
export function ProofField({
  to,
  value,
  onChange,
}: {
  to: string;
  value: string;
  onChange: (v: string) => void;
}) {
  const { me } = useAuth();
  const f = me?.factors;
  if (!f || f.passkey) return null;
  if (f.totp)
    return (
      <Field label={`Authenticator code, to ${to}`}>
        <input
          inputMode="numeric"
          autoComplete="one-time-code"
          maxLength={6}
          value={value}
          onChange={(e) => onChange(e.target.value.replace(/\D/g, ""))}
        />
      </Field>
    );
  if (f.password)
    return (
      <Field label={`Your password, to ${to}`}>
        <PasswordInput
          autoComplete="current-password"
          value={value}
          onChange={(e) => onChange(e.target.value)}
        />
      </Field>
    );
  return null;
}

/** Offers a new confirmation link when a factor change was refused
 * because the person's email is not confirmed yet: a password on an
 * unconfirmed email may be one whoever added them chose. */
export function ConfirmEmailFirst({ error }: { error: unknown }) {
  const [sent, setSent] = useState("");
  const act = useAction();
  const reauth = error instanceof ApiError ? error.body.reauth : undefined;
  if (Array.isArray(reauth) && reauth.includes("sign_in"))
    return <SignInAgain error={error} />;
  if (!Array.isArray(reauth) || !reauth.includes("verify_email")) return null;
  return (
    <div className="notice" role="status" data-testid="confirm-email-first">
      <p>
        Confirm your email with the link we sent you, then try again. Until then
        your password cannot add a passkey or authenticator, or link a chat.
      </p>
      <ErrorBox error={act.error} />
      {sent ? (
        <p>{sent}</p>
      ) : (
        <button
          className="small"
          disabled={act.busy}
          onClick={() =>
            void act.run(
              async () =>
                setSent(
                  (
                    await post<{ status?: string }>(
                      "/v1/me/email/verify/resend",
                    )
                  ).status ?? "Your email is confirmed: try again.",
                ),
              false,
            )
          }
        >
          Send me a new link
        </button>
      )}
    </div>
  );
}

/** The member's passkeys: sign-in and step-up with the device's lock. */
export function Passkeys({ onAdded }: { onAdded?: () => void }) {
  const { me, refresh } = useAuth();
  const list = useLoad(
    () => get<{ passkeys: Passkey[] }>("/v1/me/passkeys"),
    [],
  );
  const [name, setName] = useState("");
  const [typed, setTyped] = useState("");
  const act = useAction();
  return (
    <section className="card">
      <h2 id="acct-passkeys" style={{ marginTop: 0 }}>Passkeys</h2>
      <p className="hint">
        A passkey signs you in with your device's fingerprint, face or PIN.
        Nobody can trick you into giving it away. Some approvals and payments
        ask for it too.
      </p>
      <ErrorBox error={list.error ?? act.error} />
      <ConfirmEmailFirst error={act.error} />
      {list.data && list.data.passkeys.length > 0 && (
        <Items label="Passkeys">
          {list.data.passkeys.map((k) => (
            <Row
              key={k.id}
              icon="lock"
              title={k.name}
              side={k.synced ? <span className="hint">on all your devices</span> : undefined}
              sub={
                <span className="sub">
                  Added {fmtTime(k.created_at)} · last used{" "}
                  {fmtTime(k.last_used_at)}
                </span>
              }
              testid="passkey"
            >
              <button
                className="danger"
                onClick={() =>
                  confirm(`Remove ${k.name}?`) &&
                  void act.run(
                    async () => (
                      await del(
                        `/v1/me/passkeys/${k.id}`,
                        await proof(
                          me?.factors,
                          typed,
                          `passkey.remove/${k.id}`,
                        ),
                      ),
                      setTyped(""),
                      list.reload(),
                      await refresh()
                    ),
                    "Passkey removed",
                  )
                }
              >
                Remove
              </button>
            </Row>
          ))}
        </Items>
      )}
      {passkeysSupported() ? (
        <div className="row" style={{ alignItems: "flex-end" }}>
          <Field label="Name for this passkey">
            <input
              value={name}
              placeholder="e.g. Work laptop"
              onChange={(e) => setName(e.target.value)}
            />
          </Field>
          <ProofField
            to="add or remove a passkey"
            value={typed}
            onChange={setTyped}
          />
          <button
            className="primary"
            disabled={act.busy}
            onClick={() =>
              void act.run(
                async () => (
                  await addPasskey(
                    name || "Passkey",
                    await proof(me?.factors, typed, "passkey.add"),
                  ),
                  setName(""),
                  setTyped(""),
                  list.reload(),
                  await refresh(),
                  onAdded?.()
                ),
                "Passkey added",
              )
            }
          >
            Add a passkey
          </button>
        </div>
      ) : (
        <p className="hint">This browser does not support passkeys.</p>
      )}
    </section>
  );
}

interface WhatsAppBinding {
  enabled: boolean;
  platform_number?: string;
  number: string | null;
  verified_at: string | null;
  pending?: { number: string; expires_at: string };
  pin?: { set: boolean; set_at?: string; locked_until?: string };
  flows?: boolean;
  dormant?: boolean;
}

/** The person's one PIN (GET/PUT/DELETE /v1/me/pin;
 * docs/spec/transaction-pin.md): four digits that approve on WhatsApp and
 * pay small amounts in WhatsApp's form, the app's pad or the Pay sheet
 * when a passkey is not to hand. Setting or changing it is confirmed by a
 * code to the person's phone (POST /v1/me/pin/code), their passkey or an
 * authenticator code, and it pays at once. */
interface MePin {
  set: boolean;
  set_at?: string;
  locked_until?: string;
  digits: number;
  /** What may confirm a change now: "code", "passkey", "totp". */
  ways: string[];
  code_to?: string;
  /** The old six-digit PIN went when PINs became four digits. */
  renew?: boolean;
}

/** On You (personal-money.md §6), the PIN is set with a code to the
 * person's phone: You's session asks no passkey for account changes. */
export function YourPin({ you = false }: { you?: boolean } = {}) {
  const { me } = useAuth();
  const phone = me?.user?.phone ?? null;
  const pin = useLoad<MePin>(() => get<MePin>("/v1/me/pin"), [phone]);
  // Sent here by a payment that needs the PIN (lib/youMoney.ts YOUR_PIN).
  useEffect(() => {
    if (pin.data && window.location.hash === "#acct-your-pin") document.getElementById("acct-your-pin")?.scrollIntoView({ block: "start" });
  }, [pin.data]);
  const [value, setValue] = useState("");
  const [again, setAgain] = useState("");
  const [typed, setTyped] = useState("");
  // The code sent to the phone, and where it went.
  const [sentTo, setSentTo] = useState<string | null>(null);
  // How the code went, and in staging's test mode the code itself.
  const [sentVia, setSentVia] = useState<string>();
  const [testCode, setTestCode] = useState<string>();
  const [code, setCode] = useState("");
  // The passkey put aside for a code.
  const [byCode, setByCode] = useState(false);
  const act = useAction();
  const p = pin.data;
  const digits = p?.digits ?? 4;
  const ways = p?.ways ?? [];
  const way =
    !you && ways.includes("passkey") && passkeysSupported() && !(byCode && ways.includes("code"))
      ? "passkey"
      : ways.includes("code")
        ? "code"
        : ways.includes("totp")
          ? "totp"
          : null;
  const reset = () => {
    setValue("");
    setAgain("");
    setTyped("");
    setCode("");
    setSentTo(null);
    setTestCode(undefined);
  };
  const sendCode = () =>
    act.run(async () => {
      const problem = pinProblem(value, again, digits);
      if (problem) throw new Error(problem);
      const r = await post<{ code_to: string; sent_via?: string; test_code?: string }>("/v1/me/pin/code", {});
      setSentTo(r.code_to);
      setSentVia(r.sent_via);
      setTestCode(r.test_code);
      setCode("");
    }, "Code sent");
  const save = () =>
    act.run(async () => {
      const problem = pinProblem(value, again, digits);
      if (problem) throw new Error(problem);
      const body: Record<string, unknown> = { pin: value };
      if (way === "code") body.code = code;
      else if (way === "passkey") body.passkey = await stepUpAssert("account.reauth", "pin.set");
      else if (way === "totp") body.totp = typed;
      await put("/v1/me/pin", body);
      reset();
      pin.reload();
    }, "PIN saved. It can pay now.");
  const pinInput = (label: string, v: string, set: (v: string) => void, hint?: string) => (
    <Field label={label} hint={hint}>
      <input
        type="password"
        inputMode="numeric"
        autoComplete="new-password"
        maxLength={digits}
        value={v}
        disabled={sentTo !== null}
        onChange={(e) => set(e.target.value.replace(/\D/g, ""))}
      />
    </Field>
  );
  return (
    <section className="card" data-testid="your-pin">
      <h2 id="acct-your-pin" style={{ marginTop: 0 }}>Your PIN</h2>
      <p className="hint">
        {you
          ? "Four digits to confirm what you pay and withdraw: up to ₦100,000 at a time (₦200,000 a day), within your wallet’s own limit."
          : "Four digits for when your passkey is not to hand: it approves on WhatsApp, and pays up to ₦100,000 (₦200,000 a day) here, in the app or in WhatsApp’s form."}{" "}
        Taskiem never asks for it in a message. Five wrong PINs lock it for 15
        minutes: wait, or change it.
      </p>
      <ErrorBox error={pin.error ?? act.error} />
      {p && !p.set && p.renew && (
        <p className="pay-warn warn" role="status" data-testid="your-pin-renew">
          PINs are now 4 digits, so your old PIN was removed. Set a new one.
        </p>
      )}
      {p?.set && (
        <div className="row">
          <p className="grow" data-testid="your-pin-state">
            PIN set{" "}
            {p.set_at && <span className="hint">{fmtTime(p.set_at)}</span>}
            {p.locked_until && <strong> · locked until {fmtTime(p.locked_until)}</strong>}
          </p>
          <button
            className="danger"
            disabled={act.busy}
            onClick={() =>
              confirm("Remove your PIN?") &&
              void act.run(async () => (await del("/v1/me/pin"), reset(), pin.reload()), "PIN removed")
            }
          >
            Remove
          </button>
        </div>
      )}
      {p && way && (
        <form
          className="row"
          style={{ alignItems: "flex-end" }}
          onSubmit={(e) => {
            e.preventDefault();
            void (way === "code" && sentTo === null ? sendCode() : save());
          }}
        >
          {/* No microphone while a PIN is typed. */}
          <NoVoice />
          {pinInput(p.set ? "New PIN" : "PIN", value, setValue, "4 digits, not one repeated nor a run like 1234")}
          {pinInput("The same PIN again", again, setAgain)}
          {way === "totp" && (
            <Field label="Authenticator code, to set the PIN">
              <input
                inputMode="numeric"
                autoComplete="one-time-code"
                maxLength={6}
                value={typed}
                onChange={(e) => setTyped(e.target.value.replace(/\D/g, ""))}
              />
            </Field>
          )}
          {way === "code" && sentTo !== null && testCode && <TestCode code={testCode} onFill={() => setCode(testCode)} />}
          {way === "code" && sentTo !== null && (
            <Field label="The code we sent" hint={`${testModeVia(sentVia) ? sentToWords(sentVia, sentTo) : `Sent to ${sentTo}`}. It works for 10 minutes.`}>
              <input
                inputMode="numeric"
                autoComplete="one-time-code"
                maxLength={6}
                value={code}
                onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
                data-testid="your-pin-code"
              />
            </Field>
          )}
          <button
            type="submit"
            disabled={
              act.busy ||
              value.length !== digits ||
              again.length !== digits ||
              (way === "code" && sentTo !== null && code.length !== 6) ||
              (way === "totp" && typed.length !== 6)
            }
          >
            {way === "code" && sentTo === null
              ? "Send me a code"
              : way === "passkey"
                ? p.set
                  ? "Change PIN with my passkey"
                  : "Set PIN with my passkey"
                : p.set
                  ? "Change PIN"
                  : "Set PIN"}
          </button>
        </form>
      )}
      {p && way === "code" && sentTo !== null && (
        <p className="hint">
          <button type="button" className="link" disabled={act.busy} onClick={() => void sendCode()}>
            Send the code again
          </button>{" "}
          ·{" "}
          <button type="button" className="link" disabled={act.busy} onClick={reset}>
            Start again
          </button>
        </p>
      )}
      {p && way === "passkey" && ways.includes("code") && (
        <p className="hint">
          <button type="button" className="link" onClick={() => setByCode(true)}>
            Use a code to my phone instead
          </button>
        </p>
      )}
      {p && way === "code" && (
        <p className="hint" data-testid="your-pin-how">
          We send a code to {p.code_to ?? "your phone"} to check it is you. Once it is
          typed, your PIN can pay at once.
        </p>
      )}
      {p && !way && (
        <p className="hint" data-testid="your-pin-how">
          To set a PIN, add your phone number above: we send a code to it to
          check it is you. A passkey works too.
        </p>
      )}
    </section>
  );
}

/** The member's WhatsApp number: linked by a code sent to it, it lets them
 * approve, check status and start runs from WhatsApp. */
interface TelegramLink {
  enabled: boolean;
  bot_username?: string;
  linked: boolean;
  username?: string;
  verified_at?: string;
  pending_expires_at?: string;
  dormant?: boolean;
}

/** Linking Telegram: a one-time t.me link opens the bot, and the Telegram
 * account that opens it is linked (docs/telegram.md). */
export function Telegram({ about }: { about?: ChatAbout } = {}) {
  const { me } = useAuth();
  const b = useLoad(() => get<TelegramLink>("/v1/me/telegram"), []);
  const [typed, setTyped] = useState("");
  const [link, setLink] = useState<string | null>(null);
  const act = useAction();
  if (!b.data?.enabled) return b.error ? <ErrorBox error={b.error} /> : null;
  const bot = b.data.bot_username;
  return (
    <section className="card" data-testid="telegram">
      <h2 id="acct-telegram" style={{ marginTop: 0 }}>Telegram</h2>
      <p className="hint">
        {about?.lead ?? "Link your Telegram account to approve requests, check what ran and start workflows by chat"}
        {bot && (
          <>
            {" "}
            with <strong>@{bot}</strong>
          </>
        )}
        .{" "}
        {about?.tail ?? "You can do there only what you can do here. Some approvals still ask for your passkey or authenticator code."}
      </p>
      <ErrorBox error={act.error} />
      <ConfirmEmailFirst error={act.error} />
      {b.data.linked && (
        <div className="row">
          <p className="grow">
            Linked:{" "}
            <strong data-testid="telegram-account">
              {b.data.username
                ? "@" + b.data.username
                : "your Telegram account"}
            </strong>{" "}
            {b.data.verified_at && (
              <span className="hint">since {fmtTime(b.data.verified_at)}</span>
            )}
            {b.data.dormant && <Dormant what="account" />}
          </p>
          <button
            className="danger"
            disabled={act.busy}
            onClick={() =>
              confirm(
                /^owner\+.*@telegram\.taskiem\.invalid$/.test(
                  me?.user?.email ?? "",
                )
                  ? "Unlink Telegram? Your account was made in a chat: its sign-in name comes from this Telegram account and is released with it. Add your email first, so you can still sign in."
                  : "Unlink Telegram?",
              ) &&
              void act.run(
                async () => (
                  await del("/v1/me/telegram"),
                  setLink(null),
                  b.reload()
                ),
                "Telegram unlinked",
              )
            }
          >
            Unlink
          </button>
        </div>
      )}
      <form
        className="row"
        style={{ alignItems: "flex-end" }}
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            const r = await post<{ url: string }>("/v1/me/telegram", {
              ...(await proof(me?.factors, typed, "telegram.link")),
            });
            setTyped("");
            setLink(r.url);
          }, false);
        }}
      >
        <ProofField to="link Telegram" value={typed} onChange={setTyped} />
        <button type="submit" disabled={act.busy}>
          {b.data.dormant
            ? "Link again"
            : b.data.linked
              ? "Link another account instead"
              : "Link Telegram"}
        </button>
      </form>
      {link && (
        <div className="row" style={{ alignItems: "center" }}>
          <p className="grow hint">
            Open this link on the phone or computer where you use Telegram, then
            press <strong>Start</strong>. It works once, for 10 minutes.
          </p>
          <a
            className="button primary"
            href={link}
            target="_blank"
            rel="noopener noreferrer"
            data-testid="telegram-link"
          >
            Open Telegram
          </a>
          <button
            disabled={act.busy}
            onClick={() =>
              void act.run(async () => (setLink(null), b.reload()), false)
            }
          >
            Done
          </button>
        </div>
      )}
    </section>
  );
}

interface SlackLink {
  enabled: boolean;
  linked: boolean;
  pending: boolean;
  workspace?: string;
  verified_at?: string;
}

/** Linking Slack in this business: Taskiem finds the member in its
 * workspace by email and sends a Confirm button there
 * (docs/integrations/slack.md#approvals-in-slack). */
function Slack() {
  const { me } = useAuth();
  const b = useLoad(() => get<SlackLink>("/v1/me/slack"), []);
  const [typed, setTyped] = useState("");
  const act = useAction();
  if (!b.data?.enabled) return b.error ? <ErrorBox error={b.error} /> : null;
  return (
    <section className="card" data-testid="slack">
      <h2 id="acct-slack" style={{ marginTop: 0 }}>Slack</h2>
      <p className="hint">
        Get the approvals you decide in this business in Slack, as a direct
        message from your business's Slack app with Approve and Reject buttons.
        You can do there only what you can do here. Some approvals still ask
        for your passkey or authenticator code.
      </p>
      <ErrorBox error={act.error} />
      <ConfirmEmailFirst error={act.error} />
      {b.data.linked && (
        <div className="row">
          <p className="grow">
            Linked in your workspace{" "}
            {b.data.verified_at && (
              <span className="hint">since {fmtTime(b.data.verified_at)}</span>
            )}
          </p>
          <button
            className="danger"
            disabled={act.busy}
            onClick={() =>
              confirm("Unlink Slack?") &&
              void act.run(
                async () => (await del("/v1/me/slack"), b.reload()),
                "Slack unlinked",
              )
            }
          >
            Unlink
          </button>
        </div>
      )}
      {b.data.pending && (
        <p className="hint" role="status">
          Open Slack and press <strong>Confirm</strong> in the message from your
          business's app. Then come back here.{" "}
          <button className="link" onClick={() => b.reload()}>
            I pressed it
          </button>
        </p>
      )}
      {!b.data.linked && (
        <form
          className="row"
          style={{ alignItems: "flex-end" }}
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(async () => {
              await post("/v1/me/slack", {
                ...(await proof(me?.factors, typed, "slack.link")),
              });
              setTyped("");
              b.reload();
            }, false);
          }}
        >
          <ProofField to="link Slack" value={typed} onChange={setTyped} />
          <button type="submit" disabled={act.busy}>
            {b.data.pending ? "Send the Confirm again" : "Link Slack"}
          </button>
        </form>
      )}
    </section>
  );
}

export function WhatsApp({ about }: { about?: ChatAbout } = {}) {
  const { me } = useAuth();
  const b = useLoad(() => get<WhatsAppBinding>("/v1/me/whatsapp"), []);
  const [number, setNumber] = useState("");
  const [code, setCode] = useState("");
  const [typed, setTyped] = useState("");
  const [sent, setSent] = useState(false);
  const act = useAction();
  if (!b.data?.enabled) return b.error ? <ErrorBox error={b.error} /> : null;
  const pending = b.data.pending;
  return (
    <section className="card" data-testid="whatsapp">
      <h2 id="acct-whatsapp" style={{ marginTop: 0 }}>WhatsApp</h2>
      <p className="hint">
        {about?.lead ?? "Link your WhatsApp number to approve requests, check what ran and start workflows by chat"}
        {b.data.platform_number && (
          <>
            {" "}
            with Taskiem's number <strong>{b.data.platform_number}</strong>
          </>
        )}
        .{" "}
        {about?.tail ?? "You can do there only what you can do here. Some approvals still ask for your passkey or authenticator code."}
      </p>
      <ErrorBox error={act.error} />
      <ConfirmEmailFirst error={act.error} />
      {b.data.number && (
        <div className="row">
          <p className="grow">
            Linked:{" "}
            <strong data-testid="whatsapp-number">{b.data.number}</strong>{" "}
            {b.data.verified_at && (
              <span className="hint">since {fmtTime(b.data.verified_at)}</span>
            )}
            {b.data.dormant && <Dormant what="number" />}
          </p>
          {b.data.dormant && (
            <button
              disabled={act.busy}
              onClick={() => setNumber(b.data?.number ?? "")}
            >
              Link again
            </button>
          )}
          <button
            className="danger"
            disabled={act.busy}
            onClick={() =>
              confirm(
                /^owner\+.*@phone\.taskiem\.invalid$/.test(
                  me?.user?.email ?? "",
                )
                  ? "Unlink this number? Your account was made in a chat: its sign-in name comes from this number and is released with it. Add your email first, so you can still sign in."
                  : `Unlink this number?${b.data?.pin?.set ? " Your PIN goes with it: you set a new one before you next pay with a PIN." : ""}`,
              ) &&
              void act.run(
                async () => (await del("/v1/me/whatsapp"), b.reload()),
                "WhatsApp unlinked",
              )
            }
          >
            Unlink
          </button>
        </div>
      )}
      <form
        className="row"
        style={{ alignItems: "flex-end" }}
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(
            async () => (
              await post("/v1/me/whatsapp", {
                number,
                ...(await proof(me?.factors, typed, "whatsapp.link")),
              }),
              setTyped(""),
              setSent(true),
              b.reload()
            ),
            "Code sent",
          );
        }}
      >
        <Field
          label={
            b.data.number
              ? "Link another number instead"
              : "Your WhatsApp number"
          }
          hint={
            b.data.number && b.data.pin?.set
              ? "With the country code, e.g. +2348012345678. Linking a different number removes your PIN: you set a new one before you next pay with it."
              : "With the country code, e.g. +2348012345678"
          }
        >
          <input
            type="tel"
            value={number}
            onChange={(e) => setNumber(e.target.value)}
            placeholder="+234…"
            required
          />
        </Field>
        <ProofField to="link a number" value={typed} onChange={setTyped} />
        <button type="submit" disabled={act.busy}>
          Send a code
        </button>
      </form>
      {(pending || sent) && (
        <form
          className="row"
          style={{ alignItems: "flex-end" }}
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(
              async () => (
                await post("/v1/me/whatsapp/verify", { code }),
                setCode(""),
                setNumber(""),
                setSent(false),
                b.reload()
              ),
              "WhatsApp linked",
            );
          }}
        >
          <Field
            label={`Code sent to ${pending?.number ?? "your number"}`}
            hint="Or send the code back to Taskiem in WhatsApp. It works for 10 minutes."
          >
            <input
              inputMode="numeric"
              autoComplete="one-time-code"
              maxLength={6}
              value={code}
              onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
            />
          </Field>
          <button
            className="primary"
            type="submit"
            disabled={act.busy || code.length !== 6}
          >
            Link
          </button>
        </form>
      )}
      {b.data.number && b.data.flows && (
        <p className="hint">
          Your PIN, for approving here, is under <a href="#your-pin">Your PIN</a>.
        </p>
      )}
    </section>
  );
}

/** A chat silent too long (docs/spec/chat-way-in.md 6.6): it acts for no
 * one until it is linked again. */
function Dormant({ what }: { what: string }) {
  return (
    <span className="hint" data-testid="chat-dormant">
      <br />
      Resting: this {what} has been quiet a long time, so it acts for no one
      until you link it again.
    </span>
  );
}

/** Add your email (docs/spec/chat-way-in.md 10.4): for an account made in
 * chat, whose sign-in name receives no mail. Its link, once opened,
 * makes the email the account's. */
export function AddEmail() {
  const { me } = useAuth();
  const [email, setEmail] = useState("");
  const act = useAction();
  const wrong = !!me?.user && !me.user.email_placeholder && !me.user.email_verified;
  if (!me?.user?.email_placeholder && !wrong) return null;
  if (wrong)
    return (
      <section className="card" data-testid="correct-email">
        <h2 style={{ marginTop: 0 }}>Your email is not confirmed</h2>
        <p className="hint">
          We sent a link to <strong>{me?.user?.email}</strong>. Not yours, or
          spelt wrong? Give the right one: it takes its place once you open
          its link.
        </p>
        <ErrorBox error={act.error} />
        <form
          className="row"
          style={{ alignItems: "flex-end" }}
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(
              async () => (await post("/v1/me/email", { email }), setEmail("")),
              "A link is on its way: open it to confirm",
            );
          }}
        >
          <Field label="The right email">
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              autoComplete="email"
            />
          </Field>
          <button type="submit" disabled={act.busy}>
            Send the link
          </button>
        </form>
      </section>
    );
  return (
    <section className="card" data-testid="add-email">
      <h2 id="acct-add-your-email" style={{ marginTop: 0 }}>Add your email</h2>
      <p className="hint">
        Your account has no email yet, so Taskiem cannot email you. Add an
        email to get receipts and invoices, and to sign in here with it.
      </p>
      <ErrorBox error={act.error} />
      <form
        className="row"
        style={{ alignItems: "flex-end" }}
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(
            async () => (await post("/v1/me/email", { email }), setEmail("")),
            "A link is on its way: open it to confirm",
          );
        }}
      >
        <Field label="Email">
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
            autoComplete="email"
          />
        </Field>
        <button className="primary" type="submit" disabled={act.busy}>
          Send the link
        </button>
      </form>
    </section>
  );
}

/** Organisations that invited the member: they join when they accept, or
 * decline. Also the whole page of someone who belongs to no organisation
 * yet (`always`), whose session becomes one in the organisation they join. */
export function Invitations({
  always = false,
  onJoined,
}: {
  always?: boolean;
  onJoined?: (accepted: InvitationAccepted, invitation: Invitation) => void;
}) {
  const list = useLoad(
    () => get<{ invitations: Invitation[] }>("/v1/me/invitations"),
    [],
  );
  const act = useAction();
  if (!always && !list.data?.invitations.length) return null;
  if (always && list.data && !list.data.invitations.length) {
    return (
      <section className="card">
        <h2 id="acct-invitations" style={{ marginTop: 0 }}>Invitations</h2>
        <p>No invitations are waiting for you.</p>
      </section>
    );
  }
  return (
    <section className="card" data-testid="my-invitations">
      <h2 id="acct-invitations" style={{ marginTop: 0 }}>Invitations</h2>
      <ErrorBox error={act.error} />
      <Items label="Invitations">
        {(list.data?.invitations ?? []).map((i) => (
          <Row
            key={i.tenant_id}
            letter={i.tenant}
            title={i.tenant}
            sub={
              <span className="sub">
                {i.roles.map(roleWords).join(", ")} · invited {fmtTime(i.invited_at)}
              </span>
            }
            testid="my-invitation"
          >
            <button
              className="primary"
              disabled={act.busy}
              onClick={() =>
                void act.run(
                  async () => {
                    const r = await post<InvitationAccepted>(`/v1/me/invitations/${i.tenant_id}/accept`);
                    if (onJoined) onJoined(r, i);
                    else list.reload();
                  },
                  onJoined ? false : "Joined",
                )
              }
            >
              Accept
            </button>
            <button
              disabled={act.busy}
              onClick={() =>
                confirm(`Decline the invitation from ${i.tenant}?`) &&
                void act.run(
                  async () => (
                    await post(`/v1/me/invitations/${i.tenant_id}/decline`),
                    list.reload()
                  ),
                  "Invitation declined",
                )
              }
            >
              Decline
            </button>
          </Row>
        ))}
      </Items>
      <p className="hint">Accept, and the business opens. To come back here, press its name and choose You.</p>
    </section>
  );
}

/** The signed-in member's own security settings: the authenticator app used
 * for step-up on approvals that need it. */
export function Account() {
  const { me, refresh } = useAuth();
  const [pending, setPending] = useState<{ secret: string; uri: string }>();
  const [code, setCode] = useState("");
  const [typed, setTyped] = useState("");
  const act = useAction();
  // Wide enough, the page's parts are listed at the left.
  const index = useMediaQuery(SPLIT_FROM);
  const parts = useRef<HTMLDivElement>(null);
  return (
    <>
      <PageHeader
        title="Account"
        description="Your sign-in methods, invitations, and linked WhatsApp number, Telegram account and Slack."
      />
      <SignInWayCallout />
      {me?.user && (
        <p data-testid="account-whose">
          Signed in as <strong>{me.user.name || (me.user.email_placeholder ? me.user.phone : me.user.email)}</strong>
          {!me.user.email_placeholder && me.user.name && <> · {me.user.email}</>}
          {me.roles.length > 0 && <> · {me.roles.map(roleWords).join(", ")}</>}
          {me.tenant_name && <> · {me.tenant_name}</>}
        </p>
      )}
      <div className={index ? "index-desk" : undefined}>
        {index && <SectionIndex of={parts} />}
        <div ref={parts}>
      <Appearance />
      {me?.user && (
        <section className="card">
          <h2 id="acct-phone" style={{ marginTop: 0 }}>Phone</h2>
          <PhoneSetting />
        </section>
      )}
      <Invitations />
      <div id="sign-in-way">
        <AddEmail />
        <ChangePassword />
      </div>
      <ChatSignIn />
      <Passkeys />
      <PasskeyOnly />
      <div id="your-pin">
        <YourPin />
      </div>
      <FingerprintPhones />
      <WhatsApp />
      <Telegram />
      <Slack />
      <section className="card">
        <h2 id="acct-authenticator-app" style={{ marginTop: 0 }}>Authenticator app</h2>
        <p className="hint">
          An app on your phone, such as Google Authenticator, that shows a new
          code every half a minute. Some approvals ask for its code. Each code
          works once. Five wrong codes in 15 minutes stop codes for 15 minutes.
        </p>
        <ErrorBox error={act.error} />
        <ConfirmEmailFirst error={act.error} />
        {me?.totp && !pending && (
          <>
            <p>
              Your authenticator app is set up. To change it, remove it and set
              it up again.
            </p>
            <div className="row">
              <Field label="Current code, to remove it">
                <input
                  inputMode="numeric"
                  maxLength={6}
                  value={code}
                  onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
                />
              </Field>
              <button
                className="danger"
                disabled={act.busy || code.length !== 6}
                onClick={() =>
                  void act.run(
                    async () => (
                      await del("/v1/me/totp", { code }),
                      setCode(""),
                      await refresh()
                    ),
                    "Authenticator removed",
                  )
                }
              >
                Remove
              </button>
            </div>
          </>
        )}
        {!me?.totp && !pending && (
          <div className="row" style={{ alignItems: "flex-end" }}>
            <ProofField
              to="set up an authenticator"
              value={typed}
              onChange={setTyped}
            />
            <button
              className="primary"
              disabled={act.busy}
              onClick={() =>
                void act.run(
                  async () => (
                    setPending(
                      await post<{ secret: string; uri: string }>(
                        "/v1/me/totp",
                        await proof(me?.factors, typed, "totp.setup"),
                      ),
                    ),
                    setTyped("")
                  ),
                  false,
                )
              }
            >
              Set up an authenticator
            </button>
          </div>
        )}
        {pending && (
          <>
            <p>
              Add this account to your authenticator app with the key below (or
              open the link on the phone that has the app), then enter the code
              it shows.
            </p>
            <p>
              Key <code data-testid="totp-secret">{pending.secret}</code>
              <br />
              <a href={pending.uri}>Open in authenticator app</a>
            </p>
            <div className="row">
              <Field label="Code from the app">
                <input
                  inputMode="numeric"
                  autoComplete="one-time-code"
                  maxLength={6}
                  value={code}
                  onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
                />
              </Field>
              <button
                className="primary"
                disabled={act.busy || code.length !== 6}
                onClick={() =>
                  void act.run(
                    async () => (
                      await post("/v1/me/totp/confirm", { code }),
                      setPending(undefined),
                      setCode(""),
                      await refresh()
                    ),
                    "Authenticator added",
                  )
                }
              >
                Confirm
              </button>
            </div>
          </>
        )}
      </section>
        </div>
      </div>
    </>
  );
}

/** Light, dark, or the device's setting; kept in this browser (theme.ts). */
/** "Only sign in with my passkey" (docs/spec/optional-passkeys.md §4):
 * off by default; on and off are each confirmed with the passkey, and it
 * needs one to be on. */
function PasskeyOnly() {
  const { me, refresh } = useAuth();
  const act = useAction();
  if (!me?.user || !me.factors) return null;
  const on = !!me.user.passkey_only;
  const has = !!me.factors.passkey;
  return (
    <section className="card">
      <h2 id="acct-only-sign-in-with-my-passkey" style={{ marginTop: 0 }}>Only sign in with my passkey</h2>
      <p className="hint">
        {on
          ? "On: your password and your chat no longer sign you in on the web; only your passkey does. Turning it off needs your passkey."
          : has
            ? "Off: you can sign in with your password, your chat or your passkey. Turn it on so only your passkey works, even if your password is found out."
            : "Add a passkey above first. Then you can choose to sign in only with it."}
      </p>
      <ErrorBox error={act.error} />
      {(has || on) && (
        <button
          type="button"
          disabled={act.busy || !passkeysSupported()}
          onClick={() =>
            (on ||
              me.auth_method === "passkey" ||
              confirm("Only sign in with your passkey? You are signed out here now. To come back, choose Sign in with email, then Sign in with a passkey.")) &&
            void act.run(async () => {
              const passkey = await stepUpAssert("account.reauth", on ? "passkey_only.off" : "passkey_only.on");
              await put("/v1/me/passkey-only", { on: !on, passkey });
              await refresh();
            }, false)
          }
        >
          {on ? "Turn off" : "Turn on"}
        </button>
      )}
    </section>
  );
}

/** Signing in on the web with a code or link sent to the person's WhatsApp
 * or Telegram (docs/spec/chat-sign-in.md): on by default; off, no code is
 * sent and links from chat are refused. */
function ChatSignIn() {
  const { me, refresh } = useAuth();
  const act = useAction();
  const on = me?.user?.chat_signin;
  if (on === undefined) return null;
  return (
    <section className="card">
      <h2 id="acct-sign-in-with-whatsapp-or-telegram" style={{ marginTop: 0 }}>Sign in with WhatsApp or Telegram</h2>
      <p className="hint">
        {on
          ? "You can sign in here with a code sent to your WhatsApp or Telegram, or by sending sign in to Taskiem in your chat. Each time, your chat is told."
          : "Off: no code is sent to your chat, and sign-in links from your chat do not work."}
      </p>
      <ErrorBox error={act.error} />
      <button
        type="button"
        disabled={act.busy}
        onClick={() =>
          void act.run(async () => {
            await put("/v1/me/chat-signin", { on: !on });
            await refresh();
          }, false)
        }
      >
        {on ? "Turn off" : "Turn on"}
      </button>
    </section>
  );
}

export function Appearance() {
  const [theme, set] = useState<Theme>(savedTheme);
  const choices: [Theme, string][] = [
    ["light", "Light"],
    ["dark", "Dark"],
    ["system", "Match this device"],
  ];
  return (
    <section className="card">
      <h2 id="acct-appearance" style={{ marginTop: 0 }}>Appearance</h2>
      <div
        className="tabs"
        role="radiogroup"
        aria-label="Theme"
        style={{ marginBottom: 0 }}
      >
        {choices.map(([t, label]) => (
          <button
            key={t}
            type="button"
            role="radio"
            aria-checked={theme === t}
            className={theme === t ? "active" : ""}
            onClick={() => {
              setTheme(t);
              set(t);
            }}
          >
            {label}
          </button>
        ))}
      </div>
    </section>
  );
}
