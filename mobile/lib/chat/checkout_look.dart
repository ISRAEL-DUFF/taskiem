// How an order is had, drawn the same in every checkout (the founder's
// drawing of 18 December 2026): a business's order review
// (order_sheet.dart), a person's "Check your order" (my_chat_tools.dart)
// and ordering together (basket.dart). Pickup | Delivery as a switch with
// the bag and the bike; "Pick up from" as rows with a round tick; "Deliver
// to" as a soft card with Change, or a green row when there is none; the
// area as one row with its fee; the foot Items / Delivery · area / Total.

import 'package:flutter/widgets.dart';

import '../kit/forms.dart' show TkSwitchRow;
import '../kit/hours.dart' show tkHoursOpenWords;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/market.dart' show TkSegments;
import '../kit/mobile.dart' show TkFormSheet, TkListRow, TkPanel, TkRoundTick;
import '../kit/sheet.dart' show TkKitField;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'words.dart' show naira;

/// A small grey label over a part of the checkout (Pick up from, Deliver
/// to), heard as a heading.
class CheckoutLabel extends StatelessWidget {
  const CheckoutLabel(this.words, {super.key, this.section = false});
  final String words;

  /// As a page's section heading (17, dark), on a page of sections (the
  /// basket's) rather than a sheet's form.
  final bool section;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: section ? const EdgeInsets.only(left: 4, top: 14, bottom: 8) : const EdgeInsets.only(left: 4, top: 4, bottom: 6),
      child: Semantics(
        header: true,
        child: Text(words, style: section ? tkText(size: 17, weight: 600, lineHeight: 1.3, color: t.text) : tkText(size: 13, weight: 600, color: t.muted)),
      ),
    );
  }
}

/// Pickup | Delivery: the bag and the bike, the one chosen raised. [on]
/// may be neither (nothing chosen yet).
class CheckoutWays extends StatelessWidget {
  const CheckoutWays({super.key, required this.on, required this.onPick, this.padding = const EdgeInsets.only(top: 6, bottom: 8)});
  final String on;
  final ValueChanged<String> onPick;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) => TkSegments<String>(
    label: 'Pickup or delivery',
    segments: const [('pickup', 'Pickup'), ('delivery', 'Delivery')],
    icons: const {'pickup': 'b-bag', 'delivery': 'b-bike'},
    on: on,
    padding: padding,
    onPick: onPick,
  );
}

/// A pickup place as a checkout shows it.
typedef CheckoutPlace = ({String id, String name, String address, Map<String, dynamic>? hours});

/// The place's line: its address and whether it is open now ("Open until
/// 18:00").
String checkoutPlaceLine(CheckoutPlace p) {
  final open = tkHoursOpenWords(p.hours).words;
  return [if (p.address.trim().isNotEmpty) p.address.trim(), if (open.isNotEmpty) open].join(' · ');
}

/// "Pick up from": the places as rows, the one chosen with a round tick.
/// Each row is keyed `pickup <id>`.
class CheckoutPlaces extends StatelessWidget {
  const CheckoutPlaces({super.key, required this.places, required this.on, this.onPick});
  final List<CheckoutPlace> places;
  final String? on;

  /// Null while busy.
  final ValueChanged<String>? onPick;

  @override
  Widget build(BuildContext context) => TkPanel(
    children: [
      for (final p in places)
        MergeSemantics(
          key: ValueKey('pickup ${p.id}'),
          child: Semantics(
            inMutuallyExclusiveGroup: true,
            checked: on == p.id,
            child: TkListRow(
              title: p.name,
              titleLines: 2,
              sub: checkoutPlaceLine(p),
              subLines: 3,
              icon: 'b-store',
              chevron: false,
              trailing: TkRoundTick(on == p.id),
              onTap: onPick == null ? null : () => onPick!(p.id),
            ),
          ),
        ),
    ],
  );
}

/// "Pick up from" with one place: where it is, nothing to choose; with no
/// address, that the business says it in the chat.
class CheckoutPickupAt extends StatelessWidget {
  const CheckoutPickupAt({super.key, required this.place, required this.business});
  final CheckoutPlace place;
  final String business;

  @override
  Widget build(BuildContext context) {
    if (place.address.trim().isEmpty) {
      return Container(
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(color: TkLook.of(context).soft, borderRadius: BorderRadius.circular(14)),
        child: Text('$business will tell you here in the chat where to collect it.', style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).text)),
      );
    }
    return TkPanel(
      children: [TkListRow(title: place.name, titleLines: 2, sub: checkoutPlaceLine(place), subLines: 3, icon: 'b-store', chevron: false)],
    );
  }
}

/// Where it is delivered, as a soft card: the pin, the words (bold) and a
/// line under them, and Change in green.
class CheckoutAddressCard extends StatelessWidget {
  const CheckoutAddressCard({super.key, required this.title, this.sub = '', required this.onChange, this.changeSays = 'Change the delivery address'});
  final String title;
  final String sub;
  final VoidCallback? onChange;
  final String changeSays;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Container(
      padding: const EdgeInsets.fromLTRB(14, 12, 8, 12),
      decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(14)),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(padding: const EdgeInsets.only(top: 1), child: ExcludeSemantics(child: TkIcon('b-pin', size: 20, color: look.accent))),
          const SizedBox(width: 12),
          Expanded(
            child: MergeSemantics(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(title, style: tkText(size: 15, weight: 600, lineHeight: 1.35, color: t.text)),
                  if (sub.isNotEmpty) Text(sub, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                ],
              ),
            ),
          ),
          const SizedBox(width: 8),
          TkTextButton(label: 'Change', semantics: changeSays, onTap: onChange),
        ],
      ),
    );
  }
}

/// "Add your delivery address": the green row of what is missing.
class CheckoutAddAddress extends StatelessWidget {
  const CheckoutAddAddress({super.key, this.sub = '', this.onTap});
  final String sub;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => TkListRow(title: 'Add your delivery address', sub: sub, icon: 'b-pin', accent: true, onTap: onTap);
}

/// The area delivered to, one row with its fee; "Choose an area" (how many
/// the business delivers to) until one is.
class CheckoutAreaRow extends StatelessWidget {
  const CheckoutAreaRow({super.key, required this.business, required this.areas, this.name, this.feeKobo, this.sub = 'Delivery area', this.onTap});
  final String business;

  /// How many areas the business delivers to.
  final int areas;
  final String? name;
  final int? feeKobo;

  /// The chosen area's line.
  final String sub;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => TkListRow(
    title: name ?? 'Choose an area',
    sub: name != null ? sub : '$business delivers to ${areas == 1 ? '1 area' : '$areas areas'}',
    icon: 'b-route',
    amount: name == null || feeKobo == null ? null : checkoutFee(feeKobo!),
    onTap: onTap,
  );
}

/// An area's fee: Free when nothing.
String checkoutFee(int kobo) => kobo == 0 ? 'Free' : naira(kobo);

/// The items' lines on top of the review: "2 × Jollof rice" and its
/// figure.
class CheckoutLines extends StatelessWidget {
  const CheckoutLines(this.lines, {super.key});
  final List<(String, String)> lines;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, (words, figure)) in lines.indexed)
          Padding(
            padding: EdgeInsets.only(bottom: i == lines.length - 1 ? 0 : 10),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: Text(words, style: tkText(size: 15, color: t.text))),
                const SizedBox(width: 12),
                Text(figure, style: tkText(size: 15, weight: 700, color: t.text)),
              ],
            ),
          ),
      ],
    );
  }
}

/// A line over the foot's total: its words grey, its figure at the end.
class CheckoutFootLine extends StatelessWidget {
  const CheckoutFootLine(this.words, this.figure, {super.key});
  final String words;
  final String figure;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return MergeSemantics(
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 2),
        child: Row(
          children: [
            Expanded(child: Text(words, style: tkText(size: 14, color: t.muted))),
            const SizedBox(width: 12),
            Text(figure, style: tkText(size: 14, color: t.muted)),
          ],
        ),
      ),
    );
  }
}

/// The foot's total: "Total" and the figure, large.
class CheckoutTotal extends StatelessWidget {
  const CheckoutTotal(this.figure, {super.key, this.words = 'Total'});
  final String words;
  final String figure;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return MergeSemantics(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.baseline,
        textBaseline: TextBaseline.alphabetic,
        children: [
          Expanded(child: Text(words, style: tkText(size: 15, color: t.text))),
          Text(figure, style: tkText(size: 22, weight: 700, color: t.text)),
        ],
      ),
    );
  }
}

/// The foot of a checkout: with a delivery, Items and Delivery · area over
/// the total; then the button.
class CheckoutFoot extends StatelessWidget {
  const CheckoutFoot({super.key, required this.itemsKobo, this.area, this.feeKobo, required this.button});
  final int itemsKobo;

  /// The area delivered to, when there is one (its fee then shown).
  final String? area;
  final int? feeKobo;
  final Widget button;

  @override
  Widget build(BuildContext context) {
    final fee = area == null ? null : feeKobo;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (fee != null) ...[
          CheckoutFootLine('Items', naira(itemsKobo)),
          CheckoutFootLine(area!.isEmpty ? 'Delivery' : 'Delivery · $area', checkoutFee(fee)),
          const SizedBox(height: 4),
        ],
        CheckoutTotal(naira(itemsKobo + (fee ?? 0))),
        const SizedBox(height: 12),
        button,
      ],
    );
  }
}

/// An address typed for a person's order: the address, a landmark, and
/// (where [save] is not null) whether it is saved, named.
typedef TypedAddress = ({String address, String landmark, bool save, String name});

/// "Deliver to": the address, the landmark and, offered with [save], "Save
/// this address" and its name. A saved address is at most [savedMax]
/// letters: so is one typed to be saved.
class AddressSheet extends StatefulWidget {
  const AddressSheet({super.key, this.address = '', this.landmark = '', this.save, this.name = '', this.savedMax = 200, this.max = 300, this.landmarkMax = 200});
  final String address;
  final String landmark;

  /// Whether it is saved; null: not offered (none can be saved).
  final bool? save;
  final String name;
  final int savedMax;
  final int max;
  final int landmarkMax;

  @override
  State<AddressSheet> createState() => _AddressSheetState();
}

class _AddressSheetState extends State<AddressSheet> {
  late final _address = TextEditingController(text: widget.address);
  late final _landmark = TextEditingController(text: widget.landmark);
  late final _name = TextEditingController(text: widget.name);
  late bool _save = widget.save ?? false;

  @override
  void initState() {
    super.initState();
    _address.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _address.dispose();
    _landmark.dispose();
    _name.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Deliver to',
    action: 'Use this address',
    onAction: _address.text.trim().isEmpty
        ? null
        : () => Navigator.of(context).pop((address: _address.text.trim(), landmark: _landmark.text.trim(), save: widget.save != null && _save, name: _name.text.trim())),
    children: [
      TkKitField(label: 'Address', child: TkTextBox(controller: _address, lines: 2, max: widget.save != null && _save ? widget.savedMax : widget.max, hint: '14 Herbert Macaulay Way, Yaba')),
      TkKitField(label: 'Landmark', hint: 'Optional: what the rider looks for', child: TkTextBox(controller: _landmark, max: widget.landmarkMax)),
      if (widget.save != null) TkSwitchRow(label: 'Save this address', on: _save, onChanged: (v) => setState(() => _save = v)),
      if (widget.save != null && _save) TkKitField(label: 'Name it', hint: 'Home, unless you name it', child: TkTextBox(controller: _name, max: 40)),
    ],
  );
}
