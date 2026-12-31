import { readFileSync, readdirSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";
import { ApiError, OFFLINE } from "../api";
import { NO_NETWORK_AFTER, insertWords, overBy, overWords, setVoiceTypeOn, takeOut, voiceTypeBox, voiceTypeOn, voiceTypeProblem } from "./voiceType";

describe("which boxes get the microphone", () => {
  it("3 lines or more, or a limit of 200 or more", () => {
    expect(voiceTypeBox({ rows: 3 })).toBe(true);
    expect(voiceTypeBox({ rows: 6 })).toBe(true);
    expect(voiceTypeBox({ rows: 2, maxLength: 500 })).toBe(true);
    expect(voiceTypeBox({ maxLength: 200 })).toBe(true);
  });
  it("short boxes keep only the keyboard", () => {
    expect(voiceTypeBox({ rows: 2 })).toBe(false);
    expect(voiceTypeBox({ rows: 2, maxLength: 199 })).toBe(false);
    expect(voiceTypeBox({ rows: 1, maxLength: 120 })).toBe(false);
    expect(voiceTypeBox({})).toBe(false);
  });
});

describe("every long box has the microphone", () => {
  // Each VoiceTextarea on a page is long (3 lines, or a limit of 200 or
  // more) unless it says voice={false}: a box for a reason or a comment
  // without a limit had no microphone (ChatMoney, ChatAlerts, Approvals).
  it("no box is left short by mistake", () => {
    const dir = resolve(__dirname, "..", "pages");
    const short: string[] = [];
    for (const f of readdirSync(dir).filter((x) => x.endsWith(".tsx"))) {
      const src = readFileSync(resolve(dir, f), "utf8");
      for (const m of src.matchAll(/<VoiceTextarea\b([\s\S]*?)\/>/g)) {
        const a = m[1] ?? "";
        if (a.includes("voice={false}")) continue;
        const rows = Number(/rows=\{(\d+)\}/.exec(a)?.[1] ?? 2);
        const max = /maxLength=\{([^}]*)\}/.exec(a)?.[1];
        const long = rows >= 3 || (max !== undefined && (!/^\d+$/.test(max) || Number(max) >= 200));
        if (!long) short.push(`${f}:${src.slice(0, m.index).split("\n").length}`);
      }
    }
    expect(short).toEqual([]);
  });
});

describe("the words in at the cursor", () => {
  it("keeps a new line or a new paragraph said at the start or the end (VF5)", () => {
    // The server's words for "New paragraph. The next point." and "Dear Ada, new line".
    expect(insertWords("First point.", 12, 12, "\n\nThe next point.").value).toBe("First point.\n\nThe next point.");
    expect(insertWords("", 0, 0, "Dear Ada\n").value).toBe("Dear Ada\n");
    expect(insertWords("Dear Ada,End", 9, 9, "thank you\n").value).toBe("Dear Ada, thank you\nEnd");
  });
  it("into an empty box, with a capital", () => {
    const r = insertWords("", 0, 0, "amina is careful.");
    expect(r.value).toBe("Amina is careful.");
    expect(r.inserted).toEqual({ from: 0, to: 17, text: "Amina is careful.", replaced: "" });
  });
  it("after a sentence, spaced", () => {
    const r = insertWords("A good term.", 12, 12, "she helps others.");
    expect(r.value).toBe("A good term. She helps others.");
    expect(r.inserted.from).toBe(12);
    expect(r.inserted.text).toBe(" She helps others.");
  });
  it("in the middle, spaced both sides", () => {
    const r = insertWords("She is careful and kind.", 14, 14, "hardworking");
    expect(r.value).toBe("She is careful hardworking and kind.");
  });
  it("replacing a selection", () => {
    const r = insertWords("She is lazy.", 7, 11, "careful");
    expect(r.value).toBe("She is careful.");
  });
  it("Take it out puts back the selection the words replaced", () => {
    const r = insertWords("She is lazy.", 7, 11, "careful");
    expect(r.inserted.replaced).toBe("lazy");
    expect(takeOut(r.value, r.inserted)).toBe("She is lazy.");
  });
  it("puts the server's words in as they come: no marks made again", () => {
    // The server made the marks; "period" left in its words is its own.
    const r = insertWords("", 0, 0, "the school period ends at 2. Bring a colon test");
    expect(r.value).toBe("The school period ends at 2. Bring a colon test");
  });
  it("Take it out removes exactly what went in, while unchanged", () => {
    const r = insertWords("A good term.", 12, 12, "she helps others.");
    expect(takeOut(r.value, r.inserted)).toBe("A good term.");
    expect(takeOut(r.value.replace("helps", "aids"), r.inserted)).toBeNull();
    expect(takeOut("", null)).toBeNull();
  });
});

describe("over the limit", () => {
  it("counts what is over and says it", () => {
    expect(overBy("x".repeat(538), 500)).toBe(38);
    expect(overBy("x".repeat(500), 500)).toBe(0);
    expect(overBy("x".repeat(900), undefined)).toBe(0);
    expect(overWords(38)).toBe("38 over: shorten it to save, as you would a typed one.");
  });
});

describe("problems in words", () => {
  it("no network, voice off, over the allowance, nothing heard", () => {
    expect(voiceTypeProblem(new ApiError(0, OFFLINE)).text).toBe(NO_NETWORK_AFTER);
    expect(voiceTypeProblem(new ApiError(409, "voice_off", [], { error: "voice_off" })).off).toBe(true);
    expect(voiceTypeProblem(new ApiError(503, "unavailable", [], { error: "unavailable" })).off).toBe(true);
    expect(voiceTypeProblem(new ApiError(429, "over_day", [], { error: "over_day", message: "Over today's voice minutes." })).text).toBe("Over today's voice minutes.");
    expect(voiceTypeProblem(new ApiError(422, "nothing_heard", [], { error: "nothing_heard" })).text).toBe("Nothing heard: try again closer to the microphone.");
  });
  it("the same recording can be sent again only when nothing was wrong with it", () => {
    const again = (status: number, code: string) => !!voiceTypeProblem(new ApiError(status, code, [], { error: code, code })).again;
    expect(again(0, OFFLINE)).toBe(true);
    expect(again(502, "no_answer")).toBe(true);
    expect(again(500, "internal")).toBe(true);
    for (const [status, code] of [[409, "voice_off"], [503, "unavailable"], [429, "over_month"], [422, "nothing_heard"], [413, "too_large"], [415, "not_audio"]] as const) expect(again(status, code)).toBe(false);
  });

  it("the server's own words where it has them, ours otherwise", () => {
    expect(voiceTypeProblem(new ApiError(409, "voice_off", [], { error: "voice_off", code: "voice_off", message: "Voice is off here." })).text).toBe("Voice is off here.");
    expect(voiceTypeProblem(new ApiError(502, "no_answer", [], { error: "no_answer", code: "no_answer" })).text).toBe("What you said could not be written down just now. It is kept here: try again.");
    expect(voiceTypeProblem(new ApiError(400, "too_long", [], { error: "too_long", code: "too_long" })).text).toBe("That was longer than five minutes: say it in parts.");
    expect(voiceTypeProblem(new ApiError(413, "too_large", [], { error: "too_large" })).text).toBe("That recording is too big: say it in parts.");
    expect(voiceTypeProblem(new ApiError(415, "not_audio", [], { error: "not_audio" })).text).toBe("This browser's recording could not be read: type it instead.");
    expect(voiceTypeProblem(new ApiError(400, "length_unknown", [], { error: "length_unknown" })).off).toBeUndefined();
  });
});

describe("this person's own setting", () => {
  it("is on until turned off", () => {
    expect(voiceTypeOn()).toBe(true);
    setVoiceTypeOn(false);
    expect(voiceTypeOn()).toBe(false);
    setVoiceTypeOn(true);
    expect(voiceTypeOn()).toBe(true);
  });
});
