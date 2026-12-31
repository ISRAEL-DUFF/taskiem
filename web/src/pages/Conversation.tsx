import type { ToolKey } from "../lib/tools";
import { SalesMenuLink, useMaySeeSales, useSalesNote } from "./Sales";
import { ReportSheet } from "./ReportSheet";
import { useSavedPicks } from "./SavedPicks";
import { shareQuestion } from "../lib/saved";
import { SavedCardView } from "./SavedCard";
import { SaveAsItem, useSaveAs } from "./SaveAs";
import { docMentions, refSources, type ChatRef } from "../lib/refs";
import { RefCard } from "./ChatRefCard";
import { BillCardPay } from "./BillPayNow";
import { AskHowSheet, OrderPayButtons, OrderPaySheet, confirmedOrder, confirmedWords, paysOnConfirm, type OrderToPay } from "./OrderPay";
import { cancelAndRefund, isMissingNews, laterIn, orderToBePaid, payBody, payChoice, refundOf, toPay, type PayHow } from "../lib/orderpay";
import { naira } from "../lib/invoices";
import { toast } from "../toast";
import { BillTransferLive } from "./PayByTransfer";
import { PayChip, PayFromMessages, PayListBar, PhotoAccountItems } from "./PayChip";
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { Link, useNavigate } from "react-router-dom";
import { del, get, post, put } from "../api";
import { useAuth } from "../auth";
import {
  attachmentLabel,
  cardHref,
  cardLine,
  cardSub,
  clock,
  dayLabel,
  fileSize,
  fileURL,
  isTransferPaid,
  merge,
  paperPDF,
  previewLine,
  quoteLine,
  receiptFacts,
  REACTIONS,
  reactionWords,
  toggleReaction,
  type Attachment,
  type Conversation,
  type DocCard,
  type LinkMessage,
  type LinkPreview,
  type Reaction,
  logoSrc,
} from "../lib/linkchat";
import { Icon, TaskiemMark } from "../icons";
import { MentionText } from "./Mentions";
import { meetPlaces, NOT_CONNECTED, NOT_TAKING, type Meet } from "../lib/meet";
import { MeetSlip, readFacts, useMeet, type MeetAct } from "./Meet";
import { ChatAvatar } from "./ChatAvatar";
import { ContactInfo } from "./ContactInfo";
import { ConfirmClaimSheet } from "./ConfirmClaim";
import { useConfirm } from "./ConfirmSheet";
import { DealActions, DealHistory } from "./ChatDeal";
import { useChatTools } from "../lib/useChatTools";
import { cardKicker, cardStatus, isDiary, stepsFor } from "../lib/cardframe";
import { DiaryLine, Sheet } from "../kit";
import {
  chime,
  isGoodMoment,
  isNews,
  primeSound,
  soundOn,
} from "../lib/moments";
import { LiveCard, liveMention, type Live } from "./ChatLiveCard";
import { formatPrice, thumb, type Catalogue } from "../lib/storefront";
import type { StockItem, StockView } from "../lib/stock";
import type { Purchase } from "../lib/purchases";
import type { TradeOrder } from "../lib/tradeorders";
import type { Service } from "../lib/bookings";
import {
  BUSINESS_FILES,
  ComposerView,
  useComposer,
  type Sending,
} from "./ChatComposer";
import type { OrderStart } from "./ChatBuyer";
import type { ExtraTile } from "./ChatTools";
import { InvoiceAdd } from "./ChatMoney";
import { priceWords, type PriceItem } from "../lib/pricelists";
import { firstUnread, startsRun } from "../lib/thread";
import { useThread } from "../lib/useThread";
import {
  actionError,
  asMessage,
  newClientId,
  type Outgoing,
} from "../lib/outbox";
import {
  discardOutgoing,
  onSent,
  retryOutgoing,
  sendOutgoing,
  updateOutgoing,
  useOutbox,
} from "../lib/outboxStore";
import { ThreadJump } from "./ThreadParts";
import { LinkCard as LinkPreviewCard } from "./ChatLinks";
import { ChatStream } from "./ChatStream";
import { ChatHead } from "./ChatHead";
import { ChatSearchPanel } from "./ChatSearch";
import { BubbleShell, CopyItem, EditedMark, EditItem, PopItem, Ticks } from "./BubbleShell";
import { canEdit, editTarget, lastEditable, saveEdit } from "../lib/edits";
import type { EditTarget } from "./ChatComposer";
import { ReadMore, useFold } from "./ReadMore";
import { useChatLive } from "./ChatLive";
import {
  linkedLine,
  headLine,
  type BusinessLink,
  type LinkCard,
  type LinkRole,
} from "../lib/links";
import { ErrorBox, fmtTime, Modal, useAction, useLoad } from "../ui";
import { BusinessShop } from "./BusinessShop";
import { ShareToPerson } from "./People";
import { PayDiaryState } from "./PayDiary";
import { FileCard } from "./ChatFiles";
import { frameOf } from "../lib/chatfiles";

// The conversation with a linked business (business links L3; §5.5): the
// stream of bubbles, theirs on the left and ours on the right, grouped by
// day, with the time and the ticks in the corner, quoted replies, and the
// documents between the two businesses as cards; the composer at the
// bottom. As WhatsApp works, deliberately (§5.5): a bubble's corner shows
// the clock, as WhatsApp's does, with the time in words on hover.

const EVERY_MS = 3000;
/** How long a saved star is held against copies read before it. */
const STAR_HOLD_MS = 15_000;
/** The six reactions, in words (for the screen reader and the tooltip). */
const REACTION_NAMES: Record<string, string> = {
  "👍": "thumbs up",
  "❤️": "heart",
  "😂": "laughing",
  "😮": "surprise",
  "😢": "sad",
  "🙏": "thanks",
};
/** A page of the conversation, as the API gives it. */
const PAGE = 50;

/** What can be attached: a photo or a PDF (a voice note is recorded). */

/** A payment they say they made outside Taskiem (invoices-and-money-log.md
 * §6.10), on our invoice's card: Confirm ₦N received (ConfirmClaim.tsx
 * asks how much, and which money it is) and I didn't get it (they are told in this chat; nothing
 * counted); once not received, It came after all: confirm. */
function ClaimActions({ card, other, onDone }: { card: DocCard; other: string; onDone: () => void }) {
  const { can } = useAuth();
  const act = useAction();
  const { confirm, node: confirmNode } = useConfirm();
  const [confirming, setConfirming] = useState(false);
  const claim = card.claim;
  if (!claim || claim.status === "confirmed" || !can("invoice.manage")) return null;
  const base = `/v1/invoices/${encodeURIComponent(card.id ?? card.reference)}/claims/${encodeURIComponent(claim.id)}`;
  const amount = formatPrice(claim.amount_kobo);
  const no = async () =>
    (await confirm({ title: `You didn't get ${amount}? ${other} is told in this chat; nothing is counted.`, ok: "Tell them" })) &&
    void act.run(
      async () => (
        await post(`${base}/decline`, {
          words: `We haven't received ${amount} for ${card.reference} yet. Please send the transfer receipt.`,
        }),
        onDone()
      ),
      `Told ${other}`,
    );
  return (
    <span className="row-actions" style={{ marginTop: 4 }} data-testid="claim-actions">
      {claim.status === "open" ? (
        <>
          <button type="button" className="small primary" disabled={act.busy} onClick={() => setConfirming(true)}>
            Confirm {amount} received<span className="sr-only"> for {card.reference}</span>
          </button>
          <button type="button" className="small" disabled={act.busy} onClick={() => void no()}>
            I didn&apos;t get it<span className="sr-only"> for {card.reference}</span>
          </button>
        </>
      ) : (
        <button type="button" className="small" disabled={act.busy} onClick={() => setConfirming(true)}>
          It came after all: confirm<span className="sr-only"> {amount} for {card.reference}</span>
        </button>
      )}
      {confirming && <ConfirmClaimSheet path={base} onClose={() => setConfirming(false)} onDone={onDone} />}
      {confirmNode}
      {!!act.error && <ErrorBox error={act.error} />}
    </span>
  );
}

/** What can be done from a card, while it is its document's newest:
 * accept or decline a new order, accept a change, say all came, settle a
 * query, pay a bill (§5.5). */
function CardActions({
  card,
  other,
  onDone,
  onOpenDoc,
  onAgain,
  onPay,
}: {
  card: DocCard;
  other: string;
  onDone: () => void;
  onOpenDoc?: (card: DocCard, from: DOMRect) => void;
  /** Order again: what an order not paid in time asked for, in a new one. */
  onAgain?: (card: DocCard) => Promise<void>;
  /** An order just confirmed, to pay: the conversation's sheet. */
  onPay?: (order: OrderToPay) => void;
}) {
  const { can } = useAuth();
  const act = useAction();
  const { confirm, node: confirmNode } = useConfirm();
  const id = encodeURIComponent(card.id ?? card.reference);
  const go = (path: string, done: string) =>
    void act.run(async () => (await post(path), onDone()), done);
  const who = <span className="sr-only"> {card.reference}</span>;
  let buttons: ReactNode = null;
  switch (`${card.doc}:${card.event}`) {
    // A deal (phase 7): the buyer's offer or counter at the seller, the
    // seller's counter at the buyer.
    case "order:offered":
    case "order:countered":
      return <DealActions card={card} side="seller" onDone={onDone} />;
    case "purchase:change":
      if (card.was_kobo !== undefined)
        return <DealActions card={card} side="buyer" onDone={onDone} />;
      break;
  }
  // A delivery of ours to make (docs/spec/chat-riders.md): each step from
  // the card, as the rider's WhatsApp button would take it.
  if (card.doc === "delivery" && can("storefront.manage|order.handle")) {
    const step = (s: string, done: string) => (
      <button
        type="button"
        className="small primary"
        disabled={act.busy}
        onClick={() => go(`/v1/trade-orders/${id}/${s}`, done)}
      >
        {done}
        {who}
      </button>
    );
    switch (card.event) {
      case "offered":
        buttons = (
          <>
            {step("accept", "Accept")}
            <button
              type="button"
              className="small"
              disabled={act.busy}
              onClick={() =>
                go(`/v1/trade-orders/${id}/cant`, `Passed on ${card.reference}`)
              }
            >
              Can&apos;t{who}
            </button>
          </>
        );
        break;
      case "accepted":
        buttons = step("picked_up", "Picked up");
        break;
      case "picked_up":
        buttons = step("arrived", "Arrived");
        break;
      case "arrived":
        buttons = step("delivered", "Delivered");
        break;
    }
  }
  // Our rider's delivery, done: our word pays the fee (phase 4), by bank
  // through the payout, or handed over in cash.
  if (
    card.doc === "dispatch" &&
    card.event === "delivered" &&
    can("storefront.manage")
  ) {
    const ref = encodeURIComponent(card.reference);
    buttons = (
      <>
        <button
          type="button"
          className="small primary"
          disabled={act.busy}
          onClick={() =>
            void act.run(
              async () => (
                await post(`/v1/storefront/orders/${ref}/confirm`, {}),
                onDone()
              ),
              `Confirmed ${card.reference}`,
            )
          }
        >
          Confirm, pay the fee{who}
        </button>
        <button
          type="button"
          className="small"
          disabled={act.busy}
          onClick={() =>
            void act.run(
              async () => (
                await post(`/v1/storefront/orders/${ref}/confirm`, {
                  how: "cash",
                }),
                onDone()
              ),
              `${card.reference} paid in cash`,
            )
          }
        >
          Paid in cash{who}
        </button>
      </>
    );
  }
  switch (`${card.doc}:${card.event}`) {
    case "order:ordered":
      if (can("storefront.manage|order.handle"))
        buttons = (
          <>
            <button
              type="button"
              className="small primary"
              disabled={act.busy}
              onClick={() =>
                go(
                  `/v1/trade-orders/${id}/accept`,
                  `${card.reference} accepted`,
                )
              }
            >
              Accept{who}
            </button>
            <button
              type="button"
              className="small"
              disabled={act.busy}
              onClick={async () =>
                (await confirm({
                  title: `Decline ${card.reference}?`,
                  ok: "Decline",
                  danger: true,
                })) &&
                go(
                  `/v1/trade-orders/${id}/decline`,
                  `${card.reference} declined`,
                )
              }
            >
              Decline{who}
            </button>
          </>
        );
      break;
    case "purchase:change":
      if (can("storefront.manage"))
        buttons = (
          <button
            type="button"
            className="small primary"
            disabled={act.busy}
            onClick={() =>
              go(`/v1/stock/purchases/${id}/accept-change`, "Change accepted")
            }
          >
            Accept the change{who}
          </button>
        );
      break;
    // An order they wrote for us (lib/orderpay.ts): confirmed, and paid, or
    // cancelled.
    case "purchase:proposed":
      if (can("storefront.manage"))
        buttons = <WroteButtons card={card} other={other} onDone={onDone} onPay={onPay} />;
      break;
    case "purchase:delivered":
      if (can("table.edit"))
        buttons = (
          <button
            type="button"
            className="small primary"
            disabled={act.busy}
            onClick={() =>
              go(
                `/v1/stock/purchases/${id}/all-came`,
                "Received, and your stock is up",
              )
            }
          >
            All came{who}
          </button>
        );
      break;
    // An order to be paid now (lib/orderpay.ts): the buyer pays once it is
    // accepted; the seller answers a cancel, and sees its refund through.
    case "purchase:accept":
    case "purchase:auto_accepted":
    case "purchase:change_accepted":
    case "purchase:confirmed":
      if (toPay(card.pay) && can("invoice.manage"))
        buttons = (
          <OrderPayButtons order={orderToPay(card, other)} onPaid={onDone} />
        );
      break;
    case "purchase:unpaid":
      if (onAgain && can("storefront.manage"))
        buttons = (
          <button
            type="button"
            className="small"
            disabled={act.busy}
            onClick={() => void act.run(() => onAgain(card), false)}
          >
            Order again{who}
          </button>
        );
      break;
    case "order:cancel_asked":
      if (card.pay?.paid_at && can("storefront.manage"))
        buttons = (
          <>
            <button
              type="button"
              className="small primary"
              disabled={act.busy}
              onClick={async () =>
                (await confirm(
                  cancelAndRefund(
                    card.reference,
                    other,
                    card.amount_kobo ?? 0,
                  ),
                )) &&
                go(
                  `/v1/trade-orders/${id}/cancel`,
                  `${card.reference} cancelled`,
                )
              }
            >
              Cancel and refund{who}
            </button>
            <button
              type="button"
              className="small"
              disabled={act.busy}
              onClick={() =>
                go(`/v1/trade-orders/${id}/keep`, "Kept, and they are told")
              }
            >
              Keep the order{who}
            </button>
          </>
        );
      break;
    case "order:refund_short":
      if (can("storefront.manage"))
        buttons = (
          <Link className="button small primary" to="/money/wallet?add=1">
            Add money{who}
          </Link>
        );
      break;
    case "order:refund_to_send":
      if (can("storefront.manage"))
        buttons = <RefundSentButton order={card.id ?? card.reference} reference={card.reference} buyer={other} onDone={onDone} />;
      break;
    case "invoice:queried":
      if (can("invoice.manage"))
        buttons = (
          <Link className="button small primary" to={cardHref(card)}>
            Settle the query{who}
          </Link>
        );
      break;
    case "bill:bill":
    case "bill:amended":
      if (can("invoice.manage"))
        // The bill read live: Pay from wallet beside Pay where the server
        // offers it; a payment under way in words, no Pay (BillPayNow.tsx).
        buttons = (
          <BillCardPay
            id={card.id ?? card.reference}
            reference={card.reference}
            pay={(primary) =>
              onOpenDoc ? (
                // Chat tools: the bill opens in place, Pay leads to their
                // checkout.
                <button
                  type="button"
                  className={primary ? "small primary" : "small"}
                  onClick={(e) =>
                    onOpenDoc(card, e.currentTarget.getBoundingClientRect())
                  }
                >
                  Pay
                  {card.amount_kobo !== undefined && card.event !== "amended"
                    ? ` ${formatPrice(card.amount_kobo)}`
                    : ""}
                  {who}
                </button>
              ) : (
                <Link
                  className={primary ? "button small primary" : "button small"}
                  to={cardHref(card)}
                >
                  Pay{who}
                </Link>
              )
            }
          />
        );
      break;
  }
  if (!buttons) return null;
  return (
    <span
      className="row-actions"
      style={{ marginTop: 4 }}
      data-testid="card-actions"
    >
      {buttons}
      {confirmNode}
      {!!act.error && <ErrorBox error={act.error} />}
    </span>
  );
}

/** A bill's newest card, once an account number was given for it: the
 * number as it is now, for those who may pay bills (the payments flow,
 * part 1). */
function ChatTransfer({ seller, reference }: { seller: string; reference: string }) {
  const { can } = useAuth();
  if (!can("invoice.manage")) return null;
  return <BillTransferLive seller={seller} reference={reference} />;
}

/** A message's photo, voice note or PDF: this business's own copy, from
 * the API (the console shows files from its own origin only). */
function AttachmentView({
  m,
  a,
  other,
}: {
  m: LinkMessage;
  a: Attachment;
  other: string;
}) {
  if (m.local) {
    // Still being sent: this device's own copy (a preview, or the name).
    if (a.kind === "photo" && m.localPreview)
      return (
        <span className="chat-photo">
          <img src={m.localPreview} alt="Your photo" />
        </span>
      );
    if (a.kind === "file") return <FileCard a={a} />;
    return (
      <span className="chat-file">
        <Icon name="file" />
        <span className="name">{attachmentLabel(a)}</span>
        <span className="hint">{fileSize(a.size)}</span>
      </span>
    );
  }
  const src = fileURL(m);
  if (a.kind === "photo") {
    // At its own proportions before it has loaded (§1.1).
    const frame = frameOf(a);
    return (
      <a href={src} target="_blank" rel="noopener" className="chat-photo">
        <img
          src={src}
          alt={m.mine ? "Your photo" : `Photo from ${other}`}
          loading="lazy"
          width={frame?.width}
          height={frame?.height}
        />
      </a>
    );
  }
  if (a.kind === "voice")
    return (
      <audio
        className="chat-voice"
        controls
        preload="none"
        src={src}
        aria-label={m.mine ? "Your voice note" : `Voice note from ${other}`}
      />
    );
  return (
    <FileCard
      a={a}
      src={src}
      who={m.mine ? "You" : m.sender_name ? `${m.sender_name}, ${other}` : other}
      at={m.created_at}
    />
  );
}

/** The photos, files and voice notes in the conversation (those loaded),
 * newest first: WhatsApp's "Media, links and docs". */
function MediaAndFiles({
  messages,
  other,
}: {
  messages: LinkMessage[];
  other: string;
}) {
  const [open, setOpen] = useState(false);
  const kept = messages.filter((m) => m.attachment).reverse();
  if (kept.length === 0) return null;
  // Closed: a strip of the latest pictures; open: every picture, voice note and file.
  const strip = kept.filter((m) => m.attachment?.kind === "photo").slice(0, 4);
  return (
    <section className="info-media" aria-label="Media and files">
      <button
        type="button"
        className="info-row"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
        data-testid="info-media"
      >
        <Icon name="image" />
        <span className="info-row-main">
          <span className="info-row-label">Media and files</span>
        </span>
        <span className="info-count">{kept.length}</span>
        <Icon name="chevron" className={open ? "turned" : undefined} />
      </button>
      {!open && strip.length > 0 && (
        <ul className="info-thumbs">
          {strip.map((m) => (
            <li key={m.id}>
              {m.attachment && (
                <AttachmentView m={m} a={m.attachment} other={other} />
              )}
            </li>
          ))}
        </ul>
      )}
      {open && (
        <ul className="info-media-all">
          {kept.map((m) => (
            <li key={m.id}>
              {m.attachment && (
                <AttachmentView m={m} a={m.attachment} other={other} />
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

/** Forward a message to other linked businesses (up to five), marked
 * Forwarded; a file goes as a copy into each one's own storage. */
function ForwardSheet({
  from,
  m,
  to,
  onClose,
  onSent,
}: {
  from: Conversation;
  m: LinkMessage;
  to: Conversation[];
  onClose: () => void;
  onSent: () => void;
}) {
  const [picked, setPicked] = useState<string[]>([]);
  const act = useAction();
  const toggle = (link: string) =>
    setPicked((cur) =>
      cur.includes(link)
        ? cur.filter((x) => x !== link)
        : cur.length < 5
          ? [...cur, link]
          : cur,
    );
  const send = () =>
    void act
      .run(
        async () => {
          await post(`/v1/link-chats/${from.link}/forward`, {
            message: m.id,
            to: picked,
          });
          onSent();
        },
        `Forwarded to ${picked.length === 1 ? (to.find((c) => c.link === picked[0])?.name ?? "1 chat") : `${picked.length} chats`}`,
      )
      .then((ok) => ok !== false && onClose());
  return (
    <Modal title="Forward to" onClose={onClose}>
      <p className="hint">“{previewLine(m, from.name)}”</p>
      <fieldset className="choice">
        <legend>Linked businesses (up to five)</legend>
        {to.map((c) => (
          <label key={c.link} className="inline">
            <input
              type="checkbox"
              checked={picked.includes(c.link)}
              onChange={() => toggle(c.link)}
            />
            {c.name}
          </label>
        ))}
      </fieldset>
      <ErrorBox error={act.error} />
      <div className="row-actions">
        <button
          type="button"
          className="primary"
          disabled={act.busy || picked.length === 0}
          onClick={send}
        >
          Forward
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </div>
    </Modal>
  );
}

/** When a message was sent and read, and who reacted (WhatsApp's "Message
 * info"): the times the two businesses' copies carry. */
function InfoSheet({
  m,
  other,
  onClose,
}: {
  m: LinkMessage;
  other: string;
  onClose: () => void;
}) {
  return (
    <Modal title="Message info" onClose={onClose}>
      <p className="hint" data-testid="info-what">
        “
        {m.kind === "card" && m.card
          ? cardLine(m.card, m.mine, other)
          : previewLine(m, other)}
        ”
      </p>
      <dl className="info-times" data-testid="chat-info-times">
        <dt>{m.mine ? "Sent" : "Received"}</dt>
        <dd>{fmtTime(m.created_at)}</dd>
        {m.mine ? (
          <>
            <dt>Read by {other}</dt>
            <dd>{m.read_at ? fmtTime(m.read_at) : "Not yet"}</dd>
          </>
        ) : (
          <>
            <dt>Read by you</dt>
            <dd>{m.read_at ? fmtTime(m.read_at) : "Not yet"}</dd>
          </>
        )}
      </dl>
      {m.reactions && m.reactions.length > 0 && (
        <>
          <h3 style={{ marginBottom: 4 }}>Reactions</h3>
          <ul className="info-reactions">
            {m.reactions.map((r) => (
              <li key={r.emoji}>{reactionWords(r)}</li>
            ))}
          </ul>
        </>
      )}
      <div className="row-actions">
        <button type="button" onClick={onClose}>
          Close
        </button>
      </div>
    </Modal>
  );
}

/** A link's card at the top of its bubble (chat-previews-and-editing.md
 * §2.1): the picture is this business's own copy, from Taskiem. */
function PreviewCard({ p, link, id }: { p: LinkPreview; link: string; id: string }) {
  return <LinkPreviewCard p={p} src={`/v1/link-chats/${encodeURIComponent(link)}/previews/${encodeURIComponent(id)}`} />;
}

function Bubble({
  m,
  other,
  onReply,
  canReply,
  latest = false,
  current,
  settled,
  onDone = () => undefined,
  onForward,
  onSaveAs,
  onSavePhoto,
  onHide,
  onEdit,
  onJump,
  flash = false,
  first = true,
  onReact,
  onStar,
  onInfo,
  onRetry,
  onDiscard,
  arrive = false,
  cheer = false,
  live,
  onOpenDoc,
  onAgain,
  onPay,
  refs,
}: {
  m: LinkMessage;
  other: string;
  onReply: (m: LinkMessage) => void;
  canReply: boolean;
  latest?: boolean;
  /** The newest card of the same document: where it is now. */
  current?: DocCard;
  /** A number given for a bill: the later card saying it was paid into. */
  settled?: DocCard;
  onDone?: () => void;
  onForward?: (m: LinkMessage) => void;
  /** Save as… on its words (saved objects S1, part 4). */
  onSaveAs?: (text: string) => void;
  /** Save the account on a photo (reading account details from photos):
   * given where the conversation fetches it. */
  onSavePhoto?: (url: string) => void;
  onHide?: (m: LinkMessage) => void;
  /** Edits one of ours (its words into the box). */
  onEdit?: (m: LinkMessage) => void;
  /** Goes to the message a quote quotes. */
  onJump?: (id: string) => void;
  /** Shown for a moment after a jump lands on it. */
  flash?: boolean;
  /** Starts a run of one sender's messages: it has the tail and the name. */
  first?: boolean;
  /** React to it with an emoji (the same one again takes the reaction back). */
  onReact?: (m: LinkMessage, emoji: string) => void;
  /** Star it, or take the star off. */
  onStar?: (m: LinkMessage) => void;
  /** Show when it was sent and read. */
  onInfo?: (m: LinkMessage) => void;
  /** Not sent: tries again, or gives up on the message. */
  onRetry?: (clientId: string) => void;
  onDiscard?: (clientId: string) => void;
  /** A card that just arrived: it slides in with a little bounce. */
  arrive?: boolean;
  /** A good moment: a short burst around it. */
  cheer?: boolean;
  /** Chat tools: a tagged product or service shows as a live card. */
  live?: Live;
  /** Chat tools: a card of our order or bill opens it in a sheet. */
  onOpenDoc?: (card: DocCard, from: DOMRect) => void;
  /** Order again, on an order not paid in time. */
  onAgain?: (card: DocCard) => Promise<void>;
  onPay?: (order: OrderToPay) => void;
  /** An invoice, bill or order the message names shows as a card, read
   * as this side has it (the conversation's link). */
  refs?: {
    link: string;
    openTool?: (k: ToolKey, from?: DOMRect, start?: { rowId?: string }) => void;
  };
}) {
  const card = m.kind === "card" ? m.card : undefined;
  const fold = useFold(m.body ?? "");
  const local = m.local;
  // A photo has Pay this account (from the other side, as the chip under
  // words is) and Save the account: fetched with the session, read on
  // this device.
  const photo = !card && !local && m.attachment?.kind === "photo" && !!onSavePhoto;
  const hasMenu =
    !local &&
    (!!(onReact || onStar || onInfo) ||
      canReply ||
      photo ||
      (!card && !!(onForward || onHide || m.body)));
  const mineEmoji = m.reactions?.find((r) => r.mine)?.emoji;
  const what = card
    ? cardLine(card, m.mine, other, { settled })
    : previewLine(m, other);
  // The time and ticks sit in the corner of the last line of text (the text
  // keeps room for them); with a photo only, a link preview or a card they
  // have a row of their own.
  const inline = !card && !!m.body && local !== "failed";
  return (
    <BubbleShell
      id={m.id}
      mine={m.mine}
      first={first}
      testid={card ? "chat-card" : "chat-message"}
      className={`${card ? "card-bubble" : ""}${arrive ? " tk-arrive" : ""}${flash ? " flash" : ""}${m.reactions?.length ? " has-reactions" : ""}${local === "failed" ? " failed" : ""}`.trim()}
      what={what}
      onReply={canReply ? () => onReply(m) : undefined}
      quickReact={!!onReact}
      menu={
        hasMenu
          ? (close, more) => ({
              onPick: onReact
                ? (e: string) => (close(), onReact(m, e))
                : undefined,
              reactions: onReact ? (
                <span
                  className="reaction-picker"
                  role="group"
                  aria-label="React"
                >
                  {REACTIONS.map((e) => (
                    <button
                      key={e}
                      type="button"
                      className="react-pick"
                      aria-pressed={mineEmoji === e}
                      aria-label={`React with ${REACTION_NAMES[e]}`}
                      title={REACTION_NAMES[e]}
                      onClick={() => (close(), onReact(m, e))}
                    >
                      {e}
                    </button>
                  ))}
                  <button
                    type="button"
                    className="react-pick react-more"
                    aria-label="More reactions"
                    title="More reactions"
                    onClick={more.pick}
                  >
                    <Icon name="plus" />
                  </button>
                </span>
              ) : undefined,
              actions: (
                <>
                  {onInfo && (
                    <PopItem icon="info" onClick={() => (close(), onInfo(m))}>
                      Message info
                    </PopItem>
                  )}
                  {canReply && (
                    <PopItem icon="reply" onClick={() => (close(), onReply(m))}>
                      Reply
                    </PopItem>
                  )}
                  {!card && m.body && <CopyItem text={m.body} />}
                  {onEdit && canEdit(m) && <EditItem onClick={() => (close(), onEdit(m))} />}
                  {!card && m.body && onSaveAs && <SaveAsItem text={m.body} onSave={onSaveAs} close={close} />}
                  {photo && onSavePhoto && (
                    <PhotoAccountItems
                      url={fileURL(m)}
                      message={m.id}
                      close={close}
                      saveAccount={onSavePhoto}
                      payable={!m.mine}
                    />
                  )}
                  {!card && onForward && (
                    <PopItem
                      icon="forward"
                      onClick={() => (close(), onForward(m))}
                    >
                      Forward
                    </PopItem>
                  )}
                  {onStar && (
                    <PopItem icon="star" onClick={() => (close(), onStar(m))}>
                      {m.starred ? "Unstar" : "Star"}
                    </PopItem>
                  )}
                  {!card && onHide && (
                    <>
                      <div className="pop-sep" role="separator" />
                      <PopItem
                        icon="trash"
                        danger
                        onClick={() => (close(), onHide(m))}
                      >
                        Delete for me
                      </PopItem>
                    </>
                  )}
                </>
              ),
            })
          : undefined
      }
      after={
        <>
          {local === "failed" && (
            <span
              className="chat-failed"
              role="alert"
              data-testid="chat-failed"
              title={`Not sent. ${m.localError ?? ""}`}
            >
              <span className="sr-only">Not sent. {m.localError}</span>
              <button
                type="button"
                className="fail-act"
                aria-label="Retry"
                title="Try again"
                onClick={() => onRetry?.(m.id.replace("local-", ""))}
              >
                <Icon name="retry" />
              </button>
              <button
                type="button"
                className="fail-act"
                aria-label="Delete"
                title="Delete"
                onClick={() => onDiscard?.(m.id.replace("local-", ""))}
              >
                <Icon name="trash" />
              </button>
            </span>
          )}
          <span className={`stamp${inline ? " inline" : ""}`}>
            {m.starred && (
              <span className="starred" role="img" aria-label="Starred">
                <Icon name="star" />
              </span>
            )}
            <EditedMark at={m.edited_at} />
            <time dateTime={m.created_at} title={fmtTime(m.created_at)}>
              {clock(m.created_at)}
            </time>
            {/* Our message is written in the other business's conversation in
            the same transaction it is sent, so it is delivered as soon as
            it is here: two ticks, coloured once they have read it. */}
            {local === "sending" && (
              <span className="ticks pending" role="img" aria-label="Sending">
                <Icon name="clock" />
              </span>
            )}
            {local === "failed" && (
              <span className="ticks failed" role="img" aria-label="Not sent">
                <span aria-hidden="true">!</span>
              </span>
            )}
            {m.mine && !card && !local && <Ticks read={!!m.read_at} />}
          </span>
          {m.reactions && m.reactions.length > 0 && !local && (
            <span className="reactions" role="group" aria-label="Reactions">
              {m.reactions.map((r) => (
                <button
                  key={r.emoji}
                  type="button"
                  className="reaction-chip"
                  aria-pressed={!!r.mine}
                  aria-label={`${reactionWords(r)}. ${r.mine ? "Tap to take yours back." : "Tap to react the same."}`}
                  title={reactionWords(r)}
                  disabled={!onReact}
                  onClick={() => onReact?.(m, r.emoji)}
                >
                  <span aria-hidden="true">{r.emoji}</span>
                  {r.count > 1 && (
                    <span className="count" aria-hidden="true">
                      {r.count}
                    </span>
                  )}
                </button>
              ))}
            </span>
          )}{" "}
        </>
      }
    >
      {/* The boards draw no sender's name in a business's conversation;
          it is still said to a screen reader. */}
      {first && !m.mine && !card && m.sender_name && (
        <span className="sr-only">{m.sender_name}: </span>
      )}
      {m.forwarded && (
        <span className="forwarded" data-testid="chat-forwarded">
          Forwarded
        </span>
      )}
      {m.reply && onJump && (
        <button
          type="button"
          className="quote quote-btn"
          data-testid="chat-quote"
          title="Go to the message"
          onClick={() => onJump(m.reply?.pair_id ?? "")}
        >
          <span className="quote-who">{m.reply.mine ? "You" : other}</span>
          <span className="quote-text">
            {quoteLine(m.reply, other)}
          </span>
        </button>
      )}
      {m.reply && !onJump && (
        <span className="quote" data-testid="chat-quote">
          <span className="quote-who">{m.reply.mine ? "You" : other}</span>
          <span className="quote-text">
            {quoteLine(m.reply, other)}
          </span>
        </span>
      )}
      {cheer && <span className="tk-cheer" aria-hidden="true" />}
      {card ? (
        <CardFrame
          card={card}
          now={current}
          title={what}
          other={other}
        >
          {card.doc === "receipt" || card.doc === "credit" ? (
            <PaperLinks card={card} mine={m.mine} chat={m.link} />
          ) : onOpenDoc && (card.doc === "purchase" || card.doc === "bill") ? (
            <button
              type="button"
              className="button small view"
              onClick={(e) =>
                onOpenDoc(
                  card,
                  e.currentTarget
                    .closest(".tk-chatcard")
                    ?.getBoundingClientRect() ??
                    e.currentTarget.getBoundingClientRect(),
                )
              }
            >
              {card.doc !== "purchase"
                ? "View invoice"
                : card.event === "refunded"
                  ? "View refund"
                  : "View order"}
              <span className="sr-only"> {card.reference}</span>
            </button>
          ) : (
            <Link to={cardHref(card)} className="button small view">
              {card.doc === "delivery" || card.doc === "dispatch"
                ? "View delivery"
                : card.doc === "order" || card.doc === "purchase"
                  ? card.event === "refunded"
                    ? "View refund"
                    : "View order"
                  : "View invoice"}
              <span className="sr-only"> {card.reference}</span>
            </Link>
          )}
          {card.claim ? (
            !m.mine && <ClaimActions card={card} other={other} onDone={onDone} />
          ) : (
            latest &&
            (!m.mine ||
              card.doc === "delivery" ||
              card.doc === "dispatch" ||
              card.event === "refund_short" ||
              card.event === "refund_to_send" ||
              (card.doc === "purchase" && (card.event === "change_accepted" || card.event === "confirmed"))) && (
              <CardActions
                card={card}
                other={other}
                onDone={onDone}
                onOpenDoc={onOpenDoc}
                onAgain={onAgain}
                onPay={onPay}
              />
            )
          )}
        </CardFrame>
      ) : null}
      {card && latest && card.doc === "bill" && card.event === "transfer" && (
        <ChatTransfer seller={other} reference={card.reference} />
      )}
      {card ? null : (
        <>
          {m.attachment && (
            <AttachmentView m={m} a={m.attachment} other={other} />
          )}
          {live && liveMention(m.mentions) && (
            <LiveCard
              m={
                liveMention(m.mentions) as NonNullable<
                  ReturnType<typeof liveMention>
                >
              }
              live={live}
            />
          )}
          {m.preview && !local && <PreviewCard p={m.preview} link={m.link} id={m.id} />}
          {m.body && (
            <span className="text">
              <MentionText text={fold.shown} mentions={m.mentions} />
              {fold.folded && <ReadMore onClick={fold.more} />}
              {inline && (
                <span
                  className={`stamp-gap${m.mine ? " mine" : ""}${m.edited_at ? " edited" : ""}`}
                  aria-hidden="true"
                />
              )}
            </span>
          )}
          {!m.mine && !local && m.body && <PayChip text={m.body} message={m.id} />}
          {refs &&
            docMentions(m.mentions).map((x) => (
              <RefCard
                key={`${x.kind}:${x.name}`}
                url={`/v1/link-chats/${encodeURIComponent(refs.link)}/card?kind=${x.kind}&name=${encodeURIComponent(x.name)}`}
                openTool={refs.openTool}
              />
            ))}
          {(m.mentions ?? []).map((x) =>
            x.kind === "saved" && x.saved ? <SavedCardView key={`saved:${x.name}`} card={x.saved} mine={m.mine} saveTo="business" /> : null,
          )}
        </>
      )}
    </BubbleShell>
  );
}

/** A refund the seller sends itself (no wallet to wallet way): said sent. */
function RefundSentButton({
  order,
  reference,
  buyer,
  onDone,
}: {
  order: string;
  reference: string;
  buyer: string;
  onDone: () => void;
}) {
  const act = useAction();
  const { confirm, node } = useConfirm();
  return (
    <>
      <button
        type="button"
        className="small primary"
        disabled={act.busy}
        onClick={async () =>
          (await confirm({
            title: `Is ${buyer}'s money sent?`,
            body: `They are told the money for ${reference} is on its way to them.`,
            ok: "Yes, it is sent",
          })) &&
          void act.run(async () => {
            const o = await get<{ order: TradeOrder }>(
              `/v1/trade-orders/${encodeURIComponent(order)}`,
            );
            await post(
              `/v1/storefront/orders/${encodeURIComponent(o.order.order_reference)}/refunded`,
              {},
            );
            onDone();
          }, `${buyer} is told`)
        }
      >
        Mark it sent<span className="sr-only"> {reference}</span>
      </button>
      {!!act.error && <ErrorBox error={act.error} />}
      {node}
    </>
  );
}

/** What the pay sheet pays, from the accepted order's card. */
const orderToPay = (card: DocCard, seller: string): OrderToPay => ({
  id: card.id ?? card.reference,
  reference: card.reference,
  seller,
  amount_kobo: card.amount_kobo ?? 0,
  by: card.pay?.by,
  bill: card.pay?.bill,
});

/** What an order the seller wrote for us is answered with, on its card:
 * Cancel, or Confirm and pay, each line kept as it was the last time (or as
 * suggested; its page changes that). */
function WroteButtons({ card, other, onDone, onPay }: { card: DocCard; other: string; onDone: () => void; onPay?: (order: OrderToPay) => void }) {
  const { can } = useAuth();
  const mayPay = can("invoice.manage");
  const act = useAction();
  const { confirm, node } = useConfirm();
  const [ask, setAsk] = useState<Purchase>();
  const path = `/v1/stock/purchases/${encodeURIComponent(card.id ?? card.reference)}`;
  const later = card.later && !card.later.not_given;
  const send = (p: Purchase, how: PayHow) =>
    act.run(async () => {
      const { purchase: now } = await post<{ purchase: Purchase }>(`${path}/confirm-proposed`, payBody(p.pay_ways, how));
      // The sheet is the conversation's: this card is an older one now.
      if (orderToBePaid(now) && mayPay && onPay) onPay(confirmedOrder(now));
      else toast(confirmedWords(now, mayPay));
      onDone();
    }, false);
  const start = () =>
    act.run(async () => {
      const { purchase: p } = await get<{ purchase: Purchase }>(path);
      if (p.status !== "drafted" || p.seller_status !== "proposed") {
        toast(`${p.reference} is answered already.`);
        return onDone();
      }
      if (payChoice(p.pay_ways)) return setAsk(p);
      const w = p.pay_ways;
      // Paying asks for itself; with nothing to pay here, this does.
      if (!paysOnConfirm(w, "now", mayPay)) {
        const how = w?.now
          ? "Someone who can pay is asked to. An order not paid in a day cancels itself."
          : w?.later
            ? `You pay ${laterIn(w.later.terms_days)}.`
            : `${p.supplier} is told.`;
        if (!(await confirm({ title: `Confirm ${p.reference}?`, body: `${naira(p.total_kobo)} to ${p.supplier}. ${how}`, ok: "Confirm", cancel: "Not now" }))) return;
      }
      await send(p, "now");
    }, false);
  const who = <span className="sr-only"> {card.reference}</span>;
  return (
    <>
      <button
        type="button"
        className="small"
        disabled={act.busy}
        onClick={async () =>
          (await confirm({ title: `Cancel ${card.reference}?`, body: `${other} is told.`, ok: "Cancel the order", cancel: "Keep it", danger: true })) &&
          void act.run(async () => (await post(`${path}/cancel`), onDone()), `${card.reference} cancelled`)
        }
      >
        Cancel{who}
      </button>
      <button type="button" className="small primary" disabled={act.busy} onClick={() => void start()} data-testid="card-confirm">
        {card.pay && !later && mayPay ? "Confirm and pay" : "Confirm"}
        {who}
      </button>
      {node}
      {ask && (
        <AskHowSheet
          title={`Confirm ${ask.reference}`}
          ok="Confirm"
          purchase={ask}
          confirming
          onClose={() => setAsk(undefined)}
          onPick={(how) => {
            setAsk(undefined);
            void send(ask, how);
          }}
        />
      )}
    </>
  );
}

/** A receipt's or credit note's card (invoices-and-money-log.md §6.7):
 * what it was for and how it was paid, its check page, and its PDF: the
 * seller's own, or the buyer's copy through the link. */
function PaperLinks({ card, mine, chat }: { card: DocCard; mine: boolean; chat: string }) {
  const r = card.receipt;
  const c = card.credit;
  const facts = r ? receiptFacts(r) : c ? `For ${c.invoice_number}` : "";
  const link = r?.link ?? c?.link;
  const pdf = paperPDF(card, mine, chat);
  return (
    <>
      {facts && (
        <span className="tk-chatcard-sub" data-testid="paper-facts">
          {facts}
        </span>
      )}
      {link && (
        <a className="button small view" href={link} target="_blank" rel="noopener noreferrer">
          {r ? "View receipt" : "View credit note"}
          <span className="sr-only"> {card.reference}</span>
        </a>
      )}
      {pdf && (
        <a className="button small" href={pdf} target="_blank" rel="noopener noreferrer">
          Download PDF<span className="sr-only"> {card.reference}</span>
        </a>
      )}
    </>
  );
}

/** The card frame (chat-tools.md §3): the document's kind and reference,
 * its state as a pill, what it is, an order's progress, and its buttons. */
function CardFrame({
  card,
  now,
  title,
  other,
  children,
}: {
  card: DocCard;
  /** The document's newest card, when this one is older: its status shows. */
  now?: DocCard;
  title: string;
  other: string;
  children: ReactNode;
}) {
  const st = cardStatus(now ?? card);
  const steps = st.steps ?? stepsFor(card);
  const sub = cardSub(card, undefined, other, now);
  // Where an order's money is belongs to the card that tells of it: the
  // cards before it say only that it is cancelled or refunded.
  const going =
    st.step !== undefined && !(now && refundOf(now) && !refundOf(now)?.missing && !refundOf(card));
  return (
    <article className="tk-chatcard" aria-label={cardKicker(card)}>
      <span className="tk-chatcard-top">
        <span className="tk-kicker">{cardKicker(card)}</span>
        <span className={`tk-pill ${st.tone}`}>{st.word}</span>
      </span>
      <span className="card-title">{title}</span>
      {sub && <span className="tk-chatcard-sub">{sub}</span>}
      {card.deal && <DealHistory card={card} />}
      {going && st.step !== undefined && (
        <span className="tk-progress">
          <span
            className="tk-progress-bar"
            role="img"
            aria-label={`${steps[st.step]}: step ${st.step + 1} of ${steps.length}`}
          >
            {steps.map((w, i) => (
              <span key={w} className={i <= (st.step ?? -1) ? "done" : ""} />
            ))}
          </span>
          <span className="tk-progress-words" aria-hidden="true">
            {steps.map((w, i) => (
              <span key={w} className={i === st.step ? "now" : ""}>
                {w}
              </span>
            ))}
          </span>
        </span>
      )}
      <span className="tk-chatcard-actions">{children}</span>
    </article>
  );
}

/** Diary lines (chat-tools.md §3): changes we made ourselves, told as
 * lines; several made close together are one line, the newest, under
 * which the earlier ones unfold. */
/** What Taskiem answered a "@Taskiem" typed in this conversation, kept on
 * our side only (the business never sees it): the words asked, the
 * answer, and the way to the Taskiem chat. */
function TaskiemNote({ m }: { m: LinkMessage }) {
  const asked = (m.asked ?? "").replace(/(^|\s)@taskiem\b[,:]?\s*/i, "$1").trim();
  return (
    <div className="tk-taskiem-note" data-testid="taskiem-note" data-msg={m.id}>
      <div className="tk-taskiem-note-head">
        <span className="tk-taskiem-note-mark" aria-hidden="true">
          <TaskiemMark />
        </span>
        <span className="tk-taskiem-note-who">Taskiem · only you see this</span>
        <span className="tk-taskiem-note-when">{fmtTime(m.created_at)}</span>
      </div>
      {asked && <p className="tk-taskiem-note-asked">You asked: {asked}</p>}
      <p className="tk-taskiem-note-answer">{m.body}</p>
      <Link className="tk-taskiem-note-open" to="/chat?with=taskiem">
        Open Taskiem chat
      </Link>
    </div>
  );
}

function DiaryRun({
  run,
  other,
  fresh,
}: {
  run: LinkMessage[];
  other: string;
  /** Arrived while the conversation is open: it lands, lit in lime. */
  fresh: (m: LinkMessage) => boolean;
}) {
  const [open, setOpen] = useState(false);
  // The newest change shows; the ones before it fold under it.
  const lead = run[run.length - 1];
  if (!lead) return null;
  const rest = run.slice(0, -1);
  const line = (m: LinkMessage, more?: ReactNode) =>
    (m.card || m.kind === "diary") && (
      <DiaryLine
        key={m.id}
        msg={m.id}
        to={m.card ? cardHref(m.card) : undefined}
        fresh={fresh(m)}
        more={more}
        time={clock(m.created_at)}
        when={
          <time dateTime={m.created_at} title={fmtTime(m.created_at)}>
            You, {clock(m.created_at)}
          </time>
        }
      >
        {m.card ? (
          <>
            {cardLine(m.card, true, other)}
            {cardSub(m.card, undefined, other) && (
              <span className="tk-diary-sub">
                {" "}
                {cardSub(m.card, undefined, other)}
              </span>
            )}
          </>
        ) : m.payment || m.batch ? (
          <>
            {m.body ?? ""}
            <PayDiaryState payment={m.payment} batch={m.batch} />
          </>
        ) : (
          (m.body ?? "")
        )}
      </DiaryLine>
    );
  return (
    <>
      {open && rest.map((m) => line(m))}
      {line(
        lead,
        rest.length > 0 && (
          <button
            type="button"
            className="tk-diary-more"
            aria-expanded={open}
            onClick={() => setOpen(!open)}
          >
            {open
              ? "Fold"
              : `and ${rest.length} earlier ${rest.length === 1 ? "change" : "changes"}`}
          </button>
        ),
      )}
    </>
  );
}

/** Diary lines made within this long of each other are one line. */
const DIARY_RUN_MS = 5 * 60_000;

/** One conversation: its stream, following it while open, and the
 * composer. */
export function ConversationPane({
  conv,
  onBack,
  onChanged,
  onLinks,
  onStarred,
  others = [],
  roles = {},
  link,
  onEndLink,
  focus,
}: {
  conv: Conversation;
  onBack: () => void;
  onChanged: () => void;
  /** The links themselves changed (an ask to connect made or answered). */
  onLinks?: () => void;
  /** A star was put on or taken off, and the server has saved it. */
  onStarred?: () => void;
  /** How we trade with each linked business, by link (the picker's lines). */
  roles?: Record<string, LinkRole>;
  /** The link with this business, for the contact panel. */
  link?: BusinessLink;
  /** Ends the link (only for a member who may manage links). */
  onEndLink?: (l: BusinessLink) => void;
  /** A message to open the conversation at (a search result). */
  focus?: string;
  /** The other conversations, to forward to. */
  others?: Conversation[];
}) {
  const { can } = useAuth();
  const write = can("chat.trade") && conv.state === "active";
  const [reporting, setReporting] = useState(false);
  const unconnected = conv.connected === false;
  // The ⋯ menu's Sales and its note ("2 sales · 3 purchases" both ways).
  const salesOn = useMaySeeSales("link");
  const salesNote = useSalesNote({ kind: "link", id: conv.link }, link?.role === "both", salesOn && !!link);
  const [messages, setMessages] = useState<LinkMessage[]>();
  const editRef = useRef<(t: EditTarget, text: string) => void>(undefined);
  // Stars being saved: a copy of a message read before the star was saved
  // (the live stream's look after a read mark, a refresh on its way) must
  // not take the star back off. Held until the server's copy agrees, and
  // for at most STAR_HOLD_MS once saved (a change from elsewhere then wins).
  const starring = useRef(new Map<string, { on: boolean; savedAt?: number }>());
  const keepStars = useCallback((list: LinkMessage[]) => {
    if (starring.current.size === 0) return list;
    return list.map((m) => {
      const s = starring.current.get(m.id);
      if (!s) return m;
      const agrees = !!m.starred === s.on;
      if (
        s.savedAt !== undefined &&
        (agrees || Date.now() - s.savedAt > STAR_HOLD_MS)
      ) {
        starring.current.delete(m.id);
        return m;
      }
      return agrees ? m : { ...m, starred: s.on };
    });
  }, []);
  const [typing, setTyping] = useState(false);
  const [infoOpen, setInfoOpen] = useState(false);
  // Invoice them, from the tools (business-chat-tools.md §3).
  const [invoicing, setInvoicing] = useState(false);
  // Their shop (BusinessShop.tsx), over the conversation; at an item a card named.
  const [shopAt, setShopAt] = useState<{ item?: string }>();
  const [sharing, setSharing] = useState<{ id: string; name: string }>();
  const navigate = useNavigate();
  const openOrder = useRef<(start: OrderStart) => void>(() => {});
  const logo = conv.logo ? logoSrc(conv.business) : undefined;
  // The business's card (area, what it sells), as its public page shows
  // it: found by the same search, so only a business that lets others find
  // it has one.
  const [card, setCard] = useState<LinkCard>();
  useEffect(() => {
    if (!infoOpen || card) return;
    let live = true;
    get<{ results: LinkCard[] }>(
      `/v1/links/search?q=${encodeURIComponent(conv.name)}`,
    ).then(
      (r) =>
        live && setCard(r.results.find((c) => c.business === conv.business)),
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [infoOpen, card, conv.name, conv.business]);
  useEffect(() => {
    if (!infoOpen) return;
    const esc = (e: KeyboardEvent) => e.key === "Escape" && setInfoOpen(false);
    document.addEventListener("keydown", esc);
    return () => document.removeEventListener("keydown", esc);
  }, [infoOpen]);
  const [forwarding, setForwarding] = useState<LinkMessage>();
  const typedAt = useRef(0);
  const [error, setError] = useState<unknown>();
  const chatTools = useChatTools();
  // A diary line kept: what is newer is pulled in (set once pull exists).
  const afterDiary = useRef<() => void>(() => undefined);
  const priced = useLoad(
    () =>
      get<{ items: PriceItem[]; whose?: "ours" | "theirs" }>(
        `/v1/link-chats/${conv.link}/items`,
      ).catch(() => ({ items: [] as PriceItem[], whose: undefined })),
    // Connected, their own prices take the place of the shop's.
    [conv.link, conv.connected],
  );
  const items = { data: priced.data?.items };
  // What "/invoice" and "/order" offer: what is between us and them only.
  const shared = useLoad(
    () =>
      get<{ refs: ChatRef[] }>(
        `/v1/link-chats/${encodeURIComponent(conv.link)}/refs`,
      ).then(
        (r) => refSources(r.refs ?? []),
        () => refSources([]),
      ),
    [conv.link],
  );
  // Live cards read our own stock, and the picker offers our own services
  // (chat tools; each only to those who may see it).
  const ownStock = useLoad(
    () =>
      chatTools && can("table.read")
        ? get<StockView>("/v1/stock").then(
            (r) => r.items,
            () => [] as StockItem[],
          )
        : Promise.resolve([] as StockItem[]),
    [chatTools],
  );
  const ownServices = useLoad(
    () =>
      chatTools && can("storefront.manage")
        ? get<{ items: Service[] }>("/v1/storefront/services").then(
            (r) => r.items.filter((x) => x.available),
            () => [] as Service[],
          )
        : Promise.resolve([] as Service[]),
    [chatTools],
  );
  // Our own products' photos, for cards of our own items.
  const ownPhotos = useLoad(
    () =>
      chatTools && can("storefront.manage") && priced.data?.whose === "ours"
        ? get<Catalogue>("/v1/storefront/catalogue").then(
            (r) =>
              Object.fromEntries(
                r.items
                  .map((it) => [it.id, thumb(it.photo)])
                  .filter((x): x is [string, string] => !!x[1]),
              ),
            () => ({}) as Record<string, string>,
          )
        : Promise.resolve({} as Record<string, string>),
    [chatTools, priced.data?.whose],
  );
  // We buy from them: the Order sheet (drafting needs table.edit; sending
  // and the supplier, storefront.manage), and our orders and bills with them.
  const supplies =
    chatTools &&
    priced.data?.whose === "theirs" &&
    can("table.edit") &&
    can("storefront.manage");
  // They sell to us (a price list or their storefront): their shop applies.
  const sells =
    chatTools &&
    priced.data?.whose === "theirs" &&
    (priced.data?.items.length ?? 0) > 0;
  const liveNow: Live = {
    photos: ownPhotos.data,
    items: priced.data?.items ?? [],
    whose: priced.data?.whose ?? "",
    stock: ownStock.data ?? [],
    link: conv.link,
    // Their shop, at the item (to look around without leave to order).
    onOrder: sells ? (itemId) => setShopAt({ item: itemId }) : undefined,
  };
  const openDoc = (card: DocCard, from: DOMRect) =>
    c.openTool(card.doc === "purchase" ? "purchases" : "bills", from, {
      rowId: card.id,
    });
  const orderAgain = async (card: DocCard) =>
    openOrder.current({
      last: (
        await get<{ purchase: Purchase }>(
          `/v1/stock/purchases/${encodeURIComponent(card.id ?? card.reference)}`,
        )
      ).purchase,
    });
  const priceItems = (items.data ?? [])
    .filter((it) => it.available)
    .map((it) => ({
      kind: "item" as const,
      id: it.item_id,
      name: it.name,
      sub: priceWords(it),
      category: it.category,
      words: it.description,
    }));
  // What "#" and "/product" tag: theirs, with chat tools (§4); without, the
  // list between us as before.
  const tagItems =
    chatTools && priced.data?.whose !== "theirs" ? [] : priceItems;
  // Ours, about them (§3): what is owed each way, an invoice to them, an
  // offer on their items. The rest of ours is in the Taskiem chat.
  const businessTiles: ExtraTile[] = chatTools
    ? [
        ...(supplies && !unconnected
          ? [
              {
                key: "offer",
                title: "Make an offer",
                icon: "tag",
                line: "Your price for an order",
                onPick: () => openOrder.current({ offer: true }),
              },
            ]
          : []),
        ...(can("invoice.manage")
          ? [
              {
                key: "invoice-them",
                title: "Invoice them",
                icon: "invoices",
                line: `A new invoice to ${conv.name}`,
                onPick: () => setInvoicing(true),
              },
            ]
          : []),
        ...(can("invoice.read") && !unconnected
          ? [
              {
                key: "statement",
                title: "Statement",
                icon: "money",
                line: "What is owed each way",
                onPick: () =>
                  navigate(`/links/${encodeURIComponent(conv.link)}/statement`),
              },
            ]
          : []),
      ]
    : [];
  // Saved things by @name (saved objects S1): a text's words into the box;
  // the rest named as tags, each shared as a card with the message.
  const savedTexts = useSavedPicks("share");
  const c = useComposer<LinkMessage>({
    onEdit: (t, text) => editRef.current?.(t, text),
    lastEditable: () => (write ? lastEditable(messages) : undefined),
    draftKey: conv.link,
    rules: BUSINESS_FILES,
    enabled: write,
    linkChat: `link:${conv.link}`,
    sources: {
      // With chat tools, the business we are talking to is not offered:
      // it gets the message already.
      "@": others
        .filter(
          (o) =>
            o.state === "active" &&
            !(chatTools && (o.link === conv.link || !can("chat.trade"))),
        )
        .map((o) => ({
          kind: "business" as const,
          id: o.link,
          name: o.name,
          sub: chatTools
            ? o.connected === false
              ? NOT_CONNECTED
              : linkedLine(roles[o.link])
            : undefined,
        })),
      // Our own services are not offered in a business's conversation
      // with chat tools: what we offer them goes by Share my prices and
      // Make an offer (business-chat-tools.md §4).
      services: (chatTools ? [] : (ownServices.data ?? [])).map((x) => ({
        kind: "service" as const,
        id: x.id,
        name: x.name,
        sub: [
          x.price_kobo != null ? formatPrice(x.price_kobo) : "Price on the day",
          x.duration_minutes ? `${x.duration_minutes} min` : "",
        ]
          .filter(Boolean)
          .join(" · "),
      })),
      // Theirs, with chat tools (§4); without, the list between us as before.
      "#": tagItems,
      // "/product" is "#"'s items; a customer is never named to another
      // business.
      refs: { ...shared.data, product: tagItems },
      // A category opens where it can be seen: their list, to order from
      // (supplies), or our own products (table.read); otherwise none is
      // offered, as a tap would open nothing of theirs.
      categories:
        (priced.data?.whose === "theirs" && supplies) ||
        (priced.data?.whose === "ours" && can("table.read"))
          ? undefined
          : [],
      // Saved texts (saved objects S1): their words into the box.
      saved: savedTexts.saved, savedComplete: savedTexts.complete, wantSaved: savedTexts.want, savedAsTags: true,
      saveNamed: (name) => saveAs.named(name),
    },
    replyLine: (r) => previewLine(r, conv.name),
    closes: [infoOpen, !!forwarding],
    grouped: chatTools ? { taskiem: true } : undefined,
    tools: chatTools,
    diaryWhere: conv.link,
    extras: chatTools ? businessTiles : undefined,
    onDiary: () => afterDiary.current(),
    onShop: chatTools ? () => setShopAt({}) : undefined,
    scope: chatTools
      ? { link: conv.link, name: conv.name, supplies: !!supplies }
      : undefined,
    // We are typing: the other side's typing line, told at most every 3 s.
    onType: (v) => {
      // "/pro" opens the tools and "@Taskiem" asks Taskiem: neither reaches
      // them, so they are not told we are typing.
      if ((chatTools && /^\//.test(v)) || /(^|[\s,(])@taskiem\b/i.test(v)) return;
      const now = Date.now();
      if (v.trim() && now - typedAt.current > 3000) {
        typedAt.current = now;
        post(`${path}/typing`).catch(() => undefined);
      }
    },
    onSend: (s) => void shareThenSend(s),
  });
  openOrder.current = (start) =>
    c.openTool("order", undefined, { order: start });
  const { setReply } = c;
  const [searchOpen, setSearchOpen] = useState(false);
  const searchButton = useRef<HTMLButtonElement>(null);
  const act = useAction();
  const path = `/v1/link-chats/${conv.link}`;
  // An edit saved (chat-previews-and-editing.md §3.2).
  editRef.current = (t, text) =>
    void saveEdit({
      url: `${path}/messages/${t.id}`,
      t,
      text,
      set: setMessages,
      unwrap: (r) => (r as { message: LinkMessage }).message,
      keepWords: c.keepWords,
      reload: () => onChanged(),
    });
  // The thread's scrolling, as WhatsApp Web's: older messages load as the
  // reader nears the top; the view follows new messages only while the
  // reader is at the bottom; "N unread messages" marks where they begin;
  // a quote, or a search result, jumps to its message.
  const loadingOlder = useRef(false);
  const loadOlderRef = useRef<() => void>(() => undefined);
  const olderCb = useCallback(() => loadOlderRef.current(), []);
  const [hasOlder, setHasOlder] = useState(false);
  const [detached, setDetached] = useState(false); // not at the newest page
  const [unread, setUnread] = useState<{ id: string; count: number }>();
  // Messages being sent, shown at the end of the thread until the server has
  // them (lib/outbox.ts).
  const outbox = useOutbox(conv.link);
  const outgoing = useMemo(
    () => outbox.map((o) => asMessage(o, conv.link)),
    [outbox, conv.link],
  );
  const threadItems = useMemo(
    () => (messages ? [...messages, ...(detached ? [] : outgoing)] : undefined),
    [messages, outgoing, detached],
  );
  const thread = useThread({
    items: threadItems,
    isMine: (m) => m.mine,
    hasOlder,
    loadOlder: olderCb,
  });
  const { stream, flashId } = thread;
  const last = messages?.[messages.length - 1]?.created_at;

  // What is newer, every few seconds (while the newest page is the one
  // shown); read while seen.
  const markRead = useCallback(
    async (list: LinkMessage[]) => {
      if (
        list.some((m) => !m.mine && !m.read_at) &&
        document.visibilityState === "visible"
      )
        await post(`${path}/read`).then(onChanged, () => undefined);
    },
    [path, onChanged],
  );
  const pull = useCallback(
    async (after?: string) => {
      const out = await get<{ messages: LinkMessage[]; typing?: boolean }>(
        `${path}/messages${after ? `?after=${encodeURIComponent(after)}` : ""}`,
      );
      setTyping(!!out.typing);
      if (after && out.messages.length === 0) return;
      setMessages((cur) => merge(cur ?? [], keepStars(out.messages)));
      await markRead(out.messages);
      // A full page: there may be more after it (the reader was away).
      const newest = out.messages[out.messages.length - 1];
      if (after && out.messages.length >= PAGE && newest)
        await pull(newest.created_at);
    },
    [path, markRead, keepStars],
  );
  afterDiary.current = () => void pull(last).catch(setError);

  // Open at the newest page (the first unread is marked), or, from a
  // search result or a quote, at that message.
  const openNewest = useCallback(async () => {
    const out = await get<{ messages: LinkMessage[]; typing?: boolean }>(
      `${path}/messages`,
    );
    setTyping(!!out.typing);
    thread.reset();
    setDetached(false);
    setHasOlder(out.messages.length >= PAGE);
    setUnread(firstUnread(out.messages));
    setMessages(keepStars(out.messages));
    await markRead(out.messages);
  }, [path, markRead, keepStars]);
  const openAt = useCallback(
    async (id: string) => {
      const out = await get<{ messages: LinkMessage[] }>(
        `${path}/messages?around=${encodeURIComponent(id)}&limit=${PAGE}`,
      );
      const at = out.messages.findIndex((m) => m.id === id);
      thread.reset(id);
      // Newer messages beyond this window: the view is detached from the
      // newest page until the reader jumps to the latest.
      // (A full half of newer ones, or of older ones, means there may be more.)
      const half = Math.floor(PAGE / 2);
      setDetached(at >= 0 && out.messages.length - at - 1 >= PAGE - half);
      setHasOlder(at >= half);
      setUnread(undefined);
      setMessages(keepStars(out.messages));
    },
    [path],
  );
  useEffect(() => {
    setMessages(undefined);
    setReply(undefined);
    if (focus) openAt(focus).catch(() => openNewest().catch(setError));
    else openNewest().catch(setError);
  }, [openNewest, openAt, focus]);
  const loadOlder = useCallback(async () => {
    const first = messages?.[0];
    const el = stream.current;
    if (!first || !el || loadingOlder.current) return;
    loadingOlder.current = true;
    try {
      const out = await get<{ messages: LinkMessage[] }>(
        `${path}/messages?before=${encodeURIComponent(first.created_at)}&limit=${PAGE}`,
      );
      if (out.messages.length < PAGE) setHasOlder(false);
      if (out.messages.length > 0) {
        thread.keepPlace();
        setMessages((cur) => merge(cur ?? [], keepStars(out.messages)));
      }
    } catch (e) {
      setError(e);
    } finally {
      loadingOlder.current = false;
    }
  }, [messages, path]);
  loadOlderRef.current = () => void loadOlder();
  const toLatest = () => {
    setError(undefined);
    openNewest().catch(setError);
  };
  const jump = (id: string) => {
    if (!thread.show(id))
      openAt(id).catch(() =>
        setError(new Error("That message is no longer here.")),
      );
  };
  // A search result: the thread goes to the message (on a phone the panel
  // closes to show it; on a computer it stays beside the thread).
  const onPhone = () => window.matchMedia?.("(max-width: 899px)").matches;
  const closeSearch = useCallback(() => {
    setSearchOpen(false);
    requestAnimationFrame(() => searchButton.current?.focus());
  }, []);
  const jumpFound = (id: string) => {
    jump(id);
    if (onPhone()) closeSearch();
  };
  // A day: the first message of it, or after it.
  const jumpToDay = async (day: string) => {
    const start = new Date(`${day}T00:00:00`);
    if (Number.isNaN(start.getTime())) return false;
    const before = new Date(start.getTime() - 1).toISOString();
    const out = await get<{ messages: LinkMessage[] }>(
      `${path}/messages?after=${encodeURIComponent(before)}&limit=1`,
    );
    const first = out.messages[0];
    if (!first) return false;
    jumpFound(first.id);
    return true;
  };
  // The live stream brings what changes as it happens; while it is open the
  // polling only reconciles (and says so by being slow), and without it the
  // page polls as it did.
  const live = useChatLive();
  const connected = live.connected;
  const readSoon = useRef<number>(undefined);
  useEffect(() => () => window.clearTimeout(readSoon.current), []);
  const detachedNow = useRef(detached);
  detachedNow.current = detached;
  useEffect(
    () =>
      live.subscribe((e) => {
        if (e.type === "message" && e.message.link === conv.link) {
          const m = e.message;
          // Not into a window away from the newest page: it would leave a gap.
          if (!detachedNow.current)
            setMessages((cur) => (cur ? merge(cur, keepStars([m])) : cur));
          // Read (once for a burst of them: a conversation of hundreds arriving
          // together asks once, not hundreds of times).
          if (
            !m.mine &&
            !m.read_at &&
            document.visibilityState === "visible" &&
            document.hasFocus()
          ) {
            window.clearTimeout(readSoon.current);
            readSoon.current = window.setTimeout(
              () => post(`${path}/read`).then(onChanged, () => undefined),
              400,
            );
          }
        } else if (e.type === "gone" && e.link === conv.link)
          setMessages((cur) => cur?.filter((x) => x.id !== e.id));
      }),
    [live, conv.link, path, onChanged],
  );
  useEffect(() => {
    const t = setInterval(
      () => {
        if (document.visibilityState === "visible" && !detached)
          pull(last).catch(() => undefined);
      },
      connected ? EVERY_MS * 5 : EVERY_MS,
    );
    return () => clearInterval(t);
  }, [pull, last, detached, connected]);
  // Our own ticks follow theirs reading: the page's read marks change in place.
  useEffect(() => {
    const t = setInterval(
      () => {
        // The newest page again: our ticks, and the other side's reactions.
        if (document.visibilityState !== "visible" || detached) return;
        get<{ messages: LinkMessage[] }>(`${path}/messages`).then(
          (out) =>
            setMessages((cur) => merge(cur ?? [], keepStars(out.messages))),
          () => undefined,
        );
      },
      connected ? EVERY_MS * 10 : EVERY_MS * 3,
    );
    return () => clearInterval(t);
  }, [messages, path, detached, connected]);
  // Sent at once: it shows in the thread with a clock, the box is cleared,
  // and the server's copy takes its place; if it cannot be sent it stays,
  // with Retry and Delete. The client id makes a retry the same message.
  // What the server accepts of ours (from here, or from a conversation we
  // have since left) joins this thread only if it belongs to it.
  useEffect(
    () =>
      onSent((link, m) => {
        if (link === conv.link)
          setMessages((cur) => merge(cur ?? [], keepStars([m])));
        onChanged();
      }),
    [conv.link, onChanged],
  );
  // A message naming saved things: what is sensitive in them is shared only
  // after a yes, asked here (the server's question, the server refusing
  // without it) since the outbox sends later; on a no, the words come back.
  // A pick the list does not know (it failed or is still loading) is asked
  // about too; confirm is sent only after a yes.
  const shareThenSend = async (s: Sending<LinkMessage>) => {
    const refs = (s.mentions ?? []) as { kind: string; saved?: { id: string; owner: string; confirm: boolean } }[];
    for (const r of refs) {
      if (r.kind !== "saved" || !r.saved) continue;
      const pick = (savedTexts.saved ?? []).find((x) => x.id === r.saved?.id);
      if (pick && !pick.savedSensitive) continue;
      const known = s.picked?.find((p) => p.kind === "saved" && p.id === r.saved?.id);
      const title = pick ? shareQuestion(pick, conv.name) : shareQuestion({ name: `@${known?.name ?? "it"}`, words: known?.words, savedKind: known?.savedKind }, conv.name);
      if (!(await confirm({ title, ok: "Share" }))) {
        c.restore(s);
        return;
      }
      r.saved.confirm = true;
    }
    sendMessage(s);
  };
  const sendMessage = (s: Sending<LinkMessage>) => {
    const { file, reply } = s;
    const o: Outgoing = {
      clientId: newClientId(),
      body: s.text,
      replyTo: reply?.id,
      quote: reply
        ? {
            pair_id: reply.id,
            mine: reply.mine,
            kind: reply.kind,
            body: reply.body,
            card: reply.card,
            attachment: reply.attachment,
          }
        : undefined,
      file,
      mentions: s.mentions,
      linkPreview: s.preview,
      state: "sending",
      at: new Date().toISOString(),
    };
    sendOutgoing(conv.link, o);
    if (detached) void openNewest();
    if (file?.type.startsWith("image/")) {
      const r = new FileReader();
      const link = conv.link;
      r.onload = () =>
        updateOutgoing(link, o.clientId, { preview: String(r.result) });
      r.readAsDataURL(file);
    }
  };
  const retry = (clientId: string) => retryOutgoing(conv.link, clientId);
  const discard = (clientId: string) => discardOutgoing(conv.link, clientId);
  // A reaction: shown at once, then what the server says (both sides see it).
  const setReactions = (id: string, reactions: Reaction[]) =>
    setMessages((cur) =>
      cur?.map((x) => (x.id === id ? { ...x, reactions } : x)),
    );
  const react = (m: LinkMessage, emoji: string) => {
    const was = m.reactions;
    const taking = m.reactions?.some((r) => r.mine && r.emoji === emoji);
    setReactions(m.id, toggleReaction(was, emoji, !taking));
    const url = `${path}/messages/${m.id}/reaction`;
    (taking
      ? del<{ reactions: Reaction[] }>(url)
      : put<{ reactions: Reaction[] }>(url, { emoji })
    ).then(
      (out) => setReactions(m.id, out.reactions),
      (e: unknown) => {
        setReactions(m.id, was ?? []);
        setError(actionError(e));
      },
    );
  };
  const star = (m: LinkMessage) => {
    const on = !m.starred;
    const mark = (starred: boolean) =>
      setMessages((cur) =>
        cur?.map((x) => (x.id === m.id ? { ...x, starred } : x)),
      );
    starring.current.set(m.id, { on });
    mark(on);
    (on
      ? put(`${path}/messages/${m.id}/star`)
      : del(`${path}/messages/${m.id}/star`)
    ).then(
      () => {
        // Saved: what arrives from now on agrees, and ends the hold.
        if (starring.current.get(m.id)?.on === on)
          starring.current.set(m.id, { on, savedAt: Date.now() });
        mark(on);
        onStarred?.();
      },
      (e: unknown) => {
        starring.current.delete(m.id);
        mark(!on);
        setError(actionError(e));
      },
    );
  };
  const [info, setInfo] = useState<LinkMessage>();
  const settings = (
    body: { muted?: boolean; archived?: boolean; pinned?: boolean },
    done: string,
  ) => void act.run(async () => (await put(path, body), onChanged()), done);
  const { confirm, node: confirmNode } = useConfirm();
  const endLink =
    link && link.state === "active" && onEndLink
      ? async () => {
          if (
            await confirm({
              title: `End the link with ${link.name}?`,
              body: "What passed between you stays on both sides.",
              ok: "End link",
              danger: true,
            })
          )
            onEndLink(link);
        }
      : undefined;
  // Save as… on a message (saved objects S1, part 4): the business's for
  // whoever may manage them, else one's own.
  const saveAs = useSaveAs({ business: true, onSaved: () => savedTexts.reload() });
  const hide = async (m: LinkMessage) => {
    if (
      !(await confirm({
        title: "Delete this message?",
        body: "It goes from your business's side. They keep theirs.",
        ok: "Delete for me",
        danger: true,
      }))
    )
      return;
    void act.run(async () => {
      await post(`${path}/messages/${m.id}/hide`);
      setMessages((cur) => cur?.filter((x) => x.id !== m.id));
      onChanged();
    }, "Deleted for you");
  };
  // Trading without a connection (business-links.md §16.12): who they are,
  // or that we are not connected, at the start of the thread, and an ask to
  // connect where it was made. Not messages: they are drawn beside them.
  const facts = useLoad(
    () =>
      unconnected
        ? readFacts(conv.link).catch(() => undefined)
        : Promise.resolve(undefined),
    [conv.link, unconnected, conv.connect],
  );
  const about = facts.data;
  const meet = useMeet({
    link: conv.link,
    business: conv.business,
    name: conv.name,
    buying: about?.first?.bought ?? priced.data?.whose === "theirs",
  });
  const mayLink = can("link.manage");
  const onMeet = async (what: MeetAct) => {
    if (!(await meet.act(what))) return;
    onChanged();
    onLinks?.();
    // Blocked: the chat is over for us.
    if (what === "Block") onBack();
    // The line both sides have once connected.
    else if (what === "Accept") pull(last).catch(setError);
  };
  const slips = useMemo(
    () =>
      meetPlaces({
        conv,
        facts: about,
        messages: threadItems ?? [],
        hasOlder,
        detached,
        askedAt: link?.state === "requested" || link?.state === "asked_us" ? link.requested_at : undefined,
      }),
    [conv, about, threadItems, hasOlder, detached, link],
  );
  // What stood when the chat was opened just shows; an ask made since comes in.
  const [stood] = useState(conv.connect);
  const slip = (what: Meet) => (
    <MeetSlip
      key={`meet-${what}`}
      what={what}
      name={conv.name}
      logo={logo}
      facts={about}
      asked={!!conv.connect}
      arrive={(what === "asked" || what === "asks") && conv.connect !== stood}
      busy={meet.busy}
      onAct={mayLink ? (a) => void onMeet(a) : undefined}
    />
  );
  // An ask that comes under the newest message is brought into view, for a
  // reader who is there.
  const under = slips.end.join();
  const { away, toBottom } = thread;
  const wasUnder = useRef(under);
  useEffect(() => {
    if (under && under !== wasUnder.current && conv.connect !== stood && !away) toBottom();
    wasUnder.current = under;
  }, [under, conv.connect, stood, away, toBottom]);
  const shown = threadItems;
  // What arrives while the conversation is open lands with its motion;
  // what was there already, or loads from further back, just shows.
  const openedNewest = useRef<string | undefined>(undefined);
  if (shown && shown.length > 0 && openedNewest.current === undefined)
    openedNewest.current = shown[shown.length - 1]?.created_at ?? "";
  const fresh = (m: LinkMessage) =>
    openedNewest.current !== undefined && m.created_at > openedNewest.current;
  // News that arrives while the conversation is open: a sound (unless
  // switched off) for an order or a payment, and a burst for a good moment.
  const told = useRef(new Set<string>());
  useEffect(() => {
    if (chatTools && soundOn()) primeSound();
  }, [chatTools]);
  const [cheer, setCheer] = useState<string>();
  const [toPayNow, setToPayNow] = useState<OrderToPay>();
  useEffect(() => {
    if (!chatTools || !shown) return;
    const today = new Date().toDateString();
    let firstOrder = !shown.some(
      (m) =>
        !m.mine &&
        m.card &&
        (m.card.event === "ordered" || m.card.event === "auto_accepted") &&
        new Date(m.created_at).toDateString() === today &&
        !fresh(m),
    );
    for (const m of shown) {
      if (!m.card || !fresh(m) || told.current.has(m.id)) continue;
      told.current.add(m.id);
      // Our order just accepted, to be paid now: the ways to pay come up,
      // unless we are writing or something else is open (the card stays).
      if (
        m.card.doc === "purchase" &&
        ["accept", "auto_accepted", "change_accepted"].includes(m.card.event) &&
        toPay(m.card.pay) &&
        can("invoice.manage") &&
        !shown.some(
          (x) =>
            x.card?.doc === "purchase" &&
            x.card.reference === m.card?.reference &&
            x.created_at > m.created_at,
        ) &&
        c.text.trim() === "" &&
        !document.querySelector('[role="dialog"]')
      )
        setToPayNow(orderToPay(m.card, conv.name));
      if (isNews(m.card, m.mine) && soundOn()) chime();
      if (isGoodMoment(m.card, m.mine, firstOrder)) {
        setCheer(m.id);
        window.setTimeout(() => setCheer(undefined), 900);
      }
      if (m.card.event === "ordered" || m.card.event === "auto_accepted")
        firstOrder = false;
    }
  }, [shown, chatTools]);
  // Diary lines made close together on one day are one line (its first).
  const runs = useMemo(() => {
    const lead = new Map<string, LinkMessage[]>();
    const member = new Set<string>();
    let run: LinkMessage[] | undefined;
    for (const m of shown ?? []) {
      const diary =
        m.kind === "diary" ||
        (chatTools && !!m.card && isDiary(m.card, m.mine));
      const last = run?.[run.length - 1];
      if (
        diary &&
        run &&
        last &&
        dayLabel(last.created_at) === dayLabel(m.created_at) &&
        Date.parse(m.created_at) - Date.parse(last.created_at) <= DIARY_RUN_MS
      ) {
        run.push(m);
        member.add(m.id);
      } else if (diary) {
        run = [m];
        lead.set(m.id, run);
      } else run = undefined;
    }
    return { lead, member };
  }, [shown, chatTools]);
  // A card's actions are offered on its document's newest card only, and
  // every card of a document shows where it is now (its newest card's
  // status): an order accepted since it arrived no longer reads "New".
  const newest = new Set<string>();
  const now = new Map<string, DocCard>();
  // A number given for a bill stops reading "paying" once a later card
  // says it was paid into (in full or in part).
  const paidLater = new Map<string, DocCard>();
  const settled = new Map<string, DocCard>();
  const behind = new Set<string>();
  for (const m of [...(messages ?? [])].reverse()) {
    if (m.kind !== "card" || !m.card) continue;
    const key = `${m.card.doc}:${m.card.reference}`;
    if (isTransferPaid(m.card) && !paidLater.has(key))
      paidLater.set(key, m.card);
    const paid = paidLater.get(key);
    if (m.card.event === "transfer" && paid) settled.set(m.id, paid);
    // Money back for what did not come is news of its own: the delivery
    // before it still asks whether all of it came.
    if (behind.has(key) && !isMissingNews(m.card)) {
      behind.delete(key);
      if (m.card.event === "delivered") newest.add(m.id);
    }
    if (now.has(key)) continue;
    now.set(key, m.card);
    newest.add(m.id);
    if (isMissingNews(m.card)) behind.add(key);
  }
  return (
    <PayFromMessages chat={{ kind: "link", id: conv.link, name: conv.name }}>
    <section
      className={`chat-pane${searchOpen ? " with-side" : ""}`}
      aria-label={`Conversation with ${conv.name}`}
      data-testid="chat-pane"
      onKeyDown={c.onPaneKeyDown}
      {...c.dropProps}
    >
      <ChatHead
        onBack={onBack}
        menuLabel="More about this conversation"
        avatar={
          <button
            type="button"
            className="chat-avatar-btn"
            aria-label={`About ${conv.name}`}
            aria-expanded={infoOpen}
            onClick={() => {
              setSearchOpen(false);
              setInfoOpen(!infoOpen);
            }}
          >
            <ChatAvatar name={conv.name} logo={logo} />
          </button>
        }
        title={conv.name}
        subtitle={
          (connected ? live.typing.has(conv.link) : typing) ? (
            <span className="typing" data-testid="chat-typing">
              typing…
            </span>
          ) : unconnected ? (
            NOT_CONNECTED
          ) : link ? (
            headLine(link.role)
          ) : undefined
        }
        actions={
          <>
            {sells && (
              <button
                type="button"
                className="icon-button"
                aria-label="Their shop"
                data-testid="chat-order"
                onClick={() => {
                  setInfoOpen(false);
                  setSearchOpen(false);
                  setShopAt({});
                }}
              >
                <Icon name="store" />
              </button>
            )}
            <button
              type="button"
              className="icon-button"
              aria-label="Search this conversation"
              aria-expanded={searchOpen}
              ref={searchButton}
              data-testid="chat-search-open"
              onClick={() => {
                setInfoOpen(false);
                setSearchOpen(!searchOpen);
              }}
            >
              <Icon name="search" />
            </button>
          </>
        }
        items={(close) => (
          <>
            <button
              type="button"
              onClick={() => (close(), setSearchOpen(false), setInfoOpen(true))}
            >
              Contact info
            </button>
            {salesOn && (
              <SalesMenuLink w={{ kind: "link", id: conv.link }} note={salesNote} onGo={close} />
            )}
            {can("chat.trade") && (
              <>
                <button
                  type="button"
                  disabled={act.busy}
                  onClick={() => {
                    close();
                    settings(
                      { pinned: !conv.pinned },
                      conv.pinned ? "Unpinned" : "Pinned",
                    );
                  }}
                >
                  {conv.pinned ? "Unpin" : "Pin"}
                </button>
                <button
                  type="button"
                  disabled={act.busy}
                  onClick={() => {
                    close();
                    settings(
                      { muted: !conv.muted },
                      conv.muted ? "Unmuted" : "Muted",
                    );
                  }}
                >
                  {conv.muted ? "Unmute" : "Mute"}
                </button>
                <button
                  type="button"
                  disabled={act.busy}
                  onClick={() => {
                    close();
                    settings(
                      { archived: !conv.archived },
                      conv.archived ? "Unarchived" : "Archived",
                    );
                  }}
                >
                  {conv.archived ? "Unarchive" : "Archive"}
                </button>
              </>
            )}
          </>
        )}
      />
      <ErrorBox error={error ?? act.error ?? meet.error ?? c.fileError} />
      <ChatStream
        items={shown}
        thread={thread}
        hasOlder={hasOlder}
        prefix="chat"
        keyOf={(m) => m.id}
        startsRun={startsRun}
        unread={unread}
        empty={`No messages yet. Say hello to ${conv.name}.`}
        tail={slips.end.map(slip)}
        render={(m, { first }) => (
          <>
          {slips.before.get(m.id)?.map(slip)}
          {runs.member.has(m.id) ? null : m.kind === "taskiem" ? (
            <TaskiemNote m={m} />
          ) : runs.lead.has(m.id) ? (
            <DiaryRun
              run={runs.lead.get(m.id) ?? [m]}
              other={conv.name}
              fresh={fresh}
            />
          ) : (
            <Bubble
              m={m}
              other={conv.name}
              canReply={write && !m.local}
              onRetry={retry}
              onDiscard={discard}
              onReply={setReply}
              onSaveAs={saveAs.fromWords}
              onSavePhoto={saveAs.fromPhoto}
              onJump={jump}
              first={first}
              flash={flashId === m.id}
              latest={newest.has(m.id)}
              current={m.card && now.get(`${m.card.doc}:${m.card.reference}`)}
              settled={settled.get(m.id)}
              onDone={() => pull(last).catch(setError)}
              onForward={
                write && others.some((o) => o.state === "active")
                  ? setForwarding
                  : undefined
              }
              onHide={can("chat.trade") ? hide : undefined}
              onEdit={write && !m.local ? (x) => c.startEdit(editTarget(x)) : undefined}
              onReact={write && !m.local ? react : undefined}
              onStar={m.local ? undefined : star}
              onInfo={m.local ? undefined : setInfo}
              arrive={!!m.card && fresh(m)}
              cheer={cheer === m.id}
              live={chatTools ? liveNow : undefined}
              onOpenDoc={chatTools ? openDoc : undefined}
              onAgain={supplies ? orderAgain : undefined}
              onPay={setToPayNow}
              refs={{ link: conv.link, openTool: chatTools ? c.openTool : undefined }}
            />
          )}
          </>
        )}
        overlay={
          thread.away || detached ? (
            <ThreadJump
              detached={detached}
              count={thread.newCount}
              onClick={() => (detached ? toLatest() : thread.toBottom())}
            />
          ) : undefined
        }
      />
      {invoicing && (
        <Sheet
          title={`Invoice ${conv.name}`}
          onClose={() => setInvoicing(false)}
          testid="invoice-them"
        >
          <InvoiceAdd
            to={{ name: conv.name, key: `link:${conv.business}` }}
            onCancel={() => setInvoicing(false)}
            onSaved={() => {
              setInvoicing(false);
              afterDiary.current();
            }}
          />
        </Sheet>
      )}
      {shopAt && (
        <BusinessShop
          link={conv.link}
          business={conv.name}
          businessId={conv.business}
          logo={logo}
          supplies={!!supplies}
          startItem={shopAt.item}
          connect={conv.connect}
          onAsked={() => {
            onChanged();
            onLinks?.();
          }}
          onClose={() => setShopAt(undefined)}
          onAsk={(words) => {
            setShopAt(undefined);
            c.setText(words);
          }}
          onShare={(it) => setSharing(it)}
          onPlaced={() => afterDiary.current()}
        />
      )}
      {sharing && (
        <ShareToPerson
          card={{ type: "product", business_id: conv.business, item_id: sharing.id }}
          what={sharing.name}
          onClose={() => setSharing(undefined)}
        />
      )}
      {toPayNow && (
        <OrderPaySheet
          order={toPayNow}
          onClose={() => setToPayNow(undefined)}
          onPaid={() => void pull(last).catch(setError)}
        />
      )}
      <PayListBar />
      {write ? (
        <ComposerView
          c={c}
          busy={act.busy}
          prefix="chat"
          textId="chat-text"
          textLabel="Message"
        />
      ) : (
        <p className="hint" style={{ padding: "10px 14px" }}>
          {conv.state === "active"
            ? "You can read this conversation. Someone who writes to linked businesses for your business can reply."
            : unconnected
              ? `${NOT_TAKING}. The conversation stays.`
              : "This link has ended. The conversation stays."}
        </p>
      )}
      {info && (
        <InfoSheet
          m={info}
          other={conv.name}
          onClose={() => setInfo(undefined)}
        />
      )}
      {forwarding && (
        <ForwardSheet
          from={conv}
          m={forwarding}
          to={others.filter(
            (o) => o.state === "active" && o.link !== conv.link,
          )}
          onClose={() => setForwarding(undefined)}
          onSent={onChanged}
        />
      )}
      {searchOpen && (
        <ChatSearchPanel
          name={conv.name}
          path={path}
          onClose={closeSearch}
          onJump={jumpFound}
          onDate={jumpToDay}
        />
      )}
      {reporting && (
        <ReportSheet
          path={`/v1/link-chats/${encodeURIComponent(conv.link)}/report`}
          business={conv.name}
          onClose={() => setReporting(false)}
          next={
            endLink && can("link.manage")
              ? {
                  words: `End link with ${conv.name}`,
                  go: () => {
                    setReporting(false);
                    void endLink();
                  },
                }
              : undefined
          }
        />
      )}
      {infoOpen && (
        <ContactInfo
          conv={conv}
          logo={logo}
          link={link}
          card={card}
          canManage={can("chat.trade")}
          facts={about}
          onMeet={mayLink ? (a) => void onMeet(a) : undefined}
          busy={act.busy || meet.busy}
          media={<MediaAndFiles messages={messages ?? []} other={conv.name} />}
          onClose={() => setInfoOpen(false)}
          onSetting={settings}
          onEndLink={endLink}
          onReport={
            can("chat.trade")
              ? () => {
                  setInfoOpen(false);
                  setReporting(true);
                }
              : undefined
          }
          onSearch={() => {
            setInfoOpen(false);
            setSearchOpen(true);
          }}
        />
      )}
      {confirmNode}
      {meet.node}
      {saveAs.node}
    </section>
    </PayFromMessages>
  );
}

/** A document's thread on its page: its cards in the conversation with
 * the other business, and the replies about it, with a reply box (§8).
 * Nothing while the document has no card. */
export function DocThread({
  doc,
  reference,
  other,
}: {
  doc: "order" | "purchase" | "invoice" | "bill";
  reference: string;
  /** The other business, by name: who its cards say did what. */
  other: string;
}) {
  const { can } = useAuth();
  const thread = useLoad(
    () =>
      get<{ messages: LinkMessage[] }>(
        `/v1/link-chats/thread?doc=${doc}&reference=${encodeURIComponent(reference)}`,
      ),
    [doc, reference],
  );
  // Cards land moments after what made them: the thread follows itself.
  const reloadThread = thread.reload;
  useEffect(() => {
    const t = setInterval(
      () => document.visibilityState === "visible" && reloadThread(),
      EVERY_MS * 2,
    );
    return () => clearInterval(t);
  }, [reloadThread]);
  const [text, setText] = useState("");
  const act = useAction();
  const list = thread.data?.messages ?? [];
  const cards = list.filter((m) => m.kind === "card");
  const anchor = cards[cards.length - 1];
  if (!anchor) return null;
  return (
    <section
      className="card"
      aria-labelledby="doc-thread"
      data-testid="doc-thread"
    >
      <h2 id="doc-thread">Messages about it</h2>
      <div className="chat-stream" style={{ maxHeight: "none" }}>
        {list.map((m) => (
          <Bubble
            key={m.id}
            m={m}
            other={other}
            canReply={false}
            onReply={() => undefined}
          />
        ))}
      </div>
      <ErrorBox error={act.error} />
      {can("chat.trade") && (
        <form
          className="composer"
          onSubmit={(e) => {
            e.preventDefault();
            void act.run(
              async () => (
                await post(`/v1/link-chats/${anchor.link}/messages`, {
                  text: text.trim(),
                  reply_to: anchor.id,
                }),
                setText(""),
                thread.reload()
              ),
              "Sent",
            );
          }}
        >
          <label className="sr-only" htmlFor="doc-thread-text">
            Reply about {reference}
          </label>
          <textarea
            id="doc-thread-text"
            rows={1}
            maxLength={4000}
            placeholder={`Reply about ${reference}`}
            value={text}
            onChange={(e) => setText(e.target.value)}
          />
          <button
            type="submit"
            className="primary"
            disabled={act.busy || !text.trim()}
          >
            Send
          </button>
        </form>
      )}
    </section>
  );
}
