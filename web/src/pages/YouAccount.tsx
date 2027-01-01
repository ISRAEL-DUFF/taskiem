import { KEPT_WORDS } from "../lib/people";
import { useEffect, useRef, useState } from "react";
import { Link, useLocation } from "react-router-dom";
import { ApiError, del, get, post, put, putForm, type ProofWays } from "../api";
import { useAuth } from "../auth";
import { dateLabel } from "../lib/invoices";
import { sentWords, showPhone, testModeVia } from "../lib/phone";
import { browserEnv, enableYouPush, findYouDevice, previewWords, pushSupport, serverKey, setYouPreview, type PushDevice } from "../lib/push";
import {
  accountDeletedPath,
  deleteBlocked,
  deleteBody,
  deletedWords,
  deleteProblem,
  deleteProofs,
  holdersWords,
  NOTIFY_KINDS,
  NOTIFY_OFF_WORDS,
  photoFileProblem,
  photoProblem,
  privacyLine,
  toldOf,
  type DeleteProof,
  type YouNotifications,
  type YouPrivacy,
} from "../lib/youaccount";
import { assert, passkeysSupported } from "../passkeys";
import { ErrorBox, Field, Items, PageHeader, PasswordInput, Row, Skeleton, useAction, useLoad } from "../ui";
import { ChatAvatar } from "./ChatAvatar";
import { useConfirm } from "./ConfirmSheet";
import { ProofStep } from "./Switch";
import { CodeField, useCountdown } from "./WayIn";

// You's own settings (docs/spec/taskiem-for-everyone.md §7, §14): the
// person's photo (theirs alone: businesses never see it), which pushes
// they get from businesses, the privacy page (what businesses see, which
// businesses have their number, how to ask one to erase it) and deleting
// the account.

/** The person's photo, at the top of Your account. */
export function YouPhoto() {
  const { me, refresh } = useAuth();
  const file = useRef<HTMLInputElement>(null);
  const [problem, setProblem] = useState<string>();
  const act = useAction();
  const photo = me?.user?.photo ?? null;
  const name = me?.user?.name || "You";
  const pick = (f: File | undefined) => {
    if (!f) return;
    const wrong = photoFileProblem(f);
    setProblem(wrong ?? undefined);
    if (wrong) return;
    const form = new FormData();
    form.append("file", f);
    void act.run(async () => {
      await putForm("/v1/me/photo", form);
      await refresh();
    }, photo ? "Photo changed" : "Photo added");
  };
  const said = problem ?? photoProblem(act.error);
  return (
    <div className="setting-line you-photo-line" data-testid="you-photo">
      <ChatAvatar name={name} logo={photo?.url} className="chat-link-avatar" />
      <div className="grow">
        <strong>Photo</strong>
        <div className="sub">{photo ? "Only you see it." : "No photo yet."} Businesses you chat with or order from never see your photo: they see your name and phone number.</div>
        <div className="row-actions">
          <label className="button small you-photo-pick">
            <input
              ref={file}
              type="file"
              accept="image/jpeg,image/png,image/webp"
              className="sr-only"
              disabled={act.busy}
              onChange={(e) => {
                pick(e.target.files?.[0]);
                e.target.value = "";
              }}
              data-testid="you-photo-file"
            />
            {act.busy ? "Saving…" : photo ? "Change photo" : "Add a photo"}
          </label>
          {photo && (
            <button
              type="button"
              className="small danger"
              disabled={act.busy}
              onClick={() =>
                void act.run(async () => {
                  await del("/v1/me/photo");
                  await refresh();
                }, "Photo removed")
              }
              data-testid="you-photo-remove"
            >
              Remove photo
            </button>
          )}
        </div>
        {said ? (
          <p className="error" role="alert" data-testid="you-photo-problem">
            {said}
          </p>
        ) : (
          <ErrorBox error={act.error} />
        )}
      </div>
    </div>
  );
}

/** Which pushes the person gets from businesses and people: a switch for each kind. */
export function YouNotificationsCard() {
  const view = useLoad(() => get<YouNotifications>("/v1/me/notifications"), []);
  const [now, setNow] = useState<YouNotifications>();
  const act = useAction();
  const n = now ?? view.data;
  const turn = (key: keyof YouNotifications, on: boolean) => {
    if (!n) return;
    const was = n;
    setNow({ ...n, [key]: on });
    void act
      .run(async () => setNow(await put<YouNotifications>("/v1/me/notifications", { [key]: on })), false)
      .then((ok) => ok || setNow(was));
  };
  return (
    <section className="card" aria-labelledby="you-notify" data-testid="you-notifications">
      <h2 id="you-notify">Notifications</h2>
      <p className="hint">What businesses and people may notify you about on your phone.</p>
      {!n && !view.error && <Skeleton rows={1} label="Loading your notifications…" />}
      <ErrorBox error={view.error ?? act.error} />
      {n &&
        NOTIFY_KINDS.map((k) => (
          <label key={k.key} className="switch-line you-notify-line">
            <input type="checkbox" role="switch" checked={!!n[k.key]} disabled={act.busy} onChange={(e) => turn(k.key, e.target.checked)} data-testid={`you-notify-${k.key}`} />{" "}
            <span>
              {k.label}
              <span className="hint block">{k.hint}</span>
            </span>
          </label>
        ))}
      {n && <p className="hint">{NOTIFY_OFF_WORDS}</p>}
      <YouBrowserPush />
    </section>
  );
}

/**
 * Someone signed in and it was not the person (a new sign-in's notification,
 * "Not me"): one press signs every other phone and browser out, then what
 * else to change.
 */
export function SecurePage() {
  const { me } = useAuth();
  const { confirm, node } = useConfirm();
  const [done, setDone] = useState<number>();
  const act = useAction();
  const email = me?.user?.email_placeholder ? null : me?.user?.email;
  const signOut = async () => {
    const yes = await confirm({
      title: "Sign out everywhere else?",
      body: "Every other phone and browser signed in as you is signed out, in all your businesses. This browser stays signed in.",
      ok: "Sign them out",
    });
    if (yes) void act.run(async () => setDone((await post<{ signed_out: number }>("/v1/me/sign-out-others")).signed_out), false);
  };
  return (
    <>
      <PageHeader title="Secure your account" description="If a sign-in was not you, start with the first." />
      {node}
      <section className="card" data-testid="secure-account">
        <div className="setting-line">
          <div className="grow">
            <strong>{done === undefined ? "Sign out everywhere else" : "Signed out everywhere else"}</strong>
            <div className="sub" role="status">
              {done === undefined
                ? "Every other phone and browser. This one stays signed in."
                : done === 0
                  ? "No other phone or browser was signed in."
                  : "Only this browser is signed in now."}
            </div>
          </div>
          {done === undefined && (
            <button type="button" className="danger" disabled={act.busy} onClick={() => void signOut()} data-testid="secure-sign-out">
              Sign them out
            </button>
          )}
        </div>
        <ErrorBox error={act.error} />
        <div className="setting-line">
          <div className="grow">
            <strong>Change your PIN</strong>
            <div className="sub">If someone may know it.</div>
          </div>
          <Link className="button" to={me?.personal ? "/you/settings" : "/account"}>
            Open<span className="sr-only"> your PIN</span>
          </Link>
        </div>
        {email && (
          <div className="setting-line">
            <div className="grow">
              <strong>Set a new password</strong>
              <div className="sub">We email you a link.</div>
            </div>
            <Link className="button" to="/forgot-password">
              Open<span className="sr-only"> a new password</span>
            </Link>
          </div>
        )}
        <div className="setting-line">
          <div className="grow">
            <strong>Ask for help</strong>
            <div className="sub">A person at Taskiem answers.</div>
          </div>
          <Link className="button" to="/you/help">
            Open<span className="sr-only"> help</span>
          </Link>
        </div>
      </section>
      <p className="hint">Taskiem never asks for your PIN, your password or a sign-in code in a chat or on a call.</p>
    </>
  );
}

/**
 * This browser as one of the person's own devices (people-chatting §6.2):
 * notifications on it, and whether they show what a message says
 * (PUT /v1/me/push `preview`, PATCH /v1/me/push/{id}). Offered only where
 * the browser and the server can push.
 */
export function YouBrowserPush() {
  const [st, setSt] = useState<{ k: "look" | "none" | "off" | "busy" | "denied" | "failed" } | { k: "on"; device: PushDevice }>({ k: "look" });
  const [saving, setSaving] = useState(false);
  const [problem, setProblem] = useState<string>();
  useEffect(() => {
    let live = true;
    void (async () => {
      if (pushSupport(browserEnv()) !== "yes" || !(await serverKey())) return live && setSt({ k: "none" });
      const device = await findYouDevice();
      if (live) setSt(device ? { k: "on", device } : { k: "off" });
    })();
    return () => {
      live = false;
    };
  }, []);
  if (st.k === "look" || st.k === "none") return null;
  const turnOn = () => {
    setSt({ k: "busy" });
    void enableYouPush(true).then(async (r) => {
      if (!r.ok) return setSt({ k: r.why === "denied" ? "denied" : "failed" });
      const device = await findYouDevice();
      setSt(device ? { k: "on", device } : { k: "failed" });
    });
  };
  const preview = (on: boolean) => {
    if (st.k !== "on") return;
    const was = st.device;
    setProblem(undefined);
    setSaving(true);
    setSt({ k: "on", device: { ...was, preview: on } });
    setYouPreview(was.id, on)
      .then(
        (d) => setSt({ k: "on", device: d ?? { ...was, preview: on } }),
        () => {
          setSt({ k: "on", device: was });
          setProblem("That did not save. Check your connection and try again.");
        },
      )
      .finally(() => setSaving(false));
  };
  return (
    <div className="you-browser-push" data-testid="you-browser-push">
      <h3>On this browser</h3>
      {st.k === "on" ? (
        <>
          <p className="hint">Notifications come to this browser when Taskiem is closed.</p>
          <label className="switch-line you-notify-line">
            <input type="checkbox" role="switch" checked={st.device.preview} disabled={saving} onChange={(e) => preview(e.target.checked)} data-testid="you-push-preview" />{" "}
            <span>
              Show what the message says
              <span className="hint block" data-testid="you-push-preview-words">
                {previewWords(st.device.preview)}
              </span>
            </span>
          </label>
          {problem && (
            <p className="error" role="alert">
              {problem}
            </p>
          )}
        </>
      ) : (
        <>
          <p className="hint">
            {st.k === "denied"
              ? "Notifications are blocked in this browser. Allow them for Taskiem in your browser's settings, then try again."
              : st.k === "failed"
                ? "That did not work. Try again."
                : "Get a notification here when someone writes to you, even with Taskiem closed."}
          </p>
          <button type="button" disabled={st.k === "busy"} onClick={turnOn} data-testid="you-push-on">
            {st.k === "busy" ? "Turning on…" : "Notify me on this browser"}
          </button>
        </>
      )}
    </div>
  );
}

/** Privacy and deleting the account, as rows on Settings. */
export function YouPrivacyLinks() {
  return (
    <section className="card" aria-labelledby="you-privacy-links">
      <h2 id="you-privacy-links">Privacy and your account</h2>
      <div className="setting-line">
        <div className="grow">
          <strong>Privacy</strong>
          <div className="sub">What businesses see of you, which have your number, and how to ask one to erase it.</div>
        </div>
        <Link className="button" to="/you/settings/privacy" data-testid="you-privacy-open">
          See privacy
        </Link>
      </div>
      <div className="setting-line">
        <div className="grow">
          <strong>Get a copy of your data</strong>
          <div className="sub">Your account, chats, orders and payments, in one file.</div>
        </div>
        <Link className="button" to="/you/settings/copy" data-testid="you-copy-open">
          Get a copy
        </Link>
      </div>
      <div className="setting-line">
        <div className="grow">
          <strong>Delete your account</strong>
          <div className="sub">Your chats, saved addresses, photo and settings go, for good.</div>
        </div>
        <Link className="button you-danger-link" to="/you/settings/delete" data-testid="you-delete-open">
          Delete account
        </Link>
      </div>
    </section>
  );
}

/** /you/settings/privacy. */
export function YouPrivacyPage() {
  const view = useLoad(() => get<YouPrivacy>("/v1/me/privacy"), []);
  const p = view.data;
  return (
    <>
      <p className="crumbs">
        <Link to="/you/settings" aria-label="Back to Settings">
          Settings
        </Link>
      </p>
      <PageHeader title="Privacy" description="What businesses on Taskiem see of you, and how to ask one to erase it." />
      {!p && !view.error && <Skeleton rows={3} label="Loading your privacy page…" />}
      <ErrorBox error={view.error} />
      {p && (
        <>
          <section className="card" aria-labelledby="privacy-shown" data-testid="privacy-shown">
            <h2 id="privacy-shown">What a business sees</h2>
            <p className="hint">A business you chat with or order from sees:</p>
            <Items label="What a business sees">
              <Row icon="members" title="Your name" sub={<span className="sub">{p.shown_to_businesses.name || "No name yet"}</span>} testid="privacy-name" />
              <Row icon="bell" title="Your phone number" sub={<span className="sub">{p.shown_to_businesses.phone ? showPhone(p.shown_to_businesses.phone) : "No phone yet"}</span>} testid="privacy-phone" />
            </Items>
            <p className="hint" data-testid="privacy-photo">
              {p.shown_to_businesses.photo ? "Your photo is shown to them." : "Not your photo: only you see it."} With an order, they also see the address you gave for it.
            </p>
          </section>
          <section className="card" aria-labelledby="privacy-holders" data-testid="privacy-businesses">
            <h2 id="privacy-holders">Businesses that have your number</h2>
            <p className="hint">{holdersWords(p.businesses.length)}</p>
            {p.businesses.length > 0 && (
              <Items label="Businesses that have your number">
                {p.businesses.map((b) => (
                  <Row key={b.business_id} letter={b.business} title={b.business} sub={<span className="sub">{privacyLine(b, dateLabel)}</span>} testid="privacy-business">
                    {b.chat_id ? (
                      <Link className="button small" to={`/you/chats/${encodeURIComponent(b.chat_id)}`}>
                        Ask in the chat<span className="sr-only"> with {b.business}</span>
                      </Link>
                    ) : (
                      <Link className="button small" to={`/you/chats/new?business=${encodeURIComponent(b.business_id)}`}>
                        Start a chat<span className="sr-only"> with {b.business}</span>
                      </Link>
                    )}
                  </Row>
                ))}
              </Items>
            )}
          </section>
          <section className="card" aria-labelledby="privacy-erase" data-testid="privacy-erase">
            <h2 id="privacy-erase">Asking a business to erase your details</h2>
            <p>{p.erase.words}</p>
            {p.erase.how === "ask_in_chat" && (
              <p className="hint">
                Open the business's chat above and ask it there. If it does not answer, use Report in the chat. Deleting your account does not erase what businesses keep.
              </p>
            )}
          </section>
          <section className="card" aria-labelledby="privacy-copy">
            <h2 id="privacy-copy">A copy of your data</h2>
            <p>
              <Link to="/you/settings/copy">Get a copy of what Taskiem has about you</Link>
            </p>
          </section>
          <section className="card" aria-labelledby="privacy-people" data-testid="privacy-people-chats">
            <h2 id="privacy-people">Chats with people</h2>
            <p>{KEPT_WORDS}</p>
            <p className="hint">
              <Link to="/transparency" data-testid="privacy-transparency">
                How many requests from the authorities Taskiem received
              </Link>
            </p>
            <p className="hint">
              <Link to="/you/settings/standing" data-testid="privacy-standing">
                Your standing: what Taskiem's moderators decided about you, and how to appeal
              </Link>
            </p>
            <p className="hint">
              <Link to="/you/settings/people" data-testid="privacy-people-settings">
                Who can find you, message you, and see when you were last here
              </Link>
            </p>
          </section>
        </>
      )}
    </>
  );
}

/** An action whose refusal the page itself shows where it happened. */
function useOnPage() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const run = async (fn: () => Promise<unknown>, _success: false) => {
    void _success;
    setBusy(true);
    setError(undefined);
    try {
      await fn();
      return true;
    } catch (e) {
      setError(e);
      return false;
    } finally {
      setBusy(false);
    }
  };
  return { busy, error, run, clear: () => setError(undefined) };
}

/** One fresh proof that it is the person: a code to their phone, a passkey
 * or their password, for what is asked under `what.path`. */
function useProof(what: { name: string; path: string; codeLabel: string }, act: ReturnType<typeof useOnPage>) {
  const { me } = useAuth();
  const ways = deleteProofs(me?.user?.phone, me?.factors, passkeysSupported());
  const [way, setWay] = useState<DeleteProof | undefined>(ways[0]);
  const [sent, setSent] = useState<{ sent_via: string; test_code?: string }>();
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [left, wait] = useCountdown();
  const phone = me?.user?.phone ?? "";

  const sendCode = (via?: "whatsapp" | "sms") =>
    void act.run(async () => {
      const r = await post<{ sent_via: string; test_code?: string }>(`${what.path}/start`, via === "sms" ? { via } : {});
      setSent(r);
      setCode("");
      wait(60);
    }, false);

  const fields = (
    <>
      {ways.length === 0 && <p>Your account has no way to prove it's you here. Add a phone number in Settings first.</p>}
      {ways.length > 1 && (
        <fieldset className="pc-choice">
          <legend>How do you want to prove it?</legend>
          {ways.map((w) => (
            <label key={w} className="switch-line">
              <input type="radio" name={`${what.name}-proof`} checked={way === w} onChange={() => (setWay(w), act.clear())} />{" "}
              <span>{w === "code" ? `A code to ${showPhone(phone)}` : w === "passkey" ? "Your passkey" : "Your password"}</span>
            </label>
          ))}
        </fieldset>
      )}
      {way === "code" &&
        (sent ? (
          <>
            <p role="status">{sentWords(sent.sent_via, phone)}</p>
            <CodeField
              label={what.codeLabel}
              code={code}
              setCode={setCode}
              left={left}
              busy={act.busy}
              sms={sent.sent_via !== "sms" && !testModeVia(sent.sent_via)}
              testCode={sent.test_code}
              onResend={sendCode}
            />
          </>
        ) : (
          <p>
            <button type="button" disabled={act.busy} onClick={() => sendCode()} data-testid={`${what.name}-send-code`}>
              Send me a code
            </button>
          </p>
        ))}
      {way === "password" && (
        <Field label="Your password">
          <PasswordInput autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </Field>
      )}
    </>
  );
  return {
    way,
    fields,
    ready: !!way && (way === "code" ? code.length === 6 : way === "password" ? password.length > 0 : true),
    give: async () => ({
      code: way === "code" ? code : undefined,
      password: way === "password" ? password : undefined,
      credential: way === "passkey" ? ((await assert(`${what.path}/passkey/options`)) as unknown) : undefined,
    }),
  };
}

/** /you/settings/copy: a copy of the person's own data, made as it is
 * downloaded and never kept. */
export function DataCopyPage() {
  const { me } = useAuth();
  const [proving, setProving] = useState<ProofWays>();
  const [proved, setProved] = useState(false);
  const [ready, setReady] = useState("");
  const old = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(old.current), []);
  const act = useOnPage();
  const proof = useProof({ name: "copy", path: "/v1/me/data-copy", codeLabel: "Code to get a copy of your data" }, act);
  const many = act.error instanceof ApiError && act.error.status === 429 && /copies today/.test(act.error.message);
  const said = many ? null : deleteProblem(act.error);
  const ask = () =>
    void act.run(async () => {
      const { code, password, credential } = await proof.give();
      try {
        const r = await post<{ url: string; expires_in: number }>("/v1/me/data-copy", { code, password, credential });
        setReady(r.url);
        // Too old, it would download an error: back to asking.
        clearTimeout(old.current);
        old.current = setTimeout(() => setReady(""), r.expires_in * 1000);
      } catch (e) {
        if (e instanceof ApiError && e.body.second_proof_required) {
          setProving((e.body.ways as ProofWays | undefined) ?? me?.second_proof?.ways ?? { passkey: false, email: false, password: false });
          return;
        }
        throw e;
      }
    }, false);
  return (
    <>
      <p className="crumbs">
        <Link to="/you/settings" aria-label="Back to Settings">
          Settings
        </Link>
      </p>
      <PageHeader title="Get a copy of your data" />
      <section className="card" aria-labelledby="copy-what">
        <h2 id="copy-what">What you get</h2>
        <ul className="you-delete-list">
          <li>Your account, chats and their files, orders, payments, addresses and what you saved, in one ZIP file. Open index.html in it to read.</li>
          <li>Not what a business keeps about you: ask that business.</li>
          <li>Anyone who has the file can read all of it, so keep it somewhere safe.</li>
        </ul>
      </section>
      {ready ? (
        <section className="card" aria-labelledby="copy-ready" data-testid="copy-ready">
          <h2 id="copy-ready">Your copy is ready</h2>
          <p role="status">Download it within 30 minutes. With many chats it can take a few minutes, so keep Taskiem open.</p>
          <a className="button primary" href={ready} download>
            Download your copy
          </a>
        </section>
      ) : (
        <section className="card" aria-labelledby="copy-proof">
          <h2 id="copy-proof">Confirm it's you</h2>
          {proved && (
            <p className="notice" role="status">
              Done: this device is proved. Now get your copy.
            </p>
          )}
          {proof.fields}
          {proof.way === "passkey" && <p className="hint">Your browser asks for your passkey when you press Get my copy.</p>}
          {said ? (
            <p className="error" role="alert">
              {said}
            </p>
          ) : (
            <ErrorBox error={act.error} />
          )}
          <div className="row-actions">
            <button type="button" className="primary" disabled={!proof.ready || act.busy} onClick={ask} data-testid="copy-ask">
              {act.busy ? "One moment…" : "Get my copy"}
            </button>
          </div>
        </section>
      )}
      {proving && (
        <ProofStep
          ways={proving}
          onClose={() => setProving(undefined)}
          onProved={() => {
            setProving(undefined);
            setProved(true);
          }}
        />
      )}
    </>
  );
}

/** /you/settings/delete: deleting the account, with a fresh proof. */
export function DeleteAccountPage() {
  const { me, gone } = useAuth();
  const [sure, setSure] = useState(false);
  const [proving, setProving] = useState<ProofWays>();
  const [proved, setProved] = useState(false);
  // Every refusal is said on this page, beside its button (no toast over it).
  const act = useOnPage();
  const blocked = deleteBlocked(act.error);
  const said = deleteProblem(act.error);
  const proof = useProof({ name: "delete", path: "/v1/me/delete", codeLabel: "Code to delete your account" }, act);
  const way = proof.way;

  const remove = () =>
    void act.run(async () => {
      const given = await proof.give();
      try {
        const r = await post<{ deleted: boolean; businesses_told: number }>(
          "/v1/me/delete",
          deleteBody(given),
        );
        // Gone: this tab forgets the person, and the page that says so is
        // loaded afresh (signed out, nothing of the account left in memory).
        gone();
        window.location.replace(accountDeletedPath(r.businesses_told));
      } catch (e) {
        // A new device first proves itself another way (§5.4), then deletes.
        if (e instanceof ApiError && e.body.second_proof_required) {
          setProving((e.body.ways as ProofWays | undefined) ?? me?.second_proof?.ways ?? { passkey: false, email: false, password: false });
          return;
        }
        throw e;
      }
    }, false);

  const ready = sure && proof.ready;
  return (
    <>
      <p className="crumbs">
        <Link to="/you/settings" aria-label="Back to Settings">
          Settings
        </Link>
      </p>
      <PageHeader title="Delete your account" />
      <section className="card" aria-labelledby="delete-what" data-testid="delete-what">
        <h2 id="delete-what">What happens</h2>
        <ul className="you-delete-list">
          <li>Your chats, saved addresses, photo and settings are deleted, and you are signed out everywhere.</li>
          <li>Each business you chat with is told only “This customer left Taskiem”, and can't message you any more.</li>
          <li>Businesses keep their own records of your orders and invoices. To ask one to erase them, ask it in its chat first: see <Link to="/you/settings/privacy">Privacy</Link>.</li>
          <li>It can't be undone. To use Taskiem again you start a new account.</li>
        </ul>
      </section>
      {blocked ? (
        <section className="card" aria-labelledby="delete-blocked" data-testid="delete-blocked">
          <h2 id="delete-blocked">{blocked.title}</h2>
          <p>{blocked.line}</p>
          <Items label="Your businesses">
            {blocked.businesses.map((b) => (
              <Row key={b} letter={b} title={b} testid="delete-blocked-business" />
            ))}
          </Items>
          <ol className="you-delete-steps">
            {blocked.steps.map((s) => (
              <li key={s}>{s}</li>
            ))}
          </ol>
          <button type="button" onClick={act.clear}>
            I've done this, try again
          </button>
        </section>
      ) : (
        <section className="card" aria-labelledby="delete-proof" data-testid="delete-proof">
          <h2 id="delete-proof">Confirm it's you</h2>
          {proved && (
            <p className="notice" role="status">
              Done: this device is proved. Now delete your account.
            </p>
          )}
          {proof.fields}
          {way === "passkey" && <p className="hint">Your browser asks for your passkey when you press Delete.</p>}
          <label className="switch-line">
            <input type="checkbox" checked={sure} onChange={(e) => setSure(e.target.checked)} data-testid="delete-sure" />{" "}
            <span>I understand my account is deleted for good</span>
          </label>
          {said ? (
            <p className="error" role="alert" data-testid="delete-problem">
              {said}
            </p>
          ) : (
            <ErrorBox error={act.error} />
          )}
          <div className="row-actions">
            <button type="button" className="danger" disabled={!ready || act.busy} onClick={remove} data-testid="delete-account">
              {act.busy ? "Deleting…" : "Delete my account"}
            </button>
            <Link className="button" to="/you/settings">
              Keep my account
            </Link>
          </div>
        </section>
      )}
      {proving && (
        <ProofStep
          ways={proving}
          onClose={() => setProving(undefined)}
          onProved={() => {
            setProving(undefined);
            setProved(true);
          }}
        />
      )}
    </>
  );
}

/** /account-deleted: the account is gone (signed out by then). */
export function AccountDeleted() {
  const loc = useLocation();
  const told = toldOf(loc.search);
  return (
    <div className="login card" data-testid="account-deleted">
      <h1>Your account is deleted</h1>
      <p role="status">{told === undefined ? "Your account is deleted, and you are signed out everywhere." : deletedWords(told)}</p>
      <p className="hint">Thank you for using Taskiem. You can start again with a new account at any time.</p>
      <Link className="button primary" to="/login">
        Back to Taskiem
      </Link>
    </div>
  );
}

interface ChatLinked {
  enabled: boolean;
  linked: boolean;
  /** Which number or account. */
  who: string;
  since?: string;
  dormant?: boolean;
  /** Opens Taskiem there, with the word that starts linking. */
  open?: string;
}

/** Settings › WhatsApp and Telegram: Taskiem from there too. It is linked by
 * writing to Taskiem, then a Yes in the Taskiem chat here. */
export function YouChatsCard() {
  const { me } = useAuth();
  const act = useAction();
  const wa = useLoad(async (): Promise<ChatLinked> => {
    const b = await get<{ enabled: boolean; number: string | null; verified_at: string | null; platform_number?: string; dormant?: boolean }>("/v1/me/whatsapp");
    const to = (b.platform_number ?? "").replace(/\D/g, "");
    return { enabled: b.enabled, linked: !!b.number, who: b.number ? showPhone(b.number) : "", since: b.verified_at ?? undefined, dormant: b.dormant, open: to ? `https://wa.me/${to}?text=apps` : undefined };
  }, []);
  const tg = useLoad(async (): Promise<ChatLinked> => {
    const b = await get<{ enabled: boolean; linked: boolean; username?: string; verified_at?: string; bot_username?: string; dormant?: boolean }>("/v1/me/telegram");
    return { enabled: b.enabled, linked: b.linked, who: b.username ? `@${b.username}` : "Your Telegram account", since: b.verified_at, dormant: b.dormant, open: b.bot_username ? `https://t.me/${b.bot_username}` : undefined };
  }, []);
  const rows = [
    { name: "WhatsApp", path: "/v1/me/whatsapp", load: wa, how: "Write “apps” to Taskiem from the number on your account.", lose: " Your PIN goes with it: set it again after." },
    { name: "Telegram", path: "/v1/me/telegram", load: tg, how: "Open Taskiem there and share your number.", lose: "" },
  ].filter((r) => r.load.data?.enabled);
  // Linking goes by the number on the account.
  if (rows.length === 0 || (!me?.user?.phone && !rows.some((r) => r.load.data?.linked))) return null;
  return (
    <section className="card" aria-labelledby="you-chats-h" data-testid="you-chats">
      <h2 id="you-chats-h">WhatsApp and Telegram</h2>
      <p className="hint">Use your apps from there too. Write to Taskiem, then say Yes in your Taskiem chat here.</p>
      <ErrorBox error={act.error} />
      {rows.map((r) => {
        const d = r.load.data as ChatLinked;
        return (
          <div key={r.name} className="setting-line" data-testid={`you-chats-${r.name.toLowerCase()}`}>
            <div className="grow">
              <strong>{r.name}</strong>
              <div className="sub">
                {!d.linked ? r.how : d.dormant ? `${d.who} has been quiet a long time, so it is resting. Unlink it, then link it again.` : `${d.who}${d.since ? `, linked ${dateLabel(d.since)}` : ""}`}
              </div>
            </div>
            {d.linked ? (
              <button
                type="button"
                className="danger"
                disabled={act.busy}
                onClick={() =>
                  confirm(`Unlink ${r.name}?${r.lose}`) &&
                  void act.run(async () => {
                    await del(r.path);
                    r.load.reload();
                  }, `${r.name} unlinked`)
                }
              >
                Unlink<span className="sr-only"> {r.name}</span>
              </button>
            ) : (
              d.open && (
                <a className="button" href={d.open} target="_blank" rel="noopener noreferrer">
                  Open<span className="sr-only"> {r.name}</span>
                </a>
              )
            )}
          </div>
        );
      })}
    </section>
  );
}
