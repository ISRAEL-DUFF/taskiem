// The seller's price lists (M6 part R; web/src/pages/PriceLists.tsx
// StorefrontPriceLists, ListItemsModal, ShareModal, LinkPricesModal,
// OffersCard; lib/deals.ts breaksProblem), opened from Prices' "Open price
// lists": lists built on the business's own stock items, shared with
// linked buyers; one business's own prices; and how far staff may agree
// to an offer.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../kit/polling.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/forms.dart' show nairaText;
import '../kit/kit.dart';
import '../kit/modal.dart';
import 'groups.dart' show askSure;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField, showTkSheet;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'product_form.dart' show hasSizes, sizesWords;
import 'sizes_forms.dart' show choicesOf, sizesOf, variantLabel, variantOf;
import 'stock_page.dart' show feeKobo;
import 'words.dart' show naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int? _int(Object? v) => (v as num?)?.toInt();

const maxBreaks = 5;

/// deals.ts breaksProblem: each a larger quantity than the last (and than
/// its minimum), each a lower price; "" when none.
String breaksProblem(int min, int price, List<({int? qty, int? price})> breaks) {
  if (breaks.length > maxBreaks) return 'Up to $maxBreaks quantity prices.';
  var q = min < 1 ? 1 : min;
  var p = price;
  for (final b in breaks) {
    if (b.qty == null || b.qty! <= q) return 'Each quantity is more than the one before it.';
    if (b.price == null || b.price! <= 0 || b.price! >= p) return 'Each price is lower than the one before it.';
    q = b.qty!;
    p = b.price!;
  }
  return '';
}

class PriceListsPage extends StatefulWidget {
  const PriceListsPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<PriceListsPage> createState() => _PriceListsPageState();
}

class _PriceListsPageState extends State<PriceListsPage> with Polling {
  List<Map<String, dynamic>>? _lists;
  List<Map<String, dynamic>> _active = const [];
  String? _error;
  bool _busy = false;
  final _name = TextEditingController();

  Transport get _t => widget.auth.transport;

  @override
  void initState() {
    super.initState();
    _name.addListener(() => setState(() {}));
    _load();
    startPolling(const Duration(seconds: 60), _load);
  }

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  String _why(Object e) => e is ApiError ? e.message : 'You’re offline. This shows when you’re back online.';

  Future<void> _load() async {
    try {
      final r = await _t.send('GET', '/v1/price-lists');
      if (mounted) setState(() => (_lists = _maps((r as Map)['lists']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = _why(e));
    }
    try {
      final r = await _t.send('GET', '/v1/links');
      if (mounted) setState(() => _active = _maps((r as Map)['links']).where((l) => l['state'] == 'active').toList());
    } on Object {
      // Offline: no names, "A business".
    }
  }

  String _nameOf(String id) => _active.where((l) => l['id'] == id).map((l) => l['name'] as String? ?? '').firstOrNull ?? 'A business';

  Future<void> _run(Future<void> Function() f, String done) async {
    setState(() => (_busy = true, _error = null));
    try {
      await f();
      if (mounted) showTkToast(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) setState(() => _error = _why(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _modal(String title, Widget Function(BuildContext) form) async {
    final saved = await showTkModal<bool>(context, title: title, builder: form);
    if (saved == true) await _load();
  }

  /// As drawn: a list's items, or who sees it, as a sheet with Cancel and
  /// Save at its foot.
  Future<void> _sheet(Widget Function(BuildContext) form) async {
    final saved = await showTkSheet<bool>(context, form);
    if (saved == true) await _load();
  }


  /// How many businesses see one of the lists.
  int _sharedWith(List<Map<String, dynamic>> lists) => {for (final l in lists) ...((l['links'] as List?) ?? const []).whereType<String>()}.length;

  /// A list as drawn: its name and who sees it; tapped, its items; share
  /// and ⋯ (Delete) as round icons.
  Widget _listCard(TkTokens t, Map<String, dynamic> l) {
    final look = TkLook.of(context);
    final n = _maps(l['items']).length;
    final links = ((l['links'] as List?) ?? const []).whereType<String>().toList();
    // Calm: a row flat on the page, Share and More as plain grey icons.
    return Row(
      children: [
        Expanded(
          child: TkListRow(
            title: l['name'] as String? ?? '',
            sub: '$n item${n == 1 ? '' : 's'} · ${links.isEmpty ? 'not shared' : 'shared with ${links.map(_nameOf).join(', ')}'}',
            icon: 'tag',
            square: look.blue,
            semanticsLabel: 'Items of ${l['name']}',
            onTap: () => _sheet((_) => _ListItems(auth: widget.auth, list: l)),
          ),
        ),
        TkHeadButton(icon: 'b-share', label: 'Share ${l['name']}', onTap: () => _sheet((_) => _Share(auth: widget.auth, list: l, links: _active))),
        TkHeadButton(
          icon: 'b-more',
          label: 'More for ${l['name']}',
          onTap: () async {
            final pick = await showTkModalChoices(context, title: l['name'] as String? ?? 'This list', choices: const [('delete', 'Delete')]);
            if (pick != 'delete' || !mounted) return;
            final yes = await askSure(
              context,
              title: 'Delete ${l['name']}?',
              body: 'The businesses it is shared with no longer see it. Open orders keep their prices.',
              ok: 'Delete list',
              danger: true,
              icon: 'b-trash',
              cancel: 'Keep it',
            );
            if (yes) await _run(() async => _t.send('DELETE', '/v1/price-lists/${l['id']}'), 'Deleted');
          },
        ),
      ],
    );
  }

  /// The new list's name, in its sheet; Make sends it.
  Future<void> _newList() => showTkSheet<void>(
    context,
    (sheet) => TkAppLook(
      child: ListenableBuilder(
        listenable: _name,
        builder: (ctx, _) => TkFormSheet(
          title: 'New price list',
          action: 'Make',
          onAction: _name.text.trim().isEmpty
              ? null
              : () {
                  Navigator.of(sheet).pop();
                  unawaited(_run(() async {
                    await _t.send('POST', '/v1/price-lists', body: {'name': _name.text.trim()});
                    _name.clear();
                  }, 'Price list made'));
                },
          children: [
            TkKitField(
              label: 'Its name',
              child: Semantics(
                label: 'New price list’s name',
                child: TkTextBox(controller: _name, hint: 'Like Trade or VIP', max: 80, voice: false, autofocus: true),
              ),
            ),
          ],
        ),
      ),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final lists = _lists;
    return TkPageScreen(
      title: 'Price lists',
      titleSize: 30,
      onRefresh: _load,
      description: 'The prices linked businesses that buy from you see, from your own stock items. Share a list with them, and give one their own prices.',
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (lists == null && _error == null) Text('Loading your price lists…', style: tkHint(t)),
        if (lists != null) ...[
          if (lists.isNotEmpty)
            TkTopCard(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  TkEyebrow('Shared', color: TkLook.of(context).blueInk, trailing: lists.length == 1 ? '1 list' : '${lists.length} lists'),
                  const SizedBox(height: 6),
                  Text(_sharedWith(lists) == 1 ? '1 business' : '${_sharedWith(lists)} businesses', style: tkFigure(context)),
                  Text('see a price list from you', style: tkText(size: 13, color: t.muted)),
                ],
              ),
            ),
          TkSection(title: 'Your price lists', inset: 56, children: [for (final l in lists) _listCard(t, l)]),
          if (lists.isEmpty)
            Text('No price lists yet. Make one, add items from your stock, and share it with the businesses that buy from you.', style: tkHint(t)),
          // A new list: a green row, its name asked in a sheet (the
          // review, 22 December 2026).
          TkListRow(
            title: 'New price list',
            icon: 'b-plus',
            accent: true,
            chevron: false,
            onTap: _busy ? null : () => unawaited(_newList()),
          ),
          if (lists.any((l) => ((l['links'] as List?) ?? const []).isNotEmpty))
            TkSection(
              title: 'A business’s own prices',
              children: [
                for (final l in lists)
                  for (final id in ((l['links'] as List?) ?? const []).whereType<String>())
                    TkListRow(
                      title: _nameOf(id),
                      letters: _nameOf(id),
                      sub: l['name'] as String? ?? '',
                      chevron: false,
                      trailing: TkTextButton(
                        label: 'Their prices',
                        semantics: 'Their prices for ${_nameOf(id)}',
                        onTap: () => _modal('${_nameOf(id)}’s prices', (_) => _LinkPrices(auth: widget.auth, link: id, name: _nameOf(id))),
                      ),
                    ),
              ],
            ),
          _Offers(key: const ValueKey('offers'), auth: widget.auth),
        ],
      ],
    );
  }
}

/// The modal's Save and Cancel, Save first (`.row-actions`).
Widget _saveCancel(BuildContext context, {required VoidCallback? save, bool busy = false}) => Wrap(
  spacing: 8,
  children: [
    TkButton(label: 'Save', primary: true, enabled: !busy, onPressed: save),
    TkButton(label: 'Cancel', onPressed: () => Navigator.of(context).pop(false)),
  ],
);

/// A price as it is shown to change, as drawn: 39,500 (feeKobo reads the
/// commas back).
String _money(int kobo) => nairaText(kobo);

class _Row {
  _Row(this.item, Map<String, dynamic>? on, VoidCallback changed)
    : on = on != null,
      price = TextEditingController(text: _money(_int(on?['price_kobo']) ?? _int(item['price_kobo']) ?? 0)),
      min = TextEditingController(text: '${_int(on?['min_quantity']) ?? 1}'),
      available = on?['available'] as bool? ?? true,
      breaks = [
        for (final b in _maps(on?['breaks']))
          (qty: TextEditingController(text: '${b['min_quantity']}'), price: TextEditingController(text: _money(_int(b['price_kobo']) ?? 0))),
      ],
      sizePrices = {
        for (final z in _maps(on?['sizes']))
          if ((_int(z['price_kobo']) ?? 0) > 0) z['item_id'] as String: TextEditingController(text: _money(_int(z['price_kobo'])!)),
      } {
    for (final c in [
      price,
      min,
      for (final b in breaks) ...[b.qty, b.price],
      ...sizePrices.values,
    ]) {
      c.addListener(changed);
    }
  }
  final Map<String, dynamic> item;
  bool on;
  final TextEditingController price;
  final TextEditingController min;
  bool available;
  final List<({TextEditingController qty, TextEditingController price})> breaks;
  final Map<String, TextEditingController> sizePrices;

  List<({int? qty, int? price})> get typedBreaks => [
    for (final b in breaks) (qty: RegExp(r'^\d+$').hasMatch(b.qty.text) ? int.parse(b.qty.text) : null, price: feeKobo(b.price.text)),
  ];
}

/// PriceLists.tsx ListItemsModal: which of the business's own items are
/// on the list, at what price, at least how many, whether available, a
/// product's sizes' own prices, and lower prices for more.
class _ListItems extends StatefulWidget {
  const _ListItems({required this.auth, required this.list});
  final Auth auth;
  final Map<String, dynamic> list;

  @override
  State<_ListItems> createState() => _ListItemsState();
}

class _ListItemsState extends State<_ListItems> {
  List<_Row>? _rows;
  List<Map<String, dynamic>> _all = const [];
  String? _error;
  bool _busy = false;
  final _openSizes = <String>{};

  void _changed() => setState(() {});

  @override
  void initState() {
    super.initState();
    widget.auth.transport
        .send('GET', '/v1/stock')
        .then(
          (r) {
            if (!mounted) return;
            final items = _maps((r as Map)['items']);
            final on = _maps(widget.list['items']);
            setState(() {
              _all = items;
              _rows = [for (final it in items.where((x) => x['variant_of'] == null)) _Row(it, on.where((x) => x['item_id'] == it['id']).firstOrNull, _changed)];
            });
          },
          onError: (Object e) {
            if (mounted) {
              setState(
                () => _error = e is ApiError && e.status == 409
                    ? 'Keep your stock on Taskiem first: its items are what a price list sells.'
                    : (e is ApiError ? e.message : 'You’re offline. Try again when you’re back online.'),
              );
            }
          },
        );
  }

  Future<void> _save() async {
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send(
        'PUT',
        '/v1/price-lists/${widget.list['id']}/items',
        body: {
          'items': [
            for (final r in _rows!.where((r) => r.on))
              {
                'item_id': r.item['id'],
                'price_kobo': feeKobo(r.price.text),
                'min_quantity': int.parse(r.min.text),
                'available': r.available,
                'breaks': [
                  for (final b in r.typedBreaks) {'min_quantity': b.qty, 'price_kobo': b.price},
                ],
                if (hasSizes(r.item))
                  'sizes': [
                    for (final e in r.sizePrices.entries)
                      if (e.value.text.trim().isNotEmpty) {'item_id': e.key, 'price_kobo': feeKobo(e.value.text)},
                  ],
              },
          ],
        },
      );
      if (!mounted) return;
      showTkToast(context, 'Saved. The businesses it is shared with see it now.');
      Navigator.of(context).pop(true);
    } on ApiError catch (e) {
      if (mounted) setState(() => (_error = e.message, _busy = false));
    } on Offline {
      if (mounted) setState(() => (_error = 'You’re offline. Try again when you’re back online.', _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final rows = _rows;
    bool badRow(_Row r) =>
        r.on &&
        (!((feeKobo(r.price.text) ?? 0) > 0) ||
            !RegExp(r'^\d+$').hasMatch(r.min.text) ||
            int.parse(r.min.text) < 1 ||
            r.sizePrices.values.any((p) => p.text.trim().isNotEmpty && !((feeKobo(p.text) ?? 0) > 0)));
    final bad = rows?.where(badRow).firstOrNull;
    final badBreaks = rows
        ?.where((r) => r.on && bad == null)
        .map((r) => (r: r, why: breaksProblem(int.parse(r.min.text), feeKobo(r.price.text)!, r.typedBreaks)))
        .where((x) => x.why.isNotEmpty)
        .firstOrNull;
    final n = _maps(widget.list['items']).length;
    return TkFormSheet(
      title: 'Items of ${widget.list['name']}',
      crumb: '$n on the list',
      action: _busy ? 'Saving…' : 'Save',
      onAction: _busy || rows == null || bad != null || badBreaks != null ? null : _save,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(false),
      children: [TkFormGroup(children: [Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_error != null) Padding(padding: const EdgeInsets.only(bottom: 10), child: TkErrorBox(_error!)),
        if (rows == null && _error == null) Text('Loading your items…', style: tkHint(t)),
        if (rows != null && rows.isEmpty) Text('No stock items yet. Add them on the Stock page.', style: tkHint(t)),
        if (rows != null)
          for (final r in rows)
            Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  TkChoiceRow(
                    radio: false,
                    control: TkCheckbox(checked: r.on),
                    label: Text(
                      '${r.item['name']}${(r.item['unit'] as String? ?? '').isNotEmpty ? ' (${r.item['unit']})' : ''}',
                      style: tkText(size: 15, weight: 600, color: t.text),
                    ),
                    onTap: () => setState(() => r.on = !r.on),
                  ),
                  if (r.on)
                    Padding(
                      padding: const EdgeInsets.only(left: 32),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          Row(
                            children: [
                              Expanded(
                                child: TkKitField(
                                  label: 'Price (₦)',
                                  child: TkTextBox(controller: r.price, money: true, height: 44, size: 16),
                                ),
                              ),
                              const SizedBox(width: 10),
                              SizedBox(
                                width: 100,
                                child: TkKitField(
                                  label: 'At least',
                                  child: TkTextBox(controller: r.min, digits: 6, height: 44, size: 16),
                                ),
                              ),
                            ],
                          ),
                          const SizedBox(height: 8),
                          TkChoiceRow(
                            radio: false,
                            control: TkCheckbox(checked: r.available),
                            label: Text('Available', style: tkText(size: 15, color: t.text)),
                            onTap: () => setState(() => r.available = !r.available),
                          ),
                          if (hasSizes(r.item)) ...[
                            TkLink(
                              label: '${sizesWords(sizesOf(_all, r.item['id'] as String).length)}: some cost more or less',
                              onTap: () =>
                                  setState(() => _openSizes.contains(r.item['id']) ? _openSizes.remove(r.item['id']) : _openSizes.add(r.item['id'] as String)),
                            ),
                            if (_openSizes.contains(r.item['id'])) ...[
                              Text('Each goes on the list at the price above unless you give it its own.', style: tkHint(t)),
                              for (final z in sizesOf(_all, r.item['id'] as String))
                                Padding(
                                  padding: const EdgeInsets.only(top: 6),
                                  child: TkKitField(
                                    label: '${variantLabel(variantOf(z), choicesOf(r.item))} (₦)',
                                    child: TkTextBox(
                                      controller: r.sizePrices.putIfAbsent(z['id'] as String, () => TextEditingController()..addListener(_changed)),
                                      money: true,
                                      hint: r.price.text,
                                      height: 44,
                                      size: 16,
                                    ),
                                  ),
                                ),
                            ],
                          ],
                          for (var k = 0; k < r.breaks.length; k++)
                            Semantics(
                              container: true,
                              label: '${r.item['name']}: quantity price ${k + 1}',
                              explicitChildNodes: true,
                              child: Padding(
                                padding: const EdgeInsets.only(top: 8),
                                child: Row(
                                  crossAxisAlignment: CrossAxisAlignment.end,
                                  children: [
                                    SizedBox(
                                      width: 90,
                                      child: TkKitField(
                                        label: 'From',
                                        child: TkTextBox(controller: r.breaks[k].qty, digits: 6, height: 44, size: 16),
                                      ),
                                    ),
                                    const SizedBox(width: 8),
                                    Expanded(
                                      child: TkKitField(
                                        label: 'Price (₦)',
                                        child: TkTextBox(controller: r.breaks[k].price, money: true, height: 44, size: 16),
                                      ),
                                    ),
                                    const SizedBox(width: 8),
                                    TkSmallButton(
                                      label: 'Remove',
                                      semantics: 'Remove quantity price ${k + 1} of ${r.item['name']}',
                                      onPressed: () => setState(() => r.breaks.removeAt(k)),
                                    ),
                                  ],
                                ),
                              ),
                            ),
                          if (r.breaks.length < maxBreaks)
                            Padding(
                              padding: const EdgeInsets.only(top: 8),
                              child: Align(
                                alignment: Alignment.centerLeft,
                                // As drawn: bold pine words, not a button.
                                child: Semantics(
                                  button: true,
                                  label: '+ Lower price for more of ${r.item['name']}',
                                  excludeSemantics: true,
                                  onTap: () => setState(() {
                                    final b = (qty: TextEditingController()..addListener(_changed), price: TextEditingController()..addListener(_changed));
                                    r.breaks.add(b);
                                  }),
                                  child: TkLink(
                                    label: '+ Lower price for more',
                                    bold: true,
                                    onTap: () => setState(() {
                                      final b = (qty: TextEditingController()..addListener(_changed), price: TextEditingController()..addListener(_changed));
                                      r.breaks.add(b);
                                    }),
                                  ),
                                ),
                              ),
                            ),
                        ],
                      ),
                    ),
                ],
              ),
            ),
        if (bad != null)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: Text('${bad.item['name']} needs a price and a whole number for “At least”.', style: tkHint(t)),
          ),
        if (badBreaks != null)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: Semantics(liveRegion: true, child: Text('${badBreaks.r.item['name']}: ${badBreaks.why}', style: tkHint(t))),
          ),
      ],
    )])],
    );
  }
}

/// PriceLists.tsx ShareModal: which linked businesses see a list.
class _Share extends StatefulWidget {
  const _Share({required this.auth, required this.list, required this.links});
  final Auth auth;
  final Map<String, dynamic> list;
  final List<Map<String, dynamic>> links;

  @override
  State<_Share> createState() => _ShareState();
}

class _ShareState extends State<_Share> {
  late final _picked = ((widget.list['links'] as List?) ?? const []).whereType<String>().toList();
  bool _busy = false;
  String? _error;

  Future<void> _save() async {
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send('PUT', '/v1/price-lists/${widget.list['id']}/links', body: {'links': _picked});
      if (!mounted) return;
      showTkToast(context, 'Shared');
      Navigator.of(context).pop(true);
    } on ApiError catch (e) {
      if (mounted) setState(() => (_error = e.message, _busy = false));
    } on Offline {
      if (mounted) setState(() => (_error = 'You’re offline. Try again when you’re back online.', _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkFormSheet(
      title: 'Share ${widget.list['name']}',
      crumb: 'Who sees it',
      action: _busy ? 'Saving…' : 'Save',
      onAction: _busy ? null : _save,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(false),
      children: [
        Text('A business sees one price list: sharing this one with a business replaces the one it had.', style: tkHint(t)),
        TkFormGroup(children: [Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (widget.links.isEmpty)
          Text('No linked businesses yet. Link with them on the Chat page.', style: tkHint(t))
        else
          for (final l in widget.links)
            TkChoiceRow(
              radio: false,
              control: TkCheckbox(checked: _picked.contains(l['id'])),
              label: Text(l['name'] as String? ?? '', style: tkText(size: 15, color: t.text)),
              onTap: () => setState(() => _picked.contains(l['id']) ? _picked.remove(l['id']) : _picked.add(l['id'] as String)),
            ),
      ],
    )]),
        if (_error != null) TkErrorBox(_error!),
      ],
    );
  }
}

/// PriceLists.tsx LinkPricesModal: one business's own prices over its
/// list's.
class _LinkPrices extends StatefulWidget {
  const _LinkPrices({required this.auth, required this.link, required this.name});
  final Auth auth;
  final String link;
  final String name;

  @override
  State<_LinkPrices> createState() => _LinkPricesState();
}

class _LinkPricesState extends State<_LinkPrices> {
  List<Map<String, dynamic>>? _items;
  final _prices = <String, TextEditingController>{};
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    widget.auth.transport
        .send('GET', '/v1/link-prices/${widget.link}')
        .then(
          (r) {
            if (!mounted) return;
            final items = _maps((r as Map)['items']);
            setState(() {
              _items = items;
              for (final it in items) {
                _prices[it['item_id'] as String] = TextEditingController(text: it['overridden'] == true ? _money(_int(it['price_kobo']) ?? 0) : '')
                  ..addListener(() => setState(() {}));
              }
            });
          },
          onError: (Object e) {
            if (mounted) setState(() => _error = e is ApiError ? e.message : 'You’re offline. Try again when you’re back online.');
          },
        );
  }

  Future<void> _save() async {
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send(
        'PUT',
        '/v1/link-prices/${widget.link}',
        body: {
          'prices': {
            for (final e in _prices.entries)
              if (e.value.text.trim().isNotEmpty) e.key: feeKobo(e.value.text),
          },
        },
      );
      if (!mounted) return;
      showTkToast(context, '${widget.name}’s prices saved');
      Navigator.of(context).pop(true);
    } on ApiError catch (e) {
      if (mounted) setState(() => (_error = e.message, _busy = false));
    } on Offline {
      if (mounted) setState(() => (_error = 'You’re offline. Try again when you’re back online.', _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final items = _items;
    final bad = _prices.values.any((p) => p.text.trim().isNotEmpty && !((feeKobo(p.text) ?? 0) > 0));
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('Leave a price empty for the list’s.', style: tkHint(t)),
        const SizedBox(height: 12),
        if (_error != null) Padding(padding: const EdgeInsets.only(bottom: 10), child: TkErrorBox(_error!)),
        if (items == null && _error == null) Text('Loading their prices…', style: tkHint(t)),
        if (items != null)
          for (final it in items)
            Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: TkKitField(
                label:
                    '${it['name']} (list: ${naira(items.where((x) => x['item_id'] == it['item_id'] && x['overridden'] != true).map((x) => _int(x['price_kobo'])).firstOrNull ?? _int(it['price_kobo']) ?? 0)})',
                child: TkTextBox(controller: _prices[it['item_id']]!, money: true, hint: 'The list’s', height: 44, size: 16),
              ),
            ),
        _saveCancel(context, busy: _busy, save: items == null || bad ? null : _save),
      ],
    );
  }
}

/// PriceLists.tsx OffersCard: the largest discount staff may agree on a
/// whole order; under it, or under an item's lowest price, an offer waits
/// for the owner.
class _Offers extends StatefulWidget {
  const _Offers({super.key, required this.auth});
  final Auth auth;

  @override
  State<_Offers> createState() => _OffersState();
}

class _OffersState extends State<_Offers> {
  Map<String, dynamic>? _view;
  final _pct = TextEditingController();

  /// What is saved, as the box shows it: Save is for a change from it.
  String _saved = '';
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _pct.addListener(() => setState(() {}));
    _load();
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/trade-floors') as Map).cast<String, dynamic>();
      if (!mounted) return;
      setState(() {
        _view = r;
        _pct.text = _saved = (_int(r['max_discount_pct']) ?? 0) > 0 ? '${r['max_discount_pct']}' : '';
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = e is ApiError ? e.message : 'You’re offline. This shows when you’re back online.');
    }
  }

  @override
  void dispose() {
    _tick.dispose();
    _pct.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final floors = ((_view?['floors'] as Map?) ?? const {}).length;
    // A row that says the limit, and opens its sheet (the review, 22
    // December 2026); what it means is said there.
    final lowest = floors == 0 ? 'no lowest prices set yet' : '$floors lowest ${floors == 1 ? 'price' : 'prices'} set';
    return TkSection(
      title: 'Offers from buyers',
      inset: 56,
      children: [
        if (_error != null) TkErrorBox(_error!),
        TkListRow(
          title: 'Largest discount staff can agree',
          sub: '${_saved.isEmpty ? 'No limit' : '$_saved%'} · $lowest',
          subLines: 2,
          icon: 'b-cash',
          onTap: _view == null ? null : () => unawaited(_edit(floors)),
        ),
      ],
    );
  }

  /// The sheet draws again with the page, so Saving… and a failed save
  /// show in it, not behind it.
  final _tick = ValueNotifier(0);

  @override
  void setState(VoidCallback fn) {
    super.setState(fn);
    _tick.value++;
  }

  Future<void> _edit(int floors) {
    _pct.text = _saved;
    _error = null;
    return showTkSheet<void>(
      context,
      (sheet) => TkAppLook(
        child: ListenableBuilder(
          listenable: Listenable.merge([_pct, _tick]),
          builder: (ctx, _) {
            final t = TkTheme.tokens(ctx);
            final v = _pct.text.trim();
            final n = v.isEmpty ? null : int.tryParse(v);
            final bad = v.isNotEmpty && (n == null || n < 1 || n > 90);
            return TkFormSheet(
              title: 'Largest discount staff can agree',
              crumb: 'Offers from buyers',
              action: _busy ? 'Saving…' : 'Save',
              onAction: _busy || bad || v == _saved
                  ? null
                  : () async {
                      setState(() => (_busy = true, _error = null));
                      try {
                        await widget.auth.transport.send('PUT', '/v1/trade-floors', body: {'set_discount': true, 'max_discount_pct': n});
                        if (mounted) showTkToast(context, n == null ? 'No discount limit' : 'Staff can agree up to $n% off');
                        if (sheet.mounted) Navigator.of(sheet).pop();
                        await _load();
                      } on Object catch (e) {
                        if (mounted) setState(() => _error = e is ApiError ? e.message : 'You’re offline. Try again when you’re back online.');
                      }
                      if (mounted) setState(() => _busy = false);
                    },
              children: [
                Text(
                  'Buyers can offer their own price; you and your staff accept, counter or decline it in the chat. Staff agree down to each product’s lowest price '
                  '(${floors == 0 ? 'none set yet' : '$floors set'}, on the product) and this discount. Under them, the offer waits for your OK.',
                  style: tkHint(t),
                ),
                const SizedBox(height: 12),
                TkKitField(
                  label: 'Largest discount (%)',
                  child: TkTextBox(controller: _pct, digits: 2, hint: 'No limit', height: 44, size: 16),
                ),
                if (bad)
                  Padding(
                    padding: const EdgeInsets.only(top: 6),
                    child: Semantics(liveRegion: true, child: Text('A whole number from 1 to 90.', style: tkHint(t))),
                  ),
                if (_error != null)
                  Padding(
                    padding: const EdgeInsets.only(top: 8),
                    child: Semantics(liveRegion: true, child: Text('Not saved: ${_error!}', style: tkText(size: 14, lineHeight: 1.35, color: t.danger))),
                  ),
              ],
            );
          },
        ),
      ),
    );
  }
}
