---
id: voice/voice-languages
title: Voice languages
area: voice
also_called: [language, speak Pidgin, speak Yoruba, speak Hausa, speak Igbo, Yorùbá, Naija, local language, what languages can I speak, I answer in, I hear, Beta, Ready, Always on, change language of voice, "Beta: more waits for you to check", "Beta: a sale is recorded at once, as in English"]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web, phone]
sources: [web/src/pages/Voice.tsx, mobile/lib/voice/voice_settings.dart, api/languages.go, api/server.go, api/voice_tongues.go, api/voice_commands.go, engine/understanding/tongues/tongues.go, engine/access/access.go, engine/lang/messages/en.json]
verified: bdc756d52
---

# Voice languages

## What it is

You can speak to Taskiem in English, Pidgin, Yoruba, Hausa or Igbo, where the language is on. The **Languages** page shows which ones your business has, and lets an owner or an admin choose the language Taskiem answers in.

English is ready. The other four are marked as beta: people who grew up with the language have not checked all of Taskiem's words yet, so some may be wrong.

## When to use it

- Your staff speak Hausa or Yoruba all day and want to tell Taskiem a sale that way.
- What you say in Igbo always waits for you, and you want to know why.
- You want Taskiem to answer everybody in Pidgin.

## Words you will see

- **I hear**: on the phone, the list of languages.
- **Ready**: the language has been checked.
- **Beta: more waits for you to check**: the language is still being learnt. In Yoruba, Hausa and Igbo, Taskiem always asks you before it records.
- **Beta: a sale is recorded at once, as in English**: this is Pidgin. It is still being learnt too, but a clear sale goes into your books without asking.
- **Always on**: the language cannot be turned off here.
- **I answer in**: the language Taskiem answers in when a person has not chosen one.

## Where to find it

- **Web:** press the small tray beside **Say it**, then **Voice settings**. Under **Hearing**, press **Languages**.
- **Phone:** tap the round microphone in the bottom bar, then **Settings**, then **Languages**.
- **Chat:** this page is not in chat. A person's own language is: type `language` to Taskiem.

## Who can use it

**Everybody who has the microphone** can speak in a language that is on. Nobody has to choose a language before speaking.

**Only an owner and an admin** can open **Languages**. A role you made yourself can too, if it may manage secrets (being able to manage members, which opens the other voice settings, is not enough). Other staff do not see it in **Voice settings**. If they open its address they read "You do not have access to this. An owner can give it to you, under Team."

Voice may not be on yet for every business, and neither may the languages besides English. When voice is off there is no microphone.

## How to

### Say a sale in your language

**On the web**

1. Press **Say it**, speak in your language, and press **Done**.
2. For Yoruba, Hausa or Igbo, open the question under **Voice** and read what Taskiem took it as.
3. Press **Yes** if it is right.

**On the phone**

1. Hold the round microphone, speak, and let go.
2. Tap the microphone to open its menu, then tap **To sort** (what still waits for you), and open the question.
3. Tap **Yes** if it is right.

**In chat**

Send a voice note to Taskiem on WhatsApp or Telegram, and answer its question there.

These were tried. The amounts and the product came out right:

| Language | Said | What came of it |
| --- | --- | --- |
| Pidgin | "I don sell 2 jollof rice 7k" | Recorded at once |
| Pidgin | "Chidi Okafor dey owe me 2k for tray" | Recorded at once |
| Pidgin | "abeg how much we sell today" | Answered |
| Yoruba | "Mo ta jollof rice méjì, ẹgbẹ̀rún méje, cash" | Waited for **Yes** |
| Hausa | "Na sayar da jollof rice biyu, dubu bakwai, cash" | Waited for **Yes** |
| Igbo | "E rere m jollof rice abụọ puku asaa, cash" | Waited for **Yes** |
| Hausa | "Nawa nake bin Chidi Okafor?" | Answered with what he owes |

**What happens next:** what you say in Yoruba, Hausa or Igbo to be recorded always waits for **Yes**, even when **Record at once** is on. You see "Read from Hausa, which I am still learning: check it is right" and "I took that as “sold 2 rice for ₦7,000 cash”". It may add "I don't know the word “jollof”" and still have the right product: look at the amount and the item it shows. Nothing is recorded until **Yes**.

**To undo it:** before **Yes**, do not press it: choose **Change what I heard** or say it again. After **Yes**, press **Undo** for the sale.

### Turn a language on or off

**On the web**

1. Open **Voice settings**, then **Languages**.
2. Press the switch beside the language. A language that says **Always on** has none.

**On the phone**

1. Open **Languages** from the microphone's **Settings**.
2. Under **I hear**, tap the switch beside the language.

**In chat**

You cannot do this in chat.

**What happens next:** it is saved at once, for the whole business. The same switch decides which languages people may choose in their chat with Taskiem. Nobody is told.

**To undo it:** press the switch again. If you turn off the language under **I answer in**, that goes back to English and you must choose it again.

### Choose the language Taskiem answers in

**On the web**

1. Open **Voice settings**, then **Languages**.
2. Under **Answers**, in **I answer in**, choose the language. The page says "Saved".

**On the phone**

1. Open **Languages** from the microphone's **Settings**.
2. Tap **I answer in** and choose.

**In chat**

You cannot choose for the business in chat. Type `language pidgin` to choose for yourself, in that chat.

**What happens next:** Taskiem answers in it from the next thing said, on the web, the phone and in chat. With Pidgin, a sale was answered "E don record S-JMBWZ8: 1 plate Jollof rice, ₦3,500 for cash." Messages to your customers about their orders follow it too, unless they chose another language. The buttons and pages stay in English.

**To undo it:** choose **English**.

## Every setting

### Pidgin

- **What it does:** lets people speak and be answered in Pidgin.
- **Choices:** on or off, or **Always on**.
- **Starts as:** off, unless it says **Always on**.
- **When you change it:** at once, for the whole business.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Voice settings**, **Languages**; phone, **Languages**, **I hear**.

### Yoruba

On the phone it is written **Yorùbá**.

- **What it does:** lets people speak and be answered in Yoruba.
- **Choices:** on or off, or **Always on**.
- **Starts as:** off, unless it says **Always on**.
- **When you change it:** at once, for the whole business. What is said in it waits for **Yes**.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Voice settings**, **Languages**; phone, **Languages**, **I hear**.

### Hausa

- **What it does:** lets people speak and be answered in Hausa.
- **Choices:** on or off, or **Always on**.
- **Starts as:** off, unless it says **Always on**.
- **When you change it:** at once, for the whole business. What is said in it waits for **Yes**.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Voice settings**, **Languages**; phone, **Languages**, **I hear**.

### Igbo

- **What it does:** lets people speak and be answered in Igbo.
- **Choices:** on or off, or **Always on**.
- **Starts as:** off, unless it says **Always on**.
- **When you change it:** at once, for the whole business. What is said in it waits for **Yes**.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Voice settings**, **Languages**; phone, **Languages**, **I hear**.

### I answer in

- **What it does:** sets the language Taskiem answers in for people who have not chosen their own, and for your customers.
- **Choices:** English, or any language that is on.
- **Starts as:** English.
- **When you change it:** from the next answer. People who chose a language keep it.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Languages**, **Answers**; phone, **Languages**, **And**.

## Messages it sends

Changing a language sends no message to anybody. Answers and order messages that go out afterwards are in the new language.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "Read from Yoruba, which I am still learning: check it is right" | It was said in a beta language | Check the item and the amount, then press **Yes** |
| "I did not get all of that in Hausa. Say it another way, or in English" | Some words are not known | Say it more simply, or in English |
| "I don't know the word …" | One word was not known | If the item and the amount are right, press **Yes**. If not, use **Change what I heard** |
| Taskiem does not understand my language at all | It may be off for the business | Ask an owner or an admin to look at **Languages** |
| "You do not have access to this. An owner can give it to you, under Team." | Only an owner and an admin have **Languages** | Ask one of them. For your own language, type `language` in chat |
| No switch beside a language | It is **Always on** | Nothing to do |
| "default_language must be English or a language that is on" | The language chosen for **I answer in** was turned off meanwhile | Open the page again, turn the language on, then choose it |
| Answers come in a language I do not want | Your business answers in it | Type `language english` to Taskiem in that chat |

## What it does not do

- It does not turn English off.
- It does not record anything said in Yoruba, Hausa or Igbo without **Yes**.
- It does not put the buttons, the menus or the pages in another language.
- It has no other language to turn on, such as French.
- This manual cannot say how well your own voice or accent will be heard. Try a small sale first.

## Questions people ask

**Must I choose my language before I speak?**
No. Speak. Taskiem notices the language by itself, if it is on.

**Can I mix English and Yoruba?**
"Mo ta jollof rice méjì, ẹgbẹ̀rún méje, cash" has both, and it was understood. If Taskiem does not get all of it, it asks you.

**Why does my Hausa sale wait when English does not?**
Hausa is in beta. Taskiem shows you what it took it as, so that a mistake does not go into your books.

**Is this the same as `language` in chat?**
That one is your own choice, for one chat. This page is for the whole business.

## Related

- Languages (`settings/languages`): choose your own language in chat.
- Voice settings (`voice/voice-settings`): **Record at once**, and the rest.
- What you can say (`voice/what-you-can-say`): more sentences in English and Pidgin.
- Talk to Taskiem (`voice/talk-to-taskiem`): the microphone, step by step.
