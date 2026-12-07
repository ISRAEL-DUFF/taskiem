// TkLoadMore quiet (P8, docs/spec/build-plan-mobile-cleanup.md): no
// button; the next page read only as the list's end comes near, once at a
// time, "Loading…" while it is; a screen reader still has the action.

import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/load_more.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

void main() {
  testWidgets('quiet: read as the end comes near, once at a time, Loading… while it is', (t) async {
    t.view.physicalSize = const Size(390, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    var asked = 0;
    var pages = 1;
    Completer<void>? reading;
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: StatefulBuilder(
          builder: (context, setState) => SingleChildScrollView(
            child: Column(
              children: [
                for (var i = 0; i < pages * 30; i++) SizedBox(height: 60, child: Text('Row $i')),
                if (pages < 3)
                  TkLoadMore(
                    label: 'Show more rows',
                    quiet: true,
                    onMore: () async {
                      asked++;
                      reading = Completer<void>();
                      await reading!.future;
                      setState(() => pages++);
                    },
                  ),
              ],
            ),
          ),
        ),
      ),
    );
    await t.pump();
    expect(asked, 0, reason: 'the end is far below: nothing read yet');
    expect(find.text('Show more rows'), findsNothing, reason: 'no button');
    expect(find.bySemanticsLabel('Show more rows'), findsOneWidget, reason: 'a screen reader still has it');

    await t.drag(find.byType(Scrollable), const Offset(0, -1500));
    await t.pump();
    expect(asked, 1);
    expect(find.text('Loading…'), findsOneWidget);
    await t.drag(find.byType(Scrollable), const Offset(0, -100));
    await t.pump();
    expect(asked, 1, reason: 'one page at a time');

    reading!.complete();
    await t.pumpAndSettle();
    expect(find.text('Row 59', skipOffstage: false), findsOneWidget);
    expect(find.text('Loading…'), findsNothing);
    expect(asked, 1, reason: 'the new end is far below again');
  });
}
