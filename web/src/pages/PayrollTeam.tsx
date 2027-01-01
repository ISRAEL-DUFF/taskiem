// Staff and pay from Taskiem (P4b-2, docs/spec/chat-pay-people.md):
// Payroll → Team, Payroll → Account changes and My pay. Payrolla keeps the
// pay and the accounts; these screens read it when they open. An account
// number is typed here and goes to Payrolla once; a code goes to Payrolla
// once and is kept nowhere.

import { useEffect, useRef, useState, type ReactNode } from "react";
import { Link, Route, Routes, useSearchParams } from "react-router-dom";
import { ApiError, get, patch, post } from "../api";
import { useAuth } from "../auth";
import { EmptyState, ErrorBox, Field, Modal, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";
import { dateLabel, naira } from "../lib/invoices";
import { Face, RowTable, Split, useSplit } from "../frame";
import { codeDigits, newKey, saveKey } from "../lib/payroll";
import { MyPayslipPage, MyPayslips } from "./Payslip";
import { useChatLive } from "./ChatLive";
import {
  NEW_CODE,
  addBody,
  addFromName,
  addProblem,
  addedWords,
  bankLine,
  changeBody,
  changeFormOf,
  emptyAdd,
  fromWords,
  isAccountNumber,
  accountDigits,
  bankChangeDecided,
  bankChangeElsewhere,
  masked,
  memberSub,
  splitName,
  viaWords,
  onPayrollWords,
  type AddCalls,
  type AddForm,
  type BankChange,
  type BankChangesView,
  type MyCodeSent,
  type MyPay,
  type PayrollBank,
  type TeamMember,
  type TeamStaff,
  type TeamView,
} from "../lib/payrollteam";

function Crumbs() {
  return (
    <p className="crumbs">
      <Link to="/payroll" aria-label="Back to Payroll">
        Payroll
      </Link>
    </p>
  );
}

/** The bank picker and the account number, shared by every form that
 * takes a salary account. */
function AccountFields({
  bankCode,
  account,
  onBank,
  onAccount,
  calls = signedIn,
}: {
  bankCode: string;
  account: string;
  onBank: (c: string) => void;
  onAccount: (a: string) => void;
  calls?: AddCalls;
}) {
  const banks = useLoad(() => calls.banks(), [calls]);
  return (
    <>
      <Field label="Bank">
        <select value={bankCode} onChange={(e) => onBank(e.target.value)} data-testid="payroll-bank">
          <option value="">Choose the bank</option>
          {(banks.data?.banks ?? []).map((b) => (
            <option key={b.code} value={b.code}>
              {b.name}
            </option>
          ))}
        </select>
      </Field>
      <Field label="Account number">
        <input inputMode="numeric" maxLength={13} value={account} onChange={(e) => onAccount(e.target.value)} data-testid="payroll-account" />
      </Field>
    </>
  );
}

/** The bank's name for an account, shown large before it is saved. */
function NameCheck({ bankCode, account, calls = signedIn }: { bankCode: string; account: string; calls?: AddCalls }) {
  const [shown, setShown] = useState<{ checked: boolean; account_name?: string; words?: string }>();
  const check = useAction();
  useEffect(() => setShown(undefined), [bankCode, account]);
  const ready = !!bankCode && isAccountNumber(account);
  return (
    <div data-testid="payroll-name-check">
      {shown?.checked && (
        <div className="notice" role="status">
          <span className="hint">The bank's name for this account</span>
          <p className="hero-amount" style={{ margin: 0, fontSize: "1.4rem" }} data-testid="payroll-account-name">
            {shown.account_name}
          </p>
        </div>
      )}
      {shown && !shown.checked && (
        <p className="hint" role="status">
          {shown.words}
        </p>
      )}
      <ErrorBox error={check.error} />
      {!shown && (
        <button
          type="button"
          className="small"
          disabled={!ready || check.busy}
          data-testid="payroll-check-account"
          onClick={() =>
            void check.run(async () => {
              setShown(await calls.check({ bank_code: bankCode, account_number: accountDigits(account) }));
            }, false)
          }
        >
          {check.busy ? "Checking…" : "Check the account"}
        </button>
      )}
    </div>
  );
}

/** The Add someone form's calls as the signed-in person. */
const signedIn: AddCalls = {
  banks: () => get<{ banks: PayrollBank[] }>("/v1/payroll/banks"),
  check: (body) => post("/v1/payroll/name-check", body),
  add: (body) => post<{ employee: TeamMember }>("/v1/payroll/team", body),
};

/** A sheet over the page, or (bare: the Telegram Mini App, a page of its
 * own) the page itself. */
function Frame({ bare, title, onClose, children }: { bare?: boolean; title: string; onClose: () => void; children: ReactNode }) {
  if (!bare)
    return (
      <Modal title={title} onClose={onClose}>
        {children}
      </Modal>
    );
  return (
    <div className="login card">
      <h1>{title}</h1>
      {children}
    </div>
  );
}

/** The monthly pay's basic, housing and transport, behind a button until
 * they are wanted: tax and pension are worked out from them. */
function PartsFields({ f, set, open, onOpen }: { f: { basic: string; housing: string; transport: string }; set: (k: "basic" | "housing" | "transport") => (e: { target: { value: string } }) => void; open: boolean; onOpen: () => void }) {
  if (!open)
    return (
      <button type="button" className="quiet small" onClick={onOpen} data-testid="payroll-parts">
        Split into basic, housing and transport
      </button>
    );
  return (
    <>
      <Field label="Basic (₦)">
        <input inputMode="decimal" value={f.basic} onChange={set("basic")} data-testid="payroll-basic" />
      </Field>
      <Field label="Housing (₦)">
        <input inputMode="decimal" value={f.housing} onChange={set("housing")} />
      </Field>
      <Field label="Transport (₦)">
        <input inputMode="decimal" value={f.transport} onChange={set("transport")} />
      </Field>
    </>
  );
}

/** Add someone (payroll.prepare), from a staff member when one is given,
 * or from a name said in the chat (name). From the chat's card (card),
 * saving it makes the card the done card. */
export function AddSheet({
  from,
  name,
  card,
  calls = signedIn,
  bare,
  onClose,
  onAdded,
}: {
  from?: TeamStaff;
  name?: string;
  card?: string;
  calls?: AddCalls;
  bare?: boolean;
  onClose: () => void;
  onAdded: (m?: TeamMember) => void;
}) {
  const [f, setF] = useState<AddForm>(() => {
    if (!from) return name ? addFromName(name) : emptyAdd();
    const n = splitName(from.name);
    return { ...emptyAdd(), first: n.first, last: n.last, email: from.email ?? "", phone: from.phone ?? "", staffUser: from.user_id };
  });
  const [keyOf] = useState(saveKey);
  const [parts, setParts] = useState(false);
  const [done, setDone] = useState<TeamMember>();
  const save = useAction();
  const set = (k: keyof AddForm) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });
  const problem = addProblem(f);
  const who = from?.name || name;
  if (done)
    return (
      <Frame bare={bare} title="Added to payroll" onClose={() => onAdded(done)}>
        <p role="status" data-testid="payroll-added">
          {done.name} is in Payrolla. They're paid into:
        </p>
        <p className="hero-amount" style={{ fontSize: "1.4rem", margin: 0 }} data-testid="payroll-added-account">
          {done.bank?.account_name}
        </p>
        <p className="hint">{bankLine(done.bank)}</p>
        {bare ? (
          <p className="hint" data-testid="payroll-added-back">
            Taskiem says so in your chat. You can close this now.
          </p>
        ) : (
          <div className="toolbar">
            <button type="button" className="primary" onClick={() => onAdded(done)} data-testid="payroll-added-done">
              Done
            </button>
          </div>
        )}
      </Frame>
    );
  return (
    <Frame bare={bare} title={who ? `Add ${who} to payroll` : "Add someone to payroll"} onClose={onClose}>
      {from?.on_payroll && (
        <div className="warning" role="note" data-testid="payroll-add-looks-like">
          {onPayrollWords(from.on_payroll)} Don't add them again.
        </div>
      )}
      <Field label="First name">
        <input value={f.first} maxLength={80} onChange={set("first")} data-testid="payroll-first" />
      </Field>
      <Field label="Last name">
        <input value={f.last} maxLength={80} onChange={set("last")} data-testid="payroll-last" />
      </Field>
      <Field label="Phone" hint="A phone or an email is needed, for their payslip.">
        <input type="tel" value={f.phone} onChange={set("phone")} data-testid="payroll-phone" />
      </Field>
      <Field label="Email">
        <input type="email" value={f.email} onChange={set("email")} data-testid="payroll-email" />
      </Field>
      <Field label="Start date">
        <input type="date" value={f.start} onChange={set("start")} data-testid="payroll-start" />
      </Field>
      <Field label="Department">
        <input value={f.department} maxLength={80} onChange={set("department")} data-testid="payroll-department" />
      </Field>
      <Field label="Monthly pay (₦)">
        <input inputMode="decimal" value={f.gross} onChange={set("gross")} data-testid="payroll-gross" />
      </Field>
      <PartsFields f={f} set={set} open={parts} onOpen={() => setParts(true)} />
      <label className="batch-pick">
        <input type="checkbox" checked={f.pensionable} onChange={(e) => setF({ ...f, pensionable: e.target.checked })} /> Pension is taken from this pay
      </label>
      <AccountFields calls={calls} bankCode={f.bankCode} account={f.account} onBank={(c) => setF({ ...f, bankCode: c })} onAccount={(a) => setF({ ...f, account: a })} />
      <NameCheck calls={calls} bankCode={f.bankCode} account={f.account} />
      {problem && <p className="hint">{problem}</p>}
      <ErrorBox error={save.error} />
      <div className="toolbar">
        <button
          type="button"
          className="primary"
          disabled={!!problem || save.busy}
          data-testid="payroll-add-save"
          onClick={() =>
            void save.run(async () => {
              const r = await calls.add({ ...addBody(f, keyOf(f)), ...(card ? { card } : {}) });
              setDone(r.employee);
            }, false)
          }
        >
          {save.busy ? "Adding…" : "Add to payroll"}
        </button>
        {!bare && (
          <button type="button" onClick={onClose}>
            Cancel
          </button>
        )}
      </div>
    </Frame>
  );
}

/** The chat's Add someone card ("add musa to payroll", payroll.prepare):
 * Add to payroll opens the form over the chat, filled in from the staff
 * member; saved, it is the done card, drawn from Payrolla now ("Added
 * Musa Bello — Access Bank ••2222"). The card keeps no pay or account. */
export function PayrollAddCard({ id, staff, name, employee }: { id: string; staff: string; name: string; employee?: string }) {
  const [added, setAdded] = useState(employee);
  const [member, setMember] = useState<TeamMember>();
  const [sheet, setSheet] = useState<{ from?: TeamStaff }>();
  const open = useAction();
  const view = useLoad(
    async () => (added && !member ? (await get<{ employee: TeamMember }>(`/v1/payroll/team/${encodeURIComponent(added)}`)).employee : undefined),
    [added, member],
  );
  const shown = member ?? view.data;
  if (added)
    return (
      <section className="card payroll-card" aria-label={`${name} added to payroll`} data-testid="payroll-add-card">
        <h3>Added to payroll</h3>
        {!shown && !view.error && <Skeleton rows={1} label="Loading…" />}
        {!!view.error && <p className="hint">You can't see the team here.</p>}
        {shown && (
          <p className="sub" data-testid="payroll-add-card-done">
            {addedWords(shown)}
          </p>
        )}
      </section>
    );
  return (
    <section className="card payroll-card" aria-label={`Add ${name} to payroll`} data-testid="payroll-add-card">
      <h3>Add {name} to payroll</h3>
      <p className="sub">Their pay and bank account go in a form. The bank checks the account, and you see the name on it.</p>
      <ErrorBox error={open.error} />
      <div className="toolbar">
        <button
          type="button"
          className="small primary"
          disabled={open.busy}
          data-testid="payroll-add-card-open"
          onClick={() =>
            void open.run(async () => {
              // Filled in from the staff member, as Team has them now.
              if (staff === "new") return setSheet({});
              const team = await get<TeamView>("/v1/payroll/team");
              setSheet({ from: team.staff.find((s) => s.user_id === staff) });
            }, false)
          }
        >
          Add to payroll
        </button>
      </div>
      {sheet && (
        <AddSheet
          from={sheet.from}
          name={name}
          card={id}
          onClose={() => setSheet(undefined)}
          onAdded={(m) => {
            setSheet(undefined);
            if (!m) return;
            setMember(m);
            setAdded(m.id);
          }}
        />
      )}
    </section>
  );
}

/** Change someone's details or pay (payroll.prepare). */
function ChangeSheet({ m, onClose, onDone }: { m: TeamMember; onClose: () => void; onDone: (words?: string) => void }) {
  const [f, setF] = useState(() => changeFormOf(m));
  const [keyOf] = useState(saveKey);
  const [parts, setParts] = useState(() => !!(f.basic || f.housing || f.transport));
  const save = useAction();
  const body = changeBody(m, f, "");
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });
  return (
    <Modal title={`Change ${m.name}`} onClose={onClose}>
      <Field label="First name">
        <input value={f.first} onChange={set("first")} />
      </Field>
      <Field label="Last name">
        <input value={f.last} onChange={set("last")} />
      </Field>
      <Field label="Email">
        <input type="email" value={f.email} onChange={set("email")} />
      </Field>
      <Field label="Department">
        <input value={f.department} onChange={set("department")} data-testid="payroll-change-department" />
      </Field>
      <Field label="Monthly pay (₦)">
        <input inputMode="decimal" value={f.gross} onChange={set("gross")} data-testid="payroll-change-gross" />
      </Field>
      <PartsFields f={f} set={set} open={parts} onOpen={() => setParts(true)} />
      {m.pay && (
        <label className="batch-pick">
          <input type="checkbox" checked={f.pensionable} onChange={(e) => setF({ ...f, pensionable: e.target.checked })} data-testid="payroll-change-pension" /> Pension is taken from this pay
        </label>
      )}
      <Field label="New pay starts" hint={fromWords(f.from)}>
        <input type="date" value={f.from} onChange={set("from")} data-testid="payroll-change-from" />
      </Field>
      <p className="hint">
        Phone: {m.phone || "none"}. A phone number is changed in Payrolla. Payrolla keeps no job title.
      </p>
      {typeof body === "string" && <p className="hint">{body}</p>}
      <ErrorBox error={save.error} />
      <div className="toolbar">
        <button
          type="button"
          className="primary"
          disabled={!body || typeof body === "string" || save.busy}
          data-testid="payroll-change-save"
          onClick={() =>
            void save.run(async () => {
              const r = await patch<{ words?: string }>(`/v1/payroll/team/${encodeURIComponent(m.id)}`, changeBody(m, f, keyOf(body)));
              onDone(r.words);
            }, false)
          }
        >
          Save
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

/** A new salary account, held for another approver. */
function BankSheet({ m, onClose, onDone }: { m: TeamMember; onClose: () => void; onDone: (words: string) => void }) {
  const [bankCode, setBank] = useState("");
  const [account, setAccount] = useState("");
  const [keyOf] = useState(saveKey);
  const save = useAction();
  return (
    <Modal title={`New salary account for ${m.name}`} onClose={onClose}>
      <p className="hint">It waits until another approver approves it, or you do if you're the only one. They're paid into {m.bank ? masked(m.bank.last4) : "their current account"} until then.</p>
      <AccountFields bankCode={bankCode} account={account} onBank={setBank} onAccount={setAccount} />
      <NameCheck bankCode={bankCode} account={account} />
      <ErrorBox error={save.error} />
      <div className="toolbar">
        <button
          type="button"
          className="primary"
          disabled={!bankCode || !isAccountNumber(account) || save.busy}
          data-testid="payroll-bank-save"
          onClick={() =>
            void save.run(async () => {
              const r = await post<{ words: string }>(`/v1/payroll/team/${encodeURIComponent(m.id)}/bank`, { key: keyOf([bankCode, accountDigits(account)]), bank_code: bankCode, account_number: accountDigits(account) });
              onDone(r.words);
            }, false)
          }
        >
          Ask for the change
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

/** End someone's employment: today, as Payrolla can't set a last day. */
function EndSheet({ m, onClose, onDone }: { m: TeamMember; onClose: () => void; onDone: (words: string) => void }) {
  const [key] = useState(newKey);
  const end = useAction();
  return (
    <Modal title={`End ${m.name}'s employment?`} onClose={onClose}>
      <div className="warning" role="note">
        This takes effect today. Payrolla can't set a last day. They're left out of payroll worked out from now on.
      </div>
      <ErrorBox error={end.error} />
      <div className="toolbar">
        <button
          type="button"
          className="danger"
          disabled={end.busy}
          data-testid="payroll-end-yes"
          onClick={() =>
            void end.run(async () => {
              const r = await post<{ words: string }>(`/v1/payroll/team/${encodeURIComponent(m.id)}/end`, { key, confirm: "yes" });
              onDone(r.words);
            }, false)
          }
        >
          Yes, end it today
        </button>
        <button type="button" onClick={onClose}>
          Keep them
        </button>
      </div>
    </Modal>
  );
}

type Sheet = { kind: "change" | "bank" | "end"; m: TeamMember } | { kind: "add"; from?: TeamStaff };

/** What can be done with someone on the payroll. */
function MemberActions({ m, onSheet }: { m: TeamMember; onSheet: (s: Sheet) => void }) {
  return (
    <div className="toolbar">
      <button type="button" className="small" onClick={() => onSheet({ kind: "change", m })} data-testid="payroll-change">
        Change<span className="sr-only"> {m.name}</span>
      </button>
      <button type="button" className="small" onClick={() => onSheet({ kind: "bank", m })} data-testid="payroll-new-account">
        New account<span className="sr-only"> for {m.name}</span>
      </button>
      <button type="button" className="small quiet" onClick={() => onSheet({ kind: "end", m })} data-testid="payroll-end">
        End employment<span className="sr-only"> of {m.name}</span>
      </button>
    </div>
  );
}

/** Someone on the payroll, beside the list: what can be done, their pay
 * and the account it goes to. */
function MemberOpen({ m, may, onSheet }: { m: TeamMember; may: boolean; onSheet: (s: Sheet) => void }) {
  const facts: [string, ReactNode][] = [
    ["Phone", m.phone || "None"],
    ["Email", m.email || "None"],
    ["Department", m.department || "None"],
    ...(m.start_date ? ([["Started", dateLabel(m.start_date)]] as [string, string][]) : []),
    ["Paid into", m.bank ? `${m.bank.account_name}, ${bankLine(m.bank)}` : "No account yet"],
    ...(m.staff ? ([["In your staff", <Link to={`/staff/${encodeURIComponent(m.staff.user_id)}`}>{m.staff.name}</Link>]] as [string, ReactNode][]) : []),
  ];
  return (
    <div className="open-one" data-testid="payroll-member-open">
      <h2>{m.name}</h2>
      <p className="open-state">{m.status === "left" ? "Has left" : m.pay ? `${naira(m.pay.gross_kobo)} a month` : "In your Payrolla"}</p>
      {m.waiting_change && (
        <div className="notice" role="note">
          New account waiting for an approver: {m.waiting_change.account_name}, {m.waiting_change.bank} {masked(m.waiting_change.last4)}. <Link to="/payroll/account-changes">Account changes</Link>
        </div>
      )}
      {may && m.status !== "left" && <MemberActions m={m} onSheet={onSheet} />}
      <dl className="kv">
        {facts.map(([k, v]) => (
          <div key={k} style={{ display: "contents" }}>
            <dt>{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}

/** /payroll/team: everyone in Payrolla. */
export function PayrollTeamPage() {
  const { can } = useAuth();
  const view = useLoad(() => get<TeamView>("/v1/payroll/team"), []);
  const [params, setParams] = useSearchParams();
  const [sheet, setSheet] = useState<Sheet>();
  const [said, setSaid] = useState("");
  const d = view.data;
  const addFor = params.get("add");
  const openFor = params.get("employee");
  useEffect(() => {
    // ?employee=<id>, from "Still in Payrolla": they left the business, so
    // ending their employment is what is asked.
    if (!d || !openFor) return;
    const m = d.team.find((x) => x.id === openFor);
    if (m?.status === "left") setSaid(`${m.name} has already left in Payrolla.`);
    else if (m && d.may.prepare) setSheet({ kind: "end", m });
    setParams({}, { replace: true });
  }, [d, openFor, setParams]);
  useEffect(() => {
    if (!d || !addFor) return;
    // ?add=new opens an empty Add someone (the chat's "add … to payroll"
    // for someone not on the staff); ?add=<staff> fills it in from them.
    const st = d.staff.find((s) => s.user_id === addFor);
    if (d.may.prepare && (st || addFor === "new")) setSheet({ kind: "add", from: st });
    setParams({}, { replace: true });
  }, [d, addFor, setParams]);
  const finish = (words?: string) => {
    setSheet(undefined);
    if (words) setSaid(words);
    view.reload();
  };
  const notIn = d && d.may.prepare && d.staff.length > 0 && (
    <section className="card" aria-labelledby="payroll-not-in-h">
      <h2 id="payroll-not-in-h">Staff not in Payrolla</h2>
      <ul className="items" aria-label="Staff not in Payrolla">
        {d.staff.map((s) => (
          <Row key={s.user_id} letter={s.name.charAt(0) || "?"} title={s.name || s.email || "Someone"} testid="payroll-staff-not-in" sub={s.on_payroll && <div className="sub" data-testid="payroll-staff-on-payroll">{onPayrollWords(s.on_payroll)}</div>}>
            <div className="toolbar">
              {s.on_payroll && can("payroll.read") && (
                <Link className="button small" to="/payroll/staff">
                  Staff in Payrolla<span className="sr-only">: link {s.name}</span>
                </Link>
              )}
              {/* The same name may be somebody else; the same phone or email is not. */}
              {(!s.on_payroll || s.on_payroll.by === "name") && (
                <button type="button" className="small" onClick={() => setSheet({ kind: "add", from: s })} data-testid="payroll-add-staff">
                  Add to payroll<span className="sr-only"> {s.name}</span>
                </button>
              )}
            </div>
          </Row>
        ))}
      </ul>
    </section>
  );
  const split = useSplit();
  const openId = params.get("member") ?? "";
  const opened = d?.team.find((m) => m.id === openId);
  return (
    <>
      <Crumbs />
      <PageHeader
        title="Team"
        description="Everyone in your Payrolla, and the account each is paid into."
        actions={
          d?.may.prepare && (
            <button type="button" className="primary" onClick={() => setSheet({ kind: "add" })} data-testid="payroll-add">
              Add someone
            </button>
          )
        }
      />
      {said && (
        <div className="notice" role="status" data-testid="payroll-said">
          {said}
        </div>
      )}
      <ErrorBox error={view.error} />
      {!d && !view.error && <Skeleton rows={4} label="Loading your team…" />}
      {d && d.team.length === 0 && <EmptyState icon="members">No one is in your Payrolla yet.</EmptyState>}
      {split && d && d.team.length > 0 ? (
        <Split
          at={openId}
          label="The open person"
          closed="/payroll/team"
          list={
            <RowTable
              caption="Team"
              first="Name"
              cols={[{ label: "Department", under: 700 }, { label: "Paid into", under: 560 }, { label: "Pay a month", num: true }]}
              rows={d.team.map((m) => ({
                id: m.id,
                to: `/payroll/team?member=${encodeURIComponent(m.id)}`,
                title: m.name,
                sub: [m.status === "left" && "Has left", m.waiting_change && "New account waiting"].filter(Boolean).join(" · ") || m.phone || m.email,
                lead: <Face name={m.name} />,
                current: m.id === openId,
                testid: "payroll-member",
                cells: [m.department || "–", bankLine(m.bank), m.pay ? naira(m.pay.gross_kobo) : "–"],
              }))}
            />
          }
          open={openId && (opened ? <MemberOpen key={opened.id} m={opened} may={d.may.prepare} onSheet={setSheet} /> : <EmptyState icon="members">They are not in your Payrolla any more.</EmptyState>)}
          rest={notIn || undefined}
        />
      ) : (
        <>
          {d && d.team.length > 0 && (
            <ul className="items" aria-label="Team" data-testid="payroll-team">
              {d.team.map((m) => (
                <Row
                  key={m.id}
                  letter={m.name.charAt(0)}
                  tone={m.waiting_change ? "warn" : m.status === "left" ? "muted" : undefined}
                  title={m.name}
                  side={m.pay ? naira(m.pay.gross_kobo) : undefined}
                  sub={
                    <div className="sub">
                      {memberSub(m)}
                      {m.staff ? " · In your staff" : ""}
                    </div>
                  }
                  testid="payroll-member"
                >
                  {d.may.prepare && m.status !== "left" && (
                    <MemberActions m={m} onSheet={setSheet} />
                  )}
                </Row>
              ))}
            </ul>
          )}
          {notIn}
        </>
      )}
      {sheet?.kind === "add" && <AddSheet from={sheet.from} onClose={() => setSheet(undefined)} onAdded={() => finish()} />}
      {sheet?.kind === "change" && <ChangeSheet m={sheet.m} onClose={() => setSheet(undefined)} onDone={finish} />}
      {sheet?.kind === "bank" && <BankSheet m={sheet.m} onClose={() => setSheet(undefined)} onDone={finish} />}
      {sheet?.kind === "end" && <EndSheet m={sheet.m} onClose={() => setSheet(undefined)} onDone={finish} />}
    </>
  );
}

/** Approve a change with the code Payrolla sends the approver. */
function ApproveSheet({ c, onClose, onDone, onDeciding }: { c: BankChange; onClose: () => void; onDone: (words: string) => void; onDeciding: (id?: string) => void }) {
  const [sent, setSent] = useState<{ challenge: { challenge_id: string }; sent_to: string; safer: boolean }>();
  const [code, setCode] = useState("");
  const [needNew, setNeedNew] = useState(false);
  const send = useAction();
  const confirm = useAction();
  const path = `/v1/payroll/bank-changes/${encodeURIComponent(c.id)}`;
  const sendCode = () =>
    void send.run(async () => {
      setNeedNew(false);
      setCode("");
      confirm.clear();
      setSent(await post(`${path}/code`, { key: newKey() }));
    }, false);
  const typed = codeDigits(code);
  return (
    <Modal title={c.employee ? `Approve ${c.employee}’s account change` : "Approve this account change"} onClose={onClose}>
      <p>
        New account: <strong>{c.account_name}</strong>, {c.bank} {masked(c.last4)}. {viaWords(c)}.
      </p>
      {c.mine && <p className="hint">You asked for this. You're the only approver, so you can approve it yourself.</p>}
      {!sent ? (
        <>
          <ErrorBox error={send.error} />
          <div className="toolbar">
            <button type="button" className="primary" disabled={send.busy} onClick={sendCode} data-testid="payroll-approve-send">
              {send.busy ? "Sending…" : "Send me a code"}
            </button>
            <button type="button" onClick={onClose}>
              Cancel
            </button>
          </div>
        </>
      ) : (
        <>
          <p role="status" data-testid="payroll-approve-sent">
            {sent.sent_to} Type it here.
          </p>
          {sent.safer && <p className="hint">A code from an authenticator app is safer: set one up in Payrolla.</p>}
          <Field label="The code from Payrolla">
            <input inputMode="numeric" autoComplete="one-time-code" maxLength={7} value={code} onChange={(e) => setCode(e.target.value.replace(/[^\d ]/g, ""))} data-testid="payroll-approve-code" />
          </Field>
          <ErrorBox error={send.error || confirm.error} />
          <div className="toolbar">
            {!needNew && (
              <button
                type="button"
                className="primary"
                disabled={confirm.busy || typed.length !== 6}
                data-testid="payroll-approve-confirm"
                onClick={() =>
                  void confirm.run(async () => {
                    onDeciding(c.id);
                    try {
                      const r = await post<{ words: string }>(`${path}/approve`, { challenge_id: sent.challenge.challenge_id, code: typed, key: newKey() });
                      onDone(r.words);
                    } catch (e) {
                      if (e instanceof ApiError && NEW_CODE.has(String(e.body.code ?? ""))) setNeedNew(true);
                      throw e;
                    } finally {
                      onDeciding(undefined);
                    }
                  }, false)
                }
              >
                Approve
              </button>
            )}
            <button type="button" className={needNew ? "primary" : "quiet"} disabled={send.busy} onClick={sendCode} data-testid="payroll-approve-resend">
              Send a new code
            </button>
          </div>
        </>
      )}
    </Modal>
  );
}

/** Reject a change with a short note. */
function RejectSheet({ c, onClose, onDone, onDeciding }: { c: BankChange; onClose: () => void; onDone: (words: string) => void; onDeciding: (id?: string) => void }) {
  const [note, setNote] = useState("");
  const [keyOf] = useState(saveKey);
  const go = useAction();
  return (
    <Modal title="Reject this account change?" onClose={onClose}>
      <p>
        {c.employee} stays on their current account. {c.account_name}, {c.bank} {masked(c.last4)} is not used.
      </p>
      <Field label="Why, in a few words (they are told this)">
        <input value={note} maxLength={300} onChange={(e) => setNote(e.target.value)} data-testid="payroll-reject-note" />
      </Field>
      <ErrorBox error={go.error} />
      <div className="toolbar">
        <button
          type="button"
          className="danger"
          disabled={!note.trim() || go.busy}
          data-testid="payroll-reject-yes"
          onClick={() =>
            void go.run(async () => {
              onDeciding(c.id);
              try {
                const r = await post<{ words: string }>(`/v1/payroll/bank-changes/${encodeURIComponent(c.id)}/reject`, { note: note.trim(), key: keyOf(note.trim()) });
                onDone(r.words);
              } finally {
                onDeciding(undefined);
              }
            }, false)
          }
        >
          Reject
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

/** /payroll/account-changes: what is waiting for an approver. */
export function PayrollChangesPage() {
  const view = useLoad(() => get<BankChangesView>("/v1/payroll/bank-changes"), []);
  const [sheet, setSheetState] = useState<{ kind: "approve" | "reject"; c: BankChange }>();
  const [said, setSaid] = useState("");
  // The change whose sheet is open, and the one this page is deciding
  // (its approve or reject on its way, until its answer is handled), as
  // they are now: the stream's event may come before React draws again.
  const open = useRef<string | undefined>(undefined);
  const deciding = useRef<string | undefined>(undefined);
  const setSheet = (s?: { kind: "approve" | "reject"; c: BankChange }) => {
    open.current = s?.c.id;
    setSheetState(s);
  };
  const onDeciding = (id?: string) => {
    deciding.current = id;
  };
  const d = view.data;
  const finish = (words: string) => {
    setSheet(undefined);
    setSaid(words);
    view.reload();
  };
  // Decided elsewhere (another approver, a chat app, Payrolla): the live
  // stream says so, and the list reads them again; a sheet open on that
  // one closes. This page's own decision's echo only reads the list.
  const { subscribe } = useChatLive();
  const reload = view.reload;
  const ids = (d?.changes ?? []).map((c) => c.id).join(" ");
  useEffect(
    () =>
      subscribe((e) => {
        if (!bankChangeDecided(e, ids.split(" "))) return;
        if (bankChangeElsewhere(e, open.current, deciding.current)) {
          open.current = undefined;
          setSheetState(undefined);
          setSaid("This account change was decided elsewhere.");
        }
        reload();
      }),
    [subscribe, reload, ids],
  );
  return (
    <>
      <Crumbs />
      <PageHeader title="Account changes" description="New salary accounts wait here until an approver approves them. Whoever asked can't approve their own, unless they're the only approver." />
      {said && (
        <div className="notice" role="status" data-testid="payroll-said">
          {said}
        </div>
      )}
      <ErrorBox error={view.error} />
      {!d && !view.error && <Skeleton rows={3} label="Loading account changes…" />}
      {d && d.changes.length === 0 && <EmptyState icon="check">No account change is waiting.</EmptyState>}
      {d && d.changes.length > 0 && (
        <ul className="items items-two" aria-label="Account changes waiting" data-testid="payroll-changes">
          {d.changes.map((c) => (
            <Row
              key={c.id}
              letter={(c.employee ?? "?").charAt(0)}
              tone="warn"
              title={c.employee ?? "Someone"}
              sub={
                <div className="sub">
                  {c.account_name}, {c.bank} {masked(c.last4)} · {viaWords(c)}
                </div>
              }
              testid="payroll-change-row"
            >
              {d.may.approve && (
                <div className="toolbar">
                  {c.mine && !c.only_approver ? (
                    <span className="hint">You asked for this, so someone else must approve it.</span>
                  ) : (
                    <button type="button" className="small primary" onClick={() => setSheet({ kind: "approve", c })} data-testid="payroll-change-approve">
                      Approve<span className="sr-only"> {c.employee}</span>
                    </button>
                  )}
                  <button type="button" className="small quiet" onClick={() => setSheet({ kind: "reject", c })} data-testid="payroll-change-reject">
                    Reject<span className="sr-only"> {c.employee}</span>
                  </button>
                </div>
              )}
            </Row>
          ))}
        </ul>
      )}
      {sheet?.kind === "approve" && <ApproveSheet c={sheet.c} onClose={() => setSheet(undefined)} onDone={finish} onDeciding={onDeciding} />}
      {sheet?.kind === "reject" && <RejectSheet c={sheet.c} onClose={() => setSheet(undefined)} onDone={finish} onDeciding={onDeciding} />}
    </>
  );
}

/** Change my salary account: the bank's name for it first, then the code
 * Payrolla texts me. */
function MyAccountSheet({ onClose, onDone }: { onClose: () => void; onDone: (words: string) => void }) {
  const [bankCode, setBank] = useState("");
  const [account, setAccount] = useState("");
  const [sent, setSent] = useState<MyCodeSent>();
  const [code, setCode] = useState("");
  const [needNew, setNeedNew] = useState(false);
  const send = useAction();
  const confirm = useAction();
  const typed = codeDigits(code);
  const sendCode = () =>
    void send.run(async () => {
      setNeedNew(false);
      setCode("");
      confirm.clear();
      setSent(await post<MyCodeSent>("/v1/payroll/me/bank-change", { key: newKey(), bank_code: bankCode, account_number: accountDigits(account) }));
    }, false);
  return (
    <Modal title="Change my salary account" onClose={onClose}>
      {!sent ? (
        <>
          <AccountFields bankCode={bankCode} account={account} onBank={setBank} onAccount={setAccount} />
          <p className="hint">Payrolla checks the account with the bank and texts you a code.</p>
          <ErrorBox error={send.error} />
          <div className="toolbar">
            <button type="button" className="primary" disabled={!bankCode || !isAccountNumber(account) || send.busy} onClick={sendCode} data-testid="mypay-send">
              {send.busy ? "Checking…" : "Continue"}
            </button>
            <button type="button" onClick={onClose}>
              Cancel
            </button>
          </div>
        </>
      ) : (
        <>
          <div className="notice">
            <span className="hint">Is this your account?</span>
            <p className="hero-amount" style={{ fontSize: "1.4rem", margin: 0 }} data-testid="mypay-account-name">
              {sent.account_name} {masked(sent.last4)}
            </p>
            <span className="hint">{sent.bank}</span>
          </div>
          <p role="status" data-testid="mypay-sent">
            {sent.sent_to} If this is your account, type the code here.
          </p>
          <Field label="The code from Payrolla">
            <input inputMode="numeric" autoComplete="one-time-code" maxLength={7} value={code} onChange={(e) => setCode(e.target.value.replace(/[^\d ]/g, ""))} data-testid="mypay-code" />
          </Field>
          <ErrorBox error={send.error || confirm.error} />
          <div className="toolbar">
            {!needNew && (
              <button
                type="button"
                className="primary"
                disabled={confirm.busy || typed.length !== 6}
                data-testid="mypay-confirm"
                onClick={() =>
                  void confirm.run(async () => {
                    try {
                      const r = await post<{ words: string }>("/v1/payroll/me/bank-change/confirm", { challenge_id: sent.challenge.challenge_id, code: typed, key: newKey() });
                      onDone(r.words);
                    } catch (e) {
                      if (e instanceof ApiError && NEW_CODE.has(String(e.body.code ?? ""))) setNeedNew(true);
                      throw e;
                    }
                  }, false)
                }
              >
                Yes, it's mine
              </button>
            )}
            <button type="button" className={needNew ? "primary" : "quiet"} disabled={send.busy} onClick={sendCode} data-testid="mypay-resend">
              Send a new code
            </button>
            <button type="button" onClick={onClose}>
              It's not mine
            </button>
          </div>
        </>
      )}
    </Modal>
  );
}

/** My pay for a sales person, whose role works the order desk alone: their
 * own pay and nothing else, with the way back to the desk. */
export function OwnPayAlone() {
  return (
    <main className="desk-main" id="main">
      <div className="desk-alone">
        <p className="crumbs">
          <Link to="/">Back to the desk</Link>
        </p>
        <Routes>
          <Route path="/payroll/me/payslips/:id" element={<MyPayslipPage />} />
          <Route path="*" element={<MyPayPage />} />
        </Routes>
      </div>
    </main>
  );
}

/** /payroll/me: a staff member's own pay account in Payrolla. */
export function MyPayPage() {
  const view = useLoad(() => get<MyPay>("/v1/payroll/me"), []);
  const [changing, setChanging] = useState(false);
  const [said, setSaid] = useState("");
  const me = view.data?.me;
  return (
    <>
      <PageHeader title="My pay" description="The account your salary is paid into, as Payrolla has it." />
      {said && (
        <div className="notice" role="status" data-testid="payroll-said">
          {said}
        </div>
      )}
      <ErrorBox error={view.error} />
      {!view.data && !view.error && <Skeleton rows={2} label="Loading…" />}
      {view.data && !view.data.linked && (
        <EmptyState icon="billing">You're not linked to Payrolla in this business yet. Ask the owner to add you to payroll.</EmptyState>
      )}
      <div className="card-pairs">
        {me && (
          <section className="card" aria-labelledby="mypay-h" data-testid="mypay">
            <h2 id="mypay-h" style={{ marginTop: 0 }}>
              Salary account
            </h2>
            <p className="hero-amount" style={{ fontSize: "1.4rem", margin: 0 }}>
              {me.bank?.account_name ?? "No account yet"}
            </p>
            <p className="hint">{bankLine(me.bank)}</p>
            {me.waiting_change && (
              <div className="notice" role="note" data-testid="mypay-waiting">
                Waiting for your employer to approve: {me.waiting_change.account_name}, {me.waiting_change.bank} {masked(me.waiting_change.last4)}.
              </div>
            )}
            <dl className="kv">
              <dt>Your phone in Payrolla</dt>
              <dd>{me.phone || "None"}</dd>
            </dl>
            <p className="hint">Payrolla texts your codes to this phone. Your employer changes it in Payrolla.</p>
            {me.status !== "left" && (
              <div className="toolbar">
                <button type="button" className="primary" onClick={() => setChanging(true)} data-testid="mypay-change">
                  Change my salary account
                </button>
              </div>
            )}
          </section>
        )}
        {me && <MyPayslips />}
      </div>
      {changing && (
        <MyAccountSheet
          onClose={() => setChanging(false)}
          onDone={(w) => {
            setChanging(false);
            setSaid(w);
            view.reload();
          }}
        />
      )}
    </>
  );
}
