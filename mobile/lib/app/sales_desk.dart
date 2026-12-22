// A sales person's app (docs/ecommerce.md): someone with the Sales person
// role and nothing else has the order desk and nothing else, as the gate
// role has the gate; the server refuses every other route. The orders
// given to them, to call now or put aside to call back; an order's page
// with the buyer, a call, and the four answers (docs/spec/ecommerce.md §5).

import 'package:flutter/services.dart' show SystemUiOverlayStyle;
import 'package:flutter/widgets.dart';

import '../chat/groups.dart' show pickOneOf;
import '../chat/words.dart' show naira;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta;
import '../school/school_words.dart' show kobo, mapOf, maps, str;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'auth.dart';
import 'links.dart' show callPhone;

/// Where an order goes and where the buyer came from, as the web's desk
/// says it (web/src/lib/desk.ts whereWords).
String deskWhere(Map<String, dynamic> o) => [
  if (o['fulfilment'] == 'delivery') (str(o['zone']).isEmpty ? 'Delivery' : 'Delivery to ${str(o['zone'])}') else if (o['fulfilment'] == 'pickup') 'Pickup',
  if (str(o['source']).isNotEmpty) 'From ${str(o['source_name']).isNotEmpty ? str(o['source_name']) : str(o['source'])}',
].join(' · ');

/// Why an order was put aside (web/src/lib/desk.ts asideWords).
String deskAside(Map<String, dynamic> o) {
  final n = kobo(o['attempts']);
  if (o['call_at'] != null && o['call_why'] == 'not_now') return 'The buyer wants it later';
  if (n > 0) return 'Not reached ${n == 1 ? 'once' : n == 2 ? 'twice' : '$n times'}';
  return '';
}

/// Why a rider could not deliver (web/src/lib/desk.ts FAIL_WORDS).
const deskFailWords = <String, String>{
  'unreachable': 'The buyer could not be reached',
  'not_home': 'Nobody was at the address',
  'no_money': 'The buyer had no money',
  'refused': 'The buyer refused the goods',
  'another_day': 'The buyer wants it another day',
  'wrong_address': 'The address was wrong',
};

/// A delivery that could not be made, in a line; '' when none failed.
String deskDelivery(Map<String, dynamic> o) {
  final state = str(o['delivery']);
  if (state.isEmpty) return '';
  final why = deskFailWords[str(o['delivery_reason'])] ?? 'Could not deliver';
  if (state == 'closed') return 'Closed: ${why[0].toLowerCase()}${why.substring(1)}';
  final n = kobo(o['delivery_tries']);
  final times = n > 1 ? ' ($n times)' : '';
  return state == 'retry' ? '$why$times. Going out again.' : '$why$times';
}

/// An order's mark, in a line; '' when it has none.
String deskHold(Map<String, dynamic> o) => switch (str(o['hold'])) {
  'again' => 'The same order again: see ${str(o['hold_ref'])}. Confirming one closes the other.',
  'not_taken' => '${kobo(o['hold_count'])} orders from this number were not taken before',
  'blocked' => 'This number is on the blocked list. A manager let this order through.',
  _ => '',
};

/// How many failed deliveries a sales person may send out again.
const deskMaxTries = 2;

/// Why an order was cancelled, as the server names the reasons.
const deskReasons = <(String, String, String)>[
  ('changed_mind', 'Changed their mind', ''),
  ('price', 'The price', ''),
  ('mistake', 'Ordered by mistake', ''),
  ('wrong_number', 'Wrong number', ''),
  ('already_bought', 'Bought it elsewhere already', ''),
  ('fake', 'Not a real order', ''),
];

const _weekdays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
const _months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

/// The days a buyer may ask for: tomorrow to ten days on, each as the
/// date the server takes and the words shown.
List<(String, String, String)> deskDays(DateTime today) => [
  for (var n = 1; n <= 10; n++)
    () {
      final d = DateTime(today.year, today.month, today.day + n);
      final iso = '${d.year}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';
      return (iso, n == 1 ? 'Tomorrow' : '${_weekdays[d.weekday - 1]} ${d.day} ${_months[d.month - 1]}', '');
    }(),
];

class SalesDeskScreen extends StatefulWidget {
  const SalesDeskScreen({super.key, required this.auth, required this.onSignOut, this.now});
  final Auth auth;
  final VoidCallback onSignOut;

  /// The clock, for the days offered; a test sets it.
  final DateTime Function()? now;

  @override
  State<SalesDeskScreen> createState() => _SalesDeskScreenState();
}

class _SalesDeskScreenState extends State<SalesDeskScreen> {
  List<Map<String, dynamic>>? _orders;
  String? _error;
  String _view = 'call';
  static const _queries = <String, Map<String, String>>{
    'call': {'waiting': 'false'},
    'back': {'waiting': 'true'},
    'failed': {'only': 'failed'},
  };

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = mapOf(await widget.auth.transport.send('GET', '/v1/desk/orders', query: _queries[_view]));
      if (mounted) setState(() => (_orders = maps(r?['orders']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  void _show(String view) {
    if (view == _view) return;
    setState(() => (_view = view, _orders = null));
    _load();
  }

  Future<void> _open(Map<String, dynamic> o) async {
    await Navigator.of(context).push<void>(TkRoute<void>(pageBuilder: (_, _, _) => DeskOrderPage(auth: widget.auth, reference: str(o['reference']), now: widget.now)));
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final pad = MediaQuery.paddingOf(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final orders = _orders;
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      child: TkAppLook(
        child: ColoredBox(
          color: look.ground,
          child: Padding(
            padding: EdgeInsets.fromLTRB(0, pad.top + 10, 0, pad.bottom + 16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 16),
                  child: Row(
                    children: [
                      Expanded(
                        child: Semantics(
                          header: true,
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(widget.auth.me?.tenantName ?? 'Business', maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 20, weight: 700, color: t.text)),
                              Text('Desk', style: tkText(size: 14, color: t.muted)),
                            ],
                          ),
                        ),
                      ),
                      TkLink(label: 'Refresh', bold: true, onTap: _load),
                      const SizedBox(width: 16),
                      TkLink(label: 'Sign out', bold: true, onTap: widget.onSignOut),
                    ],
                  ),
                ),
                const SizedBox(height: 10),
                TkChips<String>(chips: const [('call', 'To call'), ('back', 'Call back'), ('failed', 'Not delivered')], on: _view, onPick: _show),
                Expanded(
                  child: ListView(
                    padding: const EdgeInsets.symmetric(horizontal: 16),
                    children: [
                      if (_error != null) TkEmpty(icon: 'b-alert', title: 'Your orders could not be read', line: _error),
                      if (orders == null && _error == null) const TkLoading(),
                      if (orders != null && orders.isEmpty)
                        switch (_view) {
                          'back' => const TkEmpty(icon: 'b-clock', title: 'No order is put aside', line: 'One you could not reach, or whose buyer wants it later, waits here.'),
                          'failed' => const TkEmpty(icon: 'b-bike', title: 'No delivery is waiting on you', line: 'An order a rider could not deliver comes back here.'),
                          _ => const TkEmpty(icon: 'b-receipt', title: 'No order is waiting for you', line: 'An order given to you shows here.'),
                        },
                      if (orders != null && orders.isNotEmpty)
                        TkSection(
                          children: [
                            for (final o in orders)
                              TkListRow(
                                icon: 'b-receipt',
                                title: str(o['summary']).isEmpty ? str(o['reference']) : str(o['summary']),
                                sub: [naira(kobo(o['total_kobo'])), deskWhere(o), deskAside(o), deskDelivery(o)].where((x) => x.isNotEmpty).join(' · '),
                                chevron: false,
                                onTap: () => _open(o),
                                semanticsLabel: 'Open ${str(o['summary']).isEmpty ? str(o['reference']) : str(o['summary'])}',
                              ),
                          ],
                        ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// One order on the desk: the buyer, a call, and the four answers.
class DeskOrderPage extends StatefulWidget {
  const DeskOrderPage({super.key, required this.auth, required this.reference, this.now});
  final Auth auth;
  final String reference;
  final DateTime Function()? now;

  @override
  State<DeskOrderPage> createState() => _DeskOrderPageState();
}

class _DeskOrderPageState extends State<DeskOrderPage> {
  Map<String, dynamic>? _order, _buyer;
  String? _error;
  bool _busy = false;

  String get _path => '/v1/desk/orders/${Uri.encodeComponent(widget.reference)}';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = mapOf(await widget.auth.transport.send('GET', _path));
      if (mounted) setState(() => (_order = mapOf(r?['order']), _buyer = mapOf(r?['buyer']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _answer(String answer, {String? reason, String? day}) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final r = mapOf(await widget.auth.transport.send('POST', '$_path/answer', body: {'answer': answer, 'reason': ?reason, 'day': ?day}));
      if (!mounted) return;
      showTkToast(
        context,
        r?['lapsed'] == true
            ? 'Not reached once too often. The order has lapsed, and the customer is told.'
            : switch (answer) {
                'confirmed' => 'Confirmed. The customer is told.',
                'cancelled' => 'Cancelled. The customer is told.',
                'not_now' => 'Kept. It comes back to you that morning.',
                _ => 'Kept. It comes back to you to call again.',
              },
      );
      Navigator.of(context).maybePop();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _delivery(String action, {String? day}) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '$_path/delivery', body: {'action': action, 'day': ?day});
      if (!mounted) return;
      showTkToast(context, action == 'close' ? 'Closed. The order is cancelled.' : day != null ? 'Kept. It goes out again that morning.' : 'Offered to a rider again.');
      Navigator.of(context).maybePop();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _retryOn() async {
    final day = await pickOneOf(context, title: 'Which day should it go out?', choices: deskDays((widget.now ?? DateTime.now)()));
    if (day != null) await _delivery('try_again', day: day);
  }

  Future<void> _later() async {
    final day = await pickOneOf(context, title: 'Which day does the buyer want it?', choices: deskDays((widget.now ?? DateTime.now)()));
    if (day != null) await _answer('not_now', day: day);
  }

  Future<void> _cancel() async {
    final reason = await pickOneOf(context, title: 'Why was it cancelled?', choices: deskReasons);
    if (reason != null) await _answer('cancelled', reason: reason);
  }

  @override
  Widget build(BuildContext context) {
    final o = _order, b = _buyer;
    final isNew = o != null && o['state'] == 'new';
    final failed = o != null && (o['delivery'] == 'failed' || o['delivery'] == 'retry');
    final mayRetry = failed && kobo(o['delivery_tries']) < deskMaxTries;
    final phone = str(b?['phone']);
    final address = [str(b?['address']), if (str(b?['landmark']).isNotEmpty) '(${str(b?['landmark'])})'].where((x) => x.isNotEmpty).join(' ');
    return TkPageScreen(
      title: widget.reference,
      backLabel: 'Back to the desk',
      foot: isNew
          ? TkCta(label: 'Confirmed', onTap: _busy ? null : () => _answer('confirmed'))
          : mayRetry
          ? TkCta(label: 'Try again', onTap: _busy ? null : () => _delivery('try_again'))
          : null,
      children: [
        if (_error != null) TkEmpty(icon: 'b-alert', title: 'This order could not be read', line: _error),
        if (o == null && _error == null) const TkLoading(),
        if (o != null) ...[
          TkSection(
            title: 'The order',
            children: [
              TkListRow(icon: 'b-receipt', title: str(o['summary']).isEmpty ? widget.reference : str(o['summary']), sub: deskWhere(o), titleLines: 4, chevron: false),
              TkListRow(icon: 'b-cash', title: 'Total', amountKobo: kobo(o['total_kobo']), chevron: false),
              if (deskAside(o).isNotEmpty) TkListRow(icon: 'b-clock', title: deskAside(o), chevron: false),
              if (deskDelivery(o).isNotEmpty) TkListRow(icon: 'b-bike', title: 'Could not deliver', sub: deskDelivery(o), subLines: 3, chevron: false),
              if (deskHold(o).isNotEmpty) TkListRow(icon: 'b-alert', title: deskHold(o), titleLines: 4, chevron: false),
            ],
          ),
          TkSection(
            title: 'The buyer',
            children: [
              TkListRow(icon: 'b-people', title: str(b?['name']), chevron: false),
              if (phone.isNotEmpty) TkListRow(icon: 'b-send', title: phone, sub: 'Tap to call', chevron: false, onTap: () => callPhone(phone), semanticsLabel: 'Call $phone'),
              if (address.isNotEmpty) TkListRow(icon: 'b-store', title: address, titleLines: 5, chevron: false),
            ],
          ),
          if (isNew)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
              child: Wrap(
                spacing: 20,
                runSpacing: 4,
                children: [
                  TkTextButton(label: 'Not reached', onTap: _busy ? null : () => _answer('not_reached')),
                  TkTextButton(label: 'Not now', onTap: _busy ? null : _later),
                  TkTextButton(label: 'Cancelled', danger: true, onTap: _busy ? null : _cancel),
                ],
              ),
            ),
          if (failed)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
              child: Wrap(
                spacing: 20,
                runSpacing: 4,
                children: [
                  if (mayRetry) TkTextButton(label: 'Try on a day', onTap: _busy ? null : _retryOn),
                  TkTextButton(label: 'Close it', danger: true, onTap: _busy ? null : () => _delivery('close')),
                ],
              ),
            ),
          if (!isNew) TkSection(children: [TkListRow(icon: 'b-check', title: o['state'] == 'confirmed' ? 'Confirmed' : 'Cancelled', chevron: false)]),
        ],
      ],
    );
  }
}
