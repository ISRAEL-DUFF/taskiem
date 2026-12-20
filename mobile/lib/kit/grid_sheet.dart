// A sheet of round buttons from the bottom, as WhatsApp's attach (the
// founder, 11 December 2026: "implement WhatsApp style for the attach on
// chat"; docs/spec/mobile-app-look.md, "Attach's and Send's arcs"): the grab bar, no
// title, the buttons four to a row with their words under them, over the
// dimmed page. Swiped down, a tap on the dim or back closes it; a tap on a
// button closes it, then does what the button does.
//
// Each kind of button has its own colour (coloured icons, chosen with the
// drawing): the icon in it on a soft round of it, from the theme's
// `attach*` tokens (shared with the web's `--attach-*`), never typed in.
// With none, the calm grey icon on the soft round.

import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart' show TkAppLook, TkPress;
import 'sheet.dart';
import 'tap_area.dart';

/// The kinds of button, each with its colour (the theme's `attach*`).
enum TkGridColour {
  photo,
  camera,
  document,
  saved,
  order,
  invoice,
  offer,
  send,
  bill;

  /// The icon's colour and its round's, in [t]'s theme.
  (Color ink, Color soft) of(TkTokens t) => switch (this) {
    photo => (t.attachPhoto, t.attachPhotoSoft),
    camera => (t.attachCamera, t.attachCameraSoft),
    document => (t.attachDocument, t.attachDocumentSoft),
    saved => (t.attachSaved, t.attachSavedSoft),
    order => (t.attachOrder, t.attachOrderSoft),
    invoice => (t.attachInvoice, t.attachInvoiceSoft),
    offer => (t.attachOffer, t.attachOfferSoft),
    send => (t.attachSend, t.attachSendSoft),
    bill => (t.attachBill, t.attachBillSoft),
  };
}

/// One button: its words, its `b-…` icon, its colour, and what it does
/// (run once the sheet has closed).
class TkGridItem {
  const TkGridItem({required this.label, required this.icon, required this.onTap, this.colour});
  final String label;
  final String icon;
  final VoidCallback onTap;
  final TkGridColour? colour;
}

/// As drawn: 56 px rounds, 12.5 words 8 under them, rows 18 apart and
/// columns 6, inside 14 from the sides and 22 from the bottom.
const tkGridDisc = 56.0;
const tkGridAcross = 4;
const tkGridRowGap = 18.0;
const tkGridColumnGap = 6.0;

TextStyle _labelStyle(Color color) => tkText(size: 12.5, weight: 500, lineHeight: 1.2, color: color);

/// Opens the sheet of [items] over the page, named [label] to a screen
/// reader; a button tapped closes it, then runs. The future ends when it
/// has closed (and the button tapped has run).
Future<void> showTkGridSheet(BuildContext context, {required String label, required List<TkGridItem> items}) async {
  final chosen = await showTkSheet<TkGridItem>(context, (context) => TkAppLook(child: TkGridSheet(label: label, items: items)));
  chosen?.onTap();
}

/// The sheet itself: a [TkSheet] with no head, as tall as its buttons.
class TkGridSheet extends StatelessWidget {
  const TkGridSheet({super.key, required this.label, required this.items});
  final String label;
  final List<TkGridItem> items;

  /// How many to a row: four, fewer where large text would split a word
  /// (each word then still whole on its line).
  static int across(BuildContext context, double width, List<TkGridItem> items) {
    final scaler = MediaQuery.textScalerOf(context);
    var widest = 0.0;
    for (final it in items) {
      for (final word in it.label.split(' ')) {
        final p = TextPainter(text: TextSpan(text: word, style: _labelStyle(const Color(0xFF000000))), textScaler: scaler, textDirection: TextDirection.ltr, maxLines: 1)..layout();
        widest = math.max(widest, p.width);
        p.dispose();
      }
    }
    for (var n = tkGridAcross; n > 2; n--) {
      if ((width - tkGridColumnGap * (n - 1)) / n >= widest + 2) return n;
    }
    return 2;
  }

  @override
  Widget build(BuildContext context) {
    final bottom = MediaQuery.paddingOf(context).bottom;
    return TkSheet(
      title: label,
      head: false,
      fit: true,
      body: SingleChildScrollView(
        // Under the grab bar (10 over it, 4 under), 18 to the first row.
        padding: EdgeInsets.fromLTRB(14, 14, 14, 22 + bottom),
        child: LayoutBuilder(
          builder: (context, box) {
            final n = across(context, box.maxWidth, items);
            final cell = (box.maxWidth - tkGridColumnGap * (n - 1)) / n;
            final route = ModalRoute.of(context)?.animation;
            return Wrap(
              spacing: tkGridColumnGap,
              runSpacing: tkGridRowGap,
              children: [
                for (final (i, it) in items.indexed)
                  SizedBox(width: cell, child: _Rise(animation: route, index: i, child: _GridButton(item: it))),
              ],
            );
          },
        ),
      ),
    );
  }
}

/// Each button rises a little and fades in as the sheet comes up, 25 ms
/// after the one before (as drawn); with less motion, there at once.
class _Rise extends StatelessWidget {
  const _Rise({required this.animation, required this.index, required this.child});
  final Animation<double>? animation;
  final int index;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final a = animation;
    if (a == null) return child;
    // Over the sheet's 420 ms: from 60 ms + 25 each, for 220.
    final from = math.min(0.8, (60 + index * 25) / 420);
    final curve = CurvedAnimation(parent: a, curve: Interval(from, math.min(1, from + 220 / 420), curve: Curves.easeOut));
    return AnimatedBuilder(
      animation: curve,
      builder: (context, child) {
        // Leaving, the sheet takes them down with it.
        final v = a.status == AnimationStatus.reverse ? 1.0 : curve.value;
        return Opacity(opacity: v, child: Transform.translate(offset: Offset(0, 10 * (1 - v)), child: child));
      },
      child: child,
    );
  }
}

class _GridButton extends StatelessWidget {
  const _GridButton({required this.item});
  final TkGridItem item;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final (ink, soft) = item.colour?.of(t) ?? (look.icon, look.soft);
    void tap() => Navigator.of(context).pop(item);
    return TapArea(
      child: Semantics(
        button: true,
        label: item.label,
        excludeSemantics: true,
        onTap: tap,
        child: TkPress(
          onTap: tap,
          scale: 0.93,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: tkGridDisc,
                height: tkGridDisc,
                decoration: BoxDecoration(color: soft, shape: BoxShape.circle),
                alignment: Alignment.center,
                child: TkIcon(item.icon, size: 24, stroke: 1.9, color: ink),
              ),
              const SizedBox(height: 8),
              Text(item.label, textAlign: TextAlign.center, style: _labelStyle(t.text)),
            ],
          ),
        ),
      ),
    );
  }
}
