// What an order holds, a line each, in the open look (docs/spec/
// mobile-app-look.md, "One order"): its drawing, what and how many, its
// money; the delivery; the total large. One for both sides: What they
// ordered (the business's) and What you ordered (a person's).

import 'package:flutter/widgets.dart';

import '../kit/icon.dart';
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/shop_art.dart' show TkItemArt;
import '../theme/look.dart';
import '../theme/theme.dart';

/// One line: [n] of [name] ("× 2" after it; nothing when null), what more
/// there is of it, its money ('' for none); [icon] in the drawing's place
/// (the delivery's bike).
typedef OrderLine = ({String name, int? n, String sub, String amount, String? icon});

class OrderLines extends StatelessWidget {
  const OrderLines({super.key, required this.title, required this.lines, required this.total});
  final String title, total;
  final List<OrderLine> lines;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final style = tkText(size: 16.5, weight: 450, lineHeight: 1.3, color: t.text);
    final money = tkOpenAmount(color: t.text);
    // Beside the picture (60) and a long amount a name would break: every
    // amount goes under its name then, so they read alike.
    final room = MediaQuery.sizeOf(context).width - 40 - 60 - 12;
    final below = lines.any((l) {
      if (l.amount.isEmpty) return false;
      return !tkAmountFits(context, l.amount, money) || tkWordsWide(context, l.name, style, word: true) + tkWordsWide(context, l.amount, money) > room;
    });
    Widget line(OrderLine l) => MergeSemantics(
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 9),
        child: Row(
          children: [
            SizedBox(
              width: 46,
              child: l.icon == null ? TkItemArt(l.name) : ExcludeSemantics(child: Center(child: TkIcon(l.icon!, size: 26, stroke: 1.7, duo: true, color: TkLook.of(context).icon))),
            ),
            const SizedBox(width: 14),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text.rich(
                    TextSpan(text: l.name, children: [if (l.n != null) TextSpan(text: ' × ${l.n}', style: TextStyle(color: t.muted))]),
                    style: style,
                  ),
                  if (l.sub.isNotEmpty) Text(l.sub, style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
                  if (below && l.amount.isNotEmpty) FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(l.amount, maxLines: 1, softWrap: false, style: money)),
                ],
              ),
            ),
            if (!below && l.amount.isNotEmpty) ...[const SizedBox(width: 12), Text(l.amount, style: money)],
          ],
        ),
      ),
    );
    return TkSection(
      title: title,
      children: [
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final l in lines) line(l),
            const SizedBox(height: 9),
            const TkOpenLine(),
            const SizedBox(height: 13),
            MergeSemantics(
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: 4),
                child: Row(
                  children: [
                    Text('Total', style: tkText(size: 16, color: t.muted)),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Align(
                        alignment: Alignment.centerRight,
                        child: FittedBox(fit: BoxFit.scaleDown, child: Text(total, maxLines: 1, style: tkOpenAmount(size: 26, weight: 700, color: t.text))),
                      ),
                    ),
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
