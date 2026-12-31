// An ad: "Sold in the chat" (video/series/ads), for Ada's Kitchen. Chiamaka
// Eze's WhatsApp message is read into an order card under her conversation
// (2 jollof rice, 1 zobo, N8,500, pick up); Ada taps Confirm. Then, in the
// Taskiem chat, Ada opens the tools, Sell, adds the same items, Next,
// Transfer, Record the sale: the sale stays in the chat as its Sale card, and
// Send receipt shares the receipt (the phone's own share sheet is not drawn).
// Adapted from film_food_customer_order_test.dart (the order card) and
// film_food_sell_at_counter_test.dart + sale_card_test.dart (Sell, the card).
// Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films flutter test test/film_ad_sold_in_chat_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/ad-sold-in-chat --out ad.mp4 --captions --time 13:00

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/customer.dart' show CustomerData, CustomerScreen;
import 'package:taskiem/chat/sale_card.dart' show shareSaleReceipt;
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_ada_ep23_world.dart';
import 'support.dart';

const _chiamaka = '01a1caf1-bffd-7bf6-b932-a1e10d4b7bab';

void main() {
  setUpAll(loadFonts);

  Future<void> load(WidgetTester t, {int n = 8}) async {
    for (var i = 0; i < n; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
      await t.pump();
    }
  }

  testWidgets('film: ad, sold in the chat', (t) async {
    final f = Fixture('customer-chidi');
    var status = 'open';
    var version = 3;
    Map<String, dynamic> draft() => {
      'id': 'OD1',
      'chat_id': _chiamaka,
      'status': status,
      'by_reader': true,
      'version': version,
      'questions': 0,
      'ready': true,
      'waits': null,
      'fulfilment': 'pickup',
      'address': null,
      'delivery_kobo': 0,
      'items_kobo': 850000,
      'total_kobo': 850000,
      'when': 'Today',
      'created_at': '2026-11-12T12:00:00Z',
      'updated_at': '2026-11-12T12:00:00Z',
      if (status == 'confirmed') 'reference': 'AK-1',
      if (status == 'confirmed') 'order_status': 'received',
      'lines': [
        {'id': 'L1', 'said': '2 jollof rice', 'item_id': '1', 'name': 'Jollof rice', 'quantity': 2, 'price_kobo': 350000},
        {'id': 'L2', 'said': '1 zobo', 'item_id': '27', 'name': 'Zobo', 'quantity': 1, 'price_kobo': 150000},
      ],
    };
    final sent = <String>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        final base = adaBase(req, f);
        if (base != null) return base;
        if (req.method == 'GET' && p == '/v1/customer-chats/$_chiamaka') {
          return adaOk({
            'id': _chiamaka,
            'name': 'Chiamaka Eze',
            'phone': '+2348031230142',
            'last': 'Hi Ada, 2 jollof rice and 1 zobo for pickup at 3pm',
            'last_mine': false,
            'last_at': '2026-11-12T12:00:00Z',
            'unread': 0,
            'window_open': true,
            'window_until': '2026-11-13T12:00:00Z',
            'stopped': false,
            'archived': false,
            'owes_kobo': 0,
            'open_invoices': 0,
          });
        }
        if (req.method == 'GET' && p == '/v1/customer-chats/$_chiamaka/messages') {
          return adaOk({
            'messages': [
              {'id': 'm1', 'mine': false, 'kind': 'text', 'body': 'Hi Ada, 2 jollof rice and 1 zobo for pickup at 3pm', 'read_at': null, 'created_at': '2026-11-12T12:00:00Z'},
            ],
            'more': false,
          });
        }
        if (req.method == 'GET' && p == '/v1/customer-chats/$_chiamaka/orders') {
          return adaOk({
            'orders': [draft()],
            'zones': <Object>[],
            'pay_page': true,
            'items': [
              {'id': '1', 'name': 'Jollof rice', 'price_kobo': 350000},
              {'id': '27', 'name': 'Zobo', 'price_kobo': 150000},
            ],
          });
        }
        if (req.method == 'GET') return null;
        sent.add('${req.method} $p ${req.body}');
        if (p == '/v1/order-drafts/OD1/confirm') {
          status = 'confirmed';
          version++;
          return adaOk({'told': true});
        }
        return adaOk({});
      }),
      now: () => DateTime.parse('2026-11-12T12:03:00Z'),
    );
    adaMe(chats.auth, f);
    chats.load();
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: CustomerScreen(data: CustomerData(chats, _chiamaka, follow: false))));
    await load(t);
    await t.pumpAndSettle();

    final film = Film.start(t, 'ad-sold-in-chat');
    film.say("A customer's message becomes an order card.", who: "Ada · Ada's Kitchen");
    await film.play(3.0);
    film.say('Two jollof rice, one zobo, ₦8,500. Ready.');
    await film.hold(2.2);
    film.say('One tap and Ada confirms the order.');
    await t.ensureVisible(find.bySemanticsLabel('Confirm'));
    await t.pump();
    await film.hold(0.5);
    await film.tap(find.bySemanticsLabel('Confirm'), then: 0.6);
    await film.tap(find.text('Confirm it'), then: 0.8);
    await film.settle();
    await film.hold(1.8);

    // Ada's Taskiem chat: Sell, then the sale's card.
    final f2 = Fixture('chat-tools');
    final items = <Map<String, dynamic>>[
      {'id': '1', 'name': 'Jollof rice', 'available': true, 'stock': 34, 'unit': 'plate', 'price_kobo': 350000},
      {'id': '27', 'name': 'Zobo', 'available': true, 'stock': 30, 'unit': 'bottle', 'price_kobo': 150000},
      {'id': '13', 'name': 'Moi moi', 'available': true, 'stock': 40, 'unit': 'portion', 'price_kobo': 100000},
    ];
    final msgs = <Map<String, dynamic>>[];
    final card = {
      'sale_id': 's1',
      'reference': 'S-7QX4KD',
      'amount_kobo': 850000,
      'paid_how': 'transfer',
      'lines': [
        {'name': 'Jollof rice', 'quantity': 2, 'unit': 'plate', 'price_kobo': 350000, 'line_kobo': 700000},
        {'name': 'Zobo', 'quantity': 1, 'unit': 'bottle', 'price_kobo': 150000, 'line_kobo': 150000},
      ],
      'left': <Object>[],
    };
    final sale = {
      'sale': {
        'id': 's1',
        'reference': 'S-7QX4KD',
        'lines': [
          {'item_id': '1', 'item': 'Jollof rice', 'quantity': 2, 'unit': 'plate', 'price_kobo': 350000, 'line_kobo': 700000},
          {'item_id': '27', 'item': 'Zobo', 'quantity': 1, 'unit': 'bottle', 'price_kobo': 150000, 'line_kobo': 150000},
        ],
        'amount_kobo': 850000,
        'paid_how': 'transfer',
        'status': 'recorded',
        'by': 'user:u1',
        'sold_at': '2026-11-12T12:05:00Z',
      },
      'business': "Ada's Kitchen",
      'receipt_url': 'https://app.taskiem.test/v1/sale-receipts/abc.def',
    };
    final chats2 = ChatsData(
      f2.auth(also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/taskiem-chat') return adaOk({'messages': msgs});
        final base = adaBase(req, f2);
        if (base != null) return base;
        if (req.method == 'GET' && p == '/v1/stock') {
          return adaOk({'keeps_stock': true, 'catalogue': 'products', 'low': 0, 'published': false, 'stuck': <Object>[], 'items': items});
        }
        if (req.method == 'GET' && p == '/v1/stock/sales/s1') return adaOk(sale);
        if (req.method != 'GET') {
          sent.add('${req.method} $p ${req.body}');
          if (p == '/v1/stock/sales') {
            // The server puts the sale in the chat as its card.
            msgs.add({'id': 'sl1', 'channel': 'web', 'inbound': false, 'kind': 'sale', 'text': jsonEncode(card), 'created_at': '2026-11-12T12:05:00Z'});
            return adaOk({'sale': sale['sale']});
          }
          if (p == '/v1/chat-diary') {
            final line = {'id': 'd1', 'channel': 'web', 'inbound': false, 'kind': 'diary', 'text': 'Receipt for S-7QX4KD shared', 'created_at': '2026-11-12T12:06:00Z'};
            msgs.add(line);
            return adaOk({'line': line});
          }
          return adaOk({});
        }
        return null;
      }),
      now: () => DateTime.parse('2026-11-12T12:05:00Z'),
    );
    adaMe(chats2.auth, f2);
    chats2.load();
    final was = shareSaleReceipt;
    shareSaleReceipt = (w) async => true;
    addTearDown(() => shareSaleReceipt = was);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats2, follow: false))));
    await load(t);
    await t.pumpAndSettle();

    Finder tile(String n) => find.bySemanticsLabel(RegExp('^$n, '));
    film.say('Then Ada records the sale from Taskiem.');
    await film.hold(0.8);
    await film.tap(find.bySemanticsLabel('Open tools'), then: 0.9);
    await film.settle();
    await film.tap(tile('Sell'), then: 1.0);
    await film.settle();
    await film.hold(0.6);
    film.say('She adds the items, then taps Next.');
    await film.tap(find.bySemanticsLabel('One more Jollof rice'), then: 0.5);
    await film.tap(find.bySemanticsLabel('One more Jollof rice'), then: 0.5);
    await film.tap(find.bySemanticsLabel('One more Zobo'), then: 0.9);
    await film.settle();
    await film.hold(0.5);
    await film.tap(find.bySemanticsLabel('Next'), then: 0.8);
    await film.settle();
    film.say('She picks Transfer and records the sale.');
    await film.hold(0.4);
    await film.tap(find.bySemanticsLabel('Transfer'), then: 0.8);
    await film.hold(0.4);
    await film.tap(find.bySemanticsLabel('Record the sale'), then: 0.8);
    await load(t);
    // The app's Sell sheet steps back to its list when the sale is recorded
    // from the chat (its back handler takes the pop), so Ada closes it.
    await film.hold(0.5);
    await film.tap(find.bySemanticsLabel('Close'), then: 0.8);
    await load(t);
    await t.pump(const Duration(milliseconds: 600));
    film.say('The sale lands in the chat, with a receipt.');
    await film.play(2.2);
    await t.ensureVisible(find.bySemanticsLabel(RegExp('^Send the receipt for')));
    await t.pump();
    film.say('Send receipt shares it with the customer.');
    await film.hold(0.6);
    await film.tap(find.bySemanticsLabel(RegExp('^Send the receipt for')), then: 0.6);
    await load(t);
    await t.pump(const Duration(milliseconds: 600));
    await film.play(2.5);
    await film.finish();
    expect(sent.where((s) => s.startsWith('POST /v1/stock/sales')).length, 1);
    expect(sent.where((s) => s.contains('/confirm')).length, 1);
  }, skip: !filming);
}
