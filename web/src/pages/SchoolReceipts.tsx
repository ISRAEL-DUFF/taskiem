import { useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { get, postOnce } from "../api";
import { useAuth } from "../auth";
import { RowTable } from "../frame";
import { useMediaQuery } from "../kit";
import { COLUMNS_FROM } from "../lib/frame";
import { EmptyState, ErrorBox, Modal, PageHeader, Skeleton, fmtTime, useAction, useLoad, Row } from "../ui";
import { naira, newRequestKey } from "../lib/invoices";
import { sentLine, type FamilySent } from "../lib/schoolFamily";
import { schoolAccess } from "../lib/schools";
import { paidWhen, receiptHow, receiptPDF, receiptQuery, receiptStatus, type Receipt } from "../lib/schoolPayments";
import { SchoolTabs } from "./Schools";

// Schools > Receipts (docs/spec/schools.md 9, B5; docs/schools.md#receipts):
// every receipt issued, found by number, opened as PDF, voided ones
// marked; and the receipts of one student or one invoice on their pages.

/** Schools > Receipts: the latest receipts, a search by number, each with its PDF and state. */
export function SchoolReceiptsPage() {
  const { me } = useAuth();
  const [params, setParams] = useSearchParams();
  const number = params.get("number") ?? "";
  const [typed, setTyped] = useState(number);
  const list = useLoad(() => get<{ receipts: Receipt[] }>(`/v1/schools/receipts${number ? `?number=${encodeURIComponent(number)}` : ""}`), [number]);
  if (!me?.schools) return <PageHeader title="Receipts" />;
  return (
    <>
      <PageHeader
        title="Receipts"
        description="A receipt for every payment counted towards a term's fees, numbered per term. One whose payment was undone is voided, never deleted; the QR code on each opens a page that says whether it stands."
      />
      <SchoolTabs />
      <section className="card" aria-labelledby="find-receipt">
        <h2 id="find-receipt" style={{ marginTop: 0 }}>
          Find a receipt
        </h2>
        <p className="hint">Type the receipt's number, only its last figures, or a student's whole admission number.</p>
        <form
          className="row find-one"
          aria-label="Find a receipt"
          onSubmit={(e) => {
            e.preventDefault();
            const q = receiptQuery(typed);
            setParams(q ? { number: q } : {});
          }}
        >
          <input aria-label="Receipt number" value={typed} onChange={(e) => setTyped(e.target.value)} placeholder="RCT-2026T1-0079, 79 or GCA/001" />
          <button type="submit" style={{ flex: "0 0 auto" }}>
            Find
          </button>
          {number && (
            <button
              type="button"
              style={{ flex: "0 0 auto" }}
              onClick={() => {
                setTyped("");
                setParams({});
              }}
            >
              Show the latest
            </button>
          )}
        </form>
      </section>
      <section className="card" aria-labelledby="receipts-heading">
        <h2 id="receipts-heading" style={{ marginTop: 0 }}>
          {number ? `Receipts for ${number}` : "Latest receipts"}
        </h2>
        <ErrorBox error={list.error} />
        {!list.data && !list.error && <Skeleton rows={3} />}
        {list.data && list.data.receipts.length === 0 && (
          <EmptyState icon="schools">{number ? `No receipt has the number ${number}, and no student with that admission number has one.` : "No receipts yet. One is issued the moment a payment is counted towards a term invoice."}</EmptyState>
        )}
        {list.data && list.data.receipts.length > 0 && <ReceiptTable receipts={list.data.receipts} />}
      </section>
    </>
  );
}

/** Receipts as rows: number, student, amount, date, invoice, state, the PDF. */
export function ReceiptTable({ receipts, student }: { receipts: Receipt[]; student?: boolean }) {
  const wide = useMediaQuery(COLUMNS_FROM);
  if (wide && !student)
    return (
      <RowTable
        caption="Receipts"
        first="Receipt"
        cols={[{ label: "Student" }, { label: "Paid" }, { label: "Invoice" }, { label: "Amount", num: true }, { label: "Left after it", num: true, under: 860 }, { label: "Status" }, { label: "PDF" }]}
        rows={receipts.map((r) => {
          const st = receiptStatus(r);
          return {
            id: r.id,
            title: <span className="nowrap">{r.number}</span>,
            testid: "receipt",
            attrs: { "data-voided": String(r.voided) },
            cells: [
              <>
                <Link to={`/schools/students/${encodeURIComponent(r.student_id)}`} className="nowrap">
                  {r.admission_number}
                </Link>
                <span className="block">
                  {r.name} · {r.class}
                </span>
              </>,
              <>
                {paidWhen(r.paid_at, fmtTime)}
                <span className="block">{receiptHow(r.how)}</span>
              </>,
              <>
                <Link to={`/invoices/${encodeURIComponent(r.invoice_id)}`} className="nowrap">
                  {r.invoice_number}
                </Link>
                <span className="block">{r.term}</span>
              </>,
              <>
                {naira(r.amount_kobo)}
                {/* A narrow table has no column for what is left. */}
                <span className="block then-860">{r.balance_after_kobo === 0 ? "Paid in full" : `${naira(r.balance_after_kobo)} left`}</span>
              </>,
              r.balance_after_kobo === 0 ? "Paid in full" : naira(r.balance_after_kobo),
              <>
                <span className={`badge sf-status ${st.tone}`}>{st.label}</span>
                {r.voided && r.void_reason && <span className="block">{r.void_reason}</span>}
              </>,
              <>
                <a href={receiptPDF(r)} className="nowrap tap-link" target="_blank" rel="noopener" aria-label={`Open PDF of receipt ${r.number}`}>
                  Open PDF
                </a>
                <SendAgain receipt={r} />
              </>,
            ],
          };
        })}
      />
    );
  return (
    <ul className="items" aria-label="Receipts">
      {receipts.map((r) => {
        const st = receiptStatus(r);
        return (
          <Row
            key={r.id}
            testid="receipt"
            attrs={{ "data-voided": String(r.voided) }}
            icon="invoices"
            tone={r.voided ? "muted" : "ok"}
            title={r.number}
            side={<span className="item-figure">{naira(r.amount_kobo)}</span>}
            sub={
              <>
                <span className="sub">
                  {receiptHow(r.how)} · paid {paidWhen(r.paid_at, fmtTime)} · {r.balance_after_kobo === 0 ? "paid in full after it" : `${naira(r.balance_after_kobo)} left after it`}
                </span>
                <span className="sub">
                  {!student && (
                    <>
                      <Link to={`/schools/students/${encodeURIComponent(r.student_id)}`}>{r.admission_number}</Link> {r.name} · {r.class} ·{" "}
                    </>
                  )}
                  <Link to={`/invoices/${encodeURIComponent(r.invoice_id)}`}>{r.invoice_number}</Link> · {r.term}
                </span>
                <span className="item-tag">
                  <span className={`badge sf-status ${st.tone}`}>
                    {st.label}
                  </span>
                  {r.voided && r.void_reason && <span>{r.void_reason}</span>}
                </span>
              </>
            }
          >
            <a className="button" href={receiptPDF(r)} target="_blank" rel="noopener" aria-label={`Open PDF of receipt ${r.number}`}>
              Open PDF
            </a>
            <SendAgain receipt={r} />
          </Row>
        );
      })}
    </ul>
  );
}

/** Send the receipt again, asked first: to the one family it is for (POST /v1/schools/receipts/{id}/send). */
function SendAgain({ receipt: r }: { receipt: Receipt }) {
  const { can } = useAuth();
  // One key for one asking: pressed twice, or tried again, it goes once.
  const [key, setKey] = useState("");
  const [sent, setSent] = useState<FamilySent>();
  const act = useAction();
  if (r.voided || !schoolAccess(can).manage) return null;
  const close = () => {
    setKey("");
    setSent(undefined);
    act.clear();
  };
  return (
    <>
      <button type="button" className="secondary" onClick={() => setKey(newRequestKey())} aria-label={`Send the receipt again: ${r.number}`}>
        Send the receipt again
      </button>
      {key && (
        <Modal title={`Send receipt ${r.number} again?`} onClose={close}>
          {sent ? (
            <p role="status" data-testid="receipt-sent">
              {sentLine(sent).replace(" Copy the link below to pass it on.", "")}
            </p>
          ) : (
            <p>
              One family gets it: {r.admission_number}&apos;s guardians, on WhatsApp or Telegram where they get the school&apos;s messages there, otherwise by SMS.
            </p>
          )}
          <ErrorBox error={act.error} />
          <div className="row-actions">
            {!sent && (
              <button type="button" className="primary" disabled={act.busy} onClick={() => void act.run(async () => setSent(await postOnce<FamilySent>(`/v1/schools/receipts/${encodeURIComponent(r.id)}/send`, key)), false)}>
                Send it
              </button>
            )}
            <button type="button" onClick={close}>
              {sent ? "Close" : "Cancel"}
            </button>
          </div>
        </Modal>
      )}
    </>
  );
}

/** A student's receipts, on their page. */
export function StudentReceiptsPanel({ studentID }: { studentID: string }) {
  const list = useLoad(() => get<{ receipts: Receipt[] }>(`/v1/schools/receipts?student=${encodeURIComponent(studentID)}`), [studentID]);
  return (
    <section className="card" aria-labelledby="student-receipts">
      <div className="toolbar">
        <h2 id="student-receipts" style={{ margin: 0 }} className="grow">
          Receipts
        </h2>
        <Link to={`/schools/payments?student=${encodeURIComponent(studentID)}`}>Post a payment</Link>
      </div>
      <ErrorBox error={list.error} />
      {!list.data && !list.error && <Skeleton rows={2} />}
      {list.data && list.data.receipts.length === 0 && <p className="hint">No receipts yet. One is issued for every payment counted towards the student's term invoices.</p>}
      {list.data && list.data.receipts.length > 0 && <ReceiptTable receipts={list.data.receipts} student />}
    </section>
  );
}
