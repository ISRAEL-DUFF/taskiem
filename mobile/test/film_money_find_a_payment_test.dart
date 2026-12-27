// Money and stock, Episode 4: find a payment (money-find-a-payment). Ada's
// Wallet tab, Recent transactions, See all transactions; Filters (Money in,
// Matched, Apply) narrow the run to Chidi's INV-0014 payment; its page says
// the amount and status, what it paid for and what happened, with Copy
// reference and Share receipt; Export (period and format) is opened and
// stopped before the phone's share sheet. Set-up from
// transactions_page_test.dart and film_gadgets_know_your_numbers_test.dart.
// Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films flutter test test/film_money_find_a_payment_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/money-find-a-payment --out x.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/transactions_page.dart';
import 'package:taskiem/chat/wallet_page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_money_b4_world.dart';
import 'support.dart';

// Wednesday 16 December 2026, 12:00 in Lagos.
final _now = DateTime.utc(2026, 12, 16, 11);

Map<String, dynamic> _row(String id, {required String kind, required String direction, required int amount, String? channel, String? reference, required String when, String? description, String? vendor, String? towards, bool toMatch = false, int? fee}) => {
  'id': id,
  'movement': id,
  'kind': kind,
  'direction': direction,
  'amount_kobo': amount,
  'fee_kobo': ?fee,
  'status': 'settled',
  'channel': ?channel,
  'reference': ?reference,
  'when': when,
  'description': ?description,
  'vendor': ?vendor,
  'towards': ?towards,
  'to_match': toMatch,
  'statuses': 1,
};

final _entries = [
  _row('E2', kind: 'payment', direction: 'in', amount: 1200000, channel: 'iswallet/taskiem', reference: 'P-8852', when: '2026-12-16T10:20:00Z', toMatch: true),
  _row('E1', kind: 'payment', direction: 'in', amount: 3750000, fee: 56250, channel: 'iswallet/taskiem', reference: 'P-8841', when: '2026-12-16T09:40:00Z', towards: 'invoice INV-0014'),
  _row('E3', kind: 'cash', direction: 'in', amount: 8600000, channel: 'cash', reference: 'Counter sales', when: '2026-12-16T09:00:00Z', description: 'Counter sales'),
  _row('E4', kind: 'expense', direction: 'out', amount: 1200000, channel: 'cash', reference: 'x', when: '2026-12-15T15:00:00Z', description: 'Diesel', vendor: 'Total'),
  _row('E5', kind: 'expense', direction: 'out', amount: 4500000, channel: 'cash', reference: 'y', when: '2026-12-14T11:00:00Z', description: 'Gas refill', vendor: 'Musa Gas'),
  _row('E6', kind: 'payment', direction: 'in', amount: 6500000, channel: 'iswallet/taskiem', reference: 'P-8790', when: '2026-12-13T14:00:00Z', towards: 'invoice INV-0012'),
];

const _totals = {
  'count': 6,
  'in_settled_kobo': 20050000,
  'in_pending_kobo': 0,
  'out_settled_kobo': 5700000,
  'out_pending_kobo': 0,
  'fees_kobo': 56250,
  'other_currencies': 0,
};

final _detail = {
  'revealed': false,
  'payer': 'C•••',
  'payer_account': '••6789',
  'entry': {
    ..._entries[1],
    'recorded_at': '2026-12-16T09:40:02Z',
    'source': 'event',
    'history': [
      {'status': 'pending', 'kind': 'payment', 'amount_kobo': 3750000, 'at': '2026-12-16T09:40:02Z', 'source': 'event'},
      {'status': 'settled', 'kind': 'payment', 'amount_kobo': 3750000, 'at': '2026-12-16T09:41:00Z', 'source': 'event'},
    ],
    'counts': [
      {'what': 'invoice', 'id': 'I14', 'number': 'INV-0014', 'amount_kobo': 3750000},
    ],
  },
};

Map<String, Object?> _summary(String from, String to) => {
  'from': from,
  'to': to,
  'in_settled_kobo': 20050000,
  'in_pending_kobo': 0,
  'out_settled_kobo': 5700000,
  'out_pending_kobo': 0,
  'fees_kobo': 56250,
  'channels': <Object>[],
  'invoices_paid': 2,
  'invoices_paid_kobo': 10250000,
  'leaks_opened': 0,
  'leaks_opened_kobo': 0,
  'leaks_open': 0,
  'leaks_open_kobo': 0,
  'recovered_kobo': 0,
  'unit': 'day',
  'buckets': <Object>[],
};

void main() {
  setUpAll(loadFonts);

  testWidgets('film: money find a payment', (t) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final g = Fixture('chats');
    final lists = <String>[];
    final auth = g.auth(
      also: (req) async {
        if (req.method != 'GET') return null;
        final q = req.url.queryParameters;
        final p = req.url.path;
        if (p == '/v1/money/entries') {
          lists.add(req.url.query);
          final rows = [
            for (final r in _entries)
              if ((q['direction'] == null || r['direction'] == q['direction']) &&
                  (q['matched'] != 'yes' || r['towards'] != null) &&
                  (q['q'] == null || r.toString().toLowerCase().contains(q['q']!.toLowerCase())))
                r,
          ];
          var inK = 0, outK = 0;
          for (final r in rows) {
            if (r['direction'] == 'in') {
              inK += r['amount_kobo'] as int;
            } else {
              outK += r['amount_kobo'] as int;
            }
          }
          final totals = {..._totals, 'count': rows.length, 'in_settled_kobo': inK, 'out_settled_kobo': outK};
          return okJson({'entries': rows, 'totals': totals, 'channels': ['cash', 'iswallet/taskiem']});
        }
        if (p.startsWith('/v1/money/entries/')) return okJson(_detail);
        return switch (p) {
          '/v1/links' => okJson({'links': <Object>[], 'sent': <Object>[]}),
          '/v1/settings/receive-money' => okJson({
            'available': true,
            'plan': true,
            'on': true,
            'default_owner_type': 'client_end_business',
            'two_approvers_above_kobo': 0,
            'account': {'account_number': '9900000002', 'bank_name': 'Wema Bank', 'account_name': "Ada's Kitchen"},
          }),
          '/v1/receive-money/balance' => okJson({'available_kobo': 312500000, 'ledger_kobo': 312500000, 'currency': 'NGN', 'at': '2026-12-16T10:58:00Z'}),
          '/v1/saved/provider' => okJson({'owner': true, 'wallet': {'available': true, 'plan': true}, 'providers': <Object>[]}),
          '/v1/money/summary' => okJson(_summary(q['from'] ?? '', q['to'] ?? '')),
          '/v1/money/spending' => okJson({'labels': <Object>[], 'unlabelled_kobo': 0, 'total_kobo': 0}),
          '/v1/money/unmatched' => okJson({'payments': <Object>[]}),
          '/v1/money/leaks' => okJson({'leaks': <Object>[], 'totals': {'open': 0, 'open_kobo': 0, 'recovered_kobo': 0}}),
          _ => null,
        };
      },
    );
    final me = Map<String, dynamic>.from(g.json('/v1/me'));
    me['tenant_name'] = "Ada's Kitchen";
    me['user'] = {...(me['user'] as Map<String, dynamic>), 'name': 'Ada Obi', 'email': 'ada@adaskitchen.example'};
    auth.me = Me.fromJson(me);
    final chats = ChatsData(auth, now: () => g.at);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: HomeTabs(
          count: () => 0,
          tabs: [
            (label: 'Chats', icon: 'b-chat', build: (_) => ChatsScreen(data: chats)),
            (label: 'Wallet', icon: 'b-bank', build: (_) => WalletPage(auth: auth, now: () => _now, tab: true)),
          ],
        ),
      ),
    );
    await loadAll(t);

    final film = Film.start(t, 'money-find-a-payment');
    film.say('Find one payment among many. Start on the Wallet tab.', who: "Ada · Ada's Kitchen");
    await film.hold(2.8);
    await film.tap(find.bySemanticsLabel('Wallet'), then: 1.0);
    await loadAll(t);
    await film.hold(1.2);

    film.say('Under Recent transactions, tap See all transactions.');
    await t.ensureVisible(find.bySemanticsLabel('See all transactions'));
    await t.pump();
    await film.hold(1.0);
    await film.tap(find.bySemanticsLabel('See all transactions'), then: 0.8);
    await loadAll(t);
    expect(find.bySemanticsLabel('Filters, 1 on'), findsOneWidget);
    await film.hold(1.6);

    film.say('Every payment through the Taskiem wallet, newest first, each with its status.');
    await film.hold(3.2);

    film.say('Tap Filters to narrow the list.');
    await film.tap(find.bySemanticsLabel('Filters, 1 on'), then: 0.6);
    await loadAll(t);
    await film.hold(1.2);

    Finder inSheet(String label) => find.descendant(of: find.byType(TxFilterSheet), matching: find.bySemanticsLabel(label));
    film.say('Choose Money in, then Matched, since this one paid an invoice.');
    await film.tap(inSheet('Money in'), then: 0.8);
    await film.drag(find.descendant(of: find.byType(TxFilterSheet), matching: find.byType(Scrollable)), const Offset(0, -420), seconds: 0.7);
    await film.hold(0.4);
    await film.tap(inSheet('Matched'), then: 1.0);
    await film.hold(0.8);

    film.say('Tap Show transactions. Only matched money in is left.');
    await t.ensureVisible(find.textContaining(RegExp(r'^Show .*transactions?$')));
    await t.pump();
    await film.tap(find.textContaining(RegExp(r'^Show .*transactions?$')), then: 0.5);
    await loadAll(t);
    expect(lists.last, contains('direction=in'));
    expect(find.textContaining('INV-0014'), findsWidgets);
    await film.hold(2.8);

    film.say('Export makes a PDF or CSV of exactly what the list shows.');
    await film.tap(find.bySemanticsLabel('Export these transactions'), then: 0.6);
    await loadAll(t);
    expect(find.text('Only what the filters show'), findsOneWidget);
    await film.hold(3.4);
    await film.tap(find.bySemanticsLabel('Close'), then: 0.6);
    await loadAll(t);
    await film.hold(0.6);

    film.say("Tap Chidi's payment for INV-0014 to open it.");
    await film.tap(find.textContaining('INV-0014').first, then: 0.6);
    await loadAll(t);
    expect(find.text('Copy reference'), findsOneWidget);
    await film.hold(2.4);

    film.say('Its page shows the amount, status and what it paid for.');
    await film.hold(3.0);

    film.say('Scroll down to read what happened to this payment.');
    await film.drag(find.byType(Scrollable).first, const Offset(0, -420), seconds: 0.8);
    await film.hold(2.6);

    film.say('Tap Copy reference. Share receipt sits beside it.');
    await film.tap(find.text('Copy reference'), then: 0.5);
    await film.hold(2.6);
    await film.finish();
  }, skip: !filming);
}
