// Business apps inside a business (docs/spec/business-apps.md §14.6;
// lib/chat/biz_app_inside.dart): an owner adds one and chooses who uses it,
// staff ask the owner, and what it is paid leaves the business wallet.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/biz_app_inside.dart';
import 'package:taskiem/chat/biz_app_repeat.dart';
import 'package:taskiem/chat/biz_apps_page.dart';
import 'package:taskiem/chat/chats.dart' show ChatsData;
import 'package:taskiem/chat/pay_sheet.dart' show PaymentSheet;
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/forms.dart' show TkSwitch;
import 'package:taskiem/kit/kit.dart' show TkTextButton;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart' show expectPressable;
import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, drain, phone, press, settle;
import 'support.dart' show loadFonts, snap;

const _shop = 'Mama Bee Foods';
final _at = DateTime.parse('2027-01-15T10:00:00+01:00');
Finder _says(String s) => find.textContaining(s, findRichText: true);

Map<String, dynamic> _app([Map<String, dynamic> more = const {}]) => {
  'handle': 'swiftgo', 'name': 'SwiftGo', 'about': 'Send a parcel across town', 'colour': 'teal', 'company': 'SwiftGo Logistics Ltd', 'checked_at': '2026-12-20T09:00:00Z', 'status': 'live', 'for': ['people', 'businesses'], //
  'commands': [{'name': 'send', 'title': 'Send a parcel', 'about': 'A rider picks it up'}], 'asks': ['name', 'phone'], 'sees': ['name', 'phone'], 'added': true, 'added_at': '2027-01-04T09:00:00Z', 'reminders': true, 'pays': true, //
  'day_limit_kobo': 15000000, 'help': {'phone': '+2348031234567'}, 'known_as': {'name': _shop, 'phone': '+2348031234567'}, ...more,
};
Map<String, dynamic> _card(String view, [Map<String, dynamic> more = const {}]) => {'v': 1, 'view': view, 'handle': 'swiftgo', 'name': 'SwiftGo', 'colour': 'teal', ...more};
Map<String, dynamic> _pay(String state, [Map<String, dynamic> pay = const {}]) => _card('pay', {
  'command': 'send', 'title': 'Send a parcel', 'request': 'r1', 'state': state, 'help': {'phone': '+2348031234567'}, //
  'pay': {'id': 'ap1', 'amount_kobo': 450000, 'for': 'Bodija to Ring Road', 'to': 'SwiftGo Logistics Ltd', 'shop': true, 'from_wallet': true, 'may_pay': true, 'asked_by': 'Tunde Bello', ...pay},
});

class _World {
  _World({this.owner = true, this.cards = const [], List<Map<String, dynamic>>? apps}) : apps = apps ?? [_app()] {
    api.routes['GET /v1/taskiem-chat'] = (_) => {'messages': [for (final (i, c) in cards.indexed) _message('m$i', c)]};
    api.routes['GET /v1/business/apps'] = (_) => {'apps': this.apps};
    api.routes['GET /v1/business/apps/find'] = (_) => {'app': _app({'added': false})};
    api.routes['GET /v1/business/apps/swiftgo'] = (_) => {'app': this.apps.first};
    api.routes['GET /v1/business/apps/swiftgo/people'] = (_) => {'people': people, 'asks_pin': true};
    api.routes['PUT /v1/business/apps/swiftgo/people'] = (r) {
      final on = {for (final p in api.body(r)['people'] as List) (p as Map)['id']: p['pin'] == true};
      people = [for (final p in people) p['owner'] == true ? p : {...p, 'uses': on.containsKey(p['id']), 'pin': on[p['id']] ?? false}];
      return {'people': people, 'asks_pin': true};
    };
  }
  final bool owner;
  List<Map<String, dynamic>> cards, apps;
  final api = Api();
  List<Map<String, dynamic>> people = [
    {'id': 'u1', 'name': 'Tolu Ade', 'role': 'owner', 'owner': true, 'uses': true, 'pin': true},
    {'id': 'u2', 'name': 'Tunde Bello', 'role': 'cashier', 'owner': false, 'uses': false, 'pin': false},
    {'id': 'u3', 'name': 'Chika Obi', 'role': 'shift_manager', 'owner': false, 'uses': false, 'pin': false},
  ];

  static Map<String, dynamic> _message(String id, Map<String, dynamic> c) => {'id': id, 'channel': 'web', 'inbound': false, 'kind': 'app', 'text': jsonEncode(c), 'created_at': '2027-01-15T09:00:00Z'};
  static Map<String, dynamic> said(Map<String, dynamic> c) => {'messages': [_message('m9', c)]};

  late final Auth auth = () {
    final a = api.auth(personal: false, permissions: owner ? ['money.pay'] : []);
    a.me = Me.fromJson({
      'tenant_id': 't1', 'tenant_name': _shop, 'personal': false, 'roles': [owner ? 'owner' : 'cashier'], 'permissions': owner ? ['money.pay'] : <String>[], 'auth_method': 'phone', //
      'user': {'id': 'u1', 'name': 'Tolu Ade', 'email': 'p@phone.taskiem.invalid', 'email_placeholder': true, 'phone': '+2348031230000'}, 'businesses': <Object>[],
    });
    return a;
  }();

  Future<void> show(WidgetTester t, Widget page, {double height = 844}) async {
    phone(t, height);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: page));
    await settle(t);
  }

  Future<void> chat(WidgetTester t, {String? app, double height = 844}) => show(t, TaskiemScreen(data: TaskiemData(ChatsData(auth, now: () => _at), follow: false), app: app), height: height);
  List<String> posts(String end) => [for (final c in api.calls) if (c.method == 'POST' && c.url.path.endsWith(end)) c.url.path];
}

void main() {
  setUpAll(loadFonts);

  testWidgets('an owner adds an app to the business, and chooses who uses it', (t) async {
    final w = _World(apps: []);
    w.api.routes['POST /v1/business/apps'] = (_) => _World.said(_card('pick', {'options': [{'handle': 'swiftgo', 'name': 'SwiftGo', 'colour': 'teal', 'command': 'send', 'title': 'Send a parcel', 'about': 'A rider picks it up'}]}));
    await w.chat(t, app: 'swiftgo');
    for (final s in ['Add SwiftGo to $_shop?', 'SwiftGo Logistics Ltd', 'Your business’s name and phone', 'Which of your people asked', 'Payments come from the business wallet']) {
      expect(_says(s), findsOneWidget, reason: s);
    }
    await expectPressable(t);
    await looks(t, 'app-inside-add');
    await press(t, find.text('Choose who can use it'));
    expect(find.text('Add for 1 person'), findsOneWidget);
    await press(t, find.text('Tunde Bello'));
    await press(t, find.text('Chika Obi'));
    await press(t, find.byType(TkSwitch).last);
    expect(find.text('Add for 3 people'), findsOneWidget);
    await expectPressable(t);
    await looks(t, 'app-inside-who');
    await press(t, find.text('Add for 3 people'));
    expect(_says('A rider picks it up'), findsOneWidget);
    expect(w.api.body(w.api.sent('POST', '/v1/business/apps').single)['people'], [{'id': 'u2', 'pin': false}, {'id': 'u3', 'pin': true}]);
    await drain(t);
  });

  testWidgets('staff who may not use it, or not pay, ask the owner', (t) async {
    final w = _World(owner: false, cards: [_card('not_yours', {'trouble': 'staff'}), _card('not_yours', {'trouble': 'people'}), _pay('asked', {'may_pay': false})]);
    for (final p in ['apps/swiftgo', 'app-payments/ap1']) {
      w.api.routes['POST /v1/business/$p/ask-owner'] = (_) => http.Response('', 204);
    }
    await w.chat(t, height: 1000);
    expect(_says('You can’t use SwiftGo here yet. Your business has it, and the owner chooses who uses it.'), findsOneWidget);
    expect(find.text('Go to You'), findsOneWidget);
    expect(_says('Business wallet'), findsOneWidget);
    expect(find.text('Pay ₦4,500'), findsNothing);
    expect(_says('bank transfer'), findsNothing);
    await expectPressable(t);
    await looks(t, 'app-inside-not-yours');
    await press(t, find.text('Ask the owner').last);
    await press(t, find.text('Ask the owner').first);
    expect(find.text('The owner has been asked'), findsNWidgets(2));
    expect(w.posts('/ask-owner'), unorderedEquals(['/v1/business/app-payments/ap1/ask-owner', '/v1/business/apps/swiftgo/ask-owner']));
    await drain(t);
  });

  testWidgets('paid from the business wallet, by its own rules', (t) async {
    final w = _World(cards: [_pay('asked')]);
    w.api.routes['POST /v1/business/app-payments/ap1/pay'] = (_) => answer({
      'payment': {
        'id': 'pw1', 'status': 'prepared', 'saved_id': null, 'personal': false, 'payee': 'SwiftGo', 'bank_name': 'Taskiem wallet', 'account': '••0042', 'account_name': 'SWIFTGO LOGISTICS', 'amount_kobo': 450000, 'purpose': 'other', //
        'purpose_note': 'Bodija to Ring Road, SwiftGo', 'note': '', 'first_payment': true, 'changed_account': false, 'needs_ok': '', 'reason': null, 'fee_kobo': null, 'started_from': 'card', 'prepared_by': 'you', 'confirmed_by': null, //
        'created_at': '2027-01-15T09:00:00Z', 'confirmed_at': null, 'finished_at': null, 'again': false, 'route': 'wallet', 'fee_quote_kobo': 0, 'balance_kobo': 4250000, 'pays': {'kind': 'app', 'title': 'Bodija to Ring Road, SwiftGo', 'reference': 'd_1', 'settled': false},
      },
    }, 201);
    await w.chat(t);
    await press(t, find.text('Pay ₦4,500'));
    expect(find.byType(PaymentSheet), findsOneWidget);
    expect(w.api.sent('POST', '/v1/me/payments'), isEmpty);
    expect(_says('SwiftGo Logistics Ltd'), findsWidgets);
    await looks(t, 'app-inside-pay');
    await drain(t);
  });

  testWidgets('one that waits for an owner says whom, and may be cancelled; paid, it says who approved', (t) async {
    final w = _World(cards: [_pay('approval', {'amount_kobo': 6800000, 'for': '20 cartons to Lagos', 'waits_for': ['Amaka Obi', 'Tolu Ade']}), _pay('paid', {'amount_kobo': 6800000, 'for': '20 cartons to Lagos', 'paid_at': '2027-01-15T08:52:00Z', 'payment': 'pw1', 'paid_by': 'Tunde Bello', 'approved_by': 'Amaka Obi'})]);
    w.api.routes['POST /v1/business/app-requests/r1/cancel'] = (_) {
      w.cards = [_pay('declined')];
      return http.Response('', 204);
    };
    await w.chat(t);
    expect(_says('We have asked Amaka Obi or Tolu Ade to approve this. Nothing is paid yet.'), findsOneWidget);
    expect(find.text('Approved by'), findsOneWidget);
    await looks(t, 'app-inside-approval');
    await press(t, find.text('Cancel it'));
    expect(_says('Not now was said to this. Nothing was paid.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('its page for an owner: who uses it, the most in a day, and what it was used for', (t) async {
    final w = _World();
    w.api.routes['GET /v1/business/apps/swiftgo/sent'] = (_) => {
      'customer': <String, Object>{},
      'sent': [
        {'id': 's1', 'title': '20 cartons to Lagos', 'state': 'done', 'at': '2027-01-15T08:21:00Z', 'by': 'Tunde Bello', 'amount_kobo': 6800000, 'approved_by': 'Amaka Obi', 'values': [{'label': 'To', 'value': 'Lagos'}]},
        {'id': 's2', 'title': 'It was added', 'state': 'done', 'at': '2027-01-04T09:00:00Z'},
      ],
    };
    await w.show(t, AppsPage(auth: w.auth, now: () => _at));
    expect(find.text('Apps'), findsOneWidget);
    await press(t, find.text('SwiftGo'));
    for (final s in ['You', '₦150,000 for the business', 'Your business’s name', 'What it was used for', '₦68,000', 'Amaka Obi approved']) {
      expect(_says(s), findsWidgets, reason: s);
    }
    await expectPressable(t);
    await looks(t, 'app-inside-page');
    await press(t, find.text('Change').first);
    await press(t, find.text('Tunde Bello').last);
    await press(t, find.text('Save'));
    expect(find.text('You and Tunde'), findsOneWidget);
    await press(t, find.text('Change').last);
    expect(_says('The most to pay SwiftGo in a day'), findsOneWidget);
    await drain(t);
  });

  testWidgets('staff see its page and change nothing', (t) async {
    final w = _World(owner: false);
    w.api.routes['GET /v1/business/apps/swiftgo/sent'] = (_) => {'customer': <String, Object>{}, 'sent': <Object>[]};
    await w.show(t, AppPage(auth: w.auth, handle: 'swiftgo', name: 'SwiftGo', colour: 'teal', now: () => _at), height: 1400);
    expect(find.text('Change'), findsNothing);
    expect(find.text('Who can use it'), findsNothing);
    expect(_says('Remove SwiftGo'), findsNothing);
    for (final s in t.widgetList<TkSwitch>(find.byType(TkSwitch))) {
      expect(s.onChanged, isNull, reason: s.label);
    }
    await drain(t);
  });

  testWidgets('its own tool by that name opens first; the app opens from the list', (t) async {
    final w = _World(apps: [_app({'own_word': true})]);
    w.api.routes['POST /v1/business/apps/swiftgo/open'] = (_) => _World.said(_card('pick', {'options': [{'handle': 'swiftgo', 'name': 'SwiftGo', 'colour': 'teal', 'command': 'send', 'title': 'Send a parcel', 'about': 'A rider picks it up'}]}));
    await w.chat(t);
    await t.enterText(find.byType(EditableText).last, '/swift');
    await settle(t);
    expect(_says('SwiftGo Logistics Ltd'), findsOneWidget, reason: 'told apart by its company');
    await press(t, _says('SwiftGo Logistics Ltd'));
    expect(_says('A rider picks it up'), findsOneWidget);
    expect(w.posts('/open'), hasLength(1));
    await drain(t);
  });

  testWidgets('a repeated payment is an owner’s to agree to and stop', (t) async {
    final plan = {
      'id': 'g1', 'handle': 'swiftgo', 'app': 'SwiftGo', 'colour': 'teal', 'for': 'Monthly plan', 'to': 'SwiftGo Logistics Ltd', 'by': 'date', 'amount_kobo': 1500000, 'every': 'month', 'often': 'Every month', 'on': 'on the 15th', //
      'state': 'asked', 'first': {'on': '2027-01-15', 'amount_kobo': 1500000, 'covers': '2027-02-14'}, 'next': {'on': '2027-02-15', 'amount_kobo': 1500000}, 'last': '2027-12-15', 'shop': true, 'may_agree': false,
    };
    final w = _World(owner: false, cards: [_card('agree', {'agree': plan})]);
    w.api.routes['POST /v1/business/app-agreements/g1/ask-owner'] = (_) => http.Response('', 204);
    w.api.routes['GET /v1/business/app-agreements/g1'] = (_) => {'agreement': {...plan, 'state': 'agreed', 'agreed_at': '2027-01-15T09:00:00Z', 'payments': <Object>[]}};
    await w.chat(t);
    expect(_says('We tell the owners a day before each one.'), findsOneWidget);
    expect(find.text('Agree'), findsNothing);
    await looks(t, 'app-inside-agree');
    await press(t, find.text('Ask the owner'));
    expect(find.text('The owner has been asked'), findsOneWidget);
    await w.show(t, AgreementPage(key: UniqueKey(), auth: w.auth, id: 'g1', name: 'SwiftGo', now: () => _at));
    expect(find.text('An owner of the business can skip one or stop these payments.'), findsOneWidget);
    expect(find.widgetWithText(TkTextButton, 'Stop these payments'), findsNothing);
    await drain(t);
  });

  testWidgets('the phone’s text twice its size, on a narrow phone: nothing is cut off', (t) async {
    final w = _World(cards: [_card('not_yours', {'trouble': 'staff'}), _pay('approval', {'waits_for': ['Amaka Obi', 'Tolu Ade']}), _pay('paid', {'paid_at': '2027-01-15T08:52:00Z', 'paid_by': 'Tunde Bello', 'approved_by': 'Amaka Obi'})], apps: []);
    w.api.routes['GET /v1/business/apps/swiftgo'] = (_) => {'app': _app()};
    w.api.routes['GET /v1/business/apps/swiftgo/sent'] = (_) => {
      'customer': <String, Object>{},
      'sent': [{'id': 's1', 'title': '20 cartons to Lagos', 'state': 'done', 'at': '2027-01-15T08:21:00Z', 'by': 'Tunde Bello', 'amount_kobo': 6800000, 'approved_by': 'Amaka Obi'}],
    };
    t.platformDispatcher.textScaleFactorTestValue = 2;
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    Future<void> narrow(Widget page) async {
      phone(t, 2400);
      t.view.physicalSize = const Size(360, 2400);
      await t.pumpWidget(TaskiemApp(key: UniqueKey(), mode: TkMode.light, home: page));
      await settle(t);
    }

    await narrow(TaskiemScreen(data: TaskiemData(ChatsData(w.auth, now: () => _at), follow: false), app: 'swiftgo'));
    await press(t, find.text('Choose who can use it'));
    await press(t, find.text('Tunde Bello').last);
    expect(find.text('Can use the SwiftGo PIN'), findsOneWidget);
    await looks(t, 'app-inside-who-large');
    await narrow(AppPage(auth: w.auth, handle: 'swiftgo', name: 'SwiftGo', colour: 'teal', now: () => _at));
    expect(find.text('What it was used for'), findsOneWidget);
    await looks(t, 'app-inside-page-large');
    await drain(t);
  });

  testWidgets('who uses it, and what for, that cannot be read: said, and asked for again', (t) async {
    final w = _World();
    final people = w.api.routes['GET /v1/business/apps/swiftgo/people']!;
    w.api.routes['GET /v1/business/apps/swiftgo/people'] = (_) => http.Response('{"error":"down"}', 500);
    w.api.routes['GET /v1/business/apps/swiftgo/sent'] = (_) => http.Response('{"error":"down"}', 500);
    await w.show(t, AppPage(auth: w.auth, handle: 'swiftgo', name: 'SwiftGo', colour: 'teal', now: () => _at), height: 1100);
    expect(_says('Press to try again'), findsOneWidget);
    expect(find.text('Could not be read'), findsOneWidget);
    await expectPressable(t);
    await snap(t, 'app-inside-not-read');
    w.api.routes['GET /v1/business/apps/swiftgo/people'] = people;
    w.api.routes['GET /v1/business/apps/swiftgo/sent'] = (_) => {'customer': <String, dynamic>{}, 'sent': <Object>[]};
    await press(t, _says('Press to try again'));
    await press(t, find.text('Could not be read'));
    expect(_says('Press to try again'), findsNothing);
    expect(find.text('Nothing yet'), findsOneWidget);
    await drain(t);
  });

  testWidgets('its link: for the business, or on You', (t) async {
    final w = _World();
    phone(t, 844);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Builder(builder: (context) => Center(child: TkTextButton(label: 'Link', onTap: () => openAppLink(context, w.auth, 'swiftgo', shopChat: (app) => TaskiemScreen(data: TaskiemData(ChatsData(w.auth, now: () => _at), follow: false), app: app)))))));
    await settle(t);
    await press(t, find.text('Link'));
    expect(find.text('Use it on You'), findsOneWidget);
    await looks(t, 'app-inside-link');
    await press(t, find.text('Use it in $_shop'));
    expect(_says('Add SwiftGo to $_shop?'), findsOneWidget);
    await drain(t);
  });
}
