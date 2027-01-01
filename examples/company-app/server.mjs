// A small company system behind a Taskiem app: a savings club. Copy it, and
// put your own database where the Maps are.
//
//   TASKIEM_APP_KEY=tak_… node server.mjs
//
// It listens on port 8080. Put it behind https on your own website's
// address, and give that address under Your app, Connection.
import http from "node:http";
import { app, ask, askPin, card, home, list, pay, sorry, text, wrongPin } from "./taskiem.mjs";

const naira = (n) => "₦" + n.toLocaleString("en-NG");

// Your database. People are found by the phone number Taskiem proved.
const members = new Map([["+2348031234567", { name: "Tolu", saved: { rent: 40_000, everyday: 10_000 }, pin: "4821", tries: 3, lines: [] }]]);
// What a test sees, when you press Check or Try a request, and in the
// examples you make for Discover: a made-up person, and nobody's money.
const tests = new Map([["cus_test0000000000000000", { name: "Ada", saved: { rent: 25_000, everyday: 5_000 }, pin: "0000", tries: 3, lines: [{ title: "Saved", value: "₦5,000" }] }]]);
const asked = new Map(); // what we asked to be paid, by our own number for it
const counted = new Set(); // payments counted already

const goals = [{ value: "rent", label: "Rent" }, { value: "everyday", label: "Everyday" }];

// Whose data: always q.customer, never q.input.
const member = (q) => (q.test ? tests.get(q.customer.id) : members.get(q.customer.phone));
const known = (fn) => (q) => {
  const m = member(q);
  return m ? fn(q, m) : sorry("We do not know this phone number yet. Visit us to join.");
};

const { listener } = app({
  // Both keys while one is being changed.
  keys: [process.env.TASKIEM_APP_KEY, process.env.TASKIEM_APP_NEXT_KEY],
  pinKey: process.env.TASKIEM_PIN_KEY,
  commands: {
    home: known((q, m) => home(`Hello ${m.name}`, [{ label: "Rent", value: naira(m.saved.rent) }, { label: "Everyday", value: naira(m.saved.everyday) }], { buttons: [{ label: "Save", command: "save" }] })),
    statement: known((q, m) => list("Statement", m.lines.slice(-20).reverse(), { empty: "Nothing yet." })),
    save: known((q, m) => {
      const { amount, goal } = q.input;
      const pairs = [{ label: "Into", value: goal }, { label: "Now holds", value: naira(m.saved[goal]) }];
      if (q.preview) return card(`Save ${naira(amount)}`, { pairs });
      const ref = `save-${q.request}`;
      if (!q.test) asked.set(ref, { phone: q.customer.phone, goal });
      return pay(amount * 100, `Savings: ${goal}`, ref, card(`Save ${naira(amount)}`, { pairs }));
    }),
    withdraw: known((q, m) => {
      const { amount, from } = q.input;
      if (!from) return ask("Which savings?", { name: "from", choices: goals.map((g) => ({ ...g, sub: naira(m.saved[g.value]) })) });
      if (!(amount <= (m.saved[from] ?? 0))) return sorry(`You have ${naira(m.saved[from] ?? 0)} there.`);
      if (q.preview) return text(`Withdraw ${naira(amount)}. It is ready at our office tomorrow.`);
      if (m.tries === 0) return sorry("Your PIN is locked. Call us to open it.");
      if (!q.pin) return askPin(`Withdraw ${naira(amount)}`);
      if (q.openPin() !== m.pin) return --m.tries ? wrongPin(m.tries) : sorry("Your PIN is locked. Call us to open it.");
      m.tries = 3;
      m.saved[from] -= amount;
      m.lines.push({ title: "Withdrawn", value: naira(amount) });
      return card("Ready tomorrow", { pairs: [{ label: "Amount", value: naira(amount) }] });
    }),
  },
  on: {
    // Money that came. Told again until we answer, so count it once.
    paid: ({ paid }) => {
      const a = asked.get(paid.ref);
      const m = a && members.get(a.phone);
      if (!m) return sorry("We have your money and will call you.");
      if (!counted.has(paid.payment)) {
        counted.add(paid.payment);
        m.saved[a.goal] += paid.amount_kobo / 100;
        m.lines.push({ title: "Saved", value: naira(paid.amount_kobo / 100) });
      }
      return card("Saved", { pairs: [{ label: "Now holds", value: naira(m.saved[a.goal]) }] });
    },
  },
});

const port = Number(process.env.PORT ?? 8080);
const server = http.createServer(listener).listen(port, () => console.log(`Listening on ${server.address().port}`));
