// The Sale card (ChatSaleCard.tsx, lib/salecard.ts; decided with the
// founder on 10 December 2026): a sale recorded from the Taskiem chat's
// Sell sheet stays in the chat as a card (a history message of kind
// "sale", its text JSON): how it was paid, the total, what was sold, the
// items now at or under their reorder level, See the sale (the sale's
// page, read again) and Send receipt (its signed link, from the phone's
// share menu; no number asked for or kept).

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:share_plus/share_plus.dart';

import '../api/api.g.dart' hide SalePage;
import '../app/auth.dart';
import '../app/lock.dart' show stepOut;
import '../kit/forms.dart' show errorWords;
import '../kit/mobile.dart' show tkPush;
import '../kit/modal.dart' show showTkToast;
import '../kit/slip.dart';
import '../theme/look.dart' show TkPaperLook;
import '../theme/theme.dart';
import 'sale_page.dart';
import 'words.dart' show naira;

/// A line of the card: what was sold.
typedef SaleCardLine = ({String name, int quantity, String unit, int priceKobo, int lineKobo});

/// What is left of an item the sale sold.
typedef SaleCardLeft = ({String name, int left, int? reorderLevel});

/// A Sale card's text.
class SaleCardData {
  const SaleCardData({required this.saleId, required this.reference, required this.amountKobo, required this.paidHow, required this.lines, required this.left});

  final String saleId;
  final String reference;
  final int amountKobo;
  final String paidHow;
  final List<SaleCardLine> lines;
  final List<SaleCardLeft> left;

  /// The card's text, or null when it is not one.
  static SaleCardData? parse(String text) {
    try {
      final j = jsonDecode(text);
      if (j is! Map || j['sale_id'] is! String || j['reference'] is! String || j['amount_kobo'] is! num || j['lines'] is! List) return null;
      int n(Object? v) => v is num ? v.toInt() : 0;
      return SaleCardData(
        saleId: j['sale_id'] as String,
        reference: j['reference'] as String,
        amountKobo: n(j['amount_kobo']),
        paidHow: j['paid_how'] is String ? j['paid_how'] as String : '',
        lines: [
          for (final l in (j['lines'] as List).whereType<Map>())
            (
              name: '${l['name'] ?? ''}',
              quantity: n(l['quantity']),
              unit: '${l['unit'] ?? ''}',
              priceKobo: n(l['price_kobo']),
              lineKobo: n(l['line_kobo']),
            ),
        ],
        left: [
          for (final l in ((j['left'] as List?) ?? const []).whereType<Map>())
            (name: '${l['name'] ?? ''}', left: n(l['left']), reorderLevel: l['reorder_level'] is num ? (l['reorder_level'] as num).toInt() : null),
        ],
      );
    } on FormatException {
      return null;
    }
  }
}

/// How it was paid, as the Sell sheet says it.
String paidHowWords(String how) => switch (how) {
  'cash' => 'Cash',
  'transfer' => 'Transfer',
  'pos' => 'POS',
  'credit' => 'On credit',
  _ => how,
};

/// What was sold, in one short line: "3 Rice, 25kg bag at ₦48,000"; more
/// lines joined, the rest counted ("…, 1 Garri and 2 more").
String soldWords(List<SaleCardLine> lines, {int most = 2}) {
  if (lines.isEmpty) return '';
  if (lines.length == 1) return '${lines.first.quantity} ${lines.first.name} at ${naira(lines.first.priceKobo)}';
  final shown = [for (final l in lines.take(most)) '${l.quantity} ${l.name}'].join(', ');
  final rest = lines.length - most;
  return rest > 0 ? '$shown and $rest more' : shown;
}

/// The items now at or under their reorder level: "Rice, 25kg bag: 3 left
/// · you reorder at 5".
List<String> lowWords(List<SaleCardLeft> left) => [
  for (final x in left)
    if (x.reorderLevel != null && x.left <= x.reorderLevel!) '${x.name}: ${x.left} left · you reorder at ${x.reorderLevel}',
];

/// The words the receipt is shared with.
String receiptShareWords(String business, String url) => 'Receipt from $business: $url';

/// Hands the receipt's words to the phone's share menu; true when the
/// phone says it was shared (a test stands in for it).
Future<bool> Function(String words) shareSaleReceipt = (words) async {
  final r = await stepOut(() => SharePlus.instance.share(ShareParams(text: words)));
  return r.status == ShareResultStatus.success;
};

class SaleChatCard extends StatefulWidget {
  const SaleChatCard({super.key, required this.auth, required this.card, required this.when, this.onDiary});
  final Auth auth;
  final SaleCardData card;

  /// The stamp: "You, 10:14".
  final String when;

  /// The receipt was shared: its line is in the chat.
  final Future<void> Function()? onDiary;

  @override
  State<SaleChatCard> createState() => _SaleChatCardState();
}

class _SaleChatCardState extends State<SaleChatCard> {
  bool _busy = false;

  Future<void> _seeSale() async {
    setState(() => _busy = true);
    try {
      final r = await widget.auth.api.getSale(id: widget.card.saleId);
      if (!mounted) return;
      unawaited(tkPush<void>(context, SalePage(auth: widget.auth, sale: r.sale.toJson(), backLabel: 'Back to Taskiem')));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _sendReceipt() async {
    setState(() => _busy = true);
    try {
      final r = await widget.auth.api.getSale(id: widget.card.saleId);
      if (r.receiptUrl.isEmpty) {
        if (mounted) showTkToast(context, 'This sale has no receipt to send', error: true);
        return;
      }
      if (!await shareSaleReceipt(receiptShareWords(r.business, r.receiptUrl))) return;
      // Shared: a line in the chat says so.
      await widget.auth.api.postChatDiary(body: PostChatDiaryRequest(where: 'taskiem', text: 'Receipt for ${widget.card.reference} shared'));
      await widget.onDiary?.call();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final paper = TkPaperLook.of(context);
    final c = widget.card;
    final how = paidHowWords(c.paidHow);
    final low = [for (final x in c.left) if (x.reorderLevel != null && x.left <= x.reorderLevel!) x];
    final one = c.lines.length == 1 ? c.lines.first : null;
    final sold = soldWords(c.lines);
    final note = tkText(size: 14, lineHeight: 1.4, color: paper.noteInk);
    return TkSlipFrame(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkSlip(
            torn: true,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Semantics(
                  container: true,
                  label: 'Sale ${c.reference}: ${naira(c.amountKobo)}, $how. $sold${low.isEmpty ? '' : '. ${lowWords(c.left).join('. ')}'}',
                  excludeSemantics: true,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      TkSlipHead(
                        label: 'Sale ${c.reference}',
                        figure: naira(c.amountKobo),
                        end: how.isEmpty ? null : TkStamp(how, tone: switch (c.paidHow) { 'transfer' || 'pos' => TkStampTone.blue, 'credit' => TkStampTone.warn, _ => TkStampTone.good }),
                      ),
                      const TkSlipRule(),
                      if (one != null)
                        TkSlipLine('${one.quantity} ${one.name}', 'at ${naira(one.priceKobo)}')
                      else if (sold.isNotEmpty)
                        Padding(padding: const EdgeInsets.symmetric(vertical: 4), child: Text(sold, style: tkText(size: 14.8, lineHeight: 1.35, color: t.text))),
                    ],
                  ),
                ),
                Align(alignment: Alignment.centerRight, child: Text(widget.when, style: tkText(size: 11.5, lineHeight: 1.35, color: t.muted))),
                TkSlipAnswers([
                  slipAnswer('See the sale', _busy ? null : _seeSale, said: 'See the sale ${c.reference}'),
                  slipAnswer('Send receipt', _busy ? null : _sendReceipt, said: 'Send the receipt for ${c.reference}'),
                ]),
                if (low.isNotEmpty) const SizedBox(height: 4),
              ],
            ),
          ),
          // Running low now: a note stuck to the receipt's foot.
          if (low.isNotEmpty)
            Transform.translate(
              offset: const Offset(0, -5),
              child: Padding(
                padding: const EdgeInsets.only(left: 54, right: 10),
                child: ExcludeSemantics(
                  child: TkSlipNote(
                    answers: false,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        for (final x in low)
                          Text.rich(
                            TextSpan(
                              text: '${x.name}:',
                              style: note.copyWith(fontWeight: FontWeight.w600, fontVariations: const [FontVariation('wght', 640)]),
                              children: [TextSpan(text: ' ${x.left} left. You reorder at ${x.reorderLevel}', style: note)],
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}
