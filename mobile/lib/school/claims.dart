// A family's "I have paid" claim (docs/schools.md, the family page), as the
// bursar sees it in To match and on the student's page: what the parent
// says they paid, the money someone said was not for an invoice that could
// be it ("Maybe this: ₦30,000 on 3 Dec, marked Donation by Ada Bursar",
// docs/spec/money-in-not-for-an-invoice.md §6.9) with Undo, so the money is
// back in To match to match to the fees; and Dismiss with a reason for a
// claim the school cannot find, which the family is sent.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show MoneyExplanationSale;
import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/invoice_match.dart' show channelWords;
import '../chat/money_in.dart' show reasonIcon, undoExplanation, whoDid;
import '../chat/words.dart' show naira;
import '../kit/kit.dart' show TkTextButton;
import '../kit/open.dart' show TkInWords;
import '../kit/open_money.dart' show TkSending, showTkOpenSheet;
import '../kit/mobile.dart';
import '../kit/sheet.dart' show TkKitField;
import 'school_words.dart';

/// How the family says it paid.
String claimHowWords(String how) => switch (how) {
  'transfer' => 'transfer',
  'cash' => 'cash',
  'pos' => 'POS',
  _ => 'another way',
};

/// "₦30,000 by transfer", "₦2,500 in cash".
String claimAmountWords(Map<String, dynamic> c) {
  final how = str(c['how']);
  return '${naira(kobo(c['amount_kobo']))} ${how == 'cash' ? 'in ' : (how == 'transfer' || how == 'pos' ? 'by ' : '')}${claimHowWords(how)}';
}

/// The claim's line: who (in To match), when it was paid, its reference
/// and note.
String claimLine(Map<String, dynamic> c, {bool student = true}) {
  final name = str(c['name']);
  final adm = str(c['student']).isNotEmpty ? str(c['student']) : str(c['admission_number']);
  return [
    if (student) [if (name.isNotEmpty) name, if (adm.isNotEmpty) adm].join(', '),
    if (student && str(c['class']).isNotEmpty) str(c['class']),
    'paid on ${dayWords(str(c['paid_on']))}',
    if (str(c['reference']).isNotEmpty) 'ref ${str(c['reference'])}',
    if (str(c['note']).isNotEmpty) str(c['note']),
  ].where((w) => w.isNotEmpty).join(' · ');
}

/// "Maybe this: ₦30,000 on 3 Dec".
String explainedTitle(Map<String, dynamic> x) => 'Maybe this: ${naira(kobo(x['amount_kobo']))} on ${dayWords(str(x['received_at']), weekday: false)}';

/// "Marked as Donation by Ada Bursar · Paystack (main) · TRF-12".
String claimExplainedLine(Map<String, dynamic> x, {String? me}) {
  final who = whoDid(str(x['by']), me, name: x['by_name'] as String?);
  final whole = x['entry_amount_kobo'] is num && kobo(x['entry_amount_kobo']) != kobo(x['amount_kobo']) ? 'part of ${naira(kobo(x['entry_amount_kobo']))}' : '';
  return [
    'Marked as ${str(x['what_it_was']).replaceAll("'", '’')}${who.isEmpty ? '' : ' by $who'}',
    whole,
    if (str(x['channel']).isNotEmpty) channelWords(str(x['channel'])),
    if (str(x['reference']).isNotEmpty) str(x['reference']),
  ].where((w) => w.isNotEmpty).join(' · ');
}

/// One claim: what the family says it paid, the money that could be it
/// with Undo (invoice.manage), and Dismiss (school.manage). [onDone] gets
/// what happened, to say, once something changed.
class ClaimCard extends StatefulWidget {
  const ClaimCard({super.key, required this.auth, required this.claim, required this.onDone, this.student = true});
  final Auth auth;
  final Map<String, dynamic> claim;
  final void Function(String line) onDone;

  /// Whose claim it is, said in its line (To match); not on the student's
  /// own page.
  final bool student;

  @override
  State<ClaimCard> createState() => _ClaimCardState();
}

class _ClaimCardState extends State<ClaimCard> {
  bool _busy = false;

  Map<String, dynamic> get _c => widget.claim;

  Future<void> _undo(Map<String, dynamic> x) async {
    setState(() => _busy = true);
    final sale = x['sale'] is Map ? MoneyExplanationSale.fromJson((x['sale'] as Map).cast<String, dynamic>()) : null;
    final done = await undoExplanation(context, widget.auth, str(x['id']), sale: sale);
    if (!mounted) return;
    setState(() => _busy = false);
    if (done) widget.onDone('${naira(kobo(x['amount_kobo']))} is back in To match: match it to the student’s fees.');
  }

  Future<void> _dismiss() async {
    final done = await showTkOpenSheet<String>(context, (_) => DismissClaimSheet(auth: widget.auth, claim: _c));
    if (done != null) widget.onDone(done);
  }

  String _undoSaid(Map<String, dynamic> x) => 'Undo: ${str(x['what_it_was']).replaceAll("'", '’')}, ${naira(kobo(x['amount_kobo']))}. The money goes back to To match';

  @override
  Widget build(BuildContext context) {
    final amount = naira(kobo(_c['amount_kobo']));
    final undo = widget.auth.can('invoice.manage');
    final me = widget.auth.me?.user?.id;
    final explained = maps(_c['explained']);
    Widget words(List<Widget> buttons) => Padding(
      padding: const EdgeInsets.only(left: 40),
      child: Wrap(spacing: 8, children: buttons),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSection(
          inset: 56,
          children: [
            TkListRow(
              key: ValueKey('claim ${_c['id']}'),
              title: claimAmountWords(_c),
              sub: claimLine(_c, student: widget.student),
              subLines: 3,
              icon: 'b-query',
              chevron: false,
            ),
            for (final x in explained)
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  TkListRow(
                    key: ValueKey('claim explained ${x['id']}'),
                    title: explainedTitle(x),
                    sub: claimExplainedLine(x, me: me),
                    subLines: 3,
                    icon: reasonIcon(str(x['reason'])),
                    chevron: false,
                    // On the student's own page it stands at the row's end.
                    trailing: undo && !widget.student ? TkInWords(label: 'Undo', semantics: _undoSaid(x), size: 15, onTap: _busy ? null : () => _undo(x)) : null,
                  ),
                  if (undo && widget.student)
                    words([
                      TkTextButton(
                        label: 'Undo',
                        semantics: _undoSaid(x),
                        onTap: _busy ? null : () => _undo(x),
                      ),
                    ]),
                ],
              ),
          ],
        ),
        if (widget.auth.schoolManage) words([TkTextButton(label: 'Dismiss', danger: !widget.student, semantics: 'Dismiss the claim of $amount', onTap: _busy ? null : _dismiss)]),
      ],
    );
  }
}

/// Dismiss a claim the school cannot find, with why (POST
/// /v1/schools/claims/{id}/resolve, school.manage). The family is sent the
/// reason once. Pops what was done, in words.
class DismissClaimSheet extends StatefulWidget {
  const DismissClaimSheet({super.key, required this.auth, required this.claim});
  final Auth auth;
  final Map<String, dynamic> claim;

  @override
  State<DismissClaimSheet> createState() => _DismissClaimSheetState();
}

class _DismissClaimSheetState extends State<DismissClaimSheet> with TkSending {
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

  Future<void> _go() => sending(() async {
    final r = mapOf(await widget.auth.transport.send('POST', '$schoolApi/claims/${str(widget.claim['id'])}/resolve', body: {'reason': _reason.text.trim()}));
    final sent = mapOf(r?['sent']);
    final what = 'The claim of ${naira(kobo(widget.claim['amount_kobo']))} is dismissed';
    if (sent == null) return '$what.';
    final not = notReached(sent);
    return not == null ? '$what, and the family is told.' : '$what. $not';
  });

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    title: 'Dismiss what they said?',
    crumb: '${claimAmountWords(widget.claim)} · ${dayWords(str(widget.claim['paid_on']))}',
    wrong: error,
    danger: true,
    action: busy ? 'Dismissing…' : 'Dismiss it',
    onAction: busy || _reason.text.trim().isEmpty ? null : _go,
    secondUnder: true,
    second: 'Keep it',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(children: [TkKitField(label: 'Why', hint: 'The family reads this: it is sent to their guardians, and shown on their page.', child: TkTextBox(controller: _reason, max: 300, lines: 2))]),
    ],
  );
}
