// The voice page (docs/spec/voice.md §7, §25; the buddy's drawings 3, 5
// and 9): everything said to Taskiem, newest first, with what became of
// it. Questions is what waits for the person: messages to send, payments,
// what Taskiem could not finish. Notes is what was said to be kept, with
// a search. Everything is all of it. Each row opens its own page
// (voice_command.dart). Waiting to send is what is still on this phone,
// with Try sending now (drawing 7). A full page ends in Show older. An
// answer that comes after a newer ask (another tab, another search) is
// not shown.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../chat/groups.dart' show askSure;
import '../chat/words.dart' show clock, dayLabel, whenWords;
import '../kit/filters.dart' show TkAnswers;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/list.dart' show TkSearchBox;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkSheet, showTkSheet;
import '../kit/icon.dart';
import '../kit/look.dart' show TkCallout;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_command.dart';
import 'voice_pay.dart';
import 'voice_queue.dart';

enum VoiceTab { toSort, notes, all, phone }

/// Opens the Voice list over the app (set by the app's tabs, main.dart):
/// for pages that have no queue of their own, as Settings › Voice, and
/// the microphone's menu (To sort, Notes, Recordings).
void Function(VoiceTab tab)? voiceOpenList;

/// What a state is called in the list.
String voiceStateWords(VoiceCommand c) => switch (c.state) {
  'recorded' => 'Recorded',
  'held' => 'Held: not sent yet',
  'ready_to_pay' => 'Ready to pay',
  'answered' => 'Answered',
  'unsorted' => 'Waiting for you',
  'waiting' => 'Waiting for your tap',
  'nothing' => 'Kept, nothing to do',
  'note' => 'Kept as a note',
  'undone' => 'Undone',
  'sent' => 'Sent',
  'dont_send' => 'Not sent',
  'on_phone' => 'Waiting to send',
  'needs_photo' => 'Waiting for the photo',
  _ => 'Being read',
};

class VoiceListPage extends StatefulWidget {
  const VoiceListPage({super.key, required this.queue, this.tab = VoiceTab.toSort, this.onOpenPath, this.now = DateTime.now, this.limit = 100});
  final VoiceQueue queue;
  final VoiceTab tab;
  final DateTime Function() now;

  /// How many are asked at a time; a full page ends in Show older (A8).
  final int limit;

  /// Opens a path in the app (a payment to pay).
  final void Function(String path)? onOpenPath;

  @override
  State<VoiceListPage> createState() => _VoiceListPageState();
}

class _VoiceListPageState extends State<VoiceListPage> {
  late VoiceTab _tab = widget.tab;
  List<VoiceCommand>? _list;
  String? _error;
  bool _busy = false;
  final _search = TextEditingController();
  Timer? _typing;

  /// The newest ask: an answer to an older one is dropped.
  int _ask = 0;

  /// The last page was full: there may be older ones (A8).
  bool _more = false;

  /// How many the server was still reading when last looked: fewer now,
  /// and the list is read again, so a row never stays "Being read" (VF6).
  late int _reading = widget.queue.readingCount;
  bool _older = false;

  @override
  void initState() {
    super.initState();
    widget.queue.addListener(_queueChanged);
    unawaited(_load());
  }

  @override
  void dispose() {
    widget.queue.removeListener(_queueChanged);
    _typing?.cancel();
    _search.dispose();
    super.dispose();
  }

  void _queueChanged() {
    if (!mounted) return;
    final reading = widget.queue.readingCount;
    final read = reading < _reading;
    _reading = reading;
    // All sent: Waiting to send is gone, and Everything shows them.
    if (_tab == VoiceTab.phone && widget.queue.waitingCount == 0) return _pick(VoiceTab.all);
    // One the server was reading has been read: what it came to shows.
    if (read && _tab != VoiceTab.phone) unawaited(_load());
    setState(() {});
  }

  void _pick(VoiceTab t) {
    setState(() => (_tab = t, _list = null, _more = false, _error = null));
    unawaited(_load());
  }

  /// Reads the tab; [older] adds the page before the last row (A8).
  Future<void> _load({bool older = false}) async {
    final ask = ++_ask;
    if (_tab == VoiceTab.phone) return;
    final last = older ? _list?.lastOrNull?.j['said_at'] as String? : null;
    if (older && last == null) return;
    if (older) setState(() => _older = true);
    try {
      final q = _search.text.trim();
      final res = await widget.queue.auth.transport.send(
        'GET',
        voiceApi,
        query: {
          if (_tab == VoiceTab.toSort) 'tab': 'to_sort',
          if (_tab == VoiceTab.notes) 'tab': 'notes',
          if (_tab == VoiceTab.notes && q.isNotEmpty) 'q': q,
          'limit': '${widget.limit}',
          'before': ?last,
        },
      );
      if (!mounted || ask != _ask || res is! Map) return;
      widget.queue.toSort = (res['to_sort'] as num?)?.toInt() ?? widget.queue.toSort;
      final got = [for (final c in (res['commands'] as List? ?? const [])) VoiceCommand((c as Map).cast<String, dynamic>())];
      setState(() {
        _list = older ? [...?_list, ...got.where((c) => !(_list ?? const []).any((x) => x.id == c.id))] : got;
        _more = got.length >= widget.limit;
        _error = null;
      });
    } on Object catch (e) {
      if (mounted && ask == _ask) setState(() => _error = errorWords(e));
    } finally {
      if (mounted && older) setState(() => _older = false);
    }
  }

  /// Try sending now (drawing 7): what is on the phone sent at once.
  Future<void> _sendNow() async {
    final before = widget.queue.waitingCount;
    await widget.queue.send();
    if (!mounted) return;
    final left = widget.queue.waitingCount;
    showTkToast(
      context,
      // Not an error: they are safe here and go by themselves.
      left == 0 ? 'All sent' : (left < before ? '${before - left} sent, $left still waiting' : 'Not sent yet: they wait on this phone and go by themselves'),
    );
  }

  /// Said by the person themselves: their name is not repeated on it.
  bool _mine(VoiceCommand c) {
    final me = widget.queue.auth.me?.user?.id;
    return me != null && (c.j['by'] as Map?)?['id'] == me;
  }

  /// One row of the list, as drawn (premium): what it became, the words
  /// heard on one line, the time at its end.
  /// The voice notes waiting on this phone, each with its own time.
  Future<void> _waitingSheet(List<VoiceCommand> phone, DateTime now) => showTkSheet<void>(
    context,
    (sheet) => TkAppLook(
      child: TkSheet(
        title: phone.length == 1 ? '1 voice note to send' : '${phone.length} voice notes to send',
        crumb: 'Safe on this phone, recorded at the time you said them',
        fit: true,
        body: ListView(
          shrinkWrap: true,
          padding: const EdgeInsets.fromLTRB(16, 0, 16, 24),
          children: [for (final c in phone) _row(c, now)],
        ),
      ),
    ),
  );

  Widget _row(VoiceCommand c, DateTime now, {int times = 1, bool clockOnly = false}) =>
      voiceRow(c, now, onTap: c.onPhone ? (c.j['refused'] == true ? () => _letGo(c) : null) : () => _open(c), times: times, mine: _mine(c), clockOnly: clockOnly);

  /// Everything and Notes (premium): what waits for a tap first, then
  /// each day, the same words said again on one row ("Said 4 times").
  List<Widget> _byDay(List<VoiceCommand> rows, DateTime now) {
    final tap = [for (final c in rows) if (c.toSort) c];
    final kept = <VoiceCommand>[];
    final times = <String, int>{};
    String same(VoiceCommand c) => '${c.state}|${c.words.trim().toLowerCase()}';
    for (final c in rows) {
      if (c.toSort) continue;
      if (c.words.trim().isEmpty) {
        kept.add(c);
        continue;
      }
      final k = same(c);
      if (times.containsKey(k)) {
        times[k] = times[k]! + 1;
      } else {
        times[k] = 1;
        kept.add(c);
      }
    }
    final days = <String, List<VoiceCommand>>{};
    for (final c in kept) {
      days.putIfAbsent(dayLabel(c.saidAt, now), () => []).add(c);
    }
    return [
      if (tap.isNotEmpty)
        TkSection(title: 'Needs your tap', count: tap.length, inset: 56, children: [for (final c in tap) _row(c, now)]),
      for (final e in days.entries)
        TkSection(
          title: e.key,
          inset: 56,
          children: [for (final c in e.value) _row(c, now, times: c.words.trim().isEmpty ? 1 : times[same(c)]!, clockOnly: true)],
        ),
    ];
  }

  /// One Taskiem refused for good (VF3): it stays on the phone, with why,
  /// until the person lets it go.
  Future<void> _letGo(VoiceCommand c) async {
    final yes = await askSure(
      context,
      title: 'Let this voice note go?',
      body: 'Taskiem did not take it: ${c.reason}. It is deleted from this phone. Say it again, or fill it in by hand.',
      ok: 'Let it go',
      danger: true,
    );
    if (yes && mounted) widget.queue.letGo(c.id);
  }

  Future<void> _open(VoiceCommand c) async {
    await tkPush<void>(context, VoiceCommandPage(auth: widget.queue.auth, command: c, onOpenPath: widget.onOpenPath, now: widget.now));
    if (mounted) await _load();
  }

  /// A tap on a question's answer, or Send, Don't send, Just keep it,
  /// from the list itself.
  Future<void> _tap(VoiceCommand c, String what, [Map<String, dynamic>? body]) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final res = await widget.queue.auth.transport.send('POST', '$voiceApi/${c.id}/$what', body: body ?? const {});
      if (!mounted) return;
      if (res is Map) {
        final now = VoiceCommand(res.cast<String, dynamic>());
        showTkToast(context, now.line.isNotEmpty ? now.line : voiceStateWords(now));
        // Continue in chat (VC0): the Taskiem chat opens.
        if (now.continued == 'web') widget.onOpenPath?.call(voiceTaskiemChatPath);
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
    if (mounted) await _load();
  }

  /// Pay: its sheet (§38), then the list as it is now.
  Future<void> _pay(VoiceCommand c) async {
    await openVoicePay(context, widget.queue.auth, c, onOpenPath: widget.onOpenPath);
    if (mounted) await _load();
  }

  /// One question in the Questions tab (drawing 3): its sentence, what
  /// was said and when, and its likely answers as taps.
  Widget _question(VoiceCommand c, DateTime now) {
    final madeId = c.j['made_id'] as String?;
    final answers = <(String, VoidCallback)>[
      if (c.canSort) ...[
        if (c.answerable)
          for (final ch in c.choices) (ch.label, () => unawaited(_tap(c, 'answer', {'value': ch.value}))),
        if (c.state == 'held') (c.heldWords.$1, () => unawaited(_tap(c, 'send'))),
        if (c.state == 'held') (c.heldWords.$2, () => unawaited(_tap(c, 'dont-send'))),
        if (c.state == 'ready_to_pay' && madeId != null) (voicePayWords(c), () => unawaited(_pay(c))),
        if (c.answerable) ('Just keep it', () => unawaited(_tap(c, 'keep'))),
      ],
    ];
    final asked = c.question.isNotEmpty ? c.question : (c.reason.isNotEmpty ? c.reason : voiceStateWords(c));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkListRow(
          title: asked,
          titleLines: 4,
          sub: [if (!_mine(c) && c.byName.isNotEmpty) c.byName, if (c.words.isNotEmpty) '“${c.words}”'].join(' · '),
          subFade: true,
          icon: voiceIcon(c),
          chevron: false,
          trailing: TkRowEnd(voiceWhen(c.saidAt, now)),
          onTap: () => _open(c),
        ),
        if (answers.isNotEmpty)
          Padding(
            padding: const EdgeInsets.fromLTRB(56, 0, 16, 12),
            child: TkAnswers(label: 'Answers to: $asked', enabled: !_busy, answers: answers),
          ),
      ],
    );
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
      final failed = [
        for (final x in results)
          if (x is Map && x['sent'] != true) x['error'] as String? ?? 'Not sent',
      ];
      showTkToast(context, failed.isEmpty ? (sent == 1 ? '1 message sent' : '$sent messages sent') : '$sent sent · ${failed.length} not: ${failed.first}', error: failed.isNotEmpty);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) await _load();
  }

  @override
  Widget build(BuildContext context) {
    final now = widget.now();
    final q = widget.queue;
    final phone = [
      for (final v in q.waiting.reversed)
        VoiceCommand({'id': v.id, 'said_at': v.at.toUtc().toIso8601String(), 'state': 'on_phone', 'seconds': v.json['seconds'], 'reason': ?q.whyNotSent(v.id), 'refused': v.json['refused'] != null}),
    ];
    // The server answered and did not take them: its words, not the network.
    final refused = phone.any((c) => c.reason.isNotEmpty);
    final rows = _tab == VoiceTab.phone ? phone : (_list ?? const <VoiceCommand>[]);
    final held = [
      for (final c in rows)
        // Messages only: a held run waits for its own Run (VC5).
        if (c.state == 'held' && c.canSort && c.action != 'auto.run') c,
    ];
    final sendOrPay = rows.any((c) => const {'held', 'ready_to_pay'}.contains(c.state));
    return TkPageScreen(
      title: 'Voice',
      backLabel: 'Back',
      description: 'Everything you said to Taskiem: what I recorded, the notes I kept for you, and what I am waiting on you for. Recordings are kept for the business\'s keeping time.',
      onRefresh: _load,
      children: [
        TkChips<VoiceTab>(
          chips: [
            (VoiceTab.toSort, q.toSort > 0 ? 'Questions (${q.toSort})' : 'Questions'),
            (VoiceTab.notes, 'Notes'),
            (VoiceTab.all, 'Everything'),
            if (phone.isNotEmpty) (VoiceTab.phone, 'Waiting to send (${phone.length})'),
          ],
          on: _tab,
          onPick: _pick,
        ),
        if (_tab == VoiceTab.notes)
          TkSearchBox(
            controller: _search,
            hint: 'Search your notes',
            margin: const EdgeInsets.fromLTRB(16, 12, 16, 0),
            onChanged: (_) {
              _typing?.cancel();
              _typing = Timer(const Duration(milliseconds: 350), () => unawaited(_load()));
            },
          ),
        if (_error != null) TkErrorBox(_error!),
        // Waiting to send (drawing 7): safe on the phone, sent by
        // themselves, and Try sending now.
        // Not taken by Taskiem: each says why, as before. Waiting on the
        // network: one row for them all (the review, 22 December 2026).
        if (_tab == VoiceTab.phone && phone.isNotEmpty && refused) ...[
          TkCallout(
            leading: TkIcon('b-cloud-off', size: 20, color: TkLook.of(context).orangeInk),
            title: q.auth.transport.offline.value ? 'No network' : (refused ? 'Taskiem did not take them yet' : 'Not sent yet'),
            sub: refused
                ? '${phone.length == 1 ? '1 voice note is' : '${phone.length} voice notes are'} safe on this phone. Each says why below; they are tried again by themselves, and recorded at the time you said them.'
                : '${phone.length == 1 ? '1 voice note is' : '${phone.length} voice notes are'} safe on this phone. They are sent by themselves when the network is back, and recorded at the time you said them.',
            subLines: 4,
            color: TkLook.of(context).soft,
          ),
        ],
        if ((_tab == VoiceTab.all || _tab == VoiceTab.notes) && rows.isNotEmpty) ..._byDay(rows, now),
        if (_tab == VoiceTab.phone && phone.isNotEmpty && !refused)
          TkSection(
            title: 'On this phone',
            inset: 56,
            children: [
              TkListRow(
                title: phone.length == 1 ? '1 voice note to send' : '${phone.length} voice notes to send',
                sub: voiceWaitingLine([for (final c in phone) c.saidAt], offline: q.auth.transport.offline.value),
                subLines: 3,
                icon: 'b-cloud-off',
                merge: false,
                semanticsLabel: '${phone.length == 1 ? '1 voice note' : '${phone.length} voice notes'} to send, safe on this phone. Open them',
                onTap: () => unawaited(_waitingSheet(phone, now)),
                trailing: TkTextButton(label: 'Try now', semantics: 'Try sending now', onTap: () => unawaited(_sendNow())),
              ),
            ],
          ),
        if ((_tab == VoiceTab.phone && (phone.isEmpty || refused)) || (_tab != VoiceTab.phone && rows.isEmpty) || _tab == VoiceTab.toSort && sendOrPay)
          TkSection(
            title: _tab == VoiceTab.phone && phone.isNotEmpty ? 'On this phone' : (_tab == VoiceTab.toSort && sendOrPay ? 'Send or pay' : null),
            inset: 56,
            empty: _list == null && _tab != VoiceTab.phone
                ? 'Loading…'
                : switch (_tab) {
                    VoiceTab.toSort => 'Nothing waiting for you.',
                    VoiceTab.notes => _search.text.trim().isNotEmpty ? 'No note has that.' : 'No notes yet. Say “note…”, or anything you want me to remember.',
                    VoiceTab.all => 'Nothing said yet. Tap the microphone and say a sale.',
                    VoiceTab.phone => 'Nothing waiting to send.',
                  },
            children: [
              if (_tab == VoiceTab.phone)
                for (final c in rows) _row(c, now),
              if (_tab == VoiceTab.toSort)
                for (final c in rows)
                  if (const {'held', 'ready_to_pay'}.contains(c.state)) _question(c, now),
            ],
          ),
        if (_tab == VoiceTab.toSort && rows.any((c) => !const {'held', 'ready_to_pay'}.contains(c.state)))
          TkSection(
            title: sendOrPay ? 'Questions' : 'Needs your tap',
            inset: 56,
            children: [
              for (final c in rows)
                if (!const {'held', 'ready_to_pay'}.contains(c.state)) c.answerable ? _question(c, now) : _row(c, now),
            ],
          ),
        if (_tab == VoiceTab.toSort && held.length > 1) ...[const SizedBox(height: 20), TkCta(label: 'Send the messages (${held.length})', onTap: () => unawaited(_sendAll(held)))],
        if (_tab == VoiceTab.phone && phone.isNotEmpty) ...[
          Padding(
            padding: const EdgeInsets.fromLTRB(0, 14, 0, 0),
            child: Text(
              'Today’s figures show +${phone.length} waiting until they are read.',
              style: tkText(size: 13.5, lineHeight: 1.4, color: TkTheme.tokens(context).muted),
            ),
          ),
          if (refused)
            Padding(
              padding: const EdgeInsets.only(top: 6),
              child: Align(alignment: Alignment.centerLeft, child: TkTextButton(label: 'Try sending now', onTap: () => unawaited(_sendNow()))),
            ),
        ],
        if (_tab != VoiceTab.phone && _more) ...[
          const SizedBox(height: 12),
          Center(child: TkSmallButton(label: _older ? 'Loading…' : 'Show older', onPressed: _older ? null : () => unawaited(_load(older: true)))),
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
    onAction: _on.isEmpty
        ? null
        : () => Navigator.of(context).pop([
            for (final c in widget.held)
              if (_on.contains(c.id)) c.id,
          ]),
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

/// What became of a voice note, said first on its row (premium, as
/// drawn): the sale, the note, the answer; the words heard go under it.
String voiceTitle(VoiceCommand c) {
  final line = c.line;
  String or(String start, String plain) => line.isNotEmpty ? '$start: $line' : plain;
  return switch (c.state) {
    'note' => voiceAboutWords(c).isNotEmpty ? 'Note: ${voiceAboutWords(c)}' : 'Kept as a note',
    'recorded' => line.isNotEmpty ? line : 'Recorded',
    'answered' => or('Answered', 'Answered'),
    'sent' => or('Sent', 'Sent'),
    'held' => or('Held', 'Held: not sent yet'),
    'ready_to_pay' when voicePayRanOut(c) => 'This payment ran out',
    'ready_to_pay' => or('Ready to pay', 'Ready to pay'),
    'undone' => or('Undone', 'Undone'),
    'dont_send' => or('Not sent', 'Not sent'),
    'waiting' => line.isNotEmpty ? line : (c.question.isNotEmpty ? c.question : voiceStateWords(c)),
    'unsorted' => c.question.isNotEmpty ? c.question : (c.reason.isNotEmpty ? c.reason : voiceStateWords(c)),
    _ => voiceStateWords(c),
  };
}

/// Each kind of voice note its own icon: a sale a cart, a note a page,
/// an answer a bubble, a message a paper plane.
String voiceIcon(VoiceCommand c) {
  final did = switch ((c.j['action'] as String? ?? '').split('.').first) {
    'sales' => 'b-cart',
    'money' => (c.j['action'] == 'money.invoice' ? 'b-receipt' : 'b-cash'),
    'stock' => 'b-box',
    'owe' => 'b-money-in',
    'school' => 'b-school',
    'pay' || 'buying' => 'b-money-out',
    _ => switch (c.j['made_kind']) {
      'sale' => 'b-cart',
      'invoice' => 'b-receipt',
      'payment' || 'school_payment' => 'b-money-in',
      'money' => 'b-cash',
      _ => null,
    },
  };
  return switch (c.state) {
    'on_phone' => 'b-cloud-off',
    'note' || 'nothing' => 'b-note',
    'sent' || 'held' || 'dont_send' => 'b-send',
    'ready_to_pay' => 'b-money-out',
    'answered' => 'b-chat',
    'waiting' => did ?? 'b-query',
    'unsorted' || 'needs_photo' => 'b-query',
    'recorded' || 'undone' => did ?? 'b-check',
    _ => 'b-mic',
  };
}

/// The time at a row's end: today's clock, else the day and the clock.
String voiceWhen(DateTime d, DateTime now) => dayLabel(d, now) == 'Today' ? clock(d) : whenWords(d, now);

/// One voice note as a row (premium, as drawn): what it became, the words
/// heard on one line that fades (whole on its own page), the time at its
/// end; under the time who said it when not the person themselves
/// ([mine]), how many times the same was said ([times]), or what the
/// row's tap does (Confirm, Send, Pay) in the accent. [clockOnly] under a
/// day's heading.
Widget voiceRow(VoiceCommand c, DateTime now, {VoidCallback? onTap, int times = 1, bool mine = false, bool clockOnly = false}) {
  final who = !mine && c.byName.isNotEmpty ? c.byName : '';
  final act = c.canSort
      ? switch (c.state) {
          'waiting' => 'Confirm',
          'unsorted' => 'Answer',
          'held' => c.heldWords.$1,
          'ready_to_pay' => voicePayWords(c),
          _ => null,
        }
      : null;
  final under = [
    if (times > 1) 'Said $times times',
    // One of several things said in one voice note (§27).
    if (c.parts > 1) '${c.part} of ${c.parts}',
    if (act == null && times == 1 && c.parts == 1) who,
  ].where((x) => x.isNotEmpty).join(' · ');
  final heard = c.words.isNotEmpty ? '“${c.words}”' : (c.onPhone ? 'Recorded on this phone' : '');
  return TkListRow(
    title: c.onPhone && c.reason.isNotEmpty ? c.reason : voiceTitle(c),
    titleLines: 4,
    sub: [if (who.isNotEmpty && (act != null || times > 1 || c.parts > 1)) who, heard].where((x) => x.isNotEmpty).join(' · '),
    subFade: c.words.isNotEmpty,
    icon: voiceIcon(c),
    chevron: false,
    trailing: TkRowEnd(clockOnly ? clock(c.saidAt) : voiceWhen(c.saidAt, now), under: act ?? under, action: act != null),
    onTap: onTap,
  );
}

/// What a note is about, in words: "Ada Obi · Friday 13 March".
String voiceAboutWords(VoiceCommand c) => [for (final l in c.links) l.name, if (c.aboutOn != null) voiceDayWords(c.aboutOn!)].join(' · ');

/// A day as notes say it: "Friday 13 March".
String voiceDayWords(DateTime d) {
  const days = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
  const months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
  return '${days[d.weekday - 1]} ${d.day} ${months[d.month - 1]}';
}

/// When a note was said, as Today brings it back: "Your note on Tuesday ·
/// Ada Obi" (this week), "Your note on 3 March", "Your note yesterday".
String voiceNoteOnWords(VoiceCommand c, DateTime now) {
  const days = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
  const months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
  final d = c.saidAt;
  final ago = DateTime(now.year, now.month, now.day).difference(DateTime(d.year, d.month, d.day)).inDays;
  final when = switch (ago) {
    <= 0 => 'Your note today',
    1 => 'Your note yesterday',
    < 7 => 'Your note on ${days[d.weekday - 1]}',
    _ => 'Your note on ${d.day} ${months[d.month - 1]}',
  };
  return [when, for (final l in c.links) l.name].join(' · ');
}

/// What last week's notes were about, for Monday's line on Today: "3 about
/// customers · 2 about products".
String voiceWeekWords(Object? about) {
  if (about is! Map) return 'Your notes, kept';
  const kinds = {'customer': 'customers', 'product': 'products', 'supplier': 'suppliers', 'staff': 'staff'};
  final parts = [
    for (final k in kinds.keys)
      if (((about[k] as num?) ?? 0) > 0) '${(about[k] as num).toInt()} about ${kinds[k]}',
  ];
  return parts.isEmpty ? 'Your notes, kept' : parts.join(' · ');
}


/// The line under the voice notes waiting on the phone: when they were
/// recorded ("Recorded 13:04", "Recorded 13:04 to 13:20"), and that they
/// go by themselves.
String voiceWaitingLine(List<DateTime> at, {bool offline = false}) {
  final sorted = [...at]..sort();
  final from = clock(sorted.first);
  final to = clock(sorted.last);
  return [
    from == to ? 'Recorded $from' : 'Recorded $from to $to',
    offline ? 'no network: sent once it is back' : 'sent once online',
  ].join(' · ');
}
