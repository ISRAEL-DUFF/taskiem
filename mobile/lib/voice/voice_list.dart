// The voice page (docs/spec/voice.md §7, §25; the buddy's drawings 3, 5
// and 9): everything said to Taskiem, newest first, with what became of
// it. Questions is what waits for the person: messages to send, payments,
// what Taskiem could not finish. Notes is what was said to be kept, with
// a search. Everything is all of it. Each row opens its own page
// (voice_command.dart). Waiting to send is what is still on this phone,
// with Try sending now (drawing 7). A full page ends in Show older. An
// answer that comes after a newer ask (another tab, another search) is
// not shown. In the open look (docs/spec/mobile-app-look.md, "Settings and
// voice").

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../chat/groups.dart' show askSure;
import '../chat/words.dart' show clock, dayLabel, whenWords;
import '../kit/filters.dart' show TkAnswers, TkChoiceChips;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading, TkSearchBox;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkQuiet, showTkOpenSheet, tkOnLine;
import '../kit/open_pay.dart' show TkTaskRing;
import '../kit/open_settings.dart' show TkMiddleWords;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta;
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

  /// One row of the list, as drawn: what it became, the words heard, the
  /// time at its end. One still on this phone says so; one Taskiem refused
  /// may be let go of.
  Widget _row(VoiceCommand c, DateTime now, {int times = 1, bool clockOnly = false}) {
    final refused = c.j['refused'] == true;
    if (!c.onPhone) return voiceRow(c, now, onTap: () => _open(c), times: times, mine: _mine(c), clockOnly: clockOnly);
    final red = TkTheme.tokens(context).danger;
    return TkListRow(
      title: refused ? 'Taskiem did not take it' : 'Voice note${c.seconds > 0 ? ' · ${voiceClock(c.seconds)}' : ''}',
      titleLines: 2,
      sub: c.reason.isNotEmpty ? c.reason : 'Recorded on this phone',
      subLines: 4,
      icon: refused ? 'b-alert' : 'b-mic',
      iconColor: refused ? red : null,
      trailing: TkRowEnd(voiceWhen(c.saidAt, now), under: refused ? null : 'Waiting'),
      onTap: refused ? () => _letGo(c) : null,
      underGap: refused ? 7 : 0,
      under: refused ? Text('Let it go', style: tkText(size: 15.5, weight: 600, color: red)) : const SizedBox.shrink(),
    );
  }

  /// Everything and Notes: what waits for a tap first, then
  /// each day, the same words said again on one row ("Said 4 times").
  List<Widget> _byDay(List<VoiceCommand> rows, DateTime now) {
    final tap = [for (final c in rows) if (c.toSort) c];
    final kept = <VoiceCommand>[];
    final times = <String, int>{};
    // Of one day: what was said again on another has its own row there, to
    // open, play and undo.
    String same(VoiceCommand c) => '${voiceDay(c.saidAt, now)}|${c.state}|${c.words.trim().toLowerCase()}';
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
      days.putIfAbsent(voiceDay(c.saidAt, now), () => []).add(c);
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
      icon: 'b-mic',
      cancel: 'Keep it',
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
    final asked = c.question.isNotEmpty ? c.question : (c.reason.isNotEmpty ? c.reason : voiceTitle(c));
    final taps = c.canSort && c.answerable ? c.choices : const <({String label, String value})>[];
    Widget act(String words, VoidCallback onTap, {bool danger = false}) => TkInWords(
      label: words,
      semantics: '$words: $asked',
      size: 15.5,
      flush: true,
      danger: danger,
      room: const EdgeInsets.fromLTRB(0, 8, 14, 12),
      onTap: _busy ? null : onTap,
    );
    final acts = [
      if (c.canSort) ...[
        if (c.state == 'held') act(c.heldWords.$1, () => unawaited(_tap(c, 'send'))),
        if (c.state == 'held') act(c.heldWords.$2, () => unawaited(_tap(c, 'dont-send')), danger: true),
        if (c.state == 'ready_to_pay' && madeId != null) act(voicePayWords(c), () => unawaited(_pay(c))),
        if (c.answerable && taps.isEmpty) act('Answer', () => unawaited(_open(c))),
        if (c.answerable) act('Just keep it', () => unawaited(_tap(c, 'keep'))),
      ],
    ];
    return voiceRow(
      c,
      now,
      onTap: () => _open(c),
      mine: _mine(c),
      asked: asked,
      foot: acts.isEmpty
          ? null
          : Padding(
              padding: const EdgeInsets.only(left: 6),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  if (taps.isNotEmpty)
                    Padding(
                      padding: const EdgeInsets.fromLTRB(0, 14, 0, 6),
                      child: TkAnswers(
                        label: 'Answers to: $asked',
                        enabled: !_busy,
                        strong: true,
                        answers: [for (final ch in taps) (ch.label, () => unawaited(_tap(c, 'answer', {'value': ch.value})))],
                      ),
                    ),
                  Wrap(spacing: 14, children: acts),
                ],
              ),
            ),
    );
  }

  /// Send all checked (§7): the held messages, each checked, sent at once.
  Future<void> _sendAll(List<VoiceCommand> held) async {
    final ids = await showTkOpenSheet<List<String>>(context, (_) => VoiceSendAllSheet(held: held));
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

  /// What a tab with nothing in it says, in the middle of the page.
  Widget _none() {
    final (mark, title, line) = switch (_tab) {
      VoiceTab.toSort => ('b-check-ring', 'Nothing waiting for you', 'When I’m not sure of something you said, I ask you here.'),
      VoiceTab.notes when _search.text.trim().isNotEmpty => ('b-search', 'No note has that', null),
      VoiceTab.notes => ('b-note', 'No notes yet', 'Say “note…”, or anything you want me to remember.'),
      VoiceTab.all => ('b-mic', 'Nothing said yet', 'Tap the microphone and say a sale.'),
      VoiceTab.phone => ('b-check-ring', 'Nothing waiting to send', null),
    };
    return TkEmpty(mark: mark, title: title, line: line);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final now = widget.now();
    final q = widget.queue;
    final phone = [
      for (final v in q.waiting.reversed)
        VoiceCommand({'id': v.id, 'said_at': v.at.toUtc().toIso8601String(), 'state': 'on_phone', 'seconds': v.json['seconds'], 'reason': ?q.whyNotSent(v.id), 'refused': v.json['refused'] != null}),
    ];
    // Those Taskiem refused for good never go: only the person lets go of
    // them, so nothing here says they will.
    final going = q.waiting.where((v) => !q.refusedForGood(v.id)).length;
    final onPhone = _tab == VoiceTab.phone;
    final rows = onPhone ? phone : (_list ?? const <VoiceCommand>[]);
    final held = [
      for (final c in rows)
        // Messages only: a held run waits for its own Run (VC5).
        if (c.state == 'held' && c.canSort && c.action != 'auto.run') c,
    ];
    final sendOrPay = [for (final c in rows) if (const {'held', 'ready_to_pay'}.contains(c.state)) c];
    final asks = [for (final c in rows) if (!const {'held', 'ready_to_pay'}.contains(c.state)) c];
    final offline = q.auth.transport.offline.value;
    return TkPageScreen(
      title: 'Voice',
      backLabel: 'Back',
      description: 'Everything you said to Taskiem: what I recorded, the notes I kept for you, and what I am waiting on you for. Recordings are kept for the business\'s keeping time.',
      onRefresh: _load,
      children: [
        tkOnLine(
          TkChoiceChips<VoiceTab>(
            label: 'Show',
            chips: [
              (VoiceTab.toSort, q.toSort > 0 ? 'Questions (${q.toSort})' : 'Questions'),
              (VoiceTab.notes, 'Notes'),
              (VoiceTab.all, 'Everything'),
              if (phone.isNotEmpty) (VoiceTab.phone, 'Waiting to send (${phone.length})'),
            ],
            on: _tab,
            onPick: _pick,
          ),
        ),
        if (_tab == VoiceTab.notes)
          TkSearchBox(
            controller: _search,
            hint: 'Search your notes',
            margin: const EdgeInsets.symmetric(horizontal: 4),
            onChanged: (_) {
              _typing?.cancel();
              _typing = Timer(const Duration(milliseconds: 350), () => unawaited(_load()));
            },
          ),
        if (_error != null) TkErrorBox(_error!),
        if (!onPhone && _list == null && _error == null) const TkLoading(label: 'Loading…'),
        if (rows.isEmpty && (onPhone || _list != null)) _none(),
        if ((_tab == VoiceTab.all || _tab == VoiceTab.notes) && rows.isNotEmpty) ..._byDay(rows, now),
        if (_tab == VoiceTab.toSort) ...[
          // Each kind apart: what one tap sends or pays, then what I ask.
          if (sendOrPay.isNotEmpty) TkSection(title: 'Send or pay', count: sendOrPay.length, inset: 56, children: [for (final c in sendOrPay) _question(c, now)]),
          if (held.length > 1) tkOnLine(TkCta(label: 'Send the messages (${held.length})', onTap: () => unawaited(_sendAll(held)))),
          if (asks.isNotEmpty)
            TkSection(
              title: sendOrPay.isNotEmpty ? 'Questions' : 'Needs your tap',
              count: asks.length,
              inset: 56,
              children: [for (final c in asks) c.answerable ? _question(c, now) : _row(c, now)],
            ),
        ],
        // Waiting to send (drawing 7): safe on the phone, sent by themselves,
        // each with why when Taskiem did not take it, and Try sending now.
        if (onPhone && phone.isNotEmpty) ...[
          if (going > 0) Semantics(
            liveRegion: true,
            child: TkListRow(
              title: offline ? 'No network' : (phone.any((c) => c.reason.isNotEmpty) ? 'Not all taken yet' : 'Not sent yet'),
              sub: going == 1 ? 'It is safe on this phone and goes by itself, recorded at the time you said it.' : 'They are safe on this phone and go by themselves, recorded at the time you said them.',
              subLines: 4,
              icon: 'b-cloud-off',
              iconColor: TkLook.of(context).orangeInk,
              under: const SizedBox.shrink(),
              underGap: 0,
            ),
          ),
          TkSection(title: 'On this phone', count: phone.length, inset: 56, children: [for (final c in phone) _row(c, now)]),
          if (going > 0) tkOnLine(TkCta(label: 'Try sending now', onTap: () => unawaited(_sendNow()))),
          if (going > 0) TkQuiet('Today’s figures show +${phone.length} waiting until they are read.'),
        ],
        if (!onPhone && _more) TkMiddleWords(_older ? 'Loading…' : 'Show older', onTap: _older ? null : () => unawaited(_load(older: true))),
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
    fit: true,
    action: _on.length == 1 ? 'Send 1' : 'Send ${_on.length}',
    onAction: _on.isEmpty
        ? null
        : () => Navigator.of(context).pop([
            for (final c in widget.held)
              if (_on.contains(c.id)) c.id,
          ]),
    second: 'Cancel',
    secondUnder: true,
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkPanel(
        inset: 12,
        children: [
          for (final c in widget.held)
            () {
              final made = voiceMade(c.line);
              return Semantics(
                checked: _on.contains(c.id),
                child: TkListRow(
                  title: c.line.isEmpty ? c.words : made.what,
                  titleLines: 2,
                  sub: [made.who, if (c.words.isNotEmpty && c.line.isNotEmpty) '“${c.words}”'].where((x) => x.isNotEmpty).join(' · '),
                  subLines: 3,
                  amount: made.amount.isEmpty ? null : made.amount,
                  semanticsLabel: c.line.isEmpty ? null : c.line,
                  leading: const SizedBox.shrink(),
                  trailing: TkTaskRing(done: _on.contains(c.id)),
                  onTap: () => setState(() => _on.contains(c.id) ? _on.remove(c.id) : _on.add(c.id)),
                ),
              );
            }(),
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
    'note' => voiceAboutWords(c).isNotEmpty ? voiceAboutWords(c) : 'Kept as a note',
    'recorded' => line.isNotEmpty ? line : 'Recorded',
    'answered' => or('Answered', 'Answered'),
    'sent' => or('Sent', 'Sent'),
    // Its Send or Pay below it says what waits; someone else's, with none,
    // says it here.
    'held' => c.canSort && line.isNotEmpty ? line : or('Held', 'Held: not sent yet'),
    'ready_to_pay' when voicePayRanOut(c) => 'This payment ran out',
    'ready_to_pay' => c.canSort && line.isNotEmpty ? line : or('Ready to pay', 'Ready to pay'),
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
    'ready_to_pay' => 'b-bank',
    'answered' => 'b-chat',
    'waiting' || 'unsorted' || 'needs_photo' => 'b-query',
    'undone' => 'b-x-ring',
    'recorded' => did ?? 'b-check-ring',
    _ => 'b-mic',
  };
}

/// The time at a row's end: today's clock, else the day and the clock.
String voiceWhen(DateTime d, DateTime now) => dayLabel(d, now) == 'Today' ? clock(d) : whenWords(d, now);

/// A day's heading: "Today", "Tuesday", "2 November", the year only when it
/// is not this one.
String voiceDay(DateTime d, DateTime now) => dayLabel(d, now).replaceFirst(RegExp(' ${now.toLocal().year}\$'), '');

/// One voice note as a row, as drawn: what it became, the words heard (whole
/// on its own page), the time at its end; under the time who said it when not
/// the person themselves ([mine]), or how many times the same was said
/// ([times]); under the words what the row's tap does (Answer, Send, Pay) in
/// the accent, or [foot], taps of its own. [clockOnly] under a day's heading;
/// [asked] in the title's place.
TkListRow voiceRow(VoiceCommand c, DateTime now, {VoidCallback? onTap, int times = 1, bool mine = false, bool clockOnly = false, String? asked, Widget? foot, String? title}) => TkListRow(
  title: title ?? asked ?? voiceTitle(c),
  titleLines: 4,
  sub: [if (_who(c, mine).isNotEmpty && (times > 1 || c.parts > 1)) _who(c, mine), if (c.words.isNotEmpty) '“${c.words}”'].join(' · '),
  subFade: true,
  subLines: 2,
  icon: voiceIcon(c),
  waits: c.canSort && c.answerable,
  chevron: false,
  trailing: TkRowEnd(
    clockOnly ? clock(c.saidAt) : voiceWhen(c.saidAt, now),
    under: [
      if (times > 1) 'Said $times times',
      // One of several things said in one voice note (§27).
      if (c.parts > 1) '${c.part} of ${c.parts}',
      if (times == 1 && c.parts == 1) _who(c, mine),
    ].where((x) => x.isNotEmpty).join(' · '),
  ),
  onTap: onTap,
  foot: foot,
  underGap: _act(c) == null || foot != null ? 0 : 7,
  under: _act(c) == null || foot != null ? const SizedBox.shrink() : _Act(_act(c)!),
);

String _who(VoiceCommand c, bool mine) => !mine && c.byName.isNotEmpty ? c.byName : '';

/// What a tap on it does, when it waits for one.
String? _act(VoiceCommand c) => c.canSort
    ? switch (c.state) {
        'waiting' => 'Confirm',
        'unsorted' => 'Answer',
        'held' => c.heldWords.$1,
        'ready_to_pay' => voicePayWords(c),
        _ => null,
      }
    : null;

class _Act extends StatelessWidget {
  const _Act(this.words);
  final String words;

  @override
  Widget build(BuildContext context) => Text(words, style: tkText(size: 15.5, weight: 600, lineHeight: 1.35, color: TkLook.of(context).accent));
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
/// Ada Obi" (this week), "Your note on 3 March", "Your note yesterday";
/// "Sam's note today" for one somebody else said ([me] is who reads it).
String voiceNoteOnWords(VoiceCommand c, DateTime now, {String? me}) {
  const days = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
  const months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
  final d = c.saidAt;
  final ago = DateTime(now.year, now.month, now.day).difference(DateTime(d.year, d.month, d.day)).inDays;
  final note = voiceNoteWhose(c, me);
  final when = switch (ago) {
    <= 0 => '$note today',
    1 => '$note yesterday',
    < 7 => '$note on ${days[d.weekday - 1]}',
    _ => '$note on ${d.day} ${months[d.month - 1]}',
  };
  return [when, for (final l in c.links) l.name].join(' · ');
}

/// Whose note it is: "Your note", or "Sam's note" when somebody else said it.
String voiceNoteWhose(VoiceCommand c, String? me) => me == null || c.byId.isEmpty || c.byId == me ? 'Your note' : '${c.byName.isEmpty ? 'Someone else' : c.byName}’s note';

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
