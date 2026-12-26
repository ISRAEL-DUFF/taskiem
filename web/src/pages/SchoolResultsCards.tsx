// Report cards (results step R6; docs/spec/school-results.md 9): a
// published class's cards to download, an approved class's preview, a
// student's cards with their codes, and the set-up's Report cards section.
import { useRef, useState } from "react";
import { Link } from "react-router-dom";
import { del, get, put, uploadFile } from "../api";
import { ErrorBox, Field, Items, Row, fmtTime, useAction, useLoad } from "../ui";
import { dateLabel } from "../lib/invoices";
import {
  num,
  CARD_SAMPLE_URL,
  cardLine,
  cardPreviewURL,
  classCardsLine,
  classCardsURL,
  studentCardURL,
  type CardSetup,
  type ClassResult,
  type StudentTerm,
} from "../lib/schoolresults";

const day = (iso: string) => dateLabel(iso.slice(0, 10));

/** A published class's cards, to download for printing. */
export function ClassCardsCard({ c }: { c: ClassResult }) {
  if (!c.cards) return null;
  return (
    <section className="card" aria-labelledby="results-cards" data-testid="class-cards">
      <h2 id="results-cards">Report cards</h2>
      <p>{classCardsLine(c.class, c.cards, c.approval?.published_at ?? null, day)}</p>
      <div className="row-actions">
        <a className="button primary" href={classCardsURL(c.term.id, c.class_id)} target="_blank" rel="noopener">
          Download all, one PDF
        </a>
        <a className="button" href={classCardsURL(c.term.id, c.class_id, true)} download>
          Download as a zip
        </a>
      </div>
      <p className="hint">One PDF prints every card, one a page, in the class's order. The zip holds one file a student, named by their name.</p>
    </section>
  );
}

/** An approved class's preview: PREVIEW across it, and no code. */
export function PreviewCardLink({ c }: { c: ClassResult }) {
  return (
    <a className="button" href={cardPreviewURL(c.term.id, c.class_id)} target="_blank" rel="noopener" data-testid="card-preview">
      Preview a card
    </a>
  );
}

/** A student's cards for the term: the current one and those it replaced. */
export function StudentCardsCard({ x, term, classID, student }: { x: StudentTerm; term: string; classID: string; student: string }) {
  const cards = x.cards ?? [];
  if (cards.length === 0) return null;
  return (
    <section className="card" aria-labelledby="student-cards" data-testid="student-cards">
      <h2 id="student-cards">Report card</h2>
      <Items label="Report cards">
        {cards.map((k) => (
          <Row
            key={k.id}
            icon="file"
            tone={k.current ? undefined : "muted"}
            testid="student-card"
            title={<span className="results-code">{k.code}</span>}
            side={<span className={`badge ${k.current ? "ok" : "muted"}`}>{k.current ? "Current" : "Replaced"}</span>}
            sub={
              <span className="sub">
                {cardLine(k, fmtTime, num)}
                {k.replaced_at && (
                  <>
                    <br />
                    Anyone who checks this code is told it was replaced on {day(k.replaced_at)}, and to ask the school for the new card.
                  </>
                )}
              </span>
            }
          >
            <a className="button small" href={studentCardURL(term, classID, student, k.current ? undefined : k.id)} target="_blank" rel="noopener" aria-label={`Open report card ${k.code}`}>
              Open
            </a>
          </Row>
        ))}
      </Items>
    </section>
  );
}

/** The student's Download report card button, once they have one. */
export function StudentCardButton({ x, term, classID, student }: { x: StudentTerm; term: string; classID: string; student: string }) {
  if (!x.cards?.some((k) => k.current)) return null;
  return (
    <a className="button primary" href={studentCardURL(term, classID, student)} target="_blank" rel="noopener">
      Download report card
    </a>
  );
}

const SIGNATURE_MAX = 300 * 1024;

/** The set-up's Report cards section. */
export function CardSetupSection({ manage }: { manage: boolean }) {
  const { data, error, reload } = useLoad(() => get<CardSetup>("/v1/schools/results/cards/setup"), []);
  if (error) return <ErrorBox error={error} />;
  if (!data) return null;
  return <CardSetupForm key={data.updated_at ?? "new"} x={data} manage={manage} onSaved={reload} />;
}

function CardSetupForm({ x, manage, onSaved }: { x: CardSetup; manage: boolean; onSaved: () => void }) {
  const [address, setAddress] = useState(x.address);
  const [name, setName] = useState(x.head_name);
  const [title, setTitle] = useState(x.head_title);
  const [sigError, setSigError] = useState("");
  const file = useRef<HTMLInputElement>(null);
  const act = useAction();
  const initials =
    x.look.name
      .split(/\s+/)
      .filter(Boolean)
      .slice(0, 2)
      .map((w) => w[0]?.toUpperCase())
      .join("") || "S";
  const onFile = (f: File | undefined) => {
    setSigError("");
    if (!f) return;
    if (f.type !== "image/png" && f.type !== "image/jpeg") return setSigError("Choose a PNG or JPEG picture of the signature.");
    if (f.size > SIGNATURE_MAX) return setSigError("The picture can be up to 300 KB: crop it to the signature.");
    void act.run(async () => {
      await uploadFile("/v1/schools/results/cards/signature", f, "PUT");
      onSaved();
    }, "Signature saved");
  };
  return (
    <section className="card" aria-labelledby="setup-cards" data-testid="card-setup">
      <h2 id="setup-cards">Report cards</h2>
      <p className="hint">
        Every card shows the school's name, logo and colour from <Link to="/storefront/look">your look</Link>, and what you type here.
      </p>
      <div className="results-look">
        <span className="results-look-mark" style={{ background: x.look.color }} aria-hidden="true">
          {initials}
        </span>
        <div>
          <strong>{x.look.name}</strong>
          <div className="sub">{x.look.logo ? "Logo and colour, from your look" : "Colour from your look; no logo yet, so cards show your initials"}</div>
        </div>
      </div>
      <ErrorBox error={act.error} />
      <Field label="Address and phone, under the name">
        <input value={address} maxLength={200} disabled={!manage} onChange={(e) => setAddress(e.target.value)} placeholder="12 Adeola Odeku Street, Lagos · 0803 000 0000" />
      </Field>
      <div className="field-pair">
        <Field label="Head teacher's name">
          <input value={name} maxLength={80} disabled={!manage} onChange={(e) => setName(e.target.value)} placeholder="Mrs A. Adeyemi" />
        </Field>
        <Field label="Their title">
          <input value={title} maxLength={60} disabled={!manage} onChange={(e) => setTitle(e.target.value)} placeholder="Head teacher" />
        </Field>
      </div>
      <div className="field">
        <span className="label">Head teacher's signature (optional)</span>
        <div className="results-signature">
          {x.signature ? <img src="/v1/schools/results/cards/signature" alt="The head teacher's signature" /> : <span className="sub">No signature</span>}
          {manage && (
            <span className="row-actions">
              <button type="button" className="small" onClick={() => file.current?.click()} disabled={act.busy}>
                {x.signature ? "Change" : "Add a signature"}
              </button>
              {x.signature && (
                <button
                  type="button"
                  className="small"
                  disabled={act.busy}
                  onClick={() =>
                    void act.run(async () => {
                      await del("/v1/schools/results/cards/signature");
                      onSaved();
                    }, "Signature removed")
                  }
                >
                  Remove
                </button>
              )}
            </span>
          )}
        </div>
        <input ref={file} type="file" accept="image/png,image/jpeg" hidden aria-label="Signature picture" onChange={(e) => onFile(e.target.files?.[0])} />
        <p className="hint">A photo of it on white paper, PNG or JPEG, up to 300 KB.</p>
        {sigError && (
          <p className="error" role="alert">
            {sigError}
          </p>
        )}
      </div>
      <p className="notice">
        {x.next_term ? (
          <>
            Next term's first day comes from Schools › Classes and terms: <b>{x.next_term}</b>.
          </>
        ) : (
          "Next term has no dates yet, so a card says nothing of when it begins. Add them in Schools › Classes and terms."
        )}
      </p>
      <div className="row-actions">
        {manage && (
          <button
            type="button"
            className="primary"
            disabled={act.busy}
            onClick={() =>
              void act.run(async () => {
                await put("/v1/schools/results/cards/setup", { address, head_name: name, head_title: title });
                onSaved();
              }, "Report cards saved")
            }
          >
            Save
          </button>
        )}
        <a className="button" href={CARD_SAMPLE_URL} target="_blank" rel="noopener">
          Preview a card
        </a>
      </div>
    </section>
  );
}
