// Businesses' photos (docs/operator-console.md#new-photos): one page to look
// at those nobody looked at yet, and to take down one that breaks the rules.

import { useState } from "react";
import { Link } from "react-router-dom";
import { smallest } from "../lib/trust";
import { ErrorBox, fmtTime, useAction, useLoad } from "../ui";
import { useCan } from "./can";
import { manyTarget, opsGet, withStepUp, type OpsPhoto } from "./client";
import { Pager } from "./Queue";
import { Ask } from "./Remind";

type State = OpsPhoto["moderation"];
const STATES: [State, string][] = [
  ["unreviewed", "New"],
  ["approved", "Passed"],
  ["rejected", "Taken down"],
];
const NONE: Record<State, string> = { unreviewed: "Every photo has been looked at.", approved: "None yet.", rejected: "None is taken down." };

export function Photos() {
  const [state, setState] = useState<State>("unreviewed");
  const [page, setPage] = useState(1);
  const act = useAction();
  const { data, error, reload } = useLoad(() => opsGet<{ photos: OpsPhoto[]; more: boolean }>(`/photos?state=${state}&page=${page}`), [state, page]);
  // Only a photo that came up on the screen can be called fine.
  const [shown, setShown] = useState<Record<string, boolean>>({});
  const ids = data?.photos.map((p) => p.id).filter((id) => shown[id]) ?? [];
  const seen = () =>
    void act.run(async () => {
      await withStepUp("ops.photo.seen", await manyTarget(ids), "/photos/seen", { ids });
      // The marked ones leave the list, so the next are its first page.
      setPage(1);
      reload();
    }, "Marked as looked at");
  return (
    <>
      <h1>Photos</h1>
      <p className="hint">
        Photos businesses added, of their items, their logo and their work. Take down one that breaks the rules: it stops showing to customers at once, and the
        owners are told why. A photo stays up while it waits here.
      </p>
      <div className="tabs" role="group" aria-label="Which photos">
        {STATES.map(([v, l]) => (
          <button key={v} className={state === v ? "active" : ""} aria-pressed={state === v} onClick={() => (setState(v), setPage(1))}>
            {l}
          </button>
        ))}
      </div>
      <ErrorBox error={error ?? act.error} />
      {data && data.photos.length === 0 && <div className="empty">{page > 1 ? "No more." : NONE[state]}</div>}
      {data && data.photos.length > 0 && (
        <>
          <ul className="ops-photos wide" aria-label="Photos">
            {data.photos.map((p, i) => (
              <PhotoCard key={p.id} p={p} n={i + 1} onDone={reload} onShown={() => setShown((s) => ({ ...s, [p.id]: true }))} />
            ))}
          </ul>
          {state === "unreviewed" && ids.length > 0 && (
            <p>
              <button className="primary" disabled={act.busy} onClick={seen}>
                {ids.length === 1 ? "This one is fine" : `These ${ids.length} are fine`}, with passkey
              </button>
            </p>
          )}
        </>
      )}
      {data && <Pager page={page} more={data.more} onPage={(n) => (setPage(n), window.scrollTo(0, 0))} />}
    </>
  );
}

function PhotoCard({ p, n, onDone, onShown }: { p: OpsPhoto; n: number; onDone: () => void; onShown: () => void }) {
  const can = useCan();
  const [failed, setFailed] = useState(false);
  const url = smallest(p.urls);
  const down = p.moderation === "rejected";
  return (
    <li data-testid="ops-photo">
      {!url || failed ? (
        <span className="hint">The photo could not be shown.</span>
      ) : (
        <a href={url} target="_blank" rel="noreferrer">
          <img src={`/v1/ops/photos/${p.id}/image?src=${encodeURIComponent(url)}`} alt={`Photo ${n}, of ${p.business}`} width={160} height={160} loading="lazy" onLoad={onShown} onError={() => setFailed(true)} />
        </a>
      )}
      <span>{can("business.view") ? <Link to={`/ops/tenants/${p.tenant_id}`}>{p.business}</Link> : p.business}</span>
      <span className="hint">Added {fmtTime(p.created_at)}</span>
      {down && p.reason && <span className="hint">Why: {p.reason}</span>}
      {down ? (
        <Ask
          op="ops.photo.restore"
          target={p.id}
          path={`/photos/${p.id}/restore`}
          button="Allow it again"
          hint="It shows with the business’s items again. A logo or cover photo is chosen again by the business."
          label="Why (kept in the business’s audit log)"
          done="Allowed again. The owners are told."
          needs="trust"
          onDone={onDone}
        />
      ) : (
        <Ask
          op="ops.photo.reject"
          target={p.id}
          path={`/photos/${p.id}/reject`}
          button="Take it down"
          hint="It stops showing to customers, everywhere."
          label="Why (the owners are told, in these words)"
          done="Taken down. The owners are told."
          needs="trust"
          onDone={onDone}
        />
      )}
    </li>
  );
}
