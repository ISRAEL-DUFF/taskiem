---
id: building/environments
title: Environments
area: building
also_called: [test environment, staging, dev and prod, sandbox, promote, promotion, gate, test before going live, takes versions, by promotion from, when published, which environment, try a workflow safely]
for: [owner, staff]
who_can_see: [owner, admin, builder, operator, approver, auditor, viewer]
who_can_change: [owner, admin]
needs: [the technical parts turned on]
on: [web]
sources: [web/src/pages/Settings.tsx, web/src/pages/Editor.tsx, web/src/pages/Runs.tsx, web/src/pages/Dashboard.tsx, web/src/environments.tsx, api/environments.go, api/governance.go, api/server.go, engine/access/access.go, docs/environments.md]
verified: 593a35549
---

# Environments

## What it is

**This page is for people who build workflows by hand. If you do not know what an environment is, you do not need one.** Your real work already has its own place, and you can close this page.

A **workflow** is a job that Taskiem does by itself, step by step, such as thanking a customer who paid. An **environment** is a place where workflows run, with its own connections and passwords. Every business starts with two: `prod`, for real work, and `dev`, for trying things.

For example, a school's builder makes `staging`, with test passwords. A changed fee reminder goes to `staging` first. She tries it there, and only then sends the same version to `prod`, where parents get it.

## When to use it

- You want to try a changed workflow without touching real customers or money.
- You want nothing to reach your real work until it has run in a test place.
- You have test passwords from a bank or another service, and real ones.

## Words you will see

- **prod**: your real work.
- **dev**: a place to try things. It is there from the start.
- **Version**: one saved state of a workflow. Each environment runs its own.
- **Publish**: to make a version live.
- **Promote**: to take the version that runs in one environment and put it live in another.
- **Gate**: a rule that an environment takes versions only by promotion.
- **Run**: one time that a workflow did its job.
- **Technical parts**: extra parts of Taskiem that are hidden until somebody turns them on.

## Where to find it

You must turn on the technical parts first: in the menu, under **Settings**, choose **Secrets & settings**, and under **Advanced** tick **Show the technical parts**. An owner or an admin does this, and it is for the whole business.

- **Web, the list:** **Secrets & settings**, then **Environments**.
- **Web, what runs where:** open a workflow and choose its **Settings**.
- **Phone:** it is not in the app. Open Taskiem in your phone's browser.
- **Chat:** it is not in chat.

On a small screen, press **Menu** at the bottom first. While the technical parts are off, you see only `prod`, and **Environments** is hidden, unless one of them takes versions by promotion. `dev` is still there.

## Who can use it

- **An owner and an admin** add environments, set a gate, and promote.
- **Only an owner** lifts a gate, or moves it to another environment.
- **A builder, an operator and others who can see workflows** see the list, and cannot change it.

It is in every plan.

## How to

### Look at one environment

**On the web**

1. Open **Secrets & settings**, **Dashboard**, or **Activity**.
2. Choose the environment in the list at the top. In **Activity**, choose from **All environments** in the filters.

**On the phone**

You cannot do this in the app.

**In chat**

You cannot do this in chat.

**What happens next:** the page shows only that environment. On **Secrets & settings**, the secrets, variables, hosts and Git below the list are for the one you chose. Check the name before you change anything.

**To undo it:** choose `prod` again.

### Add an environment

**You cannot rename or delete an environment later.** Choose the name with care.

**On the web**

1. In the menu, under **Settings**, choose **Secrets & settings**, and go down to **Environments**.
2. Under **New environment**, type a name in small letters, such as `staging`.
3. Under **Takes versions**, leave `when published`, or choose another environment to take them from.
4. Press **Add**, and agree when it asks. It says again that this is for good.

**On the phone**

You cannot do this in the app.

**In chat**

You cannot do this in chat.

**What happens next:** it says "Environment added". With `when published` it gets every workflow that is live now. With a gate it starts empty. It has no passwords, connections or variables yet, so add those before you try anything.

**To undo it:** you cannot. You can leave it unused.

### Test before anything reaches your real work

**On the web**

1. Add an environment `staging` that takes versions `when published`.
2. In the same table, in the row `prod`, under **Takes versions**, choose `by promotion from staging`, and agree when it asks.
3. From now on, publish a workflow as usual. It goes live in `dev` and `staging`, and **not** in `prod`.
4. Open the workflow, press **Start run**, choose `staging` under **Environment**, and start it.
5. If it did what you want, choose **Settings** on the workflow and press **Promote v5 from staging**, with your own version number.

**On the phone**

You cannot do this in the app.

**In chat**

You cannot do this in chat.

**What happens next:** after step 2, nothing that is live changes. After step 5 it says "Promoted", and the next runs in `prod` use the new version. A run already going finishes on the old one. Nobody is told. **A test run is a real run: if `staging` has real connections, it sends real messages and pays real money.** Use test passwords there.

**To undo it:** to open the way again, an owner sets `prod` back to `when published`. To go back to an earlier version, publish it, then promote it.

## Every setting

### Takes versions

- **What it does:** says how a new version gets into this environment.
- **Choices:** `when published`: each publish goes live here. `by promotion from` another environment: only a version that runs there can come here. An environment that takes them from Git (git-led) says `from Git`. A platform-led one keeps its choices here.
- **Starts as:** `when published`, for `dev`, `prod` and a new one.
- **When you change it:** it says what changes, and asks first. It holds from the next publish or promotion. What runs now stays.
- **Who can change it:** an owner or an admin sets it. Only an owner lifts it or chooses another environment.
- **Where:** web, **Secrets & settings**, **Environments**.

### New environment

- **What it does:** adds a place where workflows run.
- **Choices:** a name of up to 32 small letters, digits, `-` or `_`.
- **Starts as:** `dev` and `prod` are there.
- **When you change it:** you can add more, but not rename or delete one.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Secrets & settings**, **Environments**.

### What each environment has of its own

- **What it does:** keeps the test place and the real place apart.
- **Choices:** none.
- **Starts as:** empty in a new environment, except the workflows.
- **When you change it:** a change in one does nothing in another.
- **Who can change it:** see the page for each.
- **Where:** web, choose the environment first.

| Own to each environment | The same for all |
| --- | --- |
| Secrets, connections, variables, allowed hosts, its Git connection | Your members and their roles |
| The version of each workflow that is live | The drafts and versions of a workflow |
| Its runs | Tables, customers, orders, approval policies |

**Schedules run only in `prod`.** In another environment, start the workflow by hand to try it.

## Messages it sends

None. Adding an environment, changing a gate, and promoting are written in the audit log.

## If something goes wrong

| What it says | Why, and what to do |
| --- | --- |
| "an environment name is up to 32 lowercase letters, digits, - or _" | Take out capitals and spaces |
| "dev exists" | There is one with that name. Use it, or choose another name |
| "only an owner lifts or moves the gate on prod" | Ask an owner |
| "promotion would go round in a circle through staging" | Each would wait for the other. Choose another |
| "prod does not take promotions from "dev"" | It takes them from another environment, or it has no gate |
| "nothing is deployed in staging" | Publish the workflow first |
| "staging runs version 5, not 2: only what ran there is promoted" | Only the version that is live there can go on |
| "promotion needs a second person: not the version's author, nor whoever deployed it to staging" | A two-person rule is on. Another owner or admin promotes it |
| "prod deploys from Git: merge to its branch instead" | This environment takes versions from Git |

### I published, but customers still get the old message

`prod` has a gate. Open the workflow, choose **Settings**, and see which version `prod` has. Press **Promote** there.

### I can't see Environments

Turn on **Show the technical parts**.

### It works in dev and fails in prod

`prod` has its own connections, secrets and variables. Choose `prod` at the top of **Secrets & settings**, and check that each one is there too.

## What it does not do

- It does not copy passwords, connections or variables from one to another.
- It does not keep test orders or test rows apart: tables and customers are the same everywhere.
- It does not run schedules outside `prod`.
- It does not change a version on the way. What ran in the test place is what goes live.

## Questions people ask

**Do I need this for my shop?** No. Everything works in `prod` without it.

**Is dev safe to play in?** It does what the workflow says. If you connected a real service there, it uses it.

**Can I delete an environment?** No.

**Which one do my customers see?** `prod`.

**Wetin be promote?** It takes the version you tried in one place and makes it live in another.

## Related

- Publish a workflow (`building/publish-a-workflow`): making a version live.
- Secrets and variables (`building/secrets-and-variables`): each environment has its own.
- Connections (`building/connections`): each environment has its own.
- Two-person rules (`building/two-person-rules`): a second person for `prod` only.
- Start a run (`building/start-a-run`): choosing where it runs.
- Git (`building/git`): taking versions from a repository.
