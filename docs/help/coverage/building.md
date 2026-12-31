# Building: everything in it

Workflows and their builder, what starts them and every step they can take, runs, approvals, alerts, connections, forms, tables, the business's own pages, templates, policies, Git, secrets, USSD and reports.

## Workflows

The list of the jobs Taskiem does for a business, and how to find, start and name one.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See your workflows, and how the last 14 days of runs went | Screen | Workflows | Today, Working for you (opens the web) | Type "open workflows" | `building/workflows.md` | To do | `route:/workflows` `web:pages/Workflows#Workflows` `phone:chat/today_tab#TodayTab` `api/chat_office_find.go` |
| Search workflows by name | Action | Workflows | No | No | `building/workflows.md` | To do | `route:/workflows` `web:pages/Workflows#Workflows` |
| Show published workflows only, or drafts only | Action | Workflows | No | No | `building/workflows.md` | To do | `route:/workflows` `web:pages/Workflows#Workflows` |
| See whether a workflow is running or still a draft | Action | Workflows | Today, Running for you | Type "status" | `building/workflows.md` | To do | `route:/workflows` `web:pages/Workflows#Workflows` `phone:chat/today_tab#TodayTab` `chat:auto.status` |
| Describe a job and have it drafted | Action | Workflows, Describe a job | No | Type "build every Friday text my customers who owe me" | `building/workflows.md` | To do | `route:/workflows` `web:pages/Workflows#Workflows` `web:pages/AIBuild#AIBuilder` `chat:auto.build` `api/whatsapp_build.go` |
| Start a new workflow | Action | Workflows, New workflow | No | Type "build" and what it should do | `building/workflows.md` | To do | `route:/workflows/new` `web:pages/NewWorkflow#NewWorkflow` `api:POST /v1/workflows` `chat:auto.build` |
| Its name | Setting | New workflow; or the workflow's Settings tab | No | No | `building/workflows.md` | To do | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `api:POST /v1/workflows` |
| A workflow's name is at most 120 characters when you make it | Limit | New workflow | No | No | `building/workflows.md` | To do | `web:pages/NewWorkflow#NewWorkflow` |
| How many workflows your plan allows | Limit | Workflows, when you make one more | No | When a draft is saved | `building/workflows.md` | To do | `api:POST /v1/workflows` `engine/runtime/limits.go` |
| Who may see, make and change workflows, and start them (the Builder role) | Screen | Members & keys, a person's roles | No | No | `building/roles-for-building.md` | To do | `role:builder` `engine/access/access.go` |
| Who may start, cancel and settle runs (the Operator role) | Screen | Members & keys, a person's roles | No | No | `building/roles-for-building.md` | To do | `role:operator` `engine/access/access.go` |
| Who may decide approvals (the Approver role) | Screen | Members & keys, a person's roles | No | No | `building/roles-for-building.md` | To do | `role:approver` `engine/access/access.go` |

## What starts a workflow

Each way a workflow can begin, and where to choose it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Start on a schedule | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say when in "build …" | `building/what-starts-a-workflow.md` | To do | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` `web:canvas/PlainPickers#SchedulePicker` |
| Start when a payment comes in | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say it in "build …" | `building/what-starts-a-workflow.md` | To do | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` |
| Start when an order comes in | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say it in "build …" | `building/what-starts-a-workflow.md` | To do | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` |
| Start when someone fills in a form | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say it in "build …" | `building/what-starts-a-workflow.md` | To do | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` `web:canvas/FormEditor#FormTriggerEditor` |
| Start when a WhatsApp message comes in | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say it in "build …" | `building/what-starts-a-workflow.md` | To do | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` |
| Start when an email comes in | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say it in "build …" | `building/what-starts-a-workflow.md` | To do | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` `web:canvas/EmailTrigger#EmailTriggerSettings` |
| Start when you start it | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say it in "build …" | `building/what-starts-a-workflow.md` | To do | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` |
| Start when another app tells it | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | No | `building/what-starts-a-workflow.md` | To do | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Start when an invoice is paid | Setting | The workflow's Settings tab, When it runs | No | No | `building/what-starts-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` `web/src/pages/Editor.tsx` |
| Start when a linked customer sends an order | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when a linked supplier delivers your order | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when a linked supplier sends a bill | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when a bill from a linked supplier is paid | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when a linked business writes to you | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when a business links with you | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when something happens in a service | Setting | The workflow's Settings tab, When it runs | No | No | `building/what-starts-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` `web/src/pages/Editor.tsx` |
| Only these events (when a service starts it) | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/what-starts-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` `web/src/pages/Editor.tsx` |
| Start when someone dials your USSD code | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | To do | `web:pages/Editor#CodeTab` `web/src/lib/home.ts` `engine/ussd/menu.go` |
| Start from a template instead | Action | New workflow, From a template | No | No | `building/templates.md` | To do | `web:pages/NewWorkflow#NewWorkflow` `route:/templates` |
| Describe it instead | Action | New workflow, Describe it | No | Type "build" and what it should do | `building/build-with-ai.md` | To do | `web:pages/NewWorkflow#NewWorkflow` `web:pages/AIBuild#AIBuilder` `chat:auto.build` |

## Run on a schedule

How to pick the days and the time a workflow runs.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| How often: every day | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | To do | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| How often: every weekday | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | To do | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| How often: every week, and on which day | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | To do | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| How often: every month, and on which day (1 to 28) | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | To do | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| How often: every hour, at 0, 15, 30 or 45 minutes past | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | To do | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| At what time (Lagos time) | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | To do | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| Cron | Setting | The workflow's Settings tab, When it runs, with Advanced on | No | No | `building/schedules.md` | To do | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| Time zone | Setting | The workflow's Settings tab, When it runs, with Advanced on | No | No | `building/schedules.md` | To do | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |

## Start from an email

How a workflow gets its own email address, and what it takes from each email.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Only take mail from | Setting | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | To do | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| Keep attachments (pictures and PDFs, up to 10 an email) | Setting | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | To do | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| Copy its email address | Action | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | To do | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| Forward mail to it from Gmail or Outlook | Action | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | To do | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| See the code Gmail or Outlook sends to confirm forwarding | Action | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | To do | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| What arrived | Screen | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | To do | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| Try it with a sample email | Action | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | To do | `web:canvas/EmailTrigger#EmailTriggerSettings` `api:POST /v1/workflows/{wf}/email/{env}/test` |
| Get a new address (mail to the old one is refused) | Action | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | To do | `web:canvas/EmailTrigger#EmailTriggerSettings` `api:POST /v1/workflows/{wf}/email/{env}/address` |
| At most 10 pictures and PDFs kept from an email | Limit | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | To do | `web:canvas/EmailTrigger#EmailTriggerSettings` |

## Start from another app

The web address another app calls to start a workflow, and how it proves itself.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Path | Setting | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Authentication: HMAC-SHA256 signature | Setting | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Authentication: Bearer token | Setting | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Authentication: User name and password | Setting | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Authentication: Signed token (JWT) | Setting | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Authentication: None | Setting | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Issuer | Setting | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Audience | Setting | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Methods | Setting | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Web pages that may call it | Setting | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Deduplicate on | Setting | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Listen for a test call, and use it as the inputs | Action | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` `api:POST /v1/workflows/{wf}/webhook-listens` |
| Listening for a test call lasts two minutes | Limit | The workflow's Settings tab, When it runs, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | To do | `web:canvas/WebhookTrigger#WebhookTriggerSettings` `api:POST /v1/workflows/{wf}/webhook-listens` |
| See and copy the web address of each environment | Action | The workflow's Settings tab, Where it starts | No | No | `building/start-from-another-app.md` | To do | `web:pages/Editor#SettingsTab` |
| Make a new signing secret (shown once) | Action | The workflow's Settings tab, Where it starts, New signing secret | No | No | `building/start-from-another-app.md` | To do | `web:pages/Editor#SettingsTab` `api:POST /v1/workflows/{wf}/signing-secret` |
| The largest message your plan takes from another app | Limit | No | No | No | `building/start-from-another-app.md` | To do | `engine/runtime/limits.go` |
| How fast other apps may send before starts queue or are refused | Limit | No | No | No | `building/start-from-another-app.md` | To do | `engine/runtime/limits.go` |

## Build a workflow

The canvas: adding, joining, moving and removing steps, and keeping a draft.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The workflow's canvas | Screen | The workflow's Build tab | Taskiem chat, the link to a saved draft (opens the web) | The link after "Saved … as a draft" | `building/build-a-workflow.md` | To do | `route:/workflows/:id` `web:pages/Editor#Editor` `phone:chat/connect#ConnectSheet` |
| Add a step | Action | The workflow's Build tab | No | No | `building/build-a-workflow.md` | To do | `route:/workflows/:id` `web:pages/Editor#Editor` `web/src/builder/Picker.tsx` |
| Search for a step | Action | The step picker, What happens next? | No | No | `building/build-a-workflow.md` | To do | `web/src/builder/Picker.tsx` |
| Pick a suggested step | Action | The step picker, Suggested | No | No | `building/build-a-workflow.md` | To do | `web/src/builder/Picker.tsx` |
| Describe the step you want | Action | The step picker, Describe it | No | No | `building/build-a-workflow.md` | To do | `web/src/builder/Picker.tsx` `web:pages/AIBuild#AIBuilder` |
| Join two steps by dragging | Action | The workflow's Build tab | No | No | `building/build-a-workflow.md` | To do | `web/src/builder/Canvas.tsx` |
| Move steps, or Tidy up | Action | The workflow's Build tab | No | No | `building/build-a-workflow.md` | To do | `web/src/builder/Canvas.tsx` `api:PUT /v1/workflows/{wf}/versions/{v}/layout` |
| Zoom in, Zoom out and Fit to screen | Action | The workflow's Build tab | No | No | `building/build-a-workflow.md` | To do | `web/src/builder/Canvas.tsx` |
| Add a note | Action | The workflow's Build tab | No | No | `building/build-a-workflow.md` | To do | `web:builder/Canvas#NoteCard` |
| Delete a note | Action | The workflow's Build tab | No | No | `building/build-a-workflow.md` | To do | `web:builder/Canvas#NoteCard` |
| Delete a step | Action | The step's window, Delete this step | No | No | `building/build-a-workflow.md` | To do | `web:builder/StepWindow#StepWindow` `web/src/builder/Canvas.tsx` |
| Undo and Redo | Action | The workflow's Build tab | No | No | `building/build-a-workflow.md` | To do | `route:/workflows/:id` `web:pages/Editor#Editor` |
| Save draft | Action | The workflow's Build tab | No | After "build …", reply "yes" | `building/build-a-workflow.md` | To do | `route:/workflows/:id` `web:pages/Editor#Editor` `api:POST /v1/workflows/{wf}/versions` `api/whatsapp_build.go` |
| Bring back changes you did not save, or throw them away | Action | The workflow's Build tab | No | No | `building/build-a-workflow.md` | To do | `route:/workflows/:id` `web:pages/Editor#Editor` |
| See what is wrong before it can be saved or published | Action | The workflow's Build tab | No | No | `building/build-a-workflow.md` | To do | `route:/workflows/:id` `web:pages/Editor#Editor` |
| Put two people's edits together (Resolve conflicting edits) | Action | The workflow's Build tab | No | No | `building/build-a-workflow.md` | To do | `web:pages/MergeDialog#MergeDialog` |
| Change it with AI | Action | The workflow's Build tab, Change it with AI | No | No | `building/build-with-ai.md` | To do | `route:/workflows/:id` `web:pages/Editor#Editor` `web:pages/AIBuild#AIBuilder` |
| Edit the workflow as code | Action | The workflow's Code tab, with Advanced on | No | No | `building/code-and-json.md` | To do | `web:pages/Editor#CodeTab` |
| Apply to workflow, or Discard changes | Action | The workflow's Code tab, with Advanced on | No | No | `building/code-and-json.md` | To do | `web:pages/Editor#CodeTab` |
| Edit the workflow as JSON | Action | The workflow's JSON tab, with Advanced on | No | No | `building/code-and-json.md` | To do | `route:/workflows/:id` `web:pages/Editor#Editor` |
| Edit this step as JSON | Action | The step's window, with Advanced on | No | No | `building/code-and-json.md` | To do | `web:canvas/StepPanel#StepPanel` |
| Validate | Action | The workflow's Settings tab, with Advanced on | No | No | `building/code-and-json.md` | To do | `web:pages/Editor#SettingsTab` `api:POST /v1/validate` |

## Set up a step

The window a step opens: what came in, its settings, what came out, and testing it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| What came in, Settings and What came out | Screen | The step's window | No | No | `building/step-window.md` | To do | `web:builder/StepWindow#StepWindow` |
| A step's name | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:canvas/StepPanel#StepPanel` |
| ID | Setting | The step's window, with Advanced on | No | No | `building/step-window.md` | To do | `web:canvas/StepPanel#StepPanel` |
| Use a value from an earlier step | Action | The step's window | No | No | `building/step-window.md` | To do | `web:builder/StepWindow#StepWindow` `web:forms/SchemaForm#SchemaField` `web:canvas/PlainPickers#ValuePicker` `web:canvas/StepPanel#FixedValues` |
| Put a field from an earlier step inside your words (type /) | Action | The step's window | No | No | `building/step-window.md` | To do | `web:forms/FieldText#FieldText` |
| Test this step | Action | The step's window | No | No | `building/step-window.md` | To do | `web:builder/StepWindow#StepWindow` `api:POST /v1/workflows/{wf}/try` |
| Keep this result for testing the next steps | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:builder/StepWindow#StepWindow` |
| Go to the step before or after | Action | The step's window | No | No | `building/step-window.md` | To do | `web:builder/StepWindow#StepWindow` |
| Run only when | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:canvas/StepPanel#StepPanel` `web:canvas/PlainPickers#RulesBuilder` |
| All of these, or Any one of these | Setting | The step's window, Run only when | No | No | `building/step-window.md` | To do | `web:canvas/PlainPickers#RulesBuilder` |
| A rule: is, is not, more than, less than, at least, at most, contains | Setting | The step's window, Run only when, Add a rule | No | No | `building/step-window.md` | To do | `web:canvas/PlainPickers#RulesBuilder` |
| Max attempts after the first | Setting | The step's window, Retries, with Advanced on | No | No | `building/step-window.md` | To do | `web:canvas/StepPanel#StepPanel` |
| First delay | Setting | The step's window, Retries, with Advanced on | No | No | `building/step-window.md` | To do | `web:canvas/StepPanel#StepPanel` |
| Step timeout | Setting | The step's window, with Advanced on | No | No | `building/step-window.md` | To do | `web:canvas/StepPanel#StepPanel` |
| Connection (which account a step uses) | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:canvas/StepPanel#ConnectorConfig` `web:forms/ConnectionPicker#ConnectionPicker` |
| Connect another account from inside a step | Action | The step's window, Connect another… | No | No | `building/step-window.md` | To do | `web:forms/ConnectionPicker#ConnectionPicker` |
| Action (what the service should do) | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:canvas/StepPanel#ConnectorConfig` |
| Pick a table | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:forms/Pickers#TablePicker` |
| Pick a column | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:forms/Pickers#ColumnPicker` |
| Pick a spreadsheet by its link, Check it | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:forms/SheetChooser#SheetChooser` `api:POST /v1/sheets/resolve` |
| Pick a tab of the spreadsheet | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:forms/Pickers#TabPicker` |
| Pick a WhatsApp message template | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:forms/Pickers#WhatsAppTemplatePicker` |
| Pick the language of a WhatsApp template | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:forms/Pickers#LanguagePicker` |
| Pick a Slack channel | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:forms/Pickers#SlackChannelPicker` |
| Pick from the service's own list | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:forms/Pickers#ChoicePicker` |
| Who to pay: bank and 10-digit account number | Setting | The step's window | No | No | `building/step-window.md` | To do | `web:forms/RecipientField#RecipientField` |
| Find the name on the account, and say Yes, pay them | Action | The step's window, Find the name | No | No | `building/step-window.md` | To do | `web:forms/RecipientField#RecipientField` `api:POST /v1/paystack/resolve` `api:POST /v1/paystack/recipients` |

## The steps you can add

Every step of Taskiem's own in the step picker, and what each one asks.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Step: Ask for approval | Action | The step picker, People | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#ApprovalPlain` |
| Step: Ask someone to fill in a form | Action | The step picker, People | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/FormEditor#FormStepEditor` |
| Step: If | Action | The step picker, Decide and repeat | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:builder/ContainerSettings#ContainerSettings` |
| Step: Do these together | Action | The step picker, Decide and repeat | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:builder/ContainerSettings#ContainerSettings` |
| Step: For each | Action | The step picker, Decide and repeat | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:builder/ContainerSettings#ContainerSettings` |
| Step: Wait | Action | The step picker, Decide and repeat | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/PlainPickers#DurationPicker` |
| Step: Ask the AI | Action | The step picker, AI | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#AIConfig` |
| Step: Run another of your workflows | Action | The step picker, Your other workflows | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#SubflowConfig` |
| Step: Use a ready workflow | Action | The step picker, Your other workflows | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#TemplateConfig` |
| Step: Call a web address | Action | The step picker, Advanced | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Step: Run code | Action | The step picker, Advanced | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Step: Change the data | Action | The step picker, Advanced | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Step: Answer the caller | Action | The step picker, Advanced | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Step: Wait to be called back | Action | The step picker, Advanced | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Step: Wait for an event | Action | The step picker, Advanced | No | No | `building/steps.md` | To do | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Go the Yes way when (If) | Setting | The If step's window | No | No | `building/steps.md` | To do | `web:builder/ContainerSettings#ContainerSettings` |
| Add a path, name it, and Go this way when | Action | The If step's window, Add a path | No | No | `building/steps.md` | To do | `web:builder/ContainerSettings#ContainerSettings` |
| Carry on when: All of them have finished | Setting | The Do these together step's window | No | No | `building/steps.md` | To do | `web:builder/ContainerSettings#ContainerSettings` |
| Carry on when: The first one finishes | Setting | The Do these together step's window | No | No | `building/steps.md` | To do | `web:builder/ContainerSettings#ContainerSettings` |
| For each item in | Setting | The For each step's window | No | No | `building/steps.md` | To do | `web:builder/ContainerSettings#ContainerSettings` |
| At most at once | Setting | The For each step's window | No | No | `building/steps.md` | To do | `web:builder/ContainerSettings#ContainerSettings` |
| A For each does 1 to 50 things at once | Limit | The For each step's window | No | No | `building/steps.md` | To do | `web:builder/ContainerSettings#ContainerSettings` |
| Wait for (15 minutes up to 1 week) | Setting | The Wait step's window | No | No | `building/steps.md` | To do | `web:canvas/PlainPickers#DurationPicker` `web:canvas/StepPanel#StepPanel` |
| Duration, or Or until | Setting | The Wait step's window, with Advanced on | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#StepPanel` |
| What to ask (the AI) | Setting | The Ask the AI step's window | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#AIConfig` |
| What the AI reads | Setting | The Ask the AI step's window | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#AIConfig` |
| Let the model see personal data as it is | Setting | The Ask the AI step's window, Personal data | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#AIConfig` |
| The shape of the AI's answer | Setting | The Ask the AI step's window | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#AIConfig` |
| Model | Setting | The Ask the AI step's window, with Advanced on | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#AIConfig` |
| Which workflow to run | Setting | The Run another of your workflows step's window | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#SubflowConfig` |
| Then: Wait for it to finish, or Carry on without waiting | Setting | The Run another of your workflows step's window | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#SubflowConfig` |
| Version of the other workflow | Setting | The Run another of your workflows step's window, with Advanced on | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#SubflowConfig` |
| Template: From the library, or Your workflows | Setting | The Use a ready workflow step's window | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#TemplateConfig` |
| What it starts with | Setting | The Use a ready workflow step's window | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#TemplateConfig` |
| Workflows can run inside each other at most 5 deep | Limit | The workflow's problems list | No | No | `building/steps.md` | To do | `engine/wd/subflow.go` |
| Method, URL, Headers and Body | Setting | The Call a web address step's window, with Advanced on | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#StepPanel` |
| Action class | Setting | The Call a web address step's window, with Advanced on | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#StepPanel` |
| Idempotency header | Setting | The Call a web address step's window, with Advanced on | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#StepPanel` |
| Language: TypeScript, JavaScript or Python | Setting | The Run code step's window | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#StepPanel` |
| Source and Input (Run code) | Setting | The Run code step's window | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#StepPanel` |
| Event, Correlation and Timeout (Wait for an event) | Setting | The Wait for an event step's window | No | No | `building/steps.md` | To do | `web:canvas/StepPanel#StepPanel` |
| How many steps one run may take on your plan | Limit | No | No | No | `building/steps.md` | To do | `engine/runtime/limits.go` |

## Ask for approval in a workflow

The settings of an approval step: who decides, how many, how long and what they see.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Who decides | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | To do | `web:canvas/StepPanel#ApprovalPlain` `web:forms/RolePicker#RolePicker` |
| Make a new role for approvers | Action | The Ask for approval step's window, A new role… | No | No | `building/approval-steps.md` | To do | `web:forms/RolePicker#RolePicker` |
| Approvals needed | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | To do | `web:canvas/StepPanel#ApprovalPlain` |
| Time to decide | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | To do | `web:canvas/StepPanel#ApprovalPlain` `web:canvas/PlainPickers#DurationPicker` |
| If nobody decides in time: Count it as rejected | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | To do | `web:canvas/StepPanel#ApprovalPlain` |
| If nobody decides in time: Stop the workflow | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | To do | `web:canvas/StepPanel#ApprovalPlain` |
| If nobody decides in time: Ask someone else | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | To do | `web:canvas/StepPanel#ApprovalPlain` |
| What the approver sees, and Show another detail | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | To do | `web:canvas/StepPanel#ApprovalPlain` |

## Payment and bookkeeping steps

The steps that work with whichever payments account or books a business connected.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Step: Check the balance | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Find the name on a bank account | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the banks | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Pay a bank account | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Pay a wallet on the same rail | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Pay a mobile money wallet | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Look a payout up | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Quote a payout's fee | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Pay a list of bank accounts in one batch | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Make a payment page for a customer | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Give a customer a bank account number for one payment | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Ask a customer to approve a payment on their phone or a terminal | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Look a payment up | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Open a bank account number for a customer to pay into | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List money paid into customers' account numbers | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List what the payment company paid to the business's bank | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the payments in a settlement | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List a POS terminal's sales | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Look up a POS terminal's sale | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Refund a payment | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the billers of a kind of bill | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List a biller's products | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Check a bill's customer | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Pay a bill | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Look a bill payment up | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Find or add a customer in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Record an invoice in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Record a payment against an invoice in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Record a day's takings in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Record an expense in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Record a supplier's bill in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the books' accounts | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the books' items | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the books' taxes | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Wait for the payout to settle | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` `engine/capability/capability.go` |
| Step: Watch for the payout coming back | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` `engine/capability/capability.go` |
| Step: Wait for the customer to pay | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | To do | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` `engine/capability/capability.go` |
| Pay from, or Pay through (which connected account) | Setting | The step's window | No | No | `building/payment-and-books-steps.md` | To do | `web:forms/ConnectionPicker#RailPicker` `web:canvas/StepPanel#CapabilityConfig` |
| What to do (which payment action) | Setting | The step's window | No | No | `building/payment-and-books-steps.md` | To do | `web:canvas/StepPanel#CapabilityConfig` |
| Idempotency seed | Setting | The step's window, with Advanced on | No | No | `building/payment-and-books-steps.md` | To do | `web:canvas/StepPanel#CapabilityConfig` |

## Steps for each service

What a workflow can do in each service, by the service's name.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Steps for Africa's Talking: Send SMS; Fetch incoming messages; Send airtime; Get an airtime transaction's status; Get the application balance | Action | The step picker, Messages | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/africastalking/manifest.yaml` |
| Steps for Anchor: Get deposit account balance; List banks; Resolve account name; Transfer to a bank account (NIP); Transfer between Anchor accounts; Get transfer status; Get transfer by reference | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/anchor/manifest.yaml` |
| Steps for Bills: Record a linked bill's outcome | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/bills/manifest.yaml` |
| Steps for Breet: List deposit assets; Get fiat balances; Generate a deposit address; Get a deposit (trade); List banks; Resolve account name; Save a bank account for withdrawals; Withdraw stablecoins or crypto; Withdraw to a bank account; Get a withdrawal | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/breet/manifest.yaml` |
| Steps for Brevo: Get the account; Send an email; Send an SMS; Add or update a contact; Add contacts to a list; List your contact lists; Send an email campaign | Action | The step picker, Messages | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/brevo/manifest.yaml` |
| Steps for Order desk: Give an order to a sales person | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/desk/manifest.yaml` |
| Steps for Dojah: Look up BVN; Look up NIN; Check wallet balance | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/dojah/manifest.yaml` |
| Steps for Email received: Get a link to an attachment | Action | The step picker, Messages | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/email/manifest.yaml` |
| Steps for Flutterwave: Get wallet balance; List banks; Resolve account name; Quote a transfer fee; Pay out to a Nigerian bank account; Get transfer; Get transfer by reference; Verify a payment; Open an account number for one payment; Give a customer their own account number; List successful collections; List payouts to you; List the payments in a payout | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/flutterwave/manifest.yaml` |
| Steps for Gmail: Get the mailbox profile; Send an email; Create a draft; Search messages; Get a message; Add or remove labels; List labels | Action | The step picker, Messages | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/gmail/manifest.yaml` |
| Steps for Google Sheets: Read a range; Read several ranges; Append rows; Write a range; Clear a range; Create a spreadsheet; Add a sheet; Get a spreadsheet's sheets | Action | The step picker, Tables and sheets | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/googlesheets/manifest.yaml` |
| Steps for Interswitch: List receiving banks; Resolve account name; Pay out to a bank account; Get payout by reference; Confirm a Web Checkout payment | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/interswitch/manifest.yaml` |
| Steps for Invoices: Create an invoice; Send an invoice; Read an invoice; Void an invoice; List overdue or paid invoices; Message the invoice's customer; The customer's payment link; Give a customer their own account number | Action | The step picker, Invoices and orders | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/invoices/manifest.yaml` |
| Steps for iswallet: Get wallet balance; Transfer between wallets; Pay out to a bank account; Get payout status; Resolve account name; List banks; Issue a customer's account number; Issue many customers' account numbers; Open an account number for one payment; List the partners that issue account numbers; Create a wallet; List a wallet's transactions; List billers; List a biller's plans; Check a bill's customer; Pay a bill; Get a bill payment | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/iswallet/manifest.yaml` |
| Steps for Lenco: List accounts and balances; Get account balance; List banks; Resolve account name; Transfer to a bank account; Get transfer by reference; Create a virtual account | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/lenco/manifest.yaml` |
| Steps for Linked businesses: Read a bill from a linked supplier; List bills from linked suppliers still to pay; Pay a bill from a linked supplier; Read an order between linked businesses; Move an order a linked customer placed with us; Price of an item on a linked supplier's list; What the low list would order from linked suppliers; Order from a linked supplier; Write to a linked business | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/link/manifest.yaml` |
| Steps for Mailchimp: Get the account; List audiences; Add or update a member; Tag a member; Create a campaign; Send a campaign | Action | The step picker, Messages | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/mailchimp/manifest.yaml` |
| Steps for Moniepoint (Monnify): Get wallet balance; List banks; Resolve account name; Transfer to a bank account; Get transfer by reference; Reserve a bank account for a customer; Get reserved account; Start a checkout payment; Get payment status; List the payments in a payout | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/moniepoint/manifest.yaml` |
| Steps for Moniepoint POS terminals: Check the connection; Ask a terminal to take a payment; Get a payment request | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/moniepointpos/manifest.yaml` |
| Steps for Mono: Start linking a bank account; Start re-authorising a linked account; Exchange a Connect code for an account id; Unlink an account; Get account details; Get account balance; Get the account holder's identity; List account transactions; Get a bank statement; Get a PDF statement's status; Request an income analysis; Get income reports; Request a creditworthiness assessment; List banks; Start a one-time DirectPay payment; Verify a payment by reference; Create a customer; Create a Direct Debit mandate; Start a Mono-hosted mandate authorisation; Get a mandate; Pause a mandate; Reinstate a paused mandate; Cancel a mandate; Check a mandated account's balance; Debit an account under a mandate; Get a mandate debit | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/mono/manifest.yaml` |
| Steps for M-Pesa (Daraja): Check the Daraja app's keys; Request a payment by STK push (M-Pesa Express); Get an STK push's outcome; Register C2B confirmation and validation URLs; Pay a customer (B2C); Ask for a transaction's status; Ask for the account balance; Reverse a transaction | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/mpesa/manifest.yaml` |
| Steps for MTN MoMo: Get the account balance; Check that a customer is active; Get an account holder's name; Request a payment (request to pay); Get a request to pay's status; Send money to a customer (transfer); Get a transfer's status | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/mtnmomo/manifest.yaml` |
| Steps for MySQL: Run a read-only query; Run a statement that changes data | Action | The step picker, Tables and sheets | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/mysql/manifest.yaml` |
| Steps for Tell me: Tell the owner or the team; Message a person; Text a customer | Action | The step picker, Messages | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/notify/manifest.yaml` |
| Steps for OPay: Create a Cashier payment; Create a bank-transfer payment; Get payment status; Cancel an unpaid payment; Refund a payment; Get refund status; Verify a payment callback's signature | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/opay/manifest.yaml` |
| Steps for OPay Business (terminals): Get the account balance; Get a transaction; Get a terminal's account; List a terminal's successful transactions; Ask a terminal to take a payment; Get a payment request | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/opaybusiness/manifest.yaml` |
| Steps for Payments: Prepare a payment; Check a payment before it is paid; Record a payment's outcome | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/payments/manifest.yaml` |
| Steps for Payrolla: Check the connection; Find payroll runs; Get a payroll run; Get each employee's pay in a run; Get a run's approval link; Find employees; Get an employee; Get a payslip link for an employee; Replay events | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/payrolla/manifest.yaml` |
| Steps for Paystack: Check balance; List successful payments; List transfers; List Nigerian banks; Find an account's name; Save a person or business to pay; Send transfer; Verify transfer; Create a payment page; Open an account number for one payment; Verify charge; Refund a payment; Give a customer their own account number; List successful payments in a window; List payouts to your bank; List the payments in a payout; Check whether a payment was refunded | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/paystack/manifest.yaml` |
| Steps for PostgreSQL: Run a read-only query; Run a statement that changes data | Action | The step picker, Tables and sheets | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/postgres/manifest.yaml` |
| Steps for Prembly: Look up a BVN (advanced); Validate a BVN (basic); Verify a BVN against a face; Find a BVN by phone number; Look up a NIN (advanced); Look up a NIN (basic); Verify a NIN against a face; Look up a phone number (advanced); Look up a phone number (basic); Verify a driver's licence; Verify a Nigerian passport; Verify a voter's card; Look up a company (CAC); Resolve a bank account name; Compare two faces; Check a face for liveness; Get wallet balance | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/prembly/manifest.yaml` |
| Steps for QuickBooks: Get the company; Find a customer; Add a customer; Find a supplier; Add a supplier; Record an invoice; Get an invoice; Find invoices; Record a payment; Record a sale; Record an expense; Record a supplier's bill; List products and services; List accounts; List tax codes; Read a record; Read what changed | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/quickbooks/manifest.yaml` |
| Steps for Remita: List banks; Resolve account name; Transfer to a bank account (single payment); Get a single payment's status; Transfer to several bank accounts (bulk payment); Get a bulk payment's status; Generate an invoice (RRR); Get an invoice's payment status; Cancel an unpaid invoice | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/remita/manifest.yaml` |
| Steps for Resend: List your domains; Send an email; Get an email | Action | The step picker, Messages | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/resend/manifest.yaml` |
| Steps for Riders: List riders; Read a rider; Add a rider; Retire a rider; Offer an order to a rider; Take an order back from its rider; Record a delivery's proof; Add up what each rider is due; Record how the payout went | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/riders/manifest.yaml` |
| Steps for Amazon S3: Put an object; Get an object; Get an object's details; List objects; Delete an object; Copy an object; Make a presigned link | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/s3/manifest.yaml` |
| Steps for Schools: List students; Read a student; List classes; The current term; List fee items; List a term's invoices; Invoice the term; Issue a student's account number; A family's fees page link; List debtors; Send fee reminders; List payment plan decisions; Tell a family its plan's decision; Send a family a receipt; Send a family a student's account number; A student's clearance; Clearance lists for teachers; The daily close | Action | The step picker, Invoices and orders | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/schools/manifest.yaml` |
| Steps for SFTP: Upload a file; Download a file; List a directory; Get file details; Rename or move a file; Delete a file or empty directory; Create a directory | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/sftp/manifest.yaml` |
| Steps for Slack: Check the token; Post a message; Update a message; Post an ephemeral message; Add a reaction; List channels; Get a channel; Find a user by email; Get a user; List the workspace's people; Open a direct message; Schedule a message; Upload a file | Action | The step picker, Messages | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/slack/manifest.yaml` |
| Steps for Stock: List items and their stock; Read an item's stock; Adjust an item's stock; Record goods received; Record a count; Record a sale; List low items; Draft purchase orders; Send a purchase order; List purchase orders; Add up a day's sales; List stock movements | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/stock/manifest.yaml` |
| Steps for Storefront: Accept, decline or complete an order or booking; Make the order's payment link; Message the customer; Refund the customer; Mark a hire returned; Issue tickets; Offer a waiting-list place; Customers who ordered lately; Read a booking | Action | The step picker, Invoices and orders | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/storefront/manifest.yaml` |
| Steps for Telegram: Get the bot; Get a chat; Send a message; Send a photo; Send a document; Edit a message's text; Answer a button press; Set the webhook; Delete the webhook; Get the webhook's status | Action | The step picker, Messages | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/telegram/manifest.yaml` |
| Steps for Termii: Send SMS; Check balance | Action | The step picker, Messages | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/termii/manifest.yaml` |
| Steps for WhatsApp: Get the business phone number; List approved message templates; Send a text message; Send a template message; Send an image, document, audio, video or sticker; Send an interactive message (buttons or list); Mark a message as read | Action | The step picker, Messages | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/whatsapp/manifest.yaml` |
| Steps for Xenibase: Check the connection; Query rows; Get a row by its key; Read rows (data API); Insert rows; Upsert rows; Update rows; Delete rows; Call a database function | Action | The step picker, Tables and sheets | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/xenibase/manifest.yaml` |
| Steps for Youverify: Verify a BVN; Verify a NIN; Verify a driver's licence; Verify a phone number's owner; Find the NIN record for a phone number; Resolve a bank account name; Compare two faces; Verify a Nigerian business (CAC); Search businesses by name; Get a business verification; Screen a name for PEP, sanctions and adverse media; Get an AML screening; Create an address-verification candidate; Request a physical address verification; Get an address verification | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/youverify/manifest.yaml` |
| Steps for Zoho Books: List organisations; Find a customer or supplier; Add a customer or supplier; Record an invoice; Get an invoice; Find invoices; Record a payment; Record a sale; Record an expense; Record a supplier's bill; List items; List accounts; List taxes; Read what changed | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/zohobooks/manifest.yaml` |
| Steps for Zoho CRM: List modules; Add or update a record; Update a record; Read a record; Find records; Add a note | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/zohocrm/manifest.yaml` |
| Steps for Zoho Mail: Get the mailbox; Send an email; Reply to an email; List emails; Search emails; Read an email; Mark, file or label an email; List folders; List labels; Read new mail | Action | The step picker, Other services | No | No | `building/service-steps.md` | To do | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/zohomail/manifest.yaml` |

## Start when something happens in a service

What each connected service can start a workflow with.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Start from Africa's Talking: a text message is delivered or fails | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/africastalking/manifest.yaml` |
| Start from Africa's Talking: a text message comes in | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/africastalking/manifest.yaml` |
| Start from Africa's Talking: airtime you sent goes through or fails | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/africastalking/manifest.yaml` |
| Start from Anchor: Transfers you send | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/anchor/manifest.yaml` |
| Start from Anchor: money comes in | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/anchor/manifest.yaml` |
| Start from Breet: it reports something that happened | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/breet/manifest.yaml` |
| Start from Brevo: What happens to the transactional emails you send | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/brevo/manifest.yaml` |
| Start from Brevo: Unsubscribes, bounces and list additions from your campaigns | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/brevo/manifest.yaml` |
| Start from Flutterwave: Payments and transfers | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/flutterwave/manifest.yaml` |
| Start from Interswitch: it reports something that happened | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/interswitch/manifest.yaml` |
| Start from iswallet: Bills | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/iswallet/manifest.yaml` |
| Start from iswallet: Payouts | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/iswallet/manifest.yaml` |
| Start from iswallet: money comes into a wallet | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/iswallet/manifest.yaml` |
| Start from iswallet: a transfer changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/iswallet/manifest.yaml` |
| Start from Lenco: it reports something that happened | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/lenco/manifest.yaml` |
| Start from Mailchimp: Subscribes, unsubscribes and changes in your Mailchimp audience | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mailchimp/manifest.yaml` |
| Start from Moniepoint (Monnify): Payments, transfers and account credits | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/moniepoint/manifest.yaml` |
| Start from Moniepoint POS terminals: POS sales | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/moniepointpos/manifest.yaml` |
| Start from Mono: it reports something that happened | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mono/manifest.yaml` |
| Start from M-Pesa (Daraja): a customer answers a payment prompt | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a payout ends | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a status check answers | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a balance check answers | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a reversal ends | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a request times out | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a customer pays your short code | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a customer’s payment asks to be checked | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from MTN MoMo: a payment changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mtnmomo/manifest.yaml` |
| Start from MTN MoMo: a transfer changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/mtnmomo/manifest.yaml` |
| Start from OPay: a payment changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/opay/manifest.yaml` |
| Start from OPay Business (terminals): Sales | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/opaybusiness/manifest.yaml` |
| Start from Payrolla: a payroll run changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/payrolla/manifest.yaml` |
| Start from Payrolla: a payout changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/payrolla/manifest.yaml` |
| Start from Payrolla: an employee changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/payrolla/manifest.yaml` |
| Start from Payrolla: a payslip is ready | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/payrolla/manifest.yaml` |
| Start from Payrolla: Everything in Payrolla (Taskiem's own) | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/payrolla/manifest.yaml` |
| Start from Paystack: Transfers you send | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/paystack/manifest.yaml` |
| Start from Paystack: Payments you receive | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/paystack/manifest.yaml` |
| Start from Prembly: an identity check ends | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/prembly/manifest.yaml` |
| Start from QuickBooks: Something changed in QuickBooks | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/quickbooks/manifest.yaml` |
| Start from Remita: an invoice is paid | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/remita/manifest.yaml` |
| Start from Resend: What happens to the emails you send | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/resend/manifest.yaml` |
| Start from Slack: a message or another event comes in | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/slack/manifest.yaml` |
| Start from Slack: someone presses a button | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/slack/manifest.yaml` |
| Start from Telegram: a message comes in | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/telegram/manifest.yaml` |
| Start from WhatsApp: a message comes in or its delivery changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/whatsapp/manifest.yaml` |
| Start from Xenibase: a row is added, changed or deleted | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/xenibase/manifest.yaml` |
| Start from Youverify: it reports something that happened | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/youverify/manifest.yaml` |
| Start from Zoho Books: Invoices and payments in Zoho Books | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/zohobooks/manifest.yaml` |
| Start from Zoho CRM: Records added, changed or deleted in Zoho CRM | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/zohocrm/manifest.yaml` |
| Start from Zoho Mail: New mail in your Zoho mailbox | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | To do | `web:pages/Editor#SettingsTab` `connectors/zohomail/manifest.yaml` |

## What each service asks for

The keys or sign-in each service needs when you connect it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Connect Africa's Talking: Application username, API key, Default sender ID or short code, Environment, Callback token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Africa's Talking" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/africastalking/manifest.yaml` |
| Connect Anchor: API key, Default deposit account id, Environment, Webhook token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Anchor" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/anchor/manifest.yaml` |
| Connect Breet: App id, App secret, Withdrawal PIN, Environment, Webhook secret, Unit of bank withdrawal amounts | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Breet" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/breet/manifest.yaml` |
| Connect Brevo: API key | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Brevo" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/brevo/manifest.yaml` |
| Connect Dojah: App ID, Secret key, Use the sandbox | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Dojah" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/dojah/manifest.yaml` |
| Connect Flutterwave: Secret key, Webhook secret hash | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Flutterwave" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/flutterwave/manifest.yaml` |
| Connect Gmail: Service account key, Mailbox to act as, OAuth client id, OAuth client secret, OAuth refresh token, Scopes for service accounts, Mailbox in API paths | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Gmail" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/gmail/manifest.yaml` |
| Connect Google Sheets: Service account key, Workspace user to act as, OAuth client id, OAuth client secret, OAuth refresh token, Scopes for service accounts | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Google Sheets" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/googlesheets/manifest.yaml` |
| Connect Interswitch: Client ID, Secret key, Payout wallet ID, Payout wallet PIN, Merchant code, Webhook secret key, Environment | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Interswitch" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/interswitch/manifest.yaml` |
| Connect iswallet: API key, Webhook signing secret, Wallets this connection may use, Shared client | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect iswallet" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/iswallet/manifest.yaml` |
| Connect Lenco: API token, Default account id, Environment | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Lenco" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/lenco/manifest.yaml` |
| Connect Mailchimp: API key, Mailchimp account | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Mailchimp" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/mailchimp/manifest.yaml` |
| Connect Moniepoint (Monnify): API key, Secret key, Contract code, Disbursement wallet account number, Environment | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Moniepoint (Monnify)" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/moniepoint/manifest.yaml` |
| Connect Moniepoint POS terminals: API client ID, API client secret, Webhook secret, Environment | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Moniepoint POS terminals" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/moniepointpos/manifest.yaml` |
| Connect Mono: Secret key, Webhook secret | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Mono" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/mono/manifest.yaml` |
| Connect M-Pesa (Daraja): Daraja app consumer key, Daraja app consumer secret, Environment, Business short code, Lipa na M-Pesa Online passkey, B2C short code, API operator, Security credential, Initiator password, if Taskiem should encrypt it, Safaricom's public key certificate, Taskiem trigger base URL, Callback token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect M-Pesa (Daraja)" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/mpesa/manifest.yaml` |
| Connect MTN MoMo: API user, API key, Collection product subscription key, Disbursement product subscription key, Remittance product subscription key, API user for Collection, if not api_user, Its API key, API user for Disbursement, if not api_user, API user for Remittance, if not api_user, Environment, X-Target-Environment, Default currency, Taskiem trigger base URL, Taskiem environment of the callbacks, This connection's name, Callback token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect MTN MoMo" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/mtnmomo/manifest.yaml` |
| Connect MySQL: Host, Port, Database, User, Password, SSL mode, CA certificate | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect MySQL" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/mysql/manifest.yaml` |
| Connect OPay: Merchant id, Public key, Secret key, Environment, Default callback URL for refunds | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect OPay" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/opay/manifest.yaml` |
| Connect OPay Business (terminals): Business ID, Client auth key, OPay's public key, Your business's private key, Branch ID, Sub-scene for payment requests | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect OPay Business (terminals)" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/opaybusiness/manifest.yaml` |
| Connect Payrolla: API key, Signing secret of a webhook you made yourself in Payrolla | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Payrolla" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/payrolla/manifest.yaml` |
| Connect Paystack: Secret key, Bank for customers' account numbers | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Paystack" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/paystack/manifest.yaml` |
| Connect PostgreSQL: Host, Port, Database, User, Password, SSL mode | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect PostgreSQL" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/postgres/manifest.yaml` |
| Connect Prembly: Secret key, Webhook token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Prembly" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/prembly/manifest.yaml` |
| Connect QuickBooks: sign in to it | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect QuickBooks" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/quickbooks/manifest.yaml` |
| Connect Remita: RemitaConnect secret key, Remita merchant id, Remita API key, Default service type id for invoices, Account to pay transfers from, Its bank code, Its account name, Environment, Callback token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Remita" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/remita/manifest.yaml` |
| Connect Resend: API key | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Resend" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/resend/manifest.yaml` |
| Connect Amazon S3: Access key ID, Secret access key, Session token, Region, Default bucket, Endpoint host for an S3-compatible store, Endpoint port, Path-style addressing on AWS | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Amazon S3" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/s3/manifest.yaml` |
| Connect SFTP: Host, Port, Username, Password, Private key, Private key passphrase, Server host key | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect SFTP" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/sftp/manifest.yaml` |
| Connect Slack: Bot token, Signing secret, Workspace ID, Workspace name | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Slack" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/slack/manifest.yaml` |
| Connect Telegram: Bot token, Webhook secret token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Telegram" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/telegram/manifest.yaml` |
| Connect Termii: API key, Default sender ID | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Termii" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/termii/manifest.yaml` |
| Connect WhatsApp: System user access token, Business phone number ID, App secret, Verify token, WhatsApp Business Account ID | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect WhatsApp" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/whatsapp/manifest.yaml` |
| Connect Xenibase: API token, Project ID, Organisation ID, Xenibase server URL, Project secret key, Data API URL | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Xenibase" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/xenibase/manifest.yaml` |
| Connect Youverify: API secret key, Environment | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Youverify" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/youverify/manifest.yaml` |
| Connect Zoho Books: sign in to it, then Zoho data centre, Organisation ID, Organisation | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Zoho Books" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/zohobooks/manifest.yaml` |
| Connect Zoho CRM: sign in to it, then Zoho data centre | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Zoho CRM" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/zohocrm/manifest.yaml` |
| Connect Zoho Mail: sign in to it, then Zoho data centre, Mail account ID, Mailbox, Zoho Mail server | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Zoho Mail" | `building/connect-each-service.md` | To do | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/zohomail/manifest.yaml` |

## Build with AI

Describing a job in your own words and getting a draft to check.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| What should the workflow do? | Action | Workflows, Describe a job; or a workflow's Change it with AI | No | Type "build every Friday text my customers who owe me" | `building/build-with-ai.md` | To do | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `chat:auto.build` `api/whatsapp_build.go` |
| Read the draft in plain steps, with what the AI assumed | Action | Workflows, Describe a job; or a workflow's Change it with AI | No | The numbered steps it answers with | `building/build-with-ai.md` | To do | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api/whatsapp_build.go` |
| Answer what the draft still needs | Action | The draft's review | No | Reply to each question | `building/build-with-ai.md` | To do | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api/whatsapp_build.go` |
| Check the new tables it would make: rename, add or remove columns | Action | The draft's review, New tables | No | No | `building/build-with-ai.md` | To do | `web:pages/AIBuild#TablesReview` |
| Save as draft | Action | The draft's review | No | Reply "yes" | `building/build-with-ai.md` | To do | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api:POST /v1/ai/builds/{id}/save` `api/whatsapp_build.go` |
| Start over, or Try again | Action | The draft's review | No | Type "cancel", then "build" again | `building/build-with-ai.md` | To do | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api/whatsapp_build.go` |
| Change a workflow you have by saying what to change | Action | The workflow's Build tab, Change it with AI | No | No | `building/build-with-ai.md` | To do | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` |
| What you ask for is at most 4,000 characters | Limit | Workflows, Describe a job; or a workflow's Change it with AI | No | No | `building/build-with-ai.md` | To do | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api/ai.go` |
| How much AI building your plan gives each month | Limit | Build with AI, the share used this month | No | When you ask for a build | `building/build-with-ai.md` | To do | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `engine/runtime/limits.go` |
| A few AI builds at a time: five at once, then one every 20 seconds | Limit | Workflows, Describe a job; or a workflow's Change it with AI | No | Three at once from one chat | `building/build-with-ai.md` | To do | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api/ai.go` `api/whatsapp_build.go` |

## Start from a template

The ready-made workflows, what each needs, and setting one up.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See ready-made workflows by kind | Screen | Templates | Taskiem chat, Add a tool (chat tools only) | No | `building/templates.md` | To do | `route:/templates` `web:pages/Templates#TemplateDetail` `phone:chat/recipes#RecipesPage` |
| What should it do? (search templates) | Action | Templates | No | No | `building/templates.md` | To do | `route:/templates` `web:pages/Templates#TemplateDetail` |
| Show only Tools for the chat | Action | Templates | Taskiem chat, Add a tool | No | `building/templates.md` | To do | `route:/templates` `web:pages/Templates#TemplateDetail` `phone:chat/recipes#RecipesPage` |
| See a template's steps, and what it will set up | Screen | Templates | Ready-made tools, a tool's sheet | No | `building/templates.md` | To do | `route:/templates` `web:pages/Templates#TemplateDetail` `phone:chat/recipes#_InstallSheet` |
| The template's own questions (each setting it asks for) | Setting | A template, Set it up step by step | Ready-made tools, a tool's sheet | No | `building/templates.md` | To do | `web:pages/Templates#ParamField` `phone:chat/recipes#_InstallSheet` |
| Workflow name | Setting | A template | No | No | `building/templates.md` | To do | `route:/templates` `web:pages/Templates#TemplateDetail` |
| Create draft from a template | Action | A template | Ready-made tools, Add | No | `building/templates.md` | To do | `route:/templates` `web:pages/Templates#TemplateDetail` `api:POST /v1/templates/{id}/instantiate` `phone:chat/recipes#_InstallSheet` |
| The name of a workflow made from a template is at most 200 characters | Limit | A template | No | No | `building/templates.md` | To do | `route:/templates` `web:pages/Templates#TemplateDetail` |
| Take a newer version of the template a workflow came from | Action | The workflow's Settings tab | No | No | `building/templates.md` | To do | `web:pages/Editor#SettingsTab` |
| Set it up again when its template was replaced | Action | The workflow's Settings tab, Set it up | No | No | `building/templates.md` | To do | `web:pages/Editor#SettingsTab` |

## Before it can run

What a workflow still needs, and settling each thing without leaving it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what a workflow still needs | Screen | The workflow, Before it can run | No | After "yes" to a draft, or type "publish" and its name | `building/before-it-can-run.md` | To do | `web:pages/Readiness#ValueFix` `api:POST /v1/readiness` `web:pages/Editor#Editor` `api/chat_publish.go` |
| Connect the service it needs | Action | The workflow, Before it can run, Connect | Taskiem chat, the connect link | Type "connect" and the service's name | `building/before-it-can-run.md` | To do | `web:pages/Readiness#ValueFix` `api:POST /v1/readiness` `web:pages/Connections#NewConnection` `api/connect_links.go` `phone:chat/connect#ConnectSheet` |
| Fill in a value it needs | Action | The workflow, Before it can run | No | Reply to the question | `building/before-it-can-run.md` | To do | `web:pages/Readiness#ValueFix` `api:POST /v1/readiness` `api:PUT /v1/variables/{env}/{name}` `api:PUT /v1/secrets/{env}/{name}` `api/chat_publish.go` |
| Make the table it needs | Action | The workflow, Before it can run, Make it | No | Reply "yes" | `building/before-it-can-run.md` | To do | `web:pages/Readiness#ValueFix` `api:POST /v1/readiness` `api:POST /v1/tables` `api/chat_publish.go` |
| Give someone the role it needs | Action | The workflow, Before it can run | No | No | `building/before-it-can-run.md` | To do | `web:pages/Readiness#RoleFix` |
| See what is worth doing but not needed (Worth doing) | Screen | The workflow, Worth doing | No | No | `building/before-it-can-run.md` | To do | `web:pages/Readiness#ValueFix` `api:POST /v1/readiness` |

## Publish a workflow

Making a draft live, going back to a version, running it in more than one place, and turning it off.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Publish | Action | The workflow | No | Type "publish" and the workflow's name | `building/publish-a-workflow.md` | To do | `web:pages/Editor#Editor` `api:POST /v1/workflows/{wf}/versions/{v}/publish` `api/chat_publish.go` |
| See what changed since the version before | Action | The workflow, What changed in version | No | No | `building/publish-a-workflow.md` | To do | `web:pages/Editor#Editor` |
| Open an earlier version | Action | The workflow, the version picker | No | No | `building/publish-a-workflow.md` | To do | `web:pages/Editor#Editor` |
| Choose what to do when another workflow already has the same chat action | Action | The workflow, when you publish | No | No | `building/publish-a-workflow.md` | To do | `web:pages/Editor#Editor` |
| See that a version waits for a second person | Screen | The workflow | No | No | `building/publish-a-workflow.md` | To do | `web:pages/Editor#Editor` |
| Publish someone else's version (Publishing to review, Publish) | Action | Approvals, Publishing to review | No | No | `building/publish-a-workflow.md` | To do | `route:/approvals` `api:POST /v1/workflows/{wf}/versions/{v}/publish/approve` |
| Reject someone else's version | Action | Approvals, Publishing to review | No | No | `building/publish-a-workflow.md` | To do | `route:/approvals` `api:POST /v1/workflows/{wf}/versions/{v}/publish/reject` |
| You cannot approve your own version, unless nobody else can | Limit | Approvals, Publishing to review | No | No | `building/publish-a-workflow.md` | To do | `route:/approvals` `api:POST /v1/workflows/{wf}/versions/{v}/publish/approve` |
| See which version runs in each environment | Action | The workflow's Settings tab, Deployments | No | No | `building/publish-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` |
| Promote a version from one environment to the next | Action | The workflow's Settings tab, Deployments | No | No | `building/publish-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` `api:POST /v1/workflows/{wf}/promote` |
| Turn a workflow off | Action | No | No | Type "stop" and the workflow's name | `building/publish-a-workflow.md` | To do | `api:DELETE /v1/workflows/{wf}/deployments/{env}` `api/chat_office_do.go` |
| Description | Setting | The workflow's Settings tab | No | No | `building/publish-a-workflow.md` | To do | `web:pages/Editor#SettingsTab` |
| Who can start it | Setting | The workflow's Settings tab | No | No | `building/publish-a-workflow.md` | To do | `web:forms/RolePicker#StartRolesPicker` `web:pages/Editor#SettingsTab` |

## How long runs may take and are kept

The Advanced settings for every run of a workflow.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Run timeout (72 hours to start with) | Setting | The workflow's Settings tab, with Advanced on | No | No | `building/run-settings.md` | To do | `web:pages/Editor#SettingsTab` |
| Retention after the run ends (90 days to start with) | Setting | The workflow's Settings tab, with Advanced on | No | No | `building/run-settings.md` | To do | `web:pages/Editor#SettingsTab` |
| Concurrency key | Setting | The workflow's Settings tab, with Advanced on | No | No | `building/run-settings.md` | To do | `web:pages/Editor#SettingsTab` |
| Max concurrent runs per key | Setting | The workflow's Settings tab, with Advanced on | No | No | `building/run-settings.md` | To do | `web:pages/Editor#SettingsTab` |
| Inputs schema (what it asks for when started) | Setting | The workflow's Settings tab, with Advanced on | No | No | `building/run-settings.md` | To do | `web:pages/Editor#SettingsTab` |
| What it gives back | Setting | The workflow's Settings tab, with Advanced on | No | No | `building/run-settings.md` | To do | `web:pages/Editor#SettingsTab` |
| How long your plan keeps a finished run's history | Limit | The workflow's Settings tab, with Advanced on | No | No | `building/run-settings.md` | To do | `engine/runtime/limits.go` |

## Start a workflow yourself

Running a workflow by hand and testing it with made-up data.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Start a run | Action | The workflow, Start run | Taskiem chat, a tool's button or name | Type "run" and the workflow's name, then "yes" | `building/start-a-run.md` | To do | `web:pages/Editor#StartRun` `api:POST /v1/workflows/{wf}/runs` `chat:auto.run` `phone:chat/made_tools#MadeToolSheet` |
| Environment | Setting | Start a run, with Advanced on | No | No | `building/start-a-run.md` | To do | `web:pages/Editor#StartRun` |
| Fill in what it asks for | Setting | Start a run | A tool's sheet | Reply to each question | `building/start-a-run.md` | To do | `web:pages/Editor#StartRun` `web:forms/FormView#FormField` `web:forms/SchemaForm#SchemaField` `phone:chat/made_tools#_SchemaForm` |
| Advanced: enter JSON | Setting | Start a run | No | No | `building/start-a-run.md` | To do | `web:pages/Editor#StartRun` |
| Start a workflow by scanning a code | Action | No | Hold the Taskiem icon on your phone, Scan a code, What this code starts | No | `building/start-a-run.md` | To do | `phone:chat/scan_start#ScanOffersScreen` `mobile/lib/app/shortcuts.dart` `api:POST /v1/workflows/{wf}/runs` |
| Test workflow | Action | The workflow, Test workflow | No | No | `building/start-a-run.md` | To do | `web:pages/Editor#Editor` `api:POST /v1/workflows/{wf}/try` |
| Clear the test's results | Action | The workflow, the test's banner | No | No | `building/start-a-run.md` | To do | `web:pages/Editor#Editor` |
| Read words into a tool's form | Action | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | Type "/" and the tool, then the words | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/{command}/read` `api/tools_read.go` |
| Start a tool you made | Action | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | Type "/" and the tool's word | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `web:pages/MadeToolSheet#ToolPage` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/{command}/start` `api/tools_chat.go` |
| Say yes before a tool that changes something runs | Action | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | Reply "yes" | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/{command}/confirm` |
| A tool waits ten minutes for your yes | Limit | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | No | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/{command}/confirm` |
| Send a photo, signature or file to a tool | Action | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | A photo or a place: send it when asked. A code: type it. A signature: no | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `web:forms/DeviceField#DeviceField` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/{command}/files` `api/tools_device_chat.go` |
| At most 10 files sent for a tool and not used yet | Limit | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | No | `chat/your-own-tools.md` | Written | `api:POST /v1/tools/{command}/files` `engine/forms/toolinputs.go` |
| Press a button on a tool's answer | Action | Taskiem chat, a tool's answer | Taskiem chat, a tool's answer | Tap the button | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/buttons/{button}` `api/tools_buttons.go` |
| Make a tool always ask yes before it runs | Setting | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | No | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `api:PUT /v1/tools/{command}/settings` |
| How many runs a day, and a month, your plan allows | Limit | When a start is refused | No | When a start is refused | `building/start-a-run.md` | To do | `engine/runtime/limits.go` `api:POST /v1/workflows/{wf}/runs` |
| How many runs may go at once on your plan (more wait their turn) | Limit | Activity, queued runs | No | No | `building/start-a-run.md` | To do | `engine/runtime/limits.go` `route:/runs` |

## See what ran

Every run of every workflow, and finding one.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what ran and how each ended | Screen | Activity | Today, Activity (opens the web) | Type "status" | `building/activity.md` | To do | `route:/runs` `web:pages/Runs#Runs` `chat:auto.status` `phone:chat/today_tab#TodayTab` |
| See what failed today | Action | Activity | Today, Activity (opens the web) | Type "status" | `building/activity.md` | To do | `route:/runs` `web:pages/Runs#Runs` `chat:auto.status` `phone:chat/today_tab#TodayTab` |
| Search runs | Action | Activity | No | No | `building/activity.md` | To do | `route:/runs` `web:pages/Runs#Runs` |
| Show by status: running, waiting, queued, needs reconciliation, completed, failed, cancelled | Setting | Activity | No | No | `building/activity.md` | To do | `route:/runs` `web:pages/Runs#Runs` |
| Show by workflow | Setting | Activity, More filters | No | No | `building/activity.md` | To do | `route:/runs` `web:pages/Runs#Runs` |
| Show by environment | Setting | Activity, More filters | No | No | `building/activity.md` | To do | `route:/runs` `web:pages/Runs#Runs` |
| Find by order or payment reference | Setting | Activity, More filters | No | No | `building/activity.md` | To do | `route:/runs` `web:pages/Runs#Runs` |
| Started from, and to | Setting | Activity, More filters | No | No | `building/activity.md` | To do | `route:/runs` `web:pages/Runs#Runs` |
| Clear filters | Action | Activity | No | No | `building/activity.md` | To do | `route:/runs` `web:pages/Runs#Runs` |
| Load older runs (50 at a time) | Action | Activity | No | No | `building/activity.md` | To do | `route:/runs` `web:pages/Runs#Runs` |
| See one workflow's last 50 runs | Screen | The workflow's Runs tab | No | No | `building/activity.md` | To do | `web:pages/Editor#Editor` |

## Look into one run

What each step did, stopping a run, and settling a step that nobody is sure about.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what each step did, on the canvas or as a timeline | Screen | A run | No | No | `building/one-run.md` | To do | `route:/runs/:id` `web:pages/Run#RunPage` |
| See the answers a form gave a run | Screen | A run, Form answers | No | No | `building/one-run.md` | To do | `route:/runs/:id` `web:pages/Run#RunPage` |
| See the saved things a run read | Screen | A run | No | No | `building/one-run.md` | To do | `route:/runs/:id` `web:pages/Run#RunPage` |
| See who or what started it, and the runs it started | Screen | A run | No | No | `building/one-run.md` | To do | `route:/runs/:id` `web:pages/Run#RunPage` |
| See the secrets a run used | Screen | A run | No | No | `building/one-run.md` | To do | `route:/runs/:id` `web:pages/Run#RunPage` |
| See every event of a run | Screen | A run, All events | No | No | `building/one-run.md` | To do | `route:/runs/:id` `web:pages/Run#RunPage` |
| Reveal personal data in a run (it is recorded) | Action | A run, Reveal personal data | No | No | `building/one-run.md` | To do | `route:/runs/:id` `web:pages/Run#RunPage` |
| Personal data in a run shows for 10 minutes each time | Limit | A run, Reveal personal data | No | No | `building/one-run.md` | To do | `route:/runs/:id` `web:pages/Run#RunPage` `api/runs.go` |
| Cancel and reverse a run | Action | A run, Cancel run | No | No | `building/one-run.md` | To do | `web:pages/Run#CancelRun` `api:POST /v1/runs/{run}/cancel` |
| Cancel a run without reversing it | Action | A run, Cancel run | No | No | `building/one-run.md` | To do | `web:pages/Run#CancelRun` `api:POST /v1/runs/{run}/cancel` |
| Settle a step nobody is sure about: it happened, record it as completed | Action | A run, Resolve | No | No | `building/one-run.md` | To do | `web:pages/Run#Resolve` `api:POST /v1/runs/{run}/steps/{step}/resolve` |
| Settle a step nobody is sure about: it did not happen, send it again (tick I checked with the provider that this did not happen) | Action | A run, Resolve | No | No | `building/one-run.md` | To do | `web:pages/Run#Resolve` `api:POST /v1/runs/{run}/steps/{step}/resolve` |
| Settle a step nobody is sure about: fail the step | Action | A run, Resolve | No | No | `building/one-run.md` | To do | `web:pages/Run#Resolve` `api:POST /v1/runs/{run}/steps/{step}/resolve` |
| Output to record, and Note (required) | Setting | A run, Resolve | No | No | `building/one-run.md` | To do | `web:pages/Run#Resolve` |

## Let the AI repair a failed run

The fix Taskiem proposes when a run fails, and what you can do with it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See why a run failed, and the fix proposed | Screen | A run, Proposed fix | No | No | `building/repair-a-failed-run.md` | To do | `web:pages/Run#RunPage` `web/src/pages/RepairPanel.tsx` |
| Accept: publish and resume | Action | A run, Proposed fix | No | No | `building/repair-a-failed-run.md` | To do | `web:pages/Run#RunPage` `web/src/pages/RepairPanel.tsx` `api:POST /v1/repairs/{id}/accept` |
| Retry from the failed step | Action | A run, Proposed fix | No | No | `building/repair-a-failed-run.md` | To do | `web:pages/Run#RunPage` `web/src/pages/RepairPanel.tsx` `api:POST /v1/repairs/{id}/accept` |
| Resume now, once the fix is promoted | Action | A run, Proposed fix | No | No | `building/repair-a-failed-run.md` | To do | `web:pages/Run#RunPage` `web/src/pages/RepairPanel.tsx` `api:POST /v1/repairs/{id}/accept` |
| Dismiss a proposed fix | Action | A run, Proposed fix | No | No | `building/repair-a-failed-run.md` | To do | `web:pages/Run#RunPage` `web/src/pages/RepairPanel.tsx` `api:POST /v1/repairs/{id}/dismiss` |
| Turn AI repair of failed runs on or off (on to start with) | Setting | No | No | No | `building/repair-a-failed-run.md` | To do | `api:PUT /v1/repairs/settings` `docs/ai.md` |

## The dashboard

How well your workflows are running, in figures.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Environment | Setting | Dashboard | No | No | `building/dashboard.md` | To do | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Period: 24 hours, 7, 30 or 90 days | Setting | Dashboard | Today, this week's jobs (7 days) | No | `building/dashboard.md` | To do | `route:/dashboard` `web:pages/Dashboard#Dashboard` `phone:chat/today_tab#TodayTab` |
| Success rate | Screen | Dashboard | No | No | `building/dashboard.md` | To do | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Runs, and runs per day | Screen | Dashboard | Today, Jobs this week | No | `building/dashboard.md` | To do | `route:/dashboard` `web:pages/Dashboard#Dashboard` `phone:chat/today_tab#TodayTab` |
| How long runs take (Duration p95) | Screen | Dashboard | No | No | `building/dashboard.md` | To do | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Needs reconciliation | Screen | Dashboard | No | No | `building/dashboard.md` | To do | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Approvals pending | Screen | Dashboard | No | No | `building/dashboard.md` | To do | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Failing steps, and failing connectors | Screen | Dashboard | No | No | `building/dashboard.md` | To do | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Workflows, each with its runs | Screen | Dashboard | No | No | `building/dashboard.md` | To do | `route:/dashboard` `web:pages/Dashboard#Dashboard` |

## Approve or reject

Deciding what waits for you, and what may be asked of you first.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what waits for your approval | Screen | Approvals | Today, Needs you | Type "approvals" | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/today_tab#TodayTab` `chat:staff.approvals` `api/whatsapp_approvals.go` |
| Approve | Action | Approvals | Today, Needs you, Approve; or the card in Taskiem chat | Tap Approve | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` `web:pages/ChatAlerts#ApproveSheet` `web/src/pages/ChatApprovalCard.tsx` `mobile/lib/chat/approval_card.dart` `api/whatsapp_approvals.go` |
| Reject | Action | Approvals | The card in Taskiem chat, Reject | Tap Reject | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` `web:pages/ChatAlerts#ApproveSheet` `web/src/pages/ChatApprovalCard.tsx` `mobile/lib/chat/approval_card.dart` `api/whatsapp_approvals.go` |
| Comment (optional) | Setting | Approvals | The approve sheet, A comment | No | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` |
| A comment is at most 500 characters | Limit | Approvals | No | No | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` |
| Confirm with your passkey | Action | Approvals | The approve sheet | The link sent to confirm it on the web | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` `api/whatsapp_approvals.go` |
| Confirm with a code from your authenticator app | Action | Approvals | The approve sheet, Use a code from your authenticator instead | The link sent to confirm it on the web | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` `api/whatsapp_approvals.go` |
| Confirm with your WhatsApp PIN | Action | No | No | WhatsApp's PIN form after you tap Approve | `building/approvals.md` | To do | `api/whatsapp_pin.go` `api/whatsapp_flows.go` |
| See a warning that it is the First payment to this account | Screen | Approvals | The approve sheet | In the approval's message | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` |
| See that you are the only approver | Screen | Approvals | The card in Taskiem chat, Only you can approve | In the approval's message | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `mobile/lib/chat/approval_card.dart` |
| See which level it is at, and until when it waits | Screen | Approvals | The approve sheet | In the approval's message | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` `api/whatsapp_approvals.go` |
| Open the run an approval belongs to | Action | Approvals | No | No | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` |
| You cannot approve a run you started or made, unless nobody else can | Limit | Approvals | The approve sheet | When you tap Approve | `building/approvals.md` | To do | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `api/whatsapp_approvals.go` |
| Five wrong PINs in 15 minutes stop the PIN for 15 minutes | Limit | No | No | WhatsApp's PIN form | `building/approvals.md` | To do | `api/whatsapp_pin.go` |
| The link to confirm an approval on the web lasts 10 minutes | Limit | No | No | In the message | `building/approvals.md` | To do | `whatsapp:taskiem_stepup_link` |
| An approval waits for you: in the bell | Message | The bell | No | No | `building/approvals.md` | To do | `bell:api/whatsapp_approvals#waQueueApproval` `api/whatsapp_approvals.go` |
| An approval waits for you: on your phone | Message | The phone notification, in the browser | The phone notification | No | `building/approvals.md` | To do | `push:approvals` `engine/push/push.go` |
| An approval waits for you: on WhatsApp, with Approve and Reject | Message | No | No | WhatsApp message to each approver | `building/approvals.md` | To do | `whatsapp:taskiem_approval_request` `api/whatsapp_approvals.go` |
| An approval waits for you: on Telegram or Slack, with buttons | Message | No | No | Telegram or Slack message to each approver | `building/approvals.md` | To do | `api/telegram.go` `api/slack.go` |
| The link to confirm a decision with your passkey or code | Message | No | No | WhatsApp message to the approver | `building/approvals.md` | To do | `whatsapp:taskiem_stepup_link` |

## Let someone approve for you

Handing your approvals to a colleague for a while.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Delegate your approvals to a colleague | Action | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | To do | `route:/approvals` `api:POST /v1/delegations` |
| The roles you hand over | Setting | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | To do | `route:/approvals` `api:POST /v1/delegations` |
| Ends | Setting | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | To do | `route:/approvals` `api:POST /v1/delegations` |
| Reason | Setting | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | To do | `route:/approvals` `api:POST /v1/delegations` |
| Revoke a delegation | Action | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | To do | `route:/approvals` `api:DELETE /v1/delegations/{id}` |
| A delegation lasts at most 90 days | Limit | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | To do | `route:/approvals` `api:POST /v1/delegations` `api/governance.go` |

## Approval policies

Rules on who must approve what, by amount and by role.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See each policy and its versions | Screen | Approval policies | No | No | `building/approval-policies.md` | To do | `route:/policies` `web:pages/Policies#Policies` |
| Save a policy version | Action | Approval policies | No | No | `building/approval-policies.md` | To do | `route:/policies` `web:pages/Policies#Policies` `api:PUT /v1/policies/{name}` |
| Name | Setting | Approval policies | No | No | `building/approval-policies.md` | To do | `route:/policies` `web:pages/Policies#Policies` |
| Policy JSON (levels, roles, amounts, and what proof is asked) | Setting | Approval policies | No | No | `building/approval-policies.md` | To do | `route:/policies` `web:pages/Policies#Policies` |
| The proof an approver must give: WhatsApp PIN, authenticator code or passkey | Setting | Approval policies | No | No | `building/approval-policies.md` | To do | `route:/policies` `web:pages/Policies#Policies` `api/whatsapp_pin.go` |
| Edit as new version | Action | Approval policies | No | No | `building/approval-policies.md` | To do | `route:/policies` `web:pages/Policies#Policies` |
| Approve a colleague's policy version | Action | Approval policies | No | No | `building/approval-policies.md` | To do | `route:/policies` `web:pages/Policies#Policies` `api:POST /v1/policies/{name}/versions/{v}/approve` |
| Reject a colleague's policy version | Action | Approval policies | No | No | `building/approval-policies.md` | To do | `route:/policies` `web:pages/Policies#Policies` `api:POST /v1/policies/{name}/versions/{v}/reject` |

## Rules on changes

When a second person must agree to a change, whether AI steps may run, and how long history is kept.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Publishing a workflow needs a second publisher, in every environment | Setting | Secrets & settings | No | No | `building/two-person-rules.md` | To do | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| Publishing needs a second publisher only in these environments | Setting | Secrets & settings | No | No | `building/two-person-rules.md` | To do | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| A new approval policy version needs a second person | Setting | Secrets & settings | No | No | `building/two-person-rules.md` | To do | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| Let workflows ask the AI model | Setting | Secrets & settings | No | No | `building/two-person-rules.md` | To do | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| Retention (how long a finished run's history is kept, 90 days to start with) | Setting | Secrets & settings | No | No | `building/two-person-rules.md` | To do | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| Only the owner can change these rules | Limit | Secrets & settings | No | No | `building/two-person-rules.md` | To do | `web:pages/Settings#Governance` `api:PUT /v1/governance` |

## Alerts

Being told when a run fails, an approval waits too long or a key is about to end.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a channel | Action | Alerts | No | No | `building/alerts.md` | To do | `route:/alerts` `web:pages/Alerts#Alerts` `web:pages/Alerts#AddChannel` `api:POST /v1/alerts/channels` |
| Kind of channel: Email | Setting | Alerts, Channels | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddChannel` |
| Kind of channel: Slack | Setting | Alerts, Channels | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddChannel` |
| Kind of channel: Webhook | Setting | Alerts, Channels | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddChannel` |
| Kind of channel: WhatsApp (members' linked numbers) | Setting | Alerts, Channels | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddChannel` |
| Kind of channel: Telegram (members' linked accounts) | Setting | Alerts, Channels | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddChannel` |
| Channel name | Setting | Alerts, Channels | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddChannel` |
| Recipients | Setting | Alerts, Channels | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddChannel` |
| Copy a webhook channel's signing key (shown once) | Action | Alerts, Channels | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddChannel` |
| Send test | Action | Alerts, Channels | No | No | `building/alerts.md` | To do | `route:/alerts` `web:pages/Alerts#Alerts` `api:POST /v1/alerts/channels/{id}/test` |
| Delete a channel | Action | Alerts, Channels | No | No | `building/alerts.md` | To do | `route:/alerts` `web:pages/Alerts#Alerts` `api:DELETE /v1/alerts/channels/{id}` |
| Add a rule | Action | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` `api:POST /v1/alerts/rules` |
| Rule name | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| When: A run fails | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| When: A run takes longer than (1 hour to start with) | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| When: An approval waits longer than (24 hours to start with) | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| When: A step needs reconciliation | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| When: A provider changes its responses | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| When: A credential or API key expires within (7 days to start with) | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| When: The audit log is anchored (email the signed anchor) | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| When: A plan limit is reached (run quota, backlog, ingest rate) | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| When: A fix is proposed for a failed run (AI repair) | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| When: Your own encryption key (BYOK) is unavailable, or works again | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| Threshold | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| Environment | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| Which channels a rule tells | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `web:pages/Alerts#AddRule` |
| Turn a rule on or off | Setting | Alerts, Rules | No | No | `building/alerts.md` | To do | `route:/alerts` `web:pages/Alerts#Alerts` `api:PUT /v1/alerts/rules/{id}` |
| Delete a rule | Action | Alerts, Rules | No | No | `building/alerts.md` | To do | `route:/alerts` `web:pages/Alerts#Alerts` `api:DELETE /v1/alerts/rules/{id}` |
| See recent alerts, and whether each was delivered | Screen | Alerts, Recent alerts | No | No | `building/alerts.md` | To do | `route:/alerts` `web:pages/Alerts#Alerts` |
| A rule found something: in the bell | Message | The bell | No | No | `building/alerts.md` | To do | `bell:engine/alerts/people#ruleNotice` |
| Something in your setup needs you: in the bell | Message | The bell | No | No | `building/alerts.md` | To do | `bell:engine/alerts/people#setupNotice` |
| An alert on your phone | Message | The phone notification, in the browser | The phone notification | No | `building/alerts.md` | To do | `push:alerts` `engine/push/push.go` |
| A run failed: to the owners, whoever published it and whoever started it | Message | The bell | No | WhatsApp or Telegram, else email, as each person chose | `building/alerts.md` | To do | `bell:engine/alerts/people#outcome` `whatsapp:taskiem_run_failed` |
| A run you started finished: to whoever started it | Message | The bell | No | WhatsApp or Telegram, else email, as they chose | `building/alerts.md` | To do | `bell:engine/alerts/people#outcome` `whatsapp:taskiem_run_completed` |
| A run needs a person to check with the provider: to the owners | Message | The bell | No | WhatsApp or Telegram, else email, as each person chose | `building/alerts.md` | To do | `bell:engine/alerts/people#outcome` `whatsapp:taskiem_needs_reconciliation` |
| An approval has waited too long | Message | The bell | No | WhatsApp message to the people a rule names | `building/alerts.md` | To do | `whatsapp:taskiem_approval_waiting` `bell:engine/alerts/people#ruleNotice` |
| Any other alert (slow runs, keys about to expire, plan limits) | Message | The bell | No | WhatsApp message to the people a rule names | `building/alerts.md` | To do | `whatsapp:taskiem_alert` `bell:engine/alerts/people#ruleNotice` |

## Reports for an audit

Records of approvals, changes and personal data for a period, to read or download.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Report: Approvals | Screen | Reports | No | No | `building/reports.md` | To do | `route:/reports` `web:pages/Reports#Reports` |
| Report: Failed and reconciled effects | Screen | Reports | No | No | `building/reports.md` | To do | `route:/reports` `web:pages/Reports#Reports` |
| Report: Access to personal data | Screen | Reports | No | No | `building/reports.md` | To do | `route:/reports` `web:pages/Reports#Reports` |
| Report: Workflow changes | Screen | Reports | No | No | `building/reports.md` | To do | `route:/reports` `web:pages/Reports#Reports` |
| Report: Audit chain | Screen | Reports | No | No | `building/reports.md` | To do | `route:/reports` `web:pages/Reports#Reports` |
| Report: Secret use | Screen | Reports | No | No | `building/reports.md` | To do | `route:/reports` `web:pages/Reports#Reports` |
| From, and To (the last 90 days to start with) | Setting | Reports | No | No | `building/reports.md` | To do | `route:/reports` `web:pages/Reports#Reports` |
| Download CSV | Action | Reports | No | No | `building/reports.md` | To do | `route:/reports` `web:pages/Reports#Reports` |

## Connect your services

Linking the banks, messaging and other services your workflows use, and keeping the links working.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what is connected | Screen | Connections | No | No | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` |
| Connect a service in one click (it asks you to sign in) | Action | Connections, Connect | Taskiem chat, the connect link (opens the browser) | Type "connect" and the service's name | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` `api:POST /v1/connections/oauth/start` `api:POST /v1/connect/{token}/oauth` `phone:chat/connect#ConnectSheet` `api/connect_links.go` |
| Connect a service with its keys | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect" and the service's name | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` `api:POST /v1/connections` `api:POST /v1/connect/{token}` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `api/whatsapp_flows.go` |
| Service | Setting | Connections, New connection | No | No | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` |
| Which kind? (live or test) | Setting | Connections, New connection | Taskiem chat, the connect link, Which kind? | No | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` `phone:chat/connect#ConnectSheet` |
| Name of the connection (main to start with) | Setting | Connections, New connection, More options | No | No | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` |
| Environment | Setting | Connections, New connection, More options, with Advanced on | No | No | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` |
| Make a key pair for me, and Copy the public key | Action | Connections, New connection | No | No | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` |
| Paste details instead of signing in | Action | Connections, New connection | No | No | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` |
| Check and save (the keys are tried before they are kept) | Action | Connections, New connection | Taskiem chat, the connect link | No | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` `api:POST /v1/connections/check` `phone:chat/connect#ConnectSheet` |
| Copy the addresses to paste into the service (shown once) | Action | Connections, after you connect | Taskiem chat, after you connect | No | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` `web/src/pages/MadeWebhooks.tsx` `phone:chat/connect#ConnectSheet` |
| Check that a connection still works | Action | Connections, Check | No | No | `building/connections.md` | To do | `route:/connections` `web:pages/Connections#NewConnection` `api:POST /v1/connections/{id}/check` |
| Add the keys a connection still misses | Action | Connections, a connection's row | No | No | `building/connections.md` | To do | `web:pages/Connections#CompleteConnection` `api:PUT /v1/connections/{id}/credentials` |
| Disconnect a service | Action | Connections, Disconnect | No | No | `building/connections.md` | To do | `web:pages/Connections#Disconnect` `api:DELETE /v1/connections/{id}` |
| Disconnect anyway, when workflows still use it | Action | Connections, Disconnect | No | No | `building/connections.md` | To do | `web:pages/Connections#Disconnect` `api:DELETE /v1/connections/{id}` |
| Copy the Webhook for the money log | Action | Connections, a connection's row | No | No | `building/connections.md` | To do | `route:/connections` |
| Acknowledge a service whose answers have changed (Contract drift) | Action | Connections, Contract drift | No | No | `building/connections.md` | To do | `route:/connections` `api:POST /v1/connector-drift/acknowledge` |
| The page a connect link opens | Screen | The connect link's page | Taskiem chat, the connect link | Tap the link | `building/connections.md` | To do | `route:/c/:token` `web:pages/Connect#ConnectPage` `phone:chat/connect#ConnectSheet` `api/connect_links.go` |
| A connect link works once, and for 15 minutes | Limit | The connect link's page | Taskiem chat, the connect link | In the message with the link | `building/connections.md` | To do | `route:/c/:token` `web:pages/Connect#ConnectPage` `api/connect_links.go` |
| The chat is told once a service is connected | Message | No | Taskiem chat | The message after you connect | `building/connections.md` | To do | `api/connect_links.go` |
| How many connections your plan allows | Limit | Connections, when you connect one more | No | No | `building/connections.md` | To do | `api:POST /v1/connections` `engine/runtime/limits.go` |

## Find and install more services

Connectors made by others: installing, upgrading and removing them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Find a service | Action | Connector catalogue | No | No | `building/connector-catalogue.md` | To do | `route:/catalogue` |
| Install a connector, agreeing to what it may reach | Action | Connector catalogue, Available, I agree to these hosts and changes for this organisation | No | No | `building/connector-catalogue.md` | To do | `route:/catalogue` `web:pages/Catalogue#InstallDialog` `api:POST /v1/catalogue/installs` |
| Upgrade to a newer version, agreeing to what changes | Action | Connector catalogue, Installed | No | No | `building/connector-catalogue.md` | To do | `route:/catalogue` `web:pages/Catalogue#UpgradeDialog` `api:POST /v1/catalogue/installs/{id}/{major}/upgrade` |
| Uninstall a connector | Action | Connector catalogue, Installed | No | No | `building/connector-catalogue.md` | To do | `route:/catalogue` `api:DELETE /v1/catalogue/installs/{id}/{major}` |
| Set up your name as a publisher (with Taskiem's command line) | Action | No | No | No | `building/make-your-own-connector.md` | To do | `api:PUT /v1/catalogue/publisher` `cmd/taskiem/connectorpkg.go` |
| Send a connector for review (with Taskiem's command line) | Action | No | No | No | `building/make-your-own-connector.md` | To do | `api:POST /v1/catalogue/submissions` `cmd/taskiem/connectorpkg.go` |
| Publish a connector once reviewed (with Taskiem's command line) | Action | No | No | No | `building/make-your-own-connector.md` | To do | `api:POST /v1/catalogue/submissions/{id}/publish` `cmd/taskiem/connectorpkg.go` |
| Withdraw a connector you sent (with Taskiem's command line) | Action | No | No | No | `building/make-your-own-connector.md` | To do | `api:POST /v1/catalogue/submissions/{id}/withdraw` `cmd/taskiem/connectorpkg.go` |
| Revoke a connector you published (with Taskiem's command line) | Action | No | No | No | `building/make-your-own-connector.md` | To do | `api:POST /v1/catalogue/submissions/{id}/revoke` `cmd/taskiem/connectorpkg.go` |
| Upload your own connector (its Manifest and Module) | Action | Connections, Your connectors | No | No | `building/make-your-own-connector.md` | To do | `web:pages/Connections#OwnConnectors` `api:POST /v1/tenant-connectors` |
| Disable a version of your own connector | Action | Connections, Your connectors | No | No | `building/make-your-own-connector.md` | To do | `web:pages/Connections#OwnConnectors` `api:POST /v1/tenant-connectors/{id}/{version}/disable` |

## Environments

Keeping a place to test apart from the real one.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add an environment | Action | Secrets & settings, Environments | No | No | `building/environments.md` | To do | `web:pages/Settings#Environments` `api:POST /v1/environments` |
| Takes versions: when published | Setting | Secrets & settings, Environments | No | No | `building/environments.md` | To do | `web:pages/Settings#Environments` `api:PUT /v1/environments/{env}` |
| Takes versions: by promotion from another environment | Setting | Secrets & settings, Environments | No | No | `building/environments.md` | To do | `web:pages/Settings#Environments` `api:PUT /v1/environments/{env}` |

## Secrets and settings your workflows read

Values workflows use, and keys kept so nobody can read them back.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Set secret (it cannot be read back) | Action | Secrets & settings | No | No | `building/secrets-and-variables.md` | To do | `web:pages/Settings#Secrets` `api:PUT /v1/secrets/{env}/{name}` |
| Delete a secret | Action | Secrets & settings | No | No | `building/secrets-and-variables.md` | To do | `web:pages/Settings#Secrets` `api:DELETE /v1/secrets/{env}/{name}` |
| Set variable | Action | Secrets & settings, Settings your workflows read | No | Reply when a draft asks for it | `building/secrets-and-variables.md` | To do | `web:pages/Settings#Variables` `api:PUT /v1/variables/{env}/{name}` `api/chat_publish.go` |
| A variable as JSON (Advanced: enter JSON) | Setting | Secrets & settings, Settings your workflows read | No | No | `building/secrets-and-variables.md` | To do | `web:pages/Settings#Variables` |
| How many secrets your plan allows | Limit | Secrets & settings, when you set one more | No | No | `building/secrets-and-variables.md` | To do | `api:PUT /v1/secrets/{env}/{name}` `engine/runtime/limits.go` |

## Keep workflows in Git

Linking an environment to a repository, so changes go through it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Connect a repository | Action | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Host: GitHub, GitLab or Bitbucket Cloud | Setting | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| API URL | Setting | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Mode: Platform-led (publishing opens a pull request) | Setting | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Mode: Git-led (pushes to the branch deploy) | Setting | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Repository | Setting | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Branch | Setting | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Workflows directory | Setting | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Tests directory | Setting | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Access token | Setting | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Atlassian account email | Setting | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Copy the webhook secret (shown once) | Action | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Deploy from the repository now | Action | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` `api:POST /v1/git/{env}/sync` |
| See past syncs | Screen | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Disconnect a repository | Action | Secrets & settings, Git | No | No | `building/git.md` | To do | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` `api:DELETE /v1/git/{env}` |
| Approve a colleague's change to a Git connection | Action | No | No | No | `building/git.md` | To do | `api:POST /v1/git/{env}/approve` `docs/git.md` |
| Reject a colleague's change to a Git connection | Action | No | No | No | `building/git.md` | To do | `api:POST /v1/git/{env}/reject` `docs/git.md` |
| Send a workflow's version to Git as a pull request | Action | The workflow | No | No | `building/git.md` | To do | `web:pages/Editor#Editor` `api:POST /v1/workflows/{wf}/versions/{v}/git-request` |
| See that a workflow is kept in Git, so it cannot be changed here | Screen | The workflow | No | No | `building/git.md` | To do | `web:pages/Editor#Editor` |
| A workflow from Git whose maker is not known needs two approvals | Limit | Approvals | No | When you tap Approve | `building/git.md` | To do | `docs/git.md` `api/git.go` |

## USSD: let people dial a code

A menu on a short code that any phone can dial, and what a caller sees.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Connect an aggregator (Africa's Talking) | Action | Secrets & settings, USSD channels | No | No | `building/ussd.md` | To do | `web:pages/USSDChannels#NewChannel` `api:PUT /v1/ussd/channels/{provider}` `api/ussd_admin.go` |
| Channel environment | Setting | Secrets & settings, USSD channels | No | No | `building/ussd.md` | To do | `web:pages/USSDChannels#NewChannel` `api:PUT /v1/ussd/channels/{provider}` `web:pages/USSDChannels#ChannelRow` |
| Allowed addresses | Setting | Secrets & settings, USSD channels | No | No | `building/ussd.md` | To do | `web:pages/USSDChannels#NewChannel` `api:PUT /v1/ussd/channels/{provider}` `web:pages/USSDChannels#ChannelRow` |
| At most 32 allowed addresses | Limit | Secrets & settings, USSD channels | No | No | `building/ussd.md` | To do | `web:pages/USSDChannels#NewChannel` `api:PUT /v1/ussd/channels/{provider}` `api/ussd_admin.go` |
| Copy the callback URL (shown once) | Action | Secrets & settings, USSD channels | No | No | `building/ussd.md` | To do | `web:pages/USSDChannels#NewChannel` `api:PUT /v1/ussd/channels/{provider}` |
| Rotate token (the old URL stops working at once) | Action | Secrets & settings, USSD channels | No | No | `building/ussd.md` | To do | `web:pages/USSDChannels#ChannelRow` `api:PUT /v1/ussd/channels/{provider}` |
| Turned off (callbacks get 404) | Setting | Secrets & settings, USSD channels | No | No | `building/ussd.md` | To do | `web:pages/USSDChannels#ChannelRow` `api:PUT /v1/ussd/channels/{provider}` |
| Disconnect a USSD channel | Action | Secrets & settings, USSD channels | No | No | `building/ussd.md` | To do | `web:pages/USSDChannels#ChannelRow` `api:DELETE /v1/ussd/channels/{provider}` |
| See which workflow answers each service code | Screen | Secrets & settings, USSD channels | No | No | `building/ussd.md` | To do | `web/src/pages/USSDChannels.tsx` |
| The service code a menu answers | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | To do | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| A menu screen: words and numbered choices | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | To do | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| A question screen: what is typed is checked and kept | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | To do | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| A confirm screen: 1 for Yes, 2 for Cancel | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | To do | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| An end screen: last words, and nothing is started | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | To do | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| Show a choice only when | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | To do | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| Tell the caller how it ended, by SMS | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | To do | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` `api/ussd_notify.go` |
| The caller's first screen | Screen | No | The phone's dialler, the service code | No | `building/ussd.md` | To do | `engine/ussd/walk.go` `api/ussd.go` |
| The caller goes back a screen (0) or to the start (00) | Action | No | The phone's dialler, the service code | No | `building/ussd.md` | To do | `engine/ussd/walk.go` |
| The caller picks a language (0. Language on the first screen) | Action | No | The phone's dialler, the service code | No | `building/ussd.md` | To do | `api/ussd_lang.go` |
| The caller confirms, and gets a reference | Action | No | The phone's dialler, the service code | No | `building/ussd.md` | To do | `engine/ussd/walk.go` `api/ussd.go` |
| The caller hears by SMS that it is complete, or could not be completed | Message | No | An SMS to the caller | No | `building/ussd.md` | To do | `api/ussd_notify.go` |
| A screen holds at most 182 characters (use 160 in Nigeria) | Limit | The workflow's problems list | No | No | `building/ussd.md` | To do | `engine/ussd/menu.go` `docs/ussd.md` |
| A menu has at most 50 screens, and 9 choices on a screen | Limit | The workflow's problems list | No | No | `building/ussd.md` | To do | `engine/ussd/menu.go` |
| A caller's session lasts at most 4 minutes | Limit | No | The phone's dialler, the service code | No | `building/ussd.md` | To do | `api/ussd.go` |
| One number may open 20 sessions in 10 minutes, and confirm 5 times an hour | Limit | No | The phone's dialler, the service code | No | `building/ussd.md` | To do | `api/ussd.go` |
| One workflow for each service code in an environment | Limit | The workflow, when you publish | No | No | `building/ussd.md` | To do | `docs/ussd.md` `api/ussd.go` |

## Forms people fill in

Making a form, sharing it, pausing it and reading what came in.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See your forms, and how many answers each has | Screen | Forms | No | No | `building/forms.md` | To do | `route:/forms` `web:pages/Forms#Forms` |
| Search your forms, and choose which to show | Setting | Forms, above the list | No | No | `building/forms.md` | To do | `web:pages/Forms#Forms` |
| One form's page: its latest answers, what it asks, sharing it, when it is open | Screen | Forms, a form | No | No | `building/forms.md` | To do | `route:/forms/:id/manage` `web:pages/FormPage#OneForm` |
| See a form as people see it | Action | Forms, a form, See it as people do | No | No | `building/forms.md` | To do | `web:pages/FormPage#OneForm` |
| Delete a form | Action | Forms, a form, Delete | No | No | `building/forms.md` | To do | `web:pages/FormPage#OneForm` `api:DELETE /v1/forms/{id}` |
| Bring a deleted form back | Action | Forms, a deleted form, Bring it back | No | No | `building/forms.md` | To do | `web:pages/FormPage#OneForm` `api:POST /v1/forms/{id}/restore` |
| New form | Action | Forms | No | No | `building/forms.md` | To do | `web:pages/Forms#NewForm` `route:/forms` |
| What the form is called | Setting | Forms, New form | No | No | `building/forms.md` | To do | `web:pages/Forms#NewForm` |
| When someone fills it in: tell me on WhatsApp, or by email | Setting | Forms, New form | No | No | `building/forms.md` | To do | `web:pages/Forms#NewForm` |
| When someone fills it in: just keep the answers here | Setting | Forms, New form | No | No | `building/forms.md` | To do | `web:pages/Forms#NewForm` |
| A form's name is at most 120 characters | Limit | Forms, New form | No | No | `building/forms.md` | To do | `web:pages/Forms#NewForm` |
| Copy a form's link | Action | Forms, a form | No | No | `building/forms.md` | To do | `route:/forms` |
| Put a form on your website | Action | Forms, a form, Share it | No | No | `building/forms.md` | To do | `route:/forms` |
| Pause a form | Action | Forms, a form | No | No | `building/forms.md` | To do | `route:/forms` `api:PATCH /v1/forms/{id}` |
| Resume a form | Action | Forms, a form | No | No | `building/forms.md` | To do | `route:/forms` `api:PATCH /v1/forms/{id}` |
| Close a form | Action | Forms, a form | No | No | `building/forms.md` | To do | `route:/forms` `api:PATCH /v1/forms/{id}` |
| Reopen a form | Action | Forms, a form | No | No | `building/forms.md` | To do | `route:/forms` `api:PATCH /v1/forms/{id}` |
| Opens at | Setting | Forms, a form, Change times and limit | No | No | `building/forms.md` | To do | `web:pages/Forms#FormSettings` `api:PATCH /v1/forms/{id}` |
| Closes at | Setting | Forms, a form, Change times and limit | No | No | `building/forms.md` | To do | `web:pages/Forms#FormSettings` `api:PATCH /v1/forms/{id}` |
| At most this many answers | Setting | Forms, a form, Change times and limit | No | No | `building/forms.md` | To do | `web:pages/Forms#FormSettings` `api:PATCH /v1/forms/{id}` |
| Closed message | Setting | Forms, a form, Change times and limit | No | No | `building/forms.md` | To do | `web:pages/Forms#FormSettings` `api:PATCH /v1/forms/{id}` |
| A closed message is at most 300 characters, with no links | Limit | Forms, a form, Change times and limit | No | No | `building/forms.md` | To do | `web:pages/Forms#FormSettings` `api:PATCH /v1/forms/{id}` |
| See that Taskiem has suspended a form | Screen | Forms, a form | No | No | `building/forms.md` | To do | `route:/forms` |
| See the answers (the last 100) | Screen | Forms, a form, Latest answers, See all | No | No | `building/forms.md` | To do | `route:/forms/:id/submissions` `web:pages/Forms#FormSubmissions` |
| Open one answer, and its run | Screen | Forms, a form's answers | No | No | `building/forms.md` | To do | `web:pages/Forms#SubmissionAnswers` `route:/forms/:id/submissions` |
| Reveal personal data in an answer (it is recorded) | Action | Forms, a form's answers, Reveal personal data | No | No | `building/forms.md` | To do | `web:pages/Forms#SubmissionAnswers` |
| Download a file someone sent | Action | Forms, a form's answers | No | No | `building/forms.md` | To do | `web:pages/Forms#SubmissionAnswers` |
| A form is getting too many answers, so people are asked for a code: to the owners | Message | The bell | No | No | `building/forms.md` | To do | `engine/forms/delivery.go` `bell:engine/alerts/people#setupNotice` |
| A form takes 500 answers an hour before it asks each person for a code | Limit | The form's page | The form's page, in the browser | No | `building/forms.md` | To do | `docs/forms.md` `engine/forms/delivery.go` |

## Links for one person each

Sending a form to chosen people, each with a link that works once.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Make a number of open links | Action | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | To do | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| Make a link for each person, by phone number or email | Action | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | To do | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| Days until they expire | Setting | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | To do | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| Copy every link, or Download CSV (shown once) | Action | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | To do | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| At most 500 links at a time | Limit | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | To do | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| A link lasts 1 to 30 days | Limit | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | To do | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |

## Sell with a form

Turning a form into one people can order and pay from.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Sell something with this form | Action | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | To do | `web:pages/SellForm#SellSheet` `api:POST /v1/forms/{id}/sell` |
| On which page | Setting | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | To do | `web:pages/SellForm#SellSheet` `api:POST /v1/forms/{id}/sell` |
| The product | Setting | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | To do | `web:pages/SellForm#SellSheet` `api:POST /v1/forms/{id}/sell` |
| The packages: items, price and words of each | Setting | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | To do | `web:pages/SellForm#SellSheet` `api:POST /v1/forms/{id}/sell` |
| Button, and Line above the button | Setting | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | To do | `web/src/pages/SellForm.tsx` |
| The order form a customer fills in | Screen | The shop's order form page | The shop's order form page, in the browser | No | `building/sell-with-a-form.md` | To do | `public:form` |
| The page a shop shows while it is with Taskiem for a check (Coming soon) | Screen | The shop's address | The shop's address, in the browser | No | `shop/set-up-your-shop.md` | Written | `public:setup` `public:embedsetup` |
| Take orders from another website or tool | Action | Desk, "Orders from other tools", gives the link and secret | No | No | `desk/orders-from-other-tools.md` | Written | `api:POST /v1/in/orders/{id}` |

## Write a form's questions

The questions of a form, their kinds and what each may take.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Form title | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| Form description | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| Add a question | Action | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Move a question up or down | Action | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Remove a question | Action | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Question | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Name (the answer's key) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` `web:canvas/FormEditor#NameInput` |
| Type: Short text | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Long text | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Number | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Money (naira) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Email | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Phone (Nigeria) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Web address | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Date | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Time | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Date and time | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Choice | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Several choices | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Yes or no | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Consent | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: File | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Type: Hidden | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Required | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Help text | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Placeholder | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Whole naira only, or Whole numbers only | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Choices | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` `web:canvas/FormEditor#LinesInput` |
| What they agree to | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Files taken: PDF, Any image, JPEG, PNG | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Largest file (MB) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| A file is at most 25 MB (10 MB when you set none) | Limit | The workflow's Settings tab, Questions | The form's page, in the browser | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` `public:hostedform` |
| At most 10 files with one answer | Limit | The form's page | The form's page, in the browser | No | `building/form-questions.md` | To do | `public:hostedform` `engine/forms/service.go` |
| Can be filled in from the link | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| From the member's account | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Personal data (what kind an answer is) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Page a question is on | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FieldsEditor` |
| Split into pages | Action | The workflow's Settings tab, Pages | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#PagesEditor` |
| Page title | Setting | The workflow's Settings tab, Pages | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#PagesEditor` |
| Show only when | Setting | The workflow's Settings tab, Pages | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#PagesEditor` `web:canvas/PlainPickers#RulesBuilder` |
| Preview the form | Screen | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` `web:forms/FormView#FormField` |

## Who can fill in a form, and what they see after

Opening a form to everyone, to chosen people or to your team, and the thank-you.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Who can fill it in: Anyone with the link | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| Who can fill it in: Only people you send a one-time link | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| Who can fill it in: Members of your organisation | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| Only these roles | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| Check who they are: No code | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| Check who they are: by phone, a 6-digit code | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| Check who they are: by email, a 6-digit code | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| One answer per: phone number, email address or member | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| They see: A thank-you message | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| They see: One of your web pages | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| They see: The workflow's answer | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| A person waits at most 30 seconds for the workflow's answer | Limit | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| Thank-you message | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| Give them a status link | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | To do | `web:canvas/FormEditor#FormTriggerEditor` |
| The form's page | Screen | The form's link | The form's link, in the browser | No | `building/who-can-fill-in-a-form.md` | To do | `public:hostedform` |
| The page after a form is sent, with its reference | Screen | The form's link | The form's link, in the browser | No | `building/who-can-fill-in-a-form.md` | To do | `public:formdone` |
| The page of a form that is closed, paused or not open yet | Screen | The form's link | The form's link, in the browser | No | `building/who-can-fill-in-a-form.md` | To do | `public:formclosed` |
| The page of a form that must be answered in the Taskiem app | Screen | The form's link | The form's link, in the browser | No | `building/who-can-fill-in-a-form.md` | To do | `public:formapp` |
| Get updates about an answer on your phone | Action | The page after a form is sent | The page after a form is sent, in the browser | Tap the link, then send the message | `building/who-can-fill-in-a-form.md` | To do | `public:formdone` `api/forms_followup_wa.go` |
| The 6-digit code that checks who someone is | Message | No | No | SMS or email to the person filling it in | `building/who-can-fill-in-a-form.md` | To do | `docs/forms.md` |

## Ask someone for answers in the middle of a workflow

The form step: who it goes to, reminders, and what happens when nobody answers.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Title, and Description | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` |
| Send to: A phone number | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` |
| Send to: An email address | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` |
| Send to: Members with a role | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` `web:forms/RolePicker#RolePicker` |
| Send to: The person who started it | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` |
| Send the link by SMS, or by email | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` |
| Ask for a code sent to them before they answer | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` |
| Questions | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` `web:canvas/FormEditor#FieldsEditor` |
| Offer “Our saved places” as the answers | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` |
| Fill in answers from the run | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` |
| Wait for (a week if you choose none) | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` `web:canvas/PlainPickers#DurationPicker` |
| Reminders after | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` `web:canvas/PlainPickers#DurationPicker` |
| If nobody answers in time: Fail the step | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` |
| If nobody answers in time: Carry on without the answers | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | To do | `web:canvas/FormEditor#FormStepEditor` |

## Answer what you are asked

Forms waiting for you, and answering with your location, a photo, a code or a signature.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what waits for you to fill in | Screen | To fill in | Today, Needs you | The message that asks | `building/to-fill-in.md` | To do | `route:/forms/requests` `phone:chat/today_tab#TodayTab` `api/forms_chat.go` |
| Answer a request | Action | To fill in, a request | Today, Needs you, To fill in | Reply to the message | `building/to-fill-in.md` | To do | `route:/forms/requests/:id` `web:forms/FormView#FormField` `phone:chat/form_request#FormRequestScreen` `api:POST /v1/form-requests/{id}/answers` `api/forms_chat.go` |
| Answer with your location | Action | To fill in, a request | To fill in, Use my location | Send your location | `building/to-fill-in.md` | To do | `web:forms/DeviceField#DeviceField` `phone:chat/form_request#FormRequestScreen` `api/forms_chat.go` |
| Answer with a photo | Action | To fill in, a request | To fill in, Take a photo | Send a photo | `building/to-fill-in.md` | To do | `web:forms/DeviceField#DeviceField` `phone:chat/form_request#FormRequestScreen` `api/forms_chat.go` |
| Answer with a code | Action | To fill in, a request (typed) | To fill in, Scan the code | Send the code | `building/to-fill-in.md` | To do | `web:forms/DeviceField#DeviceField` `phone:chat/form_request#FormRequestScreen` `api/forms_chat_code.go` |
| Answer with your signature | Action | To fill in, a request | To fill in, Sign on the screen | No | `building/to-fill-in.md` | To do | `web:forms/DeviceField#DeviceField` `phone:chat/form_request#FormRequestScreen` |
| Say you cannot answer (Can’t) | Action | To fill in, a request | To fill in, a request | No | `building/to-fill-in.md` | To do | `web:forms/DeviceField#DeviceField` `phone:chat/form_request#FormRequestScreen` |
| Answer while offline (kept on the phone and sent later) | Action | No | To fill in, a request | No | `building/to-fill-in.md` | To do | `phone:chat/form_request#FormRequestScreen` |
| Fill in a form for members of your business | Action | The form's page in Taskiem | No | No | `building/to-fill-in.md` | To do | `route:/forms/:id` `web:forms/FormView#FormField` `api:POST /v1/forms/{id}/submissions` |
| A question waits for you: in the bell | Message | The bell | No | No | `building/to-fill-in.md` | To do | `bell:api/forms_chat#FormAsk` `bell:engine/alerts/people#setupNotice` `engine/forms/delivery.go` |
| A question waits for you: in your chat app | Message | No | No | WhatsApp or Telegram message to the people asked | `building/to-fill-in.md` | To do | `api/forms_chat.go` |
| A question closes when its time ends (Open until) | Limit | To fill in, a request | To fill in, a request | No | `building/to-fill-in.md` | To do | `route:/forms/requests/:id` `phone:chat/form_request#FormRequestScreen` |
| A signature cannot be given in WhatsApp or Telegram | Limit | No | No | In the message that asks | `building/to-fill-in.md` | To do | `api/forms_chat.go` |

## Keep lists in tables

Making a table, changing its columns, and deleting it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See your tables | Screen | Tables | Taskiem chat, Tables | Type "tables" | `building/tables.md` | To do | `route:/tables` `phone:chat/table_tool#TablesPage` `chat:lists.all` `api/whatsapp_tables.go` |
| New table | Action | Tables, New table | No | Type "new table" | `building/tables.md` | To do | `route:/tables/new` `web:pages/NewTable#NewTable` `api:POST /v1/tables` `chat:lists.new` `api/chat_tables_make.go` |
| Name, Title and Description | Setting | Tables, New table | No | Reply with what the list is called | `building/tables.md` | To do | `web:pages/NewTable#NewTable` `api:POST /v1/tables` `api/chat_tables_make.go` |
| Start a new table from a ready set of columns, or Blank (Start from) | Setting | Tables, New table | No | No | `building/tables.md` | To do | `web:pages/NewTable#NewTable` |
| Change a table's title | Action | No | No | Type "rename", the table, "to" and the new title | `building/tables.md` | To do | `api:PATCH /v1/tables/{id}` `api/chat_tables_make.go` |
| Choose the columns of a new table | Action | Tables, New table | No | Reply with what you write down for each one | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` `api/chat_tables_make.go` |
| Column type: text | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: whole number | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: number with decimals | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: yes or no | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: date | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: date and time | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: phone | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: email | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: structured data | Setting | Tables, New table | No | No | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| A column that must be filled in | Setting | Tables, New table | No | No | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` |
| A column that holds personal data | Setting | Tables, New table | No | No | `building/tables.md` | To do | `web:pages/NewTable#ColumnLines` |
| Add a column to a table you have | Action | Tables, a table | No | Type "add column", its name, "to" and the table | `building/tables.md` | To do | `route:/tables/:id` `web:pages/Tables#AddColumn` `api:POST /v1/tables/{id}/columns` `api/chat_tables_make.go` |
| Drop a column (type its name to confirm) | Action | Tables, a table | No | No | `building/tables.md` | To do | `web:pages/Tables#ConfirmDelete` `api:DELETE /v1/tables/{id}/columns/{name}` |
| Delete a table (type its name to confirm) | Action | Tables, a table | Tables, a table, Delete table | No | `building/tables.md` | To do | `web:pages/Tables#ConfirmDelete` `api:DELETE /v1/tables/{id}` `phone:chat/table_tool#_DeleteTable` |
| Make a table from a file | Action | Tables, Make a table from a file | No | Send a CSV or Excel file, then New table | `building/tables.md` | To do | `web:pages/Tables#TableFromFile` `api/chat_tables_files.go` |
| Make a table from a Google Sheet | Action | No | No | Type "copy my sheet" and its link | `building/tables.md` | To do | `api/chat_tables_files.go` |
| Use my own Xenibase project | Action | Tables | No | No | `building/tables.md` | To do | `web:pages/Tables#ProjectSettings` `api:PUT /v1/tables/project` |
| See a table that Taskiem keeps (it cannot be changed) | Screen | Tables, a table | Tables, a table, Kept by Taskiem | No | `building/tables.md` | To do | `route:/tables/:id` `phone:chat/table_tool#TablePage` |
| How many tables your plan allows (20 where the plan sets none) | Limit | Tables, when you make one more | No | When you make one more | `building/tables.md` | To do | `api:POST /v1/tables` `engine/runtime/limits.go` |
| How many columns a table may have on your plan (50 where the plan sets none) | Limit | Tables, a table | No | When you add one more | `building/tables.md` | To do | `api:POST /v1/tables/{id}/columns` `engine/runtime/limits.go` |
| A table's title is at most 120 characters, its description 2,000 | Limit | Tables, New table | No | No | `building/tables.md` | To do | `api:POST /v1/tables` `api/datatables.go` |
| A table's or column's name is at most 63 small letters, numbers and underscores | Limit | Tables, New table | No | No | `building/tables.md` | To do | `web:pages/NewTable#NewTable` `engine/datatables/datatables.go` |

## Work with a table's rows

Adding, finding, changing and removing rows, and bringing them in from a file.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See a table's rows | Screen | Tables, a table | Tables, a table | Type "find" and the table's name | `building/table-rows.md` | To do | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#TablePage` `phone:chat/table_tool#TableRows` `api:POST /v1/tables/{id}/rows/query` |
| See a table inside the chat | Screen | Taskiem chat, Tables | Taskiem chat, Tables | No | `building/table-rows.md` | To do | `web:pages/TableViewer#TableViewer` `phone:chat/table_tool#TableTool` `phone:chat/table_tool#TableRows` |
| Search rows | Action | Tables, a table | Tables, a table, Search | Type "find customers Ada" | `building/table-rows.md` | To do | `route:/tables/:id` `web:pages/Tables#Rows` `web:pages/TableViewer#TableViewer` `phone:chat/table_tool#TableRows` `chat:lists.find` `api/whatsapp_tables.go` |
| Search in one column, or in everything | Setting | Taskiem chat, Tables | Tables, a table, Search in | No | `building/table-rows.md` | To do | `web:pages/TableViewer#TableViewer` `phone:chat/table_tool#TableRows` |
| Sort rows | Setting | Taskiem chat, Tables | Tables, a table, Sort | No | `building/table-rows.md` | To do | `web:pages/TableViewer#TableViewer` `phone:chat/table_tool#TableRows` |
| Add a row | Action | Tables, a table | Tables, a table, Add a row | Type "add to customers" | `building/table-rows.md` | To do | `web:pages/Tables#RowForm` `phone:chat/table_tool#_RowSheet` `phone:chat/table_tool#RowForm` `api:POST /v1/tables/{id}/rows` `chat:lists.add` `api/whatsapp_tables.go` |
| Change a row | Action | Tables, a table | Tables, a table, a row, Save | Type "find" and the row, then "change 1" | `building/table-rows.md` | To do | `web:pages/Tables#RowForm` `phone:chat/table_tool#_RowSheet` `phone:chat/table_tool#RowForm` `api:PATCH /v1/tables/{id}/rows/{row}` `api/chat_tables_rows.go` |
| Remove a row | Action | Tables, a table | Tables, a table, a row, Remove this row | Type "find" and the row, then "delete 1" | `building/table-rows.md` | To do | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#_RowSheet` `api:DELETE /v1/tables/{id}/rows/{row}` `api/chat_tables_rows.go` |
| See more rows | Action | Tables, a table | Tables, a table, Next | Type "more" | `building/table-rows.md` | To do | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#TableRows` `api/chat_tables_rows.go` |
| Ask a question about your tables | Action | No | No | Type "how many customers" or "who owes more than 10k?" | `building/table-rows.md` | To do | `api/chat_tables_ask.go` |
| Export CSV | Action | Tables, a table | Tables, a table, More, Export CSV | No | `building/table-rows.md` | To do | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#TablePage` |
| Import CSV | Action | Tables, a table | Tables, a table, More, Import CSV | Send the file, then Add to table | `building/table-rows.md` | To do | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#_ImportForm` `api:POST /v1/tables/{id}/import` `api/chat_tables_files.go` |
| Match the file's columns to the table's, or leave one out | Setting | Tables, a table, Import CSV | Tables, a table, Import CSV | Reply with the column's number | `building/table-rows.md` | To do | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#_ImportForm` `api/chat_tables_files.go` |
| A file brings in at most 5,000 rows | Limit | Tables, a table, Import CSV | Tables, a table, Import CSV | When you send the file | `building/table-rows.md` | To do | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#_ImportForm` `api:POST /v1/tables/{id}/import` |
| A file to import is at most 16 MB | Limit | Tables, a table, Import CSV | Tables, a table, Import CSV | No | `building/table-rows.md` | To do | `api:POST /v1/tables/{id}/import` `api/datatables_rows.go` |
| Show a table as a page | Action | Tables, a table, Show as a page | No | No | `building/make-a-page.md` | To do | `route:/tables/:id` |
| Use a table in a workflow | Action | Tables, a table, Use in a workflow | No | No | `building/table-rows.md` | To do | `route:/tables/:id` |

## Use your business's own pages

Opening the pages a business made, filtering them, and doing things from their rows.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See your business's pages | Screen | Pages | Taskiem chat, Pages; or Today, Your pages | Type "open pages" | `building/your-pages.md` | To do | `route:/pages` `phone:chat/pages_page#PagesPage` `phone:chat/today_tab#TodayTab` |
| Open a page | Screen | Pages, a page | Pages, a page | Type the page's name | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api/pages_chat.go` |
| Open a page over the chat | Screen | Taskiem chat, type "/" and the page's name | Taskiem chat, type "/" and the page's name | Type "/" and the page's name | `building/your-pages.md` | To do | `web:pages/Pages#PageSheet` `phone:chat/pages_page#PageScreen` `api/pages_chat.go` |
| Open a pinned page | Screen | The menu, Your pages | Today, Your pages | No | `building/your-pages.md` | To do | `route:/pages/:name` `phone:chat/pages_page#PagesPage` `phone:chat/today_tab#TodayTab` |
| Open a page from a tab in Money, Orders, Stock or another part | Screen | The part's own tabs | Money, Orders and Linked businesses | No | `building/your-pages.md` | To do | `web/src/pages/AreaPageTabs.tsx` `mobile/lib/chat/pages_page.dart` |
| Search the rows on a page | Action | Pages, a page | Pages, a page, the filters at the top | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Filters` |
| Show by a choice, by dates, or only Mine | Setting | Pages, a page | Pages, a page, the filters at the top | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Filters` |
| Refresh what a tool worked out | Action | Pages, a page | Pages, a page | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api:POST /v1/pages/{name}/refresh` |
| Put the rows in order by a column | Action | Pages, a page | Pages, a page, Order | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Rows` |
| Show more rows | Action | Pages, a page | Pages, a page, Show more | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Rows` |
| Open a row | Action | Pages, a page | Pages, a page, a row | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Rows` |
| Press a button that opens a tool filled in | Action | Pages, a page | Pages, a page | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api:POST /v1/pages/{name}/act` |
| Press a button that tells a run something, after a Yes | Action | Pages, a page | Pages, a page | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api:POST /v1/pages/{name}/act` |
| Press a button that opens a run's approval | Action | Pages, a page | Pages, a page | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api:POST /v1/pages/{name}/act` |
| Move a card to another column of a board | Action | Pages, a page | Pages, a page, Move to | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api:POST /v1/pages/{name}/act` |
| Tick a yes or no in its row | Action | Pages, a page | Pages, a page | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Rows` `api:PATCH /v1/tables/{id}/rows/{row}` |
| See where a run is, and who it waits for | Screen | Pages, a page | Pages, a page | No | `building/your-pages.md` | To do | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` |
| A figure's alert in the chat while it is above nought | Message | Taskiem chat, Needs you | Taskiem chat, Needs you | No | `building/your-pages.md` | To do | `api/pages_alerts.go` `web:pages/PageEditor#PartForm` |
| At most five alerts from pages show in the chat | Limit | Taskiem chat, Needs you | Taskiem chat, Needs you | No | `building/your-pages.md` | To do | `api/pages_alerts.go` |
| A search on a page is at most 100 characters | Limit | Pages, a page | Pages, a page | No | `building/your-pages.md` | To do | `web:pages/Pages#Filters` `engine/pages/render.go` |

## Make a page

Starting a page from a table, a starter, your own words or a file.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| New page | Action | Pages, New page | No | No | `building/make-a-page.md` | To do | `web:pages/Pages#NewPage` `api:POST /v1/pages` |
| What should it show? | Setting | Pages, New page | No | No | `building/make-a-page.md` | To do | `web:pages/Pages#NewPage` |
| Its name | Setting | Pages, New page | No | No | `building/make-a-page.md` | To do | `web:pages/Pages#NewPage` |
| Start from a starter | Action | Pages, From a starter | Pages, From a starter, Page starters | No | `building/make-a-page.md` | To do | `web:pages/PageStarters#StartersModal` `phone:chat/page_starters#PageStartersPage` `phone:chat/page_starters#_AddSheet` |
| See what a starter brings (its tables and tools) | Screen | Pages, From a starter | Page starters, a starter's sheet | No | `building/make-a-page.md` | To do | `web:pages/PageStarters#StartersModal` `phone:chat/page_starters#_AddSheet` |
| Describe it, and have the page drafted | Action | Pages, Describe it | No | No | `building/make-a-page.md` | To do | `web:pages/PageStarters#DescribePageModal` `api:POST /v1/page-builds` |
| Make it, once you like the draft | Action | Pages, Describe it | No | No | `building/make-a-page.md` | To do | `web:pages/PageStarters#DescribePageModal` `api:POST /v1/page-builds/{id}/make` |
| Make from a file | Action | Pages, Make from a file | No | No | `building/make-a-page.md` | To do | `web:pages/Pages#FromFile` `api:POST /v1/pages/import` |
| What you describe is at most 4,000 characters | Limit | Pages, Describe it | No | No | `building/make-a-page.md` | To do | `web:pages/PageStarters#DescribePageModal` `api:POST /v1/page-builds` |
| A page's name is at most 60 characters | Limit | Pages, New page | No | No | `building/make-a-page.md` | To do | `web:pages/Pages#NewPage` |
| How many pages your plan allows (10 where the plan sets none) | Limit | Pages, when you make one more | Page starters, when you add one more | No | `building/make-a-page.md` | To do | `api:POST /v1/pages` `engine/runtime/limits.go` |

## Change a page

The page editor: who may open it, its filters, publishing and earlier versions.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Name | Setting | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| A line about it | Setting | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| The line about a page is at most 200 characters | Limit | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| Who may open it | Setting | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `web:pages/PageEditor#WhoMayOpen` |
| Add another role that may open it | Action | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `web:pages/PageEditor#WhoMayOpen` |
| Pin to the menu | Setting | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:PUT /v1/pages/{name}/pin` |
| At most five pages are pinned | Limit | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:PUT /v1/pages/{name}/pin` |
| Also a tab under (Online shop, Orders, Stock, Money, Linked businesses or Schools) | Setting | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `web/src/pages/PageEditorParts.tsx` |
| Save draft | Action | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:PUT /v1/pages/{name}/draft` |
| See what must be put right first | Action | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:POST /v1/pages/validate` |
| Publish a page | Action | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:POST /v1/pages/{name}/publish` |
| See how it looks on a phone | Screen | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| Add a filter: a search | Action | The page editor, Filters at the top | No | No | `building/change-a-page.md` | To do | `web:pages/PageEditor#FiltersForm` |
| Add a filter: a choice, and the choices it offers | Action | The page editor, Filters at the top | No | No | `building/change-a-page.md` | To do | `web:pages/PageEditor#FiltersForm` `web:pages/PageEditor#ColumnPick` |
| Add a filter: dates | Action | The page editor, Filters at the top | No | No | `building/change-a-page.md` | To do | `web:pages/PageEditor#FiltersForm` `web:pages/PageEditor#ColumnPick` |
| Add a filter: Mine (a person's own rows) | Action | The page editor, Filters at the top | No | No | `building/change-a-page.md` | To do | `web:pages/PageEditor#FiltersForm` `web:pages/PageEditor#ColumnPick` |
| A page has at most four filters, and a choice at most 20 choices | Limit | The page editor, Filters at the top | No | No | `building/change-a-page.md` | To do | `web:pages/PageEditor#FiltersForm` |
| See earlier versions, who published them and what changed | Screen | The page editor, Earlier versions | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| Bring back an earlier version | Action | The page editor, Earlier versions | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:POST /v1/pages/{name}/versions/{version}/bring-back` |
| Save as a file | Action | The page editor | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| Delete the page | Action | The page editor | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:DELETE /v1/pages/{name}` |
| See how many runs a page will use, and when that is more than your plan allows | Screen | Pages, a page, Change | No | No | `building/change-a-page.md` | To do | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |

## The parts of a page

Every part a page can show, and the choices of each.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a part | Action | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` |
| Part: A count | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A total | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A list | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A table | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A heading | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A figure a tool works out | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A list a tool works out | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: Buttons | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: Where a run is | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web:pages/PageEditorParts#StatusForm` `web/src/lib/pages.ts` |
| Part: A board | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web:pages/PageEditorG4#BoardForm` `web/src/lib/pages.ts` |
| Part: A chart | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web:pages/PageEditorG4#ChartForm` `web/src/lib/pages.ts` |
| Part: A chart a tool works out | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web:pages/PageEditorG4#ChartForm` `web/src/lib/pages.ts` |
| Part: A board a tool works out | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web:pages/PageEditorG4#BoardForm` `web/src/lib/pages.ts` |
| Part: A list of saved things | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#AddPart` `web:pages/PageEditorG5#SavedSourceForm` `web/src/lib/pages.ts` |
| Move a part up or down | Action | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PageEditor` |
| Remove a part | Action | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PageEditor` |
| From which table, or Taskiem's orders or invoices | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` `web:pages/PageEditor#AddPart` |
| Title, or Label | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| Shows: how many rows, or a column added up | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| It is money (shown in naira) | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` `web:pages/PageEditorG4#ChartForm` |
| Only this period, beside the one before (day, week or month) | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| Colour: Plain, Green, Amber or Red | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| The page's main figure, drawn large | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| An alert while it is above nought | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| Only rows where | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#Conditions` |
| Each row's title, the line under it and its state | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` `web:pages/PageEditor#ColumnPick` |
| In groups by | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` `web:pages/PageEditor#ColumnPick` |
| In order of | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` `web:pages/PageEditor#ColumnPick` |
| When there are none, say | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| Opening a row shows | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| Columns it shows | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| A yes or no column that can be ticked here | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| Where each row's run is | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` `web/src/pages/PageEditorParts.tsx` |
| Words of a heading, and a line under it | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| Worked out by which tool, and which of its answers | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` `web/src/pages/PageEditorParts.tsx` |
| The values a tool is given | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorParts#ValuePick` |
| A board's columns: the value its cards hold, and its heading | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorG4#BoardForm` |
| Moving a card opens which tool, and what its button says | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorG4#BoardForm` `web:pages/PageEditorG4#MoveValue` |
| A chart drawn as bars or a line | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorG4#ChartForm` `web:pages/PageEditorG4#Pick` |
| A chart for each day, week or month, or a bar for each kind | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorG4#ChartForm` |
| How many days, weeks or months a chart goes back | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorG4#ChartForm` |
| Which saved things | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorG5#SavedSourceForm` |
| In the order a date comes | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorG5#SavedSourceForm` |
| Only those due within (days) | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorG5#SavedSourceForm` |
| A page has at most 12 parts | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PageEditor` |
| A table shows at most six columns | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| A part takes at most five conditions | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#Conditions` |
| A row opens to at most 12 lines | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditor#PartForm` |
| A board has two to six columns | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorG4#BoardForm` |
| A chart shows 2 to 12 days, weeks or months | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorG4#ChartForm` |
| Saved things due within at most 366 days | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `web:pages/PageEditorG5#SavedSourceForm` |
| A page shows at most three parts worked out by tools | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | To do | `engine/pages/pages.go` |

## Buttons on a page

What a button on a page or on each row can do.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a button | Action | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` |
| It says (the button's words) | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` |
| Pressing it: opens a tool's form, filled in | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` |
| Pressing it: tells a run something, after a Yes | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` |
| Pressing it: opens a run's approval | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` |
| Which tool | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` `web:pages/PageEditorParts#Pick` |
| Each value of the tool: asked when pressed, from the row, from a filter, or these words | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ValuePick` |
| Once: the first person to use it takes it | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` |
| Which workflow, and what to tell it | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` `web:pages/PageEditorParts#Pick` |
| Which run: the one waiting for this row, or the one whose number is in a column | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` |
| At which approval | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` |
| Show a button only when | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#WhenForm` |
| At most three buttons for the page, and two on each row | Limit | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` `web/src/pages/PageEditorParts.tsx` |
| A button's words are at most 30 characters | Limit | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#ActionForm` |
| A button is shown only when at most three conditions hold | Limit | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | To do | `web:pages/PageEditorParts#WhenForm` |
