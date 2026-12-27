// A voice note in the Taskiem chat, and the reply's "Heard:" quote
// (voice_note_card.dart; web ChatVoiceNote.tsx; decided with the founder on
// 10 December 2026): the person's note drawn with its bars and length,
// playable while its recording is kept; "Delete the recording" among the
// held message's actions, asked first, after which it says the recording
// is no longer kept and no longer plays; Taskiem's reply with what was
// heard quoted at its top and the beta line under the answer. Pictured
// light and dark.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/chat/voice_note_card.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_player.dart' show VoiceRecording;

import 'looks.dart';
import 'support.dart';

const _note = '0193a1b2-0000-7000-8000-000000000001';
const _old = '0193a1b2-0000-7000-8000-000000000003';
const _beta = 'Voice notes are in beta, so please check this.';

final _messages = <Map<String, dynamic>>[
  {'id': _old, 'channel': 'web', 'inbound': true, 'kind': 'voice', 'text': 'Voice note', 'created_at': '2026-11-11T13:10:00Z', 'voice': {'seconds': 12, 'playable': false}},
  {
    'id': '0193a1b2-0000-7000-8000-000000000004',
    'channel': 'web',
    'inbound': false,
    'kind': 'text',
    'text': 'Today: ₦52,000 in, 6 sales.',
    'created_at': '2026-11-11T13:10:02Z',
    'heard': {'words': 'status', 'note': _beta},
  },
  {'id': _note, 'channel': 'web', 'inbound': true, 'kind': 'voice', 'text': 'Voice note', 'created_at': '2026-11-11T13:20:00Z', 'voice': {'seconds': 4, 'playable': true}},
  {
    'id': '0193a1b2-0000-7000-8000-000000000002',
    'channel': 'web',
    'inbound': false,
    'kind': 'text',
    'text': 'Sold 3 Rice, 25kg bag: ₦144,000 (cash)',
    'created_at': '2026-11-11T13:20:02Z',
    'heard': {'words': 'sold three rice cash', 'note': _beta},
  },
];

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
  }

  http.Response json(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});

  /// The Taskiem chat with the notes and their replies. Returns the
  /// requests.
  Future<List<String>> open(WidgetTester t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-taskiem');
    final asked = <String>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        asked.add('${req.method} ${req.url.path}');
        if (req.method == 'GET' && req.url.path == '/v1/taskiem-chat') {
          return json({'messages': req.url.queryParameters.isEmpty ? _messages : <Object>[]});
        }
        if (req.method == 'GET' && req.url.path == '/v1/chat-alerts') return json({'alerts': <Object>[]});
        if (req.method == 'GET' && req.url.path == '/v1/chat-briefing') return http.Response('{"error":"none"}', 404);
        if (req.method == 'GET' && req.url.path.endsWith('/recording')) {
          return http.Response.bytes(utf8.encode('OggS'), 200, headers: {'content-type': 'audio/ogg'});
        }
        if (req.method == 'DELETE' && req.url.path.endsWith('/recording')) return http.Response('', 204);
        return null;
      }),
      now: () => f.at,
    )..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await settle(t);
    return asked;
  }

  test('the words: played, gone or words; the quote; deleted', () {
    TaskiemMessage m(Map<String, dynamic> j) => TaskiemMessage.fromJson(j);
    expect(voiceNoteState(m(_messages[2])), VoiceNoteState.play);
    expect(voiceNoteState(m(_messages[0])), VoiceNoteState.gone);
    expect(voiceNoteState(m(_messages[2]), local: true), VoiceNoteState.words, reason: 'still being sent');
    expect(voiceNoteState(m({..._messages[2]}..remove('voice'))), VoiceNoteState.words, reason: 'a note whose recording was never kept');
    expect(voiceNoteState(m(_messages[3])), VoiceNoteState.words);
    final reply = m(_messages[3]);
    expect(heardLine(heardOf(reply)!), 'Heard: “sold three rice cash”');
    expect(heardWords(reply), 'Heard: “sold three rice cash”\nSold 3 Rice, 25kg bag: ₦144,000 (cash)\n$_beta');
    expect(heardOf(m(_messages[2])), isNull, reason: 'the person says nothing heard');
    expect(heardOf(m({..._messages[3], 'heard': {'words': ' '}})), isNull);
    final gone = withoutRecording(m(_messages[2]));
    expect((gone.voice!.seconds, gone.voice!.playable, gone.id), (4, false, _note));
    expect(taskiemVoicePath(_note), '/v1/taskiem-chat/$_note/recording');
  });

  testWidgets('the note with its bars and length, the one whose recording went, the replies with what was heard', (t) async {
    final asked = await open(t);
    expect(find.byType(VoiceRecording), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp(r'^Your voice note, 0:04')), findsOneWidget);
    expect(asked, contains('GET /v1/taskiem-chat/$_note/recording'), reason: 'fetched as it shows, to play at once');
    expect(find.text('The recording is no longer kept.'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp(r'^Your voice note, 0:12\. The recording is no longer kept\.')), findsOneWidget);
    expect(find.text('Heard: “sold three rice cash”'), findsOneWidget);
    expect(find.text('Heard: “status”'), findsOneWidget);
    expect(find.text(_beta), findsNWidgets(2));
    expect(find.textContaining('I heard'), findsNothing);
    await looks(t, 'taskiem-voice-note');
  });

  testWidgets('Delete the recording, held: asked first, then the note no longer plays', (t) async {
    final asked = await open(t);
    // A note whose recording went: nothing to do with it.
    await t.longPress(find.text('The recording is no longer kept.'));
    await t.pumpAndSettle();
    expect(heldActions(t), isEmpty);

    await t.longPress(find.byType(VoiceRecording));
    await t.pumpAndSettle();
    expect(heldActions(t), contains('Delete the recording'));
    await chooseHeld(t, 'Delete the recording');
    await t.pumpAndSettle();
    expect(find.text('Delete the recording?'), findsOneWidget);
    await t.tap(find.text('Delete recording'));
    await t.pump();
    await settle(t);
    expect(asked.where((a) => a == 'DELETE /v1/taskiem-chat/$_note/recording'), hasLength(1));
    expect(find.byType(VoiceRecording), findsNothing);
    expect(find.text('The recording is no longer kept.'), findsNWidgets(2));
    expect(find.text('Recording deleted'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
    await t.pump(const Duration(milliseconds: 400));
    await looks(t, 'taskiem-voice-note-deleted');
  });
}
