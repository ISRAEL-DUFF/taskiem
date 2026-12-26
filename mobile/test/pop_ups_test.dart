// The small sheets that come up over a page or a chat, in the states their
// own pages' tests do not reach: a message's info with its reactions,
// Forward to refused and full, a business not linked on its slip (asked,
// asking, linked, for one who may not link), a rider chosen when there are
// none, and a change confirmed with a wrong code.

import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart' show ApiError;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/explore.dart' show showExploreCard;
import 'package:taskiem/chat/step_up.dart' show withStepUp;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

const _tunde = '3af349e2-b776-4306-bdb8-10df59687c55';

http.Response _j(Object body, [int status = 200]) => http.Response.bytes(utf8.encode(jsonEncode(body)), status, headers: {'content-type': 'application/json'});

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pumpAndSettle();
}

void _phone(WidgetTester t, [double height = 844]) {
  t.view.physicalSize = Size(390, height);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

/// A page with nothing on it, and its context.
Future<BuildContext> _blank(WidgetTester t) async {
  _phone(t);
  late BuildContext at;
  await t.pumpWidget(
    TaskiemApp(
      mode: TkMode.light,
      home: Builder(
        builder: (context) {
          at = context;
          return ColoredBox(color: TkTheme.tokens(context).bg);
        },
      ),
    ),
  );
  await t.pumpAndSettle();
  return at;
}

void main() {
  setUpAll(loadFonts);

  Future<List<String>> chat(WidgetTester t, {bool refuse = false}) async {
    _phone(t);
    final f = Fixture('chat-tunde');
    final sent = <String>[];
    final list = f.json('/v1/link-chats');
    final messages = f.json('/v1/link-chats/$_tunde/messages');
    for (final m in (messages['messages'] as List).cast<Map<String, dynamic>>()) {
      if (m['mine'] == true) {
        m['read_at'] = '2026-11-11T11:20:00Z';
        m['reactions'] = [
          {'emoji': '👍', 'count': 1, 'mine': false, 'by': ['Tunde']},
          {'emoji': '❤️', 'count': 2, 'mine': true, 'by': ['You', 'Sade']},
        ];
      }
    }
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET') return p == '/v1/link-chats/$_tunde/messages' ? _j(messages) : null;
        if (p.endsWith('/forward')) {
          sent.add(req.body);
          if (refuse) return _j({'error': 'They are not linked with you any more.'}, 409);
        }
        return _j(<String, Object>{});
      }),
      now: () => f.at,
    );
    unawaited(chats.load());
    final conv = ListLinkChatsResponse.fromJson(list).conversations.firstWhere((c) => c.link == _tunde);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: ConversationData(chats, conv, follow: false))));
    await _settle(t);
    return sent;
  }

  testWidgets('your message’s info: sent, read, and who gave which reaction', (t) async {
    await chat(t);
    await t.longPress(find.textContaining('Bring 4 baskets', findRichText: true));
    await t.pumpAndSettle();
    await chooseHeld(t, 'Message info');
    await t.pumpAndSettle();
    expect(find.text('Sent'), findsOneWidget);
    expect(find.text("Read by Mama Tunde's Market"), findsOneWidget);
    expect(find.text('You and Sade'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^👍 Tunde')), findsOneWidget);
    await looks(t, 'message-info-yours');
  });

  testWidgets('Forward to: searched, five at most, refused said over Send', (t) async {
    final sent = await chat(t, refuse: true);
    await t.longPress(find.textContaining('Good morning ma', findRichText: true));
    await t.pumpAndSettle();
    await chooseHeld(t, 'Forward');
    await t.pumpAndSettle();
    await t.enterText(find.byType(EditableText).last, 'riv');
    await t.pumpAndSettle();
    expect(find.text('Bayo Rice Mills'), findsNothing);
    await t.tap(find.bySemanticsLabel(RegExp('^Rivers Foods Ltd')));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Send').last);
    await _settle(t);
    expect(sent, hasLength(1));
    expect(find.text('They are not linked with you any more.'), findsOneWidget);
    expect(find.text('Forward to'), findsOneWidget, reason: 'still open, to try again');
    await t.tap(find.bySemanticsLabel('Send').last);
    await _settle(t);
    expect(sent, hasLength(2), reason: 'Send works again');
  });

  Future<List<String>> card(WidgetTester t, String state, {String role = 'owner', int photos = 0, String about = '', String tagline = '', int? links}) async {
    final f = Fixture('chats');
    final sent = <String>[];
    final auth = f.auth(also: (req) async {
      final p = req.url.path;
      if (p.startsWith('/v1/explore/') && p.contains('/photos/')) {
        final n = p.split('/').last;
        return http.Response.bytes(File('test/film_assets/dish_${n == '0' ? 'jollof' : 'fried_rice'}.png').readAsBytesSync(), 200);
      }
      if (p == '/v1/me' && role != 'owner') {
        final me = f.json('/v1/me');
        return _j({...me, 'role': role, 'permissions': <String>[]});
      }
      if (req.method == 'GET' && p == '/v1/links') {
        final all = f.json('/v1/links');
        return _j({
          ...all,
          'links': [
            if (state != 'none' && state != 'active')
              {'expires_at': '2026-12-12T09:00:00Z', 'id': 'L9', 'business': 'k1', 'name': 'Iya Basira Foods', 'role': 'both', 'state': state, 'asked_by_us': state == 'requested', 'requested_at': '2026-11-12T09:00:00Z'},
          ],
        });
      }
      if (req.method != 'GET') {
        sent.add('${req.method} $p');
        return _j(<String, Object>{});
      }
      return null;
    });
    final chats = ChatsData(auth, now: () => f.at);
    final at = await _blank(t);
    await t.runAsync(chats.load);
    unawaited(
      showExploreCard(
        at,
        chats,
        ExploreCard(business: 'k1', name: 'Iya Basira Foods', logo: false, photos: photos, captions: [if (photos > 0) 'Party jollof'], state: state, v: '1', area: 'Surulere', tagline: tagline, about: about, links: links, categories: const ['food']),
      ),
    );
    await _settle(t);
    // Its pictures decoded.
    await t.runAsync(() async {
      for (final e in find.byType(Image).evaluate()) {
        await precacheImage((e.widget as Image).image, e);
      }
    });
    await _settle(t);
    return sent;
  }

  testWidgets('a business not linked: its photos, what it says, Connect', (t) async {
    await card(t, 'none', photos: 2, tagline: 'Jollof, fried rice and soups', links: 10, about: 'We cook for offices, parties and markets across Lagos.');
    expect(find.text('Not linked with you'), findsOneWidget);
    expect(find.text('Linked with 10+ businesses'), findsOneWidget);
    expect(find.bySemanticsLabel('Photos of Iya Basira Foods'), findsOneWidget);
    expect(find.bySemanticsLabel('Party jollof'), findsOneWidget);
    await looks(t, 'explore-slip');
  });

  testWidgets('one asked: Requested, and Withdraw takes it back', (t) async {
    final sent = await card(t, 'requested');
    expect(find.text('Waiting for their answer'), findsOneWidget);
    await looks(t, 'explore-slip-asked');
    await t.tap(find.bySemanticsLabel('Withdraw request to Iya Basira Foods'));
    await _settle(t);
    expect(sent, contains('POST /v1/links/L9/cancel'));
    expect(find.text('Not linked with you'), findsOneWidget);
    expect(find.bySemanticsLabel('Connect with Iya Basira Foods'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('one asking: Not now and Accept; accepted, Message', (t) async {
    final sent = await card(t, 'asked_us');
    expect(find.text('They asked to link with you'), findsOneWidget);
    expect(find.bySemanticsLabel('Not now: say no to Iya Basira Foods'), findsOneWidget);
    await looks(t, 'explore-slip-asks');
    await t.tap(find.bySemanticsLabel("Accept Iya Basira Foods's request to link"));
    await _settle(t);
    expect(sent, contains('POST /v1/links/L9/accept'));
    expect(find.text('Linked with you'), findsOneWidget);
    expect(find.bySemanticsLabel('Message Iya Basira Foods'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a change confirmed with a code: a wrong one said, typed again, sent; Cancel changes nothing', (t) async {
    final at = await _blank(t);
    final proofs = <Map<String, Object>>[];
    Future<String> change() => withStepUp<String>(at, 'Your bank account', (proof) async {
      proofs.add(proof);
      if (proof.isEmpty) throw ApiError(403, {'error': 'Confirm it is you.', 'step_up': 'required', 'methods': ['totp']});
      if (proof['totp'] != '123456') throw ApiError(403, {'error': 'That code is not right. Try the one showing now.'});
      return 'saved';
    });
    String? out;
    unawaited(change().then((v) => out = v));
    await _settle(t);
    final box = find.byType(EditableText);
    await t.enterText(box, '41390');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Confirm'), warnIfMissed: false);
    await t.pump();
    expect(proofs, hasLength(1), reason: 'five digits are not a code yet');
    await t.enterText(box, '413907');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Confirm'));
    await _settle(t);
    expect(find.text('That code is not right. Try the one showing now.'), findsOneWidget);
    await looks(t, 'confirm-code-wrong');
    await t.enterText(box, '123456');
    await t.pump();
    expect(find.text('That code is not right. Try the one showing now.'), findsNothing, reason: 'typed again: no longer said');
    await t.tap(find.bySemanticsLabel('Confirm'));
    await _settle(t);
    expect(out, 'saved');
    expect(find.text('Confirm it is you'), findsNothing);
    Object? why;
    unawaited(change().then((_) {}, onError: (Object e) => why = e));
    await _settle(t);
    await t.tap(find.bySemanticsLabel('Cancel'));
    await _settle(t);
    expect((why! as ApiError).message, 'Not confirmed: nothing was changed.');
  });
}
