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
import '../chat/groups.dart' show askSure, pickOneOf;
import '../chat/product_form.dart' show SaveKey, formKey;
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
      return 'Posted ${naira(kobo(mapOf(r?['posting'])?['amount_kobo'] ?? k))} towards their fees';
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
            sub: 'Cash at or above ${naira(_threshold!)} waits for an owner; then it counts.',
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

  /// Whether families are sent receipts by themselves; null from a server
  /// that does not say.
  bool? _receiptsGo;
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
      if (mounted && n == _asked) setState(() => (_rows = maps(r?['postings']), _receiptsGo = r?['receipts_go_out'] as bool?, _error = null));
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
        if (_receiptsGo == false)
          TkCallout(
            leading: TkIcon('b-receipt', size: 26, stroke: 1.7, color: TkLook.of(context).orangeInk),
            title: 'Families are not being sent receipts',
            sub: 'Turn it on on the web, under Templates: “Send the family a receipt for every school fees payment”.',
            subLines: 5,
            color: TkLook.of(context).orange,
          ),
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

  /// Two lines; who recorded it, its invoice, who decided and why are on
  /// the sheet it opens.
  Widget _posting(Map<String, dynamic> p) {
    final st = str(p['status']);
    final why = str(p['decision_reason']);
    final canDecide = st == 'pending' && _auth.schoolApprove && p['yours'] != true;
    return TkListRow(
      title: nameOr(p),
      letters: nameOr(p),
      amountKobo: kobo(p['amount_kobo']),
      two: TkTwoLines(
        state: st == 'pending' ? 'Waiting' : (st == 'posted' ? (_undone(p).isEmpty ? '' : 'Undone') : 'Declined'),
        tone: st == 'pending' ? CardTone.warn : (st == 'posted' ? CardTone.plain : CardTone.danger),
        line: st == 'declined' && why.isNotEmpty ? _upper(why) : [_whatPaid(p), str(p['class'])].where((x) => x.isNotEmpty).join(' · '),
        end: _dayTime(str(p['requested_at'])),
      ),
      onTap: canDecide
          ? () async {
              final done = await showTkOpenSheet<bool>(context, (_) => SchoolApproveSheet(auth: _auth, request: p));
              if (done == true) await _load();
            }
          : () => unawaited(showTkOpenSheet<void>(context, (_) => SchoolPaymentSheet(auth: _auth, request: p))),
    );
  }
}

/// What became of a payment posted at the desk since: undone on its
/// invoice, in whole or part, or taken out of the money; '' when it stands.
String _undone(Map<String, dynamic> p) {
  if (p['taken_out'] == true) return 'Undone, and taken out of the money';
  final n = kobo(p['undone_kobo']);
  if (n <= 0) return '';
  return n >= kobo(p['amount_kobo']) ? 'Undone: it no longer counts towards the fees' : 'Undone: ${naira(n)} of it no longer counts towards the fees';
}

/// What was paid or asked for, in a word or two: cash at the desk may be a
/// transfer or a POS slip.
String _whatPaid(Map<String, dynamic> p) {
  final kind = str(p['kind']);
  final how = str(mapOf(p['details'])?['how']);
  return kind == 'cash_posting' && how.isNotEmpty ? deskWay(how) : _kindWords(kind);
}

/// "17 Nov 15:40", at a row's end; the day alone when only the day was given
/// (kept as its midnight).
String _dayTime(String at) {
  if (at.isEmpty) return '';
  final t = DateTime.tryParse(at);
  final day = dayWords(at, weekday: false);
  return t != null && t.millisecondsSinceEpoch % Duration.millisecondsPerDay == 0 ? day : '$day ${lagosClock(at)}';
}

String _upper(String s) => s.isEmpty ? s : '${s[0].toUpperCase()}${s.substring(1)}';

/// All that is known of a request, a line each: what it is for, who asked
/// and when, then, once decided, who decided, when and why.
List<(String, String)> _paymentFacts(Map<String, dynamic> p) {
  final d = mapOf(p['details']) ?? const {};
  final how = str(d['how']);
  final st = str(p['status']);
  final numbers = {for (final x in maps(mapOf(p['result'])?['parts'])) if (str(x['receipt_number']).isNotEmpty) str(x['receipt_number'])};
  final by = [str(p['decided_email']), str(p['decided_by'])].where((v) => v.isNotEmpty && !v.startsWith('user:') && !RegExp(r'^[0-9a-f-]{36}$').hasMatch(v)).firstOrNull ?? '';
  final said = st == 'declined' ? 'Declined' : 'Approved';
  return [
    if (str(p['invoice_number']).isNotEmpty) ('Invoice', str(p['invoice_number'])),
    if (numbers.isNotEmpty) (numbers.length == 1 ? 'Receipt' : 'Receipts', numbers.join(', ')),
    if (str(d['kind']).isNotEmpty) ('Discount', '${str(d['kind']) == 'other' ? 'other reason' : str(d['kind']).replaceAll('_', ' ')}${d['percent'] != null ? ' ${kobo(d['percent'])}%' : ''}'),
    if (how.isNotEmpty) ('Paid', '${deskWay(how)}${str(d['date']).isEmpty ? '' : ', ${nearDayWords(str(d['date']))}'}'),
    if (str(d['reason']).isNotEmpty) ('Why', str(d['reason'])),
    (str(p['kind']).startsWith('cash') ? 'Recorded by' : 'Asked by', _asker(p)),
    if (str(p['requested_at']).isNotEmpty) ('When', '${dayWords(str(p['requested_at']), weekday: false)}, ${lagosClock(str(p['requested_at']))}'),
    if (str(d['note']).isNotEmpty) ('Note', str(d['note'])),
    if (st != 'pending' && by.isNotEmpty) ('$said by', by),
    if (st != 'pending' && str(p['decided_at']).isNotEmpty) (said, '${dayWords(str(p['decided_at']), weekday: false)}, ${lagosClock(str(p['decided_at']))}'),
    if (st == 'declined' && str(p['decision_reason']).isNotEmpty) ('Why declined', str(p['decision_reason'])),
  ];
}

/// The top of a request's sheet: whose, how much, and their class.
class _PaymentTop extends StatelessWidget {
  const _PaymentTop({required this.request});
  final Map<String, dynamic> request;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final p = request;
    final cash = str(p['kind']).startsWith('cash');
    final amount = naira(kobo(p['amount_kobo']));
    final name = nameOr(p);
    final who = [if (name != str(p['admission_number'])) str(p['admission_number']), str(p['class'])].where((x) => x.isNotEmpty).join(' · ');
    final words = '${_whatPaid(p)} ${cash ? 'from' : 'for'} $name';
    return Stack(
      children: [
        Semantics(
          container: true,
          label: '$words, $amount${who.isEmpty ? '' : ', $who'}',
          excludeSemantics: true,
          child: Container(
            width: double.infinity,
            padding: const EdgeInsets.only(top: 14),
            child: TkReceiptTop(
              mark: TkFace(tkInitials(name), size: 64, name: name),
              words: words,
              amount: amount,
              children: [if (who.isNotEmpty) Text(who, textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: t.muted))],
            ),
          ),
        ),
        Positioned(top: 0, right: -4, child: ChatHeadBar.iconButton('Close', TkIcon('b-x', size: 24, color: t.muted), () => Navigator.of(context).pop())),
      ],
    );
  }
}

// --- One payment, as it stands ---

/// A payment or a discount decided, or waiting for someone else: how it
/// stands and all that is known of it; the student's page from here.
class SchoolPaymentSheet extends StatelessWidget {
  const SchoolPaymentSheet({super.key, required this.auth, required this.request});
  final Auth auth;
  final Map<String, dynamic> request;

  @override
  Widget build(BuildContext context) => TkAppLook(child: TkOpen(child: Builder(builder: _sheet)));

  Widget _sheet(BuildContext context) {
    final look = TkLook.of(context);
    final p = request;
    final st = str(p['status']);
    final student = str(p['student_id']);
    final (state, ink) = switch (st) {
      'pending' => ('Waiting for ${str(p['approver']).isEmpty ? 'a second person' : str(p['approver'])}', look.orangeInk),
      'declined' => ('Declined', look.redInk),
      _ when _undone(p).isNotEmpty => (_undone(p), look.orangeInk),
      _ => ('Posted', look.accent),
    };
    return TkSheet(
      title: '${_whatPaid(p)}, ${nameOr(p)}',
      head: false,
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 20),
        children: [
          _PaymentTop(request: p),
          const SizedBox(height: 4),
          Text(state, textAlign: TextAlign.center, style: tkText(size: 15, weight: 600, lineHeight: 1.4, color: ink)),
          const SizedBox(height: 14),
          const TkOpenLine(dashed: true),
          const SizedBox(height: 7),
          TkLines(_paymentFacts(p)),
          if (student.isNotEmpty) ...[
            const SizedBox(height: 8),
            Center(
              child: TkInWords(
                label: 'Open the student’s page',
                semantics: 'Open ${nameOr(p)}’s page',
                size: 15,
                onTap: () {
                  final nav = Navigator.of(context);
                  nav.pop();
                  unawaited(pushSchool<void>(nav.context, StudentPage(auth: auth, id: student)));
                },
              ),
            ),
          ],
        ],
      ),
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
    final look = TkLook.of(context);
    final p = widget.request;
    final kind = str(p['kind']);
    final cash = kind.startsWith('cash');
    final amount = naira(kobo(p['amount_kobo']));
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
          _PaymentTop(request: p),
          const SizedBox(height: 14),
          const TkOpenLine(dashed: true),
          const SizedBox(height: 7),
          TkLines(_paymentFacts(p)),
          const SizedBox(height: 10),
          TkCallout(
            leading: TkIcon('b-shield', size: 26, stroke: 1.7, color: look.accent),
            title: 'You are the second person',
            sub: cash
                ? 'Approved, it is counted on ${str(p['invoice_number']).isEmpty ? 'the invoice' : str(p['invoice_number'])} and its receipt is made.'
                : str(p['sent_invoice']).isNotEmpty
                ? 'Invoice ${str(p['sent_invoice'])} was sent already and does not change: the discount counts from their next invoice. To take it off this one too, open the invoice and choose Amend.'
                : kind == 'discount'
                ? 'Approved, it comes off this term’s invoice if that is still a draft, and off each one made after.'
                : kind == 'term_invoice'
                ? 'Approved, the student’s term invoice is made with its discount${mapOf(p['details'])?['send'] == true ? ', and sent to the family' : ', as a draft'}.'
                : 'Approved, the invoice changes.',
            subLines: 6,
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

  /// The key of a sending whose answer has not come, by receipt: tried
  /// again, it goes to the family once.
  final _keys = <String, String>{};

  /// A receipt pressed: its PDF, or, for who works with the fees, that or
  /// sending it to the family again, asked first.
  Future<void> _open(Map<String, dynamic> rc) async {
    if (!_auth.schoolManage || rc['voided'] == true) return _pdf(rc);
    final pick = await pickOneOf(
      context,
      open: true,
      title: 'Receipt ${str(rc['number'])}',
      icons: const {'pdf': 'b-file', 'send': 'b-family'},
      choices: const [('pdf', 'Open its PDF', ''), ('send', 'Send the receipt again', 'To the family’s guardians')],
    );
    if (pick == null || !mounted) return;
    if (pick == 'pdf') return _pdf(rc);
    final yes = await askSure(
      context,
      title: 'Send receipt ${str(rc['number'])} again?',
      body: 'One family gets it: the guardians of ${nameOr(rc)}, on WhatsApp or Telegram where they get the school’s messages there, otherwise by SMS.',
      ok: 'Send it',
      cancel: 'Not now',
      icon: 'b-receipt',
    );
    if (!yes || !mounted) return;
    try {
      final r = mapOf(await _auth.transport.send('POST', '$schoolApi/receipts/${Uri.encodeComponent(str(rc['id']))}/send', body: const {}, headers: {'Idempotency-Key': _keys[str(rc['id'])] ??= formKey()}));
      _keys.remove(str(rc['id']));
      if (mounted) said(context, notReached(r) ?? 'The receipt is sent to the family', error: r?['nobody'] == true);
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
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
      under: _page.student == null ? TkSearchBox(controller: _find, hint: 'Receipt or admission number', margin: const EdgeInsets.fromLTRB(20, 4, 20, 8)) : null,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (rows == null && _error == null) const TkLoading(rows: 3, label: 'Loading receipts…'),
        if (rows != null) TkSection(empty: _find.text.trim().isEmpty ? 'No receipts here yet.' : 'No receipt has the number “${_find.text.trim()}”, and no student with that admission number has one.', children: [for (final r in rows) _receipt(r)]),
        if (rows != null && rows.length >= _most) TkQuiet('These are the latest $_most.${_page.student == null ? ' Find an older one by its number.' : ''}'),
      ],
    );
  }

  Widget _receipt(Map<String, dynamic> r) {
    final void_ = r['voided'] == true;
    final left = kobo(r['balance_after_kobo']);
    return TkListRow(
      title: nameOr(r),
      letters: nameOr(r),
      amountKobo: kobo(r['amount_kobo']),
      amountStruck: void_,
      // Its class, how it was paid and the invoice are on the receipt.
      two: TkTwoLines(
        state: void_ ? 'Voided' : '',
        tone: CardTone.danger,
        line: [str(r['number']), if (!void_) left <= 0 ? 'Paid in full' : '${naira(left)} left'].join(' · '),
        end: _dayTime(str(r['paid_at'])),
      ),
      semanticsLabel: 'Receipt ${str(r['number'])}, ${nameOr(r)}, ${naira(kobo(r['amount_kobo']))}${void_ ? ', voided' : ''}: ${void_ || !_auth.schoolManage ? 'open its PDF' : 'open or send it again'}',
      onTap: () => _open(r),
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
