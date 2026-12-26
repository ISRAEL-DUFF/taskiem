// A film: pay in the chat (Money and stock, Episode 1, Pay the people you owe;
// Ada's Kitchen). In the Taskiem chat Ada types "send 8k to @emeka for a
// delivery"; Taskiem answers with a card, Ready to pay, with Check and pay;
// the Confirm page; the PIN on the app's own keypad; the card then says Paid.
// World: film_money_b1_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_money_pay_in_the_chat_test.dart

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/chat/taskiem.dart' show TaskiemScreen;

import 'film.dart';
import 'film_money_b1_world.dart';
import 'support.dart';

const _words = 'send 8k to @emeka for a delivery';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: pay in the chat', (t) async {
    final world = MoneyB1World();
    final emeka = b1Payment('p1', payee: 'Emeka Nwosu', name: 'EMEKA NWOSU', bank: 'Guaranty Trust Bank', account: '••4412', kobo: 800000, purpose: 'delivery', savedId: 's2');
    world.next = emeka;
    var posted = false;
    Map<String, dynamic> reply() => {
      'messages': [
              {'id': 'q1', 'channel': 'web', 'inbound': true, 'kind': 'text', 'text': _words, 'created_at': '2026-11-12T10:10:00Z'},
              {
                'id': 'a1',
                'channel': 'web',
                'inbound': false,
                'kind': 'pay_ready',
                'text': 'Ready to pay ₦8,000 to Emeka Nwosu (EMEKA NWOSU), Guaranty Trust Bank ••4412, for a delivery.\nThe fee shows after paying.',
                'payment': 'p1',
                'payment_status': world.isPaid ? 'paid' : 'prepared',
                'created_at': '2026-11-12T10:10:01Z',
              },
      ],
    };
    world.extra = (req) async {
      final json = {'content-type': 'application/json'};
      if (req.method == 'POST' && req.url.path == '/v1/taskiem-chat') {
        posted = true;
        return http.Response(jsonEncode(reply()), 200, headers: json);
      }
      if (req.method == 'GET' && req.url.path == '/v1/taskiem-chat' && posted) return http.Response(jsonEncode(reply()), 200, headers: json);
      return null;
    };
    await openMoneyHome(t, world);
    final f = Film.start(t, 'money-pay-in-the-chat');

    f.say('Ada owes Emeka for a delivery. She pays from the chat.', who: "Ada · Ada's Kitchen");
    await f.play(3.0);

    f.say('On Chats, open Taskiem, your own conversation with the app.');
    await f.tap(find.text('Taskiem').first, then: 1.2);
    await f.settle();
    await f.hold(0.8);

    f.say('Type what you want in your own words, then send.');
    // The composer's own box, held by its widget: the picker "@" opens has a box of its own.
    final ctrl = (find.descendant(of: find.byType(TaskiemScreen), matching: find.byType(EditableText)).evaluate().first.widget as EditableText).controller;
    final box = find.byWidgetPredicate((w) => w is EditableText && w.controller == ctrl);
    await f.tap(box.first, then: 0.3);
    await f.keyboard(true, kind: 'text');
    await f.type(box.first, _words, perKey: 0.07);
    await f.hold(0.6);
    await f.keyboard(false);
    await f.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await f.settle();
    await f.hold(1.2);

    f.say('Taskiem prepares the payment as a card. Tap Check and pay.');
    await f.hold(3.0);
    await f.tap(find.bySemanticsLabel('Check and pay'), then: 1.0);
    await f.settle();
    await f.hold(2.4);

    f.say("Check Emeka's name and ₦8,000 on the Confirm page, then tap Pay.");
    await f.hold(2.0);
    await f.tap(find.text('Pay ₦8,000'), then: 0.0);
    f.say('Type your PIN on the keypad. It pays up to ₦100,000.');
    await f.play(0.8);
    await f.settle();
    await f.hold(0.6);
    for (final d in '4829'.split('')) {
      await f.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.4);
    }
    await f.settle();
    await f.hold(0.6);

    f.say('The receipt says Transfer successful. Tap Done to go back.');
    await f.hold(3.0);
    await f.tap(find.text('Done').last, then: 0.8);
    await f.settle();

    f.say('Back in the chat, the card now says Paid.');
    await f.hold(3.4);
    await f.finish();
    expect(world.isPaid, isTrue);
  }, skip: !filming);
}
