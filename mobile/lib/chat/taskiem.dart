// The person's own conversation with Taskiem (web/src/pages/TaskiemChat.tsx,
// lib/taskiemchat.ts, lib/taskiemSeen.ts): the one they have on WhatsApp,
// with the same words (status, orders, cash in, invoice …) and the same
// history from every channel. It scrolls, sends and looks as a business's
// conversation does; what differs is its content: Taskiem's answers carry
// reply buttons, a message may have come from WhatsApp, Telegram or Slack,
// a change made with a tool is a diary line, "how did we do?" is answered
// with a chart, and "typing…" is Taskiem preparing an answer.

import 'dart:async';
import 'dart:convert';

import 'package:flutter_svg/flutter_svg.dart';
import 'package:flutter/gestures.dart' show TapGestureRecognizer;
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart' show openInBrowser;
import '../kit/motion.dart';
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/modal.dart';
import '../kit/polling.dart' show Polling;
import '../kit/slip.dart';
import '../theme/theme.dart';
import '../theme/look.dart' show TkLook;
import 'alerts.dart';
import 'attachments.dart';
import 'cards.dart';
import 'receipts.dart' show openReceiptByNumber, receiptLineOf;
import 'chat_link_page.dart' show showCustomersSheet;
import 'chats.dart';
import 'composer.dart';
import 'wallet_page.dart' show openWalletSend;
import 'connect.dart';
import 'live.dart';
import 'made_answer.dart';
import 'made_tools.dart';
import 'explore.dart' show showExploreCard;
import 'menu.dart';
import 'ref_card.dart';
import 'saved_picks.dart';
import 'tag_box.dart';
import 'tags.dart';
import 'thread.dart';
import 'tool_forms.dart' show toolDetail;
import 'sell_sheet.dart' show showHandoverSheet, showSellSheet;
import 'sale_card.dart' show SaleCardData, SaleChatCard;
import 'availability_sheet.dart' show showAvailabilitySheet;
import 'bookings_page.dart' show BookingsPage;
import 'invoice_match.dart' show InvoiceMatchPage, showMatchSheet;
import 'bills_page.dart' show BillsPage, openBill;
import 'biz_app_card.dart';
import 'biz_apps.dart';
import 'biz_app_repeat.dart' show AgreementPage, AgreementsPage;
import 'biz_apps_page.dart' show AppPage, AppsPage;
import 'my_chat.dart' show sayFailure;
import 'bills.dart' show buyBills;
import 'menu_card.dart';
import 'money_page.dart' show MoneyPage;
import 'money_in_card.dart' show MatchedData, MatchedMessage, MoneyInChatCard, MoneyInData;
import 'owing.dart' show DebtPaidChatCard, DebtPaidData, DebtorsCardData, DebtorsChatCard, WhoOwesPage, owingChanged;
import 'payments_page.dart' show SentPaymentsPage;
import 'approval_card.dart' show ApprovalChatCard;
import 'diary_fold.dart';
import 'pay_diary.dart' show PayChatCard, PayDiaryLine, PayReadyCard;
import 'payroll_links.dart' show payrollPageOf;
import 'payroll_run.dart' show PayrollChatCard, payrollCardOf;
import 'expense_card.dart' show ExpenseCardData, ExpenseChatCard, SpendingChartData, SpendingChatCard;
import 'money_week_card.dart' show MoneyWeekChatCard, MoneyWeekData;
import 'order_pickers.dart' show OrdersDo, OrdersPickPage;
import 'page_order_card.dart' show PageOrderCardData, PageOrderChatCard;
import 'order_day_card.dart' show OrderDayChatCard, OrderDayData, OrdersToday, OrdersTodayBar, ordersTodayEvery;
import 'leak_card.dart' show LeakCardData, LeakChatCard;
import 'account_card.dart' show AccountChatCard, accountCardOf;
import 'voice_note_card.dart' show HeardNote, HeardQuote, TaskiemVoiceNote, VoiceNoteState, deleteTaskiemRecording, heardOf, heardWords, voiceNoteState;
import 'payroll_team.dart' show PayrollAddChatCard, payrollAddCardOf;
import 'payslip.dart' show PayslipChatCard, payslipCardOf;
import 'pages_page.dart' show PagesPage, openPage;
import 'recipes.dart' show openRecipes;
import 'saved_accounts.dart' show SavedAccountsPage;
import 'smarto_card.dart';
import 'smarto_sheets.dart';
import 'invoices_page.dart' show InvoicesPage, openInvoice;
import 'price_lists_page.dart' show PriceListsPage;
import 'purchases_page.dart' show SuppliersPage, openPurchase;
import 'ratings_page.dart' show RatingsPage;
import 'riders_page.dart' show RidersPage;
import 'stock_page.dart' show StockPage;
import 'table_tool.dart' show TablesPage;
import 'order_sheet.dart' show OrderStart, showOrderSheet;
import 'buy_slip.dart' show BuySlip, sendReply;
import 'stock_card.dart' show LowStockCard, ReorderAnswer, lowStockOf, reorderOf;
import 'team_pages.dart' show StaffPage, TasksPage, openTasks;
import 'storefront_orders_page.dart' show DeliveriesPage, StorefrontOrdersPage, openStorefrontOrder, showRiderSheet;
import 'tool_sheet.dart';
import 'tools.dart';
import 'tools_panel.dart';
import 'transactions_page.dart' show MoneyTransactionsPage;
import 'words.dart';
import 'save_as.dart' show saveFromWords, saveNamed;
import 'saved_files.dart' show attachSavedFile;
import 'tool_in_box.dart' show ToolFindsUnder, ToolOpens;
import 'tools_tray.dart' show ToolsFind, ToolsTray, ToolsTrayState, TrayItem, TrayTools;
import '../kit/mobile.dart' show TkRoute, afterSlideIn, tkPush;
import 'attach_tray.dart' show AttachColour, AttachItem;
import '../school/school_chasing.dart' show DebtorsPage;
import '../school/school_clearance.dart' show ClearancePage;
import '../school/school_money.dart' show PaymentsPage;
import '../school/students_page.dart' show StudentsPage;
import '../voice/voice_settings.dart' show VoiceSettingsPage;

/// TaskiemChat.tsx EVERY_MS: what is newer, every 5 seconds (20 with the
/// stream connected).
const _every = Duration(seconds: 5);

/// taskiemchat.ts NIL: a message that is not kept (a code) has no id.
const nilId = '00000000-0000-0000-0000-000000000000';

/// TaskiemChat.tsx CHANNEL.
const _channels = {'whatsapp': 'WhatsApp', 'telegram': 'Telegram', 'slack': 'Slack'};

/// A message of Taskiem's conversation; one of the person's on its way is
/// [local] (shown at once with a clock).
/// TaskiemChat.tsx PAGE: the server's page of history.
const _page = 50;

class TaskiemLine {
  TaskiemLine(this.m, {this.local = false, this.run, this.echo = false});
  final TaskiemMessage m;
  final bool local;

  /// One of the business's tools run from here (made tools M1): what the
  /// person sent it ([echo]), or its answer.
  final MadeRun? run;
  final bool echo;
  String get id => m.id;
}

/// taskiemchat.ts mergeTaskiem: messages merged by id, oldest first; one
/// not kept (a code) stays as sent. A message of ours being sent gives way
/// to its stored copy when that comes first (by the stream); the copy of an
/// answer that carries its buttons' ids is kept over one that does not.
List<TaskiemLine> mergeTaskiem(List<TaskiemLine> a, List<TaskiemMessage> b) {
  final arrived = b.where((m) => m.inbound && m.channel == 'web' && !a.any((x) => !x.local && x.id == m.id)).toList();
  bool sent(TaskiemLine x) {
    if (!x.local) return false;
    final at = arrived.indexWhere((y) => y.text == x.m.text);
    if (at < 0) return false;
    arrived.removeAt(at);
    return true;
  }

  final seen = <String, TaskiemLine>{};
  var n = 0;
  for (final x in [...a.where((x) => !sent(x)), ...b.map(TaskiemLine.new)]) {
    final key = x.id == nilId ? 'local-${n++}-${x.m.createdAt.toIso8601String()}' : x.id;
    final had = seen[key];
    // A slip of orders, as they stand in its newest copy (buy_slip.dart).
    if (x.m.purchase != null || had?.m.purchase != null) {
      seen[key] = x.m.purchase == null ? had! : x;
      continue;
    }
    final keep = (had?.m.buttons?.any((y) => y.id != null) ?? false) && !(x.m.buttons?.any((y) => y.id != null) ?? false);
    // The history keeps no one-time link (a connect link, a draft's
    // address are cut or left out): the words as they came live keep it.
    final words = had != null && !had.local && keptWithoutLinks(had.m.text, x.m.text);
    seen[key] = keep || words
        ? TaskiemLine(
            TaskiemMessage(
              id: x.m.id,
              channel: x.m.channel,
              inbound: x.m.inbound,
              kind: x.m.kind,
              text: words ? had.m.text : x.m.text,
              createdAt: x.m.createdAt,
              buttons: keep ? had!.m.buttons : x.m.buttons,
            ),
            local: x.local,
          )
        : x;
  }
  return seen.values.toList()..sort((p, q) => p.m.createdAt.compareTo(q.m.createdAt));
}

/// Whether [kept] is [live] as the history keeps it: its links cut
/// (chat_history.go historyText) or a link button's line left out, and
/// [live] had a link to lose.
bool keptWithoutLinks(String live, String kept) {
  if (live == kept || !live.contains(RegExp(r'https?://'))) return false;
  String bare(String s) => s.replaceAll(RegExp(r'https?://[^\s<>"]+'), '').replaceAll(RegExp(r'\n[^\n]*: *$'), '').trim();
  return bare(live) == bare(kept);
}

/// taskiemSeen.ts unreadAfter: where what Taskiem said since the person
/// last looked begins, and how much.
({String id, int count})? unreadAfter(List<TaskiemLine> list, DateTime? seen) {
  if (seen == null) return null;
  final later = list.where((x) => !x.m.inbound && x.m.createdAt.isAfter(seen)).toList();
  return later.isEmpty ? null : (id: later.first.id, count: later.length);
}

/// What Taskiem's conversation shows, loaded and followed as the web's is.
class TaskiemData extends ChangeNotifier {
  TaskiemData(this.chats, {this.follow = true});

  final ChatsData chats;
  final bool follow;

  TaskiemApi get api => chats.api;

  /// Null while loading; oldest first.
  List<TaskiemLine>? messages;
  ({String id, int count})? unread;
  bool busy = false;
  String? error;

  /// What a failed send gives back to the box.
  final _giveBack = StreamController<String>.broadcast();
  Stream<String> get givenBack => _giveBack.stream;

  Timer? _timer;
  StreamSubscription<LiveEvent>? _live;
  bool _disposed = false;
  int _localN = 0;

  /// The day's briefing, for those who sell or bill, with chat tools on.
  GetChatBriefingResponse? briefing;

  /// What needs the person, as cards after the conversation.
  List<ChatAlert> alerts = const [];

  /// TaskiemChat.tsx: what "/invoice" and the like may tag (all the person
  /// may see), the business's own stock (its products on "#"), and what
  /// suppliers sell ("#" after them).
  List<ChatRef> refs = const [];
  List<StockItem> ownStock = const [];
  List<SupplierPrices> suppliers = const [];

  Future<void> loadTags() async {
    if (!chats.loaded) await chats.load();
    final tools = chats.chatTools;
    await Future.wait([
      () async {
        try {
          suppliers = (await api.listSupplierPrices()).suppliers;
        } on Object {
          // None offered.
        }
      }(),
      if (tools && chats.auth.can('table.read'))
        () async {
          try {
            ownStock = (await api.getStock()).items;
          } on Object {
            // None offered.
          }
        }(),
      if (tools)
        () async {
          try {
            refs = (await api.chatRefs()).refs;
          } on Object {
            // None offered.
          }
        }(),
    ]);
    _changed();
  }

  /// refs.ts productRefs: the business's own products (not their sizes).
  List<TagSuggestion> get ownProducts => productRefs(ownStock);

  /// refs.ts knownRefs: the things its words may name with "#".
  List<KnownRef> get known => [
    for (final r in refs) (kind: r.kind, id: r.id, name: r.name),
    for (final p in ownProducts) (kind: 'product', id: p.id.replaceFirst('own:', ''), name: p.name),
  ];

  /// TaskiemChat.tsx briefs: the briefing card is for those who sell or bill.
  bool get briefs => chats.chatTools && chats.auth.can('storefront.manage|invoice.manage|school.manage');

  /// How often the briefing was asked back: its card is drawn afresh (a
  /// card put away with Got it comes back).
  int briefingShown = 0;

  /// Its Got it: kept here, so scrolling away and back does not undo it.
  BriefingAway briefingAway = BriefingAway();

  /// ChatStaff.tsx show: the briefing asked for by name, even put away
  /// for the day (GET /v1/chat-briefing?show=1). False when it did not come.
  Future<bool> showBriefing() async {
    try {
      final b = await api.getChatBriefing(show: '1');
      if (_disposed) return true;
      briefing = b;
      briefingShown++;
      briefingAway = BriefingAway();
      _changed();
      return true;
    } on Object {
      return false;
    }
  }

  /// The briefing and the cards, read again (after one is dealt with).
  Future<void> loadCards() async {
    if (!chats.loaded) await chats.load();
    if (!chats.chatTools) return;
    try {
      alerts = (await api.getChatAlerts()).alerts;
      chats.local?.write('taskiem_alerts', [for (final a in alerts) a.toJson()]);
      if (briefs) briefing = await api.getChatBriefing();
    } on Object {
      // The conversation stands without them.
    }
    _changed();
  }

  /// There are older messages than the first page's (TaskiemChat.tsx).
  bool hasOlder = false;
  bool _loadingOlder = false;

  /// The page before the oldest shown.
  Future<void> older() async {
    final first = messages?.where((m) => !m.local).firstOrNull;
    if (first == null || _loadingOlder) return;
    _loadingOlder = true;
    try {
      final out = await api.taskiemHistory(before: first.m.createdAt.toUtc().toIso8601String());
      if (_disposed) return;
      if (out.messages.length < _page) hasOlder = false;
      if (out.messages.isNotEmpty) messages = mergeTaskiem(messages ?? const [], out.messages);
      _changed();
    } on ApiError catch (e) {
      // Refused: not asked again each time the top is in sight (a short
      // thread, its diary lines folded, keeps the top in sight).
      hasOlder = false;
      error = e.message;
      _changed();
    } on Offline {
      error = 'You’re offline. The conversation shows when you’re back online.';
      _changed();
    } finally {
      _loadingOlder = false;
    }
  }

  /// Offline: what shows is what the phone kept.
  bool offline = false;

  /// Taskiem's conversation as the phone kept it: shown at once.
  void _restore() {
    final local = chats.local;
    if (local == null) return;
    try {
      final kept = [for (final j in local.messages('taskiem')) TaskiemMessage.fromJson(j)];
      if (kept.isNotEmpty && messages == null) {
        final list = mergeTaskiem(const [], kept);
        unread = unreadAfter(list, chats.taskiemSeen);
        messages = list;
        hasOlder = true;
      }
      final cards = local.read('taskiem_alerts');
      if (cards is List && alerts.isEmpty) alerts = [for (final c in cards) ChatAlert.fromJson((c as Map).cast<String, dynamic>())];
      _changed();
    } on Object {
      // Kept by an older app, or damaged: the server's answer will do.
    }
  }

  void _keep() {
    final local = chats.local;
    final list = messages?.where((x) => !x.local).toList();
    if (local == null || list == null) return;
    try {
      local.keepMessages('taskiem', [for (final x in list.length > 200 ? list.sublist(list.length - 200) : list) x.m.toJson()]);
    } on Object {
      // Not kept this time.
    }
  }

  Future<void> open() async {
    _restore();
    unawaited(loadCards());
    try {
      final out = await api.taskiemHistory();
      hasOlder = out.messages.length >= _page;
      final list = mergeTaskiem(const [], out.messages);
      unread = unreadAfter(list, chats.taskiemSeen);
      messages = list;
      offline = false;
      _keep();
      _changed();
    } on ApiError catch (e) {
      error = e.message;
      _changed();
    } on Offline {
      if (messages != null) {
        offline = true;
      } else {
        error = 'You’re offline. The conversation shows when you’re back online.';
      }
      _changed();
    }
    // Closed before the history came: nothing to follow.
    if (!follow || _disposed) return;
    _live ??= chats.live?.events.listen((e) {
      if (e is LiveTaskiem) {
        final moved = _slipsMove && e.messages.any((m) => m['purchase'] != null);
        _merge(e.messages.map(TaskiemMessage.fromJson).toList());
        if (moved) unawaited(refresh());
      }
    });
    chats.live?.addListener(_reschedule);
    _reschedule();
  }

  bool? _wasConnected;
  void _reschedule() {
    final c = chats.live?.connected == true;
    if (_wasConnected == c) return;
    _wasConnected = c;
    _timer?.cancel();
    _timer = Timer.periodic(c ? _every * 4 : _every, (_) => pull().catchError((Object _) {}));
  }

  /// What is newer than the newest kept.
  Future<void> pull() async {
    final kept = messages?.where((x) => !x.local).toList() ?? const [];
    final after = kept.isEmpty ? null : kept.last.m.createdAt;
    final TaskiemChat out;
    try {
      out = await api.taskiemHistory(after: after?.toUtc().toIso8601String());
    } on Offline {
      if (!offline && !_disposed) {
        offline = true;
        _changed();
      }
      return;
    }
    if (offline && !_disposed) {
      offline = false;
      _changed();
    }
    if (out.messages.isEmpty) return;
    final moved = _slipsMove;
    _merge(out.messages);
    // News of an order: the slips before it as they stand now.
    if (moved) await refresh();
  }

  /// What a card's answer said (a matched message, the cards as they now
  /// are), kept as the history keeps them.
  void merge(List<TaskiemMessage> add) {
    if (add.isNotEmpty) _merge(add);
  }

  void _merge(List<TaskiemMessage> add) {
    if (_disposed) return;
    messages = mergeTaskiem(messages ?? const [], add);
    _keep();
    _changed();
  }

  /// The newest seen: what Taskiem said is read once the person is at the
  /// newest end (taskiemSeen.ts markSeen).
  void seen() {
    final kept = messages?.where((x) => !x.local).toList() ?? const [];
    if (kept.isEmpty) return;
    chats.markTaskiemSeen(kept.last.m.createdAt);
  }

  /// The orders chosen to be paid later on each slip, by its message's id.
  final Map<String, Set<String>> payLater = {};

  /// "yes" typed with an order's slip the last thing Taskiem said: Send
  /// order as the slip stands, how it is paid with it.
  String? _yesTo(String? text) {
    if (!const {'yes', 'ok', 'okay', 'send', 'send it', 'send order'}.contains(text?.trim().toLowerCase())) return null;
    final m = messages?.where((x) => !x.m.inbound && x.m.kind != 'diary').lastOrNull?.m;
    return m?.purchase?.kind == 'confirm' && m!.purchase!.answer != null ? sendReply(m, payLater[m.id] ?? const {}) : null;
  }

  /// An order's slip answered (buy_slip.dart), on the message [on]: nothing
  /// is said of the person's own; the slip turns to what became of it.
  Future<void> answerSlip(String on, String reply) async {
    if (busy) return;
    busy = true;
    error = null;
    _changed();
    try {
      final out = await api.taskiemSay(body: TaskiemSayRequest(reply: reply, on: on));
      messages = mergeTaskiem(messages ?? const [], out.messages);
      _keep();
    } on ApiError catch (e) {
      error = e.message;
      // Answered elsewhere, or too late: as it stands now.
      unawaited(refresh());
    } on Offline {
      error = 'You’re offline. Send it again when you’re back online.';
    } finally {
      busy = false;
      _changed();
    }
  }

  /// Whether a slip shows an order that may have moved on: one waiting to be
  /// sent, for the seller, or to be paid.
  bool get _slipsMove => messages?.any((x) => x.m.purchase != null && (x.m.purchase!.answer != null || (x.m.purchase!.orders?.any((o) => o.state == 'sent' || o.state == 'to_pay') ?? false))) ?? false;

  /// Said: shown at once with a clock, then what the server says. A
  /// button's choice is its id, with its title as the words.
  Future<void> say({String? text, String? reply}) async {
    // On You, a business's command is answered with a Start something
    // button (personal-money.md, phase 2): it opens Start something here.
    final start = onStartSomething;
    if (reply == 'you:start' && start != null) {
      start();
      return;
    }
    final words = text?.trim() ?? '';
    final says = reply ?? _yesTo(words);
    TaskiemLine? mine;
    if (words.isNotEmpty) {
      mine = TaskiemLine(
        TaskiemMessage(id: 'local-${++_localN}', channel: 'web', inbound: true, kind: 'text', text: words, createdAt: chats.now()),
        local: true,
      );
      messages = mergeTaskiem(messages ?? const [], const [])..add(mine);
    }
    busy = true;
    error = null;
    _changed();
    try {
      final out = await api.taskiemSay(
        body: TaskiemSayRequest(text: words.isEmpty ? null : words, reply: says),
      );
      messages = mergeTaskiem((messages ?? const []).where((x) => x != mine).toList(), out.messages);
      final opens = out.messages.where((m) => m.kind == 'smarto' && !m.inbound).map((m) => SmartoCardData.parse(m.text)).where((c) => c?.open != null).firstOrNull;
      if (opens != null) onSmartoOpens?.call(opens);
      // A Smarto may have been changed in words (a Yes to removing one): the
      // cards already here, and what "/smarto" offers, read again.
      if (messages?.any((x) => x.m.kind == 'smarto' || saysSmarto(x.m.text)) ?? false) {
        SavedPicks.saves++;
        unawaited(refresh());
      } else if (_slipsMove) {
        // "yes" typed, or an order cancelled in words: its slip follows.
        unawaited(refresh());
      }
    } on ApiError catch (e) {
      error = e.message;
      _unsent(mine, reply);
    } on Offline {
      error = 'You’re offline. Send it again when you’re back online.';
      _unsent(mine, reply);
    } finally {
      busy = false;
      _changed();
    }
  }

  /// Not sent: what was typed comes back to the box to be sent again.
  void _unsent(TaskiemLine? mine, String? reply) {
    if (mine == null) return;
    messages = messages?.where((x) => x != mine).toList();
    // Given back only while the screen is there to take it.
    if (reply == null && !_giveBack.isClosed) _giveBack.add(mine.m.text);
  }

  /// "/smarto new", "edit" and "add": the card says which sheet opens.
  void Function(SmartoCardData)? onSmartoOpens;

  /// The newest messages read again, for the cards whose words are filled
  /// in as they are read (a Smarto changed from its sheet).
  Future<void> refresh() async {
    try {
      final out = await api.taskiemHistory();
      if (out.messages.isNotEmpty) _merge(out.messages);
    } on Object {
      // The cards keep what they showed.
    }
  }

  /// On You: Start something opens (the chat's `you:start` button).
  VoidCallback? onStartSomething;

  /// A voice note or a photo: read as one sent on WhatsApp.
  Future<void> sendFile(PickedFile f, String caption) async {
    if (chats.auth.isYou && !f.voice) {
      // On You a voice note is read (23 December 2026); a photo is not.
      error = 'Photos are not read here. Write it instead.';
      _changed();
      return;
    }
    busy = true;
    error = null;
    _changed();
    try {
      final j = await chats.auth.transport.upload(
        '/v1/taskiem-chat/files',
        bytes: f.bytes,
        filename: f.name,
        type: f.type,
        fields: {if (caption.isNotEmpty) 'text': caption},
      );
      _merge(TaskiemChat.fromJson(j as Map<String, dynamic>).messages);
    } on ApiError catch (e) {
      error = e.message;
    } on Offline {
      error = 'You’re offline. Send it again when you’re back online.';
    } finally {
      busy = false;
      _changed();
    }
  }

  void _changed() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    _timer?.cancel();
    _live?.cancel();
    chats.live?.removeListener(_reschedule);
    _giveBack.close();
    super.dispose();
  }
}

/// A tool to open as the conversation opens, its form filled in (a
/// shortcut on the app's icon, a code scanned from the home screen).
typedef ToolToOpen = ({String command, Map<String, dynamic> initial});

/// Taskiem's conversation.
class TaskiemScreen extends StatefulWidget {
  const TaskiemScreen({super.key, required this.data, this.onBack, this.pickers = const Pickers(), this.recorder, this.onOpenCustomer, this.onOpenLink, this.openTool, this.onOpenOrders, this.app});

  /// A business app's word, from its link. One not added yet shows
  /// what it is and sees; one added is in the box, with what it does.
  final String? app;

  /// The Orders tab (the pinned bar's and the day card's Open orders);
  /// the home's when not given (ChatsData.openOrders), else Orders over
  /// this chat.
  final VoidCallback? onOpenOrders;

  /// Opened at once, once the person's tools are read.
  final ToolToOpen? openTool;

  final TaskiemData data;
  final VoidCallback? onBack;

  /// A customer's conversation, in this one's place (an alert's "Open the
  /// order": the customer's thread, with the order on its card).
  final ValueChanged<String>? onOpenCustomer;

  /// A business's conversation, in this one's place (one linked from its
  /// Explore card).
  final ValueChanged<LinkConversation>? onOpenLink;
  final Pickers pickers;
  final Recorder? recorder;

  @override
  State<TaskiemScreen> createState() => _TaskiemScreenState();
}

class _TaskiemScreenState extends State<TaskiemScreen> with Polling {
  late final _text = MarkedWords((_) => _shortcut?.mark ?? 0);

  /// The tool the words in the box start a phrase of: the phrase is
  /// highlighted and its form offered over it.
  ({MadeTool tool, String words, int mark})? get _shortcut => _tools.shown || _tools.held != null || _tags.tagging ? null : madeByPhrase(_tools.made, _text.text);
  StreamSubscription<String>? _back;

  // The day of orders (order_day_card.dart): the pinned bar's counts, read
  // as the chat opens, every 15 seconds while it is seen (the app in
  // front, no page over it) and when the stream tells of an order (at most
  // once in 2 seconds; covered, once it is seen again); today's day card
  // shows them live.
  late final _today = OrdersToday(widget.data.chats.auth);
  StreamSubscription<Object?>? _todayLive;

  void _openOrders() {
    final open = widget.onOpenOrders ?? widget.data.chats.openOrders;
    if (open != null) {
      open();
      return;
    }
    unawaited(Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => StorefrontOrdersPage(auth: widget.data.chats.auth))));
  }

  /// "1 needs a rider": the orders waiting for one, each given from here.
  void _openNeedRider() => unawaited(
    Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => OrdersPickPage(auth: widget.data.chats.auth, does: OrdersDo.give))).then((_) => _today.read()),
  );

  /// The saved things came, or one was picked: the tools' "/" list goes or
  /// comes with the tags'.
  void _tagsChanged() {
    if (!mounted) return;
    _tools.typed(_tags.tagging ? '' : _text.text);
    setState(() {});
  }

  // TaskiemChat.tsx: with chat tools "@" tags things and businesses in
  // groups and finds businesses not yet linked; Taskiem is who is being
  // talked to, so it is not offered. "#" the business's own products, then
  // what suppliers sell; "/invoice" and the like what the person may see.
  late final TagBox _tags = TagBox(
    text: _text,
    sources: _tagSources,
    // Invoices, orders and customers searched on the server, every record
    // (menus-everywhere.md §7).
    searchRefs: (words, kinds, cursor) async {
      final r = await widget.data.api.chatRefs(q: words, kind: kinds, cursor: cursor, limit: '20');
      final now = widget.data.chats.now();
      return (list: [for (final x in r.refs) refTag(x, now, date: shortDate, status: refStatusWords)], cursor: r.cursor ?? '');
    },
    grouped: () => widget.data.chats.chatTools,
    taskiem: false,
    onChange: _tagsChanged,
    toolCalled: (q) => _trayTools(widget.data).calls(q),
    explore: (q) async => (await widget.data.chats.api.explore(q: q)).results,
    onExplore: (c) => showExploreCard(context, widget.data.chats, c, onOpen: widget.onOpenLink),
    // Saved things by @name (saved objects S1): Taskiem reads any of them.
    saved: SavedPicks(
      auth: widget.data.chats.auth,
      textsOnly: false,
      onChange: _tagsChanged,
    ),
    // "/smarto": a row picked is said; New Smarto opens its sheet at once.
    onSmarto: (words) => words == '/smarto new' ? unawaited(_newSmarto()) : unawaited(widget.data.say(text: words)),
    // Business apps, "/gorro" (biz_apps.dart): the person's own on You, else
    // the business's.
    apps: AppPicks(auth: widget.data.chats.auth, onChange: _appsCame),
    onApp: (app, words) => app != null && app.ownWord ? unawaited(_openApp(app)) : app != null && !app.added ? unawaited(_addApp(app)) : unawaited(widget.data.say(text: words)),
    onSaveNamed: (name) => unawaited(saveNamed(context, widget.data.chats.auth, name, business: true)),
    onAttachSaved: (s) => unawaited(attachSavedFile(context, widget.data.chats.auth, s, (f) => _composer.currentState?.choose(f))),
  );
  final _composer = GlobalKey<ComposerState>();

  /// The tray's apps are those added now: read again when it opens, if one
  /// was added or removed somewhere since.
  void _trayApps() {
    if (_tools.shown) unawaited(_tags.apps?.load());
  }

  /// The apps "/" finds came: what is typed is looked for in them.
  void _appsCame() {
    if (!mounted) return;
    _tools.apps = _tags.apps?.mine.isNotEmpty ?? false;
    _tags.typed();
    _tagsChanged();
  }

  Future<void> _linkedApp(String handle) async {
    try {
      final app = await AppsApi(widget.data.chats.auth).find(handle);
      if (!mounted) return;
      if (!app.added) return await _addApp(app);
      if (app.ownWord) return await _openApp(app);
      if (app.barred) return unawaited(widget.data.say(text: '/$handle'));
      if (_text.text.isEmpty) _text.value = TextEditingValue(text: '/$handle ', selection: TextSelection.collapsed(offset: handle.length + 2));
    } on Object catch (e) {
      if (mounted) showTkToast(context, e is ApiError && e.status == 404 ? 'No app answers to /$handle now.' : sayFailure(e), error: true);
    }
  }

  /// One whose word opens something of the business's own: what it does, as
  /// its card.
  Future<void> _openApp(PersonApp app) async {
    try {
      widget.data.merge(await AppsApi(widget.data.chats.auth).open(app.handle));
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
  }

  /// An app not added yet: its sheet, then its home card in the chat.
  Future<void> _addApp(PersonApp app) async {
    final got = await addApp(context, widget.data.chats.auth, app);
    if (got != null) widget.data.merge(got);
    unawaited(_tags.apps?.load());
  }

  /// New Smarto, and the one made shown.
  Future<void> _newSmarto([String title = '']) async {
    final made = await newSmarto(context, widget.data.chats.auth, title: title);
    if (made != null && mounted) unawaited(widget.data.say(text: '/smarto $made'));
  }

  /// "/smarto new", "/smarto edit ade" and "/smarto add ade" answered: the
  /// sheet each opens, over its card.
  void _smartoOpens(SmartoCardData c) => unawaited(_openSmarto(c));
  Future<void> _openSmarto(SmartoCardData c) async {
    final auth = widget.data.chats.auth;
    if (!mounted) return;
    switch (c.open) {
      case 'new':
        return _newSmarto(c.title.isEmpty ? c.name : c.title);
      case 'edit' when c.id != null && !c.gone && c.toChange:
        if (await editSmarto(context, auth, owner: c.owner, id: c.id!)) unawaited(widget.data.refresh());
      case 'add' when c.id != null && !c.gone:
        if (await addToSmarto(context, auth, owner: c.owner, id: c.id!, name: c.name, title: c.title, smart: c.view == 'one')) unawaited(widget.data.refresh());
    }
  }

  /// Attach's own here, after Photo and Camera (the founder's demo, 10
  /// December 2026): Saved (an "@" in the box, on the saved things), Send
  /// money (the ways the Wallet's Send offers, for who may pay people; the
  /// person's own wallet on You) and Pay a bill (airtime, data, electricity
  /// and TV, `buyBills`, for the same people).
  List<AttachItem> _attachMore() {
    final auth = widget.data.chats.auth;
    return [
      AttachItem(
        label: 'Saved',
        icon: 'b-bookmark',
        colour: AttachColour.saved,
        onTap: () {
          _tags.beginSaved();
          _composer.currentState?.focusBox();
        },
      ),
      if (auth.isYou || auth.can('money.pay')) AttachItem(label: 'Send money', icon: 'b-send', colour: AttachColour.send, onTap: () => unawaited(openWalletSend(context, auth))),
      if (auth.isYou || auth.can('money.pay')) AttachItem(label: 'Pay a bill', icon: 'b-bolt', colour: AttachColour.bill, onTap: () => unawaited(buyBills(context, auth, from: 'chat'))),
    ];
  }

  // The tools panel (ChatTools.tsx): every tool the person may open.
  late final _tools = ToolsController(chats: widget.data.chats)..box = _text;

  // Your tools' runs from here (made tools M1), each read until it ends.
  late final _runs = MadeRuns(widget.data.chats.auth, now: widget.data.chats.now);

  /// A tool of the business's own: its sheet, then its run here, its
  /// answer when it ends.
  /// True when a run was started.
  Future<bool> _openMade(MadeTool tool, {Map<String, dynamic> initial = const {}, String? button, String? words}) async {
    _tools.close();
    unawaited(widget.data.chats.prefs?.rememberTool(madeKey(tool)));
    final got = await showMadeToolSheet(
      context,
      auth: widget.data.chats.auth,
      tool: tool,
      initial: initial,
      words: words,
      button: button,
      onAlwaysAsk: (on) => _tools.setAlwaysAsk(tool.command, on),
    );
    if (got == null || !mounted) return false;
    final run = MadeRun(id: got.run, command: tool.command, name: tool.name, values: got.values, at: widget.data.chats.now());
    _runs.add(run);
    _reveal(run);
    return true;
  }

  /// The tool the conversation was opened for (the app icon's shortcut, a
  /// code scanned from the home screen): its sheet, filled in.
  void _openGiven() {
    final given = widget.openTool;
    if (given == null || !mounted) return;
    final tool = _tools.made.where((t) => t.command == given.command).firstOrNull;
    if (tool == null) {
      showTkToast(context, 'That tool isn’t one you can use here.', error: true);
      return;
    }
    unawaited(_openMade(tool, initial: given.initial));
  }

  /// Where each run's answer is drawn, to bring it into sight.
  final _runKeys = <String, GlobalKey>{};

  /// Those ended, so one that ends is brought into sight once.
  late final _ended = {for (final r in _runs.runs) if (!r.going) r.id};

  /// A run's answer into sight: it sits among the messages, before the
  /// cards that follow them.
  void _reveal(MadeRun r) {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final at = _runKeys[r.id]?.currentContext;
      if (at == null || !at.mounted) {
        final s = _threadKey.currentState?.scroll;
        if (s != null && s.hasClients) s.jumpTo(s.position.maxScrollExtent);
        return;
      }
      unawaited(Scrollable.ensureVisible(at, alignment: 0.95, duration: const Duration(milliseconds: 250), curve: Tk.easeOut));
    });
  }

  void _runsChanged() {
    for (final r in _runs.runs) {
      if (!r.going && _ended.add(r.id)) _reveal(r);
    }
  }

  /// A button on an answer, pressed by its token (made tools M2): the
  /// tool the server names, its form filled with the values it gives, the
  /// start carrying the button. A once button greys when its run starts,
  /// or when someone was first (said in the server's words).
  Future<void> _answerButton(MadeRun run, ToolButton b, String key) async {
    final token = b.token;
    if (token == null || token.isEmpty || _pressing) return;
    _pressing = true;
    PressToolButtonResponse p;
    try {
      p = await widget.data.chats.auth.api.pressToolButton(button: token);
    } on Object catch (e) {
      final no = pressRefused(e);
      if (no.spent) _runs.pressed(run, key);
      if (mounted) showTkToast(context, no.words, error: true);
      return;
    } finally {
      _pressing = false;
    }
    if (!mounted) return;
    final tool = _tools.made.where((t) => t.command == p.command).firstOrNull;
    if (tool == null) {
      showTkToast(context, 'That tool isn’t one you can use here.', error: true);
      return;
    }
    final started = await _openMade(tool, initial: p.inputs, button: token);
    if (started && p.once) _runs.pressed(run, key);
  }

  /// A button's press on its way: one at a time.
  bool _pressing = false;

  /// One of the business's pages, over the chat (its tile, or "/" and its name).
  void _openOnePage(String name) {
    _tools.close();
    unawaited(openPage(context, widget.data.chats.auth, name, backLabel: 'Back to Taskiem'));
  }

  /// A menu row's page, where the app has it as a screen.
  bool _openPage(String path) => openAppPage(context, widget.data.chats.auth, path, backLabel: 'Back to Taskiem', live: widget.data.chats.live);

  /// A tool into the message box, highlighted (tool_in_box.dart); false when
  /// the box is not free for it.
  bool _holdTool(HeldTool x) {
    if (!(_composer.currentState?.free ?? false)) return false;
    // One of the business's own is said something at once: the keyboard
    // comes up over the tray.
    if (x.made != null) _tray.currentState?.typing();
    _tools.hold(x);
    if (x.made != null) _composer.currentState?.focusBox();
    return true;
  }

  late final _opens = ToolOpens(
    row: (tool, row) => _openTool(tool, openId: row.id),
    all: (tool) {
      _tools.letGo();
      _openTool(tool);
    },
    add: (tool) => tool.add == null || !mayEdit(tool.key, _tools.can)
        ? null
        : (
            label: tool.add!,
            onTap: () {
              _tools.letGo();
              _openTool(tool, add: true);
            },
          ),
    form: () {
      final made = _tools.held?.made;
      if (made != null) unawaited(_sayTool(made, null));
    },
  );

  /// The form of the tool in the box, filled in from the words; the tool
  /// stays there, with them, until its run starts.
  Future<void> _sayTool(MadeTool made, String? words) async {
    if (await _openMade(made, words: words)) _tools.letGo(used: true);
  }

  void _openTool(Tool tool, {String? openId, bool add = false}) {
    _tools.close();
    // Sell, the handover and availability have sheets of their own: not a
    // list.
    // Sell, Handover and Availability have sheets of their own; what they
    // record lands here as a diary line.
    void landed() {
      _tools.letGo();
      unawaited(widget.data.pull().catchError((Object _) {}));
      unawaited(widget.data.chats.load());
    }

    if (tool.key == 'availability') {
      unawaited(
        showAvailabilitySheet(
          context,
          auth: widget.data.chats.auth,
          onChanged: () {
            // Changed: read now, not only once five seconds old.
            _tools.refresh(tool);
            landed();
          },
        ),
      );
      return;
    }

    // Customers: your chat link and an offer, in a sheet of their own.
    if (tool.key == 'customers') {
      unawaited(showCustomersSheet(context, widget.data.chats.auth));
      return;
    }
    if (tool.key == 'sell') {
      unawaited(showSellSheet(context, auth: widget.data.chats.auth, onSold: landed, inChat: true, first: openId));
      return;
    }
    if (tool.key == 'handover') {
      unawaited(showHandoverSheet(context, auth: widget.data.chats.auth, onSent: landed));
      return;
    }
    showToolSheet(
      context,
      tools: _tools,
      tool: tool,
      detail: toolDetail(widget.data.chats.auth),
      openId: openId,
      add: add,
      // Saved: its diary line here at once, and the alerts read again.
      onSaved: (_) {
        _tools.letGo();
        unawaited(widget.data.pull().catchError((Object _) {}));
        unawaited(widget.data.chats.load());
      },
    );
  }

  /// A school's tools, first (as drawn): its students, cash at the desk,
  /// debtors and clearance, each its School page.
  List<ExtraTile> _schoolTiles(TaskiemData d) {
    final auth = d.chats.auth;
    if (auth.me?.schools != true || !auth.can('school.read')) return const [];
    void go(Widget page) {
      _tools.close();
      Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));
    }

    return [
      (key: 'school-students', title: 'Students', icon: 'b-person', line: 'Their balance, their account', onPick: () => go(StudentsPage(auth: auth))),
      if (auth.can('school.manage'))
        (key: 'school-payment', title: 'Record a payment', icon: 'b-fees', line: 'Cash at the desk', onPick: () => go(StudentsPage(auth: auth))),
      (key: 'school-debtors', title: 'Debtors', icon: 'b-hand', line: 'Reminders, promises', onPick: () => go(DebtorsPage(auth: auth))),
      (key: 'school-clearance', title: 'Clearance', icon: 'b-gate', line: 'Who may sit exams', onPick: () => go(ClearancePage(auth: auth))),
    ];
  }

  /// TaskiemChat.tsx extras: the briefing, tasks, and clocking in and out.
  List<ExtraTile> _extras(TaskiemData d) {
    final can = d.chats.auth.can;
    void pick(VoidCallback f) {
      _tools.close();
      f();
    }

    return [
      if (d.briefs) (key: 'briefing', title: 'Briefing', icon: 'sparkle', line: "Today's numbers", onPick: () => pick(() => _showBriefing(d))),
      // Tasks, given and done: the Tasks screen.
      (key: 'tasks', title: 'Tasks', icon: 'check', line: 'To do, and given', onPick: () => pick(() => openTasks(context, d.chats.auth))),
      // Ready-made tools (made tools §13): recipes to add, for builders.
      if (can('workflow.edit'))
        (key: 'recipes', title: 'Add a tool', icon: 'plus', line: 'Ready-made', onPick: () => pick(() => unawaited(openRecipes(context, d.chats.auth, backLabel: 'Back to Taskiem')))),
      // Clocking in and out, as "in" and "out" are said: for staff.
      if (!can('member.manage')) ...[
        (key: 'clock-in', title: 'Clock in', icon: 'clock', line: 'Start your shift', onPick: () => pick(() => d.say(text: 'in'))),
        (key: 'clock-out', title: 'Clock out', icon: 'clock', line: 'End your shift', onPick: () => pick(() => d.say(text: 'out'))),
      ],
    ];
  }

  TagSources _tagSources() {
    final d = widget.data;
    final own = d.ownProducts;
    final now = d.chats.now();
    return (
      items: [
        ...own,
        for (final p in d.suppliers)
          for (final it in p.items)
            if (it.available)
              TagSuggestion(
                kind: 'item',
                id: '${p.link}:${it.itemId}',
                name: it.name,
                sub: '${p.business} · ${priceWords(it)}',
                category: it.category,
                words: it.description,
              ),
      ],
      services: const [],
      businesses: [
        for (final x in d.chats.conversations)
          if (x.state == 'active') TagSuggestion(kind: 'business', id: x.link, name: x.name),
      ],
      refs: {
        ...refSources([for (final r in d.refs) refTag(r, now, date: shortDate, status: refStatusWords)]),
        'product': own,
      },
    );
  }

  @override
  void initState() {
    super.initState();
    // The words left unsent here, back in the box, and kept as they change.
    _text.text = widget.data.chats.draft('taskiem');
    // (A message a card's sentence took the place of is the one kept.)
    _text.addListener(() => widget.data.chats.setDraft('taskiem', _tags.waiting ?? _text.text));
    _text.addListener(_tags.typed);
    // "/" and a word as the whole message: the panel, filtered by it.
    _text.addListener(() => _tools.typed(_tags.tagging ? '' : _text.text));
    if (widget.data.messages == null) widget.data.open();
    widget.data.onSmartoOpens = _smartoOpens;
    if (widget.app case final app?) unawaited(_linkedApp(app));
    // The business's own tools, read now: the tools button shows for them
    // even with the built-in tools off.
    // The rest once it has slid in: the slide has the phone to itself.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      afterSlideIn(context, () {
        if (!mounted) return;
        unawaited(widget.data.loadTags());
        unawaited(_tools.loadMade().then((_) => _openGiven()));
        unawaited(_tools.loadPages());
        unawaited(_tags.apps?.load());
        _tools.addListener(_trayApps);
      });
    });
    _runs.addListener(_runsChanged);
    if (_today.works) {
      unawaited(_today.read());
      startPolling(ordersTodayEvery, () => unawaited(_today.read()));
      _todayLive = widget.data.chats.live?.events.where(OrdersToday.about).listen((_) => readWhenSeen(_today.changed));
    }
    // The menus' catalogue, read now, so a menu is drawn whole at once.
    unawaited(catalogueOf(widget.data.chats.auth).then((_) {}, onError: (Object _) {}));
    widget.data.chats.viewingTaskiem = true;
    // A payment recorded from its sheet: its card lands here.
    owingChanged.addListener(_owing);
    _back = widget.data.givenBack.listen((words) {
      if (_text.text.isEmpty || _tags.waitAgain()) putWords(_text, words);
    });
  }

  void _owing() => unawaited(widget.data.pull().catchError((Object _) {}));

  @override
  void dispose() {
    owingChanged.removeListener(_owing);
    _todayLive?.cancel();
    // Not another screen's of the same chat, opened since.
    if (widget.data.onSmartoOpens == _smartoOpens) widget.data.onSmartoOpens = null;
    _today.dispose();
    _sel.dispose();
    _tools.dispose();
    _runs.dispose();
    widget.data.chats.viewingTaskiem = false;
    _back?.cancel();
    _tags.dispose();
    _text.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final pad = MediaQuery.paddingOf(context);
    final d = widget.data;
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      child: Semantics(
        label: 'Conversation with Taskiem',
        container: true,
        child: WallpaperBox(
          ground: t.chatWallpaper,
          doodle: t.chatDoodle,
          child: ListenableBuilder(
            listenable: Listenable.merge([d, _runs]),
            builder: (context, _) => Column(
              children: [
                ColoredBox(
                  // The head on a bar of its own, as WhatsApp's (under the phone's
                  // status bar too), apart from the wallpaper.
                  color: t.panel,
                  child: Padding(
                    padding: EdgeInsets.only(top: pad.top),
                    child: SelectionHead(selection: _sel, child: ChatHeadBar(
                      onBack: widget.onBack,
                      // Taskiem's mark, the brand's own file, round.
                      avatar: ClipOval(child: SvgPicture.asset('assets/brand/mark.svg', width: 42, height: 42)),
                      title: 'Taskiem',
                      subtitle: d.offline ? 'Waiting for network…' : (d.chats.auth.me?.tenantName ?? 'Your assistant'),
                      typing: d.busy,
                    )),
                  ),
                ),
                OrdersTodayBar(today: _today, onOpen: _openOrders, onRider: _openNeedRider),
                Expanded(
                  // The tray up: a press on the chat puts it away; what is in
                  // the chat still answers its own press.
                  child: ToolFindsUnder(tools: _tools, opens: _opens, child: ListenableBuilder(
                    listenable: _tools,
                    child: _thread(context, d),
                    builder: (context, child) => GestureDetector(
                      behavior: HitTestBehavior.translucent,
                      excludeFromSemantics: true,
                      onTap: _tools.opened ? _tools.close : (_tools.held != null && _tools.find.text.isEmpty ? _tools.letGo : null),
                      child: child,
                    ),
                  )),
                ),
                // The message waits while a tool is in the box.
                ListenableBuilder(
                  listenable: _tools,
                  builder: (context, _) => _tags.anchor(context, shown: _tools.held == null),
                ),
                // "/" and a word: the tools it finds, over the box.
                ToolsFind(of: _trayTools(d)),
                // A sentence starting with a phrase one of the person's
                // tools says: "Open X, filled in" over the box (the web's
                // chip). Sent instead, the words go to the chat.
                ListenableBuilder(
                  listenable: Listenable.merge([_tools, _text]),
                  builder: (context, _) => MadeToolBubble(
                    found: _shortcut,
                    onOpen: (tool, words) {
                      _text.clear();
                      unawaited(_openMade(tool, words: words.isEmpty ? null : words));
                    },
                  ),
                ),
                Focus(
                  // The caret in the box: the keyboard, in the tray's place.
                  canRequestFocus: false,
                  skipTraversal: true,
                  includeSemantics: false,
                  onFocusChange: (on) {
                    if (on) _tray.currentState?.typing();
                  },
                  child: ListenableBuilder(
                  listenable: _tools,
                  builder: (context, _) => Composer(
                    key: _composer,
                    attachMore: _attachMore,
                    onSayTool: (made, words) => unawaited(_sayTool(made, words)),
                    tools: d.chats.chatTools || _tools.made.isNotEmpty || _tools.pages.isNotEmpty || _tools.apps ? _tools : null,
                    text: _text,
                    ghost: _tags.ghost,
                    // TaskiemChat.tsx: with chat tools "Ask Taskiem, or @ to
                    // tag"; a phone shows the words before the comma.
                    hint: 'Ask Taskiem',
                    label: 'Message to Taskiem',
                    rules: taskiemFiles,
                    busy: d.busy,
                    // The room under it is the tray's.
                    bottom: 0,
                    pickers: widget.pickers,
                    recorder: widget.recorder,
                    onSend: (words, file) {
                      // Tags name things for Taskiem in the words alone.
                      _tags.take(words);
                      // "/smarto …" is Taskiem's own, whatever a tool is called.
                      final smarto = saysSmarto(words);
                      final made = file == null && !smarto ? madeByCommand(_tools.made, words) : null;
                      final page = file == null && made == null && !smarto ? _tools.pageCalled(words) : null;
                      if (file != null) {
                        d.sendFile(file, words);
                      } else if (page != null) {
                        // "/tickets": the page opens over the chat (pages §9).
                        _text.clear();
                        _openOnePage(page.name);
                      } else if (made != null) {
                        // "/expense 4500 diesel": its form, filled in from
                        // the words; nothing starts before its own button.
                        unawaited(_openMade(made.tool, words: made.words));
                      } else if (d.briefs && asksBriefing(words)) {
                        // Asked for by name: the card, not a message.
                        _showBriefing(d);
                      } else {
                        d.say(text: words);
                      }
                    },
                  ),
                  ),
                ),
                ToolsTray(key: _tray, of: _trayTools(d), auth: d.chats.auth, topic: _topicRows),
              ],
            ),
          ),
        ),
      ),
    );
  }

  final _tray = GlobalKey<ToolsTrayState>();

  TrayTools _trayTools(TaskiemData d) => TrayTools(
    tools: _tools,
    onOpen: _openTool,
    // Taskiem's own come with the built-in tools.
    lead: d.chats.chatTools ? _schoolTiles(d) : const [],
    extras: d.chats.chatTools ? _extras(d) : const [],
    recent: d.chats.prefs?.recentTools ?? const [],
    onMade: (x) => unawaited(_openMade(x)),
    onPage: (p) => _openOnePage(p.name),
    onHold: _holdTool,
    apps: _appTiles(d),
    asks: _appAsks(d),
  );

  /// What can be asked of them at once: the first of each, then the second,
  /// up to four. Not of one that is paused or closed: it does not answer.
  /// Nor of one whose word is the business's own tool's: the tool would open.
  List<TrayItem> _appAsks(TaskiemData d) {
    final mine = [for (final a in _tags.apps?.mine ?? const <PersonApp>[]) if (appStands(a).isEmpty && !a.ownWord) a];
    return [
      for (var n = 0; n < 4; n++)
        for (final a in mine)
          if (n < a.commands.length)
            TrayItem(key: 'ask:${a.handle} ${a.commands[n].name}', title: a.commands[n].title, icon: appIcon(a.commands[n].title), colour: (l) => l.yours, said: a.name, onTap: () {
              _tools.close();
              unawaited(d.say(text: '/${a.handle} ${a.commands[n].name}'));
            }),
    ].take(4).toList();
  }

  /// The person's apps on You, else the business's: one pressed is asked as "/gorro" is.
  List<TrayItem> _appTiles(TaskiemData d) {
    final mine = _tags.apps?.mine ?? const <PersonApp>[];
    void open(void Function() f) {
      _tools.close();
      f();
    }
    return [
      if (mine.isNotEmpty) ...[
        for (final a in mine.take(7)) TrayItem(key: 'app:${a.handle}', title: a.name, icon: 'b-store', colour: (l) => l.yours, said: a.about, mark: (side) => AppMark(name: a.name, colour: a.colour, size: side), onTap: () => open(() => unawaited(a.ownWord ? _openApp(a) : d.say(text: '/${a.handle}')))),
        TrayItem(key: 'app:all', title: 'All apps', icon: 'grid', colour: (l) => l.yours, said: '${mine.length} added', onTap: () => open(() => unawaited(tkPush<void>(context, AppsPage(auth: d.chats.auth))))),
      ],
    ];
  }

  /// A topic's choices in the tray (menus-everywhere.md §4): one pressed is
  /// as pressed in a menu of the chat.
  Widget _topicRows(BuildContext context, ChatTopic topic, VoidCallback done) {
    final d = widget.data;
    return MenuCard(
      auth: d.chats.auth,
      menu: MenuMessage(topic: topic.id),
      open: true,
      tray: true,
      onDone: done,
      busy: d.busy,
      onAct: (a) => unawaited(d.say(reply: 'act:${a.id}', text: a.title)),
      onTool: (key, add) {
        final tool = tools.where((t) => t.key == key).firstOrNull;
        if (tool == null) return false;
        _openTool(tool, add: add);
        return true;
      },
      onPage: _openPage,
      onForm: (reply, text) => unawaited(d.say(reply: reply, text: text)),
    );
  }

  final _threadKey = GlobalKey<ThreadViewState<TaskiemLine>>();

  /// What the person sent a tool, as their message: its name, then every
  /// value as the server read it (the echo of made tools §8), or its
  /// command when it took none.
  static String _echoWords(MadeRun r) => ['*${r.name}*', if (r.values.isEmpty) '/${r.command}', for (final v in r.values) '${v.$1}: ${v.$2}'].join('\n');

  Future<void> _showBriefing(TaskiemData d) async {
    final ok = await d.showBriefing();
    if (!mounted) return;
    if (!ok) {
      showTkToast(context, 'The briefing didn\'t load. Try again.', error: true);
      return;
    }
    // Into sight: it is after the messages, at the end.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final s = _threadKey.currentState?.scroll;
      if (s != null && s.hasClients) s.jumpTo(s.position.maxScrollExtent);
    });
  }

  /// A line's id in the thread.
  static String _idOf(TaskiemLine x) => x.id == nilId ? '${x.id}-${x.m.createdAt}' : x.id;

  /// The thread's lines as last drawn.
  List<TaskiemLine>? _held;

  /// The messages held (WhatsApp's selection, menu.dart).
  late final _sel = MessageSelection(actsOf: _actsOf);

  /// TaskiemChat.tsx: a message's menu holds Copy (not one still going),
  /// and Save as….
  HeldActs? _actsOf(String id) {
    final x = _held?.where((x) => _idOf(x) == id).firstOrNull;
    if (x == null || x.local || x.m.text.isEmpty) return null;
    final m = x.m;
    final auth = widget.data.chats.auth;
    // The person's voice note (voice_note_card.dart): Delete the recording
    // while it is kept; nothing to copy.
    final note = voiceNoteState(m);
    if (note == VoiceNoteState.gone) return null;
    if (note == VoiceNoteState.play) {
      return HeldActs(
        what: 'Your voice note',
        mine: true,
        more: [
          MenuItem('trash', 'Delete the recording', () {
            unawaited(
              deleteTaskiemRecording(context, auth, m).then((now) {
                if (now != null) widget.data.merge([now]);
              }),
            );
          }, danger: true),
        ],
      );
    }
    final said = heardWords(m);
    final first = said.split('\n').first;
    return HeldActs(
      what: first.length > 60 ? first.substring(0, 60) : first,
      mine: m.inbound,
      words: said,
      more: [
        // Save as… (saved objects S1, part 4): in a business, its saved things for whoever may manage them.
        MenuItem('note', 'Save as…', () => saveFromWords(context, auth, said, business: true)),
      ],
    );
  }

  Widget _thread(BuildContext context, TaskiemData d) {
    final t = TkTheme.tokens(context);
    final known = d.known;
    // Your tools' runs among the messages: what the person sent each, then
    // its answer; the history's own copy of an answer left out.
    final runs = _runs.runs;
    final list = d.messages == null
        ? null
        : runs.isEmpty
        ? d.messages
        : ([
            for (final x in d.messages!)
              if (x.m.inbound || !runs.any((r) => isAnswerCopy(r, x.m.text, x.m.createdAt))) x,
            for (final r in runs) ...[
              TaskiemLine(
                TaskiemMessage(id: 'run-${r.id}-echo', channel: 'web', inbound: true, kind: 'text', text: _echoWords(r), createdAt: r.at),
                run: r,
                echo: true,
              ),
              TaskiemLine(
                TaskiemMessage(
                  id: 'run-${r.id}',
                  channel: 'web',
                  inbound: false,
                  kind: 'text',
                  text: runWordsOf(r) ?? '',
                  createdAt: r.at.add(const Duration(milliseconds: 1)),
                ),
                run: r,
              ),
            ],
          ]..sort((p, q) => p.m.createdAt.compareTo(q.m.createdAt)));
    // For each of Taskiem's answers with buttons, the one pressed (the
    // person's next message, when it is the button's title); which of the
    // person's messages Taskiem has answered (their ticks go blue); and
    // whose buttons press (the newest answer with their ids, if nothing
    // has been said since).
    final pressed = <String, String>{};
    final answered = <String>{};
    String? pressable;
    final l = list ?? const <TaskiemLine>[];
    for (var i = 0; i < l.length; i++) {
      final m = l[i].m;
      final next = i + 1 < l.length ? l[i + 1].m : null;
      if (!m.inbound && (m.buttons?.isNotEmpty ?? false) && next != null && next.inbound) pressed[l[i].id] = next.text;
      if (m.inbound && l.skip(i + 1).any((x) => !x.m.inbound)) answered.add(l[i].id);
    }
    for (var i = l.length - 1; i >= 0; i--) {
      final m = l[i].m;
      if (m.inbound) break;
      if (m.buttons?.any((b) => b.id != null) ?? false) {
        pressable = l[i].id;
        break;
      }
    }
    // The newest menu stays open while nothing has been said since it;
    // every other folds (chat-menus.md §6.1; folding once the person types
    // something else, 21 November 2026).
    String? lastMenu;
    for (final x in l.reversed) {
      if (x.m.inbound) break;
      if (x.m.kind == 'menu') {
        lastMenu = x.id;
        break;
      }
    }
    // One order's lines one line; changes close together one line
    // (diary_fold.dart), as a business chat's.
    final folds = foldDiary<TaskiemLine>(
      l,
      id: (x) => x.id,
      at: (x) => x.m.createdAt,
      diary: (x) => x.m.kind == 'diary',
      order: (x) => x.m.orderRef,
      now: d.chats.now(),
    );
    final byId = {for (final x in l) x.id: x};
    // One card per approval: the server draws it on one message; a second
    // that names it (sent on another chat app) stays its words.
    final approvalAt = <String, String>{};
    for (final x in l) {
      final a = x.m.approval;
      if (a != null) approvalAt.putIfAbsent('${a.runId}/${a.stepId}', () => x.id);
    }
    Widget diaryLine(TaskiemMessage m, {Widget? more}) {
      // A payment's (or a batch's) line says how it stands now (H7).
      if (m.payment != null || m.batch != null) {
        return PayDiaryLine(auth: d.chats.auth, words: m.text, when: 'You, ${clock(m.createdAt)}', time: clock(m.createdAt), payment: m.payment, batch: m.batch, fold: more);
      }
      return DiaryLine(words: m.text, when: 'You, ${clock(m.createdAt)}', time: clock(m.createdAt), more: more);
    }
    return SelectionScope(selection: _sel, child: NotificationListener<ScrollEndNotification>(
      // Seen once the person is at the newest end.
      onNotification: (n) {
        if (n.metrics.maxScrollExtent - n.metrics.pixels <= 80) d.seen();
        return false;
      },
      child: ThreadView<TaskiemLine>(
        key: _threadKey,
        selection: _sel,
        // The lines folded into another are not the thread's items at all
        // (a thread of empty rows would keep measuring itself).
        items: _held = list == null ? null : [for (final x in list) if (!folds.hidden.contains(x.id)) x],
        of: (id: _idOf, at: (x) => x.m.createdAt, mine: (x) => x.m.inbound),
        arrival: (x) => x.m.kind == 'diary'
            ? TkArrival.diary
            : x.m.kind == 'chart' || x.m.kind == 'low_stock' || x.m.kind == 'money_in' || x.m.kind == 'debtors' || x.m.kind == 'debt_paid' || x.m.kind == 'smarto' || x.m.kind == 'app' || (x.run != null && !x.echo && runWordsOf(x.run!) == null)
            ? TkArrival.card
            : TkArrival.bubble,
        now: d.chats.now(),
        unread: folds.unread(d.unread),
        hasOlder: d.hasOlder,
        onOlder: d.older,
        tail: d.briefing == null && d.alerts.isEmpty
            ? null
            : Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (d.briefing != null) ...[
                    BriefingCard(
                      key: ValueKey(d.briefingShown),
                      briefing: d.briefing!,
                      auth: d.chats.auth,
                      away: d.briefingAway,
                      onAsk: (w) => d.say(text: w),
                      onTile: (key) {
                        final auth = d.chats.auth;
                        void push(Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));
                        switch (key) {
                          case 'stock':
                            final tool = tools.where((x) => x.key == 'stock').firstOrNull;
                            if (tool != null) _openTool(tool);
                          case 'deliveries':
                            push(DeliveriesPage(auth: auth));
                          case 'bookings':
                            push(BookingsPage(auth: auth));
                          case 'owed':
                            push(InvoicesPage(auth: auth));
                          case 'money_in':
                            push(MoneyPage(auth: auth, backLabel: 'Back to Taskiem'));
                          case 'to_match':
                            push(InvoiceMatchPage(auth: auth));
                          case 'staff':
                            push(StaffPage(auth: auth));
                          case 'tasks':
                            push(TasksPage(auth: auth));
                          case 'school:debtors':
                            push(DebtorsPage(auth: auth));
                          case 'school:clearance':
                            push(ClearancePage(auth: auth));
                          case 'school:waiting':
                            push(PaymentsPage(auth: auth, status: 'pending'));
                          case 'school:match':
                            push(InvoiceMatchPage(auth: auth));
                          default:
                            showComingSoon(context);
                        }
                      },
                    ),
                    const SizedBox(height: 2),
                  ],
                  AlertCards(
                    alerts: d.alerts,
                    auth: d.chats.auth,
                    chats: d.chats,
                    now: d.chats.now(),
                    onChanged: () {
                      d.loadCards();
                      d.pull();
                    },
                    onSaid: d.merge,
                    // Not for an invoice: said as a reply button is.
                    onReply: (reply, words) => unawaited(d.say(reply: reply, text: words)),
                    onOpen: (what, a) {
                      final tool = tools.where((x) => x.key == what).firstOrNull;
                      if (what == 'customer' && (a.id ?? '').isNotEmpty) {
                        widget.onOpenCustomer?.call(a.id!);
                      } else if (what == 'rider' && (a.reference ?? '').isNotEmpty) {
                        // Assign rider: the next in turn, or one by name.
                        unawaited(
                          showRiderSheet(
                            context,
                            auth: d.chats.auth,
                            reference: a.reference!,
                            line: a.line,
                            onDone: () {
                              d.loadCards();
                              unawaited(d.pull().catchError((Object _) {}));
                            },
                          ),
                        );
                      } else if (tool != null && (what == 'orders' || what == 'stock')) {
                        // Review order, Record stock in: the row in its tool's sheet.
                        _openTool(tool, openId: a.id);
                      } else if (what == 'match' && (a.id ?? '').isNotEmpty) {
                        // Match it: what the money pays.
                        unawaited(
                          showMatchSheet(
                            context,
                            auth: d.chats.auth,
                            entry: a.id!,
                            amount: a.amountKobo,
                            line: a.line,
                            onMatched: (out) => d.merge(out.said),
                            onDone: () {
                              d.loadCards();
                              unawaited(d.pull().catchError((Object _) {}));
                            },
                          ),
                        );
                      } else if (what == 'reorder' && a.reorder != null) {
                        // Reorder: the supplier's shop, the low item (or
                        // its low sizes, in the product's grid) in the bag.
                        final r = a.reorder!;
                        unawaited(
                          showOrderSheet(
                            context,
                            chats: d.chats,
                            link: r.link,
                            business: r.supplier,
                            start: r.sizes != null
                                ? OrderStart(itemId: r.sellerItemId, qty: {for (final e in r.sizes!.entries) e.key: (e.value as num).toInt()})
                                : OrderStart(qty: {r.sellerItemId: r.quantity}),
                            onSent: (_) {
                              d.loadCards();
                              unawaited(d.pull().catchError((Object _) {}));
                            },
                          ),
                        );
                      } else {
                        showComingSoon(context);
                      }
                    },
                  ),
                ],
              ),
        errors: [?d.error],
        empty: Text.rich(
          TextSpan(
            children: [
              const TextSpan(text: 'This is the conversation you have with Taskiem on your phone. Say '),
              TextSpan(
                text: 'help',
                style: tkText(size: 13, weight: 700, color: t.muted),
              ),
              const TextSpan(text: ' to see what it can do, or '),
              TextSpan(
                text: 'status',
                style: tkText(size: 13, weight: 700, color: t.muted),
              ),
              const TextSpan(text: ' to see how the business is doing.'),
            ],
          ),
          textAlign: TextAlign.center,
          style: tkHint(t),
        ),
        render: (x, prev) {
          final m = x.m;
          // A tool's answer that is more than words: its card.
          if (x.run != null && !x.echo && runWordsOf(x.run!) == null) {
            return Padding(
              key: _runKeys.putIfAbsent(x.run!.id, GlobalKey.new),
              padding: const EdgeInsets.only(top: 6),
              child: MadeAnswerCard(run: x.run!, auth: d.chats.auth, now: d.chats.now, onButton: _answerButton),
            );
          }
          if (m.kind == 'menu') {
            final menu = MenuMessage.parse(m.text);
            if (menu != null) {
              return MenuCard(
                key: ValueKey('menu-${x.id}'),
                auth: d.chats.auth,
                id: x.id,
                menu: menu,
                open: x.id == lastMenu,
                busy: d.busy,
                onAct: (a) => d.say(reply: 'act:${a.id}', text: a.title),
                onTool: (key, add) {
                  final tool = tools.where((t) => t.key == key).firstOrNull;
                  if (tool == null) return false;
                  _openTool(tool, add: add);
                  return true;
                },
                onPage: (path) => _openPage(path),
                onForm: (reply, text) => d.say(reply: reply, text: text),
              );
            }
          }
          // This month's payroll (P4b-3): its card, drawn from Payrolla now.
          if (m.kind == 'payroll_run') {
            final card = payrollCardOf(m.text);
            if (card != null) return PayrollChatCard(key: ValueKey('payroll-${x.id}'), auth: d.chats.auth, run: card.run, period: card.period, live: d.chats.live);
          }
          // "Add musa to payroll": the Add someone form opens from its card,
          // over the chat; saved, the card says who was added.
          if (m.kind == 'payroll_add') {
            final card = payrollAddCardOf(m.text);
            if (card != null) {
              return PayrollAddChatCard(key: ValueKey('payroll-add-${x.id}'), auth: d.chats.auth, id: x.id, staff: card.staff, name: card.name, employee: card.employee);
            }
          }
          // A payslip (P4b-4): the employee's own card, drawn from Payrolla now.
          if (m.kind == 'payslip') {
            final card = payslipCardOf(m.text);
            if (card != null) return PayslipChatCard(key: ValueKey('payslip-${x.id}'), auth: d.chats.auth, payslip: card.payslip, period: card.period);
          }
          // A sale from the chat's Sell sheet: its card, with See the sale
          // and Send receipt.
          if (m.kind == 'sale') {
            final card = SaleCardData.parse(m.text);
            if (card != null) {
              return SaleChatCard(key: ValueKey('sale-${x.id}'), auth: d.chats.auth, card: card, when: 'You, ${clock(m.createdAt)}', onDiary: d.pull);
            }
          }
          // A spend said in words, checked and saved on its card; "what did
          // I spend?" as bars by label (expense_card.dart).
          if (m.kind == 'expense') {
            final card = ExpenseCardData.parse(m.text);
            if (card != null) {
              return ExpenseChatCard(key: ValueKey('expense-${x.id}'), auth: d.chats.auth, id: x.id, card: card, onSaved: () => unawaited(d.pull().catchError((Object _) {})));
            }
          }
          // Monday's card of last week's money (money_week_card.dart).
          if (m.kind == 'money_week') {
            final card = MoneyWeekData.parse(m.text);
            if (card != null) {
              return MoneyWeekChatCard(key: ValueKey('money-week-${x.id}'), auth: d.chats.auth, card: card, onSent: () => unawaited(d.pull().catchError((Object _) {})));
            }
          }
          // An order from the business's page, followed to Delivered
          // (page_order_card.dart).
          if (m.kind == 'page_order') {
            final card = PageOrderCardData.parse(m.text);
            if (card != null) return PageOrderChatCard(key: ValueKey('page-order-${x.id}'), auth: d.chats.auth, id: x.id, card: card);
          }
          // The day of orders, one card a day: today's live from the pinned
          // bar's counts; once the day has ended, its record
          // (order_day_card.dart).
          if (m.kind == 'order_day') {
            final card = OrderDayData.parse(m.text);
            if (card != null) return OrderDayChatCard(key: ValueKey('order-day-${x.id}'), card: card, today: _today, onOpen: _openOrders);
          }
          // A leak Taskiem found: closed from its card, Undo for 24 hours
          // (leak_card.dart).
          if (m.kind == 'leak') {
            final card = LeakCardData.parse(m.text);
            if (card != null) return LeakChatCard(key: ValueKey('leak-${x.id}'), auth: d.chats.auth, card: card);
          }
          // Account details sent alone: Pay and Save as on their card
          // (account_card.dart).
          if (m.kind == 'account_read') {
            final card = accountCardOf(m.text);
            if (card != null) return AccountChatCard(key: ValueKey('account-${x.id}'), auth: d.chats.auth, id: x.id, card: card);
          }
          // Money that came in, and a match made from its card with Undo
          // (money_in_card.dart).
          if (m.kind == 'money_in') {
            final card = MoneyInData.parse(m.text);
            if (card != null) {
              return MoneyInChatCard(key: ValueKey('money-in-${x.id}'), auth: d.chats.auth, id: x.id, card: card, now: d.chats.now, onSaid: d.merge);
            }
          }
          if (m.kind == 'matched') {
            final card = MatchedData.parse(m.text);
            if (card != null) {
              return MatchedMessage(key: ValueKey('matched-${x.id}'), auth: d.chats.auth, m: m, card: card, first: prev == null || prev.m.inbound, under: prev?.m.kind == 'money_in' && MoneyInData.parse(prev!.m.text)?.entryId == card.entryId, onSaid: d.merge);
            }
          }
          // Debtors, and a payment recorded (owing.dart).
          if (m.kind == 'debtors') {
            final card = DebtorsCardData.parse(m.text);
            if (card != null) return DebtorsChatCard(key: ValueKey('debtors-${x.id}'), auth: d.chats.auth, id: x.id, card: card, now: d.chats.now);
          }
          // What a business app answered or asks (biz_app_card.dart).
          if (m.kind == 'app') {
            final card = AppCardData.parse(m.text);
            if (card != null) return AppChatCard(key: ValueKey('app-${x.id}'), auth: d.chats.auth, card: card, now: d.chats.now, onSaid: d.merge, onChanged: d.refresh);
          }
          // "/smarto": all of them, one, or New Smarto (smarto_card.dart).
          if (m.kind == 'smarto') {
            final card = SmartoCardData.parse(m.text);
            if (card != null) {
              return SmartoChatCard(
                key: ValueKey('smarto-${x.id}'),
                auth: d.chats.auth,
                card: card,
                onSay: (words) => unawaited(d.say(text: words)),
                onStart: (before, after, name) {
                  _tags.start(before, after, name);
                  _composer.currentState?.focusBox();
                },
                onChanged: () => unawaited(d.refresh()),
              );
            }
          }
          if (m.kind == 'debt_paid') {
            final card = DebtPaidData.parse(m.text);
            if (card != null) return DebtPaidChatCard(key: ValueKey('debt-paid-${x.id}'), auth: d.chats.auth, card: card);
          }
          if (m.kind == 'spending') {
            final chart = SpendingChartData.parse(m.text);
            if (chart != null) return SpendingChatCard(auth: d.chats.auth, chart: chart);
          }
          if (m.kind == 'chart') {
            final chart = ChartData.parse(m.text);
            if (chart != null) return ChartCard(chart: chart);
          }
          // "stock" answered: the low items as one card; "how many" of a
          // low item a supplier sells: Reorder under the words
          // (stock_card.dart).
          if (m.kind == 'low_stock') {
            final items = lowStockOf(m.text);
            if (items != null) {
              return Align(
                alignment: Alignment.centerLeft,
                child: Container(
                  constraints: const BoxConstraints(maxWidth: 480),
                  padding: const EdgeInsets.symmetric(vertical: 4),
                  child: LowStockCard(
                    key: ValueKey('low-stock-${x.id}'),
                    items: items,
                    auth: d.chats.auth,
                    chats: d.chats,
                    onStock: (a) {
                      final tool = tools.where((t) => t.key == 'stock').firstOrNull;
                      if (tool != null) _openTool(tool, openId: a.id);
                    },
                  ),
                ),
              );
            }
          }
          if (m.kind == 'reorder') {
            final r = reorderOf(m.text);
            if (r != null) return ReorderAnswer(key: ValueKey('reorder-${x.id}'), name: r.name, reorder: r.reorder, chats: d.chats);
          }
          // An approval request sent on a chat app: its card, the approval
          // as it stands (approval_card.dart).
          if (m.approval case final a? when approvalAt['${a.runId}/${a.stepId}'] == x.id) return ApprovalChatCard(key: ValueKey('approval-${x.id}'), auth: d.chats.auth, m: m, now: d.chats.now(), onDone: d.refresh);
          // Orders to other businesses, as a slip (buy_slip.dart).
          if (m.purchase case final p? when !m.inbound && (p.kind == 'which' ? (p.shops?.isNotEmpty ?? false) : (p.orders?.isNotEmpty ?? false))) {
            return BubbleHold(
              key: ValueKey('buy-${x.id}'),
              label: 'Message from Taskiem',
              onHold: (_) => _sel.hold(_idOf(x)),
              child: BuySlip(auth: d.chats.auth, m: m, now: d.chats.now(), busy: d.busy, later: d.payLater.putIfAbsent(x.id, () => {}), onAnswer: (r) => d.answerSlip(x.id, r), onDone: d.refresh),
            );
          }
          if (m.kind == 'diary') {
            final ids = folds.at[x.id] ?? [x.id];
            return DiaryFold(
              key: ValueKey('diary-${x.id}'),
              order: folds.orders.contains(x.id),
              entries: [
                for (final id in ids)
                  if (byId[id] case final e?)
                    DiaryEntry(words: e.m.text, at: e.m.createdAt, step: e.m.orderStep, line: ({Widget? more}) => diaryLine(e.m, more: more)),
              ],
            );
          }
          if (m.kind == 'pay_ready') {
            return PayReadyCard(auth: d.chats.auth, text: m.text, payment: m.payment, status: m.paymentStatus, kind: m.paymentKind, onDone: d.pull);
          }
          // A customer's payment and its receipt (invoices-and-money-log.md
          // §6.7): "Received ₦1,400 from Vedhub · RCT-2026-0042", a line
          // that opens the receipt.
          if (m.kind == 'customer_receipt') {
            final words = m.text;
            final opens = receiptLineOf(words) != null;
            return DiaryLine(
              key: ValueKey('receipt-${x.id}'),
              words: words,
              when: clock(m.createdAt),
              time: clock(m.createdAt),
              semantics: opens ? true : null,
              onTap: opens ? () => unawaited(openReceiptByNumber(context, d.chats.auth, words)) : null,
            );
          }
          if (m.kind == 'receipt' || m.kind == 'paid_you') return PayChatCard(auth: d.chats.auth, kind: m.kind, text: m.text, payment: m.payment, status: m.paymentStatus);
          // startsRun: a run is one side's.
          final first = prev == null || prev.m.inbound != m.inbound;
          return Padding(
            key: x.run != null && !x.echo ? _runKeys.putIfAbsent(x.run!.id, GlobalKey.new) : null,
            padding: EdgeInsets.only(top: first ? 6 : 0),
            child: _TaskiemBubble(
              x: x,
              first: first,
              read: answered.contains(x.id),
              choice: pressed[x.id],
              pressable: x.id == pressable && !d.busy,
              onPress: (b) => d.say(reply: b.id, text: b.title),
              onLink: (u) => openTaskiemLink(context, d.chats.auth, u, onDone: d.pull, live: d.chats.live),
              known: known,
              auth: d.chats.auth,
              now: d.chats.now(),
              onCustomer: widget.onOpenCustomer,
              onHold: () => _sel.hold(_idOf(x)),
            ),
          );
        },
      ),
    ));
  }
}

/// A message of the app's sign-up conversation (lib/screens/app_sign_up.dart)
/// in Taskiem's own bubble: the same name, words, time, ticks and buttons as
/// its conversation once the business is made.
class TaskiemSignupBubble extends StatelessWidget {
  const TaskiemSignupBubble({
    super.key,
    required this.id,
    required this.text,
    required this.mine,
    required this.first,
    required this.at,
    this.buttons = const [],
    this.pressable = false,
    this.onPress,
  });
  final String id;
  final String text;
  final bool mine;
  final bool first;
  final DateTime at;
  final List<({String id, String title})> buttons;
  final bool pressable;
  final void Function(String id, String title)? onPress;

  @override
  Widget build(BuildContext context) => _TaskiemBubble(
    x: TaskiemLine(TaskiemMessage(
      id: id,
      inbound: mine,
      channel: 'web',
      kind: 'text',
      text: text,
      createdAt: at,
      buttons: [for (final b in buttons) TaskiemMessageButtonsItem(id: b.id, title: b.title)],
    )),
    first: first,
    read: true,
    choice: null,
    pressable: pressable,
    onPress: (b) => onPress?.call(b.id ?? '', b.title),
    // The terms, and any page it names, open in the browser tab.
    onLink: (u) => openInBrowser(u),
    anyLink: true,
  );
}

/// A message of Taskiem's conversation in its bubble: Taskiem's name on the
/// first of its run, its words (*bold* marked, a long answer folded), the
/// channel it came by, the time, the person's ticks, and reply buttons.
class _TaskiemBubble extends StatefulWidget {
  const _TaskiemBubble({
    required this.x,
    required this.first,
    required this.read,
    required this.choice,
    required this.pressable,
    required this.onPress,
    this.onLink,
    this.anyLink = false,
    this.known = const [],
    this.auth,
    this.now,
    this.onCustomer,
    this.onHold,
  });

  /// Held: selected (the screen's selection, menu.dart).
  final VoidCallback? onHold;

  /// Every web address in its words opens (signing up: the terms), not
  /// only a connect link or a canvas.
  final bool anyLink;

  /// What its words may name with "#" (refs.ts knownRefs).
  final List<KnownRef> known;
  final Auth? auth;
  final DateTime? now;

  /// A customer named: their conversation.
  final ValueChanged<String>? onCustomer;

  /// A connect link or a workflow's canvas in its words, pressed.
  final ValueChanged<Uri>? onLink;
  final TaskiemLine x;
  final bool first;
  final bool read;
  final String? choice;
  final bool pressable;
  final void Function(TaskiemMessageButtonsItem b) onPress;

  @override
  State<_TaskiemBubble> createState() => _TaskiemBubbleState();
}

class _TaskiemBubbleState extends State<_TaskiemBubble> {
  int _taps = 0;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final m = widget.x.m;
    final mine = m.inbound;
    final buttons = m.buttons ?? const <TaskiemMessageButtonsItem>[];
    // A voice note of the person's, with its bars and length; a reply to
    // one, with what was heard (voice_note_card.dart).
    final note = voiceNoteState(m, local: widget.x.local);
    final heard = heardOf(m);
    // The time sits in the corner of the last line when there are no
    // buttons and it came from here (under a note's bars, or the beta line).
    final inline = m.channel == 'web' && note == VoiceNoteState.words && (heard?.note?.trim() ?? '').isEmpty;
    final meta = mine ? t.chatOutMeta : t.muted;
    final fold = reveal(m.text, _taps);
    final stamp = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (m.channel != 'web') ...[
          Semantics(
            label: 'Sent on ${_channels[m.channel] ?? m.channel}',
            excludeSemantics: true,
            child: Text(
              'on ${_channels[m.channel] ?? m.channel} ·',
              style: tkText(size: 11, lineHeight: 16 / 11, color: meta),
            ),
          ),
          const SizedBox(width: 4),
        ],
        Text(
          clock(m.createdAt),
          style: tkText(size: 11, lineHeight: 16 / 11, color: meta),
        ),
        if (mine) ...[
          const SizedBox(width: 4),
          widget.x.local
              ? Semantics(
                  label: 'Sending',
                  child: TkIcon('clock', size: 16, stroke: 2, color: meta),
                )
              : Semantics(
                  label: widget.read ? 'Read' : 'Delivered',
                  child: TkIcon('tick-double', size: 16, stroke: 2, color: widget.read ? t.chatTickRead : meta),
                ),
        ],
      ],
    );
    // A connect link or a workflow's canvas (§3.5) is pressed to open it;
    // other addresses stay words, as on the web.
    List<InlineSpan> linked(String text, TextStyle? style, TapGestureRecognizer Function(String, VoidCallback) tap) {
      final links = widget.onLink == null
          ? const <({int start, int end, Uri uri})>[]
          : linksIn(text).where((l) => widget.anyLink || opensFromTaskiem(l.uri)).toList();
      if (links.isEmpty) return [TextSpan(text: text, style: style)];
      final out = <InlineSpan>[];
      var at = 0;
      for (final l in links) {
        if (l.start > at) out.add(TextSpan(text: text.substring(at, l.start), style: style));
        out.add(
          TextSpan(
            text: text.substring(l.start, l.end),
            style: (style ?? const TextStyle()).copyWith(color: t.accent, decoration: TextDecoration.underline, decorationColor: t.accent),
            recognizer: tap(l.uri.toString(), () => widget.onLink!(l.uri)),
          ),
        );
        at = l.end;
      }
      if (at < text.length) out.add(TextSpan(text: text.substring(at), style: style));
      return out;
    }

    // TaskiemText: a thing it knows, named with "#", marked; a customer
    // opens their conversation; the rest open in the tools (M5 to M8).
    List<InlineSpan> part(String text, TextStyle? style, TapGestureRecognizer Function(String, VoidCallback) tap) {
      final out = <InlineSpan>[];
      for (final r in refParts(text, widget.known)) {
        final ref = r.ref;
        if (ref == null) {
          out.addAll(linked(r.text, style, tap));
          continue;
        }
        final mention = (style ?? const TextStyle()).copyWith(
          color: t.tintText,
          fontWeight: FontWeight.w600,
          fontVariations: const [FontVariation('wght', 600)],
        );
        // TaskiemChat.tsx: an order opens on its own screen, by its reference.
        // An invoice, a bill or a purchase on its own screen (the web's tool
        // sheet's row leads there too).
        final a = widget.auth;
        final open = ref.kind == 'customer'
            ? widget.onCustomer
            : a == null
            ? null
            : switch (ref.kind) {
                'order' => (String _) => openStorefrontOrder(context, a, ref.name),
                'invoice' => (String id) => openInvoice(context, a, id),
                'bill' => (String id) => openBill(context, a, id),
                'purchase' => (String id) => openPurchase(context, a, id),
                _ => null,
              };
        // Anything else opens in its tool, which comes with the tools.
        out.add(
          TextSpan(text: r.text, style: mention, recognizer: tap('ref:${ref.kind}:${ref.id}', () => open == null ? showComingSoon(context) : open(ref.id))),
        );
      }
      return out;
    }

    final words = TapsOwner(
      builder: (context, tap) => Text.rich(
        TextSpan(
          children: [
            for (final p in boldParts(fold.shown))
              ...part(p.text, p.bold ? const TextStyle(fontWeight: FontWeight.w700, fontVariations: [FontVariation('wght', 700)]) : null, tap),
            if (fold.folded) ...[
              const TextSpan(text: '… '),
              TextSpan(
                text: 'Read more',
                style: TextStyle(color: t.accent, fontWeight: FontWeight.w600, fontVariations: const [FontVariation('wght', 600)]),
                recognizer: null,
              ),
            ],
            // TaskiemText's `.stamp-gap` is never the wider `.mine` one: 52 px
            // either side, even beside the person's own ticks.
            if (inline) const WidgetSpan(alignment: PlaceholderAlignment.bottom, child: SizedBox(width: 52, height: 1)),
          ],
        ),
        style: tkText(size: 15, lineHeight: 1.38, color: t.text),
      ),
    );
    // TaskiemChat.tsx: a message's menu holds Copy (not one still going);
    // a voice note's, Delete the recording while it is kept.
    final copyable = !widget.x.local && m.text.isNotEmpty && widget.onHold != null && note != VoiceNoteState.gone;
    final said = [
      // As drawn: no name over Taskiem's words; this is its own
      // conversation (a screen reader hears "Message from Taskiem").
      if (heard != null) HeardQuote(heard: heard),
      if (note != VoiceNoteState.words)
        TaskiemVoiceNote(auth: widget.auth, id: m.id, voice: m.voice!)
      else if (fold.folded)
        Semantics(
          button: true,
          label: 'Read more',
          child: GestureDetector(onTap: () => setState(() => _taps++), child: words),
        )
      else
        words,
      if (heard != null) HeardNote(heard: heard),
    ];
    // The documents it names, as slips clipped under it, read now.
    final refs = widget.auth == null ? const <KnownRef>[] : cardRefs(m.text, widget.known);
    final bubble = buttons.isEmpty
        ? BubbleFrame(mine: mine, first: widget.first, stamp: stamp, inline: inline, children: said)
        // A question with choices: a slip, each choice a strip of it.
        : _ReplySlip(words: said, stamp: stamp, inline: inline, buttons: buttons, choice: widget.choice, pressable: widget.pressable, onPress: widget.onPress);
    return BubbleHold(
      label: note != VoiceNoteState.words ? 'Your voice note' : (mine ? 'Your message' : 'Message from Taskiem'),
      onHold: copyable ? (_) => widget.onHold!() : null,
      child: refs.isEmpty
          ? bubble
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              mainAxisSize: MainAxisSize.min,
              children: [
                bubble,
                RefSlips(
                  auth: widget.auth!,
                  now: widget.now ?? DateTime.now(),
                  refs: refs,
                  mine: mine,
                  load: (r) => widget.auth!.api.chatCard(kind: r.kind, id: r.id),
                  onMessage: widget.onCustomer,
                ),
              ],
            ),
    );
  }
}

/// Taskiem's question with its choices, as a slip (kit/slip.dart): its
/// words, then each choice a strip to tear off, or a yes and a no in words
/// at its foot; pressable on its newest answer, else the one chosen ticked
/// and the rest faint.
class _ReplySlip extends StatelessWidget {
  const _ReplySlip({required this.words, required this.stamp, required this.inline, required this.buttons, required this.choice, required this.pressable, required this.onPress});
  final List<Widget> words;
  final Widget stamp;
  final bool inline;
  final List<TaskiemMessageButtonsItem> buttons;
  final String? choice;
  final bool pressable;
  final void Function(TaskiemMessageButtonsItem b) onPress;

  /// The one that says no: by what it sends back (in any language), else by
  /// its English words.
  static bool _no(TaskiemMessageButtonsItem b) =>
      RegExp(r'(^|[:.])(no|cancel|cant)([:.]|$)').hasMatch(b.id ?? '') || RegExp("^(no|cancel|reject|can['’]t|not now)\\b", caseSensitive: false).hasMatch(b.title);

  /// "BILL-0021 · ₦340,000": the amount apart, at the strip's end.
  static (String, String) _amount(String title) {
    final m = RegExp(r'^(.+?) · (₦[\d,]+(?:\.\d+)?)$').firstMatch(title);
    return m == null ? (title, '') : (m[1]!, m[2]!);
  }

  @override
  Widget build(BuildContext context) {
    final top = Stack(
      children: [
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [...words, if (!inline) Padding(padding: const EdgeInsets.only(top: 1), child: Align(alignment: Alignment.centerRight, child: stamp))],
        ),
        if (inline) Positioned(right: 0, bottom: 0, child: stamp),
      ],
    );
    final no = buttons.where(_no).firstOrNull;
    final two = buttons.length == 2 && buttons.where(_no).length == 1 && buttons.every((b) => b.title.length <= 24);
    final Widget slip;
    if (two) {
      final yes = buttons.firstWhere((b) => !identical(b, no));
      slip = TkSlip(
        under: TkSlipYesNo(
          yes: yes.title,
          no: no!.title,
          chosen: choice == yes.title ? true : (choice == no.title ? false : null),
          onAnswer: pressable && yes.id != null && no.id != null ? (y) => onPress(y ? yes : no) : null,
        ),
        child: top,
      );
    } else {
      slip = TkSlip(
        stripsLabel: 'Replies',
        strips: [
          for (final b in buttons)
            () {
              final (label, end) = _amount(b.title);
              return TkSlipChoice(label: label, end: end, semantics: b.title, chosen: choice == b.title, onTap: pressable && b.id != null ? () => onPress(b) : null);
            }(),
        ],
        child: top,
      );
    }
    return TkSlipFrame(
      width: 312,
      // What a held message is lifted by (thread.dart heldBubble).
      child: DecoratedBox(decoration: const BoxDecoration(), child: slip),
    );
  }
}

/// A sales chart's numbers (ChatStaff.tsx SalesChart).
class ChartData {
  ChartData({required this.title, required this.totalKobo, required this.changePct, required this.than, required this.bars, required this.highlight});
  final String title;
  final int totalKobo;
  final num? changePct;
  final String than;
  final List<({String day, String label, int kobo})> bars;
  final int highlight;

  /// TaskiemChat.tsx parseChart: undefined when it cannot be read.
  static ChartData? parse(String text) {
    try {
      final j = jsonDecode(text) as Map<String, dynamic>;
      final bars = (j['bars'] as List).cast<Map<String, dynamic>>();
      return ChartData(
        title: j['title'] as String? ?? '',
        totalKobo: (j['total_kobo'] as num?)?.toInt() ?? 0,
        changePct: j['change_pct'] as num?,
        than: j['than'] as String? ?? '',
        bars: [for (final b in bars) (day: b['day'] as String? ?? '', label: b['label'] as String? ?? '', kobo: (b['kobo'] as num?)?.toInt() ?? 0)],
        highlight: (j['highlight'] as num?)?.toInt() ?? -1,
      );
    } on Object {
      return null;
    }
  }
}

/// ChatStaff.tsx ChartCard (`.tk-chart`): the title, the total, the change,
/// and a bar a day.
class ChartCard extends StatelessWidget {
  const ChartCard({super.key, required this.chart});
  final ChartData chart;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final heights = barHeights([for (final b in chart.bars) b.kobo]);
    final change = changeWords(chart.changePct, chart.than);
    final step = chart.bars.length > 10 ? 5 : 1;
    final down = (chart.changePct ?? 0) < 0;
    return Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: '${chart.title}: ${naira(chart.totalKobo)}',
        child: Container(
          constraints: const BoxConstraints(maxWidth: 420),
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(
            color: t.panel,
            borderRadius: BorderRadius.circular(22),
            border: dark ? Border.all(color: t.border) : null,
            boxShadow: dark
                ? null
                : [BoxShadow(color: cssMix(t.brand, const Color(0x00000000), 0.45), offset: const Offset(0, 10), blurRadius: 30, spreadRadius: -18)],
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(chart.title, style: tkText(size: 13, weight: 600, color: t.muted)),
              const SizedBox(height: 4),
              Text(naira(chart.totalKobo), style: tkText(size: 28, weight: 800, letterSpacing: -0.56, color: t.text)),
              if (change != null) ...[const SizedBox(height: 4), Text(change, style: tkText(size: 14, weight: 700, color: down ? t.danger : t.ok))],
              const SizedBox(height: 14),
              Semantics(
                label: [for (final b in chart.bars) '${b.label} ${naira(b.kobo)}'].join(', '),
                excludeSemantics: true,
                child: SizedBox(
                  height: 120,
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (var i = 0; i < chart.bars.length; i++) ...[
                        if (i > 0) const SizedBox(width: 4),
                        Expanded(
                          child: Column(
                            mainAxisAlignment: MainAxisAlignment.end,
                            children: [
                              // The day's part of the largest: 102 px, the
                              // label's 14 and the 4 px gap kept below it.
                              Container(
                                width: 28,
                                height: (heights[i] * 100).round() / 100 * 102,
                                decoration: BoxDecoration(
                                  color: i == chart.highlight || chart.highlight < 0
                                      // The accent: lime in the dark, not white.
                                      ? (dark ? TkLook.of(context).lime : t.brand)
                                      : cssMix(dark ? TkLook.of(context).lime : t.brand, const Color(0x00000000), 0.25),
                                  borderRadius: const BorderRadius.vertical(top: Radius.circular(6), bottom: Radius.circular(3)),
                                ),
                              ),
                              const SizedBox(height: 4),
                              SizedBox(
                                height: 14,
                                child: Text(
                                  i % step == 0 || i == chart.bars.length - 1 ? chart.bars[i].label : '',
                                  maxLines: 1,
                                  style: tkText(size: 11, color: t.muted),
                                ),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// A CSS negative margin: [child] drawn [side] px wider on each side than
/// its place and [bottom] px into what is under it, [top] px below what is
/// above it. Laid out as its place's width less nothing: the bubble around
/// it keeps its size.
class Bleed extends SingleChildRenderObjectWidget {
  const Bleed({super.key, required super.child, this.top = 0, this.side = 0, this.bottom = 0});
  final double top;
  final double side;
  final double bottom;

  @override
  RenderObject createRenderObject(BuildContext context) => RenderBleed(top, side, bottom);

  @override
  void updateRenderObject(BuildContext context, RenderBleed renderObject) => renderObject
    ..top = top
    ..side = side
    ..bottom = bottom;
}

class RenderBleed extends RenderProxyBox {
  RenderBleed(this.top, this.side, this.bottom);
  double top;
  double side;
  double bottom;

  @override
  double computeMinIntrinsicWidth(double height) => (child?.getMinIntrinsicWidth(height) ?? 0) - 2 * side;

  @override
  double computeMaxIntrinsicWidth(double height) => (child?.getMaxIntrinsicWidth(height) ?? 0) - 2 * side;

  @override
  double computeMinIntrinsicHeight(double width) => top + (child?.getMinIntrinsicHeight(width + 2 * side) ?? 0) - bottom;

  @override
  double computeMaxIntrinsicHeight(double width) => top + (child?.getMaxIntrinsicHeight(width + 2 * side) ?? 0) - bottom;

  @override
  void performLayout() {
    final c = child!;
    final w = constraints.maxWidth + 2 * side;
    c.layout(BoxConstraints(minWidth: w, maxWidth: w), parentUsesSize: true);
    size = constraints.constrain(Size(constraints.maxWidth, top + c.size.height - bottom));
  }

  @override
  void paint(PaintingContext context, Offset offset) => context.paintChild(child!, offset + Offset(-side, top));

  @override
  bool hitTestChildren(BoxHitTestResult result, {required Offset position}) => result.addWithPaintOffset(
    offset: Offset(-side, top),
    position: position,
    hitTest: (r, p) => child!.hitTest(r, position: p),
  );

  @override
  void applyPaintTransform(RenderBox child, Matrix4 transform) => transform.translateByDouble(-side, top, 0, 1);
}

/// A menu row's page (chat_actions.go `Page`), where the app has it as a
/// screen; null where it has none.
Widget? appPageOf(Auth auth, String path, {String backLabel = 'Back', ChatLive? live}) => switch (path) {
  '/bills' => BillsPage(auth: auth),
  '/invoices' => InvoicesPage(auth: auth),
  '/money' => MoneyPage(auth: auth, backLabel: backLabel),
  '/schools' || '/schools/payments' => StudentsPage(auth: auth),
  '/schools/debtors' => DebtorsPage(auth: auth),
  '/schools/clearance' => ClearancePage(auth: auth),
  '/payments' => SentPaymentsPage(auth: auth, backLabel: backLabel),
  '/pages' => PagesPage(auth: auth, backLabel: backLabel),
  '/settings/saved' => SavedAccountsPage(auth: auth, mine: false),
  '/apps' => AppsPage(auth: auth, backLabel: backLabel),
  '/apps/repeated-payments' => AgreementsPage(auth: auth),
  '/tasks' => TasksPage(auth: auth, backLabel: backLabel),
  '/staff' => StaffPage(auth: auth),
  '/tables' => TablesPage(auth: auth),
  '/money/owed' => WhoOwesPage(auth: auth),
  '/money/transactions' => MoneyTransactionsPage(auth: auth, backLabel: backLabel),
  '/ratings' => RatingsPage(auth: auth, backLabel: backLabel),
  '/storefront/stock' => StockPage(auth: auth, backLabel: backLabel),
  '/storefront/suppliers' => SuppliersPage(auth: auth),
  '/storefront/price-lists' => PriceListsPage(auth: auth),
  '/storefront/orders' => StorefrontOrdersPage(auth: auth),
  '/storefront/bookings' => BookingsPage(auth: auth),
  '/storefront/riders' => RidersPage(auth: auth),
  '/storefront/deliveries' => DeliveriesPage(auth: auth),
  '/settings/voice' => VoiceSettingsPage(auth: auth),
  // One app of the business's, or one of its repeated payments.
  _ when path.startsWith('/apps/repeated-payments/') => AgreementPage(auth: auth, id: path.substring(24), name: ''),
  _ when path.startsWith('/apps/') => AppPage(auth: auth, handle: path.substring(6), name: '', colour: ''),
  // Payroll's pages (Payroll, Team, Account changes, a run, My pay…).
  _ => payrollPageOf(auth, path, backLabel: backLabel, live: live),
};

/// A menu row's page opened over [context] (Today, search, the Taskiem
/// chat), never its web link said in words; false where the app has none.
bool openAppPage(BuildContext context, Auth auth, String path, {String backLabel = 'Back', ChatLive? live}) {
  final page = appPageOf(auth, path, backLabel: backLabel, live: live);
  if (page == null) return false;
  unawaited(Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page)));
  return true;
}
