import { atClock, duePast } from "../lib/due";
import { useMemo, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { ApiError, get, post, postOnce, put } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { KitEmpty, KitField, KitLoading, Pill, SavedTick, Sheet, useSheetStep } from "../kit";
import {
  billHero,
  billState,
  billStatus,
  canPay,
  payByWords,
  sentLine,
  type Bill,
  type BillPaySettings,
} from "../lib/bills";
import {
  bagOf,
  notNowLine,
  orderLine,
  STOREFRONT_PRICES,
  purchaseState,
  quoteText,
  reorderQty,
  sizesTaken,
  soldInSizes,
  stepQty,
  type OrderItem,
} from "../lib/buyer";
import { label } from "../lib/variants";
import { categoryChips, categoryTag } from "../lib/tools";
import { breakWords, dealKobo, offWords } from "../lib/deals";
import { answersDelivery } from "../lib/purchases";
import { buyerSteps } from "../lib/tradeorders";
import type { ItemLink, PriceItem, SupplierPrices } from "../lib/pricelists";
import { ownLinked } from "../lib/pricelists";
import type { Purchase } from "../lib/purchases";
import type { StockView } from "../lib/stock";
import type { Supplier } from "../lib/purchases";
import { NOT_TAKING } from "../lib/meet";
import { formatPrice } from "../lib/storefront";
import { nairaKobo } from "../lib/toolforms";
import { ErrorBox, fmtTime, Items, Row, useAction, useLoad } from "../ui";
import { initialsOf } from "./ChatAvatar";
import { useConfirm } from "./ConfirmSheet";
import { useBillPay } from "./PayByTransfer";
import { sayPayNow, useBillWallet, useLiveBill } from "./BillPayNow";
import { afterPayNow, pendingLine, underWay } from "../lib/billPayNow";
import { WAY_WORDS } from "../lib/paybytransfer";
import { fromMemory } from "../lib/treat";
import {
  LineTreatMark,
  OrderLinesTreat,
  orderBodies,
  orderLineKeys,
  TrackAskBox,
  TreatQuestion,
  useBillMarks,
  useLabels,
  useSheetTreat,
  type Choices,
} from "./TreatLine";
import { VoiceTextarea } from "../voiceType";
import {
  checkoutBody,
  checkoutMissing,
  checkoutTotal,
  deliveryFee,
  firstChoice,
  offersWay,
  type CheckoutChoice,
  type SellerCheckout,
} from "../lib/sellercheckout";
import { askCancelPaid, billGone, paidHowWords, payByLine, refundLine, refundOf, orderToBePaid, payBody, type PayHow } from "../lib/orderpay";
import { ConfirmPays, OrderPaySheet, PayHowPick, confirmedOrder, confirmedWords, paysOnConfirm, type OrderToPay } from "./OrderPay";
import { CheckoutWays, OrderSum } from "./CheckoutWays";

// The buyer's tools in a conversation with a supplier (docs/spec/chat-tools.md
// §5, phase 3): an order from their price list (the Buyer design), the
// orders sent them, and their bills, each through the same API as its page.

const key = () => `chat-${crypto.randomUUID()}`;

/** Where the Order sheet starts: an item in the bag, or a past order's lines. */
export interface OrderStart {
  itemId?: string;
  qty?: Record<string, number>;
  /** Reorder: the last order's lines, as the price list has them now. */
  last?: Purchase;
  /** A category picked in "@": the list opens showing it. */
  category?: string;
  /** Make an offer, from its tile: the review asks our price. */
  offer?: boolean;
  /** Straight to the review with [qty] (the shop's bag checked out,
   * BusinessShop.tsx): back closes the sheet, to the bag. */
  review?: boolean;
}

/** An order from a supplier's price list: pick, review, place (or ask them
 * to quote). Placing drafts the order at their prices and sends it. */
/** The items of their list a chip and a search show: by name first, then
 * those whose category or description holds the words. */
export function orderShown(
  items: PriceItem[],
  chip: string | undefined,
  search: string,
): PriceItem[] {
  const q = search.trim().toLowerCase();
  const picked = items.filter(
    (it) => !chip || (it.category && categoryTag(it.category) === chip),
  );
  if (q === "") return picked;
  return [
    ...picked.filter((it) => it.name.toLowerCase().includes(q)),
    ...picked.filter(
      (it) =>
        !it.name.toLowerCase().includes(q) &&
        [it.category ?? "", it.description ?? ""].some((t) =>
          t.toLowerCase().includes(q),
        ),
    ),
  ];
}

/** Their list under its categories' headings, in the order the list has
 * them, "Other" last; one section with no heading when it has none. */
export function orderSections(
  items: PriceItem[],
): { label: string; items: PriceItem[] }[] {
  if (!items.some((it) => it.category))
    return items.length ? [{ label: "", items }] : [];
  const by = new Map<string, { label: string; items: PriceItem[] }>();
  const other: PriceItem[] = [];
  for (const it of items) {
    const c = it.category?.trim();
    if (!c) {
      other.push(it);
      continue;
    }
    const k = c.toLowerCase();
    const sec = by.get(k) ?? { label: c, items: [] };
    sec.items.push(it);
    by.set(k, sec);
  }
  const out = [...by.values()];
  if (other.length) out.push({ label: "Other", items: other });
  return out;
}

export function OrderSheet({
  link,
  business,
  start,
  from,
  browse: looks = false,
  opensChat = false,
  onClose,
  onPlaced,
  onQty,
}: {
  link: string;
  business: string;
  start?: OrderStart;
  from?: DOMRect | null;
  /** Someone who may not order looks around their shop: no bag, no
   * steppers (docs/spec/business-chat-tools.md §3). */
  browse?: boolean;
  /** There is no chat with them yet: the order opens it. */
  opensChat?: boolean;
  onClose: () => void;
  onPlaced?: (words: string) => void;
  /** The bag changed (opened from the shop, whose bag it is too). */
  onQty?: (qty: Record<string, number>) => void;
}) {
  const { can } = useAuth();
  const prices = useLoad(
    () =>
      get<{
        suppliers: SupplierPrices[];
        connected?: boolean;
        closed?: boolean;
      }>(`/v1/supplier-prices?link=${encodeURIComponent(link)}`),
    [link],
  );
  // Not connected with them: the shop's prices, paid once accepted, with no
  // offer and no quote (business-links.md §16.12); a shop that takes no
  // orders of ours now is only looked at.
  const connected = prices.data?.connected !== false;
  const closed = prices.data?.closed === true;
  const browse = looks || closed;
  const links = useLoad(
    () =>
      get<{ item_links: ItemLink[] }>(
        `/v1/item-links/${encodeURIComponent(link)}`,
      ).catch(() => ({ item_links: [] })),
    [link],
  );
  // An order goes to one of our suppliers: the one this business is.
  const suppliers = useLoad(
    () =>
      get<{ suppliers: Supplier[] }>("/v1/stock/suppliers").then(
        (r) => r.suppliers,
      ),
    [],
  );
  // Our last order with them, for "Same as last time".
  const last = useLoad(
    () =>
      get<{ purchases: Purchase[] }>("/v1/stock/purchases").then(
        (r) =>
          r.purchases
            .filter(
              (p) =>
                p.link_id === link &&
                p.status !== "cancelled" &&
                p.seller_status !== "proposed",
            )
            .sort((a, b) => b.created_at.localeCompare(a.created_at))[0],
        () => undefined,
      ),
    [link],
  );
  const theirs = suppliers.data?.find((x) => x.link_id === link);
  const [who, setWho] = useState<string>();
  // Our own stock: an order is kept in it, so it must be on (Keep my stock).
  const stock = useLoad(
    () =>
      get<StockView>("/v1/stock").catch(
        (): StockView => ({ keeps_stock: true, catalogue: null, items: [] }),
      ),
    [],
  );
  const own = { data: stock.data?.items };
  const stockOff = stock.data?.keeps_stock === false;
  const startStock = useAction();
  const list = prices.data?.suppliers[0];
  const [qty, setQty] = useState<Record<string, number>>(
    () => start?.qty ?? {},
  );
  // A change the person makes, told to the shop the sheet was opened from.
  const changeQty = (next: Record<string, number>) => {
    setQty(next);
    onQty?.(next);
  };
  const [seeded, setSeeded] = useState(false);
  if (!seeded && list && links.data && (start?.itemId || start?.last)) {
    if (start.last)
      setQty(reorderQty(start.last, links.data.item_links, list.items));
    const it = list.items.find((x) => x.item_id === start.itemId);
    // A product sold in sizes opens on its sizes (grid, below) instead.
    if (it && !soldInSizes(it) && !qty[it.item_id])
      setQty({ ...qty, [it.item_id]: Math.max(1, it.min_quantity) });
    setSeeded(true);
  }
  const [step, setStep] = useState<"pick" | "review">(
    start?.review ? "review" : "pick",
  );
  const [search, setSearch] = useState("");
  const [chip, setChip] = useState<string | undefined>(
    start?.category ? categoryTag(start.category) : undefined,
  );
  const [note, setNote] = useState("");
  // Make an offer (phase 7): our own price for the whole order.
  const [wantsOffer, setOffering] = useState(!!start?.offer);
  const offering = wantsOffer && connected;
  const [offerText, setOfferText] = useState("");
  const [mine, setMine] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [done, setDone] = useState<string>();
  const [shut, setShut] = useState(false);
  const bag = bagOf(list?.items ?? [], qty);
  // Pickup or delivery, from what the seller offers (a seller offering
  // neither: nothing asked, the order as before). Unread, it offers none.
  const checkout = useLoad(
    () =>
      browse
        ? Promise.resolve(null)
        : get<SellerCheckout>(
            `/v1/supplier-prices/${encodeURIComponent(link)}/checkout`,
          ).catch((): null => null),
    [link, browse],
  );
  const [chosen, setChosen] = useState<CheckoutChoice>();
  const way = chosen ?? firstChoice(checkout.data);
  const asksWay = offersWay(checkout.data);
  // How it is paid: right after they accept, or later where they give it.
  const [payHow, setPayHow] = useState<PayHow>("now");
  const pay = checkout.data?.pay?.now ? { pay: checkout.data.pay.later ? payHow : ("now" as PayHow) } : {};
  const fee = deliveryFee(checkout.data, way);
  const wayMissing = checkoutMissing(checkout.data, way);
  // A product's sizes under its minimum, together.
  const short = (list?.items ?? []).find((it) => {
    const n = (it.sizes ?? []).reduce((a, z) => a + (qty[z.item_id] ?? 0), 0);
    return n > 0 && n < it.min_quantity;
  });
  const offerKobo = offering ? dealKobo(offerText) : NaN;
  const offerProblem = !offering
    ? ""
    : offerText.trim() === ""
      ? "Say your price for the whole order."
      : !(offerKobo > 0)
        ? "A price in naira, like 740,000 or 740k."
        : offerKobo >= bag.total
          ? `An offer is under their price, ${formatPrice(bag.total)}.`
          : "";
  const linkedTo = (sellerItem: string) =>
    ownLinked(links.data?.item_links, sellerItem, own.data);
  // A line not linked to one of our items: which it is (the same name found
  // first), or a new item of ours.
  const ownFor = (it: PriceItem) =>
    linkedTo(it.item_id) ??
    mine[it.item_id] ??
    own.data?.find(
      (x) => !x.variant_of && x.name.toLowerCase() === it.name.toLowerCase(),
    )?.id ??
    "new";
  // A size's line is for the product: our product of theirs (its sizes
  // matched by their values, those we lack added to it).
  const lineProduct = (it: OrderItem): PriceItem =>
    (it.variant_of && list?.items.find((x) => x.item_id === it.variant_of)) ||
    it;
  // The items the bag's lines are for, a product once for all its sizes.
  const unlinkedProducts = [
    ...new Map(
      bag.lines.map((l) => {
        const of = lineProduct(l.item);
        return [of.item_id, of] as const;
      }),
    ).values(),
  ].filter((it) => soldInSizes(it) && !linkedTo(it.item_id));
  // Every other line is asked how to treat it (what a business buys §6),
  // from what we remember of their item, else Taskiem's suggestion.
  const treat = useSheetTreat(!browse);
  const memoryOf = (seller: string) => {
    const m = links.data?.item_links.find((x) => x.seller_item_id === seller);
    return m ? fromMemory(m) : undefined;
  };
  const sizedLine = (it: OrderItem) => soldInSizes(lineProduct(it));
  const treatedLines = bag.lines.filter((l) => !sizedLine(l.item));
  const answered = treat.ready(
    treatedLines.map((l) => ({
      key: l.item.item_id,
      memory: memoryOf(l.item.item_id),
    })),
  );
  // Only what is added to stock needs stock kept first: a line said so, or
  // a product in sizes, whose sizes are counted.
  const needsStock =
    stockOff &&
    bag.lines.some(
      (l) =>
        sizedLine(l.item) ||
        (treat.choices[l.item.item_id] ?? memoryOf(l.item.item_id))
          ?.treatment === "stock",
    );
  // Which product's sizes are open to choose (the one Order was tapped on).
  const [grid, setGrid] = useState<string | undefined>(start?.itemId);
  // Their categories as chips; the list under their headings.
  const cats = categoryChips(list?.items ?? [], chip);
  const shown = orderShown(list?.items ?? [], chip, search);
  const sections = orderSections(shown);
  const finish = (words: string) => {
    setDone(words);
    onPlaced?.(words);
    window.setTimeout(() => setShut(true), 1300);
  };
  // Not yet one of our suppliers: an unlinked one of ours, or a new one.
  const unlinkedSuppliers = (suppliers.data ?? []).filter((x) => !x.link_id);
  const supplierFor = theirs
    ? theirs.id
    : (who ??
      unlinkedSuppliers.find(
        (x) => x.name.toLowerCase() === business.toLowerCase(),
      )?.id ??
      "new");
  // What placing has made so far, kept for the sheet's life: a retry after
  // a failure part way does each step once (the same keys, the same ids).
  const made = useRef<{
    supplier?: string;
    linked?: boolean;
    items: Record<string, string>;
    orders: Record<string, Purchase>;
    keys: Record<string, string>;
  }>({ items: {}, orders: {}, keys: {} });
  const keyOf = (what: string) => (made.current.keys[what] ??= key());
  const place = async (cs?: Choices) => {
    setBusy(true);
    setError(undefined);
    const m = made.current;
    try {
      if (!theirs && !m.linked) {
        if (supplierFor === "new") {
          // Added from the link: no phone number is asked, as the order
          // reaches them on Taskiem.
          await postOnce<{ supplier: { id: string } }>(
            "/v1/stock/suppliers",
            keyOf("supplier"),
            { name: business, link_id: link },
          );
        } else {
          await put(
            `/v1/stock/suppliers/${encodeURIComponent(supplierFor)}/link`,
            { link_id: link },
          );
        }
        m.linked = true;
      }
      const lines = [];
      for (const l of bag.lines) {
        const seller = l.item.item_id;
        if (!sizedLine(l.item)) {
          lines.push({
            seller_item_id: seller,
            quantity: l.quantity,
            ...(await treat.body(seller, l.item.unit, cs)),
          });
          continue;
        }
        // A size: ours is the product's, linked or chosen once for all its
        // sizes.
        const of = lineProduct(l.item);
        let itemId = m.items[of.item_id] ?? ownFor(of);
        if (itemId === "new") {
          const out = await postOnce<{ item: { id: string } }>(
            "/v1/stock/items",
            keyOf(`item-${of.item_id}`),
            { name: of.name, unit: of.unit ?? "", quantity: 0 },
          );
          itemId = m.items[of.item_id] = out.item.id;
        }
        lines.push({
          seller_item_id: seller,
          quantity: l.quantity,
          item_id: linkedTo(of.item_id) ? undefined : itemId,
        });
      }
      // The same bag, note and offer is the same order: drafted once.
      const deal = offering ? { offer: true, total_kobo: offerKobo } : {};
      const how = checkoutBody(checkout.data, way);
      const what = JSON.stringify([lines, note.trim(), deal, how, pay]);
      let order = m.orders[what];
      if (!order) {
        let out: { purchase: Purchase };
        try {
          out = await postOnce<{ purchase: Purchase }>(
            `/v1/supplier-prices/${encodeURIComponent(link)}/order`,
            keyOf(`order-${what}`),
            { lines, note: note.trim(), ...deal, ...how, ...pay },
          );
        } catch (e) {
          // Many to keep track of: asked first (TrackAskBox).
          if (treat.refused(e, bag.lines.map((l) => l.item.item_id))) {
            setBusy(false);
            return;
          }
          throw e;
        }
        order = m.orders[what] = out.purchase;
        const drafted = out.purchase;
        await treat.remember(
          drafted.id,
          treatedLines.map((l) => ({
            key: l.item.item_id,
            unit: l.item.unit,
            position:
              drafted.lines?.find((x) => x.seller_item_id === l.item.item_id)
                ?.position ?? bag.lines.indexOf(l),
          })),
          cs,
        );
      }
      try {
        await post(`/v1/stock/purchases/${encodeURIComponent(order.id)}/send`);
      } catch (e) {
        // Above the business's limit: drafted, for someone else to approve.
        // Any other refusal (they take no orders now) is said as it is.
        if (e instanceof ApiError && e.status === 409 && e.body.code === "second_approval") {
          finish(
            `${order.reference} is drafted: it is above your limit, so someone else sends it`,
          );
          return;
        }
        throw e;
      }
      finish(
        offering
          ? `Offer sent to ${business}: ${formatPrice(offerKobo)}`
          : `Order sent to ${business}: ${formatPrice(bag.total + fee)}`,
      );
    } catch (e) {
      setError(e);
      setBusy(false);
    }
  };
  const askQuote = async () => {
    setBusy(true);
    setError(undefined);
    try {
      await post(`/v1/link-chats/${encodeURIComponent(link)}/messages`, {
        text: quoteText(bag.lines),
      });
      finish(`Asked ${business} for a quote`);
    } catch (e) {
      setError(e);
      setBusy(false);
    }
  };
  const updated =
    list?.updated_at &&
    new Date(list.updated_at).toDateString() === new Date().toDateString()
      ? "updated today"
      : "as they share them";
  // No list shared: their storefront, at its prices.
  const storefront = list?.name === STOREFRONT_PRICES;
  // Everything placing reads is here; what still stops it, said.
  const loaded =
    !!suppliers.data &&
    !!own.data &&
    !!links.data &&
    checkout.data !== undefined;
  const stops = !loaded
    ? undefined
    : needsStock
      ? "Start keeping your stock on Taskiem to add to it."
      : wayMissing || undefined;
  return (
    <Sheet
      title={
        step === "review"
          ? "Review your order"
          : browse
            ? `${business}'s shop`
            : `Order from ${business}`
      }
      from={from}
      onClose={onClose}
      onBack={
        step !== "review"
          ? undefined
          : start?.review
            ? onClose
            : () => setStep("pick")
      }
      shut={shut}
      testid="order-sheet"
      lead={
        step === "pick" ? (
          <span
            className="chat-avatar tk-sheet-lead"
            aria-hidden="true"
            data-initials={initialsOf(business)}
            data-tone="pine"
          />
        ) : undefined
      }
      sub={
        step === "pick"
          ? !connected
            ? closed
              ? NOT_TAKING
              : `Shop prices · ${updated}`
            : storefront
            ? `Their storefront prices · ${updated}`
            : `Your prices · ${updated}`
          : undefined
      }
      footer={
        browse ? undefined : step === "pick" ? (
          <div className="tk-bag" data-testid="order-bag">
            <span>
              <span className="tk-bag-count">
                {short
                  ? `${short.name}: at least ${short.min_quantity} in all`
                  : bag.count}
              </span>
              <span className="tk-bag-total">{formatPrice(bag.total)}</span>
            </span>
            <button
              type="button"
              className="tk-bag-go"
              disabled={bag.lines.length === 0 || !!short}
              onClick={() => setStep("review")}
            >
              Review order <Icon name="arrow-right" />
            </button>
          </div>
        ) : (
          <div className="tk-review-foot">
            {!offering && (
              <OrderSum items={bag.total} fee={fee} zone={way.zone} />
            )}
            <div className="tk-review-total">
              <span>{offering ? "Your offer" : "Total"}</span>
              <b>
                {offering && offerKobo > 0 && !offerProblem ? (
                  <>
                    {formatPrice(offerKobo)}{" "}
                    <s className="tk-was">{formatPrice(bag.total)}</s>
                  </>
                ) : (
                  formatPrice(checkoutTotal(bag.total, checkout.data, way))
                )}
              </b>
            </div>
            {stops && <p className="tk-review-stops">{stops}</p>}
            <div
              className={`tk-foot-two${asksWay && !offering ? " stack" : ""}`}
            >
              {can("chat.trade") && connected && (
                <button
                  type="button"
                  className="tk-btn ghost"
                  disabled={busy}
                  onClick={() => void askQuote()}
                >
                  Ask for a quote
                </button>
              )}
              <button
                type="button"
                className="tk-cta"
                disabled={
                  busy ||
                  !loaded ||
                  needsStock ||
                  !!offerProblem ||
                  !answered ||
                  !!wayMissing
                }
                onClick={() => void place()}
              >
                {busy
                  ? "Sending…"
                  : offering
                    ? "Send offer"
                    : asksWay && !wayMissing
                      ? `Place order · ${formatPrice(checkoutTotal(bag.total, checkout.data, way))}`
                      : "Place order"}
              </button>
            </div>
          </div>
        )
      }
    >
      {done && <SavedTick words={done} />}
      {needsStock && step === "review" && list && (
        <section
          className="tk-order-stock"
          aria-labelledby="order-stock-off"
          data-testid="order-stock-off"
        >
          <h3 id="order-stock-off">First, keep your stock on Taskiem</h3>
          <p>
            What you add to stock from {business} is counted in when it
            comes. Taskiem keeps your stock in your products table.
          </p>
          <button
            type="button"
            className="tk-btn"
            disabled={startStock.busy}
            onClick={() =>
              void startStock.run(
                async () => (await post("/v1/stock/setup"), stock.reload()),
                "Your stock is kept on Taskiem now",
              )
            }
          >
            {startStock.busy ? "Starting…" : "Start keeping my stock"}
          </button>
          <ErrorBox error={startStock.error} />
        </section>
      )}
      {!browse && step === "pick" && last.data && bag.lines.length === 0 && list && (
        <div className="tk-order-who">
          <button
            type="button"
            className="tk-chip-btn"
            onClick={() =>
              changeQty(
                reorderQty(
                  last.data as Purchase,
                  links.data?.item_links ?? [],
                  list.items,
                ),
              )
            }
          >
            Same as last time
            <span className="sr-only">: {last.data.reference}</span>
          </button>
        </div>
      )}
      {!prices.data ? (
        prices.error ? (
          <ErrorBox error={prices.error} />
        ) : (
          <KitLoading label="Loading their prices…" />
        )
      ) : !list ? (
        <KitEmpty
          icon="tag"
          title={`Nothing on ${business}'s storefront yet`}
        >
          Ask them in the chat what they sell, or to share a price list.
        </KitEmpty>
      ) : step === "pick" ? (
        <>
          <label className="tk-search">
            <Icon name="search" />
            <span className="sr-only">
              {storefront ? "Search their shop" : "Search their price list"}
            </span>
            <input
              type="search"
              placeholder={
                storefront ? "Search their shop" : "Search their price list"
              }
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </label>
          {cats.length > 0 && (
            <div className="tk-chips" role="group" aria-label="Show">
              <button
                type="button"
                aria-pressed={!chip}
                onClick={() => setChip(undefined)}
              >
                All
              </button>
              {cats.map((c) => (
                <button
                  key={c.tag}
                  type="button"
                  aria-pressed={chip === c.tag}
                  onClick={() => setChip(chip === c.tag ? undefined : c.tag)}
                >
                  {c.label}
                </button>
              ))}
            </div>
          )}
          <div className="tk-sheet-list tk-order-sections">
            {shown.length === 0 && (
              <KitEmpty icon="search" title="Nothing matches">
                Try another word, or show all.
              </KitEmpty>
            )}
            {sections.map((sec) => (
              <section
                key={sec.label || "all"}
                aria-label={sec.label || undefined}
              >
                {sec.label && <h3 className="tk-order-cat">{sec.label}</h3>}
                <ul className="tk-order-list tk-stagger">
                  {sec.items.map((it) => {
                    const n = qty[it.item_id] ?? 0;
                    return (
                      <li
                        key={it.item_id}
                        className={`tk-order-row${n > 0 ? " on" : ""}`}
                        data-testid="order-row"
                      >
                        <span
                          className="tk-row-tile"
                          aria-hidden="true"
                          data-tone="sand"
                        >
                          {it.photo ? (
                            <img
                              src={`/v1/link-chats/${encodeURIComponent(link)}/photo?item=${encodeURIComponent(it.item_id)}&w=320`}
                              alt=""
                              loading="lazy"
                              onError={(e) => {
                                // Their picture cannot be read: no broken
                                // image, the tile's colour alone.
                                e.currentTarget.hidden = true;
                              }}
                            />
                          ) : (
                            <Icon name="package" />
                          )}
                        </span>
                        <span className="tk-row-words">
                          <span className="tk-row-name">{it.name}</span>
                          <span className="tk-row-sub">
                            {it.available &&
                            !(soldInSizes(it) && !it.sizes?.length)
                              ? orderLine(it)
                              : notNowLine(it)}
                          </span>
                          {browse && it.description && (
                            <span className="tk-row-sub">
                              {it.description}
                            </span>
                          )}
                          {it.available && !!it.breaks?.length && (
                            <span className="tk-row-sub tk-breaks">
                              {breakWords(it)}
                            </span>
                          )}
                        </span>
                        {browse ? null : soldInSizes(it) ? (
                          <button
                            type="button"
                            className="tk-btn soft"
                            aria-expanded={grid === it.item_id}
                            disabled={!it.available || !it.sizes?.length}
                            onClick={() =>
                              setGrid(
                                grid === it.item_id ? undefined : it.item_id,
                              )
                            }
                          >
                            {sizesTaken(it, qty) || "Choose sizes"}
                            <span className="sr-only"> of {it.name}</span>
                          </button>
                        ) : (
                          <span
                            className="tk-qty"
                            role="group"
                            aria-label={`How many ${it.name}`}
                          >
                            <button
                              type="button"
                              aria-label={`One fewer ${it.name}`}
                              disabled={n === 0}
                              onClick={() =>
                                changeQty({
                                  ...qty,
                                  [it.item_id]: stepQty(n, it.min_quantity, -1),
                                })
                              }
                            >
                              −
                            </button>
                            <span aria-live="polite">{n}</span>
                            <button
                              type="button"
                              aria-label={`One more ${it.name}`}
                              disabled={!it.available}
                              onClick={() =>
                                changeQty({
                                  ...qty,
                                  [it.item_id]: stepQty(n, it.min_quantity, 1),
                                })
                              }
                            >
                              +
                            </button>
                          </span>
                        )}
                        {grid === it.item_id && (
                          <SizesQty
                            product={it}
                            qty={qty}
                            onQty={(id, n) => changeQty({ ...qty, [id]: n })}
                          />
                        )}
                      </li>
                    );
                  })}
                </ul>
              </section>
            ))}
          </div>
        </>
      ) : (
        <div className="tk-sheet-list tk-form-body">
          {suppliers.data && !theirs && (
            <>
              <p className="tk-form-now">
                {business} becomes one of your suppliers with this order. Orders
                and bills from them are kept with your other suppliers.
              </p>
              {unlinkedSuppliers.length > 0 && (
                <KitField label={`Which of your suppliers is ${business}?`}>
                  <select
                    value={supplierFor}
                    onChange={(e) => setWho(e.target.value)}
                  >
                    <option value="new">A new supplier: {business}</option>
                    {unlinkedSuppliers.map((x) => (
                      <option key={x.id} value={x.id}>
                        {x.name}
                      </option>
                    ))}
                  </select>
                </KitField>
              )}
            </>
          )}
          <ul className="tk-lines">
            {bag.lines.map((l) => (
              <li key={l.item.item_id}>
                <span>
                  {l.quantity} × {l.item.name}
                  {bag.unitPrice(l.item) < l.item.price_kobo && (
                    <span className="tk-row-sub">
                      {" "}
                      at {formatPrice(bag.unitPrice(l.item))}
                      {l.item.variant_of ? "" : ` for ${l.quantity}`}
                    </span>
                  )}
                </span>
                <b>{formatPrice(l.quantity * bag.unitPrice(l.item))}</b>
              </li>
            ))}
          </ul>
          {checkout.data && asksWay && (
            <CheckoutWays
              checkout={checkout.data}
              choice={way}
              onChange={setChosen}
              seller={business}
            />
          )}
          {treatedLines.length > 0 && (
            <div data-testid="treat-lines">
              <p className="tk-form-now">
                How should we treat each? Said once, it is remembered for next
                time.
              </p>
              {treatedLines.map((l) => (
                <TreatQuestion
                  key={l.item.item_id}
                  item={l.item.name}
                  unit={l.item.unit}
                  supplier={business}
                  category={lineProduct(l.item).category}
                  data={treat.data}
                  memory={memoryOf(l.item.item_id)}
                  value={treat.choices[l.item.item_id]}
                  onChange={treat.setter(l.item.item_id)}
                />
              ))}
            </div>
          )}
          {treat.ask && (
            <TrackAskBox
              ask={treat.ask.ask}
              busy={busy}
              onYes={() =>
                void place(
                  treat.answer(true, memoryOf(treat.ask?.key ?? "")),
                )
              }
              onRecord={() =>
                void place(
                  treat.answer(false, memoryOf(treat.ask?.key ?? "")),
                )
              }
            />
          )}
          {unlinkedProducts.length > 0 && (
            <>
              <p className="tk-form-now">
                Which of your items is each? It is remembered for next time.
              </p>
              {unlinkedProducts.map((it) => (
                <KitField
                  key={it.item_id}
                  label={it.name}
                  hint={
                    soldInSizes(it)
                      ? "Its sizes and colours go into yours of the same size and colour; those it lacks are added to it."
                      : undefined
                  }
                >
                  <select
                    value={ownFor(it)}
                    onChange={(e) =>
                      setMine({ ...mine, [it.item_id]: e.target.value })
                    }
                  >
                    <option value="new">A new item of mine: {it.name}</option>
                    {(own.data ?? [])
                      .filter((x) => !x.variant_of)
                      .map((x) => (
                        <option key={x.id} value={x.id}>
                          {x.name}
                        </option>
                      ))}
                  </select>
                </KitField>
              ))}
            </>
          )}
          {connected && (
            <div className="tk-offer" data-testid="make-offer">
              <button
                type="button"
                className="tk-chip-btn"
                aria-pressed={offering}
                onClick={() => setOffering(!offering)}
              >
                {offering ? "Pay their price instead" : "Make an offer"}
              </button>
              {offering && (
                <KitField
                  label="Your price for the whole order"
                  hint={`Their price is ${formatPrice(bag.total)}. They can accept, counter or decline; it lapses in 48 hours.`}
                  error={offerText.trim() ? offerProblem : undefined}
                >
                  <input
                    inputMode="decimal"
                    autoComplete="off"
                    value={offerText}
                    onChange={(e) => setOfferText(e.target.value)}
                    placeholder="740,000"
                  />
                </KitField>
              )}
              {offering && offerKobo > 0 && !offerProblem && (
                <p className="tk-form-now" aria-live="polite">
                  {offWords(offerKobo, bag.total)} their price
                </p>
              )}
            </div>
          )}
          <KitField label="A note for them (optional)">
            <input
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder="Deliver before Friday"
            />
          </KitField>
          {checkout.data?.pay?.now ? (
            <PayHowPick
              later={checkout.data.pay.later}
              how={payHow}
              onHow={setPayHow}
              total={offering && offerKobo > 0 ? offerKobo + fee : bag.total + fee}
              seller={business}
              delivery={!asksWay}
            />
          ) : (
            <p className="tk-form-now">
              {asksWay
                ? "Payment as you agree in the chat. The invoice arrives here."
                : "Delivery and payment as you agree in the chat. The invoice arrives here."}
            </p>
          )}
          {!connected && opensChat && (
            <p className="tk-form-now" data-testid="order-shares">
              {business} sees your business’s name and this order. A chat with
              them opens.
            </p>
          )}
          <ErrorBox error={error} />
        </div>
      )}
    </Sheet>
  );
}

/** An order sent to a supplier: what it asks for, where it is, and what
 * the buyer can do now (confirm their quote, saying which of our items each
 * line is; accept their change; say all came, or how many did; cancel;
 * reorder), each as its permission allows. */
export function PurchaseView({
  purchase,
  onSaved,
  onReorder,
}: {
  purchase: Purchase;
  onSaved: (line: string | null) => void;
  onReorder?: (p: Purchase) => void;
}) {
  const { can } = useAuth();
  const manage = can("storefront.manage");
  const receive = can("table.edit");
  const { confirm, node } = useConfirm();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [mode, setMode] = useState<"" | "confirm" | "short">("");
  // A step inside the sheet: Back comes back from it.
  useSheetStep(mode !== "", () => setMode(""));
  const st = purchaseState(purchase);
  const steps = buyerSteps(purchase);
  // Accepted, and to be paid now: Pay is what is left to do.
  const unpaid = orderToBePaid(purchase);
  const [paying, setPaying] = useState(false);
  // Paid, or on its way: the order closes with the pay sheet.
  const landed = useRef(false);
  const paid = !!purchase.pay?.paid_at;
  // Delivered and not yet said what came (a received order is done).
  const delivery = answersDelivery(purchase) && purchase.status !== "received";
  // Confirming their quote asks how each line is treated (what a
  // business buys §6); the lines show their label and where they went.
  const treat = useSheetTreat(mode === "confirm");
  const labels = useLabels();
  const answered = treat.ready(orderLineKeys(purchase));
  // How it is paid: as it is when nobody says, until chosen.
  const [picked, setPicked] = useState<PayHow>();
  const how = picked ?? purchase.pay_ways?.default ?? "now";
  // Confirmed, and to be paid now: the ways to come up over it.
  const [confirmed, setConfirmed] = useState<OrderToPay>();
  const confirmQuote = async (cs?: Choices) => {
    setBusy(true);
    setError(undefined);
    try {
      const lines = await orderBodies(purchase, treat, cs);
      const { purchase: now } = await post<{ purchase: Purchase }>(
        `/v1/stock/purchases/${encodeURIComponent(purchase.id)}/confirm-proposed`,
        { lines, ...payBody(purchase.pay_ways, how) },
      );
      if (orderToBePaid(now) && can("invoice.manage")) setConfirmed(confirmedOrder(now));
      else onSaved(orderToBePaid(now) ? confirmedWords(now, false) : `Confirmed ${purchase.reference}`);
    } catch (e) {
      if (!treat.refused(e, orderLineKeys(purchase).map((x) => x.key)))
        setError(e);
      setBusy(false);
    }
  };
  const [counts, setCounts] = useState<Record<number, string>>({});
  const countOf = (i: number) =>
    counts[i] ??
    String(purchase.lines[i]?.delivered ?? purchase.lines[i]?.quantity ?? 0);
  const act = async (what: string, words: string, body?: unknown) => {
    setBusy(true);
    setError(undefined);
    try {
      await post(
        `/v1/stock/purchases/${encodeURIComponent(purchase.id)}/${what}`,
        body,
      );
      onSaved(words);
    } catch (e) {
      setError(e);
      setBusy(false);
    }
  };
  // Their change, while it waits on us: its lines and what it comes to.
  const lines =
    steps.acceptChange && purchase.change ? purchase.change : purchase.lines;
  const total =
    steps.acceptChange && purchase.change
      ? purchase.change.reduce((n, l) => n + l.quantity * l.cost_kobo, 0)
      : purchase.total_kobo;
  const back = (
    <button
      type="button"
      className="tk-btn ghost"
      disabled={busy}
      onClick={() => (setMode(""), setError(undefined))}
    >
      Not now
    </button>
  );
  return (
    <>
      <div className="tk-sheet-list tk-form-body">
        <p className="tk-form-now tk-who-state">
          <span>{purchase.supplier}</span>
          <Pill tone={st.tone}>{st.word}</Pill>
        </p>
        {st.step !== undefined && (
          <span className="tk-progress">
            <span
              className="tk-progress-bar"
              role="img"
              aria-label={`${st.steps[st.step]}: step ${st.step + 1} of ${st.steps.length}`}
            >
              {st.steps.map((w, i) => (
                <span key={w} className={i <= (st.step ?? -1) ? "done" : ""} />
              ))}
            </span>
            <span className="tk-progress-words" aria-hidden="true">
              {st.steps.map((w, i) => (
                <span key={w} className={i === st.step ? "now" : ""}>
                  {w}
                </span>
              ))}
            </span>
          </span>
        )}
        {steps.acceptChange && (
          <p className="tk-form-now">
            {purchase.supplier} changed it
            {purchase.counter ? `: “${purchase.counter}”` : ""}. It comes to{" "}
            {formatPrice(total)} now, from {formatPrice(purchase.total_kobo)}.
          </p>
        )}
        {mode === "" && (
          <ul className="tk-lines">
            {lines.map((l, i) => (
              <li key={i}>
                <span>
                  {l.quantity} × {l.item}
                  {l.treatment && (
                    <LineTreatMark line={l} labels={labels.data} />
                  )}
                </span>
                <b>
                  {l.cost_kobo
                    ? formatPrice(l.quantity * l.cost_kobo)
                    : "No price"}
                </b>
              </li>
            ))}
            <li className="tk-lines-total">
              <span>Total</span>
              <b>{formatPrice(total)}</b>
            </li>
          </ul>
        )}
        {mode === "" && <OrderPayRows p={purchase} />}
        {mode === "" && unpaid && (
          <p className="tk-form-now">{payByLine(purchase.pay?.by)}</p>
        )}
        {mode === "confirm" &&
          (!treat.data.ready ? (
            <KitLoading rows={2} label="Loading your labels and stock…" />
          ) : (
            <div data-testid="treat-lines">
              <p className="tk-form-now">
                How should we treat each? Said once, it is remembered for next
                time.
              </p>
              <OrderLinesTreat
                purchase={purchase}
                treat={treat}
                rememberable={false}
                onAsked={confirmQuote}
              />
              <ConfirmPays ways={purchase.pay_ways} how={how} onHow={setPicked} total={purchase.total_kobo} seller={purchase.supplier} pays={can("invoice.manage")} />
            </div>
          ))}
        {mode === "short" && (
          <>
            <p className="tk-form-now">
              How many of each came? {purchase.supplier} is told, and agrees the
              count or talks to you.
            </p>
            {purchase.lines.map((l, i) => (
              <KitField key={i} label={`${l.item}: of ${l.quantity}`}>
                <input
                  inputMode="numeric"
                  value={countOf(i)}
                  onChange={(e) =>
                    setCounts({
                      ...counts,
                      [i]: e.target.value.replace(/\D/g, ""),
                    })
                  }
                />
              </KitField>
            ))}
          </>
        )}
        {purchase.seller_note && mode === "" && (
          <p className="tk-form-now">Their note: “{purchase.seller_note}”</p>
        )}
        {purchase.delivered_at && mode === "" && (
          <p className="tk-form-now">
            Delivered{" "}
            {new Date(purchase.delivered_at).toLocaleDateString("en-GB", {
              day: "numeric",
              month: "short",
            })}
          </p>
        )}
        <ErrorBox error={error} />
      </div>
      <div className="tk-sheet-foot tk-foot-two">
        {mode === "confirm" ? (
          <>
            {back}
            <button
              type="button"
              className="tk-cta"
              disabled={busy || !answered}
              onClick={() => void confirmQuote()}
            >
              {paysOnConfirm(purchase.pay_ways, how, can("invoice.manage")) ? `Confirm and pay ${formatPrice(purchase.total_kobo)}` : "Confirm the order"}
            </button>
          </>
        ) : mode === "short" ? (
          <>
            {back}
            <button
              type="button"
              className="tk-cta"
              disabled={
                busy || purchase.lines.some((_, i) => countOf(i) === "")
              }
              onClick={() =>
                void act(
                  "not-all-came",
                  `Told ${purchase.supplier} what came of ${purchase.reference}`,
                  { counts: purchase.lines.map((_, i) => Number(countOf(i))) },
                )
              }
            >
              Tell {purchase.supplier}
            </button>
          </>
        ) : (
          <>
            {manage && steps.confirmProposed && (
              <button
                type="button"
                className="tk-cta"
                disabled={busy}
                onClick={() => setMode("confirm")}
              >
                Confirm their quote
              </button>
            )}
            {manage && steps.acceptChange && (
              <button
                type="button"
                className="tk-cta"
                disabled={busy}
                onClick={() =>
                  void act(
                    "accept-change",
                    `Accepted the change to ${purchase.reference}`,
                  )
                }
              >
                Accept the change
              </button>
            )}
            {receive && delivery && (
              <>
                <button
                  type="button"
                  className="tk-btn ghost"
                  disabled={busy}
                  onClick={() => setMode("short")}
                >
                  Not all came
                </button>
                <button
                  type="button"
                  className="tk-cta"
                  disabled={busy}
                  onClick={() =>
                    void act("all-came", `All of ${purchase.reference} came`)
                  }
                >
                  All came
                </button>
              </>
            )}
            {manage && steps.cancel && !delivery && (
              <button
                type="button"
                className="tk-btn ghost"
                disabled={busy}
                onClick={async () =>
                  (await confirm(
                    paid
                      ? askCancelPaid(
                          purchase.reference,
                          purchase.supplier,
                          purchase.total_kobo,
                        )
                      : {
                          title: `Cancel ${purchase.reference}?`,
                          body: `${purchase.supplier} is told.`,
                          ok: "Cancel the order",
                          danger: true,
                        },
                  )) &&
                  void act(
                    "cancel",
                    paid
                      ? `Asked ${purchase.supplier} to cancel ${purchase.reference}`
                      : `Cancelled ${purchase.reference}`,
                  )
                }
              >
                {steps.confirmProposed ? "Decline" : "Cancel"}
              </button>
            )}
            {unpaid && can("invoice.manage") && (
              <button
                type="button"
                className="tk-cta"
                disabled={busy}
                onClick={() => setPaying(true)}
              >
                Pay {formatPrice(purchase.total_kobo)}
              </button>
            )}
            {onReorder && !delivery && !unpaid && (
              <button
                type="button"
                className={
                  steps.confirmProposed || steps.acceptChange
                    ? "tk-btn ghost"
                    : "tk-cta"
                }
                onClick={() => onReorder(purchase)}
              >
                Reorder
              </button>
            )}
          </>
        )}
      </div>
      {node}
      {confirmed && <OrderPaySheet order={confirmed} onClose={() => onSaved(null)} />}
      {paying && (
        <OrderPaySheet
          order={{
            id: purchase.id,
            reference: purchase.reference,
            seller: purchase.supplier,
            amount_kobo: purchase.total_kobo,
            by: purchase.pay?.by,
            bill: purchase.pay?.bill,
          }}
          onClose={() => {
            setPaying(false);
            if (landed.current) onSaved(null);
          }}
          onPaid={() => (landed.current = true)}
        />
      )}
    </>
  );
}

/** An order paid now: how it was paid, the money going back, and its bill,
 * kept in Bills. */
export function OrderPayRows({ p }: { p: Purchase }) {
  const pay = p.pay;
  const back = refundOf(p);
  if (!pay?.paid_at && !back && !pay?.bill) return null;
  const how = pay ? paidHowWords(pay) : "";
  return (
    <Items label="Payment">
      {pay?.paid_at && (
        <Row
          icon="check"
          tone="ok"
          title={how ? `Paid ${how}` : "Paid"}
          sub={<span className="sub">{fmtTime(pay.paid_at)}</span>}
        />
      )}
      {back && (
        <Row
          icon="undo"
          tone={back.status === "sent" ? "ok" : undefined}
          title={back.status === "sent" ? "Refunded" : "Refund"}
          sub={
            <span className="sub" data-testid="order-refund">
              {refundLine(back, false, p.supplier)}
            </span>
          }
        />
      )}
      {pay?.bill && (
        <Row
          icon="invoices"
          title={
            <Link to={`/bills/${encodeURIComponent(pay.bill)}`}>
              Bill {pay.bill_number}
            </Link>
          }
          sub={
            <span className="sub">
              {billGone(p)
                ? "Cancelled · kept in Bills"
                : pay.paid_at
                  ? "Paid · kept in Bills"
                  : "To pay · kept in Bills"}
            </span>
          }
        />
      )}
    </Items>
  );
}

/** A bill from a supplier: what is left to pay, Pay (their checkout, or
 * from Taskiem), a question about it, or what was paid outside Taskiem. */
export function BillView({
  bill: given,
  onSaved,
  canEdit = true,
}: {
  bill: Bill;
  onSaved: (line: string | null) => void;
  canEdit?: boolean;
}) {
  // The bill read live: its ways to pay, a payment of it under way
  // (followed until it lands), read again when a transfer lands.
  const live = useLiveBill(given.id, given);
  const bill = live.bill ?? given;
  const settings = useLoad(
    () => get<BillPaySettings>("/v1/bills/pay").catch(() => null),
    [],
  );
  const [mode, setMode] = useState<"" | "query" | "paid">("");
  // A step inside the sheet: Back comes back from it.
  useSheetStep(mode !== "", () => setMode(""));
  const [reason, setReason] = useState("");
  const [amount, setAmount] = useState("");
  const [how, setHow] = useState("transfer");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const hero = billHero(bill);
  const mark = useBillMarks(bill.lines);
  const st = billStatus(billState(bill));
  const due = bill.due_on
    ? new Date(bill.due_on).toLocaleDateString("en-GB", {
        weekday: "long",
        day: "numeric",
        month: "short",
        timeZone: "UTC",
      }) + atClock(bill.due_time)
    : "";
  const run = async (path: string, body: unknown, words: string) => {
    setBusy(true);
    setError(undefined);
    try {
      await post(`/v1/bills/${encodeURIComponent(bill.id)}/${path}`, body);
      onSaved(words);
    } catch (e) {
      setError(e);
      setBusy(false);
    }
  };
  const fromTaskiem = canEdit && canPay(bill) && !!settings.data?.workflow_id;
  const amountKobo = useMemo(() => nairaKobo(amount), [amount]);
  // Pay (the payments flow, part 1): the ways to pay as a step of this
  // sheet, transfer first; the account number stays here once given.
  const pay = useBillPay(
    bill,
    () => void run("pay", {}, `Paying ${bill.reference} from Taskiem`),
    () => void live.reread(),
  );
  useSheetStep(pay.step !== null, pay.close);
  // Pay from wallet (or Ask to, for staff), as the server's ways say: its
  // confirm a step of this sheet.
  const wallet = useBillWallet(bill, (out, q) => {
    sayPayNow(out, q);
    live.setBill(afterPayNow(bill, out));
    void live.reread();
  });
  useSheetStep(wallet.open, wallet.close);
  // A number open, or a payment under way: the sheet shows that, never
  // Pay again.
  const numberOpen =
    pay.transfer?.state === "open" || pay.transfer?.state === "asking";
  const waiting = underWay(bill);
  const pending = pendingLine(bill);
  /** Done: the sheet closes, the bill read again for next time. */
  const finish = () => {
    pay.close();
    void live.reread();
    onSaved(null);
  };
  return (
    <>
      <div className="tk-sheet-list tk-form-body">
        <div className="tk-bill-hero" data-testid="bill-hero">
          <span className="tk-kicker">
            {hero.label}
            {payByWords(bill) ? ` · ${payByWords(bill)}` : due && bill.due_kobo > 0 ? ` · ${duePast(bill.due_on, bill.due_time) ? "was due" : "due"} ${due}` : ""}
          </span>
          <b>{formatPrice(hero.kobo)}</b>
          <span className="tk-row-sub">{hero.sub}</span>
          {st.label !== hero.label && (
            <Pill
              tone={
                st.tone === "ok"
                  ? "lime"
                  : st.tone === "warn"
                    ? "warn"
                    : "plain"
              }
            >
              {st.label}
            </Pill>
          )}
        </div>
        {sentLine(bill) && <p className="tk-form-now">{sentLine(bill)}</p>}
        {canEdit && pending && (
          <p className="tk-form-now" role="status" data-testid="bill-pending">
            {pending}
          </p>
        )}
        {canEdit && (wallet.view ?? pay.content ?? pay.card)}
        <ul className="tk-lines">
          {bill.lines.map((l, i) => (
            <li key={i}>
              <span>
                {l.quantity} × {l.description}
                {mark?.(l)}
              </span>
              <b>{formatPrice(Math.round(l.quantity * l.unit_kobo))}</b>
            </li>
          ))}
        </ul>
        {bill.pay_account_number && bill.due_kobo > 0 && (
          <p className="tk-form-now">
            Or transfer to <b className="mono">{bill.pay_account_number}</b>
            {bill.pay_bank_name ? ` (${bill.pay_bank_name})` : ""} with{" "}
            <b>{bill.reference}</b> in the note: it is counted by itself.
          </p>
        )}
        {mode === "query" && (
          <KitField
            label={`What is wrong with ${bill.reference}?`}
            hint={`${bill.supplier_name} is told, and it is not paid from Taskiem until it is settled.`}
          >
            <VoiceTextarea
              rows={3}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              placeholder="Ten bags were torn"
            />
          </KitField>
        )}
        {mode === "paid" && (
          <>
            <KitField
              label="What you paid outside Taskiem (₦)"
              hint={`${bill.supplier_name} is told. It counts as paid when their Taskiem matches the money.`}
            >
              <input
                inputMode="decimal"
                value={amount}
                onChange={(e) => setAmount(e.target.value)}
                placeholder="25,000"
              />
            </KitField>
            <KitField label="How">
              <select value={how} onChange={(e) => setHow(e.target.value)}>
                <option value="transfer">By transfer</option>
                <option value="cash">In cash</option>
                <option value="other">Another way</option>
              </select>
            </KitField>
          </>
        )}
        <ErrorBox error={error ?? settings.error} />
        {wallet.said}
        {canEdit && mode === "" && bill.due_kobo > 0 && !wallet.open && (
          <div className="tk-bill-more">
            <button
              type="button"
              className="tk-btn soft"
              onClick={() => setMode("query")}
              disabled={bill.disputed}
            >
              {bill.disputed ? "Questioned" : "Question it"}
            </button>
            <button
              type="button"
              className="tk-btn soft"
              onClick={() => setMode("paid")}
            >
              I paid outside Taskiem
            </button>
          </div>
        )}
      </div>
      <div className="tk-sheet-foot tk-foot-two">
        {mode !== "" && (
          <button
            type="button"
            className="tk-btn ghost"
            disabled={busy}
            onClick={() => (setMode(""), setError(undefined))}
          >
            Not now
          </button>
        )}
        {wallet.open && mode === "" ? (
          wallet.foot
        ) : pay.step !== null && mode === "" ? (
          <button
            type="button"
            className="tk-cta"
            onClick={pay.step === "transfer" ? finish : pay.close}
          >
            {pay.step === "transfer" ? "Done" : "Not now"}
          </button>
        ) : mode === "" &&
          canEdit &&
          bill.due_kobo > 0 &&
          (numberOpen || waiting) ? (
          // The number is the way now, or the payment is on its way.
          <button
            type="button"
            className="tk-cta"
            onClick={finish}
            data-testid="bill-done"
          >
            Done
          </button>
        ) : mode === "query" ? (
          <button
            type="button"
            className="tk-cta"
            disabled={busy || reason.trim() === ""}
            onClick={() =>
              void run(
                "query",
                { reason: reason.trim() },
                `Questioned ${bill.reference}`,
              )
            }
          >
            Send the question
          </button>
        ) : mode === "paid" ? (
          <button
            type="button"
            className="tk-cta"
            disabled={busy || !(amountKobo > 0)}
            onClick={() =>
              void run(
                "declare",
                { amount_kobo: amountKobo, how },
                `Paid ${formatPrice(amountKobo)} of ${bill.reference} outside Taskiem`,
              )
            }
          >
            Tell {bill.supplier_name}
          </button>
        ) : bill.due_kobo > 0 && canEdit && bill.ways_to_pay ? (
          wallet.way ? (
            <>
              {pay.ways.length > 0 &&
                (pay.checkoutOnly ? (
                  <a
                    className="tk-btn soft"
                    href={pay.checkoutOnly}
                    target="_blank"
                    rel="noreferrer"
                  >
                    Pay on their checkout
                    <span className="sr-only"> (opens a new tab)</span>
                  </a>
                ) : (
                  <button
                    type="button"
                    className="tk-btn soft"
                    disabled={busy}
                    onClick={pay.start}
                  >
                    {pay.ways.length === 1 && pay.ways[0]
                      ? WAY_WORDS[pay.ways[0]]
                      : "Other ways to pay"}
                  </button>
                ))}
              {wallet.button("tk-cta tk-pay")}
            </>
          ) : pay.ways.length === 0 ? (
            <Link
              className="tk-cta"
              to={`/bills/${encodeURIComponent(bill.id)}`}
            >
              How to pay
            </Link>
          ) : pay.checkoutOnly ? (
            <a
              className="tk-cta tk-pay"
              href={pay.checkoutOnly}
              target="_blank"
              rel="noreferrer"
            >
              Pay {formatPrice(bill.due_kobo)}
              <span className="sr-only">
                {" "}
                on {bill.supplier_name}'s checkout (opens a new tab)
              </span>
            </a>
          ) : (
            <button
              type="button"
              className="tk-cta tk-pay"
              disabled={busy}
              onClick={pay.start}
            >
              Pay {formatPrice(bill.due_kobo)}
            </button>
          )
        ) : bill.due_kobo > 0 ? (
          <>
            {bill.pay_link && (
              <a
                className={fromTaskiem ? "tk-btn ghost" : "tk-cta tk-pay"}
                href={bill.pay_link}
                target="_blank"
                rel="noreferrer"
              >
                Pay {formatPrice(bill.due_kobo)}
                <span className="sr-only">
                  {" "}
                  on {bill.supplier_name}'s checkout (opens a new tab)
                </span>
              </a>
            )}
            {fromTaskiem && (
              <button
                type="button"
                className="tk-cta tk-pay"
                disabled={busy}
                onClick={() =>
                  void run("pay", {}, `Paying ${bill.reference} from Taskiem`)
                }
              >
                Pay from Taskiem
              </button>
            )}
            {!bill.pay_link && !fromTaskiem && (
              <Link
                className="tk-cta"
                to={`/bills/${encodeURIComponent(bill.id)}`}
              >
                How to pay
              </Link>
            )}
          </>
        ) : (
          <Link className="tk-cta" to={`/bills/${encodeURIComponent(bill.id)}`}>
            Open the bill
          </Link>
        )}
      </div>
    </>
  );
}

/** A product's sizes and colours to order by: a box each (how many), those
 * off sale greyed; its minimum and quantity prices count them together. */
export function SizesQty({
  product,
  qty,
  onQty,
}: {
  product: PriceItem;
  qty: Record<string, number>;
  onQty: (item: string, n: number) => void;
}) {
  const sizes = product.sizes ?? [];
  const taken = sizes.reduce((a, z) => a + (qty[z.item_id] ?? 0), 0);
  return (
    <div className="tk-order-sizes" data-testid="order-sizes">
      <p className="tk-row-sub">
        {product.min_quantity > 1 &&
          `At least ${product.min_quantity} in all. `}
        {taken > 0 && `${taken} so far.`}
      </p>
      <div className="tk-grid-cells">
        {sizes.map((z) => (
          <label
            key={z.item_id}
            className={`tk-grid-cell${z.available ? "" : " off"}`}
          >
            <span>
              {label(z.variant, product.choices)}
              {(z.price_kobo ?? 0) > 0 && (
                <span className="tk-row-sub">
                  {" "}
                  {formatPrice(z.price_kobo ?? 0)}
                </span>
              )}
            </span>
            <input
              inputMode="numeric"
              aria-label={`${label(z.variant, product.choices)}: how many`}
              disabled={!z.available}
              placeholder="0"
              value={qty[z.item_id] ? String(qty[z.item_id]) : ""}
              onChange={(e) => {
                const n = Number(e.target.value.replace(/\D/g, ""));
                onQty(z.item_id, Number.isFinite(n) ? Math.min(n, 100000) : 0);
              }}
            />
          </label>
        ))}
      </div>
    </div>
  );
}
