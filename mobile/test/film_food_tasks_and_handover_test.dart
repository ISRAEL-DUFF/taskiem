// A film: tasks and handover (Food, Episode 6, "Your team"). From the chat's tools,
// Ada opens Tasks and gives Tunde a task ("Restock the drinks fridge by 2pm"). On
// Tunde's phone (he is a shift manager) he marks it Done in Tasks; at the end
// of his shift he opens the chat's tools, taps Handover (a shift manager's
// tool), types the cash he counted and hands the shift over.
// Set-up as tools_panel_test.dart, team_pages_test.dart (TasksPage) and
// sell_sheet_test.dart (HandoverSheet); the world is film_ada_team_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_food_tasks_and_handover_test.dart

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/sell_sheet.dart' show HandoverSheet;

import 'film.dart';
import 'film_ada_team_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: tasks and handover', (t) async {
    final world = AdaTeamWorld();
    await openAdaChatAs(t, world);
    final f = Film.start(t, 'food-tasks-and-handover');

    f.say('Ada has a job for Tunde. She opens the chat’s tools.', who: 'Ada · Ada’s Kitchen');
    await f.play(2.4);
    await f.tap(find.bySemanticsLabel('Open tools'), then: 1.2);
    await f.settle();
    await f.hold(0.6);
    f.say('She taps Tasks, then taps Give a task.');
    await f.tap(find.bySemanticsLabel(RegExp('^Tasks')), then: 1.4);
    await f.settle();
    await f.hold(0.8);
    await f.tap(find.bySemanticsLabel('Give a task').first, then: 1.4);
    final what = find.descendant(of: find.bySemanticsLabel(RegExp('^What is to be done')), matching: find.byType(EditableText));
    f.say('She writes the task, with the time in the words.');
    await f.tap(what, then: 0.2);
    await f.keyboard(true, kind: 'text');
    await f.type(what, 'Restock the drinks fridge by 2pm', perKey: 0.09);
    await f.hold(0.4);
    await f.keyboard(false);
    f.say('She chooses who it is for: Tunde, her shift manager.');
    await f.tap(find.bySemanticsLabel('Tunde'), then: 1.2);
    await f.hold(0.8);
    f.say('Tap Give the task. Tunde hears it in his chat.');
    await f.hold(0.6);
    await f.tap(find.text('Give the task'), then: 2.0);
    f.say('Under Everyone’s, the task is open, for Tunde.');
    await f.tap(find.bySemanticsLabel(RegExp('^Everyone’s')), then: 2.8);

    // Cut to Tunde's phone.
    world.viewer = 'tunde';
    await openAdaChatAs(t, world, tunde: true);
    f.say('On Tunde’s phone, he opens the tools and taps Tasks.', who: 'Tunde · Ada’s Kitchen');
    await f.hold(1.6);
    await f.tap(find.bySemanticsLabel('Open tools'), then: 1.2);
    await f.settle();
    await f.hold(0.6);
    await f.tap(find.bySemanticsLabel(RegExp('^Tasks')), then: 1.4);
    await f.settle();
    f.say('The task is waiting for him. He taps Done when finished.');
    await f.hold(2.4);
    await f.tap(find.bySemanticsLabel('Done: Restock the drinks fridge by 2pm'), then: 2.4);
    await f.tap(find.bySemanticsLabel(RegExp('^Back')).first, then: 1.2);
    await f.settle();

    f.say('At closing, Tunde opens the tools and taps Handover.');
    await f.hold(1.2);
    await f.tap(find.bySemanticsLabel('Open tools'), then: 1.2);
    await f.settle();
    await f.hold(0.8);
    await f.tap(find.text('Handover'), then: 1.6);
    await f.settle();
    f.say('Taskiem has added up the shift: ₦148,500 sold in 23 sales.');
    await f.hold(2.8);
    final cash = find.descendant(of: find.byType(HandoverSheet), matching: find.byType(EditableText)).first;
    f.say('He counts the cash drawer and types what is there.');
    await f.tap(cash, then: 0.2);
    await f.keyboard(true, kind: 'number');
    await f.type(cash, '95500', perKey: 0.18);
    await f.hold(0.8);
    f.say('₦500 short of the cash sold. Tap Hand over.');
    await f.hold(2.2);
    await f.keyboard(false);
    await f.tap(find.bySemanticsLabel('Hand over'), then: 2.6);
    await f.finish();
    expect(world.sent.any((s) => s.startsWith('POST /v1/chat-handover')), isTrue);
  }, skip: !filming);
}
