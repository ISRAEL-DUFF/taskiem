// Learn more (docs/spec/mobile-app-look.md, "Words"): a screen's longer
// explanation is its own page, not a paragraph on the screen. It opens from
// the head's ⋮, from the end of About this page, and from a link under a
// note.

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/look.dart' show TkCallout, TkSquare;
import 'package:taskiem/kit/page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'support.dart';

const _about = TkLearnMore(
  title: 'How contacts are matched',
  paragraphs: [
    'Each number is scrambled on this phone before it is sent.',
    'Taskiem keeps only the day it last checked.',
  ],
);

Future<void> _open(WidgetTester t, Widget page, {TkMode mode = TkMode.light}) async {
  t.view.physicalSize = const Size(360, 780);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(TaskiemApp(mode: mode, home: page));
  await t.pumpAndSettle();
}

Future<void> _more(WidgetTester t, String item) async {
  await t.tap(find.bySemanticsLabel('More'));
  await t.pumpAndSettle();
  await t.tap(find.text(item));
  await t.pumpAndSettle();
}

void main() {
  setUpAll(loadFonts);

  testWidgets('with no About, Learn more is under ⋮ and opens its own page', (t) async {
    await _open(t, const TkPageScreen(title: 'Contacts', learnMore: _about, children: [Text('Your contacts')]));
    expect(find.text('Each number is scrambled on this phone before it is sent.'), findsNothing, reason: 'not on the screen');
    await _more(t, 'Learn more');
    expect(find.text('How contacts are matched'), findsOneWidget);
    expect(find.text('Each number is scrambled on this phone before it is sent.'), findsOneWidget);
    expect(find.text('Taskiem keeps only the day it last checked.'), findsOneWidget);
    await snap(t, 'learn-more-page');
    await t.tap(find.bySemanticsLabel('Back'));
    await t.pumpAndSettle();
    expect(find.text('Your contacts'), findsOneWidget);
  });

  testWidgets('with About, Learn more is at its end', (t) async {
    await _open(
      t,
      const TkPageScreen(title: 'Contacts', description: 'Who of your contacts is on Taskiem.', learnMore: _about, children: [Text('Your contacts')]),
      mode: TkMode.dark,
    );
    await _more(t, 'About this page');
    expect(find.text('Who of your contacts is on Taskiem.'), findsOneWidget);
    await snap(t, 'learn-more-about');
    await t.tap(find.text('Learn more'));
    await t.pumpAndSettle();
    expect(find.text('Taskiem keeps only the day it last checked.'), findsOneWidget);
  });

  testWidgets('a link opens it, labelled with what it explains', (t) async {
    await _open(t, const TkPageScreen(title: 'Contacts', children: [Text('Numbers are scrambled'), TkLearnMoreLink(_about)]));
    expect(find.bySemanticsLabel('Learn more: How contacts are matched'), findsOneWidget);
    await t.tap(find.text('Learn more'));
    await t.pumpAndSettle();
    expect(find.text('Each number is scrambled on this phone before it is sent.'), findsOneWidget);
  });

  testWidgets("a note's Learn more opens it", (t) async {
    await _open(
      t,
      TkPageScreen(
        title: 'Contacts',
        children: [
          Builder(
            builder: (context) => TkCallout(
              leading: TkSquare('b-lock', color: TkTheme.tokens(context).muted),
              title: 'Numbers are scrambled',
              color: TkTheme.tokens(context).muted,
              button: 'Learn more',
              onPressed: () => openLearnMore(context, _about),
            ),
          ),
        ],
      ),
    );
    await t.tap(find.text('Learn more'));
    await t.pumpAndSettle();
    expect(find.text('How contacts are matched'), findsOneWidget);
  });
}
