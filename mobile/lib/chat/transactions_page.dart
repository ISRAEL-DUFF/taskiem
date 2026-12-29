// Transactions (docs/spec/transactions-page.md; the web's
// pages/Transactions.tsx, lib/transactions.ts), as a phone bank's list:
// every movement of the business's money log, in and out, newest first,
// in one run like the Wallet's recent ones, each row with its own day and time; a search box always in view (a name, a
// reference, an amount) and Filters beside it (when, money in or out, a
// status, an account, matched or not), the filters on as chips with ✕
// and Clear; what is shown summed up (in, out, net); more as the list is
// scrolled; Export in the head (a PDF statement or a CSV of exactly what
// the filters show) through the phone's share sheet; and one transaction
// on its own page: its amount large with its status, when, the reference
// with Copy, the fee, the account, who, what it paid for, each status it
// had, and Share receipt.

import 'dart:math' as math;
import 'dart:async' show Timer, unawaited;
import 'dart:typed_data';

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show GetMoneyEntryResponse, GetMoneyEntryResponseEntry, GetMoneyEntryResponseEntryCountsItem, MoneyExplanation, ListMoneyEntriesResponse, ListMoneyEntriesResponseEntriesItem, MoneyTotals;
import '../app/auth.dart';
import '../kit/filters.dart' show TkChoiceChips, TkFilterBar;
import '../kit/forms.dart' show TkSwitchRow, errorWords;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart' show TkSmallButton, TkTextButton;
import '../kit/list.dart' show TkEmpty, TkLoading, TkSearchBox;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart' show TkChips, TkFormGroup, TkFormSheet, TkHeadButton, TkListRow, TkMoneyRow, TkPanel, TkRoute, TkSection, tkWordsWide;
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkFactLines, TkWrong, showTkOpenSheet, tkOnLine;
import '../kit/open_pages.dart' show TkSoftCta;
import '../kit/open_pay.dart' show TkTaskRing;
import '../kit/open_stock.dart' show TkTwoFields;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart' show handOffFile;
import 'book_sheet.dart' show lagosDay, lagosTime;
import 'chat_link_page.dart' show shareWords;
import 'groups.dart' show askSure, pickOneOf;
import 'invoice_match.dart' show InvoiceMatchPage, channelWords;
import 'invoices_page.dart' show openInvoice;
import 'money_in.dart' show WhatItWasSection, offerStopRule, showExplainSheet, undoExplanation;
import 'treat_line.dart' show LabelPickSheet, TreatChoices;
import 'money_page.dart' show MoneyEntriesPage, MoneyStatementsPage, Period, lagosDate, periodFor, periodProblem, periodWords;
import 'money_sheets.dart' show dateLabel;
import 'storefront_orders_page.dart' show openStorefrontOrder;
import 'words.dart' show CardTone, listTime, naira;

typedef Movement = ListMoneyEntriesResponseEntriesItem;

void _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Opens Transactions: every transaction unless a period or an account is
/// given.
void openTransactions(
  BuildContext context,
  Auth auth, {
  String period = 'all',
  Period? custom,
  String channel = '',
  String direction = '',
  String matched = '',
  String reason = '',
  String sales = '',
  String q = '',
  String backLabel = 'Back to Money',
  DateTime Function()? now,
}) => _push(
  context,
  MoneyTransactionsPage(auth: auth, period: period, custom: custom, channel: channel, direction: direction, matched: matched, reason: reason, sales: sales, q: q, backLabel: backLabel, now: now),
);

/// Transactions for the period Money shows: the same choice, or its dates.
({String period, Period? custom}) txPeriodFrom(String choice, Period p) =>
    choice != 'custom' && txPeriods.any((c) => c.$1 == choice) ? (period: choice, custom: null) : (period: 'custom', custom: p);

// --- the filters ---

/// The periods offered: everything first, then Money's, then dates.
const txPeriods = [
  ('all', 'All time'),
  ('today', 'Today'),
  ('week', 'This week'),
  ('month', 'This month'),
  ('last_month', 'Last month'),
  ('custom', 'Choose dates'),
];

const txDirections = [('', 'All'), ('in', 'Money in'), ('out', 'Money out')];

/// The statuses the server keeps, as a bank says them.
const txStatuses = [('', 'Any'), ('settled', 'Successful'), ('pending', 'Pending'), ('failed', 'Failed'), ('reversed', 'Reversed')];

const txMatched = [('', 'Any'), ('yes', 'Matched'), ('no', 'Not matched'), ('explained', 'Not for an invoice')];

/// Every sale (`sales=all`): money in that a counter sale, a rider's cash,
/// a sale with no invoice or POS and cash takings count, as Money in by
/// kind's Sales.
const txSales = [('', 'Any'), ('all', 'Sales only')];

/// What money in was said to be (docs/spec/money-in-not-for-an-invoice.md).
const txReasons = [
  ('', 'Any'),
  ('owner_money', 'Owner’s money'),
  ('loan', 'A loan'),
  ('own_transfer', 'From our own account'),
  ('settlement', 'A payout of our sales'),
  ('sale', 'A sale with no invoice'),
  ('not_ours', 'Not ours: to send back'),
  ('other', 'Other'),
];

/// What the list is narrowed to.
class TxFilter {
  const TxFilter({this.period = 'all', this.custom = (from: '', to: ''), this.direction = '', this.status = '', this.channel = '', this.matched = '', this.reason = '', this.sales = '', this.q = ''});
  final String period;
  final Period custom;
  final String direction;
  final String status;
  final String channel;
  final String matched;

  /// Money in said to be this (owner_money, loan…), not for an invoice.
  final String reason;

  /// 'all': every sale (Money in by kind's Sales).
  final String sales;
  final String q;

  TxFilter copy({String? period, Period? custom, String? direction, String? status, String? channel, String? matched, String? reason, String? sales, String? q}) => TxFilter(
    period: period ?? this.period,
    custom: custom ?? this.custom,
    direction: direction ?? this.direction,
    status: status ?? this.status,
    channel: channel ?? this.channel,
    matched: matched ?? this.matched,
    reason: reason ?? this.reason,
    sales: sales ?? this.sales,
    q: q ?? this.q,
  );

  /// The period it means, or null for all time.
  Period? periodAt(DateTime now) => period == 'all' ? null : periodFor(period, now, custom);

  /// Why the chosen dates will be refused, or null.
  String? problemAt(DateTime now) => period == 'custom' ? periodProblem(custom) : null;

  /// Whether anything but the period narrows it.
  bool get narrowed => direction.isNotEmpty || status.isNotEmpty || channel.isNotEmpty || matched.isNotEmpty || reason.isNotEmpty || sales.isNotEmpty || q.trim().isNotEmpty;

  /// The period in words: "This month", "1 Oct 2026 to 31 Oct 2026".
  String periodWordsAt(DateTime now) {
    final p = periodAt(now);
    if (p == null) return 'All time';
    if (period == 'custom') return periodWords(p);
    return txPeriods.firstWhere((c) => c.$1 == period, orElse: () => (period, periodWords(p))).$2;
  }

  /// The filters on, as chips: their key and words (the search is in its
  /// box, not a chip).
  List<(String, String)> chipsAt(DateTime now) => [
    if (period != 'all') ('period', periodWordsAt(now)),
    if (direction.isNotEmpty) ('direction', _words(txDirections, direction)),
    if (status.isNotEmpty) ('status', _words(txStatuses, status)),
    if (channel.isNotEmpty) ('channel', whereWords(channel)),
    if (matched.isNotEmpty) ('matched', _words(txMatched, matched)),
    if (reason.isNotEmpty) ('reason', _words(txReasons, reason)),
    if (sales.isNotEmpty) ('sales', 'Sales'),
  ];

  /// The filter without one of its chips.
  TxFilter without(String key) => switch (key) {
    'period' => copy(period: 'all'),
    'direction' => copy(direction: ''),
    'status' => copy(status: ''),
    'channel' => copy(channel: ''),
    'matched' => copy(matched: ''),
    'reason' => copy(reason: ''),
    'sales' => copy(sales: ''),
    _ => this,
  };

  /// Everything off but the words searched.
  TxFilter cleared() => TxFilter(q: q);

  /// The query the list and the export share (no period for all time).
  Map<String, String> queryAt(DateTime now) {
    final p = periodAt(now);
    final words = q.trim();
    return {
      if (p != null) 'from': p.from,
      if (p != null) 'to': p.to,
      if (direction.isNotEmpty) 'direction': direction,
      if (status.isNotEmpty) 'status': status,
      if (channel.isNotEmpty) 'channel': channel,
      if (matched.isNotEmpty) 'matched': matched,
      if (reason.isNotEmpty) 'reason': reason,
      if (sales.isNotEmpty) 'sales': sales,
      if (words.isNotEmpty) 'q': words,
    };
  }
}

String _words(List<(String, String)> list, String v) => list.firstWhere((c) => c.$1 == v, orElse: () => (v, v)).$2;

// --- words (lib/transactions.ts) ---

const _kindWords = {
  'payment': 'Payment',
  'account_credit': 'Transfer in',
  'payout': 'Paid out',
  'refund': 'Refund',
  'pos_sale': 'Card sale',
  'pos_withdrawal': 'Cash withdrawn at a terminal',
  'fee': 'Fee',
  'statement': 'From a statement',
  'cash': 'Cash',
  'expense': 'Expense',
  'correction': 'Correction',
};

/// What kind of money it is, in words.
String kindWords(String kind) => _kindWords[kind] ?? kind.replaceAll('_', ' ');

/// Where it moved, in words; "Taskiem wallet" for Taskiem's own.
String whereWords(String? channel) {
  if (channel == null || channel.isEmpty) return '';
  return channelWords(channel);
}

/// A row's title: who a payout paid, where Taskiem made it ([paidTo]);
/// else what was typed or the vendor, else the kind.
String txTitle({String? description, String? vendor, String? paidTo, required String kind}) =>
    (paidTo ?? '').isNotEmpty ? paidTo! : (description ?? '').isNotEmpty ? description! : ((vendor ?? '').isNotEmpty ? vendor! : kindWords(kind));

/// Its amount with which way it went: "+₦4,500", "−₦1,200", "No amount".
String txAmount({int? amountKobo, required String direction, String? currency}) {
  if (amountKobo == null) return 'No amount';
  final amount = (currency ?? '').isNotEmpty ? '$currency ${(amountKobo / 100).toStringAsFixed(2)}' : naira(amountKobo);
  return '${direction == 'in' ? '+' : '−'}$amount';
}

/// A sum with its sign: "+₦4,500", "−₦1,200", "₦0".
String signedNaira(int kobo) => kobo == 0 ? naira(0) : '${kobo > 0 ? '+' : '−'}${naira(kobo.abs())}';

/// Taskiem's own references in the money log (`entered:` and an id, `sale:` and a key,
/// `posting:` and an id…): keys it keeps to record each movement once, which mean
/// nothing to a person (as the web's shownReference).
final _internalReference = RegExp(r'^(entered|chat|sale|rider-fee|remittance|posting|delivery|delivery-fee|tnt|payment|payments|purchase|thing-sale|withdraw):');

/// The reference as a person sees it: '' for one of Taskiem's own.
String shownReference(String? ref) => ref == null || _internalReference.hasMatch(ref) ? '' : ref;

/// A row's line: the time, the account, the reference, what it counts
/// towards: "10:00 · Paystack (main) · P-1 · invoice INV-0104".
///
/// On a row that says "To match" as its state ([matchShown]) not again.
String txSub(Movement m, DateTime now, {bool matchShown = false}) {
  final title = txTitle(description: m.description, vendor: m.vendor, paidTo: m.paidTo, kind: m.kind);
  final ref = shownReference(m.reference);
  final parts = <String>[
    txStamp(m.when, now),
    // What money in was, where it would say To match (§8.2).
    if ((m.whatItWas ?? '').isNotEmpty) m.whatItWas!.replaceAll("'", '’'),
    if ((m.paidFor ?? '').isNotEmpty) m.paidFor!,
    if (title != kindWords(m.kind)) kindWords(m.kind),
    whereWords(m.channel),
    if (ref.isNotEmpty && ref != title) ref.length > 18 ? '${ref.substring(0, 17)}…' : ref,
    if ((m.towards ?? '').isNotEmpty) m.towards!,
    if (m.toMatch && !matchShown) 'To match',
  ].where((s) => s.isNotEmpty);
  return parts.toSet().join(' · ');
}

/// A row's one grey line, short enough to show whole on a phone: when,
/// what it was for ("Refund", "Airtime"; else its kind), and where, the
/// account's own name in brackets left to the transaction's page. "Taskiem
/// wallet" is said only where there is nothing else to say, and "Paid
/// out" or "Payment" only where no account is (the founder, 27 December
/// 2026). Its reference and what it paid stay in [txSub], which a screen
/// reader hears, and on the page.
///
/// Found by a search ([q]) in its reference or what it paid, that goes
/// first after the time, so the row shows why it was found.
String txLine(Movement m, DateTime now, {String q = ''}) {
  final title = txTitle(description: m.description, vendor: m.vendor, paidTo: m.paidTo, kind: m.kind);
  final where = whereWords(m.channel).replaceAll(RegExp(r' \(.*\)$'), '');
  final ref = shownReference(m.reference);
  final found = q.trim().toLowerCase();
  bool has(String s) => found.isNotEmpty && s.toLowerCase().contains(found);
  final wallet = m.channel == 'iswallet/taskiem';
  final what = (m.whatItWas ?? '').isNotEmpty
      ? m.whatItWas!.replaceAll("'", '’')
      : (m.paidFor ?? '').isNotEmpty
      ? m.paidFor!
      : title == kindWords(m.kind) || (where.isNotEmpty && (m.kind == 'payout' || (m.kind == 'payment' && !wallet)))
      ? ''
      : kindWords(m.kind);
  final parts = <String>[
    txStamp(m.when, now),
    if (has(ref)) ref,
    if (has(m.towards ?? '')) m.towards!,
    what,
    if (!wallet || what.isEmpty) where,
  ].where((s) => s.isNotEmpty);
  return parts.toSet().join(' · ');
}

/// The money's status, as a bank says it, and its pill's tone.
({String word, CardTone tone}) txMoneyStatus(String status) => switch (status) {
  'failed' => (word: 'Failed', tone: CardTone.danger),
  'reversed' => (word: 'Reversed', tone: CardTone.plain),
  'pending' => (word: 'Pending', tone: CardTone.warn),
  _ => (word: 'Successful', tone: CardTone.lime),
};

/// Where it stands for the business: the money's status when it is not
/// successful, else whether it is matched (one transaction's page).
({String word, CardTone tone}) txStatus({required String status, required bool toMatch, String? towards, required String direction, String? currency, String? whatItWas}) {
  if (status != 'settled') return txMoneyStatus(status);
  if (toMatch) return (word: 'To match', tone: CardTone.warn);
  if ((towards ?? '').isNotEmpty) return (word: 'Matched', tone: CardTone.lime);
  if ((whatItWas ?? '').isNotEmpty) return (word: 'Not for an invoice', tone: CardTone.plain);
  if (direction == 'in' && (currency ?? '').isEmpty) return (word: 'Not matched', tone: CardTone.plain);
  return (word: direction == 'in' ? 'Received' : 'Paid', tone: CardTone.lime);
}

/// When a row was, on the row itself (the list runs on, with no day
/// headings, as the Wallet's recent ones do): "Today 09:00", "Yesterday
/// 16:00", "24 Nov 11:00", and the year when it is not this one.
String txStamp(DateTime when, DateTime now) {
  final iso = when.toUtc().toIso8601String();
  final time = lagosTime(iso);
  final day = txDay(when, now);
  if (day == 'Today' || day == 'Yesterday') return '$day $time';
  final label = dateLabel(lagosDay(iso));
  final year = ' ${lagosDate(now).substring(0, 4)}';
  return '${label.endsWith(year) ? label.substring(0, label.length - year.length) : label} $time';
}

/// The day a row falls on: "Today", "Yesterday", "24 Nov 2026".
String txDay(DateTime when, DateTime now) {
  final d = lagosDay(when.toUtc().toIso8601String());
  final today = lagosDate(now);
  if (d == today) return 'Today';
  if (d == lagosDate(now.subtract(const Duration(days: 1)))) return 'Yesterday';
  return dateLabel(d);
}

/// The rows by their Lagos day, newest first as they come.
List<({String day, List<Movement> rows})> txByDay(List<Movement> list, DateTime now) {
  final out = <({String day, List<Movement> rows})>[];
  for (final m in list) {
    final day = txDay(m.when, now);
    if (out.isNotEmpty && out.last.day == day) {
      out.last.rows.add(m);
    } else {
      out.add((day: day, rows: [m]));
    }
  }
  return out;
}

/// A day's successful naira money in less out.
int txNet(List<Movement> rows) => rows.fold(0, (n, m) {
  if (m.status != 'settled' || (m.currency ?? '').isNotEmpty || m.amountKobo == null) return n;
  return n + (m.direction == 'in' ? m.amountKobo! : -m.amountKobo!);
});

/// The summary strip's figures: money in, out and the net, each with its
/// line.
({String inWords, String outWords, String net, String inLine, String outLine, String netLine}) txSummary(MoneyTotals t) => (
  inWords: signedNaira(t.inSettledKobo),
  outWords: signedNaira(-t.outSettledKobo),
  net: signedNaira(t.inSettledKobo - t.outSettledKobo),
  inLine: 'Successful',
  outLine: t.feesKobo > 0 ? '${naira(t.feesKobo)} in fees' : 'Successful',
  netLine: t.count == 1 ? '1 transaction' : '${t.count} transactions',
);

/// What is still pending, and money in another currency, or ''.
String txAsideLine(MoneyTotals t) => [
  if (t.inPendingKobo > 0 || t.outPendingKobo > 0)
    '${[if (t.inPendingKobo > 0) '${naira(t.inPendingKobo)} in', if (t.outPendingKobo > 0) '${naira(t.outPendingKobo)} out'].join(' and ')} still pending',
  if ((t.payoutsKobo ?? 0) > 0) 'Not in these sums: ${naira(t.payoutsKobo!)} of payouts of your sales',
  if ((t.withdrawnKobo ?? 0) > 0) 'Not in these sums: ${naira(t.withdrawnKobo!)} given out at your POS',
  if (t.otherCurrencies == 1) '1 in another currency is not in these sums',
  if (t.otherCurrencies > 1) '${t.otherCurrencies} in other currencies are not in these sums',
].join('. ');

const _sourceWords = {
  'event': 'Told by the payments account',
  'lookup': 'Checked with the payments account',
  'step': 'From a workflow',
  'upload': 'From an uploaded statement',
  'entered': 'Entered by hand',
};

/// How it came into the log, in words.
String sourceWords(String s) => _sourceWords[s] ?? s;

const _statusWords = {'settled': 'Successful', 'pending': 'Pending', 'failed': 'Failed', 'reversed': 'Reversed'};

/// "25 Nov 2026, 09:00", in Lagos.
String txWhen(DateTime when) {
  final iso = when.toUtc().toIso8601String();
  return '${dateLabel(lagosDay(iso))}, ${lagosTime(iso)}';
}

/// One transaction as a row of a list (Transactions, the Wallet's
/// recent ones): which way it went, who or what, the time and reference,
/// the amount signed (money in in the lime's ink) and its status.
Widget txRow(BuildContext context, Movement m, {required DateTime now, required VoidCallback onTap, String q = ''}) {
  final s = txMoneyStatus(m.status);
  final title = txTitle(description: m.description, vendor: m.vendor, paidTo: m.paidTo, kind: m.kind);
  final amount = txAmount(amountKobo: m.amountKobo, direction: m.direction, currency: m.currency);
  final sub = txSub(m, now, matchShown: m.toMatch && m.status == 'settled');
  final into = m.direction == 'in';
  // A bank app's row (docs/spec/mobile-app-look.md, "Money pages"): its state
  // said only when it is not plain success; one waiting to be matched says so.
  final settled = m.status == 'settled';
  return TkMoneyRow(
    key: ValueKey('tx ${m.movement ?? m.id}'),
    title: title,
    sub: txLine(m, now, q: q),
    when: txStamp(m.when, now),
    into: into,
    green: settled,
    amount: amount,
    status: !settled ? s.word : (m.toMatch ? 'To match' : null),
    statusTone: !settled ? s.tone : CardTone.warn,
    semanticsLabel: '$title, ${into ? 'money in' : 'money out'} $amount, $sub, ${s.word}${m.toMatch ? ', to match' : ''}',
    onTap: onTap,
  );
}

/// Opens one transaction's page.
Future<void> openTransaction(BuildContext context, Auth auth, Movement m, {DateTime Function()? now}) =>
    Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => MoneyTransactionPage(auth: auth, id: m.id, row: m, now: now)));

// --- the list ---

class MoneyTransactionsPage extends StatelessWidget {
  const MoneyTransactionsPage({
    super.key,
    required this.auth,
    this.period = 'all',
    this.custom,
    this.channel = '',
    this.direction = '',
    this.matched = '',
    this.reason = '',
    this.sales = '',
    this.q = '',
    this.backLabel = 'Back to Money',
    this.now,
  });
  final Auth auth;

  /// Narrowed to start with (Money in by kind's rows): which way, matched,
  /// what it was and words searched.
  final String direction;
  final String matched;
  final String reason;
  final String sales;
  final String q;

  /// The period to open on (all time, or Money's own), the dates of a
  /// period chosen by hand, and an account (the Wallet's).
  final String period;
  final Period? custom;
  final String channel;
  final String backLabel;
  final DateTime Function()? now;

  // The open look (docs/spec/mobile-app-look.md, "Transactions").
  @override
  Widget build(BuildContext context) => TkOpen(child: _Transactions(this));
}

class _Transactions extends StatefulWidget {
  const _Transactions(this.page);
  final MoneyTransactionsPage page;

  @override
  State<_Transactions> createState() => _TransactionsState();
}

class _TransactionsState extends State<_Transactions> {
  MoneyTransactionsPage get _page => widget.page;
  late TxFilter _f = TxFilter(
    period: txPeriods.any((c) => c.$1 == _page.period) && (_page.period != 'custom' || _page.custom != null) ? _page.period : 'all',
    custom: _page.custom ?? (from: '', to: ''),
    channel: _page.channel,
    direction: _page.direction,
    matched: _page.matched,
    reason: _page.reason,
    sales: _page.sales,
    q: _page.q,
  );
  late final _q = TextEditingController(text: _page.q);
  Timer? _typing;
  List<Movement>? _rows;
  MoneyTotals? _totals;
  List<String> _channels = const [];
  String? _next;
  String? _error;
  bool _more = false;
  int _asked = 0;

  DateTime get _now => (_page.now ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _q.addListener(() {
      if (_q.text == _f.q) return;
      _typing?.cancel();
      _typing = Timer(const Duration(milliseconds: 350), () => _set(_f.copy(q: _q.text), typed: true));
    });
    _load();
  }

  @override
  void dispose() {
    _typing?.cancel();
    _q.dispose();
    super.dispose();
  }

  /// Another filter: what the one before found is not shown as its own.
  /// Words [typed] keep it until the answer comes, letter after letter.
  void _set(TxFilter f, {bool typed = false}) {
    setState(() {
      if (!typed) (_rows = null, _totals = null, _next = null, _error = null);
      _f = f;
    });
    _load();
  }

  Future<ListMoneyEntriesResponse> _ask({String? cursor}) => _askFor(_page.auth, _f, _now, cursor: cursor);

  Future<void> _load() async {
    if (_f.problemAt(_now) != null) {
      setState(() => (_rows = null, _totals = null, _next = null));
      return;
    }
    final asked = ++_asked;
    try {
      final r = await _ask();
      if (!mounted || asked != _asked) return;
      setState(() {
        _rows = r.entries;
        _totals = r.totals;
        _channels = r.channels ?? _channels;
        _next = r.next;
        _error = null;
      });
    } on Object catch (e) {
      if (mounted && asked == _asked) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _older() async {
    final next = _next;
    if (next == null || _more) return;
    final asked = _asked;
    setState(() => _more = true);
    try {
      final r = await _ask(cursor: next);
      if (!mounted || asked != _asked) return;
      setState(() => (_rows = [...?_rows, ...r.entries], _next = r.next));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _more = false);
    }
  }

  Future<void> _filters() async {
    final f = await showTkOpenSheet<TxFilter>(context, (_) => TxFilterSheet(auth: _page.auth, filter: _f, shown: _totals?.count, channels: _channels, now: _now));
    if (f != null && mounted) _set(f.copy(q: _f.q));
  }

  void _clear() {
    _typing?.cancel();
    _q.text = '';
    _set(const TxFilter());
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final now = _now;
    final problem = _f.problemAt(now);
    final rows = _rows;
    final totals = _totals;
    final chips = _f.chipsAt(now);
    // More as the list nears its end, as a bank's list loads it; Show
    // more stays for whoever wants to press it.
    return NotificationListener<ScrollNotification>(
      onNotification: (n) {
        if (n.metrics.axis == Axis.vertical && n.metrics.extentAfter < 300 && _next != null && !_more) unawaited(_older());
        return false;
      },
      child: TkPageScreen(
        title: 'Transactions',
        titleSize: 30,
        backLabel: _page.backLabel,
        description: 'Every payment in and out of the business, newest first. Search by ${_page.auth.can('pii.reveal') || _page.auth.isYou ? 'name' : 'description'}, reference or amount; Filters narrows it by date, money in or out, status and account; Export shares exactly what is shown.',
        action: problem == null
            ? TkHeadButton(icon: 'b-download', label: 'Export these transactions', onTap: () => showTxExport(context, _page.auth, _f, now: now))
            : null,
        under: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            // Who paid is searched for those who may see it.
            TkSearchBox(controller: _q, hint: _page.auth.can('pii.reveal') || _page.auth.isYou ? 'Name, reference or amount' : 'Description, reference or amount', label: 'Search transactions', margin: const EdgeInsets.fromLTRB(20, 4, 20, 4)),
            // As a bank app's list: all, money in, money out, a press away,
            // the rest behind Filter, over one line.
            DecoratedBox(
              position: DecorationPosition.foreground,
              decoration: BoxDecoration(border: Border(bottom: BorderSide(color: look.line))),
              child: Row(
                children: [
                  Expanded(
                    child: TkChips<String>(
                      label: 'Show',
                      line: false,
                      chips: [for (final (v, w) in txDirections) (v, w)],
                      on: _f.direction,
                      onPick: (v) => _set(_f.copy(direction: v)),
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(left: 8, right: 14),
                    child: TkTextButton(
                      icon: 'b-filter',
                      label: chips.isEmpty ? 'Filter' : 'Filter · ${chips.length}',
                      semantics: chips.isEmpty ? 'Filters: all transactions' : 'Filters, ${chips.length} on',
                      onTap: _filters,
                    ),
                  ),
                ],
              ),
            ),
            if (chips.isNotEmpty || _f.q.trim().isNotEmpty)
              Padding(
                padding: const EdgeInsets.fromLTRB(20, 6, 20, 0),
                child: TkFilterBar(button: false, chosen: chips, allWords: 'all transactions', onOpen: _filters, onRemove: (k) => _set(_f.without(k)), onClear: _clear),
              ),
          ],
        ),
        onRefresh: _load,
        children: [
          if (problem != null) TkCallout(leading: TkSquare('b-calendar', color: look.orange), title: problem, sub: 'Choose the dates again in Filters.', color: look.orange),
          if (_error != null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: _error!, color: look.red, subLines: 3),
          if (totals != null && problem == null && totals.count > 0) ..._summary(context, totals, now),
          if (rows == null && _error == null && problem == null) const TkLoading(rows: 5, label: 'Loading the transactions…'),
          if (rows != null && rows.isEmpty)
            TkEmpty(
              icon: 'money',
              title: _f.narrowed || _f.period != 'all' ? 'No transactions match' : 'No money has moved yet',
              line: _f.narrowed || _f.period != 'all'
                  ? [
                      ...chips.map((c) => c.$2),
                      if (_f.q.trim().isNotEmpty) '“${_f.q.trim()}”',
                    ].join(' · ')
                  : 'Money in and out shows here as it moves.',
              action: _f.narrowed || _f.period != 'all' ? TkSmallButton(label: 'Clear filters', raised: true, onPressed: _clear) : null,
            ),
          // One run, as on main: each row says its own day; no day headings.
          if (rows != null && rows.isNotEmpty)
            TkSection(
              inset: 56,
              children: [for (final m in rows) txRow(context, m, now: now, q: _f.q, onTap: () => openTransaction(context, _page.auth, m, now: _page.now))],
            ),
          if (_next != null && rows != null)
            Center(child: TkTextButton(label: _more ? 'Loading…' : 'Show more', onTap: _more ? null : _older)),
          if (rows != null && rows.isNotEmpty && _next == null)
            Center(child: Text('That is everything${_f.period == 'all' && !_f.narrowed ? '' : ' for these filters'}.', style: tkText(size: 13, color: t.muted))),
        ],
      ),
    );
  }

  List<Widget> _summary(BuildContext context, MoneyTotals totals, DateTime now) {
    final t = TkTheme.tokens(context);
    final s = txSummary(totals);
    final aside = txAsideLine(totals);
    final words = _f.periodWordsAt(now);
    return [
      Semantics(
        container: true,
        label: 'Shown: $words${_f.narrowed ? ', filtered' : ''}. Money in ${s.inWords}, money out ${s.outWords}, net ${s.net}, ${s.netLine}',
        excludeSemantics: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const SizedBox(height: 14),
            // In and out side by side, a thin line between them, money in
            // green; the net and what is pending under them.
            txInOut(context, inFigure: s.inWords.replaceFirst('+', ''), outFigure: s.outWords.replaceFirst('−', ''), inLine: s.inLine, outLine: s.outLine),
            const TkOpenLine(),
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 13, 4, 0),
              child: Text.rich(
                TextSpan(
                  text: 'Net ',
                  children: [TextSpan(text: s.net, style: tkOpenAmount(size: 14, weight: 650, color: t.text)), TextSpan(text: ' · ${s.netLine}')],
                ),
                style: tkText(size: 14, lineHeight: 1.45, color: t.muted),
              ),
            ),
            if (aside.isNotEmpty) Padding(padding: const EdgeInsets.fromLTRB(4, 2, 4, 0), child: Text(aside, style: tkText(size: 14, lineHeight: 1.45, color: t.muted))),
          ],
        ),
      ),
    ];
  }
}

/// The transactions [f] shows; the first page has their totals.
Future<ListMoneyEntriesResponse> _askFor(Auth auth, TxFilter f, DateTime now, {String? cursor, String? limit}) {
  final q = f.queryAt(now);
  return auth.api.listMoneyEntries(
    movements: 'true',
    from: q['from'],
    to: q['to'],
    direction: q['direction'],
    status: q['status'],
    channel: q['channel'],
    matched: q['matched'],
    reason: q['reason'],
    sales: q['sales'],
    q: q['q'],
    cursor: cursor,
    limit: limit,
  );
}

String _howMany(int n) => '${naira(n * 100).substring(1)} transaction${n == 1 ? '' : 's'}';

/// The Filters sheet: when (a period, or dates from and to), money in or
/// out, a status, an account, matched or not; its button says how many it
/// will show, Clear all under it.
class TxFilterSheet extends StatefulWidget {
  const TxFilterSheet({super.key, required this.auth, required this.filter, required this.channels, required this.now, this.shown});

  /// On You (personal-money.md §7) it is without the business's filters
  /// (the account, matched).
  final Auth auth;
  final TxFilter filter;

  /// How many the list shows now, once known.
  final int? shown;
  final List<String> channels;
  final DateTime now;

  @override
  State<TxFilterSheet> createState() => _TxFilterSheetState();
}

class _TxFilterSheetState extends State<TxFilterSheet> {
  late TxFilter _f = widget.filter;

  /// How many [_f] shows, asked again (after a moment) as it changes; null
  /// while not known, and where it could not be read.
  late int? _count = widget.shown;
  Timer? _soon;
  int _asked = 0;

  @override
  void dispose() {
    _soon?.cancel();
    super.dispose();
  }

  void _set(TxFilter f) {
    setState(() => (_f = f, _count = null));
    _soon?.cancel();
    final asked = ++_asked;
    if (f.problemAt(widget.now) != null) return;
    _soon = Timer(const Duration(milliseconds: 250), () async {
      try {
        final r = await _askFor(widget.auth, f, widget.now, limit: '1');
        if (mounted && asked == _asked) setState(() => _count = r.totals?.count);
      } on Object {
        // The button without a number.
      }
    });
  }

  Future<void> _date(bool first) async {
    final now = widget.now;
    // A date picked turns the period into dates of its own, starting from
    // the period chosen (or today).
    final base = _f.period == 'custom' ? _f.custom : (_f.periodAt(now) ?? (from: lagosDate(now), to: lagosDate(now)));
    final had = first ? base.from : base.to;
    final today = DateTime.parse('${lagosDate(now)}T12:00:00');
    final start = DateTime.tryParse('${had}T12:00:00') ?? today;
    final d = await showDatePicker(context: context, initialDate: start.isAfter(today) ? today : start, firstDate: DateTime(today.year - 5), lastDate: today);
    if (d == null || !mounted) return;
    final day = '${d.year.toString().padLeft(4, '0')}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';
    _set(_f.copy(period: 'custom', custom: first ? (from: day, to: base.to) : (from: base.from, to: day)));
  }

  Future<void> _account(List<String> channels) async {
    final v = await pickOneOf(
      context,
      title: 'Account',
      value: _f.channel,
      open: true,
      choices: [
        ('', 'Every account', ''),
        for (final c in channels) (c, whereWords(c), c == 'cash' ? 'Cash taken and paid by hand' : ''),
      ],
    );
    if (v != null && mounted) _set(_f.copy(channel: v));
  }

  Future<void> _reason() async {
    final v = await pickOneOf(context, title: 'What it was', value: _f.reason, open: true, choices: [for (final (v, w) in txReasons) (v, v.isEmpty ? 'Anything' : w, '')]);
    if (v != null && mounted) _set(_f.copy(reason: v));
  }

  @override
  Widget build(BuildContext context) {
    final now = widget.now;
    final n = _f.chipsAt(now).length;
    final problem = _f.problemAt(now);
    final period = _f.periodAt(now);
    final channels = {...widget.channels, if (_f.channel.isNotEmpty) _f.channel}.toList();
    final you = widget.auth.isYou;
    Widget chips(String label, List<(String, String)> list, String on, ValueChanged<String> pick) => TkKitField(
      label: label,
      field: false,
      child: Padding(
        padding: const EdgeInsets.only(top: 6),
        child: TkChoiceChips<String>(label: label, chips: list, on: on, onPick: pick),
      ),
    );
    return TkFormSheet(
      title: 'Filters',
      crumb: [if (widget.shown != null) _howMany(widget.shown!) else if (n == 0) 'All transactions', if (n > 0) '$n on'].join(' · '),
      fit: true,
      secondUnder: true,
      second: 'Clear all',
      onSecond: n == 0 ? null : () => _set(TxFilter(q: _f.q)),
      action: _count == null ? 'Show transactions' : 'Show ${_howMany(_count!)}',
      onAction: problem != null ? null : () => Navigator.of(context).pop(_f),
      children: [
        const SizedBox(height: 2),
        TkFormGroup(
          children: [
            chips('Date', [for (final c in txPeriods) if (c.$1 != 'custom') c], _f.period, (v) => _set(_f.copy(period: v))),
            TkTwoFields(
              TkKitField(label: 'From', field: false, child: TkPickBox(label: 'From', shown: period == null || period.from.isEmpty ? 'Any day' : dateLabel(period.from), empty: period == null || period.from.isEmpty, icon: 'b-calendar', onTap: () => _date(true))),
              TkKitField(label: 'To', field: false, child: TkPickBox(label: 'To', shown: period == null || period.to.isEmpty || period.to == lagosDate(now) ? 'Today' : dateLabel(period.to), icon: 'b-calendar', onTap: () => _date(false))),
            ),
            if (problem != null) TkWrong(problem),
            chips('Type', txDirections, _f.direction, (v) => _set(_f.copy(direction: v))),
            chips('Status', txStatuses, _f.status, (v) => _set(_f.copy(status: v))),
            if (channels.isNotEmpty && !you)
              TkKitField(label: 'Account', field: false, child: TkPickBox(label: 'Account', shown: _f.channel.isEmpty ? 'Every account' : whereWords(_f.channel), onTap: () => _account(channels))),
            if (!you) ...[
              chips('Matched to an invoice or order', txMatched, _f.matched, (v) => _set(_f.copy(matched: v))),
              TkKitField(
                label: 'Not for an invoice: what it was',
                field: false,
                child: TkPickBox(label: 'Not for an invoice: what it was', shown: _f.reason.isEmpty ? 'Anything' : txReasons.firstWhere((r) => r.$1 == _f.reason).$2, empty: _f.reason.isEmpty, onTap: _reason),
              ),
            ],
          ],
        ),
        if (!you) TkSwitchRow(label: 'Sales only', hint: 'Takings and sales with no invoice', on: _f.sales == 'all', onChanged: (on) => _set(_f.copy(sales: on ? 'all' : ''))),
      ],
    );
  }
}

// --- export ---

/// Export: a PDF statement or a CSV of exactly what the filters show, for
/// a period (the list's own, or this month for all time: an export is at
/// most 400 days), through the phone's share sheet.
Future<void> showTxExport(BuildContext context, Auth auth, TxFilter f, {required DateTime now}) =>
    showTkOpenSheet<void>(context, (_) => TxExportSheet(auth: auth, filter: f, now: now));

class TxExportSheet extends StatefulWidget {
  const TxExportSheet({super.key, required this.auth, required this.filter, required this.now});
  final Auth auth;
  final TxFilter filter;
  final DateTime now;

  @override
  State<TxExportSheet> createState() => _TxExportSheetState();
}

class _TxExportSheetState extends State<TxExportSheet> {
  late String _period = widget.filter.period == 'all' ? 'month' : widget.filter.period;
  String _format = 'pdf';
  bool _busy = false;

  TxFilter get _f => widget.filter.copy(period: _period);

  Future<void> _go() async {
    final f = _f;
    final p = f.periodAt(widget.now);
    if (p == null) return;
    setState(() => _busy = true);
    try {
      final q = Uri(queryParameters: {...f.queryAt(widget.now), if (_format == 'pdf') 'format': 'pdf'}).query;
      final bytes = await widget.auth.transport.bytes('/v1/money/exports/log?$q');
      final name = _format == 'pdf' ? 'statement-${p.from}-to-${p.to}.pdf' : 'transactions-${p.from}-to-${p.to}.csv';
      await handOffFile(Uint8List.fromList(bytes), name, _format == 'pdf' ? 'application/pdf' : 'text/csv', null);
      if (mounted) Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) {
        setState(() => _busy = false);
        showTkToast(context, errorWords(e), error: true);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final f = _f;
    final on = [...f.chipsAt(widget.now).where((c) => c.$1 != 'period').map((c) => c.$2), if (f.q.trim().isNotEmpty) '“${f.q.trim()}”'];
    final periods = [
      for (final c in txPeriods)
        if (c.$1 != 'all' && (c.$1 != 'custom' || widget.filter.period == 'custom')) (c.$1, c.$1 == 'custom' ? periodWords(widget.filter.custom) : c.$2),
    ];
    Widget format(String v, String title, String sub, String icon) => Semantics(
      checked: _format == v,
      child: TkListRow(
        key: ValueKey('format $v'),
        title: title,
        sub: sub,
        subLines: 2,
        icon: icon,
        iconColor: look.accent,
        chevron: false,
        trailing: TkTaskRing(done: _format == v),
        onTap: () => setState(() => _format = v),
      ),
    );
    return TkFormSheet(
      title: 'Export',
      crumb: on.isEmpty ? 'Every transaction of the period' : 'Only what the filters show',
      fit: true,
      actionIcon: _busy ? null : 'b-share',
      action: _busy ? 'Getting it…' : (_format == 'pdf' ? 'Share the statement' : 'Share the CSV'),
      onAction: _busy ? null : _go,
      children: [
        const SizedBox(height: 2),
        TkFormGroup(children: [TkKitField(
          label: 'Period',
          field: false,
          child: Padding(
            padding: const EdgeInsets.only(top: 6),
            child: TkChoiceChips<String>(label: 'Period to export', chips: periods, on: _period, onPick: (v) => setState(() => _period = v)),
          ),
        )]),
        if (on.isNotEmpty) TkFactLines([(words: 'Only', note: '', end: on.join(' · '))]),
        tkOnLine(Text('Format', style: tkText(size: 14, color: TkTheme.tokens(context).muted))),
        TkPanel(
            inset: 56,
            children: [
              format('pdf', 'PDF statement', 'To send or print: the totals and each transaction', 'b-note'),
              format('csv', 'CSV spreadsheet', 'For your accountant or a spreadsheet', 'b-table'),
            ],
        ),
      ],
    );
  }
}

// --- one transaction ---

class MoneyTransactionPage extends StatelessWidget {
  const MoneyTransactionPage({super.key, required this.auth, required this.id, this.row, this.now});
  final Auth auth;
  final String id;

  /// Its row in the list, shown while the rest is read.
  final Movement? row;
  final DateTime Function()? now;

  // The open look (docs/spec/mobile-app-look.md, "One transaction").
  @override
  Widget build(BuildContext context) => TkOpen(child: _Transaction(this));
}

class _Transaction extends StatefulWidget {
  const _Transaction(this.page);
  final MoneyTransactionPage page;

  @override
  State<_Transaction> createState() => _TransactionState();
}

String _capital(String s) => s.isEmpty ? s : '${s[0].toUpperCase()}${s.substring(1)}';

class _TransactionState extends State<_Transaction> {
  MoneyTransactionPage get _page => widget.page;
  GetMoneyEntryResponse? _a;
  String? _error;
  bool _reveal = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await _page.auth.api.getMoneyEntry(id: _page.id, reveal: _reveal ? 'true' : null);
      if (mounted) setState(() => (_a = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _explain(int? left, String what) async {
    final a = _a;
    final payer = (a?.payer ?? '').isNotEmpty || (a?.payerAccount ?? '').isNotEmpty;
    final line = await showExplainSheet(context, _page.auth, entry: _page.id, left: left, what: what, payer: payer);
    if (line == null || !mounted) return;
    showTkToast(context, line);
    await _load();
  }

  Future<void> _undo(MoneyExplanation x) async {
    if (!await undoExplanation(context, _page.auth, x.id, sale: x.sale)) return;
    await _load();
    // Undone what a payer's rule marked: an owner may stop the rule (§4).
    if (mounted) await offerStopRule(context, _page.auth, x);
  }

  /// A sale matched to the wrong money: both wait again, and the two are
  /// not put together by themselves a second time.
  Future<void> _undoSale(GetMoneyEntryResponseEntryCountsItem c) async {
    final yes = await askSure(
      context,
      title: 'Undo sale ${c.number}?',
      sum: ('This money', naira(c.amountKobo)),
      body: 'It no longer pays this sale. The money goes back to To match, and the sale waits for its money again. A sale recorded by saying what this money was for is undone, and its stock comes back.',
      ok: 'Undo the match',
      icon: 'undo',
      cancel: 'Keep it',
    );
    if (!yes || !mounted) return;
    try {
      final r = await _page.auth.transport.send('POST', '/v1/money/sales/${Uri.encodeComponent(c.id)}/undo', body: const {});
      final undone = r is Map && r['sale'] is Map && (r['sale'] as Map)['undone_at'] != null;
      if (mounted) showTkToast(context, undone ? 'Sale ${c.number} is undone, and its stock is back' : 'Sale ${c.number} waits for its money again');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    await _load();
  }

  /// Money a person added by mistake: a slip in the amount, a wrong file.
  Future<void> _takeOut(GetMoneyEntryResponseEntry d) async {
    final paid = _a?.purchase;
    final yes = await askSure(
      context,
      title: 'Take this money out?',
      sum: ('Added by mistake', naira(paid?.amountKobo ?? d.amountKobo ?? 0)),
      body: '${paid == null ? '' : 'This paid ${paid.supplier} for order ${paid.reference}: the whole payment is taken out, and the order owes it again. '}It counts in no figure any more. It stays in Transactions as reversed, so everyone can see what happened. This cannot be undone, but you can add the right one after.',
      ok: 'Take it out',
      icon: 'undo',
      cancel: 'Keep it',
    );
    if (!yes || !mounted) return;
    try {
      await _page.auth.transport.send('POST', '/v1/money/entries/${Uri.encodeComponent(_page.id)}/remove', body: const {});
      if (mounted) {
        setState(() => _again = d.kind == 'expense' || d.kind == 'cash' ? d : null);
        showTkToast(context, 'Taken out. It counts in no figure any more');
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    await _load();
  }

  /// A bank line said to be this money, or money of its own, wrongly.
  Future<void> _askAgain() async {
    final yes = await askSure(
      context,
      title: 'Ask again about the bank line?',
      body: 'The line of your statement waits again on Upload a statement, to be marked Same money or Different money. It is counted once you have marked it.',
      ok: 'Ask me again',
      icon: 'undo',
      cancel: 'Leave it',
    );
    if (!yes || !mounted) return;
    try {
      await _page.auth.transport.send('POST', '/v1/money/entries/${Uri.encodeComponent(_page.id)}/ask-again', body: const {});
      if (mounted) _push(context, MoneyStatementsPage(auth: _page.auth));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    await _load();
  }

  /// An expense's label, given or changed after it was written down.
  Future<void> _label(GetMoneyEntryResponseEntry d) async {
    final c = TreatChoices(_page.auth);
    await c.load();
    if (!mounted) return;
    final had = d.category ?? '';
    final l = await showTkOpenSheet<({String? id, String name})>(
      context,
      (_) => LabelPickSheet(
        choices: c,
        item: (d.description ?? '').isEmpty ? 'What it was for' : d.description!,
        now: c.labels?.where((x) => x.name.toLowerCase() == had.toLowerCase()).firstOrNull?.id,
        make: false,
        none: false,
      ),
    );
    if (l == null || l.name.isEmpty || l.name == had || !mounted) return;
    try {
      final r = await _page.auth.transport.send('PUT', '/v1/money/entries/${Uri.encodeComponent(_page.id)}/label', body: {'label': l.name});
      if (mounted) showTkToast(context, 'Now under ${r is Map && r['label'] is String ? r['label'] : l.name}');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    await _load();
  }

  /// What was taken out here, to write again, put right.
  GetMoneyEntryResponseEntry? _again;

  void _writeAgain(GetMoneyEntryResponseEntry d) {
    final day = d.when.toLocal();
    String two(int n) => n.toString().padLeft(2, '0');
    _push(
      context,
      MoneyEntriesPage(
        auth: _page.auth,
        now: _page.now,
        again: (
          kind: d.kind == 'expense' ? 'expense' : (d.direction == 'in' ? 'cash_in' : 'cash_out'),
          amountKobo: d.amountKobo ?? 0,
          day: '${day.year}-${two(day.month)}-${two(day.day)}',
          description: d.description ?? '',
          vendor: d.vendor ?? '',
          category: d.category ?? '',
          channel: d.channel == 'cash' ? '' : d.channel ?? '',
        ),
      ),
    );
  }

  void _openPayout(String id) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => MoneyTransactionPage(auth: _page.auth, id: id, now: _page.now)));

  Future<void> _copy(String ref) async {
    await Clipboard.setData(ClipboardData(text: ref));
    if (mounted) showTkToast(context, 'Reference copied');
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final now = (_page.now ?? DateTime.now)();
    final a = _a;
    final d = a?.entry;
    final row = _page.row;
    final direction = d?.direction ?? row?.direction ?? 'in';
    final title = d != null
        ? txTitle(description: d.description, vendor: d.vendor, paidTo: d.paidTo, kind: d.kind)
        : row != null
        ? txTitle(description: row.description, vendor: row.vendor, paidTo: row.paidTo, kind: row.kind)
        : 'Transaction';
    final amount = txAmount(amountKobo: d?.amountKobo ?? row?.amountKobo, direction: direction, currency: d?.currency ?? row?.currency);
    final moneyStatus = d?.status ?? row?.status;
    final status = moneyStatus == null ? null : txMoneyStatus(moneyStatus);
    final when = d?.when ?? row?.when;
    final who = (a?.payer ?? '').isNotEmpty ? a!.payer! : (d?.vendor ?? '');
    final out = direction == 'out';
    final ref = shownReference(d?.reference ?? row?.reference);
    final where = whereWords(d?.channel ?? row?.channel);
    final match = d == null ? null : txStatus(status: d.status, toMatch: d.toMatch, towards: d.towards, direction: d.direction, currency: d.currency, whatItWas: d.whatItWas);
    final manage = _page.auth.can('invoice.manage');
    final explained = a?.explanations ?? const [];
    final said = explained.any((x) => x.undoneAt == null);
    // A receipt, as a bank app's (docs/spec/mobile-app-look.md, "Money
    // pages"): the state's mark, which way and what, the amount large and
    // signed, the state, when; the details on one soft panel; Share receipt
    // the one filled button.
    void share() => shareWords(
      [
        '${out ? 'Money out' : 'Money in'}: $amount',
        title,
        if (status != null) status.word,
        if (when != null) txWhen(when),
        if (ref.isNotEmpty) 'Reference: $ref',
        if (where.isNotEmpty) where,
        if (_page.auth.isYou)
          'With Taskiem'
        else if (_page.auth.me?.tenantName != null)
          'From ${_page.auth.me!.tenantName}, with Taskiem',
      ].join('\n'),
    );
    final (mark, markInk, markBg) = switch (moneyStatus) {
      'failed' => ('b-x', look.redInk, look.red.withValues(alpha: 0.14)),
      'reversed' => ('b-x', t.muted, look.soft),
      'pending' => ('b-clock', look.orangeInk, look.orange.withValues(alpha: 0.16)),
      _ => ('b-check', look.accent, look.chipOn),
    };
    // Waiting to be matched: the page's one filled button is Match, and
    // sharing it is in words.
    final toMatch = d != null && d.toMatch && manage;
    final reveals = d != null && (a?.payer ?? '').isNotEmpty && a?.revealed != true && _page.auth.can('pii.reveal');
    void reveal() {
      setState(() => _reveal = true);
      _load();
    }

    // The receipt's lines: a word, and what it is at the end.
    Widget fact(String k, String v, {Widget? act, VoidCallback? onTap}) => GestureDetector(
      behavior: HitTestBehavior.opaque,
      excludeFromSemantics: true,
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 9),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(k, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
            const SizedBox(width: 16),
            Expanded(child: Text(v, textAlign: TextAlign.right, style: tkText(size: 15, weight: 600, lineHeight: 1.4, color: t.text))),
            if (act != null) ...[const SizedBox(width: 6), act],
          ],
        ),
      ),
    );
    final note = tkText(size: 15, lineHeight: 1.4, color: t.muted);
    return TkPageScreen(
      title: 'Transaction',
      backLabel: 'Back to Transactions',
      onRefresh: _load,
      foot: d == null
          ? null
          : toMatch
          ? Center(heightFactor: 1, child: TkTextButton(label: 'Share receipt', icon: 'b-share', onTap: share))
          : TkCta(label: 'Share receipt', icon: 'b-share', onTap: share),
      children: [
        Semantics(
          container: true,
          label: '${out ? 'Money out' : 'Money in'}: $amount${status == null ? '' : ', ${status.word}'}${when == null ? '' : ', ${txWhen(when)}'}',
          child: Padding(
            padding: const EdgeInsets.fromLTRB(4, 18, 4, 4),
            child: Column(
              children: [
                Container(
                  width: 68,
                  height: 68,
                  decoration: BoxDecoration(color: markBg, shape: BoxShape.circle),
                  alignment: Alignment.center,
                  child: TkIcon(mark, size: 31, stroke: 2.4, color: markInk),
                ),
                const SizedBox(height: 16),
                Text('${out ? 'Money out' : 'Money in'} · $title', textAlign: TextAlign.center, style: tkText(size: 16, lineHeight: 1.35, color: t.muted)),
                const SizedBox(height: 4),
                FittedBox(
                  fit: BoxFit.scaleDown,
                  child: Text(amount, maxLines: 1, style: tkOpenAmount(size: 40, weight: 700, color: !out && moneyStatus == 'settled' ? look.accent : t.text).copyWith(letterSpacing: -1, height: 1.2)),
                ),
                const SizedBox(height: 6),
                if (status != null || when != null)
                  Text.rich(
                    TextSpan(
                      children: [
                        if (status != null) TextSpan(text: status.word, style: TextStyle(fontWeight: FontWeight.w600, fontVariations: const [FontVariation('wght', 650)], color: markInk)),
                        if (when != null) TextSpan(text: '${status == null ? '' : ' · '}${txWhen(when)}'),
                      ],
                    ),
                    textAlign: TextAlign.center,
                    style: note,
                  ),
              ],
            ),
          ),
        ),
        if (_error != null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: _error!, color: look.red, subLines: 3),
        if (d == null && _error == null) const TkLoading(rows: 3, label: 'Loading the transaction…'),
        if (toMatch)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4),
            child: Column(
              children: [
                Semantics(header: true, child: Text('Not matched yet', textAlign: TextAlign.center, style: tkOpenType('Not matched yet', size: 22, color: look.orangeInk))),
                const SizedBox(height: 4),
                Text('Match it to the invoice or order it paid for.', textAlign: TextAlign.center, style: note),
                const SizedBox(height: 16),
                Semantics(
                  button: true,
                  label: 'Match it to an invoice or order',
                  excludeSemantics: true,
                  onTap: () => _push(context, InvoiceMatchPage(auth: _page.auth)),
                  child: TkCta(label: 'Match', onTap: () => _push(context, InvoiceMatchPage(auth: _page.auth))),
                ),
                // Or say what it was (docs/spec/money-in-not-for-an-invoice.md §8.2).
                TkTextButton(label: 'Not for an invoice…', semantics: 'Not for an invoice: say what it was', onTap: () => _explain(d.leftKobo ?? d.amountKobo, kindWords(d.kind))),
              ],
            ),
          ),
        if (d != null)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const TkOpenLine(dashed: true),
              const SizedBox(height: 13),
              if (ref.isNotEmpty) fact('Reference', ref, act: TkInWords(label: 'Copy', icon: 'b-copy', semantics: 'Copy reference', onTap: () => _copy(ref)), onTap: () => _copy(ref)),
              // Its kind where the head says its description instead.
              if (title != kindWords(d.kind)) fact('What', kindWords(d.kind)),
              if ((d.paidFor ?? '').isNotEmpty) fact('What for', d.paidFor!),
              if ((d.paidTo ?? '').isNotEmpty) fact('To', [d.paidTo!, if ((d.paidInto ?? '').isNotEmpty) d.paidInto!].join(' · ')),
              if (who.isNotEmpty && (d.paidTo ?? '').isEmpty)
                fact(
                  out ? 'To' : 'From',
                  [who, if ((a?.payerAccount ?? '').isNotEmpty) a!.payerAccount!].join(' · '),
                  act: reveals ? TkInWords(label: 'Show', size: 15, semantics: 'Show who paid. It is recorded in the audit log', onTap: reveal) : null,
                  onTap: reveals ? reveal : null,
                ),
              fact('Fee', (d.feeKobo ?? 0) > 0 ? naira(d.feeKobo!) : 'None'),
              fact(out ? 'Paid from' : 'Into', where.isEmpty ? '—' : where),
              if (match != null && !toMatch && d.status == 'settled' && !_page.auth.isYou) fact('Matched to', match.word == 'Matched' ? _capital(d.towards ?? 'Yes') : match.word),
              if ((d.description ?? '').isNotEmpty && d.description != title) fact('Description', d.description!),
              if ((d.category ?? '').isNotEmpty && d.category!.toLowerCase() != (d.paidFor ?? '').toLowerCase()) fact('Label', d.category!),
              if ((d.note ?? '').isNotEmpty) fact('Note', d.note!),
              if (d.direction == 'in' && (d.currency ?? '').isEmpty && (d.leftKobo ?? 0) > 0) fact('Not counted yet', naira(d.leftKobo!)),
              if ((d.currency ?? '').isNotEmpty) fact('Currency', '${d.currency}: not in your naira totals'),
              const SizedBox(height: 13),
              const TkOpenLine(dashed: true),
            ],
          ),
        if (d != null && _again != null) tkOnLine(TkSoftCta(label: 'Write it again, put right', icon: 'b-plus', onTap: () => _writeAgain(_again!))),
        if (d != null && a?.canLabel == true && manage && !_page.auth.isYou)
          Center(child: TkTextButton(label: (d.category ?? '').isEmpty ? 'Give it a label' : 'Change its label', onTap: () => _label(d))),
        if (d != null && a?.askAgain == true && manage && !_page.auth.isYou)
          Center(child: TkTextButton(label: 'Bank line matched wrongly? Ask me again', onTap: _askAgain)),
        if (d != null && a?.removable == true && manage && !_page.auth.isYou)
          Center(child: TkTextButton(label: 'Added by mistake? Take it out', onTap: () => _takeOut(d))),
        // What it was, said of money not for an invoice, with Undo; What it
        // paid for stands for matched money, both when it is split.
        if (d != null && !_page.auth.isYou && explained.isNotEmpty)
          WhatItWasSection(list: explained, manage: manage, me: _page.auth.me?.user?.id, onUndo: _undo, onPayout: _openPayout),
        // A person's own money is not matched to invoices (§7).
        if (d != null && !_page.auth.isYou && (d.counts.isNotEmpty || (!said && !toMatch)))
          TkSection(
            title: 'What it paid for',
            inset: 56,
            children: [
              if (d.counts.isEmpty)
                TkListRow(
                  title: d.direction == 'in' ? 'Not matched yet' : 'Nothing',
                  sub: d.direction == 'in' ? 'Not counted towards an invoice or order' : 'Money out is not matched',
                  icon: 'b-receipt',
                  square: t.muted,
                  chevron: false,
                ),
              for (final c in d.counts)
                TkListRow(
                  title: '${c.what == 'invoice' ? 'Invoice' : c.what == 'order' ? 'Order' : 'Sale'} ${c.number}',
                  icon: c.what == 'invoice' ? 'b-receipt' : 'b-bag',
                  square: c.what == 'invoice' ? look.blue : look.teal,
                  amountKobo: c.amountKobo,
                  chevron: c.what != 'sale',
                  foot: c.canUndo == true && manage
                      ? Align(
                          alignment: AlignmentDirectional.centerStart,
                          child: TkInWords(label: 'Undo', size: 15, semantics: 'Undo: this money did not pay sale ${c.number}', room: const EdgeInsets.symmetric(vertical: 8), onTap: () => _undoSale(c)),
                        )
                      : null,
                  onTap: switch (c.what) {
                    'invoice' => () => openInvoice(context, _page.auth, c.id),
                    'order' => () => openStorefrontOrder(context, _page.auth, c.number),
                    _ => null,
                  },
                ),
            ],
          ),
        // What happened, in order, down a line; the last filled. When and
        // how Taskiem heard of it first (the review, 22 December 2026).
        if (d != null)
          TkSection(
            title: 'What happened',
            children: [
              TkRail(
                steps: [
                  (title: 'Taskiem heard of it', line: '${listTime(d.recordedAt, now)} · ${sourceWords(d.source)}', amount: ''),
                  if (d.history.length > 1)
                    for (final h in d.history) (title: _statusWords[h.status] ?? h.status, line: listTime(h.at, now), amount: h.amountKobo == null ? '' : naira(h.amountKobo!)),
                ],
              ),
            ],
          ),
      ],
    );
  }
}


/// Money in and money out side by side on the page, a thin line between
/// them (docs/spec/mobile-app-look.md, "The open look"): each its word with
/// the way it went, its figure whole (both smaller when one is long, never
/// cut, never two sizes), money in green, a line under it when there is
/// one. One under the other at the largest text.
Widget txInOut(BuildContext context, {required String inFigure, required String outFigure, String? inLine, String? outLine}) {
  final t = TkTheme.tokens(context);
  final look = TkLook.of(context);
  final across = MediaQuery.textScalerOf(context).scale(10) > 15 ? 1 : 2;
  Widget side(String words, String icon, String figure, String? line, Color ink, Color iconInk, double size) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      Row(
        children: [
          TkIcon(icon, size: 18, stroke: 1.9, color: iconInk),
          const SizedBox(width: 7),
          Flexible(child: Text(words, style: tkText(size: 14, color: t.muted))),
        ],
      ),
      const SizedBox(height: 2),
      FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(figure, maxLines: 1, style: tkOpenAmount(size: size, weight: 700, color: ink))),
      if (line != null && line.isNotEmpty) Text(line, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
    ],
  );
  return LayoutBuilder(
    builder: (context, box) {
      // One side's room: half the page less the cross's own margins.
      final room = across == 1 ? box.maxWidth - 8 : (box.maxWidth - 8) / 2 - 21;
      final widest = [for (final f in [inFigure, outFigure]) tkWordsWide(context, f, tkOpenAmount(size: 26, weight: 700, color: t.text))].reduce(math.max);
      final size = widest <= room ? 26.0 : (26 * room / widest * 2).floor() / 2;
      return TkFigureCross(
        across: across,
        cells: [
          side('Money in', 'b-money-in', inFigure, inLine, look.accent, look.accent, size),
          side('Money out', 'b-money-out', outFigure, outLine, t.text, t.muted, size),
        ],
      );
    },
  );
}
