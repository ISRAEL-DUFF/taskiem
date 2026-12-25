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
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show TkStepper, TkSwitch, nairaKobo;
import '../kit/list.dart' show TkLoading, TkSearchBox;
import '../kit/kit.dart';
import '../kit/look.dart';
import '../kit/modal.dart';
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/open_stock.dart' show TkThingHead;
import '../kit/shop_art.dart' show TkGoodsArt;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField, TkSheet;
import '../kit/mobile.dart' show TkChips, TkFormGroup, TkFormSheet, TkHeadButton, TkListRow, TkRoute, TkSection;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'chats.dart' show toneColours;
import 'book_sheet.dart' show dayLabel, lagosDay;
import 'composer.dart' show Pickers;
import 'groups.dart' show pickOneOf;
import 'order_pickers.dart' show BookingsDo, BookingsPickPage, OrdersDo, OrdersPickPage;
import 'front_items_page.dart' show FrontsPage;
import 'price_lists_page.dart' show PriceListsPage;
import 'storefront_orders_page.dart' show StorefrontOrderPage, StorefrontOrdersPage;
import 'sell_sheet.dart' show showHandoverSheet, showSellSheet;
import 'taskiem.dart' show openAppPage;
import 'product_form.dart' show ProductAdd, ProductForm, listLabel;
import 'tags.dart' show quantity;
import 'tools.dart' show tileLetters;
import 'words.dart' show naira, toneOf;
import 'owing.dart' show openSomeonePaid;

/// What the page is open for.
enum ProductsDo { list, hide, price, count }

/// A menu row (chat_actions.go) the app has a screen of its own for,
/// opened over [context] in place of a form of questions or its web link
/// in words: Products' (Change a price and Hide or show here, Price lists,
/// Add product), Other pages (a front's items), Record a sale and the
/// handover (their sheets), and any `Page` the app has (Your bills, Your
/// money…). [values], what Taskiem took from the person's words ("price
/// jollof rice 2500"): a form with them (Add product, Record a sale)
/// stays the form. True when opened.
bool openActionInApp(BuildContext context, Auth auth, ChatAction a, {Map<String, String> values = const {}, String backLabel = 'Back', bool inChat = false}) {
  final Widget page;
  switch (a.id) {
    case 'products.price':
      page = ProductsPage(auth: auth, does: ProductsDo.price, name: values['name'], price: values['price'], backLabel: backLabel);
    case 'products.hide':
      page = ProductsPage(auth: auth, does: ProductsDo.hide, name: values['name'], showing: values['do'] == 'show', backLabel: backLabel);
    case 'products.prices':
      page = PriceListsPage(auth: auth);
    // A storefront's other pages and their items (shopping plan P7).
    case 'page.fronts':
      page = FrontsPage(auth: auth, backLabel: backLabel);
    case 'orders.refund':
      page = OrdersPickPage(auth: auth, does: OrdersDo.refund, ref: values['ref'], backLabel: backLabel);
    case 'orders.move':
      page = OrdersPickPage(auth: auth, does: OrdersDo.move, ref: values['ref'], to: values['to'], backLabel: backLabel);
    case 'riders.give':
      page = OrdersPickPage(auth: auth, does: OrdersDo.give, ref: values['ref'], backLabel: backLabel);
    case 'riders.back':
      page = OrdersPickPage(auth: auth, does: OrdersDo.back, ref: values['ref'], backLabel: backLabel);
    case 'orders.one':
      final ref = values['ref']?.trim() ?? '';
      page = ref.isEmpty ? StorefrontOrdersPage(auth: auth) : StorefrontOrderPage(auth: auth, reference: ref.toUpperCase(), backLabel: backLabel);
    case 'bookings.cancel':
      page = BookingsPickPage(auth: auth, does: BookingsDo.cancel, ref: values['ref'], backLabel: backLabel);
    case 'bookings.move':
      page = BookingsPickPage(auth: auth, does: BookingsDo.move, ref: values['ref'], backLabel: backLabel);
    case 'stock.adjust':
      page = ProductsPage(auth: auth, does: ProductsDo.count, name: values['item'], price: values['by'], why: values['why'], backLabel: backLabel);
    case 'stock.one':
      page = ProductsPage(auth: auth, does: ProductsDo.count, title: 'How many of an item', name: values['item'], backLabel: backLabel);
    case 'products.add' when values.isEmpty:
      unawaited(addProduct(context, auth));
      return true;
    case 'sales.sell' when values.isEmpty:
      unawaited(showSellSheet(context, auth: auth));
      return true;
    // Someone paid: what it pays shown before it is recorded (owing.dart).
    case 'owe.paid':
      unawaited(openSomeonePaid(context, auth, inChat: inChat, name: values['who'] ?? '', amount: values['amount'] ?? ''));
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
  await showTkOpenSheet<void>(
    context,
    (sheet) => TkSheet(
      title: 'Add product',
      whole: true,
      body: ProductAdd(
        auth: auth,
        onCancel: () => Navigator.of(sheet).pop(),
        pickers: pickers,
        onAdded: () => added = true,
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

/// The storefront catalogue's photos, by the item's id: each a path through
/// the API ([ProductPhoto]). Only those who look after the storefront read
/// it.
Future<Map<String, String>> cataloguePhotos(Transport transport) async {
  final c = await transport.send('GET', '/v1/storefront/catalogue') as Map<String, dynamic>;
  final by = <String, String>{};
  for (final x in (c['items'] as List? ?? const [])) {
    final m = (x as Map).cast<String, dynamic>();
    if (cataloguePhoto(m) case final u?) by['${m['id']}'] = u;
  }
  return by;
}

/// One catalogue item's photo, small, as a path through the API; null where
/// it has none.
String? cataloguePhoto(Map<String, dynamic> item) {
  final img = (item['photo'] as Map?)?.cast<String, dynamic>();
  final u = img == null ? null : img['320'] ?? img['800'] ?? img['2000'];
  return u is String ? '/v1/storefront/image?src=${Uri.encodeQueryComponent(u)}' : null;
}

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
    if (TkOpen.on(context)) {
      final p = photo;
      return TkGoodsArt(name, letters: tileLetters(name), side: size, faded: faded, photo: p == null ? null : (none) => ApiImage(transport: transport, path: p, width: size, height: size, placeholder: none));
    }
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
class ProductsPage extends StatelessWidget {
  const ProductsPage({
    super.key,
    required this.auth,
    this.does = ProductsDo.list,
    this.name,
    this.price,
    this.why,
    this.title,
    this.showing = false,
    this.backLabel = 'Back',
    this.pickers = const Pickers(),
  });
  final Auth auth;
  final ProductsDo does;

  /// The page's own title, when not its doing's (How many of an item).
  final String? title;

  /// Correct a count: why, as Taskiem took it from the words ("spoilt").
  final String? why;

  /// The product Taskiem took from the person's words: its price sheet
  /// opened (Change a price), or found (Hide or show).
  final String? name;

  /// The new price Taskiem took from their words, in its box.
  final String? price;

  /// Hide or show, to show one again ("show moi moi"): the hidden ones first.
  final bool showing;
  final String backLabel;
  final Pickers pickers;

  // The open look: the products on the page itself.
  @override
  Widget build(BuildContext context) => TkOpen(child: _ProductsPageOpen(this));
}

class _ProductsPageOpen extends StatefulWidget {
  const _ProductsPageOpen(this.page);
  final ProductsPage page;

  @override
  State<_ProductsPageOpen> createState() => _ProductsPageState();
}

class _ProductsPageState extends State<_ProductsPageOpen> {
  ProductsPage get _page => widget.page;
  Transport get _t => _page.auth.transport;
  final _search = TextEditingController();
  List<Product>? _all;
  String? _error;
  late String _on = _page.does == ProductsDo.hide && _page.showing ? 'hidden' : 'all';
  String? _category;

  /// How many rows are drawn; Show more draws more.
  int _shown = 60;
  bool _asked = false;

  bool get _mayEdit => _page.auth.can('table.edit');

  @override
  void initState() {
    super.initState();
    _search.text = _page.does == ProductsDo.hide ? _page.name ?? '' : '';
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
          if (it['variant_of'] == null && (it['material'] != true || _page.does == ProductsDo.count)) Product(it, items),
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
    if (!_page.auth.can('storefront.manage')) return;
    try {
      final by = await cataloguePhotos(_t);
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
    final name = _page.name?.trim().toLowerCase() ?? '';
    if (_asked || (_page.does != ProductsDo.price && _page.does != ProductsDo.count) || name.isEmpty) return;
    _asked = true;
    final same = all.where((p) => p.name.toLowerCase() == name).toList();
    final like = same.isNotEmpty ? same : all.where((p) => p.name.toLowerCase().contains(name)).toList();
    if (like.length == 1) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!mounted) return;
        unawaited(_page.does == ProductsDo.count ? _pickCount(like.single, by: _page.price) : _price(like.single, typed: _page.price));
      });
    } else {
      _search.text = _page.name!.trim();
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
      open: true,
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
    final got = await showTkOpenSheet<PriceSaved>(context, (_) => PriceSheet(auth: _page.auth, product: p, typed: typed));
    if (got == null || !mounted) return;
    final kobo = got.kobo;
    setState(() => p.item['price_kobo'] = kobo);
    // Saved, but not on the shop yet: the server says so (docs/spec/
    // storefronts.md, "Prices at once").
    showTkToast(context, got.shopNote ?? '${p.name} is now ${naira(kobo)}');
    unawaited(_load());
  }

  /// Correct a count: an item with sizes is counted size by size on its
  /// own sheet; any other, its count sheet.
  Future<void> _pickCount(Product p, {String? by}) async {
    if (p.sizes > 0 || !_mayEdit) return _open(p);
    final n = await showTkOpenSheet<int>(context, (_) => CountSheet(auth: _page.auth, product: p, by: by, why: _page.why));
    if (n == null || !mounted) return;
    setState(() => p.item['stock'] = n);
    showTkToast(context, '${p.name}: ${quantity(n, p.unit.isEmpty ? null : p.unit)} now');
    unawaited(_load());
  }

  Future<void> _open(Product p) async {
    var saved = false;
    await showTkOpenSheet<void>(
      context,
      (sheet) => TkSheet(
        title: p.name,
        whole: true,
        body: ProductForm(
          auth: _page.auth,
          item: p.item,
          canEdit: _mayEdit,
          pickers: _page.pickers,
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
    final photo = ProductPhoto(transport: _t, name: p.name, photo: p.photo, size: 54, faded: !p.shown);
    if (_page.does == ProductsDo.hide) {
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
    if (_page.does == ProductsDo.count) {
      final n = p.stock;
      final photo = ProductPhoto(transport: _t, name: p.name, photo: p.photo, size: 54);
      final unit = p.unit.isEmpty ? p.sizeUnit : p.unit;
      final low = n == 0 ? 'Out' : (p.low ? 'Low' : null);
      return TkListRow(
        title: p.name,
        sub: [
          if (p.sizes > 0) p.sizes == 1 ? '1 size' : '${p.sizes} sizes',
          if (p.priceKobo != null) p.priceWords,
          if (p.item['material'] == true) 'Used, not sold',
          if (countedLine(p.item, by: false).isNotEmpty) countedLine(p.item, by: false),
        ].join(' · '),
        leading: photo,
        chevron: false,
        amount: n == null ? 'No count' : quantity(n, unit.isEmpty ? null : unit),
        amountColor: n == null ? TkTheme.tokens(context).muted : null,
        amountSub: low,
        amountSubColor: low == null ? null : look.orange,
        onTap: () => unawaited(_pickCount(p)),
      );
    }
    final under = !p.shown ? 'Hidden' : (p.stock == 0 ? 'Out' : (p.low ? 'Low' : null));
    return TkListRow(
      title: p.name,
      sub: p.line,
      leading: photo,
      chevron: false,
      amount: p.from == null ? p.priceWords : naira(p.from!),
      amountLead: p.from == null ? '' : 'from ',
      amountColor: p.priceKobo == null ? TkTheme.tokens(context).muted : null,
      amountSub: under,
      amountSubColor: under == 'Low' || under == 'Out' ? look.orange : null,
      onTap: _page.does == ProductsDo.price ? (_mayEdit ? () => unawaited(_price(p)) : null) : () => unawaited(_open(p)),
    );
  }

  @override
  Widget build(BuildContext context) {
    final all = _all;
    final title = _page.title ?? switch (_page.does) {
      ProductsDo.count => 'Correct a count',
      ProductsDo.list => 'Products',
      ProductsDo.hide => 'Hide or show',
      ProductsDo.price => 'Change a price',
    };
    final cats = <String>{for (final p in all ?? const <Product>[]) if (p.category.isNotEmpty) p.category}.toList()..sort((a, b) => a.toLowerCase().compareTo(b.toLowerCase()));
    final hidden = (all ?? const <Product>[]).where((p) => !p.shown).length;
    final low = (all ?? const <Product>[]).where((p) => p.low).length;
    final chips = <(String, String)>[
      ('all', 'All'),
      if (_page.does == ProductsDo.hide) ('shown', 'Shown'),
      if (_page.does != ProductsDo.count && (hidden > 0 || _on == 'hidden')) ('hidden', 'Hidden $hidden'),
      if ((_page.does == ProductsDo.list || _page.does == ProductsDo.count) && (low > 0 || _on == 'low')) ('low', 'Low $low'),
      if (cats.length > 1) ('cat', _category ?? 'Category'),
    ];
    final n = all?.length ?? 0;
    final search = TkSearchBox(
      controller: _search,
      hint: switch (_page.does) {
        ProductsDo.price => n > 1 ? 'Which product? $n of them' : 'Which product?',
        ProductsDo.count => n > 1 ? 'Which item? $n of them' : 'Which item?',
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
      backLabel: _page.backLabel,
      onRefresh: _load,
      action: _page.does == ProductsDo.list && _mayEdit
          ? TkHeadButton(
              icon: 'b-plus',
              label: 'Add product',
              onTap: () => unawaited(addProduct(context, _page.auth, pickers: _page.pickers).then((added) {
                if (added && mounted) unawaited(_load());
              })),
            )
          : null,
      menu: _page.does == ProductsDo.list
          ? [
              if (_mayEdit) ('Hide or show products', () => _go(ProductsPage(auth: _page.auth, does: ProductsDo.hide, backLabel: 'Back to Products'))),
              if (_mayEdit) ('Change a price', () => _go(ProductsPage(auth: _page.auth, does: ProductsDo.price, backLabel: 'Back to Products'))),
              if (_page.auth.can('storefront.manage')) ('Price lists', () => _go(PriceListsPage(auth: _page.auth))),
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
              opens: const {'cat'},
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
        if ((_page.does == ProductsDo.hide || _page.does == ProductsDo.price || (_page.does == ProductsDo.count && _page.title == null)) && !_mayEdit && all != null && all.isNotEmpty)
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
              inset: 82,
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
/// A price the [PriceSheet] saved, and the server's word when the shop
/// does not show it yet ("Saved, but your shop still shows the old price.
/// It will update within 15 minutes.").
class PriceSaved {
  const PriceSaved(this.kobo, {this.shopNote});
  final int kobo;
  final String? shopNote;
}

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
      final r = await widget.auth.transport.send('PATCH', '/v1/stock/items/${Uri.encodeComponent(_p.id)}', body: {'price_kobo': kobo});
      final note = r is Map && r['shop_note'] is String && (r['shop_note'] as String).isNotEmpty ? r['shop_note'] as String : null;
      if (mounted) Navigator.of(context).pop(PriceSaved(kobo, shopNote: note));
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
      fit: true,
      action: ok ? 'Change to ${naira(kobo)}' : 'Change the price',
      onAction: ok && !_busy ? () => unawaited(_save(kobo)) : null,
      children: [
        TkThingHead(
          art: ProductPhoto(transport: widget.auth.transport, name: _p.name, photo: _p.photo, size: 64),
          title: _p.name,
          lines: [about],
          label: 'Now',
          figure: now == null ? 'No price yet' : naira(now),
          semanticsLabel: '${_p.name}, $about. Now ${now == null ? 'no price yet' : naira(now)}',
        ),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'New price',
              under: diff == null ? null : Text(diff, style: tkText(size: 14, weight: 600, color: TkLook.of(context).accent)),
              child: TkTextBox(controller: _box, money: true, prefix: '₦', figure: 31, hint: '0'),
            ),
            if (notes.isNotEmpty)
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [for (final w in notes) Text(w, style: tkText(size: 15, lineHeight: 1.42, color: t.muted))],
              ),
          ],
        ),
      ],
    );
  }
}

/// Correct a count (as drawn): the item, how many it says now, how many
/// there are (−/+ or typed), why, and "Change to 44 cartons". "Counted
/// wrong", or an item never counted, sets the count; the other reasons
/// move it by the difference with the reason as its note (POST
/// /v1/stock/movements, as Stock's own form).
class CountSheet extends StatefulWidget {
  const CountSheet({super.key, required this.auth, required this.product, this.by, this.why});
  final Auth auth;
  final Product product;

  /// What Taskiem took from the words: by how many ("-2"), and why.
  final String? by;
  final String? why;

  @override
  State<CountSheet> createState() => _CountSheetState();
}

/// The clock "Counted Mon" is read against; tests set it.
DateTime Function() countClock = DateTime.now;

/// When an item was last counted by hand (GET /v1/stock counted_at):
/// "today", "yesterday", the weekday in the past week, else "24 Oct";
/// "" when never.
String countedDay(Object? at) {
  final iso = at is String ? at : '';
  if (iso.isEmpty || DateTime.tryParse(iso) == null) return '';
  final day = lagosDay(iso);
  final days = DateTime.parse(lagosDay(countClock().toUtc().toIso8601String())).difference(DateTime.parse(day)).inDays;
  if (days <= 0) return 'today';
  if (days == 1) return 'yesterday';
  final label = dayLabel(day);
  return days < 7 ? label.split(' ').first : label.split(' ').skip(1).join(' ');
}

/// "Counted Mon by Ada": when and by whom (their first name) it was last
/// counted; "" when never.
String countedLine(Map<String, dynamic> item, {bool by = true}) {
  final when = countedDay(item['counted_at']);
  if (when.isEmpty) return '';
  final who = '${item['counted_by'] ?? ''}'.trim().split(RegExp(r'\s+')).first;
  return 'Counted $when${by && who.isNotEmpty ? ' by $who' : ''}';
}

/// Why a count changes: the chat action's words (chat_actions.go stock.adjust).
const countWhys = [('counted wrong', 'Counted wrong'), ('spoilt', 'Spoilt'), ('missing', 'Missing'), ('used', 'Used')];

class _CountSheetState extends State<CountSheet> {
  Product get _p => widget.product;
  late final int? _now = _p.stock;
  late int _n = ((_now ?? 0) + (int.tryParse((widget.by ?? '').replaceAll(RegExp(r'[^0-9-]'), '')) ?? 0)).clamp(0, 1000000);
  late String _why = countWhys.map((w) => w.$1).firstWhere((w) => w == widget.why?.trim().toLowerCase(), orElse: () => '');
  final _key = 'count-${DateTime.now().microsecondsSinceEpoch}';
  bool _busy = false;

  String _qty(int n) => quantity(n, _p.unit.isEmpty ? null : _p.unit);

  Future<void> _save() async {
    setState(() => _busy = true);
    final set = _now == null || _why == 'counted wrong';
    try {
      await widget.auth.transport.send(
        'POST',
        '/v1/stock/movements',
        body: {
          'item_id': _p.id,
          'reason': set ? 'count' : 'adjustment',
          'note': _why,
          if (set) 'count': _n else 'change': _n - _now,
        },
        headers: {'Idempotency-Key': _key},
      );
      if (mounted) Navigator.of(context).pop(_n);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _busy = false);
      showTkToast(context, e is ApiError && e.message.isNotEmpty ? e.message : 'The count did not change. Try again.', error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final now = _now;
    final d = now == null ? null : _n - now;
    final ok = (now == null || d != 0) && (_why.isNotEmpty || now == null);
    final unit = _p.unit.isEmpty ? 'How many you have' : '${_cap(quantity(2, _p.unit).substring(2))} you have';
    final about = [if (_p.category.isNotEmpty) _p.category, if (_p.priceKobo != null) '${naira(_p.priceKobo!)}${_p.unit.isEmpty ? '' : ' a ${_p.unit}'}'].join(' · ');
    final counted = countedLine(_p.item);
    return TkFormSheet(
      title: 'Correct a count',
      fit: true,
      action: ok ? 'Change to ${_qty(_n)}' : 'Change the count',
      onAction: ok && !_busy ? () => unawaited(_save()) : null,
      children: [
        TkThingHead(
          art: ProductPhoto(transport: widget.auth.transport, name: _p.name, photo: _p.photo, size: 64),
          title: _p.name,
          lines: [if (about.isNotEmpty) about, if (counted.isNotEmpty) counted],
          label: 'Now',
          figure: now == null ? 'No count' : '$now',
          semanticsLabel: [_p.name, if (about.isNotEmpty) about, 'Now ${now == null ? 'not counted yet' : _qty(now)}', if (counted.isNotEmpty) counted].join(', '),
        ),
        const SizedBox(height: 2),
        Text(unit, textAlign: TextAlign.center, style: tkText(size: 15, color: t.muted)),
        TkStepper(
          label: unit,
          big: true,
          value: _n,
          onChanged: (v) => setState(() => _n = v),
          under: d == null
              ? null
              : Text(
                  d == 0 ? 'The same as now' : '${d.abs()} ${d > 0 ? 'more' : 'fewer'} than now',
                  textAlign: TextAlign.center,
                  style: tkText(size: 15, weight: d < 0 ? 600 : 400, color: d < 0 ? TkLook.of(context).orangeInk : t.muted),
                ),
        ),
        if (now != null)
          TkFormGroup(
            children: [
              TkKitField(
                label: 'Why',
                field: false,
                child: TkChoiceChips<String>(label: 'Why', chips: countWhys, on: _why, onPick: (v) => setState(() => _why = v)),
              ),
            ],
          ),
      ],
    );
  }
}
