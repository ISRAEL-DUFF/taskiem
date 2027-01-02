# 0102. Rich screens for workflow apps

Status: accepted 2 January 2027 (its first phase built; the rest follows [the plan](../spec/workflow-app-screens.md)).

## Context

A business app ([0101](0101-business-apps.md)) answers from the company's own system or from a workflow. A system can show eight kinds of screen and a workflow three, and a workflow's answer was not checked for words that ask for a secret, as a system's always was: a workflow could show a customer "Reply with your PIN", in an app, in the business's chat and on its WhatsApp number.

## Decision

1. **One check, at the one place every customer's answer is drawn** (`customerAnswer`). Words that ask for a PIN, a code, a password, a BVN or a card are not shown, and an account number beside banking words is shown by its last four. It is the check a company's own system meets (`bizapps.Words` and `ReadReply` read by the same rules), so the two doors cannot drift apart. Staff running the same tool see its answer as before.
2. **Words only, for answers that already exist.** No live workflow's answer is cut or refused for its length. Fixed words longer than a card shows, or that ask for a secret, are said before a new version is published, with what to shorten.
3. **A run that did something is never said to have failed.** The customer is told it is done and its details cannot be shown here. One that only reads says it cannot be shown.
4. **The business is told why**: which line, never the words, once a day for each version; in the app, also beside what was asked under **Activity**.
5. **Four screens more** (`steps`, `people`, `progress`, `home`), added beside the three. The limits are in one place, `engine/wd`, and the app's contract reads them there. Taskiem works out a percentage and which steps are done; a business gives facts and its own words.
6. **A value that does not fit is a plain card**, of the same title and facts, never a wrong screen and never a failed run. The business is told why, the customer is not.
7. **Where a screen is not drawn, the same plain card.** An app says that it draws them when it reads the answer, so an older phone never meets a kind it does not know. The staff chat and the business's own chat draw them since S4; WhatsApp and Telegram say them in words.
8. **A photo, a longer answer, and buttons that call, open a page or share**, on any kind. Only what is the business's own: a picture it keeps in Taskiem or on a website it proved, a page on such a website. The rest is left out and it is told why.
9. **Opening a longer answer runs the workflow again**, with the same values, so only a workflow that looks things up may have one. It is not kept in the chat.
10. **A number to call is written on the button.** A phone number a run meets is sealed as personal data, whoever's it is, and an answer never opens it.

## Consequences

- An answer that gives out a code in words that read as asking for one ("Give this passcode to the guard") is held too. "Your gate passcode is 4410" is not.
- A business that shows a customer its bank account in an answer shows its last four there. It is paid by its app's own payment step, an invoice or its account in Taskiem.

## Alternatives considered

- **The whole of `ReadReply` for every answer.** Rejected: a value of 41 letters or a ninth line, live today, would stop showing.
- **A check in each door.** Rejected: a fourth door would be forgotten.
