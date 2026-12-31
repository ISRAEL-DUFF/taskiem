// The Bookings screen (M6 part O; web StorefrontBookings.tsx, lib/
// bookings.ts): bookings by day, Move and Cancel; the hours, days off and
// rules saved as the API takes them.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/bookings_page.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/kit/mobile.dart' show TkFormSheet;
import 'package:taskiem/chat/words.dart' show Tone;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'saved_stub.dart';
import 'support.dart';

var noTimes = false;

void main() {
  setUpAll(loadFonts);

  test('a day typed is a real one; statuses as the web words them', () {
    expect(isDay('2026-12-25'), isTrue);
    expect(isDay('2026-02-30'), isFalse);
    expect(isDay('2026-13-01'), isFalse);
    expect(isDay('25/12/2026'), isFalse);
    // As people write one, in the box a booking is moved with.
    expect(dayTyped('14 Nov 2026'), '2026-11-14');
    expect(dayTyped('4 november 2026'), '2026-11-04');
    expect(dayTyped('25/12/2026'), '2026-12-25');
    expect(dayTyped('2026-11-14'), '2026-11-14');
    expect(dayTyped('30 Feb 2026'), isNull);
    expect(dayTyped('5 Foo 2026'), isNull);
    expect(dayWritten('2026-11-04'), '4 Nov 2026');
    expect(orderStatus('refund_due'), (label: 'Refund due', tone: Tone.danger));
    expect(orderStatus('price_changed').label, 'Waiting for the customer to confirm new prices');
  });

  test('bookings by day, their spans and states', () {
    final g = groupByDay([
      {'id': 'b', 'starts_at': '2026-11-14T09:00:00Z'},
      {'id': 'a', 'starts_at': '2026-11-13T09:00:00Z', 'ends_at': '2026-11-13T09:45:00Z'},
      {'id': 'c', 'starts_at': '2026-11-13T23:30:00Z'},
    ]);
    expect(g.map((x) => x.label), ['Fri 13 Nov', 'Sat 14 Nov'], reason: '23:30 UTC is the 14th in Lagos');
    expect(g.last.bookings.map((b) => b['id']), ['c', 'b']);
    expect(timeSpan(g.first.bookings.first), '10:00–10:45');
    expect(canChange({'kind': 'booking', 'status': 'paid'}), isTrue);
    expect(canChange({'kind': 'booking', 'status': 'completed'}), isFalse);
    expect(Notice.of(90).minutes, 90);
    expect(Notice.of(120).hours, isTrue);
  });

  Future<List<String>> open(WidgetTester t, {SavedStub? stub, List<Map<String, dynamic>>? more}) async {
    t.view.physicalSize = const Size(390, 5000);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final sf = {
      'services_table': 'T1',
      'services_columns': {'name': 'Name'},
      'published_version': 2,
      'availability': {
        'days': [
          [
            {'open': '09:00', 'close': '17:00'},
          ],
          <Object>[],
          <Object>[],
          <Object>[],
          <Object>[],
          <Object>[],
          <Object>[],
        ],
        'off': ['2020-01-01'],
      },
      'draft': {'hours': {'days': <Object>[]}},
    };
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        if (stub?.answer(req) case final r?) return r;
        if (req.method == 'GET') {
          if (p == '/v1/storefront') return ok(sf);
          if (p == '/v1/storefront/services') {
            return ok({
              'items': [
                {'id': 'S1', 'name': 'Braids', 'duration_minutes': 90, 'price_kobo': 1500000},
              ],
            });
          }
          if (p == '/v1/storefront/bookings/BK-1/times') {
            if (noTimes) return http.Response(jsonEncode({'error': 'not found'}), 404, headers: {'content-type': 'application/json'});
            final day = req.url.queryParameters['day'] ?? '2099-11-13';
            return ok({
              'service': {'id': 'S1', 'name': 'Braids', 'minutes': 90},
              'days': ['2099-11-13', '2099-11-14'],
              'day': day,
              'times': day == '2099-11-14' ? ['2099-11-14T10:00:00Z', '2099-11-14T12:00:00Z'] : ['2099-11-13T13:00:00Z'],
            });
          }
          if (p == '/v1/storefront/bookings') {
            return ok({
              'bookings': [
                {
                  'id': 'B1',
                  'kind': 'booking',
                  'reference': 'BK-1',
                  'status': 'accepted',
                  'service_name': 'Braids',
                  'starts_at': '2099-11-13T09:00:00Z',
                  'ends_at': '2099-11-13T10:30:00Z',
                  'customer': {'name': 'Ngozi', 'phone': '0803'},
                },
                ...?more,
              ],
            });
          }
          return null;
        }
        sent.add('${req.method} $p ${req.body}');
        if (p.endsWith('/move')) {
          return ok({
            'booking': {'reference': 'BK-1', 'starts_at': '2099-11-14T10:00:00Z'},
          });
        }
        if (p.endsWith('/cancel')) {
          return ok({
            'booking': {'reference': 'BK-1', 'status': 'cancelled'},
          });
        }
        return ok(sf);
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BookingsPage(auth: chats.auth, now: () => f.at)));
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pumpAndSettle();
    return sent;
  }

  /// A sheet's picture, on a phone's own screen.
  Future<void> sheetLooks(WidgetTester t, String name) async {
    t.view.physicalSize = const Size(390, 844);
    await t.pumpAndSettle();
    await looks(t, name);
    t.view.physicalSize = const Size(390, 5000);
    await t.pumpAndSettle();
  }

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  testWidgets('a booking moved and cancelled; the services listed', (t) async {
    final sent = await open(t);
    await looks(t, 'bookings');
    expect(find.text('10:00'), findsOneWidget);
    expect(find.text('11:30'), findsOneWidget);
    expect(find.text('Ngozi'), findsOneWidget);
    expect(find.text('Braids'), findsOneWidget);
    expect(find.textContaining('Accepted · BK-1', findRichText: true), findsOneWidget);
    expect(find.text('Braids · 1 hour 30 min · ₦15,000'), findsOneWidget);
    // The booking opens its sheet: a free time picked by day and time.
    await t.tap(find.bySemanticsLabel(RegExp('^Move or cancel Braids BK-1')));
    await settle(t);
    expect(find.textContaining('Booking BK-1'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Call 0803')), findsWidgets);
    await t.tap(find.bySemanticsLabel('Sat 14 Nov'));
    await settle(t);
    await t.tap(find.text('11:00'));
    await t.pump();
    await sheetLooks(t, 'booking');
    await t.tap(find.text('Move to Sat 14 Nov, 11:00'));
    await settle(t);
    expect(sent.single, 'POST /v1/storefront/bookings/BK-1/move {"starts_at":"2099-11-14T10:00:00Z"}');
    expect(find.text('BK-1 is moved to Sat 14 Nov, 11:00; the customer is told.'), findsOneWidget);
    sent.clear();
    await t.tap(find.bySemanticsLabel(RegExp('^Move or cancel Braids BK-1')));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Cancel booking'));
    await t.pumpAndSettle();
    // Not two Cancels: the one that keeps it says so.
    expect(find.bySemanticsLabel('Keep it'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Cancel the booking'));
    await settle(t);
    expect(sent.single, 'POST /v1/storefront/bookings/BK-1/cancel {}');
  });

  testWidgets('a busy few days of bookings', (t) async {
    Map<String, dynamic> b(String id, String status, String service, String starts, String ends, String name, String phone) => {
      'id': id,
      'kind': 'booking',
      'reference': 'BK-$id',
      'status': status,
      'service_name': service,
      'starts_at': starts,
      'ends_at': ends,
      'customer': {'name': name, 'phone': phone},
    };
    await open(
      t,
      more: [
        b('2', 'received', 'Wash and set', '2099-11-13T13:00:00Z', '2099-11-13T14:00:00Z', 'Halima Bello', '08031234567'),
        b('3', 'paid', 'Braids, long', '2099-11-14T08:00:00Z', '2099-11-14T11:00:00Z', 'Amaka Obi', '•••0912'),
        b('4', 'cancelled', 'Braids', '2099-11-14T12:00:00Z', '2099-11-14T13:30:00Z', 'Tunde Bakare', '08035550000'),
      ],
    );
    expect(find.text('Halima Bello'), findsOneWidget);
    expect(find.text('Wash and set'), findsOneWidget);
    await looks(t, 'bookings-days');
  });

  testWidgets('free times not read: the day and time typed instead', (t) async {
    noTimes = true;
    addTearDown(() => noTimes = false);
    final sent = await open(t);
    await t.tap(find.bySemanticsLabel(RegExp('^Move or cancel Braids BK-1')));
    await settle(t);
    await t.tap(find.text('Type a day and time instead'));
    await t.pumpAndSettle();
    final inModal = find.descendant(of: find.byType(TkFormSheet), matching: find.byType(EditableText));
    await t.enterText(inModal.at(1), '11:00');
    await sheetLooks(t, 'booking-typed');
    await t.enterText(inModal.at(0), '2099-02-30');
    await t.pump();
    expect(find.text('That is not a date.'), findsOneWidget);
    await t.enterText(inModal.at(0), '2020-01-01');
    await t.pump();
    expect(find.text('Choose a date from today.'), findsOneWidget);
    await t.enterText(inModal.at(0), '14 Nov 2099');
    await t.enterText(inModal.at(1), '11:00');
    await t.pump();
    await t.tap(find.descendant(of: find.byType(TkFormSheet), matching: find.bySemanticsLabel('Move')).first);
    await settle(t);
    expect(sent.single, 'POST /v1/storefront/bookings/BK-1/move {"starts_at":"2099-11-14T11:00:00+01:00"}');
    expect(find.text('BK-1 is moved to Sat 14 Nov, 11:00; the customer is told.'), findsOneWidget);
  });

  testWidgets('free times not read: the new date from a date saved on a thing', (t) async {
    noTimes = true;
    addTearDown(() => noTimes = false);
    final stub = SavedStub(
      business: [savedThing('C1', 'business', 'custom', 'van', 'The van', 'LND 123', const {}, kindId: 'K1', values: {'service_due': '2099-11-14'})],
      kinds: [
        savedKind('K1', 'Van', [
          {'key': 'service_due', 'label': 'Service due', 'type': 'date'},
        ]),
      ],
    );
    final sent = await open(t, stub: stub);
    await t.tap(find.bySemanticsLabel(RegExp('^Move or cancel Braids BK-1')));
    await settle(t);
    await t.tap(find.text('Type a day and time instead'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Pick a date from your saved things'));
    await settle(t);
    expect(find.text('@van · Service due · 14 Nov 2099'), findsOneWidget);
    expect(stub.calls, containsAll(['GET /v1/me/saved-kinds', 'GET /v1/saved-kinds']));
    await t.tap(find.text('@van · Service due · 14 Nov 2099'));
    await t.pumpAndSettle();
    final inModal = find.descendant(of: find.byType(TkFormSheet), matching: find.byType(EditableText));
    expect(t.widget<EditableText>(inModal.at(0)).controller.text, '14 Nov 2099');
    await t.enterText(inModal.at(1), '11:00');
    await t.pump();
    await t.tap(find.descendant(of: find.byType(TkFormSheet), matching: find.bySemanticsLabel('Move')).first);
    await settle(t);
    expect(sent.single, 'POST /v1/storefront/bookings/BK-1/move {"starts_at":"2099-11-14T11:00:00+01:00"}');
  });

  testWidgets('the set-up, a sheet each: Tuesday opened, past days off removed, auto-confirm; saved as the API takes them', (t) async {
    final sent = await open(t);
    Map<String, dynamic> last() => (jsonDecode(sent.last.substring(sent.last.indexOf('{'))) as Map<String, dynamic>)['availability'] as Map<String, dynamic>;
    expect(find.text('Monday 09:00 to 17:00'), findsOneWidget, reason: 'the hours in a line');
    expect(find.text('None coming up'), findsOneWidget);
    expect(find.text('30 days'), findsOneWidget);

    // Booking hours: Tuesday opened, at Monday's times.
    await t.tap(find.text('Booking hours'));
    await settle(t);
    await t.tap(find.text('Tuesday'));
    await t.pump();
    await sheetLooks(t, 'bookings-hours');
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(sent, hasLength(1));
    expect(last()['days'], [
      [
        {'open': '09:00', 'close': '17:00'},
      ],
      [
        {'open': '09:00', 'close': '17:00'},
      ],
      [],
      [],
      [],
      [],
      [],
    ]);
    expect(find.text('Saved; your page is updated.'), findsOneWidget);

    // Days off: the past ones removed.
    await t.tap(find.text('Days off'));
    await settle(t);
    await sheetLooks(t, 'bookings-days-off');
    await t.tap(find.text('Remove past days off'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(sent, hasLength(2));
    expect(last().containsKey('off'), isFalse);

    // The soonest: minutes, not hours.
    await t.tap(find.text('Soonest a booking can start'));
    await settle(t);
    await t.enterText(find.byType(EditableText), '45');
    await t.tap(find.text('Minutes'));
    await t.pump();
    await sheetLooks(t, 'bookings-soonest');
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(last()['soonest_minutes'], 45);

    // A day in minutes, grouped as it is typed.
    await t.tap(find.text('Soonest a booking can start'));
    await settle(t);
    await t.enterText(find.byType(EditableText), '1440');
    await t.tap(find.text('Minutes'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(last()['soonest_minutes'], 1440);

    // How far ahead, a step at a time.
    await t.tap(find.text('How far ahead'));
    await settle(t);
    await t.tap(find.bySemanticsLabel(RegExp('^One more')));
    await t.pump();
    await sheetLooks(t, 'bookings-ahead');
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(last()['ahead_days'], 31);

    // Confirm by themselves: saved at once.
    await t.tap(find.bySemanticsLabel('Confirm bookings automatically'));
    await settle(t);
    expect(sent, hasLength(6));
    expect(last()['auto_confirm'], true);
    expect(jsonDecode(sent.last.substring(sent.last.indexOf('{')))['services_table'], 'T1');
  });
}
