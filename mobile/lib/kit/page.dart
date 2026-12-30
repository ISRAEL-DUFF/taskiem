// The app's screens for the pages away from the chat (Stock, Bookings,
// Price lists, invoices…), in the app's own look: the head with Back, the
// title and its buttons; its parts as titled panels; the pine summary.

import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter/material.dart' show RefreshIndicator;
import 'package:flutter/widgets.dart';

import '../chat/thread.dart' show ChatHeadBar, showHeadMenu;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart';
import 'mobile.dart' show TkEnter, TkHeadButton, tkWordsWide;
import 'open.dart';
import 'open_money.dart' show showTkOpenSheet;
import 'sheet.dart' show TkSheet;

/// A page as a screen, in the app's own look (mobile.dart): the head
/// (Back, the title, its buttons; on a tab the title large), and its parts
/// rising in one after another. The page's description is not a paragraph
/// at the top: it is behind the head's (i), for whoever wants it.
class TkPageScreen extends StatelessWidget {
  const TkPageScreen({
    super.key,
    required this.title,
    required this.children,
    this.description,
    this.backLabel = 'Back',
    this.action,
    this.onRefresh,
    this.back = true,
    this.under,
    this.titleSize,
    this.menu = const [],
    this.foot,
    this.onBack,
    this.sub,
    this.hero,
    this.closes = false,
    this.panel,
    this.lead,
  });

  /// Before the title in the open look: whose page it is (a face of 46).
  final Widget? lead;

  /// Opened over what was there, as a sheet (Hand the shift over): a ×
  /// at the head's end puts it away, no back arrow.
  final bool closes;

  /// The open look's green top (`kit/open.dart`): the head is on it, and it
  /// scrolls away under the head. Null, or in the calm look: none.
  final Widget? hero;

  /// One short grey line under the title (a sales list's "14 sales since
  /// March 2026"), never cut with "…" where it fits.
  final String? sub;

  /// The page's quieter actions, under ⋮ with About this page (calm, as
  /// WhatsApp's head): words and what each does.
  final List<(String, VoidCallback)> menu;
  final String title;

  /// Kept for the pages that set it; the calm head (docs/spec/mobile-app-look.md)
  /// is one row at every size, as WhatsApp's: the back arrow, the title at
  /// 20, its buttons. A tab's title (no Back) is 22.
  final double? titleSize;

  /// Stays under the head as the page scrolls (chips to filter by).
  final Widget? under;

  /// Stays at the bottom as the page scrolls: the page's main button (a
  /// bank app's Continue, Pay).
  final Widget? foot;

  /// In place of [foot] in the open look: edge to edge over the page's end,
  /// its own ground and room (what is being recorded, on the green).
  final Widget? panel;

  /// The back arrow's own step (a page with steps of its own); the route
  /// is popped when null.
  final VoidCallback? onBack;

  /// False for a page that is a tab of its own (the Money tab): no Back.
  final bool back;
  final String? description;
  final String backLabel;

  /// The page's own button, at the head's end (Add items).
  final Widget? action;
  final List<Widget> children;

  /// Pulled down: read again.
  final Future<void> Function()? onRefresh;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final pad = MediaQuery.paddingOf(context);
    final open = TkOpen.on(context);
    final green = open && hero != null;
    // All built, none dropped when scrolled away: a card keeps what was
    // typed in it (a page is a few cards, not a long list).
    final parts = [
      for (var i = 0; i < children.length; i++) ...[
        if (i > 0) const SizedBox(height: 18),
        // A part with a key keeps what was typed in it as notices over it
        // come and go.
        TkEnter(key: children[i].key == null ? null : ValueKey(('part', children[i].key)), index: i, child: children[i]),
      ],
    ];
    Widget list = open
        ? tkOpenList(context, hero: hero, bottom: foot == null && panel == null ? 28 + pad.bottom : 20, pulls: onRefresh != null, children: parts)
        : SingleChildScrollView(
            physics: onRefresh == null ? const BouncingScrollPhysics() : const AlwaysScrollableScrollPhysics(),
            padding: EdgeInsets.fromLTRB(16, 8, 16, foot == null ? 28 + pad.bottom : 20),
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
              padding: EdgeInsets.fromLTRB(back && !closes ? 6 : 20, (open ? 14 : 8) + pad.top, open ? 14 : 12, back ? 6 : 4),
              child: Builder(builder: (context) {
                final t = TkTheme.tokens(context);
                return Row(
                children: [
                  if (back && !closes) ...[
                    ChatHeadBar.iconButton(backLabel, TkIcon('back', size: 22, color: t.text), onBack ?? () => Navigator.of(context).maybePop()),
                    const SizedBox(width: 4),
                  ],
                  if (lead != null && open) ...[ExcludeSemantics(child: lead!), const SizedBox(width: 13)],
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Semantics(
                          header: true,
                          child: open
                              ? _OpenTitle(title, style: tkOpenType(title, size: lead != null ? 21 : (back ? 24 : 34), color: t.text))
                              : Text(title, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkDisplay(size: back ? 20 : 22, color: t.text)),
                        ),
                        if (sub != null && sub!.isNotEmpty) Text(sub!, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 13.5, lineHeight: 1.3, color: t.muted)),
                      ],
                    ),
                  ),
                  if (description != null || menu.isNotEmpty)
                    Builder(
                      builder: (context) => TkHeadButton(
                        icon: 'b-more',
                        label: 'More',
                        onTap: () {
                          final box = context.findRenderObject()! as RenderBox;
                          unawaited(showHeadMenu(context, at: box.localToGlobal(Offset.zero) & box.size, items: [
                            ...menu,
                            if (description != null)
                              (
                                'About this page',
                                () => showAboutPage(context, title, description!),
                              ),
                          ]));
                        },
                      ),
                    ),
                  if (closes) TkHeadButton(icon: 'b-x', label: 'Close', onTap: onBack ?? () => Navigator.of(context).maybePop()),
                  // Its own width, up to two fifths of the head: the title keeps
                  // the rest (it used to share it half and half).
                  if (action != null) ...[
                    const SizedBox(width: 6),
                    ConstrainedBox(constraints: BoxConstraints(maxWidth: MediaQuery.sizeOf(context).width * 0.4), child: action!),
                  ],
                ],
              );
              }),
            )),
            // On the green with the head, where the page has one.
            if (under != null) on(under!),
            Expanded(child: list),
            ?panel,
            // The open look: a line over it, in line with the page's words.
            if (foot != null && open)
              Container(
                padding: EdgeInsets.fromLTRB(20, 12, 20, 14 + pad.bottom),
                decoration: BoxDecoration(border: Border(top: BorderSide(color: TkLook.of(context).line))),
                child: foot,
              )
            else if (foot != null)
              Padding(padding: EdgeInsets.fromLTRB(16, 8, 16, 12 + pad.bottom), child: foot),
          ],
        ),
      ),
      )
    );
  }
}

/// A part of a page: its title over a rounded panel holding what it holds.
class TkPageCard extends StatelessWidget {
  const TkPageCard({super.key, this.title, required this.children, this.trailing});
  final String? title;
  final List<Widget> children;

  /// Beside the title (a filter, Every item).
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (title != null)
            Padding(
              padding: const EdgeInsets.only(left: 4, right: 2, bottom: 8),
              child: Row(
                children: [
                  Expanded(
                    child: Semantics(
                      header: true,
                      child: Text(title!, style: tkText(size: 13.5, weight: 500, lineHeight: 1.3, color: t.muted)),
                    ),
                  ),
                  ?trailing,
                ],
              ),
            ),
          Container(
            // Calm: flat, its words in line with the labels and rows around it.
            padding: const EdgeInsets.fromLTRB(4, 6, 4, 6),
            decoration: BoxDecoration(
              color: TkLook.of(context).card,
              borderRadius: BorderRadius.circular(20),
            ),
            child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: children),
          ),
        ],
      ),
    );
  }
}

/// The pine summary at a page's top: a label and its tag, the amount
/// large, a line, and its button.
class TkHero extends StatelessWidget {
  const TkHero({super.key, required this.label, required this.amount, this.sub, this.tag, this.action, this.semanticsLabel});
  final String label;
  final String amount;
  final String? sub;
  final String? tag;
  final Widget? action;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    const white = Color(0xFFFFFFFF);
    final soft = white.withValues(alpha: 0.78);
    return Semantics(
      container: true,
      label: semanticsLabel,
      explicitChildNodes: true,
      child: Container(
        padding: const EdgeInsets.fromLTRB(20, 18, 20, 18),
        decoration: BoxDecoration(
          color: t.brand,
          borderRadius: BorderRadius.circular(26),
          boxShadow: [BoxShadow(color: t.brand.withValues(alpha: 0.16), blurRadius: 18, offset: const Offset(0, 6))],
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
            Text(amount, style: tkText(size: 30, weight: 700, lineHeight: 1.15, letterSpacing: -0.4, color: white)),
            if (sub != null) ...[const SizedBox(height: 4), Text(sub!, style: tkText(size: 13.5, color: soft))],
            if (action != null) ...[const SizedBox(height: 14), action!],
          ],
        ),
      ),
    );
  }
}

/// A form in a modal: its fields, an error, and its buttons (the primary
/// first, then Cancel), as the web's `.toolbar`.
class TkModalForm extends StatelessWidget {
  const TkModalForm({super.key, required this.children, required this.save, required this.saveWords, this.problem, this.error, this.busy = false});
  final List<Widget> children;
  final VoidCallback? save;
  final String saveWords;
  final String? problem;
  final String? error;
  final bool busy;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final c in children) Padding(padding: const EdgeInsets.only(bottom: 14), child: c),
        if (problem != null)
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: Text(problem!, style: tkText(size: 13, weight: 600, color: t.danger)),
          ),
        if (error != null) Padding(padding: const EdgeInsets.only(bottom: 10), child: TkErrorBox(error!)),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            TkButton(label: saveWords, primary: true, enabled: !(busy || problem != null), onPressed: save),
            TkButton(label: 'Cancel', onPressed: () => Navigator.of(context).pop(false)),
          ],
        ),
      ],
    );
  }
}

/// A page's title in the open look: with large text, a little smaller where
/// its longest word would not fit the line, so no word is broken or cut.
class _OpenTitle extends StatelessWidget {
  const _OpenTitle(this.title, {required this.style});
  final String title;
  final TextStyle style;

  @override
  Widget build(BuildContext context) {
    final text = MediaQuery.textScalerOf(context);
    if (text.scale(10) <= 12) return Text(title, maxLines: 3, overflow: TextOverflow.ellipsis, style: style);
    return LayoutBuilder(
      builder: (context, box) {
        final wide = tkWordsWide(context, title, style, word: true) + 1;
        final fits = wide > box.maxWidth ? box.maxWidth / wide : 1.0;
        return Text(title, maxLines: 4, overflow: TextOverflow.ellipsis, style: style.copyWith(fontSize: style.fontSize! * fits));
      },
    );
  }
}

/// What a page is for, from its ⋯ (About this page): the page's name over the
/// title, the words under it.
Future<void> showAboutPage(BuildContext context, String page, String words) => showTkOpenSheet<void>(
  context,
  (context) => TkSheet(
    title: 'About this page',
    crumb: page,
    fit: true,
    body: ListView(
      shrinkWrap: true,
      padding: EdgeInsets.fromLTRB(20, 2, 20, 30 + MediaQuery.paddingOf(context).bottom),
      children: [Text(words, style: tkText(size: 16, lineHeight: 1.5, color: TkTheme.tokens(context).text))],
    ),
  ),
);
