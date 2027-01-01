import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useSavedPicks } from "./SavedPicks";
import { sendSaved } from "./SavedCard";
import { ReportSheet } from "./ReportSheet";
import { SaveAsItem, useSaveAs } from "./SaveAs";
import { PayFromMessages, PayListBar, PhotoAccountItems } from "./PayChip";
import type { Suggestion } from "../lib/mentions";
import { Link, useLocation, useNavigate, useParams } from "react-router-dom";
import { ApiError, get, post, put, upload, del } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { Pill } from "../kit";
import { firstChatAsk } from "../lib/discover";
import { getDraft, setDraft } from "../lib/drafts";
import { clock, listTime } from "../lib/linkchat";
import {
  aboutOrderDraft,
  cardsKey,
  clientFor,
  closedNote,
  confirmButtons,
  confirmedWords,
  personDraftKey,
  erasedWords,
  headLine,
  liveCard,
  cardKicker,
  mayHaveArrived,
  mergeMessages,
  offersQuestion,
  personFileURL,
  personCreditPDF,
  personReceiptPDF,
  phoneNeeded,
  photoURL,
  startProblem,
  stopOffersWords,
  TRANSFER_WARNING,
  trustWords,
  withLatest,
  withoutTool,
  type DoorOrder,
  type KeptSend,
  type OrderConfirmed,
  type PersonChat,
  whatsappHere,
  type PersonMessage,
  type BasketLine,
} from "../lib/personchat";
import { browserEnv, enableYouPush, pushSupport, serverKey, thisSubscription, youPushOn } from "../lib/push";
import { useThread } from "../lib/useThread";
import { EmptyState, ErrorBox, fmtTime, Skeleton, useAction, useLoad } from "../ui";
import { AppAttachmentView, AppCardView } from "./AppCards";
import { starsWords } from "../lib/orderCard";
import { RateSheet } from "./OrderCard";
import { CustomerInvoiceCard } from "./PayByTransfer";
import { BubbleShell, CopyItem, EditedMark, EditItem, PopItem, Ticks } from "./BubbleShell";
import { canEdit, editTarget, lastEditable, saveEdit } from "../lib/edits";
import { ChatAvatar } from "./ChatAvatar";
import { BUSINESS_FILES, ComposerView, useComposer } from "./ChatComposer";
import { LinkCard, LinkedWords, type PreviewChoice } from "./ChatLinks";
import { ChatHead } from "./ChatHead";
import { ChatRow } from "./ChatRow";
import { ChangeNumber } from "./ChangeNumber";
import { ChatStream } from "./ChatStream";
import { useConfirm } from "./ConfirmSheet";
import { WalletPay } from "./WalletPay";
import { showWalletPay } from "../lib/walletPay";
import { BookSheet, loadTheirTools, OrdersSheet, PayButton, ShopSheet, TheirRunCard, TheirToolSheet, ToolsMenu, type CustomerTool, type PersonTool } from "./PersonTools";
import { emptyBag, ShopView } from "./Shop";
import { toast } from "../toast";
import { keepTheirRun, keptTheirRuns, withTheirRuns, type KeptTheirRun } from "../lib/theirRuns";

/** A run of one of their tools, placed in the conversation by its time. */
type TheirRunItem = { id: string; created_at: string; mine: false; theirRun: KeptTheirRun };
type ShownItem = PersonMessage | TheirRunItem;
import { NewChatSheet, ShareToPerson } from "./People";
import { peopleDraft } from "./PeopleChat";
import { photoOf as peoplePhoto, requestsWords, rowKey, rowPath, rowPreview, type ChatList, type ChatListItem } from "../lib/people";
import { usePagedList } from "../lib/usePagedList";
import { chatsPoll, hasBusinessRow, rowsWithChat, typingWords } from "../lib/peoplelive";
import { usePeopleLive } from "./PeopleLive";
import { groupPreview, invitesWords, rowsWithGroup } from "../lib/groups";
import { groupDraft } from "./GroupChat";
import { NewGroupSheet } from "./Groups";
import { MoreRows } from "./MoreRows";
import { ThreadLine, VoiceNoteView } from "./CustomerVoice";
import { deleteVoiceWords, doorVoiceURL, firstOwnVoice, isNotice, TO_STAFF_WHY, toStaffLine, voiceQuote, wentToStaff } from "../lib/customervoice";

// A person's chats with businesses, on their own side (You;
// docs/spec/taskiem-for-everyone.md §7, §8.3, §9, §15): the list, a
// conversation with its tools and cards, starting a chat from a chat link
// or an order, and the storefront orders made with the person's phone.
// The browser chat (§9) is this same screen in a phone's browser.

/** How often an open conversation and the list look for what is new. */
const POLL_MS = 4000;
/** How often the orders an open conversation's cards name are read again. */
const ORDERS_MS = 15000;

/** Where the person gets the Taskiem app: kept from the chat link's page,
 * the one place the server says. */
const APP_KEY = "taskiem.app-url";
export function rememberAppURL(url: string | undefined) {
  if (!url) return;
  try {
    localStorage.setItem(APP_KEY, url);
  } catch {
    // storage blocked: the line is not offered
  }
}
function appURL(): string | null {
  try {
    return localStorage.getItem(APP_KEY);
  } catch {
    return null;
  }
}

const draftKey = personDraftKey;

/** The businesses' photos, as their conversations gave them (the list of
 * chats carries none): shown on their rows once a chat was opened here. */
const PHOTOS_KEY = "taskiem.chat-photos";
function photoOf(business: string): string | undefined {
  try {
    return (JSON.parse(sessionStorage.getItem(PHOTOS_KEY) ?? "{}") as Record<string, string>)[business];
  } catch {
    return undefined;
  }
}
function keepPhoto(business: string, url: string | undefined) {
  try {
    const all = JSON.parse(sessionStorage.getItem(PHOTOS_KEY) ?? "{}") as Record<string, string>;
    if ((all[business] ?? "") === (url ?? "")) return;
    const next = Object.fromEntries(Object.entries(all).filter(([k]) => k !== business));
    if (url) next[business] = url;
    sessionStorage.setItem(PHOTOS_KEY, JSON.stringify(next));
  } catch {
    // Storage blocked: the row shows the letter.
  }
}

/** You's one Chats list (people-chatting §7, §17 Q6): chats with
 * businesses and with people together, latest first, each marked by what
 * it is (archived ones apart), Requests at the top when some wait, and New
 * chat to find someone. */
/** The chats, newest first. `openPath` is set where the list stands beside
 * the open one: its row is lit. */
export function PersonChatList({ openPath = "" }: { openPath?: string }) {
  const [archived, setArchived] = useState(false);
  const [finding, setFinding] = useState(false);
  // Beside a chat the list stays while another opens: the sheet that found
  // someone goes once their chat is the open one.
  useEffect(() => setFinding(false), [openPath]);
  const live = usePeopleLive();
  // A page at a time (200 a page), the first read again every little
  // while (slowly while the live connection tells what changes); each list
  // (archived or not) is its own, so a toggle never shows the other's rows
  // while its own are on their way.
  // Business rows change only by polling (the live connection tells of
  // people chats): every 8 seconds while the list has one.
  const [business, setBusiness] = useState(false);
  const list = usePagedList<ChatList, ChatListItem>(`/v1/me/conversations${archived ? "?archived=1" : ""}`, (r) => r.chats ?? [], rowKey, chatsPoll(live.connected, business, POLL_MS * 2));
  const { patch, reload } = list;
  const hasBusiness = hasBusinessRow(list.rows);
  useEffect(() => setBusiness(hasBusiness), [hasBusiness]);
  // A people chat's change is put in place at once; the list is read again
  // a moment later for what is the whole list's (unread, requests).
  const soon = useRef<number>(undefined);
  useEffect(
    () =>
      live.subscribe((e) => {
        if (e.type === "chat") patch((rows) => rowsWithChat(rows, e.data, archived));
        if (e.type === "group") patch((rows) => rowsWithGroup(rows, e.data, archived));
        if (e.type === "chat" || e.type === "group" || e.type === "group_invite" || e.type === "ready" || (e.type === "gone" && e.data.id === null)) {
          window.clearTimeout(soon.current);
          soon.current = window.setTimeout(reload, 500);
        }
      }),
    [live.subscribe, patch, reload, archived],
  );
  useEffect(() => () => window.clearTimeout(soon.current), []);
  const data = list.head;
  const chats = list.rows ?? [];
  const requests = data?.requests ?? 0;
  const invites = data?.invites ?? 0;
  const [making, setMaking] = useState(false);
  return (
    <section className="card person-chats" aria-labelledby="you-chats">
      <div className="toolbar">
        <h2 id="you-chats" className="grow" style={{ margin: 0 }}>
          {archived ? "Archived chats" : "Chats"}
        </h2>
        {!archived && (
          <button type="button" className="small primary" onClick={() => setFinding(true)} data-testid="people-new-chat-open">
            <Icon name="plus" /> New chat
          </button>
        )}
        {!archived && (
          <button type="button" className="small" onClick={() => setMaking(true)} data-testid="group-new-open">
            <Icon name="members" /> New group
          </button>
        )}
        <button type="button" className="small" aria-pressed={archived} onClick={() => setArchived(!archived)} data-testid="person-archived">
          {archived ? "Back to chats" : "Archived"}
        </button>
      </div>
      {!archived && (
        <div className="people-list-tools">
          <Link className="button small" to="/you/people/search" data-testid="people-search-open">
            <Icon name="search" /> Search messages
          </Link>
          <Link className="button small" to="/you/people/starred" data-testid="people-starred-open">
            <Icon name="star" /> Starred
          </Link>
        </div>
      )}
      <ErrorBox error={list.error} />
      {!archived && requests + invites > 0 && (
        <Link className="people-requests-entry" to="/you/people/requests" data-testid="people-requests-entry">
          <Icon name="inbox" />
          <span className="grow">{invites > 0 && requests === 0 ? "Invites to groups" : "Message requests"}</span>
          <span className="unread-count">
            <span aria-hidden="true">{requests + invites}</span>
            <span className="sr-only">{[requests ? requestsWords(requests) : "", invites ? invitesWords(invites) : ""].filter(Boolean).join(" and ")} waiting</span>
          </span>
        </Link>
      )}
      {!data && !list.error && <Skeleton rows={2} label="Loading your chats…" />}
      {data && list.rows && chats.length === 0 && (
        <EmptyState icon="chat">
          {archived ? "No archived chats." : "Your chats with businesses and people will show here. Find a business in Discover, or start a New chat with someone."}
        </EmptyState>
      )}
      {/* Who is typing, said politely to a screen reader (the rows say "typing…"). */}
      <p className="sr-only" aria-live="polite" data-testid="people-typing-live">
        {typingWords([
          ...chats.filter((c) => c.kind === "person" && live.typing.has(c.id)).map((c) => c.name),
          ...chats.filter((c) => c.kind === "group" && live.groupTyping.has(c.id)).map((c) => `Someone in ${c.name}`),
        ])}
      </p>
      {chats.length > 0 && (
        <ul className="chat-rows" aria-label={archived ? "Archived chats" : "Your chats"} data-testid="person-chats">
          {chats.map((c) => {
            if (c.kind === "group") {
              const g = c.group;
              const draft = groupDraft(c.id);
              const typing = live.groupTyping.has(c.id);
              return (
                <ChatRow
                  key={`group:${c.id}`}
                  to={rowPath(c)}
                  selected={openPath === rowPath(c)}
                  letter={c.name}
                  logo={g?.photo?.url}
                  title={
                    <>
                      {c.name}
                      <span className="sr-only">{g?.mentioned ? " (a group, you were mentioned)" : " (a group)"}</span>
                    </>
                  }
                  mark={
                    <span className="chat-kind" data-testid="chat-kind-group" aria-hidden="true">
                      {g?.mentioned && <span className="group-row-at">@ </span>}
                      Group
                    </span>
                  }
                  time={listTime(c.last_at)}
                  preview={
                    typing ? (
                      <span data-testid="group-row-typing">typing…</span>
                    ) : draft ? (
                      <>
                        <span className="draft">Draft:</span> {draft}
                      </>
                    ) : g ? (
                      groupPreview(g)
                    ) : (
                      c.last
                    )
                  }
                  typing={typing}
                  unread={c.unread}
                  muted={c.muted}
                  testid="group-chat"
                />
              );
            }
            const person = c.kind === "person";
            const draft = person ? peopleDraft(c.id) : getDraft(draftKey(c.id));
            const typing = person && live.typing.has(c.id);
            return (
              <ChatRow
                key={`${c.kind}:${c.id}`}
                to={rowPath(c)}
                  selected={openPath === rowPath(c)}
                letter={c.name}
                logo={person ? peoplePhoto(c.person) : (photoURL(c.photo) ?? (c.business_id ? photoOf(c.business_id) : undefined))}
                title={
                  <>
                    {c.name}
                    <span className="sr-only">{person ? " (a person)" : " (a business)"}</span>
                  </>
                }
                mark={
                  person ? undefined : (
                    <span className="chat-kind" data-testid="chat-kind" aria-hidden="true">
                      Business
                    </span>
                  )
                }
                time={listTime(c.last_at)}
                preview={
                  typing ? (
                    <span data-testid="people-row-typing">typing…</span>
                  ) : draft ? (
                    <>
                      <span className="draft">Draft:</span> {draft}
                    </>
                  ) : (
                    rowPreview(c)
                  )
                }
                typing={typing}
                trust={person ? undefined : trustWords(c.verified) || undefined}
                unread={c.unread}
                muted={c.muted}
                testid={person ? "people-chat" : "person-chat"}
              />
            );
          })}
        </ul>
      )}
      <MoreRows more={list.more} busy={list.loadingMore} onMore={list.loadMore} count={list.rows?.length ?? 0} label="Show more chats" testid="person-chats-more" />
      {finding && <NewChatSheet onClose={() => setFinding(false)} />}
      {making && <NewGroupSheet onClose={() => setMaking(false)} />}
    </section>
  );
}

/** /you/chats/new?code= (a chat link), ?business=&ref= (an order) or
 * ?business=&from=discover (Discover, with &tool= for Their shop or Book):
 * opens the conversation, made or found, and goes to it, with the tool
 * open when one was asked for. A first chat from a card a friend shared or
 * a plain link is asked about before it starts, as Discover asks. */
export function StartChat() {
  const loc = useLocation();
  const nav = useNavigate();
  const { me } = useAuth();
  const [problem, setProblem] = useState<string>();
  // No phone on the account: a business is given it, so it is added here
  // (as the phone app does), then the chat opens.
  const [needsPhone, setNeedsPhone] = useState(false);
  const [adding, setAdding] = useState(false);
  const tried = useRef(false);
  const sure = useConfirm();
  const came = loc.state as { asked?: boolean; name?: string; draft?: string } | null;
  const agreed = useRef(!!came?.asked);
  const start = async () => {
    setProblem(undefined);
    setNeedsPhone(false);
    const q = new URLSearchParams(loc.search);
    const code = q.get("code");
    const business = q.get("business");
    const ref = q.get("ref");
    // Where the chat starts from: an order, Discover, a card a friend shared
    // (people-chatting §10.2: the business sees a new customer, not who
    // shared it), else its shop.
    const asked = q.get("from");
    const from = ref ? "order" : asked === "discover" || asked === "shared" ? asked : "shop";
    const tool = q.get("tool");
    const body = code ? { code } : { business_id: business, from };
    if (!code && !business) {
      setProblem("This page needs a business's chat link.");
      return;
    }
    if (!code && !ref && !agreed.current) {
      const own = await get<{ chats: PersonChat[] }>("/v1/me/chats").then(
        (r) => r.chats.find((c) => c.business === business),
        () => undefined,
      );
      if (!own && !(await sure.confirm(firstChatAsk(came?.name)))) {
        nav("/you", { replace: true });
        return;
      }
      agreed.current = true;
    }
    post<PersonChat>("/v1/me/chats", body).then(
      (c) => {
        const draft = ref ? aboutOrderDraft(ref) : came?.draft;
        if (draft && !getDraft(draftKey(c.id))) setDraft(draftKey(c.id), draft);
        nav(`/you/chats/${c.id}`, { replace: true, state: { notice: c.notice, tool: tool === "shop" || tool === "book" ? tool : undefined } });
      },
      (e: unknown) => {
        setNeedsPhone(e instanceof ApiError && phoneNeeded(e.status, e.message));
        if (e instanceof ApiError && !code && e.status === 404) setProblem("This business can't be reached by chat in Taskiem right now.");
        else if (e instanceof ApiError) setProblem(startProblem(e.status, e.body, e.message.replace(/^./, (x) => x.toUpperCase())));
        else setProblem("The chat could not be opened. Check your connection and try again.");
      },
    );
  };
  useEffect(() => {
    if (tried.current) return;
    tried.current = true;
    void start();
  }, []);
  // Its number is on the account now: the chat opens (tried once for each
  // time it was asked for).
  const phone = me?.user?.phone;
  const phoneAsked = useRef(false);
  useEffect(() => {
    if (!phoneAsked.current || adding || !phone) return;
    phoneAsked.current = false;
    void start();
  }, [phone, adding]);
  return (
    <section className="card" data-testid="start-chat">
      <h1 className="sr-only">Opening the chat</h1>
      {sure.node}
      {problem ? (
        <>
          <p className="error" role="alert">
            {problem}
          </p>
          {needsPhone && (
            <p>
              <button type="button" className="primary" onClick={() => ((phoneAsked.current = true), setAdding(true))} data-testid="start-chat-add-phone">
                Add your phone
              </button>
            </p>
          )}
          <Link to="/you">Back to your chats</Link>
        </>
      ) : (
        <Skeleton rows={2} label="Opening the chat…" />
      )}
      {adding && <ChangeNumber onClose={() => setAdding(false)} />}
    </section>
  );
}

let localN = 0;

/** A photo as a data URL, for its preview while it is sent (the app's
 * content policy allows no blob: images). */
const asDataURL = (f: File) =>
  new Promise<string | undefined>((done) => {
    if (!f.type.startsWith("image/")) return done(undefined);
    const r = new FileReader();
    r.onload = () => done(typeof r.result === "string" ? r.result : undefined);
    r.onerror = () => done(undefined);
    r.readAsDataURL(f);
  });

/** /you/chats/:id: one conversation with a business. */
export function PersonChatPage() {
  const { id = "" } = useParams();
  const loc = useLocation();
  const nav = useNavigate();
  const { logout } = useAuth();
  const chat = useLoad(() => get<PersonChat>(`/v1/me/chats/${encodeURIComponent(id)}`), [id]);
  const [messages, setMessages] = useState<PersonMessage[]>();
  const [hasOlder, setHasOlder] = useState(false);
  // What the last look for news ran into (gone once a look works), and
  // what a send ran into, apart.
  const [pollError, setPollError] = useState<unknown>();
  const [sendError, setSendError] = useState<unknown>();
  // The business erased the person's details: the conversation is closed.
  const [erasedNow, setErased] = useState<string>();
  // A send whose answer never came, its words back in the box: sent again
  // as they are, it keeps its client_id, so it is not there twice.
  const kept = useRef<KeptSend | undefined>(undefined);
  const [notice, setNotice] = useState<string | undefined>(() => (loc.state as { notice?: string } | null)?.notice);
  // A tool asked for on the way in (Their shop or Book from Discover).
  const [tool, setTool] = useState<{ key: PersonTool | "menu"; from?: DOMRect; item?: string; service?: string } | undefined>(() => {
    const t = (loc.state as { tool?: string } | null)?.tool;
    return t === "shop" || t === "book" ? { key: t } : undefined;
  });
  // Once opened, the tool leaves the history's state: a reload, or Back
  // to this chat later, does not open it again.
  useEffect(() => {
    const left = withoutTool(loc.state);
    if (left === undefined) return;
    nav(`${loc.pathname}${loc.search}`, { replace: true, state: left });
  }, []);
  const [reporting, setReporting] = useState(false);
  // Rate your order, from an order's card (busy-day.md phase 6).
  const [rating, setRating] = useState<string>();
  // Their tools (made tools T5): read when the tools button opens.
  const [theirs, setTheirs] = useState<CustomerTool[]>([]);
  const [their, setTheir] = useState<{ tool: CustomerTool; from?: DOMRect; values?: Record<string, unknown>; n: number }>();
  // Their tools' runs, kept in this chat on this browser (build plan H6):
  // each in the conversation in its place, its answer read again.
  const [theirRuns, setTheirRuns] = useState<KeptTheirRun[]>(() => keptTheirRuns(id));
  useEffect(() => setTheirRuns(keptTheirRuns(id)), [id]);
  // A button on an answer opens another of their tools, filled in.
  const openTheirTool = async (command: string, values: Record<string, unknown>) => {
    if (!(await unblockFirst("use this"))) return;
    void (theirs.length > 0 ? Promise.resolve(theirs) : loadTheirTools(id)).then((list) => {
      setTheirs(list);
      const t = list.find((x) => x.command === command);
      if (!t) {
        toast("This isn't available any more.", "error");
        return;
      }
      setTheir((cur) => ({ tool: t, values, n: (cur?.n ?? 0) + 1 }));
    });
  };
  useEffect(() => {
    if (tool?.key !== "menu") return;
    let live = true;
    void loadTheirTools(id).then((t) => {
      if (live) setTheirs(t);
    });
    return () => {
      live = false;
    };
  }, [tool?.key, id]);
  // Share the business, or one of its products, with someone (§10.1).
  const [sharing, setSharing] = useState<{ item?: { id: string; name: string } }>();
  const [orders, setOrders] = useState<DoorOrder[]>();
  const act = useAction();
  const sure = useConfirm();
  const loadingOlder = useRef(false);
  const loadOlderRef = useRef<() => void>(() => undefined);
  const olderCb = useCallback(() => loadOlderRef.current(), []);
  const shown = useMemo<ShownItem[] | undefined>(
    () => (messages ? withTheirRuns<ShownItem>(messages, theirRuns, hasOlder, (r) => ({ id: `their-run:${r.id}`, created_at: r.at, mine: false, theirRun: r })) : undefined),
    [messages, theirRuns, hasOlder],
  );
  const thread = useThread({ items: shown, isMine: (m) => m.mine, hasOlder, loadOlder: olderCb });
  // Come from an order that was invoiced (Orders): at its invoice's card.
  const invoiceAsked = useRef((loc.state as { invoice?: string } | null)?.invoice);
  useEffect(() => {
    const m = invoiceAsked.current && messages?.findLast((x) => x.card?.invoice_id === invoiceAsked.current);
    if (!m) return;
    invoiceAsked.current = undefined;
    const t = window.setTimeout(() => document.querySelector(`[data-msg="${CSS.escape(m.id)}"]`)?.scrollIntoView({ block: "center" }), 0);
    return () => window.clearTimeout(t);
  }, [messages]);
  const base = `/v1/me/chats/${encodeURIComponent(id)}`;
  const c = chat.data;
  const erased = erasedNow ?? c?.closed;

  const pull = useCallback(
    async (first: boolean) => {
      const out = await get<{ messages: PersonMessage[]; more: boolean }>(`${base}/messages`);
      setMessages((cur) => (first ? out.messages : withLatest(cur ?? [], out.messages, out.more)));
      if (first) setHasOlder(out.more);
      setPollError(undefined);
      if (document.visibilityState === "visible" && out.messages.some((m) => !m.mine && !m.read_at)) await post(`${base}/read`).catch(() => undefined);
    },
    [base],
  );
  const reloadChat = chat.reload;
  // The once notice goes above the person's first voice note.
  const firstVoice = firstOwnVoice(messages);
  // Their own voice note's recording, deleted (the business's copy too).
  const deleteRecording = (msg: string) =>
    void (async () => {
      if (!(await sure.confirm(deleteVoiceWords))) return;
      await act.run(async () => {
        await del(`${base}/messages/${encodeURIComponent(msg)}/voice`);
        await pull(false);
      }, "Recording deleted");
    })();
  useEffect(() => {
    setMessages(undefined);
    thread.reset();
    pull(true).catch(setPollError);
    const t = setInterval(() => {
      if (document.visibilityState !== "visible") return;
      pull(false).catch(setPollError);
      reloadChat();
    }, POLL_MS);
    return () => clearInterval(t);
  }, [id, pull]);
  loadOlderRef.current = () => {
    const oldest = messages?.find((m) => !m.local);
    if (!oldest || loadingOlder.current) return;
    loadingOlder.current = true;
    get<{ messages: PersonMessage[]; more: boolean }>(`${base}/messages?before=${encodeURIComponent(oldest.id)}`)
      .then((out) => {
        thread.keepPlace();
        setMessages((cur) => mergeMessages(cur ?? [], out.messages));
        setHasOlder(out.more);
      })
      .catch(setPollError)
      .finally(() => (loadingOlder.current = false));
  };

  // The orders the cards name, for their state, their rider and their
  // Pay: read when a card names another order (or a new card comes), again
  // every little while as long as there are such cards, and soon again
  // when a read fails.
  const ordersKey = cardsKey(messages);
  const loadOrders = useCallback(() => {
    get<{ orders: DoorOrder[] }>(`${base}/orders`).then(
      (r) => setOrders(r.orders),
      () => undefined,
    );
  }, [base]);
  useEffect(() => {
    if (!ordersKey) return;
    let live = true;
    let retry: ReturnType<typeof setTimeout> | undefined;
    const look = (tries: number) =>
      get<{ orders: DoorOrder[] }>(`${base}/orders`).then(
        (r) => live && setOrders(r.orders),
        () => {
          if (live && tries < 3) retry = setTimeout(() => void look(tries + 1), 3000 * (tries + 1));
        },
      );
    void look(0);
    const t = setInterval(() => document.visibilityState === "visible" && void look(3), ORDERS_MS);
    return () => {
      live = false;
      clearInterval(t);
      if (retry) clearTimeout(retry);
    };
  }, [ordersKey, base]);

  // Typing: told at most every few seconds while words are typed. Refused
  // while either side blocked the other (403, 409): nothing to say.
  const lastTyped = useRef(0);
  const typing = (v: string) => {
    if (!v.trim() || Date.now() - lastTyped.current < 4000 || !c || c.blocked || c.blocked_you || erased) return;
    lastTyped.current = Date.now();
    void post(`${base}/typing`).catch(() => undefined);
  };

  const send = async (text: string, file?: File, linkPreview?: PreviewChoice) => {
    const client = file ? `${Date.now()}-${++localN}` : clientFor(kept.current, text, () => `${Date.now()}-${++localN}`);
    kept.current = undefined;
    const preview = file ? await asDataURL(file) : undefined;
    const mine: PersonMessage = {
      id: `local-${client}`,
      mine: true,
      kind: file ? "media" : "text",
      body: text,
      attachment: file ? { kind: file.type.startsWith("image/") ? "photo" : file.type.startsWith("audio/") ? "voice" : "file", type: file.type, size: file.size, name: file.name } : undefined,
      read_at: null,
      created_at: new Date().toISOString(),
      local: true,
      localPreview: preview,
    };
    setMessages((cur) => mergeMessages(cur ?? [], [mine]));
    thread.toBottom?.();
    try {
      let out: PersonMessage;
      if (file) {
        const form = new FormData();
        form.append("file", file);
        if (text) form.append("text", text);
        form.append("client_id", client);
        out = await upload<PersonMessage>(`${base}/files`, form);
      } else out = await post<PersonMessage>(`${base}/messages`, { text, client_id: client, preview: linkPreview });
      setMessages((cur) => mergeMessages((cur ?? []).filter((m) => m.id !== mine.id), [out]));
    } catch (e) {
      // Not sent: the words come back to the box, and why is said. When
      // the answer never came it may have got there: the same words sent
      // again keep its client_id.
      setMessages((cur) => cur?.filter((m) => m.id !== mine.id));
      if (text && !file) {
        composer.setText((cur) => (cur === "" ? text : cur));
        if (e instanceof ApiError && mayHaveArrived(e.status)) kept.current = { text, client };
      }
      const closedNow = e instanceof ApiError ? erasedWords(e.status, e.message, "person") : null;
      if (closedNow) setErased(closedNow);
      else setSendError(e);
      reloadChat();
    }
  };

  const savedTexts = useSavedPicks("share-mine");
  // Save "mum"… in the picker (saved objects S1, part 4): one's own.
  const saveAs = useSaveAs({ onSaved: () => savedTexts.reload() });
  // One's own saved thing other than a text, picked: shared with the
  // business as a card (saved objects S1), after a yes to sharing what is
  // sensitive in it.
  const shareSaved = (pick: Suggestion) =>
    void (async () => {
      setSendError(undefined);
      try {
        const out = await sendSaved(
          (confirm) => post<PersonMessage>(`${base}/messages`, { card: { type: "saved", saved: { id: pick.id, owner: "mine", confirm } }, client_id: `${Date.now()}-${++localN}` }),
          (question) => sure.confirm({ title: question, ok: "Share" }),
        );
        if (!out) return;
        setMessages((cur) => mergeMessages(cur ?? [], [out]));
        thread.toBottom?.();
      } catch (e) {
        const closedNow = e instanceof ApiError ? erasedWords(e.status, e.message, "person") : null;
        if (closedNow) setErased(closedNow);
        else setSendError(e);
        reloadChat();
      }
    })();
  const composer = useComposer<never>({
    // Editing a sent message (chat-previews-and-editing.md §3.2).
    onEdit: (t, text) =>
      void saveEdit({ url: `${base}/messages/${t.id}`, t, text, set: setMessages, keepWords: (w) => composer.keepWords(w) }),
    lastEditable: () => lastEditable(messages),
    draftKey: draftKey(id),
    rules: BUSINESS_FILES,
    // Saved things (saved objects S1): a text's words into the box; the
    // rest shared as cards.
    sources: { "@": [], "#": [], saved: savedTexts.saved, savedComplete: savedTexts.complete, wantSaved: savedTexts.want, shareSaved, saveNamed: (name) => saveAs.named(name) },
    onType: typing,
    onSend: (s) => {
      setSendError(undefined);
      void send(s.text, s.file, s.preview);
    },
    enabled: !!c && !c.blocked && !c.blocked_you && !erased,
    linkChat: `door:${id}`,
    // One of their tools opens as the tools menu closes: one sheet in
    // place of another, so the focus stays in it, not the box behind.
    closes: [!!tool || !!their, reporting, !!sharing],
  });

  // The offers question is asked once: answered, or shown and passed over
  // (the person closes it, or leaves the chat without answering).
  const offersShown = useRef(false);
  const offersDone = useRef(false);
  const askingOffers = !!c?.ask_offers && !c.blocked && !c.blocked_you;
  if (askingOffers) offersShown.current = true;
  useEffect(
    () => () => {
      if (offersShown.current && !offersDone.current) void put(base, { offers_asked: true }).catch(() => undefined);
    },
    [base],
  );

  const change = (body: Record<string, boolean>, said: string | false) =>
    act.run(async () => {
      if ("offers" in body || "offers_asked" in body) offersDone.current = true;
      const r = await put<PersonChat | undefined>(base, body);
      if (r?.offers_refused) setNotice(`${c?.name ?? "This business"} is not taking messages from you, so your answer about offers was not kept.`);
      reloadChat();
    }, said);
  const unblock = () =>
    act.run(async () => {
      await del(`${base}/block`);
      reloadChat();
    }, `${c?.name ?? "This business"} can write to you again`);
  // Ordering, booking and their tools wait while you block them (the
  // server refuses them too): Unblock is offered in their place. What was
  // asked for opens once the chat is read again, unblocked.
  const unblockFirst = async (to: string): Promise<boolean> => {
    if (!c?.blocked) return true;
    if (!(await sure.confirm({ title: `You blocked ${c.name}`, body: `Unblock them to ${to}.`, ok: "Unblock" }))) return false;
    await unblock();
    return true;
  };
  const block = async () => {
    if (!c) return;
    if (c.blocked) {
      await unblock();
      return;
    }
    const yes = await sure.confirm({
      title: `Block ${c.name}?`,
      body: `${c.name} will not be able to write to you, and you will not be able to write to them. Nothing is deleted: they keep their copy of this chat for your orders.`,
      ok: "Block",
      danger: true,
    });
    if (!yes) return;
    await act.run(async () => {
      await post(`${base}/block`);
      reloadChat();
    }, `Blocked ${c.name}`);
  };
  const signOut = async () => {
    const yes = await sure.confirm({ title: "Sign out of Taskiem?", body: "On a phone others use, sign out when you are done. Your chats stay with your account.", ok: "Sign out" });
    if (yes) await logout();
  };

  const name = c?.name ?? "the business";
  const closed = erased ?? (c ? closedNote(c) : null);
  const app = appURL();
  // Confirm or Confirm and pay under an order sent to confirm: kept as
  // your message and taken as your yes; Confirm and pay offers its page.
  // A shop's button (the business asks which shop you pick it up from)
  // is your yes collected there; Confirm on such an order answers
  // choose_place, and the shops are asked in the chat.
  const confirmOrder = (button: string, draft: string, pay: boolean, place?: string) =>
    act.run(async () => {
      const r = await post<OrderConfirmed>(`${base}/orders/confirm`, { button, client_id: `confirm:${draft}:${place ? `place:${place}` : pay ? "pay" : "yes"}` });
      toast(confirmedWords(r, name), r.status === "choose_place" ? "info" : "success", r.url ? { href: r.url, linkText: "Pay now" } : {});
      await pull(false).catch(setPollError);
      loadOrders();
    }, false);
  // Paid from the wallet: the cards and their orders are read again.
  const paidAgain = () => {
    loadOrders();
    pull(false).catch(setPollError);
  };
  const ordersByRef = new Map((orders ?? []).map((o) => [o.reference, o]));
  const photo = photoURL(c?.photo);
  const trust = trustWords(c?.verified);
  useEffect(() => {
    if (c?.business) keepPhoto(c.business, photo);
  }, [c?.business, photo]);
  const openTool = async (key: "shop" | "book", from?: DOMRect, extra?: { item?: string; service?: string }) => {
    if (await unblockFirst(key === "shop" ? "order" : "book")) setTool({ key, from, ...extra });
  };
  // The shop's bag at its checkout, and whether an order went from it.
  const [checkout, setCheckout] = useState<BasketLine[]>();
  const placedFromShop = useRef(false);

  return (
    // A photo's Pay this account, for a business's people who may pay (the
    // app's my_chat.dart): the chip's sheet, though no chip shows here.
    <PayFromMessages chat={{ kind: "person", id, name: c?.name }}>
    <section className="chat-pane person-pane" aria-label={`Conversation with ${name}`} data-testid="person-pane" onKeyDown={composer.onPaneKeyDown} {...composer.dropProps}>
      <h1 className="sr-only">{c ? `Chat with ${c.name}` : "Chat"}</h1>
      <ChatHead
        onBack={() => nav("/you")}
        menuLabel="More about this conversation"
        avatar={<ChatAvatar name={name} logo={photo} />}
        actions={
          c && (
            <button type="button" className="icon-button" aria-label="Their shop" onClick={() => void openTool("shop")} data-testid="person-shop">
              <Icon name="store" />
            </button>
          )
        }
        title={c?.name ?? "Chat"}
        subtitle={
          c ? (
            <>
              <span data-testid="person-head-line">{headLine(c)}</span>
              {trust && (
                <span className="pc-trust" data-testid="person-trust" title={trust}>
                  {trust}
                </span>
              )}
              {whatsappHere(c) && (
                <span className="pc-wa-here" data-testid="person-whatsapp-here">
                  {whatsappHere(c)}
                </span>
              )}
            </>
          ) : undefined
        }
        items={
          c
            ? (close) => (
                <>
                  <button type="button" role="menuitem" onClick={() => (close(), void change({ muted: !c.muted }, c.muted ? "Notifications on" : "Muted"))}>
                    {c.muted ? "Unmute notifications" : "Mute notifications"}
                  </button>
                  <button
                    type="button"
                    role="menuitem"
                    onClick={() => {
                      close();
                      void change({ archived: !c.archived }, c.archived ? "Back in your chats" : "Archived").then((ok) => ok && !c.archived && nav("/you"));
                    }}
                  >
                    {c.archived ? "Unarchive" : "Archive"}
                  </button>
                  <button type="button" role="menuitem" onClick={() => (close(), void change({ offers: c.offers !== "yes" }, c.offers === "yes" ? `No more offers from ${c.name}` : `You'll get offers from ${c.name}`))}>
                    {c.offers === "yes" ? stopOffersWords(c.name) : `Get offers from ${c.name}`}
                  </button>
                  <button type="button" role="menuitem" onClick={() => (close(), setSharing({}))} data-testid="person-share">
                    Share {c.name} with someone
                  </button>
                  <button type="button" role="menuitem" onClick={() => (close(), void block())} data-testid="person-block">
                    {c.blocked ? `Unblock ${c.name}` : `Block ${c.name}`}
                  </button>
                  <button type="button" role="menuitem" onClick={() => (close(), setReporting(true))}>
                    Report
                  </button>
                  <button type="button" role="menuitem" onClick={() => (close(), void signOut())} data-testid="person-sign-out">
                    Sign out
                  </button>
                </>
              )
            : undefined
        }
      />
      {notice && (
        <div className="notice pc-notice" role="status" data-testid="person-notice">
          <span className="grow">{notice}</span>
          <button type="button" className="small" onClick={() => setNotice(undefined)}>
            OK
          </button>
        </div>
      )}
      <ErrorBox error={sendError ?? act.error ?? pollError ?? chat.error} />
      <ChatStream
        items={shown}
        thread={thread}
        hasOlder={hasOlder}
        prefix="person"
        keyOf={(m) => m.id}
        startsRun={(prev, m) => !prev || prev.mine !== m.mine}
        empty={<>Say hello to {name}. They will answer here.</>}
        render={(m, { first }) => {
          if ("theirRun" in m)
            return (
              <BubbleShell id={m.id} mine={false} first={first} testid="person-their-run" className="card-bubble" what={m.theirRun.name}>
                <TheirRunCard chat={id} run={m.theirRun} onOpen={(command, values) => void openTheirTool(command, values)} />
              </BubbleShell>
            );
          if (isNotice(m)) return <ThreadLine testid="voice-notice">{m.body}</ThreadLine>;
          const ord = m.card?.reference && m.card.type !== "invoice" ? ordersByRef.get(m.card.reference) : undefined;
          // An order's or a delivery's card shows where the order is now.
          const card = m.card ? liveCard(m.card, ord) : undefined;
          const caption = m.voice ? "" : m.attachment ? (["Photo", "Voice note", "File", m.attachment.name].includes(m.body) ? "" : m.body) : card ? "" : m.body;
          const warn = !m.mine && !!m.warn_transfer;
          // The time sits in the corner of the last line of words; under a card,
          // a file, a warning or Stop offers it has a row of its own.
          const inline = !!caption && !(m.offer && c?.offers === "yes") && !warn;
          return (
            <>
            {c?.voice_notice && m.id === firstVoice && <ThreadLine testid="voice-notice">{c.voice_notice}</ThreadLine>}
            <BubbleShell
              id={m.id}
              mine={m.mine}
              first={first}
              testid="person-message"
              className={`${card ? "card-bubble" : ""}${m.offer ? " offer-bubble" : ""}`.trim()}
              what={(m.voice?.words.trim() ? voiceQuote(m.voice.words) : (card?.title ?? m.body)).split("\n")[0]?.slice(0, 60) ?? "message"}
              menu={(() => {
                // Copy and Save as… (saved objects S1): the words, or a photo
                // or document as a file thing.
                const words = m.voice ? m.voice.words.trim() : !card && !(m.attachment && ["Photo", "Voice note", "File", m.attachment.name].includes(m.body)) ? m.body : "";
                const file = m.attachment && m.attachment.kind !== "voice" && !m.local ? m.attachment : undefined;
                const kept = m.mine && !m.local && m.voice?.playable;
                if (m.local || (!words && !file && !kept)) return undefined;
                return (close: () => void) => ({
                  actions: (
                    <>
                      {words && <CopyItem text={words} />}
                      {kept && (
                        <PopItem icon="trash" onClick={() => (close(), deleteRecording(m.id))}>
                          Delete the recording
                        </PopItem>
                      )}
                      {canEdit(m) && <EditItem onClick={() => (close(), composer.startEdit(editTarget(m)))} />}
                      {words && <SaveAsItem text={words} onSave={saveAs.fromWords} close={close} label={file ? "Save the words as…" : "Save as…"} />}
                      {file && (
                        <PopItem icon="note" disabled={saveAs.fileBusy} onClick={() => (close(), saveAs.fromFile(personFileURL(id, m.id), file.name ?? "File", file.type))}>
                          {words ? "Save the file as…" : "Save as…"}
                        </PopItem>
                      )}
                      {file?.kind === "photo" && <PhotoAccountItems url={personFileURL(id, m.id)} message={m.id} close={close} saveAccount={saveAs.fromPhoto} />}
                    </>
                  ),
                });
              })()}
              after={
                <span className={inline ? "stamp inline" : "stamp"}>
                  <EditedMark at={m.edited_at} />
                  <time dateTime={m.created_at} title={fmtTime(m.created_at)}>
                    {clock(m.created_at)}
                  </time>
                  {m.mine &&
                    (m.local ? (
                      <span className="ticks pending" role="img" aria-label="Sending">
                        <Icon name="clock" />
                      </span>
                    ) : (
                      <Ticks read={!!m.read_at} />
                    ))}
                </span>
              }
            >
              {!m.mine && first && m.sender_name && <span className="who">{m.sender_name}</span>}
              {m.line === "whatsapp" && (
                <span className="line-of" data-testid="person-on-whatsapp">
                  on WhatsApp
                </span>
              )}
              {m.offer && (
                <span className="pc-offer-mark">
                  <Pill tone="plain">Offer</Pill>
                </span>
              )}
              {card && card.type === "invoice" && card.invoice_id && !m.mine && (
                // Paid by transfer from the chat (the payments flow, part 1).
                <CustomerInvoiceCard chat={id} business={c?.business ?? id} name={name} card={card} mine={m.mine} />
              )}
              {card && !(card.type === "invoice" && card.invoice_id && !m.mine) && (
                <AppCardView
                  card={card}
                  mine={m.mine}
                  onRate={card.type === "order" && card.reference ? () => setRating(card.reference) : undefined}
                  actions={
                    (card.type === "pay" || card.type === "invoice") && card.url ? (
                      <>
                        <a className="tk-btn primary" href={card.url} target="_blank" rel="noopener noreferrer">
                          Pay<span className="sr-only"> {card.title}</span>
                        </a>
                        {/* A pay link's order, paid from the wallet. */}
                        {card.type === "pay" && card.reference && c && showWalletPay(ord ?? card) && (
                          <WalletPay
                            pays={{ order: { business_id: c.business, reference: card.reference } }}
                            amountKobo={ord?.due_kobo}
                            what={card.title}
                            onPaid={paidAgain}
                            onChanged={paidAgain}
                          />
                        )}
                      </>
                    ) : card.type === "receipt" && card.receipt ? (
                      // A receipt Taskiem made for the business (§6.7): its check page and PDF.
                      <>
                        {card.receipt.link && (
                          <a className="tk-btn" href={card.receipt.link} target="_blank" rel="noopener noreferrer">
                            View receipt<span className="sr-only"> {card.reference}</span>
                          </a>
                        )}
                        <a className="tk-btn" href={personReceiptPDF(id, card.receipt.id)} target="_blank" rel="noopener noreferrer">
                          Download PDF<span className="sr-only"> {card.reference}</span>
                        </a>
                      </>
                    ) : card.type === "credit" && card.credit ? (
                      // A credit note Taskiem made for the business: its check page and PDF.
                      <>
                        {card.credit.link && (
                          <a className="tk-btn" href={card.credit.link} target="_blank" rel="noopener noreferrer">
                            View credit note<span className="sr-only"> {card.reference}</span>
                          </a>
                        )}
                        <a className="tk-btn" href={personCreditPDF(id, card.credit.id)} target="_blank" rel="noopener noreferrer">
                          Download PDF<span className="sr-only"> {card.reference}</span>
                        </a>
                      </>
                    ) : card.type === "order" && ord?.pay ? (
                      <PayButton chat={id} order={ord} businessId={c?.business} inline={false} onPaid={paidAgain} />
                    ) : card.type === "order" && ord?.pay_how ? (
                      <span className="tk-row-sub" data-testid="order-pay-how">
                        {ord.pay_how}
                      </span>
                    ) : card.type === "rate" && card.reference ? (
                      <>
                        {card.rated && (
                          <span className="tk-row-sub" data-testid="rate-card-rated">
                            {card.rated.removed ? "Taskiem removed your rating" : `You rated it: ${starsWords(card.rated.stars)}`}
                          </span>
                        )}
                        {(!card.rated || (card.rated.change && !card.rated.removed)) && (
                          <button type="button" className={card.rated ? "tk-btn" : "tk-btn primary"} onClick={() => setRating(card.reference)} data-testid="rate-card-rate">
                            {card.rated ? "Change your rating" : `Rate your ${cardKicker(card).toLowerCase()}`}
                            <span className="sr-only"> {card.reference}</span>
                          </button>
                        )}
                      </>
                    ) : card.type === "booking" && !card.reference && card.service_id ? (
                      <button type="button" className="tk-btn primary" onClick={(e) => void openTool("book", e.currentTarget.getBoundingClientRect(), { service: card.service_id })}>
                        Book<span className="sr-only"> {card.title}</span>
                      </button>
                    ) : card.type === "product" && card.item_id ? (
                      <button type="button" className="tk-btn primary" onClick={(e) => void openTool("shop", e.currentTarget.getBoundingClientRect(), { item: card.item_id })}>
                        Order<span className="sr-only"> {card.title}</span>
                      </button>
                    ) : undefined
                  }
                />
              )}
              {m.voice && !m.local && <VoiceNoteView v={m.voice} id={m.id} src={doorVoiceURL(id, m.id)} side="person" who={name} />}
              {m.attachment && !(m.voice && !m.local) && <AppAttachmentView a={m.attachment} at={m.created_at} src={m.local ? undefined : personFileURL(id, m.id)} preview={m.localPreview} who={name} mine={m.mine} />}
              {m.preview && !m.local && <LinkCard p={m.preview} src={`/v1/me/chats/${encodeURIComponent(id)}/previews/${encodeURIComponent(m.id)}`} />}
              {caption && (
                <span className="text">
                  <LinkedWords text={caption} />
                  {inline && <span className={`stamp-gap${m.mine ? " mine" : ""}${m.edited_at ? " edited" : ""}`} aria-hidden="true" />}
                </span>
              )}
              {(() => {
                const btns = confirmButtons(m);
                if (!btns) return null;
                return (
                  btns.places ? (
                  <span className="pc-confirm pc-confirm-places" role="group" aria-label="Which shop will you pick it up from?" data-testid="order-confirm-places">
                    {btns.places.map((p) => (
                      <button
                        key={p.id}
                        type="button"
                        className="tk-btn"
                        disabled={act.busy}
                        onClick={() => void confirmOrder(p.button, btns.draft, false, p.id)}
                      >
                        <span className="pc-confirm-place-name">{p.name}</span>
                        {p.address && <span className="pc-confirm-place-line">{p.address}</span>}
                      </button>
                    ))}
                  </span>
                  ) : (
                  <span className="pc-confirm" role="group" aria-label="Confirm the order" data-testid="order-confirm">
                    <button type="button" className={`tk-btn${btns.pay ? "" : " primary"}`} disabled={act.busy} onClick={() => void confirmOrder(btns.confirm, btns.draft, false)}>
                      Confirm
                    </button>
                    {btns.pay && (
                      <button type="button" className="tk-btn primary" disabled={act.busy} onClick={() => void confirmOrder(btns.pay ?? "", btns.draft, true)}>
                        Confirm and pay
                      </button>
                    )}
                  </span>
                  )
                );
              })()}
              {warn && (
                <span className="pc-transfer-warn" role="note" data-testid="transfer-warning">
                  <Icon name="warn" />
                  <span>{TRANSFER_WARNING}</span>
                </span>
              )}
              {m.offer && c?.offers === "yes" && (
                <button type="button" className="link pc-stop-offers" onClick={() => void change({ offers: false }, `No more offers from ${name}. Messages about your orders still come.`)}>
                  {stopOffersWords(name)}
                </button>
              )}
            </BubbleShell>
            {m.mine && !m.local && m.voice && wentToStaff(m.voice) && (
              <ThreadLine testid="voice-to-staff" sub={TO_STAFF_WHY}>
                {m.voice.quiet || toStaffLine(name)}
              </ThreadLine>
            )}
            </>
          );
        }}
        tail={
          c && askingOffers ? (
            <div className="tk-alert pc-offers" role="group" aria-label={offersQuestion(c.name)} data-testid="offers-question">
              <span className="tk-alert-words">
                <span className="tk-alert-title">{offersQuestion(c.name)}</span>
                <span className="tk-alert-line">News and offers, at most two a week. Messages about your orders come either way. You can change this in the menu.</span>
              </span>
              <span className="tk-alert-acts">
                <button type="button" className="tk-alert-go" disabled={act.busy} onClick={() => void change({ offers: true }, `You'll get offers from ${c.name}`)}>
                  Yes
                </button>
                <button type="button" className="tk-alert-soft" disabled={act.busy} onClick={() => void change({ offers: false }, "No offers")}>
                  No
                </button>
                <button type="button" className="link" disabled={act.busy} onClick={() => void change({ offers_asked: true }, false)} data-testid="offers-not-now">
                  Not now
                </button>
              </span>
            </div>
          ) : undefined
        }
      />
      <PayListBar />
      {closed ? (
        <p className="customer-note stop" role="status" data-testid="person-closed">
          {closed}{" "}
          {c?.blocked && !erased && (
            <button type="button" className="link" disabled={act.busy} onClick={() => void unblock()} data-testid="person-unblock">
              Unblock<span className="sr-only"> {c.name}</span>
            </button>
          )}
        </p>
      ) : (
        c && (
          <ComposerView
            c={composer}
            busy={false}
            prefix="person"
            textId="person-text"
            textLabel={`Message ${c.name}`}
            lead={
              <button
                type="button"
                className="composer-tools"
                aria-label="Open tools"
                data-testid="person-tools-button"
                onClick={(e) => setTool({ key: "menu", from: e.currentTarget.getBoundingClientRect() })}
              >
                <Icon name="grid" />
              </button>
            }
          />
        )
      )}
      {c && !closed && <TellMe />}
      {app && (
        <p className="pc-app-line" data-testid="get-app-line">
          <a href={app} target="_blank" rel="noopener noreferrer">
            Get the Taskiem app for your chats with every business
          </a>
        </p>
      )}
      {c && tool?.key === "menu" && (
        <ToolsMenu
          business={c.name}
          onClose={() => setTool(undefined)}
          onPick={(k, from) => setTool({ key: k, from })}
          theirs={theirs}
          onTheirs={(t, from) => {
            setTool(undefined);
            setTheir((cur) => ({ tool: t, from, n: (cur?.n ?? 0) + 1 }));
          }}
        />
      )}
      {c && !c.blocked && their && (
        <TheirToolSheet
          key={their.n}
          chat={id}
          start={{ tool: their.tool, values: their.values }}
          from={their.from}
          onStarted={(r) => {
            setTheir(undefined);
            setTheirRuns(keepTheirRun(id, r));
          }}
          onClose={() => setTheir(undefined)}
        />
      )}
      {c && !c.blocked && tool?.key === "shop" && (
        // The shop, over the chat (Shop.tsx): to browse, then check out in
        // the shop's sheet.
        <ShopView
          chat={id}
          business={c.name}
          businessId={c.business || id}
          logo={photo}
          startItem={tool.item}
          onClose={() => setTool(undefined)}
          onAsk={(words) => {
            setTool(undefined);
            composer.setText(words);
          }}
          onShare={(it) => {
            setTool(undefined);
            setSharing({ item: it });
          }}
          onCheckout={(lines) => setCheckout(lines)}
        />
      )}
      {c && !c.blocked && checkout && (
        <ShopSheet
          chat={id}
          business={c.name}
          businessId={c.business}
          basket={checkout}
          onClose={() => {
            setCheckout(undefined);
            // Placed: back to the chat, where the order is.
            if (placedFromShop.current) {
              placedFromShop.current = false;
              setTool(undefined);
            }
          }}
          onPlaced={() => {
            placedFromShop.current = true;
            emptyBag(id);
            void pull(false);
            loadOrders();
          }}
        />
      )}
      {c && !c.blocked && tool?.key === "book" && (
        <BookSheet
          chat={id}
          business={c.name}
          from={tool.from}
          startService={tool.service}
          onClose={() => setTool(undefined)}
          onBooked={() => {
            void pull(false);
            loadOrders();
          }}
        />
      )}
      {c && (tool?.key === "orders" || tool?.key === "pay") && <OrdersSheet chat={id} business={c.name} businessId={c.business} from={tool.from} only={tool.key === "pay" ? "pay" : undefined} onClose={() => setTool(undefined)} />}
      {c && sharing && (
        <ShareToPerson
          card={sharing.item ? { type: "product", business_id: c.business, item_id: sharing.item.id } : { type: "business", business_id: c.business }}
          what={sharing.item ? sharing.item.name : c.name}
          onClose={() => setSharing(undefined)}
        />
      )}
      {rating && (
        <RateSheet
          chat={id}
          reference={rating}
          onClose={() => setRating(undefined)}
          onRated={() => void pull(false).catch(setPollError)}
        />
      )}
      {c && reporting && (
        <ReportSheet
          path={`/v1/me/chats/${encodeURIComponent(id)}/report`}
          business={c.name}
          onClose={() => setReporting(false)}
          next={
            c.blocked
              ? undefined
              : {
                  words: `Block ${c.name}`,
                  go: () => {
                    setReporting(false);
                    void block();
                  },
                }
          }
        />
      )}
      {sure.node}
      {saveAs.node}
    </section>
    </PayFromMessages>
  );
}

/** "Tell me when they answer" (§9): this browser is registered as the
 * person's own device, so a business's answer is pushed here (and not
 * texted). Where the browser cannot take a push (an iPhone's browser not
 * on the Home Screen, or the server has no keys), they are texted. */
export function TellMe({ people = false }: { people?: boolean }) {
  const [state, setState] = useState<"look" | "ask" | "busy" | "on" | "text" | "denied" | "failed">("look");
  useEffect(() => {
    let live = true;
    void (async () => {
      if (pushSupport(browserEnv()) !== "yes") return live && setState("text");
      if (!(await serverKey())) return live && setState("text");
      const on = youPushOn() && !!(await thisSubscription());
      if (live) setState(on ? "on" : "ask");
    })();
    return () => {
      live = false;
    };
  }, []);
  if (state === "look") return null;
  // A person's answer is never texted: where this browser can't take a
  // push, nothing is offered (people-chatting §7).
  if (people && (state === "text" || state === "denied")) return null;
  return (
    <p className="pc-push-line" data-testid="tell-me-line" role="status">
      {state === "ask" || state === "busy" || state === "failed" ? (
        <>
          {state === "failed" && "That did not work. "}
          <button
            type="button"
            className="link"
            disabled={state === "busy"}
            data-testid="tell-me"
            onClick={() => {
              setState("busy");
              void enableYouPush().then((r) => setState(r.ok ? "on" : r.why === "denied" ? "denied" : r.why === "failed" ? "failed" : "text"));
            }}
          >
            Tell me when they answer
          </button>
        </>
      ) : state === "on" ? (
        "We'll tell you on this device when they answer."
      ) : state === "denied" ? (
        "Notifications are blocked in this browser. We may text you when someone there answers, at most once an hour."
      ) : (
        "We may text you when someone there answers, at most once an hour."
      )}
    </p>
  );
}
