// Bills (web Bills.tsx, lib/bills.ts): linked suppliers' invoices, in the
// buyer's business, kept up to date by Taskiem. The list (to pay by due
// date, then paid) and one bill: what is left to pay, Pay from Taskiem
// (sent for approval, then approved with a code in Taskiem's conversation),
// how to pay it otherwise, its lines, paid outside Taskiem, a query, and
// the messages about it.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show SpendLabel;
import '../app/auth.dart';
import '../app/openers.dart';
import '../app/links.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show TkSwitch, errorWords, nairaKobo;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/page.dart';
import '../kit/polling.dart';
import '../kit/sheet.dart' show TkCta, TkKitField;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'due_when.dart' show atClock, duePast, dueShort;
import '../kit/time_wheel.dart' show clockWords;
import 'approve.dart' show TkTextBox;
import 'bill_pay_now.dart' show approversWords;
import 'doc_thread.dart' show DocThread;
import 'groups.dart' show pickOneOf;
import 'invoices_page.dart' show fmtTime, shortDay;
import 'money_sheets.dart' show billHero, billState, billStatus, sentLine;
import 'pay_transfer.dart' show BillTransferSource, TransferLive, payBill, payWayWords;
import 'things_page.dart' show ThingsPage;
import 'treat_line.dart' show LineMark;
import 'order_pay_words.dart' show ordersDue, payByWords, waitsForOrder;
import 'words.dart' show naira, whenInWords;
import '../kit/mobile.dart' show TkCountUp, TkFormSheet, TkListRow, TkRoute, TkSection, TkSkeleton, tkInitials;
import 'package:flutter/services.dart' show Clipboard, ClipboardData;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

String billPath(String id, [String rest = '']) => '/v1/bills/${Uri.encodeComponent(id)}$rest';

/// bills.ts billsDue: what is left to pay on them, the cancelled left out,
/// and an order's bill still waiting to be paid (never a debt: ordersDue).
int billsDue(List<Map<String, dynamic>> list) => list.fold(0, (n, b) => n + (b['status'] == 'void' || waitsForOrder(b) ? 0 : _int(b['due_kobo'])));

/// A role that approves paying bills, in words: "The owner", "Approver".
String roleWords(String role) {
  if (role == 'owner') return 'The owner';
  final w = role.replaceAll('_', ' ');
  return w.isEmpty ? w : '${w[0].toUpperCase()}${w.substring(1)}';
}

/// Who approves paying bills, as its row says it.
String approverWords(String role) =>
    role == 'owner' ? 'The owner, or anyone allowed to pay, with their PIN' : '${roleWords(role)}, or the owner, with their PIN';

/// The account bills are paid from, as its row says it.
String payFromWords(Map<String, dynamic>? account) {
  if (account == null) return 'Choose an account';
  return account['wallet'] == true ? 'Taskiem wallet · Free to suppliers on Taskiem' : _str(account['name']);
}

/// A ten-digit account number as it is read out: "0123 456 789".
String spacedAccount(String n) => n.length == 10 ? '${n.substring(0, 4)} ${n.substring(4, 7)} ${n.substring(7)}' : n;

String _ymd(DateTime d) => '${d.year.toString().padLeft(4, '0')}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';

/// Days from today (Lagos) to a due date: 0 today, 1 tomorrow, below 0
/// late; null with none.
int? daysUntil(String dueOn, DateTime now) {
  final d = DateTime.tryParse('${dueOn}T00:00:00Z');
  if (d == null) return null;
  final today = DateTime.parse('${_ymd(now.toUtc().add(const Duration(hours: 1)))}T00:00:00Z');
  return d.difference(today).inDays;
}

const _days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

/// "today", "tomorrow", "Mon", "late since 12 Nov", or the date.
String dueWords(String dueOn, DateTime now, [Object? at]) {
  final n = daysUntil(dueOn, now);
  if (n == null) return '';
  if (n == 0 && duePast(dueOn, at, now)) return 'late since ${clockWords(at)}';
  if (n == 0) return 'today${atClock(at)}';
  if (n == 1) return 'tomorrow${atClock(at)}';
  if (n < 0) return 'late since ${shortDay(dueOn, now)}';
  if (n < 7) return _days[DateTime.parse('${dueOn}T00:00:00Z').weekday - 1] + atClock(at);
  return shortDay(dueOn, now) + atClock(at);
}

/// A bill's due day in its row: "due tomorrow, 5:00 pm", "late since 5:00
/// pm".
String dueWithWord(Map<String, dynamic> b, DateTime now) => 'due ${dueWords(_str(b['due_on']), now, b['due_time'])}'.replaceFirst('due late', 'late');

/// A bill's due day and time to sort by: a day alone ends after its times.
String _byDue(Map<String, dynamic> b) => '${_str(b['due_on'])} ${_str(b['due_time']).isEmpty ? '24:00' : _str(b['due_time'])}';

/// What falls due each day of the week ahead, today first (what is late
/// counted today).
List<({String label, int kobo})> weekDue(List<Map<String, dynamic>> bills, DateTime now) {
  final today = DateTime.parse('${_ymd(now.toUtc().add(const Duration(hours: 1)))}T00:00:00Z');
  return [
    for (var i = 0; i < 7; i++)
      (
        label: i == 0 ? 'Today' : _days[today.add(Duration(days: i)).weekday - 1],
        kobo: bills.where((b) {
          final n = daysUntil(_str(b['due_on']), now);
          return n != null && (i == 0 ? n <= 0 : n == i);
        }).fold(0, (s, b) => s + _int(b['due_kobo'])),
      ),
  ];
}

Future<void> _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Opens Bills.
Future<void> openBills(BuildContext context, Auth auth) => _push(context, BillsPage(auth: auth));

/// Opens one bill.
Future<void> openBill(BuildContext context, Auth auth, String id) => _push(context, BillPage(auth: auth, id: id));

/// The bills from linked suppliers: those still to pay, by due date; then
/// those paid.
class BillsPage extends StatelessWidget {
  const BillsPage({super.key, required this.auth, this.backLabel = 'Back', this.now});
  final Auth auth;

  /// "Back to Money": the head's link says where it goes back to.
  final String backLabel;

  /// The clock (a test sets it).
  final DateTime Function()? now;

  @override
  Widget build(BuildContext context) => TkOpen(child: _BillsPage(this));
}

class _BillsPage extends StatefulWidget {
  const _BillsPage(this.page);
  final BillsPage page;

  @override
  State<_BillsPage> createState() => _BillsPageState();
}

class _BillsPageState extends State<_BillsPage> with Polling {
  BillsPage get _page => widget.page;

  List<Map<String, dynamic>>? _open;
  List<Map<String, dynamic>> _paid = const [];
  String? _error;

  /// Paying bills (GET /v1/bills/pay/settings), for those who pay bills.
  Map<String, dynamic>? _pay;
  bool _payBusy = false;

  DateTime get _now => (_page.now ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 30), _load);
  }

  Future<void> _load() async {
    final t = _page.auth.transport;
    try {
      final r = await Future.wait([
        t.send('GET', '/v1/bills'),
        t.send('GET', '/v1/bills', query: {'status': 'paid'}),
      ]);
      if (mounted) setState(() => (_open = _maps((r[0] as Map)['bills']), _paid = _maps((r[1] as Map)['bills']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
    await _loadPay();
  }

  Future<void> _loadPay() async {
    if (!_page.auth.can('invoice.manage')) return;
    try {
      final s = (await _page.auth.transport.send('GET', '/v1/bills/pay/settings') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _pay = s);
    } on Object {
      // An older server: the section is left out.
    }
  }

  /// A change to paying bills (PUT /v1/bills/pay/settings): the settings
  /// as they are after, and the bills read again (their ways change).
  Future<void> _change(Map<String, Object?> body, String done) async {
    if (_payBusy) return;
    setState(() => _payBusy = true);
    try {
      final s = (await _page.auth.transport.send('PUT', '/v1/bills/pay/settings', body: body) as Map).cast<String, dynamic>();
      if (!mounted) return;
      setState(() => _pay = s);
      showTkToast(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _payBusy = false);
    }
  }

  Future<void> _pickAccount(Map<String, dynamic> s) async {
    final accounts = _maps(s['accounts']);
    final v = await pickOneOf(
      context,
      title: 'Pay from',
      icon: 'b-bank',
      open: true,
      value: _str((s['account'] as Map?)?['connection']),
      choices: [for (final a in accounts) (_str(a['connection']), _str(a['name']), a['wallet'] == true ? 'Free to suppliers on Taskiem' : 'A bank fee on each payment')],
    );
    if (v == null || !mounted || v == _str((s['account'] as Map?)?['connection'])) return;
    await _change({'account': v}, 'Bills are paid from ${_str(accounts.where((a) => a['connection'] == v).firstOrNull?['name'])}');
  }

  Future<void> _pickRole(Map<String, dynamic> s) async {
    final v = await pickOneOf(
      context,
      title: 'Who approves',
      icon: 'b-person',
      open: true,
      value: _str(s['approver_role']),
      choices: [for (final r in (s['roles'] as List? ?? const []).whereType<String>()) (r, roleWords(r), r == 'owner' ? 'Or anyone allowed to pay' : 'Or the owner')],
    );
    if (v == null || !mounted || v == _str(s['approver_role'])) return;
    await _change({'approver_role': v}, '${roleWords(v)} approves paying bills');
  }

  /// "Paying bills", under the bills themselves (the drawing "Paying bills, on for
  /// everyone", phone 2): the switch, the account bills are paid from, who
  /// approves; while a second person is to approve it, whom it waits for.
  Widget _paying(Map<String, dynamic> s) {
    final look = TkLook.of(context);
    final on = s['on'] == true;
    // One who may pay money changes it (an owner holds every permission).
    final may = (_page.auth.can('money.pay') || ((_page.auth.me?.roles as List?)?.contains('owner') ?? false)) && !_payBusy;
    final account = s['account'] is Map ? (s['account'] as Map).cast<String, dynamic>() : null;
    final role = _str(s['approver_role']).isEmpty ? 'owner' : _str(s['approver_role']);
    final waiting = s['waiting'] is Map ? (s['waiting'] as Map).cast<String, dynamic>() : null;
    return TkSection(
      title: 'Paying bills',
      inset: 56,
      children: [
        TkListRow(
          title: 'Pay bills from Taskiem',
          sub: on ? 'Pay suppliers’ bills from their chat, at once' : 'Off: not paid from your wallet; the other ways to pay stay',
          subLines: 2,
          icon: 'b-wallet',
          square: look.lime,
          chevron: false,
          trailing: TkSwitch(
            label: 'Pay bills from Taskiem',
            on: on,
            onChanged: may ? (v) => _change({'on': v}, v ? 'Paying bills from your wallet is on' : 'Paying bills from your wallet is off') : null,
          ),
        ),
        TkListRow(
          title: 'Pay from',
          sub: payFromWords(account),
          subLines: 2,
          icon: 'b-bank',
          square: look.teal,
          onTap: may ? () => _pickAccount(s) : null,
        ),
        TkListRow(
          title: 'Who approves',
          sub: approverWords(role),
          subLines: 2,
          icon: 'b-person',
          square: look.blue,
          onTap: may ? () => _pickRole(s) : null,
        ),
        if (waiting != null)
          TkListRow(
            title: 'Waiting for ${approversWords([for (final n in (waiting['approvers'] as List? ?? const [])) if (n is String) n])}',
            sub: 'To approve paying bills from your wallet',
            icon: 'b-clock',
            square: look.orange,
            chevron: false,
          ),
      ],
    );
  }

  /// A bill's status in the accents: late red, due within two days or
  /// queried or part-paid orange, being paid violet, paid lime; else blue.
  ({String label, ({Color fill, Color ink}) accent}) _state(TkLook look, Map<String, dynamic> b, DateTime now) {
    final st = billStatus(billState(b));
    final days = daysUntil(_str(b['due_on']), now);
    return switch (billState(b)) {
      'paid' => (label: st.label, accent: (fill: look.lime, ink: look.limeInk)),
      'sent' => (label: st.label, accent: (fill: look.violet, ink: look.violetInk)),
      'paying' => (label: st.label, accent: (fill: look.violet, ink: look.violetInk)),
      'disputed' || 'part_paid' => (label: st.label, accent: (fill: look.orange, ink: look.orangeInk)),
      'void' => (label: st.label, accent: (fill: TkTheme.tokens(context).muted, ink: TkTheme.tokens(context).muted)),
      _ when waitsForOrder(b) => (label: st.label, accent: (fill: look.orange, ink: look.orangeInk)),
      _ when duePast(b['due_on'], b['due_time'], now) => (label: 'Overdue', accent: (fill: look.red, ink: look.redInk)),
      _ when days != null && days <= 2 => (label: 'Due soon', accent: (fill: look.orange, ink: look.orangeInk)),
      _ => (label: st.label, accent: (fill: look.blue, ink: look.blueInk)),
    };
  }

  Widget _row(Map<String, dynamic> b) {
    final look = TkLook.of(context);
    final now = _now;
    final s = _state(look, b, now);
    final paid = b['status'] == 'paid';
    return TkListRow(
      title: _str(b['supplier_name']),
      letters: _str(b['supplier_name']),
      sub: '${b['reference']} · ${paid ? 'paid' : payByWords(b, now).isNotEmpty ? payByWords(b, now) : (_str(b['due_on']).isNotEmpty ? dueWithWord(b, now) : 'no due date')}',
      subLines: 2,
      amountKobo: paid ? _int(b['amount_kobo']) : _int(b['due_kobo']),
      status: s.label,
      statusAccent: s.accent,
      waiting: waitsForOrder(b) || !paid && (daysUntil(_str(b['due_on']), now) ?? 9) <= 2,
      onTap: () => _openBill(b),
    );
  }

  Future<void> _openBill(Map<String, dynamic> b) async {
    await Navigator.of(context).push(
      TkRoute<void>(pageBuilder: (_, _, _) => BillPage(auth: _page.auth, id: _str(b['id']), backLabel: 'Back to Bills', now: _page.now)),
    );
    await _load();
  }

  /// On the page's green: what is left to pay, the week ahead, and the next
  /// bill with its Pay.
  Widget _hero(List<Map<String, dynamic>>? list, List<Map<String, dynamic>> toPay, DateTime now) {
    final week = weekDue([for (final b in toPay) if (!waitsForOrder(b)) b], now);
    final next = toPay.isEmpty ? null : toPay.first;
    final small = tkText(size: 14, lineHeight: 1.4, color: TkPine.soft);
    final left = list == null ? null : billsDue(list);
    final orders = ordersDue(list ?? const []);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: left == null ? 'Left to pay' : 'Left to pay: ${naira(left)}',
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 12, 20, 24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(child: Text('Left to pay', style: small)),
                if (list != null) Text('${list.length} ${list.length == 1 ? 'bill' : 'bills'}', style: small),
              ],
            ),
            const SizedBox(height: 5),
            FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: left == null ? Text('₦ …', style: tkGreenMoney) : TkCountUp(left, style: tkGreenMoney)),
            const SizedBox(height: 4),
            Text('To linked suppliers on Taskiem${orders > 0 ? ' · ${naira(orders)} more for orders to pay now' : ''}', style: small),
            if (toPay.any((b) => !waitsForOrder(b))) ...[
              const SizedBox(height: 24),
              Semantics(
                label: 'Due this week: ${[for (final d in week) if (d.kobo > 0) '${d.label} ${naira(d.kobo)}'].join(', ')}',
                child: TkPineBars(values: [for (final d in week) d.kobo.toDouble()], labels: [for (final d in week) d.label]),
              ),
            ],
            if (next != null) ...[
              const SizedBox(height: 22),
              ColoredBox(color: TkPine.white.withValues(alpha: 0.14), child: const SizedBox(height: 1)),
              const SizedBox(height: 18),
              _nextBill(next, now, small),
            ],
          ],
        ),
      ),
    );
  }

  Widget _nextBill(Map<String, dynamic> next, DateTime now, TextStyle small) {
    final who = _str(next['supplier_name']);
    final face = TkFace(tkInitials(who), size: 42);
    final words = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text('$who${payByWords(next, now).isNotEmpty ? ', ${payByWords(next, now)}' : _str(next['due_on']).isEmpty ? '' : ', ${dueWords(_str(next['due_on']), now, next['due_time'])}'}', style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: TkPine.white)),
        Text('${next['reference']} · ${naira(_int(next['due_kobo']))}', style: small),
      ],
    );
    final pay = Builder(builder: (context) => TkSmallButton(label: 'Pay', primary: true, semantics: 'Pay the bill from $who', onPressed: () => _openBill(next)));
    // With large text the words take the line, and Pay goes under them.
    if (MediaQuery.textScalerOf(context).scale(10) > 13) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [Row(children: [face, const SizedBox(width: 13), Expanded(child: words)]), const SizedBox(height: 14), pay],
      );
    }
    return Row(children: [face, const SizedBox(width: 13), Expanded(child: words), const SizedBox(width: 12), pay]);
  }

  @override
  Widget build(BuildContext context) {
    final now = _now;
    final list = _open;
    final toPay = (list ?? const <Map<String, dynamic>>[]).where((b) => b['status'] != 'void' && _int(b['due_kobo']) > 0).toList()
      ..sort((a, b) => waitsForOrder(a) != waitsForOrder(b) ? (waitsForOrder(a) ? -1 : 1) : waitsForOrder(a) ? _str(a['pay_by']).compareTo(_str(b['pay_by'])) : _str(a['due_on']).isEmpty ? 1 : (_str(b['due_on']).isEmpty ? -1 : _byDue(a).compareTo(_byDue(b))));
    return TkPageScreen(
      title: 'Bills',
      titleSize: 30,
      backLabel: _page.backLabel,
      description: 'Invoices from linked suppliers on Taskiem. What they say is the supplier’s own, kept up to date.',
      onRefresh: _load,
      hero: _hero(list, toPay, now),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (list == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading the bills…'),
        if (list != null) ...[
          if (list.isEmpty)
            TkEmpty(
              icon: 'invoices',
              title: 'No bills to pay',
              line: 'An invoice a linked supplier sends you arrives here.',
              action: Openers.linkedBusinesses == null ? null : TkSmallButton(label: 'Linked businesses', onPressed: () => Openers.linkedBusinesses!(context)),
            )
          else
            TkSection(title: 'To pay', count: toPay.length, children: [for (final b in [...toPay, ...list.where((b) => !toPay.contains(b))]) _row(b)]),
          if (_paid.isNotEmpty) TkSection(title: 'Paid', children: [for (final b in _paid) _row(b)]),
          if (_pay != null) _paying(_pay!),
        ],
      ],
    );
  }
}

/// One bill: what is left to pay first, then its lines.
class BillPage extends StatelessWidget {
  const BillPage({super.key, required this.auth, required this.id, this.backLabel = 'Back', this.follow = true, this.now});

  /// The clock (a test sets it).
  final DateTime Function()? now;
  final Auth auth;
  final String id;
  final String backLabel;
  final bool follow;

  @override
  Widget build(BuildContext context) => TkOpen(child: _BillPage(this));
}

class _BillPage extends StatefulWidget {
  const _BillPage(this.page);
  final BillPage page;

  @override
  State<_BillPage> createState() => _BillPageState();
}

class _BillPageState extends State<_BillPage> with Polling {
  BillPage get _page => widget.page;

  Map<String, dynamic>? _bill;
  String? _error;

  // Each line's treatment and label (what a business buys §8, §9): by the
  // order line of the same seller item, on the order it was raised from;
  // read once, for the buyer's eyes only.
  final Map<String, Map<String, dynamic>> _orders = {};
  List<SpendLabel>? _labels;

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    _load();
    if (_page.follow) startPolling(const Duration(seconds: 30), _load);
  }

  Future<void> _loadMarks(Map<String, dynamic> b) async {
    if (!_auth.can('table.read')) return;
    final ids = {for (final l in _maps(b['lines'])) _str(l['purchase_id'])}.where((x) => x.isNotEmpty && !_orders.containsKey(x)).toList();
    if (ids.isEmpty && _labels != null) return;
    try {
      _labels ??= (await _auth.api.listSpendLabels()).labels;
      for (final id in ids) {
        final r = (await _auth.transport.send('GET', '/v1/stock/purchases/${Uri.encodeComponent(id)}') as Map).cast<String, dynamic>();
        _orders[id] = (r['purchase'] as Map).cast<String, dynamic>();
      }
      if (mounted) setState(() {});
    } on Object {
      // The marks are a help; the bill is there without them.
    }
  }

  /// A bill line's order line: same order, same seller item.
  Map<String, dynamic>? _lineOf(Map<String, dynamic> l) =>
      _maps(_orders[_str(l['purchase_id'])]?['lines']).where((x) => _str(x['seller_item_id']).isNotEmpty && x['seller_item_id'] == l['seller_item_id']).firstOrNull;

  Widget? _mark(Map<String, dynamic> l) {
    if (_labels == null) return null;
    final o = _lineOf(l);
    // Not matched to an order line (no seller item, or not on it): nothing
    // is known of how it is treated, so no mark, not "Not labelled".
    if (o == null) return null;
    // The server names the label kept, so one merged since shows as it.
    final label = _str(o['label']).isNotEmpty ? _str(o['label']) : (_labels!.where((x) => x.id == o['label_id']).map((x) => x.name).firstOrNull ?? '');
    return LineMark(how: _str(o['treatment']), label: label);
  }

  Future<void> _load() async {
    try {
      final b = (await _auth.transport.send('GET', billPath(_page.id)) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_bill = b, _error = null));
      await _loadMarks(b);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final b = _bill;
    return TkPageScreen(
      title: b == null ? 'Bill' : '${b['reference']} from ${b['supplier_name']}',
      titleSize: 22,
      backLabel: _page.backLabel,
      onRefresh: _load,
      // Its green while there is something to pay; paid (or cancelled), it
      // is a receipt.
      hero: b == null || _settled(b) ? null : _hero(b),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (b == null && _error == null) const TkLoading(rows: 3, label: 'Loading the bill…'),
        if (b != null) ..._parts(t, b),
      ],
    );
  }

  /// Money off or back for what did not come: "Back in your wallet · today,
  /// 12:01", ₦5,600.
  Widget _missing(String title, String icon, int kobo, String what, String at) {
    final when = DateTime.tryParse(at);
    return TkSection(
      title: title,
      inset: 56,
      children: [
        TkListRow(
          title: 'For what did not come',
          titleLines: 2,
          sub: [what, if (when != null) whenInWords(when, DateTime.now())].join(' · '),
          subLines: 3,
          icon: icon,
          amountKobo: kobo,
          chevron: false,
        ),
      ],
    );
  }

  bool _pairing = false;

  Future<void> _pair(Map<String, dynamic> b, String payment) async {
    setState(() => _pairing = true);
    try {
      await _auth.transport.send('POST', '${billPath(_str(b['id']))}/payments/${Uri.encodeComponent(payment)}/confirm-pair', body: const {});
      if (mounted) showTkToast(context, 'Noted, and ${_str(b['supplier_name'])} is told');
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _pairing = false);
  }

  List<Widget> _parts(TkTokens t, Map<String, dynamic> b) {
    final supplier = _str(b['supplier_name']);
    final manage = _auth.can('invoice.manage');
    final sent = sentLine(b);
    final lines = _maps(b['lines']);
    final transfer = b['transfer'] is Map ? _str((b['transfer'] as Map)['state']) : '';
    // Lines kept track of on the orders it bills: their rows on Things we
    // have (what a business buys §9), for someone who may see them.
    final tracked = _auth.can('table.read')
        ? {for (final l in lines) _str(l['purchase_id'])}.where((id) => _maps(_orders[id]?['lines']).any((x) => x['treatment'] == 'track' && _int(x['received']) > 0)).toList()
        : const <String>[];
    final look = TkLook.of(context);
    final paying = _int(b['paying_kobo']);
    Widget note(String icon, Color color, String title, String sub) => TkCallout(leading: TkSquare(icon, color: color), title: title, sub: sub, subLines: 4, color: color);
    return [
      if (_settled(b)) _receipt(b),
      // Paying by transfer: the number asked for, kept up to date (the
      // card the chat shows).
      if (manage && transfer.isNotEmpty && transfer != 'paid')
        TransferLive(
          key: ValueKey('transfer ${b['id']}'),
          head: 'By transfer',
          source: BillTransferSource(_auth, _str(b['id']), number: _str(b['reference'])),
          onNext: (next) => openBill(context, _auth, next),
        ),
      if (b['disputed'] == true) note('b-query', look.orange, 'You queried this bill', 'It is not paid from Taskiem until $supplier settles the query.'),
      if (paying > 0) note('b-clock', look.teal, '${naira(paying)} is under way', 'A payment from Taskiem: it waits for approval, then for the bank.'),
      if (sent.isNotEmpty) note('b-send', look.teal, '', sent),
      // Reached the supplier three days ago and not counted: said to be
      // for this bill, they are told.
      for (final p in _maps(b['uncounted'])) ...[
        note('b-alert', look.orange, 'Your ${naira(_int(p['amount_kobo']))} is not counted yet', 'It reached $supplier, but not towards ${_str(b['reference'])}. They may have counted it on an older invoice.'),
        Padding(
          padding: const EdgeInsets.only(bottom: 8),
          child: Align(alignment: Alignment.centerLeft, child: TkSmallButton(label: 'It was for this bill', onPressed: _pairing ? null : () => _pair(b, _str(p['payment_id'])))),
        ),
      ],
      if (_int(b['due_kobo']) > 0 && (_str(b['pay_account_number']).isNotEmpty || _str(b['pay_link']).isNotEmpty)) TkSection(title: 'Or pay them yourself', children: [_yourself(t, b, supplier)]),
      // What did not come of it: off what was still owed, and back of what
      // was paid already.
      if (_int(b['off_kobo']) > 0) _missing('Taken off', 'b-receipt', _int(b['off_kobo']), b['status'] == 'paid' || b['status'] == 'void' ? 'Off what you owed' : 'Off what you still owe', _str(b['off_at'])),
      if (_int(b['back_kobo']) > 0)
        _missing('Money back', 'b-wallet', _int(b['back_kobo']), b['back_by_hand'] == true ? 'Sent back to you by $supplier' : 'Back in your wallet', _str(b['back_at'])),
      TkSection(
        title: 'What it is for',
        children: [
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkBill(
                lines: [
                  for (final l in lines)
                    (
                      name: '${_str(l['description'])}${(l['quantity'] as num? ?? 1) != 1 ? ' × ${(l['quantity'] as num).toInt() == l['quantity'] ? (l['quantity'] as num).toInt() : l['quantity']}' : ''}',
                      sub: '',
                      under: _mark(l),
                      amount: naira(((l['quantity'] as num? ?? 1) * _int(l['unit_kobo'])).round()),
                    ),
                ],
                total: naira(_int(b['amount_kobo'])),
              ),
              Padding(
                padding: const EdgeInsets.fromLTRB(4, 12, 4, 0),
                child: Text(
                  'Brought up to date ${fmtTime(_str(b['mirrored_at']))}. The supplier’s invoice is the record: a change to it shows here.',
                  style: tkText(size: 14, lineHeight: 1.42, color: t.muted),
                ),
              ),
            ],
          ),
        ],
      ),
      if (tracked.isNotEmpty || (manage && b['status'] != 'void' && b['status'] != 'paid'))
        TkSection(
          title: 'About this bill',
          inset: 56,
          children: [
            for (final o in tracked)
              TkListRow(
                title: 'On Things we have',
                sub: 'From ${_str(_orders[o]?['reference']).isEmpty ? 'its order' : _str(_orders[o]?['reference'])}',
                icon: 'b-hash',
                square: look.violet,
                onTap: () => Navigator.of(context).push(
                  TkRoute<void>(
                    pageBuilder: (_, _, _) =>
                        ThingsPage(auth: _auth, order: o, orderReference: _str(_orders[o]?['reference']).isEmpty ? null : _str(_orders[o]?['reference']), backLabel: 'Back to the bill'),
                  ),
                ),
              ),
            if (manage && b['status'] != 'void' && b['status'] != 'paid') ...[
              TkListRow(
                title: 'Paid outside Taskiem',
                sub: _int(b['declared_paid_kobo']) > 0 ? 'You said you paid ${naira(_int(b['declared_paid_kobo']))} outside Taskiem.' : '',
                icon: 'b-check-ring',
                square: look.teal,
                onTap: () => _declare(b),
              ),
              if (b['disputed'] != true) TkListRow(title: 'Query this bill', icon: 'b-query', square: look.teal, onTap: () => _query(b)),
            ],
          ],
        ),
      DocThread(key: ValueKey('thread ${b['reference']}'), auth: _auth, doc: 'bill', reference: _str(b['reference']), them: supplier, follow: _page.follow),
    ];
  }

  /// The supplier's own account and invoice page, to pay outside Taskiem.
  Widget _yourself(TkTokens t, Map<String, dynamic> b, String supplier) {
    final number = _str(b['pay_account_number']);
    final link = _str(b['pay_link']);
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (number.isNotEmpty) ...[
            TkCopyLine(
              words: spacedAccount(number),
              spoken: number.split('').join(' '),
              figure: 29,
              copy: 'Copy the account number',
              onCopy: () async {
                await Clipboard.setData(ClipboardData(text: number));
                if (mounted) showTkToast(context, 'Copied');
              },
            ),
            const SizedBox(height: 3),
            Text([_str(b['pay_bank_name']), supplier].where((x) => x.isNotEmpty).join(' · '), style: tkText(size: 16.5, weight: 500, lineHeight: 1.35, color: t.text)),
            const SizedBox(height: 4),
            Text('Put ${b['reference']} in the transfer’s note, so it counts towards this bill.', style: tkText(size: 14, lineHeight: 1.42, color: t.muted)),
          ],
          if (link.isNotEmpty)
            Padding(
              padding: EdgeInsets.only(top: number.isEmpty ? 0 : 15),
              child: TkInWords(
                label: 'Pay on the invoice’s page',
                size: 15,
                flush: true,
                onTap: () => openOrSay(context, () => openInBrowser(Uri.parse(link)), 'The invoice’s page could not be opened.'),
              ),
            ),
        ],
      ),
    );
  }

  /// Nothing is left to pay on it: paid, paid but not confirmed yet, or
  /// cancelled.
  bool _settled(Map<String, dynamic> b) => const {'paid', 'sent', 'void'}.contains(billState(b));

  /// A settled bill's top, as a receipt's: how it stands, and its amount.
  Widget _receipt(Map<String, dynamic> b) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final h = billHero(b);
    final state = billState(b);
    // Paid, and the supplier has still to say so: "Paid, not confirmed".
    final words = state == 'sent' ? billStatus(state).label : h.label;
    final (icon, ink, ground) = switch (state) {
      'paid' => ('b-check', look.accent, look.chipOn),
      'sent' => ('b-clock', look.orangeInk, tkAmberGround(context)),
      _ => ('b-x', t.muted, look.soft),
    };
    return Semantics(
      container: true,
      label: '$words: ${naira(h.kobo)}. ${h.sub}',
      excludeSemantics: true,
      child: TkReceiptTop(
        mark: TkMark(icon, ink: ink, ground: ground),
        words: words,
        ink: ink,
        amount: naira(h.kobo),
        children: [Text(h.sub, textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: t.muted))],
      ),
    );
  }

  /// On the page's green: what is left to pay and by when, how much is
  /// paid, and Pay, which opens the ways it can be paid now (the payments
  /// flow, part 1) in a sheet, by transfer first.
  Widget _hero(Map<String, dynamic> b) {
    final h = billHero(b);
    final now = (_page.now ?? DateTime.now)();
    final late = !waitsForOrder(b) && duePast(b['due_on'], b['due_time'], now);
    final by = payByWords(b, now);
    final due = by.isNotEmpty ? by : _str(b['due_on']).isEmpty ? '' : (late ? 'was due ${dueShort(b['due_on'], b['due_time'], now)}' : 'due ${dueWords(_str(b['due_on']), now, b['due_time'])}');
    final ways = [for (final w in (b['ways_to_pay'] as List? ?? const [])) if (w is String) w];
    final small = tkText(size: 14, lineHeight: 1.4, color: TkPine.soft);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: 'What is left to pay',
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
        child: Builder(
          builder: (context) => Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Flexible(child: Text(h.label, style: small.copyWith(fontSize: 15))),
                  const SizedBox(width: 10),
                  Flexible(
                    child: Text(
                      due.isEmpty ? billStatus(billState(b)).label : due,
                      textAlign: TextAlign.end,
                      style: tkText(size: 15, weight: late ? 600 : 400, lineHeight: 1.4, color: late ? TkLook.of(context).redInk : TkPine.soft),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 5),
              FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: TkCountUp(h.kobo, style: tkOpenFigure(size: 40, color: TkPine.white))),
              const SizedBox(height: 4),
              Text(h.sub, style: small),
              if (by.isNotEmpty) Text('Not paid by then, the order cancels itself.', style: small),
              const SizedBox(height: 18),
              TkProgress(h.paid, color: TkLook.of(context).accent, semanticsLabel: '${(h.paid * 100).round()}% paid'),
              if (_auth.can('invoice.manage') && ways.isNotEmpty) ...[
                const SizedBox(height: 22),
                TkCta(
                  label: 'Pay ${naira(_int(b['due_kobo']))}',
                  waits: false,
                  onTap: () => payBill(this.context, auth: _auth, bill: _str(b['id']), onSent: _load, onHowToPay: (_, _) {}),
                ),
                const SizedBox(height: 12),
                Text(
                  ways.length == 1 ? payWayWords(ways.first).title : '${payWayWords(ways.first).title}, or ${ways.length == 2 ? 'one other way' : '${ways.length - 1} other ways'}.',
                  textAlign: TextAlign.center,
                  style: small,
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }

  Future<void> _declare(Map<String, dynamic> b) => showTkOpenSheet<void>(
    context,
    (_) => _Declare(
      supplier: _str(b['supplier_name']),
      already: _int(b['declared_paid_kobo']),
      onSave: (kobo, how) => _sent(
        _auth.transport.send('POST', billPath(_str(b['id']), '/declare'), body: {'amount_kobo': kobo, 'how': how}),
        'Recorded, and the supplier is told',
      ),
    ),
  );

  Future<void> _query(Map<String, dynamic> b) => showTkOpenSheet<void>(
    context,
    (_) => _Query(
      supplier: _str(b['supplier_name']),
      onSend: (reason) => _sent(_auth.transport.send('POST', billPath(_str(b['id']), '/query'), body: {'reason': reason}), 'Query sent'),
    ),
  );

  /// A modal's request: said and read again once done; its failure is the
  /// modal's to show.
  Future<void> _sent(Future<Object?> f, String done) async {
    await f;
    if (mounted) showTkToast(context, done);
    await _load();
  }
}

/// Paid outside Taskiem: the amount and how; its own record, the supplier told.
class _Declare extends StatefulWidget {
  const _Declare({required this.supplier, required this.onSave, this.already = 0});
  final String supplier;

  /// What was said paid before, in kobo: this is added to it.
  final int already;
  final Future<void> Function(int kobo, String how) onSave;

  @override
  State<_Declare> createState() => _DeclareState();
}

class _DeclareState extends State<_Declare> with TkSending {
  final _amount = TextEditingController();
  String _how = 'transfer';

  @override
  void dispose() {
    _amount.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    title: 'Paid outside Taskiem',
    action: 'Record it',
    onAction: busy ? null : () => sending(() => widget.onSave(nairaKobo(_amount.text) ?? 0, _how)),
    children: [
      TkSheetWords('Your own record, and ${widget.supplier} is told. It counts as paid when their Taskiem matches the money.'),
      if (widget.already > 0) TkSheetWords('You already said you paid ${naira(widget.already)}. This is added to it, and cannot be taken back.'),
      tkOnLine(TkKitField(
        label: 'Amount',
        child: TkTextBox(controller: _amount, money: true, figure: 31, prefix: '₦', hint: '25,000', max: 20),
      )),
      // To the edge, so its three fit a line.
      Padding(padding: const EdgeInsets.only(left: 4), child: TkKitField(
        label: 'How',
        field: false,
        child: TkChoiceChips<String>(
          label: 'How you paid',
          chips: const [('transfer', 'By transfer'), ('cash', 'In cash'), ('other', 'Another way')],
          on: _how,
          onPick: (v) => setState(() => _how = v),
        ),
      )),
      if (error != null) TkErrorBox(error!),
    ],
  );
}

/// Query this bill: what is wrong; the supplier told.
class _Query extends StatefulWidget {
  const _Query({required this.supplier, required this.onSend});
  final String supplier;
  final Future<void> Function(String reason) onSend;

  @override
  State<_Query> createState() => _QueryState();
}

class _QueryState extends State<_Query> with TkSending {
  final _reason = TextEditingController();

  @override
  void initState() {
    super.initState();
    _reason.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    title: 'Query this bill',
    action: 'Send the query',
    onAction: busy || _reason.text.trim().isEmpty ? null : () => sending(() => widget.onSend(_reason.text.trim())),
    children: [
      TkSheetWords('${widget.supplier} is told why. Until they settle it, the bill is not paid from Taskiem.'),
      tkOnLine(TkKitField(
        label: 'What is wrong',
        child: TkTextBox(controller: _reason, lines: 3, max: 500),
      )),
      if (error != null) TkErrorBox(error!),
    ],
  );
}
