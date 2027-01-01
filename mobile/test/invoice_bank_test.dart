// A business's own bank account on its invoices (docs/spec/invoice-bank-account.md):
// set in Invoice settings with the passkey and shown on its row; taken off;
// read only for someone who is not an owner; a customer's invoice card
// offering it (Pay by transfer shows the account, with Copy); a payment
// paid into it from a wallet worded on the business's invoice.

import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/passkey.dart' show passkeys;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/invoice_bank.dart';
import 'package:taskiem/chat/invoices_page.dart';
import 'package:taskiem/chat/my_chat.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'passkey_test.dart' show FakePasskeys;
import 'pay_in_chat_fakes.dart';
import 'pay_test.dart' show payment;
import 'support.dart';

http.Response _ok(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});

Map<String, dynamic> _account({bool inUse = true, bool checked = true}) => {
  'bank_name': 'Guaranty Trust Bank',
  'bank_code': '058',
  'account_number': '0123456789',
  'account_name': 'ADA STORES LIMITED',
  'name_checked': checked,
  'in_use': inUse,
  'set_at': '2026-12-18T09:00:00Z',
};

final _stepUp = {
  'error': 'Confirm it is you.',
  'step_up': 'required',
  'methods': ['passkey', 'totp'],
  'operation': 'invoice.bank_account',
  'target': 'T1',
};

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

Finder _label(String start) => find.bySemanticsLabel(RegExp('^${RegExp.escape(start)}'));

Future<void> _press(WidgetTester t, String label) async {
  final f = _label(label);
  await t.ensureVisible(f.last);
  await t.pump();
  await t.tap(f.last);
  await _settle(t);
}

void main() {
  setUpAll(loadFonts);

  test('the words: the row, the short account, a payment paid into it', () {
    expect(bankAccountLine(null), 'For customers to pay into when nothing else is set up');
    expect(bankAccountLine({'bank_name': 'GTBank', 'account_number': '0123456789', 'account_name': 'Ada Stores Limited'}), 'GTBank ••6789 · Ada Stores Limited');
    expect(paidIntoOwnBank({'connection': 'taskiem/wallet_to_bank'}), isTrue);
    expect(paidIntoOwnBank({'connection': 'iswallet/taskiem', 'method': 'transfer'}), isTrue);
    expect(paidIntoOwnBank({'connection': 'iswallet/taskiem', 'method': 'wallet'}), isFalse);
    final w = ownBankPaymentWords({'payer': 'Tolu Bello'}, {'bank_name': 'GTBank', 'account_number': '0123456789'});
    expect(w.how, 'From Tolu’s Taskiem wallet');
    expect(w.into, 'Into GTBank ••6789');
    expect(ownBankPaymentWords({'payer': ''}, null).into, 'Into your bank account');
  });

  /// Invoice settings, as [roles], with the account [account] (null none).
  Future<({List<String> sent, ChatsData chats})> settings(
    WidgetTester t, {
    Map<String, dynamic>? account,
    List<String> roles = const ['owner'],
    String from = 'iswallet/taskiem',
    TkMode mode = TkMode.light,
    http.Response? Function(http.Request req)? put,
    bool large = false,
  }) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    var now = account;
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          final p = req.url.path;
          if (p == '/v1/invoice-settings' && req.method == 'GET') {
            return _ok({'prefix': 'INV-', 'next_number': 43, 'connection': 'main', 'fee_paid_by': 'business', 'allow_part_payments': false, 'auto_match': false});
          }
          if (p == bankAccountPath && req.method == 'GET') return _ok({'bank_account': now});
          if (p == '/v1/banks') {
            return _ok({
              'banks': [
                {'code': from.isEmpty ? '' : '044', 'name': 'Access Bank'},
                {'code': from.isEmpty ? '' : '058', 'name': 'Guaranty Trust Bank'},
              ],
              'from': from,
            });
          }
          if (p == '/v1/name-check') return _ok({'account_name': 'ADA STORES LIMITED', 'via': from});
          if (p == '/v1/me/step-up/options') {
            sent.add('OPTIONS ${req.body}');
            return _ok({
              'publicKey': {'challenge': 'ch', 'rpId': 'taskiem.example', 'userVerification': 'required'},
            });
          }
          if (p == bankAccountPath) {
            final body = (jsonDecode(req.body.isEmpty ? '{}' : req.body) as Map).cast<String, dynamic>();
            sent.add('${req.method} ${jsonEncode({...body, if (body['passkey'] != null) 'passkey': 'yes'})}');
            if (body['passkey'] == null && body['totp'] == null) return _ok(_stepUp, 403);
            if (put?.call(req) case final r?) return r;
            if (req.method == 'DELETE') {
              now = null;
              return _ok({'bank_account': null});
            }
            now = {..._account(), 'bank_code': body['bank_code'] ?? '', 'account_number': body['account_number']};
            return _ok({'bank_account': now});
          }
          return null;
        },
      ),
      now: () => f.at,
    );
    chats.auth.me = Me.fromJson({...f.json('/v1/me'), 'roles': roles});
    final home = TaskiemApp(mode: mode, home: InvoiceSettingsPage(auth: chats.auth));
    if (large) {
      // Large text on a small phone: the row, then its sheet, nothing cut
      // off and all pressable.
      await expectLargeText(t, home, drive: (t) async {
        await _settle(t);
        await expectPressable(t);
        await _press(t, 'Your bank account');
      });
      return (sent: sent, chats: chats);
    }
    await t.pumpWidget(home);
    await _settle(t);
    return (sent: sent, chats: chats);
  }

  testWidgets('an owner sets the bank account: the bank, the number, the bank’s name; saved with the passkey and shown', (t) async {
    final keys = FakePasskeys();
    final was = passkeys;
    passkeys = keys;
    addTearDown(() => passkeys = was);
    final s = await settings(t);
    expect(find.text('Your bank account'), findsOneWidget);
    expect(find.text('For customers to pay into when nothing else is set up'), findsOneWidget);
    await snap(t, 'bank-settings-none');
    await _press(t, 'Your bank account');
    expect(find.text('Save with passkey'), findsOneWidget);
    expect(find.text('Take it off'), findsNothing, reason: 'nothing to take off yet');
    await _press(t, 'Bank');
    expect(find.text('Choose a bank'), findsOneWidget, reason: 'the bank picker of Send money');
    await t.tap(find.text('Guaranty Trust Bank'));
    await _settle(t);
    await t.enterText(find.descendant(of: _label('Account number'), matching: find.byType(EditableText)), '0123456789');
    await _settle(t);
    expect(find.text('ADA STORES LIMITED'), findsOneWidget, reason: 'the bank’s name, asked through the payments connection');
    expect(find.text('Account name (optional)'), findsNothing);
    await snap(t, 'bank-sheet');
    await _press(t, 'Save with passkey');
    expect(s.sent.first, 'PUT {"bank_name":"Guaranty Trust Bank","bank_code":"058","account_number":"0123456789"}', reason: 'asked first with no proof');
    expect(s.sent[1], contains('"operation":"invoice.bank_account"'));
    expect(s.sent[1], contains('"target":"T1"'));
    expect(s.sent.last, 'PUT {"bank_name":"Guaranty Trust Bank","bank_code":"058","account_number":"0123456789","passkey":"yes"}');
    expect(keys.asked, hasLength(1));
    expect(find.text('Save with passkey'), findsNothing, reason: 'the sheet closed');
    expect(find.text('Guaranty Trust Bank ••6789 · ADA STORES LIMITED'), findsOneWidget);
    expect(find.text('In use'), findsOneWidget);
    expect(find.text('Bank account saved'), findsOneWidget);
    await snap(t, 'bank-settings-set');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('no payments connection: the name typed; the server’s words when it refuses', (t) async {
    final keys = FakePasskeys();
    final was = passkeys;
    passkeys = keys;
    addTearDown(() => passkeys = was);
    var refuse = true;
    final s = await settings(
      t,
      from: '',
      put: (req) => refuse ? _ok({'error': 'The bank did not answer just now. Type the name on the account to save it now.', 'code': 'provider'}, 502) : null,
    );
    await _press(t, 'Your bank account');
    await _press(t, 'Bank');
    await t.tap(find.text('Access Bank'));
    await _settle(t);
    await t.enterText(find.descendant(of: _label('Account number'), matching: find.byType(EditableText)), '0123456789');
    await _settle(t);
    expect(find.text('Account name'), findsOneWidget, reason: 'the name cannot be asked: the owner types it');
    await _press(t, 'Save with passkey');
    expect(find.text('Type the name on the account, as your bank shows it.'), findsOneWidget);
    expect(s.sent, isEmpty);
    await t.enterText(find.descendant(of: _label('Account name'), matching: find.byType(EditableText)), 'Ada Stores Limited');
    await _settle(t);
    await _press(t, 'Save with passkey');
    expect(s.sent.last, contains('"account_name":"Ada Stores Limited"'));
    expect(s.sent.last, isNot(contains('bank_code')), reason: 'a list by name alone has no codes');
    expect(find.textContaining('The bank did not answer just now'), findsOneWidget, reason: 'the server’s words, the sheet still open');
    refuse = false;
    await _press(t, 'Save with passkey');
    expect(find.text('Save with passkey'), findsNothing);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('an owner takes it off, after yes and the passkey', (t) async {
    final keys = FakePasskeys();
    final was = passkeys;
    passkeys = keys;
    addTearDown(() => passkeys = was);
    final s = await settings(t, account: _account(inUse: false));
    expect(find.text('Guaranty Trust Bank ••6789 · ADA STORES LIMITED'), findsOneWidget);
    expect(find.text('Not in use'), findsOneWidget);
    expect(find.text('Your payments connection takes invoices'), findsOneWidget);
    await _press(t, 'Your bank account');
    expect(find.text('ADA STORES LIMITED'), findsOneWidget, reason: 'the number kept: its name asked again');
    await _press(t, 'Take it off');
    expect(find.text('Take off your bank account?'), findsOneWidget);
    expect(s.sent, isEmpty, reason: 'asked first');
    await t.tap(find.text('Take it off').last);
    await _settle(t);
    expect(s.sent.first, 'DELETE {}');
    expect(s.sent.last, 'DELETE {"passkey":"yes"}');
    expect(find.text('For customers to pay into when nothing else is set up'), findsOneWidget);
    expect(find.text('Bank account taken off'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the passkey closed: nothing changed, said so', (t) async {
    final keys = FakePasskeys()..cancel = true;
    final was = passkeys;
    passkeys = keys;
    addTearDown(() => passkeys = was);
    final s = await settings(t, account: _account());
    await _press(t, 'Your bank account');
    await _press(t, 'Save with passkey');
    // Closed the passkey: the server also takes a code, so it is asked.
    expect(find.text('Confirm it is you'), findsOneWidget);
    await t.enterText(find.descendant(of: _label('Code from your authenticator'), matching: find.byType(EditableText)), '123456');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Confirm'));
    await _settle(t);
    expect(s.sent.last, contains('"totp":"123456"'));
    expect(find.text('Save with passkey'), findsNothing);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('someone not an owner sees the row, read only', (t) async {
    await settings(t, account: _account(), roles: const ['manager']);
    expect(find.text('Guaranty Trust Bank ••6789 · ADA STORES LIMITED'), findsOneWidget);
    expect(_label('Your bank account, Guaranty Trust Bank ••6789 · ADA STORES LIMITED, In use, Only an owner changes it'), findsOneWidget);
    await t.tap(find.text('Your bank account'));
    await _settle(t);
    expect(find.text('Save with passkey'), findsNothing);
  });

  testWidgets('dark: the row and the sheet', (t) async {
    final keys = FakePasskeys();
    final was = passkeys;
    passkeys = keys;
    addTearDown(() => passkeys = was);
    await settings(t, account: _account(), mode: TkMode.dark);
    await snap(t, 'bank-settings-dark');
    await _press(t, 'Your bank account');
    await snap(t, 'bank-sheet-dark');
    expect(find.text('Take it off'), findsOneWidget);
  });

  testWidgets('at large text on a small phone: the row and the sheet', (t) async {
    final s = await settings(t, account: _account(inUse: false), large: true);
    expect(find.text('Save with passkey'), findsOneWidget);
    expect(s.sent, isEmpty);
  });

  group('a customer’s invoice card', () {
    Map<String, Object?> bankInvoice() {
      final m = invoiceMessage(ways: const ['bank', 'wallet']);
      final card = (m['card'] as Map<String, Object?>)..['bank_account'] = {'bank_name': 'GTBank', 'account_number': '0123456789', 'account_name': 'Ada Stores Limited'};
      return {...m, 'card': card};
    }

    testWidgets('at large text on a small phone: the account under the card', (t) async {
      final api = personChatApi(() => [bankInvoice()]);
      await expectLargeText(
        t,
        TaskiemApp(mode: TkMode.light, home: MyChatScreen(data: MyChatData(api.auth(), 'c1', follow: false, now: () => personAt))),
        drive: (t) async {
          await _settle(t);
          await _press(t, 'Pay by transfer');
        },
      );
      expect(find.text('0123 456 789'), findsOneWidget);
      await t.pumpWidget(const SizedBox());
      await t.pump(const Duration(seconds: 7));
    });

    for (final mode in [TkMode.light, TkMode.dark]) {
      testWidgets('Pay from my wallet into their bank account: the confirm says so (${mode.name})', (t) async {
        t.view.physicalSize = const Size(390, 1600);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);
        final api = personChatApi(() => [bankInvoice()]);
        api.routes['POST /v1/me/payments'] = (_) => _ok({
          'payment': {
            ...payment('p9', payee: 'Ada’s Kitchen', name: 'Ada Stores Limited', bank: 'GTBank', account: '••6789', kobo: 8500000, purpose: 'other'),
            'personal': true,
            'route': 'bank',
            'fee_quote_kobo': 1000,
            'pays': {'kind': 'invoice', 'title': 'Invoice INV-0031 from Ada’s Kitchen', 'business_id': 'b1', 'reference': 'I31', 'chat_id': 'c1', 'settled': false, 'own_bank': true},
          },
        }, 201);
        api.routes['GET /v1/me/chats/c1/invoices/I31/transfer'] = (_) => {...personTransfer(state: 'none'), 'pay_from_wallet': true};
        api.routes['POST /v1/me/payments/p9/confirm'] = (_) => _ok({'error': 'Confirm it with your PIN.', 'code': 'step_up', 'step_up': 'required', 'methods': ['pin', 'passkey'], 'pin_limit_kobo': 10000000}, 403);
        await t.pumpWidget(TaskiemApp(mode: mode, home: MyChatScreen(data: MyChatData(api.auth(), 'c1', follow: false, now: () => personAt))));
        await _settle(t);
        await _press(t, 'Pay from my wallet');
        expect(api.sent('POST', '/v1/me/payments'), hasLength(1));
        expect(find.text('To Ada Stores Limited'), findsOneWidget);
        expect(find.text('GTBank ••6789 · their bank account'), findsOneWidget);
        expect(find.text('A bank transfer: the invoice is marked paid and you get a receipt as soon as it goes through.'), findsOneWidget);
        expect(find.text('Invoice INV-0031 from Ada’s Kitchen'), findsOneWidget);
        await snap(t, 'bank-wallet-confirm-${mode.name}');
        await t.pumpWidget(const SizedBox());
        await t.pump(const Duration(seconds: 7));
      });

      testWidgets('ways_to_pay bank: Pay by transfer shows the account with Copy, no number asked (${mode.name})', (t) async {
        t.view.physicalSize = const Size(390, 1600);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);
        String? copied;
        t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, (call) async {
          if (call.method == 'Clipboard.setData') copied = (call.arguments as Map)['text'] as String;
          return null;
        });
        addTearDown(() => t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, null));
        final api = personChatApi(() => [bankInvoice()]);
        await t.pumpWidget(TaskiemApp(mode: mode, home: MyChatScreen(data: MyChatData(api.auth(), 'c1', follow: false, now: () => personAt))));
        await _settle(t);
        expect(_label('Pay by transfer'), findsOneWidget);
        expect(_label('Pay from my wallet'), findsOneWidget, reason: 'it stays');
        expect(find.text('0123 456 789'), findsNothing);
        await snap(t, 'bank-card-${mode.name}');
        await _press(t, 'Pay by transfer');
        expect(api.sent('POST', '/v1/me/chats/c1/invoices/I31/transfer'), isEmpty, reason: 'no one-time number');
        expect(find.text('0123 456 789'), findsOneWidget);
        expect(find.text('GTBank'), findsOneWidget);
        expect(find.text('Ada Stores Limited'), findsOneWidget);
        expect(find.text('₦85,000'), findsWidgets);
        expect(find.text('Put INV-0031 in the transfer’s description, so Ada’s Kitchen knows it is for this invoice.'), findsOneWidget);
        await snap(t, 'bank-card-open-${mode.name}');
        await _press(t, 'Copy the account number');
        expect(copied, '0123456789');
        expect(_label('Pay from my wallet'), findsOneWidget);
        await t.pumpWidget(const SizedBox());
        await t.pump(const Duration(seconds: 7));
      });
    }
  });

  testWidgets('the business’s invoice: paid from a wallet into its own account, as drawn', (t) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 2400);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final x = {
      'id': 'I42',
      'number': 'INV-0042',
      'status': 'paid',
      'kind': 'invoice',
      'customer': {'name': 'Tolu Bello', 'phone': '+234*******567', 'email': '', 'key': 'phone:x'},
      'lines': [
        {'description': 'Party tray', 'quantity': 1, 'unit_kobo': 4500000},
      ],
      'amendments': <Object>[],
      'total_kobo': 4500000,
      'paid_kobo': 4500000,
      'due_kobo': 0,
      'created_at': '2026-12-18T09:00:00Z',
      'sent_at': '2026-12-18T09:05:00Z',
      'connection': 'main',
      'fee_paid_by': 'business',
      'allow_part_payments': false,
      'payments': [
        {
          'id': 'P1',
          'payment_id': 'pay-1',
          'amount_kobo': 4500000,
          'how': 'exact',
          'connection': 'taskiem/wallet_to_bank',
          'method': 'transfer',
          'payer': 'Tolu Bello',
          'receipt_number': 'R-0019',
          'created_at': '2026-12-18T09:42:00Z',
        },
      ],
    };
    final chats = ChatsData(
      f.auth(
        also: (req) async => switch (req.url.path) {
          '/v1/invoices/INV-0042' => _ok({'invoice': x}),
          '/v1/invoices/I42/claims' => _ok({'claims': <Object>[]}),
          bankAccountPath => _ok({'bank_account': _account()}),
          _ => null,
        },
      ),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: InvoicePage(auth: chats.auth, id: 'INV-0042', follow: false)));
    await _settle(t);
    final row = find.text('From Tolu’s Taskiem wallet');
    expect(row, findsOneWidget);
    expect(find.textContaining('Into Guaranty Trust Bank ••6789 · 18 Dec 2026, 10:42'), findsOneWidget);
    expect(find.textContaining('Paid into the account Taskiem gave'), findsNothing);
    await t.ensureVisible(row);
    await snap(t, 'bank-invoice-paid');
  });
}
