import type { Page } from "@playwright/test";

// A tool's answers of every kind (docs/spec/workflow-app-screens.md, S4),
// stood in for where a test looks at how they are drawn: the API's own
// tests answer them for real (api/workflow_parts_test.go).

const lines = (m: Record<string, string>) => Object.entries(m).map(([label, value]) => ({ label, value }));
const steps = [
  { title: "Measured", sub: "12 December", state: "done" },
  { title: "Cutting", sub: "With Musa", state: "now" },
  { title: "First fitting", state: "next" },
  { title: "Ready to collect", state: "next" },
];
const done = { status: "completed" };
const opens = (label: string, icon: string) => ({ label, tool: "x", icon, token: `t-${icon}` });
const photo = { words: "A navy blue agbada", token: "0.a1b2" };

const full = {
  title: "Agbada, navy blue",
  sub: "A-1024 · Tunde Bello",
  sections: [
    { ...done, type: "steps", title: "Where it is", steps },
    { ...done, type: "list", title: "Payments", rows: [{ title: "3 December", sub: "By transfer", value: "₦20,000", actions: [opens("Receipt", "receipt")] }, { title: "12 December", value: "₦15,000" }] },
    { ...done, type: "progress", title: "Paid so far", progress: { value: "₦35,000", target: "₦45,000", percent: 78 } },
    { ...done, type: "text", text: "Bring your shoes to the fitting, so the length is right." },
  ],
};

export const drawnAnswers = {
  steps: { ...done, type: "steps", title: "Agbada, navy blue", steps, full, buttons: [{ label: "Call Tunde", call: "+2348031234567" }, opens("Move it on", "truck")] },
  people: {
    ...done, type: "people", title: "Week 6 of 12", state: { text: "Open", tone: "good" },
    people: [
      { name: "Ada Obi", state: "done", word: "Paid" }, { name: "Chidi Okafor", state: "done", word: "Paid", turn: true }, { name: "Emeka Nwosu", state: "waiting", word: "Not yet" },
      { name: "Funmi Ade", state: "late", word: "Owing", sub: "2 weeks" }, { name: "Bola Ade", state: "no", word: "Left" },
    ],
    lines: lines({ "Collects this week": "Chidi Okafor", "In so far": "₦80,000 of ₦120,000" }), buttons: [opens("Remind them", "bell")],
  },
  home: {
    ...done, type: "home", title: "Accessible note", text: "Good morning, Ada. Here is how today is going.",
    tiles: [{ label: "Sold today", value: "₦184,500" }, { label: "To deliver", value: "6", sub: "2 are late" }, { label: "Owed to us", value: "₦96,000" }, { label: "Running low", value: "4", sub: "items" }],
    buttons: [opens("Log a sale", "money"), opens("Deliveries", "truck"), opens("Debtors", "people"), opens("Stock", "box")],
  },
  photo: {
    ...done, type: "card", title: "Navy blue agbada", ref: "ST-018", amount_kobo: 4500000, photo, full, lines: lines({ Cloth: "Cashmere, 5 yards", Takes: "10 days" }),
    buttons: [{ label: "Call Musa", call: "+2348030000000" }, { label: "See it", link: "https://www.ada.example/agbada" }, opens("Start an order", "cart")],
  },
  list: {
    ...done, type: "list", title: "Paid this week",
    rows: [
      { title: "Tunde Bello", sub: "Agbada", value: "₦20,000", state: { text: "Part", tone: "warn" }, actions: [{ label: "Call", call: "+2348051112222" }, opens("Remind", "bell")] },
      { title: "Kemi Adeyemi", sub: "Two gowns", value: "₦68,000", state: { text: "Full", tone: "good" } },
      { title: "Bayo Ade", sub: "Senator wear", value: "₦35,000" },
    ],
  },
  progress: { ...done, type: "progress", title: "Sales this month", progress: { value: "₦1,240,000", target: "₦2,000,000", percent: 62 }, lines: lines({ "Days left": "12", "Selling most": "Senator wear" }) },
  words: { ...done, type: "text", title: "Accessible note", text: "Behind the market, by the blue gate.", photo, buttons: [{ label: "Call us", call: "+2348031234567" }] },
};
export type Drawn = keyof typeof drawnAnswers;

const cloth = `<svg xmlns="http://www.w3.org/2000/svg" width="640" height="320"><rect width="640" height="320" fill="#1f3262"/><path d="M0 320L320 0M160 320L480 0M320 320L640 0" stroke="#c9a254" stroke-width="5"/></svg>`;

/** Every run answers [kind] from now on; what was asked for is given back. */
export async function answerWith(page: Page, kind: Drawn): Promise<string[]> {
  const asked: string[] = [];
  const at = /\/runs\/[^/]+\/answer/;
  await page.unroute(at);
  await page.route(at, (r) => {
    asked.push(r.request().url());
    return /\/photos\//.test(r.request().url())
      ? r.fulfill({ status: 200, contentType: "image/svg+xml", body: cloth })
      : r.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(drawnAnswers[kind]) });
  });
  return asked;
}
