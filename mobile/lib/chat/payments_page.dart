// Payments (P1; docs/spec/chat-pay-people.md): the payments to people,
// the newest first (GET /v1/payments), filtered by what became of them;
// one opens as a sheet, with Pay and Cancel while it is not sent yet. The
// chat's Pay topic opens it (its page /payments), and a link to one
// payment (/payments/<id>, which Taskiem sends in the chat) opens that
// payment over it. For an owner, what each role may pay without their OK
// (GET /v1/pay-limits, PUT /v1/pay-limits/{role}). Pay several people
// (P3) starts here, and the batches paid together are listed, the newest
// paid the same again in one tap (copy_of).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords, nairaText;
import '../kit/list.dart' show TkEmpty;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart' show TkInWords, TkOpen;
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkSending, TkWrong, showTkOpenSheet;
import '../kit/open_pages.dart' show TkShowMore;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/open_stock.dart' show TkFieldNote, TkTwoFields;
import '../kit/page.dart';
import '../kit/polling.dart';
import '../kit/sheet.dart';
import 'approve.dart' show TkTextBox;
import 'deal.dart' show dealKobo;
import 'give_task.dart' show roleWords;
import 'invoices_page.dart' show shortDay;
import 'pay_many.dart';
import 'pay_sheet.dart';
import 'payroll_page.dart' show maySeePayroll, openPayroll;
import 'saved_smart.dart' show PartChange;
import 'team_pages.dart' show staffRoles;
import 'words.dart' show naira;

/// The filters: what became of them.
const paymentFilters = [('', 'All'), ('prepared', 'Not sent yet'), ('waiting_ok', 'Waiting for an OK'), ('paid', 'Paid'), ('failed', 'Not paid')];

/// A role's limit in words: "₦50,000 a payment · ₦200,000 a day", or
/// that nothing goes without the owner's OK.
String payLimitWords(PayLimit? l) {
  final one = l?.oneKobo ?? 0, day = l?.dayKobo ?? 0;
  if (one == 0 && day == 0) return 'Nothing without your OK';
  return '${naira(one)} a payment · ${naira(day)} a day';
}

/// Opens one payment by its id over [context], as a link does; true once
/// it was read. [onChanged]: the payment prepared again to another
/// account of its Smarto (Change), in its place, with its card's words.
Future<Payment?> openPayment(BuildContext context, Auth auth, String id, {ValueChanged<PartChange>? onChanged}) async {
  final Payment p;
  try {
    p = (await auth.api.getPayment(id: id)).payment;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return null;
  }
  if (!context.mounted) return null;
  return openPay<Payment>(context, (_) => PaymentSheet(auth: auth, payment: p, onChanged: onChanged));
}

class SentPaymentsPage extends StatefulWidget {
  const SentPaymentsPage({super.key, required this.auth, this.open, this.openBatch, this.backLabel = 'Back', this.follow = true});
  final Auth auth;

  /// A payment to open over the list once it shows (a link's).
  final String? open;

  /// A batch to open over the list once it shows (the link the chat sends
  /// for a list pasted there, /payments/batches/{id}).
  final String? openBatch;
  final String backLabel;
  final bool follow;

  @override
  State<SentPaymentsPage> createState() => _SentPaymentsPageState();
}

class _SentPaymentsPageState extends State<SentPaymentsPage> with Polling {
  List<Payment>? _list;
  String _filter = '';
  // The latest reading: one asked for before (another filter's) that
  // answers late is not shown over it.
  int _asked = 0;
  // Show more: how many are wanted, whether there are more.
  int _want = 1;
  bool _more = false;
  bool _paging = false;
  String? _error;
  List<PayLimit>? _limits;
  String? _limitsError;
  List<String> _roles = const [];
  bool _rolesRead = false;
  List<PaymentBatch> _batches = const [];
  bool _copying = false;

  Auth get _auth => widget.auth;

  bool get _owner => (_auth.me?.roles as List?)?.contains('owner') ?? false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
    if (widget.follow) startPolling(const Duration(seconds: 30), _load);
    if (_owner) unawaited(_loadLimits());
    final id = widget.open;
    if (id != null && id.isNotEmpty) {
      WidgetsBinding.instance.addPostFrameCallback((_) async {
        if (!mounted) return;
        await openPayment(context, _auth, id);
        await _load();
      });
    }
    final batch = widget.openBatch;
    if (batch != null && batch.isNotEmpty) {
      WidgetsBinding.instance.addPostFrameCallback((_) async {
        if (!mounted) return;
        await _openBatchId(batch);
      });
    }
  }

  Future<void> _load() async {
    final asked = ++_asked;
    try {
      final status = _filter.isEmpty ? null : _filter;
      final first = await _auth.api.listPayments(status: status);
      final rows = [...first.payments];
      final seen = {for (final p in rows) p.id};
      var next = first.nextOffset;
      while (next != null && rows.length < _want) {
        final r = await _auth.api.listPayments(status: status, offset: '$next');
        rows.addAll(r.payments.where((p) => seen.add(p.id)));
        next = r.nextOffset;
      }
      if (!mounted || asked != _asked) return;
      setState(() => (_list = rows, _more = next != null, _error = null));
    } on Object catch (e) {
      if (!mounted || asked != _asked) return;
      setState(() => _error = errorWords(e));
    }
    try {
      final r = await _auth.api.listPaymentBatches();
      if (mounted) setState(() => _batches = r.batches.where((b) => b.status != 'cancelled').take(10).toList());
    } on Object {
      // The payments show without them.
    }
  }

  Future<void> _showMore() async {
    if (_paging) return;
    setState(() => (_paging = true, _want = (_list?.length ?? 0) + 1));
    await _load();
    if (mounted) setState(() => _paging = false);
  }

  Future<void> _payMany() async {
    await openPayMany(context, _auth);
    await _load();
  }

  /// A batch opened: read whole (the list carries its counts alone).
  Future<void> _openBatch(PaymentBatch b) => _openBatchId(b.id);

  /// The batch [id], read whole and opened over the list.
  Future<void> _openBatchId(String id) async {
    try {
      final whole = (await _auth.api.getPaymentBatch(id: id)).batch;
      if (!mounted) return;
      await showTkOpenSheet<PaymentBatch>(context, (_) => BatchSheet(auth: _auth, batch: whole, follow: widget.follow));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    await _load();
  }

  /// The same as last time: [b]'s rows prepared again, to check and pay.
  Future<void> _same(PaymentBatch b) async {
    setState(() => _copying = true);
    try {
      final fresh = (await _auth.api.createPaymentBatch(body: CreatePaymentBatchRequest(copyOf: b.id, from: 'tools'))).batch;
      if (!mounted) return;
      final held = [for (final h in fresh.held ?? const <PaymentBatchHeldItem>[]) (who: h.payee ?? 'Someone', problem: h.problem ?? '')];
      await showTkOpenSheet<PaymentBatch>(context, (_) => BatchSheet(auth: _auth, batch: fresh, fresh: true, held: held, follow: widget.follow));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _copying = false);
    }
    await _load();
  }

  Widget _batchRow(PaymentBatch b) {
    final s = batchStatus(b);
    final when = shortDay(b.createdAt.toUtc().add(const Duration(hours: 1)).toIso8601String());
    // Its people, those refused too; how much, only when some of it went.
    final people = peopleWords(b.count + batchRefused(b));
    final name = b.title.isEmpty ? people : b.title;
    return TkListRow(
      title: name,
      icon: 'b-people',
      sub: '$people · $when',
      subLines: 1,
      titleLines: 2,
      amountKobo: b.count == 0 ? null : b.totalKobo,
      status: s.words,
      statusTone: s.tone,
      waiting: b.status == 'prepared' || b.waiting > 0,
      semanticsLabel: '$name: $people, ${b.count == 0 ? '' : '${naira(b.totalKobo)}, '}${s.words}. Open',
      onTap: () => unawaited(_openBatch(b)),
    );
  }

  Future<void> _loadLimits() async {
    try {
      final r = await _auth.api.getPayLimits();
      if (mounted) setState(() => (_limits = r.limits, _limitsError = null));
    } on Object catch (e) {
      // Not read is not "nothing without your OK".
      if (mounted) setState(() => _limitsError = errorWords(e));
    }
    try {
      final r = await _auth.transport.send('GET', '/v1/roles');
      // Those that may pay people: a limit on another role does nothing.
      final names = [for (final x in ((r as Map)['roles'] as List? ?? const [])) if (x is Map && x['name'] is String && (x['permissions'] is! List || (x['permissions'] as List).contains('money.pay'))) x['name'] as String];
      if (mounted) setState(() => (_roles = names, _rolesRead = true));
    } on Object {
      // The staff roles Taskiem starts with, below.
    }
  }

  /// Every role that may pay but the owner's; not read, those with a limit
  /// and the staff roles Taskiem starts with.
  List<String> get _limitRoles {
    final out = <String>[...(_roles.isEmpty && !_rolesRead ? [for (final r in staffRoles) r.$1] : _roles)];
    // A limit left on a role that may not pay does nothing: not shown.
    for (final l in _rolesRead ? const <PayLimit>[] : _limits ?? const <PayLimit>[]) {
      if (l.role != null && !out.contains(l.role)) out.add(l.role!);
    }
    return out.where((r) => r != 'owner').toList();
  }

  void _pick(String f) {
    setState(() => (_filter = f, _list = null, _error = null, _want = 1, _more = false));
    unawaited(_load());
  }

  Future<void> _open(Payment p) async {
    await openPay<Payment>(context, (_) => PaymentSheet(auth: _auth, payment: p));
    await _load();
  }

  Future<void> _editLimit(String role) async {
    final had = (_limits ?? const <PayLimit>[]).where((l) => l.role == role).firstOrNull;
    final saved = await showTkOpenSheet<PayLimit>(context, (_) => PayLimitSheet(auth: _auth, role: role, limit: had));
    if (saved == null || !mounted) return;
    showTkToast(context, 'Saved: ${roleWords(role)} may pay ${payLimitWords(saved).toLowerCase()}');
    unawaited(_loadLimits());
  }

  Widget _row(Payment p) {
    final s = paymentState(p);
    final when = shortDay(p.createdAt.toUtc().add(const Duration(hours: 1)).toIso8601String());
    return TkListRow(
      title: paymentName(p),
      letters: paymentName(p),
      // Premium: the day under the amount, the line one short line.
      sub: '${p.account} · ${purposeWords(p)}',
      subLines: 1,
      // A long name whole, never cut (the review, 22 December 2026).
      titleLines: 2,
      amountKobo: p.amountKobo,
      amountSub: when,
      status: s.words,
      statusTone: s.tone,
      waiting: p.status == 'prepared',
      semanticsLabel: '${paymentName(p)}, ${naira(p.amountKobo)}, ${s.words}. ${purposeWords(p)}, ${p.bankName} ${p.account}.',
      onTap: () => unawaited(_open(p)),
    );
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final list = _list;
    final toConfirm = (list ?? const <Payment>[]).where((p) => p.status == 'prepared').toList();
    final rest = (list ?? const <Payment>[]).where((p) => p.status != 'prepared').toList();
    final last = _batches.where((b) => b.status == 'sent' && b.count > 0).firstOrNull;
    return TkPageScreen(
      title: 'Payments',
      titleSize: 30,
      backLabel: widget.backLabel,
      description: 'Money you sent to people from your payments account: each checked with the bank and confirmed with your passkey, or your PIN or fingerprint for small amounts. '
          'One over a person’s limit, or to an account changed since it was last paid, waits for the owner’s OK in Approvals.',
      onRefresh: _load,
      under: TkChips<String>(chips: [for (final f in paymentFilters) (f.$1, f.$2)], on: _filter, onPick: _pick),
      children: [
        if (_error != null) list == null ? TkNotLoaded('Payments did not load', why: _error!, onTry: _load) : TkWrong('Payments did not load: ${_error!}'),
        if (list == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading the payments…'),
        if (list != null && list.isEmpty)
          TkEmpty(
            mark: 'b-cash',
            ring: true,
            title: _filter.isEmpty ? 'No payments yet' : 'None here',
            line: _filter.isEmpty ? 'Pay someone from the chat: say “pay”, or open Pay in Tools.' : 'Payments that are ${paymentFilters.firstWhere((f) => f.$1 == _filter).$2.toLowerCase()} show here.',
          ),
        if (toConfirm.isNotEmpty) TkSection(title: 'Not sent yet', count: toConfirm.length, children: [for (final p in toConfirm) _row(p)]),
        if (_batches.isNotEmpty)
          TkSection(
            title: 'Paid together',
            trailing: last == null
                ? null
                : TkInWords(
                    label: _copying ? 'Preparing…' : 'Same as last time',
                    size: 15,
                    semantics: 'Same as last time: ${last.title.isEmpty ? peopleWords(last.count) : last.title}, ${naira(last.totalKobo)}',
                    onTap: _copying ? null : () => unawaited(_same(last)),
                  ),
            children: [for (final b in _batches) _batchRow(b)],
          ),
        // Sent, only when they were: some may wait for an OK, or not have gone.
        if (rest.isNotEmpty)
          TkSection(
            title: _filter.isNotEmpty
                ? paymentFilters.firstWhere((f) => f.$1 == _filter).$2
                : rest.any((p) => const {'waiting_ok', 'failed', 'rejected', 'cancelled'}.contains(p.status))
                ? (toConfirm.isEmpty && _batches.isEmpty ? null : 'Other payments')
                : 'Sent', children: [for (final p in rest) _row(p)]),
        if (list != null && _more) TkShowMore(label: _paging ? 'Loading…' : 'Show more', semantics: 'Show more payments', onTap: _paging ? null : _showMore),
        // Once the list is known, so nothing under a finger moves; not under
        // a list narrowed to one kind, which is looked at for itself.
        if (_filter.isEmpty && (list != null || _error != null))
          TkSection(
            title: 'Pay together',
            children: [
              TkListRow(title: 'Pay several people', sub: 'Pick or paste a list; one passkey', subLines: 2, icon: 'b-people', trailing: const TkGoes(), onTap: () => unawaited(_payMany())),
              if (maySeePayroll(_auth))
                TkListRow(
                  title: 'Payroll',
                  sub: 'Salaries, paid through Payrolla',
                  subLines: 2,
                  icon: 'b-calendar',
                  trailing: const TkGoes(),
                  onTap: () => unawaited(openPayroll(context, _auth, backLabel: 'Back to Payments')),
                ),
            ],
          ),
        if (_owner && _limits == null && _limitsError != null && _filter.isEmpty) TkNotLoaded('What others may pay did not load', why: _limitsError!, onTry: _loadLimits),
        if (_owner && _limits != null && _filter.isEmpty)
          TkSection(
            title: 'What others may pay',
            // No role that may pay: what to do, as the web says it.
            lead: _limitRoles.isEmpty
                ? const TkQuiet('Only owners may pay. To let a role pay, make one on the web under Members & keys and tick “Pay people”. Then set its limit here.')
                : null,
            children: [
              for (final role in _limitRoles)
                TkListRow(
                  title: roleWords(role),
                  sub: payLimitWords((_limits ?? const <PayLimit>[]).where((l) => l.role == role).firstOrNull),
                  subLines: 2,
                  icon: 'b-lock',
                  trailing: const TkGoes(),
                  semanticsLabel: '${roleWords(role)}: ${payLimitWords((_limits ?? const <PayLimit>[]).where((l) => l.role == role).firstOrNull)}. Change',
                  onTap: () => unawaited(_editLimit(role)),
                ),
            ],
          ),
      ],
    );
  }
}

/// A role's limit (the owner's alone): one payment at most, and a day's
/// total; ₦0 is nothing without the owner's OK.
class PayLimitSheet extends StatefulWidget {
  const PayLimitSheet({super.key, required this.auth, required this.role, this.limit});
  final Auth auth;
  final String role;
  final PayLimit? limit;

  @override
  State<PayLimitSheet> createState() => _PayLimitSheetState();
}

class _PayLimitSheetState extends State<PayLimitSheet> with TkSending {
  late final _one = TextEditingController(text: nairaText(widget.limit?.oneKobo ?? 0));
  late final _day = TextEditingController(text: nairaText(widget.limit?.dayKobo ?? 0));

  @override
  void initState() {
    super.initState();
    _one.addListener(() => setState(() {}));
    _day.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _one.dispose();
    _day.dispose();
    super.dispose();
  }

  int? _kobo(TextEditingController c) => c.text.trim().isEmpty ? 0 : dealKobo(c.text);

  String? get _problem {
    final one = _kobo(_one), day = _kobo(_day);
    if (one == null || day == null) return 'Type an amount, like 50,000 or 50k.';
    if (day > 0 && one > day) return 'One payment is no more than a day’s total.';
    if (day == 0 && one > 0) return 'Give a day’s total too.';
    return null;
  }

  Future<void> _save() => sending(() => widget.auth.api.putPayLimit(role: widget.role, body: PayLimit(oneKobo: _kobo(_one), dayKobo: _kobo(_day))));

  @override
  Widget build(BuildContext context) {
    final problem = _problem;
    return TkFormSheet(
      title: 'What they may pay',
      crumb: roleWords(widget.role),
      fit: true,
      action: busy ? 'Saving…' : 'Save',
      onAction: busy || problem != null ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      wrong: error,
      children: [
        TkFormGroup(
          children: [
            TkTwoFields(
              TkKitField(label: 'One payment, at most', child: TkTextBox(controller: _one, money: true, prefix: '₦')),
              TkKitField(label: 'A day’s total, at most', child: TkTextBox(controller: _day, money: true, prefix: '₦')),
            ),
            const TkFieldNote('Over either, a payment waits for your OK. ₦0: nothing goes without it.'),
          ],
        ),
        if (problem != null) TkWrong(problem),
      ],
    );
  }
}
