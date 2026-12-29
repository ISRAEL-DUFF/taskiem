// The open look where it once went wrong (the review, 24 December 2026): the
// green one sheet of light however its page came, and names, steps and
// figures whole on a narrow phone with larger text.

import 'dart:ui' as ui;

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/chat/approve.dart' show TkTextBox;
import 'package:taskiem/chat/chats.dart' show ChatsHead;
import 'package:taskiem/chat/order_decide.dart';
import 'package:taskiem/chat/shop.dart' show ShopBagBar;
import 'package:taskiem/chat/words.dart' show CardTone;
import 'package:taskiem/kit/forms.dart' show NairaGroups, groupNaira;
import 'package:taskiem/kit/look.dart';
import 'package:taskiem/kit/mobile.dart';
import 'package:taskiem/kit/open.dart';
import 'package:taskiem/kit/page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/look.dart';

import 'support.dart';

Future<List<int>> _pixels(WidgetTester t, List<Offset> at) async {
  late List<int> out;
  await t.runAsync(() async {
    final view = t.binding.renderViews.first;
    // ignore: invalid_use_of_protected_member
    final image = await (view.debugLayer! as OffsetLayer).toImage(view.paintBounds);
    final d = (await image.toByteData(format: ui.ImageByteFormat.rawRgba))!;
    out = [for (final o in at) d.getUint32((o.dy.toInt() * image.width + o.dx.toInt()) * 4)];
  });
  return out;
}

void _phone(WidgetTester t, double w, [double h = 1100]) {
  t.view.physicalSize = Size(w, h);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

/// [child] on the open look's ground, its text [scale] times as large.
Widget _on(Widget child, double scale) => TaskiemApp(
  key: UniqueKey(),
  home: Builder(
    builder: (x) => MediaQuery(
      data: MediaQuery.of(x).copyWith(textScaler: TextScaler.linear(scale)),
      child: TkOpen(
        child: Builder(builder: (x) => ColoredBox(color: TkLook.of(x).ground, child: Align(alignment: Alignment.topLeft, child: child))),
      ),
    ),
  ),
);

RenderParagraph _words(WidgetTester t, String words) =>
    t.renderObject<RenderParagraph>(find.descendant(of: find.text(words), matching: find.byType(RichText)));

/// Whether no word of a [Text] is broken over two lines.
bool _whole(WidgetTester t, String words) {
  final p = _words(t, words);
  return p.getMinIntrinsicWidth(double.infinity) <= p.size.width + 0.5;
}

void main() {
  setUpAll(loadFonts);

  testWidgets('the green is lit the same on a page that slid in, then scrolled', (t) async {
    _phone(t, 390, 760);
    Widget page() => TkOpen(child: TkPageScreen(title: 'Money', onRefresh: () async {}, hero: const SizedBox(height: 260), children: const [SizedBox(height: 1500)]));
    const at = [Offset(380, 4), Offset(300, 50), Offset(380, 50), Offset(380, 75), Offset(380, 150), Offset(20, 150)];
    await t.pumpWidget(TaskiemApp(key: UniqueKey(), home: page()));
    await t.pumpAndSettle();
    final home = await _pixels(t, at);

    late BuildContext under;
    await t.pumpWidget(TaskiemApp(key: UniqueKey(), home: Builder(builder: (x) {
      under = x;
      return const SizedBox.expand();
    })));
    await t.pumpAndSettle();
    tkPush<void>(under, page());
    await t.pumpAndSettle();
    expect(await _pixels(t, at), home);
    await t.drag(find.byType(SingleChildScrollView).first, const Offset(0, -30));
    await t.pumpAndSettle();
    expect(await _pixels(t, at), home);
  });

  testWidgets('a money row is two lines whatever its words; its amount, state and time are whole', (t) async {
    for (final w in [320.0, 340.0, 390.0]) {
      _phone(t, w);
      double? tall;
      for (final name in ['Total', 'Fee: Paid OGUNLEYE OLUWADAMILOLA ABIGAIL ₦3,000 (refund) · Opay ••5485']) {
        for (final (state, line) in [(null, 'Fee'), ('Failed', 'Refund · Paystack'), ('To match', 'A loan: From Mama Bisi for the shop · Paystack')]) {
          for (final when in ['Yesterday 21:26', '23 Dec 2025, 14:32']) {
            for (final amount in ['−₦10', '+₦25,000,000.50']) {
              await t.pumpWidget(_on(Padding(padding: const EdgeInsets.symmetric(horizontal: 16), child: TkMoneyRow(title: name, sub: '$when · $line', when: when, amount: amount, into: false, status: state, statusTone: CardTone.danger)), 1));
              await t.pumpAndSettle();
              final about = '$name, $state, $line, $when, $amount, $w wide';
              tall ??= t.getSize(find.byType(TkMoneyRow)).height;
              expect(t.getSize(find.byType(TkMoneyRow)).height, tall, reason: about);
              for (final whole in [amount, when]) {
                expect(_words(t, whole).didExceedMaxLines, isFalse, reason: '$whole: $about');
              }
              // No part of the grey line is cut while another could go.
              final grey = t.widgetList<RichText>(find.byType(RichText)).map((r) => r.text.toPlainText()).lastWhere((s) => s.contains(line.split(' · ').first));
              expect('${state == null ? '' : '$state · '}$line', startsWith(grey), reason: about);
              if (line == 'Refund · Paystack' && (w > 320 || when.startsWith('Y'))) expect(_words(t, grey).didExceedMaxLines, isFalse, reason: about);
            }
          }
        }
      }
    }
  });

  testWidgets('a list row of two lines is two whatever its words; with large text all of them are there', (t) async {
    const long = 'OGUNLEYE OLUWADAMILOLA ABIGAIL and Sons Trading Company';
    Widget row(String name, TkTwoLines two, double k, {String amount = '₦156,000'}) => _on(Padding(padding: const EdgeInsets.symmetric(horizontal: 16), child: TkListRow(title: name, letters: name, amount: amount, two: two)), k);
    for (final w in [320.0, 390.0]) {
      _phone(t, w);
      double? tall;
      for (final name in ['Ada', long]) {
        for (final two in const [
          TkTwoLines(line: 'Cash', end: '17 Nov 15:40'),
          TkTwoLines(state: 'Partly paid', tone: CardTone.warn, line: 'JSS 1A · Left the school · JSS1A/014', end: 'until 4 Dec'),
          TkTwoLines(rated: '4.8', line: 'Free · 3 today · Yaba, Ikeja, Surulere, Mushin, Oshodi', cut: true),
        ]) {
          final about = '$name, ${two.line}, $w wide';
          await t.pumpWidget(row(name, two, 1));
          await t.pumpAndSettle();
          tall ??= t.getSize(find.byType(TkListRow)).height;
          expect(t.getSize(find.byType(TkListRow)).height, tall, reason: about);
          expect(t.takeException(), isNull, reason: about);
          for (final whole in ['₦156,000', if (two.end.isNotEmpty) two.end, if (two.rated.isNotEmpty) two.rated]) {
            expect(_words(t, whole).didExceedMaxLines, isFalse, reason: '$whole: $about');
          }
          // A rider's areas all stay on the line, which ends in "…".
          if (two.cut) expect(find.text(two.line), findsOneWidget, reason: about);

          await t.pumpWidget(row(name, two, 1.5));
          await t.pumpAndSettle();
          expect(t.takeException(), isNull, reason: 'large: $about');
          expect(_words(t, name).didExceedMaxLines, isFalse, reason: 'large: $about');
          for (final part in [two.state, two.line, two.end, if (two.rated.isNotEmpty) 'Rated ${two.rated}']) {
            expect(find.textContaining(part), findsWidgets, reason: 'large, $part: $about');
          }
        }
      }
    }
  });

  testWidgets('with large text a name in a money row is whole beside its amount and date', (t) async {
    for (final w in [340.0, 390.0]) {
      _phone(t, w);
      for (final k in [1.3, 1.5]) {
        for (final name in ['OGUNLEYE OLUWADAMILOLA ABIGAIL', 'Oluwadamilola Adeyemi', 'Chukwuemeka Okonkwo']) {
          for (final when in ['Yesterday 14:32', '23 Dec 2025, 14:32']) {
            await t.pumpWidget(_on(Padding(padding: const EdgeInsets.symmetric(horizontal: 16), child: TkMoneyRow(title: name, sub: '$when · Transfer · TRF-1234', when: when, amount: '+₦500', into: true)), k));
            await t.pumpAndSettle();
            final about = '$name, $when, $w wide, text $k';
            expect(_words(t, name).didExceedMaxLines, isFalse, reason: about);
            expect(_whole(t, name), isTrue, reason: about);
            expect(find.textContaining(when), findsOneWidget, reason: about);
          }
        }
      }
    }
  });

  testWidgets('an order’s steps never break a word', (t) async {
    _phone(t, 340);
    for (final k in [1.0, 1.15, 1.3, 1.5, 2.0]) {
      await t.pumpWidget(_on(
        const Padding(
          padding: EdgeInsets.symmetric(horizontal: 20),
          child: TkSteps(steps: [
            (label: 'Ordered', when: '12:55', done: true),
            (label: 'Accepted', when: '12:58', done: true),
            (label: 'With rider', when: '', done: false),
            (label: 'Delivered', when: '', done: false),
          ]),
        ),
        k,
      ));
      await t.pumpAndSettle();
      for (final w in ['Ordered', 'Accepted', 'With rider', 'Delivered']) {
        expect(_whole(t, w), isTrue, reason: '$w, text $k');
      }
    }
  });

  testWidgets('several orders and what happened: long amounts under the words', (t) async {
    _phone(t, 340);
    const long = '₦1,234,567,890.50';
    await t.pumpWidget(_on(const Padding(padding: EdgeInsets.symmetric(horizontal: 16), child: TkRail(steps: [(title: 'Successful', line: '08:05', amount: long)])), 2));
    await t.pumpAndSettle();
    expect(t.takeException(), isNull);
    expect(_whole(t, 'Successful'), isTrue);

    late BuildContext at;
    await t.pumpWidget(_on(Builder(builder: (x) {
      at = x;
      return const SizedBox.expand();
    }), 1));
    t.platformDispatcher.textScaleFactorTestValue = 2;
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    final answer = askOrders(at, [
      for (final who in ['Chukwuemeka', 'Ngozi']) (who: who, items: '', kobo: 123456789050, mark: null, paid: false, reference: 'OR-1'),
    ]);
    await t.pumpAndSettle();
    expect(t.takeException(), isNull);
    expect(_whole(t, 'Chukwuemeka'), isTrue);
    await t.binding.handlePopRoute();
    await t.pumpAndSettle();
    expect(await answer, isFalse);
  });

  testWidgets('Decline says which order', (t) async {
    _phone(t, 390);
    late BuildContext at;
    await t.pumpWidget(_on(Builder(builder: (x) {
      at = x;
      return const SizedBox.expand();
    }), 1));
    askOrders(at, [(who: 'Ngozi', items: '2 × Parfait', kobo: 650000, mark: 'Paid', paid: true, reference: 'OR-5K2Q')], decline: true).ignore();
    await t.pumpAndSettle();
    expect(find.textContaining('OR-5K2Q', findRichText: true), findsOneWidget);
  });

  testWidgets('the title Chats is one word at any text size', (t) async {
    _phone(t, 340);
    await t.pumpWidget(_on(ChatsHead(name: 'Mama Ngozi Kitchen', onSearch: () {}, onMenu: (_) {}, onPrimary: () {}), 2));
    await t.pumpAndSettle();
    expect(_whole(t, 'Chats'), isTrue);
    expect(t.takeException(), isNull);
  });

  testWidgets('the bag bar’s total is never cut', (t) async {
    for (final (w, k) in [(360.0, 1.0), (340.0, 1.0), (360.0, 1.4), (340.0, 2.0)]) {
      _phone(t, w);
      await t.pumpWidget(_on(Padding(padding: const EdgeInsets.symmetric(horizontal: 20), child: ShopBagBar(count: 12, total: 125000000, onTap: () {})), k));
      await t.pumpAndSettle();
      expect(_words(t, '12 items · ₦1,250,000').didExceedMaxLines, isFalse);
      expect(t.takeException(), isNull);
    }
  });

  test('naira typed gets its thousands, the caret kept after the same digits', () {
    expect(groupNaira('45000'), '45,000');
    expect(groupNaira('1234567.5'), '1,234,567.5');
    expect(groupNaira('45k'), '45k');
    expect(groupNaira(''), '');
    TextEditingValue at(String s, int caret) => TextEditingValue(text: s, selection: TextSelection.collapsed(offset: caret));
    final f = NairaGroups();
    var v = f.formatEditUpdate(at('4,500', 5), at('4,5000', 6));
    expect((v.text, v.selection.end), ('45,000', 6));
    // A digit taken out of the middle.
    v = f.formatEditUpdate(at('45,000', 2), at('4,000', 1));
    expect((v.text, v.selection.end), ('4,000', 1));
    v = f.formatEditUpdate(at('1,234', 1), at('19,234', 2));
    expect((v.text, v.selection.end), ('19,234', 2));
  });

  testWidgets('an amount typed is whole at any size, billions on a narrow phone too', (t) async {
    _phone(t, 340);
    for (final scale in [1.0, 1.5, 2.0]) {
      final c = TextEditingController();
      addTearDown(c.dispose);
      await t.pumpWidget(_on(SizedBox(width: 300, child: TkTextBox(controller: c, money: true, prefix: '₦', figure: 44, bare: true)), scale));
      await t.enterText(find.byType(EditableText), '4500');
      await t.pump();
      final small = t.getSize(find.byType(TkTextBox)).height;
      await t.enterText(find.byType(EditableText), '2500000000');
      await t.pump();
      expect(c.text, '2,500,000,000');
      final box = t.renderObject<RenderEditable>(find.byElementPredicate((e) => e.renderObject is RenderEditable).first);
      expect(box.maxScrollExtent, 0, reason: 'at $scale: none of it out of sight');
      expect(t.getSize(find.byType(TkTextBox)).height, moreOrLessEquals(small, epsilon: 0.5), reason: 'the page does not move as it shrinks');
      expect(t.takeException(), isNull);
    }
  });

  testWidgets('a receipt’s amounts are never broken over two lines', (t) async {
    _phone(t, 340);
    for (final scale in [1.0, 1.5, 2.0]) {
      await t.pumpWidget(_on(const SizedBox(width: 300, child: TkReceiptLines([('Balance after', '₦2,500,000,000.50'), ('Label', 'Delivery')])), scale));
      expect(_whole(t, '₦2,500,000,000.50'), isTrue, reason: 'at $scale');
      expect(t.takeException(), isNull);
    }
  });

  test('a title is DM Sans; one with a letter it lacks is Inter whole', () {
    for (final s in ['Orders', 'Sade Fabrics', 'Ada’s Kitchen · 3', 'Send ₦5,000?', 'Café Olé']) {
      expect(tkOpenType(s, size: 22).fontFamily, 'DMSans', reason: s);
    }
    for (final s in ['Ṣadé', 'Bọ́láńlé', 'Ƙasimu', 'Ɗan Musa', 'Nwa\u0301']) {
      expect(tkOpenType(s, size: 22).fontFamily, 'Inter', reason: s);
    }
  });
}
