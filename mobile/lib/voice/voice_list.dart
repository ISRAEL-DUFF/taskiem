// The voice list (docs/spec/voice.md §7; drawing 3): every voice command,
// newest first, with what became of it. To sort is the work after the
// rush: not sorted yet, held, ready to pay, waiting for a tap, said twice.
// Each row opens its own page (voice_command.dart) to play and sort it. Waiting to send is what is still on this phone.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../chat/words.dart' show whenWords;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/page.dart';
import 'voice_command.dart';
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

  @override
  void initState() {
    super.initState();
    widget.queue.addListener(_queueChanged);
    unawaited(_load());
  }

  @override
  void dispose() {
    widget.queue.removeListener(_queueChanged);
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

  Future<void> _open(VoiceCommand c) async {
    await tkPush<void>(context, VoiceCommandPage(auth: widget.queue.auth, command: c, onOpenPath: widget.onOpenPath));
    if (mounted) await _load();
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
