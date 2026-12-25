// Parts the open look's product, stock and booking pages share (docs/spec/
// mobile-app-look.md, "The open look", "Products, stock, bookings and
// suppliers"): the thing a sheet is about, a place for a photo, an amount
// done of an amount.

import 'dart:math' as math;

import 'package:flutter/services.dart' show FilteringTextInputFormatter, LengthLimitingTextInputFormatter;
import 'package:flutter/widgets.dart';

import 'forms.dart' show NairaGroups;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart' show TkIcon;
import 'open.dart';
import 'mobile.dart' show tkWordsWide;
import 'tap_area.dart' show TapArea;
import 'kit.dart' show TkField, TkPress;

/// What a sheet is about, at its top: its picture, its name, what it is, and
/// at the end the figure as it stands ("Now", ₦2,000); with large text the
/// figure goes under the words.
class TkThingHead extends StatelessWidget {
  const TkThingHead({super.key, this.art, required this.title, this.lines = const [], this.label = '', this.figure = '', this.semanticsLabel});
  final Widget? art;
  final String title;

  /// Quiet lines under the name, each whole.
  final List<String> lines;
  final String label;
  final String figure;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    // Beside the figure only where the name's longest word stays whole.
    final nameStyle = tkText(size: 18, weight: 550, lineHeight: 1.3, color: t.text);
    final under = MediaQuery.textScalerOf(context).scale(10) > 13 ||
        figure.length > 12 ||
        (figure.isNotEmpty &&
            tkWordsWide(context, title, nameStyle, word: true) >
                MediaQuery.sizeOf(context).width - 40 - (art == null ? 0 : 80) - 14 - tkWordsWide(context, figure, tkOpenAmount(size: 23, weight: 700, color: t.text)));
    final now = figure.isEmpty
        ? null
        : Column(
            crossAxisAlignment: under ? CrossAxisAlignment.start : CrossAxisAlignment.end,
            children: [
              if (label.isNotEmpty) Text(label, style: small),
              FittedBox(fit: BoxFit.scaleDown, child: Text(figure, maxLines: 1, style: tkOpenAmount(size: 23, weight: 700, color: t.text))),
            ],
          );
    return Semantics(
      container: true,
      label: semanticsLabel,
      excludeSemantics: semanticsLabel != null,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(4, 2, 4, 6),
        child: Row(
          children: [
            if (art != null) ...[ExcludeSemantics(child: art!), const SizedBox(width: 16)],
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(title, style: nameStyle),
                  for (final l in lines) Text(l, style: small),
                  if (under && now != null) Padding(padding: const EdgeInsets.only(top: 4), child: now),
                ],
              ),
            ),
            if (!under && now != null) ...[const SizedBox(width: 12), now],
          ],
        ),
      ),
    );
  }
}

/// Where a photo goes, before there is one: a dashed square ([child] in it);
/// pressed, it adds one.
class TkDashedSquare extends StatelessWidget {
  const TkDashedSquare({super.key, required this.side, required this.child, this.onTap, this.semantics});
  final double side;
  final Widget child;
  final VoidCallback? onTap;
  final String? semantics;

  @override
  Widget build(BuildContext context) {
    final box = CustomPaint(
      painter: _DashedEdge(tkOpenEdge(context), side * 0.26),
      child: SizedBox(width: side, height: side, child: Center(child: child)),
    );
    if (onTap == null) return ExcludeSemantics(child: box);
    return TapArea(
      child: Semantics(button: true, label: semantics, excludeSemantics: true, onTap: onTap, child: TkPress(onTap: onTap, child: box)),
    );
  }
}

/// Where a file goes, before there is one: a dashed box across the sheet,
/// what to choose in green words under an arrow; pressed, it opens the
/// phone's own.
class TkDashedBox extends StatelessWidget {
  const TkDashedBox({super.key, required this.label, this.icon = 'b-upload', this.onTap, this.height = 124, this.sub = '', this.semantics});
  final String label, icon;

  /// A quiet line under [label] (what it may be; Change the file).
  final String sub;

  /// What a screen reader hears it as, when not [label].
  final String? semantics;
  final VoidCallback? onTap;
  final double height;

  @override
  Widget build(BuildContext context) {
    final ink = onTap == null ? TkTheme.tokens(context).muted : TkLook.of(context).accent;
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 4, 4, 0),
      child: Semantics(
        button: true,
        enabled: onTap != null,
        label: semantics ?? label,
        excludeSemantics: true,
        onTap: onTap,
        child: TkPress(
          onTap: onTap,
          scale: 0.985,
          child: CustomPaint(
            painter: _DashedEdge(tkOpenEdge(context), 20),
            child: Container(
              constraints: BoxConstraints(minHeight: height),
              padding: const EdgeInsets.all(16),
              alignment: Alignment.center,
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TkIcon(icon, size: 27, stroke: 1.8, color: ink),
                  const SizedBox(height: 7),
                  Text(label, textAlign: TextAlign.center, style: tkText(size: sub.isEmpty ? 16 : 17, weight: sub.isEmpty ? 600 : 550, lineHeight: 1.35, color: sub.isEmpty ? ink : TkTheme.tokens(context).text)),
                  if (sub.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 6), child: Text(sub, textAlign: TextAlign.center, style: tkText(size: 14, lineHeight: 1.4, color: TkTheme.tokens(context).muted))),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _DashedEdge extends CustomPainter {
  const _DashedEdge(this.color, this.radius);
  final Color color;
  final double radius;

  @override
  void paint(Canvas canvas, Size size) {
    final path = Path()..addRRect(RRect.fromRectAndRadius((Offset.zero & size).deflate(0.9), Radius.circular(radius)));
    final pen = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.8;
    for (final m in path.computeMetrics()) {
      for (var d = 0.0; d < m.length; d += 10) {
        canvas.drawPath(m.extractPath(d, d + 6), pen);
      }
    }
  }

  @override
  bool shouldRepaint(_DashedEdge old) => old.color != color || old.radius != radius;
}

/// How much is done of how much: the figure large, the words after it quiet
/// ("143 sold of 200"), and a bar as far as it went; no bar without [share].
class TkDoneOf extends StatelessWidget {
  const TkDoneOf({super.key, required this.figure, required this.words, this.late = '', this.share});
  final String figure;
  final String words;

  /// After [words], in amber.
  final String late;
  final double? share;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 4),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text.rich(
            TextSpan(
              text: figure,
              style: tkOpenAmount(size: 30, weight: 700, color: t.text),
              children: [
                TextSpan(text: ' $words', style: tkText(size: 17, weight: 500, letterSpacing: 0, color: t.muted)),
                if (late.isNotEmpty) TextSpan(text: ' · $late', style: tkText(size: 17, weight: 600, letterSpacing: 0, color: look.orangeInk)),
              ],
            ),
          ),
          if (share != null)
            Padding(
              padding: const EdgeInsets.only(top: 9),
              child: ExcludeSemantics(
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(9),
                  child: SizedBox(
                    height: 8,
                    child: ColoredBox(
                      color: look.line,
                      child: FractionallySizedBox(alignment: Alignment.centerLeft, widthFactor: share!.clamp(0.0, 1.0), child: ColoredBox(color: look.on)),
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

/// Two short fields side by side (Name and Unit); one under the other with
/// large text. [wide] is how much wider the first is.
class TkTwoFields extends StatelessWidget {
  const TkTwoFields(this.first, this.second, {super.key, this.wide = 1, this.gap = 22, this.end = false});
  final Widget first;
  final Widget second;
  final double wide;

  /// Between them.
  final double gap;

  /// Level at their boxes, not their labels.
  final bool end;

  @override
  Widget build(BuildContext context) {
    if (MediaQuery.textScalerOf(context).scale(10) > 13) {
      return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [first, const SizedBox(height: 17), second]);
    }
    return Row(
      crossAxisAlignment: end ? CrossAxisAlignment.end : CrossAxisAlignment.start,
      children: [Expanded(flex: (30 * wide).round(), child: first), SizedBox(width: gap), Expanded(flex: 30, child: second)],
    );
  }
}

/// How many of a thing, typed at its row's end (a count of the shelf): the
/// figure on a short line of its own.
class TkCountBox extends StatefulWidget {
  const TkCountBox({super.key, required this.controller, required this.label, this.money = false, this.enabled = true});

  /// An amount in naira: ₦ before it, its thousands apart.
  final bool money;
  final bool enabled;
  final TextEditingController controller;
  final String label;

  @override
  State<TkCountBox> createState() => _TkCountBoxState();
}

class _TkCountBoxState extends State<TkCountBox> {
  late final _focus = FocusNode()..addListener(() => setState(() {}));

  @override
  void dispose() {
    _focus.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final on = _focus.hasFocus;
    final money = widget.money;
    final style = tkText(size: money ? 19 : 23, weight: 700, color: t.text);
    return Semantics(
      label: widget.label,
      textField: true,
      enabled: widget.enabled,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: widget.enabled ? _focus.requestFocus : null,
        child: ConstrainedBox(
          // As wide as six figures at the text size in force.
          constraints: BoxConstraints(minWidth: 82, maxWidth: math.max(110, tkWordsWide(context, money ? '₦10,000,000' : '000000', style) + 8), minHeight: 48),
          child: IntrinsicWidth(
            child: Container(
              alignment: Alignment.centerRight,
              decoration: BoxDecoration(border: Border(bottom: BorderSide(color: on ? TkLook.of(context).on : TkLook.of(context).line, width: on ? 2 : 1.5))),
              child: Stack(
                alignment: Alignment.centerRight,
                children: [
                  ListenableBuilder(
                    listenable: widget.controller,
                    builder: (context, _) => widget.controller.text.isNotEmpty || on ? const SizedBox.shrink() : ExcludeSemantics(child: Text('–', style: tkText(size: 23, color: t.muted))),
                  ),
                  Row(mainAxisSize: MainAxisSize.min, children: [
                    if (money) ListenableBuilder(listenable: widget.controller, builder: (context, _) => widget.controller.text.isEmpty && !on ? const SizedBox.shrink() : ExcludeSemantics(child: Text('₦', style: style))),
                    Flexible(child: EditableText(
                    controller: widget.controller,
                    readOnly: !widget.enabled,
                    focusNode: _focus,
                    textAlign: TextAlign.right,
                    keyboardType: TextInputType.number,
                    inputFormatters: money ? [FilteringTextInputFormatter.allow(RegExp(r'[\d,.]')), NairaGroups()] : [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(7)],
                    style: style,
                    cursorColor: t.text,
                    backgroundCursorColor: t.muted,
                    showCursor: !TkField.debugHideCaret,
                  )),
                  ]),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// What two fields side by side mean, quiet under them both.
class TkFieldNote extends StatelessWidget {
  const TkFieldNote(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) => Transform.translate(
    offset: const Offset(0, -9),
    child: Text(words, style: tkText(size: 14, lineHeight: 1.42, color: TkTheme.tokens(context).muted)),
  );
}
