// Reading account details from photos (I2; the app's photo_text.dart): a
// form's "From a photo" button, and the words of a photo read on this
// device (src/lib/photoText.ts), and a chat's photo fetched the way the
// chat shows it (same origin, with the session) and read here. The words
// go on to Taskiem's readers, with from: "photo".
// What this device finds nothing in (handwriting, mostly) is read by
// Taskiem's AI by itself (I3, src/lib/photoAI.ts; POST /v1/photo-text),
// unless an owner turned that off; its words go on as the device's do.

import { useEffect, useState } from "react";
import { getBlob } from "../api";
import { Icon } from "../icons";
import { aiOn, aiPhotoSetting, listLong, readPhotoAI } from "../lib/photoAI";
import { readHereOnly, readOnDevice, readPhotoText } from "../lib/photoText";
import { toast, untoast, type ToastKind } from "../toast";

/** One photo read at a time. */
let reading = false;

/** Whether a photo is being read just now. */
export const readingPhoto = () => reading;

/** Said while a chat's photo is read. */
export const readingWords = "Reading the photo…";

/** A photo in a chat (only on the server, at url), fetched as the chat
 * fetches it to show it, to be read (readPhoto); null when it could not be
 * (said). */
export async function chatPhoto(url: string): Promise<Blob | null> {
  if (reading) return null;
  try {
    return await getBlob(url);
  } catch {
    toast("That photo could not be got just now. Try again.", "error");
    return null;
  }
}

/** What a flow does with a photo's words: null when it used them (or said
 * why not), else what to say because nothing was found in them. */
export type UseWords = (words: string, byAI: boolean) => Promise<string | null>;

/** Reads a photo and gives its words to use: on this device, then, when
 * that finds nothing, by Taskiem's AI. What neither reads is said. inChat:
 * "Reading the photo…" is said meanwhile (a form's button says it itself).
 * Errors from use are thrown. */
export async function readPhoto(photo: Blob, use: UseWords, inChat = false): Promise<void> {
  if (reading) return;
  reading = true;
  try {
    if (inChat) toast(readingWords, "info");
    let words = "";
    let said: string | null = "No words in that photo. Type it in.";
    let kind: ToastKind = "info";
    try {
      words = (await readPhotoText(photo)).trim();
    } catch {
      said = "This browser could not read that photo. Type it in.";
      kind = "error";
    }
    if (words) said = await use(words, false);
    if (said === null) return;
    if (aiOn(await aiPhotoSetting())) {
      if (inChat) toast(readingWords, "info");
      await readWithAI(photo, use);
      return;
    }
    // "Reading the photo…" is over: it would cover what is said now.
    untoast(readingWords);
    toast(said, kind);
  } finally {
    reading = false;
  }
}

/** The photo read by Taskiem's AI, and its words given to use; false when
 * nothing came of it (said, a refusal in the server's words). */
export async function readWithAI(photo: Blob, use: UseWords): Promise<boolean> {
  let read;
  try {
    read = await readPhotoAI(photo);
  } catch (e) {
    untoast(readingWords);
    toast(e instanceof Error ? e.message : "The photo could not be read just now. Try again.", "error");
    return false;
  }
  untoast(readingWords);
  if (!read.text) {
    toast("No words could be read in that photo. Type it in.", "info");
    return false;
  }
  const said = await use(read.text, true);
  if (said !== null) toast(said, "info");
  if (read.truncated) toast(listLong, "info");
  return said === null;
}

/** A form's "From a photo" button: the file picker (a phone offers its
 * camera too; nothing is forced), and beside it who may read the photo. While busy it says the photo is being read
 * (the first time, the reader is fetched once, about 7 MB). */
export function PhotoReadButton({
  label,
  describe,
  busy,
  disabled,
  onPhoto,
  testid = "photo-read",
}: {
  label: string;
  /** What the button does, for those who hear the page. */
  describe: string;
  busy: boolean;
  disabled?: boolean;
  onPhoto: (photo: File) => void;
  testid?: string;
}) {
  // Said only once it is known whether the AI may read it.
  const [note, setNote] = useState("");
  useEffect(() => {
    let here = true;
    void aiPhotoSetting().then((s) => here && setNote(aiOn(s) ? readOnDevice : readHereOnly));
    return () => {
      here = false;
    };
  }, []);
  return (
    <div className="photo-read" data-testid={testid}>
      <label className={`button small photo-read-pick${busy || disabled ? " off" : ""}`}>
        <input
          type="file"
          accept="image/*"
          className="sr-only"
          disabled={busy || disabled}
          aria-label={describe}
          onChange={(e) => {
            const f = e.target.files?.[0];
            e.target.value = "";
            if (f) onPhoto(f);
          }}
          data-testid={`${testid}-file`}
        />
        <Icon name="camera" />
        <span aria-hidden="true">{busy ? "Reading the photo…" : label}</span>
      </label>
      <span className="photo-read-note" aria-live="polite" data-testid={`${testid}-note`}>
        {busy ? "The first time takes longer: the reader is fetched once." : note}
      </span>
    </div>
  );
}
