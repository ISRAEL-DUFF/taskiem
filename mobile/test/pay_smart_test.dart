// Paying a Smarto (docs/spec/saved-smart-objects.md §6.2, §6.3, §12): the
// chat's pay card says which of its accounts was taken ("@adeyemi · GTB
// ••6789") with Change, which lists them and prepares the payment again to
// the one picked, the card following the new payment in the words the
// server wrote again for it (in the person's language); the Pay sheet asks
// which account on a 409 which_account (a sheet as tall as its rows) and
// pays the one picked by its own name; and the "@" picker opens a Smarto's
// parts, each written as the Smarto's name and its label ("@adeyemi opay").
// Pictured light and dark.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/pay_diary.dart' show PayReadyCard;
import 'package:taskiem/chat/pay_sheet.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/kit.dart' show TkField;
import 'package:taskiem/kit/sheet.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'pay_test.dart' show payment;
import 'saved_smart_test.dart' show gtb, mtn, opay, part, smarto;
import 'support.dart';

const _type = {'content-type': 'application/json; charset=utf-8'};
http.Response _json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: _type);

/// A payment to @adeyemi, taken from his [label] account.
Map<String, dynamic> smartPayment(String id, {String label = 'GTB', String bank = 'Guaranty Trust Bank', String account = '••6789', String savedId = 'a1'}) => {
  ...payment(id, payee: 'Adeyemi', name: 'ADEYEMI BOLA', bank: bank, account: account, kobo: 2000000, purpose: 'other'),
  'saved_id': savedId,
  'smart': {'id': 'm1', 'name': 'adeyemi', 'label': label},
};

/// His two accounts as the payment's choices: GTB the main one.
List<Map<String, dynamic>> get _parts => [part(gtb(), 'GTB'), part(opay(), 'Opay', main: false)];

/// The Pay someone form: a saved account by its @name, and how much.
final _payPerson = ChatAction.fromJson({
  'id': 'pay.person',
  'title': 'Pay someone',
  'line': 'From your balance, checked with the bank',
  'icon': 'money',
  'does': 'asks',
  'opens': 'form',
  'tool': 'pay',
  'confirm': 'passkey',
  'fields': [
    {'key': 'who', 'label': 'Who are you paying?', 'hint': 'One of your saved accounts, like @chidi.', 'kind': 'payee'},
    {'key': 'amount', 'label': 'How much?', 'kind': 'money'},
  ],
});

/// A stand-in server: answers by "METHOD /path", every request kept.
class _Api {
  final calls = <http.Request>[];
  final routes = <String, Object? Function(http.Request r)>{};

  List<Map<String, dynamic>> sent(String method, String path) => [
    for (final c in calls.where((c) => c.method == method && c.url.path == path))
      c.body.isEmpty ? <String, dynamic>{} : jsonDecode(c.body) as Map<String, dynamic>,
  ];

  Future<http.Response?> answer(http.Request req) async {
    final f = routes['${req.method} ${req.url.path}'];
    if (f == null) return null;
    calls.add(req);
    final out = f(req);
    return out is http.Response ? out : _json(out ?? {});
  }

  Auth auth() {
    final a = Auth(
      transport: Transport(
        base: 'http://localhost',
        token: 'tok',
        client: MockClient((req) async => await answer(req) ?? _json({'error': 'not here'}, 404)),
      ),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': 't1',
      'tenant_name': 'Mama’s Kitchen',
      'personal': false,
      'roles': ['owner'],
      'permissions': ['money.pay'],
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@example.com', 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }
}

/// A screen that opens [open]'s sheet over it once it shows.
class _Host extends StatefulWidget {
  const _Host(this.open);
  final Future<Object?> Function(BuildContext context) open;

  @override
  State<_Host> createState() => _HostState();
}

class _HostState extends State<_Host> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => widget.open(context));
  }

  @override
  Widget build(BuildContext context) => const SizedBox.expand();
}

void main() {
  setUpAll(loadFonts);
  setUp(() => TkField.debugHideCaret = true);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 600));
  }

  Future<void> drain(WidgetTester t) async {
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 5));
  }

  Future<void> press(WidgetTester t, Finder f) async {
    await t.ensureVisible(f);
    await t.pump();
    await t.tap(f);
    await settle(t);
  }

  /// Taskiem's own conversation, a message sent and [answer]ed by the
  /// stand-in first, else by the recorded fixture.
  Future<void> openTaskiem(WidgetTester t, _Api api, {String say = ''}) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-taskiem');
    final chats = ChatsData(f.auth(also: api.answer), now: () => f.at)..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await settle(t);
    if (say.isEmpty) return;
    await t.enterText(find.byType(EditableText), say);
    await t.pump();
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
  }

  testWidgets('the pay card says which of his accounts it took; Change lists them, the card follows the new payment', (t) async {
    final api = _Api();
    api.routes['POST /v1/taskiem-chat'] = (_) => {
      'messages': [
        {'id': 'q1', 'channel': 'web', 'inbound': true, 'kind': 'text', 'text': 'send 20k to @adeyemi', 'created_at': '2026-11-11T13:30:00Z'},
        {
          'id': 'a1',
          'channel': 'web',
          'inbound': false,
          'kind': 'pay_ready',
          'text': 'Ready to pay ₦20,000 to Adeyemi (ADEYEMI BOLA) · @adeyemi GTB, Guaranty Trust Bank ••6789, for other.\nThe fee shows after paying.',
          'payment': 'p1',
          'payment_status': 'prepared',
          'created_at': '2026-11-11T13:30:01Z',
        },
      ],
    };
    api.routes['GET /v1/payments/p1'] = (_) => {'payment': smartPayment('p1')};
    api.routes['GET /v1/payments/p1/choices'] = (_) => {
      'smart': {'id': 'm1', 'name': 'adeyemi', 'label': 'GTB'},
      'choices': [
        {'part': _parts[0], 'taken': true},
        {'part': _parts[1], 'taken': false},
      ],
    };
    // The card's words written again by the server, in the person's own language.
    api.routes['POST /v1/payments/p1/change'] = (_) => {
      'payment': smartPayment('p2', label: 'Opay', bank: 'Opay', account: '••5485', savedId: 'a2'),
      'card_text': 'Ó ti ṣetán láti san ₦20,000 fún Adeyemi (ADEYEMI BOLA) · @adeyemi Opay, Opay ••5485, fún other.\nOwó ìsanwó yóò hàn lẹ́yìn ìsanwó.',
    };
    api.routes['GET /v1/payments/p2'] = (_) => {'payment': smartPayment('p2', label: 'Opay', bank: 'Opay', account: '••5485', savedId: 'a2')};
    await openTaskiem(t, api, say: 'send 20k to @adeyemi');

    // The account taken, under the card's words (which no longer say it).
    expect(find.text('Ready to pay'), findsOneWidget);
    expect(find.text('@adeyemi · GTB ••6789'), findsOneWidget);
    expect(find.textContaining('· @adeyemi GTB'), findsNothing);
    expect(find.bySemanticsLabel('Change the account for @adeyemi'), findsOneWidget);
    // The card whole, at the foot of the thread above the box.
    await Scrollable.ensureVisible(t.element(find.byType(PayReadyCard)), alignment: 1);
    await settle(t);
    await snap(t, 'card');
    await looks(t, 'pay-ready-smart');

    // Change: his accounts, the one taken ticked, Main on the main one.
    await press(t, find.bySemanticsLabel('Change the account for @adeyemi'));
    expect(find.text('Which account for @adeyemi?'), findsOneWidget);
    expect(find.text('GTBank ••6789'), findsOneWidget);
    expect(find.text('Opay ••5485'), findsOneWidget);
    expect(find.text('Main'), findsOneWidget);
    expect(find.byWidgetPredicate((w) => w is Semantics && w.properties.selected == true), findsOneWidget);
    await snap(t, 'change-sheet');
    await press(t, find.text('Opay'));
    expect(api.sent('POST', '/v1/payments/p1/change'), [
      {'saved_id': 'a2'},
    ]);
    // The card follows the new payment: its account, and Check and pay opens it.
    expect(find.text('@adeyemi · Opay ••5485'), findsOneWidget);
    expect(find.text('@adeyemi · GTB ••6789'), findsNothing);
    // Who, how much and where the slip shows itself; what else the server
    // says stays in its own words (not written again here in English).
    expect(find.text('Opay ••5485'), findsOneWidget);
    expect(find.text('Owó ìsanwó yóò hàn lẹ́yìn ìsanwó.'), findsOneWidget);
    expect(find.textContaining('Ready to pay ₦20,000'), findsNothing);
    expect(find.textContaining('· @adeyemi Opay'), findsNothing);
    await snap(t, 'card-changed');
    await press(t, find.bySemanticsLabel('Check and pay'));
    expect(api.sent('GET', '/v1/payments/p2'), isNotEmpty);
    expect(find.byType(PaymentSheet), findsOneWidget);
    // Its Confirm says the account too, with Change while it is to pay.
    expect(find.text('@adeyemi · Opay ••5485'), findsWidgets);
    expect(find.bySemanticsLabel('Change the account for @adeyemi'), findsWidgets);
    await snap(t, 'confirm-from-card');
    await drain(t);

    // A card drawn again for the first payment (before the chat reads its
    // messages again) follows: the new account, in the new words.
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: PayReadyCard(auth: api.auth(), text: 'Ready to pay ₦20,000 to Adeyemi (ADEYEMI BOLA) · @adeyemi GTB, Guaranty Trust Bank ••6789, for other.', payment: 'p1', status: 'prepared')));
    await settle(t);
    expect(find.text('@adeyemi · Opay ••5485'), findsOneWidget);
    expect(find.text('Owó ìsanwó yóò hàn lẹ́yìn ìsanwó.'), findsOneWidget);
    expect(find.textContaining('••6789'), findsNothing);
    await drain(t);
  });

  testWidgets('the Pay sheet asks which account on which_account, and pays the one picked by its own name', (t) async {
    t.view.physicalSize = const Size(360, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final api = _Api();
    api.routes['POST /v1/payments'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      if (b['payee'] == 'adeyemi') {
        return _json({'error': '@adeyemi has two accounts and no main one: which?', 'code': 'which_account', 'choices': [part(gtb(), 'GTB', main: false), part(opay(), 'Opay', main: false)]}, 409);
      }
      return {'payment': smartPayment('p3', label: 'Opay', bank: 'Opay', account: '••5485', savedId: 'a2')};
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => showTkSheet<Payment>(c, (_) => PaySheet(auth: api.auth(), action: _payPerson)))));
    await settle(t);
    final boxes = find.descendant(of: find.byType(PaySheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), '@adeyemi');
    await t.enterText(boxes.at(1), '20k');
    await settle(t);
    await press(t, find.text('Continue'));

    // Which one, each account by its label and masked, to take one of.
    expect(find.text('Which account for @adeyemi?'), findsOneWidget);
    expect(find.text('GTB'), findsOneWidget);
    expect(find.text('Opay ••5485'), findsOneWidget);
    await snap(t, 'which-account');
    await looks(t, 'pay-which-account');
    await press(t, find.text('Opay'));
    expect([for (final b in api.sent('POST', '/v1/payments')) b['payee']], ['adeyemi', 'adeyemi-opay']);
    // Confirm: the account taken, with Change.
    expect(find.text('Confirm'), findsOneWidget);
    expect(find.text('@adeyemi · Opay ••5485'), findsOneWidget);
    await snap(t, 'confirm');
    expect(find.bySemanticsLabel('Change the account for @adeyemi'), findsOneWidget);
    await drain(t);
  });

  testWidgets('put away, the Pay sheet stays as it was: nothing prepared', (t) async {
    t.view.physicalSize = const Size(360, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final api = _Api();
    api.routes['POST /v1/payments'] = (_) => _json({'error': 'which?', 'code': 'which_account', 'choices': _parts}, 409);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => showTkSheet<Payment>(c, (_) => PaySheet(auth: api.auth(), action: _payPerson)))));
    await settle(t);
    final boxes = find.descendant(of: find.byType(PaySheet), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), '@adeyemi');
    await t.enterText(boxes.at(1), '20k');
    await settle(t);
    await press(t, find.text('Continue'));
    expect(find.text('Which account for @adeyemi?'), findsOneWidget);
    await t.tapAt(const Offset(180, 20));
    await settle(t);
    expect(find.text('Which account for @adeyemi?'), findsNothing);
    expect(api.sent('POST', '/v1/payments'), hasLength(1));
    expect(find.text('Continue'), findsOneWidget);
    expect(find.text('Not ready to pay'), findsNothing);
  });

  testWidgets('the “@” picker: a Smarto with its parts’ labels and “›”, a part picked as the Smarto’s name and its label', (t) async {
    final api = _Api();
    final parts = [part(gtb(), 'GTB'), part(opay(), 'Opay', main: false), part(mtn(), 'MTN')];
    api.routes['GET /v1/me/saved'] = (_) => {'saved': <Object>[], 'limit': 200};
    api.routes['GET /v1/saved'] = (_) => {'saved': [smarto(parts), gtb(), opay(), mtn()], 'limit': 2000, 'can_check': false};
    await openTaskiem(t, api);
    final box = find.byType(EditableText);
    await t.enterText(box, 'send 20k to @adey');
    await settle(t);
    // The Smarto: its parts' labels, and "›" to open them.
    expect(find.textContaining('GTB · Opay · MTN'), findsOneWidget);
    expect(find.bySemanticsLabel('The parts of @adeyemi'), findsOneWidget);
    await snap(t, 'picker');
    await press(t, find.bySemanticsLabel('The parts of @adeyemi'));
    expect(find.bySemanticsLabel('Hide the parts of @adeyemi'), findsOneWidget);
    expect(find.textContaining('Opay · Opay ••5485'), findsOneWidget);
    expect(find.textContaining('GTB · GTBank ••6789 · Main'), findsOneWidget);
    // Each part as a pick writes it: the Smarto's name and its label.
    expect(find.text('adeyemi opay'), findsOneWidget);
    expect(find.text('adeyemi-opay'), findsOneWidget); // its own row, as saved
    await snap(t, 'picker-parts');
    await press(t, find.textContaining('Opay · Opay ••5485'));
    expect(t.widget<EditableText>(box).controller.text, 'send 20k to @adeyemi opay ');
  });
}
