// What is made daily (a busy day, phase 5; docs/spec/busy-day.md, "Phase
// 5"): on an item's page, how it is sold (counted stock, made daily up to
// a limit, made to order up to a number a day, not limited), what is sold
// of it today, and We're out for today (its sheet: the orders that have
// it kept, the item taken off them, or declined); To make today, opened
// from the Orders tab; and the money to send back for items taken off
// paid orders.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/forms.dart' show TkStepper, errorWords;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/list.dart' show TkSoftButton;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/market.dart' show TkPickChip;
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/open.dart' show TkInWords, TkOpen, TkOpenLine;
import '../kit/open_money.dart' show TkMoneyTop, TkQuiet, TkSheetWords, showTkOpenSheet;
import '../kit/open_stock.dart' show TkDoneOf;
import '../kit/page.dart';
import '../kit/polling.dart';
import '../kit/sheet.dart';
import '../kit/shop_art.dart' show TkGoodsArt;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'groups.dart' show askSure;
import 'orders_settings.dart' show orderSettingsApi;
import 'order_places.dart' show pickOrderPlace;
import 'storefront_orders_page.dart' show StorefrontOrderPage;
import 'tools.dart' show tileLetters;
import 'words.dart' show naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map>().map((m) => m.cast<String, dynamic>()).toList();
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

String _item(String id) => '/v1/order-items/${Uri.encodeComponent(id)}';

/// The ways an item is sold, with their lines, as drawn.
const soldKinds = [
  ('counted', 'Counted stock', 'A count goes down with each sale', 'b-box'),
  ('daily', 'Made daily', 'Up to a number each day, back tomorrow', 'b-clock'),
  ('to_order', 'Made to order', 'Up to a number of orders a day', 'b-receipt'),
  ('unlimited', 'Not limited', 'Sold whenever it is ordered', 'b-tag'),
];

/// A made-daily item's day: "143 sold of 200 today", " · out for today".
String soldTodayLine(int sold, int limit, {bool out = false}) =>
    '${limit > 0 ? '$sold sold of $limit today' : '$sold sold today'}${out ? ' · out for today' : ''}';

/// A made-to-order item's day: "4 of 5 today".
String capTodayLine(int sold, int cap, {bool out = false}) => '${cap > 0 ? '$sold of $cap today' : '$sold today'}${out ? ' · out for today' : ''}';

/// An order's stage in words: "to accept", "waiting to be paid" (taken,
/// its money not in yet), "being made".
String orderStageWords(Object? stage) => switch (stage) {
  'to_accept' => 'to accept',
  'awaiting' => 'waiting to be paid',
  _ => 'being made',
};

/// "14 orders have it: 10 to accept, 1 waiting to be paid, 3 being made."
String ordersHaveIt(List<Map<String, dynamic>> orders) {
  final n = orders.length;
  final count = <String, int>{};
  for (final o in orders) {
    final w = orderStageWords(o['stage']);
    count[w] = (count[w] ?? 0) + 1;
  }
  final parts = [
    for (final w in const ['to accept', 'waiting to be paid', 'being made'])
      if ((count[w] ?? 0) > 0) '${count[w]} $w',
  ];
  return '${n == 1 ? '1 order has it' : '$n orders have it'}: ${parts.join(', ')}.';
}

/// The customers Remove gives money back to: the orders with something to
/// refund (a paid order the item is all of is declined, refunded whole).
int paidBack(List<Map<String, dynamic>> orders) => orders.where((o) => _int(o['refund_kobo']) > 0).length;

/// Remove's foot: "The rest of each order stays · ₦42,000 back to 6 paid
/// customers · each is told" (the money left out when none goes back);
/// for one order, "The rest of the order stays · ₦2,000 back to the
/// customer · the customer is told".
String removeFoot({required int n, required int paid, required int refundKobo}) => [
  n == 1 ? 'The rest of the order stays' : 'The rest of each order stays',
  if (refundKobo > 0 && paid > 0) '${naira(refundKobo)} back to ${n == 1 ? 'the customer' : paid == 1 ? '1 paid customer' : '$paid paid customers'}',
  n == 1 ? 'the customer is told' : 'each is told',
].join(' · ');

/// The out sheet's line for one who may not take the item off the orders.
const outKeptLine = 'The orders keep it. An owner or a manager can take it off them.';

/// The out sheet's line when the orders changed while it was open (the
/// server's 409).
const outChangedLine = 'The orders changed while you looked. Check them again.';

/// What We're out for today did, said in the toast: "Taken off 12
/// orders. 2 could not be: P-ABC123, P-DEF456".
String outDoneWords(String name, Map<String, dynamic> r) {
  final how = _str(r['orders']);
  final moved = (r['moved'] as List? ?? const []).length;
  final not = _maps(r['not_moved']);
  final done = switch (how) {
    'remove' => 'Taken off ${moved == 1 ? '1 order' : '$moved orders'}',
    'decline' => 'Declined ${moved == 1 ? '1 order' : '$moved orders'}',
    _ => '$name is out for today',
  };
  if (not.isEmpty) return done;
  final why = not.length == 1
      ? '${_str(not.single['reference'])}: ${_str(not.single['why'])}'
      : not.map((x) => _str(x['reference'])).join(', ');
  return '$done. ${not.length == 1 ? '1 could not be' : '${not.length} could not be'}: $why';
}

/// An order with the item, as a row: "Musa · 4 × Parfait", its reference,
/// paid or not at its end.
TkListRow itemOrderRow(Map<String, dynamic> o, String name, {VoidCallback? onTap, ({Color fill, Color ink})? paid}) {
  final who = _str(o['customer']).isEmpty ? 'A customer' : _str(o['customer']);
  final stage = orderStageWords(o['stage']);
  return TkListRow(
    key: ValueKey('has ${_str(o['reference'])}'),
    title: '$who · ${_int(o['quantity'])} × $name',
    titleLines: 2,
    letters: who,
    sub: '${_str(o['reference'])} · $stage',
    status: o['paid'] == true ? 'paid' : 'not paid',
    statusAccent: paid,
    chevron: false,
    onTap: onTap,
  );
}

/// How an item is sold, on its page (the product's form), for those who
/// work the orders: the choice of four (changed by those who run the
/// shop), its limit with what is sold today, what was made today (made
/// daily), and We're out for today or Back on sale today. Each change is
/// saved at once. Hidden where the server has none of it. With two or more
/// of the person's places in its day (`today`, theirs only, their first
/// first; phase 7), a place chip says which place out, back on sale and
/// made act at (`place_id`), the first until another is picked.
class HowItIsSold extends StatefulWidget {
  const HowItIsSold({super.key, required this.auth, required this.id, required this.name});
  final Auth auth;
  final String id;
  final String name;

  @override
  State<HowItIsSold> createState() => _HowItIsSoldState();
}

class _HowItIsSoldState extends State<HowItIsSold> {
  Map<String, dynamic>? _k;
  List<Map<String, dynamic>> _places = const [];
  bool _busy = false;

  /// The place picked on the place chip (null: today's first).
  String? _picked;

  Auth get _auth => widget.auth;
  bool get _sets => _auth.can('storefront.manage');

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    final t = _auth.transport;
    await Future.wait([
      () async {
        try {
          final r = _map(await t.send('GET', '${_item(widget.id)}/kind'));
          if (mounted && _str(r['kind']).isNotEmpty) setState(() => _k = r);
        } on Object catch (_) {
          // Not on this server: no section.
        }
      }(),
      () async {
        try {
          final r = _map(await t.send('GET', orderSettingsApi));
          if (mounted) setState(() => _places = _maps(r['places']));
        } on Object catch (_) {
          // One place, unnamed.
        }
      }(),
    ]);
  }

  /// Its sheets, in the look of the page it is on.
  Future<T?> _asked<T>(WidgetBuilder sheet) => (TkOpen.on(context) ? showTkOpenSheet<T> : showTkSheet<T>)(context, sheet);

  List<Map<String, dynamic>> get _today => _maps(_k?['today']);

  /// The main place's id: the settings' main, else today's first.
  String get _main {
    final m = _places.where((p) => p['main'] == true).firstOrNull;
    return _str(m?['id']).isNotEmpty ? _str(m!['id']) : _str(_today.firstOrNull?['place_id']);
  }

  Map<String, dynamic> _day(String place) => _today.where((d) => d['place_id'] == place).firstOrNull ?? const {};

  /// The place out, back on sale and made act at: the one picked while it
  /// is still in today's, else today's first (the person's first place),
  /// else the main one.
  String get _at {
    final picked = _picked;
    if (picked != null && _today.any((d) => d['place_id'] == picked)) return picked;
    final first = _str(_today.firstOrNull?['place_id']);
    return first.isNotEmpty ? first : _main;
  }

  /// Whether the place is chosen: two or more of the person's places.
  bool get _choosing => _today.length > 1;

  /// A place's name, from the settings ('' when not known).
  String _name(String id) => _str(_places.where((p) => _str(p['id']) == id).firstOrNull?['name']);

  /// The place named where the business has several ('' with one).
  String get _atName => _places.length > 1 ? _name(_at) : '';

  /// The place sent with out, back on sale and made: only when chosen.
  String? get _sendPlace => _choosing && _at.isNotEmpty ? _at : null;

  bool get _out => _day(_at)['out'] == true;

  Map<String, int> get _limits => {for (final e in _map(_k?['limits']).entries) e.key: _int(e.value)};

  Future<void> _put(Map<String, dynamic> body, String said) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final r = _map(await _auth.transport.send('PUT', '${_item(widget.id)}/kind', body: body));
      if (!mounted) return;
      setState(() => _k = {...?_k, 'day_cap': null, 'limits': null, ...r});
      showTkToast(context, said);
      unawaited(_load());
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  void _pick(String kind) {
    if (kind == _str(_k?['kind'])) return;
    final words = soldKinds.firstWhere((k) => k.$1 == kind).$2;
    unawaited(_put({
      'kind': kind,
      if (kind == 'daily' && _limits.isNotEmpty) 'limits': _limits,
      if (kind == 'to_order' && _int(_k?['day_cap']) > 0) 'day_cap': _int(_k?['day_cap']),
    }, '${widget.name}: ${words.toLowerCase()}'));
  }

  Future<void> _limit(String place, String title) async {
    final now = _limits[place] ?? 0;
    final n = await _asked<int>((_) => CountSheet(title: title, label: 'Each day', value: now, none: 'No limit'));
    if (n == null || n == now || !mounted) return;
    final limits = {..._limits, place: n}..removeWhere((_, v) => v <= 0);
    await _put({'kind': 'daily', if (limits.isNotEmpty) 'limits': limits}, n > 0 ? 'Up to $n a day' : 'No daily limit');
  }

  Future<void> _cap() async {
    final now = _int(_k?['day_cap']);
    final n = await _asked<int>((_) => CountSheet(title: 'Most a day', label: 'Orders a day', value: now, none: 'No limit'));
    if (n == null || n == now || !mounted) return;
    await _put({'kind': 'to_order', if (n > 0) 'day_cap': n}, n > 0 ? 'Up to $n orders a day' : 'No limit a day');
  }

  /// We're out for today: its sheet; done, what it did in the toast.
  Future<void> _markOut() async {
    // With several places it is out at the one shown (the person's first,
    // or the one picked); the sheet names it.
    final place = _atName.isEmpty ? null : _atName;
    final r = await _asked<Map<String, dynamic>>((_) => ItemOutSheet(auth: _auth, id: widget.id, name: widget.name, place: place, placeId: _sendPlace));
    if (r == null || !mounted) return;
    final hand = _int(r['refund_hand_kobo']);
    final done = outDoneWords(widget.name, r);
    showTkToast(
      context,
      hand > 0 ? '$done. ${naira(hand)} to send back by hand' : done,
      error: _maps(r['not_moved']).isNotEmpty,
      action: hand > 0 ? 'See' : null,
      onAction: hand > 0 ? () => unawaited(tkPush<void>(context, PartRefundsPage(auth: _auth, backLabel: 'Back to ${widget.name}'))) : null,
    );
    unawaited(_load());
  }

  Future<void> _backOn() async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final at = _sendPlace;
      await _auth.transport.send('DELETE', '${_item(widget.id)}/out', query: {'place': ?at});
      if (mounted) showTkToast(context, '${widget.name} is on sale again today${at == null || _atName.isEmpty ? '' : ' at $_atName'}');
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// What was made today at the place, corrected on its sheet: the count
  /// read again just before, so the change sent is from the count as it is.
  Future<void> _madeToday() async {
    if (_busy) return;
    final at = _sendPlace;
    final n = await _asked<int>(
      (_) => CountSheet(title: _atName.isEmpty ? 'Made today' : 'Made today at $_atName', label: widget.name, value: _int(_day(_at)['made'])),
    );
    if (n == null || !mounted) return;
    setState(() => _busy = true);
    try {
      final r = _map(await _auth.transport.send('GET', '${_item(widget.id)}/kind'));
      if (!mounted) return;
      setState(() => _k = r);
      final now = _int(_day(_at)['made']);
      if (n != now) {
        final got = _map(await _auth.transport.send('POST', '${_item(widget.id)}/made', body: {'add': n - now, 'place_id': ?at}));
        if (!mounted) return;
        showTkToast(context, '${widget.name}: ${_int(got['made'])} made today${_atName.isEmpty ? '' : ' at $_atName'}');
      } else {
        showTkToast(context, '${widget.name}: $now made today');
      }
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// The place chip tapped: the person's places in today's.
  Future<void> _choosePlace() async {
    final pick = await pickOrderPlace(
      context,
      places: [
        for (final d in _today) {'id': _str(d['place_id']), 'name': _name(_str(d['place_id'])).isEmpty ? 'A place' : _name(_str(d['place_id']))},
      ],
      now: _at,
    );
    if (pick != null && mounted) setState(() => _picked = pick);
  }

  @override
  Widget build(BuildContext context) {
    final k = _k;
    if (k == null) return const SizedBox.shrink();
    final kind = _str(k['kind']);
    final several = _places.length > 1;
    final main = _main;
    final at = _at;
    final atName = _atName;
    Widget choice((String, String, String, String) c) => Semantics(
      checked: kind == c.$1,
      child: TkListRow(
        key: ValueKey('sold ${c.$1}'),
        title: c.$2,
        sub: c.$3,
        subLines: 2,
        icon: c.$4,
        chevron: false,
        trailing: TkTick(kind == c.$1),
        onTap: _sets && !_busy ? () => _pick(c.$1) : null,
      ),
    );
    Widget limitRow(String place, String title) {
      final d = _day(place);
      final n = _limits[place] ?? 0;
      return TkListRow(
        key: ValueKey('limit $place'),
        title: title,
        sub: soldTodayLine(_int(d['sold']), n, out: d['out'] == true),
        subLines: 2,
        icon: several ? 'b-store' : 'b-gauge',
        amount: n > 0 ? '$n' : 'None',
        chevron: false,
        semanticsLabel: _sets ? '$title: ${n > 0 ? '$n' : 'none'}. Change it' : null,
        onTap: _sets && !_busy ? () => unawaited(_limit(place, several ? 'Daily limit at $title' : 'Daily limit')) : null,
      );
    }

    if (TkOpen.on(context)) return _open(context, kind: kind, several: several, main: main, at: at, atName: atName);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkFormGroup(title: 'How it is sold', children: [for (final c in soldKinds) choice(c)]),
        if (kind == 'daily') ...[
          const SizedBox(height: 12),
          TkFormGroup(
            title: several ? 'Daily limit' : null,
            children: [
              if (several)
                for (final p in _places) limitRow(_str(p['id']), _str(p['name']))
              else
                limitRow(main, 'Daily limit'),
            ],
          ),
        ],
        if (kind == 'to_order') ...[
          const SizedBox(height: 12),
          TkFormGroup(
            children: [
              TkListRow(
                key: const ValueKey('cap'),
                title: 'Most a day',
                sub: capTodayLine(_int(_day(at)['sold']), _int(k['day_cap']), out: _out),
                subLines: 2,
                icon: 'b-gauge',
                amount: _int(k['day_cap']) > 0 ? '${_int(k['day_cap'])}' : 'None',
                chevron: false,
                semanticsLabel: _sets ? 'Most a day: ${_int(k['day_cap']) > 0 ? '${_int(k['day_cap'])}' : 'none'}. Change it' : null,
                onTap: _sets && !_busy ? () => unawaited(_cap()) : null,
              ),
            ],
          ),
        ],
        const SizedBox(height: 12),
        // Two or more of the person's places: which one out, back on sale
        // and made act at.
        if (_choosing && atName.isNotEmpty) ...[
          Align(
            alignment: Alignment.centerLeft,
            child: TkPickChip(words: 'Place: $atName', said: 'Place: $atName. Change the place', onTap: () => unawaited(_choosePlace())),
          ),
          const SizedBox(height: 4),
        ],
        if (kind == 'daily') ...[
          TkFormGroup(
            children: [
              TkListRow(
                key: const ValueKey('made today'),
                title: atName.isEmpty ? 'Made today' : 'Made today at $atName',
                titleLines: 2,
                icon: 'b-check',
                amount: '${_int(_day(at)['made'])}',
                chevron: false,
                semanticsLabel: 'Made today${atName.isEmpty ? '' : ' at $atName'}: ${_int(_day(at)['made'])}. Change it',
                onTap: _busy ? null : () => unawaited(_madeToday()),
              ),
            ],
          ),
          const SizedBox(height: 12),
        ],
        Align(
          alignment: Alignment.centerLeft,
          // As the form's own buttons (Sizes and colours' Set up).
          child: _out
              ? TkSoftButton(label: 'Back on sale today', semanticsLabel: 'Put ${widget.name} back on sale today', onTap: _busy ? null : () => unawaited(_backOn()))
              : TkSoftButton(label: 'We’re out for today', semanticsLabel: '${widget.name}: we’re out for today', onTap: _busy ? null : () => unawaited(_markOut())),
        ),
      ],
    );
  }

  /// The open look: the four ways with a round tick, then today: how many are
  /// sold of the limit, its limit and what was made, each with Change, and
  /// We're out for today in red words.
  Widget _open(BuildContext context, {required String kind, required bool several, required String main, required String at, required String atName}) {
    final d = _day(at);
    final sold = _int(d['sold']);
    final cap = kind == 'daily' ? (_limits[at] ?? 0) : (kind == 'to_order' ? _int(_k?['day_cap']) : 0);
    Widget change(String key, String title, String sub, String figure, String said, VoidCallback? onTap) => TkListRow(
      key: ValueKey(key),
      leading: const SizedBox(width: 0),
      title: title,
      titleLines: 2,
      sub: sub,
      subLines: 2,
      amount: figure,
      chevron: false,
      semanticsLabel: onTap == null ? null : said,
      trailing: onTap == null ? null : TkInWords(label: 'Change', size: 15, onTap: onTap),
      onTap: onTap,
    );
    Widget limitRow(String place, String title, String sub) {
      final n = _limits[place] ?? 0;
      return change('limit $place', title, sub, n > 0 ? '$n' : 'None', '$title: ${n > 0 ? '$n' : 'none'}. Change it', _sets && !_busy ? () => unawaited(_limit(place, several ? 'Daily limit at $title' : 'Daily limit')) : null);
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSection(
          title: 'How it is sold',
          inset: 56,
          children: [
            for (final c in soldKinds)
              Semantics(
                checked: kind == c.$1,
                child: TkListRow(
                  key: ValueKey('sold ${c.$1}'),
                  title: c.$2,
                  sub: c.$3,
                  subLines: 2,
                  icon: c.$4,
                  chevron: false,
                  trailing: TkRoundTick(kind == c.$1),
                  onTap: _sets && !_busy ? () => _pick(c.$1) : null,
                ),
              ),
          ],
        ),
        const SizedBox(height: 12),
        TkSection(
          title: 'Today',
          inset: 12,
          trailing: _choosing && atName.isNotEmpty ? TkPickChip(words: 'Place: $atName', said: 'Place: $atName. Change the place', onTap: () => unawaited(_choosePlace())) : null,
          lead: kind == 'daily' || kind == 'to_order'
              ? TkDoneOf(figure: '$sold', words: cap > 0 ? 'sold of $cap' : 'sold', late: _out ? 'out for today' : '', share: cap > 0 ? sold / cap : null)
              : null,
          children: [
            if (kind == 'daily' && several)
              for (final p in _places)
                limitRow(_str(p['id']), _str(p['name']), 'Daily limit · ${soldTodayLine(_int(_day(_str(p['id']))['sold']), _limits[_str(p['id'])] ?? 0, out: _day(_str(p['id']))['out'] == true)}')
            else if (kind == 'daily')
              limitRow(main, 'Daily limit', 'Most a day'),
            if (kind == 'to_order')
              change(
                'cap',
                'Most a day',
                'Orders of it',
                _int(_k?['day_cap']) > 0 ? '${_int(_k?['day_cap'])}' : 'None',
                'Most a day: ${_int(_k?['day_cap']) > 0 ? '${_int(_k?['day_cap'])}' : 'none'}. Change it',
                _sets && !_busy ? () => unawaited(_cap()) : null,
              ),
            if (kind == 'daily')
              change(
                'made today',
                atName.isEmpty ? 'Made today' : 'Made today at $atName',
                '',
                '${_int(d['made'])}',
                'Made today${atName.isEmpty ? '' : ' at $atName'}: ${_int(d['made'])}. Change it',
                _busy ? null : () => unawaited(_madeToday()),
              ),
            Align(
              alignment: Alignment.centerLeft,
              child: Padding(
                padding: const EdgeInsets.fromLTRB(4, 15, 4, 8),
                child: _out
                    ? TkInWords(flush: true, size: 16, label: 'Back on sale today', semantics: 'Put ${widget.name} back on sale today', onTap: _busy ? null : () => unawaited(_backOn()))
                    : TkInWords(flush: true, danger: true, size: 16, label: 'We’re out for today', semantics: '${widget.name}: we’re out for today', onTap: _busy ? null : () => unawaited(_markOut())),
              ),
            ),
          ],
        ),
      ],
    );
  }
}

/// A number typed or stepped (a daily limit, what was made): Save gives
/// it back; [none] says what nought means.
class CountSheet extends StatefulWidget {
  const CountSheet({super.key, required this.title, required this.label, required this.value, this.none});
  final String title;
  final String label;
  final int value;
  final String? none;

  @override
  State<CountSheet> createState() => _CountSheetState();
}

class _CountSheetState extends State<CountSheet> {
  late int _n = widget.value;

  @override
  Widget build(BuildContext context) => TkOpen.on(context) ? _open(context) : TkFormSheet(
    title: widget.title,
    action: 'Save',
    onAction: () => Navigator.of(context).pop(_n),
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          TkListRow(
            title: widget.label,
            sub: _n == 0 && widget.none != null ? widget.none! : '',
            icon: 'b-gauge',
            chevron: false,
            merge: false,
            trailing: TkStepper(label: widget.label, value: _n, onChanged: (n) => setState(() => _n = n)),
          ),
        ],
      ),
    ],
  );

  Widget _open(BuildContext context) => TkFormSheet(
    title: widget.title,
    fit: true,
    secondUnder: true,
    action: 'Save',
    onAction: () => Navigator.of(context).pop(_n),
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      const SizedBox(height: 2),
      Text(widget.label, textAlign: TextAlign.center, style: tkText(size: 15, color: TkTheme.tokens(context).muted)),
      TkStepper(
        label: widget.label,
        big: true,
        value: _n,
        onChanged: (n) => setState(() => _n = n),
        under: widget.none == null ? null : Text(_n == 0 ? widget.none! : 'most a day', textAlign: TextAlign.center, style: tkText(size: 15, color: TkTheme.tokens(context).muted)),
      ),
    ],
  );
}

/// We're out for today: the orders not made yet that have it, and what to
/// do with them. Who runs the shop: Remove it from all (the rest of each
/// stays, what was paid over goes back), Decline all, or only mark it out,
/// the orders kept; anyone else, and with no orders: Mark out for today,
/// the orders kept (told who can take it off them). Remove and Decline
/// send what was shown (`expect_count`, `expect_refund_kobo`): changed
/// meanwhile, the server refuses (409) and the sheet reads the orders
/// again and says so. [place] names the place it is out at (with several);
/// [placeId] is that place, sent (its orders read there, out there) when
/// the person chose it among theirs. Gives back what the server did.
class ItemOutSheet extends StatefulWidget {
  const ItemOutSheet({super.key, required this.auth, required this.id, required this.name, this.place, this.placeId});
  final Auth auth;
  final String id;
  final String name;
  final String? place;
  final String? placeId;

  @override
  State<ItemOutSheet> createState() => _ItemOutSheetState();
}

class _ItemOutSheetState extends State<ItemOutSheet> {
  Map<String, dynamic>? _r;
  String? _error;

  /// What is being sent (keep, remove, decline): its button says so.
  String? _doing;

  /// The orders changed while the sheet was open (the server's 409).
  bool _changed = false;

  bool get _sets => widget.auth.can('storefront.manage');

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    if (_error != null) setState(() => _error = null);
    try {
      final r = _map(await widget.auth.transport.send('GET', '${_item(widget.id)}/orders', query: {'place': ?widget.placeId}));
      if (mounted) setState(() => (_r = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => (_r = null, _error = errorWords(e)));
    }
  }

  Future<void> _go(String how) async {
    if (_doing != null) return;
    final r = _r;
    final orders = _maps(r?['orders']);
    final n = orders.length;
    if (how == 'decline') {
      final sure = await askSure(
        context,
        title: n == 1 ? 'Decline the order?' : 'Decline all $n?',
        body: n == 1 ? 'It is declined or cancelled, refunded if paid, and the customer is told.' : 'Each is declined or cancelled, refunded where paid, and told.',
        ok: n == 1 ? 'Decline the order' : 'Decline all $n',
        danger: true,
        icon: 'b-bag',
      );
      if (!sure || !mounted || _doing != null) return;
    }
    setState(() => (_doing = how, _changed = false));
    try {
      final body = {
        'orders': how,
        'place_id': ?widget.placeId,
        // What the person was shown: changed meanwhile, the server refuses.
        if (how != 'keep' && r != null) ...{'expect_count': r['count'] is num ? _int(r['count']) : n, 'expect_refund_kobo': _int(r['refund_kobo'])},
      };
      final got = _map(await widget.auth.transport.send('POST', '${_item(widget.id)}/out', body: body));
      if (mounted) Navigator.of(context).pop({...got, 'orders': _str(got['orders']).isEmpty ? how : got['orders']});
    } on ApiError catch (e) {
      if (!mounted) return;
      if (e.status == 409) {
        // Not acted on: the orders as they are now, and why.
        setState(() => (_doing = null, _changed = true));
        await _load();
        return;
      }
      setState(() => _doing = null);
      showTkToast(context, errorWords(e), error: true);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _doing = null);
      showTkToast(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final r = _r;
    final orders = _maps(r?['orders']);
    final n = orders.length;
    final name = widget.name;
    final acts = _sets && n > 0;
    final doing = _doing;
    final open = TkOpen.on(context);
    final idle = doing == null;
    final line = r == null
        ? null
        : 'It shows sold out in your shop until tomorrow.${n == 0 ? '' : ' ${ordersHaveIt(orders)}'}';
    Widget foot(String words) => Padding(
      padding: const EdgeInsets.fromLTRB(4, 0, 4, 10),
      child: Text(words, textAlign: TextAlign.center, style: tkText(size: open ? 15 : 13.5, lineHeight: open ? 1.42 : 1.35, color: t.muted)),
    );
    // Mark out for today, the orders kept: also while they cannot be read.
    final keep = TkCta(
      label: doing == 'keep' ? 'Marking…' : 'Mark out for today',
      waits: false,
      onTap: idle && (r != null || _error != null) ? () => unawaited(_go('keep')) : null,
    );
    final Widget footer;
    if (acts) {
      footer = Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          foot(removeFoot(n: n, paid: paidBack(orders), refundKobo: _int(r!['refund_kobo']))),
          TkCta(
            label: doing == 'remove' ? 'Removing…' : (n == 1 ? 'Remove $name from the order' : 'Remove $name from all $n'),
            waits: false,
            onTap: idle ? () => unawaited(_go('remove')) : null,
          ),
          const SizedBox(height: 4),
          Center(
            child: TkTextButton(
              label: doing == 'decline' ? 'Declining…' : (n == 1 ? 'Decline the order' : 'Decline all $n'),
              lines: 2,
              danger: open,
              onTap: idle ? () => unawaited(_go('decline')) : null,
            ),
          ),
          Center(
            child: TkTextButton(
              label: doing == 'keep' ? 'Marking…' : 'Only mark it out; keep the orders',
              lines: 2,
              onTap: idle ? () => unawaited(_go('keep')) : null,
            ),
          ),
        ],
      );
    } else if (n > 0) {
      footer = Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [foot(outKeptLine), keep],
      );
    } else {
      footer = keep;
    }
    final place = widget.place;
    return TkAppLook(
      child: TkSheet(
        fit: open,
        title: place == null || place.isEmpty ? '$name is out for today' : '$name is out for today at $place',
        bareFooter: true,
        body: ListView(
          shrinkWrap: open,
          padding: EdgeInsets.fromLTRB(open ? 16 : 14, 0, open ? 16 : 14, 16),
          children: [
            if (_changed) ...[
              TkCallout(leading: TkIcon('b-alert', size: 22, color: look.orange), color: look.orange, title: outChangedLine),
              const SizedBox(height: 12),
            ],
            if (_error != null && r == null) ...[
              Text(_error!, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
              Align(
                alignment: Alignment.centerLeft,
                child: TkTextButton(label: 'Try again', semantics: 'Read the orders with $name again', onTap: () => unawaited(_load())),
              ),
            ] else if (r == null)
              const TkSkeleton(rows: 2, label: 'Loading the orders…')
            else ...[
              if (open) TkSheetWords(line!) else Text(line!, style: tkText(size: 15, lineHeight: 1.45, color: t.text)),
              if (n > 0) ...[
                const SizedBox(height: 12),
                TkSection(inset: 66, children: [for (final o in orders.take(3)) itemOrderRow(o, name, paid: open && o['paid'] == true ? (fill: look.lime, ink: look.accent) : null)]),
                if (n > 3)
                  Align(
                    alignment: Alignment.centerLeft,
                    child: TkTextButton(
                      label: 'See all $n',
                      semantics: 'See all $n orders with $name',
                      onTap: () => unawaited(tkPush<void>(context, ItemOrdersPage(auth: widget.auth, name: name, orders: orders))),
                    ),
                  ),
                if (open) const Padding(padding: EdgeInsets.fromLTRB(4, 8, 4, 0), child: TkOpenLine(dashed: true)),
              ],
            ],
          ],
        ),
        footer: footer,
      ),
    );
  }
}

/// Every order not made yet that has the item.
class ItemOrdersPage extends StatelessWidget {
  const ItemOrdersPage({super.key, required this.auth, required this.name, required this.orders});
  final Auth auth;
  final String name;
  final List<Map<String, dynamic>> orders;

  @override
  Widget build(BuildContext context) => TkPageScreen(
    title: 'Orders with $name',
    sub: orders.length == 1 ? '1 order' : '${orders.length} orders',
    backLabel: 'Back to $name',
    children: [
      TkSection(
        children: [
          for (final o in orders)
            itemOrderRow(
              o,
              name,
              onTap: o['kind'] == 'trade'
                  ? null
                  : () => unawaited(tkPush<void>(context, StorefrontOrderPage(auth: auth, reference: _str(o['reference']), backLabel: 'Back to the orders'))),
            ),
        ],
      ),
    ],
  );
}

/// To make today's words for a made-daily item, one short line that adds
/// up: "177 of 200 made · sold out", "10 of 40 made · 40 sold"; how many
/// sold said when not all of them, Out for today when it is.
String madeLine(Map<String, dynamic> it) {
  final made = _int(it['made']);
  final limit = _int(it['limit']);
  final sold = _int(it['sold']);
  final allSold = it['sold_out'] == true && limit > 0 && sold >= limit;
  return [
    '$made of ${made + _int(it['to_make'])} made',
    if (allSold) 'sold out' else limit > 0 ? '$sold of $limit sold' : '$sold sold',
    if (it['out'] == true) 'out for today' else if (it['sold_out'] == true && !allSold) 'sold out',
  ].join(' · ');
}

/// To make today under All places: made is recorded at one place.
const toMakeAllLine = 'Pick a place to record what was made.';

/// "Next: K••• · P-ABC123", the first of the next jobs.
String nextLine(Map<String, dynamic> it) {
  final next = _maps(it['next']).firstOrNull;
  if (next == null) return 'Nothing waiting';
  return 'Next: ${_str(next['customer']).isEmpty ? 'a customer' : _str(next['customer'])} · ${_str(next['reference'])}';
}

/// To make today, from the Orders tab: what is made daily (made, still to
/// make, sold of its limit, with +10 made), what is made to order (taken
/// of its cap, the next job) and the counted stock sold today with how
/// many are left. Read again every 15 seconds while open. With two or
/// more places the person works, a place chip under the head (phase 7):
/// the server's place first (`place_id`: theirs, or the main one), then
/// the one picked, whose counts +10 made adds to; or All places
/// (`?place=all`, the counts of every place they work added up), where
/// nothing made is recorded (made is counted at one place): a line says
/// to pick a place for that.
class ToMakePage extends StatelessWidget {
  const ToMakePage({super.key, required this.auth});
  final Auth auth;

  // The open look, whatever opens it.
  @override
  Widget build(BuildContext context) => TkOpen(child: _ToMakePageOpen(this));
}

class _ToMakePageOpen extends StatefulWidget {
  const _ToMakePageOpen(this.page);
  final ToMakePage page;

  @override
  State<_ToMakePageOpen> createState() => _ToMakePageState();
}

class _ToMakePageState extends State<_ToMakePageOpen> with Polling {
  ToMakePage get _page => widget.page;
  List<Map<String, dynamic>>? _items;
  List<Map<String, dynamic>> _places = const [];

  /// The places the person works (settings' `my_places`; absent, all).
  List<String>? _mine;

  /// The place shown: the server's until one is picked; [allPlaces] for
  /// every place the person works, together.
  String _place = '';

  /// The place chip's All places, as asked of the server (`?place=all`).
  static const allPlaces = 'all';

  bool get _all => _place == allPlaces;
  String? _error;
  final _adding = <String>{};

  Auth get _auth => _page.auth;

  /// The places the person may pick from.
  List<Map<String, dynamic>> get _picks => [
    for (final p in _places)
      if (_mine == null || _mine!.contains(_str(p['id']))) p,
  ];

  Map<String, String> get _at => {'place': ?(_place.isEmpty ? null : _place)};

  @override
  void initState() {
    super.initState();
    unawaited(_load(first: true));
    startPolling(const Duration(seconds: 15), () => unawaited(_load()));
  }

  Future<void> _load({bool first = false}) async {
    final t = _auth.transport;
    await Future.wait([
      () async {
        try {
          final asked = _place;
          final r = _map(await t.send('GET', '/v1/orders/to-make', query: _at));
          if (!mounted || asked != _place) return;
          setState(() {
            _items = _maps(r['items']);
            _error = null;
            if (_place.isEmpty) _place = r['all'] == true ? allPlaces : _str(r['place_id']);
          });
        } on Object catch (e) {
          if (mounted && _items == null) setState(() => _error = errorWords(e));
        }
      }(),
      if (first)
        () async {
          try {
            final r = _map(await t.send('GET', orderSettingsApi));
            if (mounted) setState(() => (_places = _maps(r['places']), _mine = r['my_places'] is List ? (r['my_places'] as List).whereType<String>().toList() : null));
          } on Object catch (_) {
            // One place, unnamed.
          }
        }(),
    ]);
  }

  /// +10 made, or a count corrected: the new count from the server.
  Future<void> _made(Map<String, dynamic> it, int add) async {
    final id = _str(it['product_id']);
    // Made is counted at one place: never under All places.
    if (add == 0 || _all || !_adding.add(id)) return;
    setState(() {});
    try {
      final r = _map(await _auth.transport.send('POST', '${_item(id)}/made', body: {'add': add, if (_place.isNotEmpty) 'place_id': _place}));
      if (!mounted) return;
      final made = _int(r['made']);
      setState(() {
        _items = [
          for (final x in _items ?? const <Map<String, dynamic>>[])
            _str(x['product_id']) == id ? {...x, 'made': made, 'to_make': _int(x['sold']) - made > 0 ? _int(x['sold']) - made : 0} : x,
        ];
      });
      showTkToast(context, '${_str(it['name'])}: $made made today');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      _adding.remove(id);
      if (mounted) setState(() {});
    }
  }

  /// A count corrected: what is made now read again just before, so the
  /// change sent is from the count as it is (the kitchen may have added
  /// since the sheet opened), and the server's count shown.
  Future<void> _correct(Map<String, dynamic> it) async {
    final id = _str(it['product_id']);
    if (_all) return;
    final n = await showTkOpenSheet<int>(context, (_) => CountSheet(title: 'Made today', label: _str(it['name']), value: _int(it['made'])));
    if (n == null || !mounted || !_adding.add(id)) return;
    setState(() {});
    final int now;
    try {
      final r = _map(await _auth.transport.send('GET', '/v1/orders/to-make', query: _at));
      if (!mounted) return;
      final items = _maps(r['items']);
      final fresh = items.where((x) => _str(x['product_id']) == id).firstOrNull;
      setState(() => _items = items);
      if (fresh == null) return;
      now = _int(fresh['made']);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
      return;
    } finally {
      _adding.remove(id);
      if (mounted) setState(() {});
    }
    if (n == now) {
      showTkToast(context, '${_str(it['name'])}: $now made today');
      return;
    }
    await _made(it, n - now);
  }

  Widget _goods(String name) => TkGoodsArt(name, letters: tileLetters(name), side: 46);

  Widget _daily(Map<String, dynamic> it) {
    final look = TkLook.of(context);
    final name = _str(it['name']);
    final limit = _int(it['limit']);
    final sold = _int(it['sold']);
    final made = _int(it['made']);
    final whole = [limit, sold, made, 1].reduce((a, b) => a > b ? a : b);
    final id = _str(it['product_id']);
    final big = MediaQuery.textScalerOf(context).scale(10) > 13;
    // Under All places nothing made is recorded: no +10, no correction.
    final add = _all
        ? null
        : TkSmallButton(
            label: '+10 made',
            semantics: '10 more $name made',
            onPressed: _adding.contains(id) ? null : () => unawaited(_made(it, 10)),
          );
    return TkListRow(
      key: ValueKey('make $id'),
      title: name,
      leading: _goods(name),
      titleLines: 2,
      sub: madeLine(it),
      subLines: 6,
      chevron: false,
      merge: false,
      level: (made > sold ? sold : made) / whole,
      levelAfter: _int(it['to_make']) / whole,
      levelColor: look.on,
      semanticsLabel: _all ? null : 'Correct how many $name were made',
      onTap: _all ? null : () => unawaited(_correct(it)),
      // At large text beside the words it would squeeze them: under them.
      trailing: big ? null : add,
      foot: big ? add : null,
    );
  }

  Widget _toOrder(Map<String, dynamic> it) => TkListRow(
    key: ValueKey('make ${_str(it['product_id'])}'),
    title: _str(it['name']),
    leading: _goods(_str(it['name'])),
    titleLines: 2,
    sub: nextLine(it),
    subLines: 4,
    chevron: false,
    amount: _int(it['limit']) > 0 ? '${_int(it['sold'])} of ${_int(it['limit'])}' : '${_int(it['sold'])}',
    amountSub: it['out'] == true ? 'today, out for today' : 'today',
  );

  Widget _counted(Map<String, dynamic> it) => TkListRow(
    key: ValueKey('make ${_str(it['product_id'])}'),
    title: _str(it['name']),
    leading: _goods(_str(it['name'])),
    titleLines: 2,
    sub: [
      '${_int(it['sold'])} sold today',
      if (it['out'] == true) 'Out for today',
    ].join(' · '),
    subLines: 4,
    chevron: false,
    amount: it['left'] == null ? null : '${_int(it['left'])} left',
  );

  /// The place chip tapped: All places, then the person's places.
  Future<void> _choosePlace() async {
    final got = await pickOrderPlace(context, places: _picks, now: _all ? '' : _place, all: true);
    if (got == null || !mounted) return;
    final pick = got.isEmpty ? allPlaces : got;
    if (pick == _place) return;
    setState(() => (_place = pick, _items = null, _error = null));
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    final items = _items;
    final picks = _picks;
    final shown = _places.where((p) => _str(p['id']) == _place).firstOrNull ?? _places.where((p) => p['main'] == true).firstOrNull;
    final chip = _all ? 'All places' : _str(shown?['name']);
    List<Map<String, dynamic>> of(String kind) => [
      for (final it in items ?? const <Map<String, dynamic>>[])
        if (it['kind'] == kind) it,
    ];
    final daily = of('daily'), toOrder = of('to_order'), counted = of('counted'), other = of('unlimited');
    return TkPageScreen(
      title: 'To make today',
      sub: _places.length > 1 && picks.length < 2 && shown != null ? _str(shown['name']) : null,
      under: picks.length < 2 || (shown == null && !_all)
          ? null
          : Padding(
              padding: const EdgeInsets.fromLTRB(20, 2, 20, 6),
              child: Align(
                alignment: Alignment.centerLeft,
                child: TkInWords(label: 'Place: $chip', size: 15.5, flush: true, caret: true, semantics: 'Place: $chip. Change the place', onTap: () => unawaited(_choosePlace())),
              ),
            ),
      backLabel: 'Back to Orders',
      onRefresh: _load,
      children: [
        if (items == null && _error != null) TkSection(empty: _error, children: const []),
        if (items == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading what to make…'),
        if (items != null && items.isEmpty) const TkSection(empty: 'Nothing to make today yet', children: []),
        if (daily.isNotEmpty) TkSection(title: 'Made daily', children: [for (final it in daily) _daily(it)]),
        if (daily.isNotEmpty && _all)
          const TkQuiet(toMakeAllLine),
        if (toOrder.isNotEmpty) TkSection(title: 'Made to order', children: [for (final it in toOrder) _toOrder(it)]),
        if (counted.isNotEmpty) TkSection(title: 'Counted stock', children: [for (final it in counted) _counted(it)]),
        if (other.isNotEmpty) TkSection(title: 'Not limited', children: [for (final it in other) _counted(it)]),
      ],
    );
  }
}

/// A part refund still ours to send by hand: owed by hand, or a card
/// refund that failed (one going back to a card is on its way).
bool partRefundToSend(Map<String, dynamic> x) => x['status'] == 'failed' || (x['status'] == 'due' && x['how'] != 'card');

/// The Orders tab's note: "₦3,500 to send back to 2 customers"; null when
/// nothing is to send.
String? partRefundsWords(List<Map<String, dynamic>> list) {
  final due = list.where(partRefundToSend).toList();
  if (due.isEmpty) return null;
  final kobo = due.fold<int>(0, (s, x) => s + _int(x['amount_kobo']));
  final who = due.map((x) => _str(x['reference'])).toSet().length;
  return '${naira(kobo)} to send back to ${who == 1 ? '1 customer' : '$who customers'}';
}

/// The Orders tab's note of money to send back, opening its page.
class PartRefundsCallout extends StatelessWidget {
  const PartRefundsCallout({super.key, required this.words, required this.onTap});
  final String words;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => TkCallout(
    leading: TkSquare('b-refund', color: TkLook.of(context).teal),
    title: words,
    color: TkLook.of(context).teal,
    button: 'See',
    semantics: 'See the money to send back',
    onPressed: onTap,
  );
}

/// Money to send back for items taken off paid orders: each with its
/// item, order and amount, and Sent once it has gone back by hand.
class PartRefundsPage extends StatelessWidget {
  const PartRefundsPage({super.key, required this.auth, this.backLabel = 'Back to Orders'});
  final Auth auth;

  /// Where back goes: Orders, or the item's page its toast was on.
  final String backLabel;

  // The open look, whatever opens it.
  @override
  Widget build(BuildContext context) => TkOpen(child: _PartRefundsPageOpen(this));
}

class _PartRefundsPageOpen extends StatefulWidget {
  const _PartRefundsPageOpen(this.page);
  final PartRefundsPage page;

  @override
  State<_PartRefundsPageOpen> createState() => _PartRefundsPageState();
}

class _PartRefundsPageState extends State<_PartRefundsPageOpen> {
  PartRefundsPage get _page => widget.page;
  List<Map<String, dynamic>>? _list;
  String? _error;
  final _sending = <String>{};

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = _map(await _page.auth.transport.send('GET', '/v1/storefront/part-refunds'));
      if (mounted) setState(() => (_list = _maps(r['part_refunds']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _sent(Map<String, dynamic> x) async {
    final id = _str(x['id']);
    // Taken at once: a second tap opens no second question.
    if (!_sending.add(id)) return;
    setState(() {});
    final sure = await askSure(
      context,
      title: 'Sent the money back?',
      body: 'For ${_str(x['name'])} on ${_str(x['reference'])}. It leaves this list.',
      ok: 'Yes, it’s sent',
      face: _str(x['name']),
      icon: 'b-refund',
      sum: ('Sent back', naira(_int(x['amount_kobo']))),
      cancel: 'Not yet',
    );
    if (!sure || !mounted) {
      _sending.remove(id);
      if (mounted) setState(() {});
      return;
    }
    try {
      await _page.auth.transport.send('POST', '/v1/storefront/part-refunds/${Uri.encodeComponent(id)}/refunded');
      if (!mounted) return;
      setState(() => _list = [
        for (final y in _list ?? const <Map<String, dynamic>>[])
          if (_str(y['id']) != id) y,
      ]);
      showTkToast(context, '${naira(_int(x['amount_kobo']))} marked as sent');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      _sending.remove(id);
      if (mounted) setState(() {});
    }
  }

  // As drawn (21 December 2026): what is to send back large, then a row
  // each: the item, its order and why; the amount, and under it Mark sent
  // (the row's tap) or On its way; a failed refund said in red.
  Widget _row(Map<String, dynamic> x) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final id = _str(x['id']);
    final send = partRefundToSend(x);
    final failed = x['status'] == 'failed';
    final note = _str(x['note']);
    final busy = _sending.contains(id);
    return TkListRow(
      key: ValueKey('refund $id'),
      title: _str(x['name']),
      sub: [_str(x['reference']), if (!failed && !send) 'Going back to their card'].join(' · '),
      underGap: 0,
      under: failed ? Text(note.isEmpty ? 'card refund failed' : 'card refund failed: $note', style: tkText(size: 14, lineHeight: 1.35, color: t.danger)) : null,
      // One line; at large text it wraps rather than be cut.
      subLines: 6,
      titleLines: 2,
      icon: 'b-refund',
      amountKobo: _int(x['amount_kobo']),
      amountSub: send ? 'Mark sent' : 'On its way',
      amountSubColor: send ? look.accent : null,
      chevron: false,
      semanticsLabel: send ? 'Sent ${naira(_int(x['amount_kobo']))} back for ${_str(x['reference'])}' : null,
      onTap: send && !busy ? () => unawaited(_sent(x)) : null,
    );
  }

  @override
  Widget build(BuildContext context) {
    final list = _list;
    final due = list == null ? const <Map<String, dynamic>>[] : list.where(partRefundToSend).toList();
    final kobo = due.fold<int>(0, (s, x) => s + _int(x['amount_kobo']));
    final who = due.map((x) => _str(x['reference'])).toSet().length;
    return TkPageScreen(
      title: 'Money to send back',
      backLabel: _page.backLabel,
      hero: due.isEmpty ? null : TkMoneyTop(label: 'To send back', kobo: kobo, sub: who == 1 ? 'to 1 customer' : 'to $who customers'),
      onRefresh: _load,
      children: [
        if (list == null && _error != null) TkSection(empty: _error, children: const []),
        if (list == null && _error == null) const TkSkeleton(rows: 2),
        if (list != null) TkSection(title: list.isEmpty ? null : 'Waiting', inset: 56, empty: 'Nothing to send back', children: [for (final x in list) _row(x)]),
      ],
    );
  }
}
