// The voice list (docs/spec/voice.md §7; drawing 3): every voice command,
// newest first, with what became of it. To sort is the work after the
// rush: not sorted yet, held, ready to pay, waiting for a tap, said twice.
// Each row opens what it needs: Play, Change the words, Send, Don't send,
// Pay, Nothing to do. Waiting to send is what is still on this phone.

import 'dart:async';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:just_audio/just_audio.dart';
import 'package:path_provider/path_provider.dart';

import '../chat/approve.dart' show TkTextBox;
import '../chat/groups.dart' show pickAction;
import '../chat/words.dart' show whenWords;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField, showTkSheet;
import 'voice_queue.dart';

enum VoiceTab { toSort, all, phone }

/// What a state is called in the list.
String voiceStateWords(VoiceCommand c) => switch (c.state) {
  'recorded' => 'Recorded',
  'held' => 'Held: not sent yet',
  'ready_to_pay' => 'Ready to pay',
  'answered' => 'Answered',
  'unsorted' => 'Not sorted yet',
  'waiting' => 'Waiting for your tap',
  'nothing' => 'Nothing to do',
  'undone' => 'Undone',
  'sent' => 'Sent',
  'dont_send' => 'Not sent',
  'on_phone' => 'Waiting to send',
  _ => 'Being read',
};

class VoiceListPage extends StatefulWidget {
  const VoiceListPage({super.key, required this.queue, this.tab = VoiceTab.toSort, this.onOpenPath});
  final VoiceQueue queue;
  final VoiceTab tab;

  /// Opens a path in the app (a payment to pay).
  final void Function(String path)? onOpenPath;

  @override
  State<VoiceListPage> createState() => _VoiceListPageState();
}

class _VoiceListPageState extends State<VoiceListPage> {
  late VoiceTab _tab = widget.tab;
  List<VoiceCommand>? _list;
  String? _error;
  AudioPlayer? _player;
  String? _playing;

  @override
  void initState() {
    super.initState();
    widget.queue.addListener(_queueChanged);
    unawaited(_load());
  }

  @override
  void dispose() {
    widget.queue.removeListener(_queueChanged);
    unawaited(_player?.dispose());
    super.dispose();
  }

  void _queueChanged() {
    if (mounted) setState(() {});
  }

  Future<void> _load() async {
    if (_tab == VoiceTab.phone) return;
    try {
      final res = await widget.queue.auth.transport.send('GET', voiceApi, query: {if (_tab == VoiceTab.toSort) 'tab': 'to_sort', 'limit': '100'});
      if (!mounted || res is! Map) return;
      widget.queue.toSort = (res['to_sort'] as num?)?.toInt() ?? widget.queue.toSort;
      setState(() {
        _list = [for (final c in (res['commands'] as List? ?? const [])) VoiceCommand((c as Map).cast<String, dynamic>())];
        _error = null;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _post(VoiceCommand c, String what, [Map<String, dynamic>? body]) async {
    try {
      final res = await widget.queue.auth.transport.send('POST', '$voiceApi/${c.id}/$what', body: body ?? const {});
      if (!mounted) return;
      if (res is Map) {
        final now = VoiceCommand(res.cast<String, dynamic>());
        showTkToast(context, now.line.isNotEmpty ? now.line : voiceStateWords(now));
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    await _load();
  }

  Future<void> _play(VoiceCommand c) async {
    try {
      if (_playing == c.id && (_player?.playing ?? false)) {
        await _player?.pause();
        setState(() => _playing = null);
        return;
      }
      final bytes = await widget.queue.auth.transport.bytes('$voiceApi/${c.id}/recording');
      final dir = await getTemporaryDirectory();
      final file = File('${dir.path}/voice-${c.id}.m4a');
      await file.writeAsBytes(bytes, flush: true);
      final p = _player ??= AudioPlayer();
      await p.setFilePath(file.path);
      if (!mounted) return;
      setState(() => _playing = c.id);
      await p.play();
      if (mounted) setState(() => _playing = null);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  Future<void> _open(VoiceCommand c) async {
    final actions = <(String, String, String, bool)>[
      if (c.hasRecording) ('play', _playing == c.id ? 'Stop' : 'Play', 'b-play', false),
      if (c.state == 'ready_to_pay' && c.j['made_id'] is String) ('pay', 'Pay', 'b-bank', false),
      if (c.state == 'held' || c.state == 'waiting') ('send', c.state == 'held' ? 'Send' : 'Do it', 'b-check', false),
      if (const {'unsorted', 'waiting', 'held', 'ready_to_pay'}.contains(c.state)) ('text', 'Change the words', 'b-note', false),
      if (c.state == 'held') ('dont', "Don't send", 'b-x', false),
      if (c.j['twice'] == true && c.j['twice_seen'] != true) ('seen', 'It was said twice: fine', 'b-check', false),
      if (const {'unsorted', 'waiting', 'held', 'ready_to_pay', 'answered'}.contains(c.state)) ('nothing', 'Nothing to do', 'b-trash', true),
    ];
    if (actions.isEmpty) return;
    final why = c.reason.isNotEmpty ? c.reason : (c.line.isNotEmpty ? c.line : null);
    final pick = await pickAction(context, title: c.words.isNotEmpty ? '“${c.words}”' : 'Voice command', actions: actions, note: why);
    if (!mounted || pick == null) return;
    switch (pick) {
      case 'play':
        await _play(c);
      case 'pay':
        widget.onOpenPath?.call('/payments/${c.j['made_id']}');
      case 'send':
        await _post(c, 'send');
      case 'dont':
        await _post(c, 'dont-send');
      case 'seen':
        await _post(c, 'seen');
      case 'nothing':
        await _post(c, 'nothing');
      case 'text':
        final words = await showTkSheet<String>(context, (_) => _WordsSheet(words: c.words));
        if (words != null && mounted) await _post(c, 'text', {'words': words});
    }
  }

  @override
  Widget build(BuildContext context) {
    final now = DateTime.now();
    final q = widget.queue;
    final phone = [
      for (final v in q.waiting.reversed) VoiceCommand({'id': v.id, 'said_at': v.at.toUtc().toIso8601String(), 'state': 'on_phone', 'seconds': v.json['seconds']}),
    ];
    final rows = _tab == VoiceTab.phone ? phone : (_list ?? const <VoiceCommand>[]);
    return TkPageScreen(
      title: 'Voice commands',
      backLabel: 'Back',
      description: 'Everything said to Taskiem: what it recorded, and what waits for you. Recordings are kept for the business\'s keeping time.',
      onRefresh: _load,
      children: [
        TkChips<VoiceTab>(
          chips: [
            (VoiceTab.toSort, q.toSort > 0 ? 'To sort (${q.toSort})' : 'To sort'),
            (VoiceTab.all, 'All'),
            if (phone.isNotEmpty) (VoiceTab.phone, 'Waiting to send (${phone.length})'),
          ],
          on: _tab,
          onPick: (t) {
            setState(() => (_tab = t, _list = null));
            unawaited(_load());
          },
        ),
        if (_error != null) TkErrorBox(_error!),
        TkSection(
          inset: 56,
          empty: _list == null && _tab != VoiceTab.phone
              ? 'Loading…'
              : switch (_tab) {
                  VoiceTab.toSort => 'Nothing to sort.',
                  VoiceTab.all => 'Nothing said yet. Tap the microphone and say a sale.',
                  VoiceTab.phone => 'Nothing waiting to send.',
                },
          children: [
            for (final c in rows)
              TkListRow(
                title: c.words.isNotEmpty ? c.words : (c.onPhone ? 'Recorded on this phone' : 'Voice command'),
                titleLines: 2,
                sub: [
                  whenWords(c.saidAt, now),
                  if (c.byName.isNotEmpty) c.byName,
                  voiceStateWords(c),
                  if (c.reason.isNotEmpty) c.reason else if (c.line.isNotEmpty) c.line,
                ].join(' · '),
                icon: c.onPhone ? 'b-cloud-off' : (c.toSort ? 'b-inbox' : 'b-mic'),
                chevron: false,
                onTap: c.onPhone ? null : () => _open(c),
              ),
          ],
        ),
      ],
    );
  }
}

class _WordsSheet extends StatefulWidget {
  const _WordsSheet({required this.words});
  final String words;

  @override
  State<_WordsSheet> createState() => _WordsSheetState();
}

class _WordsSheetState extends State<_WordsSheet> {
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
