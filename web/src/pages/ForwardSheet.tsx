import { useState } from "react";
import { post } from "../api";
import { Sheet } from "../kit";
import type { Group } from "../lib/groups";
import { canSendTo, forwardCap, forwardSaid, type CardAsk, type PeopleChat, type PeopleChatList, type PeopleMessage } from "../lib/people";
import { usePagedList } from "../lib/usePagedList";
import { toast } from "../toast";
import { ErrorBox, errorText, Skeleton, useAction } from "../ui";
import { MoreRows } from "./MoreRows";

type ForwardFrom = { chat_id: string } | { group_id: string };

/** Forward one message to up to five chats with people and groups (one
 * for a message forwarded many times), from a people chat or a group
 * (POST /v1/me/forward). */
export function ForwardSheet({ from, m, onClose }: { from: ForwardFrom; m: Pick<PeopleMessage, "id" | "forwarded_many">; onClose: () => void }) {
  return (
    <ChatsSheet
      title="Forward to"
      act="Forward"
      cap={forwardCap(m)}
      here={"chat_id" in from ? from.chat_id : from.group_id}
      said={forwardSaid}
      send={async (to) => {
        const r = await post<{ sent: unknown[]; failed: { id: string; error: string }[] }>("/v1/me/forward", { ...from, message_id: m.id, to_chats: to.filter((x) => x.kind === "person").map((x) => x.id), to_groups: to.filter((x) => x.kind === "group").map((x) => x.id) });
        return { sent: r.sent?.length ?? 0, failed: r.failed ?? [] };
      }}
      onClose={onClose}
    />
  );
}

/** Share one card with up to five chats: a message of its own in each. */
export function ShareCardSheet({ card, sub, onClose }: { card: CardAsk; sub: string; onClose: () => void }) {
  // The same number for the same chat, tried again: never two of it.
  const [once] = useState(() => `${Date.now()}`);
  return (
    <ChatsSheet
      title="Share with"
      act="Share"
      cap={5}
      sub={sub}
      said={(n) => n > 0 && (n === 1 ? "Shared" : `Shared with ${n} chats`)}
      send={async (to) => {
        const failed: { id: string; error: string }[] = [];
        for (const x of to) {
          try {
            await post(`/v1/me/${x.kind === "group" ? "groups" : "people"}/${encodeURIComponent(x.id)}/messages`, { card, client_id: `${once}-${x.id.slice(0, 36)}` });
          } catch (e) {
            failed.push({ id: x.id, error: errorText(e) });
          }
        }
        return { sent: to.length - failed.length, failed };
      }}
      onClose={onClose}
    />
  );
}

interface Target {
  kind: "person" | "group";
  id: string;
  name: string;
}

function ChatsSheet({ title, act: word, cap, here, sub, said, send, onClose }: { title: string; act: string; cap: number; here?: string; sub?: string; said: (sent: number) => string | false; send: (to: Target[]) => Promise<{ sent: number; failed: { id: string; error: string }[] }>; onClose: () => void }) {
  const people = usePagedList<PeopleChatList, PeopleChat>("/v1/me/people", (r) => r.chats ?? [], (x) => x.id);
  const groups = usePagedList<{ groups: Group[]; more?: boolean; next?: string }, Group>("/v1/me/groups", (r) => r.groups ?? [], (x) => x.id);
  const [picked, setPicked] = useState<string[]>([]);
  const [failed, setFailed] = useState<string[]>([]);
  const act = useAction();
  const targets: Target[] = [
    ...(people.rows ?? []).filter((x) => x.id !== here && canSendTo(x)).map((x) => ({ kind: "person" as const, id: x.id, name: x.name })),
    ...(groups.rows ?? []).filter((g) => g.id !== here && g.can_post && !g.left).map((g) => ({ kind: "group" as const, id: g.id, name: g.name })),
  ];
  const nameOf = (id: string) => targets.find((x) => x.id === id)?.name ?? "A chat";
  return (
    <Sheet
      title={title}
      onClose={onClose}
      testid="people-forward-sheet"
      sub={sub ? sub : cap === 1 ? "This message was forwarded many times: one chat at a time." : `Up to ${cap} chats at once.`}
      footer={
        <button
          type="button"
          className="tk-cta"
          disabled={picked.length === 0 || act.busy}
          data-testid="people-forward-send"
          onClick={() =>
            void act.run(async () => {
              const r = await send(targets.filter((x) => picked.includes(x.id)));
              const words = said(r.sent);
              if (words) toast(words);
              if (!r.failed.length) return onClose();
              // Only the chats it did not reach stay picked, to try again.
              setFailed(r.failed.map((f) => `${nameOf(f.id)}: ${f.error}`));
              setPicked(r.failed.map((f) => f.id).filter((id) => picked.includes(id)));
            }, false)
          }
        >
          {word}
        </button>
      }
    >
      {(!people.rows || !groups.rows) && !people.error && !groups.error && <Skeleton rows={2} label="Loading your chats…" />}
      <ErrorBox error={people.error ?? groups.error ?? act.error} />
      {failed.length > 0 && (
        <ul className="error" role="alert">
          {failed.map((f) => (
            <li key={f}>{f}</li>
          ))}
        </ul>
      )}
      {people.rows && groups.rows && targets.length === 0 && !people.more && !groups.more && <p className="hint">No other chats with people or groups yet.</p>}
      <fieldset className="pc-choice">
        <legend className="sr-only">Chats</legend>
        {targets.map((x) => {
          const on = picked.includes(x.id);
          return (
            <label key={`${x.kind}:${x.id}`} className="switch-line">
              <input
                type="checkbox"
                checked={on}
                disabled={!on && picked.length >= cap}
                onChange={(e) => setPicked((cur) => (e.target.checked ? [...cur, x.id] : cur.filter((y) => y !== x.id)))}
                data-testid="people-forward-pick"
              />{" "}
              <span>
                {x.name}
                {x.kind === "group" && <span className="chat-kind"> · Group</span>}
              </span>
            </label>
          );
        })}
      </fieldset>
      <MoreRows more={people.more} busy={people.loadingMore} onMore={people.loadMore} count={people.rows?.length ?? 0} label="Show more chats" />
      <MoreRows more={groups.more} busy={groups.loadingMore} onMore={groups.loadMore} count={groups.rows?.length ?? 0} label="Show more groups" />
    </Sheet>
  );
}
