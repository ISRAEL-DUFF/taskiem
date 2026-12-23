// A wallet's balance card (docs/spec/mobile-app-look.md, "The wallet"), as
// a phone bank's: on pine, what is held (available) large with an eye that
// hides it, a line under it (the ledger, when it was read), the account's
// number with Copy and Share, and a row of round actions (Add money, Send,
// Transactions, Statement). The Wallet page opens with it and Money shows
// it at its top.

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'arc_menu.dart' show TkArcGlyph;
import 'icon.dart';
import 'kit.dart';
import 'open.dart';
import 'tap_area.dart';

/// The account money is paid into: its bank, number and name.
typedef TkAccount = ({String bank, String number, String name});

/// "9900 000 001": a ten-digit number in the groups a person reads aloud.
String tkSpacedNumber(String n) => n.length == 10 ? '${n.substring(0, 4)} ${n.substring(4, 7)} ${n.substring(7)}' : n;

/// What a hidden balance shows.
const tkHiddenAmount = '₦ ••••••';

/// One of the card's round actions: its icon over a word.
typedef TkBalanceAction = ({String icon, String label, String? semantics, VoidCallback? onTap});

/// The one action that opens an arc menu (Send's, `showTkArcMenu`): the
/// action with this [label] follows [link] (its disc and word), says it is
/// [open] or not, and a tap gives [onTap] its own context, for the arc.
typedef TkBalanceArc = ({String label, LayerLink link, bool open, void Function(BuildContext action) onTap});

class TkBalanceCard extends StatelessWidget {
  const TkBalanceCard({
    super.key,
    required this.label,
    required this.caption,
    required this.amount,
    this.hidden = false,
    this.onToggle,
    this.line,
    this.account,
    this.accountLine,
    this.onCopy,
    this.onShare,
    this.actions = const [],
    this.onOpen,
    this.openLabel = 'Open',
    this.arc,
  });

  /// Whose money it is ("Taskiem wallet"), small at the top.
  final String label;

  /// What the figure is ("Available balance").
  final String caption;

  /// The figure, as words ("₦125,000.00"); not shown when [hidden].
  final String amount;
  final bool hidden;

  /// The eye: hide or show the figure. Null: no eye.
  final VoidCallback? onToggle;

  /// Under the figure: the ledger, when it was read.
  final String? line;

  /// The account to pay into, with Copy and Share.
  final TkAccount? account;

  /// In the account's place when there is none yet (its number is on its
  /// way, or the money is in an account connected on the web).
  final String? accountLine;
  final VoidCallback? onCopy;
  final VoidCallback? onShare;
  final List<TkBalanceAction> actions;

  /// The action that opens an arc menu, if one does.
  final TkBalanceArc? arc;

  /// The page the card stands for (Money's card opens the Wallet).
  final VoidCallback? onOpen;
  final String openLabel;

  static const _white = Color(0xFFFFFFFF);

  /// The card's figures (the founder's choice, 23 December 2026): Inter,
  /// bold, the ₦ and the kobo as the rest; the balance 31 in the open look.
  static final _balanceStyle = tkDisplay(size: 30, weight: 700, lineHeight: 1.15, color: _white).copyWith(fontFeatures: const [FontFeature.tabularFigures()]);
  static final _openBalanceStyle = _balanceStyle.copyWith(fontSize: 31);

  /// The account number in the open look: its last group quieter, as the
  /// kobo of Today's money; still easy to read, and read out whole.
  static TextSpan _number(String n) {
    final words = tkSpacedNumber(n);
    final at = words.lastIndexOf(' ');
    return TextSpan(
      style: _numberStyle,
      children: [
        TextSpan(text: at < 0 ? words : words.substring(0, at)),
        if (at >= 0) TextSpan(text: words.substring(at), style: TextStyle(color: _white.withValues(alpha: 0.62))),
      ],
    );
  }

  static final _numberStyle = tkText(size: 19, weight: 700, letterSpacing: 0.6, color: _white).copyWith(fontFeatures: const [FontFeature.tabularFigures()]);

  /// Colours as they are; seen by how much red they hold (the mark's
  /// ground has almost none, its lime and white plenty).
  static const _brightOnly = ColorFilter.matrix([
    1, 0, 0, 0, 0, //
    0, 1, 0, 0, 0, //
    0, 0, 1, 0, 0, //
    1.6, 0, 0, 0, -45, //
  ]);

  /// The eye beside the caption.
  Widget _eye(Color ink) => TapArea(
    child: Semantics(
      button: true,
      label: hidden ? 'Show the balance' : 'Hide the balance',
      excludeSemantics: true,
      onTap: onToggle,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onToggle,
        child: Padding(
          padding: const EdgeInsets.all(6),
          child: TkIcon(hidden ? 'b-eye-off' : 'b-eye', size: 19, stroke: 1.8, color: ink),
        ),
      ),
    ),
  );

  /// The open look: no card. On the page's green ([TkPine], the screen's
  /// own top), the balance as its headline, the account and the actions
  /// under thin lines; the brand's mark, faint and large, behind them.
  Widget _open(BuildContext context, bool large) {
    const soft = TkPine.soft;
    final lime = TkLook.of(context).accent;
    final a = account;
    final line = Container(height: 1, color: TkLook.of(context).line);
    Widget words(String icon, String said, String? label, VoidCallback onTap) => TapArea(
      child: Semantics(
        button: true,
        label: said,
        excludeSemantics: true,
        onTap: onTap,
        child: TkPress(
          onTap: onTap,
          scale: 0.95,
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 6),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                TkIcon(icon, size: label == null ? 23 : 19, stroke: 1.9, color: lime),
                if (label != null) ...[const SizedBox(width: 7), Text(label, style: tkText(size: 15.5, weight: 600, lineHeight: 1.2, color: lime))],
              ],
            ),
          ),
        ),
      ),
    );
    final Widget? holds = a == null && (accountLine ?? '').isEmpty
        ? null
        : a == null
        ? Text(accountLine!, style: tkText(size: 14, lineHeight: 1.4, color: soft))
        : () {
            final number = Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text([a.bank, a.name].where((x) => x.isNotEmpty).join(' · '), maxLines: large ? 3 : 2, style: tkText(size: 13, lineHeight: 1.35, color: soft)),
                const SizedBox(height: 2),
                Semantics(
                  label: 'Account number ${a.number.split('').join(' ')}',
                  excludeSemantics: true,
                  child: FittedBox(fit: BoxFit.scaleDown, child: Text.rich(_number(a.number))),
                ),
              ],
            );
            final buttons = Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (onCopy != null) words('b-copy', 'Copy the account number', 'Copy', onCopy!),
                if (onCopy != null && onShare != null) const SizedBox(width: 20),
                if (onShare != null) words('b-share', 'Share the account details', null, onShare!),
              ],
            );
            if (large) return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [number, const SizedBox(height: 10), buttons]);
            return Row(children: [Expanded(child: number), const SizedBox(width: 12), buttons]);
          }();
    return Stack(
      children: [
        // The mark's own file, nothing redrawn. Its ground is dark where the
        // "t" and its dot are bright: the filter lets only the bright
        // through, so no edge of the ground shows on the green's light.
        Positioned(
          right: -104,
          top: -28,
          child: ExcludeSemantics(
            child: Opacity(
              opacity: 0.1,
              child: ColorFiltered(colorFilter: _brightOnly, child: SvgPicture.asset('assets/brand/mark.svg', width: 330, height: 330)),
            ),
          ),
        ),
        Padding(
          padding: const EdgeInsets.fromLTRB(20, 14, 20, 22),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  if (label == 'Taskiem wallet') ClipOval(child: SvgPicture.asset('assets/brand/mark.svg', width: 26, height: 26)) else const TkIcon('b-bank', size: 20, color: _white),
                  const SizedBox(width: 8),
                  Expanded(child: Text(label, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 15, weight: 600, color: _white))),
                  if (onOpen != null) _Pill(label: openLabel, icon: 'b-arrow', after: true, onTap: onOpen!, semantics: openLabel),
                ],
              ),
              const SizedBox(height: 16),
              Row(children: [Flexible(child: Text(caption, style: tkText(size: 14, color: soft))), if (onToggle != null) ...[const SizedBox(width: 2), _eye(soft)]]),
              const SizedBox(height: 2),
              Semantics(
                label: hidden ? '$caption hidden' : '$caption $amount',
                excludeSemantics: true,
                child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(hidden ? tkHiddenAmount : amount, maxLines: 1, style: _openBalanceStyle)),
              ),
              if (this.line != null && this.line!.isNotEmpty) ...[const SizedBox(height: 6), Text(this.line!, style: tkText(size: 14, lineHeight: 1.35, color: soft))],
              if (holds != null) ...[const SizedBox(height: 24), line, const SizedBox(height: 14), holds],
              if (actions.isNotEmpty) ...[
                const SizedBox(height: 16),
                line,
                const SizedBox(height: 16),
                if (large)
                  Wrap(spacing: 8, runSpacing: 12, children: [for (final (i, x) in actions.indexed) SizedBox(width: 120, child: _Action(x, main: i == 0, arc: arc?.label == x.label ? arc : null))])
                else
                  Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [for (final (i, x) in actions.indexed) Expanded(child: _Action(x, main: i == 0, arc: arc?.label == x.label ? arc : null))],
                  ),
              ],
            ],
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final soft = _white.withValues(alpha: 0.74);
    final faint = _white.withValues(alpha: 0.14);
    final large = MediaQuery.textScalerOf(context).scale(10) > 15;
    final a = account;
    if (TkOpen.on(context)) return _open(context, large);
    // Money pages (docs/spec/mobile-app-look.md, "Money pages"), as a bank
    // app's: the balance the hero on the pine card, the account under it
    // with Copy and Share, the round actions under the card on the page.
    final card = Container(
      padding: const EdgeInsets.fromLTRB(18, 14, 18, 16),
      decoration: BoxDecoration(color: t.brand, borderRadius: BorderRadius.circular(22)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              ExcludeSemantics(child: TkIcon('b-bank', size: 16, stroke: 2.2, color: t.brandDark)),
              const SizedBox(width: 7),
              Expanded(
                child: Text(label, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 13, weight: 600, color: t.brandDark)),
              ),
              if (onOpen != null) _Pill(label: openLabel, icon: 'b-arrow', after: true, onTap: onOpen!, semantics: openLabel),
            ],
          ),
          const SizedBox(height: 10),
          Row(
            children: [
              Flexible(child: Text(caption, style: tkText(size: 13.5, weight: 500, color: soft))),
              if (onToggle != null) ...[
                const SizedBox(width: 4),
                TapArea(
                  child: Semantics(
                    button: true,
                    label: hidden ? 'Show the balance' : 'Hide the balance',
                    excludeSemantics: true,
                    onTap: onToggle,
                    child: GestureDetector(
                      behavior: HitTestBehavior.opaque,
                      onTap: onToggle,
                      child: Padding(
                        padding: const EdgeInsets.all(6),
                        child: TkIcon(hidden ? 'b-eye-off' : 'b-eye', size: 18, stroke: 2, color: soft),
                      ),
                    ),
                  ),
                ),
              ],
            ],
          ),
          Semantics(
            label: hidden ? '$caption hidden' : '$caption $amount',
            excludeSemantics: true,
            child: FittedBox(
              fit: BoxFit.scaleDown,
              alignment: Alignment.centerLeft,
              child: Text(
                hidden ? tkHiddenAmount : amount,
                maxLines: 1,
                style: _balanceStyle,
              ),
            ),
          ),
          if (line != null && line!.isNotEmpty) ...[const SizedBox(height: 2), Text(line!, style: tkText(size: 12.5, lineHeight: 1.35, color: soft))],
          if (a != null || (accountLine ?? '').isNotEmpty) ...[
            const SizedBox(height: 14),
            Container(
              padding: const EdgeInsets.fromLTRB(14, 10, 10, 10),
              decoration: BoxDecoration(color: faint, borderRadius: BorderRadius.circular(16)),
              child: a == null
                  ? Text(accountLine!, style: tkText(size: 13, lineHeight: 1.35, color: soft))
                  : () {
                      final words = Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text([a.bank, a.name].where((x) => x.isNotEmpty).join(' · '), maxLines: large ? 3 : 1, overflow: TextOverflow.ellipsis, style: tkText(size: 12.5, color: soft)),
                          Semantics(
                            label: 'Account number ${a.number.split('').join(' ')}',
                            excludeSemantics: true,
                            child: Text(tkSpacedNumber(a.number), style: _numberStyle),
                          ),
                        ],
                      );
                      final buttons = Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          if (onCopy != null) _Pill(label: 'Copy', icon: 'b-copy', onTap: onCopy!, semantics: 'Copy the account number'),
                          if (onCopy != null && onShare != null) const SizedBox(width: 8),
                          if (onShare != null) _Round(icon: 'b-share', onTap: onShare!, semantics: 'Share the account details'),
                        ],
                      );
                      if (large) return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [words, const SizedBox(height: 8), buttons]);
                      return Row(children: [Expanded(child: words), const SizedBox(width: 8), buttons]);
                    }(),
            ),
          ],
        ],
      ),
    );
    if (actions.isEmpty) return card;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        card,
        const SizedBox(height: 16),
        if (large)
          Wrap(spacing: 8, runSpacing: 10, children: [for (final (i, x) in actions.indexed) SizedBox(width: 120, child: _Action(x, main: i == 0, arc: arc?.label == x.label ? arc : null))])
        else
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [for (final (i, x) in actions.indexed) Expanded(child: _Action(x, main: i == 0, arc: arc?.label == x.label ? arc : null))],
          ),
      ],
    );
  }
}

/// A small pill on the card (Copy, Share, Open): lime words on a faint
/// white.
class _Pill extends StatelessWidget {
  const _Pill({required this.label, required this.icon, required this.onTap, required this.semantics, this.after = false});
  final String label;
  final String icon;
  final VoidCallback onTap;
  final String semantics;
  final bool after;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final i = TkIcon(icon, size: 14, stroke: 2.3, color: t.brandDark);
    return TapArea(
      child: Semantics(
        button: true,
        label: semantics,
        excludeSemantics: true,
        onTap: onTap,
        child: TkPress(
          onTap: onTap,
          scale: 0.95,
          child: Container(
            constraints: const BoxConstraints(minHeight: 32),
            padding: const EdgeInsets.symmetric(horizontal: 11, vertical: 6),
            decoration: BoxDecoration(color: const Color(0xFFFFFFFF).withValues(alpha: 0.12), borderRadius: BorderRadius.circular(999)),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (!after) ...[i, const SizedBox(width: 5)],
                Text(label, style: tkText(size: 12.5, weight: 700, lineHeight: 1.2, color: t.brandDark)),
                if (after) ...[const SizedBox(width: 4), i],
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Copy or Share beside the number: its icon, lime on a faint white
/// circle.
class _Round extends StatelessWidget {
  const _Round({required this.icon, required this.onTap, required this.semantics});
  final String icon;
  final VoidCallback onTap;
  final String semantics;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TapArea(
      child: Semantics(
        button: true,
        label: semantics,
        excludeSemantics: true,
        onTap: onTap,
        child: TkPress(
          onTap: onTap,
          scale: 0.92,
          child: Container(
            width: 38,
            height: 38,
            decoration: BoxDecoration(color: const Color(0xFFFFFFFF).withValues(alpha: 0.12), shape: BoxShape.circle),
            alignment: Alignment.center,
            child: TkIcon(icon, size: 17, stroke: 2.2, color: t.brandDark),
          ),
        ),
      ),
    );
  }
}

/// One round action: a lime circle with its pine icon, its word under it.
class _Action extends StatelessWidget {
  const _Action(this.a, {this.main = false, this.arc});
  final TkBalanceAction a;

  /// The first (Add money): lime, filled; the others a green tint.
  final bool main;
  final TkBalanceArc? arc;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final arc = this.arc;
    final onTap = a.onTap == null || arc == null ? a.onTap : () => arc.onTap(context);
    final action = TapArea(
      child: Semantics(
        button: true,
        enabled: onTap != null,
        expanded: arc == null || onTap == null ? null : arc.open,
        label: a.semantics ?? a.label,
        excludeSemantics: true,
        onTap: onTap,
        child: TkPress(
          onTap: onTap,
          child: Opacity(
            opacity: onTap == null ? (TkOpen.on(context) ? 0.5 : 0.45) : 1,
            child: Column(
              children: [
                TkBalanceDisc(icon: a.icon, main: main),
                const SizedBox(height: 6),
                // One word, on one line: made smaller rather than broken.
                FittedBox(
                  fit: BoxFit.scaleDown,
                  child: Text(a.label, textAlign: TextAlign.center, maxLines: 1, style: tkText(size: 13, weight: 500, lineHeight: 1.2, color: t.text)),
                ),
              ],
            ),
          ),
        ),
      ),
    );
    return arc == null ? action : CompositedTransformTarget(link: arc.link, child: action);
  }
}

/// A round action's disc: lime and filled for the first ([main]), a green
/// tint for the others. Given [open] (its arc menu opening, 0 to 1), its
/// icon turns into an × (drawn over the dim by the arc's anchor).
class TkBalanceDisc extends StatelessWidget {
  const TkBalanceDisc({super.key, required this.icon, this.main = false, this.open});
  final String icon;
  final bool main;
  final Animation<double>? open;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final bare = TkOpen.on(context);
    final ink = main ? t.brandDarkText : (bare ? t.text : TkLook.of(context).accent);
    final open = this.open;
    // The open look: only the first keeps its round; the others the icon.
    if (bare && open == null) {
      return Container(
        width: 52,
        height: 52,
        decoration: main ? BoxDecoration(color: t.brandDark, shape: BoxShape.circle) : null,
        alignment: Alignment.center,
        child: TkIcon(icon, size: 26, stroke: main ? 2 : 1.7, duo: true, color: ink),
      );
    }
    return Container(
      width: 48,
      height: 48,
      decoration: BoxDecoration(color: main ? t.brandDark : TkLook.of(context).chipOn, shape: BoxShape.circle),
      alignment: Alignment.center,
      child: open == null ? TkIcon(icon, size: 21, stroke: 2.2, color: ink) : TkArcGlyph(icon: icon, open: open, size: 21, stroke: 2.2, color: ink),
    );
  }
}
