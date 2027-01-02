# The app's own look, away from the chat

Settled with the founder, 12 November 2026: the pages away from the chat
(Today, Money, Orders, Team, invoices, stock and the rest) **stop mirroring
the web**. On a phone the web's layout (a paragraph under the title, full
width buttons, cards of long wrapped lines) is hard for a business to read.
The chat still matches the web chat (mobile-app.md §9); these pages do the
same jobs, with the same server calls, in a phone's layout.

## The open look (23 December 2026)

Chosen by the founder, who found the calm look tidy but not beautiful, from
drawings of five screens. A first version set everything on white cards and
was turned down: the app had cards before and left them. **No cards**, on
any page, is the first rule here.

It is on for **Today, the Wallet, Orders, a shop, and the
business's Chats**, and since 24 December 2026 the pages behind the Wallet
and Orders: **one order, Transactions, one transaction, and Money** (You's
Transactions with them: they are the same pages); later the same day **Add
money, Send (the form, Confirm, Sent), buying airtime, data, electricity and
TV, Bills to pay, Withdraw (its confirming, the withdrawal account,
automatic transfers) and the PIN's sheet** (on You too: they are the same
pages, and so its own withdrawal's Confirm); then **one bill, the ways to pay
it, the transfer sheet** (a customer's too, paying an invoice), **Paid outside
Taskiem and Query this bill**; then **the You side** (24 December 2026):
its Chats, Wallet (before it is opened too) and Daily limit, Orders and one
order, Discover with a category, its Filters and its area, a product, a
service, a business's page, and Settings; then **money owed and sales**
(24 December 2026): Invoices, one invoice and its sheets (query, amend,
void, a payment they say they made), a new invoice, Invoice settings, To
match, Debtors with a customer's sheet, Someone paid and a new debt, a
chat's Sales and Purchases, one sale, the statement, a receipt, a credit note
and a recorded sale; then **products, stock, bookings and suppliers**
(24 December 2026): Products and one product with all its sheets, price
lists, services, Other pages and their items, Stock and one item, counting
the shelf, Sell, scanning, To make today, Things we have, Bookings, one
booking, the hours and days off, Supplies, an order to a supplier, Suppliers
and what you buy from them; then the school, Payroll, Team and Tasks; then
**Settings and Voice** (24 December 2026): a business's Settings and what it
opens (Notifications, App lock, WhatsApp, Telegram and Slack, Passkeys, Your
phones, the PIN, the fingerprint, Change number, a way to sign in, Customer
chats, Order notifications, Discover, Ratings), Voice's settings, the Voice
list, a voice note, the notes, the listening sheets and typing by voice; then
**Saved things** (24 December 2026) on both sides with every sheet, a
business's own kinds, Smartos, importing a file and saving from a chat, and
**Saved addresses**; then **Orders settings and Money's settings**
(24 December 2026): Orders settings and its sheets, Places, one place, its
hours, Staff by place, moving an order, Labels, Money not for an invoice and
Your accountant; then **the last pages behind You's Settings and Chats, and
Orders from linked businesses** (24 December 2026): Notifications, Privacy,
Privacy with people, Blocked people, Your standing, Your contacts, Your link,
Delete your account, Archived, New chat, someone's link, joining a group, From
your contacts, Message requests, and a linked business's orders with their
sheets and terms; then the Chats side's own pages (24 December 2026); then
**the Business pages** (25 December 2026): Payments and what others may pay,
Spending by label, Riders and Pay riders with their sheets, Who is it for and
New order, Left without ordering, a business opened from Find a business, and
Paid to your bank with one payout, a terminal's day and one sale; then
**Tools and Find a business** (25 December 2026): Pages, one page, Page
starters, Tables, Ready-made tools, running a tool and its full list, a
business's tools in a customer's chat, To fill in, signing, and Find a business
with its market pages; then **the last pages** (25 December 2026): the way in,
the lock, switching, search, the sales desk, paying several people and by voice,
ordering and booking from a chat, a business's own page in Explore, Leaks, Cash
and expenses, a statement, Fees, matching, the Orders list with its refunds and
riders, and the sheets opened from a chat; and for the bottom bar under every
tab. **What stays as it is, on purpose**: what is drawn inside a conversation
(its cards, a tool's answer, the tools panel's tiles), Linked businesses, the
deliveries pages, a shop with its photos and an item's page, and the camera that
scans a code. **The small pop-ups** (26 December 2026) are "Small pop-ups"
below; the few still on `showTkModal` are Linked businesses', How orders are
offered, and a delivery that needs its photo. **Not moved over yet**: the Asks to
link page. Nothing new should be built in the calm look below.

**How it is built.** `TkOpen` (`mobile/lib/kit/open.dart`) above a screen
puts it in force; the kit's own parts (`TkScreen`, `TkPageScreen`,
`TkSection`, `TkListRow`, `TkMoneyRow`, `TkChips`, `TkStatTiles`,
`TkBalanceCard`, `TkHeadButton`, `ChatRow`, and a form's `TkKitField`,
`TkTextBox`, `TkPickBox`, `TkFormGroup`, `TkChoiceChips`, `TkLines`,
`TkCallout`, `TkCta`, `TkSheet`) ask `TkOpen.on(context)` and draw
themselves so. To move a page over: put a `TkOpen` above it, look at it
light and dark, and fix what its own code draws by hand. A sheet or a page
pushed from an open screen is not under its `TkOpen`.

| | |
| --- | --- |
| The page | Its own surface, white or near-black. Size, space and thin lines set parts apart: no card, no tile, no pill behind a filter, no round behind an icon. What may be filled: a button, a field, a count, a face, a photo |
| Its green (`TkPine`, `hero:`) | A page about money has its green from the top of the phone, edge to edge, its head on it its figure on it, and a rounded foot where the page begins. It is part of the page, one to a page: Today's money in, the Wallet's balance |
| Colours (`tkLookOpenLight`, `tkLookOpenDark`, `tkLookOpenPine`) | One family of green: pine, its lighter accent for words that act, a pale tint. Lime on the green, for the microphone, and for what acts in the dark. Amber waits, red failed |
| Type | Titles and counts in **DM Sans**, semibold and tight (`tkOpenType`; the founder's choice from drawings on 29 December 2026, in place of Geologica): a tab's title 34, a section 22. Everything else in Inter: every person's name in a row, and all money in a list (`tkOpenAmount`: a row's amount 16 and an order's total, a shop's price 17, bold). DM Sans cannot write ọ, ẹ, ṣ, ɓ, ɗ or ƙ: a title with one of them is set in Inter whole, and a ₦ in a title is Inter's |
| Money on the green (`tkGreenMoney`) | Today's money in and the Wallet's balance alike: Inter in bold, 31, white, the ₦ and the kobo as the rest; whole, shrunk before it is ever cut. The founder tried a large Geologica figure and kept this (23 December 2026) |
| The Wallet's account number | Inter in bold, 19, all of it fainter (white at 62%), so the balance leads |
| Tabs and filters | Words over a thin line, a mark under the chosen one (`TkChips`, `TkTabRow`); the Orders stages their counts large (`TkFigureTabs`). A second row of filters goes behind **Filter**, which says how many are on |
| Rows | A bare line icon, its closed shapes faintly tinted (`TkIcon(duo:)`); faces 46, in Chats 54; the hairline from the words to the gutter |
| Figures that belong together | Two across with a thin cross between them (`TkFigureCross`, which `TkStatTiles` becomes), the figures in Inter, bold, 26, under the green's 31 |
| What a swipe does | Is also seen: an order to accept has Accept on it. Accepting cannot be undone, so on Orders it asks first, by the button, a swipe, the row's actions or a selection |
| Asking about an order (Accept, Decline) | `askOrders` (`mobile/lib/chat/order_decide.dart`): the order as a small receipt on a sheet as tall as it is: the face, the question in DM Sans, who and the mark, the items line by line, the total at 26, one button the sheet's width, a short line under it, Not now. Several orders: their faces together, each one's name and money. Never a title over a paragraph and two buttons: the founder turned that down as "very very ugly" (23 December 2026). Accepting a linked business's order asks the same way everywhere (24 December 2026): its page and sheet, its card and an offer in their chat, and Agree in the Taskiem chat (`askTradeOrder`; from a card, `askTradeOrderCard` reads the order first for its items) |
| Any other "Are you sure?" | `askSure`, the same sheet (`TkSureSheet`) on every page, calm ones too (the founder, 23 December 2026: "build it for all 68"): a person's face, or the icon of what it is about on a pale round (red where it removes or ends something, else green); the question; what will happen in grey, in even lines; an amount on a line of its own at 26; one button the sheet's width that says what it does; Not now or Keep it under it, never "Cancel". On the dark theme a red button's words are dark, not white |
| A shop's item with no photo | Food Nigerians know is drawn (`mobile/lib/kit/shop_art.dart`), by the item's own name; meat only where the name says it, swallow only with a soup sold with it. Anything else keeps its letter. A photo always takes the drawing's place |
| One order | The customer (face 60, their name at 24) and the total (26, how it is paid under it) lead; **Show** beside "Details hidden"; Call, WhatsApp, Map and Email as bare icons between two lines once shown. Then where it stands (22, amber while it waits, red when money is owed back) with its time at the end, and how far it has gone as a bar in parts (`TkSteps`). What they ordered with each thing's drawing or letter (`TkItemArt`), the total at 26. Not paid: a word under the total, all of it as Payment in About this order. **Cancel order** is last on the page; Take it back and Invoice this order are in the head's one ⋯ |
| Transactions | All, Money in, Money out as words over one line, **Filter** at its end with how many are on; in and out side by side (`txInOut`), the net and what is pending under a line |
| One transaction | A receipt: the mark on a round of 68, the amount at 40 (the one figure as large as that: the page is about nothing else), its state and when on one line; its lines between two dashed ones (`TkOpenLine(dashed:)`), Copy beside the reference, Show beside the payer (`TkInWords`); what happened down a line (`TkRail`); **Share receipt** fixed at the foot. Not matched yet: **Match** is the filled button, Not for an invoice… under it, and Share receipt is in words at the foot |
| Money | The green holds the periods, the net, money in and money out, and the bars (`MoneyBars`): in and out side by side, the picked one lit; **See the figures** is a sheet (`MoneyFigures`): a small table of the hours (or days) that had money, the newest first, In and Out, the total, and the quiet ones in one line; with large figures or large text In and Out go under the hour, whole. A period with no money says "No money in or out yet today" in place of the bars. **Where it came from** is one list with what was By channel: a bar of shares, then every channel as its key (`TkKeyDot`) with its share, what went out, fees, movements and what is pending; one that only paid out is there with no share. Go to as bare icons |
| A field | What is typed on a line of the page (19), its name over it in quiet words (14), its hint under it; the line in the page's own mark while it is typed in, red when wrong; no box. What acts on it (Saved) at the line's end in words; the bank's name for a number under it with its tick (`TkCheckedName`). **How much?** is large (31, Inter, bold, the ₦ green right against it), its thousands apart as it is typed (`NairaGroups`), smaller as it grows, never out of sight. Choices are pills with a line round each, the one chosen filled |
| A note on a page (`TkCallout`) | No box: a bare icon, its words, amber or red only where it warns or failed |
| Confirming money, and after (`TkReceiptTop`, `TkReceiptLines`, `TkReceiptWords`) | As one transaction's receipt: who it goes to (a face of 68) or how it stands (a mark on a pale round), a few words, the amount at 40, the name at 21, the bank; the lines between two dashed ones; what to look at first in amber; how it is confirmed; then **After paying** as rows. A meter's token on one line at 25.5 with Copy |
| Bills to pay | The green holds what is left to pay, the week ahead as bars (`TkPineBars`), and the next bill with a lime **Pay**; then To pay, Paid, and last Paying bills (the switch, Pay from, Who approves) |
| One bill | What is left to pay on the green, by when at its end (red once late), how much is paid as a bar, the lime **Pay** with its ways in words under it. Then by transfer (while a number is out), what holds it up as notes, Or pay them yourself (the number at 29 with Copy), What it is for with the total at 26, and **About this bill**: On Things we have, Paid outside Taskiem, Query this bill. Paid, paid but not confirmed, or cancelled: no green, a receipt's top |
| Paying by transfer (`TransferCard`) | On a sheet or the bill's page: Send exactly at 34; the bank, the number (27) and the name between two dashed lines, each with Copy; how long the number is good for as a note, amber in its last five minutes. In a chat it stays the card it was |
| Messages about it (`DocThread`) | A face, who and when, and the words under them, on the page; an invoice sent there with its kind, state and amount, no card; the reply on a line with Send at its end |
| Withdraw | How much? on the green at 44, what the wallet holds under it with **All of it**; then To your bank with Change, and who approves it |
| The PIN's sheet | Titled by what it pays ("Pay ₦45,000 to Chidi Okeke"); four dots, Enter your PIN, and digits of 29 with no boxes |
| How many are unread | WhatsApp's: a green circle with a white number (`UnreadCount`, `unreadGreen`), the accent of the calm look on both sides, and on the bottom bar's Chats. In the dark, lime with dark figures. The founder keeps it so (24 December 2026): never the pine |
| You's Chats | Invitations and message requests as rows with their icon in the faces' column (`ChatIconRow`); Your businesses and Start something under the chats |
| You's Wallet | As the business's: the balance on the green; before it is opened, the green says what it is for, over what opening asks. **Daily limit**: the limit at 40 and whose it is, then a bar of the day and what has left the wallet today |
| You's Orders | **Now** and **Before**: each business's face, what was ordered, when, the total and the state at the end; what is still to pay under it in amber. One order: who it is from, where it stands, What you ordered (`OrderLines`, the business's order page's too), then the rest as rows |
| Discover | The search with the area past a thin line in it; eight categories as bare icons; rows of things and of businesses under DM Sans headings. Asking for something: the categories as words over a line (more than one can be on), **Clear** and **Filters** under them |
| A thing for sale (`TkProductCard`, `TkServiceCard`) | Its photo, drawing or letter square, round at 22, with nothing over it; the name, its line, **Few left** in amber or when it is next free in green, the price at 17 (a service's length after it), one star with the score bold and how many, then who sells it and how far, which is never cut: at large text it has a line of its own |
| A business in Discover | A card is its cover (118 high, round at 22) with the face over its edge and the words on the page; in a list, a row with a face of 54. **Chat** in words |
| A category | Products, Services, Businesses as words over a line; the sort and **Filters** in green words, **Open now** a switch. The Filters sheet: round ticks, the lowest and highest price side by side, Show results with Clear under it (`TkFormSheet(secondUnder: true)`) |
| A product or a service | The photo or drawing edge to edge, the page lapping up over it, round at 30; the name at 27, the price at 28 with the rating at its end; a size sold out struck through; Chat as an icon with its word beside the one filled button |
| A business's page | Its name at 30 (smaller when a word of it would break) with the shield, beside its face of 76; the button; Their shop, Book, Share as bare icons over a line (`TkRoundActions`); photos at 250 by 176; the hours' week with today bold, no band; Report last, in red |
| You's Settings | The photo at 72 with the name; the sections' rows with bare icons |
| A page about what is owed or sold (`TkMoneyTop`, `TkMoneyShares`) | On the green: what the figure is with how many or how late at its end, the figure at 38, a line under it, what is late in amber; then a bar of shares with a line for each (Paid, Still owed). The cards of these in a chat stay the chat's own |
| Invoices | What is owed on the green with how much is late; the states as words over a line; each customer's face, the invoice, when it is due and the amount left |
| One invoice | What is left on the green, or a receipt's top once nothing is; the lines and the total, the customer's face, the payments, Messages about it. **Edit** and **Void** are under ⋯; amending and voiding each ask in a sheet |
| Debtors | The total on the green with how many owe and how much is late; Everyone, Late, Due soon as words over a line; a row a customer. A customer's sheet: the face, Owes at 40, what they owe, **Record payment**, then Send a reminder and Merge in words |
| Someone paid | Received at 31, how as pills, what it pays with **Choose**, and Still owing after this |
| A chat's Sales | On the green, Sales and Purchases where they trade both ways, over what was sold (or bought), paid and still owed; the credit as a row; the months as sections, a cancelled sale's amount struck |
| One sale (`TkStageBar`, `TkTimeline`) | What it was, the amount at 38 with how it stands at its end in colour; the stages as a thick bar in parts; **What happened** as a dot a step down a line, each with its time, its document's facts as plain lines and View … in words; what is left once more at the foot (26). **See in chat** in words beside the one filled button |
| A statement | What they owe on the green (what you owe when they owe nothing), the oldest due date, what is overdue, how much of the credit is used as a bar, red once over; **Credit** as two figures side by side (`TkTwoFigures`); each side's documents, the other side's total at the end of its heading |
| A receipt, a credit note | A receipt's top and lines; a voided one's amount struck and red words for why; Check this receipt as a row; **Download** in words beside **Share** |
| A recorded sale | The total at 38, who said it and when; the recording on the page itself, its button 46, the words said at 18; Delete the recording last, in red |
| A thing with no photo, wherever the business keeps it (`TkGoodsArt`) | Its drawing where it is food Nigerians know, else its letters, on a pale square of its own colour: 46 in a row, 54 on its sheet; a photo takes its place |
| Products | The categories as words over a line, Category opening its choice; each product's square, its price and what it counts; the price, count and hide lists the same rows |
| One product | The photo at 190 with the others small under it and a dashed square for one more; then its fields on lines; Sizes, Choices, How it is sold and Counted by as rows that open their own sheets |
| A sheet about one thing (`TkThingHead`, `TkStepper(big:)`) | The thing at its top with how it stands now at its end; how many with the figure at 48 between a round − and +, and under it what that makes ("The count goes from 4 → 6 bags") |
| Stock | What it is worth on the green, how many are low in amber; Sold and Not sold as words over a line; each item with a bar of how full it is; the shelf counted on a page of its own; how much missing is a leak as a row with Change |
| To make today, How it is sold | How many of how many as a large figure with a bar (`TkDoneOf`) |
| Bookings | The days as a strip, the times down the side; one booking: the face, who and when, Call and Text as icons, what it costs, then what can be done in words. The hours of a week, days off and how soon as rows; a date may be typed in words |
| Supplies | What is on order on the green with what is still owed in amber, and how many are Draft, Sent, Confirmed and Coming in (`TkPineCounts`); Order what is low as the first row; Needs you, then On the way: what comes next is the one filled button of an order, the rest in words |
| An order to a supplier | What it waits for in lime, the total, what came and what is owed, its steps, and the answer (**All came** with Not all came under it, or **Accept the change**) all on the green; then the supplier with what they said; what they can supply before what was ordered; How should we treat it?, with **Confirm the order** at the page's foot; Cancel the order last, in red |
| Goods in, Not all came | One thing: its figure large, "1 bag short" under it in amber. Several: a row each |
| Suppliers | What is owed on the green in its shares (bills on Taskiem, unpaid orders); a row each. A supplier's sheet: the face, how orders reach them, You owe at 38, then rows, Change and Retire in words. **Settings** holds who sends a large order and where linked suppliers deliver, each a row with Change |
| The School tab | On the green: what was collected, a bar of it against what was billed, **Still owed** with how much is overdue beside This week; then what needs you, who owes by how late and who owes most, how parents paid as a bar of shares, what is collected for others, This term as rows (Owed by debtors, Due by today, Cleared, Matched by itself, Reconciled) and where to go |
| Debtors | What is owed on the green with how late it is as bars, each one a filter; the families as rows with their class and how long; several picked at once with what will be sent at the foot |
| One student | The face, class and what is owed on the green with four round buttons (Record cash, Remind, A promise, Receipts); the account number with Copy; family, fees, chasing and what the family says as sections |
| The gate | The green with the child's name to type; the answer fills the screen, green when cleared and amber for the bursar; no amount is ever shown |
| The day's close | Whether it adds up on the green, what to fix in one list at the top, then how the money was matched |
| Terms, fees, invoicing, promotion | The year's terms down a line (`TkRail`); a class's fees a page of its own, each item a sheet; what invoicing will do before it is done; a student moved or kept with one tap |
| Results | How many classes are published as the page's figure (`TkPageFigure`); Needs a look, then the classes. One class: its state and average, the lowest, average and top on one line (`TkSpread`), a tab for the term and one for the session, what stands out, the subjects and the students with a bar and the pass mark on it (`TkScoreRow`) |
| Checking a class's results | Comments and attendance, and the head's comments, one student after another (`TkOneToFive` for what is rated); a changed score as Now beside Should be; a correction as Now → After (`TkNowAfter`) with what it changes worked out by itself |
| Results set-up | What a subject's marks are made of as a bar in parts (`TkMarksBar`); the grades with their letters large; lists are changed on a page of their own, a row of fields with an × each. A grade has only From to type: it runs up to the one above it. A subject's sheet has the classes that take it as pills; a class's subjects are ticked, each with its teacher in words |
| Scores read aloud | The register fills as it is read: the score large at the end, amber with "?" when in doubt, the last one said on a soft green across the page (`TkRegister`); at the foot, on the green, the time, the last words, the sound, **Pause** and **Done** (`TkHearing`). Then Look at these, each doubt with its answers as outlined pills, and the register |
| A reminder said by voice | The guardian at the top with the children and what they owe, the message as it will be sent with Change it, **Send** with Don't send under it |
| Payroll | This month's pay on the green with how many people, the pay day and what it waits for in amber, the months as bars, and the one thing to do next as its lime button; then the runs, and People, Tax and pension, My pay and settings as rows. Not connected: what Payrolla does and one button |
| A payroll | Its figure on the green in its shares (`tkPayShares`): what people take home, tax, pension. Approving asks for the code first (`PayrollCodeStep`), then shows what will be paid (`PayLines`); locking and sending back each a sheet; a person's line opens their pay with what was added and taken off |
| People in payroll | Each with their face, what they do and their monthly pay; someone who left keeps their row with Left. Adding someone: Who, Pay (the monthly pay at 31, split with a bar its rows are the key of) and Salary account in one sheet. A changed account shown old over new |
| A payslip, My pay | What was paid on the green, what it is made of as rows, the account it went to; Download and Show the PINs in words at the foot |
| Tax and pension, How payroll is set up | What is to pay on the green with when it is first due; a schedule's people with their numbers hidden until asked for |
| Team | How many of how many are in today on the green (`TkPineFigure`), each a face with a dot (lime in, amber late, teal gone, grey off) and the time (`TkFaceUnder`), scrolling to the edge; who is late with Call in words; Tasks as a row; the staff with In, Late, Gone or Off; Waiting to join with Send again in words |
| One staff member | Their face in the head (`TkPageScreen(lead:)`), Today, This week, This month over the hours worked; the week as seven rounds (`TkWeekRounds`: lime came, amber late, red missed; a day the server does not say is left empty); Call, WhatsApp and Pay as round buttons; Sales, Tasks and Till as rows, then Their job, Where we pay them, and Remove last in red words. Their usual hours in a sheet: a day ticked on, its two times pressed to change (`TkTimes`) |
| Tasks | Yours, Everyone's and Repeating on the green, how many of how many are done with a bar and its key (`TkPineKey`); each task a ring (amber when late, filled once done: `TkTaskRing`) with **Done** or **I'll do it** filled, Remind in words on someone else's. Giving one: what is to be done typed as large as a title (`TkTextBox(title:)`), who it is for as faces, then a role, then when |
| Settings | Whose they are at the top (`TkWhose`: the face, the name large, the role), then rows with their icon and how each stands in words at the end (`TkEndWords`, `TkEndGoes`: Linked, On, 3); a choice of a few is a sheet of ticked words (`showTkPick`). Notifications and Passkeys have pages of their own; App lock is a sheet. Something blocked by the phone says so in amber with **Open the phone's settings** (`openPhoneSettings`) |
| WhatsApp, Telegram, Slack | Linked: the number or name large on the green with since when (`TkPineLinked`); not linked: what it does in large words (`TkPageSays`) and one button; steps down a line, numbered (`TkStepsDown`) |
| The PIN, the fingerprint, a number changed | One thing a page: a few bars for the steps (`TkStepBars`), the question large, dots on a line, the other ways as words in the middle (`TkMiddleWords`) |
| Voice's settings | This month's minutes on the green with how much of the limit (`TkPineFigure(endInk:)`), then switches, Hearing, Recordings and Typing by voice as rows. Staff see how each stands in words, no switch and no minutes |
| Voice | Questions, Notes, Everything, Waiting to send as words over the page; what one tap sends or pays first, then what I ask, its answers in outlined pills (`TkAnswers(strong: true)`); Notes and Everything by day. Nothing: one large mark and a line (`TkEmpty(mark:)`). Waiting to send: each recording its own row, why Taskiem did not take one, and Try sending now (only while one can still go) |
| A voice note | The recording and what was said together on the green: a lime button and its wave (`TkVoiceWave`), the words large in DM Sans; a question's figure there too. Under it what it came to or waits for as rows, one filled button, the others in words side by side, the line that explains it, and Delete the recording last. A question to answer: the question large, its answers, **Answer by voice**, Type it, then the other ways as rows |
| Listening | A green sheet up from the bottom (`TkGreenSheet`): Listening…, how many wait to be sent in amber, the wave in lime, the time large, Cancel and Done. Held: the same, with Slide left to cancel and Let go to send either side of the lit microphone, wherever it sits (`micUp`). No microphone: why, and Open settings |
| Typing by voice | What is typed stays in the box; under it a green panel (`TkGreenPanel`) with the wave, the time and Done |
| Saved things | A find box, the kinds as words over a line, then each thing: a face for someone or an account, else its mark on a soft round (`TkSoftRound`), its **@name** green before its hint, Checked or Not checked on the title's line (`SavedRow`). Two that may be one stand first with both faces and Group, Not now in words. The business's own kinds as rows; **Save something** filled at the foot beside Import a file. What the page means is in its ⋯, About this page (`showTkAbout`); staff see who may change them. Nothing found by a name: Save @that-name |
| Orders settings | On the green, **how an order moves here**: To accept, the stages used in the shop's own names, Done, a segment each (the shop's lime), and whether orders are accepted by themselves. Then Accepting (it was Auto-accept), Paying later (**Who can pay later**), Customers, Stages you use (**Rename** in words on each; **Add a second step**, or the step with **Change**), Your day (its two times from chips), and Places last with one place, first with several, whose switches are on their own pages |
| Places, one place | Each numbered in its turn (`TkTurn`), the main one tagged **Main place**; Reorder in words beside the page's line; which place gets an order and Staff by place as rows; **Add a place** filled at the foot (no + in the head). A place: its name as large as a title, Orders it takes, Opening hours in words ("Mon to Sat, 08:00 to 18:30"), How it runs (saved at once), Staff here, Close this place in red; Save at the foot. Staff by place: Sees some places, then Sees every place |
| Labels, Money not for an invoice, Your accountant | A label is a tag, a bar under it for how often beside the one used most; Rename and Merge in a sheet. Money not for an invoice: a payer always treated one way has **Stop** on its title's line, **Show stopped** beside the heading; Matched by itself opens its amount, with likely ones as chips; what the page means is in its ⋯. Your accountant fits its sheet; someone who may only look sees it with Done |
| A saved thing | Pressed, its own sheet: each fact with its word at the end (`TkShownFact`): **Show** asks for the passkey and the number opens on its line, large and in groups, then Copy; Open for a file; a sealed one with a lock. Then the runs that read it, Change, and Remove in red with what it does. A Smarto: its parts under Accounts, People, with counts and Main; a part pressed has its own sheet |
| Saving one, a kind, a file of them | The name typed large after a green @ that is always there (`SavedNameBox`: one typed or pasted is taken off), what the bank calls the number under it, optional fields said so. A kind's fields are rows, each pressed for its own sheet (what it is, Required, Sensitive, Never share, Move it up, Remove this field). A file: a dashed place to choose it (`TkDashedBox`), then To save and Saved already, or What to fix by line; then how it came out (`TkCameOut`) |
| Saved addresses | A home or a pin on a soft round, the address over two lines, Default in green on the title's line; the form with its name large and the area beside the phone, what is wrong with the phone under the two |
| Notifications, Privacy, Privacy with people, Blocked people | Rows with their switch, or with what is chosen in green on the title's line (`TkListRow(stateUp:)`), each choice a sheet of ticked words. Blocked people: each with Unblock in words |
| Help | What you asked, each with how it stands at its end (**Answered** in the accent), Taskiem's hours and email quiet under them, **Ask a person** at the foot; nothing asked yet, a round mark and what it is for. A question is a chat with Taskiem's team (the founder, 31 December 2026): Taskiem's mark, "Taskiem support", "Question 1042"; the wallpaper, day chips and bubbles; how it stands a chip under the last message (Answered, We answer by 19 Nov, 11:00, Closed. Write to open it again.); a quiet note with a lock over the message box, never a password, a PIN or a code; the box takes words only, its round Send beside it, why something was not sent in its top. New answers come in by themselves |
| Your standing | Where you stand in large words beside a round, red while something is in force; each decision with its day, why, and **Appeal** in words under it. A decision pressed has its own sheet |
| Your contacts, From your contacts | Each with their face and when they were last here; pressed, a sheet of what may be done (`showTkActs`); **+** in the head finds people. Before the phone's contacts are read: what is sent and what is kept, a point each (`TkPoint`), then agree at the foot. Those found have Add and Chat |
| Your link | On the green: your face and name, the code to scan on white, Share in lime with Copy beside it (`TkPineQuietCta`); Replace the link a row under it |
| Someone's link, joining a group | Who it is in the middle, the face large, the name, a line (`TkMeet`), and one button at the foot |
| New chat | The number first, on its own line with Find at its end; who has it stands under it, or Invite; the **Other ways** are rows, someone's link a sheet |
| Archived, Message requests | The chats as on the Chats tab. Requests: invites to groups with Accept filled and Decline in words, then the messages |
| A copy of your data | What is in the file, how to prove it is you, then one button that downloads it and hands it to the phone to keep |
| Delete your account | What goes and what stays, how to prove it is you, then the code on lines; Delete stays pale until it is typed and is asked once more |
| Orders from linked businesses | **Need you** (new, asks to cancel, not all came) with an amber dot, then Others; each with its reference on a line of its own, the money and how it stands at the end. All your orders a row at the end; **Draft an order for them** filled at the foot |
| One of their orders | Who, with Message, and the total large at the end with how it stands; their note beside a green line; how far it has gone as a bar in five; the one step it waits on filled, the others in words, Cancel in red. Something wrong (a request to cancel, a short count, past the limit) is a note over the button. Then each line, which of yours it is under it with **Yes, that is it** and **Choose another** while it is new, and what they counted, amber when short. A change of yours stands over what they ordered, and its total is the one on top |
| Answering it, how their orders are handled | Change: how many and the price of each side by side. Delivered: a count with − and + for each line. Decline: red, with why. A draft: one item under another, each with Remove. Their orders: what is saved at once, then the terms used once **Save terms** is pressed, said under each heading |
| New group, people to add | The photo as a camera round beside the name typed large; the people chosen are faces over the list, each with a × ; the rest found by a search, a ring at each row's end; Make the group at the foot. Who could not be added is told in the middle of a sheet |
| A group's info | The face large in the middle with the name, how many and what it is for; under it three rounds on the soft grey: Add people, Invite link, Edit. Then who waits to join, the media, how it is set, its people (Admin a word in green), those invited, and leaving, reporting, deleting last, in red. Pressing someone opens what may be done with them. Its link is on the green as yours is |
| Media and files | Photos three to a row by month, edge to edge; the rest as rows |
| Searching messages, Starred | The box in the head, what was typed bold where it was found, each under its chat with its day. A business's chat: the same, with **Go to a day** a row that opens a calendar; a day with messages stands out |
| Contact info | As a group's: the face, the name, the rounds, then notifications, what is shared, blocking and reporting in red. A linked business's too (31 December 2026): Search and Pin on the soft grey, as every round of these pages, none filled (`TkSoftActions`), About, Sales and Starred messages with how many, the latest four of Media and files with See all (photos three a row, voice notes played there, files; a photo, a file or a starred message opens in the chat), Mute as a switch, Archive, then Block, Report and End link in red. Reporting: why, as ticked rows, what is sent, whole, agreed to with a tick |
| What to send, a shared card opened | The + is a sheet of rows in three parts (yours, from Taskiem, together). A card opened stands in the middle of its sheet: its mark, its name, whose it is, the price now large with what it was when shared, how it stands in words, and one button. What is no longer there, or not yours, says so and leaves only what was shared |
| Your share, Bank account for shares | The amount large, what it is for, then the account it is paid to as one row, with another in words under it |
| Forward to | Rows with a ring at the end; those chosen named at the foot beside a round Send |
| Send a place, Scan a QR code | Where you are, how near that is and its map in words, then its name; the phone's No says why, with Open settings. The camera fills the page, dimmed round a square with lime corners; a link typed instead at the foot |
| Order together | A page (it was a sheet). On the green: the business, the total, how the basket stands, who holds it and what you may do now, the first filled. Then what stands in its way, the order once it is placed, who wants what (a line each, their share under it, **Pay Bola's share** in words), Send each their share, pick-up or delivery, where from, who to hand it to, Cancel in red. Your items and placing it are pages of their own; where to be paid back a sheet |
| Pay together | The card in the group is a paper slip: what for, the total and each share, a face for each flat with a tick once paid (more than 8: seven and "+13"), how much is in, and one filled button. Its page is laid out as Order together's: the total on the green, then Not yet, Who agreed, Paid, About it. Asking is sheets, one question each the first time, "Who pays a share?" before all; the words then follow what the group calls its own (flats, shops, houses, people). Flats are tiles, yours filled. Amber only when it is not complete or waits for a yes |
| Payments | What is not sent yet first, then those paid together (**Same as last time** in words), then the others, headed Sent only when they all went; **Pay together** (several people, payroll) and, for an owner, What others may pay under them. The limit is a sheet with one payment and a day's total side by side |
| Spending by label | What was spent on the green, its kinds under a line there (`TkPineKinds`); then each label with what it came to and how many |
| Riders | On the green, how many are free and each one's face with a dot, and their link to share. Pay riders, then each rider, **Pay Musa** in words under the name; areas and fees. A rider pressed: a sheet with how they stand over the name |
| Pay riders | What is due on the green with Pay in lime; cash they owe you with Handed in, what is due to each, recent payouts |
| Who is it for, New order | Faces 46. The customer's name large at the top with **Change** (`TkWhoHead`); the products with no icon, a round + or a stepper at the end; how it gets to them as two words with their icon over a line (`TkChips(icons:)`); the total at 24 over the button, **They've already agreed** in words under it. Its sheets: choices with a ring (one) or a square (several), sizes with their price, something not in the list, a price, how they are paying |
| Left without ordering | This week on the green: how many left, then how many were followed up and came back (lime). Held: amber, with Release follow-ups. Who left, how they were followed up and how it stands at the end; following up's switches last |
| A business opened from Find a business | As Discover's. Asked already: **You asked to link** in amber with Withdraw at its end, in Connect's place. They asked: said over Accept, Not now under it |
| Paid to your bank | What is not paid out yet on the green, whose it is under it (a row each when two or more hold money); payouts, then each company's terminals by day; a company not connected or not answering in amber at the top |
| A payout, a terminal's day, one sale (`PaidTop`, `AskCompany`) | A receipt's top: a tick, an amber or red mark, how it stands and the amount; its lines torn off; **I didn't get this**. Not received: the words to send the company with a line down their side, Copy message, It has arrived |
| Pages, one page | The pages pinned, then all, each with its mark and an arrow. A page: its main figure on the green with the others two across, or a board's columns counted there; its search, choices and dates over a line; a list in its groups; a board's cards under each column's name, pressed for a sheet with the columns to move to; a chart with the figure of the bar pressed, and which is highest; a part that cannot be shown says why |
| Page starters, Ready-made tools | Each with what it brings; its sheet names the page, its table and its tools; once added, a tick, what it was called and one thing to do next. Someone who may not build is told so at the top |
| Tables | Each table with its rows counted; a table's rows by name with their other columns under it, amounts at the end in naira; a row pressed is a sheet of its fields, Yes or No as two words, **Remove this row** in red; add a row, bring in a file, delete the table each a sheet |
| Running a tool | **Fill from words** first, with Fill at its line's end, then which fields it filled; the first amount large; choices as pills; Always ask before it runs. Then what it will do: the amount large, the rest on lines, **What will run** a row each, why it asks, **Yes, run it** with Change under it. One that pays says so in amber and asks for the passkey. Its full list is a page, what a row can do in words at its end |
| What the phone is asked for | Its question small, what to press in words beside its icon, why under it, Can't at the end. Answered: a tick (or the photo, the signature) and how to do it again. Refused by the phone: amber, why, and **Turn it on in Settings** |
| A business's tools in a chat with it | Their face and name, then Their shop, Book, Your orders with them, Pay, then **Their tools**. One of them: its fields, then who is asked and what is sent, **Yes, ask them** |
| To fill in, signing | Who asks and until when at the top. Signing: drawn on the page itself over a line, in its own ink (kept as dark ink on white paper), Clear at the end of the line under it. Sent, or kept on the phone until it is online |
| Find a business | The search with where it looks past a thin line and a cross once typed; eight kinds as bare icons; Supplies and Services for your business; the categories in words over a line with Filters; Near you and Featured as covers, the rest as rows, with Connect, Requested and Withdraw, Accept and Not now, or Message in words. A search says how many it found. A number: **Ask … to link?** with Send request. One kind: those where it looks as covers, then Across Nigeria. Nothing found: Look anywhere in Nigeria. No other business yet: the switch to be found, and Your business in Explore |
| The way in (welcome, a code, sign in, sign up, a forgotten password) | No green: Taskiem's mark in the middle at the top, the title and its line under it, then one question on the page, its answer typed large over a line; the first page has life on Taskiem over its title ("Signing in", below). One filled button. What is wrong is said over the button, which does not move |
| Opened from a chat's link | Whose chat it is, its hours, **Chat on Taskiem** with Chat on WhatsApp softer under it; a number asked for first when it needs one |
| The lock | Green from edge to edge, the mark, Unlock at the thumb |
| Switching, proving it is you | You and each business a row, the one open ticked, one that must be opened with proof locked; **Start a business or workflows** last. The ways to prove it as rows |
| Search | The search under the head, its kinds over a line, results under the names of their kinds with the amount at the end; nothing found says so |
| Sales desk | To call, Call back, Not delivered over a line; each order with what it comes to, how often it was not reached in amber. One order: what and the total, who and a round to call, **Confirmed** with Not reached and Not now softer under it, Cancelled in red words |
| Pay several people | Where to add them from as rows (saved accounts, riders, staff, a pasted list, a photo of one), each its own sheet; then what it is for as pills, each person with the amount typed at the end, how many and the total over **Check** |
| Pay by voice | One question as the sheet's title, its likely answers as rows, **Say which one** by the microphone, what is being sent under them |
| Order from a business, Check your order, Book a service | Things with their photos, sizes on a sheet of their own, − and + as rings; what cannot be had has neither. The review: Pickup or Delivery filled, the place, the area over its fee, the total large. Booking: the days, the times as pills |
| Your business in Explore | As others see it at the top; one photo's own sheet holds the words under it, its order (**Make it the first**) and taking it out; what you sell on a sheet from below |
| Leaks, Cash and expenses, Fees | What leaked large on the page; each with its amount and date at the end, Assign (or who has it) and Close in words under it. Cash or an expense: which over a line, the amount typed large, then its fields. A fee's figure at the row's end, pressed to change it |
| Upload a statement, matching | The account, the file's dashed box, **Match columns myself** a switch; the lines to confirm with Same money filled and Different money in words. Matching one payment: a search, then what it may pay, the same amount said in green |
| Orders list and its sheets | "Refund due" under the amount; Refund, Give to a rider (a rider may be added there), Take back, Mark ready: the list to pick from, then a sheet with the order at its top and one button |
| Approve or decline | Who asks, the amount large, what to check in amber, then the account torn off as a receipt, a comment, one button |
| Availability | How you stand, large; three rows with a ring; till when as pills |
| Rate, Report, Connect | A thing's photo over its stars; why as ringed rows, what is sent agreed to with a tick, then **Block** once sent; a key's field, then the address to copy |
| A list from the tools panel, one thing from it | Goods with their photo and the price at the end, low stock amber; filters over a line; several chosen with rings. One: the figure, its state at the line's end, what may be done as rows, its lines, one button |
| Filters, Export | Choices as pills, dates and accounts over a line, the button saying how many it will show; the format as two ringed rows |
| An answer in a sheet | The amount it ends in large, each name a row with its face |
| A sheet | Round at 30, its title in DM Sans (23), a bare cross |
| A bar of shares (`TkSplitBar(legend: false)`) | One family of green (`tkOpenShares`), its key the rows under it (`TkSection(lead:)`) or a line each (`TkKeyLines`) |
| A page's fixed foot (`TkPageScreen(foot:)`) | A line over it, in line with the page's words |
| The bottom bar | Flat, a line over it; the open tab darker, its icon tinted, no pill; the microphone in the middle: pine with a lime microphone in the light, lime in the dark (the founder, 27 December 2026); held over the green sheet, lime in both |
| News from Taskiem | One quiet line over the bottom bar, on both sides: a grey icon and the words; a tap opens a sheet. New terms to agree to (`screens/terms.dart`: Read them, Not now, I agree) before an announcement (`screens/announcement.dart`: only to read, its × puts it away; with a link, **Read more**). Both sheets in the open look, their words in line with the title |

## The look: calm, as WhatsApp's (December 2026)

> The pages not yet moved to the open look above.

Settled with the founder on 1 December 2026, from the before/after drawings
of the chats list, You, Settings and Today, and done on every page away
from the chat by 2 December: every page looks as calm as WhatsApp's. This
section is the look. The sections further down keep what each area holds,
in what order and how it behaves; where one of them still names an older
look (Direction B's cards, coloured squares, gradients, capitals over a
figure, Inter Tight, titles of 30), this section is what is built.

**Colours** (`lib/theme/look.dart`):

| | Light | Dark |
| --- | --- | --- |
| Page and "cards" (one colour: no card sets rows apart) | `#FFFFFF` | `#0B0D0C` |
| Hairline between rows | `#E9EDEF` | `#1F2622` |
| `soft`: a field, the search pill, a chip, a shortcut's square, a note | `#F0F2F5` | `#1F2622` |
| `icon`: a row's line icon, the head's icons | `#54656F` | `#AEBAC1` |
| `chipOn` / `chipOnInk`: the chosen chip, the open tab's pill | `#D8FDD2` / `#0D3B2E` | `#1D3A2D` / `#C8F169` |

One accent: the green (pine in the light, lime in the dark). Lime, teal,
orange, blue and violet are for charts and a status word, not for icons,
squares or cards. Red is only for danger (a leak, a failure, Delete). The
three exceptions: the phone networks' marks (`NetworkMark`, "Buying airtime,
data and bills"), Attach's sheet in a chat, its buttons each in its
colour (11 December 2026, "Attach's and Send's arcs"), and a Smarto's tiles
(26 December 2026, `TkFactTile`: account sand, phone green, email blue,
address amber; [Smarto in the chat](saved-smart-objects.md) §16).

**Type**: Inter only (Inter Tight is gone).

| What | Size |
| --- | --- |
| A tab's title | 22, semibold |
| A page's title (in the head, after the back arrow) | 20, semibold |
| A row's title | 16.5, regular |
| A row's line under it | 14, grey |
| A section's or a form group's label | 13.5, grey, medium |
| Times, small notes | 12.5, grey |
| A big money figure (`tkFigure`, the pine card) | 28–30, bold, only where it is the page's point |
| Buttons | 15, medium |

**The kit, calm:**

- `TkScreen`, `TkPageScreen`: the head is one row on the page's colour: the
  back arrow, the title, plain grey icons (`TkHeadButton`; only `primary`
  keeps its pine round). `titleSize` no longer makes a second, large title.
- `TkSection`, `TkFormGroup`: a small grey label, the rows or fields flat on
  the page; fields on `soft`.
- `TkListRow`: a place to go (`square:`) is a 23 px grey line icon, no
  coloured square; a thing with an icon, or a person's letters, sits on a
  grey round, as WhatsApp's empty photo; the hairline starts under the words.
- `TkSquare`: the grey line icon alone (red stays red).
- `TkCallout`: a quiet `soft` note (red stays red).
- `TkChips`, `TkChipRow`: pills apart, the chosen one `chipOn`.
- `TkSearchBox`: a 44 px `soft` pill.
- Fields (7 December 2026, the founder; the open look has its own, above): every field is drawn as the Chats
  search box: a `soft` fill, no outline, and nothing on focus but the caret
  (no ring, no deeper fill, no border); the hint muted. Each keeps its own
  height, corners and size; an error is red words under it, never a red
  outline. A box chosen, not typed (a bank, a date), has the same fill. One
  helper draws them all (`tkFieldBox`, `tkFieldHint` in `kit/kit.dart`);
  `test/calm_test.dart` fails on a ring or focus colour on a field.
- `TkTiles`: no card; the icon on a 52 px `soft` square, its word under it.
- The bottom bar: the open tab's icon on a `chipOn` pill.

### Simple pages (3 December 2026)

Drawn and agreed with the founder on Money and Stock, then the rule for
every business page: **nothing that a page shows is left out**; only how it
is shown is simpler.

- The page's one figure on top, left as everything else, its label and what
  it is on one line, its notes on one line under it.
- Every other figure is a row (`TkListRow`), its figure at the end, or,
  where figures belong together, tiles ("Premium", below). What needs the person goes first,
  under **Needs a look**.
- One filled button on a page (`TkCta`: Record a sale). Every other action
  is green words (`TkTextButton`: Say, Order them, Count the shelf), at a
  row's end or a section label's.
- A state is words, not a pill: grey when all is well (Successful, Paid),
  orange or red only when there is something to do (Low, Pending, Missing,
  Overdue, Failed).
- No chevrons on rows, as WhatsApp's.
- A line under a row says no more than its name does not ("Cost ₦8,500 ·
  low at 10", not "Sold as Indomie" under Indomie).

### Large figures (3 December 2026)

A money app shows billions; agreed with the founder:

- **The page's top figure** is whole, kobo and all, on one line; it shrinks
  to fit, never cut.
- **A summary** (a period's total, a label's spend, a channel's money in, a
  row on Today, stock at cost): `TkListRow(amountKobo:, summary: true)`.
  Whole when it fits; when it does not, short (`nairaShort`: three figures,
  cut, never rounded up across a unit: ₦2.48bn, ₦450m, ₦12.4m, ₦999k), and
  then **every summary in its section** is short, so figures side by side
  read alike. The exact figure is a tap away and in what a screen reader
  says.
- **A record** (a payment, a transaction, an invoice, a bill, a sale, a
  payslip line, what someone owes): `TkListRow(amountKobo:)`. **Always
  whole, never short, never cut.** The words beside it give way; when it
  would leave them less than about half the row, it goes under them, whole
  (and at the largest text, if wider than the row, it shrinks to fit).
- Short forms elsewhere only on chart axes and keys.
- `test/big_figures_test.dart` checks it on a 340 px phone at the usual and
  the largest text; `test/calm_test.dart` fails on a money figure cut with "…".

### Money pages (4 December 2026)

Taskiem is also a bank app, as OPay's and Moniepoint's; the founder asked
that the Wallet, Transactions, one transaction and Money read as one. Drawn
and agreed, calm still:

- **The wallet** (`TkBalanceCard`): one pine card, no shadow, the balance
  the hero with its eye, the ledger line, the account with a Copy pill and
  Share. The round actions sit **under** the card on the page: the first
  (Add money) lime and filled, the others a green tint with a green icon.
- **A money row** (`txRow`, built on `TkMoneyRow`; the founder, 27
  December 2026: long descriptions over many lines "doesn't look nice at
  all"): its icon (green for money in, grey for out) and **two lines, the
  same on every row**. First who or what on one line, ending in "…" when
  long, with the signed amount (money in green once it has settled, one
  that failed grey, with what was to be paid) at its end. Then, in grey,
  the state in coloured words only when it is not plain success (Pending
  and To match orange, Failed red, Reversed grey), what it was for
  (Refund, Airtime, Stock, Transfer in, Fee) and the account where there is
  room, with the time at its end. A part that does not fit is left out
  whole, never cut; "Taskiem wallet" only where there is nothing else to
  say. A payout names who was paid (docs/spec/transactions-page.md, "Who
  was paid"); other descriptions stay as they are. The movement's own page
  has all of it whole, and large text wraps instead of cutting. This
  replaces "whole, in as many lines as they need" (22 December 2026) for
  money rows. No chevrons, no pills.
- **Two lines a row** (`TkListRow(two: TkTwoLines(...))`; agreed as drawn,
  27 December 2026), the same way on nine other lists. The title on one
  line, "…" when long, the amount at its end; then the state in coloured
  words, a few facts, and when (or what is owed) at the end. A fact that
  does not fit is left out whole, except a rider's areas, whose line ends
  in "…" (`cut:`). Large text, or an amount too long for the row, wraps
  with nothing cut. What a row does not say is on what it opens:
  - Give to a rider: a star and the rating by the name, the fee at the
    end, "Free · 3 today · Yaba"; every area is on the rider's own page.
  - School payments and cash: "Waiting · Cash · JSS 1A", "Declined · No
    slip". One decided, or waiting for someone else, opens a slip
    (`SchoolPaymentSheet`): the invoice and receipt, who recorded it, who
    decided, when and why, and the student's page in words.
  - School receipts: "R-00433 · ₦46,000 left"; the class, how it was paid
    and the invoice are on the receipt.
  - Payroll runs: "Partly paid · 11 people", the pay day at the end.
  - Payroll account changes: the bank and last four digits, then who
    asked. Every row opens the whole of the new account, also for one who
    cannot approve (`PayrollHeldChangeSheet`) and for who asked.
  - Orders to suppliers: "Sent · 2 bags Rice 50kg", what is owed at the
    end, else the day. Every order opens its page, on Taskiem or not; its
    number, the time, who confirmed it and that it is paid are there.
  - Debtors: the name on one line, whole on the page it opens.
  - Results' classes: "Ready to check · 30 students"; who approved or
    published is on the class's page.
  - School clearance: "By override · Primary 4", "until 4 Dec". The reason
    and **Withdraw the clearance** (asked first) are on the student's page.
- **Transactions**: the search, All / Money in / Money out chips, money in
  and out on one soft panel split in two (`txInOut`), "Net … · N
  transactions" and what is pending under it, then the rows in **one
  run**: no Today / Yesterday headings (the founder's call), each row
  says its own day and time.
- **One transaction, a receipt**: a round mark (tick, clock, cross), "Money
  in · <what>", the amount large and signed, its state, the date; the
  details on a soft panel; Show who paid in words; what it paid for; what
  happened; **Share receipt** (`TkCta`) and Copy reference in words.
- **Money**: the net whole, money in and out on two soft panels
  (`txInOut(apart: true)`), the small chart, Needs a look, Where it came
  from, **Recent** (the period's last three `txRow`s, All transactions for
  the rest), then Go to, In this period, Spending, By channel, Settings.
  Nothing it showed before is gone.

**The review, Money (22 December 2026).** Kept as agreed above, with
less around it: one transaction's panel has no "What" (its head says it)
and no "Heard" line, its account "Into" (money out "Paid from"); a
transaction row's line is when, what it was and where (`txLine`), its
reference and what it paid kept for a screen reader and the page;
Filters a chip beside All / Money in / Money out; a withdrawal's confirm
says the amount once, two owners' limit in "Approved by". To match: each
payment once, what it may be for in a soft box ("May be for INV-0001 ·
same amount · strong", Match and Not this one), then Split it, Another
invoice and Not for an invoice as green words, never rows repeated under
every payment, and no sentence under each heading.

**The review, Orders (22 December 2026).** A trade order: the order to
answer, then Your items as rows ("Their Beans · Not one of yours",
Choose; Yes, that is it under one matched by name), then "With <them>":
their terms as a row ("Invoice once delivered · 30 days to pay") and
Messages about it as a row, each its own page, never the form and the
thread under the order. New order: a green round + on a product
(`TkAddRound`), Saved places as green words over the address, no resize
grip (`TkTextBox(grip: false)`). To make today: "177 of 200 made · sold
out". Waiting for the customer: Send again under the total.

**The review, Voice (22 December 2026).** An answer says its figure once
(`answerFigureLine`: "came in today · 14 sales" under ₦38,000) and its
parts as rows with their figures at the end (`answerPart`). An answer not
sent is one amber line. What a held voice note made is a row (what, who,
its amount: `voiceLineParts`), its note in About. Voice notes waiting on
the phone for the network were one row; in the open look each is its own
row with its time ("Voice", above); those Taskiem refused say why. Names sent with a voice note say so in grey, never a green
"sent". A class's scores in doubt: the button says "Settle 2 to submit".

**Nothing a page shows is left out, again (22 December 2026).** What the
review took off a page has a place: when Taskiem heard of a payment is a
step in What happened; a tool shows the word it is called with, and a
name that was taken says what it is called instead; the sentences taken
off a page are in its ⋯ About.

**The review, School (22 December 2026).** A class to show is one pick
over a page's chips (`TkPickChip` opening `pickOneOf`: Debtors,
Clearance), never a second row of chips. Families to remind are chosen by
a round tick at the row's end (`TkRoundTick`), the face first, never a
square box. Withdrawing a clearance is red words ("Withdraw the
clearance") under Clearance on the student's page. A class is a group: a grey icon (`b-group`),
never letters that look like a face. The payments rail an account number
is issued on is "the bank" (`bankWords`). A page's + in the head is a
plain grey icon.

**The review, Money and paying (22 December 2026).** A payroll run:
Approve (or the next step) the one filled button, Reject in words under
it; the wallet short as one amber line with its words whole; Add a bonus
or deduction a green row; Recalculate and Cancel this payroll as words.
My pay: the bank's name in a person's case, "Your phone in Payrolla"
whole with "employer sets it" on its line. Payroll settings: Link and
Unlink in words at the row's end. Spending by label: a label is a grey
tag, Not labelled its #. Payrolla is the payroll partner's name and stays.

**The review, Orders and stock, Saved, made-tool forms (22 December
2026).** A label is a grey tag. Price lists: New price list a green row
whose name is asked in a sheet; the largest discount staff can agree a
row ("No limit · no lowest prices set yet") whose sheet says what it
means and changes it. A scan shows white corners over the camera
(`_ScanCorners`). A reason is said plainly, never "Why: …" (forms, made
tools, signing, scanning); a form's Can't is grey words
(`TkTextButton(quiet: true)`). A head's + is a plain icon (Riders,
Things). A rider's rating reads "rated 4.5" (never ★, which the font
lacks). Saved: its notes in About (`SettingsPage(description:)`), "full"
still on the page; a custom kind's boxes say "(optional, kept sealed)" in
their labels, a date is picked from a calendar; an import's "Nothing was
saved" one red line, the columns a row with See all.

### Premium: fewer words (8 December 2026)

The founder: the pages felt dense with text, not yet premium. Drawn on
Today, Money, School and a class's results and agreed ("build it as
drawn"); the rule for every page, and where it differs from "Simple pages"
above, this wins. **Nothing a page shows is left out**: only fewer words
around it.

- **One short line under a row**, two or three facts joined by "·",
  **never cut with "…"** (but "Two lines a row", in "Money pages"; `TkListRow`'s `subLines` is 1 by default; the
  screenshot tests list a cut line, `test/looks.dart`). What does not fit
  goes at the row's end, under its figure (`amountSub:` "1st" under 78.6, "3 entries"
  under ₦300,000, "ran 2 times" under 1); an action the row's tap does
  sits there in the accent (`amountSubColor:` Fill in, Write, Upload).
- **No explaining lines.** A row whose line only says what its name
  already does ("What customers owe you" under Invoices) has none; a
  page's paragraph goes under ⋮, About this page.
- **Headings that read as headings**: a section's name at 17, semibold, in
  the words' colour (`TkSection`), its count beside it in grey, See all
  in the accent. Rows: the name 16 medium, the line 13.5 grey, every icon
  on a 40 px grey round.
- **Figures that belong together are tiles** (`TkStatTiles`): soft
  rounded tiles, two across (three when there are three), each its small
  label, the figure (red when it is owed or failed) and one short line;
  a tile that opens a page is pressed as a row is. Today's "Today",
  Money's "In this period", School's figures (Still owed, Due by today,
  This week, Cleared, Matched by itself, the day's close), a class's Top,
  Lowest and Subjects in.
- **Places to go are an icon grid** (`TkTiles`) when they need no line:
  Money's Go to. Rows with a count stay rows (School's Go to).
- **A chart's heading is a section heading** (Where it came from, How
  parents paid), its key under the bar.
- **Problems only under "What stands out"**: what is done goes to its own
  section (a class's comments and attendance).
- The drawings, before and after, light and dark: `docs/spec/premium/`.

### The notice and the tip (9 December 2026)

The founder: the old notice (a white box, a thin border, a green or red
bar down its left, an underlined link and an × on every one, bouncing in
across the bottom) was "so ugly and unprofessional… it doesn't fit the
brand". Now as WhatsApp's, iOS's and good banking apps' are
(`lib/kit/notice.dart`; `showTkToast` keeps its words, `error`, `action`
and `onAction`, so no screen changed):

- **The notice** (`showTkToast`): a compact dark pill, near-black in the
  light and a raised grey in the dark, no border, no side bar, a soft
  shadow, corners 14. Its colours are the web notice's own tokens
  (`--toast-bg`, `--toast-text`, `--toast-action`, `--toast-danger`,
  `--toast-shadow` in `web/src/styles.css`, generated into the app as
  `t.toastBg`…), so the app's and the web's notice are one. Centred, only as wide as
  its words (up to the screen less 32), 12 above the bottom bar when the
  bar's page is in front (the bar tells it where it is: `TkNoticeFloor`
  in `HomeTabs`), else 76 above the phone's own bar, and over the keyboard
  when one is up.
- **While a sheet asks first** (`TkSureSheet`), the notice sits at the top
  of the screen (`TkNoticeAside`), never over the sheet's button; swiped
  away upward there. Answered, the next one is in its usual place.
- **Its words** 14.5, white (`toastText`), 500, two lines at most (four
  with large text), wrapping before they are ever cut.
- **An action** (Undo, View): bold words in lime (`toastAction`) at its
  end, not underlined, 48 px to a finger; it does it and puts the notice
  away.
- **An error**: the same pill with a small red alert mark (`b-alert`,
  `toastDanger`) before the words; it stays 6 s, a plain one 3 s.
- **No ×.** It fades by itself; a swipe down or sideways, or a tap on its
  words, puts it away; a screen reader hears it at once (a live region)
  and has its **Dismiss**. A new notice takes the place of the one
  showing: they never stack.
- **Motion**: up 12 px and in over 220 ms, ease-out; out the same way;
  there and gone at once when the phone asks for less motion.
- **The tip** (`showTkTip(context, link:, text:)`, `TkTipBubble`): the same
  dark pill, small, with a little arrow down to the button it is about,
  just above it (the button's `CompositedTransformTarget`), for a tap on a
  button meant to be held. It rises out of the button (from 0.9 at its
  arrow and 10 px lower, 220 ms ease-out), stays about 2.5 s and fades as
  the notice does; a touch anywhere puts it away, and a screen reader hears
  its words at once. `press: true` puts a **pressing finger** before its
  words (`TkTipPress`): a 22 px ring outlined 2 px in lime (`toastAction`),
  pressed to 0.7 with a 35 % lime fill and let up, every 1.2 s while the
  tip shows; still with less motion, and the tip simply appears and goes.
  (The microphone used it for "Hold to talk, let go to send", with a shake
  and a ring pulsing out of it, until its tap opened its menu: next.)

### The mic's menu (9 December 2026)

The founder: "the voice button is farther down the page and is not easily
located". A tap on the bottom bar's microphone opens **a round menu** of
the voice feature, as drawn in the demo the founder approved
(`showTkArcMenu`, `lib/kit/arc_menu.dart`, a kit part any round button
can use):

- **The page** dims and softly blurs behind (the sheets' veil, `tkVeil`,
  and a 3 px blur over the whole app, bottom bar too: the same cost as a
  sheet's veil, drawn only while it moves); the bar stays where it is.
- **The microphone** stays lit over the dim, and its microphone turns into
  an × (a quarter turn as one fades out and the other in, about 250 ms).
- **The arc**: five round buttons spring out of the microphone, each 35 ms
  after the one before (380 ms each, `cubic-bezier(.2,.9,.25,1.25)`, from
  0.3 of their size at its centre), on an arc of radius 128 within 168°
  to 12° above its centre (laid out by spacing, "Attach's and Send's
  arcs"), left to right: **Talk** (`b-talk`), **To sort**
  (`b-to-sort`), **Notes** (`b-note`), **Recordings** (`b-wave`),
  **Settings** (`b-gear`). Each is a 58 px disc, white (a raised dark grey,
  `toastBg`, in the dark), its icon in the microphone's accent (pine; lime
  in the dark), a soft shadow; its words under it in white, 12.5, 600, with
  a faint shadow, on the dim. On a narrow phone the radius shrinks so the
  arc and its words stay on the screen; the words and
  the count keep their size with large text, as they would run into the
  next disc.
- **To sort's count**: a red pill (`danger`) on its disc's corner with how
  many wait to be sorted (`VoiceQueue.toSort`: what Today and the Voice
  list last read from the server, and what came in since); none when none.
- **The hint**: above the arc, a small dark pill (the notice's colours) with
  a lime ring and its dot, "Hold the mic to talk"; it rises 8 px as it
  fades in, after the arc has started.
- **Each item** closes the menu and opens its place: Talk the sheet that
  records until Done; To sort, Notes and Recordings the Voice list on its
  tab (To sort, Notes, Everything), as Today's Voice row opens it; Settings
  Voice's settings. The ×, a tap on the dim, the back button and Escape
  close it, folding the arc back into the microphone.
- **A hold** of the microphone records at once, as before, menu or not:
  the menu goes and the recording starts.
- **A screen reader**: the microphone is "Voice", "Tap for the menu, hold
  to talk", expanded or collapsed; the menu is announced ("Voice menu"),
  each item is a button with its words ("To sort", "3 to sort"), and the
  first item has the focus.
- **Less motion**: no spring and no stagger; the menu fades in where it
  sits (150 ms), and the × simply fades in.
- **Kept**: Today's Voice row under More, as a second way in.

### Attach's and Send's arcs (9 December 2026)

The same arc (`showTkArcMenu`) in two more places, as the founder's demo
drew them (its phones 1 and 2), with the founder's decisions over it:
**neither button moves**, only what a tap on it does. Both are drawn as the
mic's (the dim and blur, the 58 px discs, the spring, the button lit over
the dim with its glyph turning into an ×), but centred on the **screen's
middle** rather than on the button (from the button they would run off the
screen; `centre:`), at a radius of 118 (less on a narrow phone), and with
no pill over them.

**Both are sheets now** (11 December 2026): Send as Bills' kinds, Attach
as WhatsApp's attach, coloured (below). The arc stays the microphone's and
the Orders tab's +.

- **Attach, in a chat: a tray, as the Tools tray** (26 December 2026, the
  founder's choice of three drawings; the sheet over a dimmed chat of 11
  December is gone). The paperclip in the message box (`Composer`; every
  chat that uses it) opens `AttachTray` (`chat/attach_tray.dart`) under the
  box, where the keyboard sits: the box moves up, the chat stays in view and
  in use. White squares **four to a row**, as the tools', their words under
  them, **no title**. In order: **Photo** (`b-image`), **Camera**
  (`b-camera`), **Document** (`b-file`, only where the chat takes documents,
  `FileRules.documents`: not the Taskiem chat), then the chat's own
  (`Composer(attachMore:)`, below). Photo opens the phone's own picker. A
  tap on one puts the tray away, then does it. The clip again, a press on
  the chat, a pull down or back puts it away; a press in the box brings the
  keyboard in its place, and the tools button the Tools tray, the box not
  dipping between them. The tiles rise in a wave from the top left; with
  less motion, there at once. To a screen reader the clip is "Attach",
  expanded while the tray is open; the tray "Things to attach".
  - **Coloured icons**: each kind of button its own colour, the same in
    every chat, on a white square (the paper's grey in the dark). Photo blue `#2563eb`,
    Camera pink `#db2777`, Document violet `#7c3aed`, Saved teal
    `#0d9488`, Order orange `#ea580c`, Invoice them cyan `#0891b2`, Make an
    offer amber `#ca8a04`, Send money green `#16a34a`, Pay a bill amber
    `#d97706`. They are the theme's `attach*` tokens (`AttachColour`),
    made from the web's `--attach-*` (`web/src/styles.css`, `go run
    ./tools/mobilegen`), never typed into a screen; with the networks'
    marks, the one place such colours are drawn.
- **Attach's items by the chat** (the founder's demo, 10 December 2026;
  the same in the sheet; never Tools). Each
  item opens what the app already has, and shows only where the person
  may use it (the checks of the tile or button it stands for):
  - **a linked business** (`conversation.dart`): **Order** (`b-store`:
    their shop, where they sell to us, as the head's Their shop),
    **Invoice them** (`b-receipt`: a new invoice to them, their name
    filled in; `invoice.manage`), **Make an offer** (`b-tag`: the order
    sheet as an offer; we buy from them, with `table.edit` and
    `storefront.manage`), **Saved** (`b-bookmark`);
  - **a person** (`people_chat.dart`): **Send money** (`b-send`: the
    person's own wallet's Saved person form, `openWalletSend`; paying a
    Taskiem user by their chat is not built, so they are picked there),
    **Saved**;
  - **the Taskiem chat**: **Saved**, **Send money** (the Wallet's Send's
    ways as a list to pick from: Bank account, Saved person, Several
    people as offered; one opens at once; for `money.pay`, the person's own
    wallet on You), **Pay a bill** (`b-receipt`: Airtime, data and bills,
    `buyBills`; as Send money, on You too; `b-bolt` in the sheet);
  - **a group, and a customer's chat with a business on You**: **Saved**.
  **Saved** puts "@" in the box at the caret and the caret after it, the
  keyboard up, as typing it does (`TagBox.beginSaved`): the picker opens on
  the saved things (the tools' picker on its Saved chip), a pick shared as
  typing "@name" shares it. A customer's own chat (`customer.dart`) has no
  clip: its + keeps its sheet (an order, a pay link, an invoice…).
- **By spacing, not by angle** (the founder's demo, 10 December 2026;
  `tkArcSpots`, every arc: the mic's and the Orders +'s; Attach's and
  Send's until they became sheets).
  Up to five items sit in one row, neighbours 78 px apart along the arc
  (`tkArcGap`), centred on its middle angle, the whole no wider than
  from–to, on a tighter radius for a few: 104 for three or fewer, 116 for
  four, 132 for five, never above the caller's `most:`, brought in on a
  narrow phone from the angles used (a compact arc is not shrunk for
  nothing). Where the arc turns steep an item's words would run under the
  next disc: there the items spread further (half a degree at a time; the
  words measured, `tkArcLabelWidth`), and where from–to is too narrow for
  that (the Orders +'s corner, 165° to 90°) the radius grows instead, up
  to `most:` (212 there). Six or more are two rows: the outer of half and
  one more at 150 from 156° to 24°, the inner, the rest, at about 62 from
  140° to 40°, 6 px further out (brought in where a narrow phone's outer
  row would meet it); a downward arc mirrored. Three items now sit
  together over the box rather than across the whole screen; five reach
  nearly as wide as before.
- **Send, on the Wallet** (the card's round Send, `WalletCard`; You's
  wallet's Send the same; `openWalletSend`). The arc was dropped on 11
  December 2026 (the founder: "let the send behave like the bills menu"):
  a tap opens a sheet as Bills' kinds do (`pickOneOf` with `icons:`),
  titled **Send money**, a row each: **Bank account** (`b-bank`, "To any
  bank account number": the "Pay an account number" form), **Saved
  person** (`b-person`, "Someone you saved or paid before": Pay someone),
  **Several people** (`b-group`, "One payment to a list of people": Pay
  several people, `openPayMany`). Bills keeps its own button on the card;
  paying a Taskiem user is not built yet. Only what the person may use is
  shown: the two forms as the catalogue offers them (`payFormsOf`),
  Several people where either is (never on You, whose wallet pays one
  person at a time). **One way only**: Send opens it at once, no sheet of
  one; **none**: "Sending money is not set up for you. Ask an owner."
  Send keeps its rule (`money.pay`); the card reads again once one pays.
  Attach's Send money opens the same sheet.
**The Voice page (9 December 2026).** The founder's screenshot: rows of
long words heard, cut with "…", the same note four times, "Waiting f…".
Drawn and agreed: each row leads with what the voice note became ("Sale:
2 cartons of peanuts, ₦11,500", "Note: Groundnut", "Answered: …", "Sent:
…"), the words heard under it on one grey line that fades (whole on its
own page), an icon per kind (a cart, a page, a bubble, a paper plane),
the time at the row's end. What waits for a tap is first ("Needs your
tap", with Confirm, Send, Pay or Answer in the accent), then each day;
the same words said again are one row ("Said 4 times"). The person's
own name is not on their own notes; someone else's is, under the time.
`test/voice_as_said_test.dart` draws it with words as long as people say
them, at large text.

### New order (9 December 2026)

From the founder's demo (a tap-through of the Orders tab), with the
founder's decisions over it: **customers only** (an order to a supplier
stays in the supplier's chat), **existing customers only** (one the
business already chats with; a saved person counts only through their
chat; no chat is made here), **apart from Record a sale** (a walk-in paying
now), and **Send to them to confirm** as the main finish, **They've already
agreed** the other. It is the chat's own order (an order draft in the
customer's thread, the card staff fill in their chat), not a second kind.
After the review (9 December 2026), three more: **a customer's yes
confirms the order by itself**; **Stock in and Booking open their pages**;
**"Add something not in the list" is a one-off line on that order only**,
never one of the business's products.

- **The round +** (`TkFab`, `kit/fab.dart`): the accent's 56 px round at
  the Orders tab's bottom right, above the bottom bar, as the mic is drawn.
  A tap opens the arc (`showTkArcMenu`) fanned up and to the left, 165° to
  90°, radius 190 (less on a narrow phone): **New order** (`b-cart`, who
  handles orders), **Record a sale** (`b-receipt`, the counter sale sheet,
  `showSellSheet`), **Stock in** (`b-box`, the Stock page, where each
  product's stock is recorded) and **Booking** (`b-calendar`, the Bookings
  page), each as the person may use it (orders; stock: `table.edit`;
  bookings: `storefront.manage`) and as the business has its area on
  (Orders; Stock for the sale and Stock in; the shop for Booking:
  `auth.me.areas`). One left opens at once; none, no +. The + turns into
  an × over the dim. There is no item-free Stock in form and no
  business-side "new booking" form, so those two open their pages.
- **Who is it for?** (`NewOrderWhoPage`): the search fixed under the head;
  the business's customer chats (`GET /v1/customer-chats`) that can be
  written to (not stopped, blocked, archived or erased), the most recent
  first, each with their face (initials on their own colour,
  `ChatAvatar`) and "Chatted 3 days ago" (all the list says of them). What
  is typed filters those loaded at once, and after a moment asks the
  server (`?q=`, the latest 2,000 customers, matched by name or number as
  their sealed names are opened), so a customer past the latest 200 is
  found too; a number typed as written at home ("0803 555 6666") is
  found as it is kept (+234…). Only the newest answer is shown: one to a
  search a later one replaced is let go. The server's search reads
  lightly (the number and the name only) and is limited per person.
  Nothing found says "No customer found" and "Only your recent chats
  were searched." Under the list, one quiet line: "Someone paying in
  front of you is Record a sale." A name wraps, never cut.
- **The order** (`NewOrderPage`, a `TkPageScreen` with a fixed foot):
  - **Customer** at the top, with their face and **Change** in green
    words at the row's end (the row's tap: back to who); the name wraps
    at large text.
  - **Products**: the catalogue the thread's order offers (`items` of
    `GET /v1/customer-chats/{id}/orders`), a grey icon, the name and its
    line: the price, or "No price yet", and where stock is counted what is
    left ("₦800 · 3 left", "None left"). **Add** turns into a **− n +**
    stepper (`TkStepper(max:)`) that stops at what is left; none left, Add
    is off. A product sold in sizes says "From ₦…" and its Add opens its
    sizes to pick (`pickOneOf`, those with none left out); each size
    chosen is its own row under it. A search over them once there are more
    than six. Rows are the order's lines, by their ids: a second line of
    one item (put on by the customer's message meanwhile) is a row of its
    own, never added into the first.
  - **No price yet:** a line put on with no price says "No price yet ·
    Give a price" in green; its tap opens a sheet of one price box (the
    order's `price`, for that line on this order). Send and They've
    already agreed wait until every line has a price.
  - **+ Add something not in the list** (for those who handle orders): a
    sheet of What and Price; the line (`own`) is on this order only, with
    "₦1,500 · on this order only" under it, stepped as any line. It is
    never added to the products.
  - **How it gets to them**: They pick it up or Delivery
    (`TkChoiceChips`); **Delivery is chosen as the page opens** (the
    demo, 10 December 2026). Delivery takes an address (where their last
    order went, if one did, filled in; **Saved** for a saved place; or
    typed) and a fee, empty (₦0, "free" to them) until typed: the business
    has no one delivery fee to start from (its delivery areas each have
    their own, and the page sets no area).
  - **Note to them**, optional, with "Sent to them with the order" under
    it: it goes to the customer with the order. The chat's card shows it
    the same way ("Note to them: …").
  - **The foot**: "2 items + delivery" and the total, the total under the
    words when both do not fit and shrunk rather than cut when it alone
    is wider (billions at the largest text), **Send to <name> to confirm**
    (`TkCta`), and **They've already agreed** in green words.
- **Saving:** the order starts in their thread as the page opens (an
  order already being worked on there says so, with Open their chat;
  their details erased says that, in its own words); each step goes to
  the server one after another, on the version it answered; what is shown
  changes at once. The order is kept from the start's own answer, so it
  is dropped on every way out with nothing on it: back, Change, the list
  failing after the start (with Try again, which starts afresh), and the
  page closed. Whether it is empty is looked at again once every step
  still going has been answered (Add, −, Back at once is dropped too).
  With lines it stays in their chat, and a notice says so. An empty order
  staff started never holds up the customer's own words (their next
  order is read onto it, `api/order_drafts.go`) or the next New order for
  them (it is taken up again). A customer's order is put onto staff's
  only while staff's is still empty; one staff filled meanwhile is left
  as it is, the message for staff to read.
- **Someone else meanwhile:** a change refused because someone changed the
  order says "Someone else changed this order. Here it is as it is now."
  and the page shows it as it is; dropped or confirmed by someone else,
  the page says "Someone else dropped this order" (or confirmed), with
  Open their chat and Close.
- **The stepper's box:** cleared is a number not yet typed: nothing
  changes, the line stays, and the number comes back when the box is left
  empty (`TkStepper`, for every screen). A page's Save with the box still
  empty puts the number it keeps back in the box first, so what is saved
  is what is shown. A number typed is acted on; 0 takes the line off.
- **Send:** the whole order goes to them in their chat: its lines, "You
  pick it up" or "Delivery to <address>" with its fee ("free" when none),
  the note, the total, and "Reply YES to confirm it, or tell us what to
  change". Past WhatsApp's 24 hours a message to them is one line of at
  most 900 characters: an order too long for it goes short ("Your order:
  30 items, ₦1,142,500 in all."). Their chat opens with its card, which
  says "Sent to <name>. Their yes confirms it" (the web's card too). An
  order someone changed while it went is not marked sent: the page shows
  it as it is now, to send again.
- **Their yes confirms it** (the founder): "YES", "yes please", "ok",
  "confirm" and the like in the business's languages (the word lists of
  `engine/lang`, no model; anything more, "yes but make it 3", is not a
  yes) make it a confirmed order, as staff confirming would, paid as
  chosen on it, else by its pay link where the business takes payment on
  the order's page, else **on delivery** for a delivery (the founder, 10
  December 2026; they are told "You pay when it arrives.") and as
  arranged for a pickup. The customer gets the usual confirmation; those
  who handle orders get a notice ("A customer confirmed their order"; a
  notice that fails never undoes the yes) and the order is in Orders.
  Only a yes to the order as sent counts: newer than the send, with no
  other message of the business's in the chat since (a 👍 to staff's
  "Should I add a drink?" is not one). Anything else they say (typed, in
  the app, or a voice note), or such a yes, hands the order back to staff
  (open, no longer waiting) and is read as before, so a later "ok"
  confirms nothing until staff send it again.
- **Confirm and Confirm and pay** (the demo; `api/order_buttons.go`):
  the customer can tap rather than type. On WhatsApp, inside the 24
  hours, the order's message carries reply buttons, **Confirm** and,
  where the business has a page to pay on and staff chose the pay link or
  nothing, **Confirm and pay**; the words still end "Reply YES…", and
  past the 24 hours (the template, which takes no buttons) or for an
  order longer than WhatsApp lets buttons carry, they go alone, as
  before. In the customer's own app and on the web (their chat with the
  business on You), the same two sit under that message while it waits
  on them (`confirm` on the person's message), and go once it is
  confirmed, changed or handed back. A tap is their yes: kept in the chat
  as their message ("Confirm"), and taken by the same path and checks
  as a typed yes (still sent to confirm, the version sent, after the
  send); a second tap, or a tap and a typed yes, confirms once; a tap on
  an order changed since (or sent again since) is held as an outdated yes
  is (the holding reply, and staff told). Confirm and pay then opens its
  pay page (the app; on the web, "Pay now" on the notice; on WhatsApp the
  confirmation carries the link, as for any yes). Each button is signed
  and names the business, the order and the version sent, so it cannot
  be forged or pressed onto another order or in another chat.
- **They've already agreed:** "How are they paying?" (`pickOneOf`, each
  in plain words with one line): **Send them a pay link** ("They pay on
  its page"; only where the business takes payment on the order's page),
  **Paid in cash** ("Counted in Money now"), **Paying by transfer**
  ("Matched when it comes in"), **They pay on delivery** ("At the door";
  only for a delivery), **I'll arrange it with them** ("As you agree");
  then it is confirmed, and Orders says "Order confirmed" ("Order
  confirmed, but not sent to <name>", with why when the server says).
  - **Paid in cash** records the cash as any cash taken is: cash in,
    settled, in the money log (Money's takings), counted to the order by
    the path matching counts money by, so the order is paid ("Paid" on
    its card, the customer told "Paid in cash, thank you."). The toast,
    "Order confirmed, paid in cash", has **Undo**: the payment taken off
    the order and the cash reversed in the money log (refused once the
    order went on); the order stays, as arranged.
  - **Paying by transfer** is confirmed and waits for its money, as any
    order taken without online payment does: To match offers it, and a
    transfer of its amount that comes in is suggested for it (by the
    amount, the payer's name against the customer's, the day) and pays it
    once confirmed. Nothing more was needed for the matching; the way is
    recorded on the order ("Paying by transfer · matched when it comes in"
    on the chat's card) and the customer is told "You pay by bank
    transfer, as agreed with us." (the business's account is theirs to
    give: there is no account number for it to send).
- **Back in Orders:** **Waiting for the customer**, above the rest: those
  sent and not yet answered (`GET /v1/order-drafts?status=asked`), who,
  "2 items · sent 1 hour ago", the total and Waiting in grey words (as
  the chat's card); a tap opens their chat at the card. Their yes takes
  it off. One staff changed after sending stays, "Changed since you sent
  it" in amber, with **Send again** in green words of its own (under the
  row at large text); the row's tap still opens their chat. Send again
  asks first, saying what goes ("Send the order to Mama Tunde again?",
  "They get it as it is now: 1 item, ₦8,400 in all."). The chat's card
  (app and web) says the same, "Changed since you sent it" with Send
  again. Their yes to the old one confirms nothing: the order goes back
  to staff (Needs you), they are told (a notice, "A customer said yes to
  an order changed since you sent it", opening the chat), and the
  customer has a short holding reply in their language ("Thanks, we'll
  get back to you shortly."); so does a yes to one that can no longer be
  placed as it stands. Confirmed, it leaves the section and is an order
  as any other. Names and lines wrap at large text, never cut.
- **On the web:** the Orders page (`/storefront/orders`, Open and All) has
  the same **Waiting for the customer** above the list
  (`web/src/pages/WaitingOrders.tsx`, words in `lib/waitingorders.ts`),
  for those with the orders permission: the face in initials on the
  name's colour, the name and total, "2 items · sent today, 18:03",
  Waiting in grey or "Changed since you sent it" in amber with **Send
  again** under the row (asks first, then the draft's `/ask` on the
  version shown); a row opens the customer's chat at the card. None
  waiting, no section; not loaded, a quiet line with Try again. Refreshed
  with the page. Tests: `e2e/orders-waiting.spec.ts` (real server),
  `accessibility.spec.ts`, `lib/waitingorders.test.ts`.

**Products (9 December 2026).** The founder's screenshots: Price lists
shown as a web link in words, Hide or show and Change a price as a bare
form with one row of product chips running off the screen, no price to
be seen. Drawn and agreed: **Products** (`chat/products_page.dart`,
the Products tool's Open products) is every product the business sells,
the search fixed under the head ("Search 49 products"), filters as
chips (All · Hidden n · Low n · Category, which opens the categories),
the products in their categories A to Z with a count each; a row is the
photo (or the letters on the name's tone, a rounded square as the
shop's), the name, one line (its sizes, how many are left, its unit),
the price at the end ("from ₦6,500" when sizes differ) with Low, Out or
Hidden under it; 60 drawn, then Show more. A tap opens the product's
own form; + adds one; ⋮ has Hide or show, Change a price and Price
lists. **Hide or show** is the same list with a switch on each row,
saved at once with Undo in the toast. **Change a price** is the same
list to pick from, then the sheet: the product, **Now ₦2,000** large,
the price lists it is on at their own prices ("not changed"), the new
price with how far it moves ("₦500 more than now (25%)"), and the
button saying it ("Change to ₦2,500"). The chat's actions
(products.price, .hide, .prices, .add) open these pages, never the form
of questions; the price and the product Taskiem took from the words
come filled in ("show moi moi" opens on the hidden ones). Every menu
(the Taskiem chat, Today's topics, Search) opens a row the app has a
screen for (`openActionInApp`): Record a sale and the handover their
sheets, a `Page` (Your bills, Your money, Payroll, Students…) its page;
before, Today and Search said its web link in words. Today's Products
sheet starts with Your products. Who may not change products sees "You
can look, not change" on Hide or show and Change a price.

**Pickers (9 December 2026).** The menus' rows that act on one order,
item, rider or booking were a form: a name typed, or a row of chips.
Drawn and agreed: a list to pick from (the search fixed under the head),
then a sheet that shows the thing picked with the one button that does
it (`chat/order_pickers.dart`, `ProductsPage(does: count)`).
**Refund an order** opens on Refund due (who, the reference, how they
paid, the money, how long ago), Refunded lately under it, quiet; its
sheet is who, **Paid ₦12,500** large with how and since when, what they
ordered line by line, and by card "Refund ₦12,500 to Chidi" through
Paystack; by transfer "Send it from your bank", how it went back (Bank
transfer, Cash, Other, kept as the refund's note) and "Mark ₦6,500
refunded"; See the order under it. **Correct a count** and **How many
of an item** are the products list with each count at the row's end
(what is used, not sold, too); the sheet is **Now 46 cartons**, the
count with −/+, how far it moves ("2 fewer than now"), why (Counted
wrong, Spoilt, Missing, Used) and "Change to 44 cartons"; when it was
last counted by hand and by whom is under the figure ("Counted Mon by
Ada") and on its row ("Counted Mon"); an item with
sizes opens its own sheet, counted size by size. **Give to a rider**
lists the orders ready to go, With a rider beside it; the sheet is the
order in one line, Next free rider, then the riders free first with a
round tick (Free, Busy till 11:40, Off now; how many deliveries they
took today; the areas they cover) and
"Give to Bayo". **Take an order back** lists the deliveries under way;
it asks first. **Mark ready or delivered** is the open orders, then
the order with Ready or Delivered (said to Taskiem as the row was).
**Cancel a booking** and **Move a booking** list the bookings to come
by day; Cancel's sheet is who, the day and time large, the service and
what was paid, Why (We are closed, Stylist away, They asked, or
written), "Cancel and tell Halima" in red and Move it instead (the
booking's own sheet of free times); the customer's text ends with the
reason ("Reason: We are closed that day."); a paid booking cancelled
is then refunded from Refund an order. One order opens Orders, or the
order named.
A saved thing in a form is picked from the list of them (`pickOneOf`
with a search), not a row of chips.

**The review of every screen, built (21–22 December 2026).** The cards in
the Taskiem chat (Needs you, money in, an order, a leak) draw their icon
grey on a soft round (`alertTile`) and their actions as green words at
the card's end over a hairline (`AlertPill`), never a stack of filled
pills. A list's error is a quiet line with Try again, never the server's
words in a pink box. Setting a thing up is rows that open their own
sheets (Bookings, a kind's fields, Discover's area), never a long form of
every switch at once; a day is picked from a calendar, never typed as
2026-11-11. Steps to link an app are numbered rows (Telegram, Slack). A
person to pay is one row with the amount at its end; where people come
from is rows. Slash commands and renamings are not shown as content
(page starters, ready-made tools). A bank's capitals are shown in a
person's case (`bankNameCase`). A far-off time is in days or a date,
never hundreds of thousands of hours.

**Bookings (21 December 2026).** What is to come large, This week or
Next 30 days, then each booking by day: the customer's face, who and the
service, the time and its state (amber when it waits on you), a call
icon; the booking's code is on its own sheet. Under them, How you take
bookings: Services, Booking hours (in one line: "Monday 09:00 to
17:00", "Mon to Fri 09:00 to 17:00"), Days off, How far ahead, Soonest
a booking can start, Change or cancel, each a row that opens its own
sheet with Save (closed without saving, nothing changes); Confirm by
themselves a switch saved at once. In the hours sheet each day is a
switch with its times under it; a day off is picked from a calendar,
never typed as a date.

**Shared fixes from the review of every screen (21 December 2026).** A
switch that is on is the accent, pine in the light and lime in the dark
(no longer pale lime on white). A main button that cannot be pressed yet
is soft grey with grey words, not the accent faded to olive. A sheet's
second button (Cancel, Not now) is green words in both themes, never a
filled pill in the dark only. The small label over a chat card is in
sentence case, 13 grey (Expense · check it, Order · AK-7QX4KD, Needs
you), never capitals, on the phone only (the web chat keeps its own); a
pay card's label is Payment and a booking offer's Booking. A rider's
rating is said in words (Rated 4.8), never the ★ character. The Taskiem
chat's topics are grey icons on soft rounds, as Today's shortcuts, not
coloured squares.

**Forward to (9 December 2026).** The people and groups to send to
(`chat/chat_pick.dart`, both Forward to and Share with) were a sheet of
the web's checkboxes. As WhatsApp's now: a page, the search fixed under
the head, Recent chats (the five newest) then Other chats, each row a
face, the name, "Group · 6 members" or "Archived", and a round tick at
its end (`TkRoundTick`); at the bottom the chosen names with what is
sent ("“Hi”") and a round green Send. More than five says so in a toast.

### The Orders tab queue (16 December 2026)

A busy day, phase 2 (docs/spec/busy-day.md; the drawing's screens "2 · The
Orders tab", "2b · To accept", "3 · Preparing", "3b · One order"). The
Orders tab is upgraded in place (`chat/orders_tab.dart`), not replaced:

- **The head**: "Orders" (22), and under it one quiet grey line, the day
  so far ("214 today · ₦1,284,000", `GET /v1/orders/today`; nothing while
  it is 0). `TkScreen` has no line of its own under a tab's title, so the
  line is the first part of its `under:`, fixed with the stages.
- **The stages** as `TkChips` with their counts ("To accept 12",
  "Preparing 40"), the business's own names from `GET /v1/orders/queue`'s
  `tabs`; Cancelled never, Waiting for the customer only with orders. It
  lands on To accept, or, with nothing to accept, on the first open stage
  with orders: never an empty page while there is work elsewhere.
- **Filters** under them (`TkChipRow`): Paid, Pay on delivery (one or
  neither), Linked businesses, Customers (one or neither), each asked of
  the server. The old "Show: All/Customers/Businesses/Suppliers" chips,
  the top card (New, Getting ready, On the way; the longest waiting; Next
  booking and Busiest) and the "From customers" / "From businesses"
  sections are gone: the queue is them.
- **One list** of customers' and linked businesses' orders in the stage,
  in a section named for it, oldest first, 50 then **Show more**
  (`TkSmallButton`). A row is flat and grey: the face; who; the one mark,
  bold, before the reference and items on the line under ("Paid ·
  AK-0201 · 2 × Parfait, 1 × Jollof rice", two lines at most); the total
  whole at the end and how long it has waited under it. The mark, one
  when it applies: **I'm on it** (the accent: the one green), "Cas is on
  it", "Accepted by itself", "Paid", "Pay on delivery", "Credit", "Note".
  A tap opens the order's own screen (a linked business's `TradeOrderPage`,
  a customer's `StorefrontOrderPage`, "Back to Orders").
- **A swipe right** moves it to its next stage (one ref through
  `POST /v1/orders/batch`), "Moved to Ready" with **Undo** (the move back,
  `back: true`); one to accept is accepted, and the toast says it cannot be
  undone. **A swipe left** opens its actions (`pickAction`): Open, I'm on
  it or Let go, Accept and Decline or Move to <next>, Delivered. A screen
  reader has both as the row's actions.
- **Selecting**: a hold on a row, or **Select** at the section's head;
  then a round tick at each row's end (`TkRoundTick`), **Select all** in
  Select's place, and the dark bar at the bottom in the +'s place (the
  toast's colours, `tkNoticeBox`): "3 selected · ₦45,000" with × to put it
  away, and the stage's actions under it, the main one a lime pill: To
  accept Decline (asked first) and **Accept 3**; a working stage Take 3
  and **Mark Ready**; Ready On the way (deliveries only) and
  **Delivered**; On the way **Delivered**. In a working stage, out of a
  selection, **Take 10** at the head takes the first ten nobody is on.
  Each press has its own key, kept if the same press is sent again; the
  toast says what moved and why the rest did not ("Accepted 2. 1 not: Cas
  is on it.").
- **Under the queue**, as they were: Waiting for the customer, **Buying
  from suppliers** (the old To suppliers, with See all), then **Older
  orders**: From customers and From linked businesses, the full
  histories. The round + and its arc are as they were.
- **An order's own screen** has one row under its top, while the order is
  open (`stage`): "Nobody is on it yet" / "Ada is on it" with **I'm on
  it** in green words, or "You're on it" with **Let go**
  (`OrderTakeRow`, `chat/order_take.dart`); a refusal is the server's
  words in a toast ("Ada is on it.").
- Read again every 30 seconds: the counts and the stage's first page; a
  selection in progress keeps its rows.

### Orders settings (16 December 2026)

(How it looks now: "The open look", 24 December 2026. What it does is as
here.)

A busy day, phase 3 (docs/spec/busy-day.md; the drawing's "7 · Orders
settings"). `OrdersSettingsPage` (`chat/orders_settings.dart`), opened by a
grey gear in the Orders tab's head ("Orders settings"), shown only to those
who run the shop (`storefront.manage`); a `TkPageScreen` of flat rows in
three sections, each change saved at once:

- **Auto-accept**: a row per place from `GET /v1/order-settings`'s
  `places`, a switch at its end, saved with `PUT /v1/order-places/{id}`
  `{auto_accept}` and a toast "Auto-accept on" / "Auto-accept off"; refused,
  the switch goes back and the server's words are the toast. A one-place
  business has one row, "Accept every order by itself", never "Main" or a
  place's name; with several, each row is the place's name. The line:
  "Customers and businesses" or "Every order waits for someone"; under the
  rows, when any is on, which orders of businesses still wait
  (`businessWaitsWords`; a place's own page the same).
- **Customers** (phase 6, 17 December 2026): a row per place the same way
  (one place: "Show how long orders usually take", no name), a grey eye, a
  switch saved at once with `PUT /v1/order-places/{id}` `{show_wait}`; its
  line "Off: customers see the stage only", or on "Usually ready in about …
  shows on their order"; the toast "Customers see how long it usually
  takes" / "Customers see the stage only".
- **Stages you use**: the working stage (its name, Preparing unless
  renamed), Ready and On the way, each with a switch for whether it is used
  and its name changed by a tap on the row (a `TkFormSheet` with one box,
  1 to 30 letters); "Second step" under the working stage while it is on
  (None, or its name; Remove takes it away). Saved with
  `PUT /v1/order-settings`, only the field changed; the server's 400 ("Use
  at least one stage between accepting and done.") is the toast and the
  switch goes back.
- **Your day**: "The day ends at" (10:00 pm; whole hours 6 pm to 3 am in
  `pickOneOf`) and "Let go of an order after" (15, 30, 45 minutes, 1 hour,
  90 minutes, 2 hours), the value at the row's end.

To accept's empty line, for those who see the settings, says "Nothing to
accept. Auto-accept is on." while any place accepts by itself.


### Places (17 December 2026)

(How it looks now: "The open look", 24 December 2026. What it does is as
here.)

A busy day, phase 7 (docs/spec/busy-day.md; the drawing "Places for
businesses with several"). `chat/order_places.dart`:

- **Orders settings** gains a Places row for those who run the shop: "Add a
  branch or pickup point" with one place, "N places" with more. With two
  or more places, the Auto-accept and Customers switches move from Orders
  settings to each place's own page.
- **Places** (`PlacesPage`): flat rows, a grey shop icon, the name, then
  "address · Pickup here" or "Delivery only", then its areas · N staff; the
  main place marked "Main" at the row's end. With two or more, a soft note
  on where a new order goes and a Staff by place row. A + in the head and
  one filled Add a place button.
- **A place's page** (`PlacePage`, also a new place): Name and Address
  fields; Orders it takes (Customers can pick up here, a switch; Delivery
  areas it serves, pills from the shop's areas, green when on); How it
  runs (Opening hours, the Discover hours sheet reused, "Use your shop's
  hours"; Accept orders by itself; Show customers the usual wait; Staff
  here); Save; Close this place in red, never for the main place, asked
  first.
- **Staff by place** (`StaffByPlacePage`): each member's face, name, role
  · places; those who run the shop "All places", no tap; others open a
  sheet of round ticks (All places, each place) and Save.
- **The place chip** (`TkPickChip`, the kit): "Place: All places ▾" above
  the Orders tab's stage chips and on To make today (places only), only
  when the person works two or more places; its sheet shows each place's
  to accept. Under All places an order's line starts with its place.
- **Checkout**: with two or more pickup points and pickup chosen, "Pick up
  from" rows (name, address · whether open now) with a round tick; placing
  without one says "Choose where you'll pick it up." With one place the
  row has no tick (`CheckoutPickupAt`); with no address, a row says the
  business tells them in the chat.
- **Every checkout's pickup or delivery** (18 December 2026, the founder's
  drawing; `chat/checkout_look.dart`): a business's order review, a
  person's Check your order and ordering together draw it the same.
  Pickup | Delivery as a switch with the bag and the bike (only when both
  are offered); "Pick up from" rows with a round tick; "Deliver to" a soft
  card (the pin, the address or the saved address's name over its line,
  Change in green) or, with none, the green row "Add your delivery
  address"; the area one row with its fee (Free for none) opening "Where
  should <business> deliver?" with each fee; the foot Items, Delivery ·
  area, Total over the button. A person's Change lists their saved
  addresses and Another address; an address is typed in the "Deliver to"
  sheet (Address, Landmark, Save this address and Name it, Use this
  address). The basket's Delivery asks its area before anything is saved;
  its address is typed in the same sheet when placing. What each sends is
  as before.
- **Putting places in order** (17 December 2026, review): the list is in
  its order (the first place that serves an area gets its orders; the
  note says "the first place that serves the customer's area"). With two
  or more, **Reorder** in green words at the section's head opens
  Reorder places: the same rows, each with grey up and down arrows at its
  end (`TkUpDown`, the kit; 48 px each, the one that cannot move faint),
  the main place too, "1st/2nd/3rd" under each name; **Done** (`TkCta`)
  sends the order once (`PUT /v1/order-places {order}`), Cancel or back
  leaves it as it was.
- **Move to another place** (an order handed to another branch): on an
  open order's own page (`StorefrontOrderPage`, a linked business's
  `TradeOrderPage`), under I'm on it, a row "Move to another place" with
  "Now at Lekki shop" (`OrderPlaceRow`), only where the business has two
  or more places; it opens `pickOneOf` of the other places (a grey shop
  icon each, the address under the name), then
  `POST /v1/orders/{reference}/place`, "Moved P-… to Ikeja branch" in the
  toast, and the page reads the order again. The Orders tab's swipe left
  offers it too, with two or more of the person's places; under All
  places the row then names its new place.
- **To make today, All places**: with two or more of the person's places
  the chip offers All places first (`?place=all`, the counts added up).
  There nothing made is recorded: no +10 made, no correction on a tap, and
  one grey line under Made daily, "Pick a place to record what was made."
- **An item's page at several places**: where the item's day lists two or
  more of the person's places, a "Place: Main ▾" chip (`TkPickChip`) over
  "Made today at Main" (a made-daily item: the count, changed on its
  sheet) and We're out for today / Back on sale today, which then act at
  that place (`place_id`; Back on sale `?place=`); the first of their
  places until another is picked. With one, no chip, nothing named sent.
- **The customer's order card**: while a rider has it, "Call" in green
  words at the end of "On the way with Bayo" (the card's `rider_phone`,
  the person's side only), ringing the rider; the business's side never
  shows it.
- **A shared basket's Pick up from**: the holder's controls, under
  Pick-up or delivery, list the shop's pickup places (two or more, with
  pickup chosen) as the checkout's rows with a tick; a tap saves it
  (`PUT /v1/me/baskets/{id} {pickup_place_id}`); the basket's problems say
  "Choose where you'll pick it up." until then.
- **An order made for a customer, picked up**: on New order, with two or
  more pickup places, the shops as rows with a tick under "They pick it
  up" (saved on the draft); They've already agreed asks for one first and
  sends it with the confirm. The order card in their chat has "Pick up
  from" with a button (as Delivery area), and its Confirm asks which shop
  when none is on it. Make the order on a customer's words does the same.
  The customer's side: under "Which shop will you pick up from?" a button
  for each shop in place of Confirm (`confirm.places`), each their yes
  collected there; a plain Confirm answered `choose_place` says "Choose
  where you'll pick it up" and the chat, read again, shows the shops.
### Calm: the four drawn screens (phase 1)

- **Today** (`chat/today_tab.dart`): the greeting at 22; the money in today
  on `TkPineCard`, the page's one green card (pine in both themes, white
  words, lime line); four shortcuts and **More** (`MenuCard(shortcuts:
  true, tiles: 4)`: 52 px grey squares, the rest of the topics behind
  More); Needs you as rows with Approve; **Today** as tiles (Orders, Best
  hour, Jobs this week, Activity, Sales by voice; "Premium" above), then
  **More** as rows (Voice, Wallet, Transactions, Finish setting up,
  Running for you).
- **Chats lists** (`chat/chats.dart`, You's in `screens/you.dart`): "Chats"
  at 22; the grey search pill ("Search"); chips as pills; rows as
  WhatsApp's: 48 px faces 12 from the edge, the words 12 after them (a
  face with no photo its initials on its own colour, below), the time
  today, Yesterday, the weekday, then the short date in the phone's order
  (11/20/26; `chatTime`), never the long date; the head and the search
  fixed under the phone's bar, the pills and the chats scrolling beneath
  (founder, 2 December 2026),
  the name 17 medium, the line 15 grey, the time and the unread count in
  one green (`unreadGreen`, lime in the dark), what needs you in the same
  green (no orange); **Asks to link** one row (the hand, who asks, how
  many) opening its own page (since 26 December: each business's face and
  whole name, what they are to you, when they asked, Accept with Decline in
  words and ⋯ at the end; what accepting means, or who answers, said once
  under them); **Waiting for an answer** and **Businesses on Taskiem** (a
  search) are the same rows (`LinkSection`), their state in quiet grey words,
  Request link and Send request in green ones; section names as
  small grey labels ("Customers · 1 waiting"); the chips' edge 16 from the
  screen's, under the search box's (`chatChipsPadding`).
- **Chats on You** (11 December 2026, the founder's drawing: "the customer
  chat list doesn't look and behave like that of the business chat list;
  the scrolling too scrolls the search"): built from the business list's
  own parts (`ChatsHead`, `ChatsSearch`, `ChatRowsCard`, `ChatRow`).
  "Chats" with the person's name under it, the search button (the full
  search: people, groups and starred messages, `PeopleSearchScreen`), ⋯
  and + New chat; the search box under it. Both stay put; only the chips
  and the list scroll, and a pull reads it again. Typing narrows the list
  in place (each word begins a word of a chat's name or its last line,
  `matchWords`); words no chat has show "No chat matches" and a row
  searching people, groups and messages for them. Chips: All, Unread,
  **Businesses** (only chats with businesses), Archived. The pinned Taskiem
  row first, as the business list draws its own. Rows two lines: the
  name, a small green shield right after a checked business's name
  (`ChatRow(shield: true)`; its trust words said to a screen reader, never
  written), the time; then the last line (or typing…) and the unread
  count. No Business or Group pill, no trust line. Invitations, Message
  requests, contacts found, the notices, Show more, Start something and
  Your businesses stay; while typing only the chats show.
- **Settings** (`YouSettingsScreen`): you as WhatsApp's profile row (the
  64 px face, the name, the phone, Add a photo as a green link, the QR at
  the end); rows with one short line or none; Sign out and Delete your
  account in red (`TkListRow(danger: true)`).

## The kit (`lib/kit/mobile.dart`)

| Part | What it is |
| --- | --- |
| `TkScreen` | The head on the page's colour: the back arrow (or nothing on a tab), the title (22 on a tab, 20 on a page), plain grey icon buttons at its end; what stays under the head (chips); the parts, rising in one after another. No description paragraph |
| `TkHeadButton` | A plain grey icon in the head (Download on Money); `primary` keeps a pine round (New) |
| `TkChips` | Pills across, scrolling sideways, the one on tinted green (Money's period); a few short ones only: a long list of choices is Filters |
| `TkFilterBar`, `pickFilters` | Filters (`lib/kit/filters.dart`): the Filters button with how many are on, the ones chosen as chips with ✕ under it, and Clear; the sheet of every choice as rows with an icon and a tick, several at once, Clear all and the main button |
| `TkSummary` | The pine card: a label, the figure (30) counting up, the figures beside it, a line under them |
| `TkSection` | A small grey label, an amber count of what waits, "See all", and its rows flat on the page, a hairline under the words |
| `TkListRow` | One row: a grey line icon (a place to go) or a grey round (initials or an icon, an amber dot when it waits), the title (16.5) and a grey line under it (14), the amount and its status at the end; `danger:` red |
| `TkTiles` | Shortcuts: a 52 px grey square with the icon, its word under it, a count on one where something waits |
| `TkSkeleton` | Shimmering rows while a section loads |
| `showTkToast`, `showTkTip` | The notice and the tip over a button (`lib/kit/notice.dart`): the dark pill above ("The notice and the tip") |
| `showTkArcMenu` | A round button's menu as round buttons in an arc (`lib/kit/arc_menu.dart`): the microphone's ("The mic's menu") and the Orders tab's + ("New order") |
| `TkPaperSheet` | A slip of paper that comes up over the chat, its head and strips kept, the rest scrolling (`lib/kit/paper_sheet.dart`): a tool's form ("A tool's form") |
| `TkFactTile`, `TkTileGrid`, `TkDoRow` | What is known of someone, as coloured tiles two across, dashed with Add when not known, and up to four buttons, a green icon over its word, nothing filled (`lib/kit/tiles.dart`): a Smarto's slip and New Smarto only |

## The Tools tray (25 December 2026)

The founder's choice of three drawings, for the Taskiem chat, then for a
business's conversation ("In a business's chat", below). `ToolsTray` and
`ToolsFind` in `chat/tools_tray.dart`, its colours `TkTrayLook` in
`theme/look.dart`.

- **Where.** Under the message box, where the keyboard sits: the box moves
  up, the chat stays in view and in use. A press on the chat, a pull down, the
  button, or the phone's back puts it away.
- **What.** Eight tools to a page (four across), swiped sideways; 60 px
  rounded squares, a tinted line icon in its kind's colour (selling green,
  goods orange, money blue, work purple, yours teal, asking pine), the name
  under it. Dots when a tab has more than one page.
- **Three words** under them: **Tools**; **Yours**, the business's own tools
  and pinned pages (not there with none); **Ask Taskiem**, the topics. A
  topic opens its choices inside the tray, its arrow back to the topics. It
  opens on the tab used last.
- **Order.** The two used last first, then a school's own or a staff
  member's (Clock in, Clock out, Handover), then the rest as `_drawn` lists
  them. None moves while the tray is open.
- **At the corner**, how many need a look (99+ at most), or a short word
  ("Busy"); a grey "!" when its list did not load. What the number is of is
  said to a screen reader and seen in the tool.
- **"/" and a word**: what it finds in one row over the box, the keyboard
  staying up.
- **Large text**: the names on a page one size, never cut; the tray at most
  56% of the screen, its pages scrolling when they need more.
- **Motion**, once and then still: the keyboard and the tray give way to
  each other with the box never dipping (`KeyboardRoom.heightOf`); the tiles
  rise in a wave from the top left, their counts popping after; the pill, the
  dots and a small lag between columns follow the finger; a tile gives under a
  press and springs back; the tools button's squares turn a quarter; found
  tools slide together as others go. Nothing repeats. Motion turned down on
  the phone: all of it simply there.

**In a business's chat** the same tray, with other words (`TrayTrade`):

- **Buying**: Their shop, Your orders, Bills, Make an offer, Book.
  **Selling**: Orders, Invoices, Invoice them, Price lists. **Ask Taskiem**:
  the topics, what is done there told in a sheet and left in the chat as a
  note only we see. Each tool on the checks it had (Make an offer when we buy
  from them, Book when they offer services). None moves: they all fit a page.
- **It opens** on Buying for a supplier (or one who is both), on Selling for a
  customer; on Ask Taskiem when that was used last.
- **The line on top** follows the tab: "You owe ₦450,000" under Buying, "They
  owe you ₦61,500" under Selling, or "nothing"; pressed anywhere, it opens the
  Statement, which has no tile of its own ("/st" finds it). What is overdue is
  not on it: the count on Invoices, and the statement, say so. A total too
  long is short ("₦1.23bn"), never on two lines. Not read, it says "What is
  owed each way" and still opens. One without `invoice.read` has no line.
- **One height** for its three tabs, so the box stays where it is as they are
  swiped.

## Paper slips (25 December 2026)

The founder chose paper for the cards of the Taskiem chat: a chat people
stay in all day, so clean, small and a little fun; no large buttons, no
green cards, nothing like a dashboard. Built for a payment that came in,
one not matched, who owes you, someone paid, an overdue invoice, an
expense, what you spent, a leak, and a payment ready to send; then (26
December) for a bank account read from a message, a payment sent or paid to
you, approvals, a shop order, the other alerts, today's orders, a sale,
items running low and a reorder, a payroll, and adding someone to it, and
the same day for a payslip, the menu and its forms, questions with choices,
the things a message names, and a made tool's answers. Last
week's money and the sales chart keep their cards.

- **The parts** (`kit/slip.dart`; colours `TkPaperLook.of(context)`): a
  slip 304 wide, two parts joined at a seam (`TkSlip(under:, joined:)`:
  nothing, "?" while asked, a tick when it is so); torn at the foot when it
  is a receipt; on a pile when it counts others; a page of a book with
  holes and a margin for a list of debts (`TkBookPage`); an empty dashed
  place for what is not known yet (`TkSlipPlace`); a sticky note for a
  suggestion (`TkSlipNote`); a ticket on a rail for the day's orders, a
  bar of how many are where over its lines, a dot of the bar's colour before
  each (`TkSlipRail`, `TkSlipBar`, `TkSlipLine(dot:)`); how far an order is
  (`TkSlipSteps`); approvals given, as ticks (`TkSlipTicks`); a photo as a
  print (`TkSlipPrint`); how full an item is (`TkSlipLeft`).
- **Answers are words** at the slip's foot (`TkSlipAnswers`), the one meant
  in green at the right, never filled; each with 48 to press. Four are two
  and two (`TkSlipPairs`). Only **Change** the account to pay is a small
  pale green button (`TkSlipChip`), so that it is not missed.
- **What became of it is a stamp** (`TkStamp`): Saved, Paid, Overdue,
  Recovered, Undone. The figure stays where it was.
- **Motion**: a slip closes up as its answers go, the tick pops onto the
  seam, a stamp lands, a ring is drawn. Only when it happens in front of
  you, not when the chat is opened; none with the phone's motion off.
- **Large text**: a value too wide for its line goes under it, an amount
  under its name; nothing is broken or cut.
- **The menu** (`MenuCard` with an `id`, the chat's own; the tray, Today and
  a sheet keep theirs) is a page of a book: the topics two to a line, each
  icon in its kind's colour (`topicInk`), or a topic's rows, "All topics"
  and "All 6 for Riders" at its foot. The rest open in place ("Show fewer"),
  no sheet. An action that asks something asks it there too
  (`ActionFormSlip`, sharing `_ActionForm` with the sheet): questions over
  dotted lines, Cancel back to the menu. Done, a small line ("Riders · You
  chose Add a rider", `TkSlipDone`); the tip a sticky note. The page turned
  to and what is typed are kept while the reader scrolls away.
- **A question with choices** (`_ReplySlip`, `chat/taskiem.dart`): each
  choice a strip to tear off (`TkSlip(strips:)`, `TkSlipChoice`), an amount
  at its end; a yes and a no are words at the foot (`TkSlipYesNo`).
  Answered, the one chosen is ticked, the rest faint.
- **What a message names** (`RefSlips`, `chat/ref_card.dart`): clipped under
  the bubble, not in it, a row each on one slip; one pressed opens as its
  own slip, with Open, Give this to… and what is to be done. A linked
  business's chat keeps `RefCard`.
- **A made tool's answer** (`MadeAnswerCard`): a torn receipt, a list a page
  of a book, a failure a slip with a red stamp. **A payslip**: its month,
  what is paid, earned and taken off, Open the payslip.
- **Smartos** (`SmartoChatCard`, `chat/smarto_card.dart`): all of them a page
  of an address book, a face and what each holds, New Smarto in words at its
  foot; one is a slip with its coloured tiles, and Pay, Airtime, Deliver and
  Invoice under the seam, a green icon over each word (`TkDoRow`). One
  removed, none yet, and a new one are small slips. Their sheets are open
  ones (`showTkOpenSheet`), what is wrong said over the button and gone as it
  is put right.
- **Where things went**: × on an overdue invoice is **Not now**; Match on
  each invoice is the ticket itself; the spending bars are receipt lines.
  × on an order alert is **Later** (the founder, 26 December); items running
  low keep their ×. A payroll's card is pressed to open the payroll ("›" by
  its name). "Needs you" is a small centred line over the alerts, as a day
  is in a chat.

### In a business's chat (26 December 2026)

The founder chose the same paper for what passes between two linked
businesses: orders and deliveries, an offer and its counters, bills, an
account to transfer to, receipts, credit notes, a payment they say they
made, a product mentioned and an account to pay. A customer's chat draws the
transfer account, receipts, credit notes and claims the same way.

- **One slip** (`DocSlip`, `chat/doc_slip.dart`): its kind and number, the
  time at the top's end (it was at the foot), the figure, the state as a
  stamp, what happened, then its steps as dots on a line. View order (or
  delivery, invoice) is under the seam, beside its answers where they fit one
  line, else a row of its own with "›".
- **An offer** (`DealSlip`): each price so far a dotted line, the newest in
  ink; when it lapses, until it is agreed. **Counter** opens its two lines on
  the slip itself, Back and Send counter in the answers' place. "Keep this
  price for them" is one line, pressed to choose.
- **A delivery** keeps its next step (Picked up, Arrived, Delivered) on its
  slip after one of ours, which is a small line under it.
- **An account to transfer to**: while the number is asked for, a small slip
  with the amount; then bank, number and name, each with Copy; the last five
  minutes amber, the stamp "Expiring"; paid, a torn receipt with Pay the next
  one. A business's own bank account slides out under the invoice.
- **Clipped under the message**: a product or service it mentions (its
  Order; what is left of ours) and Pay this account (name, bank and amount;
  Add to the list; "Paid ₦45,000 on 3 Nov" with Pay again).
- **What came in while you look** keeps what was opened or typed in it when
  the chat is drawn again (`MessageArrive`).

### In a customer's chat, and between people (26 December 2026)

The founder chose the same paper for the nine cards left: a customer's order,
rating, invoice and booking, what a customer says by voice, and in people's
chats a business shared, a share of a bill, a saved thing or a place, and an
order made together. A booking also has its day as a page of a calendar.

- **Every one** (`DoorCard`, `RateCard`, `PeopleCardView`, `SavedCardView`,
  `PlaceSlip`): the kind and number, the time and ticks at the top's end (they
  were at the foot), the figure or the name large, the state as a stamp, and
  every button as words under the seam (`TkSlipStub`, rows with a hairline
  between). What a message answers, and Forwarded, are on the slip.
- **A state too long for a stamp** is short there and whole in the words
  under it: "Waiting", "Waiting for them to accept".
- **An order**: its steps as dots on a line, hollow until they accept. **Call**
  is **Call Bayo**, at the foot beside View order; Rate your order takes its
  place once delivered, then "You rated it" with the stars, which pop in.
  "Invoiced as INV-0007 · Paid" is a row of its own.
- **An invoice**: what is due, and once some is paid a thin bar with "₦18,000
  of ₦30,000 paid"; the ways to pay on one row, View invoice (it was "See the
  invoice" on a paid one) and I paid another way on the next.
- **A booking**: `TkCalendarPage` (the month on red, the day, the weekday),
  the service, When and Price on dotted lines. On one made already Book is
  **Book again**. A line that is not a day is shown as it is, no calendar.
- **An order to confirm** is clipped under the message: Confirm, Confirm and
  pay; or each shop with its address and Choose, the whole row pressed.
- **By voice**: an order or a promise in their words is clipped under the
  voice note, a dotted line for each thing or day. The answer at once is a
  slip; "Sent to …: they answer this one themselves" a small line.
- **A share**: the account number large and in groups, **Copy number** beside
  it (not on your own). **A saved thing** is folded to its name; pressed, its
  details each with Copy. In a linked business's chat it is clipped under the
  message, no longer inside it.

### The order read from their message (26 December 2026)

What Taskiem read from a customer's message, above the message box in their
chat (`chat/customer_orders.dart`). Two slips:

- **The small one, always there while an order is worked on.** What it comes
  to and how many items, its stamp (2 questions, Needs you, Ready to confirm,
  Waiting for them, Changed), then **one question at a time**, its answer right
  there: boxes to tick (a drink), a number or a price written on a line with
  **Set**, or, for a thing not in the products, **Pick the item**, **Add as a
  product**, **We don't sell it** in words. **Next** goes round what waits; an
  answer is ticked at once and the next question takes its place. Nothing left
  to answer: where it goes and how they pay, or why it still waits. Sent: "Sent
  to Chidi. Their yes confirms it" with a live dot. Torn off at its foot:
  **Drop**, **See the order**, and **Ask them** (questions wait) or **Confirm**,
  with **Send again** when it changed since it was sent. **Nothing on it yet**
  (Start an order; the founder, 27 December 2026): no warning, it says what to
  do. Its stamp is New, its line "Add items to the order", and **Add items**
  stands where See the order does: it opens what the business sells, and the
  whole order comes up with the one picked. See the order is back from the
  first item on.
- **The whole order**, up over the chat (`TkPaperSheet`), × to put it away:
  when, and the note to them, over the lines; each line its price on dots, what
  they wrote, how many between − and + (the number rolls), the bin; what waits
  answered on the line itself (what is written on one slip is on the other);
  Not sold here; Add an item; How they get it, with the shop to pick up from or
  the address, area and fee (**Save** once one is changed); How they pay; Items,
  Delivery, Total; why it waits and the same answers always in sight. It goes by
  itself once the order is asked, confirmed or dropped, here or by someone else.

A confirmed order leaves the chat's foot (the founder, 27 December 2026): it is
in Orders and in the customer's Sales. Only one that did not reach them stays,
a slip saying why in red, with **Send it again**. **Start an order**
is a small tab of paper with its +. With the keyboard up, or in large text, the
small slip scrolls in its half of the chat.

## A tool in the message box (25 December 2026)

The founder's choice, for the Taskiem chat and a business's: a tool pressed
in the tray (or found with "/") does not cover the chat. `HeldBox`,
`ToolFinds` in `chat/tool_in_box.dart`; what is held is
`ToolsController.held`, its words `find`; colours `TkTrayLook.held`.

- **The chip.** The tray goes down and the tool sits at the start of the
  message box, highlighted: its icon, its name, a small ×. Attach and Camera
  hide while it is there; the microphone stays.
- **The short list** over the box: the first few of the tool's list, how many
  there are, its Add ("New order" where we buy), and **See all**, the whole
  sheet as it was. Typing narrows it. Where something waits on someone
  (Invoices, Bills, Orders), those come first. A row opens as it did in the
  sheet; Sell's opens Sell with one of it on.
- **One of the business's own** that takes words (`takesWords`): "Say it in
  your own words", and send opens its form filled in. Over the box, "Or fill
  it in yourself" and **Open the form**.
- **What opens at once**, as before: a tool with nothing to find (Customers,
  Availability, Statement), a list with nothing in it, an own tool that asks
  for nothing.
- **It goes** with the ×, Delete with nothing typed after it, the phone's
  back, a press on the chat with nothing typed, a reply, an edit or a file
  chosen, and once what it was for is saved. It stays when an item was only
  looked at. The message being written is kept, and is back when it goes.
- **Room.** The list takes what the chat has over the box, scrolling when
  that is little (a small phone, large text, the keyboard up).
- **Motion**, once: the tile's icon glides from the tray to where the box
  comes to rest, its name coming in on the way; the list rises after it and
  its height follows what is found. Motion turned down: simply there.

## The message box (26 December 2026)

The founder's choices of three drawings each, for every chat that is typed
in, a business's replies to its customers among them.

- **One box, its tools inside it** (27 December 2026, as WhatsApp's). The
  tools button is the first thing in the oval, grey as Attach and the camera,
  before the words; only the round microphone or Send is outside. It opens
  what it always did, lit by a soft green round while the tools are up. A
  business's reply to its customer has its + there. As the words grow, the
  buttons stay by the last line. What rises from the words (a shortcut, the
  tools "/" finds) starts by them (`boxWordsAt`).
- What goes with the message sits inside the box, over its words, a hairline
  between them, never as a card above it: what it answers or the message
  being edited ("A quoted message", below, no hairline under it), the
  photo, document or voice note waiting (its name and size, **Remove** as a
  word), what the phone or the file refuses (in red), a link's card. It
  opens and closes as one; the words typed stay.
- **Recording** is one line in the box's place: a breathing red dot, how
  long, bars that follow the voice, **Cancel** and **Done** as words. Held,
  the microphone grows with the voice and follows the finger ("release to
  send, slide left to cancel"). With no level from the phone the bars only
  move on.
- **The list over the message box** ("@", "#", "/invoice …"; `TagPicker`,
  `TagBox`): paper with its kinds as index tabs, a row its name, dotted
  lines and its price, the first match under a highlighter (Enter picks
  it). "#" is a **Price list**, whose it is at its head. There is no
  search box: what is typed in the message box after the mark searches, and
  the box says faintly what may be typed ("its number", "from their price
  list"). "/" alone still opens the tools, on a small slip.
- **The shortcut.** A sentence that starts with words one of the business's
  tools says ("spent 4500 diesel"): those words are highlighted in the box
  and a small bubble rises from them, "Open Log an expense, filled in", with
  the words it would use (`MadeToolBubble`). Sent instead, the words go to
  the chat. It hides while a list, the tray or a held tool is there.
- **A tool's form** (`MadeToolSheet` on `TkPaperSheet`): a slip that comes up
  over the chat. `/expense` over its name and ×; the words to fill it from on
  a yellow note; each field on a line, the first amount large; a few short
  choices as boxes to tick; torn off under it, an owner's "Always ask before
  it runs" and **Next** or **Run it**, as a word. A field words just filled
  is highlighted for a moment. What it asks before it runs is a slip that
  comes up in its place: the amount, the rest on dotted lines, why it asks,
  **Change** and **Yes, run it**. With large text or on a short phone the
  switch and the reasons scroll with the rest, so the answers stay in sight.

## A quoted message (27 December 2026)

One panel (`QuotePanel`, `chat/quote.dart`), in the message box while it is
answered (`BoxQuote`) and in the bubble once it is sent, in every chat where
a message is answered.

- A soft panel, a shade under what it is on (`TkQuoteLook`), a straight bar
  down its left end, whose it is in the bar's colour, and two lines of what
  they said. In the box, a small × at its corner. No "Replying to" is
  written; a screen reader still says it.
- **Colours.** Yours is "You", in the green. Anyone else's is their own
  (`senderInk`: the same name, the same colour, and never the green), the
  one their name has over their messages in a group.
- **A photo** quoted shows its picture at the panel's end; a photo, a voice
  note and a file have a small icon before their line.
- "Editing message" is the same panel, with the words being edited.

## Small pop-ups

Built as drawn, 26 December 2026. Over a page, a sheet (`TkSheet`); over a
chat's card, a slip of paper (`TkPaperSheet`).

- **Message info.** The message itself on the chat's wallpaper, when it was
  sent or received, who read it and when, then each reaction with who gave it.
- **Forward to** (a linked business's chat): as sending anywhere, with search,
  round ticks, five at most, the message's words over **Send**; a refusal is
  said there and the page stays open.
- **Block**, under a request's ⋯: their face and how you trade over it, in red.
- **Ask to link.** How you trade as three rows with rings; Not now in words.
- **Confirm it is you.** What is being changed over the title, the six digits
  on lines, a wrong code said in red until it is typed again.
- **Download** (Money). The period under the title, one row for each file, and
  customers' names in Invoices as a switch, off at first.
- **About this page.** The page's name over it, its words, nothing else.
- **Sort, Search in** (tables). One row each, the one in use ticked.
- **Choose the rider.** Their face and areas, **Offer** in words; none yet
  says so and leads to Riders.
- **The order card's choices** (which item, add an item, delivery area, pick up
  from). A slip, each name and its price on dots, the chosen one ticked.
- **A business not linked**, from "@": a slip that says how you stand (Not
  linked with you, Waiting for their answer, They asked to link with you,
  Linked with you), their line, photos and words, and the answers torn off
  under it; what is pressed changes the slip in place.

## Motion

All of it stands still when the phone asks for less motion.

- **Tabs.** The tab opened fades in and slides a little from the side of the bar it was chosen toward; its icon grows into its pill.
- **The chats list.** Rows rise in one after another as it appears, a new chat slides in, and a chat that moves (a new message takes it to the top) glides to its place; a row gives a little when pressed.
- **Screens.** A pushed screen slides in from the right as the one under it drifts left (`TkRoute`), conversations included. Modals and sheets keep their own motion.
- **Pages.** A page's parts rise into place one after another (`TkEnter`). A figure counts up (`TkCountUp`). A share bar grows.
- **The chat:**
  - a new message rises and grows from its own side (`MessageArrive`);
  - a reaction pops in (`PopIn`);
  - a swiped bubble shows the reply arrow and springs back, with a tick of the phone at the point it replies;
  - the round jump button fades and grows in;
  - the recording dot breathes;
  - the Tools tray has its own ("The Tools tray");
  - the head's ⋯ menu grows from its button as it fades in.

## Sheets

In the app and the web chat alike (13 November 2026, the founder):

- **Pulled.** By its grab bar or head, a sheet pulled up takes the whole screen; pulled down from there, its own height; thrown down, or pulled past a third of its height, it closes; let go early, it springs back.
- **Back, one level at a time.** Back (and Esc on the web, the phone's own back in the app) comes back from the deepest step open inside first (a product's sizes to the product, a bill's "paid outside" to the bill: `TkSheetStep`, `useSheetStep`), then a row to its list, then from a tool's list to the tools panel. Close still closes the whole sheet.

## Direction B: Today, Money and Orders

> History: the look before calm (15 November to 1 December 2026). What
> each page holds and how it behaves still stands; its colours, squares,
> gradients and type are replaced by "The look" at the top.

Chosen with the founder, 15 November 2026, from three directions drawn as
mockups (a glowing money header, rings, a wallet of passes): the calm of
Apple's Health and Fitness pages. Two changes asked on the rings version:
**no goals** (a business sets no target; each page compares the business
with itself or says where things stand), and **a head of its own on each
page**, fitted to what the page holds.

Each page is: its head, a top card that answers "how is it going?",
highlight tiles two across, then grouped lists of what to do or where to
go. The accents are hand-written in `lib/theme/look.dart` (not generated
from the web's CSS) and mean the same on every page: lime is the page's
main figure, teal what moves along, orange what goes out or waits, red a
leak, blue what is on its way. Each has a graphic colour and an ink colour
for words that keeps 4.5:1 on a card.

| Page | Head | Top card |
| --- | --- | --- |
| Today | The greeting, the date and the business; the person's initials | Money in today counting up, its line through the day over a dashed usual day (the same weekday, the last four weeks, averaged hour by hour from `/v1/money/summary`), and how far ahead or behind that is at the same time of day. With no history, today's line alone. A shop without Money draws its paid orders |
| Money | "Money" small, the period's chips; then the net (money in less money out; "Kept" until 1 December 2026: "Net today", "Net in November") as the page's headline, set against an earlier stretch (a day against the same weekday a week before, this week and this month against last week's and last month's same days, last month against the month before, chosen dates against as many days before them) | Money in rising and money out dropping from one line, a pair a day (or an hour), on one scale; pressed, a pair's figures |
| Orders | "Orders" large; chips for All, Customers, Businesses, Suppliers when the person sees more than one | The open orders to the business in three stages, New, Getting ready, On the way (orders to suppliers: To answer, Sent, Coming), and the order that has waited longest, with Open |

The parts (`lib/kit/look.dart`):

| Part | What it is |
| --- | --- |
| `TkTopCard` | The part a page opens with: flat on the page (calm); `TkPineCard` for the one green card (Today's money in) |
| `TkEyebrow` | The small grey label over a figure (calm: sentence case; red for a leak or a failure; its accent only on the pine card), its icon, words at its end |
| `TkHighlight`, `TkHighlights` | A tile with an eyebrow, a figure, a line and an optional chart; two across, a wide one on its own row |
| `TkDayLine`, `TkChartKey` | A day's running total against a usual day's, and the key under a chart |
| `TkFlow` | Stages side by side with their counts and a dot for each order |
| `TkTrend` | Up, down or about the same, an arrow before the words |
| `TkSplitBar` | A whole in shares, one bar and its key |
| `TkFace` | Initials on their own colour, as WhatsApp's empty photo: a pale ground and a deep ink (light), a deep ground and a light ink (dark), chosen by the name so a person keeps it (`tkFaceTint`, `tkFaceTintsLight`/`Dark` in `lib/theme/look.dart`; the first three WhatsApp's teal, peach and tan) |

`TkScreen` takes a `head` in the title's place (Today) and a `compact` title
(Money); `TkListRow` takes `square:` for a place to go, drawn (calm) as a
grey line icon with no square.

### Matched to the mockup

Asked by the founder after the first build, 15 November 2026: the details
of the mockup, on every page away from the chat, not only these three.

Calm (1 December 2026) replaced these; as built now:

- **Type.** Inter only (`tkDisplay` is Inter semibold); titles 20–22,
  figures 30 at most.
- **Surfaces.** The page and its "cards" one colour (white, or #0B0D0C in
  the dark); a hairline under the words sets rows apart.
- **Spacing.** 18 px between a page's parts; section names small grey
  labels.
- **Rows.** A place to go has its grey line icon; a person or a business
  their letters on a grey round. A status keeps its stage's accent in its
  pill. "See all" in the accent.
- **Icons.** The mockup's own ("b-…", `theme/look_icons.dart`).
- **Switches.** Periods and kinds as pills apart, the chosen one tinted
  green; wider than the screen, they scroll.
- **The bottom bar.** Chats, Today, Wallet (Money until 1 December
  2026), Orders. The page's colour and a hairline; the open tab's icon on
  a green pill.
- **Tiles.** Today has the day's sales by hour, its best hour picked out;
  Orders the next booking and the busiest hour.

Left as they were, on purpose: words in an accent use its darker ink in
the light theme (the mockup's bright lime and teal are under 3:1 on
white); Money keeps its six periods and its bar chart keeps the picked
day's figures and "See the figures" for a screen reader; Orders has no
"Delivered" stage (a customer's order keeps no time it was delivered) and
no search or + in its head (the tab has neither yet).

### The wallet and transactions

Asked by the founder, 1 December 2026: the transactions page was "hidden
from plain sight" and did not look or behave "like a fintech transactions
listing page"; the wallet's balance was "difficult to view" and its
account details "relegated to the bottom of the page". Both are now drawn
as a phone bank (OPay, Moniepoint, Kuda) draws them, in the app's own
look.

**The wallet's card** (`TkBalanceCard`, `kit/balance.dart`), on pine in
both themes, white words, lime for what can be pressed:

```
┌──────────────────────────────────────────┐
│ 🏛 TASKIEM WALLET                         │
│ Available balance  👁                     │  ← the eye hides it (₦ ••••••),
│ ₦125,340.50                               │    remembered on this phone
│ Ledger ₦129,840.50 · Updated 09:58        │  ← the ledger only when it differs
│ ┌──────────────────────────────────────┐ │
│ │ Wema Bank · Ada's Kitchen            │ │
│ │ 9900 000 001               (⧉) (⇪)   │ │  ← Copy, Share ("Bank, number, name")
│ └──────────────────────────────────────┘ │
│   (+)        (➤)        (▣)        (⤓)    │  ← lime circles, pine icons
│ Add money    Send      Money     Statement│  ← Money: the Money page
└──────────────────────────────────────────┘
```

Send is dimmed for someone without `money.pay`. With large text the
actions wrap and Copy and Share go under the number. A business with no
wallet sees, in its place, a top card: "Open a Taskiem wallet" with
**Open a wallet** and **I have an account** (an owner where this Taskiem
offers it), "No wallet yet" with **Connect an account** (not offered), or
who to ask (anyone else). A business paid through another account
(Paystack…) sees that account's balance, when it says one, on the card.

**The Wallet is the bottom bar's tab** (the founder, 1 December 2026), in
Money's old place: Chats, Today, **Wallet** (the bank icon), Orders (or
School). It is the tab's home, with no Back: **Wallet** large; the card;
**Recent transactions** (the last eight of the wallet, as Transactions
draws them) with See all, the way to Transactions; **Your wallet**:
Withdraw to your bank and Automatic transfers (both set on the web),
Statement. Nothing of a period's figures: those are on Money. With no
wallet, the offer of one (above) in the card's place, then Recent
transactions. Someone with `table.read` and no `invoice.read` finds the
tab a **Go to** of Things we have only, as Money was. **Add money** is a
sheet: the bank, number and name as lines, "It arrives in a minute or
two" as a teal callout, **Copy** and **Share details**. Today's **Wallet**
button brings the tab to the front; Search finds it ("balance"), pushed.

**Money** is pushed from the card's **Money** button ("‹ Money", Back to
Wallet): the period's chips (now in the page, not pinned under the head)
and the period's figures as before (the **Net** headline with "Money in −
money out" small under it, the comparison, In and out, Leaks, To match,
Where it came from), Go to, Settings, In this period, Spending by label,
By channel, Riders; the head's download. No wallet card and no
Transactions row: both are the Wallet's. Today's money card, a tool's or
a menu's Money, Search ("money", "invoices", "net") and a link to
`/money`, `/invoices` or `/bills` open it (a link over the Wallet tab).

**Transactions** (`chat/transactions_page.dart`):

```
‹ Money                         (i) [⤓ Export]
Transactions
┌ 🔍 Name, reference or amount ────────────┐   ← stays in view
[≡ Filters ②]                          Clear
(This month ✕) (Taskiem wallet ✕)
┌MONEY IN──┐┌MONEY OUT─┐┌NET───────┐
│+₦217,345 ││−₦3,456   ││+₦213,889 │
│Successful││₦375 fees ││7 transact│
└──────────┘└──────────┘└──────────┘
Today                               +₦37,345   ← the day's net
┌───────────────────────────────────────────┐
│ [↙] Bola Ade                    +₦25,000  │   ← money in in the lime's ink
│     09:00 · Payment · Taskiem w…  Successful│
│ [↗] Chidi Okafor                −₦45,000  │
│     07:10 · Paid out · …            Pending │
└───────────────────────────────────────────┘
```

The arrow's square is teal for money in, orange for out; an amber dot on
it when matching left it for a person ("To match" in the line). The pill
is the money's status: Successful (lime), Pending (orange), Failed (red),
Reversed (grey). It opens on all time and loads more as it is scrolled.
**Filters** opens a sheet: Date as wrapping pills (`TkChoiceChips`: All
time, Today, This week, This month, Last month) and From and To pickers
(a date picked makes the range its own), Type and Status as pills,
Account as rows with ticks, Matched as pills; **Clear all** and
**Apply**. **Export** opens a sheet: the period as pills, the filters on
as a line, PDF statement or CSV spreadsheet as rows with ticks, **Share
the statement** (or **Share the CSV**). Nothing found says the filters
("Last month · Cash") with **Clear filters**.

**One transaction**: on its top card the arrow in a soft circle, "Money
in", the amount large, the status pill, the date and time; Details with
the reference first, **Copy reference** and **Share receipt**; What it
paid for and What happened as before.

**Today** has **Wallet** and **Transactions** as two buttons under its
money card; **Search** finds both ("balance", "transactions") under
Pages.

### Invoices and bills

Drawn and agreed with the founder, 15 November 2026, in the same look.

- **The head of a pushed page** (calm): one row, the back arrow, the title
  at 20, the buttons at its end (`titleSize` is kept but no longer draws a
  second, large title).
- **Invoices.** The filters, the owed ones first (All, Sent, Part-paid,
  Overdue, Paid, Draft, Recorded, Notebook debts, Void). On All, a top card
  of what customers still owe, split into not due yet and overdue, and the
  payments waiting to be matched with Match; then the invoices grouped:
  overdue, waiting for payment, drafts, paid, void. Statuses: overdue red,
  part-paid orange, sent blue, paid lime, draft and void grey.
- **One invoice.** Its number as the title; Share (once its page is known)
  and ⋯ (Edit, Void) in the head. The top card: what is left large, how much
  is paid as a bar, and the next step (Send, Send again, Its page). Then the
  customer on one card with Call and Email, the lines with their total, and
  the rest as before.
- **Bills** (also from Money's "Go to"). A top card of what is left to pay,
  the week ahead as bars of what falls due each day (what is late counted
  today), and the next bill with Pay; then to pay, by due date, and paid.
  Statuses: late red, due within two days or queried orange, being paid
  violet, paid lime.
- **One bill.** The top card: what is left, how much is paid, and Pay from
  Taskiem with what happens next under it. The supplier's account read out
  in groups, with Copy; the lines; paid outside Taskiem and a query as a
  short list; the messages.

### Stock and supplies

Drawn and agreed with the founder, 15 November 2026, keeping the split: the
orders to suppliers leave the Stock screen for one of their own, Supplies.

- **Stock.** A top card of today's sales: the total, how it was paid, bars
  by the hour, Record a sale, and the terminal's sales nobody explained.
  Tiles: what is low (opens Supplies), the stock at cost, the last shelf
  count and what went missing. Running low, each item with a bar of what is
  left against its level, and Order them. One row to Supplies (how many are
  open, how many need you). The terminal's sales to say, today's sales,
  What you count (a row opens Record stock, Change, History), the counts
  and every change.
- **What you count** (S2, 22 November 2026; [what a business
  buys](what-a-business-buys.md) §4.5). Its head, the filter All, Sold,
  Not sold as `TkChips` under it, then the stock items on one panel: each
  a row with its letters, its count and unit at the end, a Low pill and a
  level bar, and under its name what it is **Sold as** (a product using
  more than one a sale says so: "Malt, pack of 6 (6 a sale)") or **Not
  sold**, then its cost, levels and supplier. A product's sizes and
  colours are one row with their count together, and each size a tag row
  under it ("Of Ankara shirt"). The head's + is **Add something to
  count**, a form sheet that asks **Do you sell it?** first (two radio
  rows), then the name, how many and the unit, the selling price only
  for Yes, and the cost, levels and supplier.
- **Counted by**, on a product's sheet, a form row above In stock: its
  stock item, how many a sale uses and its count, with Change opening a
  form sheet (the stock item as a pick box over `pickOneOf`, how many a
  sale uses, Count by none in red). A product in sizes and colours says
  why it cannot be chosen there.
- **Supplies** (from Stock and from Orders' "To suppliers"). Open, Received
  or Cancelled. A top card of what is on order and still owed, the orders as
  a flow (draft, sent, confirmed, coming in; violet, blue, teal, orange),
  and Order what is low. Those that need you first, then those on the way;
  each order keeps its buttons under its row.
- **Suppliers.** Current or Retired. A top card of what you owe, bills from
  linked suppliers and unpaid orders apart. Each supplier with what is open
  and what you owe, On Taskiem when linked; a row opens Change, Prices,
  Statement, On Taskiem, Send the link again, Retire. The approval limit
  and the delivery address stay as cards to fill in.
- **One order to a supplier.** Its total and what to do now (say what came,
  answer their change, confirm their draft), how far it has gone (sent,
  confirmed, delivered, received), All came or Not all came; the supplier on
  one card with what they last said; the lines with their amounts and the
  total; Cancel as a row.
- **The question on a purchase line** (U2a, 22 November 2026; [what a
  business buys](what-a-business-buys.md) §6; `chat/treat_line.dart`). A
  card per line: "**Sewing machine** from **Singer Ltd**", then "How should
  we treat it?" muted; Just record it, Add to stock and Keep track of it as
  choice rows (`TkListRow(chevron: false)` with an icon square and the
  tick, `TkTick`, at the end; radios until the PR review of 23 November),
  each with a short line; once confirmed the card shuts to its few words; for Add
  to stock a pick box of the stock item (`pickOneOf`, Make a new one first,
  which opens a form sheet asking **Do you sell it?**); Label as a pick box.
  The label's sheet: a search box to type or pick, Make this label for a
  new name typed, Your labels by use, Suggested, and No label. A line
  remembered is one card in a few words ("Add to stock: Rice · Packaging")
  with Change, which opens it with **Remember for next time** as a switch;
  a line that came says "it came, so it stays". The cards stand on the
  ground under a heading (`TreatSection`), not on a panel. Tracking more
  than 50 asks in a sheet: "Put 500 nylon bags on Things we have, one row
  each?", Just record them or Put them on.
- **A line's mark** on an order to a supplier and on a bill (`LineMark`):
  under its name, To stock (teal, a box) or Things we have (violet, #) as a
  small pill, then its label, or Not labelled muted.
- **What you buy from them** (Suppliers, a supplier's row): their
  remembered items as rows, each with its treatment's square (recorded
  blue, stock teal, tracked violet) and "Keep track of it · Machines";
  a row opens a form sheet with the question, Save, and Forget in red.
- **Labels** (Money, under Settings, for those who manage money): a callout
  that renaming or merging changes reports, not records; the labels by use
  as rows with their letters; a row opens Rename and Merge into another
  label (`pickAction`), Merge asking which label (`pickOneOf`), then sure.
- **Things we have** (U3, 22 November 2026; [what a business
  buys](what-a-business-buys.md) §5.3; `chat/things_page.dart`), from
  Money's Go to (a violet # square). The head's + is **Add something we
  have**; chips Newest first and By label under it. A top card: "What we
  still have" in violet, the total at cost large, how many, and a split bar
  by label (three and Other). The rows have their letters, the label (or
  Not labelled), from whom and the day it came, the cost at the end, and a
  status pill only when no longer had. By label: a section per label with
  its total at the title's end. **Show those no longer had** is a small
  button under the list; they come in a section of their own.
- **One of Things we have**: its name as a 22 px title; a top card of what
  it cost, its status in the eyebrow's end, when it came and from whom (and
  when it was sold, broken… in the status's accent). **Status** as five
  radio rows (Have, Sold, Broken, Given away, Gone); **Details** (Label,
  Serial number, Warranty ends, Note) and **Where it came from** (From, the
  order, which opens, or Added by hand) as square-icon rows. Sold opens a
  form sheet: Sold for (optional), Paid in cash or by transfer once a price
  is typed; without `invoice.manage` a blue callout says a price is money
  in, and it is marked sold without one. Without `table.edit`, a lock
  callout and nothing pressable. A failed change is a toast.
- **Add something we have**: a form sheet (name, what it cost, when it
  came, from whom over `pickOneOf`, the label through the line's label
  sheet), then "If you have them" (serial, warranty ends, note).
- **H2 (24 November 2026):** Things we have has a search box (`TkSearchBox`)
  under the top card, the rows it finds in one section, and "Nothing
  matches" when none do; a row's **From** row is pressable for `table.edit`,
  opening `pickOneOf` of the suppliers with Not said first. Add something
  we have pre-selects the label suggested by its name, with "Suggested from
  its name" under the field until one is picked. Someone with `table.read`
  and no `invoice.read` finds the Wallet tab (and Money) a **Go to** of Things we have
  only, with a muted line that the money is for those who manage it. The
  Stock page has a section **Kept, not counted** with a Things we have row.
  On an order's question, Add to stock into a stock item counted in another
  unit shows a field "How many g is one bag?" under the stock item, its
  hint saying what it is counted in.
- **An order's tracked lines** link to their rows: under What you ordered
  (an order to a supplier) and on a bill, one row "On Things we have"
  opening the list of that order's rows.
- **Spending by label** (§5.4; `chat/spending.dart`). On Money, a section
  for the period after In this period: the split bar (Running costs, Bought
  to sell or make with, Bought to keep, with their amounts), then the
  three labels spent on most, See all opening the page. The page: month
  chips (This month and five before); a top card of profit (lime, red when
  under) with "Bought to keep left out", what made it, and the split bar
  in shares; tiles Running costs (orange), To sell or make with (teal) and
  a wide Bought to keep (violet, "left out of profit"); then By label, each
  with its amount and what of it was bought to sell or keep, Not labelled
  with a # tile.

### Cards in a conversation

Asked by the founder, 16 November 2026, for the app only, keeping the
bubbles: what a conversation shows for an order, an invoice, a product and a
tag.

- **An order or an invoice** stands free of the bubbles, on a card with its
  sender's corner tucked in: the kind and number small in capitals with its
  status as a pill (to pay or new lime, a counter orange, declined red), the
  amount large in Inter Tight, a line saying what happened, the deal's
  history, how far it has gone as dots on a line, its buttons (the main one
  pine, lime in the dark; the rest on the ground's colour), and "View order ›"
  as a row under a hairline.
- **A product** (`LiveCard`) sits above the words it came with, on its own
  card: its letters on a soft square (a clock for a service), its name large,
  its price, then your stock as a pill and Order.
- **A tag** in the words is a chip: a product's letters on a small square
  and its price, a business's letters on its face; a business opens its
  conversation.

A document named in the words (`RefCard`) is as it was. These six chat
screens no longer match the web's pictures; the parity test still builds and
drives them.


**An order card as it is now** (a busy day, phase 6, 17 December 2026;
the founder's drawing): an order card with `card.order` (both sides of a
person's chat with a business) is one card that moves through the
business's steps, never a message per step. The kicker "Order · P-NT5A5Y"
(the reference there, not again as a title), the pill the step's name as
the business calls it (`order.name`: Preparing, Ready, On the way,
Delivered, Collected, Waiting for them to accept; Declined or Cancelled in
the app's red, "Cancelled and refunded" and "Not paid in time" grey), the
figure, the items' line with "· paid" (or "₦4,000 paid") while it goes
ahead; then the steps as `TkStageBar(now:)` in parts, green as far as it
went, their names under the parts with the one it is at bold (a word that
cannot fit under its part puts them all on one line); none once declined or
cancelled. Under it, each a grey line: where it is ("Ready for pickup", "On
the way with Bayo"), each item taken off ("Parfait was sold out, ₦3,000
refunded" / "coming back"), "Usually ready in about 40 minutes"; on the
person's side once theirs to rate a filled "Rate your order" (the rate
sheet), then "You rated it" with the stars. The business's side shows the
same card, never Rate. Since 26 December 2026 it is a slip of paper ("Paper
slips", "In a customer's chat"): the same facts, the steps as dots, the
buttons as words.
A pickup accepted and not collected yet says where, under a dashed line:
the shop icon, "Pick up from Gina Peanut Plug", its address · open now, and
on the person's side Directions beside View order (it replaces the line
"Ready for pickup"). The business's slip in the Taskiem chat says "Tolu
doesn't know where to collect it" in orange, with Add address; and "Where
do customers collect?" is asked once as a slip (Pickup, ×, Add the
address): closed, it does not come back. Both open "Where customers
collect" (`PickupAddressSheet`, `chat/pickup_address.dart`).

### Cards in the Taskiem chat (10 December 2026)

From the website's chat demos, picked by the founder (eleven of them) and
built calm from the kit, light and dark in `mobile/test/looks/`. Each is a
card in the chat's card frame, drawn as the alert cards are, and kept in
the chat's history (a row with its kind, its text sealed with the member's
own key), so it is drawn again as it was when the chat is opened later;
what changed since (a payment, a match approved, a leak closed elsewhere)
is put on it when it is read. Buttons are `CardButton`s, states
`CardPill`s, a word after something is done `showTkToast`. The web draws
the same cards (`web/src/pages/Chat*Card.tsx`).

- **A sale** (`chat/sale_card.dart`, picture `sale-card`): a sale recorded
  from the chat's Sell sheet stays as a card: how it was paid (Cash,
  Transfer, On credit), the total, what was sold in one line ("3 Rice,
  25kg bag at ₦48,000 … and 2 more"), the items now at or under their
  reorder level ("3 left · you reorder at 5"), **See the sale** and **Send
  receipt** (its signed link from the phone's share menu; no number asked
  for or kept).
- **Low stock, grouped** (`chat/stock_card.dart`, `chat/alerts.dart`,
  pictures `taskiem-low-stock`, `taskiem-reorder-answer`): two or more
  low-stock alerts, and the answer to "stock", as one card: each item a
  row with how full it is, a product in sizes one row; one Reorder per
  supplier with all that supplier's items in the bag, On order as a pill
  once ordered; **Record stock in** opens the Stock page (the founder kept
  it: no counting in the chat) and **Not now** puts off every item on the
  card. Under "how many X" of a low item a linked supplier sells, the
  likely answers as `TkAnswers`.
- **An expense** (`chat/expense_card.dart`, pictures `expense-card`,
  `expense-card-saved`): a spend said in words ("spent 12,000 on diesel at
  Total"), as a torn receipt: the amount, For, At, Paid from and When;
  **Change** opens its form sheet, **Save** stamps it Saved, with **See it
  on Money**. **Spending** ("what did I spend this month?", picture
  `spending-card`): the total, a receipt line for each label, then what it
  bought (to sell or make with, to keep, running).
- **Money in** (`chat/money_in_card.dart`, pictures `chat-money-in-cards`,
  `chat-money-in-answered`, `chat-alert-may-be-for`,
  `chat-matched-message`, `chat-matched-undone`): a payment that came in,
  as a slip; the likely invoice or order is joined under it at a seam with
  "?", with No and "Yes, INV-0002"; with none, an empty dashed place, Later
  and **Which is it for?** (the match picker). The alert card lists the top
  invoices as small tickets in the empty place: the number, the customer
  masked, what is to pay, **Same amount** when it is; **pressing a ticket
  matches it**. The matched message right under its own card is one short
  slip ("INV-0002  It is now paid", Undo): the payment is not said twice.
  Answered, the card says what happened and has no buttons. A match that
  needs a second person (a school's fees over the cash limit) is "Sent for
  a second person to approve." and stays held until it is decided, then
  reads "Approved and matched to …" or "The match was not approved.".
  Money that matched by itself comes as a message with **Undo** (then
  "Match undone"), only when Settings › Money in says so (Show all money
  that matched by itself).
  **Many at once** (kept by the founder, 10 December): past five payments
  in ten minutes, one slip on a pile counts the rest ("3 more came in",
  "₦21,000 in all", "The last at 10:45") with **See them** (To match),
  rather than a card each.
- **The week's money** (`chat/money_week_card.dart`, pictures
  `money-week-card`, `money-week-sheet`): on Monday, last week's money In
  and Out as stat tiles (in light, green words on pale green and brown on
  pale orange; dark as the kit's), then invoices paid, fees, money not
  explained and leaks found as rows; a line, then **Statement (PDF)** and
  **Send to accountant** side by side as words. It keeps its card (the
  founder, 25 December 2026): not a slip. Send to accountant is a form sheet with the accountant (name and email, saved
  once in Money's settings, where Your accountant is a row) and the files
  with round ticks (Statement, Invoices, Money log, Accounting journal).
- **A leak** (`chat/leak_card.dart`, pictures `leak-card`,
  `leak-card-closed`, `leak-card-reopened`, `leak-recovered-sheet`): a
  leak Taskiem found, in Money's words, as a torn receipt: a fee above the
  agreed rate in its parts, the fee taken ringed in red (any other leak in
  its sentence), with Money's leak buttons: **Recovered** (how much came back, the leak's
  amount to start, and a note), **Written off**, **Not a leak** and
  **Assign to**. Closed, it says how, by whom and when ("₦150 came back ·
  closed by you, 10:16"), with Undo for 24 hours ("Leak reopened"). Past
  three from one look, one card counts the rest with **See the leaks**.
- **A customer's order** (`chat/page_order_card.dart`, pictures
  `page-order-new`, `page-order-accepted`, `page-order-riders`,
  `page-order-rider`, `page-order-self`, `page-order-no-riders`,
  `page-order-pickup`): one card an order, changing in place, asking only
  what comes next (`docs/spec/busy-day.md`, "One order card"). "Order ·
  AK-7QX4KD" with its state as a pill (orange: it waits for you or for an
  answer; blue: it is moving; green: done) and ⋯; the total at 22; one
  line of who, what, how it is paid and where; its steps (Paid, With
  rider, On the way, Delivered; three when the business takes it out, or
  it is collected); the rider's face, name and how far, with their time,
  and Call; one filled button and at most one other way in words. Live on
  the chat's stream; only those who handle orders get these cards.
- **An account sent alone** (`chat/account_card.dart`, pictures
  `account-card`, `account-card-saved`, `account-save-sheet`): "Account ·
  read from your message", the name checked with the bank ("GTBank ••6789
  · name checked with the bank"), **Pay** (Send money filled with it) and
  **Save as @francis** (a sheet with the name to call it by); saved, the
  Saved pill and how to pay it by name. The card never holds the number:
  Pay reads it from the server when tapped. Two saves at once keep one.
- **A voice note** (`chat/voice_note_card.dart`, pictures
  `taskiem-voice-note`, `taskiem-voice-note-deleted`): your voice note
  drawn with its bars and length, as a people chat draws one, and played
  while its recording is kept (the business's keeping time, with **Delete
  the recording** among the held message's actions); once gone, its
  length and the words. Taskiem's reply quotes what was heard at its top
  (Heard: "sold three rice cash").

### Notices (11 December 2026, redrawn 26 December 2026)

Drawn with the founder from a phone's picture of the Taskiem chat, where
each change was a fat oval with its tick on a line of its own and no time.
A change we made ourselves (a price, stock, an order's step: a diary line)
is a **notice**: a small quiet pill in the middle.

- **The box** (`DiaryLine`, `chat/cards.dart`; the web's `.tk-diary` in
  `web/src/kit.css` still has the box of 11 December, a tick and corners of
  8): corners of 17, centred, at most 92% of the thread's width, white
  (`TkPaperLook.pill`) with a 1 px soft shadow, words at 13.8. At the start of
  the first line a small coloured round says what it is (`DiaryMark`,
  `chat/diary_mark.dart`: a blue plane for something sent, an orange tag for a
  price, a teal bike on its way, a green home delivered, a red alert when it
  failed; a tick for what it does not know); a wrapped line starts under the
  words, not under the round. The time is small and muted right after the
  last word (`WordsThenTime`; "You, 20:59" is still what a screen reader
  hears). A new value after "→" is bold, and a fresh line
  lands lit in lime, as before. What a line adds (a fold's link, Try
  again, Add to saved) sits inside the box under its words. A payment's
  line (`PayDiaryLine`) is the same, with how it stands: Received
  in bold green, a failure in red. Add this account to @name is plain words
  under a hairline in it.
- **One order, one line** (`chat/diary_fold.dart`): the lines about one
  order (the server says which: a diary line's `order_ref` and
  `order_step`) are one line on a day, where its latest step is: "Order
  P-F8N6E3 is on its way · 20:59", with "3 steps · see them" under it in
  the accent. Tapped, the steps open inside the box, each with its time,
  the latest bold ("You accepted it", "Ready", "On its way"); "Hide the
  steps" folds them.
- **Close together, one line**: other changes next to one another, each
  within 5 minutes of the one before on one day, are one line, the newest,
  with "and 2 earlier changes" to unfold the rest, in the Taskiem chat as
  in a business chat (one code, `foldDiary` and `DiaryFold`). A business
  chat folds an order's cards (`doc: order`) by their reference too.
- **The words** (the server, `api/chat_changes.go`): the step with the
  order's reference, the buyer named once, on accepting: "You accepted
  order P-F8N6E3 from Ada's Kitchen", "Order P-F8N6E3 is ready", "Order
  P-F8N6E3 is on its way", "You delivered order P-F8N6E3". A decision on
  the shop's order workflow is the order's step ("You accepted order
  P-F8N6E3", "You declined order P-F8N6E3"); any other "You approved Pay
  Bayo Rice Mills", the workflow named only for a step with no name of its
  own.

### The approval card (11 December 2026)

An approval request sent on a chat app (Telegram, WhatsApp, Slack) is kept
in the Taskiem chat with the approval it asks for (its `approval`), and
drawn as a card in place of its raw words ("paid: false", "expires 12 Dec
19:59 UTC") (`ApprovalChatCard`, `chat/approval_card.dart`; the web's
`ChatApprovalCard.tsx`), picture `taskiem-approval-card`:

- a small grey question, "Approve this order?" ("Approve this?" for
  anything else), with its kind at the right ("Shop order", or the
  workflow's name);
- the title: the order's reference and customer ("P-F8N6E3 from Ada"), or
  the step's name; under it, muted, where it came from ("From your shop on
  Telegram");
- the order's lines with their amounts, Delivery, and a bold **Total**,
  figures tabular, between hairlines; anything else's approval its subject
  as label and value rows (`subjectWords`: labels in words, money in
  naira, Yes and No), never `key: value`;
- facts in words: **Not paid yet** in the warning's colour, "Only you can
  approve", "Expires tomorrow 19:59" (Lagos time; today, tomorrow, a
  weekday within the week, else the date);
- **Reject** (soft) and **Approve** (filled), side by side
  (`TkButtonRow`), deciding at once (POST /v1/approvals/{run}/{step}; the
  phone's passkey where the approval asks for one). Decided, the buttons
  give way in place to "✓ You approved this" or "You rejected this";
  decided by someone else or expired, "No longer waiting for you";
- its time at the foot.

The chat apps' own text says the expiry in Lagos time too ("This request
expires 12 Dec 20:59.").

**One card, closed everywhere (16 December 2026).** An approval goes to
every chat app the approver linked, and each send is kept in their Taskiem
chat; the card is drawn once: on the first of them their history keeps
(`attachApprovalCards`, `api/chat_approval_card.go`), and on none where the
order's page order card already carries it (the decide step). Every other
send, and any resend ("approvals"), reads as a plain line, "Sent to
Telegram"; rows kept before this read by the same rule (nothing is
migrated). The app and the web draw one card per approval too, as a
guard. Each send is kept with the platform's id of its message
(`approval_messages`, migration 01505); once the approval is decided
anywhere (the app, the web, a button on Telegram, WhatsApp or Slack), or
expires or is cancelled, each message says so, once (`api/approval_closed.go`,
right after a decision made in Taskiem and on the notifier's tick for the
rest): on Telegram and Slack it is changed in place to its title and
"Accepted by Ada, 14:02." (Declined, Approved, Rejected; "This request is
closed." with no decision), its buttons taken away; on WhatsApp, which
cannot change a message, a short reply to the request says it (the alert
template outside the window), except to the person who pressed it there.

### One order

Drawn and agreed with the founder, 16 November 2026: the screens behind a
row on Orders, and the two the chat's Orders sheet opens.

- **A customer's order.** The top card: its status in its stage's colour
  (new and waiting orange, accepted teal, with a rider blue, completed lime,
  a refund due red), the total, how it is paid, and its steps with their
  times (ordered, accepted, with the rider, delivered or done). Its rider
  inside the card, with Call, how far they got and Take it back; before one
  has it, Offer to a free rider and Choose the rider. A refund due takes the
  card's words and buttons; new prices, theirs. The customer on one card with
  Call, WhatsApp, Map and Email, or Show customer's details when they are
  hidden. Then what they ordered, the money matched to it (Undo the match on
  its row), and the note, fulfilment, who decided and the workflow as rows.
- **A booking.** Its day (Today, Tomorrow or the date) and time large, the
  service and its hours, the price and when it was booked as two small
  tiles, Move and Cancel.
- **An order from a business.** What it needs from you ("New · answer
  them", "They ask to cancel", "Not all came, they say"), the total, what
  it is and when it is invoiced, its five steps, and the steps its status
  allows as buttons; past their credit limit as a callout that opens their
  statement. Each line says which of your items it is and how many you
  have. The invoice and the delivery as rows.
- **In the Orders sheet.** An order from a business takes the same top
  card. A rider's delivery: what to do now, the fee and payment at the door,
  the route from pick-up to drop-off with a map on each, its steps; the
  customer with Call; the photo the business asks for. The sheet's body is
  the page's ground, so its cards stand out.
- **Large text.** With text half as large again or more, a top card's
  buttons go one under another, its steps down the card, and a callout's
  button under its words.
- **Asked after comparing with the mockup** (16 November 2026): the head's ⋯
  on a customer's order holds Take it back while a rider has it (it shows
  only then); Show customer's details has an eye, Move a calendar; the
  business's card has Message, which opens its conversation. Figures and
  amounts are set in tabular figures, as the mockup's are; a phone number
  is grouped to read ("0803 412 7821"). The fonts are the mockup's own
  (Inter 4.001, Inter Tight 3.004); compared at the mockup's 340 px width,
  sizes and weights match.

### Team, riders and tables

Drawn and agreed with the founder, 16 November 2026, in the same look.

- **Team** (was Staff). "In today" large, as a count of the staff, and
  everyone's face in a row with a dot of their day: in (lime, the time they
  said in), late (orange), gone (teal) or off (grey). One late person is
  called out with Call. Tiles: the tasks open and late (opens Tasks) and
  the people invited. Then the staff, each with their role and their day,
  and the invitations with Send again (pressed: Send again or Cancel).
- **One person.** Today, this week or this month: the hours worked, the
  shifts and time keeping, and this week's days with the late and missed
  ones marked. Three tiles: sales (and orders), tasks, the till at
  handover. Call and WhatsApp; their job, hours and pay (for your
  records), each opening Change; Remove from the business here, not on the
  list. ⋯ holds Change.
- **Tasks.** Yours, everyone's and repeating, as a switch. Done, open and
  late as one bar; the late first, then open, sent back, and done struck
  through. Each task has its one button (Done, I'll do it, or Remind on a
  late one); pressed, the rest: Can't, Remind, Give to someone else, Call
  off, See the photo.
- **Riders.** Current or retired. "Free now" large and each rider's face:
  free, busy till a time, off, on leave. The link for riders with Share
  (Copy, or WhatsApp). Pay riders as a row with what is due and the cash
  owed. Each rider on one line (areas, fee, how Taskiem reaches them, their
  rating); pressed: Change, Send the link again, Retire. Areas and fees.
- **Pay riders.** What is due now, Pay riders now and Weekly pay; each
  rider's cash owed as a callout with Handed in. Each rider's amount, Add
  bank where none (pressed: add or change it); recent payouts, a pending
  one pressed to mark it not paid.
- **Tables.** Tiles two across: an icon, the name, its rows, what it is
  for; the money log says it is kept by Taskiem. **One table:** the search,
  Search in and Sort, the page with round Previous and Next, and each row a
  card: the first column large, a phone or email under it, three more by
  their labels (a status in its colour); + adds a row, ⋯ holds Export,
  Import and Delete table. The Tables tool in the chat keeps its list.

### The chat

Drawn and agreed with the founder, 16 November 2026: the chat leaves the web
chat's look for the app's own, as sleek as WhatsApp and Telegram. Its tools
were drawn the day before. These screens are no longer compared with the
web's pictures (the parity test still builds and drives them).

- **Colours: WhatsApp's, as the web chat's** (the founder, 20 November
  2026, after living with the pine bubbles from the 16th). The chat's
  tokens are the web's (`tkAppLight`, `tkAppDark` in `theme.dart` are
  `tkLight`, `tkDark`): the warm wallpaper with its doodles (#EFEAE2;
  #0E1512 in the dark), their bubbles white (#1F2A26 in the dark), yours
  light green (#D9FDD3; #0F4A37 in the dark) with the theme's own dark
  words, names and quotes, read ticks blue. Only the colours went back:
  the shapes, the head, the list and the tools below stay the app's own,
  so these screens are still not compared with the web's pictures. The
  tokens have a `copyWith` (generated) and `TkTheme.recolour` gives a part
  of a screen colours of its own (a sheet's boxes).
- **The wallpaper** (the founder, 20 November 2026): as WhatsApp's, a
  texture of tiny doodles packed close, but of where business meets chat:
  76 kinds (bubbles and ticks, a shop front, a POS, ₦, a receipt, an
  invoice, a parcel, a keke, a danfo, an okada, a pot of jollof, a market
  stall, a sewing machine, …), about 240 on a 400 px tile that repeats
  without a seam. Drawn by `tools/chatwallpaper` (`go run
  ./tools/chatwallpaper`; a test fails when its files are stale) into
  `web/public/chat/wallpaper-light.svg`, `-dark.svg` (the lines in each
  theme's `--chat-doodle`) and `mobile/assets/chat/wallpaper.svg` (black,
  tinted with `chatDoodle` by `WallpaperBox`). Web and app the same.
- **The conversation.** The head on a bar of its own, as WhatsApp's (the
  founder, 21 November 2026): white (`panel`; its dark in the dark, as the
  web's `.chat-head`), apart from the wallpaper, under the phone's status
  bar too. Back, the face, the name in Inter Tight, who they are or
  "typing…" in lime; Search and ⋯ as plain icons, no circles; a hairline
  under it. The face and the name pressed together open who this is (a
  business's profile, a person's or a group's info; a customer's chat and
  Taskiem's have none), as WhatsApp's; ⋯ still has it too. Bubbles 20 px round; a run from one side
  tucks one corner, at its end. A quote with a lime bar and the sender's
  name; reactions as pills on the card's colour; the day and "unread" as
  pills; a voice note with a lime play button and bars that fill as it
  plays; three dots in a bubble while they type. Replying: the line on a
  card with a round ×.
- **Holding a message** (the founder, 25 November 2026: "as WhatsApp on a
  phone"; the old menu's card of actions lay over the reactions on a long
  message). A message held is selected: its row tinted across the thread
  (`TkLook.chatPicked`), the head turned into the selection's bar: ✕ and
  how many, then Reply, Star, Delete and Forward as plain icons and ⋮ for
  the rest (Copy, Edit, Message info, Save as…, a photo's reading, Who
  reacted). The reactions float on their own just over the one held (under
  it with no room above), kept on the screen over a message taller than
  it, and follow it as the thread moves; "+" opens every emoji in their
  place. A tap on another message adds it or takes it away; with several,
  only Star, Delete, Forward and Copy (their words in order), and Delete
  for everyone only when each may be. Back, ✕, the last one let go or
  anything done ends it. Built from `MessageSelection`, `SelectionHead`
  and `SelectionScope` (`lib/chat/menu.dart`) with `ThreadView(selection:)`.
- **The thread** is a list built lazily, as WhatsApp's (the founder, 25
  November 2026: it flickered as it opened): anchored where it opens (the
  newest at the bottom, the first unread 40 px under the top, a message
  looked for in the middle), placed in its first frame, only what is near
  the view built; older pages land above and new messages below without
  moving the view, followed only at the bottom. A thread shorter than the
  screen stands at its top, as the web's.
- **The chats list.** "Chats" large with the business under it; ⋯ and + (Find
  a business, which no longer floats over the rows) round in the head. The
  search on a card; All, Unread, Starred, Archived as the switch.
  Taskiem's conversation on its own card, what needs you as an orange
  count. A business asking to link on a card with an orange capsule, Accept,
  Decline, and Block under ⋯. The chats on one card, faces on their
  gradients, the time lime when unread, read ticks lime, the count a pine
  pill (grey when muted). Customers with their own heading and count.
- **The tools.** The panel floats as a card on the ground; each tool on its
  accent's square (selling and money lime, products and orders teal, stock
  and bills orange, invoices and price lists blue, services and tables
  violet) with its count as a capsule. A tool's sheet on the ground: round
  Back and Close on the card's colour, the title in Inter Tight, the search
  on a card, filters as the switch, the rows on one card. Sell and Order:
  − and + round on a soft track, lime once picked; the total a pine bar.
- **Your tools** (made tools M1, 22 November 2026): the business's own
  tools follow the built-in tiles under a small "Your tools" heading, in
  the same tiles. A tool's sheet is a `TkFormSheet` (`/command` over its
  name); Yes is a second step of the same sheet ("What will run" as
  `TkLines`). Its answer stands in the chat as the cards do: a text in
  Taskiem's bubble, a card or a list in the card frame (`cardDecoration`),
  the person's values as their own bubble before it.
- **Left as it was:** the product form keeps its order (the photo's ways
  under the picture, the fields one under another) in the new colours; the
  documents named in a message (`RefCard`).

### The shop

Settled with the founder, 26 November 2026: a business's items to browse as
a window is shopped, from a person's chat with it, full screen, on the app
(`lib/chat/shop.dart`) and the web (`pages/Shop.tsx`) alike. Drawn first and
agreed (the shop, an item, the bag, light and dark).

- **The ways in.** A Shop button in the chat's head (the store icon, beside
  ⋯); the tools' Their shop; a product card's See in their shop (on that
  item); Discover's Shop.
- **The shop.** The head as the chat's: their face and name, open or not and
  how you get it ("Open · Delivery and pickup"), the heart (what you saved)
  and the bag with its count. Search, then chips: All, Saved (with its
  count) and the business's own categories. Recently viewed, a strip of
  small photos. The items as photos two across (on a computer, as many as
  fit): the heart over the photo, Only n left or Sold out (dimmed, nothing
  to add) as a mark on it, the name in two lines, the price (From the
  cheapest of its sizes), and + (lime on the app, pine on the web, lime in
  the dark), turning to − n + once in the bag; an item with sizes opens its
  own page for the size. The bag's bar floats over the foot: "3 items ·
  ₦12,500 · View bag".
- **An item.** Its photo, square and full width, Back, Share and the heart
  over it; the category and the business small and capitalised, the name,
  the price and Only n left; its description; its sizes as chips with their
  prices (sold out ones quiet); Ask about this (back to the chat, "About …:
  is it still available?" begun in its box, to send or change); Share with
  a friend; More from the business. At the foot − n + and Add to bag.
- **The bag.** Each line with its photo, size, price each and line total,
  − n +; the items' total; how you get it comes next; Have a question?
  Check out opens the shop's sheet at its checkout (pickup or delivery,
  zones, saved addresses, as before); placed, the bag empties and the shop
  closes back to the chat, where the order is.
- **Kept.** The bag while the app (or the page) is open, one a chat. The
  hearts and what was looked at on the phone (Prefs `shop-saved`,
  `shop-recent`) or in the browser (`lib/shopkept.ts`), by business; the
  person's own, forgotten on signing out. The server keeps neither yet.
- **Later, with the server.** Several photos an item to swipe (dots under
  the photo), New and Popular marks, and the hearts kept with the person's
  account: drawn, not built, as the server sends one photo and keeps none
  of these yet.

### The business shop

Settled with the founder, 26 November 2026: a business that buys from a
linked supplier window shops them as a person shops a storefront, from the
business conversation, in the same screens (the app's `lib/chat/shop.dart`
with `lib/chat/business_shop.dart`; the web's `pages/Shop.tsx` ShopFrame
with `pages/BusinessShop.tsx`). What differs from the person's shop:

- **The ways in.** Their shop (the store icon) in the conversation's head,
  wherever they sell to us (their price list for the link, else their
  storefront, has items); the tools' Their shop; a product card's Order
  (their shop at that item). Your orders' New order, an alert's Reorder,
  "@" and a reorder keep the plain list (the Order sheet).
- **Their prices.** The supplier's prices for this link: the price list
  they give it, else their storefront's ("Your prices", "Their storefront
  prices" under the name), the same source as the Order sheet. A business
  sees only the list its supplier gives that link (GET
  `/v1/supplier-prices?link=`); photos are read through the link.
- **Quantities.** + from nothing goes to their minimum (− under it takes
  it off). An item shows its price a unit ("₦45,000 a bag") and its
  **quantity prices** as rows ("2 to 9 bags · ₦45,000 each", "10 to 49
  bags · ₦40,000 each"), the one the bag reaches marked Your price, and
  "At least 2 bags an order". A product sold in sizes is ordered in the
  Order sheet's sizes grid on its page (a box each, how many), its sizes
  counted together for the minimum and the quantity prices ("50 pairs
  across sizes get the 50-pair price"); its foot is View bag.
- **The bag.** Each line at the price its quantity reaches ("quantity
  price"); a product's sizes under its minimum are said, and stop it.
  **Review order** opens the Order sheet's own review: which supplier they
  are, how each line is treated (what a business buys §6), a note, Make an
  offer, Place order or Ask for a quote. Placed, it is a purchase order at
  their prices (its card in the conversation, as from the Order sheet), the
  bag empties and the shop closes back to the conversation. Not a
  storefront order.
- **List.** The head's list button opens the Order sheet (the plain list,
  for a fast reorder) on the same bag: what it changes is the shop's bag.
- **Who may order.** Only those who may place purchase orders (the Order
  sheet's own check: table.edit and storefront.manage) have a bag and +;
  others look around ("You can look around…"), their List the Order
  sheet's look around. A link that does not carry orders refuses the order
  as the Order sheet's does (business areas: `orders` on both sides).
- **Ask about this** begins its question in the conversation's box. Share
  is offered only where their offer is their storefront (a price list is
  theirs to us alone).
- **Kept.** The bag while the app or the page is open, one a link. The
  hearts and what was looked at on the phone (Prefs) or in the browser
  (`lib/shopkept.ts`), by the business we act for and the supplier
  (`business:<our tenant>:<their business>`), forgotten on signing out as
  the person's are. The server keeps neither.

## Settings

Settings is one list on the ground (`lib/screens/signed_in.dart`):

- You at the top: your face, name, email, and your role in the business. An
  account made in a chat adds its email there.
- Your businesses, each with Switch (through the switcher, which asks first
  for what a locked one needs; a locked one says what), then **Switch to You
  or a business**.
- This phone:
  - notifications on or off, and whether they show what the message says,
    as switches;
  - What this phone tells you, which opens the rest;
  - App lock as a switch: on locks every time Taskiem opens; the row opens
    the choice of when (at once, after a minute, after half an hour).
- Appearance is a row that says the look (Light, Dark, Automatic) and opens
  a sheet of three small phones (`TkLookChoice`), each as it will look, with a
  round tick (the founder, 27 December 2026: not chips, which broke over two
  lines). The app changes at once and the sheet stays.
- Signing in: Passkeys and Your phones, each with its count, and PIN.
- The chats you work from: WhatsApp, Telegram and Slack, each with
  whether it is linked.
- Saved: Saved things, the business's (saved objects S0, S1).
- For everyone here: Chat tools, a switch, for owners and admins; Read
  handwriting with AI (I3), a switch beside it where this Taskiem can,
  that only owners can change (others see it, with "Only an owner can
  change this"), what it sends in the note under it.
- Sign out of this phone.

A photo the phone could not read (no account, no line of a list) is read
by Taskiem's AI by itself, with nothing to tap: `PhotoReadingLine` (a green
dot that breathes, "Reading the photo…") at the top of the form meanwhile, or the same words
in a notice for a chat's photo. The sheet that takes the photo says who may
read it ("What this phone can't read, Taskiem's AI may. The photo is not
kept.").

Every row that has more opens its own page (`SettingsPage`, Back to
Settings), with its groups as headings over cards (`SettingsCard`).

WhatsApp's page has the number linked large on the top card, with Unlink.
Under it are Link another number, opened when asked for, and the approval
PIN: PIN set with Remove, then Change the PIN, which opens its form.

The other pages from Settings:

- **Linked businesses:** being found on the top card, with your card as
  others see it, Edit your card and Share your link; the QR code is on
  the head's button. Your links follow as rows with their state. A
  request is answered on its row, and the rest (End link, Block, Withdraw,
  Unblock) is a tap on the row.
- **Your business in Explore:** your card as others see it, Be found in
  Explore as a switch, then the card's words and the photos.
- **Saved** (and You › Settings › Saved things): a filter by kind (All,
  Accounts, People, Places, Texts, Bills) once there are two kinds, each
  row with its kind's icon; Save something asks which kind with
  `pickAction`, then a form sheet for it. A bank account's row: the
  bank's name checked or not as a pill at the row's end, the bank and its
  masked number kept together on the line under the title. A business with
  no payments account shows its owner the step to connect one first: a
  callout, then Open a Taskiem wallet (a sheet: the email and the
  director's BVN) and I already have an account (the web's Connections).
  A row's actions come from `pickAction`, with why its name is not checked
  when that waits for a change; changing the account or showing its number
  asks for a passkey. The bank is chosen with `pickOneOf` and a search box
  over a long list; with no payments account the save sheet says the name
  is not checked yet.
- **Invoice settings:** the next invoice's number large, from the prefix
  and the next number. Then Getting paid (the connection, who pays the
  fee, part payments and automatic matching) and Credit terms.
  Credit terms (24 December 2026): Customers have, as `TkChoiceChips`
  (Same day, 7, 14 and 30 days, No fixed time, Other with a Days box); Due
  by, End of the day or A time, the time a row with Change; one grey line
  of what it means ("Due the day after it is recorded, at 5:00 pm."); the
  switch Change open debts too; Save credit terms. A new invoice's due day
  is picked on the sheet "When is it due?": the date with Change, Due by,
  the wheel (`TkTimeWheel`), Set.
  Getting paid starts with the row **Your bank account** (18 December
  2026, the drawing "Invoice bank account fallback";
  docs/spec/invoice-bank-account.md): "For customers to pay into when
  nothing else is set up", or once set "GTBank ••6789 · Ada Stores
  Limited" with "In use" at its end, or "Not in use" and "Your payments
  connection takes invoices" under it. An owner's tap opens its sheet
  (`openBankAccountSheet`, `chat/invoice_bank.dart`): Bank (the Send
  money bank picker, `PayBankPage`), Account number (10 digits), the
  bank's name in the accent under it where the payments connection can
  ask it, else Account name ("As your bank shows it"; optional while a
  check is possible), the note "Shown on your invoices (page, PDF and
  chat)…", Save with passkey, and Take it off (red, asked first). Both
  confirm with the passkey, or a code where the server takes one
  (`withStepUp(auth:)`, `chat/step_up.dart`); the server's refusal is
  said in the sheet. Anyone else sees the row, read only. A payment
  counted from a wallet into it reads, on the invoice's page, "From
  Tolu's Taskiem wallet" over "Into GTBank ••6789 · <when>".

## Apps in Discover (31 December 2026)

Companies' apps for the Taskiem chat ([business apps §6.10](business-apps.md#610-how-people-find-an-app)),
in `lib/chat/discover_apps.dart`. An app is its round mark in its company's
colour, its name with the shield, and one line; at its end **Add** in the
text button's green, or **Open** in grey once added. Its page shows examples of its
cards on the chat's wallpaper, over "Examples from Gorro", so nobody takes
them for their own. What a search finds is rows in sections, each with See all.

## An app's cards and its things to do (2 January 2027)

The founder's drawings, built; what each is for is in
[business apps §6.11](business-apps.md#611-the-look-since-2-january-2027).

- **Three or four things to do at a slip's foot** are one row of line icons
  over their words (`TkSlipActs`), never pairs of words in two columns. As
  many stand across as the longest word has room for: four, else two and two.
- **What a command is drawn with** is `appIcon(words)` (`chat/biz_apps.dart`;
  the website's twin is `web/src/lib/appicon.ts`): change both together.
- **A step that is over** is `TkSlipDone`, a thin line in the middle of the
  chat.
- **The Tools tray's Apps page** with a single row of tiles holds up to four
  things to ask under it (`TrayTools(asks:)`): the icon in the page's colour,
  the words, whose it is; two to a row, one under the other in large text.
- **What is wrong is said once**: under its box in a form, and over the form
  only what no box says.

## Discover and Find a business (11 December 2026)

> How both look now is the open look's ("The open look", above: covers, words
> over a line, no pills). What each holds and does is here.

One design for both (the founder's drawing: "both the explorer and
discover screens don't look appetizing to users"), built from the parts in
`lib/chat/find_look.dart`: the Discover tab on You (`DiscoverTab`, its
action **Chat**) and Find a business over a business's Chats
(`ExploreScreen`, its action **Connect**, then Requested with Withdraw,
Message, or Accept with Not now). Each keeps its own data and calls.

- **The head one row** (`FindPage`): Discover's title at 22 (a tab); Find
  a business the back arrow and its title at 20 (no "‹ Chats" line over a
  big title).
- **One search box** fixed under it (`FindSearch`), the **area** a small
  chip inside it at its end (a pin, the area, a caret): Discover's opens
  a sheet with the area's box (searched as typed); Find a business's
  says where the page looks (12 December 2026, "Where to look", below).
  No second box.
- **Where to look** (Find a business): the chip shows the place looked in
  (the business's own area at first; an area's name; "Anywhere"), said
  "Looking in Yaba. Change where to look", and opens **Find businesses
  in** (`pickFindArea`, `FindAreaSheet`): a search box ("Search an area
  or town") narrowing the areas, then Near my business (its own area
  under it; left out with no area set), Anywhere in Nigeria ("For
  suppliers who deliver far"), Recent (the last three areas chosen, kept
  on the phone, `RecentAreas`) and Busy areas (`GET /v1/explore/areas`,
  each with how many businesses), each area once, the one on now ticked
  (`TkTick`); a name typed that no area listed has is offered as itself.
  A choice reads every section again (`GET /v1/explore?area=` or
  `anywhere=true`): Near you becomes "In Ikorodu" (or Across Nigeria for
  Anywhere), Delivery puts the riders covering it first, and its Show
  more pages there; the other sections are Taskiem-wide, as before. An
  area with no one: "No business in Ikorodu can be found yet"
  with **Look anywhere in Nigeria** to tap. There is no
  "All of Lagos": the server knows no state of an area. **Your business
  in Explore** (how others find us) is under the head's ⋯
  (`FindPage(menu:)`); the chip never opens it.
- Scrolling under them: **the category chips** with icons, across
  (`FindChips`): Clear (when anything is asked), Filters (the sheet,
  several at once, `pickFilters`), All, then each category the server
  lists, its icon from `findCategoryIcon` (food a cart, fashion a bag,
  phones a device…; a shop for one with none). A tap puts a category on
  or off.
- **Near you as cards** (`FindCarousel`, `FindCard`, about 230 wide, one
  height): a cover (the business's first photo; else a soft gradient of
  its own face colour, `tkFaceTint`, with its category's icon), its logo
  round over the cover's bottom left, Open now (green) or when it opens
  (amber) as a pill on the cover, the name with the green shield when
  trusted, what it sells, how far and Delivers, the action at the foot.
  See all grows the section (Show more as before). With no Near you, the
  first section the data has (Across Nigeria in its place; else
  Featured…; Discover: the results the server says how far, else the
  first six, "On Taskiem").
- **The rest as plain rows** (`FindRows`, `FindRow`): a rounded-square
  logo (the photo, or the category's icon on the soft tint), the name and
  shield, what it sells · area, then Open now / when it opens in green or
  amber words · Delivers · Linked with 20+ businesses; the action at the
  end (under the words at large text). A row or card opens the
  business's page, the same page from both ("A business's page", below).
- **Each business once** on the screen (`findOnce`): Explore sends some
  in several sections (Across Nigeria and New on Taskiem); each is kept
  in the first shown, and a section left empty is left out.
- Nothing found: the grey glass and the words (`FindEmpty`), with what can
  be done; at the end "Businesses choose to be found here." (`FindFoot`).
- Calm: cards with a hairline ring, no shadow; the only colours the
  businesses' own face colours on their covers and logos.
- The data has no cover photo field (Find a business uses a business's
  first photo; Discover has a logo only), no distance in Find a business
  and no delivery or trust in Discover: those parts show where the data
  has them.

## A business's page (11 December 2026)

One page for a business, whichever way in (the founder's drawing: "the
hours look bad", and a big empty gap above them): Discover's profile
(`DiscoverProfileScreen`) and Find a business's page
(`ExploreBizScreen`, in place of the small card over the list). One
widget draws it (`BizPageView`, `lib/chat/biz_page.dart`) from a small
model each screen fills (`BizPage`); each gives its own filled button,
the words under it and its round buttons.

- **The head one row**: the back arrow, the business's name at 20.
- **The top**: the face (76), the name at 22 with a small green shield
  when trusted, "category · area", what it says of itself, then one
  state line: "Open now · Closes 18:00" (Open now in the accent) or
  "Closed · Opens tomorrow 10:00", only for a business with hours.
- **One filled button**: Chat (Discover); Connect (Find a business), then
  a soft "Requested" with Withdraw in red words under it, Message once
  linked, or Accept with Not now for a business that asked us (the
  cards' own calls and toasts). Discover's business not taking chats
  says so in words in its place.
- **Round buttons in one row** under it (`TkRoundActions`,
  `kit/round_actions.dart`, as WhatsApp's business profile): a soft grey
  round, the icon in the accent, the word under it, 48 px; each only when
  it applies. Discover: Their shop and Book (the chat, then the tool),
  Share (into a people chat). Find a business: Their shop (before
  linking their page on the web to look around; once linked the chat
  with them and their shop over it, ready to order), Book (once linked:
  the chat and Book over it), Share (their page's link).
- **The photos** straight after, across, 150 tall.
- **For businesses** (Find a business only): What they sell (the
  categories as pills, `TkPills`), Delivers (by what, where), Linked
  with N+ businesses.
- **Opening hours** as one row (`TkHoursRow`, `kit/hours.dart`), its
  grey clock lined up with the rows under it: the state ("Open now ·
  Closes 18:00"), a grey line summing the week ("Mon to Fri,
  10:00–18:00"; "Every day, …"; "Mon to Fri 09:00–17:00, Sat
  10:00–14:00"), a chevron that turns. A tap opens the week under it,
  indented to the row's words: a line a day, the day grey, the hours at
  the end in tabular figures; today "Today", bold on a soft band of the
  accent; a closed day's "Closed" fainter; the business's note last.
  Shut when the page opens; to a screen reader a button with its
  expanded state. Today is read in Lagos, where the hours are kept.
- **Where they are**: the address, Open in your map, Visit their page
  (when the buttons above do not open it); then **Report** (Find a
  business: only for a business whose Discover listing is shown).
- A row whose data is missing is left out, never shown empty. Find a
  business reads the page's details from `GET /v1/explore/{business}`:
  the card, and what the business's Discover listing already shows the
  public (Their shop, Book, its page, hours, address, map); a business
  that turned Discover off shows its card's alone.

## The market (12 December 2026)

What is for sale first, then who sells it (the founder's drawing,
"Discover as a market", taskiem-for-everyone §10.1). Built in
`lib/chat/market.dart` from the market's kit parts (`lib/kit/market.dart`)
and the find pages' (`find_look.dart`); a person reads Discover's routes
(`PersonMarket`), a business Find a business's (`BusinessMarket`).

- **Cards** (`TkProductCard`, `TkServiceCard` on a `TkMarketTile`): the
  photo square with corners of 14 (none, or not loaded: a plain soft tile
  with the name's first letter, never empty); "Few left" (amber words on
  a white pill) at the photo's bottom left, a service's length ("4 h",
  "45 min", "1 day") at its bottom right; the name in up to two lines; a
  product's first line of description, or a service's next free time in
  the accent ("Free today 15:30", Lagos time; none when the server has
  none), one line that fades; the price bold and whole (it wraps, never
  "…"; none: "Price on request", muted); stars only once 3 or more people
  rated it (`TkRatingLine`: "★★★★★ 4.7 (128)"); the business with the
  shield when checked · how far (or "Comes to you"). One label per card
  to a screen reader: name, price, length, business, how far, Few left,
  the free time.
- **Rows** (`TkMarketRail`): cards about 150 wide across, under a
  `FindSectionHead` with See all (the category's page). **Grids**
  (`TkProductGrid`): two across, 16 from the edges, 12 apart.
- **Discover** (`DiscoverTab`, when the market has anything here and no
  words or categories are asked): the categories as tiles (`TkTiles`,
  four across: Food, Fashion, Phones, Beauty, Farm, Home, Wholesale and
  More, the rest in `pickOneOf`), then from `POST /v1/discover/home`: the
  fullest category's row ("Food in Yaba"), Open near you as the find
  pages' cards, "Book in Yaba" (services, the soonest free first), the
  other categories' rows, then **All businesses**: the category chips
  and every business as rows, as before. When the server looked anywhere
  (nothing in the area), the titles say "across Nigeria". Words typed: a
  "Products for “rice”" row over the businesses found, See all the search
  page. A market that cannot be read (an older server) leaves the page as
  it was.
- **A category or a search** (`MarketCategoryScreen`): the head with the
  back arrow and the category's short name (or "Search results", or
  Book), the search box with the area chip, the segmented switch
  (`TkSegments`: Products, Services, Businesses; Find a business has no
  Businesses tab, its sections are its businesses), then `TkChipRow`:
  Sort (Nearest, Price low to high, Price high to low, `pickOneOf`),
  Filters (a sheet: Open now, Delivers to the area, a price range with
  `TkMoneyField`; Clear), Open now. The cards two across, 20 at a time,
  Show more a `TkSmallButton`. No count over the grid: the server says
  only whether more wait. Nothing found: the words and Look anywhere in
  Nigeria, or Clear the filters.
- **A product** (`MarketItemScreen`): the photos at the top, swiped, with
  dots; back and share as round buttons over them (share into a people
  chat); the name at 20, the price at 26 (it follows the size chosen),
  "Only 3 left" in amber; the sizes and colours as `TkChoiceChips` with
  their prices (one sold out off, `off:`); the description; **Sold by**
  (the business's face, Open now or Closed now · how far, carried from
  the tile, as the page takes no place; a tap opens the business's
  page); **Delivery** (each area with its fee, whole; Pick it up with the
  address and Free); More from <business>. The foot fixed: a round Chat
  and **Order from <business>**: the person's chat (opened, or started
  `from: "discover"`), then its shop's own check step (`ShopSheet`, the
  bag holding this item or size, one), where delivery or pickup, the
  area, the address (saved ones too) and a note are chosen as from the
  chat; placed, the chat opens. Closed: the button off and the shop's
  words over it; sold out the same.
- **A service**: the name, the price, "About 4 hours"; **Pick a time**:
  the days from today to the last with a free time (`TkDayStrip`: Today
  and the weekdays with their dates, a day with no free time off), then
  that day's times as `TkChoiceChips` (Finding free times… while read);
  the next free time chosen at first; **Where** (at their place, or Comes
  to you with the areas); Sold by; the foot a round Chat and **Book today,
  15:30** ("Book Mon 14 Dec, 09:00"; "Pick a time" and off with none
  chosen): the booking in the person's chat with its Idempotency-Key,
  then the chat opens on it.
- **Find a business** (`ExploreScreen`): over its sections, the tiles
  (Wholesale, Farm, Food, Delivery, Building, Fashion, Phones, More), the
  Supplies row (wholesale and farm products) and Services for your
  business, from `POST /v1/explore/home`; the sections (Near you,
  Trusted, Delivery…) as before. A card opens the same pages; the foot is
  **Connect to order** (the same request as a card's Connect), then
  "Requested", and once linked **Order in your chat with them** (or Book
  in your chat with them): the link's chat, their shop or Book over it.
  A product's page there says "Shop prices. Trade prices once linked"
  until linked: the server does not say whether a supplier keeps price
  lists, so it is said for every one.

## Ratings (12 December 2026)

The founder's drawing, "Asked to rate" and "The rate sheet"
(taskiem-for-everyone §10.1, step 5). Built in `lib/chat/rating.dart`,
`lib/chat/ratings_page.dart` and the star parts (`lib/kit/stars.dart`).

- **Stars**: the `b-star` icon, filled, in the theme's star colour
  (`t.star`, the web's `--star`: gold, a lighter gold in the dark), the
  ones not given soft; never the ★ character (Inter has none). To show
  an average: `TkStars` (seen only) in `TkRatingLine` ("4.7 (128)", one
  label: "4.7 stars from 128 ratings"). To give: `TkStarPick`, each star
  its own 48 px button labelled "4 stars" ("4 stars for Jollof rice" in
  the sheet), the one given selected.
- **The rate card**, in the person's chat with the business, a day after
  delivery or the booking: on the card's frame, centred, "How was your
  order?" (or booking), the reference and what it held, five stars, "Tap
  a star to rate". A star opens the rate sheet with that many on every
  item and the business. Rated: "You rated it", the stars, and Change
  (green words) for 30 days, opening the sheet with what was given. On
  the business's side the same message is a plain card, "Asked to rate".
- **The rate sheet** (`TkFormSheet`, "Rate your order"): a row per item
  (its photo at 48, or the soft tile with its first letter; its name; its
  stars), the business's row (its face; "Their service, packing and
  delivery"), "Your words (optional)" (`TkTextBox`, 500, the microphone),
  then "Shown as Chidi O. Stars without words show no name, not even to
  <business>." Send is off until one star is given; sent, a toast
  ("Thanks. Your rating is sent"); a refusal a toast too. A rating that
  can no longer be given or changed says why, with OK.
- **On the market**: cards as above; an item's page has the stars under
  its name ("4.7 · 128 ratings"), then after the description **Ratings**:
  the average large (the figure's size, 28), its stars, "128 ratings from
  people who ordered it" (or booked), and the newest words, each the name
  and initial in bold, its stars, the day, and the words in grey. Sold by
  shows the business's own stars before its line ("★ 4.6 · Open now ·
  1.2 km": the star leads, as `TkListRow(subLead:)` draws a mark only
  before the line). Under 3 ratings, nothing at all.
- **The business's Ratings** (Settings, Customers, Ratings): the average
  on top (the one figure, "Your service") with its stars and how many,
  then "Newest first": each rating's stars and day, the name (or "Stars
  only, no name"), the words, each item's stars, its state in words
  ("Hidden while Taskiem looks at it", "Taskiem kept it", "Removed by
  Taskiem") and Report (green words): why (`pickOneOf`), then the toast
  "Reported. Hidden while Taskiem looks at it". What the page is for is
  under ⋯ (About this page).

## Find a business: a business's card, and signing in

A business's card over the page (from "@" in a chat; a row of Find a
business opens its page, above): its logo carries how many businesses it is linked with as a
badge ("12+", three and more; read as "Linked with 12+ businesses"), its
categories small chips under its line, its photos swiping, its words, and
its action; a hairline round it, no shadow.

Signing in (`WayIn`, `lib/screens/sign_in.dart`; redrawn 26 December 2026)
has no green head: the founder found it a dashboard's. Every page of the way in
is the page's own white (near-black in the dark), with Taskiem's mark in
the middle at the top (`TkWayMark`, `lib/kit/way_in.dart`), the title and its
line in the middle under it, then what is asked.

- **Life on Taskiem** (`TkLifeArt`; `WayIn(art: true)`): only over the first
  page's title (Welcome, Get started). "Two plates of jollof, please", then
  ₦9,000 to Mama's Kitchen, whose Paid stamp lands on it, then the bike riding
  in, then "On its way": they come one after another, then each floats a few
  points in its own time (7 seconds round). It is a picture: a screen reader
  is not told of it, large text does not make it larger, and with less motion
  it is simply there. Smaller on a short phone. When the keyboard comes up it
  fades and folds, so the number, Continue and the other ways are in view;
  it stays folded while the number is sent (`busy:`).
- **Come by a business's link**, the page is about the business: no picture.
- **The pages after the first** are quiet: the mark alone, the title at 28.
  Check your email and Password saved have the mark with its name, and their
  round over the title.
- **Sign in** has one filled button. Under "or", the other ways are three
  rounds with their names: Passkey (the page's green), WhatsApp and
  Telegram (their own colours), "A passkey, or a code in your chat app" under
  them; the two apps alone where the server has no passkeys. Either app asks
  for the number, and the code is typed over six lines.
- **From one step to the next** the words and fields fade in and rise 10
  points; what was typed is kept.

These screens are no longer compared with the web's pictures. The lock keeps
its green.

A forgotten password is done in the app (`lib/screens/forgot_password.dart`):

1. **Reset your password:** the email, starting from what was typed on
   Sign in. Email me a link sends POST /v1/auth/password/forgot.
2. **Check your email:** the server's answer is the same for any email.
   Below it are Open your email app (the inbox, not a new email), Send it
   again, and Back to sign in.
3. **Choose a new password:** the email's link,
   `https://<server>/reset-password#token=…`, opens the app here. That
   path is in the server's appPaths and in Android's intent filter. The
   new password is typed twice and has at least 12 characters. Saving it
   sends POST /v1/auth/password/reset and signs every session out.
4. **Password saved:** the new password is already filled in, so the
   person types their email and signs in.

A link that comes while someone is signed in opens Choose a new password
over the app.

### The PIN (`lib/screens/you_pin.dart`)

The person's one PIN (GET and PUT /v1/me/pin) approves on WhatsApp and
pays up to ₦100,000 (₦200,000 a day). It is never shown and never asked
for in a message.

- **Set your PIN**, once a new account is made (a new number, or signing
  up in the app), when it has none: the PIN typed twice in two rows of
  `CodeBoxes(obscure: true)` in one `TkFormGroup`, what it is for under
  them, Set your PIN as the `TkCta` and **Not now** as a bold link. A
  mismatch or a weak PIN (one digit repeated, a run like 123456) is said
  before anything is sent, in a red callout.
- **Settings › PIN** (You's Your account, and a business's Signing in):
  `TkLines` with the PIN as dots, when it was set and from when it pays;
  a red callout when it is locked and an orange one while a new PIN waits
  its 24 hours; Change PIN opens the same form. Its button asks for the
  passkey first ("Confirm with your passkey and save"), or none moments
  after signing in. With neither, a callout says to sign out, sign in
  again and change it within 10 minutes.

## Sheets and the chats, as drawn

- **Sign up:** what the business does is five tiles, two to a row, each
  with an icon and short words. Get started takes the code in six boxes,
  and its chat has Taskiem's mark in the head and a round send button.
- **Give this to someone** (`give_task.dart`) is a sheet:
  - who it is for: the people as faces, then anyone in a role as chips;
  - when: Any time, By a time, Daily or Weekly as a switch;
  - the day and time to pick, each with its icon;
  - a photo when it is done, as a switch.
- **Book with a business:** the services are rows on one card. DAY and
  TIME are small capitals over the chips, the times four to a row, and
  the check step puts its lines and the fields on cards.
- **Availability:**
  - the state is large, with Free, Busy and Off as a switch;
  - Busy till is chips: 1 hour, 2 hours, Till 5pm (until 4pm in Lagos),
    Rest of today;
  - "Another time" opens the box to type a time;
  - deliveries held show as a warning.
- **An invoice or a bill in the chat:** their actions are tiles
  (`TkActionTiles`), not long buttons. An invoice has Record a payment,
  Cancel it and Open it; a bill has Question it, Paid outside and Open
  it. The lines sit on a card.
- **Approve:**
  - the authenticator's code is behind "Use a code from your
    authenticator instead", and shows by itself once the phone has no
    passkey or the server asks for it;
  - a first payment is a warning;
  - Approve carries the passkey's icon.
- **Connect:** Live and Test are a switch, the keys sit on a card, and
  More options is a row. Once connected, "Copy this address now" is a
  warning and each address sits on a card.
- **Taskiem's chat:**
  - an alert card is compact, with a short main step (Reorder 10; its
    full words go to screen readers);
  - Give this to… is a person's icon, and Later is the ✕ in the corner;
  - an approval card has an orange edge and kicker;
  - the briefing's Got it is a lime pill;
  - your own messages are white on pine.
- **A customer's order:** Delivered and They pick it up are a switch.
  The card has Ask them while questions wait, else Confirm, with Drop as
  a bin beside it.

A sheet made with `TkFormSheet` has one foot, not a foot inside a foot.
A sheet's Cancel button is filled with the card, with no line around it.

Checked again against the drawings, in both themes:

- **Every sheet:**
  - sits 14 px from the screen's edges, head, body and foot alike;
  - a form's parts are 12 px apart;
  - summary lines are small, with the label muted and the value firm.
- **The sign-in screens:**
  - the band has Taskiem's mark on a lime tile, then its name in words;
  - fields have small muted labels and sit on the page's ground, which
    is black in the dark;
  - the envelope and the lock tiles are blue.
- **An invoice or a bill:**
  - the state sits beside the kicker on the pine, red-tinted when due;
  - the tiles are pine, and Cancel and Paid outside are ringed icons.
- **Taskiem's chat:**
  - the briefing has its day on the greeting's line, and the week's bars
    run across the card;
  - NEEDS YOU sits over the alerts, each alert with a solid coloured
    square and 34 px buttons;
  - the approval card's Approve is pine (lime in the dark), 40 px.
- **Approve:** carries no "needs your passkey" pill or line; the
  fingerprint on the button says it.

- **A product:**
  - its main photo is centred, 96 px; with none yet, a camera on violet
    where it goes;
  - editing one, Prices come first and Details (name, category) after the
    rows;
  - a tool form's Cancel is white.
- **Sizes and colours:** with two choices and up to three across, the
  boxes are one table: the last choice across the top, the one before it
  down the side. Same number for all and Fill sit at its foot.
- **A price list's items, and who sees it:** sheets, with Cancel and Save
  at the foot. A tick in the app's own look is a rounded lime square;
  "+ Lower price for more" is bold words.

Left different on purpose:

- Featured businesses keep a small Connect: it is how one links from
  them.
- Choose a new password and Password saved keep "Back to sign in": an
  iPhone has no other way back.
- Availability adds "Another time", to type one's own.
- A customer's order keeps what changes it: − and +, the address, the
  fee and how they pay.

### Paying a person

**Send money, as a bank app's (the founder, 2 December 2026).** Never a
sheet: its own pages (`openPay`, `chat/pay_sheet.dart`).

1. **Send money** (Pay an account number, Pay someone, You's Send: one
   page, `PaySheet`), **light at the top** (the founder, 8 December 2026):
   the head holds a grey camera, Fill from a photo (on a page opened empty;
   its sheet says the photo is read on this phone and not sent), and the
   page starts with the form: who (a saved @name, or the account number
   and the bank), and **the bank's name
   for the account right under the bank, alone, in the accent with a small
   tick**, as soon as both are in. No box: a bank with no such account
   says so in red under it. Then the amount, with **"Balance ₦…"** under
   it in the field's quiet hint where the balance is known ("More than the
   balance of ₦…" in red when the amount is more), **Narration (optional)** (on
   their bank statement and in the records; `note`), then **Label
   (optional)**: Bill, Wages, Delivery, Refund, Stock bought, Other.
   **Nothing is chosen for them**, a rider's or a staff member's either;
   one tapped again is let go. Continue is fixed at the bottom
   (`TkPageScreen(foot:)`). No balance line, no Add money and no Airtime,
   data and bills on it: Add money is the Wallet's, and bills are the
   Wallet card's **Bills** (beside Send) and a row in the Taskiem chat's
   Pay menu.
2. **Choose a bank** (`PayBankPage`): a page, **its search fixed under the
   head** (`TkPageScreen(under:)`) while the banks scroll; the likely banks
   for the number first, each with the bank's name for it checked as the
   page opens (an owner's), then All banks.
3. **Confirm:** "You are sending", the amount large, the face, name and
   where; the details (amount, fee, balance after, narration, label) on
   the soft colour; what to look at first as one coloured line each (a
   first payment, a changed account, the message's other name, the same
   payment again); After paying. **No PIN here**: Pay ₦… at the bottom.
4. **Pay tapped:** the PIN's sheet slides in (`askPin`,
   `chat/pin_pad.dart`): Enter your PIN, what it pays and to whom, four
   dots, the app's own pad (never the phone's keyboard); the fourth digit
   sends it; a wrong PIN shakes and empties the dots with the tries left;
   the fingerprint key on the pad, Use passkey instead, Forgot PIN?. With
   this phone's fingerprint on, Pay brings the phone's own prompt instead.
   `PayConfirm.pinPad` makes every place a payment is confirmed ask so.
5. **Sent:** once the bank has it (on its way, or paid) the success look
   (7 December 2026, the founder: a clock read as if it had not gone
   through): the green tick on its round, "Transfer successful", the
   amount, to whom, the narration, the details with Status "Successful";
   Share receipt once paid, Put it in the chat, Done. If the bank fails it
   later, the transactions and the notification say so. Sent for the
   owner's OK keeps its clock and "Sent for the owner's OK"; refused or
   failed its cross. A purchase on its way is "Bought" with the tick,
   except a prepaid meter's, which keeps "Sent to" its company and the
   clock until its token comes. A payment opened later shows its status as
   it is.

**Withdraw** (`chat/withdraw.dart`): the Wallet card's round button (in
Statement's place; Statement is the page's row). The saved account at the
top (Change, owners), the amount with All of it, Continue; Confirm, then
the PIN's sheet (**the server checks it**: `POST
/v1/receive-money/withdraw {pin}`, or a passkey or code); then "Waiting for
an owner's OK" (two owners' over the business's amount). **The withdrawal
account** and **Automatic transfers** (Off, every week, above an amount;
keep in the wallet) are owners' pages on the phone, never "on the web".

Built 21 November 2026 in the same look, from the plan (no drawing yet);
the parts above replace the sheet, the top card and the callouts below.

- **The Pay sheet** is the chat's form for the action, with its own
  kinds: a saved account as @name chips under its box, an account number
  of 10 digits, the bank a `TkPickBox` opening the bank list with a search.
  Its button is Next: nothing is paid from the form.
- **Check before you pay:** the bank's name for the account is the
  largest words on the sheet, on a `TkTopCard` with "The bank says" over it
  and the payee, bank and masked account under it, then the amount. A
  changed account is a red callout, a first payment and the same payment
  in the last day orange ones. Pay ₦… carries the fingerprint; the
  authenticator's code is behind a link, as Approve has it.
- **Payments:** a list page with the filters under the head; one not sent
  yet has an amber dot and its own section. The owner's limits are rows
  under "What others may pay", each opening a sheet.
- **From a message** (phase 2): "Pay this account" is a pill under the
  bubble on the wallpaper (the incoming bubble's colour, a teal round bank
  mark; lime with a tick once paid, "Paid ₦45,000 on 3 Nov · Pay again").
  "Add to the list" is a second pill beside it (the accent's words, a
  people mark), not shown once paid. While the list has rows, a slim card
  sits on the wallpaper above the box: a teal round mark, "3 to pay ·
  ₦95,000" (and "1 needs an amount" in orange under it), Pay these in the
  main pill, and ⋯ for Clear; a batch made from it waiting: an orange
  clock, "Waiting to be sent", Open.
- **The bank for a number:** the bank list puts the likely banks first,
  marked "Likely for this number"; "Check the likely banks for me" is a
  bold link under the bank's box, its answers rows under "What the banks
  say" (lime with the name, red without), the one picked ticked. The bank's
  name is a lime callout, no account a red one; the message's name that is
  not the bank's an amber one.
- **Pay on a rider:** a small Pay button on the rider's row.
- **Payroll** (P4a; Payrolla's, shown in Taskiem): a list page like
  Payments, the latest run's net pay large on a `TkTopCard` with its status
  pill; the runs as rows with a calendar tile, "Nov 2026" (the month short
  beside the amount and pill), Show more a `TkSmallButton`. A run is a
  one-document page (title 22): net pay on top, Review and approve in
  Payrolla a `TkCta` with an arrow, Not paid first. Staff in Payrolla: rows
  with Confirm (primary), Choose or Unlink as small buttons at their end.

### Buying airtime, data and bills (8 December 2026)

Each kind is its own page, in the order people know from Nigerian bank and
fintech apps (docs/spec/bills-airtime.md, "As built: the familiar flows
(app)"), with Continue fixed at the bottom (`TkPageScreen(foot:)`) and
nothing coloured but the accent and the network marks:

- airtime: the phone number (Saved, My number), the networks as round marks
  in a row (`NetworkMark`), the one the number is on chosen with "From the
  number" under them, then quick amounts as pills (`TkChoiceChips`) over
  the amount box;
- data: the same, then Daily, Weekly, Monthly and Other (`TkChips`) over
  the plans as rows (size, days, price, a tick);
- electricity: the company, Prepaid or Postpaid, the meter with Saved, the
  name found in the accent, quick amounts and the box;
- TV: the providers as soft marks, the smartcard, the name and "On … now",
  then "Renew …" first and the other bouquets.

The networks' marks are the one place brand colours are drawn, as charts
and status pills have theirs: MTN yellow with dark words, Airtel red, Glo
green, 9mobile dark green, from the theme's `net*` tokens. A plain round
mark with the name, never an imitation of a logo; a logo file in
`assets/networks/` replaces it once the app holds one.

### Paying a bill by transfer

Built 21 November 2026 in the same look, from the payments flow's part 1
(`docs/spec/chat-payments-flow.md`; no drawing yet).

- **Pay** on a bill (its card, its page) or a customer's invoice opens a
  small sheet of the ways as rows (`pickPayWay`): by transfer on teal, from
  Taskiem on violet, their checkout on orange. With one way, Pay goes
  straight to it.
- **The transfer card** (`TransferCard`) has the card's kicker and a pill
  (Getting it, Waiting, Expiring, Paid, Part-paid, Expired, No number);
  "Send exactly" over the amount large; the bank, the number (in groups)
  and the name on a panel of the ground's colour, each with a round Copy;
  the countdown with a clock, orange in the last five minutes; a lime dot
  that pulses while it waits, never a spinner over the number. Its one
  step (Pay the next one, Pay the rest, Get a new number) is the card's
  pine button; I need longer is a bold link.

### A photo in a chat (27 December 2026)

As WhatsApp's, in every chat (`kit/photo_bubble.dart`, `ChatPhoto`):

- The photo fills its bubble with 3 px of the bubble's colour round it; the
  bubble is three quarters of the chat's width (320 at most) and never wider
  than its photo.
- Shown whole, but a very tall one (a phone's screen, a form) shows its top, to
  1.28 times as tall as wide. A tap opens all of it.
- Its words go under it in the same width, the time at their end. With no words
  the time and ticks are on the photo, white over a soft shade.
- Before it has loaded, a soft colour in its place; it fades in.
- A message answered says whose it is once: "You" over the quote, not "You: "
  again in it.

## The school, as drawn

A school's people get the school on the phone as it was drawn (drawn first, then built to the drawing, each screen compared at 340 px in light and dark). Nothing here is new on the server except the three chat additions at the end; every screen reads and sends what the web's Schools pages do (`docs/spec/schools.md`).

- **Where it lives.** With schools on and `school.read`, **School** takes Orders' place in the bottom bar (Chats, Today, Wallet, School). The school's orders open from Today's Orders tile; anyone without `school.read` keeps Orders. A gate session (`gateOnly`) opens on the gate screen and nothing else.
- **The School tab** (`lib/school/school_tab.dart`): the term on its eyebrow, the gate button; collected of expected with its bar, still owed and due by today; this week, owed, matched, cleared, how parents paid; owing by how late (each bucket opens Debtors on it), owing the most, the day's close (and the close page, each item with Fix it to where it is fixed), and Go to.
- **Students** (`students_page.dart`): search, class pills, status chips, Import and Add. **One student**: what is still to pay with the term's invoice, Record cash, Remind, A promise, Receipts; their account number (Copy, Send to the family); the family, with the family page link sent (the page itself stays on the web); the term's fees, optional items and discounts; chasing (plans, promises, reminders); clearance; claims; class history. Names are masked unless the person may reveal (`pii.reveal`), and then revealed and audited, as on the web.
- **Money at the desk** (`school_money.dart`): Record a payment (an Idempotency-Key; at or above the owner's amount it waits for a second person, said before posting); Payments and cash (All, Waiting, Posted, Declined), each waiting one the person may decide opening Approve; Receipts, each PDF handed to the phone.
- **Chasing** (`school_chasing.dart`): Debtors by how late, with filters and classes; ticked families (up to 50) get the reminder their lateness calls for; promises (the next school days, or another day) and payment plans asked for (approved on the family's instalments, declined with a note). Debtors and Clearance share the server's CSV as a file.
- **Clearance and the gate** (`school_clearance.dart`): the list by the rule with overrides (a reason and an end) and Withdraw; the gate finds a child by name and says CLEARED or SEE THE BURSAR in full colour, never an amount (an answer carrying one is not shown).
- **Setup** (`school_setup.dart`): classes and terms (start a term, the current term's fees and invoices, promotion), a class's fees, invoicing a term (the plan, then confirmed with its hash), importing students from a CSV, account numbers, school settings (the owner's). The school's wallet is set up on the web only.
- **Results** (`results_pages.dart`, `results_check.dart`, `results_sheets.dart`, `results_setup.dart`; school-results R9): the term's classes (published so far on top, chips, Needs a look, Publish N approved classes), a class (its state as the figure; the actions as green words; corrections, families, cards, students, subjects, records, uploads; one button at the foot), a student (the average on top; subjects, session, record, cards, family), records and the head's comments one student at a time, a sheet's check (the problems, or what saving changes, then Save) and the set-up. A teacher without the school's pages has Results as a tab. A sheet comes from Files or WhatsApp (Taskiem in Android's Share menu; Upload as a results sheet on a sheet in a chat).

### The school in the chats

Three server additions, built with the screens:

- **The briefing** (`GET /v1/chat-briefing`) has a `school` part for those who read the school, with schools on and a term current: the term's fees collected of expected, this week's, overdue, who owes, cleared of the term's students, what waits for this person as the second person (`school.approve`, never their own), the last close, and yesterday's money and what of it is not matched (from yesterday's close). The briefing is also for `school.manage`. On the phone the card says "Fees collected yesterday" (this week's before a close) and how much of the term's fees are in, with Still owed, Cleared, Waiting for you and Not matched, each opening its page.
- **Cards** (`GET /v1/chat-alerts`): a school's requests waiting for a second person come as `school_approval` cards, for `school.approve`, the name masked, never the requester's own; Approve and Decline open the approve sheet and decide through `POST /v1/schools/approvals/{id}`.
- **Tools.** The phone's tools panel starts with the school's: Students, Record a payment, Debtors, Clearance. On WhatsApp, Telegram and Slack, "tools" lists the school's pages on the web too (Students, Record a payment, Debtors, Clearance, Receipts), with schools on.

## Order

1. Orders and Money, and the chat's motion. Done.
2. Today, Money and Orders in Direction B. **Done; waiting for the founder's word.**
3. Invoices and bills. **Done; waiting for the founder's word.**
4. Stock, Supplies, Suppliers and an order to a supplier. **Done; waiting for the founder's word.**
5. One order: a customer's, a booking, a business's, a rider's delivery. **Done; waiting for the founder's word.**
6. Team, riders and tables. **Done; waiting for the founder's word.**
7. The chat: the conversation, the chats list, the tools. **Done; waiting for the founder's word.**
8. The settings pages: done ("Settings" above).
9. Find a business, signing in and a forgotten password: done (above).
10. Signing up, the sheets and the two chats: done (above).
11. The school: the School tab, students, money at the desk, chasing, clearance and the gate, setup, and the school in the chats. **Done; waiting for the founder's word.**
12. School results (R9): the term, a class, a student, records, the head's comments, a sheet's check, a shared sheet, corrections, families, the set-up. **Done, as drawn and agreed on 4 December.**

## Paying in the chat

As drawn ("Pay in the chat", 13 December 2026; docs/spec/invoices-and-money-log.md §6.7). An invoice's, a linked bill's or an order's card still due carries its two ways to pay, words side by side under its slip's seam: "Pay by transfer" and "Pay from wallet", as the server's `ways_to_pay` says (`PayWays`; stacked buttons until 26 December). No sheet of ways first. Staff whose payment goes for approval read "Ask to pay from wallet"; once sent, a line under the bill says "Sent to Tunde to approve". The card's pill reads live: To pay, Paying, Part paid, Paid; paid, its buttons go.

- **By transfer** puts the account card into the conversation, never a sheet: in a person's chat under the invoice's or order's card, in a linked chat as the bill's own transfer card. Bank, number and name each with Copy; the exact amount; the countdown, amber in the last five minutes; I need longer where offered. Expired: the amount struck through, "This number has expired. Don't send to it." and Get a new number. Closed (paid from the wallet while it was open): the amount struck, the countdown gone, "Closed: paid from your wallet. Don't send to this number." Pay by transfer is off on the card above while a number is open; Pay from wallet stays.
- **Into the business's own bank account** (`ways_to_pay` has `bank`, with `bank_account`; docs/spec/invoice-bank-account.md): Pay by transfer asks for no number. It puts the account under the invoice's card in the thread (`BankDetailsCard`, `chat/pay_transfer.dart`): "Pay by bank transfer · INV-0042", Send and the amount due, the bank, the number and the name each with Copy, "Put INV-0042 in the transfer's description, so Ada Stores knows it is for this invoice." and that they mark it paid once they see it (from the wallet, at once). Pay by transfer is then off; Pay from wallet stays: a bank transfer into that account, confirmed as any payment, its confirm (the payment's `pays.own_bank`) saying "To Ada Stores Limited" over "GTBank ••6789 · their bank account" and, under the details, "A bank transfer: the invoice is marked paid and you get a receipt as soon as it goes through."
- **From the wallet**, a person confirms as any payment (`payFromWallet`). A business's bill opens the PIN sheet: "Pay ₦1,400 to Kola Supplies", "For bill INV-0008 · From your Taskiem wallet", then "✓ Taskiem wallet to Taskiem wallet · Free · Arrives at once" in the accent, or the bank's words with the fee in a soft box; Wallet now and After paying; the amber warning when a transfer number is open; the dots and the pad, the fingerprint key where the phone has it, "Use passkey" and Forgot PIN? (one under the other with large text). Over the PIN's limit, one button for the passkey. A changed route shows the sheet again, saying so first.

## Paying for an order now

As drawn (28 December 2026; docs/spec/business-links.md §16.11). An order from a linked business's price list is paid as soon as they accept it, or later on their terms.

- **How will you pay?** on the review, after the note: two rows with a round tick, Pay now first ("Once they accept, by wallet or transfer"), Pay later ("You have ₦320,000 left to use · 30 days to pay"). The words under them turn over softly with the choice (still when the phone asks for less motion). With Pay now alone there is no choice, only its words.
- **The pay sheet** comes up by itself as they accept, once, if the chat is open and nothing is being typed: "Pay ₦56,000" over "Bayo Rice Mills accepted your order", the rows Pay from wallet (what is in it · Free) and Pay by transfer, and until when. Then the PIN sheet as for any bill. Closed, it stays on the slip.
- **The slips** have five steps (Placed, Accepted, Paid, On the way, Delivered), and say what is next in their two lines. To pay: the stamp "To pay", Pay by transfer and Pay from wallet at the foot, View order on its own row. The seller's says Not paid yet, with no Accept or Ready before it is paid. Not paid in time: Cancelled, "Nobody owes anything", Order again. Cancelled once paid: three steps (Cancelled, On its way, In your wallet), Refund waiting with Add money (the seller alone), Refund to send with Mark it sent, then Refunded.
- **No bill slip** of its own in the chat for such an order: its bill is a row in View order ("Bill INV-0008 · Paid · kept in Bills") and in Bills. An order paid later has its bill's slip as before.
- **View order** and the order's pages on both sides have the money as rows under the total: how it was paid and when, where a refund is, its bill. Paid, Cancel asks with what happens to the money.
- **Bills**: orders to pay now come first under what needs you ("pay by 10:42 tomorrow"), and are said beside Left to pay, never in it. Invoices: Waiting for payment.

- **Why one waits.** Where orders are accepted by themselves, a new order that is not says so on its slip's second line ("It waits for you: you have only 1 bag left") and over Accept on its page, with the item named.
- **Money back for what did not come.** The order stays Delivered, all five steps done. The delivery's slip, or the agreed count's, says how much is on its way, until it is back; then a slip of its own does ("₦5,600 is back in your wallet · For what did not come"). The seller short of it sees Refund waiting with Add money. All came stays on the delivery's slip.

- **Who can pay later** (Orders settings › Paying later, between Accepting and Customers: "4 businesses · 1 needs a limit"). A line of what it means, then **Need a limit** (amber: "No limit set. Their orders wait for you"), then **Can pay later**: the limit and the days under each name, what is left at the end (amber at ₦0), or what is owed with no limit. "Let another business pay later" opens "Which business?", those who pay now with how often they order. Nobody yet: "Everyone pays now", and the way to let one.
- **One business's page**, from there and from any of its orders ("Rivers Foods's orders"): the switch Can pay later; on, it opens softly to **Up to how much** (A limit, with what they owe and what is left as it is typed, or No limit; neither ticked until chosen, and Save waits for it), Days to pay, Raise the invoice. Off, only Their statement. Stopping it is asked first, with what they still owe.
- **Paid later, on the slips**: "They pay later, within 30 days"; over the limit, "It waits for you: it is ₦36,000 over their limit", and on its page what they have left and what accepting means. Money back for what did not come of a bill already paid has its own slip on the order's four steps, and on the bill **Money back** or **Taken off**.
- **The switch a business had of its own** says until when it works. A week before it stops, a card in the Taskiem chat says so, with Open Orders settings.

Pictures: `pay-later-settings`, `pay-later`, `pay-later-which`, `pay-later-choose`, `pay-later-terms`, `pay-later-stop`, `pay-later-off`, `pay-later-notice`, `pay-later-none`, `pay-later-note`, `order-later-chat`, `order-later-over`, `bill-money-back`, `order-pay-review`, `order-pay-sheet`, `order-pay-buyer`, `order-pay-seller`, `order-pay-paid`, `order-pay-seller-page`, `order-pay-waits`, `order-pay-seller-waits`, `order-pay-seller-missing`, `orders-settings-on`.

## Buying without connecting first

As drawn (28 December 2026; docs/spec/business-links.md §16.12). A business orders from any shop in Find a business, at the shop's prices, and pays once the order is accepted. Connect is still there, quieter.

- **A product's page** (Find a business): "Order from Bayo Rice Mills" at the foot, where "Connect to order" was; under the price, "Shop price. You pay once they accept" ("Your price from them" when linked). **Connect** is a row under Sold by ("For special prices, offers and paying later"); asked, "You asked to connect" with Withdraw. Closed: "They are not taking orders right now", the button off.
- **A business's page**: Order is the filled button, Connect a round one beside Share, and "Visit their page" a row. With no shop, Connect stays the filled button.
- **The shop** says "Shop prices", with "Connect for special prices" under its name. **The review** has no Make an offer and no Ask for a quote; a quiet line says what they see of us and that a chat opens.
- **The chat** says "Not connected" under the name, on both sides and in the list. A paper slip begins it: the seller's "First order from them" (kind and area, since when on Taskiem) with Block and Connect; the buyer's "You are not connected yet" with Connect. An ask is a slip where it was made, with Withdraw, or Not now and Accept. It comes in softly (still when the phone asks for less motion). Accepted: the line "You are connected with Rivers Foods".
- **The tools tray** has no Make an offer and no Statement until connected. **Contact info**: "Not connected · first ordered today", then Connect with and Block in the place of End link.
- **Block** asks first and says what becomes of the orders: "Order PO-0001 is declined", or "is cancelled and ₦56,000 goes back to them".

Pictures: `meet-seller`, `meet-buyer`, `meet-asks`, `meet-seller-asked`, `meet-tools`, `meet-contact`, `meet-shop`, `meet-review`, `meet-connect-sheet`, `meet-block-sheet`.

## The other ways to order

As drawn (28 December 2026; docs/spec/business-links.md §16.13). An order typed, spoken, sent from Supplies, put together by a ready-made tool or written by the seller says how it is paid, and asks only where the seller lets the business pay later.

- **In the Taskiem chat** an order is a slip (`BuySlip`): "Order to Dangote Stores", its total, number and lines, "You pay once they accept" (or two rings, Pay now ticked and Pay later with what is left), where it goes, Cancel and **Send order**. Sent, the slip turns where it lies: the stamp Sent and View order. Left, Not sent. "yes" typed sends it as it is ticked. A voice note's has what was heard on top. **Several** are one slip, a business each, "You pay" picked for each where there is a choice; Send both.
- **A business not connected yet**: its face, "You are not connected yet", and what ordering at its shop's prices means. **Which of two**: a strip each, with the area.
- **Accepted, to pay**: a slip of its own with Pay by transfer and Pay from wallet, or, for one who may not pay, who is asked ("Ada is asked to pay, by 10:42 tomorrow") and View order. Pay from wallet pressed on WhatsApp or Telegram opens the order's page with the wallet's sheet.
- **Automatic reorders** (`ApprovalChatCard` with `reorder`): each supplier's order with how it is paid before Approve; then a line each of what became of it ("Dangote Stores: sent, paid in 14 days").
- **An order the seller wrote**: To confirm, "They wrote it for you" and "You pay as you confirm"; Cancel, and Confirm and pay (Confirm, asking how in a sheet, where they let us pay later), View order on its own row. The seller's: Waiting, then "They confirmed it", Not paid yet. **Its page** has Payment before Cancel, and the button says "Confirm and pay ₦156,000".
- **Supplies**: a draft says "You pay once they accept."; Approve and send asks how first where there is a choice.

Pictures: `buy-typed`, `buy-typed-later`, `buy-sent`, `buy-two`, `buy-two-sent`, `buy-not-connected`, `buy-which`, `buy-to-pay`, `buy-asked`, `buy-reorder`, `buy-reorder-approved`, `wrote-buyer`, `wrote-buyer-later`, `wrote-how`, `wrote-seller`, `purchase-confirm-pay`, `purchase-confirm-later`, `supplies-draft`, `supplies-how`.

## Debtors (18 December 2026)

Called "Who owes you" until 27 December 2026: one short word everywhere it is
a name (the topic, the menu row, the card, the page, on the phone, the web and
WhatsApp). Sentences and questions keep theirs ("Who owes you?", "Nobody owes
you anything").

As drawn with the founder (17 December 2026; docs/spec/app-finishing-touches.md, items 2 and 3, drawings 1 to 10). The phone app (`chat/owing.dart`) and the web chat (`ChatOwing.tsx`) draw the same.

- **The customer picker** in Someone owes you and Send a customer their balance (a form field the server marks `picker: customer`): typing searches the customers, a row each with their face, name and "Owes ₦55,000 · 1 debt" (red when late, amber when due soon). A name that is no one's exactly says "No customer is called that. Did you mean" over the close ones, then "No, a new customer “…”" last (Someone owes you only). Picked, the customer sits in a soft box with Change. The form sends the customer's id; what was asked is shown by name. The buttons say what they do: Save debt, Send.
- **Someone paid** is its own sheet: the customer with what they owe and how late, How much? with ₦, Cash or Transfer (Cash first; a transfer asks which account), then "It pays" (oldest first, Choose to pay one first): each invoice with its due date, how late in red, the amount and "Paid in full" or "₦5,000 of it" in the accent; money over what they owe in a note ("kept as credit for ispend, taken off their next invoice"); "Still owing after this" over the buttons; the button "Record ₦17,000". Recorded from the Taskiem chat, its card lands there.
- **The Debtors card** under "who owes me", on the phone a page of a debt book ("Paper slips"): "Debtors", the total as the figure, "5 customers · 1 late", a row each, late first (red "38 days late"), then the biggest; due soon in amber ("due Fri"). One due by a time says it: "Late since 5:00 pm" in red from that time, "Today, 5:00 pm" in amber (24 December 2026). Two who may be one: "X and Y may be the same customer." with Merge (the owner only; which name to keep is asked, Undo after). Remind all (asks "Send to N customers?") and Record payment, side by side. It reads the list live, so it is right whenever the chat is read.
- **A row tapped**: the customer's sheet: their face, "Owes ₦55,000", debts, how late, their number masked; What they owe, a row each (what for, the invoice, due, late); Record payment, Send a reminder (asked first), Merge with another customer (the owner).
- **Payment recorded**: "Payment recorded", the amount, "From ispend · Transfer"; each invoice it paid ("Paid" in the accent, or "Part paid"); "Kept as credit"; "ispend owes nothing now."; Undo (asked first; undone, the figure struck and "Payment undone" in red) and Receipt (the invoice's receipt, to read or share: receipts go to the customer by themselves, so nothing is sent twice).

## Receipts

Every payment's receipt comes into the chat it was paid in, on both sides, as a card of its own: "Receipt · RCT-2026-0042" in sentence case with Paid (or Voided), the amount, who paid ("You paid Kola Supplies"; the seller's copy "Vedhub paid you · Taskiem sent this for you"), then For, Paid by and Still to pay as lines of facts, View receipt and, where its PDF can be read, Download PDF in the accent. Over it, the line the server gave that side as a notice ("You paid ₦1,400 from your wallet"). A voided receipt's card turns Voided, its amount struck, and a notice says "Receipt RCT-2026-0042 was voided: the payment was undone." A credit note's card says what happened to the money, "Credit with Kola Supplies" and its amount, and View credit note.

The receipt's page is a simple page: the business small and grey, "Receipt RCT-2026-0042", the amount as the page's one figure and "Paid in full" (or what is still to pay, or Voided); rows of Received from, Date, Paid by, For invoice, For order; Paid, Still to pay and the total as rows with their figures; Check this receipt with its link; Download PDF and Share side by side at the foot. A credit note's page is the same. The business's own Taskiem chat gets one notice per receipt, "Received ₦1,400 from Vedhub · RCT-2026-0042", which opens it.


## Sales between two parties

As drawn ("Sales between two parties", 13 December 2026; docs/spec/invoices-and-money-log.md §6.8). Each chat has its sales: the business's chat with a customer, the person's chat with a business, a linked business's chat (either side). Its ⋯ menu has "Sales" first, with a grey note at its end, the count and what was sold ("14 · ₦486,500", read once the chat has slid in); a linked chat's Contact info has the same row. A customer with no thread (Telegram) has them on the business's order page: a row "Sales to Ngozi" under the customer, with the count and the figure (`chat/sales.dart`, `chat/storefront_orders_page.dart`).

- **The list** (`SalesListPage`): the server's title in the head ("Sales to Vedhub", "Purchases from Kola Supplies", "Your orders with Ada's Kitchen") and one grey line under it ("14 sales since March 2026", `TkPageScreen(sub:)`); four soft tiles: Sold (Bought on the buyer's side), Paid with its receipts, Still owed (Still to pay) in amber while anything is, Their credit with you (Your credit with them) with its credit notes; the search ("Search a reference, item or amount", asked of the server as typed); All, To pay, Part paid, Paid, Cancelled; the sales by month, newest first, each a row: a bag for an order, a page for an invoice of no order, what it was, its references and day, the amount whole and its state in words under it (To pay and "₦31,250 left" amber, Paid green, Cancelled grey with the amount struck). Thirty, then Show more. Nothing found is said for the filter or the words.
- **A sale** (`SaleDetailPage`): "Order P-F8N6E3" in the head, "Sale to Vedhub · 10 Dec" under it; what it was, the amount as the page's one figure, a pill (Paid in full, "₦31,250 still to pay", Cancelled) and the bar of its stages, Ordered (No order, faint), Invoiced, Paid, half filled when part paid (`TkStageBar`). Then "What happened": a rail of round icons, green when done (`TkTimeline`), each step its title from this side's view and time (Lagos) ("You ordered", "ismarty billed you", "You paid ₦8,000"; the seller's "Vedhub ordered", "You invoiced Vedhub", "Vedhub paid ₦1,400": §6.8 "A sale's words"), its words, an order's progress as small pills with their times (`TkProgressChips`; a cancellation grey) and its document in a box with a hairline (`TkDocBox`): its first row what it is and its number (`head:`, "Their invoice  INV-0001"), then its lines and figures, then View order, View invoice, View receipt or View credit note, opening the business's own pages (the order, the invoice, the receipt and credit note pages of `chat/receipts.dart`), the person's receipt from their chat, and the PDF where a side has no page (the person's invoice and order, the buyer's receipts); a voided document says Voided, its figures struck. Still to pay as a row at the end.
- **The foot**: See in chat (soft) and one filled button: Pay ₦X for the person and the buyer (the person: Pay by transfer or Pay from my wallet, as the card's two ways; the buyer: as the bill's card), Remind them for the seller of an invoice still owed, Invoice this order for the seller of an order with no invoice (asked first), else Download all (one PDF of every document, in the app's PDF viewer). Where another button takes the place, Download all is under the head's ⋯. See in chat goes back to the chat at the newest step that came in a message, the chat opened around it (`?around=`) with the message in the middle, flashed, and the round button back to the newest; dimmed when no step came in a message.
- **Invoice this order** is also in the business's order page's ⋯ when the server would make it (not a linked business's order, not paid in full, no invoice yet); a refusal is said in the server's words.
- With large text the time goes under a step's title, a document's figures under their words, and the stages' words on one line under the bar.
- **A link both ways** (its role `both`: they supply you and buy from you; the founder's drawing "Sales and purchases with a linked business", December 2026): the ⋯ menu's note and Contact info's row say how many of each, only the sides with any ("2 sales · 3 purchases", "3 purchases"), both sides read (`?side=seller`, `?side=buyer`). The page is "With ismarty", "2 sales · 3 purchases since November 2026" under it, and a switch under the head (`TkSegments`: Sales | Purchases). It opens on the side the card it came from is on (`SalesWith.link(side:)`; `openSaleOf` looks on both sides), else the only side with anything, else the side with the newest sale (`landingSide`); the side chosen is kept while the page is open. The side with nothing says so calmly ("No sales to ismarty yet", "No purchases from ismarty yet"); neither side with anything, one empty page with no switch ("No sales or purchases with ismarty yet"). Purchases: Bought, You paid, You still owe (amber), Your credit with them; a row a truck, our order's number then theirs ("PO-0012 · their INV-0001 · 13 Dec"); a purchase's page "You still owe ₦17,000", the stages Ordered, Billed, Paid. A link one way keeps its one page, no switch.

The review, 22 December 2026 (You and Settings): Delete your account says
what happens as four rows; Your standing's headline is in the page's colour
(red only on the state) with Appeal in words under the decision it applies
to; Start something's kinds are rows with round ticks and its error one red
line; Chats with nothing yet has a grey round (`TkEmpty(calm: true)`), the
Taskiem row and its logo unchanged; the WhatsApp number in groups; the page
"Sign in on a new phone" with its why as a plain line (Today's notice keeps
"Add a way to sign in on a new phone."); phone numbers never split across
lines (`keepPhonesWhole`); Your orders' states in grey words; Team's + a
plain head icon.

The review, 22 December 2026 (selling, pages a business makes, chats
around the edges, the business's settings): Stock's + a plain head icon;
a long name on Debtors said whole; a page's only list or board has
its name under the page's title, its groups headed by their own names
(Open, Done), a board's "Tap a card…" under ⋯; a row's amber state grey
(red and the page's other colours kept); one money column at the row's
end; yes/no cells a round tick; every pick-one sheet ticks the chosen at
its end (no square boxes, no letters); the Taskiem chat's tools panel grey
round icons, lines whole (a tray since 25 December); a numbered answer of names and amounts as rows;
"How your chats are kept" a row on a person's and a group's info, the words
a tap away; the "/" picker's kind starts the line, its figure and state at
the end; a chat head's line in two lines, never cut; Settings', App lock's,
Fingerprint's and Withdrawal account's sentences under ⋯; "I deliver for
other businesses" a switch; a payer rule's title its account alone. Linked
businesses and the deliveries pages are kept as they were (the founder's
choice).

The review, 22 December 2026 (invoices, money coming in, ordering as a
customer): Invoices' + a plain head icon; Payments' long names in two
lines; What you buy titled alone, the supplier under it; a payment's page
says the bank's capitals as a name; a money row's title and line whole in
as many lines as they need (Money's Recent, the Wallet, Transactions); the
week's money card has one filled button, Get the statement in words; an
order's page states in grey (red for what did not go ahead); a hidden
contact on Left without ordering reads "•••1234".

The review, 24 December 2026 (Payroll, Team, Tasks): a person's week is
green only on days they clocked in, as the server names them; a warning
with a button under its words keeps finger room round the button; a day's
two times are each a finger high, "to" the second's; a payment sent again
shows what the failed ones come to, "to N people"; a run that cannot be
worked out says why on its page.
