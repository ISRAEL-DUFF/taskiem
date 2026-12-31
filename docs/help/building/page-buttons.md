---
id: building/page-buttons
title: Buttons on a page
area: building
also_called: [add a button, action button, row button, approve button on a page, confirm button, opens a tool, filled in form, once only button, show button only when, new ticket button, mark as delivered, tell a run, signal, button is grey, button missing]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web]
sources: [web/src/pages/PageEditor.tsx, web/src/pages/PageEditorParts.tsx, web/src/pages/Pages.tsx, web/src/pages/MadeToolSheet.tsx, web/src/canvas/StepPanel.tsx, web/src/lib/pages.ts, api/pages_actions.go, api/pages_choices.go, api/pages_runs.go, engine/pages/actions.go, engine/pages/check.go, engine/pages/pages.go, engine/wd/model.go, engine/access/access.go, engine/pages/starters/leave.json, engine/pages/starters/deliveries-today.json, mobile/lib/chat/pages_page.dart]
verified: 593a35549
---

# Buttons on a page

## What it is

A button lets people do the work from the page itself. It can stand at the top for the whole page, or on each row of a list or a table.

For example, Ada's page **Deliveries today** has a **Delivered** button on each row. Musa presses it. A small form opens with that delivery already filled in. He presses **Next**, then **Yes**, and the row says delivered.

A button does one of three things:

| Pressing it | Example |
| --- | --- |
| **Opens a tool's form, filled in** | **New ticket**, or **Delivered** on a row |
| **Tells a run something, after a Yes** | **Confirm**, when a job is waiting to hear that a delivery came |
| **Opens a run's approval** | **Approve**, when a payment waits for the owner |

Most businesses need only the first.

## When to use it

- Staff read the page, then go to another place to do the work.
- The same words are typed each time, and a button could fill them in.
- Only one person should take each job.

## Words you will see

- **Tool**: a small form your business made that does one job, such as adding a ticket.
- **Row**: one line in a list or table, such as one delivery.
- **Workflow**: a job Taskiem does by itself. A **run** is one time it did the job.
- **A waiting run**: a run that stopped until somebody says something, such as "it came".
- **Approval**: a step where a person must say yes before the run goes on.
- **Value**: one answer in the tool's form.
- **Filter**: the search or choice at the top of the page.

## Where to find it

- **Web, for the whole page:** in the menu, open **Build**, choose **Pages**, press the page, then **Change**. Press **Add a part** and choose **Buttons**.
- **Web, for each row:** in the same place, press **Change** beside a list or a table, and go to **Buttons on each row (up to two)**.
- **Phone and chat:** you cannot make buttons there. On the phone, people can press them.

## Who can use it

Owners and admins make buttons. An owner can make a role with **page.edit** for others.

Pressing one is a different matter:

| The button | Who can press it |
| --- | --- |
| Opens a tool's form | Owner, admin, builder and operator. If the tool is for some roles only, only those. |
| Tells a run something | Owner, admin, builder and operator. If the workflow is for some roles only, only those. |
| Opens an approval | The person or role the request is waiting for |

A cashier, shift manager, approver, auditor or viewer who may open the page sees a tool's button in grey, with "Your role does not use tools." A button that tells a run something is grey too. To let a cashier press it, an owner or admin can add the **Operator** role to that person, under **Members & keys**. That role allows other things too, so check it first.

A button never gives a person more rights than their role has.

## How to

### Add a button for the whole page

You need a tool that is in use. The starters bring theirs. See Make a page.

**On the web**

1. Open the page and press **Change**.
2. Press **Add a part**, choose **Buttons**, and press **Add**.
3. Press **Add a button** if there is none yet.
4. In **It says**, type the words, such as "New ticket".
5. Leave **Pressing it** on **Opens a tool's form, filled in**.
6. In **Which tool**, choose the tool. Leave each value on **Asked when pressed**.
7. Press **Move up** until the buttons are where you want them.
8. Press **Save draft**, **Publish**, then **Publish** again.

**What happens next:** staff see the button after you publish. Nothing runs until somebody presses it and says yes. If the tool sends a message or pays, it does that only after the yes.

**To undo it:** press **Remove** under the button, then save and publish. The tool itself stays.

### Add a button to each row

**On the web**

1. Open the page, press **Change**, and press **Change** beside the list or table.
2. Go to **Buttons on each row (up to two)** and press **Add a button**.
3. In **It says**, type the word, such as "Delivered".
4. In **Which tool**, choose the tool that changes a row.
5. For the value that says which row, choose **From the row**, then **Its number**.
6. For the new state, choose **These words** and type it exactly as the tool knows it, such as `delivered`.
7. Leave the others on **Asked when pressed**.
8. Press **Save draft**, **Publish**, then **Publish** again.

**What happens next:** each row has the button. The form opens filled in, and the person still checks it and says yes. Try it once yourself on a test row.

**To undo it:** press **Remove** under the button, then save and publish.

### Show a button only on some rows

For example, show **Approve** only while a request is pending.

**On the web**

1. In the row button's settings, go to **Show Button 1 only when**. Your button's own words stand in place of "Button 1".
2. Press **Add a condition**.
3. Choose the column, then **is**, then type the words as they are in the table, such as `pending`.
4. Save and publish.

**What happens next:** other rows do not have the button. This is to keep the page tidy.

**To undo it:** press **Remove** beside the condition, then save and publish.

### Let only the first person take it

For example, **Take this job**: two riders must not take the same one.

**On the web**

1. In the settings of a button that opens a tool, tick **Once for each row: the first person to use it takes it**. For the whole page it is **Once: the first person to use it takes it**.
2. Save and publish.

**What happens next:** after one person uses it, others see who took it and when, for example "Already done: Ada Obi took it at 16:40 on 31 Dec." On a button for the whole page, once means one time only, for everybody. Use it there with care.

**To undo it:** take the tick off, then save and publish.

### Let a button tell a waiting run something

This is for a workflow that stops to wait for word. The person who builds your workflows must first allow it. In the workflow, they open the step that waits, tick **A page's button can send this**, and publish. Until then, this choice is not in the list, and a line under **Pressing it** says why. Anyone who may start that workflow and open the page can then press the button.

**On the web**

1. In the button's settings, set **Pressing it** to **Tells a run something, after a Yes**.
2. In **Which workflow**, choose the workflow. In **Tells it**, choose the word it waits for.
3. For a row's button, choose **Which run**. **The one waiting for this row** is the usual one. In **The row is known by**, choose the column that the workflow uses to know the row, such as Order number.
4. For a button for the whole page, fill in **What the run waits for**.
5. Save and publish.

**What happens next:** pressing it asks, with the row's name, for example "Confirm: ORD-12?". After **Yes, confirm** the run goes on at once with its next step, which may send a message or pay. A press cannot be taken back.

**To undo it:** remove the button, then save and publish. Runs that already went on do not go back.

### Let a button open an approval

You need a workflow with an approval step.

**On the web**

1. In the button's settings, set **Pressing it** to **Opens a run's approval**.
2. Choose **Which workflow** and **At which approval**.
3. In **The run's number is in**, choose the column of your table that holds the run's number. The workflow must have written it there.
4. Save and publish.

**What happens next:** the button opens the request, and the person reads it and decides there. The rules of the approval stay the same. A person it is not waiting for sees "This approval is not waiting for you."

**To undo it:** remove the button, then save and publish. The request is still in **Approvals**.

## Every setting

### It says

- **What it does:** the words on the button.
- **Choices:** 1 to 30 letters.
- **Starts as:** empty. You must fill it in.
- **When you change it:** staff see the new words after you publish.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a button.

### Pressing it

- **What it does:** says what the button does.
- **Choices:** **Opens a tool's form, filled in**; **Tells a run something, after a Yes**; **Opens a run's approval**. The second and third are in the list only when a workflow can use them.
- **Starts as:** Opens a tool's form, filled in.
- **When you change it:** the settings under it change, and you fill them in again.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a button.

### Which tool

- **What it does:** the tool whose form opens.
- **Choices:** your business's tools that are in use.
- **Starts as:** the first tool in the list. Check it.
- **When you change it:** the values you set for the old tool are cleared.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a button that opens a tool.

### Each value of the tool

- **What it does:** says how each box of the tool's form is filled in.
- **Choices:** the table below.
- **Starts as:** Asked when pressed.
- **When you change it:** the form opens with it filled in. The person can still change it before saying yes.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a button that opens a tool, under **Which tool**.

| Choice | What goes in the box |
| --- | --- |
| **Asked when pressed** | Nothing. The person types it. |
| **From the row** | A column of that row, or **Its number**. For row buttons only. |
| **From a filter at the top** | What the person chose or searched for on the page |
| **These words** | Always the same words, up to 200 letters. It is not offered for personal details, such as a phone number. |

If the person may not see a private column in full, the box stays empty and they type it.

### Once: the first person to use it takes it

- **What it does:** lets the button be used one time only.
- **Choices:** on or off. On a row's button it is once for each row.
- **Starts as:** off.
- **When you change it:** it works after you publish.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a button that opens a tool.

### Which workflow, and what to tell it

- **What it does:** chooses the waiting work that the button tells.
- **Choices:** **Which workflow**, **Tells it**, and for a row **Which run**: **The one waiting for this row** or **The one whose number is in a column**. Then **The row is known by** or **The run's number is in**. For the whole page, **What the run waits for**.
- **Starts as:** the first workflow that can be told, and the row's first column. Check them.
- **When you change it:** the button tells the other run after you publish.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a button that tells a run something.

### At which approval

- **What it does:** chooses the approval step that the button opens.
- **Choices:** the approval steps of the workflow under **Which workflow**. Then **The run's number is in** for a row, or **The run's number** for the whole page.
- **Starts as:** the first approval of the first workflow.
- **When you change it:** the button opens the other approval after you publish.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a button that opens an approval.

### Show it only when

- **What it does:** shows a row's button only on some rows.
- **Choices:** up to three conditions, and all must be true. Each is a column that **is**, **is not**, **is empty** or **is not empty**.
- **Starts as:** Always.
- **When you change it:** rows show or lose the button after you publish.
- **Who can change it:** owners, admins and roles that may change pages.
- **Where:** web, the page editor, a row's button, **Show … only when**.

## Messages it sends

A button sends no message by itself. The tool, or the next step of the run, may send one or pay somebody. Read what your tool does before you put it on a page. Customers never see the button.

## If something goes wrong

When you save or publish:

| What you see | What to do |
| --- | --- |
| "A button needs a label of up to 30 letters, like New ticket." | Fill in **It says**. |
| "The page's buttons are 1 to 3." | A **Buttons** part has none. Add one, or remove the part. |
| "… opens the tool new-ticket, which the business does not have." | The tool was removed or turned off. Turn it on, or choose another. |
| "… opens an approval of the workflow …, which the business does not have." | Choose another workflow. |
| "… cannot tell confirm:" and a reason | The workflow is not in use, or does not allow pages to tell it. Ask the person who builds your workflows to tick **A page's button can send this** on the step that waits. |
| "No tool or workflow to press yet" when you add **Buttons** | Make a tool first, or add a starter that brings one. |

When somebody presses it:

| What they see | Why | What to do |
| --- | --- | --- |
| The button is grey: "Your role does not use tools." | Their role cannot use tools. | An owner or admin can add a role that can. |
| The button is grey: "Your role does not use this button." | Their role cannot tell a run something. | An owner or admin can add a role that can. |
| The button is grey: "Only admin can use Decide on leave." | The tool is for some roles only. | One of them does it, or an owner changes who may use the tool. |
| "This tool is not available any more." | The tool was removed or turned off after you published. | Turn it on, or change the button. |
| The button is not on a row | A condition under **Show … only when** is not true, or its words are not spelled as they are in the table. | Check the words. |
| "Already done:" with a name and time | The button works once. | Nothing. |
| "This has moved on: it is not waiting for Confirm any more." | No run is waiting for this row. If it says so on every row, **The row is known by** has the wrong column. | Check the column. |
| "There is no approval here to open." | Nothing is waiting, or the column does not hold the run's number. | Check the column. |

### How many

| Limit | How many |
| --- | --- |
| Buttons in a **Buttons** part | 3 |
| Buttons on each row | 2 |
| Letters on a button | 30 |
| Conditions for showing it | 3 |
| Letters in **These words** | 200 |

## What it does not do

- A button does not run a tool without asking. The person always says yes, except for a tool that only looks something up.
- It does not work on many rows at once.
- It does not open a web address, call a phone number or start a WhatsApp chat.
- It does not start a workflow that is not a tool.
- Hiding a button with a condition does not stop a person who may use the tool in another place.

## Questions people ask

**Can a button pay a rider?**
Only if your tool or workflow pays. The person says yes, and any approval you set must still happen.

**Do I have to make a tool first?**
Yes. The quickest way is a starter, or **Describe it**, which can make one with the page.

**Why does the form ask for the phone number again?**
That person may not see it in full, so Taskiem does not fill it in for them.

**Can the button be red or green?**
No. You choose its words only.

**Can one button do two things?**
Not by itself. A tool can do several things, so put them in the tool.

## Related

- The parts of a page (`building/page-parts`): lists, tables and boards that hold buttons.
- Change a page (`building/change-a-page`): saving, publishing and who may open it.
- Make a page (`building/make-a-page`): starters whose buttons are ready.
- Your business's own pages (`building/your-pages`): what staff see when they press.
- Your own tools (`chat/your-own-tools`): what a tool is and who may use it.
- Approvals (`building/approvals`): how a request is decided.
- What each role may do (`team/what-each-role-may-do`): who may use tools.
