// Families (results step R7; docs/spec/school-results.md 10): what an
// approved class's publishing would tell families, what a published
// class's families were told (the held, the released, those not reached),
// and one student's family.
import { useState } from "react";
import { Link } from "react-router-dom";
import { useAuth } from "../auth";
import { Items, Modal, Row } from "../ui";
import { dateLabel, naira } from "../lib/invoices";
import {
  RELEASED_WORDS,
  familiesPlanLines,
  familiesToldLine,
  noticeLine,
  studentFamilyWords,
  type ClassResult,
  type FamiliesPlan,
  type FamilyNotice,
  type StudentTerm,
} from "../lib/schoolresults";
import { OverrideForm } from "./SchoolClearance";

const day = (iso: string) => dateLabel(iso.slice(0, 10));
const first = (name: string) => name.split(/\s+/)[0] || name;

/** The approved card's lines: what publishing tells families. */
export function FamiliesPlanLines({ p }: { p: FamiliesPlan }) {
  const lines = familiesPlanLines(p);
  if (lines.length === 0) return null;
  return (
    <ul className="check-lines" data-testid="families-plan">
      {lines.map((l) => (
        <li key={l.title}>
          <span className={`check-dot ${l.tone}`} aria-hidden="true" />
          <div>
            <span className="check-title">{l.title}</span>
            <span className="sub">{l.sub}</span>
          </div>
        </li>
      ))}
    </ul>
  );
}

/** A published class's Families card. */
export function ClassFamiliesCard({ c, onDone }: { c: ClassResult; onDone: () => void }) {
  const { can } = useAuth();
  const [clearing, setClearing] = useState<FamilyNotice | null>(null);
  const f = c.families;
  if (!f) return null;
  const approve = can("school.approve");
  const shown = f.rows.filter((n) => n.state === "held" || n.nobody);
  const released = f.rows.filter((n) => n.state === "released" && !n.nobody);
  const notTold = (n: FamilyNotice) => (n.correction_untold ? "Not told of the correction" : "Not reached");
  return (
    <section className="card" aria-labelledby="results-families" data-testid="class-families">
      <h2 id="results-families">Families</h2>
      <p>{familiesToldLine(c.class, f, c.approval?.published_at ?? null, day)}</p>
      {shown.length > 0 && (
        <Items label="Families held or not reached">
          {shown.map((n) => (
            <Row
              key={n.student_id}
              icon={n.state === "held" ? "warn" : "info"}
              tone={n.state === "held" ? "warn" : "danger"}
              testid="family-row"
              attrs={{ "data-state": n.state }}
              title={n.name}
              sub={<span className="sub">{noticeLine(n, naira, day)}</span>}
              side={n.state === "held" ? <span className="badge warn">Held</span> : <span className="badge danger">{notTold(n)}</span>}
            >
              {n.state === "held" && approve && (
                <button type="button" className="small" onClick={() => setClearing(n)}>
                  Clear by override
                </button>
              )}
              {n.nobody && n.no_phone && (
                <Link className="button small" to={`/schools/students/${encodeURIComponent(n.student_id)}`}>
                  Add a phone
                </Link>
              )}
            </Row>
          ))}
        </Items>
      )}
      {released.length > 0 && (
        <p className="hint" data-testid="families-released">
          Sent since, once cleared: {released.map((n) => `${n.name}, ${n.released_at ? day(n.released_at) : ""}${n.released_reason ? ` (${RELEASED_WORDS[n.released_reason] ?? n.released_reason})` : ""}`).join("; ")}.
        </p>
      )}
      <p className="hint">Staff who see the school see every result and card, held or not.</p>
      {clearing && (
        <Modal title={`Clear ${clearing.name} by override?`} onClose={() => setClearing(null)}>
          <p className="hint">
            {first(clearing.name)} is cleared for {c.term.name} {c.term.session} until the day you choose, and the result goes to the family now. The reason is kept in the record.
          </p>
          <OverrideForm
            student={clearing.student_id}
            term={c.term.id}
            onCancel={() => setClearing(null)}
            onDone={() => {
              setClearing(null);
              onDone();
            }}
          />
        </Modal>
      )}
    </section>
  );
}

/** One student's Family card, once the class is published. */
export function StudentFamilyCard({ x }: { x: StudentTerm }) {
  const n = x.family;
  if (!n) return null;
  const w = studentFamilyWords(n, first(x.result.name), naira, day);
  const tone = n.state === "held" ? "warn" : n.nobody ? "danger" : "ok";
  const badge = n.state === "held" ? "Held" : n.correction_untold ? "Not told" : n.nobody ? "Not reached" : "Sent";
  return (
    <section className="card" aria-labelledby="student-family" data-testid="student-family">
      <h2 id="student-family">Family</h2>
      <Items label="What the family was told">
        <Row
          icon={n.state === "held" ? "warn" : n.nobody ? "info" : "check"}
          tone={tone}
          title={w.title}
          side={<span className={`badge ${tone}`}>{badge}</span>}
          sub={
            <span className="sub">
              {w.sub}
              {w.more && (
                <>
                  <br />
                  {w.more}
                </>
              )}
            </span>
          }
        >
          {n.state === "held" && (
            <Link className="button small" to={`/schools/clearance?term=${encodeURIComponent(x.term.id)}`}>
              Clearance
            </Link>
          )}
        </Row>
      </Items>
    </section>
  );
}
