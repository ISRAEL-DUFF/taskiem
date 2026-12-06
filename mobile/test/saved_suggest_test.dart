// Smartos phase 4, suggestions (docs/spec/saved-smart-objects.md, "As
// built: phase 4"; lib/chat/saved_suggest.dart): on the Saved page, one
// person's saved things offered for grouping, Not now and Group, for the
// business's and the person's own; after paying a new account, "Add this
// account to @adeyemi?" on the payment, Add it and No, and on its line in
// the chat. Pictured light and dark.

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/pay_diary.dart';
import 'package:taskiem/chat/pay_sheet.dart';
import 'package:taskiem/chat/saved_accounts.dart';
import 'package:taskiem/chat/saved_suggest.dart';
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/kit/sheet.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, chat, conversation, drain, phone, press, settle;
import 'pay_test.dart' show payment;
import 'saved_stub.dart' show savedThing;
import 'support.dart' show loadFonts;

Map<String, dynamic> thing(String id, String name, String title, String kind, String hint) => {'id': id, 'name': name, 'title': title, 'kind': kind, 'hint': hint};

final _adeyemi = {
  'key': 'a1,a2',
  'name': 'adeyemi',
  'title': 'Adeyemi',
  'things': [thing('a2', 'ade-gtb', 'Adeyemi GTB', 'bank_account', 'GTBank ••6789'), thing('a1', 'adeyemi', 'Adeyemi', 'person', '0803 ••4567')],
  'words': 'Adeyemi GTB and Adeyemi look like the same person. Group them under @adeyemi?',
};

final _mumInto = {
  'key': 'm1,s1',
  'name': 'mum',
  'title': 'Mum',
  'into': thing('s1', 'mum', 'Mum', 'smart', 'MTN · home'),
  'things': [thing('m1', 'mum-opay', 'Mum Opay', 'bank_account', 'Opay ••5485')],
  'words': 'Mum Opay looks like one of Mum’s. Add it to @mum?',
};

/// A Saved page (the business's, or the person's own) with two offers.
Api saved({bool mine = false}) {
  final api = conversation(c: chat());
  final base = mine ? '/v1/me/saved' : '/v1/saved';
  final owner = mine ? 'mine' : 'business';
  var offers = [_adeyemi, _mumInto];
  api.routes['GET $base'] = (_) => {
    'saved': [
      savedThing('a1', owner, 'person', 'adeyemi', 'Adeyemi', '0803 ••4567', {'phone': '0803 ••4567'}),
      savedThing('a2', owner, 'bank_account', 'ade-gtb', 'Adeyemi GTB', 'GTBank ••6789', {'bank_name': 'Guaranty Trust Bank', 'account_number': '••6789'}, accountName: 'ADEYEMI BOLA'),
    ],
    'limit': 2000,
    'can_check': false,
  };
  api.routes['GET /v1/saved/provider'] = (_) => {'owner': true, 'connected': {'channel': 'iswallet/taskiem', 'name': 'Your Taskiem wallet', 'wallet': true}};
  api.routes['GET ${mine ? '/v1/me/saved-kinds' : '/v1/saved-kinds'}'] = (_) => {'kinds': <Object>[], 'limit': 40, 'starters': <Object>[], 'to_change': true};
  api.routes['GET $base/suggestions'] = (_) => {'suggestions': offers};
  api.routes['POST $base/suggestions/dismiss'] = (r) {
    offers = [for (final o in offers) if (o['key'] != api.body(r)['key']) o];
    return http.Response('', 204);
  };
  api.routes['POST $base/suggestions/group'] = (r) {
    offers = [for (final o in offers) if (o['key'] != api.body(r)['key']) o];
    return answer({'saved': savedThing('g1', owner, 'smart', 'adeyemi', 'Adeyemi', 'GTB · MTN', {})}, 201);
  };
  return api;
}

void main() {
  setUpAll(loadFonts);

  for (final mine in [false, true]) {
    testWidgets('one person’s saved things offered: Not now, then Group (${mine ? 'mine' : 'the business’s'})', (t) async {
      phone(t);
      final api = saved(mine: mine);
      final base = mine ? '/v1/me/saved' : '/v1/saved';
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(permissions: ['saved.manage'], personal: mine), mine: mine)));
      await settle(t);
      // Each a quiet note: the server's words, in two lines.
      expect(find.text('Adeyemi GTB and Adeyemi look like the same person.'), findsOneWidget);
      expect(find.text('Group them under @adeyemi?'), findsOneWidget);
      expect(find.text('Mum Opay looks like one of Mum’s.'), findsOneWidget);
      expect(find.text('Add it to @mum?'), findsOneWidget);
      expect(find.text('Group'), findsOneWidget);
      expect(find.text('Add'), findsOneWidget);
      if (!mine) await looks(t, 'saved-suggestions');

      // Not now: gone, and remembered by the server.
      await press(t, find.text('Not now').last);
      expect(api.body(api.sent('POST', '$base/suggestions/dismiss').single), {'key': 'm1,s1'});
      expect(find.text('Add it to @mum?'), findsNothing);

      // Group: done, said, and the list read again.
      final reads = api.sent('GET', base).length;
      await press(t, find.text('Group'));
      expect(api.body(api.sent('POST', '$base/suggestions/group').single), {'key': 'a1,a2'});
      expect(find.text('Grouped under @adeyemi'), findsOneWidget);
      expect(find.text('Group them under @adeyemi?'), findsNothing);
      expect(api.sent('GET', base).length, greaterThan(reads));
      await drain(t);
    });
  }

  testWidgets('one who may not manage the business’s saved things is offered nothing', (t) async {
    phone(t);
    final api = saved();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(permissions: const [], personal: false), mine: false)));
    await settle(t);
    expect(find.text('Group them under @adeyemi?'), findsNothing);
    expect(api.sent('GET', '/v1/saved/suggestions'), isEmpty);
    await drain(t);
  });

  Map<String, dynamic> paid(String id) => {
    ...payment(id, status: 'paid', payee: 'Account ••5485', name: 'BELLO ADEYEMI', first: true),
    'saved_id': null,
    'bank_name': 'Access Bank',
    'route': 'bank',
    'tell_payee': false,
    'send_receipt': false,
    'may_tell': false,
  };
  final offer = {
    'payment': 'p7',
    'into': thing('s1', 'adeyemi', 'Adeyemi', 'smart', 'GTB · MTN'),
    'smart': true,
    'label': 'Access',
    'new_name': 'adeyemi-access',
    'words': 'Add this account to @adeyemi?',
    'sub': 'As @adeyemi-access, beside Adeyemi’s other things.',
  };

  testWidgets('a paid payment to a new account: Add this account to @adeyemi?, Add it', (t) async {
    phone(t);
    final api = conversation(c: chat());
    api.routes['GET /v1/payments/p7/add-to-saved'] = (_) => {'offer': offer};
    api.routes['POST /v1/payments/p7/add-to-saved'] = (_) => answer({
      'saved': savedThing('s1', 'business', 'smart', 'adeyemi', 'Adeyemi', 'GTB · MTN · Access', {}),
      'added': savedThing('x1', 'business', 'bank_account', 'adeyemi-access', 'BELLO ADEYEMI', 'Access Bank ••5485', {}),
    }, 201);
    final auth = api.auth(permissions: ['money.pay', 'saved.manage'], personal: false);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: auth, payment: Payment.fromJson(paid('p7')))))));
    await settle(t);
    expect(find.text('Add this account to @adeyemi?'), findsOneWidget);
    expect(find.text('As @adeyemi-access, beside Adeyemi’s other things.'), findsOneWidget);
    await looks(t, 'pay-add-to-saved');
    await press(t, find.text('Add it'));
    expect(api.body(api.sent('POST', '/v1/payments/p7/add-to-saved').single), {'answer': 'yes'});
    expect(find.text('Added to @adeyemi'), findsOneWidget);
    expect(find.text('As @adeyemi-access, for next time'), findsOneWidget);
    await looks(t, 'pay-add-to-saved-done');
    await drain(t);
  });

  testWidgets('No: the offer goes; in the chat, the line carries it', (t) async {
    phone(t);
    final api = conversation(c: chat());
    api.routes['GET /v1/payments/p7'] = (_) => {'payment': paid('p7')};
    api.routes['GET /v1/payments/p7/add-to-saved'] = (_) => {'offer': offer};
    api.routes['POST /v1/payments/p7/add-to-saved'] = (_) => http.Response('', 204);
    // Nothing offered: nothing shown.
    api.routes['GET /v1/payments/p8'] = (_) => {'payment': paid('p8')};
    api.routes['GET /v1/payments/p8/add-to-saved'] = (_) => <String, Object>{};
    final auth = api.auth(permissions: ['money.pay', 'saved.manage'], personal: false);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: TkPageScreen(
          title: 'Your Taskiem chat',
          children: [
            PayDiaryLine(auth: auth, words: 'Paid BELLO ADEYEMI ₦20,000 (other) · Access Bank ••5485', when: 'You, 10:42', payment: 'p7'),
            PayDiaryLine(auth: auth, words: 'Paid TOLU ADEWALE ₦5,000 (other) · Access Bank ••1234', when: 'You, 10:43', payment: 'p8'),
          ],
        ),
      ),
    );
    await settle(t);
    expect(find.text('Add this account to @adeyemi?'), findsOneWidget);
    await looks(t, 'pay-diary-add-to');
    await press(t, find.text('No'));
    expect(api.body(api.sent('POST', '/v1/payments/p7/add-to-saved').single), {'answer': 'no'});
    expect(find.text('Add this account to @adeyemi?'), findsNothing);
    await drain(t);
  });

  // Phase 4 review fixes: never offered while it is on its way; the
  // offer shown is let go when the payment fails; a refused answer lets
  // the note go; Add it and No say the @name to screen readers; a name
  // the bank could not check just now is said once added.
  testWidgets('on its way: no offer; paid: offered; then failed: let go', (t) async {
    phone(t);
    final api = conversation(c: chat());
    var status = 'sending';
    api.routes['GET /v1/payments/p7'] = (_) => {'payment': {...paid('p7'), 'status': status}};
    api.routes['GET /v1/payments/p7/add-to-saved'] = (_) => {'offer': offer};
    final auth = api.auth(permissions: ['money.pay', 'saved.manage'], personal: false);
    final key = GlobalKey();
    Widget page() => TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(
        title: 'Your Taskiem chat',
        children: [PayDiaryLine(key: key, auth: auth, words: 'Paid BELLO ADEYEMI ₦20,000 (other) · Access Bank ••5485', when: 'You, 10:42', payment: 'p7')],
      ),
    );
    await t.pumpWidget(page());
    await settle(t);
    expect(api.sent('GET', '/v1/payments/p7/add-to-saved'), isEmpty);
    expect(find.text('Add this account to @adeyemi?'), findsNothing);
    // Asked again in a while: paid now.
    status = 'paid';
    await t.pump(const Duration(seconds: 16));
    await settle(t);
    expect(find.text('Add this account to @adeyemi?'), findsOneWidget);
    expect(find.bySemanticsLabel('Add it to @adeyemi'), findsOneWidget);
    expect(find.bySemanticsLabel('No, not to @adeyemi'), findsOneWidget);
    // Sent back by the bank: opened again, the offer is let go.
    status = 'failed';
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(page());
    await settle(t);
    expect(find.text('Add this account to @adeyemi?'), findsNothing);
    await drain(t);
  });

  testWidgets('Add it refused as changed: the note goes; added with the name not checked, said', (t) async {
    phone(t);
    final api = conversation(c: chat());
    var refuse = true;
    api.routes['GET /v1/payments/p7/add-to-saved'] = (_) => {'offer': offer};
    api.routes['POST /v1/payments/p7/add-to-saved'] = (_) => refuse
        ? answer({'error': 'That is not offered any more: look again.', 'code': 'changed'}, 409)
        : answer({
            'saved': savedThing('s1', 'business', 'smart', 'adeyemi', 'Adeyemi', 'GTB · MTN · Access', {}),
            'added': savedThing('x1', 'business', 'bank_account', 'adeyemi-access', 'BELLO ADEYEMI', 'Access Bank ••5485', {}),
            'check_problem': 'the bank did not answer',
          }, 201);
    final auth = api.auth(permissions: ['money.pay', 'saved.manage'], personal: false);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: auth, payment: Payment.fromJson(paid('p7')))))));
    await settle(t);
    await press(t, find.text('Add it'));
    expect(find.text('Add this account to @adeyemi?'), findsNothing);
    await drain(t);
    refuse = false;
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => showTkSheet<Payment>(c, (_) => PaymentSheet(auth: auth, payment: Payment.fromJson(paid('p7')))))));
    await settle(t);
    await press(t, find.text('Add it'));
    expect(find.text('As @adeyemi-access. Name not checked yet: the bank did not answer'), findsOneWidget);
    await drain(t);
  });

  test('an offer’s words in two lines', () {
    expect(offerLines('Adeyemi GTB and Adeyemi look like the same person. Group them under @adeyemi?'), ('Adeyemi GTB and Adeyemi look like the same person.', 'Group them under @adeyemi?'));
    expect(offerLines('Add this account to @adeyemi?'), ('Add this account to @adeyemi?', ''));
  });
}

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
