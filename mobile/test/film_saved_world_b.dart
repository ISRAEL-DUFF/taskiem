// Worker B's additions to the Saved series' world (film_saved_world.dart is
// shared and left as it is): the fields and keyboard helpers every sheet
// film uses, the phone's gallery standing in, a saved photo or document kept
// by the stand-in server, and the forms' pages the Saved button sits on.
//
// Used by film_saved_six_kinds_test.dart, film_saved_forms_*_test.dart,
// film_saved_reveal_number_test.dart and film_saved_who_sees_test.dart.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
// The stand-ins the plugins' own tests use, there through image_picker.
// ignore: depend_on_referenced_packages
import 'package:image_picker_platform_interface/image_picker_platform_interface.dart';
// ignore: depend_on_referenced_packages
import 'package:plugin_platform_interface/plugin_platform_interface.dart' show MockPlatformInterfaceMixin;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/passkey.dart' show PasskeyCancelled, PasskeyPlatform, passkeys;
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/screens/signed_in.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_saved_world.dart';
import 'film_ada_ep45_world.dart' show AdaWorld;
import 'film_money_b2_world.dart' show adaPhone;
import 'package:taskiem/app/auth.dart' show Auth;
import 'saved_stub.dart' show savedThing;
import 'support.dart';

/// The box of the field named [label] in a sheet.
Finder boxOf(String label) => find.descendant(of: find.ancestor(of: find.text(label), matching: find.byType(TkKitField)).first, matching: find.byType(EditableText));

/// Taps a field by its label, then types [text] a key at a time (the field is
/// scrolled into view first: a tap on one that is off-screen would land on the
/// sheet's barrier and close it).
Future<void> fill(Film film, WidgetTester t, String label, String text, {String kind = 'text', double perKey = 0.12}) async {
  await scrollTo(film, t, boxOf(label), sheet: true);
  final ctrl = t.widget<EditableText>(boxOf(label)).controller;
  final box = find.byWidgetPredicate((w) => w is EditableText && w.controller == ctrl);
  await film.tap(box, then: 0.2);
  await film.keyboard(true, kind: kind);
  await scrollTo(film, t, boxOf(label), sheet: true);
  await film.type(box, text, perKey: perKey);
}

/// The phone's gallery, standing in: it hands back [bytes] as [name].
class GalleryPhoto extends ImagePickerPlatform with MockPlatformInterfaceMixin {
  GalleryPhoto(this.bytes, this.name);
  final Uint8List bytes;
  final String name;
  @override
  Future<XFile?> getImageFromSource({required ImageSource source, ImagePickerOptions options = const ImagePickerOptions()}) async =>
      XFile.fromData(bytes, name: name, mimeType: 'image/png');
}

/// Puts [bytes] in the phone's gallery until the test ends.
void galleryHolds(Uint8List bytes, String name) {
  final was = ImagePickerPlatform.instance;
  ImagePickerPlatform.instance = GalleryPhoto(bytes, name);
  addTearDown(() => ImagePickerPlatform.instance = was);
}

/// A photo of a price board on a bakery wall (drawn, as PNG bytes): what her
/// gallery hands back.
Future<Uint8List> priceBoardPhoto(WidgetTester t) => t.runAsync(() async {
  const w = 800.0, h = 600.0;
  final rec = ui.PictureRecorder();
  final c = Canvas(rec, const Rect.fromLTWH(0, 0, w, h));
  c.drawRect(const Rect.fromLTWH(0, 0, w, h), Paint()..color = const Color(0xFFE7DFD0));
  final board = RRect.fromRectAndRadius(const Rect.fromLTWH(110, 70, 580, 460), const Radius.circular(18));
  c.drawRRect(board.shift(const Offset(0, 10)), Paint()..color = const Color(0x33000000));
  c.drawRRect(board, Paint()..color = const Color(0xFF2F3B36));
  c.drawRRect(board, Paint()..style = PaintingStyle.stroke..strokeWidth = 14..color = const Color(0xFF8A5A2B));
  final chalk = Paint()..color = const Color(0xFFF1EEE6)..strokeWidth = 7..strokeCap = StrokeCap.round;
  for (var i = 0; i < 5; i++) {
    final y = 160.0 + i * 72;
    c.drawLine(Offset(170, y), Offset(170 + 210.0 + (i * 37 % 90), y), chalk);
    c.drawLine(Offset(560, y), Offset(630, y), chalk);
  }
  c.drawLine(const Offset(170, 112), const Offset(420, 112), chalk..strokeWidth = 11);
  final img = await rec.endRecording().toImage(w.toInt(), h.toInt());
  final png = await img.toByteData(format: ui.ImageByteFormat.png);
  img.dispose();
  return png!.buffer.asUint8List();
}).then((b) => b!);

/// A [SavedWorld] that also keeps the photos and documents saved: the upload
/// the sheet makes first, then the thing that names it.
class SavedWorldB extends SavedWorld {
  SavedWorldB({super.mine, super.business, super.passkeys});

  /// The uploads made, by file id.
  final Map<String, Map<String, dynamic>> uploads = {};

  @override
  Future<http.Response?> also(http.Request req) async {
    final p = req.url.path;
    if (req.method == 'POST' && (p == '/v1/me/saved/uploads' || p == '/v1/saved/uploads')) {
      final id = '0192e2e0-0000-7000-8000-00000000f${uploads.length + 1}';
      final up = {'file': id, 'name': 'price-board.png', 'type': 'image/png', 'size': 184000};
      uploads[id] = up;
      return SavedWorld.json({'upload': up}, 201);
    }
    final r = await super.also(req);
    if (r != null && req.method == 'POST' && (p == '/v1/me/saved' || p == '/v1/saved') && r.statusCode == 201) {
      // A file's thing: its hint is the file, and its details name it.
      final b = jsonDecode(req.body) as Map<String, dynamic>;
      if (b['kind'] == 'file') {
        final file = '${(b['details'] as Map)['file']}';
        final up = uploads[file];
        final list = listOf(p.startsWith('/v1/me'));
        final x = list.last;
        if (up != null) {
          (x['details'] as Map)
            ..['file'] = file
            ..['file_name'] = up['name']
            ..['file_type'] = up['type']
            ..['file_size'] = up['size'];
          x['hint'] = 'Photo · 180 KB';
          return SavedWorld.json({'saved': x}, 201);
        }
      }
    }
    return r;
  }
}

// ---- the business's Taskiem chat, with its tools (invoices, orders): the
// recorded answers of film_ada_ep45_world.dart under Bisi's Bakes, and the
// saved-things routes of the world on top.

/// Tolu Bankole, a customer Bisi saved: a person with a phone and an email.
Map<String, dynamic> toluPerson({String owner = 'mine'}) => savedThing('m-tolu', owner, 'person', 'tolu', 'Tolu Bankole', '08031234567', {
  'phone': '08031234567',
  'email': 'tolu@example.com',
});

/// Bisi's Taskiem chat (the business's), the tools on, on [ada]'s answers and [w]'s saved things.
Future<void> pumpBisiTaskiem(WidgetTester t, SavedWorld w, AdaWorld ada, {TkMode mode = TkMode.light}) async {
  await t.pumpWidget(const SizedBox());
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final f = Fixture('chat-tools');
  final prefs = Prefs(MemoryKeyStore());
  await t.runAsync(prefs.load);
  final auth = f.auth(also: (req) async => await w.also(req) ?? await ada.answer(req));
  final me = f.json('/v1/me');
  me['tenant_name'] = 'Bisi’s Bakes';
  me['user'] = {'id': 'u1', 'name': 'Bisi Oladipo', 'email': 'bisi@bisisbakes.example'};
  me['permissions'] = {...((me['permissions'] as List?) ?? const []).cast<String>(), 'saved.manage', 'money.pay', 'invoice.manage'}.toList();
  auth.me = Me.fromJson(me);
  final chats = ChatsData(auth, now: () => f.at, prefs: prefs)..load();
  await t.pumpWidget(TaskiemApp(mode: mode, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
  await bisiLoad(t);
  await t.pump(const Duration(seconds: 1));
}

/// Bisi's phone for the business: Chats, Today, Wallet, Orders (the bar), the
/// Wallet's answers of Money and stock, Ada's invoices as recorded, and
/// [w]'s saved things on top. Bisi's Bakes, Bisi who owns it and may pay.
({Auth auth, Widget home}) bisiPhone(Fixture f, SavedWorld w, AdaWorld ada, {Future<http.Response?> Function(http.Request req)? also}) {
  final p = adaPhone(f, also: (req) async => await also?.call(req) ?? await w.also(req) ?? await ada.answer(req));
  final me = Map<String, dynamic>.from(f.json('/v1/me'));
  me['tenant_name'] = 'Bisi’s Bakes';
  me['permissions'] = {...(me['permissions'] as List).cast<String>(), 'money.pay', 'money.pay.batch', 'saved.manage', 'invoice.manage', 'storefront.manage'}.toList();
  me['user'] = {...(me['user'] as Map<String, dynamic>), 'name': 'Bisi Oladipo', 'email': 'bisi@bisisbakes.example', 'phone': '+2348031230000'};
  p.auth.me = Me.fromJson(me);
  return (auth: p.auth, home: p.home);
}

// ---- the phone's passkey, held until the film lets it answer

/// The phone's passkey: waits on [gate] (so the film can draw the phone's
/// own prompt while it waits), then answers, or is put away when [cancel].
class GatePasskeys implements PasskeyPlatform {
  Completer<void>? gate;
  bool cancel = false;
  @override
  Future<bool> available() async => true;
  @override
  Future<Map<String, dynamic>> create(Map<String, dynamic> publicKey) async => {'id': 'new', 'rawId': 'new', 'type': 'public-key', 'response': {'clientDataJSON': 'c', 'attestationObject': 'a'}};
  @override
  Future<Map<String, dynamic>> get(Map<String, dynamic> publicKey) async {
    await gate?.future;
    if (cancel) throw const PasskeyCancelled();
    return {'id': 'k1', 'rawId': 'k1', 'type': 'public-key', 'response': {'clientDataJSON': 'c', 'authenticatorData': 'd', 'signature': 's'}};
  }
}

/// Puts a [GatePasskeys] in the phone until the test ends.
GatePasskeys gatePasskeys() {
  final was = passkeys;
  final g = GatePasskeys();
  passkeys = g;
  addTearDown(() => passkeys = was);
  return g;
}

/// The bakery's list on a phone of someone who may [manage] its saved things
/// (Bisi, the owner) or may not (Dami, who works there): the same Settings ›
/// Saved things, Chats › ⋯ › Settings as pumpBisiBusiness, with that person's
/// rights and, for one who may not change them, rows that cannot be changed.
Future<Auth> pumpBakery(WidgetTester t, SavedWorld w, {required bool manage, TkMode mode = TkMode.light}) async {
  await t.pumpWidget(const SizedBox()); // the last phone put away, with its pages
  final f = Fixture('chats');
  final auth = f.auth(also: (req) async => w.also(req));
  final me = f.json('/v1/me');
  me['tenant_name'] = 'Bisi’s Bakes';
  me['user'] = manage
      ? {'id': 'u1', 'name': 'Bisi Oladipo', 'email': 'bisi@bisisbakes.example'}
      : {'id': 'u2', 'name': 'Dami Salako', 'email': 'dami@bisisbakes.example'};
  me['roles'] = [manage ? 'owner' : 'staff'];
  final perms = ((me['permissions'] as List?) ?? const []).cast<String>().where((p) => p != 'saved.manage').toList();
  me['permissions'] = [...perms, if (manage) 'saved.manage'];
  auth.me = Me.fromJson(me);
  final prefs = Prefs(MemoryKeyStore());
  await prefs.load();
  final chats = ChatsData(auth, now: () => f.at, prefs: prefs);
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
  return auth;
}
