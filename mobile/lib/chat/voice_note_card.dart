// A voice note in the Taskiem chat, and the reply's "Heard:" quote
// (api/chat_voice_note.go; decided with the founder on 10 December 2026).
// The person's voice note is drawn with its bars and length, as a people
// chat draws theirs (VoiceBars, attachments.dart), and plays while its
// recording is kept: kept as a voice command keeps its own, for the
// business's keeping time, with "Delete the recording" among the held
// message's actions. Once it is gone, its length and the words a voice
// command says for it. Taskiem's reply quotes what was heard at its top,
// the beta line under the answer (TaskiemChat.tsx, ChatVoiceNote.tsx).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show TaskiemMessage, TaskiemMessageHeard, TaskiemMessageVoice;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/modal.dart' show showTkToast;
import '../theme/look.dart';
import '../theme/theme.dart';
import '../voice/voice_player.dart' show VoiceRecording;
import '../voice/voice_queue.dart' show voiceClock;
import 'groups.dart' show askSure;

/// As a voice command says it once the recording went (voice_command.dart).
const noLongerKept = 'The recording is no longer kept.';

/// The note's recording, to play and to delete.
String taskiemVoicePath(String id) => '/v1/taskiem-chat/${Uri.encodeComponent(id)}/recording';

/// How a message of the person's draws: played, gone, or as words (a note
/// whose recording was never kept, one still being sent, any other).
enum VoiceNoteState { play, gone, words }

VoiceNoteState voiceNoteState(TaskiemMessage m, {bool local = false}) {
  final v = m.voice;
  if (m.kind != 'voice' || !m.inbound || local || v == null) return VoiceNoteState.words;
  return v.playable ? VoiceNoteState.play : VoiceNoteState.gone;
}

/// The quote at the top of the reply: Heard: “sold three rice cash”.
String heardLine(TaskiemMessageHeard h) => 'Heard: “${h.words.trim()}”';

/// What was heard on a reply, when there is something to quote.
TaskiemMessageHeard? heardOf(TaskiemMessage m) {
  final h = m.heard;
  if (m.inbound || h == null || h.words.trim().isEmpty) return null;
  return h;
}

/// The reply's words to copy: the quote, the answer, the beta line.
String heardWords(TaskiemMessage m) {
  final h = heardOf(m);
  if (h == null) return m.text;
  return [heardLine(h), m.text, h.note ?? ''].where((s) => s.trim().isNotEmpty).join('\n');
}

/// The message as it is once its recording was deleted.
TaskiemMessage withoutRecording(TaskiemMessage m) {
  final j = m.toJson();
  j['voice'] = TaskiemMessageVoice(seconds: m.voice?.seconds ?? 0, playable: false).toJson();
  return TaskiemMessage.fromJson(j);
}

/// Deletes the note's recording, asked first; the message as it is now,
/// or null when it was not deleted.
Future<TaskiemMessage?> deleteTaskiemRecording(BuildContext context, Auth auth, TaskiemMessage m) async {
  if (!await askSure(context, title: 'Delete the recording?', body: 'The note stays in the chat. Nobody can play the recording again.', ok: 'Delete recording', danger: true, icon: 'b-trash', cancel: 'Keep it')) return null;
  try {
    await auth.api.deleteTaskiemVoiceRecording(id: m.id);
    if (context.mounted) showTkToast(context, 'Recording deleted');
    return withoutRecording(m);
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return null;
  }
}

/// The person's own voice note in its bubble.
class TaskiemVoiceNote extends StatelessWidget {
  const TaskiemVoiceNote({super.key, required this.auth, required this.id, required this.voice});
  final Auth? auth;
  final String id;
  final TaskiemMessageVoice voice;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = auth;
    if (voice.playable && a != null) {
      return SizedBox(
        width: 240,
        child: VoiceRecording(
          key: ValueKey('taskiem-voice-$id'),
          auth: a,
          id: id,
          seconds: voice.seconds,
          path: taskiemVoicePath(id),
          label: 'Your voice note',
          bubble: true,
        ),
      );
    }
    return Semantics(
      label: 'Your voice note, ${voiceClock(voice.seconds)}. $noLongerKept',
      excludeSemantics: true,
      child: SizedBox(
        width: 240,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            SizedBox(
              height: 32,
              child: Row(
                children: [
                  TkIcon('b-mic', size: 18, color: t.chatOutMeta),
                  const SizedBox(width: 8),
                  Text(voiceClock(voice.seconds), style: tkText(size: 12, lineHeight: 1, color: t.chatOutMeta).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
                ],
              ),
            ),
            Text(noLongerKept, style: tkText(size: 13, lineHeight: 1.35, color: t.chatOutMeta)),
          ],
        ),
      ),
    );
  }
}

/// What was heard, as a quote at the top of the reply.
class HeardQuote extends StatelessWidget {
  const HeardQuote({super.key, required this.heard});
  final TaskiemMessageHeard heard;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Container(
      margin: const EdgeInsets.only(bottom: 6),
      padding: const EdgeInsets.fromLTRB(9, 5, 9, 5),
      decoration: BoxDecoration(
        color: t.tkSoft,
        border: Border(left: BorderSide(color: look.accent, width: 3)),
        borderRadius: BorderRadius.circular(6),
      ),
      child: Text(heardLine(heard), style: tkText(size: 13.5, lineHeight: 1.35, color: cssMix(t.text, t.muted, 0.75))),
    );
  }
}

/// The beta line under the answer.
class HeardNote extends StatelessWidget {
  const HeardNote({super.key, required this.heard});
  final TaskiemMessageHeard heard;

  @override
  Widget build(BuildContext context) {
    final note = heard.note?.trim() ?? '';
    if (note.isEmpty) return const SizedBox.shrink();
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.only(top: 4),
      child: Text(note, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
    );
  }
}
