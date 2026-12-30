// A thing tagged in a message, as a card (web/src/pages/ChatRefCard.tsx,
// lib/refs.ts; docs/spec/chat-five-more-flows.md, phase 2 additions): an
// invoice, a bill, an order, an order to a supplier or a customer, read
// now, so a payment made since shows as paid. Its one action (send, remind,
// message) and "Give this to…" work from it; Open and Pay lead to its
// screen.

import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart' show TkFace;
import '../kit/modal.dart';
import '../kit/motion.dart' show TkIn;
import '../kit/slip.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'due_when.dart' show atClock;
import 'bills_page.dart' show openBill;
import 'alerts.dart' show askRemind;
import 'cards.dart' show CardPill;
import 'give_task.dart';
import 'invoices_page.dart' show openInvoice;
import 'purchases_page.dart' show openPurchase;
import 'storefront_orders_page.dart' show openStorefrontOrder;
import 'words.dart';

// --- lib/refs.ts, lib/mentions.ts ---

/// What each kind is called, on a row's badge and a card's kicker.
const kindWord = {'invoice': 'Invoice', 'bill': 'Bill', 'order': 'Order', 'purchase': 'Your order', 'customer': 'Customer'};

const _refStatus = {
  'sent': 'sent',
  'open': 'to pay',
  'part_paid': 'part-paid',
  'paid': 'paid',
  'overdue': 'overdue',
  'void': 'cancelled',
  'disputed': 'questioned',
  'paying': 'being paid',
  'received': 'new',
  'changed': 'changed',
  'accepted': 'accepted',
  'awaiting_payment': 'waiting for payment',
  'dispatched': 'on the way',
  'delivered': 'delivered',
  'declined': 'declined',
  'cancelled': 'cancelled',
  'confirmed': 'confirmed',
  'part_received': 'part received',
};

/// mentions.ts refStatusWords: an invoice's or an order's status, as a
/// reference shows it.
String refStatusWords(String s) => _refStatus[s] ?? s.replaceAll('_', ' ');

/// Whether a state, as words ("To pay"), still wants something done.
bool refNeeds(String words) => const {'to pay', 'part-paid', 'overdue', 'questioned', 'new', 'changed'}.contains(words.toLowerCase());

const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// refs.ts shortDate: "9 Nov", or "9 Nov 2025" in another year.
String shortDate(DateTime d, DateTime now) {
  final l = d.toLocal();
  return '${l.day} ${_months[l.month - 1]}${l.year != now.toLocal().year ? ' ${l.year}' : ''}';
}

/// refs.ts cardPill: where it stands, and its tone.
({String text, CardTone tone})? cardPill(ChatCard c) {
  final s = c.status;
  if (s == null || s.isEmpty) return null;
  final words = refStatusWords(s);
  final word = words[0].toUpperCase() + words.substring(1);
  if (const {'paid', 'delivered', 'completed', 'received'}.contains(s)) return (text: word, tone: CardTone.lime);
  if (const {'overdue', 'expired', 'declined', 'cancelled', 'void'}.contains(s)) return (text: word, tone: s == 'overdue' ? CardTone.danger : CardTone.plain);
  if ((c.dueKobo ?? 0) > 0 || const {'part_paid', 'disputed', 'awaiting_payment'}.contains(s)) return (text: word, tone: CardTone.warn);
  return (text: word, tone: CardTone.plain);
}

/// refs.ts paidShare: how much of it is paid, 0 to 1, for the bar.
double paidShare(ChatCard c) {
  final total = c.totalKobo ?? 0;
  if (total <= 0) return 0;
  return math.min(1, math.max(0, (c.paidKobo ?? 0) / total));
}

/// refs.ts ACTION_WORD.
const actionWord = {'send': 'Send it', 'remind': 'Send a reminder', 'pay': 'Pay', 'message': 'Message them'};

/// refs.ts docMentions: the invoices, bills and orders a business
/// conversation's message names, once each, three at most.
List<({String kind, String name})> docMentions(List<LinkMention>? mentions) {
  final out = <({String kind, String name})>[];
  for (final m in mentions ?? const <LinkMention>[]) {
    if (const {'invoice', 'bill', 'order', 'purchase'}.contains(m.kind) && !out.any((x) => x.name == m.name)) out.add((kind: m.kind, name: m.name));
  }
  return out.take(3).toList();
}

/// refs.ts KnownRef: a thing a message may name with "#", to show as a
/// chip and a card.
typedef KnownRef = ({String kind, String id, String name});

/// refs.ts refParts: a message's words in parts, each "#name" of a known
/// thing marked (the longest name first, so "#Rice 50kg" is not "#Rice").
List<({String text, KnownRef? ref})> refParts(String text, List<KnownRef> known) {
  if (known.isEmpty || !text.contains('#')) return [(text: text, ref: null)];
  final lower = text.toLowerCase();
  final byLength = [...known]..sort((a, b) => b.name.length.compareTo(a.name.length));
  final found = <({int at, int len, KnownRef ref})>[];
  final wordChar = RegExp(r'[\p{L}\p{N}-]', unicode: true);
  for (final r in byLength) {
    final token = '#${r.name.toLowerCase()}';
    for (var from = 0;;) {
      final at = lower.indexOf(token, from);
      if (at < 0) break;
      final end = at + token.length;
      // The name ends where a word ends.
      final boundary = end == lower.length || !wordChar.hasMatch(lower[end]);
      if (boundary && !found.any((f) => at < f.at + f.len && f.at < end)) found.add((at: at, len: token.length, ref: r));
      from = end;
    }
  }
  found.sort((a, b) => a.at.compareTo(b.at));
  final out = <({String text, KnownRef? ref})>[];
  var pos = 0;
  for (final f in found) {
    if (f.at > pos) out.add((text: text.substring(pos, f.at), ref: null));
    out.add((text: text.substring(f.at, f.at + f.len), ref: f.ref));
    pos = f.at + f.len;
  }
  if (pos < text.length) out.add((text: text.substring(pos), ref: null));
  return out;
}

/// refs.ts cardRefs: the things a message names that have cards, once
/// each, three at most.
List<KnownRef> cardRefs(String text, List<KnownRef> known) {
  final out = <KnownRef>[];
  for (final p in refParts(text, known)) {
    final r = p.ref;
    if (r != null && r.kind != 'product' && !out.any((x) => x.kind == r.kind && x.id == r.id)) out.add(r);
  }
  return out.take(3).toList();
}

// --- the card ---

/// A tagged thing as read, and what is done from it: read again once acted
/// on. [changed] says it is to be drawn again.
class _Ref {
  _Ref({required this.load, required this.changed});
  final Future<ChatCard> Function() load;
  final VoidCallback changed;

  ChatCard? card;

  /// Shown in full: a tagged card is one short row until it is pressed, so
  /// a message naming several stays short; pressed again, a row once more.
  bool open = false;

  /// Not one this person may see, or gone: the words stay as they are.
  bool gone = false;

  /// Not read yet for another reason (offline): nothing shows, and it is
  /// asked again in a while.
  bool late = false;
  Timer? _again;
  bool _over = false;
  bool busy = false;
  int _tick = 0;
  final _key = 'card-${DateTime.now().microsecondsSinceEpoch}-${math.Random().nextInt(1 << 30)}';

  Future<void> read() async {
    _again?.cancel();
    _again = null;
    try {
      card = await load();
      late = false;
    } on ApiError catch (e) {
      if (e.status == 403 || e.status == 404) {
        gone = true;
      } else {
        _later();
      }
    } on Object {
      _later();
    }
    changed();
  }

  /// One read before stays as it was, asked again too.
  void _later() {
    late = card == null;
    if (!_over) _again = Timer(const Duration(seconds: 15), () => unawaited(read()));
  }

  void dispose() {
    _over = true;
    _again?.cancel();
  }

  /// Its one action: a customer's message, a bill's paying, an invoice sent
  /// or reminded of.
  Future<void> act(BuildContext context, Auth auth, ValueChanged<String>? onMessage) async {
    final c = card!;
    if (c.action == 'message') {
      onMessage?.call(c.id);
      return;
    }
    if (c.action == 'pay') {
      // Paying is the bill's screen; the card read again on return.
      await openBill(context, auth, c.id);
      if (context.mounted) await read();
      return;
    }
    if (c.action == 'remind' && !await askRemind(context, c.name)) return;
    busy = true;
    changed();
    try {
      await auth.transport.send('POST', '/v1/invoices/${Uri.encodeComponent(c.id)}/send', body: const {}, headers: {'Idempotency-Key': '$_key:$_tick'});
      if (context.mounted) showTkToast(context, c.action == 'remind' ? 'Reminder sent for ${c.name}' : '${c.name} sent');
      _tick++;
      await read();
    } on ApiError catch (e) {
      if (context.mounted) showTkToast(context, e.message, error: true);
    } on Offline {
      if (context.mounted) showTkToast(context, 'That didn\'t go through. Try again.', error: true);
    } finally {
      busy = false;
      changed();
    }
  }

  /// Open shows it where it is worked on, each on its own screen
  /// (ChatRefCard.tsx); read again when back, as it may be paid or changed.
  Future<void> show(BuildContext context, Auth auth) async {
    final c = card!;
    if (c.kind == 'order') return openStorefrontOrder(context, auth, c.name);
    await (c.kind == 'invoice'
        ? openInvoice(context, auth, c.id)
        : c.kind == 'bill'
        ? openBill(context, auth, c.id)
        : openPurchase(context, auth, c.id));
    if (context.mounted) await read();
  }

  static bool mayGive(ChatCard c, Auth auth) => c.kind != 'customer' && auth.can('member.manage|invoice.manage');
}

/// ChatRefCard.tsx RefCard: read from [load], live: again once acted on.
/// In a linked business's conversation; the Taskiem chat's are [RefSlips].
class RefCard extends StatefulWidget {
  const RefCard({super.key, required this.load, required this.auth, required this.now, this.onMessage});

  /// GET /v1/chat-card or /v1/link-chats/{link}/card.
  final Future<ChatCard> Function() load;
  final Auth auth;
  final DateTime now;

  /// A customer's "Message them": their conversation.
  final ValueChanged<String>? onMessage;

  @override
  State<RefCard> createState() => _RefCardState();
}

class _RefCardState extends State<RefCard> {
  late final _r = _Ref(load: () => widget.load(), changed: () => mounted ? setState(() {}) : null);

  @override
  void initState() {
    super.initState();
    _r.read();
  }

  @override
  void dispose() {
    _r.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (_r.gone || _r.late) return const SizedBox.shrink();
    final open = _r.open;
    void turn() => setState(() => _r.open = !_r.open);
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final c = _r.card;
    // `.tk-ref { background: var(--panel); border-radius: 14px; margin: 6px 0;
    // box-shadow: 0 0 0 1px var(--border); max-width: 360px; width: 100% }`
    Widget frame(Widget child, {String? label}) => Padding(
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: Align(
        alignment: Alignment.centerLeft,
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 360),
          child: Semantics(
            container: true,
            label: label,
            child: Container(
              width: double.infinity,
              clipBehavior: Clip.antiAlias,
              decoration: BoxDecoration(color: t.panel, borderRadius: BorderRadius.circular(14), border: Border.all(color: t.border)),
              // Opening and closing grow and shrink it, not jump.
              child: AnimatedSize(
                duration: (MediaQuery.maybeDisableAnimationsOf(context) ?? false) ? Duration.zero : const Duration(milliseconds: 200),
                curve: Tk.easeOut,
                alignment: Alignment.topCenter,
                child: child,
              ),
            ),
          ),
        ),
      ),
    );
    if (c == null) {
      // `.tk-ref-loading`: two bars.
      Widget bar(double f) => FractionallySizedBox(
        widthFactor: f,
        alignment: Alignment.centerLeft,
        child: Container(height: 12, decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(6))),
      );
      return frame(
        Semantics(
          label: 'Loading…',
          child: Padding(
            padding: const EdgeInsets.all(14),
            child: Column(mainAxisSize: MainAxisSize.min, children: [bar(1), const SizedBox(height: 8), bar(0.6)]),
          ),
        ),
      );
    }
    final kind = kindWord[c.kind] ?? c.kind;
    final label = '$kind ${c.name}';
    final pill = cardPill(c);
    final (tileBg, tileInk) = switch (c.kind) {
      'bill' || 'purchase' => (t.tkBlueBg, t.tkBlueInk),
      'customer' => (t.tkSoft, t.text),
      _ => (t.tkLimeSoft, dark ? t.brandDark : t.brand),
    };
    final icon = switch (c.kind) {
      'invoice' => 'invoices',
      'bill' => 'money',
      'customer' => 'members',
      _ => 'orders',
    };
    final action = c.action;
    final acts = <Widget>[
      if (c.kind != 'customer') _Btn(label: 'Open', named: label, onTap: () => unawaited(_r.show(context, widget.auth))),
      if (_Ref.mayGive(c, widget.auth))
        _Btn(label: 'Give this to…', named: label, onTap: () => giveThis(context, widget.auth, (kind: c.kind, id: c.id, name: c.name))),
      if (action != null && (action != 'message' || widget.onMessage != null))
        _Btn(label: actionWord[action] ?? action, named: label, primary: true, onTap: _r.busy ? null : () => unawaited(_r.act(context, widget.auth, widget.onMessage))),
    ];
    final share = paidShare(c);
    final sub = [?c.party, c.kind == 'customer' ? 'last wrote ${shortDate(c.when, widget.now)}' : shortDate(c.when, widget.now)].where((s) => s.isNotEmpty).join(' · ');
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    final amount = c.kind == 'customer' ? null : naira((c.dueKobo ?? 0) > 0 ? c.dueKobo! : (c.totalKobo ?? 0));
    // Pressed, the card opens or closes; a screen reader hears which.
    Widget toggle(Widget child) => Semantics(
      button: true,
      expanded: open,
      label: '$label${pill != null ? ', ${pill.text}' : ''}${amount != null ? ', $amount' : ''}',
      hint: open ? 'Show less' : 'Show details',
      onTap: turn,
      excludeSemantics: true,
      child: GestureDetector(behavior: HitTestBehavior.opaque, onTap: turn, child: child),
    );
    Widget chevron() => AnimatedRotation(
      turns: open ? 0.75 : 0.25,
      duration: still ? Duration.zero : const Duration(milliseconds: 180),
      child: TkIcon('chevron', size: 16, color: t.muted),
    );
    if (!open) {
      // One short row: what it is, where it stands, how much.
      return frame(
        label: label,
        toggle(
          Padding(
            padding: const EdgeInsets.fromLTRB(10, 8, 10, 8),
            child: Row(
              children: [
                Container(
                  width: 32,
                  height: 32,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(color: tileBg, borderRadius: BorderRadius.circular(9)),
                  child: TkIcon(icon, size: 17, color: tileInk),
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(c.name, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 14.5, weight: 700, lineHeight: 1.25, color: t.text)),
                      Text(
                        [kind, if (sub.isNotEmpty) sub].join(' · '),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: tkText(size: 12.5, lineHeight: 1.3, color: t.muted),
                      ),
                    ],
                  ),
                ),
                const SizedBox(width: 8),
                Column(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    if (amount != null)
                      Text(amount, style: tkText(size: 14, weight: 700, lineHeight: 1.25, color: t.text).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
                    if (pill != null) ...[const SizedBox(height: 3), CardPill(pill.text, pill.tone)],
                  ],
                ),
                const SizedBox(width: 6),
                chevron(),
              ],
            ),
          ),
        ),
      );
    }
    return frame(
      label: label,
      Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // `.tk-ref-top`; pressed, the card closes to its row.
          toggle(Padding(
            padding: const EdgeInsets.fromLTRB(12, 12, 12, 8),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Container(
                  width: 44,
                  height: 44,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(color: tileBg, borderRadius: BorderRadius.circular(12)),
                  child: TkIcon(icon, size: 22, color: tileInk),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(kind, style: tkText(size: 13, weight: 600, color: t.muted)),
                      const SizedBox(height: 2),
                      Text(c.name, style: tkText(size: 16, weight: 700, color: t.text)),
                      if (sub.isNotEmpty) ...[const SizedBox(height: 2), Text(sub, style: tkText(size: 13, color: t.muted))],
                    ],
                  ),
                ),
                if (pill != null) ...[const SizedBox(width: 12), CardPill(pill.text, pill.tone)],
                const SizedBox(width: 6),
                Padding(padding: const EdgeInsets.only(top: 2), child: chevron()),
              ],
            ),
          )),
          if (c.kind == 'customer')
            _Stats(c: c, now: widget.now)
          else ...[
            // `.tk-ref-money`
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 0, 12, 8),
              child: Wrap(
                spacing: 6,
                crossAxisAlignment: WrapCrossAlignment.end,
                children: [
                  Text(
                    naira((c.dueKobo ?? 0) > 0 ? c.dueKobo! : (c.totalKobo ?? 0)),
                    style: tkText(size: 22, weight: 800, color: t.text).copyWith(fontFeatures: const [FontFeature.tabularFigures()]),
                  ),
                  Padding(
                    padding: const EdgeInsets.only(bottom: 4),
                    child: Text(
                      (c.dueKobo ?? 0) > 0 ? 'to pay of ${naira(c.totalKobo ?? 0)}${c.dueOn != null ? ' · due ${shortDate(DateTime.parse(c.dueOn!), widget.now)}${atClock(c.dueTime)}' : ''}' : 'total',
                      style: tkText(size: 13, color: t.muted),
                    ),
                  ),
                ],
              ),
            ),
            if ((c.paidKobo ?? 0) > 0 && (c.totalKobo ?? 0) > 0)
              Padding(
                padding: const EdgeInsets.fromLTRB(12, 0, 12, 8),
                child: Row(
                  children: [
                    Expanded(
                      child: ClipRRect(
                        borderRadius: BorderRadius.circular(3),
                        child: SizedBox(
                          height: 6,
                          child: Stack(
                            children: [
                              Positioned.fill(child: ColoredBox(color: t.tkSoft)),
                              FractionallySizedBox(widthFactor: share, child: Container(decoration: BoxDecoration(color: TkLook.of(context).onPine ? const Color(0xFFC8F169) : t.brand, borderRadius: BorderRadius.circular(3)))),
                            ],
                          ),
                        ),
                      ),
                    ),
                    const SizedBox(width: 8),
                    Text('${naira(c.paidKobo!)} paid', style: tkText(size: 13, color: t.muted)),
                  ],
                ),
              ),
            if ((c.lines ?? const []).isNotEmpty)
              Container(
                padding: const EdgeInsets.fromLTRB(12, 8, 12, 8),
                decoration: BoxDecoration(border: Border(top: BorderSide(color: t.border))),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    for (final (i, l) in c.lines!.indexed) ...[
                      if (i > 0) const SizedBox(height: 4),
                      Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(child: Text('${l.quantity} × ${l.name}', style: tkText(size: 14, color: t.text))),
                          const SizedBox(width: 12),
                          Text(naira(l.totalKobo), style: tkText(size: 14, weight: 600, color: t.text)),
                        ],
                      ),
                    ],
                    if ((c.more ?? 0) > 0) ...[
                      const SizedBox(height: 4),
                      Text('and ${c.more} more ${c.more == 1 ? 'line' : 'lines'}', style: tkText(size: 13, color: t.muted)),
                    ],
                  ],
                ),
              ),
          ],
          if (acts.isNotEmpty)
            // `.tk-ref-foot`
            Container(
              padding: const EdgeInsets.fromLTRB(12, 10, 12, 10),
              decoration: BoxDecoration(border: Border(top: BorderSide(color: t.border))),
              child: Wrap(alignment: WrapAlignment.end, spacing: 8, runSpacing: 8, children: acts),
            ),
        ],
      ),
    );
  }
}

/// `.tk-ref-stats`: a customer's orders, what they owe, their last order.
class _Stats extends StatelessWidget {
  const _Stats({required this.c, required this.now});
  final ChatCard c;
  final DateTime now;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    Widget cell(String label, Widget value, {String? when}) => Container(
      padding: const EdgeInsets.fromLTRB(10, 8, 10, 8),
      decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(10)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(label, style: tkText(size: 12, color: t.muted)),
          const SizedBox(height: 2),
          value,
          if (when != null) ...[const SizedBox(height: 2), Text(when, style: tkText(size: 12, color: t.muted))],
        ],
      ),
    );
    final owes = c.owesKobo;
    final last = c.lastOrder;
    return Padding(
      padding: const EdgeInsets.fromLTRB(12, 0, 12, 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          IntrinsicHeight(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Expanded(child: cell('Orders', Text('${c.orders ?? 0}', style: tkText(size: 15, weight: 700, color: t.text)))),
                if (owes != null) ...[
                  const SizedBox(width: 8),
                  Expanded(child: cell('Owes', Text(naira(owes), style: tkText(size: 15, weight: 700, color: owes > 0 ? t.tkWarnInk : t.text)))),
                ] else
                  const Expanded(child: SizedBox.shrink()),
              ],
            ),
          ),
          if (last != null) ...[
            const SizedBox(height: 8),
            cell('Last order', Text('${last.reference} · ${naira(last.totalKobo)}', style: tkText(size: 15, weight: 700, color: t.text)), when: shortDate(last.when, now)),
          ],
        ],
      ),
    );
  }
}

/// `.tk-ref-foot .tk-btn`: 40 px, 0 16 px, 14 px words; soft or primary.
class _Btn extends StatelessWidget {
  const _Btn({required this.label, required this.named, required this.onTap, this.primary = false});
  final String label;
  final String named;
  final VoidCallback? onTap;
  final bool primary;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    // On your own pine bubble in the light, as the dark draws them: the
    // plain ones a light veil with white words, the main one lime.
    final onPine = TkLook.of(context).onPine;
    final (bg, ink) = onPine
        ? (primary ? (const Color(0xFFC8F169), const Color(0xFF0D3B2E)) : (const Color(0x29FFFFFF), const Color(0xFFFFFFFF)))
        : primary
        ? (dark ? (t.brandDark, t.brandDarkText) : (t.brand, const Color(0xFFFFFFFF)))
        : (t.tkSoft, dark ? t.text : t.brand);
    return Semantics(
      button: true,
      enabled: onTap != null,
      label: '$label $named',
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: Opacity(
          opacity: onTap == null ? 0.45 : 1,
          child: Container(
            constraints: const BoxConstraints(minHeight: 40),
            padding: const EdgeInsets.symmetric(horizontal: 16),
            alignment: Alignment.center,
            decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(999)),
            child: Text(label, style: tkText(size: 14, weight: 700, lineHeight: 1.2, color: ink)),
          ),
        ),
      ),
    );
  }
}

// --- the Taskiem chat's, on paper ---

/// The things a message names, as slips clipped under its bubble
/// (docs/spec/mobile-app-look.md, "Paper slips"): a row each on one slip,
/// what it is, whose, how much and how it stands; one pressed opens as its
/// own slip, with its facts and what can be done from it.
class RefSlips extends StatefulWidget {
  const RefSlips({super.key, required this.auth, required this.now, required this.refs, required this.load, this.mine = false, this.onMessage});
  final Auth auth;
  final DateTime now;
  final List<KnownRef> refs;

  /// GET /v1/chat-card.
  final Future<ChatCard> Function(KnownRef r) load;

  /// Under one's own message, at its side.
  final bool mine;

  /// A customer's "Message them": their conversation.
  final ValueChanged<String>? onMessage;

  @override
  State<RefSlips> createState() => _RefSlipsState();
}

/// "3 Nov" kept on one line.
final _dayMonth = RegExp(r'(\d{1,2}) ([A-Z][a-z]{2})\b');

class _RefSlipsState extends State<RefSlips> {
  final _held = <String, _Ref>{};

  static String _idOf(KnownRef r) => '${r.kind}:${r.id}';

  /// Read once; a thing the message comes to name later (its tags are read
  /// after the message) is read then.
  void _follow() {
    for (final r in widget.refs) {
      _held.putIfAbsent(_idOf(r), () => _Ref(load: () => widget.load(r), changed: () => mounted ? setState(() {}) : null)..read());
    }
  }

  @override
  void initState() {
    super.initState();
    _follow();
  }

  @override
  void didUpdateWidget(RefSlips old) {
    super.didUpdateWidget(old);
    _follow();
  }

  @override
  void dispose() {
    for (final r in _held.values) {
      r.dispose();
    }
    super.dispose();
  }

  String _named(ChatCard c) => '${kindWord[c.kind] ?? c.kind} ${c.name}';

  static String _amountOf(ChatCard c) => c.kind == 'customer' ? '' : naira((c.dueKobo ?? 0) > 0 ? c.dueKobo! : (c.totalKobo ?? 0));

  /// Pressed, one opens or closes; a screen reader hears which.
  Widget _turn(_Ref r, Widget child) {
    final c = r.card!;
    final pill = cardPill(c);
    final amount = _amountOf(c);
    void turn() => setState(() => r.open = !r.open);
    return Semantics(
      container: true,
      button: true,
      expanded: r.open,
      label: '${_named(c)}${pill != null ? ', ${pill.text}' : ''}${amount.isEmpty ? '' : ', $amount'}',
      hint: r.open ? 'Show less' : 'Show details',
      onTap: turn,
      excludeSemantics: true,
      child: TkPress(onTap: turn, child: child),
    );
  }

  Widget _caret(bool open) => RotatedBox(quarterTurns: open ? 3 : 1, child: TkIcon('chevron', size: 16, stroke: 2, color: TkTheme.tokens(context).muted));

  /// Still being read: two soft bars.
  Widget _waiting() {
    final rule = TkPaperLook.of(context).rule;
    Widget bar(double part) => FractionallySizedBox(widthFactor: part, alignment: Alignment.centerLeft, child: Container(height: 11, decoration: BoxDecoration(color: rule, borderRadius: BorderRadius.circular(6))));
    return Semantics(
      label: 'Loading…',
      child: Padding(padding: const EdgeInsets.symmetric(vertical: 10), child: Column(children: [bar(0.55), const SizedBox(height: 9), bar(0.8)])),
    );
  }

  /// One short row: what it is, where it stands, how much.
  Widget _row(_Ref r) {
    final c = r.card;
    if (c == null) return _waiting();
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    final pill = cardPill(c);
    final amount = _amountOf(c);
    final large = MediaQuery.textScalerOf(context).scale(10) > 12;
    final stands = [
      if (amount.isNotEmpty) Text(amount, style: tkText(size: 15, weight: 620, lineHeight: 1.3, color: t.text).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
      if (pill != null)
        Text(
          pill.text,
          style: tkText(
            size: 13.4,
            weight: pill.tone == CardTone.plain ? 400 : 560,
            lineHeight: 1.35,
            color: switch (pill.tone) { CardTone.danger => look.bad, CardTone.warn => look.warn, CardTone.lime => look.good, _ => t.text },
          ),
        ),
    ];
    return _turn(
      r,
      Container(
        constraints: const BoxConstraints(minHeight: 48),
        padding: const EdgeInsets.symmetric(vertical: 7),
        child: Row(
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(c.name, style: tkText(size: 15, weight: 640, lineHeight: 1.3, color: t.text)),
                  Text([kindWord[c.kind] ?? c.kind, ?c.party, shortDate(c.when, widget.now)].where((x) => x.isNotEmpty).join(' · ').replaceAllMapped(_dayMonth, (m) => '${m[1]}\u00a0${m[2]}'), style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
                  if (large) ...stands,
                ],
              ),
            ),
            if (!large && stands.isNotEmpty) ...[const SizedBox(width: 8), Column(crossAxisAlignment: CrossAxisAlignment.end, children: stands)],
            const SizedBox(width: 7),
            _caret(false),
          ],
        ),
      ),
    );
  }

  /// In full: its facts, and at its foot what can be done.
  Widget _whole(_Ref r, {required bool clipped}) {
    final c = r.card!;
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    final pill = cardPill(c);
    final customer = c.kind == 'customer';
    final when = shortDate(c.when, widget.now);
    final kind = kindWord[c.kind] ?? c.kind;
    final tone = switch (pill?.tone) { CardTone.danger => TkStampTone.bad, CardTone.warn => TkStampTone.warn, CardTone.lime => TkStampTone.good, _ => TkStampTone.quiet };
    // Its kind past the clip, then what it is; the whole top closes it.
    final top = _turn(
      r,
      ConstrainedBox(
        constraints: const BoxConstraints(minHeight: 44),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Padding(
                    padding: EdgeInsets.only(left: clipped ? 26 : 0),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Flexible(child: Text(customer ? kind : '$kind · $when', style: tkText(size: 13, lineHeight: 1.35, color: t.muted))),
                        const SizedBox(width: 7),
                        _caret(true),
                      ],
                    ),
                  ),
                  const SizedBox(height: 2),
                  if (customer)
                    Row(
                      children: [
                        TkFace(initialsOf(c.name), size: 38, name: c.name),
                        const SizedBox(width: 11),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(c.name, style: tkText(size: 16, weight: 640, lineHeight: 1.3, color: t.text)),
                              TkSlipSmall([if ((c.party ?? '').isNotEmpty) c.party!, 'last wrote $when'].join(' · ')),
                            ],
                          ),
                        ),
                      ],
                    )
                  else
                    Text([c.name, if ((c.party ?? '').isNotEmpty) c.party!].join(' · '), style: tkText(size: 15.2, weight: 640, lineHeight: 1.3, color: t.text)),
                ],
              ),
            ),
            if (pill != null) ...[const SizedBox(width: 7), TkStamp(stampWords(pill.text), tone: tone)],
          ],
        ),
      ),
    );
    final action = c.action;
    final forward = action != null && (action != 'message' || widget.onMessage != null);
    String said(String words) => '$words ${_named(c)}';
    final answers = [
      // The way forward is green: its action, else opening it.
      if (!customer) slipAnswer('Open', () => unawaited(r.show(context, widget.auth)), said: said('Open'), quiet: forward),
      if (_Ref.mayGive(c, widget.auth)) slipAnswer('Give this to…', () => giveThis(context, widget.auth, (kind: c.kind, id: c.id, name: c.name)), said: said('Give this to…'), quiet: true),
      if (forward) slipAnswer(actionWord[action] ?? action, r.busy ? null : () => unawaited(r.act(context, widget.auth, widget.onMessage)), said: said(actionWord[action] ?? action)),
    ];
    return TkSlip(
      top: 11,
      under: answers.isEmpty ? null : TkSlipAnswers(answers, start: true, spacing: 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          top,
          const TkSlipRule(),
          if (customer) ..._customer(c, look) else ..._document(c, look),
        ],
      ),
    );
  }

  List<Widget> _customer(ChatCard c, TkPaperLook look) {
    final last = c.lastOrder;
    return [
      TkSlipLine('Orders', '${c.orders ?? 0}'),
      if (c.owesKobo != null) TkSlipLine('Owes', naira(c.owesKobo!), ink: c.owesKobo! > 0 ? look.warn : null),
      if (last != null) ...[TkSlipLine('Last order', last.reference), TkSlipLine(shortDate(last.when, widget.now), naira(last.totalKobo), quiet: true)],
    ];
  }

  List<Widget> _document(ChatCard c, TkPaperLook look) {
    final t = TkTheme.tokens(context);
    final due = c.dueKobo ?? 0, total = c.totalKobo ?? 0, paid = c.paidKobo ?? 0;
    final part = paid > 0 && total > 0;
    final lines = c.lines ?? const <ChatCardLinesItem>[];
    final quiet = tkText(size: 13.5, lineHeight: 1.3, color: t.muted);
    return [
      Wrap(
        spacing: 7,
        crossAxisAlignment: WrapCrossAlignment.end,
        children: [
          Text(naira(due > 0 ? due : total), style: tkText(size: 22, weight: 700, lineHeight: 1.25, letterSpacing: -0.45, color: t.text)),
          Padding(
            padding: const EdgeInsets.only(bottom: 3),
            child: Text(
              due > 0
                  ? [
                      // The bar under it says what it is of, once some is paid.
                      due != total && !part ? 'to pay of ${naira(total)}' : 'to pay',
                      if (c.dueOn != null) 'due ${shortDate(DateTime.parse(c.dueOn!), widget.now)}${atClock(c.dueTime)}',
                    ].join(' · ')
                  : 'total',
              style: quiet,
            ),
          ),
        ],
      ),
      if (part)
        Padding(
          padding: const EdgeInsets.only(top: 4, bottom: 5),
          child: LayoutBuilder(
            builder: (context, box) {
              final words = Text('${naira(paid)} paid of ${naira(total)}', style: quiet);
              final bar = TkSlipLeft(paidShare(c), color: look.good, from: 0);
              // In large text, or for large sums, the words go under the bar.
              final p = TextPainter(text: TextSpan(text: '${naira(paid)} paid of ${naira(total)}', style: quiet), textDirection: TextDirection.ltr, textScaler: MediaQuery.textScalerOf(context))..layout();
              final wide = p.width;
              p.dispose();
              return wide + 60 > box.maxWidth
                  ? Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [bar, const SizedBox(height: 4), words])
                  : Row(children: [Expanded(child: bar), const SizedBox(width: 10), words]);
            },
          ),
        ),
      for (final l in lines) TkSlipLine('${l.quantity} × ${l.name}', naira(l.totalKobo)),
      if ((c.more ?? 0) > 0) Padding(padding: const EdgeInsets.only(top: 3), child: TkSlipSmall('and ${c.more} more ${c.more == 1 ? 'line' : 'lines'}', size: 13.5)),
    ];
  }

  @override
  Widget build(BuildContext context) {
    // The folded ones next to one another on one slip; an opened one alone.
    final runs = <List<KnownRef>>[];
    var folded = false;
    for (final r in widget.refs) {
      final x = _held[_idOf(r)]!;
      if (x.gone || x.late) continue;
      if (x.open || !folded) {
        runs.add([r]);
      } else {
        runs.last.add(r);
      }
      folded = !x.open;
    }
    if (runs.isEmpty) return const SizedBox.shrink();
    final rule = TkPaperLook.of(context).rule;
    Widget slip(List<KnownRef> run, bool first) {
      final x = _held[_idOf(run.first)]!;
      if (x.open) return TkIn(key: ValueKey('open ${_idOf(run.first)}'), duration: const Duration(milliseconds: 240), dy: 5, child: _whole(x, clipped: first));
      return TkSlip(
        key: ValueKey('rows ${_idOf(run.first)}'),
        top: 9,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final (i, r) in run.indexed) ...[
              if (i > 0) Container(height: 1.2, color: rule),
              _row(_held[_idOf(r)]!),
            ],
          ],
        ),
      );
    }

    return Padding(
      padding: EdgeInsets.only(left: widget.mine ? 0 : 8, right: widget.mine ? 8 : 0, top: 2),
      child: TkSlipFrame(
        width: 320,
        mine: widget.mine,
        child: TkSlipGrow(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final (i, run) in runs.indexed)
                if (i == 0) TkSlipClip(child: slip(run, true)) else Padding(padding: const EdgeInsets.only(top: 7), child: slip(run, false)),
            ],
          ),
        ),
      ),
    );
  }
}
