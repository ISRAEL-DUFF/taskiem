// Money in that is not for an invoice (docs/spec/money-in-not-for-an-invoice.md,
// phase 2 in the app): what money in was, said from To match, a split's
// rest, a leak closed as not a leak and the transaction's own page; the
// five reasons with their meanings, the business's own words as quick
// choices (most used first) and Other… typed; money to send back, sent
// back; what it was on the transaction's page, with Undo; and Money in by
// kind on Money. The server says what was refused with a code: each in
// plain words here. Phase 2's leftovers: a sale with no invoice recorded
// as the sale it was (the items from stock, the stock down), a sale waiting
// for its money offered in To match, and who said it by name. Phase 4
// (recognised on their own): what Taskiem recognises a payment in To match
// as, with Yes and No; Always treat money from this payer as this (owners);
// Recognised by Taskiem on the transaction's page, the rule it followed
// offered to stop after Undo; the settings page is money_in_settings.dart.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show MoneyExplanation, MoneyExplanationSale;
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/forms.dart' show errorWords, nairaKobo, nairaText;
import '../kit/kit.dart' show TkTextButton;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/open.dart';
import '../kit/kit.dart' show TkSmallButton;
import '../kit/open_money.dart';
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet, TkListRow, TkSection, TkTick;
import '../kit/modal.dart' show showTkToast;
import '../kit/open_pay.dart' show TkTaskRing;
import '../kit/sheet.dart' show TkKitField;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure, pickOneOf;
import 'invoices_page.dart' show fmtTime;
import 'words.dart' show naira;

int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';
List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();

const reasonsPath = '/v1/money/reasons';
String explainPath(String entry) => '/v1/money/entries/${Uri.encodeComponent(entry)}/explain';
String explanationPath(String id, String action) => '/v1/money/explanations/${Uri.encodeComponent(id)}/$action';
String salePath(String entry) => '/v1/money/entries/${Uri.encodeComponent(entry)}/sale';
String inRulePath(String id) => '/v1/money/in-rules/${Uri.encodeComponent(id)}';

/// Whether the person is an owner of the business: only an owner says to
/// always treat a payer's money the same way, marks an account as ours,
/// stops a rule or turns recognising off (§11 Q5).
bool isOwner(Auth auth) => (auth.me?.roles as List?)?.contains('owner') ?? false;

/// The longest Other's words and a note may be.
const wordsMax = 60;
const noteMax = 120;

/// A reason as the sheet offers it.
typedef MoneyReason = ({String reason, String label, String meaning});

/// The reasons and Other, shown at once, before the server answers (GET
/// /v1/money/reasons). A payout of our sales is not among them: the server
/// offers it when there are sales it could be of.
const offeredReasons = <MoneyReason>[
  (reason: 'owner_money', label: 'Owner’s money', meaning: 'Put in by the owner or a partner'),
  (reason: 'loan', label: 'A loan', meaning: 'Money borrowed, to be paid back'),
  (reason: 'own_transfer', label: 'From our own account', meaning: 'Moved from another of our accounts'),
  (reason: 'sale', label: 'A sale with no invoice', meaning: 'Paid for something not invoiced'),
  (reason: 'not_ours', label: 'Not ours: to send back', meaning: 'Sent to us by mistake'),
  (reason: 'other', label: 'Other', meaning: 'Your own words; other income'),
];

/// moneyIn.ts cashReasons: what cash entered by hand can be: not a payout
/// of sales, nor money sent by mistake.
List<MoneyReason> cashReasons(List<MoneyReason>? list) => [
  for (final r in list ?? offeredReasons)
    if (r.reason != 'settlement' && r.reason != 'not_ours') r,
];

/// Every reason the app has words for.
const moneyReasons = <MoneyReason>[
  ...offeredReasons,
  (reason: 'settlement', label: 'A payout of our sales', meaning: 'Sales already counted here'),
];

/// A reason's meaning in one short line (premium: never cut): the app's
/// own words for the reasons it knows, else the server's.
String reasonMeaning(MoneyReason r) => moneyReasons.where((x) => x.reason == r.reason).map((x) => x.meaning).firstOrNull ?? r.meaning;

const _reasonIcons = {
  'owner_money': 'b-person',
  'loan': 'b-hand',
  'own_transfer': 'b-swap',
  'settlement': 'b-bank',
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
    reasons: reasons.isEmpty ? offeredReasons : reasons,
    words: [
      for (final w in _maps(r['words']))
        if (_str(w['words']).isNotEmpty) (words: _str(w['words']), uses: _int(w['uses'])),
    ],
    payer: r['payer'] as bool?,
  );
}

/// [payer]: asked of one payment, whether Taskiem knows who paid it.
typedef Reasons = ({List<MoneyReason> reasons, List<({String words, int uses})> words, bool? payer});

/// The reasons one payment ([entry]) can be, or any money, and the
/// business's own words from the server; null when it could not be asked
/// (the app's own reasons stand, with no quick words).
Future<Reasons?> loadReasons(Auth auth, {String entry = ''}) async {
  try {
    return reasonsFrom((await auth.transport.send('GET', reasonsPath, query: entry.isEmpty ? null : {'entry': entry}) as Map).cast<String, dynamic>());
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
    'no_payer' => 'Taskiem was not told who paid this, so it cannot know their money next time.',
    'paired' => 'That payout is already paired with other money from our own account.',
    'stopped' => 'That rule was stopped already: Taskiem no longer marks this payer’s money.',
    'stock_off' => 'Stock is off for this business, or no stock is kept yet. Say it was a sale without the items.',
    'key_used' => 'That was sent before for other money. Try again: it goes as a new sale.',
    'sale_not_waiting' => 'That sale was paid or matched meanwhile: it is not waiting for its money any more.',
    'not_free' => 'This money cannot pay that sale: it is not the sale’s amount, it is a customer’s, or something counts it already.',
    _ => e.message,
  };
}

/// What a person sees once money is explained: "₦30,000 marked as Owner’s
/// money. Undo it on the transaction’s page." [left] is what was left of the
/// payment before: a part of it leaves the rest in To match.
String explainedLine(Object? v, {int? left}) {
  final x = (v as Map?)?.cast<String, dynamic>() ?? const {};
  final rule = x['rule'] != null || (x['explanation'] as Map?)?['rule'] != null;
  return '${naira(_int(x['amount_kobo']))} marked as ${_str(x['what_it_was']).replaceAll("'", '’')}. ${_restStays(left, _int(x['amount_kobo']))}${rule ? 'Their next money will be marked so too. ' : ''}Undo it on the transaction’s page.';
}

/// What is left once a part of a payment is said: it stays in To match.
String _restStays(int? left, int said) => (left ?? 0) > said ? 'The other ${naira(left! - said)} stays in To match. ' : '';

/// What Taskiem recognises a payment in To match as (§4.4): offered with
/// Yes and No, never marked on its own.
typedef Recognised = ({String reason, String words, String note, String whatItWas, String why, String ruleId, String pairedPayout});

/// A payment's `recognised`, or null.
Recognised? recognisedFrom(Object? v) {
  final r = (v as Map?)?.cast<String, dynamic>();
  if (r == null || _str(r['reason']).isEmpty) return null;
  return (
    reason: _str(r['reason']),
    words: _str(r['words']),
    note: _str(r['note']),
    whatItWas: _str(r['what_it_was']).replaceAll("'", '’'),
    why: _str(r['why']).replaceAll("'", '’'),
    ruleId: _str(r['rule_id']),
    pairedPayout: _str(r['paired_payout']),
  );
}

/// Yes: the payment explained as Taskiem recognised it (its reason, words
/// and note, and the payout it pairs with). Answers the line to show.
Future<String> acceptRecognised(Auth auth, String entry, Recognised r) async {
  final x = await auth.transport.send('POST', explainPath(entry), body: {
    'reason': r.reason,
    if (r.words.isNotEmpty) 'words': r.words,
    if (r.note.isNotEmpty) 'note': r.note,
    if (r.pairedPayout.isNotEmpty) 'payout': r.pairedPayout,
  });
  return explainedLine(x);
}

/// At the top of a payment's card in To match: what Taskiem recognises it
/// as, why, and Yes and No (for those who may match money).
class RecognisedRow extends StatelessWidget {
  const RecognisedRow({super.key, required this.recognised, required this.manage, required this.busy, required this.onYes, required this.onNo});
  final Recognised recognised;
  final bool manage;
  final bool busy;
  final VoidCallback onYes;
  final VoidCallback onNo;

  @override
  Widget build(BuildContext context) {
    final r = recognised;
    return TkMaybe(
      key: const ValueKey('recognised'),
      lead: 'Looks like',
      what: r.whatItWas,
      line: r.why,
      semantics: 'Looks like ${r.whatItWas}: ${r.why}',
      actions: [
        if (manage) ...[
          TkSmallButton(label: 'Yes', primary: true, roomy: true, semantics: 'Yes, it was ${r.whatItWas}', onPressed: busy ? null : onYes),
          TkInWords(label: 'No', size: 15, semantics: 'No, it was not ${r.whatItWas}', onTap: busy ? null : onNo),
        ],
      ],
    );
  }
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

  /// A sale recorded with its items: what they come to (the amount's hint).
  int? saleTotal;

  /// Other's words picked from the business's own.
  String words = '';

  /// Other… with words typed.
  bool typing = false;

  /// Always treat money from this payer as this (an owner's; a rule).
  bool always = false;

  void setAlways(bool on) {
    always = on;
    notifyListeners();
  }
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
      if (always && says) 'always': true,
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
  const ExplainFields({super.key, required this.draft, this.reasons = offeredReasons, this.words = const [], this.withAmount = true, this.withNote = true, this.unknown = false, this.unknownWords = const ('I don’t know yet', 'The money stays in To match', 'b-query'), this.title = 'What it was', this.afterReasons});

  /// What [unknown]'s row says, and its mark.
  final (String, String, String) unknownWords;

  /// Over the reasons.
  final String title;
  final ExplainDraft draft;

  /// Under the reasons: more about the one chosen (a sale's items).
  final Widget? afterReasons;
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
          // A leak's sheet has a ring on every choice of it.
          trailing: unknown && TkOpen.on(context) ? TkTaskRing(done: on) : TkTick(on),
          onTap: onTap,
        ),
      );
      final other = reasons.where((r) => r.reason == 'other').firstOrNull;
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkSection(
            title: title,
            inset: 56,
            children: [
              if (unknown)
                choice(key: 'unknown', title: unknownWords.$1, sub: unknownWords.$2, icon: unknownWords.$3, on: d.reason == 'unknown', onTap: () => d.pick('unknown')),
              for (final r in reasons)
                if (r.reason != 'other')
                  choice(key: r.reason, title: r.label, sub: reasonMeaning(r), icon: reasonIcon(r.reason), on: d.reason == r.reason, onTap: () => d.pick(r.reason)),
            ],
          ),
          if (afterReasons != null) ...[const SizedBox(height: 12), afterReasons!],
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
                sub: other == null ? offeredReasons.last.meaning : reasonMeaning(other),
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
                if (withNote) TkKitField(label: 'Note', hint: 'Optional', child: TkTextBox(controller: d.note, hint: d.reason == 'sale' ? 'Paid at the counter' : 'Loan from Mama Bisi', max: noteMax)),
                if (withAmount)
                  TkKitField(
                    label: 'Amount',
                    hint: d.left == null ? null : (d.saleTotal != null ? 'The items come to ${naira(d.saleTotal!)} · ${naira(d.left!)} left' : 'What is left: ${naira(d.left!)}'),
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
/// [payer]: the payment names who paid it, so an owner may say to always
/// treat their money this way.
Future<String?> showExplainSheet(BuildContext context, Auth auth, {required String entry, required int? left, String what = '', bool payer = true}) =>
    showTkOpenSheet<String>(context, (_) => ExplainSheet(auth: auth, entry: entry, left: left, what: what, payer: payer));

/// Not for an invoice…: what money in was.
class ExplainSheet extends StatefulWidget {
  const ExplainSheet({super.key, required this.auth, required this.entry, required this.left, this.what = '', this.payer = true});
  final Auth auth;
  final String entry;
  final int? left;

  /// The payment names who paid it: an owner may tick Always.
  final bool payer;

  /// The payment in a few words, under the title ("Payment").
  final String what;

  @override
  State<ExplainSheet> createState() => _ExplainSheetState();
}

class _ExplainSheetState extends State<ExplainSheet> {
  late final _draft = ExplainDraft(left: widget.left);
  List<MoneyReason> _reasons = offeredReasons;
  List<({String words, int uses})> _words = const [];
  bool _tried = false;
  bool _busy = false;
  String? _error;

  // Record it as a sale (Q9): the items sold, from stock, each its
  // quantity and price. One key per sale: Try again, after no answer, a
  // 429 or the server failing, sends the same one, so it is recorded once.
  bool _record = false;
  List<Map<String, dynamic>>? _items;
  String? _itemsError;
  final _lines = <SaleLine>[];
  final _key = RequestKey(prefix: 'sale');
  bool _again = false;
  String _auto = '';

  /// Where a sale can be recorded with its items: the Stock area on, and
  /// the person may change stock as well as match money.
  bool get _canRecord => widget.auth.me?.areas?['stock'] != false && widget.auth.can('table.edit') && widget.auth.can('invoice.manage');

  /// Stock is kept here, but it is not theirs to change.
  bool get _stockIsOthers => widget.auth.me?.areas?['stock'] != false && !widget.auth.can('table.edit');

  bool get _recording => _record && _draft.reason == 'sale' && _canRecord;

  /// Always treat money from this payer as this: an owner's, where the
  /// payment names its payer, for what is said (not a sale recorded).
  bool get _canAlways => (_payer ?? widget.payer) && isOwner(widget.auth) && _draft.says && !_recording;

  /// Whether Taskiem knows who paid, as the server says it; null not said.
  bool? _payer;

  @override
  void initState() {
    super.initState();
    _draft.addListener(() => setState(() {}));
    _auto = _draft.amount.text;
    _load();
  }

  Future<void> _load() async {
    final r = await loadReasons(widget.auth, entry: widget.entry);
    if (r != null && mounted) setState(() => (_reasons = r.reasons, _words = r.words, _payer = r.payer));
  }

  Future<void> _loadItems() async {
    if (_items != null) return;
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/stock') as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_items = saleItems(_maps(r['items'])), _itemsError = null));
    } on Object catch (e) {
      if (mounted) setState(() => _itemsError = errorWords(e));
    }
  }

  @override
  void dispose() {
    for (final l in _lines) {
      l.dispose();
    }
    _draft.dispose();
    super.dispose();
  }

  /// The amount follows what the items come to, until it is typed.
  void _follow() {
    final total = saleTotal(_lines);
    _draft.saleTotal = _recording ? total : null;
    if (_recording && total != null && total > 0 && _draft.amount.text == _auto) {
      _auto = nairaText(total);
      _draft.amount.text = _auto;
    }
    setState(() {});
  }

  void _setRecord(bool on) {
    setState(() => (_record = on, _error = null));
    if (on) _loadItems();
    _follow();
  }

  Future<void> _addItem() async {
    final items = _items ?? const [];
    final id = await pickOneOf(
      context,
      title: 'What was sold',
      open: true,
      searchHint: items.length > 8 ? 'Search your stock' : null,
      choices: [
        for (final it in items)
          if (!_lines.any((l) => l.item['id'] == it['id'])) (_str(it['id']), saleItemName(it), saleItemLine(it)),
      ],
    );
    if (id == null || !mounted) return;
    final it = items.firstWhere((x) => x['id'] == id);
    final line = SaleLine(it)..addListener(_follow);
    setState(() => _lines.add(line));
    _follow();
  }

  void _remove(SaleLine l) {
    setState(() => _lines.remove(l));
    l.dispose();
    _follow();
  }

  String? _why() {
    final p = _draft.problem();
    if (p != null || !_recording) return p;
    return saleProblem(_lines);
  }

  Future<void> _save() async {
    setState(() => _tried = true);
    if (_why() != null) return;
    setState(() => (_busy = true, _error = null));
    if (_recording) return _sell();
    try {
      if (!_canAlways) _draft.always = false;
      final r = await widget.auth.transport.send('POST', explainPath(widget.entry), body: _draft.body());
      if (mounted) Navigator.of(context).pop(explainedLine(r, left: widget.left));
    } on Object catch (e) {
      if (mounted) setState(() => (_error = explainRefusal(e), _busy = false));
    }
  }

  Future<void> _sell() async {
    final body = saleBody(_lines, amount: nairaKobo(_draft.amount.text)!, note: _draft.note.text);
    try {
      final r = await widget.auth.transport.send('POST', salePath(widget.entry), body: body, headers: {'Idempotency-Key': _key.of(body)});
      _key.done();
      if (mounted) Navigator.of(context).pop(soldLine(r, left: widget.left));
    } on ApiError catch (e) {
      // Refused: the next try is a new request. No answer, too many or the
      // server failing: the same key, so it is recorded once.
      final again = e.status == 429 || e.status >= 500;
      if (!again) _key.done();
      if (mounted) setState(() => (_error = explainRefusal(e), _again = again, _busy = false));
    } on Object catch (e) {
      if (mounted) setState(() => (_error = explainRefusal(e), _again = true, _busy = false));
    }
  }

  Widget _saleChoice() {
    final look = TkLook.of(context);
    Widget way(bool v, String title, String sub, String icon) => Semantics(
      selected: _record == v,
      child: TkListRow(
        key: ValueKey('sale ${v ? 'record' : 'say'}'),
        title: title,
        sub: sub,
        icon: icon,
        square: look.teal,
        chevron: false,
        semanticsLabel: '$title. $sub',
        trailing: TkTick(_record == v),
        onTap: () => _setRecord(v),
      ),
    );
    final items = _items;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSection(
          title: 'The sale',
          inset: 56,
          children: [
            way(false, 'Just say it was a sale', 'Counted as sales; stock unchanged', 'b-bag'),
            way(true, 'Record what was sold', 'Pick the items; your stock goes down', 'b-box'),
          ],
        ),
        if (_record) ...[
          for (final l in _lines) ...[
            const SizedBox(height: 12),
            TkFormGroup(
              title: saleItemName(l.item),
              children: [
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(child: TkKitField(label: 'How many', child: TkTextBox(controller: l.quantity, digits: 4))),
                    const SizedBox(width: 10),
                    Expanded(flex: 2, child: TkKitField(label: 'Price each', child: TkTextBox(controller: l.price, money: true, prefix: '₦'))),
                  ],
                ),
                Align(
                  alignment: Alignment.centerLeft,
                  child: TkTextButton(label: 'Remove', semantics: 'Remove ${saleItemName(l.item)}', danger: true, onTap: () => _remove(l)),
                ),
              ],
            ),
          ],
          const SizedBox(height: 12),
          if (_itemsError != null)
            _refused(context, _itemsError!)
          else
            TkSection(
              inset: 56,
              children: [
                TkListRow(
                  key: const ValueKey('sale add'),
                  title: _lines.isEmpty ? 'Add what was sold' : 'Add another item',
                  sub: items == null ? 'Loading your stock…' : (items.isEmpty ? 'Nothing in your stock to sell yet' : ''),
                  subLines: 1,
                  icon: 'b-plus',
                  square: look.teal,
                  chevron: false,
                  onTap: items == null || items.isEmpty ? null : _addItem,
                ),
              ],
            ),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final problem = _why();
    final total = _recording ? saleTotal(_lines) : null;
    return TkFormSheet(
      title: 'Not for an invoice',
      crumb: [if (widget.left != null) '${naira(widget.left!)} left', if (widget.what.isNotEmpty) widget.what].join(' · '),
      foot: _recording && total != null && total > 0 ? '${saleCount(_lines)} · ${naira(total)}' : null,
      action: _busy ? 'Saving…' : (_again ? 'Try again' : (_recording ? 'Record the sale' : 'Save')),
      onAction: _busy ? null : _save,
      children: [
        ExplainFields(
          draft: _draft,
          reasons: _reasons,
          words: _words,
          afterReasons: _draft.reason != 'sale'
              ? null
              : _canRecord
              ? _saleChoice()
              : _stockIsOthers
              ? const TkQuiet('Someone who may change your stock can also record what was sold, so the stock goes down.')
              : null,
        ),
        if (_canAlways)
          TkSection(
            inset: 56,
            children: [
              Semantics(
                selected: _draft.always,
                child: TkListRow(
                  key: const ValueKey('always'),
                  title: 'Always treat money from this payer as this',
                  titleLines: 2,
                  sub: 'Taskiem marks their next money so; stop it in Money’s settings',
                  subLines: 2,
                  icon: 'b-check-ring',
                  square: TkLook.of(context).teal,
                  chevron: false,
                  semanticsLabel: 'Always treat money from this payer as this. Taskiem marks their next money so',
                  trailing: TkTick(_draft.always),
                  onTap: () => _draft.setAlways(!_draft.always),
                ),
              ),
            ],
          ),
        if (_tried && problem != null) _problem(context, problem),
        if (_error != null) _refused(context, _error!),
      ],
    );
  }
}

// --- Record it as a sale (Q9) ---

/// What can be sold from stock: products on sale (not a material, not a
/// product sold in sizes, whose sizes are each their own item).
List<Map<String, dynamic>> saleItems(List<Map<String, dynamic>> items) => [
  for (final x in items)
    if (x['material'] != true && x['available'] != false && ((x['choices'] as List?)?.length ?? 0) == 0) x,
];

/// An item's name, with its size or colour: "Ankara shirt (L)".
String saleItemName(Map<String, dynamic> it) {
  final v = (it['variant'] as Map?)?.values.whereType<String>().where((w) => w.isNotEmpty).join(', ') ?? '';
  return v.isEmpty ? _str(it['name']) : '${_str(it['name'])} ($v)';
}

/// Its price and how many are left: "₦45,000 a bag · 20 left".
String saleItemLine(Map<String, dynamic> it) {
  final price = (it['price_kobo'] as num?)?.toInt();
  final unit = _str(it['unit']);
  final stock = (it['stock'] as num?)?.toInt();
  return [
    price == null ? 'No price yet' : '${naira(price)}${unit.isEmpty ? '' : ' a $unit'}',
    if (stock != null) stock <= 0 ? 'none left' : '$stock left',
  ].join(' · ');
}

/// One item of a sale: how many, at what price (the item's, to start).
class SaleLine extends ChangeNotifier {
  SaleLine(this.item)
    : quantity = TextEditingController(text: '1'),
      price = TextEditingController(text: item['price_kobo'] == null ? '' : nairaText((item['price_kobo'] as num).toInt())) {
    quantity.addListener(notifyListeners);
    price.addListener(notifyListeners);
  }
  final Map<String, dynamic> item;
  final TextEditingController quantity;
  final TextEditingController price;

  int? get count => int.tryParse(quantity.text.trim());
  int? get priceKobo => nairaKobo(price.text);

  @override
  void dispose() {
    quantity.dispose();
    price.dispose();
    super.dispose();
  }
}

/// What the lines come to; null while one is not a number.
int? saleTotal(List<SaleLine> lines) {
  var sum = 0;
  for (final l in lines) {
    final n = l.count;
    final p = l.priceKobo;
    if (n == null || p == null) return null;
    sum += n * p;
  }
  return sum;
}

/// "3 things", "1 thing".
String saleCount(List<SaleLine> lines) {
  final n = lines.fold<int>(0, (a, l) => a + (l.count ?? 0));
  return n == 1 ? '1 thing' : '$n things';
}

/// Why the sale cannot be recorded yet, or null.
String? saleProblem(List<SaleLine> lines) {
  if (lines.isEmpty) return 'Add what was sold.';
  for (final l in lines) {
    final name = saleItemName(l.item);
    if ((l.count ?? 0) <= 0) return 'Say how many $name were sold.';
    if (l.priceKobo == null || l.priceKobo! < 0) return 'Give $name its price as naira, like 4,500.';
  }
  return null;
}

/// What is sent: each line with its price, the amount always (the price
/// and the money can differ), the note when there is one.
Map<String, Object> saleBody(List<SaleLine> lines, {required int amount, String note = ''}) => {
  'lines': [
    for (final l in lines) {'item_id': _str(l.item['id']), 'quantity': l.count!, 'price_kobo': l.priceKobo!},
  ],
  'amount_kobo': amount,
  if (note.trim().isNotEmpty) 'note': note.trim(),
};

/// Once recorded: "₦12,000 recorded as sale S-7QX4KD: 2 bags Rice. Undo
/// it on the transaction’s page."
String soldLine(Object? v, {int? left}) {
  final r = (v as Map?)?.cast<String, dynamic>() ?? const {};
  final x = (r['explanation'] as Map?)?.cast<String, dynamic>() ?? const {};
  final sale = (x['sale'] as Map?)?.cast<String, dynamic>() ?? (r['sale'] as Map?)?.cast<String, dynamic>() ?? const {};
  final ref = _str(sale['reference']);
  final items = _str(sale['items']);
  return '${naira(_int(x['amount_kobo']))} recorded as ${ref.isEmpty ? 'a sale' : 'sale $ref'}${items.isEmpty ? '' : ': $items'}. ${_restStays(left, _int(x['amount_kobo']))}Undo it on the transaction’s page.';
}

/// The sale waiting for its money that To match offers (§4.4), taken: the
/// money matched to it whole. One key per sale offered, as recording one.
Future<String> takeOfferedSale(Auth auth, String entry, Map<String, dynamic> sale, RequestKey key) async {
  final body = {'sale_id': _str(sale['id'])};
  try {
    await auth.transport.send('POST', salePath(entry), body: body, headers: {'Idempotency-Key': key.of(body)});
    key.done();
  } on ApiError catch (e) {
    if (e.status != 429 && e.status < 500) key.done();
    rethrow;
  }
  return '${naira(_int(sale['amount_kobo']))} matched to sale ${_str(sale['reference'])}.';
}

/// The offered sale in words: "2 bags Rice · recorded at 10:15".
String offeredSaleLine(Map<String, dynamic> sale) {
  final at = DateTime.tryParse(_str(sale['sold_at']));
  final l = at?.toUtc().add(const Duration(hours: 1));
  return [
    if (_str(sale['items']).isNotEmpty) _str(sale['items']),
    if (l != null) 'recorded at ${'${l.hour}'.padLeft(2, '0')}:${'${l.minute}'.padLeft(2, '0')}',
  ].join(' · ');
}

/// Money to send back, sent back: by the payout Taskiem found, or from the
/// bank (a note). Answers the line to show, or null.
Future<String?> showSentBackSheet(BuildContext context, Auth auth, Map<String, dynamic> x) =>
    showTkOpenSheet<String>(context, (_) => SentBackSheet(auth: auth, explanation: x));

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
            if (_offered.isNotEmpty) way('payout', 'The payout Taskiem found', 'A payout of $amount within 14 days', 'b-money-out'),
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
/// A sale recorded from it is asked about first: the sale is undone too and
/// its stock comes back.
Future<bool> undoExplanation(BuildContext context, Auth auth, String id, {MoneyExplanationSale? sale}) async {
  if (sale != null) {
    final yes = await askSure(
      context,
      title: 'Undo sale ${sale.reference}?',
      body: 'The money goes back to To match, and what was sold (${sale.items}) comes back into your stock.',
      ok: 'Undo the sale',
      icon: 'undo',
      cancel: 'Keep it',
    );
    if (!yes || !context.mounted) return false;
  }
  try {
    await auth.transport.send('POST', explanationPath(id, 'undo'), body: const {});
    if (context.mounted) showTkToast(context, sale != null ? 'Undone: the money is back in To match and the stock is back.' : 'Undone: the money is back in To match.');
    return true;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, explainRefusal(e), error: true);
    return false;
  }
}

/// After Undo of what a payer's rule marked, while the rule still marks
/// money: an owner is asked whether to stop it (§4). True when stopped.
Future<bool> offerStopRule(BuildContext context, Auth auth, MoneyExplanation x) async {
  final rule = x.ruleId ?? '';
  if (rule.isEmpty || x.ruleOpen != true || !isOwner(auth)) return false;
  final yes = await askSure(
    context,
    title: 'Stop treating money from this payer this way?',
    body: 'Taskiem stops marking their money as ${x.whatItWas.replaceAll("'", '’')}. What it marked before stays as it is.',
    ok: 'Stop the rule',
    cancel: 'Keep it',
    danger: true,
    icon: 'b-money-in',
  );
  if (!yes || !context.mounted) return false;
  return stopInRule(context, auth, rule);
}

/// Stops a payer's rule; says what happened in a toast. True when stopped.
Future<bool> stopInRule(BuildContext context, Auth auth, String id) async {
  try {
    await auth.transport.send('DELETE', inRulePath(id));
    if (context.mounted) showTkToast(context, 'Stopped: Taskiem no longer marks this payer’s money.');
    return true;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, explainRefusal(e), error: true);
    return false;
  }
}

/// Who did it, in words: you, Taskiem, or a member (the money log keeps
/// a person's id); [name] the server's name for them (by_name), when it
/// gave one.
String whoDid(String actor, String? me, {String? name}) {
  if (actor.isEmpty) return '';
  if (me != null && actor == me) return 'you';
  if ((name ?? '').trim().isNotEmpty) return name!.trim();
  if (actor.startsWith('system:')) return 'Taskiem';
  if (actor.startsWith('key:')) return 'an API key';
  return 'a member';
}

/// Who said it: Recognised by Taskiem, a rule, or the person by name.
String whoSaid(MoneyExplanation x, {String? me}) {
  if (x.how == 'recognised') return 'Recognised by Taskiem';
  if (x.how == 'rule') return 'Recognised by Taskiem';
  return 'Said by ${whoDid(x.by, me, name: x.byName)}';
}

String _day(DateTime at) => fmtTime(at.toUtc().toIso8601String());

/// The line under what it was: the sale it was recorded as, the note, who
/// said it and when; undone or sent back, by whom.
String explanationLine(MoneyExplanation x, {String? me}) {
  final undoneBy = whoDid(x.undoneBy ?? '', me, name: x.undoneByName);
  final sent = x.sentBack;
  final sentBy = sent == null ? '' : whoDid(sent.by, me, name: sent.byName);
  return [
    if (x.sale != null) 'Sale ${x.sale!.reference}${x.sale!.items.isEmpty ? '' : ': ${x.sale!.items}'}',
    if ((x.note ?? '').isNotEmpty) x.note!,
    if ((x.why ?? '').isNotEmpty) x.why!.replaceAll("'", '’'),
    '${whoSaid(x, me: me)}, ${_day(x.at)}',
    if (x.undoneAt != null) 'undone by ${undoneBy.isEmpty ? 'a member' : undoneBy}, ${_day(x.undoneAt!)}${x.sale != null ? ', the stock back' : ''}',
    if (sent != null) 'sent back${sentBy.isEmpty ? '' : ' by $sentBy'} ${_day(sent.at)}${(sent.note ?? '').isNotEmpty ? ': ${sent.note}' : ''}',
  ].join(' · ');
}

/// The transaction's What it was: each explanation, who said it and when,
/// with Undo (for those who may match money); an undone one says so.
class WhatItWasSection extends StatelessWidget {
  const WhatItWasSection({super.key, required this.list, required this.manage, required this.onUndo, this.me, this.onPayout});
  final List<MoneyExplanation> list;

  /// Opens the payout money from our own account was paired with.
  final void Function(String payout)? onPayout;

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
                subLines: x.sale != null || (x.why ?? '').isNotEmpty ? 4 : 3,
                icon: reasonIcon(x.reason),
                square: look.teal,
                chevron: false,
                amountKobo: x.amountKobo,
                status: x.undoneAt != null ? 'Undone' : (x.sentBack != null ? 'Sent back' : null),
              ),
              if ((manage && x.undoneAt == null && x.sentBack == null) || ((x.pairedPayout ?? '').isNotEmpty && onPayout != null))
                Padding(
                  // Under the row's own words.
                  padding: EdgeInsets.only(left: TkOpen.on(context) ? 42 : 50),
                  child: Align(
                    alignment: Alignment.centerLeft,
                    child: Wrap(
                      spacing: 8,
                      children: [
                        if (manage && x.undoneAt == null && x.sentBack == null)
                          TkTextButton(
                            label: x.sale != null ? 'Undo the sale' : 'Undo',
                            semantics: x.sale != null
                                ? 'Undo sale ${x.sale!.reference}: the stock comes back'
                                : 'Undo: ${x.whatItWas.replaceAll("'", '’')}',
                            onTap: () => onUndo(x),
                          ),
                        // Paired with the payout that sent it to our own
                        // account: the two cancel in the books.
                        if ((x.pairedPayout ?? '').isNotEmpty && onPayout != null)
                          TkTextButton(label: 'The payout it came from', semantics: 'Open the payout this money came from', onTap: () => onPayout!(x.pairedPayout!)),
                      ],
                    ),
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
typedef KindOpen = ({String matched, String reason, String q, String sales, bool toMatch});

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
      // Other's own words are the line itself (premium: two lines, never cut).
      subLines: title == 'Other' && top.length > 1 ? 2 : 1,
      icon: icon,
      square: look.teal,
      amountKobo: kobo,
      summary: true,
      chevron: to != null,
      onTap: to == null ? null : () => onOpen(to),
    );
    KindOpen reason(String r) => (matched: '', reason: r, q: '', sales: '', toMatch: false);
    final kinds = <(String, String, String, int, KindOpen?)>[
      ('Invoices and orders', 'Paid what customers owe', 'b-receipt', _int(k['invoices_and_orders_kobo']), (matched: 'yes', reason: '', q: '', sales: '', toMatch: false)),
      // Every sale (sales=all): takings, counter sales, sales with no invoice.
      ('Sales', 'Takings, sales with no invoice', 'b-bag', _int(k['sales_kobo']), (matched: '', reason: '', q: '', sales: 'all', toMatch: false)),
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
        (matched: '', reason: '', q: '', sales: '', toMatch: true),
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
