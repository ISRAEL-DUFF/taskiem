import { Icon } from "../icons";
import { voiceClock } from "../lib/customervoice";
import {
  heardLine,
  NO_LONGER_KEPT,
  taskiemVoiceURL,
  type TaskiemHeard,
  type TaskiemVoice,
} from "../lib/taskiemvoice";
import { VoicePlay } from "./CustomerVoice";

// A voice note in the Taskiem chat, and the reply's "Heard:" quote
// (api/chat_voice_note.go): the note drawn with its bars and length, as
// people chats draw theirs (CustomerVoice.tsx VoicePlay), playable while
// its recording is kept; once deleted or past its keeping time, its
// length and the words a voice command says for it.

/** The person's own voice note in its bubble. */
export function TaskiemVoiceNote({
  id,
  voice,
}: {
  id: string;
  voice: TaskiemVoice;
}) {
  return (
    <span className="cv-note tk-voice-note" data-testid="taskiem-voice-note">
      {voice.playable ? (
        <VoicePlay
          src={taskiemVoiceURL(id)}
          seconds={voice.seconds}
          label="your voice note"
          seed={id}
        />
      ) : (
        <>
          <span className="cv-play gone">
            <Icon name="mic" />
            <span className="cv-clock">{voiceClock(voice.seconds)}</span>
          </span>
          <span className="cv-sub" data-testid="taskiem-voice-gone">
            {NO_LONGER_KEPT}
          </span>
        </>
      )}
    </span>
  );
}

/** What was heard, as a quote at the top of the reply. */
export function HeardQuote({ heard }: { heard: TaskiemHeard }) {
  return (
    <span className="quote tk-heard" data-testid="taskiem-heard">
      {heardLine(heard)}
    </span>
  );
}

/** The beta line under the answer. */
export function HeardNote({ heard }: { heard: TaskiemHeard }) {
  if (!heard.note?.trim()) return null;
  return <span className="tk-heard-note">{heard.note}</span>;
}
