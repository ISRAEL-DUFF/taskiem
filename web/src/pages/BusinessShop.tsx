// A business's shop (docs/spec/mobile-app-look.md, "The business shop";
// docs/spec/business-links.md §5.5; the app's mobile/lib/chat/business_shop.dart):
// a linked supplier's things to window shop from the conversation with them,
// in the person's shop's views (Shop.tsx ShopFrame). What differs comes from
// the Order sheet (ChatBuyer.tsx), which stays the plain list:
//
// - the prices are theirs for this link (GET /v1/supplier-prices?link=), the
//   price list they share with us, else their storefront's; with their
//   quantity prices, a product's sizes counted together (lib/buyer.ts bagOf);
// - + from nothing goes to their minimum; a product sold in sizes is ordered
//   in the Order sheet's sizes grid, on its item's view;
// - the bag checks out in the Order sheet's review (which supplier they are,
//   how each line is treated, a note, Make an offer, Place order or Ask for a
//   quote): a purchase order, its card in the conversation;
// - a business we are not connected with sells at its shop's prices, paid once
//   it accepts; Connect for special prices is asked from the head (docs/spec/
//   business-links.md §16.12);
// - only those who may order (the sheet's browse otherwise) have a bag;
// - the hearts and what was looked at are kept in this browser by the
//   business we act for and the supplier (lib/shopkept.ts), and forgotten on
//   signing out, as the person's are.

import { useMemo, useRef, useState } from "react";
import { get } from "../api";
import { useAuth } from "../auth";
import { NOT_TAKING, type Connect } from "../lib/meet";
import { bagOf, flatItems, soldInSizes, stepQty, STOREFRONT_PRICES } from "../lib/buyer";
import { shopItemOf, shortWords, termsOf } from "../lib/businessshop";
import type { BasketLine, TheirShop } from "../lib/personchat";
import type { SupplierPrices } from "../lib/pricelists";
import { useLoad } from "../ui";
import { OrderSheet, SizesQty } from "./ChatBuyer";
import { useMeet } from "./Meet";
import { emptyBag, lineOf, ShopFrame, useBag, type ShopTrade } from "./Shop";

/** The bag's lines as quantities by item. */
const qtyOf = (lines: BasketLine[]) => Object.fromEntries(lines.map((l) => [l.item_id, l.quantity]));

export function BusinessShop({
  link,
  business,
  businessId,
  logo,
  supplies,
  startItem,
  onClose,
  connect,
  opensChat = false,
  backLabel,
  onAsk,
  onShare,
  onPlaced,
  onAsked,
}: {
  link: string;
  business: string;
  /** Their business: whose hearts and lately-seen items these are, with ours. */
  businessId: string;
  logo?: string;
  /** We may order from them (drafting needs table.edit; sending and the
   * supplier, storefront.manage): else their shop is to look around. */
  supplies: boolean;
  startItem?: string;
  onClose: () => void;
  /** How an ask to connect stands, when we trade without a connection. */
  connect?: Connect;
  /** There is no chat with them yet: the order opens it. */
  opensChat?: boolean;
  backLabel?: string;
  /** Ask about this: the question begun in the conversation's box (none
   * while there is no conversation). */
  onAsk?: (words: string) => void;
  onShare?: (it: { id: string; name: string }) => void;
  /** Sent (an order, an offer, a quote asked), with its words. */
  onPlaced?: (words: string) => void;
  /** We asked to connect with them from here. */
  onAsked?: () => void;
}) {
  const { me, can } = useAuth();
  const prices = useLoad(() => get<{ suppliers: SupplierPrices[]; connected?: boolean; closed?: boolean }>(`/v1/supplier-prices?link=${encodeURIComponent(link)}`), [link]);
  const list = prices.data?.suppliers[0];
  const connected = prices.data?.connected !== false;
  const closed = prices.data?.closed === true;
  const orders = supplies && !closed;
  const meet = useMeet({ link, business: businessId, name: business, buying: true });
  const [asked, setAsked] = useState(false);
  const stands = asked ? "requested" : connect;
  const items = useMemo(() => list?.items ?? [], [list]);
  const flat = useMemo(() => flatItems(items), [items]);
  const storefront = list?.name === STOREFRONT_PRICES;
  const today = !!list?.updated_at && new Date(list.updated_at).toDateString() === new Date().toDateString();
  const bagKey = `link:${link}`;
  const [bag, putBag] = useBag(bagKey);
  // The Order sheet over the shop: the plain list, or the bag's review.
  const [sheet, setSheet] = useState<{ review: boolean; qty: Record<string, number> }>();
  const placed = useRef(false);
  const shop: TheirShop | undefined = prices.data && {
    items: items.map((it) => shopItemOf(it, link)),
    open: orders,
    closed: closed ? `${NOT_TAKING}.` : supplies ? undefined : `You can look around. Placing orders with ${business} is for those on your team who may.`,
    pickup: false,
    delivery: false,
    zones: [],
    payment: "none",
  };
  const byId = new Map((shop?.items ?? []).map((i) => [i.id, i]));
  // The bag's lines for quantities by item (the plain list changed them).
  const linesOf = (qty: Record<string, number>): BasketLine[] =>
    Object.entries(qty).flatMap(([id, n]) => {
      if (!(n > 0)) return [];
      const it = byId.get(id) ?? [...byId.values()].find((i) => i.sizes?.some((z) => z.id === id));
      const line = it && lineOf(it, it.id === id ? undefined : id);
      return line ? [{ ...line, quantity: n }] : [];
    });
  const trade: ShopTrade = {
    priceIn: (id, lines) => {
      const it = flat.find((x) => x.item_id === id);
      return it ? bagOf(items, qtyOf(lines)).unitPrice(it) : (lines.find((l) => l.item_id === id)?.price_kobo ?? 0);
    },
    step: (id, n, dir) => {
      const it = flat.find((x) => x.item_id === id);
      // A size: one at a time (its product's minimum counts its sizes
      // together, said in the bag).
      if (!it || it.variant_of) return Math.max(0, n + dir);
      return stepQty(n, it.min_quantity, dir);
    },
    terms: (id) => {
      const it = items.find((x) => x.item_id === id);
      return it && termsOf(it);
    },
    sizes: (shown, qty, set) => {
      const it = items.find((x) => x.item_id === shown.id);
      if (!it || !soldInSizes(it) || !it.sizes?.length || !it.available) return undefined;
      return (
        <SizesQty
          product={it}
          qty={Object.fromEntries(it.sizes.map((z) => [z.item_id, qty(z.item_id)]))}
          onQty={(id, n) => {
            const line = lineOf(shown, id);
            if (line) set(line, n);
          }}
        />
      );
    },
    stops: (lines) => shortWords(items, qtyOf(lines)),
    checkoutWords: "Review order",
    onList: () => setSheet({ review: false, qty: qtyOf(bag) }),
  };
  const connectToo = () =>
    void meet.act("Connect").then((done) => {
      if (!done) return;
      setAsked(true);
      onAsked?.();
    });
  // Of not being connected, beside "Shop prices" in the head (under it where
  // the screen is narrow).
  const about =
    connected || closed ? null : stands === "requested" ? (
      "You asked to connect"
    ) : stands === "asked_us" ? (
      "They asked to connect"
    ) : can("link.manage") ? (
      <button type="button" className="shop-connect" disabled={meet.busy} onClick={connectToo}>
        Connect for special prices
      </button>
    ) : null;
  return (
    <>
      <ShopFrame
        bagKey={bagKey}
        keptKey={`business:${me?.tenant_id ?? ""}:${businessId}`}
        shop={{ data: shop, error: prices.error }}
        business={business}
        logo={logo}
        startItem={startItem}
        sub={
          connected ? (
            `${storefront ? "Their storefront prices" : "Your prices"}${today ? " · updated today" : ""}`
          ) : closed ? (
            NOT_TAKING
          ) : (
            <>
              Shop prices{about && <span className="shop-wide">. {about}</span>}
            </>
          )
        }
        under={about}
        backLabel={backLabel}
        next={`Their prices for these quantities. Next, the review: how each line is treated, ${connected ? "a note or an offer" : "a note"}, then Place order.`}
        bags={orders}
        trade={trade}
        onClose={onClose}
        onAsk={onAsk}
        onShare={storefront ? onShare : undefined}
        onCheckout={(lines) => setSheet({ review: true, qty: qtyOf(lines) })}
      />
      {sheet && (
        <OrderSheet
          link={link}
          business={business}
          start={{ qty: sheet.qty, review: sheet.review }}
          browse={!orders}
          opensChat={opensChat}
          onQty={sheet.review ? undefined : (qty) => putBag(linesOf(qty))}
          onPlaced={(words) => {
            placed.current = true;
            onPlaced?.(words);
          }}
          onClose={() => {
            setSheet(undefined);
            // Sent: the bag went with it, and its card is in the conversation.
            if (placed.current) {
              placed.current = false;
              emptyBag(bagKey);
              onClose();
            }
          }}
        />
      )}
      {/* Over the shop, which is over the page. */}
      {meet.node && <div className="shop-over">{meet.node}</div>}
    </>
  );
}
