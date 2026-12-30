// A live card (web/src/pages/ChatLiveCard.tsx; chat.css .tk-live): a
// product or a service tagged in a message, with what is true now: the
// price on the conversation's price list today (and what it was when
// tagged), our own stock of it, and Order when we buy from them.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../kit/icon.dart';
import '../kit/modal.dart';
import '../kit/slip.dart';
import '../kit/mobile.dart' show tkInitials;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'tags.dart';
import 'words.dart';

/// ChatLiveCard.tsx liveMention: the first product or service tagged.
LinkMention? liveTag(List<LinkMention>? mentions) => mentions?.where((m) => m.kind == 'item' || m.kind == 'service').firstOrNull;

/// It is clipped to the message that names it, a paper slip under it
/// (docs/spec/mobile-app-look.md, "Paper slips").
class LiveCard extends StatelessWidget {
  const LiveCard({super.key, required this.m, required this.items, required this.whose, required this.stock, this.onOrder, this.mine = false});

  /// Under our own message, at our side.
  final bool mine;
  final LinkMention m;

  /// The conversation's price list, and whose it is.
  final List<PriceItem> items;
  final String whose;

  /// Our own stock (when we may see it).
  final List<StockItem> stock;

  /// Order: their shop opened on [m]'s item.
  final ValueChanged<String>? onOrder;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    // The product's letters on a soft square of its own accent (a service:
    // a clock on blue), as its rows are drawn on Stock.
    final accents = [(look.violet, look.violetInk), (look.orange, look.orangeInk), (look.blue, look.blueInk), (look.teal, look.tealInk), (look.lime, look.limeInk)];
    final (fill, ink) = accents[m.name.codeUnits.fold<int>(0, (a, c) => (a * 31 + c) & 0x7fffffff) % accents.length];
    Widget tile({bool service = false}) => ExcludeSemantics(
      child: Container(
        width: 42,
        height: 42,
        decoration: BoxDecoration(color: (service ? look.violet : fill).withValues(alpha: 0.2), borderRadius: BorderRadius.circular(13)),
        alignment: Alignment.center,
        child: service
            ? TkIcon('clock', size: 20, stroke: 2, color: look.violetInk)
            : Text(tkInitials(m.name), textScaler: TextScaler.noScaling, style: tkText(size: 13, weight: 700, color: ink)),
      ),
    );
    // What it is, its name, its price in ink and the rest quiet; under the
    // seam our stock of it and Order.
    Widget slip(String kind, String price, String rest, {Widget? under}) => TkSlipFrame(
      label: '$kind: ${m.name}',
      width: 308,
      mine: mine,
      child: Padding(
        padding: EdgeInsets.only(left: mine ? 0 : 8, bottom: 5),
        child: TkSlipClip(
          child: TkSlip(
            under: under,
            child: Padding(
              padding: const EdgeInsets.only(left: 20),
              child: Row(
                children: [
                  tile(service: kind == 'Service'),
                  const SizedBox(width: 11),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(kind, semanticsLabel: kind, style: tkText(size: 12.3, lineHeight: 1.35, color: t.muted)),
                        Text(m.name, style: tkText(size: 16, weight: 620, lineHeight: 1.3, color: t.text)),
                        Text.rich(
                          TextSpan(
                            children: [
                              TextSpan(text: price, style: TextStyle(color: t.text, fontWeight: FontWeight.w600, fontVariations: const [FontVariation('wght', 620)])),
                              TextSpan(text: rest),
                            ],
                          ),
                          style: tkText(size: 13.6, lineHeight: 1.4, color: t.muted),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
    if (m.kind == 'service') return slip('Service', m.priceKobo != null ? naira(m.priceKobo!) : 'Price on the day', m.minutes != null ? ' · ${m.minutes} min' : '');
    final now = items.where((it) => it.itemId == m.itemId).firstOrNull;
    final price = now?.priceKobo ?? m.priceKobo;
    final changed = now != null && m.priceKobo != null && now.priceKobo != m.priceKobo;
    final unit = now?.unit ?? m.unit;
    bool same(String a, String b) => a.trim().toLowerCase() == b.trim().toLowerCase();
    final own = stock.where((it) => it.variantOf == null && same(it.name, m.name)).firstOrNull;
    final ours = own?.stock is num ? (own!.stock as num) : null;
    final rest = [
      if (now != null && now.minQuantity > 1) ' · min ${now.minQuantity}',
      if (changed) ' · was ${naira(m.priceKobo!)}',
      if (now != null && !now.available) ' · not available now',
    ].join();
    final canOrder = whose == 'theirs' && now?.available != false;
    final low = own?.low == true || (ours ?? 1) <= 0;
    final held = ours == null ? '' : 'Your stock: ${ours <= 0 ? 'none' : '${quantity(ours, own!.unit)}${own.low == true ? ' left' : ''}'}';
    return slip(
      'Product',
      price != null ? '${naira(price)}${(unit ?? '').isNotEmpty ? ' a $unit' : ''}' : 'No price',
      rest,
      under: held.isEmpty && !canOrder
          ? null
          // Its two ends; one under the other when the words are large.
          : canOrder
          ? TkSlipFoot(
              lead: held.isEmpty ? const SizedBox.shrink() : Text(held, style: tkText(size: 13.8, weight: 600, lineHeight: 1.3, color: low ? look.orangeInk : look.accent)),
              // Their shop, opened on this item (in the bag when we may order).
              answers: [slipAnswer('Order', onOrder == null || m.itemId == null ? () => showComingSoon(context) : () => onOrder!(m.itemId!), said: 'Order ${m.name}')],
            )
          : Padding(
              padding: const EdgeInsets.only(bottom: 9),
              child: Text(held, style: tkText(size: 13.8, weight: 600, lineHeight: 1.3, color: low ? look.orangeInk : look.accent)),
            ),
    );
  }
}
