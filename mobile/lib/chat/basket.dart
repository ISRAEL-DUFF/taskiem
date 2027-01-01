// Ordering together (docs/spec/people-chatting.md §10.3, §11 A and C;
// people-chatting-5b.md C with the founder's C1, C2 and C3), in the app's
// open look (docs/spec/mobile-app-look.md, "The Chats pages"): "Order
// together" from the + of a people chat or a group starts a shared basket
// from one business; its card opens the basket's page: the total and what
// you may do now on the green, who wants what, your own items from the
// business's shop (a page, through the basket door), the holder's controls
// (pick-up or delivery and the area, close, reopen, hand on, cancel,
// place with who pays), and once placed the order as it moves, each one's
// share, paying it and the "Your share" cards. Taskiem moves no money
// between people.

import 'dart:async';

import 'package:flutter/foundation.dart' show ValueListenable;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart';
import '../kit/forms.dart' show FormProblem, TkStepper;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pay.dart' show TkPineQuietCta;
import '../kit/open_settings.dart' show TkMiddleWords, TkNotLoaded, TkPickRow;
import '../kit/page.dart';
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'addresses.dart' show addressLine;
import 'approve.dart' show TkTextBox;
import 'checkout_look.dart';
import 'door.dart' show BusinessFace;
import 'groups.dart' show askSure, pickOneOf;
import 'my_chat.dart' show sayFailure;
import 'order_pay_words.dart' show byWords;
import 'people_live.dart';
import 'words.dart';

// --- words (tested on their own) ---

/// The basket's state in a few words, and its tone.
(String, CardTone) basketStateWords(Basket b) => switch (b.state) {
  'open' => ('Open: add what you want', CardTone.lime),
  'closed' => ('Closed for placing', CardTone.warn),
  'placing' => ('Being placed', CardTone.warn),
  'cancelled' => ('Cancelled', CardTone.danger),
  _ => ((b.order?.line ?? '').isNotEmpty ? b.order!.line : 'Placed', CardTone.plain),
};

/// Who holds it, said to the person ("" once placed or cancelled).
String basketHolderWords(Basket b) {
  if (b.state == 'placed' || b.state == 'cancelled') return '';
  if (b.holderGone) return 'The one who held this basket is no longer here: anyone can take it over.';
  return b.youHold ? 'You hold this basket: you close it and place the order.' : '${b.holder} holds this basket: they close it and place the order.';
}

/// A member's share: "₦4,833.33: items ₦4,500 and delivery ₦333.33".
String basketShareWords(BasketShare s) => '${naira(s.amountKobo)}: ${basketShareParts(s)}';

/// What a share is made of: "items ₦4,500 and delivery ₦333.33".
String basketShareParts(BasketShare s) => ['items ${naira(s.itemsKobo)}', if (s.deliveryKobo > 0) 'delivery ${naira(s.deliveryKobo)}'].join(' and ');

/// Who pays, said as the placer chooses (C2), with the day each has to pay
/// and from when ([payment], the shop's).
String basketPayNote(bool each, String business, [String payment = '']) => each
    ? 'Each pays the business for their own items and an equal part of the delivery. You can pay what’s left for anyone who hasn’t. '
          '${payment == 'after_accept' ? 'Once $business accepts, you all have 24 hours to pay.' : 'You all have 24 hours to pay once you place it.'} '
          'Not all paid by then, the order lapses and $business sends back what was paid.'
    : '$business can’t take each person’s share in the app, so you pay for everyone. You can then send each a “Your share” card.';

/// On a placed basket each pays their share of: until when, or that they
/// pay once the business accepts. '' when there is nothing to wait for.
String basketSharesBy(Basket b, DateTime now) {
  final o = b.order;
  if (b.state != 'placed' || b.payment != 'each' || o == null || o.leftKobo <= 0) return '';
  if (o.status == 'received') return 'Nobody pays yet: once ${b.business} accepts, you all have 24 hours to pay your shares.';
  if (o.status != 'awaiting_payment' || o.payBy == null) return '';
  return 'Pay your shares by ${byWords(o.payBy!, now)}. Not all paid by then, the order lapses and ${b.business} sends back what was paid.';
}

/// What the person may do now.
class BasketCan {
  BasketCan(Basket b)
    : addMine = b.state == 'open' && (b.shop?.open ?? false),
      holder = (b.state == 'open' || b.state == 'closed') && b.youHold,
      close = b.state == 'open' && b.youHold && b.people.isNotEmpty,
      reopen = b.state == 'closed' && b.youHold,
      place = b.state == 'closed' && b.youHold,
      takeOver = (b.state == 'open' || b.state == 'closed' || b.state == 'placing') && b.holderGone,
      handTo = b.members.where((m) => !m.you).toList(),
      payMine = _placed(b) && b.payment == 'each' && _due(_mine(b)) && (b.order?.payableNow ?? false),
      payOrder = _placer(b) && b.payment == 'all' && (b.order?.payableNow ?? false),
      payFor = _placer(b) && b.payment == 'each' && (b.order?.payableNow ?? false) ? b.people.where((p) => !p.you && _due(p.share)).toList() : const [],
      shareCards = _placer(b) && b.payment == 'all' && b.people.any((p) => !p.you && p.share != null && !p.share!.cardSent && p.share!.amountKobo >= 100);

  final bool addMine, holder, close, reopen, place, takeOver, payMine, payOrder, shareCards;
  final List<BasketPerson> payFor;

  /// Whom the holder may hand it to: anyone in the group or chat now,
  /// with items or not.
  final List<BasketMember> handTo;

  static bool _placed(Basket b) => b.state == 'placed';
  // The placer by their own id, whether or not they have items.
  static bool _placer(Basket b) => _placed(b) && b.placedBy != null && b.placedBy == b.youId;
  static bool _due(BasketShare? s) => s != null && !s.paid && !s.refundDue && s.amountKobo >= 100;
  static BasketShare? _mine(Basket b) {
    for (final p in b.people) {
      if (p.you) return p.share;
    }
    return null;
  }
}

/// A shop's item as a line can name it: the item, or one of its sizes.
/// [choices]: it has choices to pick (a dish's size, extras), which a
/// basket's line cannot hold: picked in their shop, ordered on its own.
typedef BasketPick = ({String id, String name, int? price, bool available, int? fewLeft, bool choices});

/// Each orderable thing of a shop: a plain item, or each size and colour of
/// one with sizes ("Shirt (Red, 42)").
List<BasketPick> basketPicks(List<ShopItem> items) => [
  for (final it in items)
    if ((it.sizes ?? const []).isEmpty)
      (id: it.id, name: it.name, price: it.priceKobo, available: it.available, fewLeft: it.fewLeft, choices: (it.options ?? const []).isNotEmpty)
    else
      for (final s in it.sizes!)
        (
          id: s.id,
          name: '${it.name} (${s.variant.values.whereType<String>().where((v) => v.isNotEmpty).join(', ')})',
          price: s.priceKobo ?? it.priceKobo,
          available: it.available && s.available,
          fewLeft: s.fewLeft,
          choices: (it.options ?? const []).isNotEmpty,
        ),
];

// --- starting ---

/// "Order together from…": a business the person chats with; null when put
/// away.
Future<String?> pickTogetherBusiness(BuildContext context, Auth auth) => showTkOpenSheet<String>(context, (_) => _TogetherPicker(auth: auth));

class _TogetherPicker extends StatefulWidget {
  const _TogetherPicker({required this.auth});
  final Auth auth;

  @override
  State<_TogetherPicker> createState() => _TogetherPickerState();
}

class _TogetherPickerState extends State<_TogetherPicker> {
  List<PersonChat>? _chats;
  String? _error;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listMyChats();
      if (mounted) setState(() => _chats = r.chats.where((c) => !c.blockedYou).toList());
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final chats = _chats;
    return TkAppLook(
      child: TkSheet(
        title: 'Order together from…',
        crumb: 'A shared basket: each adds their own',
        fit: true,
        body: ListView(
          shrinkWrap: true,
          padding: EdgeInsets.fromLTRB(16, 0, 16, 18 + MediaQuery.paddingOf(context).bottom),
          children: [
            if (_error != null) TkWrong(_error!),
            if (chats == null && _error == null) const TkLoading(label: 'Loading your businesses…'),
            if (chats != null && chats.isEmpty) const TkEmpty(mark: 'b-store', ring: true, title: 'No businesses yet', line: 'Businesses you chat with show here.'),
            if (chats != null && chats.isNotEmpty)
              TkPanel(
                inset: 66,
                children: [
                  for (final c in chats)
                    TkListRow(title: c.name, titleLines: 2, face: BusinessFace(name: c.name, urls: c.photo?.urls, size: 46), trailing: const TkGoes(), onTap: () => Navigator.of(context).pop(c.business)),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

/// Starts a basket in a group or a people chat and says how it went; the
/// card comes into the chat as a message.
Future<bool> startBasket(BuildContext context, Auth auth, {String? groupId, String? chatId}) async {
  final business = await pickTogetherBusiness(context, auth);
  if (business == null || !context.mounted) return false;
  try {
    await auth.api.startBasket(body: StartBasketRequest(businessId: business, groupId: groupId, chatId: chatId));
    if (context.mounted) showTkToast(context, 'Basket started: everyone can add what they want');
    return true;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
    return false;
  }
}

// --- the basket's page ---

/// The basket [id]'s page.
Future<void> showBasket(BuildContext context, Auth auth, String id) => tkPush<void>(context, BasketScreen(auth: auth, id: id));

class BasketScreen extends StatefulWidget {
  const BasketScreen({super.key, required this.auth, required this.id, this.every = const Duration(seconds: 8)});
  final Auth auth;
  final String id;

  /// How often it is read again while the live connection is not open.
  final Duration every;

  @override
  State<BasketScreen> createState() => _BasketScreenState();
}

class _BasketScreenState extends State<BasketScreen> {
  /// The basket as it is now, for this page and those opened from it.
  final _now = ValueNotifier<Basket?>(null);
  String? _error;
  bool _busy = false;
  StreamSubscription<Basket>? _live;
  Timer? _poll;

  TaskiemApi get _api => widget.auth.api;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
    final live = PeopleLive.of(widget.auth);
    _live = live?.baskets.listen((b) {
      if (b.id == widget.id && mounted) _now.value = b;
    });
    _poll = Timer.periodic(widget.every, (_) {
      if (!(live?.connected ?? false)) unawaited(_load());
    });
  }

  @override
  void dispose() {
    unawaited(_live?.cancel());
    _poll?.cancel();
    _now.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final b = await _api.getBasket(id: widget.id);
      if (!mounted) return;
      _now.value = b;
      if (_error != null) setState(() => _error = null);
    } on Object catch (e) {
      if (mounted && _now.value == null) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _do(Future<Basket> Function() fn, [String? ok]) async {
    if (_busy) return;
    setState(() => (_busy = true, _error = null));
    try {
      final b = await fn();
      if (!mounted) return;
      _now.value = b;
      if (ok != null) showTkToast(context, ok);
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _pay([String? forId]) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final r = await _api.payBasketShare(id: widget.id, for_: forId);
      if (mounted) await openOrSay(context, () => openInBrowser(Uri.parse(r.url)), 'The pay page didn’t open. Try again.');
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _shareCards() async {
    if (_busy) return;
    setState(() => (_busy = true, _error = null));
    var ask = false;
    try {
      final r = await _api.sendBasketShareCards(id: widget.id, body: const SendBasketShareCardsRequest());
      if (!mounted) return;
      _now.value = r.basket;
      showTkToast(context, r.sent.length == 1 ? 'Share card sent' : '${r.sent.length} share cards sent');
    } on ApiError catch (e) {
      // No saved account: asked for in a sheet.
      ask = e.status == 400;
      if (mounted && !ask) setState(() => _error = e.message);
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
    if (!ask || !mounted) return;
    final b = await showTkOpenSheet<Basket>(context, (_) => _PayBackSheet(api: _api, id: widget.id));
    if (b == null || !mounted) return;
    _now.value = b;
    showTkToast(context, 'Share cards sent');
  }

  Future<void> _hand(Basket b, BasketMember p) async {
    if (!await askSure(context, title: 'Hand the basket to ${p.name}?', body: 'They close it and place the order, not you.', ok: 'Hand it on', face: p.name) || !mounted) return;
    await _do(() => _api.handBasket(id: b.id, body: HandBasketRequest(personId: p.personId)), 'Handed on');
  }

  /// The holder takes out what somebody else put in: they are told.
  Future<void> _takeOut(Basket b, BasketPerson p, BasketLine l) async {
    if (!await askSure(context, title: 'Take out ${l.quantity} × ${l.name}?', icon: 'b-bag', body: '${p.name} put it in. We tell them it was taken out.', ok: 'Take it out', danger: true, cancel: 'Keep it') || !mounted) return;
    await _do(() => _api.deleteBasketLine(id: b.id, line: l.id), 'Taken out');
  }

  Future<void> _cancel(Basket b) async {
    if (!await askSure(context, title: 'Cancel this basket?', icon: 'b-bag', body: 'Nobody can add to it or order from it any more.', ok: 'Cancel basket', danger: true, cancel: 'Keep it') || !mounted) return;
    await _do(() => _api.cancelBasket(id: b.id), 'Basket cancelled');
  }

  /// A page of this basket's own (your items, placing it), as it is now.
  Future<void> _step(Widget Function(ValueListenable<Basket?> now) page) async {
    final b = await tkPush<Basket>(context, page(_now));
    if (b != null && mounted) setState(() => (_now.value = b, _error = null));
  }

  @override
  Widget build(BuildContext context) => TkOpen(
    child: ValueListenableBuilder<Basket?>(
      valueListenable: _now,
      builder: (context, b, _) => b == null
          ? TkPageScreen(
              title: 'Order together',
              children: [if (_error != null) TkNotLoaded('Couldn’t load this basket', why: _error!, onTry: _load) else const TkLoading(label: 'Loading the basket…')],
            )
          : TkPageScreen(title: 'Order together', hero: _top(b), onRefresh: _load, children: _view(context, b)),
    ),
  );

  /// On the green: the business, the total, how the basket stands, who holds
  /// it, and what you may do now.
  Widget _top(Basket b) {
    final can = BasketCan(b);
    final (state, tone) = basketStateWords(b);
    final o = b.order;
    final holder = basketHolderWords(b);
    final small = tkText(size: 14.5, lineHeight: 1.45, color: TkPine.soft);
    final acts = <({String label, VoidCallback? onTap})>[
      if (can.place) (label: 'Place the order', onTap: () => _step((now) => _PlacePage(api: _api, now: now, onRead: _load))),
      if (can.payMine) (label: 'Pay my share', onTap: _busy ? null : _pay),
      if (can.payOrder) (label: 'Pay for the order', onTap: _busy ? null : _pay),
      if (can.takeOver) (label: 'Take it over', onTap: _busy ? null : () => _do(() => _api.handBasket(id: b.id, body: HandBasketRequest(personId: b.youId)), 'You hold the basket')),
      if (can.addMine) (label: b.people.any((p) => p.you) ? 'Change my items' : 'Add my items', onTap: () => _step((now) => _MinePage(api: _api, basket: b))),
      if (can.close) (label: 'Close the basket', onTap: _busy ? null : () => _do(() => _api.closeBasket(id: b.id), 'Basket closed')),
      if (can.reopen) (label: 'Reopen', onTap: _busy ? null : () => _do(() => _api.reopenBasket(id: b.id), 'Basket open again')),
    ];
    final sums = [
      if (b.deliveryKobo > 0 || o != null) 'Items ${naira(b.itemsKobo)}',
      if (b.deliveryKobo > 0) 'Delivery ${naira(b.deliveryKobo)}',
      if (o != null) 'Paid ${naira(o.paidKobo)}',
    ].join(' · ');
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 12, 20, 26),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          MergeSemantics(
            child: Row(
              children: [
                BusinessFace(name: b.business, size: 50),
                const SizedBox(width: 14),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(b.business, style: tkOpenType(b.business, size: 22, lineHeight: 1.2, color: TkPine.white)),
                      Text(b.where == 'group' ? 'In this group' : 'Between the two of you', style: small),
                    ],
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: TkCountUp(o?.totalKobo ?? b.totalKobo, style: tkOpenFigure(size: 46, color: TkPine.white))),
          const SizedBox(height: 2),
          Semantics(
            liveRegion: true,
            child: Text(
              state,
              style: tkText(size: 15.5, weight: 600, lineHeight: 1.4, color: switch (tone) { CardTone.warn => tkLookOpenPine.orangeInk, CardTone.danger => tkLookOpenPine.redInk, _ => tkLookOpenPine.limeInk }),
            ),
          ),
          if (sums.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 3), child: Text(sums, style: small)),
          if (holder.isNotEmpty)
            Container(
              margin: const EdgeInsets.only(top: 16),
              padding: const EdgeInsets.only(top: 14),
              decoration: BoxDecoration(border: Border(top: BorderSide(color: TkPine.white.withValues(alpha: 0.14)))),
              child: Text(holder, style: small.copyWith(color: TkPine.white.withValues(alpha: 0.8))),
            ),
          if (acts.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 20), child: _TwoActs(acts)),
        ],
      ),
    );
  }

  List<Widget> _view(BuildContext context, Basket b) {
    final can = BasketCan(b);
    final look = TkLook.of(context);
    final o = b.order;
    final by = basketSharesBy(b, DateTime.now());
    return [
      if (_error != null) TkWrong(_error!),
      if (b.problems.isNotEmpty && b.state != 'placed')
        TkCallout(leading: TkIcon('b-alert', size: 23, stroke: 1.8, color: look.orangeInk), color: look.orange, title: 'Before it can be placed', sub: b.problems.join('\n'), subLines: 8),
      if (o != null)
        TkSection(
          title: 'The order',
          inset: 56,
          children: [
            TkListRow(title: 'Order ${o.reference}', sub: o.line, subLines: 2, icon: 'b-box', amountKobo: o.totalKobo),
            TkListRow(
              title: switch (o.paymentState) {
                'paid' => 'Paid',
                'part_paid' => 'Part paid',
                _ => 'Not paid yet',
              },
              sub: '${naira(o.paidKobo)} paid · ${naira(o.leftKobo)} left',
              subLines: 2,
              icon: 'b-money',
            ),
            if (o.delivery != null) TkListRow(title: 'Delivery', sub: o.delivery!.line, subLines: 2, icon: 'b-bike'),
          ],
        ),
      if (by.isNotEmpty) TkQuiet(by),
      if (b.people.isEmpty)
        TkEmpty(mark: 'b-bag', ring: true, title: 'Nothing in it yet', line: b.state == 'open' ? 'Add what you want from ${b.business}.' : null)
      else
        TkSection(
          title: 'Who wants what',
          count: b.people.length,
          inset: 66,
          children: [for (final p in b.people) _personRow(context, b, p, pays: can.payFor.any((x) => x.personId == p.personId), takes: can.holder && !p.you)],
        ),
      if (can.shareCards) TkMiddleWords('Send each their share', onTap: _busy ? null : _shareCards),
      if (can.holder)
        _HolderControls(
          basket: b,
          others: can.handTo,
          busy: _busy,
          onWay: (f, z) => _do(() => _api.putBasket(id: b.id, body: PutBasketRequest(fulfilment: f, zone: z))),
          onPickupPlace: (id) => _do(() => _api.putBasket(id: b.id, body: PutBasketRequest(fulfilment: 'pickup', pickupPlaceId: id))),
          onHand: (p) => unawaited(_hand(b, p)),
          onCancel: () => unawaited(_cancel(b)),
        ),
      TkQuiet('${b.business} sees one order from the one who places it, with a note of whose items are whose. It never sees this ${b.where == 'group' ? 'group' : 'chat'}. Taskiem moves no money between you.'),
    ];
  }

  /// One person's items, each on its line, and their share once it is
  /// placed; [pays]: you may pay it for them; [takes]: you hold the basket,
  /// so you may take their items out.
  Widget _personRow(BuildContext context, Basket b, BasketPerson p, {required bool pays, required bool takes}) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final s = p.share;
    final line = tkText(size: 15, lineHeight: 1.45, color: t.muted);
    return TkListRow(
      title: p.name,
      titleLines: 2,
      face: TkFace(tkInitials(p.name), size: 46, name: p.name),
      amountKobo: s?.amountKobo ?? p.itemsKobo,
      under: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (final l in p.lines)
            Text.rich(
              TextSpan(
                text: '${l.quantity} × ${l.name} · ${naira(l.lineKobo)}',
                children: [
                  if (l.priceChanged) TextSpan(text: ' (was ${naira(l.addedPriceKobo * l.quantity)})', style: TextStyle(color: look.orangeInk)),
                  if (!l.available) TextSpan(text: ' · not available now', style: TextStyle(color: look.redInk)),
                ],
              ),
              style: line,
            ),
          if (s != null) Text('Share: ${basketShareParts(s)}', style: line),
          if (s?.paid ?? false) Text('Paid', style: line.merge(tkStandOut(look.on))),
          if (s?.refundDue ?? false) Text('Paid after the order closed: ${b.business} sends it back', style: line.copyWith(color: look.orangeInk)),
          if (s?.cardSent ?? false) Text('Share card sent', style: line),
        ],
      ),
      foot: pays
          ? TkInWords(label: 'Pay ${p.name}’s share', size: 15.5, onTap: _busy ? null : () => _pay(p.personId))
          : takes && p.lines.isNotEmpty
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [for (final l in p.lines) TkInWords(label: 'Take out ${l.name}', size: 15.5, onTap: _busy ? null : () => unawaited(_takeOut(b, p, l)))],
            )
          : null,
    );
  }
}

/// What may be done now, on the green: the first filled, one more beside it
/// (under it where the words do not fit).
class _TwoActs extends StatelessWidget {
  const _TwoActs(this.acts);
  final List<({String label, VoidCallback? onTap})> acts;

  @override
  Widget build(BuildContext context) {
    final main = TkCta(label: acts.first.label, waits: false, onTap: acts.first.onTap);
    final rest = [for (final a in acts.skip(1)) TkPineQuietCta(label: a.label, onTap: a.onTap)];
    if (rest.isEmpty) return main;
    return LayoutBuilder(
      builder: (context, box) {
        final room = (box.maxWidth - 12) / 2 - 36;
        final words = tkText(size: 16, weight: 700);
        if (rest.length == 1 && acts.every((a) => tkWordsWide(context, a.label, words) <= room)) {
          return Row(children: [Expanded(child: main), const SizedBox(width: 12), Expanded(child: rest.single)]);
        }
        return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [main, for (final r in rest) Padding(padding: const EdgeInsets.only(top: 10), child: r)]);
      },
    );
  }
}

class _HolderControls extends StatelessWidget {
  const _HolderControls({required this.basket, required this.others, required this.busy, required this.onWay, required this.onPickupPlace, required this.onHand, required this.onCancel});
  final Basket basket;
  final List<BasketMember> others;
  final bool busy;
  final void Function(String fulfilment, String? zone) onWay;

  /// Pick up from: the shop chosen of its two or more pickup places.
  final ValueChanged<String> onPickupPlace;
  final ValueChanged<BasketMember> onHand;
  final VoidCallback onCancel;

  /// Delivery, with its area: the areas to choose from first, when the
  /// shop has them (nothing sent until one is).
  Future<void> _deliver(BuildContext context) async {
    final shop = basket.shop!;
    if (shop.zones.isEmpty) return onWay('delivery', null);
    final v = await pickOneOf(
      context,
      title: 'Where should ${basket.business} deliver?',
      value: basket.fulfilment == 'delivery' ? basket.zone : null,
      choices: [for (final z in shop.zones) (z.name, z.name, 'Shared equally')],
      status: {for (final z in shop.zones) z.name: checkoutFee(z.feeKobo)},
    );
    if (v != null) onWay('delivery', v);
  }

  @override
  Widget build(BuildContext context) {
    final shop = basket.shop;
    final pickup = shop?.pickup ?? false;
    final delivery = shop?.delivery ?? false;
    final way = basket.fulfilment ?? '';
    final zone = shop?.zones.where((z) => z.name == basket.zone).firstOrNull;
    // Two or more pickup points: which one, as the app's checkout (phase 7).
    final only = way == 'pickup' && shop?.pickupPlaces?.length == 1 ? shop!.pickupPlaces!.single : null;
    final places = (shop?.pickupPlaces?.length ?? 0) > 1 && way == 'pickup' ? shop!.pickupPlaces! : const <PickupPlace>[];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (pickup || delivery)
          TkSection(
            title: 'Pick-up or delivery',
            inset: 56,
            children: [
              // One way offered: nothing to choose, said in a line (the
              // server takes it as the basket's).
              if (!pickup || !delivery)
                TkListRow(title: pickup ? 'You pick it up from ${basket.business}.' : '${basket.business} delivers it.', titleLines: 3, icon: pickup ? 'b-bag' : 'b-bike'),
              if ((pickup && delivery) || (way == 'delivery' && delivery && shop!.zones.isNotEmpty))
                Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    // The switch: Delivery asks for the area first, as before.
                    if (pickup && delivery)
                      CheckoutWays(
                        on: way,
                        padding: const EdgeInsets.only(top: 2, bottom: 6),
                        onPick: (v) {
                          if (busy || (v == way && (v == 'pickup' || zone != null || shop!.zones.isEmpty))) return;
                          v == 'pickup' ? onWay('pickup', null) : _deliver(context);
                        },
                      ),
                    if (way == 'delivery' && delivery && shop!.zones.isNotEmpty)
                      CheckoutAreaRow(
                        business: basket.business,
                        areas: shop.zones.length,
                        name: zone?.name,
                        feeKobo: zone?.feeKobo,
                        sub: 'Delivery area · shared equally',
                        onTap: busy ? null : () => _deliver(context),
                      ),
                  ],
                ),
            ],
          ),
        if (only != null) ...[
          const SizedBox(height: 14),
          const TkSection(title: 'Pick up from'),
          CheckoutPickupAt(place: (id: only.id, name: only.name, address: only.address ?? '', hours: only.hours?.toJson()), business: basket.business),
        ],
        if (places.isNotEmpty) ...[
          const SizedBox(height: 14),
          const TkSection(title: 'Pick up from'),
          CheckoutPlaces(
            places: [for (final p in places) (id: p.id, name: p.name, address: p.address ?? '', hours: p.hours?.toJson())],
            on: basket.pickupPlaceId,
            onPick: busy ? null : (id) => id == basket.pickupPlaceId ? null : onPickupPlace(id),
          ),
        ],
        if (others.isNotEmpty) ...[
          const SizedBox(height: 14),
          TkSection(
            title: 'Hand the basket to',
            inset: 66,
            children: [
              for (final p in others)
                TkListRow(
                  title: p.name,
                  titleLines: 2,
                  face: TkFace(tkInitials(p.name), size: 46, name: p.name),
                  sub: 'They close it and place the order',
                  subLines: 2,
                  trailing: const TkGoes(),
                  onTap: busy ? null : () => onHand(p),
                ),
            ],
          ),
        ],
        const SizedBox(height: 14),
        TkPanel(children: [TkListRow(title: 'Cancel the basket', icon: 'b-x-ring', danger: true, onTap: busy ? null : onCancel)]),
      ],
    );
  }
}

/// Your own items, from the shop through the basket door. Pops the basket
/// as it is after.
class _MinePage extends StatefulWidget {
  const _MinePage({required this.api, required this.basket});
  final TaskiemApi api;
  final Basket basket;

  @override
  State<_MinePage> createState() => _MinePageState();
}

class _MinePageState extends State<_MinePage> {
  List<BasketPick>? _picks;
  final Map<String, int> _qty = {};

  /// What each item in the basket is called: one gone from their shop is
  /// not among [_picks].
  final Map<String, String> _names = {};

  /// Something of theirs is in it already: with nothing, there is nothing
  /// to take out either.
  bool _had = false;
  String? _error;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    for (final p in widget.basket.people) {
      if (!p.you) continue;
      for (final l in p.lines) {
        _names[l.itemId] = l.name;
        _qty[l.itemId] = (_qty[l.itemId] ?? 0) + l.quantity;
      }
    }
    _had = _qty.isNotEmpty;
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await widget.api.basketShop(id: widget.basket.id);
      if (mounted) setState(() => (_picks = basketPicks(r.items), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _save() async {
    // Back pressed while it is sent: the page under this one stays.
    final route = ModalRoute.of(context);
    setState(() => (_busy = true, _error = null));
    try {
      final lines = [for (final e in _qty.entries) if (e.value > 0) PutMyBasketLinesRequestLinesItem(itemId: e.key, quantity: e.value)];
      final b = await widget.api.putMyBasketLines(id: widget.basket.id, body: PutMyBasketLinesRequest(lines: lines));
      if (!mounted) return;
      showTkToast(context, 'Your items are in the basket');
      if (route?.isCurrent ?? true) Navigator.of(context).pop(b);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = sayFailure(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  /// An item with no stepper that is in the basket already: it can still
  /// be taken out (the server refuses the rest while a sold out one stays).
  Widget? _takeOut(String id) => (_qty[id] ?? 0) == 0
      ? null
      : TkInWords(
          label: _qty[id] == 1 ? 'Take it out' : 'Take my ${_qty[id]} out',
          semantics: 'Take ${_names[id] ?? 'it'} out',
          size: 15.5,
          flush: true,
          onTap: _busy ? null : () => setState(() => _qty[id] = 0),
        );

  Widget _page(BuildContext context) {
    final picks = _picks;
    final n = _qty.values.fold(0, (a, b) => a + b);
    final gone = picks == null ? const <String>[] : [for (final e in _qty.entries) if (e.value > 0 && !picks.any((p) => p.id == e.key)) e.key];
    return TkPageScreen(
      title: '${widget.basket.business}’s items',
      foot: picks == null
          ? null
          : Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (_error != null) Padding(padding: const EdgeInsets.only(bottom: 10), child: TkWrong(_error!)),
                TkCta(label: n > 0 ? 'Put my $n in the basket' : _had ? 'Take my items out' : 'Choose what you want', onTap: _busy || (n == 0 && !_had) ? null : _save),
              ],
            ),
      children: [
        if (picks == null) _error == null ? const TkLoading(label: 'Loading their shop…') : TkNotLoaded('Couldn’t load their shop', why: _error!, onTry: _load),
        if (gone.isNotEmpty)
          TkPanel(
            inset: 4,
            children: [
              for (final id in gone)
                TkListRow(title: _names[id] ?? '', titleLines: 2, sub: 'Not in their shop now', leading: const SizedBox.shrink(), quiet: true, merge: false, foot: _takeOut(id)),
            ],
          ),
        if (picks != null && picks.isEmpty) const TkEmpty(mark: 'b-bag', ring: true, title: 'Nothing to add', line: 'Their shop has nothing in it now.'),
        if (picks != null && picks.isNotEmpty)
          TkPanel(
            inset: 4,
            children: [
              for (final p in picks)
                TkListRow(
                  title: p.name,
                  titleLines: 2,
                  sub: [
                    p.price == null ? 'Price on asking' : naira(p.price!),
                    if (!p.available) 'Sold out' else if (p.choices) 'Choices: in their shop',
                    if (p.fewLeft != null) 'Only ${p.fewLeft} left',
                  ].join(' · '),
                  subLines: 2,
                  leading: const SizedBox.shrink(),
                  quiet: !p.available,
                  merge: false,
                  trailing: p.available && p.price != null && !p.choices
                      ? TkStepper(label: 'How many ${p.name}', what: p.name, value: _qty[p.id] ?? 0, onChanged: (v) => setState(() => _qty[p.id] = v))
                      : null,
                  foot: p.available && p.price != null && !p.choices ? null : _takeOut(p.id),
                ),
            ],
          ),
      ],
    );
  }
}

/// Placing: who pays, where it goes, a note, and what it comes to. Pops the
/// basket as it is after.
class _PlacePage extends StatefulWidget {
  const _PlacePage({required this.api, required this.now, required this.onRead});
  final TaskiemApi api;

  /// The basket as it is now: the total sent is the total shown.
  final ValueListenable<Basket?> now;

  /// Reads the basket again.
  final Future<void> Function() onRead;

  @override
  State<_PlacePage> createState() => _PlacePageState();
}

class _PlacePageState extends State<_PlacePage> {
  String _payment = 'all';
  final _address = TextEditingController();
  final _landmark = TextEditingController();
  final _note = TextEditingController();
  String? _error;

  /// Asked to place it with nowhere to deliver to.
  bool _nowhere = false;
  bool _busy = false;

  /// The person's saved addresses, the one chosen, and whether they chose:
  /// the default one to start, as in a chat's order (my_chat_tools.dart).
  List<SavedAddress> _saved = const [];
  String? _addressId;
  bool _chose = false;
  SavedAddress? get _savedChosen => _saved.where((a) => a.id == _addressId).firstOrNull;

  @override
  void initState() {
    super.initState();
    unawaited(_loadSaved());
  }

  Future<void> _loadSaved() async {
    try {
      final r = await widget.api.myAddresses();
      if (!mounted) return;
      setState(() {
        _saved = r.addresses;
        if (!_chose && _address.text.trim().isEmpty) _addressId = r.addresses.where((a) => a.default_).firstOrNull?.id ?? r.addresses.firstOrNull?.id;
      });
    } on Object {
      // None offered: the address is typed.
    }
  }

  @override
  void dispose() {
    for (final c in [_address, _landmark, _note]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _editAddress() async {
    if (_saved.isNotEmpty) {
      final v = await pickOneOf(
        context,
        title: 'Deliver to',
        value: _addressId ?? (_address.text.trim().isEmpty ? null : 'new'),
        choices: [for (final a in _saved) (a.id, a.label, addressLine(a)), ('new', 'Another address', _address.text.trim())],
        open: true,
      );
      if (v == null || !mounted) return;
      if (v != 'new') return setState(() => (_addressId = v, _chose = true, _error = null, _nowhere = false));
    }
    final r = await showTkOpenSheet<TypedAddress>(context, (_) => TkAppLook(child: AddressSheet(address: _address.text, landmark: _landmark.text, landmarkMax: 300)));
    if (r == null || !mounted) return;
    setState(() {
      _address.text = r.address;
      _landmark.text = r.landmark;
      _addressId = null;
      _chose = true;
      _error = null;
      _nowhere = false;
    });
  }

  Future<void> _place(Basket b) async {
    final saved = b.fulfilment == 'delivery' ? _savedChosen : null;
    if (b.fulfilment == 'delivery' && saved == null && _address.text.trim().isEmpty) return setState(() => (_nowhere = true, _error = null));
    final route = ModalRoute.of(context);
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.api.placeBasket(
        id: b.id,
        body: PlaceBasketRequest(
          payment: _payment,
          addressId: saved?.id,
          address: saved == null ? _address.text.trim() : null,
          landmark: saved == null ? _landmark.text.trim() : null,
          note: _note.text.trim(),
          totalKobo: b.totalKobo,
        ),
      );
      if (!mounted) return;
      showTkToast(context, 'Order placed');
      if (route?.isCurrent ?? true) Navigator.of(context).pop(r.basket);
    } on Object catch (e) {
      // Prices or delivery changed: read again, so the total sent next is
      // the one it is now.
      if (e is ApiError && e.status == 409) unawaited(widget.onRead());
      if (mounted) setState(() => (_error = sayFailure(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: ValueListenableBuilder<Basket?>(valueListenable: widget.now, builder: (context, b, _) => _page(context, b!)));

  Widget _page(BuildContext context, Basket b) {
    final t = TkTheme.tokens(context);
    final each = b.shop?.eachOffered ?? false;
    final delivers = b.fulfilment == 'delivery';
    Widget choice(String value, String label, String sub) => TkPickRow(title: label, sub: sub, on: _payment == value, ring: true, onTap: () => setState(() => _payment = value));
    return TkPageScreen(
      title: 'Place the order',
      // What it comes to, and what is wrong, beside the button however long
      // the page is.
      foot: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (_nowhere) const TkWrong('Write the address to deliver to.') else if (_error != null) TkWrong(_error!),
          TkFactLines(const [], total: naira(b.totalKobo)),
          const SizedBox(height: 10),
          TkCta(label: 'Place the order', onTap: _busy ? null : () => _place(b)),
        ],
      ),
      children: [
        tkOnLine(Text('You place this as your own order with ${b.business}.', style: tkText(size: 16, lineHeight: 1.45, color: t.text))),
        TkSection(
          title: 'Who pays',
          inset: 4,
          children: [
            choice('all', 'I’ll pay all', 'Then send each a “Your share” card'),
            if (each) choice('each', 'Each pays their share', 'Their items and an equal part of the delivery'),
          ],
        ),
        TkQuiet(basketPayNote(each, b.business, b.shop?.payment ?? '')),
        // Where it goes: the green row until it is typed in the address
        // sheet, then the address with Change.
        if (delivers)
          TkSection(
            title: 'Deliver to',
            children: [
              if (_savedChosen case final SavedAddress a)
                CheckoutAddressCard(title: a.label, sub: addressLine(a), onChange: _busy ? null : _editAddress)
              else if (_address.text.trim().isEmpty)
                CheckoutAddAddress(onTap: _busy ? null : _editAddress)
              else
                TkListRow(
                  title: _address.text.trim(),
                  titleLines: 4,
                  sub: _landmark.text.trim(),
                  subLines: 3,
                  icon: 'b-pin',
                  merge: false,
                  trailing: TkInWords(label: 'Change', semantics: 'Change the delivery address', size: 15.5, onTap: _busy ? null : _editAddress),
                ),
            ],
          ),
        TkFormGroup(children: [TkKitField(label: 'A note for the business', child: TkTextBox(controller: _note, max: 500, hint: 'Optional'))]),
        TkFactLines(
          [
            (words: 'Items', note: '', end: naira(b.itemsKobo)),
            if (delivers && b.deliveryKobo > 0) (words: (b.zone ?? '').isEmpty ? 'Delivery' : 'Delivery to ${b.zone}', note: '', end: checkoutFee(b.deliveryKobo)),
          ],
        ),
      ],
    );
  }
}

/// The account the share cards ask to be paid to, when none is saved. Pops
/// the basket as it is after.
class _PayBackSheet extends StatefulWidget {
  const _PayBackSheet({required this.api, required this.id});
  final TaskiemApi api;
  final String id;

  @override
  State<_PayBackSheet> createState() => _PayBackSheetState();
}

class _PayBackSheetState extends State<_PayBackSheet> with TkSending {
  final _bank = TextEditingController();
  final _number = TextEditingController();
  final _name = TextEditingController();

  @override
  void dispose() {
    for (final c in [_bank, _number, _name]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _send() => sending(() async {
    final number = _number.text.replaceAll(RegExp(r'\s'), '');
    if (_bank.text.trim().isEmpty || !RegExp(r'^\d{10}$').hasMatch(number) || _name.text.trim().isEmpty) {
      throw FormProblem('Write the bank, the 10-digit account number and the name on the account.');
    }
    final r = await widget.api.sendBasketShareCards(
      id: widget.id,
      body: SendBasketShareCardsRequest(payTo: PayoutAccount(bank: _bank.text.trim(), accountNumber: number, accountName: _name.text.trim())),
    );
    return r.basket;
  });

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Where should they pay you back?',
    crumb: 'Order together',
    fit: true,
    action: 'Send each their share',
    onAction: busy ? null : _send,
    wrong: error,
    children: [
      const TkQuiet('They pay with their bank app, or from their Taskiem wallet.'),
      TkFormGroup(
        children: [
          TkKitField(label: 'Bank', child: TkTextBox(controller: _bank, hint: 'GTBank')),
          TkKitField(label: 'Account number', child: TkTextBox(controller: _number, digits: 10, hint: '10 digits')),
          TkKitField(label: 'Name on the account', child: TkTextBox(controller: _name, hint: 'As the bank has it')),
        ],
      ),
    ],
  );
}
