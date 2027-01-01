# Building: everything in it

Workflows and their builder, what starts them and every step they can take, runs, approvals, alerts, connections, forms, tables, the business's own pages, templates, policies, Git, secrets, USSD and reports.

## Workflows

The list of the jobs Taskiem does for a business, and how to find, start and name one.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See your workflows, and how the last 14 days of runs went | Screen | Build, Workflows | Today, Running for you, or Working for you when there are no order counts (opens the web) | Type "open workflows" | `building/workflows.md` | Written | `route:/workflows` `web:pages/Workflows#Workflows` `phone:chat/today_tab#TodayTab` `api/chat_office_find.go` |
| Search workflows by name | Action | Workflows | No | No | `building/workflows.md` | Written | `route:/workflows` `web:pages/Workflows#Workflows` |
| Show published workflows only, or drafts only | Action | Workflows | No | No | `building/workflows.md` | Written | `route:/workflows` `web:pages/Workflows#Workflows` |
| See whether a workflow is running, stopped or still a draft | Action | Workflows | Today, Running for you (running ones only) | Type "status" for what ran | `building/workflows.md` | Written | `route:/workflows` `web:pages/Workflows#Workflows` `phone:chat/today_tab#TodayTab` `chat:auto.status` |
| Describe a job and have it drafted | Action | Workflows, Describe a job | No | Type "build every Friday text my customers who owe me" | `building/workflows.md` | Written | `route:/workflows` `web:pages/Workflows#Workflows` `web:pages/AIBuild#AIBuilder` `chat:auto.build` `api/whatsapp_build.go` |
| Start a new workflow | Action | Workflows, New workflow | No | Type "build" and what it should do | `building/workflows.md` | Written | `route:/workflows/new` `web:pages/NewWorkflow#NewWorkflow` `api:POST /v1/workflows` `chat:auto.build` |
| Its name | Setting | New workflow; or the workflow's Settings tab, which does not change the name in the list | No | No | `building/workflows.md` | Written | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `api:POST /v1/workflows` |
| A workflow's name is at most 120 characters when you make it | Limit | New workflow | No | No | `building/workflows.md` | Written | `web:pages/NewWorkflow#NewWorkflow` |
| How many workflows your plan allows | Limit | Workflows, when you make one more | No | When a draft is saved | `building/workflows.md` | Written | `api:POST /v1/workflows` `engine/runtime/limits.go` |
| Stop a workflow | Action | No (in Chat) | In the chat with Taskiem | Type "stop" and its name | `building/workflows.md` | Written | `api/chat_office_do.go` `api/remote.go` |
| Start a stopped workflow again | Action | The workflow, Publish | In the chat with Taskiem | Type "publish" and its name | `building/workflows.md` | Written | `api/workflows.go` |
| A short menu of what workflows do in chat | Action | Chat | In the chat with Taskiem | Type "workflows" | `building/workflows.md` | Written | `chat:auto.status` `chat:auto.run` `chat:auto.build` |
| Who may see, make and change workflows, and start them (the Builder role) | Screen | Members & keys, a person's roles | No | No | `building/roles-for-building.md` | Written | `role:builder` `engine/access/access.go` |
| Who may start, cancel and settle runs (the Operator role) | Screen | Members & keys, a person's roles | No | No | `building/roles-for-building.md` | Written | `role:operator` `engine/access/access.go` |
| Who may decide approvals (the Approver role) | Screen | Members & keys, a person's roles | No | No | `building/roles-for-building.md` | Written | `role:approver` `engine/access/access.go` |
| What each role may do with workflows, runs, tables and approvals | Screen | Members & keys, a person's roles | No | No | `building/roles-for-building.md` | Written | `engine/access/access.go` |
| An admin cannot give the Approver role | Limit | Members & keys | No | No | `building/roles-for-building.md` | Written | `engine/access/access.go` |

## What starts a workflow

Each way a workflow can begin, and where to choose it.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Start on a schedule | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say when in "build …" | `building/what-starts-a-workflow.md` | Written | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` `web:canvas/PlainPickers#SchedulePicker` |
| Start when a payment comes in | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say it in "build …" | `building/what-starts-a-workflow.md` | Written | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` |
| Start when an order comes in | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say it in "build …" | `building/what-starts-a-workflow.md` | Written | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` |
| Start when someone fills in a form | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say it in "build …" | `building/what-starts-a-workflow.md` | Written | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` `web:canvas/FormEditor#FormTriggerEditor` |
| Start when an email comes in | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say it in "build …" | `building/what-starts-a-workflow.md` | Written | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` `web:canvas/EmailTrigger#EmailTriggerSettings` |
| Start when you start it | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | Say it in "build …" | `building/what-starts-a-workflow.md` | Written | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` |
| Start when another app tells it | Setting | New workflow, When should it run?; or the workflow's Settings tab, When it runs | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/NewWorkflow#NewWorkflow` `web:pages/Editor#SettingsTab` `web/src/builder/triggers.ts` `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Start when an invoice is paid | Setting | The workflow's Settings tab, When it runs | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` `web/src/pages/Editor.tsx` |
| Start when a linked customer sends an order | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when a linked supplier delivers your order | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when a linked supplier sends a bill | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when a bill from a linked supplier is paid | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when a linked business writes to you | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when a business links with you | Setting | The workflow's Settings tab, A linked business does something | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` `web/src/lib/home.ts` |
| Start when something happens in a service | Setting | The workflow's Settings tab, When it runs | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` `web/src/pages/Editor.tsx` |
| Start on both: an older payment workflow also hears transfers to your account number | Action | The workflow's Settings tab, When it runs | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` `web/src/builder/sources.ts` |
| Only these events (when a service starts it) | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` `web/src/pages/Editor.tsx` |
| See what starts each workflow | Screen | Workflows, Starts | Today, Running for you (the first one only) | No | `building/what-starts-a-workflow.md` | Written | `web/src/lib/home.ts` `phone:chat/today_tab#TodayTab` |
| What each start tells the steps (What started it, What was filled in) | Screen | A step's window, What came in, after Test workflow | No | No | `building/what-starts-a-workflow.md` | Written | `web/src/builder/sources.ts` `engine/ai/builder/dryrun.go` |
| An order form starts one workflow: Replace it with this one, Make a new action for this workflow, Keep it | Action | The workflow, Publish | No | No | `building/what-starts-a-workflow.md` | Written | `web:pages/Editor#Editor` `engine/ingest/triggers.go` |
| Start each time money is counted towards an invoice | Setting | Only from a template, or the Code tab with Advanced on | No | No | `building/what-starts-a-workflow.md` | Written | `web/src/lib/home.ts` `engine/invoicing/trigger_payment.go` |
| Start when someone dials your USSD code | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | Written | `web:pages/Editor#CodeTab` `web/src/lib/home.ts` `engine/ussd/menu.go` |
| Connect an aggregator (Africa's Talking) | Action | Secrets & settings, USSD channels | No | No | `building/ussd.md` | Written | `web:pages/USSDChannels#NewChannel` `api:PUT /v1/ussd/channels/{provider}` `api/ussd_admin.go` |
| Channel environment | Setting | Secrets & settings, USSD channels | No | No | `building/ussd.md` | Written | `web:pages/USSDChannels#NewChannel` `api:PUT /v1/ussd/channels/{provider}` `web:pages/USSDChannels#ChannelRow` |
| Allowed addresses | Setting | Secrets & settings, USSD channels | No | No | `building/ussd.md` | Written | `web:pages/USSDChannels#NewChannel` `api:PUT /v1/ussd/channels/{provider}` `web:pages/USSDChannels#ChannelRow` |
| At most 32 allowed addresses | Limit | Secrets & settings, USSD channels | No | No | `building/ussd.md` | Written | `web:pages/USSDChannels#NewChannel` `api:PUT /v1/ussd/channels/{provider}` `api/ussd_admin.go` |
| Copy the callback URL (shown once) | Action | Secrets & settings, USSD channels | No | No | `building/ussd.md` | Written | `web:pages/USSDChannels#NewChannel` `api:PUT /v1/ussd/channels/{provider}` |
| Rotate token (the old URL stops working at once) | Action | Secrets & settings, USSD channels | No | No | `building/ussd.md` | Written | `web:pages/USSDChannels#ChannelRow` `api:PUT /v1/ussd/channels/{provider}` |
| Turned off (callbacks get 404) | Setting | Secrets & settings, USSD channels | No | No | `building/ussd.md` | Written | `web:pages/USSDChannels#ChannelRow` `api:PUT /v1/ussd/channels/{provider}` |
| Disconnect a USSD channel | Action | Secrets & settings, USSD channels | No | No | `building/ussd.md` | Written | `web:pages/USSDChannels#ChannelRow` `api:DELETE /v1/ussd/channels/{provider}` |
| See which workflow answers each service code | Screen | Secrets & settings, USSD channels | No | No | `building/ussd.md` | Written | `web/src/pages/USSDChannels.tsx` |
| The service code a menu answers | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | Written | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| A menu screen: words and numbered choices | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | Written | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| A question screen: what is typed is checked and kept | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | Written | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| A confirm screen: 1 for Yes, 2 for Cancel | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | Written | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| An end screen: last words, and nothing is started | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | Written | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| Show a choice only when | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | Written | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` |
| Tell the caller how it ended, by SMS | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | Written | `web:pages/Editor#CodeTab` `engine/ussd/menu.go` `api/ussd_notify.go` |
| The caller's first screen | Screen | No | The phone's dialler, the service code | No | `building/ussd.md` | Written | `engine/ussd/walk.go` `api/ussd.go` |
| The caller goes back a screen (0) or to the start (00) | Action | No | The phone's dialler, the service code | No | `building/ussd.md` | Written | `engine/ussd/walk.go` |
| The caller picks a language (0. Language on the first screen) | Action | No | The phone's dialler, the service code | No | `building/ussd.md` | Written | `api/ussd_lang.go` |
| The caller confirms, and gets a reference | Action | No | The phone's dialler, the service code | No | `building/ussd.md` | Written | `engine/ussd/walk.go` `api/ussd.go` |
| The caller hears by SMS that it is complete, or could not be completed | Message | No | An SMS to the caller | No | `building/ussd.md` | Written | `api/ussd_notify.go` |
| A screen holds at most 182 characters (use 160 in Nigeria) | Limit | The workflow's problems list | No | No | `building/ussd.md` | Written | `engine/ussd/menu.go` `docs/ussd.md` |
| A menu has at most 50 screens, and 9 choices on a screen | Limit | The workflow's problems list | No | No | `building/ussd.md` | Written | `engine/ussd/menu.go` |
| A caller's session lasts at most 4 minutes | Limit | No | The phone's dialler, the service code | No | `building/ussd.md` | Written | `api/ussd.go` |
| One number can dial and confirm only so many times in a short while (the page gives no numbers) | Limit | No | The phone's dialler, the service code | No | `building/ussd.md` | Written | `api/ussd.go` |
| One workflow for each service code in an environment | Limit | The workflow, when you publish | No | No | `building/ussd.md` | Written | `docs/ussd.md` `api/ussd.go` |
| USSD channels: a notice shows the callback URL, "I have copied it" | Message | Secrets & settings, USSD channels | No | No | `building/ussd.md` | Written | `web/src/pages/USSDChannels.tsx` |
| The words Taskiem adds to a caller's screens (thank you, cancelled, invalid choice) | Message | No | The phone's dialler, the service code | No | `building/ussd.md` | Written | `engine/ussd/menu.go` `engine/ussd/walk.go` |
| What a caller sees when it goes wrong (busy, expired, ended, too many, not taken, not available) | Message | No | The phone's dialler, the service code | No | `building/ussd.md` | Written | `api/ussd.go` `engine/lang/messages/en.json` |
| A caller's private answers show with only the last four characters | Screen | No | The phone's dialler, the service code | No | `building/ussd.md` | Written | `engine/ussd/walk.go` |
| The menu's problems: too long, cannot be reached, plain letters only, no confirm screen, inputs that do not match | Message | The workflow's problems list | No | No | `building/ussd.md` | Written | `engine/ussd/menu.go` |
| A caller did not get their SMS (told to owners, at most once a day for each menu) | Message | The bell | Notifications | Owners, where their notifications go | `building/ussd.md` | Written | `api/ussd_notify.go` |
| The menu tells callers an SMS is coming, but the service is not connected | Message | The workflow's page, before publishing | No | No | `building/ussd.md` | Written | `api/readiness.go` `engine/lang/messages/en.json` |
| Which connection sends the SMS, when there are more than one | Setting | The workflow's Code or JSON tab, with Advanced on | No | No | `building/ussd.md` | Written | `engine/ussd/menu.go` `api/ussd_notify.go` |
| Start from a template instead | Action | New workflow, From a template; Workflows, Start from a template | No | No | `building/templates.md` | Written | `web:pages/NewWorkflow#NewWorkflow` `route:/templates` |
| See ready-made workflows by kind | Screen | Templates | Taskiem chat, Add a tool (chat tools only) | No | `building/templates.md` | Written | `route:/templates` `web:pages/Templates#TemplateDetail` `phone:chat/recipes#RecipesPage` |
| What should it do? (search templates) | Action | Templates | No | Type "build" and what it should do | `building/templates.md` | Written | `route:/templates` `web:pages/Templates#TemplateDetail` |
| Show only Tools for the chat | Action | Templates | Taskiem chat, Add a tool | No | `building/templates.md` | Written | `route:/templates` `web:pages/Templates#TemplateDetail` `phone:chat/recipes#RecipesPage` |
| See a template's steps, and what it will set up | Screen | Templates | Ready-made tools, a tool's sheet (what it does, not its steps) | No | `building/templates.md` | Written | `route:/templates` `web:pages/Templates#TemplateDetail` `phone:chat/recipes#_InstallSheet` |
| The template's own questions (each setting it asks for) | Setting | A template, Details; or Set it up step by step | Ready-made tools, a tool's sheet | "build" asks them one by one | `building/templates.md` | Written | `web:pages/Templates#ParamField` `phone:chat/recipes#_InstallSheet` |
| Workflow name | Setting | A template | No | No | `building/templates.md` | Written | `route:/templates` `web:pages/Templates#TemplateDetail` |
| Create draft from a template | Action | A template | Ready-made tools, Add it as a draft | Type "build", then "yes" | `building/templates.md` | Written | `route:/templates` `web:pages/Templates#TemplateDetail` `api:POST /v1/templates/{id}/instantiate` `phone:chat/recipes#_InstallSheet` |
| The name of a workflow made from a template is at most 200 characters | Limit | A template | No | No | `building/templates.md` | Written | `route:/templates` `web:pages/Templates#TemplateDetail` |
| Take the update of a template a workflow uses as a step | Action | The workflow's Settings tab | No | No | `building/templates.md` | Written | `web:pages/Editor#SettingsTab` |
| Set it up again when its template was replaced | Action | The workflow's Settings tab, Set it up | No | No | `building/templates.md` | Written | `web:pages/Editor#SettingsTab` |
| Set a template up with the guide: details, connect, publish, run once | Action | A template, Set it up step by step | No | No | `building/templates.md` | Written | `web/src/pages/Start.tsx` |
| Which templates a business is offered: the parts it has on, and Google Sheets | Limit | Templates | Ready-made tools | "build" | `building/templates.md` | Written | `api/templates.go` `api/areas.go` |
| The tables a template makes when it is used | Screen | A template | No | Said when it is saved | `building/templates.md` | Written | `web:pages/Templates#TemplateDetail` `api/templates.go` |
| A template taken down for now | Limit | Templates | Ready-made tools | "build" | `building/templates.md` | Written | `api/ops_workflow_templates.go` |
| Pick a table | Setting | A template's questions; and a Use a ready workflow step, Settings | No | No | `building/templates.md` | Written | `web:forms/Pickers#TablePicker` |
| Pick a column | Setting | A template's questions | No | No | `building/templates.md` | Written | `web:forms/Pickers#ColumnPicker` |
| Pick a spreadsheet by its link, Check it | Setting | A template's questions | No | No | `building/templates.md` | Written | `web:forms/SheetChooser#SheetChooser` `api:POST /v1/sheets/resolve` |
| Pick a tab of the spreadsheet | Setting | A template's questions | No | No | `building/templates.md` | Written | `web:forms/Pickers#TabPicker` |
| Pick a WhatsApp message template | Setting | A template's questions | No | No | `building/templates.md` | Written | `web:forms/Pickers#WhatsAppTemplatePicker` |
| Pick the language of a WhatsApp template | Setting | A template's questions | No | No | `building/templates.md` | Written | `web:forms/Pickers#LanguagePicker` |
| Pick a Slack channel | Setting | A template's questions | No | No | `building/templates.md` | Written | `web:forms/Pickers#SlackChannelPicker` |
| Pick from the service's own list | Setting | A template's questions | No | No | `building/templates.md` | Written | `web:forms/Pickers#ChoicePicker` |
| Describe it instead | Action | New workflow, Describe it | Chats, Taskiem, type "build" | Type "build" and what it should do | `building/build-with-ai.md` | Written | `web:pages/NewWorkflow#NewWorkflow` `web:pages/AIBuild#AIBuilder` `chat:auto.build` |
| Change it with AI | Action | The workflow's Build tab, Change it with AI | No | No | `building/build-with-ai.md` | Written | `route:/workflows/:id` `web:pages/Editor#Editor` `web:pages/AIBuild#AIBuilder` |
| What should the workflow do? | Action | Workflows, Describe a job; or a workflow's Change it with AI | No | Type "build every Friday text my customers who owe me" | `building/build-with-ai.md` | Written | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `chat:auto.build` `api/whatsapp_build.go` |
| Read the draft in plain steps, with what the AI assumed | Action | Workflows, Describe a job; or a workflow's Change it with AI | No | The numbered steps it answers with | `building/build-with-ai.md` | Written | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api/whatsapp_build.go` |
| Answer what the draft still needs | Action | The draft's review | No | Reply to each question | `building/build-with-ai.md` | Written | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api/whatsapp_build.go` |
| Check the new tables it would make: rename, add or remove columns | Action | The draft's review, New tables | No | No | `building/build-with-ai.md` | Written | `web:pages/AIBuild#TablesReview` |
| Save as draft | Action | The draft's review | No | Reply "yes" | `building/build-with-ai.md` | Written | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api:POST /v1/ai/builds/{id}/save` `api/whatsapp_build.go` |
| Start over, or Try again | Action | The draft's review | No | Type "cancel", then "build" again | `building/build-with-ai.md` | Written | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api/whatsapp_build.go` |
| Change a workflow you have by saying what to change | Action | The workflow's Build tab, Change it with AI | No | No | `building/build-with-ai.md` | Written | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` |
| What you ask for is at most 4,000 characters | Limit | Workflows, Describe a job; or a workflow's Change it with AI | No | What you type after "build" | `building/build-with-ai.md` | Written | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api/ai.go` |
| How much AI building your plan gives each month | Limit | Build with AI, the share used this month | No | When you ask for a build | `building/build-with-ai.md` | Written | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `engine/runtime/limits.go` |
| A few AI builds at a time: five at once, then one every 20 seconds | Limit | Workflows, Describe a job; or a workflow's Change it with AI | No | Three at once from one chat | `building/build-with-ai.md` | Written | `web:pages/AIBuild#AIBuilder` `api:POST /v1/ai/build` `api/ai.go` `api/whatsapp_build.go` |
| What to say when you describe a job | Screen | Workflows, Describe a job | Chats, Taskiem | Type "build" and what it should do | `building/build-with-ai.md` | Written | `web:pages/AIBuild#AIBuilder` |
| The practice runs and the warnings on a draft | Screen | The draft's review, Warnings, The practice runs | No | A warning under the steps | `building/build-with-ai.md` | Written | `web/src/pages/AIBuild.tsx` `api/whatsapp_build.go` |
| Choose between the AI's change and a version saved meanwhile | Action | Resolve conflicting edits | No | No | `building/build-with-ai.md` | Written | `web:pages/MergeDialog#MergeDialog` `api/ai.go` |
| Answer a setting and publish at the end of a build in chat | Action | No | Chats, Taskiem | Reply to the question, then "yes" | `building/build-with-ai.md` | Written | `api/chat_publish.go` `api/whatsapp_build.go` |

## Run on a schedule

How to pick the days and the time a workflow runs.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| How often: every day | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | Written | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| How often: every weekday | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | Written | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| How often: every week, and on which day | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | Written | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| How often: every month, and on which day (1 to 28) | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | Written | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| How often: every hour, at 0, 15, 30 or 45 minutes past | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | Written | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| At what time (Lagos time) | Setting | The workflow's Settings tab, When it runs | No | Say it in "build …" | `building/schedules.md` | Written | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| Cron | Setting | The workflow's Settings tab, Trigger, with Advanced on | No | No | `building/schedules.md` | Written | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| Time zone (Lagos when empty) | Setting | The workflow's Settings tab, Trigger, with Advanced on | No | No | `building/schedules.md` | Written | `web:canvas/PlainPickers#SchedulePicker` `web:pages/Editor#SettingsTab` |
| See when it will run next | Screen | The workflow's Settings tab, Where it starts | No | No | `building/schedules.md` | Written | `web/src/pages/Editor.tsx` |
| Start again from a simple schedule (choose a schedule) | Action | The workflow's Settings tab, when it was set up by hand | No | No | `building/schedules.md` | Written | `web:canvas/PlainPickers#SchedulePicker` |
| "A scheduled workflow did not start": the owners are told, once a week for each reason | Message | The bell | The bell | On the WhatsApp or Telegram the owner linked | `building/schedules.md` | Written | `engine/ingest/cron.go` |
| A planned run is skipped when the plan is unpaid or too much is waiting | Limit | Activity shows no run | No | No | `building/schedules.md` | Written | `engine/ingest/cron.go` |

## Start from an email

How a workflow gets its own email address, and what it takes from each email.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Only take mail from | Setting | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | Written | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| Keep attachments (pictures and PDFs, up to 10 an email) | Setting | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | Written | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| Copy its email address | Action | The workflow's Settings tab, Its email address, when An email comes in is chosen | No | No | `building/start-from-an-email.md` | Written | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| Forward mail to it from Gmail or Outlook | Action | The workflow's Settings tab, Its email address, when An email comes in is chosen | No | No | `building/start-from-an-email.md` | Written | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| See the code Gmail or Outlook sends to confirm forwarding | Action | The workflow's Settings tab, Its email address, when An email comes in is chosen | No | Taskiem tells the owners | `building/start-from-an-email.md` | Written | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| What arrived | Screen | The workflow's Settings tab, Its email address, when An email comes in is chosen | No | No | `building/start-from-an-email.md` | Written | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| Try it with a sample email | Action | The workflow's Settings tab, Its email address, when An email comes in is chosen | No | No | `building/start-from-an-email.md` | Written | `web:canvas/EmailTrigger#EmailTriggerSettings` `api:POST /v1/workflows/{wf}/email/{env}/test` |
| Get a new address (mail to the old one is refused) | Action | The workflow's Settings tab, Its email address, when An email comes in is chosen | No | No | `building/start-from-an-email.md` | Written | `web:canvas/EmailTrigger#EmailTriggerSettings` `api:POST /v1/workflows/{wf}/email/{env}/address` |
| At most 10 pictures and PDFs kept from an email | Limit | The workflow's Settings tab, When it runs, An email comes in | No | No | `building/start-from-an-email.md` | Written | `web:canvas/EmailTrigger#EmailTriggerSettings` |
| What the steps can use from the email (From, Subject, Text, Latest, Attachments and others) | Screen | A step's window, What came in | No | No | `building/start-from-an-email.md` | Written | `engine/inmail/service.go` `web/src/builder/sources.ts` |
| An email and its files can be at most 25 MB | Limit | The run, Skipped | No | No | `building/start-from-an-email.md` | Written | `engine/inmail/parse.go` |
| The owners are told when Gmail or Outlook asks to confirm forwarding | Message | No | In the chat with Taskiem | Comes by itself | `building/start-from-an-email.md` | Written | `engine/inmail/service.go` |

## Start from another app

The web address another app calls to start a workflow, and how it proves itself.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Path | Setting | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Authentication: HMAC-SHA256 signature | Setting | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Authentication: Bearer token | Setting | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Authentication: User name and password | Setting | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Authentication: Signed token (JWT) | Setting | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Authentication: None | Setting | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Issuer | Setting | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Audience | Setting | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Methods | Setting | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Web pages that may call it | Setting | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Deduplicate on | Setting | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` |
| Listen for a test call, and use it as the inputs | Action | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` `api:POST /v1/workflows/{wf}/webhook-listens` |
| Listening for a test call lasts two minutes | Limit | The workflow's Settings tab, Trigger, Another app tells it, with Advanced on | No | No | `building/start-from-another-app.md` | Written | `web:canvas/WebhookTrigger#WebhookTriggerSettings` `api:POST /v1/workflows/{wf}/webhook-listens` |
| See and copy the web address of each environment | Action | The workflow's Settings tab, Where it starts | No | No | `building/start-from-another-app.md` | Written | `web:pages/Editor#SettingsTab` |
| Make a new signing secret (shown once) | Action | The workflow's Settings tab, Where it starts, New signing secret | No | No | `building/start-from-another-app.md` | Written | `web:pages/Editor#SettingsTab` `api:POST /v1/workflows/{wf}/signing-secret` |
| The largest message taken from another app (1 MB on every plan) | Limit | Settings, Secrets & settings, Plan limits | No | No | `building/start-from-another-app.md` | Written | `engine/runtime/limits.go` |
| How fast other apps may send before starts queue or are refused | Limit | Settings, Secrets & settings, Plan limits | No | No | `building/start-from-another-app.md` | Written | `engine/runtime/limits.go` |
| What the other system gets back (202, 401, 404, 413, 422, 429 and the rest) | Message | No (the other system gets it) | No | No | `building/start-from-another-app.md` | Written | `engine/ingest/hooks.go` |
| The same message twice in 30 days starts one run | Limit | No | No | No | `building/start-from-another-app.md` | Written | `engine/runtime/store.go` |
| Show the other environments, with their own addresses and secrets | Action | The workflow's Settings tab, Where it starts | No | No | `building/start-from-another-app.md` | Written | `web/src/pages/Editor.tsx` |

## Build a workflow

The canvas: adding, joining, moving and removing steps, and keeping a draft.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The workflow's drawing (a list of steps in a narrow browser) | Screen | The workflow's Build tab | Taskiem chat, the link to a saved draft (opens the web) | The link after "Saved … as a draft" | `building/build-a-workflow.md` | Written | `route:/workflows/:id` `web:pages/Editor#Editor` `web/src/builder/PhoneSteps.tsx` `phone:chat/connect#ConnectSheet` |
| Add a step | Action | The workflow's Build tab, Add a step, or + between two steps | No | No | `building/build-a-workflow.md` | Written | `route:/workflows/:id` `web:pages/Editor#Editor` `web/src/builder/Picker.tsx` |
| Search for a step | Action | The step picker, What happens next? | No | No | `building/build-a-workflow.md` | Written | `web/src/builder/Picker.tsx` |
| Pick a suggested step | Action | The step picker, Suggested for this workflow | No | No | `building/build-a-workflow.md` | Written | `web/src/builder/Picker.tsx` |
| Look through the groups of steps | Action | The step picker, Everything Taskiem can do | No | No | `building/build-a-workflow.md` | Written | `web/src/builder/Picker.tsx` `web/src/builder/catalog.ts` |
| Describe the step you want | Action | The step picker, Describe it (once changes are saved) | No | No | `building/build-a-workflow.md` | Written | `web/src/builder/Picker.tsx` `web:pages/AIBuild#AIBuilder` |
| Join two steps by dragging | Action | The workflow's Build tab, on a computer | No | No | `building/build-a-workflow.md` | Written | `web/src/builder/Canvas.tsx` |
| Take a line between two steps away | Action | The workflow's Build tab, on a computer | No | No | `building/build-a-workflow.md` | Written | `web/src/builder/Canvas.tsx` |
| Move steps, or Tidy up | Action | The workflow's Build tab, on a computer | No | No | `building/build-a-workflow.md` | Written | `web/src/builder/Canvas.tsx` `api:PUT /v1/workflows/{wf}/versions/{v}/layout` |
| Zoom in, Zoom out and Fit to screen | Action | The workflow's Build tab, on a computer | No | No | `building/build-a-workflow.md` | Written | `web/src/builder/Canvas.tsx` |
| Add a note | Action | The workflow's Build tab, on a computer | No | No | `building/build-a-workflow.md` | Written | `web:builder/Canvas#NoteCard` |
| Delete a note | Action | The workflow's Build tab, on a computer | No | No | `building/build-a-workflow.md` | Written | `web:builder/Canvas#NoteCard` |
| Delete a step | Action | The step's window, Delete this step | No | No | `building/build-a-workflow.md` | Written | `web:builder/StepWindow#StepWindow` `web/src/builder/Canvas.tsx` |
| Undo and Redo | Action | The workflow's Build tab, on a computer | No | No | `building/build-a-workflow.md` | Written | `route:/workflows/:id` `web:pages/Editor#Editor` |
| Save draft | Action | The workflow, Save draft | No | After "build …", reply "yes" | `building/build-a-workflow.md` | Written | `route:/workflows/:id` `web:pages/Editor#Editor` `api:POST /v1/workflows/{wf}/versions` `api/whatsapp_build.go` |
| Bring back changes you did not save, or throw them away | Action | The workflow, in the same browser tab | No | No | `building/build-a-workflow.md` | Written | `route:/workflows/:id` `web:pages/Editor#Editor` |
| See what is wrong before it can be saved or published | Action | The workflow, "things need fixing" | No | No | `building/build-a-workflow.md` | Written | `route:/workflows/:id` `web:pages/Editor#Editor` |
| Put two people's edits together (Resolve conflicting edits) | Action | The workflow, Resolve conflicting edits | No | No | `building/build-a-workflow.md` | Written | `web:pages/MergeDialog#MergeDialog` |
| Edit the workflow as code | Action | The workflow's Code tab, with the technical parts on | No | No | `building/code-and-json.md` | Written | `web:pages/Editor#CodeTab` |
| Apply to workflow, or Discard changes | Action | The workflow's Code tab, with the technical parts on | No | No | `building/code-and-json.md` | Written | `web:pages/Editor#CodeTab` |
| Edit the workflow as JSON | Action | The workflow's JSON tab, with the technical parts on | No | No | `building/code-and-json.md` | Written | `route:/workflows/:id` `web:pages/Editor#Editor` |
| Edit this step as JSON | Action | The step's window, with the technical parts on | No | No | `building/code-and-json.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Validate | Action | The workflow's Settings tab, with the technical parts on | No | No | `building/code-and-json.md` | Written | `web:pages/Editor#SettingsTab` `api:POST /v1/validate` |
| Code typed on the Code tab and not applied is lost when you leave the tab; Taskiem asks first | Limit | The workflow's Code tab, with the technical parts on | No | No | `building/code-and-json.md` | Written | `web:pages/Editor#CodeTab` |
| Copy a workflow by its JSON | Action | The workflow's JSON tab, with the technical parts on | No | No | `building/code-and-json.md` | Written | `web:pages/Editor#Editor` |

## Set up a step

The window a step opens: what came in, its settings, what came out, and testing it.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| What came in, Settings and What came out | Screen | The step's window | No | No | `building/step-window.md` | Written | `web:builder/StepWindow#StepWindow` |
| A step's name | Setting | The step's window | No | No | `building/step-window.md` | Written | `web:canvas/StepPanel#StepPanel` |
| ID | Setting | The step's window, with the technical parts on | No | No | `building/step-window.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Use a value from an earlier step | Action | The step's window | No | No | `building/step-window.md` | Written | `web:builder/StepWindow#StepWindow` `web:forms/SchemaForm#SchemaField` `web:canvas/PlainPickers#ValuePicker` `web:canvas/StepPanel#FixedValues` |
| Put a field from an earlier step inside your words (type /, or Add a field) | Action | The step's window | No | No | `building/step-window.md` | Written | `web:forms/FieldText#FieldText` |
| Test this step | Action | The step's window | No | No | `building/step-window.md` | Written | `web:builder/StepWindow#StepWindow` `api:POST /v1/workflows/{wf}/try` |
| Keep this result for testing the next steps | Setting | The step's window, after a test, on a step that uses a service | No | No | `building/step-window.md` | Written | `web:builder/StepWindow#StepWindow` |
| Go to the step before or after | Action | The step's window, at its foot | No | No | `building/step-window.md` | Written | `web:builder/StepWindow#StepWindow` |
| Run only when | Setting | The step's window (not on If, For each or Do these together) | No | No | `building/step-window.md` | Written | `web:canvas/StepPanel#StepPanel` `web:canvas/PlainPickers#RulesBuilder` |
| A step whose rule is false is skipped, with every step after it on the same line | Limit | The step's window, Run only when | No | No | `building/step-window.md` | Written | `engine/decide/decide.go` |
| All of these, or Any one of these | Setting | The step's window, Run only when, with two rules | No | No | `building/step-window.md` | Written | `web:canvas/PlainPickers#RulesBuilder` |
| A rule: is, is not, more than, less than, at least, at most, contains | Setting | The step's window, Run only when, Add a rule | No | No | `building/step-window.md` | Written | `web:canvas/PlainPickers#RulesBuilder` |
| Write a formula in a box (ƒx, fixed) | Action | The step's window, with the technical parts on | No | No | `building/step-window.md` | Written | `web:forms/SchemaForm#SchemaField` |
| Idempotency seed | Setting | The step's window, with the technical parts on | No | No | `building/step-window.md` | Written | `web:canvas/StepPanel#ConnectorConfig` `web:canvas/StepPanel#CapabilityConfig` |
| Max attempts after the first | Setting | The step's window, Retries, with the technical parts on | No | No | `building/step-window.md` | Written | `web:canvas/StepPanel#StepPanel` |
| First delay | Setting | The step's window, Retries, with the technical parts on | No | No | `building/step-window.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Step timeout | Setting | The step's window, with the technical parts on | No | No | `building/step-window.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Connection (which account a step uses) | Setting | The step's window, Connection, or Pay through | No | No | `building/step-window.md` | Written | `web:canvas/StepPanel#ConnectorConfig` `web:canvas/StepPanel#CapabilityConfig` `web:forms/ConnectionPicker#ConnectionPicker` |
| Connect another account from inside a step | Action | The step's window, Connect, or Connect another… | No | No | `building/step-window.md` | Written | `web:forms/ConnectionPicker#ConnectionPicker` |
| Connector and Action (which service, and what it should do) | Setting | The step's window | No | No | `building/step-window.md` | Written | `web:canvas/StepPanel#ConnectorConfig` |
| Input (what the service needs) | Setting | The step's window | No | No | `building/step-window.md` | Written | `web:canvas/StepPanel#ConnectorConfig` `web:forms/SchemaForm#SchemaField` |
| Who to pay: bank and 10-digit account number | Setting | Start a run, or a Run another of your workflows step, when that workflow asks for it | No | No | `building/step-window.md` | Written | `web:forms/RecipientField#RecipientField` |
| Find the name on the account, and say Yes, pay them | Action | Start a run, Find the name, when that workflow asks for it | No | No | `building/step-window.md` | Written | `web:forms/RecipientField#RecipientField` `api:POST /v1/paystack/resolve` `api:POST /v1/paystack/recipients` |

## The steps you can add

Every step of Taskiem's own in the step picker, and what each one asks.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Step: Ask for approval | Action | The step picker, People | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#ApprovalPlain` |
| Step: Ask someone to fill in a form | Action | The step picker, People | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/FormEditor#FormStepEditor` |
| Step: If | Action | The step picker, Decide and repeat | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:builder/ContainerSettings#ContainerSettings` |
| Step: Do these together | Action | The step picker, Decide and repeat | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:builder/ContainerSettings#ContainerSettings` |
| Step: For each | Action | The step picker, Decide and repeat | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:builder/ContainerSettings#ContainerSettings` |
| Step: Wait | Action | The step picker, Decide and repeat | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/PlainPickers#DurationPicker` |
| Step: Ask the AI | Action | The step picker, AI | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#AIConfig` |
| Step: Run another of your workflows | Action | The step picker, Your other workflows | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#SubflowConfig` |
| Step: Use a ready workflow | Action | The step picker, Your other workflows | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#TemplateConfig` |
| Step: Call a web address | Action | The step picker, Advanced | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Step: Run code | Action | The step picker, Advanced | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Step: Change the data | Action | The step picker, Advanced | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Step: Answer the caller | Action | The step picker, Advanced | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Step: Wait to be called back | Action | The step picker, Advanced | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Step: Wait for an event | Action | The step picker, Advanced | No | No | `building/steps.md` | Written | `web/src/builder/catalog.ts` `web/src/builder/Picker.tsx` `web:canvas/StepPanel#StepPanel` |
| Go the Yes way when (If) | Setting | The If step's window | No | No | `building/steps.md` | Written | `web:builder/ContainerSettings#ContainerSettings` |
| Add a path, name it, and Go this way when | Action | The If step's window | No | No | `building/steps.md` | Written | `web:builder/ContainerSettings#ContainerSettings` |
| Carry on when: All of them have finished | Setting | The Do these together step's window | No | No | `building/steps.md` | Written | `web:builder/ContainerSettings#ContainerSettings` |
| Carry on when: The first one finishes | Setting | The Do these together step's window | No | No | `building/steps.md` | Written | `web:builder/ContainerSettings#ContainerSettings` |
| For each item in | Setting | The For each step's window | No | No | `building/steps.md` | Written | `web:builder/ContainerSettings#ContainerSettings` |
| At most at once | Setting | The For each step's window | No | No | `building/steps.md` | Written | `web:builder/ContainerSettings#ContainerSettings` |
| A For each does 1 to 50 things at once | Limit | The For each step's window | No | No | `building/steps.md` | Written | `web:builder/ContainerSettings#ContainerSettings` |
| A For each goes through at most 10,000 items | Limit | The run, when the step fails | No | No | `building/steps.md` | Written | `engine/decide/decide.go` |
| Wait for (15 minutes up to 1 week) | Setting | The Wait step's window | No | No | `building/steps.md` | Written | `web:canvas/PlainPickers#DurationPicker` `web:canvas/StepPanel#StepPanel` |
| Duration, or Or until | Setting | The Wait step's window, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| What to ask (the AI) | Setting | The Ask the AI step's window | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#AIConfig` |
| What the AI reads | Setting | The Ask the AI step's window | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#AIConfig` |
| Let the model see personal data as it is | Setting | The Ask the AI step's window, Personal data | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#AIConfig` |
| The shape of the AI's answer | Setting | The Ask the AI step's window (to change it, with the technical parts on) | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#AIConfig` |
| Model | Setting | The Ask the AI step's window, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#AIConfig` |
| Which workflow to run | Setting | The Run another of your workflows step's window | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#SubflowConfig` |
| Then: Wait for it to finish, or Carry on without waiting | Setting | The Run another of your workflows step's window | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#SubflowConfig` |
| Version of the other workflow | Setting | The Run another of your workflows step's window, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#SubflowConfig` |
| Template: From the library, or Your workflows | Setting | The Use a ready workflow step's window | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#TemplateConfig` |
| What it starts with | Setting | The Run another of your workflows and Use a ready workflow steps' windows | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#TemplateConfig` `web:canvas/StepPanel#SubflowConfig` |
| Workflows can run inside each other at most 5 deep | Limit | The run, when the step fails | No | No | `building/steps.md` | Written | `engine/wd/subflow.go` `engine/runtime/subflows.go` |
| Method, URL, Headers and Body | Setting | The Call a web address step's window, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Action class | Setting | The Call a web address step's window, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Idempotency header | Setting | The Call a web address step's window, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Language: TypeScript, JavaScript or Python | Setting | The Run code step's window, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Source and Input (Run code) | Setting | The Run code step's window, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Event, Correlation and Timeout (Wait for an event) | Setting | The Wait for an event step's window, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| A page's button can send this | Setting | The Wait for an event step's window, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| How many steps one run may take on your plan | Limit | No | No | No | `building/steps.md` | Written | `engine/runtime/limits.go` |
| Output (Change the data) | Setting | The Change the data step's window, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Configuration (Answer the caller, Wait to be called back) | Setting | Those steps' windows, with the technical parts on | No | No | `building/steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Run code may run 10 seconds, and 60 at most | Limit | The run, when the step fails | No | No | `building/steps.md` | Written | `engine/runtime/codestep.go` `engine/wd/model.go` |

## Ask for approval in a workflow

The settings of an approval step: who decides, how many, how long and what they see.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Who decides | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | Written | `web:canvas/StepPanel#ApprovalPlain` `web:forms/RolePicker#RolePicker` |
| Make a new role for approvers | Action | The Ask for approval step's window, A new role… | No | No | `building/approval-steps.md` | Written | `web:forms/RolePicker#RolePicker` |
| Approvals needed | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | Written | `web:canvas/StepPanel#ApprovalPlain` |
| Time to decide | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | Written | `web:canvas/StepPanel#ApprovalPlain` `web:canvas/PlainPickers#DurationPicker` |
| If nobody decides in time: Count it as rejected | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | Written | `web:canvas/StepPanel#ApprovalPlain` |
| If nobody decides in time: Stop the workflow | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | Written | `web:canvas/StepPanel#ApprovalPlain` |
| If nobody decides in time: Ask someone else | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | Written | `web:canvas/StepPanel#ApprovalPlain` |
| What the approver sees, and Show another detail | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | Written | `web:canvas/StepPanel#ApprovalPlain` |
| A payment that goes ahead after a "no" is named before publishing | Limit | The workflow, when you publish | No | No | `building/approval-steps.md` | Written | `api/readiness.go` `engine/ai/builder/ignored_no.go` |
| If the answer is no: Stop here, or Carry on to the next step | Setting | The Ask for approval step's window | No | No | `building/approval-steps.md` | Written | `web:canvas/StepPanel#ApprovalPlain` `engine/decide/decide.go` |
| An approval step made before If the answer is no existed carries on after a "no", unless the next step has a rule | Limit | The Ask for approval step's window, and the next step's window | No | No | `building/approval-steps.md` | Written | `engine/decide/decide.go` `web:canvas/StepPanel#ApprovalPlain` |
| Timeout, On timeout and Subject (approval) | Setting | The Ask for approval step's window, with the technical parts on | No | No | `building/approval-steps.md` | Written | `web:canvas/StepPanel#StepPanel` |

## Payment and bookkeeping steps

The steps that work with whichever payments account or books a business connected.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Step: Check the balance | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Find the name on a bank account | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the banks | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Pay a bank account | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Pay a wallet at the same payment company | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Pay a mobile money wallet | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Look a payout up | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Quote a payout's fee | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Pay a list of bank accounts in one batch | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Make a payment page for a customer | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Give a customer a bank account number for one payment | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Ask a customer to approve a payment on their phone or a terminal | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Look a payment up | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Open a bank account number for a customer to pay into | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List money paid into customers' account numbers | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List what the payment company paid to the business's bank | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the payments in a settlement | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List a POS terminal's sales | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Look up a POS terminal's sale | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Refund a payment | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the billers of a kind of bill | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List a biller's products | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Check a bill's customer | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Pay a bill | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Look a bill payment up | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Find or add a customer in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Record an invoice in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Record a payment against an invoice in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Record a day's takings in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Record an expense in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Record a supplier's bill in the books | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the books' accounts | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the books' items | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: List the books' taxes | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` |
| Step: Wait for the payout to settle | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` `engine/capability/capability.go` |
| Step: Watch for the payout coming back | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` `engine/capability/capability.go` |
| Step: Wait for the customer to pay | Action | The step picker, Payments | No | No | `building/payment-and-books-steps.md` | Written | `web/src/builder/catalog.ts` `schemas/capabilities-v1.json` `web:canvas/StepPanel#CapabilityConfig` `engine/capability/capability.go` |
| Pay from, or Pay through (which connected account) | Setting | The step's window | No | No | `building/payment-and-books-steps.md` | Written | `web:forms/ConnectionPicker#RailPicker` `web:canvas/StepPanel#CapabilityConfig` |
| What to do (which payment action) | Setting | The step's window | No | No | `building/payment-and-books-steps.md` | Written | `web:canvas/StepPanel#CapabilityConfig` |
| Idempotency seed | Setting | The step's window, with Advanced on | No | No | `building/payment-and-books-steps.md` | Written | `web:canvas/StepPanel#CapabilityConfig` |
| How long to wait, on a wait step | Setting | The step's window | No | No | `building/payment-and-books-steps.md` | Written | `web:canvas/StepPanel#StepPanel` `engine/wd/capability.go` |

## Steps for each service

What a workflow can do in each service, by the service's name.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Steps for Africa's Talking: Send SMS; Fetch incoming messages; Send airtime; Get an airtime transaction's status; Get the application balance | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/africastalking/manifest.yaml` |
| Steps for Anchor: Get deposit account balance; List banks; Resolve account name; Transfer to a bank account (NIP); Transfer between Anchor accounts; Get transfer status; Get transfer by reference | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/anchor/manifest.yaml` |
| Steps for Bills: Record a linked bill's outcome | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/bills/manifest.yaml` |
| Steps for Breet: List deposit assets; Get fiat balances; Generate a deposit address; Get a deposit (trade); List banks; Resolve account name; Save a bank account for withdrawals; Withdraw stablecoins or crypto; Withdraw to a bank account; Get a withdrawal | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/breet/manifest.yaml` |
| Steps for Brevo: Get the account; Send an email; Send an SMS; Add or update a contact; Add contacts to a list; List your contact lists; Send an email campaign | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/brevo/manifest.yaml` |
| Steps for Order desk: Give an order to a sales person | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/desk/manifest.yaml` |
| Steps for Dojah: Look up BVN; Look up NIN; Check wallet balance | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/dojah/manifest.yaml` |
| Steps for Email received: Get a link to an attachment | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/email/manifest.yaml` |
| Steps for Flutterwave: Get wallet balance; List banks; Resolve account name; Quote a transfer fee; Pay out to a Nigerian bank account; Get transfer; Get transfer by reference; Verify a payment; Open an account number for one payment; Give a customer their own account number; List successful collections; List payouts to you; List the payments in a payout | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/flutterwave/manifest.yaml` |
| Steps for Gmail: Get the mailbox profile; Send an email; Create a draft; Search messages; Get a message; Add or remove labels; List labels | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/gmail/manifest.yaml` |
| Steps for Google Sheets: Read a range; Read several ranges; Append rows; Write a range; Clear a range; Create a spreadsheet; Add a sheet; Get a spreadsheet's sheets | Action | The step picker, Tables and sheets | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/googlesheets/manifest.yaml` |
| Steps for Interswitch: List receiving banks; Resolve account name; Pay out to a bank account; Get payout by reference; Confirm a Web Checkout payment | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/interswitch/manifest.yaml` |
| Steps for Invoices: Create an invoice; Send an invoice; Read an invoice; Void an invoice; List overdue or paid invoices; Message the invoice's customer; The customer's payment link; Give a customer their own account number | Action | The step picker, Invoices and orders | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/invoices/manifest.yaml` |
| Steps for iswallet: Get wallet balance; Transfer between wallets; Pay out to a bank account; Get payout status; Resolve account name; List banks; Issue a customer's account number; Issue many customers' account numbers; Open an account number for one payment; List the partners that issue account numbers; Create a wallet; List a wallet's transactions; List billers; List a biller's plans; Check a bill's customer; Pay a bill; Get a bill payment | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/iswallet/manifest.yaml` |
| Steps for Lenco: List accounts and balances; Get account balance; List banks; Resolve account name; Transfer to a bank account; Get transfer by reference; Create a virtual account | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/lenco/manifest.yaml` |
| Steps for Linked businesses: Read a bill from a linked supplier; List bills from linked suppliers still to pay; Pay a bill from a linked supplier; Read an order between linked businesses; Move an order a linked customer placed with us; Price of an item on a linked supplier's list; What the low list would order from linked suppliers; Order from a linked supplier; Write to a linked business | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/link/manifest.yaml` |
| Steps for Mailchimp: Get the account; List audiences; Add or update a member; Tag a member; Create a campaign; Send a campaign | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/mailchimp/manifest.yaml` |
| Steps for Moniepoint (Monnify): Get wallet balance; List banks; Resolve account name; Transfer to a bank account; Get transfer by reference; Reserve a bank account for a customer; Get reserved account; Start a checkout payment; Get payment status; List the payments in a payout | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/moniepoint/manifest.yaml` |
| Steps for Moniepoint POS terminals: Check the connection; Ask a terminal to take a payment; Get a payment request | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/moniepointpos/manifest.yaml` |
| Steps for Mono: Start linking a bank account; Start re-authorising a linked account; Exchange a Connect code for an account id; Unlink an account; Get account details; Get account balance; Get the account holder's identity; List account transactions; Get a bank statement; Get a PDF statement's status; Request an income analysis; Get income reports; Request a creditworthiness assessment; List banks; Start a one-time DirectPay payment; Verify a payment by reference; Create a customer; Create a Direct Debit mandate; Start a Mono-hosted mandate authorisation; Get a mandate; Pause a mandate; Reinstate a paused mandate; Cancel a mandate; Check a mandated account's balance; Debit an account under a mandate; Get a mandate debit | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/mono/manifest.yaml` |
| Steps for M-Pesa (Daraja): Check the Daraja app's keys; Request a payment by STK push (M-Pesa Express); Get an STK push's outcome; Register C2B confirmation and validation URLs; Pay a customer (B2C); Ask for a transaction's status; Ask for the account balance; Reverse a transaction | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/mpesa/manifest.yaml` |
| Steps for MTN MoMo: Get the account balance; Check that a customer is active; Get an account holder's name; Request a payment (request to pay); Get a request to pay's status; Send money to a customer (transfer); Get a transfer's status | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/mtnmomo/manifest.yaml` |
| Steps for MySQL: Run a read-only query; Run a statement that changes data | Action | The step picker, Tables and sheets | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/mysql/manifest.yaml` |
| Steps for Tell me: Tell the owner or the team; Message a person; Text a customer | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/notify/manifest.yaml` |
| Steps for OPay: Create a Cashier payment; Create a bank-transfer payment; Get payment status; Cancel an unpaid payment; Refund a payment; Get refund status; Verify a payment callback's signature | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/opay/manifest.yaml` |
| Steps for OPay Business (terminals): Get the account balance; Get a transaction; Get a terminal's account; List a terminal's successful transactions; Ask a terminal to take a payment; Get a payment request | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/opaybusiness/manifest.yaml` |
| Steps for Payments: Prepare a payment; Check a payment before it is paid; Record a payment's outcome | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/payments/manifest.yaml` |
| Steps for Payrolla: Check the connection; Find payroll runs; Get a payroll run; Get each employee's pay in a run; Get a run's approval link; Find employees; Get an employee; Get a payslip link for an employee; Replay events | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/payrolla/manifest.yaml` |
| Steps for Paystack: Check balance; List successful payments; List transfers; List Nigerian banks; Find an account's name; Save a person or business to pay; Send transfer; Verify transfer; Create a payment page; Open an account number for one payment; Verify charge; Refund a payment; Give a customer their own account number; List successful payments in a window; List payouts to your bank; List the payments in a payout; Check whether a payment was refunded | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/paystack/manifest.yaml` |
| Steps for PostgreSQL: Run a read-only query; Run a statement that changes data | Action | The step picker, Tables and sheets | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/postgres/manifest.yaml` |
| Steps for Prembly: Look up a BVN (advanced); Validate a BVN (basic); Verify a BVN against a face; Find a BVN by phone number; Look up a NIN (advanced); Look up a NIN (basic); Verify a NIN against a face; Look up a phone number (advanced); Look up a phone number (basic); Verify a driver's licence; Verify a Nigerian passport; Verify a voter's card; Look up a company (CAC); Resolve a bank account name; Compare two faces; Check a face for liveness; Get wallet balance | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/prembly/manifest.yaml` |
| Steps for QuickBooks: Get the company; Find a customer; Add a customer; Find a supplier; Add a supplier; Record an invoice; Get an invoice; Find invoices; Record a payment; Record a sale; Record an expense; Record a supplier's bill; List products and services; List accounts; List tax codes; Read a record; Read what changed | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/quickbooks/manifest.yaml` |
| Steps for Remita: List banks; Resolve account name; Transfer to a bank account (single payment); Get a single payment's status; Transfer to several bank accounts (bulk payment); Get a bulk payment's status; Generate an invoice (RRR); Get an invoice's payment status; Cancel an unpaid invoice | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/remita/manifest.yaml` |
| Steps for Resend: List your domains; Send an email; Get an email | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/resend/manifest.yaml` |
| Steps for Riders: List riders; Read a rider; Add a rider; Retire a rider; Offer an order to a rider; Take an order back from its rider; Record a delivery's proof; Add up what each rider is due; Record how the payout went | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/riders/manifest.yaml` |
| Steps for Amazon S3: Put an object; Get an object; Get an object's details; List objects; Delete an object; Copy an object; Make a presigned link | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/s3/manifest.yaml` |
| Steps for Schools: List students; Read a student; List classes; The current term; List fee items; List a term's invoices; Invoice the term; Issue a student's account number; A family's fees page link; List debtors; Send fee reminders; List payment plan decisions; Tell a family its plan's decision; Send a family a receipt; Send a family a student's account number; A student's clearance; Clearance lists for teachers; The daily close | Action | The step picker, Invoices and orders | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/schools/manifest.yaml` |
| Steps for SFTP: Upload a file; Download a file; List a directory; Get file details; Rename or move a file; Delete a file or empty directory; Create a directory | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/sftp/manifest.yaml` |
| Steps for Slack: Check the token; Post a message; Update a message; Post an ephemeral message; Add a reaction; List channels; Get a channel; Find a user by email; Get a user; List the workspace's people; Open a direct message; Schedule a message; Upload a file | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/slack/manifest.yaml` |
| Steps for Stock: List items and their stock; Read an item's stock; Adjust an item's stock; Record goods received; Record a count; Record a sale; List low items; Draft purchase orders; Send a purchase order; List purchase orders; Add up a day's sales; List stock movements | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/stock/manifest.yaml` |
| Steps for Storefront: Accept, decline or complete an order or booking; Make the order's payment link; Message the customer; Refund the customer; Mark a hire returned; Issue tickets; Offer a waiting-list place; Customers who ordered lately; Read a booking | Action | The step picker, Invoices and orders | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/storefront/manifest.yaml` |
| Steps for Telegram: Get the bot; Get a chat; Send a message; Send a photo; Send a document; Edit a message's text; Answer a button press; Set the webhook; Delete the webhook; Get the webhook's status | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/telegram/manifest.yaml` |
| Steps for Termii: Send SMS; Check balance | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/termii/manifest.yaml` |
| Steps for WhatsApp: Get the business phone number; List approved message templates; Send a text message; Send a template message; Send an image, document, audio, video or sticker; Send an interactive message (buttons or list); Mark a message as read | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/whatsapp/manifest.yaml` |
| Steps for Xenibase: Check the connection; Query rows; Get a row by its key; Read rows (data API); Insert rows; Upsert rows; Update rows; Delete rows; Call a database function | Action | The step picker, Tables and sheets | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/xenibase/manifest.yaml` |
| Steps for Youverify: Verify a BVN; Verify a NIN; Verify a driver's licence; Verify a phone number's owner; Find the NIN record for a phone number; Resolve a bank account name; Compare two faces; Verify a Nigerian business (CAC); Search businesses by name; Get a business verification; Screen a name for PEP, sanctions and adverse media; Get an AML screening; Create an address-verification candidate; Request a physical address verification; Get an address verification | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/youverify/manifest.yaml` |
| Steps for Zoho Books: List organisations; Find a customer or supplier; Add a customer or supplier; Record an invoice; Get an invoice; Find invoices; Record a payment; Record a sale; Record an expense; Record a supplier's bill; List items; List accounts; List taxes; Read what changed | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/zohobooks/manifest.yaml` |
| Steps for Zoho CRM: List modules; Add or update a record; Update a record; Read a record; Find records; Add a note | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/zohocrm/manifest.yaml` |
| Steps for Zoho Mail: Get the mailbox; Send an email; Reply to an email; List emails; Search emails; Read an email; Mark, file or label an email; List folders; List labels; Read new mail | Action | The step picker, Other services | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `web:canvas/StepPanel#ConnectorConfig` `connectors/zohomail/manifest.yaml` |
| Steps for Instagram: Get the account; Read the conversation; Get the person's name; Mark as seen; Send a message; Show typing | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `connectors/meta/instagram.yaml` |
| Steps for Facebook Messenger: Read the conversation; Get the Page; Get the person's name; Mark as seen; Send a message; Show typing | Action | The step picker, Messages | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `connectors/meta/messenger.yaml` |
| Steps for Forms: Get a link to a file from a form; Tell the respondent | Action | The step's window, Connector | No | No | `building/service-steps.md` | Written | `web/src/builder/catalog.ts` `connectors/form/manifest.yaml` |
| Connector (which service a step uses) | Setting | The step's window | No | No | `building/service-steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Action (what a service step does) | Setting | The step's window | No | No | `building/service-steps.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Connection (which account a service step uses) | Setting | The step's window | No | No | `building/service-steps.md` | Written | `web:forms/ConnectionPicker#ConnectionPicker` |
| Idempotency seed for a service step | Setting | The step's window, with Advanced on | No | No | `building/service-steps.md` | Written | `web:canvas/StepPanel#StepPanel` |

## Start when something happens in a service

What each connected service can start a workflow with.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Start from Africa's Talking: a text message is delivered or fails | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/africastalking/manifest.yaml` |
| Start from Africa's Talking: a text message comes in | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/africastalking/manifest.yaml` |
| Start from Africa's Talking: airtime you sent goes through or fails | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/africastalking/manifest.yaml` |
| Start from Anchor: Transfers you send | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/anchor/manifest.yaml` |
| Start from Anchor: money comes in | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/anchor/manifest.yaml` |
| Start from Breet: it reports something that happened | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/breet/manifest.yaml` |
| Start from Brevo: What happens to the transactional emails you send | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/brevo/manifest.yaml` |
| Start from Brevo: Unsubscribes, bounces and list additions from your campaigns | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/brevo/manifest.yaml` |
| Start from Flutterwave: Payments and transfers | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/flutterwave/manifest.yaml` |
| Start from Interswitch: it reports something that happened | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/interswitch/manifest.yaml` |
| Start from iswallet: Bills | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/iswallet/manifest.yaml` |
| Start from iswallet: Payouts | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/iswallet/manifest.yaml` |
| Start from iswallet: money comes into a wallet | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/iswallet/manifest.yaml` |
| Start from iswallet: a transfer changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/iswallet/manifest.yaml` |
| Start from Lenco: it reports something that happened | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/lenco/manifest.yaml` |
| Start from Mailchimp: Subscribes, unsubscribes and changes in your Mailchimp audience | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mailchimp/manifest.yaml` |
| Start from Moniepoint (Monnify): Payments, transfers and account credits | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/moniepoint/manifest.yaml` |
| Start from Moniepoint POS terminals: POS sales | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/moniepointpos/manifest.yaml` |
| Start from Mono: it reports something that happened | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mono/manifest.yaml` |
| Start from M-Pesa (Daraja): a customer answers a payment prompt | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a payout ends | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a status check answers | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a balance check answers | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a reversal ends | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a request times out | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a customer pays your short code | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from M-Pesa (Daraja): a customer’s payment asks to be checked | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mpesa/manifest.yaml` |
| Start from MTN MoMo: a payment changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mtnmomo/manifest.yaml` |
| Start from MTN MoMo: a transfer changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/mtnmomo/manifest.yaml` |
| Start from OPay: a payment changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/opay/manifest.yaml` |
| Start from OPay Business (terminals): Sales | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/opaybusiness/manifest.yaml` |
| Start from Payrolla: a payroll run changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/payrolla/manifest.yaml` |
| Start from Payrolla: a payout changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/payrolla/manifest.yaml` |
| Start from Payrolla: an employee changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/payrolla/manifest.yaml` |
| Start from Payrolla: a payslip is ready | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/payrolla/manifest.yaml` |
| Start from Payrolla: Everything in Payrolla (Taskiem's own) | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/payrolla/manifest.yaml` |
| Start from Paystack: Transfers you send | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/paystack/manifest.yaml` |
| Start from Paystack: Payments you receive | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/paystack/manifest.yaml` |
| Start from Prembly: an identity check ends | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/prembly/manifest.yaml` |
| Start from QuickBooks: Something changed in QuickBooks | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/quickbooks/manifest.yaml` |
| Start from Remita: an invoice is paid | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/remita/manifest.yaml` |
| Start from Resend: What happens to the emails you send | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/resend/manifest.yaml` |
| Start from Slack: a message or another event comes in | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/slack/manifest.yaml` |
| Start from Slack: someone presses a button | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/slack/manifest.yaml` |
| Start from Telegram: a message comes in | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/telegram/manifest.yaml` |
| Start from WhatsApp: a message comes in or its delivery changes | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/whatsapp/manifest.yaml` |
| Start from Xenibase: a row is added, changed or deleted | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/xenibase/manifest.yaml` |
| Start from Youverify: it reports something that happened | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/youverify/manifest.yaml` |
| Start from Zoho Books: Invoices and payments in Zoho Books | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/zohobooks/manifest.yaml` |
| Start from Zoho CRM: Records added, changed or deleted in Zoho CRM | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/zohocrm/manifest.yaml` |
| Start from Zoho Mail: New mail in your Zoho mailbox | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/zohomail/manifest.yaml` |
| Start from Instagram: a direct message comes in | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/meta/instagram.yaml` |
| Start from Facebook Messenger: a message comes to your Page | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:pages/Editor#SettingsTab` `connectors/meta/messenger.yaml` |
| See the address to paste in the service, and why (Where it starts) | Screen | The workflow's Settings tab, Where it starts, after publishing | No | No | `building/start-from-a-service.md` | Written | `web/src/pages/Editor.tsx` |
| Registered with the provider by Taskiem: its state, the reason and "Publish again to repair it." | Message | The workflow's Settings tab, Where it starts | No | No | `building/start-from-a-service.md` | Written | `web/src/pages/Editor.tsx` `engine/remote/remote.go` |
| Audience ID (Mailchimp), Module (Zoho CRM), Tables (Xenibase) | Setting | The workflow's Settings tab, Something happens in a service | No | No | `building/start-from-a-service.md` | Written | `web:canvas/TriggerOptions#TriggerOptions` `web:canvas/TriggerOptions#ListField` |
| Told before publishing that the service it starts from is not connected | Message | The workflow, Publish | No | Type "publish" and its name | `building/start-from-a-service.md` | Written | `api/readiness.go` `web/src/lib/readiness.ts` |
| Paystack and Zoho Mail are asked every 5 minutes, Zoho Books every 15 | Limit | No | No | No | `building/start-from-a-service.md` | Written | `engine/ingest/poll.go` |
| What the service gets back when its news is refused (signature invalid, several connections match, no such subscription) | Message | No (the service gets it) | No | No | `building/start-from-a-service.md` | Written | `engine/ingest/hooks.go` |

## What each service asks for

The keys or sign-in each service needs when you connect it.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Connect Africa's Talking: Application username, API key, Default sender ID or short code, Environment, Callback token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Africa's Talking" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/africastalking/manifest.yaml` |
| Connect Anchor: API key, Default deposit account id, Environment, Webhook token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Anchor" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/anchor/manifest.yaml` |
| Connect Breet: App id, App secret, Withdrawal PIN, Environment, Webhook secret, Unit of bank withdrawal amounts | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Breet" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/breet/manifest.yaml` |
| Connect Brevo: API key | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Brevo" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/brevo/manifest.yaml` |
| Connect Dojah: App ID, Secret key, Use the sandbox | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Dojah" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/dojah/manifest.yaml` |
| Connect Flutterwave: Secret key, Webhook secret hash | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Flutterwave" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/flutterwave/manifest.yaml` |
| Connect Gmail: Service account key, Mailbox to act as, OAuth client id, OAuth client secret, OAuth refresh token, Scopes for service accounts, Mailbox in API paths | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Gmail" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/gmail/manifest.yaml` |
| Connect Google Sheets: Service account key, Workspace user to act as, OAuth client id, OAuth client secret, OAuth refresh token, Scopes for service accounts | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Google Sheets" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/googlesheets/manifest.yaml` |
| Connect Interswitch: Client ID, Secret key, Payout wallet ID, Payout wallet PIN, Merchant code, Webhook secret key, Environment | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Interswitch" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/interswitch/manifest.yaml` |
| Connect iswallet: API key, Webhook signing secret, Wallets this connection may use, Shared client | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect iswallet" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/iswallet/manifest.yaml` |
| Connect Lenco: API token, Default account id, Environment | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Lenco" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/lenco/manifest.yaml` |
| Connect Mailchimp: API key, Mailchimp account | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Mailchimp" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/mailchimp/manifest.yaml` |
| Connect Moniepoint (Monnify): API key, Secret key, Contract code, Disbursement wallet account number, Environment | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect moniepoint" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/moniepoint/manifest.yaml` |
| Connect Moniepoint POS terminals: API client ID, API client secret, Webhook secret, Environment | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Moniepoint POS terminals" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/moniepointpos/manifest.yaml` |
| Connect Mono: Secret key, Webhook secret | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Mono" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/mono/manifest.yaml` |
| Connect M-Pesa (Daraja): Daraja app consumer key, Daraja app consumer secret, Environment, Business short code, Lipa na M-Pesa Online passkey, B2C short code, API operator, Security credential, Initiator password, if Taskiem should encrypt it, Safaricom's public key certificate, Taskiem trigger base URL, Callback token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect mpesa" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/mpesa/manifest.yaml` |
| Connect MTN MoMo: API user, API key, Collection product subscription key, Disbursement product subscription key, Remittance product subscription key, API user for Collection, if not api_user, Its API key, API user for Disbursement, if not api_user, API user for Remittance, if not api_user, Environment, X-Target-Environment, Default currency, Taskiem trigger base URL, Taskiem environment of the callbacks, This connection's name, Callback token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect MTN MoMo" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/mtnmomo/manifest.yaml` |
| Connect MySQL: Host, Port, Database, User, Password, SSL mode, CA certificate | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect MySQL" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/mysql/manifest.yaml` |
| Connect OPay: Merchant id, Public key, Secret key, Environment, Default callback URL for refunds | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect OPay" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/opay/manifest.yaml` |
| Connect OPay Business (terminals): Business ID, Client auth key, OPay's public key, Your business's private key, Branch ID, Sub-scene for payment requests | Action | Connections, New connection | Taskiem chat, the connect link, then Open the page to make the key pair | Type "connect opay business" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/opaybusiness/manifest.yaml` |
| Connect Payrolla: API key, Signing secret of a webhook you made yourself in Payrolla | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Payrolla" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/payrolla/manifest.yaml` |
| Connect Paystack: Secret key, Bank for customers' account numbers | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Paystack" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/paystack/manifest.yaml` |
| Connect PostgreSQL: Host, Port, Database, User, Password, SSL mode | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect PostgreSQL" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/postgres/manifest.yaml` |
| Connect Prembly: Secret key, Webhook token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Prembly" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/prembly/manifest.yaml` |
| Connect QuickBooks: sign in to it, your company or a practice one | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect QuickBooks" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/quickbooks/manifest.yaml` |
| Connect Remita: RemitaConnect secret key, Remita merchant id, Remita API key, Default service type id for invoices, Account to pay transfers from, Its bank code, Its account name, Environment, Callback token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Remita" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/remita/manifest.yaml` |
| Connect Resend: API key | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Resend" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/resend/manifest.yaml` |
| Connect Amazon S3: Access key ID, Secret access key, Session token, Region, Default bucket, Endpoint host for an S3-compatible store, Endpoint port, Path-style addressing on AWS | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Amazon S3" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/s3/manifest.yaml` |
| Connect SFTP: Host, Port, Username, Password, Private key, Private key passphrase, Server host key | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect SFTP" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/sftp/manifest.yaml` |
| Connect Slack: Bot token, Signing secret, Workspace ID, Workspace name | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Slack" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/slack/manifest.yaml` |
| Connect Telegram: Bot token, Webhook secret token | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Telegram" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/telegram/manifest.yaml` |
| Connect Termii: API key, Default sender ID | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Termii" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/termii/manifest.yaml` |
| Connect WhatsApp: System user access token, Business phone number ID, App secret, Verify token, WhatsApp Business Account ID | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect WhatsApp" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/whatsapp/manifest.yaml` |
| Connect Xenibase: API token, Project ID, Organisation ID, Xenibase server URL, Project secret key, Data API URL | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Xenibase" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/xenibase/manifest.yaml` |
| Connect Youverify: API secret key, Environment | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Youverify" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/youverify/manifest.yaml` |
| Connect Zoho Books: sign in to it, then Zoho data centre, Organisation ID, Organisation | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Zoho Books" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/zohobooks/manifest.yaml` |
| Connect Zoho CRM: sign in to it, then Zoho data centre | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Zoho CRM" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/zohocrm/manifest.yaml` |
| Connect Zoho Mail: sign in to it, then Zoho data centre, Mail account ID, Mailbox, Zoho Mail server | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Zoho Mail" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/zohomail/manifest.yaml` |
| Connect Facebook Messenger: sign in to it | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Facebook Messenger" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/meta/messenger.yaml` |
| Connect Instagram: sign in to it | Action | Connections, New connection | Taskiem chat, the connect link | Type "connect Instagram" | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api:POST /v1/connections` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `connectors/meta/instagram.yaml` |
| Where each service takes Taskiem's address, and what proves its news | Screen | Connections, Webhook for the money log | No | No | `building/connect-each-service.md` | Written | `route:/connections` `connectors/paystack/manifest.yaml` |
| That is your public key, a test key for a live account, or not a key at all | Message | Connections, New connection | Taskiem chat, the connect link | The form the link opens | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `api/admin.go` |
| Some services cannot be connected until signing in to them is on | Message | Connections, New connection | Taskiem chat, the connect link | The form the link opens | `building/connect-each-service.md` | Written | `web:pages/Connections#NewConnection` `web/src/lib/connections.ts` |

## Build with AI

Describing a job in your own words and getting a draft to check.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |

## Start from a template

The ready-made workflows, what each needs, and setting one up.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |

## Before it can run

What a workflow still needs, and settling each thing without leaving it.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what a workflow still needs | Screen | The workflow, Before it can run | No | After "yes" to a draft, or type "publish" and its name | `building/before-it-can-run.md` | Written | `web:pages/Readiness#ValueFix` `api:POST /v1/readiness` `web:pages/Editor#Editor` `api/chat_publish.go` |
| Connect the service it needs | Action | The workflow, Before it can run, Connect | Taskiem chat, the connect link | Type "connect" and the service's name | `building/before-it-can-run.md` | Written | `web:pages/Readiness#ValueFix` `api:POST /v1/readiness` `web:pages/Connections#NewConnection` `api/connect_links.go` `phone:chat/connect#ConnectSheet` |
| Fill in a value it needs | Action | The workflow, Before it can run | No | Reply to the question | `building/before-it-can-run.md` | Written | `web:pages/Readiness#ValueFix` `api:POST /v1/readiness` `api:PUT /v1/variables/{env}/{name}` `api:PUT /v1/secrets/{env}/{name}` `api/chat_publish.go` |
| Make the table it needs | Action | The workflow, Before it can run, Make it | No | Reply "yes" | `building/before-it-can-run.md` | Written | `web:pages/Readiness#ValueFix` `api:POST /v1/readiness` `api:POST /v1/tables` `api/chat_publish.go` |
| Give someone the role it needs | Action | The workflow, Before it can run | No | No | `building/before-it-can-run.md` | Written | `web:pages/Readiness#RoleFix` |
| See what is worth doing but not needed (Worth doing) | Screen | Build with AI, Worth doing; the workflow, beside what is needed | No | No | `building/before-it-can-run.md` | Written | `web:pages/Readiness#ValueFix` `api:POST /v1/readiness` |
| Add a private value it needs | Action | The workflow, Before it can run | No | No | `building/before-it-can-run.md` | Written | `web:pages/Readiness#ValueFix` `api:PUT /v1/secrets/{env}/{name}` |
| Save something it reads (Open Saved) | Action | The workflow, Before it can run | No | No | `building/before-it-can-run.md` | Written | `web/src/pages/Readiness.tsx` |
| Allow a web address it calls (Open Settings) | Action | The workflow, Before it can run | No | No | `building/before-it-can-run.md` | Written | `web/src/pages/Readiness.tsx` `api/readiness.go` |

## Publish a workflow

Making a draft live, going back to a version, running it in more than one place, and turning it off.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Publish | Action | The workflow | No | Type "publish" and the workflow's name | `building/publish-a-workflow.md` | Written | `web:pages/Editor#Editor` `api:POST /v1/workflows/{wf}/versions/{v}/publish` `api/chat_publish.go` |
| See what changed since the version before | Action | The workflow, What changed in version | No | No | `building/publish-a-workflow.md` | Written | `web:pages/Editor#Editor` |
| Open an earlier version | Action | The workflow, the version picker | No | No | `building/publish-a-workflow.md` | Written | `web:pages/Editor#Editor` |
| Bring this version back | Action | The workflow, on an earlier version | No | No | `building/publish-a-workflow.md` | Written | `web:pages/Editor#Editor` |
| Choose what to do when another workflow already has the same storefront form | Action | The workflow, when you publish | No | No | `building/publish-a-workflow.md` | Written | `web:pages/Editor#Editor` |
| Publish anyway, or Not now, when there is something to know first | Action | The workflow, when you publish | No | `publish` and its name, then yes or no | `building/publish-a-workflow.md` | Written | `web:pages/Editor#Editor` `api/chat_publish.go` |
| See that a version waits for a second person | Screen | The workflow | No | No | `building/publish-a-workflow.md` | Written | `web:pages/Editor#Editor` |
| Publish someone else's version (Publishing to review, Publish) | Action | Approvals, Publishing to review | No | No | `building/publish-a-workflow.md` | Written | `route:/approvals` `api:POST /v1/workflows/{wf}/versions/{v}/publish/approve` |
| Reject someone else's version | Action | Approvals, Publishing to review | No | No | `building/publish-a-workflow.md` | Written | `route:/approvals` `api:POST /v1/workflows/{wf}/versions/{v}/publish/reject` |
| You cannot approve your own version, even when nobody else can | Limit | Approvals, Publishing to review | No | No | `building/publish-a-workflow.md` | Written | `route:/approvals` `api:POST /v1/workflows/{wf}/versions/{v}/publish/approve` |
| See which version runs in each environment | Action | The workflow's Settings tab, Deployments | No | No | `building/publish-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` |
| Promote a version from one environment to the next | Action | The workflow's Settings tab, Deployments | No | No | `building/publish-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` `api:POST /v1/workflows/{wf}/promote` |
| Waits for Promote (published, and prod does not run it yet) | Screen | The workflow, beside its name | No | No | `building/publish-a-workflow.md` | Written | `web/src/lib/lists.ts` |
| Turn a workflow off | Action | No | No | Type "stop" and the workflow's name | `building/publish-a-workflow.md` | Written | `api:DELETE /v1/workflows/{wf}/deployments/{env}` `api/chat_office_do.go` |
| Description | Setting | The workflow's Settings tab | No | No | `building/publish-a-workflow.md` | Written | `web:pages/Editor#SettingsTab` |
| Who can start it | Setting | The workflow's Settings tab | No | No | `building/publish-a-workflow.md` | Written | `web:forms/RolePicker#StartRolesPicker` `web:pages/Editor#SettingsTab` |
| An old version cannot be published as it is: it is brought back as a draft first | Limit | The workflow, Publish | No | No | `building/publish-a-workflow.md` | Written | `api/workflows.go` |
| A start by someone without the role is refused | Limit | The workflow, Start run | No | Type "run" and the workflow's name | `building/publish-a-workflow.md` | Written | `api/start_roles.go` |

## How long runs may take and are kept

The Advanced settings for every run of a workflow.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Run timeout (no limit to start with) | Setting | The workflow's Settings tab, with the technical parts on | No | No | `building/run-settings.md` | Written | `web:pages/Editor#SettingsTab` |
| Retention after the run ends (the business's own, or 90 days, and never more than the plan) | Setting | The workflow's Settings tab, with the technical parts on | No | No | `building/run-settings.md` | Written | `web:pages/Editor#SettingsTab` |
| Concurrency key | Setting | The workflow's Settings tab, with the technical parts on | No | No | `building/run-settings.md` | Written | `web:pages/Editor#SettingsTab` |
| Max concurrent runs (all the workflow's runs together) | Setting | The workflow's Settings tab, with the technical parts on | No | No | `building/run-settings.md` | Written | `web:pages/Editor#SettingsTab` |
| Inputs schema (what it asks for when started) | Setting | The workflow's Settings tab, with the technical parts on | No | No | `building/run-settings.md` | Written | `web:pages/Editor#SettingsTab` |
| What it gives back | Setting | The workflow's Settings tab, with the technical parts on | No | No | `building/run-settings.md` | Written | `web:pages/Editor#SettingsTab` |
| How long your plan keeps a finished run's history | Limit | The workflow's Settings tab, with the technical parts on | No | No | `building/run-settings.md` | Written | `engine/runtime/limits.go` |
| History is kept at least one day | Limit | The workflow's Settings tab, with the technical parts on | No | No | `building/run-settings.md` | Written | `engine/wdcheck/wdcheck.go` |

## Start a workflow yourself

Running a workflow by hand and testing it with made-up data.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Start a run | Action | The workflow, Start run; or its Runs tab, Start a run | Taskiem chat, type "run" and its name | Type "run" and the workflow's name, then "yes" | `building/start-a-run.md` | Written | `web:pages/Editor#StartRun` `api:POST /v1/workflows/{wf}/runs` `chat:auto.run` `phone:chat/made_tools#MadeToolSheet` |
| Environment | Setting | Start a run, with Advanced on | No | No | `building/start-a-run.md` | Written | `web:pages/Editor#StartRun` |
| Fill in what it asks for | Setting | Start a run | Reply to each question in the chat, or a tool's sheet | Reply to each question (only those that must be filled) | `building/start-a-run.md` | Written | `web:pages/Editor#StartRun` `web:forms/FormView#FormField` `web:forms/SchemaForm#SchemaField` `phone:chat/made_tools#_SchemaForm` |
| Advanced: enter JSON | Setting | Start a run, with Advanced on | No | No | `building/start-a-run.md` | Written | `web:pages/Editor#StartRun` |
| Start a workflow by scanning a code | Action | No | Hold the Taskiem icon on your phone, Scan a code, What this code starts | No | `building/start-a-run.md` | Written | `phone:chat/scan_start#ScanOffersScreen` `mobile/lib/app/shortcuts.dart` `api:POST /v1/workflows/{wf}/runs` |
| Test workflow | Action | The workflow, Test workflow | No | No | `building/start-a-run.md` | Written | `web:pages/Editor#Editor` `api:POST /v1/workflows/{wf}/try` |
| Clear the test's results | Action | The workflow, the test's banner | No | No | `building/start-a-run.md` | Written | `web:pages/Editor#Editor` |
| How many runs a day, and a month, your plan allows (no limit unless one was set) | Limit | When a start is refused | When a start is refused in the chat | When a start is refused | `building/start-a-run.md` | Written | `engine/runtime/limits.go` `api:POST /v1/workflows/{wf}/runs` |
| How many runs may go at once on your plan (more wait their turn) | Limit | Activity, queued runs | No | No | `building/start-a-run.md` | Written | `engine/runtime/limits.go` `route:/runs` |
| Be told in chat when a run you started there ends | Message | Chat, Taskiem | In the chat with Taskiem | Comes by itself | `building/start-a-run.md` | Written | `chat:auto.run` |
| Read words into a tool's form | Action | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | Type "/" and the tool, then the words | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/{command}/read` `api/tools_read.go` |
| Start a tool you made | Action | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | Type "/" and the tool's word | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `web:pages/MadeToolSheet#ToolPage` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/{command}/start` `api/tools_chat.go` |
| Say yes before a tool that changes something runs | Action | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | Reply "yes" | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/{command}/confirm` |
| A tool waits ten minutes for your yes | Limit | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | No | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/{command}/confirm` |
| Send a photo, signature or file to a tool | Action | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | A photo or a place: send it when asked. A code: type it. A signature: no | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `web:forms/DeviceField#DeviceField` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/{command}/files` `api/tools_device_chat.go` |
| At most 10 files sent for a tool and not used yet | Limit | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | No | `chat/your-own-tools.md` | Written | `api:POST /v1/tools/{command}/files` `engine/forms/toolinputs.go` |
| Press a button on a tool's answer | Action | Taskiem chat, a tool's answer | Taskiem chat, a tool's answer | Tap the button | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `api:POST /v1/tools/buttons/{button}` `api/tools_buttons.go` |
| Make a tool always ask yes before it runs | Setting | Taskiem chat, a tool's sheet | Taskiem chat, a tool's sheet | No | `chat/your-own-tools.md` | Written | `web:pages/MadeToolSheet#MadeToolSheet` `phone:chat/made_tools#MadeToolSheet` `api:PUT /v1/tools/{command}/settings` |

## See what ran

Every run of every workflow, and finding one.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what ran and how each ended | Screen | Activity | Today, Activity and Jobs this week (open the web) | Type "status", or "open activity" | `building/activity.md` | Written | `route:/runs` `web:pages/Runs#Runs` `chat:auto.status` `phone:chat/today_tab#TodayTab` |
| See what failed today | Action | Activity | Today, Activity (opens the web) | Type "what failed" | `building/activity.md` | Written | `route:/runs` `web:pages/Runs#Runs` `chat:auto.status` `phone:chat/today_tab#TodayTab` |
| Search runs | Action | Activity | No | No | `building/activity.md` | Written | `route:/runs` `web:pages/Runs#Runs` |
| Show by status: running, waiting, queued, needs checking, completed, failed, cancelled | Setting | Activity | No | No | `building/activity.md` | Written | `route:/runs` `web:pages/Runs#Runs` |
| Show by workflow | Setting | Activity, More filters | No | No | `building/activity.md` | Written | `route:/runs` `web:pages/Runs#Runs` |
| Show by environment | Setting | Activity, More filters | No | No | `building/activity.md` | Written | `route:/runs` `web:pages/Runs#Runs` |
| Find by order or payment reference | Setting | Activity, More filters | No | No | `building/activity.md` | Written | `route:/runs` `web:pages/Runs#Runs` |
| Started from, and to | Setting | Activity, More filters | No | No | `building/activity.md` | Written | `route:/runs` `web:pages/Runs#Runs` |
| Clear filters | Action | Activity | No | No | `building/activity.md` | Written | `route:/runs` `web:pages/Runs#Runs` |
| Load older runs (50 at a time) | Action | Activity | No | No | `building/activity.md` | Written | `route:/runs` `web:pages/Runs#Runs` |
| See one workflow's last 50 runs | Screen | The workflow's Runs tab | No | No | `building/activity.md` | Written | `web:pages/Editor#Editor` |
| Pick a workflow to start, when nothing has run | Action | Activity | No | No | `building/activity.md` | Written | `web:pages/Runs#Runs` |

## Look into one run

What each step did, stopping a run, and settling a step that nobody is sure about.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what each step did, on the canvas or as a timeline | Screen | A run | Today, Activity (opens the web) | No | `building/one-run.md` | Written | `route:/runs/:id` `web:pages/Run#RunPage` |
| See the answers a form gave a run | Screen | A run, Form answers | No | No | `building/one-run.md` | Written | `route:/runs/:id` `web:pages/Run#RunPage` |
| See the saved things a run read | Screen | A run | No | No | `building/one-run.md` | Written | `route:/runs/:id` `web:pages/Run#RunPage` |
| See who or what started it, and the runs it started | Screen | A run | No | No | `building/one-run.md` | Written | `route:/runs/:id` `web:pages/Run#RunPage` |
| See the keys and connections a run used | Screen | A run | No | No | `building/one-run.md` | Written | `route:/runs/:id` `web:pages/Run#RunPage` |
| See every event of a run | Screen | A run, All events | No | No | `building/one-run.md` | Written | `route:/runs/:id` `web:pages/Run#RunPage` |
| Reveal personal data in a run (it is recorded) | Action | A run, Reveal personal data | No | No | `building/one-run.md` | Written | `route:/runs/:id` `web:pages/Run#RunPage` |
| Looking at the same run's personal data again within 10 minutes is recorded once (the details show until the tick comes off) | Limit | A run, Reveal personal data | No | No | `building/one-run.md` | Written | `route:/runs/:id` `web:pages/Run#RunPage` `api/runs.go` |
| Cancel and reverse a run | Action | A run, Cancel run | No | No | `building/one-run.md` | Written | `web:pages/Run#CancelRun` `api:POST /v1/runs/{run}/cancel` |
| Cancel a run without reversing it | Action | A run, Cancel run | No | No | `building/one-run.md` | Written | `web:pages/Run#CancelRun` `api:POST /v1/runs/{run}/cancel` |
| Settle a step nobody is sure about: it happened, record it and go on | Action | A run, Resolve | No | No | `building/one-run.md` | Written | `web:pages/Run#Resolve` `api:POST /v1/runs/{run}/steps/{step}/resolve` |
| Settle a step nobody is sure about: it did not happen, send it again (tick I checked with the service that this did not happen) | Action | A run, Resolve | No | No | `building/one-run.md` | Written | `web:pages/Run#Resolve` `api:POST /v1/runs/{run}/steps/{step}/resolve` |
| Settle a step nobody is sure about: mark the step as failed | Action | A run, Resolve | No | No | `building/one-run.md` | Written | `web:pages/Run#Resolve` `api:POST /v1/runs/{run}/steps/{step}/resolve` |
| What the next steps need (boxes, or Output to record), and Note (required) | Setting | A run, Resolve | No | No | `building/one-run.md` | Written | `web:pages/Run#Resolve` `web:pages/Run#ParkedFieldBox` |
| What the service shows (what really happened to a step that needs checking) | Setting | A run, Resolve | No | No | `building/one-run.md` | Written | `web:pages/Run#Resolve` |
| See the run it resumed from, and the run that resumed it | Screen | A run | No | No | `building/one-run.md` | Written | `web:pages/Run#RunPage` |

## Let the AI repair a failed run

The fix Taskiem proposes when a run fails, and what you can do with it.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See why a run failed, and the fix proposed | Screen | A run, Proposed fix | No | No | `building/repair-a-failed-run.md` | Written | `web:pages/Run#RunPage` `web/src/pages/RepairPanel.tsx` |
| Accept: publish and resume | Action | A run, Proposed fix | No | No | `building/repair-a-failed-run.md` | Written | `web:pages/Run#RunPage` `web/src/pages/RepairPanel.tsx` `api:POST /v1/repairs/{id}/accept` |
| Retry from the failed step | Action | A run, Proposed fix | No | No | `building/repair-a-failed-run.md` | Written | `web:pages/Run#RunPage` `web/src/pages/RepairPanel.tsx` `api:POST /v1/repairs/{id}/accept` |
| Resume now, once the fix is promoted | Action | A run, Proposed fix | No | No | `building/repair-a-failed-run.md` | Written | `web:pages/Run#RunPage` `web/src/pages/RepairPanel.tsx` `api:POST /v1/repairs/{id}/accept` |
| Dismiss a proposed fix | Action | A run, Proposed fix | No | No | `building/repair-a-failed-run.md` | Written | `web:pages/Run#RunPage` `web/src/pages/RepairPanel.tsx` `api:POST /v1/repairs/{id}/dismiss` |
| Turn AI repair of failed runs on or off (on to start with) | Setting | Settings, Secrets & settings, Fixes for failed runs | No | No | `building/repair-a-failed-run.md` | Written | `web:pages/Settings#AIRepairSwitch` `api:PUT /v1/repairs/settings` `docs/ai.md` |
| See how a proposed fix stands (fix ready, needs you, no fix found, waiting for approval, not running yet, went on, no longer fits) | Screen | A run, Proposed fix | No | No | `building/repair-a-failed-run.md` | Written | `web/src/pages/RepairPanel.tsx` |
| See how a fix was checked: the practice run and the tests | Screen | A run, Proposed fix, How it was checked | No | No | `building/repair-a-failed-run.md` | Written | `web/src/pages/RepairPanel.tsx` |
| A second failed run of the same version and reason shows a line with a link to the first run, not a fix of its own | Limit | A run | No | No | `building/repair-a-failed-run.md` | Written | `api/repair.go` |

## The dashboard

How well your workflows are running, in figures.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Environment | Setting | Dashboard | No | No | `building/dashboard.md` | Written | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Period: 24 hours, 7, 30 or 90 days | Setting | Dashboard | Today, Jobs this week (always 7 days) | No | `building/dashboard.md` | Written | `route:/dashboard` `web:pages/Dashboard#Dashboard` `phone:chat/today_tab#TodayTab` |
| Success rate | Screen | Dashboard | No | No | `building/dashboard.md` | Written | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Runs, and runs per day | Screen | Dashboard | Today, Jobs this week | No | `building/dashboard.md` | Written | `route:/dashboard` `web:pages/Dashboard#Dashboard` `phone:chat/today_tab#TodayTab` |
| How long runs take (Usually done in) | Screen | Dashboard | No | No | `building/dashboard.md` | Written | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Needs checking | Screen | Dashboard | No | No | `building/dashboard.md` | Written | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Approvals waiting | Screen | Dashboard | No | No | `building/dashboard.md` | Written | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Failing steps, and failing services | Screen | Dashboard | No | No | `building/dashboard.md` | Written | `route:/dashboard` `web:pages/Dashboard#Dashboard` |
| Workflows, each with its runs | Screen | Dashboard | No | No | `building/dashboard.md` | Written | `route:/dashboard` `web:pages/Dashboard#Dashboard` |

## Approve or reject

Deciding what waits for you, and what may be asked of you first.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what waits for your approval | Screen | Approvals | Today, Needs you | Type "approvals" | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/today_tab#TodayTab` `chat:staff.approvals` `api/whatsapp_approvals.go` |
| Approve | Action | Approvals; the Needs your OK card and the approval card in Taskiem chat | Today, Needs you, Approve; or the card in Taskiem chat | Tap Approve | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` `web:pages/ChatAlerts#ApproveSheet` `web/src/pages/ChatApprovalCard.tsx` `mobile/lib/chat/approval_card.dart` `api/whatsapp_approvals.go` |
| Reject | Action | Approvals; the Needs your OK card (Decline) and the approval card in Taskiem chat | The card in Taskiem chat, Decline or Reject; not on Today | Tap Reject | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` `web:pages/ChatAlerts#ApproveSheet` `web/src/pages/ChatApprovalCard.tsx` `mobile/lib/chat/approval_card.dart` `api/whatsapp_approvals.go` |
| Comment (optional) | Setting | Approvals | The approve sheet, A comment | No | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` |
| A comment is at most 500 characters | Limit | Approvals | No: the box takes more, only 500 are kept | No | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` |
| Confirm with your passkey | Action | Approvals | The approve sheet | The link sent to confirm it on the web | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` `api/whatsapp_approvals.go` |
| Confirm with a code from your authenticator app | Action | Approvals | The approve sheet, Use a code from your authenticator instead | The link sent to confirm it on the web | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` `api/whatsapp_approvals.go` |
| Confirm with your WhatsApp PIN | Action | No | No | WhatsApp's PIN form after you tap Approve | `building/approvals.md` | Written | `api/whatsapp_pin.go` `api/whatsapp_flows.go` |
| See a warning that it is the First payment to this account | Screen | Approvals | Today, Needs you ("first payment to them"); the approve sheet; the card in the Taskiem chat | In the message, First payment to this account | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` |
| See that you are the only approver | Screen | Approvals | The card in Taskiem chat, Only you can approve | In the approval's message | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `mobile/lib/chat/approval_card.dart` |
| See which level it is at, and until when it waits | Screen | Approvals | The approve sheet | In the approval's message | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `phone:chat/approve#ApproveSheet` `api/whatsapp_approvals.go` |
| Open the run an approval belongs to | Action | Approvals | No | No | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` |
| You cannot approve a run you started or made, unless nobody else can | Limit | Approvals | When you tap Approve | When you tap Approve | `building/approvals.md` | Written | `route:/approvals` `web:pages/Approvals#Decide` `api:POST /v1/approvals/{run}/{step}` `api/whatsapp_approvals.go` |
| Five wrong PINs in 15 minutes stop the PIN for 15 minutes | Limit | No | No | WhatsApp's PIN form | `building/approvals.md` | Written | `api/whatsapp_pin.go` |
| The link to confirm an approval on the web lasts 10 minutes | Limit | No | No | In the message | `building/approvals.md` | Written | `whatsapp:taskiem_stepup_link` |
| An approval waits for you: in the bell | Message | The bell | No | No | `building/approvals.md` | Written | `bell:api/whatsapp_approvals#waQueueApproval` `api/whatsapp_approvals.go` |
| An approval waits for you: on your phone or in the browser | Message | The phone notification, in the browser | The phone notification | No | `building/approvals.md` | Written | `push:approvals` `engine/push/push.go` |
| An approval waits for you: on WhatsApp, with Approve and Reject | Message | No | No | WhatsApp message to each approver | `building/approvals.md` | Written | `whatsapp:taskiem_approval_request` `api/whatsapp_approvals.go` |
| An approval waits for you: on Telegram or Slack, with buttons | Message | No | No | Telegram or Slack message to each approver | `building/approvals.md` | Written | `api/telegram.go` `api/slack.go` |
| The link to confirm a decision with your passkey or code | Message | No | No | WhatsApp message to the approver | `building/approvals.md` | Written | `whatsapp:taskiem_stepup_link` |
| Only the people with the role named under a request may answer it | Limit | Approvals, For the ... role | The cards show only what you may see | When you type approvals | `building/approvals.md` | Written | `route:/approvals` `api:POST /v1/approvals/{run}/{step}` `engine/access/access.go` |
| A sentence stands in place of the buttons when a request is not yours to answer | Screen | Approvals | No, it is refused after you tap | No, it is refused after you tap | `building/approvals.md` | Written | `web:pages/Approvals#Decide` `api/approvals.go` |
| What happens when nobody answers in time | Limit | Approvals, Waits until | No | In the message, This request expires, or These buttons work until | `building/approvals.md` | Written | `engine/decide/decide.go` `api/approvals.go` |
| Buttons in a chat message work for 24 hours at most, and once | Limit | No | No | The message | `building/approvals.md` | Written | `api/whatsapp_approvals.go` |
| Typing approvals shows up to 3, the oldest first | Limit | No | No | Type "approvals" | `building/approvals.md` | Written | `api/whatsapp_approvals.go` |
| Needs you shows up to 5 approvals, and See all approvals opens the web | Screen | No | Today, Needs you | No | `building/approvals.md` | Written | `phone:chat/today_tab#TodayTab` |
| The others who were asked are told it was answered | Message | No | No | "Approved by ..." or "Rejected by ..." to each other approver | `building/approvals.md` | Written | `api/whatsapp_approvals.go` `engine/lang/messages/en.json` |
| The one who asked is told their run finished, or was refused, by whom and why | Message | The bell | No | No | `building/approvals.md` | Written | `engine/alerts/people.go` |
| Five wrong authenticator codes in 15 minutes stop codes for 15 minutes | Limit | Approvals | The approve sheet | No | `building/approvals.md` | Written | `api/governance.go` |

## Let someone approve for you

Handing your approvals to a colleague for a while.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Delegate your approvals to a colleague | Action | Approvals, Delegations, Delegate | No | No | `building/hand-over-approvals.md` | Written | `route:/approvals` `api:POST /v1/delegations` `web:pages/Approvals#Delegations` |
| The roles you hand over | Setting | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | Written | `route:/approvals` `api:POST /v1/delegations` |
| Ends | Setting | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | Written | `route:/approvals` `api:POST /v1/delegations` |
| Reason | Setting | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | Written | `route:/approvals` `api:POST /v1/delegations` |
| Revoke a delegation | Action | Approvals, Delegations, Revoke (the one who gave it, an owner or an admin) | No | No | `building/hand-over-approvals.md` | Written | `route:/approvals` `api:DELETE /v1/delegations/{id}` |
| A delegation lasts at most 90 days | Limit | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | Written | `route:/approvals` `api:POST /v1/delegations` `api/governance.go` |
| The colleague's email | Setting | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | Written | `route:/approvals` `api:POST /v1/delegations` |
| See the delegations you gave and were given (owner and admin: everybody's) | Screen | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | Written | `route:/approvals` `web/src/pages/Approvals.tsx` `api/governance.go` |
| Answer in a colleague's place, Covering for | Action | Approvals | Today, Needs you; the card in Taskiem chat (not marked) | Type "approvals" | `building/hand-over-approvals.md` | Written | `web:pages/Approvals#Decide` `api/approvals.go` |
| Only somebody with the Approver role (or an owner) can hand over or cover | Limit | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | Written | `api:POST /v1/delegations` `api/server.go` `api/approvals.go` |
| An owner's or admin's role cannot be handed over | Limit | Approvals, Delegations | No | No | `building/hand-over-approvals.md` | Written | `api/governance.go` |
| You and the one who covers for you count as one person | Limit | Approvals | When you tap | When you tap | `building/hand-over-approvals.md` | Written | `engine/runtime/approvals.go` |
| The colleague is told that approvals were handed to them | Message | The bell | No | WhatsApp or Telegram, else email, as they chose | `building/hand-over-approvals.md` | Written | `api/governance.go` |

## Approval policies

Rules on who must approve what, by amount and by role.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See each policy: the version in use and one that waits | Screen | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` |
| Save a policy version | Action | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` `api:PUT /v1/policies/{name}` |
| Name | Setting | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` |
| Policy (JSON): levels, roles, amounts, and what proof is asked | Setting | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` |
| The proof an approver must give: WhatsApp PIN, authenticator code or passkey | Setting | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` `api/whatsapp_pin.go` |
| Edit as new version | Action | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` |
| Approve a colleague's policy version | Action | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` `api:POST /v1/policies/{name}/versions/{v}/approve` |
| Reject a colleague's policy version | Action | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` `api:POST /v1/policies/{name}/versions/{v}/reject` `web:reviews#RejectReason` |
| How many people must agree at a level (count) | Setting | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` `engine/policy/policy.go` |
| How long a request may wait, and what happens then (timeout, on_timeout) | Setting | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` `engine/policy/policy.go` `engine/decide/decide.go` |
| Who may not agree: the one who asked, one person at two levels, the only approver (constraints) | Setting | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` `engine/policy/policy.go` `engine/runtime/approvals.go` |
| A run keeps the policy version it started with | Limit | Approval policies | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` `engine/decide/decide.go` |
| Whoever saved a policy version cannot approve it | Limit | Approval policies | No | No | `building/approval-policies.md` | Written | `api:POST /v1/policies/{name}/versions/{v}/approve` |
| A workflow that names a policy with no active version cannot be published | Limit | The workflow, Publish | No | No | `building/approval-policies.md` | Written | `engine/policy/policy.go` `api/workflows.go` |
| Delete a policy, or see its old versions | Action | No | No | No | `building/approval-policies.md` | Written | `route:/policies` `web:pages/Policies#Policies` |
| The second person and the author are told about a policy that waits | Message | The bell | No | WhatsApp or Telegram, else email, as they chose | `building/approval-policies.md` | Written | `api/governance.go` `api/second_person.go` |
| Warnings on saving: a role nobody holds, no last rule | Limit | Approval policies | No | No | `building/approval-policies.md` | Written | `api/governance.go` `engine/policy/policy.go` |

## Rules on changes

When a second person must agree to a change, whether AI steps may run, and how long history is kept.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Publishing a workflow needs a second publisher, in every environment | Setting | Secrets & settings | No | No | `building/two-person-rules.md` | Written | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| Publishing needs a second publisher only in these environments | Setting | Secrets & settings | No | No | `building/two-person-rules.md` | Written | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| A new approval policy version needs a second person | Setting | Secrets & settings | No | No | `building/two-person-rules.md` | Written | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| Let workflows ask the AI model | Setting | Secrets & settings | No | No | `building/two-person-rules.md` | Written | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| Retention (how long a finished run's history is kept, 90 days to start with) | Setting | Secrets & settings | No | No | `building/two-person-rules.md` | Written | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| Only the owner can change these rules | Limit | Secrets & settings | No | No | `building/two-person-rules.md` | Written | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| A version waits for a second person after Publish | Screen | The workflow, Publish | No | A tool you publish in chat says it waits | `building/two-person-rules.md` | Written | `web/src/pages/Editor.tsx` `api/chat_publish.go` |
| Tell the second person that something waits | Message | No | No | No | `building/two-person-rules.md` | Written | `api/workflows.go` `api/governance.go` |
| A plan keeps finished runs at most 7 or 30 days, whatever Retention says | Limit | Secrets & settings, Retention | No | No | `building/two-person-rules.md` | Written | `engine/runtime/limits.go` `engine/runtime/store.go` |

## Alerts

Being told when a run fails, an approval waits too long or a key is about to end.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a channel | Action | Alerts | No | No | `building/alerts.md` | Written | `route:/alerts` `web:pages/Alerts#Alerts` `web:pages/Alerts#AddChannel` `api:POST /v1/alerts/channels` |
| Kind of channel: Email | Setting | Alerts, Channels | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddChannel` |
| Kind of channel: Slack | Setting | Alerts, Channels | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddChannel` |
| Kind of channel: Webhook | Setting | Alerts, Channels | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddChannel` |
| Kind of channel: WhatsApp (members' linked numbers) | Setting | Alerts, Channels | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddChannel` |
| Kind of channel: Telegram (members' linked accounts) | Setting | Alerts, Channels | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddChannel` |
| Channel name | Setting | Alerts, Channels | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddChannel` |
| Recipients | Setting | Alerts, Channels | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddChannel` |
| Copy a webhook channel's signing key (shown once) | Action | Alerts, Channels | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddChannel` |
| Send test | Action | Alerts, Channels | No | No | `building/alerts.md` | Written | `route:/alerts` `web:pages/Alerts#Alerts` `api:POST /v1/alerts/channels/{id}/test` |
| Delete a channel | Action | Alerts, Channels | No | No | `building/alerts.md` | Written | `route:/alerts` `web:pages/Alerts#Alerts` `api:DELETE /v1/alerts/channels/{id}` |
| Add a rule | Action | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` `api:POST /v1/alerts/rules` |
| Rule name | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| When: A run fails | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| When: A run takes longer than (1 hour to start with) | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| When: An approval waits longer than (24 hours to start with) | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| When: A step needs reconciliation | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| When: A provider changes its responses | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| When: A credential or API key expires within (7 days to start with) | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| When: The audit log is anchored (email the signed anchor) | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| When: A plan limit is reached (run quota, backlog, ingest rate) | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| When: A fix is proposed for a failed run (AI repair) | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| When: Your own encryption key (BYOK) is unavailable, or works again | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| How long | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| Environment | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| Which channels a rule tells | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `web:pages/Alerts#AddRule` |
| Turn a rule on or off | Setting | Alerts, Rules | No | No | `building/alerts.md` | Written | `route:/alerts` `web:pages/Alerts#Alerts` `api:PUT /v1/alerts/rules/{id}` |
| Delete a rule | Action | Alerts, Rules | No | No | `building/alerts.md` | Written | `route:/alerts` `web:pages/Alerts#Alerts` `api:DELETE /v1/alerts/rules/{id}` |
| See recent alerts, and whether each was delivered | Screen | Alerts, Recent alerts | No | No | `building/alerts.md` | Written | `route:/alerts` `web:pages/Alerts#Alerts` |
| A rule found something: in the bell | Message | The bell | No | No | `building/alerts.md` | Written | `bell:engine/alerts/people#ruleNotice` |
| Something in your setup needs you: in the bell | Message | The bell | No | No | `building/alerts.md` | Written | `bell:engine/alerts/people#setupNotice` |
| An alert on your phone | Message | The phone notification, in the browser | The phone notification | No | `building/alerts.md` | Written | `push:alerts` `engine/push/push.go` |
| A run failed: to the owners, whoever published it and whoever started it | Message | The bell | No | WhatsApp or Telegram, else email, as each person chose | `building/alerts.md` | Written | `bell:engine/alerts/people#outcome` `whatsapp:taskiem_run_failed` |
| A run you started finished: to whoever started it | Message | The bell | No | WhatsApp or Telegram, else email, as they chose | `building/alerts.md` | Written | `bell:engine/alerts/people#outcome` `whatsapp:taskiem_run_completed` |
| A run needs a person to check with the provider: to the owners | Message | The bell | No | WhatsApp or Telegram, else email, as each person chose | `building/alerts.md` | Written | `bell:engine/alerts/people#outcome` `whatsapp:taskiem_needs_reconciliation` |
| An approval has waited too long | Message | The bell | No | WhatsApp message to the people a rule names | `building/alerts.md` | Written | `whatsapp:taskiem_approval_waiting` `bell:engine/alerts/people#ruleNotice` |
| Any other alert (slow runs, keys about to expire, plan limits) | Message | The bell | No | WhatsApp message to the people a rule names | `building/alerts.md` | Written | `whatsapp:taskiem_alert` `bell:engine/alerts/people#ruleNotice` |
| Every channel also gets what Taskiem tells the owners by itself | Limit | Alerts, Channels | No | No | `building/alerts.md` | Written | `engine/alerts/alerts.go` |
| A new rule speaks at once about all that waits too long already | Limit | Alerts, Rules | No | No | `building/alerts.md` | Written | `engine/alerts/alerts.go` |
| Members' emails, for WhatsApp and Telegram | Setting | Alerts, Channels | No | No | `building/alerts.md` | Written | `web/src/pages/Alerts.tsx` |
| Incoming webhook URL, for Slack | Setting | Alerts, Channels | No | No | `building/alerts.md` | Written | `web/src/pages/Alerts.tsx` |
| HTTPS URL, for Webhook | Setting | Alerts, Channels | No | No | `building/alerts.md` | Written | `web/src/pages/Alerts.tsx` |
| 10 test messages, then one every 6 minutes | Limit | Alerts, Send test | No | No | `building/alerts.md` | Written | `api/alerts.go` |

## Reports for an audit

Records of approvals, changes and personal data for a period, to read or download.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Report: Approvals | Screen | Reports | No | No | `building/reports.md` | Written | `route:/reports` `web:pages/Reports#Reports` |
| Report: Failed and reconciled effects | Screen | Reports | No | No | `building/reports.md` | Written | `route:/reports` `web:pages/Reports#Reports` |
| Report: Access to personal data | Screen | Reports | No | No | `building/reports.md` | Written | `route:/reports` `web:pages/Reports#Reports` |
| Report: Workflow changes | Screen | Reports | No | No | `building/reports.md` | Written | `route:/reports` `web:pages/Reports#Reports` |
| Report: Audit chain | Screen | Reports | No | No | `building/reports.md` | Written | `route:/reports` `web:pages/Reports#Reports` |
| Report: Secret use | Screen | Reports | No | No | `building/reports.md` | Written | `route:/reports` `web:pages/Reports#Reports` |
| From, and To (the last 90 days to start with) | Setting | Reports | No | No | `building/reports.md` | Written | `route:/reports` `web:pages/Reports#Reports` |
| Download CSV | Action | Reports | No | No | `building/reports.md` | Written | `route:/reports` `web:pages/Reports#Reports` |
| The Summary at the top of a report | Screen | Reports | No | No | `building/reports.md` | Written | `web/src/pages/Reports.tsx` |
| Looking at a report is written in the audit log | Limit | Reports | No | No | `building/reports.md` | Written | `api/reports.go` |
| What each column of a report means | Screen | Reports | No | No | `building/reports.md` | Written | `api/reports.go` `api/secretreads.go` |

## Connect your services

Linking the banks, messaging and other services your workflows use, and keeping the links working.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what is connected | Screen | Build, Connections | No | No | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` |
| Connect a service by signing in to it | Action | Connections, Connect and the service's name, or New connection | Taskiem chat, the connect link (opens the browser) | Type "connect" and the service's name | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` `api:POST /v1/connections/oauth/start` `api:POST /v1/connect/{token}/oauth` `phone:chat/connect#ConnectSheet` `api/connect_links.go` |
| Connect a service with its keys | Action | Connections, New connection, Check and save | Taskiem chat, the connect link | Type "connect" and the service's name | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` `api:POST /v1/connections` `api:POST /v1/connect/{token}` `phone:chat/connect#ConnectSheet` `api/connect_links.go` `api/whatsapp_flows.go` |
| Service | Setting | Connections, New connection | No | No | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` |
| Which kind? (live or test) | Setting | Connections, New connection | Taskiem chat, the connect link, Which kind? | The form the link opens, Which kind? | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` `phone:chat/connect#ConnectSheet` |
| Name of the connection (main when left empty, then main_2) | Setting | Connections, New connection, More options | No | No | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` |
| Environment (prod or dev) | Setting | Connections, New connection, More options, with Advanced on | No | No | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` |
| Make a key pair for me, and Copy the public key (OPay Business only) | Action | Connections, New connection | No | No | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` |
| Paste details instead (of signing in) | Action | Connections, New connection | No | No | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` |
| Check and save (the service is asked before the keys are kept; OPay, Youverify and Google Sheets cannot be asked) | Action | Connections, New connection | Taskiem chat, the connect link | The form the link opens | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` `api:POST /v1/connections/check` `phone:chat/connect#ConnectSheet` |
| Copy the address to paste into the service (shown once) | Action | Connections, after you connect | Taskiem chat, after you connect | The page the link opens, after you connect | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` `web/src/pages/MadeWebhooks.tsx` `phone:chat/connect#ConnectSheet` |
| Check that a connection still works | Action | Connections, Check | No | No | `building/connections.md` | Written | `route:/connections` `web:pages/Connections#NewConnection` `api:POST /v1/connections/{id}/check` |
| Add a key a connection still misses (Add fields, Set webhook secret) | Action | Connections, a connection's row | No | No | `building/connections.md` | Written | `web:pages/Connections#CompleteConnection` `api:PUT /v1/connections/{id}/credentials` |
| Disconnect a service | Action | Connections, Disconnect | No | No | `building/connections.md` | Written | `web:pages/Connections#Disconnect` `api:DELETE /v1/connections/{id}` |
| Disconnect anyway, when workflows still use it | Action | Connections, Disconnect | No | No | `building/connections.md` | Written | `web:pages/Connections#Disconnect` `api:DELETE /v1/connections/{id}` |
| Copy the Webhook for the money log | Action | Connections, Webhook for the money log | No | No | `building/connections.md` | Written | `route:/connections` |
| Acknowledge a service whose answers have changed (Contract drift) | Action | Connections, Contract drift | No | No | `building/connections.md` | Written | `route:/connections` `api:POST /v1/connector-drift/acknowledge` |
| The page a connect link opens | Screen | The connect link's page | Taskiem chat, the connect link | Tap the link | `building/connections.md` | Written | `route:/c/:token` `web:pages/Connect#ConnectPage` `phone:chat/connect#ConnectSheet` `api/connect_links.go` |
| A connect link works once, and for 15 minutes | Limit | The connect link's page | Taskiem chat, the connect link | In the message with the link | `building/connections.md` | Written | `route:/c/:token` `web:pages/Connect#ConnectPage` `api/connect_links.go` |
| The chat is told once a service is connected | Message | No | Taskiem chat | The message after you connect | `building/connections.md` | Written | `api/connect_links.go` |
| How many connections your plan allows (no plan sets a number today) | Limit | Connections, when you connect one more | No | No | `building/connections.md` | Written | `api:POST /v1/connections` `engine/runtime/limits.go` |
| Change a key in place, or add an optional one later | Action | Connections, Change the key | No | No | `building/connections.md` | Written | `web:pages/Connections#ChangeKey` `api/oauthconnections.go` `web:pages/KeyField#KeyField` |
| Connect again a service you signed in to | Action | Connections, Connect again | No | No | `building/connections.md` | Written | `route:/connections` `api/oauthconnections.go` |
| There are now two connections of one service, and their names | Message | Connections, New connection | No | Type "connect" and a service that is connected already | `building/connections.md` | Written | `web:pages/Connections#NewConnection` `api/connect_links.go` |
| What still uses a connection: live workflows, the shop, invoices, account numbers | Message | Connections, Disconnect | No | No | `building/connections.md` | Written | `web:pages/Connections#Disconnect` `api/oauthconnections.go` |
| Ok, Not checked, Expired and Test: no real money on a connection | Screen | Connections, a connection's row | No | No | `building/connections.md` | Written | `route:/connections` `engine/secrets/connections.go` |
| A connection kept by Taskiem (tables, wallet) cannot be changed or removed | Limit | Connections, a connection's row | No | No | `building/connections.md` | Written | `route:/connections` `api/oauthconnections.go` |
| Paystack must turn on Pay with Transfer (a note on the line) | Message | Connections, a connection's row | No | No | `building/connections.md` | Written | `route:/connections` `engine/lang/messages/en.json` |
| Only the owner can connect or disconnect Payrolla | Limit | Connections | No | Type "connect Payrolla" | `building/connections.md` | Written | `api/oauthconnections.go` |
| A key pasted in the chat is not kept | Message | Chat with Taskiem | Taskiem chat | Any message with a key in it | `building/connections.md` | Written | `engine/lang/messages/en.json` |
| Taskiem support reminds you to connect a service again | Message | The bell | Notifications | Owners and admins, where their notifications go | `building/connections.md` | Written | `api/ops_work.go` |

## Find and install more services

Connectors made by others: installing, upgrading and removing them.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Find a service | Action | Connector catalogue | No | No | `building/connector-catalogue.md` | Written | `route:/catalogue` |
| Install a connector, agreeing to what it may reach | Action | Connector catalogue, Published by other organisations, Available, Install | No | No | `building/connector-catalogue.md` | Written | `route:/catalogue` `web:pages/Catalogue#InstallDialog` `api:POST /v1/catalogue/installs` |
| Upgrade to a newer version, agreeing to what changes | Action | Connector catalogue, Published by other organisations, Installed | No | No | `building/connector-catalogue.md` | Written | `route:/catalogue` `web:pages/Catalogue#UpgradeDialog` `api:POST /v1/catalogue/installs/{id}/{major}/upgrade` |
| Uninstall a connector | Action | Connector catalogue, Published by other organisations, Installed | No | No | `building/connector-catalogue.md` | Written | `route:/catalogue` `api:DELETE /v1/catalogue/installs/{id}/{major}` `web:pages/StopConnector#StopConnector` |
| Every service Taskiem has, by group, with what each can do | Screen | Build, Connector catalogue | No | No | `building/connector-catalogue.md` | Written | `route:/catalogue` `web/src/lib/catalogue.ts` |
| Connect a service from its card | Action | Connector catalogue, Connect | No | No | `building/connector-catalogue.md` | Written | `route:/catalogue` |
| Built in: nothing to connect | Message | Connector catalogue, a card | No | No | `building/connector-catalogue.md` | Written | `route:/catalogue` |
| A version its maker took back (Revoked) | Message | Connector catalogue, Installed, and an alert | No | No | `building/connector-catalogue.md` | Written | `route:/catalogue` `engine/catalogue/revoke.go` |
| Set up your name as a publisher (with Taskiem's command line: keygen, publisher) | Action | No | No | No | `building/make-your-own-connector.md` | Written | `api:PUT /v1/catalogue/publisher` `cmd/taskiem/connectorpkg.go` |
| Send a connector for review (with Taskiem's command line: package, submit, submissions) | Action | No | No | No | `building/make-your-own-connector.md` | Written | `api:POST /v1/catalogue/submissions` `cmd/taskiem/connectorpkg.go` |
| Publish a connector once reviewed (with Taskiem's command line) | Action | No | No | No | `building/make-your-own-connector.md` | Written | `api:POST /v1/catalogue/submissions/{id}/publish` `cmd/taskiem/connectorpkg.go` |
| Withdraw a connector you sent (with Taskiem's command line) | Action | No | No | No | `building/make-your-own-connector.md` | Written | `api:POST /v1/catalogue/submissions/{id}/withdraw` `cmd/taskiem/connectorpkg.go` |
| Revoke a connector you published (with Taskiem's command line) | Action | No | No | No | `building/make-your-own-connector.md` | Written | `api:POST /v1/catalogue/submissions/{id}/revoke` `cmd/taskiem/connectorpkg.go` |
| Upload your own connector (its Manifest and Module) | Action | Connections, Your connectors | No | No | `building/make-your-own-connector.md` | Written | `web:pages/Connections#OwnConnectors` `api:POST /v1/tenant-connectors` |
| Disable a version of your own connector | Action | Connections, Your connectors | No | No | `building/make-your-own-connector.md` | Written | `web:pages/Connections#OwnConnectors` `api:POST /v1/tenant-connectors/{id}/{version}/disable` |
| Write and test a connector (with Taskiem's command line: init, build, validate, test, check) | Action | No | No | No | `building/make-your-own-connector.md` | Written | `cmd/taskiem/connectorpkg.go` |
| Upload your own connector with the command line (push) | Action | No | No | No | `building/make-your-own-connector.md` | Written | `cmd/taskiem/connectorpkg.go` `cmd/taskiem/remote.go` |
| Active, Superseded and Disabled on a version of your own connector | Screen | Connections, Your connectors | No | No | `building/make-your-own-connector.md` | Written | `web:pages/Connections#OwnConnectors` `api/tenantconnectors.go` |
| Disable asks first, says it is for good and names the live workflows | Message | Connections, Your connectors | No | No | `building/make-your-own-connector.md` | Written | `web:pages/Connections#OwnConnectors` `web/src/pages/StopConnector.tsx` |
| A version cannot be uploaded twice, nor switched on again once disabled | Limit | Connections, Your connectors | No | No | `building/make-your-own-connector.md` | Written | `api/tenantconnectors.go` |
| How big a manifest and a module may be | Limit | Connections, Your connectors | No | No | `building/make-your-own-connector.md` | Written | `api/tenantconnectors.go` `engine/wasmconn/wasmconn.go` |

## Environments

Keeping a place to test apart from the real one.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add an environment | Action | Secrets & settings, Environments | No | No | `building/environments.md` | Written | `web:pages/Settings#Environments` `api:POST /v1/environments` |
| Takes versions: when published | Setting | Secrets & settings, Environments | No | No | `building/environments.md` | Written | `web:pages/Settings#Environments` `api:PUT /v1/environments/{env}` |
| Takes versions: by promotion from another environment | Setting | Secrets & settings, Environments | No | No | `building/environments.md` | Written | `web:pages/Settings#Environments` `api:PUT /v1/environments/{env}` |
| Which version each environment runs | Screen | The workflow, Settings | No | No | `building/environments.md` | Written | `web:pages/Editor#Editor` |
| An environment cannot be renamed or deleted | Limit | Secrets & settings, Environments | No | No | `building/environments.md` | Written | `api/server.go` |
| Schedules run only in prod | Limit | Secrets & settings, Environments | No | No | `building/environments.md` | Written | `docs/environments.md` |

## Secrets and settings your workflows read

Values workflows use, and keys kept so nobody can read them back.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Set secret (it cannot be read back) | Action | Secrets & settings | No | No | `building/secrets-and-variables.md` | Written | `web:pages/Settings#Secrets` `api:PUT /v1/secrets/{env}/{name}` |
| Delete a secret | Action | Secrets & settings | No | No | `building/secrets-and-variables.md` | Written | `web:pages/Settings#Secrets` `api:DELETE /v1/secrets/{env}/{name}` |
| Set variable | Action | Secrets & settings, Settings your workflows read | No | Reply when a draft asks for it | `building/secrets-and-variables.md` | Written | `web:pages/Settings#Variables` `api:PUT /v1/variables/{env}/{name}` `api/chat_publish.go` |
| A variable as JSON (Advanced: enter JSON) | Setting | Secrets & settings, Settings your workflows read | No | No | `building/secrets-and-variables.md` | Written | `web:pages/Settings#Variables` |
| How many secrets your plan allows | Limit | Secrets & settings, when you set one more (no plan has a limit now) | No | No | `building/secrets-and-variables.md` | Written | `api:PUT /v1/secrets/{env}/{name}` `engine/runtime/limits.go` |
| A variable cannot be deleted | Limit | Secrets & settings, Settings your workflows read | No | No | `building/secrets-and-variables.md` | Written | `api/server.go` `api/admin.go` |
| An amount with a comma is kept as text, not a number | Limit | Secrets & settings, Settings your workflows read | No | No | `building/secrets-and-variables.md` | Written | `web/src/lib/values.ts` |
| When a secret was last used | Screen | Secrets & settings, Secrets | No | No | `building/secrets-and-variables.md` | Written | `web:pages/Settings#Secrets` `api/admin.go` |

## Keep workflows in Git

Linking an environment to a repository, so changes go through it.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Connect a repository | Action | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Host: GitHub, GitLab or Bitbucket Cloud | Setting | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| API URL | Setting | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Mode: Platform-led (publishing opens a pull request) | Setting | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Mode: Git-led (pushes to the branch deploy) | Setting | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Repository | Setting | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Branch | Setting | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Workflows directory | Setting | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Tests directory | Setting | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Access token | Setting | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Atlassian account email | Setting | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Copy the webhook secret (shown once) | Action | Secrets & settings, Git | No | No | `building/git.md` | Waiting: a repository to connect to in the demo | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Deploy from the repository now | Action | Secrets & settings, Git | No | No | `building/git.md` | Waiting: a repository to connect to in the demo | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` `api:POST /v1/git/{env}/sync` |
| See past syncs | Screen | Secrets & settings, Git | No | No | `building/git.md` | Waiting: a repository to connect to in the demo | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Disconnect a repository | Action | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` `api:DELETE /v1/git/{env}` |
| Approve a colleague's change to a Git connection | Action | No | No | No | `building/git.md` | Waiting: a screen for it, it is only in the API | `api:POST /v1/git/{env}/approve` `docs/git.md` |
| Reject a colleague's change to a Git connection | Action | No | No | No | `building/git.md` | Waiting: a screen for it, it is only in the API | `api:POST /v1/git/{env}/reject` `docs/git.md` |
| Send a workflow's version to Git as a pull request | Action | The workflow | No | No | `building/git.md` | Waiting: a repository to connect to in the demo | `web:pages/Editor#Editor` `api:POST /v1/workflows/{wf}/versions/{v}/git-request` |
| See that a workflow is kept in Git, so it cannot be changed here | Screen | The workflow | No | No | `building/git.md` | Written | `web:pages/Editor#Editor` |
| A workflow from Git whose maker is not known needs two approvals | Limit | Approvals | No | When you tap Approve | `building/git.md` | Waiting: a repository to connect to in the demo | `docs/git.md` `api/git.go` |
| A Git-led push goes live in every environment that takes versions when published | Limit | Secrets & settings, Git | No | No | `building/git.md` | Waiting: a repository to connect to in the demo | `api/environments.go` `api/git.go` |
| Git is not in the Starter Trader plan | Limit | Secrets & settings, Git | No | No | `building/git.md` | Written | `engine/billing/plans.go` |
| A Git-led connection waits for a second person when a two-person rule is on | Limit | Secrets & settings, Git | No | No | `building/git.md` | Waiting: a repository to connect to in the demo | `api/git.go` |

## USSD: let people dial a code

A menu on a short code that any phone can dial, and what a caller sees.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |

## Forms people fill in

Making a form, sharing it, pausing it and reading what came in.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See your forms, and how many answers each has | Screen | Forms | No | No | `building/forms.md` | Written | `route:/forms` `web:pages/Forms#Forms` |
| Search your forms, and choose which to show | Setting | Forms, above the list (past five forms, or with a deleted one) | No | No | `building/forms.md` | Written | `web:pages/Forms#Forms` |
| One form's page: its latest answers, what it asks, sharing it, when it is open | Screen | Forms, a form | No | No | `building/forms.md` | Written | `route:/forms/:id/manage` `web:pages/FormPage#OneForm` |
| See a form as people see it | Action | Forms, a form, See it as people do | No | No | `building/forms.md` | Written | `web:pages/FormPage#OneForm` |
| Delete a form | Action | Forms, a form, Delete | No | No | `building/forms.md` | Written | `web:pages/FormPage#OneForm` `api:DELETE /v1/forms/{id}` |
| Bring a deleted form back | Action | Forms, a deleted form, Bring it back | No | No | `building/forms.md` | Written | `web:pages/FormPage#OneForm` `api:POST /v1/forms/{id}/restore` |
| New form | Action | Forms | No | No | `building/forms.md` | Written | `web:pages/Forms#NewForm` `route:/forms` |
| What the form is called | Setting | Forms, New form | No | No | `building/forms.md` | Written | `web:pages/Forms#NewForm` |
| When someone fills it in: tell me on WhatsApp (or by email) | Setting | Forms, New form | No | No | `building/forms.md` | Written | `web:pages/Forms#NewForm` |
| When someone fills it in: just keep the answers here | Setting | Forms, New form | No | No | `building/forms.md` | Written | `web:pages/Forms#NewForm` |
| A form is named with at most 80 characters | Limit | Forms, New form | No | No | `building/forms.md` | Written | `web:pages/Forms#NewForm` |
| Copy a form's link | Action | Forms, a form, Share it | No | No | `building/forms.md` | Written | `route:/forms` |
| Put a form on your website | Action | Forms, a form, Share it, On your website | No | No | `building/forms.md` | Written | `route:/forms` |
| Pause a form | Action | Forms, a form | No | No | `building/forms.md` | Written | `route:/forms` `api:PATCH /v1/forms/{id}` |
| Resume a form | Action | Forms, a form | No | No | `building/forms.md` | Written | `route:/forms` `api:PATCH /v1/forms/{id}` |
| Close a form | Action | Forms, a form | No | No | `building/forms.md` | Written | `route:/forms` `api:PATCH /v1/forms/{id}` |
| Reopen a form | Action | Forms, a form | No | No | `building/forms.md` | Written | `route:/forms` `api:PATCH /v1/forms/{id}` |
| Opens at | Setting | Forms, a form, Change times and limit | No | No | `building/forms.md` | Written | `web:pages/Forms#FormSettings` `api:PATCH /v1/forms/{id}` |
| Closes at | Setting | Forms, a form, Change times and limit | No | No | `building/forms.md` | Written | `web:pages/Forms#FormSettings` `api:PATCH /v1/forms/{id}` |
| At most this many answers | Setting | Forms, a form, Change times and limit | No | No | `building/forms.md` | Written | `web:pages/Forms#FormSettings` `api:PATCH /v1/forms/{id}` |
| Closed message | Setting | Forms, a form, Change times and limit | No | No | `building/forms.md` | Written | `web:pages/Forms#FormSettings` `api:PATCH /v1/forms/{id}` |
| A closed message is at most 300 characters, with no links | Limit | Forms, a form, Change times and limit | No | No | `building/forms.md` | Written | `web:pages/Forms#FormSettings` `api:PATCH /v1/forms/{id}` |
| See that Taskiem has suspended a form | Screen | Forms, a form | No | No | `building/forms.md` | Written | `route:/forms` |
| See the answers (the last 100) | Screen | Forms, a form, Latest answers, See all | No | No | `building/forms.md` | Written | `route:/forms/:id/submissions` `web:pages/Forms#FormSubmissions` |
| Open one answer, and its run | Screen | Forms, a form's answers | No | No | `building/forms.md` | Written | `web:pages/Forms#SubmissionAnswers` `route:/forms/:id/submissions` |
| Reveal personal data in an answer (it is recorded) | Action | Forms, a form's answers, Reveal personal data | No | No | `building/forms.md` | Written | `web:pages/Forms#SubmissionAnswers` |
| Download a file someone sent (it is recorded) | Action | Forms, a form's answers | No | No | `building/forms.md` | Written | `web:pages/Forms#SubmissionAnswers` |
| A form is getting too many answers, so people are asked for a code: to the owners | Message | The bell | No | No | `building/forms.md` | Written | `engine/forms/delivery.go` `bell:engine/alerts/people#setupNotice` |
| A form takes 500 answers an hour before it asks each person for a code | Limit | The form's page | No | No | `building/forms.md` | Written | `docs/forms.md` `engine/forms/delivery.go` |
| Change the questions of a form that is live, and publish them | Action | Forms, a form, Edit the form | No | No | `building/forms.md` | Written | `web:pages/FormPage#OneForm` `web:pages/Editor#Editor` |
| See that a form has changes not published yet | Screen | Forms, a form | No | No | `building/forms.md` | Written | `web:pages/FormPage#OneForm` |
| Delete a form that was never published | Action | Forms, a form not published | No | No | `building/forms.md` | Written | `web:pages/Forms#Forms` `api:DELETE /v1/forms/{id}` |
| How long answers are kept (the history of their run: 90 days, or what the plan keeps) | Limit | No | No | No | `building/forms.md` | Written | `engine/db/migrations/00380_form_data_retention_erasure.sql` `engine/runtime/store.go` |
| Which titles a form may not have (a bank, a payment company, a government office, a link) | Limit | The workflow, Publish | No | No | `building/forms.md` | Written | `engine/publicnames/publicnames.go` `api/forms.go` |
| New answer: to the owners | Message | No | WhatsApp or Telegram, else email | WhatsApp or Telegram, else email | `building/forms.md` | Written | `web/src/lib/newform.ts` `connectors/notify/teller.go` |

## Links for one person each

Sending a form to chosen people, each with a link that works once.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Make a number of open links | Action | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | Written | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| Make a link for each person, by phone number or email | Action | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | Written | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| Days until they expire | Setting | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | Written | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| Copy every link, or Download CSV (shown once) | Action | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | Written | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| At most 500 links at a time | Limit | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | Written | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| A link lasts 1 to 30 days | Limit | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | Written | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| See who has not used their link, and stop a link | Action | Forms, a form, Share it, Links you made | No | No | `building/one-time-form-links.md` | Written | `api:POST /v1/forms/{id}/links/stop` |
| Let a form take one-time links only | Action | The workflow's Settings tab, Who can fill it in | No | No | `building/one-time-form-links.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Choose open links, or one for each person | Setting | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | Written | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| How many open links to make | Setting | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | Written | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| Phone numbers or email addresses (Nigerian numbers only) | Setting | Forms, a form, Make links | No | No | `building/one-time-form-links.md` | Written | `web:pages/Forms#MakeLinks` `api:POST /v1/forms/{id}/links` |
| Open a form with a one-time link | Action | The link | The link, in the browser | No | `building/one-time-form-links.md` | Written | `engine/publicweb/hostedforms.go` |

## Sell with a form

Turning a form into one people can order and pay from.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Sell something with this form | Action | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | Written | `web:pages/SellForm#SellSheet` `api:POST /v1/forms/{id}/sell` |
| On which page | Setting | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | Written | `web:pages/SellForm#SellSheet` `api:POST /v1/forms/{id}/sell` |
| The product | Setting | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | Written | `web:pages/SellForm#SellSheet` `api:POST /v1/forms/{id}/sell` |
| The packages: items, price and words of each | Setting | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | Written | `web:pages/SellForm#SellSheet` `api:POST /v1/forms/{id}/sell` |
| Button, and Line above the button | Setting | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | Written | `web/src/pages/SellForm.tsx` |
| The order form a customer fills in | Screen | The shop's order form page | The shop's order form page, in the browser | No | `building/sell-with-a-form.md` | Written | `public:form` |
| Sizes and colours: one choice for the package, or for each item | Setting | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | Written | `web:pages/SellForm#SellSheet` `api:POST /v1/forms/{id}/sell` |
| Up to 6 packages of 1 to 20 items, ₦1 to ₦100,000,000 each | Limit | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | Written | `web/src/lib/sell.ts` `engine/storefront/packages.go` |
| Turn on the online shop or orders from the window | Action | Forms, a form, Sell something with this form | No | No | `building/sell-with-a-form.md` | Written | `web:pages/SellForm#SellSheet` |
| Accept or decline an order that came from a form that sells | Action | Orders, To accept | Orders | accept and the order's reference | `building/sell-with-a-form.md` | Written | `api/forms_sell.go` `web/src/pages/StorefrontOrders.tsx` |
| Stop or start a form that sells | Action | Storefront, Fronts, a page, Show this form on your page | No | No | `building/sell-with-a-form.md` | Written | `web/src/pages/StorefrontForms.tsx` |
| A form that sells: its link opens the order form | Limit | The form's link | The form's link, in the browser | No | `building/sell-with-a-form.md` | Written | `api/forms_sell.go` `engine/publicweb/hostedforms.go` |
| The page a shop shows while it is with Taskiem for a check (Coming soon) | Screen | The shop's address | The shop's address, in the browser | No | `shop/set-up-your-shop.md` | Written | `public:setup` `public:embedsetup` |
| Take orders from another website or tool | Action | Desk, "Orders from other tools", gives the link and secret | No | No | `desk/orders-from-other-tools.md` | Written | `api:POST /v1/in/orders/{id}` |

## Write a form's questions

The questions of a form, their kinds and what each may take.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Form title | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Form description | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Add a question | Action | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Move a question up or down | Action | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Remove a question | Action | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Question | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Name (the answer's key) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` `web:canvas/FormEditor#NameInput` |
| Type: Short text | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Long text | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Number | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Money (naira) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Email | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Phone (Nigeria) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Web address | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Date | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Time | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Date and time | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Choice | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Several choices | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Yes or no (one box; not ticked is No) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Consent (always has to be ticked) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: File | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Type: Hidden | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Required | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Help text | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Placeholder | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Whole naira only, or Whole numbers only | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Choices | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` `web:canvas/FormEditor#LinesInput` |
| What they agree to | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Files taken: PDF, Any image, JPEG, PNG | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Largest file (MB) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| A file is at most 25 MB (10 MB when you set none) | Limit | The workflow's Settings tab, Questions | The form's page, in the browser | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` `public:hostedform` |
| At most 10 files with one answer | Limit | The form's page | The form's page, in the browser | No | `building/form-questions.md` | Written | `public:hostedform` `engine/forms/service.go` |
| Can be filled in from the link | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| From the member's account | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Personal data (what kind an answer is) | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Page a question is on | Setting | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FieldsEditor` |
| Split into pages | Action | The workflow's Settings tab, Pages | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#PagesEditor` |
| Page title | Setting | The workflow's Settings tab, Pages | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#PagesEditor` |
| Show only when | Setting | The workflow's Settings tab, Pages | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#PagesEditor` `web:canvas/PlainPickers#RulesBuilder` |
| Preview the form | Screen | The workflow's Settings tab, beside the questions | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` `web:forms/FormView#FormField` |
| Which questions a form may never ask (passwords, PINs, card details, one-time codes) | Limit | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `engine/wd/form.go` `web/src/lib/forms.ts` |
| Which questions need a link, a members form or a code (BVN, NIN, bank account number, passport, driver's licence) | Limit | The workflow's Settings tab, Questions | No | No | `building/form-questions.md` | Written | `engine/wd/form.go` `web/src/lib/forms.ts` |
| Files on pages before the last are at most 10 MB together | Limit | The form's page | The form's page, in the browser | No | `building/form-questions.md` | Written | `public:hostedform` `engine/publicweb/hostedforms.go` |
| A typed answer is at most 5,000 characters | Limit | The form's page | The form's page, in the browser | No | `building/form-questions.md` | Written | `engine/publicweb/formfields.go` |
| A form has at most 20 pages | Limit | The workflow's Settings tab, Pages | No | No | `building/form-questions.md` | Written | `schemas/wd-v1.schema.json` |
| Edit the questions as JSON (technical parts) | Action | The workflow's Settings tab, Questions, with Advanced on | No | No | `building/form-questions.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Answer a form's questions, page by page (anybody with the link) | Screen | The form's link | The form's link, in the browser | No | `building/form-questions.md` | Written | `public:hostedform` `engine/publicweb/hostedforms.go` |

## Who can fill in a form, and what they see after

Opening a form to everyone, to chosen people or to your team, and the thank-you.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Who can fill it in: Anyone with the link | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Who can fill it in: Only people you send a one-time link | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Who can fill it in: Members of your organisation | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Only these roles | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Check who they are: No code | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Check who they are: by phone, a 6-digit code | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Check who they are: by email, a 6-digit code | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| One answer per: phone number or email address (only with a code of the same kind), or member (does not stop a second answer) | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| They see: A thank-you message | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| They see: One of your web pages (a website proved to be yours) | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| They see: The workflow's answer | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| A person waits at most 30 seconds for the workflow's answer | Limit | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Thank-you message | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| Give them a status link | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:canvas/FormEditor#FormTriggerEditor` |
| The form's page | Screen | The form's link | The form's link, in the browser | No | `building/who-can-fill-in-a-form.md` | Written | `public:hostedform` |
| The page after a form is sent, with its reference | Screen | The form's link | The form's link, in the browser | No | `building/who-can-fill-in-a-form.md` | Written | `public:formdone` |
| The page of a form that is closed, paused or not open yet | Screen | The form's link | The form's link, in the browser | No | `building/who-can-fill-in-a-form.md` | Written | `public:formclosed` |
| The page of a form for members, when opened by its public link | Screen | The form's link | The form's link, in the browser | No | `building/who-can-fill-in-a-form.md` | Written | `public:formapp` |
| Get updates about an answer on your phone | Action | The page after a form is sent | The page after a form is sent, in the browser | Send the message the button types | `building/who-can-fill-in-a-form.md` | Written | `public:formdone` `api/forms_followup_wa.go` |
| The 6-digit code that checks who someone is | Message | The form's page | The form's page, in the browser | SMS or email to the person filling it in | `building/who-can-fill-in-a-form.md` | Written | `docs/forms.md` |
| See what happened to your answers (the status page) | Screen | The page after a form is sent, See what happens next | The same, in the browser | No | `building/who-can-fill-in-a-form.md` | Written | `engine/publicweb/hostedforms.go` |
| Report a form | Action | The foot of the form's page | The foot of the form's page, in the browser | No | `building/who-can-fill-in-a-form.md` | Written | `engine/publicweb/report.go` |
| A link in the thank-you message, to a website of yours | Setting | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `engine/publicweb/formmessage.go` |
| A thank-you message is at most 2,000 characters | Limit | The workflow's Settings tab, Someone fills in a form | No | No | `building/who-can-fill-in-a-form.md` | Written | `schemas/wd-v1.schema.json` |
| A 6-digit code works for 10 minutes | Limit | The form's page | The form's page, in the browser | No | `building/who-can-fill-in-a-form.md` | Written | `engine/publicweb/hostedforms.go` `engine/forms/delivery.go` |
| Only these roles: who in the business may fill in a form for members | Setting | The form, Who can fill it in, Members | No | No | `building/who-can-fill-in-a-form.md` | Written | `web:forms/RolePicker#FormRolesPicker` |

## Ask someone for answers in the middle of a workflow

The form step: who it goes to, reminders, and what happens when nobody answers.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Title, and Description | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` |
| Send to: A phone number | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` |
| Send to: An email address | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` |
| Send to: Members with a role | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` `web:forms/RolePicker#RolePicker` |
| Send to: The person who started it | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` |
| Send the link by SMS, or by email | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` |
| Ask for a code sent to them before they answer | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` |
| Questions | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` `web:canvas/FormEditor#FieldsEditor` |
| Offer “Our saved places” as the answers | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` |
| Fill in answers from the run | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` |
| Wait for (a week if you choose none) | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` `web:canvas/PlainPickers#DurationPicker` |
| Reminders after | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` `web:canvas/PlainPickers#DurationPicker` |
| If nobody answers in time: Fail the step | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` |
| If nobody answers in time: Carry on without the answers | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` |
| Title, Description, times and Email or Phone as formulas and code, with the technical parts on | Setting | The Ask someone to fill in a form step's window | No | No | `building/ask-in-the-middle.md` | Written | `web:canvas/FormEditor#FormStepEditor` |
| Test the form step with sample answers | Action | The Ask someone to fill in a form step's window, Test this step | No | No | `building/ask-in-the-middle.md` | Written | `web/src/builder/StepWindow.tsx` |
| The link to a form step | Message | No | No | Text message or email to the person asked | `building/ask-in-the-middle.md` | Written | `engine/forms/delivery.go` |
| The reminder of a form step | Message | No | No | Text message or email to the person asked, or a notice to staff | `building/ask-in-the-middle.md` | Written | `engine/forms/delivery.go` |
| The link of a form step could not be sent | Message | The run's page, and the bell | The bell | Notice to the owners | `building/ask-in-the-middle.md` | Written | `engine/forms/delivery.go` |
| A form step waits a week when no time is chosen | Limit | The Ask someone to fill in a form step's window, Wait for | No | No | `building/ask-in-the-middle.md` | Written | `web/src/canvas/FormEditor.tsx` `engine/wd/form.go` |
| Up to 20 saved places are offered | Limit | To fill in | To fill in | The message that asks | `building/ask-in-the-middle.md` | Written | `api/forms_starter.go` |

## Answer what you are asked

Forms waiting for you, and answering with your location, a photo, a code or a signature.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See what waits for you to fill in | Screen | To fill in | Today, Needs you | The message that asks | `building/to-fill-in.md` | Written | `route:/forms/requests` `phone:chat/today_tab#TodayTab` `api/forms_chat.go` |
| Answer a request | Action | To fill in, a request | Today, Needs you, To fill in | The location, photo or code sent, or a choice pressed or typed | `building/to-fill-in.md` | Written | `route:/forms/requests/:id` `web:forms/FormView#FormField` `phone:chat/form_request#FormRequestScreen` `api:POST /v1/form-requests/{id}/answers` `api/forms_chat.go` |
| Answer with your location | Action | To fill in, a request | To fill in, Use my location | Send your location | `building/to-fill-in.md` | Written | `web:forms/DeviceField#DeviceField` `phone:chat/form_request#FormRequestScreen` `api/forms_chat.go` |
| Answer with a photo | Action | To fill in, a request | To fill in, Take a photo | Send a photo | `building/to-fill-in.md` | Written | `web:forms/DeviceField#DeviceField` `phone:chat/form_request#FormRequestScreen` `api/forms_chat.go` |
| Answer with a code | Action | To fill in, a request (typed) | To fill in, Scan the code | Send the code | `building/to-fill-in.md` | Written | `web:forms/DeviceField#DeviceField` `phone:chat/form_request#FormRequestScreen` `api/forms_chat_code.go` |
| Answer with your signature | Action | To fill in, a request | To fill in, Sign on the screen | No | `building/to-fill-in.md` | Written | `web:forms/DeviceField#DeviceField` `phone:chat/form_request#FormRequestScreen` |
| Say you cannot answer (Can’t) | Action | To fill in, a request | To fill in, a request | No | `building/to-fill-in.md` | Written | `web:forms/DeviceField#DeviceField` `phone:chat/form_request#FormRequestScreen` |
| Answer while offline (kept on the phone and sent later) | Action | No | To fill in, a request | No | `building/to-fill-in.md` | Written | `phone:chat/form_request#FormRequestScreen` |
| Fill in a form for members of your business | Action | The form's page in Taskiem | No | No | `building/to-fill-in.md` | Written | `route:/forms/:id` `web:forms/FormView#FormField` `api:POST /v1/forms/{id}/submissions` |
| A question waits for you: in the bell | Message | The bell | No | No | `building/to-fill-in.md` | Written | `bell:api/forms_chat#FormAsk` `bell:engine/alerts/people#setupNotice` `engine/forms/delivery.go` |
| A question waits for you: in your chat app | Message | No | No | WhatsApp or Telegram message to the people asked | `building/to-fill-in.md` | Written | `api/forms_chat.go` |
| A question closes when its time ends (Open until) | Limit | To fill in, a request | To fill in, a request | No | `building/to-fill-in.md` | Written | `route:/forms/requests/:id` `phone:chat/form_request#FormRequestScreen` |
| A signature cannot be given in WhatsApp or Telegram | Limit | No | No | In the message that asks | `building/to-fill-in.md` | Written | `api/forms_chat.go` |
| A date is typed in the app, with no calendar | Limit | No | To fill in, a request | No | `building/to-fill-in.md` | Written | `phone:chat/form_request#FormRequestScreen` |
| The first answer counts, and closes it for the others | Limit | To fill in | Today, Needs you | No | `building/to-fill-in.md` | Written | `engine/forms/service.go` |
| Choose one answer in chat, when you started the job there | Action | No | Chat with Taskiem | Press a button, or reply with one of the words | `building/to-fill-in.md` | Written | `api/forms_starter.go` |
| Send as it is: a place or photo not read by the phone itself | Action | No | No | Send as it is, or send | `building/to-fill-in.md` | Written | `api/forms_chat.go` |
| A code asked in chat is taken for 10 minutes | Limit | No | No | The message that asks | `building/to-fill-in.md` | Written | `api/forms_chat_code.go` |
| Answer a form step by its link, as a customer | Screen | The link | The link, in the browser | No | `building/to-fill-in.md` | Written | `engine/publicweb/hostedforms.go` |

## Keep lists in tables

Making a table, changing its columns, and deleting it.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See your tables | Screen | Tables | Taskiem chat, Tables | Type "tables" | `building/tables.md` | Written | `route:/tables` `phone:chat/table_tool#TablesPage` `chat:lists.all` `api/whatsapp_tables.go` |
| New table | Action | Tables, New table | No | Type "new table" | `building/tables.md` | Written | `route:/tables/new` `web:pages/NewTable#NewTable` `api:POST /v1/tables` `chat:lists.new` `api/chat_tables_make.go` |
| Name, Title and Description | Setting | Tables, New table (and "Description, and the names workflows use") | No | Reply with what the list is called | `building/tables.md` | Written | `web:pages/NewTable#NewTable` `api:POST /v1/tables` `api/chat_tables_make.go` |
| Start a new table from a ready set of columns, or Blank (Start from) | Setting | Tables, New table | No | No | `building/tables.md` | Written | `web:pages/NewTable#NewTable` |
| Change a table's title | Action | No | No | Type "rename", the table, "to" and the new title | `building/tables.md` | Written | `api:PATCH /v1/tables/{id}` `api/chat_tables_make.go` |
| Choose the columns of a new table | Action | Tables, New table | No | Reply with what you write down for each one | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` `api/chat_tables_make.go` |
| Column type: text | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: whole number | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: number with decimals | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: yes or no | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: date | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: date and time | Setting | Tables, New table | No | No | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: phone | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: email | Setting | Tables, New table | No | Say it in the column's name | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| Column type: structured data | Setting | Tables, New table | No | No | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` `web/src/lib/tables.ts` |
| A column that must be filled in | Setting | Tables, New table | No | No | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` |
| A column that holds personal data | Setting | Tables, New table | No | No | `building/tables.md` | Written | `web:pages/NewTable#ColumnLines` |
| Add a column to a table you have | Action | Tables, a table | No | Type "add column", its name, "to" and the table | `building/tables.md` | Written | `route:/tables/:id` `web:pages/Tables#AddColumn` `api:POST /v1/tables/{id}/columns` `api/chat_tables_make.go` |
| Drop a column (type its name to confirm) | Action | Tables, a table | No | No | `building/tables.md` | Written | `web:pages/Tables#ConfirmDelete` `api:DELETE /v1/tables/{id}/columns/{name}` |
| Delete a table (type its name to confirm) | Action | Tables, a table | Tables, a table, Delete table | No | `building/tables.md` | Written | `web:pages/Tables#ConfirmDelete` `api:DELETE /v1/tables/{id}` `phone:chat/table_tool#_DeleteTable` |
| Make a table from a file | Action | Tables, Make a table from a file | No | WhatsApp and Telegram: send a CSV or Excel file, then New table | `building/tables.md` | Written | `web:pages/Tables#TableFromFile` `api/chat_tables_files.go` |
| Make a table from a Google Sheet | Action | No | No | Type "copy my sheet" and its link | `building/tables.md` | Written | `api/chat_tables_files.go` |
| Use my own Xenibase project | Action | Tables | No | No | `building/tables.md` | Written | `web:pages/Tables#ProjectSettings` `api:PUT /v1/tables/project` |
| See a table that Taskiem keeps (it cannot be changed) | Screen | Tables, a table | Tables, a table, Kept by Taskiem | No | `building/tables.md` | Written | `route:/tables/:id` `phone:chat/table_tool#TablePage` |
| How many tables your plan allows (20 where the plan sets none) | Limit | Tables, when you make one more | No | When you make one more | `building/tables.md` | Written | `api:POST /v1/tables` `engine/runtime/limits.go` |
| How many columns a table may have on your plan (50 where the plan sets none) | Limit | Tables, a table | No | When you add one more | `building/tables.md` | Written | `api:POST /v1/tables/{id}/columns` `engine/runtime/limits.go` |
| A table's title is at most 120 characters, its description 2,000 | Limit | Tables, New table | No | No | `building/tables.md` | Written | `api:POST /v1/tables` `api/datatables.go` |
| A table's or column's name is at most 63 small letters, numbers and underscores | Limit | Tables, New table | No | No | `building/tables.md` | Written | `web:pages/NewTable#NewTable` `engine/datatables/datatables.go` |
| Change a table's name and description | Action | Tables, a table, Name and description | No | Type "rename debtors to People who owe" (the name only) | `building/tables.md` | Written | `web:pages/Tables#NameTable` `api/chat_tables_make.go` |
| Two tables cannot have the same name | Limit | Tables, New table | No | When you make one | `building/tables.md` | Written | `web:pages/NewTable#NewTable` |
| Table name for workflows (the inside name) | Setting | Tables, New table, Description, and the names workflows use | No | No | `building/tables.md` | Written | `web:pages/NewTable#NewTable` `engine/datatables/datatables.go` |
| Names Taskiem keeps for its own tables cannot be used | Limit | Tables, New table | No | When you make one | `building/tables.md` | Written | `engine/datatables/datatables.go` |
| A column's kind, Must fill in and Private cannot be changed later | Limit | Tables, a table, Columns | No | No | `building/tables.md` | Written | `web/src/pages/Tables.tsx` |
| Try again: a table that could not be set up is kept for a day | Message | No | No | Type "try again" | `building/tables.md` | Written | `api/chat_tables_make.go` |
| Tables are not available | Message | Tables | Tables | No | `building/tables.md` | Written | `web/src/pages/Tables.tsx` `phone:chat/table_tool#TablesPage` |

## Work with a table's rows

Adding, finding, changing and removing rows, and bringing them in from a file.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See a table's rows | Screen | Tables, a table | Tables, a table | Type "find" and the table's name | `building/table-rows.md` | Written | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#TablePage` `phone:chat/table_tool#TableRows` `api:POST /v1/tables/{id}/rows/query` |
| See a table inside the chat | Screen | Taskiem chat, Tables | Taskiem chat, Tables | No | `building/table-rows.md` | Written | `web:pages/TableViewer#TableViewer` `phone:chat/table_tool#TableTool` `phone:chat/table_tool#TableRows` |
| Search rows | Action | Tables, a table | Tables, a table, Search | Type "find customers Ada" | `building/table-rows.md` | Written | `route:/tables/:id` `web:pages/Tables#Rows` `web:pages/TableViewer#TableViewer` `phone:chat/table_tool#TableRows` `chat:lists.find` `api/whatsapp_tables.go` |
| Search in one column, or in everything | Setting | Taskiem chat, Tables | Tables, a table, Search in | No | `building/table-rows.md` | Written | `web:pages/TableViewer#TableViewer` `phone:chat/table_tool#TableRows` |
| Sort rows | Setting | Taskiem chat, Tables | Tables, a table, Sort | No | `building/table-rows.md` | Written | `web:pages/TableViewer#TableViewer` `phone:chat/table_tool#TableRows` |
| Add a row | Action | Tables, a table | Tables, a table, Add a row | Type "add to customers" | `building/table-rows.md` | Written | `web:pages/Tables#RowForm` `phone:chat/table_tool#_RowSheet` `phone:chat/table_tool#RowForm` `api:POST /v1/tables/{id}/rows` `chat:lists.add` `api/whatsapp_tables.go` |
| Change a row | Action | Tables, a table | Tables, a table, a row, Save | Type "find" and the row, then "change 1" | `building/table-rows.md` | Written | `web:pages/Tables#RowForm` `phone:chat/table_tool#_RowSheet` `phone:chat/table_tool#RowForm` `api:PATCH /v1/tables/{id}/rows/{row}` `api/chat_tables_rows.go` |
| Remove a row | Action | Tables, a table | Tables, a table, a row, Remove this row | Type "find" and the row, then "delete 1" | `building/table-rows.md` | Written | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#_RowSheet` `api:DELETE /v1/tables/{id}/rows/{row}` `api/chat_tables_rows.go` |
| See more rows | Action | Tables, a table, Next | Tables, a table, Next | Type "more" | `building/table-rows.md` | Written | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#TableRows` `api/chat_tables_rows.go` |
| Ask a question about your tables | Action | No | No | Type "how many customers", "total balance" or "ask who owes more than 10k?" | `building/table-rows.md` | Written | `api/chat_tables_ask.go` |
| Export CSV | Action | Tables, a table | Tables, a table, More, Export CSV | No | `building/table-rows.md` | Written | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#TablePage` |
| Import CSV | Action | Tables, a table | Tables, a table, More, Import CSV | WhatsApp and Telegram: send the file, then Add to table | `building/table-rows.md` | Written | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#_ImportForm` `api:POST /v1/tables/{id}/import` `api/chat_tables_files.go` |
| Match the file's columns to the table's, or leave one out | Setting | Tables, a table, Import CSV | Tables, a table, Import CSV | Reply with the column's number | `building/table-rows.md` | Written | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#_ImportForm` `api/chat_tables_files.go` |
| A file brings in at most 5,000 rows | Limit | Tables, a table, Import CSV | Tables, a table, Import CSV | When you send the file | `building/table-rows.md` | Written | `route:/tables/:id` `web:pages/Tables#Rows` `phone:chat/table_tool#_ImportForm` `api:POST /v1/tables/{id}/import` |
| A file to import is at most 16 MB | Limit | Tables, a table, Import CSV | Tables, a table, Import CSV | No | `building/table-rows.md` | Written | `api:POST /v1/tables/{id}/import` `api/datatables_rows.go` |
| Use a table in a workflow | Action | Tables, a table, Use in a workflow | No | No | `building/table-rows.md` | Written | `route:/tables/:id` |
| How many rows came in, were already in, or had an id not in the table | Message | Tables, a table, Import CSV | Tables, a table, More, Import CSV | After you send a file | `building/table-rows.md` | Written | `web/src/lib/tables.ts` `api/datatables_rows.go` |
| Change many rows at once: a file with the id column | Action | Tables, a table, Export CSV and Import CSV | Tables, a table, More | No | `building/table-rows.md` | Written | `api:POST /v1/tables/{id}/import` `api/datatables_rows.go` |
| An export holds at most 100,000 rows | Limit | Tables, a table, Export CSV | Tables, a table, More, Export CSV | No | `building/table-rows.md` | Written | `api/datatables_rows.go` |
| How each kind of value must be written, and what is said when it is wrong | Message | Tables, a table | Tables, a table | Add a row or change one | `building/table-rows.md` | Written | `engine/datatables/datatables.go` |
| At most 20 questions an hour with "ask" | Limit | No | No | When you ask one more | `building/table-rows.md` | Written | `api/chat_tables_ask.go` |
| The row changed after you saw it | Message | No | No | When you change or delete a row found | `building/table-rows.md` | Written | `api/chat_tables_rows.go` |
| Show a table as a page | Action | Tables, a table, Show as a page | No | No | `building/make-a-page.md` | Written | `route:/tables/:id` |
| New page | Action | Pages, New page | No | No | `building/make-a-page.md` | Written | `web:pages/Pages#NewPage` `api:POST /v1/pages` |
| What should it show? (your tables, Taskiem's orders, invoices, deliveries, customers or staff, or nothing yet) | Setting | Pages, New page | No | No | `building/make-a-page.md` | Written | `web:pages/Pages#NewPage` |
| Its name | Setting | Pages, New page | No | No | `building/make-a-page.md` | Written | `web:pages/Pages#NewPage` |
| Start from a starter | Action | Pages, From a starter | Today, Your pages, All pages, From a starter | No | `building/make-a-page.md` | Written | `web:pages/PageStarters#StartersModal` `phone:chat/page_starters#PageStartersPage` `phone:chat/page_starters#_AddSheet` |
| See what a starter brings (its tables and tools) | Screen | Pages, From a starter | Page starters, a starter's sheet | No | `building/make-a-page.md` | Written | `web:pages/PageStarters#StartersModal` `phone:chat/page_starters#_AddSheet` |
| Describe it, and have the page drafted | Action | Pages, Describe it | No | No | `building/make-a-page.md` | Written | `web:pages/PageStarters#DescribePageModal` `api:POST /v1/page-builds` |
| Make it, once you like the draft | Action | Pages, Describe it | No | No | `building/make-a-page.md` | Written | `web:pages/PageStarters#DescribePageModal` `api:POST /v1/page-builds/{id}/make` |
| Make from a file | Action | Pages, Make from a file | No | No | `building/make-a-page.md` | Written | `web:pages/Pages#FromFile` `api:POST /v1/pages/import` |
| What you describe is at most 4,000 letters | Limit | Pages, Describe it | No | No | `building/make-a-page.md` | Written | `web:pages/PageStarters#DescribePageModal` `api:POST /v1/page-builds` |
| A page's name is at most 60 letters | Limit | Pages, New page | No | No | `building/make-a-page.md` | Written | `web:pages/Pages#NewPage` |
| How many pages your plan allows: 10 on Starter Trader, 50 on Growing Business, no limit on Enterprise & Regulated | Limit | Pages, when you make one more | Page starters, when you add one more | No | `building/make-a-page.md` | Written | `api:POST /v1/pages` `engine/runtime/limits.go` |
| The seven starters: Tickets desk, Expenses this month, Leave, Stock count, Deliveries today, Waiting list, Service log | Setting | Pages, From a starter | Page starters | No | `building/make-a-page.md` | Written | `engine/pages/starters/tickets-desk.json` `engine/pages/starters.go` |
| A page's short name, which never changes | Setting | The page's address | No | Type it to see the page | `building/make-a-page.md` | Written | `engine/pages/fromtable.go` `api:POST /v1/pages` |
| A name that is one of Taskiem's own words is refused | Limit | Pages, New page | No | No | `building/make-a-page.md` | Written | `engine/pages/pages.go` |
| Open a draft you left | Action | Pages, the page marked Draft | No | No | `building/make-a-page.md` | Written | `route:/pages/:name/edit` |
| What a starter says when it cannot be published at once (rights, a second person, Git) | Message | Pages, From a starter | Page starters | No | `building/make-a-page.md` | Written | `api/pages_starters.go` |
| What is missing after a page is made from a file | Screen | Pages, Make from a file | No | No | `building/make-a-page.md` | Written | `api/pages_versions.go` `web:pages/PageEditor#PageEditor` |
| Say it by voice in Describe it | Action | Pages, Describe it | No | No | `building/make-a-page.md` | Written | `web:pages/PageStarters#DescribePageModal` |

## Use your business's own pages

Opening the pages a business made, filtering them, and doing things from their rows.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| See your business's pages | Screen | Menu, Build, Pages | Today, Your pages, All pages | Type "open pages" | `building/your-pages.md` | Written | `route:/pages` `phone:chat/pages_page#PagesPage` `phone:chat/today_tab#TodayTab` |
| Open a page | Screen | Pages, a page | Today, Your pages, a page | Type the page's short name | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api/pages_chat.go` |
| Open a page over the chat | Screen | Taskiem chat, type "/" and letters, or the tools button, Your pages | Taskiem chat, type "/" and letters, or the tools button, Yours | Type "/" and the short name | `building/your-pages.md` | Written | `web:pages/Pages#PageSheet` `phone:chat/pages_page#PageScreen` `api/pages_chat.go` |
| Open a pinned page | Screen | Menu, Your pages | Today, Your pages | No | `building/your-pages.md` | Written | `route:/pages/:name` `phone:chat/pages_page#PagesPage` `phone:chat/today_tab#TodayTab` |
| Open a page from a tab in Money, Orders, Stock or another part | Screen | The part's own tabs | Money, Orders and Linked businesses | No | `building/your-pages.md` | Written | `web/src/pages/AreaPageTabs.tsx` `mobile/lib/chat/pages_page.dart` |
| Search the rows on a page | Action | Pages, a page | A page, the search box | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Filters` |
| Show by a choice, by dates, or only Mine | Setting | Pages, a page | Pages, a page, the filters at the top | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Filters` |
| Refresh what a tool worked out | Action | A page, Refresh | A page, pull down (an answer under a minute old stays) | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api:POST /v1/pages/{name}/refresh` |
| Put the rows in order by a column | Action | Pages, a page | Pages, a page, Order | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Rows` |
| Show more rows | Action | Pages, a page | Pages, a page, Show more | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Rows` |
| Open a row | Action | A page, the row's title, or Open in a table | Pages, a page, a row | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Rows` |
| Press a button that opens a tool filled in | Action | Pages, a page | Pages, a page | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api:POST /v1/pages/{name}/act` |
| Press a button that tells a run something, after a Yes | Action | Pages, a page | Pages, a page | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api:POST /v1/pages/{name}/act` |
| Press a button that opens a run's approval | Action | Pages, a page | Pages, a page | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api:POST /v1/pages/{name}/act` |
| Move a card to another column of a board | Action | A page, a card, Move, or drag the card | A page, a card, Move to | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `api:POST /v1/pages/{name}/act` |
| Tick a yes or no in its row | Action | Pages, a page | Pages, a page | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` `web:pages/Pages#Rows` `api:PATCH /v1/tables/{id}/rows/{row}` |
| See where a run is, and who it waits for | Screen | Pages, a page | Pages, a page | No | `building/your-pages.md` | Written | `route:/pages/:name` `web:pages/Pages#DrawnPageView` `phone:chat/pages_page#PageScreen` |
| A figure's alert in the chat while it is above 0 | Message | Taskiem chat, Needs you | Taskiem chat, Needs you | No | `building/your-pages.md` | Written | `api/pages_alerts.go` `web:pages/PageEditor#PartForm` |
| At most five alerts from pages show in the chat | Limit | Taskiem chat, Needs you | Taskiem chat, Needs you | No | `building/your-pages.md` | Written | `api/pages_alerts.go` |
| A search on a page is at most 100 letters | Limit | Pages, a page | Pages, a page | No | `building/your-pages.md` | Written | `web:pages/Pages#Filters` `engine/pages/render.go` |
| Who may open a page, and what somebody else sees (told it is not here or not open to them) | Screen | Pages, a page | Pages, a page | The short name is answered as if there were no page | `building/your-pages.md` | Written | `api/pages.go` `route:/pages/:name` |
| Parts hidden because of your role or a part of Taskiem that is off | Screen | Pages, a page | Pages, a page | Left out | `building/your-pages.md` | Written | `engine/pages/records.go` `api/pages_actions.go` |
| Private details partly hidden for people who may not see tables | Screen | Pages, a page | Pages, a page | Same | `building/your-pages.md` | Written | `engine/pages/render.go` |
| A page keeps itself up to date while it is open | Screen | Pages, a page | Pages, a page | No | `building/your-pages.md` | Written | `api/pages_live.go` `phone:chat/pages_page#PageScreen` |
| The last choice is remembered (web only) | Setting | Pages, a page | No | No | `building/your-pages.md` | Written | `web:pages/Pages#Filters` |
| See the figures under a chart | Screen | A chart, The figures | A chart, See the figures | No | `building/your-pages.md` | Written | `web/src/pages/PageG4.tsx` `mobile/lib/chat/page_chart.dart` |
| Rows and cards shown at a time (25) | Limit | Pages, a page, More | Pages, a page, Show more | Five rows | `building/your-pages.md` | Written | `engine/pages/render.go` `api/pages_chat.go` |
| A total or chart adds up the first 5,000 rows | Limit | Pages, a page | Pages, a page | No | `building/your-pages.md` | Written | `engine/pages/render.go` |

## Make a page

Starting a page from a table, a starter, your own words or a file.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |

## Change a page

The page editor: who may open it, its filters, publishing and earlier versions.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Name | Setting | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| A line about it | Setting | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| The line about a page is at most 200 letters | Limit | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| Who may open it | Setting | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#WhoMayOpen` |
| Add another role that may open it | Action | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#WhoMayOpen` |
| Pin to the menu | Setting | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:PUT /v1/pages/{name}/pin` |
| At most five pages are pinned | Limit | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:PUT /v1/pages/{name}/pin` |
| Also a tab under (Online shop, Orders, Stock, Money, Linked businesses or Schools) | Setting | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `web/src/pages/PageEditorParts.tsx` |
| Save draft | Action | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:PUT /v1/pages/{name}/draft` |
| See what must be put right first | Action | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:POST /v1/pages/validate` |
| Publish a page | Action | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:POST /v1/pages/{name}/publish` |
| See how it looks on a phone | Screen | Pages, a page, Change, the picture beside it | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| Add a filter: a search | Action | The page editor, Filters at the top | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#FiltersForm` |
| Add a filter: a choice, and the choices it offers | Action | The page editor, Filters at the top | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#FiltersForm` `web:pages/PageEditor#ColumnPick` |
| Add a filter: dates | Action | The page editor, Filters at the top | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#FiltersForm` `web:pages/PageEditor#ColumnPick` |
| Add a filter: Mine (a person's own rows) | Action | The page editor, Filters at the top | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#FiltersForm` `web:pages/PageEditor#ColumnPick` |
| A page has at most four filters, and a choice at most 20 choices | Limit | The page editor, Filters at the top | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#FiltersForm` |
| See earlier versions, who published them and what changed | Screen | The page editor, Earlier versions | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| Bring back an earlier version | Action | The page editor, Earlier versions | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:POST /v1/pages/{name}/versions/{version}/bring-back` |
| Save as a file | Action | The page editor | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| Delete the page | Action | The page editor | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` `api:DELETE /v1/pages/{name}` |
| See how many runs a page will use, and when that is more than your plan allows | Screen | Pages, a page, Change | No | No | `building/change-a-page.md` | Written | `route:/pages/:name/edit` `web:pages/PageEditor#PageEditor` |
| What publishing shows: who may open the page and which columns it shows | Screen | The page editor, Publish | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#PageEditor` |
| Publishing waits for a second person | Limit | The page editor, Publish | No | No | `building/change-a-page.md` | Written | `api/pages.go` |
| At most 20 roles may open a page | Limit | The page editor, Who may open it | No | No | `building/change-a-page.md` | Written | `engine/pages/pages.go` |
| Deleting a published page needs the right to publish | Limit | The page editor, Delete the page | No | No | `building/change-a-page.md` | Written | `api:DELETE /v1/pages/{name}` |
| Not published yet, Published, or Published with changes not published yet | Screen | The page editor, under the title | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#PageEditor` |
| A page cannot be changed on the phone | Limit | No | A page: "Change this page on the web." | No | `building/change-a-page.md` | Written | `phone:chat/pages_page#PageScreen` |
| Another person saved the page while you were changing it: open theirs, or save yours over it | Message | The page editor, Save draft | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#PageEditor` `api:PUT /v1/pages/{name}/draft` |
| Leaving the editor with changes not saved asks first | Message | The page editor | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#PageEditor` |
| A warning for a role that nobody in the business has | Message | The page editor, Who may open it, and Publish | No | No | `building/change-a-page.md` | Written | `web:pages/PageEditor#WhoMayOpen` |

## The parts of a page

Every part a page can show, and the choices of each.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a part | Action | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` |
| Part: A count | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A total | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A list | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A table | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A heading | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A figure a tool works out | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: A list a tool works out | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: Buttons | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web/src/lib/pages.ts` |
| Part: Where a run is | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web:pages/PageEditorParts#StatusForm` `web/src/lib/pages.ts` |
| Part: A board | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web:pages/PageEditorG4#BoardForm` `web/src/lib/pages.ts` |
| Part: A chart | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web:pages/PageEditorG4#ChartForm` `web/src/lib/pages.ts` |
| Part: A chart a tool works out | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web:pages/PageEditorG4#ChartForm` `web/src/lib/pages.ts` |
| Part: A board a tool works out | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web:pages/PageEditorG4#BoardForm` `web/src/lib/pages.ts` |
| Part: A list of saved things | Setting | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` `web:pages/PageEditorG5#SavedSourceForm` `web/src/lib/pages.ts` |
| Move a part up or down | Action | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PageEditor` |
| Remove a part | Action | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PageEditor` |
| From which table, or Taskiem's orders or invoices | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` `web:pages/PageEditor#AddPart` |
| Title, or Label | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| Shows: how many rows, or a column added up | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| It is money (shown in naira) | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` `web:pages/PageEditorG4#ChartForm` |
| Only this period, beside the one before (day, week or month) | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| Colour: Plain, Green, Amber or Red | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| The page's main figure, drawn large | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| An alert while it is above 0 | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| Only rows where | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#Conditions` |
| Each row's title, the line under it and its state | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` `web:pages/PageEditor#ColumnPick` |
| In groups by | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` `web:pages/PageEditor#ColumnPick` |
| In order of | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` `web:pages/PageEditor#ColumnPick` |
| When there are none, say | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| Opening a row shows | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| Columns it shows | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| A yes or no column that can be ticked here | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| Where each row's run is | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` `web/src/pages/PageEditorParts.tsx` |
| Words of a heading, and a line under it | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| Worked out by which tool, and which of its answers | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` `web/src/pages/PageEditorParts.tsx` |
| The values a tool is given | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorParts#ValuePick` |
| A board's columns: the value its cards hold, and its heading | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG4#BoardForm` |
| Moving a card opens which tool, and what its button says | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG4#BoardForm` `web:pages/PageEditorG4#MoveValue` |
| A chart drawn as bars or a line | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG4#ChartForm` `web:pages/PageEditorG4#Pick` |
| A chart for each day, week or month, or a bar for each kind | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG4#ChartForm` |
| How many days, weeks or months a chart goes back | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG4#ChartForm` |
| Which saved things | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG5#SavedSourceForm` |
| In the order a date comes | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG5#SavedSourceForm` |
| Only those due within (days) | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG5#SavedSourceForm` |
| A page has at most 12 parts | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PageEditor` |
| A table shows at most six columns | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| A part takes at most five conditions | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#Conditions` |
| A row opens to at most 12 lines | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#PartForm` |
| A board has two to six columns | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG4#BoardForm` |
| A chart shows 2 to 12 days, weeks or months | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG4#ChartForm` |
| Saved things due within at most 366 days | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG5#SavedSourceForm` |
| A page shows at most three parts worked out by tools | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `engine/pages/pages.go` |
| The columns of Taskiem's orders, invoices, deliveries, customers and staff | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `engine/pages/records.go` |
| What each role sees in a part (orders, invoices, staff, tools) | Screen | Pages, a page | Pages, a page | Left out | `building/page-parts.md` | Written | `engine/pages/records.go` `api/pages_actions.go` |
| How a condition compares (is, is not, has the words, is more than and others) | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#Conditions` |
| One main figure on a page | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `engine/pages/pages.go` |
| At most four figures side by side | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `engine/pages/pages.go` |
| A chart by kind shows at most 12 bars (over a table, the 11 largest and Others) | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `engine/pages/g4.go` |
| A total or chart adds up the first 5,000 rows of a table | Limit | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `api/pages.go` `engine/pages/g4.go` |
| Why a kind of part is grey | Message | The page editor, Add a part | No | No | `building/page-parts.md` | Written | `web:pages/PageEditor#AddPart` |
| What must be put right before a page is published, part by part | Message | The page editor | No | No | `building/page-parts.md` | Written | `engine/pages/check.go` `engine/pages/g4.go` `engine/pages/tools.go` `engine/pages/saved.go` |
| Opening a card shows, and what an empty board column says | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorG4#BoardForm` |
| Which part of a tool's answer is the title, line, column or bar | Setting | The page editor, What it shows | No | No | `building/page-parts.md` | Written | `web/src/pages/PageEditorParts.tsx` `web:pages/PageEditorG4#ChartForm` |
| Its numbers are in: naira or kobo, with how the first row will read | Setting | The page editor, What it shows, It is money | No | No | `building/page-parts.md` | Written | `web:pages/PageEditorMoney#MoneyChoice` `engine/pages/money.go` |

## Buttons on a page

What a button on a page or on each row can do.

| Thing | Kind | Web | Phone | Chat | Page | Screen | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a button | Action | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` |
| It says (the button's words) | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` |
| Pressing it: opens a tool's form, filled in | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` |
| Pressing it: tells a run something, after a Yes | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` |
| Pressing it: opens a run's approval | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` |
| Which tool | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` `web:pages/PageEditorParts#Pick` |
| Each value of the tool: asked when pressed, from the row, from a filter, or these words | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ValuePick` |
| Once: the first person to use it takes it | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` |
| Which workflow, and what to tell it | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` `web:pages/PageEditorParts#Pick` |
| Which run: the one waiting for this row, or the one whose number is in a column | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` |
| At which approval | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` |
| Show a button only when | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#WhenForm` |
| At most three buttons for the page, and two on each row | Limit | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` `web/src/pages/PageEditorParts.tsx` |
| A button's words are at most 30 letters | Limit | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` |
| A button is shown only when at most three conditions hold | Limit | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#WhenForm` |
| Who may press a button, and what others see | Screen | Pages, a page | Pages, a page | No | `building/page-buttons.md` | Written | `api/pages_actions.go` |
| Words you set are at most 200 letters, and not for personal details | Limit | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ValuePick` |
| What the run waits for, on a button for the whole page | Setting | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` |
| The workflow must allow pages to tell it (A page's button can send this) | Limit | The workflow, the step that waits | No | No | `building/page-buttons.md` | Written | `web:canvas/StepPanel#StepPanel` |
| Remove a button | Action | The page editor, a part, its buttons | No | No | `building/page-buttons.md` | Written | `web:pages/PageEditorParts#ActionForm` |
| What must be put right in a button before publishing | Message | The page editor | No | No | `building/page-buttons.md` | Written | `engine/pages/actions.go` `engine/pages/check.go` |
