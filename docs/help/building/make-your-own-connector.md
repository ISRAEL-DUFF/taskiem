---
id: building/make-your-own-connector
title: Make your own connector
area: building
also_called: [custom connector, my service is not in the list, write a connector, WebAssembly, wasm, manifest, module, upload connector, Your connectors, disable connector, publish a connector, publisher, submit a connector, revoke a connector, connector SDK]
for: [owner, staff]
who_can_see: [owner, admin]
who_can_change: [owner, admin]
needs: []
on: [web]
sources: [web/src/pages/Connections.tsx, api/tenantconnectors.go, api/catalogue.go, api/server.go, cmd/taskiem/connectorpkg.go, cmd/taskiem/remote.go, cmd/taskiem/main.go, engine/access/access.go, engine/catalogue/checks.go, engine/wasmconn/wasmconn.go, engine/catalogue/revoke.go, docs/connector-sdk.md, docs/connector-submissions.md, examples/wasm-connector/manifest.yaml]
verified: 98fa5d1ab
---

# Make your own connector

## What it is

**This page is for software developers.** If you do not know what a manifest or a module is, you do not need it. Most businesses never do this.

A connector is the part of Taskiem that knows how to talk to one service. When Taskiem has none for a service you use, your developer can write one and upload it. After that it works like any other service in your business.

For example, a cooperative in Aba keeps its savings in a ledger program its developer wrote. The developer makes a connector for it. Now a workflow can record each member's ₦5,000 deposit there.

## When to use it

- The service you need is not in the **Connector catalogue**, and it has a way for programs to talk to it (an API).
- Your developer has made a new version of your connector.
- A version of your connector has a fault, and you want Taskiem to stop using it.
- You are a software company, and want every business on Taskiem to be able to use your connector.

If you only want to send news to a website once in a workflow, a full connector may be more than you need. See Steps for each service (`building/service-steps`).

## Words you will see

- **Manifest (.yaml)**: a file that says what the connector can do, which addresses it may reach, and what keys it asks for.
- **Module (.wasm)**: the program itself, in one file.
- **Id**: its name for programs. Yours starts with `x_`, such as `x_ledger`.
- **Version**: a number such as 1.0.0. A version never changes once uploaded.
- **Active**: the version in use.
- **Superseded**: an older version, replaced by a newer one.
- **Disabled**: switched off for good.
- **Command line**: the `taskiem` program a developer types commands into on their own computer.
- **Publisher**: a company that offers its connectors to every business on Taskiem.
- **Submission**: a version sent to Taskiem for review.

## Where to find it

- **Web:** in the menu, open **Build**, then **Connections**. Go down to **Your connectors**. It shows only when **Show the technical parts** is on. See Settings for the whole business (`settings/business-settings`).
- **Phone:** it is not in the app.
- **Chat:** it is not in the chat.
- **Command line:** `taskiem connector`. Run alone, it lists every command.

## Who can use it

An owner and an admin can upload and disable. So can somebody with a role of your own making that may upload the business's own connectors.

**Everybody else** does not have **Connections** in the menu.

For the command line, an owner makes an API key that has this permission, and gives it to the developer. See API keys (`settings/api-keys`). The key goes in the developer's own settings as `TASKIEM_API_KEY`. Never put it in the connector or in a chat.

## How to

### Write and test a connector

This is done on the developer's computer, with the command line.

**On the web**

There is no screen for this. Type these commands:

| Command | What it does |
| --- | --- |
| `taskiem connector init ./ledger` | Starts a new connector from an example |
| `taskiem connector build ./ledger` | Makes the module, `connector.wasm` |
| `taskiem connector validate MANIFEST MODULE` | Checks both files against the rules |
| `taskiem connector test ./ledger` | Runs its tests |
| `taskiem connector check MANIFEST MODULE` | Tries both files as an upload would |

**What happens next:** nothing is sent to Taskiem yet.

**To undo it:** there is nothing to undo.

### Upload your connector

**On the web**

1. In the menu, open **Build**, then **Connections**, and go down to **Your connectors**.
2. Under **Manifest (.yaml)**, choose that file.
3. Under **Module (.wasm)**, choose that file.
4. Press **Upload**.

A developer can do the same with `taskiem connector push MANIFEST MODULE`.

**What happens next:** the version shows in the table as **Active**. The older version of the same main number becomes **Superseded**, and new runs use the new one. The service is now in the list when you press **New connection**. Connect your account there before a workflow uses it.

**To undo it:** press **Disable** on the new version. The older one is used again, if it was not disabled.

### Upload a new version

**On the web**

1. Ask your developer to raise the version number in the manifest. The same number is refused.
2. Under **Your connectors**, choose the two new files and press **Upload**.

**What happens next:** the new version becomes **Active** at once. There is no question first, so test it before you upload.

**To undo it:** press **Disable** on the new version.

### Disable a version

**This is for good.** If no other version is left, every workflow that uses the connector fails at that step.

**On the web**

1. Under **Your connectors**, find the version and press **Disable**.
2. Read the window. It says if your version before it takes its place. If none does, it names the live workflows that will fail.
3. Press **Cancel** to stop, or **Disable**. If workflows are named, the button is **Disable anyway**.

**What happens next:** you read "Connector disabled", and its state is **Disabled**.

**To undo it:** a disabled version cannot be switched on or uploaded again. Raise the number and upload it as a new version.

### Offer a connector to every business

This is for a company that wants its connector in the public catalogue. All of it is done with the command line. Taskiem checks who you are and reviews each version.

**On the web**

There is no screen for this. Type these commands:

| Step | Command | What happens |
| --- | --- | --- |
| 1. Make a signing key | `taskiem connector keygen -o publisher.key` | It writes a private key file. Keep it secret. It prints the public key |
| 2. Ask for your name | `taskiem connector publisher --slug acme --name "Acme Ltd" --public-key KEY` | Your name is **pending** until Taskiem has checked who you are |
| 3. Pack a version | `taskiem connector package --key publisher.key --licence Apache-2.0 --contact EMAIL --original DIR` | It tests the connector and writes one signed file |
| 4. Send it for review | `taskiem connector submit PACKAGE` | Automatic checks run, and each says pass or FAIL. Then a person at Taskiem reviews it |
| 5. See where it is | `taskiem connector submissions` | A list with each one's state and the reviewer's note |
| 6. Publish it | `taskiem connector publish ID` | Only once it is approved. Every business can then install it |
| Take back a version before it is published | `taskiem connector withdraw ID` | It leaves the review |
| Take back a published version | `taskiem connector revoke ID --reason "why"` | It leaves the catalogue, and steps that use it stop. It cannot be undone |

The id of such a connector is `p_`, your name, then its own name, such as `p_acme_ledger`.

**What happens next:** when you revoke a version, each business that installed it gets an alert with your reason.

**To undo it:** a published or revoked version never changes. Publish a new one.

## Every setting

There is nothing to set on the screen. What the connector asks for and may reach is in its manifest.

## Messages it sends

Uploading and disabling send nothing to anybody. Both are written in the **Audit log**.

When a published version is revoked, the businesses that installed it get an alert.

## If something goes wrong

| What you see | Why | What to do |
| --- | --- | --- |
| "the manifest does not pass the connector lint:" and the reasons | The manifest breaks a rule. Each reason says which. | Give the text to your developer. |
| "your own connector's id starts with "x_"" | The id is wrong. | Change it in the manifest. |
| "is already uploaded; versions never change, so raise the version" | That number was used before, even if it is disabled. | Raise the version number. |
| "field "manifest" is required" or "field "module" is required" | A file was not sent. | Choose both files. |
| "is larger than" … "bytes" | The file is too big. | Make it smaller. |
| "this deployment does not run tenant connectors" | Your own connectors are not on here. | Use the services in the catalogue. |
| **Upload** is grey | One of the two files is not chosen. | Choose both. |
| "register a publisher namespace first" | You sent a version before asking for a name. | Do step 2 first. |
| "Taskiem verifies publishers before they submit" | Your name is still pending. | Wait for Taskiem. |
| "the namespace" … "is taken" | Another company has that short name. | Choose another. |
| "a namespace never changes" | You already have a short name. | Keep it. |
| "was verified; ask Taskiem to change it" | Your full name was checked. | Ask Taskiem. |
| "automated checks failed; fix them and submit again" | One or more checks say FAIL. | Fix them. The same version number may be sent again. |
| "is in_review; it cannot be published" | It is not approved yet. | Wait for the review. |
| "say why the version is revoked; installing tenants are told" | There is no reason. | Add `--reason "why"`. |

## What it does not do

- Taskiem does not write the connector for you.
- The connector cannot reach any address that is not in its manifest.
- Other businesses cannot see or use your own `x_` connector.
- It cannot be uploaded from the phone or the chat.

### How big and how many

| Thing | Limit |
| --- | --- |
| Manifest | 1 MB |
| Module | 32 MB |
| Your connector's id | Starts with `x_` |
| Publisher's short name | 2 to 30 small letters and digits, starting with a letter |
| Publisher's full name | 100 characters |

## Questions people ask

**The service I use is not in Taskiem. What can I do without a developer?**
See if a service in the catalogue does the same job. Many services also let you save a file, which you can bring into a table.

**Will the new version break runs that are going now?**
New runs use the new version as soon as you upload it. Upload it at a quiet time.

**Where does the service's password go?**
Not in the connector. The person who connects the service types it on **Connections**.

**Does it cost anything to publish a connector?**
This page does not cover it. Ask Taskiem.

## Related

- Connector catalogue (`building/connector-catalogue`): what exists already, and installing from others.
- Connections (`building/connections`): connecting your account to the service.
- Steps for each service (`building/service-steps`): using a service in a workflow.
- API keys (`settings/api-keys`): the key the command line needs.
- Rows of a table (`building/table-rows`): bringing in a file instead.
