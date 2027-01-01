---
id: building/approval-policies
title: Approval policies
area: building
also_called: [who must approve what, approval limit, approval rules, approval matrix, amount that needs the owner, two signatures, two approvers, levels of approval, credit limit approval, policy JSON, step_up, second factor for approvals, escalate, approval time limit]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin]
needs: [a workflow with an approval step that names the policy]
on: [web]
sources: [web/src/pages/Policies.tsx, web/src/ui.tsx, web/src/App.tsx, api/governance.go, api/server.go, engine/policy/policy.go, engine/decide/decide.go, engine/runtime/approvals.go, engine/wd/model.go, engine/access/access.go, docs/governance.md]
verified: 593a35549
---

# Approval policies

## What it is

An approval policy is a rule about who must say yes. It can look at the amount. For example: any approver may agree a payment up to ₦500,000, but above that the owner must agree too, with a passkey.

You write the rule once, give it a name, and any number of workflows can use it. A **workflow** is a job that Taskiem does by itself, step by step. The policy matters only when a step of a workflow asks for approval and names it.

**Do you need this page?** Most small businesses do not. A step in a workflow can ask one role for a yes without any policy, and what your staff may pay is set in **Pay people**. Policies are written as code, so this page is for the person who builds your workflows.

## When to use it

- Big amounts need more people, or the owner, and small ones do not.
- Two people must agree before something goes out.
- The person who approves must prove it is them.
- A request must not wait for ever.
- Several workflows should follow the same rule, and you want to change it in one place.

## Words you will see

- **Approval policies**: the page with all your rules.
- **Version**, such as v2: each time you save, you make a new version. The old one is replaced.
- **Active**: the version in use.
- **Pending**: a version that waits for a second person to agree to it.
- **Policy (JSON)**: the rule itself, written as code. JSON is a way to write settings with curly brackets and quotes.
- **subject**: what the workflow shows to the approver, such as the amount and the name.
- **CEL**: the kind of formula used after `when`, such as `=subject.amount_naira > 500000`.
- **step_up** and **second factor**: the proof the approver gives: a WhatsApp PIN, a code or a passkey.
- **Run**: one time that a workflow did its job.

## Where to find it

- **Web:** in the menu, under **Build**, choose **Approval policies**. If you see only the word **Build**, press it to open it. On a small screen, press **Menu** at the bottom first.
- **Phone:** it is not in the app. Open Taskiem in your phone's browser.
- **Chat:** you cannot see or change policies in chat.

## Who can use it

- **An owner and an admin** can see policies and save them.
- **A builder, operator, approver, auditor and viewer** can see them, with no buttons.
- **A shift manager, a cashier and others** do not have the page in the menu.

It is in every plan, and you do not need to turn on **Show the technical parts** to open it.

## How to

### Write a policy

Saving makes the policy live at once, unless your business asks for a second person. New requests in every workflow that names it follow it from then on.

**On the web**

1. In the menu, under **Build**, choose **Approval policies**.
2. Under **Save a policy version**, type a **Name** in small letters, with `_` for a space, such as `payments`.
3. In **Policy (JSON)**, change the example to your own rule. A full example is under "The policy, line by line" on this page.
4. Look under the box. If it says "This is not valid JSON, so it cannot be saved.", something is mistyped. Correct it: **Save** is off until then.
5. Press **Save**. Read what the page says under the button, and correct the rule if it warns you.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** the page says "Policy saved", and the version says **Active** or **Pending**. The boxes are cleared. The page warns you if nobody holds a role that you named, or if every rule has a condition. If it waits for a second person, they are told. The policy does nothing until the approval step of a workflow names it.

**To undo it:** save the earlier rule again as a new version. A policy cannot be deleted.

### Change a policy

**On the web**

1. In the menu, under **Build**, choose **Approval policies**.
2. On the policy, press **Edit as new version**. Its name and rule are copied into the boxes.
3. Change the rule, and press **Save**.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat.

**What happens next:** the new version takes the old one's place. Runs that already started keep the version they started with, so a request that waits now is not changed.

**To undo it:** open **Its other versions** on the policy, copy the text of the old one, and save it under the same name.

### Agree to a colleague's change

You need this only if **A new approval policy version needs a second person** is on in **Secrets & settings**.

**On the web**

1. In the menu, under **Build**, choose **Approval policies**.
2. Find the version that says **Pending** and "Waiting for a second person to approve it."
3. Read it. Press **Approve** to put it in use. It does not ask again. Or press **Reject**, write why, and press **Reject** again.

**On the phone**

You cannot do this in the app. Open Taskiem in your phone's browser.

**In chat**

You cannot do this in chat. It is not in the list you get with `approvals`.

**What happens next:** after **Approve**, the page says "Approved" and the version is in use. After **Reject**, it leaves the page. Until then the old version stays in use. The person who saved it is told your answer, with the reason.

**To undo it:** save the old rule again as a new version.

### Use a policy in a workflow

The policy's name goes in the workflow's approval step, in place of a role. How to do it is on the page about approval steps. The step must also show the approver the amount, under the same name that your rule uses, such as `amount_naira`.

**On the web**

Open the workflow, open its approval step, and name the policy there. Then publish the workflow.

**On the phone**

You cannot change a workflow's steps in the app.

**In chat**

You cannot do this in chat.

**What happens next:** the next run follows the policy.

**To undo it:** choose a role in the step instead, and publish again.

## Every setting

### Name

- **What it does:** what workflows call the policy by.
- **Choices:** small letters, digits and `_`, starting with a letter, up to 63 characters.
- **Starts as:** empty. The grey `high_value_disbursement` is only an example.
- **When you change it:** saving under another name makes another policy. The first stays as it is.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Approval policies**, **Save a policy version**.

### Policy (JSON)

- **What it does:** says who must approve what, in which order, with what proof, and for how long.
- **Choices:** the lines in "The policy, line by line".
- **Starts as:** an example with two rules, which uses roles your business may not have. Change it before you save.
- **When you change it:** runs that start after you save use it. Runs already going keep the old version.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Approval policies**, **Save a policy version**.

#### The policy, line by line

This one says: above ₦500,000 an approver and then the owner must agree, each with a passkey. Anything else needs one approver. After 24 hours with no answer, it is refused.

```json
{
  "description": "Payments above ₦500,000 need an approver, then the owner.",
  "rules": [
    {
      "when": "=subject.amount_naira > 500000",
      "levels": [{ "role": "approver" }, { "role": "owner" }],
      "step_up": "passkey"
    },
    { "levels": [{ "role": "approver" }] }
  ],
  "timeout": "24h",
  "on_timeout": "reject"
}
```

| Line | What it does | Choices | If you leave it out |
| --- | --- | --- | --- |
| `description` | A note for people who read it | Any words | No note |
| `rules` | The rules, tried from the top. The first that fits is used, and the rest are not read | At least one | It cannot be saved |
| `when`, in a rule | When this rule fits | A formula that starts with `=` and reads `subject` | It always fits. Put a rule like this last |
| `levels`, in a rule | Who must agree, in order. Level 2 is asked only after level 1 agrees | At least one | It cannot be saved |
| `role`, in a level | Whose yes is needed | A role: `owner`, `approver`, or a business role such as `finance`. If nobody holds it, the page says so when you save | It cannot be saved |
| `count`, in a level | How many different people must agree at this level | 1 to 20 | 1 |
| `step_up`, in a rule | The weakest proof that is taken. Something stronger always works too | `whatsapp_pin`, `totp` (a code from an authenticator app) or `passkey` | No proof is asked |
| `timeout` | How long the whole request may wait, all levels together | A number and `m`, `h` or `d`, such as `30m`, `24h` or `2d` | It waits until somebody answers |
| `on_timeout` | What happens when the time runs out | `reject` (refused), `fail` (the step fails), or `escalate:owner` (one person with that role is asked once, for the same time again, then it is refused) | `reject` |
| `constraints` | Three safety rules, in the next table | See there | All three as they start |
| `channels` | Nothing today | A list of words | Nothing |

| Safety rule in `constraints` | What it does | Starts as |
| --- | --- | --- |
| `forbid_self_approval` | The person who asked, or who wrote or published the workflow, may not agree | `true` |
| `distinct_approvers` | One person may agree at one level only, so two levels mean two people | `true` |
| `allow_sole_approver` | If only one person in the business could ever agree, they may agree to their own request, and it is recorded | `true` |

If the workflow's own step sets a time limit or what happens after it, the step's wins over the policy's.

## Messages it sends

Nothing is sent when a policy goes live at once.

When a version waits for a second person, the other owners and admins are told "Approval policy payments waits for a second person". The one who saved it is told when it is approved or rejected, with the reason. It is in the bell, and on a linked chat app or by email if they chose that.

When a workflow uses the policy, each person who must agree is told that something waits, once for each level.

## If something goes wrong

### It would not save

| What it says | What to do |
| --- | --- |
| "This is not valid JSON, so it cannot be saved." | A comma, quote or bracket is missing. Correct it, and **Save** comes on |
| "Nothing changed: payments version 3 already says exactly this." | You saved the same rule again. No new version was made |
| "policy names are lower-case letters, digits and _" | Use a name such as `big_payments` |
| "policy: at least one rule is required" | Add a rule |
| "policy: rules[0] needs at least one level" | Say who must agree. Rules are counted from 0, so `rules[0]` is the first |
| "policy: rules[0].when must be an expression starting with =" | Put `=` at the start of the formula |
| "undeclared reference to 'amount'" | Write `subject.` before the name, such as `subject.amount_naira` |
| "policy: rules[0].levels[0].role "no such" is not a role name" | A role has no spaces |
| "policy: rules[0].levels[0].count must be between 1 and 20" | Lower the number |
| "policy: rules[0].step_up must be whatsapp_pin, totp or passkey" | Use one of the three |
| "policy: timeout: invalid duration "2 days"" | Write `2d` |
| "policy: on_timeout must be reject, fail, or escalate:<role>" | Use one of the three |
| "policy: on_timeout needs a timeout" | Add `timeout` |
| "policy: json: unknown field "colour"" | That line does not exist. Check the spelling |

### Other trouble

| What you see | Why, and what to do |
| --- | --- |
| "a policy change needs someone other than its author to approve it" | You saved it. Another owner or admin must agree |
| "version 4 is active" | Somebody answered already. Load the page again |
| A workflow will not publish: "approval policy "payments" has no active version" | The name is misspelled, or its first version still waits for a second person |
| A run failed: "approval policy "payments": no policy rule matches" | No rule fitted. Add a last rule with no `when` |
| "You do not have access to this. An owner can give it to you, under Team." | Your role cannot open the page |
| A request goes to nobody but the owner | The role in the policy is misspelled, or nobody holds it |

## What it does not do

- It has no form with boxes and buttons. The rule is written as code.
- It does not change what your staff may pay in **Pay people**. That limit is set there.
- It does not change requests that already wait.
- A policy cannot be deleted. Its old and rejected versions stay under **Its other versions**.
- It does not know a person by name. It names roles. To ask one person, use a business role that only they hold.

## Questions people ask

**I only want the owner to agree to payments above ₦500,000. Must I learn code?** For what staff pay in **Pay people**, no. Set a limit there. For your own workflows, copy the example on this page and change the number.

**Can one person be two of the approvers?** No, unless the policy has `"distinct_approvers": false`.

**The amount is in kobo in my workflow. What do I write?** The number as the workflow shows it. ₦500,000 is `50000000` in kobo.

**Does the owner count for every role?** Yes. An owner may answer for any role in a policy.

**Which proof is strongest?** `passkey`. It takes nothing weaker.

## Related

- Approvals (`building/approvals`): answering a request.
- Ask for a yes in a workflow (`building/approval-steps`): naming a policy in a step.
- Two-person rules (`building/two-person-rules`): asking for a second person when a policy changes.
- What staff may pay (`paying/what-staff-may-pay`): limits with no code.
- Members and roles (`team/members-and-roles`): business roles.
- Git (`building/git`): policies kept in a repository.
