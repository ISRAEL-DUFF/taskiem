import { useState } from "react";
import { Link } from "react-router-dom";
import { get, post } from "../api";
import { Sheet } from "../kit";
import { dateLabel } from "../lib/invoices";
import { avgWords, itemsRated, RATING_REPORT_REASONS, ratingsWords, reviewWords, type BusinessRating, type Ratings } from "../lib/ratings";
import { toast } from "../toast";
import { EmptyState, ErrorBox, Items, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";
import { Stars } from "./OrderCard";

// Ratings (docs/spec/mobile-app-look.md, "Ratings"): the phone app's page on
// the web, and what a notification of a new rating opens. The average on
// pine, then each rating, the newest first: the name it shows with only when
// it has words (stars alone name no one), never the order; and Report, which
// hides it while Taskiem looks. A business never changes or deletes one.

/** The page: /ratings. */
export function RatingsPage() {
  const view = useLoad(() => get<Ratings>("/v1/ratings"), []);
  const [reporting, setReporting] = useState<BusinessRating>();
  const r = view.data;
  return (
    <>
      <p className="crumbs">
        <Link to="/settings" aria-label="Back to Settings">
          Settings
        </Link>
      </p>
      <PageHeader title="Ratings" description="Stars and words from people who ordered or booked through Taskiem. You can't change or hide a rating, but you can report one that breaks the rules." />
      {!r && !view.error && <Skeleton rows={4} label="Loading your ratings…" />}
      <ErrorBox error={view.error} />
      {r && r.rating_count > 0 && r.rating_avg !== undefined && (
        <section className="hero ratings-hero" aria-label="Your service" data-testid="ratings-hero">
          <span className="hero-label">Your service</span>
          <div className="hero-amount">{avgWords(r.rating_avg)}</div>
          <Stars value={Math.round(r.rating_avg)} />
          <p className="hero-sub">{ratingsWords(r.rating_count)}</p>
        </section>
      )}
      {r && r.ratings.length === 0 && <EmptyState icon="star">No ratings yet. People are asked a day after their order arrives.</EmptyState>}
      {r && r.ratings.length > 0 && (
        <Items label="Ratings, newest first">
          {r.ratings.map((x) => (
            <RatingRow key={x.id} x={x} onReport={() => setReporting(x)} />
          ))}
        </Items>
      )}
      {reporting && <ReportRating x={reporting} onClose={() => setReporting(undefined)} onReported={view.reload} />}
    </>
  );
}

function RatingRow({ x, onReport }: { x: BusinessRating; onReport: () => void }) {
  const state = reviewWords(x.review);
  return (
    <Row
      icon="star"
      letter={x.name || undefined}
      title={x.name || "Stars only, no name"}
      side={<span className="item-sub">{dateLabel(x.date)}</span>}
      sub={
        <>
          <Stars value={x.stars} />
          {x.words && <p className="rated-words">{x.words}</p>}
          {x.items.length > 0 && <span className="sub">{itemsRated(x.items)}</span>}
          {state && (
            <span className="sub" data-testid="rating-review">
              {state}
            </span>
          )}
        </>
      }
      testid="rating"
    >
      {!x.review && (
        <button type="button" className="small quiet rating-report" onClick={onReport}>
          Report<span className="sr-only"> the rating from {x.name || "someone who left stars only"}, {dateLabel(x.date)}</span>
        </button>
      )}
    </Row>
  );
}

/** Why, then it is hidden while Taskiem looks. */
function ReportRating({ x, onClose, onReported }: { x: BusinessRating; onClose: () => void; onReported: () => void }) {
  const [reason, setReason] = useState<string>();
  const [shut, setShut] = useState(false);
  const act = useAction();
  const send = () =>
    void act.run(async () => {
      if (!reason) return;
      const out = await post<{ words: string }>(`/v1/ratings/${x.id}/report`, { reason });
      toast(out.words, "success");
      onReported();
      setShut(true);
    }, false);
  return (
    <Sheet
      title="Why report it?"
      sub="Taskiem looks at it. It's hidden until then."
      onClose={onClose}
      shut={shut}
      testid="rating-report-sheet"
      footer={
        <button type="button" className="tk-cta" disabled={!reason || act.busy} onClick={send} data-testid="rating-report-send">
          {act.busy ? "Reporting…" : "Report"}
        </button>
      }
    >
      <div className="pc-check tk-sheet-list tk-form-body">
        <fieldset className="pc-choice">
          <legend>What is wrong?</legend>
          {RATING_REPORT_REASONS.map((why) => (
            <label key={why} className="switch-line">
              <input type="radio" name="rating-report-reason" checked={reason === why} onChange={() => setReason(why)} /> <span>{why}</span>
            </label>
          ))}
        </fieldset>
        <ErrorBox error={act.error} />
      </div>
    </Sheet>
  );
}
