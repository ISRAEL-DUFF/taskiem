// Money (web Money.tsx, MoneyParts.tsx; lib/money.ts, lib/moneyChart.ts),
// pushed from the Wallet card's Money button (the Wallet is the bottom
// bar's tab since 1 December 2026; the balance and Transactions are
// there): a period's money in and out, its net (money in less money out,
// once "Kept"), settled
// and pending, its bars and where it came from, what to look at (money to
// match, leaks, fees, invoices paid, money collected for others), by
// channel and by rider, and its CSV exports through the phone's share
// sheet; the leaks, assigned and closed; a bank statement uploaded from
// the phone's files, its columns matched, the lines that wait; cash and
// expenses; the fees agreed with each connection.

import 'dart:async';
import 'dart:convert';
import 'dart:math' as math;
import 'dart:typed_data';

import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../app/lock.dart' show stepOut;
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords, nairaKobo;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading, TkPill;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/page.dart';
import '../kit/polling.dart';
import '../kit/icon.dart';
import '../kit/sheet.dart' show TkKitField, showTkSheet;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'attachments.dart' show handOffFile;
import 'bills_page.dart' show BillsPage;
import 'invoice_match.dart' show InvoiceMatchPage, channelWords, unmatchedPath;
import 'labels_page.dart' show LabelsPage;
import 'payouts_page.dart' show PaidOutSection, PayoutPage, PayoutsPage, payoutsPath;
import 'settlements.dart' show MoneyMoved, TerminalsSection;
import 'spending.dart' show SpendingCard;
import 'terminals_page.dart' show terminalDaysPath;
import 'things_page.dart' show ThingsPage, thingsOnly;
import 'invoices_page.dart' show InvoicesPage, openInvoice;
import 'money_in_settings.dart' show MoneyInSettingsPage;
import 'money_week_card.dart' show AccountantRow;
import 'money_in.dart' show ExplainDraft, ExplainFields, MoneyInByKind, Reasons, explainRefusal, explainedLine, loadReasons, offeredReasons;
import 'money_sheets.dart' show dateLabel;
import 'product_form.dart' show formKey;
import 'stock_page.dart' show feeInput;
import 'pages_page.dart' show PlacedPages;
import 'thread.dart' show showHeadMenu;
import 'transactions_page.dart' show Movement, openTransaction, openTransactions, txPeriodFrom, txRow;
import 'words.dart' show CardTone, naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

void _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Opens Money over [context] (the Wallet's Money button).
void openMoney(BuildContext context, Auth auth, {String backLabel = 'Back to Wallet', DateTime Function()? now}) =>
    _push(context, MoneyPage(auth: auth, backLabel: backLabel, now: now));

/// money.ts counted.
String counted(int n, String one, [String? many]) => '$n ${n == 1 ? one : (many ?? '${one}s')}';

/// money.ts feeRatePercent: 150 basis points is "1.50%".
String feeRatePercent(Object? bp) => bp is num ? '${(bp / 100).toStringAsFixed(2)}%' : '';

// --- the period ---

typedef Period = ({String from, String to});

const periodChoices = [
  ('today', 'Today'),
  ('yesterday', 'Yesterday'),
  ('week', 'This week'),
  ('month', 'This month'),
  ('last_month', 'Last month'),
  ('custom', 'Choose dates'),
];

String _day(DateTime d) => '${d.year.toString().padLeft(4, '0')}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';

/// money.ts lagosDate: the date in Lagos at a moment.
String lagosDate(DateTime now) => _day(now.toUtc().add(const Duration(hours: 1)));

String _addDays(String day, int n) => _day(DateTime.parse('${day}T00:00:00Z').add(Duration(days: n)));

/// money.ts isDay.
bool isDay(String text) {
  if (!RegExp(r'^\d{4}-\d{2}-\d{2}$').hasMatch(text)) return false;
  final d = DateTime.tryParse('${text}T00:00:00Z');
  return d != null && _day(d) == text;
}

/// money.ts periodFor: a week starts on Monday; days are Lagos's.
Period periodFor(String choice, DateTime now, [Period custom = (from: '', to: '')]) {
  final today = lagosDate(now);
  switch (choice) {
    case 'yesterday':
      final y = _addDays(today, -1);
      return (from: y, to: y);
    case 'week':
      final weekday = DateTime.parse('${today}T00:00:00Z').weekday - 1;
      return (from: _addDays(today, -weekday), to: today);
    case 'month':
      return (from: '${today.substring(0, 8)}01', to: today);
    case 'last_month':
      final end = _addDays('${today.substring(0, 8)}01', -1);
      return (from: '${end.substring(0, 8)}01', to: end);
    case 'custom':
      return custom;
    default:
      return (from: today, to: today);
  }
}

/// money.ts periodProblem.
String? periodProblem(Period p) {
  if (p.from.isEmpty) return 'Choose the first day.';
  if (!isDay(p.from)) return 'The first day does not look right.';
  if (p.to.isEmpty) return 'Choose the last day.';
  if (!isDay(p.to)) return 'The last day does not look right.';
  if (p.to.compareTo(p.from) < 0) return 'The last day is on or after the first.';
  final days = DateTime.parse('${p.to}T00:00:00Z').difference(DateTime.parse('${p.from}T00:00:00Z')).inDays + 1;
  if (days > 400) return 'A period is at most 400 days.';
  return null;
}

/// money.ts periodWords.
String periodWords(Period p) => p.from == p.to ? dateLabel(p.from) : '${dateLabel(p.from)} to ${dateLabel(p.to)}';

/// money.ts riderDayLine.
String riderDayLine(Map<String, dynamic> r) => [
  '${_int(r['delivered'])} delivered',
  if (_int(r['door_transfer_kobo']) > 0) '${naira(_int(r['door_transfer_kobo']))} paid at the door',
  if (_int(r['cash_kobo']) > 0) '${naira(_int(r['cash_kobo']))} cash',
  if (_int(r['remitted_kobo']) > 0) '${naira(_int(r['remitted_kobo']))} handed in',
  if (_int(r['fees_kobo']) > 0) 'fees ${naira(_int(r['fees_kobo']))}',
  if (r['rating'] is num) 'rated ${(r['rating'] as num).toStringAsFixed(1)}',
].join(' · ');

/// A rider's day on Money's row, less its count (premium: the count sits
/// at the row's end): paid at the door by transfer and in cash, handed
/// in, the fees, the rating ("₦8,500 by transfer · ₦3,000 cash · fees
/// ₦4,000 · ★ 4.5").
String riderMoneyLine(Map<String, dynamic> r) => [
  if (_int(r['door_transfer_kobo']) > 0) '${naira(_int(r['door_transfer_kobo']))} by transfer',
  if (_int(r['cash_kobo']) > 0) '${naira(_int(r['cash_kobo']))} cash',
  if (_int(r['remitted_kobo']) > 0) '${naira(_int(r['remitted_kobo']))} handed in',
  if (_int(r['fees_kobo']) > 0) 'fees ${naira(_int(r['fees_kobo']))}',
  if (r['rating'] is num) 'rated ${(r['rating'] as num).toStringAsFixed(1)}',
].join(' · ');

/// money.ts collectedForLine.
String collectedForLine(Map<String, dynamic> s) => [
  for (final b in _maps(s['collected_for']))
    if (_int(b['kobo']) > 0) '${naira(_int(b['kobo']))} for ${b['body']}',
].join(', ');

const _weekdays = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
const _weekdaysLong = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
const _monthsLong = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

DateTime _lagos(String iso) => (DateTime.tryParse(iso) ?? DateTime.utc(1970)).toUtc().add(const Duration(hours: 1));

/// moneyChart.ts hourWords.
String hourWords(int h) => h == 0 || h == 24 ? 'midnight' : (h == 12 ? 'noon' : (h < 12 ? '$h am' : '${h - 12} pm'));

/// moneyChart.ts bucketShort.
String bucketShort(String from, String unit) => unit == 'hour' ? '${_lagos(from).hour}' : _weekdays[_lagos(from).weekday - 1];

/// moneyChart.ts bucketLong.
String bucketLong(String from, String unit, DateTime now) {
  final d = _lagos(from);
  if (unit == 'hour') return '${hourWords(d.hour)} to ${hourWords(d.hour + 1)}';
  if (_day(d) == lagosDate(now)) return 'Today';
  return '${_weekdaysLong[d.weekday - 1]} ${d.day} ${_monthsLong[d.month - 1]}';
}

/// moneyChart.ts openBucket: the last that has begun.
int openBucket(List<Map<String, dynamic>> buckets, DateTime now) {
  for (var i = buckets.length - 1; i >= 0; i--) {
    final d = DateTime.tryParse(_str(buckets[i]['from']));
    if (d != null && !d.isAfter(now)) return i;
  }
  return buckets.length - 1;
}

/// What a period is set against, and its words: a day against the same
/// weekday a week before, a week against last week's same days, this month
/// against last month's same days, last month against the month before,
/// chosen dates against as many days just before them.
({Period period, String words})? comparedWith(String choice, Period p) {
  if (periodProblem(p) != null) return null;
  final days = DateTime.parse('${p.to}T00:00:00Z').difference(DateTime.parse('${p.from}T00:00:00Z')).inDays + 1;
  String monthOf(String day) => _monthsLong[int.parse(day.substring(5, 7)) - 1];
  switch (choice) {
    case 'today' || 'yesterday':
      final d = _addDays(p.from, -7);
      return (period: (from: d, to: d), words: 'last ${_weekdaysLong[DateTime.parse('${p.from}T00:00:00Z').weekday - 1]}');
    case 'week':
      return (period: (from: _addDays(p.from, -7), to: _addDays(p.to, -7)), words: 'last week, same days');
    case 'month':
      final end = _addDays(p.from, -1);
      final day = math.min(int.parse(p.to.substring(8)), int.parse(end.substring(8)));
      return (period: (from: '${end.substring(0, 8)}01', to: '${end.substring(0, 8)}${day.toString().padLeft(2, '0')}'), words: '${monthOf(end)}, same days');
    case 'last_month':
      final end = _addDays(p.from, -1);
      return (period: (from: '${end.substring(0, 8)}01', to: end), words: monthOf(end));
    default:
      return (period: (from: _addDays(p.from, -days), to: _addDays(p.from, -1)), words: days == 1 ? 'the day before' : 'the $days days before');
  }
}

/// The headline's words: "Net in November", "Net this week": money in
/// less money out (called "Kept" until December 2026).
String netWords(String choice, Period p) => switch (choice) {
  'today' => 'Net today',
  'yesterday' => 'Net yesterday',
  'week' => 'Net this week',
  'month' || 'last_month' => 'Net in ${_monthsLong[int.parse(p.from.substring(5, 7)) - 1]}',
  _ => 'Net · ${periodWords(p)}',
};

/// The net against the net then: "₦196,000 more than October, same days",
/// up; null when nothing moved then.
({String words, bool? up})? netAgainst(Map<String, dynamic> now, Map<String, dynamic>? then, String thenWords) {
  if (then == null || (_int(then['in_settled_kobo']) == 0 && _int(then['out_settled_kobo']) == 0)) return null;
  final a = _int(now['in_settled_kobo']) - _int(now['out_settled_kobo']);
  final b = _int(then['in_settled_kobo']) - _int(then['out_settled_kobo']);
  final diff = a - b;
  if (diff.abs() < math.max(10000, (b.abs() * 0.03).round())) return (words: 'About the same as $thenWords', up: null);
  return diff > 0 ? (words: '${naira(diff)} more than $thenWords', up: true) : (words: '${naira(-diff)} less than $thenWords', up: false);
}

/// money.ts EXPORTS.
const moneyExports = [
  ('log', 'Money log', 'Every movement of money in the period, as the log holds it.'),
  ('invoices', 'Invoices', 'The invoices sent in the period, with what was paid on each.'),
  ('journal', 'Accounting journal', 'Double-entry lines a bookkeeping tool can import; debits equal credits.'),
];

Widget _notice(TkTokens t, String text) => Semantics(
  liveRegion: true,
  container: true,
  child: Container(
    width: double.infinity,
    padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
    decoration: BoxDecoration(color: t.tkLimeSoft, borderRadius: BorderRadius.circular(14)),
    child: Text(text, style: tkText(size: 15, color: t.text)),
  ),
);

Widget _problemText(TkTokens t, String text) => Semantics(
  liveRegion: true,
  child: Padding(
    padding: const EdgeInsets.only(top: 8),
    child: Text(text, style: tkText(size: 13, weight: 600, color: t.danger)),
  ),
);

// --- overview ---

/// Money > Overview: a period's money.
class MoneyPage extends StatelessWidget {
  const MoneyPage({super.key, required this.auth, this.now, this.tab = false, this.backLabel = 'Back to Wallet'});
  final Auth auth;

  /// Shown as a tab's home: no Back.
  final bool tab;
  final String backLabel;

  /// The clock (a test sets it).
  final DateTime Function()? now;

  // The open look (docs/spec/mobile-app-look.md, "Money").
  @override
  Widget build(BuildContext context) => TkOpen(child: _Money(this));
}

class _Money extends StatefulWidget {
  const _Money(this.page);
  final MoneyPage page;

  @override
  State<_Money> createState() => _MoneyState();
}

class _MoneyState extends State<_Money> with Polling {
  MoneyPage get _page => widget.page;
  String _choice = 'today';
  final _from = TextEditingController();
  final _to = TextEditingController();
  Map<String, dynamic>? _sum;

  /// What the period is set against ([comparedWith]), and which it was.
  Map<String, dynamic>? _then;
  String? _thenFor;
  String? _error;
  List<Map<String, dynamic>> _waiting = const [];

  /// Payouts of sales that may be counted twice, asked on To match.
  Map<String, dynamic>? _twice;

  /// What payment companies paid to the bank, and still hold.
  Map<String, dynamic>? _payouts;

  /// The newest day on terminals that pay straight into the business's
  /// account.
  Map<String, dynamic>? _terminalDay;

  int _asked = 0;

  /// The period's last few transactions (Recent), as a bank app's home.
  List<Movement>? _recent;

  DateTime get _now => (_page.now ?? DateTime.now)();

  /// Someone who may see stock but not the money (table.read without
  /// invoice.read): Money is only Things we have for them, as on the web
  /// (build-plan-gaps H2, g-things-menu), and nothing of the money is read.
  bool get _thingsOnly => thingsOnly(_page.auth);
  Period get _period => periodFor(_choice, _now, (from: _from.text.trim(), to: _to.text.trim()));
  String? get _periodProblem => _choice == 'custom' ? periodProblem(_period) : null;

  @override
  void initState() {
    super.initState();
    // Read again when a date's text changes (not its cursor), once it is a
    // period the server takes.
    var was = '';
    for (final c in [_from, _to]) {
      c.addListener(() {
        final now = '${_from.text}|${_to.text}';
        if (now == was) return;
        was = now;
        setState(() {});
        if (_choice == 'custom' && _periodProblem == null) _load();
      });
    }
    if (_thingsOnly) return;
    _load();
    _loadSide();
    startPolling(const Duration(seconds: 30), _load);
  }

  @override
  void dispose() {
    _from.dispose();
    _to.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    if (_periodProblem != null) return;
    final p = _period;
    final asked = ++_asked;
    try {
      final r = (await _page.auth.transport.send('GET', '/v1/money/summary', query: {'from': p.from, 'to': p.to}) as Map).cast<String, dynamic>();
      if (mounted && asked == _asked) setState(() => (_sum = r, _error = null));
    } on Object catch (e) {
      if (mounted && asked == _asked) setState(() => _error = errorWords(e));
    }
    try {
      final r = await _page.auth.api.listMoneyEntries(movements: 'true', limit: '3', from: p.from, to: p.to);
      if (mounted && asked == _asked) setState(() => _recent = r.entries);
    } on Object {
      // No Recent shown; the rest of the page stands.
    }
    // What it is set against: read once for each period, not each time
    // the page reads again.
    final c = comparedWith(_choice, p);
    final key = c == null ? null : '${c.period.from} ${c.period.to}';
    if (c == null || key == _thenFor) return;
    try {
      final r = (await _page.auth.transport.send('GET', '/v1/money/summary', query: {'from': c.period.from, 'to': c.period.to}) as Map).cast<String, dynamic>();
      if (mounted && asked == _asked) setState(() => (_then = r, _thenFor = key));
    } on Object {
      // No comparison said.
    }
  }

  Future<void> _loadSide() async {
    final t = _page.auth.transport;
    try {
      final r = (await t.send('GET', unmatchedPath) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_waiting = _maps(r['payments']), _twice = (r['counted_twice'] as Map?)?.cast<String, dynamic>()));
    } on Object {
      // Nothing waiting, as far as is known.
    }
    await _loadPayouts();
  }

  Future<void> _loadPayouts() async {
    try {
      final r = (await _page.auth.transport.send('GET', payoutsPath) as Map).cast<String, dynamic>();
      if (mounted) setState(() => _payouts = r);
    } on Object {
      // No payouts shown; the rest of the page stands.
    }
    try {
      final r = (await _page.auth.transport.send('GET', terminalDaysPath) as Map).cast<String, dynamic>();
      if (mounted) setState(() => _terminalDay = _maps(r['days']).firstOrNull);
    } on Object {
      // Nor the terminals.
    }
  }

  Future<void> _openPayouts(Widget page) async {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));
    if (mounted) await _loadPayouts();
  }

  void _choose(String v) {
    // Choose dates starts from the period chosen before (its old dates are
    // dropped on leaving it, as the web's address drops them).
    if (v == 'custom' && _choice != 'custom') {
      final p = _period;
      _from.text = p.from;
      _to.text = p.to;
    }
    setState(() => (_choice = v, _sum = null, _then = null, _thenFor = null, _recent = null));
    _load();
  }

  Future<void> _export(String kind, Period p, bool reveal) async {
    try {
      final q = Uri(queryParameters: {'from': p.from, 'to': p.to, if (reveal && kind == 'invoices') 'reveal': 'true'}).query;
      final bytes = await _page.auth.transport.bytes('/v1/money/exports/$kind?$q');
      await handOffFile(Uint8List.fromList(bytes), '$kind-${p.from}-to-${p.to}.csv', 'text/csv', null);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  void _exports() {
    final p = _period;
    showTkModal<void>(
      context,
      title: 'Download ${periodWords(p)}',
      builder: (_) => _Exports(reveals: _page.auth.can('pii.reveal'), export: (kind, reveal) => _export(kind, p, reveal)),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    if (_thingsOnly) {
      return TkScreen(
        title: 'Money',
        back: !_page.tab,
        backLabel: _page.backLabel,
        compact: true,
        children: [
          TkSection(
            title: 'Go to',
            inset: 56,
            children: [
              TkListRow(title: 'Things we have', sub: 'What the business bought to keep', icon: 'b-hash', square: look.violet, onTap: () => _push(context, ThingsPage(auth: _page.auth))),
            ],
          ),
          Text('The money itself is for those who manage it.', style: tkText(size: 13, color: t.muted)),
        ],
      );
    }
    final p = _period;
    final problem = _periodProblem;
    final s = problem == null ? _sum : null;
    final channels = s == null ? const <Map<String, dynamic>>[] : _maps(s['channels']);
    final riders = s == null ? const <Map<String, dynamic>>[] : _maps(s['riders']);
    final buckets = s == null ? const <Map<String, dynamic>>[] : _maps(s['buckets']);
    final rate = feeRatePercent(s?['fee_rate_bp']);
    final inPending = _int(s?['in_pending_kobo']);
    final outPending = _int(s?['out_pending_kobo']);
    final unmatched = _waiting.fold(0, (n, w) => n + (w['left_kobo'] is num ? _int(w['left_kobo']) : _int(w['amount_kobo'])));
    return TkScreen(
      title: 'Money',
      back: !_page.tab,
      backLabel: _page.backLabel,
      compact: true,
      // Calm: the page's other actions under ⋮, as WhatsApp's.
      actions: [
        if (problem == null)
          Builder(
            builder: (context) => TkHeadButton(
              icon: 'b-more',
              label: 'More',
              onTap: () {
                final box = context.findRenderObject()! as RenderBox;
                unawaited(showHeadMenu(context, at: box.localToGlobal(Offset.zero) & box.size, items: [('Download as a spreadsheet', _exports)]));
              },
            ),
          ),
      ],
      // The periods stay under the head, on the green with it.
      under: TkChips<String>(
        label: 'Period',
        chips: [for (final (v, words) in periodChoices) (v, v == 'custom' ? 'Pick dates' : words)],
        on: _choice,
        onPick: _choose,
      ),
      // The period's money, on the green: the net, in and out, the bars.
      hero: Padding(
        padding: const EdgeInsets.fromLTRB(20, 24, 20, 16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (_choice == 'custom') ...[
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: TkKitField(
                      label: 'From',
                      child: TkTextBox(controller: _from, hint: '2026-11-01'),
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: TkKitField(
                      label: 'To',
                      child: TkTextBox(controller: _to, hint: '2026-11-12'),
                    ),
                  ),
                ],
              ),
              if (problem != null)
                Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: Semantics(liveRegion: true, child: Text(problem, style: tkText(size: 14, weight: 600, color: TkPine.good))),
                ),
              const SizedBox(height: 20),
            ],
            if (s != null) _headline(context, p, s, inPending, outPending, buckets),
          ],
        ),
      ),
      onRefresh: () async {
        await _load();
        await _loadSide();
      },
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (problem == null && s == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading the period’s money…'),
        TkSection(
          title: 'Needs a look',
          inset: 56,
          children: [
            // Leaks first, then what is to match (as drawn).
            TkListRow(
              title: 'Leaks',
              sub: _int(s?['leaks_open']) > 0
                  ? '${_int(s?['leaks_open'])} open · ${_int(s?['recovered_kobo']) > 0 ? 'at risk · ${naira(_int(s?['recovered_kobo']))} back' : 'at risk'}'
                  : 'None open',
              icon: 'b-bolt',
              square: look.red,
              amountKobo: _int(s?['leaks_open_kobo']),
              summary: true,
              amountColor: _int(s?['leaks_open']) > 0 ? look.redInk : null,
              semanticsLabel: _int(s?['leaks_open']) > 0 ? 'Leaks, ${_int(s?['leaks_open'])} open' : 'Leaks, none open',
              onTap: () => _push(context, MoneyLeaksPage(auth: _page.auth)),
            ),
            TkListRow(
              title: 'To match',
              sub: _waiting.isEmpty ? 'Nothing to match' : (_waiting.length == 1 ? '1 payment' : '${_waiting.length} payments'),
              icon: 'b-check',
              square: look.teal,
              amountKobo: unmatched,
              summary: true,
              semanticsLabel: _waiting.isEmpty ? 'Match payments, none waiting' : 'Match payments, ${_waiting.length} waiting',
              onTap: () => _push(context, InvoiceMatchPage(auth: _page.auth)),
            ),
            if (_twice != null)
              TkListRow(
                title: 'Counted twice?',
                sub: 'Payouts of your sales',
                icon: 'b-bank',
                square: look.teal,
                amountKobo: _int(_twice!['amount_kobo']),
                summary: true,
                onTap: () => _push(context, InvoiceMatchPage(auth: _page.auth)),
              ),
          ],
        ),
        // What the payment companies paid to the bank, on their own word
        // (docs/spec/reconciliation-plan.md, R1).
        if (_terminalDay != null || _maps(_payouts?['settlements']).isNotEmpty || _maps(_payouts?['held']).isNotEmpty)
          PaidOutSection(
            payouts: _payouts,
            day: _terminalDay,
            onOpen: (id) => _openPayouts(PayoutPage(auth: _page.auth, id: id, now: _page.now, backLabel: 'Back to Money')),
            onAll: () => _openPayouts(PayoutsPage(auth: _page.auth, now: _page.now)),
          ),
        if (s != null && (channels.isNotEmpty || _int(s['in_settled_kobo']) == 0)) _cameFrom(context, s, channels),
        // Money in by kind (docs/spec/money-in-not-for-an-invoice.md §8.3):
        // Income, then what the period's money in was; each opens
        // Transactions narrowed to it, Not explained yet To match.
        if (s != null && _int(s['in_settled_kobo']) > 0 && s['in_by_kind'] is Map)
          MoneyInByKind(
            summary: s,
            onOpen: (to) {
              if (to.toMatch) {
                _push(context, InvoiceMatchPage(auth: _page.auth));
                return;
              }
              final x = txPeriodFrom(_choice, p);
              openTransactions(context, _page.auth, period: x.period, custom: x.custom, direction: 'in', matched: to.matched, reason: to.reason, sales: to.sales, q: to.q, now: _page.now);
            },
          ),
        // What moved and did not come in, and each terminal's own total
        // (docs/spec/reconciliation-plan.md, R0).
        if (s != null && (_int(s['payouts_kobo']) > 0 || _int(s['withdrawn_kobo']) > 0))
          MoneyMoved(
            summary: s,
            onPayouts: () {
              final x = txPeriodFrom(_choice, p);
              openTransactions(context, _page.auth, period: x.period, custom: x.custom, direction: 'in', matched: '', reason: 'settlement', now: _page.now);
            },
          ),
        if (s != null && _maps(s['terminals']).isNotEmpty) TerminalsSection(auth: _page.auth, terminals: _maps(s['terminals']), onNamed: _load),
        // Recent, as a bank app's home: the period's last few, All
        // transactions for the rest (the same period).
        if (s != null && (_recent ?? const []).isNotEmpty)
          TkSection(
            title: 'Recent',
            inset: 56,
            seeAllLabel: 'All transactions',
            onSeeAll: () {
              final x = txPeriodFrom(_choice, p);
              openTransactions(context, _page.auth, period: x.period, custom: x.custom, now: _page.now);
            },
            children: [for (final m in _recent!) txRow(context, m, now: _now, onTap: () => openTransaction(context, _page.auth, m, now: _page.now))],
          ),
        if (s != null) ...[
          TkSection(title: 'In this period', children: [TkStatTiles(
            [
              (label: 'Fees taken', ink: t.text, value: naira(_int(s['fees_kobo'])), line: rate.isNotEmpty ? 'at $rate' : 'No fees'),
              (label: 'Invoices paid', ink: t.text, value: naira(_int(s['invoices_paid_kobo'])), line: counted(_int(s['invoices_paid']), 'invoice')),
              if (_int(s['leaks_opened']) > 0) (label: 'Leaks found', ink: look.redInk, value: naira(_int(s['leaks_opened_kobo'])), line: counted(_int(s['leaks_opened']), 'leak')),
              if (_int(s['collected_for_others_kobo']) > 0)
                (label: 'Collected for others', ink: t.text, value: naira(_int(s['collected_for_others_kobo'])), line: 'Your own ${naira(_int(s['own_in_settled_kobo']))}'),
            ],
            onTaps: [
              () => _push(context, MoneyFeesPage(auth: _page.auth)),
              () => _push(context, InvoicesPage(auth: _page.auth)),
              if (_int(s['leaks_opened']) > 0) () => _push(context, MoneyLeaksPage(auth: _page.auth)),
              if (_int(s['collected_for_others_kobo']) > 0) null,
            ],
          )]),
          if (_int(s['collected_for_others_kobo']) > 0 && collectedForLine(s).isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(left: 4, top: 8),
              child: Text(collectedForLine(s), style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
            ),
        ],
        // Spending by label for the period (what a business buys §5.4).
        if (s != null && _page.auth.can('invoice.read')) SpendingCard(auth: _page.auth, from: p.from, to: p.to, now: _page.now),
        TkSection(title: 'Go to', children: [TkTiles(
          tiles: [
            (icon: 'b-receipt', label: 'Invoices', badge: 0, onTap: () => _push(context, InvoicesPage(auth: _page.auth, backLabel: 'Back to Money')), semantics: null),
            (icon: 'b-note', label: 'Bills', badge: 0, onTap: () => _push(context, BillsPage(auth: _page.auth, backLabel: 'Back to Money', now: _page.now)), semantics: null),
            (icon: 'b-bank', label: 'Payouts', badge: 0, onTap: () => _openPayouts(PayoutsPage(auth: _page.auth, now: _page.now)), semantics: null),
            (icon: 'b-file', label: 'Bank statement', badge: 0, onTap: () => _push(context, MoneyStatementsPage(auth: _page.auth)), semantics: null),
            (icon: 'b-cash', label: 'Cash and expenses', badge: 0, onTap: () => _push(context, MoneyEntriesPage(auth: _page.auth)), semantics: null),
            (icon: 'b-card', label: 'Fees', badge: 0, onTap: () => _push(context, MoneyFeesPage(auth: _page.auth)), semantics: null),
            if (_page.auth.can('table.read')) (icon: 'b-hash', label: 'Things we have', badge: 0, onTap: () => _push(context, ThingsPage(auth: _page.auth)), semantics: null),
          ],
        )]),
        // Money's settings: the labels spending is grouped by, renamed and
        // merged by those who manage money (what a business buys §5.4);
        // money that is not for an invoice, what Taskiem recognises on its
        // own (money-in-not-for-an-invoice.md §8.4), seen by all who read
        // invoices; Your accountant, emailed the week's files from the
        // weekly money card (money_week_card.dart).
        if (_page.auth.can('invoice.manage') || _page.auth.can('invoice.read'))
          TkSection(
            title: 'Settings',
            inset: 56,
            children: [
              if (_page.auth.can('invoice.manage'))
                TkListRow(title: 'Labels', sub: 'Rename and merge', icon: 'b-list', square: look.teal, onTap: () => _push(context, LabelsPage(auth: _page.auth))),
              if (_page.auth.can('invoice.read'))
                TkListRow(
                  title: 'Money that is not for an invoice',
                  sub: 'Own money, accounts, payers’ rules',
                  icon: 'b-check-ring',
                  square: look.teal,
                  onTap: () => _push(context, MoneyInSettingsPage(auth: _page.auth)),
                ),
              if (_page.auth.can('invoice.read')) AccountantRow(auth: _page.auth),
            ],
          ),
        if (riders.isNotEmpty)
          TkSection(
            title: 'Riders',
            children: [
              for (final r in riders)
                TkListRow(
                  title: _str(r['rider']),
                  // Premium: the count at the end, the money figures the
                  // line itself (two lines at most, never cut).
                  sub: riderMoneyLine(r),
                  subLines: 3,
                  amountSub: '${_int(r['delivered'])} delivered',
                  status: _int(r['owed_kobo']) > 0 ? 'owes ${naira(_int(r['owed_kobo']))}' : null,
                  statusTone: CardTone.warn,
                ),
            ],
          ),
        PlacedPages(auth: _page.auth, areas: const ['money'], backLabel: 'Back to Money'),
      ],
    );
  }

  /// The period's figure as the page's headline: the net (money in less
  /// money out), counting up, what it is set against, what is still on its
  /// way; money in and money out, each with its bar's colour; the bars.
  Widget _headline(BuildContext context, Period p, Map<String, dynamic> s, int inPending, int outPending, List<Map<String, dynamic>> buckets) {
    final c = comparedWith(_choice, p);
    final vs = c == null || _thenFor != '${c.period.from} ${c.period.to}' ? null : netAgainst(s, _then, c.words);
    final notes = [
      if (inPending > 0) '${naira(inPending)} more coming in',
      if (outPending > 0) '${naira(outPending)} more going out',
    ];
    final soft = tkText(size: 14, lineHeight: 1.45, color: TkPine.soft);
    final unit = _str(s['unit']);
    final bars = unit.isNotEmpty && buckets.length > 1;
    Widget side(String words, Color key, int kobo) => MergeSemantics(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(width: 11, height: 11, decoration: BoxDecoration(color: key, borderRadius: BorderRadius.circular(3))),
              const SizedBox(width: 8),
              Flexible(child: Text(words, style: soft)),
            ],
          ),
          FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(naira(kobo), maxLines: 1, style: tkOpenAmount(size: 22, weight: 700, color: TkPine.white))),
        ],
      ),
    );
    final sides = [
      side('Money in', MoneyBars.inColor, _int(s['in_settled_kobo'])),
      side('Money out', MoneyBars.outColor, _int(s['out_settled_kobo'])),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('${netWords(_choice, p)} · money in less money out', style: soft),
        const SizedBox(height: 2),
        FittedBox(
          fit: BoxFit.scaleDown,
          alignment: Alignment.centerLeft,
          child: TkCountUp(
            _int(s['in_settled_kobo']) - _int(s['out_settled_kobo']),
            key: ValueKey('sum ${p.from} ${p.to}'),
            style: tkGreenMoney,
          ),
        ),
        const SizedBox(height: 2),
        if (vs != null) Text(vs.words, style: soft),
        if (notes.isNotEmpty) Text(notes.join(' · '), style: tkText(size: 14, weight: 600, lineHeight: 1.45, color: TkPine.good)),
        const SizedBox(height: 22),
        ColoredBox(color: TkPine.white.withValues(alpha: 0.16), child: const SizedBox(height: 1)),
        const SizedBox(height: 18),
        if (MediaQuery.textScalerOf(context).scale(10) > 15)
          Column(crossAxisAlignment: CrossAxisAlignment.start, children: [sides[0], const SizedBox(height: 14), sides[1]])
        else
          Row(crossAxisAlignment: CrossAxisAlignment.start, children: [Expanded(child: sides[0]), const SizedBox(width: 12), Expanded(child: sides[1])]),
        if (bars) ...[
          const SizedBox(height: 22),
          Row(
            children: [
              Expanded(child: Text('In and out', style: soft)),
              Text(unit == 'hour' ? 'Hour by hour' : 'Day by day', style: soft),
            ],
          ),
          const SizedBox(height: 8),
          MoneyBars(key: ValueKey('${p.from} ${p.to}'), buckets: buckets, unit: unit, now: _now),
        ],
      ],
    );
  }

  /// Where the period's money came from: a bar of shares, and under it, its
  /// key, every channel that moved money with all it did: its share, what
  /// went out, its fees, how many movements, what is pending. The largest
  /// first; one that only paid out has no share.
  Widget _cameFrom(BuildContext context, Map<String, dynamic> s, List<Map<String, dynamic>> channels) {
    final total = _int(s['in_settled_kobo']);
    final by = [...channels]..sort((x, y) => _int(y['in_settled_kobo']).compareTo(_int(x['in_settled_kobo'])));
    final colours = tkOpenShares(context);
    Color colour(int i) => colours[i < 3 ? i : 3];
    int part(int i) => total <= 0 ? 0 : (100 * _int(by[i]['in_settled_kobo']) / total).round();
    final from = [for (var i = 0; i < by.length; i++) if (_int(by[i]['in_settled_kobo']) > 0) i];
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: 'Where the money came from',
      child: TkSection(
        title: 'Where it came from',
        inset: 56,
        empty: 'No money moved in this period.',
        lead: total <= 0 || from.isEmpty
            ? null
            : Padding(
                padding: const EdgeInsets.fromLTRB(4, 8, 4, 4),
                child: ExcludeSemantics(
                  child: TkSplitBar(legend: false, parts: [for (final i in from) (label: channelWords(_str(by[i]['channel'])), share: part(i).clamp(1, 100), color: colour(i))]),
                ),
              ),
        children: [
          for (final (i, c) in by.indexed)
            TkListRow(
              title: channelWords(_str(c['channel'])),
              titleLines: 2,
              leading: TkKeyDot(from.contains(i) ? colour(i) : TkLook.of(context).line),
              semanticsLabel: '${channelWords(_str(c['channel']))}, ${c['channel']}',
              sub: [
                if (from.contains(i)) part(i) == 0 ? 'under 1%' : '${part(i)}%',
                'out ${naira(_int(c['out_settled_kobo']))}',
                'fees ${naira(_int(c['fees_kobo']))}',
              ].join(' · '),
              subLines: 2,
              amountSub: counted(_int(c['movements']), 'movement'),
              amountKobo: _int(c['in_settled_kobo']),
              summary: true,
              status: _int(c['in_pending_kobo']) > 0 ? '${naira(_int(c['in_pending_kobo']))} pending' : null,
              statusTone: CardTone.warn,
            ),
        ],
      ),
    );
  }
}

/// The CSV files of a period, in a modal: each shared through the phone's
/// share sheet.
class _Exports extends StatefulWidget {
  const _Exports({required this.reveals, required this.export});
  final bool reveals;
  final Future<void> Function(String kind, bool reveal) export;

  @override
  State<_Exports> createState() => _ExportsState();
}

class _ExportsState extends State<_Exports> {
  bool _reveal = false;
  String? _getting;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('A CSV file for your accountant or a spreadsheet: share it, or keep it in your files.', style: tkHint(t)),
        const SizedBox(height: 8),
        for (final (kind, label, help) in moneyExports)
          TkListRow(
            title: _getting == kind ? 'Getting it…' : label,
            sub: help,
            icon: 'file',
            semanticsLabel: 'Download ${label.toLowerCase()}',
            onTap: _getting != null
                ? null
                : () async {
                    setState(() => _getting = kind);
                    await widget.export(kind, _reveal);
                    if (mounted) setState(() => _getting = null);
                  },
          ),
        if (widget.reveals)
          TkChoiceRow(
            control: TkCheckbox(checked: _reveal),
            label: Text('Invoices with customers’ names (the access is recorded)', style: tkText(size: 15, color: t.text)),
            onTap: () => setState(() => _reveal = !_reveal),
          ),
      ],
    );
  }
}

/// MoneyBars: a period's money in and out, a pair of bars a day (or an
/// hour); pressing one shows its figures. Up to 14 can be pressed; more
/// are drawn, the figures in the list under them.
class MoneyBars extends StatefulWidget {
  const MoneyBars({super.key, required this.buckets, required this.unit, required this.now});
  final List<Map<String, dynamic>> buckets;
  final String unit;
  final DateTime now;

  /// Money in and money out on the green, as the figures over them are
  /// keyed.
  static const inColor = TkPine.good;
  static final outColor = TkPine.white.withValues(alpha: 0.72);

  @override
  State<MoneyBars> createState() => _MoneyBarsState();
}

class _MoneyBarsState extends State<MoneyBars> {
  late int _picked = openBucket(widget.buckets, widget.now);
  bool _figures = false;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final b = widget.buckets;
    if (b.isEmpty) return const SizedBox.shrink();
    // One scale for both, side by side, on one line; nothing is a stub.
    final most = b.fold<int>(1, (m, x) => math.max(m, math.max(_int(x['in_settled_kobo']), _int(x['out_settled_kobo']))));
    const room = 112.0;
    final pressable = b.length <= 14;
    final at = b[_picked.clamp(0, b.length - 1)];
    Widget bar(int k, Color color, double width) => Container(
      width: width,
      height: k <= 0 ? 3 : (room * k / most).clamp(5.0, room),
      decoration: BoxDecoration(color: k <= 0 ? color.withValues(alpha: 0.35) : color, borderRadius: BorderRadius.vertical(top: Radius.circular(math.min(5, width / 3)), bottom: const Radius.circular(1))),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExcludeSemantics(
          excluding: !pressable,
          child: SizedBox(
            height: room + 16,
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (var i = 0; i < b.length; i++)
                  Expanded(
                    child: pressable
                        ? Semantics(
                            button: true,
                            selected: i == _picked,
                            label:
                                '${bucketLong(_str(b[i]['from']), widget.unit, widget.now)}: in ${naira(_int(b[i]['in_settled_kobo']))}, out ${naira(_int(b[i]['out_settled_kobo']))}',
                            excludeSemantics: true,
                            onTap: () => setState(() => _picked = i),
                            child: GestureDetector(
                              behavior: HitTestBehavior.opaque,
                              onTap: () => setState(() => _picked = i),
                              child: _barPair(b[i], i, bar),
                            ),
                          )
                        : _barPair(b[i], i, bar),
                  ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 8),
        ExcludeSemantics(
          child: Row(
            children: [
              for (var i = 0; i < b.length; i++)
                Expanded(
                  // A word is wider than its day in a long period: it runs
                  // over the days without one, never cut.
                  child: b.length > 14 && i % (b.length / 7).ceil() != 0
                      ? const SizedBox.shrink()
                      : SizedBox(
                          height: MediaQuery.textScalerOf(context).scale(18),
                          child: OverflowBox(
                            maxWidth: b.length > 14 ? 60 : null,
                            alignment: b.length > 14 && i == 0 ? Alignment.centerLeft : Alignment.center,
                            child: Text(
                              bucketShort(_str(b[i]['from']), widget.unit),
                              textAlign: TextAlign.center,
                              maxLines: 1,
                              softWrap: false,
                              overflow: TextOverflow.clip,
                              style: tkText(size: b.length > 8 ? 11 : 13, weight: i == _picked && pressable ? 700 : 400, lineHeight: 1.35, color: i == _picked && pressable ? t.text : t.muted),
                            ),
                          ),
                        ),
                ),
            ],
          ),
        ),
        const SizedBox(height: 14),
        // Under the chart, in grey: the bar picked, and the figures in
        // words a press away (calm, as drawn).
        Row(
          crossAxisAlignment: CrossAxisAlignment.center,
          children: [
            Expanded(
              child: pressable
                  ? Semantics(
                      liveRegion: true,
                      child: Text(
                        '${bucketLong(_str(at['from']), widget.unit, widget.now)}: in ${naira(_int(at['in_settled_kobo']))} · out ${naira(_int(at['out_settled_kobo']))}',
                        style: tkText(size: 14, color: t.muted),
                      ),
                    )
                  : const SizedBox.shrink(),
            ),
            Semantics(
              expanded: _figures,
              child: TkInWords(label: _figures ? 'Hide the figures' : 'See the figures', onTap: () => setState(() => _figures = !_figures)),
            ),
          ],
        ),
        if (_figures)
          for (final x in b)
            MergeSemantics(
              child: Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text(
                  '${bucketLong(_str(x['from']), widget.unit, widget.now)}: in ${naira(_int(x['in_settled_kobo']))}, out ${naira(_int(x['out_settled_kobo']))}, ${counted(_int(x['payments']), 'payment')}',
                  style: tkText(size: 14, color: t.text),
                ),
              ),
            ),
      ],
    );
  }

  /// A day's (or an hour's) pair, side by side; the one picked on a lit
  /// ground.
  Widget _barPair(Map<String, dynamic> x, int i, Widget Function(int, Color, double) bar) {
    final picked = i == _picked && widget.buckets.length <= 14;
    return Container(
      padding: const EdgeInsets.only(top: 16),
      decoration: BoxDecoration(color: picked ? TkPine.white.withValues(alpha: 0.09) : null, borderRadius: BorderRadius.circular(widget.buckets.length > 8 ? 8 : 14)),
      child: LayoutBuilder(
        builder: (context, box) {
          final w = math.min(17.0, box.maxWidth * 0.38);
          return Row(
            mainAxisAlignment: MainAxisAlignment.center,
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              bar(_int(x['in_settled_kobo']), MoneyBars.inColor, w),
              SizedBox(width: math.min(5, box.maxWidth * 0.1)),
              bar(_int(x['out_settled_kobo']), MoneyBars.outColor, w),
            ],
          );
        },
      ),
    );
  }
}

// --- leaks ---

/// money.ts leakKindWords.
String leakKindWords(String kind) => switch (kind) {
  'unmatched' => 'Money with no invoice',
  'overdue' => 'Overdue invoice',
  'duplicate' => 'Recorded twice',
  'overpaid' => 'Invoice paid too much',
  'void_paid' => 'Paid for a void invoice',
  'fee' => 'Fee above the agreed rate',
  'rider_owes' => 'Cash a rider owes',
  'stock_short' => 'Sold more than the stock',
  'stock_negative' => 'Stock below zero',
  'stock_count' => 'Missing at a count',
  'payout_late' => 'Payout not on time',
  'payout_missing' => 'Payout you did not get',
  'not_paid_out' => 'Sale left out of your payouts',
  'sale_missing' => 'Sale you did not get',
  _ => kind.replaceAll('_', ' '),
};

/// money.ts leakStatus.
({String label, CardTone tone}) leakStatus(String s) => switch (s) {
  'open' => (label: 'Open', tone: CardTone.warn),
  'recovered' => (label: 'Recovered', tone: CardTone.lime),
  'written_off' => (label: 'Written off', tone: CardTone.plain),
  'not_a_leak' => (label: 'Not a leak', tone: CardTone.plain),
  'resolved' => (label: 'Resolved by itself', tone: CardTone.plain),
  _ => (label: s.replaceAll('_', ' '), tone: CardTone.plain),
};

/// money.ts whoWords.
String whoWords(String actor, Map<String, String> names, String? me) {
  if (actor.isEmpty) return '';
  if (me != null && actor == me) return 'you';
  if (actor.startsWith('system:')) return 'Taskiem';
  if (actor.startsWith('key:')) return 'an API key';
  if (actor.startsWith('agent:')) return 'field agent ${actor.substring(6)}';
  return names[actor] ?? 'a member';
}

/// money.ts closedLine.
String closedLine(Map<String, dynamic> l, Map<String, String> names, String? me) {
  final s = _str(l['status']);
  if (s == 'open') return '';
  if (s == 'resolved') return 'Closed by itself: the cause went away (the money was matched or the invoice paid).';
  final by = whoWords(_str(l['closed_by']), names, me);
  final how = s == 'recovered' ? 'Recovered ${naira(_int(l['recovered_kobo']))}' : leakStatus(s).label;
  return by.isNotEmpty ? '$how, closed by $by' : how;
}

/// money.ts reopenedLine: an open leak a person reopened (Undo after a
/// close), "Reopened by you".
String reopenedLine(Map<String, dynamic> l, Map<String, String> names, String? me) {
  if (_str(l['status']) != 'open' || _str(l['reopened_at']).isEmpty) return '';
  final by = whoWords(_str(l['reopened_by']), names, me);
  return by.isNotEmpty ? 'Reopened by $by' : 'Reopened';
}

/// money.ts closeProblem.
String? closeProblem(String status, String recovered, String note) {
  if (status.isEmpty) return 'Choose how it was closed.';
  if (status == 'recovered') {
    if (recovered.trim().isEmpty) return 'Say how much was recovered.';
    final k = nairaKobo(recovered);
    if (k == null || k <= 0) return 'The amount recovered is a number of naira, such as 25000 or 25000.50.';
  }
  if (note.trim().length > 500) return 'The note is at most 500 characters.';
  return null;
}

const closeChoices = [
  ('recovered', 'Recovered', 'The money came back. Say how much.'),
  ('written_off', 'Written off', 'It is lost, and you have stopped chasing it.'),
  ('not_a_leak', 'Not a leak', 'Nothing was lost: Taskiem was wrong about this one.'),
];

/// The server's words as a sentence (invoices.ts plainMessage): its capital.
String plainSentence(String s) {
  final t = s.trim();
  if (t.isEmpty) return t;
  final first = t[0].toUpperCase() + t.substring(1);
  return RegExp(r'[.!?]$').hasMatch(first) ? first : '$first.';
}

/// Money > Leaks: what Taskiem found, the totals, assigned and closed.
class MoneyLeaksPage extends StatefulWidget {
  const MoneyLeaksPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<MoneyLeaksPage> createState() => _MoneyLeaksPageState();
}

class _MoneyLeaksPageState extends State<MoneyLeaksPage> with Polling {
  String _status = 'open';
  List<Map<String, dynamic>>? _leaks;
  Map<String, dynamic>? _totals;
  String? _error;
  List<Map<String, dynamic>> _people = const [];
  String _said = '';
  int _asked = 0;

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 30), _load);
    if (widget.auth.can('member.manage')) {
      widget.auth.transport.send('GET', '/v1/members').then((r) {
        if (mounted) setState(() => _people = _maps((r as Map)['members']));
      }, onError: (Object _) {});
    }
  }

  Future<void> _load() async {
    final asked = ++_asked;
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/money/leaks', query: {'status': _status}) as Map).cast<String, dynamic>();
      if (mounted && asked == _asked) setState(() => (_leaks = _maps(r['leaks']), _totals = (r['totals'] as Map?)?.cast<String, dynamic>(), _error = null));
    } on Object catch (e) {
      if (mounted && asked == _asked) setState(() => _error = errorWords(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final leaks = _leaks;
    final tt = _totals;
    final manage = widget.auth.can('invoice.manage');
    final user = widget.auth.me?.user;
    final myId = user?.id;
    final names = {for (final m in _people) _str(m['user_id']): _str(m['name']).isNotEmpty ? _str(m['name']) : _str(m['email'])};
    // As drawn (docs/spec/mobile-app-look.md, "The remaining screens"): what
    // is open, large; each leak a card, who has it as a face to tap, and
    // Close… opening a sheet.
    return TkPageScreen(
      title: 'Leaks',
      titleSize: 30,
      description: 'Money your business may be losing, found by Taskiem: payments with no invoice, overdue invoices, money paid twice or too much, and fees above what you agreed.',
      backLabel: 'Back to Money',
      onRefresh: _load,
      children: [
        if (tt != null)
          TkTopCard(
            semanticsLabel: 'Open leaks: ${_int(tt['open'])}, ${naira(_int(tt['open_kobo']))}. Recovered so far: ${naira(_int(tt['recovered_kobo']))}',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TkEyebrow('Open leaks', color: look.redInk, trailing: '${_int(tt['open'])} open'),
                const SizedBox(height: 6),
                FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(naira(_int(tt['open_kobo'])), style: tkFigure(context))),
                Text('${naira(_int(tt['recovered_kobo']))} recovered so far', style: tkText(size: 13, lineHeight: 1.4, color: t.muted)),
              ],
            ),
          ),
        TkChips<String>(
          label: 'Show',
          padding: EdgeInsets.zero,
          chips: const [('open', 'Open'), ('closed', 'Closed'), ('all', 'All')],
          on: _status,
          onPick: (v) async {
            if (v == _status) return;
            setState(() => (_status = v, _leaks = null));
            await _load();
          },
        ),
        if (_said.isNotEmpty) _notice(t, _said),
        if (_error != null) TkErrorBox(_error!),
        if (leaks == null && _error == null) const TkLoading(rows: 3, label: 'Loading leaks…'),
        if (leaks != null && leaks.isEmpty)
          TkEmpty(
            icon: 'money',
            title: _status == 'open' ? 'No open leaks' : 'No leaks to show.',
            line: _status == 'open' ? 'Taskiem looks every 15 minutes and lists here anything that may be costing you money.' : null,
          ),
        if (leaks != null)
          for (final l in leaks)
            _LeakCard(
              key: ValueKey(l['id']),
              auth: widget.auth,
              leak: l,
              manage: manage,
              me: myId == null ? null : (id: myId, name: (user?.name ?? '').isNotEmpty ? user!.name! : (user?.email ?? '')),
              people: _people,
              names: names,
              onDone: (line) {
                setState(() => _said = line);
                _load();
              },
            ),
        if (!manage && leaks != null && leaks.isNotEmpty) Text('You can see these. Someone who manages invoices can assign and close them.', style: tkHint(t)),
      ],
    );
  }
}

class _LeakCard extends StatefulWidget {
  const _LeakCard({
    super.key,
    required this.auth,
    required this.leak,
    required this.manage,
    required this.me,
    required this.people,
    required this.names,
    required this.onDone,
  });
  final Auth auth;
  final Map<String, dynamic> leak;
  final bool manage;
  final ({String id, String name})? me;
  final List<Map<String, dynamic>> people;
  final Map<String, String> names;
  final void Function(String line) onDone;

  @override
  State<_LeakCard> createState() => _LeakCardState();
}

class _LeakCardState extends State<_LeakCard> {
  bool _busy = false;
  String? _error;

  Future<void> _run(Future<String> Function() f) async {
    setState(() => (_busy = true, _error = null));
    try {
      final line = await f();
      if (mounted) setState(() => _busy = false);
      widget.onDone(line);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  /// Who has it: picked, then sent.
  Future<void> _assign(List<({String id, String name})> choices, String kind) async {
    final me = widget.me;
    final now = _str(widget.leak['assigned_to']);
    final v = await showTkModalChoices(
      context,
      title: 'Assign to',
      value: now,
      choices: [('', 'No one'), for (final c in choices) (c.id, c.id == me?.id ? 'Me (${c.name})' : c.name)],
    );
    if (v == null || v == now || !mounted) return;
    final id = _str(widget.leak['id']);
    await _run(() async {
      await widget.auth.transport.send('POST', '/v1/money/leaks/${Uri.encodeComponent(id)}/assign', body: {'member': v.isEmpty ? null : v});
      final who = v == me?.id ? 'you' : (choices.where((c) => c.id == v).map((c) => c.name).firstOrNull ?? 'a member');
      return v.isNotEmpty ? '$kind assigned to $who.' : '$kind assigned to no one.';
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final l = widget.leak;
    final s = leakStatus(_str(l['status']));
    final open = l['status'] == 'open';
    final kind = leakKindWords(_str(l['kind']));
    final me = widget.me;
    final choices = <({String id, String name})>[
      if (widget.people.isNotEmpty)
        for (final m in widget.people) (id: _str(m['user_id']), name: _str(m['name']).isNotEmpty ? _str(m['name']) : _str(m['email']))
      else
        ?me,
    ];
    final assigned = _str(l['assigned_to']);
    if (assigned.isNotEmpty && !choices.any((c) => c.id == assigned)) choices.add((id: assigned, name: whoWords(assigned, widget.names, me?.id)));
    final who = assigned.isEmpty ? 'No one' : (assigned == me?.id ? 'You' : whoWords(assigned, widget.names, me?.id));
    final invoice = _str(l['invoice_id']);
    final whoChip = Container(
      padding: const EdgeInsets.fromLTRB(4, 4, 10, 4),
      decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(999)),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          assigned.isEmpty
              ? Container(
                  width: 22,
                  height: 22,
                  decoration: BoxDecoration(color: look.line, shape: BoxShape.circle),
                  alignment: Alignment.center,
                  child: TkIcon('b-plus', size: 13, color: t.muted),
                )
              : TkFace(tkInitials(who == 'You' ? (me?.name ?? 'You') : who), size: 22, colors: tkFaceFor(who == 'You' ? (me?.name ?? 'You') : who)),
          const SizedBox(width: 6),
          Text(who, style: tkText(size: 13.5, weight: 600, color: t.text)),
          if (widget.manage) ...[const SizedBox(width: 2), TkIcon('chevron', size: 14, color: t.muted)],
        ],
      ),
    );
    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(color: look.card, borderRadius: BorderRadius.circular(20)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          MergeSemantics(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(naira(_int(l['amount_kobo'])), style: tkDisplay(size: 19, letterSpacing: -0.3, color: t.text).copyWith(fontFeatures: tkTabular)),
                const SizedBox(width: 8),
                Expanded(child: Padding(padding: const EdgeInsets.only(top: 3), child: Text(kind, style: tkText(size: 13.5, color: t.muted)))),
                const SizedBox(width: 6),
                TkPill(s.label, tone: s.tone),
              ],
            ),
          ),
          const SizedBox(height: 6),
          Text(plainSentence(_str(l['detail'])), style: tkText(size: 13.5, lineHeight: 1.4, color: t.text)),
          const SizedBox(height: 6),
          Wrap(
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text('Opened ${dateLabel(_str(l['opened_at']))}', style: tkText(size: 12.5, color: t.muted)),
              if (invoice.isNotEmpty) ...[
                Text(' · ', style: tkText(size: 12.5, color: t.muted)),
                TkLink(label: 'See the invoice', onTap: () => openInvoice(context, widget.auth, invoice)),
              ],
            ],
          ),
          if (_str(l['note']).isNotEmpty) Padding(padding: const EdgeInsets.only(top: 4), child: Text('Note: ${_str(l['note'])}', style: tkText(size: 12.5, color: t.muted))),
          if (reopenedLine(l, widget.names, me?.id) case final r when r.isNotEmpty)
            Padding(padding: const EdgeInsets.only(top: 4), child: Text('$r on ${dateLabel(_str(l['reopened_at']))}', style: tkText(size: 12.5, color: t.muted))),
          const SizedBox(height: 12),
          if (!open)
            Text(
              '${closedLine(l, widget.names, me?.id)}${_str(l['closed_at']).isNotEmpty ? ' on ${dateLabel(_str(l['closed_at']))}' : ''}',
              style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted),
            )
          else
            Row(
              children: [
                if (widget.manage)
                  TapArea(
                    child: Semantics(
                      button: true,
                      label: 'Assign to: ${assigned.isEmpty ? 'No one' : (assigned == me?.id ? 'Me (${me!.name})' : who)}',
                      excludeSemantics: true,
                      onTap: _busy ? null : () => _assign(choices, kind),
                      child: GestureDetector(onTap: _busy ? null : () => _assign(choices, kind), child: whoChip),
                    ),
                  )
                else
                  Semantics(label: 'Assigned to $who', excludeSemantics: true, child: whoChip),
                const Spacer(),
                if (widget.manage)
                  TkSmallButton(
                    label: 'Close…',
                    semantics: 'Close: $kind',
                    onPressed: _busy
                        ? null
                        : () => showTkSheet<void>(context, (_) => _CloseLeak(auth: widget.auth, leak: l, kind: kind, onDone: widget.onDone)),
                  ),
              ],
            ),
          if (_error != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkErrorBox(_error!)),
        ],
      ),
    );
  }
}

/// How a leak was closed, in a sheet: recovered (how much), written off,
/// or not a leak; a note.
class _CloseLeak extends StatefulWidget {
  const _CloseLeak({required this.auth, required this.leak, required this.kind, required this.onDone});
  final Auth auth;
  final Map<String, dynamic> leak;
  final String kind;
  final void Function(String line) onDone;

  @override
  State<_CloseLeak> createState() => _CloseLeakState();
}

class _CloseLeakState extends State<_CloseLeak> {
  String _how = '';
  final _recovered = TextEditingController();
  final _note = TextEditingController();
  bool _tried = false;
  bool _busy = false;
  String? _error;

  /// Not a leak, on a leak about money in, asks what the money was
  /// (docs/spec/money-in-not-for-an-invoice.md §5.3); I don't know yet
  /// leaves it in To match.
  final _what = ExplainDraft()..reason = 'unknown';
  Reasons? _reasons;
  bool _asked = false;

  bool get _moneyIn => widget.leak['kind'] == 'unmatched' && _str(widget.leak['entry_id']).isNotEmpty;
  bool get _asksWhat => _how == 'not_a_leak' && _moneyIn;

  @override
  void initState() {
    super.initState();
    _recovered.addListener(() => setState(() {}));
    _note.addListener(() => setState(() {}));
    _what.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _recovered.dispose();
    _note.dispose();
    _what.dispose();
    super.dispose();
  }

  void _choose(String v) {
    setState(() => _how = v);
    if (v == 'not_a_leak' && _moneyIn && !_asked) {
      _asked = true;
      loadReasons(widget.auth).then((r) {
        if (mounted && r != null) setState(() => _reasons = r);
      });
    }
  }

  Future<void> _close() async {
    final problem = closeProblem(_how, _recovered.text, _note.text) ?? (_asksWhat ? _what.problem(withAmount: false) : null);
    setState(() => _tried = true);
    if (problem != null) return;
    final kobo = _how == 'recovered' ? nairaKobo(_recovered.text) ?? 0 : null;
    final says = _asksWhat && _what.says;
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.auth.transport.send(
        'POST',
        '/v1/money/leaks/${Uri.encodeComponent(_str(widget.leak['id']))}/close',
        body: {
          'status': _how,
          'recovered_kobo': ?kobo,
          if (_note.text.trim().isNotEmpty) 'note': _note.text.trim(),
          if (says) 'explain': _what.body(withAmount: false),
        },
      );
      if (!mounted) return;
      Navigator.of(context).pop();
      widget.onDone(
        _how == 'recovered'
            ? '${widget.kind} closed: recovered ${naira(kobo!)}.'
            : '${widget.kind} closed as ${leakStatus(_how).label.toLowerCase()}.${says && r is Map && r['explanation'] is Map ? ' ${explainedLine(r['explanation'])}' : ''}',
      );
    } on Object catch (e) {
      if (mounted) setState(() => (_error = explainRefusal(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final l = widget.leak;
    final problem = closeProblem(_how, _recovered.text, _note.text) ?? (_asksWhat ? _what.problem(withAmount: false) : null);
    final squares = {'recovered': ('b-check', look.lime), 'written_off': ('b-x', look.blue), 'not_a_leak': ('b-query', look.teal)};
    return TkFormSheet(
      title: 'How it was closed',
      crumb: '${naira(_int(l['amount_kobo']))} · ${widget.kind}',
      action: 'Close leak',
      onAction: _busy ? null : _close,
      children: [
        TkSection(
          inset: 56,
          children: [
            for (final (v, label, help) in closeChoices)
              Semantics(
                selected: _how == v,
                child: TkListRow(
                  title: label,
                  sub: help,
                  icon: squares[v]?.$1 ?? 'b-check',
                  square: squares[v]?.$2 ?? look.lime,
                  semanticsLabel: '$label. $help',
                  trailing: _how == v ? TkIcon('b-check', size: 20, stroke: 2.4, color: look.limeInk) : null,
                  onTap: () => _choose(v),
                ),
              ),
          ],
        ),
        if (_asksWhat) ExplainFields(draft: _what, withAmount: false, withNote: false, unknown: true, reasons: _reasons?.reasons ?? offeredReasons, words: _reasons?.words ?? const []),
        // In a group, so the boxes show on the sheet's ground.
        TkFormGroup(
          children: [
            if (_how == 'recovered')
              TkKitField(
                label: 'Amount recovered (₦)',
                hint: 'The leak is ${naira(_int(l['amount_kobo']))}.',
                child: TkTextBox(controller: _recovered, money: true),
              ),
            TkKitField(label: 'Note (optional)', child: TkTextBox(controller: _note, lines: 2, max: 500)),
          ],
        ),
        if (_tried && problem != null) _problemText(t, problem),
        if (_error != null) TkErrorBox(_error!),
      ],
    );
  }
}

// --- statements ---

/// money.ts CHANNEL_RE, channelProblem.
String? channelProblem(String channel, {bool optional = false}) {
  final c = channel.trim();
  if (c.isEmpty) return optional ? null : 'Name the account, such as gtbank/current.';
  if (!RegExp(r'^[a-z0-9][a-z0-9_.-]{0,40}(/[a-z0-9][a-z0-9_.-]{0,40})?$').hasMatch(c)) {
    return 'The account is written in small letters, digits, - or _, with one / between the bank and the account: gtbank/current.';
  }
  return null;
}

/// money.ts csvHeader: the column names in the file's first line.
List<String> csvHeader(String text) {
  final t = text.replaceFirst('﻿', '');
  final fields = <String>[];
  var field = StringBuffer();
  var quoted = false;
  for (var i = 0; i < t.length; i++) {
    final c = t[i];
    if (quoted) {
      if (c == '"') {
        if (i + 1 < t.length && t[i + 1] == '"') {
          field.write('"');
          i++;
        } else {
          quoted = false;
        }
      } else {
        field.write(c);
      }
      continue;
    }
    if (c == '"') {
      quoted = true;
    } else if (c == ',') {
      fields.add(field.toString());
      field = StringBuffer();
    } else if (c == '\n' || c == '\r') {
      if (fields.isNotEmpty || field.toString().trim().isNotEmpty) break;
    } else {
      field.write(c);
    }
  }
  fields.add(field.toString());
  final seen = <String>{};
  return [
    for (final raw in fields)
      if (raw.trim().isNotEmpty && seen.add(raw.trim())) raw.trim(),
  ];
}

String _norm(String s) => s.trim().toLowerCase().split(RegExp(r'\s+')).join(' ');

final _guess = <String, List<RegExp>>{
  'date': [RegExp(r'^(trans(action)?\.? ?)?date$'), RegExp(r'^(posting|post|value|txn) date$'), RegExp('date')],
  'description': [RegExp(r'^description$'), RegExp('narration|narrative|remarks?|details|particulars|description')],
  'amount': [RegExp(r'^amount$'), RegExp(r'^(transaction |txn )?amount( \(ngn\)| ngn)?$')],
  'in': [
    RegExp(r'^(money in|credit|credits|cr|deposit|deposits|lodgement|lodgements|paid in|inflow)( \(ngn\)| amount)?$'),
    RegExp('credit|money in|deposit|inflow'),
  ],
  'out': [RegExp(r'^(money out|debit|debits|dr|withdrawal|withdrawals|paid out|outflow)( \(ngn\)| amount)?$'), RegExp('debit|money out|withdrawal|outflow')],
  'reference': [RegExp(r'^(reference|ref|ref\.? ?no\.?|reference number|transaction reference|session id)$'), RegExp('ref')],
  'balance': [RegExp(r'^(balance|closing balance|running balance)$'), RegExp('balance')],
};

/// money.ts columnsForm: the account's saved matching where the file has
/// those columns, else a guess from the names.
Map<String, Object> columnsForm(List<String> headers, Map<String, dynamic>? saved) {
  final taken = <String>{};
  String pick(String field) {
    final want = _str(saved?[field]);
    var h = want.isEmpty ? '' : (headers.where((x) => _norm(x) == _norm(want)).firstOrNull ?? '');
    if (h.isEmpty) {
      for (final re in _guess[field]!) {
        h = headers.where((x) => !taken.contains(x) && re.hasMatch(_norm(x))).firstOrNull ?? '';
        if (h.isNotEmpty) break;
      }
    }
    if (h.isNotEmpty) taken.add(h);
    return h;
  }

  final date = pick('date');
  final description = pick('description');
  final reference = pick('reference');
  final balance = pick('balance');
  final savedSplit = saved != null && _str(saved['amount']).isEmpty && (_str(saved['in']).isNotEmpty || _str(saved['out']).isNotEmpty);
  final amount = savedSplit ? '' : pick('amount');
  var inCol = '', outCol = '';
  if (amount.isEmpty) {
    inCol = pick('in');
    outCol = pick('out');
  }
  return {
    'date': date,
    'description': description,
    'split': amount.isEmpty && (inCol.isNotEmpty || outCol.isNotEmpty),
    'amount': amount,
    'in': inCol,
    'out': outCol,
    'reference': reference,
    'balance': balance,
  };
}

/// money.ts columnsProblem.
String? columnsProblem(Map<String, Object> f) {
  String v(String k) => f[k] as String? ?? '';
  final split = f['split'] == true;
  if (v('date').isEmpty) return 'Choose the column with each line’s date.';
  if (v('description').isEmpty) return 'Choose the column that says what each line was.';
  if (split) {
    if (v('in').isEmpty) return 'Choose the column with money in.';
    if (v('out').isEmpty) return 'Choose the column with money out.';
  } else if (v('amount').isEmpty) {
    return 'Choose the column with the amount.';
  }
  final used = [
    v('date'),
    v('description'),
    if (split) ...[v('in'), v('out')] else v('amount'),
    v('reference'),
    v('balance'),
  ].where((x) => x.isNotEmpty).toList();
  if (used.toSet().length != used.length) return 'Each column can be used for one thing only.';
  return null;
}

/// money.ts columnsRequest.
Map<String, String> columnsRequest(Map<String, Object> f) {
  String v(String k) => f[k] as String? ?? '';
  return {
    'date': v('date'),
    'description': v('description'),
    if (f['split'] == true) ...{'in': v('in'), 'out': v('out')} else 'amount': v('amount'),
    if (v('reference').isNotEmpty) 'reference': v('reference'),
    if (v('balance').isNotEmpty) 'balance': v('balance'),
  };
}

/// money.ts onlyOptionalMissing.
bool onlyOptionalMissing(List<String> missing, Map<String, dynamic> used) {
  final optional = [_str(used['reference']), _str(used['balance'])].where((c) => c.isNotEmpty).map((c) => c.trim().toLowerCase()).toList();
  return missing.isNotEmpty && missing.every((m) => optional.contains(m.trim().toLowerCase()));
}

/// money.ts statementRefusal: a 422 statement_unreadable answer.
({String message, List<String> missing, List<({int row, String why})> problems})? statementRefusal(Object e) {
  if (e is! ApiError || e.status != 422 || e.body['code'] != 'statement_unreadable') return null;
  return (
    message: plainSentence(_str(e.body['error']).isNotEmpty ? _str(e.body['error']) : e.message),
    missing: ((e.body['missing'] as List?) ?? const []).whereType<String>().toList(),
    problems: [
      for (final p in ((e.body['problems'] as List?) ?? const []).whereType<Map>())
        if (p['row'] is num) (row: (p['row'] as num).toInt(), why: '${p['why'] ?? ''}'),
    ],
  );
}

String _lines(int n) => '$n ${n == 1 ? 'line' : 'lines'}';

/// money.ts addedLine.
String addedLine(Map<String, dynamic> r) {
  var s = 'Added ${_lines(_int(r['added']))}, skipped ${_int(r['skipped'])} already in the log.';
  final paired = _int(r['paired']), waiting = _int(r['waiting']);
  if (paired > 0) s += ' ${_lines(paired)} confirmed ${paired == 1 ? 'a transfer' : 'transfers'} entered by hand.';
  if (waiting > 0) s += ' ${_lines(waiting)} ${waiting == 1 ? 'waits' : 'wait'} for you below.';
  return s;
}

const _commonColumns = {'date': 'date', 'description': 'description', 'amount': 'amount', 'reference': 'reference', 'balance': 'balance'};

const _columnFields = [
  ('date', 'Date', false, null),
  ('description', 'Description', false, null),
  ('amount', 'Amount', false, false),
  ('in', 'Money in', false, true),
  ('out', 'Money out', false, true),
  ('reference', 'Reference', true, null),
  ('balance', 'Balance', true, null),
];

/// Picks the statement file (a test stands in for it).
typedef StatementPick = Future<({String name, Uint8List bytes})?> Function();

StatementPick pickStatement = () async {
  final x = await stepOut(() => openFile(
    acceptedTypeGroups: const [
      XTypeGroup(
        label: 'CSV',
        extensions: ['csv'],
        mimeTypes: ['text/csv', 'text/comma-separated-values'],
        uniformTypeIdentifiers: ['public.comma-separated-values-text'],
      ),
    ],
  ));
  if (x == null) return null;
  return (name: x.name, bytes: await x.readAsBytes());
};

/// Money > Upload statement: a bank statement as a CSV from the phone's
/// files, its columns matched once per account; the lines that wait.
class MoneyStatementsPage extends StatefulWidget {
  const MoneyStatementsPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<MoneyStatementsPage> createState() => _MoneyStatementsPageState();
}

class _MoneyStatementsPageState extends State<MoneyStatementsPage> {
  final _channel = TextEditingController();
  ({String name, Uint8List bytes})? _file;
  List<String>? _headers;
  Map<String, Object>? _cols;
  ({String message, List<String> missing, List<({int row, String why})> problems})? _refusal;
  String _said = '';
  bool _tried = false;
  bool _busy = false;
  String? _error;
  List<Map<String, dynamic>> _waiting = const [];
  String? _waitError;

  @override
  void initState() {
    super.initState();
    _channel.addListener(() => setState(() {}));
    _loadWaiting();
  }

  @override
  void dispose() {
    _channel.dispose();
    super.dispose();
  }

  Future<void> _loadWaiting() async {
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/money/statement-waiting') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _waiting = _maps(r['lines']));
    } on Object {
      // None shown.
    }
  }

  String get _text => utf8.decode(_file!.bytes, allowMalformed: true);

  String? get _fileProblem =>
      _file == null ? 'Choose the statement file.' : (_file!.bytes.length > (5 << 20) ? 'The file is larger than 5 MB; upload it in parts.' : null);

  Future<({List<String> headers, Map<String, dynamic> used, Map<String, Object> form})> _matching() async {
    final h = csvHeader(_text);
    Map<String, dynamic>? saved;
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/money/statement-format', query: {'channel': _channel.text.trim()}) as Map)
          .cast<String, dynamic>();
      saved = (r['columns'] as Map?)?.cast<String, dynamic>();
    } on Object {
      // Nothing saved can be read: a guess from the names.
    }
    return (headers: h, used: saved ?? _commonColumns, form: columnsForm(h, saved));
  }

  Future<Map<String, dynamic>> _send(Map<String, String>? columns) async =>
      (await widget.auth.transport.send('POST', '/v1/money/statements', body: {'channel': _channel.text.trim(), 'csv': _text, 'columns': ?columns}) as Map)
          .cast<String, dynamic>();

  void _done(Map<String, dynamic> r) {
    setState(() {
      _said = addedLine(r);
      _cols = null;
      _headers = null;
      _file = null;
      _tried = false;
    });
    if (_int(r['waiting']) > 0) _loadWaiting();
  }

  Future<void> _upload() async {
    setState(() => (_busy = true, _error = null, _said = '', _refusal = null));
    try {
      try {
        _done(await _send(_cols == null ? null : columnsRequest(_cols!)));
      } on Object catch (e) {
        var why = statementRefusal(e);
        if (why == null) rethrow;
        if (why.missing.isNotEmpty && _cols == null) {
          final m = await _matching();
          // Only an optional column is missing: sent again with those it has.
          if (onlyOptionalMissing(why.missing, m.used) && columnsProblem(m.form) == null) {
            try {
              _done(await _send(columnsRequest(m.form)));
              return;
            } on Object catch (e2) {
              why = statementRefusal(e2);
              if (why == null) rethrow;
            }
          }
          if (why.missing.isNotEmpty && mounted) setState(() => (_headers = m.headers, _cols = m.form));
        }
        if (mounted) setState(() => _refusal = why);
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final manage = widget.auth.can('invoice.manage');
    final cols = _cols;
    final problem = channelProblem(_channel.text) ?? _fileProblem ?? (cols == null ? null : columnsProblem(cols));
    // As drawn: the account and the file on a card, Upload under it, and
    // the lines that wait for you after.
    final buttons = TkButtonRow([
      if (cols == null && _file != null && _channel.text.trim().isNotEmpty && channelProblem(_channel.text) == null)
        TkSmallButton(
          label: 'Match columns myself',
          onPressed: _busy
              ? null
              : () async {
                  final m = await _matching();
                  if (mounted) setState(() => (_headers = m.headers, _cols = m.form));
                },
        ),
      TkSmallButton(
        label: _busy ? 'Uploading…' : 'Upload statement',
        primary: true,
        onPressed: _busy
            ? null
            : () {
                setState(() => _tried = true);
                if (problem != null) return;
                _upload();
              },
      ),
    ]);
    return TkPageScreen(
      title: 'Upload a statement',
      titleSize: 30,
      description: manage
          ? 'For a bank account Taskiem has no connection to: download its statement as a CSV and upload it here. Lines already in the money log are skipped, so uploading the same days again adds nothing twice.'
          : null,
      backLabel: 'Back to Money',
      children: [
        if (!manage)
          Text('You can see money, but not add to it. Someone who manages invoices can upload statements.', style: tkHint(t))
        else ...[
          if (_said.isNotEmpty) _notice(t, _said),
          TkPageCard(
            children: [
              TkKitField(
                label: 'Account',
                hint: 'The bank and the account, with a / between them.',
                child: TkTextBox(controller: _channel, plain: true, hint: 'gtbank/current'),
              ),
              KnownChannels(auth: widget.auth, controller: _channel),
              const SizedBox(height: 10),
              TkKitField(
                field: false,
                label: 'Statement file (CSV)',
                hint: 'Date, description and amount; a file with other columns is matched once, then remembered.',
                child: _FilePick(
                  label: _file == null ? 'Choose the file' : _file!.name,
                  semantics: 'Statement file: ${_file?.name ?? 'none chosen'}',
                  onTap: () async {
                    final f = await pickStatement();
                    if (f != null && mounted) setState(() => (_file = f, _refusal = null, _said = ''));
                  },
                ),
              ),
              if (cols != null && _headers != null) ..._columns(t, cols, _headers!),
              if (_tried && problem != null) _problemText(t, problem),
              if (_refusal != null)
                Semantics(
                  liveRegion: true,
                  container: true,
                  child: Container(
                    margin: const EdgeInsets.only(top: 10),
                    padding: const EdgeInsets.all(12),
                    decoration: BoxDecoration(color: t.tkDangerBg, borderRadius: BorderRadius.circular(12)),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(_refusal!.message, style: tkText(size: 14, weight: 600, color: t.tkDangerInk)),
                        if (_refusal!.missing.isNotEmpty && cols != null)
                          Text('Match the file’s columns above, then upload again.', style: tkText(size: 14, color: t.tkDangerInk)),
                        for (final p in _refusal!.problems) Text('Line ${p.row}: ${p.why}', style: tkText(size: 14, color: t.tkDangerInk)),
                      ],
                    ),
                  ),
                ),
              if (_error != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkErrorBox(_error!)),
            ],
          ),
          buttons,
          if (_waiting.isNotEmpty) ..._waitingCards(t),
        ],
      ],
    );
  }

  List<Widget> _columns(TkTokens t, Map<String, Object> cols, List<String> headers) {
    final split = cols['split'] == true;
    return [
      const SizedBox(height: 12),
      Text('Match the file’s columns', style: tkText(size: 16, weight: 700, color: t.text)),
      Text(
        'Choose which of the file’s columns holds each part of a line. This is remembered for ${_channel.text.trim().isEmpty ? 'this account' : _channel.text.trim()}.',
        style: tkHint(t),
      ),
      const SizedBox(height: 6),
      for (final (v, words) in const [(false, 'One column, money out negative'), (true, 'Two columns: money in and money out')])
        TkChoiceRow(
          control: TkRadio(checked: split == v),
          label: Text(words, style: tkText(size: 15, color: t.text)),
          onTap: () => setState(() => cols['split'] = v),
        ),
      for (final (key, label, optional, forSplit) in _columnFields)
        if (forSplit == null || forSplit == split)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: TkKitField(
              field: false,
              label: optional ? '$label (optional)' : label,
              child: Align(
                alignment: Alignment.centerLeft,
                child: TkSmallButton(
                  label: (cols[key] as String? ?? '').isEmpty ? (optional ? 'Not in the file' : 'Choose a column') : cols[key] as String,
                  semantics: '$label: ${(cols[key] as String? ?? '').isEmpty ? 'none' : cols[key]}',
                  onPressed: () async {
                    final v = await showTkModalChoices(
                      context,
                      title: label,
                      value: cols[key] as String? ?? '',
                      choices: [('', optional ? 'Not in the file' : 'Choose a column'), for (final h in headers) (h, h)],
                    );
                    if (v != null) setState(() => cols[key] = v);
                  },
                ),
              ),
            ),
          ),
    ];
  }

  /// Transfers to confirm: each line on its card, Same money or
  /// Different money under it.
  List<Widget> _waitingCards(TkTokens t) => [
    TkSection(title: 'Transfers to confirm', count: _waiting.length, children: const []),
    Text(
      'These lines of your statement may be money someone already recorded by hand. Same money counts it once; Different money adds it as new money.',
      style: tkText(size: 13, lineHeight: 1.4, color: t.muted),
    ),
    if (_waitError != null) TkErrorBox(_waitError!),
    for (final l in _waiting)
      Container(
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(color: TkLook.of(context).card, borderRadius: BorderRadius.circular(20)),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            MergeSemantics(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('${naira(_int(l['amount_kobo']))} on ${dateLabel(_str(l['occurred_at']))}', style: tkDisplay(size: 18, letterSpacing: -0.3, color: t.text)),
                  Text('${_str(l['description']).isNotEmpty ? l['description'] : 'No description'} · ${l['channel']}', style: tkText(size: 13, color: t.muted)),
                ],
              ),
            ),
            for (final c in _maps(l['candidates'])) ...[
              const SizedBox(height: 10),
              TkSmallButton(
                label:
                    'Same money: ${naira(_int(c['amount_kobo']))} on ${dateLabel(_str(c['occurred_at']))}${_str(c['description']).isNotEmpty ? ', ${c['description']}' : ''}',
                primary: true,
                onPressed: _busy ? null : () => _decide(_str(l['id']), _str(c['entry_id'])),
              ),
            ],
            const SizedBox(height: 8),
            TkSmallButton(label: 'Different money', onPressed: _busy ? null : () => _decide(_str(l['id']), null)),
          ],
        ),
      ),
  ];

  Future<void> _decide(String id, String? entry) async {
    setState(() => (_busy = true, _waitError = null));
    try {
      await widget.auth.transport.send(
        'POST',
        '/v1/money/statement-waiting/${Uri.encodeComponent(id)}',
        body: entry == null ? {'decision': 'different'} : {'decision': 'same', 'entry_id': entry},
      );
      await _loadWaiting();
    } on Object catch (e) {
      if (mounted) setState(() => _waitError = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }
}

// --- cash and expenses ---

const entryKinds = [
  ('expense', 'Expense', 'Money the business spent: diesel, rent, supplies.'),
  ('cash_in', 'Cash in', 'Cash the business took.'),
  ('cash_out', 'Cash out', 'Cash taken out of the till or the safe.'),
];

/// money.ts entryProblem.
String? entryProblem({
  required String kind,
  required String amount,
  required String date,
  required String description,
  String vendor = '',
  String category = '',
  String channel = '',
  required DateTime now,
}) {
  if (amount.trim().isEmpty) return 'Give the amount.';
  final k = nairaKobo(amount);
  if (k == null || k <= 0) return 'The amount is a number of naira, such as 12000 or 12000.50.';
  if (description.trim().isEmpty) return 'Say what it was for.';
  if (description.trim().length > 300) return 'The description is at most 300 characters.';
  if (date.isNotEmpty && !RegExp(r'^\d{4}-\d{2}-\d{2}$').hasMatch(date)) return 'The date does not look right.';
  if (date.isNotEmpty && date.compareTo(_day(now.add(const Duration(days: 1)))) > 0) return 'The date is in the future.';
  if (kind == 'expense') {
    if (vendor.trim().length > 120) return 'The vendor is at most 120 characters.';
    if (category.trim().length > 60) return 'The category is at most 60 characters.';
  }
  return channelProblem(channel, optional: true);
}

/// Money > Cash and expenses: what the money log cannot hear from a
/// connection, under the person's name.
class MoneyEntriesPage extends StatefulWidget {
  const MoneyEntriesPage({super.key, required this.auth, this.now});
  final Auth auth;
  final DateTime Function()? now;

  @override
  State<MoneyEntriesPage> createState() => _MoneyEntriesPageState();
}

class _MoneyEntriesPageState extends State<MoneyEntriesPage> {
  DateTime get _now => (widget.now ?? DateTime.now)();
  String _kind = 'expense';
  late final _amount = TextEditingController();
  late final _date = TextEditingController(text: _day(_now));
  final _description = TextEditingController();
  final _vendor = TextEditingController();
  final _category = TextEditingController();
  final _channel = TextEditingController();
  String _key = formKey();
  bool _tried = false;
  bool _busy = false;
  String _said = '';
  String? _error;

  List<TextEditingController> get _boxes => [_amount, _date, _description, _vendor, _category, _channel];

  @override
  void initState() {
    super.initState();
    for (final c in _boxes) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    for (final c in _boxes) {
      c.dispose();
    }
    super.dispose();
  }

  String? get _problem => entryProblem(
    kind: _kind,
    amount: _amount.text,
    date: _date.text.trim(),
    description: _description.text,
    vendor: _vendor.text,
    category: _category.text,
    channel: _channel.text,
    now: _now,
  );

  Future<void> _save() async {
    setState(() => _tried = true);
    if (_problem != null) return;
    final kobo = nairaKobo(_amount.text)!;
    final body = {
      if (_kind == 'expense') 'kind': 'expense' else ...{'kind': 'cash', 'direction': _kind == 'cash_in' ? 'in' : 'out'},
      'amount_kobo': kobo,
      'description': _description.text.trim(),
      if (_date.text.trim().isNotEmpty) 'occurred_at': _date.text.trim(),
      if (_kind == 'expense' && _vendor.text.trim().isNotEmpty) 'vendor': _vendor.text.trim(),
      if (_kind == 'expense' && _category.text.trim().isNotEmpty) 'category': _category.text.trim(),
      if (_channel.text.trim().isNotEmpty) 'channel': _channel.text.trim(),
    };
    setState(() => (_busy = true, _error = null));
    try {
      final r = (await widget.auth.transport.send('POST', '/v1/money/entries', body: body, headers: {'Idempotency-Key': _key}) as Map).cast<String, dynamic>();
      final what = entryKinds.firstWhere((k) => k.$1 == _kind).$2;
      if (mounted) {
        setState(() {
          _said = r['created'] == false
              ? '$what of ${naira(kobo)} was already in the money log; nothing was added twice.'
              : '$what of ${naira(kobo)} added to the money log.';
          _key = formKey();
          _tried = false;
          _amount.clear();
          _description.clear();
          _vendor.clear();
          _category.clear();
          _date.text = _day(_now);
        });
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final manage = widget.auth.can('invoice.manage');
    final look = TkLook.of(context);
    final kind = entryKinds.firstWhere((k) => k.$1 == _kind, orElse: () => entryKinds.first);
    final today = _day(widget.now?.call() ?? DateTime.now());
    final dateWords = _date.text.isEmpty || _date.text == today ? 'Today' : dateLabel(_date.text);
    // As drawn: what it is as a switch, the amount on the top card with the
    // day as a chip opening the calendar, then the rest on a card.
    return TkPageScreen(
      title: 'Cash and expenses',
      titleSize: 30,
      description: manage
          ? 'Money that moves without a connection Taskiem hears from: cash taken and paid out, and what the business spends. Each entry is added to the money log under your name.'
          : null,
      backLabel: 'Back to Money',
      under: manage
          ? TkChips<String>(label: 'What it is', chips: [for (final (v, label, _) in entryKinds) (v, label)], on: _kind, onPick: (v) => setState(() => _kind = v))
          : null,
      children: [
        if (!manage)
          Text('You can see money, but not add to it. Someone who manages invoices can enter cash and expenses.', style: tkHint(t))
        else ...[
          if (_said.isNotEmpty) _notice(t, _said),
          TkTopCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Expanded(child: TkEyebrow('Amount', color: t.muted)),
                    TapArea(
                      child: Semantics(
                        button: true,
                        label: 'Date: $dateWords',
                        excludeSemantics: true,
                        onTap: _pickDate,
                        child: GestureDetector(
                          onTap: _pickDate,
                          child: Container(
                            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
                            decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(999)),
                            child: Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                TkIcon('b-calendar', size: 15, color: t.text),
                                const SizedBox(width: 5),
                                Text(dateWords, style: tkText(size: 13, weight: 600, color: t.text)),
                                const SizedBox(width: 2),
                                TkIcon('down', size: 14, color: t.text),
                              ],
                            ),
                          ),
                        ),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 8),
                TkKitField(label: 'Amount (₦)', child: TkTextBox(controller: _amount, money: true, hint: '12000')),
                const SizedBox(height: 4),
                Text(kind.$3, style: tkText(size: 13, lineHeight: 1.4, color: t.muted)),
              ],
            ),
          ),
          Container(
            padding: const EdgeInsets.fromLTRB(16, 14, 16, 16),
            decoration: BoxDecoration(color: look.card, borderRadius: BorderRadius.circular(20)),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TkKitField(
                  label: 'Description',
                  hint: 'What it was for: diesel for the generator, the day’s cash sales.',
                  child: TkTextBox(controller: _description, max: 300),
                ),
                if (_kind == 'expense') ...[
                  const SizedBox(height: 10),
                  TkButtonRow([
                    TkKitField(label: 'Vendor (optional)', child: TkTextBox(controller: _vendor, max: 120)),
                    TkKitField(label: 'Category (optional)', child: TkTextBox(controller: _category, max: 60)),
                  ]),
                ],
                const SizedBox(height: 10),
                TkKitField(
                  label: 'Account (optional)',
                  hint: 'Leave it as cash, or name an account, such as gtbank/current.',
                  child: TkTextBox(controller: _channel, plain: true, hint: 'cash'),
                ),
                KnownChannels(auth: widget.auth, controller: _channel),
                if (_tried && _problem != null) _problemText(t, _problem!),
                if (_error != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkErrorBox(_error!)),
              ],
            ),
          ),
          TkSmallButton(label: 'Add to the money log', primary: true, onPressed: _busy ? null : _save),
        ],
      ],
    );
  }

  Future<void> _pickDate() async {
    final now = widget.now?.call() ?? DateTime.now();
    final had = DateTime.tryParse(_date.text) ?? now;
    final d = await showDatePicker(context: context, initialDate: had, firstDate: DateTime(now.year - 2), lastDate: now);
    if (d != null) setState(() => _date.text = _day(d));
  }
}

// --- fees ---

/// money.ts percentToBp: null when empty, -1 when not a percent.
int? percentToBp(String text) {
  final t = text.replaceAll(RegExp(r'[%\s]'), '');
  if (t.isEmpty) return null;
  if (!RegExp(r'^\d+(\.\d{1,2})?$').hasMatch(t)) return -1;
  final bp = (double.parse(t) * 100).round();
  return bp <= 10000 ? bp : -1;
}

/// money.ts bpToPercent.
String bpToPercent(int bp) {
  final whole = bp ~/ 100, frac = bp % 100;
  if (frac == 0) return '$whole';
  return '$whole.${frac.toString().padLeft(2, '0').replaceFirst(RegExp(r'0$'), '')}';
}

/// money.ts rateWords.
String rateWords(Map<String, dynamic> r) {
  final bp = _int(r['percent_bp']), flat = _int(r['flat_kobo']);
  final parts = [if (bp > 0 || flat == 0) '${bpToPercent(bp)}%', if (flat > 0) naira(flat)];
  return parts.join(' + ') + (r['cap_kobo'] is num ? ', at most ${naira(_int(r['cap_kobo']))}' : '');
}

/// money.ts feeProblem.
String? feeProblem(String channel, String percent, String flat, String cap) {
  final c = channel.trim();
  if (c.isEmpty) return 'Name the connection, such as paystack/main.';
  if (c.length > 200) return 'The connection’s name is at most 200 characters.';
  final bp = percentToBp(percent);
  if (bp == -1) return 'The percent is a number from 0 to 100, such as 1.5.';
  if (flat.trim().isNotEmpty && nairaKobo(flat) == null) return 'The flat fee is a number of naira, such as 100.';
  if (cap.trim().isNotEmpty && nairaKobo(cap) == null) return 'The cap is a number of naira, such as 2000.';
  if (bp == null && flat.trim().isEmpty) return 'Give the percent, the flat fee, or both.';
  return null;
}

/// Money > Fees: the fee agreed with each payments connection.
class MoneyFeesPage extends StatefulWidget {
  const MoneyFeesPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<MoneyFeesPage> createState() => _MoneyFeesPageState();
}

class _MoneyFeesPageState extends State<MoneyFeesPage> {
  List<Map<String, dynamic>>? _rates;
  String? _error;
  String _said = '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/money/fee-rates') as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_rates = _maps(r['fee_rates']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// Add a fee, or change one: its own sheet.
  void _open([Map<String, dynamic>? r]) => showTkSheet<void>(
    context,
    (_) => _FeeSheet(
      auth: widget.auth,
      rate: r,
      onSaved: (line) {
        setState(() => _said = line);
        _load();
      },
    ),
  );

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final manage = widget.auth.can('invoice.manage');
    final list = _rates;
    // As drawn: the fees agreed, each opening its sheet; + adds one.
    return TkPageScreen(
      title: 'Fees',
      titleSize: 30,
      description: 'The fee you agreed with each payments connection: a percent of the amount, a flat fee, or both, up to a cap.',
      backLabel: 'Back to Money',
      onRefresh: _load,
      action: manage ? TkHeadButton(icon: 'b-plus', label: 'Add a fee', primary: true, onTap: _open) : null,
      children: [
        TkCallout(
          leading: TkSquare('b-bolt', color: look.orange),
          title: 'Above the agreed rate becomes a leak',
          sub: 'So you can claim the difference back.',
          color: look.orange,
        ),
        if (_said.isNotEmpty) _notice(t, _said),
        if (_error != null) TkErrorBox(_error!),
        if (list == null && _error == null) const TkLoading(rows: 2, label: 'Loading the fees…'),
        if (list != null && list.isEmpty)
          const TkEmpty(icon: 'money', title: 'No fees agreed yet', line: 'Add the rate from your agreement with each connection.'),
        if (list != null && list.isNotEmpty)
          TkSection(
            children: [
              for (final r in list)
                TkListRow(
                  title: channelWords(_str(r['channel'])),
                  letters: channelWords(_str(r['channel'])),
                  sub: '${r['channel']} · ${rateWords(r)}',
                  semanticsLabel: manage ? 'Change the fee for ${r['channel']}' : null,
                  onTap: manage ? () => _open(r) : null,
                ),
            ],
          ),
        if (!manage)
          Text('Someone who manages invoices can add and change fees.', style: tkHint(t))
        else if (list != null && list.isNotEmpty)
          Text('Tap a fee to change it.', style: tkText(size: 13, color: t.muted)),
      ],
    );
  }
}

class _FeeSheet extends StatefulWidget {
  const _FeeSheet({required this.auth, this.rate, required this.onSaved});
  final Auth auth;
  final Map<String, dynamic>? rate;
  final void Function(String line) onSaved;

  @override
  State<_FeeSheet> createState() => _FeeSheetState();
}

class _FeeSheetState extends State<_FeeSheet> {
  late final _channel = TextEditingController(text: _str(widget.rate?['channel']));
  late final _percent = TextEditingController(text: widget.rate == null ? '' : bpToPercent(_int(widget.rate!['percent_bp'])));
  late final _flat = TextEditingController(text: _int(widget.rate?['flat_kobo']) > 0 ? feeInput(_int(widget.rate!['flat_kobo'])) : '');
  late final _cap = TextEditingController(text: widget.rate?['cap_kobo'] is num ? feeInput(_int(widget.rate!['cap_kobo'])) : '');
  bool _tried = false;
  bool _busy = false;
  String? _error;

  List<TextEditingController> get _boxes => [_channel, _percent, _flat, _cap];

  @override
  void initState() {
    super.initState();
    for (final c in _boxes) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    for (final c in _boxes) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _save() async {
    final problem = feeProblem(_channel.text, _percent.text, _flat.text, _cap.text);
    setState(() => _tried = true);
    if (problem != null) return;
    setState(() => (_busy = true, _error = null));
    try {
      final r = (await widget.auth.transport.send(
        'PUT',
        '/v1/money/fee-rates',
        body: {
          'channel': _channel.text.trim(),
          'percent_bp': percentToBp(_percent.text) ?? 0,
          'flat_kobo': nairaKobo(_flat.text) ?? 0,
          if (_cap.text.trim().isNotEmpty) 'cap_kobo': nairaKobo(_cap.text),
        },
      ) as Map).cast<String, dynamic>();
      if (!mounted) return;
      Navigator.of(context).pop();
      widget.onSaved('Fee for ${r['channel']} saved: ${rateWords(r)}.');
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final editing = widget.rate != null;
    final problem = feeProblem(_channel.text, _percent.text, _flat.text, _cap.text);
    return TkFormSheet(
      title: editing ? 'Change the fee for ${_channel.text}' : 'Add a fee',
      crumb: 'Fees',
      action: 'Save fee',
      onAction: _busy ? null : _save,
      children: [
        TkKitField(
          label: 'Connection',
          hint: 'As the money log names it: the rail and the connection, such as paystack/main.',
          child: TkTextBox(controller: _channel, plain: true, hint: 'paystack/main', enabled: !editing),
        ),
        if (!editing) KnownChannels(auth: widget.auth, controller: _channel),
        TkButtonRow([
          TkKitField(label: 'Percent of the amount', child: TkTextBox(controller: _percent, money: true, hint: '1.5')),
          TkKitField(label: 'Flat fee (₦)', child: TkTextBox(controller: _flat, money: true)),
        ]),
        TkKitField(label: 'Cap (₦, optional)', hint: 'The most one payment’s fee can be.', child: TkTextBox(controller: _cap, money: true)),
        if (_tried && problem != null) _problemText(t, problem),
        if (_error != null) TkErrorBox(_error!),
      ],
    );
  }
}

/// money.ts knownChannels: names of accounts already used, each once, in
/// order, cash left out.
List<String> knownChannels(Iterable<String> a, Iterable<String> b) => ({...a, ...b}..removeWhere((c) => c.isEmpty || c == 'cash')).toList()..sort();

/// Money.tsx useKnownChannels: the accounts already used (the fees' and
/// the money waiting to be matched), offered under an account's box; one
/// pressed is typed in.
class KnownChannels extends StatefulWidget {
  const KnownChannels({super.key, required this.auth, required this.controller});
  final Auth auth;
  final TextEditingController controller;

  @override
  State<KnownChannels> createState() => _KnownChannelsState();
}

class _KnownChannelsState extends State<KnownChannels> {
  List<String> _names = const [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    Future<List<String>> read(String path, String key) async {
      try {
        final r = (await widget.auth.transport.send('GET', path) as Map).cast<String, dynamic>();
        return [for (final x in _maps(r[key])) _str(x['channel'])];
      } on Object {
        return const [];
      }
    }

    final got = await Future.wait([read('/v1/money/fee-rates', 'fee_rates'), read(unmatchedPath, 'payments')]);
    if (mounted) setState(() => _names = knownChannels(got[0], got[1]));
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    if (_names.isEmpty) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.only(top: 8),
      child: Wrap(
        spacing: 8,
        runSpacing: 8,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Text('Used before:', style: tkHint(t)),
          for (final n in _names) TkSmallButton(label: n, semantics: 'Use $n', onPressed: () => widget.controller.text = n),
        ],
      ),
    );
  }
}

/// The file to send: a dashed box, its name once chosen.
class _FilePick extends StatelessWidget {
  const _FilePick({required this.label, required this.semantics, required this.onTap});
  final String label;
  final String semantics;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TapArea(
      child: Semantics(
        button: true,
        label: semantics,
        excludeSemantics: true,
        onTap: onTap,
        child: GestureDetector(
          onTap: onTap,
          child: CustomPaint(
            painter: _Dashes(t.muted.withValues(alpha: 0.5)),
            child: Container(
              padding: const EdgeInsets.symmetric(vertical: 14, horizontal: 12),
              decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(12)),
              child: Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  TkIcon('b-note', size: 18, color: t.text),
                  const SizedBox(width: 8),
                  Flexible(child: Text(label, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 14.5, weight: 600, color: t.text))),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _Dashes extends CustomPainter {
  _Dashes(this.color);
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final p = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.5;
    final path = Path()..addRRect(RRect.fromRectAndRadius(Offset.zero & size, const Radius.circular(12)));
    for (final m in path.computeMetrics()) {
      for (var d = 0.0; d < m.length; d += 9) {
        canvas.drawPath(m.extractPath(d, math.min(d + 5, m.length)), p);
      }
    }
  }

  @override
  bool shouldRepaint(_Dashes old) => old.color != color;
}
