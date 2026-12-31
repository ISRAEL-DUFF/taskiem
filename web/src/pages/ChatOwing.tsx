import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { Link } from "react-router-dom";
import { get, post, postOnce } from "../api";
import { naira } from "../lib/invoices";
import { pageLink } from "../lib/youMoney";
import {
  OWING_CHANGED,
  accountChannel,
  debtsWords,
  foldedLine,
  isFolded,
  lateWords,
  owedSub,
  isLate,
  owesLine,
  owesTone,
  owingChanged,
  partLine,
  pickedNames,
  rowLine,
  setFolded,
  type DebtPaidCard,
  type Debtor,
  type DebtorsCard,
  type DebtorsList,
  type PaymentPlan,
} from "../lib/owing";
import { toast } from "../toast";
import { Icon } from "../icons";
import { ErrorBox, PageHeader } from "../ui";
import { KitField, Sheet } from "../kit";
import { ChatAvatar } from "./ChatAvatar";
import { useConfirm, type Ask } from "./ConfirmSheet";
import { FormFrame } from "./FormFrame";

// Debtors in the web chat (docs/spec/app-finishing-touches.md, items 2
// and 3; the phone app's owing.dart draws the same): the customer picker
// of the debt forms, Someone paid with what the money pays, the Who owes
// you card, a customer's sheet, and the Payment recorded card.

const newKey = (what: string) => `${what}-${crypto.randomUUID()}`;

/** A customer as a row: their initials, name, what they owe. */
export function DebtorRow({ d, amount, onPick, to, current }: { d: Debtor; amount?: boolean; onPick?: () => void; /** Opens them beside the list (frame.tsx, Split). */ to?: string; current?: boolean }) {
  const line = amount ? rowLine(d) : owesLine(d);
  const inside = (
    <>
      <ChatAvatar name={d.name} />
      <span className="tk-owing-words">
        <span className="tk-owing-name">{d.name}</span>
        <span className={`tk-owing-line ${owesTone(d)}`}>{line}</span>
      </span>
      {amount && <span className="tk-owing-kobo">{naira(d.owed_kobo)}</span>}
    </>
  );
  return (
    <li>
      {to ? (
        <Link className="tk-owing-row split-row" to={to} aria-current={current ? "true" : undefined}>
          {inside}
        </Link>
      ) : onPick ? (
        <button type="button" className="tk-owing-row" onClick={onPick}>
          {inside}
        </button>
      ) : (
        <span className="tk-owing-row">{inside}</span>
      )}
    </li>
  );
}

/** The customer picked, in its soft box with Change. */
function Picked({ name, line, tone, onChange }: { name: string; line: string; tone?: string; onChange: () => void }) {
  return (
    <span className="tk-owing-picked" data-testid="owing-picked">
      <ChatAvatar name={name} />
      <span className="tk-owing-words">
        <span className="tk-owing-name">{name}</span>
        <span className={`tk-owing-line ${tone ?? ""}`}>{line}</span>
      </span>
      <button type="button" className="link" onClick={onChange}>
        Change
      </button>
    </span>
  );
}

/**
 * The customer picker: typing searches the customers, each with what they
 * owe; a name that is no one's exactly asks "Did you mean" before "+ New
 * customer" (with allowNew). It gives the form the customer's id, or the
 * new name typed.
 */
export function CustomerPick({
  value,
  onChange,
  allowNew = false,
  initial = "",
  onPicked,
}: {
  value: string;
  onChange: (v: string) => void;
  allowNew?: boolean;
  initial?: string;
  onPicked?: (d: Debtor | null) => void;
}) {
  const [typed, setTyped] = useState(initial);
  const [found, setFound] = useState<{ q: string; matches: Debtor[]; exact: boolean }>();
  const [picked, setPicked] = useState<Debtor>();
  const [fresh, setFresh] = useState<string>();
  useEffect(() => {
    const q = typed.trim();
    if (!q) return setFound(undefined);
    let live = true;
    const wait = setTimeout(() => {
      get<{ matches: Debtor[]; exact: boolean }>(`/v1/debtors/search?q=${encodeURIComponent(q)}`).then(
        (r) => live && setFound({ q, matches: r.matches ?? [], exact: r.exact }),
        () => undefined,
      );
    }, 250);
    return () => {
      live = false;
      clearTimeout(wait);
    };
  }, [typed]);
  const again = () => {
    setPicked(undefined);
    setFresh(undefined);
    onChange("");
    onPicked?.(null);
  };
  if (picked && value === picked.customer_id) return <Picked name={picked.name} line={owesLine(picked)} tone={owesTone(picked)} onChange={again} />;
  if (fresh && value === fresh) return <Picked name={fresh} line="New customer" onChange={again} />;
  const q = typed.trim();
  const searched = found && found.q === q;
  const didYouMean = allowNew && searched && !found.exact && found.matches.length > 0;
  return (
    <span className="tk-owing-pick">
      <input value={typed} onChange={(e) => setTyped(e.target.value)} placeholder="Type a name" autoComplete="off" data-testid="customer-pick" />
      {didYouMean && <span className="tk-owing-ask">No customer is called that. Did you mean</span>}
      {q && searched && (
        <ul className="tk-owing-rows" aria-label="Customers">
          {found.matches.slice(0, 6).map((d) => (
            <DebtorRow
              key={d.customer_id}
              d={d}
              onPick={() => {
                pickedNames.set(d.customer_id, d.name);
                setPicked(d);
                onChange(d.customer_id);
                onPicked?.(d);
              }}
            />
          ))}
          {allowNew && !found.exact && (
            <li>
              <button
                type="button"
                className="tk-owing-row tk-owing-new"
                onClick={() => {
                  setFresh(q);
                  onChange(q);
                  onPicked?.(null);
                }}
              >
                <span className="tk-owing-plus" aria-hidden="true">
                  +
                </span>
                <span className="tk-owing-name">{didYouMean ? `No, a new customer “${q}”` : `New customer “${q}”`}</span>
              </button>
            </li>
          )}
        </ul>
      )}
      {!allowNew && searched && found.matches.length === 0 && <span className="tk-owing-ask">No customer is called that.</span>}
    </span>
  );
}

/** What recording a payment answers (POST /v1/debtors/payments). */
export interface DebtPaid {
  entry_id: string;
  amount_kobo: number;
  name: string;
  credit_kobo: number;
}

/** Two customers made one: its id, to undo it. */
export interface Merged {
  id: string;
  from_name: string;
  into_name: string;
}

/** Undoes a payment recorded by hand, asked first; true once undone. */
export async function undoDebtPayment(entry: string, name: string, confirm: (a: Ask) => Promise<boolean>): Promise<boolean> {
  if (!(await confirm({ title: "Undo this payment?", body: `${name} will owe what it paid again. If a receipt was sent, it is voided and they are told.`, ok: "Undo", danger: true }))) return false;
  await post(`/v1/debtors/payments/${encodeURIComponent(entry)}/undo`);
  owingChanged();
  toast("Payment undone");
  return true;
}

/** "Merged Ada into Adaeze", with Undo. */
export function MergedLine({ merged, onUndone, onError }: { merged: Merged; onUndone: () => void; onError: (e: unknown) => void }) {
  return (
    <span className="tk-owing-merge" data-testid="merged">
      <span>
        Merged {merged.from_name} into {merged.into_name}.
      </span>
      <button type="button" className="link" onClick={() => post(`/v1/debtors/merges/${merged.id}/undo`).then(() => (onUndone(), owingChanged()), onError)}>
        Undo
      </button>
    </span>
  );
}

/** Someone paid: who, how much, how; what it pays (the ones chosen first,
 * else oldest first), what is left and what is kept as credit; Record. */
export function SomeonePaidSheet({
  who: given,
  name = "",
  amount = "",
  inChat = false,
  onClose,
  onDone,
  onPaid,
}: {
  who?: Debtor;
  name?: string;
  amount?: string;
  inChat?: boolean;
  onClose: () => void;
  onDone?: () => void;
  /** Outside a chat, where no card is kept: what was recorded, to undo there. */
  onPaid?: (r: DebtPaid) => void;
}) {
  const [who, setWho] = useState<Debtor | undefined>(given);
  const [picked, setPickedId] = useState("");
  const [typed, setTyped] = useState(amount);
  const [how, setHow] = useState<"cash" | "transfer">("cash");
  const [accounts, setAccounts] = useState<{ channel: string; name: string; reported?: boolean }[]>();
  const [channel, setChannel] = useState("");
  // Another account, named here (none known, or "Another account" chosen).
  const [named, setNamed] = useState("");
  const ANOTHER = "+another";
  const [plan, setPlan] = useState<PaymentPlan>();
  const [first, setFirst] = useState<string>("");
  const keys = useRef(new Map<string, string>());
  const kobo = Math.round(Number(typed.replace(/[₦,\s]/g, "")) * 100) || 0;
  useEffect(() => {
    if (!who || kobo <= 0) return setPlan(undefined);
    let live = true;
    const wait = setTimeout(() => {
      post<PaymentPlan>("/v1/debtors/payment-plan", { customer_id: who.customer_id, amount_kobo: kobo, first: first ? [first] : undefined }).then(
        (p) => live && setPlan(p),
        () => live && setPlan(undefined),
      );
    }, 300);
    return () => {
      live = false;
      clearTimeout(wait);
    };
  }, [who, kobo, first]);
  useEffect(() => {
    if (how !== "transfer" || accounts) return;
    get<{ accounts: { channel: string; name: string; reported?: boolean }[] }>("/v1/debtors/accounts").then(
      (r) => {
        setAccounts(r.accounts);
        const mine = r.accounts.filter((a) => !a.reported);
        if (mine.length === 1 && mine[0]) setChannel(mine[0].channel);
        // None known: the account is named here, as the chat asks.
        if (mine.length === 0) setChannel(ANOTHER);
      },
      () => setAccounts([]),
    );
  }, [how, accounts]);
  const mine = (accounts ?? []).filter((a) => !a.reported);
  const p = plan && who && plan.customer_id === who.customer_id && plan.amount_kobo === kobo ? plan : undefined;
  const into = channel === ANOTHER ? accountChannel(named) : channel || null;
  const badName = channel === ANOTHER && named.trim() !== "" && into === null;
  const ready = !!who && kobo > 0 && (how === "cash" || !!into);
  return (
    <Sheet title="Someone paid" onClose={onClose} testid="someone-paid">
      <FormFrame
        ready={ready}
        saveWords={kobo > 0 ? `Record ${naira(kobo)}` : "Record payment"}
        onCancel={onClose}
        save={async () => {
          if (!who) return null;
          const sig = `${who.customer_id}|${kobo}|${how}|${into ?? ""}|${first}`;
          const key = keys.current.get(sig) ?? newKey("paid");
          keys.current.set(sig, key);
          const r = await postOnce<DebtPaid>("/v1/debtors/payments", key, {
            customer_id: who.customer_id,
            amount_kobo: kobo,
            how,
            channel: how === "transfer" ? (into ?? undefined) : undefined,
            first: first ? [first] : undefined,
            in_chat: inChat || undefined,
          });
          owingChanged();
          if (!inChat) {
            toast(`Recorded ${naira(r.amount_kobo)} from ${r.name || who.name}${r.credit_kobo > 0 ? `. ${naira(r.credit_kobo)} is kept as their credit` : ""}`);
            onPaid?.({ ...r, name: r.name || who.name });
          }
          return null;
        }}
        onSaved={() => (onDone?.(), onClose())}
      >
        <KitField label="Who paid?">
          {who ? (
            <Picked name={who.name} line={owesLine(who)} tone={owesTone(who)} onChange={() => (setWho(undefined), setFirst(""))} />
          ) : (
            <CustomerPick value={picked} onChange={setPickedId} initial={name} onPicked={(d) => (setWho(d ?? undefined), setFirst(""))} />
          )}
        </KitField>
        <KitField label="How much?">
          <span className="tk-owing-money">
            <span aria-hidden="true">₦</span>
            <input value={typed} onChange={(e) => setTyped(e.target.value)} inputMode="decimal" autoComplete="off" data-testid="paid-amount" />
          </span>
        </KitField>
        <KitField label="How did they pay?">
          <span className="tk-chips tk-form-chips" role="group" aria-label="How did they pay?">
            {(["cash", "transfer"] as const).map((h) => (
              <button key={h} type="button" aria-pressed={how === h} onClick={() => setHow(h)}>
                {h === "cash" ? "Cash" : "Transfer"}
              </button>
            ))}
          </span>
        </KitField>
        {how === "transfer" && accounts && mine.length > 0 && (
          <KitField label="Into which account?">
            <select value={channel} onChange={(e) => setChannel(e.target.value)}>
              <option value="">Choose…</option>
              {mine.map((a) => (
                <option key={a.channel} value={a.channel}>
                  {a.name}
                </option>
              ))}
              <option value={ANOTHER}>Another account</option>
            </select>
          </KitField>
        )}
        {how === "transfer" && accounts && channel === ANOTHER && (
          <KitField
            label="What do you call that account?"
            hint="Its bank and a short name, like gtbank/shop"
            error={badName ? "Use letters and digits, and one / at most, like gtbank/shop" : undefined}
          >
            <input value={named} onChange={(e) => setNamed(e.target.value)} placeholder="gtbank/shop" autoComplete="off" data-testid="account-name" />
          </KitField>
        )}
        {p && p.parts.length === 0 && p.credit_kobo > 0 && (
          <p className="tk-owing-note" data-testid="all-credit">
            {who?.name} owes nothing. {naira(p.credit_kobo)} is kept as their credit, taken off their next invoice.
          </p>
        )}
        {p && p.parts.length > 0 && <p className="tk-owing-note">The customer may be sent a receipt.</p>}
        {p && p.parts.length > 0 && (
          <section className="tk-owing-pays" aria-label="It pays">
            <span className="tk-owing-pays-head">
              <b>{p.parts.length > 1 ? "It pays, oldest first" : "It pays"}</b>
              {p.parts.length + p.open.length > 1 && (
                <select aria-label="Pay first" value={first} onChange={(e) => setFirst(e.target.value)}>
                  <option value="">Oldest first</option>
                  {[...p.parts, ...p.open].map((x) => (
                    <option key={x.invoice_id} value={x.invoice_id}>
                      {x.number} first
                    </option>
                  ))}
                </select>
              )}
            </span>
            <ul className="tk-owing-rows">
              {p.parts.map((x) => (
                <li key={x.invoice_id} className="tk-owing-row">
                  <span className="tk-owing-words">
                    <span className="tk-owing-name">{x.description ? `${x.number} · ${x.description}` : x.number}</span>
                    <span className={`tk-owing-line ${isLate(x) ? "late" : ""}`}>{partLine(x)}</span>
                  </span>
                  <span className="tk-owing-kobo">
                    {naira(x.due_kobo)}
                    <span className="tk-owing-pays-part">{x.full ? "Paid in full" : `${naira(x.pays_kobo)} of it`}</span>
                  </span>
                </li>
              ))}
            </ul>
            {p.credit_kobo > 0 && (
              <p className="tk-owing-note">
                {naira(p.credit_kobo)} more than they owe. It is kept as credit for {who?.name}, taken off their next invoice.
              </p>
            )}
            <p className="tk-owing-left" data-testid="still-owing">
              {p.left_kobo > 0 ? `Still owing after this: ${naira(p.left_kobo)}` : `${who?.name} will owe nothing`}
            </p>
          </section>
        )}
      </FormFrame>
    </Sheet>
  );
}

/** Two customers made one, by the owner, asked which name to keep. */
function MergeSheet({ a, b, onClose }: { a: Debtor; b: Debtor; onClose: (merged?: { id: string; from_name: string; into_name: string }) => void }) {
  const [keep, setKeep] = useState(a.customer_id);
  return (
    <Sheet title="Keep which name?" onClose={() => onClose()} testid="merge-sheet">
      <FormFrame
        saveWords="Merge"
        onCancel={() => onClose()}
        save={async () => {
          const into = keep === a.customer_id ? a : b;
          const from = keep === a.customer_id ? b : a;
          const m = await post<{ id: string; from_name: string; into_name: string }>("/v1/debtors/merges", { from: from.customer_id, into: into.customer_id });
          owingChanged();
          onClose(m);
          return null;
        }}
        onSaved={() => undefined}
      >
        <p className="tk-owing-note">The other’s debts, payments and credit move to the one you keep. You can undo it.</p>
        <span className="tk-chips tk-form-chips tk-owing-keep" role="group" aria-label="Keep which name?">
          {[a, b].map((d) => (
            <button key={d.customer_id} type="button" aria-pressed={keep === d.customer_id} onClick={() => setKeep(d.customer_id)}>
              {d.name}
            </button>
          ))}
        </span>
      </FormFrame>
    </Sheet>
  );
}

/** Remind everyone who owes, asked first; says how it went. Shared by the
 * Debtors card and its page. */
export async function remindAllDebtors(count: number, confirm: (a: Ask) => Promise<boolean>, onError: (e: unknown) => void) {
  if (!(await confirm({ title: `Send to ${count} customers?`, body: "Each gets what they owe and a way to pay.", ok: "Send" }))) return;
  try {
    const r = await postOnce<{ sent: number; reminded: { why?: string }[] }>("/v1/debtors/remind", newKey("remind"), { all: true });
    const missed = r.reminded.length - r.sent;
    toast(r.sent === 0 ? `Nothing went${r.reminded.find((x) => x.why)?.why ? `: ${r.reminded.find((x) => x.why)?.why}` : ": no one could be reached"}` : missed > 0 ? `Sent to ${r.sent}; ${missed} could not be reached` : `Sent to ${r.sent}`, r.sent === 0 ? "error" : "success");
  } catch (e) {
    onError(e);
  }
}

/** The page of everyone who owes (WhoOwes.tsx). */
export const WHO_OWES_PATH = "/money/owed";

/** How many rows the card shows; the rest are on the page. */
const CARD_ROWS = 4;

/** The Debtors card: the total, four rows, late first then biggest,
 * See all on its own page; two who may be one, to merge; Remind all (asked
 * first) and Record payment. Read live. ✕ folds it into one line, kept
 * folded in this browser for the message it is in. */
export function DebtorsChatCard({ card, may, id }: { card: DebtorsCard; may: boolean; id?: string }) {
  const [list, setList] = useState<DebtorsList>();
  const [folded, fold] = useState(() => (id ? isFolded(id) : false));
  const [open, setOpen] = useState<Debtor>();
  const [paying, setPaying] = useState(false);
  const [merging, setMerging] = useState<{ a: Debtor; b: Debtor }>();
  const [merged, setMerged] = useState<{ id: string; from_name: string; into_name: string }>();
  const [error, setError] = useState<unknown>();
  const { confirm, node } = useConfirm();
  useEffect(() => {
    const load = () => get<DebtorsList>("/v1/debtors").then(setList, () => undefined);
    load();
    window.addEventListener(OWING_CHANGED, load);
    return () => window.removeEventListener(OWING_CHANGED, load);
  }, []);
  const debtors = list?.debtors ?? [];
  const total = list?.total_kobo ?? card.total_kobo;
  const count = list ? debtors.length : card.count;
  const late = debtors.filter((d) => isLate(d)).length;
  const merge = list?.can_merge ? list.merges[0] : undefined;
  const shown = debtors.slice(0, CARD_ROWS);
  const setFold = (v: boolean) => {
    fold(v);
    if (id) setFolded(id, v);
  };
  const close = (
    <button type="button" className="tk-owing-close" aria-label="Close Debtors" onClick={() => setFold(true)}>
      <Icon name="close" />
    </button>
  );
  if (folded)
    return (
      <p className="tk-diary-pill tk-owing-folded" data-testid="debtors-folded">
        <span className="tk-diary-words">{list && debtors.length === 0 ? "Debtors · nobody now" : foldedLine(total, count)}</span>
        <button type="button" className="link" onClick={() => setFold(false)}>
          Show<span className="sr-only"> Debtors</span>
        </button>
      </p>
    );
  if (list && debtors.length === 0)
    return (
      <article className="tk-chart tk-owing" aria-label="Debtors: nobody" data-testid="debtors-card">
        {close}
        <span className="tk-owing-kicker">Debtors</span>
        <p>Nobody owes you anything now.</p>
      </article>
    );
  return (
    <article className="tk-chart tk-owing" aria-label={`Debtors: ${naira(total)}`} data-testid="debtors-card">
      {close}
      <span className="tk-owing-kicker">Debtors</span>
      <b className="tk-chart-total">{naira(total)}</b>
      <span className="tk-owing-sub">{owedSub(count, late)}</span>
      <ul className="tk-owing-rows" aria-label="Debtors">
        {shown.map((d) => (
          <DebtorRow key={d.customer_id} d={d} amount onPick={() => setOpen(d)} />
        ))}
      </ul>
      {debtors.length > shown.length && (
        <Link className="tk-owing-all" to={WHO_OWES_PATH}>
          See all {debtors.length}
        </Link>
      )}
      {merge && !merged && (
        <span className="tk-owing-merge">
          <span>
            {merge.a.name} and {merge.b.name} may be the same customer.
          </span>
          <button type="button" className="link" onClick={() => setMerging({ a: merge.a, b: merge.b })}>
            Merge
          </button>
        </span>
      )}
      {merged && <MergedLine merged={merged} onUndone={() => setMerged(undefined)} onError={setError} />}
      <ErrorBox error={error} />
      {may && (
        <span className="tk-alert-acts">
          <button type="button" className="tk-alert-soft" disabled={debtors.length === 0} onClick={() => void remindAllDebtors(debtors.length, confirm, setError)}>
            Remind all
          </button>
          <button type="button" className="tk-alert-go" onClick={() => setPaying(true)}>
            Record payment
          </button>
        </span>
      )}
      {node}
      {open && createPortal(<CustomerOwingSheet d={open} may={may} owner={!!list?.can_merge} others={debtors} onClose={() => setOpen(undefined)} onMerged={setMerged} />, document.body)}
      {paying && createPortal(<SomeonePaidSheet inChat onClose={() => setPaying(false)} />, document.body)}
      {merging && createPortal(<MergeSheet a={merging.a} b={merging.b} onClose={(m) => (setMerging(undefined), m && setMerged(m))} />, document.body)}
    </article>
  );
}

/** One customer: what they owe, each debt, Record payment, Send a
 * reminder, Merge with another customer (the owner). */
export function CustomerOwingSheet({
  d,
  may,
  owner,
  others,
  onClose,
  onMerged,
  onPaid,
  inChat = true,
  beside,
}: {
  d: Debtor;
  may: boolean;
  owner: boolean;
  others: Debtor[];
  onClose: () => void;
  /** Opened from the chat's card: a payment recorded is kept there as a card. */
  inChat?: boolean;
  onMerged?: (m: Merged) => void;
  onPaid?: (r: DebtPaid) => void;
  /** In the page beside the list, not over it (WhoOwes.tsx). */
  beside?: boolean;
}) {
  const [debts, setDebts] = useState<PaymentPlan>();
  const [paying, setPaying] = useState(false);
  const [mergeWith, setMergeWith] = useState("");
  const [merging, setMerging] = useState<Debtor>();
  const [error, setError] = useState<unknown>();
  const { confirm, node } = useConfirm();
  useEffect(() => {
    if (d.owed_kobo <= 0) return;
    post<PaymentPlan>("/v1/debtors/payment-plan", { customer_id: d.customer_id, amount_kobo: d.owed_kobo }).then(setDebts, () => undefined);
  }, [d.customer_id, d.owed_kobo]);
  const remind = async () => {
    if (!(await confirm({ title: `Send ${d.name} a reminder?`, body: `They get what they owe, ${naira(d.owed_kobo)}, and a way to pay.`, ok: "Send" }))) return;
    try {
      const r = await postOnce<{ sent: number; reminded: { why?: string }[] }>("/v1/debtors/remind", newKey("remind"), { customer_id: d.customer_id });
      toast(r.sent > 0 ? `Reminder sent to ${d.name}` : (r.reminded[0]?.why ?? `Nothing went to ${d.name}`), r.sent > 0 ? "success" : "error");
    } catch (e) {
      setError(e);
    }
  };
  if (paying && !beside) return <SomeonePaidSheet who={d} inChat={inChat} onPaid={onPaid} onClose={onClose} />;
  if (merging && !beside) return <MergeSheet a={d} b={merging} onClose={(m) => (m && onMerged?.(m), onClose())} />;
  const contact = d.phone ?? d.email ?? "";
  const inside = (
      <div className="tk-owing-sheet">
        <span className="tk-owing-picked">
          <ChatAvatar name={d.name} />
          <span className="tk-owing-words">
            <b className="tk-owing-owes">{d.owed_kobo > 0 ? `Owes ${naira(d.owed_kobo)}` : "Owes nothing"}</b>
            <span className={`tk-owing-line ${owesTone(d)}`}>
              {[debtsWords(d.open), lateWords(d), contact, d.credit_kobo > 0 ? `${naira(d.credit_kobo)} credit` : ""].filter(Boolean).join(" · ")}
            </span>
          </span>
        </span>
        {debts && debts.parts.length > 0 && (
          <section aria-label="What they owe">
            <h3 className="tk-owing-pays-head">What they owe</h3>
            <ul className="tk-owing-rows">
              {debts.parts.map((x) => (
                <li key={x.invoice_id} className="tk-owing-row">
                  <span className="tk-owing-words">
                    <span className="tk-owing-name">{x.description || x.number}</span>
                    <span className={`tk-owing-line ${isLate(x) ? "late" : ""}`}>{[x.number, partLine(x)].filter(Boolean).join(" · ")}</span>
                  </span>
                  <span className="tk-owing-kobo">{naira(x.due_kobo)}</span>
                </li>
              ))}
            </ul>
          </section>
        )}
        <ErrorBox error={error} />
        {may && (
          <div className="tk-owing-acts">
            <button type="button" className="tk-cta" onClick={() => setPaying(true)}>
              Record payment
            </button>
            <button type="button" className="tk-btn soft" disabled={d.owed_kobo <= 0} onClick={() => void remind()}>
              Send a reminder
            </button>
            {owner && others.length > 1 && (
              <span className="tk-owing-merge-with">
                <select aria-label="Merge with another customer" value={mergeWith} onChange={(e) => setMergeWith(e.target.value)}>
                  <option value="">Merge with another customer…</option>
                  {others
                    .filter((x) => x.customer_id !== d.customer_id)
                    .map((x) => (
                      <option key={x.customer_id} value={x.customer_id}>
                        {x.name}
                      </option>
                    ))}
                </select>
                <button type="button" className="tk-btn soft" disabled={!mergeWith} onClick={() => setMerging(others.find((x) => x.customer_id === mergeWith))}>
                  Merge
                </button>
              </span>
            )}
          </div>
        )}
      </div>
  );
  if (beside)
    return (
      <div data-testid="customer-owing">
        <PageHeader title={d.name} />
        {inside}
        {node}
        {paying && createPortal(<SomeonePaidSheet who={d} inChat={inChat} onPaid={onPaid} onClose={() => setPaying(false)} />, document.body)}
        {merging &&
          createPortal(
            <MergeSheet
              a={d}
              b={merging}
              onClose={(m) => {
                setMerging(undefined);
                if (m) onMerged?.(m);
              }}
            />,
            document.body,
          )}
      </div>
    );
  return (
    <Sheet title={d.name} onClose={onClose} testid="customer-owing">
      {inside}
      {node}
    </Sheet>
  );
}

/** Payment recorded: the amount, from whom and how, each invoice it paid,
 * what is kept as credit, what they still owe; Undo and the receipt. */
export function DebtPaidChatCard({ card, may }: { card: DebtPaidCard; may: boolean }) {
  const [undoneHere, setUndone] = useState(false);
  const undone = undoneHere || card.undone === true;
  const [error, setError] = useState<unknown>();
  const { confirm, node } = useConfirm();
  const undo = async () => {
    try {
      if (await undoDebtPayment(card.entry_id, card.name, confirm)) setUndone(true);
    } catch (e) {
      setError(e);
    }
  };
  const paid = card.parts.find((p) => p.paid) ?? card.parts[0];
  return (
    <article className="tk-chart tk-owing" aria-label={`Payment recorded: ${naira(card.amount_kobo)} from ${card.name}`} data-testid="debt-paid-card">
      <span className={`tk-owing-kicker ${undone ? "late" : ""}`}>{undone ? "Payment undone" : "Payment recorded"}</span>
      <b className={`tk-chart-total ${undone ? "tk-owing-struck" : ""}`}>{naira(card.amount_kobo)}</b>
      <span className="tk-owing-sub">
        From {card.name} · {card.how === "transfer" ? "Transfer" : "Cash"}
      </span>
      <ul className="tk-owing-rows">
        {card.parts.map((p) => (
          <li key={p.invoice_id} className="tk-owing-row">
            <span className="tk-owing-words">
              <span className="tk-owing-name">{p.number}</span>
              <span className={`tk-owing-line ${p.paid ? "paid" : ""}`}>{p.paid ? "Paid" : "Part paid"}</span>
            </span>
            <span className="tk-owing-kobo">{naira(p.amount_kobo)}</span>
          </li>
        ))}
        {card.credit_kobo > 0 && (
          <li className="tk-owing-row">
            <span className="tk-owing-words">
              <span className="tk-owing-name">Kept as credit</span>
              <span className="tk-owing-line">Taken off {card.name}’s next invoice</span>
            </span>
            <span className="tk-owing-kobo">{naira(card.credit_kobo)}</span>
          </li>
        )}
      </ul>
      <p className="tk-owing-sub">
        {undone ? `${card.name} owes what it paid again.` : card.owed_kobo > 0 ? `${card.name} still owes ${naira(card.owed_kobo)}.` : `${card.name} owes nothing now.`}
      </p>
      <ErrorBox error={error} />
      {may && !undone && (
        <span className="tk-alert-acts">
          <button type="button" className="tk-alert-soft" onClick={() => void undo()}>
            Undo
          </button>
          {paid && (
            <Link className="tk-alert-go" to={pageLink(`/invoices/${encodeURIComponent(paid.invoice_id)}`)}>
              Receipt
            </Link>
          )}
        </span>
      )}
      {node}
    </article>
  );
}
