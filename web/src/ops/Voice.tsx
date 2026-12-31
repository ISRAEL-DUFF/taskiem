// How voice commands do in real use (GET /v1/ops/voice, docs/spec/voice.md
// §50): how long from the end of speaking to the line on screen, and what
// came of them, by area and by language. Counts and times, never words.

import { useState } from "react";
import { ErrorBox, useLoad } from "../ui";
import { dayWords } from "./business";
import { opsGet } from "./client";

interface Time {
  mid: number | null;
  slow: number | null;
}

interface Place {
  place: "all" | "short" | "app" | "web" | "chat";
  said: number;
  timed: number;
  total: Time;
  sending: Time;
  waiting: Time;
  hearing: Time;
  reading: Time;
  showing: Time;
}

interface Use {
  name: string;
  said: number;
  recorded: number;
  to_check: number;
  answered: number;
  asked: number;
  not_read: number;
  not_heard: number;
  undone: number;
  put_right: number;
}

export interface OpsVoice {
  days: number;
  target_ms: number;
  businesses: number;
  people: number;
  places: Place[];
  total: Use;
  areas: Use[];
  languages: Use[];
  /** What is on, on this server. */
  now: { languages: string[]; reads: boolean; provider: string; host: string; model: string; ends_at: string | null };
}

const PLACES: Record<Place["place"], string> = {
  all: "Everywhere",
  short: "10 seconds or less, in the apps",
  app: "Phone app",
  web: "Web",
  chat: "WhatsApp and Telegram",
};

const PARTS: [keyof Pick<Place, "total" | "sending" | "waiting" | "hearing" | "reading" | "showing">, string][] = [
  ["total", "All of it"],
  ["sending", "Sending"],
  ["waiting", "Waiting its turn"],
  ["hearing", "Hearing"],
  ["reading", "Reading"],
  ["showing", "Showing"],
];

const USES: [keyof Omit<Use, "name">, string][] = [
  ["said", "Said"],
  ["recorded", "Recorded"],
  ["to_check", "To check"],
  ["answered", "Answered"],
  ["asked", "Asked"],
  ["not_read", "Not read"],
  ["not_heard", "Nothing heard"],
  ["undone", "Undone"],
  ["put_right", "Put right"],
];

const count = (n: number) => n.toLocaleString("en-NG");

/** Milliseconds in seconds: 1.4 s; none, a dash. */
export const seconds = (ms: number | null) => (ms === null ? "—" : `${(ms / 1000).toFixed(1)} s`);

/** Of 100 said, how many: 3%, under 1%. */
export function share(n: number, of: number) {
  if (of === 0) return "—";
  const p = (n / of) * 100;
  return p > 0 && p < 1 ? "under 1%" : `${Math.round(p)}%`;
}

function Uses({ rows, first, label, testid }: { rows: Use[]; first: string; label: string; testid: string }) {
  return (
    <table className="cards" aria-label={label} data-testid={testid}>
      <thead>
        <tr>
          <th>{first}</th>
          {USES.map(([k, l]) => (
            <th key={k}>{l}</th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((r) => (
          <tr key={r.name}>
            <td className="primary">{r.name}</td>
            {USES.map(([k, l]) => (
              <td key={k} className="num" data-label={l}>
                {count(r[k])}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

const PROVIDERS: Record<string, string> = { openai: "OpenAI", elevenlabs: "ElevenLabs", intron: "Intron" };

/** Languages and the model that listens, as the server is set. */
function Now({ now }: { now: OpsVoice["now"] }) {
  const at = now.provider === "openai" && now.host && now.host !== "api.openai.com" ? now.host : (PROVIDERS[now.provider] ?? now.provider);
  return (
    <dl className="kv" style={{ marginBottom: 16 }} data-testid="ops-voice-now">
      <dt>Languages on</dt>
      <dd>
        {now.languages.join(", ")}
        {now.languages.length > 1 && <div className="hint">{now.reads ? "A model reads what the word lists do not know." : "Only by word lists: no model is set to read the rest."}</div>}
      </dd>
      <dt>Who listens</dt>
      <dd>
        {now.provider ? `${at}${now.model ? `, ${now.model}` : ""}` : "Nobody: voice is off on this server"}
        {now.ends_at && (
          <div>
            <span className="badge sf-status warn">Ends {dayWords(now.ends_at.slice(0, 10))}</span>
            <div className="hint">The provider turns this model off then. Set another on the server before (TASKIEM_TRANSCRIBE_MODEL).</div>
          </div>
        )}
      </dd>
    </dl>
  );
}

export function Voice() {
  const [days, setDays] = useState(30);
  const { data, error } = useLoad(() => opsGet<OpsVoice>(`/voice?days=${days}`), [days]);
  const short = data?.places.find((p) => p.place === "short");
  const t = data?.total;
  return (
    <>
      <h1>Voice</h1>
      <p className="hint">How voice commands do in real use, across every business. Counts and times only, never what was said.</p>
      {data && <Now now={data.now} />}
      <div className="tabs" role="group" aria-label="Over how long">
        {[7, 30, 90].map((d) => (
          <button key={d} className={days === d ? "active" : ""} aria-pressed={days === d} onClick={() => setDays(d)}>
            {d} days
          </button>
        ))}
      </div>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && t && t.said === 0 && <div className="empty">Nothing was said in these {data.days} days.</div>}
      {data && t && t.said > 0 && (
        <>
          <div className="stats" data-testid="ops-voice">
            <div className="stat">
              <span className="stat-label">Short sentence, middle</span>
              <span className="stat-value">{seconds(short?.total.mid ?? null)}</span>
              <span className="stat-hint">
                {short?.total.mid == null
                  ? "None timed yet"
                  : `${short.total.mid <= data.target_ms ? "Within" : "Over"} the ${data.target_ms / 1000} s aimed at`}
              </span>
            </div>
            <div className="stat">
              <span className="stat-label">Short sentence, slowest in 20</span>
              <span className="stat-value">{seconds(short?.total.slow ?? null)}</span>
              <span className="stat-hint">{short?.total.slow == null ? "Needs 20 timed" : `Of ${count(short.timed)} timed`}</span>
            </div>
            <div className="stat">
              <span className="stat-label">Said</span>
              <span className="stat-value">{count(t.said)}</span>
              <span className="stat-hint">
                {count(data.people)} people, {count(data.businesses)} businesses
              </span>
            </div>
            <div className="stat">
              <span className="stat-label">Undone or put right</span>
              <span className="stat-value">{share(t.undone + t.put_right, t.said)}</span>
              <span className="stat-hint">{share(t.not_read, t.said)} not read</span>
            </div>
          </div>

          <h2>How long it takes</h2>
          <p className="hint">From the end of speaking to the line on screen: the middle one, then the slowest in 20.</p>
          <table className="cards" aria-label="How long it takes" data-testid="ops-voice-speed">
            <thead>
              <tr>
                <th>Where</th>
                <th>Timed</th>
                {PARTS.map(([k, l]) => (
                  <th key={k}>{l}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {data.places.map((p) => (
                <tr key={p.place}>
                  <td className="primary">{PLACES[p.place]}</td>
                  <td className="num" data-label="Timed">
                    {count(p.timed)} of {count(p.said)}
                  </td>
                  {PARTS.map(([k, l]) => (
                    <td key={k} className="num" data-label={l}>
                      {seconds(p[k].mid)}
                      <div className="hint">{seconds(p[k].slow)}</div>
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
          <p className="hint" style={{ marginTop: 10 }}>
            The parts&apos; middles do not add up to the middle of the whole. Timed to the screen: only those sent at the first try, with the person still
            there. In a chat, only Taskiem&apos;s own parts are known.
          </p>

          <h2>By area</h2>
          <Uses rows={data.areas} first="Area" label="By area" testid="ops-voice-areas" />

          <h2>By language</h2>
          <Uses rows={data.languages} first="Language" label="By language" testid="ops-voice-languages" />
          <p className="hint" style={{ marginTop: 10 }}>
            Asked: Taskiem understood part and asked for the rest. Not read: heard, not understood. Put right: the person changed the words, or said &ldquo;no,
            it was 3&rdquo;. Records changed on another page, and recordings deleted since, are not counted.
          </p>
        </>
      )}
    </>
  );
}
