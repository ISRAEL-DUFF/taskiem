// Business apps, being paid (docs/spec/business-apps.md §14;
// lib/chat/biz_app_pay.dart): what a company asks for is paid on Taskiem's
// own payment page, and its card says where it has got to.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/app/route.dart';
import 'package:taskiem/screens/you_links.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/biz_apps_page.dart';
import 'package:taskiem/chat/pay_sheet.dart' show PaymentSheet;
import 'package:taskiem/chat/you_taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart' show expectPressable;
import 'looks.dart';
import 'my_chats_test.dart' show Api, drain, phone, press, settle;
import 'support.dart' show loadFonts;

final _at = DateTime.parse('2026-12-29T15:00:00+01:00');
Finder _says(String s) => find.textContaining(s, findRichText: true);

class _World {
  _World({bool wallet = true}) {
    if (!wallet) pay.remove('from_wallet');
    api.routes['GET /v1/me/taskiem-chat'] = (_) => {
      'messages': [
        {'id': 'r1', 'channel': 'web', 'inbound': false, 'kind': 'app', 'text': jsonEncode({...card, 'pay': pay}), 'created_at': '2026-12-29T13:31:00Z'},
      ],
    };
    api.routes['GET /v1/me/chat/actions'] = (_) => {'topics': <Object>[]};
    api.routes['GET /v1/me/apps'] = (_) => {'apps': [app]};
    api.routes['GET /v1/me/apps/gorro'] = (_) => {'app': app};
  }
  final api = Api();
  final pay = <String, dynamic>{'id': 'ap1', 'amount_kobo': 500000, 'for': 'Rent savings', 'to': 'Gorro Savings Limited', 'until': '2026-12-29T14:20:00Z', 'from_wallet': true};
  final card = <String, dynamic>{
    'v': 1, 'view': 'pay', 'handle': 'gorro', 'name': 'Gorro', 'colour': 'purple', 'command': 'save', 'title': 'Save money', 'request': 'q9', 'state': 'asked', //
    'help': {'phone': '+2348031234567'},
    'answer': {'type': 'card', 'title': '₦5,000', 'sub': 'Into Rent', 'pairs': [{'label': 'Rent will hold', 'value': '₦45,000'}]},
  };
  final app = <String, dynamic>{'handle': 'gorro', 'name': 'Gorro', 'about': 'Save', 'colour': 'purple', 'company': 'Gorro Savings Limited', 'checked_at': '2026-12-20T09:00:00Z', 'status': 'live', 'added': true, 'pays': true, 'day_limit_kobo': 5000000};

  /// Paid from the wallet at 14:31, and now in [state].
  void paid(String state, [Map<String, dynamic>? answer]) {
    card['state'] = state;
    answer == null ? card.remove('answer') : card['answer'] = answer;
    pay.addAll({'paid_at': '2026-12-29T13:31:00Z', 'how': 'wallet', 'payment': 'p1'});
  }

  Future<void> open(WidgetTester t) async {
    phone(t, 844);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouTaskiemScreen(auth: api.auth(), follow: false, now: () => _at)));
    await settle(t);
  }
}

const _payment = {
  'id': 'p1', 'status': 'prepared', 'saved_id': null, 'personal': false, 'payee': 'Gorro Savings Limited', 'bank_name': 'Taskiem wallet', 'account': '••0042', 'account_name': 'GORRO SAVINGS', 'amount_kobo': 500000, //
  'purpose': 'other', 'purpose_note': 'Rent savings, Gorro', 'note': '', 'first_payment': false, 'changed_account': false, 'needs_ok': '', 'reason': null, 'fee_kobo': null, 'started_from': 'card', 'prepared_by': 'you', //
  'confirmed_by': null, 'created_at': '2026-12-29T13:31:00Z', 'confirmed_at': null, 'finished_at': null, 'again': false, 'route': 'wallet', 'fee_quote_kobo': 0, 'balance_kobo': 4250000, //
  'pays': {'kind': 'app', 'title': 'Rent savings, Gorro', 'reference': 'sv_201', 'settled': false},
};

void main() {
  setUpAll(loadFonts);

  testWidgets('asked to pay: the company’s registered name, then Taskiem’s own payment page', (t) async {
    final w = _World();
    w.api.routes['POST /v1/me/payments'] = (_) => {'payment': _payment};
    w.api.routes['POST /v1/me/payments/p1/cancel'] = (_) => {'payment': {..._payment, 'status': 'cancelled'}};
    await w.open(t);
    expect(_says('Gorro Savings Limited'), findsOneWidget);
    expect(_says('Rent will hold'), findsOneWidget);
    await expectPressable(t);
    await looks(t, 'app-pay');
    await press(t, find.text('Pay ₦5,000'));
    expect(find.byType(PaymentSheet), findsOneWidget);
    expect(_says('Gorro Savings Limited, checked by Taskiem'), findsOneWidget);
    expect(w.api.body(w.api.sent('POST', '/v1/me/payments').single), {'amount_kobo': 500000, 'app': {'payment_id': 'ap1'}, 'from': 'card'});
    await looks(t, 'app-pay-sheet');
    await drain(t);
  });

  testWidgets('not now is told to the company, and pays nothing', (t) async {
    final w = _World();
    w.api.routes['POST /v1/me/app-requests/q9/cancel'] = (_) {
      w.card['state'] = 'declined';
      return http.Response('', 204);
    };
    await w.open(t);
    await press(t, find.text('Not now'));
    expect(w.api.sent('POST', '/v1/me/app-requests/q9/cancel'), hasLength(1));
    expect(_says('You said not now. Nothing was paid.'), findsOneWidget);
    expect(find.text('Pay ₦5,000'), findsNothing);
    await drain(t);
  });

  testWidgets('no money in the wallet: a number made for this one payment', (t) async {
    final w = _World(wallet: false);
    w.api.routes['POST /v1/me/app-payments/ap1/transfer'] = (_) => {'account_number': '9900112233', 'bank_name': 'Wema Bank', 'account_name': 'Gorro Savings Limited', 'amount_kobo': 500000};
    await w.open(t);
    expect(find.text('Pay ₦5,000'), findsNothing);
    await press(t, find.text('Pay by bank transfer'));
    expect(_says('9900112233'), findsOneWidget);
    expect(_says('Send exactly ₦5,000 from your bank.'), findsOneWidget);
    await looks(t, 'app-pay-bank');
    await drain(t);
  });

  testWidgets('by bank transfer: looked for while it is seen, when the app comes back, and never given up', (t) async {
    final w = _World();
    w.api.routes['POST /v1/me/app-payments/ap1/transfer'] = (_) => {'account_number': '9900112233', 'bank_name': 'Wema Bank', 'account_name': 'Gorro Savings Limited', 'amount_kobo': 500000};
    await w.open(t);
    int reads() => w.api.sent('GET', '/v1/me/taskiem-chat').length;
    Future<void> wait(int seconds) async {
      await t.pump(Duration(seconds: seconds));
      await settle(t);
    }

    var was = reads();
    await wait(70);
    expect(reads(), was, reason: 'no number was shown yet');
    void life(AppLifecycleState s) => t.binding.handleAppLifecycleStateChanged(s);
    Future<void> away() async {
      for (final s in [AppLifecycleState.inactive, AppLifecycleState.hidden, AppLifecycleState.paused]) {
        life(s);
      }
      await t.pump();
    }

    Future<void> back() async {
      for (final s in [AppLifecycleState.hidden, AppLifecycleState.inactive, AppLifecycleState.resumed]) {
        life(s);
      }
      await settle(t);
    }

    await press(t, find.text('Pay by bank transfer instead'));
    was = reads();
    await wait(16);
    expect(reads(), was + 1);
    // In their bank's app it waits; back, it looks at once.
    await away();
    was = reads();
    await wait(70);
    expect(reads(), was);
    await back();
    expect(reads(), was + 1);

    // The money came: asked about for as long as the company takes.
    w.card['state'] = 'telling';
    w.pay.addAll({'paid_at': '2026-12-29T13:31:00Z', 'how': 'transfer'});
    await wait(61);
    expect(_says('Asking Gorro to confirm'), findsOneWidget);
    for (var i = 0; i < 60; i++) {
      await wait(16);
    }
    was = reads();
    await wait(61);
    expect(reads(), was + 1);
    w.card.addAll({'state': 'paid', 'answer': {'type': 'text', 'text': 'We have your ₦5,000.'}});
    await wait(61);
    expect(_says('We have your ₦5,000.'), findsOneWidget);
    was = reads();
    await wait(130);
    expect(reads(), was);
    await drain(t);
  });

  testWidgets('money that came for one they declined is said, in place of nothing was paid', (t) async {
    final w = _World();
    w.card.addAll({'state': 'declined', 'note': 'It came too late, so ₦5,000 went back to your wallet.'});
    await w.open(t);
    expect(_says('You said not now. It came too late, so ₦5,000 went back to your wallet.'), findsOneWidget);
    expect(_says('Nothing was paid'), findsNothing);
    await drain(t);
  });

  testWidgets('the notification that it answered opens the Taskiem chat, as it stands', (t) async {
    phone(t, 844);
    final w = _World();
    final auth = w.api.auth();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(builder: (context) => Center(child: GestureDetector(onTap: () => openYouPage(context, auth, youRouteOf('/you/taskiem')!, open: (id, {notice, draft = '', tool}) async {}, now: () => _at), child: const Text('Open')))),
      ),
    );
    await settle(t);
    await press(t, find.text('Open'));
    expect(find.byType(YouTaskiemScreen), findsOneWidget);
    expect(find.text('Save money'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    await drain(t);
  });

  testWidgets('paid and the company says nothing: we keep asking, with the receipt and a way to talk to it', (t) async {
    final w = _World()..paid('checking');
    await w.open(t);
    expect(_says('We keep asking. You will not pay twice.'), findsOneWidget);
    expect(find.text('Receipt'), findsOneWidget);
    expect(find.text('Call Gorro'), findsOneWidget);
    await looks(t, 'app-pay-checking');
    await drain(t);
  });

  testWidgets('a company not receiving payments: nothing is charged, and it is tried again', (t) async {
    final w = _World();
    w.card
      ..['state'] = 'held'
      ..remove('answer');
    await w.open(t);
    expect(_says('Gorro isn’t receiving payments right now.'), findsOneWidget);
    expect(_says('You have not been charged.'), findsOneWidget);
    expect(find.textContaining('Pay ₦'), findsNothing);
    await looks(t, 'app-pay-held');
    await press(t, find.text('Try again'));
    expect(_says('Still not receiving payments at'), findsOneWidget);
    w.card['state'] = 'asked';
    await press(t, find.text('Try again'));
    expect(find.text('Pay ₦5,000'), findsOneWidget);
    await drain(t);
  });

  testWidgets('its answer is on the same card; and part of it sent back is said', (t) async {
    final w = _World()
      ..paid('paid', {'type': 'progress', 'title': '₦5,000', 'sub': 'Saved for Rent', 'state': {'text': 'Saved', 'tone': 'good'}, 'progress': {'value': '₦45,000', 'target': '₦100,000', 'percent': 45}, 'buttons': [{'label': 'See my savings', 'token': 'q9.0'}]})
      ..pay['back_kobo'] = 200000;
    await w.open(t);
    expect(find.text('See my savings'), findsOneWidget);
    expect(find.text('Receipt'), findsOneWidget);
    expect(_says('₦5,000 paid for Rent savings, ₦2,000 sent back'), findsOneWidget);
    await looks(t, 'app-pay-paid');
    await drain(t);
  });

  testWidgets('the most it can be paid in a day, on its page', (t) async {
    phone(t, 844);
    final w = _World();
    w.api.routes['PATCH /v1/me/apps/gorro'] = (r) => {'app': {...w.app, ...w.api.body(r)}};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: AppPage(auth: w.api.auth(), handle: 'gorro', name: 'Gorro', colour: 'purple', now: () => _at)));
    await settle(t);
    expect(_says('₦50,000, from your wallet'), findsOneWidget);
    await press(t, find.text('Most you can pay it in a day'));
    await t.enterText(find.byType(EditableText).first, '20,000');
    await settle(t);
    await looks(t, 'app-pay-day');
    await press(t, find.text('Save').last);
    expect(w.api.body(w.api.sent('PATCH', '/v1/me/apps/gorro').single), {'day_limit_kobo': 2000000});
    expect(_says('₦20,000, from your wallet'), findsOneWidget);
    await drain(t);
  });
}
