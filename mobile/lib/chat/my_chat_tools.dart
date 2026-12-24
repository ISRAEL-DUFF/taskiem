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
import '../kit/kit.dart';
import '../kit/list.dart';
import '../kit/look.dart' show tkTabular;
import '../kit/mobile.dart' show TkListRow, TkPanel, TkSection;
import '../kit/modal.dart';
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'cards.dart' show CardPill;
import 'book_sheet.dart' show showBookSheet, whenLabel;
import 'chats.dart' show ChatAvatar;
import 'checkout_look.dart';
import 'groups.dart' show pickOneOf;
import 'door.dart';
import 'addresses.dart' show addressLine, maxSavedAddresses, maxSavedLine;
import 'my_chat.dart';
import 'my_chat_their_tools.dart';
import 'order_sheet.dart' show BagBar, QtyStepper;
import 'people_cards.dart' show shareWithPeople;
import 'pay_from_wallet.dart' show WalletPays, payFromWallet;
import 'pay_transfer.dart' show pickPayWay;
import 'sales.dart' show SalesWith, openSaleOf;
import 'shop.dart' show ShopThing, bagItemOf, bagPicksOf, openShop, thingOfLine, thingsOf;
import 'words.dart';

/// The tools button: what a customer can do with the business.
Future<void> showMyChatTools(BuildContext context, MyChatData d) async {
  final tools = <CustomerTool>[];
  final pick = await showTkSheet<String>(context, (_) => _ToolsSheet(d: d, tools: tools));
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
    final look = TkLook.of(context);
    Widget row(String key, String icon, Color colour, String title, String sub) => TkListRow(
      title: title,
      sub: sub,
      icon: icon,
      square: colour,
      onTap: () => Navigator.of(context).pop(key),
    );
    // As the chat's tools are drawn: each on its accent's square, the rows
    // on one card on the sheet's ground.
    return TkAppLook(
      child: TkSheet(
        title: 'With $name',
        lead: ChatAvatar(name: name, size: 38, letterSize: 13),
        crumb: 'Order, book and pay here in the chat',
        body: ListView(
          padding: const EdgeInsets.fromLTRB(14, 0, 14, 16),
          children: [
            TkSection(
              inset: 56,
              children: [
                row('shop', 'b-store', look.lime, 'Their shop', 'What they sell, at their shop’s prices'),
                row('book', 'b-calendar', look.violet, 'Book', 'Their services and free times'),
                row('orders', 'b-box', look.teal, 'Your orders with them', 'What you ordered and booked here'),
                row('pay', 'b-card', look.orange, 'Pay', 'What’s due on your orders'),
              ],
            ),
            if (widget.tools.isNotEmpty) ...[
              const SizedBox(height: 12),
              TheirToolsSection(tools: widget.tools, onPick: (t) => Navigator.of(context).pop('tool:${t.command}')),
            ],
          ],
        ),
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

// --- Their shop ---

Future<void> showShopSheet(BuildContext context, MyChatData d) => showTkSheet<void>(context, (_) => ShopSheet(d: d));

/// One thing that can go in the bag: an item, or one of its sizes.
typedef _Thing = ({String id, String name, int? price, int? left, bool available});

class ShopSheet extends StatefulWidget {
  const ShopSheet({super.key, required this.d, this.bag, this.onPlaced});
  final MyChatData d;

  /// The bag filled in the shop's screens (shop.dart), by item or size id:
  /// the sheet opens at the checkout with it, and [onPlaced] hears the
  /// order went (the screens empty the bag and go back to the chat).
  final Map<String, int>? bag;
  final VoidCallback? onPlaced;

  @override
  State<ShopSheet> createState() => _ShopSheetState();
}

class _ShopSheetState extends State<ShopSheet> with CloseSoon {
  MyChatShopResponse? _shop;
  String? _loadError;
  late final Map<String, int> _bag = {...?widget.bag};
  late bool _checkout = widget.bag != null;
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

  Map<String, _Thing> get _things {
    final out = <String, _Thing>{};
    for (final i in _shop?.items ?? const <ShopItem>[]) {
      final sizes = i.sizes ?? const [];
      if (sizes.isEmpty) {
        out[i.id] = (id: i.id, name: i.name, price: i.priceKobo, left: i.fewLeft, available: i.available);
      } else {
        for (final s in sizes) {
          out[s.id] = (id: s.id, name: '${i.name} (${variantWords(s.variant)})', price: s.priceKobo ?? i.priceKobo, left: s.fewLeft, available: s.available && i.available);
        }
      }
    }
    return out;
  }

  int get _count => _bag.values.fold(0, (a, b) => a + b);

  /// Each bag line as the shop has it: its name with its size and choices,
  /// one's price with them (shop.dart, thingOfLine).
  Map<String, _Thing> get _lines {
    final things = thingsOf(_shop?.items ?? const []);
    return {
      for (final k in _bag.keys)
        if (thingOfLine(things, k) case final ShopThing x)
          k: (id: k, name: x.sizeWords.isEmpty ? x.item.name : '${x.item.name} (${x.sizeWords})', price: x.price, left: x.left, available: x.available),
    };
  }

  int get _subtotal {
    final th = _lines;
    return _bag.entries.fold(0, (a, e) => a + (th[e.key]?.price ?? 0) * e.value);
  }

  int get _fee => _fulfilment == 'delivery' ? (_shop?.zones.where((z) => z.name == _zone).firstOrNull?.feeKobo ?? 0) : 0;

  void _set(String id, int n) => setState(() => n <= 0 ? _bag.remove(id) : _bag[id] = n);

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
    final t = TkTheme.tokens(context);
    final s = _shop;
    final total = naira(_subtotal + _fee);
    final count = _count == 1 ? '1 item' : '$_count items';
    return TkAppLook(child: TkSheet(
      title: _checkout ? 'Check your order' : 'Their shop',
      crumb: _checkout && widget.bag == null ? 'Their shop' : null,
      onBack: _checkout && widget.bag == null ? () => setState(() => _checkout = false) : null,
      lead: _checkout ? null : ChatAvatar(name: d.name, size: 48, letterSize: 16),
      sub: _checkout ? null : '${d.name}’s shop, at their prices',
      overlay: _done == null ? null : TkSavedTick(words: _done!),
      bareFooter: !_checkout && _count > 0,
      footer: s == null || !s.open || _count == 0
          ? null
          : _checkout
          ? CheckoutFoot(
              itemsKobo: _subtotal,
              // The delivery's fee over the total, once its area is chosen.
              area: _fulfilment == 'delivery' && _zone != null ? _zone : null,
              feeKobo: _fee,
              button: TkCta(label: _busy ? 'Placing…' : 'Place order · $total', onTap: _busy || _fulfilment.isEmpty ? null : _place),
            )
          : BagBar(count: count, total: total, onGo: () => setState(() => _checkout = true)),
      body: s == null
          ? ListView(children: [if (_loadError != null) Padding(padding: const EdgeInsets.symmetric(horizontal: 20), child: TkErrorBox(_loadError!)) else const TkLoading(label: 'Loading their shop…')])
          : _checkout
          ? _checkoutBody(t, s)
          : _list(t, s),
    ));
  }

  Widget _list(TkTokens t, MyChatShopResponse s) {
    if (s.items.isEmpty) return ListView(children: [TkEmpty(icon: 'b-box', title: '${d.name} has nothing in their shop yet', line: 'Ask them in the chat.')]);
    Widget stepper(_Thing x) {
      final n = _bag[x.id] ?? 0;
      if (!x.available) return const CardPill('Sold out', CardTone.danger);
      if (!s.open) return const SizedBox.shrink();
      return QtyStepper(
        name: x.name,
        n: n,
        on: n > 0,
        onLess: n > 0 ? () => _set(x.id, n - 1) : null,
        onMore: x.left == null || n < x.left! ? () => _set(x.id, n + 1) : null,
      );
    }

    String? left(int? n) => n == null ? null : 'Only $n left';
    final things = _things;
    final look = TkLook.of(context);
    Widget item(ShopItem i) {
      final sizes = i.sizes ?? const <ShopItemSizesItem>[];
      final choices = (i.options ?? const []).isNotEmpty;
      return Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 12, 12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(i.name, style: tkText(size: 15.5, weight: 600, lineHeight: 1.3, color: t.text)),
                      Text(
                        [if (i.priceKobo != null) naira(i.priceKobo!), if (sizes.isEmpty) ?left(i.fewLeft)].join(' · '),
                        style: tkText(size: 13, color: sizes.isEmpty && i.fewLeft != null ? look.orangeInk : t.muted).copyWith(fontFeatures: tkTabular),
                      ),
                      if ((i.description ?? '').isNotEmpty) Text(i.description!, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted)),
                      // Shared into a chat with a person (people-chatting
                      // §10.1): they open it live, at its price then.
                      if ((d.chat?.business ?? '').isNotEmpty)
                        Padding(
                          padding: const EdgeInsets.only(top: 6),
                          child: TkSmallButton(
                            label: 'Share',
                            icon: 'b-share',
                            semantics: 'Share ${i.name} with someone',
                            onPressed: () => shareWithPeople(context, d.auth, SendPeopleMessageRequestCard(type: 'product', businessId: d.chat!.business, itemId: i.id), what: i.name),
                          ),
                        ),
                    ],
                  ),
                ),
                // Choices are picked on the item's page in the shop.
                if (choices && i.available && s.open)
                  TkSmallButton(label: 'Choose', semantics: 'Choose for ${i.name} in the shop', onPressed: () => openShop(context, d, item: i.id))
                else if (sizes.isEmpty)
                  stepper(things[i.id]!),
              ],
            ),
            if (!choices)
            for (final z in sizes)
              Padding(
                padding: const EdgeInsets.only(left: 12, top: 8),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(
                        [variantWords(z.variant), if (z.priceKobo != null && z.priceKobo != i.priceKobo) naira(z.priceKobo!), ?left(z.fewLeft)].join(' · '),
                        style: tkText(size: 14, color: z.fewLeft != null ? look.orangeInk : t.text),
                      ),
                    ),
                    stepper(things[z.id]!),
                  ],
                ),
              ),
          ],
        ),
      );
    }

    // As drawn: what they sell as rows on one card, on the sheet's ground.
    return ListView(
      padding: const EdgeInsets.fromLTRB(14, 0, 14, 16),
      children: [
        if (!s.open && (s.closed ?? '').isNotEmpty) Padding(padding: const EdgeInsets.fromLTRB(4, 0, 4, 12), child: Text(s.closed!, style: tkFormNow(t))),
        TkPanel(inset: 14, children: [for (final i in s.items) item(i)]),
      ],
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
      );
      if (v == null || !mounted) return;
      if (v != 'new') return setState(() => (_addressId = v, _chose = true, _error = null));
    }
    if (!mounted) return;
    final r = await showTkSheet<TypedAddress>(
      context,
      (_) => TkAppLook(
        child: AddressSheet(
          address: _address.text,
          landmark: _landmark.text,
          // Hidden at the most a person keeps.
          save: _canSave ? _saveIt : null,
          name: _saveAs.text,
          savedMax: maxSavedLine,
        ),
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
    );
    if (v != null && mounted) setState(() => (_zone = v, _error = null));
  }

  Widget _checkoutBody(TkTokens t, MyChatShopResponse s) {
    final th = _lines;
    final zone = s.zones.where((z) => z.name == _zone).firstOrNull;
    final area = s.zones.isEmpty
        ? null
        : CheckoutAreaRow(business: d.name, areas: s.zones.length, name: zone?.name, feeKobo: zone?.feeKobo, onTap: _busy ? null : () => _pickZone(s));
    final saved = _savedChosen;
    final typed = _address.text.trim();
    final only = s.pickupPlaces?.length == 1 ? s.pickupPlaces!.single : null;
    return TkFormBody(
      children: [
        CheckoutLines([for (final e in _bag.entries) ('${e.value} × ${th[e.key]?.name ?? ''}', naira((th[e.key]?.price ?? 0) * e.value))]),
        // How you get it: the switch when both are offered (the founder's
        // drawing of 18 December 2026, checkout_look.dart).
        if (s.pickup && s.delivery)
          CheckoutWays(on: _fulfilment, padding: const EdgeInsets.only(top: 2), onPick: _busy ? (_) {} : (v) => setState(() => (_fulfilment = v, _error = null)))
        else if (!s.pickup && !s.delivery)
          Text('${d.name} will tell you here how you get it.', style: tkFormNow(t)),
        // Two or more pickup points: which one, as rows with a round tick;
        // one: where it is.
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
                TkPanel(
                  children: [
                    TkListRow(
                      title: only!.name,
                      titleLines: 2,
                      sub: checkoutPlaceLine((id: only.id, name: only.name, address: only.address ?? '', hours: only.hours?.toJson())),
                      subLines: 3,
                      icon: 'b-store',
                      chevron: false,
                    ),
                  ],
                ),
            ],
          ),
        if (_fulfilment == 'delivery')
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const CheckoutLabel('Deliver to'),
              // A saved address (§13), or one typed in the address sheet.
              if (saved == null && typed.isEmpty)
                TkPanel(children: [CheckoutAddAddress(onTap: _busy ? null : _changeAddress), ?area])
              else ...[
                if (saved != null)
                  CheckoutAddressCard(title: saved.label, sub: addressLine(saved), onChange: _busy ? null : _changeAddress)
                else
                  CheckoutAddressCard(
                    title: typed,
                    sub: _landmark.text.trim(),
                    onChange: _busy ? null : _changeAddress,
                  ),
                if (area != null) Padding(padding: const EdgeInsets.only(top: 4), child: TkPanel(children: [area])),
              ],
            ],
          ),
        TkKitField(label: 'Note for them', hint: 'Optional', child: TkTextBox(controller: _note, lines: 2, max: 500)),
        Text(payWords(s.payment, d.name), style: tkFormNow(t)),
        if (_error != null) TkErrorBox(_error!),
      ],
    );
  }
}

// --- Your orders with them, and Pay ---

Future<void> showMyOrdersSheet(BuildContext context, MyChatData d, {bool due = false}) => showTkSheet<void>(context, (_) => MyOrdersSheet(d: d, due: due));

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
      if (mounted) setState(() => _error = e is ApiError ? e.message : sayFailure(e));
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

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final name = widget.d.name;
    final orders = _orders?.where((o) => !widget.due || o.pay).toList();
    return TkAppLook(
      child: TkSheet(
        title: widget.due ? 'Pay $name' : 'Your orders with $name',
        count: orders?.length,
        body: orders == null
            ? ListView(children: [if (_error != null) Padding(padding: const EdgeInsets.symmetric(horizontal: 20), child: TkErrorBox(_error!)) else const TkLoading(label: 'Loading your orders…')])
            : orders.isEmpty
            ? ListView(
                children: [
                  widget.due
                      ? TkEmpty(icon: 'money', title: 'Nothing to pay', line: 'When something is due on an order with $name, you pay it here.')
                      : TkEmpty(icon: 'orders', title: 'No orders with $name yet', line: 'Order from their shop or book with the button by the box.'),
                ],
              )
            : ListView(
                padding: const EdgeInsets.fromLTRB(14, 0, 14, 16),
                children: [
                  TkSection(
                    children: [
                      for (final o in orders)
                        TkListRow(
                          title: o.kind == 'booking' ? (o.serviceName ?? o.summary) : o.summary,
                          sub: [o.reference, if (o.startsAt != null) whenLabel(o.startsAt!.toIso8601String()), if (o.delivery != null) o.delivery!.line].join(' · '),
                          icon: o.kind == 'booking' ? 'b-calendar' : (o.delivery != null ? 'b-bike' : 'b-box'),
                          tone: o.pay ? CardTone.warn : null,
                          amount: naira(o.pay ? o.dueKobo : o.totalKobo) + (o.pay ? ' due' : ''),
                          // Invoiced: paid through its invoice, opened from here.
                          status: o.invoice != null
                              ? 'Invoiced as ${o.invoice!.number}'
                              : o.delivery != null
                              ? deliveryStatus(o.delivery!.status)
                              : yourOrderStatus(o.status),
                          statusTone: o.invoice != null ? doorTone(o.invoice!.status) : (o.delivery != null ? doorTone(o.delivery!.status) : doorTone(o.status)),
                          onTap: o.invoice == null ? null : () => _openInvoiced(o.invoice!),
                          trailing: o.pay && o.invoice == null ? TkSmallButton(label: 'Pay', primary: true, semantics: 'Pay ${naira(o.dueKobo)} for ${o.reference}', onPressed: () => _pay(o)) : null,
                        ),
                    ],
                  ),
                  Padding(padding: const EdgeInsets.fromLTRB(4, 12, 4, 0), child: Text('Orders you placed here, in this chat.', style: tkHint(t))),
                ],
              ),
      ),
    );
  }
}
