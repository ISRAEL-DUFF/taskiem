// Typing by voice in long boxes (docs/spec/voice.md §11, §31; drawings
// v5-1 and v5-2): the microphone only in long boxes and only while voice is
// on; the words in where the cursor was; Take it out; over the limit in
// whole with Save waiting; every failure in words; Settings › Voice.

import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/approve.dart' show TkTextBox;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/kit/forms.dart' show RuneLimit, TkSwitch;
import 'package:taskiem/kit/sheet.dart' show TkKitField, countOver;
import 'package:taskiem/kit/kit.dart' show TkField;
import 'package:taskiem/main.dart';
import 'package:taskiem/kit/open_money.dart' show showTkOpenSheet;
import 'package:taskiem/school/results_check.dart';
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_mic.dart' show VoiceRecorder;
import 'package:taskiem/voice/voice_settings.dart';
import 'package:taskiem/voice/voice_type.dart';

import 'looks.dart';
import 'results_fixture.dart';
import 'support.dart';

/// A stand-in microphone: its sound, and whether it may be used.
class _Mic implements VoiceRecorder {
  _Mic({this.allowed = true, this.busy = false});
  final bool allowed;
  final bool busy;
  final levels = StreamController<double>.broadcast();
  int stops = 0;
  bool? kept;
  @override
  Future<bool> start() async {
    if (busy) throw StateError('in use');
    return allowed;
  }

  @override
  Stream<void> get interrupted => const Stream.empty();
  @override
  Stream<double> get level => levels.stream;
  @override
  Future<Uint8List?> stop({required bool keep}) async {
    stops++;
    kept = keep;
    return keep ? Uint8List.fromList(List.filled(64, 7)) : null;
  }

  @override
  void dispose() {}
}

const _said = 'She should read more at home over the holiday.';

/// The stand-in server for POST /v1/voice/type.
class _Server {
  final typed = <({String type, int bytes})>[];
  (int, Map<String, dynamic>)? refuse;
  bool down = false;
  String words = _said;

  Future<http.Response?> answer(http.Request req) async {
    if (req.url.path == '/v1/voice/type') {
      if (down) throw const SocketException('no network');
      typed.add((type: req.headers['content-type'] ?? '', bytes: req.bodyBytes.length));
      final r = refuse;
      if (r != null) return http.Response(jsonEncode(r.$2), r.$1, headers: {'content-type': 'application/json'});
      return http.Response(jsonEncode({'text': words, 'seconds': 21}), 200, headers: {'content-type': 'application/json'});
    }
    if (req.url.path == '/v1/voice/settings') {
      return http.Response(
        jsonEncode({'on': true, 'available': true, 'can_languages': true, 'at_once': true, 'keep_days': 90, 'big_figure_kobo': null, 'big_figure_learnt_kobo': 2500000, 'month': {'seconds': 2460, 'commands': 612, 'people': 4, 'limit_minutes': 300}}),
        200,
        headers: {'content-type': 'application/json'},
      );
    }
    return resultsServer(req);
  }
}

Map<String, dynamic> _student(String comment) => {
  ...studentTerm,
  'record': {...studentTerm['record']! as Map<String, dynamic>, 'comment': comment},
  'traits': <String>[],
};

/// Opens the class teacher's comment sheet over a blank page, as the class's list does.
class _Opener extends StatefulWidget {
  const _Opener({required this.c, required this.x});
  final ChatsData c;
  final Map<String, dynamic> x;
  @override
  State<_Opener> createState() => _OpenerState();
}

class _OpenerState extends State<_Opener> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => showTkOpenSheet<String>(context, (_) => RecordSheet(auth: widget.c.auth, x: widget.x)));
  }

  @override
  Widget build(BuildContext context) => const SizedBox.expand();
}

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

final _micKey = find.byKey(const ValueKey('voice-type-mic'));
final _doneKey = find.byKey(const ValueKey('voice-type-done'));

void main() {
  setUpAll(loadFonts);
  tearDown(VoiceTyping.debugReset);

  test('the rule: three lines, or a limit of 200; short boxes never', () {
    expect(voiceTypeFits(lines: 3), isTrue);
    expect(voiceTypeFits(lines: 1, max: 200), isTrue);
    expect(voiceTypeFits(lines: 2, max: 500), isTrue);
    expect(voiceTypeFits(lines: 1, max: 120), isFalse);
    expect(voiceTypeFits(lines: 2), isFalse);
    final c = TextEditingController();
    expect(TkTextBox(controller: c, lines: 3).long, isTrue);
    expect(TkTextBox(controller: c, max: 300).long, isTrue);
    expect(TkTextBox(controller: c, max: 120).long, isFalse, reason: 'a name');
    expect(TkTextBox(controller: c, money: true, max: 300).long, isFalse, reason: 'an amount');
    expect(TkTextBox(controller: c, phone: true, max: 300).long, isFalse, reason: 'a phone number');
    expect(TkTextBox(controller: c, lines: 5, plain: true).long, isFalse, reason: 'pasted as it is');
    expect(TkTextBox(controller: c, max: 4000, voice: false).long, isFalse, reason: 'a reply composer opts out');
  });

  test('the words in at the cursor, replacing what is chosen, spaced', () {
    var r = voiceInsert(const TextEditingValue(text: 'Good term.', selection: TextSelection.collapsed(offset: 10)), _said);
    expect(r.value.text, 'Good term. $_said');
    expect(r.value.selection, const TextSelection.collapsed(offset: 11 + _said.length));
    expect(r.range, const TextRange(start: 11, end: 11 + _said.length));
    r = voiceInsert(const TextEditingValue(text: 'A good term overall.', selection: TextSelection(baseOffset: 2, extentOffset: 6)), 'fine');
    expect(r.value.text, 'A fine term overall.');
    r = voiceInsert(const TextEditingValue(text: 'Hello world'), 'dear', at: const TextSelection.collapsed(offset: 5));
    expect(r.value.text, 'Hello dear world');
    r = voiceInsert(TextEditingValue.empty, '  Well done. ');
    expect(r.value.text, 'Well done.');
    // VF5 vf-type-newline: a new line or new paragraph said at the start
    // or the end is kept, with no space beside it.
    r = voiceInsert(const TextEditingValue(text: 'First point.', selection: TextSelection.collapsed(offset: 12)), '\n\nThe next point.');
    expect(r.value.text, 'First point.\n\nThe next point.');
    r = voiceInsert(const TextEditingValue(text: 'Dear Ada,End', selection: TextSelection.collapsed(offset: 9)), 'thank you\n');
    expect(r.value.text, 'Dear Ada, thank you\nEnd');
    expect(countOver('538 / 500'), isTrue);
    expect(countOver('1,200 / 1,000'), isTrue);
    expect(countOver('147 / 500'), isFalse);
    expect(countOver('538 of 500'), isTrue);
    expect(countOver('147 of 500'), isFalse);
  });

  test('over the limit, typed words are never cut: shortened, or nothing more goes in', () {
    final f = RuneLimit(10);
    const over = TextEditingValue(text: 'abcdefghijkl');
    expect(f.formatEditUpdate(over, const TextEditingValue(text: 'abcdefghijk')).text, 'abcdefghijk', reason: 'shortened');
    expect(f.formatEditUpdate(over, const TextEditingValue(text: 'abcdefghijklm')).text, 'abcdefghijkl', reason: 'nothing more');
    expect(f.formatEditUpdate(const TextEditingValue(text: 'abc'), const TextEditingValue(text: 'abcdefghijklmn')).text, 'abcdefghij', reason: 'a paste is cut as before');
  });

  Future<(ChatsData, _Server, _Mic)> open(WidgetTester t, Widget Function(ChatsData c) home, {_Mic? mic, bool voice = true, bool mine = true, TkMode mode = TkMode.light}) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final server = _Server();
    final chats = ChatsData(f.auth(also: server.answer), now: () => f.at);
    final m = mic ?? _Mic();
    VoiceTyping.debugSet(transport: chats.auth.transport, business: voice, mine: mine, recorder: () => m);
    await t.pumpWidget(TaskiemApp(mode: mode, home: home(chats)));
    await _settle(t);
    return (chats, server, m);
  }

  Future<void> say(WidgetTester t, {int seconds = 3}) async {
    await t.tap(_micKey);
    await t.pump();
    await t.pump(Duration(seconds: seconds));
    await t.tap(_doneKey);
    await _settle(t);
  }

  testWidgets('the microphone: in long boxes while voice is on, and not in short ones', (t) async {
    final c = TextEditingController();
    Widget boxes() => Column(
      children: [
        TkKitField(label: 'Comment', child: TkTextBox(controller: c, lines: 3, max: 500)),
        TkKitField(label: 'Name', child: TkTextBox(controller: TextEditingController(), max: 120)),
        TkKitField(label: 'Reply', child: TkTextBox(controller: TextEditingController(), max: 4000, voice: false)),
      ],
    );
    await open(t, (_) => boxes());
    expect(_micKey, findsOneWidget, reason: 'only the comment');
    VoiceTyping.business.value = false;
    await t.pump();
    expect(_micKey, findsNothing, reason: 'voice off for the business');
    VoiceTyping.business.value = true;
    VoiceTyping.mine.value = false;
    await t.pump();
    expect(_micKey, findsNothing, reason: 'turned off for this person');
    VoiceTyping.mine.value = true;
    await t.pump();
    expect(_micKey, findsOneWidget);
    // Signed out: no session to send to.
    VoiceTyping.debugReset();
    await t.pump();
    expect(_micKey, findsNothing);
  });

  testWidgets('the class teacher’s comment: listening, then the words in at the cursor, and Take it out', (t) async {
    final (_, server, mic) = await open(t, (c) => _Opener(c: c, x: _student('Amina is a careful pupil.')));
    expect(_micKey, findsOneWidget);
    final box = find.byType(EditableText).last;
    final ctl = t.widget<EditableText>(box).controller;
    ctl.selection = const TextSelection.collapsed(offset: 25);
    await t.tap(_micKey);
    await t.pump();
    expect(find.text('Listening… the words go in when you finish.'), findsOneWidget);
    expect(find.text('Up to five minutes. Nothing is kept but the words.'), findsOneWidget);
    mic.levels.add(0.7);
    await t.pump(const Duration(seconds: 21));
    expect(find.text('0:21'), findsOneWidget);
    await t.tap(_doneKey);
    await t.pump();
    expect(find.text('Writing it down…'), findsOneWidget);
    await _settle(t);
    expect(mic.kept, isTrue);
    expect(server.typed.single.type, 'audio/mp4');
    final text = t.widget<EditableText>(find.byType(EditableText).last).controller.text;
    expect(text, 'Amina is a careful pupil. $_said');
    expect(find.text('Typed by voice'), findsOneWidget);
    // Take it out: the box as it was.
    await t.tap(find.text('Take it out'));
    await t.pump();
    expect(t.widget<EditableText>(find.byType(EditableText).last).controller.text, 'Amina is a careful pupil.');
    expect(find.text('Typed by voice'), findsNothing);
    // Again, then changed by hand: the words are the box's own now.
    await say(t);
    expect(find.text('Typed by voice'), findsOneWidget);
    await t.enterText(find.byType(EditableText).last, 'Amina is a careful pupil. She should read more.');
    await t.pump();
    expect(find.text('Typed by voice'), findsNothing);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('over the limit: the words in whole, the count red, Save waits', (t) async {
    final start = 'Amina is a careful and hardworking pupil. ' * 11; // 462
    final (_, _, _) = await open(t, (c) => _Opener(c: c, x: _student(start.trim())));
    await say(t);
    final text = t.widget<EditableText>(find.byType(EditableText).last).controller.text;
    expect(text, '${start.trim()} $_said', reason: 'not cut');
    final n = text.runes.length;
    expect(find.text('$n of 500'), findsOneWidget);
    expect(find.text('${n - 500} over: shorten it to save, as you would a typed one.'), findsOneWidget);
    final save = find.ancestor(of: find.text('Save, and next: Kelechi'), matching: find.byWidgetPredicate((w) => w is Semantics && w.properties.button == true));
    expect(t.widget<Semantics>(save.first).properties.enabled, isFalse);
    // Taken out: Save goes again.
    await t.ensureVisible(find.text('Take it out'));
    await t.pump();
    await t.tap(find.text('Take it out'));
    await t.pump();
    expect(find.textContaining('over: shorten it'), findsNothing);
    expect(t.widget<Semantics>(save.first).properties.enabled, isTrue);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('the head’s comments: each box has the microphone, and Save waits while one is over', (t) async {
    final (_, server, _) = await open(t, (c) => HeadCommentsPage(auth: c.auth, path: '/v1/schools/results/terms/t1/classes/c1'));
    expect(_micKey, findsWidgets);
    expect(find.text('0 of 500'), findsWidgets);
    server.words = 'A fine term. ' * 45;
    await t.tap(_micKey.first);
    await t.pump(const Duration(seconds: 2));
    await t.tap(_doneKey);
    await _settle(t);
    expect(find.textContaining('over: shorten it'), findsOneWidget);
    final save = find.ancestor(of: find.text('Save 1 change'), matching: find.byWidgetPredicate((w) => w is Semantics && w.properties.button == true));
    expect(t.widget<Semantics>(save.first).properties.enabled, isFalse);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('the head’s comments loop: say it, Next, say the next one; Next never starts the microphone', (t) async {
    final (_, server, _) = await open(t, (c) => HeadCommentsPage(auth: c.auth, path: '/v1/schools/results/terms/t1/classes/c1'));
    TkField.debugHideCaret = true;
    addTearDown(() => TkField.debugHideCaret = false);
    expect(_micKey, findsOneWidget, reason: 'one box open, with the microphone');
    expect(find.text('Next: Amina'), findsOneWidget, reason: 'Chidinma’s box');
    server.words = 'An excellent term. Keep reaching higher.';
    await say(t);
    expect(find.text('Typed by voice'), findsOneWidget);
    await t.tap(find.text('Next: Amina'));
    await _settle(t);
    // The next box open and ready: focused, not listening.
    expect(find.text('Next: Kelechi'), findsOneWidget, reason: 'Amina’s box');
    expect(t.widget<EditableText>(find.byType(EditableText)).focusNode.hasFocus, isTrue);
    expect(find.text('Listening… the words go in when you finish.'), findsNothing);
    expect(server.typed, hasLength(1), reason: 'nothing recorded by Next');
    expect(find.text('“An excellent term. Keep reaching higher.”'), findsOneWidget, reason: 'Chidinma’s row');
    // The caret's handle (left by the tap in the first box) is the phone's, not the page's.
    t.state<EditableTextState>(find.byType(EditableText)).hideToolbar();
    await t.pump();
    await looks(t, 'head-comments-loop');
    server.words = 'A good term. Keep it up, Amina.';
    t.widget<EditableText>(find.byType(EditableText)).controller.clear();
    await t.pump();
    await say(t);
    await t.tap(find.text('Next: Kelechi'));
    await _settle(t);
    expect(find.text('Class teacher: “Tries hard”'), findsOneWidget);
    expect(find.text('“A good term. Keep it up, Amina.”'), findsOneWidget);
    expect(find.text('Save 2 changes'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('failures in words: no network, used up, nothing heard, voice off, the service, the microphone', (t) async {
    final (_, server, _) = await open(t, (c) => _Opener(c: c, x: _student('')));
    server.down = true;
    await say(t);
    expect(find.text('No network'), findsOneWidget);
    expect(find.text('What you said is kept here. Try again when you are back online.'), findsOneWidget);
    server.down = false;
    server.refuse = (429, {'error': 'over_day', 'code': 'over_day', 'message': 'Over today’s voice: 30 minutes a person. More tomorrow.'});
    await say(t);
    expect(find.text('No network'), findsNothing, reason: 'the last failure goes on the next try');
    expect(find.text('Voice used up'), findsOneWidget);
    expect(find.text('Over today’s voice: 30 minutes a person. More tomorrow.'), findsOneWidget);
    server.refuse = (422, {'error': 'nothing_heard', 'code': 'nothing_heard', 'message': 'Nothing heard.'});
    await say(t);
    expect(find.text('Nothing heard'), findsOneWidget);
    expect(find.text('Try again closer to the phone.'), findsOneWidget);
    server.refuse = (502, {'error': 'no_answer', 'code': 'no_answer', 'message': 'The speech service did not answer.'});
    await say(t);
    expect(find.text('What you said is kept here: try again.'), findsOneWidget);
    expect(find.text('Try again'), findsOneWidget);
    server.refuse = (400, {'error': 'too_long', 'code': 'too_long', 'message': 'Up to five minutes at a time.'});
    await say(t);
    expect(find.text('Too long'), findsOneWidget);
    server.refuse = (409, {'error': 'voice_off', 'code': 'voice_off', 'message': 'Voice is off for this business.'});
    await say(t);
    expect(find.text('Typing by voice is off'), findsOneWidget);
    expect(find.text('Voice is off for this business.'), findsOneWidget);
    expect(_micKey, findsNothing, reason: 'no microphone once voice is off');
    expect(t.widget<EditableText>(find.byType(EditableText).last).controller.text, '', reason: 'nothing typed');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('no network, then the service away: what was said is kept, and typed on Try again', (t) async {
    final (_, server, _) = await open(t, (c) => _Opener(c: c, x: _student('')));
    server.down = true;
    await say(t);
    expect(find.text('No network'), findsOneWidget);
    server.down = false;
    server.refuse = (502, {'error': 'no_answer', 'code': 'no_answer', 'message': 'The speech service did not answer.'});
    await t.tap(find.text('Try again'));
    await _settle(t);
    expect(find.text('Not written down yet'), findsOneWidget);
    server.refuse = null;
    server.words = 'A good term.';
    await t.tap(find.text('Try again'));
    await _settle(t);
    expect(t.widget<EditableText>(find.byType(EditableText).last).controller.text, 'A good term.');
    expect(find.text('Try again'), findsNothing);
    expect(find.text('Typed by voice'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
    // Thrown away: gone, and nothing typed.
    server.down = true;
    await say(t);
    await t.tap(find.text('Throw it away'));
    await _settle(t);
    expect(find.text('Try again'), findsNothing);
    expect(find.text('No network'), findsNothing);
    expect(t.widget<EditableText>(find.byType(EditableText).last).controller.text, 'A good term.');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('Cancel while it listens: nothing sent, nothing typed', (t) async {
    final (_, server, mic) = await open(t, (c) => _Opener(c: c, x: _student('')));
    await t.tap(_micKey);
    await t.pump(const Duration(seconds: 2));
    await t.tap(find.byKey(const Key('voice-type-cancel')));
    await _settle(t);
    expect(mic.kept, isFalse);
    expect(server.typed, isEmpty);
    expect(_micKey, findsOneWidget, reason: 'back to the box');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('the microphone refused, or busy: said as the voice command says it', (t) async {
    await open(t, (c) => _Opener(c: c, x: _student('')), mic: _Mic(allowed: false));
    await t.tap(_micKey);
    await _settle(t);
    expect(find.text('Taskiem may not use the microphone. Allow it in the phone’s settings.'), findsOneWidget);
    expect(_micKey, findsOneWidget, reason: 'back to the box');
  });

  testWidgets('the microphone busy with a call: said so', (t) async {
    await open(t, (c) => _Opener(c: c, x: _student('')), mic: _Mic(busy: true));
    await t.tap(_micKey);
    await _settle(t);
    expect(find.text('The microphone is busy'), findsOneWidget);
  });

  testWidgets('five minutes at most: it stops by itself and types what was said', (t) async {
    final (_, server, mic) = await open(t, (c) => _Opener(c: c, x: _student('')));
    await t.tap(_micKey);
    await t.pump();
    await t.pump(const Duration(minutes: 5, seconds: 1));
    await _settle(t);
    expect(mic.kept, isTrue);
    expect(server.typed, hasLength(1));
    expect(find.text('Typed by voice'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('leaving while it listens: nothing sent, nothing kept', (t) async {
    final (_, server, mic) = await open(t, (c) => _Opener(c: c, x: _student('')));
    await t.tap(_micKey);
    await t.pump(const Duration(seconds: 2));
    await t.pumpWidget(const SizedBox());
    await t.pump();
    expect(mic.kept, isFalse);
    expect(server.typed, isEmpty);
  });

  testWidgets('Settings › Voice: typing by voice on or off for this person', (t) async {
    await open(t, (c) => VoiceSettingsPage(auth: c.auth));
    await t.scrollUntilVisible(find.text('Counted'), 200);
    expect(find.text('Typing by voice'), findsOneWidget);
    expect(find.text('In long boxes'), findsOneWidget);
    expect(find.text('Only the words you keep in the box. The recording is not kept.'), findsOneWidget);
    expect(find.text('In this month’s voice minutes · 41 of 300 used'), findsOneWidget);
    expect(find.text('Voice off for the business turns this off too.'), findsOneWidget);
    final sw = find.byWidgetPredicate((w) => w is TkSwitch && w.label == 'Typing by voice in long boxes');
    expect(t.widget<TkSwitch>(sw).on, isTrue);
    await t.ensureVisible(sw);
    await t.pump();
    await t.tap(sw);
    await t.pump();
    expect(VoiceTyping.mine.value, isFalse);
    expect(t.widget<TkSwitch>(sw).on, isFalse);
  });

  testWidgets('looks: the comment box with the microphone, listening, and typed', (t) async {
    final (_, _, mic) = await open(t, (c) => _Opener(c: c, x: _student('')));
    TkField.debugHideCaret = true;
    addTearDown(() => TkField.debugHideCaret = false);
    await looks(t, 'voice-type-mic');
    await t.tap(_micKey);
    await t.pump();
    for (var i = 0; i < 40; i++) {
      mic.levels.add((i * 37 % 10) / 10);
      await t.pump(const Duration(milliseconds: 250));
    }
    await looks(t, 'voice-type-listening');
    await t.tap(_doneKey);
    await _settle(t);
    await t.pump(const Duration(seconds: 5));
    await looks(t, 'voice-type-typed');
    await t.pump(const Duration(seconds: 6));
  });
}
