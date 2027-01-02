// A tool's answer drawn in the two chats (docs/spec/workflow-app-screens.md,
// S4): in Taskiem's chat, the business's own; in a person's chat with a
// business, its tools for customers. Where something is, its people, how
// far it is, a home of figures, a photo, a list with its money, words; the
// buttons that open a tool, call, or open a page; and the longer answer.

import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:image/image.dart' as img;
import 'package:taskiem/api/api.g.dart' show Me, ToolAnswer;
import 'package:taskiem/app/links.dart' as links;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/made_tools.dart';
import 'package:taskiem/chat/my_chat.dart';
import 'package:taskiem/chat/my_chat_their_tools.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'my_chats_test.dart' show Api, chat, conversation;
import 'support.dart';

typedef J = Map<String, dynamic>;

/// A made picture: cloth, two navy blues and a thread.
Uint8List _cloth() {
  final m = img.Image(width: 480, height: 240);
  for (final p in m) {
    final gold = (p.x + p.y) % 60 < 3, dark = (p.x ~/ 24 + p.y ~/ 24).isEven;
    gold ? p.setRgb(201, 162, 84) : (dark ? p.setRgb(24, 38, 78) : p.setRgb(31, 50, 98));
  }
  return img.encodePng(m);
}

List<J> _lines(Map<String, String> m) => [for (final e in m.entries) {'label': e.key, 'value': e.value}];
J _tool(String label, String icon) => {'label': label, 'tool': 'x', 'icon': icon, 'token': 't-$label'};
const _steps = [
  {'title': 'Measured', 'sub': '12 December', 'state': 'done'},
  {'title': 'Cutting', 'sub': 'With Musa', 'state': 'now'},
  {'title': 'First fitting', 'state': 'next'},
  {'title': 'Ready to collect', 'state': 'next'},
];
J _person(String name, String state, String word, {bool turn = false}) => {'name': name, 'state': state, 'word': word, 'turn': turn};
final _photo = {'words': 'A navy blue agbada', 'token': '0.a1b2'};

final _full = {
  'title': 'Agbada, navy blue',
  'sub': 'A-1024 · Tunde Bello',
  'sections': [
    {'status': 'completed', 'type': 'steps', 'title': 'Where it is', 'steps': _steps},
    {
      'status': 'completed', 'type': 'list', 'title': 'Payments',
      'rows': [
        {'title': '3 December', 'sub': 'By transfer', 'value': '₦20,000', 'actions': [_tool('Receipt', 'receipt')]},
        {'title': '12 December', 'value': '₦15,000'},
      ],
    },
    {'status': 'completed', 'type': 'progress', 'title': 'Paid so far', 'progress': {'value': '₦35,000', 'target': '₦45,000', 'percent': 78}},
    {'status': 'completed', 'type': 'text', 'text': 'Bring your shoes to the fitting, so the length is right.'},
  ],
};

/// What each tool answered, by its name.
final _answers = <String, J>{
  'Where an order is': {
    'status': 'completed', 'type': 'steps', 'title': 'Agbada, navy blue', 'steps': _steps, 'full': _full,
    'buttons': [{'label': 'Call Tunde', 'call': '+2348031234567'}, _tool('Move it on', 'truck')],
  },
  'This week’s ajo': {
    'status': 'completed', 'type': 'people', 'title': 'Week 6 of 12', 'state': {'text': 'Open', 'tone': 'good'},
    'people': [
      _person('Ada Obi', 'done', 'Paid'), _person('Chidi Okafor', 'done', 'Paid', turn: true), _person('Emeka Nwosu', 'waiting', 'Not yet'), _person('Funmi Ade', 'late', 'Owing'), _person('Bola Ade', 'no', 'Left'),
    ],
    'lines': _lines({'Collects this week': 'Chidi Okafor', 'In so far': '₦80,000 of ₦120,000'}),
    'buttons': [_tool('Remind them', 'bell')],
  },
  'My day': {
    'status': 'completed', 'type': 'home', 'title': 'My day', 'text': 'Good morning, Ada. Here is how today is going.',
    'tiles': [
      {'label': 'Sold today', 'value': '₦184,500'}, {'label': 'To deliver', 'value': '6', 'sub': '2 are late'}, {'label': 'Owed to us', 'value': '₦96,000'}, {'label': 'Running low', 'value': '4', 'sub': 'items'},
    ],
    'buttons': [_tool('Log a sale', 'money'), _tool('Deliveries', 'truck'), _tool('Debtors', 'people'), _tool('Stock', 'box')],
  },
  'December target': {
    'status': 'completed', 'type': 'progress', 'title': 'Sales this month', 'progress': {'value': '₦1,240,000', 'target': '₦2,000,000', 'percent': 62},
    'lines': _lines({'Days left': '12', 'Selling most': 'Senator wear'}),
  },
  'Find a style': {
    'status': 'completed', 'type': 'card', 'title': 'Navy blue agbada', 'ref': 'ST-018', 'amount_kobo': 4500000, 'photo': _photo,
    'lines': _lines({'Cloth': 'Cashmere, 5 yards', 'Takes': '10 days'}), 'full': _full,
    'buttons': [{'label': 'Call Musa', 'call': '+2348030000000'}, {'label': 'See it', 'link': 'https://www.ada.example/agbada'}, _tool('Start an order', 'cart')],
  },
  'Paid this week': {
    'status': 'completed', 'type': 'list', 'title': 'Paid this week',
    'rows': [
      {'title': 'Tunde Bello', 'sub': 'Agbada', 'value': '₦20,000', 'state': {'text': 'Part', 'tone': 'warn'}, 'actions': [{'label': 'Call', 'call': '+2348051112222'}]},
      {'title': 'Kemi Adeyemi', 'sub': 'Two gowns', 'value': '₦68,000', 'state': {'text': 'Full', 'tone': 'good'}},
      {'title': 'Bayo Ade', 'sub': 'Senator wear', 'value': '₦35,000'},
    ],
  },
  'Opening hours': {'status': 'completed', 'type': 'text', 'title': 'Opening hours', 'text': 'We open at 9 and close at 6, Monday to Saturday. On Sunday we rest.'},
  'Find us': {
    'status': 'completed', 'type': 'text', 'title': 'Find us', 'text': 'Behind the market, by the blue gate.', 'photo': _photo,
    'buttons': [{'label': 'Call us', 'call': '+2348031234567'}],
  },
  'Book a fitting': {'status': 'running', 'type': 'outcome'},
  'Change my address': {'status': 'failed', 'type': 'outcome'},
  'Cancel it': {'status': 'completed', 'type': 'outcome'},
};

String _id(int i) => '${(0xb1000000 + i * 0x1000000).toRadixString(16)}-0000-4000-8000-00000000000$i';
http.Response _json(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json; charset=utf-8'});

void main() {
  setUpAll(loadFonts);
  final png = _cloth();

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump(const Duration(milliseconds: 400));
    }
  }

  void sized(WidgetTester t, double height, [double text = 1]) {
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    t.platformDispatcher.textScaleFactorTestValue = text;
    addTearDown(t.view.reset);
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
  }

  /// Taskiem's chat with [names] run in it; gives what was asked for.
  Future<(List<http.Request>, MadeRuns)> staff(WidgetTester t, List<String> names) async {
    final f = Fixture('chat-tools');
    final asked = <http.Request>[];
    final auth = f.auth(
      also: (r) async {
        asked.add(r);
        final p = r.url.path;
        if (p.contains('/answer/photos/')) return http.Response.bytes(png, 200, headers: {'content-type': 'image/png'});
        for (final (i, n) in names.indexed) {
          if (p == '/v1/runs/${_id(i)}/answer') return _json(_answers[n]!);
        }
        return switch (p) {
          '/v1/chat-alerts' => _json({'alerts': <J>[]}),
          '/v1/trade-orders' => _json({'orders': <J>[]}),
          '/v1/stock' => _json({'items': <J>[]}),
          '/v1/chat-briefing' => _json({'ready': false}),
          '/v1/taskiem-chat' when r.method == 'GET' => _json({'messages': <J>[], 'more': false}),
          _ => null,
        };
      },
    );
    auth.me = Me.fromJson({...jsonDecode(File('test/parity/fixtures/chat-tools/000.json').readAsStringSync()) as J, 'tenant_name': 'Ada’s Tailoring'});
    final runs = MadeRuns(auth, now: () => f.at);
    addTearDown(runs.dispose);
    for (final (i, n) in names.indexed) {
      runs.add(MadeRun(id: _id(i), command: 'x$i', name: n, values: const [], at: f.at.add(Duration(minutes: i))));
    }
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(ChatsData(auth, now: () => f.at)..load(), follow: false))));
    await settle(t);
    return (asked, runs);
  }

  TheirRuns? theirRuns;

  /// A person's chat with the business, [names] run in it.
  Future<Api> theirs(WidgetTester t, List<String> names) async {
    final api = conversation(c: chat(offers: 'no', ask: false, name: 'Ada’s Tailoring', unread: 0));
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
      'messages': [{'id': 'm1', 'mine': true, 'kind': 'text', 'body': 'Good morning.', 'read_at': '2026-11-16T09:01:00Z', 'created_at': '2026-11-16T09:00:00Z'}],
      'more': false,
    };
    final auth = api.auth();
    final at = DateTime.utc(2026, 11, 16, 10, 30);
    final runs = theirRuns = TheirRuns(auth, 'c1', now: () => at);
    for (final (i, n) in names.indexed) {
      api.routes['GET /v1/me/chats/c1/runs/${_id(i)}/answer'] = (_) => _answers[n]!;
      api.routes['GET /v1/me/chats/c1/runs/${_id(i)}/answer/photos/0.a1b2'] = (_) => http.Response.bytes(png, 200, headers: {'content-type': 'image/png'});
      runs.add(MadeRun(id: _id(i), command: 'x$i', name: n, values: const [], at: at.add(Duration(minutes: i))));
    }
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: MyChatScreen(data: MyChatData(auth, 'c1', follow: false, now: () => at))));
    await settle(t);
    return api;
  }

  Future<void> done(WidgetTester t) async {
    await t.pumpWidget(const SizedBox());
    theirRuns?.dispose();
    theirRuns = null;
    await t.pump(const Duration(seconds: 40));
  }

  /// What is called and opened, in place of the phone's own.
  List<String> reached() {
    final out = <String>[];
    final call = links.callPhone, open = links.openInBrowser;
    links.callPhone = (p) async {
      out.add(p);
      return true;
    };
    links.openInBrowser = (u) async {
      out.add('$u');
      return true;
    };
    addTearDown(() {
      links.callPhone = call;
      links.openInBrowser = open;
    });
    return out;
  }

  testWidgets('Taskiem’s chat: where an order is and who has paid, each asked for with every kind', (t) async {
    sized(t, 1000);
    final (asked, _) = await staff(t, ['Where an order is', 'This week’s ajo']);
    expect(asked.where((r) => r.url.path.endsWith('/answer')).map((r) => r.url.queryParameters['draws']), everyElement('screens'));
    expect(find.bySemanticsLabel('Measured, 12 December: done'), findsOneWidget);
    expect(find.bySemanticsLabel('Cutting, With Musa: now'), findsOneWidget);
    for (final x in ['Emeka Nwosu', 'Not yet', 'Owing', 'Left', 'Their turn', '₦80,000 of ₦120,000']) {
      expect(find.text(x), findsOneWidget, reason: x);
    }
    await looks(t, 'made-answer-steps');
    await done(t);
  });

  testWidgets('Taskiem’s chat: a home’s figures and what to do from it, and a target', (t) async {
    sized(t, 900);
    await staff(t, ['My day', 'December target']);
    expect(find.textContaining('2 are late', findRichText: true), findsOneWidget);
    for (final x in ['₦184,500', 'Log a sale', '₦1,240,000 of ₦2,000,000', 'Senator wear']) {
      expect(find.text(x), findsOneWidget, reason: x);
    }
    await looks(t, 'made-answer-home');
    await done(t);
  });

  testWidgets('Taskiem’s chat: a photo with its buttons, and a list with its money', (t) async {
    sized(t, 960);
    final to = reached();
    final (asked, _) = await staff(t, ['Find a style', 'Paid this week']);
    expect(asked.any((r) => r.url.path == '/v1/runs/${_id(0)}/answer/photos/0.a1b2'), isTrue);
    expect(find.bySemanticsLabel('A navy blue agbada'), findsOneWidget);
    await looks(t, 'made-answer-photo');
    await t.tap(find.text('Call Musa'));
    await t.tap(find.text('See it · ada.example'));
    await settle(t);
    expect(to, ['+2348030000000', 'https://www.ada.example/agbada']);
    // Each row's money, and its own button on the list's page.
    await t.tap(find.text('See all'));
    await settle(t);
    expect(find.text('₦68,000'), findsOneWidget);
    await looks(t, 'made-answer-list');
    await t.tap(find.text('Tunde Bello'));
    await settle(t);
    expect(to.last, '+2348051112222');
    await done(t);
  });

  testWidgets('Open shows the longer answer; a button of it goes back to the chat and opens its tool', (t) async {
    sized(t, 900);
    final to = reached();
    final (asked, _) = await staff(t, ['Where an order is']);
    await t.tap(find.text('Open'));
    await settle(t);
    for (final x in ['A-1024 · Tunde Bello', 'Payments', '₦20,000', '₦35,000 of ₦45,000', 'Bring your shoes to the fitting, so the length is right.']) {
      expect(find.text(x), findsOneWidget, reason: x);
    }
    await looks(t, 'made-answer-open');
    await t.tap(find.text('Call Tunde'));
    await settle(t);
    expect(to, ['+2348031234567']);
    expect(find.text('Payments'), findsOneWidget, reason: 'a call leaves the page as it is');
    await t.tap(find.text('Receipt'));
    await settle(t);
    expect(find.text('Payments'), findsNothing);
    expect(asked.any((r) => r.url.path.endsWith('/t-Receipt') || r.url.path.contains('t-Receipt')), isTrue, reason: 'pressed by its token');
    await done(t);
  });

  testWidgets('a business’s chat: its customer sees the photo, the steps and the longer answer', (t) async {
    sized(t, 1000);
    final api = await theirs(t, ['Find a style', 'December target']);
    expect(api.calls.where((r) => r.url.path.endsWith('/answer')).map((r) => r.url.queryParameters['draws']), everyElement('screens'));
    expect(find.bySemanticsLabel('A navy blue agbada'), findsOneWidget);
    await looks(t, 'their-answer-photo');
    await t.tap(find.text('Open'));
    await settle(t);
    expect(find.text('Ada’s Tailoring'), findsOneWidget);
    await looks(t, 'their-answer-open');
    await done(t);
  });

  testWidgets('a business’s chat: words, words with a photo, working on it, not done and done are slips', (t) async {
    sized(t, 1240);
    await theirs(t, ['Opening hours', 'Find us', 'Book a fitting', 'Change my address', 'Cancel it']);
    for (final x in ['Working on it', 'Not done', 'Behind the market, by the blue gate.', 'Call us', 'Done. Your reference is B5000000.']) {
      expect(find.text(x), findsOneWidget, reason: x);
    }
    expect(find.text('Done'), findsNothing, reason: 'an answer in words says so itself');
    await looks(t, 'their-answer-words');
    await done(t);
  });

  testWidgets('in large text nothing is cut and nothing runs over', (t) async {
    sized(t, 2000, 1.6);
    await staff(t, ['This week’s ajo', 'Paid this week']);
    await looks(t, 'made-answer-large');
    await done(t);
    await staff(t, ['My day', 'Find a style']);
    await done(t);
  });

  test('an answer’s words are the server’s, so its copy in the history is known', () {
    String? words(String name) => answerWords(ToolAnswer.fromJson(_answers[name]!));
    expect(words('Where an order is'), '*Agbada, navy blue*\n✓ Measured · 12 December\n● Cutting · With Musa\n○ First fitting\n○ Ready to collect');
    expect(words('This week’s ajo'), startsWith('*Week 6 of 12*\nOpen\n✓ Ada Obi · Paid\n✓ Chidi Okafor · Paid · Their turn\n○ Emeka Nwosu · Not yet\n! Funmi Ade · Owing\n✗ Bola Ade · Left\nCollects this week: Chidi Okafor'));
    expect(words('December target'), '*Sales this month*\n₦1,240,000 of ₦2,000,000 · 62%\nDays left: 12\nSelling most: Senator wear');
    expect(words('My day'), startsWith('*My day*\nGood morning, Ada. Here is how today is going.\nSold today: ₦184,500\nTo deliver: 6 · 2 are late'));
    expect(words('Paid this week'), '*Paid this week*\n• Tunde Bello · Agbada · ₦20,000');
  });
}
