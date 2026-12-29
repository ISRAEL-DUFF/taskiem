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
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show TkSwitch, TkSwitchRow, errorWords, nairaKobo;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/page.dart';
import '../kit/polling.dart';
import '../kit/icon.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkSaid, TkWide, TkWrong, showTkOpenSheet, tkOnLine;
import '../kit/open_pages.dart' show TkSoftCta;
import '../kit/open_pay.dart' show TkTaskRing;
import '../kit/open_school.dart' show TkPageFigure;
import '../kit/open_stock.dart' show TkDashedBox, TkTwoFields;
import '../kit/motion.dart' show tkStill;
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox, TkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'attachments.dart' show handOffFile;
import 'bills_page.dart' show BillsPage;
import 'groups.dart' show askSure, pickOneOf;
import 'invoice_match.dart' show InvoiceMatchPage, channelWords, unmatchedPath;
import 'labels_page.dart' show LabelsPage;
import 'pay_sheet.dart' show nairaTyped;
import 'payouts_page.dart' show PaidOutSection, PayoutPage, PayoutsPage, payoutsPath;
import 'settlements.dart' show MoneyMoved, TerminalsSection;
import 'spending.dart' show SpendingCard;
import 'terminals_page.dart' show terminalDaysPath;
import 'things_page.dart' show ThingsPage, thingsOnly;
import 'invoices_page.dart' show InvoicesPage, openInvoice;
import 'money_in_settings.dart' show MoneyInSettingsPage;
import 'money_week_card.dart' show AccountantRow;
import 'money_in.dart' show ExplainDraft, ExplainFields, MoneyInByKind, Reasons, cashReasons, explainRefusal, explainedLine, loadReasons, offeredReasons;
import 'money_sheets.dart' show dateLabel;
import 'product_form.dart' show SaveKey;
import 'stock_page.dart' show feeTyped;
import 'pages_page.dart' show PlacedPages;
import 'thread.dart' show showHeadMenu;
import 'treat_line.dart' show LabelPickSheet, TreatChoices;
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
        // Other dates: the figures of those before are not shown as theirs.
        setState(() {
          if (_choice == 'custom') (_sum = null, _then = null, _thenFor = null, _recent = null);
        });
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
    showTkOpenSheet<void>(
      context,
      (_) => _Exports(when: periodWords(p), reveals: _page.auth.can('pii.reveal'), export: (kind, reveal) => _export(kind, p, reveal)),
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
        if (bars && !buckets.any(moneyMoved)) ...[
          // Nothing to chart: said in a line.
          const SizedBox(height: 22),
          Text(noMoneyWords(_choice), style: soft),
        ] else if (bars) ...[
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
  const _Exports({required this.when, required this.reveals, required this.export});

  /// The period, under the title.
  final String when;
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
    final look = TkLook.of(context);
    return TkSheet(
      title: 'Download',
      sub: widget.when,
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 0, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 0, 4, 8),
            child: Text('A CSV file for your accountant or a spreadsheet: share it, or keep it in your files.', style: tkText(size: 15, lineHeight: 1.45, color: t.muted)),
          ),
          TkPanel(
            inset: 56,
            children: [
              for (final (kind, label, help) in moneyExports)
                TkListRow(
                  title: _getting == kind ? 'Getting it…' : label,
                  sub: help,
                  subLines: 3,
                  icon: switch (kind) { 'invoices' => 'b-receipt', 'journal' => 'b-table', _ => 'b-money' },
                  trailing: AnimatedOpacity(
                    duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 160),
                    opacity: _getting == null ? 1 : 0.4,
                    child: TkIcon('b-download', size: 22, stroke: 1.8, color: look.accent),
                  ),
                  chevron: false,
                  semanticsLabel: 'Download ${label.toLowerCase()}, $help',
                  onTap: _getting != null
                      ? null
                      : () async {
                          setState(() => _getting = kind);
                          await widget.export(kind, _reveal);
                          if (mounted) setState(() => _getting = null);
                        },
                ),
              if (widget.reveals)
                TkListRow(
                  title: 'Customers’ names in Invoices',
                  titleLines: 2,
                  sub: 'The access is recorded',
                  icon: 'b-people',
                  merge: false,
                  trailing: TkSwitch(label: 'Customers’ names in Invoices. The access is recorded', on: _reveal, onChanged: (v) => setState(() => _reveal = v)),
                  chevron: false,
                ),
            ],
          ),
        ],
      ),
    );
  }
}

/// MoneyBars: a period's money in and out, a pair of bars a day (or an
/// hour); pressing one shows its figures. Up to 14 can be pressed; more
/// are drawn. Every figure is a press away, on a sheet ([MoneyFigures]).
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
        // Under the chart, in grey: the bar picked, and all the figures a
        // press away.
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
            TkInWords(
              label: 'See the figures',
              onTap: () => showTkOpenSheet<void>(context, (_) => MoneyFigures(buckets: b, unit: widget.unit, now: widget.now)),
            ),
          ],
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

/// Whether any money moved in a bucket.
bool moneyMoved(Map<String, dynamic> x) => _int(x['in_settled_kobo']) != 0 || _int(x['out_settled_kobo']) != 0 || _int(x['payments']) != 0;

/// A period with no money in or out, in place of its chart.
String noMoneyWords(String choice) => switch (choice) {
  'today' => 'No money in or out yet today',
  'yesterday' => 'No money in or out yesterday',
  'week' => 'No money in or out yet this week',
  'month' => 'No money in or out yet this month',
  _ => 'No money in or out on these days',
};

/// Under the figures: how many hours (or days) of the period had none, those
/// still to come left out.
String quietWords(List<Map<String, dynamic>> buckets, String unit, DateTime now) {
  final begun = buckets.where((x) => !(DateTime.tryParse(_str(x['from']))?.isAfter(now) ?? false));
  final quiet = begun.where((x) => !moneyMoved(x)).length;
  if (quiet == 0) return '';
  final what = quiet == 1 ? 'the other ${unit == 'hour' ? 'hour' : 'day'}' : 'the other $quiet ${unit == 'hour' ? 'hours' : 'days'}';
  return 'No money moved in $what${begun.length < buckets.length ? ' so far' : ''}.';
}

/// A period's money by the hour or the day, only those that had any, the
/// newest first, as a small table with its total; the quiet ones in a line.
class MoneyFigures extends StatelessWidget {
  const MoneyFigures({super.key, required this.buckets, required this.unit, required this.now});
  final List<Map<String, dynamic>> buckets;
  final String unit;
  final DateTime now;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final hour = unit == 'hour';
    final some = buckets.where(moneyMoved).toList().reversed.toList();
    int sum(String k) => some.fold(0, (a, x) => a + _int(x[k]));
    final inAll = sum('in_settled_kobo'), outAll = sum('out_settled_kobo');
    final quiet = quietWords(buckets, unit, now);
    final head = tkText(size: 14, lineHeight: 1.35, color: t.muted);
    final amount = tkOpenAmount(color: t.text);
    // As wide as the most each holds, the total; with large text or large
    // figures, both under the hour instead, whole.
    final scaler = MediaQuery.textScalerOf(context);
    double wide(int k) {
      final p = TextPainter(text: TextSpan(text: naira(k), style: amount), textDirection: TextDirection.ltr, textScaler: scaler, maxLines: 1)..layout();
      final w = p.width + 1;
      p.dispose();
      return w;
    }

    String name(Map<String, dynamic> x) {
      final w = bucketLong(_str(x['from']), unit, now).replaceAll(' to ', ' – ');
      return w[0].toUpperCase() + w.substring(1);
    }

    return TkSheet(
      title: hour ? 'Hour by hour' : 'Day by day',
      fit: true,
      body: LayoutBuilder(
        builder: (context, box) {
          final a = math.max(wide(inAll), scaler.scale(40)), b = math.max(wide(outAll), scaler.scale(40));
          const gap = 18.0;
          final under = box.maxWidth - 40 - a - b - 2 * gap < scaler.scale(hour ? 112 : 96);
          Widget money(int k, Color color, double width) => SizedBox(
            width: width,
            child: Text(k == 0 ? '–' : naira(k), textAlign: TextAlign.right, maxLines: 1, softWrap: false, style: tkOpenAmount(color: k == 0 ? t.muted : color)),
          );
          Widget line(Widget first, int into, int out, String said) => Semantics(
            container: true,
            label: '$said: in ${naira(into)}, out ${naira(out)}',
            excludeSemantics: true,
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 11),
              child: under
                  ? Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        first,
                        const SizedBox(height: 3),
                        Wrap(
                          spacing: 16,
                          children: [
                            for (final (w, k, c) in [('In', into, look.accent), ('Out', out, t.text)])
                              if (k != 0) Text.rich(TextSpan(text: '$w ', style: head, children: [TextSpan(text: naira(k), style: tkOpenAmount(color: c))])),
                          ],
                        ),
                      ],
                    )
                  : Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [Expanded(child: first), const SizedBox(width: gap), money(into, look.accent, a), const SizedBox(width: gap), money(out, t.text, b)],
                    ),
            ),
          );
          return ListView(
            shrinkWrap: true,
            padding: const EdgeInsets.fromLTRB(20, 4, 20, 26),
            children: [
              if (!under)
                ExcludeSemantics(
                  child: Padding(
                    padding: const EdgeInsets.only(bottom: 8),
                    child: Row(
                      children: [
                        Expanded(child: Text(hour ? 'Hour' : 'Day', style: head)),
                        SizedBox(width: a, child: Text('In', textAlign: TextAlign.right, style: head)),
                        SizedBox(width: gap + b, child: Text('Out', textAlign: TextAlign.right, style: head)),
                      ],
                    ),
                  ),
                ),
              for (final x in some) ...[
                const TkOpenLine(),
                line(
                  Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(name(x), style: tkText(size: 16, weight: 500, lineHeight: 1.35, color: t.text)),
                      Text(counted(_int(x['payments']), 'payment'), style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                    ],
                  ),
                  _int(x['in_settled_kobo']),
                  _int(x['out_settled_kobo']),
                  '${bucketLong(_str(x['from']), unit, now)}, ${counted(_int(x['payments']), 'payment')}',
                ),
              ],
              const TkOpenLine(dashed: true),
              line(Text('Total', style: tkText(size: 16, weight: 600, lineHeight: 1.35, color: t.text)), inAll, outAll, 'Total'),
              if (quiet.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 6), child: Text(quiet, style: tkText(size: 14, lineHeight: 1.4, color: t.muted))),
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

/// money.ts closeUndoable: a person's close can be undone for 24 hours; one
/// that closed by itself cannot.
bool closeUndoable(Map<String, dynamic> l, DateTime now) {
  final at = DateTime.tryParse(_str(l['closed_at']));
  return !const {'open', 'resolved'}.contains(l['status']) && at != null && now.difference(at) < const Duration(hours: 24);
}

/// money.ts closeProblem.
String? closeProblem(String status, String recovered, String note, {int? leakKobo}) {
  if (status.isEmpty) return 'Choose how it was closed.';
  if (status == 'recovered') {
    if (recovered.trim().isEmpty) return 'Say how much was recovered.';
    final k = nairaKobo(recovered);
    if (k == null || k <= 0) return 'The amount recovered is a number of naira, such as 25000 or 25000.50.';
    if (leakKobo != null && k > leakKobo) return 'The leak is ${naira(leakKobo)}: no more than that came back.';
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

  // The open look (docs/spec/mobile-app-look.md, "The last pages"): what is
  // open, large; each leak on a line of its own, who has it and Close under.
  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final leaks = _leaks;
    final tt = _totals;
    final manage = widget.auth.can('invoice.manage');
    final user = widget.auth.me?.user;
    final myId = user?.id;
    final names = {for (final m in _people) _str(m['user_id']): _str(m['name']).isNotEmpty ? _str(m['name']) : _str(m['email'])};
    return TkPageScreen(
      title: 'Leaks',
      description: 'Money your business may be losing, found by Taskiem: payments with no invoice, overdue invoices, money paid twice or too much, and fees above what you agreed.',
      backLabel: 'Back to Money',
      onRefresh: _load,
      children: [
        if (tt != null)
          TkPageFigure(
            semanticsLabel: 'Open leaks: ${_int(tt['open'])}, ${naira(_int(tt['open_kobo']))}. Recovered so far: ${naira(_int(tt['recovered_kobo']))}',
            label: 'Open leaks',
            end: '${_int(tt['open'])} open',
            figure: naira(_int(tt['open_kobo'])),
            line: '${naira(_int(tt['recovered_kobo']))} recovered so far',
          ),
        TkWide(
          child: TkChips<String>(
            label: 'Show',
            chips: const [('open', 'Open'), ('closed', 'Closed'), ('all', 'All')],
            on: _status,
            onPick: (v) async {
              if (v == _status) return;
              setState(() => (_status = v, _leaks = null));
              await _load();
            },
          ),
        ),
        if (_said.isNotEmpty) TkSaid([_said]),
        if (_error != null) TkErrorBox(_error!),
        if (leaks == null && _error == null) const TkLoading(rows: 3, label: 'Loading leaks…'),
        if (leaks != null && leaks.isEmpty)
          TkEmpty(
            mark: 'b-check',
            ring: true,
            title: _status == 'open' ? 'No open leaks' : 'No leaks to show',
            line: _status == 'open' ? 'Taskiem looks every 15 minutes and lists here anything that may be costing you money.' : null,
          ),
        if (leaks != null && leaks.isNotEmpty)
          TkPanel(
            inset: 12,
            children: [
              for (final l in leaks)
                _LeakRow(
                  key: ValueKey(l['id']),
                  auth: widget.auth,
                  leak: l,
                  manage: manage,
                  all: _status == 'all',
                  me: myId == null ? null : (id: myId, name: (user?.name ?? '').isNotEmpty ? user!.name! : (user?.email ?? '')),
                  people: _people,
                  names: names,
                  onDone: (line) {
                    setState(() => _said = line);
                    _load();
                  },
                ),
            ],
          ),
        if (!manage && leaks != null && leaks.isNotEmpty) const TkQuiet('You can see these. Someone who manages invoices can assign and close them.'),
      ],
    );
  }
}

/// One leak: what it is and how much, what happened, and who has it with
/// Close under it; one closed says how, and by whom.
class _LeakRow extends StatefulWidget {
  const _LeakRow({
    super.key,
    required this.auth,
    required this.leak,
    required this.manage,
    this.all = false,
    required this.me,
    required this.people,
    required this.names,
    required this.onDone,
  });
  final Auth auth;
  final Map<String, dynamic> leak;
  final bool manage;

  /// Among closed ones: an open one says it is.
  final bool all;
  final ({String id, String name})? me;
  final List<Map<String, dynamic>> people;
  final Map<String, String> names;
  final void Function(String line) onDone;

  @override
  State<_LeakRow> createState() => _LeakRowState();
}

class _LeakRowState extends State<_LeakRow> {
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
    final v = await pickOneOf(
      context,
      title: 'Assign to',
      value: now,
      open: true,
      faces: true,
      icons: const {'': 'b-person'},
      choices: [('', 'No one', ''), for (final c in choices) (c.id, c.id == me?.id ? 'Me (${c.name})' : c.name, '')],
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
    final name = who == 'You' ? (me?.name ?? 'You') : who;
    final canAssign = widget.manage && !_busy;
    final assign = canAssign ? () => _assign(choices, kind) : null;
    final said = 'Assign to: ${assigned.isEmpty ? 'No one' : (assigned == me?.id ? 'Me (${me!.name})' : who)}';
    final reopened = reopenedLine(l, widget.names, me?.id);
    final undoable = widget.manage && closeUndoable(l, DateTime.now());
    final note = _str(l['note']);
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    // Whose it is: nobody's says Assign; someone's, their face and name.
    final Widget whose = !widget.manage
        ? Text(assigned.isEmpty ? 'No one has it yet' : 'Assigned to $who', style: small)
        : assigned.isEmpty
        ? TkInWords(label: 'Assign', semantics: said, flush: true, icon: 'b-person', worded: true, size: 16, room: const EdgeInsets.symmetric(vertical: 9), onTap: assign)
        : Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              ExcludeSemantics(child: GestureDetector(onTap: assign, child: TkFace(tkInitials(name), size: 26, name: name))),
              Flexible(child: TkInWords(label: who, semantics: said, size: 16, room: const EdgeInsets.fromLTRB(10, 9, 0, 9), onTap: assign)),
            ],
          );
    final closed = open ? '' : '${closedLine(l, widget.names, me?.id)}${_str(l['closed_at']).isNotEmpty ? ' on ${dateLabel(_str(l['closed_at']))}' : ''}';
    return TkListRow(
      title: kind,
      titleLines: 3,
      leading: const SizedBox.shrink(),
      sub: plainSentence(_str(l['detail'])),
      subLines: 12,
      amount: naira(_int(l['amount_kobo'])),
      amountSub: _shortDay(_str(l['opened_at'])),
      under: note.isEmpty && reopened.isEmpty && closed.isEmpty && !(open && widget.all)
          ? null
          : Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (open && widget.all) Text('Open', style: small.merge(tkStandOut(look.orangeInk))),
                if (closed.isNotEmpty) Text(closed, style: small.merge(tkStandOut(l['status'] == 'recovered' ? look.accent : t.muted))),
                if (reopened.isNotEmpty) Text('$reopened on ${dateLabel(_str(l['reopened_at']))}', style: small),
                if (note.isNotEmpty) Text('Note: $note', style: small),
              ],
            ),
      foot: !open && invoice.isEmpty && _error == null && !undoable
          ? null
          : Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (invoice.isNotEmpty)
                  TkInWords(label: 'See the invoice', size: 16, flush: true, room: const EdgeInsets.fromLTRB(0, 7, 12, 7), onTap: () => openInvoice(context, widget.auth, invoice)),
                if (open)
                  Wrap(
                    spacing: 26,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: [
                      whose,
                      if (widget.manage)
                        TkInWords(
                          label: 'Close',
                          semantics: 'Close: $kind',
                          size: 16,
                          room: const EdgeInsets.symmetric(vertical: 9),
                          onTap: _busy ? null : () => showTkOpenSheet<void>(context, (_) => _CloseLeak(auth: widget.auth, leak: l, kind: kind, onDone: widget.onDone)),
                        ),
                    ],
                  ),
                if (undoable)
                  TkInWords(
                    label: 'Undo: open it again',
                    semantics: 'Undo: open $kind again',
                    size: 16,
                    flush: true,
                    room: const EdgeInsets.fromLTRB(0, 9, 12, 9),
                    onTap: _busy
                        ? null
                        : () => _run(() async {
                            await widget.auth.transport.send('POST', '/v1/money/leaks/${Uri.encodeComponent(_str(l['id']))}/reopen', body: const {});
                            return '$kind is open again.';
                          }),
                  ),
                if (_error != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkErrorBox(_error!)),
              ],
            ),
    );
  }
}

/// "10 Nov", the year only when it is not this one.
String _shortDay(String iso) {
  final d = dateLabel(iso);
  if (d.isEmpty) return '';
  final p = d.split(' ');
  return '${p[0]} ${p[1].substring(0, 3)}${p[2] == '${DateTime.now().year}' ? '' : ' ${p[2]}'}';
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

  String? get _problem =>
      closeProblem(_how, _recovered.text, _note.text, leakKobo: _int(widget.leak['amount_kobo'])) ?? (_asksWhat ? _what.problem(withAmount: false) : null);

  void _choose(String v) {
    setState(() => _how = v);
    if (v == 'not_a_leak' && _moneyIn && !_asked) {
      _asked = true;
      loadReasons(widget.auth, entry: _str(widget.leak['entry_id'])).then((r) {
        if (mounted && r != null) setState(() => _reasons = r);
      });
    }
  }

  Future<void> _close() async {
    final problem = _problem;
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
    final look = TkLook.of(context);
    final l = widget.leak;
    final problem = _problem;
    const icons = {'recovered': 'b-check', 'written_off': 'b-x', 'not_a_leak': 'b-query'};
    return TkFormSheet(
      title: 'How it was closed',
      crumb: '${naira(_int(l['amount_kobo']))} · ${widget.kind}',
      fit: true,
      action: 'Close leak',
      onAction: _busy ? null : _close,
      wrong: _tried ? problem : null,
      children: [
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkPanel(
              inset: 56,
              children: [
                for (final (v, label, help) in closeChoices)
                  if (!_asksWhat || _how == v)
                    Semantics(
                      selected: _how == v,
                      child: TkListRow(
                        title: label,
                        sub: help,
                        subLines: 3,
                        icon: icons[v] ?? 'b-check',
                        iconColor: look.accent,
                        chevron: false,
                        semanticsLabel: '$label. $help',
                        trailing: TkTaskRing(done: _how == v),
                        onTap: () => _choose(v),
                      ),
                    ),
              ],
            ),
            if (_asksWhat)
              Align(
                alignment: Alignment.centerLeft,
                child: Padding(
                  padding: const EdgeInsets.only(left: 48),
                  child: TkInWords(label: 'Something else happened', size: 16, flush: true, room: const EdgeInsets.fromLTRB(0, 9, 12, 9), onTap: () => setState(() => _how = '')),
                ),
              ),
          ],
        ),
        if (_asksWhat)
          ExplainFields(draft: _what, withAmount: false, withNote: false, unknown: true, reasons: _reasons?.reasons ?? offeredReasons, words: _reasons?.words ?? const []),
        TkFormGroup(
          children: [
            if (_how == 'recovered')
              TkKitField(
                label: 'Amount recovered',
                hint: 'The leak is ${naira(_int(l['amount_kobo']))}.',
                child: TkTextBox(controller: _recovered, money: true, prefix: '₦', figure: 31),
              ),
            TkKitField(label: 'Note (optional)', child: TkTextBox(controller: _note, lines: 2, max: 500, grip: false, hint: _how == 'recovered' ? 'They took it off the next order' : 'Anything to remember')),
          ],
        ),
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
  'type': [RegExp(r'^(dr ?/ ?cr|cr ?/ ?dr|d/c|c/d|debit ?/ ?credit|credit ?/ ?debit)$')],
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
  final type = amount.isEmpty ? '' : pick('type');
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
    'type': type,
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
    if (split) ...[v('in'), v('out')] else ...[v('amount'), v('type')],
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
    if (f['split'] == true) ...{'in': v('in'), 'out': v('out')} else ...{'amount': v('amount'), if (v('type').isNotEmpty) 'type': v('type')},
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

/// A refusal's sentence as a title: no full stop after it.
String plainTitle(String s) => s.endsWith('.') ? s.substring(0, s.length - 1) : s;

/// How many lines the file has under its names, a line break inside quotes
/// not counted.
int _csvLines(String text) {
  var n = 0, quoted = false, any = false;
  for (final c in text.codeUnits) {
    if (c == 0x22) quoted = !quoted;
    if (!quoted && c == 0x0A) {
      if (any) n++;
      any = false;
    } else if (c > 0x20) {
      any = true;
    }
  }
  if (any) n++;
  return n > 0 ? n - 1 : 0;
}

/// money.ts addedLine.
String addedLine(Map<String, dynamic> r) {
  var s = 'Added ${_lines(_int(r['added']))}, skipped ${_int(r['skipped'])} already in the log.';
  final paired = _int(r['paired']), waiting = _int(r['waiting']);
  if (paired > 0) s += ' ${_lines(paired)} confirmed money written down by hand.';
  if (waiting > 0) s += ' ${_lines(waiting)} ${waiting == 1 ? 'waits' : 'wait'} for you below.';
  // Read the wrong way round, a file shows it here.
  if (r['in_lines'] != null && r['out_lines'] != null) {
    final i = _int(r['in_lines']), o = _int(r['out_lines']);
    s +=
        ' The file has ${i > 0 ? '${naira(_int(r['in_kobo']))} coming in (${_lines(i)})' : 'no money coming in'}'
        ' and ${o > 0 ? '${naira(_int(r['out_kobo']))} going out (${_lines(o)})' : 'none going out'}.';
  }
  return s;
}

/// money.ts alsoInLine: a file whose lines are there under another account's
/// name already; empty when none is.
String alsoInLine(Map<String, dynamic> r) {
  final other = _str(r['also_in']);
  final n = _int(r['also_lines']);
  if (other.isEmpty || n == 0) return '';
  return '${_lines(n)} of this file ${n == 1 ? 'is' : 'are'} already under $other. If $other and ${_str(r['channel'])} are one account, take this statement out below: its money is counted twice.';
}

/// money.ts uploadWords: what an upload holds.
String uploadWords(Map<String, dynamic> u) {
  final n = _int(u['lines']), gone = _int(u['taken_out']);
  final of = '${_lines(n)}: ${naira(_int(u['in_kobo']))} in, ${naira(_int(u['out_kobo']))} out';
  if (gone >= n) return '$of. Taken out';
  return gone > 0 ? '$of. $gone taken out, ${n - gone} still counted' : of;
}

/// money.ts takenOutLine: what taking a statement out did.
String takenOutLine(Map<String, dynamic> r) {
  final kept = _int(r['kept']);
  if (kept == 0) return '${_lines(_int(r['taken_out']))} taken out.';
  return '${_lines(_int(r['taken_out']))} taken out. ${_lines(kept)} ${kept == 1 ? 'stays: it counts' : 'stay: they count'} for an invoice, an order or a sale, or ${kept == 1 ? 'confirms' : 'confirm'} money written down by hand.';
}

const _commonColumns = {'date': 'date', 'description': 'description', 'amount': 'amount', 'reference': 'reference', 'balance': 'balance'};

const _columnFields = [
  ('date', 'Date', false, null),
  ('description', 'Description', false, null),
  ('amount', 'Amount', false, false),
  ('type', 'DR or CR', true, false),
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

  /// The file is in the log already under another account's name.
  String _twice = '';
  bool _tried = false;
  bool _busy = false;
  String? _error;
  List<Map<String, dynamic>> _waiting = const [];
  String? _waitError;
  List<Map<String, dynamic>> _uploads = const [];

  @override
  void initState() {
    super.initState();
    _channel.addListener(() => setState(() {}));
    _loadWaiting();
    _loadUploads();
  }

  Future<void> _loadUploads() async {
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/money/statements') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _uploads = _maps(r['statements']));
    } on Object {
      // None shown.
    }
  }

  /// The wrong file, or one read the wrong way round: its lines out again.
  Future<void> _takeOut(Map<String, dynamic> u) async {
    final yes = await askSure(
      context,
      title: 'Take this statement out?',
      body: 'Its ${_lines(_int(u['lines']) - _int(u['taken_out']))} for ${u['channel']} count in no figure any more, but those matched to an invoice, an order or a sale stay. You can upload the right file after.',
      ok: 'Take it out',
      icon: 'undo',
      cancel: 'Keep it',
    );
    if (!yes || !mounted) return;
    setState(() => (_busy = true, _error = null));
    try {
      final r = (await widget.auth.transport.send('POST', '/v1/money/statements/${Uri.encodeComponent(_str(u['id']))}/remove', body: const {}) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_said = takenOutLine(r), _twice = ''));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    await Future.wait([_loadUploads(), _loadWaiting()]);
    if (mounted) setState(() => _busy = false);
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

  /// The file's columns matched by hand, asked for before it is sent.
  bool _mine = false;

  /// After an upload the form is away until another is wanted.
  bool _form = true;

  Future<void> _match() async {
    final m = await _matching();
    if (mounted) setState(() => (_headers = m.headers, _cols = m.form));
  }

  Future<void> _pickFile() async {
    final f = await pickStatement();
    if (f == null || !mounted) return;
    setState(() => (_file = f, _refusal = null, _said = '', _headers = null, _cols = null));
    // Another file: its own columns.
    if (_mine) await _match();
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
      _twice = alsoInLine(r);
      _cols = null;
      _headers = null;
      _file = null;
      _tried = false;
      _mine = false;
      _form = false;
    });
    if (_int(r['waiting']) > 0) _loadWaiting();
    _loadUploads();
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

  // The open look: the account and the file on the page itself, and the
  // transfers that wait for you after.
  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final manage = widget.auth.can('invoice.manage');
    final cols = _cols;
    final problem = channelProblem(_channel.text) ?? _fileProblem ?? (cols == null ? null : columnsProblem(cols));
    final refusal = _refusal;
    return TkPageScreen(
      title: 'Upload a statement',
      description: manage
          ? 'For a bank account Taskiem has no connection to: download its statement as a CSV and upload it here. Lines already in the money log are skipped, so uploading the same days again adds nothing twice.'
          : null,
      backLabel: 'Back to Money',
      children: [
        if (!manage)
          const TkQuiet('You can see money, but not add to it. Someone who manages invoices can upload statements.')
        else ...[
          if (_said.isNotEmpty) TkSaid([_said]),
          if (_twice.isNotEmpty)
            TkCallout(leading: TkSquare('b-alert', color: look.orange), title: 'Is this one account under two names?', sub: _twice, subLines: 8, color: look.orange),
          if (!_form) ...[
            ..._waitingLines(t),
            tkOnLine(TkSoftCta(label: 'Upload another statement', icon: 'b-upload', onTap: () => setState(() => (_form = true, _said = '', _twice = '')))),
            ..._uploaded(),
          ] else ...[
            tkOnLine(
              TkKitField(
                label: 'Account',
                hint: 'The bank and the account, with a / between them.',
                child: TkTextBox(controller: _channel, plain: true, hint: 'gtbank/current'),
              ),
            ),
            KnownChannels(auth: widget.auth, controller: _channel),
            _file == null
                ? TkDashedBox(label: 'Choose the file', semantics: 'Statement file: none chosen', sub: 'A CSV with date, description and amount', onTap: _busy ? null : _pickFile)
                : TkDashedBox(label: _file!.name, icon: 'b-file', semantics: 'Statement file: ${_file!.name}', sub: '${_lines(_csvLines(_text))} · Change the file', onTap: _busy ? null : _pickFile),
            if (refusal != null)
              Semantics(
                liveRegion: true,
                container: true,
                child: TkCallout(
                  leading: TkSquare('b-alert', color: look.red),
                  title: plainTitle(refusal.message),
                  sub: [
                    if (refusal.missing.isNotEmpty && cols != null) 'Match the file’s columns here, then upload again.',
                    for (final p in refusal.problems) 'Line ${p.row}: ${p.why}',
                  ].join('\n'),
                  subLines: 60,
                  color: look.red,
                ),
              ),
            if (cols == null || _mine)
              TkSwitchRow(
                label: 'Match columns myself',
                hint: 'A file with other columns is matched once, then remembered',
                on: _mine,
                onChanged: _busy
                    ? null
                    : (v) {
                        setState(() => _mine = v);
                        if (!v) {
                          setState(() => (_cols = null, _headers = null));
                        } else if (_file != null) {
                          _match();
                        }
                      },
              ),
            if (cols != null && _headers != null) ..._columns(t, cols, _headers!),
            if (_tried && problem != null) TkWrong(problem),
            if (_error != null) TkErrorBox(_error!),
            tkOnLine(
              TkCta(
                label: _busy ? 'Uploading…' : 'Upload statement',
                onTap: _busy
                    ? null
                    : () {
                        setState(() => _tried = true);
                        if (problem != null) return;
                        _upload();
                      },
              ),
            ),
            ..._waitingLines(t),
            ..._uploaded(),
          ],
        ],
      ],
    );
  }

  List<Widget> _columns(TkTokens t, Map<String, Object> cols, List<String> headers) {
    final split = cols['split'] == true;
    Widget field(String key) {
      final (_, label, optional, _) = _columnFields.firstWhere((c) => c.$1 == key);
      final now = cols[key] as String? ?? '';
      return TkKitField(
        field: false,
        label: label,
        child: TkPickBox(
          label: label,
          shown: now.isEmpty ? (optional ? 'Not in the file' : 'Choose a column') : now,
          empty: now.isEmpty,
          onTap: () async {
            final v = await pickOneOf(
              context,
              title: label,
              value: now,
              open: true,
              choices: [if (optional) ('', 'Not in the file', ''), for (final h in headers) (h, h, '')],
            );
            if (v != null && mounted) setState(() => cols[key] = v);
          },
        ),
      );
    }

    final account = _channel.text.trim();
    return [
      _titled('Match the columns', 'Choose which of the file’s columns holds each part of a line. This is remembered for ${account.isEmpty ? 'this account' : account}.'),
      TkFormGroup(
        children: [
          field('date'),
          field('description'),
          TkKitField(
            label: 'The amounts are',
            field: false,
            hint: split ? null : 'Money out has a minus sign in that column, or DR in one beside it.',
            child: TkChoiceChips<bool>(
              label: 'The amounts are',
              chips: const [(false, 'In one column'), (true, 'In two: in and out')],
              on: split,
              onPick: (v) => setState(() => cols['split'] = v),
            ),
          ),
          if (split) TkTwoFields(field('in'), field('out')) else TkTwoFields(field('amount'), field('type')),
          TkTwoFields(field('reference'), field('balance')),
        ],
      ),
    ];
  }

  /// A part of the page, and what it is for close under its name.
  Widget _titled(String title, String line, {int? count}) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [TkSection(title: title, count: count, children: const []), TkQuiet(line)],
  );

  /// The statements uploaded last, each taken out whole.
  List<Widget> _uploaded() => [
    if (_uploads.isNotEmpty) ...[
      _titled('Statements you uploaded', 'Uploaded the wrong file, or money out came in as money in? Take the statement out, then upload it again.'),
      TkPanel(
        inset: 12,
        children: [
          for (final u in _uploads)
            TkListRow(
              title: _str(u['channel']),
              leading: const SizedBox.shrink(),
              sub: '${dateLabel(_str(u['at']))} · ${uploadWords(u)}',
              subLines: 3,
              foot: _int(u['taken_out']) >= _int(u['lines'])
                  ? null
                  : Align(
                      alignment: AlignmentDirectional.centerStart,
                      child: TkInWords(
                        label: 'Take out',
                        size: 16,
                        flush: true,
                        semantics: 'Take out the statement of ${u['channel']}, ${dateLabel(_str(u['at']))}',
                        room: const EdgeInsets.fromLTRB(0, 9, 14, 9),
                        onTap: _busy ? null : () => _takeOut(u),
                      ),
                    ),
            ),
        ],
      ),
    ],
  ];

  /// Transfers to confirm: each line with the one it may be, Same money or
  /// Different money under it.
  List<Widget> _waitingLines(TkTokens t) => [
    if (_last case final l?)
      tkOnLine(
        Wrap(
          spacing: 16,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Semantics(liveRegion: true, child: TkQuiet(l.said)),
            TkInWords(label: 'Undo', size: 16, flush: true, semantics: 'Undo: ${l.said}', room: const EdgeInsets.fromLTRB(0, 9, 14, 9), onTap: _busy ? null : _takeBack),
          ],
        ),
      ),
    if (_waiting.isNotEmpty) ...[
      _titled('Transfers to confirm', 'These lines of your statement may be money someone already recorded by hand. Same money counts it once; Different money adds it as new money.', count: _waiting.length),
      if (_waitError != null) TkErrorBox(_waitError!),
      TkPanel(
        inset: 12,
        children: [
          for (final l in _waiting)
            TkListRow(
              title: _str(l['description']).isNotEmpty ? _str(l['description']) : 'No description',
              titleLines: 3,
              leading: const SizedBox.shrink(),
              sub: 'Money ${l['direction'] == 'out' ? 'out' : 'in'} · ${l['channel']} · ${dateLabel(_str(l['occurred_at']))}',
              amount: naira(_int(l['amount_kobo'])),
              foot: Padding(
                padding: const EdgeInsets.only(top: 10),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    for (final c in _maps(l['candidates']))
                      Padding(
                        padding: const EdgeInsets.only(bottom: 8),
                        child: TkSmallButton(
                          label: 'Same money: ${[
                            if (_str(c['description']).isNotEmpty) _str(c['description']),
                            if (_int(c['amount_kobo']) != _int(l['amount_kobo'])) naira(_int(c['amount_kobo'])),
                            dateLabel(_str(c['occurred_at'])),
                            if (_str(c['channel']).isNotEmpty && c['channel'] != l['channel']) 'written down as ${c['channel']}',
                          ].join(', ')}',
                          primary: true,
                          onPressed: _busy ? null : () => _decide(l, _str(c['entry_id'])),
                        ),
                      ),
                    TkInWords(label: 'Different money', size: 16, flush: true, room: const EdgeInsets.fromLTRB(0, 9, 14, 9), onTap: _busy ? null : () => _decide(l, null)),
                  ],
                ),
              ),
            ),
        ],
      ),
    ],
  ];

  /// The last answer, to take back at once: a wrong press counts money
  /// twice, or not at all.
  ({String entry, String said})? _last;

  Future<void> _takeBack() async {
    setState(() => (_busy = true, _waitError = null));
    try {
      await widget.auth.transport.send('POST', '/v1/money/entries/${Uri.encodeComponent(_last!.entry)}/ask-again', body: const {});
      if (mounted) setState(() => _last = null);
      await _loadWaiting();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _decide(Map<String, dynamic> l, String? entry) async {
    setState(() => (_busy = true, _waitError = null));
    try {
      final r = await widget.auth.transport.send(
        'POST',
        '/v1/money/statement-waiting/${Uri.encodeComponent(_str(l['id']))}',
        body: entry == null ? {'decision': 'different'} : {'decision': 'same', 'entry_id': entry},
      );
      final id = r is Map ? _str(r['entry_id']) : '';
      if (mounted) {
        setState(
          () => _last = id.isEmpty
              ? null
              : (entry: id, said: '${naira(_int(l['amount_kobo']))} on ${dateLabel(_str(l['occurred_at']))} is ${entry != null ? 'the same money: counted once.' : 'different money: added.'}'),
        );
      }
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
  if (date.isNotEmpty && date.compareTo(_day(now)) > 0) return 'The date is in the future.';
  if (kind == 'expense') {
    if (vendor.trim().length > 120) return 'The vendor is at most 120 characters.';
    if (category.trim().length > 60) return 'The label is at most 60 characters.';
  }
  return channelProblem(channel, optional: true);
}

/// Money > Cash and expenses: what the money log cannot hear from a
/// connection, under the person's name.
class MoneyEntriesPage extends StatefulWidget {
  const MoneyEntriesPage({super.key, required this.auth, this.now, this.again});
  final Auth auth;

  /// Money taken out because it was wrong, to put right and add again.
  final ({String kind, int amountKobo, String day, String description, String vendor, String category, String channel})? again;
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
  SaveKey _key = SaveKey();
  bool _tried = false;
  bool _busy = false;
  String _said = '';
  String? _error;

  /// What cash in was; 'unknown' is a payment for an invoice or an order,
  /// which waits in To match.
  final _what = ExplainDraft();
  Reasons? _reasons;
  late final _labels = TreatChoices(widget.auth);

  void _setKind(String v) {
    setState(() => _kind = v);
    if (v != 'cash_in' || _reasons != null) return;
    loadReasons(widget.auth).then((r) {
      if (mounted && r != null) setState(() => _reasons = r);
    });
  }

  Future<void> _pickLabel() async {
    if (!_labels.ready) await _labels.load();
    if (!mounted) return;
    final l = await showTkOpenSheet<({String? id, String name})>(
      context,
      (_) => LabelPickSheet(
        choices: _labels,
        item: _description.text.trim().isEmpty ? 'What it was for' : _description.text.trim(),
        now: _labels.labels?.where((x) => x.name.toLowerCase() == _category.text.trim().toLowerCase()).firstOrNull?.id,
        make: false,
      ),
    );
    if (l != null && mounted) _category.text = l.name;
  }

  List<TextEditingController> get _boxes => [_amount, _date, _description, _vendor, _category, _channel];

  @override
  void initState() {
    super.initState();
    _what.addListener(() => setState(() {}));
    if (widget.again case final a?) {
      _setKind(a.kind);
      _amount.text = a.amountKobo > 0 ? nairaTyped(a.amountKobo) : '';
      _date.text = a.day;
      _description.text = a.description;
      _vendor.text = a.vendor;
      _category.text = a.category;
      _channel.text = a.channel;
    }
    for (final c in _boxes) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    for (final c in _boxes) {
      c.dispose();
    }
    _what.dispose();
    _labels.dispose();
    super.dispose();
  }

  String? get _problem => _entryWrong ?? (_kind != 'cash_in' ? null : _what.problem(withAmount: false)?.replaceFirst('Choose what the money was.', 'Say what the cash was.'));

  String? get _entryWrong => entryProblem(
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
      if (_kind == 'cash_in' && _what.says) 'explain': _what.body(withAmount: false),
    };
    final toMatch = _kind == 'cash_in' && _what.reason == 'unknown';
    setState(() => (_busy = true, _error = null));
    try {
      final r = (await widget.auth.transport.send('POST', '/v1/money/entries', body: body, headers: {'Idempotency-Key': _key.of(body)}) as Map).cast<String, dynamic>();
      final what = entryKinds.firstWhere((k) => k.$1 == _kind).$2;
      if (mounted) {
        setState(() {
          _said = r['created'] == false
              ? '$what of ${naira(kobo)} was already in the money log; nothing was added twice.'
              : '$what of ${naira(kobo)} added to the money log.${toMatch ? ' Match it to its invoice or order in To match.' : ''}';
          _key = SaveKey();
          _tried = false;
          _amount.clear();
          _description.clear();
          _vendor.clear();
          _category.clear();
          _what.other.clear();
          _what.pick('');
          _date.text = _day(_now);
        });
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  // The open look: what it is as tabs, how much large, then the rest.
  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final manage = widget.auth.can('invoice.manage');
    final kind = entryKinds.firstWhere((k) => k.$1 == _kind, orElse: () => entryKinds.first);
    final today = _day(_now);
    final day = _date.text.isEmpty ? today : _date.text;
    final words = dateLabel(day).replaceFirst(RegExp(' ${_now.year}\$'), '');
    final dateWords = day == today ? 'Today, $words' : words;
    return TkPageScreen(
      title: 'Cash and expenses',
      description: manage
          ? 'Money that moves without a connection Taskiem hears from: cash taken and paid out, and what the business spends. Each entry is added to the money log under your name.'
          : null,
      backLabel: 'Back to Money',
      under: manage
          ? TkChips<String>(label: 'What it is', chips: [for (final (v, label, _) in entryKinds) (v, label)], on: _kind, onPick: _setKind)
          : null,
      children: [
        if (!manage)
          const TkQuiet('You can see money, but not add to it. Someone who manages invoices can enter cash and expenses.')
        else ...[
          if (_said.isNotEmpty) TkSaid([_said]),
          const SizedBox(height: 2),
          TkFormGroup(
            children: [
              TkKitField(label: 'How much?', hint: kind.$3, child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 31, hint: '0')),
              TkKitField(label: 'What it was for', child: TkTextBox(controller: _description, max: 300, hint: _kind == 'expense' ? 'Diesel for the generator' : (_kind == 'cash_in' ? 'Mama Bisi, for change in the till' : 'Change for the riders'))),
              TkKitField(label: 'Date', field: false, child: TkPickBox(label: 'Date', shown: dateWords, icon: 'b-calendar', onTap: _pickDate)),
              if (_kind == 'expense')
                TkTwoFields(
                  TkKitField(label: 'Vendor (optional)', child: TkTextBox(controller: _vendor, max: 120, voice: false)),
                  TkKitField(
                    label: 'Label (optional)',
                    field: false,
                    child: TkPickBox(label: 'Label', shown: _category.text.isEmpty ? 'Choose' : _category.text, empty: _category.text.isEmpty, onTap: () => unawaited(_pickLabel())),
                  ),
                ),
              TkKitField(
                label: 'Account (optional)',
                hint: 'Leave it as cash, or name an account, such as gtbank/current.',
                child: TkTextBox(controller: _channel, plain: true, hint: 'cash'),
              ),
            ],
          ),
          KnownChannels(auth: widget.auth, controller: _channel),
          if (_kind == 'cash_in') ...[
            const TkQuiet('Leave out sales at the counter and orders paid in cash: they are counted already.'),
            ExplainFields(
              draft: _what,
              title: 'What was the cash?',
              withAmount: false,
              withNote: false,
              unknown: true,
              unknownWords: const ('It paid an invoice or order', 'It waits in To match, where you match it', 'b-receipt'),
              reasons: cashReasons(_reasons?.reasons),
              words: _reasons?.words ?? const [],
            ),
          ],
          if (_tried && _problem != null) TkWrong(_problem!),
          if (_error != null) TkErrorBox(_error!),
          tkOnLine(TkCta(label: 'Add to the money log', onTap: _busy ? null : _save)),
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
String rateWords(Map<String, dynamic> r) => _rateOnly(r) + (r['cap_kobo'] is num ? ', at most ${naira(_int(r['cap_kobo']))}' : '');

/// [rateWords] without its cap.
String _rateOnly(Map<String, dynamic> r) {
  final bp = _int(r['percent_bp']), flat = _int(r['flat_kobo']);
  return [if (bp > 0 || flat == 0) '${bpToPercent(bp)}%', if (flat > 0) naira(flat)].join(' + ');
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
  void _open([Map<String, dynamic>? r]) => showTkOpenSheet<void>(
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

  // The open look: the fees agreed, each opening its sheet; + adds one.
  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final manage = widget.auth.can('invoice.manage');
    final list = _rates;
    return TkPageScreen(
      title: 'Fees',
      description: 'The fee you agreed with each payments connection: a percent of the amount, a flat fee, or both, up to a cap.',
      backLabel: 'Back to Money',
      onRefresh: _load,
      action: manage ? TkHeadButton(icon: 'b-plus', label: 'Add a fee', primary: true, onTap: _open) : null,
      children: [
        if (list == null || list.isNotEmpty)
          TkCallout(
            leading: TkSquare('b-bolt', color: look.accent),
            title: 'Above the agreed rate becomes a leak',
            sub: 'So you can claim the difference back.',
            color: look.accent,
          ),
        if (_said.isNotEmpty) TkSaid([_said]),
        if (_error != null) TkErrorBox(_error!),
        if (list == null && _error == null) const TkLoading(rows: 2, label: 'Loading the fees…'),
        if (list != null && list.isEmpty)
          const TkEmpty(
            mark: 'b-money',
            ring: true,
            title: 'No fees agreed yet',
            line: 'Add the rate from your agreement with each payments connection. A fee above it becomes a leak, so you can claim the difference back.',
          ),
        if (list != null && list.isNotEmpty)
          TkPanel(
            inset: 56,
            children: [
              for (final r in list)
                TkListRow(
                  title: _railName(_str(r['channel'])),
                  icon: _railIcon(_str(r['channel'])),
                  iconColor: look.accent,
                  sub: _str(r['channel']),
                  subLines: 2,
                  amount: _int(r['percent_bp']) == 0 && _int(r['flat_kobo']) > 0 ? '${naira(_int(r['flat_kobo']))} each' : _rateOnly(r),
                  amountSub: r['cap_kobo'] is num ? 'up to ${naira(_int(r['cap_kobo']))}' : null,
                  semanticsLabel: '${manage ? 'Change the fee for ' : ''}${r['channel']}: ${rateWords(r)}',
                  trailing: manage ? const TkGoes() : null,
                  chevron: false,
                  onTap: manage ? () => _open(r) : null,
                ),
            ],
          ),
        if (!manage) const TkQuiet('Someone who manages invoices can add and change fees.'),
      ],
    );
  }
}

/// The rail a connection is on, by name ("Paystack"): its whole name is
/// the line under it.
String _railName(String channel) => channelWords(channel.split('/').first);

/// A card for a company that takes cards, a bank for one that gives account
/// numbers.
String _railIcon(String channel) => const {'monnify', 'wallet', 'providus', 'wema', 'gtbank', 'zenith', 'opay'}.contains(channel.split('/').first) ? 'b-bank' : 'b-card';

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
  late final _flat = TextEditingController(text: _int(widget.rate?['flat_kobo']) > 0 ? feeTyped(_int(widget.rate!['flat_kobo'])) : '');
  late final _cap = TextEditingController(text: widget.rate?['cap_kobo'] is num ? feeTyped(_int(widget.rate!['cap_kobo'])) : '');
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

  Future<void> _remove() async {
    final channel = _channel.text.trim();
    final yes = await askSure(
      context,
      title: 'Remove this fee?',
      body: 'Fees on $channel are no longer checked against it. You can add it again.',
      ok: 'Remove',
      icon: 'b-x',
      cancel: 'Keep it',
    );
    if (!yes || !mounted) return;
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send('DELETE', '/v1/money/fee-rates', query: {'channel': channel});
      if (!mounted) return;
      Navigator.of(context).pop();
      widget.onSaved('Fee for $channel removed.');
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  /// The accounts money has come through, once read: a fee for another name
  /// checks nothing.
  List<String> _known = const [];

  bool get _unknown => widget.rate == null && _known.isNotEmpty && channelProblem(_channel.text) == null && !_known.contains(_channel.text.trim());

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
    final editing = widget.rate != null;
    final problem = feeProblem(_channel.text, _percent.text, _flat.text, _cap.text);
    final quiet = TkTheme.tokens(context).muted;
    return TkFormSheet(
      title: editing ? 'Change the fee' : 'Add a fee',
      crumb: editing ? _railName(_channel.text) : 'Fees',
      fit: true,
      action: 'Save fee',
      onAction: _busy ? null : _save,
      wrong: _tried ? problem : null,
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Connection',
              hint: 'As the money log names it: the rail and the connection${editing ? '' : ', such as paystack/main'}.',
              child: TkTextBox(
                controller: _channel,
                plain: true,
                hint: 'paystack/main',
                enabled: !editing,
                end: editing ? ExcludeSemantics(child: TkIcon('b-lock', size: 19, stroke: 1.8, color: quiet)) : null,
              ),
            ),
            if (!editing) KnownChannels(auth: widget.auth, controller: _channel, onKnown: (names) => setState(() => _known = names)),
            if (_unknown) TkQuiet('No money has come through ${_channel.text.trim()} yet. Check the spelling: a fee for a name Taskiem does not know checks nothing.'),
            TkTwoFields(
              TkKitField(
                label: 'Percent of the amount',
                child: TkTextBox(controller: _percent, decimal: true, hint: '1.5', end: ExcludeSemantics(child: Text('%', style: tkText(size: 17, color: quiet)))),
              ),
              TkKitField(label: 'Flat fee', child: TkTextBox(controller: _flat, money: true, prefix: '₦')),
            ),
            TkKitField(label: 'Cap (optional)', hint: 'The most one payment’s fee can be.', child: TkTextBox(controller: _cap, money: true, prefix: '₦')),
          ],
        ),
        if (editing) Center(child: TkTextButton(label: 'Remove this fee', onTap: _busy ? null : _remove)),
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
  const KnownChannels({super.key, required this.auth, required this.controller, this.onKnown});

  /// Told the names once they are read.
  final void Function(List<String> names)? onKnown;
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

    // Every account money has moved through, as Transactions names them.
    Future<List<String>> moved() async {
      try {
        final r = (await widget.auth.transport.send('GET', '/v1/money/entries', query: const {'movements': 'true'}) as Map).cast<String, dynamic>();
        return ((r['channels'] as List?) ?? const []).whereType<String>().toList();
      } on Object {
        return const [];
      }
    }

    final got = await Future.wait([read('/v1/money/fee-rates', 'fee_rates'), read(unmatchedPath, 'payments'), moved()]);
    if (!mounted) return;
    setState(() => _names = knownChannels([...got[0], ...got[1]], got[2]));
    widget.onKnown?.call(_names);
  }

  @override
  Widget build(BuildContext context) {
    if (_names.isEmpty) return const SizedBox.shrink();
    return tkOnLine(
      Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('Used before', style: tkText(size: 14, lineHeight: 1.4, color: TkTheme.tokens(context).muted)),
          Wrap(
            spacing: 26,
            children: [
              for (final n in _names) TkInWords(label: n, semantics: 'Use $n', size: 16, flush: true, room: const EdgeInsets.symmetric(vertical: 8), onTap: () => widget.controller.text = n),
            ],
          ),
        ],
      ),
    );
  }
}
