// Business apps, repeated payments (docs/spec/business-apps.md §14.5;
// lib/chat/biz_app_repeat.dart): agreed to once with the Taskiem PIN, told
// of the day before, skipped and stopped.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/biz_app_repeat.dart';
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/chat/you_taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart' show expectPressable;
import 'looks.dart';
import 'my_chats_test.dart' show Api, drain, phone, press, settle;
import 'support.dart' show loadFonts;

Finder _says(String s) => find.textContaining(s, findRichText: true);
Map<String, dynamic> _pay(String id, String on, {int kobo = 1500000, String state = '', String covers = '', Map<String, dynamic> more = const {}}) => {'id': id, 'on': on, 'amount_kobo': kobo, 'for': 'Monthly plan', if (state.isNotEmpty) 'state': state, if (covers.isNotEmpty) 'covers': covers, ...more};

/// FitZone's monthly plan, as it stands.
Map<String, dynamic> _plan([Map<String, dynamic> more = const {}]) => {
  'id': 'g1', 'handle': 'fitzone', 'app': 'FitZone', 'colour': 'orange', 'for': 'Monthly plan', 'to': 'FitZone Gyms Ltd', 'by': 'date', 'amount_kobo': 1500000, 'every': 'month', 'often': 'Every month', 'on': 'on the 15th', //
  'state': 'asked', 'first': {'on': '2027-01-15', 'amount_kobo': 1500000, 'covers': '2027-02-14'}, 'next': {'on': '2027-02-15', 'amount_kobo': 1500000}, 'last': '2027-12-15', ...more,
};
final _agreed = {'state': 'agreed', 'agreed_at': '2027-01-15T17:02:00Z', 'agreed_with': 'pin', 'paid_kobo': 1500000, 'paid_times': 1};

class _World {
  _World(this.cards, {this.at = '2027-01-15T18:02:00+01:00'}) {
    api.routes['GET /v1/me/taskiem-chat'] = (_) => {
      'messages': [
        for (final (i, c) in cards.indexed) {'id': 'r$i', 'channel': 'web', 'inbound': false, 'kind': 'app', 'text': jsonEncode({'v': 1, 'handle': 'fitzone', 'name': 'FitZone', 'colour': 'orange', ...c}), 'created_at': DateTime.parse(at).toUtc().toIso8601String()},
      ],
    };
    api.routes['GET /v1/me/chat/actions'] = (_) => {'topics': <Object>[]};
    api.routes['GET /v1/me/apps'] = (_) => {'apps': <Object>[]};
  }
  final List<Map<String, dynamic>> cards;
  final String at;
  final api = Api();

  Future<void> open(WidgetTester t, {double height = 844, Widget? page}) async {
    phone(t, height);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: page ?? YouTaskiemScreen(auth: api.auth(), follow: false, now: () => DateTime.parse(at))));
    await settle(t);
  }
}

void main() {
  setUpAll(loadFonts);

  testWidgets('asked to agree: what it takes and until when, then one Taskiem PIN', (t) async {
    final card = <String, dynamic>{'view': 'agree', 'agree': _plan()};
    final w = _World([card]);
    w.api.routes['POST /v1/me/app-agreements/g1/agree'] = (r) {
      final pin = w.api.body(r)['pin'];
      if (pin == null) return http.Response(jsonEncode({'error': 'confirm with your PIN', 'step_up': 'required', 'methods': ['pin']}), 403);
      if (pin == '1111') return http.Response(jsonEncode({'error': 'That PIN is not right. 4 tries left.', 'code': 'pin_wrong'}), 403);
      card['agree'] = _plan({..._agreed, 'first': _pay('d0', '2027-01-15', state: 'paid', covers: '2027-02-14', more: {'payment': 'p1'})});
      return {'agreement': card['agree']};
    };
    await w.open(t);
    for (final s in ['₦15,000', 'Every month, on the 15th', '15 February', '15 December 2027', 'Taskiem wallet', 'You can skip one, or stop at any time.']) {
      expect(_says(s), findsOneWidget, reason: s);
    }
    await expectPressable(t);
    await looks(t, 'app-agree');
    await press(t, find.text('Agree'));
    expect(find.byType(PinPadSheet), findsOneWidget);
    expect(_says('Agree to pay FitZone every month'), findsOneWidget);
    expect(_says('Later payments go by themselves, without your PIN.'), findsOneWidget);
    await looks(t, 'app-agree-pin');
    for (var i = 0; i < 4; i++) {
      await press(t, find.text('1').last);
    }
    expect(_says('That PIN is not right. 4 tries left.'), findsOneWidget);
    for (final k in ['2', '4', '6', '8']) {
      await press(t, find.text(k).last);
    }
    expect(find.byType(PinPadSheet), findsNothing);
    expect(_says('₦15,000 paid'), findsOneWidget);
    expect(find.text('See the plan'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a smaller first payment, and one the company asks for', (t) async {
    final w = _World([
      {'view': 'agree', 'agree': _plan({'on': 'on the 1st', 'first': {'on': '2027-01-15', 'amount_kobo': 820000, 'covers': '2027-01-31'}, 'next': {'on': '2027-02-01', 'amount_kobo': 1500000}, 'last': '2027-12-01'})},
      {'view': 'agree', 'agree': _plan({'id': 'g2', 'for': 'Gym and classes', 'by': 'ask', 'amount_kobo': 2000000, 'often': 'Once a month', 'on': '', 'next': null})},
    ]);
    w.api.routes['POST /v1/me/app-agreements/g2/decline'] = (_) {
      (w.cards[1]['agree'] as Map)['state'] = 'declined';
      return {'agreement': w.cards[1]['agree']};
    };
    await w.open(t, height: 1000);
    for (final s in ['₦8,200 today', 'Then ₦15,000 on the 1st of every month', '15 to 31 January', '₦15,000 on 1 February', 'Up to ₦20,000', 'Once a month, until 15 December 2027', '₦15,000 today', 'We refuse more than ₦20,000, or a second one in a month.']) {
      expect(_says(s), findsOneWidget, reason: s);
    }
    await looks(t, 'app-agree-others');
    await press(t, find.text('Not now').first);
    expect(_says('You said not now. Nothing was paid.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('the day before: skipped, and put back', (t) async {
    final told = _pay('d1', '2027-02-15', state: 'told', more: {'can_skip': true});
    final card = <String, dynamic>{'view': 'repeat', 'agree': _plan({..._agreed, 'next': {'on': '2027-03-15', 'amount_kobo': 1500000}}), 'repeat': {'moment': 'notice', 'wallet_kobo': 6200000, 'payment': told}};
    final w = _World([card], at: '2027-02-14T09:20:00+01:00');
    void now(String state) => (card['repeat'] as Map)['payment'] = _pay('d1', '2027-02-15', state: state, more: {if (state == 'skipped') 'can_undo': true else 'can_skip': true});
    for (final (what, state) in [('skip', 'skipped'), ('unskip', 'told')]) {
      w.api.routes['POST /v1/me/app-agreement-payments/d1/$what'] = (_) {
        now(state);
        return {'agreement': _plan(_agreed)};
      };
    }
    await w.open(t);
    for (final s in ['To FitZone tomorrow, for your monthly plan', '₦62,000', '₦47,000']) {
      expect(_says(s), findsOneWidget, reason: s);
    }
    await expectPressable(t);
    await looks(t, 'app-repeat-notice');
    await press(t, find.text('Skip this one'));
    expect(_says('You skipped 15 February. Nothing will be taken. We have told FitZone.'), findsOneWidget);
    expect(_says('₦15,000 on 15 March'), findsOneWidget);
    await looks(t, 'app-repeat-skipped');
    await press(t, find.text('Undo'));
    expect(find.text('Skip this one'), findsOneWidget);
    await drain(t);
  });

  testWidgets('paid, not paid, and a new price', (t) async {
    final g = _plan({..._agreed, 'next': {'on': '2027-05-15', 'amount_kobo': 1500000}});
    final w = _World([
      {'view': 'repeat', 'agree': _plan({..._agreed, 'next': {'on': '2027-04-15', 'amount_kobo': 1500000}}), 'repeat': {'moment': 'paid', 'payment': _pay('d2', '2027-03-15', state: 'paid', covers: '2027-04-14', more: {'payment': 'p2'})}},
      {'view': 'repeat', 'agree': g, 'repeat': {'moment': 'unpaid', 'wallet_kobo': 420000, 'payment': _pay('d3', '2027-04-15', state: 'unpaid', more: {'why': 'no_money', 'try_until': '2027-04-17', 'can_skip': true})}},
      {'view': 'repeat', 'agree': {...g, 'price': {'amount_kobo': 1800000, 'from': '2027-05-15', 'before': '2027-05-14', 'why': 'Two new trainers'}}, 'repeat': {'moment': 'price'}},
    ], at: '2027-04-20T10:00:00+01:00');
    w.api.routes['POST /v1/me/app-agreements/g1/price'] = (_) {
      ((w.cards[2]['agree'] as Map)['price'] as Map)['agreed'] = false;
      return {'agreement': w.cards[2]['agree']};
    };
    await w.open(t, height: 1040);
    for (final s in ['Monthly plan, to 14 April', '₦15,000 was not paid. Your wallet has ₦4,200. Nothing was taken.', 'We try again until 17 April, then tell you and FitZone.', '₦18,000 a month', 'From 15 May. You pay ₦15,000 now.', 'Two new trainers', 'your payments end after 14 May']) {
      expect(_says(s), findsOneWidget, reason: s);
    }
    await expectPressable(t);
    await looks(t, 'app-repeat-after');
    await press(t, find.text('Don’t agree'));
    expect(w.api.body(w.api.sent('POST', '/v1/me/app-agreements/g1/price').single), {'agree': false, 'amount_kobo': 1800000});
    expect(_says('You did not agree.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('the company keeps the old price, and ends one', (t) async {
    final w = _World([
      {'view': 'repeat', 'agree': _plan({..._agreed, 'price': {'amount_kobo': 1800000, 'from': '2027-05-15', 'before': '2027-05-14', 'over': true}}), 'repeat': {'moment': 'price'}},
      {'view': 'repeat', 'agree': _plan({..._agreed, 'price': {'amount_kobo': 1500000, 'from': '2027-04-20', 'before': '2027-04-20', 'agreed': true, 'started': true, 'kept': true}}), 'repeat': {'moment': 'price'}},
      {'view': 'repeat', 'help': {'phone': '+2348030000000'}, 'agree': _plan({..._agreed, 'state': 'ended', 'ended_why': 'company', 'ended_at': '2027-04-20T08:00:00Z', 'next': null, 'paid_times': 3, 'paid_kobo': 4500000, 'last_paid': '2027-03-15'}), 'repeat': {'moment': 'ended'}},
    ], at: '2027-04-20T10:00:00+01:00');
    await w.open(t, height: 1000);
    for (final s in ['This price is off. You pay ₦15,000.', 'The old price stays', 'You pay what you paid before.', 'FitZone ended your monthly payments. Nothing more will be taken from your wallet.', '3 times, ₦45,000', '15 March', 'Your plan at FitZone may end too. Ask them.', 'Talk to FitZone', 'See payments']) {
      expect(_says(s), findsOneWidget, reason: s);
    }
    expect(_says('Agree to'), findsNothing);
    await expectPressable(t);
    await looks(t, 'app-repeat-company');
    await drain(t);
  });

  testWidgets('all of them, and one: each payment, and stopped', (t) async {
    final w = _World(const [], at: '2027-02-14T09:30:00+01:00');
    final fit = _plan({..._agreed, 'now': _pay('d1', '2027-02-15', state: 'told', more: {'can_skip': true}), 'payments': [_pay('d1', '2027-02-15', state: 'told', more: {'can_skip': true}), _pay('d0', '2027-01-15', state: 'paid', more: {'payment': 'p1'})]});
    w.api.routes['GET /v1/me/app-agreements'] = (_) => {
      'agreements': [
        fit,
        _plan({..._agreed, 'id': 'g3', 'app': 'Gorro', 'colour': 'purple', 'amount_kobo': 500000, 'every': 'week', 'often': 'Every Friday', 'on': '', 'waiting': true, 'next': {'on': '2027-02-19', 'amount_kobo': 500000}}),
        _plan({..._agreed, 'id': 'g4', 'app': 'Greenfield School', 'colour': 'green', 'by': 'ask', 'amount_kobo': 8500000, 'every': 'term', 'often': 'Once a term', 'on': '', 'next': null}),
        _plan({..._agreed, 'id': 'g5', 'app': 'SwiftGo', 'colour': 'teal', 'amount_kobo': 250000, 'state': 'ended', 'ended_why': 'stopped', 'ended_at': '2027-01-03T10:00:00Z'}),
      ],
    };
    w.api.routes['GET /v1/me/app-agreements/g1'] = (_) => {'agreement': fit};
    w.api.routes['POST /v1/me/app-agreements/g1/stop'] = (_) {
      fit.addAll({'state': 'ended', 'ended_why': 'stopped', 'ended_at': '2027-02-14T08:31:00Z'});
      return {'agreement': fit};
    };
    await w.open(t, page: AgreementsPage(auth: w.api.auth(), now: () => DateTime.parse(w.at)));
    for (final s in ['Every month · tomorrow', 'Waiting: slow to confirm', 'Up to ₦85,000', 'It asks for each payment', 'You stopped it on 3 January']) {
      expect(_says(s), findsOneWidget, reason: s);
    }
    await expectPressable(t);
    await looks(t, 'app-agreements');
    await press(t, find.text('FitZone'));
    for (final s in ['Tomorrow, 15 February', '15 January, with your PIN', 'Your plan at FitZone may end too. Ask them.', 'Skip 15 February']) {
      expect(_says(s), findsOneWidget, reason: s);
    }
    await expectPressable(t);
    await looks(t, 'app-agreement');
    await press(t, find.text('Stop these payments'));
    await press(t, find.text('Stop these payments').last);
    expect(w.api.sent('POST', '/v1/me/app-agreements/g1/stop'), hasLength(1));
    expect(_says('You stopped it. Nothing more is taken.'), findsOneWidget);
    await drain(t);
  });
}
