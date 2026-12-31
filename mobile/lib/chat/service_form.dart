// A service and a price list from their tools (M6 parts V, L; web/src/
// pages/ChatToolForms.tsx ServiceForm, PriceListForm; lib/bookings.ts
// serviceRow; lib/storefront.ts itemRow): a service's name, how long it
// takes and its price, kept in the business's services table; a list's
// prices, each in naira.

import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/forms.dart';
import '../kit/kit.dart';
import '../kit/list.dart';
import 'groups.dart' show askSure;
import '../kit/sheet.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/mobile.dart' show TkFormGroup;
import '../kit/open_money.dart' show TkWrong;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'words.dart' show naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int? _int(Object? v) => (v as num?)?.toInt();

/// toolforms.ts serviceLine: "New service: Rice milling, 30 min, ₦2,500".
String serviceLine(String name, int minutes, int? kobo) => 'New service: $name, $minutes min, ${kobo == null ? 'price on the day' : naira(kobo)}';

/// storefront.ts itemRow and bookings.ts serviceRow: a services table row
/// from what the owner types, in the table's own columns; or why not.
({Map<String, Object?>? row, String? error}) serviceRow(Map<String, dynamic> columns, String name, String minutes, String price) {
  final n = name.trim();
  if (n.isEmpty) return (row: null, error: 'Give the item a name.');
  final nameCol = columns['name'] as String?;
  if (nameCol == null || nameCol.isEmpty) return (row: null, error: 'The catalogue has no name column.');
  final row = <String, Object?>{nameCol: n};
  final p = price.replaceAll(RegExp(r'[₦,\s]'), '');
  if (p.isNotEmpty) {
    if (!RegExp(r'^\d+(\.\d{1,2})?$').hasMatch(p)) return (row: null, error: 'Write the price as a number of naira, such as 1500.');
    final priceCol = columns['price'] as String?;
    if (priceCol == null || priceCol.isEmpty) return (row: null, error: 'The catalogue has no price column.');
    final nairaN = double.parse(p);
    row[priceCol] = columns['price_unit'] == 'kobo' ? (nairaN * 100).round() : (nairaN == nairaN.roundToDouble() ? nairaN.round() : nairaN);
  }
  final m = int.tryParse(minutes.trim());
  if (m == null || m < 5 || m > 480) return (row: null, error: 'Say how long it takes in minutes, from 5 to 480.');
  final dur = columns['duration'] as String?;
  if (dur == null || dur.isEmpty) return (row: null, error: 'The services have no duration column.');
  row[dur] = m;
  // A services table keeps no "available" flag the editor sets.
  row.remove(columns['available']);
  return (row: row, error: null);
}

/// ChatToolForms.tsx ServiceForm: a service, new or as it is.
class ServiceForm extends StatefulWidget {
  const ServiceForm({super.key, required this.auth, this.service, required this.onSaved, this.canEdit = true});
  final Auth auth;
  final Map<String, dynamic>? service;
  final void Function(String? line) onSaved;
  final bool canEdit;

  @override
  State<ServiceForm> createState() => _ServiceFormState();
}

class _ServiceFormState extends State<ServiceForm> {
  Map<String, dynamic>? _sf;
  String? _error;
  late final _name = TextEditingController(text: widget.service?['name'] as String? ?? '');
  late final _took = TextEditingController(text: '${_int(widget.service?['duration_minutes']) ?? 30}');
  int get _minutes => int.tryParse(_took.text) ?? 0;
  late final _price = TextEditingController(text: _int(widget.service?['price_kobo']) != null ? nairaText(_int(widget.service!['price_kobo'])!) : '');

  Transport get _t => widget.auth.transport;

  @override
  void initState() {
    super.initState();
    _name.addListener(() => setState(() {}));
    _took.addListener(() => setState(() {}));
    _t
        .send('GET', '/v1/storefront')
        .then(
          (r) {
            if (mounted) setState(() => _sf = (r as Map?)?.cast<String, dynamic>() ?? {});
          },
          onError: (Object e) {
            if (mounted) setState(() => _error = e is ApiError ? e.words : 'You’re offline. Try again when you’re back online.');
          },
        );
  }

  @override
  void dispose() {
    _name.dispose();
    _took.dispose();
    _price.dispose();
    super.dispose();
  }

  Future<void> _refresh() async {
    try {
      await _t.send('POST', '/v1/storefront/catalogue/refresh', body: const {});
    } on Object {
      // The page reads it later.
    }
  }

  @override
  Widget build(BuildContext context) {
    final sf = _sf;
    if (sf == null) {
      return _error != null ? Padding(padding: const EdgeInsets.all(20), child: TkWrong(_error!)) : const TkLoading();
    }
    final table = sf['services_table'] as String?;
    if (table == null || table.isEmpty) {
      return ListView(
        children: const [TkEmpty(icon: 'clock', title: 'Services are not set up yet', line: 'Open services to choose where your services are kept.')],
      );
    }
    final cols = (sf['services_columns'] as Map?)?.cast<String, dynamic>() ?? const {};
    final s = widget.service;
    Future<String?> save() async {
      final made = serviceRow(cols, _name.text, '$_minutes', _price.text);
      // Emptied, it has no price now: priced on the day.
      final priceCol = cols['price'] as String?;
      if (widget.service != null && _price.text.trim().isEmpty && priceCol != null && priceCol.isNotEmpty) made.row?[priceCol] = null;
      if (made.error != null) throw FormProblem(made.error!);
      if (s == null) {
        final has = await _t.send('GET', '/v1/storefront/services');
        for (final x in ((has as Map?)?['items'] as List? ?? const []).cast<Map>()) {
          final same = '${x['name'] ?? ''}'.trim();
          if (same.toLowerCase() == _name.text.trim().toLowerCase()) {
            throw FormProblem('$same is in your services already. Open it to change it, or give this one another name.');
          }
        }
      }
      if (s != null) {
        await _t.send('PATCH', '/v1/tables/$table/rows/${Uri.encodeComponent(s['id'] as String)}', body: {'set': made.row});
      } else {
        await _t.send('POST', '/v1/tables/$table/rows', body: {'row': made.row});
      }
      await _refresh();
      return s != null ? '${_name.text.trim()}: saved' : serviceLine(_name.text.trim(), _minutes, nairaKobo(_price.text));
    }

    Future<void> remove() async {
      if (s == null) return;
      final yes = await askSure(context, title: 'Remove ${s['name']}?', body: 'Customers can no longer book it.', ok: 'Remove service', danger: true, icon: 'b-trash', cancel: 'Keep it');
      if (!yes) return;
      try {
        await _t.send('DELETE', '/v1/tables/$table/rows/${Uri.encodeComponent(s['id'] as String)}');
        await _refresh();
        widget.onSaved('${s['name']}: removed');
      } on Object catch (e) {
        if (mounted) setState(() => _error = errorWords(e));
      }
    }

    final wide = MediaQuery.textScalerOf(context).scale(10) > 13;
    final price = TkMoneyField(label: 'Price', controller: _price, hint: '0');
    final takes = TkKitField(
      label: 'Takes',
      child: TkTextBox(controller: _took, digits: 3, hint: '30', end: Text('minutes', style: tkText(size: 17, color: TkTheme.tokens(context).muted))),
    );
    return TkToolForm(
      save: save,
      onSaved: widget.onSaved,
      saveWords: s != null ? 'Save' : 'Add service',
      ready: _name.text.trim().isNotEmpty && _minutes > 0,
      canEdit: widget.canEdit,
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Name',
              child: TkTextBox(controller: _name, hint: 'Rice milling, per bag', max: 120),
            ),
            if (wide) ...[takes, price] else Row(crossAxisAlignment: CrossAxisAlignment.start, children: [Expanded(child: takes), const SizedBox(width: 22), Expanded(child: price)]),
            TkChoiceChips<int>(
              label: 'How long it takes',
              chips: const [(30, '30 min'), (60, '1 hour'), (90, '1 hour 30'), (120, '2 hours')],
              on: _minutes,
              onPick: (n) => _took.text = '$n',
            ),
          ],
        ),
        if (_error != null) TkWrong(_error!),
        if (s != null && widget.canEdit) Center(child: TkTextButton(label: 'Remove this service', danger: true, onTap: remove)),
      ],
    );
  }
}

/// ChatToolForms.tsx PriceListForm: a list's prices, each in naira.
class PriceListForm extends StatefulWidget {
  const PriceListForm({super.key, required this.auth, required this.list, required this.onSaved, this.canEdit = true});
  final Auth auth;
  final Map<String, dynamic> list;
  final void Function(String? line) onSaved;
  final bool canEdit;

  @override
  State<PriceListForm> createState() => _PriceListFormState();
}

class _PriceListFormState extends State<PriceListForm> {
  late final List<Map<String, dynamic>> _items = _maps(widget.list['items']);
  late final List<TextEditingController> _prices = [
    for (final it in _items) TextEditingController(text: nairaText(_int(it['price_kobo']) ?? 0))..addListener(() => setState(() {})),
  ];

  @override
  void dispose() {
    for (final c in _prices) {
      c.dispose();
    }
    super.dispose();
  }

  Future<String?> _save() async {
    var changed = 0;
    final items = <Map<String, Object?>>[];
    for (var i = 0; i < _items.length; i++) {
      final it = _items[i];
      final to = nairaKobo(_prices[i].text);
      if (to != _int(it['price_kobo'])) changed++;
      final own = [
        for (final z in _maps(it['sizes']))
          if ((_int(z['price_kobo']) ?? 0) > 0) {'item_id': z['item_id'], 'price_kobo': z['price_kobo']},
      ];
      items.add({
        'item_id': it['item_id'],
        'price_kobo': to,
        'min_quantity': it['min_quantity'],
        'available': it['available'],
        // Its prices by quantity, those still under the price.
        if (_maps(it['breaks']).isNotEmpty)
          'breaks': [
            for (final b in _maps(it['breaks']))
              if ((_int(b['price_kobo']) ?? 0) < (to ?? 0)) b,
          ],
        if (own.isNotEmpty) 'sizes': own,
      });
    }
    if (changed == 0) return null;
    await widget.auth.transport.send('PUT', '/v1/price-lists/${widget.list['id']}/items', body: {'items': items});
    return '${widget.list['name']}: saved';
  }

  @override
  Widget build(BuildContext context) {
    if (_items.isEmpty) {
      return ListView(
        children: const [TkEmpty(icon: 'tag', title: 'Nothing on this list yet', line: 'Open price lists to add items to it.')],
      );
    }
    final bad = _prices.any((p) => !((nairaKobo(p.text) ?? 0) > 0));
    return TkToolForm(
      save: _save,
      onSaved: widget.onSaved,
      ready: !bad,
      canEdit: widget.canEdit,
      children: [
        TkFormGroup(
          children: [
            for (var i = 0; i < _items.length; i++)
              TkKitField(
                key: ValueKey(_items[i]['item_id']),
                label: '${_items[i]['name'] ?? ''}${(_items[i]['unit'] as String? ?? '').isNotEmpty ? ' · a ${_items[i]['unit']}' : ''}',
                child: TkTextBox(controller: _prices[i], money: true, prefix: '₦'),
              ),
          ],
        ),
      ],
    );
  }
}
