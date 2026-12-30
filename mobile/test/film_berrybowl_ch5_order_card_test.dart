// A film for Berrybowl Kitchen, chapter 5 ("Running the rest of the business"),
// part (a): a web order arrives in the Taskiem chat as an order card. Bisi
// taps Accept, confirms Approve on the sheet, then taps Assign rider and gives
// the order to Ibrahim. Set-up from page_order_card_test.dart (the card's own
// answers) placed in the chat as taskiem_test.dart places its cards: a chat
// message of kind 'page_order'. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=<out> flutter test test/film_berrybowl_ch5_order_card_test.dart
//   python3 video/phone/compose.py --frames <out>/berrybowl-ch5-order-card --out o.mp4 --captions --time 13:10

import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/page_order_card.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_berrybowl_ch5_world.dart';
import 'support.dart';

const _order = {
  'reference': 'BE-28RZAY',
  'customer': 'Chiamaka Eze',
  'items': '2 Berry Layer Parfait Set, Medium',
  'fulfilment': 'delivery',
  'zone': 'Lekki Phase 1',
  'total_kobo': 1250000,
  'delivery_kobo': 150000,
  'payment': 'online',
  'paid_by': 'transfer',
  'paid': true,
};

const _approval = {
  'run_id': 'run1',
  'step_id': 'decide',
  'workflow': 'storefront-order',
  'environment': 'prod',
  'role': null,
  'required': 1,
  'approvals': 0,
  'level': 1,
  'levels': 1,
  'step_up': null,
  'policy': null,
  'step_name': 'Accept the order',
  'sole_approver': false,
  'requested_at': '2026-11-12T12:08:00Z',
  'timeout_at': null,
  'subject': {'reference': 'BE-28RZAY', 'total_kobo': 1250000},
};

Map<String, Object?> _msg(Map<String, Object?> extra) => {
  'id': 'm0',
  'channel': 'web',
  'inbound': false,
  'kind': 'page_order',
  'created_at': '2026-11-12T12:08:00Z',
  'text': jsonEncode({..._order, ...extra}),
};

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: berrybowl ch5 order card', (t) async {
    final f = Fixture('chat-taskiem');
    var status = 'received';
    final sent = <String>[];
    http.Response ok(Object b) => bbOk(b);
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          final p = req.url.path;
          if (req.method != 'GET') {
            sent.add('${req.method} $p ${req.body}');
            return ok({'status': 'approved'});
          }
          final base = bbBase(req, f);
          if (base != null) return base;
          return switch (p) {
            '/v1/taskiem-chat' when req.url.queryParameters.containsKey('after') => ok({'messages': <Object>[]}),
            '/v1/taskiem-chat' => ok({
              'messages': [_msg({'status': 'received', 'approval': _approval})],
            }),
            '/v1/taskiem-chat/page-orders/m0' => ok({
              'message': _msg(switch (status) {
                'accepted' => {'status': 'accepted', 'assign': true},
                'dispatched' => {'status': 'dispatched', 'rider': {'name': 'Ibrahim', 'status': 'offered'}},
                _ => {'status': 'received', 'approval': _approval},
              }),
            }),
            '/v1/chat-briefing' => ok({'ready': false, 'day': '2026-11-12', 'key': 'briefing:2026-11-12', 'put_off': true}),
            '/v1/riders' => ok({
              'riders': [
                {'id': 'r1', 'name': 'Ibrahim', 'active': true, 'zones': ['Lekki Phase 1'], 'presence': {'state': 'free'}, 'today': 2, 'fee_kobo': 150000, 'rating': 4.8, 'ratings': 21},
                {'id': 'r2', 'name': 'Kunle', 'active': true, 'zones': ['Yaba'], 'presence': {'state': 'free'}, 'today': 1, 'fee_kobo': 150000, 'rating': 4.5, 'ratings': 9},
              ],
              'zones': <Object>[],
            }),
            _ => null,
          };
        },
      ),
      now: () => DateTime.parse('2026-11-12T12:10:00Z'),
    )..load();
    bbSignedIn(chats.auth, f);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await _settle(t);
    expect(find.byType(PageOrderChatCard), findsOneWidget);

    final film = Film.start(t, 'berrybowl-ch5-order-card');
    film.say('A web order from Chiamaka arrives in the Taskiem chat.', who: 'Bisi · Berrybowl Kitchen');
    await film.hold(3.2);
    film.say('The card shows the order, ₦12,500 paid, with Decline and Accept.');
    await film.hold(3.6);
    film.say('Bisi taps Accept, then confirms on the sheet with Approve.');
    await film.hold(0.6);
    await film.tap(find.bySemanticsLabel(RegExp('^Accept: ')), then: 1.6);
    await _settle(t);
    await film.hold(1.8);
    status = 'accepted';
    await film.tap(find.text('Approve'), then: 0.4);
    await _settle(t);
    film.say('The card now reads Accepted, with an Assign rider button.');
    await film.hold(4.0);
    expect(find.text('Assign rider'), findsOneWidget);
    film.say('Bisi taps Assign rider and picks Ibrahim from the riders.');
    await film.hold(0.4);
    await film.tap(find.bySemanticsLabel(RegExp('^Assign rider: ')), then: 1.6);
    await _settle(t);
    await film.hold(1.4);
    await film.tap(find.textContaining('Ibrahim').first, then: 1.4);
    film.say('Tap Give to Ibrahim. The order is offered to him.');
    await film.hold(1.0);
    status = 'dispatched';
    await film.tap(find.text('Give to Ibrahim'), then: 0.4);
    await _settle(t);
    await film.hold(3.2);
    await film.finish();
    await t.pump(const Duration(seconds: 6));
    expect(sent, contains('POST /v1/storefront/orders/BE-28RZAY/offer {"rider_id":"r1"}'));
  }, skip: !filming);
}
