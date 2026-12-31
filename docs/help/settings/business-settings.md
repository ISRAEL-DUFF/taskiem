---
id: settings/business-settings
title: Settings for the whole business
area: settings
also_called: [business settings, settings page, Secrets and settings, for everyone here, chat tools switch, name a business to message it, show the technical parts, advanced, read handwriting with AI, where is the setting for]
for: [owner, staff]
who_can_see: [owner, admin, shift_manager, builder, operator, cashier, approver, auditor, viewer]
who_can_change: [owner, admin]
needs: []
on: [web, phone]
sources: [web/src/pages/Settings.tsx, web/src/pages/AIPhotoReading.tsx, web/src/App.tsx, web/src/lib/navGroups.ts, web/src/environments.tsx, web/src/pages/Editor.tsx, api/chat_tools.go, api/advanced.go, api/photo_ai.go, api/server.go, engine/access/access.go, engine/db/migrations/00402_chat_tools.sql, engine/db/migrations/01830_ai_photo_reading_on.sql, mobile/lib/screens/settings_more.dart, mobile/lib/screens/signed_in.dart, mobile/lib/chat/chats.dart]
verified: 5f690ee3e
---

# Settings for the whole business

## What it is

Some settings change Taskiem for everybody in the business, not only for you. This page explains three of them: **Chat tools**, **Show the technical parts** and **Read handwriting with AI**.

It is also a map. The Settings pages hold many other things, and the tables under "Where to find it" say which page of this manual explains each one.

## When to use it

- You want a message that names a linked business to go straight to them.
- You want the cards, tools and briefing in your chat with Taskiem.
- Your screens for building workflows show too much, or too little.
- You do not want photos of handwriting sent to Taskiem's AI.
- You are looking for a setting and do not know where it is.

## Words you will see

- **Secrets & settings**: the web page that holds most settings of the business.
- **For everyone here**: the part of Settings on the phone that changes things for the whole business.
- **Chat tools**: a switch that adds tools, cards and tagging to chats.
- **Advanced**: the switch for the technical parts used to build workflows.
- **Workflow**: a job Taskiem does by itself, step by step.
- **Secret**: a password or key that a workflow uses. Once saved, nobody can read it again here.

## Where to find it

- **Web:** in the menu, open **Settings**, then **Secrets & settings**. On a wide screen, Settings then has a menu of its own beside the page, in groups: **Your business**, **Customers**, **Every day** and **Technical**.
- **Phone:** tap the **Chats** tab, then the three dots at the top, then **Settings**. Go down to **For everyone here**.
- **Chat:** you cannot change these in chat.

**On the web, what is on Secrets & settings, from the top:**

| Heading | What it is for | Explained in |
| --- | --- | --- |
| The list at the top right | Choosing between your real work (prod) and other sets, such as one for tests | Environments (`building/environments`) |
| **Advanced** | Showing the technical parts | This page |
| **Chat tools** | Tools and tagging in chats | This page |
| **Reading photos** | Handwriting read with AI | This page |
| **Security** | Making owners and admins sign in with a passkey | Passkeys and codes (`settings/passkeys-and-codes`) |
| **Schools** | Turning Schools on or off | What your business uses (`settings/what-your-business-uses`) |
| **Environments** | Keeping tests apart from real work | Environments (`building/environments`) |
| **Secrets**, and **Settings your workflows read** | Values your workflows use | Secrets and variables (`building/secrets-and-variables`) |
| **Allowed hosts** | Where workflows may send things | Workflow settings (`building/workflow-settings`) |
| **Git** | Keeping workflows in a store for program files | Git (`building/git`) |
| **People you message** | People outside who take your updates | People you message (`chat/people-you-message`) |
| **WhatsApp number** | Your business's own WhatsApp number | Your own WhatsApp number (`settings/whatsapp-number`) |
| **USSD channels** | A short code customers dial | USSD (`building/ussd`) |
| **Four-eyes**, **AI steps**, **Retention** | Rules for workflows | Two-person rules (`building/two-person-rules`) |
| **Erase a person's details** | Taking one person out for good. Only an owner sees it | When a customer asks you to erase their details (`settings/privacy-of-customers`) |
| **Plan limits** | How much you may use | Plans and limits (`settings/plans-and-limits`) |

**On the web, the other pages of Settings.** Some are not in the main menu at the side. On a wide screen, find those in the second menu, which Settings opens beside the page. On a small screen, they are in a list at the top of **Secrets & settings**. The table says which.

| Menu | Explained in |
| --- | --- |
| **What your business uses** | What your business uses (`settings/what-your-business-uses`) |
| **Payments** | Receive money (`money/receive-money`) and Withdraw (`money/withdraw`) |
| **Notifications** | Notifications (`settings/notifications`). They are your own, not the business's. |
| **Linked businesses**, then the tab **Your business in Explore** | Business profile (`settings/business-profile`): name, logo, address and photos |
| **Billing** | Your plan and paying for Taskiem (`settings/billing`) |
| **Linked businesses** | Linking with a business (`linked/linking-with-a-business`) |
| **Encryption keys** | Encryption keys (`settings/encryption-keys`) |
| **Audit log** | Audit log (`team/audit-log`) |
| **Reports** | Reports (`building/reports`) |
| **Saved accounts** | Saved things (`paying/saved-things`). Not in the main menu |
| **Voice** | Voice settings (`voice/voice-settings`). Not in the main menu |
| **Customer chats** | Customer chats (`orders/customer-chats`). Not in the main menu |
| **Discover** | Discover (`shop/discover`). Not in the main menu |
| **Taskiem support** | People at Taskiem who ask to look inside your business to help you. Only an owner sees it. Not in the main menu |

**On the phone, what Settings holds:**

| Heading | Whose it is | Explained in |
| --- | --- | --- |
| Your name and email, and **Your businesses** | Yours | Your account (`settings/your-account`), Switching (`settings/switching`) |
| **This phone** | Yours | App lock and your phones (`settings/app-lock-and-phones`), Notifications (`settings/notifications`) |
| **Signing in** | Yours | Your account, and Passkeys and codes (`settings/passkeys-and-codes`) |
| **Chats you work from** | Yours | Linking WhatsApp (`settings/link-whatsapp`), Telegram (`settings/link-telegram`) and Slack (`settings/link-slack`) |
| **Saved** | The business's, and your own | Saved things (`paying/saved-things`) |
| **Customers** | The business's | Customer chats (`orders/customer-chats`), Discover (`shop/discover`), Ratings (`shop/ratings`) |
| **For everyone here** | The business's | This page |

## Who can use it

| | Who can change it |
| --- | --- |
| **Chat tools** | An owner or an admin |
| **Show the technical parts** | An owner or an admin, on the web |
| **Read handwriting with AI** | An owner only |

**Everybody else** sees the last one as it stands, with "Only an owner can change this". On the phone they also see if **Chat tools** is **On** or **Off**, under "Set by those who manage the business." On the web the boxes **Advanced** and **Chat tools** are not shown to them.

A cashier and a shift manager do not have **Secrets & settings** in their menu on the web. Other headings on that page show only to people whose role may use them.

Reading photos with AI may not be on yet for every business. Where it is not, the switch is not there.

## How to

### Turn Chat tools on or off

**On the web**

1. In the menu, open **Settings**, then **Secrets & settings**.
2. Under **Chat tools**, tick **Name a business to message it**, or take the tick off.

**On the phone**

1. Tap the **Chats** tab, then the three dots at the top, then **Settings**.
2. Under **For everyone here**, turn the switch beside **Chat tools** on or off.

**What happens next:** you read "Saved". It changes for everybody in the business. When it is on, a message in your chat with Taskiem that starts with a linked business's name goes to that business. For example, `@Rivers Foods Ltd the rice is ready` goes to them, not to Taskiem. **Tell your staff first**, because a message that is sent this way is read by the other business. Write `@Taskiem` to be sure Taskiem gets it.

**To undo it:** change the switch back. Messages already sent stay sent.

### Show or hide the technical parts

**On the web**

1. In the menu, open **Settings**, then **Secrets & settings**.
2. Under **Advanced**, tick **Show the technical parts**, or take the tick off.

**On the phone**

This is not on the phone. Change it on the web. It changes nothing in the app.

**What happens next:** you read "Saved". Off hides **Environments**, **Allowed hosts** and **Git** on this page, and the **Code** and **JSON** tabs of a workflow. Everybody in the business sees the same. Your workflows go on working as before.

**To undo it:** change the tick back.

### Turn reading handwriting with AI on or off

**On the web**

1. In the menu, open **Settings**, then **Secrets & settings**.
2. Under **Reading photos**, tick **Read handwriting with AI**, or take the tick off.

**On the phone**

1. Tap the **Chats** tab, then the three dots at the top, then **Settings**.
2. Under **For everyone here**, turn the switch beside **Read handwriting with AI** on or off.

**What happens next:** you read "Saved". When it is off, a photo the phone or browser cannot read by itself is not sent to the AI. The person types the details instead.

**To undo it:** change the switch back.

## Every setting

### Chat tools

- **What it does:** lets a message that names a linked business go straight to them, on WhatsApp, Telegram, Slack and in your chat with Taskiem. It also turns on the tools button, the cards that need you and the morning briefing.
- **Choices:** on or off. The switch is called **Name a business to message it**.
- **Starts as:** off for a new business. A delivery business starts with it on.
- **When you change it:** it works at once, for the whole business.
- **Who can change it:** an owner or an admin.
- **Where:** web: Settings, Secrets & settings, Chat tools. Phone: Settings, For everyone here.

### Show the technical parts

- **What it does:** shows or hides what a person who builds workflows by hand needs: formulas, code, the test environment and connectors of your own.
- **Choices:** on or off.
- **Starts as:** on, where plans and paying for Taskiem are on. Off everywhere else.
- **When you change it:** only screens change. Nothing is deleted.
- **Who can change it:** an owner or an admin.
- **Where:** web only: Settings, Secrets & settings, Advanced.

### Read handwriting with AI

- **What it does:** lets Taskiem send a photo of account details to its AI when the phone or browser cannot read it. The photo is not kept, and the words go back only to the person who asked.
- **Choices:** on or off.
- **Starts as:** on.
- **When you change it:** it works for the next photo. Each photo read this way uses some of the month's AI in your plan.
- **Who can change it:** an owner only.
- **Where:** web: Settings, Secrets & settings, Reading photos. Phone: Settings, For everyone here.

## Messages it sends

None. Nobody is told when one of these is changed. The change is written in the **Audit log**.

## If something goes wrong

| What you read or see | What it means | What to do |
| --- | --- | --- |
| "Only an owner can change this" | You are not an owner. | Ask an owner. |
| "Only an owner says whether photos may be read with AI." | The same. | Ask an owner. |
| "Set by those who manage the business." | Your role may not change these. | Ask an owner or an admin. |
| "This month's AI budget is used up: type the details in." | The setting is on, but this month's AI is finished. | Type the details. It works again next month. |
| "You’re offline. Try again when you’re back online." | The phone has no internet. | Try again when you have it. |
| The switch goes back by itself | The change was not saved. | Read the message, and try again. |

**I can't see Secrets & settings.** It is under **Settings**, near the bottom of the menu. Press **Settings** to open the group. A cashier and a shift manager do not have it.

**I can't see Read handwriting with AI.** It is not on yet for your business.

**There is no Code tab on my workflow.** **Show the technical parts** is off. An owner or an admin turns it on.

**A message I meant for Taskiem went to another business.** **Chat tools** is on, and the message began with their name. Write to them to explain. Next time start with `@Taskiem`.

## What it does not do

- It does not change these for one person only.
- It does not hold your own settings, such as your PIN and your notifications. Those are yours in every business.
- It does not turn parts of Taskiem on or off. That is **What your business uses**.

## Questions people ask

**If I change a setting on my phone, does it change for my staff?** Only what is under **For everyone here**, **Customers**, and the business's **Saved things**. The rest is yours alone.

**Do I need the technical parts?** Not if nobody in your business builds workflows by hand. Turning them off makes the screens simpler.

**Is a photo of an account number kept?** No. Taskiem says that a photo sent to its AI is not kept.

**Where do I change my business's name and logo?** In Business profile (`settings/business-profile`).

**In a school, are there other settings?** Yes. An owner opens **Schools**, then **Settings**, on the web.

**Can I change these on WhatsApp?** No. Use the web or the phone app.

## Related

- What your business uses (`settings/what-your-business-uses`): turning parts on and off.
- Tools (`chat/tools`): what Chat tools adds to your chats.
- Writing and sending (`chat/writing-and-sending`): tagging with `@`.
- Reading photos (`settings/reading-photos`): what the phone and the AI can read.
- Business profile (`settings/business-profile`): your name, logo and address.
