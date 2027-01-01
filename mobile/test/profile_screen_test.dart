// Your business in Explore (M5 part B; web/src/pages/BusinessProfile.tsx):
// the card as others see it follows the words typed; Save sends them;
// being found switches; a photo is added, moved and removed.

import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/attachments.dart' show PickedFile;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/composer.dart';
import 'package:taskiem/chat/profile_screen.dart';
import 'package:taskiem/kit/forms.dart' show TkSwitch;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'support.dart';
import 'looks.dart';

class _Picks extends Pickers {
  const _Picks();
  @override
  Future<PickedFile?> photo({double? side}) async => PickedFile(bytes: Uint8List.fromList(const [1, 2, 3]), name: 'a.jpg', type: 'image/jpeg');

  @override
  Future<List<PickedFile>> photos(int limit, {double? side}) async => [(await photo())!];
}

Map<String, dynamic> _photo(String id) => {
  'id': id,
  'caption': 'Caption $id',
  'photo': {'id': 'p$id', 'width': 10, 'height': 10, 'urls': <String, String>{}, 'moderation': 'approved'},
};

/// Pictures for the photos: the shop's own drawings of dishes.
http.Response? _picture(http.Request req) {
  if (req.url.path != '/v1/business-profile/image') return null;
  return http.Response.bytes(File('test/film_assets/dish_${req.url.queryParameters['src']}.png').readAsBytesSync(), 200, headers: {'content-type': 'image/png'});
}

Map<String, dynamic> _dish(String id, String src, String caption, {String moderation = 'approved'}) => {
  'id': id,
  'caption': caption,
  'photo': {'id': 'p$id', 'width': 300, 'height': 300, 'urls': {'800': src, '320': src}, 'moderation': moderation},
};

void main() {
  setUpAll(loadFonts);

  test('the delivery areas typed as a line, each once', () {
    expect(splitAreas('Lekki, Ajah; lekki\nVI , '), ['Lekki', 'Ajah', 'VI']);
    expect(profileLetter('  kola'), 'K');
    expect(profileLetter(''), '?');
    expect(photoPath({'urls': {'800': 'a/b c'}}), '/v1/business-profile/image?src=a%2Fb+c');
  });

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  testWidgets('the card follows the words; Save, found, and the photos send what they say', (t) async {
    t.view.physicalSize = const Size(390, 4000);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    var profile = <String, dynamic>{
      'name': 'Mama Nkechi Kitchen',
      'tagline': 'Soups and swallows',
      'area': 'Yaba',
      'about': '',
      'logo': null,
      'gallery': [_photo('a'), _photo('b')],
      'max_gallery': 12,
      'delivers': false,
      'vehicle': '',
      'delivery_areas': <String>[],
    };
    var found = false;
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/business-profile') return ok(profile);
        if (req.method == 'GET' && p == '/v1/link-settings') return ok({'findable': found, 'findable_now': found});
        if (req.method == 'GET') return _picture(req);
        sent.add('${req.method} $p ${req.headers['content-type']?.startsWith('image') == true ? '<photo>' : req.body}');
        if (p == '/v1/link-settings') found = (jsonDecode(req.body) as Map)['findable'] == true;
        if (p == '/v1/business-profile') profile = {...profile, ...(jsonDecode(req.body) as Map<String, dynamic>)};
        if (p == '/v1/business-profile/gallery') profile = {...profile, 'gallery': [...profile['gallery'] as List, _photo('c')]};
        return ok(profile);
      }),
      now: () => f.at,
    )..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ProfileScreen(chats: chats, pickers: const _Picks())));
    await settle(t);

    expect(find.text('Your business in Explore'), findsOneWidget);
    expect(find.text('How other businesses see you'), findsOneWidget);
    expect(find.text('Soups and swallows · Yaba'), findsOneWidget);
    expect(find.text('2 of 12'), findsOneWidget);
    expect(find.text('First'), findsOneWidget);
    await looks(t, 'business-profile');

    // Typed: the card says it at once; Save sends it.
    // The fields in order: Name, One line about you, ...
    await t.enterText(find.byType(EditableText).at(1), 'Pepper soup daily');
    await t.pump();
    expect(find.text('Pepper soup daily · Yaba'), findsOneWidget);
    expect(find.text('17 of 140'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(sent.single, startsWith('PUT /v1/business-profile '));
    expect(sent.single, contains('"tagline":"Pepper soup daily"'));
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();

    // What you sell: two at most, then the rest wait; Save sends them.
    sent.clear();
    await t.tap(find.bySemanticsLabel('Food and drinks'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Farm produce'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Fashion'), warnIfMissed: false);
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(sent.single, contains('"categories":["food","farm"]'));
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();

    // Being found.
    sent.clear();
    await t.tap(find.byType(TkSwitch).first);
    await settle(t);
    expect(sent.single, 'PUT /v1/link-settings {"findable":true}');
    expect(find.text('Found nearby and in Discover'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();

    // Moved, added, removed.
    sent.clear();
    await t.tap(find.bySemanticsLabel('Photo 1: Caption a'));
    await settle(t);
    await t.tap(find.text('Move later'));
    await settle(t);
    await t.tap(find.text('Done'));
    await settle(t);
    expect(sent.single, 'PUT /v1/business-profile/gallery/order {"ids":["b","a"]}');
    sent.clear();
    await t.tap(find.bySemanticsLabel('Add a photo'));
    await settle(t);
    expect(sent.single, 'POST /v1/business-profile/gallery <photo>');
    expect(find.text('3 of 12'), findsOneWidget);
    sent.clear();
    await t.tap(find.bySemanticsLabel('Photo 3: Caption c'));
    await settle(t);
    await t.tap(find.text('Remove this photo'));
    await settle(t);
    // Asked first; nothing goes until Remove.
    expect(find.text('Remove this photo?'), findsOneWidget);
    expect(sent, isEmpty);
    await t.tap(find.text('Remove'));
    await settle(t);
    expect(sent.single, startsWith('DELETE /v1/business-profile/gallery/c'));
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();
  });

  Future<List<String>> serve(WidgetTester t, {Pickers pickers = const _Picks(), List<Map<String, dynamic>>? photos, double height = 4000}) async {
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    var gallery = photos ?? [_photo('a'), _photo('b')];
    Map<String, dynamic> profile() => {
      'name': 'Mama Nkechi Kitchen',
      'tagline': '',
      'area': '',
      'about': '',
      'logo': null,
      'gallery': gallery,
      'max_gallery': 12,
      'delivers': false,
      'vehicle': '',
      'delivery_areas': <String>[],
    };
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/business-profile') return ok(profile());
        if (req.method == 'GET' && p == '/v1/link-settings') return ok({'findable': true, 'findable_now': true});
        if (req.method == 'GET') return _picture(req);
        sent.add('${req.method} $p ${req.body}');
        if (p == '/v1/business-profile/gallery/order') {
          final ids = ((jsonDecode(req.body) as Map)['ids'] as List).cast<String>();
          gallery = [for (final id in ids) gallery.firstWhere((g) => g['id'] == id)];
        }
        return ok(profile());
      }),
      now: () => f.at,
    )..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ProfileScreen(chats: chats, pickers: pickers)));
    await settle(t);
    return sent;
  }

  testWidgets('a caption stays with its photo when the photos move; typed, it is saved after a pause', (t) async {
    final sent = await serve(t);
    expect(find.text('Caption a'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Photo 1: Caption a'));
    await settle(t);
    await t.tap(find.text('Move later'));
    await settle(t);
    expect(find.text('Photo 2 of 2'), findsOneWidget, reason: 'the sheet stays, and says where it is now');
    EditableText words() => t.widget<EditableText>(find.byType(EditableText).last);
    expect(words().controller.text, 'Caption a');
    sent.clear();
    await t.enterText(find.byType(EditableText).last, 'Our kitchen');
    await t.pump(const Duration(seconds: 2));
    await settle(t);
    expect(sent.single, 'PATCH /v1/business-profile/gallery/a {"caption":"Our kitchen"}');
    // Closed before the pause is over: saved all the same.
    sent.clear();
    await t.enterText(find.byType(EditableText).last, 'Our kitchen, Yaba');
    await t.pump();
    await t.tap(find.text('Done'));
    await settle(t);
    expect(sent.single, 'PATCH /v1/business-profile/gallery/a {"caption":"Our kitchen, Yaba"}');
    expect(find.text('Our kitchen, Yaba'), findsOneWidget);
    // Photo b is first now, with its own words.
    expect(find.bySemanticsLabel('Photo 1: Caption b'), findsOneWidget);
  });

  test('areas beyond 20 are counted, not lost without a word', () {
    final line = [for (var i = 1; i <= 22; i++) 'Area $i'].join(', ');
    expect(splitAreas(line).length, 20);
    expect(areasOver(line), 2);
    expect(areasOver('Lekki, lekki, Ajah'), 0);
  });

  testWidgets('words not saved are asked about before the page is left; more than 8 photos says which are seen', (t) async {
    await serve(t, photos: [for (var i = 0; i < 9; i++) {'id': 'p$i', 'caption': '', 'photo': {'urls': <String, String>{}}}]);
    expect(find.text('Others see the first 8. Move the ones you want seen to the front.'), findsOneWidget);
    await t.enterText(find.byType(EditableText).first, 'Mama Nkechi Foods');
    await t.pump();
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.text('Leave without saving?'), findsOneWidget);
    await t.tap(find.text('Stay'));
    await settle(t);
    expect(find.text('Your business in Explore'), findsWidgets);
  });

  testWidgets('with photos: the page, and one of them on its own', (t) async {
    final sent = await serve(
      t,
      photos: [_dish('a', 'jollof', 'Party jollof'), _dish('b', 'fried_rice', 'Fried rice'), _dish('c', 'soup', ''), _dish('d', 'soup', 'Egusi', moderation: 'rejected')],
      height: 2180,
    );
    await looks(t, 'business-profile-photos');
    await t.tap(find.bySemanticsLabel('Photo 3'));
    await settle(t);
    await looks(t, 'business-profile-photo');
    sent.clear();
    await t.tap(find.text('Make it the first'));
    await settle(t);
    expect(sent.single, 'PUT /v1/business-profile/gallery/order {"ids":["c","a","b","d"]}');
    expect(find.text('Photo 1 of 4'), findsOneWidget);
    expect(find.text('Move earlier'), findsNothing);
  });

  testWidgets('photos the phone will not open: said, not silent', (t) async {
    await serve(t, pickers: const _Refused());
    await t.tap(find.bySemanticsLabel('Add a photo'));
    await settle(t);
    expect(find.textContaining('could not open your photos'), findsOneWidget);
  });
}

class _Refused extends Pickers {
  const _Refused();
  @override
  Future<List<PickedFile>> photos(int limit, {double? side}) async => throw Exception('photo access denied');
}
