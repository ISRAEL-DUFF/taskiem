import { afterEach, expect, test, vi } from "vitest";
import { opsGet, opsPasskeySignIn, opsProbe, opsUnlock, opsUnlocked } from "./client";
import { idleFor } from "./Lock";

vi.mock("../passkeys", () => ({ assertFrom: () => Promise.resolve({}), createFrom: () => Promise.resolve({}) }));

test("half an hour without use locks, and not a moment before", () => {
  const at = 1_000_000_000;
  expect(idleFor(30, at, at + 30 * 60_000 - 1)).toBe(false);
  expect(idleFor(30, at, at + 30 * 60_000)).toBe(true);
});

afterEach(() => vi.unstubAllGlobals());

/** A server that is locked until open is set. */
function server() {
  const s = { open: false, asked: 0 };
  vi.stubGlobal("window", new EventTarget());
  vi.stubGlobal("fetch", () => {
    s.asked++;
    return Promise.resolve(s.open ? new Response('{"n":1}') : new Response('{"error":"locked","locked":true,"email":"ada@taskiem.test"}', { status: 423 }));
  });
  return s;
}

test("what was asked for while locked goes on once it opens", async () => {
  const s = server();
  const seen: string[] = [];
  window.addEventListener("taskiem:ops-locked", (e) => seen.push((e as CustomEvent<string>).detail));
  const both = Promise.all([opsGet("/a"), opsGet("/b")]);
  await vi.waitFor(() => expect(seen).toEqual(["ada@taskiem.test", "ada@taskiem.test"]));
  expect(s.asked).toBe(2);
  s.open = true;
  expect(await opsProbe(false)).toBe(true);
  opsUnlocked(true);
  expect(await both).toEqual([{ n: 1 }, { n: 1 }]);
});

test("signing out instead ends what was asked for", async () => {
  server();
  const asked = opsGet("/a");
  const failed = expect(asked).rejects.toMatchObject({ status: 401 });
  await vi.waitFor(async () => expect(await opsProbe(false)).toBe(false));
  opsUnlocked(false);
  await failed;
});

test("a new sign-in, or a session that ended, leaves no lock behind", async () => {
  server();
  const opened = vi.fn();
  window.addEventListener("taskiem:ops-unlocked", opened);
  const last = expect(opsGet("/a")).rejects.toMatchObject({ status: 401 });
  await new Promise((r) => setTimeout(r)); // it is locked now
  vi.stubGlobal("fetch", () => Promise.resolve(new Response('{"error":"sign in"}', { status: 401 })));
  await expect(opsUnlock()).rejects.toMatchObject({ status: 401 });
  expect(opened).toHaveBeenCalledTimes(1);
  await last;
  vi.stubGlobal("fetch", () => Promise.resolve(new Response('{"publicKey":{}}')));
  await opsPasskeySignIn();
  expect(opened).toHaveBeenCalledTimes(2);
});
