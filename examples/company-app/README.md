# A company's own system behind a Taskiem app

A sample to copy: a savings club that answers `/savingsclub` in people's Taskiem chat. The contract is [app/v1](../../docs/contracts/app-v1.md).

| File | What it is |
| --- | --- |
| `taskiem.mjs` | The helper: the signature, one answer for one request, your PIN, messages and later answers. One file, nothing to install (Node 20 or newer) |
| `server.mjs` | The system: a home card, a statement, saving (paid in Taskiem) and withdrawing (with the club's own PIN) |
| `app.json` | The app's document, for **Build → Your app** or [Git](../../docs/git.md) |
| `checks/` | The signature check alone, in other languages |

1. Make the key under **Your app → Connection**, and start it: `TASKIEM_APP_KEY=tak_… node server.mjs`.
2. Put it behind `https` on an address of your website, and give that address.
3. Press **Try a request**, then **Check and publish**.

To add `withdraw`: `node -e 'import("./taskiem.mjs").then((t) => console.log(t.newPinKey()))'` makes the pair. Give `priv` to the server as `TASKIEM_PIN_KEY`, and `pub` under **Your app → Connection → Your PIN**.

A test (**Check**, **Try a request**, an example for Discover) comes with `q.test` set. The sample then answers from `tests`, a made-up member's book, and says sorry to anyone else. Keep that in yours: a test must never show a real person's data or change it.

Before real people use it, keep what is in the `Map`s in your database, and the answers too (`store`): after a restart, the same request must still get the same answer.
