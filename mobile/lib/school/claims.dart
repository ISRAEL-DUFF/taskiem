// A family's "I have paid" claim (docs/schools.md, the family page), as the
// bursar sees it in To match and on the student's page: what the parent
// says they paid, the money someone said was not for an invoice that could
// be it ("Maybe this: ₦30,000 on 3 Dec, marked Donation by Ada Bursar",
// docs/spec/money-in-not-for-an-invoice.md §6.9) with Undo, so the money is
// back in To match to match to the fees; and Dismiss with a reason for a
// claim the school cannot find.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show MoneyExplanationSale;
import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/invoice_match.dart' show channelWords;
import '../chat/money_in.dart' show reasonIcon, undoExplanation, whoDid;
import '../chat/words.dart' show CardTone, naira;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkTextButton;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../theme/look.dart';
import '../kit/open.dart' show TkOpen;
import '../kit/mobile.dart';
import '../kit/sheet.dart' show TkKitField, showTkSheet;
import 'school_words.dart';

/// How the family says it paid.
String claimHowWords(String how) => switch (how) {
  'transfer' => 'transfer',
  'cash' => 'cash',
  'pos' => 'POS',
  _ => 'another way',
};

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
    final done = await showTkSheet<bool>(context, (_) => DismissClaimSheet(auth: widget.auth, claim: _c));
    if (done == true) widget.onDone('The claim of ${naira(kobo(_c['amount_kobo']))} is dismissed.');
  }

  @override
  Widget build(BuildContext context) {
    // To match is in the open look; the school's own pages are not yet.
    final open = TkOpen.on(context);
    final amount = naira(kobo(_c['amount_kobo']));
    final undo = widget.auth.can('invoice.manage');
    final me = widget.auth.me?.user?.id;
    final explained = maps(_c['explained']);
    Widget words(List<Widget> buttons) => Padding(
      padding: EdgeInsets.only(left: open ? 40 : 50),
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
              title: '$amount by ${claimHowWords(str(_c['how']))}',
              sub: claimLine(_c, student: widget.student),
              subLines: 3,
              icon: 'b-query',
              tone: open ? null : CardTone.warn,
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
                  ),
                  if (undo)
                    words([
                      TkTextButton(
                        label: 'Undo',
                        semantics: 'Undo: ${str(x['what_it_was']).replaceAll("'", '’')}, ${naira(kobo(x['amount_kobo']))}. The money goes back to To match',
                        onTap: _busy ? null : () => _undo(x),
                      ),
                    ]),
                ],
              ),
          ],
        ),
        if (widget.auth.schoolManage) words([TkTextButton(label: 'Dismiss', semantics: 'Dismiss the claim of $amount', onTap: _busy ? null : _dismiss)]),
      ],
    );
  }
}

/// Dismiss a claim the school cannot find, with why (POST
/// /v1/schools/claims/{id}/resolve, school.manage). Pops true once done.
class DismissClaimSheet extends StatefulWidget {
  const DismissClaimSheet({super.key, required this.auth, required this.claim});
  final Auth auth;
  final Map<String, dynamic> claim;

  @override
  State<DismissClaimSheet> createState() => _DismissClaimSheetState();
}

class _DismissClaimSheetState extends State<DismissClaimSheet> {
  final _reason = TextEditingController();
  bool _busy = false;
  String? _error;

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

  Future<void> _go() async {
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send('POST', '$schoolApi/claims/${str(widget.claim['id'])}/resolve', body: {'reason': _reason.text.trim()});
      if (mounted) Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Dismiss the claim',
    crumb: '${naira(kobo(widget.claim['amount_kobo']))} the family says it paid',
    action: _busy ? 'Dismissing…' : 'Dismiss it',
    onAction: _busy || _reason.text.trim().isEmpty ? null : _go,
    second: 'Keep it',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(children: [TkKitField(label: 'Why', child: TkTextBox(controller: _reason, max: 300, size: 15, height: 46))]),
      if (_error != null) TkCallout(leading: TkSquare('b-alert', color: TkLook.of(context).red), title: _error!, color: TkLook.of(context).red, subLines: 3),
    ],
  );
}
