// The Tools tray of a chat (docs/spec/mobile-app-look.md, "The
// Tools tray"; the founder, 25 December 2026): where the keyboard sits, the
// message box over it and the chat still in view. Eight tools to a page,
// swiped sideways, under three words: Tools, Yours (the business's own tools
// and pinned pages) and Ask Taskiem (the topics, each opening its choices in
// the tray). "/" and a word finds a tool in one row over the box, the
// keyboard staying up.
//
// In a business's chat the words are Buying, Selling and Ask Taskiem: what
// we do with them as their customer and as their supplier, under one line of
// what is owed that way, which opens the statement. It opens on the side
// they are to us.
//
// What moves follows the hand: the tray the finger pulling it, the pill and
// the dots the swipe, a tile the press; the rest moves once and is still.

import 'dart:async';
import 'dart:math' as math;
import 'dart:ui' show lerpDouble;

import 'package:flutter/foundation.dart' show defaultTargetPlatform;
import 'package:flutter/services.dart' show HapticFeedback;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ChatTopic, MadeTool, PageSummary;
import '../app/auth.dart';
import '../kit/icon.dart';
import '../kit/keyboard.dart';
import '../kit/kit.dart';
import '../kit/motion.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'made_tools.dart';
import 'menu_card.dart' show catalogueOf, catalogueRead, menuIcon;
import 'over_box.dart';
import 'tools.dart';
import 'tool_in_box.dart' show toolHeld;
import 'tools_panel.dart' show ExtraTile, HeldTool, ToolsController;
import 'words.dart' show naira, nairaShort;

/// One thing in the tray.
class TrayItem {
  const TrayItem({required this.key, required this.title, required this.icon, required this.colour, this.said = '', this.count = '', this.failed = false, required this.onTap, this.tools, this.mark});

  /// In its icon's place: an app's own mark, as large as a tile.
  final Widget Function(double side)? mark;
  final String key;
  final String title;
  final String icon;
  final Color Function(TkTrayLook) colour;

  /// What a screen reader hears after the name ("34 items, 5 low").
  final String said;

  /// At its corner: how many need a look, or a short word ("Busy").
  final String count;
  final bool failed;
  final VoidCallback onTap;

  /// One that may go in the message box: told where its tile is as it is
  /// pressed.
  final ToolsController? tools;
}

Color _selling(TkTrayLook l) => l.selling;
Color _goods(TkTrayLook l) => l.goods;
Color _money(TkTrayLook l) => l.money;
Color _work(TkTrayLook l) => l.work;
Color _yours(TkTrayLook l) => l.yours;
Color _ask(TkTrayLook l) => l.ask;

/// Each tool's icon and colour here, in the order they are shown.
const _drawn = <String, (String, Color Function(TkTrayLook))>{
  'school-students': ('b-school', _work),
  'school-payment': ('b-fees', _money),
  'school-debtors': ('b-hand', _money),
  'school-clearance': ('b-gate', _work),
  'clock-in': ('b-start', _work),
  'clock-out': ('b-out', _work),
  'handover': ('b-swap', _work),
  'availability': ('b-clock', _work),
  'sell': ('b-cash', _selling),
  'stock': ('b-box', _goods),
  'orders': ('b-bag', _selling),
  'bills': ('b-receipt', _money),
  'invoices': ('b-file', _money),
  'money': ('b-wallet', _money),
  'products': ('b-tag', _goods),
  'customers': ('b-people', _selling),
  'services': ('b-calendar', _selling),
  'prices': ('b-list', _goods),
  'purchases': ('b-truck', _goods),
  'tasks': ('b-check-ring', _work),
  'briefing': ('b-star', _work),
  'tables': ('b-table', _work),
  'recipes': ('b-plus', _work),
  // A business's chat's own.
  'order': ('b-store', _selling),
  'offer': ('b-tag', _goods),
  'book': ('b-calendar', _selling),
  'invoice-them': ('b-plus', _money),
  'statement': ('b-note', _money),
};

/// A business's chat: what is under Buying and under Selling, in order. One
/// in neither is under Selling, last.
const _buying = ['order', 'purchases', 'bills', 'offer', 'book'];
const _sellingTo = ['orders', 'invoices', 'invoice-them', 'prices'];

/// The tray of a business's chat: whether they supply us (it opens on
/// Buying, else on Selling), and the statement, from the line of what is
/// owed (null for one who may not see it).
typedef TrayTrade = ({bool supplier, VoidCallback? onStatement});

/// A topic's icon here, where it is not the menus' own.
const _topicIcons = {'sales': 'b-bars', 'orders': 'b-bag', 'money': 'b-cash', 'staff': 'b-people'};

/// What the tray and the row that "/" opens show, from the same lists.
class TrayTools {
  const TrayTools({required this.tools, required this.onOpen, this.lead = const [], this.extras = const [], this.recent = const [], this.trade, this.onMade, this.onPage, this.onHold, this.apps = const [], this.asks = const []});

  /// The apps the person added, and All apps; none under a tab when empty.
  final List<TrayItem> apps;

  /// What can be asked of them at once, under a few apps: one press.
  final List<TrayItem> asks;
  final ToolsController tools;
  final ValueChanged<Tool> onOpen;

  /// The school's, then Briefing, Tasks, Add a tool, Clock in and out.
  final List<ExtraTile> lead;
  final List<ExtraTile> extras;

  /// The tools used last, by key: first in the tray.
  final List<String> recent;
  final ValueChanged<MadeTool>? onMade;
  final ValueChanged<PageSummary>? onPage;

  /// In a business's chat.
  final TrayTrade? trade;

  /// A tool into the message box; false when it cannot go there now (a
  /// message being edited, a file waiting): it opens at once then.
  final bool Function(HeldTool x)? onHold;

  bool _holds(HeldTool x) => onHold?.call(x) ?? false;

  /// Whether "/" and [q] finds a tool here.
  bool calls(String q) => built(q: q).isNotEmpty || yours(q: q).isNotEmpty;

  /// Taskiem's own tools matching [q], in their order.
  List<TrayItem> built({String q = '', List<String> first = const []}) {
    final listed = tools.toolsHere(q);
    tools.load(listed);
    final w = q.trim().toLowerCase();
    final all = [
      for (final x in [...lead, ...extras])
        if (w.isEmpty || x.title.toLowerCase().startsWith(w) || (trade != null && _named(x, w)))
          TrayItem(key: x.key, title: x.title, icon: _drawn[x.key]?.$1 ?? x.icon, colour: _drawn[x.key]?.$2 ?? _work, said: x.line, onTap: x.onPick),
      for (final t in listed) _tool(t),
    ];
    final keys = trade != null ? const [..._buying, ..._sellingTo] : [
      ..._drawn.keys.takeWhile((k) => k != 'sell'),
      // A school sees its invoices and money before a shop's selling.
      if (lead.isNotEmpty) ...['invoices', 'money', 'customers', 'bills'],
      ..._drawn.keys.skipWhile((k) => k != 'sell'),
    ];
    int at(TrayItem x) {
      final r = first.indexOf(x.key);
      if (r >= 0) return r - first.length;
      final i = keys.indexOf(x.key);
      return i < 0 ? keys.length : i;
    }

    return _sorted(all, at);
  }

  /// As the built-in tools are found: by any word of the name, or the key.
  static bool _named(ExtraTile x, String w) => x.key.startsWith(w) || x.title.toLowerCase().split(' ').any((p) => p.startsWith(w));

  /// What is under Buying or Selling. The statement is on the line over
  /// them.
  List<TrayItem> side({required bool buying}) => [
    for (final x in built())
      if (x.key != 'statement' && _buying.contains(x.key) == buying) x,
  ];

  TrayItem _tool(Tool t) {
    final rows = tools.rowsOf(t);
    final failed = tools.failed(t);
    final badge = rows == null ? null : t.badge?.call(rows);
    final line = failed ? 'Could not load' : (rows == null ? '' : t.line(rows));
    return TrayItem(
      key: t.key,
      title: t.titleOf(rows),
      icon: _drawn[t.key]?.$1 ?? t.icon,
      colour: _drawn[t.key]?.$2 ?? _work,
      said: [if (line.trim().isNotEmpty) line, if (badge != null) badge.text].join(', '),
      count: badge == null ? '' : _count(badge.text),
      failed: failed,
      tools: tools,
      onTap: () {
        if (toolHeld(tools, t) && _holds(HeldTool(key: t.key, title: t.titleOf(rows), icon: _drawn[t.key]?.$1 ?? t.icon, colour: _drawn[t.key]?.$2 ?? _work, tool: t, from: tools.pressed))) return;
        onOpen(t);
      },
    );
  }

  /// "5 low" is 5, "120 new" 99+; a word ("Busy") stays.
  static String _count(String words) {
    final n = int.tryParse(RegExp(r'^\d+').stringMatch(words) ?? '');
    return n == null ? words : (n > 99 ? '99+' : '$n');
  }

  /// The business's own: its tools, then its pages.
  List<TrayItem> yours({String q = '', List<String> first = const []}) => _sorted([
    for (final x in tools.madeHere(q)) TrayItem(key: madeKey(x), title: x.name, icon: madeIcon(x), colour: _yours, said: x.about, tools: tools, onTap: () {
        if (takesWords(x) && _holds(HeldTool(key: madeKey(x), title: x.name, icon: madeIcon(x), colour: _yours, made: x, from: tools.pressed))) return;
        onMade?.call(x);
      }),
    for (final p in tools.pagesHere(q))
      TrayItem(key: 'page:${p.name}', title: p.title, icon: 'b-table', colour: _yours, said: p.about.isEmpty ? '/${p.name}' : p.about, onTap: () => onPage?.call(p)),
  ], (x) => first.contains(x.key) ? first.indexOf(x.key) - first.length : 0);

  /// Sorted, those alike staying as they came.
  static List<TrayItem> _sorted(List<TrayItem> all, int Function(TrayItem) at) {
    final marked = [for (final (i, x) in all.indexed) (at(x), i, x)];
    marked.sort((a, b) => a.$1 != b.$1 ? a.$1.compareTo(b.$1) : a.$2.compareTo(b.$2));
    return [for (final m in marked) m.$3];
  }
}

/// `kind`: 5 Your apps, 0 Tools, 1 Yours, 2 Ask Taskiem; in a business's chat 3 Buying,
/// 4 Selling and 2.
typedef _Tab = ({int kind, String name, List<List<TrayItem>> pages});

const _across = 4;
const _onPage = _across * 2;

/// The tray, under the message box: nothing while it is closed (only the
/// room the phone's own bar needs), else up from the bottom of the screen,
/// or uncovered by the keyboard as that goes.
class ToolsTray extends StatefulWidget {
  const ToolsTray({super.key, required this.of, required this.auth, required this.topic});
  final TrayTools of;
  final Auth auth;

  /// A topic's rows; [done] puts the tray away.
  final Widget Function(BuildContext context, ChatTopic topic, VoidCallback done) topic;

  @override
  State<ToolsTray> createState() => ToolsTrayState();
}

class ToolsTrayState extends State<ToolsTray> with TickerProviderStateMixin {
  /// How far up it is: 0 away, 1 whole. A finger moves it too.
  late final _up = AnimationController(vsync: this);

  /// The tiles coming in, one after another, once each time it opens.
  late final _wave = AnimationController(vsync: this, duration: const Duration(milliseconds: 640), value: 1);

  /// A topic's choices over the tiles.
  late final _in = AnimationController(vsync: this, duration: const Duration(milliseconds: 300));

  PageController _pages = PageController();
  bool _open = false;
  bool _dragging = false;

  /// Which tab and which of its pages, whatever comes before it.
  (int kind, int page) _at = (0, 0);
  List<_Tab> _tabs = const [];

  /// The tools used last, as it opened: none moves under the finger.
  List<String> _recent = const [];
  ChatTopic? _topic;
  bool _topicsFailed = false;
  double _height = 296;
  double _keys = 0;

  ToolsController get _tools => widget.of.tools;
  bool get _still => MediaQuery.maybeDisableAnimationsOf(context) ?? false;

  @override
  void initState() {
    super.initState();
    _tools.addListener(_changed);
  }

  @override
  void didUpdateWidget(ToolsTray oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.of.tools == _tools) return;
    oldWidget.of.tools.removeListener(_changed);
    _tools.addListener(_changed);
  }

  @override
  void dispose() {
    _tools.removeListener(_changed);
    _up.dispose();
    _wave.dispose();
    _in.dispose();
    _pages.dispose();
    super.dispose();
  }

  void _changed() {
    if (!mounted) return;
    final open = _tools.opened;
    if (open == _open) {
      setState(() {});
      return;
    }
    _open = open;
    open ? _rise() : _fall();
    setState(() {});
  }

  void _rise() {
    _recent = [...widget.of.recent];
    _topic = null;
    _in.value = 0;
    // The lists read again, for the counts now.
    _tools.load(_tools.toolsHere(''), again: true);
    unawaited(_tools.loadMade(again: true));
    unawaited(_tools.loadPages(again: true));
    _readTopics();
    if (_up.value == 0) {
      _tabs = _made();
      final trade = widget.of.trade;
      final first = trade == null ? 0 : (trade.supplier ? 3 : 4);
      final kind = _tools.menuView ? 2 : (_tabs.any((x) => x.kind == first) ? first : _tabs.first.kind);
      _at = (kind, 0);
      _pages.dispose();
      _pages = PageController(initialPage: _start(kind));
    }
    // The keyboard goes, and the tray is there behind it: the box stays
    // where it is, or moves once, straight to its place.
    if (_keys > 0) _up.value = math.max(_up.value, (_keys / _height).clamp(0.0, 1.0));
    FocusManager.instance.primaryFocus?.unfocus();
    unawaited(HapticFeedback.selectionClick());
    if (_still) {
      _up.value = 1;
      _wave.value = 1;
      return;
    }
    unawaited(_up.animateTo(1, duration: const Duration(milliseconds: 340), curve: Tk.ease));
    unawaited(_wave.forward(from: 0));
  }

  /// Away; for the keyboard ([typing]), once that has come up over it.
  void _fall() {
    final typing = _typing, swap = _tools.swap;
    _typing = false;
    _tools.swap = false;
    if (_still) {
      _up.value = 0;
      return;
    }
    unawaited(
      typing
          ? _up.animateBack(0, duration: const Duration(milliseconds: 620), curve: const Interval(0.55, 1, curve: Tk.ease))
          : swap
          // Attach comes in its place: the one leaves as the other comes.
          ? _up.animateBack(0, duration: const Duration(milliseconds: 340), curve: Tk.ease)
          : _up.animateBack(0, duration: const Duration(milliseconds: 240), curve: Curves.easeOutCubic),
    );
  }

  bool _typing = false;

  /// The caret went into the message box: the keyboard takes its place.
  void typing() {
    if (!_open) return;
    _typing = true;
    _tools.close();
  }

  void _readTopics() {
    _topicsFailed = false;
    unawaited(
      catalogueOf(widget.auth).then((_) {
        if (mounted) setState(() {});
      }, onError: (Object _) {
        if (mounted) setState(() => _topicsFailed = true);
      }),
    );
  }

  void _openTopic(ChatTopic? t) {
    unawaited(HapticFeedback.selectionClick());
    if (t != null) {
      setState(() => _topic = t);
      _still ? _in.value = 1 : unawaited(_in.animateTo(1, curve: Tk.ease));
    } else if (_still) {
      setState(() => _topic = null);
      _in.value = 0;
    } else {
      unawaited(
        _in.animateBack(0, duration: const Duration(milliseconds: 240), curve: Curves.easeOutCubic).then((_) {
          if (mounted && _in.value == 0) setState(() => _topic = null);
        }),
      );
    }
  }

  // --- what it shows ---

  static List<List<TrayItem>> _paged(List<TrayItem> all) => [
    for (var i = 0; i < math.max(1, all.length); i += _onPage) all.skip(i).take(_onPage).toList(),
  ];

  List<_Tab> _made() {
    final trade = widget.of.trade != null;
    final built = trade ? const <TrayItem>[] : widget.of.built(first: _recent);
    final yours = trade ? const <TrayItem>[] : widget.of.yours(first: _recent);
    final buying = trade ? widget.of.side(buying: true) : const <TrayItem>[];
    final selling = trade ? widget.of.side(buying: false) : const <TrayItem>[];
    final topics = catalogueRead(widget.auth);
    return [
      if (widget.of.apps.isNotEmpty) (kind: 5, name: 'Your apps', pages: _paged(widget.of.apps)),
      if (built.isNotEmpty) (kind: 0, name: 'Tools', pages: _paged(built)),
      if (yours.isNotEmpty) (kind: 1, name: 'Yours', pages: _paged(yours)),
      if (buying.isNotEmpty) (kind: 3, name: 'Buying', pages: _paged(buying)),
      if (selling.isNotEmpty) (kind: 4, name: 'Selling', pages: _paged(selling)),
      (
        kind: 2,
        name: 'Ask Taskiem',
        pages: _paged([
          for (final x in topics ?? const <ChatTopic>[])
            TrayItem(key: 'topic:${x.id}', title: x.name, icon: _topicIcons[x.id] ?? menuIcon(x.icon), colour: _ask, onTap: () => _openTopic(x)),
        ]),
      ),
    ];
  }

  /// The first page of a tab, among all of them.
  int _start(int kind) {
    var n = 0;
    for (final x in _tabs) {
      if (x.kind == kind) return n;
      n += x.pages.length;
    }
    return 0;
  }

  (int, int) _placeOf(int page) {
    var n = page;
    for (final x in _tabs) {
      if (n < x.pages.length) return (x.kind, n);
      n -= x.pages.length;
    }
    return (_tabs.last.kind, _tabs.last.pages.length - 1);
  }

  bool _going = false;

  void _turned(int page) {
    final to = _placeOf(page);
    if (to == _at) return;
    _at = to;
    if (!_going) unawaited(HapticFeedback.selectionClick());
    _tools.showMenu(to.$1 == 2);
  }

  Future<void> _go(int kind) async {
    if (!_pages.hasClients) return;
    unawaited(HapticFeedback.selectionClick());
    final to = _start(kind);
    if (_still) return _pages.jumpToPage(to);
    _going = true;
    await _pages.animateToPage(to, duration: const Duration(milliseconds: 360), curve: Tk.ease);
    _going = false;
  }

  /// Something came before the page shown (Yours, read just now): the same
  /// page still.
  void _hold() {
    if (!_pages.hasClients || !_pages.position.haveDimensions || _pages.position.isScrollingNotifier.value) return;
    final tab = _tabs.where((x) => x.kind == _at.$1).firstOrNull;
    final want = tab == null ? 0 : _start(_at.$1) + math.min<int>(_at.$2, tab.pages.length - 1);
    if (_pages.page?.round() == want) return;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && _pages.hasClients) _pages.jumpToPage(want);
    });
  }

  double get _page => _pages.hasClients && _pages.position.haveDimensions ? (_pages.page ?? 0) : _pages.initialPage.toDouble();

  // --- drawn ---

  @override
  Widget build(BuildContext context) {
    final pad = MediaQuery.paddingOf(context).bottom;
    _keys = KeyboardRoom.heightOf(context);
    final scale = MediaQuery.textScalerOf(context);
    final safe = MediaQuery.viewPaddingOf(context).bottom;
    // Two rows, the dots, the words, and the phone's own bar under them.
    final row = _rowHeight(scale);
    final foot = 40 + scale.scale(13.5) * 1.3 + math.max(12.0, safe);
    // In a business's chat, the line of what is owed too: the second row
    // under it has names of one line.
    final line = widget.of.trade?.onStatement == null ? 0.0 : _owedHeight(scale) - scale.scale(12.5) * 1.2;
    final want = 14 + math.max(0, line) + 2 * row + 4 + foot;
    // Never more than a little over half the screen: its pages scroll then.
    final screen = MediaQuery.sizeOf(context).height;
    _height = math.min(want, math.max(220, screen * 0.56)).roundToDouble();
    final away = !_open && _up.value == 0 && !_up.isAnimating;
    if (!away) {
      _tabs = _made();
      _hold();
    }
    return PopScope(
      // The phone's back: the choices, then the tray, then the chat. (On an
      // iPhone back is a swipe from the side, which leaves the chat.)
      canPop: !_open || defaultTargetPlatform != TargetPlatform.android,
      onPopInvokedWithResult: (popped, _) {
        if (popped) return;
        _topic != null ? _openTopic(null) : _tools.close();
      },
      child: TrayRoom(up: _up, open: _open, height: _height, keys: _keys, bar: pad, child: _tray(context, foot)),
    );
  }

  void _pull(DragUpdateDetails d) {
    _dragging = true;
    _up.value = (_up.value - d.delta.dy / _height).clamp(0.0, 1.0);
  }

  void _letGo(double speed) {
    if (!_dragging) return;
    _dragging = false;
    if (speed > 500 || (_up.value < 0.7 && speed > -300)) {
      _tools.close();
    } else {
      unawaited(_up.animateTo(1, duration: const Duration(milliseconds: 260), curve: Tk.ease));
    }
  }

  Widget _tray(BuildContext context, double foot) {
    final l = TkTrayLook.of(context);
    if (_tabs.isEmpty) return ColoredBox(color: l.ground);
    final pages = [for (final x in _tabs) for (final p in x.pages) (x.kind, p)];
    final topic = _topic;
    return Semantics(
      container: true,
      label: 'Tools',
      explicitChildNodes: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        excludeFromSemantics: true,
        onVerticalDragUpdate: _pull,
        onVerticalDragEnd: (d) => _letGo(d.velocity.pixelsPerSecond.dy),
        onVerticalDragCancel: () => _letGo(0),
        child: ColoredBox(
          color: l.ground,
          child: Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 480),
              child: Stack(
                fit: StackFit.expand,
                children: [
                  _Slide(
                    of: _in,
                    away: true,
                    child: Column(
                      children: [
                        Expanded(
                          child: PageView.builder(
                            controller: _pages,
                            onPageChanged: _turned,
                            itemCount: pages.length,
                            itemBuilder: (context, i) => _pageOf(context, i, pages[i].$1, pages[i].$2),
                          ),
                        ),
                        SizedBox(height: foot, child: _foot(context)),
                      ],
                    ),
                  ),
                  if (topic != null) _Slide(of: _in, child: _choices(context, topic)),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _pageOf(BuildContext context, int i, int kind, List<TrayItem> items) {
    final t = TkTheme.tokens(context);
    if (kind == 2 && items.isEmpty) {
      if (!_topicsFailed) return const SizedBox.expand();
      return Center(
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Flexible(child: Text('This did not load.', style: tkText(size: 14, color: t.muted))),
            TapArea(
              child: Semantics(
                button: true,
                child: TkPress(
                  onTap: () => setState(_readTopics),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 14),
                    child: Text('Try again', style: tkText(size: 14, weight: 600, color: TkLook.of(context).accent)),
                  ),
                ),
              ),
            ),
          ],
        ),
      );
    }
    final row = _rowHeight(MediaQuery.textScalerOf(context));
    final wide = (math.min(480.0, MediaQuery.sizeOf(context).width) - 28) / _across - 6;
    final sizes = trayNameSizes(context, items, wide);
    final statement = kind == 3 || kind == 4 ? widget.of.trade?.onStatement : null;
    return SingleChildScrollView(
      padding: EdgeInsets.fromLTRB(14, statement == null ? 15 : 3, 14, 0),
      clipBehavior: Clip.none,
      physics: const ClampingScrollPhysics(),
      child: Column(
        children: [
          if (statement != null) _Owed(tools: _tools, buying: kind == 3, onTap: statement),
          for (var r = 0; r * _across < items.length; r++)
            // Each row the same height, whether its names take one line or two.
            ConstrainedBox(
              constraints: BoxConstraints(minHeight: row),
              child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                for (var c = 0; c < _across; c++)
                  Expanded(
                    child: r * _across + c >= items.length ? const SizedBox.shrink() : _moving(i, r, c, items[r * _across + c], sizes[r * _across + c]),
                  ),
              ],
            ),
            ),
          // A few apps leave the page half empty: what can be asked of them.
          if (kind == 5 && items.length <= _across) ..._asks(context, i),
        ],
      ),
    );
  }

  /// A tile in its place: rising into it as the tray opens, a wave from the
  /// top left, and following the swipe a little apart from its neighbours.
  /// Two beside each other, one under the other in large text.
  List<Widget> _asks(BuildContext context, int page) {
    final asks = widget.of.asks, two = MediaQuery.textScalerOf(context).scale(10) <= 12.5;
    Widget one(int n) => Expanded(child: n < asks.length ? _arriving(page, 1, n + 2, two ? n % 2 * 2 : 0, KeyedSubtree(key: ValueKey(asks[n].key), child: _Ask(asks[n]))) : const SizedBox.shrink());
    return [
      for (var n = 0; n < asks.length; n += two ? 2 : 1)
        Padding(
          padding: EdgeInsets.only(top: n == 0 ? 2 : 0),
          child: Row(children: [one(n), if (two) ...[const SizedBox(width: 8), one(n + 1)]]),
        ),
    ];
  }

  Widget _moving(int page, int r, int c, TrayItem x, double nameSize) {
    final start = (20 + (c + r * 1.5) * 26) / 640;
    final pop = Interval((start + 200 / 640).clamp(0.0, 0.7), 1, curve: Tk.springBounce);
    return KeyedSubtree(key: ValueKey(x.key), child: _arriving(page, r, c + 0.0, c, TrayTile(item: x, nameSize: nameSize, pop: _wave.drive(CurveTween(curve: pop)))));
  }

  /// [child] coming up into its place, the [turn]th of row [r], and moving
  /// with the page as column [c].
  Widget _arriving(int page, int r, num turn, int c, Widget child) {
    final start = (20 + (turn + r * 1.5) * 26) / 640;
    final rise = Interval(start, start + 330 / 640, curve: const Cubic(0.2, 0.9, 0.25, 1.12));
    final fade = Interval(start, start + 200 / 640, curve: Curves.easeOut);
    return AnimatedBuilder(
      animation: Listenable.merge([_wave, _pages]),
      child: child,
      builder: (context, child) {
        final v = rise.transform(_wave.value);
        final from = (page - _page).clamp(-1.0, 1.0);
        final lag = _still ? 0.0 : from * (6 + 9 * (from > 0 ? c : _across - 1 - c));
        final size = (0.84 + 0.16 * v) * (1 - 0.07 * from.abs());
        return Opacity(
          opacity: fade.transform(_wave.value),
          alwaysIncludeSemantics: true,
          child: Transform(
            alignment: Alignment.center,
            transform: Matrix4.translationValues(lag, 16 * (1 - v), 0)..scaleByDouble(size, size, 1, 1),
            child: child,
          ),
        );
      },
    );
  }

  Widget _foot(BuildContext context) => AnimatedBuilder(
    animation: _pages,
    builder: (context, _) => Column(
      children: [
        SizedBox(height: 10, child: _Dots(tabs: _tabs, page: _page)),
        const SizedBox(height: 14),
        _Words(tabs: _tabs, page: _page, onPick: _go),
      ],
    ),
  );

  Widget _choices(BuildContext context, ChatTopic topic) {
    final t = TkTheme.tokens(context);
    return SingleChildScrollView(
      key: ValueKey('topic:${topic.id}'),
      padding: EdgeInsets.fromLTRB(14, 8, 14, 12 + MediaQuery.viewPaddingOf(context).bottom),
      physics: const ClampingScrollPhysics(),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Semantics(
            button: true,
            header: true,
            label: '${topic.name}. Back to all topics',
            onTap: () => _openTopic(null),
            excludeSemantics: true,
            child: TkPress(
              said: false,
              onTap: () => _openTopic(null),
              child: Container(
                constraints: const BoxConstraints(minHeight: 48),
                padding: const EdgeInsets.symmetric(horizontal: 4),
                child: Row(
                  children: [
                    TkIcon('back', size: 22, stroke: 2, color: t.text),
                    const SizedBox(width: 11),
                    Expanded(child: Text(topic.name, style: tkText(size: 16, weight: 600, color: t.text))),
                  ],
                ),
              ),
            ),
          ),
          widget.topic(context, topic, _tools.close),
        ],
      ),
    );
  }
}

/// What a tray under the message box takes of the screen: nothing while it
/// is away (only the phone's own [bar]), else up from the bottom as [up]
/// goes, or uncovered by the keyboard ([keys] of it still there) as that
/// goes. [kept]: the [bar]'s room is another's under it (Attach's, over the
/// Tools tray): it is drawn over, not taken twice.
class TrayRoom extends StatelessWidget {
  const TrayRoom({super.key, required this.up, required this.open, required this.height, required this.keys, required this.bar, this.kept = false, required this.child});
  final Animation<double> up;
  final bool open, kept;
  final double height, keys, bar;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final under = kept ? bar : 0.0;
    return AnimatedBuilder(
      animation: up,
      child: RepaintBoundary(child: child),
      builder: (context, child) {
        if (!open && up.value == 0) return SizedBox(height: bar - under, width: double.infinity);
        final seen = math.max(0.0, height * up.value - keys);
        final room = math.max(bar, seen);
        return SizedBox(
          height: room - under,
          width: double.infinity,
          child: ClipRect(
            clipper: _Lower(under),
            child: OverflowBox(
              alignment: Alignment.topCenter,
              minHeight: height,
              maxHeight: height,
              child: Transform.translate(
                offset: Offset(0, room - seen),
                child: IgnorePointer(ignoring: !open, child: ExcludeSemantics(excluding: !open, child: child)),
              ),
            ),
          ),
        );
      },
    );
  }
}

class _Lower extends CustomClipper<Rect> {
  const _Lower(this.by);
  final double by;
  @override
  Rect getClip(Size size) => Rect.fromLTRB(0, 0, size.width, size.height + by);
  @override
  bool shouldReclip(_Lower old) => old.by != by;
}

/// The tiles, and a topic's choices over them: the one goes a little to the
/// side and fades as the other comes from there.
class _Slide extends StatelessWidget {
  const _Slide({required this.of, this.away = false, required this.child});
  final Animation<double> of;
  final bool away;
  final Widget child;

  @override
  Widget build(BuildContext context) => AnimatedBuilder(
    animation: of,
    child: child,
    builder: (context, child) {
      final v = away ? 1 - of.value : of.value;
      return Offstage(
        // Gone, it is not drawn, and holds its place for the way back.
        offstage: v == 0,
        child: IgnorePointer(
          ignoring: v < 0.5,
          child: ExcludeSemantics(
            excluding: v < 0.5,
            child: Opacity(
              // One gone before the other is there: never two lists at once.
              opacity: ((v - 0.4) / 0.6).clamp(0.0, 1.0),
              child: Transform.translate(offset: Offset((away ? -28 : 40) * (1 - v), 0), child: child),
            ),
          ),
        ),
      );
    },
  );
}

const trayTileSide = 60.0;

/// The line of what is owed, and the room under it.
double _owedHeight(TextScaler s) => math.max(48.0, s.scale(14) * 1.3 + 14) + 3;

/// In a business's chat, over the tools: "You owe ₦450,000" under Buying,
/// "They owe you ₦61,500" under Selling, and Statement; pressed, that opens.
/// What is past its day is in the statement, and the count on Bills or
/// Invoices.
class _Owed extends StatelessWidget {
  const _Owed({required this.tools, required this.buying, required this.onTap});
  final ToolsController tools;
  final bool buying;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final accent = TkLook.of(context).accent;
    final o = tools.owed(buying: buying);
    final who = buying ? 'You owe' : 'They owe you';
    final owing = o != null && o.kobo > 0;
    final words = o == null
        // Not read: the line still opens the statement, which says why.
        ? (tools.owedFailed ? 'What is owed each way' : '')
        : (owing ? '$who ${naira(o.kobo)}' : '$who nothing');
    TextStyle plain(double size) => tkText(size: size, lineHeight: 1.3, color: t.muted);
    TextStyle link(double size) => tkText(size: size, weight: 600, lineHeight: 1.3, color: accent);
    TextSpan line(double size, String figure) => owing
        ? TextSpan(text: '$who ', style: plain(size), children: [TextSpan(text: figure, style: tkText(size: size, weight: 700, lineHeight: 1.3, color: t.text))])
        : TextSpan(text: words, style: plain(size));
    double wide(TextSpan x) {
      final p = TextPainter(text: x, textDirection: TextDirection.ltr, textScaler: MediaQuery.textScalerOf(context))..layout();
      final w = p.width;
      p.dispose();
      return w.ceilToDouble();
    }

    return Semantics(
      button: true,
      label: ['Statement', if (words.isNotEmpty) words, if (o != null && o.overdue > 0) '${naira(o.overdue)} overdue'].join(', '),
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        said: false,
        onTap: onTap,
        child: Container(
          height: _owedHeight(MediaQuery.textScalerOf(context)) - 3,
          margin: const EdgeInsets.only(bottom: 3),
          padding: const EdgeInsets.only(left: 5, right: 2),
          child: LayoutBuilder(
            builder: (context, box) {
              // One line, both ends of it one size: a total too long for it
              // is short (the statement has it whole), then all a little
              // smaller, at the phone's large text.
              const apart = 12.0 + 3 + 16;
              final room = box.maxWidth - apart - 1;
              var figure = owing ? naira(o.kobo) : '';
              double whole(double size) => wide(line(size, figure)) + wide(TextSpan(text: 'Statement', style: link(size)));
              if (owing && whole(14) > room) figure = nairaShort(o.kobo);
              var size = 14.0;
              while (size > 7 && whole(size) > room) {
                size -= 0.5;
              }
              return Row(
                children: [
                  Expanded(
                    child: AnimatedSwitcher(
                      duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 220),
                      layoutBuilder: (now, before) => Stack(alignment: Alignment.centerLeft, children: [...before, ?now]),
                      child: Text.rich(line(size, figure), key: ValueKey(words), maxLines: 1, softWrap: false),
                    ),
                  ),
                  const SizedBox(width: 12),
                  Text('Statement', maxLines: 1, softWrap: false, style: link(size)),
                  const SizedBox(width: 3),
                  TkIcon('chevron', size: 16, stroke: 2.2, color: accent),
                ],
              );
            },
          ),
        ),
      ),
    );
  }
}

/// A tile and two lines of its name, clear of the count over the tile below.
double _rowHeight(TextScaler s) => trayTileSide + 7 + 2 * s.scale(12.5) * 1.2 + 9;

/// The size a name is drawn at under a tile: 12.5, or a little smaller
/// where, at the phone's large text, a word of it is wider than the tile's
/// room or it needs a third line. Never cut.
double _fitted(BuildContext context, String name, double width) {
  final p = TextPainter(textDirection: TextDirection.ltr, textScaler: MediaQuery.textScalerOf(context), maxLines: 2);
  var size = 12.5;
  bool fits() {
    final style = tkText(size: size, weight: 500, lineHeight: 1.2);
    for (final w in name.split(' ')) {
      p.text = TextSpan(text: w, style: style);
      p.layout();
      if (p.width > width - 1) return false;
    }
    p.text = TextSpan(text: name, style: style);
    p.layout(maxWidth: width);
    return !p.didExceedMaxLines;
  }

  while (size > 6 && !fits()) {
    size -= 0.5;
  }
  p.dispose();
  return size;
}

/// One size for the names side by side, unless one long word would make them
/// all small: that one alone is then smaller.
List<double> trayNameSizes(BuildContext context, List<TrayItem> items, double width) {
  final each = [for (final x in items) _fitted(context, x.title, width)];
  final all = math.max(11.0, each.fold(12.5, math.min<double>));
  return [for (final e in each) math.min(e, all)];
}

/// One thing to ask an app at once: its icon, its words and whose it is.
class _Ask extends StatelessWidget {
  const _Ask(this.item);
  final TrayItem item;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      button: true,
      label: '${item.title}, ${item.said}',
      onTap: item.onTap,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.97,
        onTap: item.onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 8),
          child: Row(
            children: [
              TkIcon(item.icon, size: 23, stroke: 1.75, tint: true, color: item.colour(TkTrayLook.of(context))),
              const SizedBox(width: 11),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(item.title, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 14.5, weight: 560, lineHeight: 1.3, color: t.text)),
                    Text(item.said, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 12.5, lineHeight: 1.3, color: t.muted)),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// A tool: its icon in its colour on a white square, its name under it, and
/// how many need a look at its corner.
class TrayTile extends StatelessWidget {
  const TrayTile({super.key, required this.item, required this.pop, required this.nameSize, this.side = trayTileSide});
  final TrayItem item;
  final double nameSize;

  /// The count, coming after its tile.
  final Animation<double> pop;
  final double side;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final l = TkTrayLook.of(context);
    final small = side < trayTileSide;
    final mark = item.failed ? '!' : item.count;
    void press() {
      final box = context.findRenderObject();
      if (item.tools != null && box is RenderBox && box.hasSize) {
        item.tools!.pressed = box.localToGlobal(Offset((box.size.width - side) / 2, 0)) & Size.square(side);
      }
      item.onTap();
    }

    return Semantics(
      button: true,
      label: [item.title, if (item.said.isNotEmpty) item.said].join(', '),
      onTap: press,
      excludeSemantics: true,
      child: _Squeeze(
        onTap: press,
        builder: (squeeze) => Padding(
          padding: const EdgeInsets.fromLTRB(3, 0, 3, 0),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              ScaleTransition(
                scale: squeeze,
                child: Stack(
                  clipBehavior: Clip.none,
                  children: [
                    if (item.mark case final mark?) mark(side) else Container(
                      width: side,
                      height: side,
                      decoration: BoxDecoration(
                        color: l.tile,
                        borderRadius: BorderRadius.circular(side * 0.32),
                        boxShadow: const [BoxShadow(color: Color(0x0F14281E), offset: Offset(0, 1), blurRadius: 1)],
                      ),
                      alignment: Alignment.center,
                      child: TkIcon(item.icon, size: small ? 25 : 28, stroke: 1.75, tint: true, color: item.colour(l)),
                    ),
                    Positioned(
                      top: -6,
                      right: -6,
                      child: ScaleTransition(
                        scale: pop,
                        child: _Count(words: mark, quiet: item.failed),
                      ),
                    ),
                  ],
                ),
              ),
              SizedBox(height: small ? 6 : 7),
              Text(
                item.title,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                textAlign: TextAlign.center,
                style: tkText(size: nameSize, weight: 500, lineHeight: 1.2, color: t.text),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// The count at a tile's corner: it pops as it comes, rolls to a new number,
/// and shrinks away when nothing is left to look at.
class _Count extends StatelessWidget {
  const _Count({required this.words, required this.quiet});
  final String words;
  final bool quiet;

  @override
  Widget build(BuildContext context) {
    final l = TkTrayLook.of(context);
    final still = tkStill(context);
    return AnimatedSwitcher(
      duration: still ? Duration.zero : const Duration(milliseconds: 320),
      reverseDuration: still ? Duration.zero : const Duration(milliseconds: 140),
      switchInCurve: Tk.springBounce,
      switchOutCurve: Curves.easeIn,
      transitionBuilder: (child, a) => ScaleTransition(scale: a, child: child),
      child: words.isEmpty
          ? const SizedBox(key: ValueKey(''), width: 18, height: 18)
          : Container(
              key: ValueKey(words),
              constraints: const BoxConstraints(minWidth: 18, minHeight: 18),
              padding: const EdgeInsets.symmetric(horizontal: 5),
              decoration: BoxDecoration(color: quiet ? l.quiet : l.count, borderRadius: BorderRadius.circular(9)),
              child: Center(
                widthFactor: 1,
                heightFactor: 1,
                child: Text(
                  words,
                  maxLines: 1,
                  // A mark, not words to read: it keeps its size.
                  textScaler: TextScaler.noScaling,
                  style: tkText(size: 11, weight: 700, lineHeight: 18 / 11, color: quiet ? l.quietInk : l.countInk),
                ),
              ),
            ),
    );
  }
}

/// Pressed, it gives under the finger; let go, it springs back.
class _Squeeze extends StatefulWidget {
  const _Squeeze({required this.onTap, required this.builder});
  final VoidCallback onTap;
  final Widget Function(Animation<double> scale) builder;

  @override
  State<_Squeeze> createState() => _SqueezeState();
}

class _SqueezeState extends State<_Squeeze> with SingleTickerProviderStateMixin {
  late final _a = AnimationController(vsync: this, value: 1, lowerBound: 0.8, upperBound: 1.1);

  @override
  void dispose() {
    _a.dispose();
    super.dispose();
  }

  void _down() {
    if (!tkStill(context)) unawaited(_a.animateTo(0.88, duration: Tk.tPress, curve: Tk.easeOut));
  }

  void _back() {
    if (!tkStill(context)) unawaited(_a.animateTo(1, duration: const Duration(milliseconds: 320), curve: Tk.springBounce));
  }

  @override
  Widget build(BuildContext context) => GestureDetector(
    behavior: HitTestBehavior.opaque,
    excludeFromSemantics: true,
    onTapDown: (_) => _down(),
    onTapUp: (_) => _back(),
    onTapCancel: _back,
    onTap: widget.onTap,
    child: widget.builder(_a),
  );
}

/// Where [page] is among the tabs: the tab, how far on to the next (0 to 1),
/// and how far through its own pages.
(int tab, double on, double inside) _among(List<_Tab> tabs, double page) {
  var first = 0;
  for (var i = 0; i < tabs.length; i++) {
    final last = first + tabs[i].pages.length - 1;
    if (page <= last || i == tabs.length - 1) return (i, 0, (page - first).clamp(0.0, (last - first).toDouble()));
    if (page < last + 1) return (i, page - last, (last - first).toDouble());
    first = last + 1;
  }
  return (0, 0, 0);
}

/// The dots of a tab with more than one page: the chosen one long, its
/// length passing to the next as the page is swiped.
class _Dots extends StatelessWidget {
  const _Dots({required this.tabs, required this.page});
  final List<_Tab> tabs;
  final double page;

  @override
  Widget build(BuildContext context) {
    final l = TkTrayLook.of(context);
    final (tab, on, inside) = _among(tabs, page);
    final near = on < 0.5 ? tab : tab + 1;
    final n = tabs[near].pages.length;
    if (n < 2) return const SizedBox.shrink();
    final at = near == tab ? inside : 0.0;
    return Semantics(
      label: 'Page ${at.round() + 1} of $n',
      child: Opacity(
        opacity: (1 - 2 * math.min<double>(on, 1 - on)).clamp(0.0, 1.0),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            for (var i = 0; i < n; i++)
              Builder(
                builder: (context) {
                  final lit = (1 - (i - at).abs()).clamp(0.0, 1.0);
                  return Container(
                    width: 6 + 8 * lit,
                    height: 6,
                    margin: const EdgeInsets.symmetric(horizontal: 3),
                    decoration: BoxDecoration(color: Color.lerp(l.dot, l.dotOn, lit), borderRadius: BorderRadius.circular(3)),
                  );
                },
              ),
          ],
        ),
      ),
    );
  }
}

/// Tools, Yours, Ask Taskiem (Buying, Selling, Ask Taskiem): the pill slides under the words with the
/// swipe, stretching a little on its way.
class _Words extends StatelessWidget {
  const _Words({required this.tabs, required this.page, required this.onPick});
  final List<_Tab> tabs;
  final double page;
  final ValueChanged<int> onPick;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final l = TkTrayLook.of(context);
    final scaler = MediaQuery.textScalerOf(context);
    final style = tkText(size: 13.5, weight: 600, lineHeight: 1.3, color: t.text);
    double wide(String s) {
      final p = TextPainter(text: TextSpan(text: s, style: style), textDirection: TextDirection.ltr, textScaler: scaler)..layout();
      final w = p.width;
      p.dispose();
      return w.ceilToDouble() + 28;
    }

    final widths = [for (final x in tabs) wide(x.name)];
    final starts = <double>[];
    var all = 0.0;
    for (final w in widths) {
      starts.add(all);
      all += w + 4;
    }
    all -= 4;
    final (tab, on, _) = _among(tabs, page);
    final next = math.min(tab + 1, tabs.length - 1);
    final e = Curves.easeInOut.transform(on);
    final stretch = 10 * math.sin(math.pi * on);
    final left = lerpDouble(starts[tab], starts[next], e)! - stretch / 2;
    final width = lerpDouble(widths[tab], widths[next], e)! + stretch;
    // Large words are made smaller to fit: what a finger presses is not.
    final fit = math.min(1.0, (MediaQuery.sizeOf(context).width - 28) / all);
    final plain = (scaler.scale(13.5) * 1.3 + 14).ceilToDouble();
    final high = fit < 1 ? math.max(plain, (tapMin / fit).ceilToDouble()) : plain;
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 14),
      child: FittedBox(
        fit: BoxFit.scaleDown,
        child: SizedBox(
          width: all,
          height: high,
          child: Stack(
            clipBehavior: Clip.none,
            children: [
              Positioned(
                left: left,
                width: width,
                top: 0,
                bottom: 0,
                child: DecoratedBox(decoration: BoxDecoration(color: l.pill, borderRadius: BorderRadius.circular(high / 2))),
              ),
              for (final (i, x) in tabs.indexed)
                Positioned(
                  left: starts[i],
                  width: widths[i],
                  top: 0,
                  bottom: 0,
                  child: TapArea(
                    child: Semantics(
                      button: true,
                      selected: (i == tab ? 1 - on : (i == next ? on : 0)) > 0.5,
                      label: x.name,
                      onTap: () => onPick(x.kind),
                      excludeSemantics: true,
                      child: TkPress(
                        onTap: () => onPick(x.kind),
                        child: Center(
                          child: Text(
                            x.name,
                            maxLines: 1,
                            softWrap: false,
                            style: style.copyWith(color: Color.lerp(t.muted, t.text, i == tab ? 1 - e : (i == next ? e : 0))),
                          ),
                        ),
                      ),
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

/// "/" and a word: what it finds, on a slip over the message box, the
/// keyboard still up; the chat behind it stays where it is.
class ToolsFind extends StatefulWidget {
  const ToolsFind({super.key, required this.of});
  final TrayTools of;

  @override
  State<ToolsFind> createState() => _ToolsFindState();
}

class _ToolsFindState extends State<ToolsFind> {
  @override
  void initState() {
    super.initState();
    widget.of.tools.addListener(_changed);
  }

  @override
  void dispose() {
    widget.of.tools.removeListener(_changed);
    super.dispose();
  }

  void _changed() {
    if (mounted) setState(() {});
  }

  @override
  Widget build(BuildContext context) {
    final c = widget.of.tools;
    if (!c.shown || !c.bySlash) return const OverBox(child: null);
    final q = c.query;
    final items = [...widget.of.built(q: q), ...widget.of.yours(q: q)];
    final scale = MediaQuery.textScalerOf(context).scale(10) / 10;
    // By the words in the message box.
    const left = boxWordsAt - 13;
    final room = MediaQuery.sizeOf(context).width - left - 10;
    return OverBox(left: left, width: math.min(room, 252 * math.max(1, scale)), child: _slip(context, q, items));
  }

  Widget _slip(BuildContext context, String q, List<TrayItem> items) {
    final t = TkTheme.tokens(context);
    final body = items.isEmpty
        ? Padding(
            padding: const EdgeInsets.fromLTRB(17, 13, 17, 13),
            child: Text('No tool called “$q”. Send sends it as a message.', style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
          )
        : SingleChildScrollView(
            primary: false,
            padding: const EdgeInsets.fromLTRB(17, 3, 17, 3),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final (i, x) in items.indexed)
                  TkIn.rise(key: ValueKey(x.key), index: i, child: _FindRow(item: x, line: i > 0)),
              ],
            ),
          );
    return TkIn(
      duration: const Duration(milliseconds: 240),
      curve: Tk.ease,
      dy: 12,
      scale: 0.98,
      alignment: Alignment.bottomLeft,
      child: Semantics(
        container: true,
        label: 'Tools',
        explicitChildNodes: true,
        child: OverPaper(
          child: tkStill(context) ? body : AnimatedSize(duration: const Duration(milliseconds: 200), curve: Tk.ease, alignment: Alignment.bottomCenter, child: body),
        ),
      ),
    );
  }
}

/// A tool "/" found: its icon, its name, and how many need a look.
class _FindRow extends StatefulWidget {
  const _FindRow({required this.item, required this.line});
  final TrayItem item;
  final bool line;

  @override
  State<_FindRow> createState() => _FindRowState();
}

class _FindRowState extends State<_FindRow> {
  /// It flies into the message box from its icon.
  final at = GlobalKey();

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final item = widget.item;
    void press() {
      final box = at.currentContext?.findRenderObject();
      if (item.tools != null && box is RenderBox && box.hasSize) item.tools!.pressed = (box.localToGlobal(Offset.zero) & box.size).inflate(8);
      item.onTap();
    }

    return Semantics(
      button: true,
      label: [item.title, if (item.said.isNotEmpty) item.said].join(', '),
      onTap: press,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.98,
        onTap: press,
        child: Container(
          constraints: const BoxConstraints(minHeight: 48),
          padding: const EdgeInsets.symmetric(vertical: 8),
          decoration: BoxDecoration(border: widget.line ? Border(top: BorderSide(color: TkPaperLook.of(context).rule)) : null),
          child: Row(
            children: [
              TkIcon(item.icon, key: at, size: 23, stroke: 1.75, tint: true, color: item.colour(TkTrayLook.of(context))),
              const SizedBox(width: 13),
              Expanded(child: Text(item.title, style: tkText(size: 15.5, weight: 570, lineHeight: 1.3, color: t.text))),
              const SizedBox(width: 8),
              _Count(words: item.failed ? '!' : item.count, quiet: item.failed),
            ],
          ),
        ),
      ),
    );
  }
}
