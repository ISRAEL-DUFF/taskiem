// A document's card in a conversation (docs/spec/chat-tools.md §3), as the
// web draws it (web/src/pages/Conversation.tsx CardFrame, CardActions;
// kit.tsx DiaryLine; chat.css .tk-chatcard): the kind and reference, the
// state as a pill, what happened, the amount, an order's progress, and its
// buttons. A change we made ourselves is a diary line instead.

import 'dart:math' as math;

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart' show tkTabular;
import '../kit/motion.dart';
import '../kit/tap_area.dart';
import '../kit/open.dart';
import '../kit/slip.dart' show TkSlipGrow;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'bill_pay_now.dart' show BillsLive;
import 'deal.dart';
import 'diary_mark.dart';
import 'words.dart';

/// `.tk-chatcard`: the frame, inside its bubble.
class CardFrame extends StatelessWidget {
  const CardFrame({super.key, required this.card, required this.title, required this.mine, required this.now, this.current, this.view, required this.actions, this.deal, this.pill});

  /// The state as read live (a bill's: Paid once paid, whichever way),
  /// over what the cards say.
  final CardStatus? pill;

  final LinkDocCard card;

  /// The document's newest card, when this one is older: its state shows.
  final LinkDocCard? current;
  final String title;
  final bool mine;
  final DateTime now;
  final List<Widget> actions;

  /// The card's own button to its document (View order, View invoice): on a
  /// row of its own under [actions], the whole width (`.tk-chatcard-actions .view`).
  final Widget? view;

  /// A deal's answers (ChatDeal.tsx DealActions), under the buttons.
  final Widget? deal;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final open = TkOpen.on(context);
    final st = pill ?? cardStatus(current ?? card, now);
    final steps = stepsFor(card);
    final step = st.step;
    final amount = card.amountKobo;
    // The words under the amount: what happened, then what was and the note.
    final line = [
      if (amount != null) breakAfterHyphens(title),
      if (card.wasKobo != null && card.wasKobo! > (amount ?? 0)) 'was ${naira(card.wasKobo!)}',
      if (cardNote(card).isNotEmpty) '“${cardNote(card)}”',
    ].join(' · ');
    final children = <Widget>[
      // The kind and reference small, the state as a capsule at the end.
      Row(
        children: [
          Expanded(
            child: Text(
              cardKicker(card),
              semanticsLabel: cardKicker(card),
              maxLines: open ? 2 : 1,
              overflow: TextOverflow.ellipsis,
              style: tkText(size: 13, weight: 600, color: t.muted),
            ),
          ),
          const SizedBox(width: 8),
          open ? CardStands(st.word, st.tone, size: 13) : CardPill(st.word, st.tone),
        ],
      ),
      // The amount large (Inter Tight), else what happened.
      if (amount != null)
        Text(naira(amount), style: open ? tkOpenAmount(size: 22, weight: 700, color: t.text) : tkDisplay(size: 26, lineHeight: 1.15, letterSpacing: -0.9, color: t.text))
      else
        Text(breakAfterHyphens(title), style: tkText(size: 15.5, weight: 600, color: t.text)),
      if (line.isNotEmpty) Text(line, style: tkText(size: 13, lineHeight: 1.4, color: t.muted)),
      if (card.deal != null) DealHistory(card: card, now: now),
      if (step != null) Padding(padding: const EdgeInsets.only(top: 4), child: CardProgress(steps: steps, step: step)),
      if (actions.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 4), child: CardActionRows(children: actions)),
      // `.tk-deal-form { margin-top: 6px }`, on a line of its own.
      if (deal != null) Padding(padding: const EdgeInsets.only(top: 6), child: deal),
      // Last: its document, as a quiet row.
      ?view,
    ];
    return Semantics(
      container: true,
      label: cardKicker(card),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (var i = 0; i < children.length; i++) ...[if (i > 0) SizedBox(height: i == 1 ? 6 : 4), children[i]],
        ],
      ),
    );
  }
}

/// The card's frame on the conversation: its own message, not a bubble's
/// box (docs/spec/mobile-app-look.md, "Cards in a conversation"): the card
/// colour, rounder than a bubble, the sender's corner tight, a soft lift.
///
/// Its colour is the incoming bubble's (`t.chatIn`, [chatCardColor]): white
/// in the light, the lifted grey in the dark, where the page's near-black
/// card could not be told from the wallpaper (15 December 2026). Yours too,
/// as in the light. No line round it in the dark: the grey sets it apart,
/// as it does a bubble. What is inside goes in [onChatCard].
BoxDecoration cardDecoration(BuildContext context, {required bool mine, required bool first}) {
  final dark = TkTheme.of(context).mode == TkMode.dark;
  return BoxDecoration(
    color: chatCardColor(context),
    borderRadius: BorderRadius.only(
      topLeft: Radius.circular(first && !mine ? 6 : 20),
      topRight: Radius.circular(first && mine ? 6 : 20),
      bottomLeft: const Radius.circular(20),
      bottomRight: const Radius.circular(20),
    ),
    boxShadow: dark
        ? null
        : const [
            BoxShadow(color: Color(0x14000000), offset: Offset(0, 1), blurRadius: 2),
            BoxShadow(color: Color(0x1F000000), offset: Offset(0, 8), blurRadius: 24, spreadRadius: -16),
          ],
  );
}

/// A card's colour on the chat's wallpaper: the incoming bubble's.
Color chatCardColor(BuildContext context) => TkTheme.tokens(context).chatIn;

/// [child], drawn on a card on the chat's wallpaper ([chatCardColor]): in
/// the dark with [tkLookDarkOnChatCard], so its soft boxes, plain buttons
/// and hairlines (the look's, and the tokens' `tkSoft` and `border`) show
/// on the card's grey; in the light as it is. Only where it is a card
/// ([card], else a bubble's box). The same widgets in both themes, so what
/// the card holds (opened, typed) stays as the theme changes.
Widget onChatCard(BuildContext context, Widget child, {bool card = true}) {
  final theme = TkTheme.of(context);
  final dark = card && theme.mode == TkMode.dark && theme.look == null;
  const on = tkLookDarkOnChatCard;
  // The web's soft fill (a plain pill) and line are the card's grey or
  // near it in the dark: a step lighter, as the look's.
  return TkTheme(
    mode: theme.mode,
    own: dark ? theme.t.copyWith(tkSoft: on.soft, border: on.line) : theme.own,
    look: dark ? on : theme.look,
    child: child,
  );
}

/// `.tk-chatcard-actions` (flex-wrap, each button `flex: 1` and its word on
/// one line): the buttons share a row, 8 px apart, as wide as each other
/// where they can be; one that does not fit beside the others goes to the
/// next row, rather than its word being cut or broken.
class CardActionRows extends MultiChildRenderObjectWidget {
  const CardActionRows({super.key, required super.children});

  @override
  RenderObject createRenderObject(BuildContext context) => _RenderActionRows();
}

class _ActionRowsData extends ContainerBoxParentData<RenderBox> {}

class _RenderActionRows extends RenderBox
    with ContainerRenderObjectMixin<RenderBox, _ActionRowsData>, RenderBoxContainerDefaultsMixin<RenderBox, _ActionRowsData> {
  static const gap = 8.0;

  @override
  void setupParentData(RenderBox child) {
    if (child.parentData is! _ActionRowsData) child.parentData = _ActionRowsData();
  }

  List<RenderBox> get _kids {
    final out = <RenderBox>[];
    var c = firstChild;
    while (c != null) {
      out.add(c);
      c = childAfter(c);
    }
    return out;
  }

  /// The children in rows, each with the width it needs.
  List<List<(RenderBox, double)>> _rows(double width) {
    final rows = <List<(RenderBox, double)>>[];
    var row = <(RenderBox, double)>[];
    var used = 0.0;
    for (final c in _kids) {
      final need = c.getMaxIntrinsicWidth(double.infinity).clamp(0.0, width);
      if (row.isNotEmpty && used + gap + need > width) {
        rows.add(row);
        row = [];
        used = 0;
      }
      used += (row.isEmpty ? 0 : gap) + need;
      row.add((c, need));
    }
    if (row.isNotEmpty) rows.add(row);
    return rows;
  }

  /// `flex: 1` from nothing: as wide as each other, and none narrower than
  /// its word.
  static List<double> _widths(List<(RenderBox, double)> row, double width) {
    final room = width - gap * (row.length - 1);
    final even = room / row.length;
    if (row.every((r) => r.$2 <= even)) return [for (final _ in row) even];
    final extra = (room - row.fold(0.0, (a, r) => a + r.$2)) / row.length;
    return [for (final r in row) r.$2 + extra];
  }

  @override
  void performLayout() {
    final width = constraints.maxWidth;
    var y = 0.0;
    for (final row in _rows(width)) {
      final ws = _widths(row, width);
      var h = 0.0;
      for (var i = 0; i < row.length; i++) {
        row[i].$1.layout(BoxConstraints.tightFor(width: ws[i]), parentUsesSize: true);
        h = h > row[i].$1.size.height ? h : row[i].$1.size.height;
      }
      var x = 0.0;
      for (var i = 0; i < row.length; i++) {
        final c = row[i].$1;
        (c.parentData! as _ActionRowsData).offset = Offset(x, y + (h - c.size.height) / 2);
        x += ws[i] + gap;
      }
      y += h + gap;
    }
    size = constraints.constrain(Size(width, y > 0 ? y - gap : 0));
  }

  @override
  double computeMinIntrinsicWidth(double height) => _kids.fold(0.0, (a, c) => a > c.getMinIntrinsicWidth(height) ? a : c.getMinIntrinsicWidth(height));

  @override
  double computeMaxIntrinsicWidth(double height) {
    final k = _kids;
    return k.fold(0.0, (a, c) => a + c.getMaxIntrinsicWidth(height)) + gap * (k.isEmpty ? 0 : k.length - 1);
  }

  @override
  double computeMinIntrinsicHeight(double width) => computeMaxIntrinsicHeight(width);

  @override
  double computeMaxIntrinsicHeight(double width) {
    var y = 0.0;
    for (final row in _rows(width)) {
      final ws = _widths(row, width);
      var h = 0.0;
      for (var i = 0; i < row.length; i++) {
        final ch = row[i].$1.getMaxIntrinsicHeight(ws[i]);
        h = h > ch ? h : ch;
      }
      y += h + gap;
    }
    return y > 0 ? y - gap : 0;
  }

  @override
  bool hitTestChildren(BoxHitTestResult result, {required Offset position}) => defaultHitTestChildren(result, position: position);

  @override
  void paint(PaintingContext context, Offset offset) => defaultPaint(context, offset);
}

/// kit.css `.tk-pill`: a state in a word.
class CardPill extends StatelessWidget {
  const CardPill(this.word, this.tone, {super.key});
  final String word;
  final CardTone tone;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final (bg, ink) = switch (tone) {
      CardTone.lime => (look.lime.withValues(alpha: 0.18), look.limeInk),
      CardTone.warn => (look.orange.withValues(alpha: 0.16), look.orangeInk),
      CardTone.danger => (look.red.withValues(alpha: 0.16), look.redInk),
      CardTone.plain => (t.tkSoft, t.muted),
      CardTone.blue => (look.blue.withValues(alpha: 0.16), look.blueInk),
    };
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 3),
      decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(999)),
      child: Text(word, maxLines: 1, style: tkText(size: 12, weight: 700, color: ink)),
    );
  }
}

/// How it stands, in words, in the open look (no pill): a dot before it (green while it goes
/// well, amber when it wants a look).
class CardStands extends StatelessWidget {
  const CardStands(this.word, this.tone, {super.key, this.size = 15});
  final String word;
  final CardTone tone;
  final double size;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final dot = switch (tone) {
      CardTone.warn => look.orangeInk,
      CardTone.danger => look.redInk,
      CardTone.blue => look.blueInk,
      _ => look.lime,
    };
    final ink = switch (tone) {
      CardTone.warn => look.orangeInk,
      CardTone.danger => look.redInk,
      CardTone.lime => look.accent,
      CardTone.plain => TkTheme.tokens(context).muted,
      CardTone.blue => look.blueInk,
    };
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        ExcludeSemantics(child: Container(width: 8, height: 8, decoration: BoxDecoration(color: dot, shape: BoxShape.circle))),
        const SizedBox(width: 8),
        Flexible(child: Text(word, style: tkText(size: size, weight: 550, lineHeight: 1.35, color: ink))),
      ],
    );
  }
}

/// A card's button (`.tk-chatcard-actions button.small`): a 40 px pill,
/// on the panel with a line round it, or the primary colour.
class CardButton extends StatelessWidget {
  const CardButton({super.key, required this.label, this.onTap, this.primary = false, this.busy = false, this.semantics, this.icon, this.lines = 1});

  /// How many lines its words may take (a button alone on its row wraps
  /// with large text rather than be cut).
  final int lines;

  /// A line icon before the words (Pay by transfer's bank).
  final String? icon;

  final String label;
  final VoidCallback? onTap;
  final bool primary;
  final bool busy;

  /// What a screen reader says (with the document's reference).
  final String? semantics;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final look = TkLook.of(context);
    // The main step pine (lime in the dark); the others on the ground.
    final bg = primary ? look.on : look.soft;
    // On your own pine bubble the main step is lime, so its words are pine.
    final ink = primary ? (dark ? t.brandDarkText : (look.onPine ? const Color(0xFF0D3B2E) : const Color(0xFFFFFFFF))) : t.text;
    return TapArea(child: Semantics(
      button: true,
      enabled: !busy && onTap != null,
      label: semantics ?? label,
      onTap: busy ? null : onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: busy ? null : onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 40),
          padding: EdgeInsets.symmetric(horizontal: 16, vertical: lines > 1 ? 6 : 0),
          alignment: Alignment.center,
          decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(999)),
          child: icon == null
              ? Text(
                  label,
                  maxLines: lines,
                  textAlign: TextAlign.center,
                  overflow: TextOverflow.ellipsis,
                  style: tkText(size: 14, weight: 700, lineHeight: 1.2, color: ink),
                )
              : Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    TkIcon(icon!, size: 16, stroke: 1.9, color: ink),
                    const SizedBox(width: 6),
                    Flexible(
                      child: Text(
                        label,
                        maxLines: lines,
                        textAlign: TextAlign.center,
                        overflow: TextOverflow.ellipsis,
                        style: tkText(size: 14, weight: 700, lineHeight: 1.2, color: ink),
                      ),
                    ),
                  ],
                ),
        ),
      ),
    ));
  }
}

/// What a card's buttons do: a step taken from the card, as the web's
/// CardActions takes it, and the document opened.
class CardActs {
  CardActs({required this.auth, required this.onDone, this.onOpen, this.onPay, this.ask, this.askAccept, this.said, this.bills, this.onTransfer, this.onWallet, this.now});

  /// The chat's clock ("Today" on a confirm sheet); the phone's when none.
  final DateTime Function()? now;

  /// The bills read live (bill_pay_now.dart): a bill's card shows Pay by
  /// transfer and Pay from wallet when its bill says how it can be paid.
  final BillsLive? bills;

  /// Pay by transfer on a bill's card: its account number asked for; the
  /// transfer card comes into the chat.
  final void Function(LinkDocCard card)? onTransfer;

  /// Pay from wallet (or Ask to pay from wallet) on a bill's card.
  final void Function(LinkDocCard card)? onWallet;

  /// The bills paid in full, by their number, as the chat's receipts say.
  Set<String> paid = {};

  final Auth auth;

  /// After a step: what is newer is asked for.
  final Future<void> Function() onDone;

  /// A document of ours opened in the app (View order, View invoice, Pay).
  final void Function(LinkDocCard card)? onOpen;

  /// Pay on a bill's card: the ways to pay it, in a sheet over the chat
  /// (lib/chat/pay_transfer.dart); else its document opens.
  final void Function(LinkDocCard card)? onPay;

  /// Asks first (the web's confirmation): true to go on.
  final Future<bool> Function(String title, String ok)? ask;

  /// Asks before an order is accepted from its card, as a receipt
  /// (askTradeOrderCard): [onRead] once the order is read, before it asks.
  final Future<bool> Function(LinkDocCard card, {String? note, VoidCallback? onRead})? askAccept;

  /// Says a step is done (the web's toast).
  final void Function(String words)? said;

  bool busy = false;
  String? error;

  /// A step sent; [done] said once it is.
  Future<void> post(String path, [Map<String, dynamic>? body, String? done]) async {
    busy = true;
    error = null;
    try {
      final out = await auth.transport.send('POST', path, body: body ?? const {});
      // 202: under the lowest price it waits for the owner, not accepted.
      final waits = out is Map && out['waiting'] == 'owner';
      if (waits) {
        said?.call('Under your lowest price: it waits for the owner’s OK');
      } else if (done != null) {
        said?.call(done);
      }
      // Done: what is newer is asked for, and its own failure is the
      // conversation's to say, not the step's.
      try {
        await onDone();
      } on Object {
        // Asked again on the next turn.
      }
    } on ApiError catch (e) {
      error = e.message;
    } on Offline {
      error = 'You’re offline. Try again when you’re back online.';
    } finally {
      busy = false;
    }
  }
}

/// The card's own steps (Conversation.tsx CardActions): what the person may
/// do next from the card, by its document and event and their permissions.
List<Widget> cardActions(LinkDocCard card, CardActs acts, VoidCallback changed) {
  final can = acts.auth.can;
  final id = Uri.encodeComponent(card.id ?? card.reference);
  final ref = card.reference;
  // Each says what it did, as the web's do; Decline asks first.
  Widget step(String label, String path, String done, {bool primary = true, Map<String, dynamic>? body, String? askFirst, bool accepts = false}) => CardButton(
    label: label,
    primary: primary,
    busy: acts.busy,
    semantics: '$label $ref',
    onTap: () async {
      if (accepts && acts.askAccept != null) {
        acts.busy = true;
        changed();
        void read() {
          acts.busy = false;
          changed();
        }

        if (!await acts.askAccept!(card, onRead: read)) return;
      }
      if (askFirst != null && !(await acts.ask?.call(askFirst, label) ?? true)) return;
      final f = acts.post(path, body, done);
      changed();
      await f;
      changed();
    },
  );
  if (card.doc == 'delivery' && can('storefront.manage|order.handle')) {
    switch (card.event) {
      case 'offered':
        return [step('Accept', '/v1/trade-orders/$id/accept', 'Accept', accepts: true), step('Can’t', '/v1/trade-orders/$id/cant', 'Passed on $ref', primary: false)];
      case 'accepted':
        return [step('Picked up', '/v1/trade-orders/$id/picked_up', 'Picked up')];
      case 'picked_up':
        return [step('Arrived', '/v1/trade-orders/$id/arrived', 'Arrived')];
      case 'arrived':
        return [step('Delivered', '/v1/trade-orders/$id/delivered', 'Delivered')];
    }
  }
  if (card.doc == 'dispatch' && card.event == 'delivered' && can('storefront.manage')) {
    final r = Uri.encodeComponent(ref);
    return [
      step('Confirm, pay the fee', '/v1/storefront/orders/$r/confirm', 'Confirmed $ref'),
      step('Paid in cash', '/v1/storefront/orders/$r/confirm', '$ref paid in cash', primary: false, body: {'how': 'cash'}),
    ];
  }
  switch ('${card.doc}:${card.event}') {
    case 'order:ordered':
      if (can('storefront.manage|order.handle')) {
        return [
          step('Accept', '/v1/trade-orders/$id/accept', '$ref accepted', accepts: true),
          step('Decline', '/v1/trade-orders/$id/decline', '$ref declined', primary: false, askFirst: 'Decline $ref?'),
        ];
      }
    case 'purchase:change':
      if (card.wasKobo == null && can('storefront.manage')) return [step('Accept the change', '/v1/stock/purchases/$id/accept-change', 'Change accepted')];
    case 'purchase:delivered':
      if (can('table.edit')) return [step('All came', '/v1/stock/purchases/$id/all-came', 'Received, and your stock is up')];
    case 'invoice:queried':
      // The buyer queried our invoice: settled on its screen.
      if (can('invoice.manage')) {
        return [CardButton(label: 'Settle the query', primary: true, semantics: 'Settle the query $ref', onTap: acts.onOpen == null ? null : () => acts.onOpen!(card))];
      }
    case 'bill:bill':
      if (can('invoice.manage')) {
        // Read live: Pay by transfer and Pay from wallet, as the bill says
        // it can be paid now; nothing once paid; the old Pay where the
        // bill cannot be read.
        final b = acts.bills?.of(card.id ?? ref);
        if (acts.paid.contains(ref) || b?.status == 'paid') return const [];
        if (b != null) {
          final ways = b.waysToPay ?? const <String>[];
          final transfer = ways.contains('transfer');
          // None while a payment from Taskiem is under way (sent for
          // approval, or paying): the line under the card says which.
          final wallet = b.pending == null && (ways.contains('wallet_now') || ways.contains('wallet_approval'));
          // Paying bills from the wallet waits for a second person to
          // approve it (four eyes): Pay from wallet shown, and off; the
          // line under the card says whom it waits for.
          final waits = b.pending?.state == 'setup_approval';
          if (b.dueKobo <= 0 || acts.bills!.paying(card.id ?? ref)) return const [];
          if (transfer || wallet || waits) {
            return [
              PayButtons(
                reference: ref,
                amountKobo: b.dueKobo,
                busy: acts.busy,
                transferOff: const ['asking', 'open', 'expired', 'part'].contains(b.transfer?.state),
                onTransfer: transfer && acts.onTransfer != null ? () => acts.onTransfer!(card) : null,
                onWallet: (wallet || waits) && acts.onWallet != null ? () => acts.onWallet!(card) : null,
                walletOff: waits,
                walletLabel: ways.contains('wallet_approval') ? 'Ask to pay from wallet' : 'Pay from wallet',
              ),
            ];
          }
        } else if (acts.bills != null && !acts.bills!.failed(card.id ?? ref)) {
          return const [];
        }
        return [
          CardButton(
            label: 'Pay${card.amountKobo != null ? ' ${naira(card.amountKobo!)}' : ''}',
            primary: true,
            semantics: 'Pay $ref',
            onTap: acts.onPay != null ? () => acts.onPay!(card) : (acts.onOpen == null ? null : () => acts.onOpen!(card)),
          ),
        ];
      }
  }
  return const [];
}

/// The card's own button to its document: View order, View invoice, View delivery.
Widget viewButton(LinkDocCard card, CardActs acts) {
  final label = isDelivery(card)
      ? 'View delivery'
      : card.doc == 'order' || card.doc == 'purchase'
      ? 'View order'
      : 'View invoice';
  return CardViewRow(label: label, semantics: '$label ${card.reference}', onTap: acts.onOpen == null ? null : () => acts.onOpen!(card));
}

/// A card's way to its document, at its foot: a hairline, the words, a
/// chevron at the end.
class CardViewRow extends StatelessWidget {
  const CardViewRow({super.key, required this.label, required this.semantics, this.onTap});
  final String label;
  final String semantics;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TapArea(
      child: Semantics(
        button: true,
        enabled: onTap != null,
        label: semantics,
        onTap: onTap,
        excludeSemantics: true,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: Container(
            margin: const EdgeInsets.only(top: 6),
            padding: const EdgeInsets.only(top: 10, bottom: 2),
            decoration: BoxDecoration(border: Border(top: BorderSide(color: TkLook.of(context).line))),
            child: Row(
              children: [
                Expanded(child: Text(label, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 14, weight: 600, color: t.text))),
                TkIcon('chevron', size: 16, color: t.muted),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Conversation.tsx TaskiemNote: what Taskiem answered a "@Taskiem" typed
/// in a business's conversation, kept on our side only (the business never
/// sees it): the words asked, the answer, and the way to the Taskiem chat.
class TaskiemNote extends StatelessWidget {
  const TaskiemNote({super.key, required this.asked, required this.answer, required this.at, this.onOpen});

  final String asked;
  final String answer;
  final DateTime at;
  final VoidCallback? onOpen;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final words = asked.replaceFirstMapped(RegExp(r'(^|\s)@taskiem\b[,:]?\s*', caseSensitive: false), (m) => m[1] ?? '').trim();
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: LayoutBuilder(
        builder: (context, box) => Center(
          child: ConstrainedBox(
            constraints: BoxConstraints(maxWidth: box.maxWidth * 0.92),
            child: Container(
              key: const ValueKey('taskiem-note'),
              padding: const EdgeInsets.fromLTRB(14, 12, 14, 4),
              decoration: BoxDecoration(
                color: t.panel,
                borderRadius: BorderRadius.circular(16),
                border: Border.all(color: t.border),
                boxShadow: [BoxShadow(color: t.chatShadow, offset: const Offset(0, 2), blurRadius: 8)],
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Container(
                        width: 24,
                        height: 24,
                        decoration: BoxDecoration(color: t.brand, shape: BoxShape.circle),
                        child: Center(child: TkIcon('sparkle', size: 14, color: t.brandDark)),
                      ),
                      const SizedBox(width: 8),
                      Expanded(child: Text('Taskiem · only you see this', style: tkText(size: 12, weight: 600, color: t.muted))),
                      Text(clock(at), style: tkText(size: 12, color: t.muted)),
                    ],
                  ),
                  if (words.isNotEmpty) ...[
                    const SizedBox(height: 8),
                    Text('You asked: $words', style: tkText(size: 13, color: t.muted)),
                  ],
                  const SizedBox(height: 4),
                  Text(answer, style: tkText(size: 14, color: t.text)),
                  if (onOpen != null) TkLink(label: 'Open Taskiem chat', bold: true, onTap: onOpen),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// kit.tsx DiaryLine: a change we made ourselves, told as a notice
/// (docs/spec/mobile-app-look.md, "Notices"; drawn 25 December 2026): a
/// quiet white pill in the middle, a small coloured round at the start of
/// the first line for what it is ([DiaryMark]), the words, the time small
/// right after them; [more] (a fold's link, Try again) under the words.
class DiaryLine extends StatelessWidget {
  const DiaryLine({super.key, required this.words, this.sub, this.subInk, this.subStrong = false, required this.when, this.time, this.more, this.onTap, this.semantics, this.mark});

  /// The round at the start; left out, by what the words say.
  final DiaryMark? mark;

  final String words;

  /// How it stands now, after the words; quiet, or [subInk], bold when
  /// [subStrong].
  final String? sub;
  final Color? subInk;
  final bool subStrong;

  /// "You, 10:42": said, not drawn.
  final String when;

  /// "10:42": drawn at the end of the words.
  final String? time;
  final Widget? more;
  final VoidCallback? onTap;

  /// What the box is, said before its words (a fold that opens: "Button").
  final bool? semantics;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final fresh = TkFresh.of(context);
    final words = keepCodesWhole(this.words);
    final arrow = words.lastIndexOf(' → ');
    final spans = <InlineSpan>[
      if (arrow >= 0) ...[
        TextSpan(text: words.substring(0, arrow + 3)),
        // kit.tsx: a fresh line's new value `.tk-roll`s into place.
        if (!fresh)
          TextSpan(
            text: words.substring(arrow + 3),
            style: const TextStyle(fontWeight: FontWeight.w700, fontVariations: [FontVariation('wght', 700)]),
          )
        else
        WidgetSpan(
          alignment: PlaceholderAlignment.baseline,
          baseline: TextBaseline.alphabetic,
          child: TkRoll(
            value: words,
            child: Text(
              words.substring(arrow + 3),
              semanticsLabel: words.substring(arrow + 3),
              style: tkText(size: 13.8, weight: 700, lineHeight: 1.38, color: t.text),
            ),
          ),
        ),
      ] else
        TextSpan(text: words),
      if (sub != null && sub!.isNotEmpty)
        ...[
        // The dot before it as quiet as the time.
        TextSpan(text: sub!.startsWith('· ') ? ' · ' : ' ', style: TextStyle(color: t.muted)),
        TextSpan(
          text: sub!.startsWith('· ') ? sub!.substring(2) : sub,
          style: subStrong ? TextStyle(color: subInk ?? t.muted, fontWeight: FontWeight.w600, fontVariations: const [FontVariation('wght', 600)]) : TextStyle(color: subInk ?? t.muted),
        ),
        ],
    ];
    final said = Text.rich(TextSpan(children: spans), style: tkText(size: 13.8, lineHeight: 1.38, color: t.text));
    final line = (time ?? '').isEmpty
        ? said
        : WordsThenTime(
            words: said,
            time: ExcludeSemantics(child: Text(time!, style: tkText(size: 11.5, lineHeight: 1.4, color: t.muted).copyWith(fontFeatures: tkTabular))),
          );
    final first = ConstrainedBox(
      constraints: const BoxConstraints(minHeight: 22),
      child: Align(alignment: Alignment.centerLeft, widthFactor: 1, heightFactor: 1, child: line),
    );
    final dot = DiaryDot(mark ?? diaryMarkOf(this.words));
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 3),
      child: LayoutBuilder(
        builder: (context, box) => Center(
          child: ConstrainedBox(
            constraints: BoxConstraints(maxWidth: box.maxWidth * 0.92),
            child: Semantics(
              label: when,
              button: semantics,
              child: TkPress(
                onTap: onTap,
                // kit.tsx: a fresh line `.tk-land`s, lit in lime.
                child: TkLand(
                  fresh: fresh,
                  decoration: BoxDecoration(
                    color: TkPaperLook.pill(context),
                    borderRadius: BorderRadius.circular(17),
                    boxShadow: [BoxShadow(color: t.chatShadow, offset: const Offset(0, 1), blurRadius: 1)],
                  ),
                  child: Padding(
                    padding: const EdgeInsets.fromLTRB(8, 6, 12, 6),
                    // The round at the start of the first line, the words
                    // beside it (a wrapped line starts under the words, not
                    // under the round), the time after the last of them.
                    child: Stack(
                      children: [
                        Padding(
                          padding: const EdgeInsets.only(left: 30),
                          child: more == null ? first : TkSlipGrow(child: IntrinsicWidth(child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [first, Align(alignment: Alignment.centerLeft, child: more)]))),
                        ),
                        // Kept on the middle of the first line as the words grow.
                        Positioned(left: 0, top: math.max(0, (MediaQuery.textScalerOf(context).scale(19) - 22) / 2), child: fresh ? TkIn.pop(child: dot) : dot),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// A reference such as "P-F8N6E3" or "INV-0042" kept on one line: an
/// invisible word joiner (U+2060) after its hyphen, so large text never
/// breaks it as "P-" / "F8N6E3". It takes no room and needs no glyph.
String keepCodesWhole(String words) => words.replaceAllMapped(_codeHyphen, (m) => '${m[1]}-\u2060');

final _codeHyphen = RegExp(r'\b([A-Z0-9]+)-(?=[A-Z0-9])');

/// chat.css `.tk-progress`: the steps as a bar of [steps] columns, the one
/// it is at in words under it.
class CardProgress extends StatelessWidget {
  const CardProgress({super.key, required this.steps, required this.step});
  final List<String> steps;
  final int step;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    // The steps as dots on a line: those done (and the one it is at) filled
    // lime, the rest rings; the word under each, the one it is at bold.
    return Semantics(
      label: '${steps[step]}: step ${step + 1} of ${steps.length}',
      excludeSemantics: true,
      child: Stack(
        children: [
          Positioned(
            left: 0,
            right: 0,
            top: 5,
            child: FractionallySizedBox(widthFactor: 1 - 1 / steps.length, child: Container(height: 2, color: look.line)),
          ),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              for (var i = 0; i < steps.length; i++)
                Expanded(
                  child: Column(
                    children: [
                      Container(
                        width: 12,
                        height: 12,
                        decoration: BoxDecoration(
                          shape: BoxShape.circle,
                          color: i <= step ? look.lime : look.card,
                          border: i <= step ? null : Border.all(color: t.muted, width: 2),
                        ),
                      ),
                      const SizedBox(height: 4),
                      Text(
                        steps[i],
                        textAlign: TextAlign.center,
                        style: tkText(size: 10.5, weight: i == step ? 700 : 500, lineHeight: 1.2, color: i <= step ? t.text : t.muted),
                      ),
                    ],
                  ),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

/// The two ways to pay on an invoice's, bill's or order's card in a chat
/// (docs/spec/mobile-app-look.md, "Paying in the chat"; the drawing "Pay
/// in the chat"): "Pay by transfer" (soft, the bank's icon) over "Pay from
/// wallet" (filled), stacked the card's whole width. Pay by transfer is off
/// while a number is open for it (its card in the chat holds it); Pay from
/// wallet stays. [walletLabel] is "Ask to pay from wallet" for staff whose
/// payment goes for approval. Either may be left out.
/// In place of a card's ways to pay while a payment of it from the wallet
/// is on its way (by bank): "Paying ₦12,500…", no Pay; the card turns
/// Paid when it lands.
class PayingNote extends StatelessWidget {
  const PayingNote({super.key, this.amountKobo, this.reference = ''});
  final int? amountKobo;
  final String reference;

  /// "Paying ₦12,500…", or "Paying…" with no amount.
  static String words(int? kobo) => kobo != null && kobo > 0 ? 'Paying ${naira(kobo)}…' : 'Paying…';

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final w = words(amountKobo);
    return Semantics(
      container: true,
      liveRegion: true,
      label: reference.isEmpty ? w : '$w $reference',
      excludeSemantics: true,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 8),
        child: Row(
          children: [
            TkIcon('b-clock', size: 16, stroke: 2, color: t.muted),
            const SizedBox(width: 6),
            Expanded(child: Text(w, style: tkText(size: 13.5, weight: 600, lineHeight: 1.35, color: t.muted))),
          ],
        ),
      ),
    );
  }
}

class PayButtons extends StatelessWidget {
  const PayButtons({
    super.key,
    this.onTransfer,
    this.onWallet,
    this.walletLabel = 'Pay from wallet',
    this.transferOff = false,
    this.walletOff = false,
    this.busy = false,
    this.reference = '',
    this.amountKobo,
  });

  final VoidCallback? onTransfer;
  final VoidCallback? onWallet;
  final String walletLabel;
  final bool transferOff;

  /// Pay from wallet shown and off: paying bills from the wallet waits for
  /// a second person to approve it.
  final bool walletOff;
  final bool busy;

  /// The document's number and what is due, for a screen reader.
  final String reference;
  final int? amountKobo;

  @override
  Widget build(BuildContext context) {
    final what = [if (amountKobo != null) naira(amountKobo!), if (reference.isNotEmpty) reference].join(', ');
    final tail = what.isEmpty ? '' : ', $what';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        if (onTransfer != null)
          Opacity(
            opacity: transferOff ? 0.5 : 1,
            child: CardButton(label: 'Pay by transfer', icon: 'b-bank', lines: 2, busy: busy, semantics: 'Pay by transfer$tail', onTap: transferOff ? null : onTransfer),
          ),
        if (onTransfer != null && onWallet != null) const SizedBox(height: 6),
        if (onWallet != null)
          Opacity(
            opacity: walletOff ? 0.5 : 1,
            child: CardButton(label: walletLabel, icon: 'b-wallet', lines: 2, primary: true, busy: busy, semantics: '$walletLabel$tail', onTap: walletOff ? null : onWallet),
          ),
      ],
    );
  }
}
