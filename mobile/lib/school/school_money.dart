// Money at the school (docs/schools.md §8, §9; web SchoolPayments.tsx,
// SchoolReceipts.tsx, Approvals.tsx): cash at the desk (a second person
// at or above the owner's amount), payments and discounts waiting or
// decided, receipts with their PDF, and deciding a request.

import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/passkey.dart' show PasskeyCancelled;
import '../chat/approve.dart' show TkTextBox;
import '../chat/attachments.dart' show handOffFile;
import '../chat/words.dart' show naira;
import '../kit/open.dart';
import '../chat/thread.dart' show ChatHeadBar;
import '../theme/theme.dart';
import '../kit/forms.dart' show errorWords, nairaKobo;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading, TkSearchBox;
import '../kit/icon.dart';
import '../kit/look.dart';
import '../chat/groups.dart' show pickOneOf;
import '../chat/product_form.dart' show SaveKey;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/open_money.dart';
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField, TkLines, TkPickBox, TkSheet, TkGhostButton, TkCta, TkSavedTick;
import '../theme/look.dart';
import '../chat/words.dart' show CardTone;
import 'school_tab.dart' show pushSchool, said;
import 'school_words.dart';
import 'students_page.dart' show StudentPage;

// --- Record a payment at the desk ---

class CashSheet extends StatefulWidget {
  const CashSheet({super.key, required this.auth, required this.student, this.balance = 0, this.now});
  final Auth auth;
  final Map<String, dynamic> student;
  final int balance;
  final DateTime Function()? now;

  @override
  State<CashSheet> createState() => _CashSheetState();
}

class _CashSheetState extends State<CashSheet> with TkSending {
  final _amount = TextEditingController();
  final _note = TextEditingController();
  String _how = 'cash';
  int _daysAgo = 0;
  int? _threshold;
  final _key = SaveKey();

  /// The key of a try whose answer never came: the money may be recorded.
  /// The next try goes with it, even corrected, so the server says what was
  /// recorded and never records a second one.
  String? _unsure;

  @override
  void initState() {
    super.initState();
    _amount.addListener(() => setState(() {}));
    widget.auth.transport.send('GET', '/v1/settings/schools').then((r) {
      final n = mapOf(r)?['cash_threshold_naira'];
      if (mounted && n is num) setState(() => _threshold = n.toInt() * 100);
    }, onError: (Object _) {});
  }

  @override
  void dispose() {
    _amount.dispose();
    _note.dispose();
    super.dispose();
  }

  DateTime get _today => (widget.now ?? DateTime.now)();

  Future<void> _post() async {
    final k = nairaKobo(_amount.text);
    if (k == null || k <= 0) return;
    final body = {
      'student': str(widget.student['id']),
      'amount_kobo': k,
      'how': _how,
      'date': dayKey(_today.subtract(Duration(days: _daysAgo))),
      if (_note.text.trim().isNotEmpty) 'note': _note.text.trim(),
    };
    await sending(() async {
      final key = _unsure ?? _key.of(body);
      final Map<String, dynamic>? r;
      try {
        r = mapOf(await widget.auth.transport.send('POST', '$schoolApi/payments', body: body, headers: {'Idempotency-Key': key}));
      } on Object catch (e) {
        if (e is! ApiError || e.status >= 500) _unsure = key;
        if (e is ApiError && e.status == 409) _unsure = null;
        rethrow;
      }
      if (str(r?['code']) == 'needs_approval') return 'Sent for a second person to approve';
      // What the server posted, not what was typed.
      return 'Posted ${naira(kobo(mapOf(r?['posting'])?['amount_kobo'] ?? k))}; the receipt goes to the family';
    });
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final k = nairaKobo(_amount.text) ?? 0;
    final waits = _threshold != null && k >= _threshold!;
    return TkFormSheet(
      fit: true,
      title: 'Record a payment',
      crumb: '${nameOr(widget.student)} · ${str(widget.student['admission_number'])}',
      wrong: error,
      action: busy ? 'Posting…' : 'Post the payment',
      onAction: busy || k <= 0 ? null : _post,
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'How much?',
              hint: widget.balance > 0 ? '${naira(widget.balance)} still to pay' : null,
              child: TkTextBox(controller: _amount, money: true, prefix: '₦', hint: '0', figure: 31),
            ),
            TkKitField(label: 'How it was paid', field: false, child: TkChoiceChips<String>(label: 'How it was paid', chips: deskWays, on: _how, onPick: (v) => setState(() => _how = v))),
            // The day: yesterday for money counted late.
            TkKitField(
              label: 'Paid',
              field: false,
              child: TkPickBox(
                label: 'Paid',
                shown: _daysAgo == 0 ? 'Today' : 'Yesterday',
                onTap: () async {
                  final v = await pickOneOf(context, open: true, title: 'Paid', value: '$_daysAgo', choices: const [('0', 'Today', ''), ('1', 'Yesterday', '')]);
                  if (v != null && mounted) setState(() => _daysAgo = int.parse(v));
                },
              ),
            ),
            TkKitField(label: 'Note (optional)', child: TkTextBox(controller: _note, max: 200)),
          ],
        ),
        if (waits)
          TkCallout(
            leading: TkIcon('b-person', size: 26, stroke: 1.7, color: look.orangeInk),
            title: 'A second person approves this',
            sub: 'Cash at or above ${naira(_threshold!)} waits for an owner; then it counts and the receipt goes out.',
            color: look.orange,
          ),
      ],
    );
  }
}

// --- Payments and cash ---

/// The most the server gives of payments or receipts, the latest first.
const _most = 500;

String _kindWords(String k) => const {
  'cash_posting': 'Cash',
  'cash_match': 'Cash matched',
  'discount': 'Discount',
  'discount_amendment': 'Discount on a sent invoice',
  'term_invoice': 'Term invoice',
}[k] ?? k;

class PaymentsPage extends StatelessWidget {
  const PaymentsPage({super.key, required this.auth, this.status = ''});
  final Auth auth;
  final String status;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _PaymentsPageOpen(this));
}

class _PaymentsPageOpen extends StatefulWidget {
  const _PaymentsPageOpen(this.page);
  final PaymentsPage page;

  @override
  State<_PaymentsPageOpen> createState() => _PaymentsPageState();
}

class _PaymentsPageState extends State<_PaymentsPageOpen> {
  PaymentsPage get _page => widget.page;
  late String _status = _page.status;
  List<Map<String, dynamic>>? _rows;
  String? _error;

  /// The last time it was read: an answer to one before is dropped.
  int _asked = 0;

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final n = ++_asked;
    try {
      final r = mapOf(await _auth.transport.send('GET', '$schoolApi/payments', query: {if (_status.isNotEmpty) 'status': _status, 'limit': '$_most', if (_auth.mayReveal) 'reveal': 'true'}));
      if (mounted && n == _asked) setState(() => (_rows = maps(r?['postings']), _error = null));
    } on Object catch (e) {
      if (mounted && n == _asked) setState(() => _error = errorWords(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _rows;
    return TkPageScreen(
      title: 'Payments and cash',
      backLabel: 'Back to School',
      onRefresh: _load,
      description: 'Cash posted at the desk and discounts given; those at or above the owner’s amount wait for a second person.',
      under: TkChips<String>(
        label: 'Show',
        chips: const [('', 'All'), ('pending', 'Waiting'), ('posted', 'Posted'), ('declined', 'Declined')],
        on: _status,
        onPick: (v) {
          setState(() => (_status = v, _rows = null));
          _load();
        },
      ),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (rows == null && _error == null) const TkLoading(rows: 4, label: 'Loading payments…'),
        if (rows != null)
          TkSection(
            empty: _status == 'pending' ? 'Nothing waiting for a second person.' : 'No payments here yet.',
            children: [for (final p in rows) _posting(p)],
          ),
        if (rows != null && rows.length >= _most) const TkQuiet('These are the latest $_most.'),
      ],
    );
  }

  Widget _posting(Map<String, dynamic> p) {
    final st = str(p['status']);
    final d = mapOf(p['details']) ?? const {};
    final how = str(d['how']);
    final kind = str(p['kind']);
    final what = [
      [
        // Cash at the desk may be a transfer or a POS slip: what it was.
        kind == 'cash_posting' && how.isNotEmpty ? deskWay(how) : _kindWords(kind),
        if (str(d['kind']).isNotEmpty) str(d['kind']).replaceAll('_', ' '),
        if (kind != 'cash_posting' && how.isNotEmpty) deskWay(how).toLowerCase(),
      ].join(', '),
      str(p['class']),
      str(p['invoice_number']),
    ].where((x) => x.isNotEmpty).join(' · ');
    final reason = str(d['reason']);
    final lines = [
      what,
      if (reason.isNotEmpty && reason != str(d['kind']).replaceAll('_', ' ')) reason,
      'By ${_asker(p)}, ${dayWords(str(p['requested_at']), weekday: false)} ${lagosClock(str(p['requested_at']))}',
      if (st == 'declined' && str(p['decision_reason']).isNotEmpty) 'Declined: ${str(p['decision_reason'])}',
      if (st == 'posted' && str(p['decided_email']).isNotEmpty) 'Approved by ${str(p['decided_email'])}',
    ];
    final canDecide = st == 'pending' && _auth.schoolApprove && p['yours'] != true;
    return TkListRow(
      title: nameOr(p),
      // Who asked, when and who decided: a line each, none cut.
      sub: lines.join('\n'),
      subLines: 8,
      letters: nameOr(p),
      amountKobo: kobo(p['amount_kobo']),
      status: st == 'pending' ? 'Waiting' : (st == 'posted' ? 'Posted' : 'Declined'),
      statusTone: st == 'pending' ? CardTone.warn : (st == 'posted' ? CardTone.plain : CardTone.danger),
      onTap: canDecide
          ? () async {
              final done = await showTkOpenSheet<bool>(context, (_) => SchoolApproveSheet(auth: _auth, request: p));
              if (done == true) await _load();
            }
          : (str(p['student_id']).isEmpty ? null : () => pushSchool<void>(context, StudentPage(auth: _auth, id: str(p['student_id'])))),
    );
  }
}

// --- Deciding a request ---

class SchoolApproveSheet extends StatefulWidget {
  const SchoolApproveSheet({super.key, required this.auth, required this.request, this.declining = false});
  final Auth auth;
  final Map<String, dynamic> request;

  /// Opened by Decline (a chat card's): the reason asked for at once.
  final bool declining;

  @override
  State<SchoolApproveSheet> createState() => _SchoolApproveSheetState();
}

class _SchoolApproveSheetState extends State<SchoolApproveSheet> with TkSending {
  final _reason = TextEditingController();
  late bool _declining = widget.declining;
  bool _saved = false;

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

  Future<void> _decide(String decision) async {
    if (busy) return;
    setState(() => (busy = true, error = null));
    final route = ModalRoute.of(context);
    try {
      // Put away while it goes: who opened it still hears what came of it.
      final done = await keeping(_send({'decision': decision, if (decision == 'declined') 'reason': _reason.text.trim()}));
      if (!mounted) return;
      setState(() => done ? _saved = true : busy = false);
      if (!done) return;
      await Future<void>.delayed(const Duration(milliseconds: 900));
      if (mounted && (route?.isCurrent ?? true)) Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) setState(() => (error = errorWords(e), busy = false));
    }
  }

  /// False: the passkey was put away, and nothing was sent.
  Future<bool> _send(Map<String, String> body) async {
    try {
      await widget.auth.transport.send('POST', '$schoolApi/approvals/${str(widget.request['id'])}', body: body);
      return true;
    } on PasskeyCancelled {
      return false;
    }
  }

  // From a chat's card too, whose page is not in the open look: the sheet
  // brings it.
  @override
  Widget build(BuildContext context) => TkAppLook(child: TkOpen(child: Builder(builder: _sheet)));

  Widget _sheet(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final p = widget.request;
    final d = mapOf(p['details']) ?? const {};
    final kind = str(p['kind']);
    final how = str(d['how']);
    final cash = kind.startsWith('cash');
    final amount = naira(kobo(p['amount_kobo']));
    final name = nameOr(p);
    final who = [if (name != str(p['admission_number'])) str(p['admission_number']), str(p['class'])].where((x) => x.isNotEmpty).join(' · ');
    final what = kind == 'cash_posting' && how.isNotEmpty ? deskWay(how) : _kindWords(kind);
    final rows = <(String, String)>[
      if (str(p['invoice_number']).isNotEmpty) ('Invoice', str(p['invoice_number'])),
      if (str(d['kind']).isNotEmpty) ('Discount', '${str(d['kind']).replaceAll('_', ' ')}${d['percent'] != null ? ' ${kobo(d['percent'])}%' : ''}'),
      if (how.isNotEmpty) ('Paid', '${deskWay(how)}${str(d['date']).isEmpty ? '' : ', ${nearDayWords(str(d['date']))}'}'),
      if (str(d['reason']).isNotEmpty) ('Why', str(d['reason'])),
      (cash ? 'Recorded by' : 'Asked by', _asker(p)),
      if (str(p['requested_at']).isNotEmpty) ('When', '${dayWords(str(p['requested_at']), weekday: false)}, ${lagosClock(str(p['requested_at']))}'),
      if (str(d['note']).isNotEmpty) ('Note', str(d['note'])),
    ];
    void close() => Navigator.of(context).pop();
    return TkSheet(
      title: 'Approve ${_kindWords(kind).toLowerCase()}?',
      head: false,
      fit: true,
      bareFooter: true,
      overlay: _saved ? const TkSavedTick() : null,
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
        children: [
          Stack(
            children: [
              Semantics(
                container: true,
                label: '$what ${cash ? 'from' : 'for'} $name, $amount${who.isEmpty ? '' : ', $who'}',
                excludeSemantics: true,
                child: Container(
                  width: double.infinity,
                  padding: const EdgeInsets.only(top: 14),
                  child: TkReceiptTop(
                    mark: TkFace(tkInitials(name), size: 64, name: name),
                    words: '$what ${cash ? 'from' : 'for'} $name',
                    amount: amount,
                    children: [if (who.isNotEmpty) Text(who, textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: t.muted))],
                  ),
                ),
              ),
              Positioned(top: 0, right: -4, child: ChatHeadBar.iconButton('Close', TkIcon('b-x', size: 24, color: t.muted), close)),
            ],
          ),
          const SizedBox(height: 14),
          const TkOpenLine(dashed: true),
          const SizedBox(height: 7),
          TkLines(rows),
          const SizedBox(height: 10),
          TkCallout(
            leading: TkIcon('b-shield', size: 26, stroke: 1.7, color: look.accent),
            title: 'You are the second person',
            sub: cash
                ? 'Approved, it is counted on ${str(p['invoice_number']).isEmpty ? 'the invoice' : str(p['invoice_number'])} and the receipt goes to the family.'
                : 'Approved, the discount is on the student’s invoice.',
            color: look.accent,
          ),
          if (_declining) ...[
            const SizedBox(height: 12),
            TkFormGroup(children: [TkKitField(label: 'Why decline', hint: 'The person who asked is told.', child: TkTextBox(controller: _reason, max: 300))]),
          ],
        ],
      ),
      footer: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (error != null) Padding(padding: const EdgeInsets.only(bottom: 10), child: TkWrong(error!)),
          if (_declining) ...[
            TkCta(label: 'Decline it', danger: true, onTap: busy || _reason.text.trim().isEmpty ? null : () => _decide('declined')),
            const SizedBox(height: 6),
            TkGhostButton(label: 'Don’t decline', onTap: busy ? null : (widget.declining ? close : () => setState(() => _declining = false))),
          ] else ...[
            TkCta(label: 'Approve $amount', onTap: busy ? null : () => _decide('approved')),
            const SizedBox(height: 6),
            TkGhostButton(label: 'Decline', danger: true, onTap: busy ? null : () => setState(() => _declining = true)),
          ],
        ],
      ),
    );
  }
}

// --- Receipts ---

class ReceiptsPage extends StatelessWidget {
  const ReceiptsPage({super.key, required this.auth, this.number, this.student});
  final Auth auth;
  final String? number;
  final String? student;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _ReceiptsPageOpen(this));
}

class _ReceiptsPageOpen extends StatefulWidget {
  const _ReceiptsPageOpen(this.page);
  final ReceiptsPage page;

  @override
  State<_ReceiptsPageOpen> createState() => _ReceiptsPageState();
}

class _ReceiptsPageState extends State<_ReceiptsPageOpen> {
  ReceiptsPage get _page => widget.page;
  late final _find = TextEditingController(text: _page.number ?? '');
  List<Map<String, dynamic>>? _rows;
  String? _error;

  /// The last time it was read: an answer to one before is dropped.
  int _asked = 0;
  Timer? _typing;
  late String _was = _find.text.trim();

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    _find.addListener(() {
      final q = _find.text.trim();
      if (q == _was) return;
      _was = q;
      _typing?.cancel();
      if (q.isEmpty || q.length >= 3) _typing = Timer(const Duration(milliseconds: 300), _load);
    });
    _load();
  }

  @override
  void dispose() {
    _typing?.cancel();
    _find.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final n = ++_asked;
    try {
      final r = mapOf(await _auth.transport.send('GET', '$schoolApi/receipts', query: {
        if (_find.text.trim().isNotEmpty) 'number': _find.text.trim(),
        if ((_page.student ?? '').isNotEmpty) 'student': _page.student!,
        'limit': '$_most',
        if (_auth.mayReveal) 'reveal': 'true',
      }));
      if (mounted && n == _asked) setState(() => (_rows = maps(r?['receipts']), _error = null));
    } on Object catch (e) {
      if (mounted && n == _asked) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _pdf(Map<String, dynamic> rc) async {
    try {
      final bytes = await _auth.transport.bytes('$schoolApi/receipts/${Uri.encodeComponent(str(rc['id']))}/pdf');
      await handOffFile(Uint8List.fromList(bytes), 'receipt-${str(rc['number'])}.pdf', 'application/pdf', null);
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final rows = _rows;
    return TkPageScreen(
      title: 'Receipts',
      backLabel: _page.student == null ? 'Back to School' : 'Back',
      onRefresh: _load,
      under: _page.student == null ? TkSearchBox(controller: _find, hint: 'Receipt number', margin: const EdgeInsets.fromLTRB(20, 4, 20, 8)) : null,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (rows == null && _error == null) const TkLoading(rows: 3, label: 'Loading receipts…'),
        if (rows != null) TkSection(empty: 'No receipts here yet.', children: [for (final r in rows) _receipt(r)]),
        if (rows != null && rows.length >= _most) TkQuiet('These are the latest $_most.${_page.student == null ? ' Find an older one by its number.' : ''}'),
      ],
    );
  }

  Widget _receipt(Map<String, dynamic> r) {
    final void_ = r['voided'] == true;
    final how = str(r['how']) == 'account' ? 'into their account' : (str(r['how']) == 'pos' ? 'POS' : deskWay(str(r['how'])).toLowerCase());
    final when = '${dayWords(str(r['paid_at']), weekday: false)}, ${lagosClock(str(r['paid_at']))}';
    return TkListRow(
      title: nameOr(r),
      sub: [
        [str(r['number']), str(r['invoice_number'])].where((x) => x.isNotEmpty).join(' · '),
        [
          str(r['class']),
          how,
          if (!void_) kobo(r['balance_after_kobo']) <= 0 ? 'paid in full' : '${naira(kobo(r['balance_after_kobo']))} left',
        ].where((x) => x.isNotEmpty).join(' · '),
        // Voided takes the day's place at the end.
        if (void_) when,
      ].join('\n'),
      subLines: 6,
      letters: nameOr(r),
      amountKobo: kobo(r['amount_kobo']),
      amountStruck: void_,
      amountSub: void_ ? null : when,
      status: void_ ? 'Voided' : null,
      statusTone: CardTone.danger,
      semanticsLabel: 'Receipt ${str(r['number'])}, ${nameOr(r)}, ${naira(kobo(r['amount_kobo']))}${void_ ? ', voided' : ''}: open its PDF',
      onTap: () => _pdf(r),
    );
  }
}

/// Who asked for a request, in words: their email, else how the server
/// names them; never their id.
String _asker(Map<String, dynamic> p) {
  for (final k in ['requested_email', 'requested_by']) {
    final v = str(p[k]);
    if (v.isNotEmpty && !RegExp(r'^[0-9a-f-]{36}$').hasMatch(v)) return v.startsWith('user:') ? 'someone' : v;
  }
  return 'someone';
}
