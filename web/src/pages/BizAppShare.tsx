import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { post } from "../api";
import type { AppShareCard, PersonApp } from "../lib/bizapps";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { toast } from "../toast";
import { errorText } from "../ui";
import { AddAppSheet, AppButtons, AppHead, AppReportSheet, Pairs, Progress } from "./BizAppCard";

// An app's card in a chat between people (docs/spec/business-apps.md §7.5).
// Whoever presses it asks the app as themselves, in their own Taskiem chat;
// the company learns that they did, and nothing of this chat. The phone's
// AppShareView (biz_app_share.dart) is the same.

export function AppShareView({ card: c, at }: { card: AppShareCard; at?: { chat?: string; group?: string; message: string } }) {
  const nav = useNavigate();
  const [busy, setBusy] = useState(false);
  const [adding, setAdding] = useState<{ app: PersonApp; button: number }>();
  const [report, setReport] = useState<PersonApp>();
  const press = async (button: number) => {
    if (busy || !at) return;
    setBusy(true);
    try {
      const r = await post<{ messages?: TaskiemMessage[]; add?: PersonApp }>("/v1/me/app-shares", { ...at, button });
      if (r.add) setAdding({ app: r.add, button });
      else void nav("/you/taskiem");
    } catch (e) {
      toast(errorText(e), "error");
    } finally {
      setBusy(false);
    }
  };
  const s = c.share;
  // Its place among the buttons is what is pressed.
  const buttons = s.buttons.map((b, i) => ({ label: b.label, link: b.link, token: b.command ? String(i) : undefined }));
  return (
    <>
      <article className="tk-approval tk-slip ba-card ba-shared" aria-label={`${c.name}: ${s.title}`} data-testid="people-card" data-type="app">
        <AppHead c={{ name: c.name, colour: c.colour ?? "" }} line={s.sub} />
        <div className="ba-title">
          <span>{s.title}</span>
        </div>
        {!!s.pairs?.length && <Pairs pairs={s.pairs} />}
        {s.progress && <Progress p={s.progress} />}
        <AppButtons all={at ? buttons : buttons.filter((b) => b.link)} busy={busy} onButton={(b) => void press(Number(b.token))} />
        <p className="ba-sub">{c.name} cannot read this chat</p>
      </article>
      {adding && (
        <AddAppSheet
          app={adding.app}
          onClose={() => setAdding(undefined)}
          onReport={() => {
            setReport(adding.app);
            setAdding(undefined);
          }}
          onAdded={() => {
            const { button } = adding;
            setAdding(undefined);
            void press(button);
          }}
        />
      )}
      {report && <AppReportSheet app={report} onClose={() => setReport(undefined)} />}
    </>
  );
}
