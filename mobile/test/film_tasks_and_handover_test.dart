// A film: tasks and handover (Episode 6, "Your team"). From the chat's tools,
// Zainab opens Tasks and gives Dami a task ("Finish 12 aprons by Friday"). On
// Dami's phone (she is a shift manager) she marks it Done in Tasks; at the end
// of her shift she opens the chat's tools, taps Handover (a shift manager's
// tool), types the cash she counted and hands the shift over.
// Set-up as tools_panel_test.dart, team_pages_test.dart (TasksPage) and
// sell_sheet_test.dart (HandoverSheet); the world is film_zuri_team_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_tasks_and_handover_test.dart

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/sell_sheet.dart' show HandoverSheet;

import 'film.dart';
import 'film_zuri_team_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: tasks and handover', (t) async {
    final world = ZuriTeamWorld();
    await openZuriChatAs(t, world);
    final f = Film.start(t, 'tasks-and-handover');

    f.say('Zainab has a job for Dami. She opens the chat’s tools.', who: 'Zainab · Zuri Atelier');
    await f.play(2.4);
    await f.tap(find.bySemanticsLabel('Open tools'), then: 1.2);
    await f.settle();
    await f.hold(0.6);
    f.say('She taps Tasks, then Give a task.');
    await f.tap(find.bySemanticsLabel(RegExp('^Tasks')), then: 1.4);
    await f.settle();
    await f.hold(0.8);
    await f.tap(find.bySemanticsLabel('Give a task').first, then: 1.4);
    final what = find.descendant(of: find.bySemanticsLabel(RegExp('^What is to be done')), matching: find.byType(EditableText));
    f.say('She writes what is to be done, with Friday in the words.');
    await f.tap(what, then: 0.2);
    await f.keyboard(true, kind: 'text');
    await f.type(what, 'Finish 12 aprons by Friday', perKey: 0.09);
    await f.hold(0.4);
    await f.keyboard(false);
    f.say('She chooses who it is for: Dami, her apprentice.');
    await f.tap(find.bySemanticsLabel('Dami'), then: 1.2);
    await f.hold(0.8);
    f.say('Tap Give the task. Dami hears it in her chat.');
    await f.hold(0.6);
    await f.tap(find.text('Give the task'), then: 2.0);
    f.say('Under Everyone’s, the task is open, for Dami.');
    await f.tap(find.bySemanticsLabel(RegExp('^Everyone’s')), then: 2.8);

    // Cut to Dami's phone.
    world.viewer = 'dami';
    await openZuriChatAs(t, world, dami: true);
    f.say('On Dami’s phone, she opens the tools and taps Tasks.', who: 'Dami · Zuri Atelier');
    await f.hold(1.6);
    await f.tap(find.bySemanticsLabel('Open tools'), then: 1.2);
    await f.settle();
    await f.hold(0.6);
    await f.tap(find.bySemanticsLabel(RegExp('^Tasks')), then: 1.4);
    await f.settle();
    f.say('The task is waiting for her. She taps Done when it is finished.');
    await f.hold(2.4);
    await f.tap(find.bySemanticsLabel('Done: Finish 12 aprons by Friday'), then: 2.4);
    await f.tap(find.bySemanticsLabel(RegExp('^Back')).first, then: 1.2);
    await f.settle();

    f.say('At closing, Dami opens the tools and taps Handover.');
    await f.hold(1.2);
    await f.tap(find.bySemanticsLabel('Open tools'), then: 1.2);
    await f.settle();
    await f.hold(0.8);
    await f.tap(find.text('Handover'), then: 1.6);
    await f.settle();
    f.say('Taskiem has added up the shift: ₦86,500 sold in 7 sales.');
    await f.hold(2.8);
    final cash = find.descendant(of: find.byType(HandoverSheet), matching: find.byType(EditableText)).first;
    f.say('She counts the cash drawer and types what is there.');
    await f.tap(cash, then: 0.2);
    await f.keyboard(true, kind: 'number');
    await f.type(cash, '51500', perKey: 0.18);
    await f.hold(0.8);
    f.say('₦500 short of the cash sold. Tap Hand over.');
    await f.hold(2.2);
    await f.keyboard(false);
    await f.tap(find.bySemanticsLabel('Hand over'), then: 2.6);
    await f.finish();
    expect(world.sent.any((s) => s.startsWith('POST /v1/chat-handover')), isTrue);
  }, skip: !filming);
}
