// A slip of paper that comes up over the chat (lib/kit/paper_sheet.dart), on
// a small phone, and its questions to a screen reader.

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/paper_sheet.dart';
import 'package:taskiem/kit/slip.dart';
import 'package:taskiem/kit/kit.dart' show TkPress;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'support.dart';

void main() {
  setUpAll(loadFonts);

  Widget sheet(List<Widget> children, {double keys = 0}) => TaskiemApp(
    mode: TkMode.light,
    home: Padding(
      padding: EdgeInsets.only(bottom: keys),
      child: TkPaperSheet(
      title: 'Record an expense',
      over: '/expense',
      strips: [
        for (final s in ['Record it', 'Not now']) SizedBox(height: 56, child: Text(s)),
      ],
      children: children,
      ),
    ),
  );

  testWidgets('large text on a small phone with the keyboard up: the last box can still be reached', (t) async {
    t.view.physicalSize = const Size(320, 568);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    t.platformDispatcher.textScaleFactorTestValue = 2;
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    final boxes = [
      for (final l in ['What for', 'How much', 'Paid from'])
        TkSlipField(
          label: l,
          child: SizedBox(height: 48, child: Text('$l here')),
        ),
    ];
    await t.pumpWidget(sheet(boxes, keys: 260));
    await t.pumpAndSettle();
    expect(t.takeException(), isNull);
    await t.ensureVisible(find.text('Paid from here'));
    await t.pumpAndSettle();
    final box = t.getRect(find.text('Paid from here'));
    expect(box.top, greaterThanOrEqualTo(0));
    expect(box.bottom, lessThanOrEqualTo(568 - 260));
    // The keyboard gone, text its usual size: the head and the strips stay.
    t.platformDispatcher.textScaleFactorTestValue = 1;
    await t.pumpWidget(sheet(boxes));
    await t.pumpAndSettle();
    expect(t.getRect(find.text('Record it')).bottom, lessThanOrEqualTo(568));
    expect(t.takeException(), isNull);
  });

  testWidgets('choices under a question are each their own to a screen reader', (t) async {
    final picked = <String>[];
    await t.pumpWidget(
      sheet([
        TkSlipField(
          label: 'Paid from',
          lined: false,
          child: Row(
            children: [
              for (final c in ['Cash', 'Bank'])
                Semantics(
                  button: true,
                  child: TkPress(onTap: () => picked.add(c), child: Text(c)),
                ),
            ],
          ),
        ),
      ]),
    );
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Bank'));
    expect(find.bySemanticsLabel('Cash'), findsOneWidget);
    expect(picked, ['Bank']);
  });
}
