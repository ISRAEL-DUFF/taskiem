// One voice command, to sort it (docs/spec/voice.md §7; drawings 8 and 9):
// when and who, its recording to play, what was heard, why it waits, what
// Taskiem did, and the one thing to do next: Change the words, Do it,
// Send, Pay, or It was said twice: fine; Nothing to do and Don't send in
// words. The recording can be deleted here; its words stay.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/groups.dart' show askSure;
import '../chat/words.dart' show whenWords;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/icon.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, showTkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_list.dart' show voiceStateWords;
import 'voice_player.dart';
import 'voice_queue.dart';

/// The page's title: what the command waits for, or what became of it.
String voiceTitle(VoiceCommand c) {
  if (c.j['twice'] == true && c.j['twice_seen'] != true && !c.toSortState) return 'Said twice?';
  return switch (c.state) {
    'unsorted' => c.reason == 'Nothing was heard' ? 'Nothing heard' : 'Not understood',
    'held' => 'Message to check',
    'ready_to_pay' => 'Ready to pay',
    'waiting' => 'Waiting for your tap',
    _ => voiceStateWords(c),
  };
}

extension on VoiceCommand {
  bool get toSortState => const {'held', 'ready_to_pay', 'unsorted', 'waiting'}.contains(state);
}

class VoiceCommandPage extends StatefulWidget {
  const VoiceCommandPage({super.key, required this.auth, required this.command, this.onOpenPath, this.now = DateTime.now});
  final Auth auth;
  final VoiceCommand command;

  /// Opens a path in the app (a payment to pay).
  final void Function(String path)? onOpenPath;
  final DateTime Function() now;

  @override
  State<VoiceCommandPage> createState() => _VoiceCommandPageState();
}

class _VoiceCommandPageState extends State<VoiceCommandPage> {
  late VoiceCommand _c = widget.command;
  bool _busy = false;

  Future<void> _post(String what, [Map<String, dynamic>? body]) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final res = await widget.auth.transport.send('POST', '$voiceApi/${_c.id}/$what', body: body ?? const {});
      if (!mounted) return;
      if (res is Map) {
        final now = VoiceCommand(res.cast<String, dynamic>());
        setState(() => _c = now);
        showTkToast(context, now.line.isNotEmpty ? now.line : voiceStateWords(now));
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _changeWords() async {
    final words = await showTkSheet<String>(context, (_) => VoiceWordsSheet(words: _c.words));
    if (words != null && mounted) await _post('text', {'words': words});
  }

  Future<void> _deleteRecording() async {
    if (!await askSure(context, title: 'Delete the recording?', body: 'Its words stay, and what it recorded.', ok: 'Delete', danger: true)) return;
    try {
      await widget.auth.transport.send('DELETE', '$voiceApi/${_c.id}/recording');
      if (!mounted) return;
      setState(() => _c = VoiceCommand({..._c.j, 'has_recording': false}));
      showTkToast(context, 'Recording deleted');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final c = _c;
    final twice = c.j['twice'] == true && c.j['twice_seen'] != true;
    final madeId = c.j['made_id'] as String?;
    final crumb = [
      whenWords(c.saidAt, widget.now()),
      if (c.byName.isNotEmpty) c.byName,
      if (c.seconds > 0) '0:${c.seconds.toString().padLeft(2, '0')}',
    ].join(' · ');

    // The one thing to do next, and the others in words.
    final (String, VoidCallback)? cta = switch (c.state) {
      'unsorted' => ('Change the words', _changeWords),
      'waiting' => ('Do it', () => unawaited(_post('send'))),
      'held' => ('Send', () => unawaited(_post('send'))),
      'ready_to_pay' when madeId != null && widget.onOpenPath != null => ('Pay', () => widget.onOpenPath!('/payments/$madeId')),
      _ when twice => ('It was said twice: fine', () => unawaited(_post('seen'))),
      _ => null,
    };
    final words = <TkTextButton>[
      if (c.state == 'waiting' || c.state == 'ready_to_pay') TkTextButton(label: 'Change the words', onTap: _busy ? null : _changeWords),
      if (c.state == 'held') TkTextButton(label: 'Change first', onTap: _busy ? null : _changeWords),
      if (c.state == 'held') TkTextButton(label: "Don't send", danger: true, onTap: _busy ? null : () => unawaited(_post('dont-send'))),
      if (const {'unsorted', 'waiting', 'ready_to_pay', 'answered'}.contains(c.state))
        TkTextButton(label: 'Nothing to do', onTap: _busy ? null : () => unawaited(_post('nothing'))),
    ];
    final note = switch (c.state) {
      'unsorted' => 'Changed words are read again, as if said.',
      'held' => 'Nothing is made or sent until you send it. Don’t send makes nothing.',
      'ready_to_pay' => 'Paying asks for your PIN.',
      'waiting' => 'Nothing is recorded until you tap.',
      _ when twice => 'Both were recorded. If one is wrong, change it where it was recorded.',
      _ => null,
    };
    final why = switch (c.state) {
      'unsorted' => 'Listen, then change the words, or leave it with Nothing to do.',
      'waiting' => 'Check it was heard right, then tap Do it.',
      _ => null,
    };

    return TkPageScreen(
      title: voiceTitle(c),
      backLabel: 'Back to voice commands',
      description: 'A voice command: what was said, and what became of it. The recording is kept for the business\'s keeping time; its words stay.',
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(4, 0, 4, 12),
          child: Text(crumb, style: tkText(size: 14, color: t.muted)),
        ),
        if (c.hasRecording)
          VoiceRecording(auth: widget.auth, id: c.id, seconds: c.seconds)
        else
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4),
            child: Text('The recording is no longer kept.', style: tkText(size: 14, color: t.muted)),
          ),
        const SizedBox(height: 18),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('What was heard', style: tkText(size: 13, color: t.muted)),
              const SizedBox(height: 4),
              Text(c.words.isEmpty ? 'Nothing' : '“${c.words}”', style: tkText(size: 16.5, lineHeight: 1.35, color: t.text)),
            ],
          ),
        ),
        if (c.reason.isNotEmpty && c.toSortState) ...[
          const SizedBox(height: 14),
          TkCallout(leading: TkIcon('b-alert', size: 20, color: look.orangeInk), title: c.reason, sub: why, subLines: 3, color: look.orange),
        ],
        if (c.line.isNotEmpty)
          TkSection(
            title: c.state == 'held' ? 'Will be made when you send' : 'What Taskiem did',
            inset: 56,
            children: [TkListRow(title: c.line, titleLines: 3, icon: c.state == 'held' ? 'b-send' : 'b-check', chevron: false)],
          ),
        if (cta != null) ...[
          const SizedBox(height: 20),
          TkCta(label: cta.$1, onTap: _busy ? null : cta.$2),
        ],
        if (words.isNotEmpty) ...[
          const SizedBox(height: 8),
          Wrap(alignment: WrapAlignment.center, spacing: 24, children: words),
        ],
        if (note != null)
          Padding(
            padding: const EdgeInsets.fromLTRB(12, 12, 12, 0),
            child: Text(note, textAlign: TextAlign.center, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
          ),
        if (c.hasRecording)
          TkSection(
            inset: 56,
            children: [
              TkListRow(title: 'Delete the recording', sub: 'Its words stay', icon: 'b-trash', chevron: false, onTap: _deleteRecording),
            ],
          ),
      ],
    );
  }
}

/// Change the words: typed as they should have been heard, read again.
class VoiceWordsSheet extends StatefulWidget {
  const VoiceWordsSheet({super.key, required this.words});
  final String words;

  @override
  State<VoiceWordsSheet> createState() => _VoiceWordsSheetState();
}

class _VoiceWordsSheetState extends State<VoiceWordsSheet> {
  late final _words = TextEditingController(text: widget.words);

  @override
  void initState() {
    super.initState();
    _words.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _words.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Change the words',
    crumb: 'Read again as you put them',
    action: 'Read it',
    onAction: _words.text.trim().isEmpty ? null : () => Navigator.of(context).pop(_words.text.trim()),
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(children: [TkKitField(label: 'What was said', child: TkTextBox(controller: _words, lines: 3, height: 92, size: 15))]),
    ],
  );
}
