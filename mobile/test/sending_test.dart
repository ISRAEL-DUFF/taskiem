// A sheet that sends (TkSending, kit/open_money.dart), put away or covered
// before it is done: what came of it still reaches the page under it.

import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/forms.dart' show FormProblem;
import 'package:taskiem/kit/open_money.dart';
import 'package:taskiem/kit/page.dart';
import 'package:taskiem/kit/sheet.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

class _Sheet extends StatefulWidget {
  const _Sheet(this.held);
  final Future<String> held;
  @override
  State<_Sheet> createState() => _SheetState();
}

class _SheetState extends State<_Sheet> with TkSending {
  @override
  Widget build(BuildContext context) => TkSheet(title: 'Pay', fit: true, body: Column(mainAxisSize: MainAxisSize.min, children: [Text(error ?? 'none wrong'), TkCta(label: 'Record', waits: false, onTap: busy ? null : () => sending(() => widget.held))]));
}

void main() {
  Future<(BuildContext, List<String?>)> open(WidgetTester t, Future<String> held) async {
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TkPageScreen(title: 'Order', children: const [Text('the page')])));
    final page = t.element(find.text('the page'));
    final got = <String?>[];
    unawaited(showTkOpenSheet<String>(page, (_) => _Sheet(held)).then(got.add));
    await t.pumpAndSettle();
    await t.tap(find.text('Record'));
    await t.pump();
    return (page, got);
  }

  testWidgets('put away while sending: the page is told once it is done', (t) async {
    final held = Completer<String>();
    final (page, got) = await open(t, held.future);
    Navigator.of(page).pop();
    await t.pumpAndSettle();
    expect(got, isEmpty, reason: 'not known yet');
    held.complete('recorded');
    await t.pumpAndSettle();
    expect(got, ['recorded']);
    expect(find.text('the page'), findsOneWidget, reason: 'the page stays');
  });

  testWidgets('put away while sending, and refused: said', (t) async {
    final held = Completer<String>();
    final (page, got) = await open(t, held.future);
    Navigator.of(page).pop();
    await t.pump(const Duration(milliseconds: 50)); // still on its way down
    held.completeError(FormProblem('More than is owed.'));
    await t.pump();
    await t.pump(const Duration(seconds: 1));
    expect(got, [null]);
    expect(find.text('More than is owed.'), findsOneWidget);
    await t.pump(const Duration(seconds: 8));
    await t.pumpAndSettle();
  });

  testWidgets('refused while it is up: said in it; put away after, nothing more', (t) async {
    final held = Completer<String>();
    final (page, got) = await open(t, held.future);
    held.completeError(FormProblem('More than is owed.'));
    await t.pumpAndSettle();
    expect(find.text('More than is owed.'), findsOneWidget);
    Navigator.of(page).pop();
    await t.pumpAndSettle();
    expect(got, [null]);
    expect(find.text('More than is owed.'), findsNothing);
  });

  testWidgets('covered by another when it is done: it goes, the other stays', (t) async {
    final held = Completer<String>();
    final (page, got) = await open(t, held.future);
    unawaited(showTkOpenSheet<void>(page, (_) => TkSheet(title: 'Pick', fit: true, body: const Text('the picker'))));
    await t.pumpAndSettle();
    held.complete('recorded');
    await t.pumpAndSettle();
    expect(got, ['recorded']);
    expect(find.text('the picker'), findsOneWidget);
    Navigator.of(page).pop();
    await t.pumpAndSettle();
    expect(find.text('Record'), findsNothing);
    expect(find.text('the page'), findsOneWidget);
  });
}
