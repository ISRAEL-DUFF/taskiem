---
id: schools/turning-schools-on
title: Turning Schools on
area: schools
also_called: [turn on schools, school mode, I run a school, school area, set up my school, Schools is off, School tab, bursar role, gate role, exam officer, head teacher, teacher role, who can see the school, turn schools off, school menu missing]
for: [owner, staff]
who_can_see: [owner, admin, operator, auditor, viewer, bursar, exam_officer, head_teacher]
who_can_change: [owner]
needs: []
on: [web, phone]
sources: [web/src/pages/Schools.tsx, web/src/lib/settingsMenu.ts, web/src/lib/navGroups.ts, web/src/App.tsx, web/src/pages/Areas.tsx, web/src/pages/Settings.tsx, web/src/pages/StartSomething.tsx, web/src/pages/Members.tsx, mobile/lib/main.dart, mobile/lib/screens/sign_up.dart, mobile/lib/school/school_tab.dart, mobile/lib/school/school_setup.dart, mobile/lib/school/school_clearance.dart, api/schools.go, api/schools_results.go, api/areas.go, api/start.go, engine/areas/areas.go, engine/access/access.go, engine/schools/schools.go]
verified: b3899a269
---

# Turning Schools on

## What it is

**Schools** is the part of Taskiem for running a school. It holds the students, their families, the classes and terms, the fees, clearance and results.

It is off until an owner turns it on. Turning it off hides it and deletes nothing.

## When to use it

- You run a nursery, primary or secondary school and want its pages.
- You signed up as another kind of business, and now you want Schools.
- A page says "The Schools area is off for this business."
- You want your bursar, your gate man, your exam officer, your head teacher or your teachers to use Taskiem, each seeing only their own part.
- You no longer want the school's pages in the menu.

## Words you will see

- **Schools**: the school's pages, in the menu on the web.
- **School**: the school's tab at the bottom of the phone app.
- **Role**: what a person may see and do in your business.
- **Bursar**: the role for whoever runs the fees office.
- **Exam officer**: the role for whoever sets up results and brings in the score sheets.
- **Head teacher**: the role for whoever checks, approves and publishes results.
- **Teacher**: the role for a teacher who brings in scores for their own subjects and classes.
- **Gate**: the role for whoever lets children in. It shows the gate page and nothing else.
- **Members & keys**: the page where you give people their roles.

## Where to find it

- **Web, while Schools is off:** in the menu, open **Settings**, then **Schools**. Only an owner has this line.
- **Web, once Schools is on:** in the menu, open **Schools**, then the **Settings** tab. Only an owner has this tab.
- **Phone, once Schools is on:** the **School** tab, then under **Go to**, tap **School settings**. The phone cannot turn Schools on the first time, because this page is not there yet.
- **Chat:** you cannot turn Schools on or off in chat.

## Who can use it

Only an owner turns Schools on or off. Everybody else who opens the page reads "Schools is on. Only an owner turns it on or off."

Schools is on every plan. **Money and invoices** comes on with it, because fees need it.

Who sees what, once Schools is on:

| Role | What they get |
| --- | --- |
| Owner | Everything, with the settings, and children's names when they ask to see them |
| Admin, Operator | The students, families, classes, terms and fees, and they may change them. Not the school's settings |
| Bursar | The same as an Operator for the school, with invoices |
| Exam officer | The school's pages to look at, and the setting up of results |
| Head teacher | The same as the Exam officer, and the approving of results |
| Auditor, Viewer | The school's pages to look at, and nothing to change |
| Teacher | **Results** only, for what they teach. No fees and no money |
| Gate | The gate page only |
| Any other role, such as Cashier | Nothing of the school |

Some things in Schools may not be on for your business yet: messages to families, account numbers through the wallet, voice, and the families' own page.

## How to

### Start a new business as a school

**On the web**

1. Sign up for Taskiem.
2. When Taskiem asks what you do, choose **I run a school**.
3. Finish signing up.

**On the phone**

1. Open the Taskiem app and sign up.
2. When Taskiem asks what you do, choose **I run a school**.
3. Finish signing up.

**What happens next:** Schools is on, with Money and invoices. The shop, orders and stock pages are off. You can turn them on later. No Bursar role is made this way. The Operator role does the same work for the school.

**To undo it:** an owner turns Schools off in the school's settings.

### Turn Schools on for a business you already have

**On the web**

1. In the menu, open **Settings**, then **Schools**.
2. You may see **Also add a Bursar role (students, families, classes and invoices), to give whoever runs the fees office**. It is ticked already. Untick it if you do not want that role.
3. Tick **Turn on Schools**.

**On the phone**

This cannot be done on the phone the first time. Turn Schools on in the web.

**What happens next:** you read "Schools turned on". **Schools** comes into the menu for you and for everybody whose role may see the school. On the phone, the **School** tab takes the place of **Orders**. Nobody gets a message. If the role was made, you read "The Bursar role is ready: give it to people under Members & keys."

The Bursar role is made only on the Enterprise & Regulated plan. On another plan Schools comes on without it, and nothing says so. Give your bursar the **Operator** role instead. The Exam officer, Head teacher and Teacher roles are made on every plan.

**To undo it:** untick **Turn on Schools**, and press **Turn off**. Nothing is deleted.

### Give someone in your school their role

**On the web**

1. For the Exam officer, Head teacher and Teacher roles, first open **Schools**, then **Results**, then **Set-up**, and press **Save set-up** once. Taskiem makes the three roles then.
2. In the menu, open **Members & keys**, then press **Invite someone**.
3. Type the person's **Email** and **Name**. For a person already in your business, type the same email they have there and leave the name empty.
4. Under **Roles**, tick the role: **bursar**, **operator**, **exam_officer**, **head_teacher**, **teacher** or **gate**.
5. Untick **viewer**. It is ticked for you, and it lets a person see the school's fees and money. A teacher or a gate man should not have it.
6. Press **Send the invitation**.

**On the phone**

Do this on the web, in **Members & keys**.

**What happens next:** the person sees only what the role allows. Somebody whose only role is **gate** sees the gate page and nothing else, on the web and on the phone. Only an owner can give the **gate** role.

**To undo it:** in **Members & keys**, press the × beside the role, and agree. If it was their only role, they leave the business.

### Turn Schools off

The school's pages go from everybody's menu at once. The daily close stops, no more fee reminders go to families, and the gate page stops working. Families' fees are still owed, and your staff cannot see them until you turn Schools on again.

**On the web**

1. In the menu, open **Schools**, then the **Settings** tab.
2. Untick **Turn on Schools**.
3. Read "Turn off Schools?" and what stops. Press **Turn off**. To stop, press **Keep it on**.
4. If workflows of yours use the school, they are named. Press **Turn off anyway** if you still want to.

**On the phone**

1. Open the **School** tab.
2. Under **Go to**, tap **School settings**.
3. Turn off **Schools**.
4. Read what stops, and tap **Turn off**. To stop, tap **Keep it on**.
5. If workflows of yours use the school, they are named. Tap **Turn off anyway** if you still want to.

**What happens next:** the web says "Schools turned off". The phone says "Schools is off", and the School tab goes. Students, families, classes, terms, fees and results are all kept. **Money and invoices** stays on. Nobody gets a message.

**To undo it:** turn Schools on again, on the web. Everything is back as it was.

## Every setting

### Turn on Schools

On the phone this is called **Schools**, with "Students, fees, clearance, the gate" under it.

- **What it does:** shows or hides the whole school part, for everybody in the business.
- **Choices:** on or off.
- **Starts as:** off. It starts on if you chose **I run a school** when you signed up.
- **When you change it:** on works at once. Off asks first and says what stops. It hides everything and deletes nothing.
- **Who can change it:** an owner only.
- **Where:** web and phone. The first time, on the web only.

### Also add a Bursar role

- **What it does:** makes a role called **bursar**, for whoever runs the fees office. It may see and change students, families, classes, terms, fees and invoices.
- **Choices:** ticked or not.
- **Starts as:** ticked. You see it only while Schools is off and the business has no Bursar role.
- **When you change it:** the role is made when you tick **Turn on Schools**. Nobody has the role until you give it to them.
- **Who can change it:** an owner only. The role is made only on the Enterprise & Regulated plan.
- **Where:** web only.

The other settings on this page belong to other features: students' account numbers, the discount and cash thresholds, family page links, reminder wording and payment plan grace. Each is explained with its own feature.

## Messages it sends

None. Nobody is told when Schools is turned on or off. A person you invite to a role gets the invitation, as any new member does.

## If something goes wrong

| What you read | What it means | What to do |
| --- | --- | --- |
| "The Schools area is off for this business. An owner turns it on in Settings > Schools." | Schools is off. | An owner opens **Settings**, then **Schools**, on the web and ticks **Turn on Schools**. Anyone else asks an owner. |
| "the Schools area is off; an owner turns it on in Settings > Schools" | The same, said by the phone or by another page. | Ask an owner to turn it on, on the web. |
| "only an owner turns the Schools area on or off" | You are not an owner. | Ask an owner. |
| "Schools is on. Only an owner turns it on or off." | You may look at this page but not change it. | Ask an owner if it must change. |
| **Set up Schools** opened a page of technical settings. | From **What your business uses**, that button opens **Secrets & settings**. | Find the box called **Schools** on that page and tick **Turn on Schools** there. |
| There is no Bursar role after you turned Schools on. | Your plan does not have roles of your own. | Give your bursar the **Operator** role. |
| There is no Exam officer, Head teacher or Teacher role. | Taskiem makes them when the results set-up is first saved. | Open **Schools**, then **Results**, then **Set-up**, and press **Save set-up**. |
| My teacher or my gate man can see the fees. | They have another role too, most often **viewer**. | In **Members & keys**, press the × beside that role. |
| I cannot see **Schools** in the menu. | It is off, or your role does not show the school. | Ask an owner to turn it on, or to change your role in **Members & keys**. |
| I cannot see the **School** tab on the phone. | It is off, or your role does not show the school. A teacher has **Results** there instead. | Ask an owner. |

## What it does not do

- It does not turn on the first time from the phone or from chat.
- It does not give anybody a role. You do that in **Members & keys**.
- It does not delete anything when you turn it off.
- It does not send reminders or take the daily close while it is off. A workflow of yours that uses the school stops at that step.
- It does not give parents an account. A parent opens the family's page from a link.

## Questions people ask

**Is Schools a different app?** No. It is a part of Taskiem that you turn on.

**Do I pay more for it?** No. Schools is on every plan.

**Can I have a school and a shop in one business?** Yes. Turn on the parts you need in **Settings**, **What your business uses**.

**Will I lose my students if I turn it off?** No. Turn it on again and they are all there.

**Where did Orders go on my phone?** The **School** tab takes its place. Orders still open from **Today**, if the Orders part is on.

**Can my bursar change the school's settings?** No. Only an owner.

**Can the gate man see who owes and how much?** The gate page shows no amounts.

**What do I do after turning it on?** Add your classes, then a session and its terms. Then bring in your students.

## Related

- Classes, sessions and terms (`schools/classes-and-terms`): the first thing to add.
- Bringing in students from a file (`schools/import-students`): add everybody at once.
- The school's overview (`schools/overview`): how the term's fees stand.
- What your business uses (`settings/what-your-business-uses`): the other parts of Taskiem.
- Members and roles (`team/members-and-roles`): inviting people and giving them roles.
- What each role may do (`team/what-each-role-may-do`): every role in full.
- The gate (`schools/the-gate`): what the person at the gate sees.
- Setting up results (`schools/results-set-up`): makes the roles for exams.
