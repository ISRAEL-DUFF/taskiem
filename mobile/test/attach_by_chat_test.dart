// Attach's items by the kind of chat (the founder's demo, 10 December
// 2026), in its sheet from the bottom, four to a row (11 December 2026;
// docs/spec/mobile-app-look.md, "Attach's and Send's arcs"): Photo,
// Camera and Document (where the chat takes documents) first, then the
// chat's own, each as the person may use it and each opening what the app
// already has: with a linked business Order (their shop), Invoice them,
// Make an offer and Saved; with a person Send money and Saved; in the
// Taskiem chat Saved, Send money and Pay a bill; in a group and a chat
// with a business on You, Saved.

import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/composer.dart' show Composer;
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/money_sheets.dart' show InvoiceAdd;
import 'package:taskiem/chat/my_chat.dart' show MyChatData, MyChatScreen;
import 'package:taskiem/chat/order_sheet.dart' show OrderSheet;
import 'package:taskiem/chat/pay_sheet.dart' show PaySheet;
import 'package:taskiem/chat/people_chat.dart';
import 'package:taskiem/chat/shop.dart' show ShopScreen;
import 'package:taskiem/chat/taskiem.dart' show TaskiemData, TaskiemScreen;
import 'package:taskiem/chat/you_taskiem.dart' show YouTaskiemScreen;
import 'package:taskiem/chat/attach_tray.dart' show AttachTray;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'groups_test.dart' show groupApi, openGroup;
import 'guidelines.dart';
import 'my_chats_test.dart' show Api, answer, at, conversation;
import 'people_test.dart' show peopleChat;
import 'saved_picks_test.dart' show thing;
import 'support.dart';
import 'you_money_test.dart' show money;

http.Response _ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});

Map<String, dynamic> _field(String key, String label, String kind) => {'key': key, 'label': label, 'kind': kind};

/// The catalogue's Pay forms: by a saved person and by an account number.
Map<String, dynamic> _actions() => {
  'topics': [
    {
      'id': 'pay',
      'name': 'Pay',
      'icon': 'money',
      'color': 'lime',
      'actions': [
        {
          'id': 'pay.person', 'title': 'Pay someone', 'line': 'From your balance', 'icon': 'money', 'does': 'asks', 'opens': 'form', 'tool': 'pay', 'confirm': 'passkey',
          'fields': [_field('who', 'Who are you paying?', 'payee'), _field('amount', 'How much?', 'money')],
        },
        {
          'id': 'pay.account', 'title': 'Pay an account number', 'line': 'Any bank', 'icon': 'money', 'does': 'asks', 'opens': 'form', 'tool': 'pay', 'confirm': 'passkey',
          'fields': [_field('number', 'What is the account number?', 'account'), _field('bank', 'Which bank is it with?', 'bank'), _field('amount', 'How much?', 'money')],
        },
      ],
    },
  ],
};

/// The saved things "@" offers.
Map<String, dynamic> _saved() => {
  'saved': [thing('h1', 'mine', 'place', 'home', 'Home', '4 Allen Avenue', {'line': '4 Allen Avenue'})],
  'limit': 500,
};

/// [auth]'s person given [more] permissions (or only [only]).
void _may(Fixture f, Auth auth, {List<String> more = const [], List<String>? only, List<String> drop = const []}) {
  final j = jsonDecode(File('${f.dir}/${f.answers['/v1/me']!['file']}').readAsStringSync()) as Map<String, dynamic>;
  auth.me = Me.fromJson({
    ...j,
    'permissions': only ?? [for (final p in [...(j['permissions'] as List), ...more]) if (!drop.contains(p)) p],
  });
}

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 700));
  }

  void size(WidgetTester t, [double width = 390]) {
    t.view.physicalSize = Size(width, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
  }

  Future<void> openAttach(WidgetTester t) async {
    await t.tap(find.bySemanticsLabel('Attach'));
    await t.pump();
    await t.pump(const Duration(milliseconds: 900));
  }

  /// The sheet's items, in order.
  List<String> items(WidgetTester t) => [
    for (final e in find.descendant(of: find.byType(AttachTray), matching: find.byType(Text)).evaluate()) (e.widget as Text).data!,
  ];

  /// Closed by back, then the sheet gone.
  Future<void> closeByBack(WidgetTester t) async {
    await t.binding.handlePopRoute();
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel('Things to attach'), findsNothing);
  }

  /// Every item on the screen, apart: no disc or words over another's.
  Future<void> onScreenApart(WidgetTester t, List<String> words, double width) async {
    final discs = [for (final w in words) t.getRect(find.bySemanticsLabel(w))];
    final labels = [for (final w in words) t.getRect(find.text(w))];
    for (final (i, r) in discs.indexed) {
      expect(r.left, greaterThanOrEqualTo(0), reason: words[i]);
      expect(r.right, lessThanOrEqualTo(width), reason: words[i]);
      expect(r.width, greaterThanOrEqualTo(48), reason: words[i]);
    }
    for (var i = 0; i < words.length; i++) {
      for (var j = i + 1; j < words.length; j++) {
        expect(labels[i].overlaps(labels[j]), isFalse, reason: '${words[i]} and ${words[j]}: words apart');
      }
    }
    await expectPressable(t);
  }

  // --- a linked business ---

  /// Bayo Rice Mills, who sell to us ([sells]), the person with [more]
  /// permissions or [only] those.
  Future<void> business(WidgetTester t, {TkMode mode = TkMode.light, double width = 390, bool sells = true, List<String> more = const ['table.edit', 'storefront.manage', 'invoice.manage'], List<String>? only}) async {
    size(t, width);
    final f = Fixture('chat-bayo');
    final auth = f.auth(
      also: (req) async {
        if (req.url.path.endsWith('/items') && req.url.path.startsWith('/v1/link-chats/')) return _ok({...f.json(req.url.path), 'whose': sells ? 'theirs' : 'ours'});
        if (req.url.path == '/v1/me/saved') return _ok(_saved());
        if (req.url.path == '/v1/saved') return _ok({'saved': <Object>[], 'limit': 500});
        return null;
      },
    );
    _may(f, auth, more: more, only: only);
    final chats = ChatsData(auth, now: () => f.at)..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.name == 'Bayo Rice Mills');
    await t.pumpWidget(TaskiemApp(mode: mode, home: ConversationScreen(data: ConversationData(chats, conv, follow: false))));
    await settle(t);
  }

  testWidgets('a business that sells to us: Photo, Camera, Document, Order, Invoice them, Make an offer, Saved, four to a row', (t) async {
    await business(t);
    await openAttach(t);
    const all = ['Photo', 'Camera', 'Document', 'Order', 'Invoice them', 'Make an offer', 'Saved'];
    expect(items(t), all);
    expect(find.text('Tools'), findsNothing, reason: 'no Tools in the sheet');
    // Two rows: four, then three under them, each in its column.
    final r = [for (final w in all) t.getRect(find.bySemanticsLabel(w))];
    for (var i = 1; i < 4; i++) {
      expect(r[i].top, closeTo(r[0].top, 0.5), reason: all[i]);
    }
    for (var i = 4; i < 7; i++) {
      expect(r[i].top, greaterThan(r[0].bottom), reason: '${all[i]} on the second row');
      expect(r[i].center.dx, closeTo(r[i - 4].center.dx, 0.5), reason: '${all[i]} under ${all[i - 4]}');
    }
    await onScreenApart(t, all, 390);
  });

  testWidgets('a business: each of its own opens what the tools and the head open', (t) async {
    await business(t);
    await openAttach(t);
    await t.tap(find.text('Order'));
    await settle(t);
    expect(find.bySemanticsLabel('Things to attach'), findsNothing, reason: 'the sheet closed first');
    expect(find.byType(ShopScreen), findsOneWidget, reason: 'their shop');
    await t.binding.handlePopRoute();
    await settle(t);

    await openAttach(t);
    await t.tap(find.text('Invoice them'));
    await settle(t);
    expect(find.text('Invoice Bayo Rice Mills'), findsOneWidget);
    expect(t.widget<InvoiceAdd>(find.byType(InvoiceAdd)).to?.name, 'Bayo Rice Mills', reason: 'to them, filled in');
    await t.binding.handlePopRoute();
    await settle(t);

    await openAttach(t);
    await t.tap(find.text('Make an offer'));
    await settle(t);
    final sheet = t.widget<OrderSheet>(find.byType(OrderSheet));
    expect(sheet.start?.offer, isTrue);
    expect(sheet.business, 'Bayo Rice Mills');
    await t.binding.handlePopRoute();
    await settle(t);

    await openAttach(t);
    await t.tap(find.text('Saved'));
    await settle(t);
    final box = find.byType(EditableText).last;
    expect(t.widget<EditableText>(box).controller.text, '@', reason: 'as typing "@" does');
    expect(t.widget<EditableText>(box).focusNode.hasFocus, isTrue, reason: 'the caret after it');
    // The tools' picker floats over the thread, on its Saved chip.
    expect(find.bySemanticsLabel('Tag something'), findsOneWidget, reason: 'the picker on the saved things');
    expect(find.text('home'), findsOneWidget, reason: 'the saved things offered');
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('a business that does not sell to us, to one who may not invoice: Photo, Camera, Document, Saved', (t) async {
    await business(t, sells: false, only: const []);
    await openAttach(t);
    expect(items(t), ['Photo', 'Camera', 'Document', 'Saved']);
    await closeByBack(t);
  });

  testWidgets('a business: the keyboard goes first; a tap outside closes the sheet', (t) async {
    await business(t);
    await t.tap(find.byType(EditableText).last);
    await t.pump();
    expect(t.binding.testTextInput.isVisible, isTrue);
    await openAttach(t);
    expect(t.binding.testTextInput.isVisible, isFalse, reason: 'the keyboard closed first');
    await t.tapAt(const Offset(195, 100));
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel('Things to attach'), findsNothing, reason: 'closed by a tap outside');
    expect(t.binding.testTextInput.isVisible, isFalse);
  });

  // --- a person ---

  Future<Api> person(WidgetTester t, {TkMode mode = TkMode.light, double width = 390}) async {
    size(t, width);
    final api = money();
    api.routes['GET /v1/me/people/pc1'] = (_) => peopleChat();
    api.routes['GET /v1/me/people/pc1/messages'] = (_) => {'messages': <Object>[], 'more': false};
    api.routes['POST /v1/me/people/pc1/read'] = (_) => answer({}, 204);
    api.routes['GET /v1/me/chat/actions'] = (_) => _actions();
    api.routes['GET /v1/me/saved'] = (_) => _saved();
    await t.pumpWidget(TaskiemApp(mode: mode, home: PeopleChatScreen(data: PeopleChatData(api.auth(), 'pc1', follow: false, now: () => at))));
    await settle(t);
    return api;
  }

  testWidgets('a person: Photo, Camera, Document, Send money, Saved; Send money opens Pay someone from the wallet', (t) async {
    await person(t);
    await openAttach(t);
    expect(items(t), ['Photo', 'Camera', 'Document', 'Send money', 'Saved']);
    await onScreenApart(t, items(t), 390);
    await t.tap(find.text('Send money'));
    await settle(t);
    expect(t.widget<PaySheet>(find.byType(PaySheet)).action.id, 'pay.person', reason: 'a saved person: their chat cannot be paid by itself');
    await t.binding.handlePopRoute();
    await settle(t);

    await openAttach(t);
    await t.tap(find.text('Saved'));
    await settle(t);
    expect(t.widget<EditableText>(find.byType(EditableText).last).controller.text, '@');
    expect(find.text('@home'), findsWidgets);
    await t.pumpWidget(const SizedBox());
  });

  // --- the Taskiem chat ---

  Future<void> taskiem(WidgetTester t, {TkMode mode = TkMode.light, double width = 390, List<String> more = const ['money.pay', 'invoice.manage'], List<String> drop = const [], List<Object>? saved}) async {
    size(t, width);
    final f = Fixture('chat-taskiem');
    final auth = f.auth(
      also: (req) async => switch (req.url.path) {
        '/v1/chat/actions' when req.method == 'GET' => _ok(_actions()),
        '/v1/me/saved' when saved != null => _ok({'saved': saved, 'limit': 500}),
        _ => null,
      },
    );
    _may(f, auth, more: more, drop: drop);
    final chats = ChatsData(auth, now: () => f.at)..load();
    await t.pumpWidget(TaskiemApp(mode: mode, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await settle(t);
  }

  testWidgets('the Taskiem chat: Photo, Camera, Saved, Send money, Pay a bill; no Document', (t) async {
    await taskiem(t);
    await openAttach(t);
    expect(items(t), ['Photo', 'Camera', 'Saved', 'Send money', 'Pay a bill']);
    await onScreenApart(t, items(t), 390);

    await t.tap(find.text('Send money'));
    await settle(t);
    // The Wallet's Send's ways, to pick from.
    for (final w in ['Bank account', 'Saved person', 'Several people']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    await t.tap(find.text('Bank account'));
    await settle(t);
    expect(t.widget<PaySheet>(find.byType(PaySheet)).action.id, 'pay.account');
    await t.binding.handlePopRoute();
    await settle(t);

    await openAttach(t);
    await t.tap(find.text('Pay a bill'));
    await settle(t);
    // Airtime, data, electricity and TV: the kinds to buy, as the Wallet's Bills.
    expect(find.text('Airtime, data and bills'), findsOneWidget);
    for (final k in ['Airtime', 'Data', 'Electricity']) {
      expect(find.text(k), findsWidgets, reason: k);
    }
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('the Taskiem chat: a saved name picked, and the words after it, leave the picker shut', (t) async {
    await taskiem(t, saved: [thing('a1', 'mine', 'bank_account', 'ade', 'Ade', 'GTBank ••5432', {'bank_name': 'Guaranty Trust Bank'})]);
    final box = find.descendant(of: find.byType(Composer), matching: find.byType(EditableText)).last;
    final picker = find.bySemanticsLabel('Tag something');
    await t.enterText(box, 'send 20k to @ad');
    await settle(t);
    expect(picker, findsOneWidget);
    await t.tap(find.bySemanticsLabel(RegExp('^ade, ')));
    await settle(t);
    expect(t.widget<EditableText>(box).controller.text, 'send 20k to @ade ');
    expect(picker, findsNothing);
    for (final more in ['f', 'for', 'for groceries']) {
      await t.enterText(box, 'send 20k to @ade $more');
      await settle(t);
      expect(picker, findsNothing, reason: more);
    }
    // Emptied, the name is looked for again; typed whole by hand, the words
    // after it are not.
    await t.enterText(box, '');
    await settle(t);
    await t.enterText(box, '@ade');
    await settle(t);
    expect(picker, findsOneWidget);
    await t.enterText(box, '@ade for groceries');
    await settle(t);
    expect(picker, findsNothing);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('the Taskiem chat, for one who may not pay people: Photo, Camera, Saved', (t) async {
    await taskiem(t, more: const [], drop: const ['money.pay', 'invoice.manage']);
    await openAttach(t);
    expect(items(t), ['Photo', 'Camera', 'Saved']);
    await closeByBack(t);
  });

  testWidgets('the Taskiem chat on You: Send money and Pay a bill from the person\'s own wallet', (t) async {
    size(t);
    final api = money();
    api.routes['GET /v1/me/taskiem-chat'] = (_) => {'messages': <Object>[]};
    api.routes['GET /v1/me/chat/actions'] = (_) => _actions();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouTaskiemScreen(auth: api.auth(), follow: false, now: () => at)));
    await settle(t);
    await openAttach(t);
    expect(items(t), ['Photo', 'Camera', 'Saved', 'Send money', 'Pay a bill']);
    await t.tap(find.text('Send money'));
    await settle(t);
    expect(find.text('Several people'), findsNothing, reason: 'You pays one at a time');
    await t.tap(find.text('Saved person'));
    await settle(t);
    expect(t.widget<PaySheet>(find.byType(PaySheet)).action.id, 'pay.person');
    expect(api.calls.where((c) => c.url.path == '/v1/chat/actions'), isEmpty, reason: 'the person\'s own forms');
    await t.pumpWidget(const SizedBox());
  });

  // --- a group ---

  testWidgets('a group: Photo, Camera, Document and Saved', (t) async {
    size(t);
    final api = groupApi();
    api.routes['GET /v1/me/saved'] = (_) => _saved();
    await openGroup(t, api);
    await openAttach(t);
    expect(items(t), ['Photo', 'Camera', 'Document', 'Saved']);
    await t.tap(find.text('Saved'));
    await settle(t);
    expect(t.widget<EditableText>(find.byType(EditableText).last).controller.text, '@');
    await t.pumpWidget(const SizedBox());
  });

  // --- a business's chat on You (the customer's) ---

  Future<void> customer(WidgetTester t, {TkMode mode = TkMode.light, double width = 390}) async {
    size(t, width);
    final api = conversation();
    api.routes['GET /v1/me/saved'] = (_) => _saved();
    await t.pumpWidget(TaskiemApp(mode: mode, home: MyChatScreen(data: MyChatData(api.auth(), 'c1', follow: false, now: () => at))));
    await settle(t);
  }

  testWidgets('a business\'s chat on You: Photo, Camera, Document and Saved', (t) async {
    await customer(t);
    await openAttach(t);
    expect(items(t), ['Photo', 'Camera', 'Document', 'Saved']);
    await onScreenApart(t, items(t), 390);
    await t.tap(find.text('Saved'));
    await settle(t);
    expect(find.bySemanticsLabel('Things to attach'), findsNothing);
    expect(t.widget<EditableText>(find.byType(EditableText).last).controller.text, '@');
    await t.pumpWidget(const SizedBox());
  });

  // --- twice the text ---

  for (final width in [360.0, 390.0]) {
    testWidgets('twice the text, $width wide: every chat\'s items whole, on the screen, apart', (t) async {
      t.platformDispatcher.textScaleFactorTestValue = 2;
      addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
      await business(t, width: width);
      await openAttach(t);
      expect(items(t), ['Photo', 'Camera', 'Document', 'Order', 'Invoice them', 'Make an offer', 'Saved']);
      await onScreenApart(t, items(t), width);
      expect(t.takeException(), isNull);
      await t.pumpWidget(const SizedBox());
      await taskiem(t, width: width);
      await openAttach(t);
      await onScreenApart(t, items(t), width);
      expect(t.takeException(), isNull);
      await t.pumpWidget(const SizedBox());
      await person(t, width: width);
      await openAttach(t);
      await onScreenApart(t, items(t), width);
      expect(t.takeException(), isNull);
      await t.pumpWidget(const SizedBox());
      await t.pump(const Duration(seconds: 7));
    });
  }

  // --- the pictures ---

  testWidgets('pictures: Attach open in each kind of chat, light and dark, 360 and 390 wide', (t) async {
    for (final mode in TkMode.values) {
      for (final width in [360.0, 390.0]) {
        final m = '${mode.name}-${width.toInt()}';
        await business(t, mode: mode, width: width);
        await openAttach(t);
        await onScreenApart(t, items(t), width);
        await snap(t, 'attach-business-$m');
        await t.pumpWidget(const SizedBox());
        await business(t, mode: mode, width: width, sells: false);
        await openAttach(t);
        await snap(t, 'attach-business-customer-$m');
        await t.pumpWidget(const SizedBox());
        await person(t, mode: mode, width: width);
        await openAttach(t);
        await onScreenApart(t, items(t), width);
        await snap(t, 'attach-person-$m');
        await t.pumpWidget(const SizedBox());
        await taskiem(t, mode: mode, width: width);
        await openAttach(t);
        await onScreenApart(t, items(t), width);
        await snap(t, 'attach-taskiem-$m');
        await t.pumpWidget(const SizedBox());
        size(t, width);
        final g = groupApi();
        g.routes['GET /v1/me/saved'] = (_) => _saved();
        await openGroup(t, g, mode: mode);
        await openAttach(t);
        await onScreenApart(t, items(t), width);
        await snap(t, 'attach-group-$m');
        await t.pumpWidget(const SizedBox());
        await customer(t, mode: mode, width: width);
        await openAttach(t);
        await onScreenApart(t, items(t), width);
        await snap(t, 'attach-you-business-$m');
        await t.pumpWidget(const SizedBox());
        await t.pump(const Duration(seconds: 7));
      }
    }
  });
}
