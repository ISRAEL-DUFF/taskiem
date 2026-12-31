import { useCallback, useEffect, useRef, useState } from "react";
import { get, post } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";

/** Something Taskiem tells everyone (docs/operator-console.md#announcements). */
export interface Announced {
  id: string;
  title: string;
  words: string;
  link?: string | null;
  seen: boolean;
}

/** How often a tab left open looks again, while it is in front or once it is come back to. */
const AGAIN = 10 * 60_000;

/** The announcement showing now, at the top of every page until it is closed. */
export function AnnouncementBanner() {
  const { me } = useAuth();
  const [a, setA] = useState<Announced | null>(null);
  const read = useRef(0);
  const business = me?.tenant_id ?? "";
  const load = useCallback(() => {
    read.current = Date.now();
    get<{ announcement?: Announced }>("/v1/me/announcement").then(
      (r) => setA(r.announcement ?? null),
      () => {}, // read again later
    );
  }, []);
  useEffect(() => {
    load();
    const back = () => {
      if (document.visibilityState === "visible" && Date.now() - read.current > AGAIN) load();
    };
    document.addEventListener("visibilitychange", back);
    // One taken down leaves a tab that stays in front, too.
    const t = setInterval(back, AGAIN + 1000);
    return () => {
      clearInterval(t);
      document.removeEventListener("visibilitychange", back);
    };
  }, [load, business]);
  const fresh = a && !a.seen ? a.id : "";
  useEffect(() => {
    if (fresh) post(`/v1/me/announcement/${fresh}`, { closed: false }).catch(() => {});
  }, [fresh]);
  if (!a) return null;
  return (
    <AnnouncementView
      a={a}
      onClose={() => {
        setA(null);
        // Not kept: it shows again the next time the app is opened.
        post(`/v1/me/announcement/${a.id}`, { closed: true }).catch(() => {});
      }}
    />
  );
}

/** How it looks; the staff console shows it so before it is posted. */
export function AnnouncementView({ a, onClose }: { a: Pick<Announced, "title" | "words" | "link">; onClose?: () => void }) {
  return (
    <div className="notice announcement" role="region" aria-label="From Taskiem" data-testid="announcement">
      <div className="grow">
        <strong>{a.title}</strong>
        <div>
          {a.words}{" "}
          {a.link && (
            <a href={a.link} target="_blank" rel="noreferrer">
              Read more
            </a>
          )}
        </div>
      </div>
      {onClose && (
        <button type="button" className="icon-button" aria-label="Close" title="Close" onClick={onClose}>
          <Icon name="close" />
        </button>
      )}
    </div>
  );
}
