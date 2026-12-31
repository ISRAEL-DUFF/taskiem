// Tables (web ChatToolForms.tsx TableTool, TableViewer.tsx, Tables.tsx;
// lib/tables.ts, lib/tableView.ts): a table's rows, each column drawn by
// its type (naira, dates, yes or no, a status), found by a search, 25 a
// page; a row opened to change it, a row added; on the table's own screen,
// a row removed after yes. A table Taskiem keeps (the money log) is read
// only. A table's columns and a new table stay on the web, set up once.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:file_selector/file_selector.dart';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../app/lock.dart' show stepOut;
import '../app/phone.dart' show showPhone;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show FormProblem, TkToolForm, errorWords, groupNaira, nairaKobo, nairaText;
import '../kit/kit.dart';
import '../kit/look.dart' show TkFace;
import '../kit/list.dart' show TkEmpty, TkLoading, TkPill, TkRow, TkSearchBox;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_chats.dart' show TkMiddleSheet;
import '../kit/open_money.dart';
import '../kit/open_pages.dart';
import '../kit/open_saved.dart' show showTkActs;
import '../kit/open_settings.dart' show TkNotLoaded, showTkPick;
import '../kit/open_stock.dart' show TkTwoFields;
import '../kit/page.dart';
import '../kit/sheet.dart';
import '../kit/sure.dart' show TkSureIcon;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'attachments.dart' show handOffFile;
import 'groups.dart' show askSure;
import 'invoices_page.dart' show fmtTime;
import 'money_page.dart' show csvHeader;
import 'money_sheets.dart' show dateLabel, sheetFoot;
import 'words.dart' show CardTone, naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
String _str(Object? v) => v as String? ?? '';

/// Rows a page shows.
const tablePage = 25;

/// tables.ts cellText: a value as a cell shows it.
String cellText(Object? v) {
  if (v == null) return '';
  if (v is String) return v;
  if (v is num || v is bool) return '$v';
  return jsonEncode(v);
}

/// tables.ts fileNumber: an amount as people write it, 5,000 or ₦5,000, as a
/// number is written; "1,5" is left for the refusal.
String fileNumber(String text) {
  final n = text.replaceAll(RegExp(r'₦|NGN|\s'), '');
  return RegExp(r'^[+-]?\d{1,3}(,\d{3})+(\.\d+)?$').hasMatch(n) ? n.replaceAll(',', '') : n;
}

/// tables.ts importedWords: how many came in, how many were in already, and
/// ids no row had.
String importedWords(Map<String, dynamic> out) {
  int n(String k) => (out[k] as num?)?.toInt() ?? 0;
  String rows(int x) => '${numberWords(x)} ${x == 1 ? 'row' : 'rows'}';
  final (all, already, lost) = (n('rows'), n('already'), n('new_id_rows'));
  final came = all - already;
  final said = already == 0
      ? '${rows(all)} came in.'
      : came == 0
      ? '${already == 1 ? 'This row was' : 'These ${rows(already)} were'} already in, from this same file. Nothing was added twice.'
      : '${rows(came)} came in. ${rows(already)} were already in, from this same file.';
  if (lost == 0) return said;
  final ids = '${((out['new_ids'] as List?) ?? const []).take(5).join(', ')}${lost > 5 ? '…' : ''}';
  return '$said ${lost == 1 ? 'One row’s id was' : '$lost rows’ ids were'} not in the table ($ids), so ${lost == 1 ? 'it came in as a new row' : 'they came in as new rows'}.';
}

/// tables.ts cellValue: typed words, as the API takes them; "" is null for
/// every type but text.
Object? cellValue(String type, String text) {
  if (type == 'text') return text;
  final t = text.trim();
  if (t.isEmpty) return null;
  switch (type) {
    case 'integer':
    case 'number':
      return num.tryParse(fileNumber(t)) ?? t;
    case 'boolean':
      final l = t.toLowerCase();
      if (const {'true', 'yes', '1', 'y'}.contains(l)) return true;
      if (const {'false', 'no', '0', 'n'}.contains(l)) return false;
      return t;
    case 'json':
      try {
        return jsonDecode(t);
      } on FormatException {
        return t;
      }
    default:
      return t;
  }
}

final _moneyWords = RegExp(r'^(price|amount|cost|total|balance|fee|paid|owed|due|subtotal|discount|salary|wage|wages)(_naira)?$', caseSensitive: false);
final _statusWords = RegExp(r'^(status|state|stage|payment_status|order_status)$', caseSensitive: false);

/// tableView.ts columnView: how a column is drawn ('money:kobo',
/// 'money:naira', 'number', 'date', 'datetime', 'yesno', 'status', 'photo',
/// 'text'). The shop's own price, cost and photo columns ([shop], its
/// catalogue_columns) are known by name.
String columnView(Map<String, dynamic> c, [Map<String, dynamic>? shop]) {
  final type = _str(c['type']);
  final name = _str(c['name']);
  final numeric = type == 'integer' || type == 'number';
  if (shop != null) {
    if (_str(shop['photo']).isNotEmpty && name == shop['photo']) return 'photo';
    final unit = shop['price_unit'] == 'kobo' ? 'money:kobo' : 'money:naira';
    if (numeric && _str(shop['price']).isNotEmpty && name == shop['price']) return unit;
    if (numeric && _str(shop['cost']).isNotEmpty && name == shop['cost']) return unit;
  }
  if (numeric && RegExp(r'_kobo$', caseSensitive: false).hasMatch(name)) return 'money:kobo';
  if (numeric && _moneyWords.hasMatch(name)) return 'money:naira';
  return switch (type) {
    'integer' || 'number' => 'number',
    'boolean' => 'yesno',
    'date' => 'date',
    'datetime' => 'datetime',
    _ => type == 'text' && _statusWords.hasMatch(name) ? 'status' : 'text',
  };
}

/// tableView.ts statusTone.
CardTone statusTone(String v) {
  final s = v.trim().toLowerCase();
  if (RegExp(r'^(paid|done|complete|completed|delivered|active|approved|confirmed|in stock|available|open for orders|yes|ok|accepted|received|settled)$')
      .hasMatch(s)) {
    return CardTone.lime;
  }
  if (RegExp(r'^(pending|waiting|new|open|draft|sent|processing|in progress|on the way|partly paid|low|queried|due)$').hasMatch(s)) return CardTone.warn;
  if (RegExp(r'^(cancelled|canceled|failed|overdue|declined|rejected|refunded|out of stock|late|lost|closed|blocked|no)$').hasMatch(s)) {
    return CardTone.danger;
  }
  return CardTone.plain;
}

/// A cell in words, as its column's kind draws it (TableViewer.tsx cell).
String cellWords(Object? v, String view) {
  if (v == null || v == '') return '—';
  switch (view) {
    case 'money:kobo':
    case 'money:naira':
      final n = v is num ? v : num.tryParse('$v');
      if (n == null) return cellText(v);
      return naira(view == 'money:kobo' ? n.round() : (n * 100).round());
    case 'number':
      final n = v is num ? v : num.tryParse('$v');
      if (n == null) return cellText(v);
      return numberWords(n);
    case 'datetime':
      final w = fmtTime('$v');
      return w.isEmpty ? cellText(v) : w;
    case 'photo':
      final c = v is List ? v.length : (v is String && v.isNotEmpty ? 1 : 0);
      return c == 0 ? 'No photo' : (c == 1 ? '1 photo' : '$c photos');
    case 'date':
      final d = dateLabel('$v');
      return d.isEmpty ? cellText(v) : d;
    case 'yesno':
      return v == true || RegExp(r'^(true|yes|1)$', caseSensitive: false).hasMatch('$v') ? 'Yes' : 'No';
    default:
      return cellText(v);
  }
}

/// `toLocaleString("en-NG")`: commas in the whole part, at most three
/// decimals.
String numberWords(num n) {
  final neg = n < 0;
  var s = n.abs().toStringAsFixed(3).replaceFirst(RegExp(r'\.?0+$'), '');
  if (n.abs() == n.abs().roundToDouble()) s = n.abs().round().toString();
  final dot = s.indexOf('.');
  final whole = dot < 0 ? s : s.substring(0, dot);
  final frac = dot < 0 ? '' : s.substring(dot);
  return '${neg ? '-' : ''}${whole.replaceAllMapped(RegExp(r'\B(?=(\d{3})+(?!\d))'), (_) => ',')}$frac';
}

/// tableView.ts searchFilter: the words in one column, or any text one.
Map<String, Object?>? searchFilter(String words, List<String> columns) {
  final cols = columns.take(20).toList();
  if (words.isEmpty || cols.isEmpty) return null;
  Map<String, Object?> one(String c) => {'column': c, 'op': 'ilike', 'value': '%${words.replaceAllMapped(RegExp(r'[%_\\]'), (m) => '\\${m[0]}')}%'};
  return cols.length == 1
      ? one(cols.single)
      : {
          'any': [for (final c in cols) one(c)],
        };
}

/// tableView.ts pageWords: "1–25 of 312".
String pageWords(int page, int size, int shown, int? total) {
  String n(int x) => '$x'.replaceAllMapped(RegExp(r'\B(?=(\d{3})+(?!\d))'), (_) => ',');
  if (shown == 0) return total == 0 || total == null ? 'No rows' : '0 of ${n(total)}';
  final span = '${n(page * size + 1)}–${n(page * size + shown)}';
  return total == null ? span : '$span of ${n(total)}';
}

/// tables.ts isKept: a table Taskiem keeps is read only here.
bool isKept(Map<String, dynamic> table) => _str(table['kept_by']).isNotEmpty;

/// tables.ts KEPT_OWN_NOTE.
const keptOwnNote = 'Your organisation uses its own Xenibase project, so the table can still be edited there, outside Taskiem.';

/// tables.ts headerKey: a header or column name as matched.
String headerKey(String s) => s.toLowerCase().replaceAll(RegExp(r'[^\p{L}\p{N}]', unicode: true), '');

const _reserved = ['id', 'created_at', 'updated_at'];

/// tables.ts matchHeaders: each header's column, by name or title loosely;
/// the headers that match none.
({Map<String, String> matched, List<String> unmatched}) matchHeaders(List<String> header, List<Map<String, dynamic>> columns) {
  final by = <String, String>{for (final r in _reserved) headerKey(r): r};
  for (final c in columns) {
    by[headerKey(_str(c['name']))] = _str(c['name']);
  }
  for (final c in columns) {
    if (_str(c['title']).isNotEmpty) by.putIfAbsent(headerKey(_str(c['title'])), () => _str(c['name']));
  }
  final matched = <String, String>{};
  final unmatched = <String>[];
  for (final h in header) {
    final c = by[headerKey(h)];
    if (c != null) {
      matched[h] = c;
    } else {
      unmatched.add(h);
    }
  }
  return (matched: matched, unmatched: unmatched);
}

/// tables.ts importError.
String? importError(List<String> header, List<Map<String, dynamic>> columns, Map<String, String> mapping) {
  if (header.isEmpty) return 'The file has no header row.';
  final m = matchHeaders(header, columns);
  final left = m.unmatched.where((h) => !mapping.containsKey(h)).toList();
  if (left.isNotEmpty) return 'Match ${left.map((h) => '“$h”').join(', ')} to a column of the table, or leave it out.';
  final used = [...m.matched.values, ...mapping.values].where((c) => c.isNotEmpty && !_reserved.contains(c));
  if (used.isEmpty) return 'The file has none of the table’s columns.';
  return null;
}

const keptMessage = 'This table is kept by Taskiem: rows are added by Taskiem and cannot be changed or deleted. Corrections are new rows.';

/// A table's rows, read a page at a time: search, Previous and Next; a row
/// pressed is [onOpen]'d.
class TableRows extends StatefulWidget {
  const TableRows({
    super.key,
    required this.auth,
    required this.table,
    required this.canEdit,
    required this.onOpen,
    this.reads = 0,
    this.padding = EdgeInsets.zero,
    this.shop,
    this.cards = false,
  });

  /// On the table's own page, in the open look: the search, what it is
  /// sorted by and looks in as words, each row its face and first column,
  /// and which of them are shown under them.
  final bool cards;
  final Auth auth;
  final Map<String, dynamic> table;
  final bool canEdit;
  final void Function(Map<String, dynamic> row) onOpen;

  /// Changes when the rows should be read again (a row added or changed).
  final int reads;
  final EdgeInsets padding;

  /// The shop's own columns, when this is its products table.
  final Map<String, dynamic>? shop;

  @override
  State<TableRows> createState() => _TableRowsState();
}

class _TableRowsState extends State<TableRows> {
  final _search = TextEditingController();
  String _q = '';
  String _in = '';
  List<String> _cursors = [];

  /// tableView.ts Sort: by one column, up or down; null is newest first.
  ({String column, bool desc})? _sort;
  ({List<Map<String, dynamic>> rows, String? next, int? count})? _page;
  String? _error;
  bool _loading = false;
  Timer? _typing;
  int _asked = 0;

  List<Map<String, dynamic>> get _columns => _maps(widget.table['columns']);
  List<String> get _textCols => [
    for (final c in _columns)
      if (const {'text', 'phone', 'email'}.contains(c['type'])) _str(c['name']),
  ];

  @override
  void initState() {
    super.initState();
    _search.addListener(() {
      // A search a moment after the typing stops, back to its first page.
      _typing?.cancel();
      _typing = Timer(const Duration(milliseconds: 300), () {
        final words = _search.text.trim();
        if (words == _q) return;
        setState(() => (_q = words, _cursors = []));
        _load();
      });
    });
    _load();
  }

  @override
  void didUpdateWidget(TableRows old) {
    super.didUpdateWidget(old);
    if (old.reads != widget.reads) _load();
  }

  @override
  void dispose() {
    _typing?.cancel();
    _search.dispose();
    super.dispose();
  }

  /// Reads the page at [_cursors]; when it does not come the rows shown stay,
  /// so the page they are ([back], for Next and Previous) does too.
  Future<void> _load({List<String>? back}) async {
    final asked = ++_asked;
    setState(() => _loading = true);
    final filter = searchFilter(_q, _in.isNotEmpty ? [_in] : _textCols);
    try {
      final r = (await widget.auth.transport.send(
        'POST',
        '/v1/tables/${Uri.encodeComponent(_str(widget.table['id']))}/rows/query',
        body: {
          'limit': tablePage,
          'count': 'exact',
          if (_cursors.isNotEmpty) 'cursor': _cursors.last,
          'filters': ?(filter == null ? null : [filter]),
          if (_sort case final o?)
            'order': [
              {'column': o.column, 'desc': o.desc},
              {'column': 'id', 'desc': true},
            ],
        },
      ) as Map).cast<String, dynamic>();
      if (!mounted || asked != _asked) return;
      // The last row of a later page removed: the page before it.
      if (_cursors.isNotEmpty && _maps(r['rows']).isEmpty) return _before();
      setState(() {
        _page = (rows: _maps(r['rows']), next: r['next_cursor'] as String?, count: (r['count'] as num?)?.toInt());
        _error = null;
        _loading = false;
      });
    } on Object catch (e) {
      if (mounted && asked == _asked) setState(() => (_error = errorWords(e), _loading = false, _cursors = back ?? _cursors));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final cols = _columns;
    final views = {for (final c in cols) _str(c['name']): columnView(c, widget.shop)};
    String named(Map<String, dynamic> c) => _str(c['title']).isEmpty ? _str(c['name']) : _str(c['title']);
    final sortWords = _sort == null
        ? 'Newest first'
        : '${cols.where((c) => c['name'] == _sort!.column).map(named).firstOrNull ?? _sort!.column}, ${_sort!.desc ? 'high to low' : 'low to high'}';
    final page = _page;
    final title = _str(widget.table['title']).isNotEmpty ? _str(widget.table['title']) : _str(widget.table['name']);
    final textCols = _textCols;
    final inWords = _in.isEmpty ? 'Everything' : (cols.where((c) => c['name'] == _in).map((c) => _str(c['title']).isEmpty ? _str(c['name']) : _str(c['title'])).firstOrNull ?? _in);
    // On the table's screen, short, so both sit on one line under the box.
    Future<void> pickIn() async {
      final choices = [
        ('', 'Everything'),
        for (final c in cols)
          if (textCols.contains(c['name'])) (_str(c['name']), named(c)),
      ];
      final pick = await showTkPick(context, title: 'Search in', value: _in, choices: [for (final (v, w) in choices) (v, w, '')]);
      if (pick != null && pick != _in && mounted) {
        setState(() => (_in = pick, _cursors = []));
        unawaited(_load());
      }
    }

    Future<void> pickSort() async {
      final value = _sort == null ? '' : '${_sort!.column}:${_sort!.desc ? 'down' : 'up'}';
      final choices = [
        ('', 'Newest first'),
        for (final c in cols) ...[('${c['name']}:up', '${named(c)}, low to high'), ('${c['name']}:down', '${named(c)}, high to low')],
      ];
      final pick = await showTkPick(context, title: 'Sort', value: value, choices: [for (final (v, w) in choices) (v, w, '')]);
      if (pick == null || !mounted) return;
      final i = pick.lastIndexOf(':');
      setState(() => (_sort = pick.isEmpty ? null : (column: pick.substring(0, i), desc: pick.substring(i + 1) == 'down'), _cursors = []));
      unawaited(_load());
    }

    if (widget.cards) return _open(context, cols: cols, views: views, title: title, inWords: inWords, sortWords: sortWords, pickIn: textCols.length > 1 ? pickIn : null, pickSort: pickSort);
    final Widget searchIn = TkSmallButton(label: 'Search in: $inWords', semantics: 'Search in: $inWords', onPressed: pickIn);
    final Widget sortBtn = TkSmallButton(label: 'Sort: $sortWords', semantics: 'Sort: $sortWords', onPressed: pickSort);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (textCols.isNotEmpty) ...[
          TkSearchBox(
            controller: _search,
            hint: 'Search',
            margin: EdgeInsets.zero,
          ),
          if (textCols.length > 1)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Align(alignment: Alignment.centerLeft, child: searchIn),
            ),
          const SizedBox(height: 10),
        ],
        Padding(
          padding: const EdgeInsets.only(bottom: 10),
          child: Align(alignment: Alignment.centerLeft, child: sortBtn),
        ),
        if (page == null)
          if (_error != null) TkErrorBox(_error!) else const TkLoading(label: 'Loading rows…')
        else if (page.rows.isEmpty)
          TkEmpty(icon: 'tables', title: _q.isNotEmpty ? 'Nothing found for “$_q”' : 'No rows yet')
        else
          Semantics(
            container: true,
            label: '$title: its rows',
            explicitChildNodes: true,
            child: Opacity(
              opacity: _loading ? 0.6 : 1,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final r in page.rows)
                    () {
                      final first = cols.isEmpty ? null : cols.first;
                      final firstWords = first == null ? '' : cellWords(r[first['name']], views[first['name']] ?? 'text');
                      final rest = [
                        for (final c in cols.skip(1).take(4))
                          if (r[c['name']] != null && r[c['name']] != '')
                            '${_str(c['title']).isEmpty ? _str(c['name']) : _str(c['title'])}: ${cellWords(r[c['name']], views[c['name']] ?? 'text')}',
                      ];
                      final status = cols.where((c) => views[c['name']] == 'status' && cellText(r[c['name']]).isNotEmpty).firstOrNull;
                      return TkRow(
                        name: firstWords == '—' ? 'Row ${r['id']}' : firstWords,
                        letters: firstWords == '—' ? '#' : null,
                        sub: rest.join(' · '),
                        pill: status == null ? null : TkPill(cellText(r[status['name']]), tone: statusTone(cellText(r[status['name']]))),
                        onTap: widget.canEdit ? () => widget.onOpen(r) : null,
                      );
                    }(),
                ],
              ),
            ),
          ),
        if (_error != null && page != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkErrorBox(_error!)),
        if (page != null && (_cursors.isNotEmpty || page.rows.isNotEmpty))
          Padding(
            padding: const EdgeInsets.only(top: 10),
            child: Row(
              children: [
                Expanded(
                  child: Semantics(
                    liveRegion: true,
                    child: Text(_loading ? 'Loading…' : pageWords(_cursors.length, tablePage, page.rows.length, page.count), style: tkHint(t)),
                  ),
                ),
                TkSmallButton(
                  label: 'Previous',
                  semantics: 'Previous page',
                  onPressed: _loading || _cursors.isEmpty ? null : _before,
                ),
                const SizedBox(width: 8),
                TkSmallButton(
                  label: 'Next',
                  semantics: 'Next page',
                  onPressed: _loading || page.next == null ? null : _after,
                ),
              ],
            ),
          ),
      ],
    );
  }

  void _before() {
    final back = _cursors;
    setState(() => _cursors = back.sublist(0, back.length - 1));
    _load(back: back);
  }

  void _after() {
    final back = _cursors;
    setState(() => _cursors = [...back, _page!.next!]);
    _load(back: back);
  }

  /// The rows on the table's own page.
  Widget _open(
    BuildContext context, {
    required List<Map<String, dynamic>> cols,
    required Map<String, String> views,
    required String title,
    required String inWords,
    required String sortWords,
    required VoidCallback? pickIn,
    required VoidCallback pickSort,
  }) {
    final t = TkTheme.tokens(context);
    final page = _page;
    const room = EdgeInsets.symmetric(horizontal: 5, vertical: 14);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_textCols.isNotEmpty) TkSearchBox(controller: _search, hint: 'Search ${title.toLowerCase()}', margin: const EdgeInsets.only(bottom: 2)),
        Wrap(
          spacing: 14,
          children: [
            TkInWords(label: sortWords, semantics: 'Sort: $sortWords', icon: 'b-sort', worded: true, size: 15.5, room: room, onTap: pickSort),
            if (pickIn != null)
              TkInWords(label: _in.isEmpty ? 'In everything' : 'In $inWords', semantics: 'Search in: $inWords', icon: 'b-filter', worded: true, size: 15.5, room: room, onTap: pickIn),
          ],
        ),
        if (page == null)
          if (_error != null) TkNotLoaded('The rows did not load', why: _error!, onTry: _load) else const TkSkeleton(rows: 4, label: 'Loading rows…')
        else if (page.rows.isEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 30),
            child: _q.isEmpty
                ? TkEmpty(mark: 'b-table', ring: true, title: 'No rows yet', line: widget.canEdit ? 'Add the first with the plus at the top.' : null)
                : TkEmpty(mark: 'b-search', ring: true, title: 'Nothing found for “$_q”', line: _in.isEmpty ? null : 'It looked in $inWords only. Look in everything to find more.'),
          )
        else ...[
          Semantics(
            container: true,
            label: '$title: its rows',
            explicitChildNodes: true,
            child: Opacity(
              opacity: _loading ? 0.6 : 1,
              child: TkPanel(children: [for (final r in page.rows) _card(t, r, cols, views)]),
            ),
          ),
          TkPager(
            _loading ? 'Loading…' : pageWords(_cursors.length, tablePage, page.rows.length, page.count),
            only: _cursors.isEmpty && page.next == null,
            onBefore: _loading || _cursors.isEmpty ? null : _before,
            onAfter: _loading || page.next == null ? null : _after,
          ),
        ],
        if (_error != null && page != null) TkErrorBox(_error!),
      ],
    );
  }

  /// A row as the app's rows (calm, 21 December 2026): its face, its first
  /// column, and under it the next when it is words (a phone, an email)
  /// with the rest by their labels; the first money at the end, its state
  /// under it in words (coloured only when there is something to do).
  Widget _card(TkTokens t, Map<String, dynamic> r, List<Map<String, dynamic>> cols, Map<String, String> views) {
    final look = TkLook.of(context);
    String named(Map<String, dynamic> c) => _str(c['title']).isEmpty ? _str(c['name']) : _str(c['title']);
    String words(Map<String, dynamic> c) => c['type'] == 'phone' ? showPhone(cellWords(r[c['name']], 'text')) : cellWords(r[c['name']], views[c['name']] ?? 'text');
    final first = cols.firstOrNull;
    final firstWords = first == null ? '—' : words(first);
    final second = cols.length > 1 && const {'text', 'phone', 'email'}.contains(cols[1]['type']) && views[cols[1]['name']] != 'status' ? cols[1] : null;
    final rest = cols.skip(second == null ? 1 : 2).toList();
    final money = rest.where((c) => (views[c['name']] ?? '').startsWith('money')).firstOrNull;
    final status = rest.where((c) => views[c['name']] == 'status' && words(c) != '—').firstOrNull;
    final others = [
      for (final c in rest.take(4))
        if (c != money && c != status && words(c) != '—') '${named(c)} ${words(c)}',
    ];
    final state = status == null ? null : words(status);
    final stateInk = state == null
        ? null
        : switch (statusTone(state)) {
            CardTone.warn => look.orangeInk,
            CardTone.danger => look.redInk,
            _ => null,
          };
    final name = firstWords == '—' ? 'Row ${r['id']}' : firstWords;
    return TkListRow(
      title: name,
      letters: firstWords == '—' ? '#' : null,
      sub: [if (second != null && words(second) != '—') words(second), ...others].join(' · '),
      subLines: 2,
      amount: money == null ? null : words(money),
      amountSub: state == null ? null : state[0].toUpperCase() + state.substring(1),
      amountSubColor: stateInk,
      onTap: widget.canEdit ? () => widget.onOpen(r) : null,
    );
  }
}

/// A row changed, or a new one: a box for each column (the shop's photo
/// column is the Products tool's). Answers the diary line.
class RowForm extends StatefulWidget {
  const RowForm({
    super.key,
    required this.auth,
    required this.table,
    required this.row,
    required this.onSaved,
    this.onCancel,
    this.canEdit = true,
    this.photoColumn,
  });
  final Auth auth;
  final Map<String, dynamic> table;

  /// Null: a new row.
  final Map<String, dynamic>? row;
  final void Function(String? line) onSaved;
  final VoidCallback? onCancel;
  final bool canEdit;
  final String? photoColumn;

  @override
  State<RowForm> createState() => _RowFormState();
}

class _RowFormState extends State<RowForm> {
  late final List<Map<String, dynamic>> _cols = _maps(widget.table['columns']).where((c) => c['name'] != widget.photoColumn).toList();
  late final Map<String, TextEditingController> _boxes = {
    for (final c in _cols)
      _str(c['name']): TextEditingController(text: widget.row == null ? '' : cellText(widget.row![c['name']]))..addListener(() => setState(() {})),
  };

  String get _title => _str(widget.table['title']).isNotEmpty ? _str(widget.table['title']) : _str(widget.table['name']);
  String get _base => '/v1/tables/${Uri.encodeComponent(_str(widget.table['id']))}/rows';

  @override
  void dispose() {
    for (final c in _boxes.values) {
      c.dispose();
    }
    super.dispose();
  }

  Future<String?> _save() async {
    final row = widget.row;
    // Only what changed (a new row: what is filled in).
    final set = {
      for (final c in _cols)
        if (_boxes[c['name']]!.text != (row == null ? '' : cellText(row[c['name']]))) _str(c['name']): cellValue(_str(c['type']), _boxes[c['name']]!.text),
    };
    if (row != null) {
      if (set.isEmpty) return null;
      await widget.auth.transport.send('PATCH', '$_base/${Uri.encodeComponent('${row['id']}')}', body: {'set': set});
      return '$_title: a row changed';
    }
    await widget.auth.transport.send('POST', _base, body: {'row': set});
    return '$_title: a row added';
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final missing = widget.row == null && _cols.any((c) => c['required'] == true && _boxes[c['name']]!.text.trim().isEmpty);
    return TkToolForm(
      save: _save,
      onSaved: widget.onSaved,
      onCancel: widget.onCancel,
      saveWords: widget.row != null ? 'Save' : 'Add the row',
      ready: !missing,
      canEdit: widget.canEdit,
      children: [
        for (final c in _cols)
          TkKitField(
            label: '${_str(c['title']).isEmpty ? _str(c['name']) : _str(c['title'])}${c['required'] == true ? '' : ' (optional)'}',
            child: TkTextBox(
              controller: _boxes[c['name']]!,
              signed: const {'integer', 'number'}.contains(c['type']),
              phone: c['type'] == 'phone',
              lines: c['type'] == 'json' ? 3 : 1,
            ),
          ),
        if (widget.photoColumn != null) Text('Photos are added from Products, by whoever looks after the shop’s page.', style: tkHint(t)),
      ],
    );
  }
}

/// A row of a table over its page: its face and first column, each column
/// on a line of its own (money in naira, yes or no as two choices), and
/// under Save, Remove this row; a new one ([row] null), Cancel. Shuts with
/// true when something changed.
class _RowSheet extends StatefulWidget {
  const _RowSheet({required this.auth, required this.table, required this.row, required this.shop});
  final Auth auth;
  final Map<String, dynamic> table;
  final Map<String, dynamic>? row;
  final Map<String, dynamic>? shop;

  @override
  State<_RowSheet> createState() => _RowSheetState();
}

class _RowSheetState extends State<_RowSheet> with TkSending {
  late final String? _photo = _photoOf(widget.shop);
  late final List<Map<String, dynamic>> _cols = _maps(widget.table['columns']).where((c) => c['name'] != _photo).toList();
  late final Map<String, String> _start = {for (final c in _cols) _str(c['name']): _typed(c, widget.row?[c['name']])};
  late final Map<String, TextEditingController> _boxes = {
    for (final c in _cols) _str(c['name']): TextEditingController(text: _start[c['name']])..addListener(() => setState(() {})),
  };

  String get _title => _str(widget.table['title']).isNotEmpty ? _str(widget.table['title']) : _str(widget.table['name']);
  String get _base => '/v1/tables/${Uri.encodeComponent(_str(widget.table['id']))}/rows';

  /// How a column is drawn. A price or a cost while it is not known whether
  /// this is the shop's products (they may be kept in kobo) is the number as
  /// it is kept, never a guess at naira.
  String _view(Map<String, dynamic> c) {
    final view = columnView(c, widget.shop);
    return widget.shop == null && view == 'money:naira' && RegExp(r'^(price|cost)$', caseSensitive: false).hasMatch(_str(c['name'])) ? 'number' : view;
  }

  String _named(Map<String, dynamic> c) => _str(c['title']).isEmpty ? _str(c['name']) : _str(c['title']);

  /// A value as its box holds it: kobo as naira.
  String _typed(Map<String, dynamic> c, Object? v) {
    if (v == null) return '';
    final view = _view(c);
    if (view == 'money:kobo' && v is num) return '${v < 0 ? '-' : ''}${nairaText(v.abs().round())}';
    return view.startsWith('money') ? groupNaira(cellText(v)) : cellText(v);
  }

  /// What was typed, as the API takes it.
  Object? _value(Map<String, dynamic> c, String text) {
    final view = _view(c);
    if (!view.startsWith('money')) return cellValue(_str(c['type']), text);
    final s = text.replaceAll(RegExp(r'[₦,\s]'), '');
    if (s.isEmpty) return null;
    final minus = s.startsWith('-');
    final kobo = nairaKobo(minus ? s.substring(1) : s);
    if (kobo == null) throw FormProblem('${_named(c)} is not an amount.');
    if (view == 'money:kobo') return minus ? -kobo : kobo;
    return cellValue(_str(c['type']), s);
  }

  bool _removing = false;

  @override
  void dispose() {
    for (final c in _boxes.values) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _save() => sending(() async {
    // Only what changed (a new row: what is filled in).
    final set = {
      for (final c in _cols)
        if (_boxes[c['name']]!.text != _start[c['name']]) _str(c['name']): _value(c, _boxes[c['name']]!.text),
    };
    final row = widget.row;
    if (row == null) {
      await widget.auth.transport.send('POST', _base, body: {'row': set});
    } else {
      if (set.isEmpty) return false;
      await widget.auth.transport.send('PATCH', '$_base/${Uri.encodeComponent('${row['id']}')}', body: {'set': set});
    }
    return true;
  });

  Future<void> _remove() async {
    final gone = await askSure(
      context,
      title: 'Remove this row of $_title?',
      body: 'It cannot be brought back.',
      ok: 'Remove row',
      cancel: 'Keep it',
      danger: true,
      icon: 'b-trash',
    );
    if (!gone || !mounted) return;
    setState(() => _removing = true);
    await sending(() async {
      await widget.auth.transport.send('DELETE', '$_base/${Uri.encodeComponent('${widget.row!['id']}')}');
      return true;
    });
    if (mounted) setState(() => _removing = false);
  }

  Widget _box(Map<String, dynamic> c) {
    final box = _boxes[c['name']]!;
    final type = _str(c['type']);
    final view = _view(c);
    final label = '${_named(c)}${c['required'] == true ? '' : ' (optional)'}';
    if (type == 'boolean') {
      final on = switch (cellValue('boolean', box.text)) {
        true => 'true',
        false => 'false',
        _ => '',
      };
      return TkKitField(
        label: label,
        field: false,
        child: TkChoiceChips<String>(label: label, chips: const [('true', 'Yes'), ('false', 'No')], on: on, onPick: (v) => box.text = v == on && c['required'] != true ? '' : v),
      );
    }
    final money = view.startsWith('money');
    return TkKitField(
      label: label,
      child: TkTextBox(
        controller: box,
        money: money,
        prefix: money ? '₦' : null,
        signed: money || const {'integer', 'number'}.contains(type),
        phone: type == 'phone',
        email: type == 'email',
        theirs: true,
        lines: type == 'json' ? 3 : 1,
        hint: money ? '0' : (type == 'phone' ? '0803 123 4567' : null),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final row = widget.row;
    final missing = row == null && _cols.any((c) => c['required'] == true && _boxes[c['name']]!.text.trim().isEmpty);
    final first = _maps(widget.table['columns']).firstOrNull;
    final said = row == null || first == null ? '' : cellWords(row[first['name']], _view(first));
    final name = said.isEmpty || said == '—' ? 'Row ${row?['id']}' : said;
    // A short column with a yes or no after it, side by side.
    final boxes = <Widget>[];
    for (var i = 0; i < _cols.length; i++) {
      final short = const {'integer', 'number', 'date'}.contains(_cols[i]['type']);
      if (short && i + 1 < _cols.length && _cols[i + 1]['type'] == 'boolean') {
        boxes.add(TkTwoFields(_box(_cols[i]), _box(_cols[++i])));
      } else {
        boxes.add(_box(_cols[i]));
      }
    }
    return TkFormSheet(
      title: row == null ? 'Add a row' : name,
      crumb: row == null ? _title : null,
      sub: row == null ? null : 'A row of $_title',
      lead: row == null ? null : TkFace(name == said ? tkInitials(name) : '#', size: 56, name: name),
      fit: true,
      wrong: error,
      action: busy ? (_removing ? 'Removing…' : 'Saving…') : (row == null ? 'Add the row' : 'Save'),
      onAction: busy || missing ? null : () => unawaited(_save()),
      second: row == null ? 'Cancel' : 'Remove this row',
      secondUnder: true,
      secondDanger: row != null,
      onSecond: busy ? null : (row == null ? () => Navigator.of(context).pop(false) : () => unawaited(_remove())),
      children: [
        Padding(padding: const EdgeInsets.only(top: 8), child: TkFormGroup(children: boxes)),
        if (_photo != null) const TkSheetWords('Photos are added from Products, by whoever looks after the shop’s page.'),
      ],
    );
  }
}

/// The shop's own columns (price, cost, their unit, photo), when [table]
/// is its products table; empty when it is not, null when that is not known.
Future<Map<String, dynamic>?> _shopColumns(Auth auth, Map<String, dynamic> table) async {
  try {
    final sf = (await auth.transport.send('GET', '/v1/storefront') as Map).cast<String, dynamic>();
    if (sf['catalogue_table'] != table['id']) return const {};
    return (sf['catalogue_columns'] as Map?)?.cast<String, dynamic>() ?? const {};
  } on Object {
    return null;
  }
}

String? _photoOf(Map<String, dynamic>? shop) => _str(shop?['photo']).isEmpty ? null : _str(shop!['photo']);

/// The Tables tool's row, in its sheet: the table's rows, a row opened, a
/// row added.
class TableTool extends StatefulWidget {
  const TableTool({super.key, required this.auth, required this.table, required this.onSaved, this.canEdit = true});
  final Auth auth;
  final Map<String, dynamic> table;
  final void Function(String? line) onSaved;
  final bool canEdit;

  @override
  State<TableTool> createState() => _TableToolState();
}

class _TableToolState extends State<TableTool> {
  // Null: the rows; else the row open (an empty map: a new one).
  Map<String, dynamic>? _editing;
  Map<String, dynamic>? _shop;
  String? get _photo => _photoOf(_shop);

  bool get _edit => widget.canEdit && !isKept(widget.table);

  @override
  void initState() {
    super.initState();
    _shopColumns(widget.auth, widget.table).then((p) {
      if (mounted) setState(() => _shop = p);
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final editing = _editing;
    if (editing != null) {
      return RowForm(
        auth: widget.auth,
        table: widget.table,
        row: editing.isEmpty ? null : editing,
        onSaved: widget.onSaved,
        onCancel: () => setState(() => _editing = null),
        canEdit: _edit,
        photoColumn: _photo,
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Expanded(
          child: TkFormBody(
            children: [
              if (isKept(widget.table)) Text(keptMessage, style: tkHint(t)),
              TableRows(auth: widget.auth, table: widget.table, canEdit: _edit, shop: _shop, onOpen: (r) => setState(() => _editing = r)),
            ],
          ),
        ),
        if (_edit) sheetFoot(context, [TkCta(label: 'Add a row', onTap: () => setState(() => _editing = const {}))]),
      ],
    );
  }
}

/// Tables: every table, and a table's own screen.
class TablesPage extends StatefulWidget {
  const TablesPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<TablesPage> createState() => _TablesPageState();
}

class _TablesPageState extends State<TablesPage> {
  List<Map<String, dynamic>>? _tables;
  String? _error;
  bool _unavailable = false;

  @override
  void initState() {
    super.initState();
    _load();
    widget.auth.transport.send('GET', '/v1/tables/status').then((r) {
      if (mounted) setState(() => _unavailable = (r as Map)['available'] == false);
    }, onError: (Object _) {});
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/tables') as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_tables = _maps(r['tables']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _screen));

  Widget _screen(BuildContext context) {
    final list = _tables;
    return TkPageScreen(
      title: 'Tables',
      titleSize: 30,
      description: 'Your own lists, kept in rows. A new table and its columns are set up on the web.',
      onRefresh: _load,
      children: [
        if (_unavailable && (list == null || list.isEmpty))
          const TkEmpty(mark: 'b-table', ring: true, title: 'Tables are not available', line: 'No Xenibase is set up on this Taskiem. An owner can bring the business’s own Xenibase project, on the web.')
        else ...[
          if (_unavailable) const TkLocked('No Xenibase is set up on this Taskiem. An owner can bring the business’s own Xenibase project, on the web.', title: 'Tables are not available', loud: true),
          if (_error != null)
            if (list == null) TkNotLoaded('Your tables did not load', why: _error!, onTry: _load) else TkErrorBox(_error!),
          if (list == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading your tables…'),
          if (list != null && list.isEmpty) const TkEmpty(mark: 'b-table', ring: true, title: 'No tables yet', line: 'Ask Taskiem to make one, or make one on the web.'),
          if (list != null && list.isNotEmpty)
            TkPanel(
              inset: 56,
              children: [
                for (final x in list)
                  TkListRow(
                    title: _str(x['title']).isNotEmpty ? _str(x['title']) : _str(x['name']),
                    titleLines: 2,
                    icon: tableIcon(x),
                    sub: [
                      if (x['row_count'] != null) '${numberWords(x['row_count'] as num)} ${x['row_count'] == 1 ? 'row' : 'rows'}',
                      if (_str(x['description']).isNotEmpty) _str(x['description']),
                      if (isKept(x)) 'Kept by Taskiem, read only',
                    ].join(' · '),
                    subLines: 2,
                    trailing: const TkGoes(),
                    onTap: () async {
                      // Deleted there: the list read again.
                      await Navigator.of(context).push(
                        TkRoute<bool>(
                          pageBuilder: (_, _, _) => TablePage(auth: widget.auth, table: x),
                        ),
                      );
                      await _load();
                    },
                  ),
              ],
            ),
        ],
      ],
    );
  }
}

/// A table's icon, by what its name says it holds.
String tableIcon(Map<String, dynamic> table) {
  if (isKept(table)) return 'b-money';
  final n = '${_str(table['name'])} ${_str(table['title'])}'.toLowerCase();
  bool has(String words) => RegExp('\\b(?:$words)').hasMatch(n.replaceAll('_', ' '));
  if (has('customer|client|people|person|staff|member|contact|student|guest|supplier|vendor|rider')) return 'b-person';
  if (has('product|item|stock|goods|part|asset|material|menu')) return 'b-box';
  if (has('order|sale|invoice|receipt|expense|purchase|bill|payment')) return 'b-receipt';
  if (has('booking|appointment|event|visit|leave|reservation')) return 'b-calendar';
  if (has('deliver|trip|dispatch')) return 'b-truck';
  return 'b-list';
}

/// A table's own screen: its rows, a row added, changed, removed after yes.
class TablePage extends StatefulWidget {
  const TablePage({super.key, required this.auth, required this.table});
  final Auth auth;
  final Map<String, dynamic> table;

  @override
  State<TablePage> createState() => _TablePageState();
}

class _TablePageState extends State<TablePage> {
  int _reads = 0;
  bool _own = false;
  bool _busy = false;
  String? _error;
  String _said = '';
  Map<String, dynamic>? _shop;

  bool get _edit => widget.auth.can('table.edit') && !isKept(widget.table);
  String get _title => _str(widget.table['title']).isNotEmpty ? _str(widget.table['title']) : _str(widget.table['name']);

  @override
  void initState() {
    super.initState();
    _shopColumns(widget.auth, widget.table).then((p) {
      if (mounted) setState(() => _shop = p);
    });
    if (isKept(widget.table)) {
      widget.auth.transport.send('GET', '/v1/tables/status').then((r) {
        if (mounted) setState(() => _own = (r as Map)['own'] == true);
      }, onError: (Object _) {});
    }
  }

  String get _base => '/v1/tables/${Uri.encodeComponent(_str(widget.table['id']))}';

  /// Export CSV: the whole table, handed to the phone's share sheet.
  Future<void> _export() async {
    setState(() => (_busy = true, _error = null));
    try {
      final bytes = await widget.auth.transport.bytes('$_base/export?headings=titles');
      await handOffFile(Uint8List.fromList(bytes), '${widget.table['name']}.csv', 'text/csv', null);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  /// Import CSV: a file from the phone, its headers matched to the columns.
  Future<void> _import() async {
    final f = await pickTableFile();
    if (f == null || !mounted) return;
    final out = await showTkOpenSheet<String>(context, (_) => _ImportForm(auth: widget.auth, table: widget.table, file: f));
    if (out != null && mounted) setState(() => (_said = out, _reads++));
  }

  Future<void> _delete() async {
    final gone = await showTkOpenSheet<bool>(context, (_) => _DeleteTable(auth: widget.auth, table: widget.table));
    if (gone == true && mounted) {
      showTkToast(context, 'Deleted');
      Navigator.of(context).pop(true);
    }
  }

  Future<void> _open(Map<String, dynamic>? row) async {
    // As it is known now: its boxes keep one unit while it is open.
    final shop = _shop;
    final changed = await showTkOpenSheet<bool>(context, (_) => _RowSheet(auth: widget.auth, table: widget.table, row: row, shop: shop));
    if (changed == true && mounted) setState(() => _reads++);
  }

  /// ⋯: Export CSV, and for those who may change it Import CSV and Delete
  /// table.
  Future<void> _more() async {
    final pick = await showTkActs(
      context,
      title: _title,
      rows: [
        (key: 'export', words: 'Export CSV', sub: 'Every row, to share or save', icon: 'b-download', danger: false),
        if (_edit) (key: 'import', words: 'Import CSV', sub: 'Add rows from a file', icon: 'b-upload', danger: false),
        if (_edit) (key: 'delete', words: 'Delete table', sub: 'Every row goes. There is no undo', icon: 'b-trash', danger: true),
      ],
    );
    if (!mounted || _busy) return;
    switch (pick) {
      case 'export':
        await _export();
      case 'import':
        await _import();
      case 'delete':
        await _delete();
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _screen));

  Widget _screen(BuildContext context) => TkPageScreen(
    title: _title,
    titleSize: 30,
    backLabel: 'Back to Tables',
    onRefresh: () async => setState(() => _reads++),
    action: Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        TkHeadButton(icon: 'b-more', label: 'More about $_title', onTap: _more),
        if (_edit) ...[const SizedBox(width: 6), TkHeadButton(icon: 'b-plus', label: 'Add a row', primary: true, onTap: () => _open(null))],
      ],
    ),
    children: [
      // The table's own description, one grey line (the head's ⋯ is its
      // More: Export, Import, Delete).
      if (_str(widget.table['description']).isNotEmpty) TkQuiet(_str(widget.table['description'])),
      if (isKept(widget.table))
        TkLocked('Rows are added by Taskiem and cannot be changed or deleted. Corrections are new rows.${_own ? ' $keptOwnNote' : ''}', title: 'Kept by Taskiem', loud: true),
      if (_said.isNotEmpty) TkSaid([_said]),
      if (_error != null) TkErrorBox(_error!),
      TableRows(auth: widget.auth, table: widget.table, canEdit: _edit, shop: _shop, onOpen: _open, reads: _reads, cards: true),
    ],
  );
}

/// Picks a CSV from the phone's files (a test stands in for it).
typedef TableFilePick = Future<({String name, Uint8List bytes})?> Function();

TableFilePick pickTableFile = () async {
  final x = await stepOut(
    () => openFile(
      acceptedTypeGroups: const [
        XTypeGroup(
          label: 'CSV',
          extensions: ['csv'],
          mimeTypes: ['text/csv', 'text/comma-separated-values'],
          uniformTypeIdentifiers: ['public.comma-separated-values-text'],
        ),
      ],
    ),
  );
  if (x == null) return null;
  return (name: x.name, bytes: await x.readAsBytes());
};

/// Import CSV: the file's headers that match no column, matched by the
/// person (or left out); then imported.
class _ImportForm extends StatefulWidget {
  const _ImportForm({required this.auth, required this.table, required this.file});
  final Auth auth;
  final Map<String, dynamic> table;
  final ({String name, Uint8List bytes}) file;

  @override
  State<_ImportForm> createState() => _ImportFormState();
}

class _ImportFormState extends State<_ImportForm> with TkSending {
  late final List<String> _header = csvHeader(utf8.decode(widget.file.bytes, allowMalformed: true));
  final Map<String, String> _mapping = {};

  List<Map<String, dynamic>> get _cols => _maps(widget.table['columns']);

  Future<void> _import() => sending(() async {
    final out =
        (await widget.auth.transport.upload(
          '/v1/tables/${Uri.encodeComponent(_str(widget.table['id']))}/import',
          bytes: widget.file.bytes,
          filename: widget.file.name,
          type: 'text/csv',
          fields: {if (_mapping.isNotEmpty) 'mapping': jsonEncode(_mapping)},
        ) as Map?)?.cast<String, dynamic>() ??
        const {};
    return importedWords(out);
  });

  @override
  Widget build(BuildContext context) {
    final problem = importError(_header, _cols, _mapping);
    final unmatched = matchHeaders(_header, _cols).unmatched;
    String named(String c) => _cols.where((x) => x['name'] == c).map((x) => _str(x['title']).isEmpty ? c : _str(x['title'])).firstOrNull ?? c;
    // What stops it now, over what the last try said.
    final wrong = problem ?? error;
    return TkFormSheet(
      title: 'Import ${widget.file.name}',
      crumb: _str(widget.table['title']).isNotEmpty ? _str(widget.table['title']) : _str(widget.table['name']),
      sub: 'A header row naming the columns, in any case; up to 5,000 rows.',
      fit: true,
      wrong: wrong,
      action: busy ? 'Importing…' : 'Import',
      onAction: busy || problem != null ? null : () => unawaited(_import()),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        if (unmatched.isNotEmpty) ...[
          const SizedBox.shrink(),
          TkFormGroup(
            children: [
              Semantics(
                header: true,
                child: Text(
                  unmatched.length == 1 ? 'One name in the file matches no column' : '${unmatched.length} names in the file match no column',
                  style: tkText(size: 15, weight: 600, lineHeight: 1.35, color: TkTheme.tokens(context).muted),
                ),
              ),
              for (final h in unmatched)
                TkKitField(
                  field: false,
                  label: '“$h” goes in',
                  child: TkPickBox(
                    label: '“$h” goes in: ${!_mapping.containsKey(h) ? 'none chosen' : (_mapping[h]!.isEmpty ? 'left out' : named(_mapping[h]!))}',
                    shown: !_mapping.containsKey(h) ? 'Choose a column, or leave it out' : (_mapping[h]!.isEmpty ? 'Leave it out' : named(_mapping[h]!)),
                    empty: !_mapping.containsKey(h),
                    onTap: () async {
                      final v = await showTkPick(
                        context,
                        title: '“$h” goes in',
                        value: _mapping[h],
                        choices: [('', 'Leave it out', ''), for (final c in _cols) (_str(c['name']), named(_str(c['name'])), '')],
                      );
                      if (v != null && mounted) setState(() => _mapping[h] = v);
                    },
                  ),
                ),
            ],
          ),
        ],
      ],
    );
  }
}

/// Delete table: there is no undo, so its name is typed to confirm.
class _DeleteTable extends StatefulWidget {
  const _DeleteTable({required this.auth, required this.table});
  final Auth auth;
  final Map<String, dynamic> table;

  @override
  State<_DeleteTable> createState() => _DeleteTableState();
}

class _DeleteTableState extends State<_DeleteTable> with TkSending {
  final _typed = TextEditingController();

  @override
  void initState() {
    super.initState();
    _typed.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _typed.dispose();
    super.dispose();
  }

  Future<void> _delete() => sending(() async {
    await widget.auth.transport.send('DELETE', '/v1/tables/${Uri.encodeComponent(_str(widget.table['id']))}', body: {'confirm': _str(widget.table['name'])});
    return true;
  });

  @override
  Widget build(BuildContext context) {
    final name = _str(widget.table['name']);
    final title = _str(widget.table['title']).isNotEmpty ? _str(widget.table['title']) : name;
    // The name the owner sees, or the one workflows use.
    final sure = {title.trim().toLowerCase(), name}.contains(_typed.text.trim().toLowerCase());
    return TkMiddleSheet(
      icon: 'b-trash',
      face: const TkSureIcon('b-trash', danger: true),
      title: 'Delete $title?',
      line: 'Every row goes with it. There is no undo.',
      footer: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkCta(label: busy ? 'Deleting…' : 'Delete table', danger: true, onTap: busy || !sure ? null : () => unawaited(_delete())),
          const SizedBox(height: 6),
          TkGhostButton(label: 'Keep it', onTap: () => Navigator.of(context).pop(false)),
        ],
      ),
      children: [
        const SizedBox(height: 20),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Type $title to confirm',
              child: TkTextBox(controller: _typed, plain: true),
            ),
          ],
        ),
        if (error case final e?) TkErrorBox(e),
      ],
    );
  }
}
