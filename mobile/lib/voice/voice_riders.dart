// Riders by voice (docs/spec/voice.md §33, V6): a rider's step said by
// voice goes through as their tap does, so it has no Undo; Wrong one?
// tells the business, which puts it right. What a rider's command came to
// (the delivery, its step, who was told), a question with taps about a
// delivery (which one, the cash), and "delivered" waiting for its photo.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/groups.dart' show askSure;
import '../kit/filters.dart' show TkAnswers;
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/modal.dart' show showTkModal, showTkToast;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/sheet.dart' show TkCta;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_command.dart' show VoiceWordsSheet;
import 'voice_queue.dart';

/// What a rider's command is about (`delivery` on the command): the
/// delivery's reference, the business it is for, the area, the step said
/// (picked_up, on_my_way, arrived, delivered, not_home, cant, short,
/// cash) and who was told.
typedef VoiceDelivery = ({String ref, String business, String area, String step, String told});

String _s(Object? v) => v is String ? v : '';

/// A rider's command: a step made, a delivery asked about, or one waiting
/// for its photo.
bool voiceIsDelivery(VoiceCommand c) =>
    c.j['made_kind'] == 'delivery_step' || c.j['delivery'] is Map || c.state == 'needs_photo' || _s(c.j['action']).startsWith('delivery');

/// The delivery a rider's command is about, or null.
VoiceDelivery? voiceDeliveryOf(VoiceCommand c) {
  final d = c.j['delivery'];
  final m = d is Map ? d.cast<String, dynamic>() : const <String, dynamic>{};
  final ref = _s(m['ref']).isNotEmpty ? _s(m['ref']) : _s(c.j['delivery_ref']);
  if (ref.isEmpty && m.isEmpty) return null;
  return (ref: ref, business: _s(m['business']), area: _s(m['area']), step: _s(m['step']), told: _s(m['told']));
}

/// "delivered" waits for the photo the business asks for (§33 drawing 3).
bool voiceNeedsPhoto(VoiceCommand c) => c.state == 'needs_photo';

/// Wrong one? can still be sent (the business not told yet).
bool voiceCanSayWrong(VoiceCommand c) => c.j['wrong'] == true;

/// A step in the rider's own words: "picked up", "at the door".
String voiceStepWords(String step) => switch (step) {
  'picked_up' => 'picked up',
  'on_my_way' => 'on my way',
  'arrived' => 'at the door',
  'delivered' => 'delivered',
  'not_home' => 'customer not home',
  'cant' => 'can’t',
  'short' => 'cash short',
  'cash' => 'cash',
  _ => step.replaceAll('_', ' '),
};

/// Wrong one? (§33, the founder's yes): asked first, then the business is
/// told and puts it right; nothing is reversed by itself. The command as
/// it now is, or null when not sent.
Future<VoiceCommand?> voiceSayWrong(BuildContext context, Auth auth, VoiceCommand c) async {
  final d = voiceDeliveryOf(c);
  final biz = d == null || d.business.isEmpty ? 'The business' : d.business;
  final what = d == null ? 'it' : '${d.ref.isEmpty ? 'the delivery' : d.ref}’s “${voiceStepWords(d.step)}”';
  if (!await askSure(
        context,
        title: 'Wrong one?',
        body: '$biz is told that $what was wrong, and puts it right. Nothing is changed by itself: the customer was told already.',
        ok: 'Tell ${d == null || d.business.isEmpty ? 'them' : d.business}',
        face: d?.business,
        icon: 'b-truck',
      ) ||
      !context.mounted) {
    return null;
  }
  try {
    final res = await auth.transport.send('POST', '$voiceApi/${c.id}/wrong', body: const {});
    final now = res is Map ? VoiceCommand(res.cast<String, dynamic>()) : null;
    if (context.mounted) showTkToast(context, now != null && now.line.isNotEmpty ? now.line : '$biz was told');
    // What it came to stays as it was: only Wrong one? is spent.
    return VoiceCommand({...c.j, 'wrong': now?.j['wrong'] == true});
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return null;
  }
}

/// "Delivered needs a photo" (§33 drawing 3): true for Take the photo,
/// false for Not yet. [business] asks for one on every delivery.
Future<bool> askDeliveryPhoto(BuildContext context, {required String business}) async {
  final yes = await showTkModal<bool>(
    context,
    title: 'Delivered needs a photo',
    builder: (context) => Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          '${business.isEmpty ? 'The business' : business} asks for one on every delivery. You said “delivered”: take the photo and it is done.',
          style: tkText(size: 14, lineHeight: 1.4, color: TkTheme.tokens(context).muted),
        ),
        const SizedBox(height: 16),
        TkCta(label: 'Take the photo', icon: 'b-camera', onTap: () => Navigator.of(context).pop(true)),
        const SizedBox(height: 4),
        Align(alignment: Alignment.centerLeft, child: TkTextButton(label: 'Not yet', onTap: () => Navigator.of(context).pop(false))),
      ],
    ),
  );
  return yes ?? false;
}

/// A question about a delivery, asked where the rider is (§33 drawings 4
/// and 6): what it asks, what was said and why, Asked, and a tap for each
/// answer. Nothing is recorded until it is answered.
class VoiceRiderQuestion extends StatefulWidget {
  const VoiceRiderQuestion({super.key, required this.auth, required this.command, required this.onAnswered, this.icon = 'b-query'});
  final Auth auth;
  final VoiceCommand command;

  /// Told with the command as it now is.
  final void Function(VoiceCommand now) onAnswered;
  final String icon;

  @override
  State<VoiceRiderQuestion> createState() => _VoiceRiderQuestionState();
}

class _VoiceRiderQuestionState extends State<VoiceRiderQuestion> {
  bool _busy = false;

  Future<void> _answer(Map<String, dynamic> body) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final res = await widget.auth.transport.send('POST', '$voiceApi/${widget.command.id}/answer', body: body);
      if (!mounted) return;
      final now = res is Map ? VoiceCommand(res.cast<String, dynamic>()) : VoiceCommand({...widget.command.j, 'state': 'recorded'});
      if (now.line.isNotEmpty) showTkToast(context, now.line);
      widget.onAnswered(now);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _typeIt() async {
    final words = await showTkOpenSheet<String>(context, (_) => VoiceWordsSheet(words: '', type: true, title: 'Type it', crumb: widget.command.question, action: 'Answer', label: 'Your answer'));
    if (words != null && mounted) await _answer({'words': words});
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final c = widget.command;
    final question = c.question.isNotEmpty ? c.question : (c.reason.isNotEmpty ? c.reason : 'Which one?');
    final why = [if (c.words.isNotEmpty) '“${c.words}”', if (c.question.isNotEmpty && c.reason.isNotEmpty) c.reason].join(' · ');
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(padding: const EdgeInsets.only(top: 2), child: TkIcon(widget.icon, size: 22, color: look.icon)),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Semantics(header: true, child: Text(question, style: tkText(size: 16.5, lineHeight: 1.3, color: t.text))),
                const SizedBox(height: 2),
                Text.rich(
                  TextSpan(
                    children: [
                      if (why.isNotEmpty) TextSpan(text: '$why · '),
                      TextSpan(text: 'Asked', style: tkText(size: 14, weight: 600, color: look.orangeInk)),
                    ],
                  ),
                  style: tkText(size: 14, lineHeight: 1.35, color: t.muted),
                ),
                const SizedBox(height: 10),
                TkAnswers(
                  label: 'Answers',
                  enabled: !_busy,
                  answers: [
                    for (final ch in c.choices)
                      (ch.label, () => unawaited(ch.value == 'type' || ch.label == 'Type it' ? _typeIt() : _answer({'value': ch.value}))),
                    if (!c.choices.any((ch) => ch.value == 'type' || ch.label == 'Type it') && (c.ask == 'cash' || c.ask == 'amount')) ('Type it', () => unawaited(_typeIt())),
                  ],
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
