import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { TABLE_STARTS, columnErrors, draftColumns, draftErrors, nameError, nameFrom, startColumns, type DraftColumn } from "./tables";

const col = (key: number, title: string, more: Partial<DraftColumn> = {}): DraftColumn => ({ key, title, type: "text", required: false, personal: false, ...more });

describe("the name workflows use", () => {
  it("is worked out from what an owner calls it", () => {
    expect(nameFrom("Amount owed (₦)")).toBe("amount_owed");
    expect(nameFrom("Ọjà tí a tà")).toBe("oja_ti_a_ta");
    expect(nameFrom("Ɗan kasuwa")).toBe("dan_kasuwa");
    expect(nameFrom("2nd phone")).toBe("c_2nd_phone");
    expect(nameFrom("名前")).toBe("column");
    expect(nameFrom("", [], "table")).toBe("table");
    expect(nameFrom("Debtors", ["debtors", "debtors_2"])).toBe("debtors_3");
  });
  it("is always one the server takes", () => {
    for (const t of ["ID", "Created at", "pg data", "xb-1", "x".repeat(90), `${"a".repeat(49)} b c`]) expect(nameError(nameFrom(t)), t).toBeNull();
  });
});

describe("the columns being made", () => {
  it("each get a name, never the same one twice", () => {
    const got = draftColumns([col(1, "Phone "), col(2, "Phone!"), col(3, "Other", { name: "phone_2" })]);
    expect(got.map((c) => c.name)).toEqual(["phone", "phone_3", "phone_2"]);
    expect(got[0]?.title).toBe("Phone");
    expect(columnErrors(got)).toEqual([]);
  });
  it("say what is wrong, by column", () => {
    const bad = draftErrors([col(1, "Name"), col(2, " "), col(3, "name"), col(4, "Area", { name: "Bad name" })]);
    expect(bad.get(1)).toBeUndefined();
    expect(bad.get(2)).toMatch(/name, or remove/);
    expect(bad.get(3)).toMatch(/two columns called name/);
    expect(bad.get(4)).toMatch(/lower-case/);
  });
});

describe("tables to start from", () => {
  it("can each be made as they stand", () => {
    for (const s of TABLE_STARTS) {
      const cs = startColumns(s.columns);
      expect(draftErrors(cs).size, s.key).toBe(0);
      expect(columnErrors(draftColumns(cs)), s.key).toEqual([]);
    }
  });
  it("Customers is the table templates know", () => {
    const known = JSON.parse(readFileSync(new URL("../../../templates/tables/customers.json", import.meta.url), "utf8")) as { name: string; title: string; columns: { name: string; title: string; type: string; required?: boolean }[] };
    const ours = TABLE_STARTS.find((s) => s.key === known.name);
    expect(ours?.title).toBe(known.title);
    expect(draftColumns(startColumns(ours?.columns ?? [])).map((c) => [c.name, c.title, c.type, c.required])).toEqual(known.columns.map((c) => [c.name, c.title, c.type, !!c.required]));
  });
});
