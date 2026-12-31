import { AnnouncementView } from "../pages/Announcement";
import { audienceWords, dayOf } from "./announcements";

/** What a second person reads before an announcement is posted. */
export function AnnouncementAsked({ d }: { d: Record<string, unknown> }) {
  const link = typeof d.link === "string" ? d.link : "";
  return (
    <>
      <AnnouncementView a={{ title: String(d.title), words: String(d.words), link }} />
      <p>
        To: {audienceWords(String(d.audience)).toLowerCase()}. It shows {typeof d.from === "string" && d.from ? `from ${dayOf(d.from)}` : "once you approve it"}, until the end of {dayOf(String(d.until))}.
        {link && <> Its link opens {link}. Open it before you say yes.</>} Because:
      </p>
    </>
  );
}
