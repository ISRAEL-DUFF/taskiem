# Team: everything in it

The people of your business: adding staff, what each may do, who is at work, the tasks you give, handing a shift over, and the record of who did what.

## Your staff

The page that lists the people who work with you, who is in today, and how to remove someone.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Staff: the people of the business | Screen | Side menu, Team, Staff | Today, Your team, Staff (the page is called Team) | No | `team/your-staff.md` | To do | `route:/staff` `phone:chat/team_pages#StaffPage` `phone:chat/team_pages#_StaffOpen` |
| Who is in, who is not in yet and who is late today | Screen | Staff, Today | Team, In today | Type "who is in" | `team/your-staff.md` | To do | `route:/staff` `phone:chat/team_pages#_StaffOpen` `api/staff_clock.go` |
| Whether a person is on chat or uses the web only | Screen | Staff, On chat or Web only beside the name | Team, the person's page | No | `team/your-staff.md` | To do | `route:/staff` `phone:chat/team_pages#_PersonOpen` |
| Call someone who is late | Action | No | Team, the late person, Call | No | `team/your-staff.md` | To do | `phone:chat/team_pages#_StaffOpen` |
| Remove someone from the business | Action | Staff, Remove beside their name | Team, the person, Remove from the business | No | `team/your-staff.md` | To do | `api:POST /v1/staff/{user}/remove` `route:/staff` `phone:chat/team_pages#_PersonOpen` |
| A removed person's open tasks come back to whoever gave them | Message | The bell | No, the phone has no list of these | WhatsApp, Telegram or Slack, else their Taskiem chat | `team/your-staff.md` | To do | `api:POST /v1/staff/{user}/remove` `bell:api/staff_tasks#tellAboutIn` `whatsapp:taskiem_update` |
| You cannot remove yourself | Limit | Staff | Team | No | `team/your-staff.md` | To do | `api:POST /v1/staff/{user}/remove` |
| Only an owner can remove an owner, and a business keeps at least one | Limit | Staff, and Members & keys | Team | No | `team/your-staff.md` | To do | `api:POST /v1/staff/{user}/remove` `api:DELETE /v1/members/{user}/roles/{role}` `role:owner` |

## Add staff by phone number

How to invite someone with just their mobile number, and how they join from WhatsApp without an email.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add staff: send someone an invitation | Action | Staff, Add staff, Send the invitation | Team, Add staff | Type "add Tunde 0803 123 4567 as cashier", or "invite +2348012345678 as viewer" | `team/add-staff.md` | To do | `web:pages/Staff#AddStaff` `phone:chat/team_pages#_AddStaff` `api:POST /v1/staff/invites` `api/chat_invites.go` |
| Their name | Setting | Staff, Add staff | Team, Add staff | In the message, "add Tunde ..." | `team/add-staff.md` | To do | `web:pages/Staff#AddStaff` `phone:chat/team_pages#_AddStaff` `api:POST /v1/staff/invites` |
| Their mobile number, typed or picked from the saved ones | Setting | Staff, Add staff | Team, Add staff | In the message | `team/add-staff.md` | To do | `web:pages/Staff#AddStaff` `phone:chat/team_pages#_AddStaff` `api:POST /v1/staff/invites` |
| What they do: Cashier, Shift manager, Admin or one of your own roles | Setting | Staff, Add staff | Team, Add staff | In the message, "... as cashier" | `team/add-staff.md` | To do | `web:pages/Staff#AddStaff` `phone:chat/team_pages#_AddStaff` `api:POST /v1/staff/invites` `role:cashier` `role:shift_manager` `role:admin` |
| To the person invited: who invited them, to what business and as what, with Join and Stop | Message | No | No | WhatsApp | `team/add-staff.md` | To do | `whatsapp:taskiem_invite` `api:POST /v1/staff/invites` `api/staff.go` |
| Join the business from the invitation: Join, agree to the terms, Yes | Action | No | No | Tap Join on WhatsApp | `team/add-staff.md` | To do | `whatsapp:taskiem_invite` `api/chat_invites.go` |
| Say no to the invitation | Action | No | No | Tap Stop on WhatsApp | `team/add-staff.md` | To do | `whatsapp:taskiem_invite` `api/chat_invites.go` |
| Invitations waiting for an answer | Screen | Staff, Waiting to join | Team, Waiting to join, with the days left | No | `team/add-staff.md` | To do | `route:/staff` `phone:chat/team_pages#_StaffOpen` |
| Send the invitation again | Action | Staff, Waiting to join, Send again | Team, tap the invitation, Send the invitation again | No | `team/add-staff.md` | To do | `api:POST /v1/staff/invites/{id}/send` `phone:chat/team_pages#_StaffOpen` |
| Cancel an invitation | Action | Staff, Waiting to join, Cancel | Team, tap the invitation, Cancel the invitation | No | `team/add-staff.md` | To do | `api:DELETE /v1/staff/invites/{id}` `phone:chat/team_pages#_StaffOpen` |
| Invite someone on Telegram: forward them a link, and they share their own number to join | Action | No | No | On Telegram, type "invite +2348012345678 as viewer" | `team/add-staff.md` | To do | `api/chat_invites.go` |
| Invite someone in your Slack workspace | Action | No | No | On Slack, type "invite @ada as viewer" | `team/add-staff.md` | To do | `api/chat_invites.go` |
| Ask to join a business from its Slack workspace | Action | No | No | On Slack, tap Ask to join | `team/add-staff.md` | To do | `api/chat_invites.go` |
| To the owners: someone in your Slack workspace asks to join, with Viewer, Operator and Decline | Message | No | No | Slack | `team/add-staff.md` | To do | `api/chat_invites.go` |
| An invitation works for 7 days | Limit | Staff, Waiting to join | Team, Waiting to join | Said when it is sent | `team/add-staff.md` | To do | `api/chat_invites.go` `api:POST /v1/staff/invites` |
| The same invitation can be sent again only after 5 minutes | Limit | Staff, Send again | Team, Send the invitation again | No | `team/add-staff.md` | To do | `api:POST /v1/staff/invites/{id}/send` `api/staff.go` |
| A person's name is at most 80 characters | Limit | Staff, Add staff | Team, Add staff | No | `team/add-staff.md` | To do | `api:POST /v1/staff/invites` `api/staff.go` |
| You cannot give someone a role that can do things you cannot, and only an owner makes an owner | Limit | Staff, and Members & keys | Team, Add staff | Said when you try | `team/add-staff.md` | To do | `api:POST /v1/staff/invites` `api:POST /v1/members` `api/roles.go` |

## A staff member's page

One person's page: how they are doing, their job and pay for your records, their usual hours and where you pay them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A staff member's page | Screen | Staff, tap the name | Team, tap the person | No | `team/a-staff-members-page.md` | To do | `route:/staff/:user` `phone:chat/team_pages#StaffPersonPage` `phone:chat/team_pages#_PersonOpen` |
| How they are doing: hours, time keeping, sales, handovers, orders worked and tasks | Screen | Their page, Today, This week or This month | Their page, Today, This week or This month | No | `team/a-staff-members-page.md` | To do | `route:/staff/:user` `phone:chat/team_pages#_PersonOpen` `api/staff_figures.go` |
| Your own figures: your hours, sales and tasks | Screen | No | No | Type "my day", "my week" or "my month" | `team/a-staff-members-page.md` | To do | `api/staff_figures.go` |
| Job title | Setting | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | To do | `web:pages/StaffPerson#EditProfile` `phone:chat/team_pages#_EditProfile` `api:PUT /v1/staff/{user}/profile` |
| The day they started | Setting | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | To do | `web:pages/StaffPerson#EditProfile` `phone:chat/team_pages#_EditProfile` `api:PUT /v1/staff/{user}/profile` |
| Pay, for your records: an amount an hour, a day, a week or a month | Setting | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | To do | `web:pages/StaffPerson#EditProfile` `phone:chat/team_pages#_EditProfile` `api:PUT /v1/staff/{user}/profile` |
| Usual hours for each day, from and to | Setting | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | To do | `web:pages/StaffPerson#EditProfile` `phone:chat/team_pages#_EditProfile` `api:PUT /v1/staff/{user}/profile` |
| Note about them | Setting | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | To do | `web:pages/StaffPerson#EditProfile` `phone:chat/team_pages#_EditProfile` `api:PUT /v1/staff/{user}/profile` |
| Where we pay them: one of the business's saved bank accounts | Setting | Their page, Link an account or Change | Their page, Where we pay them | No | `team/a-staff-members-page.md` | To do | `web:pages/StaffPerson#ChooseAccount` `phone:chat/team_pages#_PersonOpen` `api/staff_profile.go` |
| Take their bank account off their page | Action | Their page, Unlink | Their page, Where we pay them | No | `team/a-staff-members-page.md` | To do | `route:/staff/:user` `phone:chat/team_pages#_PersonOpen` `api/staff_profile.go` |
| Pay them | Action | Their page, Pay | Their page, Pay | No | `team/a-staff-members-page.md` | To do | `route:/staff/:user` `phone:chat/team_pages#_PersonOpen` |
| Call them, or write to them on WhatsApp | Action | No | Their page, Call or WhatsApp | No | `team/a-staff-members-page.md` | To do | `phone:chat/team_pages#_PersonOpen` |
| Only an owner sets where someone is paid, with their passkey | Limit | Their page | Their page | No | `team/a-staff-members-page.md` | To do | `web:pages/StaffPerson#ChooseAccount` `phone:chat/team_pages#_PersonOpen` `api/staff_profile.go` |
| A job title is at most 60 characters, a note 500 | Limit | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | To do | `api:PUT /v1/staff/{user}/profile` `api/staff_profile.go` |
| Pay for your records is at most ₦1,000,000,000 | Limit | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | To do | `api:PUT /v1/staff/{user}/profile` `api/staff_profile.go` |
| One set of hours a day; an end before the start is the next day | Limit | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | To do | `api:PUT /v1/staff/{user}/profile` `api/staff_clock.go` |

## Clock in and out

How staff say they have started and finished work in chat, and what you are told when someone is late.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Clock in when you start work | Action | In your Taskiem chat, type "in" | In your Taskiem chat, type "in" or tap Clock in | Type "in" or "clock in" on WhatsApp, Telegram or in the Taskiem chat | `team/clock-in-and-out.md` | To do | `api/staff_clock.go` `api/chat_actions.go` |
| Clock out when you finish | Action | In your Taskiem chat, type "out" | In your Taskiem chat, type "out" or tap Clock out | Type "out" or "clock out" | `team/clock-in-and-out.md` | To do | `api/staff_clock.go` `api/chat_actions.go` |
| Send where you are with your clock-in | Action | No | No | On WhatsApp, share your location after "in" | `team/clock-in-and-out.md` | To do | `api/staff_clock.go` |
| Where someone clocked in | Screen | Staff, Today, where | No | No | `team/clock-in-and-out.md` | To do | `route:/staff` |
| To those who run the business: a person has not clocked in, and when they were due | Message | The bell | No, the phone has no list of these | The business's chats, as each person chose | `team/clock-in-and-out.md` | To do | `api/staff_clock.go` |
| You are told when someone is 15 minutes late, once a day | Limit | The bell | No | In chat | `team/clock-in-and-out.md` | To do | `api/staff_clock.go` |
| Nobody is told of a start more than 3 hours ago | Limit | The bell | No | In chat | `team/clock-in-and-out.md` | To do | `api/staff_clock.go` |
| A shift left open is closed 4 hours past its usual end, at that end | Limit | Staff, Today, closed by Taskiem | Team, closed by Taskiem | No | `team/clock-in-and-out.md` | To do | `api/staff_clock.go` `route:/staff` `phone:chat/team_pages#_StaffOpen` |
| With no usual hours set, a shift left open is closed after 16 hours | Limit | Staff, Today, closed by Taskiem | Team, closed by Taskiem | No | `team/clock-in-and-out.md` | To do | `api/staff_clock.go` `route:/staff` `phone:chat/team_pages#_StaffOpen` |
| A location goes with a clock-in for 30 minutes after "in" | Limit | No | No | On WhatsApp | `team/clock-in-and-out.md` | To do | `api/staff_clock.go` |
| Only those who run the business see who is in | Limit | Staff | Team | Said when you type "who is in" | `team/clock-in-and-out.md` | To do | `api/staff_clock.go` `route:/staff` |

## Give someone a task

How to ask a person, or anyone with a role, to do something, by a time or again and again.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Give a task | Action | Tasks, Give a task | Tasks, Give a task | Type "@Tunde count the float by 7am", or "@cashier ..." for anyone in the role, then Yes | `team/give-a-task.md` | To do | `web:pages/Tasks#GiveTask` `web:pages/Tasks#TasksPanel` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` `chat:staff.give` |
| What is to be done | Setting | Give a task | Give a task | In the message | `team/give-a-task.md` | To do | `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` |
| Who it is for: a person, or anyone in a role (the first to take it has it) | Setting | Give a task | Give a task | The name or role after @ | `team/give-a-task.md` | To do | `web:pages/Tasks#WhoSelect` `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` |
| When: any time, by a time, every day or every week | Setting | Give a task, Any time, By a time, Every day or Every week | Give a task, Any time, By a time, Daily or Weekly | "by 3pm", in the message | `team/give-a-task.md` | To do | `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` |
| The day, the weekday and the time it is due | Setting | Give a task | Give a task | In the message | `team/give-a-task.md` | To do | `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` |
| A photo when it is done | Setting | Give a task | Give a task | No | `team/give-a-task.md` | To do | `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` |
| Give an order, invoice, bill, supplier order or low stock item to someone | Action | On its card in the chat, or on the alert, Give this to… | On its card in the chat, or on the alert, Give this to… | Type "@Tunde deliver Rivers Foods' order by 3pm" | `team/give-a-task.md` | To do | `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` `web/src/pages/ChatRefCard.tsx` `mobile/lib/chat/ref_card.dart` |
| To the person, or everyone in the role: a new task, with Done and Can't | Message | The bell | No, the phone has no list of these | WhatsApp, Telegram or Slack, else their Taskiem chat | `team/give-a-task.md` | To do | `whatsapp:taskiem_staff_task` `bell:api/staff_tasks#tellAboutIn` `api:POST /v1/staff/tasks` |
| A task is at most 200 characters | Limit | Give a task | Give a task | In the message | `team/give-a-task.md` | To do | `api:POST /v1/staff/tasks` `api/staff_tasks.go` |
| A task given for a day with no time is due at 6pm | Limit | No | No | "@Tunde ... on Friday" | `team/give-a-task.md` | To do | `api/staff_tasks.go` |

## Tasks: do them and follow them

How staff answer a task, and how you see what is done, late or passed on.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Tasks: yours, everyone's and the repeating ones | Screen | Side menu, Tasks, Mine or Everyone's | Today, Your team, Your tasks: Yours, Everyone's or Repeating | Type "my tasks" | `team/do-and-follow-tasks.md` | To do | `route:/tasks` `web:pages/Tasks#TasksPanel` `phone:chat/team_pages#TasksPage` `phone:chat/team_pages#_TasksOpen` `chat:staff.mine` |
| Tasks inside your Taskiem chat | Screen | Taskiem chat, the Tasks tile | Taskiem chat, the Tasks tile | Type "my tasks" | `team/do-and-follow-tasks.md` | To do | `web:pages/Tasks#TasksSheet` `phone:chat/team_pages#TasksPage` `chat:staff.mine` |
| Take a task given to your role | Action | Tasks, I'll do it | Tasks, I'll do it | Tap I'll do it | `team/do-and-follow-tasks.md` | To do | `api:POST /v1/staff/tasks/{id}/take` `web:pages/Tasks#TasksPanel` `phone:chat/team_pages#_TasksOpen` |
| Say a task is done | Action | Tasks, Done | Tasks, Done | Type "DONE", or tap Done | `team/do-and-follow-tasks.md` | To do | `api:POST /v1/staff/tasks/{id}/done` `web:pages/Tasks#TasksPanel` `phone:chat/team_pages#_TasksOpen` `whatsapp:taskiem_staff_task` |
| Send the photo a task asks for | Action | Tasks, Done with a photo | Tasks, Done with a photo | Type "DONE", then send the photo | `team/do-and-follow-tasks.md` | To do | `api:POST /v1/staff/tasks/{id}/done` `web:pages/Tasks#TasksPanel` `phone:chat/team_pages#_TasksOpen` `api/staff_tasks.go` |
| Say you can't do a task, and why | Action | Tasks, Can't, Send it back | Tasks, Can't, Send it back | Type "CAN'T" and the reason, or tap Can't | `team/do-and-follow-tasks.md` | To do | `api:POST /v1/staff/tasks/{id}/cant` `web:pages/Tasks#CantTask` `phone:chat/team_pages#_Why` `whatsapp:taskiem_staff_task` |
| Remind the person | Action | Tasks, Everyone's, Remind | Tasks, Everyone's, Remind | Tap Remind | `team/do-and-follow-tasks.md` | To do | `api:POST /v1/staff/tasks/{id}/remind` `web:pages/Tasks#TasksPanel` `phone:chat/team_pages#_TasksOpen` |
| Give a task to someone else | Action | Tasks, Everyone's, Give to someone else | Tasks, Everyone's, Give to someone else | No | `team/do-and-follow-tasks.md` | To do | `api:POST /v1/staff/tasks/{id}/give` `web:pages/Tasks#PassTask` `web:pages/Tasks#WhoSelect` `phone:chat/team_pages#_TasksOpen` |
| Call a task off | Action | Tasks, Everyone's, Call off | Tasks, Everyone's, Call it off | No | `team/do-and-follow-tasks.md` | To do | `api:DELETE /v1/staff/tasks/{id}` `web:pages/Tasks#TasksPanel` `phone:chat/team_pages#_TasksOpen` |
| Stop a repeating task | Action | Tasks, Everyone's, Stop | Tasks, Repeating, Stop | No | `team/do-and-follow-tasks.md` | To do | `api:DELETE /v1/staff/task-repeats/{id}` `web:pages/Tasks#TasksPanel` `phone:chat/team_pages#_TasksOpen` |
| See the photo sent with a task | Action | Tasks, See the photo | Tasks, See the photo | No | `team/do-and-follow-tasks.md` | To do | `web:pages/Tasks#TasksPanel` `phone:chat/team_pages#_TasksOpen` |
| To the person: a task is due soon | Message | The bell | No, the phone has no list of these | WhatsApp, Telegram or Slack, else their Taskiem chat | `team/do-and-follow-tasks.md` | To do | `bell:api/staff_tasks#tellAboutIn` `api/staff_tasks.go` |
| To the person: you were reminded of a task, or it was called off | Message | The bell | No, the phone has no list of these | WhatsApp, Telegram or Slack, else their Taskiem chat | `team/do-and-follow-tasks.md` | To do | `bell:api/staff_tasks#tellAboutIn` `api:POST /v1/staff/tasks/{id}/remind` `api:DELETE /v1/staff/tasks/{id}` |
| To whoever gave it: the task is done, can't be done, or is late | Message | The bell | No, the phone has no list of these | WhatsApp, Telegram or Slack, else their Taskiem chat | `team/do-and-follow-tasks.md` | To do | `bell:api/staff_tasks#tellAboutIn` `api:POST /v1/staff/tasks/{id}/done` `api:POST /v1/staff/tasks/{id}/cant` |
| The reminder before a task is due comes 30 minutes before | Limit | The bell | No | In chat | `team/do-and-follow-tasks.md` | To do | `api/staff_tasks.go` |
| After "DONE", the photo is waited for 30 minutes | Limit | No | No | In chat | `team/do-and-follow-tasks.md` | To do | `api/staff_tasks.go` |
| A task's photo is at most 10 MB | Limit | Tasks, Done with a photo | Tasks, Done with a photo | In chat | `team/do-and-follow-tasks.md` | To do | `api:POST /v1/staff/tasks/{id}/done` `engine/media/image.go` |
| A reason is at most 300 characters | Limit | Tasks, Can't | Tasks, Can't | In the message | `team/do-and-follow-tasks.md` | To do | `api:POST /v1/staff/tasks/{id}/cant` `web:pages/Tasks#CantTask` `phone:chat/team_pages#_Why` |
| Everyone's shows the tasks closed in the last week | Limit | Tasks, Everyone's | Tasks, Everyone's | No | `team/do-and-follow-tasks.md` | To do | `route:/tasks` `api/staff_tasks.go` |
| Only an owner, an admin, a shift manager or an operator gives, reminds, passes on and calls off tasks | Limit | Tasks | Tasks | In chat | `team/do-and-follow-tasks.md` | To do | `api:POST /v1/staff/tasks` `engine/access/access.go` |

## Hand a shift over

How a shift manager counts the cash and passes the shop on, and what those who run the business are told.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Hand the shift over | Action | Taskiem chat, Hand over a shift, Hand over | Taskiem chat, Hand over a shift, Hand over | Type "/handover" in the Taskiem chat | `team/hand-a-shift-over.md` | To do | `web:pages/ChatStaff#HandoverSheet` `phone:chat/sell_sheet#HandoverSheet` `phone:chat/sell_sheet#_HandoverSheetOpen` `api:POST /v1/chat-handover` `chat:sales.handover` |
| The shift so far: sold today and how it was paid, orders still open, deliveries and what is low | Screen | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | To do | `web:pages/ChatStaff#HandoverSheet` `phone:chat/sell_sheet#_HandoverSheetOpen` |
| Cash counted | Setting | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | To do | `web:pages/ChatStaff#HandoverSheet` `phone:chat/sell_sheet#_HandoverSheetOpen` `api:POST /v1/chat-handover` |
| A note for the next shift (optional) | Setting | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | To do | `web:pages/ChatStaff#HandoverSheet` `phone:chat/sell_sheet#_HandoverSheetOpen` `api:POST /v1/chat-handover` |
| To those who run the business: the shift was handed over, what was sold and whether the cash is short or over | Message | The bell | No, the phone has no list of these | Their chat, as each person chose | `team/hand-a-shift-over.md` | To do | `api:POST /v1/chat-handover` `api/chat_briefing.go` |
| Only someone who handles invoices or runs the storefront hands a shift over | Limit | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | To do | `api:POST /v1/chat-handover` `api/chat_briefing.go` |
| The note is taken up to 300 characters | Limit | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | To do | `api:POST /v1/chat-handover` `api/chat_briefing.go` |
| Handing over clocks you out | Limit | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | To do | `api/chat_briefing.go` `api/staff_clock.go` |

## Members and their roles

How to add someone by email, give or take a role, and withdraw an invitation, on the web.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Members & keys | Screen | Side menu, Team, Members & keys | No | No | `team/members-and-roles.md` | To do | `route:/members` |
| Add a member by email | Action | Members, Add member | No, use Add staff | No | `team/members-and-roles.md` | To do | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Email | Setting | Members, Add member | No | No | `team/members-and-roles.md` | To do | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Name | Setting | Members, Add member | No | No | `team/members-and-roles.md` | To do | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Initial password | Setting | Members, Add member | No | No | `team/members-and-roles.md` | To do | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Roles | Setting | Members, Add member | No | No | `team/members-and-roles.md` | To do | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Business roles | Setting | Members, Add member | No | No | `team/members-and-roles.md` | To do | `web:pages/Members#BusinessRoles` `web:pages/Members#AddMember` `api:POST /v1/members` |
| A new business role | Setting | Members, Add member | No | No | `team/members-and-roles.md` | To do | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Take a role from someone | Action | Members, the × on the role beside their name | No | No | `team/members-and-roles.md` | To do | `api:DELETE /v1/members/{user}/roles/{role}` `route:/members` |
| Pending invitations: people who already use Taskiem and have not accepted | Screen | Members, Pending invitations | No | No | `team/members-and-roles.md` | To do | `route:/members` |
| Withdraw an invitation | Action | Members, Pending invitations, Withdraw | No | No | `team/members-and-roles.md` | To do | `api:DELETE /v1/invitations/{user}` |
| Remove a member's passkeys when they have lost them | Action | No | No | No | `team/members-and-roles.md` | Waiting: the server can do it, but no screen has a button for it | `api:DELETE /v1/members/{user}/passkeys` |
| An initial password has at least 12 characters | Limit | Members, Add member | No | No | `team/members-and-roles.md` | To do | `api:POST /v1/members` `web:pages/Members#AddMember` |
| Someone who already uses Taskiem must accept before they join, unless their email is on a domain you verified | Limit | Members, Add member | No | No | `team/members-and-roles.md` | To do | `api:POST /v1/members` `api/auth.go` |

## Accept an invitation

How someone invited by email sets up their account and joins.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Accept your invitation, from the link in the email | Screen | The link in the email | No, the link opens in the browser | No | `team/accept-an-invitation.md` | To do | `web:pages/AcceptInvitation#AcceptInvitation` `api:POST /v1/auth/invitation/options` |
| Your name | Setting | Accept your invitation | No | No | `team/accept-an-invitation.md` | To do | `web:pages/AcceptInvitation#AcceptInvitation` `api:POST /v1/auth/invitation/accept` |
| Create a passkey and join | Action | Accept your invitation | No | No | `team/accept-an-invitation.md` | To do | `web:pages/AcceptInvitation#AcceptInvitation` `api:POST /v1/auth/invitation/accept` |
| Accept or decline an invitation when you already have an account | Action | Account or You, Invitations, Accept or Decline | You, Invitations, Join or Decline | No | `team/accept-an-invitation.md` | To do | `api:POST /v1/me/invitations/{tenant}/accept` `api:POST /v1/me/invitations/{tenant}/decline` `phone:screens/you#YouHome` |
| The link in the email works once, for 7 days | Limit | The link in the email | No | No | `team/accept-an-invitation.md` | To do | `api/invitationlinks.go` `api:POST /v1/auth/invitation/accept` |

## What each role may do

Every role that comes with Taskiem, and what its holder may and may not do.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Owner: everything, and the only one who changes billing, encryption keys and other owners | Setting | Members, Roles | No | No | `team/what-each-role-may-do.md` | To do | `role:owner` `engine/access/access.go` |
| Admin: almost everything, but not billing, payments, payroll, approvals or private details | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as admin" | `team/what-each-role-may-do.md` | To do | `role:admin` `engine/access/access.go` |
| Cashier: sells, keeps the stock and lists, works the orders, and sees invoices | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as cashier" | `team/what-each-role-may-do.md` | To do | `role:cashier` `engine/access/access.go` |
| Shift manager: a cashier's work, plus making invoices, giving tasks, handing the shift over and writing to linked businesses | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as shift manager" | `team/what-each-role-may-do.md` | To do | `role:shift_manager` `engine/access/access.go` |
| Builder: makes and starts workflows, and keeps the lists, but does not publish | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as builder" | `team/what-each-role-may-do.md` | To do | `role:builder` `engine/access/access.go` |
| Operator: starts, cancels and settles runs, handles invoices and schools, gives tasks, and works the orders given to them | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as operator" | `team/what-each-role-may-do.md` | To do | `role:operator` `engine/access/access.go` |
| Approver: decides approvals, and sees workflows and runs | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as approver" | `team/what-each-role-may-do.md` | To do | `role:approver` `engine/access/access.go` |
| Auditor: sees everything a viewer sees, and the audit log, and changes nothing | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as auditor" | `team/what-each-role-may-do.md` | To do | `role:auditor` `engine/access/access.go` |
| Viewer: sees workflows, runs, lists, invoices and schools, and changes nothing | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as viewer" | `team/what-each-role-may-do.md` | To do | `role:viewer` `engine/access/access.go` |
| Gate: only the school gate screen, never an amount | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as gate" | `team/what-each-role-may-do.md` | To do | `role:gate` `engine/access/access.go` |
| Sales person: only the orders the desk gave them | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as sales" | `team/what-each-role-may-do.md` | To do | `role:sales` `engine/access/access.go` |
| Business role: a name such as Payroll approver, which only decides approvals that name it | Setting | Members, Add member, Business roles | No | No | `team/what-each-role-may-do.md` | To do | `web:pages/Members#BusinessRoles` `api/roles.go` |
| Someone with more than one role may do what any of them allows | Limit | Members | No | No | `team/what-each-role-may-do.md` | To do | `engine/access/access.go` `route:/members` |

## Make your own role

How to name a set of permissions and give it to people.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Make a role | Action | Members, Roles, New role | No | No | `team/make-your-own-role.md` | To do | `web:pages/Members#EditRole` `api:PUT /v1/roles/{name}` |
| Change a role | Action | Members, Roles, Edit | No | No | `team/make-your-own-role.md` | To do | `web:pages/Members#EditRole` `api:PUT /v1/roles/{name}` |
| Delete a role | Action | Members, Roles, Delete | No | No | `team/make-your-own-role.md` | To do | `api:DELETE /v1/roles/{name}` `route:/members` |
| Name of the role | Setting | New role, Name | No | No | `team/make-your-own-role.md` | To do | `web:pages/Members#EditRole` `api:PUT /v1/roles/{name}` |
| Description | Setting | New role | No | No | `team/make-your-own-role.md` | To do | `web:pages/Members#EditRole` `api:PUT /v1/roles/{name}` |
| Permissions | Setting | New role | No | No | `team/make-your-own-role.md` | To do | `web:pages/Members#EditRole` `api:PUT /v1/roles/{name}` |
| A role's name is 2 to 48 lowercase letters, digits or underscores | Limit | New role, Name | No | No | `team/make-your-own-role.md` | To do | `api:PUT /v1/roles/{name}` `api/roles.go` |
| A role needs at least one permission, and none that you do not have | Limit | New role, Permissions | No | No | `team/make-your-own-role.md` | To do | `api:PUT /v1/roles/{name}` `api/roles.go` |
| A role people still hold cannot be deleted | Limit | Members, Roles, Delete | No | No | `team/make-your-own-role.md` | To do | `api:DELETE /v1/roles/{name}` `api/roles.go` |
| A role that comes with Taskiem cannot be changed | Limit | Members, Roles, built-in | No | No | `team/make-your-own-role.md` | To do | `api:PUT /v1/roles/{name}` `api/roles.go` |
| Your own roles need a plan that has them | Limit | Members, Roles, New role | No | No | `team/make-your-own-role.md` | To do | `api:PUT /v1/roles/{name}` `api/server.go` |

## The audit log

The record of who did what in the business, and how to check that nobody changed it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Audit log | Screen | Side menu, Settings, Audit log | No | No | `team/audit-log.md` | To do | `route:/audit` `role:auditor` |
| Find entries by what was done | Action | Audit log, Filter by action | No | No | `team/audit-log.md` | To do | `route:/audit` |
| Verify chain: check that no entry was changed or removed | Action | Audit log, Verify chain | No | No | `team/audit-log.md` | To do | `route:/audit` |
| Export the log | Action | Audit log, Export | No | No | `team/audit-log.md` | To do | `route:/audit` |
| Anchors: the sealed marks kept of the log | Screen | Audit log, Anchors | No | No | `team/audit-log.md` | To do | `route:/audit` |
| The page shows the latest 200 entries | Limit | Audit log | No | No | `team/audit-log.md` | To do | `route:/audit` |

## Confirm a decision from WhatsApp

Another page's part.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Confirm your decision, from the link in WhatsApp | Screen | The link in WhatsApp | No, the link opens in the browser | The link comes on WhatsApp | `building/approvals.md` | To do | `route:/handoff` `web:pages/Handoff#Handoff` |
| Confirm with your passkey | Action | Confirm your decision | No | No | `building/approvals.md` | To do | `web:pages/Handoff#Handoff` `api:POST /v1/whatsapp/handoff/{token}` |
| Confirm with a 6-digit code from your authenticator app | Action | Confirm your decision | No | No | `building/approvals.md` | To do | `web:pages/Handoff#Handoff` `api:POST /v1/whatsapp/handoff/{token}` |
| What waits for your approval, from the chat's menu | Screen | Taskiem chat, Waiting for your approval | Taskiem chat, Waiting for your approval | Type "approvals" | `building/approvals.md` | To do | `chat:staff.approvals` |

## Codes and updates on WhatsApp

Messages Taskiem sends on WhatsApp that other pages explain.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| To you: a 6-digit code, to link your WhatsApp | Message | No | No | WhatsApp | `settings/link-whatsapp.md` | Written | `whatsapp:taskiem_otp` `api/whatsapp.go` |
| To you: a code to sign in or sign up with WhatsApp | Message | No | No | WhatsApp | `settings/signing-in.md` | To do | `whatsapp:taskiem_otp` `api/chat_signin.go` `api/app_signup.go` |
| To a customer or anyone outside the business who asked for updates: a workflow's message, when they have not written in the last 24 hours | Message | No | No | WhatsApp | `chat/people-you-message.md` | Written | `whatsapp:taskiem_update` `api/reach.go` |
| The same update with a Reply in Taskiem button, when the business offers its chat link | Message | No | No | WhatsApp | `chat/people-you-message.md` | Written | `whatsapp:taskiem_update_chat` `api/reach.go` |
