// A stepper at a row's end, at large text: typed in, it stays where it is, so
// the keyboard does (docs/spec/mobile-app-look.md, "The open look").

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/forms.dart';
import 'package:taskiem/kit/mobile.dart';
import 'package:taskiem/kit/open.dart';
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
}
