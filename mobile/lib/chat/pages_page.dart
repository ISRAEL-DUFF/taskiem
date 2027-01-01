// Pages (decision 0072, docs/pages.md; web/src/pages/Pages.tsx): a
// business's own screens, opened on a phone. The list of the pages this
// person may open, pinned first; and a page drawn from what the server
// worked out for them (GET /v1/pages/{name}/view): its filters, its
// figures (the main one on the top card), lists in their groups, tables
// as rows (put in a column's order from the part's Order button, among the
// columns the server says this person may order by), and a row's card in a
// sheet. Nothing here reads a table itself. A part over Taskiem's own
// orders or invoices is drawn the same way; a row of them opens the order
// or invoice, and a part this person may not see says so in its place.
// While the page is open it follows the page's live notices
// (GET /v1/pages/{name}/live): the parts named are read again, at most once
// in two seconds, a part put in an order or shown further keeping its
// order and reading its first rows again. Pull to refresh stays.
// A board (pages G4) shows its columns one under another, each card a row
// whose menu moves it to another column (the board's move tool opened
// filled in, as a page's button is: POST /v1/pages/{name}/act with to),
// opens it or presses its buttons; a chart is drawn natively from the
// server's figures (page_chart.dart).
// Making and changing pages is on the web.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show tkHint;
import '../kit/list.dart' show TkEmpty, TkSearchBox;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkWide, TkWrong, showTkOpenSheet;
import '../kit/open_pages.dart';
import '../kit/open_pay.dart' show TkPineCta, TkPineFigure, TkPineQuietCta, TkTaskRing;
import '../kit/open_settings.dart' show TkMiddleWords, TkNotLoaded, showTkPick;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkFormBody, TkLines, TkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show ApproveSheet;
import 'groups.dart' show askSure;
import 'invoices_page.dart' show openInvoice;
import 'made_tools.dart' show showMadeToolSheet;
import 'page_chart.dart' show PageChart;
import 'page_starters.dart' show openPageStarters;
import 'live.dart' show SseEvent, readSse;
import 'storefront_orders_page.dart' show openStorefrontOrder;
import 'words.dart' show CardTone, whenWords;

Future<void> _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Opens the Pages list.
Future<void> openPages(BuildContext context, Auth auth, {String backLabel = 'Back'}) => _push(context, PagesPage(auth: auth, backLabel: backLabel));

/// Opens one page.
Future<void> openPage(BuildContext context, Auth auth, String name, {String backLabel = 'Back'}) => _push(context, PageScreen(auth: auth, name: name, backLabel: backLabel));

/// A page's picture as one of the app's icons.
String pageIcon(String icon) => switch (icon) {
  'money' || 'invoices' => 'b-money',
  'orders' || 'box' => 'b-box',
  'members' => 'b-people',
  'clock' => 'b-clock',
  'check' => 'b-check',
  'bell' => 'b-bell',
  'place' => 'b-pin',
  'forms' || 'reports' => 'b-note',
  'store' => 'b-store',
  _ => 'b-table',
};

/// A part's tone as a card's.
CardTone pageTone(String? tone) => switch (tone) {
  'good' => CardTone.lime,
  'warn' => CardTone.warn,
  'bad' => CardTone.danger,
  _ => CardTone.plain,
};

/// A row's own state: amber is grey words (Open, Received: nothing to do
/// yet); red (overdue) and the page's other colours stay (the review, 22
/// December 2026).
CardTone rowStateTone(String? tone) => tone == 'warn' ? CardTone.plain : pageTone(tone);

/// A state's words with a capital, as any other at a row's end (Open).
String _cap(String s) => s.isEmpty ? s : s[0].toUpperCase() + s.substring(1);

/// How many rows, in words.
String rowsWord(int n) => n == 1 ? '1 row' : '$n rows';

/// A block's name and how many rows it holds ("Tickets · 4 rows").
String blockHead(PageBlock b) => '${b.title ?? ''}${b.error == null ? '${b.title == null ? '' : ' · '}${rowsWord(b.count ?? 0)}' : ''}';

/// The one block whose name goes under the page's title: the page's only
/// list or board (the review, 22 December 2026).
PageBlock? soleRowsBlock(List<PageBlock> blocks) {
  final rows = blocks.where((b) => b.type == 'board' || (b.type == 'list' && groupsNamed(b))).toList();
  return rows.length == 1 ? rows.single : null;
}

/// Whether a list's sections are headed by its groups' names (Open, Done),
/// so its own name is said over them: even when one group is left (a
/// filter chose it).
bool groupsNamed(PageBlock b) => groupedRows(b).any((g) => g.label.isNotEmpty);

/// A list's rows under their groups, in the server's order; empty groups
/// left out.
List<({String label, List<PageRow> rows})> groupedRows(PageBlock b) {
  final rows = b.rows ?? const <PageRow>[];
  final groups = b.groups;
  if (groups == null || groups.isEmpty) return [(label: '', rows: rows)];
  return [
    for (final g in groups)
      if (rows.any((r) => (r.group ?? '') == g.key)) (label: g.label, rows: rows.where((r) => (r.group ?? '') == g.key).toList()),
  ];
}

/// The columns of a table part this person may put its rows in order by
/// (the server's `sortable`: never a personal column for someone who may
/// not read the table).
List<PageBlockColumnsItem> sortableColumns(PageBlock b) => [for (final c in b.columns ?? const <PageBlockColumnsItem>[]) if (c.sortable) c];

/// The words of a table part's Order button: what it is in order by now.
String orderLabel(PageBlock b) {
  final o = b.order;
  if (o == null) return 'Order';
  final c = (b.columns ?? const <PageBlockColumnsItem>[]).where((c) => c.column == o.column).firstOrNull;
  return 'By ${c?.label ?? o.column}';
}

/// Which way a column's order goes, in words.
String orderWay(bool desc) => desc ? 'Z to A, largest or latest first' : 'A to Z, smallest or earliest first';

/// The record a row of Taskiem's own records opens: an order by its
/// reference, an invoice by its number (the web's addresses).
({String kind, String id})? recordLinkOf(String? link) {
  if (link == null) return null;
  final m = RegExp(r'^/(storefront/orders|invoices)/([^/]+)$').firstMatch(link);
  if (m == null) return null;
  try {
    return (kind: m[1] == 'invoices' ? 'invoice' : 'order', id: Uri.decodeComponent(m[2]!));
  } on FormatException {
    return null;
  }
}

/// "Worked out 3 minutes ago": when a tool worked a part out (pages G2).
String workedWords(DateTime? t, {DateTime? now}) {
  if (t == null) return '';
  final mins = (now ?? DateTime.now()).difference(t).inMinutes;
  if (mins < 1) return 'Worked out just now';
  if (mins == 1) return 'Worked out a minute ago';
  if (mins < 60) return 'Worked out $mins minutes ago';
  final hours = (mins / 60).round();
  return hours == 1 ? 'Worked out an hour ago' : 'Worked out $hours hours ago';
}

/// A figure's line under its number: why it is not there, its change, or
/// when a tool worked it out.
String? figureLine(PageBlock b) => b.working ?? b.error ?? b.change?.words ?? b.over ?? (b.workedAt == null ? null : workedWords(b.workedAt));

/// The filters param a page is drawn with: only those set.
String? filtersParam(Map<String, String> values) {
  final set = {for (final e in values.entries) if (e.value.isNotEmpty) e.key: e.value};
  return set.isEmpty ? null : jsonEncode(set);
}

// --- the list ---

class PagesPage extends StatefulWidget {
  const PagesPage({super.key, required this.auth, this.backLabel = 'Back'});
  final Auth auth;
  final String backLabel;

  @override
  State<PagesPage> createState() => _PagesPageState();
}

class _PagesPageState extends State<PagesPage> {
  PageList? _list;
  Object? _error;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listPages();
      if (mounted) setState(() => (_list = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  Widget _row(PageSummary p, bool editor) {
    final look = TkLook.of(context);
    final sub = [
      if (p.about.isNotEmpty) p.about,
      if (editor && !p.published) 'Not published yet',
      if (editor && p.published && p.hasDraft) 'Changes not published',
    ].join(' · ');
    return TkListRow(
      title: p.title,
      sub: sub,
      icon: pageIcon(p.icon),
      square: p.pinned ? look.teal : look.violet,
      trailing: const TkGoes(),
      semanticsLabel: '${p.title}${p.pinned ? ', pinned' : ''}${sub.isEmpty ? '' : ': $sub'}. Open',
      onTap: () => unawaited(openPage(context, widget.auth, p.name, backLabel: 'Back to Pages')),
    );
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _screen));

  Widget _screen(BuildContext context) {
    final look = TkLook.of(context);
    final list = _list;
    final pinned = list?.pages.where((p) => p.pinned).toList() ?? const <PageSummary>[];
    final rest = list?.pages.where((p) => !p.pinned).toList() ?? const <PageSummary>[];
    final editor = list?.canEdit == true;
    return TkPageScreen(
      title: 'Pages',
      titleSize: 30,
      backLabel: widget.backLabel,
      description: 'Screens your business makes for itself from its tables. Add one from a starter here; pages are changed on the web.',
      onRefresh: _load,
      children: [
        if (_error != null && list == null) TkNotLoaded('Your pages did not load', why: errorWords(_error!), onTry: _load),
        if (_error != null && list != null) TkWrong('Your pages did not load. ${errorWords(_error!)}'),
        if (list == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading your pages…'),
        if (list != null && list.pages.isEmpty)
          TkEmpty(
            mark: 'b-table',
            ring: true,
            title: 'No pages yet',
            line: editor ? 'Add one from a starter below, or make one on the web from a table.' : 'Pages your business shares with you show here.',
          ),
        if (pinned.isNotEmpty) TkSection(title: 'Pinned', inset: 56, children: [for (final p in pinned) _row(p, editor)]),
        if (rest.isNotEmpty) TkSection(title: pinned.isEmpty ? null : 'All pages', inset: 56, children: [for (final p in rest) _row(p, editor)]),
        if (editor && widget.auth.can('table.edit') && widget.auth.can('workflow.edit'))
          TkSection(
            title: 'Add a page',
            inset: 56,
            children: [
              TkListRow(
                title: 'From a starter',
                sub: 'Tickets desk, Expenses this month, Leave and more, each with its table and tools',
                subLines: 3,
                icon: 'b-plus',
                square: look.lime,
                trailing: const TkGoes(),
                onTap: () async {
                  await openPageStarters(context, widget.auth, backLabel: 'Back to Pages');
                  if (mounted) unawaited(_load());
                },
              ),
            ],
          ),
      ],
    );
  }
}

// --- a page ---

class PageScreen extends StatefulWidget {
  const PageScreen({super.key, required this.auth, required this.name, this.backLabel = 'Back', this.filters});
  final Auth auth;
  final String name;
  final String backLabel;

  /// The filters it opens with: those a link set (a Tell me message's page
  /// button, pages H5). The server refuses one the page does not have.
  final Map<String, String>? filters;

  @override
  State<PageScreen> createState() => _PageScreenState();
}

class _PageScreenState extends State<PageScreen> {
  PageDrawing? _page;

  /// The block whose name is under the page's title, not over its rows.
  String? get _subOf => _page == null ? null : _sole(_page!.blocks)?.id;

  /// The page's only list or board; or its only part under its figures, a
  /// list with nothing in it.
  static PageBlock? _sole(List<PageBlock> blocks) {
    final one = soleRowsBlock(blocks);
    if (one != null) return one;
    final rest = blocks.where((b) => b.type != 'figure' && b.type != 'buttons').toList();
    if (rest.length != 1 || !const {'list', 'table'}.contains(rest.single.type)) return null;
    final b = rest.single;
    return b.unavailable == null && b.broken == null && b.error == null && b.working == null && (b.rows ?? const []).isEmpty ? b : null;
  }
  Object? _error;
  final _values = <String, String>{};
  final _search = TextEditingController();
  Timer? _typing;
  // Each read's number: an answer to an older one (other filters) is let go.
  int _asked = 0;
  // Rows read with More, by part; a board's further cards, by part and column.
  final _more = <String, PageBlock>{};
  final _laneMore = <String, PageLane>{};
  String? _loadingMore;
  // Cells ticked in place and not yet read back, by part, row and column.
  final _ticked = <String, bool>{};
  final _ticking = <String>{};
  // The live notices: the parts named since the last read, and when it was.
  StreamSubscription<SseEvent>? _live;
  Timer? _liveRetry;
  Timer? _liveWait;
  final _liveIds = <String>{};
  bool _liveAll = false;
  bool _liveBusy = false;
  DateTime _liveLast = DateTime.fromMillisecondsSinceEpoch(0);
  bool _gone = false;
  // A part a tool is still working out: the page is read again in a moment.
  Timer? _again;
  int _tries = 0;

  void _working() {
    _again?.cancel();
    final p = _page;
    if (p == null || !p.blocks.any((b) => b.working != null) || _tries >= 10) {
      _tries = 0;
      return;
    }
    _tries++;
    _again = Timer(const Duration(seconds: 3), () => unawaited(_load()));
  }

  @override
  void initState() {
    super.initState();
    _values.addAll(widget.filters ?? const {});
    _search.addListener(_searched);
    unawaited(_load());
    unawaited(_liveOpen());
  }

  @override
  void dispose() {
    _gone = true;
    _typing?.cancel();
    _liveRetry?.cancel();
    _liveWait?.cancel();
    _again?.cancel();
    unawaited(_live?.cancel());
    _search.dispose();
    super.dispose();
  }

  // --- kept up to date ---

  Future<void> _liveOpen() async {
    try {
      final res = await widget.auth.transport.stream('/v1/pages/${Uri.encodeComponent(widget.name)}/live');
      if (_gone) {
        unawaited(res.stream.listen(null).cancel());
        return;
      }
      _live = readSse(res.stream).listen(_liveOn, onError: (Object _) => _liveDropped(), onDone: _liveDropped, cancelOnError: true);
    } on Object {
      // Offline, refused (too many open) or no such page: pull to refresh
      // as before, and it is tried again later.
      _liveDropped();
    }
  }

  void _liveDropped() {
    unawaited(_live?.cancel());
    _live = null;
    if (_gone) return;
    _liveRetry?.cancel();
    _liveRetry = Timer(const Duration(seconds: 30), () => unawaited(_liveOpen()));
  }

  void _liveOn(SseEvent e) {
    if (e.event == 'gone') {
      unawaited(_live?.cancel());
      _live = null;
      return;
    }
    if (e.event != 'changed') return;
    try {
      final d = jsonDecode(e.data) as Map<String, dynamic>;
      _liveIds.addAll([for (final b in (d['blocks'] as List? ?? const [])) '$b']);
      _liveAll = _liveAll || d['all'] == true;
    } on Object {
      return;
    }
    _liveSoon();
  }

  /// At most one read in two seconds: a burst of notices is one.
  void _liveSoon() {
    if (_liveWait != null || _liveBusy) return;
    final wait = const Duration(seconds: 2) - DateTime.now().difference(_liveLast);
    _liveWait = Timer(wait.isNegative ? Duration.zero : wait, () {
      _liveWait = null;
      unawaited(_liveRead());
    });
  }

  /// Reads again the parts named: the page as drawn, keeping the rows
  /// shown further or put in an order for the parts not named; a part
  /// named that is in an order reads its first rows in that order.
  Future<void> _liveRead() async {
    final ids = {..._liveIds};
    final all = _liveAll;
    _liveIds.clear();
    _liveAll = false;
    if ((ids.isEmpty && !all) || _gone) return;
    _liveBusy = true;
    _liveLast = DateTime.now();
    final n = _asked;
    try {
      final r = await widget.auth.api.viewPage(name: widget.name, filters: filtersParam(_values));
      final again = <String, PageBlock>{};
      for (final MapEntry(key: id, value: b) in _more.entries) {
        if (!all && !ids.contains(id)) {
          again[id] = b;
          continue;
        }
        final o = b.order;
        if (o == null) continue; // the page's first rows, as drawn
        again[id] = await widget.auth.api.getPageBlock(name: widget.name, block: id, order: o.column, desc: o.desc ? '1' : null, filters: filtersParam(_values));
      }
      if (mounted && n == _asked) {
        setState(() {
          _page = r;
          _error = null;
          _more
            ..clear()
            ..addAll(again);
          // A board named: its columns as drawn now, so no card is in two.
          _laneMore.removeWhere((k, _) => all || ids.any((id) => k.startsWith('$id/')));
        });
      }
    } on Object {
      // Kept as it is: the next notice, or a pull, reads it.
    } finally {
      _liveBusy = false;
      if (_liveIds.isNotEmpty || _liveAll) _liveSoon();
    }
  }

  String? get _searchId => _page?.filters.where((f) => f.type == 'search').firstOrNull?.id;

  void _searched() {
    final id = _searchId;
    if (id == null || (_values[id] ?? '') == _search.text.trim()) return;
    _typing?.cancel();
    _typing = Timer(const Duration(milliseconds: 400), () {
      _values[id] = _search.text.trim();
      unawaited(_load());
    });
  }

  Future<void> _load() async {
    final n = ++_asked;
    try {
      final r = await widget.auth.api.viewPage(name: widget.name, filters: filtersParam(_values));
      if (mounted && n == _asked) {
        setState(() {
          _page = r;
          _error = null;
          _more.clear();
          _laneMore.clear();
          _working();
        });
        // A search a link set shows in the box; one just emptied stays so.
        final q = _searchId;
        if (q != null && _search.text.isEmpty && _typing?.isActive != true && (_values[q] ?? '').isNotEmpty) _search.text = _values[q]!;
      }
    } on Object catch (e) {
      if (mounted && n == _asked) setState(() => _error = e);
    }
  }

  /// Pulled down: what tools worked out for the page (kept a minute
  /// otherwise) is worked out again, as the web's Refresh.
  Future<void> _workAgain() async {
    if (_page?.blocks.any((b) => b.fromTool == true) ?? false) {
      try {
        await widget.auth.api.refreshPage(name: widget.name);
      } on Object {
        // Read as it stands: the page says for itself what is wrong.
      }
    }
    await _load();
  }

  void _set(String id, String v) {
    setState(() => _values[id] = v);
    unawaited(_load());
  }

  Future<void> _showMore(PageBlock b) async {
    final cursor = b.more;
    if (cursor is! String || _loadingMore != null) return;
    setState(() => _loadingMore = b.id);
    final n = _asked;
    try {
      final o = b.order;
      final next = await widget.auth.api.getPageBlock(
        name: widget.name,
        block: b.id,
        cursor: cursor,
        order: o?.column,
        desc: o?.desc == true ? '1' : null,
        filters: filtersParam(_values),
      );
      final groups = [...?b.groups];
      for (final g in next.groups ?? const <PageBlockGroupsItem>[]) {
        if (!groups.any((x) => x.key == g.key)) groups.add(g);
      }
      if (mounted && n == _asked) {
        setState(() => _more[b.id] = PageBlock.fromJson({
              ...b.toJson(),
              'rows': [...?b.rows, ...?next.rows].map((r) => r.toJson()).toList(),
              'groups': groups.map((g) => g.toJson()).toList(),
              'more': next.more,
            }));
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _loadingMore = null);
    }
  }

  /// Puts a table part's rows in a column's order: the columns this
  /// person may order by, the one in use ticked (picked again, the other
  /// way round), and the page's own order. The part is read again from
  /// the server in that order.
  Future<void> _order(PageBlock b) async {
    final cols = sortableColumns(b);
    final now = b.order;
    final picked = await showTkPick<String>(
      context,
      title: 'Put ${b.title ?? 'the rows'} in order',
      value: now?.column ?? '',
      ring: true,
      choices: [
        ('', 'As the page puts them', 'The order the page was made with'),
        for (final c in cols)
          (
            c.column,
            c.label,
            now?.column == c.column ? 'Now ${orderWay(now!.desc)}. Pick again for ${orderWay(!now.desc)}' : orderWay(false),
          ),
      ],
    );
    if (picked == null || !mounted || _loadingMore != null) return;
    if (picked.isEmpty) {
      if (now != null) setState(() => _more.remove(b.id));
      return;
    }
    final desc = now?.column == picked ? !now!.desc : false;
    setState(() => _loadingMore = b.id);
    final n = _asked;
    try {
      final next = await widget.auth.api.getPageBlock(name: widget.name, block: b.id, order: picked, desc: desc ? '1' : null, filters: filtersParam(_values));
      if (mounted && n == _asked) setState(() => _more[b.id] = next);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _loadingMore = null);
    }
  }

  /// Ticks a yes/no cell of a table part in place (pages §7, g-pages-tick):
  /// the row is changed in its table (`PATCH /v1/tables/{id}/rows/{row}`,
  /// its own permission, table.edit, and audit), shown at once and the part
  /// read again. The server sends `ticks` only to a person with table.edit.
  Future<void> _tick(PageBlock b, PageRow r, int i, bool v) async {
    final table = b.tableId;
    final col = (b.columns ?? const <PageBlockColumnsItem>[]).elementAtOrNull(i)?.column;
    final key = '${b.id}/${r.id}/$i';
    if (table == null || col == null || _ticking.contains(key)) return;
    setState(() {
      _ticking.add(key);
      _ticked[key] = v;
    });
    try {
      await widget.auth.api.updateTableRow(id: table, row: r.id, body: RowPatch(set: {col: v}));
      if (!mounted) return;
      final o = (_more[b.id] ?? b).order;
      if (o != null || _more.containsKey(b.id)) {
        // Rows read further or in an order: that part again, as it is.
        final next = await widget.auth.api.getPageBlock(name: widget.name, block: b.id, order: o?.column, desc: o?.desc == true ? '1' : null, filters: filtersParam(_values));
        if (mounted) setState(() => _more[b.id] = next);
      } else {
        await _load();
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) {
        setState(() {
          _ticking.remove(key);
          _ticked.remove(key);
        });
      }
    }
  }

  /// Presses a page's button (POST /v1/pages/{name}/act): the server reads
  /// the row again and works out the values. A tool's form opens filled in
  /// (a masked value is left to be asked); a signal asks Yes first; an
  /// approval opens its sheet, with its rules.
  Future<void> _press(String block, String? row, PageAction a) async {
    final api = widget.auth.api;
    final filters = filtersParam(_values);
    try {
      final r = await api.actOnPage(name: widget.name, filters: filters, body: PageActRequest(block: block, row: row, action: a.index));
      if (!mounted) return;
      switch (r.kind) {
        case 'tool':
          await _openTool(r.tool!);
        case 'signal':
          final yes = await askSure(context, title: r.asks ?? '${a.label}?', ok: 'Yes, ${a.label.toLowerCase()}', icon: 'b-bolt');
          if (!yes || !mounted) return;
          final sent = await api.actOnPage(name: widget.name, filters: filters, body: PageActRequest(block: block, row: row, action: a.index, yes: true));
          if (mounted) showTkToast(context, sent.words ?? 'Done.');
        case 'approve':
          final ap = r.approval;
          if (ap == null) return;
          final card = ChatAlert(at: DateTime.now(), key: 'page:${widget.name}', kind: 'approval', title: ap.workflow, line: ap.stepName, approval: ap);
          await showTkOpenSheet<bool>(context, (_) => ApproveSheet(a: card, decision: 'approved', auth: widget.auth));
      }
      if (mounted) unawaited(_load());
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
      if (mounted) unawaited(_load());
    }
  }

  /// Opens the tool a page's press gave, filled in, with its own care.
  Future<void> _openTool(PageActResultTool pressed) async {
    final tool = (await widget.auth.api.listTools()).tools.where((x) => x.command == pressed.command).firstOrNull;
    if (!mounted) return;
    if (tool == null) {
      showTkToast(context, 'This tool is not one of yours.', error: true);
      return;
    }
    await showMadeToolSheet(context, auth: widget.auth, tool: tool, initial: pressed.inputs, button: pressed.button, pressedOn: pressed.about);
  }

  /// Moves a board's card to another column (pages G4): the server reads
  /// the card again and gives the board's move tool filled in over it and
  /// the column it goes to; its form opens, with its own care.
  Future<void> _moveCard(String block, String row, String to) async {
    try {
      final r = await widget.auth.api.actOnPage(name: widget.name, filters: filtersParam(_values), body: PageActRequest(block: block, row: row, action: 0, to: to));
      if (!mounted) return;
      final pressed = r.tool;
      if (pressed != null) await _openTool(pressed);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) unawaited(_load());
  }

  /// A card's sheet: open it, its buttons, and the other columns it may be
  /// moved to; for who may not move it, why.
  Future<void> _cardMenu(PageBlock b, PageLane lane, PageRow r) async {
    final move = b.move;
    final canMove = move != null && move.disabled == null;
    final title = (r.title ?? '').isEmpty ? 'This card' : r.title!;
    final buttons = [for (final a in r.actions ?? const <PageAction>[]) if (a.disabled == null) a];
    final lanes = b.lanes ?? const <PageLane>[];
    if (r.detail == null && buttons.isEmpty && !canMove) return;
    if (r.detail != null && buttons.isEmpty && move == null) return _open(r, b.id, b.title);
    final picked = await showTkOpenSheet<String>(context, (sheet) {
      void done(String k) => Navigator.of(sheet).pop(k);
      return TkSheet(
        title: title,
        sub: [if ((r.sub ?? '').isNotEmpty) r.sub!, 'in ${lane.label}'].join(' · '),
        lead: TkFace(tkInitials(title), size: 56, name: title),
        fit: true,
        body: ListView(
          shrinkWrap: true,
          padding: EdgeInsets.fromLTRB(16, 4, 16, 20 + MediaQuery.paddingOf(sheet).bottom),
          children: [
            TkPanel(
              inset: 56,
              children: [
                if (r.detail != null) TkListRow(title: 'Open it', icon: 'b-note', trailing: const TkGoes(), onTap: () => done('open')),
                for (final a in buttons) TkListRow(title: a.label, titleLines: 2, icon: 'b-tools', trailing: const TkGoes(), onTap: () => done('act:${a.index}')),
              ],
            ),
            if (canMove && lanes.any((l) => l.value != lane.value))
              Padding(
                padding: const EdgeInsets.only(top: 10),
                child: TkSheetGroup(
                  'Move to',
                  inset: 48,
                  children: [
                    for (final (i, l) in lanes.indexed)
                      if (l.value != lane.value)
                        TkListRow(title: l.label, titleLines: 2, leading: TkKeyDot(tkLaneColour(sheet, i)), semanticsLabel: 'Move to ${l.label}', trailing: const TkGoes(), onTap: () => done('to:${l.value}')),
                  ],
                ),
              ),
            if (move?.disabled != null) TkLocked(move!.disabled!, top: 14),
          ],
        ),
      );
    });
    if (picked == null || !mounted) return;
    if (picked == 'open') {
      _open(r, b.id, b.title);
    } else if (picked.startsWith('to:')) {
      await _moveCard(b.id, r.id, picked.substring(3));
    } else if (picked.startsWith('act:')) {
      final i = int.parse(picked.substring(4));
      final a = buttons.where((x) => x.index == i).firstOrNull;
      if (a != null) await _press(b.id, r.id, a);
    }
  }

  /// A board column's next cards (More, by its column).
  Future<void> _showMoreLane(PageBlock b, PageLane lane) async {
    final cursor = lane.more;
    if (cursor is! String || _loadingMore != null) return;
    setState(() => _loadingMore = '${b.id}/${lane.value}');
    final n = _asked;
    try {
      final next = await widget.auth.api.getPageBlock(name: widget.name, block: b.id, lane: lane.value, cursor: cursor, filters: filtersParam(_values));
      final got = (next.lanes ?? const <PageLane>[]).where((l) => l.value == lane.value).firstOrNull;
      if (got != null && mounted && n == _asked) {
        setState(() => _laneMore['${b.id}/${lane.value}'] = PageLane(
              count: got.count,
              label: lane.label,
              value: lane.value,
              more: got.more,
              rows: [...lane.rows, ...got.rows],
            ));
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _loadingMore = null);
    }
  }

  /// A board on a phone: its columns one under another, each a section of
  /// cards, each card's menu moving it to another column (pages G4).
  Widget _board(PageBlock b) {
    final move = b.move;
    final canMove = move != null && move.disabled == null;
    final out = <Widget>[
      if (_subOf != b.id) TkQuiet(blockHead(b)),
    ];
    if (b.error != null || b.working != null) {
      out.add(TkQuiet(b.error ?? b.working!));
      return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: out);
    }
    // How to move a card is said under the head's ⋯, About this page.
    if (move?.disabled != null) out.add(TkQuiet(move!.disabled!));
    for (final lane0 in b.lanes ?? const <PageLane>[]) {
      final lane = _laneMore['${b.id}/${lane0.value}'] ?? lane0;
      if (out.isNotEmpty) out.add(const SizedBox(height: 14));
      out.add(TkSection(
        title: lane.label,
        countWords: '${lane.count}',
        empty: b.empty ?? 'Nothing here',
        children: [
          for (final r in lane.rows)
            () {
              final run = runStatusLine(r.runStatus);
              final pill = r.state == null && run.isNotEmpty;
              final sub = [if ((r.sub ?? '').isNotEmpty) r.sub!, if (!pill && run.isNotEmpty) run].join(' · ');
              final menu = r.detail != null || canMove || (r.actions ?? const <PageAction>[]).any((a) => a.disabled == null);
              final title = (r.title ?? '').isEmpty ? '—' : r.title!;
              final (state, tone) = _state(r, lane.label);
              return TkListRow(
                title: title,
                sub: sub,
                status: state,
                statusTone: tone,
                trailing: menu && state == null ? const TkGoes() : null,
                semanticsLabel: [title, if (sub.isNotEmpty) sub, if (r.state != null) r.state!.text, 'in ${lane.label}'].join(', ') + (menu ? (canMove ? '. Open, or move it' : '. Open') : ''),
                onTap: menu ? () => unawaited(_cardMenu(b, lane, r)) : null,
              );
            }(),
        ],
      ));
      if (lane.more is String) {
        out.add(TkShowMore(
          label: _loadingMore == '${b.id}/${lane.value}' ? 'Loading…' : 'Show more',
          semantics: 'Show more of ${lane.label}',
          onTap: _loadingMore != null ? null : () => unawaited(_showMoreLane(b, lane)),
        ));
      }
    }
    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: out);
  }

  /// What a row says at its end: how its run stands, or its own state,
  /// unless that is only the name it is already under ([under]).
  (String?, CardTone) _state(PageRow r, [String under = '']) {
    if (r.state == null) return r.runStatus == null || runStatusLine(r.runStatus).isEmpty ? (null, CardTone.plain) : (r.runStatus!.words, pageTone(r.runStatus!.tone));
    final words = r.state!.text;
    return words.toLowerCase() == under.toLowerCase() ? (null, CardTone.plain) : (_cap(words), rowStateTone(r.state!.tone));
  }

  /// A row's buttons in its sheet: the first filled, the rest in words under
  /// it, and why one cannot be pressed.
  List<Widget> _actionButtons(String block, String? row, List<PageAction> actions, {VoidCallback? before}) {
    void press(PageAction a) {
      before?.call();
      unawaited(_press(block, row, a));
    }

    final can = [for (final a in actions) if (a.disabled == null) a];
    return [
      if (can.isNotEmpty) TkCta(label: can.first.label, waits: false, onTap: () => press(can.first)),
      for (final a in can.skip(1)) TkMiddleWords(a.label, onTap: () => press(a)),
      for (final a in actions) if (a.disabled != null) TkLocked(a.disabled!, title: a.label),
    ];
  }

  void _open(PageRow r, [String? block, String? of]) {
    final d = r.detail;
    final actions = r.actions ?? const <PageAction>[];
    if (d == null && (actions.isEmpty || block == null)) {
      final rec = recordLinkOf(r.link);
      if (rec == null) return;
      if (rec.kind == 'invoice') {
        unawaited(openInvoice(context, widget.auth, rec.id));
      } else {
        openStorefrontOrder(context, widget.auth, rec.id);
      }
      return;
    }
    // A row with buttons and no card: its words and its buttons.
    final title = d == null ? ((r.title ?? '').isEmpty ? (r.cells?.firstOrNull ?? 'This row') : r.title!) : (d.title.isEmpty ? 'Details' : d.title);
    unawaited(showTkOpenSheet<void>(
      context,
      (sheet) => TkSheet(
        title: title,
        crumb: (of ?? '').isEmpty ? null : of,
        sub: d == null && (r.sub ?? '').isNotEmpty ? r.sub : null,
        fit: true,
        body: TkFormBody(children: [
          if (d != null)
            TkLines([
              for (final l in d.lines) (l.label, l.value.isEmpty ? '—' : l.value),
              if (r.runStatus != null) ('Where it is', runStatusLine(r.runStatus)),
            ]),
          if (block != null) ..._actionButtons(block, r.id, actions, before: () => Navigator.of(sheet).pop()),
          SizedBox(height: MediaQuery.paddingOf(sheet).bottom),
        ]),
      ),
    ));
  }

  bool _opens(PageRow r) => r.detail != null || recordLinkOf(r.link) != null || (r.actions ?? const []).isNotEmpty;

  /// The page's own buttons (pages §7), where they are not on its green.
  Widget _buttons(PageBlock b) => TkSection(
    title: (b.title ?? '').isEmpty ? null : b.title,
    lead: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
      for (final (i, w) in _actionButtons(b.id, null, b.actions ?? const <PageAction>[]).indexed) ...[if (i > 0) const SizedBox(height: 12), w],
    ]),
  );

  /// The same on the green, under its figures: the first in lime.
  List<Widget> _pineButtons(PageBlock b) {
    final actions = b.actions ?? const <PageAction>[];
    final can = [for (final a in actions) if (a.disabled == null) a];
    return [
      if ((b.title ?? '').isNotEmpty) Padding(padding: const EdgeInsets.only(top: 22), child: Text(b.title!, style: tkText(size: 15, lineHeight: 1.4, color: TkPine.soft))),
      if (can.isNotEmpty) TkPineCta(label: can.first.label, onTap: () => unawaited(_press(b.id, null, can.first))),
      for (final a in can.skip(1)) Padding(padding: const EdgeInsets.only(top: 12), child: TkPineQuietCta(label: a.label, onTap: () => unawaited(_press(b.id, null, a)))),
      for (final a in actions) if (a.disabled != null) Padding(padding: const EdgeInsets.only(top: 18), child: TkLocked(a.disabled!, title: a.label)),
    ];
  }

  /// A run's state in plain words (pages §4).
  Widget _status(PageBlock b) {
    final waits = [for (final w in b.waitingFor ?? const <ToolAnswerWait>[]) 'Waiting for ${w.who}'];
    final started = b.startedAt;
    return TkSection(title: b.title, inset: 56, children: [
      TkListRow(
        title: b.error ?? (b.status == null ? (b.words ?? 'Nothing has run yet.') : (waits.isEmpty ? 'Its latest run' : waits.removeAt(0))),
        sub: [
          ...waits,
          if (started != null) 'Started ${whenWords(started.toLocal(), DateTime.now())}',
        ].join(' · '),
        icon: 'b-clock',
        square: TkLook.of(context).blue,
        titleLines: 2,
        subLines: 3,
        status: b.status == null ? null : b.words,
        statusTone: pageTone(b.tone),
      ),
    ]);
  }

  /// A part over Taskiem's records this person may not see, or whose area
  /// is off: said in its place.
  Widget _unavailable(PageBlock b) => TkSection(title: b.title ?? b.label ?? 'This part', lead: Padding(padding: const EdgeInsets.symmetric(vertical: 8), child: TkLocked(b.unavailable!)));

  /// A choice the page is narrowed by, as tabs: the first under the page's
  /// title ([under]), the others among its parts, as wide as the phone.
  Widget _filter(PageFilter f, {bool under = false}) {
    final chips = TkChips<String>(
      label: f.label,
      chips: switch (f.type) {
        'dates' => const [('', 'Any time'), ('today', 'Today'), ('week', 'This week'), ('month', 'This month')],
        'mine' => [('', 'Everyone’s'), ('on', f.label)],
        _ => [('', 'All'), for (final o in f.options ?? const <PageFilterOptionsItem>[]) (o.value, o.label)],
      },
      on: _values[f.id] ?? '',
      onPick: (v) => _set(f.id, v),
    );
    return under ? chips : TkWide(child: chips);
  }

  /// A figure as said on the green or on the page.
  ({String words, String figure, String line, bool late, String said}) _figure(PageBlock b) {
    final line = figureLine(b);
    return (
      words: b.label ?? '',
      figure: b.error != null || b.working != null ? '—' : b.shown ?? '',
      line: line ?? '',
      late: b.tone == 'bad',
      said: '${b.label}: ${b.error ?? b.shown}${line == null || b.error != null ? '' : ', $line'}',
    );
  }

  /// The page's green: the figures it starts with, the main one large, and
  /// its buttons; or, where it starts with a board, how many are in each of
  /// its columns.
  Widget? _green(List<PageBlock> top, PageBlock? board) {
    final figures = top.where((b) => b.type == 'figure').toList();
    if (figures.isEmpty) return board == null ? null : TkLaneCounts([for (final l in board.lanes!) (l.label, l.count)]);
    final lead = figures.where((b) => b.lead == true).firstOrNull ?? (figures.length == 1 ? figures.single : null);
    final rest = [for (final b in figures) if (b != lead) b];
    final buttons = [for (final b in top) if (b.type == 'buttons') ..._pineButtons(b)];
    if (lead == null) {
      return Padding(
        padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
        child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [TkFigures([for (final b in rest) _figure(b)], big: true), ...buttons]),
      );
    }
    final f = _figure(lead);
    final change = lead.change;
    return TkPineFigure(
      semanticsLabel: '${lead.label}: ${lead.error ?? lead.shown}${change == null ? '' : ', ${change.words}'}',
      label: f.words,
      figure: f.figure,
      sub: change == null ? f.line : '',
      children: [
        if (change != null) Padding(padding: const EdgeInsets.only(top: 6), child: Builder(builder: (context) => TkTrend(change.words, up: change.up, pill: false))),
        if (rest.isNotEmpty)
          Builder(
            builder: (context) => Container(
              margin: const EdgeInsets.only(top: 20),
              padding: const EdgeInsets.only(top: 15),
              decoration: BoxDecoration(border: Border(top: BorderSide(color: TkLook.of(context).line))),
              child: TkFigures([for (final b in rest) _figure(b)]),
            ),
          ),
        ...buttons,
      ],
    );
  }

  Widget _rows(PageBlock b0) {
    final b = _more[b0.id] ?? b0;
    final rows = b.rows ?? const <PageRow>[];
    if (b.error != null) return TkSection(title: b.title, lead: Padding(padding: const EdgeInsets.symmetric(vertical: 6), child: TkQuiet(b.error!)));
    if (rows.isEmpty && _subOf == b.id) {
      final narrowed = _values.values.any((v) => v.isNotEmpty);
      return TkEmpty(mark: 'b-table', ring: true, title: b.empty ?? 'Nothing to show', line: narrowed ? 'Nothing matches these choices.' : null);
    }
    if (rows.isEmpty) {
      return TkSection(title: b.title, empty: b.working ?? b.empty ?? 'Nothing to show', children: const []);
    }
    final out = <Widget>[];
    if (b.type == 'list') {
      final groups = groupedRows(b);
      for (final g in groups) {
        if (out.isNotEmpty) out.add(const SizedBox(height: 14));
        out.add(TkSection(
          // The group's own name (Open, Done); the block's name is over them
          // (the review, 22 December 2026).
          title: g.label.isEmpty ? b.title : g.label,
          count: g.label.isEmpty ? b.count : g.rows.length,
          children: [
            for (final r in g.rows)
              () {
                // Its run's status (H5): the pill when the row has no state
                // of its own, else a line under it.
                final run = runStatusLine(r.runStatus);
                final pill = r.state == null && run.isNotEmpty;
                final under = pill ? runWaitsFor(r.runStatus) : run;
                final sub = [if ((r.sub ?? '').isNotEmpty) r.sub!, if (under.isNotEmpty) under].join(' · ');
                final (state, tone) = _state(r, g.label);
                // An order's or invoice's money is at its row's end.
                final sum = recordLinkOf(r.link) == null ? null : RegExp(r'^(?:(.*) · )?(₦[\d,.]+)$').firstMatch(sub);
                return TkListRow(
                  title: (r.title ?? '').isEmpty ? '—' : r.title!,
                  sub: sum == null ? sub : sum[1] ?? '',
                  amount: sum?[2],
                  status: state,
                  statusTone: tone,
                  trailing: _opens(r) && state == null && sum == null ? const TkGoes() : null,
                  semanticsLabel: [r.title ?? '', if (sub.isNotEmpty) sub, if (r.state != null) r.state!.text, if (pill) r.runStatus!.words].join(', ') + (_opens(r) ? '. Open' : ''),
                  onTap: _opens(r) ? () => _open(r, b.id, b.title) : null,
                );
              }(),
          ],
        ));
      }
    } else {
      // A table on a phone: a row each, its first column the title and the
      // others under it with their names.
      final cols = b.columns ?? const <PageBlockColumnsItem>[];
      final o = b.order;
      out.add(TkSection(
        title: b.title,
        count: b.count,
        trailing: sortableColumns(b).isEmpty
            ? null
            : TkInWords(
                label: orderLabel(b),
                icon: 'b-sort',
                worded: true,
                size: 15.5,
                room: const EdgeInsets.fromLTRB(12, 8, 4, 8),
                semantics: o == null
                    ? 'Put ${b.title ?? 'the rows'} in order'
                    : '${b.title ?? 'The rows'} in order ${orderLabel(b).toLowerCase()}, ${orderWay(o.desc)}. Change the order',
                onTap: _loadingMore != null ? null : () => unawaited(_order(b)),
              ),
        children: [
          for (final r in rows)
            () {
              final cells = r.cells ?? const <String>[];
              // A yes/no column ticked in place (table.edit): a box at the
              // row's end, not a word under it.
              final ticks = [
                for (var i = 0; i < (r.ticks?.length ?? 0) && i < cols.length; i++)
                  if (r.ticks![i] is bool) i,
              ];
              final waits = runWaitsFor(r.runStatus);
              // One money column: its figure at the row's end, its name
              // under it, not "Amount: ₦2,500" in the line.
              final money = [for (var i = 1; i < cells.length && i < cols.length; i++) if (cols[i].naira && !ticks.contains(i) && cells[i].isNotEmpty) i];
              final atEnd = money.length == 1 ? money.single : null;
              final sub = [
                for (var i = 1; i < cells.length && i < cols.length; i++)
                  if (!ticks.contains(i) && i != atEnd) '${cols[i].label}: ${cells[i].isEmpty ? '—' : cells[i]}',
                if (waits.isNotEmpty) waits,
              ].join(' · ');
              final title = cells.isEmpty || cells.first.isEmpty ? '—' : cells.first;
              final run = r.runStatus?.words ?? '';
              final row = TkListRow(
                title: title,
                sub: sub,
                subLines: 3,
                amount: atEnd == null ? null : cells[atEnd],
                amountSub: atEnd == null ? null : cols[atEnd].label,
                status: run.isEmpty ? null : run,
                statusTone: pageTone(r.runStatus?.tone),
                // Every box of it ticked: it is done.
                quiet: ticks.isNotEmpty && ticks.every((i) => _ticked['${b.id}/${r.id}/$i'] ?? r.ticks![i] as bool),
                trailing: _opens(r) && atEnd == null && run.isEmpty && ticks.isEmpty ? const TkGoes() : null,
                semanticsLabel: '$title${sub.isEmpty ? '' : ', $sub'}${atEnd == null ? '' : ', ${cols[atEnd].label}: ${cells[atEnd]}'}${run.isEmpty ? '' : ', $run'}${_opens(r) ? '. Open' : ''}',
                onTap: _opens(r) ? () => _open(r, b.id, b.title) : null,
              );
              if (ticks.isEmpty) return row;
              // The boxes beside the row, not in it: the row's words are
              // one thing to a screen reader, each box another.
              return Row(children: [
                Expanded(child: row),
                for (final i in ticks)
                  () {
                    final key = '${b.id}/${r.id}/$i';
                    final on = _ticked[key] ?? r.ticks![i] as bool;
                    return PageTick(
                      on: on,
                      label: '${cols[i].label}: $title',
                      word: ticks.length > 1 ? cols[i].label : null,
                      onTap: _ticking.contains(key) ? null : () => unawaited(_tick(b, r, i, !on)),
                    );
                  }(),
              ]);
            }(),
        ],
      ));
    }
    if (b.more is String) {
      out.add(TkShowMore(
        label: _loadingMore == b.id ? 'Loading…' : 'Show more',
        semantics: 'Show more of ${b.title ?? 'the rows'}',
        onTap: _loadingMore != null ? null : () => unawaited(_showMore(b)),
      ));
    }
    if (b.type == 'list' && groupsNamed(b) && _subOf != b.id) out.insert(0, TkQuiet(blockHead(b)));
    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: out);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _screen));

  Widget _screen(BuildContext context) {
    final p = _page;
    final children = <Widget>[];
    if (_error != null) {
      children.add(p != null
          ? TkWrong('This page did not open. ${errorWords(_error!)}')
          : TkEmpty(
              mark: 'b-alert',
              ring: true,
              red: true,
              title: 'This page did not open',
              line: errorWords(_error!),
              action: Center(child: IntrinsicWidth(child: TkCta(label: 'Try again', waits: false, onTap: () => unawaited(_load())))),
            ));
    }
    if (p == null && _error == null) children.add(const TkSkeleton(rows: 4, label: 'Drawing the page…'));
    // What the page starts with goes on its green.
    var top = <PageBlock>[];
    PageBlock? board;
    PageFilter? tabs;
    if (p != null) {
      bool plain(PageBlock b) => b.unavailable == null && b.broken == null;
      top = p.blocks.takeWhile((b) => (b.type == 'figure' || b.type == 'buttons') && plain(b)).toList();
      if (!top.any((b) => b.type == 'figure')) top = const [];
      final next = p.blocks.skip(top.length).firstOrNull;
      if (top.isEmpty && next?.type == 'board' && plain(next!) && next.error == null && next.working == null && (next.lanes ?? const []).isNotEmpty) board = next;
      tabs = p.filters.where((f) => f.type != 'search').firstOrNull;
      if (p.page.about.isNotEmpty) children.add(TkQuiet(p.page.about));
      for (final f in p.filters) {
        if (f.type == 'search') {
          children.add(TkSearchBox(controller: _search, hint: '${f.label}…', margin: const EdgeInsets.symmetric(horizontal: 4)));
        } else if (f != tabs) {
          children.add(_filter(f));
        }
      }
      var figures = <PageBlock>[];
      void flush() {
        if (figures.isNotEmpty) children.add(Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: TkFigures([for (final b in figures) _figure(b)])));
        figures = [];
      }

      for (final b in p.blocks.skip(top.length)) {
        if (b.type != 'figure' || !plain(b)) flush();
        if (b.unavailable != null) {
          children.add(_unavailable(b));
          continue;
        }
        if (b.broken != null) {
          children.add(TkSection(title: b.title ?? b.label, inset: 56, children: const [TkListRow(title: 'This part needs fixing', sub: 'Change it on the web.', icon: 'b-warn', waits: true)]));
          continue;
        }
        switch (b.type) {
          case 'figure':
            figures.add(b);
          case 'heading':
            children.add(TkSection(title: b.title ?? '', lead: (b.text ?? '').isEmpty ? null : TkQuiet(b.text!)));
          case 'buttons':
            children.add(_buttons(b));
          case 'status':
            children.add(_status(b));
          case 'board':
            children.add(_board(b));
          case 'chart':
            children.add(PageChart(key: ValueKey('${b.id}:${p.drawnAt}'), b: b));
          default:
            children.add(_rows(b));
        }
      }
      flush();
      if (p.blocks.isEmpty) children.add(const TkEmpty(mark: 'b-table', ring: true, title: 'Nothing on this page yet'));
      if (p.canEdit) children.add(const TkQuiet('Change this page on the web.'));
    }
    final sole = p == null ? null : _sole(p.blocks);
    final moves = p != null && p.blocks.any((b) => b.type == 'board' && b.move != null && b.move!.disabled == null);
    return TkPageScreen(
      title: p?.page.title ?? 'Page',
      titleSize: 30,
      sub: sole == null ? null : blockHead(sole),
      description: moves ? 'Tap a card to move it to another column.' : null,
      backLabel: widget.backLabel,
      onRefresh: _workAgain,
      hero: _green(top, board),
      under: tabs == null ? null : _filter(tabs, under: true),
      children: children,
    );
  }
}

/// The pinned pages, for a section of rows (Today's Your pages).
List<Widget> pinnedPageRows(BuildContext context, Auth auth, List<PageSummary> pages, {String backLabel = 'Back'}) {
  final look = TkLook.of(context);
  return [
    for (final p in pages.where((p) => p.pinned))
      TkListRow(
        title: p.title,
        sub: p.about,
        icon: pageIcon(p.icon),
        square: look.teal,
        trailing: const TkGoes(),
        semanticsLabel: '${p.title}. Open',
        onTap: () => unawaited(openPage(context, auth, p.name, backLabel: backLabel)),
      ),
    TkListRow(
      title: 'All pages',
      sub: pages.length == 1 ? '1 page' : '${pages.length} pages',
      icon: 'b-table',
      square: look.violet,
      trailing: const TkGoes(),
      onTap: () => unawaited(openPages(context, auth, backLabel: backLabel)),
    ),
  ];
}

/// The business's pages placed under an area (pages §9, `"place": {"area":
/// "money"}`): a section after Taskiem's own on that area's screen (the
/// screen shows while the area is on), each row opening its page. Nothing
/// is drawn when there are none.
class PlacedPages extends StatefulWidget {
  const PlacedPages({super.key, required this.auth, required this.areas, this.backLabel = 'Back'});
  final Auth auth;
  final List<String> areas;
  final String backLabel;

  @override
  State<PlacedPages> createState() => _PlacedPagesState();
}

class _PlacedPagesState extends State<PlacedPages> {
  List<PageSummary> _pages = const [];

  @override
  void initState() {
    super.initState();
    unawaited(() async {
      try {
        final all = (await widget.auth.api.listPages()).pages;
        if (mounted) setState(() => _pages = placedPages(all, widget.areas));
      } on Object {
        // None shown: the screen stands without them.
      }
    }());
  }

  @override
  Widget build(BuildContext context) {
    if (_pages.isEmpty) return const SizedBox.shrink();
    final look = TkLook.of(context);
    return TkSection(title: 'Your pages', inset: 56, children: [
      for (final p in _pages)
        TkListRow(
          title: p.title,
          sub: p.about,
          icon: pageIcon(p.icon),
          square: look.teal,
          trailing: const TkGoes(),
          semanticsLabel: '${p.title}. Open',
          onTap: () => unawaited(openPage(context, widget.auth, p.name, backLabel: widget.backLabel)),
        ),
    ]);
  }
}

/// The business's pages placed under an area, as tabs after the area's own
/// (pages §9; build-plan-gaps H5, g-pages-tab): Linked businesses' tab bar
/// in the app. The first tab is the screen itself; a page's tab opens the
/// page. Nothing is drawn when no page is placed there.
class PlacedPageTabs extends StatefulWidget {
  const PlacedPageTabs({super.key, required this.auth, required this.areas, required this.own, required this.label, this.backLabel = 'Back'});
  final Auth auth;
  final List<String> areas;

  /// The screen's own tab ("Your links").
  final String own;

  /// What the tab bar is, for a screen reader ("Linked businesses").
  final String label;
  final String backLabel;

  @override
  State<PlacedPageTabs> createState() => _PlacedPageTabsState();
}

class _PlacedPageTabsState extends State<PlacedPageTabs> {
  List<PageSummary> _pages = const [];

  @override
  void initState() {
    super.initState();
    unawaited(() async {
      try {
        final all = (await widget.auth.api.listPages()).pages;
        if (mounted) setState(() => _pages = placedPages(all, widget.areas));
      } on Object {
        // None shown: the screen stands without them.
      }
    }());
  }

  @override
  Widget build(BuildContext context) {
    if (_pages.isEmpty) return const SizedBox.shrink();
    return TkChips<String>(
      label: widget.label,
      padding: const EdgeInsets.only(bottom: 12),
      chips: [('', widget.own), for (final p in _pages) (p.name, p.title)],
      on: '',
      onPick: (name) {
        if (name.isNotEmpty) unawaited(openPage(context, widget.auth, name, backLabel: widget.backLabel));
      },
    );
  }
}

/// The published pages placed under these areas.
List<PageSummary> placedPages(List<PageSummary> pages, List<String> areas) => [for (final p in pages) if (p.published && p.place != null && areas.contains(p.place)) p];

/// A row's own status in a line (pages §4; H5): its run's words, and who
/// it waits for when the server says (run.read): "Waiting: for Ada".
String runStatusLine(PageRowRunStatus? s) {
  if (s == null) return '';
  final who = runWaitsFor(s);
  return who.isEmpty ? s.words : '${s.words}: ${who.substring(0, 1).toLowerCase()}${who.substring(1)}';
}

/// Who a row's run waits for, as a line under the row ("For Ada"); '' when
/// the server says no one (or the viewer may not read runs).
String runWaitsFor(PageRowRunStatus? s) {
  final who = [for (final w in s?.waitingFor ?? const <ToolAnswerWait>[]) if (w.you == true) 'you' else w.who];
  return who.isEmpty ? '' : 'For ${who.join(', ')}';
}

/// A yes/no cell of a page's table that this person may change here
/// (table.edit): the app's box, 48 px to press, its column's name under it
/// when a row has more than one.
class PageTick extends StatelessWidget {
  const PageTick({super.key, required this.on, required this.label, this.word, this.onTap});
  final bool on;
  final String label;
  final String? word;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      checked: on,
      label: label,
      enabled: onTap != null,
      onTap: onTap,
      excludeSemantics: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: ConstrainedBox(
          constraints: const BoxConstraints(minWidth: 48, minHeight: 48),
          child: Opacity(
            opacity: onTap == null ? 0.6 : 1,
            child: Column(mainAxisSize: MainAxisSize.min, mainAxisAlignment: MainAxisAlignment.center, crossAxisAlignment: word == null ? CrossAxisAlignment.end : CrossAxisAlignment.center, children: [
              // A round tick, as the app's choices (the review, 22 December 2026).
              Padding(padding: EdgeInsets.only(right: word == null ? 4 : 0), child: TkTaskRing(done: on)),
              if (word != null) Padding(padding: const EdgeInsets.only(top: 3), child: Text(word!, maxLines: 1, style: tkHint(t).copyWith(fontSize: 11))),
            ]),
          ),
        ),
      ),
    );
  }
}
