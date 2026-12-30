// The handle under what is typed and the words chosen are the app's green on
// both phones, never Android's purple or an iPhone's blue.
import 'package:flutter/cupertino.dart' show CupertinoTheme;
import 'package:flutter/material.dart' show TextSelectionTheme;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/look.dart';
import 'package:taskiem/theme/theme.dart';

void main() {
  for (final (mode, green) in [(TkMode.light, tkLookLight.accent), (TkMode.dark, tkLookDark.accent)]) {
    testWidgets('typing is in the app’s green, ${mode.name}', (t) async {
      await t.pumpWidget(TaskiemApp(mode: mode, home: const SizedBox()));
      final inks = TextSelectionTheme.of(t.element(find.byType(SizedBox).last));
      expect(inks.selectionHandleColor, green);
      expect(inks.selectionColor, green.withValues(alpha: 0.3));
    });

    testWidgets('an iPhone’s handle too, ${mode.name}', (t) async {
      await t.pumpWidget(TaskiemApp(mode: mode, home: const SizedBox()));
      expect(CupertinoTheme.of(t.element(find.byType(SizedBox).last)).selectionHandleColor, green);
    }, variant: TargetPlatformVariant.only(TargetPlatform.iOS));
  }
}
