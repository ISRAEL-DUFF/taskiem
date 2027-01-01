// Menus in the Taskiem chat (docs/spec/chat-menus.md §6; the web's
// pages/ChatMenu.tsx): a message of kind "menu" drawn as a card from the
// person's own catalogue (GET /v1/chat/actions). A topic's menu shows its
// first five actions as rows, the rest behind "All N" in a sheet; the
// topics are tiles. A row shows its answer or asks step by step (sent back
// as "act:<id>"), or opens its tool or its page here. Once a row is
// pressed, its ✕ closes it, the person says something else, or a newer menu
// comes, the card folds to one line saying what happened (21 November
// 2026: no "Show again", the menu has done its work).

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError, Offline;
import '../app/auth.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/kit.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/mobile.dart';
import '../kit/open.dart' show TkInWords, TkOpen;
import '../kit/sheet.dart';
import '../kit/slip.dart';
import 'approve.dart' show TkTextBox;
import 'bills.dart' show buyBills;
import 'groups.dart' show pickOneOf;
import 'pay_sheet.dart' show openPay, PaySheet;
import 'products_page.dart' show openActionInApp;
import '../kit/icon.dart';
import '../kit/motion.dart' show TkIn;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'owing.dart' show CustomerPickField, shownValue;
import '../kit/look.dart' show TkFace;
import '../kit/open_money.dart' show showTkOpenSheet, tkOnLine;
import '../kit/open_school.dart' show TkPageFigure;
import 'words.dart' show initialsOf;

/// At most this many of a topic's rows show in the chat (§6.1).
const menuRows = 5;

/// A menu message: a topic's (null for the topics), what Taskiem
/// understood, the row it picked with what it took from the message, and
/// that row's command as a tip.
class MenuMessage {
  const MenuMessage({this.topic, this.line, this.pick, this.values = const {}, this.tip, this.head, this.done, this.chose});
  final String? topic;
  final String? line;
  final String? pick;
  final Map<String, String> values;
  final String? tip;

  /// The heading in the chat's language, when it is not English.
  final String? head;

  /// How it ended, as the server kept it: chose, closed or passed.
  final String? done;

  /// The action chosen, when it ended so.
  final String? chose;

  static MenuMessage? parse(String text) {
    try {
      final j = jsonDecode(text);
      if (j is! Map<String, dynamic>) return null;
      return MenuMessage(
        topic: j['topic'] as String?,
        line: j['line'] as String?,
        pick: j['pick'] as String?,
        values: {for (final e in ((j['values'] as Map?) ?? const {}).entries) '${e.key}': '${e.value}'},
        tip: j['tip'] as String?,
        head: j['head'] as String?,
        done: j['done'] as String?,
        chose: j['chose'] as String?,
      );
    } on FormatException {
      return null;
    }
  }
}

// The catalogue's icons, as the app draws them.
const _icons = {
  'sell': 'b-cart', 'stock': 'b-box', 'products': 'b-bag', 'services': 'b-clock', 'prices': 'b-fees', 'orders': 'b-receipt',
  'tables': 'b-table', 'purchases': 'b-truck', 'bills': 'b-receipt', 'invoices': 'b-receipt', 'money': 'b-money', 'rider': 'b-bike',
  'storefront': 'b-store', 'bookings': 'b-calendar', 'customers': 'b-hand', 'tasks': 'b-check', 'approvals': 'b-check-ring',
  'workflows': 'b-flow', 'saved': 'b-pin', 'smarto': 'b-group', 'school': 'b-school', 'you': 'b-person', 'handover': 'b-cash', 'airtime': 'b-bolt',
};
// In the Tools tray, each choice's own icon: a topic's rows there have no
// second line to tell them apart by.
const _actionIcons = {
  'sales.sell': 'b-cash', 'sales.today': 'b-bars', 'sales.week': 'b-gauge', 'sales.handover': 'b-swap',
  'stock.low': 'b-alert', 'stock.add': 'b-inbox', 'stock.new': 'b-plus', 'stock.adjust': 'b-note', 'stock.one': 'b-search', 'stock.count': 'b-hash',
  'products.add': 'b-plus', 'products.price': 'b-tag', 'products.hide': 'b-eye', 'products.service': 'b-calendar', 'products.prices': 'b-list',
  'page.see': 'b-store', 'page.hours': 'b-clock', 'page.shut': 'b-lock', 'page.fronts': 'b-globe',
  'orders.open': 'b-bag', 'orders.one': 'b-search', 'orders.move': 'b-check-ring', 'orders.paid': 'b-cash', 'orders.refund': 'b-refund',
  'riders.list': 'b-people', 'riders.add': 'b-plus', 'riders.give': 'b-bag', 'riders.today': 'b-bike', 'riders.back': 'b-refund', 'riders.auto': 'b-flow',
  'bookings.today': 'b-calendar', 'bookings.move': 'b-swap', 'bookings.cancel': 'b-x-ring', 'bookings.off': 'b-moon',
  'buying.list': 'b-truck', 'buying.order': 'b-cart', 'buying.got': 'b-inbox', 'buying.pay': 'b-cash', 'buying.add': 'b-plus', 'buying.deliver': 'b-pin', 'buying.bills': 'b-receipt',
  'money.spent': 'b-money-out', 'money.invoice': 'b-send', 'money.cash': 'b-cash', 'money.week': 'b-wallet', 'money.invoices': 'b-file',
  'pay.person': 'b-person', 'pay.account': 'b-bank', 'pay.list': 'b-list', 'pay.payroll': 'b-group', 'pay.payees': 'b-bookmark',
  'owe.list': 'b-hand', 'owe.add': 'b-plus', 'owe.paid': 'b-check-ring', 'owe.send': 'b-send',
  'staff.mine': 'b-check-ring', 'staff.give': 'b-plus', 'staff.approvals': 'b-shield',
  'lists.all': 'b-table', 'lists.find': 'b-search', 'lists.add': 'b-plus', 'lists.new': 'b-note',
  'auto.status': 'b-clock', 'auto.build': 'b-plus', 'auto.run': 'b-play',
  'saved.all': 'b-bookmark', 'saved.add': 'b-plus', 'saved.ask': 'b-chat', 'saved.remind': 'b-bell', 'saved.reminders': 'b-list', 'saved.share': 'b-share', 'saved.import': 'b-upload',
  'school.students': 'b-school', 'school.debtors': 'b-hand', 'school.balance': 'b-wallet', 'school.today': 'b-bars', 'school.remind': 'b-bell', 'school.pay': 'b-fees', 'school.clear': 'b-gate',
  'account.switch': 'b-swap', 'account.lang': 'b-globe', 'account.signin': 'b-key', 'account.plan': 'b-star', 'account.person': 'b-chat',
};

/// On the chat's own menu, as drawn: a parcel sent, a round.
const _paperIcons = {'riders.give': 'b-send', 'riders.today': 'b-route'};

String menuIcon(String name) => _icons[name] ?? 'b-more';

/// The person's catalogue as last read; null until then.
List<ChatTopic>? catalogueRead(Auth auth) => _read[auth.thisSession];

/// A topic's colour, from the look.
Color topicColor(TkLook look, String color) => switch (color) {
  'lime' => look.lime,
  'teal' => look.teal,
  'orange' => look.orange,
  'violet' => look.violet,
  'blue' => look.blue,
  'red' => look.red,
  _ => look.teal,
};

final _catalogues = Expando<({DateTime at, Future<List<ChatTopic>> topics})>();
final _read = Expando<List<ChatTopic>>();

/// How long a read catalogue serves new menus: a part of the business
/// turned off, a role changed or the most used reordered shows within it.
const _fresh = Duration(minutes: 1);

/// The person's catalogue, read again once a minute old.
Future<List<ChatTopic>> catalogueOf(Auth auth) {
  final session = auth.thisSession;
  final had = _catalogues[session];
  if (had != null && DateTime.now().difference(had.at) < _fresh) return had.topics;
  final f = auth.api.chatActions().then((r) => _read[session] = r.topics);
  _catalogues[session] = (at: DateTime.now(), topics: f);
  f.catchError((Object _) {
    _catalogues[session] = null;
    return <ChatTopic>[];
  });
  return f;
}

/// Airtime, data and bills in a topic that pays people, after its pay
/// forms: the app's own row (the founder, 8 December 2026), opening the
/// bills page as the Pay page's row did before it moved to the Wallet.
const billsActionId = 'app.bills';
final _billsAction = ChatAction(
  id: billsActionId,
  title: 'Airtime, data and bills',
  line: 'Airtime, data, electricity and TV',
  icon: 'airtime',
  does: 'shows',
  opens: 'page',
);

/// A topic's actions with the bills row after its pay forms (where it has
/// any; a person who may pay).
List<ChatAction> withBills(ChatTopic t) {
  final last = t.actions.lastIndexWhere((a) => a.confirm == 'passkey' && (a.fields ?? const []).isNotEmpty);
  if (last < 0 || t.actions.any((a) => a.id == billsActionId)) return t.actions;
  return [...t.actions.take(last + 1), _billsAction, ...t.actions.skip(last + 1)];
}

/// A topic's actions, the picked one first.
List<ChatAction> orderedActions(ChatTopic t, String? pick) {
  final actions = withBills(t);
  final i = actions.indexWhere((a) => a.id == pick);
  if (i <= 0) return actions;
  return [actions[i], ...actions.take(i), ...actions.skip(i + 1)];
}

class MenuCard extends StatefulWidget {
  const MenuCard({
    super.key,
    required this.auth,
    this.id,
    required this.menu,
    required this.open,
    required this.onAct,
    required this.onTool,
    required this.onPage,
    required this.onForm,
    this.busy = false,
    this.tiles,
    this.onTopic,
    this.shortcuts = false,
    this.sheet = false,
    this.onTopics,
    this.tray = false,
    this.onDone,
  });

  /// A topic's rows in the Tools tray (tools_tray.dart): its icon and what
  /// it does, no card. [onDone]: one was chosen.
  final bool tray;
  final VoidCallback? onDone;

  /// Today's shortcuts (calm, docs/spec/mobile-app-look.md): five across,
  /// no card, each a grey square with the icon in the accent and its word
  /// under it, the last "More" for the rest.
  final bool shortcuts;

  /// At most this many topics' tiles, then "All topics" for the rest
  /// (Today's panel, menus-everywhere.md §5); every one when null.
  final int? tiles;

  /// A tile pressed: true when the screen shows the topic itself (in a
  /// sheet, from Today); else the card turns into it.
  final bool Function(String topic)? onTopic;

  /// A topic's rows on a sheet of their own (Today's): all of them, on the
  /// sheet itself. [onTopics]: All topics pressed there.
  final bool sheet;
  final VoidCallback? onTopics;
  final Auth auth;

  /// The menu message's id, to close it; null for the menu in the tools
  /// panel (menus-everywhere.md §4), which is no message and has no ✕.
  final String? id;
  final MenuMessage menu;

  /// The newest menu, nothing said since: open; any other is folded.
  final bool open;
  final bool busy;

  /// A row sent back to Taskiem, as a button's press.
  final void Function(ChatAction a) onAct;

  /// A form's tool opened here; false when the app has no such tool.
  final bool Function(String tool, bool add) onTool;

  /// A page opened here; false when the app has no such screen.
  final bool Function(String path) onPage;

  /// An action's form sent to Taskiem (M4): the reply and its words.
  final void Function(String reply, String text) onForm;

  @override
  State<MenuCard> createState() => _MenuCardState();
}

class _MenuCardState extends State<MenuCard> with AutomaticKeepAliveClientMixin {
  /// The chat's own menu (a message): every action of its topic shown, not
  /// the first five.
  bool _every = false;

  /// The chat's own menu: the action whose questions are asked here, in the
  /// menu's place.
  ChatAction? _asking;

  /// Turned to another page by a press here: its rows come in; one the
  /// chat opens with is simply there.
  bool _turned = false;

  /// The page turned to, and what is typed in a form here, are kept while
  /// the reader is elsewhere in the conversation.
  @override
  bool get wantKeepAlive => widget.id != null && _shown && (_turned || _every);

  /// The rest of the topic's rows, or the first five again.
  void _all(bool every) {
    setState(() => _every = every);
    updateKeepAlive();
  }

  /// The menu turned to another page.
  void _turn(VoidCallback to) {
    setState(() {
      _turned = true;
      to();
    });
    updateKeepAlive();
  }

  // Drawn whole at once when the catalogue was read before (it is read as
  // the conversation opens), so the chat does not jump as it comes.
  late List<ChatTopic>? _topics = _read[widget.auth.thisSession];
  String? _topic;

  /// How it ended here (chose, closed, passed) and the row chosen.
  late String? _ended = widget.menu.done;
  String? _chosen;
  late bool _shown = widget.open && widget.menu.done == null;

  /// "All topics" pressed under a limit of tiles.
  bool _allTiles = false;

  @override
  void initState() {
    super.initState();
    _topic = widget.menu.topic;
    if (_topics != null) return;
    _load();
  }

  bool _failed = false;

  void _load() {
    unawaited(catalogueOf(widget.auth).then((t) {
      if (mounted) setState(() => _topics = t);
    }, onError: (Object _) {
      if (mounted) setState(() => _failed = true);
    }));
  }

  @override
  void didUpdateWidget(MenuCard old) {
    super.didUpdateWidget(old);
    if (old.open && !widget.open) {
      _shown = false;
      _asking = null;
      _ended ??= 'passed';
      updateKeepAlive();
    }
  }

  void _fold(ChatAction a, {bool tell = false}) {
    if (widget.tray) return widget.onDone?.call();
    setState(() {
      _ended = 'chose';
      _chosen = a.title;
      _shown = false;
      _asking = null;
    });
    updateKeepAlive();
    // Nothing goes to Taskiem for a tool, a page or a payment: the server is told, so
    // the menu stays folded to what was chosen.
    final id = widget.id;
    if (tell && id != null) unawaited(widget.auth.api.closeChatMenu(id: id, body: CloseChatMenuRequest(chose: a.id)).then((_) {}, onError: (Object _) {}));
  }

  void _close() {
    setState(() {
      _ended = 'closed';
      _shown = false;
      _asking = null;
    });
    updateKeepAlive();
    final id = widget.id;
    if (id != null) unawaited(widget.auth.api.closeChatMenu(id: id, body: const CloseChatMenuRequest()).then((_) {}, onError: (Object _) {}));
  }

  Future<void> _press(ChatAction a) async {
    final fields = a.fields ?? const [];
    // Airtime, data and bills: its own page, nothing sent to Taskiem.
    if (a.id == billsActionId) {
      final bought = await buyBills(context, widget.auth, from: 'chat');
      if (bought != null && mounted) _fold(a, tell: true);
      return;
    }
    final picked = a.id == widget.menu.pick && _topic == widget.menu.topic;
    // The row Taskiem picked with values it took from the message: the form
    // with them in it, even for an action with a tool of its own, whose
    // form would start empty.
    final carry = picked && widget.menu.values.isNotEmpty && fields.isNotEmpty;
    // A payment (confirm: passkey): the Pay sheet prepares it and pays it
    // with a passkey; nothing is sent to Taskiem as words.
    if (a.confirm == 'passkey' && fields.isNotEmpty) {
      final paid = await openPay<Payment>(context, (_) => PaySheet(auth: widget.auth, action: a, initial: picked ? widget.menu.values : const {}),
      );
      if (paid != null && mounted) _fold(a, tell: true);
      return;
    }
    if (!carry && a.opens == 'form' && a.tool != null && widget.onTool(a.tool!, a.add == true)) return _fold(a, tell: true);
    if (a.opens == 'page' && a.page != null && widget.onPage(a.page!)) return _fold(a, tell: true);
    // What the app has a screen of its own for (Products, Change a price,
    // Hide or show, Price lists, Record a sale, the handover), where the
    // menu has no tool for it: that screen, never a form of questions or a
    // link in words. Values taken from the words go with it.
    if (openActionInApp(context, widget.auth, a, values: picked ? widget.menu.values : const {}, inChat: widget.id != null)) return _fold(a, tell: true);
    // An action that takes values: its form here (M4), filled with what
    // Taskiem took from the message.
    if (fields.isNotEmpty) {
      // In the chat, in the menu's own place.
      if (widget.id != null) return _turn(() => _asking = a);
      final values = await showTkOpenSheet<Map<String, String>>(
        context,
        (_) => ActionFormSheet(auth: widget.auth, action: a, initial: picked ? widget.menu.values : const {}),
      );
      if (values != null && mounted) _send(a, values);
      return;
    }
    _fold(a);
    widget.onAct(a);
  }

  /// A form's answers, sent to Taskiem as the action's command typed.
  void _send(ChatAction a, Map<String, String> values) {
    _fold(a);
    final shown = [for (final f in a.fields ?? const <ChatField>[]) shownValue(f, values[f.key] ?? '')].where((v) => v.isNotEmpty).toList();
    widget.onForm('form:${a.id}:${jsonEncode(values)}', shown.isEmpty ? a.title : '${a.title}: ${shown.join(', ')}');
  }

  /// A topic's rows in a sheet, all of them, and the way to the others.
  Widget _rows(ChatTopic t, List<ChatAction> acts, {required VoidCallback topics}) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      TkPanel(inset: 56, children: [for (final a in acts) _row(t, a)]),
      Center(
        child: TkInWords(label: 'All topics', size: 16, room: const EdgeInsets.symmetric(horizontal: 14, vertical: 14), onTap: topics),
      ),
    ],
  );

  Widget _row(ChatTopic t, ChatAction a) {
    final look = TkLook.of(context);
    final picked = a.id == widget.menu.pick && _topic == widget.menu.topic;
    final name = picked ? widget.menu.values['name'] : null;
    return TkListRow(
      title: name == null ? a.title : '${a.title}: $name',
      sub: a.line,
      subLines: 2,
      titleLines: 2,
      icon: menuIcon(a.icon),
      square: topicColor(look, t.color),
      semanticsLabel: '${a.title}. ${a.line}.',
      onTap: widget.busy && a.opens != 'form' && a.opens != 'page'
          ? null
          : () => unawaited(_press(a)),
    );
  }

  Widget _trayRow(ChatAction a) {
    final t = TkTheme.tokens(context);
    final off = widget.busy && a.opens != 'form' && a.opens != 'page';
    return Semantics(
      button: true,
      enabled: !off,
      label: '${a.title}. ${a.line}.',
      onTap: off ? null : () => unawaited(_press(a)),
      excludeSemantics: true,
      child: TkPress(
        onTap: off ? null : () => unawaited(_press(a)),
        child: Container(
          constraints: const BoxConstraints(minHeight: 48),
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 6),
          child: Row(
            children: [
              TkIcon(_actionIcons[a.id] ?? menuIcon(a.icon), size: 23, stroke: 1.75, tint: true, color: TkTrayLook.of(context).ask),
              const SizedBox(width: 14),
              Expanded(child: Text(a.title, style: tkText(size: 16, lineHeight: 1.25, color: t.text))),
              const SizedBox(width: 8),
              TkIcon('chevron', size: 18, color: t.muted),
            ],
          ),
        ),
      ),
    );
  }

  /// The chat's own menu, on paper (docs/spec/mobile-app-look.md, "Paper
  /// slips"): a page of a book, the topics two to a line or a topic's rows;
  /// an action's questions a slip in its place; once done, a small line.
  Widget _paper(BuildContext context) {
    final topics = _topics;
    final t = TkTheme.tokens(context);
    if (topics == null) {
      if (!_failed) return const TkSlipFrame(width: _wide, child: TkBookPage(rows: [SizedBox(height: 96)]));
      return TkSlipFrame(
        child: TkSlip(
          top: 4,
          answers: true,
          child: Wrap(
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: 14,
            children: [
              Text('The menu could not be loaded.', style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
              TkSlipWord(slipAnswer('Try again', () => setState(() {
                _failed = false;
                _load();
              }))),
            ],
          ),
        ),
      );
    }
    final (topic, chosen) = _where(topics);
    if (!_shown) return TkSlipDone(topic?.name ?? 'Topics', _what(chosen));
    final asking = _asking;
    if (asking != null) {
      return TkSlipFrame(
        key: const ValueKey('menu-form'),
        width: 320,
        child: TkIn(
          duration: const Duration(milliseconds: 260),
          dy: 6,
          child: ActionFormSlip(
            auth: widget.auth,
            action: asking,
            initial: asking.id == widget.menu.pick && _topic == widget.menu.topic ? widget.menu.values : const {},
            onSend: (values) => _send(asking, values),
            onCancel: () => _turn(() => _asking = null),
            onClose: _close,
          ),
        ),
      );
    }
    const closes = 'Close this menu';
    const closeKey = ValueKey('menu-close');
    // Only a page turned to here comes in row by row, and the rest of a
    // topic's rows as they are asked for, after the five already there.
    Widget row(String key, int i, Widget child) => _turned || i >= menuRows && _every ? TkIn.trayRow(key: ValueKey(key), index: _every ? (i - menuRows).clamp(0, menuRows) : i, child: child) : child;
    if (topic == null) {
      return TkSlipFrame(
        width: _wide,
        child: TkBookPage(
          rows: [
            TkBookHead(widget.menu.head ?? 'What would you like to do?', line: widget.menu.line ?? '', closes: closes, closeKey: closeKey, onClose: _close),
            for (final (i, line) in TkBookPairs.rows(context, [
              for (final x in topics) (label: x.name, icon: x.id == 'pay' ? 'b-send' : menuIcon(x.icon), ink: topicInk(context, x), onTap: () => _turn(() => (_topic = x.id, _every = false))),
            ]).indexed)
              row('topics $i', i, line),
          ],
        ),
      );
    }
    final own = _topic == widget.menu.topic;
    final acts = orderedActions(topic, own ? widget.menu.pick : null);
    final ink = topicInk(context, topic);
    final more = acts.length > menuRows;
    final tip = own ? widget.menu.tip ?? '' : '';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        TkSlipFrame(
          width: _wide,
          child: TkBookPage(
            rows: [
              TkBookHead(topic.name, count: _every && more ? '${acts.length}' : '', line: (own ? widget.menu.line : null) ?? widget.menu.head ?? 'What would you like to do?', closes: closes, closeKey: closeKey, onClose: _close),
              for (final (i, a) in (_every ? acts : acts.take(menuRows)).indexed)
                row(
                  a.id,
                  i,
                  TkBookRow(
                    title: own && a.id == widget.menu.pick && widget.menu.values['name'] != null ? '${a.title}: ${widget.menu.values['name']}' : a.title,
                    line: a.line,
                    icon: _paperIcons[a.id] ?? _actionIcons[a.id] ?? menuIcon(a.icon),
                    ink: ink,
                    semantics: '${a.title}. ${a.line}.',
                    onTap: widget.busy && a.opens != 'form' && a.opens != 'page' ? null : () => unawaited(_press(a)),
                  ),
                ),
              TkSlipAnswers([
                slipAnswer('All topics', () => _turn(() => _topic = null), quiet: true),
                if (more) _every ? slipAnswer('Show fewer', () => _all(false)) : slipAnswer('All ${acts.length} for ${topic.name}', () => _all(true)),
              ], start: true),
            ],
          ),
        ),
        if (tip.isNotEmpty)
          Padding(
            padding: const EdgeInsets.fromLTRB(36, 5, 0, 6),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 260),
              child: TkSlipNote(
                answers: false,
                child: Text.rich(
                  TextSpan(
                    children: [
                      const TextSpan(text: 'Next time you can type: '),
                      TextSpan(text: tip, style: const TextStyle(fontWeight: FontWeight.w600, fontVariations: [FontVariation('wght', 640)])),
                    ],
                  ),
                  style: tkText(size: 13.5, lineHeight: 1.4, color: TkPaperLook.of(context).noteInk),
                ),
              ),
            ),
          ),
      ],
    );
  }

  /// A book page's width in the chat.
  static const _wide = 340.0;

  /// The topic shown (the chosen action's, when the menu was the topics),
  /// and the action chosen, here or kept by the server.
  (ChatTopic?, ChatAction?) _where(List<ChatTopic> topics) {
    final chosen = widget.menu.chose == null ? null : topics.expand((x) => x.actions).followedBy([_billsAction]).where((a) => a.id == widget.menu.chose).firstOrNull;
    final id = _topic ?? (chosen == null ? null : topics.where((x) => x.actions.contains(chosen)).firstOrNull?.id);
    return (id == null ? null : topics.where((x) => x.id == id).firstOrNull, chosen);
  }

  /// What happened to a menu that is done, said once: no way back into it.
  String _what(ChatAction? chosen) => switch (_ended) {
    'chose' => 'You chose ${_chosen ?? chosen?.title ?? 'an action'}',
    'closed' => 'Closed, nothing done',
    _ => 'Not used',
  };

  @override
  Widget build(BuildContext context) {
    super.build(context);
    if (widget.id != null) return TkSlipGrow(child: _paper(context));
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final topics = _topics;
    final box = BoxDecoration(
      color: t.panel,
      borderRadius: BorderRadius.circular(20),
      border: dark ? Border.all(color: t.border) : null,
      boxShadow: dark ? null : [BoxShadow(color: cssMix(t.brand, const Color(0x00000000), 0.35), offset: const Offset(0, 8), blurRadius: 24, spreadRadius: -16)],
    );
    Widget card(Widget child) => widget.shortcuts ? child : Align(
      alignment: Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 400),
        margin: const EdgeInsets.symmetric(vertical: 4),
        decoration: box,
        clipBehavior: Clip.antiAlias,
        child: child,
      ),
    );
    if (topics == null && _failed) {
      return card(
        Padding(
          padding: const EdgeInsets.fromLTRB(14, 4, 4, 4),
          child: Row(
            children: [
              Expanded(child: Text('The menu could not be loaded.', style: tkText(size: 13.5, color: t.muted))),
              TkPress(
                onTap: () => setState(() {
                  _failed = false;
                  _load();
                }),
                child: Container(
                  constraints: const BoxConstraints(minHeight: 48, minWidth: 48),
                  alignment: Alignment.center,
                  padding: const EdgeInsets.symmetric(horizontal: 10),
                  child: Text('Try again', style: tkText(size: 13, weight: 600, color: dark ? t.brandDark : t.brand)),
                ),
              ),
            ],
          ),
        ),
      );
    }
    if (topics == null) return card(const SizedBox(height: 96));
    final (topic, chosen) = _where(topics);
    Widget square(String icon, Color color, {double size = 36}) => widget.shortcuts && TkOpen.on(context)
        // The open look: the icon on the page itself.
        ? SizedBox(width: 52, height: 36, child: Center(child: TkIcon(icon, size: 30, stroke: 1.6, duo: true, color: look.icon)))
        : widget.shortcuts
        ? Container(
            width: 52,
            height: 52,
            decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(16)),
            alignment: Alignment.center,
            child: TkIcon(icon, size: 23, stroke: 1.9, color: dark ? t.brandDark : t.text),
          )
        // Calm (as Today's shortcuts): a soft grey round, the icon in the
        // text's colour, never a coloured square.
        : Container(
            width: size,
            height: size,
            decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(size * 0.3)),
            alignment: Alignment.center,
            child: TkIcon(icon, size: size * 0.5, stroke: 1.9, color: dark ? t.brandDark : t.text),
          );
    final tileWords = widget.shortcuts ? tkText(size: 13, weight: 500, color: t.text, lineHeight: 1.2) : tkText(size: 11.5, weight: 500, color: t.text, lineHeight: 1.2);
    if (!_shown) {
      return Semantics(
        container: true,
        child: card(
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 10, 14, 10),
            child: Row(
              children: [
                square(topic == null ? 'b-tools' : menuIcon(topic.icon), topic == null ? look.lime : topicColor(look, topic.color), size: 28),
                const SizedBox(width: 10),
                Flexible(
                  child: Text.rich(
                    TextSpan(
                      children: [
                        TextSpan(text: topic?.name ?? 'Topics', style: tkText(size: 13.5, weight: 700, color: t.text)),
                        TextSpan(text: ' · ${_what(chosen)}', style: tkText(size: 13.5, color: t.muted)),
                      ],
                    ),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
              ],
            ),
          ),
        ),
      );
    }

    if (topic == null) {
      return card(
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (!widget.shortcuts) const SizedBox(height: 10),
            Padding(
              padding: widget.shortcuts ? EdgeInsets.zero : const EdgeInsets.fromLTRB(6, 0, 6, 8),
              child: LayoutBuilder(
                builder: (context, c) {
                  final w = c.maxWidth / (widget.shortcuts ? 5 : 4);
                  return Wrap(
                    children: [
                      for (final x in _allTiles || widget.tiles == null ? topics : topics.take(widget.tiles!))
                        SizedBox(
                          width: w,
                          child: TkPress(
                            onTap: () {
                              if (widget.onTopic?.call(x.id) ?? false) return;
                              setState(() => _topic = x.id);
                            },
                            child: Padding(
                              padding: const EdgeInsets.symmetric(vertical: 6, horizontal: 2),
                              child: Column(
                                children: [
                                  square(menuIcon(x.icon), topicColor(look, x.color), size: 38),
                                  const SizedBox(height: 6),
                                  Text(
                                    x.name,
                                    textAlign: TextAlign.center,
                                    maxLines: 2,
                                    style: tileWords,
                                  ),
                                ],
                              ),
                            ),
                          ),
                        ),
                      // The rest behind one more tile.
                      if (!_allTiles && widget.tiles != null && topics.length > widget.tiles!)
                        SizedBox(
                          width: w,
                          child: TkPress(
                            onTap: () => setState(() => _allTiles = true),
                            child: Padding(
                              padding: const EdgeInsets.symmetric(vertical: 6, horizontal: 2),
                              child: Column(
                                children: [
                                  square(widget.shortcuts ? 'b-more' : 'b-tools', look.lime, size: 38),
                                  const SizedBox(height: 6),
                                  Text(
                                    widget.shortcuts ? 'More' : 'All topics',
                                    semanticsLabel: 'All topics',
                                    textAlign: TextAlign.center,
                                    maxLines: 2,
                                    style: tileWords,
                                  ),
                                ],
                              ),
                            ),
                          ),
                        ),
                    ],
                  );
                },
              ),
            ),
          ],
        ),
      );
    }

    final acts = orderedActions(topic, _topic == widget.menu.topic ? widget.menu.pick : null);
    if (widget.tray) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [for (final (i, a) in acts.indexed) TkIn.trayRow(index: i, child: _trayRow(a))],
      );
    }
    return _rows(topic, acts, topics: () => widget.onTopics == null ? setState(() => _topic = null) : widget.onTopics!());
  }
}

/// A topic's colour on paper, as the Tools tray's kinds are coloured
/// (`TkTrayLook`): one's own account is blue, not the red of what is owed.
Color topicInk(BuildContext context, ChatTopic topic) {
  final look = TkTrayLook.of(context);
  if (topic.id == 'account') return look.money;
  return switch (topic.color) {
    'lime' => look.selling,
    'orange' => look.goods,
    'violet' => look.work,
    'blue' => look.money,
    'red' => TkPaperLook.of(context).bad,
    _ => look.yours,
  };
}

/// What an action's form holds, whichever way it is drawn (a sheet, a slip
/// in the chat): its answers, the business's own choices, when it may go.
mixin _ActionForm<T extends StatefulWidget> on State<T> {
  Auth get _auth;
  ChatAction get _action;
  Map<String, String> get _initial;

  late final List<ChatField> _fields = _action.fields ?? const [];
  late final Map<String, TextEditingController> _boxes = {
    for (final f in _fields) f.key: TextEditingController(text: _initial[f.key] ?? ''),
  };
  Map<String, List<String>> _choices = const {};

  static const _typed = {'text', 'phone', 'money', 'number', 'signed', 'choice'};

  @override
  void initState() {
    super.initState();
    for (final b in _boxes.values) {
      b.addListener(() => setState(() {}));
    }
    if (_fields.any((f) => !_typed.contains(f.kind))) {
      unawaited(_auth.api.chatActionChoices(id: _action.id).then((r) {
        if (!mounted) return;
        setState(() => _choices = {for (final e in r.fields.entries) e.key: [for (final x in (e.value as List)) '$x']});
      }, onError: (Object _) {}));
    }
  }

  @override
  void dispose() {
    for (final b in _boxes.values) {
      b.dispose();
    }
    super.dispose();
  }

  Future<void> _pickSaved(ChatField f) async {
    final all = _choices[f.key] ?? const <String>[];
    final v = await pickOneOf(
      context,
      title: f.label,
      choices: [for (final c in all) (c, c, '')],
      value: _boxes[f.key]!.text,
      open: true,
      searchHint: all.length > 8 ? 'Search your saved things' : null,
    );
    if (v != null && mounted) _boxes[f.key]!.text = v;
  }

  bool get _ready => _fields.every((f) => f.optional == true || _boxes[f.key]!.text.trim().isNotEmpty);

  /// A field's answer; an amount without the commas the open look's box
  /// groups it with.
  String _answer(ChatField f) {
    final v = _boxes[f.key]!.text.trim();
    return f.kind == 'money' ? v.replaceAll(',', '') : v;
  }

  /// What the button says it does (docs/spec/app-finishing-touches.md, 2g):
  /// Save debt, Send; else the action's title.
  String get _doWords => switch (_action.id) {
    'owe.add' => 'Save debt',
    'owe.send' => 'Send',
    _ => _action.title,
  };

  Map<String, String> get _answers => {for (final f in _fields) f.key: _answer(f)};

  List<String> _choicesOf(ChatField f) => f.choices ?? _choices[f.key] ?? const <String>[];
  String _labelOf(ChatField f) => f.optional == true ? '${f.label} (optional)' : f.label;
  String? _hintOf(ChatField f) => f.kind == 'money' ? '0' : (_action.id == 'owe.add' && f.key == 'for' ? 'Such as cloud hosting' : null);
}

/// An action's form (chat-menus.md M4; the web's ChatMenu.tsx ActionForm):
/// a field for each of its values, the business's own choices as chips
/// above it; its button gives the values back to be sent to Taskiem, read
/// as the action's command typed, the button being the person's yes. An
/// action with `confirm: "passkey"` (a payment) is not this form but the
/// Pay sheet (pay_sheet.dart), which prepares the payment itself.
class ActionFormSheet extends StatefulWidget {
  const ActionFormSheet({super.key, required this.auth, required this.action, this.initial = const {}});
  final Auth auth;
  final ChatAction action;
  final Map<String, String> initial;

  @override
  State<ActionFormSheet> createState() => _ActionFormSheetState();
}

class _ActionFormSheetState extends State<ActionFormSheet> with _ActionForm<ActionFormSheet> {
  @override
  Auth get _auth => widget.auth;
  @override
  ChatAction get _action => widget.action;
  @override
  Map<String, String> get _initial => widget.initial;

  Widget _chips(ChatField f) => Padding(
    padding: const EdgeInsets.only(top: 6),
    child: TkChoiceChips<String>(
      label: f.label,
      chips: [for (final c in _choicesOf(f)) (c, c)],
      on: _boxes[f.key]!.text,
      onPick: (v) => _boxes[f.key]!.text = v,
    ),
  );

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    secondUnder: true,
    title: widget.action.title,
    action: _doWords,
    onAction: _ready ? () => Navigator.of(context).pop(_answers) : null,
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          for (final f in _fields) ...[
            if (f.kind == 'choice')
              TkKitField(label: f.label, hint: f.hint, field: false, child: _chips(f))
            // A customer: picked as typed, what each owes, "Did you mean"
            // before someone new (owing.dart).
            else if (f.picker == 'customer')
              TkKitField(
                label: f.label,
                field: false,
                child: CustomerPickField(
                  auth: widget.auth,
                  controller: _boxes[f.key]!,
                  allowNew: widget.action.id == 'owe.add',
                  initial: widget.initial[f.key] ?? '',
                ),
              )
            // A saved thing: picked from the list of them, as a bank is
            // (never a row of chips to scroll through).
            else if (f.kind == 'saved' && (_choices[f.key] ?? const []).isNotEmpty)
              TkKitField(
                label: f.label,
                hint: f.hint,
                field: false,
                child: TkPickBox(
                  label: f.label,
                  shown: _boxes[f.key]!.text.isEmpty ? 'Choose…' : _boxes[f.key]!.text,
                  empty: _boxes[f.key]!.text.isEmpty,
                  onTap: () => unawaited(_pickSaved(f)),
                ),
              )
            else
              TkKitField(
                label: _labelOf(f),
                hint: f.hint,
                child: TkTextBox(
                  controller: _boxes[f.key]!,
                  max: 150,
                  money: f.kind == 'money',
                  prefix: f.kind == 'money' ? '₦' : null,
                  figure: f.kind == 'money' ? 31 : null,
                  hint: _hintOf(f),
                  signed: f.kind == 'signed',
                  digits: f.kind == 'number' ? 6 : null,
                ),
              ),
            // The business's own: its riders, their areas, its items.
            if (f.kind != 'choice' && f.kind != 'saved' && (_choices[f.key] ?? const []).isNotEmpty) _chips(f),
          ],
        ],
      ),
    ],
  );
}

/// The same form in the chat, in its menu's place: a slip with each
/// question over a dotted line, Cancel back to the menu, and at its foot
/// what it does.
class ActionFormSlip extends StatefulWidget {
  const ActionFormSlip({super.key, required this.auth, required this.action, this.initial = const {}, required this.onSend, required this.onCancel, required this.onClose});
  final Auth auth;
  final ChatAction action;
  final Map<String, String> initial;
  final ValueChanged<Map<String, String>> onSend;
  final VoidCallback onCancel, onClose;

  @override
  State<ActionFormSlip> createState() => _ActionFormSlipState();
}

class _ActionFormSlipState extends State<ActionFormSlip> with _ActionForm<ActionFormSlip> {
  @override
  Auth get _auth => widget.auth;
  @override
  ChatAction get _action => widget.action;
  @override
  Map<String, String> get _initial => widget.initial;

  Widget _picks(ChatField f) => TkSlipPicks(label: f.label, choices: _choicesOf(f), on: _boxes[f.key]!.text, onPick: (v) => _boxes[f.key]!.text = v);

  Widget _field(ChatField f) {
    final box = _boxes[f.key]!;
    final offered = _choicesOf(f).isNotEmpty;
    if (f.kind == 'choice') return TkSlipField(label: _labelOf(f), hint: f.hint ?? '', lined: false, child: _picks(f));
    if (f.picker == 'customer') {
      return TkSlipField(label: f.label, lined: false, child: CustomerPickField(auth: _auth, controller: box, allowNew: _action.id == 'owe.add', initial: _initial[f.key] ?? ''));
    }
    if (f.kind == 'saved' && offered) {
      return TkSlipField(label: _labelOf(f), hint: f.hint ?? '', lined: false, child: TkPickBox(label: f.label, shown: box.text.isEmpty ? 'Choose…' : box.text, empty: box.text.isEmpty, onTap: () => unawaited(_pickSaved(f))));
    }
    final typed = TkSlipField(
      label: _labelOf(f),
      hint: f.hint ?? '',
      child: TkTextBox(
        controller: box,
        bare: true,
        max: 150,
        money: f.kind == 'money',
        prefix: f.kind == 'money' ? '₦' : null,
        figure: f.kind == 'money' ? 25 : null,
        hint: _hintOf(f),
        signed: f.kind == 'signed',
        digits: f.kind == 'number' ? 6 : null,
      ),
    );
    // The business's own: its riders, their areas, its items.
    return offered ? Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [typed, _picks(f)]) : typed;
  }

  void _go() {
    FocusScope.of(context).unfocus();
    widget.onSend(_answers);
  }

  @override
  Widget build(BuildContext context) => TkSlip(
    under: TkSlipAnswers([slipAnswer('Cancel', widget.onCancel, quiet: true), slipAnswer(_doWords, _ready ? _go : null)]),
    child: TkOpen(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(child: Text(_action.title, style: tkText(size: 20, weight: 680, lineHeight: 1.25, letterSpacing: -0.4, color: TkTheme.tokens(context).text))),
              const SizedBox(width: 10),
              TkSlipClose(key: const ValueKey('menu-close'), semantics: 'Close this menu', onTap: widget.onClose),
            ],
          ),
          for (final f in _fields) Padding(padding: const EdgeInsets.only(top: 7), child: _field(f)),
        ],
      ),
    ),
  );
}

/// "2 customer(s)" said as it reads: "2 customers", "1 customer".
String plainPlurals(String words) => words.replaceAllMapped(RegExp(r'\b(\d[\d,]*) ([A-Za-z]+)\(s\)'), (m) => '${m[1]} ${m[2]}${m[1] == '1' ? '' : 's'}');

/// An answer that is a line and then a numbered list of names with their
/// amounts ("1. Tola: ₦55,000"): the line without its colon, and the
/// names and amounts; null for any other answer, shown as it is.
({String head, List<(String, String)> items})? answerList(String words) {
  final lines = words.trim().split('\n').map((l) => l.trim()).where((l) => l.isNotEmpty).toList();
  if (lines.length < 2 || !lines.first.endsWith(':')) return null;
  final items = <(String, String)>[];
  for (final l in lines.skip(1)) {
    final m = RegExp(r'^\d+\.\s+(.+?):\s+(-?₦[\d,]+(?:\.\d+)?)$').firstMatch(l);
    if (m == null) return null;
    items.add((m[1]!, m[2]!));
  }
  return (head: lines.first.substring(0, lines.first.length - 1), items: items);
}

/// What Taskiem said to a row pressed outside the Taskiem chat
/// (menus-everywhere.md §3), in a sheet: its words, a question's buttons
/// (answered here, the answer said in turn), and the way to the Taskiem
/// chat, where all of it is kept.
Future<void> showActionAnswer(BuildContext context, Auth auth, String title, List<TaskiemMessage> said, {VoidCallback? onOpenChat}) =>
    showTkOpenSheet<void>(context, (sheet) => _ActionAnswer(auth: auth, title: title, said: said, onOpenChat: onOpenChat == null ? null : () {
      Navigator.of(sheet).pop();
      onOpenChat();
    }));

class _ActionAnswer extends StatefulWidget {
  const _ActionAnswer({required this.auth, required this.title, required this.said, this.onOpenChat});
  final Auth auth;
  final String title;
  final List<TaskiemMessage> said;
  final VoidCallback? onOpenChat;

  @override
  State<_ActionAnswer> createState() => _ActionAnswerState();
}

class _ActionAnswerState extends State<_ActionAnswer> {
  late List<TaskiemMessage> _said = widget.said;
  bool _busy = false;

  /// A button of Taskiem's question pressed (a Yes): sent to the Taskiem
  /// chat as its press is there, the answer shown in its place.
  Future<void> _press(TaskiemMessageButtonsItem b) async {
    if (_busy || b.id == null) return;
    setState(() => _busy = true);
    try {
      final r = await widget.auth.api.taskiemSay(body: TaskiemSayRequest(text: b.title, reply: b.id));
      if (mounted) setState(() => _said = r.messages);
    } on Object {
      if (mounted) showTkToast(context, 'That did not go. Try it in your Taskiem chat.', error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final words = <String>[];
    final buttons = <TaskiemMessageButtonsItem>[];
    for (final m in _said) {
      if (m.inbound) continue;
      if (m.kind == 'menu') {
        final line = MenuMessage.parse(m.text)?.line;
        if (line != null && line.isNotEmpty) words.add(line);
      } else if (m.text.trim().isNotEmpty && m.kind != 'chart') {
        words.add(m.text.replaceAll('*', '').trim());
      }
      buttons.addAll((m.buttons ?? const []).where((b) => b.id != null));
    }
    final said = plainPlurals(words.isEmpty ? 'Done. It is in your Taskiem chat.' : words.join('\n\n'));
    final list = answerList(said);
    // "2 customers owe you ₦61,500": the amount as the sheet's figure, what
    // it is over it.
    final sum = list == null ? null : RegExp(r'^(.+?):? (-?₦[\d,]+(?:\.\d+)?)$').firstMatch(list.head);
    return TkFormSheet(
      fit: true,
      secondUnder: true,
      title: widget.title,
      action: 'Done',
      onAction: () => Navigator.of(context).pop(),
      second: widget.onOpenChat == null ? null : 'Open your Taskiem chat',
      onSecond: widget.onOpenChat,
      children: [
        if (sum != null)
          TkPageFigure(key: const ValueKey('action-answer'), label: sum[1]!, figure: sum[2]!, semanticsLabel: list!.head)
        else
          tkOnLine(Text(list?.head ?? said, key: const ValueKey('action-answer'), style: tkText(size: 16.5, lineHeight: 1.45, color: t.text))),
        if (list != null)
          TkPanel(
            inset: 66,
            children: [for (final (name, amount) in list.items) TkListRow(face: TkFace(initialsOf(name), size: 46, name: name), title: name, amount: amount, titleLines: 2, chevron: false)],
          ),
        if (buttons.isNotEmpty)
          tkOnLine(
            Wrap(
              spacing: 10,
              runSpacing: 10,
              children: [for (final (i, b) in buttons.indexed) TkSmallButton(label: b.title, primary: i == 0, onPressed: _busy ? null : () => unawaited(_press(b)))],
            ),
          ),
      ],
    );
  }
}

/// A row pressed outside the Taskiem chat (menus-everywhere.md §3): done
/// through the Taskiem chat (POST /v1/chat/actions/{id}/run), its answer in
/// a sheet; in a business's conversation ([link]) what Taskiem said is left
/// there as a note, given to [onNote].
Future<void> runActionHere(
  BuildContext context,
  Auth auth,
  String id,
  String title,
  Map<String, String>? values, {
  String? link,
  void Function(LinkMessage)? onNote,
  VoidCallback? onOpenChat,
}) async {
  try {
    final r = await auth.api.runChatAction(id: id, body: RunChatActionRequest(link: link, values: values));
    final note = r.note;
    if (note != null) onNote?.call(note);
    if (!context.mounted) return;
    await showActionAnswer(context, auth, title, r.messages, onOpenChat: onOpenChat);
  } on ApiError catch (e) {
    if (context.mounted) showTkToast(context, e.message.isEmpty ? 'That could not be done.' : e.message, error: true);
  } on Offline {
    if (context.mounted) showTkToast(context, 'You are offline. Try again when you are back.', error: true);
  }
}

/// A form row's reply (`form:<id>:<values>`) as its id and values.
(String, Map<String, String>) formOf(String reply) {
  final rest = reply.substring('form:'.length);
  final i = rest.indexOf(':');
  return (rest.substring(0, i), (jsonDecode(rest.substring(i + 1)) as Map).map((k, v) => MapEntry('$k', '$v')));
}
