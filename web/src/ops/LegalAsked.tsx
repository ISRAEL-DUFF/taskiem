// The page a second person reads before they agree to publish the terms or the
// privacy notice, as people will see it.

import { useEffect, useState } from "react";
import { ErrorBox } from "../ui";
import { dayOf } from "./announcements";
import { opsPost } from "./client";
import { legalTitle } from "./content";

/** The page, in a frame that runs nothing. */
export function LegalPreview({ document, starts, words }: { document: string; starts: string; words: string }) {
  const [page, setPage] = useState("");
  const [error, setError] = useState("");
  useEffect(() => {
    let live = true;
    opsPost<{ page: string }>("/legal/preview", { document, starts_on: starts, words }).then(
      (r) => live && setPage(r.page),
      (e: unknown) => live && setError(e instanceof Error ? e.message : String(e)),
    );
    return () => {
      live = false;
    };
  }, [document, starts, words]);
  return (
    <>
      <ErrorBox error={error} />
      {!page && !error && <p className="hint">Loading the page…</p>}
      {page && (
        <iframe
          title={`${legalTitle(document)}, as people will read it`}
          sandbox=""
          srcDoc={page}
          style={{ width: "100%", height: "60vh", border: "1px solid var(--border)", borderRadius: 12 }}
        />
      )}
    </>
  );
}

export function LegalAsked({ document, d, waiting }: { document: string; d: Record<string, unknown>; waiting: boolean }) {
  return (
    <>
      <p>
        {waiting ? "Read all of it. " : ""}From {dayOf(`${String(d.starts_on)}T00:00:00+01:00`)}, the website shows this as the {legalTitle(document).toLowerCase()}, and people are asked to agree to it. Once it starts it cannot be
        taken back, only replaced.
      </p>
      {waiting && <LegalPreview document={document} starts={String(d.starts_on)} words={String(d.words)} />}
      <p>Because:</p>
    </>
  );
}
