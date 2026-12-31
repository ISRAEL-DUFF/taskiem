// "Confirm it is you" (chat/step_up.dart) put away while it confirms: who
// asked is told what came of it, never that nothing was changed.

import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/chat/step_up.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }
  }

  /// The sheet open; what came of it lands in the list.
  Future<List<String>> ask(WidgetTester t, Future<String> Function() send) async {
    late BuildContext page;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Builder(builder: (c) {
      page = c;
      return const SizedBox();
    })));
    final said = <String>[];
    unawaited(
      withStepUp<String>(page, 'Change your bank account', (proof) async {
        if (proof['totp'] == null) throw ApiError(403, {'error': 'Confirm it is you.', 'step_up': 'required', 'methods': ['totp']});
        return send();
      }).then(said.add, onError: (Object e) => said.add('refused: ${(e as ApiError).message}')),
    );
    await settle(t);
    return said;
  }

  Future<void> confirm(WidgetTester t) async {
    await t.enterText(find.byType(EditableText).first, '123456');
    await settle(t);
    if (find.text('Confirming…').evaluate().isEmpty) await t.tap(find.text('Confirm'));
    await settle(t);
  }

  for (final (what, end, told) in [
    ('changed', (Completer<String> c) => c.complete('changed'), 'changed'),
    ('refused', (Completer<String> c) => c.completeError(ApiError(409, {'error': 'That account is closed.'})), 'refused: That account is closed.'),
  ]) {
    testWidgets('put away while it confirms, then $what', (t) async {
      final gate = Completer<String>();
      final said = await ask(t, () => gate.future);
      await confirm(t);
      await t.binding.handlePopRoute();
      await settle(t);
      expect(find.text('Confirm it is you'), findsNothing);
      expect(said, isEmpty);
      end(gate);
      await settle(t);
      expect(said, [told]);
    });
  }

  testWidgets('a wrong code is said in the sheet; put away after it, nothing was changed', (t) async {
    final said = await ask(t, () async => throw ApiError(403, {'error': 'Wrong code.'}));
    await confirm(t);
    expect(find.text('Wrong code.'), findsOneWidget);
    await t.tap(find.text('Cancel'));
    await settle(t);
    expect(said, ['refused: Not confirmed: nothing was changed.']);
  });
}
