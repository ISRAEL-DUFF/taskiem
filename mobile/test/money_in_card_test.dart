// Money in, in the Taskiem chat (money_in_card.dart; web
// ChatMoneyInCard.tsx): the money_in card (asking, fitting no invoice,
// matched by itself) and its answers; the matched message with Undo; the
// two likely invoices "May be for" on the unmatched payment's card; the
// morning card's Money in yesterday and To match; and the setting. Pictured
// light and dark.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show ChatAlert, GetChatBriefingResponse, Me, TaskiemMessage;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/alerts.dart' show AlertCards, BriefingCard;
import 'package:taskiem/chat/money_in_card.dart';
import 'package:taskiem/chat/money_in_settings.dart' show MoneyInSettingsPage;
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart' show loadFonts;

const _json = {'content-type': 'application/json; charset=utf-8'};

class _Api {
  final calls = <http.Request>[];
  final routes = <String, Object? Function(http.Request r)>{};

  List<Map<String, dynamic>> sent(String method, String path) => [
    for (final c in calls.where((c) => c.method == method && c.url.path == path))
      c.body.isEmpty ? <String, dynamic>{} : jsonDecode(c.body) as Map<String, dynamic>,
  ];

  Auth auth({List<String> permissions = const ['invoice.read', 'invoice.manage'], List<String> roles = const ['owner']}) {
    final a = Auth(
      transport: Transport(
        base: 'http://localhost',
        token: 'tok',
        client: MockClient((req) async {
          calls.add(req);
          final f = routes['${req.method} ${req.url.path}'];
          if (f == null) return http.Response(jsonEncode({'error': 'not here'}), 404, headers: _json);
          final out = f(req);
          if (out is http.Response) return out;
          return http.Response(jsonEncode(out ?? {}), 200, headers: _json);
        }),
      ),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': 't1',
      'tenant_name': 'Ada Kitchen',
      'personal': false,
      'roles': roles,
      'permissions': permissions,
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@adakitchen.test', 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

void phone(WidgetTester t, [double tall = 900]) {
  t.view.physicalSize = Size(360, tall);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

/// Thursday 10 December 2026, 10:30 in Lagos.
final _now = DateTime.utc(2026, 12, 10, 9, 30);

const _ask = {
  'entry_id': 'e-1',
  'amount_kobo': 8500000,
  'from': 'A•••',
  'into': 'Paystack (main)',
  'at': '2026-12-10T09:42:00Z',
  'state': 'ask',
  'suggestion': {'id': 's-1', 'kind': 'invoice', 'number': 'INV-0002', 'customer': 'L•••', 'due_kobo': 8500000},
};
const _none = {'entry_id': 'e-2', 'amount_kobo': 1250000, 'from': 'K•••', 'into': 'Paystack (main)', 'at': '2026-12-10T09:44:00Z', 'state': 'none'};
const _auto = {
  'entry_id': 'e-3',
  'amount_kobo': 25000000,
  'into': 'GTBank (current)',
  'at': '2026-12-09T15:10:00Z',
  'state': 'auto',
  'number': 'INV-0005',
  'done': 'Matched by itself to INV-0005.',
};

Map<String, dynamic> _msg(String id, String kind, Object text, [String at = '2026-12-10T09:45:00Z']) => {
  'id': id,
  'channel': 'web',
  'inbound': false,
  'kind': kind,
  'text': text is String ? text : jsonEncode(text),
  'created_at': at,
};

const _matched = {
  'entry_id': 'e-1',
  'amount_kobo': 8500000,
  'kind': 'invoice',
  'number': 'INV-0002',
  'invoice_id': 'i-2',
  'payment_id': 'p-1',
  'words': 'Matched to INV-0002. It is now paid.',
  'state': 'matched',
};

Widget _cards(Auth auth, {ValueChanged<List<TaskiemMessage>>? onSaid}) => TkPageScreen(
  title: 'Taskiem',
  children: [
    MoneyInChatCard(auth: auth, id: 'c-1', card: MoneyInData.parse(jsonEncode(_ask))!, now: () => _now, onSaid: onSaid),
    MoneyInChatCard(auth: auth, id: 'c-2', card: MoneyInData.parse(jsonEncode(_none))!, now: () => _now, onSaid: onSaid),
    MoneyInChatCard(auth: auth, id: 'c-3', card: MoneyInData.parse(jsonEncode(_auto))!, now: () => _now, onSaid: onSaid),
  ],
);

void main() {
  setUpAll(loadFonts);

  test('reads the cards and says them as the web does', () {
    final c = MoneyInData.parse(jsonEncode(_ask))!;
    expect(moneyInTitle(c), '₦85,000 came in');
    expect(moneyInLine(c, _now), 'From A••• · into Paystack (main) · 10:42');
    expect(moneyInQuestion(c.suggestion!), 'Is this for INV-0002, ₦85,000 due from L•••?');
    expect(moneyInLine(MoneyInData.parse(jsonEncode(_none))!, _now), 'From K••• · into Paystack (main) · 10:44 · fits no invoice');
    expect(moneyInLine(MoneyInData.parse(jsonEncode(_auto))!, _now), 'into GTBank (current) · Yesterday, 16:10');
    expect(MoneyInData.parse('nope'), isNull);
    expect(MatchedData.parse(jsonEncode(_matched))!.words, 'Matched to INV-0002. It is now paid.');
    expect(suggestionName('order', 'AK-7QX'), 'order AK-7QX');
    final near = nearestOptions([
      {'kind': 'invoice', 'number': 'A', 'due_kobo': 9000000},
      {'kind': 'invoice', 'number': 'B', 'due_kobo': 3000000},
      {'kind': 'invoice', 'number': 'C', 'due_kobo': 3250000},
    ], 3000000, 2);
    expect([for (final x in near) x['number']], ['B', 'C']);
    expect(showMatchedWords(5000000), 'Show money that matched by itself from ₦50,000');
    expect(showMatchedWords(0), 'Show all money that matched by itself');
    expect(matchBody('e', {'kind': 'order', 'number': 'AK'}), {'entry': 'e', 'order': 'AK'});
    expect(matchBody('e', {'kind': 'invoice', 'number': 'INV-1'}), {'entry': 'e', 'invoice': 'INV-1'});
    final a = MatchAnswer.of({'code': 'needs_approval'});
    expect(a.held, isTrue);
    // Many at once: one card counts the rest.
    final more = MoneyInData.parse(
      jsonEncode({'entry_id': '00000000-0000-0000-0000-000000000000', 'amount_kobo': 2100000, 'from': '', 'into': '', 'at': '2026-12-10T09:44:00Z', 'state': 'more', 'more': 3}),
    )!;
    expect(moneyInTitle(more), '3 more payments came in');
    expect(moneyInLine(more, _now), '₦21,000 in all · the last at 10:44');
  });

  testWidgets('A held answer keeps the card held when the chat draws it again', (t) async {
    phone(t);
    final api = _Api();
    final held = {..._ask, 'state': 'held', 'done': 'Sent for a second person to approve.', 'held_request': 'r-1'};
    api.routes['POST /v1/taskiem-chat/money-match'] = (_) => http.Response(
      jsonEncode({'code': 'needs_approval', 'error': 'Waits for a second person', 'cards': [_msg('c-1', 'money_in', held)]}),
      202,
      headers: _json,
    );
    final auth = api.auth();
    Widget page(MoneyInData c) => TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(title: 'Taskiem', children: [MoneyInChatCard(auth: auth, id: 'c-1', card: c, now: () => _now)]),
    );
    await t.pumpWidget(page(MoneyInData.parse(jsonEncode(_ask))!));
    await settle(t);
    await t.tap(find.text('Yes, INV-0002'));
    await settle(t);
    expect(find.text('Sent for a second person to approve.'), findsOneWidget);
    // The chat reads the same kept card again: a new object, the same words.
    await t.pumpWidget(page(MoneyInData.parse(jsonEncode(_ask))!));
    await settle(t);
    expect(find.text('Yes, INV-0002'), findsNothing);
  });

  testWidgets('The money-in cards: Yes matches, Later waits; answered, no buttons', (t) async {
    phone(t);
    final api = _Api();
    api.routes['POST /v1/taskiem-chat/money-match'] = (_) => {
      'messages': [_msg('m-9', 'matched', _matched)],
      'cards': [_msg('c-1', 'money_in', {..._ask, 'state': 'matched', 'number': 'INV-0002', 'done': 'Matched to INV-0002.'})],
    };
    api.routes['POST /v1/taskiem-chat/money-in/c-2/answer'] = (_) => {
      'cards': [_msg('c-2', 'money_in', {..._none, 'state': 'later', 'done': 'Left for later. It waits in To match.'})],
    };
    final said = <String>[];
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _cards(api.auth(), onSaid: (l) => said.addAll(l.map((m) => m.id)))));
    await settle(t);
    // The slip's figure, and the invoice asked about joined to it.
    expect(find.bySemanticsLabel('₦85,000 came in'), findsOneWidget);
    expect(find.text('₦85,000'), findsNWidgets(2));
    expect(find.text('Came in at 10:42'), findsOneWidget);
    expect(find.text('From A••• · into Paystack (main)'), findsOneWidget);
    expect(find.bySemanticsLabel('Is this for INV-0002, ₦85,000 due from L•••?'), findsOneWidget);
    expect(find.text('Due from L•••'), findsOneWidget);
    expect(find.text('It fits no invoice'), findsOneWidget);
    expect(find.text('Yes, INV-0002'), findsOneWidget);
    expect(find.text('Which is it for?'), findsOneWidget);
    expect(find.text('INV-0005  Matched by itself'), findsOneWidget);
    await looks(t, 'chat-money-in-cards');

    await t.tap(find.text('Yes, INV-0002'));
    await settle(t);
    expect(api.sent('POST', '/v1/taskiem-chat/money-match').single, {'entry': 'e-1', 'suggestion': 's-1'});
    expect(find.text('INV-0002  Matched'), findsOneWidget);
    expect(find.text('Yes, INV-0002'), findsNothing);
    expect(said, ['c-1', 'm-9']);

    await t.tap(find.text('Later'));
    await settle(t);
    expect(api.sent('POST', '/v1/taskiem-chat/money-in/c-2/answer').single, {'answer': 'later'});
    expect(find.text('Left for later. It waits in To match.'), findsOneWidget);
    expect(find.text('Which is it for?'), findsNothing);
    await looks(t, 'chat-money-in-answered');
  });

  testWidgets('No declines; "Which is it for?" opens the picker and matches', (t) async {
    phone(t);
    final api = _Api();
    api.routes['POST /v1/taskiem-chat/money-in/c-1/answer'] = (_) => {
      'cards': [_msg('c-1', 'money_in', {..._ask, 'state': 'declined', 'done': 'Not for INV-0002. It waits in To match.'})],
    };
    api.routes['GET /v1/chat-alerts/match-options'] = (_) => {
      'options': [
        {'kind': 'invoice', 'number': 'INV-0007', 'customer': 'K•••', 'due_kobo': 1250000},
      ],
    };
    api.routes['POST /v1/taskiem-chat/money-match'] = (_) => {
      'messages': [_msg('m-9', 'matched', {..._matched, 'entry_id': 'e-2', 'number': 'INV-0007'})],
      'cards': [_msg('c-2', 'money_in', {..._none, 'state': 'matched', 'done': 'Matched to INV-0007.'})],
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _cards(api.auth())));
    await settle(t);
    await t.tap(find.text('No'));
    await settle(t);
    expect(api.sent('POST', '/v1/taskiem-chat/money-in/c-1/answer').single, {'answer': 'no'});
    expect(find.text('Not for INV-0002. It waits in To match.'), findsOneWidget);

    await t.tap(find.text('Which is it for?'));
    await settle(t);
    expect(find.text('The same amount'), findsOneWidget);
    await t.tap(find.text('INV-0007'));
    await settle(t);
    expect(api.sent('POST', '/v1/taskiem-chat/money-match').single, {'entry': 'e-2', 'invoice': 'INV-0007'});
    await t.pump(const Duration(seconds: 3));
    await settle(t);
    expect(find.text('Matched to INV-0007.'), findsOneWidget);
  });

  testWidgets('To one who cannot match money: the cards, no buttons', (t) async {
    phone(t);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _cards(_Api().auth(permissions: ['invoice.read']))));
    await settle(t);
    expect(find.bySemanticsLabel('₦85,000 came in'), findsOneWidget);
    expect(find.text('No'), findsNothing);
    expect(find.text('Later'), findsNothing);
  });

  testWidgets('The matched message: Undo, then it says so', (t) async {
    phone(t, 400);
    final api = _Api();
    api.routes['POST /v1/taskiem-chat/matched/m-9/undo'] = (_) => {
      'card': _msg('m-9', 'matched', {..._matched, 'state': 'undone', 'words': 'Match undone. The ₦85,000 is to match again.'}),
      'cards': [_msg('c-1', 'money_in', {..._ask, 'state': 'undone', 'done': 'Match undone. It is to match again.'})],
    };
    final m = TaskiemMessage.fromJson(_msg('m-9', 'matched', _matched));
    final said = <String>[];
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(title: 'Taskiem', children: [MatchedMessage(auth: api.auth(), m: m, card: MatchedData.parse(m.text)!, onSaid: (l) => said.addAll(l.map((x) => x.id)))]),
    ));
    await settle(t);
    expect(find.text('INV-0002  It is now paid'), findsOneWidget);
    expect(find.text('₦85,000'), findsOneWidget);
    await looks(t, 'chat-matched-message');
    await t.tap(find.text('Undo'));
    await settle(t);
    expect(api.sent('POST', '/v1/taskiem-chat/matched/m-9/undo'), hasLength(1));
    expect(find.text('Match undone. The ₦85,000 is to match again.'), findsOneWidget);
    expect(find.text('Match undone'), findsOneWidget);
    expect(find.text('Undo'), findsNothing);
    expect(said, ['m-9', 'c-1']);
    await t.pump(const Duration(seconds: 4));
    await settle(t);
    await looks(t, 'chat-matched-undone');
  });

  testWidgets('The matched message right under its own card: no second slip', (t) async {
    phone(t, 400);
    final m = TaskiemMessage.fromJson(_msg('m-9', 'matched', _matched));
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(title: 'Taskiem', children: [MatchedMessage(auth: _Api().auth(), m: m, card: MatchedData.parse(m.text)!, under: true)]),
    ));
    await settle(t);
    expect(find.text('INV-0002  It is now paid'), findsOneWidget);
    expect(find.text('₦85,000'), findsNothing);
    expect(find.text('Undo'), findsOneWidget);
  });

  testWidgets('The unmatched payment’s card: the two nearest, each with Match', (t) async {
    phone(t, 700);
    final api = _Api();
    api.routes['GET /v1/chat-alerts/match-options'] = (_) => {
      'options': [
        {'kind': 'invoice', 'number': 'INV-0007', 'customer': 'K•••', 'due_kobo': 3250000},
        {'kind': 'invoice', 'number': 'INV-0003', 'customer': 'M•••', 'due_kobo': 9000000},
        {'kind': 'invoice', 'number': 'INV-0001', 'customer': 'L•••', 'due_kobo': 3000000},
      ],
    };
    api.routes['POST /v1/taskiem-chat/money-match'] = (_) => {
      'messages': [_msg('m-9', 'matched', {..._matched, 'entry_id': 'e-9', 'number': 'INV-0001', 'words': 'Matched to INV-0001. It is now paid.'})],
      'cards': <Object>[],
    };
    final alert = ChatAlert.fromJson({
      'key': 'unmatched:e-9',
      'kind': 'unmatched',
      'at': '2026-12-09T22:00:00Z',
      'id': 'e-9',
      'reference': 'FT2611100042',
      'amount_kobo': 3000000,
      'title': 'A payment of ₦30,000 is not matched yet',
      'line': 'Reference FT2611100042 · 9 Dec, 23:00',
      'not_for_invoice': 'The payment of ₦30,000 (FT2611100042) is not for an invoice',
    });
    final said = <String>[];
    var changed = 0;
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(
        title: 'Taskiem',
        children: [
          AlertCards(
            alerts: [alert],
            auth: api.auth(),
            now: _now,
            onChanged: () => changed++,
            onReply: (_, _) {},
            onSaid: (l) => said.addAll(l.map((x) => x.id)),
          ),
        ],
      ),
    ));
    await settle(t);
    expect(find.text('Not matched yet'), findsOneWidget);
    expect(find.text('₦30,000'), findsOneWidget);
    expect(find.text('Reference FT2611100042 · 9 Dec, 23:00'), findsOneWidget);
    expect(find.text('May be for one of these. Tap to match'), findsOneWidget);
    expect(find.text('INV-0001'), findsOneWidget);
    expect(find.text('INV-0007'), findsOneWidget);
    expect(find.text('INV-0003'), findsNothing);
    expect(find.text('Same amount'), findsOneWidget);
    expect(find.text('Another invoice'), findsOneWidget);
    expect(find.text('Not for an invoice'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Match to ')), findsNWidgets(2));
    await looks(t, 'chat-alert-may-be-for');
    await t.tap(find.bySemanticsLabel(RegExp('^Match to invoice INV-0001|^Match to INV-0001')));
    await settle(t);
    expect(api.sent('POST', '/v1/taskiem-chat/money-match').single, {'entry': 'e-9', 'invoice': 'INV-0001'});
    expect(said, ['m-9']);
    expect(changed, 1);
    expect(find.text('May be for one of these. Tap to match'), findsNothing);
  });

  testWidgets('The morning card: Money in yesterday and To match', (t) async {
    phone(t, 600);
    final tiles = <String>[];
    final b = GetChatBriefingResponse.fromJson({
      'ready': true,
      'put_off': false,
      'key': 'briefing:2026-12-10',
      'day': '2026-12-10',
      'part': 'morning',
      'now': '10:30',
      'money_in_yesterday_kobo': 48600000,
      'to_match': 2,
      'owed_kobo': 6850000,
    });
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkPageScreen(title: 'Taskiem', children: [BriefingCard(briefing: b, auth: _Api().auth(), onTile: tiles.add)]),
    ));
    await settle(t);
    expect(find.text('Money in yesterday'), findsOneWidget);
    expect(find.text('₦486,000'), findsOneWidget);
    expect(find.text('To match'), findsOneWidget);
    await looks(t, 'chat-briefing-money-in');
    await t.tap(find.text('To match'));
    await t.tap(find.text('Money in yesterday'));
    expect(tiles, ['to_match', 'money_in']);
  });

  testWidgets('The setting: from ₦50,000, changed by an owner', (t) async {
    phone(t, 1200);
    final api = _Api();
    var from = 5000000;
    api.routes['GET /v1/money/settings'] = (_) => {'recognise': true, 'show_matched_from_kobo': from};
    api.routes['PUT /v1/money/settings'] = (r) {
      from = (jsonDecode(r.body) as Map)['show_matched_from_kobo'] as int;
      return {'recognise': true, 'show_matched_from_kobo': from};
    };
    api.routes['GET /v1/money/own-accounts'] = (_) => {'accounts': <Object>[]};
    api.routes['GET /v1/money/in-rules'] = (_) => {'rules': <Object>[]};
    api.routes['GET /v1/money/words'] = (_) => {'words': <Object>[]};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: MoneyInSettingsPage(auth: api.auth())));
    await settle(t);
    expect(find.text('Matched by itself'), findsOneWidget);
    expect(find.text('Shows from ₦50,000'), findsOneWidget);
    await t.tap(find.text('Matched by itself'));
    await settle(t);
    expect(find.text('Show money that matched by itself from'), findsOneWidget);
    expect(find.text('Money that needs your answer always shows'), findsOneWidget);
    await looks(t, 'money-in-show-from');
    // One of the amounts offered, then one typed.
    await t.tap(find.bySemanticsLabel('Any amount'));
    await t.pump();
    expect(t.widget<EditableText>(find.byType(EditableText)).controller.text, '0');
    await t.enterText(find.byType(EditableText), '100,000');
    await t.tap(find.text('Save'));
    await settle(t);
    expect(api.sent('PUT', '/v1/money/settings').single, {'show_matched_from_kobo': 10000000});
    expect(find.text('Shows from ₦100,000'), findsOneWidget);
    expect(find.text('Show money that matched by itself from ₦100,000'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
  });
}
