import { Link, useNavigate, useParams } from "react-router-dom";
import { ApiError, get } from "../api";
import { Icon } from "../icons";
import { appDay, type AppLinkCard } from "../lib/bizapps";
import { ErrorBox, Skeleton, useLoad } from "../ui";
import { AppMark, AppName } from "./BizAppCard";

/** An app's link or QR code, /a/gorro, for someone signed out (docs/spec/
 * business-apps.md §6.9): what it is and who runs it. Signed in, it opens
 * over their Taskiem chat (AppLinkOnYou). */
export function AppLinkPage() {
  const { handle = "" } = useParams();
  const nav = useNavigate();
  const card = useLoad(() => get<AppLinkCard>(`/v1/app-links/${encodeURIComponent(handle.toLowerCase())}`), [handle]);
  const signIn = `/login?next=${encodeURIComponent(`/a/${handle.toLowerCase()}`)}`;
  if (card.error instanceof ApiError && card.error.status === 404)
    return (
      <div className="login card way-in chat-link-page" data-testid="app-link-gone">
        <h1>No app here now</h1>
        <p className="way-in-line">No app answers to /{handle.toLowerCase()}. Check the link with whoever gave it to you.</p>
        <p className="hint way-in-other">
          <Link to="/login">Sign in to Taskiem</Link>
        </p>
      </div>
    );
  const c = card.data;
  if (!c)
    return (
      <div className="login card way-in chat-link-page">
        <h1 className="sr-only">A company’s app</h1>
        {card.error ? <ErrorBox error={card.error} /> : <Skeleton rows={3} label="Opening the link…" />}
      </div>
    );
  const row = (icon: string, title: string, sub: string) => (
    <li>
      <Icon name={icon} />
      <span>
        <b>{title}</b>
        <span className="ba-row-sub">{sub}</span>
      </span>
    </li>
  );
  return (
    <div className="login card way-in chat-link-page ba-link" data-testid="app-link-page">
      <AppMark name={c.name} colour={c.colour} size={84} />
      <h1>
        <AppName name={c.name} checked={!!c.checked_as} />
      </h1>
      <p className="ba-link-about">{c.about}</p>
      <ul className="ba-about">
        {row("approvals", c.checked_as || c.business, c.checked_as ? "Checked by Taskiem" : "Who runs it")}
        {row("chat", "It works in your Taskiem chat", `Type /${c.handle} and ask`)}
        {c.closes_on && row("clock", `Closes on ${appDay(c.closes_on)}`, "You can use it until then")}
        {row("members", `${c.name} runs this, not Taskiem`, "You see what it asks for before you add it")}
      </ul>
      <button type="button" className="primary" onClick={() => nav(signIn)} data-testid="app-link-sign-in">
        Sign in to add it
      </button>
      <p className="hint way-in-other">New here? Your phone number makes an account.</p>
      {c.app && (
        <a className="button" href={c.app} target="_blank" rel="noopener noreferrer">
          Get the Taskiem app
        </a>
      )}
    </div>
  );
}
