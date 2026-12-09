// Products (9 December 2026, as drawn): every product the business sells,
// found by search, filters and category; and the same list for the two
// things done to many products one at a time: Hide or show (a switch on
// each row) and Change a price (pick one, then its price sheet with the
// price now). docs/spec/mobile-app-look.md, "Products".

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ChatAction;
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/api_image.dart';
import '../kit/forms.dart' show TkMoneyField, TkSwitch, nairaKobo;
import '../kit/list.dart' show TkLoading, TkSearchBox;
import '../kit/kit.dart';
import '../kit/look.dart';
import '../kit/modal.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkSheet, showTkSheet;
import '../kit/mobile.dart' show TkChips, TkFormGroup, TkFormSheet, TkHeadButton, TkListRow, TkRoute, TkSection;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'chats.dart' show toneColours;
import 'composer.dart' show Pickers;
import 'groups.dart' show pickOneOf;
import 'price_lists_page.dart' show PriceListsPage;
import 'sell_sheet.dart' show showHandoverSheet, showSellSheet;
import 'taskiem.dart' show openAppPage;
import 'product_form.dart' show ProductAdd, ProductForm, listLabel;
import 'tags.dart' show quantity;
import 'tools.dart' show tileLetters;
import 'words.dart' show naira, toneOf;

/// What the page is open for.
enum ProductsDo { list, hide, price }

/// A menu row (chat_actions.go) the app has a screen of its own for,
/// opened over [context] in place of a form of questions or its web link
/// in words: Products' (Change a price and Hide or show here, Price lists,
/// Add product), Record a sale and the handover (their sheets), and any
/// `Page` the app has (Your bills, Your money…). [values], what Taskiem
/// took from the person's words ("price jollof rice 2500"): a form with
/// them (Add product, Record a sale) stays the form. True when opened.
bool openActionInApp(BuildContext context, Auth auth, ChatAction a, {Map<String, String> values = const {}, String backLabel = 'Back'}) {
  final Widget page;
  switch (a.id) {
    case 'products.price':
      page = ProductsPage(auth: auth, does: ProductsDo.price, name: values['name'], price: values['price'], backLabel: backLabel);
    case 'products.hide':
      page = ProductsPage(auth: auth, does: ProductsDo.hide, name: values['name'], showing: values['do'] == 'show', backLabel: backLabel);
    case 'products.prices':
      page = PriceListsPage(auth: auth);
    case 'products.add' when values.isEmpty:
      unawaited(addProduct(context, auth));
      return true;
    case 'sales.sell' when values.isEmpty:
      unawaited(showSellSheet(context, auth: auth));
      return true;
    case 'sales.handover':
      unawaited(showHandoverSheet(context, auth: auth));
      return true;
    default:
      return a.opens == 'page' && a.page != null && openAppPage(context, auth, a.page!, backLabel: backLabel);
  }
  unawaited(Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page)));
  return true;
}

/// Add product, in its sheet; true once added.
Future<bool> addProduct(BuildContext context, Auth auth, {Pickers pickers = const Pickers()}) async {
  var added = false;
  await showTkSheet<void>(
    context,
    (sheet) => TkSheet(
      title: 'Add product',
      body: ProductAdd(
        auth: auth,
        pickers: pickers,
        onSaved: (_) {
          added = true;
          Navigator.of(sheet).pop();
        },
      ),
    ),
  );
  return added;
}

/// One product as the page shows it.
class Product {
  Product(this.item, List<Map<String, dynamic>> all) {
    final vs = all.where((x) => x['variant_of'] == id && x['available'] == true).toList();
    sizes = vs.length;
    if (sizes > 0) {
      int? s;
      for (final v in vs) {
        final n = v['stock'];
        if (n is int) s = (s ?? 0) + n;
      }
      stock = s;
      sizeUnit = vs.map((v) => '${v['unit'] ?? ''}'.trim()).firstWhere((u) => u.isNotEmpty, orElse: () => '');
      low = vs.any((v) => v['low'] == true);
      final prices = {for (final v in vs) if (v['price_kobo'] is int) v['price_kobo'] as int, ?priceKobo};
      from = prices.length > 1 ? prices.reduce((a, b) => a < b ? a : b) : null;
    } else {
      stock = item['stock'] is int ? item['stock'] as int : null;
      low = item['low'] == true;
      from = null;
    }
  }

  final Map<String, dynamic> item;
  late final int sizes;
  late final int? stock;
  late final bool low;

  /// The unit its sizes are counted in, when it has none of its own.
  String sizeUnit = '';

  /// The lowest price of its sizes, when they differ ("from ₦6,500").
  late final int? from;
  String? photo;

  String get id => '${item['id']}';
  String get name => '${item['name'] ?? ''}';
  String get category => '${item['category'] ?? ''}'.trim();
  String get unit => '${item['unit'] ?? ''}'.trim();
  bool get shown => item['available'] == true;
  int? get priceKobo => item['price_kobo'] is int ? item['price_kobo'] as int : null;
  bool get ownPrices => ((item['own_price'] as List?) ?? const []).isNotEmpty;

  /// What is on its row's one line: its sizes, how many are left, its unit.
  String get line {
    final n = stock;
    final unit = this.unit.isEmpty ? sizeUnit : this.unit;
    return [
      if (sizes > 0) sizes == 1 ? '1 size' : '$sizes sizes',
      if (n != null) '${quantity(n, unit.isEmpty ? null : unit)}${low && n > 0 ? ' left' : ''}' else if (unit.isNotEmpty) _cap(unit),
    ].join(' · ');
  }

  String get priceWords => priceKobo == null ? 'No price yet' : '${from != null ? 'from ' : ''}${naira(from ?? priceKobo!)}';

  bool has(String words) {
    final w = words.trim().toLowerCase();
    if (w.isEmpty) return true;
    return [name, category, '${item['code'] ?? ''}', '${item['description'] ?? ''}'].any((s) => s.toLowerCase().contains(w));
  }
}

String _cap(String s) => s.isEmpty ? s : s[0].toUpperCase() + s.substring(1);

/// A product's photo (its small size, through the API), else its letters
/// on its name's tone: square with round corners, as the shop's.
class ProductPhoto extends StatelessWidget {
  const ProductPhoto({super.key, required this.transport, required this.name, this.photo, this.size = 44, this.faded = false});
  final Transport transport;
  final String name;
  final String? photo;
  final double size;

  /// A hidden product: its photo quiet.
  final bool faded;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final (bg, ink) = toneColours(t, toneOf(name));
    final letters = Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      color: bg,
      child: Text(tileLetters(name), maxLines: 1, textScaler: TextScaler.noScaling, style: tkText(size: size * 0.34, weight: 600, color: ink)),
    );
    final p = photo;
    return ExcludeSemantics(
      child: Opacity(
        opacity: faded ? 0.5 : 1,
        child: ClipRRect(
          borderRadius: BorderRadius.circular(size * 0.23),
          child: SizedBox(
            width: size,
            height: size,
            child: p == null ? letters : ApiImage(transport: transport, path: p, width: size, height: size, placeholder: letters),
          ),
        ),
      ),
    );
  }
}

/// The products: a search fixed under the head, filters, the products in
/// their categories. [does] says what a row's tap does: open it, show or
/// hide it (its switch), or change its price.
class ProductsPage extends StatefulWidget {
  const ProductsPage({super.key, required this.auth, this.does = ProductsDo.list, this.name, this.price, this.showing = false, this.backLabel = 'Back', this.pickers = const Pickers()});
  final Auth auth;
  final ProductsDo does;

  /// The product Taskiem took from the person's words: its price sheet
  /// opened (Change a price), or found (Hide or show).
  final String? name;

  /// The new price Taskiem took from their words, in its box.
  final String? price;

  /// Hide or show, to show one again ("show moi moi"): the hidden ones first.
  final bool showing;
  final String backLabel;
  final Pickers pickers;

  @override
  State<ProductsPage> createState() => _ProductsPageState();
}

class _ProductsPageState extends State<ProductsPage> {
  Transport get _t => widget.auth.transport;
  final _search = TextEditingController();
  List<Product>? _all;
  String? _error;
  late String _on = widget.does == ProductsDo.hide && widget.showing ? 'hidden' : 'all';
  String? _category;

  /// How many rows are drawn; Show more draws more.
  int _shown = 60;
  bool _asked = false;

  bool get _mayEdit => widget.auth.can('table.edit');

  @override
  void initState() {
    super.initState();
    _search.text = widget.does == ProductsDo.hide ? widget.name ?? '' : '';
    _search.addListener(() => setState(() => _shown = 60));
    unawaited(_load());
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final v = await _t.send('GET', '/v1/stock') as Map<String, dynamic>;
      final items = [for (final x in (v['items'] as List? ?? const [])) (x as Map).cast<String, dynamic>()];
      final all = [
        for (final it in items)
          if (it['variant_of'] == null && it['material'] != true) Product(it, items),
      ]..sort((a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase()));
      if (!mounted) return;
      setState(() => (_all = all, _error = null));
      unawaited(_photos(all));
      _askOnce(all);
    } on Object catch (e) {
      if (mounted) setState(() => _error = e is ApiError ? e.message : 'You’re offline. Your products show when you’re back online.');
    }
  }

  /// The photos, from the storefront's copy of the catalogue (only those
  /// who look after the storefront read it).
  Future<void> _photos(List<Product> all) async {
    if (!widget.auth.can('storefront.manage')) return;
    try {
      final c = await _t.send('GET', '/v1/storefront/catalogue') as Map<String, dynamic>;
      final by = <String, String>{};
      for (final x in (c['items'] as List? ?? const [])) {
        final m = (x as Map).cast<String, dynamic>();
        final img = (m['photo'] as Map?)?.cast<String, dynamic>();
        final u = img == null ? null : img['320'] ?? img['800'] ?? img['2000'];
        if (u is String) by['${m['id']}'] = '/v1/storefront/image?src=${Uri.encodeQueryComponent(u)}';
      }
      if (!mounted) return;
      setState(() {
        for (final p in all) {
          p.photo = by[p.id];
        }
      });
    } on Object {
      // The letters stay.
    }
  }

  /// Change a price with a product named: its sheet, once.
  void _askOnce(List<Product> all) {
    final name = widget.name?.trim().toLowerCase() ?? '';
    if (_asked || widget.does != ProductsDo.price || name.isEmpty) return;
    _asked = true;
    final same = all.where((p) => p.name.toLowerCase() == name).toList();
    final like = same.isNotEmpty ? same : all.where((p) => p.name.toLowerCase().contains(name)).toList();
    if (like.length == 1) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) unawaited(_price(like.single, typed: widget.price));
      });
    } else {
      _search.text = widget.name!.trim();
    }
  }

  List<Product> _matching(List<Product> all) => [
    for (final p in all)
      if (p.has(_search.text) &&
          (_category == null || p.category.toLowerCase() == _category!.toLowerCase()) &&
          switch (_on) {
            'hidden' => !p.shown,
            'shown' => p.shown,
            'low' => p.low,
            _ => true,
          })
        p,
  ];

  Future<void> _pickCategory(List<String> cats) async {
    const every = '\u0000all';
    final v = await pickOneOf(
      context,
      title: 'Category',
      choices: [(every, 'Every category', ''), for (final c in cats) (c, c, '')],
      value: _category ?? every,
    );
    if (v == null || !mounted) return;
    setState(() => (_category = v == every ? null : v, _on = v == every ? 'all' : 'cat', _shown = 60));
  }

  /// The products being shown or hidden: one change at a time each.
  final _saving = <String>{};

  /// [id]'s shown or hidden, on the rows drawn now (read again since, or not).
  void _mark(Product p, bool show) {
    void set() {
      p.item['available'] = show;
      for (final q in _all ?? const <Product>[]) {
        if (q.id == p.id) q.item['available'] = show;
      }
    }

    mounted ? setState(set) : set();
  }

  /// Hide or show: at once, with Undo (which works after the page is left
  /// too: the change is sent, nothing drawn).
  Future<void> _toggle(Product p, bool show, {bool undo = true}) async {
    if (!_saving.add(p.id)) return;
    final t = _t;
    _mark(p, show);
    try {
      await t.send('PATCH', '/v1/stock/items/${Uri.encodeComponent(p.id)}', body: {'available': show});
      if (!mounted || !undo) return;
      showTkToast(context, show ? '${p.name} is on your page again' : '${p.name} is hidden from your page', action: 'Undo', onAction: () => unawaited(_toggle(p, !show, undo: false)));
    } on Object catch (e) {
      _mark(p, !show);
      if (mounted) showTkToast(context, e is ApiError && e.message.isNotEmpty ? e.message : 'That did not change. Try again.', error: true);
    } finally {
      _saving.remove(p.id);
    }
  }

  Future<void> _price(Product p, {String? typed}) async {
    final kobo = await showTkSheet<int>(context, (_) => PriceSheet(auth: widget.auth, product: p, typed: typed));
    if (kobo == null || !mounted) return;
    setState(() => p.item['price_kobo'] = kobo);
    showTkToast(context, '${p.name} is now ${naira(kobo)}');
    unawaited(_load());
  }

  Future<void> _open(Product p) async {
    var saved = false;
    await showTkSheet<void>(
      context,
      (sheet) => TkSheet(
        title: p.name,
        crumb: 'Products',
        body: ProductForm(
          auth: widget.auth,
          item: p.item,
          canEdit: _mayEdit,
          pickers: widget.pickers,
          onCancel: () => Navigator.of(sheet).pop(),
          onSaved: (_) {
            saved = true;
            Navigator.of(sheet).pop();
          },
        ),
      ),
    );
    if (saved && mounted) unawaited(_load());
  }

  void _go(Widget page) => unawaited(Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page)).then((_) {
    if (mounted) unawaited(_load());
  }));

  TkListRow _row(Product p) {
    final look = TkLook.of(context);
    final photo = ProductPhoto(transport: _t, name: p.name, photo: p.photo, faded: !p.shown);
    if (widget.does == ProductsDo.hide) {
      final words = '${p.priceWords} · ${p.shown ? 'on your page' : 'hidden'}';
      return TkListRow(
        title: p.name,
        sub: words,
        leading: photo,
        chevron: false,
        semanticsLabel: '${p.name}, $words',
        onTap: _mayEdit ? () => unawaited(_toggle(p, !p.shown)) : null,
        trailing: TkSwitch(label: 'Show ${p.name} on your page', on: p.shown, onChanged: _mayEdit ? (v) => unawaited(_toggle(p, v)) : null),
      );
    }
    final under = !p.shown ? 'Hidden' : (p.stock == 0 ? 'Out' : (p.low ? 'Low' : null));
    return TkListRow(
      title: p.name,
      sub: p.line,
      leading: photo,
      chevron: false,
      amount: p.priceWords,
      amountColor: p.priceKobo == null ? TkTheme.tokens(context).muted : null,
      amountSub: under,
      amountSubColor: under == 'Low' || under == 'Out' ? look.orange : null,
      onTap: widget.does == ProductsDo.price ? (_mayEdit ? () => unawaited(_price(p)) : null) : () => unawaited(_open(p)),
    );
  }

  @override
  Widget build(BuildContext context) {
    final all = _all;
    final title = switch (widget.does) {
      ProductsDo.list => 'Products',
      ProductsDo.hide => 'Hide or show',
      ProductsDo.price => 'Change a price',
    };
    final cats = <String>{for (final p in all ?? const <Product>[]) if (p.category.isNotEmpty) p.category}.toList()..sort((a, b) => a.toLowerCase().compareTo(b.toLowerCase()));
    final hidden = (all ?? const <Product>[]).where((p) => !p.shown).length;
    final low = (all ?? const <Product>[]).where((p) => p.low).length;
    final chips = <(String, String)>[
      ('all', 'All'),
      if (widget.does == ProductsDo.hide) ('shown', 'Shown'),
      if (hidden > 0 || _on == 'hidden') ('hidden', 'Hidden $hidden'),
      if (widget.does == ProductsDo.list && (low > 0 || _on == 'low')) ('low', 'Low $low'),
      if (cats.length > 1) ('cat', _category ?? 'Category'),
    ];
    final n = all?.length ?? 0;
    final search = TkSearchBox(
      controller: _search,
      hint: switch (widget.does) {
        ProductsDo.price => n > 1 ? 'Which product? $n of them' : 'Which product?',
        _ => n > 1 ? 'Search $n products' : 'Search products',
      },
      margin: const EdgeInsets.fromLTRB(16, 4, 16, 0),
    );
    final found = all == null ? const <Product>[] : _matching(all);
    final drawn = found.take(_shown).toList();
    // In their categories, A to Z; those with none last.
    final groups = <String, List<Product>>{};
    for (final p in drawn) {
      (groups[p.category.isEmpty ? '' : p.category.toLowerCase()] ??= []).add(p);
    }
    final keys = groups.keys.toList()..sort((a, b) => a.isEmpty ? 1 : (b.isEmpty ? -1 : a.compareTo(b)));
    final counts = <String, int>{};
    for (final p in found) {
      final k = p.category.isEmpty ? '' : p.category.toLowerCase();
      counts[k] = (counts[k] ?? 0) + 1;
    }
    return TkPageScreen(
      title: title,
      backLabel: widget.backLabel,
      onRefresh: _load,
      action: widget.does == ProductsDo.list && _mayEdit
          ? TkHeadButton(
              icon: 'b-plus',
              label: 'Add product',
              onTap: () => unawaited(addProduct(context, widget.auth, pickers: widget.pickers).then((added) {
                if (added && mounted) unawaited(_load());
              })),
            )
          : null,
      menu: widget.does == ProductsDo.list
          ? [
              if (_mayEdit) ('Hide or show products', () => _go(ProductsPage(auth: widget.auth, does: ProductsDo.hide, backLabel: 'Back to Products'))),
              if (_mayEdit) ('Change a price', () => _go(ProductsPage(auth: widget.auth, does: ProductsDo.price, backLabel: 'Back to Products'))),
              if (widget.auth.can('storefront.manage')) ('Price lists', () => _go(PriceListsPage(auth: widget.auth))),
            ]
          : const [],
      under: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          search,
          if (all != null && all.isNotEmpty)
            TkChips<String>(
              label: 'Show',
              chips: chips,
              on: _on,
              onPick: (v) {
                if (v == 'cat') {
                  unawaited(_pickCategory(cats));
                } else {
                  setState(() => (_on = v, _category = null, _shown = 60));
                }
              },
              padding: const EdgeInsets.fromLTRB(16, 12, 16, 4),
            ),
        ],
      ),
      children: [
        if (widget.does != ProductsDo.list && !_mayEdit && all != null && all.isNotEmpty)
          TkCallout(
            leading: TkSquare('b-lock', color: TkLook.of(context).orange),
            title: 'You can look, not change',
            sub: 'Ask whoever runs the business to let you change products',
            color: TkLook.of(context).orange,
          ),
        if (_error case final e?)
          TkCallout(leading: TkSquare('b-alert', color: TkLook.of(context).red), title: 'Your products did not load', sub: e, color: TkLook.of(context).red, subLines: 3)
        else if (all == null)
          const TkLoading(rows: 6, label: 'Loading your products…')
        else if (all.isEmpty)
          TkSection(
            children: [
              TkListRow(
                title: 'No products yet',
                sub: _mayEdit ? 'Add the first one with +' : 'They show here once added',
                icon: 'b-bag',
                chevron: false,
              ),
            ],
          )
        else if (found.isEmpty)
          TkSection(
            children: [
              TkListRow(
                title: 'Nothing matches',
                sub: _search.text.trim().isEmpty ? 'Try another filter' : 'No product has “${_search.text.trim()}”',
                icon: 'b-search',
                chevron: false,
              ),
            ],
          )
        else ...[
          for (final k in keys)
            TkSection(
              title: k.isEmpty ? (keys.length == 1 ? null : 'Others') : groups[k]!.first.category,
              count: keys.length == 1 && k.isEmpty ? null : counts[k],
              children: [for (final p in groups[k]!) _row(p)],
            ),
          if (found.length > drawn.length)
            Padding(
              padding: const EdgeInsets.only(top: 12),
              child: Center(
                child: TkSmallButton(label: 'Show more', semantics: 'Show more products, ${found.length - drawn.length} more', onPressed: () => setState(() => _shown += 60)),
              ),
            ),
        ],
      ],
    );
  }
}

/// Change a price (as drawn): the product (its photo, category, unit,
/// whether it is on the page), its price now large, the price lists it is
/// on at their own prices, then the new price; the button says what it
/// does ("Change to ₦2,500"). Pops the new price, saved.
class PriceSheet extends StatefulWidget {
  const PriceSheet({super.key, required this.auth, required this.product, this.typed});
  final Auth auth;
  final Product product;
  final String? typed;

  @override
  State<PriceSheet> createState() => _PriceSheetState();
}

class _PriceSheetState extends State<PriceSheet> {
  late final _box = TextEditingController(text: widget.typed?.replaceAll(RegExp(r'[^0-9.,]'), '') ?? '');
  List<String> _lists = const [];
  bool _busy = false;

  Product get _p => widget.product;

  @override
  void initState() {
    super.initState();
    _box.addListener(() => setState(() {}));
    if (widget.auth.can('storefront.manage')) unawaited(_readLists());
  }

  @override
  void dispose() {
    _box.dispose();
    super.dispose();
  }

  /// The price lists it is on, each at its own price (not changed here).
  Future<void> _readLists() async {
    try {
      final r = await widget.auth.transport.send('GET', '/v1/price-lists') as Map<String, dynamic>;
      final out = <String>[];
      for (final l in (r['lists'] as List? ?? const [])) {
        final m = (l as Map).cast<String, dynamic>();
        for (final x in (m['items'] as List? ?? const [])) {
          final it = (x as Map).cast<String, dynamic>();
          if ('${it['item_id']}' == _p.id && it['price_kobo'] is int) out.add('${listLabel('${m['name']}')} at ${naira(it['price_kobo'] as int)}');
        }
      }
      if (mounted) setState(() => _lists = out);
    } on Object {
      // Said without them.
    }
  }

  Future<void> _save(int kobo) async {
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('PATCH', '/v1/stock/items/${Uri.encodeComponent(_p.id)}', body: {'price_kobo': kobo});
      if (mounted) Navigator.of(context).pop(kobo);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _busy = false);
      showTkToast(context, e is ApiError && e.message.isNotEmpty ? e.message : 'The price did not change. Try again.', error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final now = _p.priceKobo;
    final kobo = nairaKobo(_box.text);
    final ok = kobo != null && kobo > 0 && kobo != now;
    String? diff;
    if (kobo != null && kobo > 0 && now != null && now > 0) {
      final d = kobo - now;
      final pct = (d.abs() * 100 / now).round();
      diff = d == 0 ? 'The same as now' : '${naira(d.abs())} ${d > 0 ? 'more' : 'less'} than now ($pct%)';
    }
    final about = [if (_p.category.isNotEmpty) _p.category, if (_p.unit.isNotEmpty) _p.unit, _p.shown ? 'on your page' : 'hidden'].join(' · ');
    final notes = [
      for (final l in _lists) 'On $l: not changed',
      if (_p.sizes > 0 && _p.ownPrices) 'Sizes with a price of their own keep it',
    ];
    return TkFormSheet(
      title: 'Change a price',
      action: ok ? 'Change to ${naira(kobo)}' : 'Change the price',
      onAction: ok && !_busy ? () => unawaited(_save(kobo)) : null,
      children: [
        TkListRow(title: _p.name, sub: about, leading: ProductPhoto(transport: widget.auth.transport, name: _p.name, photo: _p.photo, size: 56), chevron: false),
        Padding(
          padding: const EdgeInsets.fromLTRB(4, 8, 4, 0),
          child: Semantics(
            container: true,
            label: 'Now ${now == null ? 'no price yet' : naira(now)}',
            excludeSemantics: true,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('Now', style: tkText(size: 13, color: t.muted)),
                const SizedBox(height: 2),
                Text(now == null ? 'No price yet' : naira(now), style: tkFigure(context, size: now == null ? 20 : 28)),
                for (final w in notes) ...[const SizedBox(height: 3), Text(w, style: tkText(size: 13.5, color: t.muted))],
              ],
            ),
          ),
        ),
        TkFormGroup(
          children: [
            TkMoneyField(label: 'New price', controller: _box, hint: diff),
          ],
        ),
      ],
    );
  }
}
