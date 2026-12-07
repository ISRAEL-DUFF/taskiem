// Money in that is not for an invoice (docs/spec/money-in-not-for-an-invoice.md,
// phase 2 in the app): what money in was, said from To match, a split's
// rest, a leak closed as not a leak and the transaction's own page; the
// five reasons with their meanings, the business's own words as quick
// choices (most used first) and Other… typed; money to send back, sent
// back; what it was on the transaction's page, with Undo; and Money in by
// kind on Money. The server says what was refused with a code: each in
// plain words here.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show MoneyExplanation;
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords, nairaKobo, nairaText;
import '../kit/kit.dart' show TkTextButton;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet, TkListRow, TkSection, TkTick;
import '../kit/modal.dart' show showTkToast;
import '../kit/sheet.dart' show TkKitField, showTkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'invoices_page.dart' show fmtTime;
import 'words.dart' show naira;

int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';
List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();

const reasonsPath = '/v1/money/reasons';
String explainPath(String entry) => '/v1/money/entries/${Uri.encodeComponent(entry)}/explain';
String explanationPath(String id, String action) => '/v1/money/explanations/${Uri.encodeComponent(id)}/$action';

/// The longest Other's words and a note may be.
const wordsMax = 60;
const noteMax = 120;

/// A reason as the sheet offers it.
typedef MoneyReason = ({String reason, String label, String meaning});

/// The five reasons and Other, as the server gives them (GET
/// /v1/money/reasons); shown at once, before the server answers.
const moneyReasons = <MoneyReason>[
  (reason: 'owner_money', label: 'Owner’s money', meaning: 'The owner or a partner put their own money in'),
  (reason: 'loan', label: 'A loan', meaning: 'Money borrowed, to be paid back'),
  (reason: 'own_transfer', label: 'From our own account', meaning: 'Moved from another of our accounts'),
  (reason: 'sale', label: 'A sale with no invoice', meaning: 'A customer paid for something we did not invoice'),
  (reason: 'not_ours', label: 'Not ours: to send back', meaning: 'Sent to us by mistake'),
  (reason: 'other', label: 'Other', meaning: 'Anything else, in your own words; counted as other income'),
];

const _reasonIcons = {
  'owner_money': 'b-person',
  'loan': 'b-hand',
  'own_transfer': 'b-swap',
  'sale': 'b-bag',
  'not_ours': 'b-refund',
  'other': 'b-note',
};

/// A reason's icon.
String reasonIcon(String reason) => _reasonIcons[reason] ?? 'b-note';

/// A reason's words: "A loan"; a key the app does not know as it is.
String reasonLabel(String reason) => moneyReasons.where((r) => r.reason == reason).map((r) => r.label).firstOrNull ?? reason.replaceAll('_', ' ');

/// The reasons and the business's own words, as GET /v1/money/reasons
/// answers them.
Reasons reasonsFrom(Map<String, dynamic> r) {
  final reasons = [
    for (final x in _maps(r['reasons']))
      if (_str(x['reason']).isNotEmpty) (reason: _str(x['reason']), label: _str(x['label']).replaceAll("'", '’'), meaning: _str(x['meaning'])),
  ];
  return (
    reasons: reasons.isEmpty ? moneyReasons : reasons,
    words: [
      for (final w in _maps(r['words']))
        if (_str(w['words']).isNotEmpty) (words: _str(w['words']), uses: _int(w['uses'])),
    ],
  );
}

typedef Reasons = ({List<MoneyReason> reasons, List<({String words, int uses})> words});

/// The reasons and the business's own words from the server; null when
/// it could not be asked (the app's own reasons stand, with no quick words).
Future<Reasons?> loadReasons(Auth auth) async {
  try {
    return reasonsFrom((await auth.transport.send('GET', reasonsPath) as Map).cast<String, dynamic>());
  } on Object {
    return null;
  }
}

/// What the server refused, in plain words, by its code; what else went
/// wrong as the app says it.
String explainRefusal(Object e) {
  if (e is! ApiError) return errorWords(e);
  return switch (_str(e.body['code'])) {
    'nothing_left' => 'Nothing is left of this payment to explain: it is already matched or explained.',
    'reversed' => 'This money went back or failed, so there is nothing to explain.',
    'not_settled' => 'This money is still on its way. Say what it was once it has come in.',
    'customer_credit' => 'This is a customer’s credit: it is theirs, so it cannot be explained away.',
    'not_money_in' => 'Only money that came in can be explained.',
    'too_much' => 'That is more than is left of this payment. Make the amount smaller.',
    'undone' => 'That was already undone.',
    'sent_back' => 'This money was already sent back, so that cannot be changed.',
    'not_to_send_back' => 'Only money marked Not ours: to send back can be sent back.',
    'not_a_payout' => 'That is not a payout or refund of this business.',
    'not_yet' => 'Treating a payer’s money the same way every time is coming soon.',
    _ => e.message,
  };
}

/// What a person sees once money is explained: "₦30,000 marked as Owner’s
/// money. Undo it on the transaction’s page."
String explainedLine(Object? v) {
  final x = (v as Map?)?.cast<String, dynamic>() ?? const {};
  return '${naira(_int(x['amount_kobo']))} marked as ${_str(x['what_it_was']).replaceAll("'", '’')}. Undo it on the transaction’s page.';
}

/// What is said and being typed: the reason, Other's words (picked or
/// typed), the note and the amount.
class ExplainDraft extends ChangeNotifier {
  ExplainDraft({this.left}) : amount = TextEditingController(text: left == null || left <= 0 ? '' : nairaText(left)) {
    for (final c in [other, note, amount]) {
      c.addListener(notifyListeners);
    }
  }

  /// What is left of the payment, the amount to start from.
  final int? left;

  /// '' (none yet), a reason, or 'unknown' (a leak's I don't know yet).
  String reason = '';

  /// Other's words picked from the business's own.
  String words = '';

  /// Other… with words typed.
  bool typing = false;
  final other = TextEditingController();
  final note = TextEditingController();
  final TextEditingController amount;

  void pick(String r, {String words = '', bool typing = false}) {
    reason = r;
    this.words = words;
    this.typing = typing;
    notifyListeners();
  }

  /// Other's words as they will be sent.
  String get chosenWords => typing ? other.text.trim() : words;

  /// Whether something was said (not nothing, not I don't know yet).
  bool get says => reason.isNotEmpty && reason != 'unknown';

  /// Why it cannot be sent yet, or null.
  String? problem({bool withAmount = true}) {
    if (reason.isEmpty) return 'Choose what the money was.';
    if (reason == 'unknown') return null;
    if (reason == 'other' && chosenWords.isEmpty) return 'Say what it was, in a few words.';
    if (chosenWords.length > wordsMax) return 'What it was is at most $wordsMax characters.';
    if (note.text.trim().length > noteMax) return 'The note is at most $noteMax characters.';
    if (withAmount) {
      final k = nairaKobo(amount.text);
      if (k == null || k <= 0) return 'Give the amount as naira, like 20,000.';
      if (left != null && k > left!) return 'That is more than the ${naira(left!)} left of this payment.';
    }
    return null;
  }

  /// What is sent: the reason, Other's words, the note, and the amount
  /// only when it is not all that is left.
  Map<String, Object> body({bool withAmount = true}) {
    final k = nairaKobo(amount.text);
    return {
      'reason': reason,
      if (reason == 'other') 'words': chosenWords,
      if (note.text.trim().isNotEmpty) 'note': note.text.trim(),
      if (withAmount && k != null && k != left) 'amount_kobo': k,
    };
  }

  @override
  void dispose() {
    other.dispose();
    note.dispose();
    amount.dispose();
    super.dispose();
  }
}

/// The reasons with their meanings, the business's own words (most used
/// first) and Other… to type, a note, and the amount: what money in was.
class ExplainFields extends StatelessWidget {
  const ExplainFields({super.key, required this.draft, this.reasons = moneyReasons, this.words = const [], this.withAmount = true, this.withNote = true, this.unknown = false});
  final ExplainDraft draft;
  final List<MoneyReason> reasons;
  final List<({String words, int uses})> words;
  final bool withAmount;

  /// A note of its own (not where the form has one already: a leak's).
  final bool withNote;

  /// A leak closed as not a leak may say I don't know yet.
  final bool unknown;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: draft,
    builder: (context, _) {
      final look = TkLook.of(context);
      final d = draft;
      Widget choice({required String key, required String title, String sub = '', required String icon, required bool on, required VoidCallback onTap}) => Semantics(
        selected: on,
        child: TkListRow(
          key: ValueKey('reason $key'),
          title: title,
          sub: sub,
          icon: icon,
          square: look.teal,
          chevron: false,
          semanticsLabel: sub.isEmpty ? title : '$title. $sub',
          trailing: TkTick(on),
          onTap: onTap,
        ),
      );
      final other = reasons.where((r) => r.reason == 'other').firstOrNull;
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkSection(
            title: 'What it was',
            inset: 56,
            children: [
              if (unknown)
                choice(key: 'unknown', title: 'I don’t know yet', sub: 'The money stays in To match', icon: 'b-query', on: d.reason == 'unknown', onTap: () => d.pick('unknown')),
              for (final r in reasons)
                if (r.reason != 'other')
                  choice(key: r.reason, title: r.label, sub: r.meaning, icon: reasonIcon(r.reason), on: d.reason == r.reason, onTap: () => d.pick(r.reason)),
            ],
          ),
          const SizedBox(height: 12),
          TkSection(
            title: 'In your own words',
            inset: 56,
            children: [
              for (final w in words)
                choice(
                  key: 'words ${w.words}',
                  title: w.words,
                  sub: w.uses == 1 ? 'Said once' : 'Said ${w.uses} times',
                  icon: 'b-note',
                  on: d.reason == 'other' && !d.typing && d.words == w.words,
                  onTap: () => d.pick('other', words: w.words),
                ),
              choice(
                key: 'other',
                title: 'Other…',
                sub: other?.meaning ?? 'Anything else, in your own words; counted as other income',
                icon: 'b-plus',
                on: d.reason == 'other' && d.typing,
                onTap: () => d.pick('other', typing: true),
              ),
            ],
          ),
          if (d.reason == 'other' && d.typing) ...[
            const SizedBox(height: 12),
            TkFormGroup(
              children: [
                TkKitField(
                  label: 'What it was',
                  count: '${d.other.text.length}/$wordsMax',
                  child: TkTextBox(controller: d.other, hint: 'Money back from a supplier', max: wordsMax),
                ),
              ],
            ),
          ],
          if (d.says && (withNote || withAmount)) ...[
            const SizedBox(height: 12),
            TkFormGroup(
              children: [
                if (withNote) TkKitField(label: 'Note', hint: 'Optional', child: TkTextBox(controller: d.note, hint: 'Loan from Mama Bisi', max: noteMax)),
                if (withAmount)
                  TkKitField(
                    label: 'Amount',
                    hint: d.left == null ? null : 'What is left: ${naira(d.left!)}',
                    child: TkTextBox(controller: d.amount, money: true, prefix: '₦'),
                  ),
              ],
            ),
          ],
        ],
      );
    },
  );
}

Widget _problem(BuildContext context, String words) => Semantics(
  liveRegion: true,
  child: Text(words, style: tkText(size: 13, weight: 600, color: TkTheme.tokens(context).danger)),
);

Widget _refused(BuildContext context, String words) {
  final look = TkLook.of(context);
  return Semantics(liveRegion: true, child: TkCallout(leading: TkSquare('b-alert', color: look.red), title: words, color: look.red, subLines: 3));
}

/// Opens Not for an invoice for a payment: answers the line to show once
/// it is said, or null.
Future<String?> showExplainSheet(BuildContext context, Auth auth, {required String entry, required int? left, String what = ''}) =>
    showTkSheet<String>(context, (_) => ExplainSheet(auth: auth, entry: entry, left: left, what: what));

/// Not for an invoice…: what money in was.
class ExplainSheet extends StatefulWidget {
  const ExplainSheet({super.key, required this.auth, required this.entry, required this.left, this.what = ''});
  final Auth auth;
  final String entry;
  final int? left;

  /// The payment in a few words, under the title ("Payment").
  final String what;

  @override
  State<ExplainSheet> createState() => _ExplainSheetState();
}

class _ExplainSheetState extends State<ExplainSheet> {
  late final _draft = ExplainDraft(left: widget.left);
  List<MoneyReason> _reasons = moneyReasons;
  List<({String words, int uses})> _words = const [];
  bool _tried = false;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _draft.addListener(() => setState(() {}));
    _load();
  }

  Future<void> _load() async {
    final r = await loadReasons(widget.auth);
    if (r != null && mounted) setState(() => (_reasons = r.reasons, _words = r.words));
  }

  @override
  void dispose() {
    _draft.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() => _tried = true);
    if (_draft.problem() != null) return;
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.auth.transport.send('POST', explainPath(widget.entry), body: _draft.body());
      if (mounted) Navigator.of(context).pop(explainedLine(r));
    } on Object catch (e) {
      if (mounted) setState(() => (_error = explainRefusal(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final problem = _draft.problem();
    return TkFormSheet(
      title: 'Not for an invoice',
      crumb: [if (widget.left != null) '${naira(widget.left!)} left', if (widget.what.isNotEmpty) widget.what].join(' · '),
      action: _busy ? 'Saving…' : 'Save',
      onAction: _busy ? null : _save,
      children: [
        ExplainFields(draft: _draft, reasons: _reasons, words: _words),
        if (_tried && problem != null) _problem(context, problem),
        if (_error != null) _refused(context, _error!),
      ],
    );
  }
}

/// Money to send back, sent back: by the payout Taskiem found, or from the
/// bank (a note). Answers the line to show, or null.
Future<String?> showSentBackSheet(BuildContext context, Auth auth, Map<String, dynamic> x) =>
    showTkSheet<String>(context, (_) => SentBackSheet(auth: auth, explanation: x));

class SentBackSheet extends StatefulWidget {
  const SentBackSheet({super.key, required this.auth, required this.explanation});
  final Auth auth;
  final Map<String, dynamic> explanation;

  @override
  State<SentBackSheet> createState() => _SentBackSheetState();
}

class _SentBackSheetState extends State<SentBackSheet> {
  late String _how = _offered.isNotEmpty ? 'payout' : 'bank';
  final _note = TextEditingController();
  bool _busy = false;
  String? _error;

  String get _offered => _str(widget.explanation['offered_payout']);

  @override
  void initState() {
    super.initState();
    _note.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() => (_busy = true, _error = null));
    final note = _note.text.trim();
    try {
      await widget.auth.transport.send(
        'POST',
        explanationPath(_str(widget.explanation['id']), 'sent-back'),
        body: _how == 'payout' ? {'payout': _offered} : {'note': note.isEmpty ? 'Sent from my bank' : note},
      );
      if (mounted) Navigator.of(context).pop('${naira(_int(widget.explanation['amount_kobo']))} marked as sent back.');
    } on Object catch (e) {
      if (mounted) setState(() => (_error = explainRefusal(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final amount = naira(_int(widget.explanation['amount_kobo']));
    Widget way(String v, String title, String sub, String icon) => Semantics(
      selected: _how == v,
      child: TkListRow(key: ValueKey('sent $v'), title: title, sub: sub, icon: icon, square: look.teal, chevron: false, semanticsLabel: '$title. $sub', trailing: TkTick(_how == v), onTap: () => setState(() => _how = v)),
    );
    return TkFormSheet(
      title: 'Sent back',
      crumb: '$amount · not ours',
      action: _busy ? 'Saving…' : 'Mark as sent back',
      onAction: _busy ? null : _save,
      children: [
        TkSection(
          title: 'How it went back',
          inset: 56,
          children: [
            if (_offered.isNotEmpty) way('payout', 'The payout Taskiem found', 'A payout of $amount within 14 days of the money coming in', 'b-money-out'),
            way('bank', 'Sent from my bank', 'Or any other way, outside Taskiem', 'b-bank'),
          ],
        ),
        if (_how == 'bank')
          TkFormGroup(children: [TkKitField(label: 'Note', hint: 'Optional', child: TkTextBox(controller: _note, hint: 'Sent back from GTBank on 4 Dec', max: noteMax))]),
        if (_error != null) _refused(context, _error!),
      ],
    );
  }
}

/// Undoes an explanation; says what happened in a toast. True when undone.
Future<bool> undoExplanation(BuildContext context, Auth auth, String id) async {
  try {
    await auth.transport.send('POST', explanationPath(id, 'undo'), body: const {});
    if (context.mounted) showTkToast(context, 'Undone: the money is back in To match.');
    return true;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, explainRefusal(e), error: true);
    return false;
  }
}

/// Who did it, in words: you, Taskiem, or a member (the money log keeps
/// a person's id, not their name).
String whoDid(String actor, String? me) {
  if (actor.isEmpty) return '';
  if (me != null && actor == me) return 'you';
  if (actor.startsWith('system:')) return 'Taskiem';
  if (actor.startsWith('key:')) return 'an API key';
  return 'a member';
}

/// Who said it: Recognised by Taskiem, a rule, or the person.
String whoSaid(MoneyExplanation x, {String? me}) {
  if (x.how == 'recognised') return 'Recognised by Taskiem';
  if (x.how == 'rule') return 'By a rule you made';
  return 'Said by ${whoDid(x.by, me)}';
}

String _day(DateTime at) => fmtTime(at.toUtc().toIso8601String());

/// The line under what it was: who said it and when; undone or sent back.
String explanationLine(MoneyExplanation x, {String? me}) => [
  if ((x.note ?? '').isNotEmpty) x.note!,
  '${whoSaid(x, me: me)}, ${_day(x.at)}',
  if (x.undoneAt != null) 'undone by ${whoDid(x.undoneBy ?? '', me).isEmpty ? 'a member' : whoDid(x.undoneBy!, me)}, ${_day(x.undoneAt!)}',
  if (x.sentBack != null) 'sent back ${_day(x.sentBack!.at)}${(x.sentBack!.note ?? '').isNotEmpty ? ': ${x.sentBack!.note}' : ''}',
].join(' · ');

/// The transaction's What it was: each explanation, who said it and when,
/// with Undo (for those who may match money); an undone one says so.
class WhatItWasSection extends StatelessWidget {
  const WhatItWasSection({super.key, required this.list, required this.manage, required this.onUndo, this.me});
  final List<MoneyExplanation> list;

  /// The person's own id: "Said by you".
  final String? me;
  final bool manage;
  final void Function(MoneyExplanation x) onUndo;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return TkSection(
      title: 'What it was',
      inset: 56,
      children: [
        for (final x in list)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkListRow(
                key: ValueKey('explained ${x.id}'),
                // The reason (or Other's words) the title, the note in the line
                // under it with who said it and when.
                title: x.reason == 'other' && (x.words ?? '').isNotEmpty ? x.words! : reasonLabel(x.reason),
                sub: explanationLine(x, me: me),
                subLines: 3,
                icon: reasonIcon(x.reason),
                square: look.teal,
                chevron: false,
                amountKobo: x.amountKobo,
                status: x.undoneAt != null ? 'Undone' : (x.sentBack != null ? 'Sent back' : null),
              ),
              if (manage && x.undoneAt == null && x.sentBack == null)
                Padding(
                  padding: const EdgeInsets.only(left: 50),
                  child: Align(
                    alignment: Alignment.centerLeft,
                    child: TkTextButton(label: 'Undo', semantics: 'Undo: ${x.whatItWas.replaceAll("'", '’')}', onTap: () => onUndo(x)),
                  ),
                ),
            ],
          ),
      ],
    );
  }
}

/// What a row of Money in by kind opens: Transactions narrowed to it, or To
/// match.
typedef KindOpen = ({String matched, String reason, String q, bool toMatch});

/// Money in by kind (§8.3): Income first, then each kind with money in the
/// period, Other with its most used words by name, Not explained yet
/// opening To match. Each row but Income and customers' credit opens
/// Transactions narrowed to it.
class MoneyInByKind extends StatelessWidget {
  const MoneyInByKind({super.key, required this.summary, required this.onOpen});
  final Map<String, dynamic> summary;
  final void Function(KindOpen to) onOpen;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final k = (summary['in_by_kind'] as Map?)?.cast<String, dynamic>() ?? const {};
    final top = [for (final w in _maps(k['other_by_words']).take(2)) _str(w['words'])].where((w) => w.isNotEmpty).toList();
    final notExplained = _int(summary['not_explained']);
    Widget row(String title, String sub, String icon, int kobo, KindOpen? to) => TkListRow(
      key: ValueKey('kind $title'),
      title: title,
      titleLines: 2,
      sub: sub,
      subLines: 1,
      icon: icon,
      square: look.teal,
      amountKobo: kobo,
      summary: true,
      chevron: to != null,
      onTap: to == null ? null : () => onOpen(to),
    );
    KindOpen reason(String r) => (matched: '', reason: r, q: '', toMatch: false);
    final kinds = <(String, String, String, int, KindOpen?)>[
      ('Invoices and orders', 'Paid what customers owe', 'b-receipt', _int(k['invoices_and_orders_kobo']), (matched: 'yes', reason: '', q: '', toMatch: false)),
      ('Sales', 'Takings, sales with no invoice', 'b-bag', _int(k['sales_kobo']), reason('sale')),
      ('Owner’s money', 'Put in by the owner', 'b-person', _int(k['owner_money_kobo']), reason('owner_money')),
      ('Loans', 'To be paid back', 'b-hand', _int(k['loans_kobo']), reason('loan')),
      ('From our own accounts', 'Moved between our accounts', 'b-swap', _int(k['own_transfers_kobo']), reason('own_transfer')),
      ('Other', top.isEmpty ? 'In your own words' : top.join(', '), 'b-note', _int(k['other_kobo']), reason('other')),
      ('To send back', 'Sent to us by mistake', 'b-refund', _int(k['to_send_back_kobo']), reason('not_ours')),
      ('Customers’ credit', 'For their next invoice', 'b-people', _int(k['customer_credit_kobo']), null),
      (
        'Not explained yet',
        notExplained == 0 ? 'Say what it was in To match' : (notExplained == 1 ? '1 payment in To match' : '$notExplained payments in To match'),
        'b-query',
        _int(k['not_explained_kobo']),
        (matched: '', reason: '', q: '', toMatch: true),
      ),
    ];
    return TkSection(
      title: 'Money in by kind',
      inset: 56,
      children: [
        TkListRow(
          key: const ValueKey('kind Income'),
          title: 'Income',
          sub: 'What the business earned',
          subLines: 1,
          semanticsLabel: 'Income, what the business earned: money in less owner’s money, loans, own transfers and money to send back',
          icon: 'b-money-in',
          square: look.teal,
          amountKobo: _int(summary['income_kobo']),
          summary: true,
          chevron: false,
        ),
        for (final (title, sub, icon, kobo, to) in kinds)
          if (kobo > 0) row(title, sub, icon, kobo, to),
      ],
    );
  }
}
