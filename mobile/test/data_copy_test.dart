// A copy of the person's own data (docs/runbooks/data-requests.md): a
// fresh proof, then one file, whole, handed to the phone and forgotten.

import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/data_copy.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'my_chats_test.dart' show answer, drain, phone, press, settle, typeIn;
import 'support.dart' show loadFonts;
import 'you_stage3_test.dart' show you;

void main() {
  setUpAll(loadFonts);

  testWidgets('a code, then the file is handed to the phone and forgotten', (t) async {
    phone(t);
    final dir = Directory.systemTemp.createTempSync('copy');
    dataCopyDir = () async => dir;
    final given = <(String, List<int>)>[];
    final was = handOffCopy;
    handOffCopy = (f, _) async => given.add((f.path, f.readAsBytesSync()));
    addTearDown(() {
      handOffCopy = was;
      dir.deleteSync(recursive: true);
    });
    final api = you();
    api.routes['POST /v1/me/data-copy/start'] = (_) => answer({'sent_via': 'whatsapp', 'expires_in': 600}, 202);
    var tries = 0;
    api.routes['POST /v1/me/data-copy'] = (_) => ++tries == 1 ? answer({'error': 'That code is not right.', 'code_wrong': true}, 401) : answer({'url': '/v1/me/data-copy/abc', 'expires_in': 1800}, 201);
    api.routes['GET /v1/me/data-copy/abc'] = (_) => http.Response.bytes([80, 75, 3, 4], 200, headers: {'content-type': 'application/zip'});
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: DataCopyScreen(auth: api.auth())));
    await settle(t);
    await looks(t, 'you-copy');
    await expectPressable(t);
    await press(t, find.textContaining('Send a code to'));
    await typeIn(t, find.byKey(const ValueKey('copy-code')), '111111');
    await press(t, find.text('Get my copy'));
    expect(find.text('That code is not right.'), findsOneWidget);
    await typeIn(t, find.byKey(const ValueKey('copy-code')), '123456');
    await press(t, find.text('Get my copy'));
    expect(api.body(api.sent('POST', '/v1/me/data-copy').last), {'code': '123456'});
    expect(find.text('Your copy is ready'), findsOneWidget);
    await looks(t, 'you-copy-ready');
    await t.runAsync(() async {
      await t.tap(find.text('Download your copy'));
      for (var i = 0; i < 50 && given.isEmpty; i++) {
        await Future<void>.delayed(const Duration(milliseconds: 20));
      }
    });
    await settle(t);
    expect(given.single.$1, endsWith('.zip'));
    expect(given.single.$2, [80, 75, 3, 4]);
    // Left: nothing of it stays.
    await t.pumpWidget(const SizedBox());
    expect(dir.listSync(), isEmpty);
    await drain(t);
  });

  testWidgets('a link too old is said', (t) async {
    phone(t);
    final api = you();
    api.routes['POST /v1/me/data-copy'] = (_) => answer({'url': '/v1/me/data-copy/abc', 'expires_in': 1800}, 201);
    api.routes['GET /v1/me/data-copy/abc'] = (_) => answer({'error': 'This link has expired. Ask for a new copy in Settings.'}, 404);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: DataCopyScreen(auth: api.auth())));
    await settle(t);
    await press(t, find.text('Use my password'));
    await press(t, find.text('Get my copy'));
    expect(find.text('Type your password.'), findsOneWidget);
    await typeIn(t, find.byKey(const ValueKey('copy-password')), 'hunter22');
    await press(t, find.text('Get my copy'));
    await press(t, find.text('Download your copy'));
    await settle(t);
    expect(find.textContaining('This link has expired'), findsOneWidget);
    expect(find.text('Confirm it is you'), findsOneWidget);
    await drain(t);
  });
}
