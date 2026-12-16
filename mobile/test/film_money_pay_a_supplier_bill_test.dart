// A film (Money and stock, Episode 2): Ada pays Bayo Rice Mills' bill from
// the chat. Chats > Bayo Rice Mills > the bill card BR-0031 (3 bags,
// ₦97,500) > Pay from wallet > the sheet with the PIN pad > the card says
// Paying, then Paid, and Bayo's receipt follows. Set-up from
// pay_in_chat_test.dart / pay_in_chat_fakes.dart and film_money_b2_world.dart.
// Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films/money flutter test test/film_money_pay_a_supplier_bill_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/money/money-pay-a-supplier-bill --out x.mp4 --captions --time 14:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_money_b2_world.dart';
import 'pay_in_chat_fakes.dart' show billJson, linkCard, payNowAnswer, receiptJson;
import 'support.dart';

const _bayo = 'ef99249d-9322-40ca-91c2-e24fdd450c15';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: pay a supplier bill', (t) async {
    var state = 'open'; // open, paying, paid
    final f = Fixture('chat-tunde');
    Map<String, Object?> bill() {
      final b = {
        ...billJson(due: state == 'paid' ? 0 : 9750000, paying: state == 'paying' ? 9750000 : 0),
        'supplier_name': 'Bayo Rice Mills',
        'reference': 'BR-0031',
        'lines': [
          {'description': 'Rice, 25 kg bag', 'quantity': 3, 'unit_kobo': 3250000},
        ],
        'amount_kobo': 9750000,
        'paid_kobo': state == 'paid' ? 9750000 : 0,
      };
      if (state == 'paying') b['pending'] = {'state': 'paying', 'payment_id': 'p1', 'amount_kobo': 9750000, 'since': '2026-11-11T12:41:00Z'};
      final pn = b['pay_now'];
      if (pn is Map) b['pay_now'] = {...pn};
      return b;
    }

    final billCard = linkCard('bill-1', {'doc': 'bill', 'event': 'bill', 'reference': 'BR-0031', 'id': 'B1', 'amount_kobo': 9750000}, '2026-11-11T12:20:00Z');
    final receipt = linkCard(
      'rc-1',
      {
        'doc': 'receipt',
        'event': 'issued',
        'reference': 'RCT-2026-0042',
        'id': 'r-RCT-2026-0042',
        'amount_kobo': 9750000,
        'note': 'You paid ₦97,500 from your wallet',
        'receipt': {...receiptJson(method: 'wallet', detail: null, amount: 9750000), 'invoice_number': 'BR-0031', 'order_reference': null},
      },
      '2026-11-11T12:42:00Z',
    );
    final world = adaPhone(
      f,
      also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/link-chats') {
          final j = f.json('/v1/link-chats');
          for (final c in (j['conversations'] as List).cast<Map<String, dynamic>>()) {
            if (c['link'] == _bayo) {
              c['last'] = {
                'id': 'bill-1',
                'link': _bayo,
                'mine': false,
                'kind': 'card',
                'card': {'doc': 'bill', 'event': 'bill', 'reference': 'BR-0031', 'id': 'B1', 'amount_kobo': 9750000},
                'created_at': '2026-11-11T12:20:00Z',
              };
              c['unread'] = 1;
            }
          }
          return ok(j);
        }
        if (req.method == 'GET' && p == '/v1/link-chats/$_bayo/messages' && !req.url.queryParameters.containsKey('after')) {
          return ok({
            'messages': [
              {'id': 'm1', 'link': _bayo, 'mine': false, 'kind': 'text', 'body': 'Good afternoon Ada, 3 bags of rice delivered today.', 'sender_name': 'Bayo', 'created_at': '2026-11-11T12:10:00Z'},
              {'id': 'm2', 'link': _bayo, 'mine': true, 'kind': 'text', 'body': 'Thank you Bayo. Send the bill.', 'sender_name': 'Ada', 'created_at': '2026-11-11T12:15:00Z'},
              billCard,
              if (state == 'paid') receipt,
            ],
          });
        }
        if (req.method == 'GET' && (p == '/v1/bills/B1' || p == '/v1/bills/BR-0031')) return ok(bill());
        if (req.method == 'POST' && p == '/v1/bills/B1/pay-now') {
          state = 'paying';
          return ok(payNowAnswer('paying'), 202);
        }
        return null;
      },
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: world.home));
    await settle(t);

    final film = Film.start(t, 'money-pay-a-supplier-bill');
    film.say('Bayo Rice Mills sent Ada a bill for three bags of rice.', who: 'Ada · Ada’s Kitchen');
    await film.hold(3.2);
    film.say('She opens Bayo Rice Mills in her Chats.');
    await film.hold(0.8);
    await film.tap(find.text('Bayo Rice Mills').first, then: 1.0);
    await film.settle();
    await film.hold(1.0);

    film.say('Bayo’s invoice BR-0031 is there: ₦97,500, with two ways to pay.');
    await film.hold(3.6);
    film.say('She taps Pay from wallet, below Pay by transfer.');
    await film.hold(1.0);
    final w = find.bySemanticsLabel(RegExp('^Pay from wallet'));
    await t.ensureVisible(w.last);
    await t.pump();
    await film.tap(w.last, then: 1.0);
    await film.settle();
    await film.hold(1.0);

    film.say('The sheet shows ₦97,500 to Bayo Rice Mills, from her wallet.');
    await film.hold(3.6);
    film.say('She types her PIN on the app’s own keypad.');
    await film.hold(1.0);
    for (final d in '1234'.split('')) {
      await film.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.35);
    }
    await film.settle();
    await film.hold(1.2);

    film.say('Paying Bayo Rice Mills. The bill turns Paid when it lands.');
    await film.hold(3.2);
    state = 'paid';
    await film.play(2.8);
    film.say('The bill says Paid, and Bayo’s receipt follows in the chat.');
    await film.play(3.5);
    await film.finish();
    expect(state, 'paid');
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 7));
  }, skip: !filming);
}
