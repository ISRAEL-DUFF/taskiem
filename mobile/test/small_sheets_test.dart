// The small sheets opened from a chat (docs/spec/mobile-app-look.md, "The
// last pages"), at the size they open at: an answer, an invoice to a linked
// business, which account of a Smarto.

import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/groups.dart' show pickAction;
import 'package:taskiem/chat/menu_card.dart' show showActionAnswer;
import 'package:taskiem/chat/money_sheets.dart' show InvoiceAdd;
import 'package:taskiem/chat/saved_smart.dart' show pickSmartAccount;
import 'package:taskiem/kit/kit.dart' show TkSmallButton;
import 'package:taskiem/kit/open_money.dart' show showTkOpenSheet;
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/kit/sheet.dart' show TkSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  Future<void> open(WidgetTester t, void Function(BuildContext context, Auth auth) go) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final auth = Fixture('chats').auth();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => TkPageScreen(title: 'Taskiem', children: [TkSmallButton(label: 'Open', onPressed: () => go(context, auth))]),
        ),
      ),
    );
    await t.pumpAndSettle();
    await t.tap(find.text('Open'));
    await t.pumpAndSettle();
  }

  TaskiemMessage says(String text) => TaskiemMessage.fromJson({'id': 'm1', 'channel': 'app', 'created_at': '2026-11-12T09:00:00Z', 'inbound': false, 'kind': 'text', 'text': text});

  testWidgets('an answer: its amount on top, a row for each name', (t) async {
    var chat = 0;
    await open(t, (c, a) => unawaited(showActionAnswer(c, a, 'Who owes you', [says('2 customer(s) owe you ₦61,500:\n1. Tola: ₦55,000\n2. Bisi: ₦6,500')], onOpenChat: () => chat++)));
    expect(find.text('2 customers owe you'), findsOneWidget);
    expect(find.text('₦61,500'), findsOneWidget);
    expect(find.text('Tola'), findsOneWidget);
    expect(find.text('₦55,000'), findsOneWidget);
    await looks(t, 'action-answer');
    await t.tap(find.text('Open your Taskiem chat'));
    await t.pumpAndSettle();
    expect(chat, 1);
  });

  testWidgets('an answer in words, as it is', (t) async {
    await open(t, (c, a) => unawaited(showActionAnswer(c, a, 'Money today', [says('Nothing came in today.')])));
    expect(find.text('Nothing came in today.'), findsOneWidget);
    expect(find.text('Open your Taskiem chat'), findsNothing);
  });

  testWidgets('an invoice to a linked business', (t) async {
    await open(
      t,
      (c, a) => unawaited(
        showTkOpenSheet<void>(
          c,
          (_) => TkSheet(title: 'Invoice Bayo Rice Mills', fit: true, body: InvoiceAdd(auth: a, to: (name: 'Bayo Rice Mills', key: 'link:b2'), onCancel: () {}, onSaved: (_) {})),
        ),
      ),
    );
    await t.enterText(find.byType(EditableText).at(0), 'Catering for 50');
    await t.enterText(find.byType(EditableText).at(1), '45,000');
    await t.pump();
    await looks(t, 'invoice-them');
  });

  testWidgets('which account of a Smarto', (t) async {
    SavedPart? got;
    SavedPart part(String id, String label, String hint, {bool main = false}) =>
        SavedPart(id: id, kind: 'bank_account', name: 'mum-$id', label: label, hint: hint, main: main, title: 'Mum');
    await open(t, (c, a) async => got = await pickSmartAccount(c, name: 'mum', parts: [part('1', 'GTBank', '••6789', main: true), part('2', 'OPay', '••4567')], taken: '1'));
    expect(find.text('Which account for @mum?'), findsOneWidget);
    await looks(t, 'which-account');
    await t.tap(find.text('OPay'));
    await t.pumpAndSettle();
    expect(got?.id, '2');
  });

  testWidgets('a few actions, the one that removes in red; a choice among a few', (t) async {
    String? got;
    await open(t, (c, a) async => got = await pickAction(c, title: 'Delete this message?', note: 'Each person sees that it was deleted.', actions: const [('all', 'Delete for everyone', 'b-trash', true), ('me', 'Delete for me', 'b-x', false)]));
    await looks(t, 'pick-action');
    await t.tap(find.text('Delete for me'));
    await t.pumpAndSettle();
    expect(got, 'me');
  });
}
