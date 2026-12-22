// Worker A's additions to the Saved series world: the Taskiem chat as the
// server answers it, in words. The phone only draws what the server says
// (a bubble, and reply buttons under the newest one); this file stands the
// server in with its own wording (engine/lang/messages/en.json, and the cards
// engine/saved/card.go makes), and keeps what a Save puts in the lists.
//
// Used by film_saved_the_idea_test.dart, film_saved_save_in_words_test.dart,
// film_saved_save_more_words_test.dart, film_saved_save_offers_test.dart.
// Nothing in film_saved_world.dart is changed.

import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart' show MockClient;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart' show MemoryKeyStore;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/photo_text.dart' show PhotoTextReader, photoTempDir, photoText;
import 'package:taskiem/chat/conversation.dart' show ConversationData, ConversationScreen;
import 'package:taskiem/chat/taskiem.dart' show TaskiemData, TaskiemScreen;
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/screens/signed_in.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_saved_world.dart';
import 'support.dart';

const _json = {'content-type': 'application/json; charset=utf-8'};

/// One thing Taskiem says: its words, the buttons under them (id, title), and
/// what happens in the lists when it is said ([then]).
class Say {
  const Say(this.text, {this.buttons = const [], this.then, this.kind = 'text', this.extra = const {}});
  final String text;
  final List<(String, String)> buttons;
  final void Function()? then;
  final String kind;
  final Map<String, dynamic> extra;
}

/// The Taskiem chat as the server keeps and answers it: [say] when a sentence
/// is typed, [press] when a button is pressed. The history is what the screen
/// loads; each answer comes back with the person's own words.
class SavedChat {
  SavedChat(this.w, {this.business = false});
  final SavedWorld w;

  /// The business's chat (/v1/taskiem-chat), else the person's own (/v1/me/…).
  final bool business;

  final history = <Map<String, dynamic>>[];
  final _sentence = <(RegExp, List<Say> Function(Match m))>[];
  final _button = <String, List<Say> Function()>{};
  int _n = 0;
  var _clock = DateTime.utc(2026, 11, 24, 12, 41);

  String get _path => business ? '/v1/taskiem-chat' : '/v1/me/taskiem-chat';

  /// What Taskiem answers to a sentence that matches [pattern] (whole text).
  void say(Pattern pattern, List<Say> Function(Match m) reply) => _sentence.add((pattern is RegExp ? pattern : RegExp('^${RegExp.escape('$pattern')}\$'), reply));

  /// What Taskiem answers when the button with [id] is pressed.
  void press(String id, List<Say> Function() reply) => _button[id] = reply;

  /// Something Taskiem said before the film starts.
  void earlier(Say s) => history.add(_message(s, false));

  Map<String, dynamic> _message(Say s, bool inbound, {String? text, List<(String, String)>? buttons}) {
    _clock = _clock.add(const Duration(seconds: 20));
    final b = buttons ?? s.buttons;
    return {
      'id': '${inbound ? 'q' : 'a'}${++_n}',
      'channel': 'web',
      'inbound': inbound,
      'kind': inbound ? 'text' : s.kind,
      'text': text ?? s.text,
      'created_at': _clock.toIso8601String(),
      if (!inbound && b.isNotEmpty) 'buttons': [for (final (id, title) in b) {'id': id, 'title': title}],
      ...s.extra,
    };
  }

  http.Response _ok(Object b) => http.Response(jsonEncode(b), 200, headers: _json);

  /// The server's answer to the chat's own routes, else null.
  http.Response? answer(http.Request req) {
    final p = req.url.path;
    if (p == _path && req.method == 'GET') return _ok({'messages': history});
    if (p == '$_path' && req.method == 'POST') {
      final body = jsonDecode(req.body) as Map<String, dynamic>;
      final text = '${body['text'] ?? ''}'.trim();
      final reply = body['reply'] as String?;
      final out = <Map<String, dynamic>>[];
      // The earlier answer's buttons are done with once one is pressed.
      List<Say>? says;
      if (reply != null && _button[reply] != null) {
        says = _button[reply]!();
      } else if (text.isNotEmpty) {
        for (final (re, f) in _sentence) {
          final m = re.firstMatch(text);
          if (m != null) {
            says = f(m);
            break;
          }
        }
      }
      if (text.isNotEmpty) out.add(_message(const Say(''), true, text: text));
      for (final s in says ?? const <Say>[]) {
        s.then?.call();
        out.add(_message(s, false));
      }
      history.addAll(out);
      return _ok({'messages': out});
    }
    if (p == (business ? '/v1/chat/actions' : '/v1/me/chat/actions') && req.method == 'GET') return _ok({'topics': <Object>[]});
    return null;
  }

  /// Installs the person's own chat in the world's shell routes.
  void install() {
    assert(!business);
    w.api.routes['GET /v1/me/taskiem-chat'] = (r) => answer(r as http.Request);
    w.api.routes['POST /v1/me/taskiem-chat'] = (r) => answer(r as http.Request);
    w.api.routes['GET /v1/me/chat/actions'] = (r) => answer(r as http.Request);
  }
}

/// Bisi's phone signed in to Bisi's Bakes, with the business's Taskiem chat
/// answering as [chat] says (pumpBisiBusiness, with the chat's routes first).
Future<void> pumpBisiBusinessChat(WidgetTester t, SavedWorld w, SavedChat chat, {TkMode mode = TkMode.light}) async {
  await t.pumpWidget(const SizedBox());
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final f = Fixture('chat-tools');
  final auth = f.auth(
    also: (req) async {
      final c = chat.answer(req);
      if (c != null) return c;
      if (req.method == 'GET' && req.url.path == '/v1/chat-briefing') return http.Response(jsonEncode({'ready': false, 'day': '2026-11-24', 'key': 'b', 'put_off': true, 'part': 'morning', 'now': '13:00'}), 200, headers: _json);
      if (req.method == 'GET' && req.url.path == '/v1/chat-alerts') return http.Response(jsonEncode({'alerts': <Object>[]}), 200, headers: _json);
      return w.also(req);
    },
  );
  final me = f.json('/v1/me');
  me['tenant_name'] = 'Bisi’s Bakes';
  me['user'] = {'id': 'u1', 'name': 'Bisi Oladipo', 'email': 'bisi@bisisbakes.example'};
  me['roles'] = ['owner'];
  me['permissions'] = [...((me['permissions'] as List?) ?? const []).cast<String>(), 'saved.manage', 'money.pay'];
  auth.me = Me.fromJson(me);
  final prefs = Prefs(MemoryKeyStore());
  await prefs.load();
  final chats = ChatsData(auth, now: () => bisiNow, prefs: prefs);
  final home = HomeTabs(
    count: () => chats.tabCount,
    counted: chats,
    tabs: [
      (
        label: 'Chats',
        icon: 'b-chat',
        build: (context) => ChatsScreen(
          data: chats,
          onSearchAll: () {},
          onOpenTaskiem: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => TaskiemScreen(data: TaskiemData(chats, follow: false)))),
          onOpen: (c) {
            final data = ConversationData(chats, c, follow: false);
            Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => ConversationScreen(data: data)));
          },
          onMenu: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => SignedInScreen(auth: auth, prefs: prefs))),
        ),
      ),
      (label: 'Today', icon: 'b-home', build: (_) => const SizedBox.shrink()),
      (label: 'Wallet', icon: 'b-bank', build: (_) => const SizedBox.shrink()),
      (label: 'Orders', icon: 'b-box', build: (_) => const SizedBox.shrink()),
    ],
  );
  await t.pumpWidget(TaskiemApp(mode: mode, home: home));
  chats.load();
  await bisiLoad(t);
  await t.pump(const Duration(seconds: 1));
}

/// Bisi's own list without @mum (a thing saved for the first time in a film).
List<Map<String, dynamic>> bisiWithout(List<String> names) => bisiOwnThings().where((x) => !names.contains(x['name'])).toList();

/// The composer's own box (the picker "@" opens has a box of its own).
Finder composerBox(WidgetTester t, Type screen) {
  final ctrl = (find.descendant(of: find.byType(screen), matching: find.byType(EditableText)).evaluate().first.widget as EditableText).controller;
  return find.byWidgetPredicate((w) => w is EditableText && w.controller == ctrl);
}

// ---------------------------------------------------------------------------
// A world that also reads words (POST /v1/me/saved/read and /v1/saved/read) as
// the server does: the readings below are what engine/saved/read.go gives for
// those very words (run through Read() in the Go package).

class SavedWorldA extends SavedWorld {
  SavedWorldA({super.mine, super.business, super.passkeys});

  /// What the server reads from words: by the exact words.
  final Map<String, Map<String, dynamic>> readings = {
    'Pay the contribution here: Zenith Bank 2034567891, Account name: Dapo Ige': {
      'kind': 'bank_account',
      'title': 'Dapo Ige',
      'details': {'bank_name': 'Zenith Bank', 'account_number': '2034567891'},
    },
    'Ngozi Eze\nAccess Bank\n0456123789': {
      'kind': 'bank_account',
      'title': 'Ngozi Eze',
      'details': {'bank_name': 'Access Bank', 'account_number': '0456123789'},
    },
    'Dapo Ige\nZenith Bank\n2034567891': {
      'kind': 'bank_account',
      'title': 'Dapo Ige',
      'details': {'bank_name': 'Zenith Bank', 'account_number': '2034567891'},
    },
  };

  /// Every request to the read route, as its words.
  final readAsked = <String>[];

  /// As the world's client, but a request's body goes on as the bytes it is (a
  /// photo sent to be read is a multipart form, which is not text).
  @override
  http.Client client() {
    final inner = api.client();
    return MockClient((req) async {
      final own = await also(req);
      if (own != null) return own;
      final r = http.Request(req.method, req.url)
        ..headers.addAll({...req.headers}..remove('content-length'))
        ..bodyBytes = req.bodyBytes;
      return http.Response.fromStream(await inner.send(r));
    });
  }

  @override
  Future<http.Response?> also(http.Request req) async {
    final p = req.url.path;
    if (req.method == 'POST' && (p == '/v1/me/saved/read' || p == '/v1/saved/read')) {
      final b = jsonDecode(req.body) as Map<String, dynamic>;
      final text = '${b['text']}';
      readAsked.add(text);
      return SavedWorld.json(readings[text] ?? {'kind': 'text', 'title': '', 'details': {'body': text}});
    }
    return super.also(req);
  }
}

/// The box of the field named [label] in a sheet (as the exemplar's boxOf).
Finder boxOfLabel(String label) => find.descendant(
  of: find.ancestor(of: find.text(label), matching: find.byType(TkKitField)).first,
  matching: find.byType(EditableText),
);

/// Scrolls the sheet that holds [target] with a finger until it shows (the
/// scrollable nearest the field itself, so a chat's own box behind the sheet is
/// never the one moved).
Future<void> scrollSheetTo(Film film, WidgetTester t, Finder target) async {
  for (var i = 0; i < 6; i++) {
    if (target.hitTestable().evaluate().isNotEmpty) return;
    final scroller = find.ancestor(of: target, matching: find.byType(Scrollable)).first;
    await film.drag(scroller, const Offset(0, -260), seconds: 0.6);
    await film.settle(2);
  }
}

/// Taps a field by its label, then types [text] a key at a time (as the
/// exemplar's fill: the field is scrolled into view first).
Future<void> fillField(Film film, WidgetTester t, String label, String text, {String kind = 'text', double perKey = 0.12}) async {
  await scrollSheetTo(film, t, boxOfLabel(label));
  final ctrl = t.widget<EditableText>(boxOfLabel(label)).controller;
  final box = find.byWidgetPredicate((w) => w is EditableText && w.controller == ctrl);
  await film.tap(box, then: 0.2);
  await film.keyboard(true, kind: kind);
  await scrollSheetTo(film, t, boxOfLabel(label));
  await film.type(box, text, perKey: perKey);
}

// ---------------------------------------------------------------------------
// Photos: the phone reads the words in a photo with ML Kit, which a test cannot
// run, so a stand-in reader gives the words (set [words] before the film taps).

class FakePhotoReader implements PhotoTextReader {
  FakePhotoReader(this.words);
  String words;
  @override
  Future<String> read(String imagePath) async => words;
}

/// Puts the stand-in reader, a folder for the photo's moment on the phone and
/// the AI setting in place (restored when the test ends).
FakePhotoReader photoSetUp(SavedWorldA w, {String words = ''}) {
  final reader = FakePhotoReader(words);
  final was = (photoText, photoTempDir);
  final tmp = Directory.systemTemp.createTempSync('saved-photo-');
  photoText = reader;
  photoTempDir = () async => tmp;
  addTearDown(() {
    photoText = was.$1;
    photoTempDir = was.$2;
    tmp.deleteSync(recursive: true);
  });
  w.api.routes['GET /v1/settings/ai-photo-reading'] = (_) => {'ai_photo_reading': true, 'available': true};
  return reader;
}

/// The bytes of a picture kept with the films' fixtures.
List<int> photoFile(String name) => File('test/film_assets/$name').readAsBytesSync();
