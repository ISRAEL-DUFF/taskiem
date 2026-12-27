// Payouts (docs/spec/reconciliation-plan.md, R1; the web's
// payouts.test.ts and money-payouts.spec.ts): what each payment company
// says it paid to the bank, what it holds, one payout with its sales, and
// "I didn't get this" with the message to send.

import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/payouts_page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

final _now = DateTime.utc(2026, 12, 24, 12);

Map<String, dynamic> _payout(String id, {String name = 'Paystack', String status = 'paid', int net = 9820000, String at = '2026-12-22T00:00:00Z', String to = 'bank', bool late = false, int payments = 2, int unheard = 0}) => {
  'id': id,
  'channel': '${name.toLowerCase()}/main',
  'name': name,
  'payout_id': '30900$id',
  'status': status,
  'net_kobo': net,
  'taken_kobo': 0,
  'currency': 'NGN',
  'destination': to,
  'settled_at': at,
  'late': late,
  'payments': payments,
  'unheard': unheard,
};

final _paid = {..._payout('24', unheard: 1), 'gross_kobo': 10000000, 'fee_kobo': 150000, 'taken_kobo': 30000};

void main() {
  setUpAll(loadFonts);

  test('how a payout is said', () {
    expect(payoutState(_paid).label, 'Paid');
    expect(payoutState({..._paid, 'missing_at': '2026-12-23T09:00:00Z'}), (label: 'You didn’t get it', tone: PayoutTone.danger));
    expect(payoutState(_payout('1', status: 'pending')).label, 'On its way');
    expect(payoutState(_payout('1', status: 'pending', late: true)).label, 'Late');
    expect(payoutState(_payout('1', status: 'unknown')).label, 'Not known yet');
    expect(payoutHead(_paid), 'Paystack paid this to your bank on 22 Dec 2026.');
    for (final s in ['pending', 'failed', 'unknown']) {
      expect(payoutHead(_payout('1', status: s)), isNot(contains('paid this to')), reason: s);
    }
    final balance = _payout('1', name: 'Flutterwave', to: 'balance');
    expect(payoutHead(balance), 'Flutterwave paid this to your Flutterwave balance on 22 Dec 2026.');
    expect(payoutLine(balance), '22 Dec 2026 · 2 payments · to your Flutterwave balance');
    expect(canBeMissing(_paid), isTrue);
    expect(canBeMissing(balance), isFalse);
    expect(canBeMissing({..._paid, 'missing_at': 'x'}), isFalse);
    expect(canBeMissing(_payout('1', status: 'pending')), isFalse);
    expect(payoutToAsk(_paid), isFalse);
    expect(payoutToAsk(_payout('1', status: 'failed')), isTrue);
    expect(heldLine({'payments': 1, 'since': '2026-12-23T23:30:00Z'}), '1 payment since 24 Dec', reason: 'the day in Lagos');
    final again = {..._payout('1', status: 'failed'), 'sent_again': true};
    expect(payoutState(again), (label: 'Sent again', tone: PayoutTone.plain));
    expect(payoutHead(again), 'Paystack says this payout failed on 22 Dec 2026. It has sent the money again in a later payout.');
    expect(payoutToAsk(again), isFalse);
    expect(listedLine(_paid), '');
    expect(listedLine({..._paid, 'listed': 'no'}), 'Paystack has not given the sales in this payout. Taskiem keeps asking.');
    expect(unlistedLine({'name': 'Paystack', 'unlisted': 0}), '');
    expect(unlistedLine({'name': 'Paystack', 'unlisted': 2}), contains('every sale in 2 of Paystack’s payouts'));
    expect(unheardLine({'unheard': 2}), '2 payments in it are not in your records.');
    expect(payoutAmount(150050, 'GHS'), 'GHS 1,500.50');
    expect(payoutDay('x'), '');
  });

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  late List<String> sent;
  Auth answer({bool nothing = false}) {
    sent = [];
    var missing = false;
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json; charset=utf-8'});
    Map<String, dynamic> one() => {..._paid, if (missing) 'missing_at': '2026-12-24T11:00:00Z'};
    return Fixture('chats').auth(
      also: (req) async {
        final p = req.url.path;
        if (p == '/v1/money/terminal-days') return ok({'days': <Object>[], 'next': '', 'sources': <Object>[]});
        if (!p.startsWith(payoutsPath)) return null;
        if (p == '$payoutsPath/24/missing') {
          sent.add(req.body);
          missing = (jsonDecode(req.body) as Map)['missing'] == true;
          return ok(one());
        }
        if (p == '$payoutsPath/24') {
          return ok({
            'settlement': one(),
            'ask': 'Hello Paystack. Your record says payout 3090024 of ₦98,200 was paid to our bank account on 22 Dec 2026. We have not received it. Please send us the bank’s session ID for it.',
            'payments': [
              {'reference': 'INV-0031-a', 'amount_kobo': 6000000, 'fee_kobo': 90000, 'occurred_at': '2026-12-21T10:00:00Z', 'entry_id': 'E1'},
              {'reference': 'tr_9sk2', 'amount_kobo': 4000000, 'fee_kobo': 60000, 'occurred_at': '2026-12-21T09:00:00Z'},
            ],
          });
        }
        if (nothing) return ok({'settlements': <Object>[], 'more': false, 'held': <Object>[], 'sources': <Object>[]});
        if (req.url.queryParameters['before'] != null) {
          return ok({
            'settlements': [_payout('01', net: 720000, at: '2026-12-01T00:00:00Z')],
            'more': false,
            'held': <Object>[],
            'sources': <Object>[],
          });
        }
        return ok({
          'settlements': [
            _payout('31', status: 'pending', net: 4400000, at: '2026-12-24T00:00:00Z', payments: 5),
            one(),
            _payout('48', name: 'Flutterwave', net: 11989200, at: '2026-12-21T00:00:00Z', to: 'balance', payments: 8),
            _payout('11', status: 'pending', net: 1250000, at: '2026-12-18T00:00:00Z', late: true, payments: 3),
          ],
          'more': true,
          'held': [
            {'channel': 'paystack/main', 'name': 'Paystack', 'kobo': 3150000, 'payments': 6, 'since': '2026-12-23T08:00:00Z'},
          ],
          'sources': [
            {'channel': 'paystack/main', 'name': 'Paystack', 'last_ok_at': '2026-12-24T05:00:00Z', 'failing': false},
          ],
        });
      },
    );
  }

  Future<void> open(WidgetTester t, Widget Function(Auth a) home, {bool nothing = false, TkMode mode = TkMode.light}) async {
    t.view.physicalSize = const Size(390, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: mode, home: home(answer(nothing: nothing))));
    await settle(t);
  }

  testWidgets('the payouts, what is held, and the older ones', (t) async {
    await open(t, (a) => PayoutsPage(auth: a, now: () => _now));
    expect(find.text('Not paid out yet'), findsOneWidget);
    expect(find.text('₦31,500'), findsOneWidget);
    expect(find.text('₦98,200'), findsOneWidget);
    expect(find.text('Late'), findsOneWidget);
    expect(find.textContaining('to your Flutterwave balance'), findsOneWidget);
    await looks(t, 'payouts');
    await expectPressable(t);
    await t.tap(find.text('Show older'));
    await settle(t);
    expect(find.text('₦7,200'), findsOneWidget);
    expect(find.text('Show older'), findsNothing);
  });

  testWidgets('one payout, said not to have arrived, the message copied, and taken back', (t) async {
    String? copied;
    t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, (c) async {
      if (c.method == 'Clipboard.setData') copied = (c.arguments as Map)['text'] as String;
      return null;
    });
    addTearDown(() => t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, null));
    await open(t, (a) => PayoutPage(auth: a, id: '24', now: () => _now));
    expect(find.text('Paystack paid this to your bank on 22 Dec 2026.'), findsOneWidget);
    expect(find.text('− ₦1,500'), findsOneWidget);
    expect(find.text('INV-0031-a'), findsOneWidget);
    expect(find.text('1 payment in it is not in your records.'), findsOneWidget);
    expect(find.text('Copy message'), findsNothing);
    await looks(t, 'payout');
    await expectPressable(t);

    await t.tap(find.text('I didn’t get this'));
    await t.pumpAndSettle();
    expect(find.textContaining('Check your bank for ₦98,200 around 22 Dec 2026 first.'), findsOneWidget);
    await looks(t, 'payout-asked');
    await t.tap(find.text('It did not arrive'));
    await settle(t);
    expect(sent, ['{"missing":true}']);
    expect(find.text('You didn’t get it'), findsOneWidget);
    expect(find.text('I didn’t get this'), findsNothing);
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();
    await looks(t, 'payout-missing');
    await t.tap(find.text('Copy message'));
    await t.pump();
    expect(copied, contains('payout 3090024'));
    await t.pump(const Duration(seconds: 5));
    await t.tap(find.text('It has arrived'));
    await settle(t);
    expect(sent.last, '{"missing":false}');
    expect(find.text('Copy message'), findsNothing);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('one list that cannot be read leaves the other shown', (t) async {
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json; charset=utf-8'});
    for (final fails in ['/v1/money/terminal-days', payoutsPath]) {
      final auth = Fixture('chats').auth(
        also: (req) async {
          final p = req.url.path;
          if (p == fails) return http.Response(jsonEncode({'error': 'The server is busy. Try again.'}), 503, headers: {'content-type': 'application/json'});
          if (p == payoutsPath) {
            return ok({
              'settlements': [_payout('31', status: 'failed', net: 4400000)..['sent_again'] = true, _payout('24')],
              'more': false,
              'held': <Object>[],
              'sources': [
                {'channel': 'paystack/main', 'name': 'Paystack', 'last_ok_at': '2026-12-24T05:00:00Z', 'failing': false, 'unlisted': 1, 'terminals': <String>[], 'connected': true},
              ],
            });
          }
          if (p == '/v1/money/terminal-days') {
            return ok({
              'days': [
                {'day': '2026-12-23', 'channel': 'opay_business/main', 'name': 'OPay', 'sales': 14, 'sales_kobo': 18650000, 'withdrawals': 0, 'withdrawn_kobo': 0, 'fee_kobo': 93250, 'taken_kobo': 0, 'reached_kobo': 18556750, 'untold': 0, 'pending': 0, 'missing': 0},
              ],
              'next': '',
              'sources': [
                {'channel': 'opay_business/main', 'name': 'OPay', 'last_ok_at': '2026-12-24T05:00:00Z', 'failing': false, 'unlisted': 0, 'terminals': ['Counter 2', 'Terminal 2033ABCD'], 'connected': true},
              ],
            });
          }
          return null;
        },
      );
      t.view.physicalSize = const Size(390, 900);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      await t.pumpWidget(TaskiemApp(key: UniqueKey(), mode: TkMode.light, home: PayoutsPage(auth: auth, now: () => _now)));
      await settle(t);
      final days = fails == payoutsPath;
      expect(find.text('₦98,200'), days ? findsNothing : findsOneWidget);
      expect(find.text('₦185,567.50'), days ? findsOneWidget : findsNothing);
      expect(find.byKey(const ValueKey('payouts-error')), findsOneWidget);
      expect(find.text('Loading the payouts…'), findsNothing);
      expect(find.text('Some sales may be missing'), days ? findsOneWidget : findsNothing);
      if (days) {
        await looks(t, 'payouts-days-only');
      } else {
        await looks(t, 'payouts-only');
      }
    }
  });

  testWidgets('a company no longer connected is said to be so', (t) async {
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json; charset=utf-8'});
    const gone = {'last_ok_at': '2026-12-10T08:00:00Z', 'failing': false, 'unlisted': 0, 'terminals': <String>[], 'connected': false};
    final auth = Fixture('chats').auth(
      also: (req) async => switch (req.url.path) {
        payoutsPath => ok({
          'settlements': [_payout('31', status: 'unknown', net: 4400000), _payout('24')],
          'more': false,
          'held': <Object>[],
          'sources': [
            {...gone, 'channel': 'paystack/main', 'name': 'Paystack'},
          ],
        }),
        '/v1/money/terminal-days' => ok({
          'days': <Object>[],
          'next': '',
          'sources': [
            {...gone, 'channel': 'opay_business/main', 'name': 'OPay'},
          ],
        }),
        _ => null,
      },
    );
    t.view.physicalSize = const Size(390, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: PayoutsPage(auth: auth, now: () => _now)));
    await settle(t);
    expect(find.text('Paystack is not connected now'), findsOneWidget);
    expect(find.text('OPay is not connected now'), findsOneWidget);
    expect(find.textContaining('Taskiem last heard from it on 10 Dec 2026.'), findsNWidgets(2));
    expect(find.text('Not known yet'), findsOneWidget);
    await looks(t, 'payouts-gone');
    await expectPressable(t);
  });

  testWidgets('nothing connected: what to do', (t) async {
    await open(t, (a) => PayoutsPage(auth: a, now: () => _now), nothing: true);
    expect(find.text('No payouts to show'), findsOneWidget);
    await looks(t, 'payouts-none');
  });

  testWidgets('no payouts, and the terminals could not be read: both said, the payouts not called unread', (t) async {
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json; charset=utf-8'});
    final auth = Fixture('chats').auth(
      also: (req) async => switch (req.url.path) {
        payoutsPath => ok({'settlements': <Object>[], 'more': false, 'held': <Object>[], 'sources': <Object>[]}),
        '/v1/money/terminal-days' => http.Response(jsonEncode({'error': 'The server is busy. Try again.'}), 503, headers: {'content-type': 'application/json'}),
        _ => null,
      },
    );
    t.view.physicalSize = const Size(390, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: PayoutsPage(auth: auth, now: () => _now)));
    await settle(t);
    expect(find.text('Your payouts could not be read'), findsNothing);
    expect(find.byKey(const ValueKey('payouts-error')), findsOneWidget);
    expect(find.text('No payouts to show'), findsOneWidget);
  });

  testWidgets('large text', (t) async {
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: PayoutsPage(auth: answer(), now: () => _now)), drive: settle);
    await expectLargeText(t, TaskiemApp(key: UniqueKey(), mode: TkMode.light, home: PayoutPage(auth: answer(), id: '24', now: () => _now)), drive: settle);
  });
}
