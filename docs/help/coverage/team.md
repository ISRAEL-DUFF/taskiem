# Team: everything in it

The people of your business: adding staff, what each may do, who is at work, the tasks you give, handing a shift over, and the record of who did what.

## Your staff

The page that lists the people who work with you, who is in today, and how to remove someone.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Staff: the people of the business | Screen | Side menu, Team, Staff | Today, Your team, Staff (the page is called Team) | No | `team/your-staff.md` | Written | `route:/staff` `phone:chat/team_pages#StaffPage` `phone:chat/team_pages#_StaffOpen` |
| Who is in, who is not in yet and who is late today | Screen | Staff, Today | Team, In today | Type "who is in" | `team/your-staff.md` | Written | `route:/staff` `web:pages/Staff#StaffList` `phone:chat/team_pages#_StaffOpen` `api/staff_clock.go` |
| Whether a person's WhatsApp or Telegram is linked: On chat, On Telegram or Web only | Screen | Staff, On chat or Web only beside the name | Team, "on the web only" beside the name; the person's page | No | `team/your-staff.md` | Written | `route:/staff` `phone:chat/team_pages#_PersonOpen` |
| Call someone who is late | Action | No | Team, the late person, Call | No | `team/your-staff.md` | Written | `phone:chat/team_pages#_StaffOpen` |
| Remove someone from the business | Action | Staff, Remove beside their name | Team, the person, Remove from the business | No | `team/your-staff.md` | Written | `api:POST /v1/staff/{user}/remove` `route:/staff` `phone:chat/team_pages#_PersonOpen` |
| A removed person's open tasks come back to whoever gave them | Message | The bell | No, the phone has no list of these | WhatsApp, Telegram or Slack, else their Taskiem chat | `team/your-staff.md` | Written | `api:POST /v1/staff/{user}/remove` `bell:api/staff_tasks#tellAboutIn` `whatsapp:taskiem_update` |
| You cannot remove yourself | Limit | Staff | Team | No | `team/your-staff.md` | Written | `api:POST /v1/staff/{user}/remove` |
| Only an owner can remove an owner, and a business keeps at least one | Limit | Staff, and Members & keys | Team | No | `team/your-staff.md` | Written | `api:POST /v1/staff/{user}/remove` `api:DELETE /v1/members/{user}/roles/{role}` `role:owner` |
| The words beside a person on the phone: In, Late, Gone, Off | Screen | No | Team, Your staff | No | `team/your-staff.md` | Written | `phone:chat/team_pages#_StaffOpen` |
| How many are in and how many are late, before opening the page | Screen | No | Today, Your team, Staff | In the briefing | `team/your-staff.md` | Written | `phone:chat/today_tab#TodayTab` `api/chat_briefing.go` |
| An admin sees only the last 4 digits of staff phone numbers | Limit | Staff | Team | No | `team/your-staff.md` | Written | `api/staff.go` `role:admin` |
| Removing a person stops their repeating tasks, and gives the tasks they gave to whoever removed them | Limit | Staff, Remove | The person, Remove from the business | No | `team/your-staff.md` | Written | `api:POST /v1/staff/{user}/remove` `api/staff_tasks.go` |
| Removing a person unlinks the account they are paid to and their Payrolla employee | Limit | Staff, Remove | The person, Remove from the business | No | `team/your-staff.md` | Written | `api:POST /v1/staff/{user}/remove` `api/staff.go` |
| To the owners: a removed person is still in Payrolla | Message | The bell | No, the phone has no list of these | WhatsApp or Telegram, unless turned off | `team/your-staff.md` | Written | `api/payroll_team_heard.go` `engine/alerts/owners.go` |
| A person who joined with no name shows as Someone, or as an empty line that cannot be opened on the web | Limit | Staff | Team | "who is in" says Someone | `team/your-staff.md` | Written | `route:/staff` `api/chat_invites.go` |

## Add staff by phone number

How to invite someone with just their mobile number, and how they join from WhatsApp without an email.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add staff: send someone an invitation | Action | Staff, Add staff, Send the invitation | Team, Add staff | Type "add Tunde 0803 123 4567 as cashier", or "invite +2348012345678 as viewer" | `team/add-staff.md` | Written | `web:pages/Staff#AddStaff` `phone:chat/team_pages#_AddStaff` `api:POST /v1/staff/invites` `api/chat_invites.go` |
| Their name | Setting | Staff, Add staff | Team, Add staff | In the message, "add Tunde ..." | `team/add-staff.md` | Written | `web:pages/Staff#AddStaff` `phone:chat/team_pages#_AddStaff` `api:POST /v1/staff/invites` |
| Their mobile number, typed or picked from the saved ones | Setting | Staff, Add staff | Team, Add staff | In the message | `team/add-staff.md` | Written | `web:pages/Staff#AddStaff` `phone:chat/team_pages#_AddStaff` `api:POST /v1/staff/invites` |
| What they do: Cashier, Shift manager, Admin, another ready-made role or one of your own | Setting | Staff, Add staff | Team, Add staff | In the message, "... as cashier" | `team/add-staff.md` | Written | `web:pages/Staff#AddStaff` `phone:chat/team_pages#_AddStaff` `api:POST /v1/staff/invites` `role:cashier` `role:shift_manager` `role:admin` |
| To the person invited: who invited them, to what business and as what, with Join and Stop | Message | No | No | WhatsApp | `team/add-staff.md` | Written | `whatsapp:taskiem_invite` `api:POST /v1/staff/invites` `api/staff.go` |
| Join the business from the invitation: Join, agree to the terms, Yes | Action | No | No | Tap Join on WhatsApp, or type "join"; Yes to the terms is a button only | `team/add-staff.md` | Written | `whatsapp:taskiem_invite` `api/chat_invites.go` |
| Say no to the invitation | Action | No | No | Tap Stop or No, or type "stop" | `team/add-staff.md` | Written | `whatsapp:taskiem_invite` `api/chat_invites.go` |
| Invitations waiting for an answer | Screen | Staff, Waiting to join | Team, Waiting to join, with the days left | No | `team/add-staff.md` | Written | `route:/staff` `phone:chat/team_pages#_StaffOpen` |
| Send the invitation again | Action | Staff, Waiting to join, Send again | Team, tap the invitation, Send the invitation again | No | `team/add-staff.md` | Written | `api:POST /v1/staff/invites/{id}/send` `phone:chat/team_pages#_StaffOpen` |
| Cancel an invitation | Action | Staff, Waiting to join, Cancel | Team, tap the invitation, Cancel the invitation | No | `team/add-staff.md` | Written | `api:DELETE /v1/staff/invites/{id}` `phone:chat/team_pages#_StaffOpen` |
| Invite someone on Telegram: forward them a link, and they share their own number to join | Action | No | No | On Telegram, type "invite +2348012345678 as viewer" | `team/add-staff.md` | Written | `api/chat_invites.go` |
| Invite someone in your Slack workspace | Action | No | No | On Slack, type "invite @ada as viewer" | `team/add-staff.md` | Written | `api/chat_invites.go` |
| Ask to join a business from its Slack workspace | Action | No | No | On Slack, tap Ask to join | `team/add-staff.md` | Written | `api/chat_invites.go` |
| To the owners: someone in your Slack workspace asks to join, with Viewer, Operator and Decline | Message | No | No | Each owner's linked Slack, WhatsApp and Telegram | `team/add-staff.md` | Written | `api/chat_invites.go` |
| An invitation works for 7 days | Limit | Staff, Waiting to join | Team, Waiting to join | Said when it is sent | `team/add-staff.md` | Written | `api/chat_invites.go` `api:POST /v1/staff/invites` |
| The same invitation can be sent again only after 5 minutes | Limit | Staff, Send again | Team, Send the invitation again | No | `team/add-staff.md` | Written | `api:POST /v1/staff/invites/{id}/send` `api/staff.go` |
| A person's name is at most 80 characters | Limit | Staff, Add staff | Team, Add staff | No | `team/add-staff.md` | Written | `api:POST /v1/staff/invites` `api/staff.go` |
| You cannot give someone a role that can do things you cannot, and only an owner makes an owner | Limit | Staff, Add staff, and Members & keys | Team, Add staff | Said when you try | `team/add-staff.md` | Written | `api:POST /v1/staff/invites` `api:POST /v1/members` `api/roles.go` |
| To those who can add staff: a person joined, and as what | Message | The bell | No, the phone has no list of these | WhatsApp, Telegram or Slack | `team/add-staff.md` | Written | `api/chat_invites.go` `bell:api/bills#tellPeopleSent` |
| "Invited Tunde as cashier" in the Taskiem chat of whoever added them | Message | Chat, Taskiem | Chats, Taskiem | Their linked chats | `team/add-staff.md` | Written | `api/staff.go` `api/chat_changes.go` |
| Add someone without saying the role: Taskiem asks what they will do | Action | Chat, Taskiem | Chats, Taskiem | Type "add Tunde 0803 123 4567 to my staff" | `team/add-staff.md` | Written | `api/chat_office_find.go` |
| Change the role or name of an invitation still waiting, by adding the same number again | Action | Staff, Add staff | Team, Add staff | "add ... as ..." again | `team/add-staff.md` | Written | `api:POST /v1/staff/invites` `api/staff.go` |
| Someone already on the staff who is invited gets the new role as well as the old one | Limit | Staff, Add staff | Team, Add staff | "invite ... as ..." | `team/add-staff.md` | Written | `api:POST /v1/staff/invites` `api/chat_invites.go` |
| Someone already on Taskiem with that WhatsApp joins with the account they have, with no terms to agree to | Action | No | No | Tap Join on WhatsApp | `team/add-staff.md` | Written | `whatsapp:taskiem_invite` `api/chat_invites.go` |
| An invitation made on Slack is not listed or cancelled anywhere; one made on Telegram can be cancelled, not sent again | Limit | No | No | No | `team/add-staff.md` | Written | `api/staff.go` `api/chat_invites.go` |
| Those who add staff are told when an invited person says no; when the 7 days end, the invitation stays listed for two weeks as ran out | Limit | No | No | No | `team/add-staff.md` | Written | `api/chat_invites.go` |
| Leave a business by yourself: it cannot be done, an owner or admin removes you | Action | No | No | No | `team/add-staff.md` | Written | `api:POST /v1/staff/{user}/remove` |

## A staff member's page

One person's page: how they are doing, their job and pay for your records, their usual hours and where you pay them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A staff member's page | Screen | Staff, tap the name | Team, tap the person | No | `team/a-staff-members-page.md` | Written | `route:/staff/:user` `phone:chat/team_pages#StaffPersonPage` `phone:chat/team_pages#_PersonOpen` |
| How they are doing: hours, time keeping, sales, handovers, orders worked and tasks | Screen | Their page, Today, This week or This month | Their page, Today, This week or This month | No | `team/a-staff-members-page.md` | Written | `route:/staff/:user` `phone:chat/team_pages#_PersonOpen` `api/staff_figures.go` |
| Your own figures: your hours, sales and tasks | Screen | No | No | Type "my day", "my week" or "my month"; also in the Taskiem chat on the web and phone | `team/a-staff-members-page.md` | Written | `api/staff_figures.go` |
| Job title | Setting | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | Written | `web:pages/StaffPerson#EditProfile` `phone:chat/team_pages#_EditProfile` `api:PUT /v1/staff/{user}/profile` |
| The day they started | Setting | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | Written | `web:pages/StaffPerson#EditProfile` `phone:chat/team_pages#_EditProfile` `api:PUT /v1/staff/{user}/profile` |
| Pay, for your records: an amount an hour, a day, a week or a month | Setting | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | Written | `web:pages/StaffPerson#EditProfile` `phone:chat/team_pages#_EditProfile` `api:PUT /v1/staff/{user}/profile` |
| Usual hours for each day, from and to | Setting | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | Written | `web:pages/StaffPerson#EditProfile` `phone:chat/team_pages#_EditProfile` `api:PUT /v1/staff/{user}/profile` |
| Note about them | Setting | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | Written | `web:pages/StaffPerson#EditProfile` `phone:chat/team_pages#_EditProfile` `api:PUT /v1/staff/{user}/profile` |
| Where we pay them: one of the business's saved bank accounts | Setting | Their page, Link an account or Change | Their page, Where we pay them | No | `team/a-staff-members-page.md` | Written | `web:pages/StaffPerson#ChooseAccount` `phone:chat/team_pages#_PersonOpen` `api/staff_profile.go` |
| Take their bank account off their page | Action | Their page, Unlink | Their page, Where we pay them | No | `team/a-staff-members-page.md` | Written | `route:/staff/:user` `phone:chat/team_pages#_PersonOpen` `api/staff_profile.go` |
| Pay them | Action | Their page, Pay | Their page, Pay | No | `team/a-staff-members-page.md` | Written | `route:/staff/:user` `phone:chat/team_pages#_PersonOpen` |
| Call them, or write to them on WhatsApp | Action | No | Their page, Call or WhatsApp | No | `team/a-staff-members-page.md` | Written | `phone:chat/team_pages#_PersonOpen` |
| Only an owner sets where someone is paid, with their passkey (or, on the web, a code from an authenticator app) | Limit | Their page | Their page | No | `team/a-staff-members-page.md` | Written | `web:pages/StaffPerson#ChooseAccount` `phone:chat/team_pages#_PersonOpen` `api/staff_profile.go` |
| A job title is at most 60 characters, a note 500 | Limit | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | Written | `api:PUT /v1/staff/{user}/profile` `api/staff_profile.go` |
| Pay for your records is at most ₦1,000,000,000 | Limit | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | Written | `api:PUT /v1/staff/{user}/profile` `api/staff_profile.go` |
| One set of hours a day; an end before the start is the next day | Limit | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | Written | `api:PUT /v1/staff/{user}/profile` `api/staff_clock.go` |
| What Taskiem counts as late, and as a day they did not come: 15 minutes, and 3 hours, after the usual start | Limit | Their page, Time keeping | Their page, Hours worked | "my week" | `team/a-staff-members-page.md` | Written | `api/staff_figures.go` |
| New usual hours count for days already past too | Limit | Their page, Change | Their page, Change | No | `team/a-staff-members-page.md` | Written | `api/staff_figures.go` `api:PUT /v1/staff/{user}/profile` `api/staff_profile.go` |
| Which days of the week they came, were late or missed | Screen | No | Their page, This week | No | `team/a-staff-members-page.md` | Written | `phone:chat/team_pages#_PersonOpen` `api/staff_figures.go` |
| Staff cannot open their own page or see the pay and note kept about them | Limit | Staff | Team | No | `team/a-staff-members-page.md` | Written | `route:/staff/:user` `api/staff_profile.go` |
| The figures show today, this week or this month only | Limit | Their page | Their page | "my day", "my week", "my month" | `team/a-staff-members-page.md` | Written | `api/staff_figures.go` |

## Clock in and out

How staff say they have started and finished work in chat, and what you are told when someone is late.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Clock in when you start work | Action | In your Taskiem chat, type "in" or choose Clock in | In your Taskiem chat, type "in" or tap Clock in | Type "in" or "clock in" on WhatsApp, Telegram or in the Taskiem chat | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` `api/chat_actions.go` |
| Clock out when you finish | Action | In your Taskiem chat, type "out" or choose Clock out | In your Taskiem chat, type "out" or tap Clock out | Type "out" or "clock out" | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` `api/chat_actions.go` |
| Send where you are with your clock-in | Action | No | No | On WhatsApp or Telegram, share your location after "in" | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` `api/telegram.go` |
| Where someone clocked in | Screen | Staff, Today, where | No | No | `team/clock-in-and-out.md` | Written | `route:/staff` |
| To those who run the business: a person has not clocked in, and when they were due | Message | The bell | No, the phone has no list of these | WhatsApp, Telegram and Slack if linked, or else the Taskiem chat | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` |
| You are told when someone is 15 minutes late, once a day | Limit | The bell | No | In chat | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` |
| Nobody is told of a start more than 3 hours ago | Limit | The bell | No | In chat | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` |
| A shift left open is closed 4 hours past its usual end, at that end | Limit | Staff, Today, closed by Taskiem | Team, closed by Taskiem | No | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` `route:/staff` `phone:chat/team_pages#_StaffOpen` |
| With no usual hours set, a shift left open is closed after 16 hours | Limit | Staff, Today, closed by Taskiem | Team, closed by Taskiem | No | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` `route:/staff` `phone:chat/team_pages#_StaffOpen` |
| A location goes with a clock-in for 30 minutes after "in" | Limit | No | No | On WhatsApp or Telegram | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` |
| Only those who run the business see who is in | Limit | Staff | Team | Said when you type "who is in" | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` `route:/staff` |
| See who is in, and who has not come yet | Action | Staff, Today | Today, Your team, Staff | Type "who is in" | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` |
| Usual hours decide who is late: with none, nobody is told | Limit | Their page, Change | Their page, Change | No | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` `api:PUT /v1/staff/{user}/profile` |
| A clock-in up to 2 hours before the usual start counts for that shift | Limit | Staff, Today | Team | "who is in" | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` |
| Nobody can add, correct or delete a clock-in or clock-out | Limit | No | No | No | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` |
| Owners and admins have no Clock in or Clock out tool and type the words | Limit | Chat, Taskiem, Tools | Chats, Taskiem, Tools | No | `team/clock-in-and-out.md` | Written | `web/src/pages/TaskiemChat.tsx` `phone:chat/taskiem#TaskiemScreen` |
| Clocking out lets go of the orders you were working on | Limit | Chat, Taskiem | Chats, Taskiem | Type "out" | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` |
| Handing a shift over clocks you out | Limit | Staff, Today, handed over | Team, handed over | No | `team/clock-in-and-out.md` | Written | `api/chat_briefing.go` |
| Where online orders are shared out to sales people who clock in, one who is out is given none | Limit | No | No | No | `team/clock-in-and-out.md` | Written | `engine/desk/desk.go` |
| Said in a voice note, clocking in or out waits for a tap | Limit | Chat, Taskiem | Chats, Taskiem | A voice note | `team/clock-in-and-out.md` | Written | `api/chat_office_find.go` |
| To the person: Taskiem closed the shift they left open, and when | Message | The bell | A notification, if Alerts is on | WhatsApp, Telegram, Slack or the Taskiem chat | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` |
| Correct a shift: when it began and ended | Action | Staff, Today or another Day, Correct | No | No | `team/clock-in-and-out.md` | Written | `web:pages/Staff#CorrectShift` `api:PUT /v1/staff/clock/{id}` |
| Only an owner or an admin corrects hours, and an admin never their own | Limit | Staff, Correct | No | No | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` |
| To the person: your hours were corrected | Message | The bell | A notification, if Alerts is on | WhatsApp, Telegram, Slack or the Taskiem chat | `team/clock-in-and-out.md` | Written | `api/staff_clock.go` |

## Give someone a task

How to ask a person, or anyone with a role, to do something, by a time or again and again.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Give a task | Action | Tasks, Give a task | Tasks, Give a task | Type "@Tunde count the float by 7am", or "@any cashier ..." for anyone in the role, then Yes. Or "staff", Give someone a task | `team/give-a-task.md` | Written | `web:pages/Tasks#GiveTask` `web/src/pages/Tasks.tsx` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` `chat:staff.give` |
| What is to be done | Setting | Give a task | Give a task | In the message | `team/give-a-task.md` | Written | `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` |
| Who it is for: a person, or anyone in a role (the first to take it has it) | Setting | Give a task | Give a task | The name or role after @ | `team/give-a-task.md` | Written | `web:pages/Tasks#WhoSelect` `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` |
| When: any time, by a time, every day or every week | Setting | Give a task, Any time, By a time, Every day or Every week | Give a task, Any time, By a time, Daily or Weekly | "by 3pm", "every day at 7am" or "every Friday at 4pm", in the message | `team/give-a-task.md` | Written | `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` |
| The day, the weekday and the time it is due | Setting | Give a task | Give a task | In the message | `team/give-a-task.md` | Written | `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` |
| A photo when it is done | Setting | Give a task | Give a task | End the message with "with a photo" | `team/give-a-task.md` | Written | `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` |
| Give an order, invoice, bill, supplier order or low stock item to someone | Action | On its card in the chat, or on the alert for one low item, Give this to… | On its card in the chat, or on the alert for one low item, Give this to… | In words only: "@Tunde pack order AD-XUWHK3 by 3pm" | `team/give-a-task.md` | Written | `web:pages/Tasks#GiveTask` `phone:chat/give_task#GiveTask` `api:POST /v1/staff/tasks` `web/src/pages/ChatRefCard.tsx` `mobile/lib/chat/ref_card.dart` |
| To the person: a new task, with Done and Can't; to everyone in the role, with I'll do it | Message | The bell | A notification, if Alerts is on | WhatsApp, Telegram or Slack, else their Taskiem chat | `team/give-a-task.md` | Written | `whatsapp:taskiem_staff_task` `bell:api/staff_tasks#tellAboutIn` `api:POST /v1/staff/tasks` |
| A task is at most 200 characters | Limit | Give a task | Give a task | In the message | `team/give-a-task.md` | Written | `api:POST /v1/staff/tasks` `api/staff_tasks.go` |
| A task given for a day with no time is due at 6pm | Limit | No | No | "@Tunde ... on Friday" | `team/give-a-task.md` | Written | `api/staff_tasks.go` |
| Give yourself a task: a reminder at its time, that nobody else sees | Action | Give a task, your own name | Give a task, your own face | Type "remind me tomorrow at 10 to call Bisi" | `team/give-a-task.md` | Written | `web:pages/Tasks#WhoSelect` `phone:chat/give_task#GiveTask` `api/chat_office_do.go` |
| A task given from a card closes by itself when the order is ready, completed or cancelled, or the invoice is paid or cancelled | Limit | Tasks | Tasks | No | `team/give-a-task.md` | Written | `api/staff_tasks.go` |
| A repeating task comes just after midnight on its day; today's comes at once if its time has not passed | Limit | Give a task, Every day or Every week | Give a task, Daily or Weekly | "every day at 7am" | `team/give-a-task.md` | Written | `api:POST /v1/staff/tasks` `api/staff_tasks.go` |
| Somebody whose only role is Sales person or Gate cannot open Tasks: they hear only on a linked WhatsApp or Telegram | Limit | Give a task | Give a task | "@any sales ..." | `team/give-a-task.md` | Written | `api/desk.go` |

## Tasks: do them and follow them

How staff answer a task, and how you see what is done, late or passed on.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Tasks: yours, everyone's and the repeating ones | Screen | Side menu, Tasks, Mine or Everyone's | Today, Your team, Your tasks: Yours, Everyone's or Repeating | Type "my tasks" | `team/do-and-follow-tasks.md` | Written | `route:/tasks` `web/src/pages/TaskBoard.tsx` `phone:chat/team_pages#TasksPage` `phone:chat/team_pages#_TasksOpen` `chat:staff.mine` |
| Tasks inside your Taskiem chat | Screen | Taskiem chat, the Tasks tile | Taskiem chat, the Tasks tile | Type "my tasks" | `team/do-and-follow-tasks.md` | Written | `web:pages/Tasks#TasksSheet` `phone:chat/team_pages#TasksPage` `chat:staff.mine` |
| Take a task given to your role | Action | Tasks, I'll do it | Tasks, I'll do it | Tap I'll do it | `team/do-and-follow-tasks.md` | Written | `api:POST /v1/staff/tasks/{id}/take` `web/src/pages/TaskBoard.tsx` `phone:chat/team_pages#_TasksOpen` |
| Say a task is done | Action | Tasks, Done | Tasks, Done | Type "done", or "done 2" for the second, or tap Done | `team/do-and-follow-tasks.md` | Written | `api:POST /v1/staff/tasks/{id}/done` `web:pages/TaskBoard#DoneButton` `phone:chat/team_pages#_TasksOpen` `whatsapp:taskiem_staff_task` |
| Send the photo a task asks for | Action | Tasks, Done, with a photo | Tasks, Done, then Take a photo or Choose from your photos | Type "done", then send the photo | `team/do-and-follow-tasks.md` | Written | `api:POST /v1/staff/tasks/{id}/done` `web:pages/TaskBoard#DoneButton` `phone:chat/team_pages#_TasksOpen` `api/staff_tasks.go` |
| Say you can't do a task, and why | Action | Tasks, Can't, Send it back | Tasks, tap the task, Can't do it, Send it back | Type "can't" and the reason; the Can't button sends no reason | `team/do-and-follow-tasks.md` | Written | `api:POST /v1/staff/tasks/{id}/cant` `web:pages/Tasks#CantTask` `phone:chat/team_pages#_Why` `whatsapp:taskiem_staff_task` |
| Remind the person | Action | Tasks, Everyone's, Remind | Tasks, Everyone's, Remind | Tap Remind under the message that a task is late | `team/do-and-follow-tasks.md` | Written | `api:POST /v1/staff/tasks/{id}/remind` `web/src/pages/TaskBoard.tsx` `phone:chat/team_pages#_TasksOpen` |
| Give a task to someone else | Action | Tasks, Everyone's, Give to someone else | Tasks, Everyone's, tap the task, Give to someone else | No | `team/do-and-follow-tasks.md` | Written | `api:POST /v1/staff/tasks/{id}/give` `web:pages/Tasks#PassTask` `web:pages/Tasks#WhoSelect` `phone:chat/team_pages#_TasksOpen` |
| Call a task off | Action | Tasks, Everyone's, Call off | Tasks, Everyone's, tap the task, Call it off | No | `team/do-and-follow-tasks.md` | Written | `api:DELETE /v1/staff/tasks/{id}` `web/src/pages/TaskBoard.tsx` `phone:chat/team_pages#_TasksOpen` |
| Stop a repeating task | Action | Tasks, Everyone's, Repeating, Stop | Tasks, Repeating, Stop | No | `team/do-and-follow-tasks.md` | Written | `api:DELETE /v1/staff/task-repeats/{id}` `web/src/pages/Tasks.tsx` `phone:chat/team_pages#_TasksOpen` |
| See the photo sent with a task | Action | Tasks, See the photo | Tasks, tap the task, See the photo | No | `team/do-and-follow-tasks.md` | Written | `web/src/pages/TaskBoard.tsx` `phone:chat/team_pages#_TasksOpen` |
| To the person: a task is due soon | Message | The bell | A notification, if Alerts is on | WhatsApp, Telegram or Slack, else their Taskiem chat | `team/do-and-follow-tasks.md` | Written | `bell:api/staff_tasks#tellAboutIn` `api/staff_tasks.go` |
| To the person: you were reminded of a task, it was given to someone else, or it was called off | Message | The bell | A notification, if Alerts is on | WhatsApp, Telegram or Slack, else their Taskiem chat | `team/do-and-follow-tasks.md` | Written | `bell:api/staff_tasks#tellAboutIn` `api:POST /v1/staff/tasks/{id}/remind` `api:DELETE /v1/staff/tasks/{id}` |
| To whoever gave it: the task is done, can't be done, or is late | Message | The bell | A notification, if Alerts is on | WhatsApp, Telegram or Slack, else their Taskiem chat | `team/do-and-follow-tasks.md` | Written | `bell:api/staff_tasks#tellAboutIn` `api:POST /v1/staff/tasks/{id}/done` `api:POST /v1/staff/tasks/{id}/cant` |
| The reminder before a task is due comes 30 minutes before | Limit | The bell | No | In chat | `team/do-and-follow-tasks.md` | Written | `api/staff_tasks.go` |
| After "DONE", the photo is waited for 30 minutes | Limit | No | No | In chat | `team/do-and-follow-tasks.md` | Written | `api/staff_tasks.go` |
| A task's photo is at most 10 MB | Limit | Tasks, Done, with a photo | Tasks, Done, with a photo | In chat | `team/do-and-follow-tasks.md` | Written | `api:POST /v1/staff/tasks/{id}/done` `engine/media/image.go` |
| A reason is at most 300 characters | Limit | Tasks, Can't | Tasks, Can't do it | In the message | `team/do-and-follow-tasks.md` | Written | `api:POST /v1/staff/tasks/{id}/cant` `web:pages/Tasks#CantTask` `phone:chat/team_pages#_Why` |
| Everyone's shows the tasks closed in the last week | Limit | Tasks, Everyone's | Tasks, Everyone's | No | `team/do-and-follow-tasks.md` | Written | `route:/tasks` `api/staff_tasks.go` |
| Only an owner, an admin, a shift manager or an operator gives, reminds, passes on and calls off tasks | Limit | Tasks | Tasks | Gives and reminds, in chat | `team/do-and-follow-tasks.md` | Written | `api:POST /v1/staff/tasks` `engine/access/access.go` |
| A person can be reminded of one task once in 10 minutes | Limit | Tasks, Everyone's, Remind | Tasks, Everyone's, Remind | Remind | `team/do-and-follow-tasks.md` | Written | `api:POST /v1/staff/tasks/{id}/remind` `api/staff_tasks.go` |
| Nobody can say a task is done for somebody else | Limit | Tasks, Everyone's | Tasks, Everyone's | No | `team/do-and-follow-tasks.md` | Written | `api:POST /v1/staff/tasks/{id}/done` `api/staff_tasks.go` |
| In the Taskiem chat, a task's buttons work while it is open; other buttons only on the newest message, for 30 minutes | Limit | Taskiem chat | Taskiem chat | No | `team/do-and-follow-tasks.md` | Written | `api/chat_history.go` |
| When a person is removed, their open tasks go back to whoever gave them, and their repeating ones stop | Limit | Tasks | Tasks | No | `team/do-and-follow-tasks.md` | Written | `api/staff_tasks.go` `api/staff.go` |

## Hand a shift over

How a shift manager counts the cash and passes the shop on, and what those who run the business are told.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Hand the shift over | Action | Taskiem chat: tools, Handover for a shift manager; "menu", Sales, Hand over a shift for the others | Taskiem chat: tools, Handover for a shift manager; "menu", Sales, Hand over a shift for the others | Write "hand over my shift": it answers with a link to the form | `team/hand-a-shift-over.md` | Written | `web:pages/ChatStaff#HandoverSheet` `phone:chat/sell_sheet#HandoverSheet` `phone:chat/sell_sheet#_HandoverSheetOpen` `api:POST /v1/chat-handover` `chat:sales.handover` |
| The shift so far: sold since the last handover and how it was paid, orders still open, deliveries and what is low | Screen | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | Written | `web:pages/ChatStaff#HandoverSheet` `phone:chat/sell_sheet#_HandoverSheetOpen` |
| Cash counted, against the cash sales since the last handover: as sold, short or over | Setting | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | Written | `web:pages/ChatStaff#HandoverSheet` `phone:chat/sell_sheet#_HandoverSheetOpen` `api:POST /v1/chat-handover` |
| A note for the next shift (optional) | Setting | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | Written | `web:pages/ChatStaff#HandoverSheet` `phone:chat/sell_sheet#_HandoverSheetOpen` `api:POST /v1/chat-handover` |
| To every owner, admin, shift manager and operator but the one handing over: what was sold, and whether the cash is short or over | Message | The bell | A notification, if Alerts is on | WhatsApp, Telegram or Slack, if linked | `team/hand-a-shift-over.md` | Written | `api:POST /v1/chat-handover` `api/chat_briefing.go` `api/bills.go` |
| The note is taken up to 300 characters | Limit | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | Written | `api:POST /v1/chat-handover` `api/chat_briefing.go` |
| Handing over again within 30 minutes, with nobody else's in between, replaces the first count | Limit | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | Written | `api/chat_briefing.go` `api/staff_figures.go` |
| Handing over clocks you out | Limit | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | Written | `api/chat_briefing.go` `api/staff_clock.go` |
| Only an owner, an admin, a shift manager or an operator hands a shift over; a cashier, a builder, an auditor and a viewer can only see the form | Limit | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | Written | `api:POST /v1/chat-handover` `api/chat_briefing.go` |
| The figures are the whole business's, from the last handover (from midnight before the first one ever); cash put in or taken out is not counted | Limit | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | Written | `api/chat_briefing.go` `engine/stock/sales.go` |
| A person can hand over 3 times in 10 minutes | Limit | Hand the shift over | Hand the shift over | No | `team/hand-a-shift-over.md` | Written | `api:POST /v1/chat-handover` `api/chat_briefing.go` |

## Members and their roles

How to add someone by email, give or take a role, and withdraw an invitation, on the web.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Members & keys: everybody in the business and their roles | Screen | Side menu, Team, Members & keys | No | No | `team/members-and-roles.md` | Written | `route:/members` |
| Add a member by email | Action | Members, Invite someone | No, use Add staff | No | `team/members-and-roles.md` | Written | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Email | Setting | Members, Invite someone | No | No | `team/members-and-roles.md` | Written | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Name | Setting | Members, Invite someone | No | No | `team/members-and-roles.md` | Written | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Password, if you want to choose it | Setting | Members, Invite someone | No | No | `team/members-and-roles.md` | Written | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Roles | Setting | Members, Invite someone | No | No | `team/members-and-roles.md` | Written | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Business roles | Setting | Members, Invite someone | No | No | `team/members-and-roles.md` | Written | `web:pages/Members#BusinessRoles` `web:pages/Members#AddMember` `api:POST /v1/members` |
| A new business role | Setting | Members, Invite someone | No | No | `team/members-and-roles.md` | Written | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Take a role from someone | Action | Members, the × on the role beside their name | No | No | `team/members-and-roles.md` | Written | `api:DELETE /v1/members/{user}/roles/{role}` `route:/members` |
| Pending invitations: people added by email who have not accepted | Screen | Members, Pending invitations | No | No | `team/members-and-roles.md` | Written | `route:/members` |
| Send the email again to somebody who has not accepted | Action | Members, Pending invitations, Send the email again | No | No | `team/members-and-roles.md` | Written | `api:POST /v1/invitations/{user}/send` |
| Withdraw an invitation | Action | Members, Pending invitations, Withdraw | No | No | `team/members-and-roles.md` | Written | `api:DELETE /v1/invitations/{user}` |
| Remove a member's passkeys when they have lost them | Action | Team, Members & keys, Remove passkeys | No | No | `team/members-and-roles.md` | Written | `api:DELETE /v1/members/{user}/passkeys` |
| A password chosen for them has at least 12 characters | Limit | Members, Invite someone | No | No | `team/members-and-roles.md` | Written | `api:POST /v1/members` `web:pages/Members#AddMember` |
| Someone who already uses Taskiem must accept before they join, unless their email is on a domain you verified | Limit | Members, Invite someone | No | No | `team/members-and-roles.md` | Written | `api:POST /v1/members` `api/auth.go` |
| Give somebody already in the business one more role, by adding them again with the same email | Action | Members, Invite someone | No | No | `team/members-and-roles.md` | Written | `web:pages/Members#AddMember` `api:POST /v1/members` |
| Taking somebody's only role removes them from the business, and gives their open tasks back to whoever gave each one | Limit | Members, the × on the role | No | No | `team/members-and-roles.md` | Written | `api:DELETE /v1/members/{user}/roles/{role}` `api/roles.go` |
| Nobody is sent a message when one more role is given, or one is taken | Message | No | No | No | `team/members-and-roles.md` | Written | `api:POST /v1/members` `api/auth.go` |
| Someone new with no password joins with the link in the email; a password cannot be added for them later | Limit | Members, Invite someone | No | No | `team/members-and-roles.md` | Written | `api:POST /v1/members` `api/auth.go` |
| You can give or take only roles that do no more than you may, and only an owner makes an owner | Limit | Members, Invite someone; the × on a role | No | No | `team/members-and-roles.md` | Written | `api/roles.go` `api/auth.go` |
| Your own email must be confirmed before you add people | Limit | Members, Invite someone | No | No | `team/members-and-roles.md` | Written | `api/onboarding.go` |
| To someone added by email: the invitation with its link, or that they were added | Message | No | No | By email | `team/members-and-roles.md` | Written | `api/auth.go` `api/partnerpeople.go` |

## Accept an invitation

How someone invited by email sets up their account and joins.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Accept your invitation, from the link in the email a company that manages the business sends | Screen | The link in the email | The link opens in the phone's browser | No | `team/accept-an-invitation.md` | Written | `web:pages/AcceptInvitation#AcceptInvitation` `api:POST /v1/auth/invitation/options` |
| Your name | Setting | Accept your invitation | No | No | `team/accept-an-invitation.md` | Written | `web:pages/AcceptInvitation#AcceptInvitation` `api:POST /v1/auth/invitation/accept` |
| Create a passkey and join | Action | Accept your invitation | No | No | `team/accept-an-invitation.md` | Written | `web:pages/AcceptInvitation#AcceptInvitation` `api:POST /v1/auth/invitation/accept` |
| Accept or decline an invitation when you already have an account | Action | Account or You, Invitations, Accept or Decline | You, Invitations, Join or Decline | No | `team/accept-an-invitation.md` | Written | `api:POST /v1/me/invitations/{tenant}/accept` `api:POST /v1/me/invitations/{tenant}/decline` `phone:screens/you#YouHome` |
| The link in the email works once, for 7 days, and a newer one replaces it | Limit | The link in the email | No | No | `team/accept-an-invitation.md` | Written | `api/invitationlinks.go` `api:POST /v1/auth/invitation/accept` |
| "You are invited to ... on Taskiem", the email with a link for somebody new, or telling somebody with an account to sign in | Message | Email | Email | No | `team/accept-an-invitation.md` | Written | `api/partnerpeople.go` |
| "this invitation link is not valid", when it expired, was used or was withdrawn | Message | Accept your invitation | The browser | No | `team/accept-an-invitation.md` | Written | `api/invitationlinks.go` |
| A step asked before the business opens (passkey, code or company sign-in) | Message | You, after Accept | You, after Join | No | `team/accept-an-invitation.md` | Written | `web/src/pages/You.tsx` `mobile/lib/screens/you.dart` |
| Leave a business yourself | Action | No | No | No | `team/accept-an-invitation.md` | Written | `api/roles.go` |
| The business is not told when you accept or decline an invitation made by email | Message | No | No | No | `team/accept-an-invitation.md` | Written | `api/auth.go` `api/invitations.go` |

## What each role may do

Every role that comes with Taskiem, and what its holder may and may not do.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Owner: everything, and the only ready-made role that changes billing, pays from the wallet, turns parts on, and adds or removes owners | Setting | Members, Roles | No | "... as owner" | `team/what-each-role-may-do.md` | Written | `role:owner` `engine/access/access.go` |
| Admin: almost everything, but not billing, paying from the wallet, payroll, encryption keys, turning parts on, or approvals other than the shop's orders | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as admin" | `team/what-each-role-may-do.md` | Written | `role:admin` `engine/access/access.go` |
| Cashier: sells, keeps the stock and lists, works the orders, and sees invoices and all the money figures, without changing them | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as cashier" | `team/what-each-role-may-do.md` | Written | `role:cashier` `engine/access/access.go` |
| Shift manager: a cashier's work, plus making invoices, writing down money, selling on credit, giving tasks, handing the shift over and writing to linked businesses | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as shift manager" | `team/what-each-role-may-do.md` | Written | `role:shift_manager` `engine/access/access.go` |
| Builder: makes and starts workflows, and keeps the lists, but does not publish | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as builder" | `team/what-each-role-may-do.md` | Written | `role:builder` `engine/access/access.go` |
| Operator: starts, stops and settles runs, handles invoices, money and schools, gives tasks and asks for withdrawals, but does not open the shop's orders | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as operator" | `team/what-each-role-may-do.md` | Written | `role:operator` `engine/access/access.go` |
| Approver: decides approvals that name approver or nobody in particular, and sees workflows and runs | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as approver" | `team/what-each-role-may-do.md` | Written | `role:approver` `engine/access/access.go` |
| Auditor: sees everything a viewer sees, and the audit log, and changes nothing | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as auditor" | `team/what-each-role-may-do.md` | Written | `role:auditor` `engine/access/access.go` |
| Viewer: sees workflows, runs, lists, invoices and schools, and changes nothing | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as viewer" | `team/what-each-role-may-do.md` | Written | `role:viewer` `engine/access/access.go` |
| Gate: only the school gate screen, never an amount | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as gate" | `team/what-each-role-may-do.md` | Written | `role:gate` `engine/access/access.go` |
| Sales person: only the orders the desk gave them | Setting | Members, Roles; Staff, Add staff | Team, Add staff | "... as sales" | `team/what-each-role-may-do.md` | Written | `role:sales` `engine/access/access.go` |
| Business role: a name such as Payroll approver, which only decides approvals that name it | Setting | Members, Invite someone, Business roles | No, only decides on Approvals | No | `team/what-each-role-may-do.md` | Written | `web:pages/Members#BusinessRoles` `api/roles.go` |
| Someone with more than one role may do what any of them allows | Limit | Members | No | No | `team/what-each-role-may-do.md` | Written | `engine/access/access.go` `route:/members` |
| Your own role in the business that is open | Screen | Bottom of the menu, under your name | Settings, at the top | No | `team/what-each-role-may-do.md` | Written | `web/src/App.tsx` `phone:screens/settings_more#_YouCardState` |
| The roles that come with Taskiem, how many hold each, and what each holds | Screen | Members, Roles | No | No | `team/what-each-role-may-do.md` | Written | `route:/members` |
| An admin can give only roles that do no more than an admin does: not owner, approver or gate | Limit | Members, Invite someone | Team, Add staff | "... as approver" | `team/what-each-role-may-do.md` | Written | `api/roles.go` |
| A page or button your role does not include says "You do not have access to this. An owner can give it to you, under Team." | Message | Any page | Any page | "Your role in ... does not include this" | `team/what-each-role-may-do.md` | Written | `engine/access/access.go` |
| A business keeps at least one owner | Limit | Members, the × on owner | No | No | `team/what-each-role-may-do.md` | Written | `api/roles.go` |

## Make your own role

How to name a set of permissions and give it to people.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Make a role | Action | Members, Roles, New role | No | No | `team/make-your-own-role.md` | Written | `web:pages/Members#EditRole` `api:PUT /v1/roles/{name}` |
| Change a role | Action | Members, Roles, Edit | No | No | `team/make-your-own-role.md` | Written | `web:pages/Members#EditRole` `api:PUT /v1/roles/{name}` |
| Delete a role | Action | Members, Roles, Delete | No | No | `team/make-your-own-role.md` | Written | `api:DELETE /v1/roles/{name}` `route:/members` |
| Name of the role | Setting | New role, Name | No | No | `team/make-your-own-role.md` | Written | `web:pages/Members#EditRole` `api:PUT /v1/roles/{name}` |
| Description | Setting | New role | No | No | `team/make-your-own-role.md` | Written | `web:pages/Members#EditRole` `api:PUT /v1/roles/{name}` |
| Permissions | Setting | New role | No | No | `team/make-your-own-role.md` | Written | `web:pages/Members#EditRole` `api:PUT /v1/roles/{name}` |
| A role's name is 2 to 48 small letters, digits or underscores, starts with a letter, and cannot be changed later | Limit | New role, Name | No | No | `team/make-your-own-role.md` | Written | `api:PUT /v1/roles/{name}` `api/roles.go` |
| A role needs at least one permission, and none that you do not have | Limit | New role, Permissions | No | No | `team/make-your-own-role.md` | Written | `api:PUT /v1/roles/{name}` `api/roles.go` |
| A role people still hold cannot be deleted | Limit | Members, Roles, Delete | No | No | `team/make-your-own-role.md` | Written | `api:DELETE /v1/roles/{name}` `api/roles.go` |
| A role that comes with Taskiem cannot be changed | Limit | Members, Roles, built-in | No | No | `team/make-your-own-role.md` | Written | `api:PUT /v1/roles/{name}` `api/roles.go` |
| Your own roles need the Enterprise & Regulated plan | Limit | Members, Roles, New role | No | No | `team/make-your-own-role.md` | Written | `api:PUT /v1/roles/{name}` `api/server.go` |
| What each permission in the list allows | Screen | New role, Permissions | No | No | `team/make-your-own-role.md` | Written | `web:pages/Members#EditRole` `engine/access/access.go` |
| Choose a role of your own for a new member of staff | Action | Staff, Add staff, What they do; Members, Invite someone | Team, Add staff, What they do | "add ... as payer" | `team/make-your-own-role.md` | Written | `web/src/pages/Staff.tsx` `mobile/lib/chat/team_pages.dart` `api/chat_invites.go` |
| Changing a role changes it at once for everybody who holds it | Limit | Members, Roles, Edit | No | No | `team/make-your-own-role.md` | Written | `api:PUT /v1/roles/{name}` `api/roles.go` |
| New role with the name of a role you have replaces that role | Limit | Members, Roles, New role | No | No | `team/make-your-own-role.md` | Written | `api:PUT /v1/roles/{name}` `api/roles.go` |
| The roles Taskiem makes for you: bursar and desk manager (Enterprise plan), exam officer, head teacher and teacher (every plan) | Screen | Members, Roles | No | No | `team/make-your-own-role.md` | Written | `api/schools.go` `api/desk.go` `api/schools_results.go` |
| A new role cannot take the name of one there is | Limit | New role, Permissions | No | No | `team/make-your-own-role.md` | Written | `api/roles.go` `web:pages/Members#EditRole` |
| A plan without roles of your own cannot be chosen or paid for while the list has one, the school results roles included | Limit | Billing, Plans | No | No | `team/make-your-own-role.md` | Written | `engine/billing/change.go` `api/schools_results.go` |

## The audit log

The record of who did what in the business, and how to check that nobody changed it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Audit log | Screen | Side menu, Settings, Audit log | No | No | `team/audit-log.md` | Written | `route:/audit` `role:auditor` |
| Find entries by what was done, with a code word or a part of one | Action | Audit log, Filter by action | No | No | `team/audit-log.md` | Written | `route:/audit` |
| Verify chain: check that no entry was changed or removed | Action | Audit log, Verify chain | No | No | `team/audit-log.md` | Written | `route:/audit` |
| Anchors: the sealed marks kept of the log | Screen | Audit log, Anchors | No | No | `team/audit-log.md` | Written | `route:/audit` |
| The page shows the latest 200 entries, or the latest 200 of one action | Limit | Audit log | No | No | `team/audit-log.md` | Written | `route:/audit` |
| Export the whole log as a file; the export is itself recorded | Action | Audit log, Export | No | No | `team/audit-log.md` | Written | `route:/audit` |
| One entry: the action, who, on what, its number, the time and the details | Screen | Audit log | No | No | `team/audit-log.md` | Written | `route:/audit` `web/src/lib/audit.ts` |
| An auditor sees codes in place of people's names | Limit | Audit log | No | No | `team/audit-log.md` | Written | `web/src/pages/Audit.tsx` |
| What the common action words mean | Screen | Audit log | No | No | `team/audit-log.md` | Written | `route:/audit` |
| Writing down cash or an expense by hand makes no entry; removing one does | Limit | Audit log | No | No | `team/audit-log.md` | Written | `api/money.go` |

## Confirm a decision from WhatsApp

Another page's part.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Confirm your decision, from the link in WhatsApp | Screen | The link in WhatsApp | No, the link opens in the browser | The link comes on WhatsApp | `building/approvals.md` | Written | `route:/handoff` `web:pages/Handoff#Handoff` |
| Confirm with your passkey | Action | Confirm your decision | No | No | `building/approvals.md` | Written | `web:pages/Handoff#Handoff` `api:POST /v1/whatsapp/handoff/{token}` |
| Confirm with a 6-digit code from your authenticator app | Action | Confirm your decision | No | No | `building/approvals.md` | Written | `web:pages/Handoff#Handoff` `api:POST /v1/whatsapp/handoff/{token}` |
| What waits for your approval, from the chat's menu | Screen | Taskiem chat, Waiting for your approval | Taskiem chat, Waiting for your approval | Type "approvals" | `building/approvals.md` | Written | `chat:staff.approvals` |
| Who asked is shown on the request | Screen | Approvals | The card in the Taskiem chat | In the message, Asked by | `building/approvals.md` | Written | `api/approvals.go` `web/src/pages/Approvals.tsx` `api/whatsapp_approvals.go` |
| A request that is not yours to decide says why, with no buttons | Limit | Approvals | Today, Needs you; the card in the Taskiem chat | In the message | `building/approvals.md` | Written | `api/approvals.go` `api/whatsapp_approvals.go` |

## Codes and updates on WhatsApp

Messages Taskiem sends on WhatsApp that other pages explain.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| To you: a 6-digit code, to link your WhatsApp | Message | No | No | WhatsApp | `settings/link-whatsapp.md` | Written | `whatsapp:taskiem_otp` `api/whatsapp.go` |
| To you: a code to sign in or sign up with WhatsApp | Message | No | No | WhatsApp | `settings/signing-in.md` | Written | `whatsapp:taskiem_otp` `api/chat_signin.go` `api/app_signup.go` |
| To a customer or anyone outside the business who asked for updates: a workflow's message, when they have not written in the last 24 hours | Message | No | No | WhatsApp | `chat/people-you-message.md` | Written | `whatsapp:taskiem_update` `api/reach.go` |
| The same update with a Reply in Taskiem button, when the business offers its chat link | Message | No | No | WhatsApp | `chat/people-you-message.md` | Written | `whatsapp:taskiem_update_chat` `api/reach.go` |
