// The app's document: what Taskiem knows of it. setup.mjs sends it.

const text = (title, more) => ({ type: "string", title, maxLength: 30, ...more });
const form = (required, properties) => ({ type: "object", required, properties });

export function document({ word, name, address, helpPhone, pays, pinPublic }) {
  return {
    app: "app/v1",
    handle: word,
    name,
    about: "Savings, Ajo, Circle and Cluster",
    colour: "green",
    sees: ["name", "phone"],
    connection: { url: address },
    home: { command: "home" },
    accounts: true,
    ...(pays && { pays: true }),
    pin: { why: "To send money out of a Cluster", digits: 4, key: pinPublic },
    commands: [
      { name: "home", title: "Your savings", about: "What you have", answers_at_once: true },
      { name: "balance", title: "Balance", about: "What you have saved", says: ["how much have I saved"], answers_at_once: true },
      {
        name: "save",
        title: "Save money",
        about: "Put money in your savings",
        says: ["save 2k for school fees"],
        input: form(["amount"], { amount: { type: "integer", title: "How much", minimum: 100 }, plan: text("Into") }),
      },
      { name: "ajo", title: "Ajo", about: "Who has paid, whose turn", says: ["whose turn is it"], answers_at_once: true },
      { name: "circle", title: "Circle", about: "How close you all are", says: ["how far is our trip"], answers_at_once: true },
      { name: "cluster", title: "Cluster", about: "The purse three people guard", answers_at_once: true },
      { name: "approve", title: "Approve", about: "Agree to money going out", input: form(["what"], { what: text("What for") }) },
      { name: "join", title: "Join", about: "Join an Ajo or a Circle", input: form(["code"], { code: text("Invitation") }) },
    ],
    help: { phone: helpPhone, hours: "Every day, 7 am to 9 pm" },
  };
}
