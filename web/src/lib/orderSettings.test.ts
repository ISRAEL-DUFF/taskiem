import { describe, expect, it } from "vitest";
import {
  autoAcceptLine,
  autoAcceptNotice,
  autoAcceptTitle,
  changedFields,
  dayEndOptions,
  dropSecondStepAsk,
  emptyStageWords,
  idleOptions,
  minutesLabel,
  nameOk,
  savedNotice,
  showWaitLine,
  showWaitNotice,
  showWaitSwitchName,
  showWaitTitle,
  someAutoAccept,
  timeLabel,
  type OrderSettings,
} from "./orderSettings";

const S: OrderSettings = {
  working_on: true,
  working_name: "Preparing",
  ready_on: true,
  ready_name: "Ready",
  on_the_way_on: true,
  on_the_way_name: "On the way",
  day_end: "22:00",
  take_idle_minutes: 30,
};

describe("auto-accept rows", () => {
  it("one place is the business's own row, never Main", () => {
    expect(autoAcceptTitle({ id: "p1", name: "Main", main: true }, 1)).toBe("Accept every order by itself");
    expect(autoAcceptNotice(true, "Accept every order by itself", 1)).toBe("Auto-accept on");
    expect(autoAcceptNotice(false, "Accept every order by itself", 1)).toBe("Auto-accept off");
  });
  it("several places are named", () => {
    expect(autoAcceptTitle({ id: "p1", name: "Yaba kitchen" }, 2)).toBe("Yaba kitchen");
    expect(autoAcceptTitle({ id: "p1", name: " " }, 2)).toBe("A place with no name");
    expect(autoAcceptNotice(true, "Yaba kitchen", 2)).toBe("Auto-accept on for Yaba kitchen");
  });
  it("says what happens", () => {
    expect(autoAcceptLine(true)).toBe("Customers and businesses");
    expect(autoAcceptLine(false)).toBe("Every order waits for someone");
  });
  it("the queue's empty To accept", () => {
    expect(someAutoAccept([{ id: "a", name: "A" }, { id: "b", name: "B", auto_accept: true }])).toBe(true);
    expect(someAutoAccept(undefined)).toBe(false);
    expect(emptyStageWords("to_accept", "To accept", true)).toBe("Nothing to accept. Auto-accept is on.");
    expect(emptyStageWords("to_accept", "To accept", false)).toBe("Nothing in To accept right now.");
    expect(emptyStageWords("working", "Cooking", true)).toBe("Nothing in Cooking right now.");
    expect(emptyStageWords(undefined, undefined, false)).toBe("No orders here right now.");
  });
});

describe("the day", () => {
  it("labels times as people say them", () => {
    expect(timeLabel("22:00")).toBe("10pm");
    expect(timeLabel("18:00")).toBe("6pm");
    expect(timeLabel("00:00")).toBe("Midnight");
    expect(timeLabel("01:00")).toBe("1am");
    expect(timeLabel("12:00")).toBe("Midday");
    expect(timeLabel("21:30")).toBe("9:30pm");
    expect(timeLabel("late")).toBe("late");
  });
  it("offers whole hours from 6pm to 3am, keeping the business's own", () => {
    expect(dayEndOptions("22:00").map((o) => o.label)).toEqual(["6pm", "7pm", "8pm", "9pm", "10pm", "11pm", "Midnight", "1am", "2am", "3am"]);
    expect(dayEndOptions("21:30")[0]).toEqual({ value: "21:30", label: "9:30pm" });
  });
  it("idle times", () => {
    expect(idleOptions(30).map((o) => o.label)).toEqual(["15 minutes", "30 minutes", "45 minutes", "1 hour", "1 hour 30 minutes", "2 hours"]);
    expect(idleOptions(20).map((o) => o.value)).toEqual([15, 20, 30, 45, 60, 90, 120]);
    expect(minutesLabel(1)).toBe("1 minute");
  });
});

describe("what is sent", () => {
  it("only the fields that changed", () => {
    expect(changedFields(S, { working_name: "Cooking", ready_name: "Ready" })).toEqual({ working_name: "Cooking" });
    expect(changedFields(S, { working_name: "  Preparing " })).toEqual({});
    expect(changedFields(S, { on_the_way_on: false })).toEqual({ on_the_way_on: false });
    expect(changedFields(S, { day_end: "23:00", take_idle_minutes: 30 })).toEqual({ day_end: "23:00" });
  });
  it("a missing second step and an empty one are the same", () => {
    expect(changedFields(S, { working2_name: "" })).toEqual({});
    expect(changedFields(S, { working2_name: "Packing" })).toEqual({ working2_name: "Packing" });
    expect(changedFields({ ...S, working2_name: "Packing" }, { working2_name: " " })).toEqual({ working2_name: "" });
  });
  it("names are 1 to 30 letters", () => {
    expect(nameOk("Cooking")).toBe(true);
    expect(nameOk("  ")).toBe(false);
    expect(nameOk("", true)).toBe(true);
    expect(nameOk("x".repeat(31))).toBe(false);
  });
  it("says what was saved", () => {
    expect(savedNotice({ working_name: "Cooking" }, { ...S, working_name: "Cooking" })).toBe("Name saved");
    expect(savedNotice({ ready_on: false }, { ...S, ready_on: false })).toBe("Ready is not used");
    expect(savedNotice({ day_end: "00:00" }, { ...S, day_end: "00:00" })).toBe("The day ends at Midnight");
    expect(savedNotice({ take_idle_minutes: 60 }, { ...S, take_idle_minutes: 60 })).toBe("Orders are let go after 1 hour");
    expect(savedNotice({ working2_name: "" }, S)).toBe("No second step");
  });
  it("says where the second step's orders go before it is dropped", () => {
    const two = { ...S, working2_name: "Packing" };
    expect(dropSecondStepAsk(two)).toBe("Stop using Packing? Unfinished orders in Packing move to Ready. Nobody is told.");
    expect(dropSecondStepAsk({ ...two, ready_on: false })).toContain("move to On the way.");
    expect(dropSecondStepAsk({ ...two, ready_on: false, on_the_way_on: false })).toContain("move to Preparing.");
  });
});

describe("Customers: the usual time on their order", () => {
  const one = { id: "a", name: "Main" };
  it("is the switch's own words with one place, each place's name with several", () => {
    expect(showWaitTitle(one, 1)).toBe("Show how long orders usually take");
    expect(showWaitTitle({ id: "b", name: "Lekki branch" }, 2)).toBe("Lekki branch");
    expect(showWaitTitle({ id: "c", name: " " }, 2)).toBe("A place with no name");
    expect(showWaitSwitchName(one, 1)).toBe("Show how long orders usually take");
    expect(showWaitSwitchName({ id: "b", name: "Lekki branch" }, 2)).toBe("Show how long orders usually take at Lekki branch");
  });
  it("says what customers see, and what was saved", () => {
    expect(showWaitLine(false)).toBe("Off: customers see the stage only");
    expect(showWaitLine(true)).toBe("On: customers see how long orders usually take to be ready");
    expect(showWaitNotice(true, "Show how long orders usually take", 1)).toBe("Customers now see how long orders usually take");
    expect(showWaitNotice(false, "Lekki branch", 2)).toBe("Customers now see the stage only at Lekki branch");
  });
});
