// A film of the paper slips in a business's chat: countering an offer, and
// the moments between two states (a delivery just accepted, just arrived; an
// account number on its way, its last five minutes, paid and the next one;
// staff asking to pay from the wallet; a business's own bank account).
// Set-up from pay_in_chat_fakes.dart; the filming is film.dart's. Skipped
// unless VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films flutter test test/film_chat_slips_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/slips-counter --out counter.mp4 --captions

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/deal.dart';
import 'package:taskiem/chat/my_chat.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'pay_in_chat_fakes.dart';
import 'support.dart';

/// A linked business's chat whose clock runs with the film, and whose
/// server's side the film writes.
class _Chat {
  _Chat(this.t, {this.role = 'supplier'});

  /// What they are to us.
  final String role;
  final WidgetTester t;
  final messages = <Map<String, Object?>>[];
  final bills = <String, Map<String, Object?>>{};

  /// What a press does on the server's side, by the end of its path.
  final on = <String, Object? Function()>{};
  late final DateTime _began = t.binding.clock.now();
  Duration _on = Duration.zero;
  int _n = 0;
  late final ConversationData data;

  DateTime now() => linkAt.add(_on).add(t.binding.clock.now().difference(_began));

  /// Time goes by.
  void later(Duration d) => _on += d;

  void add(Map<String, Object?> card, {bool mine = false}) => messages.add(linkCard('s-${_n++}', card, now().toUtc().toIso8601String(), mine: mine));

  void words(String body, {bool mine = false}) =>
      messages.add({'id': 's-${_n++}', 'link': linkId, 'mine': mine, 'kind': 'text', 'body': body, 'sender_name': mine ? 'Ada' : 'Tunde', 'created_at': now().toUtc().toIso8601String(), 'read_at': now().toUtc().toIso8601String()});

  Future<void> open() async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-tunde');
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/link-chats/$linkId/messages') {
          final after = DateTime.tryParse(req.url.queryParameters['after'] ?? '');
          if (req.url.queryParameters.containsKey('before')) return okJson({'messages': <Object>[]});
          return okJson({'messages': [for (final m in messages) if (after == null || DateTime.parse(m['created_at']! as String).isAfter(after)) m]});
        }
        if (req.method == 'GET') {
          for (final b in bills.entries) {
            if (p == '/v1/bills/${b.key}' || p == '/v1/bills/${b.key}/transfer') return okJson(b.value);
          }
          if (p == '/v1/links') {
            // They buy from us, where the film is of selling to them.
            final links = Map<String, dynamic>.from(f.json(p));
            links['links'] = [for (final l in (links['links'] as List).cast<Map<String, dynamic>>()) l['id'] == linkId ? {...l, 'role': role} : l];
            return okJson(links);
          }
          if (p.startsWith('/v1/trade-orders/')) return http.Response('{"error":"not here"}', 404, headers: {'content-type': 'application/json'});
          return null;
        }
        for (final a in on.entries) {
          if (p.endsWith(a.key)) return okJson(a.value() ?? <String, Object>{});
        }
        return okJson(<String, Object>{});
      }),
      now: now,
    )..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == linkId);
    data = ConversationData(chats, conv, follow: false);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: data)));
    await _land(t);
  }

  /// What was written on the server's side comes in, as the stream brings it.
  Future<void> pull() async {
    await t.runAsync(data.pull);
    await t.pump();
  }
}

Future<void> _land(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 600));
}

/// What a press asked of the server, answered while the film runs.
Future<void> _answer(WidgetTester t, Film f, {double seconds = 1}) async {
  for (var i = 0; i < 4; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await f.play(seconds / 4);
  }
}

Map<String, Object?> _deal(DateTime until, List<(String, int, String?)> steps) => {
  'until': until.toUtc().toIso8601String(),
  'steps': [
    for (final (by, k, who) in steps) {'by': by, 'total_kobo': k, 'who': ?who, 'at': '2026-11-11T12:30:00Z'},
  ],
};

void main() {
  setUpAll(loadFonts);

  testWidgets('film: countering an offer', (t) async {
    final c = _Chat(t, role: 'customer');
    Map<String, Object?> order(String event, int k, List<(String, int, String?)> steps) => {
      'doc': 'order',
      'event': event,
      'reference': 'P-9XTV54',
      'id': 'o1',
      'amount_kobo': k,
      'was_kobo': 79000000,
      'deal': _deal(c.now().add(const Duration(hours: 47, minutes: 30)), steps),
    };
    c.words('Good morning. Can you do better on the 20 bags of rice?');
    c.later(const Duration(minutes: 1));
    c.add(order('offered', 74000000, [('buyer', 74000000, null)]));
    c.on['/change'] = () {
      c.add(order('countered', 77000000, [('buyer', 74000000, null), ('seller', 77000000, 'Ada')]), mine: true);
      return null;
    };
    c.on['/accept'] = () {
      c.add({'doc': 'order', 'event': 'accept', 'reference': 'P-9XTV54', 'id': 'o1', 'amount_kobo': 76000000}, mine: true);
      return null;
    };
    await c.open();
    final f = Film.start(t, 'slips-counter');
    f.say('They offer ₦740,000. You tap Counter.', who: 'Countering');
    await f.hold(2.6);
    await f.tap(find.bySemanticsLabel('Counter P-9XTV54'), then: 1.2);
    final boxes = find.descendant(of: find.byType(DealSlip), matching: find.byType(EditableText));
    f.say('The lines open on the same slip. Type your price.');
    await f.keyboard(true);
    await t.ensureVisible(find.bySemanticsLabel('Send counter P-9XTV54'));
    await f.hold(0.5);
    await f.type(boxes.first, '770000');
    await f.hold(1.2);
    f.say('Add a word if you like.');
    await f.tap(boxes.at(1), then: 0.2);
    await f.keyboard(true, kind: 'text');
    await f.type(boxes.at(1), 'Best I can do', perKey: 0.09);
    await f.hold(0.6);
    await f.keyboard(false);
    await f.hold(0.5);
    f.say('Send counter.');
    await f.tap(find.bySemanticsLabel('Send counter P-9XTV54'), then: 0.2);
    await _answer(t, f);
    await f.hold(2.4);
    c.later(const Duration(minutes: 2));
    c.add(order('countered', 76000000, [('buyer', 74000000, null), ('seller', 77000000, 'Ada'), ('buyer', 76000000, null)]));
    await c.pull();
    f.say('They come back with ₦760,000. Every price so far is on the slip.');
    await f.hold(4);
    f.say('You accept it.');
    await f.tap(find.bySemanticsLabel('Accept ₦760,000 P-9XTV54'), then: 0.2);
    await _answer(t, f, seconds: 1.8);
    await f.tap(find.bySemanticsLabel(RegExp(r'^Accept (order|delivery)$')).last, then: 0.2);
    await _answer(t, f);
    f.say('The stamp changes to Accepted.');
    await f.hold(3);
    await f.finish();
  }, skip: !filming);

  testWidgets('film: a delivery, step by step', (t) async {
    final c = _Chat(t, role: 'customer');
    Map<String, Object?> d(String event) => {'doc': 'delivery', 'event': event, 'reference': 'AK-3MWP7R', 'id': 'o5', 'amount_kobo': 350000};
    c.words('One basket for Yaba, please.');
    c.later(const Duration(minutes: 1));
    c.add(d('offered'));
    for (final (path, event) in [('/accept', 'accepted'), ('/picked_up', 'picked_up'), ('/arrived', 'arrived'), ('/delivered', 'delivered')]) {
      c.on[path] = () {
        c.add(d(event), mine: true);
        return null;
      };
    }
    await c.open();
    final f = Film.start(t, 'slips-delivery');
    f.say('They offer you a delivery. You accept.', who: 'A delivery');
    await f.hold(2.2);
    await f.tap(find.bySemanticsLabel('Accept AK-3MWP7R'), then: 0.2);
    await _answer(t, f, seconds: 1.8);
    await f.tap(find.bySemanticsLabel(RegExp(r'^Accept (order|delivery)$')).last, then: 0.2);
    await _answer(t, f);
    f.say('Just accepted: the next step is Picked up.');
    await f.hold(2.6);
    c.later(const Duration(minutes: 9));
    await f.tap(find.bySemanticsLabel('Picked up AK-3MWP7R'), then: 0.2);
    await _answer(t, f);
    f.say('On the way.');
    await f.hold(1.8);
    c.later(const Duration(minutes: 22));
    await f.tap(find.bySemanticsLabel('Arrived AK-3MWP7R'), then: 0.2);
    await _answer(t, f);
    f.say('Just arrived, at their door.');
    await f.hold(2.6);
    await f.tap(find.bySemanticsLabel('Delivered AK-3MWP7R'), then: 0.2);
    await _answer(t, f);
    f.say('Delivered.');
    await f.hold(2.4);
    await f.finish();
  }, skip: !filming);

  testWidgets('film: paying by transfer', (t) async {
    final c = _Chat(t);
    c.words('Here is the bill for this morning.');
    c.later(const Duration(minutes: 1));
    c.add({'doc': 'bill', 'event': 'bill', 'reference': 'INV-0008', 'id': 'B1', 'amount_kobo': 140000});
    c.bills['B1'] = billJson();
    Map<String, Object?> number(Duration left) => {...openTransfer(), 'expires_at': c.now().add(left).toUtc().toIso8601String()};
    c.on['/transfer'] = () {
      c.bills['B1'] = billJson(transfer: {'state': 'asking', 'amount_kobo': 140000});
      c.add({'doc': 'bill', 'event': 'transfer', 'reference': 'INV-0008', 'id': 'B1', 'amount_kobo': 140000}, mine: true);
      return c.bills['B1'];
    };
    await c.open();
    final f = Film.start(t, 'slips-transfer');
    f.say('You tap Pay by transfer.', who: 'Paying by transfer');
    await f.hold(2);
    await f.tap(find.bySemanticsLabel(RegExp('^Pay by transfer, ₦1,400')), then: 0.2);
    await _answer(t, f);
    f.say('First it gets you an account number.');
    await f.hold(2.4);
    c.bills['B1'] = billJson(transfer: number(const Duration(minutes: 30)));
    // The card asks again every few seconds.
    await _answer(t, f, seconds: 4);
    f.say('Here it is, good for 30 minutes. Each line can be copied.');
    await f.hold(1.6);
    await f.tap(find.bySemanticsLabel('Copy the account number'), then: 2);
    c.later(const Duration(minutes: 24, seconds: 57));
    f.say('The last five minutes: the time turns amber.');
    await f.hold(4.4);
    c.bills['B1'] = billJson(due: 0, transfer: {...openTransfer(), 'state': 'paid', 'paid_at': c.now().toUtc().toIso8601String(), 'next': 'B2'});
    // Read again every ten seconds while it waits.
    await t.pump(const Duration(seconds: 7));
    await _answer(t, f, seconds: 3.5);
    f.say('It landed. The slip becomes a receipt, with Pay the next one.');
    await f.hold(3.4);
    await f.finish();
  }, skip: !filming);

  testWidgets('film: staff ask to pay from the wallet', (t) async {
    final c = _Chat(t);
    c.words('Here is the bill for this morning.');
    c.later(const Duration(minutes: 1));
    c.add({'doc': 'bill', 'event': 'bill', 'reference': 'INV-0008', 'id': 'B1', 'amount_kobo': 140000});
    c.bills['B1'] = billJson(ways: const ['transfer', 'taskiem', 'wallet_approval']);
    c.on['/pay-now'] = () {
      c.bills['B1'] = billJson(ways: const ['transfer'], pending: billPending());
      return payNowAnswer('approval', approvers: ['Tunde']);
    };
    await c.open();
    final f = Film.start(t, 'slips-staff');
    f.say('Staff who can’t pay by themselves see Ask to pay from wallet.', who: 'For staff');
    await f.hold(3);
    await f.tap(find.bySemanticsLabel(RegExp('^Ask to pay from wallet')), then: 0.2);
    await _answer(t, f);
    f.say('It is sent to Tunde to approve.');
    await f.hold(3);
    await f.finish();
  }, skip: !filming);

  testWidgets('film: a business’s own bank account', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final m = invoiceMessage(ways: const ['bank', 'wallet']);
    (m['card']! as Map<String, Object?>)['bank_account'] = {'bank_name': 'Guaranty Trust Bank', 'account_number': '0123456789', 'account_name': 'Ada Stores Limited'};
    final api = personChatApi(() => [m]);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: MyChatScreen(data: MyChatData(api.auth(), 'c1', follow: false, now: () => personAt))));
    await _land(t);
    final f = Film.start(t, 'slips-bank');
    f.say('This business takes transfers into its own bank account.', who: 'Their own bank');
    await f.hold(2.6);
    await f.tap(find.bySemanticsLabel(RegExp('^Pay by transfer')), then: 0.2);
    await _answer(t, f);
    f.say('Its account slides out under the invoice.');
    await f.hold(4);
    await f.finish();
  }, skip: !filming);
}

