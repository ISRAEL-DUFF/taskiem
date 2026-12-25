// The leak card of the Taskiem chat (web ChatLeakCard.tsx, lib/chatleak.ts;
// api/chat_leaks.go): a leak Taskiem found, in Money's words, drawn as the
// alert cards are with a red tile. Its buttons are Money's leak screen's:
// Recovered (how much came back), Written off, Not a leak and Assign to.
// Closed, the card says how, by whom and when, with Undo for 24 hours,
// which opens the leak again (POST /v1/money/leaks/{id}/reopen).

import 'dart:async';
import 'dart:convert' show jsonDecode;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show AssignMoneyLeakRequest, CloseMoneyLeakRequest, MoneyLeak;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords, nairaKobo;
import '../kit/kit.dart' show TkTextButton;
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet, TkRoute;
import '../kit/modal.dart' show showTkToast;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/sheet.dart' show TkKitField;
import '../theme/look.dart' show TkLook;
import '../theme/theme.dart';
import 'alerts.dart' show alertCardLook, alertTile;
import 'approve.dart' show TkTextBox;
import 'cards.dart' show CardButton;
import 'expense_card.dart' show expenseWhen;
import 'groups.dart' show pickOneOf;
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
  final String status;
  final int? recoveredKobo;
  final String? assignedTo;
  final String? assignedName;
  final String? closedAt;
  final String? closedBy;
  final String? closedByName;
  final int more;

  bool get open => status == 'open';

  List<Object?> get _all => [leakId, kind, title, amountKobo, detail, status, recoveredKobo, assignedTo, assignedName, closedAt, closedBy, closedByName, more];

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

  Future<void> _close(String status, {int? recovered, String? note}) => _run(() async {
    final j = await widget.auth.api.closeMoneyLeak(
      id: _now.leakId,
      body: CloseMoneyLeakRequest(status: status, recoveredKobo: recovered, note: note == null || note.isEmpty ? null : note),
    );
    final l = MoneyLeak.fromJson((j! as Map).cast<String, dynamic>());
    if (!mounted) return;
    setState(() => _now = _now.from(l));
    showTkToast(context, status == 'recovered' ? '$_kind closed: recovered ${naira(recovered ?? 0)}.' : '$_kind closed as ${leakStatus(status).label.toLowerCase()}.');
  });

  Future<void> _recovered() async {
    final got = await showTkOpenSheet<({int kobo, String note})>(context, (_) => LeakRecoveredSheet(card: _now));
    if (got != null && mounted) await _close('recovered', recovered: got.kobo, note: got.note);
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
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final c = _now;
    if (c.more > 0) return _more(context);
    final may = widget.auth.can('invoice.manage');
    final me = widget.auth.me?.user?.id;
    final out = leakStatus(c.status);
    final assigned = c.assignedTo == null ? '' : (c.assignedTo == me ? 'you' : (c.assignedName ?? 'a member'));
    return Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: '${c.title}, ${c.open ? 'open' : out.label.toLowerCase()}',
        child: Container(
          constraints: const BoxConstraints(maxWidth: 420),
          padding: const EdgeInsets.fromLTRB(14, 12, 14, 14),
          decoration: alertCardLook(t, dark),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  alertTile(context, 'leak'),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        // As drawn (21 December 2026): the kind a small grey
                        // line over the title, in sentence case.
                        _kicker(context, leakKicker(c)),
                        const SizedBox(height: 2),
                        Text(c.title, style: tkText(size: 15.5, weight: 600, lineHeight: 1.3, color: t.text)),
                        const SizedBox(height: 2),
                        Text(leakDetailWords(c.detail), style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                        if (c.open && assigned.isNotEmpty) ...[
                          const SizedBox(height: 2),
                          Text('Assigned to $assigned', style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                        ],
                      ],
                    ),
                  ),
                ],
              ),
              if (!c.open) ...[
                const SizedBox(height: 10),
                Text(leakClosedWords(c, me, _clock), style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                if (may && leakCanUndo(c, _clock))
                  Row(
                    children: [
                      TkTextButton(label: 'Undo', semantics: 'Undo: ${c.title}', onTap: _busy ? null : () => unawaited(_undo())),
                      Text(' for 24 hours', style: tkText(size: 13.5, color: t.muted)),
                    ],
                  ),
              ],
              if (c.open && may)
                // The choices as green words at the card's end, over a
                // hairline (as the other cards in the chat).
                Container(
                  margin: const EdgeInsets.only(top: 10, left: 48),
                  padding: const EdgeInsets.only(top: 4),
                  decoration: BoxDecoration(border: Border(top: BorderSide(color: TkLook.of(context).line))),
                  child: Wrap(
                    alignment: WrapAlignment.end,
                    spacing: 14,
                    children: [
                      TkTextButton(label: 'Assign to', semantics: 'Assign to: ${c.title}', onTap: _busy ? null : () => unawaited(_assign())),
                      TkTextButton(label: 'Not a leak', semantics: 'Not a leak: ${c.title}', onTap: _busy ? null : () => unawaited(_close('not_a_leak'))),
                      TkTextButton(label: 'Written off', semantics: 'Written off: ${c.title}', onTap: _busy ? null : () => unawaited(_close('written_off'))),
                      TkTextButton(label: 'Recovered', semantics: 'Recovered: ${c.title}', onTap: _busy ? null : () => unawaited(_recovered())),
                    ],
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }

  /// The leaks past the first three: how many, their total, and Money.
  Widget _more(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final c = _now;
    final title = '${c.more} more ${c.more == 1 ? 'leak' : 'leaks'} found';
    return Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: title,
        child: Container(
          constraints: const BoxConstraints(maxWidth: 420),
          padding: const EdgeInsets.fromLTRB(14, 12, 14, 14),
          decoration: alertCardLook(t, dark),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _kicker(context, 'Leaks'),
              const SizedBox(height: 10),
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  alertTile(context, 'leak'),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(title, style: tkText(size: 15.5, weight: 700, lineHeight: 1.3, color: t.text)),
                        const SizedBox(height: 2),
                        Text('${naira(c.amountKobo)} in all. They are on Money, with the others.', style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
                      ],
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 12),
              CardButton(
                label: 'See the leaks',
                onTap: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => MoneyLeaksPage(auth: widget.auth))),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

Widget _kicker(BuildContext context, String words) {
  final t = TkTheme.tokens(context);
  return Text(words, semanticsLabel: words, style: tkText(size: 13, weight: 600, color: t.muted));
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

bool _listEq(List<Object?> a, List<Object?> b) {
  if (a.length != b.length) return false;
  for (var i = 0; i < a.length; i++) {
    if (a[i] != b[i]) return false;
  }
  return true;
}
