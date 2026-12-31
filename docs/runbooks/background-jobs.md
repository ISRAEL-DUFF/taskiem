# Background jobs

For an engineer: something Taskiem does by itself has stopped, a queue is behind, or a backup is late. **Background jobs** in the [operator console](../operator-console.md#background-jobs) shows all of it, and Home counts what is wrong.

WhatsApp, texts, email and the others that carry messages have [their own page](message-channels.md), and so has [work that waits too long](stuck-work.md).

## Who is told

- **On a single server**, the server's own check, every 5 minutes, sends an email or a webhook message to the alert address given at setup (`ALERT_EMAIL`, `ALERT_WEBHOOK`; [the single server](../vm.md)), once, when something new comes up. With neither set, nobody is told: run `taskiem-vps setup` and give one. The check tells of a late backup itself.
- **On Kubernetes**, Prometheus's rules raise `TaskiemMoneyJobStopped` (a page) for a job that moves or counts money, `TaskiemJobStopped` (a ticket) for any other, and `TaskiemRetentionPurgeBehind` for old runs ([alerts](../reliability.md#alerts)).

When the console cannot be reached, `taskiem alarms` lists the jobs on the server: `sudo docker compose --project-directory /opt/taskiem exec taskiem /taskiem alarms`.

## A job that stopped

It has finished no round for its own time, 15 minutes for most. There is nothing to close: the alarm goes when a round finishes.

1. **To look at** says why it could not finish, when the job said.
2. With an error: fix what it names, most often the database.
3. With none: the job is stuck, or its process is not running. Check that the process is up, then restart it; every job carries on from where it was.
4. Many at once: a process is down. The jobs of workflows, `billing`, `poller` and `schedules` run in the scheduler and workers; the others in the API.
5. `iswallet`: Taskiem's own key at iswallet got no answer for 20 minutes. An error with 401 or 403 means the key was refused: ask iswallet, and put the new one in ([its runbook](iswallet-platform.md)). Anything else: iswallet is down; ask them, and open an incident on the status page if it lasts.
6. `server_check` or `backup`: the server's own timers. `systemctl list-timers 'taskiem-vps*'` on it, and `journalctl -u taskiem-vps-backup`. If the check stopped, no alarm goes out by email: put it right first.

## A job that fails for some

It goes on for the others, tries those again, and tells the business where it can. The page has how many, and the first failure's words. Each is in the server's log. All of a kind at once means the service they use is down.

## A job switched off on purpose

The page has **It was switched off on purpose** on a job that stopped. Say why. It raises nothing until it runs again, and is then watched again by itself.

## A queue behind

- **No worker**: no process takes that queue. Check the workers are up, and that `TASKIEM_WORKER_QUEUES` of one of them has it.
- **Behind**: the workers are up and too few, or each is held by something slow. Add workers, or let each do more at once ([operations](../operations.md#configuration)).

## The clean-up is behind

The oldest run past its time has waited over 6 hours to be archived and deleted: people's details are kept longer than we say. [What to do](../reliability.md#runbook-taskiemretentionpurgebehind).

## Backups

The nightly backup has the server's keys, archive and settings, not the database: its provider backs that up, and only their dashboard has its last good date ([backups](../vm.md#backups-and-restore)). Look at both each month.

## What is not covered

- A job that goes round while every business's work in it fails raises no alarm: the page has how many failed.
- The counter of visits to public pages runs in the public pages' own process, which does not write here.
- What is done once at a start, such as telling Telegram where to send messages, is in the server's log only.
- When the database cannot be reached, none of this can be read: the server's check says that instead.
