// Businesses inside people chats (docs/spec/people-chatting.md §10.1, §11 A):
// a card shared into a chat with a person (a business, one of its products,
// one of your own orders or its delivery), opened live through the customer
// door as the person opening it; and "Your share", a card with the payer's
// bank details and Mark as paid. Taskiem moves no money between people.
// Also: picking people chats to share or forward to, and the bank account
// a share is paid to (`/v1/me/payout-account`).

import 'dart:async';
import 'dart:convert' show jsonEncode;

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart' show PasskeyCancelled;
import '../kit/forms.dart' show nairaKobo;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart' show TkCallout;
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart' show TkCheckedName, TkInWords, TkOpen, TkWordsLine, tkOpenFigure;
import '../kit/open_chats.dart' show TkMiddleSheet;
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkWrong, showTkOpenSheet, tkOnLine;
import '../kit/open_stock.dart' show TkTwoFields;
import '../kit/page.dart';
import '../kit/sheet.dart';
import '../kit/slip.dart';
import '../kit/sure.dart' show TkEvenText;
import '../kit/timeline.dart' show TkStageBar;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'chat_pick.dart';
import 'door.dart' show BusinessFace, deliveryRail, deliveryStep, deliverySteps, doorStamp, shortState, yourOrderStatus;
import 'groups.dart' show askSure, pickChatsAndGroups, pickOneOf;
import 'my_chat.dart' show OpenMyChat, chatWithBusiness, sayFailure;
import 'pay_transfer.dart' show spacedNumber;
import 'people.dart';
import 'saved_fill.dart' show SavedButton, fillSavedAccount;
import 'words.dart' hide deliverySteps;
import 'you_wallet.dart' show youProved;

String _str(Object? v) => v is String ? v : '';

/// A card's kind, small over it.
String peopleCardKind(PeopleCard c) => switch (c.type) {
  'product' => 'Product',
  'business' => 'Business',
  'order' => c.title.startsWith('Booking') ? 'Booking' : 'Order',
  'delivery' => 'Delivery',
  'split' => 'Your share',
  'basket' => 'Order together',
  _ => 'Card',
};

/// A bank account in one line: "GTBank · 0123456789 · Ada Obi".
String accountLine(PayoutAccount a) => [a.bank, a.accountNumber, a.accountName].where((s) => s.isNotEmpty).join(' · ');

/// A card in a people chat, a slip of paper: what it is and the time, its
/// business, its price or state, a delivery's progress, a share's amount
/// and who to pay; and under the seam what can be done (Open, Mark as paid).
class PeopleCardView extends StatelessWidget {
  const PeopleCardView({super.key, required this.card, required this.mine, this.person, this.onOpen, this.onPaid, this.onWallet, this.busy = false, this.time, this.over = const [], this.words = ''});
  final PeopleCard card;
  final bool mine;

  /// The chat's other person, by the name shown: who marked a share paid, if
  /// not the reader. Null in a group, where any member may.
  final String? person;

  /// The time (and ticks), at the top's end.
  final Widget? time;

  /// Over it on the slip (Forwarded, the message it answers).
  final List<Widget> over;

  /// Words sent with it.
  final String words;

  /// Open it live (not a share).
  final VoidCallback? onOpen;

  /// A share marked paid (true) or not yet (false).
  final ValueChanged<bool>? onPaid;

  /// Pay from my wallet (personal-money.md §10.1): a share sent to the
  /// reader, not paid, that their wallet can pay.
  final VoidCallback? onWallet;
  final bool busy;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = card;
    final (top, answers) = c.type == 'split' ? _split(context) : _shared(context);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: '${peopleCardKind(c)}: ${c.title}',
      child: TkSlipGrow(
        child: TkSlip(
          under: answers.isEmpty ? null : TkSlipStub([TkSlipAnswers(answers, start: true)]),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              ...over,
              ...top,
              if (words.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 9), child: Text(words, style: tkText(size: 15, lineHeight: 1.4, color: t.text))),
            ],
          ),
        ),
      ),
    );
  }

  /// A business, one of its products, an order or its delivery, or an order
  /// made together.
  (List<Widget>, List<TkSlipAnswer>) _shared(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = card;
    final business = c.business ?? '';
    final basket = c.type == 'basket' && business.isNotEmpty;
    final face = c.type == 'business' || basket;
    final d = c.delivery;
    final area = c.area ?? '';
    return (
      [
        TkSlipTop(
          label: [peopleCardKind(c), if (!face && business.isNotEmpty) business].join(' · '),
          time: time,
          title: basket ? business : c.title,
          big: true,
          lead: face ? ExcludeSemantics(child: BusinessFace(name: basket ? business : c.title, size: 44, letterSize: 15.5)) : null,
          under: [if (area.isNotEmpty) area, if (d != null) d.line].join('\n'),
          end: c.priceKobo == null ? null : Padding(padding: const EdgeInsets.only(top: 4), child: Text(naira(c.priceKobo!), style: tkText(size: 17, weight: 660, lineHeight: 1.4, color: t.text))),
          stamp: (c.state ?? '').isEmpty ? '' : shortState(yourOrderStatus(c.state!)).stamp,
          tone: doorStamp(c.state ?? ''),
        ),
        if (d != null) Padding(padding: const EdgeInsets.only(top: 11), child: deliveryRail(d)),
      ],
      [if (onOpen != null) slipAnswer(switch (c.type) { 'business' => 'See the business', 'basket' => 'Open basket', _ => 'Open' }, onOpen)],
    );
  }

  /// A share: its amount and what for, the account to pay it to.
  (List<Widget>, List<TkSlipAnswer>) _split(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = card;
    final paid = c.paid == true;
    final to = c.payTo;
    final wallet = !mine && !paid ? onWallet : null;
    final amount = c.amountKobo ?? 0;
    Future<void> copy() async {
      await Clipboard.setData(ClipboardData(text: to!.accountNumber));
      if (context.mounted) showTkToast(context, 'Account number copied');
    }

    return (
      [
        TkSlipTop(label: peopleCardKind(c), time: time, figure: naira(amount), stamp: paid ? 'Paid' : 'Not paid yet', tone: paid ? TkStampTone.good : TkStampTone.warn),
        if ((c.what ?? '').isNotEmpty) Padding(padding: const EdgeInsets.only(top: 7), child: Text('For ${c.what}', style: tkText(size: 14.5, lineHeight: 1.4, color: t.text))),
        if (to != null) ...[
          const SizedBox(height: 4),
          const TkSlipRule(),
          Text(mine ? 'To be paid to you at' : 'Pay to', style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
          Row(
            children: [
              Expanded(
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  alignment: Alignment.centerLeft,
                  child: Text(
                    spacedNumber(to.accountNumber),
                    semanticsLabel: to.accountNumber.split('').join(' '),
                    maxLines: 1,
                    style: tkText(size: 20, weight: 670, lineHeight: 1.35, letterSpacing: 0.3, color: t.text).copyWith(fontFeatures: const [FontFeature.tabularFigures()]),
                  ),
                ),
              ),
              if (!mine) ...[const SizedBox(width: 10), TkSlipWord(slipAnswer('Copy number', copy, icon: 'copy'), close: true, size: 14.4)],
            ],
          ),
          Text([to.bank, to.accountName].where((w) => w.isNotEmpty).join(' · '), style: tkText(size: 14.4, weight: 580, lineHeight: 1.35, color: t.text)),
        ],
        const SizedBox(height: 5),
        if (!paid)
          TkSlipSmall(
            mine
                ? 'They pay you by their bank app or their Taskiem wallet.'
                : wallet != null
                ? 'Pay from your Taskiem wallet, or by your bank app and mark it paid.'
                : 'Pay by your bank app. Taskiem does not check bank app payments.',
          ),
        if (paid && c.paidByMe != null) TkSlipSmall('Marked paid by ${c.paidByMe! ? 'you' : person ?? c.paidBy ?? 'someone else'}'),
      ],
      [
        if (onPaid != null) slipAnswer(paid ? 'Not paid yet' : 'Mark as paid', busy ? null : () => onPaid!(!paid), quiet: paid),
        if (wallet != null) slipAnswer('Pay from my wallet', busy ? null : wallet, said: 'Pay ${naira(amount)} from my wallet'),
      ],
    );
  }
}

/// A place sent in a chat, a slip of paper; Open in maps opens it in the
/// phone's own map app.
class PlaceSlip extends StatelessWidget {
  const PlaceSlip({super.key, required this.name, required this.onOpen, this.time, this.over = const [], this.words = ''});

  /// None: "A place".
  final String name;
  final VoidCallback onOpen;
  final Widget? time;
  final List<Widget> over;
  final String words;

  @override
  Widget build(BuildContext context) {
    final shown = name.isEmpty ? 'A place' : name;
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: 'Place: $shown',
      child: TkSlip(
        under: TkSlipStub([
          TkSlipAnswers([slipAnswer('Open in maps', onOpen, said: '$shown, open it in your map app')], start: true),
        ]),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            ...over,
            TkSlipTop(icon: 'b-pin', label: 'Place', time: time, title: shown, big: true),
            if (words.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 9), child: Text(words, style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).text))),
          ],
        ),
      ),
    );
  }
}

// --- opening a card live ---

/// A card opened live, through the customer door as the person opening it
/// (§10.1): a product's price now, the business's card, an order only when
/// it is theirs. Chat starts their own chat with the business (§10.2).
///
/// [load] reads it another way (a group's card: `GET
/// /v1/me/groups/{id}/messages/{message}/card`).
Future<void> showPeopleCard(BuildContext context, {required Auth auth, required String chat, required String message, required OpenMyChat openBusiness, void Function(String business, String reference)? openOrder, Future<OpenPeopleCardResponse> Function()? load}) =>
    showTkOpenSheet<void>(context, (_) => _LiveCardSheet(auth: auth, chat: chat, message: message, openBusiness: openBusiness, openOrder: openOrder, load: load));

class _LiveCardSheet extends StatefulWidget {
  const _LiveCardSheet({required this.auth, required this.chat, required this.message, required this.openBusiness, this.openOrder, this.load});
  final Future<OpenPeopleCardResponse> Function()? load;
  final Auth auth;
  final String chat;
  final String message;
  final OpenMyChat openBusiness;
  final void Function(String business, String reference)? openOrder;

  @override
  State<_LiveCardSheet> createState() => _LiveCardSheetState();
}

class _LiveCardSheetState extends State<_LiveCardSheet> {
  OpenPeopleCardResponse? _r;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await (widget.load ?? () => widget.auth.api.openPeopleCard(id: widget.chat, message: widget.message))();
      if (mounted) setState(() => _r = r);
    } on ApiError catch (e) {
      if (mounted) setState(() => _error = e.status == 403 ? 'This business is not taking messages from you.' : e.message);
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _chat(String business, {String? tool}) async {
    final nav = Navigator.of(context);
    nav.pop();
    await chatWithBusiness(nav.context, widget.auth, widget.openBusiness, business: business, name: _r?.live.business?.name ?? _r?.card.business ?? '', from: 'shared', tool: tool);
  }

  @override
  Widget build(BuildContext context) {
    final r = _r;
    final c = r?.card;
    final live = r?.live;
    return TkAppLook(child: c == null || live == null ? _reading(context) : _opened(context, c, live));
  }

  /// Until it is read, or when it cannot be.
  Widget _reading(BuildContext context) => TkSheet(
    title: 'Shared card',
    crumb: 'Shared in this chat',
    fit: true,
    body: ListView(
      shrinkWrap: true,
      padding: EdgeInsets.fromLTRB(16, 0, 16, 24 + MediaQuery.paddingOf(context).bottom),
      children: [_error == null ? const TkLoading(label: 'Loading…') : TkWrong(_error!)],
    ),
  );

  Widget _opened(BuildContext context, PeopleCard c, OpenPeopleCardResponseLive live) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    Widget words(String w, {Color? ink, double top = 7}) => Padding(
      padding: EdgeInsets.fromLTRB(12, top, 12, 0),
      child: TkEvenText(w, style: tkText(size: 16, weight: ink == null ? 400 : 600, lineHeight: 1.45, color: ink ?? t.text)),
    );
    Widget quiet(String w) => Padding(
      padding: const EdgeInsets.fromLTRB(12, 7, 12, 0),
      child: TkEvenText(w, style: tkText(size: 15.5, lineHeight: 1.45, color: t.muted)),
    );
    // Whole, as every record: smaller before it is cut.
    Widget figure(int kobo) => Padding(
      padding: const EdgeInsets.only(top: 12),
      child: FittedBox(fit: BoxFit.scaleDown, child: Text(naira(kobo), style: tkOpenFigure(size: 38, color: t.text))),
    );
    Widget note(String icon, String title, String sub, {bool warn = false}) => Padding(
      padding: const EdgeInsets.only(top: 16),
      child: TkCallout(leading: TkIcon(icon, size: 24, stroke: 1.8, color: warn ? look.orangeInk : look.icon), color: look.orange, title: title, sub: sub, subLines: 4),
    );
    final business = c.businessId ?? '';
    final body = <Widget>[];
    var title = c.title;
    var line = c.business ?? '';
    var icon = 'b-box';
    String ctaWords = '';
    VoidCallback? cta;
    switch (c.type) {
      case 'product':
        icon = 'b-bag';
        final p = live.product;
        title = p?.name ?? c.title;
        line = (c.business ?? '').isEmpty ? '' : 'From ${c.business}${(c.area ?? '').isEmpty ? '' : ', ${c.area}'}';
        if (p == null) {
          if (c.priceKobo != null) body.add(quiet('${naira(c.priceKobo!)} when shared'));
          body.add(note('b-alert', 'They no longer sell this', 'What was shared is all there is to see.', warn: true));
        } else {
          if (p.priceKobo != null) {
            body.add(figure(p.priceKobo!));
            if (c.priceKobo != null && c.priceKobo != p.priceKobo) body.add(quiet('It was ${naira(c.priceKobo!)} when shared'));
          }
          body.add(
            !p.available
                ? words('Not available now', ink: look.redInk)
                : (p.fewLeft != null ? words('Only ${p.fewLeft} left', ink: look.orangeInk) : words('Available', ink: look.on)),
          );
          if ((p.description ?? '').isNotEmpty) body.add(words(p.description!, top: 12));
        }
        if (business.isNotEmpty) {
          ctaWords = 'Order from their shop';
          cta = () => _chat(business, tool: 'shop');
        }
      case 'business':
        icon = 'b-store';
        final b = live.business;
        title = b?.name ?? c.title;
        line = b?.area ?? c.area ?? '';
        if (b?.openNow != null) body.add(b!.openNow! ? words('Open now', ink: look.on, top: 4) : words('Closed now', ink: t.muted, top: 4));
        if ((b?.tagline ?? '').isNotEmpty) body.add(words(b!.tagline!, top: 12));
        if (b == null) body.add(note('b-alert', 'This business is not showing itself now', 'What was shared is all there is to see.', warn: true));
        if (business.isNotEmpty && (b == null || b.takesChats)) {
          ctaWords = 'Chat with them';
          cta = () => _chat(business);
        }
      default:
        final o = live.order;
        icon = c.type == 'delivery' ? 'b-bike' : (c.title.startsWith('Booking') ? 'b-calendar' : 'b-box');
        if (live.yours && o != null) {
          final d = live.delivery;
          final ink = o.state == 'cancelled' ? look.redInk : look.on;
          final way = d == null
              ? null
              : Padding(
                  padding: const EdgeInsets.fromLTRB(4, 16, 4, 4),
                  child: TkStageBar(
                    label: d.line,
                    now: deliveryStep(d),
                    stages: [for (final (i, s) in deliverySteps.indexed) (label: s, fill: i <= deliveryStep(d) ? 1.0 : 0.0, faint: false)],
                  ),
                );
          if (c.type == 'delivery' && d != null) {
            body.addAll([
              words(d.line, ink: ink),
              way!,
              const SizedBox(height: 6),
              TkLines([('Order', yourOrderStatus(o.state)), if (o.summary.isNotEmpty) ('What', o.summary), ('Total', naira(o.totalKobo))]),
            ]);
          } else {
            body.addAll([
              figure(o.totalKobo),
              words(yourOrderStatus(o.state), ink: ink),
              if (o.summary.isNotEmpty) words(o.summary, top: 12),
              if (d != null) ...[quiet(d.line), way!],
            ]);
          }
          if (widget.openOrder != null) {
            ctaWords = 'See your order';
            cta = () {
              Navigator.of(context).pop();
              widget.openOrder!(o.businessId, o.reference);
            };
          }
        } else {
          if ((c.state ?? '').isNotEmpty) body.add(quiet('${yourOrderStatus(c.state!)} when shared'));
          body.add(note('b-people', 'This order is not yours', 'So only what was shared shows.'));
        }
    }
    return TkMiddleSheet(
      crumb: '${peopleCardKind(c)} shared in this chat',
      icon: icon,
      title: title,
      line: line,
      footer: cta == null ? TkCta(label: 'Close', waits: false, onTap: () => Navigator.of(context).pop()) : TkCta(label: ctaWords, waits: false, onTap: cta),
      children: [...body, const SizedBox(height: 10)],
    );
  }
}

// --- picking people chats ---

/// People chats to send to: up to [max], from the chats you have with
/// people, archived ones too (not requests, not blocked, not a deleted or
/// suspended account); null when put away.
Future<List<String>?> pickPeopleChats(BuildContext context, Auth auth, {required String title, required String what, int max = 5, String? except}) =>
    openChatPick<List<String>>(context, _PeoplePicker(auth: auth, title: title, what: what, max: max, except: except));

class _PeoplePicker extends StatefulWidget {
  const _PeoplePicker({required this.auth, required this.title, required this.what, required this.max, this.except});
  final Auth auth;
  final String title;
  final String what;
  final int max;
  final String? except;

  @override
  State<_PeoplePicker> createState() => _PeoplePickerState();
}

class _PeoplePickerState extends State<_PeoplePicker> {
  List<PeopleChat>? _open;
  List<PeopleChat> _away = const [];
  String? _error;
  final _picked = <String>[];

  /// The next page of the chats, then of the archived ones (`before`).
  String? _nextOpen;
  String? _nextAway;

  @override
  void initState() {
    super.initState();
    _load();
  }

  bool _can(PeopleChat c) => !c.request && !c.gone && !c.blocked && c.suspended != true && c.id != widget.except;

  /// The chats, and the archived ones after them.
  List<PeopleChat>? get _chats {
    final open = _open;
    if (open == null) return null;
    final seen = <String>{};
    return [for (final c in [...open, ..._away]) if (_can(c) && seen.add(c.id)) c];
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listPeopleChats();
      ListPeopleChatsResponse? a;
      try {
        a = await widget.auth.api.listPeopleChats(archived: '1');
      } on Object {
        // The archived ones are left out this time.
      }
      if (!mounted) return;
      setState(() {
        _open = r.chats;
        _nextOpen = r.more ? r.next : null;
        _away = [...?a?.chats.where((c) => c.archived)];
        _nextAway = a != null && a.more ? a.next : null;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  /// The next page: of the chats while there are more, then of the
  /// archived ones.
  Future<void> _more() async {
    final open = _nextOpen;
    try {
      if (open != null) {
        final r = await widget.auth.api.listPeopleChats(before: open);
        if (mounted) setState(() => (_open = [...?_open, ...r.chats], _nextOpen = r.more ? r.next : null));
      } else if (_nextAway != null) {
        final r = await widget.auth.api.listPeopleChats(archived: '1', before: _nextAway);
        if (mounted) setState(() => (_away = [..._away, ...r.chats.where((c) => c.archived)], _nextAway = r.more ? r.next : null));
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  void _toggle(String id) {
    if (!_picked.contains(id) && _picked.length >= widget.max) {
      showTkToast(context, widget.max == 1 ? 'Choose one chat.' : 'At most ${widget.max} chats at once.', error: true);
      return;
    }
    setState(() {
      if (!_picked.remove(id)) _picked.add(id);
    });
  }

  @override
  Widget build(BuildContext context) {
    final chats = _chats;
    return ChatPickView(
      transport: widget.auth.transport,
      title: widget.title,
      what: widget.what,
      max: widget.max,
      error: _error,
      picked: _picked,
      onToggle: _toggle,
      onSend: () => Navigator.of(context).pop(List.of(_picked)),
      onMore: _nextOpen != null || _nextAway != null ? _more : null,
      rows: chats == null
          ? null
          : [for (final c in chats) (key: c.id, name: c.name, sub: c.archived ? 'Archived' : '', photo: c.person?.photo, group: false)],
    );
  }
}

/// Client ids of shares that may have reached a chat without an answer
/// (offline, cut off, the server failing), by chat and card: the same
/// card shared to the same chat again goes with the same id, so the server
/// keeps one.
final _unsureShares = <String, String>{};
var _shareN = 0;

/// Shares [card] (a business, one of its products, one of your orders)
/// into chats with people and groups the person picks (§10.1; 5b "Share
/// with someone into groups"): only groups they may post in now (not one
/// they left, closed, or where only admins post and they aren't one); says
/// how it went.
Future<void> shareWithPeople(BuildContext context, Auth auth, SendPeopleMessageRequestCard card, {required String what}) async {
  final to = await pickChatsAndGroups(context, auth, title: 'Share with', what: what);
  if (to == null || (to.chats.isEmpty && to.groups.isEmpty) || !context.mounted) return;
  var sent = 0;
  String? problem;
  final shared = jsonEncode(card.toJson());
  Future<void> one(String key, Future<void> Function(String client) send) async {
    final client = _unsureShares.remove(key) ?? newClientId(DateTime.now(), ++_shareN);
    try {
      await send(client);
      sent++;
    } on Object catch (e) {
      if (e is! ApiError || e.status >= 500) _unsureShares[key] = client;
      problem ??= sayFailure(e);
    }
  }

  for (final id in to.chats) {
    await one('$id $shared', (client) => auth.api.sendPeopleMessage(id: id, body: SendPeopleMessageRequest(card: card, clientId: client)));
  }
  for (final id in to.groups) {
    await one(
      'group:$id $shared',
      (client) => auth.api.sendGroupMessage(id: id, body: SendGroupMessageRequest(card: SendGroupMessageRequestCard.fromJson(card.toJson()), clientId: client)),
    );
  }
  if (!context.mounted) return;
  if (problem != null) {
    showTkToast(context, sent == 0 ? problem! : 'Shared with $sent. $problem', error: true);
  } else {
    showTkToast(context, sent == 1 ? 'Shared' : 'Shared with $sent chats');
  }
}

// --- what to share, from a people chat ---

/// What the + of a people chat offers.
enum PeopleShare { photo, file, place, business, product, order, delivery, split, together }

/// The + by the box of a people chat: a photo or a file, a card of a
/// business you chat with, one of its products, one of your orders or
/// its delivery, or your share of something paid.
///
/// [together]: "Order together" is offered (a group one may post in, or
/// a people chat no longer a request: 5b C).
Future<PeopleShare?> showPeopleShareMenu(BuildContext context, {bool together = false}) => showTkOpenSheet<PeopleShare>(context, (_) => _ShareMenu(together: together));

class _ShareMenu extends StatelessWidget {
  const _ShareMenu({this.together = false});
  final bool together;

  @override
  Widget build(BuildContext context) {
    Widget row(PeopleShare k, String icon, String name, String sub) =>
        TkListRow(title: name, titleLines: 2, sub: sub, subLines: 2, icon: icon, onTap: () => Navigator.of(context).pop(k));
    return TkAppLook(
      child: TkSheet(
        title: 'Send',
        fit: true,
        body: ListView(
          shrinkWrap: true,
          padding: EdgeInsets.fromLTRB(16, 0, 16, 18 + MediaQuery.paddingOf(context).bottom),
          children: [
            TkSection(
              inset: 56,
              children: [
                row(PeopleShare.photo, 'b-camera', 'A photo', 'Up to 10 MB'),
                row(PeopleShare.file, 'b-file', 'A document', 'PDF, Word, Excel or text, up to 25 MB'),
                row(PeopleShare.place, 'b-pin', 'A place', 'Where you are now, sent once'),
              ],
            ),
            TkSection(
              title: 'From Taskiem',
              inset: 56,
              children: [
                row(PeopleShare.business, 'b-store', 'A business', 'One you chat with'),
                row(PeopleShare.product, 'b-bag', 'A product', 'From the shop of a business you chat with'),
                row(PeopleShare.order, 'b-box', 'One of your orders', 'Its card: what, and its state'),
                row(PeopleShare.delivery, 'b-bike', 'A delivery', 'How far the rider has got with your order'),
              ],
            ),
            TkSection(
              title: 'Together',
              inset: 56,
              children: [
                if (together) row(PeopleShare.together, 'b-cart', 'Order together', 'A shared basket from one business: each adds their own'),
                row(PeopleShare.split, 'b-money', 'Your share', 'Ask them for their share of something you paid'),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

/// A card to share of [kind]: chosen from the person's business chats,
/// a business's shop, or their orders; null when put away.
Future<SendPeopleMessageRequestCard?> pickShareCard(BuildContext context, Auth auth, PeopleShare kind) =>
    showTkOpenSheet<SendPeopleMessageRequestCard>(context, (_) => _CardPicker(auth: auth, kind: kind));

class _CardPicker extends StatefulWidget {
  const _CardPicker({required this.auth, required this.kind});
  final Auth auth;
  final PeopleShare kind;

  @override
  State<_CardPicker> createState() => _CardPickerState();
}

class _CardPickerState extends State<_CardPicker> {
  List<PersonChat>? _chats;
  List<PersonOrder>? _orders;

  /// A product's business, chosen: its shop's items.
  PersonChat? _shopOf;
  List<ShopItem>? _items;
  String? _error;

  TaskiemApi get _api => widget.auth.api;
  bool get _byOrder => widget.kind == PeopleShare.order || widget.kind == PeopleShare.delivery;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      if (_byOrder) {
        final r = await _api.myOrders();
        if (mounted) setState(() => _orders = r.orders);
      } else {
        final r = await _api.listMyChats();
        if (mounted) setState(() => _chats = r.chats.where((c) => !c.blockedYou).toList());
      }
    } on ApiError catch (e) {
      if (mounted) setState(() => e.status == 404 ? (_byOrder ? _orders = const [] : _chats = const []) : _error = e.message);
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _shop(PersonChat c) async {
    setState(() => (_shopOf = c, _items = null, _error = null));
    try {
      final r = await _api.myChatShop(id: c.id);
      if (mounted) setState(() => _items = r.items.where((i) => i.available).toList());
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  void _pick(SendPeopleMessageRequestCard c) => Navigator.of(context).pop(c);

  @override
  Widget build(BuildContext context) {
    final rows = <Widget>[];
    final shopOf = _shopOf;
    Widget none(String icon, String title, String line) => TkEmpty(mark: icon, ring: true, title: title, line: line);
    if (_byOrder) {
      final orders = _orders;
      if (orders != null && orders.isEmpty) rows.add(none('b-box', 'No orders yet', 'Orders you place with businesses show here.'));
      if (orders != null && orders.isNotEmpty) {
        rows.add(TkPanel(
          inset: 56,
          children: [
            for (final o in orders)
              TkListRow(
                title: o.business,
                titleLines: 2,
                sub: '${o.reference} · ${o.summary.isEmpty ? yourOrderStatus(o.state) : o.summary}',
                subLines: 2,
                icon: widget.kind == PeopleShare.delivery ? 'b-bike' : 'b-box',
                amountKobo: o.totalKobo,
                onTap: () => _pick(SendPeopleMessageRequestCard(type: widget.kind == PeopleShare.delivery ? 'delivery' : 'order', businessId: o.businessId, reference: o.reference)),
              ),
          ],
        ));
      }
    } else if (shopOf != null) {
      final items = _items;
      if (items != null && items.isEmpty) rows.add(none('b-bag', 'Nothing to share', 'Their shop has nothing available now.'));
      if (items != null && items.isNotEmpty) {
        rows.add(TkPanel(
          inset: 56,
          children: [
            for (final i in items)
              TkListRow(
                title: i.name,
                titleLines: 2,
                sub: i.category ?? '',
                icon: 'b-bag',
                amountKobo: i.priceKobo,
                onTap: () => _pick(SendPeopleMessageRequestCard(type: 'product', businessId: shopOf.business, itemId: i.id)),
              ),
          ],
        ));
      }
    } else {
      final chats = _chats;
      if (chats != null && chats.isEmpty) rows.add(none('b-store', 'No businesses yet', 'Businesses you chat with show here.'));
      if (chats != null && chats.isNotEmpty) {
        rows.add(TkPanel(
          inset: 66,
          children: [
            for (final c in chats)
              TkListRow(
                title: c.name,
                titleLines: 2,
                sub: widget.kind == PeopleShare.product ? 'See their shop' : 'Share their card',
                face: BusinessFace(name: c.name, urls: c.photo?.urls, size: 46),
                trailing: const TkGoes(),
                onTap: () => widget.kind == PeopleShare.product ? _shop(c) : _pick(SendPeopleMessageRequestCard(type: 'business', businessId: c.business)),
              ),
          ],
        ));
      }
    }
    final loading = _error == null && ((_byOrder && _orders == null) || (!_byOrder && shopOf == null && _chats == null) || (shopOf != null && _items == null));
    return TkAppLook(
      child: TkSheet(
        title: switch (widget.kind) {
          PeopleShare.product => shopOf == null ? 'A product' : shopOf.name,
          PeopleShare.order => 'One of your orders',
          PeopleShare.delivery => 'A delivery',
          _ => 'A business',
        },
        crumb: shopOf == null ? 'Share' : 'Share a product',
        fit: true,
        onBack: shopOf == null ? null : () => setState(() => (_shopOf = null, _items = null, _error = null)),
        body: ListView(
          shrinkWrap: true,
          padding: EdgeInsets.fromLTRB(16, 0, 16, 18 + MediaQuery.paddingOf(context).bottom),
          children: [
            if (_error != null) TkWrong(_error!),
            if (loading) const TkLoading(label: 'Loading…'),
            ...rows,
          ],
        ),
      ),
    );
  }
}

// --- your share ---

/// "Your share" (§11 A): how much, what for, and the bank account to be
/// paid to (your saved one, or one typed here). Null when put away.
Future<SendPeopleMessageRequestCard?> showSplitForm(BuildContext context, Auth auth) =>
    showTkOpenSheet<SendPeopleMessageRequestCard>(context, (_) => _SplitForm(auth: auth));

class _SplitForm extends StatefulWidget {
  const _SplitForm({required this.auth});
  final Auth auth;

  @override
  State<_SplitForm> createState() => _SplitFormState();
}

class _SplitFormState extends State<_SplitForm> {
  final _amount = TextEditingController();
  final _what = TextEditingController();
  final _bank = TextEditingController();
  final _number = TextEditingController();
  final _name = TextEditingController();
  PayoutAccount? _saved;
  bool _loaded = false;

  /// Typing another account than the saved one.
  bool _other = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.getPayoutAccount();
      final a = r.account;
      if (mounted) setState(() => _saved = a is Map ? PayoutAccount.fromJson(a.cast<String, dynamic>()) : null);
    } on Object {
      // None saved: typed here.
    }
    if (mounted) setState(() => _loaded = true);
  }

  @override
  void dispose() {
    for (final c in [_amount, _what, _bank, _number, _name]) {
      c.dispose();
    }
    super.dispose();
  }

  void _send() {
    final kobo = nairaKobo(_amount.text);
    final what = _what.text.trim();
    if (kobo == null || kobo < 100) return setState(() => _error = 'Write how much their share is, at least ₦1.');
    if (what.isEmpty) return setState(() => _error = 'Write what it is for.');
    PayoutAccount? to;
    if (_saved == null || _other) {
      final number = _number.text.replaceAll(RegExp(r'\s'), '');
      if (_bank.text.trim().isEmpty || !RegExp(r'^\d{10}$').hasMatch(number) || _name.text.trim().isEmpty) {
        return setState(() => _error = 'Write the bank, the 10-digit account number and the name on the account.');
      }
      to = PayoutAccount(bank: _bank.text.trim(), accountNumber: number, accountName: _name.text.trim());
    }
    Navigator.of(context).pop(SendPeopleMessageRequestCard(type: 'split', amountKobo: kobo, what: what, payTo: to));
  }

  /// A saved bank account (saved objects §6.4), one picker at a time.
  bool _picking = false;
  Future<void> _fromSaved() async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      await fillSavedAccount(context, widget.auth, bank: _bank, number: _number, name: _name);
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final saved = _saved;
    return TkFormSheet(
      title: 'Your share',
      crumb: 'Ask for their part of something you paid',
      fit: true,
      action: 'Send',
      onAction: _loaded ? _send : null,
      wrong: _error,
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'Their share', child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 44, hint: '0', max: 20)),
            TkKitField(label: 'What it is for', child: TkTextBox(controller: _what, hint: 'The cake for Bisi', max: 120, voice: false)),
            if (saved == null || _other) ...[
              TkKitField(
                label: 'Bank',
                child: TkTextBox(controller: _bank, hint: 'GTBank', end: SavedButton(semantics: 'Fill from a saved bank account', picking: _picking, onPressed: _fromSaved)),
              ),
              TkTwoFields(
                TkKitField(label: 'Account number', child: TkTextBox(controller: _number, digits: 10, hint: '10 digits')),
                TkKitField(label: 'Name on the account', child: TkTextBox(controller: _name)),
              ),
            ],
          ],
        ),
        if (saved != null && !_other)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkListRow(over: 'Paid to your saved account', title: [saved.bank, saved.accountNumber].where((s) => s.isNotEmpty).join(' · '), titleLines: 2, sub: saved.accountName, icon: 'b-bank'),
              Padding(padding: const EdgeInsets.only(left: 44), child: TkWordsLine(TkInWords(label: 'Use another account', size: 15.5, onTap: () => setState(() => _other = true)), top: 4)),
            ],
          ),
        const TkQuiet('They pay you by their bank app. Taskiem moves no money and does not check the account.'),
      ],
    );
  }
}

// --- the bank account to be paid to ---

/// Settings > Your bank account for shares (`/v1/me/payout-account`):
/// the account a share asks friends to pay to. Kept sealed; never checked
/// by Taskiem, which moves no money.
class PayoutAccountPage extends StatefulWidget {
  const PayoutAccountPage({super.key, required this.auth, this.backLabel = 'Back to Settings'});
  final Auth auth;
  final String backLabel;

  @override
  State<PayoutAccountPage> createState() => _PayoutAccountPageState();
}

class _PayoutAccountPageState extends State<PayoutAccountPage> {
  final _bank = TextEditingController();
  final _number = TextEditingController();
  final _name = TextEditingController();
  PayoutAccountAnswer? _a;
  String? _error;
  bool _busy = false;

  /// The banks the bank can name an account at (GET /v1/me/wallet/banks):
  /// chosen from, and the bank names the account (Your bank account, where
  /// withdrawals go: personal-money.md §10.2). Null where Taskiem has
  /// none: the bank and name typed, as for shares.
  List<YouWalletBanksResponseBanksItem>? _banks;
  String? _bankCode;

  @override
  void initState() {
    super.initState();
    _number.addListener(() => setState(() {}));
    _load();
  }

  @override
  void dispose() {
    _bank.dispose();
    _number.dispose();
    _name.dispose();
    super.dispose();
  }

  void _show(PayoutAccountAnswer a) {
    final acc = a.account;
    if (acc is Map) {
      final p = PayoutAccount.fromJson(acc.cast<String, dynamic>());
      _bank.text = p.bank;
      _bankCode = p.bankCode;
      _number.text = p.accountNumber;
      _name.text = p.accountName;
    } else {
      _bank.clear();
      _bankCode = null;
      _number.clear();
      _name.clear();
    }
    _a = a;
  }

  Future<void> _load() async {
    unawaited(() async {
      try {
        final b = (await widget.auth.api.youWalletBanks()).banks;
        if (mounted) setState(() => _banks = b);
      } on Object {
        // Typed, as before.
      }
    }());
    try {
      final a = await widget.auth.api.getPayoutAccount();
      if (mounted) setState(() => _show(a));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _pickBank() async {
    final banks = _banks ?? const [];
    final code = await pickOneOf(
      context,
      title: 'Your bank',
      searchHint: 'Search banks',
      value: _bankCode,
      choices: [for (final b in banks) (b.code ?? '', b.name ?? '', '')],
    );
    if (code == null || !mounted) return;
    setState(() {
      _bankCode = code;
      _bank.text = banks.firstWhere((b) => b.code == code).name ?? '';
    });
  }

  bool get _byBank => _banks != null && _banks!.isNotEmpty;

  /// What is in the boxes is the saved account the bank named.
  bool get _named {
    final acc = _a?.account;
    if (_a?.checked != true || acc is! Map || _name.text.isEmpty) return false;
    final p = PayoutAccount.fromJson(acc.cast<String, dynamic>());
    return p.bankCode == _bankCode && p.accountNumber == _number.text.replaceAll(RegExp(r'\s'), '');
  }

  Future<void> _save() async {
    final number = _number.text.replaceAll(RegExp(r'\s'), '');
    if (_byBank) {
      if (_bankCode == null || !RegExp(r'^\d{10}$').hasMatch(number)) return setState(() => _error = 'Choose your bank and write the 10-digit account number.');
    } else if (_bank.text.trim().isEmpty || !RegExp(r'^\d{10}$').hasMatch(number) || _name.text.trim().isEmpty) {
      return setState(() => _error = 'Write the bank, the 10-digit account number and the name on the account.');
    }
    setState(() => (_busy = true, _error = null));
    try {
      // Chosen from the banks: the bank names the account (its name, not
      // one typed).
      PutPayoutAccountRequest body({String? pin, Map<String, dynamic>? passkey}) => PutPayoutAccountRequest(
        bank: _bank.text.trim(),
        bankCode: _byBank ? _bankCode : null,
        accountNumber: number,
        accountName: _byBank ? '' : _name.text.trim(),
        pin: pin,
        passkey: passkey,
      );
      final a = await _proved((pin, passkey) => widget.auth.api.putPayoutAccount(body: body(pin: pin, passkey: passkey)), 'Change your bank account to ${_bank.text.trim()} ••${number.substring(6)}');
      if (!mounted || a == null) return;
      setState(() => _show(a));
      showTkToast(context, 'Saved');
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  /// A saved bank account (saved objects §6.4), one picker at a time.
  bool _picking = false;
  Future<void> _fromSaved() async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      await fillSavedAccount(context, widget.auth, bank: _bank, number: _number, name: _name);
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  /// [call] as is; when the server asks for a step up (a change to a bank
  /// account the bank named: 403 step_up), the PIN sheet with [line] (or a
  /// passkey, from it or alone, as the server's `methods` say), and [call]
  /// again with it. Null when the person closed the sheet.
  Future<T?> _proved<T>(Future<T> Function(String? pin, Map<String, dynamic>? passkey) call, String line) async {
    try {
      return await youProved<T>(context, widget.auth, 'you.bank_account', line, call);
    } on PasskeyCancelled {
      return null;
    }
  }

  Future<void> _remove() async {
    final yes = await askSure(
      context,
      title: 'Remove your bank account?',
      body: 'Withdrawals need one.${_a?.checked == true ? ' They stop now, and start again 24 hours after you remove it, once you save another.' : ''} Cards you already sent keep the account they show.',
      ok: 'Remove',
      danger: true,
      icon: 'b-bank',
    );
    if (!yes || !mounted) return;
    setState(() => (_busy = true, _error = null));
    try {
      final done = await _proved((pin, passkey) async {
        await widget.auth.api.deletePayoutAccount(body: DeletePayoutAccountRequest(pin: pin, passkey: passkey));
        return true;
      }, 'Remove your bank account');
      if (!mounted || done == null) return;
      setState(() => _show(const PayoutAccountAnswer(account: null, checked: false, words: '')));
      showTkToast(context, 'Removed');
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = _a;
    return TkPageScreen(
      title: 'Your bank account',
      backLabel: widget.backLabel,
      foot: TkCta(label: _busy ? 'Saving…' : 'Save', onTap: _busy ? null : _save),
      children: [
        tkOnLine(
          Text(
            (a?.words ?? '').isNotEmpty ? a!.words : (_byBank ? 'Withdrawals from your wallet go only here, and friends pay you back to it. The bank names the account.' : 'Friends pay your share to this account, by their own bank app. Taskiem moves no money and does not check it.'),
            style: tkText(size: 15.5, lineHeight: 1.45, color: t.muted),
          ),
        ),
        // The bank named it: changing or removing it stops withdrawals a day.
        if (a?.checked == true)
          tkOnLine(
            Text(switch (DateTime.tryParse('${a?.withdrawFrom ?? ''}')) {
              final from? => 'Your bank account changed: withdrawals reach it from ${whenInWords(from, DateTime.now())}.',
              _ => 'If you change it or remove it, withdrawals stop for 24 hours.',
            }, style: tkText(size: 15.5, lineHeight: 1.45, color: t.muted)),
          ),
        if (a == null && _error == null) const TkLoading(label: 'Loading…'),
        TkFormGroup(
          children: [
            if (_byBank)
              TkKitField(label: 'Bank', field: false, child: TkPickBox(label: 'Bank', shown: _bank.text.trim().isEmpty ? 'Choose your bank' : _bank.text.trim(), onTap: _pickBank))
            else
              TkKitField(
                label: 'Bank',
                child: TkTextBox(controller: _bank, hint: 'GTBank', end: SavedButton(semantics: 'Fill from a saved bank account', picking: _picking, busy: _busy, onPressed: _fromSaved)),
              ),
            TkKitField(
              label: 'Account number',
              // The bank's name for it, once it named it: this account only,
              // not another being written over it.
              under: _byBank && _named ? TkCheckedName(_name.text) : null,
              child: TkTextBox(controller: _number, digits: 10, hint: '10 digits'),
            ),
            if (!_byBank) TkKitField(label: 'Name on the account', child: TkTextBox(controller: _name)),
          ],
        ),
        if (_error != null) TkWrong(_error!),
        if (a?.account is Map)
          TkPanel(
            inset: 56,
            children: [TkListRow(title: 'Remove it', icon: 'b-trash', danger: true, onTap: _busy ? null : _remove)],
          ),
      ],
    );
  }
}

/// A share card's request in words, for the picker's line.
String shareWhat(SendPeopleMessageRequestCard c) => switch (c.type) {
  'split' => 'Your share: ${naira(c.amountKobo ?? 0)}',
  'business' => 'A business',
  'product' => 'A product',
  'delivery' => 'A delivery',
  _ => 'An order${_str(c.reference).isEmpty ? '' : ' ${c.reference}'}',
};
