---
id: building/git
title: Git
area: building
also_called: [GitHub, GitLab, Bitbucket, repository, pull request, merge request, keep workflows in Git, version control, platform-led, git-led, deploy from Git, managed in Git, sync, access token]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: [the Growing Business plan or Enterprise, the technical parts turned on, a repository of your own]
on: [web]
sources: [web/src/pages/Settings.tsx, web/src/pages/Editor.tsx, api/git.go, api/environments.go, api/workflows.go, api/governance.go, api/server.go, engine/access/access.go, engine/billing/plans.go, engine/billing/service.go, engine/runtime/approvals.go, docs/git.md, docs/environments.md]
verified: 593a35549
---

# Git

## What it is

**This page is for businesses with programmers. If you do not know what Git is, you do not need it, and nothing in Taskiem is missing without it.**

A **workflow** is a job that Taskiem does by itself, step by step, such as sending a receipt. **Git** keeps every version of a team's files in a **repository**, on GitHub, GitLab or Bitbucket. You can join one environment of your business to one repository, so that your workflows are kept there too.

For example, a delivery company in Ibadan has two programmers. When one publishes a changed workflow in Taskiem, a pull request opens on GitHub, so the other can read it.

There are two ways:

- **Platform-led:** you build in Taskiem. Each publish also puts a copy in the repository, as a pull request.
- **Git-led:** you build in the repository. Each push to the branch goes live in Taskiem.

## When to use it

- Your programmers read each other's changes on GitHub, GitLab or Bitbucket.
- You want a copy of your workflows outside Taskiem.
- You write workflows as files and want them to go live from there.

## Words you will see

- **Repository**: the place where Git keeps your files.
- **Branch**: one line of versions in a repository, often `main`.
- **Commit**: one saved change in a repository.
- **Push**: to send commits to the repository.
- **Pull request**: a change that waits for others to read it. GitLab calls it a merge request.
- **Sync**: one time that Taskiem read the repository to make it live.
- **Environment**: a place where workflows run. `prod` is your real work.
- **Access token**: a key that lets Taskiem into the repository.
- **Webhook**: the message that the repository sends Taskiem after a push.
- **Run**: one time that a workflow did its job.

## Where to find it

- **Web:** in the menu, under **Settings**, choose **Secrets & settings**. Under **Advanced**, tick **Show the technical parts**. Choose the environment at the top, then go down to **Git**. On a small screen, press **Menu** at the bottom first.
- **Phone:** it is not in the app. Open Taskiem in your phone's browser.
- **Chat:** it is not in chat.

## Who can use it

An owner and an admin. Others do not see **Git** on the page. It is in the Growing Business and Enterprise plans, not in Starter Trader.

## How to

### Send a copy to the repository each time you publish

This is **Platform-led**, the safer way to start. Your repository cannot change anything in Taskiem.

**On the web**

1. At your Git host, make an access token for that repository only. It needs to read and write its contents and its pull requests.
2. In Taskiem, open **Secrets & settings**, choose the environment, and go down to **Git**.
3. Choose the **Host**, and leave **Mode** on `Platform-led`.
4. Type the **Repository**, such as `owner/name`, and the **Branch**.
5. Paste the **Access token** in its box, and nowhere else. Never send it in a chat.
6. Press **Connect**.

**On the phone**

You cannot do this in the app.

**In chat**

You cannot do this in chat.

**What happens next:** Taskiem reads the branch, and then says "Connected". It also shows a webhook address and secret, which this way does not need. From now on, a publish goes live at once and also opens a pull request. The page says "Pull request for prod:" with its address. Merging it changes nothing in Taskiem.

**To undo it:** press **Disconnect**. Pull requests that were opened stay in your repository.

### Make the repository the place where you build

This is **Git-led**.

**Read this first. After it, each push to the branch goes live by itself, for real customers and real money.** It goes live in the environment you joined, and also in every other environment that takes versions `when published`, `prod` too. So if you are only trying, first set `prod` to take versions `by promotion from` a test one, on **Environments**.

**On the web**

1. In the repository, put the workflows in a folder `flows` and their tests in `tests`. A workflow's file ends in `.wd.json`, and a test's in `.test.json`. You can copy a workflow's file from its **JSON** tab.
2. Make an access token that can read the repository's contents.
3. In Taskiem, open **Secrets & settings**, choose the environment, and go down to **Git**.
4. Choose the **Host**. Under **Mode**, choose `Git-led`.
5. Fill in **Repository**, **Branch** and **Access token**. Read **What a push does.**, which names every environment a push reaches. Then press **Connect**, and agree when it asks.
6. Copy the **URL** and the **Secret** that show, and add them to the repository as a webhook for push events. **The secret is shown only once.**
7. Press **Deploy from main now** to do it the first time.

**On the phone**

You cannot do this in the app.

**In chat**

You cannot do this in chat.

**What happens next:** it says "Sync started". Taskiem checks every workflow and runs every test. If one is wrong, nothing goes live. If all are right, the new versions are live, and new runs use them. Runs already going finish on the version they started with. Workflows from the repository can then only be read in Taskiem. Workflows that are not in the repository stay as they are.

**To undo it:** press **Disconnect**. What is live stays live, and you can change those workflows in Taskiem again.

### See if a push went live

**On the web**

1. Open **Secrets & settings**, choose the environment, and go down to **Git**.
2. Read the table: **Requested**, **Commit**, **Status** and **Result**. It has the last 20.

**On the phone**

You cannot do this in the app.

**In chat**

You cannot do this in chat.

**What happens next:** if it failed, **Result** says why, such as a test that did not pass. Correct the file and push again. The old versions go on working.

**To undo it:** there is nothing to undo here. To go back to an old version, take the change back in the repository and push.

### Change the token

**On the web**

1. Make a new token at your Git host.
2. In **Git**, paste it in **Access token (leave empty to keep the current one)**, and press **Save**.
3. Then stop the old token at your Git host.

**On the phone**

You cannot do this in the app.

**In chat**

You cannot do this in chat.

**What happens next:** Taskiem uses the new one at once. Nobody can read a token back.

**To undo it:** paste another token.

### Stop using Git

**On the web**

1. In **Git**, press **Disconnect**, and agree when it asks, such as "Disconnect owner/name?"

**On the phone**

You cannot do this in the app.

**In chat**

You cannot do this in chat.

**What happens next:** it says "Disconnected". Taskiem forgets the token and the webhook secret. Workflows that are live stay live. Nothing in your repository changes. Remove the webhook there yourself.

**To undo it:** connect again. You need a token again, and you get a new webhook secret.

## Every setting

### The Git connection

- **What it does:** joins one environment to one repository.
- **Choices:** the boxes in the table.
- **Starts as:** not connected.
- **When you change it:** press **Save**. If you change the host, the address or the repository, you must paste a token again.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Secrets & settings**, **Git**.

| Box | What to put | Starts as |
| --- | --- | --- |
| **Host** | `GitHub`, `GitLab` or `Bitbucket Cloud` | `GitHub` |
| **API URL** | Only for a company's own GitHub or GitLab server. Empty for github.com, gitlab.com and bitbucket.org | Empty |
| **Mode** | `Platform-led` or `Git-led` | `Platform-led` |
| **Repository** | `owner/name`. For Bitbucket, `workspace/repo_slug` | Empty |
| **Branch** | The branch that Taskiem reads, or that pull requests go into | `main` |
| **Workflows directory** | The folder with the workflows | `flows` |
| **Tests directory** | The folder with the tests | `tests` |
| **Access token** | The key from your Git host | Empty |
| **Atlassian account email** | Only for Bitbucket, and only with an API token of a person's account | Empty |

### What each way does

- **What it does:** compares the two modes.
- **Choices:** `Platform-led` or `Git-led`, one for each environment.
- **Starts as:** `Platform-led`.
- **When you change it:** from `Git-led` to `Platform-led`, you can change those workflows in Taskiem again if no other environment is `Git-led`.
- **Who can change it:** an owner or an admin.
- **Where:** web, **Git**, **Mode**.

| | Platform-led | Git-led |
| --- | --- | --- |
| Where you change a workflow | Taskiem | The repository |
| What makes it live | **Publish** | A push to the branch, or **Deploy from main now** |
| What you see on the workflow | "Pull request for prod:" after a publish | "This workflow is managed in Git" |
| Is **Publish** there? | Yes | No |
| What if a file is deleted in the repository? | Nothing | Nothing. The workflow stays |
| Approval policies kept as files | No | Yes, from the `policies` folder, if you joined `prod` or an environment that takes versions by promotion |

#### When a second person is needed

- **To connect:** if a two-person rule is on, or the environment takes versions by promotion, a new **Git-led** connection waits for another owner or admin. The page says **Waiting for a second person.**, and the others are told. They open **Git** for that environment and press **Approve**, or **Reject** with a reason. Whoever asked is told, and may press **Take back**. Until somebody agrees, nothing changes: the old connection, or none, stays.
- **To approve a run:** nobody can approve a run of a workflow that they made. For one from Git, that means whoever wrote or pushed the change, or pressed **Deploy from main now**. Taskiem knows them by email.
- **When Taskiem cannot tell who made it,** two different people must approve each request. This is always so for Bitbucket, and for the first sync. To avoid it on the other hosts, let your programmers use the same email there as in Taskiem.

## Messages it sends

When a **Git-led** connection waits for a second person, the other owners and admins are told. Whoever asked is told the answer. Nothing else is sent: a sync that failed shows only in the table, so look there after a push. Connecting, disconnecting and each deploy are written in the audit log.

## If something goes wrong

| What it says | Why, and what to do |
| --- | --- |
| "auth is required to connect a repository, or to change its provider, api_url or repo" | Paste an access token |
| "repo and branch are required, and paths stay inside the repository" | Fill in **Repository** and **Branch**. A folder cannot have `..` in it |
| "cannot read branch main of owner/name", with a reason | Check the names, and that the token is not old and can read this repository |
| "this workflow is managed in Git: change flows/receipts.wd.json in owner/name and push" | Change that file in the repository |
| "prod deploys from Git: merge to its branch instead" | You cannot promote into it. Merge in the repository |
| "only a Git-led environment deploys from Git" | Change **Mode** first |
| "a Git-led connection needs a second person: not whoever asked for it" | Another owner or admin must agree |
| "Waiting for a second person. Nothing changes until they approve it." | You sent it. Another owner or admin answers it under **Git** |
| "a Git-led connection here is asked for by a person and approved by another, not by an API key" | A person must do it |
| "the Starter Trader plan does not include Git integration; upgrade on the Billing page" | Change your plan |
| "The pull request for prod could not be opened", with a reason | The version is live. Correct the token. Then press **Open the pull request** on the workflow, or publish again |
| "this workflow version came from Git and Taskiem cannot tell who made it, so two different people must approve; you are the only person who can" | An owner gives another person the role that approves |

### I pushed, and nothing happened

Look at the table under **Git**. If there is no new line, the webhook is missing or wrong, or you pushed to another branch. Press **Deploy from main now**. If you lost the webhook secret, press **Disconnect** and connect again.

### Git is not on the page

Turn on **Show the technical parts**, and check that you are an owner or an admin. It is not in the Starter Trader plan.

## What it does not do

- It does not keep your data, customers, passwords or connections in the repository. Only workflows, their code, tests and policies.
- It does not join one environment to two repositories.
- It does not delete a workflow because its file was deleted.
- It does not put back an old version when the same old push is sent again. Only the newest commit on the branch goes live.
- It does not tell anybody when a sync fails.

## Questions people ask

**I don't know what Git is. Am I missing something?** No. Build in Taskiem as usual.

**Which way should we choose?** **Platform-led**, unless your team already writes workflows as files.

**Can both ways be on?** Yes, on different environments.

**Does a merge of Taskiem's pull request change what is live?** No. In that way, it is only your record.

**Can someone who sees the repository see our passwords?** No. A workflow holds only the names of secrets. Never type a password in a workflow.

## Related

- Environments (`building/environments`): test places and promotion.
- Code and JSON (`building/code-and-json`): a workflow as a file.
- Publish a workflow (`building/publish-a-workflow`): making a version live in Taskiem.
- Two-person rules (`building/two-person-rules`): when changes wait.
- Approval policies (`building/approval-policies`): who must approve what.
- Plans and limits (`settings/plans-and-limits`): what each plan has.
