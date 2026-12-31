// A shop's stock (M6 part T; web/src/pages/StorefrontStock.tsx, lib/
// stock.ts; docs/stock.md), opened from Stock's or Products' "Open stock":
// today's sales (Record a sale, a terminal's sale said), what is low, each
// stock item with what it is sold as (S2, docs/spec/what-a-business-buys.md
// §4.5) and Record stock, Change and its History, and every change kept.

import 'dart:async' show unawaited;
import 'dart:math' as math;

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ListStockItemsResponse, StockItemRow;
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show TkMoneyField, TkStepper;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart' show TkChips, TkFormGroup, TkFormSheet, TkHeadButton, TkListRow, TkRoute, TkSection, tkPush;
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_stock.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkGhostButton, TkKitField, TkSheet;
import '../kit/shop_art.dart' show TkGoodsArt;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'book_sheet.dart' show dayLabel, whenLabel;
import 'code_scanner.dart';
import 'groups.dart' show pickOneOf;
import 'product_form.dart' show SaveKey, pricesNotYours, sizesWords;
import 'purchases_page.dart' show PurchasesCard, SuppliesPage;
import 'sale_page.dart';
import 'stock_items.dart';
import 'things_page.dart' show ThingsPage;
import 'tools.dart' show tileLetters;
import 'words.dart' show CardTone, dayKey, naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int? _int(Object? v) => (v as num?)?.toInt();

/// stock.ts plural: bag, bags; box, boxes; battery, batteries.
String plural(String unit) {
  final l = unit.toLowerCase();
  if (RegExp(r'(s|x|ch|sh)$').hasMatch(l)) return l.endsWith('s') && !l.endsWith('ss') ? unit : '${unit}es';
  if (RegExp(r'[^aeiou]y$').hasMatch(l)) return '${unit.substring(0, unit.length - 1)}ies';
  return '${unit}s';
}

/// stock.ts quantity: "12 bags", "1 carton", "4".
String stockQuantity(int n, String? unit) {
  final u = unit?.trim() ?? '';
  return u.isEmpty ? '$n' : '$n ${n.abs() == 1 ? u : plural(u)}';
}

/// stock.ts stockLine: "48 cartons", "No count".
String stockLine(Map<String, dynamic> it) => _int(it['stock']) == null ? 'No count' : stockQuantity(_int(it['stock'])!, it['unit'] as String?);

/// stock.ts REASON: why a change was made.
const reasons = {
  'order': 'Order',
  'sale': 'Sold',
  'received': 'Received',
  'adjustment': 'Adjusted',
  'count': 'Counted',
  'moved': 'Moved',
};

/// What a change did: "Indomie −2", "Rice +20", "Indomie: counted 6".
String movementTitle(Map<String, dynamic> m) {
  final n = _int(m['change']) ?? _int(m['delta']) ?? _int(m['set_to']) ?? 0;
  if (m['reason'] == 'count') return '${m['item']}: counted ${_int(m['set_to']) ?? _int(m['after']) ?? n}';
  return '${m['item']} ${n < 0 ? '−${-n}' : '+$n'}';
}

/// Why, when, what from ("Sold · Thu 12 Nov, 10:00 · SL-1"); a count says
/// what it was before. What it left stands at the row's end.
String movementSub(Map<String, dynamic> m) {
  final parts = [?reasons[m['reason']], whenLabel((m['done_at'] ?? m['created_at']) as String? ?? '')];
  if (m['reason'] == 'count' && m['before'] != null) parts.add('was ${m['before']}');
  if ((_int(m['short']) ?? 0) > 0) parts.add('${m['short']} more asked for than there was');
  if ((m['reference'] as String? ?? '').isNotEmpty) parts.add(m['reason'] == 'order' ? 'order ${m['reference']}' : m['reference'] as String);
  if ((m['note'] as String? ?? '').isNotEmpty) parts.add(m['note'] as String);
  if ((m['by_name'] as String? ?? '').isNotEmpty) parts.add('by ${m['by_name']}');
  return parts.join(' · ');
}

const _saleHow = {'cash': 'Cash', 'transfer': 'Transfer', 'pos': 'POS', 'credit': 'On credit'};

/// stock.ts byHowLine: "Cash ₦12,000 · Transfer ₦5,000".
String byHowLine(Map<String, dynamic> day) {
  final by = (day['by_how'] as Map?)?.cast<String, dynamic>() ?? const {};
  return [
    for (final h in _saleHow.keys)
      if ((_int(by[h]) ?? 0) > 0) '${_saleHow[h]} ${naira(_int(by[h])!)}',
  ].join(' · ');
}

/// stock.ts saleTitle: what was sold.
String saleTitle(Map<String, dynamic> s) =>
    [for (final l in _maps(s['lines'])) '${stockQuantity(_int(l['quantity']) ?? 0, l['unit'] as String?)} ${l['item']}'].join(', ');

/// stock.ts saleSub: when, how paid, whether its money came, its reference.
String saleSub(Map<String, dynamic> s) {
  final parts = [whenLabel(s['sold_at'] as String? ?? ''), _saleHow[s['paid_how']] ?? '${s['paid_how']}'];
  if (s['status'] == 'waiting') {
    parts.add(s['paid_how'] == 'pos' ? 'waiting for the terminal’s report' : 'waiting for the transfer');
  } else if (s['status'] == 'matched') {
    parts.add('money came in');
  }
  parts.add(s['reference'] as String? ?? '');
  final short = ((s['short'] as List?) ?? const []).whereType<String>().toList();
  if (short.isNotEmpty) parts.add('more ${short.join(', ')} sold than counted');
  if ((s['note'] as String? ?? '').isNotEmpty) parts.add(s['note'] as String);
  return parts.join(' · ');
}

/// orders.ts feeKobo: "" is 0; null when not money.
int? feeKobo(String text) {
  final t = text.replaceAll(RegExp(r'[₦,\s]'), '');
  if (t.isEmpty) return 0;
  if (!RegExp(r'^\d+(\.\d{1,2})?$').hasMatch(t)) return null;
  return (double.parse(t) * 100).round();
}

/// orders.ts feeInput: kobo as typed, "8500", "8500.50".
String feeInput(int kobo) => kobo % 100 == 0 ? '${kobo ~/ 100}' : '${kobo ~/ 100}.${(kobo % 100).toString().padLeft(2, '0')}';

/// [feeInput] as a money box shows it once typed in: "8,500".
String feeTyped(int kobo) => naira(kobo).replaceFirst('₦', '');

int? _whole(String v) => RegExp(r'^\d+$').hasMatch(v.trim()) ? int.parse(v.trim()) : null;

/// What the stock is worth at cost: each counted item's count by its cost
/// price (sizes counted on their own rows).
int stockValue(List<Map<String, dynamic>> items) =>
    items.fold(0, (n, i) => n + ((_int(i['stock']) ?? 0) > 0 && (_int(i['cost_kobo']) ?? 0) > 0 ? _int(i['stock'])! * _int(i['cost_kobo'])! : 0));

/// An amount short, for a tile: "₦1.24M", "₦86.5k", else as it is.
String compactNaira(int kobo) {
  final n = kobo / 100;
  if (n >= 1000000) return '₦${(n / 1000000).toStringAsFixed(n >= 10000000 ? 1 : 2).replaceAll(RegExp(r'\.?0+$'), '')}M';
  if (n >= 100000) return '₦${(n / 1000).toStringAsFixed(0)}k';
  return naira(kobo);
}

/// Today's sales by the hour they were sold (Lagos), 24 of them.
List<double> salesByHour(List<Map<String, dynamic>> sales) {
  final out = List<double>.filled(24, 0);
  for (final x in sales) {
    final d = DateTime.tryParse(x['sold_at'] as String? ?? '');
    if (d == null) continue;
    out[d.toUtc().add(const Duration(hours: 1)).hour] += (_int(x['amount_kobo']) ?? 0).toDouble();
  }
  return out;
}

/// A stock item's picture: its drawing, or its letters on its own colour.
Widget _art(String name, [double side = 46]) => TkGoodsArt(name, letters: tileLetters(name), side: side);

class StockPage extends StatelessWidget {
  const StockPage({super.key, required this.auth, this.backLabel = 'Back'});
  final Auth auth;

  /// "Back to Orders": the head's link says where it goes back to.
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md): the page is under it,
  // whatever opens it.
  @override
  Widget build(BuildContext context) => TkOpen(child: _StockPageOpen(this));
}

class _StockPageOpen extends StatefulWidget {
  const _StockPageOpen(this.page);
  final StockPage page;

  @override
  State<_StockPageOpen> createState() => _StockPageState();
}

class _StockPageState extends State<_StockPageOpen> {
  StockPage get _page => widget.page;
  Map<String, dynamic>? _view;

  /// The stock items (GET /v1/stock/stock-items), every one: the filter
  /// picks among them here, so the tiles keep the whole stock.
  ListStockItemsResponse? _list;
  String? _listError;
  StockShow _show = StockShow.all;
  Map<String, dynamic>? _sales;

  /// Another day's sales, to look at or to undo a wrong one of them: which
  /// ("2026-12-28"; empty, today) and what it sold.
  String _soldOn = '';
  Map<String, dynamic>? _soldThen;
  String? _soldError;
  List<Map<String, dynamic>>? _moves;

  /// The latest shelf count, for its tile.
  Map<String, dynamic>? _lastCount;
  String? _error;
  String _item = '';
  String _itemName = 'The item';
  String _reason = '';
  bool _busy = false;

  Transport get _t => _page.auth.transport;

  @override
  void initState() {
    super.initState();
    _reload();
  }

  String _why(Object e) => e is ApiError ? e.words : 'You’re offline. This shows when you’re back online.';

  /// Each pull: the orders card is read again too.
  int _round = 0;

  Future<void> _reload() async {
    try {
      final v = await _t.send('GET', '/v1/stock') as Map<String, dynamic>;
      if (!mounted) return;
      setState(() => (_view = v, _error = null));
      if (v['keeps_stock'] == true) {
        try {
          final l = await _page.auth.api.listStockItems();
          if (mounted) setState(() => (_list = l, _listError = null));
        } on Object catch (e) {
          if (mounted) setState(() => _listError = _why(e));
        }
        final s = await _t.send('GET', '/v1/stock/sales');
        if (mounted) setState(() => _sales = (s as Map?)?.cast<String, dynamic>());
        if (_soldOn.isNotEmpty) await _loadThen();
        try {
          final c = (await _t.send('GET', '/v1/stock/counts') as Map).cast<String, dynamic>();
          if (mounted) setState(() => _lastCount = _maps(c['counts']).firstOrNull);
        } on Object {
          // No tile; the counts card says why.
        }
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = _why(e));
    }
    await _loadMoves();
  }

  Future<void> _loadThen() async {
    final on = _soldOn;
    try {
      final s = await _t.send('GET', '/v1/stock/sales', query: {'day': on});
      if (mounted && on == _soldOn) setState(() => (_soldThen = (s as Map?)?.cast<String, dynamic>(), _soldError = null));
    } on Object catch (e) {
      if (mounted && on == _soldOn) setState(() => _soldError = _why(e));
    }
  }

  Future<void> _pickSoldOn() async {
    final now = DateTime.now();
    final today = DateTime.tryParse(_sales?['day'] as String? ?? '') ?? DateTime(now.year, now.month, now.day);
    final d = await showDatePicker(context: context, initialDate: DateTime.tryParse(_soldOn) ?? today, firstDate: DateTime(today.year - 3), lastDate: today);
    if (d == null || !mounted) return;
    setState(() => (_soldOn = dayKey(d) == dayKey(today) ? '' : dayKey(d), _soldThen = null, _soldError = null));
    if (_soldOn.isNotEmpty) await _loadThen();
  }

  Future<void> _loadMoves() async {
    // A filter changed while the last was asked: only the newest is shown.
    final asked = ++_movesAsked;
    try {
      final r = await _t.send(
        'GET',
        '/v1/stock/movements',
        query: {'limit': '50', if (_item.isNotEmpty) 'item': _item, if (_reason.isNotEmpty) 'reason': _reason},
      );
      if (mounted && asked == _movesAsked) setState(() => (_moves = _maps((r as Map)['movements']), _movesFailed = false));
    } on Object catch (e) {
      if (mounted && asked == _movesAsked) setState(() => (_error = _why(e), _movesFailed = _moves == null));
    }
  }

  int _movesAsked = 0;

  /// The changes could not be read at all (why is at the page's top).
  bool _movesFailed = false;

  Future<void> _setup() async {
    setState(() => _busy = true);
    try {
      await _t.send('POST', '/v1/stock/setup', body: const {});
      if (mounted) showTkToast(context, 'Stock is on');
      await _reload();
    } on Object catch (e) {
      if (mounted) setState(() => _error = _why(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _open(Widget form) async {
    final saved = await showTkOpenSheet<bool>(context, (_) => form);
    if (saved == true) await _reload();
  }

  void _sale(List<Map<String, dynamic>> items, [Map<String, dynamic>? entry]) => _open(_SaleForm(auth: _page.auth, items: _sold(items), entry: entry));

  /// What is sold: a thing only counted or used has no sale.
  List<Map<String, dynamic>> _sold(List<Map<String, dynamic>> items) => [for (final it in items) if (it['material'] != true) it];

  /// Who only looks (an auditor, a viewer) is offered nothing to change.
  bool get _edits => _page.auth.can('table.edit');

  /// Every change of one item, brought into view.
  final _changes = GlobalKey();
  Future<void> _history(String id) async {
    setState(() => _item = id);
    final at = _changes.currentContext;
    if (at != null) unawaited(Scrollable.ensureVisible(at, duration: const Duration(milliseconds: 300), alignment: 0.05));
    await _loadMoves();
  }

  /// Say what a terminal's sale was.
  Widget _say(Map<String, dynamic> u, List<Map<String, dynamic>> items, String semantics) =>
      TkInWords(label: 'Say', size: 15, semantics: semantics, onTap: _sold(items).isEmpty || !_edits ? null : () => _sale(items, u));

  @override
  Widget build(BuildContext context) {
    final v = _view;
    final keeps = v?['keeps_stock'] == true;
    final items = _maps(v?['items']);
    final list = _list;
    final rows = list?.items ?? const <StockItemRow>[];
    final low = rows.where((r) => r.low).toList();
    final value = list?.valueKobo ?? stockValue(items);
    final sales = _sales;
    final look = TkLook.of(context);
    return TkPageScreen(
      title: 'Stock',
      titleSize: 30,
      backLabel: _page.backLabel,
      description: 'Your items and how many are left. Every change is kept, so a count can always be explained.',
      onRefresh: () async {
        setState(() => _round++);
        await _reload();
      },
      hero: (v == null || keeps) && !(_error != null && sales == null) ? _today(sales, items) : null,
      // Adding a stock item changes the business's tables: table.edit.
      action: keeps && _page.auth.can('table.edit') ? TkHeadButton(icon: 'b-plus', label: 'Add something to count', onTap: _add) : null,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (v == null && _error == null) const TkQuiet('Loading your stock…'),
        if (v != null && !keeps) _start(v),
        if (keeps) ...[
          // The stock items did not load: say so, never "nothing is low".
          if (_listError case final e?) TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'What you count did not load', sub: e, color: look.red, subLines: 3),
          () {
            final unsold = _maps(sales?['unsold']);
            final unsoldKobo = unsold.fold(0, (n, u) => n + (_int(u['amount_kobo']) ?? 0));
            final c = _lastCount;
            final lost = c == null ? 0 : (_int(c['lost_kobo']) ?? 0);
            return TkSection(
              title: 'Needs a look',
              inset: 56,
              children: [
                if (unsold.isNotEmpty)
                  TkListRow(
                    title: unsold.length == 1 ? '1 terminal sale to explain' : '${unsold.length} terminal sales to explain',
                    titleLines: 2,
                    sub: '${naira(unsoldKobo)} · say what was sold',
                    icon: 'b-cash',
                    // Say: the oldest first (as drawn).
                    trailing: _say(unsold.first, items, 'Say what the terminal sales were, the oldest first'),
                  ),
                if (_listError == null)
                  TkListRow(
                    title: low.isEmpty ? 'Nothing low' : 'Low: order ${low.length}',
                    sub: low.isEmpty ? 'Nothing at its low level' : 'To reach your levels',
                    icon: 'b-box',
                    amount: low.isEmpty ? null : (low.length == 1 ? '1 item' : '${low.length} items'),
                    amountColor: look.orangeInk,
                    semanticsLabel: low.isEmpty ? 'Low on stock: none' : 'Low on stock: ${low.length}. Order them',
                    onTap: low.isEmpty ? null : () => _supplies(items),
                  ),
                if (c != null)
                  TkListRow(
                    title: 'Last count',
                    sub: '${whenLabel(c['counted_at'] as String? ?? '')} · ${_maps(c['lines']).length == 1 ? '1 item' : '${_maps(c['lines']).length} items'}${(c['reason'] as String? ?? '').isNotEmpty ? ' · ${c['reason']}' : ''}',
                    icon: 'b-check-ring',
                    amountKobo: lost > 0 ? lost : null,
                    amount: lost > 0 ? null : 'Nothing missing',
                    amountColor: lost > 0 ? look.redInk : null,
                    status: lost > 0 ? 'missing' : null,
                    statusTone: CardTone.danger,
                    semanticsLabel: 'Last count: ${lost > 0 ? '${naira(lost)} missing' : 'nothing missing'}',
                  ),
                TkListRow(
                  title: 'At cost',
                  sub: 'On your shelves',
                  icon: 'b-bars',
                  amountKobo: value,
                  summary: true,
                  semanticsLabel: 'Your stock at cost: ${naira(value)}',
                ),
              ],
            );
          }(),
          if (_listError == null)
            TkSection(
              title: 'Running low',
              count: low.length,
              trailing: low.isEmpty || !_edits ? null : TkInWords(label: 'Order them', size: 15, semantics: 'Order what is low', onTap: () => _supplies(items)),
              empty: rows.any((r) => r.lowLevel != null)
                  ? 'Nothing is at or below its low level.'
                  : 'Give what you count a low level, and it shows here when it runs low.',
              children: [for (final r in low) _stockRow(look, r, items)],
            ),
          PurchasesCard(key: const ValueKey('purchases'), auth: _page.auth, items: items, onChanged: _reload, round: _round),
          if (sales != null) ..._salesLists(sales, items),
          _stockItems(look, rows, items),
          _CountsCard(key: const ValueKey('counts'), auth: _page.auth, items: items, onChanged: _reload),
          // Things we have (§5.3): what is kept track of, not counted.
          if (_page.auth.can('table.read'))
            TkSection(
              key: const ValueKey('things'),
              title: 'Kept, not counted',
              inset: 56,
              children: [
                TkListRow(
                  title: 'Things we have',
                  sub: 'Machines, tools, furniture: one row each',
                  icon: 'b-hash',
                  trailing: TkIcon('chevron', size: 20, color: TkTheme.tokens(context).muted),
                  onTap: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => ThingsPage(auth: _page.auth, backLabel: 'Back to Stock'))),
                ),
              ],
            ),
          _everyChange(items),
        ],
      ],
    );
  }

  /// Before stock is on: what it does, and the one button that starts it.
  Widget _start(Map<String, dynamic> v) {
    final t = TkTheme.tokens(context);
    return Column(
      children: [
        const SizedBox(height: 84),
        Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [for (final (i, n) in const ['Rice', 'Indomie', 'Ankara shirt'].indexed) ...[if (i > 0) const SizedBox(width: 14), TkGoodsArt(n, letters: tileLetters(n), side: 70)]],
        ),
        const SizedBox(height: 26),
        Semantics(
          header: true,
          child: Text('Keep your stock here', textAlign: TextAlign.center, style: tkOpenType('Keep your stock here', size: 26, lineHeight: 1.2, color: t.text)),
        ),
        const SizedBox(height: 12),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12),
          child: Text.rich(
            TextSpan(
              text: v['catalogue'] != null
                  ? 'Taskiem counts what you sell from your ${v['catalogue']} table, and what you only use, each change with its reason.'
                  : 'Taskiem makes a products table for what you sell, and counts it and what you only use, each change with its reason. You need no page for it.',
              children: [
                const TextSpan(text: ' On WhatsApp, send '),
                TextSpan(text: 'add 20 yards of ankara fabric', style: tkStandOut(t.text)),
                const TextSpan(text: '.'),
              ],
            ),
            textAlign: TextAlign.center,
            style: tkText(size: 15.5, lineHeight: 1.5, color: t.muted),
          ),
        ),
        const SizedBox(height: 26),
        SizedBox(width: double.infinity, child: TkCta(label: 'Keep my stock', onTap: _busy ? null : _setup)),
      ],
    );
  }

  /// Every change kept, newest first, by reason; one item's on asking.
  Widget _everyChange(List<Map<String, dynamic>> items) {
    final units = {for (final i in items) i['id']: i['unit'] as String?};
    return Column(
      key: _changes,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSection(
          title: _item.isNotEmpty ? '${items.where((i) => i['id'] == _item).map((i) => i['name']).firstOrNull ?? _itemName}: every change' : 'Every change',
          trailing: TkInWords(
            label: _reason.isEmpty ? 'Every reason' : reasons[_reason]!,
            size: 15,
            caret: true,
            semantics: 'Why: ${_reason.isEmpty ? 'Every reason' : reasons[_reason]}',
            onTap: () async {
              final r = await pickOneOf(
                context,
                title: 'Why',
                value: _reason,
                open: true,
                choices: [('', 'Every reason', ''), for (final e in reasons.entries) (e.key, e.value, '')],
              );
              if (r == null || !mounted) return;
              setState(() => _reason = r);
              _loadMoves();
            },
          ),
          lead: _item.isEmpty
              ? null
              : TkWordsLine(
                  TkInWords(
                    label: 'Every item',
                    size: 15,
                    onTap: () {
                      setState(() => _item = '');
                      _loadMoves();
                    },
                  ),
                ),
          empty: _moves != null ? 'No changes yet.' : (_movesFailed ? 'Could not be read. Pull to try again.' : 'Loading…'),
          children: [
            for (final m in _moves ?? const <Map<String, dynamic>>[])
              TkListRow(
                title: movementTitle(m),
                titleLines: 2,
                sub: movementSub(m),
                subLines: 3,
                leading: _art(m['item'] as String? ?? ''),
                amount: _int(m['after']) == null ? null : stockQuantity(_int(m['after'])!, units[m['item_id']]),
              ),
          ],
        ),
      ],
    );
  }

  Future<void> _supplies(List<Map<String, dynamic>> items) async {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => SuppliesPage(auth: _page.auth, items: items, backLabel: 'Back to Stock')));
    if (!mounted) return;
    setState(() => _round++);
    await _reload();
  }

  /// Add something to count: a stock item, asking Do you sell it?
  Future<void> _add() async {
    final name = await showTkOpenSheet<String>(context, (_) => AddToCountSheet(auth: _page.auth));
    if (name == null || !mounted) return;
    showTkToast(context, '$name added');
    await _reload();
  }

  /// What the forms of a stock item act on, as GET /v1/stock has it: the
  /// product it is sold as (its row id), or the material itself; its
  /// count, unit, cost, levels and supplier the stock item's.
  Map<String, dynamic> _asItem(StockItemRow r, List<Map<String, dynamic>> items) {
    final key = r.soldAs.isEmpty ? r.id : r.soldAs.first.productId;
    final had = items.where((i) => i['id'] == key).firstOrNull;
    return {
      ...?had,
      'id': key,
      'name': had?['name'] ?? r.name,
      'material': r.soldAs.isEmpty,
      'stock': r.count,
      'unit': r.unit,
      'cost_kobo': r.costKobo,
      'reorder_level': r.lowLevel,
      'target_level': r.targetLevel,
      'supplier': r.supplier,
      'low': r.low,
      'suggest': r.suggest,
      'level': stockLevel(r),
      'sold_line': r.soldAs.isEmpty ? 'Not sold' : (r.soldAs.length > 1 || r.soldAs.first.uses > 1 ? soldAsLine(r) : 'Sold'),
    };
  }

  /// What you count (§4.5): All, Sold or Not sold; each stock item with
  /// what it is sold as, a product's sizes and colours under it.
  Widget _stockItems(TkLook look, List<StockItemRow> rows, List<Map<String, dynamic>> items) {
    final shown = rows.where((r) => shows(_show, r)).toList();
    final none = switch (_show) {
      StockShow.all => 'Nothing yet. Add what you sell, or what you only use, and how many you have.',
      StockShow.sold => 'Nothing you count is sold yet.',
      StockShow.notSold => 'Nothing here: fabric or packaging you only use shows here.',
    };
    return Column(
      key: const ValueKey('items'),
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        // The head, the filter under it, then the rows (as Orders' lists).
        const TkSection(title: 'What you count'),
        TkWide(
          child: TkChips<StockShow>(
            label: 'Show',
            chips: const [(StockShow.all, 'All'), (StockShow.sold, 'Sold'), (StockShow.notSold, 'Not sold')],
            on: _show,
            onPick: (s) => setState(() => _show = s),
          ),
        ),
        TkSection(
          empty: _listError ?? (_list == null ? 'Loading…' : none),
          children: [
            for (final x in stockRows(shown))
              if (x.item case final r?)
                _stockRow(look, r, items)
              else ...[
                _groupRow(look, x.group!, x.of, items),
                for (final r in x.of) _stockRow(look, r, items, size: true),
              ],
          ],
        ),
      ],
    );
  }

  /// A stock item: its picture, what it is sold as, its cost, levels and
  /// supplier, how many there are (a bar of it against its level), and
  /// Low when it is; pressed, what can be done to it.
  Widget _stockRow(TkLook look, StockItemRow r, List<Map<String, dynamic>> items, {bool size = false}) {
    final of = size && r.soldAs.isNotEmpty && r.soldAs.first.variant is Map ? (r.soldAs.first.variant! as Map).map((k, v) => MapEntry('$k', '$v')) : const <String, String>{};
    final words = of.values.join(', ');
    // One choice is named in full, its value short before it: "L", Size L.
    final short = of.length == 1 && words.length <= 3 ? words : '';
    final facts = stockItemFacts(r);
    return Padding(
      // A size sits under its product, past its picture.
      padding: EdgeInsets.only(left: size ? 62 : 0),
      child: TkListRow(
        title: words.isEmpty ? r.name : (short.isEmpty ? words : '${of.keys.first} $words'),
        titleLines: 2,
        leading: size
            ? (short.isEmpty ? const SizedBox(width: 0) : SizedBox(width: 16, child: ExcludeSemantics(child: Text(short, softWrap: false, overflow: TextOverflow.visible, style: tkText(size: 16, weight: 700, color: TkTheme.tokens(context).muted)))))
            : _art(r.name),
        semanticsLabel: size ? '${words.isNotEmpty ? words : r.name}, of ${r.groupName}' : null,
        sub: size
            ? () {
                final w = [if (r.soldAs.isEmpty) 'Not sold', if (facts.isNotEmpty) facts].join(' · ');
                return w.isEmpty ? w : '${w[0].toUpperCase()}${w.substring(1)}';
              }()
            : stockItemSub(r),
        subLines: 3,
        amount: stockQuantity(r.count, r.unit),
        status: r.low ? 'Low' : null,
        statusAccent: (fill: look.orange, ink: look.orangeInk),
        level: stockLevel(r),
        levelColor: r.low ? look.orange : look.on,
        onTap: () => _itemActions(_asItem(r, items), sized: size),
      ),
    );
  }

  /// A product sold in sizes and colours, over their stock items: how
  /// many, how many low, and their count together.
  Widget _groupRow(TkLook look, ({String id, String name}) g, List<StockItemRow> of, List<Map<String, dynamic>> items) {
    final low = of.where((r) => r.low).length;
    final units = of.map((r) => r.unit).toSet();
    final total = of.fold(0, (n, r) => n + r.count);
    final had = items.where((i) => i['id'] == g.id).firstOrNull;
    final line = 'Sold in ${sizesWords(of.length)}${low > 0 ? ' · $low low' : ''}';
    final count = units.length == 1 ? stockQuantity(total, units.first) : '$total in stock';
    return TkListRow(
      title: g.name,
      titleLines: 2,
      leading: _art(g.name),
      sub: line,
      amount: count,
      status: low > 0 ? 'Low' : null,
      statusAccent: (fill: look.orange, ink: look.orangeInk),
      onTap: () => _itemActions({...?had, 'id': g.id, 'name': had?['name'] ?? g.name, 'stock': total, 'unit': units.length == 1 ? units.first : '', 'low': low > 0, 'sold_line': line}, sizes: true),
    );
  }

  /// An item, on one sheet: how many there are, its cost, price and what to
  /// order, and what can be done to it: record stock, change it, see its
  /// history.
  Future<void> _itemActions(Map<String, dynamic> it, {bool sized = false, bool sizes = false}) async {
    final pick = await showTkOpenSheet<String>(context, (_) => _ItemSheet(item: it, stock: !sizes && _edits, change: !sized && _edits));
    if (!mounted) return;
    switch (pick) {
      case 'stock':
        await _open(_MoveForm(auth: _page.auth, item: it));
      case 'change':
        await _open(_ItemForm(auth: _page.auth, item: it));
      case 'history':
        _itemName = it['name'] as String? ?? 'The item';
        await _history(it['id'] as String);
    }
  }

  /// On the green: today's sales, how they were paid, by the hour, and
  /// Record a sale.
  Widget _today(Map<String, dynamic>? day, List<Map<String, dynamic>> items) {
    final by = day == null ? '' : byHowLine(day);
    final count = _int(day?['count']) ?? 0;
    final waiting = _int(day?['waiting']) ?? 0;
    final perHour = salesByHour(_maps(day?['sales']));
    final first = perHour.indexWhere((x) => x > 0), last = perHour.lastIndexWhere((x) => x > 0);
    final from = first < 0 ? 8 : math.min(8, first), to = math.max(19, last);
    return TkMoneyTop(
      label: 'Today’s sales',
      end: day == null ? '' : (count == 1 ? '1 sale' : '$count sales'),
      kobo: day == null ? null : _int(day['total_kobo']) ?? 0,
      sub: day == null ? '' : (count == 0 ? 'No sales recorded today.' : by),
      subLate: count > 0 && waiting > 0 ? '$waiting waiting for money' : '',
      children: [
        if (first >= 0) ...[const SizedBox(height: 16), TkPineBars(values: perHour.sublist(from, to + 1), height: 64)],
        const SizedBox(height: 18),
        // The page's one filled button.
        if (_edits) TkCta(label: 'Record a sale', icon: 'b-cart', waits: false, onTap: _sold(items).isEmpty ? null : () => _sale(items)),
      ],
    );
  }

  /// The terminal's sales nobody explained, each with Say; then today's
  /// sales, newest first.
  List<Widget> _salesLists(Map<String, dynamic> day, List<Map<String, dynamic>> items) {
    final look = TkLook.of(context);
    final unsold = _maps(day['unsold']);
    final shown = _soldOn.isEmpty ? day : _soldThen;
    final sales = _maps(shown?['sales']);
    final byVoice = (shown?['by_voice'] as Map?)?.cast<String, dynamic>() ?? const <String, dynamic>{};
    return [
      if (unsold.isNotEmpty)
        TkSection(
          title: 'Terminal sales with no items',
          inset: 56,
          children: [
            for (final u in unsold)
              TkListRow(
                title: naira(_int(u['amount_kobo']) ?? 0),
                sub: 'On the terminal · ${whenLabel(u['at'] as String? ?? '')}',
                icon: 'b-cash',
                trailing: _say(u, items, 'Say what was sold for ${naira(_int(u['amount_kobo']) ?? 0)}'),
              ),
          ],
        ),
      TkSection(
          title: _soldOn.isEmpty ? 'Sold today' : 'Sold on ${dayLabel(_soldOn)}',
          trailing: TkInWords(label: 'Another day', semantics: 'See the sales of another day', size: 15, onTap: () => unawaited(_pickSoldOn())),
          empty: _soldError ?? (shown == null ? 'Loading…' : _soldOn.isEmpty ? 'Nothing recorded yet today.' : 'No sale was recorded on this day.'),
          children: [
            for (final x in sales)
              () {
                final voice = byVoice[x['id']] as String?;
                return TkListRow(
                  title: saleTitle(x),
                  titleLines: 2,
                  leading: _art(_maps(x['lines']).firstOrNull?['item'] as String? ?? '₦'),
                  sub: voice == null ? saleSub(x) : '${saleSub(x)} · by voice',
                  subLines: 3,
                  amountKobo: _int(x['amount_kobo']) ?? 0,
                  status: x['status'] == 'waiting' ? 'Waiting' : null,
                  statusAccent: (fill: look.orange, ink: look.orangeInk),
                  onTap: () async {
                    // Undone there: the day, the counts and the changes again.
                    if (await tkPush<bool>(context, SalePage(auth: _page.auth, sale: x, voiceId: voice)) == true && mounted) await _reload();
                  },
                );
              }(),
          ],
        ),
    ];
  }
}

/// One item on its sheet: its picture and name, how many there are against
/// its level, its cost, price and what to order; Record stock, Change and
/// History. Pops with which.
class _ItemSheet extends StatelessWidget {
  const _ItemSheet({required this.item, required this.stock, required this.change});
  final Map<String, dynamic> item;

  /// Whether its stock is recorded here (a product sold in sizes has each
  /// size's), and whether it is changed here (a size is with its product).
  final bool stock;
  final bool change;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    final name = item['name'] as String? ?? '';
    final n = _int(item['stock']);
    final unit = (item['unit'] as String? ?? '').trim();
    final low = item['low'] == true;
    final level = item['level'] as double?;
    final lowAt = _int(item['reorder_level']), upTo = _int(item['target_level']);
    final supplier = item['supplier'] as String? ?? '';
    final suggest = _int(item['suggest']) ?? 0;
    void pop(String what) => Navigator.of(context).pop(what);
    final figures = [
      if (_int(item['cost_kobo']) != null) ('Cost of one', naira(_int(item['cost_kobo'])!)),
      if (_int(item['price_kobo']) != null) ('Selling price', naira(_int(item['price_kobo'])!)),
      if (low && suggest > 0) ('To order', '$suggest'),
    ];
    final words = [if (change) ('change', 'Change'), ('history', 'History')];
    final big = MediaQuery.textScalerOf(context).scale(10) > 13;
    return TkSheet(
      fit: true,
      title: name,
      lead: _art(name, 56),
      sub: ['${item['sold_line'] ?? 'Sold'}', if (supplier.isNotEmpty) 'from $supplier'].join(' · '),
      bareFooter: true,
      footer: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (stock) TkCta(label: 'Record stock', waits: false, onTap: () => pop('stock')),
          const SizedBox(height: 6),
          Row(children: [for (final (v, w) in words) Expanded(child: TkGhostButton(label: w, onTap: () => pop(v)))]),
        ],
      ),
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 10),
        children: [
          tkOnLine(
            Row(
              crossAxisAlignment: CrossAxisAlignment.baseline,
              textBaseline: TextBaseline.alphabetic,
              children: [
                Expanded(
                  child: Text.rich(
                    n == null
                        ? TextSpan(text: 'No count', style: tkText(size: 20, weight: 600, color: t.text))
                        : TextSpan(
                            text: '$n',
                            style: tkOpenFigure(size: 38, color: t.text),
                            children: [
                              if (unit.isNotEmpty) TextSpan(text: ' ${stockQuantity(n, unit).split(' ').skip(1).join(' ')}', style: tkText(size: 19, weight: 500, letterSpacing: 0, color: t.muted)),
                            ],
                          ),
                  ),
                ),
                if (low) Text('Low', style: tkText(size: 15.5, weight: 650, color: look.orangeInk)),
              ],
            ),
          ),
          if (level != null)
            tkOnLine(
              Padding(
                padding: const EdgeInsets.only(top: 9),
                child: ExcludeSemantics(
                  child: ClipRRect(
                    borderRadius: BorderRadius.circular(9),
                    child: SizedBox(
                      height: 9,
                      child: ColoredBox(
                        color: look.line,
                        child: FractionallySizedBox(alignment: Alignment.centerLeft, widthFactor: level.clamp(0.02, 1.0), child: ColoredBox(color: low ? look.orange : look.on)),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          if (lowAt != null || upTo != null)
            tkOnLine(
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: Wrap(
                  alignment: WrapAlignment.spaceBetween,
                  children: [Text(lowAt == null ? 'No low level' : 'Low at $lowAt', style: small), if (upTo != null) Text('Order up to $upTo', style: small)],
                ),
              ),
            ),
          if (figures.isNotEmpty) ...[
            const SizedBox(height: 14),
            const TkOpenLine(),
            const SizedBox(height: 8),
            TkFigureCross(
              across: big ? 1 : figures.length,
              cells: [
                for (final (w, f) in figures)
                  MergeSemantics(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(w, style: small),
                        FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(f, maxLines: 1, style: tkOpenAmount(size: 17, weight: 650, color: t.text))),
                      ],
                    ),
                  ),
              ],
            ),
            const SizedBox(height: 8),
            const TkOpenLine(),
          ],
        ],
      ),
    );
  }
}

/// StorefrontStock.tsx ItemModal: a stock item's name, unit, cost, levels
/// and supplier changed, and the selling price of the product it is sold
/// as (a material has none). Adding is Add something to count.
class _ItemForm extends StatefulWidget {
  const _ItemForm({required this.auth, required this.item});
  final Auth auth;
  final Map<String, dynamic> item;

  @override
  State<_ItemForm> createState() => _ItemFormState();
}

class _ItemFormState extends State<_ItemForm> with TkSending {
  Map<String, dynamic> get _it => widget.item;
  bool get _material => _it['material'] == true;
  late final _name = _c(_it['name'] as String? ?? '');
  late final _unit = _c(_it['unit'] as String? ?? '');
  late final _cost = _c(_int(_it['cost_kobo']) == null ? '' : feeTyped(_int(_it['cost_kobo'])!));
  late final _price = _c(_int(_it['price_kobo']) == null ? '' : feeTyped(_int(_it['price_kobo'])!));
  late final _reorder = _c(_int(_it['reorder_level'])?.toString() ?? '');
  late final _target = _c(_int(_it['target_level'])?.toString() ?? '');
  late final _supplier = _c(_it['supplier'] as String? ?? '');
  late final _code = _c(_it['code'] as String? ?? '');

  TextEditingController _c(String text) => TextEditingController(text: text)..addListener(() => setState(() {}));

  @override
  void dispose() {
    for (final c in [_name, _unit, _cost, _price, _reorder, _target, _supplier, _code]) {
      c.dispose();
    }
    super.dispose();
  }

  /// stock.ts itemProblem.
  String? get _problem {
    if (_name.text.trim().isEmpty) return 'Give the item a name.';
    if (_name.text.trim().length > 120) return 'A name is up to 120 characters.';
    if (_unit.text.trim().length > 30) return 'A unit is one word, like bag or carton.';
    if (_cost.text.trim().isNotEmpty && feeKobo(_cost.text) == null) return 'The cost price is an amount, like 8500.';
    if (_price.text.trim().isNotEmpty && feeKobo(_price.text) == null) return 'The selling price is an amount, like 8500.';
    if (!_material && _price.text.trim().isEmpty && _int(_it['price_kobo']) != null) return 'Write the selling price. To stop selling it, take it off your storefront.';
    if (_reorder.text.trim().isNotEmpty && _whole(_reorder.text) == null) return 'The low level is a whole number.';
    if (_target.text.trim().isNotEmpty && _whole(_target.text) == null) return 'The level to order up to is a whole number.';
    if (_reorder.text.trim().isNotEmpty && _target.text.trim().isNotEmpty && _whole(_target.text)! <= _whole(_reorder.text)!) {
      return 'Order up to more than the low level.';
    }
    return null;
  }

  Future<void> _save() {
    final it = _it;
    // Emptied: it has none now.
    final clear = [
      for (final (k, c) in [('cost_kobo', _cost), ('reorder_level', _reorder), ('target_level', _target)])
        if (c.text.trim().isEmpty && _int(it[k]) != null) k,
    ];
    return sending(() async {
      // stock.ts changeRequest: what changed only.
      String was(String k) => switch (k) {
        'cost_kobo' || 'price_kobo' => _int(it[k]) == null ? '' : feeTyped(_int(it[k])!),
        'reorder_level' || 'target_level' => _int(it[k])?.toString() ?? '',
        _ => it[k] as String? ?? '',
      };
      final out = <String, Object?>{
        if (_name.text.trim() != it['name']) 'name': _name.text.trim(),
        if (_unit.text.trim() != was('unit')) 'unit': _unit.text.trim(),
        if (_supplier.text.trim() != was('supplier')) 'supplier': _supplier.text.trim(),
        // Emptied, it has no barcode now.
        if (_CountFormState._canCode(it) && _code.text.trim() != was('code')) 'code': _code.text.trim(),
        if (_cost.text.trim() != was('cost_kobo') && _cost.text.trim().isNotEmpty) 'cost_kobo': feeKobo(_cost.text),
        if (!_material && _price.text.trim() != was('price_kobo') && _price.text.trim().isNotEmpty) 'price_kobo': feeKobo(_price.text),
        if (_reorder.text.trim() != was('reorder_level') && _reorder.text.trim().isNotEmpty) 'reorder_level': _whole(_reorder.text),
        if (_target.text.trim() != was('target_level') && _target.text.trim().isNotEmpty) 'target_level': _whole(_target.text),
        if (clear.isNotEmpty) 'clear': clear,
      };
      await widget.auth.transport.send('PATCH', '/v1/stock/items/${it['id']}', body: out);
      return true;
    }, done: 'Saved');
  }

  Widget _field(String label, TextEditingController c, {String? hint, bool number = false, int? max}) =>
      TkKitField(label: label, child: TkTextBox(controller: c, hint: hint, digits: number ? 7 : null, max: max));

  @override
  Widget build(BuildContext context) {
    final problem = _name.text.isEmpty ? null : _problem;
    final cost = TkMoneyField(label: 'Cost price', controller: _cost, hint: '0');
    // What things sell for is for who manages the storefront.
    final mayPrice = widget.auth.can('storefront.manage');
    return TkFormSheet(
      title: 'Change ${_it['name']}',
      fit: true,
      action: busy ? 'Saving…' : 'Save',
      onAction: busy || _problem != null ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            TkTwoFields(_field('Name', _name, max: 120), _field('Unit', _unit, max: 30, hint: 'carton'), wide: 1.4),
            const TkFieldNote('One word: bag, carton, yard. Leave it empty to count pieces.'),
            if (_material || !mayPrice) cost else TkTwoFields(cost, TkMoneyField(label: 'Selling price', controller: _price, hint: '0')),
            TkFieldNote(
              'Cost is what you pay for one, for the value of your stock and what you lose.${_material
                  ? ''
                  : !mayPrice
                  ? ' $pricesNotYours'
                  : ' The selling price shows on your page once it is published; without one, the item is not shown.'}',
            ),
            TkTwoFields(_field('Low at', _reorder, number: true, hint: '0'), _field('Order up to', _target, number: true, hint: '0')),
            const TkFieldNote('At this or less it is low and you are told each morning. A low item is ordered back up to the second number.'),
            TkKitField(label: 'Supplier', child: SupplierBox(auth: widget.auth, controller: _supplier)),
            if (_CountFormState._canCode(_it)) ...[_field('Barcode', _code, max: 64), const TkFieldNote('What Scan reads on it. Leave it empty for none.')],
          ],
        ),
        if (error != null || problem != null) TkWrong(error ?? problem!),
      ],
    );
  }
}

/// StorefrontStock.tsx MoveModal: goods received, an adjustment with a
/// reason, or a count.
class _MoveForm extends StatefulWidget {
  const _MoveForm({required this.auth, required this.item});
  final Auth auth;
  final Map<String, dynamic> item;

  @override
  State<_MoveForm> createState() => _MoveFormState();
}

class _MoveFormState extends State<_MoveForm> with TkSending {
  String _kind = 'received';
  bool _off = true;
  int _n = 0;
  final _note = TextEditingController();
  final _key = SaveKey();

  @override
  void initState() {
    super.initState();
    _note.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  /// stock.ts moveProblem.
  String? get _problem {
    if (_kind != 'count' && _n == 0) return 'Enter how many, more than 0.';
    if (_n > 1000000) return 'That is more than Taskiem keeps for one item.';
    if (_kind == 'adjustment' && _note.text.trim().isEmpty) return 'Say why, like spoilt or found.';
    if (_note.text.length > 200) return 'The reason is up to 200 characters.';
    return null;
  }

  /// stock.ts movePreview: "48 → 45 cartons".
  String? get _preview {
    final n = _n;
    final now = _int(widget.item['stock']);
    if (now == null) return null;
    final to = _kind == 'count' ? n : (now + (_kind == 'adjustment' && _off ? -n : n)).clamp(0, 1 << 31);
    return '$now → ${stockQuantity(to, widget.item['unit'] as String?)}';
  }

  Future<void> _save() {
    final n = _n;
    final body = {
      'item_id': widget.item['id'],
      'reason': _kind,
      'note': _note.text.trim(),
      if (_kind == 'count') 'count': n else 'change': _kind == 'adjustment' && _off ? -n : n,
    };
    return sending(() async {
      await widget.auth.transport.send('POST', '/v1/stock/movements', body: body, headers: {'Idempotency-Key': _key.of(body)});
      return true;
    }, done: 'Recorded');
  }

  /// A count starts from what Taskiem has; the others from nothing.
  void _pick(String kind) => setState(() {
    if (kind == 'count' && _kind != 'count' && _n == 0) _n = _int(widget.item['stock']) ?? 0;
    if (kind != 'count' && _kind == 'count') _n = 0;
    _kind = kind;
  });

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final problem = _problem;
    final unit = (widget.item['unit'] as String? ?? '').trim();
    final of = stockQuantity(_n, unit);
    final what = unit.isEmpty ? '' : of.split(' ').skip(1).join(' ');
    final quiet = tkText(size: 15.5, color: t.muted);
    final label = _kind == 'count' ? 'How many you counted' : 'How many';
    return TkFormSheet(
      title: 'Record stock',
      crumb: widget.item['name'] as String? ?? '',
      fit: true,
      action: busy
          ? 'Recording…'
          : switch (_kind) {
              'count' => 'Counted $of',
              'adjustment' => _n == 0 ? 'Record it' : (_off ? 'Take $of off' : 'Add $of'),
              _ => _n == 0 ? 'Record it' : '$of came in',
            },
      onAction: busy || problem != null ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              field: false,
              label: 'What happened',
              child: TkChoiceChips<String>(
                label: 'What happened',
                chips: const [('received', 'Goods came in'), ('adjustment', 'Spoilt, lost or found'), ('count', 'I counted the shelf')],
                on: _kind,
                onPick: _pick,
              ),
            ),
            if (_kind == 'adjustment')
              TkChoiceChips<bool>(label: 'Take off or add', chips: const [(true, 'Take them off'), (false, 'Add them')], on: _off, onPick: (v) => setState(() => _off = v)),
          ],
        ),
        TkStepper(
          label: label,
          big: true,
          value: _n,
          onChanged: (v) => setState(() => _n = v),
          under: Column(
            children: [
              if (what.isNotEmpty) Text(what, style: tkText(size: 15, color: t.muted)),
              const SizedBox(height: 8),
              Semantics(
                liveRegion: true,
                child: _preview != null && problem != 'Enter how many, more than 0.'
                    ? Text.rich(TextSpan(text: 'The count goes from ', children: [TextSpan(text: _preview, style: tkStandOut(t.text))]), textAlign: TextAlign.center, style: quiet)
                    : Text('Now: ${stockLine(widget.item)}.', textAlign: TextAlign.center, style: quiet),
              ),
            ],
          ),
        ),
        TkFormGroup(
          children: [
            TkKitField(
              label: _kind == 'adjustment' ? 'Why' : 'Note',
              child: TkTextBox(controller: _note, max: 200, hint: _kind == 'adjustment' ? 'Spoilt, lost, found, a gift' : 'Optional'),
            ),
          ],
        ),
        // Why the button waits, once something was entered.
        if (error != null || (problem != null && (_n > 0 || _note.text.length > 200))) TkWrong(error ?? problem!),
      ],
    );
  }
}

/// StorefrontStock.tsx SaleModal: the items, how many, how it was paid;
/// or what a terminal's sale was.
class _SaleForm extends StatefulWidget {
  const _SaleForm({required this.auth, required this.items, this.entry});
  final Auth auth;
  final List<Map<String, dynamic>> items;
  final Map<String, dynamic>? entry;

  @override
  State<_SaleForm> createState() => _SaleFormState();
}

/// One item sold: how many, and a price for one of its own.
class _Line {
  _Line(this.item);
  final Map<String, dynamic> item;
  int quantity = 1;
  int? price;

  int? get each => price ?? _int(item['price_kobo']);
}

class _SaleFormState extends State<_SaleForm> with TkSending {
  final _lines = <_Line>[];
  late String _how = widget.entry != null ? 'pos' : 'cash';
  final _amount = TextEditingController();
  final _note = TextEditingController();

  /// Another amount than the items' prices is being typed.
  bool _typing = false;
  final _key = SaveKey();

  void _changed() => setState(() {});

  @override
  void initState() {
    super.initState();
    // An amount typed stays in its box, whatever the items then come to: it
    // is what is recorded.
    _amount.addListener(() => setState(() => _typing = _typing || _amount.text.isNotEmpty));
    _note.addListener(_changed);
  }

  @override
  void dispose() {
    _amount.dispose();
    _note.dispose();
    super.dispose();
  }

  /// stock.ts saleTotal: null when one has no price.
  int? get _total {
    var sum = 0;
    for (final l in _lines) {
      if (l.each == null) return null;
      sum += l.each! * l.quantity;
    }
    return sum;
  }

  /// The amount typed, else what the items come to.
  int? get _taken => _amount.text.trim().isEmpty ? _total : feeKobo(_amount.text);

  /// stock.ts saleProblem.
  String? get _problem {
    if (_lines.isEmpty) return 'Choose the item sold.';
    for (final l in _lines) {
      if (l.quantity <= 0 || l.quantity > 1000000) return 'How many ${l.item['name']} is a whole number, like 2.';
    }
    if (_amount.text.trim().isNotEmpty) {
      final a = feeKobo(_amount.text);
      if (a == null || a <= 0) return 'The amount taken is an amount, like 45000.';
    } else if (widget.entry == null || _lines.any((l) => l.each == null)) {
      final missing = _lines.where((l) => l.each == null).firstOrNull;
      if (missing != null) return '${missing.item['name']} has no price: give its price${widget.entry == null ? ' or the amount taken' : ''}.';
      if (_total == 0) return 'The sale comes to ₦0.';
    }
    if (_note.text.length > 200) return 'The note is up to 200 characters.';
    return null;
  }

  Future<void> _save() {
    final entry = widget.entry;
    // stock.ts saleRequest.
    final body = {
      'lines': [
        for (final l in _lines) {'item_id': l.item['id'], 'quantity': l.quantity, 'price_kobo': ?l.price},
      ],
      'paid_how': entry != null ? 'pos' : _how,
      if (entry != null) ...{
        'amount_kobo': entry['amount_kobo'],
        'entry_id': entry['entry_id'],
      } else if (_amount.text.trim().isNotEmpty)
        'amount_kobo': feeKobo(_amount.text),
      'note': _note.text.trim(),
    };
    return sending(() async {
      await widget.auth.transport.send('POST', '/v1/stock/sales', body: body, headers: {'Idempotency-Key': _key.of(body)});
      return true;
    }, done: 'Sale recorded');
  }

  /// Another item sold, picked from them all; the same one again is one more
  /// of it, or a line of its own where the first has a price of its own (some
  /// sold at another price).
  Future<void> _addItem() async {
    final id = await pickOneOf(
      context,
      title: 'What was sold',
      searchHint: widget.items.length > 8 ? 'Find an item' : null,
      open: true,
      choices: [for (final x in widget.items) (x['id'] as String, '${x['name']}', stockLine(x))],
    );
    if (id == null || !mounted) return;
    setState(() {
      final had = _lines.where((l) => l.item['id'] == id && l.price == null).firstOrNull;
      if (had != null) {
        had.quantity++;
      } else {
        _lines.add(_Line(widget.items.firstWhere((x) => x['id'] == id)));
      }
    });
  }

  Future<void> _price(_Line l) async {
    final kobo = await showTkOpenSheet<int>(context, (_) => _KoboSheet(title: 'Price for one', crumb: '${l.item['name']}', now: l.each, usual: _int(l.item['price_kobo'])));
    if (kobo != null && mounted) setState(() => l.price = kobo == _int(l.item['price_kobo']) ? null : kobo);
  }

  Widget _line(_Line l) {
    final t = TkTheme.tokens(context);
    final name = '${l.item['name']}';
    final each = l.each;
    final left = _int(l.item['stock']);
    return TkListRow(
      key: ObjectKey(l),
      title: name,
      alsoTaps: () => _price(l),
      titleLines: 2,
      leading: _art(name),
      merge: false,
      underGap: 0,
      under: Text.rich(
        TextSpan(
          children: [
            WidgetSpan(
              alignment: PlaceholderAlignment.baseline,
              baseline: TextBaseline.alphabetic,
              // The line grows what is in it: not a second time here.
              child: MediaQuery.withNoTextScaling(
                child: TkInWords(
                  label: each == null ? 'Give its price' : '${naira(each)} each',
                  semantics: each == null ? 'Give the price of one $name' : 'Price of one $name: ${naira(each)}. Change',
                  flush: true,
                  onTap: () => _price(l),
                ),
              ),
            ),
            if (left != null) TextSpan(text: ' · ${stockQuantity(left, l.item['unit'] as String?)} left'),
          ],
        ),
        style: tkText(size: 14, lineHeight: 1.35, color: t.muted),
      ),
      trailing: TkStepper(
        label: 'How many $name',
        what: name,
        value: l.quantity,
        // None of it: it is off the sale.
        onChanged: (v) => setState(() => v == 0 ? _lines.remove(l) : l.quantity = v),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final problem = _problem;
    final total = _total;
    final taken = _taken;
    final entry = widget.entry;
    final typed = _typing || (_lines.isNotEmpty && total == null);
    return TkFormSheet(
      title: entry == null ? 'Record a sale' : 'What was sold for ${naira(_int(entry['amount_kobo']) ?? 0)}',
      crumb: entry == null ? null : 'On the terminal · ${whenLabel(entry['at'] as String? ?? '')}',
      fit: true,
      action: busy ? 'Recording…' : (entry != null || problem != null || taken == null ? 'Record the sale' : 'Record ${naira(taken)}'),
      onAction: busy || problem != null ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkSection(
          children: [
            for (final l in _lines) _line(l),
            TkListRow(title: _lines.isEmpty ? 'Choose an item' : 'Add another item', leading: SizedBox(width: 46, child: Center(child: TkIcon('b-plus', size: 24, stroke: 1.9, color: TkLook.of(context).accent))), accent: true, onTap: _addItem),
          ],
        ),
        TkFormGroup(
          children: [
            if (entry == null) ...[
              TkKitField(
                field: false,
                label: 'How it was paid',
                child: TkChoiceChips<String>(
                  label: 'How it was paid',
                  chips: const [('cash', 'Cash'), ('transfer', 'Transfer'), ('pos', 'POS')],
                  on: _how,
                  onPick: (h) => setState(() => _how = h),
                ),
              ),
              if (_lines.isNotEmpty)
                typed
                    ? TkKitField(
                        label: 'Amount taken',
                        hint: total != null ? 'Leave it empty for ${naira(total)}, the items’ prices.' : 'Needed when an item has no price.',
                        child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 31, hint: '0', autofocus: _typing),
                      )
                    : TkKitField(
                        field: false,
                        label: 'Amount taken',
                        hint: 'The items’ prices together',
                        child: Container(
                          padding: const EdgeInsets.only(bottom: 9),
                          decoration: BoxDecoration(border: Border(bottom: BorderSide(color: TkLook.of(context).line, width: 1.5))),
                          child: Row(
                            children: [
                              Expanded(child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(naira(total ?? 0), style: tkOpenFigure(size: 31, color: t.text)))),
                              const SizedBox(width: 12),
                              TkInWords(label: 'Change', size: 15, semantics: 'Change the amount taken', onTap: () => setState(() => _typing = true)),
                            ],
                          ),
                        ),
                      ),
            ],
            TkKitField(label: 'Note', child: TkTextBox(controller: _note, max: 200, hint: 'Optional')),
          ],
        ),
        if (entry == null && _how != 'cash') TkQuiet('The sale waits for its money, and is matched when the ${_how == 'pos' ? 'terminal reports it' : 'transfer comes in'}.'),
        if (error != null || (_lines.isNotEmpty && problem != null)) TkWrong(error ?? problem!),
      ],
    );
  }
}

/// An amount asked on its own small sheet (a price for one, the leak
/// limit). Pops with it; empty is [usual].
class _KoboSheet extends StatefulWidget {
  const _KoboSheet({required this.title, this.crumb, this.now, this.usual, this.words = '', this.label = 'Price', this.save});
  final String title;
  final String? crumb;
  final int? now;
  final int? usual;
  final String words;
  final String label;

  /// Saves it before the sheet shuts (null: left empty); without it, the
  /// sheet only gives it back.
  final Future<void> Function(int? kobo)? save;

  @override
  State<_KoboSheet> createState() => _KoboSheetState();
}

class _KoboSheetState extends State<_KoboSheet> with TkSending {
  late final _box = TextEditingController(text: widget.now == null ? '' : feeTyped(widget.now!))..addListener(() => setState(() {}));

  @override
  void dispose() {
    _box.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final typed = _box.text.trim();
    final kobo = typed.isEmpty ? widget.usual : feeKobo(typed);
    final bad = typed.isNotEmpty && kobo == null;
    final save = widget.save;
    return TkFormSheet(
      title: widget.title,
      crumb: widget.crumb,
      fit: true,
      action: busy ? 'Saving…' : (save != null ? 'Save' : 'Use this price'),
      onAction: busy || bad || (save == null && kobo == null)
          ? null
          : save == null
          ? () => Navigator.of(context).pop(kobo)
          : () => sending(() async {
              await save(typed.isEmpty ? null : kobo);
              return kobo ?? 0;
            }),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        if (widget.words.isNotEmpty) TkSheetWords(widget.words),
        TkFormGroup(
          children: [
            TkKitField(
              label: widget.label,
              hint: bad || widget.usual == null ? null : 'Leave it empty for ${naira(widget.usual!)}.',
              error: bad ? 'Enter an amount, like 5000.' : null,
              child: TkTextBox(controller: _box, money: true, prefix: '₦', figure: 31, hint: '0', autofocus: true),
            ),
          ],
        ),
        if (error != null) TkWrong(error!),
      ],
    );
  }
}

/// stock.ts shrinkLine: this month's in, sold and lost.
String shrinkLine(Map<String, dynamic> s) {
  final received = _int(s['received']) ?? 0, sold = _int(s['sold']) ?? 0, lost = _int(s['lost']) ?? 0;
  if (received == 0 && sold == 0 && lost == 0) return 'Nothing moved yet this month.';
  final lostWords = lost == 0 ? 'nothing lost' : '$lost lost${(_int(s['lost_kobo']) ?? 0) > 0 ? ' (${naira(_int(s['lost_kobo'])!)} at cost)' : ''}';
  return '$received in, $sold sold, $lostWords';
}

/// stock.ts countDiff: how a counted item differs from what Taskiem has.
String? countDiff(Map<String, dynamic> it, String v) {
  final n = _whole(v);
  if (n == null) return null;
  final unit = it['unit'] as String?;
  final have = _int(it['stock']);
  if (have == null) return '${stockQuantity(n, unit)}, first count';
  if (n == have) return 'as Taskiem has it';
  final d = n - have;
  return '$have → ${stockQuantity(n, unit)} (${d.abs()} ${d < 0 ? 'fewer' : 'more'})';
}

/// StockCounts.tsx CountsCard: this month's in, sold and lost; Count the
/// shelf; the latest counts; and the loss a count may find before it is a
/// leak.
class _CountsCard extends StatefulWidget {
  const _CountsCard({super.key, required this.auth, required this.items, required this.onChanged});
  final Auth auth;
  final List<Map<String, dynamic>> items;
  final Future<void> Function() onChanged;

  @override
  State<_CountsCard> createState() => _CountsCardState();
}

class _CountsCardState extends State<_CountsCard> {
  Map<String, dynamic>? _shrink;
  List<Map<String, dynamic>>? _counts;
  String? _error;
  String? _shrinkError;
  int? _limit;
  bool _hasLimit = false;

  Transport get _t => widget.auth.transport;

  @override
  void initState() {
    super.initState();
    _load();
    _loadLimit();
  }

  String _why(Object e) => e is ApiError ? e.words : 'You’re offline. This shows when you’re back online.';

  /// The month's figures and the latest counts, each read on its own: one
  /// failing leaves the other shown (the web's two loads).
  Future<void> _load() async {
    await Future.wait([
      () async {
        try {
          final s = (await _t.send('GET', '/v1/stock/shrinkage') as Map).cast<String, dynamic>();
          if (mounted) setState(() => (_shrink = s, _shrinkError = null));
        } on Object catch (e) {
          if (mounted) setState(() => _shrinkError = _why(e));
        }
      }(),
      () async {
        try {
          final c = (await _t.send('GET', '/v1/stock/counts') as Map).cast<String, dynamic>();
          if (mounted) setState(() => (_counts = _maps(c['counts']), _error = null));
        } on Object catch (e) {
          if (mounted) setState(() => _error = _why(e));
        }
      }(),
    ]);
  }

  Future<void> _loadLimit() async {
    try {
      final r = (await _t.send('GET', '/v1/stock/settings') as Map).cast<String, dynamic>();
      final l = _int((r['settings'] as Map?)?['count_limit_kobo']);
      if (!mounted) return;
      setState(() {
        _hasLimit = true;
        _limit = l;
      });
    } on Object {
      // No settings: the limit is not offered.
    }
  }

  Future<void> _count() async {
    final saved = await showTkOpenSheet<bool>(context, (_) => _CountForm(auth: widget.auth, items: widget.items));
    if (saved == true && mounted) {
      showTkToast(context, 'Count recorded');
      await _load();
      await widget.onChanged();
    }
  }

  /// How much a count may find missing before it is a leak.
  Future<void> _changeLimit() async {
    final done = await showTkOpenSheet<int>(
      context,
      (_) => _KoboSheet(
        title: 'When is it a leak?',
        crumb: 'Counts and losses',
        label: 'A count missing more than this is a leak',
        words: 'Valued at cost. Items with no cost price are always shown.',
        now: _limit,
        usual: 500000,
        save: (kobo) async {
          await _t.send('PUT', '/v1/stock/settings', body: {'count_limit_kobo': kobo});
          // Read again even where the sheet was put away meanwhile.
          await _loadLimit();
        },
      ),
    );
    if (done == null || !mounted) return;
    showTkToast(context, 'Saved');
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final s = _shrink;
    final worst = s == null ? null : _maps(s['items']).where((i) => (_int(i['lost']) ?? 0) > 0).firstOrNull;
    final counts = _counts ?? const [];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSection(
          title: 'Counts and losses',
          inset: 56,
          trailing: widget.auth.can('table.edit') ? TkInWords(label: 'Count the shelf', size: 15, onTap: widget.items.isEmpty ? null : _count) : null,
          children: [
            if (_shrinkError != null) TkWrong(_shrinkError!),
            if (s != null)
              TkListRow(
                title: 'This month',
                sub: '${shrinkLine(s).replaceAll(RegExp(r'\.$'), '')}.${worst != null ? ' Lost most: ${worst['item']} (${worst['lost']}${(_int(worst['lost_kobo']) ?? 0) > 0 ? ', ${naira(_int(worst['lost_kobo'])!)}' : ''}).' : ''}',
                subLines: 4,
                icon: 'b-bars',
              ),
            if (_error != null) TkWrong(_error!),
            for (final c in counts.take(5))
              TkListRow(
                title: '${c['reference']} · ${_maps(c['lines']).length == 1 ? '1 item' : '${_maps(c['lines']).length} items'}${c['full'] == true ? ', every item' : ''}',
                titleLines: 2,
                sub: '${whenLabel(c['counted_at'] as String? ?? '')}${(c['reason'] as String? ?? '').isNotEmpty ? ' · ${c['reason']}' : ''}',
                icon: 'b-hash',
                amountKobo: (_int(c['lost_kobo']) ?? 0) > 0 ? _int(c['lost_kobo']) : null,
                amountColor: look.redInk,
                status: (_int(c['lost_kobo']) ?? 0) > 0 ? 'missing' : (_int(c['changed']) == 1 ? '1 change' : '${_int(c['changed']) ?? 0} changes'),
                statusTone: (_int(c['lost_kobo']) ?? 0) > 0 ? CardTone.danger : CardTone.plain,
                semanticsLabel: (_int(c['lost_kobo']) ?? 0) > 0 ? '${c['reference']}: ${naira(_int(c['lost_kobo'])!)} missing' : null,
              ),
            if (_hasLimit)
              TkListRow(
                title: 'A leak is more than ${naira(_limit ?? 500000)} missing',
                titleLines: 2,
                sub: 'Valued at cost. Items with no cost price are always shown.',
                subLines: 3,
                icon: 'b-alert',
                trailing: TkInWords(label: 'Change', size: 15, semantics: 'Change how much missing is a leak', onTap: _changeLimit),
              ),
          ],
        ),
      ],
    );
  }
}

/// CountModal: how many of each item are on the shelf, with why they
/// differ. (The web also reads a CSV; on a phone the shelf is counted by
/// hand, or by scanning each item's barcode: device fields D2.)
class _CountForm extends StatefulWidget {
  const _CountForm({required this.auth, required this.items});
  final Auth auth;
  final List<Map<String, dynamic>> items;

  @override
  State<_CountForm> createState() => _CountFormState();
}

class _CountFormState extends State<_CountForm> with TkSending {
  late final _boxes = {for (final it in widget.items) it['id'] as String: TextEditingController()..addListener(_changed)};
  final _reason = TextEditingController();
  final _key = SaveKey();

  /// Codes scanned that no item has yet, and how many times each.
  final _unknown = <String, int>{};

  /// An item's barcode being saved.
  String? _naming;

  void _changed() => setState(() {});

  /// The stock item an item is counted by (GET /v1/stock's
  /// stock_item_id; a material is its own), '' for one not counted.
  static String _stockItemOf(Map<String, dynamic> it) => it['stock_item_id'] as String? ?? (it['material'] == true ? it['id'] as String : '');

  /// Whether an item takes a barcode: it is counted by a stock item of its
  /// own, not through its sizes and colours.
  static bool _canCode(Map<String, dynamic> it) => _stockItemOf(it).isNotEmpty && (it['choices'] as List? ?? const []).isEmpty;

  /// The item whose barcode this is. A barcode is its stock item's (as
  /// the server matches it, in any case); of the products a stock item
  /// counts, the one sold singly takes the scans.
  Map<String, dynamic>? _codeItem(String code) {
    final c = code.trim().toLowerCase();
    if (c.isEmpty) return null;
    final has = widget.items.where((it) => _canCode(it) && (it['code'] as String? ?? '').trim().toLowerCase() == c).toList();
    return has.where((it) => ((it['uses'] as num?) ?? 1) == 1).firstOrNull ?? has.firstOrNull;
  }

  void _addTo(String id, int n) {
    final box = _boxes[id];
    if (box == null) return;
    box.text = '${(_whole(box.text) ?? 0) + n}';
  }

  /// Scan to count: each item's barcode, once for each one on the shelf;
  /// every scan adds one to its count.
  Future<void> _scan() async {
    final got = await codeScanner.scanMany(
      context,
      title: 'Scan to count',
      formats: const ['ean_13', 'ean_8', 'upc_a', 'upc_e', 'code_128', 'qr'],
      name: (c) => _codeItem(c.text)?['name'] as String?,
      backLabel: 'Back to Count the shelf',
    );
    if (got == null || !mounted) return;
    setState(() {
      for (final c in got) {
        final it = _codeItem(c.text);
        if (it != null) {
          _addTo(it['id'] as String, 1);
        } else {
          _unknown[c.text] = (_unknown[c.text] ?? 0) + 1;
        }
      }
    });
  }

  /// A code no item has: the person says which item it is; it is kept on
  /// the item's stock item (its barcode), and its scans counted.
  Future<void> _name(String code) async {
    final id = await pickOneOf(
      context,
      title: 'Which item is $code?',
      searchHint: 'Find an item',
      open: true,
      choices: [
        for (final it in widget.items)
          if (_canCode(it) && (it['code'] as String? ?? '').isEmpty) (it['id'] as String, it['name'] as String? ?? '', stockLine(it)),
      ],
    );
    if (id == null || !mounted) return;
    setState(() => _naming = code);
    try {
      final stockItem = _stockItemOf(widget.items.firstWhere((x) => x['id'] == id));
      await widget.auth.transport.send('PATCH', '/v1/stock/items/${Uri.encodeComponent(stockItem)}', body: {'code': code});
      // Every product its stock item counts has the code now.
      for (final it in widget.items) {
        if (_stockItemOf(it) == stockItem) it['code'] = code;
      }
      if (!mounted) return;
      setState(() {
        _addTo(id, _unknown.remove(code) ?? 0);
        error = null;
      });
    } on Object catch (e) {
      if (mounted) setState(() => error = e is ApiError ? e.words : 'You’re offline. Try again when you’re back online.');
    } finally {
      if (mounted) setState(() => _naming = null);
    }
  }

  @override
  void dispose() {
    for (final c in _boxes.values) {
      c.dispose();
    }
    _reason.dispose();
    super.dispose();
  }

  /// stock.ts countProblem.
  String? get _problem {
    final filled = [for (final c in _boxes.values) if (c.text.trim().isNotEmpty) c.text];
    if (filled.isEmpty) return 'Enter how many of at least one item.';
    if (filled.any((v) => _whole(v) == null)) return 'How many is a whole number, like 12.';
    return null;
  }

  Future<void> _save() {
    final body = {
      'lines': [
        for (final e in _boxes.entries)
          if (e.value.text.trim().isNotEmpty) {'item_id': e.key, 'count': _whole(e.value.text)},
      ],
      'reason': _reason.text.trim(),
    };
    return sending(() async {
      await widget.auth.transport.send('POST', '/v1/stock/counts', body: body, headers: {'Idempotency-Key': _key.of(body)});
      return true;
    });
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final filled = _boxes.values.any((c) => c.text.trim().isNotEmpty);
    final problem = _problem;
    return TkFormSheet(
      title: 'Count the shelf',
      action: busy ? 'Recording…' : 'Record the count',
      onAction: busy || problem != null ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        const TkSheetWords('Enter what is on the shelf, or scan each item’s barcode. Leave an item empty to skip it. Count every item to close the month’s count.'),
        TkSection(
          inset: 56,
          children: [
            TkListRow(
              title: 'Scan to count',
              sub: 'Each scan adds one to that item',
              icon: 'b-qr',
              trailing: TkIcon('chevron', size: 20, color: TkTheme.tokens(context).muted),
              onTap: busy ? null : _scan,
            ),
            for (final e in _unknown.entries)
              TkListRow(
                title: 'Not one of your items yet: ${e.key}',
                titleLines: 3,
                sub: 'Scanned ${e.value == 1 ? 'once' : '${e.value} times'}. Say which item it is, and its count goes there.',
                subLines: 4,
                leading: SizedBox(width: 28, child: Center(child: TkIcon('b-alert', size: 26, stroke: 1.8, color: look.orangeInk))),
                alsoTaps: _naming != null ? null : () => _name(e.key),
                under: Align(
                  alignment: Alignment.centerLeft,
                  child: TkInWords(label: _naming == e.key ? 'Saving…' : 'Which item?', size: 15, flush: true, onTap: _naming != null ? null : () => _name(e.key)),
                ),
              ),
          ],
        ),
        TkSection(
          children: [
            for (final it in widget.items)
              () {
                final name = it['name'] as String? ?? '';
                final typed = _boxes[it['id']]!.text;
                final differs = _whole(typed) != null && _int(it['stock']) != null && _whole(typed) != _int(it['stock']);
                return TkListRow(
                  key: ValueKey('count-${it['id']}'),
                  title: name,
                  titleLines: 2,
                  leading: _art(name),
                  merge: false,
                  sub: countDiff(it, typed) ?? 'Taskiem has ${stockLine(it)}',
                  subColor: differs ? look.orangeInk : null,
                  trailing: TkCountBox(controller: _boxes[it['id']]!, label: 'How many $name'),
                );
              }(),
          ],
        ),
        TkFormGroup(children: [TkKitField(label: 'Why they differ', child: TkTextBox(controller: _reason, max: 200, hint: 'Spoilt, rats, a miscount'))]),
        if (error != null || (filled && problem != null)) TkWrong(error ?? problem!),
      ],
    );
  }
}
