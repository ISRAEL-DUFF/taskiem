// A form step answered in the app (docs/spec/device-fields.md §4, D1):
// the location read only at the tap, after the question's why; the camera,
// never the gallery; a refusal is an answer; an answer made offline kept
// and sent later with online: false.

import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart' show MemoryKeyStore;
import 'package:taskiem/app/store.dart';
import 'package:taskiem/chat/form_request.dart';
import 'package:taskiem/chat/people_place.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'people_gaps_test.dart' show FakePlaces;
import 'support.dart';

const _rid = '0192e2e0-0000-7000-8000-00000000d1d1';

final _request = {
  'id': _rid,
  'run_id': '0192e2e0-0000-7000-8000-00000000d1d2',
  'title': 'Delivered',
  'description': null,
  'role': '',
  'from': 'Ada Stores',
  'status': 'pending',
  'created_at': '2026-11-12T11:40:00Z',
  'expires_at': '2026-11-12T14:00:00Z',
  'schema': {
    'type': 'object',
    'required': ['where', 'proof'],
    'properties': {
      'where': {'type': 'location', 'why': 'so the delivery is recorded where it was handed over'},
      'proof': {'type': 'photo', 'why': 'a photo of the parcel at the door, for the shop’s records'},
      'signed': {'type': 'signature', 'why': 'if the customer will sign for it'},
      'note': {'type': 'string', 'title': 'A note for the shop'},
    },
  },
};

// A 1×1 PNG: the photo the stand-in camera takes.
final _png = base64Decode('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8DwHwAFBQIAX8jx0gAAAABJRU5ErkJggg==');

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

void main() {
  setUpAll(loadFonts);
  late FakePlaces places;
  late int photos;
  setUp(() {
    places = FakePlaces();
    photos = 0;
    final wasPlace = formPlaceFinder;
    final wasPhoto = takeFormPhoto;
    formPlaceFinder = places;
    takeFormPhoto = () async {
      photos++;
      return (bytes: _png, name: 'photo.jpg');
    };
    addTearDown(() {
      formPlaceFinder = wasPlace;
      takeFormPhoto = wasPhoto;
    });
  });

  /// The screen, its request answered; what it sent, and the auth.
  Future<({List<String> sent, Auth auth})> open(WidgetTester t, {Map<String, dynamic>? request, bool Function()? online, Size size = const Size(390, 1400)}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = size;
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    http.Response ok(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});
    final auth = f.auth(
      also: (req) async {
        if (online != null && !online()) throw http.ClientException('no connection');
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/form-requests/$_rid') return ok(request ?? _request);
        if (req.method == 'POST' && p == '/v1/form-requests/$_rid/answers') {
          sent.add('${req.headers['content-type']} ${latin1.decode(req.bodyBytes)}');
          return ok({
            'submission': {'id': 's1', 'reference': 'F-1', 'status': 'answered', 'channel': 'app', 'answers': {}, 'respondent': {'kind': 'linked'}, 'created_at': '2026-11-12T12:00:00Z'},
          }, 201);
        }
        return null;
      },
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: FormRequestScreen(auth: auth, id: _rid, now: () => DateTime.utc(2026, 11, 12, 12))));
    await settle(t);
    return (sent: sent, auth: auth);
  }

  testWidgets('choices, yes or no and several choices are ticked, and sent as what they are; pictured', (t) async {
    final o = await open(
      t,
      request: {
        ..._request,
        'title': 'Order the drinks',
        'from': null,
        'role': 'shift_manager',
        'schema': {
          'type': 'object',
          'required': ['size', 'power', 'where', 'agree'],
          'properties': {
            'size': {'type': 'string', 'title': 'What size?', 'enum': ['Small', 'Big'], 'x-form': {'order': 1}},
            'power': {'type': 'boolean', 'title': 'Is there light?', 'x-form': {'order': 2}},
            'drinks': {'type': 'array', 'title': 'Which drinks?', 'items': {'type': 'string', 'enum': ['Zobo', 'Chapman', 'Water']}, 'x-form': {'order': 3}},
            'where': {'type': 'string', 'title': 'Which branch?', 'enum': ['Surulere', 'Yaba', 'Victoria Island', 'Ikeja'], 'x-form': {'order': 4}},
            'crates': {'type': 'integer', 'title': 'How many crates?', 'x-form': {'order': 5, 'help': 'Of the drinks you chose'}},
            'agree': {'type': 'boolean', 'title': 'The count', 'x-form': {'order': 6, 'widget': 'consent', 'text': 'I counted them myself'}},
          },
        },
      },
      size: const Size(390, 1000),
    );
    expect(find.textContaining('shift_manager'), findsNothing);
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    // Said without the phone's Can’t, which these questions do not have.
    expect(find.text('Answer What size? and Is there light? and Which branch? and The count.'), findsOneWidget);
    await t.tap(find.text('Big'));
    await t.tap(find.text('No'));
    await t.tap(find.text('Water'));
    await t.tap(find.text('Zobo'));
    await t.pump();
    await t.tap(find.text('Choose…'));
    await settle(t);
    await t.tap(find.text('Yaba'));
    await settle(t);
    await t.enterText(find.byType(EditableText), '12');
    await t.tap(find.bySemanticsLabel('I counted them myself').last);
    await settle(t);
    await looks(t, 'form-request-choices');
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    expect(o.sent, hasLength(1));
    expect((jsonDecode(o.sent.single.substring(o.sent.single.indexOf('{'))) as Map)['answers'], {
      'size': 'Big',
      'power': false,
      'drinks': ['Zobo', 'Water'],
      'where': 'Yaba',
      'crates': 12,
      'agree': true,
    });
  });

  testWidgets('a date is picked off the calendar and a time on the wheel, never typed; pictured', (t) async {
    final o = await open(
      t,
      request: {
        ..._request,
        'title': 'When do we deliver?',
        'schema': {
          'type': 'object',
          'required': ['day'],
          'properties': {
            'day': {'type': 'string', 'title': 'Which day?', 'format': 'date', 'x-form': {'order': 1}},
            'at': {'type': 'string', 'title': 'What time?', 'format': 'time', 'x-form': {'order': 2}},
            'back': {'type': 'string', 'title': 'Day to come back', 'format': 'date', 'x-form': {'order': 3}},
          },
        },
      },
      size: const Size(390, 844),
    );
    expect(find.byType(EditableText), findsNothing);
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    expect(find.text('Answer Which day?.'), findsOneWidget);
    await t.tap(find.text('Pick a date').first);
    await settle(t);
    await t.tap(find.text('20'));
    await t.tap(find.text('OK'));
    await settle(t);
    expect(find.text('20 Nov 2026'), findsOneWidget);
    expect(find.text('Answer Which day?.'), findsNothing);
    expect(find.text('Answer this'), findsNothing);
    await t.tap(find.text('Pick a time'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Set'));
    await settle(t);
    expect(find.text('Pick a time'), findsNothing);
    await looks(t, 'form-request-dates');
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    final got = (jsonDecode(o.sent.single.substring(o.sent.single.indexOf('{'))) as Map)['answers'] as Map;
    expect(got['day'], '2026-11-20');
    expect(got['at'], matches(r'^\d\d:\d\d:00$'));
    expect(got.containsKey('back'), isFalse);
  });

  testWidgets('a rider proves a delivery: the location at the tap only, the camera, sent; pictured', (t) async {
    final o = await open(t);
    expect(find.text('Delivered'), findsWidgets);
    expect(find.textContaining('Ada Stores'), findsWidgets);
    expect(find.textContaining('So the delivery is recorded'), findsOneWidget);
    // Nothing is asked of the phone before the person taps.
    expect(places.asked, 0);
    expect(photos, 0);
    await looks(t, 'form-request-asked');
    // Sending with nothing answered holds the form.
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    expect(find.textContaining('Answer Where and Proof'), findsOneWidget);
    expect(o.sent, isEmpty);
    await t.tap(find.text('Use my location'));
    await settle(t);
    expect(places.asked, 1);
    expect(find.text('To within 12 m'), findsOneWidget);
    await t.tap(find.text('Take a photo'));
    await settle(t);
    expect(photos, 1);
    expect(find.text('Taken with your camera'), findsOneWidget);
    await looks(t, 'form-request');
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    expect(o.sent, hasLength(1));
    final body = o.sent.single;
    expect(body, startsWith('multipart/form-data'));
    expect(body, contains('name="proof"; filename="photo.jpg"'));
    expect(body, contains('"where":{"lat":6.5244,"lng":3.3792,"accuracy_m":12,'));
    // The signature is optional and not signed: left out, not made up (D2).
    expect(body, isNot(contains('"signed"')));
    expect(body, contains('"app":"app"'));
    expect(body, contains('"online":true'));
    expect(find.text('Sent'), findsOneWidget);
  });

  testWidgets('a location refused for good is an answer, with the way to the settings; Can’t for the photo', (t) async {
    places.problem = PlaceProblem.refusedForever;
    final o = await open(t);
    await t.tap(find.text('Use my location'));
    await settle(t);
    expect(find.text('Your phone would not say where it is'), findsOneWidget);
    await t.tap(find.text('Turn it on in Settings'));
    await settle(t);
    expect(places.settings, [PlaceProblem.refusedForever]);
    await t.tap(find.bySemanticsLabel('I can’t answer Proof'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    final body = o.sent.single;
    expect(body, startsWith('application/json'));
    expect(body, contains('"where":{"state":"refused"'));
    expect(body, contains('"proof":{"state":"refused"'));
    expect(photos, 0);
  });

  testWidgets('two places asked: one refused says so of itself only', (t) async {
    final two = jsonDecode(jsonEncode(_request)) as Map<String, dynamic>;
    final schema = two['schema'] as Map<String, dynamic>;
    (schema['properties'] as Map<String, dynamic>)['shop'] = {'type': 'location', 'title': 'The shop', 'why': 'so it is found again'};
    await open(t, request: two);
    await t.tap(find.text('Use my location').first);
    await settle(t);
    expect(find.text('Read it again'), findsOneWidget);
    places.problem = PlaceProblem.refused;
    await t.tap(find.text('Use my location'));
    await settle(t);
    expect(find.text('Your phone would not say where it is'), findsOneWidget);
    expect(find.text('Read it again'), findsOneWidget);
  });

  testWidgets('made with no connection: kept on the phone, sent when back with online false', (t) async {
    final tmp = Directory.systemTemp.createTempSync('forms');
    LocalStore.enabled = true;
    LocalStore.dataRoot = () async => Directory('${tmp.path}/data');
    LocalStore.mediaRoot = () async => Directory('${tmp.path}/media');
    addTearDown(() {
      LocalStore.current?.close();
      LocalStore.current = null;
      LocalStore.enabled = false;
      tmp.deleteSync(recursive: true);
    });
    var up = true;
    final o = await open(t, online: () => up);
    final store = (await t.runAsync(() => LocalStore.open('t_u', MemoryKeyStore())))!;
    o.auth.local = store;
    await t.tap(find.text('Use my location'));
    await settle(t);
    await t.tap(find.text('Take a photo'));
    await settle(t);
    up = false; // a dead spot
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    // Keeping the photo is real file work (encrypted on the phone), which a
    // slow machine takes longer than settle's moment over: wait for it.
    for (var i = 0; i < 100 && find.text('Kept on your phone').evaluate().isEmpty; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
      await t.pump();
    }
    expect(find.text('Kept on your phone'), findsOneWidget);
    expect(o.sent, isEmpty);
    expect(store.read(keptFormAnswersKey), isA<List<Object?>>());
    up = true;
    final n = await t.runAsync(() => sendKeptFormAnswers(o.auth));
    expect(n, 1);
    expect(o.sent.single, contains('"online":false'));
    expect(o.sent.single, contains('name="proof"'));
    expect(store.read(keptFormAnswersKey), isNull);
  });

  group('answers kept with no connection', () {
    late Directory tmp;
    setUp(() {
      tmp = Directory.systemTemp.createTempSync('forms');
      LocalStore.enabled = true;
      LocalStore.dataRoot = () async => Directory('${tmp.path}/data');
      LocalStore.mediaRoot = () async => Directory('${tmp.path}/media');
      addTearDown(() {
        LocalStore.current?.close();
        LocalStore.current = null;
        LocalStore.enabled = false;
        tmp.deleteSync(recursive: true);
      });
    });

    Map<String, Object?> kept(String id) => {
      'id': id,
      'title': 'Delivered',
      'answers': {'note': id},
      'device': {'app': 'app', 'version': '1', 'online': false, 'at': '2026-11-12T12:00:00Z'},
      'field': 'proof',
      'photo': 'form-photo:$id',
    };

    /// An auth with [ids] kept, each answer given [answer]; the ids asked.
    Future<({Auth auth, LocalStore store, List<String> asked})> waiting(List<String> ids, Future<http.Response> Function(String id) answer) async {
      final asked = <String>[];
      final auth = Fixture('chats').auth(
        also: (req) async {
          final m = RegExp(r'^/v1/form-requests/(.+)/answers$').firstMatch(req.url.path);
          if (m == null) return null;
          asked.add(m[1]!);
          return answer(m[1]!);
        },
      );
      final store = await LocalStore.open('t_u', MemoryKeyStore());
      auth.local = store;
      for (final id in ids) {
        await store.keepMedia('form-photo:$id', _png);
      }
      store.write(keptFormAnswersKey, [for (final id in ids) kept(id)]);
      return (auth: auth, store: store, asked: asked);
    }

    http.Response said(int status, [String? error]) => http.Response(jsonEncode({'error': ?error}), status, headers: {'content-type': 'application/json'});

    http.Response took() => http.Response(
      jsonEncode({
        'submission': {'id': 's1', 'reference': 'F-1', 'status': 'answered', 'channel': 'app', 'answers': {}, 'respondent': {'kind': 'linked'}, 'created_at': '2026-11-12T12:00:00Z'},
      }),
      201,
      headers: {'content-type': 'application/json'},
    );

    for (final status in [429, 500, 503]) {
      test('the server cannot take it now ($status): it stays, with its photo, and goes later', () async {
        var up = false;
        final w = await waiting(['a', 'b'], (_) async => up ? took() : said(status, 'Not now'));
        expect(await sendKeptFormAnswers(w.auth), 0);
        expect(w.store.read(keptFormAnswersKey), hasLength(2));
        expect(await w.store.media('form-photo:a'), _png);
        up = true;
        expect(await sendKeptFormAnswers(w.auth), 2);
        expect(w.store.read(keptFormAnswersKey), isNull);
        expect(w.store.read(refusedFormAnswersKey), isNull);
      });
    }

    test('Today and the form both sending: each answer goes once, and one kept meanwhile stays', () async {
      final gate = Completer<void>();
      final w = await waiting(['a'], (_) async {
        await gate.future;
        return took();
      });
      final one = sendKeptFormAnswers(w.auth), two = sendKeptFormAnswers(w.auth);
      await Future<void>.delayed(const Duration(milliseconds: 50));
      w.store.write(keptFormAnswersKey, [...w.store.read(keptFormAnswersKey)! as List, kept('c')]);
      gate.complete();
      expect(await one, 2);
      expect(await two, 2);
      expect(w.asked, ['a', 'c']);
      expect(w.store.read(keptFormAnswersKey), isNull);
    });

    testWidgets('refused for good: dropped, the next goes, and the person is told once', (t) async {
      final w = (await t.runAsync(() => waiting(['a', 'b'], (id) async => id == 'a' ? said(409, 'this request is no longer waiting for an answer') : took())))!;
      expect(await t.runAsync(() => sendKeptFormAnswers(w.auth)), 1);
      expect(w.asked, ['a', 'b']);
      expect(w.store.read(keptFormAnswersKey), isNull);
      late BuildContext page;
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Builder(builder: (c) {
        page = c;
        return const SizedBox();
      })));
      tellRefusedFormAnswers(page, w.auth);
      await t.pump();
      expect(find.text('Your answer to “Delivered” was not taken: this request is no longer waiting for an answer'), findsOneWidget);
      expect(w.store.read(refusedFormAnswersKey), isNull);
      await t.pump(const Duration(seconds: 10));
      await t.pump(const Duration(seconds: 1));
    });
  });
}
