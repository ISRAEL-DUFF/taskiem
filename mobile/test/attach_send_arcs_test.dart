// A chat's Attach opens a tray under the message box, where the keyboard
// sits (the founder, 26 December 2026; docs/spec/mobile-app-look.md,
// "Attach's and Send's arcs"): Photo, Camera, Document (where the chat takes
// documents) and the chat's own (attach_by_chat_test.dart) as white squares
// four to a row, each in its colour, the chat still in view.
// The Wallet's Send opens a sheet as Bills' (the founder, 11 December
// 2026: Bank account, Saved person, Several people, each with its line).
// Each item does what it did before.

import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' show Tristate;

import 'package:flutter/rendering.dart' show RenderParagraph;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/attach_tray.dart' show AttachTray;
import 'package:taskiem/chat/attachments.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/composer.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/pay_many.dart' show PayManySheet;
import 'package:taskiem/chat/pay_sheet.dart' show PaySheet;
import 'package:taskiem/chat/taskiem.dart' show TaskiemData, TaskiemScreen;
import 'package:taskiem/chat/wallet_page.dart';
import 'package:taskiem/chat/you_wallet.dart' show YouWalletPage;
import 'package:taskiem/kit/icon.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'my_chats_test.dart' show at;
import 'support.dart';
import 'you_money_test.dart' show money;

const _link = '828e255f-dc0f-4dd3-bb19-0ba2764778d3';

/// The phone's gallery, files and camera, standing in.
class _Pickers extends Pickers {
  _Pickers(this.photoBytes);
  final Uint8List photoBytes;
  final asked = <String>[];
  @override
  Future<PickedFile?> photo({double? side}) async {
    asked.add('photo');
    return PickedFile(bytes: photoBytes, name: 'tomatoes.jpg', type: 'image/jpeg');
  }

  @override
  Future<PickedFile?> camera({double? side}) async {
    asked.add('camera');
    return PickedFile(bytes: photoBytes, name: 'shot.jpg', type: 'image/jpeg');
  }

  @override
  Future<PickedFile?> document() async {
    asked.add('document');
    return PickedFile(bytes: Uint8List.fromList(utf8.encode('%PDF-1.4 x')), name: 'List.pdf', type: 'application/pdf');
  }
}

Map<String, dynamic> _field(String key, String label, String kind) => {'key': key, 'label': label, 'kind': kind};

const _person = {
  'id': 'pay.person',
  'title': 'Pay someone',
  'line': 'From your balance',
  'icon': 'money',
  'does': 'asks',
  'opens': 'form',
  'tool': 'pay',
  'confirm': 'passkey',
};

const _account = {
  'id': 'pay.account',
  'title': 'Pay an account number',
  'line': 'Any bank: its name is checked first',
  'icon': 'money',
  'does': 'asks',
  'opens': 'form',
  'tool': 'pay',
  'confirm': 'passkey',
};

/// The catalogue's Pay forms: by a saved person, by an account number.
Map<String, dynamic> _actions({bool person = true, bool account = true}) => {
  'topics': [
    {
      'id': 'pay',
      'name': 'Pay',
      'icon': 'money',
      'color': 'lime',
      'actions': [
        if (person) {..._person, 'fields': [_field('who', 'Who are you paying?', 'payee'), _field('amount', 'How much?', 'money')]},
        if (account)
          {
            ..._account,
            'fields': [_field('number', 'What is the account number?', 'account'), _field('bank', 'Which bank is it with?', 'bank'), _field('amount', 'How much?', 'money')],
          },
      ],
    },
  ],
};

const _send = ['Bank account', 'Saved person', 'Several people'];

/// Attach in a business's chat (its own after the three: Invoice them,
/// Saved).
const _attach = ['Photo', 'Camera', 'Document', 'Invoice them', 'Saved'];

void main() {
  setUpAll(loadFonts);
  setUp(forgetWalletHidden);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 700));
  }

  void size(WidgetTester t, double width, [double height = 760]) {
    t.view.physicalSize = Size(width, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
  }

  /// Whether the button [label] says it is open (the clip, not the sheet
  /// named as it).
  bool expanded(WidgetTester t, String label) =>
      t.getSemantics(find.byWidgetPredicate((w) => w is Semantics && w.properties.button == true && w.properties.label == label)).flagsCollection.isExpanded == Tristate.isTrue;

  // --- Attach ---

  /// A business's chat (documents allowed), with the pickers standing in.
  Future<_Pickers> business(WidgetTester t, {TkMode mode = TkMode.light, double width = 390}) async {
    size(t, width);
    final f = Fixture('chat-files');
    final chats = ChatsData(f.auth(also: (req) async => req.method == 'POST' ? http.Response('{}', 200) : null), now: () => f.at)..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == _link);
    final pickers = _Pickers(File('test/parity/fixtures/chat-files/025.img').readAsBytesSync());
    await t.pumpWidget(TaskiemApp(mode: mode, home: ConversationScreen(data: ConversationData(chats, conv, follow: false), pickers: pickers)));
    await settle(t);
    return pickers;
  }

  /// The Taskiem chat: photos and voice notes only.
  Future<void> taskiem(WidgetTester t, {TkMode mode = TkMode.light, double width = 390}) async {
    size(t, width);
    final f = Fixture('chat-taskiem');
    final chats = ChatsData(f.auth(), now: () => f.at)..load();
    await t.pumpWidget(TaskiemApp(mode: mode, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await settle(t);
  }

  Future<void> openAttach(WidgetTester t) async {
    await t.tap(find.bySemanticsLabel('Attach'));
    await t.pump();
    await t.pump(const Duration(milliseconds: 700));
  }

  /// The sheet's buttons, in order.
  List<String> items(WidgetTester t) => [
    for (final e in find.descendant(of: find.byType(AttachTray), matching: find.byType(Text)).evaluate()) (e.widget as Text).data!,
  ];

  testWidgets('Attach: a tap opens it under the box, the chat still in view, four to a row, no title', (t) async {
    await business(t);
    expect(expanded(t, 'Attach'), isFalse);
    final box = t.getRect(find.byType(EditableText));
    await openAttach(t);
    expect(expanded(t, 'Attach'), isTrue);
    expect(find.bySemanticsLabel('Things to attach'), findsOneWidget);
    expect(items(t), _attach, reason: 'only the buttons\' words: no title');
    expect(find.text('Close'), findsNothing);
    expect(t.getRect(find.byType(EditableText)).top, lessThan(box.top - 100), reason: 'the box moved up over it');
    final rects = [for (final w in _attach) t.getRect(find.bySemanticsLabel(w))];
    for (final (i, r) in rects.indexed) {
      final w = _attach[i];
      expect(t.getSemantics(find.bySemanticsLabel(w)).flagsCollection.isButton, isTrue, reason: w);
      expect(r.width, greaterThanOrEqualTo(48), reason: w);
      expect(r.height, greaterThanOrEqualTo(48), reason: w);
      expect(r.left, greaterThanOrEqualTo(0), reason: w);
      expect(r.right, lessThanOrEqualTo(390), reason: w);
      expect(r.top, greaterThan(t.getRect(find.byType(EditableText)).bottom), reason: '$w under the message box');
    }
    // Four to a row, left to right; the fifth starts the next row.
    for (var i = 1; i < 4; i++) {
      expect(rects[i].top, closeTo(rects[0].top, 0.5), reason: _attach[i]);
      expect(rects[i].center.dx, greaterThan(rects[i - 1].center.dx));
    }
    expect(rects[4].top, greaterThan(rects[0].bottom), reason: 'Saved on the second row');
    expect(rects[4].center.dx, closeTo(rects[0].center.dx, 0.5));
    // Each in its colour, from the theme.
    final colours = [for (final e in find.descendant(of: find.byType(AttachTray), matching: find.byType(TkIcon)).evaluate()) (e.widget as TkIcon).color];
    expect(colours.toSet(), hasLength(_attach.length), reason: 'a colour for each kind');
    await expectPressable(t);
    await looks(t, 'chat-attach-sheet');
  });

  testWidgets('Attach: each closes it and picks as before', (t) async {
    final pickers = await business(t);
    await openAttach(t);
    await t.tap(find.text('Photo'));
    await settle(t);
    expect(find.bySemanticsLabel('Things to attach'), findsNothing);
    expect(find.text('Photo: tomatoes.jpg · 13 KB'), findsOneWidget);
    await t.tap(find.text('Remove'));
    await settle(t);

    await openAttach(t);
    await t.tap(find.text('Document'));
    await settle(t);
    expect(find.bySemanticsLabel('Things to attach'), findsNothing);
    expect(find.text('List.pdf'), findsOneWidget);
    await t.tap(find.text('Remove'));
    await settle(t);

    await openAttach(t);
    await t.tap(find.text('Camera'));
    await settle(t);
    expect(find.text('Photo: shot.jpg · 13 KB'), findsOneWidget);
    expect(pickers.asked, ['photo', 'document', 'camera']);
    expect(expanded(t, 'Attach'), isFalse);
  });

  testWidgets('Attach: a tap on the chat, back, the clip again and a pull down close it', (t) async {
    await business(t);
    await openAttach(t);
    await t.tapAt(const Offset(40, 120));
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel('Things to attach'), findsNothing, reason: 'closed by a tap on the chat');
    expect(expanded(t, 'Attach'), isFalse);

    await openAttach(t);
    await t.binding.handlePopRoute();
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel('Things to attach'), findsNothing, reason: 'closed by back');
    expect(find.byType(ConversationScreen), findsOneWidget, reason: 'the chat stays');

    await openAttach(t);
    await t.tap(find.bySemanticsLabel('Attach'));
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel('Things to attach'), findsNothing, reason: 'closed by the clip');

    await openAttach(t);
    // Anywhere on it, thrown down.
    final top = t.getRect(find.bySemanticsLabel('Photo')).top;
    await t.flingFrom(Offset(195, top - 6), const Offset(0, 300), 1500);
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel('Things to attach'), findsNothing, reason: 'closed by a swipe down');
    expect(find.byType(ConversationScreen), findsOneWidget);
  });

  testWidgets('Attach: the keyboard goes first, and does not come back when the sheet closes', (t) async {
    await business(t);
    await t.tap(find.byType(EditableText));
    await t.pump();
    expect(t.binding.testTextInput.isVisible, isTrue);
    await openAttach(t);
    expect(t.binding.testTextInput.isVisible, isFalse, reason: 'the keyboard closed for the sheet');
    await t.binding.handlePopRoute();
    await t.pumpAndSettle();
    expect(t.binding.testTextInput.isVisible, isFalse);
  });

  testWidgets('Attach: the box pressed brings the keyboard in its place; the tools button, the tools', (t) async {
    await business(t);
    await openAttach(t);
    await t.tap(find.byType(EditableText));
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel('Things to attach'), findsNothing);
    expect(t.binding.testTextInput.isVisible, isTrue, reason: 'the keyboard in its place');
    await openAttach(t);
    await t.tap(find.bySemanticsLabel('Open tools'));
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel('Things to attach'), findsNothing);
    expect(find.bySemanticsLabel('Close tools'), findsOneWidget, reason: 'the tools in its place');
  });

  testWidgets('Attach in the Taskiem chat: Photo and Camera, no Document', (t) async {
    await taskiem(t);
    await openAttach(t);
    // Its own after them (Saved here, for one who may not pay people).
    expect(items(t), ['Photo', 'Camera', 'Saved']);
    expect(find.text('Pay a bill'), findsNothing, reason: 'paying bills is paying');
    await looks(t, 'taskiem-attach-sheet');
  });

  testWidgets('Attach with less motion: the buttons there at once', (t) async {
    t.platformDispatcher.accessibilityFeaturesTestValue = const FakeAccessibilityFeatures(disableAnimations: true);
    addTearDown(t.platformDispatcher.clearAccessibilityFeaturesTestValue);
    await business(t);
    await t.tap(find.bySemanticsLabel('Attach'));
    await t.pump();
    await t.pump(const Duration(milliseconds: 16));
    final at = {for (final w in _attach) w: t.getRect(find.bySemanticsLabel(w))};
    await t.pumpAndSettle();
    for (final w in at.keys) {
      expect(t.getRect(find.bySemanticsLabel(w)), at[w], reason: 'already in its place: $w');
    }
  });

  for (final width in [360.0, 390.0]) {
    testWidgets('Attach on a phone $width wide at twice the text: on the screen, every word whole', (t) async {
      t.platformDispatcher.textScaleFactorTestValue = 2;
      addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
      await business(t, width: width);
      await openAttach(t);
      final words = [for (final w in _attach) t.getRect(find.text(w))];
      for (final r in words) {
        expect(r.left, greaterThanOrEqualTo(0));
        expect(r.right, lessThanOrEqualTo(width));
      }
      for (var i = 1; i < words.length; i++) {
        expect(words[i].overlaps(words[i - 1]), isFalse, reason: 'the words do not run into each other');
      }
      // No word broken across lines: each word's line as wide as the word.
      for (final w in _attach) {
        final p = t.renderObject<RenderParagraph>(find.text(w));
        final lines = p.getBoxesForSelection(TextSelection(baseOffset: 0, extentOffset: w.length)).map((b) => b.top).toSet();
        expect(lines.length, lessThanOrEqualTo(w.split(' ').length), reason: '$w: at most a line a word');
      }
      expect(t.takeException(), isNull);
      await expectPressable(t);
      await snap(t, 'attach-sheet-large-${width.toInt()}');
    });
  }

  // --- Send ---

  /// The Wallet tab, its person an owner who may pay ([pay]), the
  /// catalogue's forms as given.
  Future<void> wallet(WidgetTester t, {TkMode mode = TkMode.light, double width = 390, bool pay = true, bool person = true, bool account = true}) async {
    size(t, width, 844);
    http.Response ok(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});
    final f = Fixture('chats');
    final auth = f.auth(
      also: (req) async => req.method != 'GET'
          ? null
          : switch (req.url.path) {
              '/v1/chat/actions' => ok(_actions(person: person, account: account)),
              '/v1/settings/receive-money' => ok({
                'available': true,
                'plan': true,
                'on': true,
                'default_owner_type': 'client_end_business',
                'two_approvers_above_kobo': 0,
                'account': {'account_number': '9900000001', 'bank_name': 'Wema Bank', 'account_name': 'Ada’s Kitchen'},
              }),
              '/v1/receive-money/balance' => ok({'available_kobo': 12534050, 'ledger_kobo': 12534050, 'currency': 'NGN', 'at': '2026-11-25T08:58:00Z'}),
              '/v1/money/entries' => ok({
                'entries': <Object>[],
                'totals': {'count': 0, 'in_settled_kobo': 0, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 0, 'other_currencies': 0},
                'channels': <String>[],
              }),
              _ => null,
            },
    );
    if (pay) {
      final j = jsonDecode(File('${f.dir}/${f.answers['/v1/me']!['file']}').readAsStringSync()) as Map<String, dynamic>;
      auth.me = Me.fromJson({
        ...j,
        'roles': ['owner'],
        'permissions': [...(j['permissions'] as List), 'money.pay'],
      });
    }
    await t.pumpWidget(TaskiemApp(mode: mode, home: WalletPage(auth: auth, now: () => DateTime.utc(2026, 11, 25, 9), tab: true)));
    await settle(t);
  }

  Future<void> openSend(WidgetTester t) async {
    await t.tap(find.bySemanticsLabel('Send money'));
    await settle(t);
  }

  testWidgets('Send: a tap opens a sheet of three ways, as Bills\' kinds, each with its line', (t) async {
    await wallet(t);
    await openSend(t);
    expect(find.text('Send money'), findsOneWidget, reason: 'the sheet\'s title');
    for (final (w, line) in [('Bank account', 'To any bank account number'), ('Saved person', 'Someone you saved or paid before'), ('Several people', 'One payment to a list of people')]) {
      expect(find.text(w), findsOneWidget, reason: w);
      expect(find.text(line), findsOneWidget, reason: line);
    }
    expect(find.text('Taskiem user'), findsNothing);
    await expectPressable(t);
    await looks(t, 'wallet-send-sheet');
  });

  testWidgets('Send: each way opens its form; back closes the sheet', (t) async {
    await wallet(t);
    for (final (w, id) in [('Bank account', 'pay.account'), ('Saved person', 'pay.person')]) {
      await openSend(t);
      await t.tap(find.text(w));
      await settle(t);
      expect(t.widget<PaySheet>(find.byType(PaySheet)).action.id, id, reason: w);
      await t.binding.handlePopRoute();
      await settle(t);
      expect(find.byType(PaySheet), findsNothing);
    }
    await openSend(t);
    await t.tap(find.text('Several people'));
    await settle(t);
    expect(find.byType(PayManySheet), findsOneWidget);
    await t.binding.handlePopRoute();
    await settle(t);

    await openSend(t);
    await t.binding.handlePopRoute();
    await t.pumpAndSettle();
    expect(find.text('Several people'), findsNothing, reason: 'closed by back');
    expect(find.byType(WalletPage), findsOneWidget);
  });

  testWidgets('Send: only what the catalogue offers; none says it is not set up', (t) async {
    await wallet(t, account: false);
    await openSend(t);
    expect(find.text('Bank account'), findsNothing);
    expect(find.text('Saved person'), findsOneWidget);
    expect(find.text('Several people'), findsOneWidget);
    await t.binding.handlePopRoute();
    await t.pumpAndSettle();

    await wallet(t, account: false, person: false);
    await openSend(t);
    expect(find.text('Several people'), findsNothing);
    expect(find.text('Sending money is not set up for you. Ask an owner.'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('Send: one who may not pay people cannot open it', (t) async {
    await wallet(t, pay: false);
    expect(find.bySemanticsLabel('Send money: only for those who may pay people'), findsOneWidget);
    await t.tap(find.text('Send'), warnIfMissed: false);
    await settle(t);
    expect(find.text('Bank account'), findsNothing);
    expect(find.byType(PaySheet), findsNothing);
  });

  testWidgets('Send at twice the text on a small phone: nothing cut, all pressable', (t) async {
    t.platformDispatcher.textScaleFactorTestValue = 2;
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    await wallet(t, width: 360);
    await openSend(t);
    for (final w in _send) {
      final r = t.getRect(find.text(w));
      expect(r.left, greaterThanOrEqualTo(0));
      expect(r.right, lessThanOrEqualTo(360));
    }
    expect(t.takeException(), isNull);
    await expectPressable(t);
    await snap(t, 'send-sheet-large-360');
  });

  // You's wallet: its own Send, the same sheet with what You may use (one
  // person at a time: never Several people).
  testWidgets('You: both forms in the sheet, no Several people; one form opens at once', (t) async {
    size(t, 390, 844);
    var api = money();
    api.routes['GET /v1/me/chat/actions'] = (_) => _actions();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouWalletPage(auth: api.auth(), now: () => at)));
    await settle(t);
    await openSend(t);
    expect(find.text('Bank account'), findsOneWidget);
    expect(find.text('Saved person'), findsOneWidget);
    expect(find.text('Several people'), findsNothing);
    await snap(t, 'you-send-sheet');
    await t.tap(find.text('Bank account'));
    await settle(t);
    expect(t.widget<PaySheet>(find.byType(PaySheet)).action.id, 'pay.account');

    api = money();
    api.routes['GET /v1/me/chat/actions'] = (_) => _actions(person: false);
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouWalletPage(auth: api.auth(), now: () => at)));
    await settle(t);
    await openSend(t);
    expect(find.text('Bank account'), findsNothing, reason: 'no sheet of one');
    expect(t.widget<PaySheet>(find.byType(PaySheet)).action.id, 'pay.account', reason: 'its form at once');
  });

  testWidgets('pictures: Attach and Send open, light and dark, 360 and 390 wide', (t) async {
    for (final mode in TkMode.values) {
      for (final width in [360.0, 390.0]) {
        await business(t, mode: mode, width: width);
        await openAttach(t);
        await snap(t, 'attach-sheet-${mode.name}-${width.toInt()}');
        await t.pumpWidget(const SizedBox());
        await taskiem(t, mode: mode, width: width);
        await openAttach(t);
        await snap(t, 'attach-sheet-taskiem-${mode.name}-${width.toInt()}');
        await t.pumpWidget(const SizedBox());
        await wallet(t, mode: mode, width: width);
        await openSend(t);
        await snap(t, 'send-sheet-${mode.name}-${width.toInt()}');
        await t.pumpWidget(const SizedBox());
        await t.pump(const Duration(seconds: 7));
      }
    }
  });
}
