// Large figures (docs/spec/mobile-app-look.md, "Large figures"): a money
// app shows billions. A summary's figure is short ("₦2.48bn") only when the
// whole one does not fit, and then every summary in its section is; a
// record's amount (a payment, an invoice) is never short and never cut:
// too long to sit beside its words, it goes under them, whole. Checked on a
// 340 px phone, at the usual text size and at the largest.

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/words.dart';
import 'package:taskiem/kit/mobile.dart';
import 'package:taskiem/kit/page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'support.dart';

const _billions = 1250340050050; // ₦12,503,400,500.50 in kobo

Future<void> _page(WidgetTester t, List<Widget> children, {double scale = 1}) async {
  t.view.physicalSize = const Size(340, 900);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(
    TaskiemApp(
      mode: TkMode.light,
      home: MediaQuery(
        data: MediaQueryData(size: const Size(340, 900), textScaler: TextScaler.linear(scale)),
        child: TkPageScreen(title: 'Money', children: children),
      ),
    ),
  );
  await t.pumpAndSettle();
}

/// Whether [words] are drawn whole: one Text, not cut with an ellipsis.
void _whole(WidgetTester t, String words) {
  final f = find.text(words);
  expect(f, findsOneWidget, reason: '$words shown');
  final p = t.renderObject<RenderParagraph>(f);
  expect(p.didExceedMaxLines, isFalse, reason: '$words not cut');
  expect(p.size.width, greaterThanOrEqualTo(p.getMaxIntrinsicWidth(double.infinity) - 0.5), reason: '$words not squeezed');
}

void main() {
  setUpAll(loadFonts);

  test('the short form: three figures, cut, never rounded up across a unit', () {
    expect(nairaShort(248000000000), '₦2.48bn');
    expect(nairaShort(122965949950), '₦1.22bn');
    expect(nairaShort(45000000000), '₦450m');
    expect(nairaShort(30012050000), '₦300m');
    expect(nairaShort(1245000000), '₦12.4m');
    expect(nairaShort(99960000), '₦999k', reason: 'never "₦1m"');
    expect(nairaShort(100000000), '₦1m');
    expect(nairaShort(45000), '₦450');
    expect(nairaShort(-248000000000), '-₦2.48bn');
  });

  for (final scale in [1.0, 2.0]) {
    testWidgets('at ${scale}x: a record whole, beside or under its words; summaries short together', (t) async {
      await _page(t, [
        TkSection(
          title: 'Each one',
          children: [
            TkListRow(title: 'Dangote Industries Plc', sub: 'Today 09:00 · Paystack', letters: 'DI', amountKobo: _billions),
            TkListRow(title: 'Bisi Stores', sub: 'Today 08:00', letters: 'BS', amountKobo: 1234500000),
          ],
        ),
        TkSection(
          title: 'In this period',
          children: [
            TkListRow(title: 'Invoices paid', icon: 'invoices', amountKobo: 198500000000, summary: true),
            TkListRow(title: 'Fees taken', icon: 'card', amountKobo: 3720000000, summary: true),
          ],
        ),
        TkSection(
          title: 'Small',
          children: [TkListRow(title: 'Diesel', icon: 'card', amountKobo: 345600, summary: true)],
        ),
      ], scale: scale);
      expect(t.takeException(), isNull, reason: 'nothing overflows');
      // Records: always whole, kobo too.
      _whole(t, '₦12,503,400,500.50');
      _whole(t, '₦12,345,000');
      // Summaries: one too long, so the section is short together.
      expect(find.text('₦1.98bn'), findsOneWidget);
      expect(find.text('₦37.2m'), findsOneWidget, reason: 'short with its section, though it would fit whole');
      // A section whose figures fit keeps them whole.
      _whole(t, '₦3,456');
    });
  }

  testWidgets('a record too long to sit beside its words goes under them', (t) async {
    await _page(t, [
      TkSection(children: [TkListRow(title: 'Nigerian National Petroleum Company Ltd', sub: 'Yesterday · Transfer', letters: 'NN', amountKobo: _billions)]),
    ]);
    final amount = t.getTopLeft(find.text('₦12,503,400,500.50'));
    final title = t.getTopLeft(find.text('Nigerian National Petroleum Company Ltd'));
    expect(amount.dy, greaterThan(title.dy + 10), reason: 'under the title');
    expect(amount.dx, closeTo(title.dx, 1), reason: 'in line with the words');
  });
}
