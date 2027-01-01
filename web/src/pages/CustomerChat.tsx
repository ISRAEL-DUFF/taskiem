import { useCallback, useEffect, useRef, useState } from "react";
import { SalesMenuLink, useMaySeeSales, useSalesNote } from "./Sales";
import { Link } from "react-router-dom";
import { ApiError, del, get, getBlob, post, put, upload } from "../api";
import { savedFileURL } from "../lib/saved";
import { Icon } from "../icons";
import { Pill } from "../kit";
import { naira } from "../lib/billing";
import { appThreadLine, mayOffer, type CardAsk } from "../lib/customerlinks";
import { bothLines, chosenLine, lineClosed, lineMoved, lineNote, lineStates, lineWords, listMarks, offerRefused, replyLineBody, stoppedPreview, threadLines, type Line } from "../lib/customerlines";
import { clientFor, erasedWords, mayHaveArrived, type AppCard, type KeptSend } from "../lib/personchat";
import {
  customerKey,
  customerLetter,
  type CustomerHit,
  customerTitle,
  LATE_REPLY_MAX,
  lateLength,
  lateTooLong,
  latestPage,
  mergeCustomer,
  owesWords,
  phoneWords,
  stampInline,
  type CustomerChat,
  type CustomerMessage,
} from "../lib/customerchat";
import { getDraft, setDraft } from "../lib/drafts";
import { clock, listTime, paperPDF } from "../lib/linkchat";
import { useAutoGrow } from "../lib/useAutoGrow";
import { useThread } from "../lib/useThread";
import { ErrorBox, fmtTime, useAction, useLoad } from "../ui";
import { AppAttachmentView, AppCardView } from "./AppCards";
import { BubbleShell, CopyItem, EditedMark, EditItem, PopItem, Ticks } from "./BubbleShell";
import { canEditReply, editTarget, lastEditable, saveEdit } from "../lib/edits";
import type { EditTarget } from "./ChatComposer";
import { PayChip, PayFromMessages, PayListBar, PhotoAccountItems } from "./PayChip";
import { ChatAvatar } from "./ChatAvatar";
import { BUSINESS_FILES } from "./ChatComposer";
import { chatFileOK } from "../lib/chatfiles";
import { ChatHead } from "./ChatHead";
import { useConfirm } from "./ConfirmSheet";
import { CardSheet } from "./CustomerCards";
import { ClaimAnswers } from "./ConfirmClaim";
import { useAuth } from "../auth";
import { ChatRow } from "./ChatRow";
import { ChatStream } from "./ChatStream";
import { CustomerOrders } from "./CustomerOrders";
import { OrderInWords, PromiseInWords, ThreadLine, VoiceNoteView } from "./CustomerVoice";
import { answeredShort, deleteVoiceWords, isNotice, staffVoiceURL, voiceQuote } from "../lib/customervoice";
import { MentionList, useMentions } from "./Mentions";
import { useSavedPicks } from "./SavedPicks";
import { sendSaved } from "./SavedCard";
import { SaveAsItem, useSaveAs } from "./SaveAs";
import { ComposerLinkCard, LinkCard, LinkedWords, useComposerPreview } from "./ChatLinks";
import type { Suggestion } from "../lib/mentions";

// Customers' conversations in the Chat page (docs/spec/chat-five-more-flows.md,
// phase 1): the list's Customers section and a customer's thread. A reply
// goes from the business's own WhatsApp number, or in the app; a customer
// on both is one thread with both lines (taskiem-for-everyone §11).

/** How often an open thread and the list look for what is new. */
const POLL_MS = 4000;

/** What the clip of an app thread offers: photos, PDFs and sound files. */
const APP_FILES_ACCEPT = `${BUSINESS_FILES.accept},audio/*`;

/** A card's own button on the business's side: the order, invoice or
 * order of a delivery it is about. */
function cardLink(card: AppCard): string | null {
  if (!card.reference) return null;
  if (card.type === "invoice" || card.type === "claim") return `/invoices/${encodeURIComponent(card.reference)}`;
  if (card.type === "order" || card.type === "pay" || card.type === "delivery" || card.type === "booking") return `/storefront/orders/${encodeURIComponent(card.reference)}`;
  return null;
}

/** A receipt's or credit note's own buttons: its page, and its PDF. */
function PaperActions({ card }: { card: AppCard }) {
  const paper = card.receipt ?? card.credit;
  if (!paper) return null;
  const named = <span className="sr-only"> {card.reference ?? paper.number}</span>;
  return (
    <>
      {paper.link && (
        <a className="tk-btn soft" href={paper.link} target="_blank" rel="noopener noreferrer">
          {card.receipt ? "View receipt" : "View credit note"}
          {named}
        </a>
      )}
      <a className="tk-btn soft" href={paperPDF(card, true, "")} target="_blank" rel="noopener noreferrer">
        Download PDF{named}
      </a>
    </>
  );
}

/** The Customers section of the chat list: one row per customer's thread
 * (the archived ones under Archived), with an unsent reply as a draft. */
// The row is the open one when the link names the pair by either of its
// lines' ids (a pair opened from an order's or a search's link names the
// WhatsApp line's id; the list names the pair's own id).
function isOpenCustomer(openKey: string | null, c: { id: string; lines?: { id: string }[] }): boolean {
  if (!openKey) return false;
  return openKey === customerKey(c.id) || (c.lines ?? []).some((l) => openKey === customerKey(l.id));
}

export function CustomerRows({
  chats,
  openKey,
  drafts,
  archived = false,
}: {
  chats: CustomerChat[];
  openKey: string | null;
  drafts: Record<string, string>;
  archived?: boolean;
}) {
  if (chats.length === 0) return null;
  const waiting = chats.filter((c) => c.unread > 0).length;
  const head = archived ? "Archived customers" : "Customers";
  return (
    <section aria-labelledby="customers-head">
      <div className="toolbar" style={{ marginBottom: 6 }}>
        <h2 id="customers-head" className="grow" style={{ margin: 0 }}>
          {head}
          {waiting > 0 && !archived && (
            <span className="customers-waiting" data-testid="customers-waiting">
              {" "}
              · {waiting === 1 ? "1 waiting" : `${waiting} waiting`}
            </span>
          )}
        </h2>
      </div>
      <ul className="chat-rows" aria-label={head} data-testid="customer-chats">
        {chats.map((c) => {
          const draft = drafts[`customer:${c.id}`];
          const marks = listMarks(c);
          return (
            <ChatRow
              key={c.id}
              to={`/chat?with=${customerKey(c.id)}`}
              letter={customerLetter(c)}
              title={
                <>
                  {customerTitle(c)}
                  {marks.length > 0 && (
                    <span className="line-mark" data-testid={bothLines(c) ? "both-lines" : "in-the-app"}>
                      {marks.map((m) => (
                        <span key={m.label} className={m.off ? "off" : undefined} data-off={m.off ? "" : undefined}>
                          {" "}
                          · {m.label}
                          {m.off && <span className="sr-only">, stopped</span>}
                        </span>
                      ))}
                    </span>
                  )}
                </>
              }
              time={listTime(c.last_at)}
              preview={
                draft ? (
                  <>
                    <span className="draft">Draft:</span> {draft}
                  </>
                ) : c.stopped ? (
                  stoppedPreview(c)
                ) : (
                  `${c.last_mine ? "You: " : ""}${c.last}`
                )
              }
              unread={c.unread}
              selected={isOpenCustomer(openKey, c)}
              testid="customer-chat"
            />
          );
        })}
      </ul>
    </section>
  );
}

/** What a search finds among customers: by name or number, and in the
 * latest of their messages. */
export function CustomerSearch({
  query,
  openKey,
}: {
  query: string;
  openKey: string | null;
}) {
  const found = useLoad(
    () =>
      query.length >= 2
        ? get<{ chats: CustomerChat[]; messages: CustomerHit[] }>(
            `/v1/customer-chats/search?q=${encodeURIComponent(query)}`,
          )
        : Promise.resolve({ chats: [], messages: [] }),
    [query],
  );
  const chats = found.data?.chats ?? [];
  const msgs = found.data?.messages ?? [];
  if (chats.length === 0 && msgs.length === 0) return null;
  return (
    <section aria-label="Customers found" data-testid="customer-results">
      {chats.length > 0 && (
        <>
          <h2>Customers</h2>
          <ul className="chat-rows" aria-label="Customers found">
            {chats.map((c) => (
              <ChatRow
                key={c.id}
                to={`/chat?with=${customerKey(c.id)}`}
                letter={customerLetter(c)}
                title={customerTitle(c)}
                time={listTime(c.last_at)}
                preview={c.last}
                unread={c.unread}
                selected={isOpenCustomer(openKey, c)}
                testid="customer-found"
              />
            ))}
          </ul>
        </>
      )}
      {msgs.length > 0 && (
        <>
          <h2>In customers' messages</h2>
          <ul className="chat-rows" aria-label="Customers' messages found">
            {msgs.map((m) => (
              <ChatRow
                key={m.message_id}
                to={`/chat?with=${customerKey(m.chat_id)}`}
                letter={m.name}
                title={/^\+\d/.test(m.name) ? phoneWords(m.name) : m.name}
                time={listTime(m.created_at)}
                preview={`${m.mine ? "You: " : ""}${m.body}`}
                testid="customer-message-found"
              />
            ))}
          </ul>
        </>
      )}
    </section>
  );
}

/** How many customers are waiting for an answer (the Chat tab's count),
 * for those who handle orders. */
export function useCustomerUnread(on: boolean): number {
  const [n, setN] = useState(0);
  useEffect(() => {
    if (!on) {
      setN(0);
      return;
    }
    let live = true;
    const look = () =>
      get<{ chats: number; messages: number }>(
        "/v1/customer-chats/unread",
      ).then(
        (r) => live && setN(r.chats),
        () => undefined,
      );
    void look();
    const t = setInterval(
      () => document.visibilityState === "visible" && void look(),
      15_000,
    );
    return () => {
      live = false;
      clearInterval(t);
    };
  }, [on]);
  return n;
}

/** The customers' threads, followed while the page is seen. */
export function useCustomerChats(on: boolean, archived = false) {
  const list = useLoad(
    () =>
      on
        ? get<{ chats: CustomerChat[] }>(
            `/v1/customer-chats${archived ? "?archived=1" : ""}`,
          ).then((x) => x.chats)
        : Promise.resolve([] as CustomerChat[]),
    [on, archived],
  );
  const reload = list.reload;
  useEffect(() => {
    if (!on) return;
    const t = setInterval(
      () => document.visibilityState === "visible" && reload(),
      POLL_MS * 2,
    );
    return () => clearInterval(t);
  }, [on, reload]);
  return list;
}

let localN = 0;

/** A customer's thread: what they wrote and the business's replies, and
 * the box to reply from. */
export function CustomerPane({
  id,
  focus,
  onBack,
  onChanged,
}: {
  id: string;
  /** Opened at a message (a sale's See in chat). */
  focus?: string;
  onBack: () => void;
  onChanged: () => void;
}) {
  const chat = useLoad(
    () => get<CustomerChat>(`/v1/customer-chats/${id}`),
    [id],
  );
  const [messages, setMessages] = useState<CustomerMessage[]>();
  const [hasOlder, setHasOlder] = useState(false);
  // What the last look for news ran into (gone once a look works), and
  // what a send ran into, apart.
  const [pollError, setPollError] = useState<unknown>();
  const [sendError, setSendError] = useState<unknown>();
  // The customer's details were erased: the conversation is closed.
  const [erased, setErased] = useState<string>();
  // A reply whose answer never came, its words back in the box: sent
  // again as they are, it keeps its client_id, so it is not sent twice.
  const kept = useRef<KeptSend | undefined>(undefined);
  const act = useAction();
  // The ⋯ menu's Sales and its note ("14 · ₦486,500").
  const salesOn = useMaySeeSales("customer");
  const salesNote = useSalesNote({ kind: "customer", id }, false, salesOn);
  const loadingOlder = useRef(false);
  const loadOlderRef = useRef<() => void>(() => undefined);
  const olderCb = useCallback(() => loadOlderRef.current(), []);
  const thread = useThread({
    items: messages,
    isMine: (m) => m.mine,
    hasOlder,
    loadOlder: olderCb,
  });
  const changed = useRef(onChanged);
  changed.current = onChanged;

  // The latest page, then what is new every few seconds; the customer's
  // messages are marked read as they are shown.
  const pull = useCallback(
    async (first: boolean) => {
      const out = await get<{ messages: CustomerMessage[]; more: boolean }>(
        `/v1/customer-chats/${id}/messages`,
      );
      // The latest page replaces what it covers (a message gone after STOP
      // goes from here too); older pages loaded above, and sends still
      // under way, stay.
      setMessages((cur) =>
        first ? out.messages : latestPage(cur ?? [], out.messages, out.more),
      );
      if (first) setHasOlder(out.more);
      setPollError(undefined);
      if (out.messages.some((m) => !m.mine && !m.read_at)) {
        await post(`/v1/customer-chats/${id}/read`).catch(() => undefined);
        changed.current();
      }
    },
    [id],
  );
  useEffect(() => {
    setMessages(undefined);
    thread.reset();
    let left = false;
    // Opened at a message: the pages back to it (ten at most), so the
    // thread has no gap, then the thread stands at it.
    const openAt = async (at: string) => {
      let page = await get<{ messages: CustomerMessage[]; more: boolean }>(`/v1/customer-chats/${id}/messages`);
      let all = page.messages;
      for (let n = 0; n < 10 && page.more && all[0] && !all.some((m) => m.id === at); n++) {
        page = await get(`/v1/customer-chats/${id}/messages?before=${encodeURIComponent(all[0].id)}`);
        all = [...page.messages, ...all];
      }
      if (left) return;
      thread.reset(all.some((m) => m.id === at) ? at : undefined);
      setHasOlder(page.more);
      setMessages(all);
    };
    (focus ? openAt(focus) : pull(true)).catch(setPollError);
    const t = setInterval(() => {
      if (document.visibilityState !== "visible") return;
      pull(false).catch(setPollError);
      chat.reload();
    }, POLL_MS);
    return () => {
      left = true;
      clearInterval(t);
    };
    // The thread's reset and chat.reload are stable.
  }, [id, pull, focus]);
  loadOlderRef.current = () => {
    const oldest = messages?.[0];
    if (!oldest || loadingOlder.current) return;
    loadingOlder.current = true;
    get<{ messages: CustomerMessage[]; more: boolean }>(
      `/v1/customer-chats/${id}/messages?before=${encodeURIComponent(oldest.id)}`,
    )
      .then((out) => {
        thread.keepPlace();
        setMessages((cur) => mergeCustomer(cur ?? [], out.messages));
        setHasOlder(out.more);
      })
      .catch(setPollError)
      .finally(() => (loadingOlder.current = false));
  };

  const c = chat.data;
  // The draft is the customer's, whichever line's id opened them: keyed by
  // the thread's own id as the server says it (a pair's is the app
  // thread's), as the list reads it.
  const draftKey = c ? `customer:${c.id}` : undefined;
  const [text, setText] = useState("");
  // A reply of ours being edited (chat-previews-and-editing.md §3.2).
  const [editing, setEditing] = useState<EditTarget>();
  const startEdit = (t: EditTarget) => {
    setEditing(t);
    setText(t.text);
  };
  const stopEdit = () => {
    setEditing(undefined);
    setText("");
  };
  useEffect(() => {
    if (draftKey) setText(getDraft(draftKey));
  }, [draftKey]);
  useEffect(() => {
    if (draftKey) setDraft(draftKey, text);
  }, [draftKey, text]);
  const box = useRef<HTMLTextAreaElement>(null);
  const { can } = useAuth();
  useAutoGrow(box, text);
  // An order said by voice put in the order form (Change it): read it
  // again, and show it.
  const [orderForm, setOrderForm] = useState(0);
  const voiceDrafts = (messages ?? []).flatMap((m) => (m.suggested_order?.draft_id ? [m.suggested_order.draft_id] : []));
  const showOrderForm = () => {
    setOrderForm((n) => n + 1);
    requestAnimationFrame(() => document.querySelector("[data-testid=customer-orders]")?.scrollIntoView({ block: "nearest" }));
  };
  // A kept recording deleted, for a customer who asks (the words stay).
  const deleteRecording = (msg: string) =>
    void (async () => {
      if (!(await sure.confirm({ ...deleteVoiceWords, body: "The words stay in the conversation. Nobody can play the recording again." }))) return;
      await act.run(async () => {
        await del(staffVoiceURL(id, msg));
        await pull(false);
      }, "Recording deleted");
    })();

  // The customer's lines (taskiem-for-everyone §11): WhatsApp, the app, or
  // both. A reply goes on the line chosen, by default where they last wrote.
  // Once the box has words the line in effect then is held: it never
  // changes quietly under them (if it shuts, a note says where it goes now).
  const lines = c ? threadLines(c) : [];
  const both = lines.length > 1;
  const [picked, setPicked] = useState<Line>();
  const [held, setHeld] = useState<Line>();
  const wanted = picked ?? held;
  const replyLine: Line = c ? chosenLine(c, wanted) : "whatsapp";
  const writing = text.trim() !== "";
  useEffect(() => {
    if (!writing) setHeld(undefined);
    else if (both) setHeld((h) => h ?? replyLine);
  }, [writing, both, replyLine]);
  const moved = c && writing ? lineMoved(c, wanted) : null;
  const cur = lines.find((l) => l.line === replyLine);
  const appLine = lines.find((l) => l.line === "app");
  // In the app (§8.3): no 24-hour window; cards, files, offers, typing and
  // blocks. With both lines they always go in the app.
  const app = replyLine === "app";
  const appOpen = !!appLine && !lineClosed(appLine) && !erased;
  const note = erased ? { tone: "stop" as const, text: erased } : cur ? lineNote(cur) : null;
  const canSend = !!cur && !lineClosed(cur) && !erased;
  const [cards, setCards] = useState(false);
  const [asOffer, setAsOffer] = useState(false);
  // A link typed for the app: its card above the box (WhatsApp draws its own).
  const linkPreview = useComposerPreview(text, app && !asOffer ? `customer:${id}` : undefined);
  const mayOfferNow = !!c && canSend && appOpen && (app || both) && mayOffer({ ...c, line: "app" });
  // An offer goes in the app: the 24 hours' limit is of the line used.
  const sendLine: Line = asOffer && mayOfferNow ? "app" : replyLine;
  const tooLong = !!cur && sendLine === "whatsapp" && lateTooLong(text, cur.window_open);
  const states = c ? lineStates(c) : [];
  // Each bubble says where it went once the thread holds both lines.
  const markLines = both || new Set((messages ?? []).map((m) => m.line).filter(Boolean)).size > 1;
  const inApp = both ? " in the app" : "";
  const filePick = useRef<HTMLInputElement>(null);
  const sure = useConfirm();
  // The customer's own "Your orders" link (docs/spec/invoices-and-money-log.md
  // §6.9): on or off, never the link; left out of the menu when there is none.
  const [ordersLink, setOrdersLink] = useState<{ available: boolean; on: boolean } | null>(null);
  useEffect(() => {
    let live = true;
    get<{ available: boolean; on: boolean }>(`/v1/customer-chats/${id}/orders-link`)
      .then((l) => live && setOrdersLink(l))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [id]);
  const lastTyped = useRef(0);
  // Saved texts by @name (saved objects S1): "@bank-details" puts the
  // business's words in the box, to change before sending.
  const savedTexts = useSavedPicks("share");
  // Save "mum"… in the picker (saved objects S1, part 4): the business's
  // for whoever may manage them, else one's own.
  const saveAs = useSaveAs({ business: true, onSaved: () => savedTexts.reload() });
  // A saved thing other than a text, picked: shared with the customer
  // (saved objects S1), after a yes to sharing what is sensitive in it; a
  // card in the app, its lines on WhatsApp, by the line replies go on.
  const shareSaved = (pick: Suggestion) => {
    // Picked, never dropped without a word.
    if (!canSend) {
      setSendError(new Error(`@${pick.name} was not shared: this chat can't take a message now.`));
      return;
    }
    setSendError(undefined);
    void (async () => {
      try {
        const out = await sendSaved(
          (confirm) =>
            post<CustomerMessage>(`/v1/customer-chats/${id}/messages`, {
              card: { type: "saved", saved: { id: pick.id, owner: pick.savedOwner ?? "business", confirm } },
              client_id: `${Date.now()}-${++localN}`,
              ...(c ? replyLineBody(c, replyLine) : {}),
            }),
          (question) => sure.confirm({ title: question, ok: "Share" }),
        );
        if (!out) return;
        setMessages((cur) => mergeCustomer(cur ?? [], [out]));
        changed.current();
      } catch (e) {
        setSendError(e);
        chat.reload();
      }
    })();
  };
  const mentions = useMentions(text, setText, box, { "@": [], "#": [], saved: savedTexts.saved, savedComplete: savedTexts.complete, wantSaved: savedTexts.want, shareSaved, saveNamed: (name) => saveAs.named(name),
    // A saved file: sent as itself, in the app (saved objects S1).
    // Only the file goes: the words in the box stay there, theirs to send.
    attachSaved: (s) => {
      if (!appOpen) {
        setSendError(new Error(`@${s.name} was not sent: photos and documents go in the app, and this customer isn't chatting in it.`));
        return;
      }
      void getBlob(savedFileURL(s.savedOwner ?? "business", s.id)).then(
        (b) => send({ file: new File([b], s.savedFile?.name ?? s.name, { type: s.savedFile?.type || b.type }), fileWords: "" }),
        (e: unknown) => setSendError(e),
      );
    },
  });
  const typed = (v: string) => {
    setText(v);
    // Refused while either side blocked the other (403, 409): nothing to say.
    if (!app || !appOpen || !v.trim() || Date.now() - lastTyped.current < 4000) return;
    lastTyped.current = Date.now();
    void post(`/v1/customer-chats/${id}/typing`).catch(() => undefined);
  };
  // Each send is its own (its own client_id): a card or a file chosen while
  // another message is on its way goes too, never dropped.
  const send = (extra?: { card?: CardAsk; cardWords?: string; file?: File; fileWords?: string }) => {
    if (editing && !extra) {
      const t = editing;
      const w = text.trim();
      if (!w && !t.caption) return;
      setEditing(undefined);
      setText("");
      if (w !== t.text.trim())
        void saveEdit({
          url: `/v1/customer-chats/${id}/messages/${t.id}`,
          t,
          text: w,
          set: setMessages,
          keepWords: (x) => setText((cur) => (cur.trim() ? cur : x)),
        });
      return;
    }
    const words = extra?.card ? (extra.cardWords ?? "") : extra?.fileWords !== undefined ? extra.fileWords : text.trim();
    const plain = !extra?.card && !extra?.file;
    // Cards and files go in the app whatever line is chosen.
    if ((!words && !extra?.file && !extra?.card) || !(plain ? canSend : appOpen)) return;
    // Ticked to go as an offer: it goes as one, in the app, or not at all.
    // Never as a plain message (on WhatsApp, maybe) because the app line
    // shut or they said no to offers after the tick: refused, with why, the
    // tick taken off and the words kept, so sending again is a choice.
    const offer = plain && asOffer;
    if (offer && !mayOfferNow) {
      setAsOffer(false);
      setSendError(new Error(offerRefused(c ?? {}, appOpen) ?? "Not sent: it can't go as an offer now."));
      return;
    }
    // Enter, as Send: nothing too long for WhatsApp after its 24 hours goes.
    if (plain && tooLong) return;
    const fresh = () => `${Date.now()}-${++localN}`;
    const client = plain ? clientFor(kept.current, words, fresh) : fresh();
    if (plain) kept.current = undefined;
    const file = extra?.file;
    const line: Line = plain && !offer ? replyLine : "app";
    const mine: CustomerMessage = {
      id: `local-${client}`,
      mine: true,
      kind: file ? "media" : extra?.card ? "card" : "text",
      body: words,
      attachment: file ? { kind: file.type.startsWith("image/") ? "photo" : file.type.startsWith("audio/") ? "voice" : "file", type: file.type, size: file.size, name: file.name } : undefined,
      offer,
      read_at: null,
      created_at: new Date().toISOString(),
      local: true,
      line,
    };
    setMessages((cur) => mergeCustomer(cur ?? [], [mine]));
    if (plain) setText("");
    setSendError(undefined);
    void (async () => {
      try {
        let out: CustomerMessage;
        if (file) {
          const form = new FormData();
          form.append("file", file);
          if (words) form.append("text", words);
          form.append("client_id", client);
          out = await upload<CustomerMessage>(`/v1/customer-chats/${id}/files`, form);
        } else
          out = await post<CustomerMessage>(
            `/v1/customer-chats/${id}/messages`,
            extra?.card
              ? { card: extra.card, client_id: client }
              : {
                  text: words,
                  client_id: client,
                  ...(offer ? { offer: true } : c ? replyLineBody(c, line) : {}),
                  ...(line === "app" && !offer ? { preview: linkPreview.choice(words) } : {}),
                },
          );
        if (offer) setAsOffer(false);
        setMessages((cur) =>
          mergeCustomer(
            (cur ?? []).filter((m) => m.id !== mine.id),
            [out],
          ),
        );
        changed.current();
      } catch (e) {
        // Not sent: the words come back to the box. When the answer never
        // came it may have got there: the same words again keep its client_id.
        setMessages((cur) => cur?.filter((m) => m.id !== mine.id));
        if (plain) {
          setText((cur) => (cur === "" ? words : cur));
          if (e instanceof ApiError && mayHaveArrived(e.status)) kept.current = { text: words, client };
        }
        const closedNow = e instanceof ApiError ? erasedWords(e.status, e.message, "business") : null;
        if (closedNow) setErased(closedNow);
        else setSendError(e);
        chat.reload();
      }
    })();
  };

  const owes = owesWords(c?.owes_kobo, c?.open_invoices, naira);
  return (
    <PayFromMessages chat={{ kind: "customer", id, name: c ? customerTitle(c) : undefined }}>
    <section
      className="chat-pane"
      aria-label={`Conversation with ${c ? customerTitle(c) : "a customer"}`}
      data-testid="customer-pane"
    >
      <ChatHead
        onBack={onBack}
        menuLabel="More about this conversation"
        avatar={<ChatAvatar name={c ? customerLetter(c) : "Customer"} />}
        title={c ? customerTitle(c) : "Customer"}
        subtitle={
          c
            ? [
                c.typing ? "" : c.phone && c.phone !== c.name ? phoneWords(c.phone) : "",
                c.typing ? "" : owes,
                appThreadLine({ ...c, lines }),
              ]
                .filter(Boolean)
                .join(" · ")
            : undefined
        }
        items={
          c
            ? (close) => (
                <>
                  {salesOn && <SalesMenuLink w={{ kind: "customer", id }} note={salesNote} onGo={close} />}
                  <button
                    type="button"
                    role="menuitem"
                    onClick={() => {
                      close();
                      void act.run(
                        async () => {
                          await put(`/v1/customer-chats/${id}`, {
                            archived: !c.archived,
                          });
                          changed.current();
                          if (!c.archived) onBack();
                          else chat.reload();
                        },
                        c.archived ? "Brought back to the chats" : "Archived",
                      );
                    }}
                  >
                    {c.archived ? "Unarchive" : "Archive"}
                  </button>
                  <button
                    type="button"
                    role="menuitem"
                    onClick={() => {
                      close();
                      // Muted: its messages tell nobody (no bell, no notification).
                      void act.run(
                        async () => {
                          await put(`/v1/customer-chats/${id}`, {
                            muted: !c.muted,
                          });
                          chat.reload();
                        },
                        c.muted
                          ? "Notifications on for this customer"
                          : "Muted",
                      );
                    }}
                    data-testid="customer-mute"
                  >
                    {c.muted ? "Unmute notifications" : "Mute notifications"}
                  </button>
                  {ordersLink?.available && (
                    <button
                      type="button"
                      role="menuitem"
                      data-testid="customer-orders-link"
                      onClick={async () => {
                        close();
                        const on = !ordersLink.on;
                        if (!on) {
                          const yes = await sure.confirm({
                            title: `Turn off ${customerTitle(c)}’s orders link?`,
                            body: "Their page of orders, invoices and receipts stops opening. Turning it on again makes a new link.",
                            ok: "Turn off",
                          });
                          if (!yes) return;
                        }
                        void act.run(
                          async () => {
                            setOrdersLink(await put<{ available: boolean; on: boolean }>(`/v1/customer-chats/${id}/orders-link`, { on }));
                          },
                          on ? "Orders link on: a new link" : "Orders link off",
                        );
                      }}
                    >
                      Orders link: {ordersLink.on ? "On" : "Off"}
                    </button>
                  )}
                  {appLine && (
                    <button
                      type="button"
                      role="menuitem"
                      data-testid="customer-block"
                      onClick={async () => {
                        close();
                        if (!appLine.blocked) {
                          const yes = await sure.confirm({
                            title: `Block ${customerTitle(c)}${inApp}?`,
                            body: both
                              ? "In the app they will not be able to write to you, and you will not be able to write to them. Their WhatsApp stays as it is. Nothing is deleted."
                              : "They will not be able to write to you, and you will not be able to write to them. Nothing is deleted.",
                            ok: "Block",
                            danger: true,
                          });
                          if (!yes) return;
                        }
                        void act.run(
                          async () => {
                            if (appLine.blocked) await del(`/v1/customer-chats/${id}/block`);
                            else await post(`/v1/customer-chats/${id}/block`);
                            chat.reload();
                            changed.current();
                          },
                          appLine.blocked ? "Unblocked" : "Blocked",
                        );
                      }}
                    >
                      {appLine.blocked ? `Unblock this customer${inApp}` : `Block this customer${inApp}`}
                    </button>
                  )}
                </>
              )
            : undefined
        }
      />
      {sure.node}
      {saveAs.node}
      <ErrorBox error={sendError ?? act.error ?? pollError ?? chat.error} />
      <ChatStream
        items={messages}
        thread={thread}
        hasOlder={hasOlder}
        prefix="customer"
        keyOf={(m) => m.id}
        startsRun={(prev, m) =>
          !prev || prev.mine !== m.mine || prev.sender_name !== m.sender_name
        }
        empty={
          both ? (
            <>Nothing here yet. What this customer writes on WhatsApp or in the app shows here.</>
          ) : app ? (
            <>Nothing here yet. Write first: they read it in the Taskiem app.</>
          ) : cur?.stopped ? (
            <>What they wrote was deleted when they sent STOP.</>
          ) : (
            <>
              Nothing here yet. What this customer writes to your WhatsApp
              number shows here.
            </>
          )
        }
        render={(m, { first }) => isNotice(m) ? (
          <ThreadLine testid="voice-notice">{m.body}</ThreadLine>
        ) : (
          <BubbleShell
            id={m.id}
            mine={m.mine}
            first={first}
            testid="customer-message"
            className={m.card ? "card-bubble" : m.kind === "media" && !m.attachment ? "media-note" : ""}
            what={(m.voice?.words.trim() ? voiceQuote(m.voice.words) : (m.card?.title ?? m.body)).split("\n")[0]?.slice(0, 60) ?? "message"}
            menu={(() => {
              // Copy and Save as… (saved objects S1): the words, or a photo or
              // document as a file thing.
              const words = m.voice ? m.voice.words.trim() : !m.card && !(m.attachment && ["Photo", "Voice note", "File", m.attachment.name].includes(m.body)) && m.kind !== "media" ? m.body : "";
              const file = m.attachment && m.attachment.kind !== "voice" && !m.local ? m.attachment : undefined;
              const kept = !m.mine && !m.local && m.voice?.playable;
              if (m.local || (!words && !file && !kept)) return undefined;
              return (close: () => void) => ({
                actions: (
                  <>
                    {words && <CopyItem text={words} />}
                    {kept && (
                      // For a customer who asks: the words stay.
                      <PopItem icon="trash" onClick={() => (close(), deleteRecording(m.id))}>
                        Delete the recording
                      </PopItem>
                    )}
                    {canSend && canEditReply(m) && <EditItem onClick={() => (close(), startEdit(editTarget(m)))} />}
                    {words && <SaveAsItem text={words} onSave={saveAs.fromWords} close={close} label={file ? "Save the words as…" : "Save as…"} />}
                    {file && (
                      <PopItem
                        icon="note"
                        disabled={saveAs.fileBusy}
                        onClick={() => (close(), saveAs.fromFile(`/v1/customer-chats/${encodeURIComponent(id)}/files/${encodeURIComponent(m.id)}`, file.name ?? "File", file.type))}
                      >
                        {words ? "Save the file as…" : "Save as…"}
                      </PopItem>
                    )}
                    {file?.kind === "photo" && (
                      <PhotoAccountItems
                        url={`/v1/customer-chats/${encodeURIComponent(id)}/files/${encodeURIComponent(m.id)}`}
                        message={m.id}
                        close={close}
                        saveAccount={saveAs.fromPhoto}
                      />
                    )}
                  </>
                ),
              });
            })()}
            after={
              <span className={stampInline(m) ? "stamp inline" : "stamp"}>
                {m.mine && m.sent_as === "template" && (
                  <span
                    className="channel-mark"
                    title="Sent as a WhatsApp message they answer to carry on, more than a day after they last wrote"
                  >
                    as a message to answer ·
                  </span>
                )}
                <EditedMark at={m.edited_at} />
                <time dateTime={m.created_at} title={fmtTime(m.created_at)}>
                  {clock(m.created_at)}
                </time>
                {m.mine && <DeliveryMark m={m} />}
              </span>
            }
          >
            {m.mine && first && m.sender_name && (
              <span className="who">{m.sender_name}</span>
            )}
            {markLines && m.line && (
              <span className="line-of" data-testid="message-line" data-line={m.line}>
                {lineWords(m.line)}
              </span>
            )}
            {m.offer && (
              <span className="pc-offer-mark">
                <Pill tone="plain">Offer</Pill>
              </span>
            )}
            {m.card && (
              <AppCardView
                card={m.card}
                mine={m.mine}
                saveTo="business"
                actions={
                  m.card.receipt || m.card.credit ? (
                    <PaperActions card={m.card} />
                  ) : m.card.claim && m.card.claim.status !== "confirmed" && can("invoice.manage") ? (
                    <ClaimAnswers claim={m.card.claim} who={c ? customerTitle(c) : "the customer"} onDone={() => void pull(false).catch(setPollError)} />
                  ) : cardLink(m.card) ? (
                    <Link className="tk-btn soft" to={cardLink(m.card) ?? "/"}>
                      Open<span className="sr-only"> {m.card.title}</span>
                    </Link>
                  ) : undefined
                }
              />
            )}
            {m.voice && !m.local && <VoiceNoteView v={m.voice} id={m.id} src={staffVoiceURL(id, m.id)} side="business" who={c ? customerTitle(c) : "the customer"} />}
            {m.attachment && !m.voice && (
              <AppAttachmentView
                a={m.attachment}
                src={m.local ? undefined : `/v1/customer-chats/${encodeURIComponent(id)}/files/${encodeURIComponent(m.id)}`}
                who={c ? customerTitle(c) : "the customer"}
                mine={m.mine}
                at={m.created_at}
              />
            )}
            {m.preview && !m.local && <LinkCard p={m.preview} src={`/v1/customer-chats/${encodeURIComponent(id)}/previews/${encodeURIComponent(m.id)}`} />}
            {!m.card && !m.voice && !(m.attachment && ["Photo", "Voice note", "File", m.attachment.name].includes(m.body)) && (
              <span className="text">
                {m.kind === "media" && !m.attachment ? <em>{m.body}</em> : <LinkedWords text={m.body} />}
                {/* Room for the time and ticks in the corner of the last line,
                    whenever they sit on it: else a one-line reply's time
                    covers its last word. */}
                {stampInline(m) && <span className={`stamp-gap tight${m.mine ? " mine" : ""}${m.edited_at ? " edited" : ""}`} aria-hidden="true" />}
              </span>
            )}
            {!m.mine && !m.local && !m.voice && m.answered && (
              <span className="cv-sub answered" data-testid="customer-answered">
                Answered at once: {answeredShort(m.answered)}
              </span>
            )}
            {!m.mine && !m.local && !m.card && !m.voice && m.kind === "text" && <PayChip text={m.body} message={m.id} />}
            {!m.mine && !m.local && m.suggested_order && (
              <OrderInWords o={m.suggested_order} chat={id} msg={m.id} canSend={canSend} onMade={() => void pull(false).catch(setPollError)} onForm={showOrderForm} />
            )}
            {!m.mine && !m.local && m.suggested_plan && (
              <PromiseInWords p={m.suggested_plan} chat={id} msg={m.id} canSend={canSend} onRecorded={() => void pull(false).catch(setPollError)} onReply={() => box.current?.focus()} />
            )}
            {m.mine && m.delivery === "failed" && (
              <span className="customer-failed" role="status">
                Not delivered{m.failure ? `: ${m.failure}` : "."}
              </span>
            )}
          </BubbleShell>
        )}
      />
      {c && <CustomerOrders chatId={c.id} name={customerTitle(c)} canSend={canSend} reloadKey={orderForm} voiceDrafts={voiceDrafts} onChange={() => void pull(false).catch(setPollError)} />}
      {states.length > 0 && (
        <ul className="customer-line-states" aria-label="This customer's lines" data-testid="customer-line-states">
          {states.map((st) => (
            <li key={st.line} data-line={st.line}>
              {st.text}
            </li>
          ))}
        </ul>
      )}
      {both && c && (
        <LineChooser
          lines={lines}
          value={replyLine}
          onChange={setPicked}
          appOpen={appOpen}
        />
      )}
      {moved && canSend && (
        <p className="customer-note warn" role="status" data-testid="line-moved">
          {moved}
        </p>
      )}
      {note && (
        <p
          className={`customer-note ${note.tone}`}
          role="status"
          data-testid="customer-note"
        >
          {note.text}
        </p>
      )}
      {canSend && tooLong && (
        <p
          className="customer-note stop"
          role="alert"
          data-testid="customer-too-long"
        >
          Too long to send now: after a day, a reply can be up to{" "}
          {LATE_REPLY_MAX} characters. This one is {lateLength(text)}.
        </p>
      )}
      {mayOfferNow && (
        <label className="switch-line customer-offer-line">
          <input type="checkbox" checked={asOffer} onChange={(e) => setAsOffer(e.target.checked)} data-testid="customer-as-offer" />{" "}
          <span>Send as an offer{inApp} (they said yes to offers; two a week at most)</span>
        </label>
      )}
      <PayListBar />
      {canSend && <ComposerLinkCard s={linkPreview} />}
      {canSend && editing && (
        <div className="composer-reply composer-editing" data-testid="customer-editing">
          <Icon name="pencil" />
          <span className="quote">
            <strong>Editing message</strong>
            <span className="was">{editing.text}</span>
            {messages?.find((m) => m.id === editing.id)?.line === "whatsapp" && <span className="was">WhatsApp can’t change it: they get your new words as a message.</span>}
          </span>
          <button type="button" className="icon-button small" onClick={stopEdit} title="Cancel the edit">
            <Icon name="close" />
            <span className="sr-only">Cancel the edit</span>
          </button>
        </div>
      )}
      {canSend && (
        <form
          className="composer"
          onSubmit={(e) => {
            e.preventDefault();
            send();
          }}
        >
          {appOpen && (
            <>
              <button
                type="button"
                className="composer-tools"
                aria-label={`Send a card${inApp}: an order, a pay link, a booking or a product`}
                title={both ? "Cards go in the app" : undefined}
                data-testid="customer-cards"
                onClick={() => setCards(true)}
              >
                <Icon name="grid" />
              </button>
              <input
                ref={filePick}
                type="file"
                hidden
                accept={APP_FILES_ACCEPT}
                data-testid="customer-file"
                onChange={(e) => {
                  const f = e.target.files?.[0];
                  e.target.value = "";
                  if (!f) return;
                  if (f.size > BUSINESS_FILES.max || !chatFileOK(f)) {
                    setSendError(new Error(f.size > BUSINESS_FILES.max ? `This file is larger than ${BUSINESS_FILES.maxWords}.` : BUSINESS_FILES.typesMessage));
                    return;
                  }
                  send({ file: f });
                }}
              />
            </>
          )}
          <MentionList m={mentions} />
          <div className="composer-pill">
            <label className="sr-only" htmlFor="customer-text">
              Reply to {c ? customerTitle(c) : "the customer"}
              {both ? ` ${lineWords(replyLine)}` : ""}
            </label>
            <textarea
              id="customer-text"
              ref={box}
              data-chat-box=""
              rows={1}
              maxLength={2000}
              placeholder={both ? `Reply ${lineWords(replyLine)}` : "Reply"}
              value={text}
              onChange={(e) => {
                typed(e.target.value);
                mentions.update(e.target.value, e.target.selectionStart);
              }}
              onKeyDown={(e) => {
                if (mentions.onKeyDown(e)) return;
                if (e.key === "Escape" && editing) {
                  e.preventDefault();
                  stopEdit();
                  return;
                }
                if (e.key === "ArrowUp" && !editing && text === "") {
                  const last = lastEditable(messages);
                  if (last) {
                    e.preventDefault();
                    startEdit(last);
                    return;
                  }
                }
                if (e.key === "Enter" && !e.shiftKey) {
                  e.preventDefault();
                  send();
                }
              }}
            />
            {appOpen && (
              <button type="button" className="icon-button" aria-label={`Send a photo, PDF or sound file${inApp}`} title={both ? "Photos and files go in the app" : "Send a photo or a PDF"} onClick={() => filePick.current?.click()}>
                <Icon name="attach" />
              </button>
            )}
          </div>
          <button
            type="submit"
            className="primary icon-button send-button"
            disabled={editing ? !text.trim() && !editing.caption : !text.trim() || tooLong}
          >
            <Icon name={editing ? "check" : "arrow-up"} />
            <span className="sr-only">{editing ? "Save the edit" : "Send"}</span>
          </button>
        </form>
      )}
      {cards && c && (
        <CardSheet
          chat={id}
          name={customerTitle(c)}
          references={[...new Set((messages ?? []).map((m) => m.card?.reference).filter((r): r is string => !!r))]}
          onClose={() => setCards(false)}
          onSend={(card, words) => send({ card, cardWords: words })}
        />
      )}
    </section>
    </PayFromMessages>
  );
}

/** Where a reply goes, for a customer on both lines: on WhatsApp or in the
 * app, the one that cannot take a message turned off with why. Cards,
 * offers and files go in the app whatever is chosen. */
function LineChooser({
  lines,
  value,
  onChange,
  appOpen,
}: {
  lines: ReturnType<typeof threadLines>;
  value: Line;
  onChange: (l: Line) => void;
  appOpen: boolean;
}) {
  const shut = lines.map((l) => ({ l, why: lineClosed(l) }));
  const open = shut.filter((x) => !x.why);
  return (
    <fieldset className="line-chooser" data-testid="line-chooser" disabled={open.length === 0}>
      <legend className="sr-only">Your reply goes</legend>
      <div className="line-choices">
        <span className="line-label" aria-hidden="true">
          Your reply goes
        </span>
        {shut.map(({ l, why }) => (
          <label key={l.line} className={`line-choice${value === l.line ? " on" : ""}${why ? " off" : ""}`} data-line={l.line}>
            <input
              type="radio"
              name="reply-line"
              value={l.line}
              checked={value === l.line}
              disabled={!!why}
              aria-describedby={why ? `line-why-${l.line}` : undefined}
              onChange={() => onChange(l.line)}
            />
            <span>{lineWords(l.line)}</span>
          </label>
        ))}
      </div>
      {shut
        .filter((x) => x.why)
        .map(({ l, why }) => (
          <p key={l.line} id={`line-why-${l.line}`} className="line-why" data-testid="line-why">
            Not {lineWords(l.line)}: {why}.
          </p>
        ))}
      {value === "whatsapp" && appOpen && <p className="line-why">Cards, offers and files go in the app.</p>}
    </fieldset>
  );
}

/** How far a reply of ours has got: a clock while it goes, one tick once
 * WhatsApp has it, two when it reached their phone (blue once read), and a
 * mark when it could not be delivered. */
function DeliveryMark({ m }: { m: CustomerMessage }) {
  if (m.local || m.delivery === "sending")
    return (
      <span className="ticks pending" role="img" aria-label="Sending">
        <Icon name="clock" />
      </span>
    );
  switch (m.delivery) {
    case "failed":
      return (
        <span className="ticks failed" role="img" aria-label="Not delivered">
          <span aria-hidden="true">!</span>
        </span>
      );
    case "delivered":
      return <Ticks read={false} />;
    case "read":
      return <Ticks read />;
    default:
      return (
        <span className="ticks" role="img" aria-label="Sent">
          <Icon name="tick" />
        </span>
      );
  }
}
