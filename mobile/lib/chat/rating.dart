// Ratings on the person's side (docs/spec/mobile-app-look.md, "Ratings";
// the founder's drawing of 12 December 2026, "Asked to rate" and "The rate
// sheet"): a day after an order arrives (or a booking takes place) a card
// in the person's chat with the business asks "How was your order?", with
// the reference and what it held and five stars; a tap on a star opens the
// rate sheet with that many stars on every item and the business. Once
// rated the card says "You rated it" with the stars, and Change for 30
// days. The sheet: a row for each item (its photo, its name, its stars),
// the business ("Their service, packing and delivery"), the person's words
// if they want (500 at most, with the microphone), who their words show as,
// and Send once one star is given.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../kit/kit.dart';
import '../kit/market.dart' show TkItemPhoto;
import '../kit/mobile.dart';
import '../kit/notice.dart';
import '../kit/open_chats.dart' show TkMiddleSheet;
import '../kit/open_money.dart' show TkQuiet, showTkOpenSheet;
import '../kit/sheet.dart';
import '../kit/stars.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'door.dart' show BusinessFace;
import 'my_chat.dart' show sayFailure;

/// The card that asks to rate, in the person's chat: the question, the
/// order and what it held, five stars ("Tap a star to rate"); or, once
/// rated, "You rated it" with the stars and Change while it may be changed.
class RateCard extends StatelessWidget {
  const RateCard({super.key, required this.card, this.rated, this.onRate, this.onChange});
  final CustomerCard card;

  /// The person's rating of it, as last read or just sent.
  final CustomerCardRated? rated;

  /// A star tapped: the sheet opens with that many.
  final ValueChanged<int>? onRate;

  /// Change: the sheet opens with what was given.
  final VoidCallback? onChange;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final r = rated;
    final line = (card.line ?? '').isNotEmpty ? card.line! : (card.reference ?? '');
    return Padding(
      padding: const EdgeInsets.only(top: 4),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Semantics(header: true, child: Text(card.title, textAlign: TextAlign.center, style: tkText(size: 17, weight: 600, lineHeight: 1.3, color: t.text))),
          if (line.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 2),
              child: Text(line, textAlign: TextAlign.center, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
            ),
          const SizedBox(height: 6),
          if (r == null) ...[
            FittedBox(fit: BoxFit.scaleDown, child: TkStarPick(value: 0, onPick: onRate, size: 32, center: true)),
            Text('Tap a star to rate', textAlign: TextAlign.center, style: tkText(size: 13.5, color: t.muted)),
          ] else ...[
            Text('You rated it', textAlign: TextAlign.center, style: tkText(size: 14.5, weight: 600, color: t.text)),
            const SizedBox(height: 4),
            Semantics(label: tkStarCount(r.stars), child: TkStars(value: r.stars.toDouble(), size: 22, gap: 3)),
            if (r.removed ?? false)
              Padding(
                padding: const EdgeInsets.fromLTRB(0, 4, 0, 8),
                child: Text('Taskiem removed this rating', textAlign: TextAlign.center, style: tkText(size: 13.5, color: t.muted)),
              )
            else if (r.change && onChange != null)
              Padding(
                padding: const EdgeInsets.only(top: 2),
                child: TkTextButton(label: 'Change', semantics: 'Change your rating', onTap: onChange),
              )
            else
              const SizedBox(height: 8),
          ],
        ],
      ),
    );
  }
}

/// Opens the rate sheet for one order ([reference]) of the chat [chat]:
/// every item and the business at [stars] when given (a star tapped on the
/// card), else what was given before. Answers the rating once sent (a
/// toast says so), or null.
Future<PersonRating?> openRateSheet(BuildContext context, {required TaskiemApi api, required String chat, required String reference, int stars = 0}) async {
  final out = await showTkOpenSheet<PersonRating>(context, (_) => RateSheet(api: api, chat: chat, reference: reference, stars: stars));
  if (out != null && context.mounted) showTkToast(context, 'Thanks. Your rating is sent');
  return out;
}

/// The rate sheet ("Rate your order"): read first, then each item's
/// stars, the business's, the words, and Send.
class RateSheet extends StatefulWidget {
  const RateSheet({super.key, required this.api, required this.chat, required this.reference, this.stars = 0});
  final TaskiemApi api;
  final String chat;
  final String reference;
  final int stars;

  @override
  State<RateSheet> createState() => _RateSheetState();
}

class _RateSheetState extends State<RateSheet> {
  PersonRating? _r;
  String? _error;
  bool _busy = false;
  final _items = <String, int>{};
  int _business = 0;
  final _words = TextEditingController();

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  @override
  void dispose() {
    _words.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final r = await widget.api.getMyRating(id: widget.chat, reference: widget.reference);
      if (!mounted) return;
      setState(() {
        _r = r;
        final given = r.ratedAt != null;
        for (final it in r.items) {
          _items[it.itemId] = given ? (it.stars ?? 0) : widget.stars;
        }
        _business = given ? (r.businessStars ?? 0) : widget.stars;
        if (given) _words.text = r.words;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  bool get _any => _business > 0 || _items.values.any((n) => n > 0);

  Future<void> _send() async {
    final r = _r;
    if (r == null || !_any || _busy) return;
    setState(() => _busy = true);
    try {
      final out = await widget.api.rateMyOrder(
        id: widget.chat,
        reference: widget.reference,
        body: RateMyOrderRequest(
          items: [for (final it in r.items) RateMyOrderRequestItemsItem(itemId: it.itemId, stars: _items[it.itemId] ?? 0)],
          businessStars: _business,
          words: _words.text.trim(),
        ),
      );
      if (mounted) Navigator.of(context).pop(out);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _busy = false);
      showTkToast(context, sayFailure(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final r = _r;
    final title = r?.booking == true ? 'Rate your booking' : 'Rate your order';
    if (r == null) {
      return TkFormSheet(
        title: title,
        crumb: widget.reference,
        fit: true,
        action: 'Send',
        children: [if (_error != null) TkErrorBox(_error!) else const TkSkeleton(rows: 3, label: 'Loading…')],
      );
    }
    final crumb = '${r.business} · ${widget.reference}';
    if (!r.canRate) {
      return TkMiddleSheet(
        crumb: crumb,
        icon: 'b-clock',
        title: 'This can’t be rated now',
        line: r.closed ?? '',
        footer: TkCta(label: 'OK', waits: false, onTap: () => Navigator.of(context).maybePop()),
      );
    }
    return TkFormSheet(
      title: title,
      crumb: crumb,
      fit: true,
      action: _busy ? 'Sending…' : 'Send',
      onAction: _any && !_busy ? _send : null,
      children: [
        TkPanel(
          inset: 72,
          children: [
            for (final it in r.items)
              _RateRow(
                lead: SizedBox(
                  width: 52,
                  height: 52,
                  child: TkItemPhoto(name: it.name, image: (it.photo ?? '').isEmpty ? null : NetworkImage(it.photo!), radius: 13, letterSize: 20),
                ),
                name: it.name,
                stars: _items[it.itemId] ?? 0,
                onPick: _busy ? null : (n) => setState(() => _items[it.itemId] = n),
              ),
            _RateRow(
              lead: BusinessFace(name: r.business, size: 52, letterSize: 18),
              name: r.business,
              line: r.booking ? 'Their service and how they treated you' : 'Their service, packing and delivery',
              stars: _business,
              onPick: _busy ? null : (n) => setState(() => _business = n),
            ),
          ],
        ),
        TkFormGroup(children: [TkKitField(label: 'Your words (optional)', child: TkTextBox(controller: _words, lines: 2, max: 500, grip: false, hint: 'What was good, or what was not'))]),
        TkQuiet('Shown as ${r.shownAs}${r.shownAs.endsWith('.') ? '' : '.'} Stars without words show no name, not even to ${r.business}.'),
      ],
    );
  }
}

/// One row of the sheet: its photo or face, its name (and a line), its
/// stars to give.
class _RateRow extends StatelessWidget {
  const _RateRow({required this.lead, required this.name, this.line, required this.stars, required this.onPick});
  final Widget lead;
  final String name;
  final String? line;
  final int stars;
  final ValueChanged<int>? onPick;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 9, 4, 1),
      child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(padding: const EdgeInsets.only(top: 2), child: lead),
        const SizedBox(width: 16),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(name, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text)),
              if (line != null) Text(line!, style: tkText(size: 14.5, lineHeight: 1.35, color: t.muted)),
              // Each star its own 48 px button, pulled in to the words'
              // edge; at large text the row shrinks, never wraps.
              Transform.translate(
                offset: const Offset(-10, 0),
                child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: TkStarPick(value: stars, onPick: onPick, what: name, size: 28, outline: true)),
              ),
            ],
          ),
        ),
      ],
      ),
    );
  }
}
