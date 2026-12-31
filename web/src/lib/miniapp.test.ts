import { describe, expect, it, vi } from "vitest";
import { inTelegram, isDark, miniAppData, readMiniApp, startMiniApp, telegramBack } from "./miniapp";
import { holdYouMoney, setYouMoney, youMoneyOn } from "./youMoney";

describe("a page inside Telegram", () => {
  it("reads what Telegram put after the #", () => {
    const hash = `#tgWebAppData=${encodeURIComponent("user=%7B%7D&hash=ab")}&tgWebAppVersion=8.0&tgWebAppThemeParams=${encodeURIComponent('{"bg_color":"#17212b"}')}`;
    expect(readMiniApp(hash)).toEqual({ data: "user=%7B%7D&hash=ab", dark: true, version: 8 });
    expect(readMiniApp("")).toEqual({ data: "", dark: false, version: 0 });
    expect(readMiniApp("#tgWebAppData=x&tgWebAppThemeParams=nonsense")).toEqual({ data: "x", dark: false, version: 0 });
  });

  it("knows a dark ground from a light one", () => {
    expect(isDark("#17212b")).toBe(true);
    expect(isDark("#ffffff")).toBe(false);
    expect(isDark(undefined)).toBe(false);
  });

  it("signs every call as Telegram did, with no session's cookie", async () => {
    const calls: RequestInit[] = [];
    vi.stubGlobal("fetch", (_: string, init: RequestInit) => {
      calls.push(init);
      return Promise.resolve(new Response("{}", { status: 200 }));
    });
    const { get } = await import("../api");
    await get("/v1/me/apps");
    expect(calls[0]?.credentials).toBe("same-origin");
    expect(calls[0]?.headers).not.toHaveProperty("X-Telegram-Init-Data");
    expect(inTelegram()).toBe(false);
    startMiniApp({ data: "signed", version: 6 });
    expect([inTelegram(), miniAppData(), telegramBack()]).toEqual([true, "signed", false]);
    await get("/v1/me/apps");
    expect(calls[1]?.credentials).toBe("omit");
    expect(calls[1]?.headers).toMatchObject({ "X-Telegram-Init-Data": "signed", "X-Taskiem-Request": "1" });
    vi.unstubAllGlobals();
  });

  it("is a person's own, whatever the browser's session says", () => {
    expect(youMoneyOn()).toBe(false);
    holdYouMoney();
    setYouMoney(false);
    expect(youMoneyOn()).toBe(true);
  });
});
