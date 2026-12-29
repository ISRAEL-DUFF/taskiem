// The leak card of the Taskiem chat (web ChatLeakCard.tsx, lib/chatleak.ts;
// api/chat_leaks.go): a leak Taskiem found, in Money's words, as a till
// receipt with the wrong fee ringed in red pen (kit/slip.dart). Its buttons are Money's leak screen's:
// Recovered (how much came back), Written off, Not a leak and Assign to.
// Closed, the card says how, by whom and when, with Undo for 24 hours,
// which opens the leak again (POST /v1/money/leaks/{id}/reopen).

import 'dart:async';
import 'dart:convert' show jsonDecode;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show AssignMoneyLeakRequest, CloseMoneyLeakRequest, MoneyLeak;
import '../app/auth.dart';
import '../api/transport.dart' show ApiError;
import '../kit/forms.dart' show FormProblem, errorWords, nairaKobo;
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet, TkRoute;
import '../kit/modal.dart' show showTkToast;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/sheet.dart' show TkKitField;
import '../kit/slip.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'expense_card.dart' show expenseWhen;
import 'groups.dart' show pickOneOf;
import 'money_in.dart' show ExplainDraft, ExplainFields, Reasons, explainRefusal, loadReasons, offeredReasons;
import 'money_page.dart' show MoneyLeaksPage, leakKindWords, leakStatus, plainSentence;
import 'stock_page.dart' show feeInput;
import 'words.dart' show naira;

/// A leak card as the chat reads it (kind leak). A card with [more] stands
/// for the leaks one look found past the first three.
class LeakCardData {
  const LeakCardData({
    this.leakId = '',
    this.kind = '',
    this.title = '',
    required this.amountKobo,
    this.detail = '',
    this.entryId = '',
    this.status = 'open',
    this.recoveredKobo,
    this.assignedTo,
    this.assignedName,
    this.closedAt,
    this.closedBy,
    this.closedByName,
    this.more = 0,
  });

  final String leakId;
  final String kind;
  final String title;
  final int amountKobo;
  final String detail;

  /// The money it is about: at Not a leak, what money that came in with no
  /// invoice was is asked.
  final String entryId;
  final String status;
  final int? recoveredKobo;
  final String? assignedTo;
  final String? assignedName;
  final String? closedAt;
  final String? closedBy;
  final String? closedByName;
  final int more;

  bool get open => status == 'open';

  /// chatleak.ts asksWhat.
  bool get asksWhat => kind == 'unmatched' && entryId.isNotEmpty;

  List<Object?> get _all => [leakId, kind, title, amountKobo, detail, entryId, status, recoveredKobo, assignedTo, assignedName, closedAt, closedBy, closedByName, more];

  // The same card read again is equal: only a change (the chat read after a
  // close on Money) replaces what the card shows.
  @override
  bool operator ==(Object other) => other is LeakCardData && _listEq(_all, other._all);

  @override
  int get hashCode => Object.hashAll(_all);

  /// chatleak.ts parseLeak: null when it cannot be read.
  static LeakCardData? parse(String text) {
    try {
      final j = (jsonDecode(text) as Map).cast<String, dynamic>();
      final amount = j['amount_kobo'];
      if (amount is! num) return null;
      String? str(String k) => j[k] is String && (j[k] as String).isNotEmpty ? j[k] as String : null;
      final more = j['more'] is num ? (j['more'] as num).toInt() : 0;
      if (more == 0 && (str('leak_id') == null || str('kind') == null)) return null;
      return LeakCardData(
        leakId: str('leak_id') ?? '',
        kind: str('kind') ?? '',
        title: str('title') ?? naira(amount.toInt()),
        amountKobo: amount.toInt(),
        detail: str('detail') ?? '',
        entryId: str('entry_id') ?? '',
        status: str('status') ?? 'open',
        recoveredKobo: j['recovered_kobo'] is num ? (j['recovered_kobo'] as num).toInt() : null,
        assignedTo: str('assigned_to'),
        assignedName: str('assigned_name'),
        closedAt: str('closed_at'),
        closedBy: str('closed_by'),
        closedByName: str('closed_by_name'),
        more: more,
      );
    } on Object {
      return null;
    }
  }

  /// chatleak.ts cardFromLeak: the card after Money's close, assign or
  /// reopen answered with the leak.
  LeakCardData from(MoneyLeak l, {String? assignedName}) => LeakCardData(
    leakId: leakId,
    kind: kind,
    title: title,
    amountKobo: l.amountKobo,
    detail: l.detail,
    entryId: entryId,
    status: l.status,
    recoveredKobo: l.recoveredKobo,
    assignedTo: l.assignedTo,
    assignedName: l.assignedTo == null ? null : (assignedName ?? (l.assignedTo == assignedTo ? this.assignedName : null)),
    closedAt: l.closedAt?.toUtc().toIso8601String(),
    closedBy: l.closedBy,
    closedByName: l.closedBy == closedBy ? closedByName : null,
  );
}

/// A leak's words for people: a payments account as "Paystack (main)",
/// never its key "paystack/main". Only a payments rail's key is changed:
/// an item called "rice/beans" or words someone said stay as they are.
String leakDetailWords(String detail) => plainSentence(detail).replaceAllMapped(
  RegExp(r'(?<![\w“"/])(' + _rails.join('|') + r')/([a-z][a-z0-9_-]*)\b'),
  (m) => '${m[1]![0].toUpperCase()}${m[1]!.substring(1)} (${m[2]})',
);

/// The payments rails an account's key starts with ("paystack/main").
const _rails = ['paystack', 'flutterwave', 'monnify', 'iswallet', 'moniepoint', 'opay', 'kuda', 'squad', 'remita', 'interswitch', 'paga', 'providus', 'wema', 'stripe'];

/// chatleak.ts leakKicker.
String leakKicker(LeakCardData c) => 'Leak · ${leakKindWords(c.kind)}';

/// chatleak.ts closedWords: "₦150 came back · closed by you, 10:16".
String leakClosedWords(LeakCardData c, String? me, DateTime now) {
  if (c.open) return '';
  if (c.status == 'resolved') return 'Closed by itself: the cause went away (the money was matched or the invoice paid).';
  final how = c.status == 'recovered' ? '${naira(c.recoveredKobo ?? 0)} came back' : leakStatus(c.status).label;
  final by = c.closedBy ?? '';
  final who = by.isEmpty ? '' : (me != null && by == me ? 'you' : (by.startsWith('system:') ? 'Taskiem' : (c.closedByName ?? 'a member')));
  final when = c.closedAt == null ? '' : expenseWhen(c.closedAt!, now).replaceFirst(RegExp(r'^Today, '), '');
  if (who.isEmpty) return how;
  return '$how · closed by $who${when.isEmpty ? '' : ', $when'}';
}

/// chatleak.ts canUndo: closed by a person, under 24 hours ago.
bool leakCanUndo(LeakCardData c, DateTime now) {
  if (c.open || c.status == 'resolved' || c.closedAt == null) return false;
  final at = DateTime.tryParse(c.closedAt!);
  return at != null && now.difference(at) < const Duration(hours: 24);
}

/// A leak card, or the card for the leaks past the first three.
class LeakChatCard extends StatefulWidget {
  const LeakChatCard({super.key, required this.auth, required this.card, this.now});
  final Auth auth;
  final LeakCardData card;
  final DateTime Function()? now;

  @override
  State<LeakChatCard> createState() => _LeakChatCardState();
}

class _LeakChatCardState extends State<LeakChatCard> {
  late LeakCardData _now = widget.card;
  bool _busy = false;

  /// Closed here just now: its stamp comes down.
  bool _fresh = false;

  DateTime get _clock => (widget.now ?? DateTime.now)();

  @override
  void didUpdateWidget(LeakChatCard old) {
    super.didUpdateWidget(old);
    // The chat read again: the leak as it stands (closed on Money, perhaps).
    if (old.card != widget.card) _now = widget.card;
  }

  String get _kind => leakKindWords(_now.kind);

  Future<void> _run(Future<void> Function() f) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await f();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _close(String status, {int? recovered, String? note, Map<String, Object>? explain}) => _run(() async {
    final Object? j;
    try {
      j = await widget.auth.transport.send(
        'POST',
        '/v1/money/leaks/${Uri.encodeComponent(_now.leakId)}/close',
        body: {...CloseMoneyLeakRequest(status: status, recoveredKobo: recovered, note: note == null || note.isEmpty ? null : note).toJson(), 'explain': ?explain},
      );
    } on ApiError catch (e) {
      // What the money was is refused in plain words, by its code.
      if (explain == null) rethrow;
      throw FormProblem(explainRefusal(e));
    }
    final l = MoneyLeak.fromJson((j! as Map).cast<String, dynamic>());
    if (!mounted) return;
    setState(() => (_now = _now.from(l), _fresh = true));
    showTkToast(context, status == 'recovered' ? '$_kind closed: recovered ${naira(recovered ?? 0)}.' : '$_kind closed as ${leakStatus(status).label.toLowerCase()}.');
  });

  Future<void> _recovered() async {
    final got = await showTkOpenSheet<({int kobo, String note})>(context, (_) => LeakRecoveredSheet(card: _now));
    if (got != null && mounted) await _close('recovered', recovered: got.kobo, note: got.note);
  }

  /// Not a leak: money that came in is asked what it was, as Money's leak
  /// screen asks.
  Future<void> _notALeak() async {
    if (!_now.asksWhat) return _close('not_a_leak');
    final got = await showTkOpenSheet<({Map<String, Object>? explain})>(context, (_) => LeakWhatSheet(auth: widget.auth, card: _now));
    if (got != null && mounted) await _close('not_a_leak', explain: got.explain);
  }

  Future<void> _undo() => _run(() async {
    final l = await widget.auth.api.reopenMoneyLeak(id: _now.leakId);
    if (!mounted) return;
    setState(() => _now = _now.from(l));
    showTkToast(context, 'Leak reopened');
  });

  /// Money's leak screen's Assign to: no one, or a member (the members
  /// listed to those who may see them, else the person themselves).
  Future<void> _assign() async {
    final me = widget.auth.me?.user;
    var people = <({String id, String name})>[];
    if (widget.auth.can('member.manage')) {
      try {
        final r = (await widget.auth.transport.send('GET', '/v1/members') as Map).cast<String, dynamic>();
        people = [
          for (final m in (r['members'] as List? ?? const []))
            if (m is Map && m['user_id'] is String)
              (id: m['user_id'] as String, name: (m['name'] as String? ?? '').isNotEmpty ? m['name'] as String : (m['email'] as String? ?? '')),
        ];
      } on Object {
        // Only the person themselves, then.
      }
    }
    if (people.isEmpty && me?.id != null) people = [(id: me!.id!, name: (me.name ?? '').isNotEmpty ? me.name! : (me.email ?? ''))];
    if (!mounted) return;
    final now = _now.assignedTo ?? '';
    final v = await pickOneOf(
      context,
      title: 'Assign to',
      value: now,
      open: true,
      faces: true,
      icons: const {'': 'b-person'},
      choices: [('', 'No one', ''), for (final c in people) (c.id, c.name, c.id == me?.id ? 'You' : '')],
    );
    if (v == null || v == now || !mounted) return;
    final name = people.where((c) => c.id == v).map((c) => c.name).firstOrNull ?? 'a member';
    await _run(() async {
      final l = await widget.auth.api.assignMoneyLeak(id: _now.leakId, body: AssignMoneyLeakRequest(member: v.isEmpty ? null : v));
      if (!mounted) return;
      setState(() => _now = _now.from(l, assignedName: v.isEmpty ? null : name));
      showTkToast(context, v.isEmpty ? '$_kind assigned to no one.' : '$_kind assigned to ${v == me?.id ? 'you' : name}.');
    });
  }

  @override
  Widget build(BuildContext context) {
    final c = _now;
    if (c.more > 0) return _more(context);
    final may = widget.auth.can('invoice.manage');
    final me = widget.auth.me?.user?.id;
    final out = leakStatus(c.status);
    final assigned = c.assignedTo == null ? '' : (c.assignedTo == me ? 'you' : (c.assignedName ?? 'a member'));
    final fee = LeakFee.of(leakDetailWords(c.detail));
    TkSlipAnswer answer(String words, Future<void> Function() go, {bool quiet = true}) => slipAnswer(words, _busy ? null : () => unawaited(go()), quiet: quiet);
    return TkSlipFrame(
      label: '${c.title}, ${c.open ? 'open' : out.label.toLowerCase()}',
      child: TkSlipGrow(
        child: TkSlip(
          torn: true,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSlipHead(
                label: leakKicker(c),
                figure: c.title,
                title: true,
                end: c.open ? null : TkStamp(_stampOf(c.status), tone: c.status == 'written_off' ? TkStampTone.warn : TkStampTone.good, lands: _fresh),
              ),
              const TkSlipRule(),
              if (fee != null) ...[
                TkSlipLine('Through ${fee.through}', fee.amount),
                TkSlipLine('The fee you agreed', fee.agreed),
                TkSlipLine('The fee taken', fee.taken, ringed: true),
              ] else if (c.detail.isNotEmpty)
                Text(leakDetailWords(c.detail), style: tkText(size: 14.5, lineHeight: 1.4, color: TkTheme.tokens(context).text)),
              if (c.open && assigned.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 6), child: TkSlipSmall('Assigned to $assigned')),
              if (!c.open) ...[
                const TkSlipRule(),
                TkSlipSmall(leakClosedWords(c, me, _clock)),
                if (may && leakCanUndo(c, _clock))
                  Row(
                    children: [
                      TkSlipWord(slipAnswer('Undo', _busy ? null : () => unawaited(_undo())), named: c.title),
                      const Flexible(child: TkSlipSmall(' for 24 hours')),
                    ],
                  )
                else
                  const SizedBox(height: 6),
              ],
              if (c.open && may) ...[
                const TkSlipRule(),
                TkSlipPairs([
                  answer('Recovered', _recovered, quiet: false),
                  answer('Not a leak', _notALeak),
                  answer('Written off', () => _close('written_off')),
                  answer('Assign to', _assign),
                ], named: c.title),
              ] else if (c.open)
                const SizedBox(height: 6),
            ],
          ),
        ),
      ),
    );
  }

  /// The leaks past the first three: how many, their total, and Money.
  Widget _more(BuildContext context) {
    final c = _now;
    final title = '${c.more} more ${c.more == 1 ? 'leak' : 'leaks'} found';
    return TkSlipFrame(
      label: title,
      child: TkSlip(
        pile: true,
        answers: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkSlipHead(label: 'Leaks', figure: title, title: true, line: '${naira(c.amountKobo)} in all. They are on Money, with the others.'),
            TkSlipAnswers([
              slipAnswer('See the leaks', () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => MoneyLeaksPage(auth: widget.auth)))),
            ]),
          ],
        ),
      ),
    );
  }
}

/// A closed leak's stamp: the state in a word or two.
String _stampOf(String status) => status == 'resolved' ? 'Closed' : leakStatus(status).label;

/// A fee leak's sentence (engine/leaks: "A fee of ₦450 on ₦30,000 through
/// Paystack (main), where the agreed rate makes ₦300.") in its parts, for
/// the receipt's lines; null for any other words, which stand as they are.
class LeakFee {
  const LeakFee({required this.taken, required this.amount, required this.through, required this.agreed});
  final String taken, amount, through, agreed;

  static final _said = RegExp(r'^A fee of (₦[\d,.]*\d) on (₦[\d,.]*\d) through (.+), where the agreed rate makes (₦[\d,.]*\d)\.?$');

  static LeakFee? of(String words) {
    final m = _said.firstMatch(words.trim());
    return m == null ? null : LeakFee(taken: m[1]!, amount: m[2]!, through: m[3]!, agreed: m[4]!);
  }
}

/// Recovered: how much came back (the leak's amount to start), and a note.
class LeakRecoveredSheet extends StatefulWidget {
  const LeakRecoveredSheet({super.key, required this.card});
  final LeakCardData card;

  @override
  State<LeakRecoveredSheet> createState() => _LeakRecoveredSheetState();
}

class _LeakRecoveredSheetState extends State<LeakRecoveredSheet> {
  late final _amount = TextEditingController(text: feeInput(widget.card.amountKobo));
  final _note = TextEditingController();
  bool _tried = false;

  @override
  void dispose() {
    _amount.dispose();
    _note.dispose();
    super.dispose();
  }

  String? get _problem {
    if (_amount.text.trim().isEmpty) return 'Say how much came back.';
    final k = nairaKobo(_amount.text);
    if (k == null || k <= 0) return 'How much came back is a number of naira, such as 150 or 150.50.';
    if (_note.text.trim().length > 500) return 'The note is at most 500 characters.';
    if (k > widget.card.amountKobo) return 'The leak is ${naira(widget.card.amountKobo)}: no more than that came back.';
    return null;
  }

  @override
  Widget build(BuildContext context) {
    final problem = _tried ? _problem : null;
    return TkFormSheet(
      fit: true,
      secondUnder: true,
      title: 'Recovered',
      crumb: '${naira(widget.card.amountKobo)} · ${leakKindWords(widget.card.kind)}',
      action: 'Close the leak',
      onAction: () {
        setState(() => _tried = true);
        if (_problem != null) return;
        Navigator.of(context).pop((kobo: nairaKobo(_amount.text)!, note: _note.text.trim()));
      },
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        const SizedBox(height: 2),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'How much came back?',
              error: problem,
              child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 31),
            ),
            TkKitField(label: 'Note (optional)', child: TkTextBox(controller: _note, lines: 2, max: 500, hint: 'Such as: they refunded the difference')),
          ],
        ),
      ],
    );
  }
}

/// Not a leak, on money that came in: what the money was; I don't know yet
/// leaves it in To match. Pops with what was said (none when not known).
class LeakWhatSheet extends StatefulWidget {
  const LeakWhatSheet({super.key, required this.auth, required this.card});
  final Auth auth;
  final LeakCardData card;

  @override
  State<LeakWhatSheet> createState() => _LeakWhatSheetState();
}

class _LeakWhatSheetState extends State<LeakWhatSheet> {
  final _what = ExplainDraft()..reason = 'unknown';
  Reasons? _reasons;
  bool _tried = false;

  @override
  void initState() {
    super.initState();
    _what.addListener(() => setState(() {}));
    loadReasons(widget.auth, entry: widget.card.entryId).then((r) {
      if (mounted && r != null) setState(() => _reasons = r);
    });
  }

  @override
  void dispose() {
    _what.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    secondUnder: true,
    title: 'What was the money?',
    crumb: '${naira(widget.card.amountKobo)} · Not a leak',
    action: 'Close the leak',
    onAction: () {
      setState(() => _tried = true);
      if (_what.problem(withAmount: false) != null) return;
      Navigator.of(context).pop((explain: _what.says ? _what.body(withAmount: false) : null));
    },
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    wrong: _tried ? _what.problem(withAmount: false) : null,
    children: [
      ExplainFields(draft: _what, withAmount: false, unknown: true, reasons: _reasons?.reasons ?? offeredReasons, words: _reasons?.words ?? const []),
    ],
  );
}

bool _listEq(List<Object?> a, List<Object?> b) {
  if (a.length != b.length) return false;
  for (var i = 0; i < a.length; i++) {
    if (a[i] != b[i]) return false;
  }
  return true;
}
