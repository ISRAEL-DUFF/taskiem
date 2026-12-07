import { describe, expect, it } from "vitest";
import { ApiError, OFFLINE } from "../api";
import { NO_NETWORK, insertWords, overBy, overWords, setVoiceTypeOn, takeOut, voiceMarks, voiceTypeBox, voiceTypeOn, voiceTypeProblem } from "./voiceType";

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

describe("spoken marks", () => {
  it("makes the marks and spaces them", () => {
    expect(voiceMarks("Amina is careful full stop she helps others comma always")).toBe("Amina is careful. She helps others, always");
    expect(voiceMarks("is it ready question mark yes exclamation mark")).toBe("Is it ready? Yes!");
    expect(voiceMarks("three things colon rice new line beans")).toBe("Three things: rice\nBeans");
    expect(voiceMarks("first full stop new paragraph second period")).toBe("First.\n\nSecond.");
  });
  it("keeps the service's own punctuation", () => {
    expect(voiceMarks("She reads well. Visit taskiem.com at 10:30.")).toBe("She reads well. Visit taskiem.com at 10:30.");
    expect(voiceMarks("She reads well. full stop")).toBe("She reads well.");
  });
});

describe("the words in at the cursor", () => {
  it("into an empty box, with a capital", () => {
    const r = insertWords("", 0, 0, "amina is careful.");
    expect(r.value).toBe("Amina is careful.");
    expect(r.inserted).toEqual({ from: 0, to: 17, text: "Amina is careful." });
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
    expect(voiceTypeProblem(new ApiError(0, OFFLINE)).text).toBe(NO_NETWORK);
    expect(voiceTypeProblem(new ApiError(409, "voice_off", [], { error: "voice_off" })).off).toBe(true);
    expect(voiceTypeProblem(new ApiError(503, "unavailable", [], { error: "unavailable" })).off).toBe(true);
    expect(voiceTypeProblem(new ApiError(429, "over_day", [], { error: "over_day", message: "Over today's voice minutes." })).text).toBe("Over today's voice minutes.");
    expect(voiceTypeProblem(new ApiError(422, "nothing_heard", [], { error: "nothing_heard" })).text).toBe("Nothing heard: try again closer to the microphone.");
  });
  it("the server's own words where it has them, ours otherwise", () => {
    expect(voiceTypeProblem(new ApiError(409, "voice_off", [], { error: "voice_off", code: "voice_off", message: "Voice is off here." })).text).toBe("Voice is off here.");
    expect(voiceTypeProblem(new ApiError(502, "no_answer", [], { error: "no_answer", code: "no_answer" })).text).toBe("Couldn't hear it this time: try again.");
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
