import { atClock, DUE_TIME_FIRST } from "../lib/due";
import { voiceAboutPath } from "../lib/voice";
import { Fragment, useCallback, useEffect, useState } from "react";
import { VoiceOrigin } from "./Voice";
import { byWords } from "../lib/orderpay";
import {
  Link,
  NavLink,
  useLocation,
  useNavigate,
  useParams,
  useSearchParams,
} from "react-router-dom";
import { ApiError, del, get, postOnce, put, post, whenOff } from "../api";
import { useAuth } from "../auth";
import { Split, useSplit } from "../frame";
import { DocThread } from "./Conversation";
import { SavedFill } from "./SavedFill";
import { personFill } from "../lib/saved";
import {
  EmptyState,
  ErrorBox,
  Field,
  Item,
  Items,
  Modal,
  PageHeader,
  Row,
  Skeleton,
  fmtTime,
  useAction,
  useLiveRefresh,
  useLoad,
} from "../ui";
import { Pill, useMediaQuery } from "../kit";
import { COLUMNS_FROM, DESK_FROM } from "../lib/frame";
import { InvoicePreview } from "./InvoicePreview";
import { useStepUp } from "../stepup";
import { useConfirm } from "./ConfirmSheet";
import { BankPicker } from "./PaySheet";
import { ConfirmClaimSheet, declineClaim } from "./ConfirmClaim";
import { claimHowWords, type PaymentClaim } from "../lib/claims";
import type { BankList } from "../lib/saved";
import {
  BANK_ACCOUNT_PATH,
  bankAccountForm,
  bankAccountLine,
  bankAccountProblem,
  bankAccountRequest,
  bankInUseWords,
  ownBankPaymentLine,
  ownBankReason,
  paidIntoOwnBank,
  type BankAccountForm,
  type BusinessBankAccount,
} from "../lib/invoicebank";
import { invoicePDF,
  CREDIT_CHOICES,
  CREDIT_TERMS_PATH,
  creditChoice,
  creditProblem,
  creditRequest,
  creditTermsWords,
  amendmentProblem,
  amendmentRequest,
  emptyAmendment,
  lineNote,
  removableLines,
  type AmendmentForm,
  FEE_CHOICES,
  INVOICE_FILTERS,
  INVOICE_LIMITS,
  SUGGESTIONS_PATH,
  UNMATCHED_PATH,
  unmatchedPayments,
  type UnmatchedMoney,
  amountWords,
  channelWords,
  entryMatchPath,
  groupSuggestions,
  kindWords,
  isOrder,
  matchChoices,
  matchRequest,
  matchedLine,
  OPEN_STATUSES,
  openInvoices,
  RECEIPT_NOTE,
  SEND_AGAIN_NOTE,
  readInvoices,
  pickerWords,
  rejectedLine,
  targetLabel,
  targetPath,
  type MatchChoice,
  type MoneyOpenOrder,
  scoreWords,
  suggestionPath,
  dateLabel,
  draftRequest,
  emptyItem,
  formFromInvoice,
  formTotal,
  paymentHowLine,
  paymentWhoLine,
  invoiceAccess,
  invoiceActions,
  invoiceCustomerLine,
  invoicePath,
  invoiceProblem,
  invoiceHero,
  invoiceStatus,
  itemTotal,
  naira,
  newInvoiceForm,
  newRequestKey,
  numberPreview,
  paymentRows,
  plainMessage,
  sentLines,
  settingsForm,
  settingsProblem,
  settingsRequest,
  voidProblem,
  type CustomerInvoice,
  type InvoiceForm,
  type InvoiceSent,
  type InvoiceSettings,
  type ItemInput,
  type MoneySuggestion,
  type SettingsForm,
  type WaitingPayment,
  creditWords,
  invoiceCustomerPath,
  leftWords,
  payerPath,
  payerWords,
  handProblem,
  handRequest,
  handRest,
  handRestWords,
  handRows,
  splitHint,
  splitLine,
  splitProblem,
  splitRequest,
  splitRowLabel,
  splitRows,
  splitTotal,
  type InvoiceCustomerView,
  type HandRow,
  type MoneySplit,
  type SplitRow,
  type AccountForm,
  type AccountIssuer,
  ISSUERS_PATH,
  accountProblem,
  accountRequest,
  accountWords,
  customerAccountsPath,
  issuerOf,
  issuerWords,
  creditDueLine,
  dueLong,
  newAccountForm,
  toKobo,
} from "../lib/invoices";
import type { LinksView } from "../lib/links";
import { isLate, owedSub, rowLine, type DebtorsList } from "../lib/owing";
import { isMasked, telLink } from "../lib/orders";
import type { Claim } from "../lib/schoolFamily";
import { ClaimsToMatch } from "./SchoolFamily";
import { heldMatchLine, receiptPDF, type Receipt } from "../lib/schoolPayments";
import { VoiceTextarea } from "../voiceType";
import {
  byOwed,
  explainPath,
  explainedLine,
  newRest,
  offeredSaleDone,
  offeredSaleLine,
  offeredSaleRequest,
  owedLine,
  salePath,
  restProblem,
  restRequest,
  refusedPlainly,
  type RestForm,
  type CountedTwice,
  type ToSendBack,
} from "../lib/moneyIn";
import { CountedTwiceCard, ExplainSheet, ReasonPicker, ToSendBackList, useReasons } from "./MoneyIn";
import { recognisedHead, recognisedLine, recognisedRequest } from "../lib/moneyRecognise";
import type { MoneyExplanation } from "../lib/moneyIn";

/** Runs a request and words the server's refusal as a sentence. */
async function plainly<T>(p: Promise<T>): Promise<T> {
  try {
    return await p;
  } catch (e) {
    if (e instanceof ApiError && (e.status === 400 || e.status === 409))
      e.message = plainMessage(e.message);
    throw e;
  }
}

function StatusPill({ status }: { status: string }) {
  const s = invoiceStatus(status);
  return <span className={`badge sf-status ${s.tone}`}>{s.label}</span>;
}

/** Invoices, To match (with the number of payments waiting), Settings. */
export function InvoiceTabs({ waiting }: { waiting?: number }) {
  // The pages that know the number pass it; the others ask (a refusal leaves the tab without one).
  const own = useLoad(
    () =>
      waiting === undefined
        ? get<{ suggestions: MoneySuggestion[] | null }>(SUGGESTIONS_PATH)
        : Promise.resolve(undefined),
    [waiting === undefined],
  );
  const n =
    waiting ?? (own.data ? groupSuggestions(own.data.suggestions).length : 0);
  return (
    <nav className="tabs" aria-label="Invoices">
      <NavLink to="/invoices" end>
        Invoices
      </NavLink>
      <NavLink to="/invoices/match">
        To match
        {n > 0 && (
          <span className="tab-count" data-testid="to-match-count">
            {n}
            <span className="sr-only">
              {" "}
              {n === 1 ? "payment waiting" : "payments waiting"}
            </span>
          </span>
        )}
      </NavLink>
      <NavLink to="/invoices/settings">Settings</NavLink>
    </nav>
  );
}

// --- matching money to invoices ---

/** Invoices > To match (GET /v1/money/suggestions): money received that may be for an invoice or a storefront order, one card per payment. */
export function InvoiceMatch() {
  const { can } = useAuth();
  const manage = invoiceAccess(can).manage;
  const list = useLoad(
    () => get<{ suggestions: MoneySuggestion[] | null }>(SUGGESTIONS_PATH),
    [],
  );
  const left = useLoad(
    () =>
      get<{
        payments: UnmatchedMoney[] | null;
        orders?: MoneyOpenOrder[] | null;
        claims?: Claim[] | null;
        to_send_back?: ToSendBack[] | null;
        counted_twice?: CountedTwice;
      }>(UNMATCHED_PATH),
    [],
  );
  useLiveRefresh(list.reload);
  useLiveRefresh(left.reload);
  // The invoices a payment can be matched to by hand: every open one, the
  // old ones too, and those written in the debt book.
  const invoices = useLoad(
    async () => ({
      invoices: manage
        ? (
            await Promise.all(
              OPEN_STATUSES.map((s) => readInvoices((path) => get(path), s, 2000)),
            )
          ).flatMap((r) => r.invoices)
        : [],
    }),
    [manage],
  );
  const [said, setSaid] = useState("");
  const waiting = list.data
    ? groupSuggestions(list.data.suggestions)
    : undefined;
  const unmatched = unmatchedPayments(left.data?.payments);
  const { owed, notExplained } = byOwed(unmatched);
  const sendBack = left.data?.to_send_back ?? [];
  const done = (line: string) => {
    setSaid(line);
    list.reload();
    left.reload();
    invoices.reload();
  };
  return (
    <>
      <PageHeader
        title="To match"
        description="Money that came in without the reference Taskiem gave, and the invoices or storefront orders it may be for. Match it, or say it is not that one."
      />
      <InvoiceTabs waiting={waiting?.length ?? 0} />
      <div role="status" data-testid="match-status">
        {said && <div className="notice">{said}</div>}
      </div>
      <CountedTwiceCard
        twice={left.data?.counted_twice}
        manage={manage}
        onDone={done}
      />
      <ErrorBox error={list.error} />
      {waiting === undefined && !list.error && (
        <Skeleton rows={3} label="Loading payments to match…" />
      )}
      {waiting &&
        waiting.length === 0 &&
        unmatched.length === 0 &&
        sendBack.length === 0 &&
        !left.data?.counted_twice &&
        (left.data?.claims ?? []).length === 0 && (
          <EmptyState icon="invoices">
            Nothing to match. Payments into the accounts Taskiem gave are
            matched to their invoice as they come in.
          </EmptyState>
        )}
      {manage && !!(waiting?.length || unmatched.length) && (
        <p className="hint" data-testid="receipt-note">
          {RECEIPT_NOTE}
        </p>
      )}
      {!!waiting?.length && (
        <div className="card-pairs">
          {waiting.map((p) => (
            <WaitingCard
              key={p.entry_id}
              payment={p}
              manage={manage}
              open={openInvoices(invoices.data?.invoices)}
              orders={left.data?.orders}
              onDone={done}
            />
          ))}
        </div>
      )}
      <ErrorBox error={left.error} />
      {owed.length > 0 && (
        <>
          <h2 data-testid="could-be-owed">Could be owed</h2>
          <p className="hint">
            Money that may be for an invoice or order: each says why. Match it,
            or say what it was if it was not for an invoice.
          </p>
          <div className="card-pairs">
            {owed.map((p) => (
              <WaitingCard
                key={p.entry_id}
                payment={p}
                manage={manage}
                open={openInvoices(invoices.data?.invoices)}
                orders={left.data?.orders}
                onDone={done}
              />
            ))}
          </div>
        </>
      )}
      {notExplained.length > 0 && (
        <>
          <h2 data-testid="not-explained">Not explained yet</h2>
          <p className="hint">
            Money that fits no invoice or order Taskiem knows of. It is not a
            leak. Say what it was, or match it by hand if you know the invoice
            or order.
          </p>
          <div className="card-pairs">
            {notExplained.map((p) => (
              <WaitingCard
                key={p.entry_id}
                payment={p}
                manage={manage}
                open={openInvoices(invoices.data?.invoices)}
                orders={left.data?.orders}
                onDone={done}
              />
            ))}
          </div>
        </>
      )}
      <ToSendBackList list={sendBack} manage={manage} onDone={done} />
      <ClaimsToMatch
        claims={left.data?.claims}
        manage={can("school.manage")}
        onChange={() => left.reload()}
      />
      {!manage && waiting && waiting.length > 0 && (
        <p className="hint">
          You can see these. Someone who manages invoices can match them.
        </p>
      )}
    </>
  );
}

function WaitingCard({
  payment: p,
  manage,
  open,
  orders,
  onDone,
}: {
  payment: WaitingPayment;
  manage: boolean;
  open: CustomerInvoice[];
  orders?: MoneyOpenOrder[] | null;
  onDone: (line: string) => void;
}) {
  const act = useAction();
  const { can } = useAuth();
  const [other, setOther] = useState("");
  const [otherTried, setOtherTried] = useState(false);
  const [explaining, setExplaining] = useState(false);
  // No on the recognised suggestion: nothing is sent; it is hidden for this view.
  const [notIt, setNotIt] = useState(false);
  const rec = notIt ? undefined : p.recognised;
  const offered = p.offered_sale;
  const title = `match-${p.entry_id}`;
  const choices: MatchChoice[] = matchChoices(open, orders, p.candidates);
  const words = pickerWords((orders ?? []).length > 0);
  const decide = (c: MoneySuggestion, action: "confirm" | "reject") =>
    void act.run(async () => {
      const r = await plainly(post<unknown>(suggestionPath(c.id, action)));
      const held = heldMatchLine(r);
      if (held) return onDone(held);
      const kind = isOrder(c) ? "order" : "invoice";
      onDone(
        action === "confirm"
          ? matchedLine(p.amount_kobo, c.number, kind, c.left_kobo ?? p.left_kobo, c.due_kobo)
          : rejectedLine(c.number, kind),
      );
    }, false);
  return (
    <section
      className="card match-card"
      aria-labelledby={`${title} ${title}-when ${title}-ref`}
      data-testid="waiting-payment"
    >
      <h2 id={title}>
        <span className="sf-price">{amountWords(p.amount_kobo, p.currency)}</span>{" "}
        <span className="hint">{kindWords(p.kind)}</span>
      </h2>
      {rec && (
        <div className="recognised" data-testid="recognised">
          <h3 id={`${title}-rec`}>{recognisedHead(rec)}</h3>
          <p>{recognisedLine(rec)}</p>
          {manage && (
            <div className="toolbar">
              <button
                type="button"
                className="primary"
                disabled={act.busy}
                aria-label={`Yes, ${rec.what_it_was}`}
                onClick={() =>
                  void act.run(async () => {
                    const x = await refusedPlainly(post<MoneyExplanation>(explainPath(p.entry_id), recognisedRequest(rec)));
                    onDone(explainedLine(x, p.left_kobo ?? p.amount_kobo));
                  }, false)
                }
              >
                Yes
              </button>
              <button type="button" disabled={act.busy} aria-label={`No, not ${rec.what_it_was}`} onClick={() => setNotIt(true)}>
                No
              </button>
            </div>
          )}
        </div>
      )}
      <dl className="kv">
        <dt>Received</dt>
        <dd id={`${title}-when`}>{fmtTime(p.received_at)}</dd>
        <dt>Where</dt>
        <dd>{channelWords(p.channel)}</dd>
        <dt>Reference</dt>
        <dd id={`${title}-ref`}>
          {p.reference || <span className="hint">None</span>}
        </dd>
      </dl>
      {p.held_reason && (
        <div className="notice" data-testid="held-reason">
          Held for you: {p.held_reason}. Nothing was counted towards an invoice.
        </div>
      )}
      {p.could_be_owed && (
        <p className="owed-why" data-testid="owed-why">
          {owedLine(p.owed_why)}
        </p>
      )}
      {leftWords(p) && (
        <p className="hint" data-testid="left-to-match">
          {leftWords(p)}
        </p>
      )}
      {offered && (
        <div className="offered-sale" data-testid="offered-sale">
          <h3>May be this sale</h3>
          <p>{offeredSaleLine(offered)}</p>
          {manage && can("table.edit") && (
            <div className="toolbar">
              <button
                type="button"
                className="primary"
                disabled={act.busy}
                aria-label={`This is it: sale ${offered.reference}`}
                onClick={() =>
                  void act.run(async () => {
                    await refusedPlainly(post(salePath(p.entry_id), offeredSaleRequest(offered)), "sale");
                    onDone(offeredSaleDone(offered));
                  }, false)
                }
              >
                This is it
              </button>
            </div>
          )}
        </div>
      )}
      {p.candidates.length > 0 && <h3>May be for</h3>}
      <ul className="match-candidates">
        {p.candidates.map((c) => {
          const w = scoreWords(c.score);
          return (
            <li key={c.id} data-testid="candidate">
              <div className="match-head">
                <Link to={targetPath(c)}>{targetLabel(c)}</Link>{" "}
                <span
                  className={`badge sf-status ${w.tone}`}
                  title={`Score ${c.score} of 100`}
                >
                  {w.label}
                </span>
                {isOrder(c) && (
                  <span className="hint">
                    {" "}
                    {naira(c.due_kobo ?? 0)} to pay
                    {c.customer ? ` · ${c.customer}` : ""}
                  </span>
                )}
              </div>
              {(c.reasons ?? []).length > 0 && (
                <ul
                  className="match-reasons"
                  aria-label={`Why ${targetLabel(c)}`}
                >
                  {(c.reasons ?? []).map((r) => (
                    <li key={r}>{r}</li>
                  ))}
                </ul>
              )}
              {manage && (
                <div className="toolbar">
                  <button
                    type="button"
                    className="primary"
                    disabled={act.busy}
                    onClick={() => decide(c, "confirm")}
                    aria-label={`Match to ${targetLabel(c)}`}
                  >
                    Match
                  </button>
                  <button
                    type="button"
                    disabled={act.busy}
                    onClick={() => decide(c, "reject")}
                    aria-label={`Not this one: ${targetLabel(c)}`}
                  >
                    Not this one
                  </button>
                </div>
              )}
              {manage && c.split && (c.split.parts ?? []).length > 0 && (
                <SplitForm
                  suggestion={c}
                  leftKobo={c.left_kobo ?? p.amount_kobo ?? 0}
                  onDone={onDone}
                />
              )}
            </li>
          );
        })}
      </ul>
      {manage && (
        <details className="match-other">
          <summary>{words.summary}</summary>
          {choices.length === 0 ? (
            <p className="hint">{words.none}</p>
          ) : (
            <>
              <form
                noValidate
                onSubmit={(e) => {
                  e.preventDefault();
                  setOtherTried(true);
                  if (!other) return;
                  const chosen = choices.find((x) => x.value === other);
                  void act.run(async () => {
                    const r = await plainly(
                      post<unknown>(
                        entryMatchPath(p.entry_id),
                        matchRequest(other),
                      ),
                    );
                    const held = heldMatchLine(r);
                    if (held) return onDone(held);
                    onDone(
                      matchedLine(
                        p.amount_kobo,
                        chosen?.number ?? other,
                        chosen?.kind,
                        p.left_kobo,
                        chosen?.due_kobo,
                      ),
                    );
                  }, false);
                }}
              >
                <div className="row match-other-row">
                  <Field label={words.label} hint={words.hint}>
                    <select
                      value={other}
                      onChange={(e) => setOther(e.target.value)}
                    >
                      <option value="">{words.empty}</option>
                      {choices.map((x) => (
                        <option key={x.value} value={x.value}>
                          {x.label}
                        </option>
                      ))}
                    </select>
                  </Field>
                  <button type="submit" disabled={act.busy}>
                    {words.submit}
                  </button>
                </div>
                {otherTried && !other && (
                  <div className="error" role="alert">
                    {words.missing}
                  </div>
                )}
              </form>
              <HandSplit
                payment={p}
                choices={matchChoices(open, orders, [])}
                onDone={onDone}
              />
            </>
          )}
        </details>
      )}
      {manage && (
        <div className="toolbar match-explain">
          <button
            type="button"
            onClick={() => setExplaining(true)}
            aria-label={`Not for an invoice: ${amountWords(p.left_kobo ?? p.amount_kobo, p.currency)}, ${fmtTime(p.received_at)}`}
          >
            Not for an invoice…
          </button>
        </div>
      )}
      {explaining && (
        <ExplainSheet
          payment={p}
          onClose={() => setExplaining(false)}
          onDone={(x) => {
            setExplaining(false);
            onDone(explainedLine(x, p.left_kobo ?? p.amount_kobo));
          }}
        />
      )}
      <ErrorBox error={act.error} />
    </section>
  );
}

/** Split a payment by hand: pick invoices and orders, give each its part; the rest waits to be matched. */
function HandSplit({
  payment: p,
  choices,
  onDone,
}: {
  payment: WaitingPayment;
  choices: MatchChoice[];
  onDone: (line: string) => void;
}) {
  const act = useAction();
  const [rows, setRows] = useState<HandRow[]>(() => handRows(choices));
  const [tried, setTried] = useState(false);
  const [restForm, setRestForm] = useState<RestForm>(newRest);
  const leftKobo = p.left_kobo ?? p.amount_kobo ?? 0;
  const rest = handRest(rows, leftKobo);
  const problem = handProblem(rows, leftKobo) || restProblem(restForm, rest);
  const id = `hand-${p.entry_id}`;
  const set = (i: number, patch: Partial<HandRow>) =>
    setRows(rows.map((x, j) => (j === i ? { ...x, ...patch } : x)));
  return (
    <details className="match-split" data-testid="hand-split">
      <summary>Split by hand across several…</summary>
      <p className="hint">
        Tick each invoice or order this payment is for and give it its part. The
        parts can add up to at most what is left of the payment; what they leave
        waits here to be matched. Each part is a match of its own, and can be
        undone on its own.
      </p>
      <form
        noValidate
        aria-labelledby={id}
        onSubmit={(e) => {
          e.preventDefault();
          setTried(true);
          if (problem) return;
          void act.run(async () => {
            const r = await refusedPlainly(
              plainly(
                post<MoneySplit>(entryMatchPath(p.entry_id), {
                  ...handRequest(rows),
                  ...restRequest(restForm),
                }),
              ),
            );
            // The rest waits: a form with these parts still in it reads as if they had not gone.
            setRows((was) => was.map((x) => ({ ...x, picked: false, amount: "" })));
            setRestForm(newRest());
            setTried(false);
            onDone(heldMatchLine(r) ?? splitLine(r));
          }, false);
        }}
      >
        <h3 id={id} className="sr-only">
          Split by hand
        </h3>
        {rows.map((r, i) => (
          <div key={r.value} className="row match-other-row">
            <label className="row">
              <input
                type="checkbox"
                checked={r.picked}
                onChange={(e) => set(i, { picked: e.target.checked })}
              />
              <span>{r.label}</span>
            </label>
            {r.picked && (
              <Field
                label={`Part for ${r.kind === "order" ? `order ${r.number}` : r.number}`}
              >
                <input
                  inputMode="decimal"
                  value={r.amount}
                  onChange={(e) => set(i, { amount: e.target.value })}
                  aria-describedby={`${id}-rest`}
                />
              </Field>
            )}
          </div>
        ))}
        <p className="hint" id={`${id}-rest`} data-testid="hand-rest">
          {restForm.on && rest > 0
            ? `${naira(rest)} not for an invoice.`
            : handRestWords(rest)}
        </p>
        {!p.currency && (
          <RestRow
            rest={rest}
            value={restForm}
            onChange={setRestForm}
          />
        )}
        {tried && problem && (
          <div className="error" role="alert">
            {problem}
          </div>
        )}
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy}>
            Match these parts
          </button>
        </div>
      </form>
      <ErrorBox error={act.error} />
    </details>
  );
}

/** A split's last row: the rest is not for an invoice, with a reason. */
function RestRow({
  rest,
  value,
  onChange,
}: {
  rest: number;
  value: RestForm;
  onChange: (r: RestForm) => void;
}) {
  const reasons = useReasons();
  return (
    <div className="split-rest" data-testid="split-rest-row">
      <label className="row">
        <input
          type="checkbox"
          checked={value.on}
          onChange={(e) => onChange({ ...value, on: e.target.checked })}
        />
        <span>
          The rest is not for an invoice
          {rest > 0 ? ` (${naira(rest)})` : ""}
        </span>
      </label>
      {value.on && (
        <ReasonPicker
          reasons={reasons.data}
          form={value.form}
          legend="What was the rest?"
          onChange={(form) => onChange({ ...value, form })}
        />
      )}
    </div>
  );
}

/** Split a payment across the customer's open invoices as offered (the suggested one first, then oldest first; siblings' where the school shares family credit), amounts editable. */
function SplitForm({
  suggestion: c,
  leftKobo,
  onDone,
}: {
  suggestion: MoneySuggestion;
  leftKobo: number;
  onDone: (line: string) => void;
}) {
  const act = useAction();
  const [rows, setRows] = useState<SplitRow[]>(() => splitRows(c.split));
  const [creditRest, setCreditRest] = useState(true);
  const [tried, setTried] = useState(false);
  const problem = splitProblem(rows, leftKobo);
  const total = splitTotal(rows);
  const rest = Number.isNaN(total) ? 0 : Math.max(leftKobo - total, 0);
  const id = `split-${c.id}`;
  return (
    <details className="match-split" data-testid="split">
      <summary>Split across the customer's invoices…</summary>
      <p className="hint">
        {splitHint(c.split, c.number)} Each part is a match of its own, and can
        be undone on its own.
      </p>
      <form
        noValidate
        aria-labelledby={id}
        onSubmit={(e) => {
          e.preventDefault();
          setTried(true);
          if (problem) return;
          void act.run(async () => {
            const r = await plainly(
              post<MoneySplit>(
                suggestionPath(c.id, "confirm"),
                splitRequest(rows, creditRest && rest > 0),
              ),
            );
            onDone(heldMatchLine(r) ?? splitLine(r));
          }, false);
        }}
      >
        <h4 id={id} className="sr-only">
          Split for {c.number}
        </h4>
        {rows.map((r, i) => (
          <Field key={r.invoice} label={splitRowLabel(r)}>
            <input
              inputMode="decimal"
              value={r.amount}
              onChange={(e) =>
                setRows(
                  rows.map((x, j) =>
                    j === i ? { ...x, amount: e.target.value } : x,
                  ),
                )
              }
              aria-describedby={`${id}-rest`}
            />
          </Field>
        ))}
        <p className="hint" id={`${id}-rest`} data-testid="split-rest">
          {rest > 0
            ? `${naira(rest)} not counted towards these invoices.`
            : "All of the payment counts towards these invoices."}
        </p>
        {rest > 0 && (
          <label className="row">
            <input
              type="checkbox"
              checked={creditRest}
              onChange={(e) => setCreditRest(e.target.checked)}
            />
            <span>
              Keep the rest as the customer's credit, for their next invoice
              (otherwise it waits here to be matched)
            </span>
          </label>
        )}
        {tried && problem && (
          <div className="error" role="alert">
            {problem}
          </div>
        )}
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy}>
            Match in parts
          </button>
        </div>
      </form>
      <ErrorBox error={act.error} />
    </details>
  );
}

/** The invoice's customer in matching: their credit, permanent account numbers and remembered payers (GET /v1/invoices/{id}/customer). */
function CustomerMatching({
  invoice,
  manage,
}: {
  invoice: CustomerInvoice;
  manage: boolean;
}) {
  const view = useLoad(
    () => get<InvoiceCustomerView>(invoiceCustomerPath(invoice.id)),
    [invoice.id, invoice.paid_kobo, invoice.status],
  );
  const forget = useAction();
  const { confirm, node: asking } = useConfirm();
  const v = view.data;
  return (
    <section
      className="card"
      aria-labelledby="inv-customer-money"
      data-testid="customer-money"
    >
      <h2 id="inv-customer-money">The customer's money</h2>
      <ErrorBox error={view.error} />
      {!v && !view.error && (
        <Skeleton rows={2} label="Loading the customer's credit…" />
      )}
      {v && (
        <>
          {(v.open ?? []).length > 0 && (
            <>
              <h3>What they owe</h3>
              <p className="hint" data-testid="customer-owed">
                {naira(v.owed_kobo ?? 0)} in all, on {(v.open ?? []).length} {(v.open ?? []).length === 1 ? "bill" : "bills"}. Their money pays the oldest first.
              </p>
              <Items label="The customer's open bills">
                {(v.open ?? []).map((o) => (
                  <Item
                    key={o.id}
                    testid="statement-line"
                    to={`/invoices/${encodeURIComponent(o.number)}`}
                    icon="invoices"
                    tone={o.status === "overdue" ? "danger" : undefined}
                    title={o.kind === "credit" ? `${o.number} · notebook debt` : o.number}
                    side={naira(o.due_kobo)}
                    sub={o.due_on ? `due ${dateLabel(o.due_on)}${atClock(o.due_time)}` : "no due date"}
                    sideSub={<StatusPill status={o.status} />}
                  />
                ))}
              </Items>
            </>
          )}
          <dl className="kv">
            <dt>Credit</dt>
            <dd data-testid="customer-credit">{creditWords(v.credit_kobo)}</dd>
            <dt>Account numbers</dt>
            <dd>
              {(v.accounts ?? []).length === 0 ? (
                <span className="hint">
                  None. Money into an account number of the customer's own is
                  matched to their oldest open invoice first.
                </span>
              ) : (
                <ul
                  className="plain-list"
                  aria-label="The customer's account numbers"
                >
                  {(v.accounts ?? []).map((a) => (
                    <li key={a.id} data-testid="customer-account">
                      {accountWords(a)}
                    </li>
                  ))}
                </ul>
              )}
              {manage && <GiveAccount invoice={invoice} onDone={view.reload} />}
            </dd>
          </dl>
          <h3>Payers remembered</h3>
          {(v.payers ?? []).length === 0 ? (
            <p className="hint">
              None yet. When someone pays for this customer and you match it,
              Taskiem remembers the payer and suggests this customer first next
              time.
            </p>
          ) : (
            <ul
              className="plain-list"
              aria-label="Payers remembered for this customer"
            >
              {(v.payers ?? []).map((p) => (
                <li key={p.id} data-testid="payer">
                  {payerWords(p)}{" "}
                  {manage && (
                    <button
                      type="button"
                      disabled={forget.busy}
                      aria-label={`Forget this payer: ${p.payer}`}
                      onClick={async () => {
                        if (
                          !(await confirm({
                            title: `Forget ${p.payer}?`,
                            body: "Taskiem will not suggest this customer first when they pay again. It learns them again the next time you match their money.",
                            ok: "Forget",
                            danger: true,
                          }))
                        )
                          return;
                        void forget.run(async () => {
                          await plainly(del(payerPath(p.id)));
                          view.reload();
                        }, "Payer forgotten");
                      }}
                    >
                      Forget this payer
                    </button>
                  )}
                </li>
              ))}
            </ul>
          )}
          <ErrorBox error={forget.error} />
        </>
      )}
      {asking}
    </section>
  );
}

/**
 * "Give this customer an account number": issued on a connection that can
 * (the business's issuers, with what each needs), or one the business
 * already has for them, typed in. The customer is the invoice's, so no
 * details are typed again; the account and its reference show on the
 * panel once registered (docs/matching.md "Customers' own account numbers").
 */
function GiveAccount({
  invoice,
  onDone,
}: {
  invoice: CustomerInvoice;
  onDone: () => void;
}) {
  const [open, setOpen] = useState(false);
  const issuers = useLoad(
    () =>
      open
        ? get<{ issuers: AccountIssuer[] }>(ISSUERS_PATH)
        : Promise.resolve(undefined),
    [open],
  );
  const [form, setForm] = useState<AccountForm>();
  const [tried, setTried] = useState(false);
  const act = useAction();
  const list = issuers.data?.issuers ?? [];
  const f = form ?? newAccountForm(list);
  const set = (patch: Partial<AccountForm>) => setForm({ ...f, ...patch });
  const problem = accountProblem(f, list);
  const issuer = issuerOf(f, list);
  if (!open) {
    return (
      <p>
        <button type="button" className="small" onClick={() => setOpen(true)}>
          Give this customer an account number
        </button>
      </p>
    );
  }
  return (
    <form
      className="stack"
      aria-label="Give this customer an account number"
      onSubmit={(e) => {
        e.preventDefault();
        setTried(true);
        if (problem) return;
        void act.run(async () => {
          await plainly(
            post(customerAccountsPath(invoice.id), accountRequest(f)),
          );
          setOpen(false);
          setForm(undefined);
          setTried(false);
          onDone();
        }, "Account number registered");
      }}
    >
      {!issuers.data && !issuers.error && (
        <Skeleton
          rows={1}
          label="Looking for connections that can issue account numbers…"
        />
      )}
      {issuers.data && (
        <>
          {list.length === 0 && (
            <p className="hint">
              None of your connections can issue account numbers; enter one your
              payments provider gave you for this customer. To have them issued
              for you, turn on receiving money in{" "}
              <Link to="/settings/payments">Settings › Payments</Link>, or connect
              a payments account in <Link to="/connections">Connections</Link>.
            </p>
          )}
          {list.length > 0 && (
            <Field label="Where from">
              <select
                aria-label="Where from"
                value={f.by_hand ? "by_hand" : f.connection}
                onChange={(e) =>
                  set(
                    e.target.value === "by_hand"
                      ? { by_hand: true, connection: "" }
                      : { by_hand: false, connection: e.target.value },
                  )
                }
              >
                {list.map((i) => (
                  <option key={i.connection} value={i.connection}>
                    Issue one with {i.rail} ({i.connection})
                  </option>
                ))}
                <option value="by_hand">Enter one by hand</option>
              </select>
            </Field>
          )}
          {issuer && <p className="hint">{issuerWords(issuer)}</p>}
          {issuer?.needs_account && (
            <Field label="Wallet the number pays into">
              <input
                value={f.account}
                onChange={(e) => set({ account: e.target.value })}
              />
            </Field>
          )}
          {issuer?.needs_bvn && (
            <>
              <Field
                label="The customer's BVN"
                hint="11 digits; sent to the provider, never kept."
              >
                <input
                  inputMode="numeric"
                  autoComplete="off"
                  value={f.bvn}
                  onChange={(e) => set({ bvn: e.target.value })}
                />
              </Field>
              <Field label="Or their NIN">
                <input
                  inputMode="numeric"
                  autoComplete="off"
                  value={f.nin}
                  onChange={(e) => set({ nin: e.target.value })}
                />
              </Field>
            </>
          )}
          {f.by_hand && (
            <>
              <Field
                label="Connection"
                hint="The connection the account is on, as the money log names it: paystack/main."
              >
                <input
                  value={f.connection}
                  onChange={(e) => set({ connection: e.target.value })}
                  placeholder="paystack/main"
                />
              </Field>
              <Field label="Account number">
                <input
                  inputMode="numeric"
                  value={f.account_number}
                  onChange={(e) => set({ account_number: e.target.value })}
                />
              </Field>
              <Field
                label="Reference"
                hint="The provider's reference for the account, which its payments carry."
              >
                <input
                  value={f.reference}
                  onChange={(e) => set({ reference: e.target.value })}
                />
              </Field>
              <Field label="Bank">
                <input
                  value={f.bank_name}
                  onChange={(e) => set({ bank_name: e.target.value })}
                />
              </Field>
            </>
          )}
          {tried && problem && (
            <p className="notice" role="alert">
              {problem}
            </p>
          )}
          <div className="toolbar">
            <button type="submit" className="primary small" disabled={act.busy}>
              {act.busy
                ? "Registering…"
                : f.by_hand
                  ? "Register this account"
                  : "Issue the account number"}
            </button>
            <button
              type="button"
              className="small"
              onClick={() => (
                setOpen(false),
                setForm(undefined),
                setTried(false)
              )}
            >
              Cancel
            </button>
          </div>
        </>
      )}
      <ErrorBox error={act.error ?? issuers.error} />
    </form>
  );
}

// --- the list ---

/** /invoices and /invoices/:id: the list, and one of them; on a wide window
 * the one beside the list, and who owes while none is open. */
export function InvoicesPage() {
  const { id } = useParams();
  const { search } = useLocation();
  const split = useSplit();
  // A press on the open one shows on its row at once.
  const [changed, setChanged] = useState(0);
  const onChanged = useCallback(() => setChanged((n) => n + 1), []);
  // What is still owed on all of them: the list is a page of the newest, so
  // its own rows cannot say it. Without the permission it is left out.
  const owed = useLoad(
    () => (id && !split ? Promise.resolve(undefined) : get<DebtorsList>("/v1/debtors").catch(() => undefined)),
    [id && !split],
  );
  useEffect(() => {
    if (changed) owed.reload();
  }, [changed, owed.reload]);
  if (!split) return id ? <InvoicePage /> : <Invoices owed={owed.data} onReload={owed.reload} />;
  return (
    <Split
      list={<Invoices owed={owed.data} onReload={owed.reload} openId={id} changed={changed} beside />}
      open={id && <InvoicePage key={id} onChanged={onChanged} />}
      rest={!!owed.data?.debtors.length && <WhoOwes list={owed.data} />}
      label="The open invoice"
      closed={`/invoices${search}`}
    />
  );
}

/** Beside the list while no invoice is open: who owes, the latest first. */
function WhoOwes({ list }: { list: DebtorsList }) {
  return (
    <section aria-labelledby="who-owes-h" data-testid="invoices-who-owes">
      <div className="panel-head">
        <h2 id="who-owes-h">Who owes you</h2>
        <Link to="/money/owed">See all</Link>
      </div>
      <Items label="Who owes you">
        {list.debtors.slice(0, 8).map((d) => (
          <Item
            key={d.customer_id}
            to={`/money/owed?customer=${encodeURIComponent(d.customer_id)}`}
            icon="members"
            face={d.name}
            title={d.name}
            side={naira(d.owed_kobo)}
            sub={rowLine(d)}
            className={isLate(d) ? "is-late" : undefined}
          />
        ))}
      </Items>
    </section>
  );
}

/** One press away on a computer; the rest are under "Other". */
const QUICK_FILTERS = INVOICE_FILTERS.filter((f) =>
  ["", "draft", "sent", "overdue", "paid"].includes(f.value),
);

/** Invoices shown at first, and added by Show more. */
const LIST_PAGE = 50;

/** The business's invoices (GET /v1/invoices), newest first, customers masked. */
function Invoices({
  owed,
  onReload,
  openId,
  changed = 0,
  beside,
}: {
  owed: DebtorsList | undefined;
  onReload: () => void;
  openId?: string;
  changed?: number;
  beside?: boolean;
}) {
  const { can } = useAuth();
  const desk = useMediaQuery(DESK_FROM);
  const [params, setParams] = useSearchParams();
  const status = params.get("status") ?? "";
  // How many are asked for: Show more asks for more.
  const [want, setWant] = useState(LIST_PAGE);
  const list = useLoad(
    () => readInvoices((path) => get(path), status, want),
    [status, want],
  );
  const reload = () => (list.reload(), onReload());
  useLiveRefresh(reload);
  useEffect(() => {
    if (changed) list.reload();
  }, [changed, list.reload]);
  // Beside the open one the list keeps what it shows.
  const kept = beside && status ? `?${params}` : "";
  const choose = (v: string) => {
    setWant(LIST_PAGE);
    setParams(v ? { status: v } : {}, { replace: true });
  };
  const invoices = list.data?.invoices;
  const newButton = invoiceAccess(can).manage ? (
    <Link className="button primary" to="/invoices/new">
      New invoice
    </Link>
  ) : undefined;
  return (
    <>
      <PageHeader
        title="Invoices"
        description="What you ask your customers to pay, newest first. Each one is marked paid only by the payments counted towards it."
        actions={newButton}
      />
      <InvoiceTabs />
      {owed && owed.total_kobo > 0 && (
        <section className="hero" aria-label="Owed to you" data-testid="invoices-owed">
          <div className="hero-top">
            <span className="hero-label">Owed to you</span>
            <Link to="/money/owed">See who owes</Link>
          </div>
          <div className="hero-amount">{naira(owed.total_kobo)}</div>
          <p className="hero-sub">{owedSub(owed.debtors.length, owed.debtors.filter(isLate).length)}</p>
        </section>
      )}
      {desk ? (
        <div className="period-bar" role="search" aria-label="Filter invoices">
          <div className="segmented" role="group" aria-label="Show">
            {QUICK_FILTERS.map((f) => (
              <button key={f.label} type="button" aria-pressed={status === f.value} onClick={() => choose(f.value)}>
                {f.label}
              </button>
            ))}
          </div>
          <select
            aria-label="Other invoices"
            value={QUICK_FILTERS.some((f) => f.value === status) ? "" : status}
            onChange={(e) => e.target.value && choose(e.target.value)}
          >
            <option value="">Other…</option>
            {INVOICE_FILTERS.filter((f) => !QUICK_FILTERS.includes(f)).map((f) => (
              <option key={f.label} value={f.value}>
                {f.label}
              </option>
            ))}
          </select>
          <button type="button" onClick={reload}>
            Refresh
          </button>
        </div>
      ) : (
        <div className="filters" role="search" aria-label="Filter invoices">
          <label>
            Show{" "}
            <select value={status} onChange={(e) => choose(e.target.value)}>
              {INVOICE_FILTERS.map((f) => (
                <option key={f.label} value={f.value}>
                  {f.label}
                </option>
              ))}
            </select>
          </label>
          <button type="button" onClick={reload}>
            Refresh
          </button>
        </div>
      )}
      <ErrorBox error={list.error} />
      {invoices === undefined && !list.error && (
        <Skeleton rows={5} label="Loading invoices…" />
      )}
      {invoices && invoices.length === 0 && (
        <EmptyState icon="invoices" action={status ? undefined : newButton}>
          {status
            ? "No invoices with this status."
            : "No invoices yet. Make one, send it to your customer by SMS and email, and see it marked paid as the money comes in."}
        </EmptyState>
      )}
      {invoices && invoices.length > 0 && (
        <Items label="Invoices">
          {invoices.map((x) => (
            <Item
              key={x.id}
              testid="invoice"
              to={`/invoices/${encodeURIComponent(x.number)}${kept}`}
              current={!!openId && (x.number === openId || x.id === openId)}
              icon="invoices"
              face={x.customer.name || undefined}
              title={invoiceCustomerLine(x.customer)}
              side={naira(x.total_kobo)}
              sub={
                <>
                  {x.number}
                  {x.due_on ? ` · due ${dateLabel(x.due_on)}${atClock(x.due_time)}` : ""}
                  {x.status !== "void" &&
                  x.status !== "paid" &&
                  x.due_kobo !== x.total_kobo
                    ? ` · ${naira(x.due_kobo)} still due`
                    : ""}
                </>
              }
              sideSub={<StatusPill status={x.status} />}
            />
          ))}
        </Items>
      )}
      {list.data?.more && (
        <p>
          <button type="button" onClick={() => setWant(want + LIST_PAGE)}>
            Show more<span className="sr-only"> invoices</span>
          </button>
        </p>
      )}
    </>
  );
}

// --- making and changing a draft ---

/** A new invoice: its form, with the business's settings as the defaults. */
export function InvoiceNew() {
  const { can } = useAuth();
  const settings = useLoad(
    () => get<InvoiceSettings>("/v1/invoice-settings"),
    [],
  );
  const ready = settings.data !== undefined || !!settings.error;
  return (
    <>
      <PageHeader
        title="New invoice"
        actions={<Link to="/invoices">All invoices</Link>}
      />
      {!can("invoice.manage") ? (
        <p className="hint">
          You can see invoices, but not make them. Someone who manages invoices
          can.
        </p>
      ) : ready ? (
        <InvoiceEditor
          initial={newInvoiceForm(settings.data ?? null)}
          number={settings.data ? numberPreview(settings.data.prefix, settings.data.next_number) : ""}
        />
      ) : (
        <Skeleton rows={4} label="Loading…" />
      )}
    </>
  );
}

/** Changing a draft. Once sent, an invoice is amended (or voided) on its page. */
export function InvoiceEdit() {
  const { id = "" } = useParams();
  const { can } = useAuth();
  // The customer's details are needed in full to change them: shown to those who may see them (recorded in the audit log).
  const reveal = can("pii.reveal");
  const { data, error } = useLoad(
    () =>
      get<{ invoice: CustomerInvoice; revealed: boolean }>(
        invoicePath(id, reveal ? "?reveal=true" : ""),
      ),
    [id, reveal],
  );
  const x = data?.invoice;
  const back = (
    <Link to={`/invoices/${encodeURIComponent(id)}`}>Back to the invoice</Link>
  );
  if (!can("invoice.manage"))
    return (
      <>
        <PageHeader title={`Change ${id}`} actions={back} />
        <p className="hint">You can see invoices, but not change them.</p>
      </>
    );
  return (
    <>
      <PageHeader title={`Change ${x?.number ?? id}`} actions={back} />
      <ErrorBox error={error} />
      {!x && !error && <Skeleton rows={4} label="Loading the invoice…" />}
      {x && x.status !== "draft" && (
        <div className="notice" role="status">
          Only a draft can be edited. This invoice has been sent: to add an
          item, take one out or give a discount, press Amend… on its page. For
          anything else, void it with the reason and send a new one.
        </div>
      )}
      {x && x.status === "draft" && (
        <>
          {!data?.revealed && (
            <p className="hint">
              The customer's details are hidden from you. Enter them again to
              save your changes.
            </p>
          )}
          <InvoiceEditor
            initial={
              data?.revealed
                ? formFromInvoice(x)
                : { ...formFromInvoice(x), name: "", phone: "", email: "" }
            }
            existing={x}
          />
        </>
      )}
    </>
  );
}

/** What can be changed once an invoice is sent. */
const ONCE_SENT = "Once sent, only its items and total can change, with Amend… on its page.";

function InvoiceEditor({
  initial,
  existing,
  number = "",
}: {
  initial: InvoiceForm;
  /** The number a new one would take, for the preview beside the form. */
  number?: string;
  existing?: CustomerInvoice;
}) {
  const navigate = useNavigate();
  const cols = useMediaQuery(COLUMNS_FROM);
  const [form, setForm] = useState(initial);
  const [tried, setTried] = useState(false);
  // One key for this form, so a retried save makes one invoice; and one per send.
  const [createKey] = useState(newRequestKey);
  const [sendKey] = useState(newRequestKey);
  // A draft this form has saved already (a send that then failed): later saves change it.
  const [saved, setSaved] = useState<CustomerInvoice | undefined>(existing);
  const act = useAction();
  const set = (patch: Partial<InvoiceForm>) =>
    setForm((f) => ({ ...f, ...patch }));
  const setItem = (i: number, patch: Partial<ItemInput>) =>
    setForm((f) => ({
      ...f,
      items: f.items.map((it, n) => (n === i ? { ...it, ...patch } : it)),
    }));
  const problem = invoiceProblem(form);
  const total = formTotal(form);
  // Linked businesses that buy from us come first as customers (business links).
  const linked = useLoad(() => whenOff(get<LinksView>("/v1/links"), { links: [], sent: [] }), []);
  const buyers = (linked.data?.links ?? []).filter(
    (l) => l.state === "active" && (l.role === "customer" || l.role === "both"),
  );

  const save = (andSend: boolean) => {
    setTried(true);
    if (problem) return;
    void act.run(
      async () => {
        const body = draftRequest(form);
        const x = saved
          ? await plainly(put<CustomerInvoice>(invoicePath(saved.id), body))
          : await plainly(
              postOnce<CustomerInvoice>("/v1/invoices", createKey, body),
            );
        setSaved(x);
        let sent: InvoiceSent | undefined;
        if (andSend)
          sent = await plainly(
            postOnce<InvoiceSent>(invoicePath(x.id, "/send"), sendKey),
          );
        navigate(`/invoices/${encodeURIComponent(x.number)}`, {
          state: sent ? { sent } : undefined,
        });
      },
      andSend ? "Invoice sent" : "Draft saved",
    );
  };

  return (
    <div className="inv-desk">
      <form
        className="card"
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          save(false);
        }}
      >
        <div className="saved-fill-head">
          <h2>Customer</h2>
          {!form.linked && (
            <SavedFill
              kind="person"
              label="the customer"
              onPick={(x) => set({ linked: undefined, ...personFill(x) })}
            />
          )}
        </div>
        {buyers.length > 0 && (
          <Field
            label="Who is it for?"
            hint={
              form.linked
                ? "A linked business: the invoice reaches it as a bill in its business."
                : undefined
            }
          >
            <select
              value={form.linked ?? ""}
              onChange={(e) => {
                const b = buyers.find((l) => l.business === e.target.value);
                set(
                  b
                    ? { linked: b.business, name: b.name, phone: "", email: "" }
                    : { linked: undefined, name: "" },
                );
              }}
            >
              <option value="">Someone else</option>
              {buyers.map((l) => (
                <option key={l.business} value={l.business}>
                  {l.name} (linked)
                </option>
              ))}
            </select>
          </Field>
        )}
        {!form.linked && (
          <>
            <Field label="Name">
              <input
                value={form.name}
                maxLength={INVOICE_LIMITS.name}
                autoComplete="off"
                onChange={(e) => set({ name: e.target.value })}
                required
              />
            </Field>
            <div className="row">
              <Field label="Phone number" hint="For the SMS.">
                <input
                  type="tel"
                  inputMode="tel"
                  value={form.phone}
                  autoComplete="off"
                  onChange={(e) => set({ phone: e.target.value })}
                />
              </Field>
              <Field label="Email" hint="For the email.">
                <input
                  type="email"
                  value={form.email}
                  autoComplete="off"
                  onChange={(e) => set({ email: e.target.value })}
                />
              </Field>
            </div>
            <p className="hint" style={{ marginTop: -8 }}>
              Give a phone number or an email, or both.
            </p>
          </>
        )}

        <h2>What it is for</h2>
        <fieldset className="sf-choices">
          <legend>Charge</legend>
          <label className="row">
            <input
              type="radio"
              name="mode"
              checked={form.mode === "amount"}
              onChange={() => set({ mode: "amount" })}
            />
            <span>One amount</span>
          </label>
          <label className="row">
            <input
              type="radio"
              name="mode"
              checked={form.mode === "items"}
              onChange={() => set({ mode: "items" })}
            />
            <span>A list of items</span>
          </label>
        </fieldset>
        {form.mode === "amount" ? (
          <div className="row">
            <Field label="Amount (₦)">
              <input
                inputMode="decimal"
                value={form.amount}
                placeholder="25,000"
                onChange={(e) => set({ amount: e.target.value })}
              />
            </Field>
            <Field
              label="Description"
              hint="What it is for, such as Catering for 12 October. Optional."
            >
              <input
                value={form.description}
                maxLength={INVOICE_LIMITS.description}
                onChange={(e) => set({ description: e.target.value })}
              />
            </Field>
          </div>
        ) : (
          <ItemsEditor
            items={form.items}
            onChange={setItem}
            onAdd={() =>
              setForm((f) => ({ ...f, items: [...f.items, emptyItem()] }))
            }
            onRemove={(i) =>
              setForm((f) => ({ ...f, items: f.items.filter((_, n) => n !== i) }))
            }
          />
        )}
        <p className="sf-price" aria-live="polite">
          Total {naira(total)}
        </p>

        <h2>When and a note</h2>
        <div className="row">
          <Field label="Due date" hint="Optional.">
            <input
              type="date"
              value={form.dueOn}
              onChange={(e) => set({ dueOn: e.target.value })}
            />
          </Field>
          {form.dueOn && (
            <Field
              label="Due by (Lagos time)"
              hint="Optional. Without a time, the end of that day."
            >
              <input
                type="time"
                value={form.dueTime}
                onChange={(e) => set({ dueTime: e.target.value })}
              />
            </Field>
          )}
          <Field label="Note for the customer" hint="Optional.">
            <VoiceTextarea
              value={form.note}
              maxLength={INVOICE_LIMITS.note}
              rows={2}
              onChange={(e) => set({ note: e.target.value })}
            />
          </Field>
        </div>

        <details style={{ marginBottom: 16 }}>
          <summary>More payment options</summary>
          <div style={{ marginTop: 12 }}>
            <Field
              label="Payments connection"
              hint="The connection that takes payments for this invoice. Leave it empty for your usual one."
            >
              <input
                value={form.connection}
                placeholder="main"
                onChange={(e) => set({ connection: e.target.value })}
              />
            </Field>
            <fieldset className="sf-choices">
              <legend>Who pays the transfer fee</legend>
              {FEE_CHOICES.map((c) => (
                <label className="row" key={c.value}>
                  <input
                    type="radio"
                    name="fee"
                    checked={form.feePaidBy === c.value}
                    onChange={() => set({ feePaidBy: c.value })}
                  />
                  <span>
                    {c.label} <span className="hint">{c.help}</span>
                  </span>
                </label>
              ))}
            </fieldset>
            <label className="row">
              <input
                type="checkbox"
                checked={form.partPayments}
                onChange={(e) => set({ partPayments: e.target.checked })}
              />
              <span>The customer may pay part of it</span>
            </label>
          </div>
        </details>

        {tried && problem && (
          <div className="error" role="alert">
            {problem}
          </div>
        )}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" disabled={act.busy}>
            Save draft
          </button>
          <button
            type="button"
            className="primary"
            disabled={act.busy}
            onClick={() => save(true)}
          >
            Save and send
          </button>
        </div>
        <p className="hint">
          {form.linked
            ? `Sending puts it in ${form.name}'s bills on Taskiem. ${ONCE_SENT}`
            : `Sending sends it to the customer by SMS and email, with a link to its page. ${ONCE_SENT}`}
        </p>
      </form>
      {cols && <InvoicePreview form={form} number={saved?.number ?? number} />}
    </div>
  );
}

function ItemsEditor({
  items,
  onChange,
  onAdd,
  onRemove,
}: {
  items: ItemInput[];
  onChange: (i: number, patch: Partial<ItemInput>) => void;
  onAdd: () => void;
  onRemove: (i: number) => void;
}) {
  return (
    <div>
      {items.map((it, i) => (
        <fieldset key={i} className="sf-choices" aria-label={`Item ${i + 1}`}>
          <div className="row" style={{ alignItems: "flex-end" }}>
            <Field label="Description">
              <input
                value={it.description}
                maxLength={INVOICE_LIMITS.description}
                onChange={(e) => onChange(i, { description: e.target.value })}
              />
            </Field>
            <Field label="Quantity">
              <input
                inputMode="numeric"
                value={it.quantity}
                onChange={(e) => onChange(i, { quantity: e.target.value })}
              />
            </Field>
            <Field label="Price each (₦)">
              <input
                inputMode="decimal"
                value={it.price}
                placeholder="1,500"
                onChange={(e) => onChange(i, { price: e.target.value })}
              />
            </Field>
            <Field label="Amount">
              <output
                className="sf-price"
                style={{ display: "block", paddingTop: 8 }}
              >
                {naira(itemTotal(it))}
              </output>
            </Field>
            {items.length > 1 && (
              <button
                type="button"
                className="danger"
                aria-label={`Remove item ${i + 1}`}
                onClick={() => onRemove(i)}
              >
                Remove
              </button>
            )}
          </div>
        </fieldset>
      ))}
      {items.length < INVOICE_LIMITS.lines && (
        <button type="button" onClick={onAdd} style={{ marginBottom: 12 }}>
          Add an item
        </button>
      )}
    </div>
  );
}

// --- one invoice ---

/** One invoice (GET /v1/invoices/{id}): its lines and totals, payments, and what can be done with it. */
function InvoicePage({
  onChanged,
}: {
  /** Told of a press here: the list beside it reads again. */
  onChanged?: () => void;
}) {
  const cols = useMediaQuery(COLUMNS_FROM);
  const { id = "" } = useParams();
  const { can, me } = useAuth();
  const location = useLocation();
  const [sent, setSent] = useState<InvoiceSent | undefined>(
    () => (location.state as { sent?: InvoiceSent } | null)?.sent,
  );
  const [sendKey, setSendKey] = useState(newRequestKey);
  const { confirm, node: asking } = useConfirm();
  const [voiding, setVoiding] = useState(false);
  const [reason, setReason] = useState("");
  const [voidTried, setVoidTried] = useState(false);
  const [undoing, setUndoing] = useState<string>();
  const [revealed, setRevealed] = useState<CustomerInvoice>();
  const send = useAction();
  const voidAct = useAction();
  const undo = useAction();
  const reveal = useAction();
  const { data, error, reload: again } = useLoad(
    () => get<{ invoice: CustomerInvoice; revealed: boolean }>(invoicePath(id)),
    [id],
  );
  useLiveRefresh(again);
  const reload = () => {
    again();
    onChanged?.();
  };
  const x = data?.invoice;
  // A school's receipts for the payments counted (docs/schools.md#receipts).
  const receipts = useLoad(
    () =>
      me?.schools && x && x.status !== "draft"
        ? get<{ receipts: Receipt[] }>(
            `/v1/schools/receipts?invoice=${encodeURIComponent(x.id)}`,
          )
        : Promise.resolve(undefined),
    [id, me?.schools, x?.status, x?.paid_kobo, x?.payments?.length],
  );
  const receiptOf: Record<string, Receipt> = {};
  for (const r of receipts.data?.receipts ?? []) receiptOf[r.part_id] = r;
  const may = invoiceActions(x?.status ?? "", can);
  const reasonProblem = voidProblem(reason);

  const doSend = (inv: CustomerInvoice) =>
    void send.run(async () => {
      const r = await plainly(
        postOnce<InvoiceSent>(invoicePath(inv.id, "/send"), sendKey),
      );
      setSent(r);
      setSendKey(newRequestKey());
      reload();
    }, "Invoice sent");

  // The parts under the green. A phone reads them in one line; with two
  // columns, or beside the list, the money comes first, then who and how.
  const what = x && (
    <section className="card" aria-labelledby="inv-what">
      <h2 id="inv-what">What it is for</h2>
      {(x.lines ?? []).length > 0 ? (
        <table>
          <thead>
            <tr>
              <th scope="col">Description</th>
              <th scope="col">Quantity</th>
              <th scope="col">Price each</th>
              <th scope="col">Amount</th>
            </tr>
          </thead>
          <tbody>
            {(x.lines ?? []).map((l, i) => (
              <tr key={i}>
                <td>
                  {l.description}
                  {lineNote(l) && (
                    <div className="hint">{lineNote(l)}</div>
                  )}
                </td>
                <td>{l.quantity}</td>
                <td className="sf-price">
                  {l.kind ? "" : naira(l.unit_kobo)}
                </td>
                <td className="sf-price">
                  {naira(l.quantity * l.unit_kobo)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : (
        <p className="hint">No items.</p>
      )}
      <p className="lines-total">
        <span>Total</span>
        <strong className="sf-price">{naira(x.total_kobo)}</strong>
      </p>
    </section>
  );
  const amend = x && may.amend && <Amend invoice={x} onDone={reload} />;
  const details = x && (
    <section className="card" aria-labelledby="inv-details">
      <h2 id="inv-details">Details</h2>
      <dl className="kv">
        <dt>Status</dt>
        <dd>
          <StatusPill status={x.status} />
        </dd>
        <dt>{x.status === "awaiting_payment" && x.pay_by ? "Pay by" : "Due"}</dt>
        <dd>
          {(x.status === "awaiting_payment" && x.pay_by ? byWords(x.pay_by) : dueLong(x.due_on, x.due_time)) || <span className="hint">None</span>}
        </dd>
        <dt>Made</dt>
        <dd>{fmtTime(x.created_at)}</dd>
        <dt>Sent</dt>
        <dd>
          {x.sent_at ? (
            fmtTime(x.sent_at)
          ) : (
            <span className="hint">Not yet</span>
          )}
        </dd>
        {x.paid_at && (
          <>
            <dt>Paid</dt>
            <dd>{fmtTime(x.paid_at)}</dd>
          </>
        )}
        {x.voided_at && (
          <>
            <dt>Voided</dt>
            <dd>
              {fmtTime(x.voided_at)}
              {x.void_reason && <div>{x.void_reason}</div>}
            </dd>
          </>
        )}
        {x.note && (
          <>
            <dt>Note</dt>
            <dd style={{ whiteSpace: "pre-wrap" }}>{x.note}</dd>
          </>
        )}
        <dt>Payments connection</dt>
        <dd>{x.connection}</dd>
        <dt>Transfer fee</dt>
        <dd>
          {x.fee_paid_by === "customer"
            ? "Paid by the customer"
            : "Paid by the business"}
        </dd>
        <dt>Part payments</dt>
        <dd>{x.allow_part_payments ? "Allowed" : "Not allowed"}</dd>
      </dl>
    </section>
  );
  const customer = x && (
    <section className="card" aria-labelledby="inv-customer">
      <h2 id="inv-customer">Customer</h2>
      <CustomerDetails c={(revealed ?? x).customer} />
      <p>
        <a className="button" href={invoicePDF(x.id, !!revealed)} target="_blank" rel="noopener" data-testid="invoice-pdf">
          Open the PDF<span className="sr-only"> of invoice {x.number}</span>
        </a>
      </p>
      {!revealed && may.reveal && (
        <>
          <ErrorBox error={reveal.error} />
          <button
            disabled={reveal.busy}
            onClick={() =>
              void reveal.run(async () => {
                const r = await get<{
                  invoice: CustomerInvoice;
                  revealed: boolean;
                }>(invoicePath(x.id, "?reveal=true"));
                setRevealed(r.invoice);
              }, false)
            }
          >
            Show customer details
          </button>
          <p className="hint">
            Showing them is recorded in the audit log.
          </p>
        </>
      )}
      {!revealed && !may.reveal && (
        <p className="hint">
          The customer's details are hidden. Someone who may see personal
          data can show them.
        </p>
      )}
    </section>
  );
  const matching = x && x.status !== "draft" && (
    <CustomerMatching invoice={x} manage={invoiceAccess(can).manage} />
  );
  const say = x && x.status !== "draft" && (
    <TheySayTheyPaid invoice={x} manage={invoiceAccess(can).manage} onChange={reload} />
  );
  const payments = x && (
    <section className="card" aria-labelledby="inv-payments">
      <h2 id="inv-payments">Payments</h2>
      <Payments
        invoice={x}
        receipts={receiptOf}
        canUndo={may.undo}
        undoing={undoing}
        setUndoing={(p) => {
          setUndoing(p);
          undo.clear();
        }}
        busy={undo.busy}
        onUndo={(pid) =>
          void undo.run(async () => {
            await plainly(
              post(
                invoicePath(
                  x.id,
                  `/payments/${encodeURIComponent(pid)}/undo`,
                ),
              ),
            );
            setUndoing(undefined);
            reload();
          }, "Payment undone")
        }
      />
      <ErrorBox error={undo.error} />
    </section>
  );

  return (
    <>
      <p className="crumbs">
        <Link to="/invoices" aria-label="Back to Invoices">
          Invoices
        </Link>
      </p>
      <PageHeader title={`Invoice ${x?.number ?? id}`} />
      <ErrorBox error={error} />
      {!x && !error && <Skeleton rows={4} label="Loading the invoice…" />}
      {x && (
        <>
          <InvoiceHero invoice={x} />
          {x.disputed && <SettleQuery number={x.number} onDone={reload} />}
          {x.customer.key?.startsWith("link:") && (
            <DocThread doc="invoice" reference={x.number} other={x.customer.name} />
          )}
          {x.customer.key && (
            <p data-testid="invoice-customer-notes">
              <Link to={voiceAboutPath({ kind: "customer", id: `key:${x.customer.key}`, name: x.customer.name && !x.customer.name.includes("•") ? x.customer.name : "the customer" })}>
                Notes about {x.customer.name && !x.customer.name.includes("•") ? x.customer.name : "the customer"}
              </Link>
            </p>
          )}
          {x.kind === "credit" && (
            <p className="hint" data-testid="notebook-debt">
              A notebook debt, recorded in chat: owed, and counted with the customer's invoices, but not sent to them
              {x.sent_at ? " until it was sent with their balance" : ""}.
            </p>
          )}
          {sent && (
            <div className="notice" role="status" data-testid="sent">
              {sentLines(sent).map((l) => (
                <div key={l}>{l}</div>
              ))}
              {sent.link && (
                <div className="sf-links">
                  Its page:{" "}
                  <a href={sent.link} target="_blank" rel="noreferrer">
                    {sent.link.replace(/^https?:\/\//, "")}
                  </a>
                </div>
              )}
            </div>
          )}

          {(may.edit || may.send || may.sendAgain || may.void) && (
            <div className="toolbar">
              {may.edit && (
                <Link
                  className="button"
                  to={`/invoices/${encodeURIComponent(x.number)}/edit`}
                >
                  Edit
                </Link>
              )}
              {may.send && (
                <button
                  className="primary"
                  disabled={send.busy}
                  onClick={() => doSend(x)}
                >
                  Send
                </button>
              )}
              {may.sendAgain && (
                <button
                  disabled={send.busy}
                  onClick={async () => {
                    if (
                      await confirm({
                        title: `Send ${x.number} again?`,
                        body: SEND_AGAIN_NOTE,
                        ok: "Send again",
                      })
                    )
                      doSend(x);
                  }}
                >
                  Send again
                </button>
              )}
              {may.void && !voiding && (
                <button className="danger" onClick={() => setVoiding(true)}>
                  Void
                </button>
              )}
            </div>
          )}
          <ErrorBox error={send.error} />
          {asking}

          {voiding && may.void && (
            <section className="card" aria-labelledby="void-title">
              <h2 id="void-title">Void {x.number}?</h2>
              <p>
                A void invoice takes no new payment.{" "}
                {x.sent_at &&
                  "The customer gets a message that it was cancelled, without your reason. "}
                It cannot be undone: to ask for the money again, send a new
                invoice.
              </p>
              {x.paid_kobo > 0 && (
                <div className="notice" data-testid="void-paid">
                  {naira(x.paid_kobo)} was paid on it. That money stays on the
                  void invoice, and is not the customer's credit. To use it for
                  something else, press Keep it, then Undo on the payment, before
                  you void.
                </div>
              )}
              <Field label="Reason">
                <VoiceTextarea
                  value={reason}
                  rows={2}
                  maxLength={INVOICE_LIMITS.voided}
                  onChange={(e) => setReason(e.target.value)}
                  autoFocus
                />
              </Field>
              {voidTried && reasonProblem && (
                <div className="error" role="alert">
                  {reasonProblem}
                </div>
              )}
              <ErrorBox error={voidAct.error} />
              <div className="toolbar">
                <button
                  className="danger"
                  disabled={voidAct.busy}
                  onClick={() => {
                    setVoidTried(true);
                    if (reasonProblem) return;
                    void voidAct.run(async () => {
                      await plainly(
                        post(invoicePath(x.id, "/void"), {
                          reason: reason.trim(),
                        }),
                      );
                      setVoiding(false);
                      setReason("");
                      setVoidTried(false);
                      reload();
                    }, "Invoice voided");
                  }}
                >
                  Void invoice
                </button>
                <button
                  onClick={() => {
                    setVoiding(false);
                    setVoidTried(false);
                    voidAct.clear();
                  }}
                >
                  Keep it
                </button>
              </div>
            </section>
          )}

          {cols ? (
            <div className="inv-cols">
              <div>
                {what}
                {amend}
                {payments}
                {matching}
                {say}
              </div>
              <div>
                {details}
                {customer}
              </div>
            </div>
          ) : (
            <>
              {what}
              {amend}
              {details}
              {customer}
              {matching}
              {say}
              {payments}
            </>
          )}
          <VoiceOrigin made={x.id} />
        </>
      )}
    </>
  );
}

/** The top of an invoice's page, on pine: what is still due (or what it
 * was for, once paid or void), how much is paid, the customer and the due date. */
function InvoiceHero({ invoice: x }: { invoice: CustomerInvoice }) {
  const h = invoiceHero(x);
  const pct = Math.round(h.paid * 100);
  return (
    <section
      className="hero"
      aria-label="What is due"
      data-testid="invoice-hero"
    >
      <div className="hero-top">
        <span className="hero-label">{h.label}</span>
        <span className="hero-tag">{invoiceStatus(x.status).label}</span>
      </div>
      <div className="hero-amount">{naira(h.kobo)}</div>
      <p className="hero-sub">{h.sub}</p>
      {x.status !== "draft" && x.status !== "void" && (
        <div className="hero-bar" role="img" aria-label={`${pct}% paid`}>
          <span style={{ width: `${pct}%` }} />
        </div>
      )}
      <dl className="hero-foot">
        <div>
          <dt>Customer</dt>
          <dd>{x.customer.name || "—"}</dd>
        </div>
        <div>
          <dt>{x.status === "awaiting_payment" && x.pay_by ? "Pay by" : "Due"}</dt>
          <dd>
            {x.status === "awaiting_payment" && x.pay_by
              ? byWords(x.pay_by)
              : x.due_on
              ? `${x.status === "overdue" ? "Was due " : ""}${dateLabel(x.due_on)}${atClock(x.due_time)}`
              : "No date set"}
          </dd>
        </div>
      </dl>
    </section>
  );
}

/** Amendments to a sent invoice: each a recorded change with a reason, a line of its own. */
function Amend({
  invoice: x,
  onDone,
}: {
  invoice: CustomerInvoice;
  onDone: () => void;
}) {
  const [open, setOpen] = useState(false);
  const [f, setF] = useState<AmendmentForm>(emptyAmendment);
  const [tried, setTried] = useState(false);
  const [waiting, setWaiting] = useState<string>();
  const act = useAction();
  const problem = amendmentProblem(f);
  const removable = removableLines(x);
  const done = x.amendments ?? [];
  return (
    <section className="card" aria-labelledby="inv-amend">
      <h2 id="inv-amend">Amendments</h2>
      <div role="status" aria-live="polite">
        {waiting !== undefined && (
          <div className="notice" data-testid="amendment-status">
            {waiting || "Invoice amended."}
          </div>
        )}
      </div>
      <p className="hint">
        A sent invoice is not edited: it is amended, with a reason, and each
        amendment shows as its own line to the customer. The total never goes
        below what was paid; a paid invoice whose total rises is part-paid
        again.
      </p>
      {done.length > 0 && (
        <ul data-testid="amendments">
          {done.map((a) => (
            <li key={a.id}>
              {a.line.description}: {naira(a.amount_kobo)}. {a.reason}{" "}
              <span className="hint">({fmtTime(a.created_at)})</span>
            </li>
          ))}
        </ul>
      )}
      {!open ? (
        <button type="button" onClick={() => setOpen(true)}>
          Amend…
        </button>
      ) : (
        <form
          aria-label="Amend the invoice"
          onSubmit={(e) => {
            e.preventDefault();
            setTried(true);
            if (problem) return;
            void act.run(async () => {
              const out = await plainly(
                post<Record<string, unknown>>(
                  invoicePath(x.id, "/amendments"),
                  amendmentRequest(f),
                ),
              );
              // A school's discount or line taken out at or above its
              // threshold is recorded for a second person (202), not made yet.
              setWaiting(
                out.code === "needs_approval"
                  ? `${f.kind === "remove" ? "Taking this line out" : "This discount"} lowers the invoice by as much as the school's threshold or more, with what it was lowered by before: it is recorded and waits for a second person to approve it before it changes the invoice.`
                  : "",
              );
              setF(emptyAmendment());
              setTried(false);
              setOpen(false);
              onDone();
            }, false);
          }}
        >
          <Field label="Change">
            <select
              value={f.kind}
              onChange={(e) =>
                setF({ ...f, kind: e.target.value as AmendmentForm["kind"] })
              }
            >
              <option value="add">Add a line</option>
              <option value="discount">Give a discount</option>
              <option value="remove" disabled={removable.length === 0}>
                Take a line out
              </option>
            </select>
          </Field>
          {f.kind === "remove" ? (
            <Field label="Line to take out">
              <select
                value={f.line}
                onChange={(e) => setF({ ...f, line: e.target.value })}
              >
                <option value="">Choose…</option>
                {removable.map((l) => (
                  <option key={l.index} value={String(l.index)}>
                    {l.label}
                  </option>
                ))}
              </select>
            </Field>
          ) : (
            <>
              <Field
                label={
                  f.kind === "add" ? "What it is for" : "Description (optional)"
                }
              >
                <input
                  value={f.description}
                  maxLength={INVOICE_LIMITS.description}
                  onChange={(e) => setF({ ...f, description: e.target.value })}
                />
              </Field>
              <Field label="Amount (₦)">
                <input
                  inputMode="decimal"
                  value={f.amount}
                  onChange={(e) => setF({ ...f, amount: e.target.value })}
                />
              </Field>
              {f.kind === "add" && (
                <Field
                  label="Collected on behalf of (optional)"
                  hint="For money passed on to someone else, such as an exam body."
                >
                  <input
                    value={f.passThroughFor}
                    maxLength={60}
                    onChange={(e) =>
                      setF({ ...f, passThroughFor: e.target.value })
                    }
                  />
                </Field>
              )}
            </>
          )}
          <Field
            label="Reason"
            hint="The invoice's page shows it. The customer gets a message with the new total."
          >
            <VoiceTextarea
              value={f.reason}
              rows={2}
              maxLength={300}
              onChange={(e) => setF({ ...f, reason: e.target.value })}
            />
          </Field>
          {tried && problem && (
            <div className="error" role="alert">
              {problem}
            </div>
          )}
          <ErrorBox error={act.error} />
          <div className="toolbar">
            <button type="submit" className="primary" disabled={act.busy}>
              Amend the invoice
            </button>
            <button
              type="button"
              onClick={() => {
                setOpen(false);
                setTried(false);
                act.clear();
              }}
            >
              Cancel
            </button>
          </div>
        </form>
      )}
    </section>
  );
}

/** They say they paid (invoices-and-money-log.md §6.10): each claim still
 * to confirm, with Confirm received (the sheet that asks how much, and
 * which money it is: ConfirmClaim.tsx) and I didn't get it (they are told in the chat; nothing is counted). */
function TheySayTheyPaid({ invoice, manage, onChange }: { invoice: CustomerInvoice; manage: boolean; onChange: () => void }) {
  const claims = useLoad(
    () => get<{ claims: PaymentClaim[] }>(invoicePath(invoice.id, "/claims")),
    [invoice.id, invoice.paid_kobo],
  );
  const act = useAction();
  const [confirming, setConfirming] = useState<string>();
  const open = (claims.data?.claims ?? []).filter((c) => c.status !== "confirmed");
  if (open.length === 0) return null;
  const base = (c: PaymentClaim) => invoicePath(invoice.id, `/claims/${encodeURIComponent(c.id)}`);
  return (
    <section className="card" aria-labelledby="inv-claims">
      <h2 id="inv-claims">They say they paid</h2>
      <ul className="plain">
        {open.map((c) => (
          <li key={c.id} data-testid="claim">
            <strong>
              {naira(c.amount_kobo)} {claimHowWords(c.how)}
            </strong>
            <div className="hint">
              {c.from} said so · {fmtTime(c.created_at)}
              {c.status === "not_received" ? " · not received" : ""}
              {c.waits_approval ? " · confirmed, waiting for a second person to approve" : ""}
            </div>
            {c.note && <div data-testid="claim-note">“{c.note}”</div>}
            {invoice.status === "void" && (
              <div className="hint">This invoice is void: no payment can be confirmed on it.</div>
            )}
            {manage && !c.waits_approval && invoice.status !== "void" && (
              <span className="row-actions">
                <button type="button" className="small primary" disabled={act.busy} onClick={() => setConfirming(base(c))}>
                  {c.status === "open" ? "Confirm received" : "It came after all: confirm"}
                  <span className="sr-only"> {naira(c.amount_kobo)} from {c.from}</span>
                </button>
                {c.status === "open" && (
                  <button
                    type="button"
                    className="small"
                    disabled={act.busy}
                    onClick={() =>
                      void act.run(async () => {
                        await declineClaim(base(c), c.amount_kobo, invoice.number, c.from);
                        claims.reload();
                      }, false)
                    }
                  >
                    I didn&apos;t get it<span className="sr-only"> {naira(c.amount_kobo)} from {c.from}</span>
                  </button>
                )}
              </span>
            )}
          </li>
        ))}
      </ul>
      {!!act.error && <ErrorBox error={act.error} />}
      {confirming && <ConfirmClaimSheet path={confirming} onClose={() => setConfirming(undefined)} onDone={() => (claims.reload(), onChange())} />}
    </section>
  );
}

function Payments({
  invoice,
  receipts = {},
  canUndo,
  undoing,
  setUndoing,
  busy,
  onUndo,
}: {
  invoice: CustomerInvoice;
  /** A school's receipts, by the payment part they stand for. */
  receipts?: Record<string, Receipt>;
  canUndo: boolean;
  undoing: string | undefined;
  setUndoing: (id: string | undefined) => void;
  busy: boolean;
  onUndo: (id: string) => void;
}) {
  const rows = paymentRows(invoice.payments);
  if (rows.length === 0)
    return (
      <p className="hint">
        No payments yet. Payments are counted here as they come in from your
        payments connection, or when money received is matched to this invoice
        on To match. Nobody marks an invoice paid without a payment.
      </p>
    );
  return (
    <table className="cards">
      <thead>
        <tr>
          <th scope="col">Amount</th>
          <th scope="col">Paid</th>
          <th scope="col">How it was counted</th>
          <th scope="col">Date</th>
          <th scope="col">
            <span className="sr-only">Actions</span>
          </th>
        </tr>
      </thead>
      <tbody>
        {rows.map(({ payment: p, undoneBy }) => {
          const struck = undoneBy
            ? { textDecoration: "line-through" }
            : undefined;
          const rc = receipts[p.id];
          // Paid into the business's own bank account: the reason naming
          // the account is the row's line, so it is not listed again.
          const shownReason = paidIntoOwnBank(p) ? ownBankReason(p.reasons) : undefined;
          const reasons = (p.reasons ?? []).filter((r) => r !== shownReason);
          return (
            <Fragment key={p.id}>
              <tr data-testid="payment">
                <td className="primary sf-price" data-label="Amount">
                  <span style={struck}>{naira(p.amount_kobo)}</span>
                  {undoneBy && <span className="hint"> Undone</span>}
                  {rc && (
                    <div className="hint" data-testid="payment-receipt">
                      Receipt {rc.number}
                      {rc.voided ? " (voided)" : ""}{" "}
                      <a
                        href={receiptPDF(rc)}
                        target="_blank"
                        rel="noopener"
                        aria-label={`Open PDF of receipt ${rc.number}`}
                      >
                        PDF
                      </a>
                    </div>
                  )}
                </td>
                <td data-label="Paid">
                  <span style={struck}>
                    {paidIntoOwnBank(p)
                      ? ownBankPaymentLine(p)
                      : paymentHowLine(p)}
                  </span>
                  {!rc && p.receipt_number && (
                    <div className="hint" data-testid="payment-receipt">
                      Receipt {p.receipt_number}{" "}
                      <a href={`/v1/receipts/${encodeURIComponent(p.receipt_number)}/pdf`} target="_blank" rel="noopener" aria-label={`Open PDF of receipt ${p.receipt_number}`}>
                        PDF
                      </a>
                    </div>
                  )}
                </td>
                <td data-label="How it was counted">
                  <span style={struck} data-testid="how-matched">
                    {paymentWhoLine(p)}
                  </span>
                  {reasons.length > 0 && (
                    <ul
                      className="match-reasons"
                      aria-label="Why it was matched"
                    >
                      {reasons.map((r) => (
                        <li key={r}>{r}</li>
                      ))}
                    </ul>
                  )}
                </td>
                <td data-label="Date">
                  <span style={struck}>{fmtTime(p.created_at)}</span>
                  {undoneBy && (
                    <div className="hint">
                      Undone {fmtTime(undoneBy.created_at)}
                      {undoneBy.by_name && ` by ${undoneBy.by_name}`}
                    </div>
                  )}
                </td>
                <td data-label="">
                  {canUndo && !undoneBy && undoing !== p.id && (
                    <button
                      type="button"
                      onClick={() => setUndoing(p.id)}
                      aria-label={`Undo the payment of ${naira(p.amount_kobo)}`}
                    >
                      Undo
                    </button>
                  )}
                </td>
              </tr>
              {undoing === p.id && !undoneBy && (
                <tr>
                  <td colSpan={5} className="primary">
                    <div role="group" aria-label="Undo this payment">
                      <p style={{ marginTop: 0 }}>
                        Take {naira(p.amount_kobo)} out of this invoice? Do this
                        when it was matched to the wrong invoice. The payment
                        and its undoing both stay in the history.
                        {rc &&
                          !rc.voided &&
                          ` Receipt ${rc.number} is voided, and the family is told if they were sent it.`}
                        {!rc &&
                          p.receipt_number &&
                          ` Receipt ${p.receipt_number} is voided, and the customer is told if they were sent it.`}
                      </p>
                      <p className="hint">
                        The money then waits in To match, unless it is still the
                        customer's own credit.
                      </p>
                      <div className="toolbar" style={{ marginBottom: 0 }}>
                        <button
                          type="button"
                          className="danger"
                          disabled={busy}
                          onClick={() => onUndo(p.id)}
                        >
                          Undo payment
                        </button>
                        <button
                          type="button"
                          onClick={() => setUndoing(undefined)}
                        >
                          Keep it
                        </button>
                      </div>
                    </div>
                  </td>
                </tr>
              )}
            </Fragment>
          );
        })}
      </tbody>
    </table>
  );
}

function CustomerDetails({ c }: { c: CustomerInvoice["customer"] }) {
  const tel = telLink(c.phone);
  return (
    <dl className="kv sf-links" style={{ marginBottom: 12 }}>
      <dt>Name</dt>
      <dd>{c.name || <span className="hint">—</span>}</dd>
      <dt>Phone</dt>
      <dd>
        {c.phone ? (
          tel ? (
            <a href={tel}>{c.phone}</a>
          ) : (
            c.phone
          )
        ) : (
          <span className="hint">—</span>
        )}
      </dd>
      <dt>Email</dt>
      <dd>
        {c.email ? (
          isMasked(c.email) ? (
            c.email
          ) : (
            <a href={`mailto:${c.email}`}>{c.email}</a>
          )
        ) : (
          <span className="hint">—</span>
        )}
      </dd>
      {c.address && (
        <>
          <dt>Address</dt>
          <dd data-testid="invoice-customer-address">{c.address}</dd>
        </>
      )}
    </dl>
  );
}

// --- settings ---

/** Invoices > Settings (GET/PUT /v1/invoice-settings). */
export function InvoiceSettingsPage() {
  const settings = useLoad(
    () => get<InvoiceSettings>("/v1/invoice-settings"),
    [],
  );
  return (
    <>
      <PageHeader
        title="Invoice settings"
        description="How new invoices are numbered, their usual payment options, and how money is matched to them. Each invoice can change the payment options for itself."
      />
      <InvoiceTabs />
      <ErrorBox error={settings.error} />
      {!settings.data && !settings.error && (
        <Skeleton rows={4} label="Loading the settings…" />
      )}
      {settings.data && (
        <div className="desk-columns">
          <SettingsEditor saved={settings.data} />
          <GettingPaid />
          <CreditTerms saved={settings.data} />
        </div>
      )}
    </>
  );
}

/** Getting paid: the business's own bank account, for customers to pay
 * into while no payments connection or Taskiem wallet takes its invoices
 * (docs/spec/invoice-bank-account.md). Only an owner sets, changes or
 * takes it off, confirming with a passkey or an authenticator code. */
function GettingPaid() {
  const { me } = useAuth();
  const owner = !!me?.roles.includes("owner");
  const loaded = useLoad(
    () => get<{ bank_account: BusinessBankAccount | null }>(BANK_ACCOUNT_PATH),
    [],
  );
  const [changed, setChanged] = useState<{ a: BusinessBankAccount | null }>();
  const a = changed ? changed.a : loaded.data?.bank_account;
  const [editing, setEditing] = useState(false);
  const [removing, setRemoving] = useState(false);
  const step = useStepUp();
  const act = useAction();
  const use = a ? bankInUseWords(a) : null;
  return (
    <section
      className="card"
      aria-labelledby="getting-paid-h"
      data-testid="getting-paid"
    >
      <h2 id="getting-paid-h">Getting paid</h2>
      <ErrorBox error={loaded.error} />
      {loaded.data === undefined && !loaded.error && (
        <Skeleton rows={1} label="Loading your bank account…" />
      )}
      {(loaded.data !== undefined || changed) && (
        <Items label="Getting paid">
          <Row
            icon="money"
            title="Your bank account"
            testid="bank-account-row"
            side={use && <Pill tone={a?.in_use ? "lime" : "plain"}>{use.word}</Pill>}
            sub={
              <span className="sub">
                <span data-testid="bank-account-line">{bankAccountLine(a)}</span>
                <br />
                {use
                  ? use.line
                  : "For customers to pay into when nothing else is set up."}
                {a && !a.name_checked && (
                  <>
                    {" "}
                    The name is as you typed it: the bank checks it before
                    each payment from a Taskiem wallet.
                  </>
                )}
              </span>
            }
          >
            {owner ? (
              <>
                <button
                  type="button"
                  className="small"
                  onClick={() => setEditing(true)}
                  data-testid="bank-account-set"
                >
                  {a ? "Change" : "Set it"}
                  <span className="sr-only"> your bank account</span>
                </button>
                {a && (
                  <button
                    type="button"
                    className="small"
                    onClick={() => setRemoving(true)}
                    data-testid="bank-account-remove"
                  >
                    Take it off
                  </button>
                )}
              </>
            ) : undefined}
          </Row>
        </Items>
      )}
      {!owner && (
        <p className="hint">Only an owner can set or change it.</p>
      )}
      {editing && (
        <BankAccountSheet
          saved={a ?? null}
          onClose={() => setEditing(false)}
          onSaved={(x) => {
            setChanged({ a: x });
            setEditing(false);
          }}
        />
      )}
      {removing && a && (
        <Modal title="Take off your bank account?" onClose={() => setRemoving(false)} hold={act.busy}>
          <p>
            Customers will no longer see {bankAccountLine(a)} on your invoices.
            Money already sent to it is not affected. Every owner is told.
          </p>
          <ErrorBox error={act.error} />
          <div className="toolbar">
            <button
              type="button"
              className="danger"
              disabled={act.busy}
              data-testid="bank-account-remove-confirm"
              onClick={() =>
                void act.run(async () => {
                  await step.request("Take off your bank account", (p) =>
                    plainly(del(BANK_ACCOUNT_PATH, p)),
                  );
                  setChanged({ a: null });
                  setRemoving(false);
                }, "Bank account taken off")
              }
            >
              Take it off
            </button>
            <button type="button" onClick={() => setRemoving(false)}>
              Keep it
            </button>
          </div>
          {step.modal}
        </Modal>
      )}
    </section>
  );
}

/** Set or change the bank account: the bank (the banks the business pays
 * to), the number and the name as the bank shows it, saved once the owner
 * confirms it is them. */
function BankAccountSheet({
  saved,
  onClose,
  onSaved,
}: {
  saved: BusinessBankAccount | null;
  onClose: () => void;
  onSaved: (a: BusinessBankAccount) => void;
}) {
  const [f, setF] = useState<BankAccountForm>(() => bankAccountForm(saved));
  const [list, setList] = useState<BankList | null>();
  const onList = useCallback((l: BankList | null) => setList(l), []);
  const [tried, setTried] = useState(false);
  const step = useStepUp();
  const act = useAction();
  const set = (patch: Partial<BankAccountForm>) =>
    setF((cur) => ({ ...cur, ...patch }));
  const problem = tried ? bankAccountProblem(f) : null;
  return (
    <Modal title="Your bank account" onClose={onClose} hold={act.busy}>
      <form
        className="stack"
        noValidate
        aria-label="Your bank account"
        data-testid="bank-account-form"
        onSubmit={(e) => {
          e.preventDefault();
          setTried(true);
          if (bankAccountProblem(f)) return;
          const body = bankAccountRequest(f, list);
          void act.run(async () => {
            const r = await step.request("Save your bank account", (p) =>
              plainly(
                put<{ bank_account: BusinessBankAccount }>(BANK_ACCOUNT_PATH, {
                  ...body,
                  ...p,
                }),
              ),
            );
            onSaved(r.bank_account);
          }, "Bank account saved");
        }}
      >
        <BankPicker
          label="Bank"
          value={f.bank}
          onChange={(b) => set({ bank: b })}
          account={f.number}
          onList={onList}
        />
        <Field label="Account number">
          <input
            inputMode="numeric"
            autoComplete="off"
            maxLength={13}
            value={f.number}
            onChange={(e) => set({ number: e.target.value })}
            data-testid="bank-account-number"
          />
        </Field>
        <Field
          label="Account name"
          hint="As your bank shows it. Where your payments connection can ask the bank, the bank's own name is kept."
        >
          <input
            maxLength={200}
            autoComplete="off"
            value={f.name}
            onChange={(e) => set({ name: e.target.value })}
            data-testid="bank-account-name"
          />
        </Field>
        {problem && (
          <p className="error" role="alert" data-testid="bank-account-problem">
            {problem.words}
          </p>
        )}
        <p className="notice">
          Shown on your invoices (page, PDF and chat) while no payments
          connection or Taskiem wallet takes them. Changing it needs your
          passkey.
        </p>
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button
            type="submit"
            className="primary"
            disabled={act.busy}
            data-testid="bank-account-save"
          >
            {act.busy ? "Saving…" : "Save with passkey"}
          </button>
          <button type="button" onClick={onClose} disabled={act.busy}>
            Cancel
          </button>
        </div>
      </form>
      {step.modal}
    </Modal>
  );
}

/** How long customers have to pay a notebook debt ("Ada owes 5,000" in chat), and dating the open ones by it. */
function CreditTerms({ saved: initial }: { saved: InvoiceSettings }) {
  const { can } = useAuth();
  const manage = can("invoice.manage");
  const [saved, setSaved] = useState(initial);
  const start = creditChoice(initial.credit_days, !!initial.credit_terms_at);
  const [choice, setChoice] = useState(start.choice);
  const [other, setOther] = useState(start.other);
  const [at, setAt] = useState(initial.credit_time ?? "");
  const [timed, setTimed] = useState(!!initial.credit_time);
  const [applyOpen, setApplyOpen] = useState(false);
  const [said, setSaid] = useState("");
  const [tried, setTried] = useState(false);
  const act = useAction();
  const problem = creditProblem(choice, other) ?? (choice !== "none" && timed && !at ? "Give the time, or choose End of the day." : null);
  const due = creditDueLine(choice, other, timed ? at : "");
  return (
    <form
      className="card"
      noValidate
      aria-labelledby="credit-terms-h"
      data-testid="credit-terms"
      onSubmit={(e) => {
        e.preventDefault();
        setTried(true);
        if (problem || !manage) return;
        void act.run(async () => {
          const r = await plainly(put<{ settings: InvoiceSettings; applied: number }>(CREDIT_TERMS_PATH, creditRequest(choice, other, applyOpen, timed ? at : "")));
          setSaved(r.settings);
          setSaid(applyOpen ? `${r.applied} open ${r.applied === 1 ? "debt" : "debts"} now follow these terms.` : "");
          setApplyOpen(false);
          setTried(false);
        }, "Credit terms saved");
      }}
    >
      <h2 id="credit-terms-h">Credit terms</h2>
      <p className="hint">
        How long customers have to pay a debt you write down in chat. Now:{" "}
        {creditTermsWords(saved)}
      </p>
      <fieldset disabled={!manage} className="sf-choices">
        <legend>Customers have</legend>
        {CREDIT_CHOICES.map((c) => (
          <label className="row" key={c.value}>
            <input type="radio" name="credit-terms" checked={choice === c.value} onChange={() => setChoice(c.value)} />
            <span>{c.label}</span>
          </label>
        ))}
        {choice === "other" && (
          <Field label="Days">
            <input type="number" inputMode="numeric" min={1} max={365} step={1} value={other} onChange={(e) => setOther(e.target.value)} />
          </Field>
        )}
      </fieldset>
      {choice !== "none" && (
        <fieldset disabled={!manage} className="sf-choices">
          <legend>Due by</legend>
          <label className="row">
            <input type="radio" name="credit-due-by" checked={!timed} onChange={() => setTimed(false)} />
            <span>End of the day</span>
          </label>
          <label className="row">
            <input
              type="radio"
              name="credit-due-by"
              checked={timed}
              onChange={() => {
                setTimed(true);
                if (!at) setAt(DUE_TIME_FIRST);
              }}
            />
            <span>A time</span>
          </label>
          {timed && (
            <Field label="Time (Lagos)">
              <input type="time" value={at} onChange={(e) => setAt(e.target.value)} />
            </Field>
          )}
          {due && (
            <p className="hint" data-testid="credit-due">
              {due}
            </p>
          )}
        </fieldset>
      )}
      <fieldset disabled={!manage} className="sf-choices">
        <label className="row">
          <input type="checkbox" checked={applyOpen} onChange={(e) => setApplyOpen(e.target.checked)} />
          <span>
            Change open debts too <span className="hint">Each from the day it was recorded.</span>
          </span>
        </label>
      </fieldset>
      {tried && problem && (
        <div className="error" role="alert">
          {problem}
        </div>
      )}
      <div role="status">{said && <div className="notice">{said}</div>}</div>
      <ErrorBox error={act.error} />
      {manage && (
        <button type="submit" className="primary" disabled={act.busy}>
          Save credit terms
        </button>
      )}
    </form>
  );
}

function SettingsEditor({ saved: initial }: { saved: InvoiceSettings }) {
  const { can } = useAuth();
  const manage = can("invoice.manage");
  const [saved, setSaved] = useState(initial);
  const [form, setForm] = useState<SettingsForm>(() => settingsForm(initial));
  const [tried, setTried] = useState(false);
  const act = useAction();
  const set = (patch: Partial<SettingsForm>) =>
    setForm((f) => ({ ...f, ...patch }));
  const problem = settingsProblem(form, saved);
  return (
    <form
      className="card"
      noValidate
      onSubmit={(e) => {
        e.preventDefault();
        setTried(true);
        if (problem || !manage) return;
        void act.run(async () => {
          const s = await plainly(
            put<InvoiceSettings>(
              "/v1/invoice-settings",
              settingsRequest(form, saved, await get<InvoiceSettings>("/v1/invoice-settings")),
            ),
          );
          setSaved(s);
          setForm(settingsForm(s));
          setTried(false);
        }, "Settings saved");
      }}
    >
      {!manage && (
        <p className="hint">
          You can see these settings. Someone who manages invoices can change
          them.
        </p>
      )}
      <fieldset disabled={!manage} className="sf-choices">
        <div className="row">
          <Field
            label="Number prefix"
            hint="Up to 12 letters, digits, -, _ or /."
          >
            <input
              value={form.prefix}
              maxLength={INVOICE_LIMITS.prefix}
              onChange={(e) => set({ prefix: e.target.value })}
            />
          </Field>
          <Field
            label="Next number"
            hint={`Can move forward, never back, so no number is given twice. The next invoice is ${numberPreview(form.prefix, Number(form.nextNumber))}.`}
          >
            <input
              type="number"
              inputMode="numeric"
              min={saved.next_number}
              step={1}
              value={form.nextNumber}
              onChange={(e) => set({ nextNumber: e.target.value })}
            />
          </Field>
        </div>
        <Field
          label="Payments connection"
          hint="The connection (Paystack, Flutterwave, OPay, …) that takes payments for invoices."
        >
          <input
            value={form.connection}
            placeholder="main"
            onChange={(e) => set({ connection: e.target.value })}
          />
        </Field>
        <fieldset className="sf-choices">
          <legend>Who pays the transfer fee</legend>
          {FEE_CHOICES.map((c) => (
            <label className="row" key={c.value}>
              <input
                type="radio"
                name="settings-fee"
                checked={form.feePaidBy === c.value}
                onChange={() => set({ feePaidBy: c.value })}
              />
              <span>
                {c.label} <span className="hint">{c.help}</span>
              </span>
            </label>
          ))}
        </fieldset>
        <label className="row">
          <input
            type="checkbox"
            checked={form.partPayments}
            onChange={(e) => set({ partPayments: e.target.checked })}
          />
          <span>Customers may pay part of an invoice</span>
        </label>
        <label className="row">
          <input
            type="checkbox"
            checked={form.autoMatch}
            onChange={(e) => set({ autoMatch: e.target.checked })}
          />
          <span>
            Match strong suggestions automatically{" "}
            <span className="hint">
              Off by default. A payment that clearly fits one invoice is matched
              without asking; each automatic match lists its reasons on the
              invoice and can be undone there.
            </span>
          </span>
        </label>
      </fieldset>
      {tried && problem && (
        <div className="error" role="alert">
          {problem}
        </div>
      )}
      <ErrorBox error={act.error} />
      {manage && (
        <button type="submit" className="primary" disabled={act.busy}>
          Save settings
        </button>
      )}
    </form>
  );
}

/** A linked buyer's query on this invoice (business links): money that
 * does not name it is not counted towards it until the query is settled. */
function SettleQuery({
  number,
  onDone,
}: {
  number: string;
  onDone: () => void;
}) {
  const { can } = useAuth();
  const [how, setHow] = useState<"as_it_stands" | "discount">("as_it_stands");
  const [amount, setAmount] = useState("");
  const [note, setNote] = useState("");
  const act = useAction();
  const kobo = toKobo(amount);
  const ready =
    how === "as_it_stands" ||
    (!!kobo && kobo > 0 && note.trim() !== "" && note.trim().length <= INVOICE_LIMITS.voided);
  return (
    <section
      className="card"
      aria-labelledby="inv-query"
      data-testid="invoice-query"
    >
      <h2 id="inv-query">Queried by the customer</h2>
      <p className="hint">
        Money that does not name this invoice is not counted towards it until
        you settle the query. Their reason is in your conversation with them,
        below.
      </p>
      <ErrorBox error={act.error} />
      {can("invoice.manage") && (
        <>
          <fieldset className="choice">
            <legend>How do you settle it?</legend>
            <label className="inline">
              <input
                type="radio"
                name="settle-how"
                checked={how === "as_it_stands"}
                onChange={() => setHow("as_it_stands")}
              />
              The invoice stands as it is
            </label>
            <label className="inline">
              <input
                type="radio"
                name="settle-how"
                checked={how === "discount"}
                onChange={() => setHow("discount")}
              />
              Take an amount off
            </label>
          </fieldset>
          {how === "discount" && (
            <Field label="Amount off (₦)">
              <input
                inputMode="decimal"
                value={amount}
                placeholder="9,000"
                onChange={(e) => setAmount(e.target.value)}
              />
            </Field>
          )}
          <Field
            label={how === "discount" ? "Why" : "What you tell them"}
            hint={
              how === "discount"
                ? "Shown on the invoice, and to them."
                : "Optional."
            }
          >
            <input
              value={note}
              maxLength={how === "discount" ? INVOICE_LIMITS.voided : 500}
              onChange={(e) => setNote(e.target.value)}
            />
          </Field>
          <button
            type="button"
            className="primary"
            disabled={act.busy || !ready}
            onClick={() =>
              void act.run(
                async () => (
                  await post(
                    invoicePath(number, "/settle-query"),
                    how === "discount"
                      ? { how, amount_kobo: kobo, note: note.trim() }
                      : { how, note: note.trim() },
                  ),
                  onDone()
                ),
                "Query settled",
              )
            }
          >
            Settle the query
          </button>
        </>
      )}
    </section>
  );
}
