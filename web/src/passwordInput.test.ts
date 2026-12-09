import { describe, expect, it } from "vitest";
import { createElement } from "react";
import { renderToString } from "react-dom/server";
import { PasswordInput } from "./ui";

// The eye at the end of a password or secret box: hidden to start, an eye
// button named for what it shows, pressed or not, and the box's own value
// and autocomplete left as they were given.
describe("PasswordInput", () => {
  const html = (props: Parameters<typeof PasswordInput>[0]) => renderToString(createElement(PasswordInput, props));

  it("starts hidden, with Show password not pressed", () => {
    const out = html({ value: "correct horse", autoComplete: "current-password", onChange: () => {} });
    expect(out).toMatch(/<input[^>]*type="password"/);
    expect(out).toContain('value="correct horse"');
    expect(out).toContain('autoComplete="current-password"');
    expect(out).toMatch(/<button[^>]*type="button"[^>]*>.*<span class="sr-only">Show password<\/span><\/button>/);
    expect(out).not.toMatch(/<button[^>]*aria-label=/);
    expect(out).toContain('aria-pressed="false"');
    expect(out).toMatch(/<button[^>]*><svg/);
    expect(out).not.toContain(">Show<");
  });

  it("names the eye for a key", () => {
    const out = html({ what: "key", value: "", autoComplete: "off", onChange: () => {} });
    expect(out).toContain(">Show key</span>");
    expect(out).toContain('autoComplete="off"');
    expect(out).not.toContain('what="key"');
  });

  it("the button points at its box and is off with it", () => {
    const out = html({ id: "pw", disabled: true, value: "", onChange: () => {} });
    expect(out).toContain('aria-controls="pw"');
    expect(out).toMatch(/<button[^>]*disabled=""/);
  });

  it("keeps a name given on the box itself", () => {
    const out = html({ "aria-label": "Token", value: "", onChange: () => {} });
    expect(out).toContain('aria-label="Token"');
    expect(out).not.toContain("aria-labelledby");
  });
});
