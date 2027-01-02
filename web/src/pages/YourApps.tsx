import { useState } from "react";
import { Link, Navigate, useLocation, useNavigate, useParams } from "react-router-dom";
import { ApiError, del, get, patch } from "../api";
import { Icon } from "../icons";
import { appPath, appsPage, appSentWords, appDay, appStands, appTroubleWords, appWaits, readApps, type AppCard, type PersonApp } from "../lib/bizapps";
import { ErrorBox, fmtTime, Item, Items, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";
import { AppMark, AppName, AppReportSheet } from "./BizAppCard";
import { AskOwner, useAppOwner, useAppPeople } from "./BizAppInside";
import { AppDaySheet } from "./BizAppPay";
import { repeatsPage } from "./BizAppRepeat";
import { youMoneyOn } from "../lib/youMoney";
import { naira } from "../lib/invoices";
import { AppCodeSheet, appCardOf, bringAccount } from "./BizAppTurns";
import { useConfirm } from "./ConfirmSheet";
import { useSwitch } from "./Switch";

// Your apps (docs/spec/business-apps.md §8.4, §12): the business apps a
// person added, and one of them: who runs it, what it sees, its messages,
// what went to it, and the ways out. The phone app's biz_apps_page.dart.

/** The door to them in You's Settings. */
export function YourAppsCard() {
  return (
    <section className="card" aria-labelledby="you-apps-h">
      <h2 id="you-apps-h">Your apps</h2>
      <Items label="Your apps">
        <Item to="/you/apps" icon="storefront" title="Your apps" sub="Companies you use from your Taskiem chat, and what each one sees." testid="you-apps-row" />
        <Item to="/you/repeated-payments" icon="calendar" title="Repeated payments" sub="What you agreed to pay companies every month, and how to stop it." testid="you-repeats-row" />
      </Items>
    </section>
  );
}

export function YourAppsPage() {
  const you = youMoneyOn();
  const title = you ? "Your apps" : "Apps";
  const apps = useLoad(readApps, []);
  return (
    <>
      <p className="crumbs">
        {you ? <Link to="/you/settings">Back to Settings</Link> : <Link to="/settings">Back to Settings</Link>}
      </p>
      <PageHeader title={title} description={you ? "Companies you use from your Taskiem chat. Type / and the name there." : "Other companies your business uses from its Taskiem chat. Type / and the name there."} />
      <ErrorBox error={apps.error} />
      {!apps.data && !apps.error && <Skeleton rows={2} />}
      {apps.data?.length === 0 && (
        <div className="empty" data-testid="apps-none">
          <Icon name="storefront" />
          <p>No apps yet. When a company gives you its word for Taskiem, type it after / in your Taskiem chat, like /gorro.</p>
        </div>
      )}
      {!!apps.data?.length && (
        <ul className="items" aria-label={title}>
          {apps.data.map((a) => (
            <li key={a.handle} data-testid="your-app" data-handle={a.handle}>
              <Link className="item" to={appsPage(a.handle)}>
                <AppMark name={a.name} colour={a.colour} size={40} />
                <span className="grow">
                  <span className="item-top">
                    <span className="title">
                      <AppName name={a.name} checked={!!a.checked_at} />
                    </span>
                  </span>
                  <span className="sub">{(a.barred && "The owner has not chosen you to use it") || appStands(a) || appWaits(a) || `${a.about} · /${a.handle}`}</span>
                </span>
                <Icon name="chevron" className="go" />
              </Link>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}

/** What an app may see of a person: its words here, and its picture. */
/** The same of a business. */
const SHOP_SEEN: Record<string, [string, string]> = {
  name: ["Your business’s name", "storefront"],
  phone: ["Your business’s phone number", "phone"],
};
const SEEN: Record<string, [string, string]> = {
  name: ["Your name", "members"],
  phone: ["Your phone number", "phone"],
  email: ["Your email", "mail"],
  wallet_account: ["Your wallet’s account number", "bank"],
};

export function YourAppPage() {
  const { handle = "" } = useParams();
  const nav = useNavigate();
  const app = useLoad(() => get<{ app: PersonApp }>(appPath(handle)).then((r) => r.app), [handle]);
  const act = useAction();
  const sure = useConfirm();
  const [reporting, setReporting] = useState(false);
  const [day, setDay] = useState(false);
  // Bringing the account they have there: its code, then what came of it.
  const [code, setCode] = useState<AppCard>();
  const a = app.data;
  const shop = !youMoneyOn();
  const owner = useAppOwner();
  const seen = shop ? SHOP_SEEN : SEEN;
  const people = useAppPeople(a);
  const gone = app.error instanceof ApiError && (app.error.status === 404 || app.error.status === 409);
  const remove = async () => {
    if (!a) return;
    const yes = await sure.confirm({
      title: `Remove ${a.name}?`,
      body: `What you have with ${a.name} stays with ${a.name}. Add it again to see it here.`,
      ok: `Remove ${a.name}`,
      cancel: "Keep it",
      danger: true,
    });
    if (yes && (await act.run(() => del(appPath(a.handle)), `Removed ${a.name}`))) nav(appsPage());
  };
  const contact = a?.help?.phone ? `tel:${a.help.phone}` : a?.help?.email ? `mailto:${a.help.email}` : undefined;
  return (
    <>
      <p className="crumbs">
        <Link to={appsPage()}>{shop ? "Back to Apps" : "Back to Your apps"}</Link>
      </p>
      {gone ? <p className="notice">{shop ? "Your business has not added this app, or it was removed." : "You have not added this app, or it was removed."}</p> : <ErrorBox error={app.error} />}
      {!a && !app.error && <Skeleton rows={3} />}
      {a && (
        <>
          <header className="ba-top">
            <AppMark name={a.name} colour={a.colour} size={54} />
            <div>
              <h1>{a.name}</h1>
              <p className="sub">
                <AppName name={a.company} checked={!!a.checked_at} />
              </p>
              <p className="sub">{appStands(a) || (a.closes_on ? `Closes on ${appDay(a.closes_on)}. You can use it until then.` : a.added_at ? `Added ${fmtTime(a.added_at)}` : a.about)}</p>
            </div>
          </header>
          {a.note && <p className="notice">{a.note}</p>}
          {a.barred && (
            <div className="notice" data-testid="app-barred">
              <p>The owner has not chosen you to use {a.name} here.</p>
              <AskOwner path={appPath(a.handle, "ask-owner")} />
            </div>
          )}
          <section className="card" data-testid="app-page">
            <ul className="items" aria-label={a.name}>
              {people.row}
              {(a.asks ?? []).length === 0 && <Row icon="members" title="What it sees" sub={<div className="sub">None of your details</div>} />}
              {(a.asks ?? []).map((k) => {
                const on = !!a.sees?.includes(k);
                return (
                  <Row
                    key={k}
                    icon={seen[k]?.[1] ?? "members"}
                    title={seen[k]?.[0] ?? k}
                    testid="app-sees"
                    side={
                      <input
                        type="checkbox"
                        role="switch"
                        aria-label={`${a.name} sees: ${seen[k]?.[0] ?? k}`}
                        checked={on}
                        disabled={act.busy || !owner}
                        onChange={() =>
                          void act.run(async () => {
                            // Only what it asks for now, or it is refused.
                            await patch(appPath(a.handle), { sees: (a.asks ?? []).filter((x) => (x === k ? !on : a.sees?.includes(x))) });
                            app.reload();
                          }, false)
                        }
                      />
                    }
                    sub={<div className="sub">{on ? `${a.name} sees it` : `${a.name} does not see it. Some of what it does may need it.`}</div>}
                  />
                );
              })}
              <Row
                icon="bell"
                title="Messages"
                side={
                  <input
                    type="checkbox"
                    role="switch"
                    aria-label={`Messages from ${a.name}`}
                    checked={!!a.reminders}
                    disabled={act.busy || !owner}
                    onChange={(e) => {
                      const reminders = e.target.checked;
                      void act.run(async () => {
                        await patch(appPath(a.handle), { reminders });
                        app.reload();
                      }, false);
                    }}
                  />
                }
                sub={<div className="sub">{a.reminders ? "Reminders and news of what you have there" : `Muted: ${a.name} cannot write to ${shop ? "the business" : "you"}`}</div>}
              />
              {a.reminders && (
                <Row
                  icon="bell"
                  title="Offers"
                  testid="app-offers"
                  side={
                    <input
                      type="checkbox"
                      role="switch"
                      aria-label={`Offers from ${a.name}`}
                      checked={!!a.offers}
                      disabled={act.busy || !owner}
                      onChange={(e) => {
                        const offers = e.target.checked;
                        void act.run(async () => {
                          await patch(appPath(a.handle), { offers });
                          app.reload();
                        }, false);
                      }}
                    />
                  }
                  sub={<div className="sub">At most one a week</div>}
                />
              )}
              {a.pays && (
                <Row icon="wallet" title={shop ? "The most in a day" : "Most you can pay it in a day"} testid="app-day-limit" sub={<div className="sub">{naira(a.day_limit_kobo ?? 0)}{shop ? " for the business" : ", from your wallet"}</div>}>
                  {owner && (
                    <button type="button" className="small" onClick={() => setDay(true)}>
                      Change<span className="sr-only"> the most you can pay {a.name} in a day</span>
                    </button>
                  )}
                </Row>
              )}
              {a.pays && <Item to={repeatsPage()} icon="calendar" title="Repeated payments" sub={shop ? "What the business agreed to pay again and again" : "What you agreed to pay again and again"} />}
              {!shop && <Item to={`/you/apps/${encodeURIComponent(a.handle)}/sent`} icon="file" title={`What went to ${a.name}`} sub="The last things asked, and when" />}
              {a.accounts && (
                <Row
                  icon="members"
                  title={`Your ${a.name} account`}
                  testid="app-account"
                  sub={<div className="sub">{a.linked_at ? `Brought in: ${fmtTime(a.linked_at)}` : shop ? "If the business had one before Taskiem, bring it here" : "If you had one before Taskiem, bring it here"}</div>}
                >
                  <button type="button" className="small" disabled={act.busy} onClick={() => void act.run(async () => setCode(appCardOf(await bringAccount(a.handle)) ?? undefined), false)}>
                    {act.busy ? "Asking…" : a.linked_at ? "Bring another" : "Bring it"}
                  </button>
                </Row>
              )}
              {contact && (
                <Row
                  icon="phone"
                  title={`Talk to ${a.name}`}
                  sub={
                    <div className="sub">
                      <a href={contact}>{a.help?.phone ?? a.help?.email}</a>
                      {a.help?.hours && <div>{a.help.hours}</div>}
                    </div>
                  }
                />
              )}
            </ul>
            <ErrorBox error={act.error} />
            <div className="row-actions">
              <button type="button" onClick={() => setReporting(true)}>
                Report {a.name}
              </button>
              {owner && (
                <button type="button" className="danger" disabled={act.busy} onClick={() => void remove()}>
                  Remove {a.name}
                </button>
              )}
            </div>
          </section>
          {shop && !a.barred && <UsedFor app={a} owner={owner} />}
          {code?.view === "code" ? (
            <AppCodeSheet card={code} onClose={() => setCode((x) => (x?.view === "code" ? undefined : x))} onSaid={(m) => setCode(appCardOf(m) ?? undefined)} onChanged={() => app.reload()} />
          ) : (
            code && (
              <p className="notice" role="status">
                {code.sorry || code.answer?.text || appTroubleWords(code)}
              </p>
            )
          )}
          {people.sheet}
          {day && <AppDaySheet app={a} onClose={() => setDay(false)} onSaved={() => app.reload()} />}
          {reporting && <AppReportSheet app={a} onClose={() => setReporting(false)} />}
        </>
      )}
      {sure.node}
    </>
  );
}

interface Sent {
  customer: { id?: string; account?: string; name?: string; phone?: string; email?: string; wallet_account?: { number: string; bank?: string; name?: string } };
  sent: { id: string; title: string; state: string; trouble?: string; at: string; values?: { label: string; value: string }[]; by?: string; amount_kobo?: number; approved_by?: string }[];
}

/** What the business used an app for: who asked, what was paid, and who
 * approved it. An owner sees everyone's, others their own. */
function UsedFor({ app: a, owner }: { app: PersonApp; owner: boolean }) {
  const got = useLoad(() => get<Sent>(appPath(a.handle, "sent")), [a.handle]);
  return (
    <section className="card" aria-labelledby="app-used">
      <h2 id="app-used">What it was used for</h2>
      <ErrorBox error={got.error} />
      {!got.data && !got.error && <Skeleton rows={2} />}
      {got.data?.sent.length === 0 && <p className="hint">Nothing yet.</p>}
      <ul className="items" aria-label="What it was used for">
        {got.data?.sent.map((x) => (
          <Row
            key={x.id}
            letter={x.by}
            icon={x.by ? undefined : "storefront"}
            title={x.title}
            testid="app-used-for"
            side={x.amount_kobo ? <strong>{naira(x.amount_kobo)}</strong> : undefined}
            sub={
              <>
                <div className="sub">{[x.by, x.approved_by && `${x.approved_by} approved`, fmtTime(x.at), x.state !== "done" && appSentWords(x.state, x.trouble, true)].filter(Boolean).join(" · ")}</div>
                {x.values?.map((v) => (
                  <div key={v.label} className="sub">
                    {v.label}: {v.value}
                  </div>
                ))}
              </>
            }
          />
        ))}
      </ul>
      <p className="hint">{owner ? "What was typed is kept here for 7 days." : "What you asked for yourself. An owner sees everyone’s."}</p>
    </section>
  );
}

export function AppSentPage() {
  const { handle = "" } = useParams();
  const app = useLoad(() => get<{ app: PersonApp }>(appPath(handle)).then((r) => r.app), [handle]);
  const got = useLoad(() => get<Sent>(appPath(handle, "sent")), [handle]);
  const name = app.data?.name ?? "this app";
  const c = got.data?.customer ?? {};
  const who = [
    ["Your name", c.name, "members"],
    ["Your phone number", c.phone, "phone"],
    ["Your email", c.email, "mail"],
    ["Your wallet’s account number", c.wallet_account && [c.wallet_account.number, c.wallet_account.bank, c.wallet_account.name].filter(Boolean).join(", "), "bank"],
    ["Your account there", c.account, "members"],
    ["The number it knows you by", c.id, "lock"],
  ].filter((x): x is [string, string, string] => !!x[1]);
  return (
    <>
      <p className="crumbs">
        <Link to={`/you/apps/${encodeURIComponent(handle)}`}>Back to {name}</Link>
      </p>
      <PageHeader title={`What went to ${name}`} description="What you typed is kept here for 7 days." />
      <ErrorBox error={got.error} />
      {!got.data && !got.error && <Skeleton rows={3} />}
      {got.data && (
        <>
          <section className="card" aria-labelledby="app-who">
            <h2 id="app-who">Who you are to it</h2>
            <ul className="items">
              {who.map(([label, value, icon]) => (
                <Row key={label} icon={icon} title={value} sub={<div className="sub">{label}</div>} />
              ))}
            </ul>
          </section>
          <section className="card" aria-labelledby="app-asked">
            <h2 id="app-asked">What went, and when</h2>
            {got.data.sent.length === 0 && <p className="hint">Nothing yet.</p>}
            <ul className="items">
              {got.data.sent.map((x) => (
                <Row
                  key={x.id}
                  icon={x.state === "done" ? "check" : x.state === "sorry" || x.state === "trouble" ? "warn" : "clock"}
                  title={x.title}
                  testid="app-sent"
                  sub={
                    <>
                      <div className="sub">
                        {fmtTime(x.at)} · {appSentWords(x.state, x.trouble)}
                      </div>
                      {x.values?.map((v) => (
                        <div key={v.label} className="sub">
                          {v.label}: {v.value}
                        </div>
                      ))}
                    </>
                  }
                />
              ))}
            </ul>
          </section>
        </>
      )}
    </>
  );
}

/** An app's link or QR code (/a/gorro) on You: its sheet, over the chat. */
export function AppLinkOnYou() {
  const { handle = "" } = useParams();
  return <Navigate to={`/you/taskiem?app=${encodeURIComponent(handle.toLowerCase())}`} replace />;
}

/** The same in a business's session: a person's apps are on You. */
export function AppsOnYou() {
  const loc = useLocation();
  const sw = useSwitch(loc.pathname);
  return (
    <section className="card" data-testid="apps-on-you">
      <h1>An app of your own</h1>
      <p>You use a company's app on your own side of Taskiem (You), not in this business.</p>
      <button type="button" className="primary" disabled={sw.busy} onClick={() => sw.go("you")} data-testid="open-on-you">
        Open it on You
      </button>
      <ErrorBox error={sw.error} />
    </section>
  );
}
