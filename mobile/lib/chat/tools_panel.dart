// What a chat's tools read (web/src/pages/ChatTools.tsx useToolRows,
// useScopeIds), and whether they are open: from the tools button, the tray
// under the message box; from "/" and a word as the whole message, a row
// over it (both drawn in tools_tray.dart). In a business's conversation
// they hold what is between us and them (business-chat-tools.md §3).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show MadeTool, PageSummary;
import '../api/transport.dart' show ApiError, Offline;
import '../theme/look.dart' show TkTrayLook;
import 'chats.dart';
import 'made_tools.dart';
import 'tag_box.dart' show putWords;
import 'tools.dart';

/// The pages a panel shows for what follows "/": the pinned ones with
/// nothing typed, else those whose name or title starts with it.
List<PageSummary> pagesMatching(List<PageSummary> pages, String q) {
  final w = q.trim().toLowerCase();
  if (w.isEmpty) return [for (final p in pages) if (p.pinned) p];
  return [for (final p in pages) if (p.name.startsWith(w) || p.title.toLowerCase().startsWith(w)) p];
}

/// A tile that does something instead of opening a tool's sheet (Make an
/// offer, Statement, Clock in).
typedef ExtraTile = ({String key, String title, String icon, String line, VoidCallback onPick});

/// A tool in the message box, highlighted: what is typed after it finds one
/// of its things ([tool]), or fills its form ([made]).
class HeldTool {
  const HeldTool({required this.key, required this.title, required this.icon, required this.colour, this.tool, this.made, this.from});
  final String key;
  final String title;
  final String icon;
  final Color Function(TkTrayLook) colour;
  final Tool? tool;
  final MadeTool? made;

  /// Its tile on the screen when it was pressed: it glides from there.
  final Rect? from;
}

const _failed = Object();

/// What the tray and the sheets read, and whether the tools are open.
class ToolsController extends ChangeNotifier {
  ToolsController({required this.chats, this.scope});

  final ChatsData chats;

  /// The linked business's conversation it is in (its link): its tools only.
  final String? scope;

  bool _open = false;
  String? _slash;

  /// On Ask Taskiem, the topics (menus-everywhere.md §4): the tray opens
  /// there again when it was used last.
  bool menuView = false;

  void showMenu(bool on) {
    if (menuView == on) return;
    menuView = on;
    _notify();
  }

  /// Open: from the button, or "/" and a word as the whole message. With
  /// the built-in tools off, the business's own tools still open it.
  bool get shown => _any && (_open || (_slash != null && (chats.chatTools || made.isNotEmpty || pages.isNotEmpty)));

  /// Open by its button, not by "/": the tray up.
  bool get opened => _any && _open && _slash == null;

  /// The tools button drawn on.
  bool get lit => opened;

  /// The person's apps are tiles here (You): the tray opens for them alone.
  bool apps = false;

  bool get _any => chats.chatTools || apps || made.isNotEmpty || pages.isNotEmpty;

  // --- the business's pages (pages G3), in Taskiem's conversation only ---

  /// The published pages the person may open; none until read.
  List<PageSummary> pages = const [];
  DateTime? _pagesAt;

  /// Reads the pages the person may open (GET /v1/pages), as loadMade.
  Future<void> loadPages({bool again = false}) async {
    if (scope != null) return;
    final at = _pagesAt;
    if (at != null && !(again && DateTime.now().difference(at) > fresh)) return;
    _pagesAt = DateTime.now();
    try {
      pages = [for (final p in (await chats.api.listPages()).pages) if (p.published) p];
    } on Object {
      // None shown.
    }
    _notify();
  }

  /// The pages a tile shows: the pinned ones, or those what follows "/"
  /// names (any the person may open).
  List<PageSummary> pagesHere([String? q]) => scope != null ? const [] : pagesMatching(pages, q ?? query);

  /// The page "/name" opens, exactly.
  PageSummary? pageCalled(String words) {
    final m = RegExp(r'^/([a-z][a-z0-9-]{1,23})$').firstMatch(words.trim().toLowerCase());
    return m == null || scope != null ? null : pages.where((p) => p.name == m.group(1)).firstOrNull;
  }

  // --- your tools (made tools M1), in Taskiem's conversation only ---

  /// The business's own tools the person may use; none until read.
  List<MadeTool> made = const [];
  DateTime? _madeAt;
  bool _readingMade = false;

  /// Reads the business's tools (GET /v1/tools); with [again], when read
  /// more than a few seconds ago. Not in a business's conversation.
  Future<void> loadMade({bool again = false}) async {
    if (scope != null || _readingMade || !can('run.start')) return;
    final at = _madeAt;
    if (at != null && !(again && DateTime.now().difference(at) > fresh)) return;
    _madeAt = DateTime.now();
    _readingMade = true;
    try {
      made = (await chats.api.listTools()).tools;
    } on Object {
      // None shown: the built-in tools stand without them.
    } finally {
      _readingMade = false;
    }
    _notify();
  }

  /// The business's tools matching what follows "/".
  List<MadeTool> madeHere([String? q]) => scope != null ? const [] : madeMatching(made, q ?? query);

  /// An owner switched a tool's "Always ask before it runs".
  void setAlwaysAsk(String command, bool on) {
    made = [
      for (final t in made) t.command == command ? MadeTool.fromJson({...t.toJson(), 'always_ask': on}) : t,
    ];
    _notify();
  }

  /// What follows "/", when it was typed.
  String get query => _slash ?? '';

  /// Opened by "/" typed (not the button): it shows the tools, never the
  /// menu, even when the menu was the view used last.
  bool get bySlash => _slash != null;

  /// The message box: its "/" and word are cleared (ChatComposer.tsx
  /// closeTools), and what was said to a tool goes back to it. Set by the
  /// screen whose box it is.
  TextEditingController? box;

  /// Attach's tray takes the tools' place now, not the chat: they go as
  /// that comes.
  bool swap = false;

  void toggle() {
    if (lit) return close();
    if (_slash != null) {
      _slash = null;
      box?.clear();
    }
    _open = true;
    notifyListeners();
  }

  /// Put away, by the button, a tap outside or a tool opened: a "/" and
  /// word typed for it goes too, or the panel would stay.
  void close() {
    if (!_open && _slash == null) return;
    _open = false;
    if (_slash != null) {
      _slash = null;
      box?.clear();
    }
    _notify();
  }

  // --- the tool in the message box (tool_in_box.dart) ---

  HeldTool? _held;

  /// The tool in the message box; null when the box is for messages.
  HeldTool? get held => _held;

  /// The words after it, apart from the message being written: that one is
  /// there again when the tool goes.
  late final TextEditingController find = TextEditingController()..addListener(_notify);

  /// Where the tile now pressed is, for the tool it may put in the box.
  Rect? pressed;

  /// Its short list, over the box: not while the tray is up.
  bool get finding => _held != null && !_open;

  void hold(HeldTool x) {
    pressed = null;
    _open = false;
    if (_slash != null) {
      _slash = null;
      box?.clear();
    }
    _putDown();
    _held = x;
    chats.prefs?.rememberTool(x.key);
    _notify();
  }

  /// The tool put away; [used]: its words did their work.
  void letGo({bool used = false}) {
    if (_held == null) return;
    _putDown(used: used);
    _notify();
  }

  /// A sentence said to one of the business's own is kept, as the message,
  /// when there is none, whichever way the tool goes.
  void _putDown({bool used = false}) {
    final said = used || _held?.made == null ? '' : find.text.trim();
    // The tool first: words put in the box while one is there send it away.
    _held = null;
    find.clear();
    final b = box;
    if (said.isNotEmpty && b != null && b.text.isEmpty) putWords(b, said);
  }

  bool _disposed = false;

  @override
  void dispose() {
    _disposed = true;
    find.dispose();
    super.dispose();
  }

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  /// The box's words: "/" and a word alone opens the panel filtered by it.
  void typed(String text) {
    final m = RegExp(r'^/(\S*)$').firstMatch(text);
    final q = m?.group(1);
    if (q == _slash) return;
    _slash = q;
    if (q != null) _open = false;
    _notify();
  }

  // --- the lists, shared by the panel and its sheets ---

  final _data = <String, Object?>{};

  /// When each was last asked for, and those being read now.
  final _readAt = <String, DateTime>{};
  final _reading = <String>{};
  Set<String>? _scopeIds;
  DateTime? _scopeAt;
  bool _readingScope = false;

  /// ChatTools.tsx useToolRows and useScopeIds: read again each time the
  /// panel or a sheet opens, after a few seconds, so a new order or a
  /// changed one shows; what was read shows meanwhile.
  static const fresh = Duration(seconds: 5);

  bool can(String perm) => perm.isEmpty || chats.auth.can(perm);
  List<String>? get roles => (chats.auth.me?.roles as List?)?.whereType<String>().toList();
  bool get delivers => chats.auth.me?.delivers ?? false;

  /// The tools this person may open here, matching [query].
  List<Tool> toolsHere([String? q]) => [
    if (chats.chatTools)
      for (final t in toolsFor(can, query: q ?? query, roles: roles, delivers: delivers))
        if (scope == null || businessTools.contains(t.key)) t,
  ];

  /// Reads each tool's list not read yet; with [again], those read more
  /// than a few seconds ago too (the panel or a sheet opened).
  void load(List<Tool> ts, {bool again = false}) {
    final now = DateTime.now();
    bool due(DateTime? at) => at == null || (again && now.difference(at) > fresh);
    for (final url in {for (final t in ts) t.url}) {
      if (_reading.contains(url) || !due(_readAt[url])) continue;
      _readAt[url] = now;
      unawaited(_read(url));
    }
    final owed = _statementUrl;
    if (owed != null && !_reading.contains(owed) && due(_readAt[owed])) {
      _readAt[owed] = now;
      unawaited(_read(owed));
    }
    if (scope != null && !_readingScope && due(_scopeAt)) {
      _scopeAt = now;
      unawaited(_readScope());
    }
  }

  Future<void> _read(String url) async {
    _reading.add(url);
    try {
      _data[url] = await chats.auth.transport.send('GET', url);
    } on ApiError {
      // A list read before stays; none, it says it could not be read.
      _data[url] = _data[url] ?? _failed;
    } on Offline {
      _data[url] = _data[url] ?? _failed;
    } finally {
      _reading.remove(url);
    }
    _notify();
  }

  Future<void> _readScope() async {
    _readingScope = true;
    try {
      final r = await chats.auth.transport.send('GET', '/v1/link-chats/${Uri.encodeComponent(scope!)}/refs');
      _scopeIds = {
        for (final x in ((r as Map?)?['refs'] as List?) ?? const [])
          if (x is Map && x['id'] is String) x['id'] as String,
      };
    } on Object {
      _scopeIds ??= {};
    } finally {
      _readingScope = false;
    }
    _notify();
  }

  /// Read again (Try again).
  void retry(Tool t) {
    _readAt.remove(t.url);
    _data.remove(t.url);
    _notify();
    load([t]);
  }

  /// Read again after a change, the list shown as it was meanwhile; in a
  /// business's conversation, what is between us too (a new order).
  void refresh(Tool t) {
    _readAt.remove(t.url);
    _readAt.remove(_statementUrl);
    _scopeAt = null;
    load([t]);
  }

  bool failed(Tool t) => identical(_data[t.url], _failed);

  /// A tool's rows, here (in a business's conversation, those with it);
  /// null while they are read.
  List<ToolRow>? rowsOf(Tool t) {
    if (!_data.containsKey(t.url) || failed(t)) return null;
    return _inScope(t.rows(_data[t.url]), t.key);
  }

  /// ChatTools.tsx inScope: in a business's conversation the tools of what
  /// is between us show only what is with that business (a row of it, or
  /// one its conversation's things name), and nothing until those are
  /// known; another tool's rows (our price lists, to share) all stay.
  List<ToolRow>? _inScope(List<ToolRow> rows, String key) {
    final s = scope;
    if (s == null) return rows;
    final strict = const ['purchases', 'orders', 'bills', 'invoices'].contains(key);
    if (strict && _scopeIds == null) return null;
    return [
      for (final r in rows)
        if (strict ? (r.link == s || _scopeIds!.contains(r.id)) : (r.link == null || r.link == s)) r,
    ];
  }

  // --- what is owed between us and the business (its statement) ---

  /// The statement of this conversation; null for one who may not read it.
  String? get _statementUrl => scope == null || !can('invoice.read') ? null : '/v1/links/${Uri.encodeComponent(scope!)}/statement';

  /// Whether what is owed may be shown here.
  bool get owes => _statementUrl != null;

  /// It could not be read.
  bool get owedFailed => identical(_data[_statementUrl], _failed);

  /// What we owe them ([buying]) or they owe us, and how much of it is past
  /// its day; null until read.
  ({int kobo, int overdue})? owed({required bool buying}) {
    final st = _data[_statementUrl];
    if (st is! Map) return null;
    final side = st[buying ? 'we_owe' : 'they_owe'];
    int of(String k) => side is Map && side[k] is num ? (side[k] as num).toInt() : 0;
    return (kobo: of('owed_kobo'), overdue: of('overdue_kobo'));
  }
}
