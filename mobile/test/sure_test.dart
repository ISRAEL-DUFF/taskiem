// The sheet that asks first (kit/sure.dart, askSure): how each kind looks,
// what its answers give back, and that every question in the app says what
// it is about and what its buttons do.

import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/groups.dart' show askSure;
import 'package:taskiem/kit/modal.dart' show showTkToast;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/look.dart';

import 'looks.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  /// Opens a question over an empty page; gives its answer once closed.
  Future<List<bool>> open(WidgetTester t, Future<bool> Function(BuildContext context) ask, {Size size = const Size(390, 720)}) async {
    t.view.physicalSize = size;
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    late BuildContext at;
    await t.pumpWidget(
      TaskiemApp(
        home: Builder(
          builder: (x) {
            at = x;
            return ColoredBox(color: TkLook.of(x).ground, child: const SizedBox.expand());
          },
        ),
      ),
    );
    await t.pump(const Duration(milliseconds: 500));
    final said = <bool>[];
    // ignore: unawaited_futures
    ask(at).then(said.add);
    await t.pumpAndSettle();
    return said;
  }

  testWidgets('about a person: their face; the button says yes', (t) async {
    final said = await open(
      t,
      (c) => askSure(c, title: 'Block Tunde Bello?', body: 'They can no longer message you or see your last seen and photo. They are not told. You can unblock them at any time.', ok: 'Block', danger: true, face: 'Tunde Bello'),
    );
    expect(find.text('TB'), findsOneWidget);
    await looks(t, 'sure-person');
    await t.tap(find.text('Block'));
    await t.pumpAndSettle();
    expect(said, [true]);
  });

  testWidgets('deleting: the bin, and Keep it says no', (t) async {
    final said = await open(t, (c) => askSure(c, title: 'Delete the recording?', body: 'The sale and its words stay.', ok: 'Delete recording', cancel: 'Keep it', danger: true, icon: 'b-trash'));
    await looks(t, 'sure-delete');
    await t.tap(find.text('Keep it'));
    await t.pumpAndSettle();
    expect(said, [false]);
  });

  testWidgets('money: the amount on its own line; a tap outside says no', (t) async {
    final said = await open(t, (c) => askSure(c, title: 'Send Ngozi Okafor a reminder?', body: 'They get what they owe and a way to pay.', ok: 'Send reminder', face: 'Ngozi Okafor', sum: ('They owe', '₦42,500')));
    await looks(t, 'sure-money');
    await t.tapAt(const Offset(195, 60));
    await t.pumpAndSettle();
    expect(said, [false]);
  });

  testWidgets('a notice still showing moves to the top, off the button; answered, the next is at the bottom', (t) async {
    final said = await open(t, (c) {
      showTkToast(c, 'Undone: the money is back in To match.');
      return askSure(c, title: 'Stop treating money from this payer this way?', ok: 'Stop the rule', cancel: 'Keep it', danger: true, icon: 'b-money-in');
    });
    final notice = find.text('Undone: the money is back in To match.');
    expect(t.getRect(notice).bottom, lessThan(84), reason: 'over the page, not over the sheet');
    await looks(t, 'sure-notice');
    await t.tap(find.text('Stop the rule'));
    await t.pump();
    showTkToast(t.element(find.byType(ColoredBox).first), 'Stopped');
    await t.pump(const Duration(milliseconds: 500));
    expect(said, [true]);
    expect(t.getRect(find.text('Stopped')).top, greaterThan(500));
    await t.pump(const Duration(seconds: 4));
  });

  testWidgets('no body: only the question and its answers; no name: the icon', (t) async {
    await open(t, (c) => askSure(c, title: 'Send INV-0042 to them?', ok: 'Send invoice', face: '', icon: 'b-receipt'));
    await looks(t, 'sure-plain');
    expect(find.text('Not now'), findsOneWidget);
  });

  testWidgets('at 360 px with text twice its size it scrolls to its buttons', (t) async {
    t.platformDispatcher.textScaleFactorTestValue = 2;
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    final said = await open(
      t,
      (c) => askSure(
        c,
        title: 'Block Oluwadamilola Adeyemi-Bankole?',
        body: 'You still see their messages in groups you share. They can’t message you one to one, add you to groups, or see your last seen and photo. They are not told. You can unblock them in Blocked people.',
        ok: 'Block',
        danger: true,
        face: 'Oluwadamilola Adeyemi-Bankole',
        sum: ('Order total', '₦1,284,000,000'),
      ),
      size: const Size(360, 640),
    );
    await snap(t, 'sure-large');
    await t.ensureVisible(find.text('Not now'));
    await t.pumpAndSettle();
    await t.tap(find.text('Not now'));
    await t.pumpAndSettle();
    expect(said, [false]);
    expect(t.takeException(), isNull);
  });

  test('every question says what it is about, and none offers Cancel', () {
    final bare = <String>[];
    var n = 0;
    for (final f in Directory('lib').listSync(recursive: true).whereType<File>().where((f) => f.path.endsWith('.dart'))) {
      final s = f.readAsStringSync();
      for (final m in RegExp(r'(?<!Future<bool> )\baskSure\(').allMatches(s)) {
        if (s.substring(0, m.start).split('\n').last.trimLeft().startsWith('//')) continue;
        var i = m.end, depth = 1;
        while (depth > 0) {
          if (s[i] == '(') depth++;
          if (s[i] == ')') depth--;
          i++;
        }
        final call = s.substring(m.end, i);
        // The definition itself (its name on a line of its own).
        if (call.contains('required String title')) continue;
        n++;
        if (!RegExp(r'\b(mark|face|icon): ').hasMatch(call) || call.contains("cancel: 'Cancel'")) bare.add('${f.path}: ${call.split('\n').take(3).join(' ').trim()}');
      }
    }
    expect(bare, isEmpty, reason: 'give askSure a mark, face or icon (docs/spec/mobile-app-look.md)');
    expect(n, greaterThan(110));
  });
}
