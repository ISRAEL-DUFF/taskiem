// Notices and the approval card in the Taskiem chat (docs/spec/
// mobile-app-look.md, "Notices" and "The approval card"; drawn 11 December
// 2026): a notice is a small box, the tick at the start of its first line
// and its time drawn at the end; one order's steps fold into one line that
// opens to show each step; other changes within 5 minutes fold as a
// business chat's; an approval request is a card with the order's lines,
// its total, its facts in words and Reject and Approve, which say what was
// decided in their place.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/approval_card.dart';
import 'package:taskiem/chat/cards.dart';
import 'package:taskiem/chat/diary_mark.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

Map<String, dynamic> _diary(String id, String text, String at, {String? order, String? step}) => {
  'id': id,
  'channel': 'web',
  'inbound': false,
  'kind': 'diary',
  'text': text,
  'created_at': at,
  'order_ref': ?order,
  'order_step': ?step,
};

const _orderApproval = {
  'run_id': '01a1cac4-0000-7000-8000-00000000a001',
  'step_id': 'decide',
  'step_name': 'Accept or decline the order',
  'workflow': 'Orders',
  'state': 'open',
  'sole_approver': true,
  // 19:59 in Lagos the day after the fixture's (14:24 in Lagos).
  'expires_at': '2026-11-12T18:59:00Z',
  'order': {
    'reference': 'P-F8N6E3',
    'customer': 'Ada',
    'lines': [
      {'name': 'Phone case, black', 'quantity': 1, 'line_kobo': 120000},
    ],
    'delivery_kobo': 20000,
    'total_kobo': 140000,
    'paid': false,
  },
};

const _payApproval = {
  'run_id': '01a1cac4-0000-7000-8000-00000000a002',
  'step_id': 'ok',
  'step_name': 'Pay the supplier',
  'workflow': 'Pay supplier bills',
  'state': 'open',
  'subject': {'amount_kobo': 4500000, 'account_name': 'Kunle Supplies', 'paid': false, 'due_date': '2026-11-20'},
};

final _messages = [
  _diary('d1', 'Price of Phone case: ₦1,200 → ₦1,400', '2026-11-11T13:02:00Z'),
  {
    'id': 'ap1',
    'channel': 'telegram',
    'inbound': false,
    'kind': 'text',
    'text': 'Approval needed: Orders · Accept or decline the order (prod)\n\nreference: P-F8N6E3\ncustomer: Ada\npaid: false\ntotal: ₦1,400',
    'buttons': [
      {'title': 'Approve'},
      {'title': 'Reject'},
    ],
    'created_at': '2026-11-11T13:09:00Z',
    'approval': _orderApproval,
  },
  _diary('o1', 'You accepted order P-F8N6E3 from Vedhub smart phones and accessories', '2026-11-11T13:11:00Z', order: 'P-F8N6E3', step: 'accept'),
  {'id': 't1', 'channel': 'web', 'inbound': true, 'kind': 'text', 'text': 'status', 'created_at': '2026-11-11T13:12:00Z'},
  _diary('o2', 'Order P-F8N6E3 is ready', '2026-11-11T13:14:00Z', order: 'P-F8N6E3', step: 'ready'),
  _diary('o3', 'Order P-F8N6E3 is on its way', '2026-11-11T13:16:00Z', order: 'P-F8N6E3', step: 'dispatched'),
  _diary('s1', 'Stock of Rice counted: 40 bags', '2026-11-11T13:17:00Z'),
  _diary('s2', 'Sent invoice INV-0009', '2026-11-11T13:19:00Z'),
  {
    'id': 'ap2',
    'channel': 'whatsapp',
    'inbound': false,
    'kind': 'text',
    'text': 'Approval needed: Pay supplier bills · Pay the supplier (prod)\n\namount_kobo: 4500000',
    'created_at': '2026-11-11T13:20:00Z',
    'approval': _payApproval,
  },
];

const _json = {'content-type': 'application/json; charset=utf-8'};

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
  }

  Future<List<http.Request>> open(WidgetTester t, {TkMode mode = TkMode.light, List<Map<String, Object?>>? messages}) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-taskiem');
    final sent = <http.Request>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.method == 'GET' && req.url.path == '/v1/taskiem-chat') {
          return http.Response(jsonEncode({'messages': req.url.queryParameters.containsKey('after') ? [] : messages ?? _messages}), 200, headers: _json);
        }
        if (req.method == 'POST' && req.url.path.startsWith('/v1/approvals/')) {
          sent.add(req);
          return http.Response(jsonEncode({'run_id': 'r', 'step_id': 's', 'status': 'approved', 'level': 1, 'levels': 1, 'self_approved': true}), 200, headers: _json);
        }
        return null;
      }),
      now: () => f.at,
    )..load();
    await t.pumpWidget(TaskiemApp(mode: mode, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await settle(t);
    return sent;
  }

  testWidgets('a notice: the tick on its first line beside wrapped words, its time drawn', (t) async {
    t.view.physicalSize = const Size(360, 640);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    const words = 'Order P-F8N6E3 from Vedhub smart phones and accessories is on its way to the customer now';
    await t.pumpWidget(
      TaskiemApp(
        home: Center(child: DiaryLine(words: words, when: 'You, 20:59', time: '20:59')),
      ),
    );
    final text = t.getRect(find.text(keepCodesWhole(words)));
    final tick = t.getRect(find.byType(DiaryDot));
    expect(text.height, greaterThan(30), reason: 'the words wrap');
    expect((tick.top - text.top).abs(), lessThan(6), reason: 'the tick at the start of the first line');
    expect(tick.right, lessThan(text.left), reason: 'beside the words, not above them');
    expect(find.text('20:59'), findsOneWidget, reason: 'its time drawn');
    // A reference is never broken at its hyphen ("P-" / "F8N6E3").
    expect(keepCodesWhole('Order P-F8N6E3 and INV-0042'), 'Order P-\u2060F8N6E3 and INV-\u20600042');
    expect(keepCodesWhole('a well-known shop'), 'a well-known shop');
    expect(t.getRect(find.text('20:59')).left, greaterThan(text.left), reason: 'at the end of the words');
    expect(find.bySemanticsLabel(RegExp('You, 20:59')), findsOneWidget);
  });

  test('a small line’s mark is by what it says', () {
    for (final (words, mark) in [
      ('Sent invoice INV-0003', DiaryMark.sent),
      ('Sent a reminder for invoice INV-0003', DiaryMark.sent),
      ('Price of Rice: ₦76,000 → ₦78,000', DiaryMark.price),
      ('Rice, 25kg bag: ₦48,000 → ₦50,000', DiaryMark.price),
      ('Stock in: Rice +20', DiaryMark.stock),
      ('Stock of Rice counted: 12 → 9', DiaryMark.stock),
      ('Added Garri, 10kg', DiaryMark.stock),
      ('Added a row to Visitors', DiaryMark.done),
      ('You accepted order P-F8N6E3', DiaryMark.order),
      ('You declined order P-F8N6E3', DiaryMark.stopped),
      ('Order P-F8N6E3 is ready', DiaryMark.order),
      ('Order P-F8N6E3 is on its way', DiaryMark.onWay),
      ('Offered order P-F8N6E3 to Musa', DiaryMark.onWay),
      ('You delivered order P-F8N6E3', DiaryMark.delivered),
      ('Paid MUSA BELLO ₦3,000 (delivery)', DiaryMark.paid),
      ("Ada's Kitchen paid ₦1,400 by transfer", DiaryMark.paid),
      ('Counted ₦45,000 on INV-0003, paid outside Taskiem', DiaryMark.paid),
      ('Received ₦1,400 from Vedhub · RCT-2026-0042', DiaryMark.receipt),
      ('Cancelled invoice INV-0003', DiaryMark.stopped),
      ('Undid merging Bola', DiaryMark.undone),
      ('Sent to Tunde for approval', DiaryMark.waits),
      ('New main photo of Rice', DiaryMark.photo),
      ('Linked with Vedhub', DiaryMark.link),
      ('Something new', DiaryMark.done),
    ]) {
      expect(diaryMarkOf(words), mark, reason: words);
    }
  });

  testWidgets('one order, one line: its latest step, with its steps to open', (t) async {
    await open(t);
    final latest = find.textContaining(keepCodesWhole('Order P-F8N6E3 is on its way'), findRichText: true);
    await seeInThread(t, latest);
    expect(latest, findsOneWidget);
    expect(find.textContaining(keepCodesWhole('You accepted order P-F8N6E3'), findRichText: true), findsNothing, reason: 'folded into the latest');
    expect(find.textContaining(keepCodesWhole('Order P-F8N6E3 is ready'), findRichText: true), findsNothing);
    expect(find.text('3 steps · see them'), findsOneWidget);
    await t.tap(find.text('3 steps · see them'));
    await t.pump();
    expect(find.text('You accepted it'), findsOneWidget);
    expect(find.text('Ready'), findsOneWidget);
    expect(find.text('On its way'), findsOneWidget);
    expect(find.text('13:11'), findsOneWidget, reason: 'each step with its time');
    expect(find.text('Hide the steps'), findsOneWidget);
    await t.ensureVisible(find.text('Hide the steps'));
    await t.pump();
    await t.tap(find.text('Hide the steps'));
    await t.pump();
    expect(find.text('You accepted it'), findsNothing);
  });

  testWidgets('changes within 5 minutes fold in the Taskiem chat, as in a business chat', (t) async {
    await open(t);
    final last = find.textContaining(keepCodesWhole('Sent invoice INV-0009'), findRichText: true);
    await seeInThread(t, last);
    expect(last, findsOneWidget);
    expect(find.textContaining('Stock of Rice counted', findRichText: true), findsNothing);
    expect(find.text('and 1 earlier change'), findsOneWidget);
    await t.tap(find.text('and 1 earlier change'));
    await t.pump();
    expect(find.textContaining('Stock of Rice counted', findRichText: true), findsOneWidget);
    // A change on its own is a line of its own, its time drawn.
    final price = find.textContaining('Price of Phone case', findRichText: true);
    await seeInThread(t, price);
    expect(price, findsOneWidget);
    expect(find.text('13:02'), findsOneWidget);
  });

  testWidgets('the approval card: the order, its total, its facts in words; Approve says so in place', (t) async {
    final sent = await open(t);
    await seeInThread(t, find.text('Approve this order?'));
    expect(find.text('Approve this order?'), findsOneWidget);
    expect(find.text('Shop order'), findsOneWidget);
    expect(find.text('P-F8N6E3 from Ada'), findsOneWidget);
    expect(find.text('From your shop on Telegram'), findsOneWidget);
    expect(find.text('1 × Phone case, black'), findsOneWidget);
    expect(find.text('₦1,200'), findsOneWidget);
    expect(find.text('Delivery'), findsOneWidget);
    expect(find.text('Total'), findsOneWidget);
    expect(find.text('₦1,400'), findsOneWidget);
    expect(find.text('Not paid yet'), findsOneWidget);
    expect(find.text('Only you can approve'), findsOneWidget);
    expect(find.text('Expires tomorrow 19:59'), findsOneWidget, reason: 'in Lagos time, its day in words');
    expect(find.textContaining('paid: false', findRichText: true), findsNothing, reason: 'never the raw words');
    await looks(t, 'taskiem-approval-card');
    final approve = find.descendant(of: find.byKey(const ValueKey('approval-ap1')), matching: find.bySemanticsLabel('Approve'));
    await t.ensureVisible(approve);
    await t.tap(approve);
    await settle(t);
    expect(sent.single.url.path, '/v1/approvals/${_orderApproval['run_id']}/decide');
    expect(jsonDecode(sent.single.body), {'decision': 'approved'});
    expect(find.text('You approved this'), findsOneWidget);
    expect(find.text('Only you can approve'), findsNothing, reason: 'decided: nothing more to approve');
    expect(find.text('P-F8N6E3 from Ada'), findsOneWidget, reason: 'the card stays, decided');
    expect(find.text('Approved'), findsOneWidget, reason: 'its stamp');
  });

  testWidgets('an approval of anything else: tidy rows, and Reject says so in place', (t) async {
    final sent = await open(t);
    await seeInThread(t, find.text('Approve this?'));
    expect(find.text('Pay the supplier'), findsOneWidget);
    expect(find.text('On WhatsApp'), findsOneWidget);
    expect(find.text('Amount'), findsOneWidget);
    expect(find.text('₦45,000'), findsOneWidget);
    expect(find.text('Kunle Supplies'), findsOneWidget);
    expect(find.text('Due date'), findsOneWidget);
    expect(find.text('Paid'), findsOneWidget);
    expect(find.text('No'), findsOneWidget, reason: 'a yes or no in words');
    expect(find.textContaining('amount_kobo', findRichText: true), findsNothing);
    final reject = find.descendant(of: find.byKey(const ValueKey('approval-ap2')), matching: find.bySemanticsLabel('Reject'));
    await t.ensureVisible(reject);
    await t.tap(reject);
    await settle(t);
    expect(jsonDecode(sent.single.body), {'decision': 'rejected'});
    expect(find.text('You rejected this'), findsOneWidget);
  });

  testWidgets('a first payment and who asked are said; one that is not theirs to decide has no buttons', (t) async {
    Map<String, Object?> pay(Map<String, Object?> more) => {
      'id': 'ap9', 'channel': 'whatsapp', 'inbound': false, 'kind': 'text', 'text': 'Approval needed', 'created_at': '2026-11-11T13:20:00Z',
      'approval': {..._payApproval, 'first_payment': true, 'asked_by': 'Obi (operator)', ...more},
    };
    // The card in the thread, not what Needs you shows beside it.
    Finder onCard(String words) => find.descendant(of: find.byKey(const ValueKey('approval-ap9')), matching: find.text(words));
    await open(t, messages: [pay({})]);
    await seeInThread(t, find.text('Asked by Obi (operator)'));
    expect(onCard('First payment to this account'), findsOneWidget);
    expect(onCard('Asked by Obi (operator)'), findsOneWidget);
    expect(onCard('Approve'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    const why = 'You asked for this: someone else must decide it';
    await open(t, messages: [pay({'not_yours': why})]);
    await seeInThread(t, find.text(why));
    expect(onCard(why), findsOneWidget);
    expect(onCard('Approve'), findsNothing);
    expect(onCard('Reject'), findsNothing);
  });

  testWidgets('one approval, one card: a second send naming it stays its words', (t) async {
    final twice = [
      ..._messages.take(2),
      {
        'id': 'ap1b',
        'channel': 'whatsapp',
        'inbound': false,
        'kind': 'text',
        'text': 'Sent to WhatsApp',
        'created_at': '2026-11-11T13:09:30Z',
        'approval': _orderApproval,
      },
    ];
    await open(t, messages: twice);
    await seeInThread(t, find.text('Approve this order?'));
    expect(find.text('Approve this order?'), findsOneWidget);
    expect(find.byKey(const ValueKey('approval-ap1b')), findsNothing);
    expect(find.textContaining('Sent to WhatsApp', findRichText: true), findsOneWidget);
  });

  test('an approval expires in Lagos time, its day in words', () {
    final now = DateTime.utc(2026, 12, 11, 19, 59); // 20:59 in Lagos, a Friday
    expect(expiresWords(DateTime.utc(2026, 12, 11, 21, 30), now), 'today 22:30');
    expect(expiresWords(DateTime.utc(2026, 12, 12, 18, 59), now), 'tomorrow 19:59');
    expect(expiresWords(DateTime.utc(2026, 12, 11, 23, 30), now), 'tomorrow 00:30');
    expect(expiresWords(DateTime.utc(2026, 12, 15, 9), now), 'Tuesday 10:00');
    expect(expiresWords(DateTime.utc(2026, 12, 20, 9), now), '20 Dec 10:00');
  });
}
