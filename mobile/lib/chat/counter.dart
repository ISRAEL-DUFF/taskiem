// The counter (docs/spec/counter.md §5, §6; web/src/pages/Sell.tsx and
// lib/counter.ts): one screen a cashier stays on. Items are added by a
// scan (the camera open across scans, or a handheld scanner typing the
// code), a search, or the most sold; payment is taken four ways; then the
// next buyer. The sale is the Stock page's own (POST /v1/stock/sales, via
// counter).

import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart' show openOutside;
import '../app/session.dart' show uuid4;
import '../app/store.dart' show SaleWaiting;
import '../kit/filters.dart' show TkAnswers;
import '../kit/forms.dart' show TkMoneyField, errorWords, nairaKobo;
import '../kit/kit.dart';
import '../kit/list.dart';
import '../kit/look.dart' show TkCallout, TkSquare, tkFigure;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'code_scanner.dart' show ScannedCode, sellCamera;
import 'groups.dart' show askSure, pickOneOf;
import 'order_sheet.dart' show QtyStepper;
import 'sizes_forms.dart' show choicesOf, variantLabel, variantOf;
import 'product_form.dart' show hasSizes;
import 'sale_queue.dart';
import 'words.dart' show naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int? _int(Object? v) => (v as num?)?.toInt();
String _str(Object? v) => v is String ? v : '';

/// A row of the sale so far: an item, how many, and the price each is sold
/// at (the listed one unless a manager changed it).
class SaleRow {
  const SaleRow(this.id, this.quantity, this.priceKobo);
  final String id;
  final int quantity;
  final int priceKobo;
  SaleRow copy({int? quantity, int? priceKobo}) => SaleRow(id, quantity ?? this.quantity, priceKobo ?? this.priceKobo);
}

/// counter.ts sellable: not a product that is only its sizes, nothing only
/// counted, and nothing with no price.
List<Map<String, dynamic>> sellable(List<Map<String, dynamic>> items) => [
  for (final it in items)
    if (it['material'] != true && !hasSizes(it) && it['price_kobo'] != null && it['available'] != false) it,
];

/// counter.ts codeForm: a code as codes are compared, whatever its case,
/// and a 12-digit UPC-A as the 13 digits some phones read it (a 0 in front).
String codeForm(String code) {
  final c = code.trim().toLowerCase();
  return RegExp(r'^0\d{12}$').hasMatch(c) ? c.substring(1) : c;
}

/// counter.ts itemName: a size carries its product's name and its values.
String itemName(Map<String, dynamic> it, List<Map<String, dynamic>> all) {
  final of = it['variant_of'];
  if (of == null) return _str(it['name']);
  final parent = all.where((x) => x['id'] == of).firstOrNull;
  final words = parent == null ? '' : variantLabel(variantOf(it), choicesOf(parent));
  final name = _str(parent?['name']).isEmpty ? _str(it['name']) : _str(parent?['name']);
  return words.isEmpty ? name : '$name ($words)';
}

/// counter.ts findByCode: the item a barcode is; the one that uses one of
/// its stock item when a pack shares the code. Never the nearest.
Map<String, dynamic>? findByCode(List<Map<String, dynamic>> items, String code) {
  final c = codeForm(code);
  if (c.isEmpty) return null;
  final hits = sellable(items).where((it) => _str(it['code']).isNotEmpty && codeForm(_str(it['code'])) == c).toList();
  return hits.where((it) => (_int(it['uses']) ?? 1) <= 1).firstOrNull ?? hits.firstOrNull;
}

/// counter.ts searchItems: by every word of the name.
List<Map<String, dynamic>> searchItems(List<Map<String, dynamic>> items, String q) {
  final words = q.trim().toLowerCase().split(RegExp(r'\s+')).where((w) => w.isNotEmpty).toList();
  if (words.isEmpty) return const [];
  return [
    for (final it in sellable(items))
      if (words.every(itemName(it, items).toLowerCase().contains)) it,
  ];
}

/// counter.ts topItems: the most sold, then the list's first.
List<Map<String, dynamic>> topItems(List<Map<String, dynamic>> items, List<String> top, [int n = 12]) {
  final all = sellable(items);
  final out = <Map<String, dynamic>>[
    for (final id in top) ...all.where((it) => it['id'] == id).take(1),
  ];
  for (final it in all) {
    if (out.length >= n) break;
    if (!out.contains(it)) out.add(it);
  }
  return out.take(n).toList();
}

/// counter.ts addItem.
List<SaleRow> addItem(List<SaleRow> rows, Map<String, dynamic> it) {
  final id = it['id'] as String;
  if (rows.any((r) => r.id == id)) return [for (final r in rows) r.id == id ? r.copy(quantity: r.quantity >= maxQuantity ? maxQuantity : r.quantity + 1) : r];
  return [...rows, SaleRow(id, 1, _int(it['price_kobo']) ?? 0)];
}

/// At most this many of an item in a sale, as the server has it.
const maxQuantity = 1000000;

/// counter.ts saleSignature: what makes a sale the same sale when it is
/// sent again. A sale changed after a try that did not answer is new.
String saleSignature(List<SaleRow> rows, String how, [Map<String, String>? customer]) => '${[for (final r in rows) '${r.id}:${r.quantity}:${r.priceKobo}']}|$how|${customer ?? ''}';

/// counter.ts repriced: rows after the list was read again. A row at the
/// old listed price follows the new one; a price a manager set stays; what
/// is no longer sold is dropped.
List<SaleRow> repriced(List<SaleRow> rows, List<Map<String, dynamic>> was, List<Map<String, dynamic>> now) {
  final sold = sellable(now);
  return [
    for (final r in rows)
      if (sold.where((it) => it['id'] == r.id).firstOrNull case final it?)
        r.priceKobo == _int(was.where((x) => x['id'] == r.id).firstOrNull?['price_kobo']) ? r.copy(priceKobo: _int(it['price_kobo'])) : r,
  ];
}

int saleTotal(List<SaleRow> rows) => rows.fold(0, (n, r) => n + r.quantity * r.priceKobo);

/// "Nothing yet", "1 item", "5 items".
String countWords(List<SaleRow> rows) {
  final n = rows.fold<int>(0, (x, r) => x + r.quantity);
  return n == 0 ? 'Nothing yet' : (n == 1 ? '1 item' : '$n items');
}

/// counter.ts stockNote: said before the sale, never a refusal.
String? stockNote(Map<String, dynamic> it, int quantity) {
  final stock = _int(it['stock']);
  if (stock == null) return null;
  final uses = (_int(it['uses']) ?? 1) > 1 ? _int(it['uses'])! : 1;
  final have = stock <= 0 ? 0 : stock ~/ uses;
  if (quantity > have) return have == 0 ? 'None in stock' : 'Only $have in stock';
  return have <= 3 ? '$have left' : null;
}

/// counter.ts cashChoices: the total, then the notes it rounds up to.
List<int> cashChoices(int totalKobo) {
  final out = [totalKobo];
  for (final note in const [500, 1000, 2000, 5000, 10000, 20000, 50000]) {
    final up = ((totalKobo + note * 100 - 1) ~/ (note * 100)) * note * 100;
    if (up > totalKobo && !out.contains(up)) out.add(up);
  }
  return out.take(4).toList();
}

/// counter.ts saleBody: a price is sent only where it was changed.
Map<String, Object?> saleBody(List<SaleRow> rows, List<Map<String, dynamic>> items, String how, {int? tenderedKobo, Map<String, String>? customer}) => {
  'lines': [
    for (final r in rows)
      {
        'item_id': r.id,
        'quantity': r.quantity,
        if (r.priceKobo != _int(items.where((it) => it['id'] == r.id).firstOrNull?['price_kobo'])) 'price_kobo': r.priceKobo,
      },
  ],
  'paid_how': how,
  'via': 'counter',
  // What the screen showed: a price changed meanwhile is refused, not charged.
  'expect_kobo': saleTotal(rows),
  if (how == 'cash' && tenderedKobo != null) 'tendered_kobo': tenderedKobo,
  if (how == 'credit' && customer != null) 'customer': customer,
};

/// What a sale made with no connection is sent as (counter §8): the sale
/// as it stood on the screen, every line at the price shown, marked as
/// made offline at [at]. The server takes those prices as they are.
Map<String, Object?> offlineSaleBody(List<SaleRow> rows, String how, DateTime at, {int? tenderedKobo}) => {
  'lines': [
    for (final r in rows) {'item_id': r.id, 'quantity': r.quantity, 'price_kobo': r.priceKobo},
  ],
  'paid_how': how,
  'via': 'counter',
  'offline': true,
  'sold_at': at.toUtc().toIso8601String(),
  if (how == 'cash' && tenderedKobo != null) 'tendered_kobo': tenderedKobo,
};

/// counter.ts ScanKeys: a handheld scanner types a code's characters
/// faster than a person and ends with Enter (§6.3). Fed each key with its
/// time, it answers the code when one was scanned; slow or short typing is
/// a person's.
class ScanKeys {
  ScanKeys({this.gapMs = 60, this.minLength = 6});
  final int gapMs;
  final int minLength;
  var _buf = '';
  var _last = 0;

  String? press(String key, int atMs) {
    final quick = atMs - _last <= gapMs;
    if (key == 'Enter') {
      final code = quick && _buf.length >= minLength ? _buf : null;
      _buf = '';
      return code;
    }
    if (key.length != 1) return null;
    _buf = quick || _buf.isEmpty ? _buf + key : key;
    _last = atMs;
    return null;
  }
}

const _howWords = {'cash': 'Cash', 'transfer': 'Transfer', 'pos': 'Terminal', 'credit': 'On credit'};

/// Opens the counter; the future ends when it is left.
Future<void> openSell(BuildContext context, {required Auth auth, VoidCallback? onSold, String backLabel = 'Back'}) =>
    tkPush<void>(context, SellScreen(auth: auth, onSold: onSold, backLabel: backLabel));

class SellScreen extends StatefulWidget {
  const SellScreen({super.key, required this.auth, this.onSold, this.backLabel = 'Back'});
  final Auth auth;
  final VoidCallback? onSold;
  final String backLabel;

  @override
  State<SellScreen> createState() => _SellScreenState();
}

class _SellScreenState extends State<SellScreen> {
  List<Map<String, dynamic>>? _items;
  List<String> _top = const [];
  Map<String, dynamic> _may = const {};
  Map<String, dynamic>? _account;
  bool _keeps = true;
  String? _loadError;
  var _rows = <SaleRow>[];
  final _search = TextEditingController();
  bool _camera = false;
  bool _busy = false;
  bool _asking = false;
  bool _heard = false;
  Map<String, dynamic>? _sold;
  String? _soldTo;
  // One sale, one key: the same sale tried again is recorded once; a sale
  // changed after a try that did not answer is new, and has its own.
  final _saleKeys = <String, String>{};
  // Codes put away with a new barcode's question: the camera does not ask
  // about them again while they stay in view.
  final _putAway = <String>{};
  final _keys = ScanKeys();
  final _rowKeys = <String, GlobalKey>{};
  // When the camera last gave each code: two codes in view are each one
  // item, not one on every frame.
  final _lastRead = <String, DateTime>{};
  // A code being saved on an item: not asked about again meanwhile.
  String? _teaching;

  Transport get _t => widget.auth.transport;
  late final SaleQueue _queue = SaleQueue.of(widget.auth);
  bool _can(String what) => _may[what] == true;

  @override
  void initState() {
    super.initState();
    _search.addListener(() => setState(() {}));
    HardwareKeyboard.instance.addHandler(_onKey);
    _queue.addListener(_queueChanged);
    // What a phone made offline before goes now, if the network is back.
    unawaited(_queue.send());
    _load();
  }

  @override
  void dispose() {
    HardwareKeyboard.instance.removeHandler(_onKey);
    _queue.removeListener(_queueChanged);
    _search.dispose();
    super.dispose();
  }

  void _queueChanged() {
    if (mounted) setState(() {});
  }

  Future<void> _load() async {
    try {
      final r = await _t.send('GET', '/v1/counter') as Map<String, dynamic>;
      _keeps = r['keeps_stock'] == true;
      _items = _maps(r['items']);
      _top = (r['top'] as List? ?? const []).whereType<String>().toList();
      _may = (r['may'] as Map<String, dynamic>?) ?? const {};
      _account = r['account'] as Map<String, dynamic>?;
      _loadError = null;
    } on Object catch (e) {
      _loadError = errorWords(e);
    }
    if (mounted) setState(() {});
  }

  // A handheld scanner paired to the phone: its fast keys ended by Enter
  // are a scan wherever the cursor is, and never stay in the search box.
  bool _onKey(KeyEvent e) {
    if (e is! KeyDownEvent || !(ModalRoute.of(context)?.isCurrent ?? true)) return false;
    final enter = e.logicalKey == LogicalKeyboardKey.enter || e.logicalKey == LogicalKeyboardKey.numpadEnter;
    final key = enter ? 'Enter' : (e.character ?? '');
    if (key.isEmpty) return false;
    final code = _keys.press(key, e.timeStamp.inMilliseconds);
    if (code == null) return false;
    if (_search.text.endsWith(code)) _search.text = _search.text.substring(0, _search.text.length - code.length);
    setState(() => _heard = true);
    _scan(code);
    return true;
  }

  // The camera sees a code many times a second: one pass is one item, and
  // the same code counts again after a second and a half.
  void _fromCamera(ScannedCode c) {
    final now = DateTime.now();
    final last = _lastRead[c.text];
    _lastRead[c.text] = now; // still in view: it counts again 1.5 s after it was last seen
    if (last != null && now.difference(last) < const Duration(milliseconds: 1500)) return;
    _scan(c.text);
  }

  void _scan(String code) {
    final items = _items;
    if (items == null || _asking || _busy) return;
    final it = findByCode(items, code);
    if (it == null && (_putAway.contains(codeForm(code)) || _teaching == codeForm(code))) return;
    if (it != null) {
      unawaited(HapticFeedback.lightImpact());
      unawaited(SystemSound.play(SystemSoundType.click));
      _add(it);
      return;
    }
    unawaited(HapticFeedback.heavyImpact());
    unawaited(_unknown(code));
  }

  void _add(Map<String, dynamic> it) {
    if (_busy) return; // a sale on its way is not added to
    final id = it['id'] as String;
    setState(() {
      _sold = null;
      _rows = addItem(_rows, it);
      _search.clear();
    });
    // The row just read is brought into view: with the camera open the
    // sale has little room, and the cashier must see every read.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final row = _rowKeys[id]?.currentContext;
      if (row != null && mounted) unawaited(Scrollable.ensureVisible(row, alignment: 0.5, duration: const Duration(milliseconds: 150)));
    });
  }

  void _setQuantity(String id, int n) => setState(() {
    if (_busy) return;
    if (n > maxQuantity) n = maxQuantity;
    _rows = n <= 0 ? [for (final r in _rows) if (r.id != id) r] : [for (final r in _rows) r.id == id ? r.copy(quantity: n) : r];
  });

  void _next() => setState(() {
    _sold = null;
    _rows = [];
    _saleKeys.clear();
  });

  Future<T?> _ask<T>(Future<T?> Function() open) async {
    _asking = true;
    try {
      return await open();
    } finally {
      _asking = false;
    }
  }

  /// A code nobody has: which item is it? Picked, it is saved on the item
  /// and sold; "Add it as a new item" makes one; put away, nothing is saved.
  Future<void> _unknown(String code) async {
    final items = _items!;
    final open = [
      for (final it in sellable(items))
        if (_str(it['code']).isEmpty) it,
    ];
    final picked = await _ask(
      () => pickOneOf(
        context,
        title: 'This barcode is new. Which item is it?',
        note: code,
        searchHint: open.length > 8 ? 'Search items' : null,
        choices: [
          for (final it in open) (it['id'] as String, itemName(it, items), naira(_int(it['price_kobo']) ?? 0)),
          ('+new', 'Add it as a new item', ''),
        ],
      ),
    );
    if (picked == null) _putAway.add(codeForm(code));
    if (picked == null || !mounted) return;
    if (picked == '+new') return _newItem(code);
    final it = open.firstWhere((x) => x['id'] == picked);
    _teaching = codeForm(code);
    try {
      await _t.send('PATCH', '/v1/stock/items/${Uri.encodeComponent(picked)}', body: {'code': code});
      if (!mounted) return;
      setState(() {
        for (final x in items) {
          if (x['id'] == picked || (it['stock_item_id'] != null && x['stock_item_id'] == it['stock_item_id'])) x['code'] = code;
        }
      });
      _add(it);
      showTkToast(context, 'Barcode saved. Next time it sells with no question.');
    } on Object catch (e) {
      // Not saved (no connection): not asked again on every pass of the
      // camera; the item sells by name meanwhile.
      _putAway.add(codeForm(code));
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      _teaching = null;
    }
  }

  Future<void> _newItem(String code) async {
    if (!_can('add_item')) {
      await _ask(() => showTkSheet<void>(context, (_) => const _SaySheet(title: 'Ask a manager to add this item', words: 'Only a manager can add an item. You can sell it by name for now: search for it, or tap it.')));
      return;
    }
    final made = await _ask(() => showTkSheet<({String name, int kobo})>(context, (_) => _NewItemSheet(code: code)));
    if (made == null || !mounted) return;
    try {
      final r = await _t.send(
        'POST',
        '/v1/stock/items',
        body: {'name': made.name, 'quantity': 0, 'price_kobo': made.kobo},
        headers: {'Idempotency-Key': 'counter-item-${uuid4()}'},
      ) as Map<String, dynamic>;
      final it = Map<String, dynamic>.of(r['item'] as Map<String, dynamic>);
      await _t.send('PATCH', '/v1/stock/items/${Uri.encodeComponent(it['id'] as String)}', body: {'code': code});
      it['code'] = code;
      it['price_kobo'] = made.kobo;
      if (!mounted) return;
      setState(() => _items = [...?_items?.where((x) => x['id'] != it['id']), it]);
      _add(it);
      showTkToast(context, 'Item added with its barcode.');
    } on Object catch (e) {
      if (mounted) showTkToast(context, e is ApiError && e.body['code'] == 'item_exists' ? 'An item with that name is there already. Pick it from the list to give it this barcode.' : errorWords(e), error: true);
    }
  }

  Future<void> _price(SaleRow r) async {
    if (_busy) return;
    final items = _items!;
    final it = items.firstWhere((x) => x['id'] == r.id);
    final name = itemName(it, items);
    final listed = _int(it['price_kobo']) ?? 0;
    if (!_can('price')) {
      await _ask(() => showTkSheet<void>(context, (_) => _SaySheet(title: 'Only a manager can change a price', words: '$name sells at ${naira(listed)}.')));
      return;
    }
    final kobo = await _ask(() => showTkSheet<int>(context, (_) => _PriceSheet(name: name, listedKobo: listed, nowKobo: r.priceKobo)));
    if (kobo == null || !mounted) return;
    setState(() => _rows = [for (final x in _rows) x.id == r.id ? x.copy(priceKobo: kobo) : x]);
  }

  /// Take payment: how, then what that way asks, then the sale is sent.
  Future<void> _pay() async {
    final total = saleTotal(_rows);
    while (mounted) {
      final how = await _ask(
        () => pickOneOf(
          context,
          title: 'Take payment: ${naira(total)}',
          choices: [
            ('cash', 'Cash', 'Shows the change'),
            ('transfer', 'Transfer', _account == null ? 'Matched when the money comes in' : 'Read out the shop’s account'),
            ('pos', 'Terminal', 'The buyer pays by card'),
            ('credit', 'On credit', 'Goes on a customer’s account'),
          ],
          icon: 'chevron',
        ),
      );
      if (how == null || !mounted) return;
      if (how == 'cash') {
        final got = await _ask(() => showTkSheet<({int? tendered})>(context, (_) => _CashSheet(totalKobo: total)));
        if (got == null) continue;
        return _record('cash', tenderedKobo: got.tendered);
      }
      if (how == 'credit') {
        // A debt is written against a person the server finds: not offline.
        if (_t.offline.value) {
          await _ask(() => showTkSheet<void>(context, (_) => const _SaySheet(title: 'On credit needs a connection', words: 'There is no connection now. Take cash, a transfer or the terminal, or sell on credit once you are back online.')));
          continue;
        }
        if (!_can('credit')) {
          await _ask(() => showTkSheet<void>(context, (_) => const _SaySheet(title: 'Only a manager can sell on credit here', words: 'The owner can let cashiers sell on credit in the counter’s settings.')));
          continue;
        }
        final who = await _ask(() => showTkSheet<({Map<String, String> customer, String name})>(context, (_) => _CreditSheet(auth: widget.auth, totalKobo: total)));
        if (who == null) continue;
        return _record('credit', customer: who.customer, customerName: who.name);
      }
      final ok = await _ask(() => showTkSheet<bool>(context, (_) => _WaitSheet(transfer: how == 'transfer', totalKobo: total, account: _account)));
      if (ok != true) continue;
      return _record(how);
    }
  }

  /// What was sold comes off the counts shown.
  void _takeStock(List<SaleRow> rows, List<Map<String, dynamic>> items) {
    for (final row in rows) {
      final it = items.where((x) => x['id'] == row.id).firstOrNull;
      final stock = _int(it?['stock']);
      if (it == null || stock == null) continue;
      final uses = (_int(it['uses']) ?? 1) > 1 ? _int(it['uses'])! : 1;
      final left = stock - row.quantity * uses;
      it['stock'] = left < 0 ? 0 : left;
    }
  }

  Future<void> _record(String how, {int? tenderedKobo, Map<String, String>? customer, String? customerName}) async {
    final items = _items;
    final rows = _rows;
    if (!mounted || items == null) return;
    setState(() => _busy = true);
    final key = _saleKeys[saleSignature(rows, how, customer)] ??= 'counter-${uuid4()}';
    try {
      final r = await _t.send('POST', '/v1/stock/sales', body: saleBody(rows, items, how, tenderedKobo: tenderedKobo, customer: customer), headers: {'Idempotency-Key': key}) as Map<String, dynamic>;
      widget.onSold?.call();
      if (!mounted) return;
      setState(() {
        _takeStock(rows, items);
        _sold = (r['sale'] as Map<String, dynamic>?) ?? const {};
        _soldTo = customerName;
        _rows = [];
        _saleKeys.clear();
        _busy = false;
      });
    } on Offline {
      // No connection (or none in time): the sale is kept on the phone
      // under the same key and sent when the network is back. Sent twice,
      // it is one sale. Credit never comes here: it is refused before.
      // Kept before anything else: the screen may be gone by now (the
      // cashier went back while it was sending), the sale is not.
      if (how == 'credit' || _queue.full) {
        if (!mounted) return;
        setState(() => _busy = false);
        showTkToast(context, how == 'credit' ? 'On credit needs a connection. Try again when you are back online.' : 'Connect first: $saleMaxWaiting sales are waiting to be sent.', error: true);
        return;
      }
      final at = DateTime.now();
      final total = saleTotal(rows);
      try {
        _queue.add(
          key: key,
          at: at,
          totalKobo: total,
          words: [for (final r in rows) '${r.quantity} × ${itemName(items.firstWhere((x) => x['id'] == r.id, orElse: () => const {}), items)}'].join(', '),
          body: offlineSaleBody(rows, how, at, tenderedKobo: tenderedKobo),
        );
      } on Object {
        // The phone could not keep it (its storage): said, not hidden.
        if (!mounted) return;
        setState(() => _busy = false);
        showTkToast(context, 'This phone could not keep the sale. Try again when you are back online.', error: true);
        return;
      }
      if (!mounted) return;
      setState(() {
        _takeStock(rows, items);
        _sold = {
          'amount_kobo': total,
          'paid_how': how,
          'status': 'on_phone',
          'tendered_kobo': ?tenderedKobo,
          'lines': [
            for (final r in rows) {'item': itemName(items.firstWhere((x) => x['id'] == r.id, orElse: () => const {}), items), 'quantity': r.quantity, 'line_kobo': r.quantity * r.priceKobo},
          ],
        };
        _soldTo = null;
        _rows = [];
        _saleKeys.clear();
        _busy = false;
      });
    } on Object catch (e) {
      if (!mounted) return;
      // A price changed since the list was read: it is read again, the rows
      // follow the new prices, and the cashier sees the new total first.
      if (e is ApiError && e.status == 409 && e.body['code'] == 'prices_changed') {
        final was = items;
        await _load();
        if (!mounted) return;
        setState(() {
          _rows = repriced(rows, was, _items ?? was);
          _busy = false;
        });
        showTkToast(context, 'A price changed since this sale was started. Check the total, then take payment again.', error: true);
        return;
      }
      setState(() => _busy = false);
      showTkToast(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final items = _items;
    final sold = _sold;
    final total = saleTotal(_rows);
    final q = _search.text.trim();
    return TkPageScreen(
      title: 'Sell',
      backLabel: widget.backLabel,
      action: items == null || !_keeps ? null : TkHeadButton(icon: 'b-qr', label: _camera ? 'Close the camera' : 'Scan', onTap: () => setState(() => _camera = !_camera)),
      under: items == null || !_keeps
          ? null
          : Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (_camera)
                  Padding(
                    padding: const EdgeInsets.fromLTRB(20, 0, 20, 10),
                    child: ClipRRect(
                      borderRadius: BorderRadius.circular(14),
                      child: SizedBox(
                        height: MediaQuery.sizeOf(context).height * 0.26,
                        child: Semantics(label: 'The camera: point it at a barcode', child: sellCamera(context, const ['ean_13', 'ean_8', 'upc_a', 'upc_e', 'code_128'], _fromCamera)),
                      ),
                    ),
                  ),
                TkSearchBox(controller: _search, hint: 'Search items'),
              ],
            ),
      foot: items == null || !_keeps
          ? null
          : sold != null
          ? TkCta(label: 'Next sale', waits: false, onTap: _next)
          : Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  crossAxisAlignment: CrossAxisAlignment.baseline,
                  textBaseline: TextBaseline.alphabetic,
                  children: [
                    Expanded(child: Text(countWords(_rows), style: tkText(size: 15, color: t.muted))),
                    Text(naira(total), style: tkFigure(context, size: 24)),
                  ],
                ),
                const SizedBox(height: 10),
                TkCta(label: _busy ? 'Recording…' : (_rows.isEmpty ? 'Take payment' : 'Take payment ${naira(total)}'), waits: false, onTap: _rows.isEmpty || _busy ? null : _pay),
              ],
            ),
      children: [
        if (_queue.count > 0)
          TkListRow(
            title: _queue.held != null ? 'A sale could not be sent' : 'Waiting to send (${_queue.count})',
            sub: _queue.held != null ? 'Tap to see why' : (_t.offline.value ? 'No connection' : 'Sending'),
            icon: 'b-cloud-off',
            chevron: false,
            subColor: _queue.held != null ? t.danger : null,
            onTap: () => unawaited(_ask(() => showTkSheet<void>(context, (_) => _WaitingSheet(queue: _queue)))),
          ),
        if (items == null)
          _loadError != null ? TkCallout(leading: TkSquare('b-alert', color: look.red), title: _loadError!, color: look.red, subLines: 3, button: 'Try again', onPressed: _load) : const TkLoading(label: 'Opening the counter…')
        else if (!_keeps)
          const TkEmpty(icon: 'box', title: 'Your stock is not kept on Taskiem yet', line: 'Turn it on from Stock, then sell here.')
        else if (q.isNotEmpty)
          _results(items, q)
        else if (sold != null)
          _soldView(context, sold)
        else if (_rows.isEmpty)
          _tops(items)
        else
          _sale(context, items),
      ],
    );
  }

  Widget _itemRow(Map<String, dynamic> it, List<Map<String, dynamic>> items) {
    final name = itemName(it, items);
    final stock = _int(it['stock']);
    return TkListRow(
      title: name,
      sub: stock == null ? '' : '$stock left',
      icon: 'b-box',
      chevron: false,
      amountKobo: _int(it['price_kobo']) ?? 0,
      semanticsLabel: 'Add $name, ${naira(_int(it['price_kobo']) ?? 0)}',
      onTap: () => _add(it),
    );
  }

  Widget _results(List<Map<String, dynamic>> items, String q) {
    final found = searchItems(items, q);
    return TkSection(inset: 56, empty: 'No item with that name.', children: [for (final it in found.take(40)) _itemRow(it, items)]);
  }

  Widget _tops(List<Map<String, dynamic>> items) {
    final tops = topItems(items, _top);
    if (tops.isEmpty) return const TkEmpty(icon: 'box', title: 'Nothing with a price yet', line: 'Give your items a price in Stock to sell them here.');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_heard) Padding(padding: const EdgeInsets.fromLTRB(20, 0, 20, 4), child: Text('Scanner connected', style: tkText(size: 13.5, color: TkTheme.tokens(context).muted))),
        TkSection(title: 'Most sold', inset: 56, children: [for (final it in tops) _itemRow(it, items)]),
      ],
    );
  }

  Widget _sale(BuildContext context, List<Map<String, dynamic>> items) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final r in _rows)
          if (items.where((x) => x['id'] == r.id).firstOrNull case final it?)
            Builder(
              builder: (context) {
                final name = itemName(it, items);
                final warn = stockNote(it, r.quantity);
                final listed = _int(it['price_kobo']) ?? 0;
                return Container(
                  key: _rowKeys[r.id] ??= GlobalKey(debugLabel: 'row-${r.id}'),
                  margin: const EdgeInsets.symmetric(horizontal: 4),
                  padding: const EdgeInsets.symmetric(vertical: 10),
                  decoration: BoxDecoration(border: Border(bottom: BorderSide(color: look.line))),
                  child: Row(
                    children: [
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(name, style: tkText(size: 16, color: t.text)),
                            // The words line up with the name above them.
                            Transform.translate(
                              offset: const Offset(-6, 0),
                              child: TkTextButton(
                                label: r.priceKobo == listed ? '${naira(r.priceKobo)} each' : '${naira(r.priceKobo)} each, listed ${naira(listed)}',
                                semantics: 'Price of $name: ${naira(r.priceKobo)} each',
                                onTap: () => _price(r),
                              ),
                            ),
                            if (warn != null) Semantics(liveRegion: true, child: Text(warn, style: tkText(size: 13.5, weight: 600, color: t.warn))),
                          ],
                        ),
                      ),
                      const SizedBox(width: 10),
                      Column(
                        crossAxisAlignment: CrossAxisAlignment.end,
                        children: [
                          Text(naira(r.quantity * r.priceKobo), style: tkText(size: 16, weight: 600, color: t.text).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
                          const SizedBox(height: 6),
                          QtyStepper(name: name, n: r.quantity, on: true, onLess: () => _setQuantity(r.id, r.quantity - 1), onMore: () => _setQuantity(r.id, r.quantity + 1)),
                        ],
                      ),
                    ],
                  ),
                );
              },
            ),
      ],
    );
  }

  Widget _soldView(BuildContext context, Map<String, dynamic> sale) {
    final t = TkTheme.tokens(context);
    final amount = _int(sale['amount_kobo']) ?? 0;
    final tendered = _int(sale['tendered_kobo']);
    final short = (sale['short'] as List? ?? const []).whereType<String>().toList();
    final status = _str(sale['status']);
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 4, 4, 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Semantics(
            container: true,
            label: 'Sold ${naira(amount)}',
            excludeSemantics: true,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('Sold', style: tkText(size: 13, color: t.muted)),
                const SizedBox(height: 2),
                FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(naira(amount), style: tkFigure(context, size: 30))),
              ],
            ),
          ),
          if (short.isNotEmpty) ...[
            const SizedBox(height: 10),
            Text('More ${short.join(', ')} sold than the stock showed. The sale is recorded.', style: tkText(size: 13.5, weight: 600, color: t.warn)),
          ],
          const SizedBox(height: 12),
          TkLines([
            ('Paid by', _howWords[_str(sale['paid_how'])] ?? ''),
            if (tendered != null) ...[('Given', naira(tendered)), ('Change', naira(tendered - amount))],
            if (status == 'on_phone') ('Sent', 'Waiting to send: no connection'),
            if (status == 'waiting') ('Money', 'Waiting for it to come in'),
            if (status == 'matched') ('Money', 'It has come in'),
            if (_soldTo != null) ('Customer', _soldTo!),
            for (final l in _maps(sale['lines'])) ('${_int(l['quantity']) ?? 0} × ${_str(l['item'])}', naira(_int(l['line_kobo']) ?? 0)),
            if (_str(sale['reference']).isNotEmpty) ('Reference', _str(sale['reference'])),
          ]),
          const SizedBox(height: 6),
          // A receipt is for a buyer who asks: never forced on a sale. One
          // still on the phone has none yet: its link is the server's.
          if (_str(sale['id']).isNotEmpty) Transform.translate(
            offset: const Offset(-6, 0),
            child: TkTextButton(
              label: 'Send a receipt',
              onTap: _str(sale['id']).isEmpty ? null : () => unawaited(_ask(() => showTkSheet<void>(context, (_) => _ReceiptSheet(auth: widget.auth, sale: sale)))),
            ),
          ),
        ],
      ),
    );
  }
}

/// A sheet that only says something, with OK.
class _SaySheet extends StatelessWidget {
  const _SaySheet({required this.title, required this.words});
  final String title;
  final String words;

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: title,
    action: 'OK',
    onAction: () => Navigator.of(context).pop(),
    children: [Text(words, style: tkText(size: 15, lineHeight: 1.45, color: TkTheme.tokens(context).text))],
  );
}

/// Cash: what the buyer gave (or nothing said), and the change.
class _CashSheet extends StatefulWidget {
  const _CashSheet({required this.totalKobo});
  final int totalKobo;

  @override
  State<_CashSheet> createState() => _CashSheetState();
}

class _CashSheetState extends State<_CashSheet> {
  final _given = TextEditingController();

  @override
  void initState() {
    super.initState();
    _given.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _given.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final typed = _given.text.trim();
    final kobo = typed.isEmpty ? null : nairaKobo(typed);
    final bad = typed.isNotEmpty && kobo == null;
    final short = kobo != null && kobo < widget.totalKobo;
    return TkFormSheet(
      title: 'Cash',
      foot: kobo == null ? 'To pay ${naira(widget.totalKobo)}' : (short ? 'Short by ${naira(widget.totalKobo - kobo)}' : 'Change ${naira(kobo - widget.totalKobo)}'),
      action: 'Record sale',
      onAction: bad || short ? null : () => Navigator.of(context).pop((tendered: kobo)),
      children: [
        TkMoneyField(label: 'Amount given', controller: _given, hint: 'You can leave this empty', error: bad ? 'An amount, like 2000' : null),
        TkAnswers(
          label: 'Amounts the buyer may give',
          answers: [
            for (final k in cashChoices(widget.totalKobo)) (naira(k), () => _given.text = k % 100 == 0 ? (k ~/ 100).toString() : (k / 100).toStringAsFixed(2)),
          ],
        ),
        if (kobo != null && !short)
          Semantics(
            liveRegion: true,
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.baseline,
              textBaseline: TextBaseline.alphabetic,
              children: [
                Expanded(child: Text('Change', style: tkText(size: 15, color: t.muted))),
                Text(naira(kobo - widget.totalKobo), style: tkFigure(context, size: 24)),
              ],
            ),
          ),
      ],
    );
  }
}

/// Transfer or the terminal: the amount, the account to read out, then
/// the sale is recorded and waits for its money.
class _WaitSheet extends StatelessWidget {
  const _WaitSheet({required this.transfer, required this.totalKobo, this.account});
  final bool transfer;
  final int totalKobo;
  final Map<String, dynamic>? account;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = account;
    return TkFormSheet(
      title: transfer ? 'Transfer' : 'Terminal',
      action: 'Record sale',
      onAction: () => Navigator.of(context).pop(true),
      children: [
        Text(naira(totalKobo), style: tkFigure(context, size: 30)),
        Text(
          transfer ? (a == null ? 'The buyer sends the money to the shop’s account. The sale is matched to it when it comes in.' : 'Read this out to the buyer. The sale is matched to the money when it comes in.') : 'Take this amount on the shop’s terminal, then record the sale.',
          style: tkText(size: 14, lineHeight: 1.45, color: t.muted),
        ),
        if (transfer && a != null) TkLines([('Account name', _str(a['name'])), ('Account number', _str(a['number'])), ('Bank', _str(a['bank']))]),
      ],
    );
  }
}

/// A row's price, changed by someone who may.
class _PriceSheet extends StatefulWidget {
  const _PriceSheet({required this.name, required this.listedKobo, required this.nowKobo});
  final String name;
  final int listedKobo;
  final int nowKobo;

  @override
  State<_PriceSheet> createState() => _PriceSheetState();
}

class _PriceSheetState extends State<_PriceSheet> {
  late final _price = TextEditingController(text: (widget.nowKobo / 100).toStringAsFixed(widget.nowKobo % 100 == 0 ? 0 : 2));

  @override
  void initState() {
    super.initState();
    _price.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _price.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final kobo = nairaKobo(_price.text.trim());
    final ok = kobo != null && kobo > 0;
    return TkFormSheet(
      title: 'Price of ${widget.name}',
      foot: 'Listed price ${naira(widget.listedKobo)}',
      action: 'Save price',
      onAction: ok ? () => Navigator.of(context).pop(kobo) : null,
      children: [TkMoneyField(label: 'Price for one', controller: _price, error: ok || _price.text.trim().isEmpty ? null : 'An amount, like 1500')],
    );
  }
}

/// An item the shop does not keep yet: its name and price, for its barcode.
class _NewItemSheet extends StatefulWidget {
  const _NewItemSheet({required this.code});
  final String code;

  @override
  State<_NewItemSheet> createState() => _NewItemSheetState();
}

class _NewItemSheetState extends State<_NewItemSheet> {
  final _name = TextEditingController();
  final _price = TextEditingController();

  @override
  void initState() {
    super.initState();
    _name.addListener(() => setState(() {}));
    _price.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _name.dispose();
    _price.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final kobo = nairaKobo(_price.text.trim());
    final ok = _name.text.trim().isNotEmpty && kobo != null && kobo > 0;
    return TkFormSheet(
      title: 'New item',
      foot: 'Barcode ${widget.code}',
      action: 'Add and sell',
      onAction: ok ? () => Navigator.of(context).pop((name: _name.text.trim(), kobo: kobo)) : null,
      children: [
        TkFormGroup(children: [TkKitField(label: 'Name', child: TkField(label: 'Name', controller: _name, autofocus: true))]),
        TkMoneyField(label: 'Price', controller: _price, hint: '1500'),
      ],
    );
  }
}

/// On credit: a customer the name finds, or someone new.
class _CreditSheet extends StatefulWidget {
  const _CreditSheet({required this.auth, required this.totalKobo});
  final Auth auth;
  final int totalKobo;

  @override
  State<_CreditSheet> createState() => _CreditSheetState();
}

class _CreditSheetState extends State<_CreditSheet> {
  final _name = TextEditingController();
  final _phone = TextEditingController();
  Timer? _wait;
  var _found = <Map<String, dynamic>>[];
  var _asked = 0;

  @override
  void initState() {
    super.initState();
    _name.addListener(_changed);
  }

  @override
  void dispose() {
    _wait?.cancel();
    _name.dispose();
    _phone.dispose();
    super.dispose();
  }

  void _changed() {
    setState(() {});
    _wait?.cancel();
    final q = _name.text.trim();
    if (q.length < 2) {
      if (_found.isNotEmpty) setState(() => _found = []);
      return;
    }
    _wait = Timer(const Duration(milliseconds: 250), () async {
      final mine = ++_asked;
      try {
        final r = await widget.auth.transport.send('GET', '/v1/counter/customers?q=${Uri.encodeQueryComponent(q)}') as Map<String, dynamic>;
        if (mounted && mine == _asked) setState(() => _found = _maps(r['customers']));
      } on Object {
        if (mounted && mine == _asked) setState(() => _found = []);
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final name = _name.text.trim();
    final phone = _phone.text.trim();
    return TkFormSheet(
      title: 'On credit: who is buying?',
      foot: '${naira(widget.totalKobo)} goes on their account',
      action: 'Record for someone new',
      onAction: name.isEmpty ? null : () => Navigator.of(context).pop((customer: {'name': name, if (phone.isNotEmpty) 'phone': phone}, name: name)),
      children: [
        TkFormGroup(children: [TkKitField(label: 'Customer’s name', child: TkField(label: 'Customer’s name', controller: _name, autofocus: true))]),
        if (_found.isNotEmpty)
          TkSection(
            inset: 56,
            children: [
              for (final c in _found)
                TkListRow(
                  title: _str(c['name']),
                  sub: '${(_int(c['owes_kobo']) ?? 0) > 0 ? 'Owes ${naira(_int(c['owes_kobo'])!)}' : 'Owes nothing'}${_str(c['phone']).isEmpty ? '' : ' · ${_str(c['phone'])}'}',
                  icon: 'b-person',
                  chevron: false,
                  onTap: () => Navigator.of(context).pop((customer: {'key': _str(c['key'])}, name: _str(c['name']))),
                ),
            ],
          ),
        TkFormGroup(children: [TkKitField(label: 'Phone number, for someone new', child: TkField(label: 'Phone number, for someone new', controller: _phone, keyboard: TextInputType.phone, hint: 'You can leave this empty'))]),
      ],
    );
  }
}

/// A receipt for a buyer who asks for one (counter §7): written in
/// WhatsApp on this phone to their number, or sent as a text message from
/// the business, or its link copied. The number is asked only here and is
/// kept nowhere but in the message sent to it.
class _ReceiptSheet extends StatefulWidget {
  const _ReceiptSheet({required this.auth, required this.sale});
  final Auth auth;
  final Map<String, dynamic> sale;

  @override
  State<_ReceiptSheet> createState() => _ReceiptSheetState();
}

class _ReceiptSheetState extends State<_ReceiptSheet> {
  final _phone = TextEditingController();
  bool _busy = false;

  String get _id => _str(widget.sale['id']);

  @override
  void initState() {
    super.initState();
    _phone.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _phone.dispose();
    super.dispose();
  }

  bool get _ok {
    final t = _phone.text.trim();
    return RegExp(r'^[+\d][\d\s-]*$').hasMatch(t) && t.replaceAll(RegExp(r'\D'), '').length >= 10;
  }

  Future<void> _send(String how) async {
    setState(() => _busy = true);
    try {
      final r = await widget.auth.transport.send('POST', '/v1/stock/sales/$_id/receipt/send', body: {'phone': _phone.text.trim(), 'how': how}) as Map<String, dynamic>;
      if (!mounted) return;
      if (how == 'whatsapp') {
        final open = Uri.tryParse(_str(r['open']));
        final opened = open != null && await openOutside(open);
        if (!mounted) return;
        if (!opened) {
          setState(() => _busy = false);
          showTkToast(context, 'WhatsApp could not be opened on this phone. Send it as a text message.', error: true);
          return;
        }
        Navigator.of(context).pop();
        return;
      }
      Navigator.of(context).pop();
      showTkToast(context, 'Sent to ${_str(r['to'])} as a text message.');
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _busy = false);
      showTkToast(context, errorWords(e), error: true);
    }
  }

  Future<void> _copy() async {
    try {
      // The sale's receipt link is the one its card in the chat shares.
      final r = await widget.auth.transport.send('GET', '/v1/stock/sales/$_id') as Map<String, dynamic>;
      final link = _str(r['receipt_url']);
      if (!mounted) return;
      if (link.isEmpty) return showTkToast(context, 'This receipt has no link to copy.', error: true);
      await Clipboard.setData(ClipboardData(text: link));
      if (mounted) showTkToast(context, 'The receipt’s link is copied.');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final go = _ok && !_busy;
    return TkFormSheet(
      title: 'Send a receipt',
      foot: '${naira(_int(widget.sale['amount_kobo']) ?? 0)} · ${_str(widget.sale['reference'])}',
      action: 'Send on WhatsApp',
      onAction: go ? () => _send('whatsapp') : null,
      second: 'Text message',
      onSecond: go ? () => _send('sms') : null,
      children: [
        TkFormGroup(children: [TkKitField(label: 'The buyer’s phone number', child: TkField(label: 'The buyer’s phone number', controller: _phone, keyboard: TextInputType.phone, hint: '0803 123 4567', autofocus: true))]),
        TkTextButton(label: 'Copy its link', onTap: _busy ? null : _copy),
      ],
    );
  }
}

/// The sales made with no connection that wait on this phone, oldest
/// first. One the server refused says why, and can be tried again or put
/// away; the others wait behind it.
class _WaitingSheet extends StatefulWidget {
  const _WaitingSheet({required this.queue});
  final SaleQueue queue;

  @override
  State<_WaitingSheet> createState() => _WaitingSheetState();
}

class _WaitingSheetState extends State<_WaitingSheet> {
  @override
  void initState() {
    super.initState();
    widget.queue.addListener(_changed);
  }

  @override
  void dispose() {
    widget.queue.removeListener(_changed);
    super.dispose();
  }

  void _changed() {
    if (!mounted) return;
    if (widget.queue.count == 0) {
      Navigator.of(context).pop();
      return;
    }
    setState(() {});
  }

  Future<void> _remove(SaleWaiting s) async {
    final go = await askSure(
      context,
      title: 'Remove this sale of ${naira(s.totalKobo)}?',
      body: 'The server has not taken it, so it will be in no record. Do this only if the sale did not happen.',
      ok: 'Remove',
      danger: true,
    );
    if (go) widget.queue.remove(s.id);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final all = widget.queue.waiting;
    final held = widget.queue.held;
    return TkFormSheet(
      title: 'Waiting to send',
      foot: all.length == 1 ? '1 sale, ${naira(all.first.totalKobo)}' : '${all.length} sales, ${naira(all.fold<int>(0, (n, s) => n + s.totalKobo))}',
      action: held != null ? 'Try again' : 'Send now',
      onAction: () => unawaited(held != null ? widget.queue.retry(held.id) : widget.queue.send()),
      children: [
        Text(
          held != null ? 'The first sale below could not be sent. The others wait behind it.' : 'These were made with no connection. They are sent in order when you are back online.',
          style: tkText(size: 14, lineHeight: 1.45, color: t.muted),
        ),
        TkSection(
          inset: 56,
          children: [
            for (final s in all)
              TkListRow(
                title: s.words,
                sub: s.refused ?? '${_howWords[s.how] ?? ''} · ${_clock(s.at)}',
                subColor: s.refused != null ? t.danger : null,
                subLines: 3,
                icon: 'b-receipt',
                chevron: false,
                amountKobo: s.totalKobo,
                onTap: s.refused != null ? () => unawaited(_remove(s)) : null,
                amountSub: s.refused != null ? 'Remove' : null,
                amountSubColor: s.refused != null ? t.danger : null,
              ),
          ],
        ),
      ],
    );
  }
}

/// A time of day as a till prints it: "09:05".
String _clock(DateTime at) {
  final l = at.toLocal();
  return '${l.hour.toString().padLeft(2, '0')}:${l.minute.toString().padLeft(2, '0')}';
}
