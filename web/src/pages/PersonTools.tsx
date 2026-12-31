import { useRef, useState } from "react";
import { ApiError, get, post, postOnce, type JSONSchema } from "../api";
import { SchemaForm } from "../forms/SchemaForm";
import { Icon } from "../icons";
import { KitEmpty, KitField, KitLoading, Pill, Sheet } from "../kit";
import { dayLabel, lagosTime, whenLabel } from "../lib/bookings";
import type { LinkService, LinkTimes } from "../lib/linkbook";
import {
  basketTotal,
  changeBasket,
  lineKey,
  deliveryStep,
  fewLeftWords,
  invoiceWords,
  itemsWords,
  minutesWords,
  orderLines,
  payWords,
  plainItem,
  theirErrorWords,
  shopPhotosVia,
  sizeWords,
  stateWords,
  type BasketLine,
  type DeliveryProgress,
  type DoorOrder,
  type ShopItem,
  type TheirShop,
} from "../lib/personchat";
import { bagChangedWords, keepTo } from "../lib/shopkept";
import { formatPrice } from "../lib/storefront";
import { onlyPickup, pickupChoices, pickupMissing, pickupPart } from "../lib/orderPlaces";
import { zoneLabel } from "../lib/sellercheckout";
import { AddressCard, OneWay, OrderSum, OrderTotal, PickupAt, placeRow, TickRows, WaySwitch } from "./CheckoutWays";
import { addressLine, addressProblem, chosenAddress, keepProblem, MAX_ADDRESSES, SAVED_LINE_MAX, type SavedAddress } from "../lib/youorders";
import { runReference, type PressedButton, type ToolStart } from "../lib/toolanswer";
import type { KeptTheirRun } from "../lib/theirRuns";
import { ErrorBox, useLoad } from "../ui";
import { AnswerView, useAnswer } from "./MadeToolSheet";
import { VoiceTextarea } from "../voiceType";
import { WalletPay } from "./WalletPay";
import { orderWalletPays, showWalletPay } from "../lib/walletPay";

// The tools of a person's chat with a business (docs/spec/taskiem-for-
// everyone.md §8.3): Their shop, Book, Your orders with them and Pay,
// behind the tools button, each a sheet; and Their tools, the business's
// tools for its customers (made tools T5): a form, Yes always, then the
// sheet closes and the answer, from what the business made public, goes
// into the conversation in its place, kept there on a reload (build plan
// H6, lib/theirRuns.ts). Everything goes through the customer door
// (GET/POST /v1/me/chats/{id}/…).

export type PersonTool = "shop" | "book" | "orders" | "pay";

const base = (chat: string) => `/v1/me/chats/${encodeURIComponent(chat)}`;

/** "Another address" among the saved ones (no saved address has this id). */
const ANOTHER = "another";

/** One of the business's tools for its customers (GET
 * /v1/me/chats/{id}/tools): its form, never its care, roles or steps. */
export interface CustomerTool {
  command: string;
  name: string;
  about?: string;
  icon?: string;
  inputs?: Record<string, unknown>;
  answer?: string;
}

/** The business's tools for its customers; none when it has none, or they
 * could not be read. */
export const loadTheirTools = (chat: string) =>
  get<{ tools: CustomerTool[] }>(`${base(chat)}/tools`).then(
    (r) => r.tools ?? [],
    () => [] as CustomerTool[],
  );

/** The tools button's sheet: a tile for each tool, then their tools. */
export function ToolsMenu({
  business,
  onPick,
  onClose,
  theirs = [],
  onTheirs,
}: {
  business: string;
  onPick: (t: PersonTool, from: DOMRect) => void;
  onClose: () => void;
  theirs?: CustomerTool[];
  onTheirs?: (t: CustomerTool, from: DOMRect) => void;
}) {
  const tiles: { key: PersonTool; icon: string; title: string; line: string }[] = [
    { key: "shop", icon: "store", title: "Their shop", line: `Order from ${business}` },
    { key: "book", icon: "calendar", title: "Book", line: "Choose a service and a time" },
    { key: "orders", icon: "orders", title: "Your orders", line: `Your orders with ${business}` },
    { key: "pay", icon: "money", title: "Pay", line: "What you owe them" },
  ];
  return (
    <Sheet title="Tools" onClose={onClose} testid="person-tools">
      <ul className="pc-tiles" aria-label="Tools">
        {tiles.map((t) => (
          <li key={t.key}>
            <button type="button" className="tk-row pc-tile" onClick={(e) => onPick(t.key, e.currentTarget.getBoundingClientRect())} data-testid={`person-tool-${t.key}`}>
              <span className="tk-row-tile" aria-hidden="true">
                <Icon name={t.icon} />
              </span>
              <span className="tk-row-words">
                <span className="tk-row-name">{t.title}</span>
                <span className="tk-row-sub">{t.line}</span>
              </span>
            </button>
          </li>
        ))}
      </ul>
      {theirs.length > 0 && (
        <>
          <h3 className="pc-tools-head">Their tools</h3>
          <ul className="pc-tiles" aria-label="Their tools" data-testid="their-tools">
            {theirs.map((t) => (
              <li key={t.command}>
                <button
                  type="button"
                  className="tk-row pc-tile"
                  onClick={(e) => onTheirs?.(t, e.currentTarget.getBoundingClientRect())}
                  data-testid={`their-tool-${t.command}`}
                >
                  <span className="tk-row-tile" aria-hidden="true">
                    <Icon name="bolt" />
                  </span>
                  <span className="tk-row-words">
                    <span className="tk-row-name">{t.name}</span>
                    {t.about && <span className="tk-row-sub">{t.about}</span>}
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </>
      )}
    </Sheet>
  );
}

type TheirPhase = { at: "form" } | { at: "yes"; start: ToolStart };

/** One of their tools: its form, then what will run and Yes (a customer
 * always says yes); then the sheet closes and onStarted puts the run into
 * the conversation, where its answer comes (TheirRunCard). */
export function TheirToolSheet({
  chat,
  start,
  from,
  onStarted,
  onClose,
}: {
  chat: string;
  start: { tool: CustomerTool; values?: Record<string, unknown> };
  from?: DOMRect | null;
  /** The run started, to keep in the conversation. */
  onStarted: (r: KeptTheirRun) => void;
  onClose: () => void;
}) {
  const tool = start.tool;
  return (
    <Sheet title={tool.name} sub={tool.about} from={from} onClose={onClose} testid="their-tool-sheet">
      <TheirToolRunner chat={chat} tool={tool} values={start.values} onStarted={onStarted} />
    </Sheet>
  );
}

function TheirToolRunner({
  chat,
  tool,
  values,
  onStarted,
}: {
  chat: string;
  tool: CustomerTool;
  values?: Record<string, unknown>;
  onStarted: (r: KeptTheirRun) => void;
}) {
  const [input, setInput] = useState<Record<string, unknown> | undefined>(values);
  const [phase, setPhase] = useState<TheirPhase>({ at: "form" });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();
  const schema = tool.inputs as JSONSchema | undefined;
  const fields = Object.keys(schema?.properties ?? {}).length > 0;
  const path = (what: string) => `${base(chat)}/tools/${encodeURIComponent(tool.command)}/${what}`;
  const act = async (fn: () => Promise<void>) => {
    setBusy(true);
    setError(undefined);
    try {
      await fn();
    } catch (e) {
      setError(theirErrorWords(e));
    } finally {
      setBusy(false);
    }
  };
  const next = () =>
    act(async () => {
      const s = await post<ToolStart>(path("start"), { input: input ?? {} });
      setPhase({ at: "yes", start: s });
    });
  const yes = (s: ToolStart) =>
    act(async () => {
      const r = await post<{ run_id: string }>(path("confirm"), { confirm: s.confirm, input: input ?? {} });
      onStarted({ id: r.run_id, command: tool.command, name: tool.name, at: new Date().toISOString() });
    });

  if (phase.at === "yes")
    return (
      <>
        <div className="tk-sheet-list tk-form-body">
          <p className="tk-form-now">Check what you're asking for, then say yes.</p>
          {phase.start.values.length === 0 ? (
            <p className="tk-form-now">Nothing to fill in.</p>
          ) : (
            <dl className="tk-tool-values" aria-label="What you're asking for">
              {phase.start.values.map((v) => (
                <div key={v.name}>
                  <dt>{v.label}</dt>
                  <dd>{v.value}</dd>
                </div>
              ))}
            </dl>
          )}
          {error && (
            <p className="tk-field-error" role="alert">
              {error}
            </p>
          )}
        </div>
        <div className="tk-sheet-foot tk-foot-two">
          <button type="button" className="tk-btn ghost" disabled={busy} onClick={() => setPhase({ at: "form" })}>
            Back
          </button>
          <button type="button" className="tk-cta" disabled={busy} onClick={() => void yes(phase.start)}>
            Yes, go ahead
          </button>
        </div>
      </>
    );

  return (
    <>
      <div className="tk-sheet-list tk-form-body">
        {fields ? (
          <SchemaForm schema={schema} value={input} expressions={false} onChange={setInput} />
        ) : (
          <p className="tk-form-now">Nothing to fill in. Next shows what will happen, and you say yes.</p>
        )}
        {error && (
          <p className="tk-field-error" role="alert">
            {error}
          </p>
        )}
      </div>
      <div className="tk-sheet-foot">
        <button type="button" className="tk-cta" disabled={busy} onClick={() => void next()}>
          Next
        </button>
      </div>
    </>
  );
}

/** A run of one of their tools in the conversation (build plan H6): its
 * answer, from what the business made public, read until the run ends and
 * read again when the page is opened again; a button on it opens another
 * of their tools, filled in. */
export function TheirRunCard({ chat, run, onOpen }: { chat: string; run: KeptTheirRun; onOpen: (command: string, values: Record<string, unknown>) => void }) {
  const { answer, error } = useAnswer(run.id, (r) => `${base(chat)}/runs/${encodeURIComponent(r)}/answer`);
  const press = (token: string) => post<PressedButton>(`${base(chat)}/tools/buttons/${encodeURIComponent(token)}`);
  return (
    <div className="pc-their-run" data-testid="their-run" data-run={run.id}>
      <p className="pc-their-run-head">
        <Icon name="bolt" />
        <span>{run.name}</span>
      </p>
      {answer ? (
        <AnswerView answer={answer} run={run.id} name={run.name} customer={{ press }} onOpenTool={(command, v) => onOpen(command, v ?? {})} />
      ) : error ? (
        <p className="tk-field-error" role="alert">
          {theirErrorWords(error)}
        </p>
      ) : (
        <div className="tk-answer-note" role="status" data-testid="tool-answer" data-status="running">
          <p>Working on it…</p>
        </div>
      )}
      <p className="hint">Your reference is {runReference(run.id)}.</p>
    </div>
  );
}

/** Their shop: items in sizes and colours, few left where they say, a
 * basket, pickup or delivery, and the order placed once. */
export function ShopSheet({
  chat,
  business,
  businessId,
  from,
  startItem,
  basket,
  onShare,
  onClose,
  onPlaced,
}: {
  chat: string;
  business: string;
  /** The business's id (the chat's): an order paid at ordering can then be
   * paid from the person's wallet, where its pay link says so. */
  businessId?: string;
  from?: DOMRect | null;
  /** A product card's item, put in the basket. */
  startItem?: string;
  /** The bag filled in the shop (Shop.tsx): the sheet opens at its checkout. */
  basket?: BasketLine[];
  /** Share a product with someone (people chats, §10.1). */
  onShare?: (it: { id: string; name: string }) => void;
  onClose: () => void;
  onPlaced: (o: DoorOrder) => void;
}) {
  const shop = useLoad(() => get<TheirShop>(`${base(chat)}/shop`).then((s) => shopPhotosVia(s, base(chat))), [chat]);
  const [lines, setLines] = useState<BasketLine[]>(() => basket ?? []);
  const [sizeOf, setSizeOf] = useState<Record<string, string>>({});
  const [step, setStep] = useState<"items" | "check" | "done">(basket ? "check" : "items");
  const [fulfilment, setFulfilment] = useState<"pickup" | "delivery" | "">("");
  const [zone, setZone] = useState("");
  const [address, setAddress] = useState("");
  const [landmark, setLandmark] = useState("");
  // The pickup point chosen, when the business has two or more.
  const [pickupAt, setPickupAt] = useState("");
  // The person's saved addresses (§13): one is picked, or one is typed
  // and, when they ask, saved. Without them (or when they cannot be read)
  // the address is typed as before.
  const saved = useLoad(() => get<{ addresses: SavedAddress[] }>("/v1/me/addresses").catch(() => ({ addresses: [] as SavedAddress[] })), []);
  const addresses = saved.data?.addresses ?? [];
  const [picked, setPicked] = useState<string>();
  // An address typed: it stays chosen over a default that loads after.
  const [typed, setTyped] = useState(false);
  // Change on the saved address: the saved ones (and another) as rows.
  const [choosing, setChoosing] = useState(false);
  const [keep, setKeep] = useState(false);
  const [keepAs, setKeepAs] = useState("Home");
  const keptID = useRef("");
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [placed, setPlaced] = useState<DoorOrder>();
  const [shut, setShut] = useState(false);
  // One order per basket as checked: a retry after a dropped connection
  // is the same order (Idempotency-Key).
  const key = useRef("");
  const s = shop.data;
  const started = useRef(false);
  if (s && startItem && !started.current) {
    started.current = true;
    const it = s.items.find((x) => x.id === startItem);
    if (it && it.available && plainItem(it) && it.price_kobo !== undefined)
      setLines([{ item_id: it.id, name: it.name, price_kobo: it.price_kobo, quantity: 1 }]);
  }
  // A bag brought from the shop, against the shop read now: each line at
  // its price now, and what changed said before the order goes (docs/spec/
  // storefronts.md, "Prices at once").
  const [bagSaid, setBagSaid] = useState("");
  const repriced = useRef(false);
  if (s && basket && !repriced.current) {
    repriced.current = true;
    const k = keepTo(lines, s);
    if (JSON.stringify(k.lines) !== JSON.stringify(lines)) setLines(k.lines);
    setBagSaid(bagChangedWords(k));
  }
  const qty = (id: string) => lines.find((l) => l.item_id === id)?.quantity ?? 0;
  const fee = fulfilment === "delivery" ? (s?.zones.find((z) => z.name === zone)?.fee_kobo ?? 0) : 0;
  const total = basketTotal(lines, fee);
  const ways = s ? [...(s.pickup ? (["pickup"] as const) : []), ...(s.delivery ? (["delivery"] as const) : [])] : [];
  const how = fulfilment || (ways.length === 1 ? ways[0] : "");
  // The saved address chosen: the one picked, else the default; once an
  // address is typed it stays chosen, even when the saved ones load late.
  const chosenID = chosenAddress(picked, addresses, typed);
  const chosen = addresses.find((a) => a.id === chosenID);
  const hasAddress = !!chosen || address.trim().length > 0;
  // "Save this address": offered under the most a person keeps, and the
  // typed address short enough to be kept.
  const canKeep = !!saved.data && addresses.length < MAX_ADDRESSES;
  const keeping = keep && canKeep;
  const keepSaid = keeping ? keepProblem(address, addresses.length) : null;
  const pickups = pickupChoices(s?.pickup_places);
  const only = onlyPickup(s?.pickup_places);
  const ready =
    lines.length > 0 &&
    !keepSaid &&
    !pickupMissing(how, pickups, pickupAt) &&
    (ways.length === 0 || (!!how && (how !== "delivery" || ((s?.zones.length ?? 0) === 0 || !!zone) && hasAddress)));
  // What still stops Place order, said in the foot as the drawing does.
  const stops =
    lines.length === 0 || ways.length === 0
      ? ""
      : !how
        ? "Choose pickup or delivery."
        : pickupMissing(how, pickups, pickupAt)
          ? "Choose where you pick it up."
          : how === "delivery" && !hasAddress
            ? "Add your delivery address."
            : how === "delivery" && (s?.zones.length ?? 0) > 0 && !zone
              ? "Choose a delivery area."
              : "";

  const place = async () => {
    if (!ready || busy) return;
    setBusy(true);
    setError(undefined);
    key.current ||= `order-${crypto.randomUUID()}`;
    try {
      const delivering = how === "delivery";
      let addressID = delivering && chosen ? chosen.id : "";
      // "Save this address": saved once, then the order is placed with it.
      if (delivering && !chosen && keeping) {
        if (!keptID.current) {
          try {
            const made = await post<SavedAddress>("/v1/me/addresses", { label: keepAs.trim() || "Home", line: address.trim(), area: zone, landmark: landmark.trim() });
            keptID.current = made.id;
          } catch (e) {
            const said = addressProblem(e);
            throw said ? new ApiError(400, `Your address was not saved. ${said}`) : e;
          }
        }
        addressID = keptID.current;
      }
      const out = await postOnce<{ order: DoorOrder }>(`${base(chat)}/orders`, key.current, {
        // The price shown with each line, where there was one.
        lines: orderLines(lines),
        fulfilment: how,
        zone: delivering ? zone : "",
        address: delivering && !addressID ? address.trim() : "",
        ...(addressID ? { address_id: addressID } : {}),
        ...(delivering && !addressID && landmark.trim() ? { landmark: landmark.trim() } : {}),
        note: note.trim(),
        ...pickupPart(how, pickups, pickupAt),
      });
      setPlaced(out.order);
      setStep("done");
      onPlaced(out.order);
    } catch (e) {
      setError(e);
    } finally {
      setBusy(false);
    }
  };

  const footer =
    step === "items" && lines.length > 0 ? (
      <button type="button" className="tk-cta" onClick={() => setStep("check")} data-testid="shop-check">
        Check order · {itemsWords(lines)} · {formatPrice(total)}
      </button>
    ) : step === "check" ? (
      <div className="tk-review-foot">
        <OrderSum items={basketTotal(lines)} fee={fee} zone={zone} testid="shop-sum" />
        <OrderTotal total={formatPrice(total)} testid="shop-total" />
        {stops && <p className="tk-review-stops">{stops}</p>}
        <button type="button" className="tk-cta" disabled={!ready || busy} onClick={() => void place()} data-testid="shop-place">
          {busy ? "Sending…" : `Place order · ${formatPrice(total)}`}
        </button>
      </div>
    ) : undefined;

  return (
    <Sheet
      title={step === "check" ? "Check your order" : step === "done" ? "Order sent" : `${business}'s shop`}
      from={from}
      onClose={onClose}
      onBack={step === "check" && !basket ? () => ((key.current = ""), setStep("items")) : undefined}
      footer={footer}
      shut={shut}
      testid="shop-sheet"
    >
      {!s && !shop.error && <KitLoading label="Loading their shop…" />}
      <ErrorBox error={shop.error} />
      {s && step === "items" && (
        <>
          {s.closed && (
            <p className="notice" role="status">
              {s.closed}
            </p>
          )}
          {s.items.length === 0 ? (
            <KitEmpty icon="store" title="Nothing in their shop yet">
              Ask them here in the chat.
            </KitEmpty>
          ) : (
            <ul className="pc-items" aria-label={`${business}'s items`}>
              {s.items.map((it) => (
                <ShopRow
                  key={it.id}
                  it={it}
                  open={s.open}
                  qty={qty}
                  size={sizeOf[it.id] ?? ""}
                  setSize={(v) => setSizeOf((m) => ({ ...m, [it.id]: v }))}
                  onShare={onShare}
                  change={(line, by) => {
                    key.current = "";
                    setLines((cur) => changeBasket(cur, line, by));
                  }}
                />
              ))}
            </ul>
          )}
        </>
      )}
      {s && step === "check" && (
        <div className="pc-check tk-sheet-list tk-form-body">
          {bagSaid && (
            <p className="notice" role="status" data-testid="shop-bag-changed">
              {bagSaid}
            </p>
          )}
          <ul className="tk-lines" aria-label="Your order">
            {lines.map((l) => (
              <li key={lineKey(l)}>
                <span>
                  {l.quantity} × {l.name}
                </span>
                <b>{formatPrice(l.price_kobo * l.quantity)}</b>
              </li>
            ))}
          </ul>
          {ways.length > 0 && (
            <div className="tk-ways" data-testid="shop-ways">
              {ways.length > 1 ? (
                <WaySwitch ways={ways} way={how} onWay={(w) => (setFulfilment(w), (key.current = ""))} name="fulfilment" testid="shop-way" />
              ) : (
                ways[0] &&
                !(ways[0] === "pickup" && only) && <OneWay way={ways[0]}>{ways[0] === "pickup" ? `You pick it up from ${business}.` : `${business} delivers it to you.`}</OneWay>
              )}
              {how === "pickup" && only && <PickupAt place={only} business={business} testid="shop-pickup-at" />}
              {how === "pickup" && pickups.length > 0 && (
                <TickRows
                  legend="Pick up from"
                  rows={pickups.map(placeRow)}
                  chosen={pickupAt}
                  onPick={(id) => (setPickupAt(id), (key.current = ""))}
                  name="pickup-place"
                  testid="shop-pickup-places"
                />
              )}
              {how === "delivery" && (
                <div className="tk-way-group">
                  {choosing && addresses.length > 0 ? (
                    <TickRows
                      legend="Deliver to"
                      rows={[
                        ...addresses.map((a) => ({ id: a.id, name: a.label, line: addressLine(a), icon: "place" })),
                        { id: ANOTHER, name: "Another address", line: "Type where it goes", icon: "plus" },
                      ]}
                      chosen={chosen ? chosen.id : ANOTHER}
                      onPick={(id) => (setPicked(id === ANOTHER ? "" : id), setChoosing(false), (key.current = ""))}
                      name="saved-address"
                      testid="shop-saved-addresses"
                    />
                  ) : (
                    <>
                      <h3 className="tk-way-label" id="shop-deliver-to">
                        Deliver to
                      </h3>
                      {chosen ? (
                        <AddressCard
                          labelledBy="shop-deliver-to"
                          title={addressLine(chosen) || chosen.label}
                          sub={[chosen.label, chosen.landmark.trim() && `Near ${chosen.landmark.trim()}`].filter(Boolean).join(" · ")}
                          onChange={() => setChoosing(true)}
                          testid="shop-address"
                        />
                      ) : (
                        <div className="tk-addr-form" data-testid="shop-address-form">
                          <KitField label="Address" hint="Street and area.">
                            <VoiceTextarea
                              rows={2}
                              autoComplete="street-address"
                              maxLength={keeping ? SAVED_LINE_MAX : 300}
                              value={address}
                              onChange={(e) => (setAddress(e.target.value), setTyped(true), (key.current = ""), (keptID.current = ""))}
                              required
                            />
                          </KitField>
                          <KitField label="Landmark" hint="Optional. Something a rider can find.">
                            <input type="text" maxLength={200} value={landmark} onChange={(e) => (setLandmark(e.target.value), (key.current = ""), (keptID.current = ""))} />
                          </KitField>
                          {canKeep && (
                            <label className="switch-line">
                              <input type="checkbox" checked={keep} onChange={(e) => (setKeep(e.target.checked), (key.current = ""))} data-testid="shop-keep-address" /> <span>Save this address</span>
                            </label>
                          )}
                          {keeping && (
                            <KitField label="Name it" hint="Such as Home or Work.">
                              {/* A new name after it was saved keeps the one saved: a retry does not save it twice. */}
                              <input type="text" maxLength={40} value={keepAs} onChange={(e) => setKeepAs(e.target.value)} />
                            </KitField>
                          )}
                          {keepSaid && (
                            <p className="error" role="alert" data-testid="shop-keep-problem">
                              {keepSaid}
                            </p>
                          )}
                          {addresses.length > 0 && (
                            <button type="button" className="tk-link" onClick={() => setChoosing(true)}>
                              Use a saved address
                            </button>
                          )}
                        </div>
                      )}
                    </>
                  )}
                  {s.zones.length > 0 && (
                    <KitField label="Delivery area">
                      {/* The zone is the saved address's area: another zone, another address to save. */}
                      <select value={zone} onChange={(e) => (setZone(e.target.value), (key.current = ""), (keptID.current = ""))} required>
                        <option value="">Choose your area</option>
                        {s.zones.map((z) => (
                          <option key={z.name} value={z.name}>
                            {zoneLabel(z)}
                          </option>
                        ))}
                      </select>
                    </KitField>
                  )}
                </div>
              )}
            </div>
          )}
          <KitField label="A note for them" hint="Optional">
            <VoiceTextarea rows={2} maxLength={500} value={note} onChange={(e) => (setNote(e.target.value), (key.current = ""))} />
          </KitField>
          <p className="hint">{payWords(s.payment, business)}</p>
          <p className="hint">{business} sees your name and phone number with your order.</p>
          <ErrorBox error={error} />
        </div>
      )}
      {step === "done" && placed && (
        <div className="pc-done tk-form-body" data-testid="shop-done">
          <Done words="Order sent" />
          <p>
            Your order {placed.reference} is with {business}. It is in this chat, and they will answer here.
          </p>
          {(placed.price_notes?.length ?? 0) > 0 && (
            <p className="notice" role="status" data-testid="shop-price-notes">
              {placed.price_notes?.join(". ")}.
            </p>
          )}
          {s?.payment === "at_order" && <PayButton chat={chat} order={{ ...placed, due_kobo: placed.total_kobo }} businessId={businessId} />}
          <button type="button" className="tk-btn soft" onClick={() => setShut(true)}>
            Back to the chat
          </button>
        </div>
      )}
    </Sheet>
  );
}

export function ShopRow({
  it,
  open,
  qty,
  size,
  setSize,
  change,
  onShare,
}: {
  it: ShopItem;
  onShare?: (it: { id: string; name: string }) => void;
  open: boolean;
  qty: (id: string) => number;
  size: string;
  setSize: (v: string) => void;
  change: (line: Omit<BasketLine, "quantity">, by: number) => void;
}) {
  const few = fewLeftWords(it.few_left);
  const sizes = it.sizes ?? [];
  const chosen = sizes.find((x) => x.id === size);
  const price = chosen?.price_kobo ?? it.price_kobo;
  const lineID = plainItem(it) ? it.id : chosen?.id;
  const n = lineID ? qty(lineID) : 0;
  // Its choices are picked on its page in their shop, never in a list.
  const choices = (it.options ?? []).length > 0;
  const can = open && it.available && price !== undefined && !choices && (plainItem(it) || (!!chosen && chosen.available));
  const name = chosen ? `${it.name} (${sizeWords(chosen.variant)})` : it.name;
  return (
    <li className="pc-item" data-testid="shop-item">
      {it.photo ? <img className="pc-item-photo" src={it.photo} alt="" loading="lazy" /> : <span className="tk-row-tile" aria-hidden="true">{it.name.slice(0, 1).toUpperCase()}</span>}
      <span className="tk-row-words">
        <span className="tk-row-name">{it.name}</span>
        <span className="tk-row-sub">
          {price !== undefined ? formatPrice(price) : "Price on asking"}
          {!it.available && " · Sold out"}
        </span>
        {few && <span className="tk-row-warn">{few}</span>}
        {choices && it.available && <span className="tk-row-sub">Its choices are picked in their shop</span>}
        {chosen && fewLeftWords(chosen.few_left) && <span className="tk-row-warn">{fewLeftWords(chosen.few_left)}</span>}
        {onShare && (
          <button type="button" className="link pc-item-share" onClick={() => onShare({ id: it.id, name: it.name })} data-testid="shop-item-share">
            Share with someone<span className="sr-only"> {it.name}</span>
          </button>
        )}
        {sizes.length > 0 && !choices && (
          <select className="pc-size" aria-label={`Size and colour of ${it.name}`} value={size} onChange={(e) => setSize(e.target.value)}>
            <option value="">Choose size and colour</option>
            {sizes.map((z) => (
              <option key={z.id} value={z.id} disabled={!z.available}>
                {sizeWords(z.variant)}
                {z.price_kobo !== undefined && z.price_kobo !== it.price_kobo ? ` · ${formatPrice(z.price_kobo)}` : ""}
                {z.available ? "" : " · sold out"}
              </option>
            ))}
          </select>
        )}
      </span>
      {can && lineID && price !== undefined && (
        <span className="tk-stepper" role="group" aria-label={`How many ${name}`}>
          <button type="button" aria-label={`One fewer ${name}`} disabled={n === 0} onClick={() => change({ item_id: lineID, name, price_kobo: price }, -1)}>
            −
          </button>
          <span className="tk-stepper-n" aria-live="polite">
            {n}
          </span>
          <button type="button" aria-label={`One more ${name}`} onClick={() => change({ item_id: lineID, name, price_kobo: price }, 1)}>
            +
          </button>
        </span>
      )}
    </li>
  );
}

/** Book: their services, a day and a free time, then the booking. */
export function BookSheet({
  chat,
  business,
  from,
  startService,
  onClose,
  onBooked,
}: {
  chat: string;
  business: string;
  from?: DOMRect | null;
  startService?: string;
  onClose: () => void;
  onBooked: () => void;
}) {
  const list = useLoad(() => get<{ services: LinkService[]; open: boolean; closed?: string }>(`${base(chat)}/services`), [chat]);
  const [service, setService] = useState<LinkService>();
  const [day, setDay] = useState<string>();
  const [start, setStart] = useState<string>();
  const [note, setNote] = useState("");
  const [step, setStep] = useState<"service" | "time" | "confirm" | "done">("service");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [taken, setTaken] = useState(false);
  const [shut, setShut] = useState(false);
  const keys = useRef<Record<string, string>>({});
  const started = useRef(false);
  if (list.data && startService && !started.current) {
    started.current = true;
    const s = list.data.services.find((x) => x.id === startService);
    if (s && list.data.open) {
      setService(s);
      setStep("time");
    }
  }
  const times = useLoad(
    () =>
      service ? get<LinkTimes>(`${base(chat)}/services/${encodeURIComponent(service.id)}/times${day ? `?day=${day}` : ""}`) : Promise.resolve(undefined),
    [chat, service?.id, day],
  );
  const book = async () => {
    if (!service || !start) return;
    setBusy(true);
    setError(undefined);
    setTaken(false);
    const what = `${service.id} ${start}`;
    keys.current[what] ??= `book-${crypto.randomUUID()}`;
    try {
      await postOnce(`${base(chat)}/bookings`, keys.current[what], { service_id: service.id, start, note: note.trim() });
      setStep("done");
      onBooked();
    } catch (e) {
      if (e instanceof ApiError && e.body.code === "slot_taken") {
        setTaken(true);
        setStart(undefined);
        setStep("time");
        times.reload();
      } else setError(e);
    } finally {
      setBusy(false);
    }
  };
  const shownDay = times.data?.day ?? day;
  return (
    <Sheet
      title={step === "confirm" ? "Check your booking" : step === "done" ? "Booked" : step === "time" && service ? service.name : `Book with ${business}`}
      from={from}
      onClose={onClose}
      onBack={step === "confirm" ? () => setStep("time") : step === "time" && !startService ? () => setStep("service") : undefined}
      shut={shut}
      testid="book-sheet"
      footer={
        step === "time" && start ? (
          <button type="button" className="tk-cta" onClick={() => setStep("confirm")}>
            Continue
          </button>
        ) : step === "confirm" ? (
          <button type="button" className="tk-cta" disabled={busy} onClick={() => void book()} data-testid="book-confirm">
            {busy ? "Booking…" : "Book"}
          </button>
        ) : undefined
      }
    >
      {!list.data && !list.error && <KitLoading label="Loading their services…" />}
      <ErrorBox error={list.error} />
      {list.data && step === "service" && (
        <>
          {!list.data.open && (
            <p className="notice" role="status">
              {list.data.closed ?? `${business} does not take bookings in the app right now.`}
            </p>
          )}
          {list.data.services.length === 0 ? (
            <KitEmpty icon="calendar" title="No services to book">
              Ask them here in the chat.
            </KitEmpty>
          ) : (
            <ul className="pc-tiles" aria-label="Services">
              {list.data.services.map((s) => (
                <li key={s.id}>
                  <button type="button" className="tk-row pc-tile" disabled={!list.data?.open} onClick={() => (setService(s), setDay(undefined), setStart(undefined), setStep("time"))}>
                    <span className="tk-row-tile" aria-hidden="true">
                      <Icon name="calendar" />
                    </span>
                    <span className="tk-row-words">
                      <span className="tk-row-name">{s.name}</span>
                      <span className="tk-row-sub">{[minutesWords(s.minutes), s.price_kobo !== undefined ? formatPrice(s.price_kobo) : ""].filter(Boolean).join(" · ")}</span>
                    </span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </>
      )}
      {step === "time" && service && (
        <>
          {taken && (
            <p className="warning" role="alert">
              That time was just taken. Please choose another.
            </p>
          )}
          {!times.data && !times.error && <KitLoading rows={2} label="Loading free times…" />}
          <ErrorBox error={times.error} />
          {times.data && times.data.days.length === 0 && (
            <KitEmpty icon="calendar" title="No free times soon">
              Ask them here in the chat for another time.
            </KitEmpty>
          )}
          {times.data && times.data.days.length > 0 && (
            <>
              <div className="tk-chips pc-days" role="group" aria-label="Days">
                {times.data.days.map((d) => (
                  <button key={d} type="button" aria-pressed={d === shownDay} onClick={() => (setDay(d), setStart(undefined))}>
                    {dayLabel(d)}
                  </button>
                ))}
              </div>
              <div className="tk-chips pc-times" role="group" aria-label="Free times">
                {times.data.times.map((t) => (
                  <button key={t} type="button" aria-pressed={t === start} onClick={() => setStart(t)}>
                    {lagosTime(t)}
                  </button>
                ))}
              </div>
              <p className="hint">Times are Lagos time.</p>
            </>
          )}
        </>
      )}
      {step === "confirm" && service && start && (
        <div className="pc-check">
          <p>
            <strong>{service.name}</strong>
            <br />
            {whenLabel(start)} (Lagos time)
            {service.price_kobo !== undefined && (
              <>
                <br />
                {formatPrice(service.price_kobo)}
              </>
            )}
          </p>
          {service.pays && (
            <p className="hint" data-testid="book-pays">
              {service.pays}
            </p>
          )}
          <KitField label="A note for them" hint="Optional">
            <VoiceTextarea rows={2} maxLength={500} value={note} onChange={(e) => setNote(e.target.value)} />
          </KitField>
          <p className="hint">{business} sees your name and phone number with your booking.</p>
          <ErrorBox error={error} />
        </div>
      )}
      {step === "done" && (
        <div className="pc-done" data-testid="book-done">
          <Done words="Booked" />
          <p>Your booking is in this chat. {business} will answer here.</p>
          <button type="button" className="tk-btn soft" onClick={() => setShut(true)}>
            Back to the chat
          </button>
        </div>
      )}
    </Sheet>
  );
}

/** Pay one order: its pay link asked for, then opened by the person; and,
 * where the person's wallet can pay it (the order's or the link's
 * pay_from_wallet) and the business is known, Pay from my wallet beside
 * it, in place (it is often inside a sheet already). */
export function PayButton({
  chat,
  order,
  businessId,
  inline = true,
  onPaid,
}: {
  chat: string;
  order: Pick<DoorOrder, "reference" | "due_kobo" | "pay_from_wallet">;
  /** The business the order is with: paid from the wallet by it. */
  businessId?: string;
  inline?: boolean;
  /** Paid from the wallet: the orders are read again. */
  onPaid?: () => void;
}) {
  const [url, setUrl] = useState<string>();
  const [wallet, setWallet] = useState<boolean>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const pays = orderWalletPays(businessId, order.reference);
  const fromWallet =
    pays && showWalletPay({ pay_from_wallet: wallet ?? order.pay_from_wallet }) ? (
      <WalletPay
        pays={pays}
        amountKobo={order.due_kobo}
        what={order.reference}
        inline={inline}
        onPaid={onPaid}
        onChanged={onPaid}
      />
    ) : null;
  if (url)
    return (
      <>
        <a className="tk-btn primary" href={url} target="_blank" rel="noopener noreferrer" data-testid="pay-open">
          Open the pay page<span className="sr-only"> for {order.reference}</span>
        </a>
        {fromWallet}
      </>
    );
  return (
    <>
      <button
        type="button"
        className="tk-btn primary"
        disabled={busy}
        data-testid="pay-button"
        onClick={() => {
          setBusy(true);
          setError(undefined);
          get<{ url: string; pay_from_wallet?: boolean }>(`${base(chat)}/orders/${encodeURIComponent(order.reference)}/pay`)
            .then((r) => {
              setUrl(r.url);
              if (typeof r.pay_from_wallet === "boolean") setWallet(r.pay_from_wallet);
            }, setError)
            .finally(() => setBusy(false));
        }}
      >
        {busy ? "One moment…" : `Pay ${order.due_kobo > 0 ? formatPrice(order.due_kobo) : ""}`.trim()}
        <span className="sr-only"> for {order.reference}</span>
      </button>
      {fromWallet}
      <ErrorBox error={error} />
    </>
  );
}

/** Your orders with them, and those with something to pay (Pay). */
export function OrdersSheet({ chat, business, businessId, from, only, onClose }: { chat: string; business: string; /** The business's id: Pay from my wallet pays by it. */ businessId?: string; from?: DOMRect | null; only?: "pay"; onClose: () => void }) {
  const list = useLoad(() => get<{ orders: DoorOrder[] }>(`${base(chat)}/orders`), [chat]);
  const orders = (list.data?.orders ?? []).filter((o) => !only || o.pay);
  return (
    <Sheet title={only ? `Pay ${business}` : `Your orders with ${business}`} from={from} onClose={onClose} testid="orders-sheet">
      {!list.data && !list.error && <KitLoading label="Loading your orders…" />}
      <ErrorBox error={list.error} />
      {list.data && orders.length === 0 && (
        <KitEmpty icon={only ? "money" : "orders"} title={only ? "Nothing to pay" : "No orders yet"}>
          {only ? `You owe ${business} nothing in the app.` : `Orders and bookings you make with ${business} here show in this list.`}
        </KitEmpty>
      )}
      {orders.length > 0 && (
        <ul className="pc-orders" aria-label="Your orders">
          {orders.map((o) => {
            const st = stateWords(o.status);
            return (
              <li key={o.reference} className="pc-order" data-testid="person-order">
                <span className="pc-order-top">
                  <span className="tk-row-words">
                    <span className="tk-row-name">{o.kind === "booking" ? (o.service_name ?? "Booking") : o.summary || "Order"}</span>
                    <span className="tk-row-sub">
                      {o.reference} · {formatPrice(o.total_kobo)}
                      {o.starts_at ? ` · ${whenLabel(o.starts_at)}` : ""}
                    </span>
                  </span>
                  {st.label && <Pill tone={st.tone}>{st.label}</Pill>}
                </span>
                {o.delivery && <DeliveryLine d={o.delivery} />}
                {o.pay && <PayButton chat={chat} order={o} businessId={businessId} onPaid={list.reload} />}
                {o.invoice ? (
                  <span className="tk-row-sub">
                    Invoiced as {o.invoice.number} · {invoiceWords(o.invoice.status).label}{o.invoice.status !== "paid" && ". Pay it from its card in this chat."}
                  </span>
                ) : (
                  !o.pay && o.pay_how && <span className="tk-row-sub">{o.pay_how}</span>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </Sheet>
  );
}

/** Where the rider is with an order: the line and four steps. */
function DeliveryLine({ d }: { d: DeliveryProgress }) {
  const step = deliveryStep(d);
  return (
    <span className="pc-order-delivery" data-testid="order-delivery">
      <span className="tk-row-sub">{d.line}</span>
      <span className="app-card-steps" role="img" aria-label={`${d.line}: step ${step} of 4`}>
        {[1, 2, 3, 4].map((n) => (
          <span key={n} className={n <= step ? "done" : undefined} />
        ))}
      </span>
    </span>
  );
}

/** A sheet's work done, said with a tick (the sheet stays, with what next). */
function Done({ words }: { words: string }) {
  return (
    <p className="pc-done-title" role="status">
      <span className="pc-done-tick" aria-hidden="true">
        <Icon name="tick" />
      </span>
      {words}
    </p>
  );
}
