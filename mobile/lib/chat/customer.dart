// A customer's conversation (docs/spec/chat-five-more-flows.md, phase 1;
// web/src/pages/CustomerChat.tsx, lib/customerchat.ts): a customer who
// wrote to the business's own WhatsApp number is a thread in the chat;
// staff who handle orders answer there, and the answer goes from the
// business's number. Within 24 hours of their last message a reply goes as
// words; after, as a WhatsApp message they answer to carry on (on one
// line, up to 900 characters). A customer who sent STOP gets nothing.
//
// A customer who chats in the Taskiem app (taskiem-for-everyone §8.3) is a
// thread of the line `app`: no 24-hour window and no templates, rich
// replies (customer_app.dart), photos and files both ways, typing, and
// Block both ways ("This customer has stopped messages").
//
// One customer on both lines (taskiem-for-everyone §11): a person in the
// app whose verified phone wrote to the business's own WhatsApp number is
// one row and one thread. Each message is marked "on WhatsApp" or "in the
// app"; the head shows each line's state (STOP, Block); the box chooses the
// line a reply goes on (the line they last wrote on, unless switched), a
// line that cannot take a message is not offered and says why; on WhatsApp
// the 24 hours and the template hold; cards, offers and files go in the app.

import 'receipts.dart' show openCreditPage, openDocPdf, openReceiptPage;
import 'pay_chip.dart' show PayChip, mayHoldAccount, mayPayFromMessages;
import 'save_as.dart' show saveAsItems, saveNamed;
import 'saved_card.dart' show askShare, saveSavedCard, sendSaved;
import 'saved_picks.dart';
import 'dart:async';

import 'package:flutter/material.dart' show InputDecoration, Material, MaterialType, TextField;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/session.dart' show uuid4;
import '../kit/icon.dart';
import '../kit/keyboard.dart';
import '../kit/kit.dart';
import '../kit/photo_bubble.dart';
import '../kit/mobile.dart' show TkChips, afterSlideIn;
import '../kit/modal.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'chats.dart';
import 'attachments.dart';
import 'composer.dart' show BoxQuote, BoxTop, BoxWords, EditDraft, Pickers, boxColor;
import 'edits.dart';
import 'customer_app.dart';
import 'customer_orders.dart' show CustomerOrders;
import 'groups.dart' show askSure, pickOneOf;
import 'claims.dart' show claimAnswers, openConfirmClaim, openDeclineClaim;
import 'door.dart';
import 'cards.dart' show chatCardColor, noAnswers, onChatCard;
import '../voice/voice_customers.dart';
import 'link_preview.dart' show ComposerLinkCard, ComposerPreview;
import 'thread.dart';
import 'unsent.dart';
import 'words.dart';
import 'saved_files.dart' show attachSavedFile;
import 'menu.dart' show HeldActs, MenuItem, MessageSelection, SelectionHead, SelectionScope;
import 'pay_collect.dart' show MessageFrom, PayListBar;
import 'invoices_page.dart' show openInvoice;
import 'sales.dart' show SalesWith, movesSales, openSales, salesNote;

// --- words (lib/customerchat.ts) ---

/// customerchat.ts phoneWords: "+234 803 111 2222".
String phoneWords(String phone) {
  final m = RegExp(r'^\+234(\d{3})(\d{3})(\d{4})$').firstMatch(phone);
  return m == null ? phone : '+234 ${m[1]} ${m[2]} ${m[3]}';
}

/// customerchat.ts customerTitle: their name in the book, or their number.
String customerTitle(CustomerChat c) => c.name == c.phone ? phoneWords(c.phone) : c.name;

/// customerchat.ts customerLetter: initials of a known customer, else "Customer".
String customerLetter(CustomerChat c) => c.name == c.phone || RegExp(r'^\+?\d').hasMatch(c.name) ? 'Customer' : c.name;

/// The customer's two lines, once the app and their WhatsApp are one
/// customer (§11): the thread's `lines` has both.
bool bothLines(CustomerChat c) => (c.lines?.length ?? 0) > 1;

/// One of the customer's lines (`whatsapp`, `app`), or null.
CustomerThreadLine? lineOf(CustomerChat c, String line) => c.lines?.where((l) => l.line == line).firstOrNull;

/// Why [l] cannot take a reply now, in a few words (on the head and the
/// chooser), or null when it can.
String? lineShut(CustomerThreadLine l) {
  if (l.phone.isEmpty) return 'Details erased';
  if (l.line == 'app') {
    if (l.blocked) return 'You blocked them';
    if (l.stopped) return l.notice == 'This customer left Taskiem' ? 'Left Taskiem' : 'Stopped messages';
    return null;
  }
  return l.stopped ? 'Sent STOP' : null;
}

/// Why the chooser does not offer [l], in a sentence (customerlines.ts
/// lineClosed, after "Not on WhatsApp:").
String lineWhy(CustomerThreadLine l) {
  final whatsapp = l.line == 'whatsapp';
  if (l.phone.isEmpty) return whatsapp ? 'Not on WhatsApp: their details there were erased.' : 'Not in the app: their details there were erased.';
  if (whatsapp) return 'Not on WhatsApp: they sent STOP. Nothing can go there until they send START.';
  if (l.blocked) return 'Not in the app: you blocked this customer there.';
  final why = (l.notice ?? 'This customer has stopped messages').replaceFirst(RegExp(r'\.$'), '');
  return 'Not in the app: ${why.isEmpty ? why : why[0].toLowerCase() + why.substring(1)}.';
}

/// customerlines.ts lineMoved: said when the line a reply was being written
/// for shut while it was written, and it now goes on [now]; never moved
/// quietly.
String movedWords(String now, String wanted) => 'Now goes ${lineWords(now)}: it can’t go ${lineWords(wanted)} now.';

/// A line's state on the head: why it is shut, or how a reply goes there.
String lineState(CustomerThreadLine l) =>
    lineShut(l) ??
    (l.line == 'whatsapp' && !l.windowOpen ? 'More than a day since they wrote' : 'Open');

/// What the box says about a reply on [l], one of both lines (§11), in the
/// web's words (customerlines.ts lineNote).
({bool stop, String text})? lineNote(CustomerThreadLine l) {
  if (l.line == 'app') {
    if (l.phone.isEmpty) return (stop: true, text: 'This customer’s details were erased.');
    if (l.blocked) return (stop: true, text: 'You blocked this customer. Unblock them to write to them.');
    if (l.stopped) return (stop: true, text: l.notice ?? 'This customer has stopped messages.');
    return null;
  }
  if (l.stopped) return (stop: true, text: 'They asked not to get messages (they sent STOP). Nothing can be sent until they send START.');
  if (l.phone.isEmpty) return (stop: true, text: 'This customer’s details were erased.');
  if (!l.windowOpen) {
    return (stop: false, text: 'More than a day since they last wrote: your reply goes as a WhatsApp message they answer to carry on.');
  }
  // A thread parted from the app when its customer moved their number.
  if ((l.notice ?? '').isNotEmpty) return (stop: false, text: '${l.notice!.replaceFirst(RegExp(r'\.$'), '')}.');
  return null;
}

/// Each bubble says its line once the thread has both lines or holds
/// messages of both (CustomerChat.tsx markLines).
bool marksLines(CustomerChat? c, List<CustomerLine>? messages) =>
    (c != null && bothLines(c)) || {for (final m in messages ?? const <CustomerLine>[]) ?m.m.line}.length > 1;

/// customerchat.ts replyNote: what the box says about how a reply goes.
({bool stop, String text})? replyNote(CustomerChat c) {
  if (c.line == 'app') {
    if (c.phone.isEmpty) return (stop: true, text: 'This customer’s details were erased, so this conversation is closed.');
    if (c.blocked == true) return (stop: true, text: 'You blocked this customer. Unblock them to write to them.');
    if (c.stopped) return (stop: true, text: c.notice ?? 'This customer has stopped messages');
    return null;
  }
  if (c.stopped) return (stop: true, text: 'They asked not to get messages (they sent STOP). Nothing can be sent until they send START.');
  if (c.phone.isEmpty) return (stop: true, text: 'This customer’s details were erased.');
  if (!c.windowOpen) {
    return (stop: false, text: 'More than a day since they last wrote: your reply goes as a WhatsApp message they answer to carry on.');
  }
  // Their app line moved to a new number (§5.5): this thread stays under
  // the old one.
  if ((c.notice ?? '').isNotEmpty) return (stop: false, text: c.notice!);
  return null;
}

/// customerchat.ts owesWords: "Owes ₦12,500 on 2 invoices".
String owesWords(int? kobo, int? invoices) {
  if (kobo == null || kobo <= 0) return '';
  final n = invoices ?? 0;
  return 'Owes ${naira(kobo)}${n > 0 ? ' on $n invoice${n == 1 ? '' : 's'}' : ''}';
}

/// customerchat.ts LATE_REPLY_MAX, lateLength, lateTooLong.
const lateReplyMax = 900;
int lateLength(String text) => text.trim().split(RegExp(r'\s+')).join(' ').runes.length;
bool lateTooLong(String text, bool windowOpen) => !windowOpen && lateLength(text) > lateReplyMax;

/// customerchat.ts mergeCustomer: by id, oldest first.
List<CustomerLine> mergeCustomer(List<CustomerLine> cur, List<CustomerLine> more) {
  final by = {for (final m in cur) m.id: m};
  for (final m in more) {
    by[m.id] = m;
  }
  return by.values.toList()
    ..sort((a, b) {
      final t = a.m.createdAt.compareTo(b.m.createdAt);
      return t != 0 ? t : a.id.compareTo(b.id);
    });
}

/// customerchat.ts latestPage: the latest page in place of what it covers;
/// older ones kept when there are more, and sends under way.
List<CustomerLine> latestPage(List<CustomerLine> cur, List<CustomerLine> page, bool more) {
  final from = page.isEmpty ? null : page.first.m.createdAt;
  final kept = cur.where((m) => m.local || (more && from != null && m.m.createdAt.isBefore(from))).toList();
  return mergeCustomer(kept, page);
}

/// A message of the thread; a reply of ours on its way is [local], with
/// its file.
class CustomerLine {
  CustomerLine(this.m, {this.local = false, this.file, this.voice, this.unsent});
  final CustomerMessage m;
  final bool local;
  final PickedFile? file;

  /// A voice note's Play and words, an order or a promise in their words
  /// (voice V7, voice_customers.dart).
  final VoiceParts? voice;

  /// One of ours not sent yet: [failed] when it could not go.
  final Unsent? unsent;
  bool get failed => unsent?.failed == true;
  String get id => m.id;
}

/// CustomerChat.tsx POLL_MS.
const _poll = Duration(seconds: 4);

/// What a customer's conversation shows.
class CustomerData extends ChangeNotifier {
  CustomerData(this.chats, this.id, {this.follow = true});
  final ChatsData chats;
  final String id;
  final bool follow;

  TaskiemApi get api => chats.api;
  CustomerChat? chat;
  List<CustomerLine>? messages;
  bool busy = false;
  String? error;
  Timer? _timer;
  bool _disposed = false;
  int _localN = 0;

  /// What was written here and has not gone, and what changed here while a
  /// page was being read (unsent.dart).
  late final UnsentList _unsent = UnsentList.of(chats.auth, 'customer:$id', business: true)..follow(_unsentTold);
  final _since = SinceAsked<CustomerLine>();

  /// [m] as it is now, in the thread.
  void _put(CustomerMessage m) {
    final line = CustomerLine(m);
    _since.put(m.id, line);
    messages = mergeCustomer(messages ?? const [], [line]);
  }

  void _unsentTold(Object? sent) {
    if (_disposed) return;
    // Away from the newest, the latest page has it when it is read.
    if (detached) return;
    if (sent is CustomerMessage) _put(sent);
    messages = _withUnsent(messages ?? const []);
    _changed();
  }

  /// [list] with the replies not sent yet, as they stand now.
  List<CustomerLine> _withUnsent(List<CustomerLine> list) => detached
      ? list
      : mergeCustomer([for (final l in list) if (l.unsent == null) l], [
          for (final u in _unsent.lines)
            CustomerLine(
              CustomerMessage(
                id: u.id,
                mine: true,
                kind: 'text',
                body: u.words,
                offer: u.offer ? true : null,
                line: u.line ?? (both ? chat?.replyLine : null),
                createdAt: u.at,
                attachment: switch (u.file) {
                  null => null,
                  final f => ChatAttachment(kind: f.photo ? 'photo' : (f.type.startsWith('audio/') ? 'voice' : 'file'), name: f.name, size: f.bytes.length, type: f.type),
                },
              ),
              local: true,
              file: u.file,
              unsent: u,
            ),
        ]);

  /// Offline: what shows is what the phone kept.
  bool offline = false;

  String get _key => 'customer:$id';

  /// The customer's own id, whichever line's id opened them: the thread's
  /// as the server says it (a pair's is the app thread's). Their draft and
  /// their notifications' tag (`c-{id}`) go by it.
  String get threadId => chat?.id ?? id;

  /// The customer chats in the Taskiem app (not on WhatsApp only).
  bool get app => chat?.line == 'app';

  /// The customer is on both lines (§11).
  bool get both => chat != null && bothLines(chat!);

  /// Whether a message can go on [line] now (`app`, `whatsapp`; null: the
  /// thread's reply line).
  bool reaches(String? line) {
    final c = chat;
    if (c == null) return false;
    final l = line == null || !both ? null : lineOf(c, line);
    if (l != null) return lineShut(l) == null;
    if (line != null && both) return false;
    return !c.stopped && c.blocked != true && c.phone.isNotEmpty;
  }

  /// Whether the app line takes a message: where cards, offers and files go.
  bool get appOpen => app && reaches(both ? 'app' : null);

  /// Why words cannot go as an offer now (an offer goes only in the app, to
  /// a customer who said yes), or null when they can (customerlines.ts
  /// offerRefused). It is never sent as a plain message instead.
  String? offerRefused() {
    const back = 'Your words are still in the box: send them again to send them as a message.';
    if (!appOpen) return 'Not sent: an offer goes in the app, and it can’t take a message now. $back';
    if (chat?.offers != 'yes') return 'Not sent: this customer no longer takes offers. $back';
    return null;
  }

  /// The thread's photos, voice notes and PDFs (app customers'), fetched
  /// as shown.
  late final ChatFiles files = ChatFiles(chats.auth.transport, pathOf: (m) => '/v1/customer-chats/${Uri.encodeComponent(id)}/files/${Uri.encodeComponent(m.id)}');
  DateTime _typedAt = DateTime(2000);

  /// Staff typing, told to an app customer at most every 3 seconds; never
  /// while either side has blocked the other (the server refuses it), nor
  /// while the reply is for WhatsApp ([line]).
  void typing({String? line}) {
    if (!appOpen || (both && line == 'whatsapp')) return;
    final at = chats.now();
    if (at.difference(_typedAt) < const Duration(seconds: 3)) return;
    _typedAt = at;
    api.customerChatTyping(id: id).catchError((Object _) {});
  }

  /// The conversation as the phone kept it: shown at once.
  void _restore() {
    final local = chats.local;
    if (local == null) return;
    try {
      final kept = [for (final j in local.messages(_key)) CustomerLine(CustomerMessage.fromJson(j), voice: VoiceParts.of(j))];
      if (kept.isNotEmpty && messages == null) {
        messages = kept;
        hasOlder = true;
      }
      final c = local.read('$_key:chat');
      if (c is Map && chat == null) chat = CustomerChat.fromJson(c.cast<String, dynamic>());
      _changed();
    } on Object {
      // Kept by an older app, or damaged: the server's answer will do.
    }
  }

  void _keep() {
    final local = chats.local;
    final list = messages?.where((x) => !x.local).toList();
    if (local == null || list == null) return;
    try {
      local.keepMessages(_key, [for (final x in list.length > 200 ? list.sublist(list.length - 200) : list) {...x.m.toJson(), ...?x.voice?.json}]);
      if (chat != null) local.write('$_key:chat', chat!.toJson());
    } on Object {
      // Not kept this time.
    }
  }

  Future<void> open() async {
    _restore();
    await Future.wait([_chat(), _pull(first: true)]);
    // Closed before the first page came: nothing to follow.
    if (follow && !_disposed) {
      _timer = Timer.periodic(_poll, (_) {
        _pull(first: false);
        _chat();
      });
    }
  }

  /// The thread's state again (as the poll reads it).
  Future<void> reload() => _chat();

  bool _reading = false;
  bool _pulling = false;

  Future<void> _chat() async {
    if (_reading) return;
    _reading = true;
    try {
      final c = await api.getCustomerChat(id: id);
      if (_disposed) return;
      chat = c;
      _changed();
    } on Object catch (e) {
      _fail(e);
    } finally {
      _reading = false;
    }
  }

  /// There are older messages than those shown (CustomerChat.tsx).
  bool hasOlder = false;
  bool _loadingOlder = false;

  /// The page before the oldest shown.
  Future<void> older() async {
    final oldest = messages?.where((m) => !m.local).firstOrNull;
    if (oldest == null || _loadingOlder) return;
    _loadingOlder = true;
    try {
      final (out, parts) = await _page(before: oldest.m.id);
      if (_disposed) return;
      messages = mergeCustomer(messages ?? const [], [for (final m in out.messages) CustomerLine(m, voice: parts[m.id])]);
      hasOlder = out.more;
      _changed();
    } on Object catch (e) {
      _fail(e);
    } finally {
      _loadingOlder = false;
    }
  }

  /// A page of messages (listCustomerMessages), with what voice adds to
  /// each as the server sent it.
  Future<(ListCustomerMessagesResponse, Map<String, VoiceParts>)> _page({String? before}) async {
    final j = await chats.auth.transport.send('GET', '/v1/customer-chats/${Uri.encodeComponent(id)}/messages', query: {'before': ?before});
    return (ListCustomerMessagesResponse.fromJson(j as Map<String, dynamic>), VoiceParts.ofPage(j));
  }

  /// The kept recording of a customer's voice note, played as the chat's
  /// voice notes are (voice V7).
  late final ChatFiles voices = ChatFiles(chats.auth.transport, pathOf: (m) => '/v1/customer-chats/${Uri.encodeComponent(id)}/messages/${Uri.encodeComponent(m.id)}/voice');

  /// Make the order said in a customer's voice note (voice V7): through
  /// the staff's own order path; the message comes back with its order.
  /// [version] is the draft's version the card showed: changed since, the
  /// server refuses it (`draft_changed`) and the thread is read again.
  Future<String> makeOrder(String message, {int? version, String? pickupPlaceId}) async {
    final Object? out;
    try {
      out = await chats.auth.transport.send(
        'POST',
        '/v1/customer-chats/${Uri.encodeComponent(id)}/messages/${Uri.encodeComponent(message)}/make_order',
        body: {'version': ?version, 'pickup_place_id': ?pickupPlaceId},
      );
    } on Object catch (e) {
      if (voiceDraftChanged(e) != null) await _pull(first: false);
      rethrow;
    }
    await _pull(first: false);
    final o = out is Map ? (out['order'] is Map ? out['order'] as Map : out) : const {};
    final ref = o['order_reference'] ?? o['reference'] ?? o['ref'];
    return ref is String ? ref : '';
  }

  /// The shops to choose from before Make the order (phase 7): the
  /// business's pickup places, when it has two or more and the order read
  /// from the message ([draftId], else the one made from [message]) is for
  /// pickup with no shop on it yet; empty otherwise (nothing to ask).
  Future<List<Map<String, dynamic>>> makeOrderShops({required String draftId, required String message}) async {
    final r = await chats.auth.transport.send('GET', '/v1/customer-chats/${Uri.encodeComponent(id)}/orders');
    if (r is! Map) return const [];
    final shops = [for (final p in (r['pickup_places'] as List? ?? const [])) if (p is Map) p.cast<String, dynamic>()];
    if (shops.length < 2) return const [];
    final drafts = [for (final o in (r['orders'] as List? ?? const [])) if (o is Map) o.cast<String, dynamic>()];
    final d = drafts.where((o) => draftId.isNotEmpty ? o['id'] == draftId : o['message_id'] == message).lastOrNull;
    if (d == null || d['fulfilment'] != 'pickup' || ((d['pickup_place_id'] as String?) ?? '').isNotEmpty) return const [];
    return shops;
  }

  /// Record the promise to pay in a parent's voice note (voice V7): the
  /// payment plan, as the bursar would make it.
  Future<void> recordPlan(String message) async {
    await chats.auth.transport.send('POST', '/v1/customer-chats/${Uri.encodeComponent(id)}/messages/${Uri.encodeComponent(message)}/record_plan', body: const {});
    await _pull(first: false);
  }

  /// Change it: the order form above the box (customer_orders.dart) is
  /// started and filled with the order said by voice; nothing is ordered.
  final orderFilled = ValueNotifier<int>(0);

  Future<void> fillOrder(VoiceOrder o) async {
    final t = chats.auth.transport;
    var d = await t.send('POST', '/v1/customer-chats/${Uri.encodeComponent(id)}/orders', body: const {}) as Map;
    final base = '/v1/order-drafts/${Uri.encodeComponent('${d['id']}')}';
    final unmatched = [for (final l in o.lines) if (l.productId.isEmpty) '${l.qty} × ${l.name}'];
    final steps = <Map<String, Object?>>[
      for (final l in o.lines)
        if (l.productId.isNotEmpty) {'op': 'add', 'item_id': l.productId, 'quantity': l.qty},
      if (o.delivery.isNotEmpty || unmatched.isNotEmpty)
        {
          'op': 'details',
          if (o.delivery.isNotEmpty) ...{'fulfilment': 'delivery', 'address': o.delivery},
          if (unmatched.isNotEmpty) 'note': 'Also asked for: ${unmatched.join(', ')}',
        },
    ];
    for (final step in steps) {
      final out = await t.send('PUT', base, body: {'version': d['version'], ...step});
      if (out is Map) d = out;
    }
    orderFilled.value++;
  }

  /// The latest page read again (a recording deleted).
  Future<void> refreshMessages() => _pull(first: false);

  /// Opened at a message (a sale's See in chat): it is placed in the
  /// middle and flashed. Bumped each time, so the thread places itself
  /// afresh.
  String? openedAt;
  int epoch = 0;

  /// Away from the newest page (opened at an older message): the latest
  /// page is not merged in until Back to the newest.
  bool detached = false;

  /// To a message, flashed: in the thread already, placed there; else the
  /// page around it (`?around=`).
  Future<void> jump(String id) async {
    if (messages?.any((m) => m.id == id) ?? false) {
      openedAt = id;
      epoch++;
      _changed();
      return;
    }
    try {
      final j = await chats.auth.transport.send('GET', '/v1/customer-chats/${Uri.encodeComponent(this.id)}/messages', query: {'around': id});
      if (_disposed) return;
      final out = ListCustomerMessagesResponse.fromJson(j as Map<String, dynamic>);
      final parts = VoiceParts.ofPage(j);
      messages = [for (final m in out.messages) CustomerLine(m, voice: parts[m.id])];
      hasOlder = out.more;
      detached = out.newer ?? false;
      openedAt = out.messages.any((m) => m.id == id) ? id : null;
      error = null;
      epoch++;
      _changed();
    } on Object {
      error = 'That message is no longer here.';
      _changed();
    }
  }

  /// Back to the newest page (the round button, away from it).
  Future<void> toLatest() async {
    detached = false;
    openedAt = null;
    epoch++;
    await _pull(first: true);
  }

  /// The sales with this customer, for the menu: "14 · ₦486,500".
  final sales = ValueNotifier<SaleTotals?>(null);

  Future<void> readSales() async {
    final t = await SalesWith.customer(chats.auth, id).summary();
    // Not read (offline): the note as it was.
    if (!_disposed && t != null) sales.value = t;
  }

  /// The latest page; the customer's messages read as they are shown.
  Future<void> _pull({required bool first}) async {
    // One read at a time: a slow answer never lands over a newer one.
    if (_pulling && !first) return;
    _pulling = true;
    final turn = _since.ask();
    try {
      final (out, parts) = await _page();
      if (_disposed || _since.late(turn)) return;
      // Opened at an older message: the newest page waits for Back to it.
      if (detached && !first) return;
      final page = [for (final m in out.messages) CustomerLine(m, voice: parts[m.id])];
      // A payment, receipt or order that came in: the menu's Sales note
      // read again.
      final had = messages == null || first ? null : {for (final m in messages!) m.id};
      if (had != null && page.any((x) => !had.contains(x.id) && movesSales(x.m.card?.type))) unawaited(readSales());
      if (first) hasOlder = out.more;
      messages = _withUnsent(_since.over(first ? page : latestPage(messages ?? const [], page, out.more), turn, id: (l) => l.id, shown: messages ?? const []));
      offline = false;
      error = null;
      _keep();
      _changed();
      if (out.messages.any((m) => !m.mine && m.readAt == null)) {
        await api.readCustomerChat(id: id);
        unawaited(chats.load());
      }
    } on Object catch (e) {
      _fail(e);
    } finally {
      _pulling = false;
    }
  }

  void _fail(Object e) {
    if (_disposed) return;
    // Opened with no connection: what could not go still shows.
    if (e is Offline && messages == null && _unsent.lines.isNotEmpty) messages = _withUnsent(const []);
    if (e is Offline && messages != null) {
      // What the phone kept shows; said quietly.
      offline = true;
    } else {
      error = e is ApiError ? e.message : (e is Offline ? 'You’re offline. The conversation shows when you’re back online.' : 'Something went wrong. Try again.');
    }
    _changed();
  }

  /// Edits a reply of ours (chat-previews-and-editing.md §3.2): the new
  /// words and "Edited" at once, put back if refused; the refusal
  /// answered, null when saved. On WhatsApp the customer is sent
  /// "✏️ Edited: …" by the server.
  Future<Object?> editMessage(CustomerMessage m, String text) async {
    void put(CustomerMessage x) {
      _put(x);
      _changed();
    }

    put(CustomerMessage.fromJson({...m.toJson(), 'body': text, 'edited_at': DateTime.now().toUtc().toIso8601String(), 'edits': (m.edits ?? 0) + 1}));
    try {
      put(await api.editCustomerMessage(id: id, message: m.id, body: MessageEdit(text: text, edits: m.edits ?? 0)));
      return null;
    } on Object catch (e) {
      put(m);
      return e;
    }
  }

  /// A reply: shown at once with a clock, then the server's copy; one that
  /// could not go stays, to retry or delete.
  ///
  /// To a customer on both lines, [line] chooses where it goes (`whatsapp`,
  /// `app`); left out, the thread's reply line. An offer goes in the app.
  Future<void> send(String text, {bool offer = false, String? line, Object? preview}) async {
    final words = text.trim();
    if (words.isEmpty || (offer && offerRefused() != null)) return;
    // Away from the newest, writing takes the thread back there first.
    if (detached) await toLatest();
    final on = !both ? null : (offer ? 'app' : line);
    if (!reaches(on) || busy) return;
    await _go(Unsent(_newClient(), words, chats.now(), line: on, offer: offer, preview: offer ? null : preview));
  }

  String _newClient() => '${DateTime.now().millisecondsSinceEpoch}-${++_localN}-${uuid4().substring(0, 8)}';

  /// One not sent, tried again: the same message to the server.
  Future<void> retry(Unsent u) async {
    if (!u.failed || busy) return;
    if (!reaches(u.line)) {
      error = 'Not sent: this chat can’t take a message now.';
      return _changed();
    }
    await _go(u);
  }

  void discard(Unsent u) => _unsent.drop(u);

  Future<void> _go(Unsent u) async {
    final f = u.file;
    busy = true;
    error = null;
    _unsent.going(u);
    try {
      final CustomerMessage sent;
      if (f != null) {
        final j = await chats.auth.transport.upload('/v1/customer-chats/${Uri.encodeComponent(id)}/files', bytes: f.bytes, filename: f.name, type: f.type, fields: {'client_id': u.client});
        sent = CustomerMessage.fromJson((j as Map).cast<String, dynamic>());
        await files.keep(sent.id, Uint8List.fromList(f.bytes));
      } else {
        sent = await api.replyCustomer(id: id, body: ReplyCustomerRequest(text: u.words, clientId: u.client, offer: u.offer ? true : null, line: u.offer ? null : u.line, preview: u.preview));
      }
      _unsent.went(u, sent);
      unawaited(chats.load());
    } on Object catch (e) {
      _fail(e);
      if (!_disposed) unawaited(_chat());
      _unsent.failed(u, e is ApiError ? (e.status == 429 ? tooFastToRetry : e.message) : (e is Offline ? 'You’re offline.' : 'It could not be sent.'));
    } finally {
      busy = false;
      _changed();
    }
  }

  /// A card to an app customer: an order, a pay link, an invoice, a
  /// delivery, a booking offer or a product, made by the server from the
  /// business's own records.
  Future<void> sendCard(ReplyCustomerRequestCard card) async {
    // Away from the newest, sending takes the thread back there first.
    if (detached) await toLatest();
    await _reply(
      CustomerMessage(id: '', mine: true, kind: 'card', body: '', line: both ? 'app' : null, createdAt: chats.now()),
      (client) => api.replyCustomer(id: id, body: ReplyCustomerRequest(card: card, clientId: client)),
      line: both ? 'app' : null,
      same: 'card:${card.type}:${card.reference ?? ''}:${card.invoiceId ?? ''}:${card.serviceId ?? ''}:${card.itemId ?? ''}',
    );
  }

  /// A saved thing (the business's, or the member's own: [owner]) shared
  /// with the customer (saved objects S1): a card in the app, its lines on
  /// WhatsApp, on [line] as a reply goes; with [ask]'s yes when the server
  /// wants one before sharing what is sensitive.
  Future<void> shareSaved(String saved, String owner, Future<bool> Function(String question) ask, {String? line}) async {
    final on = !both ? null : line;
    // Picked, never dropped without a word.
    if (!reaches(on) || busy) {
      error = busy ? 'Wait for the last message to go, then pick it again.' : 'Not shared: this chat can’t take a message now.';
      _changed();
      return;
    }
    busy = true;
    error = null;
    _changed();
    try {
      final client = '${DateTime.now().millisecondsSinceEpoch}-${++_localN}-${uuid4().substring(0, 8)}';
      final out = await sendSaved(
        (confirm) => api.replyCustomer(
          id: id,
          body: ReplyCustomerRequest(card: ReplyCustomerRequestCard(type: 'saved', saved: SavedShare(id: saved, owner: owner, confirm: confirm)), clientId: client, line: on),
        ),
        ask,
      );
      if (out != null && !_disposed) {
        _put(out);
        unawaited(chats.load());
      }
    } on Object catch (e) {
      _fail(e);
      unawaited(_chat());
    } finally {
      busy = false;
      _changed();
    }
  }

  /// A saved photo or document picked with "@": only in the app; said
  /// when the customer is not chatting there.
  Future<void> sendSavedFile(PickedFile f, String name) async {
    if (!appOpen) {
      error = '@$name was not sent: photos and documents go in the app, and this customer isn’t chatting in it.';
      _changed();
      return;
    }
    await sendFile(f);
  }

  /// A photo, voice note or PDF to an app customer.
  Future<void> sendFile(PickedFile f) async {
    // Away from the newest, sending takes the thread back there first.
    if (detached) await toLatest();
    final on = both ? 'app' : null;
    if (!reaches(on) || busy) return;
    await _go(Unsent(_newClient(), '', chats.now(), file: f, line: on));
  }

  /// What went last with no answer (it may have reached the server), and
  /// its client id: the same again goes with the same id, so the server
  /// keeps one.
  ({String what, String client})? _unsure;

  /// A card: shown at once with a clock; not sent, it goes and why is said.
  Future<void> _reply(CustomerMessage shown, Future<CustomerMessage> Function(String client) go, {required String same, String? line}) async {
    if (!reaches(line) || busy) return;
    final again = _unsure;
    final client = again != null && again.what == same ? again.client : _newClient();
    _unsure = null;
    final mine = CustomerLine(
      CustomerMessage(id: 'local-$client', mine: true, kind: shown.kind, body: shown.body, offer: shown.offer, attachment: shown.attachment, line: shown.line, createdAt: shown.createdAt),
      local: true,
    );
    messages = mergeCustomer(messages ?? const [], [mine]);
    busy = true;
    error = null;
    _changed();
    try {
      final out = await go(client);
      messages = messages?.where((m) => m != mine).toList();
      _put(out);
      unawaited(chats.load());
    } on Object catch (e) {
      messages = messages?.where((m) => m != mine).toList();
      // No answer (or the server's own failure): it may have arrived, so
      // the same again goes with the same id.
      if (e is! ApiError || e.status >= 500) _unsure = (what: same, client: client);
      _fail(e);
      unawaited(_chat());
    } finally {
      busy = false;
      _changed();
    }
  }

  /// Block an app customer (they can no longer write; nothing is deleted),
  /// or unblock.
  Future<bool> setBlocked(bool on) async {
    try {
      on ? await api.blockCustomer(id: id) : await api.unblockCustomer(id: id);
      await _chat();
      unawaited(chats.load());
      return true;
    } on Object catch (e) {
      _fail(e);
      return false;
    }
  }

  /// The customer's own "Your orders" link (docs/spec/invoices-and-money-log.md
  /// §6.9): whether they have one and whether it is on; never the link.
  final ordersLink = ValueNotifier<OrdersLink?>(null);

  Future<void> readOrdersLink() async {
    try {
      final l = await api.getCustomerChatOrdersLink(id: id);
      if (!_disposed) ordersLink.value = l;
    } on Object {
      // Not read (offline, or not allowed): the menu leaves it out.
    }
  }

  /// Turns the link off, or on again (a new link); false if it could not be.
  Future<bool> setOrdersLink(bool on) async {
    try {
      final l = await api.putCustomerChatOrdersLink(id: id, body: PutCustomerChatOrdersLinkRequest(on: on));
      if (!_disposed) ordersLink.value = l;
      return true;
    } on Object catch (e) {
      _fail(e);
      return false;
    }
  }

  /// Mute (its messages tell nobody: no notification, no bell), or not.
  Future<bool> setMuted(bool muted) async {
    try {
      await api.putCustomerChat(id: id, body: PutCustomerChatRequest(muted: muted));
      await _chat();
      return true;
    } on Object catch (e) {
      _fail(e);
      return false;
    }
  }

  /// Archive, or bring back to the chats; false if it could not be.
  Future<bool> setArchived(bool archived) async {
    try {
      await api.putCustomerChat(id: id, body: PutCustomerChatRequest(archived: archived));
      unawaited(chats.load());
      await _chat();
      return true;
    } on Object catch (e) {
      _fail(e);
      return false;
    }
  }

  void _changed() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    _timer?.cancel();
    _unsent.leave(_unsentTold);
    files.dispose();
    voices.dispose();
    orderFilled.dispose();
    sales.dispose();
    ordersLink.dispose();
    super.dispose();
  }
}

/// CustomerChat.tsx CustomerPane.
class CustomerScreen extends StatefulWidget {
  const CustomerScreen({super.key, required this.data, this.onBack, this.pickers = const Pickers()});
  final CustomerData data;
  final VoidCallback? onBack;

  /// The phone's photos and files (a test's own).
  final Pickers pickers;

  @override
  State<CustomerScreen> createState() => _CustomerScreenState();
}

class _CustomerScreenState extends State<CustomerScreen> {
  final _text = TextEditingController();
  final _box = FocusNode();

  /// A link typed for the app: its card above the box (WhatsApp draws its
  /// own); [_appLine] whether the reply goes in the app.
  late final _linkPreview = ComposerPreview(api: widget.data.chats.auth.api, transport: widget.data.chats.auth.transport, chat: 'customer:${widget.data.id}');
  bool _appLine = false;
  // Saved texts by @name (saved objects S1): their words into the box.
  late final _saved = savedTextBox(
    text: _text,
    auth: widget.data.chats.auth,
    onChange: () {
      if (mounted) setState(() {});
    },
    // Anything else: shared as a card in the app, as lines on WhatsApp.
    onShare: (s) => unawaited(widget.data.shareSaved(s.id, s.savedOwner ?? 'business', askShare(context), line: _on)),
    onSaveNamed: (name) => unawaited(saveNamed(context, widget.data.chats.auth, name, business: true)),
    // A saved file: sent as itself, in the app (S1).
    // Only the file goes: the words in the box stay there.
    onAttach: (s) => unawaited(attachSavedFile(context, widget.data.chats.auth, s, (f) => unawaited(widget.data.sendSavedFile(f, s.name)))),
  );

  /// The line staff chose for the reply (both lines); the one held while
  /// the box has words (the line in effect when writing began, so it never
  /// changes quietly under them); and the one it goes on now: the chosen or
  /// held one while it takes messages, else the reply line.
  String? _line;
  String? _held;
  String? _on;

  /// Where the draft is kept: the customer's own id (`threadId`), once the
  /// server has said it.
  late String _draftKey;

  @override
  void initState() {
    super.initState();
    final d = widget.data;
    if (d.messages == null) d.open();
    // Its sales' count for the menu, once the chat has slid in.
    if (_salesAllowed) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) afterSlideIn(context, () => unawaited(d.readSales()));
      });
    }
    // Whether the customer's orders link is on, for the menu.
    if (_ordersLinkAllowed) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) afterSlideIn(context, () => unawaited(d.readOrdersLink()));
      });
    }
    // The words left unsent here, back in the box, and kept as they change.
    _draftKey = 'customer:${d.threadId}';
    _text.text = d.chats.draft(_draftKey);
    _text.addListener(_saved.typed);
    _text.addListener(() {
      _linkPreview.typed(_text.text);
      d.chats.setDraft(_draftKey, _editing == null ? _text.text : _half);
      final writing = _text.text.trim().isNotEmpty;
      if (writing) d.typing(line: _on);
      // Writing began: the line in effect now is held.
      if (!writing) {
        _held = null;
      } else if (d.both) {
        _held ??= _on;
      }
      setState(() {});
    });
    d.addListener(_rekey);
  }

  /// Opened by the WhatsApp line's id: once the server says the customer's
  /// own id, the draft moves there (shared with the list and the other id).
  void _rekey() {
    final key = 'customer:${widget.data.threadId}';
    if (key == _draftKey) return;
    final old = _draftKey;
    _draftKey = key;
    final chats = widget.data.chats;
    final typed = _editing == null ? _text.text : _half;
    if (typed.trim().isNotEmpty) {
      chats.setDraft(key, typed);
    } else if (_editing == null) {
      _text.text = chats.draft(key);
    } else {
      _half = chats.draft(key);
    }
    chats.setDraft(old, '');
  }

  @override
  void dispose() {
    _sel.dispose();
    widget.data.removeListener(_rekey);
    _saved.dispose();
    _text.dispose();
    _box.dispose();
    super.dispose();
  }

  /// One of our replies being edited (chat-previews-and-editing.md §3.2).
  EditDraft? _editing;

  /// What was half typed when the edit began: back in the box once it is
  /// saved or cancelled.
  String _half = '';

  void _endEdit() {
    final back = _half;
    _half = '';
    setState(() => _editing = null);
    _text.value = TextEditingValue(text: back, selection: TextSelection.collapsed(offset: back.length));
  }

  /// Whoever handles orders and reads invoices sees the customer's sales
  /// (GET /v1/customer-chats/{id}/sales).
  bool get _salesAllowed {
    final a = widget.data.chats.auth;
    return a.can('storefront.manage|order.handle') && a.can('invoice.read');
  }

  /// Whoever manages invoices turns a customer's orders link off and on
  /// (PUT /v1/customer-chats/{id}/orders-link).
  bool get _ordersLinkAllowed => widget.data.chats.auth.can('invoice.manage');

  /// The menu's Orders link: off asks first; on again is a new link.
  Future<void> _switchOrdersLink(String title) async {
    final d = widget.data;
    final on = d.ordersLink.value?.on != true;
    if (!on &&
        !await askSure(
          context,
          title: 'Turn off $title’s orders link?',
          body: 'Their page of orders, invoices and receipts stops opening. Turning it on again makes a new link.',
          ok: 'Turn off link',
          icon: 'link',
          cancel: 'Keep it on',
        )) {
      return;
    }
    final ok = await d.setOrdersLink(on);
    if (ok && mounted) showTkToast(context, on ? 'Orders link on: a new link' : 'Orders link off');
  }

  /// The customer's sales list; See in chat comes back here, at the message.
  void _openSales() {
    final here = ModalRoute.of(context);
    unawaited(openSales(
      context,
      SalesWith.customer(widget.data.chats.auth, widget.data.id),
      onSeeInChat: (id) {
        Navigator.of(context).popUntil((r) => r == here || r.isFirst);
        unawaited(widget.data.jump(id));
      },
      // Paid, invoiced or reminded there: the menu's note read again.
    ).then((_) => widget.data.readSales()));
  }

  Future<void> _saveEdit(EditDraft e, String words) async {
    _endEdit();
    if (words == e.text.trim()) return;
    final m = widget.data.messages?.where((x) => x.m.id == e.id).firstOrNull?.m;
    if (m == null) return;
    final err = await widget.data.editMessage(m, words);
    if (err == null || !mounted) return;
    showTkToast(context, editRefusal(err), error: true);
    if (refusedForTime(err) && _text.text.isEmpty) _text.text = words;
  }

  void _send() {
    final edit = _editing;
    if (edit != null) {
      final words = _text.text.trim();
      if (words.isEmpty && !edit.caption) return;
      _text.clear();
      unawaited(_saveEdit(edit, words));
      return;
    }
    final words = _text.text;
    if (words.trim().isEmpty) return;
    final preview = _appLine ? _linkPreview.choice(words) : null;
    _linkPreview.reset();
    _text.clear();
    widget.data.send(words, line: _on, preview: preview);
  }

  /// A message's menu (saved objects S1): Copy and Save as… on its words,
  /// Save as… on a photo or document, into the business's saved things
  /// for whoever may manage them.
  /// Account details in a message: Pay this account under it (paying
  /// people, phase 2).
  Widget _withPay(CustomerLine m, Widget bubble) {
    final auth = widget.data.chats.auth;
    if (m.local || m.m.card != null || m.m.kind == 'media' || !mayHoldAccount(m.m.body) || !mayPayFromMessages(auth)) return bubble;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        bubble,
        PayChip(key: ValueKey('pay-${m.id}'), auth: auth, id: m.id, text: m.m.body, mine: m.m.mine, from: _from(m.m)),
      ],
    );
  }

  /// One of ours that did not go, with Retry and Delete under it.
  Widget _unsentUnder(CustomerLine m, Widget bubble) =>
      m.failed ? NotSent(error: m.unsent!.error, onRetry: () => unawaited(widget.data.retry(m.unsent!)), onDelete: () => widget.data.discard(m.unsent!), child: bubble) : bubble;

  /// The message as the list of people to pay keeps it.
  MessageFrom _from(CustomerMessage m) {
    final c = widget.data.chat;
    return (kind: 'customer', chat: widget.data.id, message: m.id, from: m.mine || c == null ? '' : customerTitle(c));
  }

  /// Deletes a customer's kept voice note's recording, asked first (when
  /// they ask for it, voice V7); the words stay.
  Future<void> _deleteRecording(String message) async {
    if (!await askSure(context, title: 'Delete the recording?', body: 'No one can play it again. The words stay in the thread.', ok: 'Delete recording', danger: true, icon: 'b-trash', cancel: 'Keep it') || !mounted) return;
    try {
      await widget.data.chats.auth.transport.send('DELETE', '/v1/customer-chats/${Uri.encodeComponent(widget.data.id)}/messages/${Uri.encodeComponent(message)}/voice');
      if (mounted) showTkToast(context, 'Recording deleted');
      await widget.data.refreshMessages();
    } on Object catch (e) {
      if (mounted) showTkToast(context, e is ApiError ? e.message : 'Something went wrong. Try again.', error: true);
    }
  }

  /// The messages held (WhatsApp's selection, menu.dart).
  late final _sel = MessageSelection(actsOf: _actsOf);

  /// What may be done with a message held: Copy, Save as… and Edit.
  HeldActs? _actsOf(String id) {
    final x = widget.data.messages?.where((x) => x.id == id).firstOrNull;
    // Not sent (refused, say): its words can still be taken.
    if (x != null && x.failed && x.m.body.isNotEmpty) return HeldActs(what: x.m.body, mine: true, words: x.m.body);
    if (x == null || x.local) return null;
    final m = x.m;
    final a = m.attachment;
    final words = m.card == null && m.kind != 'media' && !(a != null && {'Photo', 'Voice note', 'File', a.name}.contains(m.body)) ? m.body.trim() : '';
    final file = a != null && a.kind != 'voice';
    final auth = widget.data.chats.auth;
    final items = [...saveAsItems(context, auth, words: words, filePath: file ? '/v1/customer-chats/${widget.data.id}/files/${m.id}' : '', fileName: a?.name ?? 'File', fileType: a?.type ?? '', business: true, from: _from(m)),
      // A customer's kept voice note (voice V7): its recording deleted
      // when they ask; the words stay.
      if (!m.mine && x.voice?.voice?.playable == true) MenuItem('trash', 'Delete the recording', () => unawaited(_deleteRecording(m.id)), danger: true),
    ];
    final edit = editBlock(mine: m.mine, kind: m.kind, createdAt: m.createdAt, now: DateTime.now(), card: m.card != null, fileKind: a?.kind, sender: m.sender, me: auth.me?.user?.id) == null && m.offer != true;
    if (items.isEmpty && !edit) return null;
    return HeldActs(
      what: (m.card?.title ?? m.body).split('\n').first,
      mine: m.mine,
      words: words,
      edit: edit
          ? () {
              if (_editing == null) _half = _text.text;
              setState(() => _editing = EditDraft(id: m.id, text: m.body, edits: m.edits ?? 0, caption: a != null));
              _text.text = m.body;
              _text.selection = TextSelection.collapsed(offset: m.body.length);
            }
          : null,
      more: [for (final i in items) if (i.label != 'Copy') i],
    );
  }

  /// Make the order or Record the promise once, Change it once.
  bool _voiceBusy = false;

  Future<void> _voiceAct(Future<String> Function() f) async {
    if (_voiceBusy) return;
    setState(() => _voiceBusy = true);
    try {
      final said = await f();
      if (mounted && said.isNotEmpty) showTkToast(context, said);
    } on Object catch (e) {
      if (mounted) showTkToast(context, voiceDraftChanged(e) ?? (e is ApiError ? e.message : 'Something went wrong. Try again.'), error: true);
    } finally {
      if (mounted) setState(() => _voiceBusy = false);
    }
  }

  /// A customer's voice note (voice V7, §35 drawings 3 and 9): Play (the
  /// kept recording), the words, how long it is kept or what was answered
  /// at once; under it an order or a promise in their words, to make or
  /// record with a tap. A typed message with an order has its card too.
  Widget _voiced(CustomerLine m, VoiceParts v, {required bool first, required bool last, required String? line, required String title}) {
    final d = widget.data;
    final t = TkTheme.tokens(context);
    final voice = v.voice;
    final stamp = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (line != null) LineMark(line: line, color: t.muted),
        Text(clock(m.m.createdAt), style: tkText(size: 11, lineHeight: 16 / 11, color: t.muted)),
      ],
    );
    final bubble = voice == null
        ? _CustomerBubble(x: m, first: first, last: last, line: line)
        : VoiceNoteBubble(
            voice: voice,
            mine: false,
            first: first,
            last: last,
            staff: true,
            stamp: stamp,
            // Play only while the server says it is kept (`playable`).
            player: voice.playable
                ? customerVoicePlayer(id: m.id, mine: false, at: m.m.createdAt, voice: voice, label: 'Voice note from $title', attachment: m.m.attachment, files: d.files, kept: d.voices)
                : null,
          );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        BubbleHold(label: 'Message from the customer', onHold: (_) => _sel.hold(m.id), child: bubble),
        // A typed question answered at once.
        if (voice == null && v.answered.isNotEmpty)
          Padding(padding: const EdgeInsets.fromLTRB(4, 2, 4, 0), child: Text('Answered at once: ${v.answered}', style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted))),
        if (v.order != null)
          VoiceOrderCard(
            order: v.order!,
            busy: _voiceBusy,
            onMake: () => _voiceAct(() async {
              // For pickup from a business with several shops: which one
              // first (the server refuses it without).
              final shops = await d.makeOrderShops(draftId: v.order!.draftId, message: m.id);
              String? shop;
              if (shops.isNotEmpty) {
                if (!mounted) return '';
                shop = await pickOneOf(
                  context,
                  title: 'Where will they pick it up?',
                  icon: 'b-store',
                  choices: [for (final p in shops) ('${p['id']}', '${p['name'] ?? ''}', '${p['address'] ?? ''}'.trim())],
                );
                if (shop == null) return '';
              }
              final ref = await d.makeOrder(m.id, version: v.order!.version, pickupPlaceId: shop);
              return ref.isEmpty ? 'Order made' : 'Order made: $ref';
            }),
            onChange: () => _voiceAct(() async {
              // Read into an order draft already: the form above the box
              // shows it; else one is started and filled.
              if (v.order!.draftId.isEmpty) {
                await d.fillOrder(v.order!);
              } else {
                d.orderFilled.value++;
              }
              return 'The order is above the box: change it, then confirm';
            }),
          ),
        if (v.plan != null)
          VoicePromiseCard(
            plan: v.plan!,
            busy: _voiceBusy,
            onRecord: () => _voiceAct(() async {
              await d.recordPlan(m.id);
              return 'Promise recorded as a payment plan';
            }),
            onReply: () => FocusScope.of(context).requestFocus(_box),
          ),
      ],
    );
  }

  /// A customer's "I paid another way" (invoices-and-money-log.md §6.10):
  /// its card, with Confirm and I didn't get it for who may change
  /// invoices.
  Widget _claimCard(CustomerCard card, String who, Widget time) {
    final c = card.claim;
    final auth = widget.data.chats.auth;
    final invoice = c?.invoiceId ?? card.invoiceId ?? '';
    final ref = c?.invoiceNumber ?? card.reference ?? '';
    Future<void> after(bool done) async {
      if (done && mounted) await widget.data.refreshMessages();
    }
    final may = c != null && invoice.isNotEmpty && auth.can('invoice.manage');
    return ClaimDoorCard(
      card: card,
      theirs: true,
      who: who,
      seller: '',
      time: time,
      answers: !may
          ? noAnswers
          : claimAnswers(
              status: c.status,
              amountKobo: c.amountKobo,
              reference: ref,
              onConfirm: () async => after(await openConfirmClaim(context, auth, invoice: invoice, claim: c.id, from: who)),
              onDecline: () async => after(await openDeclineClaim(context, auth, invoice: invoice, claim: c.id, from: who, amountKobo: c.amountKobo, reference: ref)),
            ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final pad = MediaQuery.paddingOf(context);
    final d = widget.data;
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      child: ListenableBuilder(
        listenable: d,
        builder: (context, _) {
          final c = d.chat;
          final app = c?.line == 'app';
          final both = d.both;
          // Both lines (§11): the reply goes on the chosen line while it
          // takes messages, else on the thread's reply line.
          String? on;
          String? moved;
          if (c != null && both) {
            final wanted = _line ?? _held;
            final want = wanted ?? c.replyLine ?? 'app';
            on = d.reaches(want) ? want : (c.replyLine ?? want);
            // The line chosen, or held while writing, shut: said, not
            // changed quietly.
            if (wanted != null && on != wanted && _text.text.trim().isNotEmpty) moved = movedWords(on, wanted);
          }
          _on = on;
          _appLine = on == 'app' || (on == null && app);
          final onLine = c == null || on == null ? null : lineOf(c, on);
          final note = c == null ? null : (onLine != null ? lineNote(onLine) : replyNote(c));
          final canSend = c != null && d.reaches(on);
          final tooLong = c != null && (onLine != null ? onLine.line == 'whatsapp' && lateTooLong(_text.text, onLine.windowOpen) : !app && lateTooLong(_text.text, c.windowOpen));
          final appBlocked = (both ? lineOf(c!, 'app')?.blocked : c?.blocked) == true;
          final owes = c == null ? '' : owesWords(c.owesKobo, c.openInvoices);
          final title = c == null ? 'Customer' : customerTitle(c);
          final list = d.messages;
          final marked = marksLines(c, list);
          // The message after each: the last of a run has the tucked corner.
          final nextOf = <String, CustomerLine>{for (var i = 0; list != null && i + 1 < list.length; i++) list[i].id: list[i + 1]};
          return Semantics(
            label: 'Conversation with ${c == null ? 'a customer' : title}',
            container: true,
            child: WallpaperBox(
              ground: t.chatWallpaper,
              doodle: t.chatDoodle,
              child: Column(
                children: [
                  ColoredBox(
                    // The head on a bar of its own, as WhatsApp's (under the phone's
                    // status bar too), apart from the wallpaper.
                    color: t.panel,
                    child: Padding(
                      padding: EdgeInsets.only(top: pad.top),
                      child: SelectionHead(selection: _sel, child: ChatHeadBar(
                        onBack: widget.onBack,
                        // CustomerChat.tsx's menu: Archive, or Unarchive; Mute.
                        onMore: c == null
                            ? null
                            : (at) => showHeadMenu(
                                context,
                                at: at,
                                notes: {
                                  if (salesNote(d.sales.value).isNotEmpty) 'Sales': salesNote(d.sales.value),
                                  if (d.ordersLink.value?.available == true) 'Orders link': d.ordersLink.value!.on ? 'On' : 'Off',
                                },
                                items: [
                                  if (_salesAllowed) ('Sales', _openSales),
                                  if (_ordersLinkAllowed && d.ordersLink.value?.available == true) ('Orders link', () => unawaited(_switchOrdersLink(title))),
                                  (
                                    c.archived ? 'Unarchive' : 'Archive',
                                    () async {
                                      final ok = await d.setArchived(!c.archived);
                                      if (!ok || !context.mounted) return;
                                      showTkToast(context, c.archived ? 'Brought back to the chats' : 'Archived');
                                      // Archived, it leaves the open chat for the list.
                                      if (!c.archived) (widget.onBack ?? () => Navigator.of(context).maybePop())();
                                    },
                                  ),
                                  if (app)
                                    (
                                      // To a customer on both, the app line only
                                      // (CustomerChat.tsx's words).
                                      '${appBlocked ? 'Unblock' : 'Block'} this customer${both ? ' in the app' : ''}',
                                      () async {
                                        final on = !appBlocked;
                                        if (on &&
                                            !await askSure(
                                              context,
                                              title: both ? 'Block $title in the app?' : 'Block this customer?',
                                              body: both
                                                  ? 'In the app they will not be able to write to you, and you will not be able to write to them. Their WhatsApp stays as it is. Nothing is deleted.'
                                                  : 'They can no longer write to you, and you can’t write to them. Nothing is deleted.',
                                              ok: 'Block',
                                              danger: true,
                                              face: title,
                                            )) {
                                          return;
                                        }
                                        final ok = await d.setBlocked(on);
                                        if (ok && context.mounted) showTkToast(context, on ? 'Blocked' : 'Unblocked');
                                      },
                                    ),
                                  (
                                    c.muted == true ? 'Unmute notifications' : 'Mute notifications',
                                    () async {
                                      final muted = c.muted == true;
                                      final ok = await d.setMuted(!muted);
                                      if (!ok || !context.mounted) return;
                                      showTkToast(context, muted ? 'Notifications on for this customer' : 'Muted');
                                    },
                                  ),
                                ],
                              ),
                        avatar: ChatAvatar(name: c == null ? 'Customer' : customerLetter(c), size: 40, letterSize: 15),
                        title: title,
                        typing: c?.typing == true,
                        subtitle: d.offline
                            ? 'Waiting for network…'
                            : c == null
                            ? null
                            : [if (c.phone.isNotEmpty && c.phone != c.name) phoneWords(c.phone), owes, both ? 'On WhatsApp and in the app' : (app ? 'Customer in the app' : 'Customer on WhatsApp')].where((s) => s.isNotEmpty).join(' · '),
                      )),
                    ),
                  ),
                  if (c != null && both) _LineStates(lines: c.lines!),
                  // The thread and the order card share what is under the
                  // head (and over the keyboard): the card at most half, a
                  // little more while the keyboard is up (it is typed in).
                  Expanded(
                    child: LayoutBuilder(
                      builder: (context, box) => Column(
                        children: [
                        Expanded(
                          child: SelectionScope(selection: _sel, child: ThreadView<CustomerLine>(selection: _sel, 
                            // Opened afresh (at a message, or back at the newest): placed afresh.
                            key: ValueKey(d.epoch),
                            focus: d.openedAt,
                            detached: d.detached,
                            onLatest: d.toLatest,
                            items: d.messages,
                            of: (id: (m) => m.id, at: (m) => m.m.createdAt, mine: (m) => m.m.mine),
                            now: d.chats.now(),
                            hasOlder: d.hasOlder,
                            onOlder: d.older,
                            errors: [?d.error],
                            tail: app && c?.typing == true ? const TypingBubble() : null,
                            empty: Text(
                              both
                                  ? 'Nothing here yet. What this customer writes on WhatsApp or in the app shows here.'
                                  : app
                                  ? 'Nothing here yet. What this customer writes to you in the Taskiem app shows here.'
                                  : c?.stopped == true
                                  ? 'What they wrote was deleted when they sent STOP.'
                                  : 'Nothing here yet. What this customer writes to your WhatsApp number shows here.',
                              textAlign: TextAlign.center,
                              style: tkHint(t),
                            ),
                            render: (m, prev) {
                              final first = prev == null || prev.m.mine != m.m.mine || prev.m.senderName != m.m.senderName || prev.m.card != null || m.m.card != null;
                              final next = nextOf[m.id];
                              final last = next == null || next.m.mine != m.m.mine || next.m.senderName != m.m.senderName || next.m.card != null;
                              // Each message on its own line: the app's drawn as
                              // the app's, WhatsApp's as WhatsApp's.
                              final line = m.m.line ?? (app ? 'app' : 'whatsapp');
                              // The notice said once (voice V7), and a voice
                              // note with its Play, words and cards.
                              if (m.m.kind == 'notice') return ThreadNoticeLine(text: m.m.body);
                              if (m.voice != null && !m.m.mine && !m.local) {
                                return Padding(padding: EdgeInsets.only(top: first ? 6 : 0), child: _voiced(m, m.voice!, first: first, last: last, line: marked ? line : null, title: title));
                              }
                              if (line == 'app' || m.m.card != null || m.m.attachment != null) {
                                final meta = m.m.mine && m.m.card == null ? t.chatOutMeta : t.muted;
                                return _withPay(m, _unsentUnder(m, Padding(
                                  padding: EdgeInsets.only(top: first ? 6 : 0),
                                  child: BubbleHold(
                                    label: m.m.mine ? 'Your message' : 'Message from the customer',
                                    onHold: m.local && !m.failed ? null : (_) => _sel.hold(m.id),
                                    child: DoorBubble(
                                    id: m.id,
                                    mine: m.m.mine,
                                    first: first,
                                    last: last,
                                    body: m.m.body,
                                    at: m.m.createdAt,
                                    files: d.files,
                                    other: title,
                                    sender: m.m.mine ? m.m.senderName : null,
                                    card: m.m.card,
                                    // A customer's saved thing: Save this, into the business's Saved.
                                    onCard: !m.m.mine && m.m.card?.saved != null
                                        ? () => saveSavedCard(context, d.chats.auth, m.m.card!.saved!, mine: false)
                                        // The receipt Taskiem made for the business: its page.
                                        : m.m.card?.receipt != null
                                        ? () => openReceiptPage(context, d.chats.auth, m.m.card!.receipt!, business: d.chats.auth.me?.tenantName ?? '', from: title, pdfPath: '/v1/receipts/${Uri.encodeComponent(m.m.card!.receipt!.id)}/pdf')
                                        : m.m.card?.credit != null
                                        ? () => openCreditPage(context, d.chats.auth, m.m.card!.credit!, business: d.chats.auth.me?.tenantName ?? '', words: m.m.card!.line ?? '', pdfPath: '/v1/credit-notes/${Uri.encodeComponent(m.m.card!.credit!.id)}/pdf')
                                        : null,
                                    onPdf: m.m.card?.receipt != null ? () => openDocPdf(context, d.chats.auth, '/v1/receipts/${Uri.encodeComponent(m.m.card!.receipt!.id)}/pdf', m.m.card!.receipt!.number) : null,
                                    // An invoiced order's card: its invoice.
                                    onInvoice: m.m.card?.invoice != null && d.chats.auth.can('invoice.read')
                                        ? () => unawaited(openInvoice(context, d.chats.auth, m.m.card!.invoice!.id).then((_) => d.readSales()))
                                        : null,
                                    claim: m.m.card?.type == 'claim' ? (time) => _claimCard(m.m.card!, title, time) : null,
                                    attachment: m.m.attachment,
                                    offer: m.m.offer == true,
                                    local: m.file,
                                    preview: m.m.preview,
                                    previewPath: '/v1/customer-chats/${Uri.encodeComponent(d.id)}/previews/${Uri.encodeComponent(m.id)}',
                                    stamp: StampInk(meta: meta, builder: (meta) => Row(
                                      mainAxisSize: MainAxisSize.min,
                                      children: [
                                        if (marked) LineMark(line: line, color: meta),
                                        ...editedMark(m.m.editedAt, meta),
                                        Text(clock(m.m.createdAt), style: tkText(size: 11, lineHeight: 16 / 11, color: meta)),
                                        if (m.m.mine) ...[const SizedBox(width: 4), _Delivery(x: m, meta: meta)],
                                      ],
                                    )),
                                  )),
                                )));
                              }
                              return _withPay(m, _unsentUnder(m, Padding(padding: EdgeInsets.only(top: first ? 6 : 0), child: BubbleHold(label: m.m.mine ? 'Your message' : 'Message from the customer', onHold: m.local && !m.failed ? null : (_) => _sel.hold(m.id), child: _CustomerBubble(x: m, first: first, last: last, line: marked ? line : null)))));
                            },
                          )),
                        ),
                        // CustomerOrders.tsx: the order read from their messages, or
                        // Start an order.
                          if (c != null)
                            CustomerOrders(
                              auth: d.chats.auth,
                              chatId: d.id,
                              name: customerTitle(c),
                              canSend: canSend,
                              follow: d.follow,
                              reload: d.orderFilled,
                              maxHeight: box.maxHeight * (MediaQuery.viewInsetsOf(context).bottom > 0 || KeyboardRoom.up(context) ? 0.75 : 0.5),
                            ),
                        ],
                      ),
                    ),
                  ),
                  // What is said over the box, and the chooser: at most 30%
                  // of the screen, scrolled beyond (large text on a
                  // small phone), so the thread keeps its room.
                  ConstrainedBox(
                    constraints: BoxConstraints(maxHeight: MediaQuery.sizeOf(context).height * 0.3),
                    child: SingleChildScrollView(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          if (moved != null && canSend) _Note(text: moved, stop: false, key: const ValueKey('line-moved')),
                          if (note != null) _Note(text: note.text, stop: note.stop),
                          if (c != null && both && canSend)
                            _LineChooser(
                              lines: c.lines!,
                              on: on!,
                              onPick: (l) => setState(() => _line = l),
                            ),
                          if (canSend && tooLong)
                            _Note(
                              stop: true,
                              text: 'Too long to send now: after a day, a reply can be up to $lateReplyMax characters. This one is ${lateLength(_text.text)}.',
                            ),
                        ],
                      ),
                    ),
                  ),
                  // The people to pay collected from messages (pay_collect.dart).
                  PayListBar(auth: d.chats.auth, follow: d.follow),
                  if (canSend) _saved.anchor(context),
                  if (canSend)
                    _ReplyBox(
                      focus: _box,
                      ghost: _saved.ghost,
                      preview: _appLine ? _linkPreview : null,
                      editing: _editing,
                      onCancelEdit: _endEdit,
                      text: _text,
                      onSend: d.busy || tooLong ? null : _send,
                      bottom: pad.bottom,
                      // The box says the line a reply goes on (CustomerChat.tsx).
                      label: 'Reply to $title${on == null ? '' : ' ${lineWords(on)}'}',
                      hint: on == null ? 'Reply' : 'Reply ${lineWords(on)}',
                      onMore: d.appOpen && !d.busy ? () => showRichReply(context, d, pickers: widget.pickers, box: _text) : null,
                    ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}

/// A customer's message, or the business's reply with who sent it, and how
/// far the reply got.
class _CustomerBubble extends StatelessWidget {
  const _CustomerBubble({required this.x, required this.first, required this.last, this.line});
  final CustomerLine x;
  final bool first;
  final bool last;

  /// Its line, marked when the thread has both (§11).
  final String? line;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final m = x.m;
    final meta = m.mine ? t.chatOutMeta : t.muted;
    final stamp = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (line != null) LineMark(line: line, color: meta),
        if (m.mine && m.sentAs == 'template') ...[
          Semantics(
            label: 'Sent as a WhatsApp message they answer to carry on, more than a day after they last wrote',
            excludeSemantics: true,
            child: Text('as a message to answer ·', style: tkText(size: 11, lineHeight: 16 / 11, color: meta)),
          ),
          const SizedBox(width: 4),
        ],
        ...editedMark(m.editedAt, meta),
        Text(clock(m.createdAt), style: tkText(size: 11, lineHeight: 16 / 11, color: meta)),
        if (m.mine) ...[const SizedBox(width: 4), _Delivery(x: x, meta: meta)],
      ],
    );
    return BubbleFrame(
      mine: m.mine,
      first: first,
      last: last,
      stamp: stamp,
      // The time under the words, never over them (as DoorBubble).
      inline: false,
      children: [
        if (m.mine && first && (m.senderName ?? '').isNotEmpty) Text(m.senderName!, style: tkText(size: 12, weight: 600, color: t.tintText)),
        Text.rich(
          TextSpan(
            children: [
              TextSpan(text: m.body, style: m.kind == 'media' ? const TextStyle(fontStyle: FontStyle.italic) : null),
            ],
          ),
          style: tkText(size: 16, lineHeight: 23 / 16, color: m.kind == 'media' ? t.muted : t.text),
        ),
        if (m.mine && m.delivery == 'failed')
          Text('Not delivered${(m.failure ?? '').isNotEmpty ? ': ${m.failure}' : '.'}', style: tkText(size: 12, weight: 600, color: t.danger)),
      ],
    );
  }
}

/// DeliveryMark: a clock while it goes, one tick once WhatsApp has it, two
/// once on their phone (blue once read), a mark when it could not be.
class _Delivery extends StatelessWidget {
  const _Delivery({required this.x, required this.meta});
  final CustomerLine x;
  final Color meta;

  @override
  Widget build(BuildContext context) {
    final d = x.m.delivery;
    if (x.failed) return const NotSentMark();
    if (x.local || d == 'sending') return Semantics(label: 'Sending', child: TkIcon('clock', size: 16, stroke: 2, color: meta));
    return switch (d) {
      'failed' => Semantics(label: 'Not delivered', child: Text('!', style: tkText(size: 11, weight: 700, color: TkPhotoInk.danger(context)))),
      'delivered' => Semantics(label: 'Delivered', child: TkIcon('tick-double', size: 16, stroke: 2, color: meta)),
      'read' => Semantics(label: 'Read', child: TkIcon('tick-double', size: 16, stroke: 2, color: TkPhotoInk.read(context))),
      _ => Semantics(label: 'Sent', child: TkIcon('tick', size: 16, stroke: 2, color: meta)),
    };
  }
}

/// Both lines' states under the head (§11): on WhatsApp and in the app,
/// each open, past its 24 hours, or why it is shut (STOP, a block).
class _LineStates extends StatelessWidget {
  const _LineStates({required this.lines});
  final List<CustomerThreadLine> lines;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final shown = lines; // The server's order: the app, then WhatsApp.
    return Container(
      margin: const EdgeInsets.fromLTRB(12, 6, 12, 2),
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
      decoration: BoxDecoration(color: chatCardColor(context), borderRadius: BorderRadius.circular(16)),
      child: onChatCard(context, Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final l in shown)
            Semantics(
              container: true,
              label: '${l.line == 'whatsapp' ? 'On WhatsApp' : 'In the app'}: ${lineState(l)}',
              excludeSemantics: true,
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 2),
                child: Row(
                  children: [
                    TkIcon(l.line == 'whatsapp' ? 'b-whatsapp' : 'b-chat', size: 14, stroke: 2, color: t.muted),
                    const SizedBox(width: 6),
                    Expanded(
                      child: Text.rich(
                        TextSpan(
                          children: [
                            TextSpan(text: l.line == 'whatsapp' ? 'On WhatsApp' : 'In the app', style: tkText(size: 13, weight: 600, color: t.text)),
                            if (l.phone.isNotEmpty && l.line == 'whatsapp') TextSpan(text: ' · ${phoneWords(l.phone)}', style: tkText(size: 13, color: t.muted)),
                          ],
                        ),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                    const SizedBox(width: 8),
                    Flexible(
                      child: Text(
                        lineState(l),
                        textAlign: TextAlign.end,
                        style: tkText(size: 12.5, weight: lineShut(l) == null ? 400 : 600, color: lineShut(l) == null ? t.muted : t.tkDangerInk),
                      ),
                    ),
                  ],
                ),
              ),
            ),
        ],
      )),
    );
  }
}

/// The box's line chooser (§11): On WhatsApp or In the app, the reply line
/// at first; a line that cannot take a message is not offered, and why.
class _LineChooser extends StatelessWidget {
  const _LineChooser({required this.lines, required this.on, required this.onPick});
  final List<CustomerThreadLine> lines;
  final String on;
  final ValueChanged<String> onPick;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // The server's order (the app, then WhatsApp), as the web's pills.
    final shown = lines;
    final shut = [for (final l in shown) if (lineShut(l) != null) l];
    return Padding(
      padding: const EdgeInsets.fromLTRB(12, 0, 12, 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // The app's own switch (TkChips), a stopped line quiet with why.
          TkChips<String>(
            label: 'Your reply goes',
            padding: EdgeInsets.zero,
            chips: [for (final l in shown) (l.line, l.line == 'whatsapp' ? 'On WhatsApp' : 'In the app')],
            on: on,
            off: {for (final l in shown) if (lineShut(l) != null) l.line: lineShut(l)!},
            onPick: onPick,
          ),
          for (final l in shut)
            Padding(
              padding: const EdgeInsets.only(top: 4, left: 4),
              child: Text(
                lineWhy(l),
                style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted),
              ),
            ),
        ],
      ),
    );
  }
}

/// `.customer-note`: how a reply goes (warn), or that it cannot (stop).
class _Note extends StatelessWidget {
  const _Note({super.key, required this.text, required this.stop});
  final String text;
  final bool stop;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return Semantics(
      liveRegion: true,
      child: Container(
        margin: const EdgeInsets.fromLTRB(12, 0, 12, 8),
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
        // As the app's chat draws a note: on a card, red-tinted when nothing
        // can be sent, orange while a reply goes another way.
        decoration: BoxDecoration(color: (stop ? look.red : look.orange).withValues(alpha: 0.12), borderRadius: BorderRadius.circular(16)),
        child: Text(text, style: tkText(size: 13.5, lineHeight: 1.4, color: dark ? t.text : (stop ? look.redInk : look.orangeInk))),
      ),
    );
  }
}

/// CustomerPane's box: the round box alone, and Send.
class _ReplyBox extends StatelessWidget {
  const _ReplyBox({required this.text, required this.onSend, required this.bottom, required this.label, this.hint = 'Reply', this.onMore, this.editing, this.onCancelEdit, this.preview, this.focus, this.ghost = ''});

  /// Faint after "@": what may be typed next.
  final String ghost;

  final TextEditingController text;

  /// Reply on a promise's card puts the cursor here.
  final FocusNode? focus;

  /// A reply of ours being edited: Send is a tick that saves.
  final EditDraft? editing;
  final VoidCallback? onCancelEdit;

  /// The card a link in the words makes, on the app's line.
  final ComposerPreview? preview;
  final VoidCallback? onSend;
  final double bottom;
  final String label;

  /// The words in the empty box: "Reply", or where it goes ("Reply in the app").
  final String hint;

  /// The + of an app customer's thread: an order, a pay link, a booking
  /// offer, a product, a photo or a file.
  final VoidCallback? onMore;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    const lift = [BoxShadow(color: Color(0x140E1A14), offset: Offset(0, 1), blurRadius: 2)];
    final ready = onSend != null && text.text.trim().isNotEmpty;
    return Container(
      // On the chat's wallpaper, as the composer.
      padding: EdgeInsets.fromLTRB(8, 8, 8, 12 + bottom),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          Expanded(
            child: Container(
              constraints: const BoxConstraints(minHeight: 46),
              decoration: BoxDecoration(color: boxColor(context), borderRadius: BorderRadius.circular(23), boxShadow: lift),
              // As the composer's: what the reply is with, in its top.
              child: Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.stretch, children: [
              ListenableBuilder(
                listenable: preview ?? ValueNotifier(0),
                builder: (context, _) => BoxTop(children: [
                  if (editing != null) BoxQuote.editing(line: editing!.text, onClose: onCancelEdit),
                  if (preview?.shows ?? false) ComposerLinkCard(preview: preview!),
                ]),
              ),
              Row(
                crossAxisAlignment: CrossAxisAlignment.end,
                children: [
                  // Inside the box, as the composer's tools.
                  if (onMore != null)
                    TapArea(
                      child: Semantics(
                        button: true,
                        label: 'Send an order, a pay link, a booking, a product or a file',
                        child: TkPress(
                          onTap: onMore,
                          child: Padding(
                            padding: const EdgeInsets.only(left: 4),
                            child: SizedBox(width: 38, height: 46, child: Center(child: TkIcon('plus', size: 22, stroke: 2, color: t.muted))),
                          ),
                        ),
                      ),
                    ),
                  Expanded(
                    child: TapField(child: Padding(
                    padding: EdgeInsets.fromLTRB(onMore == null ? 13 : 6, 12, 10, 12),
                    child: Material(
                      type: MaterialType.transparency,
                      child: Semantics(
                        label: label,
                        textField: true,
                        child: BoxWords(
                          controller: text,
                          style: tkText(size: 15.5, lineHeight: 1.4, color: t.text),
                          ghost: ghost,
                          child: TextField(
                          controller: text,
                          focusNode: focus,
                          minLines: 1,
                          maxLines: 6,
                          maxLength: 2000,
                          buildCounter: (_, {required currentLength, required isFocused, maxLength}) => null,
                          textCapitalization: TextCapitalization.sentences,
                          keyboardType: TextInputType.multiline,
                          cursorColor: t.text,
                          showCursor: !TkField.debugHideCaret,
                          style: tkText(size: 15.5, lineHeight: 1.4, color: t.text),
                          decoration: InputDecoration.collapsed(hintText: hint, hintStyle: tkText(size: 15.5, lineHeight: 1.4, color: t.muted)),
                        )),
                      ),
                    ),
                  )),
                  ),
                ],
              ),
              ]),
            ),
          ),
          const SizedBox(width: 6),
          // `.send-button:disabled` keeps its look.
          TapArea(child: Semantics(
            button: true,
            enabled: ready,
            label: editing != null ? 'Save the edit' : 'Send',
            child: TkPress(
              onTap: ready ? onSend : null,
              child: Container(
                width: 46,
                height: 46,
                decoration: BoxDecoration(color: dark ? t.brandDark : t.brand, shape: BoxShape.circle),
                alignment: Alignment.center,
                child: TkIcon(editing != null ? 'check' : 'arrow-up', size: 22, stroke: 2.4, color: dark ? t.brandDarkText : t.brandDark),
              ),
            ),
          )),
        ],
      ),
    );
  }
}
