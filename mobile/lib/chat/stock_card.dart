// Low stock grouped, and Reorder under a stock answer (web/src/lib/
// lowstock.ts, web/src/pages/ChatStockCard.tsx): two or more low-stock
// alerts, and the answer to "stock" (a Taskiem message of kind low_stock),
// as one card, each item a row with how full it is and one Reorder per
// supplier with all that supplier's items in the bag; under "how many X"
// of a low item a linked supplier sells (kind reorder), answer pills.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/filters.dart' show TkAnswers;
import '../kit/kit.dart';
import '../kit/tap_area.dart';
import '../kit/icon.dart';
import '../theme/look.dart' show TkLook;
import '../theme/theme.dart';
import 'alerts.dart' show AlertPill, alertCardLook, alertTile;
import 'cards.dart' show CardPill;
import 'chats.dart' show ChatsData;
import 'order_sheet.dart' show OrderStart, showOrderSheet;
import 'words.dart' show CardTone, naira;

// --- words (lowstock.ts) ---

/// lowstock.ts onOrder: on an open order, its reference ('' for one
/// ordered from the card just now).
bool lowOnOrder(ChatAlert a) => a.onOrder != null;

/// lowstock.ts fillOf: how full, 0 to 1, against the target level, else
/// twice the reorder level; null without numbers (a product in sizes).
double? lowFill(ChatAlert a) {
  final left = a.left, level = a.reorderLevel;
  if (left == null || level == null) return null;
  final full = a.targetLevel ?? 2 * level;
  if (full <= 0) return 0;
  return (left / full).clamp(0.0, 1.0);
}

/// One supplier's items, for one Reorder.
class LowGroup {
  LowGroup(this.link, this.supplier, this.items);
  final String link;
  final String supplier;
  final List<ChatAlert> items;
}

/// lowstock.ts bySupplier: in the order they first come; none for items
/// on order or with no supplier.
List<LowGroup> lowBySupplier(List<ChatAlert> items) {
  final out = <LowGroup>[];
  for (final a in items) {
    final r = a.reorder;
    if (r == null || lowOnOrder(a)) continue;
    final g = out.where((x) => x.link == r.link).firstOrNull;
    if (g != null) {
      g.items.add(a);
    } else {
      out.add(LowGroup(r.link, r.supplier, [a]));
    }
  }
  return out;
}

/// lowstock.ts reorderBag: their items with how many; a product's sizes
/// alone open in its grid.
OrderStart lowBag(List<ChatAlert> items) {
  final qty = <String, int>{};
  void add(String id, int n) => qty[id] = (qty[id] ?? 0) + n;
  for (final a in items) {
    final r = a.reorder;
    if (r == null) continue;
    if (r.sizes != null) {
      for (final e in r.sizes!.entries) {
        add(e.key, (e.value as num).toInt());
      }
    } else {
      add(r.sellerItemId, r.quantity);
    }
  }
  final only = items.length == 1 ? items.first.reorder : null;
  return OrderStart(qty: qty, itemId: only?.sizes != null ? only!.sellerItemId : null);
}

/// lowstock.ts lowTitle: "3 items are running low"; one alone, its own.
String lowTitle(List<ChatAlert> items) => items.length == 1 ? items.first.title : '${items.length} items are running low';

/// lowstock.ts lowLine: "2 from Dangote Stores", "2 are on order
/// P-K2M9PA", both with a dot between.
String lowLine(List<ChatAlert> items) {
  final parts = <String>[];
  final ordered = items.where(lowOnOrder).toList();
  if (ordered.isNotEmpty) {
    final refs = ordered.map((a) => a.onOrder).toSet();
    final verb = ordered.length == 1 ? 'is' : 'are';
    final ref = refs.length == 1 ? refs.first : null;
    parts.add(ref != null && ref.isNotEmpty ? '${ordered.length} $verb on order $ref' : '${ordered.length} $verb on order');
  }
  for (final g in lowBySupplier(items)) {
    parts.add('${g.items.length} from ${g.supplier}');
  }
  return parts.join(' · ');
}

/// lowstock.ts reorderFromWords: "Reorder from Dangote Stores"; one item
/// alone, as its own card says it.
String reorderFromWords(LowGroup g) =>
    g.items.length == 1 && g.items.first.reorder != null ? 'Reorder ${g.items.first.reorder!.quantity} from ${g.supplier}' : 'Reorder from ${g.supplier}';

/// alerts.ts reorderWords: "Reorder 10 from Dangote Stores".
String reorderWords(ChatAlertReorder r) => 'Reorder ${r.quantity} from ${r.supplier}';

/// alerts.ts reorderTotal: "10 × ₦39,500 = ₦395,000".
String reorderTotal(ChatAlertReorder r) => '${r.quantity} × ${naira(r.priceKobo)} = ${naira(r.quantity * r.priceKobo)}';

String _nameOf(ChatAlert a) => a.name ?? a.title.replaceFirst(RegExp(r' is running low$'), '');

/// A Taskiem message of kind low_stock: its items, null when unread.
List<ChatAlert>? lowStockOf(String text) {
  try {
    final v = jsonDecode(text);
    if (v is! Map || v['items'] is! List) return null;
    final items = [for (final x in v['items'] as List) ChatAlert.fromJson((x as Map).cast<String, dynamic>())];
    return items.isEmpty ? null : items;
  } catch (_) {
    return null;
  }
}

/// A Taskiem message of kind reorder: the item and its Reorder.
({String name, ChatAlertReorder reorder})? reorderOf(String text) {
  try {
    final v = jsonDecode(text);
    if (v is! Map || v['name'] is! String || v['reorder'] is! Map) return null;
    return (name: v['name'] as String, reorder: ChatAlertReorder.fromJson((v['reorder'] as Map).cast<String, dynamic>()));
  } catch (_) {
    return null;
  }
}

// --- the cards ---

/// ChatStockCard.tsx LowStockCard: the low items as one card. Each a row
/// with how many are left and a bar of how full it is, an item already
/// ordered On order; one Reorder per supplier, opening their order sheet
/// with all of that supplier's items in the bag; an item no supplier
/// sells, Record stock in (Open stock without the right) in green words on
/// its row. Later, when given, the ✕ in the corner: every item put off.
class LowStockCard extends StatefulWidget {
  const LowStockCard({super.key, required this.items, required this.auth, this.chats, this.onLater, this.busy = false, this.onPlaced, this.onStock});
  final List<ChatAlert> items;
  final Auth auth;

  /// For the order sheet; without it, no Reorder.
  final ChatsData? chats;
  final VoidCallback? onLater;
  final bool busy;

  /// A supplier's order sent.
  final ValueChanged<LowGroup>? onPlaced;

  /// Record stock in, Open stock: the item in the Stock tool.
  final ValueChanged<ChatAlert>? onStock;

  @override
  State<LowStockCard> createState() => _LowStockCardState();
}

class _LowStockCardState extends State<LowStockCard> {
  // Ordered from here: their items On order at once.
  final _ordered = <String>{};

  List<ChatAlert> get _shown => [
    for (final a in widget.items)
      if (a.reorder != null && _ordered.contains(a.reorder!.link) && !lowOnOrder(a))
        ChatAlert.fromJson({...a.toJson(), 'on_order': ''}..remove('reorder'))
      else
        a,
  ];

  Future<void> _reorder(LowGroup g) async {
    final chats = widget.chats;
    if (chats == null) return;
    // Told when sent, even when the sheet was closed while it was sending.
    await showOrderSheet(
      context,
      chats: chats,
      link: g.link,
      business: g.supplier,
      start: lowBag(g.items),
      onSent: (_) {
        if (mounted) setState(() => _ordered.add(g.link));
        widget.onPlaced?.call(g);
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final look = TkLook.of(context);
    final shown = _shown;
    final title = lowTitle(shown);
    final line = lowLine(shown);
    final groups = widget.chats == null ? const <LowGroup>[] : lowBySupplier(shown);
    final later = widget.busy ? null : widget.onLater;
    final can = widget.auth.can;
    return Semantics(
      container: true,
      label: title,
      child: Container(
        padding: const EdgeInsets.fromLTRB(14, 12, 10, 14),
        decoration: alertCardLook(t, dark),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                alertTile(context, 'low_stock'),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(title, style: tkText(size: 15.5, weight: 700, lineHeight: 1.3, color: t.text)),
                      if (line.isNotEmpty) ...[const SizedBox(height: 2), Text(line, style: tkText(size: 13, lineHeight: 1.35, color: t.muted))],
                    ],
                  ),
                ),
                if (widget.onLater != null)
                  TapArea(
                    child: Semantics(
                      button: true,
                      enabled: later != null,
                      label: 'Later: $title',
                      onTap: later,
                      excludeSemantics: true,
                      child: TkPress(
                        onTap: later,
                        child: SizedBox(width: 30, height: 30, child: Center(child: TkIcon('close', size: 16, color: t.muted))),
                      ),
                    ),
                  ),
              ],
            ),
            const SizedBox(height: 6),
            Padding(
              padding: const EdgeInsets.only(left: 46, right: 4),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final (i, a) in shown.indexed)
                    _LowRow(
                      a: a,
                      first: i == 0,
                      fillColour: look.orange,
                      step: a.reorder == null && !lowOnOrder(a) && (a.id ?? '').isNotEmpty && widget.onStock != null
                          ? (can('table.edit') ? 'Record stock in' : 'Open stock')
                          : null,
                      onStep: () => widget.onStock?.call(a),
                    ),
                ],
              ),
            ),
            for (final g in groups) ...[
              const SizedBox(height: 10),
              Padding(
                padding: const EdgeInsets.only(left: 46, right: 4),
                child: TapArea(
                  child: AlertPill(label: reorderFromWords(g), named: title, height: 40, onTap: widget.busy ? null : () => unawaited(_reorder(g))),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// One item of the grouped card: its name (On order at its end), how
/// many are left, the bar, and its step in green words.
class _LowRow extends StatelessWidget {
  const _LowRow({required this.a, required this.first, required this.fillColour, this.step, this.onStep});
  final ChatAlert a;
  final bool first;
  final Color fillColour;
  final String? step;
  final VoidCallback? onStep;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final fill = lowFill(a);
    final name = _nameOf(a);
    return Container(
      padding: EdgeInsets.only(top: first ? 4 : 10, bottom: 10),
      decoration: BoxDecoration(border: first ? null : Border(top: BorderSide(color: t.border))),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(child: Text(name, style: tkText(size: 15, weight: 700, lineHeight: 1.3, color: t.text))),
              if (lowOnOrder(a)) ...[const SizedBox(width: 8), const CardPill('On order', CardTone.plain)],
            ],
          ),
          const SizedBox(height: 2),
          Text(a.line, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
          if (fill != null) ...[
            const SizedBox(height: 6),
            ExcludeSemantics(
              child: Container(
                height: 6,
                decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(999)),
                alignment: Alignment.centerLeft,
                child: FractionallySizedBox(
                  widthFactor: fill,
                  heightFactor: 1,
                  child: Container(
                    constraints: const BoxConstraints(minWidth: 4),
                    decoration: BoxDecoration(color: fillColour, borderRadius: BorderRadius.circular(999)),
                  ),
                ),
              ),
            ),
          ],
          if (step != null) ...[
            const SizedBox(height: 2),
            Align(
              alignment: Alignment.centerLeft,
              child: TkTextButton(label: step!, semantics: '$step: $name', align: TextAlign.start, onTap: onStep),
            ),
          ],
        ],
      ),
    );
  }
}

/// ChatStockCard.tsx ReorderAnswer: under the answer to how many of a low
/// item are left, Reorder (the supplier's order sheet with the item) and
/// Not now (the pills go) as answer pills, what it comes to under them.
class ReorderAnswer extends StatefulWidget {
  const ReorderAnswer({super.key, required this.name, required this.reorder, required this.chats});
  final String name;
  final ChatAlertReorder reorder;
  final ChatsData chats;

  @override
  State<ReorderAnswer> createState() => _ReorderAnswerState();
}

class _ReorderAnswerState extends State<ReorderAnswer> {
  bool _gone = false;

  Future<void> _open() async {
    final r = widget.reorder;
    await showOrderSheet(
      context,
      chats: widget.chats,
      link: r.link,
      business: r.supplier,
      start: r.sizes != null
          ? OrderStart(itemId: r.sellerItemId, qty: {for (final e in r.sizes!.entries) e.key: (e.value as num).toInt()})
          : OrderStart(qty: {r.sellerItemId: r.quantity}),
      onSent: (_) {
        if (mounted) setState(() => _gone = true);
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    if (_gone) return const SizedBox.shrink();
    final t = TkTheme.tokens(context);
    return Align(
      alignment: Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 480),
        padding: const EdgeInsets.only(top: 2, bottom: 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TkAnswers(
              label: 'Reorder ${widget.name}',
              answers: [
                (reorderWords(widget.reorder), () => unawaited(_open())),
                ('Not now', () => setState(() => _gone = true)),
              ],
            ),
            const SizedBox(height: 6),
            Padding(
              padding: const EdgeInsets.only(left: 4),
              child: Text(reorderTotal(widget.reorder), style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
            ),
          ],
        ),
      ),
    );
  }
}
