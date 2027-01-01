// Orders from customers (web StorefrontOrders.tsx, lib/orders.ts): the
// storefront's orders, bookings, questions and call-backs, newest first;
// one order with its payment, a refund, its booking's Move and Cancel, its
// delivery by the business's riders (Dispatch.tsx OrderDelivery,
// ChooseRider), the money matched to it, and its customer. Deliveries
// (Dispatch.tsx StorefrontDeliveries): the riders' deliveries of a day, and
// how orders are offered to them.

import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show InvoiceStorefrontOrderRequest, OpenAppCustomerChatRequest, SalesList, SaveOrderCustomerRequest;
import '../api/transport.dart';
import '../app/openers.dart';
import '../app/auth.dart';
import '../app/links.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/forms.dart' show CloseSoon, TkSwitch, TkSwitchRow, errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/modal.dart';
import '../kit/icon.dart';
import '../kit/open.dart';
import '../kit/page.dart';
import '../kit/polling.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkSavedTick, TkSheet;
import 'pay_sheet.dart' show openPay, PaySheet, nairaTyped, refundPayAction;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'book_sheet.dart' show dayLabel, formatDuration, lagosDay, lagosTime, whenLabel;
import 'bookings_page.dart' show askCancelBooking, canChange, cancelBooking, moveBooking, orderStatus;
import 'stock_page.dart' show feeInput, feeKobo;
import 'riders_page.dart' show openRiders, openRidersPay;
import 'save_after.dart' show saveOrAskName, savedNameFor, savedNow;
import 'trade_orders_page.dart' show TradeOrdersPage, openTradeOrder;
import 'words.dart' show CardTone, Tone, naira;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkWrong, showTkOpenSheet;
import '../kit/open_pages.dart' show TkShowMore;
import '../kit/open_settings.dart' show TkEndWords;
import '../theme/look.dart';
import 'pages_page.dart' show PlacedPages;
import 'groups.dart' show askSure, pickOneOf;
import 'sales.dart' show SalesWith, invoicedWords, openSales;
import 'order_lines.dart' show OrderLines;
import 'order_take.dart' show OrderTakeRow, orderTakeShows;
import 'order_places.dart' show OrderPlaceRow;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};

CardTone _pillTone(Tone t) => switch (t) {
  Tone.ok => CardTone.lime,
  Tone.warn => CardTone.warn,
  Tone.danger => CardTone.danger,
  _ => CardTone.plain,
};

/// A page's actions, calm (docs/spec/mobile-app-look.md, "Simple
/// pages"): the main one filled ([TkCta]), every other in green words
/// ([TkTextButton]) under it.
typedef OrderAct = ({String label, String? semantics, bool primary, VoidCallback? onTap});

Widget orderActions(List<OrderAct> acts) {
  final main = acts.where((a) => a.primary).firstOrNull;
  final rest = [for (final a in acts) if (!identical(a, main)) a];
  return Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      if (main != null)
        Semantics(
          button: true,
          enabled: main.onTap != null,
          label: main.semantics ?? main.label,
          onTap: main.onTap,
          excludeSemantics: true,
          child: TkCta(label: main.label, onTap: main.onTap),
        ),
      if (rest.isNotEmpty)
        Padding(
          padding: EdgeInsets.only(top: main == null ? 0 : 4),
          child: Wrap(
            alignment: main == null ? WrapAlignment.start : WrapAlignment.center,
            spacing: 12,
            children: [for (final a in rest) TkTextButton(label: a.label, semantics: a.semantics, onTap: a.onTap)],
          ),
        ),
    ],
  );
}

/// StorefrontOrders.tsx DecideWhere: where orders and bookings are accepted
/// and declined (the web's Approvals page is, in the app, the approval
/// cards in the conversation with Taskiem).
const decideWhere =
    'Accept or decline on Orders, in your conversation with Taskiem, or in the request Taskiem sends you in WhatsApp or Telegram.';

/// orders.ts ORDER_FILTERS: the list's filter.
const orderFilters = [
  ('open', 'Open'),
  ('all', 'All'),
  ('completed', 'Completed'),
  ('declined', 'Declined'),
  ('expired', 'Expired'),
  ('refund_due', 'Refund due'),
  ('price_changed', 'New prices to confirm'),
  ('cancelled', 'Cancelled'),
  ('no_show', 'No-show'),
  ('refunded', 'Refunded'),
];

/// Shown at first, and with Show more: the most the server lists.
const ordersFirst = 50, ordersMost = 200;

/// orders.ts ordersPath, as the query: "all" asks with no status.
Map<String, String> ordersQuery(String filter, [String front = '', int limit = ordersFirst]) => {
  if (filter != 'all') 'status': filter.isEmpty ? 'open' : filter,
  if (front.isNotEmpty) 'front': front,
  if (limit != ordersFirst) 'limit': '$limit',
};

/// orders.ts isShopOrder: an order for things, wherever the customer made
/// it: the business's page ('order'), a person's own Taskiem ('app') or a
/// message ('chat'). A linked business's ('trade') is asked for by name.
bool isShopOrder(Object? kind) => kind == 'order' || kind == 'app' || kind == 'chat';

/// Whether an order of this kind can go out with a rider
/// (dispatch.ReadyReason's kinds).
bool ridersCarry(Object? kind) => isShopOrder(kind) || kind == 'trade';

/// orders.ts KIND_LABEL.
const kindLabel = {
  'order': 'Order',
  'app': 'Order in the app',
  'chat': 'Order from a chat',
  'enquiry': 'Question',
  'callback': 'Call-back',
  'booking': 'Booking',
  'trade': 'From a linked business',
  'hire': 'Hire',
  'space': 'Space booking',
  'tickets': 'Tickets',
  'class': 'Enrolment',
  'quote': 'Quote',
};

const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// orders.ts relativeAge: "just now", "5 min ago", "2 hours ago",
/// "yesterday", "3 days ago", then the date.
String relativeAge(String iso, DateTime now) {
  final t = DateTime.tryParse(iso);
  if (t == null) return '';
  final s = now.difference(t).inSeconds.clamp(0, 1 << 40);
  if (s < 60) return 'just now';
  final m = s ~/ 60;
  if (m < 60) return '$m min ago';
  final h = m ~/ 60;
  if (h < 24) return h == 1 ? '1 hour ago' : '$h hours ago';
  final d = h ~/ 24;
  if (d == 1) return 'yesterday';
  if (d < 7) return '$d days ago';
  final l = t.toUtc().add(const Duration(hours: 1));
  return '${l.day} ${_months[l.month - 1]} ${l.year}';
}

/// orders.ts timeLeft: "in 5 min", "in 3 hours", or "now" once past.
String timeLeft(String iso, DateTime now) {
  final t = DateTime.tryParse(iso);
  if (t == null) return '';
  final m = t.difference(now).inMinutes;
  if (m <= 0) return 'now';
  if (m < 60) return 'in $m min';
  final h = m ~/ 60;
  if (h < 48) return h == 1 ? 'in 1 hour' : 'in $h hours';
  // Further off: in days, then the date (never "in 639957 hours").
  final d = h ~/ 24;
  if (d < 14) return 'in $d days';
  final l = t.toUtc().add(const Duration(hours: 1));
  return 'on ${l.day} ${_months[l.month - 1]} ${l.year}';
}

/// orders.ts itemsSummary and orderWhat: the basket, or a booking's
/// service and time.
/// A basket line that is (part of) a package of a form that sells
/// (docs/spec/forms-that-sell.md §5.2): "Package of 2 for ₦45,000", as the
/// web's Orders says it; '' for an ordinary line.
String packageLine(Map<String, dynamic> l) {
  final qty = _int(l['package_qty']);
  if (qty <= 0) return '';
  return 'Package of $qty for ${naira(_int(l['package_kobo']))}';
}

/// orders.ts lineExtras: a line's choices and the buyer's note, as the
/// order shows them under its name ("Large, Plantain · Note: no pepper";
/// shopping plan P7); '' for neither.
String lineExtras(Map<String, dynamic> l) {
  final choices = [
    for (final o in _maps(l['options']))
      if (_str(o['choice']).isNotEmpty) _str(o['choice']),
  ].join(', ');
  return [choices, if (_str(l['note']).isNotEmpty) 'Note: ${_str(l['note'])}'].where((x) => x.isNotEmpty).join(' · ');
}

String orderWhat(Map<String, dynamic> o) {
  if (o['kind'] == 'booking') {
    return [_str(o['service_name']), if (_str(o['starts_at']).isNotEmpty) whenLabel(_str(o['starts_at']))].where((x) => x.isNotEmpty).join(' · ');
  }
  final days = hireDays(o);
  return [
    for (final l in _maps(o['basket']))
      if (_str(l['name']).isNotEmpty)
        o['kind'] == 'space' ? '${l['name']}, ${_spaceTime(l)}' : '${lineCount(o, l)} × ${l['name']}${lineExtras(l).isEmpty ? '' : ' (${lineExtras(l)})'}',
    if (days > 0) daysWords(days),
  ].join(', ');
}

/// orders.ts hireDays: the days a hire is for; 0 for any other order.
int hireDays(Map<String, dynamic> o) {
  final from = DateTime.tryParse(_str(o['starts_at'])), to = DateTime.tryParse(_str(o['ends_at']));
  if (o['kind'] != 'hire' || from == null || to == null) return 0;
  final n = (to.difference(from).inHours / 24).round();
  return n < 1 ? 1 : n;
}

String daysWords(int n) => n == 1 ? '1 day' : '$n days';

/// How many of a line: a hire's as many as are held at once, not times its
/// days (orders.ts lineWords).
int lineCount(Map<String, dynamic> o, Map<String, dynamic> l) {
  final n = (l['quantity'] as num?)?.toInt() ?? 1, days = hireDays(o);
  return days > 1 && n >= days ? n ~/ days : n;
}

/// A space's line is time: "2 days", "3 hours".
String _spaceTime(Map<String, dynamic> l) {
  final n = (l['quantity'] as num?)?.toInt() ?? 1;
  return l['unit'] == 'day' ? daysWords(n) : (n == 1 ? '1 hour' : '$n hours');
}

/// orders.ts orderTotal: a booking without a price is paid on the day.
String orderTotal(Map<String, dynamic> o) {
  if (o['kind'] == 'booking') return _int(o['total_kobo']) > 0 ? naira(_int(o['total_kobo'])) : 'Price on the day';
  return isShopOrder(o['kind']) || (o['kind'] == 'trade' && _int(o['total_kobo']) > 0) ? naira(_int(o['total_kobo'])) : '—';
}

/// orders.ts priceChangeLine.
String priceChangeLine(Map<String, dynamic>? pc) {
  if (pc == null) return '';
  final gone = ((pc['gone'] as List?) ?? const []).whereType<String>().toList();
  return 'New total ${naira(_int(pc['total_kobo']))}.${gone.isEmpty ? '' : ' No longer offered: ${gone.join(', ')}.'}';
}

/// orders.ts paymentSummary: how the customer pays, and whether they have.
String paymentSummary(Map<String, dynamic> o) {
  final part = partPaid(o);
  // A deposit paid is not the whole of it: what is left is said.
  final paid = part.isNotEmpty
      ? part
      : _str(o['paid_at']).isNotEmpty
      ? 'paid'
      : 'not paid';
  final payment = _str(o['payment']);
  // A linked business's order to be paid now (Order.trade_pay).
  switch (o['trade_pay']) {
    case null || '':
      break;
    case 'to_pay':
      return 'Pays before you prepare it · not paid';
    case 'refunded':
      return 'Paid, and refunded';
    default:
      return 'Pays before you prepare it · paid';
  }
  if (o['kind'] == 'booking') {
    if (payment == 'none') return paid == 'paid' ? 'Pays at the appointment · paid' : 'Pays at the appointment';
    final when = payment == 'at_order' ? 'Pays when booking' : 'Pays after you confirm';
    final deposit = _int(o['deposit_kobo']) > 0 ? ' · deposit ${naira(_int(o['deposit_kobo']))}' : '';
    return '$when$deposit · $paid';
  }
  if (isShopOrder(o['kind']) && payment == 'on_delivery') return 'Pays at the door · $paid';
  if (!isShopOrder(o['kind']) || payment == 'none') {
    if (paid != 'paid') return part.isNotEmpty ? part : (o['kind'] == 'trade' ? 'Not paid yet' : 'No online payment');
    return o['paid_by'] == 'cash' ? 'Paid in cash' : 'Paid';
  }
  return '${payment == 'at_order' ? 'Pays when ordering' : 'Pays after you accept'} · $paid';
}

/// orders.ts partPaid: an order paid in part: "₦5,000 paid, ₦2,500 still to
/// pay"; empty when nothing is paid yet, or all of it is.
String partPaid(Map<String, dynamic> o) {
  final paid = _int(o['paid_kobo']);
  final left = _int(o['total_kobo']) + _int(o['extra_kobo']) - paid;
  return paid > 0 && left > 0 ? '${naira(paid)} paid, ${naira(left)} still to pay' : '';
}

/// [paymentSummary] in a list, where the state is at the row's end: "Paid",
/// or how they will.
String payShort(Map<String, dynamic> o) {
  if (_str(o['trade_pay']).isNotEmpty) return const {'to_pay': 'Not paid yet', 'refunded': 'Refunded'}[o['trade_pay']] ?? 'Paid';
  if (_str(o['paid_at']).isEmpty) return paymentSummary(o).replaceFirst(' · not paid', '');
  final part = partPaid(o);
  return part.isEmpty ? 'Paid' : part;
}

/// orders.ts refundWaits: an order whose refund waits for someone here. A
/// linked business's goes back from the wallet by itself, so only one short
/// of money, or sent by hand, does.
bool refundWaits(Map<String, dynamic> o) => o['status'] == 'refund_due' && const {'', 'refund_short', 'refund_by_hand'}.contains(_str(o['trade_pay']));

/// orders.ts tradeRefundLine: never through Paystack, and never marked here
/// (the order's own page does).
String tradeRefundLine(int kobo, String pay) => switch (pay) {
  'refund_short' => '${naira(kobo)} goes back to them by itself once your wallet has enough.',
  'refund_by_hand' => 'Send ${naira(kobo)} back to them yourself, then mark it sent on the order’s own page.',
  _ => '${naira(kobo)} is on its way back to them from your wallet.',
};

/// orders.ts refundLine.
String refundLine(int kobo, String? paidBy) {
  final how = switch (paidBy) {
    'cash' => 'They paid in cash, so give it back or send it to their bank, then mark it refunded.',
    'transfer' => 'They paid by bank transfer, so send it back from your bank, then mark it refunded.',
    'other' => 'They did not pay by card here, so send it back yourself, then mark it refunded.',
    _ => 'Refund it here through Paystack, or refund it yourself in Paystack.',
  };
  return '${naira(kobo)} is due back to the customer. $how';
}

/// A phone number to read: a Nigerian 0803… in fours and threes
/// ("0803 412 7821"), +234… as the chat says it; anything else as it is.
String groupedPhone(String p) {
  final local = RegExp(r'^(0\d{3})(\d{3})(\d{4})$').firstMatch(p);
  if (local != null) return '${local[1]} ${local[2]} ${local[3]}';
  final intl = RegExp(r'^\+234(\d{3})(\d{3})(\d{4})$').firstMatch(p);
  return intl == null ? p : '+234 ${intl[1]} ${intl[2]} ${intl[3]}';
}

/// orders.ts isMasked: the server's masked form ("A•••", "•••4567").
bool isMasked(String? v) => v != null && v.contains('•••');

/// orders.ts whatsappLink: international digits, a Nigerian 0803… as
/// 234803…; none for a masked number.
String? whatsappLink(String? phone) {
  if (phone == null || phone.isEmpty || isMasked(phone)) return null;
  var d = phone.replaceAll(RegExp(r'\D'), '');
  if (d.length == 11 && d.startsWith('0')) d = '234${d.substring(1)}';
  return d.length >= 8 ? 'https://wa.me/$d' : null;
}

/// invoices.ts howMatchedOrder.
String howMatchedOrder(String how, String by) => switch (how) {
  'exact' => 'Paid through the order’s checkout page',
  'suggested' => by.isNotEmpty ? 'Suggested, confirmed by $by' : 'Suggested, then confirmed',
  'suggested_auto' => 'Matched automatically',
  'manual' => 'Matched by hand',
  _ => how.replaceAll('_', ' '),
};

// --- deliveries (lib/dispatch.ts) ---

/// dispatch.ts DELIVERY_STATUS: a delivery's state, with its tone.
({String label, Tone tone}) deliveryStatus(String s) => switch (s) {
  'offered' => (label: 'Offered', tone: Tone.warn),
  'declined' => (label: 'Said they can’t', tone: Tone.muted),
  'passed' => (label: 'No answer', tone: Tone.muted),
  'withdrawn' => (label: 'Offer taken back', tone: Tone.muted),
  'accepted' => (label: 'Accepted', tone: Tone.info),
  'picked_up' => (label: 'On the way', tone: Tone.info),
  'arrived' => (label: 'At the door', tone: Tone.info),
  'delivered' => (label: 'Delivered', tone: Tone.ok),
  'released' => (label: 'Taken back', tone: Tone.muted),
  'failed' => (label: 'Could not deliver', tone: Tone.danger),
  _ => (label: s.replaceAll('_', ' '), tone: Tone.muted),
};

/// Whether a rider holds the delivery now.
bool isHeld(Map<String, dynamic> d) => const {'accepted', 'picked_up', 'arrived'}.contains(d['status']);

/// dispatch.ts currentDelivery: the one the order's rider holds or made,
/// else the live offer.
Map<String, dynamic>? currentDelivery(List<Map<String, dynamic>> list) =>
    list.where((d) => isHeld(d) || d['status'] == 'delivered').firstOrNull ?? list.where((d) => d['status'] == 'offered').firstOrNull;

/// dispatch.ts deliverySteps: the steps so far, with their Lagos times.
List<({String label, String at})> deliveryStepsOf(Map<String, dynamic> d) {
  final how = _str(d['paid_how']);
  final fee = _str(d['fee_paid']);
  final steps = [
    ('Offered to ${_str(d['rider'])}', d['offered_at']),
    ('Accepted', d['accepted_at']),
    ('Picked up', d['picked_up_at']),
    ('At the door', d['arrived_at']),
    (how == 'cash' ? 'Delivered, paid in cash' : (how == 'transfer' ? 'Delivered, paid by transfer at the door' : 'Delivered'), d['delivered_at']),
    (
      fee == 'cash'
          ? 'Confirmed, fee paid in cash'
          : fee == 'bank'
          ? 'Confirmed, fee paid to the rider’s bank'
          : fee == 'owed'
          ? 'Confirmed, fee taken off the cash they owed'
          : fee == 'pending'
          ? 'Confirmed, fee on its way'
          : 'Confirmed, fee not paid yet',
      d['confirmed_at'],
    ),
    ('Taken back', d['released_at']),
  ];
  return [
    for (final (label, at) in steps)
      if (at is String && at.isNotEmpty) (label: label, at: lagosTime(at)),
  ];
}

/// dispatch.ts deliverySub: rider, area, fee and what is late.
String deliverySub(Map<String, dynamic> d) => [
  _str(d['rider']),
  if (_str(d['zone']).isNotEmpty) _str(d['zone']),
  if (_int(d['fee_kobo']) > 0) 'fee ${naira(_int(d['fee_kobo']))}',
  if (d['late'] == 'pickup') 'not picked up in time',
  if (d['late'] == 'arrival') 'not arrived in time',
  if (_int(d['rating']) > 0) 'rated ${d['rating']} of 5',
].join(' · ');

/// A day for Deliveries, from a calendar ("2026-11-10"); tests answer.
Future<String?> Function(BuildContext context, String today) pickDeliveryDay = (context, today) async {
  final now = DateTime.parse('${today}T12:00:00');
  final d = await showDatePicker(context: context, initialDate: now, firstDate: now.subtract(const Duration(days: 365)), lastDate: now.add(const Duration(days: 30)));
  return d == null ? null : '${d.year}-${'${d.month}'.padLeft(2, '0')}-${'${d.day}'.padLeft(2, '0')}';
};

/// What the rider said by voice about a delivery (V6, docs/spec/voice.md
/// §33): `said` on the delivery, else on the answer; each its words, when,
/// the step, who said it and how (`channel`), who was told (`told`), and
/// when the rider said it was wrong. The business never plays a rider's
/// recording: it is the rider's business's.
List<Map<String, dynamic>> riderSaid(Map<String, dynamic>? delivery, Map<String, dynamic>? answer) {
  final own = _maps(delivery?['said']);
  return own.isNotEmpty ? own : _maps(answer?['said']);
}

/// The delivery's step now was said by voice. "Delivered" said with the
/// cash is a line of step `cash` (or `delivered: true`): it is the
/// delivery's delivered.
bool saidByVoice(Map<String, dynamic> d, List<Map<String, dynamic>> said) {
  final now = _str(d['status']);
  return said.any((x) {
    final step = _str(x['step']);
    return step == now || (now == 'delivered' && (step == 'cash' || x['delivered'] == true));
  });
}

/// dispatch.ts offerOutcome: the words after an offer.
String offerOutcome(Map<String, dynamic> o) => switch (o['status']) {
  'offered' => 'Offered to ${_str(o['rider']).isEmpty ? 'a rider' : o['rider']}. They have a few minutes to accept.',
  'held' => '${_str(o['rider']).isEmpty ? 'A rider' : o['rider']} has it already.',
  'asked_owner' => 'You were asked in chat who takes it.',
  'no_rider' => 'No free rider covers this area now. You were told in chat.',
  _ => 'Done',
};

/// Riders are not available on this Taskiem (text messages not set up).
bool _dispatchOff(Object e) => e is ApiError && e.status == 409;

void _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Opens Orders: every order, booking, question and call-back.
void openStorefrontOrders(BuildContext context, Auth auth) => _push(context, StorefrontOrdersPage(auth: auth));

/// Opens one order from a customer on its own screen.
void openStorefrontOrder(BuildContext context, Auth auth, String reference) => _push(context, StorefrontOrderPage(auth: auth, reference: reference));

/// What was just changed, in words, said once.
class _Notice extends StatelessWidget {
  const _Notice(this.words);
  final String words;

  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    child: Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 4),
      child: Text(words, style: tkText(size: 15, weight: 600, lineHeight: 1.4, color: TkLook.of(context).accent)),
    ),
  );
}

/// StorefrontOrders: the storefront's orders, newest first; a filter by
/// status and by front; the list refreshes itself.
class StorefrontOrdersPage extends StatefulWidget {
  const StorefrontOrdersPage({super.key, required this.auth, this.now});
  final Auth auth;
  final DateTime Function()? now;

  @override
  State<StorefrontOrdersPage> createState() => _StorefrontOrdersPageState();
}

class _StorefrontOrdersPageState extends State<StorefrontOrdersPage> with Polling {
  // Null: not read yet; empty and _none: this Taskiem takes none.
  List<Map<String, dynamic>>? _orders;
  bool _none = false;
  String? _error;
  String _status = 'open';
  String _front = '';
  List<Map<String, dynamic>> _fronts = const [];
  Map<String, dynamic>? _sf;
  bool _trade = false;
  int _asked = 0;

  Auth get _auth => widget.auth;
  DateTime get _now => (widget.now ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _load();
    _side();
    // useLiveRefresh: read again while it is open (ages count on too).
    startPolling(const Duration(seconds: 30), _load);
  }

  Future<void> _side() async {
    try {
      final f = (await _auth.transport.send('GET', '/v1/storefront/fronts') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _fronts = _maps(f['fronts']));
    } on Object {
      // One front: nothing to choose.
    }
    try {
      final s = (await _auth.transport.send('GET', '/v1/storefront') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _sf = s);
    } on Object {
      // No storefront: the empty list says so.
    }
    try {
      final r = (await _auth.transport.send('GET', '/v1/trade-orders') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _trade = _maps(r['orders']).isNotEmpty);
    } on Object {
      // None.
    }
  }

  /// The newest fifty, then as many as the server lists (Show more).
  int _limit = ordersFirst;

  Future<void> _load() async {
    final asked = ++_asked;
    try {
      final r = (await _auth.transport.send('GET', '/v1/storefront/orders', query: ordersQuery(_status, _front, _limit)) as Map).cast<String, dynamic>();
      if (mounted && asked == _asked) setState(() => (_orders = _maps(r['orders']), _none = false, _error = null));
    } on ApiError catch (e) {
      if (!mounted || asked != _asked) return;
      setState(() => e.status == 404 ? (_orders = const [], _none = true, _error = null) : _error = e.message);
    } on Object catch (e) {
      if (mounted && asked == _asked) setState(() => _error = errorWords(e));
    }
  }

  void _filter({String? status, String? front}) {
    setState(() {
      _status = status ?? _status;
      _front = front ?? _front;
      _orders = null;
    });
    _load();
  }

  String? _frontName(String id) => _fronts.length > 1 ? _fronts.where((f) => f['id'] == id).map((f) => _str(f['name'])).firstOrNull : null;

  // The open look (docs/spec/mobile-app-look.md, "The last pages").
  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final orders = _orders;
    final now = _now;
    final share = _sf != null && _int(_sf!['published_version']) > 0 ? _str(_sf!['preview_url']) : '';
    return TkPageScreen(
      title: 'Orders',
      description: 'Orders, bookings, questions and call-back requests from your storefront, newest first. The list refreshes itself.\n\n$decideWhere',
      onRefresh: _load,
      under: TkChips<String>(label: 'Show', chips: orderFilters, on: _status, onPick: (pick) => pick == _status ? null : _filter(status: pick)),
      action: _fronts.length > 1
          ? TkInWords(
              label: _front.isEmpty ? 'Every front' : (_frontName(_front) ?? 'Every front'),
              semantics: 'From: ${_front.isEmpty ? 'Every front' : (_frontName(_front) ?? 'Every front')}',
              size: 16,
              caret: true,
              onTap: () async {
                final pick = await pickOneOf(
                  context,
                  title: 'From',
                  value: _front,
                  open: true,
                  choices: [('', 'Every front', ''), for (final f in _fronts) (_str(f['id']), _str(f['name']), '')],
                );
                if (pick != null && pick != _front) _filter(front: pick);
              },
            )
          : null,
      children: [
        if (_trade)
          TkPanel(
            inset: 56,
            children: [
              TkListRow(
                title: 'Orders from linked businesses',
                sub: 'What is theirs alone',
                icon: 'b-store',
                iconColor: TkLook.of(context).accent,
                onTap: () => openTradeOrders(context, _auth),
              ),
            ],
          ),
        if (_error != null) TkErrorBox(_error!),
        if (orders == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading orders…'),
        if (orders != null && _none) const TkEmpty(mark: 'b-bag', ring: true, title: 'This Taskiem does not take storefront orders yet'),
        if (orders != null && !_none && orders.isEmpty)
          TkEmpty(
            mark: 'b-bag',
            ring: true,
            title: _status == 'open' || _status == 'all' ? 'No orders yet' : 'Nothing with this status',
            line: _status == 'open' || _status == 'all'
                ? (share.isNotEmpty
                      ? 'Share your page: ${share.replaceFirst(RegExp(r'^https?://'), '')}'
                      : 'Publish your storefront and switch on its forms to take orders.')
                : null,
          ),
        if (orders != null && orders.isNotEmpty)
          TkPanel(
            children: [
              for (final o in orders)
                () {
                  final c = _map(o['customer']);
                  final st = orderStatus(_str(o['status']));
                  final what = orderWhat(o);
                  final front = _frontName(_str(o['front_id']));
                  final extra = [
                    payShort(o),
                    if (o['status'] == 'awaiting_payment' && _str(o['expires_at']).isNotEmpty) 'Expires ${timeLeft(_str(o['expires_at']), now)}',
                    if (o['status'] == 'price_changed' && o['price_change'] != null) priceChangeLine(_map(o['price_change'])),
                    if (_str(o['note']).isNotEmpty) _str(o['note']),
                  ];
                  return TkListRow(
                    title: [_str(c['name']), _str(c['phone'])].firstWhere((x) => x.isNotEmpty, orElse: () => 'A customer'),
                    semanticsLabel: '${kindLabel[o['kind']] ?? o['kind']}${front != null ? ', $front' : ''}',
                    // A question or a call back asked for: its own icon.
                    icon: ridersCarry(o['kind']) || o['kind'] == 'booking' || o['status'] == 'refund_due' ? null : (o['kind'] == 'callback' ? 'b-phone' : 'b-chat'),
                    // As drawn (21 December 2026): who, then what and how it
                    // is paid and when; the phone and the order's code are on
                    // its own page, not crammed in the line.
                    sub: [
                      if (what.isNotEmpty) what,
                      [...extra.where((x) => x.isNotEmpty), relativeAge(_str(o['created_at']), now)].join(' · '),
                    ].join('\n'),
                    subLines: 5,
                    amount: _int(o['total_kobo']) > 0 && (isShopOrder(o['kind']) || o['kind'] == 'booking' || o['kind'] == 'trade') ? null : (orderTotal(o).isEmpty ? null : orderTotal(o)),
                    amountKobo: _int(o['total_kobo']) > 0 && (isShopOrder(o['kind']) || o['kind'] == 'booking' || o['kind'] == 'trade') ? _int(o['total_kobo']) : null,
                    status: st.label,
                    statusTone: _pillTone(st.tone),
                    // StorefrontOrders.tsx WAITING: the dot.
                    waiting: const {'received', 'awaiting_payment', 'price_changed'}.contains(o['status']) || refundWaits(o),
                    onTap: () async {
                      await Navigator.of(context).push(
                        TkRoute<void>(
                          pageBuilder: (_, _, _) => StorefrontOrderPage(auth: _auth, reference: _str(o['reference']), now: widget.now, backLabel: 'Back to Orders'),
                        ),
                      );
                      await _load();
                    },
                  );
                }(),
            ],
          ),
        if (orders != null && _limit < ordersMost && orders.length >= _limit)
          TkShowMore(
            semantics: 'Show more orders',
            onTap: () {
              setState(() => _limit = ordersMost);
              unawaited(_load());
            },
          ),
        if (orders != null && orders.length >= ordersMost) const TkQuiet('The newest $ordersMost are shown. Choose what to show above to find an older one.'),
        PlacedPages(auth: _auth, areas: const ['orders', 'storefront'], backLabel: 'Back to Orders'),
      ],
    );
  }
}

/// Opens Orders from linked businesses (the trade orders' list).
void openTradeOrders(BuildContext context, Auth auth) => _push(context, TradeOrdersPage(auth: auth));

/// StorefrontOrder: one order, its customer's details for those who may
/// see them.
class StorefrontOrderPage extends StatelessWidget {
  const StorefrontOrderPage({super.key, required this.auth, required this.reference, this.now, this.backLabel = 'Back', this.placeId = ''});
  final Auth auth;
  final String reference;

  /// The place it is at, as the Orders tab's row said, until the order's
  /// own `place_id` is read (an older server has none): Move to another
  /// place leaves it out of the choice.
  final String placeId;
  final DateTime Function()? now;

  /// Where Back goes, said: the list's "Back to Orders", or just Back from
  /// a card or a chat.
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md, "One order"; the founder,
  // 24 December 2026): no cards; who and how much first.
  @override
  Widget build(BuildContext context) => TkOpen(child: _StorefrontOrder(this));
}

class _StorefrontOrder extends StatefulWidget {
  const _StorefrontOrder(this.page);
  final StorefrontOrderPage page;

  @override
  State<_StorefrontOrder> createState() => _StorefrontOrderState();
}

/// The orders whose new customer was saved in this session, by who is
/// signed in (and their session): the offer does not come back on reopening.
final _customersSaved = Expando<Set<String>>();

class _StorefrontOrderState extends State<_StorefrontOrder> with Polling {
  Map<String, dynamic>? _view;

  /// The customer saved from here: the offer turned into "Saved as @name".
  String? _savedAs;
  String? _error;
  Map<String, dynamic>? _revealed;
  String _changed = '';

  /// The order's delivery, and who has it now (for the ⋯ menu).
  final _delivery = GlobalKey<OrderDeliveryState>();
  String? _holder;
  bool _busy = false;
  String? _actError;

  StorefrontOrderPage get _page => widget.page;
  Auth get _auth => _page.auth;
  String get _ref => Uri.encodeComponent(_page.reference);
  DateTime get _now => (_page.now ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 30), _load);
  }

  int _asked = 0;

  /// The order's delivery reads again with it.
  int _loads = 0;

  /// The customer's sales, found by this order (a customer with no thread,
  /// one on Telegram, too): its row under them, and whether the server
  /// would invoice this order (Invoice this order, in ⋯).
  SalesList? _sales;
  bool _invoiceable = false;

  /// Its invoice made and not sent yet (a send that failed): the same ⋯
  /// row sends it (Send invoice).
  bool _unsent = false;

  SalesWith get _salesWith => SalesWith.doc(_auth, 'order:${_page.reference}');

  Future<void> _readSales() async {
    if (!(_auth.can('storefront.manage|order.handle') && _auth.can('invoice.read'))) return;
    try {
      final list = await _salesWith.list(q: _page.reference);
      final sale = list.sales.where((s) => s.kind == 'order' && s.references.firstOrNull == _page.reference).firstOrNull;
      var may = false, unsent = false;
      // An order of no invoice, not cancelled, with something left: the
      // sale's page says whether it may be invoiced (not a linked
      // business's), or its invoice made and not sent yet sent, for
      // whoever manages invoices.
      if (sale != null && sale.references.length == 1 && sale.state != 'cancelled' && sale.leftKobo > 0 && _auth.can('invoice.manage')) {
        final a = (await _salesWith.sale(sale.id)).actions;
        unsent = a.send != null && a.invoiceOrder == null;
        may = a.invoiceOrder != null || unsent;
      }
      if (mounted) setState(() => (_sales = list, _invoiceable = may, _unsent = unsent));
    } on Object {
      // No sales row: the page is the same without it.
    }
  }

  /// Invoice this order: asked first, made and sent (409 said as it is);
  /// one made and not sent yet is sent (the same call). Not sent, the
  /// server's words, and the ⋯ row stays as Send invoice.
  Future<void> _invoice() async {
    final yes = _unsent
        ? await askSure(context, title: 'Send the invoice of order ${_page.reference}?', body: 'It was made but not sent to the customer.', ok: 'Send invoice', icon: 'b-receipt')
        : await askSure(context, title: 'Invoice order ${_page.reference}?', body: 'An invoice of what is left to pay, sent to the customer.', ok: 'Send the invoice', icon: 'b-receipt');
    if (!yes || !mounted) return;
    setState(() => (_busy = true, _actError = null));
    try {
      final r = await _auth.api.invoiceStorefrontOrder(body: const InvoiceStorefrontOrderRequest(), reference: _page.reference);
      if (mounted) showTkToast(context, invoicedWords(r), error: !r.sent);
      if (mounted) setState(() => (_invoiceable = !r.sent, _unsent = !r.sent));
      unawaited(_readSales());
    } on ApiError catch (e) {
      if (mounted) showTkToast(context, e.message, error: true);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _load() async {
    // Only the newest read is shown: a slow poll does not undo an action's.
    final asked = ++_asked;
    try {
      final r = (await _auth.transport.send('GET', '/v1/storefront/orders/$_ref') as Map).cast<String, dynamic>();
      if (mounted && asked == _asked && _view == null) unawaited(_readSales());
      if (mounted && asked == _asked) setState(() => (_view = r, _error = null, _loads++));
    } on Object catch (e) {
      if (mounted && asked == _asked) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _run(Future<void> Function() f, String done) async {
    setState(() => (_busy = true, _actError = null));
    try {
      await f();
      if (mounted && done.isNotEmpty) showTkToast(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) setState(() => _actError = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  /// Write to them in the app: their conversation with the business,
  /// opened (made if there is none yet).
  Future<void> _writeInApp() async {
    setState(() => (_busy = true, _actError = null));
    try {
      final chat = await _auth.api.openAppCustomerChat(body: OpenAppCustomerChatRequest(reference: _page.reference));
      if (!mounted) return;
      setState(() => _busy = false);
      final open = Openers.customer;
      if (open == null) {
        showTkToast(context, 'Their conversation is in your chats, under Customers.');
      } else {
        open(context, chat.id);
      }
    } on Object catch (e) {
      if (mounted) setState(() => (_actError = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final o = _view == null ? null : _map(_view!['order']);
    return TkPageScreen(
      title: '${o == null || isShopOrder(o['kind']) ? 'Order' : (kindLabel[o['kind']] ?? 'Order')} ${_page.reference}',
      titleSize: 22,
      backLabel: _page.backLabel,
      onRefresh: _load,
      // Where it is decided: under the head's About, not a paragraph at
      // the page's foot (21 December 2026).
      description: decideWhere,
      // What else can be done to it, in the head's one ⋯ with About.
      menu: [
        if (_invoiceable) (_unsent ? 'Send invoice' : 'Invoice this order', () => unawaited(_invoice())),
        if (_holder != null) ('Take it back from $_holder', _takeBack),
        if (_holder case final rider? when _also('delivered_for_rider')) ('Mark delivered for $rider', () => unawaited(_deliveredFor(rider))),
      ],
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (o == null && _error == null) Text('Loading the order…', style: tkHint(t)),
        if (o != null) ..._order(t, o),
      ],
    );
  }

  /// What it needs now and what else can be done, as its card in the
  /// Taskiem chat asks.
  Map<String, dynamic> get _needs => _map(_view?['needs']);
  bool _also(String what) => (_needs['also'] as List? ?? const []).contains(what);

  /// Ready, out with the business, or delivered: POST /v1/orders/batch.
  Future<void> _step(String action, String said) => _run(() async {
    final a = await _auth.transport.send('POST', '/v1/orders/batch', body: {'action': action, 'references': [_page.reference], 'key': _stepKey.of({'action': action})});
    _stepKey.done();
    final not = a is Map ? _maps(a['not_moved']).firstOrNull : null;
    if (not != null) throw ApiError(409, {'error': _str(not['why'])});
  }, said);
  final _stepKey = RequestKey(prefix: 'order');

  Future<void> _deliveredFor(String rider) async {
    final sure = await askSure(
      context,
      title: 'Mark ${_page.reference} delivered for $rider?',
      body: 'Only when it reached the customer. They are told, and the order is done.',
      ok: 'It’s delivered',
      cancel: 'Not yet',
      face: rider,
      icon: 'b-bike',
    );
    if (sure && mounted) await _step('done', '${_page.reference} is delivered');
  }

  /// The one step the business itself takes now (a rider is given it
  /// under Delivery), and the other way.
  List<OrderAct> _steps() {
    final ref = _page.reference;
    void Function()? act(String action, String said) => _busy ? null : () => unawaited(_step(action, said));
    final self = act('deliver_self', 'You have $ref. The customer is told it’s on the way');
    return switch (_needs['next']) {
      'ready' => [(label: 'It’s ready', semantics: null, primary: true, onTap: act('ready', '$ref is ready. The customer is told'))],
      'collected' => [(label: 'They’ve collected it', semantics: null, primary: true, onTap: act('done', '$ref is collected'))],
      'delivered' => [(label: 'I’ve delivered it', semantics: null, primary: true, onTap: act('done', '$ref is delivered'))],
      'deliver_self' => [
        (label: 'I’ll deliver it myself', semantics: null, primary: true, onTap: self),
        if (_also('add_rider')) (label: 'Add a rider', semantics: null, primary: false, onTap: () => openRiders(context, _auth)),
      ],
      _ => [if (_also('deliver_self')) (label: 'I’ll deliver it myself', semantics: null, primary: false, onTap: self)],
    };
  }

  /// ⋯: take it back from its rider.
  void _takeBack() {
    final rider = _holder;
    if (rider != null) unawaited(_delivery.currentState?.takeBack(rider));
  }

  List<Widget> _order(TkTokens t, Map<String, dynamic> o) {
    final kind = _str(o['kind']);
    final status = _str(o['status']);
    final booking = kind == 'booking';
    final c = _map(o['customer']);
    final basket = _maps(o['basket']);
    final look = TkLook.of(context);
    final asked = _map(_view?['asked']);
    final details = <Widget>[
      // What a quote asks for, to those who may price it.
      if (_str(asked['details']).isNotEmpty) TkListRow(title: 'What they need', sub: _str(asked['details']), subLines: 20, icon: 'b-note', square: look.violet),
      if (_str(asked['needed_by']).isNotEmpty) TkListRow(title: 'Needed by', sub: _str(asked['needed_by']), icon: 'b-clock', square: look.orange),
      if (asked.isNotEmpty && status == 'received')
        TkListRow(
          title: 'Your price',
          sub: 'Not sent yet. In your chat with Taskiem, type quote ${_page.reference} and the price, such as quote ${_page.reference} 45000',
          subLines: 6,
          icon: 'b-cash',
          square: look.lime,
        ),
      // Whole, however long: it is what to do.
      if (_str(o['note']).isNotEmpty) TkListRow(title: 'Note', sub: _str(o['note']), subLines: 20, icon: 'b-note', square: look.violet),
      // The top says Not paid; here, when it is paid.
      // And where there is no total for it to stand under (tickets, a
      // class), how it was paid.
      if (!booking && ((_str(o['paid_at']).isEmpty && status != 'refund_due') || orderTotal(o) == '—'))
        TkListRow(title: 'Payment', sub: _paid(o).paid ? _paid(o).words : paymentSummary(o), subLines: 2, icon: 'b-cash', square: look.lime),
      if (_str(o['fulfilment']).isNotEmpty)
        TkListRow(
          title: 'Fulfilment',
          sub: '${_str(o['fulfilment'])[0].toUpperCase()}${_str(o['fulfilment']).substring(1)}',
          icon: 'b-truck',
          square: look.blue,
        ),
      if (status == 'awaiting_payment' && _str(o['expires_at']).isNotEmpty)
        TkListRow(title: 'Payment expires', sub: whenLabel(_str(o['expires_at'])), icon: 'b-clock', square: look.orange),
      // When it came, where no steps say it.
      if (!booking && !(isShopOrder(kind) && _flowing.contains(status)) && _str(o['created_at']).isNotEmpty)
        TkListRow(title: 'Ordered', sub: whenLabel(_str(o['created_at'])), icon: 'b-clock', square: look.blue),
      if (_str(o['decided_at']).isNotEmpty)
        TkListRow(
          title: 'Decided',
          sub: '${whenLabel(_str(o['decided_at']))}${_str(o['decided_by']).isNotEmpty ? ' by ${o['decided_by']}' : ''}',
          icon: const {'declined', 'refund_due', 'refunded'}.contains(status) ? 'b-x' : 'b-check',
          square: const {'declined', 'refund_due', 'refunded'}.contains(status) ? look.red : look.lime,
        ),
      // The run's own page is the web's: here, whether it started.
      TkListRow(title: 'Workflow', icon: 'b-bolt', square: look.teal, status: _str(o['run_id']).isNotEmpty ? 'Started' : 'Not started yet'),
    ];
    final handles = _auth.can('storefront.manage|order.handle');
    final name = _str((_revealed ?? c)['name']);
    // What else there is of them: their sales, their chat, saving them.
    final them = <Widget>[
      ?_salesRow(),
      // Made in the Taskiem app: the customer's own conversation with you.
      if (o['in_app'] == true && handles)
        TkListRow(
          title: 'Write to them in the app',
          sub: 'Their chat with you in the Taskiem app',
          icon: 'b-chat',
          square: look.teal,
          onTap: _busy ? null : _writeInApp,
        ),
      ?_saveCustomer(c, kind),
    ];
    return [
      _customer(t, c, o),
      _top(t, o),
      if (_actError != null) TkErrorBox(_actError!),
      // I'm on it (docs/spec/busy-day.md, "Taking"), while it is open.
      if (orderTakeShows(o) && handles) OrderTakeRow(auth: _auth, reference: _page.reference, order: o),
      // Handed to another place (phase 7), while it is open, with two or
      // more places.
      if (orderTakeShows(o) && _str(o['kind']) != 'booking' && handles)
        OrderPlaceRow(auth: _auth, reference: _page.reference, placeId: _str(o['place_id']).isNotEmpty ? _str(o['place_id']) : _page.placeId, onMoved: () => unawaited(_load())),
      if (basket.isNotEmpty && !booking) _items(o, basket),
      ?_money(t),
      if (them.isNotEmpty) TkSection(title: name.isEmpty || isMasked(name) ? 'The customer' : name, inset: 56, children: them),
      TkSection(title: booking ? 'About this booking' : 'About this order', inset: 56, children: details),
      ?_cancelOrder(o),
    ];
  }

  /// What they ordered, a line each: its drawing, what and how many, its
  /// money; the delivery; the total large.
  Widget _items(Map<String, dynamic> o, List<Map<String, dynamic>> basket) {
    final zone = _str(o['zone']);
    return OrderLines(
      title: 'What they ordered',
      lines: [
        for (final l in basket)
          (
            name: _str(l['name']),
            n: o['kind'] == 'space' ? null : switch (lineCount(o, l)) { 1 => null, final n => n },
            // A package of a form that sells (forms that sell §5.2): its
            // price is the package's, not each one's.
            sub: [if (o['kind'] == 'space') _spaceTime(l), if (hireDays(o) > 0) daysWords(hireDays(o)), lineExtras(l), packageLine(l)].where((x) => x.isNotEmpty).join(' · '),
            amount: l['line_kobo'] != null ? naira(_int(l['line_kobo'])) : '',
            icon: null,
          ),
        // With a fee and no area picked, the fee still shows: the lines add
        // up to the total.
        if (zone.isNotEmpty || _int(o['delivery_kobo']) > 0) (name: zone.isEmpty ? 'Delivery' : 'Delivery to $zone', n: null, sub: '', amount: naira(_int(o['delivery_kobo'])), icon: 'b-bike'),
      ],
      total: naira(_int(o['total_kobo'])),
    );
  }

  /// Cancel order, last on the page so it is never pressed by mistake: an
  /// order taken that can no longer be fulfilled (no way for the customer
  /// to pay, out of stock): cancelled, the customer told, never left stuck
  /// waiting. Not once a rider has it, or was offered it: taken back first.
  Widget? _cancelOrder(Map<String, dynamic> o) {
    if (o['kind'] == 'booking' || o['kind'] == 'trade' || _holder != null || !_auth.can('storefront.manage|order.handle')) return null;
    // A ticket or a class place is the customer's at once: never to accept,
    // so cancelled while it is new too.
    final atOnce = o['status'] == 'received' && const {'tickets', 'class'}.contains(o['kind']);
    if (!atOnce && !const {'accepted', 'awaiting_payment', 'paid', 'price_changed'}.contains(_str(o['status']))) return null;
    return Center(
      child: TkTextButton(
        label: 'Cancel order',
        semantics: 'Cancel order ${_page.reference}',
        danger: true,
        onTap: _busy
            ? null
            : () async {
                if (!await askSure(
                  context,
                  title: 'Cancel order ${_page.reference}?',
                  body: 'The customer is told. If they paid, the money is due back to them, refunded from the order.',
                  ok: 'Cancel order',
                  danger: true,
                  face: _str(_map(o['customer'])['name']),
                  icon: 'b-bag',
                  sum: _int(o['total_kobo']) > 0 ? ('Order total', naira(_int(o['total_kobo']))) : null,
                  cancel: 'Keep it',
                )) {
                  return;
                }
                await _run(() => _auth.transport.send('POST', '/v1/storefront/orders/${_page.reference}/cancel', body: const {}), 'Cancelled. The customer is told');
              },
      ),
    );
  }

  /// The customer's sales with the business ("Sales to Vedhub"), from
  /// this order: a customer with no thread has them here.
  Widget? _salesRow() {
    final l = _sales;
    if (l == null || l.totals.sales == 0) return null;
    final n = l.totals.sales;
    return TkListRow(
      title: l.title,
      titleLines: 2,
      sub: '$n ${n == 1 ? 'sale' : 'sales'} · ${naira(l.totals.soldKobo)}',
      icon: 'b-bag',
      square: TkLook.of(context).teal,
      onTap: () => unawaited(openSales(context, _salesWith, backLabel: 'Back to order ${_page.reference}')),
    );
  }

  String get _savedKey => '${_auth.session}/${_page.reference}';

  /// A new customer's first order (saved objects S3): "Save Ngozi for
  /// next time", saved with one tap among the business's saved people, for
  /// whoever may manage them; then "Saved as @ngozi". Never for a repeat
  /// customer, a linked business's order, or once saved in this session.
  Widget? _saveCustomer(Map<String, dynamic> shown, String kind) {
    final look = TkLook.of(context);
    final saved = _savedAs;
    if (saved != null) {
      return TkListRow(title: 'Saved as @$saved', titleLines: 2, sub: 'Among your saved people, for next time', subLines: 2, icon: 'b-check', square: look.lime, chevron: false);
    }
    // Saving them keeps their phone, email and address: for whoever may see
    // them (pii.reveal) as well as handle orders and manage saved things.
    final may = _auth.can('storefront.manage|order.handle') && _auth.can('saved.manage') && _auth.can('pii.reveal');
    if (_view?['customer_orders'] != 1 || ((_view?['customer_saved'] as String?) ?? '').isNotEmpty || kind == 'trade' || !may || (_customersSaved[_auth]?.contains(_savedKey) ?? false)) return null;
    final c = _revealed ?? shown;
    final name = _str(c['name']);
    if (name.isEmpty) return null;
    // A masked name ("N•••") gives no name: the server makes it from theirs.
    final known = !isMasked(name);
    final at = known ? savedNameFor(name) : '';
    final title = known ? 'Save $name for next time' : 'Save this customer for next time';
    return TkListRow(
      title: title,
      titleLines: 2,
      sub: at.isNotEmpty ? 'As @$at, with their phone, email and address' : 'Among your saved people, with their phone, email and address',
      subLines: 3,
      icon: 'b-person',
      square: look.violet,
      semanticsLabel: title,
      onTap: _busy ? null : () => _saveTheCustomer(at),
    );
  }

  Future<void> _saveTheCustomer(String name) async {
    setState(() => (_busy = true, _actError = null));
    try {
      final x = await saveOrAskName(
        context,
        name: name,
        save: (n) async => (await _auth.api.saveOrderCustomer(reference: _page.reference, body: SaveOrderCustomerRequest(name: n))).saved,
      );
      if (x != null && mounted) {
        (_customersSaved[_auth] ??= {}).add(_savedKey);
        savedNow();
        setState(() => _savedAs = x.name);
        showTkToast(context, 'Saved as @${x.name}');
      }
    } on ApiError catch (e) {
      if (mounted) _saveRefused(e);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  /// The server would not save them: saved already (said as saved), or
  /// nothing to save here (the offer goes, with its words); else a toast
  /// and the offer stays.
  void _saveRefused(ApiError e) {
    final code = e.status == 409 ? e.body['code'] : null;
    final was = (e.body['saved_as'] as String?) ?? '';
    if (code == 'saved_already' && was.isNotEmpty) {
      (_customersSaved[_auth] ??= {}).add(_savedKey);
      setState(() => _savedAs = was);
      showTkToast(context, 'Saved as @$was');
    } else if (const {'not_a_customer', 'nothing_to_save', 'saved_already'}.contains(code)) {
      (_customersSaved[_auth] ??= {}).add(_savedKey);
      setState(() {});
      showTkToast(context, e.message, error: true);
    } else {
      showTkToast(context, errorWords(e), error: true);
    }
  }

  /// How it was paid, or will be, in a word or two: beside the total,
  /// green once paid; not paid, the whole of it is About this order's
  /// Payment.
  ({String words, bool paid}) _paid(Map<String, dynamic> o) {
    final trade = _str(o['trade_pay']);
    if (trade == 'to_pay') return (words: 'Not paid yet', paid: false);
    final paid = trade.isNotEmpty || _str(o['paid_at']).isNotEmpty || _str(o['status']) == 'refund_due';
    if (!paid) {
      return (
        words: switch (o['payment']) {
          'on_delivery' => 'Pays at the door',
          'none' => 'No online payment',
          _ => 'Not paid',
        },
        paid: false,
      );
    }
    // Its deposit paid, the rest still to come.
    final part = _str(o['status']) == 'refund_due' ? '' : partPaid(o);
    if (part.isNotEmpty) return (words: part, paid: false);
    return (
      words: switch (o['paid_by']) {
        'card' => 'Paid by card',
        'transfer' => 'Paid by transfer',
        _ => 'Paid',
      },
      paid: true,
    );
  }

  /// Where an order's steps are shown: on its way, or done.
  static const _flowing = {'received', 'awaiting_payment', 'paid', 'accepted', 'dispatched', 'on_the_way', 'arrived', 'completed'};

  /// Where it stands (a booking's time): its stage, when, how far it has
  /// gone, and what to do now: its rider, a refund, Move or Cancel.
  Widget _top(TkTokens t, Map<String, dynamic> o) {
    final look = TkLook.of(context);
    final now = _now;
    final kind = _str(o['kind']);
    final status = _str(o['status']);
    final booking = kind == 'booking';
    final st = orderStatus(status);
    final starts = _str(o['starts_at']);
    final refundKobo = o['refund_due_kobo'] != null ? _int(o['refund_due_kobo']) : _int(o['deposit_kobo']) > 0 ? _int(o['deposit_kobo']) : _int(o['total_kobo']);
    final paidBy = o['paid_by'] as String?;
    final trade = _str(o['trade_pay']);
    final card = paidBy == null || paidBy.isEmpty || paidBy == 'card';
    final delivery = o['fulfilment'] == 'delivery';
    final manage = _auth.can('storefront.manage');
    // Amber waits, red is owed back; else as the page's other headings.
    final ink = switch (status) {
      'received' || 'awaiting_payment' || 'price_changed' => look.orangeInk,
      'refund_due' => refundWaits(o) ? look.redInk : t.text,
      _ => t.text,
    };
    var title = st.label;
    var titleInk = ink;
    // A booking that holds its time says its day over the time.
    var over = booking ? st.label : '';
    final decided = _str(o['decided_at']);
    final refused = const {'declined', 'refund_due', 'refunded'}.contains(status);
    final flowing = _flowing.contains(status);
    final ordered = 'ordered ${relativeAge(_str(o['created_at']), now)}';
    // At the end: when payment expires, when it was declined, or how long
    // ago it was ordered (its time is on the first step, or here).
    var trailing = status == 'awaiting_payment' && _str(o['expires_at']).isNotEmpty
        ? 'expires ${timeLeft(_str(o['expires_at']), now)}'
        : flowing
        ? ordered
        : decided.isNotEmpty
        ? '${refused ? 'declined' : 'accepted'} ${lagosTime(decided)}'
        : ordered;
    // The rest of when, under it, where the steps do not say it.
    final line = status == 'refund_due' && trade.isNotEmpty
        ? tradeRefundLine(refundKobo, trade)
        : status == 'refund_due'
        ? (manage ? 'The customer is owed ${naira(refundKobo)} back.' : refundLine(refundKobo, paidBy))
        : trailing == ordered
        ? ''
        : '${ordered[0].toUpperCase()}${ordered.substring(1)}';
    if (booking) {
      trailing = starts.isEmpty ? st.label : (timeLeft(starts, now) == 'now' ? whenLabel(starts) : timeLeft(starts, now));
      titleInk = t.text;
      if (starts.isNotEmpty) {
        final day = lagosDay(starts);
        final today = lagosDay(now.toUtc().toIso8601String());
        final tomorrow = lagosDay(now.toUtc().add(const Duration(days: 1)).toIso8601String());
        if (canChange(o)) over = day == today ? 'Today' : (day == tomorrow ? 'Tomorrow' : dayLabel(day));
        title = '${dayLabel(day).split(' ').first} ${lagosTime(starts)}';
      } else {
        title = 'No time';
      }
    }
    // Paid after it was accepted, or waiting for that payment: accepted.
    final accepted = const {'accepted', 'paid', 'dispatched', 'on_the_way', 'arrived', 'completed'}.contains(status) || (status == 'awaiting_payment' && decided.isNotEmpty);
    final out = const {'dispatched', 'on_the_way', 'arrived', 'completed'}.contains(status);
    String at(String k) => _str(o[k]).isEmpty ? '' : lagosTime(_str(o[k]));
    final refund = <OrderAct>[
      if (trade.isNotEmpty)
        (label: 'Open the order', semantics: null, primary: true, onTap: () => openTradeOrder(context, _auth, _str(o['reference'])))
      else ...[
      if (card)
        (
          label: 'Refund through Paystack',
          semantics: null,
          primary: true,
          onTap: _busy
              ? null
              : () async {
                  if (!await askSure(
                    context,
                    title: 'Refund the customer now?',
                    body: 'It comes from your Paystack balance.',
                    ok: 'Refund now',
                    cancel: 'Not now',
                    icon: 'b-refund',
                    sum: ('Refund', naira(refundKobo)),
                  )) {
                    return;
                  }
                  await _run(() => _auth.transport.send('POST', '/v1/storefront/orders/$_ref/refund', body: const {}), 'Refunded');
                },
        ),
      // Pay on a refund (H7): the Pay sheet filled in with the amount and
      // "a refund", to the customer's account; then Mark refunded.
      if (!card && _auth.can('money.pay') && ((_auth.me?.roles as List?)?.contains('owner') ?? false))
        (
          label: 'Pay it back',
          semantics: null,
          primary: true,
          onTap: _busy
              ? null
              : () => unawaited(
                  openPay<void>(context, (_) => PaySheet(
                      auth: _auth,
                      action: refundPayAction('${o['reference']}'),
                      initial: {'amount': nairaTyped(refundKobo), 'for': 'a refund'},
                      from: 'tools',
                      orderReference: '${o['reference']}',
                    ),
                  ),
                ),
        ),
      (
        label: 'Mark refunded',
        semantics: null,
        primary: !card && !_auth.can('money.pay'),
        onTap: _busy
            ? null
            : () async {
                if (!await askSure(
                  context,
                  title: 'Mark ${o['reference']} refunded?',
                  body: 'Only once you have sent the money back to the customer. They will be told.',
                  ok: 'Mark refunded',
                  cancel: 'Not yet',
                  icon: 'b-refund',
                  sum: ('Sent back', naira(refundKobo)),
                )) {
                  return;
                }
                await _run(() => _auth.transport.send('POST', '/v1/storefront/orders/$_ref/refunded', body: const {}), 'Marked refunded');
              },
      ),
      ],
    ];
    final sub = tkText(size: 15, lineHeight: 1.4, color: t.muted);
    Widget pad(Widget c) => Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: c);
    final large = MediaQuery.textScalerOf(context).scale(10) > 15;
    final head = Semantics(header: true, child: Text(title, style: tkOpenType(title, size: booking ? 26 : 22, lineHeight: 1.25, color: titleInk)));
    final when = Text(trailing, style: tkText(size: 14, lineHeight: 1.35, color: t.muted));
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: booking ? 'The booking' : 'The order',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const SizedBox(height: 8),
          if (over.isNotEmpty) pad(Text(over, style: tkText(size: 14, weight: 500, lineHeight: 1.35, color: canChange(o) ? look.accent : t.muted))),
          pad(
            // Under a long one (Waiting for the customer to confirm…).
            large || title.length > 24
                ? Column(crossAxisAlignment: CrossAxisAlignment.start, children: [head, when])
                : Row(
                    crossAxisAlignment: CrossAxisAlignment.baseline,
                    textBaseline: TextBaseline.alphabetic,
                    children: [Expanded(child: head), const SizedBox(width: 12), when],
                  ),
          ),
          if (booking) ...[
            pad(
              Text(
                [
                  _str(o['service_name']).isEmpty ? 'Booking' : _str(o['service_name']),
                  if (starts.isNotEmpty && _str(o['ends_at']).isNotEmpty)
                    '${formatDuration(DateTime.parse(_str(o['ends_at'])).difference(DateTime.parse(starts)).inMinutes)}, to ${lagosTime(_str(o['ends_at']))}',
                ].join(' · '),
                style: sub,
              ),
            ),
            const SizedBox(height: 10),
            // Its price and its state as rows.
            TkListRow(
              title: paymentSummary(o),
              titleLines: 2,
              icon: 'b-cash',
              square: look.lime,
              chevron: false,
              amount: _int(o['total_kobo']) > 0 ? null : orderTotal(o),
              amountKobo: _int(o['total_kobo']) > 0 ? _int(o['total_kobo']) : null,
            ),
            TkListRow(
              title: 'Booked ${whenLabel(_str(o['created_at']))}',
              titleLines: 2,
              icon: 'b-clock',
              square: look.blue,
              chevron: false,
              status: st.label,
              statusTone: _pillTone(st.tone),
            ),
          ] else if (line.isNotEmpty)
            pad(Text(line, style: sub)),
          if (status == 'price_changed' && o['price_change'] != null) ...[
            const SizedBox(height: 8),
            pad(Text(priceChangeLine(_map(o['price_change'])), style: tkText(size: 16, weight: 600, lineHeight: 1.4, color: t.text))),
            pad(Text('The customer is asked to agree to the new total before the order goes on.', style: sub)),
          ],
          if (isShopOrder(kind) && flowing) ...[
            const SizedBox(height: 14),
            pad(
              TkSteps(
                steps: [
                  (label: 'Ordered', when: at('created_at'), done: true),
                  (label: 'Accepted', when: accepted ? at('decided_at') : '', done: accepted),
                  if (delivery) (label: 'With rider', when: '', done: out),
                  (label: delivery ? 'Delivered' : 'Done', when: '', done: status == 'completed'),
                ],
              ),
            ),
          ],
          // Refunds are the owner's (storefront.manage, api/server.go).
          if (status == 'refund_due' && manage) ...[
            const SizedBox(height: 14),
            // The one filled: the first that pays it back, else Mark refunded.
            pad(orderActions([
              for (final (i, a) in refund.indexed)
                (label: a.label, semantics: a.semantics, primary: a.primary && refund.indexWhere((x) => x.primary) == i, onTap: a.onTap),
            ])),
          ],
          if (booking && canChange(o)) ...[
            const SizedBox(height: 12),
            if (_changed.isNotEmpty) Padding(padding: const EdgeInsets.only(bottom: 10), child: _Notice(_changed)),
            pad(orderActions([
              (
                label: 'Move',
                semantics: 'Move ${o['service_name'] ?? 'booking'} ${o['reference']}',
                primary: true,
                onTap: _busy
                    ? null
                    : () async {
                        final said = await moveBooking(context, _auth, o);
                        if (said == null || !mounted) return;
                        setState(() => _changed = said);
                        await _load();
                      },
              ),
              (
                label: 'Cancel',
                semantics: 'Cancel ${o['service_name'] ?? 'booking'} ${o['reference']}',
                primary: false,
                onTap: _busy
                    ? null
                    : () async {
                        if (!await askCancelBooking(context, o) || !mounted) return;
                        await _run(() async {
                          final said = await cancelBooking(_auth, o);
                          if (mounted) setState(() => _changed = said);
                        }, 'Booking cancelled');
                      },
              ),
            ])),
          ],
          if (kind == 'trade') ...[
            const SizedBox(height: 14),
            TkListRow(
              title: 'From ${_str(_map(o['customer'])['name']).isEmpty ? 'a linked business' : _map(o['customer'])['name']}',
              titleLines: 2,
              sub: 'Its items, a change and what was delivered are on the linked order',
              subLines: 3,
              icon: 'b-people',
              square: look.violet,
              merge: false,
              trailing: TkInWords(label: 'Open', size: 15, semantics: 'Open the linked order', onTap: () => openTradeOrder(context, _auth, _str(o['reference']))),
            ),
          ],
          // No rider for an order that will not go out.
          if (ridersCarry(kind) && delivery && !const {'refund_due', 'refunded', 'declined', 'cancelled', 'expired', 'no_show'}.contains(status))
            OrderDelivery(
              key: _delivery,
              onHolder: (r) {
                if (mounted && r != _holder) setState(() => _holder = r);
              },
              auth: _auth,
              reference: _page.reference,
              onChanged: _load,
              reads: _loads,
              manage: _auth.can('storefront.manage'),
              self: _needs['self'] == true,
              mayOffer: _needs['next'] != 'deliver_self',
            ),
          if (_steps() case final steps when steps.isNotEmpty) ...[const SizedBox(height: 14), pad(orderActions(steps))],
        ],
      ),
    );
  }

  /// The customer, first on the page: their face and name, how to reach
  /// them, and the order's total with how it is paid at the end; under it
  /// their address and Call, WhatsApp, Map, Email once their details are
  /// shown, else Show.
  Widget _customer(TkTokens t, Map<String, dynamic> shown, Map<String, dynamic> o) {
    final look = TkLook.of(context);
    final c = _revealed ?? shown;
    final phone = _str(c['phone']);
    final email = _str(c['email']);
    final address = _str(c['address']);
    final wa = whatsappLink(phone);
    final pin = _str(c['pin']);
    final name = _str(c['name']).isEmpty ? 'Customer' : _str(c['name']);
    final hidden = _revealed == null && [phone, email, name].any(isMasked);
    final line = tkText(size: 14, lineHeight: 1.45, color: t.muted);
    final sub = hidden ? 'Details hidden' : (phone.isNotEmpty ? groupedPhone(phone) : (address.isEmpty && email.isNotEmpty ? email : (address.isEmpty ? 'No details given' : '')));
    final reveals = hidden && _auth.can('pii.reveal');
    void show() => _run(() async {
      final r = (await _auth.transport.send('GET', '/v1/storefront/orders/$_ref', query: {'reveal': 'true'}) as Map).cast<String, dynamic>();
      if (mounted) setState(() => _revealed = _map(_map(r['order'])['customer']));
    }, '');
    // The face and its gap (75) and the page's sides (40) taken off: a name
    // whose longest word is wider still is written smaller, not broken.
    final beside = MediaQuery.sizeOf(context).width - 40 - 75;
    final longest = tkWordsWide(context, name, tkOpenType(name, size: 24, color: t.text), word: true);
    var nameSize = 24.0;
    while (nameSize > 12 && tkWordsWide(context, name, tkOpenType(name, size: nameSize, color: t.text), word: true) > beside) {
      nameSize -= 1;
    }
    final nameStyle = tkOpenType(name, size: nameSize, color: t.text);
    Widget who = Row(
      children: [
        TkFace(tkInitials(name), size: 60, colors: tkFaceFor(name)),
        const SizedBox(width: 15),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Semantics(header: true, child: Text(name, style: nameStyle)),
              Wrap(
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  if (sub.isNotEmpty) Text(reveals ? '$sub ·' : sub, style: line),
                  if (reveals) TkInWords(label: 'Show', semantics: 'Show customer’s details. It is recorded in the audit log', onTap: _busy ? null : show),
                ],
              ),
            ],
          ),
        ),
      ],
    );
    // Hidden, a press anywhere on them shows them: Show is a small word.
    if (reveals) who = GestureDetector(behavior: HitTestBehavior.opaque, excludeFromSemantics: true, onTap: _busy ? null : show, child: who);
    final paid = _paid(o);
    // A booking's price is with its time, under it; one with no total
    // (a linked business's) says none.
    final money = o['kind'] == 'booking' || orderTotal(o) == '—'
        ? null
        : (bool end) => Column(
            crossAxisAlignment: end ? CrossAxisAlignment.end : CrossAxisAlignment.start,
            children: [
              FittedBox(
                fit: BoxFit.scaleDown,
                child: isShopOrder(o['kind'])
                    ? TkCountUp(_int(o['total_kobo']), style: tkOpenAmount(size: 26, weight: 700, color: t.text))
                    : Text(orderTotal(o), maxLines: 1, style: tkOpenAmount(size: 26, weight: 700, color: t.text)),
              ),
              Text(paid.words, textAlign: end ? TextAlign.end : TextAlign.start, style: tkText(size: 14, weight: 600, lineHeight: 1.35, color: paid.paid ? look.accent : t.muted)),
            ],
          );
    final large = MediaQuery.textScalerOf(context).scale(10) > 15;
    final wide = MediaQuery.sizeOf(context).width;
    // A total too long to sit beside the name goes under it, whole; so does
    // any that would break the name's longest word (the face takes 75).
    final sum = tkOpenAmount(size: 26, weight: 700, color: t.text);
    final end = math.max(tkWordsWide(context, orderTotal(o), sum), tkWordsWide(context, paid.words, tkText(size: 14, weight: 600)));
    final under = large || !tkAmountFits(context, orderTotal(o), sum, share: 0.42) || longest > beside - 12 - end;
    final acts = <(String, String, String, VoidCallback)>[
      if (phone.isNotEmpty && !isMasked(phone)) ('b-phone', 'Call', 'Call $phone', () => openOrSay(context, () => callPhone(phone), 'That number could not be called.')),
      if (wa != null) ('b-chat', 'WhatsApp', 'WhatsApp', () => openOrSay(context, () => openOutside(Uri.parse(wa)), 'WhatsApp could not be opened.')),
      if (pin.startsWith('https://')) ('b-pin', 'Map', 'Open the map', () => openOrSay(context, () => openOutside(Uri.parse(pin)), 'The map could not be opened.')),
      if (email.isNotEmpty && !isMasked(email)) ('b-mail', 'Email', email, () => openOrSay(context, () => mailTo(email), 'Your mail app could not be opened.')),
    ];
    final facts = [
      if (!hidden && address.isNotEmpty) address,
      // Given, though hidden: said so as the server masks it.
      if (isMasked(email) && phone.isNotEmpty) 'Email: $email',
      for (final (k, v) in [
        ('Landmark', _str(c['landmark'])),
        if (!pin.startsWith('https://')) ('Location', pin),
        ('Message', _str(c['message'])),
        ('Best time', _str(c['best_time'])),
      ])
        if (v.isNotEmpty) '$k: $v',
      if (hidden && !_auth.can('pii.reveal')) 'The customer’s details are hidden. Someone who may see personal data can show them.',
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SizedBox(height: 6),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: money == null || under
              ? Column(crossAxisAlignment: CrossAxisAlignment.start, children: [who, if (money != null) ...[const SizedBox(height: 14), money(false)]])
              : Row(
                  children: [
                    Expanded(child: who),
                    const SizedBox(width: 12),
                    ConstrainedBox(constraints: BoxConstraints(maxWidth: wide * 0.38), child: money(true)),
                  ],
                ),
        ),
        if (facts.isNotEmpty) ...[
          const SizedBox(height: 12),
          for (final f in facts) Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: Text(f, style: line)),
        ],
        if (acts.isNotEmpty) ...[
          const SizedBox(height: 18),
          const TkOpenLine(),
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 8),
            child: Row(
              children: [
                for (final (icon, label, said, tap) in acts)
                  Expanded(
                    child: Semantics(
                      button: true,
                      label: said,
                      excludeSemantics: true,
                      onTap: tap,
                      child: TkPress(
                        onTap: tap,
                        scale: 0.95,
                        child: Padding(
                          padding: const EdgeInsets.symmetric(vertical: 8),
                          child: Column(
                            children: [
                              TkIcon(icon, size: 27, stroke: 1.7, duo: true, color: look.icon),
                              const SizedBox(height: 7),
                              Text(label, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 13, weight: 500, color: t.text)),
                            ],
                          ),
                        ),
                      ),
                    ),
                  ),
              ],
            ),
          ),
          const TkOpenLine(),
        ],
      ],
    );
  }

  /// OrderMoney: the money matched to an order, each with how; a wrong
  /// match undone while the order has not gone on.
  Widget? _money(TkTokens t) {
    final rows = [
      for (final p in _maps(_view?['payments']))
        if (_str(p['undoes']).isEmpty) (p: p, undone: _str(p['undone_by']).isNotEmpty),
    ];
    if (rows.isEmpty) return null;
    final manage = _auth.can('invoice.manage');
    final look = TkLook.of(context);
    return TkSection(
      title: 'Money',
      inset: 56,
      children: [
        for (final r in rows)
          TkListRow(
            title: howMatchedOrder(_str(r.p['how']), _str(r.p['by_name'])),
            titleLines: 2,
            sub: [whenLabel(_str(r.p['created_at'])), ...((r.p['reasons'] as List?) ?? const []).whereType<String>()].join(' · '),
            subLines: 3,
            icon: r.undone ? 'b-refund' : 'b-check',
            square: look.lime,
            chevron: false,
            amountKobo: _int(r.p['amount_kobo']),
            status: r.undone ? 'Undone' : null,
            foot: !(manage && !r.undone && r.p['undoable'] == true)
                ? null
                : TkTextButton(
                    label: 'Undo the match',
                    onTap: _busy
                        ? null
                        : () async {
                            if (!await askSure(
                              context,
                              title: 'Undo this match?',
                              body: 'The order goes back to unpaid, and the money waits to be matched again.',
                              ok: 'Undo the match',
                              cancel: 'Keep it',
                              danger: true,
                              icon: 'undo',
                            )) {
                              return;
                            }
                            await _run(
                              () => _auth.transport.send('POST', '/v1/money/order-payments/${Uri.encodeComponent(_str(r.p['id']))}/undo', body: const {}),
                              'Match undone',
                            );
                          },
                  ),
          ),
      ],
    );
  }
}

extension on String {
  String ifEmpty(String other) => isEmpty ? other : this;
}

/// OrderDelivery: an order's delivery on its page: who has it and how far
/// it got, with Offer, Choose the rider, Confirm the fee and Take it back.
/// Nothing with riders off.
class OrderDelivery extends StatefulWidget {
  const OrderDelivery({super.key, required this.auth, required this.reference, required this.onChanged, this.reads = 0, this.manage = true, this.onHolder, this.self = false, this.mayOffer = true});
  final Auth auth;
  final String reference;
  final Future<void> Function() onChanged;

  /// Changes each time the order's page reads the order again: the
  /// delivery is read again with it (the web's useLiveRefresh).
  final int reads;

  /// May confirm the rider's fee (storefront.manage).
  final bool manage;

  /// The business is delivering it itself.
  final bool self;

  /// There are riders to offer it to.
  final bool mayOffer;

  /// Told who has it, or was offered it (null: nobody), each time it is
  /// read: the page's ⋯ offers Take it back from them.
  final void Function(String? rider)? onHolder;

  @override
  State<OrderDelivery> createState() => OrderDeliveryState();
}

class OrderDeliveryState extends State<OrderDelivery> {
  Map<String, dynamic>? _v;
  String? _error;
  bool _off = false;
  String _said = '';
  bool _busy = false;
  bool _earlier = false;

  String get _ref => Uri.encodeComponent(widget.reference);
  Transport get _t => widget.auth.transport;

  int _asked = 0;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(OrderDelivery oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.reads != widget.reads) _load();
  }

  Future<void> _load() async {
    final asked = ++_asked;
    try {
      final r = (await _t.send('GET', '/v1/storefront/orders/$_ref/deliveries') as Map).cast<String, dynamic>();
      if (mounted && asked == _asked) {
        setState(() => (_v = r, _error = null));
        final cur = currentDelivery(_maps(r['deliveries']));
        widget.onHolder?.call(cur != null && (isHeld(cur) || cur['status'] == 'offered') ? _str(cur['rider']) : null);
      }
    } on Object catch (e) {
      if (mounted && asked == _asked) setState(() => _dispatchOff(e) ? _off = true : _error = errorWords(e));
    }
  }

  Future<void> _run(Future<void> Function() f, String done) async {
    setState(() => (_busy = true, _error = null));
    try {
      await f();
      if (mounted && done.isNotEmpty) showTkToast(context, done);
      await _load();
      await widget.onChanged();
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _offer([String? rider]) => _run(() async {
    final out = (await _t.send('POST', '/v1/storefront/orders/$_ref/offer', body: {'rider_id': ?rider}) as Map?)?.cast<String, dynamic>() ?? const {};
    if (mounted) setState(() => _said = offerOutcome(out));
  }, '');

  /// Takes the order back from its rider, after yes (the page's ⋯).
  Future<void> takeBack(String rider) async {
    if (!await askSure(
      context,
      title: 'Take ${widget.reference} back from $rider?',
      body: 'They are told, and you can offer it again.',
      ok: 'Take it back',
      cancel: 'Leave it with them',
      danger: true,
      face: rider == 'the rider' ? null : rider,
      icon: 'b-bike',
    )) {
      return;
    }
    await _run(() async {
      await _t.send('POST', '/v1/storefront/orders/$_ref/release', body: const {});
      _said = '';
    }, 'Taken back');
  }

  Future<void> _choose() async {
    final id = await showTkOpenSheet<String>(context, (_) => _ChooseRider(auth: widget.auth, reference: _ref));
    if (id != null) await _offer(id);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    if (_off) return const SizedBox.shrink();
    final v = _v;
    final list = _maps(v?['deliveries']);
    final cur = v == null ? null : currentDelivery(list);
    final earlier = [
      for (final d in list)
        if (!identical(d, cur)) d,
    ];
    final notReady = _str(v?['not_ready']);
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    final buttons = <OrderAct>[
      if (v != null && widget.mayOffer && notReady.isEmpty && (cur == null || cur['status'] == 'offered')) ...[
        (label: cur != null ? 'Offer to the next free rider' : 'Offer to a free rider', semantics: null, primary: !widget.self, onTap: _busy ? null : () => _offer()),
        (label: 'Choose the rider', semantics: null, primary: false, onTap: _busy ? null : _choose),
      ],
      if (widget.manage && cur != null && cur['status'] == 'delivered' && _str(cur['fee_paid']).isEmpty) ...[
        (
          label: 'Confirm, pay the fee',
          semantics: null,
          primary: true,
          onTap: _busy
              ? null
              : () => _run(() async {
                  final out = await _t.send('POST', '/v1/storefront/orders/$_ref/confirm', body: const {}) as Map?;
                  _said = '';
                  if (mounted) showTkToast(this.context, _int(out?['net_kobo']) > 0 ? 'Confirmed: the fee is on its way' : 'Confirmed: the fee is taken off the cash they owe you');
                }, ''),
        ),
        (
          label: 'Paid in cash',
          semantics: null,
          primary: false,
          onTap: _busy
              ? null
              : () async {
                  // As the web asks: it goes in the records as money out.
                  final fee = _int(cur['fee_kobo']);
                  final yes = await askSure(this.context,
                      title: 'Did you pay ${_str(cur['rider'])} in cash?', body: 'Their fee${fee > 0 ? ' of ${naira(fee)}' : ''} is recorded as money out.', icon: 'b-cash', ok: 'Yes, paid in cash', cancel: 'Go back');
                  if (!yes || !mounted) return;
                  await _run(() async {
                    await _t.send('POST', '/v1/storefront/orders/$_ref/confirm', body: {'how': 'cash'});
                    _said = '';
                  }, 'Paid in cash');
                },
        ),
      ],
    ];
    final riderPhone = cur == null ? '' : _str(cur['rider_phone']);
    final said = cur == null ? const <Map<String, dynamic>>[] : riderSaid(cur, v);
    final st = cur == null ? null : deliveryStatus(_str(cur['status']));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SizedBox(height: cur == null ? 22 : 10),
        if (_error != null) Padding(padding: const EdgeInsets.only(bottom: 10), child: TkErrorBox(_error!)),
        if (v == null && _error == null) Text('Loading the delivery…', style: small),
        if (_said.isNotEmpty) Padding(padding: const EdgeInsets.only(bottom: 10), child: _Notice(_said)),
        // The rider: who has it, the latest step with its time ("Picked up
        // 11:40"), where to and the fee, and Call. A cashier gets the
        // rider's phone masked: words, not a call.
        if (cur != null)
          TkListRow(
            title: _str(cur['rider']).isEmpty ? 'The rider' : _str(cur['rider']),
            titleLines: 2,
            letters: _str(cur['rider']).isEmpty ? '?' : tkInitials(_str(cur['rider'])),
            sub: [
              deliveryStepsOf(cur).isNotEmpty ? '${deliveryStepsOf(cur).last.label} ${deliveryStepsOf(cur).last.at}' : st!.label,
              if (saidByVoice(cur, said)) 'said by voice',
              if (isMasked(riderPhone)) riderPhone,
              if (_str(cur['zone']).isNotEmpty) _str(cur['zone']),
              if (_int(cur['fee_kobo']) > 0) 'fee ${naira(_int(cur['fee_kobo']))}',
              if (_int(cur['rating']) > 0) 'rated ${cur['rating']} of 5',
            ].join(' · '),
            subLines: 8,
            merge: false,
            trailing: riderPhone.isEmpty || isMasked(riderPhone)
                ? null
                : TkInWords(
                    label: 'Call',
                    size: 15,
                    semantics: 'Call $riderPhone',
                    onTap: () => openOrSay(context, () => callPhone(riderPhone), 'That number could not be called.'),
                  ),
            under: cur['late'] == null
                ? null
                : Text(cur['late'] == 'pickup' ? 'Not picked up in time' : 'Not at the door in time', style: tkText(size: 14, weight: 600, color: look.redInk)),
          ),
        if (cur != null && (_str(cur['proof_url']).isNotEmpty || _str(cur['location']).isNotEmpty))
          Padding(
            padding: const EdgeInsets.only(left: 60),
            child: Wrap(
              spacing: 12,
              children: [
                if (_str(cur['proof_url']).isNotEmpty)
                  TkTextButton(
                    label: 'See the photo from the door',
                    onTap: () => openOrSay(context, () => openInBrowser(Uri.parse(_str(cur['proof_url']))), 'The photo could not be opened.'),
                  ),
                if (_str(cur['location']).isNotEmpty)
                  TkTextButton(
                    label: 'Where the rider was',
                    onTap: () => openOrSay(
                      context,
                      () => openOutside(
                        Uri.parse(
                          _str(cur['location']).startsWith('https://')
                              ? _str(cur['location'])
                              : 'https://maps.google.com/?q=${Uri.encodeQueryComponent(_str(cur['location']))}',
                        ),
                      ),
                      'The map could not be opened.',
                    ),
                  ),
              ],
            ),
          ),
        // What the rider said, and who was told (V6 drawing 8).
        if (said.isNotEmpty) ...[
          const SizedBox(height: 14),
          TkSection(
            title: 'The rider said',
            inset: 56,
            children: [
              for (final x in said)
                TkListRow(
                  title: '“${_str(x['words'])}”',
                  titleLines: 2,
                  sub: [
                    lagosTime(_str(x['at'])),
                    _str(x['channel']) == 'whatsapp' ? 'voice note on WhatsApp' : (_str(x['channel']) == 'telegram' ? 'voice note on Telegram' : 'by voice'),
                    if (_str(x['told']).isNotEmpty) '${_str(x['told'])} told',
                    if (_str(x['wrong_at']).isNotEmpty) 'said wrong ${lagosTime(_str(x['wrong_at']))}',
                  ].join(' · '),
                  icon: 'b-mic',
                  square: look.violet,
                  chevron: false,
                ),
            ],
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 10, 12, 0),
            child: Text(
              'A rider’s word goes through at once, as their tap does.',
              textAlign: TextAlign.center,
              style: tkText(size: 13, lineHeight: 1.35, color: t.muted),
            ),
          ),
        ],
        if (v != null && cur == null)
          Row(
            children: [
              const SizedBox(width: 4),
              ExcludeSemantics(child: TkIcon('b-bike', size: 26, stroke: 1.7, duo: true, color: look.icon)),
              const SizedBox(width: 16),
              Expanded(child: Text(notReady.isNotEmpty ? 'Not ready for a rider: $notReady.' : (widget.self ? 'You are delivering it yourself.' : 'No rider has it yet.'), style: tkText(size: 16, lineHeight: 1.35, color: t.text))),
            ],
          ),
        if (buttons.isNotEmpty) ...[const SizedBox(height: 14), Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: orderActions(buttons))],
        if (earlier.isNotEmpty) ...[
          // Under the rider's own words when there is one.
          Padding(
            padding: EdgeInsets.only(left: cur == null ? 0 : 60),
            child: Align(
            alignment: Alignment.centerLeft,
            child: TkTextButton(label: '${_earlier ? 'Hide' : 'Show'} earlier offers (${earlier.length})', onTap: () => setState(() => _earlier = !_earlier)),
            ),
          ),
          if (_earlier)
            for (final d in earlier)
              TkListRow(
                title: _str(d['rider']).isEmpty ? 'A rider' : _str(d['rider']),
                letters: _str(d['rider']).isEmpty ? '?' : _str(d['rider']).substring(0, 1).toUpperCase(),
                sub: whenLabel(_str(d['offered_at'])),
                chevron: false,
                status: deliveryStatus(_str(d['status'])).label,
                statusTone: _pillTone(deliveryStatus(_str(d['status'])).tone),
              ),
        ],
      ],
    );
  }
}

/// ChooseRider: the current riders, free first; pops the rider chosen.
class _ChooseRider extends StatefulWidget {
  const _ChooseRider({required this.auth, required this.reference});
  final Auth auth;
  final String reference;

  @override
  State<_ChooseRider> createState() => _ChooseRiderState();
}

class _ChooseRiderState extends State<_ChooseRider> {
  List<Map<String, dynamic>>? _riders;
  String? _error;

  @override
  void initState() {
    super.initState();
    widget.auth.transport.send('GET', '/v1/riders').then(
      (r) {
        const order = {'free': 0, 'busy': 1, 'off': 2};
        final list = _maps((r as Map)['riders']).where((x) => x['active'] == true).toList()
          ..sort((a, b) => (order[_map(a['presence'])['state']] ?? 3).compareTo(order[_map(b['presence'])['state']] ?? 3));
        if (mounted) setState(() => _riders = list);
      },
      onError: (Object e) {
        if (mounted) setState(() => _error = errorWords(e));
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final riders = _riders;
    return TkSheet(
      title: 'Choose the rider',
      crumb: 'Order ${widget.reference}',
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 0, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          if (_error case final e?) TkWrong(e),
          if (riders == null && _error == null) const TkLoading(rows: 2, label: 'Loading your riders…'),
          if (riders != null && riders.isEmpty)
            TkEmpty(
              mark: 'b-bike',
              ring: true,
              title: 'No riders yet',
              line: 'Add the people who deliver your orders.',
              action: TkInWords(label: 'Riders', size: 16, onTap: () => openRiders(context, widget.auth)),
            ),
          if (riders != null && riders.isNotEmpty)
            TkPanel(
              inset: 66,
              children: [
                for (final r in riders)
                  TkListRow(
                    title: _str(r['name']),
                    titleLines: 2,
                    letters: _str(r['name']),
                    sub: _zones(r),
                    subLines: 2,
                    chevron: false,
                    trailing: TkEndWords('Offer', ink: TkLook.of(context).accent),
                    semanticsLabel: 'Offer to ${r['name']}, ${_zones(r)}',
                    onTap: () => Navigator.of(context).pop(_str(r['id'])),
                  ),
              ],
            ),
        ],
      ),
    );
  }

  static String _zones(Map<String, dynamic> r) => ((r['zones'] as List?) ?? const []).whereType<String>().join(', ').ifEmptyAll;
}

extension on String {
  String get ifEmptyAll => isEmpty ? 'All areas' : this;
}

/// StorefrontDeliveries: the day's deliveries (or another day's, or those
/// under way), and how orders are offered to riders.
class DeliveriesPage extends StatefulWidget {
  const DeliveriesPage({super.key, required this.auth, this.now});
  final Auth auth;

  /// The clock, for tests; the device's when not given.
  final DateTime Function()? now;

  @override
  State<DeliveriesPage> createState() => _DeliveriesPageState();
}

class _DeliveriesPageState extends State<DeliveriesPage> with Polling {
  List<Map<String, dynamic>>? _list;
  String? _error;
  bool _off = false;
  bool _open = false;
  String _day = '';
  final _dayBox = TextEditingController();
  bool? _on;
  bool _busy = false;
  int _asked = 0;

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    _dayBox.addListener(() => setState(() {}));
    _load();
    _auth.transport.send('GET', '/v1/dispatch/workflow').then((r) {
      if (mounted) setState(() => _on = (r as Map)['on'] == true);
    }, onError: (Object _) {});
    startPolling(const Duration(seconds: 30), _load);
  }

  @override
  void dispose() {
    _dayBox.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final asked = ++_asked;
    try {
      final r = (await _auth.transport.send('GET', '/v1/deliveries', query: _open ? {'open': 'true'} : {'day': ?(_day.isEmpty ? null : _day)}) as Map)
          .cast<String, dynamic>();
      if (mounted && asked == _asked) setState(() => (_list = _maps(r['deliveries']), _error = null));
    } on Object catch (e) {
      if (mounted && asked == _asked) setState(() => _dispatchOff(e) ? _off = true : _error = errorWords(e));
    }
  }

  void _show({bool? open, String? day}) {
    setState(() {
      _open = open ?? _open;
      _day = day ?? _day;
      _list = null;
    });
    _load();
  }

  /// A workflow the business made itself is replaced only once the owner
  /// says so.
  String? _turnOnError;

  Future<void> _turnOn() async {
    setState(() => (_busy = true, _turnOnError = null));
    try {
      try {
        await _auth.transport.send('POST', '/v1/dispatch/workflow', body: const {});
      } on ApiError catch (e) {
        if (e.body['code'] != 'replaces_workflow') rethrow;
        if (!mounted) return;
        final yes = await askSure(
          context,
          title: 'Turn on deliveries?',
          body: 'Your order form starts your own workflow “${e.body['workflow'] ?? ''}”. Turning on deliveries takes it out of use.',
          ok: 'Go ahead',
          cancel: 'Not now',
          icon: 'b-truck',
        );
        if (!yes) return;
        await _auth.transport.send('POST', '/v1/dispatch/workflow', body: {'replace': true});
      }
      if (mounted) {
        showTkToast(context, 'Deliveries are on');
        setState(() => _on = true);
      }
    } on Object catch (e) {
      // In the card, kept until pressed again (not the page's, which the
      // next read clears).
      if (mounted) setState(() => _turnOnError = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final list = _list;
    final today = lagosDay((widget.now ?? DateTime.now)().toUtc().toIso8601String());
    return TkPageScreen(
      title: 'Deliveries',
      description: 'Your riders’ deliveries: who has each order, how far it got, and how it was paid at the door.\n\nOffered to your riders by themselves, each order for delivery you confirm goes to your riders in turn, and the rider’s Delivered completes it. Your order form stays as it is; without this, you offer each order from its page.',
      onRefresh: _load,
      // How orders are offered is the owner's (storefront.manage).
      action: _off || !_auth.can('storefront.manage')
          ? null
          : TkHeadButton(
              icon: 'b-tools',
              label: 'How orders are offered',
              onTap: () async {
                final saved = await showTkModal<bool>(context, title: 'How orders are offered', builder: (_) => _DispatchSettings(auth: _auth));
                if (saved == true && mounted) showTkToast(this.context, 'Saved');
              },
            ),
      children: [
        if (!_off)
          TkSection(
            inset: 56,
            children: [
              TkListRow(title: 'Riders', icon: 'b-bike', square: look.blue, onTap: () => openRiders(context, _auth)),
              TkListRow(title: 'Pay riders', icon: 'b-cash', square: look.lime, onTap: () => openRidersPay(context, _auth)),
            ],
          ),
        if (_off) const TkEmpty(icon: 'members', title: 'Deliveries need text messages, which are not set up on this Taskiem yet.'),
        if (!_off && _error != null) TkErrorBox(_error!),
        // Turning on needs the owner who may also publish workflows.
        // As drawn (21 December 2026): a switch with one line, not a
        // paragraph and a big button.
        if (!_off && _on == false && _auth.can('storefront.manage') && _auth.can('workflow.edit') && _auth.can('workflow.publish'))
          TkSection(
            title: 'Offering orders',
            children: [
              TkListRow(
                title: 'Riders take orders by themselves',
                sub: 'Each order goes to your riders in turn',
                subLines: 2,
                icon: 'b-bike',
                chevron: false,
                trailing: TkSwitch(label: 'Turn on deliveries', on: false, onChanged: _busy ? null : (_) => unawaited(_turnOn())),
              ),
              if (_turnOnError != null) Padding(padding: const EdgeInsets.only(top: 10), child: TkErrorBox(_turnOnError!)),
            ],
          ),
        if (!_off)
          // Which deliveries: today, those under way, or a day picked from
          // a calendar (never typed as a date).
          TkChips<String>(
            label: 'Which deliveries',
            padding: EdgeInsets.zero,
            chips: [
              ('day', _day.isEmpty || _day == today ? 'Today' : dayLabel(_day)),
              ('open', 'Under way now'),
              ('pick', 'Another day'),
            ],
            on: _open ? 'open' : 'day',
            onPick: (v) async {
              if (v == 'open') return _show(open: !_open, day: '');
              if (v == 'day') return _show(open: false, day: _day);
              final picked = await pickDeliveryDay(context, today);
              if (picked != null && mounted) _show(open: false, day: picked == today ? '' : picked);
            },
          ),
        if (!_off && list == null && _error == null) Text('Loading deliveries…', style: tkHint(t)),
        if (list != null && list.isEmpty) TkEmpty(icon: 'invoices', title: _open ? 'No delivery is under way.' : 'No deliveries that day.'),
        if (list != null && list.isNotEmpty)
          TkSection(
            title: _open ? 'Deliveries under way' : (_day.isEmpty ? 'Today’s deliveries' : 'Deliveries on $_day'),
            inset: 56,
            children: [
              for (final d in list)
                // As drawn: who and where as the title, the order and its
                // time in the line; late in amber words, never red.
                TkListRow(
                  title: [if (_str(d['rider']).isNotEmpty) _str(d['rider']), if (_str(d['zone']).isNotEmpty) 'to ${_str(d['zone'])}'].join(' · ').ifEmpty(_str(d['reference'])),
                  letters: _str(d['rider']).isEmpty ? null : tkInitials(_str(d['rider'])),
                  subLines: 3,
                  sub: [
                    _str(d['reference']),
                    if (_int(d['fee_kobo']) > 0) naira(_int(d['fee_kobo'])),
                    if (d['late'] == 'pickup') 'not picked up in time',
                    if (d['late'] == 'arrival') 'not arrived in time',
                    if (_int(d['rating']) > 0) 'rated ${d['rating']} of 5',
                    whenLabel(_str(d['delivered_at']).isNotEmpty ? _str(d['delivered_at']) : _str(d['offered_at'])),
                  ].join(' · '),
                  status: deliveryStatus(_str(d['status'])).label,
                  statusTone: d['late'] != null ? CardTone.warn : _pillTone(deliveryStatus(_str(d['status'])).tone),
                  onTap: () async {
                    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => StorefrontOrderPage(auth: _auth, reference: _str(d['reference']))));
                    await _load();
                  },
                ),
            ],
          ),
      ],
    );
  }
}

/// DispatchSettingsModal: how orders are offered to riders, how long they
/// have, and the marks for cash owed and ratings.
class _DispatchSettings extends StatefulWidget {
  const _DispatchSettings({required this.auth});
  final Auth auth;

  @override
  State<_DispatchSettings> createState() => _DispatchSettingsState();
}

class _DispatchSettingsState extends State<_DispatchSettings> {
  bool _read = false;
  String _mode = 'rotation';
  bool _proof = false;
  final _offer = TextEditingController();
  final _pickup = TextEditingController();
  final _arrive = TextEditingController();
  final _owe = TextEditingController();
  final _mark = TextEditingController();
  bool _busy = false;
  String? _error;

  List<TextEditingController> get _boxes => [_offer, _pickup, _arrive, _owe, _mark];

  @override
  void initState() {
    super.initState();
    for (final c in _boxes) {
      c.addListener(() => setState(() {}));
    }
    widget.auth.transport.send('GET', '/v1/dispatch/settings').then(
      (r) {
        final s = (r as Map).cast<String, dynamic>();
        if (!mounted) return;
        setState(() {
          _read = true;
          _mode = s['mode'] == 'ask' ? 'ask' : 'rotation';
          _proof = s['proof'] == true;
          _offer.text = '${_int(s['offer_minutes'])}';
          _pickup.text = '${_int(s['pickup_minutes'])}';
          _arrive.text = '${_int(s['arrive_minutes'])}';
          _owe.text = feeInput(_int(s['owe_limit_kobo']));
          _mark.text = '${s['rating_mark'] ?? ''}';
        });
      },
      onError: (Object e) {
        if (mounted) setState(() => _error = errorWords(e));
      },
    );
  }

  @override
  void dispose() {
    for (final c in _boxes) {
      c.dispose();
    }
    super.dispose();
  }

  int? _whole(TextEditingController c) => RegExp(r'^\d+$').hasMatch(c.text.trim()) ? int.parse(c.text.trim()) : null;

  /// dispatch.ts settingsProblem.
  String? get _problem {
    final offer = _whole(_offer), pickup = _whole(_pickup), arrive = _whole(_arrive);
    if (offer == null || offer < 1 || offer > 60) return 'Riders have 1 to 60 minutes to accept an offer.';
    if (pickup == null || pickup < 5 || pickup > 240) return 'Picking up takes 5 to 240 minutes.';
    if (arrive == null || arrive < 10 || arrive > 600) return 'Getting to the customer takes 10 to 600 minutes.';
    if (_owe.text.trim().isEmpty || feeKobo(_owe.text) == null) return 'Enter the cash a rider may owe, like 20000.';
    final mark = num.tryParse(_mark.text.trim());
    if (mark == null || mark < 1 || mark > 5) return 'The rating mark is 1 to 5.';
    return null;
  }

  Future<void> _save() async {
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send(
        'PUT',
        '/v1/dispatch/settings',
        body: {
          'mode': _mode,
          'offer_minutes': _whole(_offer),
          'pickup_minutes': _whole(_pickup),
          'arrive_minutes': _whole(_arrive),
          'proof': _proof,
          'owe_limit_kobo': feeKobo(_owe.text),
          'rating_mark': num.parse(_mark.text.trim()),
        },
      );
      if (mounted) Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    if (!_read) return _error != null ? TkErrorBox(_error!) : Text('Loading…', style: tkHint(t));
    Widget box(String label, TextEditingController c, {String? hint, bool money = false}) =>
        TkKitField(label: label, hint: hint, child: TkTextBox(controller: c, digits: money ? null : 3, money: money));
    return TkModalForm(
      saveWords: _busy ? 'Saving…' : 'Save',
      busy: _busy,
      problem: _problem,
      error: _error,
      save: _save,
      children: [
        TkKitField(
          field: false,
          label: 'When an order is ready for a rider',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final (v, words) in const [('rotation', 'Offer it to free riders in turn, those covering the area first'), ('ask', 'Ask me in chat who takes it')])
                TkChoiceRow(radio: true, control: TkRadio(checked: _mode == v), label: Text(words, style: tkText(size: 15, color: t.text)), onTap: () => setState(() => _mode = v)),
            ],
          ),
        ),
        box('Minutes a rider has to accept', _offer),
        box('Minutes to pick up', _pickup, hint: 'After this, you are told the rider has not picked it up.'),
        box('Minutes to get to the customer', _arrive, hint: 'After this, you are told the rider has not arrived.'),
        TkSwitchRow(label: 'Ask riders for a photo at the door', on: _proof, onChanged: (v) => setState(() => _proof = v)),
        box('Cash a rider may owe (₦)', _owe, hint: 'Above this, it shows under Money leaks.', money: true),
        TkKitField(label: 'Tell me when a rider’s rating falls below (1 to 5)', child: TkTextBox(controller: _mark, money: true)),
      ],
    );
  }
}

/// ChatAlerts.tsx offerWords: what an offer came to when it did not go out.
const _offerWords = {'held': 'A rider has it already', 'no_rider': 'No rider could take it. You are told when one is free', 'asked_owner': 'You are asked who takes it'};

/// Opens Assign rider for an order: the next in turn, or one by name;
/// [onDone] once it is offered.
Future<void> showRiderSheet(BuildContext context, {required Auth auth, required String reference, String line = '', VoidCallback? onDone}) =>
    showTkOpenSheet<void>(context, (_) => RiderSheet(auth: auth, reference: reference, line: line, onDone: onDone));

/// ChatAlerts.tsx RiderSheet.
class RiderSheet extends StatefulWidget {
  const RiderSheet({super.key, required this.auth, required this.reference, this.line = '', this.onDone});
  final Auth auth;
  final String reference;
  final String line;
  final VoidCallback? onDone;

  @override
  State<RiderSheet> createState() => _RiderSheetState();
}

class _RiderSheetState extends State<RiderSheet> with CloseSoon {
  List<Map<String, dynamic>>? _riders;
  String? _error;
  String? _note;
  String? _saved;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    widget.auth.transport.send('GET', '/v1/riders').then(
      (r) {
        if (mounted) setState(() => _riders = _maps((r as Map)['riders']).where((x) => x['active'] == true).toList());
      },
      onError: (Object e) {
        if (mounted) setState(() => _error = errorWords(e));
      },
    );
  }

  Future<void> _offer([Map<String, dynamic>? r]) async {
    setState(() => (_busy = true, _note = null, _error = null));
    try {
      final out =
          (await widget.auth.transport.send('POST', '/v1/storefront/orders/${Uri.encodeComponent(widget.reference)}/offer', body: {'rider_id': ?r?['id']}) as Map?)
              ?.cast<String, dynamic>() ??
          const {};
      if (!mounted) return;
      // Only an offer out to a rider is done; the rest say why not.
      if (out['status'] != 'offered') {
        setState(() => (_note = _offerWords[out['status']] ?? 'It was not offered', _busy = false));
        return;
      }
      setState(() => _saved = 'Offered to ${_str(out['rider']).isNotEmpty ? out['rider'] : (r?['name'] ?? 'a rider')}');
      widget.onDone?.call();
      closeSoon();
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final riders = _riders;
    final look = TkLook.of(context);
    Widget row(String name, String sub, {Widget? face, required VoidCallback onTap}) =>
        TkListRow(title: name, letters: name, face: face, sub: sub, subLines: 2, trailing: const TkGoes(), chevron: false, onTap: _busy ? null : onTap);
    return TkSheet(
      title: 'A rider for ${widget.reference}',
      crumb: widget.line.isEmpty ? null : widget.line,
      fit: true,
      overlay: _saved == null ? null : TkSavedTick(words: _saved!),
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
        children: [
          if (_note != null) Padding(padding: const EdgeInsets.only(bottom: 10), child: TkCallout(leading: TkSquare('b-alert', color: look.orange), title: _note!, color: look.orange)),
          if (_error != null) TkErrorBox(_error!),
          if (riders == null && _error == null) const TkLoading(rows: 2, label: 'Loading your riders…'),
          if (riders != null && riders.isEmpty) const TkEmpty(mark: 'b-bike', ring: true, title: 'No riders on duty', line: 'Add riders on the Riders page, under Deliveries.'),
          if (riders != null && riders.isNotEmpty)
            TkPanel(
              inset: 66,
              children: [
                row(
                  'Next in turn',
                  'Riders are asked one after another',
                  face: DecoratedBox(
                    decoration: BoxDecoration(color: look.accent.withValues(alpha: 0.1), shape: BoxShape.circle),
                    child: Center(child: TkIcon('b-bike', size: 24, stroke: 1.7, color: look.accent)),
                  ),
                  onTap: _offer,
                ),
                for (final r in riders) row(_str(r['name']), ((r['zones'] as List?) ?? const []).whereType<String>().join(', ').ifEmptyAny, onTap: () => _offer(r)),
              ],
            ),
        ],
      ),
    );
  }
}

extension on String {
  String get ifEmptyAny => isEmpty ? 'Any area' : this;
}
