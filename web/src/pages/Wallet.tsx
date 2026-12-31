// The Wallet page (docs/spec/personal-money.md §7, phase 4): built once
// for a person's own wallet on You (/you/wallet, GET /v1/me/wallet) and a
// business's Taskiem wallet (/money/wallet, receive money with Taskiem):
// the balance on a pine hero, the account number to add money to (copy,
// share), Send, Withdraw, Bills, the latest movements and the statement.
//
// On You it also opens the wallet (email and BVN, asked once), finishes
// one whose number did not come, withdraws to "Your bank account" with the
// PIN or a passkey as the server's step_up says (one Idempotency-Key per
// withdrawal, reused by Try again, then followed until it ends), and sets
// the person's own daily limit.

import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { Link, useNavigate } from "react-router-dom";
import { ApiError, get, post, postOnce, put } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { passkeysSupported, assert } from "../passkeys";
import { toast } from "../toast";
import { EmptyState, ErrorBox, Field, Items, Modal, PageHeader, Row, Skeleton, fmtTime, useAction, useLoad } from "../ui";
import { naira } from "../lib/invoices";
import { payNotHeard } from "../lib/payments";
import { PIN_DIGITS } from "../lib/pin";
import { periodFor, periodProblem, periodWords, type Period } from "../lib/money";
import { TX_ALL, WALLET_CHANNEL, txExportName, txExportPath } from "../lib/transactions";
import type { Balance, ReceiveMoney } from "../lib/receiveMoney";
import { receiveHero } from "../lib/receiveMoney";
import {
  OPEN_FIELDS,
  apiHref,
  bankLine,
  heldWords,
  limitCheck,
  mayHaveReached,
  openProblem,
  pinWay,
  pageLink,
  refusalTitle,
  spaced,
  stillGoing,
  tierWords,
  WITHDRAW_LOST,
  walletState,
  withdrawCheck,
  withdrawKey,
  withdrawKeyDone,
  withdrawalState,
  type YouWalletView,
  type YouWithdrawal,
  YOUR_PIN,
} from "../lib/youMoney";
import { BillSheet } from "./BillBuy";
import { MoneyTabs } from "./Money";
import { RecentMovements } from "./Movements";

// --- refusals, in plain words ---

/** A refusal: its title by its code, the server's own words under it. */
export function Refusal({ error, action }: { error: unknown; action?: ReactNode }) {
  if (!error) return null;
  const title = error instanceof ApiError ? refusalTitle(error.body.code) : undefined;
  if (!title)
    return (
      <>
        <ErrorBox error={error} />
        {action && <div className="toolbar refusal-acts">{action}</div>}
      </>
    );
  const pin = pinWay((error as ApiError).body.code);
  return (
    <div className="error" role="alert" data-testid="refusal">
      <strong className="refusal-title">{title}</strong> {(error as ApiError).message}
      {(action || pin) && (
        <div className="toolbar refusal-acts">
          {pin && (
            <Link className="button" to={YOUR_PIN}>
              {pin}
            </Link>
          )}
          {action}
        </div>
      )}
    </div>
  );
}

// --- the person's PIN or passkey, as the server asks (403 step_up) ---

/** What a step-up on You is given: the PIN, or a passkey asked for it. */
export type YouProof = { pin?: string; passkey?: unknown };

interface Asked {
  title: string;
  operation: string;
  methods: string[];
  message: string;
  pinLimit?: number;
  send: (p: YouProof) => Promise<unknown>;
  resolve: (v: unknown) => void;
  reject: (e: unknown) => void;
}

/**
 * A change on You the server holds to the person's PIN or passkey
 * (withdrawing, Your bank account, a higher daily limit): sent first as
 * it is; when the answer asks for a step-up, the person types their PIN
 * or uses their passkey (asked of POST /v1/me/wallet/step-up/options for
 * that operation), and it is sent again with it. The web has no
 * fingerprint: the app's phones do.
 */
export function useYouProof(): { request: <T>(title: string, send: (p: YouProof) => Promise<T>) => Promise<T>; modal: ReactNode } {
  const [asked, setAsked] = useState<Asked | null>(null);
  const ref = useRef<Asked | null>(null);
  const request = <T,>(title: string, send: (p: YouProof) => Promise<T>): Promise<T> =>
    send({}).catch((e: unknown) => {
      if (!(e instanceof ApiError) || e.status !== 403 || e.body.step_up !== "required") throw e;
      return new Promise<T>((resolve, reject) => {
        const a: Asked = {
          title,
          operation: String(e.body.operation ?? "you.withdraw"),
          methods: Array.isArray(e.body.methods) ? (e.body.methods as string[]) : [],
          message: e.message,
          pinLimit: typeof e.body.pin_limit_kobo === "number" ? e.body.pin_limit_kobo : undefined,
          send,
          resolve: resolve as (v: unknown) => void,
          reject,
        };
        ref.current = a;
        setAsked(a);
      });
    });
  const close = () => {
    ref.current?.reject(new Error("Not confirmed: nothing was done."));
    ref.current = null;
    setAsked(null);
  };
  const done = (v: unknown) => {
    ref.current?.resolve(v);
    ref.current = null;
    setAsked(null);
  };
  const fail = (e: unknown) => {
    ref.current?.reject(e);
    ref.current = null;
    setAsked(null);
  };
  return { request, modal: asked ? <ProofModal a={asked} onClose={close} onDone={done} onFail={fail} /> : null };
}

function ProofModal({ a, onClose, onDone, onFail }: { a: Asked; onClose: () => void; onDone: (v: unknown) => void; onFail: (e: unknown) => void }) {
  const [pin, setPin] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const pinOK = a.methods.includes("pin");
  const keyOK = a.methods.includes("passkey") && passkeysSupported();
  const send = async (proof: () => Promise<YouProof>) => {
    setBusy(true);
    setError(undefined);
    try {
      onDone(await a.send(await proof()));
    } catch (e) {
      // A wrong PIN is typed again; anything else is said on the page.
      if (e instanceof ApiError && (e.body.code === "pin_wrong" || e.body.code === "passkey_wrong")) setError(e);
      else if (e instanceof ApiError) onFail(e);
      else setError(e);
    } finally {
      setPin("");
      setBusy(false);
    }
  };
  return (
    <Modal title={`Confirm: ${a.title}`} onClose={onClose}>
      {!pinOK && !keyOK ? (
        <p data-testid="proof-none">
          {a.message} <Link to={YOUR_PIN}>Go to your PIN</Link>
        </p>
      ) : (
        <p className="hint">Confirm it is you. This is good for this only.</p>
      )}
      {pinOK && (
        <form
          className="pay-code"
          onSubmit={(e) => {
            e.preventDefault();
            void send(async () => ({ pin }));
          }}
        >
          <Field label="Your PIN" hint={(a.pinLimit !== undefined ? `Your PIN confirms up to ${naira(a.pinLimit)} now. ` : "") + "Taskiem never asks for your PIN in a message."}>
            <input
              type="password"
              inputMode="numeric"
              autoComplete="off"
              maxLength={PIN_DIGITS}
              value={pin}
              onChange={(e) => setPin(e.target.value.replace(/\D/g, ""))}
              data-testid="proof-pin"
            />
          </Field>
          <button type="submit" className="primary" disabled={busy || pin.length !== PIN_DIGITS} data-testid="proof-pin-go">
            Confirm with my PIN
          </button>
        </form>
      )}
      {keyOK && (
        <p>
          <button
            type="button"
            className={pinOK ? undefined : "primary"}
            disabled={busy}
            onClick={() => void send(async () => ({ passkey: await assert("/v1/me/wallet/step-up/options", { operation: a.operation }) }))}
            data-testid="proof-passkey"
          >
            {pinOK ? "Use my passkey instead" : "Confirm with my passkey"}
          </button>
        </p>
      )}
      <Refusal error={error} />
      <div className="toolbar">
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

// --- the parts both wallets share ---

/** The balance on pine, with the account number to add money to. */
export function WalletHero({
  label,
  tag,
  balance,
  balanceProblem,
  number,
  bank,
  name,
}: {
  label: string;
  tag?: string;
  balance: number | null | undefined;
  balanceProblem?: string;
  number?: string | null;
  bank?: string;
  name?: string;
}) {
  return (
    <section className="hero" aria-label={`${label}: ${balance != null ? naira(balance) : "not known"}`} data-testid="wallet-hero">
      <div className="hero-top">
        <span className="hero-label">{label}</span>
        {tag && <span className="hero-tag">{tag}</span>}
      </div>
      <div className="hero-amount" data-testid="wallet-balance">
        {balance != null ? naira(balance) : balance === undefined ? "…" : "—"}
      </div>
      {balance === null && <p className="hero-sub">{balanceProblem || "Your balance cannot be read just now."}</p>}
      <dl className="hero-foot">
        <div>
          <dt>Account number</dt>
          <dd data-testid="wallet-number">{number ? spaced(number) : "Not ready yet"}</dd>
        </div>
        <div>
          <dt>Bank</dt>
          <dd className="hero-foot-words">{bank || "—"}</dd>
        </div>
        {name && (
          <div className="wallet-name">
            <dt>Name</dt>
            <dd className="hero-foot-words">{name}</dd>
          </div>
        )}
      </dl>
    </section>
  );
}

/** Add money: the account number, its bank and name, to copy or share. */
export function AddMoney({ number, bank, name }: { number: string; bank?: string; name?: string }) {
  const words = `${name ? `${name}\n` : ""}${bank ? `${bank}\n` : ""}${number}`;
  const share = async () => {
    const nav = navigator as Navigator & { share?: (d: ShareData) => Promise<void> };
    try {
      if (nav.share) await nav.share({ title: "My account number", text: words });
      else {
        await navigator.clipboard?.writeText(words);
        toast("Your account details are copied.", "success");
      }
    } catch {
      // put away: nothing to say
    }
  };
  return (
    <section className="card" aria-labelledby="add-money-h" data-testid="add-money">
      <h2 id="add-money-h">Add money</h2>
      <p className="hint">Send money to this account from any bank app. It shows here as soon as it comes in.</p>
      <dl className="kv">
        <dt>Account number</dt>
        <dd>
          <strong>{spaced(number)}</strong>
        </dd>
        {bank && (
          <>
            <dt>Bank</dt>
            <dd>{bank}</dd>
          </>
        )}
        {name && (
          <>
            <dt>Name</dt>
            <dd>{name}</dd>
          </>
        )}
      </dl>
      <div className="toolbar">
        <button
          type="button"
          className="small"
          onClick={() => void navigator.clipboard?.writeText(number).then(() => toast("Account number copied.", "success"))}
          data-testid="add-money-copy"
        >
          <Icon name="copy" /> Copy the number
        </button>
        <button type="button" className="small" onClick={() => void share()} data-testid="add-money-share">
          <Icon name="share" /> Share
        </button>
      </div>
    </section>
  );
}

/** The statement: the dates, then a PDF to send or print, or a CSV. */
export function StatementCard({ channel = "" }: { channel?: string }) {
  const of = { ...TX_ALL, channel };
  const month = useMemo(() => periodFor("month"), []);
  const [p, setP] = useState<Period>(month);
  const problem = periodProblem(p);
  return (
    <section className="card" aria-labelledby="statement-h" data-testid="wallet-statement">
      <h2 id="statement-h">Statement</h2>
      <p className="hint">{channel ? "Every movement of the wallet" : "Every movement"} between two days: a PDF to send or print (a landlord, a visa), or a CSV for a spreadsheet.</p>
      <div className="row statement-days">
        <Field label="From">
          <input type="date" value={p.from} max={p.to || undefined} onChange={(e) => setP({ ...p, from: e.target.value })} data-testid="statement-from" />
        </Field>
        <Field label="To">
          <input type="date" value={p.to} min={p.from || undefined} onChange={(e) => setP({ ...p, to: e.target.value })} data-testid="statement-to" />
        </Field>
      </div>
      {problem ? (
        <p className="error-text" role="alert">
          {problem}
        </p>
      ) : (
        <>
          <p className="hint">{periodWords(p)}</p>
          <div className="toolbar">
            <a className="button primary" href={apiHref(txExportPath(of, p, "pdf"))} download={txExportName(p, "pdf")} data-testid="statement-pdf">
              PDF statement
            </a>
            <a className="button" href={apiHref(txExportPath(of, p, "csv"))} download={txExportName(p, "csv")} data-testid="statement-csv">
              CSV spreadsheet
            </a>
          </div>
        </>
      )}
    </section>
  );
}

/** Send, Withdraw, Bills: the page's actions under the hero. */
function WalletActions({ send, withdraw, onBills, onAdd, adding }: { send?: string; withdraw?: string; onBills?: (r: DOMRect) => void; onAdd?: () => void; adding?: boolean }) {
  return (
    <div className="toolbar wallet-actions" data-testid="wallet-actions">
      {onAdd && (
        <button type="button" className="primary" aria-expanded={adding} onClick={onAdd} data-testid="wallet-add">
          <Icon name="plus" /> Add money
        </button>
      )}
      {send && (
        <Link className={`button${onAdd ? "" : " primary"}`} to={send} data-testid="wallet-send">
          <Icon name="send" /> Send
        </Link>
      )}
      {withdraw && (
        <Link className="button" to={withdraw} data-testid="wallet-withdraw">
          <Icon name="money" /> Withdraw
        </Link>
      )}
      {onBills && (
        <button type="button" onClick={(e) => onBills(e.currentTarget.getBoundingClientRect())} data-testid="wallet-bills">
          <Icon name="phone" /> Airtime and bills
        </button>
      )}
    </div>
  );
}

// --- You: /you/wallet ---

const loadWallet = () => get<YouWalletView>("/v1/me/wallet");

/** /you/wallet: the person's own wallet, or opening it. */
export function YouWalletPage() {
  const w = useLoad(loadWallet, []);
  const [adding, setAdding] = useState(false);
  const [bills, setBills] = useState<DOMRect>();
  const v = w.data;
  const state = v ? walletState(v) : undefined;
  const wallet = v?.wallet;
  return (
    <>
      <PageHeader title="Wallet" />
      <ErrorBox error={w.error} />
      {!v && !w.error && <Skeleton rows={4} label="Loading your wallet…" />}
      {v && (state === "open_me" || state === "unavailable") && <OpenWallet v={v} onOpened={w.reload} />}
      {v && state === "finish" && <FinishWallet onDone={w.reload} />}
      {v && wallet && state !== "finish" && (
        <div className="run-desk late-cols you-wallet">
          <div>
          <WalletHero
            label="Your balance"
            tag={state === "on_hold" ? "On hold" : state === "closed" ? "Closed" : "Taskiem wallet"}
            balance={wallet.balance_kobo}
            balanceProblem={wallet.balance_problem}
            number={wallet.account_number}
            bank={wallet.bank_name}
            name={wallet.account_name}
          />
          {state === "on_hold" && (
            <div className="warning" role="status" data-testid="wallet-on-hold">
              Your wallet is on hold: nothing can be sent, withdrawn or bought from it for now. Money can still come in. Write to Taskiem's support to know why.
            </div>
          )}
          {state === "open" && wallet.payouts_held && <PayoutsHeld whose={wallet.payouts_held} />}
          {state === "closed" && (
            <div className="notice" role="status" data-testid="wallet-closed">
              Your wallet is closed: nothing can be sent, withdrawn or bought from it. Write to Taskiem's support about the money in it.
            </div>
          )}
          {state === "open" && (
            <WalletActions send="/you/pay" withdraw="/you/wallet/withdraw" onBills={setBills} onAdd={() => setAdding(!adding)} adding={adding} />
          )}
          {state === "open" && adding && wallet.account_number && <AddMoney number={wallet.account_number} bank={wallet.bank_name} name={wallet.account_name} />}
          {/* On hold or closed, the server keeps its movements and statement to itself (423, 409): not offered. */}
          {state === "open" && <RecentMovements seeAll="/you/wallet/transactions" />}
          </div>
          <div>
          <section className="card" aria-labelledby="wallet-settings-h" data-testid="wallet-settings">
            <h2 id="wallet-settings-h">Your wallet</h2>
            <div className="setting-line">
              <div className="grow">
                <strong>Its limits</strong>
                <div className="sub" data-testid="wallet-tier">
                  {tierWords(wallet)}
                </div>
              </div>
            </div>
            <div className="setting-line">
              <div className="grow">
                <strong>Your bank account</strong>
                <div className="sub" data-testid="wallet-bank">
                  {v.withdraw_to ? `${bankLine(v.withdraw_to)}${v.withdraw_to.checked ? "" : " (not checked by the bank yet)"}` : "Where Withdraw sends money. None yet."}
                </div>
              </div>
              <Link className="button" to="/you/settings/payout">
                {v.withdraw_to ? "Change" : "Add"}
                <span className="sr-only"> your bank account</span>
              </Link>
            </div>
            <div className="setting-line">
              <div className="grow">
                <strong>Daily limit</strong>
                <div className="sub" data-testid="wallet-limit">
                  {v.pay_limit_kobo != null ? `${naira(v.pay_limit_kobo)} a day, of your own` : "None of your own."}
                </div>
              </div>
              <Link className="button" to="/you/settings/limit">
                Change<span className="sr-only"> your daily limit</span>
              </Link>
            </div>
          </section>
          {state === "open" && <StatementCard />}
          </div>
        </div>
      )}
      {bills && <BillSheet rect={bills} onClose={() => setBills(undefined)} onPaid={w.reload} />}
    </>
  );
}

/** A page of the person's money (Send money, Transactions): before they
 * have a wallet, only the way to open one, never a form that ends refused. */
export function NeedsYouWallet({ title, what, children }: { title: string; what: string; children: ReactNode }) {
  const w = useLoad(loadWallet, []);
  if (!w.data && !w.error) return <Skeleton rows={4} label="Loading your wallet…" />;
  const state = w.data ? walletState(w.data) : undefined;
  if (state !== "open_me" && state !== "unavailable") return <>{children}</>;
  return (
    <>
      <PageHeader title={title} />
      <EmptyState
        icon="money"
        action={
          state === "open_me" && (
            <Link className="button primary" to="/you/wallet" data-testid="needs-wallet-open">
              Open my wallet
            </Link>
          )
        }
      >
        {state === "open_me" ? what : "Taskiem wallets are not available here yet."}
      </EmptyState>
    </>
  );
}

/** Before a wallet: what it is for, and opening it with the email and BVN. */
function OpenWallet({ v, onOpened }: { v: YouWalletView; onOpened: () => void }) {
  const [values, setValues] = useState<Record<string, string>>({});
  const [tried, setTried] = useState(false);
  const act = useAction();
  const problem = openProblem(v.asks, values);
  return (
    <section className="card" aria-labelledby="open-wallet-h" data-testid="wallet-open">
      <h2 id="open-wallet-h">Your own Taskiem wallet</h2>
      <p>
        A bank account number of your own: add money from any bank, send it to anyone, buy airtime, data, electricity and TV, and withdraw to your bank. Sending to
        another Taskiem wallet is free and at once.
      </p>
      <p className="hint">A new wallet moves up to ₦50,000 a payment and ₦50,000 a day to start with.</p>
      {!v.available ? (
        <p className="notice" role="status" data-testid="wallet-unavailable">
          Taskiem wallets are not available here yet.
        </p>
      ) : (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            setTried(true);
            if (problem) return;
            const body: Record<string, string> = {};
            for (const k of v.asks) body[k] = (values[k] ?? "").trim().replace(k === "bvn" ? /\s/g : /^$/, "");
            void act.run(async () => {
              await post("/v1/me/wallet", body);
              onOpened();
            }, "Your wallet is open.");
          }}
        >
          {v.asks.map((k) => {
            const f = OPEN_FIELDS[k] ?? { label: k, type: "text", max: 200 };
            return (
              <Field key={k} label={f.label} hint={v.why[k]}>
                <input
                  type={f.type}
                  inputMode={f.inputMode}
                  autoComplete={k === "email" ? "email" : "off"}
                  maxLength={f.max}
                  value={values[k] ?? ""}
                  onChange={(e) => setValues({ ...values, [k]: e.target.value })}
                  data-testid={`wallet-open-${k}`}
                />
              </Field>
            );
          })}
          {tried && problem && (
            <p className="error-text" role="alert">
              {problem}
            </p>
          )}
          <Refusal error={act.error} />
          <div className="toolbar">
            <button type="submit" className="primary" disabled={act.busy} data-testid="wallet-open-go">
              {act.busy ? "Opening…" : "Open my wallet"}
            </button>
          </div>
        </form>
      )}
    </section>
  );
}

/** A wallet open without its number yet: asked for again, with nothing typed. */
function FinishWallet({ onDone }: { onDone: () => void }) {
  const act = useAction();
  return (
    <section className="card" aria-labelledby="finish-h" data-testid="wallet-finish">
      <h2 id="finish-h">Your account number is not ready yet</h2>
      <p>Your wallet is open, but the bank has not given it its account number yet. Your email and BVN are not asked again.</p>
      <Refusal error={act.error} />
      <div className="toolbar">
        <button type="button" className="primary" disabled={act.busy} onClick={() => void act.run(async () => (await post("/v1/me/wallet"), onDone()), false)} data-testid="wallet-finish-again">
          {act.busy ? "Asking the bank…" : "Finish"}
        </button>
      </div>
    </section>
  );
}

// --- You: /you/wallet/withdraw ---

/** /you/wallet/withdraw: to Your bank account, confirmed with the PIN or a
 * passkey, then followed until it is sent, not sent, or not known. */
export function YouWithdrawPage() {
  const w = useLoad(loadWallet, []);
  const [amount, setAmount] = useState("");
  const [out, setOut] = useState<YouWithdrawal>();
  const [error, setError] = useState<unknown>();
  // Sent with the PIN or passkey and never answered: it may have gone.
  const [lost, setLost] = useState(false);
  const [busy, setBusy] = useState(false);
  const proof = useYouProof();
  const v = w.data;
  const to = v?.withdraw_to;
  const check = withdrawCheck(amount, v?.wallet?.balance_kobo);
  // Drawn again when the 24 hours after a change pass, so Withdraw turns on.
  const [, tick] = useState(0);
  const waitUntil = to?.withdraw_from && Date.parse(to.withdraw_from) > Date.now() ? to.withdraw_from : undefined;
  useEffect(() => {
    if (!waitUntil) return;
    const t = window.setTimeout(() => tick((n) => n + 1), Math.min(Date.parse(waitUntil) - Date.now() + 1000, 2 ** 31 - 1));
    return () => window.clearTimeout(t);
  }, [waitUntil]);
  // Followed every three seconds until it ends.
  useEffect(() => {
    if (!out || !stillGoing(out.state)) return;
    const t = window.setTimeout(() => {
      get<YouWithdrawal>(`/v1/me/wallet/withdrawals/${encodeURIComponent(out.run_id)}`).then(
        (r) => setOut((cur) => (cur?.run_id === r.run_id ? { ...cur, ...r } : cur)),
        () => setOut((cur) => (cur ? { ...cur } : cur)),
      );
    }, 3000);
    return () => window.clearTimeout(t);
  }, [out]);
  const send = async () => {
    const kobo = check.kobo;
    if (!kobo) return;
    setBusy(true);
    setError(undefined);
    // One key per withdrawal of this amount, kept (in this tab) until
    // Taskiem answers for it: Try again, or leaving mid-request and coming
    // back, sends the same one, so it is made once.
    const key = withdrawKey(kobo);
    let proved = false;
    try {
      const r = await proof.request("Withdraw", (p) => {
        proved = !!(p.pin || p.passkey);
        return postOnce<YouWithdrawal>("/v1/me/wallet/withdraw", key, { amount_kobo: kobo, ...p });
      });
      withdrawKeyDone(kobo);
      setOut({ ...r, state: r.state ?? "sending" });
    } catch (e) {
      if (!mayHaveReached(e)) withdrawKeyDone(kobo);
      // Lost before, and still not heard: still not known.
      setLost((was) => (was || proved) && payNotHeard(e));
      setError(e);
    } finally {
      setBusy(false);
    }
  };
  const st = out ? withdrawalState(out) : undefined;
  const state = v ? walletState(v) : undefined;
  return (
    <>
      <p className="crumbs">
        <Link to="/you/wallet" aria-label="Back to Wallet">
          Wallet
        </Link>
      </p>
      <PageHeader title="Withdraw" description="From your Taskiem wallet to your own bank account." />
      {proof.modal}
      <ErrorBox error={w.error} />
      {!v && !w.error && <Skeleton rows={3} label="Loading your wallet…" />}
      {v && state !== "open" && (
        <div className="notice" role="status" data-testid="withdraw-no-wallet">
          {state === "on_hold" ? "Your wallet is on hold: nothing can be withdrawn for now." : state === "closed" ? "Your wallet is closed." : "Open your wallet first."}{" "}
          <Link to="/you/wallet">Wallet</Link>
        </div>
      )}
      {v?.wallet?.payouts_held && state === "open" && <PayoutsHeld whose={v.wallet.payouts_held} />}
      {v && state === "open" && (!to || !to.checked) && (
        <section className="card" data-testid="withdraw-bank-first">
          <h2>{to ? "Check your bank account first" : "Add your bank account first"}</h2>
          <p>Withdrawals go only to your own bank account, in your name, named by the bank.</p>
          <Link className="button primary" to="/you/settings/payout">
            Your bank account
          </Link>
        </section>
      )}
      {v?.wallet && state === "open" && to?.checked && !out && (
        <section className="card" aria-labelledby="withdraw-h" data-testid="you-withdraw">
          <h2 id="withdraw-h">To your bank account</h2>
          <Items label="Your bank account">
            <Row icon="money" title={to.account_name} sub={<span className="sub">{`${to.bank} · ${spaced(to.account_number)}`}</span>} testid="withdraw-to">
              <Link className="button small" to="/you/settings/payout">
                Change<span className="sr-only"> your bank account</span>
              </Link>
            </Row>
          </Items>
          {waitUntil && (
            <p className="pay-warn warn" role="status" data-testid="withdraw-new-account">
              Your bank account changed: withdrawals reach it from {fmtTime(waitUntil)}.
            </p>
          )}
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void send();
            }}
          >
            <Field
              label="How much (₦)"
              hint={
                check.problem ||
                `Your wallet holds ${v.wallet.balance_kobo != null ? naira(v.wallet.balance_kobo) : "—"}. The bank's fee comes on top. ${v.wallet.limits?.words ?? ""}`
              }
            >
              <input
                value={amount}
                inputMode="decimal"
                autoComplete="off"
                onChange={(e) => {
                  // Another amount is another withdrawal, with its own key.
                  setAmount(e.target.value);
                  setError(undefined);
                  setLost(false);
                }}
                data-testid="withdraw-amount"
              />
            </Field>
            {/* Not known to have reached Taskiem, or Taskiem could not
                finish it: asked again with the same key, made once. */}
            {lost && error ? (
              <div className="pay-warn warn" role="alert" data-testid="withdraw-lost">
                {WITHDRAW_LOST}
                <div className="toolbar refusal-acts">
                  <Link className="button" to="/you/wallet">
                    Look at your wallet
                  </Link>
                  <button type="button" disabled={busy} onClick={() => void send()} data-testid="withdraw-again">
                    Try again
                  </button>
                </div>
              </div>
            ) : (
              <Refusal
                error={error}
                action={
                  mayHaveReached(error) ? (
                    <button type="button" disabled={busy} onClick={() => void send()} data-testid="withdraw-again">
                      Try again
                    </button>
                  ) : undefined
                }
              />
            )}
            <div className="toolbar">
              <button type="submit" className="primary" disabled={busy || (lost && !!error) || !check.kobo || !!check.problem || !!waitUntil} data-testid="withdraw-go">
                {busy ? "Withdrawing…" : check.kobo ? `Withdraw ${naira(check.kobo)}` : "Withdraw"}
              </button>
            </div>
          </form>
        </section>
      )}
      {out && st && (
        <section className="hero" aria-label={`Withdrawal: ${st.title}`} data-testid="withdraw-follow">
          <div className="hero-top">
            <span className="hero-label">Withdrawal</span>
            <span className="hero-tag" data-testid="withdraw-state">
              {st.title}
            </span>
          </div>
          <div className="hero-amount">{naira(out.amount_kobo)}</div>
          <p className="hero-sub" role="status">
            {st.words}
          </p>
          <dl className="hero-foot">
            <div>
              <dt>To</dt>
              <dd className="hero-foot-words">
                {out.to.bank} ••{out.to.account_number.slice(-4)}
              </dd>
            </div>
            {out.at && (
              <div>
                <dt>Asked</dt>
                <dd className="hero-foot-words">{fmtTime(out.at)}</dd>
              </div>
            )}
          </dl>
        </section>
      )}
      {out && !stillGoing(out.state) && (
        <div className="toolbar">
          <Link className="button primary" to="/you/wallet">
            Back to Wallet
          </Link>
          <button
            type="button"
            onClick={() => {
              setOut(undefined);
              setAmount("");
              w.reload();
            }}
            data-testid="withdraw-new"
          >
            Withdraw again
          </button>
        </div>
      )}
    </>
  );
}

// --- You: /you/settings/limit ---

interface PayLimit {
  daily_limit_kobo: number | null;
  spent_today_kobo: number;
}

/** /you/settings/limit: the person's own daily limit. Lowering needs
 * nothing; raising it or taking it away needs the PIN or a passkey. */
export function YouPayLimitPage() {
  const l = useLoad(() => get<PayLimit>("/v1/me/pay-limit"), []);
  const [typed, setTyped] = useState("");
  const [tried, setTried] = useState(false);
  const act = useAction();
  const proof = useYouProof();
  const check = limitCheck(typed);
  const save = (kobo: number | null) =>
    act.run(async () => {
      await proof.request(kobo === null ? "Take the limit away" : "Daily limit", (p) => put("/v1/me/pay-limit", { daily_limit_kobo: kobo, ...p }));
      setTyped("");
      setTried(false);
      l.reload();
    }, kobo === null ? "No daily limit now." : "Daily limit saved.");
  return (
    <>
      <p className="crumbs">
        <Link to="/you/settings" aria-label="Back to Settings">
          Settings
        </Link>
      </p>
      <PageHeader title="Daily limit" description="The most that may leave your wallet in a day, by your own hand: sending, bills and withdrawals together." />
      {proof.modal}
      <ErrorBox error={l.error} />
      {!l.data && !l.error && <Skeleton rows={2} label="Loading your limit…" />}
      {l.data && (
        <section className="card" data-testid="you-pay-limit">
          <dl className="kv">
            <dt>Your limit</dt>
            <dd data-testid="pay-limit-now">{l.data.daily_limit_kobo != null ? `${naira(l.data.daily_limit_kobo)} a day` : "None of your own"}</dd>
            <dt>Sent today</dt>
            <dd>{naira(l.data.spent_today_kobo)}</dd>
          </dl>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              setTried(true);
              if (check.kobo) void save(check.kobo);
            }}
          >
            <Field label="A new limit (₦ a day)" hint={tried && check.problem ? check.problem : "Lowering it needs nothing. Raising it needs your PIN or passkey."}>
              <input value={typed} inputMode="numeric" autoComplete="off" onChange={(e) => setTyped(e.target.value)} data-testid="pay-limit-new" />
            </Field>
            <Refusal error={act.error} />
            <div className="toolbar">
              <button type="submit" className="primary" disabled={act.busy} data-testid="pay-limit-save">
                Save
              </button>
              {l.data.daily_limit_kobo != null && (
                <button type="button" disabled={act.busy} onClick={() => void save(null)} data-testid="pay-limit-remove">
                  Take the limit away
                </button>
              )}
            </div>
          </form>
        </section>
      )}
    </>
  );
}

function PayoutsHeld({ whose }: { whose: "one" | "everyone" }) {
  return (
    <div className="warning" role="status" data-testid="payouts-held">
      {heldWords(whose)}
    </div>
  );
}

// --- a business: /money/wallet ---

/** /money/wallet: the business's Taskiem wallet (receive money with
 * Taskiem), on the same page as a person's. */
export function BusinessWalletPage() {
  const { me, can } = useAuth();
  const navigate = useNavigate();
  const r = useLoad(() => get<ReceiveMoney>("/v1/settings/receive-money"), []);
  const on = !!r.data?.on;
  const balance = useLoad(() => (on ? get<Balance>("/v1/receive-money/balance") : Promise.resolve(undefined)), [on]);
  // ?add=1: straight to the account number (a refund waiting for money).
  const [adding, setAdding] = useState(() => new URLSearchParams(window.location.search).get("add") === "1");
  const [bills, setBills] = useState<DOMRect>();
  const owner = !!me?.roles.includes("owner");
  const acct = r.data?.account;
  return (
    <>
      <PageHeader title="Wallet" description="The business's own Taskiem wallet: its balance, its account number, and money sent and withdrawn from it." />
      <MoneyTabs />
      <ErrorBox error={r.error} />
      {!r.data && !r.error && <Skeleton rows={4} label="Loading the wallet…" />}
      {r.data && !on && (
        <section className="card" data-testid="business-wallet-off">
          <h2>No Taskiem wallet yet</h2>
          <p>A wallet gives the business an account number of its own to be paid into, and pays people and bills from it.</p>
          {owner ? (
            <Link className="button primary" to="/settings/payments">
              Turn it on
            </Link>
          ) : (
            <p className="hint">An owner turns it on under Payments.</p>
          )}
        </section>
      )}
      {r.data && on && (
        <div className="wallet-desk">
          <div>
            <WalletHero
              label="Balance"
              tag={receiveHero(r.data).tag}
              balance={balance.data?.available_kobo ?? (balance.error ? null : undefined)}
              balanceProblem={balance.error ? "Not available just now." : undefined}
              number={acct?.account_number}
              bank={acct?.bank_name}
              name={acct?.account_name}
            />
            {r.data.payouts_held && <PayoutsHeld whose={r.data.payouts_held} />}
            <WalletActions send={can("money.pay") ? pageLink("/payments") : undefined} withdraw={can("run.start") ? "/settings/payments#withdraw" : undefined} onBills={can("money.pay") ? setBills : undefined} onAdd={acct ? () => setAdding(!adding) : undefined} adding={adding} />
            {adding && acct && <AddMoney number={acct.account_number} bank={acct.bank_name} name={acct.account_name} />}
            <RecentMovements seeAll="/money/transactions" channel={WALLET_CHANNEL} />
          </div>
          <div>
            <StatementCard channel={WALLET_CHANNEL} />
            <p className="hint">
              <button type="button" className="link" onClick={() => navigate("/settings/payments#withdraw")}>
                Where withdrawals go, and who approves them
              </button>
            </p>
          </div>
        </div>
      )}
      {bills && <BillSheet rect={bills} onClose={() => setBills(undefined)} onPaid={balance.reload} />}
    </>
  );
}
