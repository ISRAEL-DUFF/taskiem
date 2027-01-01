// Riders by voice on the phone (docs/spec/voice.md §33, V6 B): a rider
// business's Deliveries in the bar with the microphone; one delivery with
// its steps, the drop, the cash and what was said; Wrong one? in place of
// Undo; "delivered" waiting for its photo; which one and the cash asked
// with taps; customer not home; the business's order with the rider's
// voice; the names a rider sends.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/attachments.dart';
import 'package:taskiem/chat/composer.dart';
import 'package:taskiem/chat/deliveries_tab.dart';
import 'package:taskiem/kit/sheet.dart' show TkCta;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_command.dart';
import 'package:taskiem/voice/voice_mic.dart' show VoiceMicButton;
import 'package:taskiem/voice/voice_news.dart';
import 'package:taskiem/voice/voice_queue.dart';
import 'package:taskiem/voice/voice_riders.dart';
import 'package:taskiem/voice/voice_settings.dart' show VoiceNamesPage;

import 'guidelines.dart';
import 'lock_test.dart' show FakeUnlocker;
import 'looks.dart';
import 'support.dart';

http.Response _j(Object b, [int s = 200]) => http.Response(jsonEncode(b), s, headers: {'content-type': 'application/json'});

/// 7 December 2026, 12:00 in Lagos.
final _now = DateTime.utc(2026, 12, 7, 11);

class _Camera extends Pickers {
  const _Camera();
  @override
  Future<PickedFile?> camera({double? side}) async => PickedFile(bytes: Uint8List.fromList([1, 2, 3]), name: 'door.jpg', type: 'image/jpeg');
}

Map<String, dynamic> _order(String id, String ref, String biz, String status, {String area = 'Yaba', int fee = 100000, Map<String, dynamic> more = const {}, Map<String, dynamic> delivery = const {}}) => {
  'id': id, 'order_reference': ref, 'link': 'l1', 'buyer': 'b1', 'buyer_name': biz, 'reference': 'PO-$ref', 'lines': const [], 'total_kobo': fee,
  'status': status, 'order_status': status, 'invoice_at': 'delivered', 'auto_accept': false, 'placed_by_seller': false,
  'created_at': '2026-12-07T08:00:00Z', 'updated_at': '2026-12-07T10:00:00Z', 'accepted_at': '2026-12-07T09:00:00Z',
  'delivery': {'delivery_id': 'd-$id', 'drop_area': area, 'proof_required': false, 'door_payment': false, ...delivery},
  ...more,
};

final _q7 = _order('o1', 'TK-Q7R8', 'Mama Put', 'arrived', delivery: {
  'pickup': 'Mama Put, 12 Herbert Macaulay Way', 'picked_up_at': '2026-12-07T10:20:00Z', 'arrived_at': '2026-12-07T10:40:00Z',
  'proof_required': true, 'door_payment': true, 'cash_kobo': 1850000,
  'customer': {'name': 'Ngozi', 'phone': '08031234567', 'address': '4 Akoka Road', 'landmark': 'by the blue gate'},
}, more: {
  // What was said, as the rider's GET /v1/trade-orders/{id} has it.
  'said': [
    {'words': 'I’m at the door', 'at': '2026-12-07T10:40:00Z', 'step': 'arrived', 'command_id': 'v2', 'by': 'Bayo', 'told': 'Ngozi', 'playable': true, 'wrong': true},
  ],
});
final _l4 = _order('o2', 'TK-L4M5', 'Ada Stores', 'dispatched', area: 'Lekki', fee: 150000, delivery: {
  'pickup': 'Ada Stores, 3 Allen Avenue', 'picked_up_at': '2026-12-07T10:52:00Z',
  'customer': {'name': 'Tolu', 'phone': '08035550000', 'address': '9 Admiralty Way'},
});
final _a1 = _order('o3', 'TK-A1B2C3', 'Ada Stores', 'delivered', area: 'Ajah', fee: 150000, more: {'delivered_at': '2026-12-07T10:44:00Z'});
final _z9 = _order('o4', 'TK-Z9X8', 'Ada Stores', 'delivered', area: 'Lekki', fee: 150000, more: {'delivered_at': '2026-12-07T09:20:00Z'});

Map<String, dynamic> _cmd(String id, String state, {Map<String, dynamic>? extra}) => {
  'id': id, 'said_at': '2026-12-07T10:44:00Z', 'state': state, 'words': '', 'line': '', 'reason': '', 'where': 'deliveries', 'seconds': 3,
  'by': {'id': 'u', 'name': 'Bayo'}, 'can_undo': false, 'can_sort': true, 'has_recording': true, 'twice': false, 'twice_seen': false, ...?extra,
};

final _delivered = _cmd('v1', 'recorded', extra: {
  'words': 'delivered A1B2C3', 'line': 'TK-A1B2C3 delivered · Ngozi told', 'made_kind': 'delivery_step', 'made_id': 'o3', 'wrong': true,
  'delivery': {'ref': 'TK-A1B2C3', 'business': 'Ada Stores', 'area': 'Ajah', 'step': 'delivered', 'told': 'Ngozi'},
});
final _atDoor = _cmd('v2', 'recorded', extra: {
  'said_at': '2026-12-07T10:40:00Z', 'words': 'I’m at the door', 'line': 'TK-Q7R8 at the door · Ngozi told', 'made_kind': 'delivery_step', 'made_id': 'o1', 'wrong': true,
  'delivery': {'ref': 'TK-Q7R8', 'business': 'Mama Put', 'area': 'Yaba', 'step': 'arrived', 'told': 'Ngozi'},
});
final _which = _cmd('v3', 'unsorted', extra: {
  'said_at': '2026-12-07T10:58:00Z', 'words': 'delivered', 'made_kind': 'delivery_step', 'ask': 'delivery', 'question': 'Which one did you deliver?', 'reason': 'both are at the door',
  'choices': [{'label': 'TK-Q7R8 · Yaba', 'value': 'TK-Q7R8'}, {'label': 'TK-L4M5 · Lekki', 'value': 'TK-L4M5'}, {'label': 'Neither', 'value': 'neither'}],
});
final _cash = _cmd('v4', 'unsorted', extra: {
  'said_at': '2026-12-07T10:59:00Z', 'words': 'delivered, collected fifteen thousand cash', 'made_kind': 'delivery_step', 'made_id': 'o1', 'ask': 'cash',
  'question': '₦15,000 cash?', 'reason': '₦18,500 is due',
  'choices': [{'label': '₦18,500, all of it', 'value': '1850000'}, {'label': '₦15,000, short', 'value': '1500000'}, {'label': 'Type it', 'value': 'type'}],
  'delivery': {'ref': 'TK-Q7R8', 'business': 'Mama Put', 'step': 'delivered', 'cash_kobo': 1500000},
});
final _photo = _cmd('v5', 'needs_photo', extra: {
  'words': 'delivered Q7R8', 'line': 'TK-Q7R8: delivered needs a photo', 'made_kind': 'delivery_step', 'made_id': 'o1', 'delivery_ref': 'TK-Q7R8',
  'question': 'Mama Put asks for a photo: take it and TK-Q7R8 is delivered.',
  'delivery': {'ref': 'TK-Q7R8', 'business': 'Mama Put', 'step': 'delivered'},
});

typedef Sent = ({String method, String path, String body});

class _Rider {
  _Rider({List<Map<String, dynamic>>? orders, List<Map<String, dynamic>>? commands}) : orders = orders ?? [_q7, _l4, _a1, _z9], commands = commands ?? [_delivered, _atDoor];
  final List<Map<String, dynamic>> orders;
  final List<Map<String, dynamic>> commands;
  final sent = <Sent>[];
  Map<String, dynamic>? names;

  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    final type = req.headers['content-type'] ?? req.headers['Content-Type'] ?? '';
    if (req.method != 'GET') sent.add((method: req.method, path: p, body: type.startsWith('multipart/') ? 'photo' : req.body));
    if (p == '/v1/voice/settings') return _j({'on': true, 'available': true});
    if (p == '/v1/trade-orders' && req.method == 'GET') return _j({'orders': orders});
    if (p.startsWith('/v1/trade-orders/') && req.method == 'GET') {
      final id = Uri.decodeComponent(p.split('/').last);
      final o = orders.where((o) => o['id'] == id || o['order_reference'] == id).firstOrNull;
      return o == null ? _j({'error': 'Not found'}, 404) : _j({'order': o});
    }
    if (p.startsWith('/v1/trade-orders/')) return _j({});
    if (p == '/v1/availability') return _j({'state': 'free', 'businesses': 2});
    if (p == '/v1/voice/commands' && req.method == 'GET') {
      final toSort = commands.where((c) => c['state'] == 'unsorted' || c['state'] == 'needs_photo').toList();
      return _j({'commands': req.url.queryParameters['tab'] == 'to_sort' ? toSort : commands, 'to_sort': toSort.length});
    }
    // A recording sent: what it came to, at once.
    if (p == '/v1/voice/commands' && req.method == 'POST') return _j(commands.first);
    if (p.endsWith('/wrong')) return _j({...commands.first, 'wrong': false, 'line': 'Ada Stores was told'});
    if (p.endsWith('/answer')) return _j({..._which, 'state': 'recorded', 'line': 'TK-Q7R8 delivered · Ngozi told'});
    if (p == '/v1/voice/names' && names != null) return _j(names!);
    return null;
  }
}

Future<void> _go(WidgetTester t, [int n = 6]) async {
  for (var i = 0; i < n; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 20)));
    await t.pump(const Duration(milliseconds: 50));
  }
}

void main() {
  setUpAll(loadFonts);

  Future<(_Rider, Auth)> open(WidgetTester t, Widget Function(Auth a) home, {_Rider? rider, double height = 844}) async {
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final r = rider ?? _Rider();
    final auth = Fixture('chats').auth(also: r.answer);
    auth.me = Me.fromJson({...auth.me!.toJson(), 'delivers': true, 'tenant_name': 'Swift Dispatch', 'permissions': const ['storefront.manage', 'link.manage']});
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(auth)));
    await _go(t);
    return (r, auth);
  }

  test('a delivery has one reference: the business’s, never the rider’s own “-D”', () {
    expect(deliveryRef(const {'order_reference': 'AD-GXHMD7-D'}), 'AD-GXHMD7');
    expect(deliveryRef(const {'order_reference': 'AD-GXHMD7-D4K'}), 'AD-GXHMD7');
    expect(deliveryRef(const {'order_reference': '', 'reference': 'AD-GXHMD7'}), 'AD-GXHMD7');
  });

  test('a rider’s command: its delivery, its step in words, Wrong one?', () {
    final c = VoiceCommand(_delivered);
    expect(voiceIsDelivery(c), isTrue);
    expect(voiceDeliveryOf(c), (ref: 'TK-A1B2C3', business: 'Ada Stores', area: 'Ajah', step: 'delivered', told: 'Ngozi'));
    expect(voiceCanSayWrong(c), isTrue);
    expect(voiceNeedsPhoto(VoiceCommand(_photo)), isTrue);
    expect(voiceDeliveryOf(VoiceCommand({..._photo, 'delivery': null}))?.ref, 'TK-Q7R8', reason: 'delivery_ref when that is all');
    expect(voiceIsDelivery(VoiceCommand(_cmd('x', 'recorded', extra: {'made_kind': 'sale'}))), isFalse);
    expect(voiceStepWords('arrived'), 'at the door');
    expect(deliveryWhere(_q7), 'at the door 11:40');
    expect(deliveryWhere(_l4), 'picked up 11:52');
    expect(deliveryCash(_q7), 1850000);
    expect(deliveredToday(_a1, _now), isTrue);
    expect(saidAbout([VoiceCommand(_delivered), VoiceCommand(_atDoor), VoiceCommand(_cash)], _q7).map((c) => c.id), ['v2', 'v4']);
  });

  testWidgets('Deliveries as drawn: held, done today, said by voice, the hint; a delivery opens', (t) async {
    late VoiceQueue q;
    final (r, _) = await open(t, (a) {
      q = VoiceQueue(a)..mic.value = true;
      return DeliveriesTab(auth: a, queue: q, now: () => _now);
    });
    addTearDown(q.dispose);
    expect(find.text('Deliveries'), findsOneWidget);
    expect(find.text('Swift Dispatch · Free · 2 held'), findsOneWidget);
    expect(find.text('Held · 2'), findsOneWidget);
    expect(find.text('Done today · 2'), findsOneWidget);
    expect(find.text('TK-Q7R8 · Mama Put'), findsOneWidget);
    expect(find.text('to Yaba · at the door 11:40'), findsOneWidget);
    expect(find.text('cash ₦18,500'), findsOneWidget, reason: 'the cash to collect at the row’s end');
    expect(find.text('At the door'), findsOneWidget);
    expect(find.text('to Lekki · picked up 11:52'), findsOneWidget);
    expect(find.text('to Ajah · delivered 11:44'), findsOneWidget);
    expect(find.text('said by voice'), findsOneWidget, reason: 'under the amount');
    expect(find.text('to Lekki · delivered 10:20'), findsOneWidget, reason: 'tapped, not said');
    expect(find.textContaining('Say what happened'), findsOneWidget);
    await looks(t, 'deliveries-rider');
    await expectPressable(t);
    await t.tap(find.text('TK-L4M5 · Ada Stores'));
    await _go(t);
    expect(find.byType(DeliveryPage), findsOneWidget);
    expect(r.sent, isEmpty);
  });

  testWidgets('"delivered" with two at the door: Which one? with a tap each, answered at once', (t) async {
    late VoiceQueue q;
    final (r, _) = await open(
      t,
      (a) {
        q = VoiceQueue(a);
        return DeliveriesTab(auth: a, queue: q, now: () => _now);
      },
      rider: _Rider(orders: [_q7, {..._l4, 'status': 'arrived', 'delivery': {...(_l4['delivery'] as Map), 'arrived_at': '2026-12-07T10:58:00Z'}}], commands: [_which]),
    );
    addTearDown(q.dispose);
    expect(find.text('Which one did you deliver?'), findsOneWidget);
    expect(find.text('TK-L4M5 · Lekki'), findsOneWidget);
    expect(find.text('Neither'), findsOneWidget);
    await looks(t, 'deliveries-which');
    await t.tap(find.text('TK-Q7R8 · Yaba'));
    await _go(t);
    expect(r.sent.single, (method: 'POST', path: '/v1/voice/commands/v3/answer', body: '{"value":"TK-Q7R8"}'));
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('an offered delivery: Accept asks first, with where to, the cash and the fee; Not now takes nothing', (t) async {
    final offered = _order('o9', 'TK-N3W1', 'Mama Put', 'received', delivery: {'pickup': 'Mama Put, 12 Herbert Macaulay Way', 'door_payment': true, 'cash_kobo': 1850000});
    final (r, _) = await open(t, (a) => DeliveryPage(auth: a, id: 'o9', now: () => _now), rider: _Rider(orders: [offered], commands: const []));
    await t.tap(find.text('Accept'));
    await _go(t);
    expect(find.text('Accept this delivery?'), findsOneWidget);
    expect(find.text('Mama Put · TK-N3W1'), findsOneWidget);
    expect(find.text('₦18,500 to collect'), findsWidgets);
    expect(find.text('Your fee'), findsOneWidget);
    await looks(t, 'delivery-accept-sure');
    await t.tap(find.text('Not now'));
    await _go(t);
    expect(r.sent, isEmpty);
    await t.tap(find.text('Accept'));
    await _go(t);
    await t.tap(find.text('Accept delivery'));
    await _go(t);
    expect(r.sent.single.path, '/v1/trade-orders/o9/accept');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('one delivery as drawn: steps, pick up, drop with Call, cash, what was said; Wrong one? asks, then tells', (t) async {
    final (r, _) = await open(t, (a) => DeliveryPage(auth: a, id: 'o1', now: () => _now), height: 1000);
    expect(find.text('TK-Q7R8'), findsOneWidget);
    expect(find.text('Mama Put · fee ₦1,000'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Accepted, .*; Picked up, 11:20; At the door, 11:40; Delivered, not yet')), findsOneWidget);
    expect(find.text('Mama Put, 12 Herbert Macaulay Way'), findsOneWidget);
    expect(find.text('picked up 11:20'), findsOneWidget);
    expect(find.text('08031234567 · 4 Akoka Road, Yaba · by the blue gate'), findsOneWidget);
    expect(find.text('₦18,500 to collect'), findsOneWidget);
    expect(find.text('“I’m at the door”'), findsOneWidget);
    expect(find.text('11:40 · Ngozi told'), findsOneWidget);
    expect(find.text('Customer not home'), findsOneWidget);
    expect(find.text('Can’t deliver'), findsNothing); // the server's Can't answers an offer only
    await looks(t, 'delivery-rider');
    await expectPressable(t);
    await t.tap(find.bySemanticsLabel('Wrong one? I’m at the door'));
    await _go(t);
    expect(find.text('Wrong one?'), findsWidgets);
    expect(find.textContaining('Mama Put is told that TK-Q7R8’s “at the door” was wrong'), findsOneWidget);
    await t.tap(find.text('Tell Mama Put'));
    await _go(t);
    expect(r.sent.single, (method: 'POST', path: '/v1/voice/commands/v2/wrong', body: '{}'));
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Delivered needs a photo: Not yet sends nothing; Take the photo opens the camera and sends it', (t) async {
    final (r, _) = await open(t, (a) => DeliveryPage(auth: a, id: 'o1', pickers: const _Camera(), now: () => _now), height: 1000);
    // ₦18,500 is due at the door: taking it is what delivers it, asked first.
    Future<void> tookCash() async {
      await t.tap(find.widgetWithText(TkCta, 'Cash received'));
      await _go(t);
      expect(find.text('You took ₦18,500 in cash?'), findsOneWidget);
      await t.tap(find.text('Cash received').last);
      await _go(t);
    }

    await tookCash();
    expect(find.text('Delivered needs a photo'), findsOneWidget);
    await snap(t, 'delivery-photo');
    await t.tap(find.text('Not yet'));
    await _go(t);
    expect(r.sent, isEmpty);
    await tookCash();
    await t.tap(find.text('Take the photo'));
    await _go(t);
    expect(r.sent.single, (method: 'POST', path: '/v1/trade-orders/o1/cash', body: 'photo'));
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('"delivered" said where proof is asked: the quiet line’s Take the photo opens the delivery and its sheet', (t) async {
    late VoiceQueue q;
    final (_, _) = await open(t, (a) {
      q = VoiceQueue(a);
      return Builder(
        builder: (context) => Column(
          children: [
            Expanded(child: DeliveriesTab(auth: a, queue: q, now: () => _now)),
            VoiceNewsLines(queue: q, onAction: (n) => unawaited(voiceNewsAction(context, q, n))),
          ],
        ),
      );
    }, rider: _Rider(commands: [_photo]));
    addTearDown(q.dispose);
    expect(find.text('TK-Q7R8: delivered needs a photo'), findsOneWidget, reason: 'on the list too');
    await t.runAsync(() => q.add(Uint8List.fromList([1, 2, 3]), where: 'deliveries', seconds: 2));
    await _go(t);
    await t.tap(find.text('Take the photo').last);
    await _go(t, 10);
    expect(find.byType(DeliveryPage), findsOneWidget);
    // The cash due at the door is asked first: it is what delivers it.
    await t.tap(find.text('Cash received').last);
    await _go(t);
    expect(find.text('Delivered needs a photo'), findsOneWidget);
    expect(find.text('Waiting for the photo'), findsOneWidget, reason: 'on the page under the sheet');
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a rider’s step by voice: the quiet line says who was told, Wrong one? in Undo’s place', (t) async {
    late VoiceQueue q;
    final (r, _) = await open(t, (a) {
      q = VoiceQueue(a);
      return Builder(builder: (context) => Align(alignment: Alignment.bottomCenter, child: VoiceNewsLines(queue: q, onAction: (n) => unawaited(voiceNewsAction(context, q, n)))));
    }, rider: _Rider(commands: [_delivered]));
    addTearDown(q.dispose);
    await t.runAsync(() => q.add(Uint8List.fromList([1, 2, 3]), where: 'deliveries', seconds: 2));
    await _go(t);
    r.sent.removeWhere((x) => x.path == '/v1/voice/commands');
    expect(find.text('TK-A1B2C3 delivered · Ngozi told'), findsOneWidget);
    expect(find.bySemanticsLabel('Undo'), findsNothing);
    expect(find.text('Wrong one?'), findsOneWidget);
    await snap(t, 'voice-rider-line');
    await t.tap(find.text('Wrong one?'));
    await _go(t);
    await t.tap(find.text('Tell Ada Stores'));
    await _go(t);
    expect(r.sent.single, (method: 'POST', path: '/v1/voice/commands/v1/wrong', body: '{}'));
    expect(find.text('Ada Stores was told'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('cash said that is not what is due: asked with taps on the delivery', (t) async {
    final (r, _) = await open(t, (a) => DeliveryPage(auth: a, id: 'o1', now: () => _now), rider: _Rider(commands: [_atDoor, _cash]), height: 1100);
    expect(find.text('₦15,000 cash?'), findsOneWidget);
    expect(find.text('₦18,500, all of it'), findsOneWidget);
    expect(find.text('₦15,000, short'), findsOneWidget);
    expect(find.text('Type it'), findsOneWidget);
    await looks(t, 'delivery-cash');
    await t.tap(find.text('₦15,000, short'));
    await _go(t);
    expect(r.sent.single, (method: 'POST', path: '/v1/voice/commands/v4/answer', body: '{"value":"1500000"}'));
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('customer not home: asked, sent, then said on the page; it stays at the door', (t) async {
    final notHome = _cmd('v6', 'recorded', extra: {
      'said_at': '2026-12-07T11:04:00Z', 'words': 'customer not home', 'line': 'TK-Q7R8: Ngozi told you’re at the door · Mama Put told', 'made_kind': 'delivery_step', 'made_id': 'o1',
      'delivery': {'ref': 'TK-Q7R8', 'business': 'Mama Put', 'step': 'not_home', 'told': 'Ngozi'},
    });
    final (r, _) = await open(t, (a) => DeliveryPage(auth: a, id: 'o1', now: () => _now));
    await t.tap(find.text('Customer not home'));
    await _go(t);
    await t.tap(find.text('Tell them'));
    await _go(t);
    expect(r.sent.single, (method: 'POST', path: '/v1/trade-orders/o1/not_home', body: '{}'));
    await t.pump(const Duration(seconds: 5));

    await t.pumpWidget(const SizedBox());
    final q7 = {
      ..._q7,
      'delivery': {...(_q7['delivery'] as Map), 'not_home_at': '2026-12-07T11:04:00Z'},
      'said': [
        ...(_q7['said'] as List),
        {'words': 'customer not home', 'at': '2026-12-07T11:04:00Z', 'step': 'not_home', 'command_id': 'v6', 'by': 'Bayo', 'told': 'Ngozi', 'playable': true, 'wrong': true},
      ],
    };
    expect(notHome['id'], 'v6');
    await open(t, (a) => DeliveryPage(auth: a, id: 'o1', now: () => _now), rider: _Rider(orders: [q7, _l4], commands: const []));
    expect(find.text('Customer not home, 12:04'), findsOneWidget);
    expect(find.textContaining('Ngozi was sent: “Your rider is at your door and could not reach you.” Mama Put was told.'), findsOneWidget);
    expect(find.text('Customer not home'), findsNothing, reason: 'said already');
    expect(find.text('Delivered'), findsWidgets, reason: 'still at the door');
    await looks(t, 'delivery-not-home');
  });

  testWidgets('a rider’s command page: no Undo, Wrong one?, the delivery it moved', (t) async {
    final (r, _) = await open(t, (a) => VoiceCommandPage(auth: a, command: VoiceCommand(_delivered), now: () => _now), rider: _Rider(commands: [_delivered]));
    expect(find.text('TK-A1B2C3 delivered · Ngozi told'), findsOneWidget);
    expect(find.textContaining('there is no Undo. Wrong one? tells Ada Stores'), findsOneWidget);
    expect(find.text('Undo'), findsNothing);
    await t.tap(find.text('Wrong one?'));
    await _go(t);
    await t.tap(find.text('Tell Ada Stores'));
    await _go(t);
    expect(r.sent.where((s) => s.path == '/v1/voice/commands/v1/wrong'), hasLength(1));
    await t.pump(const Duration(seconds: 5));
    await t.tap(find.text('TK-A1B2C3 delivered · Ngozi told'));
    await _go(t);
    expect(find.byType(DeliveryPage), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Names I listen for, for a rider: the words sent, customers’ names never', (t) async {
    final r = _Rider()
      ..names = {
        'products': <String>[], 'products_count': 0, 'people': <String>[], 'people_count': 0,
        'rider_words': ['Ada Stores', 'Mama Put', 'TK-Q7R8', 'TK-L4M5', 'Yaba', 'Lekki', 'picked up', 'at the door', 'delivered'],
      };
    await open(t, (a) => VoiceNamesPage(auth: a), rider: r);
    expect(find.text('For a rider'), findsOneWidget);
    expect(find.text('Sent with each voice note.'), findsOneWidget);
    expect(find.text('Mama Put'), findsOneWidget);
    expect(find.text('Customers’ names'), findsOneWidget);
    expect(find.text('No list of them is sent'), findsOneWidget);
    expect(find.text('References said as you say them'), findsOneWidget);
    await looks(t, 'voice-names-rider');
    await expectPressable(t);
  });

  testWidgets('large text: Deliveries and one delivery cut nothing off', (t) async {
    final r = _Rider(commands: [_atDoor, _cash]);
    final auth = Fixture('chats').auth(also: r.answer);
    auth.me = Me.fromJson({...auth.me!.toJson(), 'delivers': true, 'tenant_name': 'Swift Dispatch', 'permissions': const ['storefront.manage']});
    Future<void> drive(WidgetTester t) => _go(t);
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: DeliveriesTab(auth: auth, now: () => _now)), drive: drive);
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: DeliveryPage(auth: auth, id: 'o1', now: () => _now)), drive: drive);
  });

  testWidgets('a rider business’s bar: Deliveries in Orders’ place, the microphone said there is deliveries', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final r = _Rider();
    final auth = Fixture('chats').auth(also: r.answer);
    auth.me = Me.fromJson({...auth.me!.toJson(), 'delivers': true, 'tenant_name': 'Swift Dispatch', 'permissions': [...auth.me!.permissions, 'storefront.manage']});
    final prefs = await t.runAsync(() async {
      final p = Prefs(MemoryKeyStore());
      await p.load();
      return p;
    });
    await t.pumpWidget(TaskiemApp(auth: auth, unlocker: FakeUnlocker(), prefs: prefs));
    await _go(t, 10);
    expect(find.text('Orders'), findsNothing);
    await t.tap(find.text('Deliveries').last);
    await _go(t);
    expect(find.byType(DeliveriesTab), findsOneWidget);
    expect(t.widget<VoiceMicButton>(find.byType(VoiceMicButton)).where(), 'deliveries');
    await t.pumpWidget(const SizedBox());
    await _go(t);
  });

  // V6-9: the order says it waits for the photo (`needs_photo`), whatever
  // its status: offered when only picked up, and without the command read.
  testWidgets('needs_photo on the order: Take the photo on the list and the page, even only picked up', (t) async {
    final l4 = {..._l4, 'needs_photo': true, 'needs_photo_command': 'v9', 'delivery': {...(_l4['delivery'] as Map<String, dynamic>), 'proof_required': true}};
    final rider = _Rider(orders: [_q7, l4, _a1, _z9], commands: [_delivered]);
    await open(t, (a) => DeliveriesTab(auth: a, now: () => _now, pickers: const _Camera()), rider: rider);
    expect(find.text('TK-L4M5: delivered needs a photo'), findsOneWidget);
    await looks(t, 'deliveries-needs-photo');
    await t.tap(find.bySemanticsLabel('Take the photo for TK-L4M5'));
    await _go(t, 10);
    expect(find.byType(DeliveryPage), findsOneWidget);
    expect(find.text('Waiting for the photo'), findsOneWidget, reason: 'picked up, not at the door');
    expect(find.text('Delivered needs a photo'), findsOneWidget, reason: 'opened to take it');
    await t.tap(find.text('Take the photo').last);
    await _go(t);
    expect(rider.sent.single, (method: 'POST', path: '/v1/trade-orders/o2/delivered', body: 'photo'));
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('cash said to be short: the page says so and offers no photo, never all of it taken', (t) async {
    final o = {..._l4, 'status': 'arrived', 'needs_photo': true, 'delivery': {...(_l4['delivery'] as Map<String, dynamic>), 'proof_required': true, 'cash_kobo': 1100000, 'short_kobo': 900000}};
    final rider = _Rider(orders: [o], commands: const []);
    await open(t, (a) => DeliveriesTab(auth: a, now: () => _now, pickers: const _Camera()), rider: rider);
    await t.tap(find.bySemanticsLabel('Take the photo for TK-L4M5'));
    await _go(t, 10);
    expect(find.text('The cash was short'), findsOneWidget);
    expect(find.textContaining('You said ₦9,000 of ₦11,000.'), findsOneWidget);
    expect(find.text('Cash received'), findsNothing);
    expect(find.text('Take the photo'), findsNothing);
    expect(find.text('Customer not home'), findsOneWidget);
    expect(rider.sent, isEmpty);
    await t.pump(const Duration(seconds: 6));
  });
}
