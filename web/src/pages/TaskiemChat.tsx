import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { PayrollRunCard } from "./PayrollRun";
import { parsePayrollCard } from "../lib/payrollrun";
import { PayslipChatCard } from "./Payslip";
import { PayrollAddCard } from "./PayrollTeam";
import { parseAddCard } from "../lib/payrollteam";
import { parsePayslipCard } from "../lib/payslip";
import { SaleChatCard } from "./ChatSaleCard";
import { parseSaleCard } from "../lib/salecard";
import { useSavedPicks } from "./SavedPicks";
import { SmartoChatCard, smartoSheetOf, SmartoSheets, type SmartoSheetOf } from "./SmartoCard";
import { appPath, appsPage, findApp, parseAppCard, type PersonApp } from "../lib/bizapps";
import { parseSmarto, saysSmarto } from "../lib/smarto";
import { AppChatCard, AppMark, AppSheets, useAppPicks, type AppSheetOf } from "./BizAppCard";
import { useLocation, useNavigate, Link, useSearchParams } from "react-router-dom";
import { TOOLS, type ToolKey } from "../lib/tools";
import { DiaryLine } from "../kit";
import { ChatBuySlip } from "./ChatBuySlip";
import { ChatApprovalCard } from "./ChatApprovalCard";
import { useChatTools } from "../lib/useChatTools";
import { useThread } from "../lib/useThread";
import { ThreadJump } from "./ThreadParts";
import { ChatStream } from "./ChatStream";
import { ChatHead } from "./ChatHead";
import { ReadMore, useFold } from "./ReadMore";
import { ComposerView, TASKIEM_FILES, useComposer } from "./ChatComposer";
import { AlertCards, useChatAlerts } from "./ChatAlerts";
import { BriefingCard, ChartCard } from "./ChatStaff";
import { MenuCard, parseMenu } from "./ChatMenu";
import { useAuth } from "../auth";
import { asksBriefing, showBriefing, type SalesChart } from "../lib/staff";
import { TasksSheet } from "./Tasks";
import { CustomersSheet } from "./CustomerChatSettings";
import { ChatExpenseCard, ChatSpendingCard } from "./ChatExpenseCard";
import { parseExpense, parseSpending } from "../lib/chatexpense";
import { ChatMoneyWeekCard } from "./ChatMoneyWeekCard";
import { parseMoneyWeek } from "../lib/moneyweek";
import { ChatLeakCard } from "./ChatLeakCard";
import { ChatPageOrderCard } from "./ChatPageOrderCard";
import { parsePageOrder } from "../lib/pageorder";
import { ChatOrderDayCard, OrdersBar, useOrdersToday } from "./ChatOrderDay";
import { parseOrderDay } from "../lib/orderDay";
import { areaOn } from "../lib/areas";
import { parseLeak } from "../lib/chatleak";
import { ChatAccountCard } from "./ChatAccountCard";
import { parseAccountCard } from "../lib/chataccount";
import { MatchedMessage, MoneyInChatCard } from "./ChatMoneyInCard";
import { DebtPaidChatCard, DebtorsChatCard } from "./ChatOwing";
import { OWING_CHANGED, parseDebtPaid, parseDebtors } from "../lib/owing";
import { parseMatched, parseMoneyIn } from "../lib/moneyincard";

/** A chart message's numbers, or undefined when they cannot be read. */
function parseChart(text: string): SalesChart | undefined {
  try {
    const v = JSON.parse(text) as SalesChart;
    return Array.isArray(v.bars) ? v : undefined;
  } catch {
    return undefined;
  }
}
import { BubbleShell, CopyItem, PopItem, Ticks } from "./BubbleShell";
import { HeardNote, HeardQuote, TaskiemVoiceNote } from "./ChatVoiceNote";
import { useConfirm } from "./ConfirmSheet";
import {
  deleteTaskiemVoice,
  heardWords,
  taskiemVoiceURL,
  voiceNoteState,
} from "../lib/taskiemvoice";
import { SaveAsItem, useSaveAs } from "./SaveAs";
import { useChatLive } from "./ChatLive";
import { ApiError, del, get, post, upload } from "../api";
import type { Conversation } from "../lib/linkchat";
import { categoriesOf } from "../lib/mentions";
import {
  cardRefs,
  knownRefs,
  productRefs,
  refParts,
  refSources,
  type ChatRef,
  type KnownRef,
} from "../lib/refs";
import { RefCard } from "./ChatRefCard";
import { customerKey } from "../lib/customerchat";
import type { StockItem, StockView } from "../lib/stock";
import { priceWords, type SupplierPrices } from "../lib/pricelists";
import { Icon, TaskiemMark } from "../icons";
import { clock } from "../lib/linkchat";
import {
  boldParts,
  forgetInflight,
  inflight,
  inflightOutcome,
  keepInflight,
  mergeTaskiem,
  NIL,
  type TaskiemMessage,
} from "../lib/taskiemchat";
import { slipsMove, yesTo } from "../lib/buyslip";
import { markSeen, seenAt, unreadAfter } from "../lib/taskiemSeen";
import { setDraft } from "../lib/drafts";
import { toast } from "../toast";
import { ErrorBox, errorText, fmtTime, useAction, useLoad } from "../ui";
import { PayChatCard, PayDiaryState, PayReadyCard } from "./PayDiary";
import { LinkedWords } from "./ChatLinks";
import { LowStockCard, ReorderAnswer } from "./ChatStockCard";
import { parseLowStock, parseReorder } from "../lib/lowstock";

// The Taskiem conversation on the web (business links L3, §5.5): the
// person's own conversation with Taskiem, the one they have on WhatsApp,
// with the same words (status, orders, cash in, invoice …) and the same
// history from every channel. It is the same chat as a business's, in what
// it scrolls, sends and looks like (ChatStream, ComposerView); what differs
// is its content: Taskiem's answers carry reply buttons, a message may have
// come from WhatsApp, Telegram or Slack, and "typing…" is Taskiem preparing
// an answer.

const EVERY_MS = 5000;
/** The newest page, and a page older, as the API gives them. */
const PAGE = 50;
/** No order to be paid later on a slip yet. */
const NONE: ReadonlySet<string> = new Set();
const CHANNEL: Record<string, string> = {
  whatsapp: "WhatsApp",
  telegram: "Telegram",
  slack: "Slack",
};

/** The page is being left (a reload, a closed tab): its requests fail. */
let leaving = false;
if (typeof window !== "undefined") {
  window.addEventListener("beforeunload", () => (leaving = true));
  window.addEventListener("pagehide", () => (leaving = true));
  window.addEventListener("pageshow", () => (leaving = false));
}

/** Taskiem's words, *bold* marked, a long answer folded. */
function TaskiemText({
  text,
  gap,
  known = [],
  onRef,
}: {
  text: string;
  gap: boolean;
  /** Things "#" may name (an invoice, an order, a product): shown as a
   * chip that opens it. */
  known?: KnownRef[];
  onRef?: (r: KnownRef, from: DOMRect) => void;
}) {
  const fold = useFold(text);
  return (
    <span className="text">
      {boldParts(fold.shown).map((p, k) => {
        const parts = refParts(p.text, known);
        const words = parts.map((x, j) =>
          !x.ref ? (
            // Web addresses in its answers open in a new tab, as the app's do.
            <LinkedWords key={j} text={x.text} />
          ) : x.ref.kind === "order" || x.ref.kind === "customer" ? (
            <Link
              key={j}
              className="mention"
              to={
                x.ref.kind === "order"
                  ? `/storefront/orders/${encodeURIComponent(x.ref.name)}`
                  : `/chat?with=${customerKey(x.ref.id)}`
              }
            >
              {x.text}
            </Link>
          ) : !onRef ? (
            <strong key={j} className="mention">
              {x.text}
            </strong>
          ) : (
            <button
              key={j}
              type="button"
              className="mention mention-open"
              onClick={(e) =>
                x.ref && onRef(x.ref, e.currentTarget.getBoundingClientRect())
              }
            >
              {x.text}
              <span className="sr-only">: open it</span>
            </button>
          ),
        );
        return p.bold ? (
          <strong key={k}>{words}</strong>
        ) : (
          <span key={k}>{words}</span>
        );
      })}
      {fold.folded && <ReadMore onClick={fold.more} />}
      {gap && <span className="stamp-gap" aria-hidden="true" />}
    </span>
  );
}

const startsRun = (
  prev: TaskiemMessage | undefined,
  m: TaskiemMessage,
): boolean => !prev || prev.inbound !== m.inbound;

export function TaskiemPane({
  onBack,
  you = false,
  onStart,
}: {
  onBack: () => void;
  /** You's Start something, for the button a business's words are answered with. */
  onStart?: () => void;
  /** You's own Taskiem chat (personal-money.md §5): the person's money,
   * bills and saved things, nothing of a business. Its addresses are the
   * /v1/me/ ones (lib/youMoney.ts). */
  you?: boolean;
}) {
  const [messages, setMessages] = useState<TaskiemMessage[]>();
  const [error, setError] = useState<unknown>();
  // "@" a linked business, "#" an item of a supplier's price list.
  const convs = useLoad(
    () =>
      (you ? Promise.reject(new Error("none on You")) : get<{ conversations: Conversation[] }>("/v1/link-chats")).then(
        (r) => r.conversations,
        () => [] as Conversation[],
      ),
    [],
  );
  const prices = useLoad(
    () =>
      (you ? Promise.reject(new Error("none on You")) : get<{ suppliers: SupplierPrices[] }>("/v1/supplier-prices")).then(
        (r) => r.suppliers,
        () => [] as SupplierPrices[],
      ),
    [],
  );
  const act = useAction();
  // A voice note's recording, deleted by who sent it (ChatVoiceNote.tsx):
  // the note stays, saying the recording is no longer kept.
  const sure = useConfirm();
  const deleteRecording = (id: string) =>
    void (async () => {
      if (!(await sure.confirm(deleteTaskiemVoice))) return;
      await act.run(async () => {
        await del(taskiemVoiceURL(id));
        setMessages((cur) =>
          cur?.map((x) =>
            x.id === id && x.voice ? { ...x, voice: { ...x.voice, playable: false } } : x,
          ),
        );
      }, "Recording deleted");
    })();
  const [tasksOpen, setTasksOpen] = useState(false);
  const [customersOpen, setCustomersOpen] = useState(false);
  const chatTools = useChatTools();
  const { can, me } = useAuth();
  // The business's own categories: "@sneakers" offers its Sneakers, to
  // open in Products (docs/spec/chat-categories-and-variants.md).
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
  // What "/invoice", "/bill", "/order", "/purchase" and "/customer" offer
  // to tag (phase 2 additions): all the person may see.
  const refList = useLoad(
    () =>
      chatTools
        ? get<{ refs: ChatRef[] }>("/v1/chat-refs").then(
            (r) => r.refs ?? [],
            () => [] as ChatRef[],
          )
        : Promise.resolve([] as ChatRef[]),
    [chatTools],
  );
  const ownProducts = useMemo(
    () => productRefs(ownStock.data ?? []),
    [ownStock.data],
  );
  const known = useMemo(
    () => knownRefs(refList.data ?? [], ownProducts),
    [refList.data, ownProducts],
  );
  const refSrc = useMemo(() => refSources(refList.data ?? []), [refList.data]);
  // Alerts you can act on, as cards at the end (chat-tools.md §6).
  const alerts = useChatAlerts(!!chatTools);
  const afterDiary = useRef<() => void>(() => undefined);
  const localN = useRef(0);
  // The briefing card is here for those who sell or bill; the tools menu
  // and "briefing" typed bring it back.
  const briefs =
    !!chatTools && (can("storefront.manage") || can("invoice.manage"));
  // Saved things by @name (saved objects S1): Taskiem reads any of them.
  const savedPicks = useSavedPicks("all");
  // The Smarto sheet open over the chat (SmartoCard.tsx).
  const [smarto, setSmarto] = useState<SmartoSheetOf>();
  // Business apps, asked as /gorro (BizAppCard.tsx): the person's own on You, else the business's.
  const apps = useAppPicks(true);
  const readTheirApps = apps.reload;
  // For their tiles in the tools.
  useEffect(() => readTheirApps(), [readTheirApps]);
  const go = useNavigate();
  const [appSheet, setAppSheet] = useState<AppSheetOf>();
  /** One whose word opens something of the business's own. */
  const openApp = (a: PersonApp) => void post<{ messages: TaskiemMessage[] }>(appPath(a.handle, "open")).then((r) => appSaid(r.messages), (e: unknown) => toast(errorText(e), "error"));
  const appSaid = (got: TaskiemMessage[]) => setMessages((cur) => mergeTaskiem(cur ?? [], got));
  // Save as… on a message (saved objects S1, part 4): in a business, its
  // saved things for whoever may manage them; else one's own.
  const saveAs = useSaveAs({
    business: !you,
    onSaved: () => savedPicks.reload(),
  });
  const c = useComposer<never>({
    draftKey: "taskiem",
    rules: TASKIEM_FILES,
    tools: chatTools,
    // Your tools (made tools M1): whether or not the built-in tools are on.
    madeTools: !you,
    // The tools panel's menu: as a row of the chat's own menus.
    onAction: (reply, text) => say({ reply, text }),
    // With chat tools, "@" tags things and businesses in groups, and finds
    // businesses not yet linked (their card, with Connect); Taskiem is
    // who is being talked to, so it is not offered.
    grouped: chatTools ? { taskiem: false } : undefined,
    placeholder: chatTools ? "Ask Taskiem, or @ to tag" : you ? "Ask Taskiem: send, airtime, balance…" : undefined,
    diaryWhere: "taskiem",
    // A tool saved: the server's diary line is pulled in.
    // A tool saved a change: its diary line, and the cards it settles.
    onDiary: () => (afterDiary.current(), alerts.reload()),
    appTiles:
      apps.mine.length > 0
        ? [
            ...apps.mine.slice(0, 5).map((a) => ({
              key: `app:${a.handle}`,
              title: a.name,
              line: a.about,
              mark: <AppMark name={a.name} colour={a.colour} size={40} />,
              onPick: () => (a.own_word ? openApp(a) : say({ text: `/${a.handle}` })),
            })),
            {
              key: "app:all",
              title: "All apps",
              line: `${apps.mine.length} added`,
              mark: (
                <span className="tk-tile-icon">
                  <Icon name="grid" />
                </span>
              ),
              onPick: () => go(appsPage()),
            },
          ]
        : undefined,
    extras: chatTools
      ? [
          ...(briefs
            ? [
                {
                  key: "briefing",
                  title: "Briefing",
                  icon: "sparkle",
                  line: "Today's numbers",
                  onPick: showBriefing,
                },
              ]
            : []),
          // Tasks, given and done (phase 3, step 4).
          {
            key: "tasks",
            title: "Tasks",
            icon: "check",
            line: "To do, and given",
            onPick: () => setTasksOpen(true),
          },
          // Customers: your chat link and offers (taskiem-for-everyone §8.2).
          ...(can("order.handle") || can("storefront.manage")
            ? [
                {
                  key: "customers",
                  title: "Customers",
                  icon: "members",
                  line: "Your chat link",
                  onPick: () => setCustomersOpen(true),
                },
              ]
            : []),
          // Clocking in and out, as "in" and "out" are said (phase 3): for
          // staff; owners and admins say "in" when they keep hours too.
          ...(can("member.manage")
            ? []
            : [
                {
                  key: "clock-in",
                  title: "Clock in",
                  icon: "clock",
                  line: "Start your shift",
                  onPick: () => say({ text: "in" }),
                },
                {
                  key: "clock-out",
                  title: "Clock out",
                  icon: "clock",
                  line: "End your shift",
                  onPick: () => say({ text: "out" }),
                },
              ]),
        ]
      : undefined,
    sources: {
      "@": (convs.data ?? [])
        .filter((x) => x.state === "active")
        .map((x) => ({ kind: "business" as const, id: x.link, name: x.name })),
      // "#": the business's own products first, then what suppliers sell.
      "#": [
        ...ownProducts,
        ...(prices.data ?? []).flatMap((p) =>
          p.items
            .filter((it) => it.available)
            .map((it) => ({
              kind: "item" as const,
              id: `${p.link}:${it.item_id}`,
              name: it.name,
              sub: `${p.business} · ${priceWords(it)}`,
              category: it.category,
              words: it.description,
            })),
        ),
      ],
      categories: categoriesOf(ownStock.data ?? []),
      refs: { ...refSrc, product: ownProducts },
      saved: savedPicks.saved,
      savedComplete: savedPicks.complete,
      wantSaved: savedPicks.want,
      saveNamed: (name) => saveAs.named(name),
      // "/smarto": a row picked is said; New Smarto opens its sheet at once.
      onSmarto: (words) => (words === "/smarto new" ? setSmarto({ open: "new", title: "" }) : say({ text: words })),
      apps,
      onApp: (app, words) => (app?.own_word ? openApp(app) : app && !app.added ? setAppSheet({ k: "add", app }) : say({ text: words })),
    },
    onSend: (s) => {
      if (!s.file && briefs && asksBriefing(s.text)) showBriefing();
      // On You, a voice note is read (23 December 2026); a photo is not.
      else if (s.file && you && !s.file.type.startsWith("audio/")) toast("Taskiem does not read photos here. Type what you want instead.", "info");
      else if (s.file) sendFile(s.file, s.text);
      else say({ text: s.text });
    },
  });
  const last = messages
    ?.filter((m) => !m.local)
    .reduce<string | undefined>((_, m) => m.created_at, undefined);
  // Scrolls as the other conversations do (lib/useThread): older messages
  // load near the top, new ones are followed only at the bottom.
  const [hasOlder, setHasOlder] = useState(false);
  const loadingOlder = useRef(false);
  const loadOlderRef = useRef<() => void>(() => undefined);
  const olderCb = useCallback(() => loadOlderRef.current(), []);
  const thread = useThread({
    items: messages,
    isMine: (m) => m.inbound,
    hasOlder,
    loadOlder: olderCb,
  });
  // Where what Taskiem said while the person was away begins.
  const [unread, setUnread] = useState<{ id: string; count: number }>();

  // Orders to other businesses, as slips (ChatBuySlip.tsx), read as they
  // stand: a slip that may have moved on is read again with any news.
  const now = useRef<TaskiemMessage[]>([]);
  now.current = messages ?? [];
  const reread = useCallback(
    () =>
      get<{ messages: TaskiemMessage[] }>("/v1/taskiem-chat").then(
        (out) => setMessages((cur) => mergeTaskiem(cur ?? [], out.messages)),
        () => undefined,
      ),
    [],
  );
  // The orders to pay later, by slip, as chosen on each: for Send order,
  // and for a "yes" typed.
  const [payLater, setPayLater] = useState<Record<string, ReadonlySet<string>>>({});
  const laterOn = (slip: string) => payLater[slip] ?? NONE;
  const pull = useCallback(async (after?: string) => {
    const out = await get<{ messages: TaskiemMessage[] }>(
      `/v1/taskiem-chat${after ? `?after=${encodeURIComponent(after)}` : ""}`,
    );
    if (after && out.messages.length === 0) return;
    const moved = !!after && slipsMove(now.current);
    setMessages((cur) => mergeTaskiem(cur ?? [], out.messages));
    if (moved) void reread();
    // A full page of what is newer: there may be more (the reader was away).
    const newest = out.messages[out.messages.length - 1];
    if (after && out.messages.length >= 200 && newest)
      await pull(newest.created_at);
  }, [reread]);
  afterDiary.current = () =>
    void pull(messages?.[messages.length - 1]?.created_at).catch(setError);
  // A payment recorded from its sheet: its card lands here.
  useEffect(() => {
    const landed = () => afterDiary.current();
    window.addEventListener(OWING_CHANGED, landed);
    return () => window.removeEventListener(OWING_CHANGED, landed);
  }, []);
  // A link from the chat apps ("tools", a typed request) opens its tool,
  // at its form, filled in (chat_tool_requests.go); the link's words go.
  const [params, setParams] = useSearchParams();
  useEffect(() => {
    const tool = params.get("tool") as ToolKey | null;
    if (!chatTools || !tool || !TOOLS.some((t) => t.key === tool)) return;
    const num = (k: string) => {
      const v = params.get(k);
      return v && /^\d+$/.test(v) ? Number(v) : undefined;
    };
    c.openTool(tool, undefined, {
      rowId: params.get("row") ?? undefined,
      add: params.get("add") === "1",
      prefill: {
        priceKobo: num("price"),
        count: num("count"),
        name: params.get("name") ?? undefined,
        minutes: num("minutes"),
      },
    });
    setParams({ with: "taskiem" }, { replace: true });
    // Once, when the switch is known.
  }, [chatTools]);
  // An app's link (/a/gorro): what it is and sees, then Add; one added is
  // in the box, with what it does.
  const mentions = useRef(c.mentions);
  mentions.current = c.mentions;
  useEffect(() => {
    const handle = params.get("app");
    if (!handle) return;
    setParams(you ? {} : { with: "taskiem" }, { replace: true });
    findApp(handle).then(
      (a) => {
        if (!a.added) return setAppSheet({ k: "add", app: a });
        c.setText((cur) => (cur === "" ? `/${a.handle} ` : cur));
        // By the apps read by now: they may have come before this did.
        mentions.current.update(`/${a.handle} `, null);
      },
      (e: unknown) => toast(e instanceof ApiError && e.status === 404 ? `No app answers to /${handle} now.` : errorText(e), "error"),
    );
    // Once, as the chat opens.
  }, []);
  // What an app does is offered once the person's apps are read: a link to
  // one they have writes its word before that.
  const boxNow = useRef(c.text);
  boxNow.current = c.text;
  useEffect(() => {
    if (apps.mine.length > 0 && /^\/\S+ $/.test(boxNow.current)) c.mentions.update(boxNow.current, null);
  }, [apps.mine]);
  // A message the last page left on its way, read as this page is first
  // drawn: before anything is sent from it. Read when the history comes
  // instead, a message sent quickly from this page (before the history
  // came) would be taken for the last page's, missing from a history asked
  // for before it went, and put back in the box as not sent.
  const [left] = useState(inflight);
  // The newest page: the view is placed at its end.
  useEffect(() => {
    get<{ messages: TaskiemMessage[] }>("/v1/taskiem-chat")
      .then((out) => {
        thread.reset();
        setHasOlder(out.messages.length >= PAGE);
        setUnread(unreadAfter(out.messages, seenAt()));
        setMessages(mergeTaskiem([], out.messages));
        // A message that was on its way when the page went away: Taskiem
        // has it, or the words come back to the box, for the person to check.
        const f = left;
        if (f) {
          forgetInflight(f);
          if (inflightOutcome(out.messages, f) === "not-sent") {
            // Kept as the draft too: the pane may be shown again (a page
            // that is drawn twice as it loads) before this is read.
            setDraft("taskiem", f.text);
            c.setText((cur) => (cur === "" ? f.text : cur));
            toast(
              "Your last message may not have been sent. It is back in the box: look above, then send it again if it is not there.",
              "error",
            );
          }
        }
      })
      .catch(setError);
    // The thread's reset is stable.
  }, []);
  // The newest messages read again, for the cards whose words are filled in
  // as they are read (a Smarto changed from its sheet).
  const refresh = () => {
    savedPicks.reload();
    void reread();
  };
  // Come to again while it is open (a notification pressed, "Gorro answered
  // you"): what it is about may have changed a card already here.
  const came = useLocation().key;
  const cameAt = useRef(came);
  useEffect(() => {
    if (cameAt.current === came) return;
    cameAt.current = came;
    refresh();
  }, [came]);
  const loadOlder = async () => {
    const first = messages?.[0];
    if (!first || loadingOlder.current) return;
    loadingOlder.current = true;
    try {
      const out = await get<{ messages: TaskiemMessage[] }>(
        `/v1/taskiem-chat?before=${encodeURIComponent(first.created_at)}`,
      );
      if (out.messages.length < PAGE) setHasOlder(false);
      if (out.messages.length > 0) {
        thread.keepPlace();
        setMessages((cur) => mergeTaskiem(cur ?? [], out.messages));
      }
    } catch (e) {
      setError(e);
    } finally {
      loadingOlder.current = false;
    }
  };
  loadOlderRef.current = () => void loadOlder();
  // What the live stream brings (a message by another channel, the answer to
  // one sent from another tab) joins the conversation as it comes; with it
  // open the polling only reconciles.
  const chat = useChatLive();
  const connected = chat.connected;
  // The day's orders (busy-day phase 4): the pinned bar and today's card,
  // for those who work the orders (as the app shows Orders), read again
  // when Taskiem's chat brings something (an order's notice comes so; a
  // linked business's message or a payroll's does not).
  const [streamed, setStreamed] = useState(0);
  useEffect(
    () =>
      chat.subscribe((e) => {
        if (e.type !== "taskiem") return;
        setStreamed((n) => n + 1);
        const moved = slipsMove(now.current) && e.messages.some((m) => m.purchase);
        setMessages((cur) => mergeTaskiem(cur ?? [], e.messages));
        if (moved) void reread();
      }),
    [chat, reread],
  );
  const worksOrders =
    !you && can("storefront.manage|order.handle") && areaOn(me?.areas, "orders");
  const today = useOrdersToday(worksOrders, `${streamed}/${last ?? ""}`);
  useEffect(() => {
    const t = setInterval(
      () => {
        if (document.visibilityState === "visible")
          pull(last).catch(() => undefined);
      },
      connected ? EVERY_MS * 4 : EVERY_MS,
    );
    return () => clearInterval(t);
  }, [pull, last, connected]);
  // Seen: what is at the screen, in a window in use, at the newest end.
  useEffect(() => {
    const see = () => {
      if (
        !last ||
        thread.away ||
        document.visibilityState !== "visible" ||
        !document.hasFocus()
      )
        return;
      markSeen(last);
    };
    see();
    window.addEventListener("focus", see);
    return () => window.removeEventListener("focus", see);
  }, [last, thread.away]);

  /** Shown at once with a clock, then what the server says. */
  const say = (body: { text?: string; reply?: string }) => {
    // Start something, offered for a business's words on You: its page.
    if (you && body.reply === "you:start" && onStart) return onStart();
    const mine: TaskiemMessage | undefined = body.text
      ? {
          id: `local-${++localN.current}`,
          channel: "web",
          inbound: true,
          kind: "text",
          text: body.text,
          created_at: new Date().toISOString(),
          local: true,
        }
      : undefined;
    if (mine) {
      setMessages((cur) => mergeTaskiem(cur ?? [], [mine]));
      // If the page goes away before the answer, it is known on coming back.
      keepInflight({ text: mine.text, at: mine.created_at });
    }
    void act
      .run(async () => {
        // "yes" typed to an order's slip: sent as the slip stands.
        const yes = body.reply ? undefined : yesTo(body.text, now.current, laterOn);
        const out = await post<{ messages: TaskiemMessage[] }>(
          "/v1/taskiem-chat",
          yes ? { ...body, reply: yes } : body,
        );
        setMessages((cur) =>
          mergeTaskiem(
            (cur ?? []).filter((x) => x.id !== mine?.id),
            out.messages,
          ),
        );
        // "/smarto new", "edit ade" and "add ade" open their sheet.
        const opens = out.messages
          .filter((m) => m.kind === "smarto" && !m.inbound)
          .map((m) => parseSmarto(m.text))
          .find((x) => x?.open);
        if (opens) setSmarto(smartoSheetOf(opens));
        // A Smarto may have been changed in words (a Yes to removing one):
        // the cards already here, and what "/smarto" offers, read again.
        if (
          (body.text && saysSmarto(body.text)) ||
          messages?.some((m) => m.kind === "smarto" || saysSmarto(m.text))
        )
          refresh();
        // "yes" typed, or an order cancelled in words: its slip follows.
        else if (slipsMove(now.current)) void reread();
      }, false)
      .then((ok) => {
        // The page going away fails the request: that is not a message that
        // did not go, and what is kept for the next page stays.
        if (leaving) return;
        keepInflight(undefined);
        // Not sent: what was typed comes back to the box to be sent again.
        if (ok || !mine) return;
        setMessages((cur) => cur?.filter((x) => x.id !== mine.id));
        if (body.reply === undefined)
          c.setText((cur) => (cur === "" ? mine.text : cur));
      });
  };
  /** An order's slip answered: nothing is said of the person's own; the
   * slip turns, where it lies, to what became of it. */
  const answerSlip = (on: string, reply: string) =>
    act
      .run(async () => {
        const out = await post<{ messages: TaskiemMessage[] }>("/v1/taskiem-chat", { reply, on });
        setMessages((cur) => mergeTaskiem(cur ?? [], out.messages));
      }, false)
      // Answered elsewhere, or too late: as it stands now.
      .then((ok) => (ok ? undefined : reread()));
  // A voice note or a photo: read as one sent on WhatsApp.
  const sendFile = (f: File, caption = "") =>
    void act
      .run(async () => {
        const form = new FormData();
        form.append("file", f, f.name);
        if (caption) form.append("text", caption);
        const out = await upload<{ messages: TaskiemMessage[] }>(
          "/v1/taskiem-chat/files",
          form,
        );
        setMessages((cur) => mergeTaskiem(cur ?? [], out.messages));
      }, false)
      .then(() => undefined);

  // For each of Taskiem's answers with buttons: the one pressed (the
  // person's next message, when it is the button's title); and which of the
  // person's messages Taskiem has answered (their ticks go blue).
  const { pressed, answered, pressableId, lastMenu, approvalAt } = useMemo(() => {
    const pressed = new Map<string, string>();
    const answered = new Set<string>();
    const list = messages ?? [];
    list.forEach((m, i) => {
      const next = list[i + 1];
      if (!m.inbound && m.buttons?.length && next?.inbound)
        pressed.set(m.id, next.text);
      if (m.inbound && list.slice(i + 1).some((x) => !x.inbound))
        answered.add(m.id);
    });
    // The buttons that press: those of the newest answer that has their ids
    // (the server gives them for an answer not yet answered, even after a
    // reload), if the person has said nothing since.
    let pressableId: string | undefined;
    for (let i = list.length - 1; i >= 0; i--) {
      const m = list[i];
      if (!m) continue;
      if (m.inbound) break;
      if (m.buttons?.some((b) => b.id)) {
        pressableId = m.id;
        break;
      }
    }
    // The newest menu stays open while nothing has been said since it;
    // every other folds (chat-menus.md §6.1; folding once the person types
    // something else, 21 November 2026).
    let lastMenu: string | undefined;
    for (let i = list.length - 1; i >= 0; i--) {
      const m = list[i];
      if (!m || m.inbound) break;
      if (m.kind === "menu") {
        lastMenu = m.id;
        break;
      }
    }
    // One card per approval: the server draws it on one message; a second
    // that names it (sent on another chat app) stays its words.
    const approvalAt = new Map<string, string>();
    for (const m of list) {
      const a = m.approval;
      const k = a ? `${a.run_id}/${a.step_id}` : "";
      if (a && !approvalAt.has(k)) approvalAt.set(k, m.id);
    }
    return { pressed, answered, pressableId, lastMenu, approvalAt };
  }, [messages]);

  return (
    <section
      className="chat-pane"
      aria-label="Conversation with Taskiem"
      data-testid="taskiem-pane"
      onKeyDown={c.onPaneKeyDown}
      {...c.dropProps}
    >
      <ChatHead
        onBack={onBack}
        menuLabel="More about this conversation"
        avatar={
          <span className="chat-avatar accent" aria-hidden="true">
            <TaskiemMark />
          </span>
        }
        title="Taskiem"
        subtitle={
          act.busy ? (
            <span className="typing" data-testid="taskiem-typing">
              typing…
            </span>
          ) : (
            (you ? "Your money and saved things" : (me?.tenant_name ?? "Your assistant"))
          )
        }
      />
      {worksOrders && <OrdersBar today={today} />}
      <ErrorBox error={error ?? act.error ?? c.fileError} />
      <ChatStream
        items={messages}
        thread={thread}
        hasOlder={hasOlder}
        prefix="taskiem"
        keyOf={(m) => (m.id === NIL ? `${m.id}-${m.created_at}` : m.id)}
        startsRun={startsRun}
        unread={unread}
        empty={
          you ? (
            <>
              Your own conversation with Taskiem. Say <strong>balance</strong>, <strong>send 5k to @mum</strong> or{" "}
              <strong>recharge N500 MTN</strong>, or <strong>help</strong> to see what it can do.
            </>
          ) : (
            <>
              This is the conversation you have with Taskiem on your phone. Say{" "}
              <strong>help</strong> to see what it can do, or{" "}
              <strong>status</strong> to see how the business is doing.
            </>
          )
        }
        render={(m, { first }) => {
          // A menu (chat-menus.md): a topic's actions, or the topics.
          if (m.kind === "menu") {
            const menu = parseMenu(m.text);
            if (menu)
              return (
                <div className="tk-menu-wrap" data-msg={m.id}>
                  <MenuCard
                    id={m.id}
                    menu={menu}
                    open={m.id === lastMenu}
                    busy={act.busy}
                    onReply={(reply, text) => say({ reply, text })}
                    openTool={(k, from, start) => c.openTool(k, from, start)}
                  />
                </div>
              );
          }
          // This month's payroll (P4b-3): its card, drawn from Payrolla now.
          if (m.kind === "payroll_run") {
            const card = parsePayrollCard(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <PayrollRunCard id={card.run_id} period={card.period} />
                </div>
              );
          }
          // "Add musa to payroll": the Add someone form opens from its card,
          // over the chat; saved, the card says who was added.
          if (m.kind === "payroll_add") {
            const card = parseAddCard(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <PayrollAddCard id={m.id} staff={card.staff} name={card.name} employee={card.employee} />
                </div>
              );
          }
          // A payslip (P4b-4): the employee's own card, drawn from Payrolla now.
          if (m.kind === "payslip") {
            const card = parsePayslipCard(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <PayslipChatCard id={card.payslip_id} period={card.period} />
                </div>
              );
          }
          // A sale from the chat's Sell sheet: its card, with See the sale
          // and Send receipt.
          if (m.kind === "sale") {
            const card = parseSaleCard(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <SaleChatCard
                    card={card}
                    onDiary={() => afterDiary.current()}
                    when={
                      <time dateTime={m.created_at} title={fmtTime(m.created_at)}>
                        You, {clock(m.created_at)}
                      </time>
                    }
                  />
                </div>
              );
          }
          // "stock" answered: the low items as one card; "how many" of a
          // low item a supplier sells: Reorder under the words
          // (ChatStockCard.tsx).
          if (m.kind === "low_stock") {
            const items = parseLowStock(m.text);
            if (items)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <LowStockCard items={items} openTool={c.openTool} />
                </div>
              );
          }
          if (m.kind === "reorder") {
            const r = parseReorder(m.text);
            if (r)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <ReorderAnswer name={r.name} reorder={r.reorder} />
                </div>
              );
          }
          // "How did we do?" answered: its chart, as a card.
          if (m.kind === "chart") {
            const chart = parseChart(m.text);
            if (chart)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <ChartCard chart={chart} />
                </div>
              );
          }
          // A spend said in words: checked, changed and saved on its card;
          // "what did I spend?": its bars by label (ChatExpenseCard.tsx).
          if (m.kind === "expense") {
            const card = parseExpense(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <ChatExpenseCard
                    id={m.id}
                    card={card}
                    may={can("invoice.manage")}
                    onSaid={(said) => setMessages((cur) => mergeTaskiem(cur ?? [], said))}
                  />
                </div>
              );
          }
          // Monday's card of last week's money (ChatMoneyWeekCard.tsx).
          if (m.kind === "money_week") {
            const card = parseMoneyWeek(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <ChatMoneyWeekCard
                    card={card}
                    may={can("invoice.read")}
                    onSaid={(said) => setMessages((cur) => mergeTaskiem(cur ?? [], said))}
                  />
                </div>
              );
          }
          // Money that came in, and a match made from a card with Undo
          // (ChatMoneyInCard.tsx).
          if (m.kind === "money_in") {
            const card = parseMoneyIn(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <MoneyInChatCard
                    id={m.id}
                    card={card}
                    may={can("invoice.manage")}
                    onSaid={(said) => setMessages((cur) => mergeTaskiem(cur ?? [], said))}
                  />
                </div>
              );
          }
          // The day's orders: one card a day, today's live from the bar's
          // counts (ChatOrderDay.tsx).
          if (m.kind === "order_day") {
            const card = parseOrderDay(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <ChatOrderDayCard card={card} today={today} />
                </div>
              );
          }
          // A leak Taskiem found: closed from its card, Undo for 24 hours
          // (ChatLeakCard.tsx).
          // An order from the page, followed to Delivered (ChatPageOrderCard.tsx).
          if (m.kind === "page_order" && parsePageOrder(m.text))
            return (
              <div className="tk-chart-row" data-msg={m.id}>
                <ChatPageOrderCard id={m.id} text={m.text} />
              </div>
            );
          if (m.kind === "leak" && parseLeak(m.text))
            return (
              <div className="tk-chart-row" data-msg={m.id}>
                <ChatLeakCard text={m.text} />
              </div>
            );
          // Account details sent alone: Pay and Save as on their card
          // (ChatAccountCard.tsx).
          if (m.kind === "account_read") {
            const card = parseAccountCard(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <ChatAccountCard id={m.id} card={card} />
                </div>
              );
          }
          // Debtors, and a payment recorded (ChatOwing.tsx).
          if (m.kind === "debtors") {
            const card = parseDebtors(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <DebtorsChatCard card={card} may={can("invoice.manage")} id={m.id} />
                </div>
              );
          }
          // What a business app answered or asks (BizAppCard.tsx).
          if (m.kind === "app") {
            const card = parseAppCard(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <AppChatCard card={card} onSaid={appSaid} onChanged={() => (apps.reload(), refresh())} onSheet={setAppSheet} />
                </div>
              );
          }
          // "/smarto": all of them, one, or New Smarto (SmartoCard.tsx).
          if (m.kind === "smarto") {
            const card = parseSmarto(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <SmartoChatCard card={card} onSay={(text) => say({ text })} onStart={c.mentions.start} onOpen={setSmarto} />
                </div>
              );
          }
          if (m.kind === "debt_paid") {
            const card = parseDebtPaid(m.text);
            if (card)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <DebtPaidChatCard card={card} may={can("invoice.manage")} />
                </div>
              );
          }
          if (m.kind === "matched") {
            const card = parseMatched(m.text);
            if (card)
              return (
                <MatchedMessage
                  m={m}
                  card={card}
                  first={first}
                  may={can("invoice.manage")}
                  onSaid={(said) => setMessages((cur) => mergeTaskiem(cur ?? [], said))}
                />
              );
          }
          if (m.kind === "spending") {
            const chart = parseSpending(m.text);
            if (chart)
              return (
                <div className="tk-chart-row" data-msg={m.id}>
                  <ChatSpendingCard chart={chart} />
                </div>
              );
          }
          // An approval request sent on a chat app: its card, the
          // approval as it stands (ChatApprovalCard.tsx).
          if (m.approval && approvalAt.get(`${m.approval.run_id}/${m.approval.step_id}`) === m.id)
            return (
              <div className="tk-chart-row" data-msg={m.id}>
                <ChatApprovalCard m={m} a={m.approval} onDone={() => void reread()} />
              </div>
            );
          // Orders to other businesses, as a slip (ChatBuySlip.tsx).
          if (m.purchase && !m.inbound && (m.purchase.kind === "which" ? m.purchase.shops?.length : m.purchase.orders?.length))
            return (
              <div className="tk-chart-row" data-msg={m.id}>
                <ChatBuySlip
                  m={m}
                  p={m.purchase}
                  busy={act.busy}
                  later={laterOn(m.id)}
                  onLater={(order, v) =>
                    setPayLater((cur) => {
                      const s = new Set(cur[m.id]);
                      if (v) s.add(order);
                      else s.delete(order);
                      return { ...cur, [m.id]: s };
                    })
                  }
                  onAnswer={(reply) => answerSlip(m.id, reply)}
                  onDone={() => void reread()}
                />
              </div>
            );
          // A change made with a chat tool: a line, not a bubble. A
          // payment's (or a batch's) says how it stands now.
          if (m.kind === "diary")
            return (
              <DiaryLine
                msg={m.id}
                time={clock(m.created_at)}
                fresh={Date.now() - Date.parse(m.created_at) < 60_000}
                when={
                  <time dateTime={m.created_at} title={fmtTime(m.created_at)}>
                    You, {clock(m.created_at)}
                  </time>
                }
              >
                {m.payment || m.batch ? (
                  <>
                    {m.text}
                    <PayDiaryState payment={m.payment} batch={m.batch} />
                  </>
                ) : (
                  m.text
                )}
              </DiaryLine>
            );
          // A payment prepared from the words: Check and pay on its card.
          if (m.kind === "pay_ready")
            return (
              <div className="tk-chart-row" data-msg={m.id}>
                <PayReadyCard
                  text={m.text}
                  payment={m.payment}
                  status={m.payment_status}
                />
              </div>
            );
          // A receipt sent into the chat, or a payment to this person.
          if (m.kind === "receipt" || m.kind === "paid_you")
            return (
              <div className="tk-chart-row" data-msg={m.id}>
                <PayChatCard
                  kind={m.kind}
                  text={m.text}
                  payment={m.payment}
                  status={m.payment_status}
                />
              </div>
            );
          const choice = pressed.get(m.id);
          const pressable = m.id === pressableId;
          // A voice note of the person's, drawn with its bars and length
          // (ChatVoiceNote.tsx); a reply to one, with what was heard.
          const note = voiceNoteState(m);
          const heard = !m.inbound && m.heard?.words.trim() ? m.heard : undefined;
          const words = heardWords(m.text, heard);
          // The time sits in the corner of the last line when there are no
          // buttons and it came from here (under a note's bars, or the beta
          // line).
          const inline =
            m.channel === "web" &&
            !(m.buttons && m.buttons.length > 0) &&
            note === "words" &&
            !heard?.note?.trim();
          return (
            <BubbleShell
              id={m.id}
              mine={m.inbound}
              first={first}
              testid="taskiem-message"
              what={
                note !== "words"
                  ? "Voice note"
                  : (words.split("\n")[0]?.slice(0, 60) ?? "message")
              }
              menu={
                !m.local && m.text && (note !== "gone")
                  ? (close) => ({
                      actions: (
                        <>
                          {note === "words" && <CopyItem text={words} />}
                          {note === "play" && (
                            <PopItem
                              icon="trash"
                              danger
                              onClick={() => (close(), deleteRecording(m.id))}
                            >
                              Delete the recording
                            </PopItem>
                          )}
                          {note === "words" && (
                            <SaveAsItem
                              text={words}
                              onSave={saveAs.fromWords}
                              close={close}
                            />
                          )}
                        </>
                      ),
                    })
                  : undefined
              }
              after={
                <span className={`stamp${inline ? " inline" : ""}`}>
                  {m.channel !== "web" && (
                    <span
                      className="channel-mark"
                      data-testid="taskiem-channel"
                      title={`Sent on ${CHANNEL[m.channel] ?? m.channel}`}
                    >
                      <span className="sr-only">Sent </span>
                      on {CHANNEL[m.channel] ?? m.channel} ·
                    </span>
                  )}
                  <time dateTime={m.created_at} title={fmtTime(m.created_at)}>
                    {clock(m.created_at)}
                  </time>
                  {m.inbound &&
                    (m.local ? (
                      <span
                        className="ticks pending"
                        role="img"
                        aria-label="Sending"
                      >
                        <Icon name="clock" />
                      </span>
                    ) : (
                      <Ticks read={answered.has(m.id)} />
                    ))}
                </span>
              }
            >
              {!m.inbound && first && <span className="who">Taskiem</span>}
              {heard && <HeardQuote heard={heard} />}
              {note !== "words" && m.voice ? (
                <TaskiemVoiceNote id={m.id} voice={m.voice} />
              ) : (
                <TaskiemText
                  text={m.text}
                  gap={inline}
                  known={known}
                  onRef={(r, from) =>
                    c.openTool(
                      r.kind === "invoice"
                        ? "invoices"
                        : r.kind === "bill"
                          ? "bills"
                          : r.kind === "purchase"
                            ? "purchases"
                            : "products",
                      from,
                      { rowId: r.id },
                    )
                  }
                />
              )}
              {heard && <HeardNote heard={heard} />}
              {cardRefs(m.text, known).length > 0 && (
                <span className="tk-refs">
                  {cardRefs(m.text, known).map((r) => (
                    <RefCard
                      key={`${r.kind}:${r.id}`}
                      url={`/v1/chat-card?kind=${r.kind}&id=${encodeURIComponent(r.id)}`}
                      openTool={c.openTool}
                    />
                  ))}
                </span>
              )}
              {m.buttons && m.buttons.length > 0 && (
                <span
                  className="reply-buttons"
                  role="group"
                  aria-label="Replies"
                >
                  {m.buttons.map((b, j) =>
                    pressable && b.id ? (
                      <button
                        key={j}
                        type="button"
                        className="reply-button"
                        disabled={act.busy}
                        onClick={() => say({ reply: b.id, text: b.title })}
                      >
                        {b.title}
                      </button>
                    ) : (
                      <span
                        key={j}
                        className={`reply-button${choice === b.title ? " pressed" : ""}`}
                      >
                        {choice === b.title && (
                          <>
                            <Icon name="tick" />
                            <span className="sr-only">You chose </span>
                          </>
                        )}
                        {b.title}
                      </span>
                    ),
                  )}
                </span>
              )}
            </BubbleShell>
          );
        }}
        overlay={
          thread.away ? (
            <ThreadJump count={thread.newCount} onClick={thread.toBottom} />
          ) : undefined
        }
        tail={
          chatTools ? (
            <>
              {briefs && (
                <BriefingCard
                  openTool={c.openTool}
                  onAsk={(text) => say({ text })}
                />
              )}
              <AlertCards
                alerts={alerts.list}
                onReload={alerts.reload}
                onDiary={() => afterDiary.current()}
                openTool={c.openTool}
                onReply={(reply, text) => say({ reply, text })}
              />
            </>
          ) : undefined
        }
      />
      <ComposerView
        c={c}
        busy={act.busy}
        prefix="taskiem"
        textId="taskiem-text"
        textLabel="Message to Taskiem"
      />
      {tasksOpen && <TasksSheet onClose={() => setTasksOpen(false)} />}
      {customersOpen && (
        <CustomersSheet onClose={() => setCustomersOpen(false)} />
      )}
      {saveAs.node}
      {sure.node}
      {appSheet && <AppSheets sheet={appSheet} onSheet={setAppSheet} onSaid={appSaid} onChanged={() => (apps.reload(), refresh())} />}
      {smarto && <SmartoSheets sheet={smarto} onSheet={setSmarto} onMade={(name) => (savedPicks.reload(), say({ text: `/smarto ${name}` }))} onChanged={refresh} />}
    </section>
  );
}
