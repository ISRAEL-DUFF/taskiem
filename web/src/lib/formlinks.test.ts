import { describe, expect, it } from "vitest";
import { linkRows, type SentLink } from "./formlinks";

const link = (id: string, state: SentLink["state"], to?: string): SentLink => ({ id, state, to, created_at: to ? "b" : "a", expires_at: "z" });

describe("a form's one-time links", () => {
  it("has a row for each person, and one for open links made together", () => {
    const rows = linkRows([link("1", "waiting", "•••4567"), link("2", "used", "v•••@example.com"), link("3", "used"), link("4", "waiting"), link("5", "waiting"), link("6", "ended")], (at) => at);
    expect(rows).toEqual([
      { id: "1", title: "•••4567", says: "Not used yet. Works until z", waiting: ["1"] },
      { id: "2", title: "v•••@example.com", says: "Used", waiting: [] },
      { id: "a", title: "4 open links, made a", says: "1 used, 2 not used yet, 1 does not work any more. Until z", waiting: ["4", "5"] },
    ]);
  });
});
