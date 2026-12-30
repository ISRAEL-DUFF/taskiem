// A film: pay from a message (Money and stock, Episode 1, Pay the people you
// owe; Ada's Kitchen). In the chat with Musa Gas a message holds an account
// number; the chip under it, Pay this account, opens Pay an account number
// filled in; Continue; the bank names the owner; Pay; the fingerprint (this
// phone has Ada's pay key); Transfer successful. World: film_money_b1_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_money_pay_from_a_message_test.dart

import 'dart:async';
import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/pay_key.dart';

import 'film.dart';
import 'film_money_b1_world.dart';
import 'pay_fingerprint_test.dart' show FakePayKeys;
import 'support.dart';

const _link = '3af349e2-b776-4306-bdb8-10df59687c55';
const _json = {'content-type': 'application/json'};

/// The phone's fingerprint check takes as long as the film says: it waits on [gate].
class _FilmKeys extends FakePayKeys {
  Completer<void>? gate;
  @override
  Future<String> sign(String alias, String words, {required String prompt}) async {
    await gate?.future;
    return super.sign(alias, words, prompt: prompt);
  }
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: pay from a message', (t) async {
    final keys = _FilmKeys();
    final was = payKeys;
    payKeys = keys;
    addTearDown(() => payKeys = was);
    final world = MoneyB1World(fingerprint: true);
    world.next = b1Payment('p3', payee: 'Account ••6789', name: 'MUSA GAS LTD', bank: 'Access Bank', account: '••6789', kobo: 4500000, purpose: 'bill', first: true, savedId: null);
    final fx = Fixture('chat-tunde');
    final list = jsonDecode(jsonEncode(fx.json('/v1/link-chats'))) as Map<String, dynamic>;
    for (final c in list['conversations'] as List) {
      if (c['link'] != _link) continue;
      c['name'] = 'Musa Gas';
      c['last'] = {
        'id': 'g3', 'link': _link, 'mine': false, 'kind': 'text', 'sender_name': 'Musa', 'read_at': null,
        'body': 'Gas refill ₦45,000. 0123456789 Access, Musa Gas',
        'created_at': '2026-11-11T11:55:00Z',
      };
    }
    Map<String, dynamic> msg(String id, bool mine, String who, String body, String at) => {'id': id, 'link': _link, 'mine': mine, 'kind': 'text', 'sender_name': who, 'body': body, 'created_at': at};
    final messages = [
      msg('g1', true, 'Ada', 'Good morning. Please refill the kitchen gas today.', '2026-11-11T11:40:00Z'),
      msg('g2', false, 'Musa', 'Yes ma, we are on it.', '2026-11-11T11:48:00Z'),
      msg('g3', false, 'Musa', 'Gas refill ₦45,000. 0123456789 Access, Musa Gas', '2026-11-11T11:55:00Z'),
    ];
    world.extra = (req) async {
      final p = req.url.path;
      if (req.method == 'GET' && p == '/v1/link-chats') return http.Response(jsonEncode(list), 200, headers: _json);
      if (req.method == 'GET' && p == '/v1/link-chats/$_link/messages') return http.Response(jsonEncode({'messages': messages}), 200, headers: _json);
      if (req.method == 'POST' && p == '/v1/payments/read') {
        return http.Response(jsonEncode({'found': true, 'account_number': '0123456789', 'bank_name': 'Access Bank', 'bank_code': '044', 'amount_kobo': 4500000, 'name': 'Musa Gas', 'pay_for': 'a bill'}), 200, headers: _json);
      }
      return null;
    };
    await openMoneyHome(t, world, fixture: 'chat-tunde', beforeOpen: (auth) async {
      final id = auth.me!.user!.id!;
      await auth.store.keys.write('paykey:$id', 'k1');
      keys.keys[payKeyAlias(id)] = 'PUB';
    });
    await t.pump(const Duration(seconds: 1));
    final f = Film.start(t, 'money-pay-from-a-message');

    f.say('Musa Gas sends the refill price and account in a chat message.', who: "Ada · Ada's Kitchen");
    await f.play(3.0);

    f.say('On Chats, open the conversation with Musa Gas, your gas supplier.');
    await f.tap(find.text('Musa Gas').first, then: 1.2);
    await f.settle();
    await f.hold(1.6);

    f.say('Under the message with the account, tap Pay this account.');
    await f.hold(1.2);
    await f.tap(find.text('Pay this account'), then: 1.2);
    await f.settle();
    await f.hold(2.4);

    f.say('The number, bank and amount fill in from the message. Tap Continue.');
    await f.hold(1.4);
    await f.tap(find.text('Continue'), then: 1.2);
    await f.settle();

    f.say('The bank says who owns the account. Check the name and amount.');
    await f.hold(3.6);

    f.say('Tap Pay ₦45,000. The phone asks for your fingerprint.');
    await f.hold(1.0);
    final gate = Completer<void>();
    keys.gate = gate;
    await f.tap(find.text('Pay ₦45,000'));
    f.system('biometric', 1.9, title: 'Confirm payment', line: 'Pay ₦45,000');
    await f.play(1.9);
    gate.complete();
    await f.settle();
    await f.hold(0.8);

    f.say('The receipt says Transfer successful. Tap Done to go back.');
    await f.hold(3.4);
    await f.tap(find.text('Done').last, then: 0.8);
    await f.settle();
    f.say('Back in the chat, the account is saved as @musa.');
    await f.hold(3.2);
    await f.finish();
    expect(world.isPaid, isTrue);
  }, skip: !filming);
}
