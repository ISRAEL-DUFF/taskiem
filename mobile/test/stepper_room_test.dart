// A stepper at a row's end, at large text: typed in, it stays where it is, so
// the keyboard does (docs/spec/mobile-app-look.md, "The open look").

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/forms.dart';
import 'package:taskiem/kit/mobile.dart';
import 'package:taskiem/kit/open.dart';
import 'package:taskiem/kit/open_stock.dart';
import 'package:taskiem/kit/page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

void main() {
  testWidgets('a number typed, digit by digit, at every text size: the box keeps its place and its keyboard', (t) async {
    t.view.physicalSize = const Size(340, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    for (final scale in [1.0, 1.2, 1.3, 1.5, 1.7, 2.0]) {
      t.platformDispatcher.textScaleFactorTestValue = scale;
      var n = 1;
      await t.pumpWidget(const SizedBox());
      await t.pumpWidget(
        TaskiemApp(
          mode: TkMode.light,
          home: TkOpen(
            child: TkPageScreen(
              title: 'Stock',
              children: [
                StatefulBuilder(
                  builder: (context, set) => TkListRow(
                    title: 'Groundnut oil',
                    icon: 'b-box',
                    merge: false,
                    trailing: TkStepper(label: 'How many', value: n, onChanged: (v) => set(() => n = v)),
                  ),
                ),
              ],
            ),
          ),
        ),
      );
      await t.pumpAndSettle();
      final box = find.byType(EditableText);
      final top = t.getTopLeft(box).dy;
      await t.showKeyboard(box);
      for (final typed in ['1', '10', '100', '']) {
        await t.enterText(box, typed);
        await t.pump();
        expect(t.widget<EditableText>(box).focusNode.hasFocus, isTrue, reason: 'at $scale, "$typed"');
        expect(t.getTopLeft(box).dy, moreOrLessEquals(top, epsilon: 1), reason: 'at $scale, "$typed"');
      }
    }
  });

  testWidgets('a count at a row’s end, its line changing as it is typed: the box keeps its place and its keyboard', (t) async {
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    for (final (wide, scale, had) in [(340.0, 1.25, ''), (340.0, 1.3, ''), (360.0, 1.3, ''), (360.0, 1.3, '5 cartons'), (390.0, 1.3, ''), (390.0, 1.35, ''), (390.0, 1.5, ''), (390.0, 1.6, ''), (340.0, 2.0, '5 cartons')]) {
      t.view.physicalSize = Size(wide, 844);
      t.platformDispatcher.textScaleFactorTestValue = scale;
      final typed = TextEditingController();
      await t.pumpWidget(const SizedBox());
      await t.pumpWidget(
        TaskiemApp(
          mode: TkMode.light,
          home: TkOpen(
            child: TkPageScreen(
              title: 'Stock',
              children: [
                ListenableBuilder(
                  listenable: typed,
                  builder: (context, _) => TkListRow(
                    title: 'Milk',
                    icon: 'b-box',
                    merge: false,
                    sub: typed.text.isEmpty ? 'Taskiem has ${had.isEmpty ? 'no count' : had}' : (had.isEmpty ? '${typed.text} containers, first count' : '5 → ${typed.text} carton (4 fewer)'),
                    trailing: TkCountBox(controller: typed, label: 'How many Milk'),
                  ),
                ),
              ],
            ),
          ),
        ),
      );
      await t.pumpAndSettle();
      final box = find.byType(EditableText);
      await t.showKeyboard(box);
      final node = t.widget<EditableText>(box).focusNode;
      for (final x in ['1', '12', '120', '']) {
        await t.enterText(box, x);
        await t.pump();
        expect(t.widget<EditableText>(box).focusNode, same(node), reason: '$wide at $scale, "$x"');
        expect(node.hasFocus, isTrue, reason: '$wide at $scale, "$x"');
      }
    }
  });

  testWidgets('a row’s one worded action, pressed anywhere on the row', (t) async {
    var n = 0;
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: TkOpen(
          child: TkPageScreen(
            title: 'Sale',
            children: [TkListRow(title: 'Milk', icon: 'b-box', merge: false, alsoTaps: () => n++, under: TkInWords(label: 'Change the price', onTap: () => n += 10), trailing: TkStepper(label: 'How many', value: 0, onChanged: (_) {}))],
          ),
        ),
      ),
    );
    await t.pumpAndSettle();
    await t.tap(find.text('Milk'));
    expect(n, 1);
    await t.tap(find.text('Change the price'));
    expect(n, 11);
    // The greyed − is no way to it.
    await t.tapAt(t.getTopLeft(find.byType(TkStepper)) + const Offset(20, 24));
    await t.pump();
    expect(n, 11);
  });
}
