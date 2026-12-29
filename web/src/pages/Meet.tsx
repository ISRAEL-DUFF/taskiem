import type { ReactNode } from "react";
import { get, post } from "../api";
import { useAuth } from "../auth";
import { blockWords, factsLine, NOT_CONNECTED, sinceWords, whatWords, type LinkFacts, type Meet } from "../lib/meet";
import type { BusinessLink } from "../lib/links";
import { ErrorBox, useAction, useLoad } from "../ui";
import { ChatAvatar } from "./ChatAvatar";
import { useConfirm, type Ask } from "./ConfirmSheet";

// Trading with a business before connecting with it (docs/spec/
// business-links.md §16.12): the slips of the chat, asking to connect and
// answering, and blocking it, in the same words everywhere.

export const readFacts = (link: string) => get<LinkFacts>(`/v1/links/${encodeURIComponent(link)}/about`);

export type MeetAct = "Connect" | "Withdraw" | "Accept" | "Not now" | "Block";

/** What is asked before a business is blocked: for one that trades with us
 * without a connection, what it does to the orders open now. */
export async function blockAsk(link: string, name: string): Promise<Ask> {
  // As they are now: an order may have come, or been paid, since.
  const f = await readFacts(link).catch(() => undefined);
  return {
    title: `Block ${name}?`,
    body: f && !f.connected && f.first ? blockWords(f) : "Their requests will not reach you, and they are not told.",
    ok: "Block",
    danger: true,
  };
}

/**
 * Asking a business to connect, after a word on what it means. `ask` answers
 * with the ask as our side has it (true when the server did not say), or
 * nothing when it was not made. `buying`: we buy from them.
 */
export function useConnect(buying: boolean) {
  const { confirm, node } = useConfirm();
  const run = useAction();
  const ask = async ({ business, name }: { business: string; name: string }): Promise<BusinessLink | true | undefined> => {
    const yes = await confirm({
      title: `Connect with ${name}?`,
      body: buying
        ? "They are asked first. Once they say yes, they can give you special prices, take your offers and let you pay later."
        : "They are asked first. Once they say yes, you can give them special prices, take offers and let them pay later.",
      ok: "Ask to connect",
      cancel: "Not now",
    });
    if (!yes) return undefined;
    let made: BusinessLink | true = true;
    const done = await run.run(async () => {
      const out = await post<{ link?: BusinessLink }>("/v1/links", { business, role: buying ? "supplier" : "customer" });
      made = out.link ?? true;
    }, `Asked ${name} to connect`);
    return done ? made : undefined;
  };
  return { ask, confirm, node, run };
}

/**
 * Connect, Withdraw, Accept, Not now and Block with one business, each asked
 * about first where it should be. `act` answers whether it was done; `node`
 * goes on the page.
 */
export function useMeet({
  link,
  business,
  name,
  buying,
}: {
  link: string;
  business: string;
  name: string;
  /** We buy from them (else they buy from us). */
  buying: boolean;
}): {
  act: (what: MeetAct) => Promise<boolean>;
  busy: boolean;
  error: unknown;
  node: ReactNode;
} {
  const { ask, confirm, node, run } = useConnect(buying);
  const act = async (what: MeetAct): Promise<boolean> => {
    const to = (answer: string) => () => post(`/v1/links/${encodeURIComponent(link)}/${answer}`);
    switch (what) {
      case "Connect":
        return !!(await ask({ business, name }));
      case "Block":
        return (await confirm(await blockAsk(link, name))) && run.run(to("block"), `${name} is blocked`);
      case "Accept":
        return run.run(to("accept"), `Connected with ${name}`);
      case "Withdraw":
        return run.run(to("cancel"), "Taken back");
      case "Not now":
        return run.run(to("decline"), "Not connected. Orders carry on as they are");
    }
  };
  return { act, busy: run.busy, error: run.error, node };
}

/** One of the slips of a chat with a business not connected, its answers at
 * its foot (`onAct`: none for someone who may not link the business). */
export function MeetSlip({
  what,
  name,
  logo,
  facts,
  asked = false,
  arrive = false,
  busy = false,
  onAct,
}: {
  what: Meet;
  name: string;
  logo?: string;
  facts?: LinkFacts;
  /** An ask to connect stands already, so the first slip asks no more. */
  asked?: boolean;
  /** It came while the chat was open: it comes in gently. */
  arrive?: boolean;
  busy?: boolean;
  onAct?: (act: MeetAct) => void;
}) {
  const buying = facts?.first?.bought !== false;
  const slips: Record<Meet, { title: string; lines: (string | undefined)[]; quiet?: MeetAct; main?: MeetAct }> = {
    first: { title: "First order from them", lines: [facts && whatWords(facts), facts && sinceWords(facts)], quiet: "Block", main: asked ? undefined : "Connect" },
    buying: { title: "You are not connected yet", lines: ["Connect to get special prices, make offers and ask to pay later"], quiet: "Connect" },
    asked: { title: "You asked to connect", lines: ["Waiting for their answer. Orders carry on as they are"], quiet: "Withdraw" },
    asks: {
      title: "They asked to connect",
      lines: [buying ? "Then they can give you special prices and let you pay later" : "Then you can give them special prices and let them pay later"],
      quiet: "Not now",
      main: "Accept",
    },
  };
  const { title, lines, quiet, main } = slips[what];
  const button = (a: MeetAct, primary: boolean) => (
    <button type="button" className={`small${primary ? " primary" : ""}`} disabled={busy} onClick={() => onAct?.(a)}>
      {a}
      <span className="sr-only">: {name}</span>
    </button>
  );
  return (
    <article className={`tk-chatcard tk-meet${arrive ? " arrive" : ""}`} aria-label={title} data-testid={`meet-${what}`}>
      <span className="tk-meet-who">
        <ChatAvatar name={name} logo={logo} />
        <span>
          <span className="card-title">{title}</span>
          {lines.filter(Boolean).map((l) => (
            <span key={l} className="tk-chatcard-sub">
              {l}
            </span>
          ))}
        </span>
      </span>
      {onAct && (quiet || main) && (
        <span className="tk-meet-acts">
          {quiet && button(quiet, false)}
          {main && button(main, true)}
        </span>
      )}
    </article>
  );
}

/** On a seller's order from a business not connected, in the place of how it
 * may pay (which needs a connection): who it is, with Connect and Block. */
export function FirstOrderCard({ link, name, reference, onDone }: { link: string; name: string; reference: string; onDone: () => void }) {
  const { can } = useAuth();
  const may = can("link.manage");
  const about = useLoad(() => readFacts(link), [link]);
  const f = about.data;
  const meet = useMeet({ link, business: f?.business ?? "", name, buying: false });
  const act = async (what: MeetAct) => {
    if (await meet.act(what)) {
      about.reload();
      onDone();
    }
  };
  if (!f) return about.error ? <ErrorBox error={about.error} /> : null;
  const blocked = "Blocked, they can’t order from you or message you, and they are not told.";
  return (
    <section className="card" aria-labelledby="order-first" data-testid="order-first">
      <h2 id="order-first">{f.first?.reference === reference ? `First order from ${name}` : `${name}: ${NOT_CONNECTED.toLowerCase()}`}</h2>
      <p>{factsLine(f)}</p>
      <p className="hint">
        {f.connect === "requested"
          ? "You asked to connect. Orders carry on while you wait."
          : f.connect === "asked_us"
            ? "They asked to connect. Then you can give them special prices and let them pay later."
            : may
              ? "You are not connected. Connect to give them special prices or let them pay later."
              : "You are not connected. An owner or admin can connect."}
        {may && ` ${blocked}`}
      </p>
      <ErrorBox error={meet.error} />
      {may && (
        <div className="row-actions">
          {f.connect === "requested" ? (
            <button type="button" disabled={meet.busy} onClick={() => void act("Withdraw")}>
              Withdraw
            </button>
          ) : f.connect === "asked_us" ? (
            <>
              <button type="button" className="primary" disabled={meet.busy} onClick={() => void act("Accept")}>
                Accept
              </button>
              <button type="button" disabled={meet.busy} onClick={() => void act("Not now")}>
                Not now
              </button>
            </>
          ) : (
            <button type="button" disabled={meet.busy} onClick={() => void act("Connect")}>
              Connect
            </button>
          )}
          <button type="button" className="danger" disabled={meet.busy} onClick={() => void act("Block")}>
            Block
          </button>
        </div>
      )}
      {meet.node}
    </section>
  );
}
