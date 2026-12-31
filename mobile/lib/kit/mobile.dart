// The app's own look for the pages away from the chat: a phone's, not the
// web's. A head with a large title and icon buttons (no paragraph under it),
// a pine summary whose figure counts up, chips that scroll sideways, sections
// with "See all ›", compact rows (one line each, the amount and its status
// at the end), a grid of tiles for the pages behind it; and the motion: a
// screen slides in from the right, a page's parts rise in one after another,
// a figure counts up. All of it stands still when the phone asks for less
// motion.

import 'dart:math' as math;

import 'package:flutter/material.dart' show RefreshIndicator;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../chat/thread.dart' show ChatHeadBar;
import '../chat/words.dart' show CardTone, naira, nairaShort;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart';
import 'open.dart';
import 'open_money.dart' show TkFactLines, TkGoes, TkWrong;
import 'open_pay.dart' show TkEndActs, TkTimes;
import 'open_settings.dart' show TkEndGoes, TkEndWords;
import 'open_stock.dart' show TkCountBox;
import 'look.dart' show tkTabular, tkFaceGrey, tkFaceTint;
import 'list.dart' show TkLoading;
import 'sheet.dart' show TkCta, TkGhostButton, TkSheet;
import 'tap_area.dart';
import 'forms.dart' show TkStepper, TkSwitch;

bool _still(BuildContext context) => MediaQuery.maybeDisableAnimationsOf(context) ?? false;

// --- motion ---

/// A screen pushed over another: it slides in from the right as the one
/// under it drifts left, as a phone's screens do; back, the other way.
class TkRoute<T> extends PageRouteBuilder<T> {
  TkRoute({required super.pageBuilder, super.settings, Duration? transitionDuration, Duration? reverseTransitionDuration})
    : super(
        transitionDuration: transitionDuration ?? const Duration(milliseconds: 320),
        reverseTransitionDuration: reverseTransitionDuration ?? const Duration(milliseconds: 260),
        transitionsBuilder: tkSlide,
      );

  /// Only a screen over it moves it aside, not a modal or a sheet.
  @override
  bool canTransitionTo(TransitionRoute<dynamic> nextRoute) => nextRoute is TkRoute;

  /// The [TkRoute]s sliding in or out now: what is under them waits
  /// ([TkCoveredBuilder]).
  static final sliding = ValueNotifier<int>(0);
  bool _sliding = false;

  void _slide(AnimationStatus s) {
    if (s.isAnimating == _sliding) return;
    _sliding = s.isAnimating;
    sliding.value += _sliding ? 1 : -1;
  }

  @override
  void install() {
    super.install();
    animation!.addStatusListener(_slide);
  }

  @override
  void dispose() {
    animation?.removeStatusListener(_slide);
    if (_sliding) sliding.value -= 1;
    _sliding = false;
    super.dispose();
  }

  /// Android's back gesture (predictive back): the screen follows the
  /// finger ([_TkBackGesture]); let go, it slides on out from where it is,
  /// rather than first jumping back to where it started.
  @override
  void handleCommitBackGesture() {
    final c = controller;
    if (isCurrent) navigator?.pop();
    if (c != null && c.isAnimating) {
      late final AnimationStatusListener done;
      done = (_) {
        navigator?.didStopUserGesture();
        c.removeStatusListener(done);
      };
      c.addStatusListener(done);
    } else {
      navigator?.didStopUserGesture();
    }
  }

  @override
  Widget buildTransitions(BuildContext context, Animation<double> animation, Animation<double> secondaryAnimation, Widget child) =>
      _TkBackGesture(route: this, child: super.buildTransitions(context, animation, secondaryAnimation, child));
}

/// Android's predictive back gesture on a [TkRoute] (as Material's
/// PredictiveBackPageTransitionsBuilder, which the app does not use): the
/// screen slides with the finger, back in if the gesture is let go, out if
/// it is done. The Back button and the app's own back arrow pop as before,
/// with the slide out.
class _TkBackGesture extends StatefulWidget {
  const _TkBackGesture({required this.route, required this.child});
  final TkRoute<dynamic> route;
  final Widget child;

  @override
  State<_TkBackGesture> createState() => _TkBackGestureState();
}

class _TkBackGestureState extends State<_TkBackGesture> with WidgetsBindingObserver {
  bool _on = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  bool handleStartBackGesture(PredictiveBackEvent backEvent) {
    final r = widget.route;
    _on = !backEvent.isButtonEvent && r.isCurrent && r.popGestureEnabled;
    if (_on) r.handleStartBackGesture(progress: 1 - backEvent.progress);
    return _on;
  }

  @override
  void handleUpdateBackGestureProgress(PredictiveBackEvent backEvent) {
    if (_on) widget.route.handleUpdateBackGestureProgress(progress: 1 - backEvent.progress);
  }

  @override
  void handleCancelBackGesture() {
    if (_on) widget.route.handleCancelBackGesture();
    _on = false;
  }

  @override
  void handleCommitBackGesture() {
    if (_on) widget.route.handleCommitBackGesture();
    _on = false;
  }

  @override
  Widget build(BuildContext context) => widget.child;
}

/// A [ListenableBuilder] for a screen that others slide over (the chats
/// list under a chat): while one slides over it or back off it, what
/// changes waits for the slide to end, so the list is not rebuilt under a
/// chat sliding away (the founder's feedback of 25 November 2026: "going
/// back doesn't visibly slide out").
class TkCoveredBuilder extends StatefulWidget {
  const TkCoveredBuilder({super.key, required this.listenable, required this.builder});
  final Listenable listenable;
  final WidgetBuilder builder;

  @override
  State<TkCoveredBuilder> createState() => _TkCoveredBuilderState();
}

class _TkCoveredBuilderState extends State<TkCoveredBuilder> {
  bool _waiting = false;

  @override
  void initState() {
    super.initState();
    widget.listenable.addListener(_changed);
    TkRoute.sliding.addListener(_moved);
  }

  @override
  void didUpdateWidget(TkCoveredBuilder old) {
    super.didUpdateWidget(old);
    if (old.listenable != widget.listenable) {
      old.listenable.removeListener(_changed);
      widget.listenable.addListener(_changed);
    }
  }

  @override
  void dispose() {
    widget.listenable.removeListener(_changed);
    TkRoute.sliding.removeListener(_moved);
    super.dispose();
  }

  void _changed() {
    if (TkRoute.sliding.value == 0) {
      setState(() {});
    } else {
      _waiting = true;
    }
  }

  void _moved() {
    if (TkRoute.sliding.value == 0 && _waiting && mounted) {
      _waiting = false;
      setState(() {});
    }
  }

  @override
  Widget build(BuildContext context) => widget.builder(context);
}

/// Runs [then] once the screen [context] is on has finished sliding in (at
/// once when it has, or it does not slide): what a chat reads besides its
/// messages (its tags, services, tools) waits, so the slide itself has the
/// phone to itself (the founder's feedback of 25 November 2026).
void afterSlideIn(BuildContext context, VoidCallback then) {
  final a = ModalRoute.of(context)?.animation;
  if (a == null || a.status == AnimationStatus.completed) {
    then();
    return;
  }
  late final AnimationStatusListener done;
  done = (s) {
    if (s == AnimationStatus.forward) return;
    a.removeStatusListener(done);
    if (s == AnimationStatus.completed) then();
  };
  a.addStatusListener(done);
}

/// [TkRoute]'s motion.
Widget tkSlide(BuildContext context, Animation<double> a, Animation<double> under, Widget child) {
  if (_still(context)) return child;
  final route = ModalRoute.of(context);
  // Following a finger (Android's back gesture): as far as it has gone.
  final dragged = route?.navigator?.userGestureInProgress ?? false;
  final inn = dragged ? a : CurvedAnimation(parent: a, curve: Curves.easeOutCubic, reverseCurve: Curves.easeInCubic);
  final out = CurvedAnimation(parent: under, curve: Curves.easeOutCubic, reverseCurve: Curves.easeInCubic);
  return SlideTransition(
    position: Tween(begin: const Offset(1, 0), end: Offset.zero).animate(inn),
    child: SlideTransition(
      position: Tween(begin: Offset.zero, end: const Offset(-0.28, 0)).animate(out),
      child: DecoratedBox(
        decoration: const BoxDecoration(boxShadow: [BoxShadow(color: Color(0x22000000), blurRadius: 16)]),
        child: child,
      ),
    ),
  );
}

/// Pushes [page] with [TkRoute].
Future<T?> tkPush<T>(BuildContext context, Widget page) => Navigator.of(context).push<T>(TkRoute<T>(pageBuilder: (_, _, _) => page));

/// A part of a page. It used to rise in (styles.css rise-in), but the page
/// already slides in from the right as a phone's do, and the parts rising
/// after it read as a flicker on a real phone (14 November 2026): a page's
/// parts are simply there when it arrives.
class TkEnter extends StatelessWidget {
  const TkEnter({super.key, required this.child, this.index = 0});
  final Widget child;
  final int index;

  @override
  Widget build(BuildContext context) => child;
}

/// An amount in naira counting up to [kobo] (from where it was, when it
/// changes). A screen reader hears the amount itself.
class TkCountUp extends StatefulWidget {
  const TkCountUp(this.kobo, {super.key, required this.style, this.format = naira, this.textAlign});
  final int kobo;
  final TextStyle style;
  final String Function(int) format;
  final TextAlign? textAlign;

  @override
  State<TkCountUp> createState() => _TkCountUpState();
}

class _TkCountUpState extends State<TkCountUp> with SingleTickerProviderStateMixin {
  late final _a = AnimationController(vsync: this, duration: const Duration(milliseconds: 650));
  late final _curve = CurvedAnimation(parent: _a, curve: Curves.easeOutCubic);
  int _from = 0;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_still(context)) {
      _a.value = 1;
    } else if (_a.value == 0 && !_a.isAnimating) {
      _a.forward();
    }
  }

  @override
  void didUpdateWidget(TkCountUp old) {
    super.didUpdateWidget(old);
    if (old.kobo == widget.kobo) return;
    _from = _at(old.kobo);
    if (_still(context)) {
      _a.value = 1;
    } else {
      _a.forward(from: 0);
    }
  }

  int _at(int to) => (_from + (to - _from) * _curve.value).round();

  @override
  void dispose() {
    _curve.dispose();
    _a.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Semantics(
    label: widget.format(widget.kobo),
    excludeSemantics: true,
    child: AnimatedBuilder(
      animation: _curve,
      builder: (context, _) {
        // Whole naira while counting; the amount itself at the end.
        final v = _a.isCompleted ? widget.kobo : (_at(widget.kobo) ~/ 100) * 100;
        return Text(widget.format(v), maxLines: 1, overflow: TextOverflow.ellipsis, textAlign: widget.textAlign, style: widget.style);
      },
    ),
  );
}

// --- the screen ---

/// A screen of its own: the head (Back or none, the title large on a tab,
/// its icon buttons), what stays under the head (chips), and its parts,
/// rising in one after another. Pulled down, read again.
class TkScreen extends StatelessWidget {
  const TkScreen({
    super.key,
    required this.title,
    required this.children,
    this.back = true,
    this.backLabel = 'Back',
    this.actions = const [],
    this.under,
    this.onRefresh,
    this.head,
    this.compact = false,
    this.hero,
  });

  /// The open look's green top (`kit/open.dart`): the head is on it, and it
  /// scrolls away under the head. Null, or in the calm look: none.
  final Widget? hero;
  final String title;
  final bool back;

  /// The head's own words in the title's place (Today's greeting); the
  /// title is still what a screen reader hears as the screen's name.
  final Widget? head;

  /// A tab whose first part is its figure (Money): the title small.
  final bool compact;
  final String backLabel;

  /// The head's icon buttons ([TkHeadButton]).
  final List<Widget> actions;

  /// Stays under the head as the page scrolls (the period's chips).
  final Widget? under;
  final List<Widget> children;
  final Future<void> Function()? onRefresh;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final pad = MediaQuery.paddingOf(context);
    final open = TkOpen.on(context);
    final green = open && hero != null;
    final parts = [
      for (var i = 0; i < children.length; i++) ...[if (i > 0) const SizedBox(height: 18), TkEnter(index: i, child: children[i])],
    ];
    Widget list = open
        ? tkOpenList(context, hero: hero, bottom: 28 + pad.bottom, pulls: onRefresh != null, children: parts)
        : SingleChildScrollView(
            physics: onRefresh == null ? const BouncingScrollPhysics() : const AlwaysScrollableScrollPhysics(),
            padding: EdgeInsets.fromLTRB(16, 8, 16, 28 + pad.bottom),
            child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: parts),
          );
    if (onRefresh != null) list = RefreshIndicator(onRefresh: onRefresh!, color: t.brand, child: list);
    Widget on(Widget head) => green ? TkPine(child: head) : head;
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: dark || green ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      child: TkAppLook(
        child: ColoredBox(
        color: TkLook.of(context).ground,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            on(Padding(
              padding: EdgeInsets.fromLTRB(back ? 6 : 20, (open ? 14 : 8) + pad.top, open ? 14 : 10, back ? 6 : 4),
              child: Builder(builder: (context) {
                final t = TkTheme.tokens(context);
                return Row(
                children: [
                  if (back) ...[
                    ChatHeadBar.iconButton(backLabel, TkIcon('back', size: 22, color: t.text), () => Navigator.of(context).maybePop()),
                    const SizedBox(width: 4),
                  ],
                  Expanded(
                    child: head != null
                        ? Semantics(header: true, label: title, child: head)
                        : Semantics(
                            header: true,
                            child: Text(
                              title,
                              // The open look: a page's title on two lines
                              // before it is cut ("Booking TK-A1B2C3", large).
                              maxLines: open && back ? 2 : 1,
                              overflow: TextOverflow.ellipsis,
                              // Calm (docs/spec/mobile-app-look.md, "Type"):
                              // a tab's title 22, a page's 20, as WhatsApp's.
                              style: open ? tkOpenType(title, size: back || compact ? 24 : 34, color: t.text) : tkDisplay(size: back || compact ? 20 : 22, color: t.text),
                            ),
                          ),
                  ),
                  ...actions,
                ],
              );
              }),
            )),
            if (under != null) on(under!),
            Expanded(child: list),
          ],
        ),
      ),
      )
    );
  }
}

/// An icon button in a screen's head.
class TkHeadButton extends StatelessWidget {
  const TkHeadButton({super.key, required this.icon, required this.label, required this.onTap, this.primary = false, this.onCard = false, this.color});

  /// The open look: in a colour (a row's own Share, in the accent).
  final Color? color;

  /// On a card rather than the page: the ground's colour, so it shows.
  final bool onCard;
  final String icon;
  final String label;
  final VoidCallback onTap;

  /// The page's main button (New): pine with a lime icon, lime with pine
  /// in the dark.
  final bool primary;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final look = TkLook.of(context);
    if (TkOpen.on(context)) {
      return ChatHeadBar.iconButton(
        label,
        primary
            ? Container(
                width: 38,
                height: 38,
                decoration: BoxDecoration(color: look.on, shape: BoxShape.circle),
                alignment: Alignment.center,
                child: TkIcon(icon, size: 21, stroke: 2, color: dark ? t.brandDarkText : TkPine.white),
              )
            : SizedBox(width: 38, height: 38, child: Center(child: TkIcon(icon, size: 25, stroke: 1.8, color: color ?? t.text))),
        onTap,
      );
    }
    // Calm: a plain grey icon, as WhatsApp's head; only the page's main
    // button (New) keeps its pine round.
    return ChatHeadBar.iconButton(
      label,
      primary
          ? Container(
              width: 38,
              height: 38,
              decoration: BoxDecoration(color: look.on, shape: BoxShape.circle),
              alignment: Alignment.center,
              child: TkIcon(icon, size: 19, stroke: 2.4, color: dark ? t.brandDarkText : t.brandDark),
            )
          : SizedBox(width: 38, height: 38, child: Center(child: TkIcon(icon, size: 22, stroke: 2, color: onCard ? _ink(context) : look.icon))),
      onTap,
    );
  }
}

/// Chips across, scrolling sideways: one on (a period, a filter).
class TkChips<T> extends StatelessWidget {
  const TkChips({super.key, required this.chips, required this.on, required this.onPick, this.label = 'Show', this.padding = const EdgeInsets.fromLTRB(16, 4, 16, 10), this.off = const {}, this.line = true, this.opens = const {}, this.subs = const {}, this.icons = const {}});

  /// The open look: an icon before a choice's words (They pick it up's bag,
  /// Delivery's bike).
  final Map<T, String> icons;

  /// The open look: a quiet line under a choice's words (what a class
  /// pays).
  final Map<T, String> subs;

  /// Those that open a choice of their own (Category): a small caret after
  /// their words in the open look.
  final Set<T> opens;

  /// The open look: false where the row it is in draws the line.
  final bool line;

  /// Choices that cannot be picked now, with why (a line a customer
  /// stopped): drawn quiet, said as not enabled with the reason as a hint.
  final Map<T, String> off;

  /// Round the switch: the page's edge; none inside a card.
  final EdgeInsets padding;
  final List<(T, String)> chips;
  final T on;
  final ValueChanged<T> onPick;
  final String label;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    if (TkOpen.on(context)) {
      // The open look: words over a hairline, a line under the chosen one.
      return TkTabRow(
        label: label,
        line: line,
        // Among a page's parts, not under its head: in line with the words.
        side: padding == EdgeInsets.zero ? 4 : 20,
        children: [
          for (final (v, words) in chips)
            TapArea(
              child: Semantics(
                button: true,
                selected: v == on,
                enabled: !off.containsKey(v),
                label: (subs[v] ?? '').isEmpty ? words : '$words, ${subs[v]}',
                hint: off[v],
                excludeSemantics: true,
                onTap: off.containsKey(v) ? null : () => onPick(v),
                child: TkPress(
                  onTap: off.containsKey(v) ? null : () => onPick(v),
                  scale: 0.96,
                  child: TkTabMark(
                    on: v == on,
                    child: () {
                      final ink = v == on ? t.text : (off.containsKey(v) ? t.muted.withValues(alpha: 0.6) : t.muted);
                      final said = Text(words, style: tkText(size: 15.5, weight: v == on ? 600 : 500, lineHeight: 1.35, color: ink));
                      if ((subs[v] ?? '').isNotEmpty) {
                        return Column(crossAxisAlignment: CrossAxisAlignment.start, mainAxisSize: MainAxisSize.min, children: [said, Text(subs[v]!, style: tkText(size: 13, lineHeight: 1.35, color: t.muted))]);
                      }
                      if (icons[v] != null) return Row(mainAxisSize: MainAxisSize.min, children: [TkIcon(icons[v]!, size: 21, stroke: 1.8, color: ink), const SizedBox(width: 9), said]);
                      return opens.contains(v) ? Row(mainAxisSize: MainAxisSize.min, children: [said, const SizedBox(width: 4), TkIcon('b-caret', size: 14, stroke: 2, color: ink)]) : said;
                    }(),
                  ),
                ),
              ),
            ),
        ],
      );
    }
    // Calm (docs/spec/mobile-app-look.md): pills apart, the chosen one
    // tinted green, as WhatsApp's filters; wider than the screen, they
    // scroll sideways.
    return Semantics(
      container: true,
      label: label,
      explicitChildNodes: true,
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        physics: const BouncingScrollPhysics(),
        padding: padding,
        child: Row(
          children: [
            for (final (i, (v, words)) in chips.indexed) ...[
              if (i > 0) const SizedBox(width: 8),
              TapArea(
                child: Semantics(
                  button: true,
                  selected: v == on,
                  enabled: !off.containsKey(v),
                  label: words,
                  hint: off[v],
                  excludeSemantics: true,
                  onTap: off.containsKey(v) ? null : () => onPick(v),
                  child: TkPress(
                    onTap: off.containsKey(v) ? null : () => onPick(v),
                    scale: 0.95,
                    child: AnimatedContainer(
                      duration: _still(context) ? Duration.zero : const Duration(milliseconds: 200),
                      curve: Curves.easeOut,
                      constraints: const BoxConstraints(minHeight: 34),
                      padding: const EdgeInsets.symmetric(horizontal: 14),
                      alignment: Alignment.center,
                      decoration: BoxDecoration(color: v == on ? look.chipOn : look.soft, borderRadius: BorderRadius.circular(999)),
                      child: Text(
                        words,
                        style: tkText(size: 14, weight: 500, color: off.containsKey(v) ? t.muted.withValues(alpha: 0.6) : (v == on ? look.chipOnInk : look.icon)),
                      ),
                    ),
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

// --- the parts ---

/// The pine summary: a label, the amount large and counting up, and the
/// figures beside it.
class TkSummary extends StatelessWidget {
  const TkSummary({super.key, required this.label, this.kobo, this.big, this.tag, this.figures = const [], this.foot, this.semanticsLabel});
  final String label;

  /// The amount, counting up; or [big], words as they are.
  final int? kobo;
  final String? big;
  final String? tag;

  /// Side by side under it: a word, an amount, its dot's colour.
  final List<({String label, String value, Color? dot})> figures;

  /// Under the figures (what is pending).
  final String? foot;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    const white = Color(0xFFFFFFFF);
    final soft = white.withValues(alpha: 0.78);
    final bigStyle = tkText(size: 30, weight: 700, lineHeight: 1.15, letterSpacing: -0.4, color: white);
    return Semantics(
      container: true,
      label: semanticsLabel,
      explicitChildNodes: true,
      child: Container(
        padding: const EdgeInsets.fromLTRB(20, 18, 20, 18),
        decoration: BoxDecoration(
          color: t.brand,
          borderRadius: BorderRadius.circular(20),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(label, style: tkText(size: 14, weight: 600, color: soft)),
                ),
                if (tag != null)
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 3),
                    decoration: BoxDecoration(color: t.brandDark, borderRadius: BorderRadius.circular(999)),
                    child: Text(tag!, style: tkText(size: 12, weight: 700, color: t.brandDarkText)),
                  ),
              ],
            ),
            const SizedBox(height: 4),
            FittedBox(
              fit: BoxFit.scaleDown,
              alignment: Alignment.centerLeft,
              child: kobo != null ? TkCountUp(kobo!, style: bigStyle) : Text(big ?? '', style: bigStyle),
            ),
            if (figures.isNotEmpty) ...[
              const SizedBox(height: 14),
              Wrap(
                spacing: 10,
                runSpacing: 10,
                children: [
                  for (final f in figures)
                    MergeSemantics(
                      child: Container(
                        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
                        decoration: BoxDecoration(color: white.withValues(alpha: 0.1), borderRadius: BorderRadius.circular(14)),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                if (f.dot != null) ...[
                                  Container(
                                    width: 8,
                                    height: 8,
                                    decoration: BoxDecoration(color: f.dot, shape: BoxShape.circle),
                                  ),
                                  const SizedBox(width: 6),
                                ],
                                Text(f.label, style: tkText(size: 12.5, weight: 600, color: soft)),
                              ],
                            ),
                            Text(f.value, style: tkText(size: 16, weight: 700, color: white)),
                          ],
                        ),
                      ),
                    ),
                ],
              ),
            ],
            if (foot != null) ...[const SizedBox(height: 10), Text(foot!, style: tkText(size: 13, color: soft))],
          ],
        ),
      ),
    );
  }
}

/// A section: its title (and a count), "See all ›" at its end, and its
/// rows on a rounded panel, a hairline between them.
class TkSection extends StatelessWidget {
  const TkSection({super.key, this.title, this.count, this.onSeeAll, this.seeAllLabel, this.children = const [], this.empty, this.trailing, this.inset = 66, this.lead, this.countWords});
  final String? title;

  /// In the count's place when it is more than a number ("2 of 4").
  final String? countWords;

  /// Between the title and the rows, no hairline under it: a bar the rows
  /// are the key of.
  final Widget? lead;

  /// Where the hairline between rows starts: after a 40 px face (66), or a
  /// 30 px square icon (56).
  final double inset;

  /// Beside the title, amber (how many wait).
  final int? count;
  final VoidCallback? onSeeAll;

  /// What a screen reader hears for "See all".
  final String? seeAllLabel;
  final List<Widget> children;

  /// Said on the panel when there are no rows.
  final String? empty;

  /// At the head's end, in "See all"'s place.
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    final open = TkOpen.on(context);
    final t = TkTheme.tokens(context);
    // Large text: what acts at the heading's end goes under it where it would
    // split a word of it, or squeeze it into more than three lines.
    final end = trailing;
    final under = open &&
        title != null &&
        end != null &&
        MediaQuery.textScalerOf(context).scale(10) > 12 &&
        _endWide(context, end) + math.max(tkWordsWide(context, title!, tkOpenType(title!, size: 22), word: true), tkWordsWide(context, title!, tkOpenType(title!, size: 22)) / 2.6) + (count == null && countWords == null ? 0 : tkWordsWide(context, ' ${countWords ?? count}', tkOpenType('$count', size: 22))) + 16 > MediaQuery.sizeOf(context).width - 44;
    final room = EdgeInsets.only(top: open ? 18 : 14, bottom: 4);
    final rows = children.isEmpty && empty != null
        ? [
            Padding(
              // Under the heading's own first letter in the open look.
              padding: EdgeInsets.symmetric(horizontal: open ? 4 : 16, vertical: open ? 10 : 16),
              child: Text(empty!, style: tkText(size: open ? 15 : 14, color: t.muted)),
            ),
          ]
        : children;
    return Semantics(
      container: true,
      explicitChildNodes: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (title != null)
            Padding(
              // Premium (docs/spec/mobile-app-look.md, "Premium"): a heading
              // that reads as one, with room above it, so a page is blocks.
              padding: const EdgeInsets.only(left: 4),
              child: Row(
                children: [
                  Expanded(
                    child: Padding(padding: room, child: Row(
                      children: [
                        Flexible(
                          child: Semantics(
                            header: true,
                            // Premium: the section's heading, 17 and dark (no
                            // longer a small grey label), sentence case.
                            child: Text(title!, style: open ? tkOpenType(title!, size: 22, lineHeight: 1.25, color: t.text) : tkText(size: 17, weight: 600, lineHeight: 1.3, color: t.text)),
                          ),
                        ),
                        if (countWords != null) ...[
                          const SizedBox(width: 8),
                          Text(countWords!, maxLines: 1, style: open ? tkOpenType(countWords!, size: 22, lineHeight: 1.25, color: t.muted) : tkText(size: 14, weight: 600, color: t.muted)),
                        ] else if (count != null && count! > 0) ...[
                          const SizedBox(width: 8),
                          // A quiet count beside the heading, as drawn; said as
                          // the number it is (the heading says of what).
                          Text('$count', style: open ? tkOpenType('$count', size: 22, lineHeight: 1.25, color: t.muted) : tkText(size: 14, weight: 600, color: t.muted)),
                        ],
                      ],
                    )),
                  ),
                  // The room over and under the heading is a finger's too.
                  if (!under && trailing != null) Padding(padding: room, child: trailing),
                  if (onSeeAll != null && trailing == null)
                    Padding(padding: room, child: TapArea(
                      child: Semantics(
                        button: true,
                        label: seeAllLabel ?? 'See all',
                        excludeSemantics: true,
                        onTap: onSeeAll,
                        child: TkPress(
                          onTap: onSeeAll,
                          child: Padding(
                            padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 8),
                            child: Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                Text('See all', style: tkText(size: 14.5, weight: 600, color: TkLook.of(context).limeInk)),
                              ],
                            ),
                          ),
                        ),
                      ),
                    )),
                ],
              ),
            ),
          if (under) Padding(padding: const EdgeInsets.fromLTRB(0, 2, 0, 8), child: Align(alignment: Alignment.centerLeft, child: end)),
          ?lead,
          if (rows.isNotEmpty)
            // One summary too long to fit whole: all of the section's short.
            TkShortFigures(
              short: children.whereType<TkListRow>().any(
                (r) => r.summary && r.amountKobo != null && !tkAmountFits(context, naira(r.amountKobo!), tkText(size: 16, weight: 600).copyWith(fontFeatures: tkTabular)),
              ),
              child: TkPanel(inset: inset, children: rows),
            ),
        ],
      ),
    );
  }
}

Color _ink(BuildContext context) {
  final t = TkTheme.tokens(context);
  return TkTheme.of(context).mode == TkMode.dark ? t.brandDark : t.brand;
}

/// A rounded panel, a hairline between what it holds.
class TkPanel extends StatelessWidget {
  const TkPanel({super.key, required this.children, this.padding = EdgeInsets.zero, this.inset = 66});
  final List<Widget> children;
  final EdgeInsets padding;

  /// Where the hairline between what it holds starts.
  final double inset;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return Container(
      padding: padding,
      clipBehavior: Clip.antiAlias,
      // Calm: flat on the page, as WhatsApp's lists; a hairline under the
      // words, not the icon, sets the rows apart.
      decoration: BoxDecoration(color: look.card, borderRadius: BorderRadius.circular(12)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (var i = 0; i < children.length; i++) ...[if (i > 0) Container(height: 1, margin: TkOpen.on(context) ? EdgeInsets.only(left: inset == 66 ? 66 : math.max(0, inset - 8), right: 4) : EdgeInsets.only(left: math.max(0, inset - 8)), color: look.line), children[i]],
        ],
      ),
    );
  }
}

/// What a [TkListRow] says in exactly two lines, the same on every row of a
/// list (docs/spec/mobile-app-look.md, "Two lines a row"): the title with
/// the amount at its end, then how it stands in coloured words, a few facts,
/// and when at the end. What is not said here is on what the row opens.
class TkTwoLines {
  const TkTwoLines({this.state = '', this.tone = CardTone.plain, this.line = '', this.end = '', this.rated = '', this.cut = false});

  /// How it stands, first and in [tone]'s colour (Waiting, Partly paid);
  /// lime is the accent, plain grey.
  final String state;
  final CardTone tone;

  /// The facts, joined by " · ", the most telling first: the last are left
  /// out whole where there is no room; with [cut] the line ends in "…"
  /// instead (a rider's areas).
  final String line;
  final bool cut;

  /// At the end of the second line: when, or what is left.
  final String end;

  /// Their rating, a star before it, right after the title.
  final String rated;
}

/// A compact row: its round tile (letters or an icon), the title and one
/// line under it, each on one line; the amount and the status at its end.
class TkListRow extends StatelessWidget {
  const TkListRow({
    super.key,
    required this.title,
    this.sub = '',
    this.letters,
    this.icon,
    this.tone,
    this.amount,
    this.status,
    this.statusTone = CardTone.plain,
    this.waiting = false,
    this.onTap,
    this.alsoTaps,
    this.semanticsLabel,
    this.square,
    this.statusAccent,
    this.level,
    this.levelColor,
    this.levelAfter,
    this.trailing,
    this.face,
    this.chevron = true,
    this.leading,
    this.subLines = 1,
    this.subFade = false,
    this.titleLines,
    this.amountSub,
    this.amountSubColor,
    this.amountColor,
    this.subColor,
    this.danger = false,
    this.amountKobo,
    this.summary = false,
    this.merge = true,
    this.subLead,
    this.subStart,
    this.under,
    this.underGap = 4,
    this.mark,
    this.foot,
    this.amountStruck = false,
    this.accent = false,
    this.strong = false,
    this.over = '',
    this.amountLead = '',
    this.after = '',
    this.afterInk,
    this.subEnd = '',
    this.subEndColor,
    this.subStartColor,
    this.quiet = false,
    this.iconColor,
    this.waits = false,
    this.stateUp = false,
    this.two,
  });

  /// Exactly two lines, in place of [sub], [status] and [amountSub]. Large
  /// text, or an amount that would take most of the row, runs onto more
  /// lines with nothing cut.
  final TkTwoLines? two;

  /// The open look: [status] on the title's own line, so the line under it
  /// has the row's whole width (Saved's Checked).
  final bool stateUp;

  /// The open look's line icon in amber: it waits for an answer.
  final bool waits;

  /// The open look's line icon in a colour of its own: amber for what waits
  /// for an answer, red for what was refused.
  final Color? iconColor;

  /// [subStart] in a colour (the time a late task was due by, in amber).
  final Color? subStartColor;

  /// The title grey: it is done, nothing more to do with it.
  final bool quiet;

  /// [subEnd] in a colour (how late: "41 days late", in red).
  final Color? subEndColor;

  /// Quiet, right after the title (what it is counted in: Rice, bag).
  final String after;

  /// [after] in a colour, as a tag (Main place).
  final Color? afterInk;

  /// Words that end [sub], dark and bold (a page's Off).
  final String subEnd;

  /// Quiet words before the amount ("from" ₦6,500).
  final String amountLead;

  /// What the title is, small and grey over it (How, over Transfer).
  final String over;

  /// The title bold: the choice made, over its tick.
  final bool strong;

  /// The title and icon in the accent: a row that adds what is missing
  /// (Add your delivery address), as drawn.
  final bool accent;

  /// The amount struck through and grey (a cancelled sale's): what it
  /// came to, no longer owed.
  final bool amountStruck;

  /// More under the line, whole (a rating's words and its items' stars),
  /// part of the row's one label.
  final Widget? under;

  /// A small icon right after the title, in the accent (a checked
  /// business's shield).
  final String? mark;

  /// The room over [under].
  final double underGap;

  /// An action of its own under the words (a rating's Report), heard and
  /// pressed on its own, outside the row's label.
  final Widget? foot;

  /// Whether the row is one thing to a screen reader (its words, and its
  /// trailing button as its own action): false for a row whose [trailing]
  /// holds controls of their own (a stepper's − and +), each then heard
  /// and pressed on its own.
  final bool merge;

  /// The amount in kobo, in [amount]'s place: drawn by the large-figure
  /// rules (docs/spec/mobile-app-look.md, "Large figures"). A record (a
  /// payment, an invoice) is always whole, under the title when it is too
  /// long to sit beside it; a [summary] (a period's total, a label's
  /// spend) is short ("₦2.48bn") when the whole does not fit, and so is
  /// every summary in its section ([TkSection]).
  final int? amountKobo;
  final bool summary;

  /// Red words and icon (Sign out, Delete your account), as WhatsApp's.
  final bool danger;

  /// The amount's own colour (money in, in the lime's ink, as a bank's
  /// list draws it); the text's colour unless given.
  final Color? amountColor;

  /// The line under the title in a colour of its own (the bank's name for
  /// an account, in the accent once checked); grey when null.
  final Color? subColor;

  /// A tile of its own, 40 px round (a business's photo), in place of the
  /// letters or the icon.
  final Widget? face;

  /// How many lines the title may take (one; two beside a switch).
  final int? titleLines;

  /// Whether a row that opens has its chevron: not a choice, which is
  /// ticked instead.
  final bool chevron;

  /// In place of the tile: a tick box when rows are chosen (as drawn), no
  /// chevron after.
  final Widget? leading;

  /// How many lines the sub may take: one (premium: a row says one
  /// short thing under its title; docs/spec/mobile-app-look.md, "Premium").
  /// A small mark before the line under the title (a business's star
  /// before its rating, "★ 4.6 · Open now").
  final Widget? subLead;

  /// Words that lead [sub], dark and bold (an amount): words, not a
  /// [subLead], so they wrap with the line and are never dropped whole.
  final String? subStart;
  final int subLines;

  /// The sub on one line that fades at its end, never "…": words heard
  /// (a voice note's), whole on the row's own page.
  final bool subFade;

  /// A short line under the amount at the row's end (a rank under a
  /// score, an action word under a count), as drawn.
  final String? amountSub;

  /// The line under the amount in the accent when it is the row's action
  /// (Fill in, Write, Upload): the row's tap does it.
  final Color? amountSubColor;

  /// At the row's end in place of an amount: a switch, or quiet words
  /// ("Linked") before the chevron.
  final Widget? trailing;

  /// How full it is (an item's stock against its level), as a thin bar
  /// under the line; null for none.
  final double? level;
  final Color? levelColor;

  /// A faint second part after [level] (sold, not made yet), in its
  /// colour; none when null. Alone (no [level]), the bar is drawn from
  /// nought.
  final double? levelAfter;
  final String title;
  final String sub;
  final String? letters;
  final String? icon;

  /// The icon white on a rounded square of this colour (a list of places
  /// to go, as a phone's settings), in place of the round tile.
  final Color? square;

  /// The status in an accent of its own (an order's stage), in place of
  /// [statusTone]'s.
  final ({Color fill, Color ink})? statusAccent;

  /// The tile's tone; else the letters' own, or lime for an icon.
  final CardTone? tone;
  final String? amount;
  final String? status;
  final CardTone statusTone;

  /// Waits for the business: an amber dot on the tile.
  final bool waiting;
  final VoidCallback? onTap;

  /// What its one worded action does, for a finger anywhere on the row: the
  /// words are smaller than a finger. Not said again to a screen reader.
  final VoidCallback? alsoTaps;
  final String? semanticsLabel;

  /// The same row with [two]'s words wrapped, for large text.
  TkListRow _wrapped(TkTwoLines w, TkLook look) => TkListRow(
    title: title,
    titleLines: titleLines ?? 3,
    sub: [if (w.rated.isNotEmpty) 'Rated ${w.rated}', if (w.line.isNotEmpty) w.line].join(' · '),
    subLines: 12,
    letters: letters,
    icon: icon,
    tone: tone,
    face: face,
    leading: leading,
    amount: amount,
    amountKobo: amountKobo,
    amountStruck: amountStruck,
    amountSub: w.end.isEmpty ? null : w.end,
    status: w.state.isEmpty ? null : w.state,
    statusAccent: w.tone == CardTone.lime ? (fill: look.lime, ink: look.accent) : null,
    statusTone: w.tone,
    waiting: waiting,
    trailing: trailing,
    chevron: chevron,
    merge: merge,
    under: under,
    underGap: underGap,
    foot: foot,
    semanticsLabel: semanticsLabel,
    onTap: onTap,
    alsoTaps: alsoTaps,
  );

  /// [two]'s lines at the usual text size: a title or a line too long gives
  /// way to what is at its end.
  Widget _lines(BuildContext context, TkTwoLines w, String? figure, TextStyle figureStyle) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final small = tkText(size: 14, lineHeight: 1.35, color: t.muted);
    final ink = switch (w.tone) {
      CardTone.danger => look.redInk,
      CardTone.warn => look.orangeInk,
      CardTone.lime => look.accent,
      CardTone.blue => look.blueInk,
      CardTone.plain => t.muted,
    };
    Widget pair(Widget words, String? end, TextStyle style) => Row(
      crossAxisAlignment: CrossAxisAlignment.baseline,
      textBaseline: TextBaseline.alphabetic,
      children: [
        Expanded(child: words),
        if ((end ?? '').isNotEmpty) ...[const SizedBox(width: 12), Text(end!, maxLines: 1, softWrap: false, style: style)],
      ],
    );
    final name = Text(title, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        pair(
          w.rated.isEmpty
              ? name
              : Row(
                  crossAxisAlignment: CrossAxisAlignment.baseline,
                  textBaseline: TextBaseline.alphabetic,
                  children: [
                    Flexible(child: name),
                    const SizedBox(width: 8),
                    ExcludeSemantics(
                      // It has no baseline, so it is set from the line's top.
                      child: Padding(padding: const EdgeInsets.only(top: 4), child: TkIcon('b-star', size: 13, fill: true, color: t.star)),
                    ),
                    const SizedBox(width: 3),
                    Text(w.rated, semanticsLabel: 'Rated ${w.rated} of 5', style: small),
                  ],
                ),
          figure,
          figureStyle,
        ),
        const SizedBox(height: 2),
        pair(_MoneyLine(state: w.state.isEmpty ? null : w.state, stateStyle: tkText(size: 14, weight: 500, lineHeight: 1.35, color: ink), line: w.line, cut: w.cut, style: small), w.end, small),
        if (under != null) Padding(padding: EdgeInsets.only(top: underGap), child: under!),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    // Calm (docs/spec/mobile-app-look.md, "Rows"): a place to go has its
    // grey line icon, no coloured square ([square] says only that it is
    // one); a thing with an icon has it on a grey round; a person or a
    // business their letters on their own colour, as WhatsApp's. Only
    // a row that warns keeps a colour.
    // Premium: a place to go has its icon on a grey round too, as every
    // other row's ([square] says only that it is one).
    // The open look: the line icon on the page itself, no round behind it;
    // a face a little larger.
    final open = TkOpen.on(context);
    final bare = open && this.face == null && icon != null && tone == null;
    final size = bare ? 28.0 : (open ? 46.0 : 40.0);
    // No picture at all (a list to choose from): the words start the row.
    // Larger text in the open look: a row grows, its words never cut.
    // So does one whose end is words too long to stand beside its name.
    final wraps = open && (MediaQuery.textScalerOf(context).scale(10) > 12 || (trailing is TkEndWords && _endWide(context, trailing!) + tkWordsWide(context, title, tkText(size: 16.5, weight: 500)) + size + 74 > MediaQuery.sizeOf(context).width));
    final gap = open ? (leading is SizedBox && (leading! as SizedBox).width == 0 ? 0.0 : 16.0) : 14.0;
    final Widget face;
    if (this.face != null) {
      face = SizedBox(width: size, height: size, child: this.face);
    } else if (bare) {
      face = Center(child: TkIcon(icon!, size: 26, stroke: 1.7, duo: true, color: iconColor ?? (waits ? look.orangeInk : null) ?? (danger ? t.danger : (accent ? look.accent : look.icon))));
    } else {
      final (bg, ink) = switch (tone) {
        CardTone.warn => (look.orange.withValues(alpha: 0.16), look.orangeInk),
        CardTone.danger => (look.red.withValues(alpha: 0.16), look.redInk),
        // A thing's icon on a grey round; a person's or business's letters
        // on their own colour, as WhatsApp's.
        _ when icon != null => (tkFaceGrey(context), danger ? t.danger : (accent ? look.accent : look.icon)),
        _ => tkFaceTint(context, letters ?? title),
      };
      face = Container(
        width: size,
        height: size,
        decoration: BoxDecoration(color: bg, shape: BoxShape.circle),
        alignment: Alignment.center,
        child: icon != null
            ? TkIcon(icon!, size: 20, stroke: 1.9, color: ink)
            : Text(tkInitials(letters ?? title), maxLines: 1, textScaler: TextScaler.noScaling, style: tkText(size: open ? 15.5 : 14, weight: 600, color: ink)),
      );
    }
    final amountInk = amountStruck ? t.muted : (amountColor ?? t.text);
    final amountStyle = tkText(size: 16, weight: 600, color: amountInk).copyWith(
      fontFeatures: tkTabular,
      decoration: amountStruck ? TextDecoration.lineThrough : null,
      decorationColor: t.muted,
    );
    final whole = amountKobo == null ? amount : naira(amountKobo!);
    final asTwo = two != null && MediaQuery.textScalerOf(context).scale(10) <= 12 && (whole == null || tkAmountFits(context, whole, amountStyle, share: 0.55));
    if (two != null && !asTwo) return _wrapped(two!, look);
    final shown = amountKobo != null && summary && (TkShortFigures.of(context) || !tkAmountFits(context, whole!, amountStyle))
        ? nairaShort(amountKobo!)
        : whole;
    // A record's amount too long to sit beside the words goes under them,
    // whole: never cut, never short.
    // Large text in the open look: nothing at the row's end may split a word
    // of its name or line; what would goes under them, the figure first, then
    // the state, then what is pressed.
    var room = double.infinity;
    final asWide = leading is SizedBox ? ((leading! as SizedBox).width ?? size) : (leading != null ? 54.0 : size);
    if (wraps) {
      final words = math.max(
        math.max(
          tkWordsWide(context, title, tkText(size: 16.5, weight: 500), word: true),
          // A count's words change as it is typed: its box keeps its place
          // (and so its keyboard) by a word that does not.
          sub.isEmpty ? 0.0 : tkWordsWide(context, trailing is TkCountBox ? 'containers' : sub, tkText(size: 14), word: true),
        ),
        84.0,
      );
      room = MediaQuery.sizeOf(context).width - 48 - asWide - gap - words;
    }
    final figureWide = shown == null || !wraps ? 0.0 : tkWordsWide(context, shown, amountStyle) + (amountLead.isEmpty ? 0 : tkWordsWide(context, amountLead, tkText(size: 14)));
    final stateWide = status == null || !wraps ? 0.0 : math.min(tkWordsWide(context, status!, tkText(size: 14, weight: stateUp ? 600 : 500)), stateUp ? double.infinity : MediaQuery.sizeOf(context).width * 0.38);
    final pressWide = wraps && trailing != null ? _endWide(context, trailing!) : 0.0;
    final below = (shown != null && !summary && !tkAmountFits(context, shown, amountStyle, share: 0.45)) || (figureWide > 0 && figureWide + 10 + (trailing is TkGoes ? 28 : pressWide) > room);
    final stateBelow = stateWide > 0 && stateWide + 10 + pressWide > room;
    final up = open && stateUp && status != null && !stateBelow;
    final subWide = amountSub == null || !wraps ? 0.0 : tkWordsWide(context, amountSub!, tkText(size: 14));
    final subBelow = subWide > 0 && subWide + 10 + (trailing is TkGoes ? 28 : pressWide) > room;
    final pressBelow = pressWide > 0 && pressWide + 10 + (below ? 0 : figureWide) > room;
    final (pillBg, pillInk) = statusAccent != null ? (statusAccent!.fill.withValues(alpha: 0.16), statusAccent!.ink) : switch (statusTone) {
      CardTone.lime => (look.lime.withValues(alpha: 0.18), t.muted),
      CardTone.warn => (look.orange.withValues(alpha: 0.16), look.orangeInk),
      CardTone.danger => (look.red.withValues(alpha: 0.16), look.redInk),
      CardTone.plain => (t.tkSoft, t.muted),
      CardTone.blue => (look.blue.withValues(alpha: 0.16), look.blueInk),
    };
    final name = Text.rich(
      TextSpan(text: title, children: [if (after.isNotEmpty) TextSpan(text: afterInk == null ? ' $after' : '  $after', style: afterInk == null ? TextStyle(fontWeight: FontWeight.w400, color: t.muted) : tkStandOut(afterInk!).copyWith(fontSize: 14))]),
      // A setting's words wrap beside its switch, as drawn.
      maxLines: wraps ? math.max(12, titleLines ?? 0) : titleLines ?? (trailing is TkSwitch ? 2 : 1),
      overflow: TextOverflow.ellipsis,
      style: tkText(size: open ? 16.5 : 16, weight: strong ? 650 : (accent ? 600 : 500), lineHeight: 1.3, color: danger ? t.danger : (accent ? look.accent : (quiet ? t.muted : t.text))),
    );
    // The open look: the bar as wide as the row, under its words and
    // what stands at its end both.
    final broad = open;
    final bar = level == null && levelAfter == null
        ? null
        : Padding(
          padding: EdgeInsets.only(top: open ? 9 : 6, right: broad ? 0 : 12),
          child: ExcludeSemantics(
            child: ClipRRect(
              borderRadius: BorderRadius.circular(open ? 9 : 2),
              child: SizedBox(
                height: open ? 5 : 4,
                child: Stack(
                  fit: StackFit.expand,
                  children: [
                    ColoredBox(color: t.tkSoft),
                    if (levelAfter != null && levelAfter! > 0)
                      FractionallySizedBox(
                        alignment: Alignment.centerLeft,
                        widthFactor: ((level ?? 0) + levelAfter!).clamp(0.02, 1.0),
                        child: ColoredBox(color: (levelColor ?? look.lime).withValues(alpha: 0.3)),
                      ),
                    FractionallySizedBox(
                      alignment: Alignment.centerLeft,
                      widthFactor: (level ?? 0).clamp(levelAfter == null ? 0.02 : 0.0, 1.0),
                      child: ColoredBox(color: levelColor ?? look.lime),
                    ),
                  ],
                ),
              ),
            ),
          ),
        );
    final Widget Function(Widget) wrap = merge ? (c) => MergeSemantics(child: c) : (c) => Semantics(container: true, explicitChildNodes: true, child: c);
    final said = asTwo ? [Expanded(child: _lines(context, two!, whole, amountStyle))] : [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (over.isNotEmpty) Text(over, style: tkText(size: open ? 14 : 13.5, lineHeight: 1.35, color: t.muted)),
              if (up)
                Row(
                  crossAxisAlignment: CrossAxisAlignment.baseline,
                  textBaseline: TextBaseline.alphabetic,
                  children: [
                    Expanded(child: name),
                    const SizedBox(width: 10),
                    Text(status!, maxLines: 1, style: statusTone == CardTone.plain ? tkText(size: 14, color: t.muted) : tkText(size: 14, weight: 600, color: statusTone == CardTone.lime ? look.accent : pillInk)),
                  ],
                )
              else if (mark == null) name else Row(
                children: [
                  Flexible(child: name),
                  const SizedBox(width: 5),
                  ExcludeSemantics(child: TkIcon(mark!, size: 15, stroke: 2, color: look.accent)),
                ],
              ),
              if (sub.isNotEmpty || (open && (subStart ?? '').isNotEmpty))
                // Up to two lines, as drawn.
                Text.rich(
                  subLead == null
                      ? TextSpan(
                          children: [
                            if (subStart != null) TextSpan(text: sub.isEmpty ? subStart : '$subStart ', style: subStartColor == null ? TextStyle(fontWeight: FontWeight.w600, color: t.text) : tkStandOut(subStartColor!)),
                            TextSpan(text: sub),
                            if (subEnd.isNotEmpty) TextSpan(text: ' · $subEnd', style: subEndColor == null ? TextStyle(fontWeight: FontWeight.w600, color: t.text) : tkStandOut(subEndColor)),
                          ],
                        )
                      : TextSpan(children: [WidgetSpan(alignment: PlaceholderAlignment.middle, child: subLead!), TextSpan(text: ' $sub')]),
                  maxLines: wraps ? math.max(24, subLines) : (subFade ? (open ? subLines : 1) : (open ? math.max(2, subLines) : subLines)),
                  softWrap: wraps || !subFade || (open && subLines > 1),
                  overflow: subFade ? TextOverflow.fade : TextOverflow.ellipsis,
                  style: tkText(size: open ? 14 : 13.5, weight: subColor == null ? 400 : 600, lineHeight: 1.35, color: subColor ?? t.muted),
                ),
              if (under != null) Padding(padding: EdgeInsets.only(top: underGap), child: under!),
              // Under the words, whole on one line: wider than the row
              // (billions at the largest text), it shrinks, never cut.
              if (below)
                Padding(
                  padding: const EdgeInsets.only(top: 3),
                  child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text.rich(TextSpan(text: amountLead, style: tkText(size: 14, color: t.muted), children: [TextSpan(text: shown, style: amountStyle)]), maxLines: 1, softWrap: false)),
                ),
              if (subBelow) Padding(padding: const EdgeInsets.only(top: 3), child: Text(amountSub!, style: tkText(size: 14, weight: amountSubColor == null ? 400 : 600, color: amountSubColor ?? t.muted))),
              if (stateBelow)
                Padding(
                  padding: const EdgeInsets.only(top: 3),
                  child: Text(status!, style: stateUp && statusTone == CardTone.lime ? tkText(size: 14, weight: 600, color: look.accent) : tkText(size: 13.5, weight: statusTone == CardTone.plain && statusAccent == null ? 400 : 500, color: pillInk)),
                ),
              // Words that act start in line with the words over them.
              if (pressBelow)
                Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: trailing is TkInWords ? Transform.translate(offset: const Offset(-4, 0), child: trailing) : trailing!,
                ),
              if (bar != null && !broad) bar,
            ],
          ),
        ),
        if ((shown != null && !below) || (status != null && !stateBelow && !up) || (amountSub != null && !subBelow)) ...[
          const SizedBox(width: 10),
          Column(
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              // Never cut: the words beside it give way.
              if (shown != null && !below) amountLead.isEmpty ? Text(shown, maxLines: 1, softWrap: false, style: amountStyle) : Text.rich(TextSpan(text: amountLead, style: tkText(size: 14, color: t.muted), children: [TextSpan(text: shown, style: amountStyle)]), maxLines: 1, softWrap: false),
              if (amountSub != null && !subBelow) ...[
                if (shown != null && !below) const SizedBox(height: 2),
                Text(amountSub!, maxLines: 1, softWrap: false, style: tkText(size: open ? 14 : 13, weight: amountSubColor == null ? 400 : 600, color: amountSubColor ?? t.muted)),
              ],
              // Calm: a state in words, no pill; coloured only when
              // it is something to act on.
              if (status != null && !stateBelow && !up) ...[
                if (shown != null && !below) const SizedBox(height: 3),
                ConstrainedBox(
                  constraints: BoxConstraints(maxWidth: MediaQuery.sizeOf(context).width * 0.38),
                  child: Text(
                    status!,
                    // The open look: whole, on a second line when it
                    // is long ("Waiting for them to accept").
                    maxLines: open ? 3 : 1,
                    textAlign: TextAlign.end,
                    overflow: TextOverflow.ellipsis,
                    style: tkText(size: 13.5, weight: statusTone == CardTone.plain && statusAccent == null ? 400 : 500, color: pillInk),
                  ),
                ),
              ],
            ],
          ),
        ],
    ];
    final row = wrap(
      Semantics(
        button: onTap != null,
        label: semanticsLabel,
        child: TkPress(
          onTap: onTap ?? alsoTaps,
          // Its worded action is the one said.
          said: onTap != null || alsoTaps == null,
          scale: 0.985,
          child: Padding(
            // Times at its end are finger-high themselves: the room is theirs.
            padding: trailing is TkTimes ? const EdgeInsets.symmetric(horizontal: 4, vertical: 4) : EdgeInsets.fromLTRB(4, open ? 15 : 11, 4, foot == null ? (open ? 15 : 11) : 0),
            child: Row(
              crossAxisAlignment: under == null ? CrossAxisAlignment.center : CrossAxisAlignment.start,
              children: [
                if (leading != null)
                  leading!
                else
                ExcludeSemantics(
                  child: SizedBox(
                    width: size,
                    height: size,
                    child: Stack(
                      clipBehavior: Clip.none,
                      children: [
                        face,
                        if (waiting)
                          Positioned(
                            right: -2,
                            top: -2,
                            child: Container(
                              width: 12,
                              height: 12,
                              decoration: BoxDecoration(
                                color: look.orange,
                                shape: BoxShape.circle,
                                border: Border.all(color: look.card, width: 2),
                              ),
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
                SizedBox(width: gap),
                if (bar != null && broad)
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [Row(crossAxisAlignment: trailing == null ? CrossAxisAlignment.start : CrossAxisAlignment.center, children: [...said, if (trailing != null && !pressBelow) ...[const SizedBox(width: 10), trailing!]]), bar],
                    ),
                  )
                else
                  ...said,
                if (trailing != null && !pressBelow && !(bar != null && broad)) ...[const SizedBox(width: 10), trailing!],
                // Calm, as WhatsApp's: no chevron; the row's look says it opens.
              ],
            ),
          ),
        ),
      ),
    );
    if (foot == null) return row;
    // Under the words (past the 40 px tile and its gap), as drawn.
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        row,
        Padding(padding: EdgeInsets.fromLTRB(open && gap == 0 ? 4 : 4 + size + gap - 6, 0, 4, 4), child: Align(alignment: Alignment.centerLeft, child: foot!)),
      ],
    );
  }
}

/// One movement of money, as a bank app's list draws it (docs/spec/
/// mobile-app-look.md, "Money pages"): which way it went as an icon (green
/// in, grey out), and two lines, the same on every row (the founder, 27
/// December 2026): who or what with the signed amount at its end, then what
/// it was for with the time at its end. Long words end in "…": the
/// movement's own page has them whole. The amount is always whole, money in
/// green, one that failed grey; its state only when it is not plain success
/// (Pending, Failed, To match), amber or red, before what it was for. Large
/// text runs onto more lines, nothing cut.
class TkMoneyRow extends StatelessWidget {
  const TkMoneyRow({
    super.key,
    required this.title,
    required this.sub,
    required this.amount,
    required this.into,
    this.green = true,
    this.icon,
    this.status,
    this.statusTone = CardTone.warn,
    this.onTap,
    this.semanticsLabel,
    this.when,
  });

  /// When it moved, where [sub] starts with it: at the end of the second
  /// line, so the line says only what it was.
  final String? when;
  final String title;

  /// Its line, the parts joined by " · ", the most telling first: the last
  /// are left out whole where there is no room, none cut short.
  final String sub;

  /// Signed, whole ("+₦25,000", "−₦3,456").
  final String amount;

  /// Money in: the green round and, when [green], the green amount.
  final bool into;
  final bool green;

  /// The icon in the round; else which way it went.
  final String? icon;

  /// Only when it is not plain success.
  final String? status;
  final CardTone statusTone;
  final VoidCallback? onTap;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final open = TkOpen.on(context);
    final ink = into && green ? look.accent : t.text;
    final failed = statusTone == CardTone.danger && status != null;
    final amountStyle = tkText(size: 16, weight: 600, color: failed ? t.muted : ink).copyWith(fontFeatures: tkTabular);
    final small = tkText(size: 14, lineHeight: 1.35, color: t.muted);
    final titleStyle = tkText(size: open ? 16.5 : 16, weight: 500, lineHeight: 1.3, color: t.text);
    // In the open look, what is at the end leaves the name's longest word
    // whole: the page's sides (40), the icon (44) and the gap (10) taken off.
    final word = open ? tkWordsWide(context, title, titleStyle, word: true) : 0.0;
    bool besides(double end) => !open || word <= MediaQuery.sizeOf(context).width - 94 - end;
    final amountWide = tkWordsWide(context, amount, amountStyle);
    final below = !tkAmountFits(context, amount, amountStyle, share: 0.45) || !besides(amountWide);
    // Beside a long amount there is no room under it, and a long when would
    // take the name's: the line keeps it.
    final at = open && !below && when != null && tkAmountFits(context, when!, small) && besides(math.max(amountWide, tkWordsWide(context, when!, small))) ? when : null;
    String without(String? w) => w != null && sub.startsWith('$w · ') ? sub.substring(w.length + 3) : (w == sub ? '' : sub);
    final line = without(at);
    final stateInk = statusTone == CardTone.danger ? look.redInk : (statusTone == CardTone.plain ? t.muted : look.orangeInk);
    final state = status == null ? null : Text(status!, maxLines: 1, style: tkText(size: 13, weight: 500, color: stateInk));
    final mark = ExcludeSemantics(
      child: open
          ? SizedBox(width: 28, height: 28, child: Center(child: TkIcon(icon ?? (into ? 'b-money-in' : 'b-money-out'), size: 26, stroke: 1.7, duo: true, color: into ? look.accent : t.muted)))
          : Container(
              width: 42,
              height: 42,
              decoration: BoxDecoration(color: into ? look.chipOn : look.soft, shape: BoxShape.circle),
              alignment: Alignment.center,
              child: TkIcon(icon ?? (into ? 'b-money-in' : 'b-money-out'), size: 20, stroke: 2, color: into ? look.accent : look.icon),
            ),
    );
    // Two lines at the usual text size, unless the amount alone would take
    // most of the row (billions, with kobo).
    final two = MediaQuery.textScalerOf(context).scale(10) <= 12 && tkAmountFits(context, amount, amountStyle, share: 0.55);
    Widget pair(Widget words, String end, TextStyle style) => Row(
      crossAxisAlignment: CrossAxisAlignment.baseline,
      textBaseline: TextBaseline.alphabetic,
      children: [
        Expanded(child: words),
        const SizedBox(width: 12),
        Text(end, maxLines: 1, softWrap: false, style: style),
      ],
    );
    final figure = FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(amount, maxLines: 1, softWrap: false, style: amountStyle));
    return MergeSemantics(
      child: Semantics(
        button: onTap != null,
        label: semanticsLabel,
        child: TkPress(
          onTap: onTap,
          scale: 0.985,
          child: Padding(
            padding: EdgeInsets.symmetric(horizontal: 4, vertical: two ? (open ? 14 : 11) : (open ? 15 : 12)),
            child: Row(
              children: [
                mark,
                SizedBox(width: open ? 16 : 14),
                if (two)
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        pair(Text(title, maxLines: 1, overflow: TextOverflow.ellipsis, style: titleStyle), amount, amountStyle),
                        const SizedBox(height: 2),
                        pair(_MoneyLine(state: status, stateStyle: tkText(size: 14, weight: 500, lineHeight: 1.35, color: stateInk), line: without(when), style: small), when ?? '', small),
                      ],
                    ),
                  )
                else
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      // Large text: whole, in as many lines as it needs.
                      Text(title, maxLines: 4, style: titleStyle),
                      Text(line, maxLines: 4, style: tkText(size: open ? 14 : 13.5, lineHeight: 1.35, color: t.muted)),
                      if (below) ...[
                        const SizedBox(height: 3),
                        Row(children: [Flexible(child: figure), if (state != null) ...[const SizedBox(width: 10), state]]),
                      ],
                    ],
                  ),
                ),
                if (!two && !below) ...[
                  const SizedBox(width: 10),
                  Column(
                    crossAxisAlignment: CrossAxisAlignment.end,
                    children: [Text(amount, maxLines: 1, softWrap: false, style: amountStyle), if (at != null) Text(at, maxLines: 1, softWrap: false, style: small), if (state != null) ...[const SizedBox(height: 3), state]],
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// A row's second line ([TkMoneyRow], [TkTwoLines]): its [state], then as
/// many of the parts of [line] (joined by " · ") as there is room for,
/// whole; the first, alone too long, ends in "…".
class _MoneyLine extends StatelessWidget {
  const _MoneyLine({required this.state, required this.stateStyle, required this.line, required this.style, this.cut = false});

  /// Every part kept, the line's end giving way with "…".
  final bool cut;
  final String? state;
  final TextStyle stateStyle;
  final String line;
  final TextStyle style;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, box) {
      final first = state == null ? 0.0 : tkWordsWide(context, '$state · ', stateStyle);
      var parts = line.isEmpty ? <String>[] : line.split(' · ');
      while (!cut && parts.length > 1 && first + tkWordsWide(context, parts.join(' · '), style) > box.maxWidth) {
        parts = parts.sublist(0, parts.length - 1);
      }
      return Text.rich(
        TextSpan(
          children: [
            if (state != null) TextSpan(text: parts.isEmpty ? state : '$state · ', style: stateStyle),
            TextSpan(text: parts.join(' · ')),
          ],
        ),
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: style,
      );
    },
  );
}

/// About how wide what stands at a row's end is ([TkListRow.trailing]), at
/// the text size in force; nought for what is small or not known.
double _endWide(BuildContext context, Widget end) => switch (end) {
  TkInWords(icon: final i, worded: final w) when i != null && !w => 0,
  TkInWords(label: final l, size: final s, icon: final i, caret: final c) => tkWordsWide(context, l, tkText(size: s, weight: 600)) + 4 + (i == null ? 0 : 27) + (c ? 18 : 0),
  TkSmallButton(label: final l, roomy: final r) => tkWordsWide(context, l, tkText(size: r ? 15 : 14, weight: 600)) + (r ? 42 : 30),
  // The same whatever number it holds: one typed in must not move away.
  TkStepper(big: false) => 104 + tkWordsWide(context, '000', tkText(size: 18, weight: 700)),
  final TkEndActs e => e.wide(context),
  final TkTimes e => e.wide(context),
  final TkEndWords e => e.wide(context),
  TkEndGoes(words: final w) => tkWordsWide(context, w, tkOpenAmount(color: const Color(0xFF000000))) + 30,
  TkRowEnd(top: final a, under: final b) => math.max(tkWordsWide(context, a, tkText(size: 14)), b == null ? 0.0 : tkWordsWide(context, b, tkText(size: 14))),
  TkCountBox() => math.max(82, tkWordsWide(context, '0000', tkText(size: 23, weight: 700))),
  // Two of them together (Add, and Chat beside it), each with its own room.
  Row(children: final both) => both.fold(0.0, (a, w) => a + _endWide(context, w) + (w is TkInWords ? w.room.horizontal : 0)),
  _ => 0,
};

/// How wide [words] are on one line, at the text size in force; with
/// [word], their longest word.
double tkWordsWide(BuildContext context, String words, TextStyle style, {bool word = false}) {
  final tp = TextPainter(text: TextSpan(text: words, style: style), textDirection: TextDirection.ltr, textScaler: MediaQuery.textScalerOf(context))..layout();
  final w = word ? tp.minIntrinsicWidth : tp.width;
  tp.dispose();
  return w;
}

/// Whether a figure fits beside a row's words: at most [share] of the row
/// (the phone's width less the page's sides), at the text size in force.
bool tkAmountFits(BuildContext context, String words, TextStyle style, {double share = 0.4}) {
  final tp = TextPainter(text: TextSpan(text: words, style: style), textDirection: TextDirection.ltr, textScaler: MediaQuery.textScalerOf(context), maxLines: 1)..layout();
  final fits = tp.width <= (MediaQuery.sizeOf(context).width - 40) * share;
  tp.dispose();
  return fits;
}

/// A section whose summaries are all short, because one of them would not
/// fit whole: figures side by side read alike ([TkSection]).
class TkShortFigures extends InheritedWidget {
  const TkShortFigures({super.key, required this.short, required super.child});
  final bool short;
  static bool of(BuildContext context) => context.dependOnInheritedWidgetOfExactType<TkShortFigures>()?.short ?? false;
  @override
  bool updateShouldNotify(TkShortFigures old) => old.short != short;
}

/// A choice's tick, at the end of a [TkListRow] (`chevron: false`) chosen
/// from a few: the tick when [on], else the same room left blank so the
/// words do not move.
class TkTick extends StatelessWidget {
  const TkTick(this.on, {super.key});
  final bool on;

  @override
  Widget build(BuildContext context) =>
      ExcludeSemantics(child: on ? TkIcon('b-check', size: 20, stroke: 2.4, color: TkLook.of(context).limeInk) : const SizedBox(width: 20, height: 20));
}

/// A choice of several, as WhatsApp's forward list: a grey ring at the
/// row's end, filled in the accent with a tick once chosen.
class TkRoundTick extends StatelessWidget {
  const TkRoundTick(this.on, {super.key});
  final bool on;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final t = TkTheme.tokens(context);
    return ExcludeSemantics(
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 150),
        width: 24,
        height: 24,
        decoration: BoxDecoration(
          shape: BoxShape.circle,
          color: on ? look.accent : null,
          border: on ? null : Border.all(color: t.muted.withValues(alpha: 0.55), width: 2),
        ),
        child: on ? Center(child: TkIcon('b-check', size: 16, stroke: 3, color: look.ground)) : null,
      ),
    );
  }
}

String tkInitials(String name) {
  final words = name.split(RegExp(r'[\s·]+')).where((w) => w.isNotEmpty && RegExp(r'[A-Za-z0-9]').hasMatch(w[0])).toList();
  if (words.isEmpty) return '?';
  if (words.length == 1) return words.first.substring(0, math.min(2, words.first.length)).toUpperCase();
  return (words[0][0] + words[1][0]).toUpperCase();
}

/// A tile in a [TkTiles] grid: an icon, its word, a count when something
/// waits there.
typedef TkTile = ({String icon, String label, int badge, VoidCallback onTap, String? semantics});

/// Tiles, three across, for the pages behind a screen.
class TkTiles extends StatelessWidget {
  const TkTiles({super.key, required this.tiles, this.across = 3});
  final List<TkTile> tiles;
  final int across;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final open = TkOpen.on(context);
    Widget tile(TkTile x) => TapArea(
      child: Semantics(
        button: true,
        label: x.semantics ?? (x.badge > 0 ? '${x.label}, ${x.badge} waiting' : x.label),
        excludeSemantics: true,
        onTap: x.onTap,
        child: TkPress(
          onTap: x.onTap,
          scale: 0.95,
          // Calm: no card; the icon on a grey square, its word under it, as
          // the shortcuts on Today.
          child: Padding(
            padding: const EdgeInsets.fromLTRB(4, 6, 4, 6),
            child: Column(
              children: [
                Stack(
                  clipBehavior: Clip.none,
                  children: [
                    // The open look: the icon on the page itself.
                    if (open)
                      SizedBox(width: 44, height: 40, child: Center(child: TkIcon(x.icon, size: 30, stroke: 1.7, duo: true, color: TkLook.of(context).icon)))
                    else
                    Container(
                      width: 52,
                      height: 52,
                      decoration: BoxDecoration(color: TkLook.of(context).soft, borderRadius: BorderRadius.circular(16)),
                      alignment: Alignment.center,
                      child: TkIcon(x.icon, size: 23, stroke: 1.9, color: dark ? t.brandDark : t.brand),
                    ),
                    if (x.badge > 0)
                      Positioned(
                        right: -8,
                        top: -6,
                        child: Container(
                          constraints: const BoxConstraints(minWidth: 20),
                          padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 1),
                          decoration: BoxDecoration(
                            color: t.warn,
                            borderRadius: BorderRadius.circular(999),
                            border: Border.all(color: TkLook.of(context).card, width: 2),
                          ),
                          alignment: Alignment.center,
                          child: Text(
                            '${x.badge}',
                            textScaler: TextScaler.noScaling,
                            style: tkText(size: 11, weight: 800, color: const Color(0xFFFFFFFF)),
                          ),
                        ),
                      ),
                  ],
                ),
                const SizedBox(height: 8),
                Text(
                  x.label,
                  textAlign: TextAlign.center,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: tkText(size: 13, weight: 500, lineHeight: 1.2, color: t.text),
                ),
              ],
            ),
          ),
        ),
      ),
    );
    final rows = <List<TkTile>>[for (var i = 0; i < tiles.length; i += across) tiles.sublist(i, math.min(i + across, tiles.length))];
    return Column(
      children: [
        for (var r = 0; r < rows.length; r++) ...[
          if (r > 0) const SizedBox(height: 10),
          IntrinsicHeight(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (var i = 0; i < across; i++) ...[
                  if (i > 0) const SizedBox(width: 10),
                  Expanded(child: i < rows[r].length ? tile(rows[r][i]) : const SizedBox()),
                ],
              ],
            ),
          ),
        ],
      ],
    );
  }
}

/// The kit's shimmering rows on a panel, while a section loads.
class TkSkeleton extends StatelessWidget {
  const TkSkeleton({super.key, this.rows = 3, this.label = 'Loading…'});
  final int rows;
  final String label;

  @override
  Widget build(BuildContext context) => TkPanel(
    padding: const EdgeInsets.symmetric(horizontal: 6),
    children: [TkLoading(rows: rows, label: label)],
  );
}

/// A form over a page (docs/spec/mobile-app-look.md, "The remaining
/// screens"): the sheet's title large, what it is about over it, the form
/// on the ground, and its buttons at the foot: the main one last, wide.
class TkFormSheet extends StatelessWidget {
  const TkFormSheet({super.key, required this.title, this.at = '', this.crumb, required this.children, required this.action, this.onAction, this.second, this.onSecond, this.secondDanger = false, this.overlay, this.actionIcon, this.foot, this.wrong, this.danger = false, this.fit = false, this.sub, this.secondUnder = false, this.lead, this.third, this.onThird, this.footUnder = '', this.footTotal});
  final String title;

  /// A quiet line under the button (Ready to use at once).
  final String footUnder;

  /// The open look: the money at the end of [foot]'s line, large ("3
  /// people", ₦65,500).
  final String? footTotal;

  /// The name a thing is called up by, green before [sub] ([TkSheet.at]).
  final String at;

  /// Under the main button beside [second] ([secondUnder]): the way out in
  /// red (Reject, by Send a new code).
  final String? third;
  final VoidCallback? onThird;

  /// Before the title: whose sheet it is (a face of 56).
  final Widget? lead;

  /// The quieter button under the main one, in words, not beside it.
  final bool secondUnder;

  /// One quiet line under the title.
  final String? sub;

  /// As tall as what it holds, for a few choices (Filter orders).
  final bool fit;

  /// The main button red: what cannot be undone (Cancel a booking).
  final bool danger;

  /// A line over the buttons, kept in view (how many, and the total).
  final String? foot;

  /// What is wrong, over the buttons, kept in view: a long form's.
  final String? wrong;
  final String? crumb;
  final List<Widget> children;

  /// The main button.
  final String action;
  final VoidCallback? onAction;

  /// A quieter one beside it (Cancel booking).
  final String? second;
  final VoidCallback? onSecond;
  final bool secondDanger;

  /// The saved tick, over everything.
  final Widget? overlay;

  /// The main button's icon (Send's paper plane), as drawn.
  final String? actionIcon;

  @override
  Widget build(BuildContext context) => TkAppLook(
    child: TkSheet(
      fit: fit,
      title: title,
      at: at,
      sub: sub,
      lead: lead,
      crumb: crumb,
      overlay: overlay,
      body: ListView(
        shrinkWrap: fit,
        padding: EdgeInsets.fromLTRB(TkOpen.on(context) ? 16 : 14, 0, TkOpen.on(context) ? 16 : 14, 16),
        children: [
          for (var i = 0; i < children.length; i++) ...[if (i > 0) const SizedBox(height: 12), children[i]],
        ],
      ),
      // TkSheet sets it in its foot: not a second foot inside it.
      bareFooter: true,
      footer: _withFoot(
        context,
        secondUnder && second != null
            ? Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  TkCta(label: action, icon: actionIcon, danger: danger, onTap: onAction),
                  const SizedBox(height: 6),
                  if (third == null)
                    TkGhostButton(label: second!, danger: secondDanger, onTap: onSecond)
                  else
                    Wrap(
                      alignment: WrapAlignment.center,
                      children: [
                        TkInWords(label: second!, size: 16, room: const EdgeInsets.symmetric(horizontal: 14, vertical: 13), onTap: onSecond),
                        TkInWords(label: third!, size: 16, danger: true, room: const EdgeInsets.symmetric(horizontal: 14, vertical: 13), onTap: onThird),
                      ],
                    ),
                ],
              )
            : Row(
        children: [
          // A long action ("Save JSS 1A's fees") takes more of the row, so it
          // stays on one line, as drawn.
          if (second != null) ...[Expanded(flex: 4, child: TkGhostButton(label: second!, danger: secondDanger, onTap: onSecond)), const SizedBox(width: 10)],
          Expanded(flex: action.length + (actionIcon == null ? 0 : 3) > 15 ? 6 : 4, child: TkCta(label: action, icon: actionIcon, danger: danger, onTap: onAction)),
        ],
      ),
      ),
    ),
  );

  Widget _withFoot(BuildContext context, Widget buttons) => footUnder.isEmpty
      ? _overFoot(context, buttons)
      : Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            _overFoot(context, buttons),
            Padding(padding: const EdgeInsets.fromLTRB(4, 13, 4, 2), child: Text(footUnder, textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).muted))),
          ],
        );

  Widget _overFoot(BuildContext context, Widget buttons) {
    if (wrong != null) {
      return Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [Padding(padding: const EdgeInsets.only(bottom: 10), child: TkWrong(wrong!)), buttons],
      );
    }
    final words = foot;
    if (words == null || words.isEmpty) return buttons;
    final t = TkTheme.tokens(context);
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (footTotal case final total?)
          Semantics(liveRegion: true, container: true, child: Padding(padding: const EdgeInsets.only(bottom: 10), child: TkFactLines(const [], foot: true, totalLabel: words, total: total)))
        else
        Padding(
          padding: const EdgeInsets.fromLTRB(4, 0, 4, 10),
          child: Semantics(liveRegion: true, child: Text(words, textAlign: TextAlign.center, style: TkOpen.on(context) ? tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).muted) : tkText(size: 14, weight: 600, lineHeight: 1.3, color: t.text))),
        ),
        buttons,
      ],
    );
  }
}

/// A group of a form's fields (docs/spec/mobile-app-look.md, "The remaining
/// screens"): its heading on the ground, the fields on a card, their boxes
/// a shade of the ground so they show on it.
class TkFormGroup extends StatelessWidget {
  const TkFormGroup({super.key, this.title, required this.children});
  final String? title;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    if (TkOpen.on(context)) {
      // The open look: on the page itself, each field on its own line.
      return Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (title != null)
              Padding(
                padding: const EdgeInsets.only(top: 18, bottom: 8),
                child: Semantics(header: true, child: Text(title!, style: tkOpenType(title!, size: 22, lineHeight: 1.25, color: t.text))),
              ),
            for (var i = 0; i < children.length; i++) ...[if (i > 0) const SizedBox(height: 17), children[i]],
          ],
        ),
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (title != null)
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 4, 4, 8),
            // Calm: the group's small grey label, as a section's.
            child: Semantics(header: true, child: Text(title!, style: tkText(size: 13.5, weight: 500, lineHeight: 1.3, color: t.muted))),
          ),
        Container(
          padding: const EdgeInsets.fromLTRB(2, 0, 2, 2),
          decoration: BoxDecoration(color: look.card, borderRadius: BorderRadius.circular(12)),
          child: TkTheme.recolour(
            context,
            (x) => x.copyWith(field: look.soft, tkSoft: look.soft),
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (var i = 0; i < children.length; i++) ...[if (i > 0) const SizedBox(height: 12), children[i]],
              ],
            ),
          ),
        ),
      ],
    );
  }
}

/// The quiet end of a row (a voice note's): its time, and under it one
/// short line (who said it, how many times), in the accent when it is
/// what the row's tap does (Confirm). For [TkListRow.trailing].
class TkRowEnd extends StatelessWidget {
  const TkRowEnd(this.top, {super.key, this.under, this.action = false});
  final String top;
  final String? under;

  /// [under] is what the row's tap does: in the accent.
  final bool action;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final accent = TkLook.of(context).accent;
    // The open look: both lines as the words beside them.
    final open = TkOpen.on(context);
    return Padding(
      padding: EdgeInsets.only(left: 2, top: open ? 2 : 0),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          Text(top, maxLines: 1, softWrap: false, style: tkText(size: 14, weight: open ? 400 : 500, color: t.muted).copyWith(fontFeatures: tkTabular)),
          if (under != null && under!.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 3),
              child: Text(under!, maxLines: 1, softWrap: false, style: tkText(size: open ? 14 : 13, weight: action ? 600 : 400, color: action ? accent : t.muted)),
            ),
        ],
      ),
    );
  }
}
