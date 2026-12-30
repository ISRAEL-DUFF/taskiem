---
id: settings/languages
title: Languages
area: settings
also_called: [language, change language, Pidgin, Naija, Hausa, Yoruba, Igbo, speak my language, abeg speak pidgin, Taskiem in Hausa, English only, go back to English, I answer in, wrong language, translation]
for: [owner, staff, person]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer, shift_manager, cashier]
who_can_change: [owner, admin, builder, operator, approver, auditor, viewer, shift_manager, cashier]
needs: []
on: [web, phone, chat]
sources: [api/languages.go, api/whatsapp_chat.go, api/you_chat.go, api/chat_actions.go, api/server.go, engine/lang/lang.go, engine/lang/messages/en.json, engine/lang/messages/pcm.json, engine/lang/intents/en.json, web/src/pages/Voice.tsx, web/src/pages/Settings.tsx, mobile/lib/voice/voice_settings.dart, mobile/lib/screens/you.dart, docs/languages.md]
verified: 5f690ee3e
---

# Languages

## What it is

Taskiem can answer you in English, Pidgin, Hausa, Yoruba or Igbo. This is for your chat with Taskiem: on WhatsApp, on Telegram, on Slack, and in **Taskiem's** own chat on the web and the phone.

Each person chooses their own. Your choice does not change what your boss, your staff or your customers read.

English is always on. The other languages may not be on yet for every business. The translations are first drafts: people who grew up with the language have not checked them all, so some words may be wrong.

The buttons, menus and pages of the web and the phone app are in English only. So are emails.

## When to use it

- You understand Pidgin, Hausa, Yoruba or Igbo better than English.
- Taskiem began to answer in a language you do not want.
- You are an owner or an admin and want Taskiem to answer everybody in one language until they choose their own.

## Words you will see

- **Naija**: the name Taskiem uses for Pidgin in a chat. On the settings page it is called **Pidgin**.
- **Languages here**: the languages that are on for your business.
- **Beta**: a language that native speakers have not finished checking.
- **I answer in**: the language Taskiem uses in your business with somebody who has not chosen one, and with your customers.

## Where to find it

- **Web:** in the menu, choose **Chat**, then **Taskiem**, and type `language`. For the whole business: open **Settings**, then **Secrets & settings**, press **Open voice**, then choose **Languages**.
- **Phone:** tap the **Chats** tab, then **Taskiem**, and type `language`. For the whole business: open the microphone's menu, **Settings**, then **Languages**. If your app has no microphone at the bottom, use the web.
- **Chat:** write `language` to Taskiem on WhatsApp, Telegram or Slack. Or type `account` and choose **Language**, which shows only when more than one language is on.

## Who can use it

- **Everybody** can choose their own language in their own chat. No permission is needed.
- **An owner and an admin** can turn languages on for the business and choose **I answer in**. Other people do not see **Languages** under **Voice**. If they open its address, they read "You do not have access to this."
- **A customer** who writes to your business gets the language they chose, or the one they write in if it is on. If neither, they get your business's.

## How to

### Choose your own language

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. Type `language` and the name, such as `language hausa`, and send it.

**On the phone**

1. Tap the **Chats** tab, then **Taskiem**.
2. Type `language` and the name, such as `language igbo`, and send it.

**In chat**

Type one of these to Taskiem:

- `language pidgin`
- `language hausa`
- `language yoruba`
- `language igbo`
- `language english`

**What happens next:** Taskiem answers in the new language that from now on it will write to you in it. If the language is a draft, it says so too. Nobody else is told.

The choice is for that one chat. The chat on the web and the phone app is one, your WhatsApp number is another, and Telegram is another. Choose in each one you use. In the same chat it goes with you to every business where the language is on.

**To undo it:** type `language english`. It always works, whatever language you are in.

### See which languages are on

**On the web**

1. In the menu, choose **Chat**, then **Taskiem**.
2. Type `language` and send it.

**On the phone**

1. Tap the **Chats** tab, then **Taskiem**.
2. Type `language` and send it.

**In chat**

Type `language`.

**What happens next:** Taskiem says which language it uses with you now, and lists the ones that are on, such as "Languages here: English, Naija, Hausa, Yorùbá, Igbo."

**To undo it:** nothing changes.

### Let Taskiem follow the language you write in

You do not have to choose. If you write in a language that is on, Taskiem can notice it and answer in it.

**On the web**

1. In **Taskiem's** chat, write in your language, such as `wetin fail today`.

**On the phone**

1. In **Taskiem's** chat, write in your language.

**In chat**

Write in your language.

**What happens next:** the answer begins with a line that says which language Taskiem will reply in, and how to change it. If you have ever chosen a language with the word `language`, Taskiem keeps your choice and does not follow what you write.

**To undo it:** type `language english`.

### Choose the language for the whole business

Only an owner or an admin can. The same choice is used for the messages your customers get about their orders, so think of them too.

**On the web**

1. In the menu, open **Settings**, then **Secrets & settings**. Under **Voice**, press **Open voice**.
2. Under **Hearing**, choose **Languages**.
3. Tick a language to turn it on. One that says **Always on** is on already and cannot be turned off.
4. Under **I answer in**, choose the language.

**On the phone**

1. Tap the microphone at the bottom of the screen to open its menu. Tap **Settings**, then **Languages**. If there is no microphone there, voice is not on for your business: use the web.
2. Under **I hear**, turn on the language, unless it says **Always on**.
3. Tap **I answer in** and choose the language.

**In chat**

You cannot do it in chat. The word `language` changes only your own.

**What happens next:** it is saved at once. People who have not chosen a language get this one. People who chose keep theirs. Nobody is told.

**To undo it:** choose **English** under **I answer in**. Messages already sent stay as they are.

## Every setting

### Your own language

- **What it does:** sets the language Taskiem writes to you in, in this chat.
- **Choices:** English, and any of Pidgin (Naija), Hausa, Yoruba and Igbo that are on.
- **Starts as:** the business's language, which is English unless it was changed.
- **When you change it:** from the next message. Old messages stay as they are.
- **Who can change it:** each person, for themselves.
- **Where:** in your chat with Taskiem, type `language` and the name.

### The languages that are on

- **What it does:** lets people in this business choose the language.
- **Choices:** on or off, for each of Pidgin, Yoruba, Hausa and Igbo.
- **Starts as:** English only, unless a language says **Always on**.
- **When you change it:** it works at once. If you turn a language off, the people who chose it get the business's language, and get theirs back if you turn it on again.
- **Who can change it:** an owner or an admin.
- **Where:** on the web, **Settings**, **Secrets & settings**, **Open voice**, **Languages**. On the phone, the microphone's menu, **Settings**, **Languages**.

### I answer in

- **What it does:** sets the language for people in the business who have not chosen, and for messages to your customers.
- **Choices:** English, or a language that is on.
- **Starts as:** English.
- **When you change it:** from the next message. Nobody is told.
- **Who can change it:** an owner or an admin.
- **Where:** on the web, **Settings**, **Secrets & settings**, **Open voice**, **Languages**. On the phone, the microphone's menu, **Settings**, **Languages**.

## Messages it sends

Only the answers in your own chat:

- "From now on I will write to you in" and the language, in that language.
- "(I will reply in" and the language, when Taskiem noticed what you write in.
- "This translation is a draft that native speakers have not checked yet. Send language english to go back to English."

## If something goes wrong

| What you see | What it means, and what to do |
| --- | --- |
| Taskiem answers in a language you do not read | Type `language english`. |
| "french is not available here. Languages here:" and a list | That language is not on, or Taskiem does not have it. Choose one from the list. |
| "I write to you in English. Languages here: English." | Only English is on for your business. Ask an owner or an admin to turn on yours. |
| "Sorry, I did not understand that. Send help to see what I can do." after you wrote in your language | Taskiem did not know those words. Type `help` and choose from the list, or type the English word. |
| You chose Hausa on WhatsApp, but the app still answers in English | Each chat has its own choice. Type `language hausa` in **Taskiem's** chat in the app too. |
| It stopped answering in your language after you changed to another business | That language is not on in that business. Ask its owner. |
| Some words are still in English | A few messages have no translation, and names of products, workflows and people stay as they were written. |
| "You do not have access to this." on **Languages** | Only an owner or an admin can change the business's languages. Your own is in the chat. |
| **Languages** is not on the **Voice** page | Your role cannot change it. Ask an owner. |

## What it does not do

- It does not change the menus, buttons and pages of the web or the app.
- It does not translate emails, your products, your page, or what people write to each other.
- It has only these five. French, Fulfulde, Tiv and others are not there.
- It does not translate what a customer wrote to you.

## Questions people ask

**Abeg, how I go make am speak Pidgin?** Type `language pidgin` give Taskiem. If e no dey for your business, tell the owner make e turn am on.

**Can I still use the English words, such as `orders`?** Yes. The English words always work, in every language.

**If I choose Yoruba, will my customers get Yoruba?** No. Your choice is only for you. An owner or an admin sets the customers' language.

**Can I speak instead of typing?** Speaking has its own page, and may not be on yet for every business.

**Is the translation right?** Mostly you will understand it, but it is a draft. For money, check the amount and the name before you agree. Type `language english` if a message is not clear.

## Related

- Words that work (`chat/words-that-work`): every word you can type to Taskiem.
- What customers are told (`orders/what-customers-are-told`): the messages your customers get.
- Languages for your voice (`voice/voice-languages`): the languages Taskiem hears when you speak.
- Link your WhatsApp (`settings/link-whatsapp`): writing to Taskiem from WhatsApp.
- Switching between businesses (`settings/switching`): changing which business you talk to.
