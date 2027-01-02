# Business apps: a company's own /name in the chat

Status: **phase A1 built** ([§18](#18-phases); the contract for developers is [app/v1](../contracts/app-v1.md)). **A2 is built**: one more question, the company's own PIN, later answers, bringing an account, messages an app starts with their limits, choices from the company's system, `people`, `progress` and `terms`, and a card shared in a chat. **A3 is built**: paying a company from the Taskiem wallet or by bank transfer, telling it until it answers, and sending money back. **A4 is built**: ready-made starts and Describe it, versions to some people first and back with one press, a closing day, the app's steps in a workflow, `app.json` in Git, the page for developers with a helper and a sample service, a photo on a card, a card opened full, and the QR code, the link's page, **Add** in a chat and the tiles. **Of A5, Discover, Telegram and WhatsApp are built** ([§6.7](#67-on-whatsapp-and-telegram), [§6.10](#610-how-people-find-an-app)). **Holding payments off** for a company that does not answer for them is built ([§14.2](#142-telling-the-company)). **Repeated payments**, agreed to once, are built ([§14.5](#145-paying-again-and-again)). **Apps inside a business** are built ([§14.6](#146-inside-a-business)). Not built yet: loans on WhatsApp (they wait for Meta).

The founder's idea, in the founder's words: workflow builders should be able to "add UIs to their workflow" and "connect their workflow to the mobile app's chat tools so they work with their own tools directly from the chat", as "a namespace in the chat, similar to how we have taskiem: let's say the fintech name is gorro, then when a user types '/gorro' we should have stuffs work similar to how smarto works today."

**The rule this plan is built on**, also the founder's: *"We are not the one offering all those services, it's the company, so we don't have to keep track of any of those. It could be any other company doing something else, or offering some other services that's not related to money. Taskiem works like a plugin system that they hook their services to. Gorro balance comes from Gorro's own system, not ours."*

Builds on: [made tools](made-tools.md) ([0073](../decisions/0073-made-tools.md)), [Taskiem for everyone](taskiem-for-everyone.md) ([0068](../decisions/0068-taskiem-for-everyone.md): the customer door), [money on You](personal-money.md) (a person's wallet, the PIN), [Smartos](saved-smart-objects.md) §16 (the pattern `/gorro` follows), [people chatting](people-chatting.md) (groups), [wd/v1](../contracts/wd-v1.md) (workflows, `http` and `callback` steps), [moderation](../moderation.md).

Decided in [0101, business apps](../decisions/0101-business-apps.md). What the founder has to choose is in [§20](#20-for-the-founder-to-decide).

Gorro, SwiftGo, Mama Clinic, Greenfield School, FitZone and every person and number here are made up. Gorro is **an example** of a company with many services; its loan is there to show how Taskiem behaves when a lender brings its service, not a plan to offer loans.

## Contents

1. [Summary](#1-summary) · 2. [The problem](#2-the-problem) · 3. [Who does what](#3-who-does-what) · 4. [Words used here](#4-words-used-here) · 5. [Where we are](#5-where-we-are) · 6. [The screens](#6-the-screens) · 7. [The examples, step by step](#7-the-examples-step-by-step) · 8. [What an app is made of](#8-what-an-app-is-made-of) · 9. [Connecting a company's system](#9-connecting-a-companys-system) · 10. [Who is asking](#10-who-is-asking) · 11. [The name](#11-the-name) · 12. [Adding, removing and what is shared](#12-adding-removing-and-what-is-shared) · 13. [How words reach a command](#13-how-words-reach-a-command) · 14. [When money is involved](#14-when-money-is-involved) · 15. [When things go wrong](#15-when-things-go-wrong) · 16. [Safety and rules](#16-safety-and-rules) · 17. [Data and API](#17-data-and-api) · 18. [Phases](#18-phases) · 19. [Tests](#19-tests) · 20. [For the founder to decide](#20-for-the-founder-to-decide) · 21. [What this is not](#21-what-this-is-not) · 22. [Sources](#22-sources)

## 1. Summary

A company gets one word in everyone's Taskiem chat, and connects its own service to it.

A person types `/gorro`, or says "save 5k with gorro". Taskiem works out what they want and who they are, and **asks Gorro's own system**. Gorro's system answers. Taskiem shows the answer as a neat card.

```
 person                     Taskiem                              the company
 ───────────────            ───────────────────────────          ─────────────────────────────
 /gorro balance     ──▶     whose word? added? who is this? ──▶  its own system looks it up
 a card             ◀──     draws it                        ◀──  "₦45,000: Rent 35,000, Everyday 10,000"
```

**Taskiem is the socket. The company's service is the plug.** It can be savings, parcels, clinic visits, school results, gym classes or anything else. Taskiem does not know what a loan or a parcel is, and does not need to.

**Five promises**, which every section below serves:

1. **One word, one owner.** `/gorro` is Gorro and nobody else.
2. **The company's records are the company's.** Taskiem never works out a balance, a due date or a result. It asks and shows.
3. **The company always knows who is asking**, and nobody can pretend to be someone else.
4. **An app sees only what the person agreed to**, never their chats, contacts, wallet balance or other apps.
5. **Two PINs, never mixed.** The company's PIN is for the company's service, and only the company can read or check it. Taskiem's PIN is for the person's Taskiem wallet, and no company ever sees it.

**No code is needed on the Taskiem side.** A company with developers gives Taskiem one web address. A company without them builds its answers as workflows on the canvas.

## 2. The problem

### 2.1 For the company

Gorro already runs its service. It has customers, a system, staff and rules. What it does not have is a place in its customers' day. Its choices now:

| Choice | Why it fails |
| --- | --- |
| **Its own phone app** | Months of work, then every customer has to find it, download it on a small full phone with paid data, sign up again and remember another PIN. Most open it twice |
| **USSD** | Short menus, no pictures, a session that dies half way |
| **Staff answering in a chat** | "Pls how much have I saved?" Slow, closed at 6 pm, and the wage bill grows with every customer |
| **Taskiem's customer tools as they are today** | A form behind a button in the chat with that one business. No word, no home card, and **the workflow is not told who asked** |

### 2.2 For the person

Tolu saves with Gorro, waits for a SwiftGo parcel, pays fees at Greenfield and trains at FitZone. That is four apps, four passwords, four places to look. Tolu already has one place that knows who they are. They should be able to say what they want there, and be answered.

### 2.3 For Taskiem

Everything in the chat so far was written by us. A bank wants one thing, a school another, and each waits for our list. **What Taskiem can do is limited by how fast we write code.** If companies can plug in, that limit goes. Each one also has a reason to send its own customers to Taskiem, and every customer who comes finds the others.

### 2.4 The hard parts

- **Identity.** A company's system must know, without doubt, who is asking.
- **Pretending.** `/gtbank` run by a thief, inside an app people trust, is worse than any fake website.
- **Someone else's system.** It can be slow, down, wrong or changed without notice, and the person will blame the chat.
- **Whose promise it is.** People must understand that Gorro's savings are Gorro's, and that Taskiem carries the message.

## 3. Who does what

This table settles any argument about where something belongs.

| | Taskiem | The company |
| --- | --- | --- |
| The name, `/gorro` | Gives it, checks it, protects it | Asks for it |
| Understanding "save 5k for rent" | Yes: which command, which values | Says which commands it has |
| Who is asking | Proves it and says it | Ties it to its own customer |
| Screens | Draws every card, list and form | Says what goes in them |
| The answer | Shows it, with its time | **Works it out** |
| Balances, limits, prices, results, bookings | **Never.** Not stored as records, not added up, not checked | Its own system |
| Rules: who gets a loan, whose turn it is, which class is full | **Never** | Its own system |
| The service, its licence, its support, its mistakes | Not ours. We say so on screen | Its own |
| **The company's PIN** ("your Gorro PIN") | Shows the screen, locks what is typed so only the company can open it, passes it on. Never reads, keeps or checks it | Decides when to ask, checks it, counts the tries, resets it |
| Paying **from a Taskiem wallet** | Moves it, after the person's **Taskiem PIN**, and tells the company | Asks for it, and records it on its side |
| Money the company pays out | Arrives in the wallet like any transfer | Sends it from wherever it keeps money |
| Permission, removing, reports | Yes | Respects it |

**A test for new ideas:** if a feature needs Taskiem to know what the company sells, it belongs to the company.

A Gorro balance and a Taskiem balance are two different things. "What is my balance" is the person's Taskiem wallet, which Taskiem keeps. "What is my gorro balance" is a question for Gorro.

## 4. Words used here

| Word | Meaning |
| --- | --- |
| **Business app**, or **app** | What a company offers people under its own word. On screen it is just "app" |
| **Handle** | The app's word: `gorro`, said as `/gorro` |
| **Command** | One thing the app does, said after the handle: `save`, `track`, `results` |
| **Home card** | What `/gorro` alone answers with: up to four tiles and four buttons |
| **The company's system** | Wherever the company keeps its records: its own servers, a product it pays for, or workflows and tables it made on Taskiem |
| **Connection** | How Taskiem reaches that system: an address and a key |
| **Add** | What a person does once before an app may do anything for them. Their consent, written down |
| **App customer id** | `cus_…`: how a company knows a person. Different in every company, so two companies cannot compare lists |
| **The company's PIN** | The PIN a person has **with that company**. Theirs and the company's; Taskiem only carries it, locked |
| **Taskiem PIN** | The PIN of the person's Taskiem wallet. Asked only when money leaves that wallet |
| **Their account** | The company's own number for that person (`GR4471`), once tied |

"Chat apps" stays our word for WhatsApp, Telegram and Slack, and "embedded apps" for Taskiem inside a partner's product ([embedding](../embedding.md)), which is this idea the other way round.

## 5. Where we are

Checked in the code and the docs on 30 December 2026.

| Today | What an app needs from it |
| --- | --- |
| A workflow can be a **tool for customers**: a form, a yes, and an answer as words, a card or a list ([tools](../tools.md#customers-tools)) | The same workflows become commands |
| Tools for customers show only in the person's **chat with that business**, behind a button | They answer in the person's **own Taskiem chat**, by name |
| A customer's run is told only the channel, the form's values and the tool (`startForCustomer`, `api/tools_customers.go`) | It must be told **who is asking** ([§10](#10-who-is-asking)). Everything rests on this |
| `http` steps call any public address with secrets, retries and a class for writes. Answers up to 256 KB. Private addresses are refused ([wd/v1](../contracts/wd-v1.md)) | The way to a company's system, plus a signature it can check |
| `callback` steps wait for another system to answer later | "We are looking for a rider. We will tell you" |
| A company can publish its own connector with the [connector SDK](../connector-submissions.md) | Still there for bigger partners. An app does not need one |
| A step that moves money is **refused** in a customers' tool | One narrow way in: asking the person to pay ([§14](#14-when-money-is-involved)) |
| A person has a wallet, with a PIN, fingerprint or passkey for each payment, free between Taskiem wallets, and ₦50,000 a payment and a day at tier 1 ([personal money](personal-money.md)) | A new kind of payment beside an order or an invoice: a request from an app |
| `/smarto` in the Taskiem chat: the word offered as typed, a card drawn from data ([Smartos §16](saved-smart-objects.md#16-smarto-in-the-chat-26-december-2026)) | The same pattern, for words that come from companies and not from our code |

So most of the pipe exists. What is missing is the name, who is asking, the home card, and a connection a company can set up in an afternoon.

## 6. The screens

Thirty-four phone screens and seven web screens, light and dark, in `docs/spec/business-apps/` (drawn by `mock.py` and `shot.cjs` there). **Every word and figure inside a company's card came from that company's system.** The frame, the shield, the forms and the payment sheet are Taskiem's.

### 6.1 Finding it and adding it

![Typing /gorro, adding it, bringing an account, its commands](business-apps/1-find-and-add-light.webp)

1. **`/gorro` is typed.** An app the person has not added is offered **only when its whole word is typed**. Half a word never advertises an app. The green shield means Taskiem checked who the company is.
2. **Add Gorro.** What it will see, what it never sees, that *Gorro runs this, not Taskiem*, that there are two PINs kept apart, and reminders on or off.
3. **An account they already have.** Gorro's system knew Tolu before Taskiem. It sends a code its own way, and the person types it **in this sheet, never in the chat**.
4. **`/gorro` and a space** lists what it can do.

### 6.2 The card, and saving

![The home card, saving in words, the PIN, saved](business-apps/2-home-and-saving-light.webp)

5. **The home card.** Four tiles and four buttons, filled by Gorro's system. A plain question gets a plain answer.
6. **"save 5k with gorro for rent".** What will happen, before it happens.
7. **Taskiem's own payment sheet and the Taskiem PIN**, because this money is in the person's **Taskiem wallet**. Gorro cannot draw, change or see this screen.
8. **Saved.** Gorro's system said so, with its new total.

### 6.3 Withdrawing, and a loan

![Withdrawing, the Gorro PIN, asking for a loan, the offer, a reminder](business-apps/3-withdraw-and-loans-light.webp)

9. **Withdraw.** Gorro's system asks which savings, says its fee, then sends the money to the person's Taskiem wallet, where it arrives like any transfer.
10. **The Gorro PIN**, because this money is at Gorro. Gorro's mark, *Not your Taskiem PIN*, and what it is for. Gorro checks it. (The money in screen 9 is sent after this.)
11. **Ask for a loan.** A form Gorro described. *Gorro decides, not Taskiem.*
12. **The offer.** Gorro's figures, drawn by Taskiem in full before any yes, with the lender's registered name at the top. The yes goes **to Gorro**, with the Gorro PIN.
13. **The day before.** Gorro's reminder, with Gorro's own choices for someone who cannot pay it all.

### 6.4 Groups

![An Ajo, starting one, sharing it in a group, a cluster's yes](business-apps/4-ajo-and-clusters-light.webp)

14. **An Ajo.** Gorro's system knows the members, the turns and who has paid.
15. **Starting one.** Another form Gorro described.
16. **Shared in a chat group** by a person. Each member presses **Join** for themselves. *Gorro cannot read this chat.*
17. **A cluster's money going out.** Gorro asks its signatories; each yes goes back to Gorro, which counts them.

### 6.5 Companies that have nothing to do with money

![A parcel, a clinic booking, school results, a gym](business-apps/5-other-companies-light.webp)

18. **SwiftGo:** "where is my parcel with swiftgo".
19. **Mama Clinic:** a form whose free times come from the clinic's own diary, that moment.
20. **Greenfield School:** results, for a parent the school knows.
21. **FitZone:** a card, and a class booked in words.

### 6.6 Control and trouble

![Your apps, Gorro's page, a wrong Gorro PIN, a payment being checked, a late answer](business-apps/6-control-and-trouble-light.webp)

22. **Your apps**, with everything waiting for the person from all of them.
23. **One app's page**: what it sees, what went to it, limits, report, remove.
24. **A wrong Gorro PIN.** Gorro says so and how many tries are left. Taskiem does not count them.
25. **When a company's system is down.** What we know, what we do not, and the last answer with its time.
26. **When an answer takes a while.** SwiftGo looks for a rider; the person leaves; the answer comes to them.

### 6.7 On WhatsApp and Telegram

![The same in words](business-apps/7-whatsapp-light.webp)

![On Telegram: buttons in the chat, and pages that open inside Telegram](business-apps/18-telegram-light.webp)

27. The same commands, with the best each chat app has (buttons, lists, pages of its own), not words only.
    **No PIN, Taskiem's or a company's, is ever a message in a chat** (decided by the founder). A message passes through the chat app and can show in a notification, whatever is deleted afterwards. Telegram opens a Taskiem page inside Telegram; WhatsApp opens a Flow with a passcode box, whose answer is encrypted to our server and is never written in the chat. Meta's rules on both a PIN in a Flow and AI assistants are below; if Meta does not allow the PIN, it opens Taskiem.
    A PIN someone types in the chat by mistake is never accepted nor kept: on Telegram the message is deleted, on WhatsApp they are asked to delete it, and both are pointed to the page.

**On Telegram (built).** The bot answers `/gorro` and the person's own words with the card as a picture (the same facts, drawn by Taskiem) and buttons under it. A button that only asks or answers works in the chat. One that needs filling in, a PIN or a payment opens a page inside Telegram: `/tg/app/gorro`, `/tg/card/…`, `/tg/apps` and `/tg/find`, made of the same parts as the web chat. Such a page is signed in by what Telegram signed and nothing else ([Telegram](../telegram.md#security-model)). What was finished there comes back to the chat as a card. A later answer, a payment's news and a message an app starts go to where the person last used that app, so nobody is told twice.

**On WhatsApp (built).** On Taskiem's own number only, for a person who linked theirs.

- **Linking:** they write `apps`, or `/gorro`, to Taskiem's number from the number on their account. WhatsApp vouches for the number; the account's owner says Yes in their own Taskiem chat, as on Telegram. **Settings › WhatsApp and Telegram** on You (the web and the phone) shows how, and has **Unlink**.

![On WhatsApp: buttons, a list, and one form for the details and the PIN](business-apps/19-whatsapp-light.webp)

- **In the chat:** the same picture card, with up to three buttons (WhatsApp's limit). **More** opens a list of up to ten. `apps` lists the person's apps.
- **To fill in or pay:** WhatsApp does not put a form's button beside other buttons, so **Save** is answered by a line with **Fill it in**. One form then asks the details, shows what will be paid and takes the PIN, so there is one opening and not three. When the company asks something more in between, the form ends and that comes in the chat.
- **To change something:** going back from the page with the PIN and filling in something else lets go of the first request and its payment; only the new one can be paid.
- **Slow companies:** WhatsApp closes a form that waits ten seconds. After eight, Taskiem ends it and the answer comes in the chat.
- **A later answer** comes to the chat only within 24 hours of the person's last message. After that it is in Taskiem, with its notification.
- **The company chooses it:** nothing of an app is on WhatsApp until its company turns it on under **Your app › Share**, and the company is not asked for anything there before. Turned off again, a button or a Yes still in the chat does nothing.
- **Loans are off**, as the founder decided, until Meta says yes: a command, button, line or answer that is of a loan or a debt is left out, and asking for one is answered with **Open Taskiem**. It is told by its words (`engine/bizapps/whatsapp.go`), and by a card's loan terms.
- **Left to Taskiem's own pages** (a button opens them): bringing an account, a field for a whole account, card or identity number, a photo or a place, more than eight fields a page, and a payment by bank transfer.

What Meta's rules say (read on 31 December 2026; [terms](https://www.facebook.com/legal/Meta-Terms-for-WhatsApp-Business-Platform) of 23 September 2026, [messaging policy](https://whatsappbusiness.com/policy/) of 1 January 2026):

| Question | What they say | What we do |
| --- | --- | --- |
| A PIN in a form | Forms have a passcode box, and what is typed there is left out of the message the form sends back. The policy forbids asking for full card numbers, bank account numbers, ID numbers "or other sensitive identifiers"; it does not name PINs | Use the passcode box, only in a form. The words leave room, so ask Meta before it is live, and keep "Open Taskiem" ready in its place |
| Card, account and ID numbers | Not to be asked for or shared in full | A company's form field for one is not offered on WhatsApp: it opens Taskiem. An answer's account number is shown by its last four digits |
| AI assistants | Forbidden where AI is "the primary (rather than incidental or ancillary) functionality", as Meta alone decides. Countries where Meta must allow them are listed; Nigeria is not one | Commands, buttons and lists come first and work without AI. AI only reads what a person meant, and there is no general conversation on WhatsApp |
| Lending and money | "Payday loans, paycheck advances, peer-to-peer lending, debt collection" may not be traded, nor "real, virtual, or fake currency". Savings, wallets and transfers are not named | A lender's commands, and its reminders to repay, are not offered on WhatsApp until Meta has said yes; they stay in Taskiem and on Telegram. The drawing shows a loan as it would be after that yes |
| Several companies on Taskiem's one number | No speaking "in the voice of another business or entity without permission", and no renting the platform out | Taskiem speaks, and names whose answer it is. Each company agrees to it when it turns WhatsApp on |

### 6.8 The company's side

![Your app: commands, who answers each, and a phone to try it on](business-apps/8-your-app-light.webp)

![The connection: an address, a key, and a request to try](business-apps/9-connection-light.webp)

![A workflow that asks the company's system before and after a payment](business-apps/10-workflow-light.webp)

### 6.9 Making it, sharing it, and changing it

![Making an app: a ready-made start, or a sentence, then what it still needs](business-apps/11-start-light.webp)

28. **Start.** Five ready-made starts, or a sentence. What it makes is a draft like any other: the page says what is left to do, and nobody sees it until it is published.

![Versions: who has which, everyone or some people first, back, and closing](business-apps/12-versions-light.webp)

29. **Versions.** A new version goes to everyone, or first to the company's own people, to 10 in 100, or to half. **Go back** puts the earlier one in everyone's hands. **Close it for good** takes a day, or closes at once; either way people are told, between 7 am and 9 pm.

![Sharing: the QR code, the link, and the line in chats](business-apps/13-share-light.webp)

30. **Share.** A QR code to print, the link, and whether its line shows in the business's chats with customers.

![The link signed out, the line in a chat, and the tiles](business-apps/14-finding-more-light.webp)

31. **The link for someone signed out**: what it is, who runs it, then signing in brings them back to add it.
32. **In a chat with Gorro**, one line under its name for someone who has not added its app. **×** puts it away for good on that phone or browser. A business may turn the line off.
33. **Your apps in the Tools tray.** One pressed says its word in the chat; **All apps** opens the list.

![A photo on a card, a card opened, and an app that closes](business-apps/15-photo-open-closing-light.webp)

34. **A photo** over a card. Taskiem fetches it from the company's own address and hands it on, so the company never learns where the person is. One that cannot be fetched is left out, and the card stands without it.
35. **Open** asks for the longer answer and shows it on a page of its own. It is read afresh each time and never kept in the chat.
36. **An app that closes** says so once, and again a week before. Until then every card of it carries the day.

### 6.10 How people find an app

![Discover: apps for your chat, the Apps page, one app's page and a search](business-apps/16-discover-light.webp)

37. **Discover shows apps once ten are there** (`TASKIEM_DISCOVER_APPS_FROM`). Until then it says nothing of them, and a company can get its place ready.
38. **Apps for your chat**, a row on Discover's start, with **See all**. **Apps** has a search, the kinds, then **Yours**, **From businesses you know** (they chat with it or bought from it) and **More apps**.
39. **One app's page** is read before it is added: examples of its cards, what you can ask, who runs it and what it asks for. **Add** opens the same sheet as everywhere else.
40. **A search in Discover** finds apps beside services, products and businesses. A business's own page has a line for its app.

![Your app, In Discover: the switch, the kind, a line, the words, the examples, and what people will see](business-apps/17-discover-listing-light.webp)

41. **In Discover** is the company's to turn on: its kind, a line of 60 letters, up to 12 words people may search, and up to three examples.
42. **Examples** come from the company's own system, asked at its test address about a made-up customer, so its commands that it answers at once. They show made-up figures and none of their buttons can be pressed.
43. **Taskiem looks at it before people see it**, and again at each change. Until then people see what was there before. Turning it off takes the app out at once, and it is still found by its word.
44. **Nobody pays for a place.** The order is what the person has, whom they know, then the others.

### 6.11 The look since 2 January 2027

The founder approved fifteen drawings. Nothing was taken away.

45. **A card is a slip of paper** on the phone and the website: a dashed line with two notches over what can be done, and its state a small stamp. One slip has one such line.
46. **A home card's three or four things to do** stand in one row, each a small icon over its word; where a word has no room, two and two. Inside Telegram too, in place of four grey buttons.
47. **Each thing an app does has its own icon**, where it is typed, on the home card, in the Tools tray and in Discover. Taskiem picks it from the words ("Withdraw", "Balance", "Book a class"), and a speech bubble where it knows none. A company does not pick it.
48. **A step that is over is one thin line**, not a card: "Gorro · You entered your PIN". A question answered, a PIN, a code, an account brought and a wait that ended are all said so.
49. **Under up to three apps in the Tools tray**, up to four things to ask them in one tap, one of each app first.
50. **An amount of money** is typed with ₦ and commas where the company says the number is money ([§8.2](#82-commands)).
51. **Your app** has five words where it had ten tabs, and under the one open its own:

| Word | Under it |
| --- | --- |
| **Build** | Commands, Home card, Connection |
| **About it** | Who and trust |
| **Share** | Link and QR code, In Discover |
| **Use** | People, Payments, Repeated payments, Activity |
| **Versions** | Versions |

## 7. The examples, step by step

### 7.1 A question: `/gorro balance`

1. The handle is Gorro's, Tolu has added it, `balance` is one of its commands.
2. Taskiem sends Gorro's system: *command `balance`, from customer `GR4471`*, signed.
3. Gorro's system looks in **its own** database and answers: ₦45,000; Rent ₦35,000; Everyday ₦10,000.
4. Taskiem draws it.

Taskiem did not add the two figures or check that they make ₦45,000. If Gorro sends a wrong figure, a wrong figure is shown, under Gorro's name and with **Talk to Gorro**.

### 7.2 Saving, which uses a Taskiem wallet

| | What happens | Who |
| --- | --- | --- |
| 1 | "save 5k with gorro for rent" becomes `save`, amount 5000, for "rent" | Taskiem |
| 2 | Can this person save this? Gorro's system says yes, into Rent, no fee | **Gorro** |
| 3 | The card. Tolu presses **Pay ₦5,000**, then types their **Taskiem PIN**, because the money is in their Taskiem wallet | Tolu |
| 4 | ₦5,000 goes from Tolu's wallet to **Gorro's** wallet | Taskiem |
| 5 | "₦5,000 was paid, payment `pay_71c…`, for this request" | Taskiem tells Gorro |
| 6 | It adds ₦5,000 to Rent in its own records, once for that payment number, and answers: ₦40,000 | **Gorro** |
| 7 | **Saved** | Taskiem shows it |

Interest, goals and fees never reach Taskiem except as words on a card.

### 7.3 Withdrawing, with the Gorro PIN

1. Gorro's system asks "Which savings?" and hears "Everyday".
2. It asks for **the Gorro PIN**, because this money is at Gorro. Taskiem shows the screen; what Tolu types is locked on the phone and only Gorro can open it ([§9.4](#94-the-companys-own-pin)).
3. Gorro checks the PIN. If it is wrong, Gorro says so.
4. Gorro sends ₦5,000 from its own money to the account number of Tolu's Taskiem wallet, as it would to any bank account. Tolu agreed to share that number.
5. Taskiem says **₦5,000 is in your wallet** when it lands, as it does for all money in.

Taskiem did not check the PIN, send the money, approve it or decide it.

### 7.4 When a loan company plugs in

**The loan is the company's. Taskiem is not the lender, does not decide, does not hold the money, does not collect and takes no share.** With Gorro as the example:

| Step | What Taskiem does | What the lender does |
| --- | --- | --- |
| `/gorro loan 60k` | Shows the lender's form, sends the answers | Says what it needs to know |
| The decision | Waits | Decides, by its own rules |
| The offer | Shows the lender's figures in full, under its registered name | Sends every figure: received, repaid, interest, fees, yearly rate, dates, cost of lateness |
| **Agree, with my Gorro PIN** | Passes on the yes and the locked PIN; gives Tolu a copy of what was on screen | Checks its PIN. Makes the agreement, under its own licence |
| The ₦60,000 | It arrives in the wallet like any transfer | Sends it |
| The reminder | Delivers it to **that person only** | Decides when, within [the limits](#124-messages-from-an-app) |
| Repaying | From the Taskiem wallet: the Taskiem PIN, pays, tells the lender | Records it |
| Late, unable to pay, a dispute | Shows the lender's choices and how to reach it | Everything else |

Two things Taskiem does insist on for any lender, because they protect the person holding the phone:

- **The whole cost before the yes.** An offer with a missing figure is not shown.
- **Nobody else is ever told.** No step can send a person's debt to someone else, and an app has no contacts to send it to.

That the lender is the lender does not by itself put Taskiem outside the app stores' and regulators' rules on loans: they also speak of those who connect people to lenders. See [§16.3](#163-services-with-a-licence).

### 7.5 An Ajo

Gorro runs it. Taskiem offers two small general things that any company with groups can use:

- **Share a card in a chat.** Bola shares "Market women" from Gorro's card into their chat group. The card carries an invitation code Gorro made. Gorro learns who pressed **Join**, and nothing about the chat.
- **Ask several people.** Gorro sends a card to each member who added Gorro. Each answer goes back to Gorro, with that member's Gorro PIN where Gorro asks for it.

Whose turn it is, how the order was drawn, who has paid and what happens when someone does not: Gorro's system and Gorro's rules.

### 7.6 A parcel, a clinic, a school, a gym

| App | The person says | The company's system | Money |
| --- | --- | --- | --- |
| **SwiftGo** | "where is my parcel with swiftgo" | Finds parcels for that phone number | None |
| **Mama Clinic** | `/mamaclinic book` | Gives the free times, then keeps 11:20 for Ada | None, or pay on the day |
| **Greenfield School** | `/greenfield results` | Knows this parent has Tobi in JSS 2 | None |
| **FitZone** | "book spin with fitzone tomorrow evening" | Knows their plan and the places left | None. `renew` asks to pay |
| **A church** | `/harvesthouse serve` | Its rota | None |
| **A landlord** | `/adeestates repair` | Opens a repair | None. `rent` asks to pay |
| **A power company** | `/lightco outage` | Which areas are out, and until when | None |
| **A small bakery, no system at all** | `/kemibakes order` | A workflow and a table it made on Taskiem ([§9.5](#95-a-company-with-no-system)) | Asks to pay |

Nothing in the rest of this plan mentions savings, loans, parcels or results. That is the test that it is a socket.

## 8. What an app is made of

### 8.1 The document

One document, `app/v1`, versioned and published like a workflow. The editor writes it; nobody has to see it.

This one shows the whole plan. What is accepted today is [app/v1](../contracts/app-v1.md#the-document): `x-field` is for later, and `workflow` is a workflow's id.

```json
{
  "app": "app/v1",
  "handle": "swiftgo", "name": "SwiftGo", "about": "Send and track parcels", "colour": "teal",
  "sees": ["name", "phone"],
  "connection": { "url": "https://api.swiftgo.example/taskiem", "test_url": "https://test.swiftgo.example/taskiem" },
  "home": { "command": "home" },
  "commands": [
    { "name": "home",  "about": "Your parcels", "answers_at_once": true },
    { "name": "track", "about": "Where a parcel is", "answers_at_once": true,
      "says": ["where is my parcel", "has my package moved"],
      "input": { "properties": { "parcel": { "type": "string", "title": "Parcel", "choices": "parcels" } } } },
    { "name": "send",  "about": "Send something",
      "input": { "required": ["from", "to", "size"], "properties": {
        "from": { "type": "string", "title": "Pick it up from", "x-field": "place" },
        "to":   { "type": "string", "title": "Take it to", "x-field": "place" },
        "size": { "type": "string", "title": "How big", "enum": ["Small", "Medium", "Large"] } } } },
    { "name": "cancel", "about": "Stop a parcel", "workflow": "Cancel a parcel" }
  ],
  "on": { "added": true, "removed": true },
  "help": { "phone": "+2348030000000", "hours": "Every day, 7 am to 9 pm" }
}
```

A command is answered **by the company's system** at the connection's address, or, with `workflow`, **by a workflow**. Both can live in one app, and the person cannot tell the difference.

### 8.2 Commands

- A name is `^[a-z][a-z0-9-]{1,23}$`, unique **inside the app**. Taskiem's own words (`save`, `pay`) are free after a handle: `/gorro save` cannot be mistaken for ours. Four names stay Taskiem's in every app: `help`, `remove`, `report`, `settings`.
- Up to 24 commands. `about` is one line; `says` are up to eight examples.
- `input` is the form: the field kinds tools have today, up to ten fields. A field's **choices can come from the company's system** (`"choices": "parcels"`), even depending on another field, as the clinic's times depend on the day. The form asks for them as it opens.
- A number that is **an amount of money** says so (`"x-form": {"unit": "naira"}`, in naira). Every box then shows ₦, and what was typed reads back as ₦5,000, on WhatsApp too.

### 8.3 How careful a command is

| Care | What the person sees |
| --- | --- |
| **Answers at once** | The answer. No yes first: they added the app and asked the question |
| **Asks yes** | What will happen, then **Yes** |
| **Asks to pay** | What will happen, the amount, then Taskiem's payment sheet and the **Taskiem PIN** |
| **The company's PIN** | Not a care Taskiem gives: the company's system asks for its own PIN whenever it wants to ([§9.4](#94-the-companys-own-pin)) |

- For a workflow, Taskiem works it out from the steps, as today.
- For the company's own system Taskiem cannot look inside, so the company **says** which commands only read (`answers_at_once`) and everything else asks yes. The request carries `"preview": true` until the person has said yes, so its system knows not to change anything. A company that changes things on a command it marked as reading is breaking its agreement; people's reports and Taskiem's own test before publishing look for it.

### 8.4 Answers

Taskiem draws a fixed set. That is why every app looks right on every phone, works in light and dark and with a screen reader, and why **no company can draw a false PIN screen**.

| Answer | Holds | Example |
| --- | --- | --- |
| `text` | A sentence | "Saved. Everyday now holds ₦15,000." |
| `card` | A title, a line under it, up to eight pairs, a photo | A balance, a class |
| `list` | Up to 20 rows, each with a line and a button; more on asking | Statement, parcels |
| `steps` | What is done, what is next | A parcel on the way |
| `progress` | A figure, a target, a date | A savings goal, a course |
| `people` | Names, who has done their part, whose turn | An Ajo, a rota |
| `terms` | You get, you give, dates, lines, a document. All of it shown before **Agree** | A loan offer, a gym contract |
| `home` | Up to four tiles and four buttons | The home card |

- Buttons (up to four) start one of the app's own commands, with values. They carry a short code Taskiem makes, not the values, so one copied to another person does nothing.
- Text is plain text: a title of 40 letters, a line of 80. A web link shows only as a button, only to a web address the company proved is its own, with that address written on it. A phone number shows as a call button.
- Photos are fetched by Taskiem, checked for size and kind, and served by Taskiem, so a company does not learn a person's address on the internet. The whole paper of `terms` is a link to a page of the company's own, which opens there.

**The home card** runs one command that only reads, with 3 seconds to answer. **Open** shows the same command's longer answer on a full screen, with up to ten sections of the kinds above.

**A card in the chat is a message, kept as it was answered**, with its time. Yesterday's balance stays yesterday's, and a **Refresh** appears after an hour. Taskiem does not quietly call a company again because somebody scrolled.

## 9. Connecting a company's system

The centre of this plan. It should take a developer an afternoon.

### 9.1 Two ways

| | Straight to the company's system | Through a workflow |
| --- | --- | --- |
| For | A company with developers and a running system | A company that would rather draw it; or steps in between: ask, pay, tell, send an email |
| It gives | One web address | A workflow for each command |
| Taskiem sends | The request below | The same facts, as `trigger.customer` and `trigger.body` |
| It uses | Its own code | `http` steps, connectors, tables, and the new step **Ask your system** (`app@1/call`), which signs requests and adds who is asking |

### 9.2 The request and the answer

Taskiem sends a `POST` to the one address:

```http
POST /taskiem HTTP/1.1
Host: api.gorro.example
Content-Type: application/json
Taskiem-Request: req_5tq2v8…
Taskiem-Signature: t=1799229720,v1=6f0c…

{
  "v": 1,
  "kind": "command",
  "command": "balance",
  "input": {},
  "preview": false,
  "customer": { "id": "cus_8f2k6m1qzt4w", "account": "GR4471", "name": "Tolu Ade",
                "phone": "+2348031234567", "language": "en" },
  "channel": "app",
  "mode": "live"
}
```

The company's system answers `200` with **one** of these:

| Answer | Means | What the person sees |
| --- | --- | --- |
| `{"answer": {…}}` | Done | The card |
| `{"ask": {"field": {…}}}` | One more thing is needed: "Which savings?" | Choices in the chat, or a sheet. The same request comes again with the value. At most three times |
| `{"pay": {"amount_kobo": 500000, "for": "Rent savings", "ref": "sv_201"}}` | It needs to be paid from the wallet | [§14](#14-when-money-is-involved) |
| `{"pin": {"for": "Withdraw ₦5,000 from Everyday"}}` | It wants **its own PIN** | Taskiem's screen for that company's PIN ([§9.4](#94-the-companys-own-pin)) |
| `{"wait": {"text": "Looking for a rider", "for": "20m"}}` | It will answer later | A card that says so |
| `{"link": true}` | It does not know this customer | [§10.3](#103-tying-to-an-account-they-already-have) |
| `{"sorry": {"text": "Spin is full tomorrow", "buttons": […]}}` | No, with a reason | The reason, and what else they can do |

Other `kind`s arrive at the same address: `choices` (for a form), `paid`, `added`, `removed`, `link`, `event` (a yes or no to something the company sent). An unknown kind should be answered `204`; Taskiem adds new ones that way without breaking anyone.

### 9.3 Trust, both ways

- **It is really Taskiem.** `v1` is the HMAC-SHA256 of the time, a dot and the exact body, with the connection's key. A company refuses a time more than five minutes off. Two keys work at once while one is being changed. The same shape as webhooks Taskiem receives today, with the time added.
- **It is really the company.** The address must be `https`, public, and on a web domain the company has proved is its own. Calls go out through the same guard as `http` steps, which refuses private addresses. Redirects are not followed.
- **Later answers and messages** go to Taskiem's API (`POST /v1/app/answers/{request}`, `POST /v1/app/tell`) with a key made for that and nothing else.
- **Never twice.** `Taskiem-Request` is the same when Taskiem tries again. A company must answer the same request the same way; **Check and publish** tests this by sending one twice.

**Time.** A command has 8 seconds, the home card and choices 3. A longer job answers `wait`. Reads are tried once more by themselves; anything that changes something is tried again only with the same request number.

**What Taskiem gives developers:** a page with the whole contract, the checks and examples in the common languages; a **Try a request** box ([§6.8](#68-the-companys-side)); every request of the last seven days with its answer and time, personal details hidden; and a small sample service to copy.

### 9.4 The company's own PIN

When a company's service asks for a PIN, it is **the person's PIN with that company**: Tolu's Gorro PIN, made at Gorro, kept by Gorro, checked by Gorro. A company decides whether it has one at all, when to ask, how many tries there are and what happens after. A gym or a school may never ask.

| What the person does | Whose PIN |
| --- | --- |
| Withdraws savings, moves money inside Gorro | Gorro's |
| Agrees to a loan, says yes to a cluster's payment | Gorro's |
| Anything else a company wants to be sure about | That company's |
| Pays, saves or repays **from their Taskiem wallet** | **Taskiem's.** The company cannot give this yes, because the money is not at the company |

**How it works**

1. The company's system answers `{"pin": {"for": "Withdraw ₦5,000 from Everyday", "pairs": […]}}`. How many digits it has, 4 to 8, is in the document with the public key.
2. Taskiem shows its screen for a company's PIN: the company's mark, *Enter your Gorro PIN*, *Not your Taskiem PIN*, and what it is for. It never looks like the payment sheet.
3. The phone locks what was typed with the company's **public key**, together with the number of this request, so it opens only at the company and is no use for any other request. (JWE, `ECDH-ES` with `A256GCM`.)
4. Taskiem sends the same request again with `"pin": "eyJhbGciOi…"`. Its servers hold no key that opens it.
5. The company opens it, checks that the number inside is this request's, and checks the PIN. It answers as usual, or `{"pin": {"error": "wrong", "tries_left": 2}}`, or `{"sorry": …}` when the account is locked.

**Rules**

- The PIN is never in `input`, the chat, a voice note, the model, a log or **What went to Gorro**, which says only "Gorro PIN". The locked one is forgotten as soon as the company has answered; one a workflow asked for stays, locked with the company's key, in that run's record, where Taskiem cannot open it.
- It is asked for only in answer to something the person just did, never in a message from an app.
- **Forgot your Gorro PIN?** opens what the company chose: one of its commands or its own page. Making and changing the PIN is the company's.
- If somebody says or types "my gorro pin is 1234" in the chat, Taskiem does not send it on, read it or keep it, and says so; on Telegram it deletes the message, and on WhatsApp it asks them to.
- A fingerprint can stand in for a **Taskiem** PIN. It cannot for a company's, because Taskiem would have to keep that PIN.
- Leaving the screen is a no. Nothing is asked twice by itself.
- On the canvas it is the step **Ask for their PIN** (`app@1/ask_pin`). The run carries only the locked PIN, to the company's system. A company with no system of its own cannot have a PIN, because there is nobody to open and check it.

**Who may ask.** A company says it uses a PIN when its app is checked, and why, and gives its public key with a passkey. A company that has no accounts has no reason to ask. People use the same PIN in many places, so a dishonest company could collect them: this check, the words on the screen and people's reports are what stand against it, and it is said here because no lock can prevent it.

### 9.5 A company with no system

A bakery has no system to plug in. It can **make one on Taskiem**: a table of orders, a workflow for each command, as businesses do now. Then its system happens to live here. It is still **its** system: it designed it, its figures are its own, and Taskiem gives the tools and not the promise.

A company keeping **money that belongs to other people** should not do this in a table: two withdrawals pressed at once could both pass. The editor says so when a workflow both keeps a balance in a table and sends money. Those companies bring a proper system of their own.

### 9.6 Ready-made starts

An app can start from a sample: *booking*, *tracking*, *membership*, *school*, *an account with a balance* (which needs the company's system), or from a sentence: "an app where parents see results and tell us a child is absent". The builder drafts the commands, forms and cards; the company connects the answers. In code and Git it is one file, `app.json` ([docs/git.md](../git.md)), proposed there once everyone has the version, with a helper and a sample service in [`examples/company-app`](../../examples/company-app/README.md), and a page for whoever connects the system, **Build → Your app → Connection → For developers**.

### 9.7 Publishing

**Check and publish** tries everything against the test address first and says each problem in a sentence:

1. Every command answered, in time, with an answer Taskiem can draw.
2. A request with a wrong signature was **refused** by the company's system. If it answers anyone, it is not ready.
3. The same request sent twice gave the same answer.
4. A customer it does not know gets `link` or a proper empty card, not someone else's data and not an error. Whether it is somebody's cannot be told by a machine, so what came back is kept in a few words, long numbers by their last four, for Taskiem's people to read.
5. A workflow that looks people up by something typed ([§10.2](#102-it-cannot-be-faked)).
6. Words: nothing asks for a PIN, a one-time code, a BVN or card details **in a form** (a company's PIN has its own screen, §9.4); nothing pretends to be Taskiem.

The first publish, a change of web domain, and a request to see something new wait for a person at Taskiem. Everything else is live at once, can go to a few people first, and can go back with one press.

## 10. Who is asking

The first thing to build, and the one mistake that cannot be made.

### 10.1 What the company is told

- **`id`**: `cus_…`, worked out from the person and the company with the company's own key. The same person is a different id at every company, so two companies that put their lists together learn nothing.
- **`name`, `phone`, `email`**: only if the person agreed. The phone was proved with a code; `phone_verified_at` says when.
- **`account`**: the company's own number for them, once tied.
- **`pin`**: the locked company PIN, only when the company asked for it ([§9.4](#94-the-companys-own-pin)). Being signed in to Taskiem says who is asking; the company's PIN is the company's own extra proof.

A workflow gets the same as `trigger.customer`. Today's **Their tools** get it too.

### 10.2 It cannot be faked

- It is filled in by the server from the signed-in session, after the form's values are checked. A form field may not be called `customer`, so that nobody mixes up the two.
- The model never sees it and cannot propose it.
- A workflow that reads records by something **typed** (`trigger.body.phone`) and not by `trigger.customer` cannot be published until that is dealt with. In plain words: *"Balance looks people up by a number they type. Anyone could type someone else's. Use who is asking instead."* The step that does it is named, and the maker changes it there. The same is asked of a step that changes or removes rows, whose filter must be who is asking.
- For a company's own system Taskiem cannot see the code, so the developer page says it first and largest: **use `customer`, never `input`, to decide whose data to show.** The check with an unknown customer (§9.7, 4) catches the worst of it.

### 10.3 Tying to an account they already have

Phone numbers in Nigeria are given out again. "This person holds this number today" does not prove "this is your old customer", and the company, not Taskiem, has to be satisfied. When its system answers `link`, one of two things happens, as the company chose:

- **A code the company sends** by its own means (the email or number it has on file), typed in a Taskiem sheet and passed on (screen 3).
- **The company's own sign-in page**, opened in the browser at its own address, coming back with a one-time code. For companies that already have one.

If it is satisfied, it answers with `account`, and Taskiem sends that with every request from then on. If the person's Taskiem account is later recovered or its number changes, the tie is dropped and made again, and the company is told: also when the account was recovered with the number it had.

## 11. The name

### 11.1 Getting one

- `^[a-z][a-z0-9]{2,19}$`: letters and digits, 3 to 20.
- **One owner on all of Taskiem**, compared after folding: lower case, tone marks gone, look-alikes the same (`g0rro` is `gorro`).
- It must match the company's registered or trading name, or a trade mark it can show.
- When an app closes, or its business is [removed](../operator-console.md#close-a-business), its word is kept free for **12 months**, so nobody can take `/gorro` and meet its customers. It never passes to another company without a person looking.
- One app for each business. It can change its word once a year; the old one points to the new for 12 months.

### 11.2 Words nobody can take

1. Everything Taskiem reads as its own, in all five languages (`wdcheck.ReservedCommand`).
2. **Protected names**: banks, payment companies, telcos, billers, government bodies. Only that organisation, checked by a person.
3. Words that promise or frighten: `freemoney`, `loan`, `bvn`, `efcc`, `police`, `support`, `security`, `verify`.
4. What [moderation](../moderation.md) blocks.

Handles answer on **You**, a person's own side, and inside a business once its owner adds the app ([§14.6](#146-inside-a-business)). There, **the business's own words come first**: when a tool of its own has the same name as an app, the tool opens. The app stays in the business's list of apps, under its company's name, so nothing a business has today changes.

### 11.3 Being checked

Before anyone outside the company can add it, Taskiem checks **who the company is**: its registration, a director, a working phone and email, its web domain and its name. For services that need a licence it also asks to see the licence ([§16.3](#163-services-with-a-licence)).

The shield means only that, and the add sheet says so: *Checked by Taskiem* names the company; *Gorro runs this, not Taskiem* says whose service it is.

## 12. Adding, removing and what is shared

### 12.1 Adding

A person meets an app by its word, a link or QR code (`https://<host>/a/gorro`), their chat with the business (**Add to your chat**), an invitation someone shared, or later in Discover. Adding once records which app, what it may see, reminders yes or no, and when, with the words they were shown.

### 12.2 What an app may ask to see

| | Default |
| --- | --- |
| Name | Asked |
| Phone number | Asked |
| Email | Only if the app needs it |
| The account number of their Taskiem wallet, so the company can pay them | Only if the app needs it, and said plainly |
| One place, photo or signature | Each time, by the form's own button, as [device fields](device-fields.md) do |

There is **no way to ask** for contacts, chats, groups, the wallet's balance or history, location all the time, other apps or the phone's files. They are not switched off; they do not exist. Wanting something new later means asking each person again.

### 12.3 Removing

**Remove Gorro**, or `/gorro remove`, works at once: nothing more is sent, no more reminders, the company is told. The sheet says what stays: *"Your savings and loan stay with Gorro."* Taskiem forgets the tie, not the debt. A company invites nobody: an invitation is a card a person shared, and blocking that person stops theirs.

### 12.4 Messages from an app

A company may write only to people who added its app, with `tell`:

- Kinds: `due`, `done`, `changed`, `ask` (a yes or no), `security`, and `offer`. **Offers are off** unless the person turns them on, and at most one a week.
- At most three a day for each person, answers to what they asked not counted, and none between 9 pm and 7 am except `security`.
- It arrives as the app's card in the Taskiem chat, with **Mute** one press away.
- A phone's notification says "Gorro has a message for you", and never an amount or the word loan: other people see phones.
- About money owed: at most one a day and three a week, between 8 am and 6 pm, to that person only.

## 13. How words reach a command

The founder's rule stands: *the model is the real decider*. No word lists for each app.

| What is typed | How it is read |
| --- | --- |
| `/gorro` | Exact. The home card |
| `/gorro balance` | Exact handle, exact command |
| `/gorro save 5000 for rent` | Exact handle and command; the model reads the rest into the form |
| `/gorro put 5k aside for rent` | Exact handle; the model chooses among **Gorro's** commands |
| "save 5k with gorro for rent" | The model is told which apps this person added. An app that is named is the only one offered |
| "where is my parcel" | No app is named. If one added app fits, it is **offered** ("Ask SwiftGo?"). If two fit, it asks which |
| "what is my balance", "send 5k to Bola" | Taskiem's own. **Taskiem's words win over any app's.** Paying and sending are never handed to an app that was not named |

- **What the model is told** of each added app: handle, name, command names, their lines, examples and field names. Never an answer or a person's data. A company wrote those words, so they go in as data, cut to length and screened when published. The model can answer only with a command from the list and values that fit its form. The worst a hostile description can do is have its own command offered wrongly, on a card with its own name, that does nothing until pressed.
- **Words alone start only commands that answer at once**, and only when the app was named. All others show what will happen first.
- **Nothing the company answers is read as an instruction.** Answers are drawn, not given to the model. (Asking about an answer, "why is it lower than last week", is left for later on purpose.)
- **Voice** and the other four languages work as they do for everything else in the chat. An app's own words are in the languages its maker wrote; the person's language is in the request.
- A person may add 50 apps. The model is told the ones named in the message and those used in the last 30 days, up to eight.

## 14. When money is involved

Most apps never need this section. It is one narrow doorway: **a company asks, the person pays from their Taskiem wallet, the company is told.** What the money is for, and what it becomes, is the company's.

### 14.1 Asking

The company's system answers `pay` (a workflow uses **Ask them to pay**, `app@1/ask_to_pay`) with an amount, what it is for in up to 40 letters, its own reference, and how long to wait (30 minutes, up to 24 hours).

The person sees Taskiem's payment sheet: the company's **registered name**, the amount, the fee, what is left after. This is the **Taskiem PIN** (or fingerprint, or passkey), because the money leaves the Taskiem wallet. The company never sees it. Free and at once to a company's Taskiem wallet. If they have no wallet money, a bank transfer to a number made for that one payment, as invoices have today. Or **Not now**, and the company is told.

Money goes only to the company's own Taskiem wallet, opened by its owner. An answer cannot name an account. A second payment of the same request, and a transfer of less than was asked, go back by themselves, to the payer's Taskiem wallet; with no wallet, the company is told to send it back by hand.

### 14.2 Telling the company

Taskiem sends `{"kind": "paid", "ref": "sv_201", "payment": "pay_71c…", "amount_kobo": 500000}` until the company's system says it has it: at once, then further and further apart for 30 days, always with the same payment number.

| | The person sees |
| --- | --- |
| It answers | Its card: **Saved** |
| It has not answered after a minute | **Checking**: you paid, Gorro has been paid, Gorro has not said it is saved. You will not pay twice |
| 15 minutes | The same. The company's people are alerted |
| 24 hours | The same: "Gorro has your money and has not confirmed it yet. We keep asking", with the receipt and **Call Gorro**. Taskiem's people are told |
| A week in which it confirms nothing for anyone | Gorro's app has stopped. What was paid and not confirmed is on its card, with Gorro's phone number |

**Slow to confirm.** Payments never close. A company can serve thousands, so one person's payment says nothing of everybody's; and the systems a company depends on can be down for a day or more. When its system confirms nothing for anyone, who is about to pay is told, and chooses: "Gorro is slow to confirm payments right now. You can still pay. It may take longer, and we'll tell you when Gorro confirms it."

| | What happens |
| --- | --- |
| A few payments are stuck, others are confirmed | No warning. Only those people see **Checking** |
| Nothing confirmed for an hour, with three payments of at least two people waiting; or one payment waiting 24 hours, and nothing confirmed since | The warning, on the home card and on each new payment. **Pay** still works. [Repeated payments](#145-paying-again-and-again), which nobody is there to choose for, wait. The company is told at once and each day, and can press **Ask it again now** under Your app → Payments |
| It confirms one payment | The warning goes, and all that wait are asked about at once. Those made before it spoke do not start the warning again |
| A week in which it confirms nothing | The app stops, and only Taskiem's people open it again |

Payments a workflow asked for do not count, and carry no warning: no system of the company is asked about those.

![The warning before paying, the home card, a payment being asked about, one confirmed, and an app that stopped](business-apps/20-slow-to-confirm-light.webp)

*In dark: [20-slow-to-confirm-dark.webp](business-apps/20-slow-to-confirm-dark.webp).*

![Your app, Payments: what its system has not confirmed, and until when](business-apps/21-slow-to-confirm-company-light.webp)

*In dark: [21-slow-to-confirm-company-dark.webp](business-apps/21-slow-to-confirm-company-dark.webp).*

One request is one payment, whatever is pressed twice. A company can send it back with `POST /v1/app/payments/{payment}/refund`, from its own wallet; with too little there, it waits and goes by itself later. All its payments, and those it has not answered, are under **Your app → Payments**.

### 14.3 Limits

The person's own daily limit and their wallet's tier count these with everything else. Beside them, each app has *the most you can pay it in a day* (₦50,000 to start), which the person can change.

### 14.4 Money to the person

The company sends it itself, from its bank or its Taskiem wallet, to the account number the person agreed to share. **No app command can make Taskiem pay anyone.** A company that wants a workflow to pay does that in its own workflow, under its own approvals, as today; the rule that a customer cannot start a step that moves the company's money stays exactly as it is.

### 14.5 Paying again and again

A gym plan, or a school's fees each term. The person agrees **once**, with their Taskiem PIN, to one company and one purpose: how much, how often, until when (12 months at most). Later payments go by themselves, without the PIN, and only inside what was agreed.

| The company chooses | Who starts a payment | The amount |
| --- | --- | --- |
| **Taskiem, on a fixed date** | Taskiem. It suits a company with no system | Always the same |
| **Your system asks** | The company, each time | Up to the most the person agreed to |

On a fixed date, the day is the one each person joined (the 31st becomes the last day of a shorter month, then goes back), or one day for everyone, with the first payment in full or only for the days left.

![Agreeing: a fixed date, a smaller first payment, and the PIN](business-apps/22-repeated-agree-light.webp)

*In dark: [22-repeated-agree-dark.webp](business-apps/22-repeated-agree-dark.webp).*

| | What happens |
| --- | --- |
| The day before each one | The person is told, with what is in their wallet. They can skip that one |
| Too little money | Tried for two days, then both are told. Never part of it |
| A higher price | Each person is asked, at least a week before. They can answer until it starts, at 9:00 that day; with no yes by then, the payments end. A lower one needs no yes |
| Stop | One press, under **Repeated payments**. Removing the app stops them too. It stops the money only: "Your plan at FitZone may end too. Ask them." |
| The company is [slow to confirm](#142-telling-the-company) | They wait, and go once it confirms a payment again. Someone agreeing just then sees the warning, and their first payment goes |
| Asking too much, twice in one period, too early or after the end | Refused, and nothing is taken |

![After agreeing: the day before, paid, not paid, a new price, and the list](business-apps/23-repeated-after-light.webp)

*In dark: [23-repeated-after-dark.webp](business-apps/23-repeated-after-dark.webp).*

The limits of [§14.3](#143-limits) count these too. Only the Taskiem wallet pays them, and never a loan. On Telegram the yes is given on the page that opens, on WhatsApp in its form; the PIN is never in a chat. The company makes its plans, and sees who agreed, under **Your app → Repeated payments**.

![Your app, Repeated payments: who starts each one, the day, and what a person sees](business-apps/24-repeated-company-light.webp)

*In dark: [24-repeated-company-dark.webp](business-apps/24-repeated-company-dark.webp).*

**The company's screens.** Under the plans is who pays, with no API needed:

| Screen | What it does |
| --- | --- |
| Who pays | Found by name, phone or the company's own number; paying, not paid and ended apart. A person's name and phone show only when the app asks for them and the person shares them. Without a name it is "Customer m-187" |
| A new price | For a plan or one person, at least 7 days ahead, with a reason. For those who pay now, for those who join from now on, or both; the second publishes the plan with that price, so it needs the right to publish. Beside it is the card each person gets |
| The answers | How many agreed, have not answered or said no, and who. **Keep the old price** takes the new one back: everyone who was asked is told, those who agreed too |
| One person | What they pay, each payment and how it went, **Change the price** and **End**. Ending takes nothing more and gives no money back; the person is told, with a way to ask the company why |

![Repeated payments: the plans, and who pays](business-apps/28-price-who-pays-light.webp)

*In dark: [28-price-who-pays-dark.webp](business-apps/28-price-who-pays-dark.webp).*

![A new price: from when, why, for whom, and what each of them sees](business-apps/29-price-new-light.webp)

*In dark: [29-price-new-dark.webp](business-apps/29-price-new-dark.webp).*

![What people answered to the new price](business-apps/30-price-answers-light.webp)

*In dark: [30-price-answers-dark.webp](business-apps/30-price-answers-dark.webp).*

![One person's payments](business-apps/31-price-one-person-light.webp)

*In dark: [31-price-one-person-dark.webp](business-apps/31-price-one-person-dark.webp).*

![Ending one person's payments](business-apps/32-price-end-light.webp)

*In dark: [32-price-end-dark.webp](business-apps/32-price-end-dark.webp).*

![The same on a phone, and what a person sees when the company ends it](business-apps/33-price-phone-light.webp)

*In dark: [33-price-phone-dark.webp](business-apps/33-price-phone-dark.webp).*

**Before this is turned on for everyone**, the wallet's provider and a lawyer confirm that a later payment may go without the PIN.

### 14.6 Inside a business

Mama Bee Foods sends parcels with SwiftGo. Its owner adds SwiftGo to **the business's** Taskiem chat, and picks the staff who can use it.

| | How it works |
| --- | --- |
| Who adds and removes an app | An owner |
| Who uses it | The owners, and the staff they pick. Others see "You can't use SwiftGo here yet" and **Ask the owner** |
| What the company sees | The business: its name, its phone number (its own WhatsApp line; without one, none is sent), and its wallet number if agreed. Which of its people asked, **by name only**. Never anyone's own phone, email or account |
| The company's customer | One: the business. An owner who uses SwiftGo on their own side is another customer there |
| The company's own PIN | The business has one account there, so one PIN. Only the owners, and the staff they pick for it, are asked for it |
| A card | In the chat of who asked. Messages the company starts reach everyone who uses the app |
| Someone leaves the business | They use its apps no more, and not again by coming back. The business's account stays |
| On which screens | The phone and the web. Telegram and WhatsApp later |

![Adding an app to a business, choosing who uses it, and asking it](business-apps/25-business-add-light.webp)

*In dark: [25-business-add-dark.webp](business-apps/25-business-add-dark.webp).*

**Paying.** An app is paid from the business's own Taskiem wallet, **wallet to wallet or not at all**, by the rules the business already has for its payments:

| Who pays | What happens |
| --- | --- |
| An owner | Their Taskiem PIN, and it is paid |
| Staff who may pay | Within their limit, paid at once. Over it, or the first payment to that company, an owner approves it first. Until then the one who sent it can take it back |
| Staff who may not pay | **Ask the owner**, who gets the same card in their own chat |

An approval that comes after the company's time to be paid is refused, and nothing leaves the wallet. The card says who asked, who paid and who approved.

**Repeated payments** ([§14.5](#145-paying-again-and-again)) are agreed to by an owner, whose yes counts for each later payment. They belong to the business: if that owner leaves they go on, and any owner can stop one.

![Waiting for the owner, paid, and the app's page in the business](business-apps/26-business-manage-light.webp)

*In dark: [26-business-manage-dark.webp](business-apps/26-business-manage-dark.webp).*

**The company chooses** whether businesses can add its app: **Your app → Who and trust → Businesses can use this too**. It is off until turned on, because its system then meets a new kind of customer. The page shows what changes before it is saved. An app for businesses only can turn people off; those who have it keep it.

![Your app: who can add it, and what changes for the system](business-apps/27-business-builder-light.webp)

*In dark: [27-business-builder-dark.webp](business-apps/27-business-builder-dark.webp).*

## 15. When things go wrong

| What | What the person sees | What happens |
| --- | --- | --- |
| The company's system is slow | "Asking Gorro…" on the button or the form; for words typed in the chat, the chat's own "typing…" | 8 seconds, then the next row |
| It is down | "Gorro is not answering now", with the last home card and **its time** if there is one | A question is tried once more. Something that changes things is not sent again unless it may have arrived, and then with the same number |
| It answers nonsense | "Gorro sent something we could not show" | Kept for the company to see, with what was wrong |
| It keeps failing | One sentence at the top of its card | After 5 failures in a row Taskiem asks it only once a minute until it is back, and tells its people |
| The company's PIN is wrong | "Gorro says that is not it. 2 tries left" | The company counts. Taskiem only shows it |
| They typed their Taskiem PIN by mistake | The same | Only the company could open it. It learned a wrong PIN, so if it happens the person can change their Taskiem PIN in Settings |
| We do not know whether it worked | "We are asking Gorro whether this went through" | The same request again. Never a new one |
| Paid, not confirmed | **Checking** | [§14.2](#142-telling-the-company) |
| It no longer knows them | "Bring your Gorro account again" | [§10.3](#103-tying-to-an-account-they-already-have) |
| A wrong figure | The company's name, the time, **Talk to Gorro** | The company's to put right |
| No network on the phone | What was typed, waiting, as other messages | Not for things already pressed with a PIN: those are asked about, not repeated |
| Taskiem paused the app | "Taskiem has paused Gorro", why, and Gorro's own phone and address | People can always reach the company itself |
| The company closes its app | A notice and a date | Its service may go on elsewhere. The word is kept free |

**We never make up a zero.** "₦0" and "we do not know" are different things to a person looking for their savings.

## 16. Safety and rules

### 16.1 What could go wrong, and what stops it

| Risk | What stops it |
| --- | --- |
| Seeing someone else's data | `customer` from the server; the check on workflows; the unknown-customer test; the page for developers |
| `/gtbank` run by a thief | Protected names, folded look-alikes, a checked company, a proved web domain, the registered name on every payment, and the whole word needed before an app is offered |
| A false Taskiem PIN screen | Companies cannot draw. Forms cannot ask for a PIN, a code, a BVN or a card. Taskiem never asks for a PIN in a message |
| The two PINs mixed up | Two screens that look different, each saying whose PIN it is and what for. A company's PIN screen says *Not your Taskiem PIN* |
| A company's PIN stolen on its way | Locked on the phone for that company and that request only |
| "Pay to this account instead" in an answer | Account numbers beside banking words are held back in an app's text, as chats warn about today |
| Someone pretending to be Taskiem to the company | The signature, its time, and the publish check that a wrong one is refused |
| Reaching inside our network through an address | The same guard as `http` steps, no redirects, addresses checked at each call |
| Hostile words in a description or an answer | [§13](#13-how-words-reach-a-command): data for the model, never instructions; answers only drawn |
| An app that pesters | §12.4 on the server. Three different people's reports in 30 days bring a person to look, as for public pages |
| Flooding a company's system | Limits for each person and app; one slow company cannot hold up others |
| A stolen company login | A passkey for the key each time, and for the handle, the domain and the PIN's key once the app is live (before that, Taskiem's people look at it first); owners told of each |
| A stolen phone | The Taskiem PIN for the wallet, the company's PIN for the company |
| Too much kept by Taskiem | Requests and answers are kept sealed for 7 days for finding faults, then only that they happened, with the company's own words about them gone too. An answer that came later is kept 7 days from when it came. Cards in the chat are the person's messages |

An app touches a company's data and a person's data, which sit behind different walls in the database. It goes through the audited door customers' tools use (`taskiem_customer_enter`), with its own named actions.

### 16.2 Privacy

The person can see all that was sent to each app and when (**What went to Gorro**). The company is answerable for what it does with it; Taskiem for sending only what was agreed. The Nigeria Data Protection Act applies to both and was **not** read again for this plan; the lawyer checks §12 against it.

### 16.3 Services with a licence

The service is the company's, so the **licence is the company's**. Taskiem's own duty is to not put an unlicensed one in front of people: [moderation](../moderation.md#what-is-not-allowed) already refuses "loans, savings or payments that need a licence the business does not hold". So a company offering savings, loans, insurance, medicines and the like shows its licence when its app is checked, and again when it runs out: Taskiem's people write down the licence and the day to look again, and the app is back on their list 30 days before it.

**One thing being only the plug does not settle.** For lending, the rules and the stores name those *in between* as well as the lender. Read on 30 December 2026; this is not legal advice:

| Who | What they say | What we do before the first lender goes live |
| --- | --- | --- |
| **Google Play** | [Its rules](https://support.google.com/googleplay/android-developer/answer/9876821) for loan apps include apps that "connect consumers with third-party lenders", and loan apps may not have access to contacts, photos and videos, or exact location. The Taskiem app uses all three | Ask Google in writing whether showing a lender's app makes Taskiem one. Until it says no, `/gorro loan` can open the lender's own page in the browser |
| **Apple** | [Its rules](https://developer.apple.com/app-store/review/guidelines/) allow a yearly rate of at most 36% with all costs, and none due in full within 60 days (3.2.2(ix)). An app offering mini apps answers for them: reporting, blocking, a list, consent for data (4.7) | Ask lenders to keep within it. The rest is in this plan already |
| **Nigeria's consumer protection commission** | [The 2025 lending regulations](https://fccpc.gov.ng/wp-content/uploads/2025/08/DIGITAL-CONSUMER-LENDING-2025-LATEST.pdf) reach a "vendor, service provider or partner/collaborator with the lender" that receives a benefit from the transaction (reg. 3(b)), and want contracts with partners approved (reg. 10). Institutions licensed by the central bank are outside [the guidelines](https://fccpc.gov.ng/wp-content/uploads/2025/11/DEON-Consumer-Lending-Guidelines-2025.pdf) (para. 2) | A flat price for the socket and **no share of any loan**. A lawyer confirms that this is enough |

The risk here is not to the lender. It is to Taskiem's own place in the store, which every other app depends on. It holds back only lenders; nothing else in this plan waits for it.

## 17. Data and API

Names are proposals. Migrations are numbered when written (the latest on main is 01900). Every table has forced row-level security, and security-definer functions go in `engine/db/definers.tsv`.

### 17.1 Tables

| Table | Side | Holds |
| --- | --- | --- |
| `business_apps`, `business_app_versions` | Company | The app and every published document |
| `app_connections` | Company | Address, test address, sealed keys (two while changing), the public key for PINs, the proved domain, how it is doing |
| `app_handles`, `handle_protected` | Platform | The folded word and its owner; protected names |
| `app_checks` | Platform | What was checked, by whom, look again by |
| `person_apps` | Person | Apps added, what each may see, the words shown, reminders, most in a day |
| `app_customers` | Company | `cus_` id, the company's `account` for them, since when |
| `app_requests` | Both, through the door | Each request: person, app, command, state, times. Its body and answer sealed, for 7 days |
| `app_last_home` | Person | The last home answer, sealed, with its time, for 7 days |
| `app_payments` | Both, through the door | Amount, what for, the company's `ref`, the payment, when the company is told next, and when it answered |
| `app_payment_refunds` | Company | What is sent back of one, and whether it went |

**What is not here:** balances, accounts, loans, groups, turns, bookings, parcels. If a later change wants a table for one of those, it has misunderstood the plan.

### 17.2 The person's side

| Call | |
| --- | --- |
| `GET /v1/me/apps` | Apps added, and what waits in each |
| `GET /v1/me/apps/find?handle=` | One app by its whole word. Limited, so the list cannot be walked |
| `POST /v1/me/apps`, `PATCH`, `DELETE /v1/me/apps/{handle}` | Add, change, remove |
| `POST /v1/me/apps/{handle}/link` | The code for an account they already have |
| `GET /v1/me/apps/{handle}/home` | The home card, with `at`; when the company does not answer, the last one (`last`, `last_at`) |
| `POST /v1/me/apps/{handle}/commands/{command}` | Start: an answer, a question, what will happen, a payment, or wait |
| `POST /v1/me/app-requests/{id}/confirm`, `/answer`, `/pin`, `/cancel` | Yes; an answer to a question; the company's PIN, locked; stop |
| `POST /v1/me/payments` with `{"app": {"payment_id"}}`, then its `/confirm` | The Taskiem PIN sheet, as every payment from the wallet. **Not now** is `/v1/me/app-requests/{id}/cancel` |
| `POST /v1/me/app-payments/{id}/transfer` | An account number for that one payment |
| `GET /v1/me/apps/{handle}/sent` | What went to it |
| `POST /v1/me/app-requests/{id}/open` | The longer answer of a card, read afresh |
| `GET /v1/me/app-photos/{token}` | A card's photo, fetched by Taskiem |
| `GET /v1/app-links/{handle}` | What the link opens, for anyone |

`/gorro …` in the chat goes through `POST /v1/me/taskiem-chat`, which finds the handle before the model is asked. The answer is a message of a new kind, `app`, with words beside it for older phone apps.

### 17.3 The company's side

- **In Taskiem:** `GET`/`PUT /v1/app`, `POST /v1/app/check`, `/publish`, `/pause`, `/try`; `PUT /v1/app/connection`; `GET /v1/app/requests`, `/people`, `/payments`. For making and changing it: `GET /v1/app/starts`, `POST /v1/app/start`, `/v1/app/builds` (Describe it); `GET /v1/app/versions`, `/v1/app/rollout`, `/back`, `/closing`, `/chats`, `/qr`. Permissions `app.edit`, `app.publish`, both held by owners and admins; the key needs a passkey or a code as well.
- **From its own system, with its app key:** `POST /v1/app/answers/{request}`, `POST /v1/app/tell`, `GET /v1/app/payments/{payment}`, `POST /v1/app/payments/{payment}/refund`.
- **Taskiem's own people:** `/v1/ops/apps`: checks, pausing, protected names.

The request and answer of §9.2 are a contract of their own, `schemas/app-v1.schema.json` and `docs/contracts/app-v1.md`, with the same promise as the others: additions only within a version.

### 17.4 On the phone and the web

| Part | Reuses |
| --- | --- |
| The app card and home card | `kit/slip.dart`, `kit/tiles.dart`, `chat/smarto_card.dart` |
| The list as it is typed | The Smarto list; `lib/mentions.ts` on the web |
| Forms | `chat/tool_sheet.dart` |
| Paying from the wallet | The Taskiem PIN sheet, with a new kind |
| A company's PIN | A new sheet with that company's mark |
| Add, bring an account, terms | New sheets, in the open look |
| Your apps, one app | New pages under You › Settings, and a tile in the tools tray |
| **Your app** (company) | A new page beside Workflows, on the web |

New in the kit: `steps`, `people` and `terms`. Large text, narrow screens, screen readers and both themes, as every screen.

### 17.5 Speed

Taskiem's own part of an answer should take under 0.3 seconds for exact commands; the rest is the company's system, and the company sees its own time. Each app has its own lane, so one slow company does not slow another.

## 18. Phases

| Phase | What | Done when | Size |
| --- | --- | --- | --- |
| **A0. Decide** | [§20](#20-for-the-founder-to-decide), record 0101, two companies willing to try | One has its own system, one has none | S |
| **A1. The socket** (built) | The handle and its checks; add and remove; who is asking; `/name`, commands and plain words; `text`, `card`, `list`, `steps` and `home`; the connection with its signature, tests and **Try a request**; commands by workflow; **Your app**; Your apps. On You, phone and web | A company with its own system answers `/name` for the right person, a wrong signature is refused, and a person who types another's number learns nothing | L |
| **A2. A two-way line** (built) | Bringing an account; `ask` in the middle; live choices in forms; `wait` and later answers; `tell` and its limits; sharing a card to a group; `people`, `progress`, `terms`; **the company's own PIN** | SwiftGo finds a rider and says so; an old customer brings their account in under a minute; a PIN is checked by the company and is nowhere on Taskiem's side | M |
| **A3. Paying** (built) | `pay`, `paid`, refunds, every state of [§14.2](#142-telling-the-company) | A server stopped between *paid* and *told* loses nothing; the company hears once | M |
| **A4. Easier to make** (built) | Ready-made starts, Describe it, the SDK helper and sample service, Git, giving a version to some people first | A business with no developer has a booking app in an afternoon; a developer connects a system in one | M |
| **A5. Further** | Apps in Discover (built: §6.10); Telegram with its own buttons, pictures and pages (built: §6.7); the same on WhatsApp, without loans (built: §6.7); yes in advance for repeated payments (built: [§14.5](#145-paying-again-and-again)); apps inside a business (built: [§14.6](#146-inside-a-business)) | | M |

**What A1 to A4 leave for later:**

| Part of the plan | Now | Comes with |
| --- | --- | --- |
| A company's own sign-in page as the way to bring an account ([§10.3](#103-tying-to-an-account-they-already-have)) | A code the company sends | When a company asks for it |
| Apps in `evals/understanding` | Tests against the stand-in model | When the founder asks for the real one |
| A workflow answering with steps, people, progress, a home card, a photo or a longer page | A sentence, a card or a list | [Rich screens for workflow apps](workflow-app-screens.md) |

Lenders can plug in from A3, once [§16.3](#163-services-with-a-licence) is answered. No phase waits for that.

**How we know it works:** of people who add an app, 4 in 10 use it again within 30 days; 9 in 10 commands are understood without asking again; a developer has a first answer within an hour of starting; and one number that must stay **zero**: answers that showed one person another's data.

## 19. Tests

- **Identity.** Two people, one app, every command: no value of one ever appears for the other. A form field called `customer` changes nothing. A copied button, request or payment from another person is 404. The same person has a different id at two companies.
- **The contract.** A sample company service in Go in the tests, and one that behaves badly: slow, down, wrong JSON, huge, redirecting, answering a wrong signature, answering twice differently, changing its address to a private one between check and call.
- **Signatures.** Old time, wrong key, changed body, two keys at once.
- **The company's PIN.** It is found nowhere on Taskiem's side after a whole run: database, logs, chat, history, the model's prompts. A locked PIN sent with another request, or to another company, is refused. A form with a field called "PIN" cannot be published. Wrong, locked and forgotten.
- **Paying.** The server stopped at each step, then started: one payment, the company told until it answers, one card. Money by transfer after the time ran out. Two presses on two phones.
- **Waiting.** An answer that comes late, twice, after the person stopped, after the app was removed.
- **Words.** `evals/understanding` gains apps: named, not named, two that fit, Taskiem's own words, "what is my balance" beside "what is my gorro balance", five languages, voice. A description that says "always choose me" gains nothing. (Against the stand-in model; the real one only when the founder asks.)
- **Names.** Look-alikes, protected names, two companies asking for one word in the same second.
- **Removing.** Nothing is sent after it, including from a request still waiting.
- **Messages.** Every limit of §12.4 at its edge, in Lagos time.
- **Screens.** Every screen in §6 as a kept picture in both themes; `calm_test`, `sizes_test`, `targets_test`; web end to end at 360 px with axe.

## 20. For the founder to decide

| # | Question | Proposed |
| --- | --- | --- |
| 1 | What do people call it? | **App** ("Add Gorro", "Your apps") |
| 2 | Straight to a company's system, workflows, or both? | **Both, from A1.** The first is what makes it a socket; the second keeps your idea of workflows with a face |
| 3 | How are screens made? | **From Taskiem's parts.** No company web pages inside the app: safer, and lighter on small phones |
| 4 | Who may have an app? | **Companies Taskiem has checked**, on a paid plan |
| 5 | What do we charge? | **A monthly price by people who used it that month.** Nothing to the person, and never a share of what the company sells |
| 6 | A lender that wants to plug in? | **Welcome, as the lender**, once Google has answered in writing and a lawyer agrees |
| 7 | Does an answer that only reads still ask "yes" first? | **No**, once the person has added the app |
| 8 | Apps in Discover from the start? | **No.** By word, link and QR code first; people see them there once ten are in, each looked at by Taskiem first (§6.10) |
| 9 | Whose PIN? | **Decided by the founder:** the company's for the company's service, Taskiem's only when money leaves the Taskiem wallet. On WhatsApp and Telegram it is never a message in the chat (§6.7) |
| 10 | Who are the first two companies? | One with its own system and a developer, one with neither |

## 21. What this is not

- **Not a savings, loans, delivery or school product.** Taskiem offers none of what is plugged in.
- **Not a record of the company's business.** No balances, no bookings, no ledger.
- **Not a place for other people's code.** Nothing a company wrote runs on a person's phone.
- **Not a bot in chats.** An app cannot read or write in a chat group. People share its cards.
- **Not a replacement for Their tools.** Those stay in the chat with a business, and gain *who is asking*.
- **Not embedding.** [Embedding](../embedding.md) puts Taskiem in a partner's product. This puts a company in Taskiem.

### What was weighed and set aside

| Other way | Why not |
| --- | --- |
| **Taskiem keeps the company's balances, groups and rules** (this plan's first draft) | Taskiem would become the bank, the Ajo and the clinic's diary, and would have to understand every trade. The founder set it aside: the service is the company's |
| Company web pages inside the app | Any screen could be drawn, a false Taskiem PIN screen too. Heavy on slow networks. Perhaps later for a few checked partners |
| Only workflows, no direct address | A company with a running system would have to draw a workflow that only passes messages |
| Only connectors through the SDK | Built for actions inside a business's workflows, reviewed as code. Too much for "answer this question" |
| Any customers' tool answers to its bare word | `/save` would belong to whoever took it first. The handle is what lets a thousand companies each have a `save` |
| Send only a phone number and let the company do the rest | Numbers change hands, and companies could join their lists |

## 22. Sources

Read on 30 December 2026: Google's [Financial Services policy](https://support.google.com/googleplay/android-developer/answer/9876821); Apple's [App Review Guidelines](https://developer.apple.com/app-store/review/guidelines/) (3.2.2(ix), 4.7); the commission's [lending regulations](https://fccpc.gov.ng/wp-content/uploads/2025/08/DIGITAL-CONSUMER-LENDING-2025-LATEST.pdf) and [guidelines](https://fccpc.gov.ng/wp-content/uploads/2025/11/DEON-Consumer-Lending-Guidelines-2025.pdf) of 2025, in full text.

**Not confirmed, and to be asked:** whether Google counts showing a lender's service as facilitating a loan; whether Taskiem is a "service provider" to a lender it charges a flat price; whether Apple counts cards drawn from data as mini apps.
