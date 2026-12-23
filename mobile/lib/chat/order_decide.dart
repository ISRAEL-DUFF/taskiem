// Accept or Decline, asked first (the Orders tab): the order as a small
// receipt, not a box of words (docs/spec/mobile-app-look.md, "The open
// look"). Who it is from with their face, what they want line by line, the
// total as the largest figure, one button the width of the sheet, and Not
// now under it. For several orders: their faces together, each one's name
// and money, and the total of all.

import 'package:flutter/widgets.dart';

import '../kit/kit.dart';
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart' show tkInitials;
import '../kit/open.dart';
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'words.dart' show naira;

/// One order asked about: who, what ("2 × Parfait, 1 × Jollof rice"), its
/// money, and its one mark ("Paid") in its colour's sense.
typedef DecideOrder = ({String who, String items, int kobo, String? mark, bool paid});

/// How many lines the receipt shows before "and 3 more".
const _most = 5;

/// "2 × Parfait, 1 × Jollof rice, large" in its lines: cut only before a
/// count, so a name's own comma stays in it.
List<({String count, String name})> decideLines(String items) => [
  for (final x in items.split(RegExp(r', (?=\d[\d,.]* × )')))
    if (x.trim().isNotEmpty)
      if (RegExp(r'^(\d[\d,.]*) × (.+)$').firstMatch(x.trim()) case final m?) (count: m[1]!, name: m[2]!) else (count: '', name: x.trim()),
];

/// Asks before [orders] are accepted (or declined); true when agreed.
Future<bool> askOrders(BuildContext context, List<DecideOrder> orders, {bool decline = false}) async =>
    await showTkSheet<bool>(context, (_) => TkAppLook(child: TkOpen(child: _DecideSheet(orders: orders, decline: decline)))) ?? false;

class _DecideSheet extends StatelessWidget {
  const _DecideSheet({required this.orders, required this.decline});
  final List<DecideOrder> orders;
  final bool decline;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final n = orders.length;
    final one = n == 1 ? orders.single : null;
    final verb = decline ? 'Decline' : 'Accept';
    final title = one != null ? '$verb this order?' : '$verb $n orders?';
    final total = naira(orders.fold(0, (s, o) => s + o.kobo));
    final lines = one == null ? const <({String count, String name})>[] : decideLines(one.items);
    final line = Container(height: 1, color: look.line);
    final money = tkOpenAmount(color: t.text);

    Widget row(Widget a, Widget? b) => Padding(
      padding: const EdgeInsets.symmetric(vertical: 7),
      child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [Expanded(child: a), if (b != null) ...[const SizedBox(width: 14), b]]),
    );
    final name = tkText(size: 16, lineHeight: 1.35, color: t.text);
    final more = (one != null ? lines.length : n) - _most;

    return TkSheet(
      title: title,
      head: false,
      fit: true,
      body: SingleChildScrollView(
        padding: EdgeInsets.fromLTRB(24, 18, 24, 10 + MediaQuery.paddingOf(context).bottom),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Center(child: _Faces([for (final o in orders) o.who])),
            const SizedBox(height: 16),
            Semantics(
              header: true,
              child: Text(title, textAlign: TextAlign.center, style: tkOpenType(title, size: 25, lineHeight: 1.2, color: t.text)),
            ),
            if (one != null) ...[
              const SizedBox(height: 5),
              Text.rich(
                TextSpan(
                  children: [
                    TextSpan(text: one.who),
                    if (one.mark != null) ...[
                      const TextSpan(text: ' · '),
                      TextSpan(text: one.mark, style: TextStyle(fontWeight: FontWeight.w600, color: one.paid ? look.accent : t.text)),
                    ],
                  ],
                ),
                textAlign: TextAlign.center,
                style: tkText(size: 15.5, lineHeight: 1.4, color: t.muted),
              ),
            ],
            const SizedBox(height: 22),
            line,
            const SizedBox(height: 9),
            if (one != null)
              for (final x in lines.take(_most))
                MergeSemantics(
                  child: row(
                    Text(x.name, style: name),
                    x.count.isEmpty ? null : Text('× ${x.count}', style: tkOpenAmount(color: t.muted)),
                  ),
                )
            else
              for (final o in orders.take(_most)) MergeSemantics(child: row(Text(o.who, style: name), Text(naira(o.kobo), style: money))),
            if (more > 0) row(Text('and $more more', style: name.copyWith(color: t.muted)), null),
            const SizedBox(height: 9),
            line,
            const SizedBox(height: 16),
            MergeSemantics(
              child: Row(
                children: [
                  Text('Total', style: tkText(size: 16, lineHeight: 1.35, color: t.muted)),
                  const SizedBox(width: 14),
                  // Whole, always: too wide, it shrinks.
                  Expanded(
                    child: Align(
                      alignment: Alignment.centerRight,
                      child: FittedBox(fit: BoxFit.scaleDown, child: Text(total, maxLines: 1, style: tkOpenAmount(color: t.text, size: 26, weight: 700))),
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 24),
            TkCta(
              label: one != null ? '$verb order' : '$verb $n orders',
              danger: decline,
              onTap: () => Navigator.of(context).pop(true),
            ),
            const SizedBox(height: 12),
            Text(
              decline ? (one != null ? 'The customer is told it was declined.' : 'Each customer is told theirs was declined.') : 'You can’t undo this.',
              textAlign: TextAlign.center,
              style: tkText(size: 14, lineHeight: 1.4, color: t.muted),
            ),
            Center(child: TkTextButton(label: 'Not now', onTap: () => Navigator.of(context).pop(false))),
          ],
        ),
      ),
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
