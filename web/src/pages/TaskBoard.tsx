// Tasks on a wide window (docs/spec/web-desktop-redesign.md, phase 5): a
// column for what is late, due today, for later, sent back and done, each
// task a card with its next step as one button, and the open one beside
// them with everything that can be done with it. What each button does is
// the Tasks page's (Tasks.tsx), the same as in its rows on a phone.

import { Link } from "react-router-dom";
import { Split, useSplit } from "../frame";
import { faceClass, faceLetters } from "../lib/face";
import { dueWords, repeatWords, taskAbout, taskBadge, taskBoard, taskWhen, taskWho, type StaffTask, type TaskRepeat, type TasksView } from "../lib/tasks";
import { EmptyState, fmtTime } from "../ui";

const capital = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

/** What can be done with a task. */
export interface TaskActs {
  take: (t: StaffTask) => void;
  done: (t: StaffTask, photo?: File) => void;
  cant: (t: StaffTask) => void;
  remind: (t: StaffTask) => void;
  pass: (t: StaffTask) => void;
  callOff: (t: StaffTask) => void;
}

const isOpen = (t: StaffTask) => t.state === "open";
const isFree = (t: StaffTask) => isOpen(t) && !!t.to_role && !t.taken_by;

function DoneButton({ t, act }: { t: StaffTask; act: TaskActs }) {
  if (!t.photo)
    return (
      <button type="button" className="primary" onClick={() => act.done(t)}>
        Done<span className="sr-only">: {t.what}</span>
      </button>
    );
  return (
    <label className="button primary">
      Done, with a photo<span className="sr-only">: {t.what}</span>
      <input
        type="file"
        accept="image/*"
        capture="environment"
        className="sr-only"
        onChange={(e) => {
          const file = e.currentTarget.files?.[0];
          e.currentTarget.value = "";
          if (file) act.done(t, file);
        }}
      />
    </label>
  );
}

/** Everything that can be done with a task: a person's own, or, for those
 * who give them, anyone's (all). */
export function TaskActions({ t, all, act }: { t: StaffTask; all: boolean; act: TaskActs }) {
  const open = isOpen(t);
  return (
    <div className="toolbar">
      {t.photo_url && (
        <a href={t.photo_url} target="_blank" rel="noopener noreferrer">
          See the photo<span className="sr-only"> for {t.what} (opens in a new tab)</span>
        </a>
      )}
      {!all && isFree(t) && (
        <button type="button" onClick={() => act.take(t)}>
          I'll do it<span className="sr-only">: {t.what}</span>
        </button>
      )}
      {!all && open && <DoneButton t={t} act={act} />}
      {!all && open && (
        <button type="button" onClick={() => act.cant(t)}>
          Can't<span className="sr-only">: {t.what}</span>
        </button>
      )}
      {all && open && (
        <button type="button" onClick={() => act.remind(t)}>
          Remind
          <span className="sr-only">
            {" "}
            {taskWho(t)}: {t.what}
          </span>
        </button>
      )}
      {all && (open || t.state === "cant") && (
        <button type="button" onClick={() => act.pass(t)}>
          Give to someone else<span className="sr-only">: {t.what}</span>
        </button>
      )}
      {all && (open || t.state === "cant") && (
        <button type="button" className="danger" onClick={() => act.callOff(t)}>
          Call off<span className="sr-only">: {t.what}</span>
        </button>
      )}
    </div>
  );
}

/** A card's one button: its next step. */
function NextStep({ t, all, act }: { t: StaffTask; all: boolean; act: TaskActs }) {
  if (all) {
    if (t.state === "cant")
      return (
        <button type="button" onClick={() => act.pass(t)}>
          Give to someone else<span className="sr-only">: {t.what}</span>
        </button>
      );
    if (!isOpen(t)) return null;
    return (
      <button type="button" onClick={() => act.remind(t)}>
        Remind
        <span className="sr-only">
          {" "}
          {taskWho(t)}: {t.what}
        </span>
      </button>
    );
  }
  if (!isOpen(t)) return null;
  if (isFree(t))
    return (
      <button type="button" onClick={() => act.take(t)}>
        I'll do it<span className="sr-only">: {t.what}</span>
      </button>
    );
  return <DoneButton t={t} act={act} />;
}

function Card({ t, all, to, open, act }: { t: StaffTask; all: boolean; /** Where it opens beside the board, when there is room. */ to?: string; open: boolean; act: TaskActs }) {
  const who = all ? taskWho(t) : t.giver;
  const badge = taskBadge(t);
  return (
    <li className="board-card" data-testid="task" data-state={t.state}>
      <div className="board-who">
        <span className="grow">
          {to ? (
            <Link className="split-row" to={to} aria-current={open ? "true" : undefined}>
              {t.what}
            </Link>
          ) : (
            <strong>{t.what}</strong>
          )}
        </span>
      </div>
      <p className="task-when">
        {badge && badge.tone !== "ok" ? <span className={`badge sf-status ${badge.tone}`}>{badge.text}</span> : null} {t.state !== "cancelled" && taskWhen(t)}
        {t.photo && isOpen(t) && " · photo when done"}
      </p>
      <p className="task-who">
        <span className={`list-icon ${faceClass(who)}`} aria-hidden="true">
          {faceLetters(who)}
        </span>
        <span>
          {all ? who : `from ${who}`}
          {!all && isFree(t) && `, for ${taskWho(t)}`}
        </span>
      </p>
      {to ? <NextStep t={t} all={all} act={act} /> : <TaskActions t={t} all={all} act={act} />}
    </li>
  );
}

/** The open task: what it is, everything that can be done, its facts. */
function TaskOpen({ t, all, act, repeats }: { t: StaffTask; all: boolean; act: TaskActs; repeats: TaskRepeat[] }) {
  const badge = taskBadge(t);
  const about = t.link && taskAbout(t.link);
  const repeat = repeats.find((r) => r.id === t.repeat_id);
  const facts: [string, React.ReactNode][] = [
    ["For", taskWho(t)],
    ["Given by", t.giver],
    ["Given", fmtTime(t.created_at)],
    ...(t.due_at ? ([["Due", capital(dueWords(t.due_at).replace(/^by /, ""))]] as [string, string][]) : []),
    ...(t.done_at ? ([["Done", fmtTime(t.done_at)]] as [string, string][]) : []),
    ...(t.cant_why ? ([["Why not", t.cant_why]] as [string, string][]) : []),
    ...(about ? ([["About", <Link to={about.to}>{about.words}</Link>]] as [string, React.ReactNode][]) : []),
    ...(repeat ? ([["Repeats", repeatWords(repeat)]] as [string, string][]) : []),
    ...(t.photo ? ([["Photo", t.photo_url ? "Sent when it was done" : "Asked for when it is done"]] as [string, string][]) : []),
  ];
  return (
    <div className="open-one" data-testid="task-open">
      <h2>{t.what}</h2>
      <p className="open-state">
        {badge && badge.tone !== "ok" ? <span className={`badge sf-status ${badge.tone}`}>{badge.text}</span> : null} {t.state === "done" ? capital(taskWhen(t)) : t.state !== "cancelled" && taskWhen(t)}
      </p>
      <TaskActions t={t} all={all} act={act} />
      <dl className="kv">
        {facts.map(([k, v]) => (
          <div key={k} style={{ display: "contents" }}>
            <dt>{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}

/** The board. `at` is the task the address opens; `to` writes one's address
 * (none: the board alone). */
export function TaskBoard({ view, all, act, at, to }: { view: TasksView; all: boolean; act: TaskActs; at: string; to: (id?: string) => string }) {
  const split = useSplit();
  const cols = taskBoard(view.tasks);
  const current = split ? view.tasks.find((t) => t.id === at) : undefined;
  return (
    <Split
      className="board-split"
      list={
        <div className="board task-board" role="group" aria-label={all ? "Everyone's tasks" : "Your tasks"}>
          {cols.map((c) => (
            <section key={c.value} className="board-col" aria-labelledby={`tasks-${c.value}`} data-testid={`tasks-${c.value}`}>
              <h2 id={`tasks-${c.value}`}>
                {c.label} <span className="board-count">{c.tasks.length}</span>
              </h2>
              {c.tasks.length === 0 ? (
                <p className="board-none">{c.empty}</p>
              ) : (
                <ul>
                  {c.tasks.map((t) => (
                    <Card key={t.id} t={t} all={all} to={split ? to(t.id) : undefined} open={t.id === at} act={act} />
                  ))}
                </ul>
              )}
            </section>
          ))}
        </div>
      }
      open={current ? <TaskOpen key={current.id} t={current} all={all} act={act} repeats={view.repeats} /> : split && at ? <EmptyState icon="check">This task is not here any more.</EmptyState> : undefined}
      label="The open task"
      closed={to()}
      at={at}
    />
  );
}
