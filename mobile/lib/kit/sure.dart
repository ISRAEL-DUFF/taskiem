// The sheet that asks before something is done (docs/spec/mobile-app-look.md,
// "The open look"): what or whom it is about at the top (a face, or an icon
// on a pale round), the question in Geologica, what will happen in grey,
// money on a line of its own, one button the sheet's width that says what
// it does, and the quiet way out under it. As tall as it is, never a title
// over a paragraph and an empty page. `askSure` (chat/groups.dart) and the
// orders' own (chat/order_decide.dart) are both this.

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart';
import 'notice.dart' show TkNoticeAside;
import 'open.dart' show tkOpenAmount;
import 'sheet.dart';

class TkSureSheet extends StatelessWidget {
  const TkSureSheet({super.key, required this.title, required this.mark, this.about, this.receipt = const [], this.sum, required this.ok, this.danger = false, this.note, required this.no});

  final String title;

  /// Whom or what it is about: a face, or a [TkSureIcon].
  final Widget mark;

  /// Under the question: what will happen ([TkEvenText]), or who.
  final Widget? about;

  /// The lines of a receipt, over the sum.
  final List<Widget> receipt;

  /// Money: its words and the figure ("They owe", "₦42,500").
  final (String, String)? sum;
  final String ok;
  final bool danger;

  /// A short line under the button.
  final String? note;

  /// The way out: Not now, Keep it.
  final String no;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final line = Container(height: 1, color: TkLook.of(context).line);
    return TkNoticeAside(
      child: TkSheet(
        title: title,
        head: false,
        fit: true,
        body: SingleChildScrollView(
          padding: EdgeInsets.fromLTRB(24, 18, 24, 10 + MediaQuery.paddingOf(context).bottom),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Center(child: ExcludeSemantics(child: mark)),
              const SizedBox(height: 16),
              Semantics(
                header: true,
                child: Text(title, textAlign: TextAlign.center, style: tkOpenType(title, size: 25, lineHeight: 1.2, color: t.text)),
              ),
              ?about,
              if (receipt.isNotEmpty) ...[const SizedBox(height: 22), line, const SizedBox(height: 9), ...receipt, const SizedBox(height: 9), line, const SizedBox(height: 16)],
              if (receipt.isEmpty && sum != null) ...[const SizedBox(height: 22), line, const SizedBox(height: 16)],
              if (sum case (final words, final figure))
                MergeSemantics(
                  child: Row(
                    children: [
                      Text(words, style: tkText(size: 16, lineHeight: 1.35, color: t.muted)),
                      const SizedBox(width: 14),
                      // Whole, always: too wide, it shrinks.
                      Expanded(
                        child: Align(
                          alignment: Alignment.centerRight,
                          child: FittedBox(fit: BoxFit.scaleDown, child: Text(figure, maxLines: 1, style: tkOpenAmount(color: t.text, size: 26, weight: 700))),
                        ),
                      ),
                    ],
                  ),
                ),
              SizedBox(height: sum == null ? 28 : 24),
              TkCta(label: ok, danger: danger, waits: false, onTap: () => Navigator.of(context).pop(true)),
              if (note != null) ...[
                const SizedBox(height: 12),
                Text(note!, textAlign: TextAlign.center, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
              ] else
                const SizedBox(height: 6),
              Center(child: TkTextButton(label: no, onTap: () => Navigator.of(context).pop(false))),
            ],
          ),
        ),
      ),
    );
  }
}

/// What it is about when it is no one: its icon on a pale round, red for
/// what removes or ends something, else green.
class TkSureIcon extends StatelessWidget {
  const TkSureIcon(this.icon, {super.key, this.danger = false});
  final String icon;
  final bool danger;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final ink = danger ? look.redInk : look.accent;
    return Container(
      width: 68,
      height: 68,
      alignment: Alignment.center,
      decoration: BoxDecoration(shape: BoxShape.circle, color: ink.withValues(alpha: 0.11)),
      child: TkIcon(icon, size: 30, color: ink, duo: true),
    );
  }
}

/// Centred words in lines of about one length: the narrowest width that
/// takes no more lines, so no word is left alone on the last.
class TkEvenText extends StatelessWidget {
  const TkEvenText(this.words, {super.key, required this.style});
  final String words;
  final TextStyle style;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, box) {
      final p = TextPainter(
        text: TextSpan(text: words, style: DefaultTextStyle.of(context).style.merge(style)),
        textDirection: Directionality.of(context),
        textScaler: MediaQuery.textScalerOf(context),
      );
      double tall(double w) => (p..layout(maxWidth: w)).height;
      final all = box.maxWidth;
      final height = tall(all);
      var low = all / 2, high = all;
      while (high - low > 2) {
        final mid = (low + high) / 2;
        tall(mid) <= height ? high = mid : low = mid;
      }
      p.dispose();
      return Center(
        child: ConstrainedBox(
          constraints: BoxConstraints(maxWidth: high.ceilToDouble().clamp(0, all)),
          child: Text(words, textAlign: TextAlign.center, style: style),
        ),
      );
    },
  );
}
