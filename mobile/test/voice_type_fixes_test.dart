// Typing by voice, the review's fixes (V5 2, 3, 7, 9, 10): a page's Save
// waits while any box on it is over its limit, and finishes a listening
// box first; words being written are not lost when the box goes away
// (Head's comments, Next); one box listens at a time; the failures'
// titles; no microphone in a name, a scanned code or a list of choices.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show MadeTool, SavedKind, SavedKindField;
import 'package:taskiem/api/transport.dart' show ApiError;
import 'package:taskiem/chat/approve.dart' show TkTextBox;
import 'package:taskiem/chat/made_tools.dart' show MadeToolSheet;
import 'package:taskiem/chat/saved_accounts.dart' show SavedApi;
import 'package:taskiem/chat/saved_kinds.dart' show SavedKindSheet;
import 'package:taskiem/chat/things_page.dart' show AddThingSheet;
import 'package:taskiem/kit/boxes.dart' show TkBoxesWait;
import 'package:taskiem/kit/kit.dart' show TkAppLook, TkButton, TkSmallButton;
import 'package:taskiem/kit/mobile.dart' show TkFormSheet, TkListRow;
import 'package:taskiem/kit/sheet.dart' show TkCta, TkKitField;
import 'package:taskiem/main.dart';
import 'package:taskiem/school/results_check.dart';
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_mic.dart' show VoiceRecorder;
import 'package:taskiem/voice/voice_type.dart';

import 'results_fixture.dart';
import 'support.dart';

class _Mic implements VoiceRecorder {
  final levels = StreamController<double>.broadcast();
  bool? kept;
  @override
  Future<bool> start() async => true;
  @override
  Stream<void> get interrupted => const Stream.empty();
  @override
  Stream<double> get level => levels.stream;
  @override
  Future<Uint8List?> stop({required bool keep}) async {
    kept = keep;
    return keep ? Uint8List.fromList(List.filled(64, 7)) : null;
  }

  @override
  void dispose() {}
}

/// POST /v1/voice/type answers [words]; while [hold] is set, it waits for it.
class _Server {
  String words = 'Reads well.';
  Completer<void>? hold;
  int typed = 0;

  Future<http.Response?> answer(http.Request req) async {
    if (req.url.path == '/v1/voice/type') {
      typed++;
      await hold?.future;
      return http.Response(jsonEncode({'text': words, 'seconds': 3}), 200, headers: {'content-type': 'application/json'});
    }
    return resultsServer(req);
  }
}

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

final _mic = find.byKey(const ValueKey('voice-type-mic'));
final _done = find.byKey(const ValueKey('voice-type-done'));

bool _enabled(WidgetTester t, String label) {
  final b = find.ancestor(of: find.text(label), matching: find.byWidgetPredicate((w) => w is Semantics && w.properties.button == true));
  return t.widget<Semantics>(b.first).properties.enabled == true;
}

void main() {
  setUpAll(loadFonts);
  tearDown(VoiceTyping.debugReset);

  Future<(Fixture, _Server, _Mic)> open(WidgetTester t, Widget Function(Fixture f, dynamic auth) home) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final server = _Server();
    final auth = f.auth(also: server.answer);
    final mic = _Mic();
    VoiceTyping.debugSet(transport: auth.transport, recorder: () => mic);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(f, auth)));
    await _settle(t);
    return (f, server, mic);
  }

  // V5-2: done once in the kit, so every box with a limit is covered.
  testWidgets('a sheet’s Save waits while any box on it is over its limit, whatever the screen', (t) async {
    final a = TextEditingController(), b = TextEditingController();
    var saved = 0;
    final (_, server, _) = await open(
      t,
      (_, _) => TkAppLook(
        child: TkFormSheet(
          title: 'Decline',
          action: 'Save',
          onAction: () => saved++,
          children: [
            TkKitField(label: 'Why', child: TkTextBox(controller: a, lines: 3, max: 30)),
            TkKitField(label: 'Note', child: TkTextBox(controller: b, lines: 3, max: 500)),
          ],
        ),
      ),
    );
    expect(_enabled(t, 'Save'), isTrue);
    server.words = 'The goods came torn and late, twice this month.';
    await t.tap(_mic.first);
    await t.pump(const Duration(seconds: 2));
    await t.tap(_done);
    await _settle(t);
    expect(a.text.runes.length, greaterThan(30), reason: 'typed by voice in whole');
    expect(_enabled(t, 'Save'), isFalse, reason: 'the first box is over');
    await t.tap(find.text('Save'));
    await t.pump();
    expect(saved, 0);
    a.text = 'Torn.';
    await t.pump();
    expect(_enabled(t, 'Save'), isTrue);
    await t.tap(find.text('Save'));
    await t.pump();
    expect(saved, 1);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('Save tapped while a box listens: the words go in first, then it saves', (t) async {
    final a = TextEditingController(text: 'Good.');
    final got = <String>[];
    final (_, server, mic) = await open(
      t,
      (_, _) => TkAppLook(
        child: Column(
          children: [
            TkKitField(label: 'Why', child: TkTextBox(controller: a, lines: 3, max: 500)),
            TkCta(label: 'Save', onTap: () => got.add(a.text)),
          ],
        ),
      ),
    );
    await t.tap(_mic);
    await t.pump(const Duration(seconds: 2));
    await t.tap(find.text('Save'));
    await _settle(t);
    expect(server.typed, 1);
    expect(mic.kept, isTrue, reason: 'finished, not thrown away');
    expect(got, ['Good. Reads well.']);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a primary small button, a modal form’s button and any Save wrapped in TkBoxesWait wait too', (t) async {
    final a = TextEditingController(text: 'x' * 40);
    var n = 0;
    await open(
      t,
      (_, _) => TkAppLook(
        child: Column(
          children: [
            TkKitField(label: 'Why', child: TkTextBox(controller: a, lines: 3, max: 30)),
            TkSmallButton(label: 'Send the offer', primary: true, onPressed: () => n++),
            TkButton(label: 'Decline the order', primary: true, onPressed: () => n++),
            TkBoxesWait(onTap: () => n++, builder: (go) => TkSmallButton(label: 'Void invoice', danger: true, onPressed: go)),
            TkSmallButton(label: 'Keep it', onPressed: () => n++),
          ],
        ),
      ),
    );
    for (final w in ['Send the offer', 'Decline the order', 'Void invoice']) {
      expect(_enabled(t, w), isFalse, reason: w);
      await t.tap(find.text(w));
      await t.pump();
    }
    expect(n, 0);
    await t.tap(find.text('Keep it'));
    expect(n, 1, reason: 'a quiet button saves nothing typed: it never waits');
    a.text = 'Short.';
    await t.pump();
    for (final w in ['Send the offer', 'Decline the order', 'Void invoice']) {
      await t.tap(find.text(w));
      await t.pump();
    }
    expect(n, 4);
  });

  // V5-3.
  testWidgets('the head’s comments: Next while the box listens finishes it, and the words stay with the student', (t) async {
    final (_, server, _) = await open(t, (_, auth) => HeadCommentsPage(auth: auth, path: '/v1/schools/results/terms/t1/classes/c1'));
    server.words = 'An excellent term.';
    await t.tap(_mic);
    await t.pump(const Duration(seconds: 2));
    await t.tap(find.text('Next: Amina'));
    await _settle(t);
    expect(server.typed, 1);
    expect(find.bySemanticsLabel('Open the head’s comment for Amina Yusuf'), findsNothing, reason: 'moved on once the words were in: hers is the box open now');
    expect(find.widgetWithText(TkListRow, '“An excellent term.”'), findsOneWidget, reason: 'Chidinma’s row');
    expect(find.text('Save 1 change'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a box gone while its words are being written: they still go in the words the page keeps', (t) async {
    final c = TextEditingController(text: 'Kind.');
    var shown = true;
    late StateSetter set;
    final (_, server, _) = await open(
      t,
      (_, _) => TkAppLook(
        child: StatefulBuilder(
          builder: (context, s) {
            set = s;
            return shown ? TkKitField(label: 'Comment', child: TkTextBox(controller: c, lines: 3, max: 500)) : const SizedBox();
          },
        ),
      ),
    );
    server.hold = Completer<void>();
    await t.tap(_mic);
    await t.pump(const Duration(seconds: 2));
    await t.tap(_done);
    await t.pump();
    expect(find.text('Writing it down…'), findsOneWidget);
    set(() => shown = false);
    await t.pump();
    server.hold!.complete();
    await _settle(t);
    expect(c.text, 'Kind. Reads well.');
    expect(VoiceTyping.active.value, isNull);
  });

  // V5-7.
  testWidgets('one box at a time: while one listens the others have no microphone, and starting one finishes another', (t) async {
    final a = TextEditingController(), b = TextEditingController();
    final (_, server, _) = await open(
      t,
      (_, _) => TkAppLook(
        child: Column(
          children: [
            TkKitField(label: 'One', child: TkTextBox(controller: a, lines: 3)),
            TkKitField(label: 'Two', child: TkTextBox(controller: b, lines: 3)),
          ],
        ),
      ),
    );
    expect(_mic, findsNWidgets(2));
    await t.tap(_mic.first);
    await t.pump(const Duration(seconds: 1));
    expect(_mic, findsNothing, reason: 'the other box’s microphone is hidden while one listens');
    await t.tap(_done);
    await _settle(t);
    expect(_mic, findsNWidgets(2));
    // Started another way (a screen reader's action) while the first listens.
    await t.tap(_mic.first);
    await t.pump(const Duration(seconds: 1));
    final first = VoiceTyping.active.value!;
    final second = VoiceTyper(b);
    addTearDown(second.dispose);
    unawaited(second.start());
    await _settle(t);
    expect(identical(VoiceTyping.active.value, second), isTrue);
    expect(first.phase, VoiceTypePhase.idle);
    expect(server.typed, 2, reason: 'the first finished, its words sent');
    expect(a.text, 'Reads well. Reads well.');
    unawaited(second.cancel());
    await _settle(t);
    expect(VoiceTyping.active.value, isNull);
    await t.pump(const Duration(seconds: 6));
  });

  // V5-9.
  test('the failures’ titles: length unknown is Not read, too large is Too big', () {
    expect(voiceTypeProblem(ApiError(400, {'error': 'length_unknown'})).title, 'Not read');
    expect(voiceTypeProblem(ApiError(413, {'error': 'too_large'})).title, 'Too big');
    expect(voiceTypeProblem(ApiError(400, {'error': 'too_long'})).title, 'Too long');
  });

  // V5-10.
  testWidgets('no microphone in a thing’s name, a scanned code, or a kind’s list of choices', (t) async {
    await open(t, (_, auth) => AddThingSheet(auth: auth));
    expect(find.descendant(of: find.widgetWithText(TkKitField, 'Name'), matching: _mic), findsNothing);

    final f = Fixture('chat-tools');
    final auth = f.auth();
    VoiceTyping.debugSet(transport: auth.transport, recorder: _Mic.new);
    final tool = MadeTool.fromJson({
      'workflow_id': '0193a000-0000-7000-8000-0000000000c1',
      'environment': 'prod',
      'version': 1,
      'command': 'count-item',
      'name': 'Count an item',
      'about': 'How many',
      'says': <String>[],
      'care': {'level': 'answers'},
      'answer': 'text',
      'always_ask': false,
      'inputs': {
        'type': 'object',
        'required': ['item'],
        'properties': {
          'item': {'type': 'scan', 'title': 'Item', 'why': 'the code on the pack', 'formats': ['ean_13']},
        },
      },
    });
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: MadeToolSheet(auth: auth, tool: tool)));
    await _settle(t);
    final item = find.byWidgetPredicate((w) => w is TkKitField && w.label.startsWith('Item'));
    expect(item, findsOneWidget);
    expect(find.descendant(of: item, matching: find.byType(TkTextBox)), findsOneWidget);
    expect(find.descendant(of: item, matching: _mic), findsNothing, reason: 'a code, scanned or typed');

    final kind = SavedKind(
      count: 0,
      createdAt: DateTime.utc(2026, 12),
      updatedAt: DateTime.utc(2026, 12),
      id: 'k1',
      name: 'Cars',
      fields: const [SavedKindField(label: 'Colour', type: 'choice', options: ['Red', 'Blue'])],
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TkAppLook(child: SavedKindSheet(api: SavedApi(auth, false), kind: kind))));
    await _settle(t);
    // The field's own sheet holds its choices.
    await t.tap(find.bySemanticsLabel(RegExp('^Change Colour')));
    await _settle(t);
    expect(find.text('Its choices'), findsOneWidget);
    expect(find.descendant(of: find.widgetWithText(TkKitField, 'Its choices'), matching: _mic), findsNothing);
  });
}
