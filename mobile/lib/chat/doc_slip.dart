// A document's card in a business's chat, as a paper slip (docs/spec/
// mobile-app-look.md, "Paper slips"; the drawings of 26 December 2026): an
// order, an offer, a delivery, an invoice, a payment they say they made.
// Its number and the time, its amount with the state stamped beside it,
// what happened, how the price was agreed, how far it is on a line of
// dots, and under the seam what may be done next, in words.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../kit/slip.dart';
import '../theme/theme.dart';
import 'cards.dart' show CardActs, CardAnswers, noAnswers;
import 'deal.dart';
import 'order_pay_words.dart' show cardRefund;
import 'words.dart';

/// How wide a document's slip is, and one whose answers are longer (a
/// payment to confirm).
const docSlipWidth = 312.0, claimSlipWidth = 318.0;

/// A state's colour as a stamp's.
TkStampTone stampTone(CardTone tone) => switch (tone) {
  CardTone.lime => TkStampTone.good,
  CardTone.warn => TkStampTone.warn,
  CardTone.danger => TkStampTone.bad,
  CardTone.blue => TkStampTone.blue,
  CardTone.plain => TkStampTone.quiet,
};

class DocSlip extends StatelessWidget {
  const DocSlip({super.key, required this.card, required this.lines, required this.mine, required this.now, required this.acts, this.time, this.current, this.pill, this.answers = noAnswers, this.view, this.dealing = false});
  final LinkDocCard card;

  /// The document's newest card, when this one is older: its state shows.
  final LinkDocCard? current;

  /// The state as read live, over what the cards say.
  final CardStatus? pill;

  /// What happened, a line each.
  final List<String> lines;
  final bool mine;
  final DateTime now;
  final CardActs acts;

  /// The time (and a star, once starred), at the top's end.
  final Widget? time;
  final CardAnswers answers;

  /// To its document (View order).
  final TkSlipAnswer? view;

  /// A price to answer: Accept, Counter, Decline.
  final bool dealing;

  @override
  Widget build(BuildContext context) {
    final at = current ?? card;
    final st = pill ?? cardStatus(at, now);
    // Where an order's money is belongs to the slip that tells of it: those
    // before it say only that it is cancelled or refunded.
    final road = cardRefund(at) == null || cardRefund(card) != null;
    final top = <Widget>[
      TkSlipTop(
        label: cardKicker(card),
        time: time,
        figure: card.amountKobo == null ? '' : naira(card.amountKobo!),
        title: card.amountKobo == null ? lines.first : '',
        stamp: st.word,
        tone: stampTone(st.tone),
      ),
      SlipWords(card.amountKobo == null ? lines.sublist(1) : lines, was: (card.wasKobo ?? 0) > (card.amountKobo ?? 0) ? card.wasKobo : null, note: cardNote(card)),
      if (card.deal != null) DealLines(card: card, now: now, over: current != null && current!.deal == null),
      if (st.step case final step? when road) Padding(padding: const EdgeInsets.only(top: 11), child: TkSlipSteps(steps: stepsFor(at), at: step, ahead: true)),
    ];
    final side = dealSide(card);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: cardKicker(card),
      // A deal none of the three steps answer (their counter-offer, to
      // accept) keeps the card's own answers at its foot.
      child: side != null || (card.deal != null && answers.answers.isEmpty)
          ? DealSlip(card: card, side: dealing ? side : null, acts: acts, now: now, top: top, view: view)
          : TkSlipGrow(child: TkSlip(under: docFoot(context, answers, view), child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: top))),
    );
  }
}

/// A document's answers at its slip's foot: View order beside them where
/// they are one line together, else on a row of its own.
Widget? docFoot(BuildContext context, CardAnswers a, TkSlipAnswer? view) {
  if (view == null && a.answers.isEmpty) return null;
  // Large words: each on a line of its own, the way to the document last.
  final apart = a.answers.isEmpty || a.apart || MediaQuery.textScalerOf(context).scale(10) > 11.5;
  if (view != null && (!apart || a.answers.isEmpty)) return TkSlipFoot(answers: [(label: view.label, said: view.said, onTap: view.onTap, quiet: true, icon: null), ...a.answers]);
  // Two long answers a little smaller, to keep the one line.
  final long = a.apart && a.answers.length == 2 && a.answers.fold(0, (n, x) => n + x.label.length) > 32;
  return TkSlipFoot(answers: a.answers, more: view, spacing: a.apart ? 9 : 14, size: long ? 14.2 : 15);
}

/// What happened, quiet, a line each; under them what it was before, and
/// the words sent with it, in ink.
class SlipWords extends StatelessWidget {
  const SlipWords(this.lines, {super.key, this.was, this.note = ''});
  final List<String> lines;
  final int? was;
  final String note;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final quiet = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    if (lines.isEmpty && was == null && note.isEmpty) return const SizedBox.shrink();
    return Padding(
      // Clear of the stamp over them.
      padding: const EdgeInsets.only(top: 7),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (final l in lines) Text(l, style: quiet),
          if (was != null || note.isNotEmpty)
            Text.rich(
              TextSpan(
                children: [
                  if (was != null) TextSpan(text: 'was ${naira(was!)}'),
                  if (was != null && note.isNotEmpty) const TextSpan(text: ' · '),
                  if (note.isNotEmpty) TextSpan(text: '“$note”', style: TextStyle(color: t.text)),
                ],
              ),
              style: quiet,
            ),
        ],
      ),
    );
  }
}
