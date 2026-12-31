// Parts the open look's chat pages share (docs/spec/mobile-app-look.md,
// "The open look", "The Chats pages"): a page's own actions on soft rounds,
// something to agree to with its tick at the end, a × at a row's end, and a
// sheet about one thing with its picture in the middle.

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart' show TkIcon;
import 'kit.dart' show TkPress;
import 'mobile.dart' show TkHeadButton;
import 'open.dart';
import 'open_pay.dart' show TkTaskRing;
import 'round_actions.dart' show TkRoundAction;
import 'sheet.dart' show TkSheet;
import 'sure.dart' show TkEvenText;
import 'tap_area.dart';

/// What can be done with what the page is about, under its name: rounds in a
/// row with their words under them, the first filled (Add people, Invite
/// link, Edit); [even]: none filled, as none is the one to do (Search, Pin).
class TkSoftActions extends StatelessWidget {
  const TkSoftActions({super.key, required this.items, this.even = false});
  final List<TkRoundAction> items;
  final bool even;

  @override
  Widget build(BuildContext context) {
    if (items.isEmpty) return const SizedBox.shrink();
    // Wider with large text, so no word is broken; what no longer fits
    // beside the others goes under them.
    final text = MediaQuery.textScalerOf(context).scale(100) / 100;
    return LayoutBuilder(
      builder: (context, box) {
        final share = box.maxWidth / items.length;
        final wide = text <= 1.3 ? share.clamp(0.0, 110.0) : (110 * text).clamp(0.0, 170.0);
        return _rounds(context, wide);
      },
    );
  }

  Widget _rounds(BuildContext context, double wide) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Wrap(
      alignment: WrapAlignment.center,
      runSpacing: 12,
      children: [
        for (final (i, a) in items.indexed)
          SizedBox(
            width: wide,
            child: TapArea(
              child: Semantics(
                button: true,
                enabled: a.onTap != null,
                label: a.semantics ?? a.label,
                excludeSemantics: true,
                onTap: a.onTap,
                child: TkPress(
                  onTap: a.onTap,
                  child: Opacity(
                    opacity: a.onTap == null ? 0.5 : 1,
                    child: Column(
                      children: [
                        Container(
                          width: 54,
                          height: 54,
                          alignment: Alignment.center,
                          decoration: BoxDecoration(shape: BoxShape.circle, color: i == 0 && !even ? t.primary : look.soft),
                          child: TkIcon(a.icon, size: 24, stroke: 1.8, color: i == 0 && !even ? t.primaryText : look.icon),
                        ),
                        const SizedBox(height: 8),
                        Text(a.label, textAlign: TextAlign.center, style: tkText(size: 14, weight: 550, lineHeight: 1.3, color: t.text)),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ),
      ],
    );
  }
}

/// Something to agree to before it is sent, whole, its tick at its end.
class TkAgree extends StatelessWidget {
  const TkAgree(this.words, {super.key, required this.on, required this.onTap});
  final String words;
  final bool on;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Semantics(
    checked: on,
    child: MergeSemantics(
      child: TkPress(
        onTap: onTap,
        scale: 0.985,
        child: Padding(
          padding: const EdgeInsets.fromLTRB(4, 12, 4, 12),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(child: Text(words, style: tkText(size: 15.5, lineHeight: 1.42, color: TkTheme.tokens(context).text))),
              const SizedBox(width: 16),
              TkTaskRing(done: on),
            ],
          ),
        ),
      ),
    ),
  );
}

/// A × at a row's end that takes it out of the list.
class TkTakeOut extends StatelessWidget {
  const TkTakeOut({super.key, required this.semantics, this.onTap});
  final String semantics;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => Semantics(
    button: true,
    enabled: onTap != null,
    label: semantics,
    excludeSemantics: true,
    onTap: onTap,
    child: TapArea(
      child: TkPress(
        onTap: onTap,
        child: SizedBox(width: 40, height: 40, child: Align(alignment: Alignment.centerRight, child: TkIcon('b-x', size: 21, stroke: 2, color: TkTheme.tokens(context).muted))),
      ),
    ),
  );
}

/// A sheet about one thing, its picture in the middle: a small line at the
/// top (where it is), the mark, its [title], quiet [line]s, and [children]
/// under them.
class TkMiddleSheet extends StatelessWidget {
  const TkMiddleSheet({super.key, this.crumb = '', required this.icon, this.face, required this.title, this.line = '', this.children = const [], this.footer});
  final String crumb, icon, title, line;

  /// In the mark's place (a person, a business).
  final Widget? face;
  final List<Widget> children;
  final Widget? footer;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkSheet(
      title: title,
      head: false,
      fit: true,
      bareFooter: true,
      footer: footer,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 4, 16, footer == null ? 22 + MediaQuery.paddingOf(context).bottom : 16),
        children: [
          Row(
            children: [
              Expanded(child: Padding(padding: const EdgeInsets.only(left: 4), child: Text(crumb, style: tkText(size: 14, lineHeight: 1.35, color: t.muted)))),
              TkHeadButton(icon: 'b-x', label: 'Close', onTap: () => Navigator.of(context).pop()),
            ],
          ),
          Center(child: face ?? TkMark(icon, duo: true, ink: TkLook.of(context).accent, ground: tkMarkGround(context))),
          const SizedBox(height: 15),
          Semantics(header: true, child: Text(title, textAlign: TextAlign.center, style: tkOpenType(title, size: 25, lineHeight: 1.2, color: t.text))),
          if (line.isNotEmpty) Padding(padding: const EdgeInsets.fromLTRB(12, 6, 12, 0), child: TkEvenText(line, style: tkText(size: 16, lineHeight: 1.45, color: t.muted))),
          ...children,
        ],
      ),
    );
  }
}
