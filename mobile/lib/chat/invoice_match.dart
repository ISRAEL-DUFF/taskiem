// Matching money to invoices (web Invoices.tsx InvoiceMatch, WaitingCard,
// HandSplit, SplitForm, CustomerMatching, GiveAccount; ChatAlerts.tsx
// MatchSheet; lib/invoices.ts): money that came in without the reference
// Taskiem gave, and the invoices or orders it may be for; matched, turned
// down, split; an invoice's customer with their credit, account numbers
// and payers remembered; the alerts' Match it.

import 'dart:async';
import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../app/pages.dart';
import '../app/links.dart' show openInBrowser;
import '../kit/forms.dart' show CloseSoon, errorWords, nairaKobo, nairaText;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading, TkSearchBox;
import '../kit/modal.dart' show openOrSay, showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/page.dart';
import '../kit/polling.dart';
import '../kit/sheet.dart';
import '../theme/theme.dart';
import 'due_when.dart' show atClock;
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure, pickOneOf;
import 'invoices_page.dart' show invoiceAccent, openInvoice;
import 'money_sheets.dart' show dateLabel, invoiceStatus;
import 'money_in_card.dart' show MatchAnswer, matchBody, moneyMatchPath;
import 'settlements.dart' show CountedTwiceCard;
import 'money_in.dart' show Recognised, RecognisedRow, acceptRecognised, recognisedFrom, ExplainDraft, ExplainFields, Reasons, explainRefusal, loadReasons, offeredReasons, offeredSaleLine, showExplainSheet, showSentBackSheet, takeOfferedSale, undoExplanation;
import '../app/you_money.dart' show RequestKey;
import 'storefront_orders_page.dart' show openStorefrontOrder;
import 'transactions_page.dart' show txStamp;
import '../school/claims.dart' show ClaimCard;
import 'words.dart' show CardTone, naira;
import '../kit/mobile.dart';
import '../theme/look.dart';

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
int? _intOrNull(Object? v) => (v as num?)?.toInt();
String _str(Object? v) => v as String? ?? '';

const suggestionsPath = '/v1/money/suggestions';
const unmatchedPath = '/v1/money/unmatched';
const issuersPath = '/v1/customer-accounts/issuers';
String suggestionPath(String id, String action) => '/v1/money/suggestions/${Uri.encodeComponent(id)}/$action';
String entryMatchPath(String entry) => '/v1/money/entries/${Uri.encodeComponent(entry)}/match';

/// invoices.ts toKobo for a typed part: null when empty, -1 when not an
/// amount (no part is ever -1 kobo: a minus sign is not an amount).
int? _part(String s) => s.trim().isEmpty ? null : (nairaKobo(s) ?? -1);

/// invoices.ts scoreWords: 85 and up strong, 60 and up likely.
({String label, CardTone tone}) scoreWords(int score) => score >= 85
    ? (label: 'Strong', tone: CardTone.lime)
    : score >= 60
    ? (label: 'Likely', tone: CardTone.plain)
    : (label: 'Possible', tone: CardTone.plain);

/// invoices.ts kindWords.
String kindWords(String kind) => switch (kind) {
  'payment' => 'Payment',
  'account_credit' => 'Transfer into an account',
  'pos_sale' => 'POS sale',
  'pos_withdrawal' => 'Cash withdrawn at a terminal',
  'statement' => 'Line of a bank statement',
  'cash' => 'Cash',
  _ => kind.replaceAll('_', ' '),
};

/// invoices.ts RAIL_NAMES: rails whose names are not just their key.
const _railNames = {'moniepoint_pos': 'Moniepoint POS', 'opay': 'OPay', 'opay_pos': 'OPay POS', 'palmpay': 'PalmPay', 'iswallet': 'iswallet'};

/// invoices.ts channelWords: "paystack/main" is "Paystack (main)".
String channelWords(String channel) {
  if (channel == 'upload') return 'Uploaded statement';
  if (channel == 'cash') return 'Cash';
  if (channel == 'iswallet/taskiem') return 'Taskiem wallet';
  if (channel == 'taskiem/wallet_to_bank') return 'Taskiem wallet, into your bank account';
  final i = channel.indexOf('/');
  final rail = i < 0 ? channel : channel.substring(0, i);
  final name = i < 0 ? '' : channel.substring(i + 1);
  final said = (rail.isEmpty ? channel : rail).replaceAll('_', ' ');
  final r = _railNames[rail] ?? (said.isEmpty ? said : said[0].toUpperCase() + said.substring(1));
  return name.isNotEmpty ? '$r ($name)' : r;
}

/// The clock a payment's time is told against (a test sets it).
DateTime Function() matchClock = DateTime.now;

/// When a payment came, as the money list says it: "Today 09:00",
/// "10 Nov 10:30", the year only when it is not this one (txStamp).
String payStamp(String iso) {
  final t = DateTime.tryParse(iso);
  return t == null ? '' : txStamp(t, matchClock());
}

/// invoices.ts amountWords.
String amountWords(int? kobo) => kobo == null ? 'Amount not known' : naira(kobo);

/// A payment waiting, with what it may be for, strongest first.
typedef Waiting = ({
  String entry,
  int? amount,
  int? left,
  String held,
  String channel,
  String reference,
  String received,
  String kind,
  List<Map<String, dynamic>> candidates,
  bool couldBeOwed,
  String owedWhy,
  Map<String, dynamic>? offeredSale,
  Recognised? recognised,
});

Waiting _waiting(Map<String, dynamic> s, List<Map<String, dynamic>> candidates) => (
  entry: _str(s['entry_id']),
  amount: _intOrNull(s['amount_kobo']),
  left: _intOrNull(s['left_kobo']),
  held: _str(s['held_reason']),
  channel: _str(s['channel']),
  reference: _str(s['reference']),
  received: _str(s['received_at']),
  kind: _str(s['kind']),
  candidates: candidates,
  couldBeOwed: s['could_be_owed'] == true,
  owedWhy: _str(s['owed_why']),
  offeredSale: (s['offered_sale'] as Map?)?.cast<String, dynamic>(),
  recognised: recognisedFrom(s['recognised']),
);

/// invoices.ts groupSuggestions: one card per payment, newest first.
List<Waiting> groupSuggestions(List<Map<String, dynamic>> list) {
  final order = <String>[];
  final by = <String, List<Map<String, dynamic>>>{};
  final first = <String, Map<String, dynamic>>{};
  for (final s in list) {
    final id = _str(s['entry_id']);
    if (!by.containsKey(id)) {
      order.add(id);
      first[id] = s;
    }
    (by[id] ??= []).add(s);
  }
  return [for (final id in order) _waiting(first[id]!, by[id]!..sort((a, b) => _int(b['score']) - _int(a['score'])))];
}

/// invoices.ts unmatchedPayments.
List<Waiting> unmatchedPayments(List<Map<String, dynamic>> list) => [for (final u in list) _waiting(u, const [])];

/// invoices.ts leftWords.
String leftWords(int? amount, int? left) {
  if (left == null || amount == null || left >= amount) return '';
  return '${naira(left)} of it is left to match; the rest counts towards other invoices or orders.';
}

bool isOrder(Map<String, dynamic> c) => c['target_kind'] == 'order';

/// invoices.ts targetLabel.
String targetLabel(Map<String, dynamic> c) => isOrder(c) ? 'Order ${c['number']}' : _str(c['number']);

/// invoices.ts OPEN_STATUSES: owed, sent or written in the debt book.
const openStatuses = ['recorded', 'sent', 'part_paid', 'overdue'];

/// invoices.ts openInvoices: owed and not yet fully paid.
List<Map<String, dynamic>> openInvoicesOf(List<Map<String, dynamic>> list) =>
    list.where((x) => openStatuses.contains(x['status'])).toList();

/// invoices.ts matchedLine: [left] what was left of the payment and [due]
/// what the invoice or order still asked, before it: a payment bigger than
/// that counts only that, and the rest still waits.
String matchedLine(int? amount, String number, [String kind = 'invoice', int? left, int due = 0]) {
  final was = left ?? amount;
  final rest = was != null && due > 0 && was > due ? was - due : 0;
  final to = kind == 'order' ? 'order $number' : number;
  final waits = rest > 0 ? ' ${naira(rest)} of the payment is left, and still waits to be matched.' : '';
  return '${amountWords(rest > 0 ? due : was)} matched to $to.$waits If that is wrong, undo it on the ${kind == 'order' ? 'order' : 'invoice'}.';
}

/// invoices.ts RECEIPT_NOTE: said before a match.
const receiptNote = 'Matching money to an invoice may send its customer a receipt.';

/// invoices.ts rejectedLine.
String rejectedLine(String number, [String kind = 'invoice']) => '${kind == 'order' ? 'Order $number' : number} will not be suggested for this payment again.';

/// schoolPayments.ts heldMatchLine: a match waiting for a second person.
String? heldMatchLine(Object? v) {
  if (v is! Map || v['code'] != 'needs_approval' || v['request'] is! Map) return null;
  return 'Not matched yet: this money was entered by hand and ${naira(_int((v['request'] as Map)['amount_kobo']))} is at or above the school’s cash threshold, so the match waits for a second person to approve it under Schools, Approvals.';
}

/// One choice of the picker: an invoice (its id) or an order ("order:ref").
typedef MatchChoice = ({String value, String kind, String number, String label, int due});

/// invoices.ts matchChoices: those already suggested left out.
List<MatchChoice> matchChoices(List<Map<String, dynamic>> invoices, List<Map<String, dynamic>> orders, List<Map<String, dynamic>> candidates) => [
  for (final x in invoices)
    if (!candidates.any((c) => !isOrder(c) && c['invoice_id'] == x['id']))
      (
        value: _str(x['id']),
        kind: 'invoice',
        number: _str(x['number']),
        label: '${x['number']} · ${naira(_int(x['due_kobo']))} due · ${_str((x['customer'] as Map?)?['name'])}',
        due: _int(x['due_kobo']),
      ),
  for (final o in orders)
    if (!candidates.any((c) => isOrder(c) && c['number'] == o['number']))
      (
        value: 'order:${o['number']}',
        kind: 'order',
        number: _str(o['number']),
        label: 'Order ${o['number']} · ${naira(_int(o['due_kobo']))} to pay${_str(o['customer']).isNotEmpty ? ' · ${o['customer']}' : ''}',
        due: _int(o['due_kobo']),
      ),
];

/// invoices.ts matchRequest.
Map<String, Object> matchRequest(String value) => value.startsWith('order:') ? {'order': value.substring(6)} : {'invoice': value};

/// invoices.ts pickerWords: about invoices only while no order waits.
({String summary, String label, String hint, String empty, String submit, String none, String missing}) pickerWords(bool orders) => orders
    ? (
        summary: 'Match to another invoice or order…',
        label: 'Invoice or order',
        hint: 'Invoices sent and not yet fully paid, and storefront orders waiting for their payment.',
        empty: 'Choose an invoice or order',
        submit: 'Match to this one',
        none: 'No other invoice or order is waiting for payment.',
        missing: 'Choose the invoice or order this payment is for.',
      )
    : (
        summary: 'Match to another invoice…',
        label: 'Invoice',
        hint: 'Invoices sent and not yet fully paid.',
        empty: 'Choose an invoice',
        submit: 'Match to this invoice',
        none: 'No other invoice is waiting for payment.',
        missing: 'Choose the invoice this payment is for.',
      );

/// A row of a split: its label, what was typed and what it sends.
class SplitPart {
  SplitPart({required this.key, required this.label, this.what = 'invoice', String amount = '', this.picked = true})
    : amount = TextEditingController(text: amount);
  final String key;
  final String label;
  final String what;
  final TextEditingController amount;
  bool picked;
}

/// invoices.ts handProblem: at least one picked, each its part, the parts
/// no more than is left.
String? handProblem(List<({String name, String amount, bool picked})> rows, int left) {
  final picked = rows.where((r) => r.picked).toList();
  if (picked.isEmpty) return 'Tick the invoices or orders this payment is for.';
  var total = 0;
  for (final r in picked) {
    final k = _part(r.amount);
    if (k == null || k <= 0) return 'Give ${r.name} its part as naira, like 20,000.';
    total += k;
  }
  if (total > left) return 'The parts add up to ${naira(total)}, more than the ${naira(left)} left of this payment.';
  return null;
}

/// invoices.ts handRest.
int handRest(List<({String amount, bool picked})> rows, int left) {
  var total = 0;
  for (final r in rows.where((r) => r.picked)) {
    final k = _part(r.amount);
    if (k == -1) return left;
    total += k ?? 0;
  }
  return (left - total).clamp(0, left < 0 ? 0 : left);
}

/// invoices.ts handRestWords.
String handRestWords(int rest) => rest > 0 ? '${naira(rest)} left to match afterwards.' : 'All of the payment counts towards these.';

/// invoices.ts splitTotal: null when one is not an amount.
int? splitTotal(List<String> amounts) {
  var sum = 0;
  for (final a in amounts) {
    final k = _part(a);
    if (k == -1) return null;
    sum += k ?? 0;
  }
  return sum;
}

/// invoices.ts splitProblem.
String? splitProblem(List<String> amounts, int left) {
  final total = splitTotal(amounts);
  if (total == null) return 'Type each amount as naira, like 20,000.';
  if (total <= 0) return 'Give at least one invoice an amount.';
  if (total > left) return 'The parts add up to ${naira(total)}, more than the ${naira(left)} received.';
  return null;
}

/// invoices.ts splitHint.
String splitHint(Map<String, dynamic> split, String number) {
  final whose = _maps(split['parts']).any((x) => x['sibling'] == true) ? 'the family’s' : 'the same customer’s';
  if (split['over'] == true) {
    return 'The payment is more than is due on $number. Offered across $whose open invoices, $number first then oldest first; change the amounts if you know better.';
  }
  return '$number is offered all of it. If this payment is for several of $whose open invoices, give each its part. An invoice can take more of this payment later: a further part adds to the first.';
}

/// invoices.ts splitRowLabel.
String splitRowLabel(Map<String, dynamic> p) => '${p['number']} (${naira(_int(p['due_kobo']))} due${p['sibling'] == true ? ', a sibling’s' : ''})';

/// invoices.ts splitLine: what a split did.
String splitLine(Object? v) {
  final s = (v as Map?)?.cast<String, dynamic>() ?? const {};
  final parts = [
    for (final x in _maps(s['parts']))
      '${_str(x['target']).replaceFirst(RegExp('^invoice:'), '').replaceFirst(RegExp('^order:'), 'order ')} ${naira(_int(x['amount_kobo']))}',
  ];
  var line = 'Matched in parts: ${parts.join(', ')}.';
  if (_int(s['credit_kobo']) > 0) line += ' ${naira(_int(s['credit_kobo']))} is the customer’s credit, counted towards their next invoice.';
  if (s['rest'] is Map) {
    final rest = (s['rest'] as Map).cast<String, dynamic>();
    line += ' ${naira(_int(rest['amount_kobo']))} marked as ${_str(rest['what_it_was']).replaceAll("'", '’')}.';
  }
  if (_int(s['left_kobo']) > 0) line += ' ${naira(_int(s['left_kobo']))} is left to match.';
  return line;
}

/// invoices.ts creditWords.
String creditWords(int kobo) =>
    kobo > 0 ? '${naira(kobo)}: paid and not yet counted towards an invoice. It counts towards the next invoice sent to this customer.' : 'None';

/// invoices.ts accountWords.
String accountWords(Map<String, dynamic> a) =>
    '${a['account_number']}${_str(a['bank_name']).isNotEmpty ? ' · ${a['bank_name']}' : ''} (${a['channel']}), reference ${a['reference']}';

/// invoices.ts payerWords.
String payerWords(Map<String, dynamic> p) {
  final times = _int(p['times']);
  return '${p['payer']} (${p['kind'] == 'account' ? 'paying account' : 'name'}), paid ${times == 1 ? 'once' : '$times times'}';
}

/// invoices.ts issuerWords.
String issuerWords(Map<String, dynamic> i) {
  final needs = [
    if (i['needs_email'] == true) 'the customer’s email',
    if (i['needs_bvn'] == true) 'their BVN or NIN (typed in, never kept)',
    if (i['needs_account'] == true) 'the wallet the number pays into',
  ];
  final name = i['names_itself'] == true ? '${i['rail']} names the account itself' : 'named for your business and the customer';
  return '${i['rail']} (${i['connection']}): $name${needs.isNotEmpty ? '; needs ${needs.join(', ')}' : ''}.';
}

/// invoices.ts accountProblem.
String? accountProblem({required bool byHand, required Map<String, dynamic>? issuer, required Map<String, String> f}) {
  String v(String k) => (f[k] ?? '').trim();
  if (byHand) {
    if (!RegExp(r'^[a-z0-9_]{1,60}/[A-Za-z0-9_.-]{1,100}$').hasMatch(v('connection'))) return 'Name the connection the account is on, like paystack/main.';
    if (!RegExp(r'^[0-9A-Za-z-]{4,40}$').hasMatch(v('account_number'))) return 'The account number has 4 to 40 letters and digits.';
    if (v('reference').isEmpty) return 'The account’s reference is required: the payments provider’s reference for it, which its payments carry.';
    return null;
  }
  if (issuer == null) return 'Choose the connection to issue the account on.';
  if (issuer['needs_account'] == true && v('account').isEmpty) return '${issuer['rail']} needs the wallet the number pays into.';
  if (issuer['needs_bvn'] == true && !RegExp(r'^\d{11}$').hasMatch(v('bvn')) && !RegExp(r'^\d{11}$').hasMatch(v('nin'))) {
    return '${issuer['rail']} needs the customer’s BVN or NIN (11 digits).';
  }
  return null;
}

/// invoices.ts accountRequest.
Map<String, Object> accountRequest({required bool byHand, required String connection, required Map<String, String> f}) {
  String v(String k) => (f[k] ?? '').trim();
  if (byHand) {
    return {
      'connection': v('connection'),
      'account_number': v('account_number'),
      'reference': v('reference'),
      if (v('bank_name').isNotEmpty) 'bank_name': v('bank_name'),
    };
  }
  return {
    'connection': connection,
    'issue': true,
    if (v('account').isNotEmpty) 'account': v('account'),
    if (v('bvn').isNotEmpty) 'bvn': v('bvn'),
    if (v('nin').isNotEmpty) 'nin': v('nin'),
  };
}

void _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Opens To match.
void openInvoiceMatch(BuildContext context, Auth auth) => _push(context, InvoiceMatchPage(auth: auth));

/// A form's own quiet words.
TextStyle _hint(TkTokens t) => tkText(size: 14.5, lineHeight: 1.42, color: t.muted);

/// A part that opens and shuts (`details`).
class _Fold extends StatefulWidget {
  const _Fold({required this.title, required this.children, this.bare = false});
  final String title;
  final List<Widget> children;

  /// In its own sheet: open, with no toggle.
  final bool bare;

  @override
  State<_Fold> createState() => _FoldState();
}

class _FoldState extends State<_Fold> {
  bool _open = false;

  @override
  Widget build(BuildContext context) => widget.bare
      ? Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: widget.children)
      : Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      Align(
        alignment: Alignment.centerLeft,
        child: Semantics(
          expanded: _open,
          child: TkInWords(label: widget.title, size: 15, room: const EdgeInsets.symmetric(vertical: 14), onTap: () => setState(() => _open = !_open)),
        ),
      ),
      if (_open) ...widget.children,
    ],
  );
}

// --- To match ---

/// An answer that may have no words of its own.
Future<Object> _answer(Future<Object?> f) async => await f ?? const <String, dynamic>{};

/// Invoices > To match: money that may be for an invoice or a storefront
/// order, one card per payment; then the money nothing was suggested for.
class InvoiceMatchPage extends StatelessWidget {
  const InvoiceMatchPage({super.key, required this.auth});
  final Auth auth;

  // The open look (docs/spec/mobile-app-look.md): the page is under it,
  // whatever opens it.
  @override
  Widget build(BuildContext context) => TkOpen(child: _InvoiceMatchPageOpen(this));
}

class _InvoiceMatchPageOpen extends StatefulWidget {
  const _InvoiceMatchPageOpen(this.page);
  final InvoiceMatchPage page;

  @override
  State<_InvoiceMatchPageOpen> createState() => _InvoiceMatchPageState();
}

class _InvoiceMatchPageState extends State<_InvoiceMatchPageOpen> with Polling {
  InvoiceMatchPage get _page => widget.page;
  List<Waiting>? _waiting;
  List<Waiting> _unmatched = const [];
  List<Map<String, dynamic>> _toSendBack = const [];
  Map<String, dynamic>? _twice;
  List<Map<String, dynamic>> _orders = const [];
  List<Map<String, dynamic>> _claims = const [];
  List<Map<String, dynamic>> _invoices = const [];
  String? _error;
  String? _leftError;
  String _said = '';

  /// Payments whose recognised suggestion was answered No: hidden for this
  /// view (nothing is sent; the money stays in To match).
  final _notRecognised = <String>{};

  bool get _manage => _page.auth.can('invoice.manage');

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 30), _load);
  }

  Future<void> _load() async {
    final t = _page.auth.transport;
    await Future.wait([
      () async {
        try {
          final r = (await t.send('GET', suggestionsPath) as Map).cast<String, dynamic>();
          if (mounted) setState(() => (_waiting = groupSuggestions(_maps(r['suggestions'])), _error = null));
        } on Object catch (e) {
          if (mounted) setState(() => _error = errorWords(e));
        }
      }(),
      () async {
        try {
          final r = (await t.send('GET', unmatchedPath) as Map).cast<String, dynamic>();
          if (mounted) {
            setState(() {
              _unmatched = unmatchedPayments(_maps(r['payments']));
              _toSendBack = _maps(r['to_send_back']);
              _twice = (r['counted_twice'] as Map?)?.cast<String, dynamic>();
              _orders = _maps(r['orders']);
              _claims = _maps(r['claims']);
              _leftError = null;
            });
          }
        } on Object catch (e) {
          if (mounted) setState(() => _leftError = errorWords(e));
        }
      }(),
      if (_manage)
        () async {
          try {
            // Every open one, the old ones too: they are who owes longest.
            final got = await Future.wait([
              for (final st in openStatuses) readPages(t, '/v1/invoices', 'invoices', query: {'status': st, 'limit': '200'}, want: 2000),
            ]);
            final all = {for (final r in got) for (final x in r.rows) _str(x['id']): x}.values.toList()
              ..sort((a, b) => _str(b['created_at']).compareTo(_str(a['created_at'])));
            if (mounted) setState(() => _invoices = all);
          } on Object {
            // No invoices to match by hand; the suggestions still show.
          }
        }(),
    ]);
  }

  void _done(String line) {
    if (!mounted) return;
    setState(() => _said = line);
    _load();
  }

  @override
  Widget build(BuildContext context) {
    final waiting = _waiting;
    final open = openInvoicesOf(_invoices);
    final owed = [for (final p in _unmatched) if (p.couldBeOwed) p];
    final unexplained = [for (final p in _unmatched) if (!p.couldBeOwed) p];
    Widget card(Waiting p) => _WaitingCard(
      key: ValueKey(p.entry),
      auth: _page.auth,
      payment: p,
      manage: _manage,
      open: open,
      orders: _orders,
      onDone: _done,
      recognised: _notRecognised.contains(p.entry) ? null : p.recognised,
      onNotRecognised: () => setState(() => _notRecognised.add(p.entry)),
    );
    return TkPageScreen(
      title: 'To match',
      titleSize: 30,
      description:
          'Money that came in without the reference Taskiem gave, and the invoices or storefront orders it may be for. Match it, or say it is not that one.\n\nCould be owed: it may be for an invoice or order. Match it, or say what it was.\n\nNot explained yet: it fits no invoice or order. Say what it was, or match it if you know.',
      backLabel: 'Back to Invoices',
      onRefresh: _load,
      children: [
        if (_said.isNotEmpty) TkSaid([_said]),
        if (_twice != null) CountedTwiceCard(auth: _page.auth, twice: _twice!, manage: _manage, onDone: _done),
        if (_error != null) TkErrorBox(_error!),
        if (waiting == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading payments to match…'),
        if (waiting != null && waiting.isEmpty && _unmatched.isEmpty && _toSendBack.isEmpty && _claims.isEmpty && _twice == null)
          const TkEmpty(
            icon: 'invoices',
            title: 'Nothing to match',
            line: 'Payments into the accounts Taskiem gave are matched to their invoice as they come in.',
          ),
        if (waiting != null)
          if (waiting.isNotEmpty) TkSection(inset: 48, children: [for (final p in waiting) card(p)]),
        if (_leftError != null) TkErrorBox(_leftError!),
        // Money nothing was suggested for (docs/spec/money-in-not-for-an-
        // invoice.md §8.1): what could be owed, with why, then what is just
        // not explained yet.
        if (owed.isNotEmpty) TkSection(title: 'Could be owed', count: owed.length, inset: 48, children: [for (final p in owed) card(p)]),
        if (unexplained.isNotEmpty) TkSection(title: 'Not explained yet', count: unexplained.length, inset: 48, children: [for (final p in unexplained) card(p)]),
        if (_toSendBack.isNotEmpty)
          TkSection(
            title: 'To send back',
            count: _toSendBack.length,
            inset: 48,
            children: [for (final x in _toSendBack) _SendBackCard(key: ValueKey('send back ${x['id']}'), auth: _page.auth, x: x, manage: _manage, onDone: _done)],
          ),
        // A school's families' I have paid claims (§6.9): what parents say
        // they paid, the money someone explained that could be it, with
        // Undo (the money back above, to match to the fees) and Dismiss.
        if (_claims.isNotEmpty) ...[
          TkSection(title: 'Families say they paid', count: _claims.length, children: const []),
          const TkQuiet('Find the money above and match it to the student’s fees, or dismiss a claim the school cannot find.'),
          for (final c in _claims) ClaimCard(key: ValueKey('claim card ${c['id']}'), auth: _page.auth, claim: c, onDone: _done),
        ],
        if (_manage && ((waiting?.isNotEmpty ?? false) || owed.isNotEmpty || unexplained.isNotEmpty)) const TkQuiet(receiptNote),
        if (!_manage && waiting != null && waiting.isNotEmpty) const TkQuiet('You can see these. Someone who manages invoices can match them.'),
      ],
    );
  }
}

class _WaitingCard extends StatefulWidget {
  const _WaitingCard({
    super.key,
    required this.auth,
    required this.payment,
    required this.manage,
    required this.open,
    required this.orders,
    required this.onDone,
    this.recognised,
    this.onNotRecognised,
  });
  final Auth auth;
  final Waiting payment;

  /// What Taskiem recognises it as, unless answered No (§4.4).
  final Recognised? recognised;
  final VoidCallback? onNotRecognised;
  final bool manage;
  final List<Map<String, dynamic>> open;
  final List<Map<String, dynamic>> orders;
  final void Function(String line) onDone;

  @override
  State<_WaitingCard> createState() => _WaitingCardState();
}

class _WaitingCardState extends State<_WaitingCard> {
  bool _busy = false;
  String? _error;
  final _saleKey = RequestKey(prefix: 'sale');

  Waiting get _p => widget.payment;

  Future<void> _run(Future<String> Function() f) async {
    setState(() => (_busy = true, _error = null));
    try {
      final line = await f();
      if (mounted) setState(() => _busy = false);
      widget.onDone(line);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = explainRefusal(e), _busy = false));
    }
  }

  /// The sale waiting for this money, taken (§4.4).
  void _takeSale(Map<String, dynamic> sale) => _run(() => takeOfferedSale(widget.auth, _p.entry, sale, _saleKey));

  void _decide(Map<String, dynamic> c, String action) => _run(() async {
    final r = await widget.auth.transport.send('POST', suggestionPath(_str(c['id']), action), body: const {});
    final held = heldMatchLine(r);
    if (held != null) return held;
    final kind = isOrder(c) ? 'order' : 'invoice';
    return action == 'confirm' ? matchedLine(_p.amount, _str(c['number']), kind, _p.left, _int(c['due_kobo'])) : rejectedLine(_str(c['number']), kind);
  });

  /// Yes: explained as Taskiem recognised it.
  void _yes(Recognised r) => _run(() => acceptRecognised(widget.auth, _p.entry, r));

  Future<void> _explain() async {
    // Cash and a terminal's sale name no payer: no Always for them.
    final payer = _p.kind != 'cash' && _p.kind != 'pos_sale';
    final line = await showExplainSheet(context, widget.auth, entry: _p.entry, left: _p.left ?? _p.amount, what: kindWords(_p.kind), payer: payer);
    if (line != null) widget.onDone(line);
  }

  void _openTarget(Map<String, dynamic> c) =>
      isOrder(c) ? openStorefrontOrder(context, widget.auth, _str(c['number'])) : openInvoice(context, widget.auth, _str(c['number']));

  /// A form of the card's in its own sheet; done there, the sheet closes.
  void _sheet(String title, Widget Function(void Function(String) done) body) => showTkOpenSheet<void>(
    context,
    (sheet) => TkSheet(
      title: title,
      crumb: amountWords(_p.amount),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(20, 0, 20, 24),
        children: [
          body((line) {
            // Put away while it was matched: only the sheet ever goes, not
            // the page under it, and the line is still said.
            final route = sheet.mounted ? ModalRoute.of(sheet) : null;
            if (route?.isCurrent ?? false) {
              Navigator.of(sheet).pop();
            } else if (route?.isActive ?? false) {
              Navigator.of(sheet).removeRoute(route!);
            }
            widget.onDone(line);
          }),
        ],
      ),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final words = pickerWords(widget.orders.isNotEmpty);
    final left = leftWords(_p.amount, _p.left);
    final split = _p.candidates.where((c) => c['split'] is Map && _maps((c['split'] as Map)['parts']).isNotEmpty).firstOrNull;
    // The open look: the payment a row, its amount whole at the end; what it
    // may be for beside a green line, with why under it, Match filled and
    // Not this one in words; matching it elsewhere, splitting it and saying
    // what it was in words, each opening its sheet.
    final reasonsOf = [for (final c in _p.candidates) ((c['reasons'] as List?) ?? const []).whereType<String>().toList()];
    final sale = _p.offeredSale;
    final recognised = widget.recognised;
    // One filled button to a payment: the first thing it may be.
    var filled = recognised != null;
    Widget yes(String label, String semantics, VoidCallback onTap) {
      final first = !filled;
      filled = true;
      return first
          ? TkSmallButton(label: label, primary: true, roomy: true, semantics: semantics, onPressed: _busy ? null : onTap)
          : TkInWords(label: label, size: 15, flush: true, semantics: semantics, onTap: _busy ? null : onTap);
    }

    final under = <Widget>[
      // What Taskiem recognises it as (§4.4): suggested, never marked.
      if (recognised != null) RecognisedRow(recognised: recognised, manage: widget.manage, busy: _busy, onYes: () => _yes(recognised), onNo: () => widget.onNotRecognised?.call()),
      if (_p.held.isNotEmpty) Text('Held for you: ${_p.held}. Nothing was counted towards an invoice.', style: _hint(t)),
      if (left.isNotEmpty) Text(left, style: _hint(t)),
      if (_p.couldBeOwed && _p.owedWhy.isNotEmpty) Text(_p.owedWhy, style: _hint(t)),
      if (sale != null)
        TkMaybe(
          key: ValueKey('offered sale ${sale['id']}'),
          lead: 'May be for',
          what: 'sale ${_str(sale['reference'])}',
          line: [offeredSaleLine(sale), naira(_int(sale['amount_kobo']))].join(' · '),
          semantics: 'Could be sale ${_str(sale['reference'])}: ${offeredSaleLine(sale)}, ${naira(_int(sale['amount_kobo']))}',
          actions: [if (widget.manage) yes('This is it', 'This is it: this money paid sale ${_str(sale['reference'])}', () => _takeSale(sale))],
        ),
      for (final (i, c) in _p.candidates.indexed)
        TkMaybe(
          lead: 'May be for',
          what: targetLabel(c),
          line: [
            if (isOrder(c)) '${naira(_int(c['due_kobo']))} to pay${_str(c['customer']).isNotEmpty ? ' · ${c['customer']}' : ''}',
            for (final r in reasonsOf[i]) r.isEmpty ? r : r[0].toLowerCase() + r.substring(1),
            scoreWords(_int(c['score'])).label.toLowerCase(),
          ].where((w) => w.isNotEmpty).join(' · '),
          semantics: [
            targetLabel(c),
            'Score ${c['score']} of 100',
            if (reasonsOf[i].isNotEmpty) 'Why ${targetLabel(c)}: ${reasonsOf[i].join(', ')}',
          ].join('. '),
          onTap: () => _openTarget(c),
          actions: [
            if (widget.manage) ...[
              yes('Match', 'Match to ${targetLabel(c)}', () => _decide(c, 'confirm')),
              TkInWords(label: 'Not this one', size: 15, semantics: 'Not this one: ${targetLabel(c)}', onTap: _busy ? null : () => _decide(c, 'reject')),
            ],
          ],
        ),
      if (_error != null) TkErrorBox(_error!),
      if (widget.manage)
        Wrap(
          spacing: 22,
          children: [
            if (split != null)
              TkInWords(
                label: 'Split it',
                size: 15,
                room: const EdgeInsets.symmetric(vertical: 12),
                flush: true,
                semantics: 'Split across the customer’s invoices',
                onTap: () => _sheet(
                  'Split across the customer’s invoices',
                  (done) => _SplitForm(auth: widget.auth, suggestion: split, left: _intOrNull(split['left_kobo']) ?? _p.amount ?? 0, onDone: done, bare: true),
                ),
              ),
            TkInWords(
              label: widget.orders.isNotEmpty ? 'Another invoice or order' : 'Another invoice',
              size: 15,
              room: const EdgeInsets.symmetric(vertical: 12),
              flush: true,
              semantics: words.summary.replaceAll('…', ''),
              onTap: () => _sheet(words.summary.replaceAll('…', ''), (done) => _OtherMatch(auth: widget.auth, payment: _p, open: widget.open, orders: widget.orders, onDone: done)),
            ),
            // Not for an invoice… (§8.1): what the money was, in its sheet.
            TkInWords(label: 'Not for an invoice', size: 15, room: const EdgeInsets.symmetric(vertical: 12), flush: true, semantics: 'Not for an invoice: ${amountWords(_p.left ?? _p.amount)}', onTap: _busy ? null : _explain),
          ],
        ),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkListRow(
          title: kindWords(_p.kind),
          titleLines: 2,
          icon: 'b-money-in',
          // Where and its reference under the title, when under the amount.
          sub: [
            // Not said twice: cash is its own channel.
            if (channelWords(_p.channel) != kindWords(_p.kind)) channelWords(_p.channel),
            _p.reference.isEmpty ? 'no reference' : _p.reference,
          ].join(' · '),
          subLines: 3,
          chevron: false,
          amountSub: payStamp(_p.received),
          amountKobo: _p.amount,
          amount: _p.amount == null ? amountWords(null) : null,
        ),
        // In line with the row's words.
        if (under.isNotEmpty)
          Padding(
            padding: const EdgeInsets.fromLTRB(48, 0, 4, 20),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [for (final (i, w) in under.indexed) ...[if (i > 0) const SizedBox(height: 16), w]],
            ),
          ),
      ],
    );
  }
}

/// Money that was not ours (§3.2): what it was and when it came, with
/// Sent back and Undo for those who may match money.
class _SendBackCard extends StatefulWidget {
  const _SendBackCard({super.key, required this.auth, required this.x, required this.manage, required this.onDone});
  final Auth auth;
  final Map<String, dynamic> x;
  final bool manage;
  final void Function(String line) onDone;

  @override
  State<_SendBackCard> createState() => _SendBackCardState();
}

class _SendBackCardState extends State<_SendBackCard> {
  bool _busy = false;

  Future<void> _sentBack() async {
    final line = await showSentBackSheet(context, widget.auth, widget.x);
    if (line != null) widget.onDone(line);
  }

  Future<void> _undo() async {
    setState(() => _busy = true);
    final done = await undoExplanation(context, widget.auth, _str(widget.x['id']));
    if (!mounted) return;
    setState(() => _busy = false);
    if (done) widget.onDone('${naira(_int(widget.x['amount_kobo']))} is back in To match.');
  }

  @override
  Widget build(BuildContext context) {
    final x = widget.x;
    final amount = naira(_int(x['amount_kobo']));
    final note = _str(x['note']);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkListRow(
          title: note.isEmpty ? 'Not ours' : 'Not ours: $note',
          titleLines: 3,
          icon: 'b-refund',
          chevron: false,
          sub: [channelWords(_str(x['channel'])), _str(x['reference']).isEmpty ? 'no reference' : _str(x['reference'])].join(' · '),
          subLines: 3,
          amountSub: payStamp(_str(x['received_at'])),
          amountKobo: _int(x['amount_kobo']),
        ),
        if (widget.manage)
          Padding(
            padding: const EdgeInsets.fromLTRB(48, 0, 4, 6),
            child: Wrap(
              spacing: 22,
              children: [
                TkInWords(label: 'Sent back', size: 15, room: const EdgeInsets.symmetric(vertical: 12), flush: true, semantics: 'Sent back: $amount', onTap: _busy ? null : _sentBack),
                TkInWords(label: 'Undo', size: 15, room: const EdgeInsets.symmetric(vertical: 12), flush: true, semantics: 'Undo: not ours, $amount', onTap: _busy ? null : _undo),
              ],
            ),
          ),
      ],
    );
  }
}

/// Match to another invoice or order: one picked; or split by hand.
class _OtherMatch extends StatefulWidget {
  const _OtherMatch({required this.auth, required this.payment, required this.open, required this.orders, required this.onDone});
  final Auth auth;
  final Waiting payment;
  final List<Map<String, dynamic>> open;
  final List<Map<String, dynamic>> orders;
  final void Function(String line) onDone;

  @override
  State<_OtherMatch> createState() => _OtherMatchState();
}

class _OtherMatchState extends State<_OtherMatch> with TkSending {
  String _other = '';
  bool _tried = false;
  bool _busy = false;
  String? _error;

  Waiting get _p => widget.payment;

  @override
  Widget build(BuildContext context) {
    final choices = matchChoices(widget.open, widget.orders, _p.candidates);
    final words = pickerWords(widget.orders.isNotEmpty);
    final chosen = choices.where((x) => x.value == _other).firstOrNull;
    if (choices.isEmpty) return TkQuiet(words.none);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkKitField(
          field: false,
          label: words.label,
          hint: words.hint,
          child: TkPickBox(
            label: '${words.label}: ${chosen?.label ?? 'none chosen'}',
            shown: chosen?.label ?? words.empty,
            empty: chosen == null,
            onTap: () async {
              final pick = await pickOneOf(
                context,
                title: words.label,
                value: _other,
                open: true,
                searchHint: choices.length > 8 ? 'Number, amount or name' : null,
                choices: [for (final x in choices) (x.value, x.label, '')],
              );
              if (pick != null) setState(() => _other = pick);
            },
          ),
        ),
        const SizedBox(height: 22),
        TkCta(
          label: words.submit,
          onTap: _busy
              ? null
              : () async {
                  setState(() => _tried = true);
                  if (_other.isEmpty) return;
                  setState(() => (_busy = true, _error = null));
                  try {
                    final r = await keeping(_answer(widget.auth.transport.send('POST', entryMatchPath(_p.entry), body: matchRequest(_other))));
                    widget.onDone(heldMatchLine(r) ?? matchedLine(_p.amount, chosen?.number ?? _other, chosen?.kind ?? 'invoice', _p.left, chosen?.due ?? 0));
                  } on Object catch (e) {
                    if (mounted) setState(() => (_error = errorWords(e), _busy = false));
                  }
                },
        ),
        if (_tried && _other.isEmpty) Padding(padding: const EdgeInsets.only(top: 12), child: TkWrong(words.missing)),
        if (_error != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkErrorBox(_error!)),
        const SizedBox(height: 22),
        _HandSplit(auth: widget.auth, payment: _p, choices: matchChoices(widget.open, widget.orders, const []), onDone: widget.onDone),
      ],
    );
  }
}

/// Split a payment by hand: pick invoices and orders, give each its part.
class _HandSplit extends StatefulWidget {
  const _HandSplit({required this.auth, required this.payment, required this.choices, required this.onDone});
  final Auth auth;
  final Waiting payment;
  final List<MatchChoice> choices;
  final void Function(String line) onDone;

  @override
  State<_HandSplit> createState() => _HandSplitState();
}

class _HandSplitState extends State<_HandSplit> with TkSending {
  late final List<SplitPart> _rows = [
    for (final c in widget.choices) SplitPart(key: c.value, label: c.label, what: c.kind == 'order' ? 'order ${c.number}' : c.number, picked: false),
  ];
  bool _tried = false;
  bool _busy = false;
  String? _error;
  final _restDraft = ExplainDraft();
  bool _restNot = false;

  @override
  void initState() {
    super.initState();
    for (final r in _rows) {
      r.amount.addListener(() => setState(() {}));
    }
    _restDraft.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    for (final r in _rows) {
      r.amount.dispose();
    }
    _restDraft.dispose();
    super.dispose();
  }

  int get _left => widget.payment.left ?? widget.payment.amount ?? 0;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final rest = handRest([for (final r in _rows) (amount: r.amount.text, picked: r.picked)], _left);
    final restNot = _restNot && rest > 0;
    final problem =
        handProblem([for (final r in _rows) (name: r.what, amount: r.amount.text, picked: r.picked)], _left) ?? (restNot ? _restDraft.problem(withAmount: false) : null);
    return _Fold(
      title: 'Split by hand across several…',
      children: [
        Text(
          'Tick each invoice or order this payment is for and give it its part. The parts can add up to at most what is left of the payment; what they leave waits here to be matched. Each part is a match of its own, and can be undone on its own.',
          style: _hint(t),
        ),
        const SizedBox(height: 6),
        TkSection(
          inset: 0,
          children: [
            for (final r in _rows)
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  TkListRow(
                    leading: const SizedBox(width: 0),
                    title: r.label,
                    titleLines: 3,
                    chevron: false,
                    semanticsLabel: '${r.label}${r.picked ? ', chosen' : ''}',
                    trailing: TkRoundTick(r.picked),
                    onTap: () => setState(() => r.picked = !r.picked),
                  ),
                  if (r.picked)
                    Padding(
                      padding: const EdgeInsets.fromLTRB(4, 0, 4, 18),
                      child: TkKitField(
                        label: 'Part for ${r.what}',
                        child: TkTextBox(controller: r.amount, money: true, prefix: '₦', figure: 24),
                      ),
                    ),
                ],
              ),
          ],
        ),
        const SizedBox(height: 14),
        Semantics(liveRegion: true, child: Text(restNot ? '${naira(rest)}: not for an invoice.' : handRestWords(rest), style: _hint(t))),
        if (rest > 0) _RestPart(auth: widget.auth, rest: rest, on: _restNot, draft: _restDraft, onChanged: (v) => setState(() => _restNot = v)),
        if (_tried && problem != null) TkWrong(problem),
        if (_error != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkErrorBox(_error!)),
        const SizedBox(height: 20),
        TkCta(
            label: 'Match these parts',
            onTap: _busy
                ? null
                : () async {
                    setState(() => _tried = true);
                    if (problem != null) return;
                    setState(() => (_busy = true, _error = null));
                    try {
                      final r = await keeping(_answer(widget.auth.transport.send(
                        'POST',
                        entryMatchPath(widget.payment.entry),
                        body: {
                          'parts': [
                            for (final x in _rows.where((x) => x.picked)) {...matchRequest(x.key), 'amount_kobo': nairaKobo(x.amount.text) ?? 0},
                          ],
                          if (restNot) 'rest': _restDraft.body(withAmount: false),
                        },
                      )));
                      if (mounted) setState(() => _busy = false);
                      widget.onDone(heldMatchLine(r) ?? splitLine(r));
                    } on Object catch (e) {
                      if (mounted) setState(() => (_error = explainRefusal(e), _busy = false));
                    }
                  },
        ),
      ],
    );
  }
}

/// Split a payment across the customer's open invoices, as offered.
class _SplitForm extends StatefulWidget {
  const _SplitForm({required this.auth, required this.suggestion, required this.left, required this.onDone, this.bare = false});
  final bool bare;
  final Auth auth;
  final Map<String, dynamic> suggestion;
  final int left;
  final void Function(String line) onDone;

  @override
  State<_SplitForm> createState() => _SplitFormState();
}

class _SplitFormState extends State<_SplitForm> with TkSending {
  late final Map<String, dynamic> _split = (widget.suggestion['split'] as Map).cast<String, dynamic>();
  late final List<SplitPart> _rows = [
    for (final p in _maps(_split['parts']))
      SplitPart(key: _str(p['number']), label: splitRowLabel(p), amount: _int(p['amount_kobo']) > 0 ? nairaText(_int(p['amount_kobo'])) : ''),
  ];
  bool _creditRest = true;
  bool _tried = false;
  bool _busy = false;
  String? _error;
  final _restDraft = ExplainDraft();
  bool _restNot = false;

  @override
  void initState() {
    super.initState();
    for (final r in _rows) {
      r.amount.addListener(() => setState(() {}));
    }
    _restDraft.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    for (final r in _rows) {
      r.amount.dispose();
    }
    _restDraft.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final amounts = [for (final r in _rows) r.amount.text];
    final total = splitTotal(amounts);
    final rest = total == null ? 0 : (widget.left - total).clamp(0, widget.left < 0 ? 0 : widget.left);
    final restNot = _restNot && rest > 0;
    final problem = splitProblem(amounts, widget.left) ?? (restNot ? _restDraft.problem(withAmount: false) : null);
    final number = _str(widget.suggestion['number']);
    return _Fold(
      bare: widget.bare,
      title: 'Split across the customer’s invoices…',
      children: [
        Text('${splitHint(_split, number)} Each part is a match of its own, and can be undone on its own.', style: _hint(t)),
        const SizedBox(height: 16),
        for (final r in _rows)
          Padding(
            padding: const EdgeInsets.only(bottom: 17),
            child: TkKitField(
              label: r.label,
              child: TkTextBox(controller: r.amount, money: true, prefix: '₦', figure: 24),
            ),
          ),
        Semantics(
          liveRegion: true,
          child: Text(rest > 0 ? '${naira(rest)} not counted towards these invoices.' : 'All of the payment counts towards these invoices.', style: _hint(t)),
        ),
        if (rest > 0)
          _tick(
            'Keep the rest as the customer’s credit, for their next invoice (otherwise it waits here to be matched)',
            _creditRest && !_restNot,
             () => setState(() => (_creditRest = !(_creditRest && !_restNot), _restNot = false)),
          ),
        // Or the rest is not for an invoice (§6.1): the credit and it are one
        // or the other.
        if (rest > 0) _RestPart(auth: widget.auth, rest: rest, on: _restNot, draft: _restDraft, onChanged: (v) => setState(() => (_restNot = v, _creditRest = !v && _creditRest))),
        if (_tried && problem != null) TkWrong(problem),
        if (_error != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkErrorBox(_error!)),
        const SizedBox(height: 20),
        TkCta(
            label: 'Match in parts',
            semantics: 'Match $number in parts',
            onTap: _busy
                ? null
                : () async {
                    setState(() => _tried = true);
                    if (problem != null) return;
                    setState(() => (_busy = true, _error = null));
                    try {
                      final r = await keeping(_answer(widget.auth.transport.send(
                        'POST',
                        suggestionPath(_str(widget.suggestion['id']), 'confirm'),
                        body: {
                          'parts': [
                            for (final x in _rows)
                              if ((_part(x.amount.text) ?? 0) > 0) {'invoice': x.key, 'amount_kobo': _part(x.amount.text)},
                          ],
                          'credit_rest': _creditRest && !restNot && rest > 0,
                          if (restNot) 'rest': _restDraft.body(withAmount: false),
                        },
                      )));
                      if (mounted) setState(() => _busy = false);
                      widget.onDone(heldMatchLine(r) ?? splitLine(r));
                    } on Object catch (e) {
                      if (mounted) setState(() => (_error = explainRefusal(e), _busy = false));
                    }
                  },
        ),
      ],
    );
  }
}

/// A choice in a split, ticked or not.
Widget _tick(String words, bool on, VoidCallback onTap) => TkListRow(
  leading: const SizedBox(width: 0),
  title: words,
  titleLines: 6,
  chevron: false,
  semanticsLabel: '$words${on ? ', chosen' : ''}',
  trailing: TkRoundTick(on),
  onTap: onTap,
);

/// A split's last row (§6.1): the rest is not for an invoice, and what it
/// was, once ticked.
class _RestPart extends StatefulWidget {
  const _RestPart({required this.auth, required this.rest, required this.on, required this.draft, required this.onChanged});
  final Auth auth;
  final int rest;
  final bool on;
  final ExplainDraft draft;
  final ValueChanged<bool> onChanged;

  @override
  State<_RestPart> createState() => _RestPartState();
}

class _RestPartState extends State<_RestPart> {
  Reasons? _reasons;
  bool _asked = false;

  @override
  Widget build(BuildContext context) {
    if (widget.on && !_asked) {
      _asked = true;
      loadReasons(widget.auth).then((r) {
        if (mounted && r != null) setState(() => _reasons = r);
      });
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _tick('The rest is not for an invoice (${naira(widget.rest)})', widget.on, () => widget.onChanged(!widget.on)),
        if (widget.on) ...[
          const SizedBox(height: 8),
          ExplainFields(draft: widget.draft, withAmount: false, reasons: _reasons?.reasons ?? offeredReasons, words: _reasons?.words ?? const []),
          const SizedBox(height: 8),
        ],
      ],
    );
  }
}

// --- an invoice's customer ---

/// The invoice's customer in matching: what they owe, their credit, their
/// own account numbers and the payers remembered for them.
class CustomerMatching extends StatefulWidget {
  const CustomerMatching({super.key, required this.auth, required this.invoice});
  final Auth auth;
  final Map<String, dynamic> invoice;

  @override
  State<CustomerMatching> createState() => _CustomerMatchingState();
}

class _CustomerMatchingState extends State<CustomerMatching> {
  Map<String, dynamic>? _view;
  String? _error;
  String? _forgetError;
  bool _busy = false;

  String get _id => _str(widget.invoice['id']);

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(CustomerMatching old) {
    super.didUpdateWidget(old);
    // A payment counted: the credit and what is owed, again.
    if (old.invoice['paid_kobo'] != widget.invoice['paid_kobo'] || old.invoice['id'] != widget.invoice['id']) _load();
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/invoices/${Uri.encodeComponent(_id)}/customer') as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_view = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final v = _view;
    final manage = widget.auth.can('invoice.manage');
    final open = v == null ? const <Map<String, dynamic>>[] : _maps(v['open']);
    final accounts = v == null ? const <Map<String, dynamic>>[] : _maps(v['accounts']);
    final payers = v == null ? const <Map<String, dynamic>>[] : _maps(v['payers']);
    final quiet = tkText(size: 15, lineHeight: 1.42, color: t.muted);
    Widget part(String title, List<Widget> children) => Padding(
      padding: const EdgeInsets.fromLTRB(4, 20, 4, 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(title, style: tkText(size: 16.5, weight: 500, lineHeight: 1.35, color: t.text)),
          const SizedBox(height: 2),
          ...children,
        ],
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const TkSection(title: 'The customer’s money'),
        if (_error != null) TkErrorBox(_error!),
        if (v == null && _error == null) const TkSkeleton(rows: 2, label: 'Loading the customer’s credit…'),
        if (v != null) ...[
          if (open.isNotEmpty) ...[
            part('What they owe', [Text('${naira(_int(v['owed_kobo']))} in all, on ${open.length} ${open.length == 1 ? 'bill' : 'bills'}. Their money pays the oldest first.', style: quiet)]),
            TkSection(
              inset: 48,
              children: [
                for (final o in open)
                  TkListRow(
                    title: o['kind'] == 'credit' ? '${o['number']} · notebook debt' : _str(o['number']),
                    icon: 'b-receipt',
                    sub: _str(o['due_on']).isNotEmpty ? 'due ${dateLabel(_str(o['due_on']))}${atClock(o['due_time'])}' : 'no due date',
                    amountKobo: _int(o['due_kobo']),
                    status: invoiceStatus(_str(o['status'])).label,
                    statusAccent: const {'overdue', 'part_paid'}.contains(o['status']) ? invoiceAccent(TkLook.of(context), _str(o['status'])) : null,
                    chevron: false,
                    onTap: () => openInvoice(context, widget.auth, _str(o['number'])),
                  ),
              ],
            ),
          ],
          part('Credit', [Text(creditWords(_int(v['credit_kobo'])), style: quiet)]),
          part('Account numbers', [
            if (accounts.isEmpty)
              Text('None. Money into an account number of the customer’s own is matched to their oldest open invoice first.', style: quiet)
            else
              for (final a in accounts) Text(accountWords(a), style: quiet),
          ]),
          if (manage) _GiveAccount(auth: widget.auth, invoice: _id, onDone: _load),
          part('Payers remembered', [
            if (payers.isEmpty)
              Text('None yet. When someone pays for this customer and you match it, Taskiem remembers the payer and suggests this customer first next time.', style: quiet)
            else
              for (final p in payers) ...[
                Text(payerWords(p), style: quiet),
                if (manage)
                  Align(
                    alignment: Alignment.centerLeft,
                    child: TkInWords(
                      label: 'Forget this payer',
                      size: 15,
                      room: const EdgeInsets.only(top: 10, bottom: 14),
                      flush: true,
                      semantics: 'Forget this payer: ${p['payer']}',
                      onTap: _busy
                          ? null
                          : () async {
                              final yes = await askSure(
                                this.context,
                                title: 'Forget ${p['payer']}?',
                                body: 'Taskiem will not suggest this customer first when they pay again. It learns them again the next time you match their money.',
                                ok: 'Forget',
                                danger: true,
                                face: _str(p['payer']),
                              );
                              if (!yes || !mounted) return;
                              setState(() => (_busy = true, _forgetError = null));
                              try {
                                await widget.auth.transport.send('DELETE', '/v1/money/payers/${Uri.encodeComponent(_str(p['id']))}');
                                if (mounted) showTkToast(this.context, 'Payer forgotten');
                                await _load();
                              } on Object catch (e) {
                                if (mounted) setState(() => _forgetError = errorWords(e));
                              }
                              if (mounted) setState(() => _busy = false);
                            },
                    ),
                  ),
              ],
          ]),
          if (_forgetError != null) TkErrorBox(_forgetError!),
        ],
      ],
    );
  }
}

/// Give this customer an account number: issued on a connection that can,
/// or one the business already has for them, typed in.
class _GiveAccount extends StatefulWidget {
  const _GiveAccount({required this.auth, required this.invoice, required this.onDone});
  final Auth auth;
  final String invoice;
  final Future<void> Function() onDone;

  @override
  State<_GiveAccount> createState() => _GiveAccountState();
}

class _GiveAccountState extends State<_GiveAccount> {
  bool _open = false;
  List<Map<String, dynamic>>? _issuers;
  String? _issuersError;
  bool _byHand = false;
  String _connection = '';
  final _boxes = {
    for (final k in const ['connection', 'account_number', 'reference', 'bank_name', 'account', 'bvn', 'nin']) k: TextEditingController(),
  };
  bool _tried = false;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    for (final c in _boxes.values) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    for (final c in _boxes.values) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _start() async {
    setState(() => (_open = true, _issuers = null, _issuersError = null));
    try {
      final r = (await widget.auth.transport.send('GET', issuersPath) as Map).cast<String, dynamic>();
      final list = _maps(r['issuers']);
      if (mounted) setState(() => (_issuers = list, _byHand = list.isEmpty, _connection = list.isEmpty ? '' : _str(list.first['connection'])));
    } on Object catch (e) {
      if (mounted) setState(() => _issuersError = errorWords(e));
    }
  }

  void _shut() => setState(() {
    _open = false;
    _tried = false;
    _error = null;
    for (final c in _boxes.values) {
      c.clear();
    }
  });

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    if (!_open) {
      return Align(
        alignment: Alignment.centerLeft,
        child: TkInWords(label: 'Give this customer an account number', size: 15, room: const EdgeInsets.symmetric(vertical: 12), onTap: _start),
      );
    }
    final list = _issuers;
    final issuer = _byHand ? null : list?.where((i) => i['connection'] == _connection).firstOrNull;
    final f = {for (final e in _boxes.entries) e.key: e.value.text};
    final problem = list == null ? null : accountProblem(byHand: _byHand, issuer: issuer, f: f);
    Widget box(String key, String label, {String? hint, bool digits = false, String? placeholder}) => Padding(
      padding: const EdgeInsets.only(bottom: 17),
      child: TkKitField(
        label: label,
        hint: hint,
        child: TkTextBox(controller: _boxes[key]!, plain: !digits, digits: digits ? 40 : null, hint: placeholder),
      ),
    );
    return Semantics(
      container: true,
      label: 'Give this customer an account number',
      explicitChildNodes: true,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(4, 18, 4, 0),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (list == null && _issuersError == null) const TkSkeleton(rows: 1, label: 'Looking for connections that can issue account numbers…'),
            if (_issuersError != null) TkErrorBox(_issuersError!),
            if (list != null) ...[
              if (list.isEmpty)
                Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        'None of your connections can issue account numbers; enter one your payments provider gave you for this customer. '
                        'To have them issued for you, turn on receiving money with Taskiem, or connect a payments account, on the web.',
                        style: _hint(t),
                      ),
                      const SizedBox(height: 6),
                      TkLink(
                        label: 'Open Settings › Payments',
                        bold: true,
                        onTap: () => unawaited(
                          openOrSay(context, () => openInBrowser(Uri.parse('${widget.auth.transport.base}/settings/payments')), 'That page could not be opened.'),
                        ),
                      ),
                    ],
                  ),
                ),
              if (list.isNotEmpty) ...[
                TkKitField(
                  field: false,
                  label: 'Where from',
                  child: TkPickBox(
                    label: 'Where from: ${_byHand ? 'Enter one by hand' : 'Issue one with ${issuer?['rail'] ?? ''} ($_connection)'}',
                    shown: _byHand ? 'Enter one by hand' : 'Issue one with ${issuer?['rail'] ?? ''} ($_connection)',
                    onTap: () async {
                      final pick = await pickOneOf(
                        context,
                        title: 'Where from',
                        value: _byHand ? 'by_hand' : _connection,
                        open: true,
                        choices: [
                          for (final i in list) (_str(i['connection']), 'Issue one with ${i['rail']} (${i['connection']})', ''),
                          ('by_hand', 'Enter one by hand', ''),
                        ],
                      );
                      if (pick == null) return;
                      setState(() {
                        _byHand = pick == 'by_hand';
                        _connection = _byHand ? '' : pick;
                      });
                    },
                  ),
                ),
                const SizedBox(height: 10),
              ],
              if (issuer != null)
                Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: Text(issuerWords(issuer), style: _hint(t)),
                ),
              if (issuer?['needs_account'] == true) box('account', 'Wallet the number pays into'),
              if (issuer?['needs_bvn'] == true) ...[
                box('bvn', 'The customer’s BVN', hint: '11 digits; sent to the provider, never kept.', digits: true),
                box('nin', 'Or their NIN', digits: true),
              ],
              if (_byHand) ...[
                box(
                  'connection',
                  'Connection',
                  hint: 'The connection the account is on, as the money log names it: paystack/main.',
                  placeholder: 'paystack/main',
                ),
                box('account_number', 'Account number'),
                box('reference', 'Reference', hint: 'The provider’s reference for the account, which its payments carry.'),
                box('bank_name', 'Bank'),
              ],
              if (_tried && problem != null) TkWrong(problem),
              if (_error != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkErrorBox(_error!)),
              const SizedBox(height: 8),
              TkCta(
                label: _busy ? 'Registering…' : (_byHand ? 'Register this account' : 'Issue the account number'),
                onTap: _busy
                    ? null
                    : () async {
                        setState(() => _tried = true);
                        if (problem != null) return;
                        setState(() => (_busy = true, _error = null));
                        try {
                          await widget.auth.transport.send(
                            'POST',
                            '/v1/invoices/${Uri.encodeComponent(widget.invoice)}/customer-accounts',
                            body: accountRequest(byHand: _byHand, connection: _connection, f: f),
                          );
                          if (mounted) {
                            showTkToast(this.context, 'Account number registered');
                            _shut();
                          }
                          await widget.onDone();
                        } on Object catch (e) {
                          if (mounted) setState(() => _error = errorWords(e));
                        }
                        if (mounted) setState(() => _busy = false);
                      },
              ),
              const SizedBox(height: 6),
              TkGhostButton(label: 'Cancel', onTap: _shut),
            ],
          ],
        ),
      ),
    );
  }
}

// --- the alerts' Match it ---

/// The alert's Match it: what is open, nearest the amount first, searched;
/// one tapped is matched.
Future<void> showMatchSheet(
  BuildContext context, {
  required Auth auth,
  required String entry,
  int? amount,
  String line = '',
  VoidCallback? onDone,
  ValueChanged<MatchAnswer>? onMatched,
}) => showTkOpenSheet<void>(context, (_) => MatchSheet(auth: auth, entry: entry, amount: amount, line: line, onDone: onDone, onMatched: onMatched));

class MatchSheet extends StatefulWidget {
  const MatchSheet({super.key, required this.auth, required this.entry, this.amount, this.line = '', this.onDone, this.onMatched});
  final Auth auth;
  final String entry;
  final int? amount;
  final String line;
  final VoidCallback? onDone;

  /// What the match answered: the chat's matched message and the cards.
  final ValueChanged<MatchAnswer>? onMatched;

  @override
  State<MatchSheet> createState() => _MatchSheetState();
}

class _MatchSheetState extends State<MatchSheet> with CloseSoon, TkSending {
  List<Map<String, dynamic>>? _list;
  String? _error;
  String? _saved;
  bool _busy = false;
  final _search = TextEditingController();

  @override
  void initState() {
    super.initState();
    _search.addListener(() => setState(() {}));
    widget.auth.transport
        .send('GET', '/v1/chat-alerts/match-options')
        .then(
          (r) {
            final a = widget.amount ?? 0;
            final list = _maps((r as Map)['options'])..sort((x, y) => (_int(x['due_kobo']) - a).abs() - (_int(y['due_kobo']) - a).abs());
            if (mounted) setState(() => _list = list);
          },
          onError: (Object e) {
            if (mounted) setState(() => _error = errorWords(e));
          },
        );
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  Future<void> _match(Map<String, dynamic> x) async {
    setState(() => (_busy = true, _error = null));
    try {
      // Through the Taskiem chat's own match (chat_money_in_card.go): the
      // chat then says it, with Undo, and the payment's cards change.
      final out = await keeping(_answer(widget.auth.transport.send('POST', moneyMatchPath, body: matchBody(widget.entry, x))));
      // Put away meanwhile, what asked for it still hears.
      // Held for a second person (a school's cash threshold).
      if (mounted) setState(() => _saved = out is Map && out['code'] == 'needs_approval' ? 'Sent for a second person to approve' : 'Matched to ${x['number']}');
      widget.onMatched?.call(MatchAnswer.of(out));
      widget.onDone?.call();
      if (mounted) closeSoon();
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final q = _search.text.trim().toLowerCase().replaceAll(RegExp(r'[₦,\s]'), '');
    String whole(int kobo) => kobo % 100 == 0 ? '${kobo ~/ 100}' : '${kobo / 100}';
    final shown = (_list ?? const <Map<String, dynamic>>[])
        .where(
          (x) =>
              q.isEmpty ||
              _str(x['number']).toLowerCase().contains(q) ||
              _str(x['customer']).toLowerCase().contains(q) ||
              whole(_int(x['due_kobo'])).contains(q),
        )
        .toList();
    return TkSheet(
      title: widget.amount != null ? 'Match ${naira(widget.amount!)}' : 'Match the payment',
      crumb: widget.line.isEmpty ? null : widget.line,
      sub: 'What does it pay?',
      fit: true,
      overlay: _saved == null ? null : TkSavedTick(words: _saved!),
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
        children: [
          TkSearchBox(controller: _search, hint: 'Number, amount or name', margin: const EdgeInsets.only(bottom: 12)),
          if (_error != null) TkErrorBox(_error!),
          if (_list == null && _error == null) const TkLoading(rows: 3, label: 'Loading what is open…'),
          if (_list != null && shown.isEmpty)
            TkEmpty(
              mark: q.isEmpty ? 'b-receipt' : 'b-search',
              ring: true,
              title: q.isNotEmpty ? 'Nothing open like that' : 'Nothing open to match',
              line: q.isNotEmpty ? 'Try part of a name, a number or the amount.' : 'No invoice or order is waiting for money.',
            ),
          if (shown.isNotEmpty)
            TkPanel(
              inset: 66,
              children: [
                for (final x in shown)
                  TkListRow(
                    title: _str(x['customer']).isEmpty ? _str(x['number']) : _str(x['customer']),
                    letters: _str(x['customer']).isEmpty ? _str(x['number']) : _str(x['customer']),
                    sub: x['kind'] == 'order' ? '${x['number']} · order' : _str(x['number']),
                    amount: naira(_int(x['due_kobo'])),
                    amountSub: widget.amount != null && _int(x['due_kobo']) == widget.amount ? 'The same amount' : 'to pay',
                    amountSubColor: widget.amount != null && _int(x['due_kobo']) == widget.amount ? TkLook.of(context).accent : null,
                    chevron: false,
                    onTap: _busy ? null : () => _match(x),
                  ),
              ],
            ),
        ],
      ),
    );
  }
}
