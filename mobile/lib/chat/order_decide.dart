// Accept or Decline, asked first (the Orders tab; accepting a linked
// business's order wherever it is, askTradeOrder): the order as a small
// receipt, not a box of words (docs/spec/mobile-app-look.md, "The open
// look"). Who it is from with their face, what they want line by line, the
// total as the largest figure, one button the width of the sheet, and Not
// now under it. For several orders: their faces together, each one's name
// and money, and the total of all.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/kit.dart' show TkAppLook;
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart' show tkAmountFits, tkInitials;
import '../kit/open.dart';
import '../kit/sheet.dart';
import '../kit/sure.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'tags.dart' show quantity;
import 'words.dart' show naira;

/// One order asked about: who, what ("2 × Parfait, 1 × Jollof rice"), its
/// money, its one mark ("Paid") in its colour's sense, and its number,
/// which Decline says.
typedef DecideOrder = ({String who, String items, int kobo, String? mark, bool paid, String reference});

/// A receipt's line: how many ("2", "46 cartons") and what.
typedef DecideLine = ({String count, String name});

/// How many lines the receipt shows before "and 3 more".
const _most = 5;

/// "2 × Parfait, 1 × Jollof rice, large" in its lines: cut only before a
/// count, so a name's own comma stays in it.
List<DecideLine> decideLines(String items) => [
  for (final x in items.split(RegExp(r', (?=\d[\d,.]* × )')))
    if (x.trim().isNotEmpty)
      if (RegExp(r'^(\d[\d,.]*) × (.+)$').firstMatch(x.trim()) case final m?) (count: m[1]!, name: m[2]!) else (count: '', name: x.trim()),
];

/// Asks before [orders] are accepted (or declined); true when agreed.
/// [lines]: one order's own, in place of its words; [note]: said before
/// "You can’t undo this."
Future<bool> askOrders(BuildContext context, List<DecideOrder> orders, {bool decline = false, List<DecideLine>? lines, String? note}) async =>
    await showTkSheet<bool>(
      context,
      (_) => TkAppLook(child: TkOpen(child: _DecideSheet(orders: orders, decline: decline, lines: lines, note: note))),
    ) ??
    false;

/// Asks before a linked business's order [o] (the server's TradeOrder) is
/// accepted. [kobo]: the price agreed, on an offer; [mark]: a fact beside
/// who, else where it is delivered.
Future<bool> askTradeOrder(BuildContext context, Map<String, dynamic> o, {int? kobo, String? mark, String? note}) {
  String str(Object? v) => v is String ? v : '';
  if (o['delivery'] is Map) return askDelivery(context, o);
  final zone = str(o['zone']);
  final where = str(o['fulfilment']) != 'delivery' ? null : (zone.isEmpty ? 'Delivery' : 'Delivery to $zone');
  return askOrders(
    context,
    [(who: str(o['buyer_name']), items: '', kobo: kobo ?? (o['total_kobo'] as num?)?.toInt() ?? 0, mark: mark ?? where, paid: false, reference: str(o['reference']))],
    lines: [
      for (final l in (o['lines'] as List? ?? const []).whereType<Map<String, dynamic>>())
        (count: quantity((l['quantity'] as num?) ?? 0, l['unit'] as String?), name: str(l['item'])),
    ],
    note: note,
  );
}

/// Asks a rider before the delivery [o] (a TradeOrder with its `delivery`)
/// is taken: whose it is, where to, the cash to collect at the door and
/// their fee. Who the customer is comes only once it is taken.
Future<bool> askDelivery(BuildContext context, Map<String, dynamic> o) async {
  String str(Object? v) => v is String ? v : '';
  final d = (o['delivery'] as Map?)?.cast<String, dynamic>() ?? const {};
  final cash = (d['cash_kobo'] as num?)?.toInt() ?? 0;
  final fee = (o['total_kobo'] as num?)?.toInt() ?? 0;
  return await showTkSheet<bool>(
        context,
        (context) => TkAppLook(
          child: TkOpen(
            child: _DeliverySheet(
              who: str(o['buyer_name']),
              reference: str(o['order_reference']).isNotEmpty ? str(o['order_reference']) : str(o['reference']),
              facts: [
                if (str(d['pickup']).isNotEmpty) ('Pick up', str(d['pickup'])),
                if (str(d['drop_area']).isNotEmpty) ('Take it to', str(d['drop_area'])),
                if (d['door_payment'] == true) ('Cash at the door', cash > 0 ? '${naira(cash)} to collect' : 'The customer pays you'),
                if (d['proof_required'] == true) ('At the door', 'A photo'),
              ],
              fee: fee,
            ),
          ),
        ),
      ) ??
      false;
}

class _DeliverySheet extends StatelessWidget {
  const _DeliverySheet({required this.who, required this.reference, required this.facts, required this.fee});
  final String who;
  final String reference;
  final List<(String, String)> facts;
  final int fee;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkSureSheet(
      title: 'Accept this delivery?',
      mark: _Faces([who]),
      about: Padding(
        padding: const EdgeInsets.only(top: 5),
        child: Text([who, reference].where((x) => x.isNotEmpty).join(' · '), textAlign: TextAlign.center, style: tkText(size: 15.5, lineHeight: 1.4, color: t.muted)),
      ),
      receipt: [
        for (final (label, words) in facts)
          MergeSemantics(
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 7),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(flex: 2, child: Text(label, style: tkText(size: 16, lineHeight: 1.35, color: t.muted))),
                  const SizedBox(width: 14),
                  Expanded(flex: 3, child: Text(words, textAlign: TextAlign.end, style: tkText(size: 16, lineHeight: 1.35, color: t.text))),
                ],
              ),
            ),
          ),
      ],
      sum: fee > 0 ? ('Your fee', naira(fee)) : null,
      ok: 'Accept delivery',
      note: 'You can’t undo this.',
      no: 'Not now',
    );
  }
}

/// The same from a card in a chat, which has no items: the order is read
/// first ([onRead] once it is, before the sheet). Not read (offline), it
/// asks with what the card knows ([kobo], which is also the price asked
/// about when it is an offer's, [agreed]); the server has the last word.
Future<bool> askTradeOrderCard(
  BuildContext context,
  Auth auth, {
  required String id,
  required String who,
  required String reference,
  int? kobo,
  bool agreed = false,
  String? mark,
  String? note,
  bool delivery = false,
  VoidCallback? onRead,
}) async {
  Map<String, dynamic>? o;
  try {
    final r = await auth.transport.send('GET', '/v1/trade-orders/${Uri.encodeComponent(id)}').timeout(const Duration(seconds: 6));
    if (r is Map && r['order'] is Map) o = (r['order'] as Map).cast<String, dynamic>();
  } on Object {
    // Asked with the card's own facts.
  }
  onRead?.call();
  if (!context.mounted) return false;
  if (delivery && o == null) return askDelivery(context, {'buyer_name': who, 'order_reference': reference, 'total_kobo': kobo});
  return askTradeOrder(context, o ?? {'buyer_name': who, 'total_kobo': kobo}, kobo: agreed ? kobo : null, mark: mark ?? (o == null ? reference : null), note: note);
}

class _DecideSheet extends StatelessWidget {
  const _DecideSheet({required this.orders, required this.decline, this.lines, this.note});
  final List<DecideOrder> orders;
  final bool decline;
  final List<DecideLine>? lines;
  final String? note;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final n = orders.length;
    final one = n == 1 ? orders.single : null;
    final verb = decline ? 'Decline' : 'Accept';
    final title = one != null ? '$verb this order?' : '$verb $n orders?';
    final total = naira(orders.fold(0, (s, o) => s + o.kobo));
    final lines = one == null ? const <DecideLine>[] : (this.lines ?? decideLines(one.items));
    final money = tkOpenAmount(color: t.text);

    Widget row(Widget a, Widget? b) => Padding(
      padding: const EdgeInsets.symmetric(vertical: 7),
      child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [Expanded(child: a), if (b != null) ...[const SizedBox(width: 14), b]]),
    );
    final name = tkText(size: 16, lineHeight: 1.35, color: t.text);
    final more = (one != null ? lines.length : n) - _most;

    return TkSureSheet(
      title: title,
      mark: _Faces([for (final o in orders) o.who]),
      about: one == null
          ? null
          : Padding(
              padding: const EdgeInsets.only(top: 5),
              child: Text.rich(
                TextSpan(
                  children: [
                    TextSpan(text: one.who),
                    if (one.mark != null) ...[
                      const TextSpan(text: ' · '),
                      TextSpan(text: one.mark, style: tkStandOut(one.paid ? look.accent : t.text)),
                    ],
                    if (decline && one.reference.isNotEmpty) TextSpan(text: '\nOrder ${one.reference}'),
                  ],
                ),
                textAlign: TextAlign.center,
                style: tkText(size: 15.5, lineHeight: 1.4, color: t.muted),
              ),
            ),
      receipt: [
        if (one != null)
          for (final x in lines.take(_most))
            MergeSemantics(
              child: row(
                Text(x.name, style: name),
                x.count.isEmpty
                    ? null
                    : ConstrainedBox(
                        constraints: const BoxConstraints(maxWidth: 150),
                        // "× 2", or with its unit "46 cartons".
                        child: Text(x.count.contains(' ') ? x.count : '× ${x.count}', textAlign: TextAlign.end, style: tkOpenAmount(color: t.muted)),
                      ),
              ),
            )
        else
          for (final o in orders.take(_most))
            MergeSemantics(
              // Beside a long amount a name would run down a letter at a
              // time: the amount goes under it.
              child: tkAmountFits(context, naira(o.kobo), money)
                  ? row(Text(o.who, style: name), Text(naira(o.kobo), style: money))
                  : row(
                      Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(o.who, style: name),
                          FittedBox(fit: BoxFit.scaleDown, child: Text(naira(o.kobo), maxLines: 1, softWrap: false, style: money)),
                        ],
                      ),
                      null,
                    ),
            ),
        if (more > 0) row(Text('and $more more', style: name.copyWith(color: t.muted)), null),
      ],
      sum: ('Total', total),
      ok: one != null ? '$verb order' : '$verb $n orders',
      danger: decline,
      note: decline ? (one != null ? 'The customer is told it was declined.' : 'Each customer is told theirs was declined.') : [?note, 'You can’t undo this.'].join(' '),
      no: 'Not now',
    );
  }
}

/// Whose orders: one face, or the first three overlapping, each with a ring
/// of the sheet's own ground.
class _Faces extends StatelessWidget {
  const _Faces(this.names);
  final List<String> names;

  @override
  Widget build(BuildContext context) {
    if (names.length == 1) return TkFace(tkInitials(names.single), size: 68);
    const size = 56.0, step = 47.0, ring = 3.0;
    final shown = names.take(3).toList();
    return SizedBox(
      width: step * (shown.length - 1) + size + ring * 2,
      height: size + ring * 2,
      child: Stack(
        children: [
          for (final (i, x) in shown.indexed)
            Positioned(
              left: step * i,
              child: Container(
                padding: const EdgeInsets.all(ring),
                decoration: BoxDecoration(color: TkLook.of(context).ground, shape: BoxShape.circle),
                child: TkFace(tkInitials(x), size: size),
              ),
            ),
        ],
      ),
    );
  }
}
