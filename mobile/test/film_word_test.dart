// The app's screens in "Give it a word" (video/ads/taskiem-word): Kemi Prints'
// own tool, /my-expense, made in the workflow builder.
//
//   small   Dayo: "/my" finds the new tool, "/my-expense diesel 4500" opens
//           its form filled in, Next, Yes; its card
//   big     Dayo: "/my-expense generator repair 85000"; it waits for Kemi, and
//           then its card
//   kemi    Kemi: the request in her Taskiem chat, Approve
//
// What the server says (the tool, the care, the answers, the request) is what
// a real one said to these very calls (figures/server-answers.json there;
// names and times apart). Skipped unless VIDEO_DIR is set:
//
//   TZ=Africa/Lagos VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_word_test.dart

import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/approve.dart' show ApproveSheet;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'support.dart';

const _long = Timeout(Duration(minutes: 20));

Map<String, dynamic> _figures() => (jsonDecode(File('../video/ads/taskiem-word/figures/server-answers.json').readAsStringSync()) as Map).cast<String, dynamic>();

http.Response _ok(Object? b, [int status = 200]) => http.Response.bytes(utf8.encode(jsonEncode(b)), status, headers: {'content-type': 'application/json; charset=utf-8'});

class _Press {
  _Press(this.name);
  final String name; // small, big
  final Map<String, dynamic> said = _figures();
  bool approved = false, asked = false, open = true;

  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path, m = req.method;
    if (p == '/v1/tools') return _ok(said['tools']);
    if (p.endsWith('/read')) return _ok({'command': 'my-expense', 'values': name == 'small' ? {'what': 'Diesel', 'amount': 4500} : {'what': 'Generator repair', 'amount': 85000}, 'notes': <String>[]});
    final mine = said[name] as Map?;
    if (p == '/v1/tools/my-expense/start') return _ok(mine!['start']);
    if (p == '/v1/tools/my-expense/confirm') return _ok(mine!['confirm'], 201);
    if (p.startsWith('/v1/runs/') && p.endsWith('/answer')) {
      final a = name == 'small' ? mine!['answer'] : (approved ? mine!['after'] : mine!['answer']);
      return _ok(a);
    }
    if (p == '/v1/chat-alerts') return _ok({'alerts': name == 'kemi' && open ? said['alert'] : <Object>[]});
    if (p.startsWith('/v1/approvals/') && m == 'POST') {
      open = false;
      return _ok(said['approve']);
    }
    if (p == '/v1/chat-briefing') return _ok({'ready': false, 'day': '2027-01-13', 'key': 'briefing:2027-01-13', 'put_off': true, 'part': 'morning', 'now': '10:12'});
    if (p == '/v1/taskiem-chat' && m == 'GET') return _ok({'messages': <Object>[]});
    if (p.startsWith('/v1/customer-chats')) return _ok({'chats': <Object>[]});
    return null;
  }
}

void main() {
  setUpAll(loadFonts);

  void one(String name, String who, List<String> roles, String at, Future<void> Function(WidgetTester t, _Press w, Film film) body) {
    testWidgets('film: $name', (t) async {
      t.view.physicalSize = const Size(390, 844);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final f = Fixture('chat-tools');
      final w = _Press(name);
      final auth = f.auth(also: w.answer);
      final me = f.json('/v1/me');
      me['tenant_name'] = 'Kemi Prints';
      me['user'] = {'id': 'u-$name', 'name': who, 'email': '${who.split(' ').first.toLowerCase()}@kemiprints.example'};
      me['roles'] = roles;
      auth.me = Me.fromJson(me);
      var now = DateTime.parse(at);
      final chats = ChatsData(auth, now: () => now)..load();
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
      for (var i = 0; i < 8; i++) {
        await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
        await t.pump();
      }
      await t.pump(const Duration(seconds: 1));
      final film = Film.start(t, 'word-$name');
      film.say('start');
      await film.hold(0.6);
      await body(t, w, film);
      await film.finish();
    }, skip: !filming, timeout: _long);
  }

  Finder box() => find.bySemanticsLabel('Message to Taskiem');
  Finder text() => find.descendant(of: box(), matching: find.byType(EditableText));

  Future<void> keys(Film film, String words, {String before = '', double perKey = 0.1}) async {
    for (final (i, c) in words.split('').indexed) {
      final at = '$before${words.substring(0, i + 1)}';
      await film.keyboard(true, kind: '0123456789/-'.contains(c) ? 'symbols' : 'text');
      await film.key(c, TextEditingValue(text: at, selection: TextSelection.collapsed(offset: at.length)), text());
      await film.play(perKey);
    }
  }

  Future<void> run(WidgetTester t, Film film, String words) async {
    film.say('tap');
    await film.tap(text(), then: 0.3);
    film.say('slash');
    await keys(film, '/my', perKey: 0.16);
    await film.settle(2);
    film.say('tile');
    await film.hold(0.4); // and the keyboard stays
    film.say('command');
    await keys(film, '-expense', before: '/my');
    film.say('words');
    await keys(film, ' $words', before: '/my-expense');
    await film.hold(0.3);
    film.say('send');
    await film.tap(find.bySemanticsLabel('Send'), then: 0.6);
    await film.settle();
    film.say('sheet');
    await film.hold(1.4);
    film.say('next');
    await film.tap(find.bySemanticsLabel('Next'), then: 0.5);
    await film.settle();
    film.say('yes');
    await film.hold(1.2);
    film.say('go');
    await film.tap(find.bySemanticsLabel('Yes, run it'), then: 0.7);
    await film.settle();
    film.say('ran');
    await film.hold(1.6);
  }

  one('small', 'Dayo Ajayi', ['operator'], '2027-01-06T09:12:00Z', (t, w, film) async {
    await run(t, film, 'diesel 4500');
  });

  one('big', 'Dayo Ajayi', ['operator'], '2027-01-13T09:05:00Z', (t, w, film) async {
    await run(t, film, 'generator repair 85000');
    w.approved = true;
    film.say('approved');
    await t.pump(const Duration(seconds: 31));
    await film.settle();
    film.say('card');
    await film.hold(1.6);
  });

  one('kemi', 'Kemi Bello', ['owner'], '2027-01-13T09:12:00Z', (t, w, film) async {
    final approve = find.bySemanticsLabel(RegExp('^Approve: '));
    await t.ensureVisible(approve);
    await film.hold(1.6);
    film.say('approve');
    await film.tap(approve, then: 0.8);
    await film.settle();
    film.say('sheet');
    await film.hold(1.0);
    film.say('go');
    await film.tap(find.descendant(of: find.byType(ApproveSheet), matching: find.bySemanticsLabel('Approve')), then: 0.7);
    await film.settle();
    film.say('done');
    await film.hold(1.8);
  });
}
