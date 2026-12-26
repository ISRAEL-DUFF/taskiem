// The Voice page with recordings as long as people say them, at large
// phone text (the founder's screenshot, 9 December 2026): what each became
// leads, the words heard on one line that fades, the same note said four
// times on one row. The looks guard fails on a line cut with "…".

import 'dart:convert';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart' show Me, MeUser;
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/main.dart' show TaskiemApp;
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_list.dart';
import 'package:taskiem/voice/voice_queue.dart';

import 'looks.dart';
import 'support.dart';

final _now = DateTime(2026, 12, 9, 14, 30);
String _at(int minsAgo) => _now.subtract(Duration(minutes: minsAgo)).toUtc().toIso8601String();
const _ada = {'id': 'u-ada', 'name': 'Ada Obi'};
const _names = 'Remember that product names should be written the way customers call them, like groundnut instead of peanuts and garri instead of cassava flakes';
final _peanuts = {
  'id': 'v1', 'said_at': _at(4), 'state': 'waiting', 'action': 'sales.sell', 'by': _ada,
  'words': 'I sold two cartons of peanuts to Mama Chinedu for eleven thousand five hundred naira, she will pay the balance on Friday',
  'question': 'Record a sale of 2 cartons of peanuts to Mama Chinedu, ₦11,500?',
  'choices': [{'label': 'Yes, record it', 'value': 'yes'}],
  'line': 'Sale: 2 cartons of peanuts, ₦11,500', 'reason': 'Waiting for your tap',
};
final _all = [
  _peanuts,
  for (var i = 0; i < 4; i++) {'id': 'n$i', 'said_at': _at(20 + i * 7), 'state': 'note', 'words': _names, 'by': _ada, 'links': [{'kind': 'product', 'id': 'p1', 'name': 'Groundnut'}]},
  {'id': 'a1', 'said_at': _at(95), 'state': 'answered', 'words': 'How much did we sell yesterday, all together, cash and transfers', 'line': '₦86,500 from 14 sales', 'by': _ada},
  {'id': 's1', 'said_at': _at(180), 'state': 'sent', 'words': 'Tell Bayo the rice will come on Thursday morning and he should keep the store open', 'line': 'Message to Bayo', 'by': _ada},
  {'id': 'r1', 'said_at': _at(240), 'state': 'recorded', 'made_kind': 'money', 'words': 'Bought diesel for the generator, twenty litres, fifteen thousand six hundred', 'line': 'Spent ₦15,600 on diesel', 'by': {'id': 'u-t', 'name': 'Tunde'}},
  {'id': 'r2', 'said_at': _at(60 * 24 + 30), 'state': 'recorded', 'made_kind': 'sale', 'words': 'Sold three bags of rice to Mr Okon', 'line': 'Sale recorded: 3 bags of rice, ₦135,000', 'by': _ada},
];

Future<http.Response> _answer(http.Request req) async {
  final tab = req.url.queryParameters['tab'];
  final list = tab == 'to_sort' ? [_peanuts] : tab == 'notes' ? _all.where((c) => c['state'] == 'note').toList() : _all;
  return http.Response(jsonEncode({'commands': list, 'to_sort': 1}), 200, headers: {'content-type': 'application/json'});
}

void main() {
  setUpAll(loadFonts);
  testWidgets('the same words said on another day keep their own row there', (t) async {
    Map<String, Object> sale(String id, int minsAgo) => {'id': id, 'said_at': _at(minsAgo), 'state': 'recorded', 'made_kind': 'sale', 'words': 'Sold two bags of rice', 'line': 'Sale $id', 'by': _ada};
    final all = [sale('t2', 5), sale('t1', 30), sale('y1', 60 * 24)];
    final a = Auth(
      transport: Transport(
        base: 'http://localhost',
        token: 'fixture',
        client: MockClient((_) async => http.Response(jsonEncode({'commands': all, 'to_sort': 0}), 200, headers: {'content-type': 'application/json'})),
      ),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    )..state = AuthState.signedIn;
    a.me = const Me(authMethod: 'password', permissions: [], user: MeUser(id: 'u-ada', name: 'Ada Obi'));
    final q = VoiceQueue(a);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceListPage(queue: q, tab: VoiceTab.all, now: () => _now)));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Said 2 times'), findsOneWidget, reason: 'today’s two');
    expect(find.text('Sale y1'), findsOneWidget, reason: 'yesterday’s, to open and undo');
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  testWidgets('voice, as said: long words at large text, nothing cut, repeats on one row', (t) async {
    t.view.physicalSize = const Size(390 * 2, 844 * 2);
    t.view.devicePixelRatio = 2;
    t.platformDispatcher.textScaleFactorTestValue = 1.3;
    addTearDown(t.view.reset);
    addTearDown(t.platformDispatcher.clearAllTestValues);
    final a = Auth(
      transport: Transport(base: 'http://localhost', token: 'fixture', client: MockClient(_answer)),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    )..state = AuthState.signedIn;
    a.me = const Me(authMethod: 'password', permissions: [], user: MeUser(id: 'u-ada', name: 'Ada Obi'));
    final q = VoiceQueue(a);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceListPage(queue: q, tab: VoiceTab.all, now: () => _now)));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Needs your tap'), findsOneWidget);
    expect(find.text('Sale: 2 cartons of peanuts, ₦11,500'), findsOneWidget, reason: 'what it became leads');
    expect(find.text('Confirm'), findsOneWidget, reason: 'what its tap does');
    expect(find.text('Groundnut'), findsOneWidget, reason: 'the same note said 4 times is one row');
    expect(find.text('Said 4 times'), findsOneWidget);
    expect(find.text('Ada Obi'), findsNothing, reason: 'her own name is not repeated');
    expect(find.text('Tunde'), findsOneWidget, reason: 'someone else\'s is');
    await looks(t, 'voice-as-said');
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });
}
