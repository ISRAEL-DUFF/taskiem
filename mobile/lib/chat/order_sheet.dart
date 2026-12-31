// An order from a linked business (M5 part O; web/src/pages/ChatBuyer.tsx
// OrderSheet, the Buyer design): their price list or their storefront,
// picked with − and + (a product's sizes in a grid), the bag in pine at the
// foot, then the review: which of our suppliers they are, how each line is
// treated (what a business buys §6: the question, asked of what is not
// remembered), a note, Make an offer, and Place order or Ask for a quote.
// Placing drafts the order at their prices and sends it, each step once
// however often it is tried again.

import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ItemMemory, PutItemLinkRequest, SellerCheckout, SellerCheckoutPay;
import '../api/transport.dart';
import '../app/phone.dart' show showPhone;
import '../kit/filters.dart' show TkAnswers;
import '../kit/forms.dart' show TkSwitchRow;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/list.dart';
import '../kit/mobile.dart' show TkChips, TkFormGroup, TkFormSheet, TkListRow, TkPanel;
import '../kit/modal.dart';
import '../kit/open.dart' show TkInWords, TkOpen, TkOpenLine, tkOpenEdge;
import '../kit/open_money.dart' show TkCtaWords, TkFactLines, TkQuiet, TkWrong, showTkOpenSheet, tkOnLine;
import '../kit/open_settings.dart' show TkAsks;
import '../kit/sheet.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'buyer.dart';
import 'chats.dart';
import 'checkout_look.dart';
import 'deal.dart' show dealKobo, offWords;
import 'groups.dart' show pickOneOf;
import 'meet.dart' show notTaking;
import 'products_page.dart' show ProductPhoto;
import 'shop.dart' show AreaOffNote, areaOffWords;
import 'tags.dart' show unitPlural;
import 'tools.dart' show categoryTag;
import 'treat_line.dart';
import 'order_pay.dart' show PayHowPick;
import 'words.dart' show dayWords, naira, wordsNow;

/// Where the sheet starts: an item in the bag, a past order's lines, a
/// category picked in "@", or Make an offer from its tile.
class OrderStart {
  const OrderStart({this.itemId, this.last, this.category, this.offer = false, this.qty, this.review = false});
  final String? itemId;

  /// What goes in the bag at first (an alert's Reorder: the low item, or
  /// its low sizes), by their item.
  final Map<String, int>? qty;

  /// Reorder: that order's lines, as their list has them now.
  final Map<String, dynamic>? last;
  final String? category;
  final bool offer;

  /// Straight to the review, with [qty] (the shop's bag checked out): back
  /// closes the sheet, to the bag.
  final bool review;
}

/// Opens the order sheet; the future ends with what was sent, said.
Future<String?> showOrderSheet(
  BuildContext context, {
  required ChatsData chats,
  required String link,
  required String business,
  OrderStart? start,
  bool browse = false,
  void Function(String words)? onSent,
  ValueChanged<Map<String, int>>? onQty,
}) => showTkOpenSheet<String>(
  context,
  (_) => OrderSheet(chats: chats, link: link, business: business, start: start, browse: browse, onSent: onSent, onQty: onQty),
);


class OrderSheet extends StatefulWidget {
  const OrderSheet({super.key, required this.chats, required this.link, required this.business, this.start, this.browse = false, this.onSent, this.onQty});
  final ChatsData chats;
  final String link;
  final String business;
  final OrderStart? start;

  /// Someone who may not order looks around their shop: no bag, no
  /// steppers.
  final bool browse;

  /// Sent (an order, an offer, a quote asked), with its words: told even
  /// when the sheet was closed while it was sending.
  final void Function(String words)? onSent;

  /// The bag changed (opened from the shop, whose bag it is too).
  final ValueChanged<Map<String, int>>? onQty;

  @override
  State<OrderSheet> createState() => _OrderSheetState();
}

typedef _Load<T> = ({T? data, Object? error});

int _int(Object? v) => (v as num?)?.toInt() ?? 0;

class _OrderSheetState extends State<OrderSheet> {
  Transport get _t => widget.chats.auth.transport;
  String get _biz => widget.business;
  String get _enc => Uri.encodeComponent(widget.link);

  // What the sheet reads.
  _Load<Map<String, dynamic>?> _prices = (data: null, error: null);

  /// Their prices were refused as a part of Taskiem turned off: said as a
  /// note, not a failure.
  bool _off = false;
  bool _pricesRead = false;

  /// Not connected with them: the shop's prices, paid once accepted, with
  /// no offer or quote; and whether they take no orders of ours now.
  bool _connected = true, _closed = false;
  List<Map<String, dynamic>>? _links;
  List<Map<String, dynamic>>? _suppliers;
  Map<String, dynamic>? _last;
  List<Map<String, dynamic>>? _own;
  bool _stockOff = false;

  // What the person does.
  late Map<String, int> _bag = {...?widget.start?.qty};
  Map<String, int> get _qty => _bag;
  set _qty(Map<String, int> q) {
    _bag = q;
    widget.onQty?.call(q);
  }

  bool _seeded = false;
  late bool _review = widget.start?.review ?? false;
  final _search = TextEditingController();
  String? _chip;
  final _note = TextEditingController();
  late bool _offering = widget.start?.offer ?? false;
  final _offer = TextEditingController();
  String? _who;
  // How each line is treated, by their item, as the person said it; and
  // those to remember for next time.
  final Map<String, Treat> _treat = {};
  final Set<String> _remember = {};
  final Set<String> _many = {};
  late final TreatChoices _choices = TreatChoices(widget.chats.auth);

  // How it is had (business-links.md, "Pickup or delivery"): what the
  // seller offers, read once; none read, or none offered, places it as
  // before. The way chosen, the pickup place (of two or more), the area,
  // and an address typed for this order (null: the one saved).
  SellerCheckout? _checkout;
  bool _checkoutRead = false;

  // How it is paid (order_pay.dart): right after they accept, or later where
  // they give it; null, an order as they agree it.
  SellerCheckoutPay? _pay;
  bool _later = false;
  String? _way;
  String? _placeId;
  String? _zone;
  ({String address, String phone})? _typed;
  bool _saveTyped = true;
  bool _busy = false;
  bool _starting = false;
  String? _stockError;
  String? _error;
  String? _done;

  // What placing has made so far: a retry does each step once.
  String? _madeSupplier;
  bool _linked = false;
  final Map<String, Map<String, dynamic>> _madeOrders = {};
  final Map<String, String> _keys = {};
  final _rand = math.Random();
  String _keyOf(String what) => _keys[what] ??= 'chat-${DateTime.now().microsecondsSinceEpoch}-${_rand.nextInt(1 << 30)}';

  @override
  void initState() {
    super.initState();
    _chip = widget.start?.category == null ? null : categoryTag(widget.start!.category!);
    for (final c in [_search, _offer]) {
      c.addListener(() => setState(() {}));
    }
    _choices.addListener(_changed);
    _load();
    unawaited(_choices.load());
  }

  void _changed() {
    if (mounted) setState(() {});
  }

  @override
  void dispose() {
    _choices.removeListener(_changed);
    for (final c in [_search, _note, _offer]) {
      c.dispose();
    }
    super.dispose();
  }

  List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();

  Future<void> _load() async {
    unawaited(_loadPrices());
    unawaited(() async {
      try {
        final r = await _t.send('GET', '/v1/item-links/$_enc') as Map<String, dynamic>;
        _links = _maps(r['item_links']);
      } on Object {
        _links = [];
      }
      _seed();
    }());
    unawaited(() async {
      try {
        final r = await _t.send('GET', '/v1/stock/suppliers') as Map<String, dynamic>;
        if (mounted) setState(() => _suppliers = _maps(r['suppliers']));
      } on Object {
        // Placing waits for it; the error shows when placing.
      }
    }());
    unawaited(() async {
      try {
        final r = await _t.send('GET', '/v1/stock/purchases') as Map<String, dynamic>;
        final mine = _maps(r['purchases'])
            .where((p) => p['link_id'] == widget.link && p['status'] != 'cancelled' && p['seller_status'] != 'proposed')
            .toList()
          ..sort((a, b) => (b['created_at'] as String? ?? '').compareTo(a['created_at'] as String? ?? ''));
        _last = mine.firstOrNull;
      } on Object {
        _last = null;
      }
      _seed();
    }());
    unawaited(_loadStock());
    unawaited(_loadCheckout());
  }

  Future<void> _loadCheckout() async {
    SellerCheckout? c;
    try {
      c = await widget.chats.auth.api.sellerCheckout(link: widget.link);
    } on Object {
      // Not said: the order is placed as before, as they agree it.
      c = null;
    }
    if (!mounted) return;
    setState(() {
      _checkoutRead = true;
      _pay = c?.pay?.now == true ? c!.pay : null;
      if (c == null || !(c.pickup || c.delivery)) return;
      _checkout = c;
      _way = c.pickup ? 'pickup' : 'delivery';
      _zone = c.zones.length == 1 ? c.zones.single.name : _zoneOf(c.deliverTo.address);
    });
  }

  /// The seller's area the address names, if one.
  String? _zoneOf(String address) {
    final words = address.toLowerCase();
    for (final z in _checkout?.zones ?? const []) {
      if (z.name.trim().isNotEmpty && RegExp('\\b${RegExp.escape(z.name.trim().toLowerCase())}\\b').hasMatch(words)) return z.name;
    }
    return null;
  }

  /// Where it is delivered: as typed for this order, else as saved.
  String get _address => _typed?.address ?? _checkout?.deliverTo.address ?? '';
  String get _phone => _typed?.phone ?? _checkout?.deliverTo.phone ?? '';

  bool get _delivering => _checkout != null && _way == 'delivery';

  /// The area's fee, on a delivery to one.
  int get _fee => !_delivering ? 0 : (_checkout!.zones.where((z) => z.name == _zone).firstOrNull?.feeKobo ?? 0);

  /// Whether how it is had is said as far as the seller needs it.
  bool get _howReady {
    final c = _checkout;
    if (c == null) return true;
    if (_way == 'pickup') return c.pickupPlaces.length < 2 || _placeId != null;
    return _address.trim().isNotEmpty && (c.zones.isEmpty || _zone != null);
  }

  /// What the order says of how it is had: nothing when the seller offers
  /// no choice.
  Map<String, Object?> get _howFields {
    final c = _checkout;
    if (c == null || _way == null) return const {};
    return {
      'fulfilment': _way,
      if (_way == 'pickup' && c.pickupPlaces.length >= 2) 'pickup_place_id': _placeId,
      if (_way == 'delivery' && c.zones.isNotEmpty) 'zone': _zone,
      if (_way == 'delivery' && _typed != null) ...{
        'deliver_to': {'address': _typed!.address, 'phone': _typed!.phone},
        'save_deliver_to': _saveTyped,
      },
    };
  }

  Future<void> _pickZone() async {
    final c = _checkout;
    if (c == null) return;
    final v = await pickOneOf(
      context,
      title: 'Where should $_biz deliver?',
      value: _zone,
      choices: [for (final z in c.zones) (z.name, z.name, (z.from ?? '').isEmpty ? '' : 'From ${z.from}')],
      status: {for (final z in c.zones) z.name: checkoutFee(z.feeKobo)},
      open: true,
    );
    if (v != null && mounted) setState(() => _zone = v);
  }

  Future<void> _editAddress() async {
    final r = await showTkOpenSheet<({String address, String phone, bool save})>(
      context,
      (_) => DeliverToSheet(business: _biz, address: _address, phone: _phone, save: _typed == null || _saveTyped),
    );
    if (r == null || !mounted) return;
    setState(() {
      _typed = (address: r.address, phone: r.phone);
      _saveTyped = r.save;
      _zone ??= _zoneOf(r.address);
    });
  }

  Future<void> _loadPrices() async {
    try {
      final r = await _t.send('GET', '/v1/supplier-prices', query: {'link': widget.link}) as Map<String, dynamic>;
      _prices = (data: _maps(r['suppliers']).firstOrNull, error: null);
      _pricesRead = true;
      _off = false;
      _connected = r['connected'] != false;
      _closed = r['closed'] == true;
      if (!_connected) _offering = false;
    } on ApiError catch (e) {
      _prices = (data: null, error: e.message);
      _off = areaOffWords(e) != null;
    } on Offline {
      _prices = (data: null, error: 'You’re offline. Try again when you’re back online.');
    }
    _seed();
  }

  Future<void> _loadStock() async {
    try {
      final r = await _t.send('GET', '/v1/stock') as Map<String, dynamic>;
      _own = _maps(r['items']);
      _stockOff = r['keeps_stock'] == false;
    } on Object {
      _own = [];
      _stockOff = false;
    }
    if (mounted) setState(() {});
  }

  List<PriceItem> get _items => [for (final j in _maps(_prices.data?['items'])) PriceItem.fromJson(j)];

  /// The start's item in the bag, or the last order's lines, once what
  /// they need is read.
  void _seed() {
    if (!mounted) return;
    setState(() {
      final s = widget.start;
      if (_seeded || _prices.data == null || _links == null || s == null || (s.itemId == null && s.last == null)) return;
      if (s.last != null) _qty = reorderQty(_maps(s.last!['lines']), _links!, _items);
      final it = _items.where((x) => x.id == s.itemId).firstOrNull;
      if (it != null && !soldInSizes(it) && (_qty[it.id] ?? 0) == 0) _qty = {..._qty, it.id: math.max(1, it.min)};
      _seeded = true;
      // Sold in sizes: their sheet at once.
      if (it != null && soldInSizes(it) && it.available && it.sizes.isNotEmpty && !widget.browse) {
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (mounted) unawaited(_sizes(it));
        });
      }
    });
  }

  /// What the business remembers of their item, if anything.
  ItemMemory? _memory(String sellerItem) {
    final m = _links?.where((l) => l['seller_item_id'] == sellerItem).firstOrNull;
    return m == null ? null : ItemMemory.fromJson(m);
  }

  /// How a line of theirs is treated: as said here, as remembered, else as
  /// Taskiem guesses.
  Treat _treatOf(PriceItem it) {
    final m = _memory(it.id);
    return _treat[it.id] ?? (m != null ? Treat.ofMemory(m) : _choices.suggest(it.name, unit: it.unit));
  }

  /// Whether the line is sent with its treatment: not remembered, or
  /// changed for this order.
  bool _says(PriceItem it) {
    final m = _memory(it.id);
    return m == null || !_treatOf(it).same(Treat.ofMemory(m));
  }

  Map<String, dynamic>? get _theirs => _suppliers?.where((x) => x['link_id'] == widget.link).firstOrNull;
  List<Map<String, dynamic>> get _unlinkedSuppliers => (_suppliers ?? const []).where((x) => x['link_id'] == null || x['link_id'] == '').toList();
  String get _supplierFor =>
      _theirs?['id'] as String? ??
      _who ??
      _unlinkedSuppliers.where((x) => (x['name'] as String? ?? '').toLowerCase() == _biz.toLowerCase()).map((x) => x['id'] as String).firstOrNull ??
      'new';

  Future<Object?> _postOnce(String path, String key, Object body) => _t.send('POST', path, body: body, headers: {'Idempotency-Key': _keyOf(key)});

  /// Sent: the tick and its words, then the sheet closes (busy still, so
  /// nothing under the tick is pressed again). Closed meanwhile, the words
  /// are said where the sheet was opened.
  void _finish(String words) {
    widget.onSent?.call(words);
    if (!mounted) return;
    setState(() => _done = words);
    Timer(const Duration(milliseconds: 1300), () {
      // Put away meanwhile: what is under it stays open.
      if (mounted && (ModalRoute.of(context)?.isCurrent ?? true)) Navigator.of(context).pop(words);
    });
  }

  Future<void> _place(Bag bag, int? offerKobo) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      if (_theirs == null && !_linked) {
        if (_supplierFor == 'new') {
          // A new supplier made from the link alone: no number asked, their
          // orders reach them through the link.
          if (_madeSupplier == null) {
            final out = await _postOnce('/v1/stock/suppliers', 'supplier', {'name': _biz, 'link_id': widget.link}) as Map<String, dynamic>;
            _madeSupplier = (out['supplier'] as Map)['id'] as String;
          }
        } else {
          await _t.send('PUT', '/v1/stock/suppliers/${Uri.encodeComponent(_supplierFor)}/link', body: {'link_id': widget.link});
        }
        _linked = true;
      }
      final lines = <Map<String, Object?>>[];
      for (final l in bag.lines) {
        // A label typed as new is made first.
        final tr = _treat[l.item.id] = await _choices.madeOrNone(_treatOf(l.item));
        if (_remember.contains(l.item.id) && _memory(l.item.id) != null) {
          // Changed and remembered: from now on, for this order too.
          await widget.chats.auth.api.putItemLink(
            link: widget.link,
            body: PutItemLinkRequest(
              sellerItemId: l.item.id,
              treatment: tr.how,
              stockItemId: tr.how == 'stock' ? tr.stockItemId : null,
              uses: tr.how == 'stock' ? tr.uses : null,
              labelId: tr.labelId,
              trackMany: tr.how == 'track' && l.quantity > 50 ? true : null,
            ),
          );
        }
        lines.add({
          'seller_item_id': l.item.id,
          'quantity': l.quantity,
          if (_says(l.item)) ...tr.fields(),
          if (_many.contains(l.item.id)) 'track_many': true,
        });
      }
      final deal = _offering ? {'offer': true, 'total_kobo': offerKobo} : <String, Object?>{};
      final how = _howFields;
      final pay = _pay == null ? const <String, Object?>{} : {'pay': _pay!.later != null && _later ? 'later' : 'now'};
      final what = '$lines|${_note.text.trim()}|$deal|$how|$pay';
      var order = _madeOrders[what];
      if (order == null) {
        final out = await _postOnce('/v1/supplier-prices/$_enc/order', 'order-$what', {'lines': lines, 'note': _note.text.trim(), ...deal, ...how, ...pay}) as Map<String, dynamic>;
        order = _madeOrders[what] = (out['purchase'] as Map).cast<String, dynamic>();
      }
      try {
        await _t.send('POST', '/v1/stock/purchases/${Uri.encodeComponent(order['id'] as String)}/send', body: const {});
      } on ApiError catch (e) {
        // Above the business's limit: drafted, for someone else to approve.
        // Any other refusal (they take no orders now) is said as it is.
        if (e.status == 409 && e.body['code'] == 'second_approval') {
          _finish('${order['reference']} is drafted: it is above your limit, so someone else sends it');
          return;
        }
        rethrow;
      }
      _finish(_offering ? 'Offer sent to $_biz: ${naira(offerKobo!)}' : 'Order sent to $_biz: ${naira(bag.total + _fee)}');
    } on ApiError catch (e) {
      final code = treatCode(e);
      final at = _int(e.body['line']);
      final it = at < bag.lines.length ? bag.lines[at].item : null;
      if (code == 'track_ask' && it != null && mounted) {
        // Asked first: put them on, or just record them; then placed again.
        setState(() => _busy = false);
        final yes = await askTrackMany(context, e);
        if (yes == null || !mounted) return;
        setState(() {
          if (yes) {
            _many.add(it.id);
          } else {
            _treat[it.id] = _treatOf(it).copyWith(how: 'record');
          }
        });
        return _place(bag, offerKobo);
      }
      if (code == 'track_too_many' && it != null && mounted) {
        setState(() => _treat[it.id] = _treatOf(it).copyWith(how: 'record'));
        showTkToast(context, treatRefusal(e));
        if (mounted) setState(() => _busy = false);
        return;
      }
      if (mounted) setState(() => (_error = e.message, _busy = false));
    } on Offline {
      if (mounted) setState(() => (_error = 'You’re offline. Try again when you’re back online.', _busy = false));
    }
  }

  Future<void> _askQuote(Bag bag) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await _t.send('POST', '/v1/link-chats/$_enc/messages', body: {'text': quoteText(bag.lines)});
      _finish('Asked $_biz for a quote');
    } on ApiError catch (e) {
      if (mounted) setState(() => (_error = e.message, _busy = false));
    } on Offline {
      if (mounted) setState(() => (_error = 'You’re offline. Try again when you’re back online.', _busy = false));
    }
  }

  Future<void> _startStock() async {
    setState(() => (_starting = true, _stockError = null));
    try {
      await _t.send('POST', '/v1/stock/setup', body: const {});
      await _loadStock();
      if (mounted) showTkToast(context, 'Your stock is kept on Taskiem now');
    } on ApiError catch (e) {
      if (mounted) setState(() => _stockError = e.message);
    } on Offline {
      if (mounted) setState(() => _stockError = 'You’re offline. Try again when you’re back online.');
    }
    if (mounted) setState(() => _starting = false);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final list = _prices.data;
    final items = _items;
    final bag = Bag(items, _qty);
    final short = shortOf(items, _qty);
    final offerKobo = _offering ? dealKobo(_offer.text) : null;
    final offerProblem = !_offering
        ? ''
        : _offer.text.trim().isEmpty
        ? 'Say your price for the whole order.'
        : !(offerKobo != null && offerKobo > 0)
        ? 'A price in naira, like 740,000 or 740k.'
        : offerKobo >= bag.total
        ? 'An offer is under their price, ${naira(bag.total)}.'
        : '';
    final updatedAt = DateTime.tryParse(list?['updated_at'] as String? ?? '')?.toLocal();
    final now = DateTime.now();
    final updated = updatedAt != null && updatedAt.year == now.year && updatedAt.month == now.month && updatedAt.day == now.day ? 'updated today' : 'as they share them';
    final storefront = list?['name'] == storefrontPrices;
    final loaded = _suppliers != null && _own != null && _links != null && _choices.ready && _checkoutRead;
    final toStock = bag.lines.any((l) => _treatOf(l.item).how == 'stock');
    final stops = !loaded
        ? null
        : _closed
        ? '$notTaking.'
        : _stockOff && toStock
        ? 'Start keeping your stock on Taskiem to add to it.'
        : bag.lines.any((l) => !_treatOf(l.item).ready)
        ? 'Choose the stock item of each line added to stock.'
        : null;
    final canTrade = widget.chats.auth.can('chat.trade');
    final stopped = _busy || !loaded || stops != null || offerProblem.isNotEmpty || !_howReady;
    final place = TkCta(label: _busy ? 'Sending…' : (_offering ? 'Send offer' : 'Place order'), onTap: stopped ? null : () => _place(bag, offerKobo));

    return TkSheet(
      title: _review ? 'Review your order' : (widget.browse ? '$_biz\'s shop' : 'Order from $_biz'),
      crumb: _review ? _biz : null,
      lead: _review ? null : ChatAvatar(name: _biz, size: 48, letterSize: 16),
      sub: _review ? null : ('${!_connected ? 'Shop prices' : storefront ? 'Their storefront prices' : 'Your prices'} · $updated'),
      onBack: !_review ? null : (widget.start?.review ?? false) ? () => Navigator.of(context).maybePop() : () => setState(() => _review = false),
      bareFooter: !_review,
      footer: widget.browse
          ? null
          : !_review
          ? BagBar(
              count: short != null ? '${short.name}: at least ${short.min} in all' : bag.count,
              total: naira(bag.total),
              onGo: bag.lines.isEmpty || short != null ? null : () => setState(() => _review = true),
            )
          : Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (stops != null) ...[TkQuiet(stops), const SizedBox(height: 12)],
                if (canTrade && _connected && !_offering) TkCtaWords(cta: place, label: 'Ask for a quote', onTap: _busy ? null : () => _askQuote(bag)) else place,
              ],
            ),
      overlay: _done == null ? null : TkSavedTick(words: _done!),
      body: _body(t, list, items, bag, offerKobo, offerProblem, storefront),
    );
  }

  /// Pickup or delivery, from what the seller offers (the founder's
  /// drawing of 18 December 2026; its parts in checkout_look.dart): the
  /// switch when both; the pickup places to choose from (two or more);
  /// where it is delivered (the address saved, with Change) and the area
  /// with its fee.
  Widget _how(TkTokens t) {
    final c = _checkout!;
    final zone = c.zones.where((z) => z.name == _zone).firstOrNull;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (c.pickup && c.delivery) CheckoutWays(on: _way!, onPick: _busy ? (_) {} : (v) => setState(() => _way = v)),
        if (_way == 'pickup' && c.pickupPlaces.length == 1) ...[
          const CheckoutLabel('Pick up from'),
          CheckoutPickupAt(place: (id: c.pickupPlaces.single.id, name: c.pickupPlaces.single.name, address: c.pickupPlaces.single.address, hours: c.pickupPlaces.single.hours), business: widget.business),
        ],
        if (_way == 'pickup' && c.pickupPlaces.length >= 2) ...[
          const CheckoutLabel('Pick up from'),
          CheckoutPlaces(
            places: [for (final p in c.pickupPlaces) (id: p.id, name: p.name, address: p.address, hours: p.hours)],
            on: _placeId,
            onPick: _busy ? null : (id) => setState(() => _placeId = id),
          ),
        ],
        if (_way == 'delivery')
          TkPanel(
            inset: 56,
            children: [
              if (_address.trim().isEmpty)
                CheckoutAddAddress(sub: 'Kept for your next orders', onTap: _busy ? null : _editAddress)
              else
                CheckoutAddressCard(title: _address, sub: _phone.trim().isEmpty ? '' : '${showPhone(_phone)} at the door', onChange: _busy ? null : _editAddress),
            ],
          ),
        if (_way == 'delivery' && c.zones.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 12),
            child: CheckoutAreaField(business: _biz, areas: c.zones.length, name: zone?.name, feeKobo: zone?.feeKobo, onTap: _busy ? null : _pickZone),
          ),
      ],
    );
  }

  Widget _body(TkTokens t, Map<String, dynamic>? list, List<PriceItem> items, Bag bag, int? offerKobo, String offerProblem, bool storefront) {
    final stockSection = _stockOff && list != null && _review && bag.lines.any((l) => _treatOf(l.item).how == 'stock')
        ? Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkAsks(icon: 'b-box', title: 'First, keep your stock on Taskiem', words: 'What you add to stock from $_biz is counted in when it comes. Taskiem keeps your stock in your products table.'),
              tkOnLine(TkInWords(label: _starting ? 'Starting…' : 'Start keeping my stock', flush: true, onTap: _starting ? null : _startStock)),
              if (_stockError != null) TkWrong(_stockError!),
            ],
          )
        : null;
    if (list == null) {
      return ListView(
        padding: const EdgeInsets.symmetric(horizontal: 20),
        children: [
          if (_prices.error != null)
            _off ? AreaOffNote(_prices.error.toString()) : TkWrong(_prices.error.toString())
          else if (!_pricesRead)
            const TkLoading(label: 'Loading their prices…')
          else
            TkEmpty(mark: 'b-tag', ring: true, title: 'Nothing on $_biz\'s storefront yet', line: 'Ask them in the chat what they sell, or to share a price list.'),
        ],
      );
    }
    if (!_review) {
      final cats = priceChips(items, _chip);
      final shown = orderShown(items, _chip, _search.text);
      final sections = orderSections(shown);
      final last = _last;
      // One scroll for all of it, the search and tabs too: with large text
      // the head and the bag leave a list of its own no room. Each by its
      // own key: Same as last time goes as the bag fills.
      return ListView(
        padding: const EdgeInsets.only(bottom: 96),
        children: [
          TkSearchBox(key: const ValueKey('search'), controller: _search, hint: storefront ? 'Search their shop' : 'Search their price list'),
          if (cats.isNotEmpty)
            TkChips<String>(
              key: const ValueKey('chips'),
              label: 'Categories',
              chips: [('', 'All'), for (final c in cats) (c.tag, c.label)],
              on: _chip ?? '',
              onPick: (tag) => setState(() => _chip = tag.isEmpty ? null : tag),
            ),
          if (!widget.browse && last != null && bag.lines.isEmpty)
            Padding(
              key: const ValueKey('last'),
              padding: const EdgeInsets.symmetric(horizontal: 16),
              child: TkListRow(
                title: 'Same as last time',
                sub: _lastLine(last),
                subLines: 3,
                icon: 'b-clock',
                chevron: false,
                semanticsLabel: 'Same as last time: ${last['reference'] ?? ''}',
                trailing: TkInWords(label: 'Add', size: 15.5, semantics: 'Add the same as last time', onTap: () => _sameAsLast(items)),
                onTap: () => _sameAsLast(items),
              ),
            ),
          if (shown.isEmpty) const KeyedSubtree(key: ValueKey('none'), child: TkEmpty(mark: 'b-search', ring: true, title: 'Nothing matches', line: 'Try another word, or show all.')),
          for (final sec in sections)
            Padding(
              key: ValueKey('cat:${sec.label}'),
              padding: const EdgeInsets.symmetric(horizontal: 16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (sec.label.isNotEmpty) Padding(padding: const EdgeInsets.fromLTRB(4, 16, 4, 2), child: Semantics(header: true, child: Text(sec.label, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)))),
                  TkPanel(children: [for (final it in sec.items) KeyedSubtree(key: ValueKey('item:${it.id}'), child: _row(t, it))]),
                ],
              ),
            ),
        ],
      );
    }
    // The review.
    final theirs = _theirs;
    final fee = _fee;
    final offered = _offering && offerKobo != null && offerKobo > 0 && offerProblem.isEmpty;
    final total = bag.total + fee;
    return TkFormBody(
      children: [
        ?stockSection,
        if (_suppliers != null && theirs == null) ...[
          TkQuiet('$_biz becomes one of your suppliers with this order. Orders and bills from them are kept with your other suppliers.'),
          if (_unlinkedSuppliers.isNotEmpty)
            TkFormGroup(
              children: [
                TkKitField(
                  field: false,
                  label: 'Which of your suppliers is $_biz?',
                  child: TkPickBox(
                    label: 'Which of your suppliers is $_biz?',
                    shown: _supplierFor == 'new' ? 'A new supplier: $_biz' : _unlinkedSuppliers.where((x) => x['id'] == _supplierFor).map((x) => x['name'] as String? ?? '').firstOrNull ?? '',
                    onTap: () async {
                      final v = await pickOneOf(
                        context,
                        title: 'Which of your suppliers is $_biz?',
                        value: _supplierFor,
                        choices: [('new', 'A new supplier: $_biz', ''), for (final x in _unlinkedSuppliers) (x['id'] as String, x['name'] as String? ?? '', '')],
                        open: true,
                      );
                      if (v != null && mounted) setState(() => _who = v);
                    },
                  ),
                ),
              ],
            ),
        ],
        TkPanel(
          inset: 12,
          children: [
            for (final l in bag.lines)
              TkListRow(
                title: '${l.quantity} × ${l.item.name}',
                titleLines: 3,
                sub: 'at ${naira(bag.unitPrice(l.item))}',
                leading: const SizedBox.shrink(),
                amount: naira(l.quantity * bag.unitPrice(l.item)),
              ),
          ],
        ),
        if (_checkout != null) _how(t),
        // The question on each line (§6): asked of what is not remembered;
        // a remembered one in a few words, changed for this order or
        // remembered for the next.
        if (_choices.ready)
          for (final l in bag.lines)
            TreatQuestion(
              key: ValueKey('treat:${l.item.id}'),
              item: l.item.name,
              supplier: _biz,
              quantity: l.quantity,
              unit: l.item.unit,
              value: _treatOf(l.item),
              choices: _choices,
              asked: _memory(l.item.id) == null,
              remember: _remember.contains(l.item.id),
              onRemember: _memory(l.item.id) == null || !widget.chats.auth.can('storefront.manage')
                  ? null
                  : (on) => setState(() => on ? _remember.add(l.item.id) : _remember.remove(l.item.id)),
              onChanged: _busy ? null : (v) => setState(() => _treat[l.item.id] = v),
            )
        else
          const TkLoading(rows: 2, label: 'Loading your stock items and labels…'),
        if (_offering) ...[
          TkFormGroup(
            children: [
              TkKitField(
                label: 'Your price for all of it',
                hint: 'Their price is ${naira(bag.total)}. They can accept, counter or decline; it lapses in 48 hours.',
                error: _offer.text.trim().isNotEmpty && offerProblem.isNotEmpty ? offerProblem : null,
                child: TkTextBox(controller: _offer, money: true, prefix: '₦', figure: 31, hint: '740,000'),
              ),
            ],
          ),
          tkOnLine(
            TkAnswers(
              label: 'How much under their price',
              answers: [
                for (final off in const [5, 10, 15])
                  // Whole naira, as it would be typed.
                  if ((bag.total * (100 - off) ~/ 10000) case final n when n > 0) ('$off% off', () => _offer.text = naira(n * 100).substring(1)),
              ],
            ),
          ),
          if (offered) Semantics(liveRegion: true, child: TkQuiet('${offWords(offerKobo, bag.total)} their price')),
        ],
        if (_connected) tkOnLine(TkInWords(label: _offering ? 'Pay their price instead' : 'Make an offer', flush: true, onTap: _busy ? null : () => setState(() => _offering = !_offering))),
        TkFormGroup(children: [TkKitField(label: 'A note for them (optional)', child: TkTextBox(controller: _note, hint: 'Deliver before Friday'))]),
        if (_pay case final pay?)
          PayHowPick(pay: pay, later: _later, onLater: _busy ? null : (v) => setState(() => _later = v), total: offered ? offerKobo : total, seller: _biz, delivery: _checkout == null)
        else
          TkQuiet(_checkout != null ? 'Payment as you agree in the chat. The invoice arrives here.' : 'Delivery and payment as you agree in the chat. The invoice arrives here.'),
        if (!_connected && !widget.chats.conversations.any((c) => c.link == widget.link))
          TkQuiet('$_biz sees your business’s name and this order. A chat with them opens.'),
        const TkOpenLine(dashed: true),
        Semantics(
          liveRegion: true,
          container: true,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (offered)
                TkFactLines([(words: 'Their price', note: '', end: naira(total))], total: naira(offerKobo), totalLabel: 'Your offer')
              else
                TkFactLines(
                  [
                    if (fee > 0) (words: 'Items', note: '', end: naira(bag.total)),
                    // The delivery's fee on top of the items, as drawn.
                    if (fee > 0) (words: 'Delivery to $_zone', note: '', end: naira(fee)),
                  ],
                  total: naira(total),
                ),
            ],
          ),
        ),
        if (_error != null) TkWrong(_error!),
      ],
    );
  }

  /// What went last time and when: "2 Ofada rice, 1 Oloyin beans · 3
  /// November".
  String _lastLine(Map<String, dynamic> last) {
    final lines = _maps(last['lines']);
    final said = [for (final l in lines.take(3)) '${l['quantity'] ?? 1} ${l['item'] ?? ''}'.trim()];
    final at = DateTime.tryParse(last['created_at'] as String? ?? '')?.toLocal();
    return <String>[
      '${said.join(', ')}${lines.length > 3 ? ' and ${lines.length - 3} more' : ''}',
      if (at != null) dayWords(at, wordsNow()),
    ].where((x) => x.isNotEmpty).join(' · ');
  }

  void _sameAsLast(List<PriceItem> items) => setState(() => _qty = reorderQty(_maps(_last!['lines']), _links ?? const [], items));

  /// One thing they sell: its photo, its price (from how many it is less,
  /// what it is), and − n +, or Sizes on a sheet of their own.
  Widget _row(TkTokens t, PriceItem it) {
    final n = _qty[it.id] ?? 0;
    final sizes = soldInSizes(it);
    final off = !it.available || (sizes && it.sizes.isEmpty);
    final taken = sizes ? sizesTaken(it, _qty) : '';
    return TkListRow(
      title: it.name,
      titleLines: 3,
      sub: rowLine(it),
      subColor: off ? TkLook.of(context).redInk : null,
      subLines: 2,
      merge: false,
      chevron: false,
      leading: ProductPhoto(transport: _t, name: it.name, photo: it.photo ? '/v1/link-chats/$_enc/photo?item=${Uri.encodeQueryComponent(it.id)}&w=320' : null, size: 46, faded: off),
      under: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (it.available && it.breaks.isNotEmpty) Text(breakWords(it), style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
          if (widget.browse && it.description.isNotEmpty) Text(it.description, style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
          if (taken.isNotEmpty) Text(taken, style: tkText(size: 14, weight: 600, lineHeight: 1.35, color: TkLook.of(context).accent)),
        ],
      ),
      trailing: widget.browse
          ? null
          : sizes
          ? (off ? null : TkSmallButton(label: 'Sizes', roomy: true, semantics: 'Choose sizes of ${it.name}', onPressed: () => _sizes(it)))
          : off
          ? null
          : QtyStepper(
              name: it.name,
              n: n,
              on: n > 0,
              onLess: n == 0 ? null : () => setState(() => _qty = {..._qty, it.id: stepQty(n, it.min, -1)}),
              onMore: () => setState(() => _qty = {..._qty, it.id: stepQty(n, it.min, 1)}),
            ),
    );
  }

  Future<void> _sizes(PriceItem it) async {
    final got = await showTkOpenSheet<Map<String, int>>(context, (_) => SizesSheet(business: _biz, product: it, qty: _qty));
    if (got != null && mounted) setState(() => _qty = {..._qty, ...got});
  }
}

/// A product's sizes and colours to order by, on a sheet of their own: a
/// box each for how many, how many at least in all, and what they come to.
/// Pops how many of each.
class SizesSheet extends StatefulWidget {
  const SizesSheet({super.key, required this.business, required this.product, required this.qty});
  final String business;
  final PriceItem product;
  final Map<String, int> qty;

  @override
  State<SizesSheet> createState() => _SizesSheetState();
}

class _SizesSheetState extends State<SizesSheet> {
  late var _qty = {for (final z in widget.product.sizes) z.id: widget.qty[z.id] ?? 0};
  late final _had = _qty.values.any((n) => n > 0);

  @override
  Widget build(BuildContext context) {
    final it = widget.product;
    final n = _qty.values.fold<int>(0, (a, b) => a + b);
    final total = Bag([it], _qty).total;
    final unit = it.unit.isEmpty ? '' : ' ${n == 1 ? it.unit : unitPlural(it.unit)}';
    final short = n > 0 && n < it.min;
    return TkFormSheet(
      title: it.name,
      crumb: widget.business,
      sub: [rowLine(it), if (it.breaks.isNotEmpty) breakWords(it)].join(' · '),
      fit: true,
      action: n == 0 ? (_had ? 'Take it off the order' : 'Add') : '${_had ? 'Keep' : 'Add'} $n$unit · ${naira(total)}',
      onAction: short || (n == 0 && !_had) ? null : () => Navigator.of(context).pop(_qty),
      children: [tkOnLine(SizesGrid(product: it, qty: _qty, onQty: (id, n) => setState(() => _qty = {..._qty, id: n})))],
    );
  }
}

/// `.tk-order-sizes`: a product's sizes and colours to order by, a box each
/// (how many), those off sale greyed; its minimum and how many so far
/// above. The order sheet's, and the shop's item screen for a supplier's
/// product (shop.dart).
class SizesGrid extends StatelessWidget {
  const SizesGrid({super.key, required this.product, required this.qty, required this.onQty});
  final PriceItem product;
  final Map<String, int> qty;
  final void Function(String size, int n) onQty;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final taken = product.sizes.fold<int>(0, (a, z) => a + (qty[z.id] ?? 0));
    // The shop's own item page keeps its look: a soft box each.
    if (!TkOpen.on(context)) return _boxes(context, taken);
    final short = taken > 0 && taken < product.min;
    final words = [if (product.min > 1) 'At least ${product.min} in all.', if (taken > 0) '$taken so far.'].join(' ');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        LayoutBuilder(
          builder: (context, box) {
            // Four across, as drawn; fewer as the words grow.
            final least = MediaQuery.textScalerOf(context).scale(72);
            final cols = math.max(1, ((box.maxWidth + 14) / (least + 14)).floor()).clamp(1, 4);
            final w = (box.maxWidth - 14 * (cols - 1)) / cols;
            return Wrap(
              spacing: 14,
              runSpacing: 18,
              children: [
                for (final z in product.sizes)
                  SizedBox(
                    width: w,
                    child: _SizeCell(size: z, qty: qty[z.id] ?? 0, onQty: (n) => onQty(z.id, n)),
                  ),
              ],
            );
          },
        ),
        if (words.isNotEmpty) ...[
          const SizedBox(height: 16),
          Semantics(
            liveRegion: true,
            child: Text(words, style: tkText(size: 15, weight: short ? 600 : 400, lineHeight: 1.4, color: short ? TkLook.of(context).orangeInk : t.muted)),
          ),
        ],
      ],
    );
  }

  Widget _boxes(BuildContext context, int taken) {
    final t = TkTheme.tokens(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('${product.min > 1 ? 'At least ${product.min} in all. ' : ''}${taken > 0 ? '$taken so far.' : ''}', style: tkText(size: 14, color: t.muted)),
        const SizedBox(height: 6),
        LayoutBuilder(
          builder: (context, box) {
            final cols = math.max(1, ((box.maxWidth + 8) / (84 + 8)).floor());
            final w = (box.maxWidth - 8 * (cols - 1)) / cols;
            return Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                for (final z in product.sizes)
                  SizedBox(
                    width: w,
                    child: _SizeCell(size: z, qty: qty[z.id] ?? 0, onQty: (n) => onQty(z.id, n)),
                  ),
              ],
            );
          },
        ),
      ],
    );
  }}

/// `.tk-bag`: pine, the count and total, and its button in lime (Review
/// order, Next).
class BagBar extends StatelessWidget {
  const BagBar({super.key, required this.count, required this.total, this.onGo, this.go = 'Review order', this.goIcon = 'arrow-right'});
  final String count;
  final String total;
  final VoidCallback? onGo;
  final String go;
  final String goIcon;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // With large text the words and the button share no line: the button
    // goes under them, the whole width.
    final stack = MediaQuery.textScalerOf(context).scale(10) > 13;
    final words = Semantics(
      container: true,
      liveRegion: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Opacity(opacity: 0.8, child: Text(count, style: tkText(size: 13, color: t.tkOnPine))),
          Text(total, style: tkText(size: 20, weight: 700, letterSpacing: -0.2, color: t.tkOnPine)),
        ],
      ),
    );
    final button = TapArea(
      child: Semantics(
        button: true,
        enabled: onGo != null,
        label: go,
        onTap: onGo,
        excludeSemantics: true,
        child: TkPress(
          onTap: onGo,
          child: Opacity(
            opacity: onGo == null ? 0.55 : 1,
            child: Container(
              constraints: const BoxConstraints(minHeight: 52),
              padding: const EdgeInsets.symmetric(horizontal: 20),
              decoration: BoxDecoration(color: t.brandDark, borderRadius: BorderRadius.circular(999)),
              child: Row(
                mainAxisSize: stack ? MainAxisSize.max : MainAxisSize.min,
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  Flexible(child: Text(go, style: tkText(size: 15, weight: 700, color: t.brand))),
                  const SizedBox(width: 6),
                  TkIcon(goIcon, size: 18, color: t.brand),
                ],
              ),
            ),
          ),
        ),
      ),
    );
    return Container(
      padding: stack ? const EdgeInsets.all(10) : const EdgeInsets.fromLTRB(20, 10, 10, 10),
      decoration: BoxDecoration(
        color: t.brand,
        borderRadius: BorderRadius.circular(22),
        boxShadow: [BoxShadow(color: t.brand.withValues(alpha: 0.6), offset: const Offset(0, 20), blurRadius: 40, spreadRadius: -14)],
      ),
      child: stack
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [Padding(padding: const EdgeInsets.fromLTRB(10, 0, 10, 8), child: words), button],
            )
          : Row(children: [Expanded(child: words), const SizedBox(width: 12), button]),
    );
  }
}

/// `.tk-qty`: − n +, soft, pine once in the bag.
class QtyStepper extends StatelessWidget {
  const QtyStepper({super.key, required this.name, required this.n, required this.on, this.onLess, this.onMore, this.plain = false});

  /// The open look: on the page itself, no track, − and + in the accent.
  final bool plain;
  final String name;
  final int n;
  final bool on;
  final VoidCallback? onLess;
  final VoidCallback? onMore;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    // A soft track, − and + on round card buttons, the number lime-inked
    // and the track lime-tinted once something is picked
    // (docs/spec/mobile-app-look.md, "The chat").
    // The open look: a ring for each of − and +, as [TkStepper]'s.
    final open = !plain && TkOpen.on(context);
    final Color? bg = plain || open ? null : on ? look.lime.withValues(alpha: 0.22) : look.soft;
    final ink = plain || open ? t.text : on ? look.limeInk : t.text;
    Widget step(String sign, String label, VoidCallback? onTap) => TapArea(child: Semantics(
      button: true,
      enabled: onTap != null,
      label: label,
      onTap: onTap,
      excludeSemantics: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: SizedBox(
          width: 40,
          height: 40,
          child: Center(
            child: open ? Container(
              width: 40,
              height: 40,
              alignment: Alignment.center,
              decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: tkOpenEdge(context), width: 1.5)),
              child: Opacity(opacity: onTap == null ? 0.35 : 1, child: TkIcon(sign == '+' ? 'b-plus' : 'b-minus', size: 19, stroke: 1.9, color: look.accent)),
            ) : plain ? TkIcon(sign == '+' ? 'b-plus' : 'b-minus', size: 22, stroke: 2, color: onTap == null ? t.muted.withValues(alpha: 0.5) : look.accent) : Container(
              width: 32,
              height: 32,
              alignment: Alignment.center,
              decoration: BoxDecoration(color: look.card, shape: BoxShape.circle),
              child: Text(sign, style: tkText(size: 18, weight: 600, lineHeight: 1, color: t.text)),
            ),
          ),
        ),
      ),
    ));
    return Semantics(
      container: true,
      label: 'How many $name',
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 200),
        padding: EdgeInsets.symmetric(horizontal: plain || open ? 0 : 2),
        decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(999)),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            step('−', 'One fewer $name', onLess),
            ConstrainedBox(
              constraints: BoxConstraints(minWidth: open ? 36 : 28),
              child: Semantics(
                liveRegion: true,
                child: Text('$n', textAlign: TextAlign.center, style: tkText(size: plain || open ? 18 : 15, weight: plain || open ? 650 : 700, color: ink)),
              ),
            ),
            step('+', 'One more $name', onMore),
          ],
        ),
      ),
    );
  }
}

/// `.tk-grid-cell`: a size, its price when its own, how many.
class _SizeCell extends StatefulWidget {
  const _SizeCell({required this.size, required this.qty, required this.onQty});
  final PriceSize size;
  final int qty;
  final ValueChanged<int> onQty;

  @override
  State<_SizeCell> createState() => _SizeCellState();
}

class _SizeCellState extends State<_SizeCell> {
  late final _text = TextEditingController(text: widget.qty > 0 ? '${widget.qty}' : '');
  // Its own, kept across builds: a new one each build loses the keyboard
  // at every digit.
  final _focus = FocusNode();

  @override
  void didUpdateWidget(_SizeCell oldWidget) {
    super.didUpdateWidget(oldWidget);
    // The bag changed elsewhere (Same as last time): the box says so.
    if (widget.qty != (int.tryParse(_text.text) ?? 0)) _text.text = widget.qty > 0 ? '${widget.qty}' : '';
  }

  @override
  void dispose() {
    _text.dispose();
    _focus.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final z = widget.size;
    final name = z.label.isEmpty ? z.name : z.label;
    _focus.canRequestFocus = z.available;
    if (!TkOpen.on(context)) return _box(t, z, name);
    return Opacity(
      opacity: z.available ? 1 : 0.5,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(name, textAlign: TextAlign.center, style: tkText(size: 15.5, weight: 650, lineHeight: 1.3, color: t.text)),
          Text(!z.available ? 'Sold out' : ((z.price ?? 0) > 0 ? naira(z.price!) : ''), textAlign: TextAlign.center, maxLines: 1, softWrap: false, overflow: TextOverflow.visible, style: tkText(size: 13, lineHeight: 1.35, color: z.available ? t.muted : TkLook.of(context).redInk)),
          Semantics(
            label: '$name: how many',
            textField: true,
            enabled: z.available,
            child: GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTap: z.available ? _focus.requestFocus : null,
              child: ListenableBuilder(
                listenable: _focus,
                builder: (context, child) => Container(
                  constraints: const BoxConstraints(minHeight: 46),
                  decoration: tkFieldLine(context, on: _focus.hasFocus || widget.qty > 0),
                  alignment: Alignment.center,
                  child: child,
                ),
                child: Stack(
                  alignment: Alignment.center,
                  children: [
                    // Nothing yet: a quiet 0.
                    ValueListenableBuilder(
                      valueListenable: _text,
                      builder: (context, v, _) => v.text.isEmpty ? ExcludeSemantics(child: Text('0', style: tkText(size: 20, weight: 500, color: t.muted))) : const SizedBox.shrink(),
                    ),
                    EditableText(
                      controller: _text,
                      focusNode: _focus,
                      // Not on sale now: no box to type in (`disabled`).
                      readOnly: !z.available,
                      textAlign: TextAlign.center,
                      keyboardType: TextInputType.number,
                      inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(6)],
                      style: tkText(size: 20, weight: 700, color: t.text),
                      cursorColor: t.text,
                      backgroundCursorColor: t.muted,
                      showCursor: !TkField.debugHideCaret,
                      onChanged: (v) => widget.onQty(math.min(int.tryParse(v) ?? 0, 100000)),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }

  /// On the shop's item page, not in the open look: a soft box each.
  Widget _box(TkTokens t, PriceSize z, String name) {
    return Opacity(
      opacity: z.available ? 1 : 0.55,
      child: Container(
        padding: const EdgeInsets.all(8),
        decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(12)),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text.rich(
              TextSpan(
                text: name,
                children: [if ((z.price ?? 0) > 0) TextSpan(text: ' ${naira(z.price!)}', style: tkText(size: 13, weight: 500, color: t.muted))],
              ),
              style: tkText(size: 13, weight: 700, color: t.text),
            ),
            const SizedBox(height: 4),
            Semantics(
              label: '$name: how many',
              textField: true,
              enabled: z.available,
              child: Container(
                height: 36,
                decoration: BoxDecoration(color: t.panel, borderRadius: BorderRadius.circular(10)),
                alignment: Alignment.center,
                child: EditableText(
                  controller: _text,
                  focusNode: _focus,
                  // Not on sale now: no box to type in (`disabled`).
                  readOnly: !z.available,
                  textAlign: TextAlign.center,
                  keyboardType: TextInputType.number,
                  inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(6)],
                  style: tkText(size: 15, weight: 700, color: t.text),
                  cursorColor: t.text,
                  backgroundCursorColor: t.muted,
                  onChanged: (v) => widget.onQty(math.min(int.tryParse(v) ?? 0, 100000)),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }}

/// Where a business's order is delivered, typed for this order: the
/// address, the phone at the door, and whether it is kept as the
/// business's delivery address for its next orders.
class DeliverToSheet extends StatefulWidget {
  const DeliverToSheet({super.key, this.business = '', this.address = '', this.phone = '', this.save = true});
  final String business;
  final String address;
  final String phone;
  final bool save;

  @override
  State<DeliverToSheet> createState() => _DeliverToSheetState();
}

class _DeliverToSheetState extends State<DeliverToSheet> {
  late final _address = TextEditingController(text: widget.address);
  late final _phone = TextEditingController(text: widget.phone);
  late bool _save = widget.save;

  @override
  void initState() {
    super.initState();
    _address.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _address.dispose();
    _phone.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Deliver to',
    crumb: widget.business.isEmpty ? null : widget.business,
    fit: true,
    action: 'Use this address',
    onAction: _address.text.trim().isEmpty
        ? null
        : () => Navigator.of(context).pop((address: _address.text.trim(), phone: _phone.text.trim(), save: _save)),
    children: [
      TkKitField(label: 'Address', child: TkTextBox(controller: _address, lines: 2, max: 300, hint: '14 Herbert Macaulay Way, Yaba')),
      TkKitField(label: 'Phone at the door', child: TkTextBox(controller: _phone, phone: true, hint: '0803 123 4567')),
      TkSwitchRow(label: 'Save as our delivery address', hint: 'Filled in on your next order', on: _save, onChanged: (v) => setState(() => _save = v)),
    ],
  );
}
