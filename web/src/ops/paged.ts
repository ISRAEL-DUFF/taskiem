// A list asked for 50 at a time, more when someone asks.

import { useState } from "react";
import { useLoad } from "../ui";
import { opsGet } from "./client";

/** path's list (key in its answer), and more of it. first is the first
 * answer whole; done reads it all again from the start. */
export function usePaged<T, A extends { has_more: boolean }>(path: string, query: string, key: keyof A) {
  const url = (offset: number) => `${path}?${query}${query ? "&" : ""}offset=${offset}`;
  const { data, error, reload } = useLoad(async () => ({ query, got: await opsGet<A>(url(0)) }), [path, query]);
  const [older, setOlder] = useState<{ query: string; rows: T[]; more: boolean } | null>(null);
  const [failed, setFailed] = useState<unknown>();
  const [busy, setBusy] = useState(false);
  // Until a new search answers, nothing of the last one is shown.
  const first = data?.query === query ? data.got : undefined;
  const rest = older?.query === query ? older : null;
  const rows = first ? [...(first[key] as T[]), ...(rest?.rows ?? [])] : [];
  const more = async () => {
    setBusy(true);
    setFailed(undefined);
    try {
      const got = await opsGet<A>(url(rows.length));
      setOlder({ query, rows: [...(rest?.rows ?? []), ...(got[key] as T[])], more: got.has_more });
    } catch (e) {
      setFailed(e);
    } finally {
      setBusy(false);
    }
  };
  const done = () => {
    setOlder(null);
    reload();
  };
  return { first, rows, error: error ?? failed, hasMore: rest ? rest.more : !!first?.has_more, more, busy, done };
}
