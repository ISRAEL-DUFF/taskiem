# Payroll: everything in it

What a business can see, do and be told about its payroll in Taskiem. Payrolla works the payroll out and pays it; Taskiem shows it, prepares it, has it approved with Payrolla's code, and gives each person their payslip.

## Payroll and its payrolls

What the Payroll page shows, how to open it, and who sees it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Payroll: the business's payrolls, newest first | Screen | Money, Payroll | Payroll (Taskiem menu, Pay, Payroll; or Your payments, Pay together) | The menu's Pay, Payroll; or type "open payroll" | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` `chat:pay.payroll` |
| See the newest payroll that is not cancelled as a card in the chat | Action | The Taskiem chat | The Taskiem chat | Type "payroll" or "show payroll"; "payroll for november" for another month | `payroll/payroll-page.md` | Written | `chat:pay.payroll` `api/payroll_runs_chat.go` |
| See the latest payroll's total, pay day and people | Action | Payroll, the green panel (Last paid or Latest payroll) | Payroll, the green panel | Type "payroll" | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` |
| Compare up to five months' pay in bars | Action | No | Payroll, the green panel | No | `payroll/payroll-page.md` | Written | `phone:chat/payroll_page#PayrollPage` |
| See what comes before deductions for the latest payroll | Action | Payroll, the green panel, Before deductions | No (it is on the payroll itself) | No | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` |
| Show older payrolls | Action | Payroll, Each payroll, Show more | Payroll, Runs, Show more | No | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` |
| Open Payroll's other pages (Team, Account changes, My pay, Staff in Payrolla, Tax and pension, Payroll settings) | Action | Payroll, the list at the bottom | Payroll, under People, Yours and Payrolla | No | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` |
| What a payroll's status means: Draft, Waiting for approval, Approved, Locked, Paying, Paid, Partly paid, Cancelled, Failed | Message | Payroll and each payroll | Payroll and each payroll | On the payroll's card | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` `web/src/lib/payroll.ts` |
| A sign that this is Payrolla's test mode and no one is paid | Message | Payroll, the Test mark by the company's name | Payroll, "Payrolla's test mode" | No | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` |
| Payroll is empty: no payroll yet | Message | Payroll | Payroll, "No payroll runs yet" | The chat says "There's no payroll in Payrolla yet" | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` |
| Payrolla did not answer, or does not allow this | Message | On each payroll page | On each payroll page | The chat says so | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` `api/payroll.go` |
| Only people whose role may see, prepare or approve payroll see it (the owner alone, unless a role is given it) | Limit | Payroll is not in the menu | Payroll is not on Payments; somebody who may only prepare or approve finds it on You | "open payroll" is refused; "payroll" is not understood | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` `engine/access/access.go` |
| See how far this month's payroll has gone | Action | Payroll, This month | Payroll, the green panel | Type "payroll" | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` `api/payroll_runs.go` |
| Payrolla is not connected, or is no longer connected | Message | Payroll | Payroll | The chat says so | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` `api/payroll.go` |
| Connected with a key: Connect again in one step so you can run payroll here | Message | Payroll, for an owner | Payroll, for an owner | No | `payroll/payroll-page.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` |

## Connect Payrolla

How to connect, reconnect or disconnect the business's Payrolla, in one step or with a key.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Payroll settings | Screen | Payroll, Payroll settings | Payroll, Payroll settings | Type "payroll settings" for how it is set up, with a link | `payroll/connect-payrolla.md` | Written | `route:/payroll/settings` `phone:chat/payroll_settings#PayrollSettingsPage` `phone:chat/payroll_settings#_SettingsOpen` `phone:chat/payroll_schedules#_SetupOpen` |
| Connect Payrolla in one step | Action | Payroll settings, Payrolla, Connect Payrolla | Payroll settings, Connect Payrolla, which opens Taskiem on the web | Type "connect payrolla" for a link | `payroll/connect-payrolla.md` | Written | `web:pages/PayrollSettings#ConnectCard` `api:POST /v1/payroll/connect` `phone:chat/payroll_settings#_SettingsOpen` `api/connect_links.go` |
| Which Payrolla: Live (real money) or Test (practice) | Setting | Payroll settings, Which Payrolla (only where both are offered) | No, it is chosen on the web | No | `payroll/connect-payrolla.md` | Written | `web:pages/PayrollSettings#ConnectCard` `api:POST /v1/payroll/connect` |
| Sign up to Payrolla and connect ("I'm not on Payrolla yet") | Action | Payroll settings, I'm not on Payrolla yet, then Sign up and connect | No, the phone opens the web | No | `payroll/connect-payrolla.md` | Written | `web:pages/PayrollSettings#ConnectCard` `api:POST /v1/payroll/connect` |
| RC number (if you have one) | Setting | Payroll settings, after I'm not on Payrolla yet | No | No | `payroll/connect-payrolla.md` | Written | `web:pages/PayrollSettings#ConnectCard` `api:POST /v1/payroll/connect` |
| At most 20 characters in the RC number | Limit | Payroll settings, RC number | No | No | `payroll/connect-payrolla.md` | Written | `web:pages/PayrollSettings#ConnectCard` `api/payroll_connect.go` |
| Connect Payrolla with a key instead | Action | Payroll settings, Use a key instead, which opens Connections: Paste details instead | No | No | `payroll/connect-payrolla.md` | Written | `web:pages/PayrollSettings#ConnectCard` `route:/connections` |
| Reconnect Payrolla when it is no longer connected, or was connected with a key | Action | Payroll or Payroll settings, Reconnect Payrolla | Payroll or Payroll settings, Reconnect Payrolla, which opens the web | Type "connect payrolla" for a link | `payroll/connect-payrolla.md` | Written | `web:pages/PayrollSettings#ConnectCard` `phone:chat/payroll_page#PayrollPage` `phone:chat/payroll_settings#_SettingsOpen` `api:POST /v1/payroll/connect` |
| Remove the old key in Payrolla after reconnecting | Action | Payroll settings, the note after connecting (done in Payrolla) | No | No | `payroll/connect-payrolla.md` | Written | `route:/payroll/settings` |
| Disconnect Payrolla | Action | Payroll settings, Disconnect Payrolla, then Disconnect or Keep it. One connected with a key: Build, Connections, Disconnect | No | No | `payroll/connect-payrolla.md` | Written | `route:/payroll/settings` `api:DELETE /v1/connections/{id}` |
| Payrolla is no longer connected | Message | Payroll and Payroll settings; others than the owner see "Payroll isn't connected right now" | Payroll and Payroll settings, the same | The chat says so | `payroll/connect-payrolla.md` | Written | `route:/payroll` `phone:chat/payroll_page#PayrollPage` `phone:chat/payroll_settings#_SettingsOpen` |
| Only the owner connects, reconnects or disconnects Payrolla | Limit | Payroll settings ("Ask the owner to connect Payrolla") | Payroll settings, the same | "connect payrolla" is refused to others | `payroll/connect-payrolla.md` | Written | `api:POST /v1/payroll/connect` `api/payroll_connect.go` |
| "Payrolla is no longer connected", told to every owner when Taskiem is removed in Payrolla | Message | Notifications, and by email | Notifications | The owner's linked WhatsApp or Telegram | `payroll/connect-payrolla.md` | Written | `api/payroll_connect.go` |
| "Delete Taskiem's old Payrolla key", told to every owner after reconnecting from a key | Message | Notifications, and by email | Notifications | The owner's linked WhatsApp or Telegram | `payroll/connect-payrolla.md` | Written | `api/payroll_connect.go` |
| The connection was refused in Payrolla, was too slow (10 minutes) or finished in another browser | Message | Payroll settings, at the top | On the web | The page the link opened | `payroll/connect-payrolla.md` | Written | `route:/payroll/settings` `api/oauthconnections.go` |
| A connect link from a chat works once, for 15 minutes, for the person who asked | Limit | No | No | Type "connect payrolla" | `payroll/connect-payrolla.md` | Written | `api/connect_links.go` |
| "Payrolla was disconnected", told to every other owner | Message | Notifications, and by email | Notifications | The owner's linked WhatsApp or Telegram | `payroll/connect-payrolla.md` | Written | `api/payroll_connect.go` |

## How payroll is set up

The setup kept in Payrolla, shown in Taskiem to read, and where to change it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| How your payroll is set up | Screen | Payroll settings, How your payroll is set up | Payroll settings, How payroll is set up | Type "payroll settings" | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` `phone:chat/payroll_schedules#_SetupOpen` `api/payroll_reports_chat.go` |
| How often people are paid (shown only) | Setting | Payroll settings | How payroll is set up | In the answer to "payroll settings" | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` `api/payroll_reports.go` |
| State you pay tax to (shown only) | Setting | Payroll settings | How payroll is set up | In the answer to "payroll settings" | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` `api/payroll_reports.go` |
| Someone else approves (shown only) | Setting | Payroll settings | How payroll is set up | In the answer to "payroll settings" | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` `api/payroll_reports.go` |
| How payroll is paid for (shown only) | Setting | Payroll settings | How payroll is set up | In the answer to "payroll settings" | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` `api/payroll_reports.go` |
| PAYE tax number, and the warning when it is not on file (shown only) | Setting | Payroll settings | How payroll is set up | In the answer to "payroll settings" | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` `api/payroll_reports.go` |
| Tax (PAYE) in force or not (shown only) | Setting | Payroll settings, Deductions in force | How payroll is set up, Deductions in force | In the answer to "payroll settings" | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` `api/payroll_reports.go` |
| Pension, and how much each side pays (shown only) | Setting | Payroll settings, Deductions in force | How payroll is set up, Deductions in force | In the answer to "payroll settings" | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` `api/payroll_reports.go` |
| Housing fund (NHF), and its rate (shown only) | Setting | Payroll settings, Deductions in force | How payroll is set up, Deductions in force | In the answer to "payroll settings" | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` `api/payroll_reports.go` |
| Health insurance (NHIS) in force or not (shown only) | Setting | Payroll settings, Deductions in force | How payroll is set up, Deductions in force | In the answer to "payroll settings" | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` `api/payroll_reports.go` |
| See since when the deductions are in force | Action | Payroll settings, "In force since" | No | No | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `web/src/pages/PayrollSchedules.tsx` |
| Payrolla has no deductions set up yet | Message | Payroll settings | How payroll is set up, "No deductions yet" | In the answer to "payroll settings" | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` `api/payroll_reports.go` |
| Change in Payrolla (opens Payrolla) | Action | Payroll settings, Change in Payrolla | How payroll is set up, Change in Payrolla | No, the answer says to change it in Payrolla | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` |
| Only people who may see, prepare or approve payroll see how it is set up | Limit | "You do not have access to this." (also to somebody who may only prepare) | Payroll is not shown (also to those who may only prepare or approve) | "payroll settings" is answered "Sorry, I did not understand that." | `payroll/payroll-setup.md` | Written | `api/payroll_reports.go` `api/payroll_reports_chat.go` |
| None of the setup can be changed in Taskiem | Limit | Payroll settings, Change in Payrolla | How payroll is set up, "Change any of it in Payrolla." | The answer says so | `payroll/payroll-setup.md` | Written | `route:/payroll/settings` `phone:chat/payroll_schedules#PayrollSetupPage` |

## Who can approve payroll, and linking your Payrolla account

Who in Payrolla may approve and pay, and how each links their own account once with a code.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Who can approve in Payrolla | Screen | Payroll settings, Who can approve in Payrolla | Payroll settings, Who can approve in Payrolla | No | `payroll/link-payrolla-account.md` | Written | `route:/payroll/settings` `phone:chat/payroll_settings#PayrollSettingsPage` `phone:chat/payroll_settings#_SettingsOpen` `web:pages/PayrollSettings#ApproversSection` |
| Link my Payrolla account | Action | Payroll settings, Link my Payrolla account | Payroll settings, Link | No, the chat sends you to Payroll settings | `payroll/link-payrolla-account.md` | Written | `web:pages/PayrollSettings#LinkSheet` `phone:chat/payroll_settings#PayrollLinkSheet` `api:POST /v1/payroll/approvers/{user}/link` `api:POST /v1/payroll/approvers/{user}/link/confirm` |
| Send a new code while linking | Action | In the linking sheet, Send a new code | In the linking sheet, Send a new code | No | `payroll/link-payrolla-account.md` | Written | `web:pages/PayrollSettings#LinkSheet` `phone:chat/payroll_settings#PayrollLinkSheet` `api:POST /v1/payroll/approvers/{user}/link` |
| Unlink a Payrolla account (your own; the owner, anyone's) | Action | Payroll settings, Unlink (at once, no question) | Payroll settings, Unlink, then Unlink or Keep it | No | `payroll/link-payrolla-account.md` | Written | `route:/payroll/settings` `phone:chat/payroll_settings#_SettingsOpen` `api:DELETE /v1/payroll/approvers/{user}/link` |
| "Looks like you (same email)", "Not linked", "Linked to…" and "No phone for codes yet" beside each approver | Message | Payroll settings | Payroll settings | No | `payroll/link-payrolla-account.md` | Written | `route:/payroll/settings` `phone:chat/payroll_settings#_SettingsOpen` `web/src/lib/payroll.ts` |
| The code from Payrolla to link an account (to that account's own phone, email or authenticator app) | Message | Sent by Payrolla | Sent by Payrolla | No | `payroll/link-payrolla-account.md` | Written | `api:POST /v1/payroll/approvers/{user}/link` `api/payroll_connect.go` |
| A person is linked to one Payrolla account at a time | Limit | Payroll settings, "You're linked to another Payrolla account. Unlink it first." | Payroll settings, the same | No | `payroll/link-payrolla-account.md` | Written | `api:POST /v1/payroll/approvers/{user}/link` `api/payroll_connect.go` |
| Too many codes asked for: try again in 10 minutes | Limit | On the code sheet | On the code sheet | The chat says so | `payroll/link-payrolla-account.md` | Written | `api:POST /v1/payroll/approvers/{user}/link` `api/payroll_connect.go` |
| A code that is wrong, expired, used or locked after too many tries | Message | In the linking sheet | In the linking sheet | No | `payroll/link-payrolla-account.md` | Written | `api:POST /v1/payroll/approvers/{user}/link/confirm` `api/payroll_connect.go` |
| What each person may do in Payrolla: Owner, Admin or Approver; Approves, Pays | Message | Payroll settings, Who can approve in Payrolla | Payroll settings, the same | No | `payroll/link-payrolla-account.md` | Written | `route:/payroll/settings` `web/src/lib/payroll.ts` |
| Only the owner unlinks somebody else; only those who may approve can link | Limit | Payroll settings | Payroll settings | No | `payroll/link-payrolla-account.md` | Written | `api:DELETE /v1/payroll/approvers/{user}/link` `api/payroll_connect.go` |
| "No one in Payrolla can approve payroll yet." | Message | Payroll settings | Payroll settings | No | `payroll/link-payrolla-account.md` | Written | `route:/payroll/settings` |

## Staff in Payrolla: who each staff member is

How to match the business's staff in Taskiem with the people in Payrolla, so names show and payslips reach them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Staff in Payrolla | Screen | Payroll, Staff in Payrolla | Payroll, Staff in Payrolla | No | `payroll/staff-in-payrolla.md` | Written | `route:/payroll/staff` `phone:chat/payroll_page#PayrollStaffPage` `phone:chat/payroll_page#_StaffOpen` |
| Confirm a suggested match (same email or same phone) | Action | Staff in Payrolla, Confirm | Staff in Payrolla, To confirm, Confirm | No | `payroll/staff-in-payrolla.md` | Written | `route:/payroll/staff` `phone:chat/payroll_page#_StaffOpen` `api:PUT /v1/staff/{user}/payrolla` |
| Choose who a staff member is in Payrolla, or change it | Action | Staff in Payrolla, Choose or Change | Staff in Payrolla, Choose, or tap a linked person | No | `payroll/staff-in-payrolla.md` | Written | `web:pages/Payroll#ChooseEmployee` `phone:chat/payroll_page#_StaffOpen` `api:PUT /v1/staff/{user}/payrolla` |
| Unlink a staff member from Payrolla | Action | Staff in Payrolla, Unlink (the browser asks first) | Staff in Payrolla, Unlink, then Unlink or Keep it | No | `payroll/staff-in-payrolla.md` | Written | `route:/payroll/staff` `phone:chat/payroll_page#_StaffOpen` `api:PUT /v1/staff/{user}/payrolla` |
| See on a staff member's page who they are in Payrolla | Action | Staff, the person, In Payrolla | Team, the person, In Payrolla | No | `payroll/staff-in-payrolla.md` | Written | `route:/staff/:user` `phone:chat/team_pages#StaffPersonPage` |
| See how many staff are linked | Action | No | Staff in Payrolla, "Linked … of … staff" | No | `payroll/staff-in-payrolla.md` | Written | `phone:chat/payroll_page#PayrollStaffPage` |
| Employees in Payrolla who are not linked to any staff | Message | No | Staff in Payrolla, at the bottom | No | `payroll/staff-in-payrolla.md` | Written | `phone:chat/payroll_page#PayrollStaffPage` |
| Only an owner says who someone is in Payrolla | Limit | Staff in Payrolla, "Only an owner says who someone is in Payrolla." | Staff in Payrolla, "An owner links staff to Payrolla" | No | `payroll/staff-in-payrolla.md` | Written | `api:PUT /v1/staff/{user}/payrolla` `api/payroll.go` |
| One person in Payrolla is linked to one staff member only | Limit | Staff in Payrolla: "Another staff member is already that employee in Payrolla." | Staff in Payrolla, the same | No | `payroll/staff-in-payrolla.md` | Written | `api:PUT /v1/staff/{user}/payrolla` `api/payroll.go` |
| Find an employee by name while choosing | Action | No | Staff in Payrolla, Choose, Find a name (when there are more than five) | No | `payroll/staff-in-payrolla.md` | Written | `phone:chat/payroll_page#_StaffOpen` |
| See when a staff member was linked, and by whom | Action | Staff in Payrolla, "Linked ... by ..." | Staff in Payrolla, "linked by ..." (no date) | No | `payroll/staff-in-payrolla.md` | Written | `route:/payroll/staff` `phone:chat/payroll_page#_StaffOpen` |
| A staff member taken off the team is unlinked | Limit | Staff | Team | No | `payroll/staff-in-payrolla.md` | Written | `api/staff.go` |
| At most 500 employees are read from Payrolla | Limit | Staff in Payrolla | Staff in Payrolla | No | `payroll/staff-in-payrolla.md` | Written | `api/payroll.go` |

## The payroll team

Everyone on the payroll, and changing their details or pay, or ending their employment.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Payroll team: everyone in Payrolla, their pay and account | Screen | Payroll, Team | Payroll, Team | Type "payroll team" | `payroll/payroll-team.md` | Written | `route:/payroll/team` `web:pages/PayrollTeam#PayrollTeamPage` `phone:chat/payroll_team#PayrollTeamPage` `phone:chat/payroll_team#_TeamOpen` `api/chat_office_find.go` |
| The chat names at most 6 people on the payroll, then says how many more | Limit | No | No | In the answer to "payroll team" | `payroll/payroll-team.md` | Written | `api/chat_office_find.go` |
| Open one person on the payroll: their pay and account | Action | Payroll, Team, on their row | Payroll, Team, tap the person | No | `payroll/payroll-team.md` | Written | `web:pages/PayrollTeam#PayrollTeamPage` `phone:chat/payroll_team#PayrollPersonSheet` `phone:chat/payroll_team#_TeamOpen` |
| See what everyone is paid a month together | Action | No | Payroll, Team, at the top | No | `payroll/payroll-team.md` | Written | `phone:chat/payroll_team#_TeamOpen` |
| Change someone's first or last name | Action | Payroll, Team, Change | No | No | `payroll/payroll-team.md` | Written | `web:pages/PayrollTeam#ChangeSheet` `api:PATCH /v1/payroll/team/{employee}` |
| Change someone's email | Action | Payroll, Team, Change | Payroll, Team, the person, Change details or pay | No | `payroll/payroll-team.md` | Written | `web:pages/PayrollTeam#ChangeSheet` `phone:chat/payroll_team#PayrollChangeSheet` `api:PATCH /v1/payroll/team/{employee}` |
| Change someone's department | Action | Payroll, Team, Change | Payroll, Team, the person, Change details or pay | Type "move Zainab to sales" | `payroll/payroll-team.md` | Written | `web:pages/PayrollTeam#ChangeSheet` `phone:chat/payroll_team#PayrollChangeSheet` `api:PATCH /v1/payroll/team/{employee}` `api/payroll_chat_words.go` |
| Change someone's monthly pay | Action | Payroll, Team, Change, Monthly pay | Payroll, Team, the person, Change details or pay, Monthly pay | Type "raise Zainab's pay to 500k from January" | `payroll/payroll-team.md` | Written | `web:pages/PayrollTeam#ChangeSheet` `phone:chat/payroll_team#PayrollChangeSheet` `api:PATCH /v1/payroll/team/{employee}` `api/payroll_chat_words.go` |
| New pay starts | Setting | Payroll, Team, Change | Payroll, Team, the person, Change details or pay | Say "from January" at the end | `payroll/payroll-team.md` | Written | `web:pages/PayrollTeam#ChangeSheet` `phone:chat/payroll_team#PayrollChangeSheet` `api/payroll_chat_words.go` |
| End someone's employment, from today | Action | Payroll, Team, End employment | Payroll, Team, the person, End employment | Type "end Musa's employment" or "remove Musa from payroll" | `payroll/payroll-team.md` | Written | `web:pages/PayrollTeam#EndSheet` `phone:chat/payroll_team#_TeamOpen` `api:POST /v1/payroll/team/{employee}/end` `api/payroll_chat_words.go` |
| To the owners when linked staff leave the business: "Still in Payrolla", asking whether to end their employment there too | Message | The bell | No, the phone has no list of these | Their linked WhatsApp or Telegram, unless turned off | `payroll/payroll-team.md` | Written | `api/payroll_team_heard.go` `api/staff_profile.go` |
| A phone number is changed in Payrolla, not in Taskiem | Limit | Payroll, Team, Change | Payroll, Team, Change details or pay | No | `payroll/payroll-team.md` | Written | `web:pages/PayrollTeam#ChangeSheet` `phone:chat/payroll_team#PayrollChangeSheet` `api/payroll_team.go` |
| Ending employment takes effect today: a later last day can't be set | Limit | On the sheet | On the question | In the question | `payroll/payroll-team.md` | Written | `web:pages/PayrollTeam#EndSheet` `phone:chat/payroll_team#_TeamOpen` `api:POST /v1/payroll/team/{employee}/end` |
| A monthly pay of at most ₦100,000,000 | Limit | No | No | When changing pay, or adding a bonus or deduction | `payroll/payroll-team.md` | Written | `api/payroll_chat_words.go` |
| Changing the monthly pay on the form removes the split into basic, housing and transport, and turns pension on; the chat keeps both | Limit | Payroll, Team, Change | Payroll, Team, Change details or pay | The question says the parts stay as they are | `payroll/payroll-team.md` | Written | `web/src/lib/payrollteam.ts` `phone:chat/payroll_team#PayrollChangeSheet` `api/payroll_chat_words.go` |
| A change of pay does not wait for an approval | Limit | Payroll, Team, Change | Payroll, Team, Change details or pay | After Yes | `payroll/payroll-team.md` | Written | `api/payroll_team.go` |
| A role with payroll.approve alone does not open Team | Limit | "You do not have access to this" | Team does not open | "payroll team" gives the names | `payroll/payroll-team.md` | Written | `api/payroll_team.go` `api/chat_office_find.go` |
| Staff not in Payrolla: your staff who are linked to nobody on the payroll | Screen | Payroll, Team, at the end | Payroll, Team, at the end | No | `payroll/payroll-team.md` | Written | `web:pages/PayrollTeam#PayrollTeamPage` `phone:chat/payroll_team#_TeamOpen` |

## Add someone to payroll

How to put a person on the payroll with their pay and bank account, from any surface.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add someone to payroll | Action | Payroll, Team, Add someone | Payroll, Team, Add someone | Type "add Musa to payroll", then fill the form it gives | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AddSheet` `web:pages/PayrollTeam#Frame` `phone:chat/payroll_team#PayrollAddSheet` `api:POST /v1/payroll/team` `api/payroll_add.go` |
| Add a staff member who is not in Payrolla yet (the form is filled in from them) | Action | Payroll, Team, Staff not in Payrolla, Add to payroll; or Staff, the person, Add to payroll | Payroll, Team, Staff not in Payrolla, Add | Type "add Musa to payroll" | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#PayrollTeamPage` `web:pages/PayrollTeam#AddSheet` `phone:chat/payroll_team#PayrollAddSheet` `route:/staff/:user` `api:POST /v1/payroll/team` |
| The Add someone form opened inside Telegram, for one hour | Screen | No, it is Telegram's | No, it is Telegram's | On Telegram, after "add Musa to payroll" | `payroll/add-to-payroll.md` | Written | `route:/tg/payroll-add/:tenant` `web:pages/PayrollTeam#Frame` `api:POST /v1/telegram/payroll/{tenant}/team` `api:POST /v1/telegram/payroll/{tenant}/name-check` |
| The Add someone form opened inside WhatsApp (a link instead, where forms are not set up) | Screen | No, it is WhatsApp's | No, it is WhatsApp's | On WhatsApp, after "add Musa to payroll" | `payroll/add-to-payroll.md` | Written | `api/payroll_add_flow.go` `engine/whatsapp/flows_payroll.go` |
| First name and last name | Setting | Add someone | Add someone, Who | In the form | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AddSheet` `phone:chat/payroll_team#PayrollAddSheet` `api:POST /v1/payroll/team` |
| Phone and email (one of them is needed, for the payslip) | Setting | Add someone | Add someone, Who | In the form | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AddSheet` `phone:chat/payroll_team#PayrollAddSheet` `api:POST /v1/payroll/team` |
| Start date | Setting | Add someone | Add someone, Who | In the form | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AddSheet` `phone:chat/payroll_team#PayrollAddSheet` `api:POST /v1/payroll/team` |
| Department | Setting | Add someone | Add someone, Who | In the form | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AddSheet` `phone:chat/payroll_team#PayrollAddSheet` `api:POST /v1/payroll/team` |
| Monthly pay | Setting | Add someone | Add someone, Pay | In the form | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AddSheet` `phone:chat/payroll_team#PayrollAddSheet` `api:POST /v1/payroll/team` |
| Split into basic, housing and transport | Setting | Add someone | Add someone, Pay | In the WhatsApp and Telegram form | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AddSheet` `phone:chat/payroll_team#PayrollAddSheet` `api:POST /v1/payroll/team` `engine/whatsapp/flows_payroll.go` `web:pages/PayrollTeam#PartsFields` |
| Pension is taken from this pay | Setting | Add someone | Add someone, Pay | In the form | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AddSheet` `phone:chat/payroll_team#PayrollAddSheet` `api:POST /v1/payroll/team` |
| Bank and account number | Setting | Add someone | Add someone, Salary account | In the form, never as a chat message | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AccountFields` `phone:chat/payroll_team#_AccountFields` `phone:chat/payroll_team#_pickBank` `api:POST /v1/payroll/team` |
| Check the account: see the bank's name for it before saving (where Taskiem can't look it up, it shows after saving) | Action | Add someone or New account, Check the account | Add someone or New salary account, Check the account | In the form | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AccountFields` `phone:chat/payroll_team#_AccountFields` `api:POST /v1/payroll/name-check` `api:POST /v1/telegram/payroll/{tenant}/name-check` |
| The card in the chat: "Add … to payroll", then who was added and the account's last four digits | Message | The Taskiem chat | The Taskiem chat | "Added Musa Bello — Access Bank ••2222" on WhatsApp and Telegram | `payroll/add-to-payroll.md` | Written | `web/src/pages/PayrollTeam.tsx` `phone:chat/payroll_team#PayrollAddSheet` `api/payroll_add.go` |
| An account number is 10 digits | Limit | Add someone, New account, My pay | The same forms | In the form | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AccountFields` `phone:chat/payroll_team#_AccountFields` `api/payroll_team.go` |
| Basic, housing and transport can't add up to more than the monthly pay | Limit | Add someone | Add someone | In the form | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AddSheet` `phone:chat/payroll_team#PayrollAddSheet` `api/payroll_team.go` |
| At most 80 characters in a name or a department | Limit | Add someone | Add someone | In the form | `payroll/add-to-payroll.md` | Written | `web:pages/PayrollTeam#AddSheet` `phone:chat/payroll_team#PayrollAddSheet` `api/payroll_team.go` |
| Someone already in Payrolla, or a phone number already used there, can't be added again | Limit | Add someone | Add someone | The chat says so | `payroll/add-to-payroll.md` | Written | `api:POST /v1/payroll/team` `api/payroll_team.go` |
| A new person's first account is used at once, with no approval | Limit | Add someone | Add someone | In the form | `payroll/add-to-payroll.md` | Written | `api/payroll_team.go` |
| The form needs a bank account: somebody without one is added in Payrolla | Limit | Add someone | Add someone | In the form | `payroll/add-to-payroll.md` | Written | `web/src/lib/payrollteam.ts` `phone:chat/payroll_team#PayrollAddSheet` |
| The start date on the phone: 2 years back to the end of next year | Limit | No | Add someone, Who | No | `payroll/add-to-payroll.md` | Written | `phone:chat/payroll_team#PayrollAddSheet` |

## New salary accounts and approving them

Asking for someone's new salary account, and how another approver approves or rejects it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Ask for a new salary account for someone | Action | Payroll, Team, New account, Ask for the change | Payroll, Team, the person, New salary account, Ask for the change | Type "change Zainab's salary account"; it gives the link to the form | `payroll/account-changes.md` | Written | `web:pages/PayrollTeam#BankSheet` `web:pages/PayrollTeam#AccountFields` `phone:chat/payroll_team#PayrollBankSheet` `api:POST /v1/payroll/team/{employee}/bank` `api/payroll_chat_words.go` |
| Account changes: new accounts waiting | Screen | Payroll, Account changes | Payroll, Account changes | Type "account changes" | `payroll/account-changes.md` | Written | `route:/payroll/account-changes` `phone:chat/payroll_team#PayrollChangesPage` `api/payroll_chat_words.go` |
| Approve a new salary account with the code from Payrolla | Action | Payroll, Account changes, Approve | Payroll, Account changes, Decide | Type "approve Zainab's account change", then the code (WhatsApp and Telegram); elsewhere it opens the page | `payroll/account-changes.md` | Written | `web:pages/PayrollTeam#ApproveSheet` `phone:chat/payroll_team#PayrollApproveSheet` `api:POST /v1/payroll/bank-changes/{change}/code` `api:POST /v1/payroll/bank-changes/{change}/approve` |
| Reject a new salary account, saying why | Action | Payroll, Account changes, Reject | Payroll, Account changes, Decide, Reject | Type "reject Zainab's account change, wrong bank" | `payroll/account-changes.md` | Written | `web:pages/PayrollTeam#RejectSheet` `phone:chat/payroll_team#PayrollRejectSheet` `api:POST /v1/payroll/bank-changes/{change}/reject` |
| See a new salary account that waits for an approver, when you cannot approve it | Screen | Payroll, Account changes | Payroll, Account changes, the change | No | `payroll/account-changes.md` | Written | `phone:chat/payroll_team#PayrollHeldChangeSheet` |
| Take back a change you asked for yourself, if you may approve payroll | Action | Payroll, Account changes, Reject | Payroll, Account changes, tap it | Type "reject Zainab's account change, my mistake" | `payroll/account-changes.md` | Written | `web:pages/PayrollTeam#RejectSheet` `phone:chat/payroll_team#PayrollRejectSheet` `api:POST /v1/payroll/bank-changes/{change}/reject` |
| To the other approvers who linked their Payrolla account: "Account change waiting" | Message | The bell | No, the phone has no list of these | Their linked WhatsApp or Telegram, with Approve, or else email | `payroll/account-changes.md` | Written | `api/payroll_team_heard.go` |
| To whoever asked: "Account change approved" or "Account change rejected" | Message | The bell | No, the phone has no list of these | Their linked WhatsApp or Telegram, or else email | `payroll/account-changes.md` | Written | `api/payroll_team_heard.go` |
| To the staff member: their new salary account was approved, or not | Message | The bell | No, the phone has no list of these | Their linked WhatsApp or Telegram, or else email | `payroll/account-changes.md` | Written | `api/payroll_team_heard.go` |
| "This account change was decided elsewhere" | Message | Payroll, Account changes | No, the list is read again | The Telegram or Slack message is changed in place | `payroll/account-changes.md` | Written | `route:/payroll/account-changes` `phone:chat/payroll_team#PayrollChangesPage` `api/payroll_bank_cards_live.go` |
| Whoever asked can't approve their own change, unless they are the only approver | Limit | Payroll, Account changes | Payroll, Account changes | The chat says so | `payroll/account-changes.md` | Written | `api:POST /v1/payroll/bank-changes/{change}/approve` `api/payroll_team.go` |
| At most 300 characters in why a change is rejected | Limit | The Reject sheet | The Reject sheet | In the words after "reject" | `payroll/account-changes.md` | Written | `web:pages/PayrollTeam#RejectSheet` `phone:chat/payroll_team#PayrollRejectSheet` `api/payroll_team.go` |
| Too many codes asked for by an approver on an account change: try again in 10 minutes | Limit | On the code sheet | On the code sheet | The chat says so | `payroll/account-changes.md` | Written | `api/payroll_connect.go` `api/payroll_team.go` |
| A newer request for the same person takes the place of the one that waits | Limit | Payroll, Account changes | Payroll, Account changes | No | `payroll/account-changes.md` | Written | `api/payroll_team_heard.go` `api/payroll_bank_cards_live.go` |
| The reason for rejecting is not in the person's message | Limit | The Reject sheet | The Reject sheet | No | `payroll/account-changes.md` | Written | `api/payroll_team_heard.go` |
| A code typed on WhatsApp or Telegram works once, for 5 minutes | Limit | No | No | Said with the question | `payroll/account-changes.md` | Written | `api/payroll_chat_words.go` |

## Prepare a month's payroll

How to start a month's payroll, have it worked out again, or cancel it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Prepare this month's payroll | Action | Payroll, This month, Prepare … payroll | Payroll, the green panel, Prepare … payroll | Type "prepare payroll" | `payroll/prepare-payroll.md` | Written | `api:POST /v1/payroll/runs` `web/src/pages/PayrollRun.tsx` `phone:chat/payroll_run#PayrollRunPage` `api/payroll_runs_chat.go` |
| Prepare another month's payroll | Action | No | No | Type "prepare january 2027 payroll" | `payroll/prepare-payroll.md` | Written | `api/payroll_runs_chat.go` `api:POST /v1/payroll/runs` |
| One payroll: each person's pay | Screen | Payroll, tap one | Payroll, tap one | Type "payroll", then Open | `payroll/prepare-payroll.md` | Written | `route:/payroll/runs/:run` `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` |
| See the breakdown of one person's pay: earnings, deductions and net pay | Action | The payroll, Each person, See the breakdown | The payroll, tap the person | No | `payroll/prepare-payroll.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#PayrollLineSheet` |
| See what the business also pays for a person (such as its share of the pension) | Action | In the breakdown, The business also pays | On the person's sheet, The business also pays | No | `payroll/prepare-payroll.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#PayrollLineSheet` |
| See what changed since last month (new people, people left out, pay changed) | Action | The payroll, Since … | The payroll, Since … | On the payroll's card | `payroll/prepare-payroll.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api/payroll_runs_chat.go` |
| Recalculate | Action | The payroll, Recalculate; or its card in the chat | The payroll, Recalculate; or its card in the chat | Type "recalculate payroll" | `payroll/prepare-payroll.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api:POST /v1/payroll/runs/{run}/compute` `api/payroll_chat_words.go` |
| Cancel this payroll | Action | The payroll, Cancel this payroll | The payroll, Cancel this payroll | Type "cancel November payroll" | `payroll/prepare-payroll.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api:POST /v1/payroll/runs/{run}/cancel` `api/payroll_chat_words.go` |
| Payrolla could not work the payroll out, and why | Message | The payroll, with Recalculate | The payroll, "Not worked out yet", with Recalculate | On the payroll's card | `payroll/prepare-payroll.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api/payroll_runs.go` |
| There is already a payroll for this month | Message | Payroll, This month, Open it | It opens by itself | The chat shows that payroll's card | `payroll/prepare-payroll.md` | Written | `api:POST /v1/payroll/runs` `web/src/pages/PayrollRun.tsx` `api/payroll_runs_chat.go` |
| An approved payroll can only be cancelled in Payrolla | Limit | The payroll has no Cancel then | The payroll has no Cancel then | The chat says so | `payroll/prepare-payroll.md` | Written | `api:POST /v1/payroll/runs/{run}/cancel` `api/payroll_chat_words.go` |
| Those who may approve are sent a card when the payroll is worked out, once for each payroll | Message | The Taskiem chat | The Taskiem chat | The Taskiem chat, and one linked chat app | `payroll/prepare-payroll.md` | Written | `api/payroll_runs_chat.go` |
| A month typed without its year may be read as next year's | Limit | No | No | "prepare october payroll" in December is next October's | `payroll/prepare-payroll.md` | Written | `api/payroll_runs_chat.go` |
| The Payrolla wallet is short for this payroll, and by how much | Message | The payroll, before it is locked | The payroll, "Short by" | On the payroll's card | `payroll/prepare-payroll.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#PayrollRunPage` `api/payroll_runs.go` |
| A payroll that was sent back says who sent it back, and why | Message | The payroll, at the top | The payroll, at the top | On the payroll's card | `payroll/prepare-payroll.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `api/payroll_cards_live.go` |
| A month two or more away without its year is asked about first | Limit | No | No | The answer says the month and the words to send | `payroll/prepare-payroll.md` | Written | `api/payroll_runs_chat.go` |
| People with no account to be paid into are named before the payroll is approved | Message | The payroll, with Open Team | The payroll | On the payroll's card | `payroll/prepare-payroll.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `api/payroll_cards_live.go` |

## Bonuses, deductions and leaving someone out

Changing one month's payroll before it is approved.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a bonus | Action | The payroll, Add a bonus or deduction, A bonus | The payroll, Add a bonus or deduction, A bonus | Type "bonus 100k to Zainab for Q4 target" | `payroll/bonuses-and-deductions.md` | Written | `web:pages/PayrollRun#AdjustSheet` `phone:chat/payroll_run#PayrollAdjustSheet` `api:POST /v1/payroll/runs/{run}/adjustments` `api/payroll_chat_words.go` |
| Add a deduction (such as an advance repaid) | Action | The payroll, Add a bonus or deduction, A deduction | The payroll, Add a bonus or deduction, A deduction | Type "deduct 20k from Musa, advance repaid" | `payroll/bonuses-and-deductions.md` | Written | `web:pages/PayrollRun#AdjustSheet` `phone:chat/payroll_run#PayrollAdjustSheet` `api:POST /v1/payroll/runs/{run}/adjustments` `api/payroll_chat_words.go` |
| Remove a bonus or a deduction | Action | The payroll, Bonuses and deductions, Remove | The payroll, Bonuses and deductions, Remove | Type "remove Zainab's bonus" | `payroll/bonuses-and-deductions.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api:DELETE /v1/payroll/runs/{run}/adjustments/{id}` `api/payroll_chat_words.go` |
| Leave someone out this month, saying why | Action | The payroll, Leave out this month | The payroll, tap the person, Leave out this month | Type "leave out Ada this month, unpaid leave" | `payroll/bonuses-and-deductions.md` | Written | `web:pages/PayrollRun#LeaveOutSheet` `phone:chat/payroll_run#PayrollLineSheet` `api:POST /v1/payroll/runs/{run}/exclusions` `api/payroll_chat_words.go` |
| Put someone back in this month's payroll | Action | The payroll, Left out this month, Put back | The payroll, Left out this month, Put back | Type "put Ada back" | `payroll/bonuses-and-deductions.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api:DELETE /v1/payroll/runs/{run}/exclusions/{id}` `api/payroll_chat_words.go` |
| A payroll can be changed only until it is approved | Limit | The payroll | The payroll | The chat says no payroll is open | `payroll/bonuses-and-deductions.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api/payroll_chat_words.go` |
| A bonus or a deduction is from ₦1 to ₦1,000,000,000 | Limit | Add a bonus or deduction | Add a bonus or deduction | At most ₦100,000,000 when typed | `payroll/bonuses-and-deductions.md` | Written | `api:POST /v1/payroll/runs/{run}/adjustments` `api/payroll_runs.go` `api/payroll_chat_words.go` |
| At most 200 characters in why, for a bonus, a deduction or leaving someone out | Limit | On the sheet | On the sheet | In the message | `payroll/bonuses-and-deductions.md` | Written | `web:pages/PayrollRun#AdjustSheet` `web:pages/PayrollRun#LeaveOutSheet` `phone:chat/payroll_run#PayrollAdjustSheet` `phone:chat/payroll_run#PayrollLineSheet` `api/payroll_runs.go` |
| The reason shows on the person's payslip | Message | The payslip | The payslip | No | `payroll/bonuses-and-deductions.md` | Written | `web/src/pages/Payslip.tsx` `mobile/lib/chat/payslip.dart` |
| Choose which of a person's bonuses or deductions to remove, when there are more than one | Action | Remove beside each | Remove beside each | Say its number or its amount | `payroll/bonuses-and-deductions.md` | Written | `api/payroll_chat_words.go` |
| A deduction cannot be more than the person is paid this month | Limit | Add a bonus or deduction | Add a bonus or deduction | The answer says so | `payroll/bonuses-and-deductions.md` | Written | `api/payroll_runs.go` |

## Approve, lock and pay a payroll

How a payroll is approved, sent back, and locked so that everyone is paid on pay day.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Approve a payroll with the code from Payrolla | Action | The payroll, or its card in the chat, Approve | The payroll, or its card in the chat, Approve | Type "approve payroll", or tap Approve, then type the code (WhatsApp and Telegram) | `payroll/approve-payroll.md` | Written | `web:pages/PayrollRun#RunCodeSheet` `phone:chat/payroll_run#PayrollCodeSheet` `api:POST /v1/payroll/runs/{run}/confirmations` `api:POST /v1/payroll/runs/{run}/approve` `api/payroll_runs_chat.go` |
| Reject a payroll: send it back, saying what needs fixing | Action | The payroll, or its card, Reject | The payroll, or its card, Reject | Type "reject payroll, Musa's bonus is wrong". The Reject button on WhatsApp, Telegram and Slack only says these words | `payroll/approve-payroll.md` | Written | `web:pages/PayrollRun#RejectSheet` `phone:chat/payroll_run#PayrollRejectSheet` `api:POST /v1/payroll/runs/{run}/reject` `api/payroll_runs_chat.go` |
| Lock and pay: everyone is paid on pay day | Action | The payroll, or its card, Lock and pay | The payroll, or its card, Lock and pay | Type "lock payroll", then the code (WhatsApp and Telegram) | `payroll/approve-payroll.md` | Written | `web:pages/PayrollRun#RunCodeSheet` `phone:chat/payroll_run#PayrollCodeSheet` `api:POST /v1/payroll/runs/{run}/confirmations` `api:POST /v1/payroll/runs/{run}/lock` `api/payroll_runs_chat.go` |
| Send a new code | Action | On the code sheet, Send a new code | On the code sheet, Send a new code | The Send a new code button after a code that can't be used, or type the step again (WhatsApp and Telegram) | `payroll/approve-payroll.md` | Written | `web:pages/PayrollRun#RunCodeSheet` `phone:chat/payroll_run#PayrollCodeSheet` `api:POST /v1/payroll/runs/{run}/confirmations` |
| Stop: drop a code that is waiting in the chat | Action | No | No | Type "stop" (WhatsApp and Telegram) | `payroll/approve-payroll.md` | Written | `api/payroll_runs_chat.go` |
| Review and approve in Payrolla, for someone who can't approve here | Action | The payroll, Review and approve in Payrolla | The payroll, Review and approve in Payrolla | No | `payroll/approve-payroll.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` |
| The payroll's card to those who may approve, once, when it is first worked out | Message | The Taskiem chat | The Taskiem chat | Their first chat app (WhatsApp, Telegram or Slack) | `payroll/approve-payroll.md` | Written | `api/payroll_runs_chat.go` `web/src/pages/PayrollRun.tsx` `mobile/lib/chat/payroll_run.dart` |
| To whoever prepared it: the payroll was sent back, with the note | Message | The Taskiem chat | The Taskiem chat | Their first chat app | `payroll/approve-payroll.md` | Written | `api/payroll_runs_chat.go` |
| To the approvers (and whoever prepared it, if sent back): approved, sent back or locked by someone in Payrolla | Message | The Taskiem chat | The Taskiem chat | Their first chat app | `payroll/approve-payroll.md` | Written | `api/payroll_runs_chat.go` |
| To the approvers and whoever prepared it: the payroll is locked, and when Payrolla pays | Message | The Taskiem chat | The Taskiem chat | Their first chat app | `payroll/approve-payroll.md` | Written | `api/payroll_runs_chat.go` |
| The code from Payrolla (to the approver's phone, email or authenticator app) | Message | Sent by Payrolla | Sent by Payrolla | Sent by Payrolla, typed in the chat | `payroll/approve-payroll.md` | Written | `api:POST /v1/payroll/runs/{run}/confirmations` `api/payroll_runs.go` |
| A locked payroll can't be unlocked | Limit | Before Lock and pay | Before Lock and pay | With the code's message | `payroll/approve-payroll.md` | Written | `web:pages/PayrollRun#RunCodeSheet` `phone:chat/payroll_run#PayrollCodeSheet` |
| You can't approve a payroll you prepared, where Payrolla is set so that someone else approves | Limit | On the code sheet | On the code sheet | The chat says who to ask | `payroll/approve-payroll.md` | Written | `api/payroll_runs.go` `api:POST /v1/payroll/runs/{run}/confirmations` |
| A code works once, for 5 minutes; the chat waits for it at most 10 minutes | Limit | On the code sheet | On the code sheet | With the code's message | `payroll/approve-payroll.md` | Written | `api/payroll_runs_chat.go` `engine/lang/messages/en.json` |
| On Slack a code is never typed: it gives a link to the web | Limit | No | No | On Slack | `payroll/approve-payroll.md` | Written | `api/payroll_runs_chat.go` |
| At most 300 characters in the note when a payroll is sent back | Limit | The Reject sheet | The Send it back sheet | In the words after "reject payroll" | `payroll/approve-payroll.md` | Written | `web:pages/PayrollRun#RejectSheet` `phone:chat/payroll_run#PayrollRejectSheet` `api/payroll_runs.go` |
| People with no account to be paid into stop Lock and pay, after approval: add their account (nobody can be left out then) | Limit | The payroll | The payroll | The chat names them | `payroll/approve-payroll.md` | Written | `api/payroll_runs.go` |
| Too many codes: wait 10 minutes | Limit | On the code sheet | On the code sheet | The chat says so | `payroll/approve-payroll.md` | Written | `api/payroll_runs.go` |
| An Approve button on an old card shows the payroll again when its figures changed | Message | No | No | WhatsApp, Telegram and Slack | `payroll/approve-payroll.md` | Written | `api/payroll_runs_chat.go` `api/payroll_cards_live.go` |
| Taskiem has paused payments: Lock and pay is refused | Limit | On the code sheet | On the code sheet | The chat says so | `payroll/approve-payroll.md` | Written | `engine/payouts/payouts.go` `api/payroll_runs.go` |

## Paying the payroll, and payments that failed

What happens after locking: the money needed, paying early, and paying failed ones again.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Payment: how a locked payroll's payment stands | Screen | The payroll, Payment | The payroll, the green panel | On the payroll's card | `payroll/payroll-payments.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api/payroll_payment_chat.go` |
| Pay now, before pay day | Action | The payroll, Payment, Pay now | The payroll, Pay now | Type "pay payroll now", then the code (WhatsApp and Telegram) | `payroll/payroll-payments.md` | Written | `web:pages/PayrollRun#RunCodeSheet` `phone:chat/payroll_run#PayrollCodeSheet` `api:POST /v1/payroll/runs/{run}/pay-now` `api:POST /v1/payroll/runs/{run}/confirmations` `api/payroll_payment_chat.go` |
| Pay the failed ones again | Action | The payroll, Payment, Pay the failed ones again; or its card | The payroll, Pay the failed ones again; or its card | Type "pay the failed salaries again", or tap Pay them again | `payroll/payroll-payments.md` | Written | `web:pages/PayrollRun#RunCodeSheet` `phone:chat/payroll_run#PayrollCodeSheet` `api:POST /v1/payroll/runs/{run}/retry-failed` `api:POST /v1/payroll/runs/{run}/confirmations` `api/payroll_payment_chat.go` |
| See who was paid, who is waiting, who was not paid and why | Action | The payroll, Each person | The payroll, Not paid and Everyone else | In the message when it is paid | `payroll/payroll-payments.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api/payroll_payment_chat.go` |
| The Payrolla wallet is short, and by how much | Message | The payroll and its card, but not once it is locked, until Payrolla has tried to pay | The payroll and its card, but not once it is locked, until Payrolla has tried to pay | On the payroll's card | `payroll/payroll-payments.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api/payroll_runs_chat.go` |
| See how much is in the Payrolla wallet while a payroll waits for money | Action | No | The payroll, the bar on the green panel | No | `payroll/payroll-payments.md` | Written | `phone:chat/payroll_run#_RunOpen` |
| Add money to your Payrolla wallet; Payrolla pays as soon as it is in | Message | The payroll, Payment | The payroll | On pay day, when the money is short | `payroll/payroll-payments.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api/payroll_payment_chat.go` |
| Three days and one day before pay day, from 7am: the wallet won't cover the payroll | Message | The Taskiem chat | The Taskiem chat | Their first chat app | `payroll/payroll-payments.md` | Written | `api/payroll_payment_chat.go` |
| To the approvers and whoever prepared it: everyone was paid, or who was not and why | Message | The Taskiem chat | The Taskiem chat | Their first chat app, with Pay them again | `payroll/payroll-payments.md` | Written | `api/payroll_payment_chat.go` |
| Payments the bank returned are not sent again | Limit | On the code sheet | On the code sheet | The message names them, with no button | `payroll/payroll-payments.md` | Written | `web:pages/PayrollRun#RunCodeSheet` `phone:chat/payroll_run#PayrollCodeSheet` |
| Someone who can't send payments in Payrolla is told to ask the owner | Limit | The payroll, Payment | The payroll | The chat says so | `payroll/payroll-payments.md` | Written | `web:pages/PayrollRun#PayrollRunPage` `phone:chat/payroll_run#_RunOpen` `api/payroll_connect.go` |
| Paying is refused while Taskiem has paused payments | Limit | On the code sheet | On the code sheet | The chat says so | `payroll/payroll-payments.md` | Written | `engine/payouts/payouts.go` `api/payroll_runs.go` |
| Pay one person of a payroll before the others | Action | No | No | No | `payroll/payroll-payments.md` | Written | `api/payroll_payment.go` |

## Payslips for the business

Opening anyone's payslip, saving it, and sending it to someone not on Taskiem.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Someone's payslip | Screen | The payroll, Each person, Payslip | The payroll, tap the person, Open the payslip | No | `payroll/payslips.md` | Written | `route:/payroll/payslips/:id` `phone:chat/payslip#PayslipPage` `phone:chat/payslip#_PayslipOpen` `phone:chat/payroll_run#PayrollLineSheet` |
| Save as PDF | Action | The payslip, Save as PDF | The payslip, Save as PDF, then share or keep it | No | `payroll/payslips.md` | Written | `route:/payroll/payslips/:id` `route:/payroll/me/payslips/:id` `phone:chat/payslip#PayslipPage` `phone:chat/payslip#_PayslipOpen` |
| Send a link to a payslip, for someone not on Taskiem | Action | The payslip, Send a link, then copy the address | The payslip, Send a link, then Copy or Share the link | No | `payroll/payslips.md` | Written | `route:/payroll/payslips/:id` `phone:chat/payslip#PayslipLinkSheet` `phone:chat/payslip#_PayslipOpen` `api:POST /v1/payroll/payslips/{payslip}/link` |
| A payslip link works for 7 days, after the person types the last four digits of their phone | Limit | The payslip, after Send a link | On the link's sheet | No | `payroll/payslips.md` | Written | `route:/payroll/payslips/:id` `phone:chat/payslip#PayslipLinkSheet` |
| A payslip is ready only once the payroll is locked | Limit | The payslip | The payslip | The chat says so | `payroll/payslips.md` | Written | `route:/payroll/payslips/:id` `phone:chat/payslip#_PayslipOpen` `api/payroll_payment.go` |
| Payslip links are off: turn them on in Payrolla | Message | The payslip | The payslip | No | `payroll/payslips.md` | Written | `api:POST /v1/payroll/payslips/{payslip}/link` `api/payroll_payment.go` |
| Opening other people's payslips needs a role that may see payroll | Limit | The payroll shows no Payslip link | The payslip is not offered | No | `payroll/payslips.md` | Written | `api/payroll_payment.go` |
| Opening, saving or linking someone else's payslip is written in the business's record; your own is not | Limit | No | No | No | `payroll/payslips.md` | Written | `api/payroll_payment.go` |

## My pay: your own salary account and payslips

What a staff member sees of their own pay, and how to change the account they are paid into.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| My pay | Screen | Money, My pay; or Payroll, My pay | Settings, Your account, My pay; or Payroll, Yours, My pay | Type "open my pay" | `payroll/my-pay.md` | Written | `route:/payroll/me` `phone:chat/payroll_team#MyPayPage` `mobile/lib/screens/you.dart` `api/chat_office_find.go` |
| Change my salary account | Action | My pay, Change my salary account | My pay, Salary account, Change | Type "change my salary account"; it gives the link to My pay | `payroll/my-pay.md` | Written | `web:pages/PayrollTeam#MyAccountSheet` `web:pages/PayrollTeam#AccountFields` `phone:chat/payroll_team#MyPayAccountSheet` `api:POST /v1/payroll/me/bank-change` `api:POST /v1/payroll/me/bank-change/confirm` `api/payroll_chat_words.go` |
| Your new account is waiting for your employer to approve it | Message | My pay | My pay, "Waiting for your employer" | No | `payroll/my-pay.md` | Written | `route:/payroll/me` `phone:chat/payroll_team#MyPayPage` |
| See the phone number Payrolla has for you | Action | My pay, Your phone in Payrolla | My pay, Your phone in Payrolla | No | `payroll/my-pay.md` | Written | `route:/payroll/me` `phone:chat/payroll_team#MyPayPage` |
| See your payslips | Action | My pay, Payslips | My pay, Payslips | Type "my payslip" (the newest) or "my payslips" | `payroll/my-pay.md` | Written | `route:/payroll/me` `phone:chat/payroll_team#MyPayPage` `mobile/lib/chat/payslip.dart` `api/payroll_payment_chat.go` |
| Your own payslip, line by line | Screen | My pay, press a payslip | My pay, tap a payslip or See the payslip | The payslip's card, Open or Open the payslip | `payroll/my-pay.md` | Written | `route:/payroll/me/payslips/:id` `phone:chat/payslip#PayslipPage` `phone:chat/payslip#_PayslipOpen` |
| Compare up to your last five months' pay in bars | Action | No | My pay, at the top | No | `payroll/my-pay.md` | Written | `mobile/lib/chat/payslip.dart` |
| "Your payslip for … is ready", when Payrolla gives it out | Message | A card in the Taskiem chat | A card in the Taskiem chat | Their first chat app: words and a link that opens after signing in, never the figures | `payroll/my-pay.md` | Written | `api/payroll_payment_chat.go` `web/src/pages/Payslip.tsx` `mobile/lib/chat/payslip.dart` |
| The code Payrolla texts to change your salary account | Message | Sent by Payrolla | Sent by Payrolla | No | `payroll/my-pay.md` | Written | `api:POST /v1/payroll/me/bank-change` `api/payroll_team.go` |
| You're not linked to Payrolla in this business yet | Message | My pay | My pay | The chat says to ask your employer | `payroll/my-pay.md` | Written | `route:/payroll/me` `phone:chat/payroll_team#MyPayPage` `api/payroll_payment_chat.go` |
| "my payslips" gives the last 6 | Limit | No, My pay lists them all | No, My pay lists them all | In the answer | `payroll/my-pay.md` | Written | `api/payroll_payment_chat.go` |
| With no phone number in Payrolla you can't be sent a code: your employer changes your account | Limit | On the sheet | On the sheet | No | `payroll/my-pay.md` | Written | `api/payroll_team.go` |
| At most 3 codes in 30 minutes for your own account change | Limit | On the sheet | On the sheet | No | `payroll/my-pay.md` | Written | `api/payroll_team.go` |
| Gate role only: My pay does not open. A Sales person only opens it from the desk | Limit | Desk, My pay | Desk, My pay | A Sales person types "my payslips" | `payroll/my-pay.md` | Written | `web/src/App.tsx` `mobile/lib/main.dart` `api/desk.go` `api/chat_confined.go` |

## Tax and pension to pay

The PAYE, pension, NHF and NHIS each payroll owes, and the lists to file them with.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Tax and pension | Screen | Payroll, Tax and pension | Payroll, Tax and pension | Type "pension schedule for November" (or PAYE, tax, NHF, NHIS) for its total | `payroll/tax-and-pension.md` | Written | `route:/payroll/schedules` `phone:chat/payroll_schedules#PayrollSchedulesPage` `api/payroll_reports_chat.go` |
| See the total still to pay, by kind, and when it is due | Action | No, each is listed by month | Tax and pension, the green panel | No | `payroll/tax-and-pension.md` | Written | `phone:chat/payroll_schedules#PayrollSchedulesPage` |
| One schedule: each person's part, whom it is paid to and when it is due | Screen | Tax and pension, tap one | Tax and pension, tap one | No, only the total and a link | `payroll/tax-and-pension.md` | Written | `route:/payroll/schedules/:id` `phone:chat/payroll_schedules#PayrollSchedulePage` `phone:chat/payroll_schedules#_ScheduleOpen` |
| Show the pension PINs, with your passkey | Action | The pension schedule, Show PINs | The pension schedule, Show the PINs | No | `payroll/tax-and-pension.md` | Written | `route:/payroll/schedules/:id` `phone:chat/payroll_schedules#_ScheduleOpen` `api:POST /v1/payroll/schedules/{id}/reveal` |
| Hide the pension PINs again | Action | No button: leave the page or load it again | The pension schedule, Hide the PINs | No | `payroll/tax-and-pension.md` | Written | `phone:chat/payroll_schedules#_ScheduleOpen` |
| Download a schedule as a spreadsheet (pension asks for your passkey) | Action | The schedule, Download | The schedule, Download, then share or keep it | No | `payroll/tax-and-pension.md` | Written | `route:/payroll/schedules/:id` `phone:chat/payroll_schedules#_ScheduleOpen` `api:POST /v1/payroll/schedules/{id}/download` |
| Payrolla hasn't allowed Taskiem to read the schedules: the owner reconnects | Message | Tax and pension, with Reconnect Payrolla (Payroll settings then has only Disconnect Payrolla) | Tax and pension, "Payrolla hasn't allowed this" | The chat says so | `payroll/tax-and-pension.md` | Written | `route:/payroll/schedules` `phone:chat/payroll_schedules#PayrollSchedulesPage` `api/payroll_reports.go` |
| Schedules are there only once a payroll is locked | Limit | Tax and pension | Tax and pension | The chat says there is none | `payroll/tax-and-pension.md` | Written | `route:/payroll/schedules` `phone:chat/payroll_schedules#PayrollSchedulesPage` |
| What stands beside a schedule: Being prepared, To pay, Filed, to pay, Paid | Message | Tax and pension | Tax and pension | In the answer, "To pay by" or "Paid" | `payroll/tax-and-pension.md` | Written | `api/payroll_reports.go` |
| Pension PINs in full, and a pension download, need a passkey | Limit | The pension schedule: "you have no passkey; add one under Account" | The pension schedule | PINs are never in chat | `payroll/tax-and-pension.md` | Written | `api:POST /v1/payroll/schedules/{id}/reveal` `api:POST /v1/payroll/schedules/{id}/download` |
| Who saw the PINs or downloaded a schedule is in the Audit log | Message | Audit log | No | No | `payroll/tax-and-pension.md` | Written | `api/payroll_reports.go` |
| Tax and pension cannot be paid, filed or marked paid in Taskiem | Limit | Tax and pension | Tax and pension | The same | `payroll/tax-and-pension.md` | Written | `api/payroll_reports.go` |
