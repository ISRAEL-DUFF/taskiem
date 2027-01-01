// One voice note (docs/spec/voice.md §7, §25; the buddy's drawings 4 and
// 6): when and who, its recording to play, what was heard, what Taskiem
// asks or did, and the one thing to do next: Change what I heard, Do it,
// Send, Pay, or It was said twice: fine; Do it myself, Just keep it and
// Don't send in words. A note says what it is about (each opens the notes
// about it; joined to a customer or product by hand, or let go of) and can
// be changed or deleted. The recording can be deleted here; its words stay.
// The page reads the command again as it opens and after each action, so
// what someone else did meanwhile shows and stale buttons go.
// In the open look (docs/spec/mobile-app-look.md, "Settings and voice"): the
// recording and what was said together on the green, a question's figure
// there too; what it waits for or came to on the page.

import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/attachments.dart' show handOffFile;
import '../chat/groups.dart' show askSure;
import '../chat/sell_sheet.dart' show showHandoverSheet;
import '../chat/taskiem.dart' show appPageOf, openAppPage;
import '../chat/words.dart' show whenWords;
import '../kit/filters.dart' show TkAnswers;
import '../kit/forms.dart' show errorWords;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet, showTkOpenSheet, tkOnLine;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_list.dart' show voiceDayWords, voiceIcon, voiceNoteOnWords, voiceStateWords;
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
    final what = await showTkOpenSheet<String>(
      context,
      (context) => TkSheet(
        title: 'Make it into something',
        sub: 'The note stays, joined to what it makes.',
        fit: true,
        body: ListView(
          shrinkWrap: true,
          padding: EdgeInsets.fromLTRB(16, 0, 16, 22 + MediaQuery.paddingOf(context).bottom),
          children: [
            TkPanel(
              inset: 56,
              children: [
                for (final (k, words, icon) in const [('debt', 'A debt', 'b-money'), ('task', 'A task', 'b-checkbox'), ('reminder', 'A reminder', 'b-clock')])
                  TkListRow(title: words, icon: icon, trailing: const TkGoes(), onTap: () => Navigator.of(context).pop(k)),
              ],
            ),
          ],
        ),
      ),
    );
    if (what == null || !mounted) return;
    final words = await showTkOpenSheet<String>(
      context,
      (_) => VoiceWordsSheet(
        words: voiceMakeStart(what, c, widget.now()),
        lacks: voiceMakeLacks,
        title: switch (what) {
          'debt' => 'Make it a debt',
          'task' => 'Make it a task',
          _ => 'Make it a reminder',
        },
        crumb: 'The note stays, joined to what it makes',
        quote: c.words,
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
      // Answered another way: the spoken one that did not go is not needed.
      if (what == 'answer' && _spokenFailed) setState(() => (_spoken = null, _spokenFailed = false));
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
    final go = await askSure(context, title: 'Leave without sending your answer?', body: 'Your answer by voice has not been sent. It goes if you leave.', ok: 'Leave', danger: true, icon: 'b-mic', cancel: 'Stay');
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
    final words = await showTkOpenSheet<String>(context, (_) => VoiceWordsSheet(words: '', type: true, title: 'Type it', crumb: _c.question, action: 'Answer', label: 'Your answer'));
    if (words != null && mounted) await _post('answer', {'words': words});
  }

  Future<void> _changeWords() async {
    // One of several things said (§27): only this one is read again; the
    // others keep what they came to, so nothing is recorded twice.
    final several = ((_c.j['parts'] as num?) ?? 1) > 1;
    final words = await showTkOpenSheet<String>(
      context,
      (_) => VoiceWordsSheet(words: _c.words, crumb: several ? 'Only this one is read again; the others stay as they are' : 'Read again as you put them'),
    );
    if (words != null && mounted) await _post('text', {'words': words});
  }

  Future<void> _undo() async {
    final kind = _c.j['made_kind'] as String?;
    if (!await askSure(context, title: '${voiceUndoWords(kind)}?', body: voiceUndoBody(kind), ok: 'Undo', danger: true, icon: 'undo', cancel: 'Keep it')) return;
    await _post('undo');
  }

  /// What goes with its words: the one recording of several things said is
  /// its first's, and goes for all of them.
  String get _goesWith => _c.parts < 2 || !_c.hasRecording
      ? 'Its words and its recording go, for everyone.'
      : _c.part == 1
      ? 'Its words go, for everyone. The recording goes for all ${_c.parts} things said in it.'
      : 'Its words go, for everyone. The recording stays, for the other things said in it.';

  Future<void> _deleteNote() async {
    final what = _c.state == 'note' ? 'the note' : 'it';
    if (!await askSure(context, title: 'Delete $what?', body: _goesWith, ok: 'Delete', danger: true, icon: 'b-trash', cancel: 'Keep it')) return;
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
    if (!await askSure(context, title: 'Delete the recording?', body: _c.parts > 1 ? 'The recording goes for all ${_c.parts} things said in it. Their words stay, and what they recorded.' : 'Its words stay, and what it recorded.', ok: 'Delete recording', danger: true, icon: 'b-trash', cancel: 'Keep it')) return;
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

  /// The page's words that act, side by side under its button.
  Widget _words(List<Widget> words) => Wrap(alignment: WrapAlignment.center, spacing: 14, children: words);

  Widget _act(String label, VoidCallback? onTap, {bool danger = false, bool quiet = false, String? semantics}) =>
      TkInWords(label: label, semantics: semantics, size: 16, danger: danger, quiet: quiet, room: const EdgeInsets.fromLTRB(10, 6, 14, 10), onTap: _busy ? null : onTap);

  /// On the green: when and who, the recording, what was heard (large), all
  /// that was said in it when it said several things, and a question's
  /// figure.
  Widget _heard(VoiceCommand c, {bool asking = false}) {
    final small = tkText(size: 15, lineHeight: 1.4, color: TkPine.soft);
    final figure = c.state == 'answered' ? (c.answer?.figure ?? '') : '';
    final player = c.hasRecording
        ? VoiceRecording(auth: widget.auth, id: c.id, seconds: c.seconds)
        // Typed, or made from a note: there never was one of its own.
        : (c.seconds > 0 ? Text('The recording is no longer kept.', style: small) : null);
    final words = c.words.isEmpty ? (asking ? 'Nothing I could hear' : 'Nothing') : '“${c.words}”';
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 8, 20, 28),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // Its length is beside the recording; without one, it is said here.
          Text([whenWords(c.saidAt, widget.now()), if (c.byName.isNotEmpty) c.byName, if (!c.hasRecording && c.seconds > 0) voiceClock(c.seconds)].join(' · '), style: small),
          if (figure.isEmpty && player != null) ...[const SizedBox(height: 18), player],
          const SizedBox(height: 18),
          Text(asking ? 'You said' : (c.state == 'note' ? 'What you said' : 'What I heard'), style: small),
          const SizedBox(height: 5),
          Text(words, style: tkOpenType(words, size: words.length < 36 ? 25 : (words.length < 160 ? 22 : 18), lineHeight: 1.26, color: c.words.isEmpty ? TkPine.white.withValues(alpha: 0.62) : TkPine.white)),
          // One of several things said (A5): the whole recording's words.
          if (c.parts > 1 && c.allWords.isNotEmpty) ...[
            const SizedBox(height: 16),
            Text('All that was said', style: small),
            const SizedBox(height: 3),
            Text('“${c.allWords}”', style: tkText(size: 15.5, lineHeight: 1.45, color: TkPine.white)),
          ],
          if (figure.isNotEmpty) ...[
            const SizedBox(height: 20),
            Container(height: 1, color: TkPine.white.withValues(alpha: 0.16)),
            const SizedBox(height: 17),
            Text('The answer', style: small),
            FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(figure, maxLines: 1, style: tkOpenFigure(size: 38, color: TkPine.white))),
            if (c.answer!.lines.isNotEmpty && c.answer!.lines.first.contains(figure)) Text(answerFigureLine(c.answer!.lines.first, figure), style: small),
            const SizedBox(height: 18),
            ?player,
          ],
        ],
      ),
    );
  }

  /// Pages the app's tabs do not have: opened over this one.
  static const _overThis = {'/storefront/stock', '/storefront/bookings', '/storefront/riders'};

  /// Pages that are a tab, or the chat, of the app's own.
  static const _byTab = {'/home', '/chat', '/approvals', '/money/wallet', '/money/transactions'};

  /// The page asked for by name (VT7): its button's words and where it
  /// goes; nothing to press where the phone has no such page.
  (String, VoidCallback?)? _named(String query) {
    final p = voicePageOf(query);
    if (p == null) return null;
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
    if (go == null) return ('${p.name.isEmpty ? 'That page' : p.name} is not in the phone app yet. Open Taskiem in a browser to see it.', null);
    return (p.name.isEmpty ? 'Open it' : 'Open ${p.name}', go);
  }

  /// A question answered (§27, drawing 5): what is in it and the page it is
  /// from (its figure is on the green). Nothing was recorded.
  List<Widget> _answer(VoiceCommand c) {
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
    final (String, VoidCallback?)? cta = school
        ? (
            seeAll ?? voiceSchoolSeeWords(a.see),
            () {
              final page = voiceSchoolPage(widget.auth, a.see, a.seeQuery, said: c.words);
              if (page != null) unawaited(tkPush<void>(context, page));
            },
          )
        : (deliveryRef.isNotEmpty
              ? ('See the delivery', () => unawaited(_openDelivery(deliveryRef)))
              : (a.see == 'page'
                    ? _named(a.seeQuery)
                    : (see != null && open != null
                          ? (
                              voiceSeeWords(a.see),
                              () {
                                // A page that is no tab's own: over this one.
                                if (_overThis.contains(see) && openAppPage(context, widget.auth, see)) return;
                                open(see);
                              },
                            )
                          : null)));
    return [
      // From the notes, its words are over them ("2 notes about Ada Obi…").
      if (lines.isNotEmpty && !(a.figure.isEmpty && _fromNotes.isNotEmpty))
        TkSection(
          title: a.figure.isEmpty ? 'The answer' : 'In it',
          inset: 56,
          children: [
            for (final l in lines)
              if (answerPart(l) case final p?)
                TkListRow(title: p.what, sub: p.more ?? '', subLines: 2, titleLines: 3, icon: voiceAnswerIcon(l), amount: p.amount, semanticsLabel: l)
              else
                TkListRow(title: l, titleLines: 4, icon: voiceAnswerIcon(l)),
          ],
        ),
      if (_fromNotes.isNotEmpty) _notes(lead: a.figure.isEmpty ? lines : const []),
      if (cta != null) cta.$2 == null ? TkQuiet(cta.$1) : tkOnLine(TkCta(label: cta.$1, onTap: cta.$2)),
    ];
  }

  /// The notes an answer came from, each opening to play; [lead] what was
  /// said of them.
  Widget _notes({List<String> lead = const []}) => TkSection(
    title: 'From your notes',
    inset: 56,
    lead: lead.isEmpty
        ? null
        : Padding(
            padding: const EdgeInsets.fromLTRB(4, 0, 4, 6),
            child: Text(lead.join('\n'), style: tkText(size: 17, lineHeight: 1.45, color: TkTheme.tokens(context).text)),
          ),
    children: [
      for (final n in _fromNotes)
        TkListRow(
          title: '“${n.words}”',
          titleLines: 3,
          sub: voiceNoteOnWords(n, widget.now(), me: widget.auth.me?.user?.id),
          subLines: 2,
          icon: 'b-note',
          semanticsLabel: 'Your note: ${n.words}. Open it to play',
          trailing: const TkGoes(),
          onTap: () => unawaited(_open(n)),
        ),
    ],
  );

  /// A question's page (§25.3, drawing 4): the question, its taps, Answer by
  /// voice, Type it, and the quieter ways out.
  List<Widget> _asking(VoiceCommand c) {
    final t = TkTheme.tokens(context);
    final open = widget.onOpenPath;
    final question = c.question.isNotEmpty ? c.question : (c.reason.isNotEmpty ? c.reason : 'What did you say?');
    final action = c.j['action'] as String? ?? '';
    final failed = _spoken != null && _spokenFailed;
    return [
      Padding(
        padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Semantics(header: true, child: Text(question, style: tkOpenType(question, size: question.length < 90 ? 27 : 22, lineHeight: 1.2, color: t.text))),
            if (c.choices.isNotEmpty) ...[
              const SizedBox(height: 16),
              TkAnswers(
                label: 'Answers',
                enabled: !_busy,
                strong: true,
                answers: [
                  for (final ch in c.choices) (ch.label, () => unawaited(_post('answer', {'value': ch.value}))),
                ],
              ),
            ],
          ],
        ),
      ),
      if (failed)
        Semantics(
          liveRegion: true,
          child: TkListRow(title: 'Your answer wasn’t sent', sub: 'Kept here until it goes.', icon: 'b-alert', iconColor: TkLook.of(context).orangeInk),
        ),
      Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          tkOnLine(
            failed
                ? TkCta(label: 'Try again', onTap: _busy ? null : () => unawaited(_sendSpoken()))
                : TkCta(label: _spoken != null ? 'Sending your answer…' : 'Answer by voice', icon: 'b-mic', onTap: _busy || _spoken != null ? null : () => unawaited(_answerByVoice())),
          ),
          const SizedBox(height: 12),
          _words([
            if (failed) _act('Answer by voice again', () => unawaited(_answerByVoice())),
            _act('Type it', () => unawaited(_typeIt())),
          ]),
        ],
      ),
      TkSection(
        title: 'Or',
        inset: 56,
        children: [
          TkListRow(title: 'Change what I heard', sub: 'Read again as you put it', icon: 'b-swap', onTap: _busy ? null : _changeWords),
          if (open != null) TkListRow(title: 'Do it myself', sub: voiceFillWords(action), icon: voiceFillIcon(action), trailing: const TkGoes(), onTap: () => open(voiceFillPath(action))),
          TkListRow(title: 'I did it myself', sub: 'Nothing more to do', icon: 'b-check', onTap: _busy ? null : () => unawaited(_post('filled'))),
          TkListRow(title: 'Just keep it', sub: 'As a note, nothing recorded', icon: 'b-note', onTap: _busy ? null : () => unawaited(_post('keep'))),
        ],
      ),
      TkQuiet(
        c.state == 'waiting'
            ? 'Nothing is recorded until you answer. No rush: I keep it and its recording until then.'
            : 'I’ll finish it when you answer. No rush: I keep it and its recording until then.',
      ),
    ];
  }

  /// Who and what it is about: opened, taken off, or joined by hand.
  Widget _aboutSection(VoiceCommand c, {required bool sorts}) => TkSection(
      title: 'About',
      inset: 56,
      empty: 'Nothing in particular. Notes still turn up in a search.',
      children: [
        for (final l in c.links)
          TkListRow(
            title: l.name,
            titleLines: 2,
            sub: voiceLinkWords(l.kind),
            // People and businesses by their letters, a product by
            // its icon.
            letters: l.kind == 'product' ? null : l.name,
            icon: l.kind == 'product' ? voiceLinkIcon(l.kind) : null,
            onTap: () => unawaited(_about(l)),
            // Remove is heard and pressed on its own.
            merge: !(sorts && (l.kind == 'customer' || l.kind == 'product')),
            trailing: sorts && (l.kind == 'customer' || l.kind == 'product')
                ? TkInWords(label: 'Remove', semantics: 'Remove ${l.name}', size: 15, danger: true, room: const EdgeInsets.symmetric(vertical: 8), onTap: _busy ? null : () => unawaited(_link(l, remove: true)))
                : const TkGoes(),
          ),
        if (c.aboutOn != null) TkListRow(title: voiceDayWords(c.aboutOn!), sub: 'The day it is about', icon: 'b-calendar'),
        if (sorts) TkListRow(title: 'Join it to a customer or product', titleLines: 2, sub: 'What it is about, chosen by hand', icon: 'b-plus', trailing: const TkGoes(), onTap: _busy ? null : () => unawaited(_join())),
      ],
    );

  /// The recording, last on the page: saved or shared by whoever may play
  /// it, and, for those who sort it ([sorts]), deleted, its words kept; over
  /// a note's own Delete.
  Widget _recording(VoiceCommand c, {bool sorts = true, bool note = false}) => TkSection(
    inset: 56,
    children: [
      if (c.hasRecording)
        TkListRow(
          title: _shareWords,
          sub: c.parts > 1 ? 'All ${c.parts} things said in it' : 'Send it, or keep it on this phone',
          icon: 'b-share',
          onTap: () => unawaited(_shareRecording()),
        ),
      if (c.hasRecording && sorts) TkListRow(title: 'Delete the recording', sub: 'Its words stay', icon: 'b-trash', onTap: _deleteRecording),
      if (note) TkListRow(title: c.state == 'note' ? 'Delete the note' : 'Delete it', sub: 'Its words and recording go', icon: 'b-trash', danger: true, onTap: _deleteNote),
    ],
  );

  /// A school reminder held for Send (V4 drawing 4): who it goes to, the
  /// children and what they owe, the message as it will go; Send, Don't
  /// send, Change it.
  Widget _reminder(VoiceCommand c) => TkPageScreen(
    title: 'Reminder',
    backLabel: 'Back to voice',
    description: 'A reminder you said by voice, held for Send as every message is. Nothing goes until you send it.',
    hero: _heard(c),
    children: [
      VoiceReminderBody(command: c, onChange: _busy ? null : _changeWords),
      Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          tkOnLine(TkCta(label: 'Send', icon: 'b-send', onTap: _busy ? null : () => unawaited(_post('send')))),
          const SizedBox(height: 12),
          _words([_act('Don’t send', () => unawaited(_post('dont-send')), danger: true, semantics: 'Don’t send the reminder')]),
        ],
      ),
      const TkQuiet('Reminders by voice wait for Send, as every message does.'),
      if (c.hasRecording) _recording(c),
    ],
  );

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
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
    final run = c.action == 'auto.run';
    // Nothing to do on a payment said: it is let go, not still ready.
    final letGo = c.state == 'nothing' && RegExp('^ready to ', caseSensitive: false).hasMatch(c.line);
    final did = letGo ? (what: 'Let go, nothing was paid', who: c.line.split('\n').first.replaceFirst(RegExp('^ready to ', caseSensitive: false), ''), amount: '', state: '') : voiceMade(c.line);

    // Someone else's (D11): seen and played, sorted only by who said it or
    // who manages the business.
    final sorts = c.canSort;
    // The one thing to do next, and the others in words.
    final (String, String?, VoidCallback)? cta = !sorts
        ? null
        : switch (c.state) {
            'held' => (c.heldWords.$1, run ? null : 'b-send', () => unawaited(_post('send'))),
            'needs_photo' when deliveryId.isNotEmpty => ('Take the photo', 'b-camera', () => unawaited(_openDelivery(deliveryId, photo: true))),
            'ready_to_pay' when madeId != null => (did.amount.isEmpty || voicePayRanOut(c) ? voicePayWords(c) : 'Pay ${did.amount}', null, () => unawaited(_pay())),
            _ when c.continued == 'web' && open != null => ('Open the chat', null, () => open(voiceTaskiemChatPath)),
            _ when twice => ('It was said twice: fine', null, () => unawaited(_post('seen'))),
            _ => null,
          };
    final words = <Widget>[
      if (sorts) ...[
        if (c.state == 'ready_to_pay') _act('Change the words', _changeWords),
        if (c.state == 'held') _act('Change first', _changeWords),
        if (c.state == 'held') _act(c.heldWords.$2, () => unawaited(_post('dont-send')), danger: true),
        if (c.state == 'answered') _act('Just keep it', () => unawaited(_post('keep'))),
        if (c.state == 'ready_to_pay') _act('Nothing to do', () => unawaited(_post('nothing')), quiet: true),
        if (c.state == 'nothing') _act('Keep it as a note', () => unawaited(_post('keep'))),
        if (c.j['can_undo'] == true) _act(voiceUndoWords(madeKind), _undo, danger: true),
        if (voiceCanSayWrong(c)) _act('Wrong one?', () => unawaited(_wrong())),
      ],
    ];
    final business = delivery?.business.isNotEmpty == true ? delivery!.business : null;
    final note = switch (c.state) {
      _ when !sorts => '${c.byName.isEmpty ? 'Someone else' : c.byName} said it: only they, or who manages the business, can change or undo it.',
      'held' when run => 'Nothing runs until you tap Run. Don’t run leaves it.',
      'held' when made => 'It is made; only its message waits for Send. Don’t send keeps it, unsent.',
      'held' => 'Nothing is made or sent until you send it. Don’t send makes nothing.',
      'ready_to_pay' when voicePayRanOut(c) => 'A payment you say waits 1 hour. Nothing was sent.',
      'ready_to_pay' => 'Paying asks for your PIN.',
      'needs_photo' => '${business ?? 'The business'} asks for a photo: nothing is done until it is taken.',
      'recorded' when madeKind == 'delivery_step' => 'The customer was told at once, so there is no Undo. Wrong one? tells ${business ?? 'the business'}, which puts it right.',
      _ when twice => 'Both were recorded. If one is wrong, change it where it was recorded.',
      'answered' when c.answer != null => 'Only shown: nothing is recorded when you ask.',
      _ => null,
    };
    final asking = sorts && c.answerable;
    final answered = c.state == 'answered' && c.answer != null;
    // An answer out of the notes is said over them, not as something done.
    final fromNotes = c.state == 'answered' && _fromNotes.isNotEmpty;
    final mayDelete = sorts && (c.state == 'note' || c.state == 'nothing');
    return PopScope(
      canPop: _spoken == null,
      onPopInvokedWithResult: (popped, _) {
        if (!popped) unawaited(_leave());
      },
      child: TkPageScreen(
        title: voiceTitle(c),
        backLabel: 'Back to voice',
        description: 'What you said to Taskiem, and what I did with it. The recording is kept for the business\'s keeping time; its words stay.',
        hero: _heard(c, asking: asking),
        children: [
          if (asking)
            ..._asking(c)
          else ...[
            if ((c.question.isNotEmpty || c.reason.isNotEmpty) && c.toSortState)
              c.question.isNotEmpty
                  ? Padding(
                      padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
                      child: Semantics(header: true, child: Text(c.question, style: tkOpenType(c.question, size: c.question.length < 90 ? 27 : 22, lineHeight: 1.2, color: TkTheme.tokens(context).text))),
                    )
                  : TkListRow(title: c.reason, titleLines: 3, icon: 'b-alert', iconColor: TkLook.of(context).orangeInk),
            if (c.state == 'note')
              _aboutSection(c, sorts: sorts)
            else if (c.state == 'needs_photo' && delivery != null && delivery.ref.isNotEmpty)
              TkSection(
                title: 'Waiting for the photo',
                inset: 56,
                children: [
                  TkListRow(
                    title: delivery.ref,
                    sub: [delivery.business, delivery.area].where((w) => w.isNotEmpty).join(' · '),
                    subLines: 2,
                    icon: 'b-bike',
                    trailing: const TkGoes(),
                    onTap: () => unawaited(_openDelivery(deliveryId)),
                  ),
                ],
              )
            else if (c.line.isNotEmpty && !answered && !fromNotes && _parts.length < 2)
              TkSection(
                title: switch (c.state) {
                  'held' => run ? 'Runs when you tap Run' : (made ? 'Made, not sent yet' : 'Will be made when you send'),
                  'ready_to_pay' => 'Waiting for your PIN',
                  'waiting' => 'Will be recorded when you answer',
                  _ => 'What I did',
                },
                inset: 56,
                children: [
                  // What was made as a row: what, who, its amount at the end
                  // (the review, 22 December 2026), the line whole when it is
                  // of another shape.
                  () {
                    final go = madeKind == 'delivery_step' && deliveryId.isNotEmpty
                        ? () => unawaited(_openDelivery(deliveryId))
                        : (madePath != null && open != null && c.state != 'undone' ? () => open(madePath) : null);
                    return TkListRow(
                      title: did.what,
                      // "Ready to pay" is the page's own title.
                      sub: [if (did.who != 'ready to pay') did.who, if (c.state != 'held') did.state].where((w) => w.isNotEmpty).join(' · '),
                      amount: did.amount.isEmpty ? null : did.amount,
                      semanticsLabel: letGo || did.what == c.line ? null : c.line,
                      titleLines: 4,
                      icon: switch (c.state) {
                        'held' => run ? 'b-flow' : (c.action == 'money.invoice' ? 'b-receipt' : 'b-send'),
                        'ready_to_pay' => 'b-bank',
                        'waiting' => 'b-clock',
                        'undone' => 'b-refund',
                        'nothing' => 'b-note',
                        'dont_send' => 'b-x-ring',
                        _ => 'b-check-ring',
                      },
                      trailing: go == null ? null : const TkGoes(),
                      onTap: go,
                    );
                  }(),
                ],
              ),
            if (c.state == 'nothing' && (sorts || c.links.isNotEmpty)) _aboutSection(c, sorts: sorts),
            if (answered) ..._answer(c) else if (_fromNotes.isNotEmpty) _notes(lead: fromNotes && c.line.isNotEmpty ? [c.line] : const []),
            if (cta != null || words.isNotEmpty)
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (cta != null) tkOnLine(TkCta(label: cta.$1, icon: cta.$2, onTap: _busy ? null : cta.$3)),
                  if (cta != null && words.isNotEmpty) const SizedBox(height: 12),
                  if (words.isNotEmpty) _words(words),
                ],
              ),
            if (note != null) TkQuiet(note),
          ],
          if (_parts.length > 1)
            TkSection(
              title: '${_parts.length} things in this voice note',
              inset: 56,
              children: [
                for (final p in _parts)
                  TkListRow(
                    title: voicePartTitle(p),
                    titleLines: 3,
                    sub: [if (p.id == c.id) 'This one', voiceStateWords(p)].join(' · '),
                    icon: voicePartIcon(p),
                    waits: p.canSort && p.answerable,
                    trailing: p.id == c.id ? null : (p.canSort && p.answerable ? const _Answer() : const TkGoes()),
                    onTap: p.id == c.id ? null : () => unawaited(_open(p)),
                  ),
              ],
            ),
          if (mayDelete)
            TkSection(
              title: 'Do something with it',
              inset: 56,
              children: [
                TkListRow(title: 'Make it into something', sub: 'A debt, a task or a reminder, with what you said', subLines: 2, icon: 'b-bolt', trailing: const TkGoes(), onTap: _busy ? null : () => unawaited(_makeInto())),
                TkListRow(title: 'Change the words', sub: 'Read again as you put them', icon: 'b-swap', trailing: const TkGoes(), onTap: _busy ? null : () => unawaited(_changeWords())),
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
                    titleLines: 3,
                    sub: [whenWords(m.saidAt, widget.now()), voiceStateWords(m)].join(' · '),
                    subLines: 2,
                    icon: m.reading ? 'b-clock' : voiceIcon(m),
                    trailing: const TkGoes(),
                    onTap: () => unawaited(_open(m)),
                  ),
              ],
            ),
          if (c.hasRecording || mayDelete) _recording(c, sorts: sorts, note: mayDelete),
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

/// "Answer" at the end of a part that asks: the row's tap does it.
class _Answer extends StatelessWidget {
  const _Answer();

  @override
  Widget build(BuildContext context) => Text('Answer', style: tkText(size: 15.5, weight: 600, color: TkLook.of(context).accent));
}

/// An answer's line's icon, by what it counts.
String voiceAnswerIcon(String line) {
  final l = line.toLowerCase();
  if (RegExp(r'\bsales?\b|\bsold\b').hasMatch(l)) return 'b-cart';
  if (RegExp(r'\bpayments?\b|\bpaid\b|came in').hasMatch(l)) return 'b-money-in';
  if (RegExp(r'\bspent\b|went out|\bexpenses?\b').hasMatch(l)) return 'b-money-out';
  if (RegExp(r'\binvoices?\b|\bowes?\b|\bowed\b').hasMatch(l)) return 'b-receipt';
  return 'b-list';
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
  _ => p.reading ? 'b-clock' : 'b-check-ring',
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
  'owing' => 'See your debtors',
  'stock' => 'See your stock',
  'orders' => 'See your orders',
  'bookings' => 'See your bookings',
  'riders' => 'See your riders',
  'bills' => 'See your bills',
  _ => 'See more',
};

/// The words a note is made into something with (§25.2), to be put as
/// they should be read: "Ada Obi owes ", "Tell Sam to …", "Remind me on
/// 1 January: …". With no name known, the place for one is left open
/// ([voiceMakeLacks] says so). Each is words the server makes one of.
String voiceMakeStart(String what, VoiceCommand note, DateTime now) {
  String named(String kind) => note.links.where((l) => l.kind == kind).map((l) => l.name).firstOrNull ?? '';
  // "note" itself is not part of what to do.
  final rest = note.words.replaceFirst(RegExp(r'^\s*(?:please\s+)?(?:make\s+a\s+note|take\s+note|note\s+am|note|remember|keep\s+this)\b(?:\s+(?:that|to\s+self))?[\s,.:-]*', caseSensitive: false), '').trim();
  final words = rest.isEmpty ? note.words : rest;
  if (what == 'debt') return '${named('customer')} owes ';
  if (what == 'task') return 'Tell ${named('staff')} to $words';
  // The day it is about, unless that has gone. No weekday: it would be read
  // as the day, and the date left in the words.
  final d = note.aboutOn;
  return d != null && DateTime(d.year, d.month, d.day).isAfter(DateTime(now.year, now.month, now.day))
      ? 'Remind me on ${voiceDayWords(d).split(' ').skip(1).join(' ')}: $words'
      : 'Remind me to $words';
}

/// What the words still lack to make one: whose name, and where in them it
/// goes.
({int at, String hint})? voiceMakeLacks(String words) {
  if (RegExp(r'^\s*owes\b', caseSensitive: false).hasMatch(words)) return (at: 0, hint: 'Put who owes you first: “Bisi owes 3,000”.');
  if (RegExp(r'^\s*tell\s+to\b', caseSensitive: false).hasMatch(words)) return (at: 5, hint: 'Put who does it after “Tell”: “Tell Sam to …”.');
  return null;
}

/// Change the words: typed as they should have been heard, read again.
class VoiceWordsSheet extends StatefulWidget {
  const VoiceWordsSheet({super.key, required this.words, this.title = 'Change the words', this.crumb = 'Read again as you put them', this.action = 'Read it', this.label = 'What was said', this.quote = '', this.type = false, this.lacks});

  /// Opened to type in: the box has the keyboard at once.
  final bool type;
  final String words;

  /// What was said, under the box: the note it is made from.
  final String quote;
  final String title, crumb, action, label;

  /// What the words still lack, said under them; nothing goes until they
  /// have it.
  final ({int at, String hint})? Function(String words)? lacks;

  @override
  State<VoiceWordsSheet> createState() => _VoiceWordsSheetState();
}

class _VoiceWordsSheetState extends State<VoiceWordsSheet> {
  late final _words = TextEditingController(text: widget.words);
  ({int at, String hint})? get _lacks => widget.lacks?.call(_words.text);

  @override
  void initState() {
    super.initState();
    // The cursor where the words are still to go.
    if (widget.lacks?.call(widget.words) case final l?) _words.selection = TextSelection.collapsed(offset: l.at);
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
    fit: true,
    action: widget.action,
    onAction: _words.text.trim().isEmpty || _lacks != null ? null : () => Navigator.of(context).pop(_words.text.trim()),
    second: 'Cancel',
    secondUnder: true,
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: widget.label,
            // Three lines: an answer may be a sentence, and a long box has the
            // microphone for typing by voice.
            child: TkTextBox(controller: _words, autofocus: widget.type, lines: 3, height: 92, size: 15),
          ),
        ],
      ),
      if (_lacks case final l?) Padding(padding: const EdgeInsets.only(top: 12), child: TkQuiet(l.hint)),
      if (widget.quote.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 12), child: TkQuiet('You said: “${widget.quote}”')),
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

/// A command's line as a row, whatever its shape: [voiceLineParts], else
/// "Sale recorded: 2 rice, ₦9,000" (its amount at the end) or "₦40,000 to
/// Dele Foods" (who, then the amount), else the line whole.
({String what, String who, String amount, String state}) voiceMade(String line) {
  if (voiceLineParts(line) case final p?) return p;
  final end = RegExp(r'^(.+), (−?₦[\d,]*\d(?:\.\d+)?)(?:: (.+))?$').firstMatch(line);
  if (end != null) return (what: end[1]!, who: '', amount: end[2]!, state: end[3] ?? '');
  final to = RegExp(r'^(₦[\d,]*\d(?:\.\d+)?) to ([^,]+)(?:, (.+))?$').firstMatch(line);
  if (to != null) return (what: to[2]!, who: to[3] ?? '', amount: to[1]!, state: '');
  // A run of an automation: its version and where, under its name.
  final run = RegExp(r'^(.+?) \(version (\d+)\) in (\w+)\??$').firstMatch(line);
  if (run != null) return (what: run[1]!, who: 'Version ${run[2]} · in ${run[3]}', amount: '', state: '');
  return (what: line, who: '', amount: '', state: '');
}
