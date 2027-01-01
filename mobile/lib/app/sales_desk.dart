// A sales person's app (docs/ecommerce.md): someone with the Sales person
// role and nothing else has the order desk and nothing else, as the gate
// role has the gate; the server refuses every other route. The orders
// given to them, to call now or put aside to call back; an order's page
// with the buyer, a call, and the four answers (docs/spec/ecommerce.md §5).

import 'dart:async';

import 'package:flutter/services.dart' show SystemUiOverlayStyle;
import 'package:flutter/widgets.dart';

import '../chat/groups.dart' show askSure;
import '../chat/payroll_team.dart' show openMyPay;
import '../chat/words.dart' show naira;
import '../kit/forms.dart' show TkSwitch, errorWords;
import '../kit/icon.dart';
import '../kit/kit.dart' show TkAppLook;
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart' show TkInWords, TkOpen, tkOpenFigure;
import '../kit/open_money.dart' show TkGoes, tkOnLine;
import '../kit/open_pages.dart' show TkSoftCta;
import '../kit/open_settings.dart' show TkNotLoaded, showTkPick;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta;
import '../school/school_words.dart' show kobo, mapOf, maps, str;
import '../screens/settings_more.dart' show TelegramPage, WhatsAppPage;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'auth.dart';
import 'links.dart' show callPhone;
import 'phone.dart' show showPhone;

/// Where an order goes and where the buyer came from, as the web's desk
/// says it (web/src/lib/desk.ts whereWords).
String deskWhere(Map<String, dynamic> o) => [
  if (o['fulfilment'] == 'delivery') (str(o['zone']).isEmpty ? 'Delivery' : 'Delivery to ${str(o['zone'])}') else if (o['fulfilment'] == 'pickup') 'Pickup',
  if (str(o['source']).isNotEmpty) 'From ${str(o['source_name']).isNotEmpty ? str(o['source_name']) : str(o['source'])}',
].join(' · ');

/// How an order is paid, for the call (web/src/lib/desk.ts payWords): paid
/// already, or at the door; '' when it is paid after it is confirmed.
String deskPay(Map<String, dynamic> o) => o['paid'] == true ? 'Paid' : (o['payment'] == 'on_delivery' ? 'Pays on delivery' : '');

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
  'again' when o['released'] == true => 'Much like ${str(o['hold_ref'])}. A manager said they are two orders.',
  'again' => 'The same order again: see ${str(o['hold_ref'])}. Confirming one closes the other.',
  'not_taken' => '${kobo(o['hold_count'])} orders from this number were not taken before',
  'blocked' => 'This number is on the blocked list. A manager let this order through.',
  _ => '',
};

/// How many calls not reached an order takes: the next one ends it
/// (web/src/lib/desk.ts LAST_CALL).
const deskLastCall = 3;

/// What Confirmed did (web/src/lib/desk.ts confirmedWords).
String deskConfirmed(Map<String, dynamic>? r) => r?['buyer_not_told'] == true
    ? 'Confirmed. The buyer was not told to pay: you have no way to take the payment yet. Tell them yourself how to pay.'
    : 'Confirmed. The customer is told.';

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

class _SalesDeskScreenState extends State<SalesDeskScreen> with WidgetsBindingObserver {
  List<Map<String, dynamic>>? _orders;
  String? _error;
  String _view = 'call';

  /// The chats that can bring their orders, and whether the morning summary
  /// comes there; empty until read.
  List<String> _chats = const [];
  bool? _summary;

  /// Read again by itself while it is open, as the web's desk is.
  static const _every = Duration(seconds: 30);
  Timer? _again;
  static const _queries = <String, Map<String, String>>{
    'call': {'waiting': 'false'},
    'back': {'waiting': 'true'},
    'failed': {'only': 'failed'},
  };

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _load();
    unawaited(_readChats());
    _keepReading();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _again?.cancel();
    super.dispose();
  }

  void _keepReading() => _again = Timer.periodic(_every, (_) => unawaited(_load(quiet: true)));

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    _again?.cancel();
    if (state != AppLifecycleState.resumed) return;
    unawaited(_load(quiet: true));
    _keepReading();
  }

  Future<void> _readChats() async {
    Future<Map<String, dynamic>?> read(String path) async {
      try {
        return mapOf(await widget.auth.transport.send('GET', path));
      } on Object {
        return null; // the desk stands without it
      }
    }

    final got = await Future.wait([read('/v1/me/whatsapp'), read('/v1/me/telegram'), read('/v1/desk/briefing')]);
    if (!mounted) return;
    setState(() {
      _chats = [if (got[0]?['enabled'] == true) 'WhatsApp', if (got[1]?['enabled'] == true) 'Telegram'];
      _summary = got[2]?['on'] as bool?;
    });
  }

  Future<void> _setSummary(bool on) async {
    final before = _summary;
    setState(() => _summary = on);
    try {
      await widget.auth.transport.send('PUT', '/v1/desk/briefing', body: {'on': on});
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _summary = before);
      showTkToast(context, errorWords(e), error: true);
    }
  }

  /// Where their orders can come beside this screen, under the list.
  Widget _inChat(BuildContext context) => TkSection(
    title: 'Get your orders in your chat',
    inset: 56,
    children: [
      for (final c in _chats)
        TkListRow(
          title: c,
          icon: c == 'WhatsApp' ? 'b-whatsapp' : 'b-telegram',
          trailing: const TkGoes(),
          onTap: () => Navigator.of(context).push<void>(TkRoute<void>(pageBuilder: (_, _, _) => c == 'WhatsApp' ? WhatsAppPage(auth: widget.auth, desk: true) : TelegramPage(auth: widget.auth, desk: true))),
        ),
      if (_summary case final on?) TkListRow(title: 'Morning summary', sub: 'One message a day', icon: 'b-clock', chevron: false, trailing: TkSwitch(label: 'Morning summary', on: on, onChanged: _setSummary)),
    ],
  );

  /// [quiet]: by itself, so a line that dropped for a moment says nothing
  /// over the orders already shown.
  Future<void> _load({bool quiet = false}) async {
    final view = _view;
    try {
      final r = mapOf(await widget.auth.transport.send('GET', '/v1/desk/orders', query: _queries[view]));
      // Answered after another tab was opened: not that tab's orders.
      if (mounted && view == _view) setState(() => (_orders = maps(r?['orders']), _error = null));
    } on Object catch (e) {
      if (mounted && view == _view && !(quiet && _orders != null)) setState(() => _error = errorWords(e));
    }
  }

  void _show(String view) {
    if (view == _view) return;
    setState(() => (_view = view, _orders = null, _error = null));
    _load();
  }

  Future<void> _open(Map<String, dynamic> o) async {
    await Navigator.of(context).push<void>(TkRoute<void>(pageBuilder: (_, _, _) => DeskOrderPage(auth: widget.auth, reference: str(o['reference']), now: widget.now)));
    await _load();
  }

  @override
  Widget build(BuildContext context) => TkAppLook(child: TkOpen(child: Builder(builder: _page)));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final pad = MediaQuery.paddingOf(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final large = MediaQuery.textScalerOf(context).scale(10) > 13;
    final orders = _orders;
    final name = widget.auth.me?.tenantName ?? 'Business';
    final whose = Text(name, maxLines: large ? 3 : 1, overflow: TextOverflow.ellipsis, style: tkText(size: 15, lineHeight: 1.4, color: t.muted));
    final desk = Semantics(header: true, child: Text('Desk', style: tkOpenType('Desk', size: 28, lineHeight: 1.2, color: t.text)));
    final acts = [
      TkInWords(label: 'Refresh', size: 15.5, room: const EdgeInsets.symmetric(vertical: 13), onTap: _load),
      TkInWords(label: 'My pay', size: 15.5, room: const EdgeInsets.symmetric(vertical: 13), onTap: () => unawaited(openMyPay(context, widget.auth, backLabel: 'Back to the desk'))),
      TkInWords(label: 'Sign out', size: 15.5, quiet: true, room: const EdgeInsets.symmetric(vertical: 13), onTap: widget.onSignOut),
    ];
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      child: ColoredBox(
        color: look.ground,
        child: Padding(
          padding: EdgeInsets.only(top: pad.top + 10),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: 20),
                // Its name under all of it, so a long one is not cut for what acts.
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: large
                      ? [desk, whose, Wrap(spacing: 24, children: acts)]
                      : [
                          Row(children: [Expanded(child: desk), for (final a in acts) Padding(padding: const EdgeInsets.only(left: 18), child: a)]),
                          whose,
                        ],
                ),
              ),
              const SizedBox(height: 6),
              TkChips<String>(chips: const [('call', 'To call'), ('back', 'Call back'), ('failed', 'Not delivered')], on: _view, onPick: _show),
              Expanded(
                child: ListView(
                  padding: EdgeInsets.fromLTRB(16, 0, 16, pad.bottom + 24),
                  children: [
                    if (_error != null) TkNotLoaded('Your orders could not be read', why: _error!, onTry: _load),
                    if (orders == null && _error == null) const TkLoading(),
                    if (orders != null && orders.isEmpty && _error == null)
                      switch (_view) {
                        'back' => const TkEmpty(mark: 'b-clock', ring: true, title: 'No order is put aside', line: 'One you could not reach, or whose buyer wants it later, waits here.'),
                        'failed' => const TkEmpty(mark: 'b-bike', ring: true, title: 'No delivery is waiting on you', line: 'An order a rider could not deliver comes back here.'),
                        _ => const TkEmpty(mark: 'b-phone', ring: true, title: 'No order is waiting for you', line: 'An order given to you shows here.'),
                      },
                    if (orders != null && orders.isNotEmpty) TkPanel(inset: 12, children: [for (final o in orders) _row(context, o)]),
                    if (_chats.isNotEmpty) _inChat(context),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  /// One order: what it is and its total, where it goes, and why it waits.
  Widget _row(BuildContext context, Map<String, dynamic> o) {
    final t = TkTheme.tokens(context);
    final what = str(o['summary']).isEmpty ? str(o['reference']) : str(o['summary']);
    final aside = deskAside(o), failed = deskDelivery(o);
    final style = tkText(size: 14, weight: 600, lineHeight: 1.4, color: t.muted);
    return TkListRow(
      leading: const SizedBox.shrink(),
      title: what,
      titleLines: 3,
      sub: deskWhere(o),
      amountKobo: kobo(o['total_kobo']),
      underGap: 2,
      under: aside.isEmpty && failed.isEmpty
          ? null
          : Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (aside.isNotEmpty) Text(aside, style: o['call_why'] == 'not_now' ? style : style.copyWith(color: TkLook.of(context).orangeInk)),
                if (failed.isNotEmpty) Text(failed, style: style.copyWith(color: t.danger)),
              ],
            ),
      chevron: false,
      onTap: () => _open(o),
      semanticsLabel: 'Open $what',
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
                'confirmed' => deskConfirmed(r),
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

  Future<void> _close() async {
    if (await askSure(context, title: 'Close ${widget.reference}?', body: 'The order is cancelled and the buyer is told.', icon: 'b-bag', ok: 'Close it', cancel: 'Keep it', danger: true)) await _delivery('close');
  }

  Future<void> _delivery(String action, {String? day}) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '$_path/delivery', body: {'action': action, 'day': ?day});
      if (!mounted) return;
      showTkToast(context, action == 'close' ? 'Closed. The order is cancelled.' : day != null ? 'Kept. It goes out again that morning, and the customer is told the day.' : 'Offered to a rider again.');
      Navigator.of(context).maybePop();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// The last call not reached ends the order: asked first.
  Future<void> _notReached() async {
    final n = kobo(_order?['attempts']);
    if (n >= deskLastCall && !await askSure(context, title: 'Cancel ${widget.reference}?', body: 'This is call ${n + 1}, the last one. The order is cancelled and the customer is told you cannot take it.', icon: 'b-phone', ok: 'Not reached, cancel it', cancel: 'Go back', danger: true)) return;
    if (mounted) await _answer('not_reached');
  }

  Future<void> _retryOn() async {
    final day = await showTkPick<String>(context, crumb: widget.reference, goes: true, title: 'Which day should it go out?', choices: deskDays((widget.now ?? DateTime.now)()));
    if (day != null) await _delivery('try_again', day: day);
  }

  Future<void> _later() async {
    final day = await showTkPick<String>(context, crumb: widget.reference, goes: true, title: 'Which day does the buyer want it?', choices: deskDays((widget.now ?? DateTime.now)()));
    if (day != null) await _answer('not_now', day: day);
  }

  Future<void> _cancel() async {
    final reason = await showTkPick<String>(context, crumb: widget.reference, goes: true, title: 'Why was it cancelled?', choices: deskReasons);
    if (reason != null) await _answer('cancelled', reason: reason);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final o = _order, b = _buyer;
    final isNew = o != null && o['state'] == 'new';
    final failed = o != null && (o['delivery'] == 'failed' || o['delivery'] == 'retry');
    final mayRetry = failed && kobo(o['delivery_tries']) < deskMaxTries;
    final phone = str(b?['phone']), address = str(b?['address']), landmark = str(b?['landmark']);
    final what = o == null || str(o['summary']).isEmpty ? '' : str(o['summary']);
    final aside = o == null ? '' : deskAside(o);
    final where = o == null ? '' : [deskWhere(o), deskPay(o)].where((x) => x.isNotEmpty).join(' · ');
    final off = o == null ? 0 : kobo(o['discount_kobo']);
    final message = str(b?['message']);
    final large = MediaQuery.textScalerOf(context).scale(10) > 13;
    final softly = [
      TkSoftCta(label: 'Not reached', onTap: _busy ? null : _notReached),
      TkSoftCta(label: 'Not now', onTap: _busy ? null : _later),
    ];
    return TkPageScreen(
      title: widget.reference,
      backLabel: 'Back to the desk',
      children: [
        if (_error != null) TkNotLoaded('This order could not be read', why: _error!, onTry: _load),
        if (o == null && _error == null) const TkLoading(),
        if (o != null) ...[
          tkOnLine(
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (what.isNotEmpty) Text(what, style: tkOpenType(what, size: 23, lineHeight: 1.3, color: t.text)),
                if (where.isNotEmpty) Padding(padding: EdgeInsets.only(top: what.isEmpty ? 0 : 6), child: Text(where, style: tkText(size: 15, lineHeight: 1.42, color: t.muted))),
                if (!isNew) Padding(padding: const EdgeInsets.only(top: 4), child: Text(o['state'] == 'confirmed' ? 'Confirmed' : 'Cancelled', style: tkText(size: 15, weight: 600, lineHeight: 1.42, color: o['state'] == 'confirmed' ? look.accent : t.danger))),
                const SizedBox(height: 14),
                MergeSemantics(
                  child: Wrap(
                    alignment: WrapAlignment.spaceBetween,
                    crossAxisAlignment: WrapCrossAlignment.end,
                    spacing: 12,
                    children: [
                      Padding(padding: const EdgeInsets.only(bottom: 4), child: Text('Total', style: tkText(size: 15, lineHeight: 1.4, color: t.muted))),
                      FittedBox(fit: BoxFit.scaleDown, child: Text(naira(kobo(o['total_kobo'])), maxLines: 1, style: tkOpenFigure(size: 28, color: t.text))),
                    ],
                  ),
                ),
                if (str(o['outside_ref']).isNotEmpty) Padding(padding: const EdgeInsets.only(top: 4), child: Text('The shop’s number: ${str(o['outside_ref'])}', style: tkText(size: 15, lineHeight: 1.4, color: t.muted))),
                if (off > 0) Padding(padding: const EdgeInsets.only(top: 4), child: Text('${naira(off)} taken off${str(o['discount_code']).isEmpty ? '' : ' with ${str(o['discount_code'])}'}', style: tkText(size: 15, lineHeight: 1.4, color: t.muted))),
                if (aside.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 6), child: Text(aside, style: tkText(size: 15, weight: 600, lineHeight: 1.4, color: o['call_why'] == 'not_now' ? t.muted : look.orangeInk))),
              ],
            ),
          ),
          if (deskDelivery(o).isNotEmpty || deskHold(o).isNotEmpty)
            TkPanel(
              inset: 56,
              children: [
                if (deskDelivery(o).isNotEmpty) TkListRow(icon: 'b-alert', iconColor: t.danger, title: 'Could not deliver', sub: deskDelivery(o), subLines: 3, chevron: false),
                if (deskHold(o).isNotEmpty) TkListRow(icon: 'b-alert', waits: true, title: deskHold(o), titleLines: 5, chevron: false),
              ],
            ),
          TkSection(
            title: str(b?['name']).isEmpty ? 'The buyer' : str(b?['name']),
            inset: 56,
            children: [
              if (phone.isNotEmpty)
                TkListRow(
                  icon: 'b-phone',
                  title: showPhone(phone),
                  titleLines: 2,
                  sub: 'Tap to call',
                  chevron: false,
                  trailing: ExcludeSemantics(
                    child: Container(
                      width: 46,
                      height: 46,
                      alignment: Alignment.center,
                      decoration: BoxDecoration(color: t.primary, shape: BoxShape.circle),
                      child: TkIcon('b-phone', size: 21, stroke: 1.9, color: t.primaryText),
                    ),
                  ),
                  onTap: () => callPhone(phone),
                  semanticsLabel: 'Call $phone',
                ),
              if (address.isNotEmpty || landmark.isNotEmpty) TkListRow(icon: 'b-pin', title: address.isEmpty ? landmark : address, titleLines: 5, sub: address.isEmpty ? '' : landmark, subLines: 3, chevron: false),
              if (message.isNotEmpty) TkListRow(icon: 'b-chat', title: '“$message”', titleLines: 8, chevron: false, semanticsLabel: 'They wrote: $message'),
            ],
          ),
          if (isNew)
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const SizedBox(height: 6),
                TkCta(label: 'Confirmed', icon: 'b-check', onTap: _busy ? null : () => _answer('confirmed')),
                const SizedBox(height: 10),
                if (large) ...[softly[0], const SizedBox(height: 10), softly[1]] else Row(children: [Expanded(child: softly[0]), const SizedBox(width: 10), Expanded(child: softly[1])]),
                const SizedBox(height: 6),
                Center(child: TkInWords(label: 'Cancelled', size: 16, danger: true, room: const EdgeInsets.symmetric(horizontal: 20, vertical: 13), onTap: _busy ? null : _cancel)),
              ],
            ),
          if (failed)
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const SizedBox(height: 6),
                if (mayRetry) ...[
                  TkCta(label: 'Try again', onTap: _busy ? null : () => _delivery('try_again')),
                  const SizedBox(height: 10),
                  TkSoftCta(label: 'Try on a day', onTap: _busy ? null : _retryOn),
                  const SizedBox(height: 6),
                ],
                Center(child: TkInWords(label: 'Close it', size: 16, danger: true, room: const EdgeInsets.symmetric(horizontal: 20, vertical: 13), onTap: _busy ? null : _close)),
              ],
            ),
        ],
      ],
    );
  }
}
