// Smartos phase 4 (docs/spec/saved-smart-objects.md, "As built: phase
// 4"): suggestions, offered, never done for them.
//
//   - On the Saved page, a quiet row for each grouping the server offers:
//     "Adeyemi GTB and Adeyemi look like the same person. Group them under
//     @adeyemi?" with Group (Add, into a Smarto there) and Not now, which
//     the server remembers.
//   - After paying a new account whose bank's name is a saved person's:
//     "Add this account to @adeyemi?" with Add it and No, on the Pay
//     sheet once sent, the payment's page and its line in the chat.
//
// The words are the server's. As the app does it (mobile/lib/chat/
// saved_suggest.dart).

import { useEffect, useState } from "react";
import { get, post } from "../api";
import { ErrorBox, Items, Row, useAction, useLoad } from "../ui";
import { toast } from "../toast";
import { savedBase, SMART_WORDS, type SavedThing } from "../lib/saved";

/** One saved thing a suggestion names. */
export interface SuggestThing {
  id: string;
  name: string;
  title: string;
  kind: string;
  hint: string;
}

/** A grouping offered. */
export interface SavedSuggestion {
  key: string;
  name: string;
  title: string;
  into?: SuggestThing;
  things: SuggestThing[];
  words: string;
}

/** "Add this account to @adeyemi?" on a payment. */
export interface AddToOffer {
  payment: string;
  into: SuggestThing;
  smart: boolean;
  label: string;
  new_name: string;
  holder_name?: string;
  words: string;
  sub: string;
}

/** What a suggestion's Group button says: Add into a Smarto there. */
export const groupWord = (s: SavedSuggestion) => (s.into ? "Add" : "Group");

/** The line under a suggestion: nothing is lost by grouping. */
export const suggestSub = (s: SavedSuggestion) =>
  s.into || s.things.length === 1 ? "It stays saved under its own name too." : "Each stays saved under its own name too.";

/** What the toast says once grouped. */
export const groupedWords = (s: SavedSuggestion, name: string) => (s.into ? `Added to @${name}` : `Grouped under @${name}`);

/** The groupings offered on the Saved page, each a quiet row. Shown to
 * those who may group them; a group done or let go goes from the list,
 * and onGrouped reads the saved things again. */
export function SavedSuggestions({ mine, onGrouped, seen }: { mine: boolean; onGrouped: () => void; /** The saved things as last read: read again, so are the offers. */ seen?: unknown }) {
  const base = savedBase(mine);
  const list = useLoad(() => get<{ suggestions: SavedSuggestion[] }>(`${base}/suggestions`), [base, seen]);
  const [gone, setGone] = useState<string[]>([]);
  const act = useAction();
  const shown = (list.data?.suggestions ?? []).filter((s) => !gone.includes(s.key));
  if (shown.length === 0) return null;
  const group = (s: SavedSuggestion) =>
    void act
      .run(async () => {
        const r = await post<{ saved: SavedThing }>(`${base}/suggestions/group`, { key: s.key });
        setGone((g) => [...g, s.key]);
        toast(groupedWords(s, r.saved.name), "success");
        onGrouped();
      }, false)
      // Done or changed since: the offers as they are now.
      .then(() => list.reload());
  const notNow = (s: SavedSuggestion) =>
    void act.run(async () => {
      await post(`${base}/suggestions/dismiss`, { key: s.key });
      setGone((g) => [...g, s.key]);
    }, false);
  return (
    <div className="saved-suggest" data-testid={mine ? "my-saved-suggestions" : "saved-suggestions"}>
      <Items label="Suggestions">
        {shown.map((s) => (
          <Row
            key={s.key}
            icon={SMART_WORDS.icon}
            tone="info"
            title={s.words}
            sub={<span className="sub">{suggestSub(s)}</span>}
            testid="saved-suggestion"
            attrs={{ "data-name": s.name }}
          >
            <button type="button" className="small primary" disabled={act.busy} onClick={() => group(s)}>
              {groupWord(s)}
              <span className="sr-only"> under @{s.name}</span>
            </button>
            <button type="button" className="small" disabled={act.busy} onClick={() => notNow(s)}>
              Not now<span className="sr-only">: @{s.name}</span>
            </button>
          </Row>
        ))}
      </Items>
      <ErrorBox error={act.error} />
    </div>
  );
}

/** Reads the offer on a payment; null for none (or not yet read). */
export function useAddToOffer(payment: string | undefined, wanted = true) {
  const [offer, setOffer] = useState<AddToOffer | null>(null);
  useEffect(() => {
    if (!payment || !wanted) return;
    let live = true;
    get<{ offer?: AddToOffer }>(`/v1/payments/${encodeURIComponent(payment)}/add-to-saved`).then(
      (r) => live && setOffer(r.offer ?? null),
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [payment, wanted]);
  return offer;
}

/** Answers the offer: the Smarto's name and the account's once added;
 * null after No. */
async function answer(o: AddToOffer, yes: boolean): Promise<{ name: string; part: string } | null> {
  const r = await post<{ saved: SavedThing; added: SavedThing } | undefined>(`/v1/payments/${encodeURIComponent(o.payment)}/add-to-saved`, {
    answer: yes ? "yes" : "no",
  });
  return yes && r ? { name: r.saved.name, part: r.added.name } : null;
}

/** The offer as a quiet row, under a payment that was sent: the Pay
 * sheet's Sent, the payment's page. */
export function AddToSavedRow({ payment, wanted = true }: { payment: string; wanted?: boolean }) {
  const offer = useAddToOffer(payment, wanted);
  const act = useAction();
  const [done, setDone] = useState<{ name: string; part: string } | "no">();
  if (!offer || done === "no") return null;
  if (done)
    return (
      <Items label="Added">
        <Row icon="check" tone="ok" title={`Added to @${done.name}`} sub={<span className="sub">As @{done.part}, for next time</span>} testid="add-to-saved-done" />
      </Items>
    );
  const go = (yes: boolean) =>
    void act.run(async () => {
      const r = await answer(offer, yes);
      setDone(r ?? "no");
    }, false);
  return (
    <>
      <Items label="Add to a saved person">
        <Row icon={SMART_WORDS.icon} tone="info" title={offer.words} sub={<span className="sub">{offer.sub}</span>} testid="add-to-saved">
          <button type="button" className="small primary" disabled={act.busy} onClick={() => go(true)} data-testid="add-to-saved-yes">
            Add it
          </button>
          <button type="button" className="small" disabled={act.busy} onClick={() => go(false)} data-testid="add-to-saved-no">
            No
          </button>
        </Row>
      </Items>
      <ErrorBox error={act.error} />
    </>
  );
}

/** The offer in a payment's line in the chat: its words and two small
 * buttons, after how the payment stands. */
export function AddToSavedInline({ payment, wanted }: { payment: string; wanted: boolean }) {
  const offer = useAddToOffer(payment, wanted);
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState<string | "no">();
  if (!offer || done === "no") return null;
  if (done)
    return (
      <span className="pay-diary-offer ok" data-testid="add-to-saved-done">
        {" "}
        · Added to @{offer.into.name} as @{done}
      </span>
    );
  const go = async (yes: boolean) => {
    setBusy(true);
    try {
      const r = await answer(offer, yes);
      setDone(r ? r.part : "no");
    } catch (e) {
      toast(e instanceof Error ? e.message : "That did not go through. Try again.", "error");
    } finally {
      setBusy(false);
    }
  };
  return (
    <span className="pay-diary-offer" data-testid="add-to-saved">
      {" "}
      · {offer.words}
      <button type="button" className="tk-btn soft pay-diary-again" disabled={busy} onClick={() => void go(true)} data-testid="add-to-saved-yes">
        Add it
      </button>
      <button type="button" className="tk-btn soft pay-diary-again" disabled={busy} onClick={() => void go(false)} data-testid="add-to-saved-no">
        No
      </button>
    </span>
  );
}
