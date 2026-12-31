// A customer's "Your orders" link (docs/spec/invoices-and-money-log.md
// §6.9), as the business turns it off and on from the customer's chat:
// "Orders link" in the ⋯ menu with On or Off beside it; turning it off asks
// first; on again makes a new link; a toast after; none for staff who
// cannot manage invoices, nor for a customer with no link to have.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/customer.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'support.dart';

const _chidi = '01a1caf1-bffd-7bf6-b932-a1e10d4b7bab';

http.Response _ok(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
}

void _phone(WidgetTester t) {
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

/// The stand-in server's orders link, on or not; [puts] has each PUT body.
Future<http.Response?> Function(http.Request) _link(List<Map<String, dynamic>> puts, {bool on = true, bool available = true}) {
  var state = on;
  return (req) async {
    if (!req.url.path.endsWith('/orders-link')) return null;
    if (req.method == 'PUT') {
      final b = jsonDecode(req.body) as Map<String, dynamic>;
      puts.add(b);
      state = b['on'] == true;
    }
    return _ok({'available': available, 'on': state, 'made': true});
  };
}

Future<void> _menu(WidgetTester t) async {
  await t.tap(find.bySemanticsLabel('More about this conversation'));
  await t.pumpAndSettle();
}

void main() {
  setUpAll(loadFonts);

  testWidgets('Orders link: On; off asks first, then a toast; on again', (t) async {
    _phone(t);
    final f = Fixture('customer-chidi');
    final puts = <Map<String, dynamic>>[];
    final data = CustomerData(ChatsData(f.auth(also: _link(puts)), now: () => f.at), _chidi, follow: false);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: CustomerScreen(data: data)));
    await _settle(t);
    await _menu(t);
    expect(find.text('Orders link'), findsOneWidget);
    expect(find.text('On'), findsOneWidget);
    await expectPressable(t);

    // Off asks first; Keep it on changes nothing.
    await t.tap(find.text('Orders link'));
    await t.pumpAndSettle();
    expect(find.textContaining('’s orders link?'), findsOneWidget);
    await t.tap(find.text('Keep it on'));
    await t.pumpAndSettle();
    expect(puts, isEmpty);

    await _menu(t);
    await t.tap(find.text('Orders link'));
    await t.pumpAndSettle();
    await t.tap(find.text('Turn off link'));
    await _settle(t);
    expect(puts.single, {'on': false});
    expect(find.text('Orders link off'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
    await t.pumpAndSettle();

    // On again: no question, a new link.
    await _menu(t);
    expect(find.text('Off'), findsOneWidget);
    await t.tap(find.text('Orders link'));
    await _settle(t);
    expect(puts.last, {'on': true});
    expect(find.text('Orders link on: a new link'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
    await t.pumpAndSettle();
  });

  testWidgets('no Orders link for a customer with none', (t) async {
    _phone(t);
    final f = Fixture('customer-chidi');
    final puts = <Map<String, dynamic>>[];
    await t.pumpWidget(TaskiemApp(
        mode: TkMode.light,
        home: CustomerScreen(data: CustomerData(ChatsData(f.auth(also: _link(puts, available: false)), now: () => f.at), _chidi, follow: false))));
    await _settle(t);
    await _menu(t);
    expect(find.text('Orders link'), findsNothing);
  });

  testWidgets('no Orders link for staff who cannot manage invoices', (t) async {
    _phone(t);
    final f = Fixture('customer-chidi');
    final puts = <Map<String, dynamic>>[];
    final auth = f.auth(also: _link(puts));
    auth.me = Me.fromJson({...f.json('/v1/me'), 'permissions': ['order.handle', 'invoice.read', 'chat.trade']});
    await t.pumpWidget(TaskiemApp(mode: TkMode.dark, home: CustomerScreen(data: CustomerData(ChatsData(auth, now: () => f.at), _chidi, follow: false))));
    await _settle(t);
    await _menu(t);
    expect(find.text('Orders link'), findsNothing);
  });
}
