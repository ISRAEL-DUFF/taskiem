// The tools of a person's chat with a business (docs/spec/taskiem-for-everyone.md
// §8.3, §8.4), behind the button by the box as a linked business's are:
// **Their shop** (their items at their shop's prices, in sizes and
// colours, few left, pickup or delivery, and ordering), **Book** (their
// services and free times), **Your orders with them**, and **Pay** (an
// order's pay link, opened in the app), then **Their tools**, the
// business's tools for its customers (my_chat_their_tools.dart). Orders and
// bookings carry an Idempotency-Key, so a second press places nothing twice.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/links.dart';
import '../app/session.dart' show uuid4;
import '../kit/forms.dart' show CloseSoon;
import '../kit/list.dart';
import '../kit/mobile.dart' show TkFormGroup, TkListRow, TkPanel;
import '../kit/modal.dart';
import '../kit/open.dart' show TkInWords, TkOpenLine;
import '../kit/open_money.dart' show TkFactLines, TkGoes, TkQuiet, TkWrong, showTkOpenSheet;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'book_sheet.dart' show showBookSheet, whenLabel;
import 'chats.dart' show ChatAvatar;
import 'checkout_look.dart';
import 'groups.dart' show pickOneOf;
import 'door.dart';
import 'addresses.dart' show addressLine, maxSavedAddresses, maxSavedLine;
import 'my_chat.dart';
import 'my_chat_their_tools.dart';
import 'pay_from_wallet.dart' show WalletPays, payFromWallet;
import 'pay_transfer.dart' show pickPayWay;
import 'sales.dart' show SalesWith, openSaleOf;
import 'shop.dart' show ShopThing, bagItemOf, bagPicksOf, openShop, thingOfLine, thingsOf;
import 'words.dart';

/// The tools button: what a customer can do with the business.
Future<void> showMyChatTools(BuildContext context, MyChatData d) async {
  final tools = <CustomerTool>[];
  final pick = await showTkOpenSheet<String>(context, (_) => _ToolsSheet(d: d, tools: tools));
  if (pick == null || !context.mounted) return;
  if (pick.startsWith('tool:')) {
    final tool = tools.where((t) => 'tool:${t.command}' == pick).firstOrNull;
    if (tool != null) await showTheirToolSheet(context, d, tool, all: tools);
    return;
  }
  switch (pick) {
    case 'shop':
      await openShop(context, d);
    case 'book':
      await showBookSheet(context, auth: d.auth, link: '', business: d.name, customer: d.base, onBooked: (_) => d.refresh());
    case 'orders':
      await showMyOrdersSheet(context, d);
    case 'pay':
      await showMyOrdersSheet(context, d, due: true);
  }
}

class _ToolsSheet extends StatefulWidget {
  const _ToolsSheet({required this.d, required this.tools});
  final MyChatData d;

  /// Their tools, as read for this sheet (the caller opens the one picked).
  final List<CustomerTool> tools;

  @override
  State<_ToolsSheet> createState() => _ToolsSheetState();
}

class _ToolsSheetState extends State<_ToolsSheet> {
  @override
  void initState() {
    super.initState();
    unawaited(
      theirTools(widget.d).then((got) {
        if (!mounted) return;
        setState(() => widget.tools
          ..clear()
          ..addAll(got));
      }),
    );
  }

  @override
  Widget build(BuildContext context) {
    final name = widget.d.name;
    Widget row(String key, String icon, String title, String sub) => TkListRow(
      title: title,
      titleLines: 2,
      sub: sub,
      subLines: 2,
      icon: icon,
      trailing: const TkGoes(),
      onTap: () => Navigator.of(context).pop(key),
    );
    return TkSheet(
      title: name,
      lead: ChatAvatar(name: name, size: 56, letterSize: 19),
      sub: 'Order, book and pay here in the chat',
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 6, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          TkPanel(
            inset: 56,
            children: [
              row('shop', 'b-store', 'Their shop', 'What they sell, at their shop’s prices'),
              row('book', 'b-calendar', 'Book', 'Their services and free times'),
              row('orders', 'b-box', 'Your orders with them', 'What you ordered and booked here'),
              row('pay', 'b-card', 'Pay', 'What’s due on your orders'),
            ],
          ),
          if (widget.tools.isNotEmpty) ...[
            const SizedBox(height: 14),
            TheirToolsSection(tools: widget.tools, onPick: (t) => Navigator.of(context).pop('tool:${t.command}')),
          ],
        ],
      ),
    );
  }
}

/// A size or colour's words: "M · Red".
String variantWords(Map<String, dynamic> v) => v.values.map((x) => '$x').where((x) => x.isNotEmpty).join(' · ');

/// How their shop takes payment, said before ordering.
String payWords(String payment, String business) => switch (payment) {
  'at_order' => 'You pay when you order, here in the app.',
  'after_accept' => 'You pay once $business accepts your order. They’ll send the pay link here.',
  _ => 'You pay $business as you agree with them.',
};

// --- Check your order ---

/// A person's order from their shop's bag (shop.dart): how they get it,
/// where to, a note, and what it comes to.
class ShopSheet extends StatefulWidget {
  const ShopSheet({super.key, required this.d, required this.bag, this.onPlaced});
  final MyChatData d;

  /// The bag filled in the shop's screens (shop.dart), by item or size id;
  /// [onPlaced] hears the order went (the screens empty the bag and go back
  /// to the chat).
  final Map<String, int> bag;
  final VoidCallback? onPlaced;

  @override
  State<ShopSheet> createState() => _ShopSheetState();
}

class _ShopSheetState extends State<ShopSheet> with CloseSoon {
  MyChatShopResponse? _shop;
  String? _loadError;
  late final Map<String, int> _bag = {...widget.bag};
  String _fulfilment = '';
  String? _zone;

  /// Where a pickup is collected, when the shop has two or more pickup
  /// points (`pickup_places`); chosen before the order is placed.
  String? _pickupPlace;
  final _address = TextEditingController();
  final _landmark = TextEditingController();
  final _note = TextEditingController();

  /// The person's saved addresses (§13), offered for a delivery; the one
  /// picked (null: an address typed), and whether a typed one is saved.
  List<SavedAddress> _saved = const [];
  String? _addressId;
  bool _saveIt = false;

  /// The person chose an address (or Another address) before the saved
  /// ones came: a late answer leaves the choice alone.
  bool _chose = false;
  final _saveAs = TextEditingController();
  bool _busy = false;
  String? _error;
  String? _done;

  /// One key for one bag: pressed again after an answer that never came,
  /// it places nothing twice.
  String? _key;
  String _keyFor = '';

  MyChatData get d => widget.d;

  @override
  void initState() {
    super.initState();
    d.api.myChatShop(id: d.id).then((s) {
      if (!mounted) return;
      setState(() {
        _shop = s;
        _fulfilment = s.pickup ? 'pickup' : (s.delivery ? 'delivery' : '');
      });
    }, onError: (Object e) {
      if (mounted) setState(() => _loadError = sayFailure(e));
    });
    d.api.myAddresses().then((r) {
      if (!mounted) return;
      setState(() {
        _saved = r.addresses;
        // The default, unless the person chose already or is typing one.
        if (!_chose && _address.text.trim().isEmpty) {
          _addressId = r.addresses.where((a) => a.default_).firstOrNull?.id ?? r.addresses.firstOrNull?.id;
        }
      });
    }, onError: (Object _) {
      // None offered: the address is typed.
    });
    _address.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _address.dispose();
    _landmark.dispose();
    _saveAs.dispose();
    _note.dispose();
    super.dispose();
  }

  /// Each bag line as the shop has it: its name with its size and choices,
  /// one's price with them (shop.dart, thingOfLine).
  Map<String, ({String name, int? price})> get _lines {
    final things = thingsOf(_shop?.items ?? const []);
    return {
      for (final k in _bag.keys)
        if (thingOfLine(things, k) case final ShopThing x)
          k: (name: x.sizeWords.isEmpty ? x.item.name : '${x.item.name} (${x.sizeWords})', price: x.price),
    };
  }

  int get _subtotal {
    final th = _lines;
    return _bag.entries.fold(0, (a, e) => a + (th[e.key]?.price ?? 0) * e.value);
  }

  int get _fee => _fulfilment == 'delivery' ? (_shop?.zones.where((z) => z.name == _zone).firstOrNull?.feeKobo ?? 0) : 0;

  /// The shop's pickup points, when it has two or more.
  List<PickupPlace> get _pickupPlaces => (_shop?.pickupPlaces?.length ?? 0) > 1 ? _shop!.pickupPlaces! : const [];

  Future<void> _place() async {
    final s = _shop!;
    if (_fulfilment == 'pickup' && _pickupPlaces.isNotEmpty && _pickupPlace == null) {
      return setState(() => _error = 'Choose where you’ll pick it up.');
    }
    if (_fulfilment == 'delivery') {
      if (s.zones.isNotEmpty && _zone == null) return setState(() => _error = 'Choose where to deliver to.');
      if (_addressId == null && _address.text.trim().isEmpty) return setState(() => _error = 'Write the address to deliver to.');
      if (_canSave && _saveIt && _address.text.trim().length > maxSavedLine) {
        return setState(() => _error = 'To save it, keep the address to $maxSavedLine letters.');
      }
    }
    final delivery = _fulfilment == 'delivery';
    final saved = delivery ? _addressId : null;
    final typed = delivery && saved == null;
    setState(() => (_busy = true, _error = null));
    // Each line with the price shown: charged when it was the item's in
    // the last two hours (docs/spec/storefronts.md, "Prices at once").
    final th = _lines;
    final lines = [
      for (final e in _bag.entries)
        PlaceMyChatOrderRequestLinesItem(
          itemId: bagItemOf(e.key),
          quantity: e.value,
          options: bagPicksOf(e.key),
          seenPriceKobo: (th[e.key]?.price ?? 0) > 0 ? th[e.key]!.price : null,
        ),
    ];
    final shape = '${_bag.entries.map((e) => '${e.key}:${e.value}').join(',')}|$_fulfilment|$_zone|$_pickupPlace|$saved|${_address.text.trim()}|${_landmark.text.trim()}|${_note.text.trim()}';
    if (shape != _keyFor) {
      _key = 'order-${uuid4()}';
      _keyFor = shape;
    }
    try {
      final r = await d.api.placeMyChatOrder(
        id: d.id,
        idempotencyKey: _key!,
        body: PlaceMyChatOrderRequest(
          lines: lines,
          fulfilment: _fulfilment.isEmpty ? null : _fulfilment,
          zone: _fulfilment == 'delivery' ? _zone : null,
          pickupPlaceId: _fulfilment == 'pickup' && _pickupPlaces.isNotEmpty ? _pickupPlace : null,
          address: typed ? _address.text.trim() : null,
          landmark: typed && _landmark.text.trim().isNotEmpty ? _landmark.text.trim() : null,
          addressId: saved,
          note: _note.text.trim().isEmpty ? null : _note.text.trim(),
        ),
      );
      unawaited(d.refresh());
      // Save this address: kept on the person's side once the order went.
      var words = 'Order ${r.order.reference} sent to ${d.name}';
      // A price changed since the shop was shown: said with it.
      final notes = r.order.priceNotes ?? const <String>[];
      if (notes.isNotEmpty) words = '$words. ${notes.join('. ')}.';
      if (typed && _saveIt && _canSave) {
        try {
          final name = _saveAs.text.trim();
          await d.api.addMyAddress(
            body: SavedAddressIn(
              label: name.isEmpty ? 'Home' : name,
              line: _address.text.trim(),
              // The zone delivered to is its area, as the web's.
              area: (_zone ?? '').isEmpty ? null : _zone,
              landmark: _landmark.text.trim().isEmpty ? null : _landmark.text.trim(),
            ),
          );
        } on Object catch (e) {
          words = '$words. The address wasn’t saved: ${sayFailure(e)}';
        }
      }
      if (!mounted) return;
      setState(() => _done = words);
      widget.onPlaced?.call();
      closeSoon();
    } on Object catch (e) {
      if (mounted) setState(() => (_error = sayFailure(e), _busy = false));
    }
  }

  /// Another can be saved: fewer than the most a person keeps.
  bool get _canSave => _saved.length < maxSavedAddresses;

  @override
  Widget build(BuildContext context) {
    final s = _shop;
    return TkSheet(
      title: 'Check your order',
      crumb: d.name,
      fit: true,
      overlay: _done == null ? null : TkSavedTick(words: _done!),
      bareFooter: true,
      footer: s == null || !s.open || _bag.isEmpty
          ? null
          : TkCta(label: _busy ? 'Placing…' : 'Place order · ${naira(_subtotal + _fee)}', onTap: _busy || _noWay(s) ? null : _place),
      body: s == null
          ? ListView(
              padding: const EdgeInsets.symmetric(horizontal: 20),
              children: [if (_loadError != null) TkWrong(_loadError!) else const TkLoading(label: 'Loading their shop…')],
            )
          : _checkoutBody(s),
    );
  }

  /// The saved address chosen, if one.
  SavedAddress? get _savedChosen => _saved.where((a) => a.id == _addressId).firstOrNull;

  /// Where it is delivered: a saved address picked from those kept (and
  /// Another address), or one typed in the address sheet.
  Future<void> _changeAddress() async {
    if (_saved.isNotEmpty) {
      final v = await pickOneOf(
        context,
        title: 'Deliver to',
        value: _addressId ?? (_address.text.trim().isEmpty ? null : 'new'),
        choices: [for (final a in _saved) (a.id, a.label, addressLine(a)), ('new', 'Another address', _address.text.trim())],
        open: true,
      );
      if (v == null || !mounted) return;
      if (v != 'new') return setState(() => (_addressId = v, _chose = true, _error = null));
    }
    if (!mounted) return;
    final r = await showTkOpenSheet<TypedAddress>(
      context,
      (_) => AddressSheet(
        address: _address.text,
        landmark: _landmark.text,
        // Hidden at the most a person keeps.
        save: _canSave ? _saveIt : null,
        name: _saveAs.text,
        savedMax: maxSavedLine,
      ),
    );
    if (r == null || !mounted) return;
    setState(() {
      _address.text = r.address;
      _landmark.text = r.landmark;
      _saveIt = r.save;
      _saveAs.text = r.name;
      _addressId = null;
      _chose = true;
      _error = null;
    });
  }

  Future<void> _pickZone(MyChatShopResponse s) async {
    final v = await pickOneOf(
      context,
      title: 'Where should ${d.name} deliver?',
      value: _zone,
      choices: [for (final z in s.zones) (z.name, z.name, '')],
      status: {for (final z in s.zones) z.name: checkoutFee(z.feeKobo)},
      open: true,
    );
    if (v != null && mounted) setState(() => (_zone = v, _error = null));
  }

  /// They offer pickup or delivery, and neither is chosen. One that offers
  /// neither says in the chat how it is had: its order still goes.
  bool _noWay(MyChatShopResponse s) => _fulfilment.isEmpty && (s.pickup || s.delivery);

  Widget _checkoutBody(MyChatShopResponse s) {
    final th = _lines;
    final zone = s.zones.where((z) => z.name == _zone).firstOrNull;
    final saved = _savedChosen;
    final typed = _address.text.trim();
    final only = s.pickupPlaces?.length == 1 ? s.pickupPlaces!.single : null;
    final delivery = _fulfilment == 'delivery';
    return TkFormBody(
      children: [
        if (!s.open && (s.closed ?? '').isNotEmpty) TkQuiet(s.closed!),
        CheckoutLines([
          for (final e in _bag.entries)
            (
              words: '${e.value} × ${th[e.key]?.name ?? ''}',
              each: 'at ${naira(th[e.key]?.price ?? 0)}',
              figure: naira((th[e.key]?.price ?? 0) * e.value),
            ),
        ]),
        // How you get it: the switch when both are offered (checkout_look.dart).
        if (s.pickup && s.delivery)
          CheckoutWays(on: _fulfilment, padding: const EdgeInsets.only(top: 2), onPick: _busy ? (_) {} : (v) => setState(() => (_fulfilment = v, _error = null)))
        else if (!s.pickup && !s.delivery)
          TkQuiet('${d.name} will tell you here how you get it.'),
        // Two or more pickup points: which one, as rows with a round tick;
        // one: where it is, or that they say it in the chat.
        if (_fulfilment == 'pickup' && (_pickupPlaces.isNotEmpty || only != null))
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const CheckoutLabel('Pick up from'),
              if (_pickupPlaces.isNotEmpty)
                CheckoutPlaces(
                  places: [for (final p in _pickupPlaces) (id: p.id, name: p.name, address: p.address ?? '', hours: p.hours?.toJson())],
                  on: _pickupPlace,
                  onPick: _busy ? null : (id) => setState(() => (_pickupPlace = id, _error = null)),
                )
              else
                CheckoutPickupAt(place: (id: only!.id, name: only.name, address: only.address ?? '', hours: only.hours?.toJson()), business: d.name),
            ],
          ),
        // A saved address (§13), or one typed in the address sheet.
        if (delivery)
          if (saved == null && typed.isEmpty)
            CheckoutAddAddress(onTap: _busy ? null : _changeAddress)
          else if (saved != null)
            CheckoutAddressCard(title: saved.label, sub: addressLine(saved), onChange: _busy ? null : _changeAddress)
          else
            CheckoutAddressCard(title: typed, sub: _landmark.text.trim(), onChange: _busy ? null : _changeAddress),
        if (delivery && s.zones.isNotEmpty)
          CheckoutAreaField(business: d.name, areas: s.zones.length, name: zone?.name, feeKobo: zone?.feeKobo, onTap: _busy ? null : () => _pickZone(s)),
        TkFormGroup(children: [TkKitField(label: 'Note for them (optional)', child: TkTextBox(controller: _note, lines: 2, max: 500))]),
        TkQuiet(payWords(s.payment, d.name)),
        const TkOpenLine(dashed: true),
        TkFactLines(
          [
            // The delivery's fee over the total, once its area is chosen.
            if (delivery && zone != null) (words: 'Items', note: '', end: naira(_subtotal)),
            if (delivery && zone != null) (words: 'Delivery to ${zone.name}', note: '', end: checkoutFee(zone.feeKobo)),
          ],
          total: naira(_subtotal + _fee),
        ),
        if (_error != null) TkWrong(_error!),
      ],
    );
  }
}

// --- Your orders with them, and Pay ---

Future<void> showMyOrdersSheet(BuildContext context, MyChatData d, {bool due = false}) => showTkOpenSheet<void>(context, (_) => MyOrdersSheet(d: d, due: due));

/// Opens an order's pay link, in the app's browser tab.
Future<void> payOrder(BuildContext context, MyChatData d, String reference) async {
  try {
    final r = await d.api.payMyChatOrder(id: d.id, reference: reference);
    if (!context.mounted) return;
    await openOrSay(context, () => openInBrowser(Uri.parse(r.url)), 'The pay page didn’t open. Try again.');
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
  }
}

class MyOrdersSheet extends StatefulWidget {
  const MyOrdersSheet({super.key, required this.d, this.due = false});
  final MyChatData d;

  /// Only what is due now (Pay).
  final bool due;

  @override
  State<MyOrdersSheet> createState() => _MyOrdersSheetState();
}

class _MyOrdersSheetState extends State<MyOrdersSheet> {
  List<DoorOrder>? _orders;
  String? _error;

  @override
  void initState() {
    super.initState();
    _read();
  }

  void _read() {
    widget.d.api.myChatOrders(id: widget.d.id).then((r) {
      if (mounted) setState(() => _orders = r.orders);
    }, onError: (Object e) {
      if (mounted) setState(() => _error = e is ApiError ? e.words : sayFailure(e));
    });
  }

  /// Pay: where the person's wallet can pay it (`pay_from_wallet`), Pay
  /// from my wallet beside the pay page; else the pay page.
  Future<void> _pay(DoorOrder o) async {
    if (o.payFromWallet != true) return payOrder(context, widget.d, o.reference);
    final way = await pickPayWay(context, title: 'Pay ${naira(o.dueKobo)}', sub: 'Order ${o.reference} from ${widget.d.name}', ways: const ['wallet', 'page']);
    if (way == null || !mounted) return;
    if (way == 'page') return payOrder(context, widget.d, o.reference);
    final business = widget.d.chat?.business ?? '';
    await payFromWallet(context, widget.d.auth, WalletPays.order(business: business, reference: o.reference, what: 'Order ${o.reference} from ${widget.d.name}'), amountKobo: o.dueKobo);
    if (!mounted) return;
    _read();
    unawaited(widget.d.refresh());
  }

  /// An invoiced order: the sale holding its invoice.
  Future<void> _openInvoiced(OrderInvoice inv) async {
    final d = widget.d;
    await openSaleOf(context, SalesWith.person(d.auth, d.id, business: d.chat?.business ?? ''), inv.number, backLabel: 'Back to your orders');
    if (mounted) _read();
  }

  /// Where one is: what is still to pay, or how far it got, in its colour.
  (String, Color?) _state(BuildContext context, DoorOrder o) {
    final look = TkLook.of(context);
    Color? ink(CardTone tone) => switch (tone) {
      CardTone.lime => look.accent,
      CardTone.warn => look.orangeInk,
      CardTone.danger => look.redInk,
      _ => null,
    };
    if (o.invoice != null) return ('Invoiced as ${o.invoice!.number}', ink(doorTone(o.invoice!.status)));
    if (o.delivery != null) return (deliveryStatus(o.delivery!.status), ink(doorTone(o.delivery!.status)));
    return (yourOrderStatus(o.status), ink(doorTone(o.status)));
  }

  Widget _row(BuildContext context, DoorOrder o) {
    final t = TkTheme.tokens(context);
    final (state, ink) = _state(context, o);
    final pays = o.pay && o.invoice == null;
    final rest = pays && o.dueKobo < o.totalKobo;
    return TkListRow(
      title: o.kind == 'booking' ? (o.serviceName ?? o.summary) : o.summary,
      titleLines: 3,
      sub: [
        o.reference,
        if (o.startsAt != null) whenLabel(o.startsAt!.toIso8601String()),
        if (o.delivery != null) o.delivery!.line,
        // To pay: how far it got beside it, Pay under the amount.
        if (pays) state,
      ].join(' · '),
      subLines: 3,
      leading: const SizedBox.shrink(),
      amount: naira(o.totalKobo),
      // Invoiced: paid through its invoice, opened from here.
      amountSub: pays ? null : state,
      amountSubColor: ink ?? t.muted,
      foot: pays
          ? Padding(
              padding: const EdgeInsets.only(bottom: 9),
              child: Align(
              alignment: Alignment.centerRight,
              child: TkInWords(label: rest ? 'Pay the rest, ${naira(o.dueKobo)}' : 'Pay ${naira(o.dueKobo)}', size: 15.5, semantics: 'Pay ${naira(o.dueKobo)} for ${o.reference}', onTap: () => _pay(o)),
            ),
            )
          // Nothing to press to pay it: how it is paid.
          : o.invoice == null && (o.payHow ?? '').isNotEmpty
          ? Padding(padding: const EdgeInsets.only(bottom: 9), child: TkQuiet(o.payHow!))
          : null,
      onTap: o.invoice == null ? null : () => _openInvoiced(o.invoice!),
    );
  }

  @override
  Widget build(BuildContext context) {
    final name = widget.d.name;
    final orders = _orders?.where((o) => !widget.due || o.pay).toList();
    return TkSheet(
      title: widget.due ? 'Pay $name' : 'Your orders',
      crumb: widget.due ? null : name,
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 0, 16, 20 + MediaQuery.paddingOf(context).bottom),
        children: [
          if (orders == null)
            if (_error != null) TkWrong(_error!) else const TkLoading(label: 'Loading your orders…')
          else if (orders.isEmpty)
            widget.due
                ? TkEmpty(mark: 'b-money', ring: true, title: 'Nothing to pay', line: 'When something is due on an order with $name, you pay it here.')
                : TkEmpty(mark: 'b-bag', ring: true, title: 'No orders with $name yet', line: 'Order from their shop or book with the button by the box.')
          else ...[
            TkPanel(inset: 12, children: [for (final o in orders) _row(context, o)]),
            const SizedBox(height: 12),
            const TkQuiet('Orders you placed here, in this chat.'),
          ],
        ],
      ),
    );
  }
}
