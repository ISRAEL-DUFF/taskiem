// A small line's mark (docs/spec/mobile-app-look.md, "Notices"): a little
// round at its start, its icon and colour by what the line says, coloured as
// the Tools tray's kinds are. The lines come as words, so it reads them; one
// it does not know has the tick.

import 'dart:math' as math;

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';

import '../kit/icon.dart';
import '../theme/look.dart';
import '../theme/theme.dart';

enum DiaryMark {
  done('b-check'),
  waits('b-clock'),
  wrong('b-alert'),
  stopped('b-x'),
  undone('b-refund'),
  sent('b-send'),
  bill('b-file'),
  receipt('b-receipt'),
  paid('b-cash'),
  price('b-tag'),
  stock('b-box'),
  order('b-bag'),
  onWay('b-bike'),
  delivered('b-home'),
  photo('b-image'),
  link('b-link'),
  person('b-person'),
  time('b-calendar');

  const DiaryMark(this.icon);
  final String icon;

  Color ink(BuildContext context) {
    final tray = TkTrayLook.of(context);
    final paper = TkPaperLook.of(context);
    return switch (this) {
      done || receipt || paid || delivered => tray.selling,
      waits => paper.warn,
      wrong => paper.bad,
      stopped || undone => TkTheme.tokens(context).muted,
      sent || bill => tray.money,
      price || stock || order => tray.goods,
      photo || person || time => tray.work,
      onWay || link => tray.yours,
    };
  }
}

/// The first that fits, top to bottom: what went wrong or was stopped before
/// what it was about, a delivery's steps before the order's.
final _marks = <(RegExp, DiaryMark)>[
  (RegExp(r'^Undid\b'), DiaryMark.undone),
  (RegExp(r'^(You )?(cancelled|declined|rejected|blocked|removed|questioned)\b|\b(was|is) (cancelled|voided|declined)\b|\bvoided\b|^Not all of', caseSensitive: false), DiaryMark.stopped),
  (RegExp(r'\bfor approval\b|\bto approve\b|^Waiting\b', caseSensitive: false), DiaryMark.waits),
  (RegExp(r'\bRCT-|^Receipt\b'), DiaryMark.receipt),
  (RegExp(r'\bis on its way\b|^(Offered|Gave) order\b|^(Taking|Passed on|Picked up|At the door)\b|\bto (a )?rider\b', caseSensitive: false), DiaryMark.onWay),
  (RegExp(r'^(You )?delivered\b|\bis delivered\b', caseSensitive: false), DiaryMark.delivered),
  (RegExp(r'^(Price|Prices)\b|^Price list\b|\bquote\b|^Agreed ₦', caseSensitive: false), DiaryMark.price),
  (RegExp(r'^(Paid|Received|Recorded|Matched|Started paying|Told .* you paid|You paid|Refunded|Withdrew|They paid)\b|\bpaid ₦', caseSensitive: false), DiaryMark.paid),
  (RegExp(r'^Counted ₦'), DiaryMark.paid),
  (RegExp(r'^Sent\b', caseSensitive: false), DiaryMark.sent),
  (RegExp(r'\binvoice\b|\bINV-|\bBILL-|\bcredit note\b', caseSensitive: false), DiaryMark.bill),
  (RegExp(r'^Added a photo\b|^New (main )?photo\b|^A photo of\b', caseSensitive: false), DiaryMark.photo),
  (RegExp(r'^Linked with\b|\bto link\b', caseSensitive: false), DiaryMark.link),
  (RegExp(r'^Invited\b|^Merged\b', caseSensitive: false), DiaryMark.person),
  (RegExp(r'\bservice\b|\bbooking\b|^Booked\b', caseSensitive: false), DiaryMark.time),
  (RegExp(r'^Added a row\b'), DiaryMark.done),
  (RegExp(r'^Stock\b|\bstock\b|^(Added|Made one product)\b|^All of order\b', caseSensitive: false), DiaryMark.stock),
  (RegExp(r'\border\b', caseSensitive: false), DiaryMark.order),
  // "Rice, 25kg bag: ₦48,000 → ₦50,000", a price with no word for it.
  (RegExp(r'₦[\d,.]+ → '), DiaryMark.price),
  (RegExp(r' → '), DiaryMark.stock),
];

DiaryMark diaryMarkOf(String words) {
  for (final (re, mark) in _marks) {
    if (re.hasMatch(words)) return mark;
  }
  return DiaryMark.done;
}

/// The round itself, 22 across.
class DiaryDot extends StatelessWidget {
  const DiaryDot(this.mark, {super.key});
  final DiaryMark mark;

  @override
  Widget build(BuildContext context) {
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final ink = mark.ink(context);
    return Container(
      width: 22,
      height: 22,
      alignment: Alignment.center,
      decoration: BoxDecoration(shape: BoxShape.circle, color: ink.withValues(alpha: dark ? 0.22 : 0.15)),
      child: TkIcon(mark.icon, size: 13, stroke: 2, color: ink),
    );
  }
}

/// Words with a small time right after the last of them; on a line of its
/// own only where the last line has no room.
class WordsThenTime extends MultiChildRenderObjectWidget {
  WordsThenTime({super.key, required Widget words, required Widget time, this.gap = 6}) : super(children: [words, time]);
  final double gap;

  @override
  RenderObject createRenderObject(BuildContext context) => _RenderWordsThenTime(gap);

  @override
  void updateRenderObject(BuildContext context, covariant RenderObject renderObject) => (renderObject as _RenderWordsThenTime).gap = gap;
}

class _TimeData extends ContainerBoxParentData<RenderBox> {}

class _RenderWordsThenTime extends RenderBox with ContainerRenderObjectMixin<RenderBox, _TimeData>, RenderBoxContainerDefaultsMixin<RenderBox, _TimeData> {
  _RenderWordsThenTime(this._gap);
  double _gap;
  set gap(double v) {
    if (v == _gap) return;
    _gap = v;
    markNeedsLayout();
  }

  @override
  void setupParentData(RenderBox child) {
    if (child.parentData is! _TimeData) child.parentData = _TimeData();
  }

  static RenderParagraph? _paragraph(RenderObject o) {
    if (o is RenderParagraph) return o;
    RenderParagraph? found;
    o.visitChildren((c) => found ??= _paragraph(c));
    return found;
  }

  /// Where its last line ends.
  static double _end(RenderBox words) {
    var end = words.size.width;
    final p = _paragraph(words);
    if (p != null) {
      final n = p.text.toPlainText(includeSemanticsLabels: false).length;
      final boxes = n == 0 ? const <TextBox>[] : p.getBoxesForSelection(TextSelection(baseOffset: 0, extentOffset: n));
      if (boxes.isNotEmpty) {
        final low = boxes.map((b) => b.bottom).reduce(math.max);
        end = boxes.where((b) => b.bottom > low - 4).map((b) => b.right).reduce(math.max);
      }
    }
    return end;
  }

  @override
  void performLayout() {
    final words = firstChild!, time = lastChild!;
    final room = constraints.loosen();
    words.layout(room, parentUsesSize: true);
    time.layout(room, parentUsesSize: true);
    var end = _end(words);
    if (end + _gap + time.size.width > constraints.maxWidth) {
      // No room after the last word: it goes down with the time.
      words.layout(room.copyWith(maxWidth: math.max(0, constraints.maxWidth - _gap - time.size.width)), parentUsesSize: true);
      end = _end(words);
    }
    final beside = end + _gap + time.size.width <= constraints.maxWidth;
    (time.parentData! as _TimeData).offset = beside ? Offset(end + _gap, words.size.height - time.size.height - 1) : Offset(0, words.size.height);
    size = constraints.constrain(
      beside ? Size(math.max(words.size.width, end + _gap + time.size.width), words.size.height) : Size(math.max(words.size.width, time.size.width), words.size.height + time.size.height),
    );
  }

  @override
  double computeMinIntrinsicWidth(double height) => math.max(firstChild!.getMinIntrinsicWidth(height), lastChild!.getMinIntrinsicWidth(height));

  @override
  double computeMaxIntrinsicWidth(double height) => firstChild!.getMaxIntrinsicWidth(height) + _gap + lastChild!.getMaxIntrinsicWidth(height);

  @override
  bool hitTestChildren(BoxHitTestResult result, {required Offset position}) => defaultHitTestChildren(result, position: position);

  @override
  void paint(PaintingContext context, Offset offset) => defaultPaint(context, offset);
}
