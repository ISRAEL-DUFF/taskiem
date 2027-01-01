# 0101 — Business apps: Taskiem is the socket, the service is the company's

Date: 2026-12-30 · Status: **Accepted** 2026-12-30 (phase A1) · Plan: [Business apps](../spec/business-apps.md) · Contract: [app/v1](../contracts/app-v1.md) · Builds on: [0068](0068-taskiem-for-everyone.md), [0073](0073-made-tools.md)

## Context

The founder: a business should have "a namespace in the chat", so that a person who types `/gorro` in their own Taskiem chat uses Gorro there. And the rule it is built on: "We are not the one offering all those services, it's the company, so we don't have to keep track of any of those. … Taskiem works like a plugin system that they hook their services to. Gorro balance comes from Gorro's own system, not ours."

## Decision

1. **Taskiem carries the question and draws the answer.** The company's system answers each request. Taskiem keeps no balance, order or loan of a company's, adds nothing up and decides nothing. Requests and answers are kept sealed for 7 days, so faults can be found, then forgotten.
2. **Two ways to answer, from the start:** the company's own system over one signed https address, or a workflow of the business that is a tool for customers.
3. **Who is asking comes from the session, never from what was typed.** Each person has an id of their own at each company, so two companies cannot compare lists. A form has no field for who is asking, and a workflow that looks people up by something they type cannot answer a command. Name, phone, email and wallet account go only when the company asked and the person agreed.
4. **What only shows something is answered at once. Anything else is shown first and done after one yes**, sent once under one request number.
5. **Companies send facts and Taskiem draws them:** `text`, `card`, `list`, `steps` and `home`. No company code or drawing runs in the app. Words that ask for a PIN, a code or a card are refused, and an account number beside banking words is hidden.
6. **A word has one owner**, compared after look-alikes are folded together. Well-known names and words that promise or frighten are held back.
7. **A person at Taskiem checks the company** before the first version, a new name, word or web address, or something new it asks to see. Everything else is live at once, after every command, a wrong signature and a repeated request have been tried on the company's system.
8. **Nothing an app answered goes to the model.** The model may choose one of the person's own apps from their words. An app they have not added is never asked by name alone, and one they did not name is offered, not run.
9. **A PIN a company asks for is that company's**, not Taskiem's (phase A2). The Taskiem PIN is asked only when money leaves the Taskiem wallet (phase A3).
10. **For businesses on a paid plan**, priced by the month and never as a share of what the company sells. Making and trying an app is free.

## Consequences

- Tables of migration 02511. What a person has (`person_apps`…) is behind the person's wall and what a company has behind the business's; `taskiem_app_enter` is the one door between them.
- A run a workflow command starts is the customer's by their id at that company, never Taskiem's own id of them. A workflow that changes things and stops on the way is never offered again by a button: some of it may have been done.
- A company whose system does not answer 5 times running is asked once a minute until it answers. People are told it is down, and its owners are told once.
- When a company's paid plan ends, its live app goes on answering, so its customers are not cut off; it cannot publish until it pays again. This is the founder's to change.
- A payment in an app (phase A3) goes from the person's wallet, or a bank transfer, to the company's own wallet and nowhere else. That it was paid and that the company was told are kept apart: the company is told under one number until it answers, for a day, and a server that stops in between loses nothing.
- An app can be stopped by Taskiem at once, from the operator console or from a report.

## Alternatives considered

- **Taskiem keeps the balances and does the sums.** Rejected by the founder: the service is the company's.
- **Mini-apps: the company's own web pages inside Taskiem.** Rejected: a page can look like Taskiem's own, ask for a PIN and differ on every phone. Facts drawn by Taskiem cannot.
- **Workflows only.** Rejected: a company with a working system should connect it, not rebuild it here.
- **Tell the company the person's phone and let it look them up by default.** Rejected: the person agrees first, and most apps need only an id.
