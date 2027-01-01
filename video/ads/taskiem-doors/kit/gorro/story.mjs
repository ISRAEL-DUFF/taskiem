// The pretend company: who has what, and what each command answers. All of
// it is made up. Nothing here moves money; with real payments on, Taskiem
// does, and tells us (paid).
import { askPin, card, home, pay, sorry, text, wrongPin } from "./taskiem.mjs";

export const women = ["Bola Ige", "Ngozi Eze", "Amina Bello", "Funke Ojo", "Sade Musa", "Chioma Udo", "Halima Sani", "Risi Alabi"];
export const friends = ["Kunle Bada", "Ife Cole", "Uche Nwosu", "Seyi Akin", "Tayo Bello"];
export const guards = ["Emeka Obi", "Zainab Yusuf", "Dare Ojo"];

const WEEKLY = 10_000;
const TRIP = 500_000;
const HALL = 350_000;
/** What the film's people type: Tolu's code, and the three guards' PIN. */
export const CODE = "491735";
export const PIN = "4821";

const clone = (x) => structuredClone(x);
const drop = (o, k) => void Reflect.deleteProperty(o, k);
const naira = (n) => "₦" + n.toLocaleString("en-NG");
const part = (have, of) => Math.min(100, Math.floor((have * 100) / of));
const first = (who) => who.split(" ")[0];
const pair = (label, value) => ({ label, value });
const lower = (s) => String(s ?? "").trim().toLowerCase();

/** The story at its start. */
export const start = () => ({
  saved: {
    "Tolu Ade": { Rent: { have: 185_000, target: 400_000, last: "₦5,000, Monday" } },
    "Bola Ige": { "Shop rent": { have: 62_000, target: 150_000, last: "₦2,000, Friday" } },
    "Bisi Lawal": { "New sofa": { have: 64_000, target: 180_000, last: "₦4,000, Sunday" } },
  },
  ajo: { in: women.slice(0, 7), paid: women.slice(0, 5) },
  trip: { have: 145_000, last: "Kunle, ₦20,000", in: [...friends] },
  hall: { purse: 1_240_000, yes: [] },
  tries: {}, // PINs and codes got wrong
  asked: {}, // what we asked to be paid, by our own number for it
  counted: [], // payments counted already
  people: {}, // which customer is which part
});

/** Moves the story on, as the film does between two pictures. */
export const scenes = {
  start: () => start(),
  "ajo-all-paid": (s) => ({ ...s, ajo: { in: [...women], paid: [...women] } }),
  "ajo-new-week": (s) => ({ ...s, ajo: { ...s.ajo, paid: [] } }),
  "circle-2": (s) => ({ ...s, trip: { ...s.trip, have: 240_000, last: "Ife, ₦35,000" } }),
  "circle-3": (s) => ({ ...s, trip: { ...s.trip, have: 355_000, last: "Uche, ₦15,000" } }),
  "circle-4": (s) => ({ ...s, trip: { ...s.trip, have: 460_000, last: "Seyi, ₦50,000" } }),
  "cluster-fresh": (s) => ({ ...s, hall: start().hall, tries: {} }),
};

/**
 * The company's answers. `cast` is a phone number to a part, `real` whether
 * saving asks for a real payment of `most` naira or less.
 */
export function story({ name, word, cast, real, most }) {
  const buttons = [
    { label: "Save", command: "save" },
    { label: "Ajo", command: "ajo" },
    { label: "Circle", command: "circle" },
    { label: "Cluster", command: "cluster" },
  ];

  // Whose data: from q.customer alone. A part is theirs by the phone number
  // Taskiem proved; after that by their id, as a payment says only that.
  const whoIs = (q, s) => {
    const c = q.customer;
    const p = cast.get(c.phone) ?? (c.phone ? undefined : s.people[c.id]);
    if (p) s.people[c.id] = p;
    else drop(s.people, c.id);
    return { key: p ?? c.id, part: p, name: p ?? c.name ?? "" };
  };

  const people = (names, done, sub) => names.map((n) => ({ name: n, state: done.includes(n) ? "done" : "waiting", ...sub?.(n) }));
  const guardsNow = (s) => people(guards, s.hall.yes, (n) => ({ sub: s.hall.yes.includes(n) ? "Agreed" : "Waiting" }));
  const hallPairs = [pair("From", "Class of 2012"), pair("To", "Unity Hall, Ibadan")];
  const plan = (s, me) => Object.entries(s.saved[me.key] ?? {})[0];

  const tiles = (s, me) => {
    if (me.part === "Tolu Ade") return [pair("Rent", naira(s.saved[me.key].Rent.have)), pair("Ajo turn", "12 March")];
    if (me.part === "Bisi Lawal") return [pair("New sofa", naira(s.saved[me.key]["New sofa"].have)), pair("Ajo turn", "19 March")];
    if (friends.includes(me.part)) return [pair("December trip", naira(s.trip.have)), pair("Together", naira(TRIP))];
    if (guards.includes(me.part)) return [pair("Class of 2012", naira(s.hall.purse)), pair("To approve", s.hall.yes.length < 3 ? naira(HALL) : "Nothing")];
    const own = plan(s, me);
    const turn = s.ajo.in.includes(me.key) ? pair("Ajo turn", `Week ${women.indexOf(me.part) + 1}`) : undefined;
    return [own ? pair(own[0], naira(own[1].have)) : pair("Savings", naira(0)), turn ?? pair("Your word", `/${word}`)];
  };

  // Where money they save goes: the trip, this week's Ajo, or a plan of
  // their own.
  const into = (s, me, q) => {
    const said = String(q.input.plan ?? "").trim().replace(/\s+/g, " ");
    const t = lower(said);
    if (["december trip", "trip", "circle"].includes(t)) return s.trip.in.includes(me.key) ? { to: "trip", label: "December trip", holds: s.trip.have } : { no: "You are not in the December trip yet. Join it from its card." };
    if (["market women", "ajo"].includes(t)) {
      if (!s.ajo.in.includes(me.key)) return { no: "You are not in Market women yet. Join it from its card." };
      if (s.ajo.paid.includes(me.key)) return { no: "You have paid for this week already." };
      if (q.input.amount !== WEEKLY) return { no: `Market women is ${naira(WEEKLY)} a week, no more and no less.` };
      return { to: "ajo", label: "Market women", holds: s.ajo.paid.length * WEEKLY };
    }
    const own = Object.keys(s.saved[me.key] ?? {});
    const label = own.find((p) => lower(p) === t) ?? (t ? said[0].toUpperCase() + said.slice(1) : (own[0] ?? "Savings"));
    return { to: "own", label, holds: s.saved[me.key]?.[label]?.have ?? 0 };
  };

  /** Money that is theirs now, and the card that says so. */
  const put = (s, { key, by, to, label }, n) => {
    const more = { sub: `Saved for ${label}`, state: { text: "Saved", tone: "good" }, buttons: [{ label: `My ${name}`.slice(0, 24), command: "home" }] };
    const progress = (have, target) => ({ answer: { type: "progress", title: naira(n), ...more, progress: { value: naira(have), target: naira(target), percent: part(have, target) } } });
    if (to === "trip") {
      s.trip.have += n;
      s.trip.last = `${by}, ${naira(n)}`;
      return progress(s.trip.have, TRIP);
    }
    if (to === "ajo") {
      if (!s.ajo.paid.includes(key)) s.ajo.paid.push(key);
      return progress(s.ajo.paid.length * WEEKLY, WEEKLY * women.length);
    }
    const p = ((s.saved[key] ??= {})[label] ??= { have: 0 });
    p.have += n;
    p.last = `${naira(n)}, today`;
    return p.target ? progress(p.have, p.target) : card(naira(n), { ...more, pairs: [pair(`${label} holds`, naira(p.have))] });
  };

  const commands = {
    home: (q, s, me) => home(`Hello ${first(me.name || "there")}`, tiles(s, me), { buttons }),

    balance: (q, s, me) => {
      const own = plan(s, me);
      if (!own) return text("You have saved nothing yet.", { buttons: buttons.slice(0, 1) });
      const [label, p] = own;
      const pairs = [...(q.customer.account ? [pair("Account", "GR••• 4471")] : []), pair("Last saved", p.last)];
      if (!p.target) return card(label, { pairs: [pair("Holds", naira(p.have)), ...pairs] });
      return { answer: { type: "progress", title: label, sub: `${first(me.name)}’s target`, state: { text: "On track", tone: "good" }, progress: { value: naira(p.have), target: naira(p.target), percent: part(p.have, p.target) }, pairs } };
    },

    save: (q, s, me) => {
      const n = q.input.amount;
      if (!Number.isSafeInteger(n) || n < 100) return sorry("Save ₦100 or more.");
      if (n > most) return sorry(`This demo takes ${naira(most)} at most at a time.`);
      const w = into(s, me, q);
      if (w.no) return sorry(w.no);
      const look = card(`Save ${naira(n)}`, { pairs: [pair("Into", w.label), pair(`${w.label} will hold`, naira(w.holds + n))] });
      if (q.preview) return look;
      const what = { key: me.key, by: first(me.name || "Someone"), to: w.to, label: w.label };
      if (!real) return put(s, what, n);
      const ref = `sv_${q.request.slice(-32)}`;
      s.asked[ref] = what;
      return pay(n * 100, `${w.label} savings`.slice(0, 40), ref, look);
    },

    ajo: (q, s) => {
      const all = people(women, s.ajo.paid, (n) => ({ ...(n === women[2] && { turn: true }) }));
      return {
        answer: {
          type: "people",
          title: "Market women",
          sub: `${naira(WEEKLY)} a week`,
          state: { text: "Week 3 of 8", tone: "good" },
          people: all,
          progress: { value: naira(s.ajo.paid.length * WEEKLY), target: naira(WEEKLY * 8), percent: part(s.ajo.paid.length, 8) },
          pairs: [pair("This week’s turn", women[2])],
          buttons: [
            {
              label: "Share it",
              share: {
                title: `${naira(WEEKLY)} a week`,
                sub: `Market women, an Ajo with ${name}`,
                pairs: [pair("Each turn gets", naira(WEEKLY * 8)), pair("Runs for", "8 weeks")],
                buttons: [{ label: "Join", command: "join", input: { code: "K7Q2" } }],
              },
            },
          ],
        },
      };
    },

    join: (q, s, me) => {
      const code = String(q.input.code ?? "").trim().toUpperCase();
      if (code === "T5R9") {
        if (s.trip.in.includes(me.key) && !friends.includes(me.part)) return text("You are in December trip already.");
        if (q.preview) return { answer: { type: "terms", title: "Join December trip", terms: { get: pair("Together", naira(TRIP)), give: pair("You put in", "What you can") }, pairs: [pair("Until", "1 December")] } };
        if (!s.trip.in.includes(me.key)) s.trip.in.push(me.key);
        return text(`You are in. December trip has ${s.trip.in.length} people.`);
      }
      if (code !== "K7Q2") return sorry("We do not know that invitation. Ask who sent it for the card again.");
      // A seat is a part's: its week is its place among the eight.
      const week = women.indexOf(me.part) + 1;
      if (!week) return sorry("All eight places in Market women are taken.");
      if (s.ajo.in.includes(me.key)) return sorry(`You are in Market women already. Your turn is week ${week}.`, [{ label: "See everyone", command: "ajo" }]);
      const turn = pair("Your turn", `Week ${week}`);
      if (q.preview) return { answer: { type: "terms", title: "Join Market women", terms: { get: pair("Your turn gets", naira(WEEKLY * 8)), give: pair("You pay", `${naira(WEEKLY)} a week`) }, pairs: [pair("Runs for", "8 weeks"), turn] } };
      s.ajo.in.push(me.key);
      return card("You are in", { sub: "Market women", state: { text: "Joined", tone: "good" }, pairs: [turn, pair("First payment", `${naira(WEEKLY)}, Friday`)], buttons: [{ label: "See everyone", command: "ajo" }] });
    },

    circle: (q, s) => ({
      answer: {
        type: "progress",
        title: "December trip",
        sub: `A Circle of ${s.trip.in.length}, with ${name}`,
        progress: { value: naira(s.trip.have), target: naira(TRIP), percent: part(s.trip.have, TRIP) },
        pairs: [pair("Last in", s.trip.last), pair("Until", "1 December")],
        buttons: [
          { label: "Put in", command: "save", input: { plan: "December trip" } },
          {
            label: "Share it",
            share: {
              title: "December trip",
              sub: `A Circle with ${name}. Put in what you can.`,
              pairs: [pair("Together", naira(TRIP)), pair("Until", "1 December")],
              buttons: [{ label: "Join", command: "join", input: { code: "T5R9" } }],
            },
          },
        ],
      },
    }),

    cluster: (q, s) => ({
      answer: {
        type: "people",
        title: "Class of 2012",
        sub: `A Cluster with ${name}`,
        people: guardsNow(s),
        pairs: [pair("In the purse", naira(s.hall.purse))],
        ...(s.hall.yes.length < 3 && { buttons: [{ label: "Approve", command: "approve", input: { what: "Hall" } }] }),
      },
    }),

    approve: (q, s, me) => {
      if (!guards.includes(me.part)) return sorry("Only the three people who guard this purse can approve.");
      if (s.hall.yes.length === 3) return sorry("All three agreed already, and it was sent.");
      if (s.hall.yes.includes(me.key)) return sorry("You have agreed already. We are waiting for the others.");
      if (q.preview) return card(naira(HALL), { sub: "For the hall. All three must agree.", pairs: [...hallPairs, pair("Agreed so far", `${s.hall.yes.length} of 3`)] });
      const wrongs = s.tries[me.key] ?? 0;
      if (wrongs >= 3) return sorry(`Too many wrong tries. Your PIN with ${name} is locked.`);
      if (!q.pin) return askPin(`Send ${naira(HALL)}`, { pairs: hallPairs });
      let got;
      try {
        got = q.openPin();
      } catch {
        return sorry("We could not open that. Please start again.");
      }
      if (got !== PIN) {
        s.tries[me.key] = wrongs + 1;
        return wrongs + 1 < 3 ? wrongPin(2 - wrongs) : sorry(`Too many wrong tries. Your PIN with ${name} is locked.`);
      }
      drop(s.tries, me.key);
      s.hall.yes.push(me.key);
      const sent = s.hall.yes.length === 3;
      if (sent) s.hall.purse -= HALL;
      return { answer: { type: "people", title: naira(HALL), sub: "For the hall, to Unity Hall", people: guardsNow(s), state: sent ? { text: "Sent", tone: "good" } : { text: `${s.hall.yes.length} of 3 agreed`, tone: "warn" } } };
    },
  };

  // Tolu had an account before Taskiem, and brings it with a code.
  const hasAccount = (me) => me.part === "Tolu Ade";
  const on = {
    link: (q, s, me) => {
      if (!hasAccount(me)) return sorry(`We have no older ${name} account on this phone number.`);
      const wrongs = `code ${me.key}`;
      if (q.link.step === "start") {
        drop(s.tries, wrongs);
        const p = q.customer.phone ?? "";
        return { link: { sent_to: p ? `${p.replace(/^\+234/, "0").slice(0, 4)} ••• ••${p.slice(-2)}` : "your phone", digits: 6, pairs: [pair("Account", "GR••• 4471"), pair("Name", "Tolu A.")] } };
      }
      if (q.link.code === CODE) return { account: "GR4471" };
      s.tries[wrongs] = (s.tries[wrongs] ?? 0) + 1;
      return s.tries[wrongs] < 3 ? { link: { error: "wrong", tries_left: 3 - s.tries[wrongs] } } : sorry("That code is over. Ask for a new one.");
    },
    // Money that came. Told again until we answer, so it is counted once.
    paid: ({ paid }, s) => {
      const what = s.asked[paid.ref];
      if (!what) return sorry("We have your money and will call you.");
      if (s.counted.includes(paid.payment)) return text("We have your payment.");
      s.counted.push(paid.payment);
      return put(s, what, paid.amount_kobo / 100);
    },
    stopped: () => undefined,
    unlinked: () => undefined,
  };

  /** One request on the state `s`: what to answer, and the state after it. */
  return function answer(q, s) {
    const after = clone(s);
    const me = whoIs(q, after);
    const test = q.mode === "test";
    const does = q.kind === "command" ? commands[q.command] : on[q.kind];
    const out = q.kind === "command" && hasAccount(me) && !q.customer.account && !test ? { link: true } : does(q, after, me);
    // A preview and a test change nothing.
    return { out, after: q.preview || test ? s : after };
  };
}

export const names = { commands: ["home", "balance", "save", "ajo", "join", "circle", "cluster", "approve"], on: ["link", "paid", "stopped", "unlinked"] };
