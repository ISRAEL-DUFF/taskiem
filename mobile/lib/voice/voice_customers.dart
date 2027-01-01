// Customers and parents by voice (docs/spec/voice.md §35, V7): a customer's
// voice note is kept to play back (D24) and put in words; their own
// questions are answered at once from their own records; an order or a
// promise to pay said by voice waits as a card for staff, never made on its
// own. Here: what a message carries about it (`voice`, `suggested_order`,
// `suggested_plan`, `answer`), the voice note's bubble on either side, the
// cards, the quiet lines, and Settings › Voice › Customers' voice notes.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ChatAttachment;
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../chat/attachments.dart' show ChatFiles, VoicePlayer;
import '../chat/door.dart' show doorFileMessage;
import '../chat/thread.dart' show BubbleFrame;
import '../chat/words.dart' show naira;
import '../kit/forms.dart' show TkSwitch, errorWords;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/motion.dart' show TkIn;
import '../kit/slip.dart';
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show TkGoes, TkQuiet;
import '../kit/open_settings.dart' show TkEndWords, showTkPick;
import '../kit/open_voice.dart' show TkToldWords;
import '../kit/page.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_queue.dart' show voiceClock, voiceSettingsSaved;

String _s(Object? v) => v is String ? v : '';
int _i(Object? v) => (v as num?)?.toInt() ?? 0;
Map<String, dynamic>? _m(Object? v) => v is Map ? v.cast<String, dynamic>() : null;
List<Map<String, dynamic>> _maps(Object? v) => [
  for (final x in (v is List ? v : const []))
    if (x is Map) x.cast<String, dynamic>(),
];

const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const _days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

/// A day as the drawings say it: "6 Jan".
String voiceDay(DateTime d) => '${d.day} ${_months[d.month - 1]}';

/// A day with its weekday: "Fri 12 Dec".
String voiceWeekday(DateTime d) => '${_days[d.weekday - 1]} ${d.day} ${_months[d.month - 1]}';

DateTime? _date(Object? v) => v is String && v.isNotEmpty ? DateTime.tryParse(v) : null;

/// A customer's voice note, as the message carries it (`voice`): how long,
/// the words, where it stands (`reading`, `answered`, `to_business`,
/// `not_worded`, `nothing_heard`), kept until when (null once gone),
/// whether the one reading may play it, the answer sent at once, and on
/// the customer's side the quiet line when it went to the business.
class VoiceNote {
  const VoiceNote({required this.seconds, required this.words, this.state = '', this.keptUntil, this.playable = false, this.answered = '', this.quiet = '', this.deletedByCustomer = false, this.tooLong = false});
  final int seconds;
  final String words;
  final String state;

  /// Until when it is kept, as the server says now: it moves with the
  /// business's keeping time, and is null once the recording is gone.
  final DateTime? keptUntil;
  final bool playable;
  final String answered;

  /// The customer deleted the recording (DELETE on WhatsApp, or Delete in
  /// the app: `deleted_by: customer`); the words stay.
  final bool deletedByCustomer;

  /// Not put in words because it is over a minute long.
  final bool tooLong;

  /// "Sent to Bola Stores: they answer this one themselves." (the
  /// customer's side, only when it went to the business).
  final String quiet;

  static VoiceNote? of(Object? j) {
    final m = _m(j);
    if (m == null) return null;
    return VoiceNote(
      seconds: _i(m['seconds']),
      words: _s(m['words']).trim(),
      state: _s(m['state']),
      keptUntil: _date(m['kept_until']),
      playable: m['playable'] == true,
      answered: _s(m['answered']).trim(),
      quiet: _s(m['quiet']).trim(),
      deletedByCustomer: _s(m['deleted_by']) == 'customer',
      tooLong: m['too_long'] == true,
    );
  }

  /// "kept to 6 Jan" while it can be played, as the server says; else
  /// "not kept", or "recording deleted by the customer".
  String get keptWords => deletedByCustomer
      ? 'recording deleted by the customer'
      : (playable && keptUntil != null ? 'kept to ${voiceDay(keptUntil!)}' : 'not kept');

  /// Still being put in words.
  bool get reading => state == 'reading';

  /// Not put in words: kept, over the month's voice minutes.
  bool get unworded => state == 'not_worded' || (words.isEmpty && state.isEmpty);
}

/// One line of an order said by voice.
typedef VoiceOrderLine = ({String name, int qty, int priceKobo, String productId});

/// An order in a customer's words (`suggested_order`), read into an order
/// draft (`draft_id`): nothing is ordered until staff tap Make the order.
class VoiceOrder {
  const VoiceOrder({required this.lines, this.delivery = '', this.totalKobo = 0, this.draftId = '', this.ready = true, this.made = '', this.version});
  final List<VoiceOrderLine> lines;
  final String delivery;
  final int totalKobo;

  /// The draft's version as shown: Make the order sends it back, and the
  /// server refuses it when the draft changed since (`draft_changed`).
  final int? version;

  /// The order draft it was read into (the order form above the box).
  final String draftId;

  /// It can be made as it stands; false while a line waits on a question
  /// (Change it).
  final bool ready;

  /// Made: the order's reference.
  final String made;

  static VoiceOrder? of(Object? j) {
    final m = _m(j);
    if (m == null) return null;
    final lines = [for (final l in _maps(m['lines'])) (name: _s(l['name']), qty: _i(l['qty']) == 0 ? 1 : _i(l['qty']), priceKobo: _i(l['price_kobo']), productId: _s(l['product_id']))];
    if (lines.isEmpty) return null;
    final total = _i(m['total_kobo']);
    final made = _m(m['made']);
    return VoiceOrder(
      lines: lines,
      delivery: _s(m['delivery']),
      totalKobo: total > 0 ? total : lines.fold(0, (a, l) => a + l.qty * l.priceKobo),
      draftId: _s(m['draft_id']),
      ready: m['ready'] != false,
      made: made == null ? '' : (_s(made['reference']).isEmpty ? 'made' : _s(made['reference'])),
      version: m['version'] is num ? (m['version'] as num).toInt() : null,
    );
  }
}

/// A promise to pay in a parent's words (`suggested_plan`): the payment
/// plan is made only when the bursar taps Record the promise.
class VoicePlan {
  const VoicePlan({required this.studentId, required this.parts, this.student = '', this.owedKobo = 0, this.planId = ''});
  final String studentId;
  final String student;
  final int owedKobo;
  final List<({int amountKobo, DateTime? on})> parts;

  /// Recorded: the plan it became.
  final String planId;

  static VoicePlan? of(Object? j) {
    final m = _m(j);
    if (m == null) return null;
    final parts = [for (final p in _maps(m['parts'])) (amountKobo: _i(p['amount_kobo']), on: _date(p['on']))];
    if (parts.isEmpty) return null;
    final made = _m(m['made']);
    return VoicePlan(
      studentId: _s(m['student_id']),
      student: _s(m['student_name']),
      owedKobo: _i(m['owed_kobo']),
      parts: parts,
      planId: made == null ? '' : (_s(made['plan_id']).isEmpty ? 'made' : _s(made['plan_id'])),
    );
  }

  /// Each part's day and amount: "Fri 12 Dec", "The week after"; no day
  /// where none was said.
  List<(String, int)> get days => [
    for (var i = 0; i < parts.length; i++)
      (
        parts[i].on == null
            ? ''
            : i > 0 && parts[i - 1].on != null && _dayOnly(parts[i].on!).difference(_dayOnly(parts[i - 1].on!)).inDays == 7
            ? 'The week after'
            : voiceWeekday(parts[i].on!),
        parts[i].amountKobo,
      ),
  ];
}

DateTime _dayOnly(DateTime d) => DateTime.utc(d.year, d.month, d.day);

/// What a voice note, an order or a promise adds to a message, on either
/// side, read from the message as the server sent it (the app's API model
/// does not carry these).
class VoiceParts {
  const VoiceParts({this.voice, this.order, this.plan, this.answer, this.answered = '', this.json = const {}});
  final VoiceNote? voice;
  final VoiceOrder? order;
  final VoicePlan? plan;

  /// The business's answer at once, on the customer's side (a card of
  /// type `answer`).
  final VoiceAnswer? answer;

  /// A typed question answered at once (the business's side).
  final String answered;

  /// The parts as sent, kept with the message on the phone.
  final Map<String, dynamic> json;

  static const keys = ['voice', 'suggested_order', 'suggested_plan', 'answered'];

  /// Null when the message has none of them.
  static VoiceParts? of(Object? message) {
    final m = _m(message);
    if (m == null) return null;
    final p = VoiceParts(
      voice: VoiceNote.of(m['voice']),
      order: VoiceOrder.of(m['suggested_order']),
      plan: VoicePlan.of(m['suggested_plan']),
      answer: VoiceAnswer.of(m['card']),
      answered: _s(m['answered']).trim(),
      json: {for (final k in keys) if (m[k] != null) k: m[k]},
    );
    return p.voice == null && p.order == null && p.plan == null && p.answer == null && p.answered.isEmpty ? null : p;
  }

  /// The messages of a page as sent, by id, with what they add.
  static Map<String, VoiceParts> ofPage(Object? page) {
    final out = <String, VoiceParts>{};
    for (final m in _maps(_m(page)?['messages'])) {
      final p = of(m);
      if (p != null) out[_s(m['id'])] = p;
    }
    return out;
  }
}

/// The business's answer at once, drawn as a card in the customer's own
/// app (a message's `card` of type `answer`): its title ("Order R-1042 ·
/// Ready", "You owe ₦12,500"), its lines ("With Bola Stores", "Total
/// ₦9,000 · paid ₦9,000"), the order's state or `owed`, and Track it or
/// Pay with where it goes.
class VoiceAnswer {
  const VoiceAnswer(this.j);
  final Map<String, dynamic> j;

  static VoiceAnswer? of(Object? v) {
    final m = _m(v);
    return m == null || m['type'] != 'answer' ? null : VoiceAnswer(m);
  }

  String get title => _s(j['title']);
  List<String> get lines => [
    for (final l in (j['lines'] is List ? j['lines'] as List : const []))
      if (l is String && l.trim().isNotEmpty) l.trim(),
  ];
  String get status => _s(j['status']);
  bool get owed => status == 'owed';
  int get totalKobo => _i(j['total_kobo']);
  String get url => _s(j['url']);
  String get label => _s(j['label']);
}

/// A line of an answer as a row: "With Bola Stores" → With | Bola Stores;
/// "INV-0042 · 2 Dec ₦8,000" → INV-0042 · 2 Dec | ₦8,000; else the line.
({String label, String value, bool figure}) answerRow(String line) {
  final named = RegExp(r'^(With|To|From|Total|Paid|Due|Rider|Delivery)\s+(.+)$').firstMatch(line);
  if (named != null) return (label: named[1]!, value: named[2]!, figure: false);
  final money = RegExp(r'^(.+?)\s+(-?₦[\d,]+(?:\.\d+)?)$').firstMatch(line);
  if (money != null) return (label: money[1]!, value: money[2]!, figure: true);
  return (label: line, value: '', figure: false);
}

/// Play for a customer's voice note: its own file in the app (the
/// thread's [files], when the message has one), else the recording kept
/// for it ([kept]).
Widget customerVoicePlayer({
  required String id,
  required bool mine,
  required DateTime at,
  required VoiceNote voice,
  required String label,
  ChatAttachment? attachment,
  required ChatFiles files,
  required ChatFiles kept,
}) {
  final own = attachment != null && attachment.kind == 'voice';
  final a = own ? attachment : const ChatAttachment(kind: 'voice', size: 0, type: 'audio/ogg', name: 'Voice note');
  return Padding(
    padding: const EdgeInsets.symmetric(vertical: 2),
    child: VoicePlayer(m: doorFileMessage(id: id, mine: mine, a: a, at: at), files: own ? files : kept, label: label, width: 236, seconds: voice.seconds),
  );
}

/// The server's words when Make the order was refused because the draft
/// changed since the card was shown (409 `draft_changed`), else null.
String? voiceDraftChanged(Object e) {
  if (e is! ApiError || e.status != 409 || (e.body['error'] ?? e.body['code']) != 'draft_changed') return null;
  final m = e.body['message'];
  return m is String && m.trim().isNotEmpty ? m.trim() : 'This order changed since it was shown: look at it again, then make it.';
}

/// The once-only line of a thread (`kind: notice`): "Voice notes you send
/// are kept 30 days so Mama Put can play them back."
class ThreadNoticeLine extends StatelessWidget {
  const ThreadNoticeLine({super.key, required this.text});
  final String text;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(24, 8, 24, 6),
      child: Text(text, textAlign: TextAlign.center, style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted)),
    );
  }
}

/// A voice note in its bubble, on either side: Play (the kept recording),
/// the words in quotes, and under them how long it is kept, or the answer
/// sent at once (staff), or that it was not put in words.
class VoiceNoteBubble extends StatelessWidget {
  const VoiceNoteBubble({super.key, required this.voice, required this.mine, required this.first, required this.last, required this.stamp, this.player, this.staff = false, this.name});
  final VoiceNote voice;
  final bool mine;
  final bool first;
  final bool last;
  final Widget stamp;

  /// Play, when it can be played here.
  final Widget? player;

  /// The business's side: kept until, and the answer sent at once.
  final bool staff;

  /// Who of the business sent it, over it.
  final Widget? name;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final meta = mine ? t.chatOutMeta : t.muted;
    final kept = 'Voice note · ${voice.keptWords}';
    final play = voice.playable ? ', so play it' : '';
    final foot = !staff
        ? (voice.reading ? 'Putting it in words…' : (voice.state == 'nothing_heard' ? 'Nothing heard' : ''))
        : voice.answered.isNotEmpty
        ? ['Answered at once: ${answeredShort(voice.answered)}', if (voice.deletedByCustomer) voice.keptWords].join(' · ')
        : voice.reading
        ? '$kept · putting it in words…'
        : voice.state == 'nothing_heard'
        ? '$kept · nothing heard'
        : voice.unworded && voice.tooLong
        ? '$kept · not put in words: it is over a minute long$play'
        : voice.words.isEmpty && voice.state == 'to_business'
        ? '$kept · it could not be put in words$play'
        : voice.unworded
        ? '$kept · not put in words: this month’s voice minutes are used up'
        : kept;
    return BubbleFrame(
      mine: mine,
      first: first,
      last: last,
      stamp: stamp,
      inline: false,
      children: [
        ?name,
        if (player != null)
          player!
        else
          // Not kept here (voice off when it came, or past its keeping):
          // how long it was, without Play.
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 4),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                TkIcon('b-mic', size: 16, color: meta),
                const SizedBox(width: 6),
                Text('Voice note${voice.seconds > 0 ? ' · ${voiceClock(voice.seconds)}' : ''}', style: tkText(size: 13, color: meta)),
              ],
            ),
          ),
        if (voice.words.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 2), child: Text('“${voice.words}”', style: tkText(size: 15, lineHeight: 1.4, color: t.text))),
        if (foot.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 4), child: Text(foot, style: tkText(size: 12.5, lineHeight: 1.35, color: meta))),
      ],
    );
  }
}

/// A slip for staff, clipped under the customer's voice note: what it is,
/// its lines, and its answers in words under the seam.
class _StaffSlip extends StatelessWidget {
  const _StaffSlip({required this.title, required this.lines, required this.answers});
  final String title;
  final List<Widget> lines;
  final List<TkSlipAnswer> answers;

  @override
  Widget build(BuildContext context) => TkSlipFrame(
    label: title,
    width: 308,
    child: Padding(
      padding: const EdgeInsets.only(left: 8, bottom: 4),
      child: TkSlipClip(
        child: TkSlipGrow(
          child: TkSlip(
            under: answers.isEmpty ? null : TkSlipStub([TkSlipAnswers(answers, start: true)]),
            child: Padding(
              padding: const EdgeInsets.only(left: 20),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                mainAxisSize: MainAxisSize.min,
                children: [Text(title, style: tkText(size: 13, lineHeight: 1.35, color: TkTheme.tokens(context).muted)), const SizedBox(height: 3), ...lines],
              ),
            ),
          ),
        ),
      ),
    ),
  );
}

/// Done with it, in green, its tick popping in as it is done.
class _Done extends StatelessWidget {
  const _Done(this.words);
  final String words;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 6),
    child: TkIn(
      duration: const Duration(milliseconds: 260),
      dy: 4,
      child: TkSlipSays('b-check', words, ink: TkLook.of(context).accent, live: true),
    ),
  );
}

/// *An order in their words* (§35 drawing 3): each thing asked for with its
/// price, where to, the total. Make the order makes it through the staff's
/// own order path; Change it opens the order form filled. Nothing is ordered
/// until one is tapped.
class VoiceOrderCard extends StatelessWidget {
  const VoiceOrderCard({super.key, required this.order, this.onMake, this.onChange, this.busy = false});
  final VoiceOrder order;
  final VoidCallback? onMake;
  final VoidCallback? onChange;
  final bool busy;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final o = order;
    final made = o.made.isNotEmpty;
    final plain = tkText(size: 14.8, lineHeight: 1.32, color: t.text);
    return _StaffSlip(
      title: 'An order in their words',
      lines: [
        for (final l in o.lines)
          if (l.priceKobo > 0)
            TkSlipLine('${l.qty} × ${l.name}', naira(l.qty * l.priceKobo))
          else
            Padding(padding: const EdgeInsets.symmetric(vertical: 4), child: Text('${l.qty} × ${l.name}', style: plain)),
        if (o.delivery.isNotEmpty) Padding(padding: const EdgeInsets.symmetric(vertical: 4), child: Text('Delivery to ${o.delivery}', style: plain)),
        if (o.totalKobo > 0) ...[const TkSlipRule(), TkSlipLine('Total', naira(o.totalKobo), strong: true)],
        if (made)
          _Done(o.made == 'made' ? 'Order made' : 'Order made: ${o.made}')
        else if (!o.ready)
          Padding(
            padding: const EdgeInsets.only(top: 4),
            child: Text('A line waits on a question: change it first', style: tkText(size: 14, weight: 580, lineHeight: 1.38, color: TkLook.of(context).orangeInk)),
          ),
      ],
      answers: [
        if (!made) slipAnswer('Change it', busy ? null : onChange, said: 'Change the order', quiet: o.ready),
        if (!made && o.ready) slipAnswer('Make the order', busy ? null : onMake),
      ],
    );
  }
}

/// *A promise to pay, in their words* (§35 drawing 9): Record the promise
/// makes the payment plan as the bursar would; Reply answers them.
class VoicePromiseCard extends StatelessWidget {
  const VoicePromiseCard({super.key, required this.plan, this.onRecord, this.onReply, this.busy = false});
  final VoicePlan plan;
  final VoidCallback? onRecord;
  final VoidCallback? onReply;
  final bool busy;

  @override
  Widget build(BuildContext context) => _StaffSlip(
    title: 'A promise to pay, in their words',
    lines: [
      if (plan.student.isNotEmpty) Text('For ${plan.student}', style: tkText(size: 16, weight: 620, lineHeight: 1.35, color: TkTheme.tokens(context).text)),
      for (final (day, kobo) in plan.days) TkSlipLine(day.isEmpty ? 'No day said' : day, naira(kobo)),
      if (plan.planId.isNotEmpty) const _Done('Recorded as a payment plan'),
    ],
    answers: [
      slipAnswer('Reply', busy ? null : onReply, said: 'Reply to them', quiet: plan.planId.isEmpty),
      if (plan.planId.isEmpty) slipAnswer('Record the promise', busy ? null : onRecord),
    ],
  );
}

/// In the customer's own app: what the business answered at once, a slip of
/// paper (§35 drawings 1 and 2): an order with whom and where, Track it; or
/// what they owe, each invoice, Pay.
class VoiceAnswerCard extends StatelessWidget {
  const VoiceAnswerCard({super.key, required this.answer, required this.business, this.onAction, required this.stamp});
  final VoiceAnswer answer;
  final String business;
  final VoidCallback? onAction;
  final Widget stamp;

  @override
  Widget build(BuildContext context) {
    final a = answer;
    final order = !a.owed;
    final title = a.title.isNotEmpty ? a.title : (order ? 'Your order' : 'You owe $business ${naira(a.totalKobo)}');
    final action = a.label.isNotEmpty ? a.label : (order ? 'Track it' : 'Pay ${naira(a.totalKobo)}');
    final (:label, :figure, :head) = answerHead(title);
    return TkSlipFrame(
      width: 312,
      label: 'Answered at once: $title',
      child: TkSlip(
        under: onAction == null ? null : TkSlipStub([TkSlipAnswers([slipAnswer(action, onAction, said: '$action: $title')], start: true)]),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            TkSlipTop(label: label, time: stamp, figure: figure, title: head, big: true),
            const SizedBox(height: 4),
            for (final l in a.lines)
              if (answerRow(l) case final r when r.value.isNotEmpty)
                TkSlipLine(r.label, r.value)
              else
                Padding(
                  padding: const EdgeInsets.symmetric(vertical: 4),
                  child: Text(l, style: tkText(size: 14.8, lineHeight: 1.32, color: TkTheme.tokens(context).text)),
                ),
            const SizedBox(height: 4),
            TkSlipSmall(order ? 'Answered at once, from your order' : 'Answered at once, from your invoices'),
          ],
        ),
      ),
    );
  }
}

/// An answer's title as its slip's top: "OR-5K2Q · on its way" is the order
/// and how it is, "You owe Bola Stores ₦12,500" whom and how much; any other
/// is said whole.
({String label, String figure, String head}) answerHead(String title) {
  final owe = RegExp(r'^(.+?)[:,]?\s+(₦[\d,]+(?:\.\d+)?)$').firstMatch(title);
  if (owe != null) return (label: owe[1]!, figure: owe[2]!, head: '');
  final order = RegExp(r'^(?:Order\s+)?([A-Z0-9]+-[A-Z0-9-]+)\s*·\s*(.+)$').firstMatch(title);
  if (order != null) {
    final how = order[2]!;
    return (label: 'Order · ${order[1]}', figure: '', head: '${how[0].toUpperCase()}${how.substring(1)}');
  }
  return (label: 'Answered at once', figure: '', head: title);
}

/// In the customer's own app, after a voice note that was not a question
/// about their own orders or invoices: it went to the business, who answer
/// it themselves (never sent on WhatsApp). A small line, not a card.
class VoiceSentToStaff extends StatelessWidget {
  const VoiceSentToStaff({super.key, required this.line});

  /// The server's words: "Sent to Bola Stores: they answer this one
  /// themselves."
  final String line;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Align(
      alignment: Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 330),
        margin: const EdgeInsets.only(top: 6),
        padding: const EdgeInsets.fromLTRB(9, 8, 13, 9),
        decoration: BoxDecoration(color: TkPaperLook.pill(context), borderRadius: BorderRadius.circular(16)),
        child: Semantics(
          container: true,
          liveRegion: true,
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              ExcludeSemantics(
                child: Container(
                  width: 27,
                  height: 27,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(color: look.accent.withValues(alpha: 0.14), shape: BoxShape.circle),
                  child: TkIcon('b-send', size: 15, color: look.accent),
                ),
              ),
              const SizedBox(width: 9),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(line, style: tkText(size: 13.8, weight: 580, lineHeight: 1.38, color: t.text)),
                    Text('Not a question about your orders or invoices', style: tkText(size: 13, lineHeight: 1.38, color: t.muted)),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Settings › Voice › Customers' voice notes (§35 drawing 4): kept to play
/// back for the business's own keeping time, what customers are told, their
/// own questions answered at once (on or off), everything else to staff,
/// and counted in the month's voice minutes.
class CustomerVoicePage extends StatefulWidget {
  const CustomerVoicePage({super.key, required this.auth, this.settings});
  final Auth auth;

  /// The voice settings as read already (GET /v1/voice/settings).
  final Map<String, dynamic>? settings;

  @override
  State<CustomerVoicePage> createState() => _CustomerVoicePageState();
}

/// What was answered, in short: its first sentence, without its links. The
/// whole answer is the next message.
String answeredShort(String s) {
  final first = s.replaceAll(RegExp(r'https?://\S+'), '').split('\n').firstWhere((l) => l.trim().isNotEmpty, orElse: () => '').split(RegExp(r'[.!?]\s')).first;
  final t = first.replaceFirst(RegExp(r'[\s.:,]+$'), '').trim();
  return t.length > 80 ? '${t.substring(0, 79).trimRight()}…' : t;
}

/// The business's name in the notice customers are given.
String customerVoiceNotice(int days, String business) => 'Voice notes you send are kept $days days so ${business.isEmpty ? 'we' : business} can play them back.';

class _CustomerVoicePageState extends State<CustomerVoicePage> {
  Map<String, dynamic>? _s;
  String? _error;
  bool _busy = false;

  bool get _manages => widget.auth.can('member.manage');

  @override
  void initState() {
    super.initState();
    _s = widget.settings;
    if (_s == null) unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final res = await widget.auth.transport.send('GET', '/v1/voice/settings');
      if (mounted && res is Map) setState(() => (_s = res.cast<String, dynamic>(), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _keep(int days) async {
    final pick = await showTkPick<String>(
      context,
      title: 'Keep customers’ voice notes',
      value: '$days',
      sub: 'The words stay in the thread. Customers are told how long.',
      choices: const [('30', '30 days', ''), ('90', '90 days', ''), ('365', 'A year', '')],
    );
    if (pick != null) await _save({'keep_days': int.parse(pick)});
  }

  Future<void> _save(Map<String, dynamic> change) async {
    final s = _s;
    if (s == null || _busy) return;
    final was = _m(s['customers']) ?? const {};
    setState(() => (_busy = true, _s = {...s, 'customers': {...was, ...change}}));
    try {
      final res = await widget.auth.transport.send('PUT', '/v1/voice/settings', body: {'customers': change});
      final now = res is Map ? {...?_s, ...res.cast<String, dynamic>()} : _s!;
      voiceSettingsSaved.add(now);
      if (mounted) setState(() => _s = now);
    } on Object catch (e) {
      if (mounted) {
        setState(() => _s = s);
        showTkToast(context, errorWords(e), error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final s = _s;
    final c = _m(s?['customers']) ?? const {};
    final days = _i(c['keep_days']) > 0 ? _i(c['keep_days']) : (_i(s?['keep_days']) > 0 ? _i(s?['keep_days']) : 30);
    final keep = days == 365 ? 'A year' : '$days days';
    final voiceOn = s?['on'] == true;
    final on = c['answer_at_once'] != false;
    final may = _manages && !_busy;
    return TkPageScreen(
      title: 'Customers’ voice notes',
      backLabel: 'Back to voice',
      description: 'Voice notes customers send to your own WhatsApp number, or in the app. Nothing a customer says is recorded at once: an order waits for you, as a typed one does. ${_manages ? '' : 'Those who manage the business change these.'}',
      onRefresh: _load,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (s == null && _error == null) const TkLoading(label: 'Loading…'),
        if (s != null) ...[
          TkSection(
            title: 'Kept',
            inset: 56,
            lead: _manages ? null : const Padding(padding: EdgeInsets.only(bottom: 4), child: TkQuiet('Those who manage the business change these.')),
            children: [
              TkListRow(
                title: 'Kept to play back',
                sub: 'In the customer’s chat',
                subLines: 2,
                icon: 'b-clock',
                amount: keep,
                trailing: _manages ? const TkGoes() : null,
                onTap: _manages && !_busy ? () => unawaited(_keep(days)) : null,
              ),
              TkListRow(
                title: 'Customers are told',
                sub: 'Once, the first time',
                icon: 'b-send',
                under: Padding(padding: const EdgeInsets.only(top: 6), child: TkToldWords(customerVoiceNotice(days, ''))),
              ),
            ],
          ),
          TkSection(
            title: 'Answered at once',
            inset: 56,
            children: [
              TkListRow(
                title: 'Their own questions',
                titleLines: 2,
                sub: voiceOn ? 'What they owe, is my order ready, where is my delivery: from their own records' : 'Voice is off for the business, but the questions they type are still answered while this is on',
                subLines: 5,
                icon: 'b-check-ring',
                trailing: _manages ? TkSwitch(label: 'Answer their own questions at once', on: on, onChanged: may ? (v) => unawaited(_save({'answer_at_once': v})) : null) : TkEndWords(on ? 'On' : 'Off'),
                onTap: may ? () => unawaited(_save({'answer_at_once': !on})) : null,
              ),
              const TkListRow(title: 'Everything else', sub: 'Comes to you, in words, with Play. On your WhatsApp number, an order or a promise to pay said in one also waits for your tap', subLines: 5, icon: 'b-person'),
            ],
          ),
          const TkSection(
            title: 'Counted',
            inset: 56,
            children: [TkListRow(title: 'In this month’s voice minutes', titleLines: 2, sub: 'Over them, a voice note is kept but not put in words', subLines: 3, icon: 'b-gauge')],
          ),
        ],
      ],
    );
  }
}
