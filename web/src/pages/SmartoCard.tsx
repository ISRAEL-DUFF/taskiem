import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import { get, post, ApiError } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { KitField, Sheet } from "../kit";
import { toast } from "../toast";
import { ErrorBox, useLoad } from "../ui";
import {
  BANK_SEARCH_FROM,
  bankFields,
  bankValue,
  cleanNumber,
  filterBanks,
  nameProblem,
  numberProblem,
  savedBase,
  type BankList,
  type SavedList,
} from "../lib/saved";
import {
  SMARTO_ACTS,
  SMARTO_TILES,
  smartoDetail,
  smartoNameOf,
  smartoPartWords,
  thingsWords,
  type SmartoCard,
  type SmartoDetail,
  type SmartoGroup,
} from "../lib/smarto";
import { ChatAvatar } from "./ChatAvatar";
import { FormFrame } from "./FormFrame";
import { SmartSheet } from "./SavedSmart";

// Smarto in the Taskiem chat (docs/spec/saved-smart-objects.md §16;
// api/saved_smarto_chat.go; the phone app's smarto_card.dart draws the
// same): what "/smarto" shows. All of the person's Smartos, each opened
// with a click; one, its account, phone, email and address as tiles with
// Pay, Airtime, Deliver and Invoice under them; and New Smarto. What a
// card holds is the server's, masked, read again after a change. The
// buttons start the sentence in the message box, so a payment is read and
// asked about as when it is typed.

/** Rows before "See all". */
const ROWS = 6;

/** The sheet over the chat: New Smarto, one more thing, or the Smarto. */
export type SmartoSheetOf =
  | { open: "new"; title: string }
  | { open: "add"; owner: "mine" | "business"; id: string; name: string; title: string; smart: boolean; group?: SmartoGroup }
  | { open: "edit"; owner: "mine" | "business"; id: string };

/** The sheet a card's answer opens: "/smarto new", "add ade", "edit ade". */
export function smartoSheetOf(c: SmartoCard): SmartoSheetOf | undefined {
  if (c.open === "new") return { open: "new", title: c.title };
  if (!c.id || c.gone) return undefined;
  if (c.open === "edit" && c.to_change) return { open: "edit", owner: c.owner, id: c.id };
  if (c.open === "add") return { open: "add", owner: c.owner, id: c.id, name: c.name, title: c.title, smart: c.view === "one" };
  return undefined;
}

/** One tile: what is known, in its kind's colour, or a dashed Add. */
function Tile({ tile, title, count = 1, disabled, onClick }: { tile: (typeof SMARTO_TILES)[number]; title?: string; count?: number; disabled?: boolean; onClick: () => void }) {
  return (
    <button
      type="button"
      className={`tk-fact ${title ? tile.group : "add"}`}
      disabled={disabled}
      onClick={onClick}
      data-testid={`smarto-tile-${tile.group}`}
    >
      <span className="tk-fact-top">
        <Icon name={tile.icon} />
        {title && count > 1 && <span className="tk-fact-n" aria-hidden="true">{count}</span>}
      </span>
      <span className={`tk-fact-title${title?.includes(" ") ? "" : " one"}`}>{title ?? "Add"}</span>
      <span className="tk-fact-what">
        {tile.what}
        {title && count > 1 && <span className="sr-only">, {count} of them</span>}
      </span>
    </button>
  );
}

function DoIt({ label, onClick }: { label: string; onClick: () => void }) {
  return (
    <button type="button" className="tk-smarto-new" onClick={onClick}>
      <span aria-hidden="true">
        <Icon name="plus" />
      </span>
      {label}
    </button>
  );
}

export function SmartoChatCard({
  card: c,
  onSay,
  onStart,
  onOpen,
}: {
  card: SmartoCard;
  /** Said in the chat ("/smarto ade"). */
  onSay: (words: string) => void;
  /** A sentence started in the message box; name is the one it names. */
  onStart: (before: string, after: string, name: string) => void;
  onOpen: (s: SmartoSheetOf) => void;
}) {
  const [all, setAll] = useState(false);
  const frame = (label: string, inside: React.ReactNode) => (
    <article className="tk-chart tk-smarto" aria-label={label} data-testid="smarto-card" data-view={c.view}>
      {inside}
    </article>
  );
  if (c.view === "list") {
    if (c.smartos.length === 0)
      return frame(
        "Your Smartos: none yet",
        <>
          <b className="tk-smarto-title">No Smarto yet</b>
          <p className="tk-smarto-line">A Smarto is one name for everything about someone: accounts, phones, email, address. Then "send 5k to @ade" is all you type.</p>
          <DoIt label="New Smarto" onClick={() => onOpen({ open: "new", title: "" })} />
        </>,
      );
    const shown = all ? c.smartos : c.smartos.slice(0, ROWS);
    return frame(
      `Your Smartos: ${c.count}`,
      <>
        <span className="tk-owing-kicker">Your Smartos · {c.count}</span>
        <ul className="tk-owing-rows">
          {shown.map((x) => {
            const twice = c.smartos.filter((y) => y.name === x.name).length > 1;
            const sub = [twice ? (x.owner === "mine" ? "Yours" : "The business's") : "", x.hint].filter(Boolean).join(" · ");
            return (
              <li key={x.id}>
                <button type="button" className="tk-owing-row" onClick={() => onSay(`/smarto ${x.name}`)} data-testid="smarto-row" data-name={x.name}>
                  <ChatAvatar name={x.title} />
                  <span className="tk-owing-words">
                    <span className="tk-owing-name">{x.title}</span>
                    {sub && <span className="tk-owing-line tk-smarto-cut">{sub}</span>}
                  </span>
                  <span className="tk-smarto-count">{thingsWords(x.count)}</span>
                </button>
              </li>
            );
          })}
        </ul>
        {shown.length < c.smartos.length && (
          <button type="button" className="link tk-smarto-all" onClick={() => setAll(true)}>
            See all {c.smartos.length}
          </button>
        )}
        {all && c.count > c.smartos.length && <p className="tk-smarto-line">The rest are on the Saved page.</p>}
        <DoIt label="New Smarto" onClick={() => onOpen({ open: "new", title: "" })} />
      </>,
    );
  }
  if (c.view === "one" && c.gone) return frame(`${c.title}: removed`, <p className="tk-smarto-line">The Smarto @{c.name} has been removed.</p>);
  if (c.view === "one") {
    const edit = () => onOpen({ open: "edit", owner: c.owner, id: c.id });
    const others = c.parts.filter((p) => !SMARTO_TILES.some((k) => k.group === p.group));
    const acts = SMARTO_ACTS.filter((a) => c.can.includes(a.act));
    return frame(
      `${c.title}, a Smarto`,
      <>
        <span className="tk-smarto-head">
          <ChatAvatar name={c.title} />
          <span className="tk-owing-words">
            <b className="tk-smarto-title">{c.title}</b>
            <span className="tk-owing-line">@{c.name}</span>
          </span>
          {c.to_change && (
            <button type="button" className="link" onClick={edit}>
              Edit<span className="sr-only"> {c.title}</span>
            </button>
          )}
        </span>
        <div className="tk-facts">
          {SMARTO_TILES.map((k) => {
            const ps = c.parts.filter((p) => p.group === k.group);
            const main = ps.find((p) => p.main) ?? ps[0];
            if (!main && !c.to_change) return null;
            return (
              <Tile
                key={k.group}
                tile={k}
                title={main && smartoPartWords(main)}
                count={ps.length}
                onClick={main ? edit : () => onOpen({ open: "add", owner: c.owner, id: c.id, name: c.name, title: c.title, smart: true, group: k.group })}
              />
            );
          })}
        </div>
        {others.length > 0 && <p className="tk-smarto-line">Also: {others.map((p) => [p.label, p.hint].filter(Boolean).join(" ")).join(" · ")}</p>}
        {acts.length > 0 && (
          <div className="tk-smarto-acts">
            {acts.map((a) => (
              <button key={a.act} type="button" onClick={() => onStart(...a.start(c.name), c.name)}>
                <span aria-hidden="true">
                  <Icon name={a.icon} />
                </span>
                {a.label}
                <span className="sr-only"> {c.title}</span>
              </button>
            ))}
          </div>
        )}
      </>,
    );
  }
  if (c.view === "add")
    return frame(
      `Add to @${c.name}`,
      <>
        <b className="tk-smarto-title">{c.title}</b>
        <p className="tk-smarto-line">@{c.name} is one saved thing. Add something to it and it becomes a Smarto.</p>
        <DoIt label={`Add to @${c.name}`} onClick={() => onOpen({ open: "add", owner: c.owner, id: c.id, name: c.name, title: c.title, smart: false })} />
      </>,
    );
  return frame(
    "New Smarto",
    <>
      <b className="tk-smarto-title">New Smarto</b>
      <p className="tk-smarto-line">One name for everything about someone: accounts, phones, email, address.</p>
      <DoIt label={c.title ? `Make ${c.title}` : "Make a Smarto"} onClick={() => onOpen({ open: "new", title: c.title })} />
    </>,
  );
}

/** One thing known of someone: an account (its bank and number), a phone,
 * an email or an address. */
function DetailForm({ mine, group, saveWords, onCancel, save }: { mine: boolean; group: SmartoGroup; saveWords: string; onCancel: () => void; save: (d: SmartoDetail) => Promise<void> }) {
  const [typed, setTyped] = useState("");
  const [area, setArea] = useState("");
  const [bank, setBank] = useState("");
  const [search, setSearch] = useState("");
  const banks = useLoad(() => (group === "account" ? get<BankList>(mine ? "/v1/me/banks" : "/v1/banks") : Promise.resolve(undefined)), [mine, group]);
  const read = (): SmartoDetail => {
    if (group !== "account") {
      const d = smartoDetail(group, typed, area);
      if (typeof d === "string") throw new Error(d);
      return d;
    }
    const b = bankFields(banks.data, bank);
    if (!b) throw new Error("Choose the bank.");
    const wrong = numberProblem(typed);
    if (wrong) throw new Error(wrong);
    const number = cleanNumber(typed);
    return { body: { kind: "bank_account", ...b, account_number: number }, shown: `${b.bank_name} ••${number.slice(-4)}` };
  };
  const shown = filterBanks(banks.data?.banks ?? [], search, bank);
  return (
    <FormFrame saveWords={saveWords} onCancel={onCancel} onSaved={() => undefined} save={async () => (await save(read()), null)}>
      {group === "account" && (
        <>
          {(banks.data?.banks.length ?? 0) > BANK_SEARCH_FROM && (
            <KitField label="Find the bank" hint="Part of its name, such as guaranty or kuda">
              <input type="search" value={search} autoComplete="off" onChange={(e) => setSearch(e.target.value)} />
            </KitField>
          )}
          <KitField label="Bank">
            <select value={bank} onChange={(e) => setBank(e.target.value)} disabled={!banks.data} data-testid="smarto-bank">
              <option value="">{!banks.data ? "Loading the banks…" : shown.length === 0 ? "No bank has that name" : "Choose the bank"}</option>
              {shown.map((b) => (
                <option key={bankValue(b)} value={bankValue(b)}>
                  {b.name}
                </option>
              ))}
            </select>
          </KitField>
          <KitField label="Account number" hint="10 digits">
            <input value={typed} inputMode="numeric" autoComplete="off" maxLength={14} onChange={(e) => setTyped(e.target.value)} data-testid="smarto-detail" />
          </KitField>
          <ErrorBox error={banks.error} />
        </>
      )}
      {group === "phone" && (
        <KitField label="Phone number" hint="For airtime, delivery and invoices">
          <input value={typed} type="tel" autoComplete="off" maxLength={20} onChange={(e) => setTyped(e.target.value)} data-testid="smarto-detail" />
        </KitField>
      )}
      {group === "email" && (
        <KitField label="Email" hint="Where their invoices go">
          <input value={typed} type="text" inputMode="email" autoCapitalize="none" autoComplete="off" maxLength={200} onChange={(e) => setTyped(e.target.value)} data-testid="smarto-detail" />
        </KitField>
      )}
      {group === "address" && (
        <>
          <KitField label="Street and number" hint="Such as 12 Allen Avenue">
            <input value={typed} autoComplete="off" maxLength={200} onChange={(e) => setTyped(e.target.value)} data-testid="smarto-detail" />
          </KitField>
          <KitField label="Area" hint="Such as Ikeja">
            <input value={area} autoComplete="off" maxLength={80} onChange={(e) => setArea(e.target.value)} />
          </KitField>
        </>
      )}
    </FormFrame>
  );
}

const askOf = (g: SmartoGroup) => SMARTO_TILES.find((k) => k.group === g)?.ask ?? "";

/** A name, and what is known of them. The first thing makes the Smarto,
 * the rest go in it. */
function NewSmartoSheet({ title: given, onClose: close, onMade }: { title: string; onClose: () => void; onMade: (name: string) => void }) {
  const { me, can } = useAuth();
  const [title, setTitle] = useState(given);
  const [known, setKnown] = useState<Partial<Record<SmartoGroup, SmartoDetail>>>({});
  // Those saved already, should one after them fail: not sent again.
  const [done, setDone] = useState<SmartoGroup[]>([]);
  const [filling, setFilling] = useState<SmartoGroup>();
  // A business's, for those who may change its saved things; else, or when
  // chosen, the person's own.
  const choose = !!me?.tenant_id && !me.personal && can("saved.manage");
  const [mine, setMine] = useState(!choose);
  const name = smartoNameOf(title);
  // Closed after some of it was saved: it is made, and its card is shown.
  const onClose = () => (done.length > 0 ? onMade(name) : close());
  if (filling)
    return (
      <Sheet title={askOf(filling)} sub={title.trim() || "New Smarto"} onClose={onClose} onBack={() => setFilling(undefined)} testid="smarto-new">
        <DetailForm
          key={filling}
          mine={mine}
          group={filling}
          saveWords="Done"
          onCancel={() => setFilling(undefined)}
          save={async (d) => {
            setKnown((cur) => ({ ...cur, [filling]: d }));
            setFilling(undefined);
          }}
        />
      </Sheet>
    );
  const save = async () => {
    const wrong =
      (title.trim() ? null : "Give them a name, like Tunde or Bola Stores.") ??
      nameProblem(name) ??
      (Object.keys(known).length === 0 ? "Fill in one thing you know about them. The rest can come later." : null);
    if (wrong) throw new Error(wrong);
    const saved = [...done];
    for (const k of SMARTO_TILES) {
      const d = known[k.group];
      if (!d || saved.includes(k.group)) continue;
      try {
        await post(`${savedBase(mine)}/group`, {
          name,
          saved: { ...d.body, title: title.trim() },
          ...(saved.length === 0 ? { new: true, title: title.trim() } : {}),
        });
      } catch (e) {
        if (saved.length > 0) throw new Error(`@${name} is made, but the ${k.what.toLowerCase()} was not saved: ${e instanceof Error ? e.message : "try again."}`, { cause: e });
        if (e instanceof ApiError && e.body.name_taken) throw new Error(`You already have something called @${name}. Choose another name, or type /smarto add ${name} to add to it.`, { cause: e });
        throw e;
      }
      saved.push(k.group);
      setDone([...saved]);
    }
    return null;
  };
  return (
    <Sheet title="New Smarto" sub="One name for everything about someone" onClose={onClose} testid="smarto-new">
      <FormFrame saveWords="Save Smarto" save={save} onSaved={() => onMade(name)}>
        <KitField label="Name" hint={name ? `You will call them up as @${name}` : "A person or a business"}>
          <input value={title} maxLength={80} autoComplete="off" placeholder="Tunde" disabled={done.length > 0} onChange={(e) => setTitle(e.target.value)} data-testid="smarto-name" />
        </KitField>
        <section className="tk-smarto-known" aria-label="What do you know about them?">
          <span className="tk-smarto-ask">What do you know about them?</span>
          <div className="tk-facts">
            {SMARTO_TILES.map((k) => (
              <Tile key={k.group} tile={k} title={known[k.group]?.shown} disabled={done.includes(k.group)} onClick={() => setFilling(k.group)} />
            ))}
          </div>
          <span className="tk-smarto-line">One is enough. The rest can come later.</span>
        </section>
        {choose && done.length === 0 && (
          <KitField label="Who can see it?">
            <span className="tk-chips tk-form-chips" role="group" aria-label="Who can see it?">
              <button type="button" aria-pressed={!mine} onClick={() => setMine(false)}>
                {me.tenant_name || "The business"}
              </button>
              <button type="button" aria-pressed={mine} onClick={() => setMine(true)}>
                Only me
              </button>
            </span>
          </KitField>
        )}
      </FormFrame>
    </Sheet>
  );
}

/** One more thing in a Smarto (or a saved thing, which becomes one): which
 * kind, unless a tile said it, then its form. */
export function AddToSmartoSheet({ mine, name, title, group, onSaved, onClose, onAdded }: { mine: boolean; name: string; title: string; group?: SmartoGroup; /** Something saved already, instead. */ onSaved?: () => void; onClose: () => void; onAdded: () => void }) {
  const [what, setWhat] = useState(group);
  if (!what)
    return (
      <Sheet title={`Add to ${title}`} sub={`@${name}`} onClose={onClose} testid="smarto-add">
        <div className="tk-smarto-which">
          <div className="tk-facts">
            {SMARTO_TILES.map((k) => (
              <Tile key={k.group} tile={k} onClick={() => setWhat(k.group)} />
            ))}
          </div>
          {onSaved && (
            <button type="button" className="tk-btn soft" onClick={onSaved}>
              Something saved already
            </button>
          )}
        </div>
      </Sheet>
    );
  return (
    <Sheet title={askOf(what)} sub={`@${name}`} onClose={onClose} onBack={group ? undefined : () => setWhat(undefined)} testid="smarto-add">
      <DetailForm
        mine={mine}
        group={what}
        saveWords={`Add to @${name}`}
        onCancel={group ? onClose : () => setWhat(undefined)}
        save={async (d) => {
          await post(`${savedBase(mine)}/group`, { name, saved: { ...d.body, title } });
          toast(`Added to @${name}`);
          onAdded();
        }}
      />
    </Sheet>
  );
}

/** The Smarto's own sheet, as the Saved page opens it, read fresh. */
function EditSmarto({ mine, id, onClose, onChanged }: { mine: boolean; id: string; onClose: () => void; onChanged: () => void }) {
  const list = useLoad(() => get<SavedList>(savedBase(mine)), [mine]);
  const smart = list.data?.saved.find((x) => x.id === id);
  const missing = !!list.error || (!!list.data && !smart);
  useEffect(() => {
    if (!missing) return;
    toast(list.error ? "That could not be opened. Try again." : "That Smarto is gone.", "error");
    if (!list.error) onChanged();
    onClose();
  }, [missing]);
  if (!list.data || !smart) return null;
  return <SmartSheet mine={mine} smart={smart} others={list.data.saved.filter((x) => x.id !== id)} onClose={onClose} onChanged={() => (list.reload(), onChanged())} />;
}

/** The sheet open over the chat. */
export function SmartoSheets({ sheet, onSheet, onMade, onChanged }: { sheet: SmartoSheetOf; onSheet: (s: SmartoSheetOf | undefined) => void; onMade: (name: string) => void; onChanged: () => void }) {
  const close = () => onSheet(undefined);
  return createPortal(
    sheet.open === "new" ? (
      <NewSmartoSheet title={sheet.title} onClose={close} onMade={(name) => (close(), onMade(name))} />
    ) : sheet.open === "add" ? (
      <AddToSmartoSheet
        mine={sheet.owner === "mine"}
        name={sheet.name}
        title={sheet.title}
        group={sheet.group}
        onSaved={sheet.smart ? () => onSheet({ open: "edit", owner: sheet.owner, id: sheet.id }) : undefined}
        onClose={close}
        onAdded={() => (close(), onChanged())}
      />
    ) : (
      <EditSmarto mine={sheet.owner === "mine"} id={sheet.id} onClose={close} onChanged={onChanged} />
    ),
    document.body,
  );
}
