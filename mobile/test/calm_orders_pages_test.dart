// The orders pages in the calm look (docs/spec/mobile-app-look.md, "The
// look", "Simple pages"): a customer's own orders and one of them, drawn
// with a realistic list, light and dark.

import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/your_orders.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'my_chats_test.dart' show at, drain, phone, press, settle;
import 'support.dart' show loadFonts;
import 'you_stage3_test.dart' show order, you;

void main() {
  setUpAll(loadFonts);

  testWidgets('your orders, and one opened', (t) async {
    phone(t, 1000);
    final api = you();
    api.routes['GET /v1/me/orders'] = (_) => {
      'orders': [
        order(chatId: 'c1', pay: true, state: 'accepted', made: '2026-11-15T10:00:00Z'),
        {...order(ref: 'BS-221', business: 'b2', name: 'Bola Stores', state: 'dispatched', made: '2026-11-14T16:20:00Z'), 'summary': '1 × Rice 50kg, 2 × Groundnut oil 5L', 'total_kobo': 9850000},
        {...order(ref: 'HB-7', business: 'b3', name: 'Halima’s Beauty', kind: 'booking', state: 'accepted', made: '2026-11-13T09:00:00Z'), 'total_kobo': 1500000},
        {...order(ref: 'MK-0990', state: 'completed', made: '2026-11-02T12:30:00Z'), 'total_kobo': 125000000},
        order(ref: 'EG-15', business: 'b4', name: 'Eko Grills', state: 'cancelled', made: '2026-10-28T19:05:00Z'),
      ],
      'next': null,
      'waiting_count': 1,
    };
    api.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => {
      ...order(chatId: 'c1', pay: true, state: 'accepted'),
      'lines': [
        {'name': 'Jollof rice', 'quantity': 2, 'price_kobo': 150000, 'line_kobo': 300000},
        {'name': 'Chapman', 'quantity': 1, 'price_kobo': 100000, 'line_kobo': 100000},
      ],
      'fulfilment': 'delivery',
      'zone': 'Yaba',
      'delivery_kobo': 50000,
      'paid_kobo': 0,
      'address': {'address': '12 Herbert Macaulay Way, Yaba', 'landmark': 'By the filling station'},
    };
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: YourOrdersTab(auth: api.auth(), onOpenChat: (id, {notice, draft = '', tool}) async {}, now: () => at, back: true),
    ));
    await settle(t);
    expect(find.text('Bola Stores'), findsOneWidget);
    await looks(t, 'your-orders');
    await press(t, find.text('Mama’s Kitchen').first);
    expect(find.text('Order MK-1042'), findsOneWidget);
    await looks(t, 'your-order');
    await drain(t);
  });
}
