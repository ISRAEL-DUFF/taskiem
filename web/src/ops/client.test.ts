import { describe, expect, it } from "vitest";
import { reportPageWords, type OpsReportPage } from "./client";

const page = (over: Partial<OpsReportPage>): OpsReportPage => ({
  site_id: "s",
  tenant_id: "t",
  business: "Bisi Bags",
  kind: "storefront",
  slug: "bisi-bags",
  open: 30,
  at_cap: true,
  dropped: 0,
  last_dropped_at: null,
  ...over,
});

describe("reportPageWords", () => {
  it("says a full page takes no more reports, and how many it left out", () => {
    expect(reportPageWords(page({}))).toBe("Full: it holds 30 open reports and takes no more.");
    expect(reportPageWords(page({ dropped: 1 }))).toBe("Full: it holds 30 open reports and takes no more. 1 report was left out since.");
    expect(reportPageWords(page({ dropped: 57 }))).toBe("Full: it holds 30 open reports and takes no more. 57 reports were left out since.");
  });
  it("says a page with room again was full", () => {
    expect(reportPageWords(page({ at_cap: false, open: 29, dropped: 3 }))).toBe("It was full, and 3 reports were left out. It has room again (29 open).");
  });
});
