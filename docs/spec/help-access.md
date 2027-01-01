# How people reach the help

The plan for putting the help manual (`docs/help/`, 312 guides on 1 January 2027) where people need it: a public site, a Help button in the app, and answers in the chat. Status: **proposed, nothing built yet.**

The founder asked for two things: people who are stuck are taught by an AI that knows the manual, and everybody can reach the help online, with or without an account.

## What is there now

- The help site builds from the guides (`website/help/`) and is a private draft.
- The website is published to Vercel from `main` by `.github/workflows/website.yml`. The help site can go the same way.
- **Help** in Settings (`/you/help`, web and phone) sends a question to a person at Taskiem (`api/chat_support.go`, `/v1/me/support`). It knows nothing of the guides.
- **About this page** is on most pages, and says what the page is for.
- The Taskiem chat understands words and does things. It does not teach.
- 4,689 test questions with what a right answer must say (`docs/help/questions/`).

## Step 1: the public site, `help.taskiem.ng`

- A site of its own on Vercel (project `taskiem-help`), never part of the docs site. A new workflow builds it on every pull request and publishes it from `main`.
- Each guide keeps one short address for good (`help.taskiem.ng/orders-one-order`), since chats and the app link to it. A guide that moves leaves a redirect.
- For search engines: a title and a description for each guide, a list of all pages (sitemap), and a picture when a link is shared on WhatsApp.
- A page for wrong addresses, with the search on it.
- **Help** in the website's menu and foot, and **Start free** and **Talk to us** on the help site.
- No AI box for visitors who are not signed in: anybody could run up its cost. They have the search, which reads every guide, setting, fix and question.
- **Only what customers can use today.** One list, `docs/help/public.json`, names the features that are on. A guide whose feature is off is not built, and a part about a channel that is off is left out. The build fails if a guide shown links to one that is not.
- Never built: `problems.md`, `decisions.md`, the coverage lists, the test questions, the method.

**It waits for the release.** The guides describe the app with the fixes on the help branch. Published before those fixes are released, they would be wrong in places. So the site goes public with, or just after, that release.

## Step 2: the Help button

- On every page of the web and the phone, beside **About this page**. It opens a panel (web) or a sheet (phone): the guide for this page, its tasks first, then a search, then **Ask a person**.
- Which guide belongs to which page is one list, held by a test: a new page with no guide fails the build until it has one, or is listed as needing none.
- The guides come with the app's server, so they are always those of the version people are using, and open without leaving the app.
- A person sees their own side: the phone's steps on a phone, the web's on the web, and nothing that only an owner can do shown to a cashier without saying so (`who_can_see`, `who_can_change` and `on` at the top of each guide).

## Step 3: ask, and be taught

- A box in the same panel, and the Taskiem chat in the app, on WhatsApp, Telegram and Slack: "How do I refund an order?"
- Taskiem finds the few parts of the guides that fit, and the AI writes the answer **from those parts only**, in a few short steps, with a link to the guide. In the app it also offers to open the page.
- It answers for that person: their role, and where they are (web, phone or chat).
- It answers in the language they wrote in. Names of buttons stay as the screen shows them.
- If the guides do not answer it, it says so, and offers **Ask a person at Taskiem** with the question filled in. It never guesses.
- Asking how is never doing: a question about paying never starts a payment.
- It is given no orders, customers, names or money, only the question and the person's role. Numbers and names in the question are covered before it leaves, as elsewhere (`engine/pii`).
- **Cost:** it is not taken from a business's own AI allowance, which is nought on the smaller plans. Taskiem pays, with a daily limit for each person, then the search alone. Plain matches (a question the guides already answer word for word) use no AI.

**How we know it is right:** the test questions are asked for real before it is switched on. An answer passes only if it says what it must and names a guide that says so. The result, and each wrong answer, is shown to the founder first. Afterwards the questions run again when the guides or the AI change.

## Step 4: learn from it

- "Did this help?" under each answer and guide.
- A page in the operator console: what was asked most, what had no answer, and what was marked as no help. No business's name beside a question.
- Each of those becomes a better guide, or a fault to fix.

## Order

| Step | Needs from the founder |
| --- | --- |
| 1. Public site | Which features and channels are on for customers; the release of the help branch; `help.taskiem.ng` added in Vercel and where the domain is kept |
| 2. Help button | Nothing |
| 3. Ask | A daily limit, and a look at the test's result |
| 4. Learn | Nothing |

Steps 1 and 2 do not wait for each other. Step 3 builds on 2.
