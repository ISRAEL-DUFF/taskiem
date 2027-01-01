import { describe, expect, it } from "vitest";
import { groupRows, groupTitle } from "./notifications";

describe("notification settings", () => {
  it("labels the known groups", () => {
    const rows = groupRows([
      { group: "failures", chat: true, email: true },
      { group: "finished", chat: false, email: false },
    ]);
    expect(rows.map((r) => r.title)).toEqual(["Automatic jobs that fail", "Jobs you started that finish"]);
    expect(rows[1]?.email?.label).toBe("Jobs you started that finish by email");
    expect(rows[0]?.chat.label).toBe("Automatic jobs that fail on WhatsApp or Telegram");
  });

  it("asks only an owner about failed runs, which nobody else is sent", () => {
    const all = [
      { group: "failures", chat: true, email: true },
      { group: "finished", chat: false, email: false },
    ];
    expect(groupRows(all, false).map((r) => r.title)).toEqual(["Jobs you started that finish"]);
    expect(groupRows(all, true)).toHaveLength(2);
  });

  it("names the money group's two summaries and says owners get them", () => {
    const [money] = groupRows([{ group: "money", chat: true, email: false }]);
    expect(money?.title).toBe("Money summaries");
    expect(money?.chat).toEqual({ label: "Daily money summary (chat)", caption: "Daily money summary" });
    expect(money?.email?.label).toBe("Monthly money email");
    expect(money?.hint).toMatch(/Owners get them unless they turn them off/);
    expect(money?.setting).toEqual({ group: "money", chat: true, email: false });
  });

  it("shows a group it does not know with plain labels", () => {
    const rows = groupRows([
      { group: "late_payments", chat: false, email: true },
      { group: "toString", chat: false, email: false },
    ]);
    expect(rows[0]).toMatchObject({ title: "Late payments", hint: "", chat: { label: "Late payments on WhatsApp or Telegram" }, email: { label: "Late payments by email" } });
    expect(rows[1]?.title).toBe("ToString");
  });

  it("copes with nothing, and with odd entries", () => {
    expect(groupRows(undefined)).toEqual([]);
    expect(groupRows([null as never, { group: 3 } as never])).toEqual([]);
    expect(groupTitle("__")).toBe("Other");
  });

  it("tells the changes a person makes on their chat only", () => {
    const [changes] = groupRows([{ group: "changes", chat: true, email: false }]);
    expect(changes?.title).toBe("Changes you make");
    expect(changes?.email).toBeNull();
  });
});
