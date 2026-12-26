// A film: money in, matched in the Taskiem chat (Money and stock, Episode 3).
// Chidi's payment of ₦37,500 comes in; the card asks "Is this for INV-0014?";
// Ada taps Yes, INV-0014; a second payment of ₦12,000 fits no invoice and waits
// with Later; Chidi's chat holds the receipt Taskiem sent for her.
// Set-up as money_in_card_test.dart and pay_in_chat_test.dart (the receipt card);
// the world is film_money_b3_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_money_match_in_chat_test.dart

import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_money_b3_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: money-match-in-chat', (t) async {
    final world = MoneyB3World();
    await world.open(t);
    final f = Film.start(t, 'money-match-in-chat');

    f.say("Chidi's payments are in. Ada opens the Taskiem chat.", who: "Ada · Ada's Kitchen");
    await f.play(3.0);
    await f.tap(find.text('Taskiem').first, then: 1.0);
    await f.settle();
    await f.hold(0.8);

    f.say('Taskiem asks: is ₦37,500 for INV-0014, due from Chidi?');
    await f.hold(3.4);
    f.say('Ada taps Yes, INV-0014, and the money is matched.');
    await f.hold(1.0);
    await f.tap(find.text('Yes, INV-0014'), then: 0.8);
    await f.settle();
    await f.hold(3.0);

    f.say('The chat says Matched to INV-0014, with Undo if wrong.');
    await f.hold(3.0);

    await f.drag(find.text('Which is it for?').first, const Offset(0, -200), seconds: 0.6);
    await f.settle();
    f.say('A second ₦12,000 fits no invoice, so Ada taps Later.');
    await f.hold(2.6);
    await f.tap(find.text('Later'), then: 0.8);
    await f.settle();
    f.say('It waits in To match until Ada knows what it is for.');
    await f.hold(3.0);

    f.say('Back on Chats, Chidi has a chat with Taskiem\'s receipt.');
    await f.tap(find.bySemanticsLabel(RegExp('^Back')).first, then: 1.0);
    await f.settle();
    await f.hold(1.0);
    await f.tap(find.text('Chidi Okonkwo').first, then: 1.0);
    await f.settle();
    await f.hold(1.0);
    f.say('The receipt card says Taskiem sent this for Ada.');
    await f.hold(3.4);
    f.say('Tap View receipt to read the whole receipt.');
    await f.tap(find.bySemanticsLabel(RegExp('^View receipt')), then: 1.0);
    await f.settle();
    await f.hold(3.2);
    await f.finish();
    expect(world.sent.any((s) => s.startsWith('POST /v1/taskiem-chat/money-match')), isTrue);
    expect(world.sent.any((s) => s.contains('money-in/c-2/answer')), isTrue);
  }, skip: !filming);
}
