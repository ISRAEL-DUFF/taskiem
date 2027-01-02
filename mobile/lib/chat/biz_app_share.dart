// What an app's answer draws of people and of how far something is, and an
// app's card in a chat between people (docs/spec/business-apps.md §7.5).
// Whoever presses that card asks the app as themselves, in their own Taskiem
// chat: the company learns that they did, and nothing of this chat.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../app/links.dart' show openInBrowser;
import '../app/prefs.dart' show Prefs;
import '../kit/icon.dart';
import '../kit/kit.dart' show TkTextButton;
import '../kit/look.dart' show TkFace, TkProgress;
import '../kit/mobile.dart' show TkHeadButton, tkPush;
import '../kit/modal.dart' show openOrSay;
import '../kit/notice.dart' show showTkToast;
import '../kit/slip.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'biz_app_card.dart' show AppPairs;
import 'biz_apps.dart';
import 'my_chat.dart' show sayFailure;
import 'words.dart' show initialsOf;
import 'you_taskiem.dart' show YouTaskiemScreen;

typedef AppPerson = ({String name, String sub, String state, bool turn});
typedef AppProgress = ({String value, String target, int percent});
AppProgress? appProgressOf(Object? v) => v is Map ? (value: '${v['value'] ?? ''}', target: '${v['target'] ?? ''}', percent: v['percent'] is num ? (v['percent'] as num).toInt() : 0) : null;

/// Who has done their part: faces in a row, or a line each when the company
/// says something of each.
class AppPeople extends StatelessWidget {
  const AppPeople(this.people, {super.key});
  final List<AppPerson> people;

  static String _said(AppPerson p) => [
    p.name,
    if (p.sub.isNotEmpty) p.sub,
    if (p.turn) 'their turn',
    switch (p.state) { 'done' => 'done', 'waiting' => 'waiting', 'late' => 'late', 'no' => 'said no', _ => '' },
  ].where((x) => x.isNotEmpty).join(', ');

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    Widget? mark(String state, double size) => switch (state) {
      'done' => TkIcon('b-check', size: size, stroke: 2.4, color: look.good),
      'no' => TkIcon('b-x', size: size, stroke: 2.2, color: look.bad),
      '' => null,
      _ => TkIcon('b-clock', size: size, stroke: 2, color: look.warn),
    };
    if (people.any((p) => p.sub.isNotEmpty)) {
      return Padding(
        padding: const EdgeInsets.only(top: 6),
        child: Column(
          children: [
            for (final p in people)
              Semantics(
                container: true,
                label: _said(p),
                excludeSemantics: true,
                child: Padding(
                  padding: const EdgeInsets.symmetric(vertical: 7),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      SizedBox(width: 24, height: MediaQuery.textScalerOf(context).scale(20), child: Center(child: mark(p.state, 19))),
                      const SizedBox(width: 11),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(p.name, style: tkText(size: 15.3, weight: 570, lineHeight: 1.32, color: t.text)),
                            if (p.sub.isNotEmpty) Text(p.sub, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                          ],
                        ),
                      ),
                    ],
                  ),
                ),
              ),
          ],
        ),
      );
    }
    return Padding(
      padding: const EdgeInsets.only(top: 12, bottom: 4),
      child: Wrap(
        spacing: 3,
        runSpacing: 8,
        children: [
          for (final p in people)
            Semantics(
              container: true,
              label: _said(p),
              excludeSemantics: true,
              child: SizedBox(
                width: 33,
                height: 34,
                child: Stack(
                  clipBehavior: Clip.none,
                  children: [
                    Container(
                      padding: const EdgeInsets.all(1.5),
                      decoration: p.turn ? BoxDecoration(shape: BoxShape.circle, border: Border.all(color: look.good, width: 2)) : null,
                      child: Padding(padding: EdgeInsets.all(p.turn ? 0 : 2), child: TkFace(initialsOf(p.name), size: 26, name: p.name)),
                    ),
                    if (mark(p.state, 12) case final m?)
                      Positioned(right: -2, bottom: -2, child: Container(width: 16, height: 16, alignment: Alignment.center, decoration: BoxDecoration(shape: BoxShape.circle, color: look.paper), child: m)),
                  ],
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// "6 of 8 have agreed", and a bar of it.
class AppProgressBar extends StatelessWidget {
  const AppProgressBar(this.p, {super.key});
  final AppProgress p;

  @override
  Widget build(BuildContext context) {
    final words = '${p.value} of ${p.target}';
    return Padding(
      padding: const EdgeInsets.only(top: 11, bottom: 3),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ExcludeSemantics(child: TkSlipSmall(words, size: 14.5)),
          const SizedBox(height: 7),
          TkProgress(p.percent / 100, color: TkPaperLook.of(context).good, semanticsLabel: words),
        ],
      ),
    );
  }
}

/// An app's card in a chat between people. [onPress]: one of its buttons that
/// asks the app something, by its place; none while it cannot be pressed.
class AppShareView extends StatelessWidget {
  const AppShareView({super.key, required this.card, this.onPress, this.time, this.over = const []});
  final AppShareCard card;
  final void Function(int button)? onPress;
  final Widget? time;
  final List<Widget> over;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = card, s = card.share;
    final n = s.buttons.length;
    final answers = [
      for (final (i, b) in s.buttons.indexed)
        if (b.link case final link? when link.isNotEmpty)
          slipAnswer(
            b.label,
            () => unawaited(openOrSay(context, () => openInBrowser(Uri.parse(link)), 'The page could not be opened.')),
            quiet: n == 2 && i == 0,
            said: '${b.label}, on ${Uri.tryParse(link)?.host ?? 'their website'}',
          )
        else if (onPress != null)
          slipAnswer(b.label, () => onPress!(i), quiet: n == 2 && i == 0),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        Semantics(
          container: true,
          explicitChildNodes: true,
          label: '${c.name}: ${s.title}',
          child: TkSlip(
            under: answers.isEmpty ? null : TkSlipAnswers(answers, named: c.name),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                ...over,
                Row(
                  children: [
                    AppMark(name: c.name, colour: c.colour ?? '', size: 34),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          AppName(c.name, style: tkText(size: 15, weight: 650, lineHeight: 1.3, color: t.text)),
                          if (s.sub?.isNotEmpty ?? false) Text(s.sub!, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                        ],
                      ),
                    ),
                    if (time != null) ...[const SizedBox(width: 8), time!],
                  ],
                ),
                const SizedBox(height: 9),
                Text(s.title, style: tkText(size: 20, weight: 660, lineHeight: 1.25, color: t.text)),
                if (s.pairs?.isNotEmpty ?? false) Padding(padding: const EdgeInsets.only(top: 6), child: AppPairs([for (final p in s.pairs!) (p.label, p.value)])),
                if (s.progress case final p?) AppProgressBar((value: p.value, target: p.target, percent: p.percent)),
              ],
            ),
          ),
        ),
        Padding(padding: const EdgeInsets.fromLTRB(6, 6, 6, 0), child: TkSlipSmall('${c.name} cannot read this chat')),
      ],
    );
  }
}

/// What is being asked of the server now: a second press of it asks nothing.
/// Held only till the answer, never while a sheet or a page is open (one let
/// go with its session would never end, and the button would stay dead).
final _going = <String>{};

Future<T> _asking<T>(String key, Future<T> Function() ask) async {
  _going.add(key);
  try {
    return await ask();
  } finally {
    _going.remove(key);
  }
}

/// A button of an app's card in a chat pressed: added first when they have
/// not, then asked as them, in their Taskiem chat.
Future<void> pressAppShare(BuildContext context, Auth auth, {String? chat, String? group, required String message, required int button, DateTime Function()? now}) async {
  final going = 'press $message $button';
  if (_going.contains(going)) return;
  Future<PersonApp?> press() => _asking(going, () => AppsApi(auth.you).pressShare(chat: chat, group: group, message: message, button: button));
  try {
    var add = await press();
    if (add != null) {
      if (!context.mounted || await addApp(context, auth.you, add) == null) return;
      add = await press();
    }
    if (add == null && context.mounted) await tkPush<void>(context, YouTaskiemScreen(auth: auth, now: now));
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
  }
}

/// Under the name in a chat with a business: its app, for someone who has not
/// added it (docs/spec/business-apps.md §6.9).
class AppOffer extends StatelessWidget {
  const AppOffer({super.key, required this.name, required this.about, required this.onAdd, required this.onLater});
  final String name, about;
  final VoidCallback onAdd, onLater;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Container(
      decoration: BoxDecoration(color: t.panel, border: Border(top: BorderSide(color: t.border, width: 0.6), bottom: BorderSide(color: t.border, width: 0.6))),
      padding: const EdgeInsets.fromLTRB(18, 5, 4, 5),
      child: Row(
        children: [
          TkIcon('b-link', size: 21, stroke: 1.9, color: t.muted),
          const SizedBox(width: 14),
          Expanded(
            child: MergeSemantics(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('$name is in your Taskiem chat too', style: tkText(size: 14.5, weight: 600, lineHeight: 1.3, color: t.text)),
                  if (about.isNotEmpty) Text(about, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                ],
              ),
            ),
          ),
          const SizedBox(width: 6),
          TkTextButton(label: 'Add', semantics: 'Add $name', onTap: onAdd),
          TkHeadButton(icon: 'b-x', label: 'Not now', onTap: onLater),
        ],
      ),
    );
  }
}

/// Adds the app [handle] of a business from its chat, and shows it in their
/// Taskiem chat. Whether it is added now.
Future<bool> addOfferedApp(BuildContext context, Auth auth, String handle, {Prefs? prefs, DateTime Function()? now}) async {
  final going = 'add $handle';
  if (_going.contains(going)) return false;
  try {
    final app = await _asking(going, () => AppsApi(auth.you).find(handle));
    if (!context.mounted) return false;
    if (!app.added && await addApp(context, auth.you, app) == null) return false;
    if (context.mounted) unawaited(tkPush<void>(context, YouTaskiemScreen(auth: auth, prefs: prefs, now: now)));
    return true;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
    return false;
  }
}
