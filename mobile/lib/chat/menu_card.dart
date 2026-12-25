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
  const MenuMessage({this.topic, this.line, this.pick, this.values = const {}, this.tip, this.done, this.chose});
  final String? topic;
  final String? line;
  final String? pick;
  final Map<String, String> values;
  final String? tip;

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
  'workflows': 'b-flow', 'saved': 'b-pin', 'school': 'b-school', 'you': 'b-person', 'handover': 'b-cash', 'airtime': 'b-bolt',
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
  'account.switch': 'b-swap', 'account.lang': 'b-globe', 'account.signin': 'b-key', 'account.plan': 'b-star',
};

String menuIcon(String name) => _icons[name] ?? 'b-more';

/// The person's catalogue as last read; null until then.
List<ChatTopic>? catalogueRead(Auth auth) => _read[auth];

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
  final had = _catalogues[auth];
  if (had != null && DateTime.now().difference(had.at) < _fresh) return had.topics;
  final f = auth.api.chatActions().then((r) => _read[auth] = r.topics);
  _catalogues[auth] = (at: DateTime.now(), topics: f);
  f.catchError((Object _) {
    _catalogues[auth] = null;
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
    this.head = true,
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

  /// The topics' own heading ("What would you like to do?"): not in the
  /// tools panel, whose chip says it.
  final bool head;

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

class _MenuCardState extends State<MenuCard> {
  // Drawn whole at once when the catalogue was read before (it is read as
  // the conversation opens), so the chat does not jump as it comes.
  late List<ChatTopic>? _topics = _read[widget.auth];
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
      _ended ??= 'passed';
    }
  }

  void _fold(ChatAction a, {bool tell = false}) {
    if (widget.tray) return widget.onDone?.call();
    setState(() {
      _ended = 'chose';
      _chosen = a.title;
      _shown = false;
    });
    // Nothing goes to Taskiem for a tool or a page: the server is told, so
    // the menu stays folded to what was chosen.
    final id = widget.id;
    if (tell && id != null) unawaited(widget.auth.api.closeChatMenu(id: id, body: CloseChatMenuRequest(chose: a.id)).then((_) {}, onError: (Object _) {}));
  }

  void _close() {
    setState(() {
      _ended = 'closed';
      _shown = false;
    });
    final id = widget.id;
    if (id != null) unawaited(widget.auth.api.closeChatMenu(id: id, body: const CloseChatMenuRequest()).then((_) {}, onError: (Object _) {}));
  }

  Future<void> _press(ChatAction a) async {
    final fields = a.fields ?? const [];
    // Airtime, data and bills: its own page, nothing sent to Taskiem.
    if (a.id == billsActionId) {
      final bought = await buyBills(context, widget.auth, from: 'chat');
      if (bought != null && mounted) _fold(a);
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
      if (paid != null && mounted) _fold(a);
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
      final values = await showTkOpenSheet<Map<String, String>>(
        context,
        (_) => ActionFormSheet(auth: widget.auth, action: a, initial: picked ? widget.menu.values : const {}),
      );
      if (values == null || !mounted) return;
      _fold(a);
      final shown = [for (final f in fields) shownValue(f, values[f.key] ?? '')].where((v) => v.isNotEmpty).toList();
      widget.onForm('form:${a.id}:${jsonEncode(values)}', shown.isEmpty ? a.title : '${a.title}: ${shown.join(', ')}');
      return;
    }
    _fold(a);
    widget.onAct(a);
  }

  Future<void> _all(ChatTopic t, List<ChatAction> acts) => showTkOpenSheet<void>(
    context,
    (sheet) => TkSheet(
      fit: true,
      title: t.name,
      count: acts.length,
      crumb: 'What would you like to do?',
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 4, 16, 12),
        child: _rows(
          t,
          acts,
          close: () => Navigator.of(sheet).pop(),
          topics: () {
            Navigator.of(sheet).pop();
            setState(() => _topic = null);
          },
        ),
      ),
    ),
  );

  /// A topic's rows in a sheet, all of them, and the way to the others.
  Widget _rows(ChatTopic t, List<ChatAction> acts, {VoidCallback? close, required VoidCallback topics}) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      TkPanel(inset: 56, children: [for (final a in acts) _row(t, a, close: close)]),
      Center(
        child: TkInWords(label: 'All topics', size: 16, room: const EdgeInsets.symmetric(horizontal: 14, vertical: 14), onTap: topics),
      ),
    ],
  );

  Widget _row(ChatTopic t, ChatAction a, {VoidCallback? close}) {
    final look = TkLook.of(context);
    final picked = a.id == widget.menu.pick && _topic == widget.menu.topic;
    final name = picked ? widget.menu.values['name'] : null;
    return TkListRow(
      title: name == null ? a.title : '${a.title}: $name',
      sub: a.line,
      subLines: widget.sheet || close != null ? 2 : 1,
      titleLines: widget.sheet || close != null ? 2 : 1,
      icon: menuIcon(a.icon),
      square: topicColor(look, t.color),
      semanticsLabel: '${a.title}. ${a.line}.',
      onTap: widget.busy && a.opens != 'form' && a.opens != 'page'
          ? null
          : () {
              close?.call();
              unawaited(_press(a));
            },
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

  @override
  Widget build(BuildContext context) {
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
    // The action chosen (here, or kept by the server), and its topic when
    // the card was the topics.
    final chosenAction = widget.menu.chose == null ? null : topics.expand((x) => x.actions).where((a) => a.id == widget.menu.chose).firstOrNull;
    final topicId = _topic ?? (chosenAction == null ? null : topics.where((x) => x.actions.contains(chosenAction)).firstOrNull?.id);
    final topic = topicId == null ? null : topics.where((x) => x.id == topicId).firstOrNull;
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
    Widget head(String title, String? line, Widget lead) => Padding(
      padding: const EdgeInsets.fromLTRB(14, 12, 4, 8),
      child: Row(
        children: [
          lead,
          const SizedBox(width: 11),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(title, style: tkText(size: 16, weight: 700, color: t.text)),
                if (line != null && line.isNotEmpty) Text(line, style: tkText(size: 13, color: t.muted, lineHeight: 1.35)),
              ],
            ),
          ),
          // Its ✕: folds to "Closed, nothing done" (21 November 2026).
          if (widget.id != null) Semantics(
            button: true,
            label: 'Close this menu',
            excludeSemantics: true,
            child: TkPress(
              onTap: _close,
              child: Container(
                key: const ValueKey('menu-close'),
                width: 48,
                height: 48,
                alignment: Alignment.center,
                child: TkIcon('b-x', size: 18, color: t.muted),
              ),
            ),
          ),
        ],
      ),
    );
    Widget footButton(String label, VoidCallback onTap) => Expanded(
      child: TkPress(
        onTap: onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 48),
          alignment: Alignment.center,
          padding: const EdgeInsets.symmetric(horizontal: 8),
          child: Text(label, textAlign: TextAlign.center, style: tkText(size: 13.5, weight: 600, color: dark ? t.brandDark : t.brand)),
        ),
      ),
    );

    if (!_shown) {
      // What happened, said once: no way back into a menu that is done.
      final what = switch (_ended) {
        'chose' => 'You chose ${_chosen ?? chosenAction?.title ?? 'an action'}',
        'closed' => 'Closed, nothing done',
        _ => 'Not used',
      };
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
                        TextSpan(text: ' · $what', style: tkText(size: 13.5, color: t.muted)),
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
            if (widget.head) head('What would you like to do?', widget.menu.line, square('b-tools', look.lime)) else if (!widget.shortcuts) const SizedBox(height: 10),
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
    if (widget.sheet) return _rows(topic, acts, topics: () => widget.onTopics == null ? setState(() => _topic = null) : widget.onTopics!());
    final tip = widget.menu.tip;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        card(
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              head(
                topic.name,
                (_topic == widget.menu.topic ? widget.menu.line : null) ?? 'What would you like to do?',
                square(menuIcon(topic.icon), topicColor(look, topic.color)),
              ),
              for (final a in acts.take(menuRows)) _row(topic, a),
              Container(
                decoration: BoxDecoration(border: Border(top: BorderSide(color: t.border))),
                child: Row(
                  children: [
                    if (acts.length > menuRows) footButton('All ${acts.length} for ${topic.name}', () => unawaited(_all(topic, acts))),
                    footButton('All topics', () => setState(() => _topic = null)),
                  ],
                ),
              ),
            ],
          ),
        ),
        if (tip != null && tip.isNotEmpty && _topic == widget.menu.topic)
          Padding(
            padding: const EdgeInsets.fromLTRB(6, 0, 6, 4),
            child: Text.rich(
              TextSpan(
                children: [
                  const TextSpan(text: 'Next time you can type: '),
                  TextSpan(text: tip, style: tkText(size: 12.5, weight: 600, color: t.text)),
                ],
              ),
              style: tkText(size: 12.5, color: t.muted),
            ),
          ),
      ],
    );
  }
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

class _ActionFormSheetState extends State<ActionFormSheet> {
  late final List<ChatField> _fields = widget.action.fields ?? const [];
  late final Map<String, TextEditingController> _boxes = {
    for (final f in _fields) f.key: TextEditingController(text: widget.initial[f.key] ?? ''),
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
      unawaited(widget.auth.api.chatActionChoices(id: widget.action.id).then((r) {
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

  Widget _chips(ChatField f) => Padding(
    padding: const EdgeInsets.only(top: 6),
    child: TkChoiceChips<String>(
      label: f.label,
      chips: [for (final c in f.choices ?? _choices[f.key] ?? const <String>[]) (c, c)],
      on: _boxes[f.key]!.text,
      onPick: (v) => _boxes[f.key]!.text = v,
    ),
  );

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
  String get _doWords => switch (widget.action.id) {
    'owe.add' => 'Save debt',
    'owe.send' => 'Send',
    _ => widget.action.title,
  };

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    secondUnder: true,
    title: widget.action.title,
    action: _doWords,
    onAction: _ready ? () => Navigator.of(context).pop({for (final f in _fields) f.key: _answer(f)}) : null,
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
                label: f.optional == true ? '${f.label} (optional)' : f.label,
                hint: f.hint,
                child: TkTextBox(
                  controller: _boxes[f.key]!,
                  max: 150,
                  money: f.kind == 'money',
                  prefix: f.kind == 'money' ? '₦' : null,
                  figure: f.kind == 'money' ? 31 : null,
                  hint: f.kind == 'money' ? '0' : (widget.action.id == 'owe.add' && f.key == 'for' ? 'Such as cloud hosting' : null),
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
