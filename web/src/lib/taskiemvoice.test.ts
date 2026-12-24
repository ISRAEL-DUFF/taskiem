import { describe, expect, it } from "vitest";
import {
  heardLine,
  heardWords,
  taskiemVoiceURL,
  voiceNoteState,
} from "./taskiemvoice";
import { setYouMoney } from "./youMoney";

describe("a voice note in the Taskiem chat", () => {
  it("plays while its recording is kept, and says when it is not", () => {
    const note = { kind: "voice", inbound: true };
    expect(
      voiceNoteState({ ...note, voice: { seconds: 4, playable: true } }),
    ).toBe("play");
    expect(
      voiceNoteState({ ...note, voice: { seconds: 4, playable: false } }),
    ).toBe("gone");
    // Never kept (before notes were kept, or voice notes off): the words.
    expect(voiceNoteState(note)).toBe("words");
    expect(voiceNoteState({ ...note, voice: null })).toBe("words");
    // Being sent, or not the person's own: the words.
    expect(
      voiceNoteState({
        ...note,
        local: true,
        voice: { seconds: 4, playable: true },
      }),
    ).toBe("words");
    expect(
      voiceNoteState({
        kind: "voice",
        inbound: false,
        voice: { seconds: 4, playable: true },
      }),
    ).toBe("words");
    expect(
      voiceNoteState({
        kind: "text",
        inbound: true,
        voice: { seconds: 4, playable: true },
      }),
    ).toBe("words");
  });

  it("plays from its own recording", () => {
    expect(taskiemVoiceURL("0190-ab")).toBe(
      "/v1/taskiem-chat/0190-ab/recording",
    );
  });

  it("plays from the person's own address on You", () => {
    setYouMoney(true);
    try {
      expect(taskiemVoiceURL("0190-ab")).toBe(
        "/v1/me/taskiem-chat/0190-ab/recording",
      );
    } finally {
      setYouMoney(false);
    }
  });

  it("quotes what was heard at the top of the reply", () => {
    expect(heardLine({ words: " sold three rice cash " })).toBe(
      "Heard: “sold three rice cash”",
    );
    expect(
      heardWords("Sold 3 Rice, 25kg bag: ₦144,000 (cash)", {
        words: "sold three rice cash",
        note: "Voice notes are in beta, so please check this.",
      }),
    ).toBe(
      "Heard: “sold three rice cash”\nSold 3 Rice, 25kg bag: ₦144,000 (cash)\nVoice notes are in beta, so please check this.",
    );
    // The note alone (a reply that is the beta line): no line twice.
    expect(
      heardWords("Voice notes are in beta, so please check this.", {
        words: "status",
      }),
    ).toBe("Heard: “status”\nVoice notes are in beta, so please check this.");
    expect(heardWords("Hello", null)).toBe("Hello");
    expect(heardWords("Hello", { words: "  " })).toBe("Hello");
  });
});
