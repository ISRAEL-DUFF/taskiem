// One voice note (docs/spec/voice.md §7, §25; the buddy's drawings 4 and
// 6): when and who, its recording to play, what was heard, what Taskiem
// asks or did, and the one thing to do next: Change what I heard, Do it,
// Send, Pay, or It was said twice: fine; Do it myself, Just keep it and
// Don't send in words. A note says what it is about (each opens the notes
// about it; joined to a customer or product by hand, or let go of) and can
// be changed or deleted. The recording can be deleted here; its words stay.
// The page reads the command again as it opens and after each action, so
// what someone else did meanwhile shows and stale buttons go.

import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/attachments.dart' show handOffFile;
import '../chat/groups.dart' show askSure, pickAction;
import '../chat/sell_sheet.dart' show showHandoverSheet;
import '../chat/taskiem.dart' show appPageOf, openAppPage;
import '../chat/words.dart' show whenWords;
import '../school/school_words.dart' show lagosClock;
import '../kit/filters.dart' show TkAnswers;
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
import 'voice_list.dart' show voiceDayWords, voiceNoteOnWords, voiceStateWords;
import 'voice_mic.dart';
import 'voice_notes.dart';
import 'voice_pay.dart';
import 'voice_player.dart';
import 'voice_queue.dart';
import 'voice_riders.dart';
import 'voice_school.dart';
import '../chat/deliveries_tab.dart' show DeliveryPage;

/// The page's title: what the command waits for, or what became of it.
String voiceTitle(VoiceCommand c) {
  if (c.j['twice'] == true && c.j['twice_seen'] != true && !c.toSortState) return 'Said twice?';
  return switch (c.state) {
    'unsorted' => c.reason == 'Nothing was heard' ? 'I didn’t catch that one' : 'I have a question',
    'note' => 'Note',
    'held' when c.action == 'auto.run' => 'Run to check',
    'held' => 'Message to check',
    'ready_to_pay' => voicePayRanOut(c) ? 'This payment ran out' : 'Ready to pay',
    'waiting' => 'Waiting for your tap',
    'needs_photo' => 'Delivered needs a photo',
    'answered' when c.answer != null => 'You asked',
    _ => voiceStateWords(c),
  };
}

/// Undo's words for what a command made.
String voiceUndoWords(String? kind) => switch (kind) {
  'sale' => 'Undo this sale',
  'money' => 'Undo this money',
  'debt' => 'Undo this debt',
  'debt_payment' => 'Undo this payment',
  'stock' => 'Undo this stock change',
  'invoice' => 'Undo this invoice',
  _ => 'Undo',
};

/// What Undo does, asked before it is done.
String voiceUndoBody(String? kind) => switch (kind) {
  'sale' => 'The sale is marked undone: its stock goes back and its money comes out of the day\'s figures.',
  'money' => 'The money comes out of your figures. Its record stays, marked undone.',
  'debt' || 'invoice' => 'It is made void: nothing is owed on it and nothing is sent.',
  'debt_payment' => 'The payment is taken off the debts it paid, and comes out of your figures.',
  'stock' => 'The stock is put back as it was, with a change of its own.',
  _ => 'What it recorded is put back.',
};

/// Where a command not understood is filled in by hand, by what it was
/// about (as the web's voiceFillPath, in the phone's own places).
String voiceFillPath(String? action) {
  final a = action ?? '';
  if (a == 'money.invoice' || a.startsWith('owe.')) return '/invoices';
  if (a.startsWith('pay.')) return '/payments';
  if (a.startsWith('money.')) return '/money';
  return '/home';
}

/// What Do it myself opens, in words.
String voiceFillWords(String? action) {
  final a = action ?? '';
  if (a.startsWith('sales.')) return 'The sale, with what I read';
  if (a.startsWith('stock.')) return 'The stock, with what I read';
  if (a == 'money.invoice') return 'The invoice, with what I read';
  if (a.startsWith('owe.')) return 'The debt, with what I read';
  if (a.startsWith('pay.')) return 'The payment, with what I read';
  if (a.startsWith('money.')) return 'The money, with what I read';
  return 'Where it is done by hand';
}

String voiceFillIcon(String? action) {
  final a = action ?? '';
  if (a.startsWith('sales.')) return 'b-cart';
  if (a.startsWith('stock.')) return 'b-box';
  if (a == 'money.invoice' || a.startsWith('owe.')) return 'b-receipt';
  if (a.startsWith('pay.') || a.startsWith('money.')) return 'b-money';
  return 'b-hand';
}

/// The page a made record opens on the phone, or null.
String? voiceMadePath(String? kind, String? id) => switch (kind) {
  _ when id == null => null,
  'invoice' || 'debt' => '/invoices/$id',
  'payment' => '/payments/$id',
  'money' || 'debt_payment' => '/money',
  _ => null,
};

extension on VoiceCommand {
  bool get toSortState => const {'held', 'ready_to_pay', 'unsorted', 'waiting'}.contains(state);
}

/// The Taskiem chat, where a command continued goes on (VC0).
const voiceTaskiemChatPath = '/chat?with=taskiem';

class VoiceCommandPage extends StatefulWidget {
  const VoiceCommandPage({super.key, required this.auth, required this.command, this.onOpenPath, this.now = DateTime.now, this.recorder});
  final Auth auth;
  final VoiceCommand command;

  /// Opens a path in the app (a payment to pay).
  final void Function(String path)? onOpenPath;
  final DateTime Function() now;

  /// The microphone for Answer by voice (a stand-in in tests).
  final VoiceRecorder Function()? recorder;

  @override
  State<VoiceCommandPage> createState() => _VoiceCommandPageState();
}

class _VoiceCommandPageState extends State<VoiceCommandPage> {
  late VoiceCommand _c = widget.command;
  bool _busy = false;
  bool _sharing = false;

  // The notes an answer came from, and what was made from a note
  // (docs/spec/voice.md §25.2).
  List<VoiceCommand> _fromNotes = const [];
  List<VoiceCommand> _made = const [];

  // The things said in the same voice note, this one among them (§27).
  List<VoiceCommand> _parts = const [];

  // An answer said by voice, kept until the server has it (§25.3), and
  // whether sending it failed (Try again).
  Uint8List? _spoken;
  bool _spokenFailed = false;

  @override
  void initState() {
    super.initState();
    unawaited(_reload());
  }

  /// The command read again (someone else may have sorted it), then what
  /// it uses and its other parts.
  Future<void> _reload() async {
    try {
      final fresh = (await _list({'ids': _c.id})).where((x) => x.id == _c.id).firstOrNull;
      if (fresh != null && mounted) setState(() => _c = fresh);
    } on Object {
      // As it was: the page is whole without it.
    }
    await _loadUsed();
  }

  Future<List<VoiceCommand>> _list(Map<String, String> q) async {
    final res = await widget.auth.transport.send('GET', voiceApi, query: q);
    final items = res is Map ? res['commands'] : null;
    return [
      for (final m in (items is List ? items : const []))
        if (m is Map) VoiceCommand(m.cast<String, dynamic>()),
    ];
  }

  Future<void> _loadUsed() async {
    final c = _c;
    try {
      final from = c.fromNotes.isEmpty ? const <VoiceCommand>[] : await _list({'ids': c.fromNotes.join(',')});
      final made = c.state == 'note' || c.state == 'nothing' ? await _list({'from_note': c.id}) : const <VoiceCommand>[];
      final parts = c.parts > 1 ? await _list({'parts_of': c.recordingId}) : const <VoiceCommand>[];
      if (!mounted) return;
      // Kept in the order the answer gave them.
      final order = {for (final (i, id) in c.fromNotes.indexed) id: i};
      setState(() {
        _fromNotes = [...from]..sort((a, b) => (order[a.id] ?? 0).compareTo(order[b.id] ?? 0));
        _made = made;
        _parts = [...parts]..sort((a, b) => a.part.compareTo(b.part));
      });
    } on Object {
      // Not shown: the page is whole without them.
    }
  }

  Future<void> _open(VoiceCommand c) async {
    await tkPush<void>(context, VoiceCommandPage(auth: widget.auth, command: c, onOpenPath: widget.onOpenPath, now: widget.now, recorder: widget.recorder));
    if (mounted) await _reload();
  }

  /// Make it into something (§25.2): a debt, a task or a reminder, from
  /// what was said. The words open to be put as they should be read; the
  /// note stays, joined to what it made.
  Future<void> _makeInto() async {
    final c = _c;
    final what = await pickAction(
      context,
      title: 'Make it into something',
      note: 'The note stays, joined to what it makes.',
      actions: const [('debt', 'A debt', 'b-money', false), ('task', 'A task', 'b-checkbox', false), ('reminder', 'A reminder', 'b-clock', false)],
    );
    if (what == null || !mounted) return;
    final words = await showTkSheet<String>(
      context,
      (_) => VoiceWordsSheet(
        words: voiceMakeStart(what, c),
        title: switch (what) {
          'debt' => 'Make it a debt',
          'task' => 'Make it a task',
          _ => 'Make it a reminder',
        },
        crumb: '“${c.words}”',
        action: 'Make it',
        label: 'Say it as I should read it',
      ),
    );
    if (words == null || !mounted || _busy) return;
    setState(() => _busy = true);
    try {
      final res = await widget.auth.transport.send('POST', '$voiceApi/${c.id}/make', body: {'words': words});
      if (!mounted) return;
      if (res is Map) {
        final made = VoiceCommand(res.cast<String, dynamic>());
        setState(() => _made = [made, ..._made]);
        showTkToast(context, made.line.isNotEmpty ? made.line : 'Being read');
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
    if (mounted) unawaited(_reload());
  }

  /// One action on the command; afterwards (done or refused: someone
  /// else may have sorted it) the command is read again.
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
        // Continue in chat (option B): the Taskiem chat opens, its
        // question waiting there.
        if (now.continued == 'web') {
          widget.onOpenPath?.call(voiceTaskiemChatPath);
          return;
        }
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
    if (!mounted) return;
    // An answer said while this was being done goes now.
    if (_spoken != null && !_spokenFailed) {
      await _sendSpoken();
    } else {
      await _reload();
    }
  }

  /// Pay: its sheet (§38), then what became of it.
  Future<void> _pay() async {
    await openVoicePay(context, widget.auth, _c, onOpenPath: widget.onOpenPath, recorder: widget.recorder);
    if (mounted) await _reload();
  }

  /// Answer by voice: its own recording, sent as the answer, never as a
  /// new command (§25.3). Kept until the server has it: a failure offers
  /// Try again, and one said while the page is busy goes once it is free.
  Future<void> _answerByVoice() async {
    Uint8List? bytes;
    await showAnswering(context, question: _c.question, recorder: (widget.recorder ?? PhoneRecorder.new)(), onKept: (b, _) => bytes = b);
    final b = bytes;
    if (b == null || !mounted) return;
    setState(() => (_spoken = b, _spokenFailed = false));
    await _sendSpoken();
  }

  Future<void> _sendSpoken() async {
    final b = _spoken;
    if (b == null || !mounted || _busy) return;
    setState(() => (_busy = true, _spokenFailed = false));
    try {
      // A 401 keeps the answer, with Try again, as a recording waiting to
      // be sent is kept (§28, VF3): never the sign-out that clears what
      // waits on the phone.
      final res = await widget.auth.transport.upload('$voiceApi/${_c.id}/answer', bytes: b, filename: 'answer.m4a', type: 'audio/mp4', endsSession: false);
      if (!mounted) return;
      _spoken = null;
      if (res is Map) {
        final now = VoiceCommand(res.cast<String, dynamic>());
        setState(() => _c = now);
        showTkToast(context, now.line.isNotEmpty ? now.line : voiceStateWords(now));
        // Continue in chat (option B): the Taskiem chat opens, its
        // question waiting there.
        if (now.continued == 'web') {
          widget.onOpenPath?.call(voiceTaskiemChatPath);
          return;
        }
      }
    } on Object {
      // The callout says it, with Try again: no toast on top.
      if (mounted) setState(() => _spokenFailed = true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
    if (mounted) await _reload();
  }

  /// Leaving with an answer not sent: asked first, so it is never lost
  /// without a word.
  Future<void> _leave() async {
    if (_spoken == null) return Navigator.of(context).pop();
    final go = await askSure(context, title: 'Leave without sending your answer?', body: 'Your answer by voice has not been sent. It goes if you leave.', ok: 'Leave', danger: true);
    if (go && mounted) {
      setState(() => _spoken = null);
      Navigator.of(context).pop();
    }
  }

  /// Joins the note to a customer or product by hand (§25.2, A7), or lets
  /// one go ([remove]).
  Future<void> _link(VoiceLink l, {bool remove = false}) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final res = await widget.auth.transport.send('POST', '$voiceApi/${_c.id}/links', body: {'kind': l.kind, 'id': l.id, 'remove': remove});
      if (!mounted) return;
      if (res is Map) setState(() => _c = VoiceCommand(res.cast<String, dynamic>()));
      showTkToast(context, remove ? 'No longer about ${l.name}' : 'About ${l.name} now');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
    if (mounted) await _reload();
  }

  Future<void> _join() async {
    final l = await tkPush<VoiceLink>(context, VoiceJoinPage(auth: widget.auth, joined: _c.links));
    if (l != null && mounted) await _link(l);
  }

  Future<void> _typeIt() async {
    final words = await showTkSheet<String>(context, (_) => VoiceWordsSheet(words: '', title: 'Type it', crumb: _c.question, action: 'Answer', label: 'Your answer'));
    if (words != null && mounted) await _post('answer', {'words': words});
  }

  Future<void> _changeWords() async {
    // One of several things said (§27): only this one is read again; the
    // others keep what they came to, so nothing is recorded twice.
    final several = ((_c.j['parts'] as num?) ?? 1) > 1;
    final words = await showTkSheet<String>(
      context,
      (_) => VoiceWordsSheet(words: _c.words, crumb: several ? 'Only this one is read again; the others stay as they are' : 'Read again as you put them'),
    );
    if (words != null && mounted) await _post('text', {'words': words});
  }

  Future<void> _undo() async {
    final kind = _c.j['made_kind'] as String?;
    if (!await askSure(context, title: '${voiceUndoWords(kind)}?', body: voiceUndoBody(kind), ok: 'Undo', danger: true)) return;
    await _post('undo');
  }

  Future<void> _deleteNote() async {
    final what = _c.state == 'note' ? 'the note' : 'it';
    if (!await askSure(context, title: 'Delete $what?', body: 'Its words and its recording go, for everyone.', ok: 'Delete', danger: true)) return;
    try {
      await widget.auth.transport.send('DELETE', '$voiceApi/${_c.id}');
      if (!mounted) return;
      showTkToast(context, 'Deleted');
      Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  /// A rider's delivery (V6): its own page; [photo] asks for the photo
  /// "delivered" waits for.
  Future<void> _openDelivery(String id, {bool photo = false}) async {
    await tkPush<void>(context, DeliveryPage(auth: widget.auth, id: id, askPhoto: photo));
    if (mounted) await _reload();
  }

  Future<void> _wrong() async {
    final now = await voiceSayWrong(context, widget.auth, _c);
    if (now != null && mounted) setState(() => _c = now);
  }

  Future<void> _about(VoiceLink l) => tkPush<void>(context, VoiceAboutPage(auth: widget.auth, link: l, onOpenPath: widget.onOpenPath, now: widget.now));

  /// The phone's share sheet with the recording in it, to send or keep
  /// (§14): for whoever may play it.
  Future<void> _shareRecording() async {
    if (_sharing) return;
    _sharing = true;
    // Where an iPad's share sheet points from.
    final box = context.findRenderObject() as RenderBox?;
    final from = box == null ? null : box.localToGlobal(Offset.zero) & box.size;
    try {
      final bytes = Uint8List.fromList(await widget.auth.transport.bytes('$voiceApi/${_c.id}/recording'));
      final type = voiceFileType(bytes);
      await handOffFile(bytes, voiceFileName(_c.saidAt, type), type, from);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      _sharing = false;
    }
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
    if (mounted) await _reload();
  }

  /// Pages the app's tabs do not have: opened over this one.
  static const _overThis = {'/storefront/stock', '/storefront/bookings', '/storefront/riders'};

  /// Pages that are a tab, or the chat, of the app's own.
  static const _byTab = {'/home', '/chat', '/approvals', '/money/wallet', '/money/transactions'};

  /// The page asked for by name (VT7): its button, or, where the phone has
  /// no such page, where it is.
  List<Widget> _page(String query) {
    final p = voicePageOf(query);
    if (p == null) return const [];
    final open = widget.onOpenPath;
    final VoidCallback? go;
    if (p.path == voiceHandoverPath) {
      go = () => unawaited(showHandoverSheet(context, auth: widget.auth));
    } else if (_byTab.contains(p.path) && open != null) {
      go = () => open(p.path);
    } else if (appPageOf(widget.auth, p.path) != null) {
      go = () => openAppPage(context, widget.auth, p.path);
    } else {
      go = null;
    }
    if (go == null) {
      return [
        Padding(
          padding: const EdgeInsets.fromLTRB(4, 14, 4, 0),
          child: Text(
            '${p.name.isEmpty ? 'That page' : p.name} is not in the phone app yet. Open Taskiem in a browser to see it.',
            style: tkText(size: 15, lineHeight: 1.35, color: TkTheme.tokens(context).muted),
          ),
        ),
      ];
    }
    return [const SizedBox(height: 20), TkCta(label: p.name.isEmpty ? 'Open it' : 'Open ${p.name}', onTap: go)];
  }

  /// A question answered (§27, drawing 5): the figure, what is in it, and
  /// the page it is from. Nothing was recorded.
  List<Widget> _answer(VoiceCommand c) {
    final t = TkTheme.tokens(context);
    final a = c.answer!;
    final open = widget.onOpenPath;
    final see = voiceSeePath(a.see);
    // A school's answer opens the school's own page (V4 B): "See all 9 in
    // Debtors" said in its lines is its button.
    final seeAll = a.lines.where((l) => l.startsWith('See all ')).firstOrNull;
    final school = voiceSchoolPage(widget.auth, a.see, a.seeQuery) != null;
    // A rider's answer (V6): its delivery, by its reference.
    final deliveryRef = a.see == 'delivery' ? (Uri.splitQueryString(a.seeQuery)['ref'] ?? '') : '';
    final lines = a.lines.where((l) => (a.figure.isEmpty || l != a.lines.first || !l.contains(a.figure)) && !(school && l == seeAll)).toList();
    return [
      if (a.figure.isNotEmpty) ...[
        const SizedBox(height: 14),
        TkTopCard(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkEyebrow('The answer', color: t.muted),
              const SizedBox(height: 6),
              Text(a.figure, style: tkFigure(context)),
              if (a.lines.isNotEmpty && a.lines.first.contains(a.figure)) Text(answerFigureLine(a.lines.first, a.figure), style: tkText(size: 13, color: t.muted)),
            ],
          ),
        ),
      ],
      if (lines.isNotEmpty)
        TkSection(
          title: a.figure.isEmpty ? 'The answer' : 'In it',
          inset: 56,
          children: [
            for (final l in lines)
              if (answerPart(l) case final p?)
                TkListRow(title: p.what, sub: p.more ?? '', subLines: 2, titleLines: 3, icon: 'b-list', amount: p.amount, chevron: false, semanticsLabel: l)
              else
                TkListRow(title: l, titleLines: 3, icon: 'b-list', chevron: false),
          ],
        ),
      if (school) ...[
        const SizedBox(height: 20),
        TkCta(
          label: seeAll ?? voiceSchoolSeeWords(a.see),
          onTap: () {
            final page = voiceSchoolPage(widget.auth, a.see, a.seeQuery, said: c.words);
            if (page != null) unawaited(tkPush<void>(context, page));
          },
        ),
      ] else if (deliveryRef.isNotEmpty) ...[
        const SizedBox(height: 20),
        TkCta(label: 'See the delivery', onTap: () => unawaited(_openDelivery(deliveryRef))),
      ] else if (a.see == 'page')
        ..._page(a.seeQuery)
      else if (see != null && open != null) ...[
        const SizedBox(height: 20),
        TkCta(
          label: voiceSeeWords(a.see),
          onTap: () {
            // A page that is no tab's own: over this one.
            if (_overThis.contains(see) && openAppPage(context, widget.auth, see)) return;
            open(see);
          },
        ),
      ],
      Padding(
        padding: const EdgeInsets.fromLTRB(12, 14, 12, 0),
        child: Text(
          'Only shown: nothing is recorded when you ask.',
          textAlign: TextAlign.center,
          style: tkText(size: 13, lineHeight: 1.35, color: t.muted),
        ),
      ),
    ];
  }

  /// A question's page (§25.3, drawing 4): what was said, the question,
  /// its taps, Answer by voice, Type it, and the quieter ways out.
  List<Widget> _asking(VoiceCommand c) {
    final t = TkTheme.tokens(context);
    final open = widget.onOpenPath;
    final question = c.question.isNotEmpty ? c.question : (c.reason.isNotEmpty ? c.reason : 'What did you say?');
    final action = c.j['action'] as String? ?? '';
    return [
      const SizedBox(height: 18),
      Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('You said', style: tkText(size: 13, color: t.muted)),
            const SizedBox(height: 4),
            Text(c.words.isEmpty ? 'Nothing I could hear' : '“${c.words}”', style: tkText(size: 16.5, lineHeight: 1.35, color: t.text)),
            const SizedBox(height: 18),
            Semantics(
              header: true,
              child: Text(question, style: tkText(size: 20, weight: 600, lineHeight: 1.3, color: t.text)),
            ),
            if (c.choices.isNotEmpty) ...[
              const SizedBox(height: 12),
              TkAnswers(
                label: 'Answers',
                enabled: !_busy,
                answers: [
                  for (final ch in c.choices) (ch.label, () => unawaited(_post('answer', {'value': ch.value}))),
                ],
              ),
            ],
          ],
        ),
      ),
      if (_spoken != null && _spokenFailed) ...[
        // One amber line, not a box (the review, 22 December 2026).
        const SizedBox(height: 14),
        Semantics(
          liveRegion: true,
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Padding(padding: const EdgeInsets.only(top: 1), child: TkIcon('b-alert', size: 18, color: TkLook.of(context).orangeInk)),
              const SizedBox(width: 8),
              Expanded(child: Text('Your answer wasn’t sent · kept here until it goes', style: tkText(size: 14, weight: 500, lineHeight: 1.35, color: TkLook.of(context).orangeInk))),
            ],
          ),
        ),
        const SizedBox(height: 14),
        TkCta(label: 'Try again', onTap: _busy ? null : () => unawaited(_sendSpoken())),
        const SizedBox(height: 4),
        Wrap(
          alignment: WrapAlignment.center,
          spacing: 24,
          children: [
            TkTextButton(label: 'Answer by voice again', onTap: _busy ? null : () => unawaited(_answerByVoice())),
            TkTextButton(label: 'Type it', onTap: _busy ? null : () => unawaited(_typeIt())),
          ],
        ),
      ] else ...[
        const SizedBox(height: 20),
        TkCta(label: _spoken != null ? 'Sending your answer…' : 'Answer by voice', icon: 'b-mic', onTap: _busy || _spoken != null ? null : () => unawaited(_answerByVoice())),
        const SizedBox(height: 4),
        Center(
          child: TkTextButton(label: 'Type it', onTap: _busy ? null : () => unawaited(_typeIt())),
        ),
      ],
      TkSection(
        title: 'Or',
        inset: 56,
        children: [
          TkListRow(title: 'Change what I heard', sub: 'Read again as you put it', icon: 'b-swap', chevron: false, onTap: _busy ? null : _changeWords),
          if (open != null) TkListRow(title: 'Do it myself', sub: voiceFillWords(action), icon: voiceFillIcon(action), chevron: false, onTap: () => open(voiceFillPath(action))),
          TkListRow(title: 'I did it myself', sub: 'Nothing more to do', icon: 'b-check', chevron: false, onTap: _busy ? null : () => unawaited(_post('filled'))),
          TkListRow(title: 'Just keep it', sub: 'As a note, nothing recorded', icon: 'b-note', chevron: false, onTap: _busy ? null : () => unawaited(_post('keep'))),
        ],
      ),
      Padding(
        padding: const EdgeInsets.fromLTRB(12, 14, 12, 0),
        child: Text(
          c.state == 'waiting'
              ? 'Nothing is recorded until you answer. No rush: I keep it and its recording until then.'
              : 'I’ll finish it when you answer. No rush: I keep it and its recording until then.',
          textAlign: TextAlign.center,
          style: tkText(size: 13, lineHeight: 1.35, color: t.muted),
        ),
      ),
    ];
  }

  /// A school reminder held for Send (V4 drawing 4): who it goes to, the
  /// children and what they owe, the message as it will go; Send, Don't
  /// send, Change it.
  Widget _reminder(VoiceCommand c) {
    final t = TkTheme.tokens(context);
    return TkPageScreen(
      title: 'Reminder',
      backLabel: 'Back to voice',
      description: 'A reminder you said by voice, held for Send as every message is. Nothing goes until you send it.',
      menu: [
        if (c.hasRecording) ...[
          (_shareWords, () => unawaited(_shareRecording())),
          ('Delete the recording', () => unawaited(_deleteRecording())),
        ],
      ],
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: Text(['From your voice note', lagosClock(c.j['said_at'] as String? ?? '')].where((x) => x.isNotEmpty).join(' · '), style: tkText(size: 14, color: t.muted)),
        ),
        VoiceReminderBody(command: c),
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkCta(label: 'Send', onTap: _busy ? null : () => unawaited(_post('send'))),
            const SizedBox(height: 4),
            Wrap(
              spacing: 24,
              children: [
                TkTextButton(label: "Don't send", onTap: _busy ? null : () => unawaited(_post('dont-send'))),
                TkTextButton(label: 'Change it', onTap: _busy ? null : _changeWords),
              ],
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 12, 12, 0),
              child: Text('Reminders by voice wait for Send, as every message does.', textAlign: TextAlign.center, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
            ),
          ],
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final c = _c;
    if (c.state == 'held' && c.canSort && voiceIsSchoolReminder(c)) return _reminder(c);
    final twice = c.j['twice'] == true && c.j['twice_seen'] != true;
    final madeId = c.j['made_id'] as String?;
    final madeKind = c.j['made_kind'] as String?;
    final made = madeId != null && madeKind != null && madeKind != 'payment';
    final open = widget.onOpenPath;
    final madePath = voiceMadePath(madeKind, madeId);
    // A rider's step (V6): the delivery it moved, or waits for its photo.
    final delivery = voiceIsDelivery(c) ? voiceDeliveryOf(c) : null;
    final deliveryId = madeId ?? delivery?.ref ?? '';
    final crumb = [whenWords(c.saidAt, widget.now()), if (c.byName.isNotEmpty) c.byName, if (c.seconds > 0) voiceClock(c.seconds)].join(' · ');

    // Someone else's (D11): seen and played, sorted only by who said it or
    // who manages the business.
    final sorts = c.canSort;
    // The one thing to do next, and the others in words.
    final (String, VoidCallback)? cta = !sorts
        ? null
        : switch (c.state) {
            'held' => (c.heldWords.$1, () => unawaited(_post('send'))),
            'needs_photo' when deliveryId.isNotEmpty => ('Take the photo', () => unawaited(_openDelivery(deliveryId, photo: true))),
            'ready_to_pay' when madeId != null => (voicePayWords(c), () => unawaited(_pay())),
            _ when c.continued == 'web' && widget.onOpenPath != null => ('Open the chat', () => widget.onOpenPath!(voiceTaskiemChatPath)),
            _ when twice => ('It was said twice: fine', () => unawaited(_post('seen'))),
            _ => null,
          };
    final words = <TkTextButton>[
      if (sorts) ...[
        if (c.state == 'ready_to_pay') TkTextButton(label: 'Change the words', onTap: _busy ? null : _changeWords),
        if (c.state == 'held') TkTextButton(label: 'Change first', onTap: _busy ? null : _changeWords),
        if (c.state == 'held') TkTextButton(label: c.heldWords.$2, danger: true, onTap: _busy ? null : () => unawaited(_post('dont-send'))),
        if (c.state == 'answered') TkTextButton(label: 'Just keep it', onTap: _busy ? null : () => unawaited(_post('keep'))),
        if (c.state == 'ready_to_pay') TkTextButton(label: 'Nothing to do', onTap: _busy ? null : () => unawaited(_post('nothing'))),
        if (c.state == 'nothing') TkTextButton(label: 'Keep it as a note', onTap: _busy ? null : () => unawaited(_post('keep'))),
        if (c.j['can_undo'] == true) TkTextButton(label: voiceUndoWords(madeKind), danger: true, onTap: _busy ? null : _undo),
        if (voiceCanSayWrong(c)) TkTextButton(label: 'Wrong one?', onTap: _busy ? null : () => unawaited(_wrong())),
      ],
    ];
    final note = switch (c.state) {
      _ when !sorts => '${c.byName.isEmpty ? 'Someone else' : c.byName} said it: only they, or who manages the business, can change or undo it.',
      'held' when made => 'It is made; only its message waits for Send. Don’t send keeps it, unsent.',
      'held' => 'Nothing is made or sent until you send it. Don’t send makes nothing.',
      'ready_to_pay' when voicePayRanOut(c) => 'A payment you say waits 1 hour. Nothing was sent.',
      'ready_to_pay' => 'Paying asks for your PIN.',
      'needs_photo' => '${delivery?.business.isNotEmpty == true ? delivery!.business : 'The business'} asks for a photo: nothing is done until it is taken.',
      'recorded' when madeKind == 'delivery_step' =>
        'The customer was told at once, so there is no Undo. Wrong one? tells ${delivery?.business.isNotEmpty == true ? delivery!.business : 'the business'}, which puts it right.',
      _ when twice => 'Both were recorded. If one is wrong, change it where it was recorded.',
      _ => null,
    };
    return PopScope(
      canPop: _spoken == null,
      onPopInvokedWithResult: (popped, _) {
        if (!popped) unawaited(_leave());
      },
      child: TkPageScreen(
      title: voiceTitle(c),
      backLabel: 'Back to voice',
      // A held one's note is in About (the review, 22 December 2026).
      description: 'What you said to Taskiem, and what I did with it. The recording is kept for the business\'s keeping time; its words stay.${c.state == 'held' && sorts && note != null ? '\n\n$note' : ''}',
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
        // One of several things said (A5): the whole recording's words.
        if (c.parts > 1 && c.allWords.isNotEmpty)
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 14, 4, 0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('All that was said', style: tkText(size: 13, color: t.muted)),
                const SizedBox(height: 4),
                Text('“${c.allWords}”', style: tkText(size: 15, lineHeight: 1.4, color: t.text)),
              ],
            ),
          ),
        if (sorts && c.answerable)
          ..._asking(c)
        else ...[
          const SizedBox(height: 18),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(c.state == 'note' ? 'What you said' : 'What I heard', style: tkText(size: 13, color: t.muted)),
                const SizedBox(height: 4),
                Text(c.words.isEmpty ? 'Nothing' : '“${c.words}”', style: tkText(size: 16.5, lineHeight: 1.35, color: t.text)),
              ],
            ),
          ),
          if (c.question.isNotEmpty && c.toSortState) ...[
            const SizedBox(height: 18),
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: 4),
              child: Semantics(
                header: true,
                child: Text(c.question, style: tkText(size: 20, weight: 600, lineHeight: 1.3, color: t.text)),
              ),
            ),
          ] else if (c.reason.isNotEmpty && c.toSortState) ...[
            const SizedBox(height: 14),
            TkCallout(
              leading: TkIcon('b-alert', size: 20, color: look.orangeInk),
              title: c.reason,
              subLines: 3,
              color: look.orange,
            ),
          ],
          if (c.state == 'note')
            TkSection(
              title: 'About',
              inset: 56,
              empty: 'Nothing in particular. Notes still turn up in a search.',
              children: [
                for (final l in c.links)
                  TkListRow(
                    title: l.name,
                    sub: voiceLinkWords(l.kind),
                    icon: voiceLinkIcon(l.kind),
                    onTap: () => unawaited(_about(l)),
                    trailing: sorts && (l.kind == 'customer' || l.kind == 'product')
                        ? TkTextButton(label: 'Remove', semantics: 'Remove ${l.name}', danger: true, onTap: _busy ? null : () => unawaited(_link(l, remove: true)))
                        : null,
                  ),
                if (c.aboutOn != null) TkListRow(title: voiceDayWords(c.aboutOn!), sub: 'The day it is about', icon: 'b-calendar', chevron: false),
                if (sorts) TkListRow(title: 'Join it to a customer or product', sub: 'What it is about, chosen by hand', icon: 'b-plus', chevron: false, onTap: _busy ? null : () => unawaited(_join())),
              ],
            )
          else if (c.line.isNotEmpty && !(c.state == 'answered' && c.answer != null) && _parts.length < 2)
            TkSection(
              title: c.state == 'held' ? (c.action == 'auto.run' ? 'Runs when you tap Run' : made ? 'Made, not sent yet' : 'Will be made when you send') : (c.state == 'waiting' ? 'Will be recorded when you answer' : 'What I did'),
              inset: 56,
              children: [
                // What was made as a row: what, who, its amount at the end
                // (the review, 22 December 2026), the line whole when it is
                // of another shape.
                TkListRow(
                  title: voiceLineParts(c.line)?.what ?? c.line,
                  sub: [voiceLineParts(c.line)?.who ?? '', if (c.state != 'held') voiceLineParts(c.line)?.state ?? ''].where((w) => w.isNotEmpty).join(' · '),
                  amount: voiceLineParts(c.line)?.amount,
                  semanticsLabel: voiceLineParts(c.line) == null ? null : c.line,
                  titleLines: 3,
                  icon: c.state == 'held' ? 'b-send' : (c.state == 'undone' ? 'b-refund' : (c.state == 'nothing' ? 'b-note' : (c.state == 'waiting' ? 'b-clock' : 'b-check'))),
                  chevron: false,
                  onTap: madeKind == 'delivery_step' && deliveryId.isNotEmpty
                      ? () => unawaited(_openDelivery(deliveryId))
                      : (madePath != null && open != null && c.state != 'undone' ? () => open(madePath) : null),
                ),
              ],
            ),
          if (c.state == 'answered' && c.answer != null) ..._answer(c),
          if (_fromNotes.isNotEmpty)
            TkSection(
              title: 'From your notes',
              inset: 56,
              children: [
                for (final n in _fromNotes)
                  TkListRow(
                    title: '“${n.words}”',
                    titleLines: 3,
                    sub: voiceNoteOnWords(n, widget.now()),
                    icon: 'b-note',
                    semanticsLabel: 'Your note: ${n.words}. Open it to play',
                    onTap: () => unawaited(_open(n)),
                  ),
              ],
            ),
          if (cta != null) ...[const SizedBox(height: 20), TkCta(label: cta.$1, onTap: _busy ? null : cta.$2)],
          if (words.isNotEmpty) ...[const SizedBox(height: 8), Wrap(alignment: WrapAlignment.center, spacing: 24, children: words)],
          if (note != null && !(c.state == 'held' && sorts))
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 12, 12, 0),
              child: Text(
                note,
                textAlign: TextAlign.center,
                style: tkText(size: 13, lineHeight: 1.35, color: t.muted),
              ),
            ),
        ],
        if (_parts.length > 1)
          TkSection(
            title: '${_parts.length} things in this voice note',
            inset: 56,
            children: [
              for (final p in _parts)
                TkListRow(
                  title: voicePartTitle(p),
                  titleLines: 2,
                  sub: [if (p.id == c.id) 'This one', voiceStateWords(p)].join(' · '),
                  icon: voicePartIcon(p),
                  chevron: false,
                  onTap: p.id == c.id ? null : () => unawaited(_open(p)),
                ),
            ],
          ),
        if (sorts && (c.state == 'note' || c.state == 'nothing'))
          TkSection(
            title: 'Do something with it',
            inset: 56,
            children: [
              TkListRow(title: 'Make it into something', sub: 'A debt, a task or a reminder, with what you said', subLines: 2, icon: 'b-note', onTap: _busy ? null : () => unawaited(_makeInto())),
              TkListRow(title: 'Change the words', sub: 'Read again as you put them', icon: 'b-swap', onTap: _busy ? null : () => unawaited(_changeWords())),
              TkListRow(title: c.state == 'note' ? 'Delete the note' : 'Delete it', sub: 'Its words and recording go', icon: 'b-trash', chevron: false, danger: true, onTap: _deleteNote),
            ],
          ),
        if (_made.isNotEmpty)
          TkSection(
            title: 'Made from this note',
            inset: 56,
            children: [
              for (final m in _made)
                TkListRow(
                  title: m.line.isNotEmpty ? m.line : '“${m.words}”',
                  titleLines: 2,
                  sub: [whenWords(m.saidAt, widget.now()), voiceStateWords(m)].join(' · '),
                  icon: m.state == 'recorded' ? 'b-check' : 'b-mic',
                  onTap: () => unawaited(_open(m)),
                ),
            ],
          ),
        if (c.hasRecording)
          TkSection(
            inset: 56,
            children: [
              TkListRow(
                title: _shareWords,
                sub: c.parts > 1 ? 'All ${c.parts} things said in it' : 'Send it, or keep it on this phone',
                icon: 'b-share',
                chevron: false,
                onTap: () => unawaited(_shareRecording()),
              ),
              if (sorts) TkListRow(title: 'Delete the recording', sub: 'Its words stay', icon: 'b-trash', chevron: false, onTap: _deleteRecording),
            ],
          ),
      ],
    ),
    );
  }
}

const _shareWords = 'Save or share the recording';

/// What a recording is, by its first bytes: a browser records webm (or
/// ogg), the app m4a.
String voiceFileType(List<int> b) {
  bool at(int i, String s) => b.length >= i + s.length && String.fromCharCodes(b.sublist(i, i + s.length)) == s;
  if (b.length >= 4 && b[0] == 0x1a && b[1] == 0x45 && b[2] == 0xdf && b[3] == 0xa3) return 'audio/webm';
  if (at(0, 'OggS')) return 'audio/ogg';
  if (at(0, 'RIFF')) return 'audio/wav';
  if (at(0, 'ID3')) return 'audio/mpeg';
  return 'audio/mp4';
}

/// Its file's name: when it was said, and the ending its type plays by.
String voiceFileName(DateTime said, String type) {
  String two(int n) => '$n'.padLeft(2, '0');
  final end = switch (type) {
    'audio/webm' => 'webm',
    'audio/ogg' => 'ogg',
    'audio/wav' => 'wav',
    'audio/mpeg' => 'mp3',
    _ => 'm4a',
  };
  return 'voice-${said.year}-${two(said.month)}-${two(said.day)}-${two(said.hour)}${two(said.minute)}.$end';
}

/// One of the things in a voice note, as its row: what it came to, or
/// what it asks.
String voicePartTitle(VoiceCommand p) {
  if (p.answerable && p.question.isNotEmpty) return p.question;
  if (p.line.isNotEmpty) return p.line;
  return p.words.isNotEmpty ? '“${p.words}”' : 'Being read';
}

String voicePartIcon(VoiceCommand p) => switch (p.state) {
  'unsorted' || 'waiting' => 'b-query',
  'note' || 'nothing' => 'b-note',
  'undone' => 'b-refund',
  'held' => 'b-send',
  _ => p.reading ? 'b-clock' : 'b-check',
};

/// The handover's own place, as the answer's link has it.
const voiceHandoverPath = '/chat?with=taskiem&tool=handover';

/// The page an answer opens by name ("path=/payroll&name=Payroll"); null
/// when it is no page of Taskiem's.
({String path, String name})? voicePageOf(String query) {
  final Map<String, String> q;
  try {
    q = Uri.splitQueryString(query);
  } on Object {
    return null;
  }
  final path = q['path'] ?? '';
  if (!path.startsWith('/') || path.startsWith('//') || path.contains(r'\')) return null;
  return (path: path, name: q['name'] ?? '');
}

/// The page a question's answer is from, on the phone.
String? voiceSeePath(String see) => switch (see) {
  'money' => '/money',
  'invoices' || 'owing' => '/invoices',
  'stock' => '/storefront/stock',
  'orders' => '/storefront/orders',
  'bookings' => '/storefront/bookings',
  'riders' => '/storefront/riders',
  'bills' => '/bills',
  _ => null,
};

String voiceSeeWords(String see) => switch (see) {
  'money' => 'See today’s money',
  'invoices' => 'See your invoices',
  'owing' => 'See who owes you',
  'stock' => 'See your stock',
  'orders' => 'See your orders',
  'bookings' => 'See your bookings',
  'riders' => 'See your riders',
  'bills' => 'See your bills',
  _ => 'See more',
};

/// The words a note is made into something with (§25.2), to be put as
/// they should be read: "Ada Obi owes ", "Task: …", "Remind me to …".
String voiceMakeStart(String what, VoiceCommand note) {
  final who = note.links.where((l) => l.kind == 'customer').map((l) => l.name).firstOrNull;
  final day = note.aboutOn == null ? '' : ' on ${voiceDayWords(note.aboutOn!)}';
  return switch (what) {
    'debt' => who == null ? 'Owes me ' : '$who owes ',
    'task' => 'Task: ${note.words}',
    _ => 'Remind me$day to ${note.words}',
  };
}

/// Change the words: typed as they should have been heard, read again.
class VoiceWordsSheet extends StatefulWidget {
  const VoiceWordsSheet({super.key, required this.words, this.title = 'Change the words', this.crumb = 'Read again as you put them', this.action = 'Read it', this.label = 'What was said'});
  final String words;
  final String title, crumb, action, label;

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
    title: widget.title,
    crumb: widget.crumb,
    action: widget.action,
    onAction: _words.text.trim().isEmpty ? null : () => Navigator.of(context).pop(_words.text.trim()),
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: widget.label,
            child: TkTextBox(controller: _words, lines: 3, height: 92, size: 15),
          ),
        ],
      ),
    ],
  );
}


/// The answer's line under its figure, without the figure said again:
/// "₦38,000 came in today, 14 sales" under ₦38,000 is "came in today · 14
/// sales" (the review, 22 December 2026).
String answerFigureLine(String line, String figure) {
  final rest = line.replaceFirst(figure, '').trim();
  if (rest.isEmpty) return line;
  return rest.replaceAll(', ', ' · ');
}

/// A part of an answer with its figure at the row's end: "14 sales:
/// ₦33,000, 9 by voice" is 14 sales, ₦33,000, "9 by voice". Null for a
/// line of another shape, shown whole.
({String what, String amount, String? more})? answerPart(String line) {
  final m = RegExp(r'^(.+?): (−?₦[\d,]+(?:\.\d+)?)(?:, (.+))?$').firstMatch(line);
  if (m == null) return null;
  return (what: m[1]!, amount: m[2]!, more: m[3]);
}


/// What a voice note made, as a row: "Invoice INV-0012, Kemi Adeyemi,
/// ₦18,500: made, not sent" is Invoice INV-0012 over Kemi Adeyemi,
/// ₦18,500 at the end, its state ("made, not sent") said where its
/// section's title does not. Null for a line of another shape.
({String what, String who, String amount, String state})? voiceLineParts(String line) {
  final m = RegExp(r'^([^,]+), (.+?), (−?₦[\d,]+(?:\.\d+)?)(?:: (.+))?$').firstMatch(line);
  if (m == null) return null;
  return (what: m[1]!, who: m[2]!, amount: m[3]!, state: m[4] ?? '');
}
