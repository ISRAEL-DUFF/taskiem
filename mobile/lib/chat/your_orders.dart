// Orders on You (docs/spec/taskiem-for-everyone.md §13; "As built: stage 3,
// Orders and addresses"): every order and booking the person has with any
// business, newest first (`GET /v1/me/orders`, paged by `next` → `before`).
// Each shows the business, what, the total, its state, **Pay** when
// something is due (its link from `…/pay`, opened in the app's browser
// tab) and **Chat about this** (the chat they have, or one started with
// `from: "order"`); an invoiced order (`invoice`) has no Pay of its own,
// only "Invoiced as INV-0007", which opens the sale holding it. Orders made with the phone before it was on the
// account are only counted until **These are mine**; one made before the
// number was verified on this account (`earlier`) stays a short row with
// only Chat about this. A row opens the order: its lines, how it comes,
// the address on it, the rider's progress, a booking's times.

import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart';
import '../kit/kit.dart';
import '../kit/icon.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/sheet.dart' show TkCta;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'book_sheet.dart' show lagosTime, whenLabel;
import 'door.dart';
import 'my_chat.dart';
import 'order_lines.dart' show OrderLines;
import 'pay_from_wallet.dart' show WalletPays, payFromWallet, payFromWalletWords;
import 'people_cards.dart' show shareWithPeople;
import 'sales.dart' show SalesWith, openSaleOf;
import 'words.dart';

/// The words asking about orders made with the phone before it was on the
/// account (§13): nothing else of them shows until the person says so.
String waitingWords(int n) => n == 1
    ? 'We found an order made with your number before it was on your account. Is it yours?'
    : 'We found $n orders made with your number before it was on your account. Are they yours?';

/// An order made before this number was verified on the account: its row
/// says only this, with no summary and no Pay.
const earlierWords = 'Made before this number was yours';

/// The words for a kind of booking ("Hire", "Tickets"), or "Booking".
String bookingWord(String? type) => switch (type) {
  'hire' => 'Hire',
  'space' => 'Space',
  'class' => 'Class',
  'tickets' => 'Tickets',
  _ => 'Booking',
};

/// "Booking" or "Order", by the order's kind.
String orderWord(String kind, String? bookingType) => kind == 'booking' ? bookingWord(bookingType) : 'Order';

/// A row's line: "2 × Jollof rice" (its when on a line of its own under
/// it); an earlier order's says it was made before the number was the
/// person's.
String yourOrderLine(PersonOrder o) {
  if (o.earlier == true) return earlierWords;
  final what = o.summary.isNotEmpty ? o.summary : (o.kind == 'booking' ? 'A booking' : 'An order');
  return '${o.kind == 'booking' ? '${bookingWord(o.bookingType)} · ' : ''}$what';
}

/// The states nothing more happens after: the list's Before.
const _over = {'completed', 'refunded', 'declined', 'expired', 'cancelled', 'no_show'};

/// Whether an order is over and done with; one still to pay never is.
bool orderIsOver(PersonOrder o) => _over.contains(o.state) && !o.pay;

/// "Made today, 12:55", "Made yesterday", "Made 2 November 2026".
String madeWords(DateTime d, DateTime now) => switch (dayLabel(d, now)) {
  'Today' => 'Made today, ${listTime(d, now)}',
  'Yesterday' => 'Made yesterday',
  final day => 'Made $day',
};

/// The pay link refused, in a person's words (the web's payProblem), else
/// the server's ("This order is closed.", an earlier order, too many tries).
String payProblem(Object e) {
  if (e is ApiError) {
    if (e.status == 403) return 'This business is not taking messages or payments from you.';
    if (e.status == 409 && e.has('area_off')) return 'This business is not taking orders right now.';
  }
  return sayFailure(e);
}

/// The orders being paid now: pressed again before the pay page opens,
/// nothing more is asked or opened.
final _paying = <String>{};

/// Opens an order's pay link (`GET /v1/me/orders/{business}/{reference}/pay`)
/// in the app's browser tab; true when it was opened.
Future<bool> payMyOrder(BuildContext context, Auth auth, {required String business, required String reference}) async {
  final key = '$business/$reference';
  if (!_paying.add(key)) return false;
  try {
    final r = await auth.api.payMyOrder(business: business, reference: reference);
    if (!context.mounted) return false;
    await openOrSay(context, () => openInBrowser(Uri.parse(r.url)), 'The pay page didn’t open. Try again.');
    return true;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, payProblem(e), error: true);
    return false;
  } finally {
    _paying.remove(key);
  }
}

/// The words a chat about an order starts with, as the web's
/// (personchat.ts aboutOrderDraft).
String aboutOrderDraft(String reference) => 'Hello, about my order $reference: ';

/// "Chat about this": the chat with the order's business, the order named
/// in the box.
Future<void> chatAboutOrder(BuildContext context, Auth auth, OpenMyChat open, {required String business, Object? chat, required String reference}) =>
    chatWithBusiness(context, auth, open, business: business, chat: chat is String ? chat : null, from: 'order', draft: aboutOrderDraft(reference));

/// An order's row again, from what its page read.
PersonOrder rowOf(PersonOrderDetail d) => PersonOrder(
  bookingType: d.bookingType,
  business: d.business,
  businessId: d.businessId,
  chatId: d.chatId,
  dueKobo: d.dueKobo,
  earlier: d.earlier,
  invoice: d.invoice,
  kind: d.kind,
  madeAt: d.madeAt,
  pay: d.pay,
  payHow: d.payHow,
  payFromWallet: d.payFromWallet,
  photo: d.photo,
  reference: d.reference,
  state: d.state,
  summary: d.summary,
  totalKobo: d.totalKobo,
);

String _keyOf(PersonOrder o) => '${o.businessId}/${o.reference}';

/// The Orders tab on You.
class YourOrdersTab extends StatelessWidget {
  const YourOrdersTab({super.key, required this.auth, required this.onOpenChat, this.now = DateTime.now, this.shown, this.back = false});
  final Auth auth;
  final OpenMyChat onOpenChat;
  final DateTime Function() now;

  /// Told each time the tab is shown again: the list is read again, its
  /// pages and place kept.
  final Listenable? shown;

  /// Pushed over a business's home (a link to /you/orders), not a tab.
  final bool back;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _YourOrdersTabOpen(this));
}

class _YourOrdersTabOpen extends StatefulWidget {
  const _YourOrdersTabOpen(this.page);
  final YourOrdersTab page;

  @override
  State<_YourOrdersTabOpen> createState() => _YourOrdersTabState();
}

class _YourOrdersTabState extends State<_YourOrdersTabOpen> {
  YourOrdersTab get _page => widget.page;
  List<PersonOrder>? _orders;
  String? _next;
  int _waiting = 0;
  String? _error;
  bool _more = false;

  @override
  void initState() {
    super.initState();
    _page.shown?.addListener(_shownAgain);
    _load();
  }

  @override
  void dispose() {
    _page.shown?.removeListener(_shownAgain);
    super.dispose();
  }

  void _shownAgain() => unawaited(_refresh());

  /// The first page, from the start (and after "These are mine").
  Future<void> _load() async {
    try {
      final r = await _page.auth.api.myOrders();
      if (!mounted) return;
      setState(() {
        _orders = r.orders;
        _next = r.next is String ? r.next as String : null;
        _waiting = r.waitingCount;
        _error = null;
      });
    } on Object catch (e) {
      if (!mounted) return;
      // Orders already shown stay; the failure is said.
      if (_orders == null) {
        setState(() => _error = sayFailure(e));
      } else {
        showTkToast(context, sayFailure(e), error: true);
      }
    }
  }

  /// Read again, keeping the pages read and the place in them: the first
  /// page's rows take their places, new ones come on top, older pages stay.
  Future<void> _refresh() async {
    final had = _orders;
    if (had == null) return _load();
    try {
      final r = await _page.auth.api.myOrders();
      if (!mounted) return;
      final first = r.orders;
      final fresh = {for (final o in first) _keyOf(o)};
      final last = first.isEmpty ? null : first.last.madeAt;
      // Rows of the older pages: after the first page's last.
      final older = [for (final o in had) if (!fresh.contains(_keyOf(o)) && last != null && !o.madeAt.isAfter(last)) o];
      setState(() {
        _orders = [...first, ...older];
        // More than one page read: the next stays the one after those.
        if (older.isEmpty) _next = r.next is String ? r.next as String : null;
        _waiting = r.waitingCount;
        _error = null;
      });
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
  }

  Future<void> _older() async {
    final next = _next;
    if (next == null || _more) return;
    setState(() => _more = true);
    try {
      final r = await _page.auth.api.myOrders(before: next);
      if (!mounted) return;
      setState(() {
        final seen = {for (final o in _orders ?? const <PersonOrder>[]) _keyOf(o)};
        _orders = [...?_orders, ...r.orders.where((o) => !seen.contains(_keyOf(o)))];
        _next = r.next is String ? r.next as String : null;
      });
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _more = false);
    }
  }

  /// "These are mine" (§13): the orders made with this phone before it was
  /// on the account.
  Future<void> _theseAreMine() async {
    try {
      await _page.auth.api.confirmStorefrontOrders();
      await _load();
      if (mounted) showTkToast(context, 'Done: these orders are on your account now.');
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
  }

  /// An order's page; back from it, only its row is read again, in its
  /// place (the pages read and the scrolling stay).
  Future<void> _open(PersonOrder o) async {
    await tkPush<void>(context, YourOrderPage(auth: _page.auth, order: o, onOpenChat: _page.onOpenChat, now: _page.now));
    if (!mounted || o.earlier == true) return;
    try {
      final d = await _page.auth.api.myOrder(business: o.businessId, reference: o.reference);
      if (!mounted) return;
      setState(() => _orders = [for (final x in _orders ?? const <PersonOrder>[]) _keyOf(x) == _keyOf(o) ? rowOf(d) : x]);
    } on Object {
      // The row stays as it was; the list is read again when shown.
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final orders = _orders;
    final now = _page.now();
    return TkScreen(
      title: 'Orders',
      back: _page.back,
      onRefresh: _refresh,
      children: [
        if (_waiting > 0)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                ExcludeSemantics(child: SizedBox(width: 28, child: Center(child: TkIcon('b-phone', size: 26, stroke: 1.7, duo: true, color: TkLook.of(context).icon)))),
                const SizedBox(width: 16),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Semantics(liveRegion: true, child: Text(waitingWords(_waiting), style: tkText(size: 16.5, weight: 450, lineHeight: 1.35, color: t.text))),
                      const SizedBox(height: 4),
                      Text('Nothing of them shows until you say so.', style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                      const SizedBox(height: 12),
                      TkSmallButton(label: _waiting == 1 ? 'It’s mine' : 'These are mine', primary: true, onPressed: _theseAreMine),
                    ],
                  ),
                ),
              ],
            ),
          ),
        if (_error != null && orders == null) TkErrorBox(_error!),
        if (orders == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading your orders…'),
        if (orders != null && orders.isEmpty)
          const TkEmpty(title: 'No orders yet', line: 'Your orders and bookings with businesses show here.'),
        // What still goes on, then what is over.
        if (orders != null)
          for (final (title, over) in const [('Now', false), ('Before', true)])
            if (orders.any((o) => orderIsOver(o) == over))
              TkSection(
                title: title,
                children: [
                  for (final o in orders)
                    if (orderIsOver(o) == over) _row(o, now),
                ],
              ),
        // Older pages on a tap, drawn as the app's own (TkLoadMore's small
        // button).
        if (_next != null)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 8),
            child: Center(child: TkTextButton(label: _more ? 'Loading…' : 'Show older orders', onTap: _more ? null : _older)),
          ),
      ],
    );
  }

  /// Pay from my wallet on a row (personal-money.md §10.1), where the
  /// server says the person's wallet can pay it: what it asks now; then
  /// the list read again, paid or not.
  Future<void> _payFromWallet(PersonOrder o) async {
    await payFromWallet(context, _page.auth, WalletPays.order(business: o.businessId, reference: o.reference, what: '${orderWord(o.kind, o.bookingType)} ${o.reference} from ${o.business}'), amountKobo: o.dueKobo);
    if (mounted) await _refresh();
  }

  /// "Invoiced as INV-0007" on a row: the sale holding it, in the chat
  /// with the business (as the order's card opens it); the list read
  /// again after.
  Future<void> _openInvoiced(OrderInvoice inv, PersonOrder o, String chat) async {
    await openSaleOf(context, SalesWith.person(_page.auth, chat, business: o.businessId), inv.number, backLabel: 'Back to your orders');
    if (mounted) await _refresh();
  }

  /// An order's row; what is to pay under it and, where the person's wallet
  /// can pay it, "Pay from my wallet" in green words. An
  /// invoiced order is paid through its invoice: no Pay, "Invoiced as
  /// INV-0007" under it instead, opening the sale (grey with no chat to
  /// open it in).
  Widget _row(PersonOrder o, DateTime now) {
    final inv = o.earlier == true ? null : o.invoice;
    final chat = o.chatId;
    final look = TkLook.of(context);
    final due = o.pay && o.earlier != true && inv == null;
    final wallet = due && o.payFromWallet == true;
    const words = 15.0;
    return TkListRow(
      key: ValueKey('order ${o.businessId} ${o.reference}'),
      title: o.business,
      sub: yourOrderLine(o),
      // What was ordered is the line itself: two lines at most, never cut;
      // when, on a line of its own.
      subLines: 2,
      under: Text(listTime(o.madeAt, now), style: tkText(size: 14, lineHeight: 1.35, color: TkTheme.tokens(context).muted)),
      underGap: 0,
      face: BusinessFace(name: o.business, urls: o.photo?.urls, size: 46),
      amountKobo: o.totalKobo,
      status: yourOrderStatus(o.state),
      // States in grey words; the dot and the amount to pay say what to do
      // (the review, 22 December 2026).
      statusTone: CardTone.plain,
      waiting: o.pay,
      semanticsLabel:
          '${orderWord(o.kind, o.bookingType)} ${o.reference} with ${o.business}: ${o.earlier == true ? earlierWords : o.summary}, ${yourOrderStatus(o.state)}, ${naira(o.totalKobo)}${o.pay ? ', ${naira(o.dueKobo)} to pay' : ''}',
      onTap: () => _open(o),
      // Under the words: what is to pay (the row opens the order, its Pay
      // is there), or the invoice it is paid through.
      // With nothing to press to pay it, how it is paid.
      foot: inv == null && !due
          ? (o.earlier == true || (o.payHow ?? '').isEmpty
              ? null
              : Padding(
                  padding: const EdgeInsets.fromLTRB(6, 9, 0, 12),
                  child: Text(o.payHow!, style: tkText(size: 14, lineHeight: 1.35, color: TkTheme.tokens(context).muted)),
                ))
          : Padding(
              padding: const EdgeInsets.fromLTRB(6, 9, 0, 12),
              child: inv != null
                  ? TkInWords(
                      label: 'Invoiced as ${inv.number}',
                      semantics: 'Invoiced as ${inv.number}, ${invoiceWords(inv.status)}',
                      size: words,
                      flush: true,
                      onTap: chat is String ? () => unawaited(_openInvoiced(inv, o, chat)) : null,
                    )
                  : Wrap(
                      crossAxisAlignment: WrapCrossAlignment.center,
                      spacing: 6,
                      runSpacing: 6,
                      children: [
                        ExcludeSemantics(child: Text('${naira(o.dueKobo)} to pay', style: tkText(size: words, weight: 600, lineHeight: 1.35, color: look.orangeInk))),
                        if (wallet) ...[
                          ExcludeSemantics(child: Text('·', style: tkText(size: words, lineHeight: 1.35, color: TkTheme.tokens(context).muted))),
                          TkInWords(
                            label: payFromWalletWords,
                            semantics: 'Pay ${naira(o.dueKobo)} for ${orderWord(o.kind, o.bookingType)} ${o.reference} with ${o.business} from my wallet',
                            size: words,
                            flush: true,
                            onTap: () => _payFromWallet(o),
                          ),
                        ],
                      ],
                    ),
            ),
    );
  }
}

/// An order's state in words, calm (docs/spec/mobile-app-look.md, "Simple
/// pages"): grey when all is well, orange while something is theirs to
/// pay, red for one that did not go ahead.
CardTone calmOrderTone(String state, {bool pay = false}) {
  final tone = doorTone(state);
  if (tone == CardTone.danger) return CardTone.danger;
  return pay ? CardTone.warn : CardTone.plain;
}

/// A delivery's steps, as the rider goes.
List<({String label, String when, bool done})> deliverySteps(DeliveryProgress d) {
  String at(DateTime? x) => x == null ? '' : lagosTime(x.toUtc().toIso8601String());
  return [
    (label: 'Rider coming', when: at(d.acceptedAt), done: d.acceptedAt != null),
    (label: 'Picked up', when: at(d.pickedUpAt), done: d.pickedUpAt != null),
    (label: 'At your door', when: at(d.arrivedAt), done: d.arrivedAt != null),
    (label: 'Delivered', when: at(d.deliveredAt), done: d.deliveredAt != null),
  ];
}

/// One of the person's orders (`GET /v1/me/orders/{business}/{reference}`):
/// from its row, or from a link (its business and reference alone).
class YourOrderPage extends StatelessWidget {
  YourOrderPage({super.key, required this.auth, required PersonOrder this.order, required this.onOpenChat, this.now = DateTime.now})
    : business = order.businessId,
      reference = order.reference;

  /// From a link (/you/orders/{business}/{reference}): the rest is read.
  const YourOrderPage.of({super.key, required this.auth, required this.business, required this.reference, required this.onOpenChat, this.now = DateTime.now}) : order = null;

  final Auth auth;
  final PersonOrder? order;
  final String business;
  final String reference;
  final OpenMyChat onOpenChat;
  final DateTime Function() now;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _YourOrderPageOpen(this));
}

class _YourOrderPageOpen extends StatefulWidget {
  const _YourOrderPageOpen(this.page);
  final YourOrderPage page;

  @override
  State<_YourOrderPageOpen> createState() => _YourOrderPageState();
}

class _YourOrderPageState extends State<_YourOrderPageOpen> with WidgetsBindingObserver {
  YourOrderPage get _page => widget.page;
  PersonOrderDetail? _d;
  String? _error;

  /// Pay's page was opened: read again when the person comes back to the app.
  bool _paying = false;

  PersonOrder? get _row => _d == null ? _page.order : rowOf(_d!);

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    // An earlier order is its row alone: nothing more to read.
    if (_page.order?.earlier != true) _load();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed && _paying && mounted) {
      _paying = false;
      unawaited(_load());
    }
  }

  Future<void> _load() async {
    try {
      final d = await _page.auth.api.myOrder(business: _page.business, reference: _page.reference);
      if (mounted) setState(() => (_d = d, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  /// "Invoiced as INV-0007": the sale holding it, in the chat with the
  /// business; read again after.
  Future<void> _openInvoiced(OrderInvoice inv, String chat) async {
    await openSaleOf(context, SalesWith.person(_page.auth, chat, business: _page.business), inv.number, backLabel: 'Back to the order');
    if (mounted) await _load();
  }

  Future<void> _pay() async {
    if (await payMyOrder(context, _page.auth, business: _page.business, reference: _page.reference)) _paying = true;
  }

  /// Pay from my wallet (personal-money.md §10.1): what it asks now, then
  /// the order read again (paid, or as it stands).
  Future<void> _payFromWallet(PersonOrder o) async {
    await payFromWallet(context, _page.auth, WalletPays.order(business: _page.business, reference: _page.reference, what: '${orderWord(o.kind, o.bookingType)} ${o.reference} from ${o.business}'), amountKobo: o.dueKobo);
    if (mounted) await _load();
  }

  /// Who it is with and when, its total at the end, paid or to pay.
  Widget _who(PersonOrder o) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final earlier = o.earlier == true;
    final paid = _d?.paidKobo ?? 0;
    final due = o.pay && !earlier && o.dueKobo > 0;
    final state = tkText(size: 14, weight: 600, lineHeight: 1.35);
    // To pay, in part or whole; what is paid, in part or whole.
    final said = [
      if (due) (o.dueKobo == o.totalKobo ? 'To pay' : '${naira(o.dueKobo)} to pay', look.orangeInk),
      // Money that went back is not said as paid.
      if (o.state == 'refunded')
        ('Refunded', t.muted)
      else if (paid > 0)
        (paid == o.totalKobo ? 'Paid' : '${naira(paid)} paid', paid >= o.totalKobo && o.state != 'refund_due' ? look.accent : t.muted),
    ];
    final total = naira(o.totalKobo);
    final sum = tkOpenAmount(size: 26, weight: 700, color: t.text);
    // The face and its gap (75) and the page's sides (40) taken off: a name
    // whose longest word is wider still is written smaller, not broken.
    final beside = MediaQuery.sizeOf(context).width - 40 - 75;
    double wide(double size) => tkWordsWide(context, o.business, tkOpenType(o.business, size: size, color: t.text), word: true);
    var size = 22.0;
    while (size > 12 && wide(size) > beside) {
      size -= 1;
    }
    final who = Row(
      children: [
        BusinessFace(name: o.business, urls: o.photo?.urls, size: 60),
        const SizedBox(width: 15),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Semantics(header: true, child: Text(o.business, style: tkOpenType(o.business, size: size, color: t.text))),
              Text(madeWords(o.madeAt, _page.now()), style: tkText(size: 14, lineHeight: 1.45, color: t.muted)),
            ],
          ),
        ),
      ],
    );
    Widget money(bool end) => Column(
      crossAxisAlignment: end ? CrossAxisAlignment.end : CrossAxisAlignment.start,
      children: [
        FittedBox(fit: BoxFit.scaleDown, child: Text(total, maxLines: 1, style: sum)),
        for (final (words, ink) in said) Text(words, textAlign: end ? TextAlign.end : TextAlign.start, style: state.copyWith(color: ink)),
      ],
    );
    // A total too long to sit beside the name goes under it, whole.
    final end = [tkWordsWide(context, total, sum), for (final (words, _) in said) tkWordsWide(context, words, state)].reduce(math.max);
    final under = MediaQuery.textScalerOf(context).scale(10) > 15 || !tkAmountFits(context, total, sum, share: 0.42) || wide(size) > beside - 12 - end;
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
      child: under
          ? Column(crossAxisAlignment: CrossAxisAlignment.start, children: [who, const SizedBox(height: 14), money(false)])
          : Row(
              children: [
                Expanded(child: who),
                const SizedBox(width: 12),
                ConstrainedBox(constraints: BoxConstraints(maxWidth: MediaQuery.sizeOf(context).width * 0.4), child: money(true)),
              ],
            ),
    );
  }

  /// Where it stands (a booking's time), how far its rider has got, and what
  /// can be done: one filled button, Pay when there is something to pay, else
  /// Chat; the rest in words.
  Widget _stands(PersonOrder o) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final d = _d;
    final earlier = o.earlier == true;
    final word = orderWord(o.kind, o.bookingType);
    final booking = o.kind == 'booking';
    final pay = o.pay && !earlier;
    final rider = earlier ? null : d?.delivery;
    String iso(DateTime x) => x.toUtc().toIso8601String();
    final state = yourOrderStatus(o.state);
    // Red only for what did not go ahead (the review, 22 December 2026).
    final ink = calmOrderTone(o.state, pay: pay) == CardTone.danger ? look.redInk : t.text;
    final quiet = tkText(size: 15, lineHeight: 1.4, color: t.muted);
    Widget pad(Widget c) => Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: c);
    Widget heading(String s, double size, Color ink) => pad(Semantics(header: true, child: Text(s, style: tkOpenType(s, size: size, lineHeight: 1.25, color: ink))));
    void chat() => chatAboutOrder(context, _page.auth, _page.onOpenChat, business: _page.business, chat: o.chatId, reference: _page.reference);
    // Sharing goes into a chat with a person (people-chatting §10.1): they
    // see it live only if it is theirs too.
    void share() => shareWithPeople(context, _page.auth, SendPeopleMessageRequestCard(type: 'order', businessId: _page.business, reference: _page.reference), what: '$word ${_page.reference}');
    final starts = booking ? d?.startsAt : null;
    final service = (d?.serviceName ?? o.summary);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SizedBox(height: 8),
        if (starts != null) ...[
          pad(Text(state, style: tkText(size: 14, weight: 500, lineHeight: 1.35, color: identical(ink, t.text) ? look.accent : ink))),
          heading(whenLabel(iso(starts)), 26, t.text),
          pad(Text([if (service.isNotEmpty) service, if (d!.endsAt != null) '${lagosTime(iso(starts))} to ${lagosTime(iso(d.endsAt!))}'].join(' · '), style: quiet)),
        ] else ...[
          heading(state, 22, ink),
          if (booking && o.summary.isNotEmpty) pad(Text(o.summary, style: quiet)),
        ],
        if (rider != null) ...[
          const SizedBox(height: 14),
          pad(TkSteps(steps: deliverySteps(rider))),
          const SizedBox(height: 6),
          // A rider has it: how far they have got, shared into a chat with
          // a person (people-chatting §10.1).
          TkListRow(
            title: rider.line,
            titleLines: 3,
            icon: 'b-bike',
            square: look.blue,
            foot: Padding(
              padding: const EdgeInsets.fromLTRB(6, 9, 0, 4),
              child: TkInWords(
                label: 'Share the delivery',
                semantics: 'Share the delivery of $word ${_page.reference} with someone',
                size: 15,
                flush: true,
                onTap: () => shareWithPeople(context, _page.auth, SendPeopleMessageRequestCard(type: 'delivery', businessId: _page.business, reference: _page.reference), what: 'The delivery of $word ${_page.reference}'),
              ),
            ),
          ),
        ],
        // Invoiced: paid through its invoice (no Pay of its own), the sale
        // holding it opened from here.
        if (d?.invoice case final inv? when !earlier)
          TkListRow(
            title: 'Invoiced as ${inv.number}',
            icon: 'b-receipt',
            square: look.teal,
            status: invoiceWords(inv.status),
            statusTone: doorTone(inv.status),
            onTap: o.chatId is! String ? null : () => unawaited(_openInvoiced(inv, o.chatId! as String)),
          ),
        // Nothing to press to pay it: how it is paid, in place of Pay.
        if (!pay && !earlier && o.invoice == null && (o.payHow ?? '').isNotEmpty) ...[
          const SizedBox(height: 6),
          pad(Text(o.payHow!, style: quiet)),
        ],
        if (earlier) ...[
          const SizedBox(height: 6),
          pad(
            Semantics(
              liveRegion: true,
              child: Text(
                '$earlierWords. It was made with your number before the number was on your account, so only this much of it shows, and it is not paid here. Ask ${o.business} about it in the chat.',
                style: tkText(size: 15.5, lineHeight: 1.45, color: t.text),
              ),
            ),
          ),
        ],
        const SizedBox(height: 16),
        pad(pay ? TkCta(label: 'Pay ${naira(o.dueKobo)}', onTap: _pay) : TkCta(label: 'Chat about this', onTap: chat)),
        // Beside the pay link: from the person's own wallet, where the
        // server says it can.
        if (pay && o.payFromWallet == true)
          Center(child: TkTextButton(label: payFromWalletWords, semantics: 'Pay ${naira(o.dueKobo)} from my wallet', onTap: () => _payFromWallet(o))),
        if (pay) ...[
          SizedBox(height: o.payFromWallet == true ? 6 : 18),
          const TkOpenLine(),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 13),
            child: Wrap(
              alignment: WrapAlignment.spaceBetween,
              spacing: 18,
              runSpacing: 18,
              children: [
                TkInWords(label: 'Chat about this', icon: 'b-chat', worded: true, flush: true, size: 15, onTap: chat),
                TkInWords(label: 'Share with someone', icon: 'b-share', worded: true, flush: true, size: 15, onTap: share),
              ],
            ),
          ),
          const TkOpenLine(),
        ] else if (!earlier)
          Center(child: TkTextButton(label: rider != null ? 'Share the order' : 'Share with someone', semantics: 'Share with someone', onTap: share)),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final o = _row;
    final d = _d;
    final earlier = o?.earlier == true;
    final word = o == null ? 'Order' : orderWord(o.kind, o.bookingType);
    final booking = o?.kind == 'booking';
    return TkScreen(
      title: '$word ${_page.reference}',
      backLabel: 'Back to Orders',
      onRefresh: earlier ? null : _load,
      children: [
        if (o != null)
          _who(o),
        if (o != null) _stands(o),
        if (_error != null) TkErrorBox(_error!),
        if (d == null && _error == null && !earlier) const TkSkeleton(rows: 3, label: 'Loading the order…'),
        if (!earlier && d != null && d.lines.isNotEmpty)
          OrderLines(
            title: 'What you ordered',
            lines: [
              for (final l in d.lines) (name: l.name, n: l.quantity, sub: l.quantity > 1 ? '${naira(l.priceKobo)} each' : '', amount: naira(l.lineKobo), icon: null),
              if ((d.deliveryKobo ?? 0) > 0) (name: 'Delivery', n: null, sub: d.zone ?? '', amount: naira(d.deliveryKobo!), icon: 'b-bike'),
            ],
            total: naira(d.totalKobo),
          ),
        if (!earlier && d != null && (d.fulfilment != null || d.address != null))
          TkSection(
            title: booking ? 'Where' : 'How you get it',
            inset: 56,
            children: [
              if (d.fulfilment != null)
                TkListRow(
                  title: d.fulfilment == 'delivery' ? 'Delivered to you' : 'You pick it up',
                  sub: d.fulfilment == 'delivery' ? (d.zone ?? '') : '',
                  icon: d.fulfilment == 'delivery' ? 'b-bike' : 'b-store',
                  square: d.fulfilment == 'delivery' ? look.blue : look.teal,
                ),
              if (d.address != null)
                TkListRow(
                  title: d.address!.address,
                  sub: d.address!.landmark ?? '',
                  icon: 'b-pin',
                  square: look.orange,
                  semanticsLabel: 'Address: ${d.address!.address}${(d.address!.landmark ?? '').isEmpty ? '' : ', ${d.address!.landmark}'}',
                ),
            ],
          ),
      ],
    );
  }
}
