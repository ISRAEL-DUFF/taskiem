// A Gadgets film: gadgets, be found in Explore (Episode 1), on the app's current route,
// adapted from film_befound_test.dart. Ikenna taps Chats > More about the chats
// > Your business in Explore, turns on Be found in Explore, types his area,
// picks Phones and gadgets and saves; then a reseller (Kehinde) taps the green
// plus, Find a business, and sees the card. A cut between two phones.
//
//   VIDEO_DIR=/tmp/films flutter test test/film_gadgets_be_found_test.dart

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart' show Auth;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/composer.dart';
import 'package:taskiem/chat/profile_screen.dart';
import 'package:taskiem/kit/forms.dart' show TkSwitch;
import 'package:taskiem/kit/mobile.dart' show tkPush;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'support.dart';

http.Response _ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});

Map<String, Object?> _card(String id, String name, String tagline, String area) => {
  'business': id,
  'name': name,
  'logo': false,
  'photos': 0,
  'captions': <Object>[],
  'state': 'none',
  'v': '1',
  'tagline': tagline,
  'area': area,
  'categories': ['phones'],
};

/// The business and person in the story, in place of the recorded ones.
void ikenna(Auth auth, Fixture f) {
  final j = f.json('/v1/me');
  j['tenant_name'] = 'Techline Gadgets';
  j['user'] = {...(j['user'] as Map<String, dynamic>), 'name': 'Ikenna Nwachukwu', 'email': 'ikenna@techline.example'};
  auth.me = Me.fromJson(j);
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: gadgets, be found in Explore', (t) async {
    final f = Fixture('chats');
    var profile = <String, dynamic>{
      'name': 'Techline Gadgets',
      'tagline': 'Phones, chargers and gadgets you can trust',
      'area': '',
      'about': '',
      'logo': null,
      'gallery': <Object>[],
      'max_gallery': 12,
      'delivers': false,
      'vehicle': '',
      'delivery_areas': <String>[],
      'categories': <String>[],
    };
    var found = false;
    final auth = f.auth(also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/business-profile') return _ok(profile);
        if (req.method == 'GET' && p == '/v1/link-settings') return _ok({'findable': found, 'findable_now': found});
        // A shop just opened: nothing in its chats yet (not the recorded ones).
        if (req.method == 'GET' && p == '/v1/link-chats') return _ok({'conversations': <Object>[]});
        if (req.method == 'GET' && p == '/v1/customer-chats') return _ok({'chats': <Object>[]});
        if (req.method == 'GET' && p == '/v1/links') return _ok({'links': <Object>[], 'sent': <Object>[]});
        if (req.method == 'GET') return null;
        if (p == '/v1/link-settings') found = (jsonDecode(req.body) as Map)['findable'] == true;
        if (p == '/v1/business-profile') profile = {...profile, ...(jsonDecode(req.body) as Map<String, dynamic>)};
        return _ok(profile);
      });
    ikenna(auth, f);
    final chats = ChatsData(auth, now: () => f.at)..load();
    // The real route: Chats, the ⋯ menu, Your business in Explore.
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: ChatsScreen(
        data: chats,
        onOpen: (_) {},
        onProfile: () => tkPush<void>(t.element(find.byType(ChatsScreen)), ProfileScreen(chats: chats, pickers: const Pickers())),
      ),
    ));
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
      await t.pump();
    }
    await t.pumpAndSettle();

    final film = Film.start(t, 'gadgets-be-found');
    film.say('Ikenna wants resellers to find Techline Gadgets. He taps the menu.', who: 'Ikenna · Techline Gadgets');
    await film.play(2.4);
    await film.tap(find.bySemanticsLabel('More about the chats'), then: 1.2);
    film.say('He taps Your business in Explore, then turns on Be found.');
    await film.tap(find.text('Your business in Explore'), then: 1.2);
    await film.settle();
    await film.hold(0.8);

    
    await film.tap(find.byType(TkSwitch), then: 1.2);
    await film.settle();
    await film.hold(1.6);

    film.say('He types his area, Computer Village, Ikeja, for buyers nearby.');
    final scroll = find.byType(Scrollable).first;
    await film.drag(scroll, const Offset(0, -420), seconds: 0.8);
    final area = find.byType(EditableText).at(2);
    await t.ensureVisible(area);
    await t.pump();
    await film.hold(0.6);
    await film.tap(area, then: 0.2);
    await film.keyboard(true, kind: 'text');
    await film.type(area, 'Computer Village, Ikeja', perKey: 0.08);
    await film.hold(0.6);
    await film.keyboard(false);
    await film.hold(0.5);

    film.say('Under What you sell, he picks Phones and gadgets, then Save.');
    final phonesChip = find.bySemanticsLabel('Phones and gadgets');
    await Scrollable.ensureVisible(t.element(phonesChip), alignment: 0.4);
    await t.pump();
    await film.hold(0.8);
    await film.tap(phonesChip, then: 1.2);

    
    final save = find.bySemanticsLabel('Save');
    await Scrollable.ensureVisible(t.element(save), alignment: 0.6);
    await t.pump();
    await film.hold(0.6);
    await film.tap(save, then: 1.0);
    await film.settle();
    await film.hold(0.8);

    film.say('His card shows the line and area that buyers will see.');
    await film.drag(scroll, const Offset(0, 1400), seconds: 1.0);
    await film.hold(2.6);

    // Scene two: a buyer's phone, Find a business.
    final g = Fixture('explore');
    final buyerAuth = g.auth(also: (req) async {
        if (req.method == 'GET' && req.url.path == '/v1/link-chats') return _ok({'conversations': <Object>[]});
        if (req.method == 'GET' && req.url.path == '/v1/customer-chats') return _ok({'chats': <Object>[]});
        if (req.method == 'GET' && req.url.path == '/v1/links') return _ok({'links': <Object>[], 'sent': <Object>[]});
        if (req.url.path == '/v1/explore' && req.method == 'GET' && req.url.queryParameters.isEmpty) {
          return _ok({
            'results': <Object>[],
            'near': [
              _card('a1', 'Techline Gadgets', 'Phones, chargers and gadgets you can trust', 'Computer Village, Ikeja'),
              _card('a2', 'Ojota Mobile Hub', 'Phones, SIMs and accessories', 'Ojota'),
              _card('a3', 'Yaba Tablet Store', 'Tablets and power banks', 'Yaba'),
            ],
            'near_more': false,
            'fresh': <Object>[],
            'more': false,
            'delivery': <Object>[],
            'delivery_more': false,
            'categories': [
              {'key': 'phones', 'name': 'Phones and gadgets', 'n': 3},
            ],
          });
        }
        return null;
      });
    final bj = g.json('/v1/me');
    bj['tenant_name'] = 'Kehinde Alabi';
    bj['user'] = {...(bj['user'] as Map<String, dynamic>), 'name': 'Kehinde Alabi', 'email': 'kehinde@example.com'};
    buyerAuth.me = Me.fromJson(bj);
    final buyer = ChatsData(buyerAuth, now: () => g.at);
    // A cut to the buyer's phone: a fresh app, not the profile page's.
    await t.pumpWidget(KeyedSubtree(key: UniqueKey(), child: TaskiemApp(mode: TkMode.light, home: ChatsScreen(data: buyer, onOpen: (_) {}))));
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    film.say('Later, Kehinde, a reseller in Ibadan, taps the green plus: Find a business.');
    await film.hold(1.6);
    await film.tap(find.bySemanticsLabel('Find a business to link with'), then: 1.0);
    await film.settle();
    film.say('Techline Gadgets shows in Find a business, with a Connect button.');
    await film.hold(4.5);
    await film.finish();
  }, skip: !filming);
}
