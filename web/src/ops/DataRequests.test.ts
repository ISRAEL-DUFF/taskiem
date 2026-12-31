import { expect, test } from "vitest";
import type { OpsDataRequest } from "./client";
import { day, stands } from "./DataRequests";

const q = (more: Partial<OpsDataRequest>): OpsDataRequest => ({
  id: 1, kind: "delete", contact: "a@b.test", note: "x", received_on: "2027-01-04", due_on: "2027-02-03", late: false, person: null, warned_at: null, delete_from: null,
  closed_at: null, closed_by: null, outcome: null, closing_note: null, deleting: false, ...more,
});

test("where a data request stands", () => {
  const now = Date.parse("2027-01-10T09:00:00Z");
  expect(stands(q({}), now)).toBe("To answer");
  expect(stands(q({ late: true }), now)).toBe("Late");
  expect(stands(q({ delete_from: "2027-01-11T09:00:00Z" }), now)).toBe("Its owner was written to");
  expect(stands(q({ delete_from: "2027-01-09T09:00:00Z" }), now)).toMatch(/can be deleted/);
  expect(stands(q({ delete_from: "2027-01-09T09:00:00Z", deleting: true }), now)).toMatch(/Requests/);
  expect(stands(q({ outcome: "refused" }), now)).toBe("Refused");
  expect(day("2027-02-03")).toBe("3 February 2027");
});
