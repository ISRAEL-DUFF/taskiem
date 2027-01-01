import { useState, type ReactNode } from "react";
import { Link, useParams } from "react-router-dom";
import { get, post, put } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { Sheet } from "../kit";
import { appDay, appNotYours, appPath, appsAt, appStands, appUsersWords, findApp, type AppCard, type AppPeople, type PersonApp } from "../lib/bizapps";
import type { TaskiemMessage } from "../lib/taskiemchat";
import { youMoneyOn } from "../lib/youMoney";
import { roleWords } from "../lib/team";
import { ErrorBox, Row, Skeleton, useAction, useLoad } from "../ui";
import { AppHead, AppMark, AppName } from "./BizAppCard";
import { SlipAct } from "./ChatBuySlip";
import { useSwitch } from "./Switch";

// Business apps inside a business (docs/spec/business-apps.md §14.6): an
// owner adds another company's app to the business, and chooses who of its
// people uses it. The company has one customer, the business; it is told who
// asked, by name. The phone app's biz_app_inside.dart draws the same.

/** Whether they may add, change and remove the apps here: their own on You;
 * in a business, its owners. */
export function useAppOwner(): boolean {
  const { me } = useAuth();
  return youMoneyOn() || !!me?.roles?.includes("owner");
}

/** Asks the owners for what only they can give: pressed once. */
export function AskOwner({ path, what, testid = "app-ask-owner" }: { path: string; what?: string; testid?: string }) {
  const [asked, setAsked] = useState(false);
  const act = useAction();
  if (asked)
    return (
      <span className="ba-sub" role="status">
        The owner has been asked
      </span>
    );
  return (
    <SlipAct disabled={act.busy} what={what} onClick={() => void act.run(async () => (await post(path), setAsked(true)), false)} testid={testid}>
      {act.busy ? "Asking…" : "Ask the owner"}
    </SlipAct>
  );
}

/** One of a business's people who cannot use an app there, and what to do. */
export function NotYours({ c }: { c: AppCard }) {
  const sw = useSwitch(`/you/taskiem?app=${encodeURIComponent(c.handle)}`);
  const w = appNotYours(c);
  return (
    <>
      <AppHead c={c} big line={c.title} />
      <p className="ba-note">
        <Icon name={w.icon} />
        <span>
          {w.bold} <span className="ba-plain">{w.says}</span>
        </span>
      </p>
      {(w.ask || c.trouble === "people") && (
        <div className="tk-slip-acts ba-one">
          {w.ask ? (
            <AskOwner path={appPath(c.handle, "ask-owner")} what={`about ${c.name}`} />
          ) : (
            <SlipAct disabled={sw.busy} onClick={() => sw.go("you")} testid="app-go-you">
              Go to You
            </SlipAct>
          )}
        </div>
      )}
      <ErrorBox error={sw.error} />
    </>
  );
}

/** Who of the business may use it; its owners always may. */
function People({ name, got, on, pins, me, onPick, onPin }: { name: string; got: AppPeople; on: string[]; pins: string[]; me?: string; onPick: (id: string, yes: boolean) => void; onPin: (id: string, yes: boolean) => void }) {
  return (
    <>
      <fieldset className="ba-who">
        <legend className="sr-only">Who can use {name}?</legend>
        {got.people.map((p) => (
          <div key={p.id} className="ba-who-one">
            <label>
              <span className="ba-row-words">
                <span className="ba-row-title">{p.id === me ? "You" : p.name}</span>
                <span className="ba-row-sub">{roleWords(p.role)}</span>
              </span>
              <input type="checkbox" checked={p.owner || on.includes(p.id)} disabled={p.owner} onChange={(e) => onPick(p.id, e.target.checked)} data-testid="app-person" />
            </label>
            {got.asks_pin && !p.owner && on.includes(p.id) && (
              <label className="ba-who-pin">
                <span className="ba-row-sub">
                  Can use the {name} PIN<span className="sr-only">: {p.name}</span>
                </span>
                <input type="checkbox" role="switch" checked={pins.includes(p.id)} onChange={(e) => onPin(p.id, e.target.checked)} data-testid="app-person-pin" />
              </label>
            )}
          </div>
        ))}
      </fieldset>
      {got.asks_pin && <p className="ba-sub">{name} has a PIN of its own for some things. It is one PIN for the business, so let only the people you trust with it use them.</p>}
      <p className="ba-sub">Someone who leaves the business can no longer use it. The account stays yours.</p>
    </>
  );
}

function useChosen(got?: AppPeople) {
  const [mine, setMine] = useState<{ on: string[]; pins: string[] }>();
  const start = { on: (got?.people ?? []).filter((p) => p.uses && !p.owner).map((p) => p.id), pins: (got?.people ?? []).filter((p) => p.pin && !p.owner).map((p) => p.id) };
  const now = mine ?? start;
  const flip = (all: string[], id: string, yes: boolean) => (yes ? [...all.filter((x) => x !== id), id] : all.filter((x) => x !== id));
  return {
    ...now,
    pick: (id: string, yes: boolean) => setMine({ on: flip(now.on, id, yes), pins: yes ? now.pins : flip(now.pins, id, false) }),
    pin: (id: string, yes: boolean) => setMine({ ...now, pins: flip(now.pins, id, yes) }),
    body: now.on.map((id) => ({ id, pin: now.pins.includes(id) })),
    count: now.on.length + (got?.people ?? []).filter((p) => p.owner).length,
  };
}

const readPeople = (handle: string) => get<AppPeople>(appPath(handle, "people"));

/** Add it to the business: what it will see and means, then who uses it. */
export function AddShopAppSheet({ app: a, onClose, onReport, onAdded }: { app: PersonApp; onClose: () => void; onReport: () => void; onAdded: (m: TaskiemMessage[]) => void }) {
  const { me } = useAuth();
  const owner = useAppOwner();
  const [choosing, setChoosing] = useState(false);
  const people = useLoad(() => (owner ? readPeople(a.handle) : Promise.resolve(undefined)), [a.handle, owner]);
  const who = useChosen(people.data);
  const act = useAction();
  const business = a.known_as?.name || me?.tenant_name || "your business";
  const not = stopsAdding(a, owner);
  const asks = a.asks ?? [];
  const seen = [asks.includes("name") && "name", asks.includes("phone") && "phone"].filter(Boolean).join(" and ");
  const add = () =>
    void act.run(async () => onAdded((await post<{ messages: TaskiemMessage[] }>(appsAt("apps"), { handle: a.handle, sees: asks, reminders: true, people: who.body })).messages), false);
  if (choosing && people.data)
    return (
      <Sheet
        title={`Who can use ${a.name}?`}
        onClose={onClose}
        testid="app-add-who"
        footer={
          <button type="button" className="tk-cta" disabled={act.busy} onClick={add} data-testid="app-add-go">
            {act.busy ? "Adding…" : `Add for ${who.count === 1 ? "1 person" : `${who.count} people`}`}
          </button>
        }
      >
        <div className="ba-sheet">
          <People name={a.name} got={people.data} on={who.on} pins={who.pins} me={me?.user?.id} onPick={who.pick} onPin={who.pin} />
          <ErrorBox error={act.error} />
          <button type="button" className="link" onClick={() => setChoosing(false)}>
            Back
          </button>
        </div>
      </Sheet>
    );
  return (
    <Sheet
      title={`Add ${a.name} to ${business}?`}
      onClose={onClose}
      testid="app-add"
      footer={
        not ? undefined : (
          <button type="button" className="tk-cta" disabled={!people.data} onClick={() => setChoosing(true)} data-testid="app-add-next">
            Choose who can use it
          </button>
        )
      }
    >
      <div className="ba-sheet">
        <div className="ba-head big">
          <AppMark name={a.name} colour={a.colour} size={42} />
          <span className="ba-head-words">
            <AppName name={a.name} checked={!!a.checked_at} />
            <span className="ba-row-sub">{a.company}</span>
          </span>
        </div>
        {a.about && <p className="ba-sub">{a.about}</p>}
        {not && (
          <div className="ba-note" role="status">
            <Icon name="lock" />
            <span>{not}</span>
          </div>
        )}
        <Facts
          title="It will see"
          rows={[
            ["storefront", seen ? `Your business’s ${seen}` : "Nothing of your business’s details", [asks.includes("name") && business, asks.includes("phone") && a.known_as?.phone].filter(Boolean).join(" · ")],
            ["members", "Which of your people asked", "Their name only, never their own account"],
          ]}
        />
        <Facts
          title="What it means"
          rows={[
            ...(a.pays ? [["money", "Payments come from the business wallet", "Under your usual rules and approvals"] as Fact] : []),
            ["members", "You choose who can use it", "The account there is the business’s"],
            ["eye-off", `What ${a.name} never sees`, "Your chats, customers and wallet balance"],
            ...(a.not_receiving ? [["clock", "Not receiving payments right now", "Everything else works"] as Fact] : []),
            ...(a.closes_on ? [["clock", `Closes on ${appDay(a.closes_on)}`, "You can use it until then"] as Fact] : []),
          ]}
        />
        {!owner && !not?.startsWith(a.name) && <AskOwner path={appPath(a.handle, "ask-owner")} />}
        <ErrorBox error={people.error} />
        <button type="button" className="link" onClick={onReport}>
          Report this app
        </button>
      </div>
    </Sheet>
  );
}

/** Why it cannot be added here now; nothing when it can. */
function stopsAdding(a: PersonApp, owner: boolean): string {
  const stands = appStands(a);
  if (stands) return `${a.name} cannot be added now. ${stands}.${a.note ? ` ${a.note}` : ""}`;
  if (a.for && !a.for.includes("businesses")) return `${a.name} is for people only. Use it on your own side, under You.`;
  return owner ? "" : "Only the owner can add it.";
}

type Fact = [icon: string, title: string, sub: string];
function Facts({ title, rows }: { title: string; rows: Fact[] }) {
  return (
    <section>
      <h3 className="ba-which">{title}</h3>
      <ul className="ba-about">
        {rows.map(([icon, head, sub]) => (
          <li key={head}>
            <Icon name={icon} />
            <span>
              <b>{head}</b>
              {sub && <span className="ba-row-sub">{sub}</span>}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** On the app's page: who can use it, and Change, for an owner. The sheet
 * goes outside the page's list. */
export function useAppPeople(a: PersonApp | undefined): { row: ReactNode; sheet: ReactNode } {
  const { me } = useAuth();
  const owner = useAppOwner() && !youMoneyOn();
  const handle = owner && a?.added ? a.handle : "";
  const got = useLoad(() => (handle ? readPeople(handle) : Promise.resolve(undefined)), [handle]);
  const [open, setOpen] = useState(false);
  if (!a || !handle) return { row: null, sheet: null };
  return {
    row: (
      <Row icon="members" title="Who can use it" testid="app-who" sub={<div className="sub">{got.data ? appUsersWords(got.data.people, me?.user?.id) : got.error ? "Not read. Try again." : "…"}</div>}>
        <button type="button" className="small" disabled={!got.data} onClick={() => setOpen(true)}>
          Change<span className="sr-only"> who can use {a.name}</span>
        </button>
      </Row>
    ),
    sheet: open && got.data && <PeopleSheet app={a} got={got.data} onClose={() => setOpen(false)} onSaved={() => got.reload()} />,
  };
}

function PeopleSheet({ app: a, got, onClose, onSaved }: { app: PersonApp; got: AppPeople; onClose: () => void; onSaved: () => void }) {
  const { me } = useAuth();
  const who = useChosen(got);
  const act = useAction();
  const save = () =>
    void act.run(async () => {
      await put(appPath(a.handle, "people"), { people: who.body });
      onSaved();
      onClose();
    }, "Saved");
  return (
    <Sheet
      title={`Who can use ${a.name}?`}
      onClose={onClose}
      testid="app-people"
      footer={
        <button type="button" className="tk-cta" disabled={act.busy} onClick={save} data-testid="app-people-save">
          {act.busy ? "Saving…" : "Save"}
        </button>
      }
    >
      <div className="ba-sheet">
        <People name={a.name} got={got} on={who.on} pins={who.pins} me={me?.user?.id} onPick={who.pick} onPin={who.pin} />
        <ErrorBox error={act.error} />
      </div>
    </Sheet>
  );
}

/** An app's link or QR code (/a/gorro) in a business's session: for the
 * business, for the person's own side, or both. */
export function AppLinkInside() {
  const { handle = "" } = useParams();
  const word = handle.toLowerCase();
  const { me } = useAuth();
  const sw = useSwitch(`/a/${encodeURIComponent(word)}`);
  const app = useLoad(() => findApp(word), [word]);
  const a = app.data;
  const can = (who: string) => !a?.for || a.for.includes(who);
  const you: ReactNode = (
    <button type="button" className={a && can("businesses") ? undefined : "primary"} disabled={sw.busy} onClick={() => sw.go("you")} data-testid="open-on-you">
      {a && can("businesses") ? "Use it on You" : "Open it on You"}
    </button>
  );
  if (!a && !app.error) return <Skeleton rows={3} />;
  return (
    <section className="card" data-testid="apps-on-you">
      {a ? (
        <>
          <div className="ba-head big">
            <AppMark name={a.name} colour={a.colour} size={42} />
            <h1 className="ba-head-words">{a.name}</h1>
          </div>
          <p>{a.about}</p>
          <p>{!can("people") ? "This app is for businesses." : can("businesses") ? "Your business can use it, and so can you, on your own side of Taskiem." : "This app is for people. Use it on your own side of Taskiem (You), not in this business."}</p>
        </>
      ) : (
        <>
          <h1>An app of your own</h1>
          <p>You use a company’s app on your own side of Taskiem (You), not in this business.</p>
        </>
      )}
      <div className="row-actions">
        {a && can("businesses") && (
          <Link className="button primary" to={`/chat?with=taskiem&app=${encodeURIComponent(word)}`} data-testid="open-in-business">
            Use it in {me?.tenant_name || "your business"}
          </Link>
        )}
        {can("people") && you}
      </div>
      <ErrorBox error={sw.error} />
    </section>
  );
}

