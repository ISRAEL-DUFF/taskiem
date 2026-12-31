// Taking a connector away (Disable on one of your own, Uninstall on one
// from the catalogue): asked first, with the live workflows it stops (left
// out where another version takes over and none stops).
import { Link } from "react-router-dom";
import { ErrorBox, Modal, useAction } from "../ui";

export interface UsedBy {
  id: string;
  name: string;
  environment: string;
}

export function StopConnector({ title, says, uses, action, done, run, onClose }: { title: string; says: string; uses?: UsedBy[]; action: string; done: string; run: () => Promise<unknown>; onClose: () => void }) {
  const act = useAction();
  return (
    <Modal title={title} onClose={onClose}>
      <p>{says}</p>
      {!uses ? null : uses.length > 0 ? (
        <div className="notice" role="alert">
          These live workflows use it. They will fail at that step:
          <ul>
            {uses.map((u) => (
              <li key={u.id + u.environment}>
                <Link to={`/workflows/${u.id}`}>{u.name}</Link> <span className="hint">({u.environment})</span>
              </li>
            ))}
          </ul>
        </div>
      ) : (
        <p>No live workflow uses it.</p>
      )}
      <ErrorBox error={act.error} />
      <div className="toolbar">
        <button className="danger" disabled={act.busy} onClick={() => void act.run(async () => (await run(), onClose()), done)}>
          {uses && uses.length > 0 ? `${action} anyway` : action}
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}
