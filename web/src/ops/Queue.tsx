// The review queues' shared parts (docs/operator-console.md#review-queues):
// whose items to show, a page at a time, who handles an item, and what staff
// noted on it.

import { useEffect, useState } from "react";
import { actorLabel } from "../lib/ops";
import { Badge, ErrorBox, fmtTime, useAction, useLoad } from "../ui";
import { NoteList } from "./Cases";
import { opsGet, withStepUp, type OpsHand, type OpsNote } from "./client";

export type QueueKind = "storefront" | "page" | "person" | "customer" | "held" | "appeal";
type Who = "all" | "nobody" | "mine";

const WHO: [Who, string][] = [
  ["all", "Everyone’s"],
  ["nobody", "Nobody’s yet"],
  ["mine", "Mine"],
];

/** Which page of a queue, and whose. A change of what is shown (key) starts
 * at the first page again. */
export function useQueue(key: string) {
  const [who, setWho] = useState<Who>("all");
  const [at, setAt] = useState({ key, page: 1 });
  const page = at.key === key ? at.page : 1;
  useEffect(() => setAt((a) => (a.key === key ? a : { key, page: 1 })), [key]);
  return {
    who,
    page,
    setWho: (w: Who) => (setWho(w), setAt({ key, page: 1 })),
    setPage: (n: number) => (setAt({ key, page: n }), window.scrollTo(0, 0)),
    /** Added to the list's address. */
    query: `&who=${who}&page=${page}`,
  };
}
type Queue = ReturnType<typeof useQueue>;

/** Whose items: everyone's, nobody's yet or mine. */
export function QueueWho({ q }: { q: Queue }) {
  return (
    <div className="tabs ops-whose" role="group" aria-label="Whose">
      {WHO.map(([v, l]) => (
        <button key={v} className={q.who === v ? "active" : ""} aria-pressed={q.who === v} onClick={() => q.setWho(v)}>
          {l}
        </button>
      ))}
    </div>
  );
}

/** Before and after, where there is more than a page. */
export function Pager({ page, more, onPage }: { page: number; more: boolean; onPage: (n: number) => void }) {
  if (page === 1 && !more) return null;
  return (
    <nav className="toolbar" aria-label="Pages">
      <button disabled={page === 1} onClick={() => onPage(page - 1)}>
        Back
      </button>
      <span className="hint">Page {page}</span>
      <button disabled={!more} onClick={() => onPage(page + 1)}>
        Next
      </button>
    </nav>
  );
}

/** Nothing on this page of a queue. */
export function QueueEmpty({ q, children }: { q: Queue; children: string }) {
  return <div className="empty">{q.page > 1 ? "No more." : q.who === "mine" ? "None is yours." : q.who === "nobody" ? "None waits for someone to take it." : children}</div>;
}

/** Who has an item that waits, and that it waited too long. */
export function handWords(h: OpsHand, waits: boolean): string {
  if (!waits) return "";
  return [h.late ? "late" : "", h.taken_by ? `with ${actorLabel(h.taken_by)}` : ""].filter(Boolean).join(" · ");
}

export function Hand({ h, waits }: { h: OpsHand; waits: boolean }) {
  if (!waits) return null;
  return (
    <>
      {h.late && <Badge value="late" />} {h.taken_by && <span className="hint">With {actorLabel(h.taken_by)}</span>}
    </>
  );
}

type WorkProps = { kind: QueueKind; id: string; onChange?: () => void };

/** Who handles an item, taking it or putting it back, and staff's notes. */
export function WorkCard({ kind, id, onChange }: WorkProps) {
  const act = useAction();
  const { data, error, reload } = useLoad(() => opsGet<{ waits: boolean; taken_by: string | null; taken_at: string | null; mine: boolean; notes: OpsNote[] }>(`/review-work/${kind}/${id}`), [kind, id]);
  const go = (action: "take" | "leave") =>
    void act.run(
      async () => {
        await withStepUp(`ops.review.${action}`, `${kind}/${id}`, `/review-work/${kind}/${id}/${action}`, {});
        reload();
        onChange?.();
      },
      action === "take" ? "It is yours" : "Put back",
    );
  return (
    <section className="card" aria-label="Who handles this, and notes" data-testid="ops-review-work">
      <h2>Who handles this</h2>
      <ErrorBox error={error ?? act.error} />
      {data && (
        <>
          <p>{data.taken_by ? `${data.mine ? "You" : actorLabel(data.taken_by)}, since ${fmtTime(data.taken_at)}.` : data.waits ? "Nobody yet." : "Nobody took it before it was decided."}</p>
          {data.waits && (
            <p className="row">
              {!data.mine && (
                <button disabled={act.busy} onClick={() => go("take")}>
                  {data.taken_by ? "Take it over with passkey" : "Take it with passkey"}
                </button>
              )}
              {data.mine && (
                <button disabled={act.busy} onClick={() => go("leave")}>
                  Put it back with passkey
                </button>
              )}
            </p>
          )}
          <h3>Notes</h3>
          <NoteList
            notes={data.notes}
            none="None. What you write here, only staff see."
            onAdd={async (text) => {
              await withStepUp("ops.review.note", `${kind}/${id}`, `/review-work/${kind}/${id}/note`, { text });
              reload();
            }}
            onRemove={async (n) => {
              await withStepUp("ops.review.note_remove", n, `/review-note/${n}/remove`, {});
              reload();
            }}
          />
        </>
      )}
    </section>
  );
}

/** WorkCard behind a button, where the items are cards of their own. */
export function WorkFold(p: WorkProps) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <p>
        <button type="button" aria-expanded={open} onClick={() => setOpen(!open)}>
          Who handles it, and notes
        </button>
      </p>
      {open && <WorkCard {...p} />}
    </>
  );
}
