// A voice note in the Taskiem chat, and the reply's "Heard:" quote
// (api/chat_voice_note.go; decided with the founder on 10 December 2026):
// the note keeps its recording as a voice command keeps its own, plays to
// the person who sent it, and "Delete the recording" deletes it sooner.

import { voiceQuote } from "./customervoice";
import { apiHref } from "./youMoney";

/** The recording as the server keeps it now. */
export interface TaskiemVoice {
  seconds: number;
  playable: boolean;
}

/** What was heard, on Taskiem's reply to a voice note. */
export interface TaskiemHeard {
  words: string;
  note?: string;
}

/** The note's recording: where it plays from, and where it is deleted.
 * On You, the person's own address (an <audio> asks it as it is, never
 * through api.ts, so it is mapped here). */
export const taskiemVoiceURL = (id: string) =>
  apiHref(`/v1/taskiem-chat/${encodeURIComponent(id)}/recording`);

/** As a voice command says it once the recording went (Voice.tsx). */
export const NO_LONGER_KEPT = "The recording is no longer kept.";

/** "Delete the recording?", as a voice command asks it. */
export const deleteTaskiemVoice = {
  title: "Delete the recording?",
  body: "The note stays in the chat. Nobody can play the recording again.",
  ok: "Delete recording",
  danger: true,
};

/** How a voice note of the person's draws: played (its recording kept),
 * gone (deleted, or past its keeping time: its length and the words for
 * it), or words only (a note whose recording was never kept, or one still
 * being sent). */
export function voiceNoteState(m: {
  kind: string;
  inbound: boolean;
  local?: boolean;
  voice?: TaskiemVoice | null;
}): "play" | "gone" | "words" {
  if (m.kind !== "voice" || !m.inbound || m.local || !m.voice) return "words";
  return m.voice.playable ? "play" : "gone";
}

/** The quote at the top of the reply: Heard: “sold three rice cash”. */
export const heardLine = (h: TaskiemHeard) => `Heard: ${voiceQuote(h.words)}`;

/** The reply's words to copy: the quote, the answer, the beta line. */
export function heardWords(text: string, h?: TaskiemHeard | null): string {
  if (!h?.words.trim()) return text;
  return [heardLine(h), text, h.note ?? ""].filter((s) => s.trim()).join("\n");
}
