# The two examples from "Two Doors", to run yourself

- **Gorro**: a company with a system of its own. `gorro/` is a small pretend one.
- **Morenike's Chair**: a salon with no system. One sentence, or one press.

You need business apps (pull request 335) live on the Taskiem you use, and
**two businesses** on it: one business has one app. Business apps must be in
each one's plan.

Use the words `/gorrodemo` and `/morenikedemo`. Leave `/gorro` for Gorro itself,
so nobody takes pretend figures for their money.

## Gorro

For someone who can put a small server online.

**1. Prove a website.** In the demo business: **Storefront**, then **On your
website**. The server's address must be on that website or under it: with
`yourname.ng` proved, `demo.yourname.ng` is good.

**2. Fill in two files** in `gorro/`:

- Copy `env.sample` to `.env`. Fill in `APP_ADDRESS`, `HELP_PHONE` and
  `STAGE_KEY` (a long word you make up). For `TASKIEM_API_KEY`, make a key under
  **Members & keys, API keys**: leave Environment on
  *All*, tick only `app.edit`, and take the ticks off the others.
- In `cast.json`, put each tester's Taskiem phone number beside the part they
  play. You do not need all 18; see the table below.

**3. Write the app in Taskiem** (Node 22 or newer):

```bash
node setup.mjs
```

It makes all eight commands, as a draft only you see. It also makes the key that
opens people's PINs and puts it in `.env`. Delete the API key afterwards.

**4. Make the other key.** **Build, Your app, Connection, Make the key.** It is
shown once. Put it in `.env` as `TASKIEM_APP_KEY`.

**5. Start the server**, behind `https`, at the address you gave:

```bash
node server.mjs
```

On a hosting service use the `Dockerfile`, and give it what is in `.env` as its
own variables (all but `TASKIEM_API_KEY`). `cast.json` goes in with the code.
Choose one that does not put the server to sleep: Taskiem waits 3 seconds for the
first card. Keep the folder `data` between restarts, or the story starts again.

**6. Publish.** In **Your app, Connection**, use **Try a request**, then press
**Check and publish**. The first version waits for a person at Taskiem: in the operator
console, **Trust and safety, Business apps**, approve it.

### Playing the film's scenes

| Scene | Who | What to do |
| --- | --- | --- |
| The older account | Tolu Ade | Add `/gorrodemo`, bring the account, code **491735** (no message is sent: it is always this one) |
| Saving | Tolu Ade | Type `save 5k with gorrodemo for rent` |
| The Ajo | Bola Ige, Risi Alabi | Bola: `/gorrodemo ajo`, **Share it** to a group. Risi presses **Join** |
| Everyone has paid | Bola Ige | Run `node stage.mjs ajo-all-paid`, then `/gorrodemo ajo` |
| The Circle | Kunle Bada, and Ife, Uche, Seyi | `/gorrodemo circle`. Between people: `node stage.mjs circle-2`, `circle-3`, `circle-4` |
| The Cluster | Emeka Obi, Zainab Yusuf, Dare Ojo | `/gorrodemo cluster`, **Approve**, PIN **4821**. The third one sends it |
| Both in one chat | Bisi Lawal | `/morenikedemo`, then `/gorrodemo` |

`node stage.mjs start` puts everything back. With one phone you can play one part
at a time: change the number in `cast.json` and start the server again.

### Money

`REAL_PAYMENTS=no` is how it comes: saving changes pretend figures and no money
moves. The film shows Taskiem's payment screen. For that, open a Taskiem wallet
for the demo business (**Receive money**), set `REAL_PAYMENTS=yes`, run
`node setup.mjs` again, start the server again, and publish again.

**Then it is real money**: what a tester saves leaves their wallet and comes to
the demo business's wallet. The most at a time is `MOST_NAIRA`. This kit does not
send it back; do that yourself from the business's wallet.

## Morenike's Chair

Nothing to install. In the salon's business, open **Build, Your app**.

**As in the film:** type this and press **Write it for me**.

> An app for my salon. People book a time, see their booking and cancel it.

The AI writes it fresh each time, so the words may differ from the film.

**The same as the film every time:** under **Or start from one**, press
**Booking**. Under *What people can book* write these three, one on each line:

```text
Braids
Wash and set
Silk press
```

Then, either way:

1. Name `Morenike’s Chair`, word `morenikedemo`, and press **Make the app**.
   Taskiem makes the table **App bookings** and four workflows.
2. Under **Who and trust**, give a phone number people can call, and choose pink.
3. **Check and publish**. The first version waits for a person at Taskiem.

To play "eleven is taken": with one account, `/morenikedemo book`, **Silk press**,
a Saturday, 11:00. With another, ask for the same: it says what is free.

`salon/workflows/` holds the four workflows as Taskiem made them, and
`salon/table.json` their table, to read or compare. You do not load them: the steps
above make them.

## Good to know

- Everything in `gorro/` is made up. Do not keep real people's savings in it.
- Never send anyone `.env` or the folder `data`.
- To stop: **Your app, Who and trust, Pause it**, then switch the server off.
- `node --test kit.test.mjs` checks the server by itself.
