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
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, showTkSheet;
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

  /// Send all checked (§7): the held messages, each checked, sent at once.
  Future<void> _sendAll(List<VoiceCommand> held) async {
    final ids = await showTkSheet<List<String>>(context, (_) => VoiceSendAllSheet(held: held));
    if (ids == null || ids.isEmpty || !mounted) return;
    try {
      final res = await widget.queue.auth.transport.send('POST', '$voiceApi/send', body: {'ids': ids});
      if (!mounted) return;
      final results = res is Map ? (res['results'] as List? ?? const []) : const [];
      final sent = res is Map ? (res['sent'] as num?)?.toInt() ?? 0 : 0;
      final failed = [for (final x in results) if (x is Map && x['sent'] != true) x['error'] as String? ?? 'Not sent'];
      showTkToast(
        context,
        failed.isEmpty ? (sent == 1 ? '1 message sent' : '$sent messages sent') : '$sent sent · ${failed.length} not: ${failed.first}',
        error: failed.isNotEmpty,
      );
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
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
    final held = [for (final c in rows) if (c.state == 'held') c];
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
        if (_tab == VoiceTab.toSort && held.length > 1) ...[
          const SizedBox(height: 20),
          TkCta(label: 'Send the messages (${held.length})', onTap: () => unawaited(_sendAll(held))),
        ],
      ],
    );
  }
}

/// The held messages to send, each checked; untick one to leave it.
class VoiceSendAllSheet extends StatefulWidget {
  const VoiceSendAllSheet({super.key, required this.held});
  final List<VoiceCommand> held;

  @override
  State<VoiceSendAllSheet> createState() => _VoiceSendAllSheetState();
}

class _VoiceSendAllSheetState extends State<VoiceSendAllSheet> {
  late final Set<String> _on = {for (final c in widget.held) c.id};

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Send the messages',
    crumb: 'Each checked one is sent now',
    action: _on.length == 1 ? 'Send 1' : 'Send ${_on.length}',
    onAction: _on.isEmpty ? null : () => Navigator.of(context).pop([for (final c in widget.held) if (_on.contains(c.id)) c.id]),
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkSection(
        inset: 16,
        children: [
          for (final c in widget.held)
            Semantics(
              checked: _on.contains(c.id),
              child: TkListRow(
                title: c.line.isNotEmpty ? c.line : c.words,
                titleLines: 2,
                sub: c.words.isNotEmpty && c.line.isNotEmpty ? '“${c.words}”' : '',
                icon: 'b-send',
                chevron: false,
                trailing: TkTick(_on.contains(c.id)),
                onTap: () => setState(() => _on.contains(c.id) ? _on.remove(c.id) : _on.add(c.id)),
              ),
            ),
        ],
      ),
    ],
  );
}
