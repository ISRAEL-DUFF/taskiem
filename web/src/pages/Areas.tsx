import { useState } from "react";
import { Link } from "react-router-dom";
import { ApiError, get, put } from "../api";
import { useAuth } from "../auth";
import { AREA_NAMES, alsoOnWords, andList, neededBy, needsWords, offWords, type AreaKey, type AreaRow } from "../lib/areas";
import { toast } from "../toast";
import { ErrorBox, Items, Modal, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";

// What your business uses (docs/spec/business-areas.md): the parts of
// Taskiem a business turns on. Off hides a part and the server refuses it;
// nothing is deleted. Anyone in the business can see the list; owners
// change it.

const ICONS: Record<AreaKey, string> = {
  storefront: "storefront",
  orders: "orders",
  stock: "tables",
  money: "money",
  links: "connections",
  schools: "schools",
  ecommerce: "phone",
};

/** A workflow of the business's that uses a part being turned off. */
export interface UsedBy {
  workflow: string;
  step: string;
  environment: string;
}

export function Areas() {
  const { me, refresh } = useAuth();
  const owner = !!me?.roles.includes("owner");
  const list = useLoad(() => get<{ areas: AreaRow[] }>("/v1/settings/areas"), []);
  const act = useAction();
  const [asking, setAsking] = useState<{ row: AreaRow; affected?: UsedBy[] } | null>(null);
  // Turning E-commerce on asks first: what comes with it, and the role.
  const [desk, setDesk] = useState(false);
  const [deskRole, setDeskRole] = useState(true);
  const rows = list.data?.areas;
  // On without its Desk manager role (left out, or turned on before every
  // plan had it): the role can still be added. Unknown while it loads.
  const deskOn = owner && !!rows?.some((r) => r.area === "ecommerce" && r.enabled);
  const roles = useLoad(() => (deskOn ? get<{ roles: { name: string }[] }>("/v1/roles").then((v) => v.roles.map((r) => r.name)) : Promise.resolve(null)), [deskOn]);
  const noDeskManager = deskOn && !!roles.data && !roles.data.includes("desk_manager");

  async function addDeskManager() {
    await put("/v1/settings/areas", { areas: { ecommerce: true }, desk_manager_role: true });
    roles.reload();
    toast("Desk manager role added");
  }

  async function send(change: Partial<Record<AreaKey, boolean>>, confirm: boolean, deskManager = false) {
    const before = new Set((rows ?? []).filter((r) => r.enabled).map((r) => r.area));
    const out = await put<{ areas: AreaRow[] }>("/v1/settings/areas", { areas: change, confirm, ...(deskManager ? { desk_manager_role: true } : {}) });
    list.reload();
    await refresh();
    // What else came on with it, because it needs it.
    const asked = Object.keys(change);
    const also = out.areas.filter((r) => r.enabled && !before.has(r.area) && !asked.includes(r.area)).map((r) => r.name);
    if (also.length > 0) toast(alsoOnWords(also, asked.map((a) => AREA_NAMES[a as AreaKey])));
    else toast("Saved");
  }

  return (
    <>
      <PageHeader
        title={me?.tenant_kind === "workflows" ? "What you use" : "What your business uses"}
        description={
          me?.tenant_kind === "workflows"
            ? "Workflows, forms and tables are always here. Turn a part on to sell or bill with Taskiem too: nothing is deleted when you turn it off again."
            : "Turn on only the parts you need. A part that is off is hidden, and nothing in it is deleted: turn it on again and it is all back."
        }
      />
      <ErrorBox error={list.error} />
      {!rows && !list.error && <Skeleton rows={5} label="Loading…" />}
      {rows && (
        <Items label="Parts of Taskiem">
          {rows.map((r) => {
            const needs = neededBy(rows, r.area);
            const lock = needsWords(needs.map((n) => n.name));
            return (
              <Row
                key={r.area}
                icon={ICONS[r.area]}
                title={r.name}
                tone={r.enabled ? undefined : "muted"}
                testid={`area-${r.area}`}
                attrs={{ "data-on": String(r.enabled) }}
                side={<span className={r.enabled ? "badge sf-status ok" : "badge sf-status muted"}>{r.enabled ? "On" : "Off"}</span>}
                sub={
                  <span className="sub">
                    {r.covers}
                    {r.depends_on.length > 0 && ` Needs ${andList(r.depends_on.map((d) => AREA_NAMES[d]))}.`}
                  </span>
                }
              >
                {r.area === "schools" ? (
                  <Link className="button small" to="/settings/schools">
                    {owner ? "Set up Schools" : "See Schools"}
                  </Link>
                ) : owner ? (
                  <>
                    <label className="switch-line">
                      <input
                        type="checkbox"
                        checked={r.enabled}
                        disabled={act.busy || (r.enabled && needs.length > 0)}
                        aria-label={r.name}
                        aria-describedby={lock ? `${r.area}-locked` : undefined}
                        onChange={(e) => (!e.target.checked ? setAsking({ row: r }) : r.area === "ecommerce" ? setDesk(true) : void act.run(() => send({ [r.area]: true }, false), false))}
                      />
                      <span>{r.enabled ? "On" : "Off"}</span>
                    </label>
                    {lock && (
                      <span className="hint" id={`${r.area}-locked`}>
                        {lock}
                      </span>
                    )}
                    {r.area === "ecommerce" && noDeskManager && (
                      <button type="button" className="small" disabled={act.busy} onClick={() => void act.run(addDeskManager, false)}>
                        Add a Desk manager role
                      </button>
                    )}
                  </>
                ) : null}
              </Row>
            );
          })}
        </Items>
      )}
      {!owner && rows && <p className="hint">Only an owner turns parts on or off.</p>}
      <ErrorBox error={act.error} />
      {desk && (
        <Modal title="Turn on E-commerce?" onClose={() => setDesk(false)}>
          <p>You get an order desk: each order of a form you put on it is given to one of your sales people to confirm with the buyer. None of your order forms changes until you put it on the desk.</p>
          <label className="switch-line">
            <input type="checkbox" checked={deskRole} onChange={(e) => setDeskRole(e.target.checked)} />
            <span>Add a Desk manager role, for someone who sees every order on the desk and gives them out</span>
          </label>
          <div className="row-actions">
            <button type="button" onClick={() => setDesk(false)}>
              Not now
            </button>
            <button
              type="button"
              className="primary"
              disabled={act.busy}
              onClick={() => void act.run(() => send({ ecommerce: true }, false, deskRole), false).then((ok) => ok && setDesk(false))}
            >
              Turn on
            </button>
          </div>
        </Modal>
      )}
      {asking && (
        <TurnOff
          row={asking.row}
          affected={asking.affected}
          onClose={() => setAsking(null)}
          onTurnOff={async (confirm) => {
            try {
              await send({ [asking.row.area]: false }, confirm);
              setAsking(null);
              return undefined;
            } catch (e) {
              // Workflows use it: show them, and ask again.
              if (e instanceof ApiError && e.status === 409 && Array.isArray(e.body.affected)) {
                setAsking({ row: asking.row, affected: e.body.affected as UsedBy[] });
                return undefined;
              }
              return e;
            }
          }}
        />
      )}
    </>
  );
}

/** Asks before a part goes off: what stops, and the workflows that use it. */
export function TurnOff({ row, affected, onClose, onTurnOff }: { row: Pick<AreaRow, "area" | "name">; affected?: UsedBy[]; onClose: () => void; onTurnOff: (confirm: boolean) => Promise<unknown> }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  return (
    <Modal title={`Turn off ${row.name}?`} onClose={onClose}>
      <p>{offWords(row.area)}</p>
      {affected && affected.length > 0 && (
        <div className="warning" role="note">
          <p>These workflows of yours use it, and will stop at that step:</p>
          <ul>
            {[...new Set(affected.map((u) => `${u.workflow} (${u.step})`))].map((u) => (
              <li key={u}>{u}</li>
            ))}
          </ul>
        </div>
      )}
      <ErrorBox error={error} />
      <div className="row-actions">
        <button type="button" onClick={onClose}>
          Keep it on
        </button>
        <button
          type="button"
          className="danger"
          disabled={busy}
          onClick={() => {
            setBusy(true);
            setError(undefined);
            void onTurnOff(!!affected).then((e) => (setError(e), setBusy(false)));
          }}
        >
          {affected ? "Turn off anyway" : "Turn off"}
        </button>
      </div>
    </Modal>
  );
}
