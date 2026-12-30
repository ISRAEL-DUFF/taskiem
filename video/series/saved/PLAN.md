# Saved objects: special series, filming plan (draft for the founder)

Checked against the code on the branch **after merging main (d795e4c4)**: Go `engine/saved`, `api/saved*.go`; phone `mobile/lib/chat/saved_*.dart`.
The write-up is right on the points that matter on current main (a group with two parts that fit is always asked, never the
main one in silence; Taskiem no longer offers to make a part main). Airtime and data by @name **work** (corrected after the founder's note; I misread the fallback line). The code
(`api/airtime_chat.go`) buys them as a bill purchase when the business's payments account sells airtime; the line
"Airtime and data aren't available on Taskiem yet: nothing was bought" appears only when no connected account does. They are
filmed in full in the pay episode (airtime 1k for @mum, data, the prepared card, confirm, receipt).

Also in the code and not in the write-up: 30 bank name checks a minute per business; group labels up to 20 characters;
`send P-XXXXXX to @place` works like `deliver`; the reminder trigger words (due, birthday, expires, ends, renew, anniversary).

## What can be filmed, and how

| Part | Where it lives | Filming |
| --- | --- | --- |
| Lists (You and business), kinds filter, empty state | phone | real screens |
| Save something: bank account, person, place, text, provider account, photo or document | phone sheets | real screens |
| Bank name check (three states), reveal with passkey, change, remove | phone | real screens |
| Make a kind (starters, field types, required / sensitive / never share) | phone | real screens (starters come from the server list) |
| Import from a file (CSV), business only | phone | real screens |
| Groups (Smartos): group offer, Smarto sheet, make main, rename label, ungroup, name back | phone | real screens |
| Saved button on forms, @ picker in the composer, Save "@name"…, Save as…, photo to account | phone | real screens |
| Shared card, Save this; Runs that read it; Add to saved after a payment | phone | real screens |
| `save mum: GTBank 0123456789` and its Save / Keep it to myself / Cancel card | server writes the reply, phone shows a bubble with buttons | Taskiem chat with the server's own wording |
| `@mum`, `mum?`, which @mum, which account, remind me, my reminders, invoice @x, deliver to @x, share @x with | same | same |

## Episodes (one hero who also runs a small business)

0. Overview: one day of never typing it twice (built from the others).
1. The problem and the idea: the same account number, address, gate code typed again and again; save once, say `@name`.
2. Save your first thing, in words: `save mum: GTBank 0123456789`; the card; Save; "Saved as @mum"; the missing-bank question.
3. Save it from the app: You › Settings › Saved things › Save something; the six kinds; names and titles; edit and remove.
4. Save without typing: Save as… on a message, a photo of account details, Read it with AI, the @ picker's Save "@name"…, offers after a payment or order.
5. Call it up: `@mum`, `mum?`, `what is @mum's phone`, `where is @warehouse`; yours first, then the business's, "Which @mum?".
6. Use it to pay and invoice: pay card (PIN or passkey), airtime and data for @mum, bills for @home-meter, invoice @acme, deliver to @warehouse. 
7. Use it on forms: the Saved button on invoices, orders, bills, riders, staff, students, bookings.
8. Keep it safe: encrypted accounts, ••6789, Show the number with a passkey, who can see and change what, bank name check states.
9. One name, many parts: groups (Smartos), main part, "Which account for @ade?", rename label, ungroup, name back.
10. Your own kinds: Car, Generator, Pet, Medical card; field types; sensitive, never share; reminders from a date.
11. For the business: shared with the team, saved.manage, import a CSV, Runs that read it, share a card with a linked business or customer.
12. Recap: the rules in one minute (yours or the business's, checked, protected, nothing moves money on words alone).

Each chapter episode: recap, bridge line and Next card as in the other series; 9:16 and 16:9; English plus a Pidgin draft.

## Decided by the founder
- Paying by @name is fully working: film the whole payment (prepared card, then PIN or passkey, then receipt).
- Film on the branch updated with main (merged, d795e4c4).
- One character only: a person who also runs a small business (own saved things on You, the business's on Settings).
