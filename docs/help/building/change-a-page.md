---
id: building/change-a-page
title: Change a page
area: building
also_called: [edit a page, publish a page, page editor, save draft, who can open a page, share a page with staff, hide a page, pin a page, pin to menu, unpin, tab in money, earlier versions, old version, bring back, undo a change to a page, export page, save as a file, delete a page, page filters, rename a page]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web]
sources: [web/src/pages/PageEditor.tsx, web/src/pages/PageEditorParts.tsx, web/src/pages/Pages.tsx, web/src/pages/AreaPageTabs.tsx, web/src/lib/pages.ts, web/src/ui.tsx, api/pages.go, api/pages_versions.go, api/pages_runs.go, api/pages_choices.go, api/readiness.go, api/ops_switches.go, engine/pages/pages.go, engine/pages/check.go, engine/pages/render.go, engine/access/access.go, mobile/lib/chat/pages_page.dart]
verified: 593a35549
---

# Change a page

## What it is

Every page your business made can be changed. You can rename it, choose who may open it, add or take away parts, and put a search at the top.

You work on a **draft**. Your staff go on seeing the page as it was until you press **Publish**.

For example, Ada's page **Leave** shows everybody's reasons for time off. She opens it, presses **Change**, ticks **admin** under **Who may open it**, and presses **Publish**. Now only owners and admins can open it.

## When to use it

- The page should be for some of your staff only.
- You want it in the menu, or as a tab in **Money** or **Orders**.
- You want people to search, or to see only their own rows.
- You changed something and it was better before.
- Nobody uses the page any more.

## Words you will see

- **Draft**: your changes, saved but not yet seen by staff.
- **Publish**: make the draft the page that staff see.
- **Part**: one thing on the page, such as a figure, a list or a board.
- **Filter**: a search box or a choice at the top, to show fewer rows.
- **Pin**: put the page in the menu, under **Your pages**.
- **Version**: the page as it was each time somebody published it.
- **Tool**: a small form that does one job. **Workflow**: a job Taskiem does by itself. A **run** is one time it did the job.

## Where to find it

- **Web:** in the menu, open **Build**, choose **Pages**, press the page, then **Change** at the top.
- **A draft that was never published:** press it in **Pages**. It opens where you change it.
- **Phone and chat:** a page cannot be changed there. On the phone it says "Change this page on the web."

## Who can use it

Owners and admins. An owner can make a role with **page.edit** to change pages, and **page.publish** to publish them. Without **page.publish** there is no **Publish** button: save the draft, and ask an owner or an admin to publish it.

Everybody else has no **Change** button. If they open the editor's address, it says "Changing pages is not part of your role."

If your business wants two people for publishing, the person who last saved the draft cannot publish it. Another person who may publish does it.

## How to

### Change a page and publish it

**On the web**

1. Open the page and press **Change**.
2. Make your changes.
3. Press **Save draft**. You see "Draft saved". The picture of a phone beside it shows the draft.
4. Press **Publish**. Taskiem says who will be able to open the page and which of your columns it shows. Read this.
5. Press **Publish** again, or **Not yet**.

If you press something in the menu before you save, Taskiem asks "Leave without saving?" Press Cancel to stay and save.

If another person saved the page while you were changing it, Taskiem names them and saves nothing yet. Press **Open what they saved** to take theirs and lose yours, or **Save mine over it** to replace theirs. Ask them first.

**What happens next:** staff see the new page at once, and Taskiem keeps the old one under **Earlier versions**. Nobody is sent a message.

**To undo it:** bring back an earlier version and publish it.

If it says "Put these right first:", there is a list. Press **Back to the page** and mend each one. The same words stand under the part they are about.

### Choose who may open it

**On the web**

1. Open the page and press **Change**.
2. Under **Who may open it**, tick the roles. With no tick, it is everyone in the business.
3. The ticks show every role in your business, also the ones you made. For a role nobody has yet, type its name in the box **Another role, like support** and press **Add**.
4. If it says "Nobody here has the role", check the spelling. You can still publish, but that role lets nobody in.
5. Press **Publish**, read who will be able to open it, and press **Publish** again.

**What happens next:** people with other roles no longer find the page, in the menu or in chat. If they open its link, they are told that it is not open to them. Owners, and people who may change pages, can always open it.

Think about what is on the page. People you let in see everything it shows, even from a table they could not open. Private details such as phone numbers stay partly hidden for people who may not see tables.

**To undo it:** take the ticks off and publish again.

### Pin a page to the menu

**On the web**

1. Publish the page first.
2. Press **Change**, and tick **Pin to the menu (up to five pages)**.

**What happens next:** it takes effect at once, with no need to publish. The page is in everybody's menu under **Your pages**, on the phone's **Today**, and among the chat's tools, for those who may open it.

**To undo it:** take the tick off.

### Put a page as a tab in Money, Orders or another part

**On the web**

1. Press **Change**.
2. Under **Also a tab under**, choose **Online shop**, **Orders**, **Stock**, **Money**, **Linked businesses** or **Schools**.
3. Press **Publish**, then **Publish** again.

**What happens next:** the page is a tab after Taskiem's own tabs there. On the phone it shows in **Money**, **Orders** and **Linked businesses** only. It may take a minute to show.

**To undo it:** choose **Nowhere else: on Pages only** and publish.

### Add a search, a choice, dates or Mine

**On the web**

1. Press **Change** and go to **Filters at the top**.
2. Press **A search**, **A choice**, **Dates** or **Mine**.
3. For a choice, pick a column under **Picks from**. Then give **The choices, with commas between**, such as `open, doing, done`.
4. For dates, pick the column under **By**.
5. For **Mine**, pick the column that holds the person's email or phone number.
6. Save and publish.

**What happens next:** every list, table and board that has the column follows the filter. Figures and charts do not. The names at the top are always **Search**, **Show**, **When** and **Mine**.

A button is missing when no part's table has a column for it, or when the page has one already.

**To undo it:** press **Remove** beside the filter, then publish.

### Bring back an earlier version

**On the web**

1. Press **Change** and go to **Earlier versions**. Each one says who published it, when, and what changed.
2. Press **Bring back** beside the one you want.
3. Say yes. If you have changes not published yet, they are lost.
4. Press **Publish**, then **Publish** again.

**What happens next:** after step 3 it is only your draft: "Version 1 is your draft now". Staff see it after step 4. Everything goes back, including who may open it and which tab it is under.

**To undo it:** bring back the version that was there before.

### Save a page as a file

**On the web**

1. Publish your changes first. The file has the published page, not changes you have not published. The screen says so.
2. Press **Change**, go to **Save as a file**, and press the button.

**What happens next:** your browser saves a file that ends in `.page.json`. It has what the page shows. It has no rows and nobody's details. Use it in another business with **Make from a file**. If a condition used a private column, it is left out, and Taskiem says so.

**To undo it:** delete the file.

### Delete a page

This cannot be undone. If you only want to hide it, choose who may open it, or unpin it.

**On the web**

1. Press **Change** and go to **Delete the page**.
2. Press **Delete the page** and say yes.

**What happens next:** the page goes for everybody, with all its earlier versions. Your tables, their rows and your tools stay. Nobody is sent a message.

**To undo it:** you cannot. If you may need it again, save it as a file first.

## Every setting

### Name

- **What it does:** the title at the top of the page, in the menu and in the lists.
- **Choices:** 1 to 60 letters.
- **Starts as:** the name you gave, or the table's name.
- **When you change it:** staff see it after you publish. The page's address and its word in chat stay the same.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, a page, Change, About the page.

### A line about it (optional)

- **What it does:** a short line under the title and in the list of pages.
- **Choices:** up to 200 letters, or empty.
- **Starts as:** empty.
- **When you change it:** staff see it after you publish.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, a page, Change, About the page.

### Who may open it

- **What it does:** says which roles can open the page.
- **Choices:** everyone in the business, or up to 20 roles. Owners always can.
- **Starts as:** everyone in the business. A page pinned from a tool starts with the tool's roles.
- **When you change it:** it counts after you publish. Then others no longer find the page.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, a page, Change, About the page.

### Pin to the menu (up to five pages)

- **What it does:** puts the page under **Your pages** in the menu.
- **Choices:** on or off. Five pages at most in the business.
- **Starts as:** off. It shows only after the page is published.
- **When you change it:** it changes at once, for everybody who may open the page.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, a page, Change, About the page.

### Also a tab under

- **What it does:** shows the page as a tab in another part of Taskiem as well.
- **Choices:** **Nowhere else: on Pages only**, **Online shop**, **Orders**, **Stock**, **Money**, **Linked businesses**, **Schools**.
- **Starts as:** Nowhere else.
- **When you change it:** it shows after you publish. The tab is there only while that part of Taskiem is on.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, a page, Change, About the page.

### Filters at the top

- **What it does:** lets people show fewer rows.
- **Choices:** up to four. One **Search**, one **Dates**, one **Mine**, and one or more choices. A choice has up to 20 answers and cannot use a private column.
- **Starts as:** a page made from a table has a search. Some starters bring their own. Others have none.
- **When you change it:** people see it after you publish.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, a page, Change, Filters at the top.

## Messages it sends

Nothing on this screen sends a message. Staff are not told that a page was published, changed or deleted. Tell them yourself. The **Audit log** keeps who did what.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "… saved this page while you were changing it. Your changes are not saved yet." | Another person saved the same page. | Press **Open what they saved** or **Save mine over it**. |
| **Save draft** is grey | Nothing changed since the last save. | Change something first. |
| "the page cannot be saved as it is", then a list | A part is not finished, such as a figure with no name or a heading with no words. | Mend it and save again. |
| "Put these right first:" | The page needs something, such as a table or tool that is gone. | Mend each line in the list. |
| "publish the page before pinning it" | Only a published page can be pinned. | Publish it first. |
| "5 pages are pinned already: unpin one first" | There is room for five. | Unpin another page. |
| "this page has no changes to publish" | It is the same as what staff see. | Nothing. |
| "a second person publishes pages in this business, and you saved this page's last changes: ask another owner or admin to publish it" | Your business wants a second person. | Ask another owner or admin to open it and press **Publish**. |
| "this page is published: deleting it needs the right to publish pages" | Your role may change pages but not publish them. | Ask an owner or an admin. |
| "Nobody here has the role cashiers, so it lets nobody in." | A role's name is spelled wrong under **Who may open it**, or nobody has that role yet. | Take the tick off and tick the right one, then publish again. |
| "That is more than your plan allows: fewer tools on the page, or a bigger plan." | Parts worked out by tools use runs each time somebody opens the page. | Take a tool part away, or an owner can move to a bigger plan. |
| "You do not have access to this. An owner can give it to you, under Team." | Your role may not change pages. | Ask an owner. |

**About the line on runs.** If a part is worked out by a tool, the editor says, for example, "About 40 runs a day from this page: 20 views a day, 2 tools each." It counts how often people opened the page in the last week. If your plan has a limit, the line gives that too.

### How many

| Limit | How many |
| --- | --- |
| Letters in the name | 60 |
| Letters in the line about it | 200 |
| Roles that may open it | 20 |
| Pinned pages in a business | 5 |
| Filters on a page | 4 |
| Answers in a choice | 20 |
| Parts on a page | 12 |

## What it does not do

- It cannot change a page's address or its word in chat. Make a new page for that.
- It cannot let in one person by name. It works by role.
- It does not change your tables.
- It does not join the changes of two people. One of the two is kept.
- The phone app and chat cannot change a page.

## Questions people ask

**I pressed Save draft. Why do my staff still see the old page?**
Save draft is only for you. Press **Publish** too.

**How do I hide a page for a while?**
Tick **admin** under **Who may open it** and publish. Then only owners, admins and people who change pages can open it.

**Does deleting a page delete my list?**
No. The rows are in your table, and the table stays.

**Does each person need to pin the page?**
No. You pin it once, for everybody who may open it.

**Can a cashier see money on a page I share?**
Yes, if the page shows it from your own table. For Taskiem's own invoices and customers, the person's role must also allow them.

## Related

- Make a page (`building/make-a-page`): starting a new one, and **Make from a file**.
- The parts of a page (`building/page-parts`): everything a page can show.
- Buttons on a page (`building/page-buttons`): what staff can press.
- Your business's own pages (`building/your-pages`): how staff use it.
- Two-person rules (`building/two-person-rules`): when another person must publish.
- Make your own role (`team/make-your-own-role`): a role for people who make pages.
- Plans and limits (`settings/plans-and-limits`): pages and runs in each plan.
