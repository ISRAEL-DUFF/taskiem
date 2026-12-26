// A deal on its card (web/src/pages/ChatDeal.tsx, lib/deals.ts), an
// offer's paper slip (docs/spec/mobile-app-look.md, "Paper slips"): the back and forth so far and
// when the offer lapses; and the answers. The seller, on the buyer's offer
// or counter: Accept (for those who set prices, keeping the price for this
// buyer a while), Counter with a total, Decline. The buyer, on the seller's
// counter: Accept it, Counter back, or Cancel the order. Staff accepting
// below the lowest price wait for the owner.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../kit/motion.dart' show TkIn;
import '../kit/open.dart' show TkOpen;
import '../kit/slip.dart';
import '../theme/look.dart' show TkPaperLook;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'cards.dart' show CardActs;
import 'groups.dart' show pickOneOf;
import 'words.dart';

/// deals.ts cardSide: whose card it is (the seller's order, the buyer's
/// purchase).
String cardSide(String doc) => doc == 'purchase' ? 'buyer' : 'seller';

/// Conversation.tsx CardActions: the side that answers a deal on this
/// card, or null when it is not a deal to answer.
String? dealSide(LinkDocCard c) => switch ('${c.doc}:${c.event}') {
  'order:offered' || 'order:countered' => 'seller',
  'purchase:change' when c.wasKobo != null => 'buyer',
  _ => null,
};

/// deals.ts dealOpen: not lapsed.
bool dealOpen(LinkDocCardDeal? d, DateTime now) => d?.until == null || d!.until!.isAfter(now);

/// deals.ts KEEP_CHOICES.
const keepChoices = [(0, 'This order only'), (7, '7 days'), (14, '14 days'), (30, '30 days')];

/// deals.ts dealKobo: naira as people type them, "760k", "1.2m",
/// "₦760,000"; null when it is not one.
int? dealKobo(String text) {
  final t = text.trim().toLowerCase().replaceAll(RegExp(r'[₦,\s]'), '').replaceFirst(RegExp(r'^n(?=\d)'), '');
  final m = RegExp(r'^(\d+(?:\.\d+)?)([km]?)$').firstMatch(t);
  if (m == null) return null;
  final num = m[1]!, suffix = m[2]!;
  if (suffix.isEmpty && !RegExp(r'^\d+(\.\d{1,2})?$').hasMatch(num)) return null;
  final mult = suffix == 'k' ? 1000 : (suffix == 'm' ? 1000000 : 1);
  return (double.parse(num) * mult * 100).round();
}

/// deals.ts offWords: "6% off" (nothing when not under).
String offWords(int amount, int? was) {
  if (was == null || amount >= was) return '';
  final pct = ((was - amount) * 100 / was).round();
  return pct > 0 ? '$pct% off' : 'under';
}

/// deals.ts stepWords: "They offered ₦740,000", "Tunde countered ₦770,000".
String stepWords(LinkDocCardDealStepsItem s, int index, String mine) => '${stepWho(s, index, mine)} ${naira(s.totalKobo)}';

/// Who said a price, and how: "They offered".
String stepWho(LinkDocCardDealStepsItem s, int index, String mine) => '${s.by == mine ? (s.who ?? 'You') : 'They'} ${index == 0 ? 'offered' : 'countered'}';

/// deals.ts lapseWords: "Lapses in 47 hours", "Lapses in 20 minutes",
/// "Lapsed".
String lapseWords(DateTime? until, DateTime now) {
  if (until == null) return '';
  final ms = until.difference(now).inMilliseconds;
  if (ms <= 0) return 'Lapsed';
  final h = ms ~/ 3600000;
  if (h >= 1) return 'Lapses in $h ${h == 1 ? 'hour' : 'hours'}';
  final m = (ms ~/ 60000).clamp(1, 59);
  return 'Lapses in $m ${m == 1 ? 'minute' : 'minutes'}';
}

/// ChatDeal.tsx DealHistory: the last four steps, newest last (ours in
/// pine), then when it lapses.
class DealHistory extends StatelessWidget {
  const DealHistory({super.key, required this.card, required this.now});
  final LinkDocCard card;
  final DateTime now;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final deal = card.deal!;
    final side = cardSide(card.doc);
    final lapse = lapseWords(deal.until, now);
    final steps = deal.steps.length > 4 ? deal.steps.sublist(deal.steps.length - 4) : deal.steps;
    final skipped = deal.steps.length - steps.length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (deal.steps.length > 1)
          Semantics(
            container: true,
            label: 'How ${card.reference} was agreed so far',
            explicitChildNodes: true,
            child: Container(
              // `.tk-deal-history { padding-left: 12px; border-left: 2px solid; gap: 3px }`
              padding: const EdgeInsets.only(left: 12),
              decoration: BoxDecoration(border: Border(left: BorderSide(color: t.border, width: 2))),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  for (var i = 0; i < steps.length; i++) ...[
                    if (i > 0) const SizedBox(height: 3),
                    Text(
                      stepWords(steps[i], skipped + i, side),
                      style: i == steps.length - 1
                          ? tkText(size: 13, weight: 700, color: t.text)
                          : tkText(size: 13, color: steps[i].by == side ? t.tkPineInk : t.muted),
                    ),
                  ],
                ],
              ),
            ),
          ),
        if (lapse.isNotEmpty) ...[
          if (deal.steps.length > 1) const SizedBox(height: 6),
          Text(
            lapse == 'Lapsed' ? 'This offer lapsed: nothing to answer' : lapse,
            style: lapse == 'Lapsed' ? tkText(size: 12, weight: 600, color: t.danger) : tkText(size: 12, color: t.muted),
          ),
        ],
      ],
    );
  }
}

/// How the price of an offer was agreed so far on its slip: the last four
/// prices, dots to each, the newest bold; then when it lapses.
class DealLines extends StatelessWidget {
  const DealLines({super.key, required this.card, required this.now, this.over = false});
  final LinkDocCard card;

  /// Agreed or called off since: it no longer lapses.
  final bool over;
  final DateTime now;

  @override
  Widget build(BuildContext context) {
    final deal = card.deal!;
    final side = cardSide(card.doc);
    final lapse = over ? '' : lapseWords(deal.until, now);
    final steps = deal.steps.length > 4 ? deal.steps.sublist(deal.steps.length - 4) : deal.steps;
    final skipped = deal.steps.length - steps.length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (deal.steps.length > 1)
          Padding(
            padding: const EdgeInsets.only(top: 7),
            child: Semantics(
              container: true,
              label: 'How ${card.reference} was agreed so far',
              explicitChildNodes: true,
              child: Column(
                children: [
                  for (final (i, s) in steps.indexed) MergeSemantics(child: TkSlipLine(stepWho(s, skipped + i, side), naira(s.totalKobo), grey: i < steps.length - 1, strong: i == steps.length - 1)),
                ],
              ),
            ),
          ),
        if (lapse.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 7),
            child: lapse == 'Lapsed' ? TkSlipSays('b-clock', 'This offer lapsed: nothing to answer', ink: TkPaperLook.of(context).bad, size: 13.8) : TkSlipSays('b-clock', lapse, size: 13.8),
          ),
      ],
    );
  }
}

/// ChatDeal.tsx DealActions, on the offer's slip: how long to keep the
/// price, then Accept, Counter and Decline under the seam; Counter opens a
/// price and a word on the slip itself.
class DealSlip extends StatefulWidget {
  const DealSlip({super.key, required this.card, required this.side, required this.acts, required this.now, required this.top, this.view});
  final LinkDocCard card;

  /// "seller" or "buyer"; null: not to be answered (ours, or answered).
  final String? side;
  final CardActs acts;
  final DateTime now;

  /// The slip over its answers.
  final List<Widget> top;
  final TkSlipAnswer? view;

  @override
  State<DealSlip> createState() => _DealSlipState();
}

class _DealSlipState extends State<DealSlip> {
  final _text = TextEditingController();
  final _note = TextEditingController();
  bool _countering = false;
  int _keep = 0;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _text.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _text.dispose();
    _note.dispose();
    super.dispose();
  }

  bool get _seller => widget.side == 'seller';
  String get _id => Uri.encodeComponent(widget.card.id ?? widget.card.reference);
  int get _amount => widget.card.amountKobo ?? 0;

  /// What is wrong with the counter, else "": above what they said, under
  /// the price.
  String _problem(int? kobo) {
    if (_text.text.trim().isEmpty) return '';
    if (kobo == null || kobo <= 0) return 'A price in naira, like 770,000 or 770k.';
    if (_seller && kobo <= _amount) return 'A counter is more than their ${naira(_amount)}.';
    if (!_seller && kobo >= _amount) return 'A counter is under their ${naira(_amount)}.';
    return '';
  }

  Future<void> _run(Future<String?> Function() f) async {
    if (mounted) {
      setState(() {
        _busy = true;
        _error = null;
      });
    }
    try {
      final said = await f();
      if (said != null) widget.acts.said?.call(said);
      try {
        await widget.acts.onDone();
      } on Object {
        // Asked again on the next turn.
      }
    } on ApiError catch (e) {
      _error = e.message;
    } on Offline {
      _error = 'You’re offline. Try again when you’re back online.';
    }
    if (mounted) setState(() => _busy = false);
  }

  Transport get _t => widget.acts.auth.transport;
  String get _ref => widget.card.reference;

  /// The seller's accepts an order: asked first, as anywhere.
  Future<void> _accept() async {
    final ask = widget.acts.askAccept;
    if (_seller && ask != null) {
      setState(() => _busy = true);
      final yes = await ask(
        widget.card,
        note: _keep > 0 ? 'They keep this price for $_keep days.' : null,
        onRead: () {
          if (mounted) setState(() => _busy = false);
        },
      );
      // Said yes: sent, even if the slip was scrolled away meanwhile.
      if (!yes) return;
    }
    await _agree();
  }

  Future<void> _agree() => _run(() async {
    if (_seller) {
      final out = await _t.send('POST', '/v1/trade-orders/$_id/accept', body: _keep > 0 ? {'keep_days': _keep} : const {});
      if (out is Map && out['waiting'] == 'owner') return 'Under your lowest price: $_ref waits for the owner\'s OK';
      return _keep > 0 ? 'Agreed ${naira(_amount)}, kept for them $_keep days' : 'Agreed ${naira(_amount)} on $_ref';
    }
    await _t.send('POST', '/v1/stock/purchases/$_id/accept-change', body: const {});
    return 'Agreed ${naira(_amount)} on $_ref';
  });

  void _counter(int kobo) => _run(() async {
    await _t.send('POST', _seller ? '/v1/trade-orders/$_id/change' : '/v1/stock/purchases/$_id/counter', body: {
      'total_kobo': kobo,
      if (_note.text.trim().isNotEmpty) 'note': _note.text.trim(),
    });
    _countering = false;
    _text.clear();
    _note.clear();
    return 'Counter sent: ${naira(kobo)}';
  });

  Future<void> _decline() async {
    final yes = await (widget.acts.ask?.call(_seller ? 'Decline $_ref?' : 'Cancel $_ref?', _seller ? 'Decline' : 'Cancel the order') ?? Future.value(true));
    if (!yes) return;
    await _run(() async {
      await _t.send('POST', _seller ? '/v1/trade-orders/$_id/decline' : '/v1/stock/purchases/$_id/cancel', body: const {});
      return _seller ? '$_ref declined' : '$_ref cancelled';
    });
  }

  Future<void> _pickKeep() async {
    final picked = await pickOneOf(context, title: 'Keep this price for them', value: '$_keep', choices: [for (final (d, label) in keepChoices) ('$d', label, '')]);
    if (picked != null && mounted) setState(() => _keep = int.parse(picked));
  }

  @override
  Widget build(BuildContext context) {
    final can = widget.acts.auth.can;
    // Lapsed: nothing to answer (the server refuses it too).
    final live = widget.side != null && dealOpen(widget.card.deal, widget.now);
    final mayAct = live && (_seller ? can('storefront.manage|order.handle') : can('storefront.manage'));
    final mayCounter = live && (_seller ? can('storefront.manage|order.handle') : can('table.edit'));
    final setsPrices = live && _seller && can('storefront.manage');
    final countering = _countering && mayCounter;
    final kobo = dealKobo(_text.text);
    final problem = _problem(kobo);
    final ref = widget.card.reference;
    final was = widget.card.wasKobo;
    final off = kobo != null && kobo > 0 && problem.isEmpty && was != null
        ? '${offWords(kobo, was).isEmpty ? 'Their full price' : offWords(kobo, was)}${_seller ? ' your price' : ' their price'}'
        : '';
    final answers = [
      if (countering) ...[
        slipAnswer('Back', _busy ? null : () => setState(() => _countering = false), quiet: true),
        slipAnswer('Send counter', _busy || kobo == null || kobo <= 0 || problem.isNotEmpty ? null : () => _counter(kobo), said: 'Send counter $ref'),
      ] else ...[
        if (mayAct) slipAnswer(_seller ? 'Decline' : 'Cancel', _busy ? null : _decline, said: '${_seller ? 'Decline' : 'Cancel'} $ref', quiet: true),
        if (mayCounter) slipAnswer('Counter', _busy ? null : () => setState(() => _countering = true), said: 'Counter $ref'),
        if (mayAct) slipAnswer('Accept ${naira(_amount)}', _busy ? null : _accept, said: 'Accept ${naira(_amount)} $ref'),
      ],
    ];
    final view = widget.view;
    return TkSlipGrow(
      child: TkSlip(
        under: answers.isEmpty && view == null
            ? null
            : answers.isEmpty
            ? TkSlipFoot(answers: [view!])
            : TkSlipFoot(answers: answers, more: view, spacing: 10),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ...widget.top,
            if (!countering && setsPrices)
              Padding(
                key: const ValueKey('keep'),
                padding: const EdgeInsets.only(top: 3),
                child: Transform.translate(
                  offset: const Offset(0, 5),
                  child: TkSlipPick(label: 'Keep this price for them', value: keepChoices.firstWhere((c) => c.$1 == _keep).$2, onTap: _busy ? null : _pickKeep),
                ),
              ),
            if (countering)
              TkIn(
                key: const ValueKey('counter'),
                duration: const Duration(milliseconds: 280),
                dy: 6,
                child: TkOpen(
                  child: Padding(
                    padding: const EdgeInsets.only(top: 14),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        TkSlipField(
                          label: _seller ? 'Your price for the whole order' : 'Your counter',
                          error: problem,
                          child: TkTextBox(
                            controller: _text,
                            bare: true,
                            money: true,
                            prefix: '₦',
                            autofocus: true,
                            hint: _seller ? '770,000' : '760,000',
                            end: off.isEmpty ? null : TkIn(key: const ValueKey('off'), duration: const Duration(milliseconds: 200), child: Text(off, style: tkText(size: 13.5, lineHeight: 1.35, color: TkTheme.tokens(context).muted))),
                          ),
                        ),
                        const SizedBox(height: 4),
                        TkSlipField(label: 'A word with it (optional)', child: TkTextBox(controller: _note, bare: true, hint: 'Best I can do')),
                      ],
                    ),
                  ),
                ),
              ),
            if (_error != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkSlipSays('b-warn', _error!, ink: TkPaperLook.of(context).bad, live: true, size: 14)),
          ],
        ),
      ),
    );
  }
}
