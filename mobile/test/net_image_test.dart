// A picture on the web is read once while the app runs: shown again (a
// shop opened again, scrolled back) from what was read, never fetched
// all over again; one that cannot be read shows its placeholder.

import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/kit/api_image.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

// A 1×1 PNG.
final _png = Uint8List.fromList(const [
  0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00,
  0x00, 0x1F, 0x15, 0xC4, 0x89, 0x00, 0x00, 0x00, 0x0D, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9C, 0x63, 0xF8, 0xCF, 0xC0, 0xF0, 0x1F, 0x00, 0x05, 0x00, 0x01, 0xFF, 0x89, 0x99,
  0x3D, 0x1D, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82,
]);

void main() {
  testWidgets('read once, shown again without a second fetch; a missing one shows its placeholder', (t) async {
    var asked = 0;
    final client = MockClient((r) async {
      asked++;
      if (r.url.path.endsWith('gone.png')) return http.Response('', 404);
      return http.Response.bytes(_png, 200, headers: {'content-type': 'image/png'});
    });
    Widget shown(String url) => TaskiemApp(
      mode: TkMode.light,
      home: Center(child: NetImage(url: url, width: 40, height: 40, client: client, placeholder: const Text('P'))),
    );
    await t.pumpWidget(shown('https://p.store.test/a.png'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pump();
    expect(find.byType(Image), findsOneWidget);
    expect(asked, 1);
    // Opened again: from what was read.
    await t.pumpWidget(const SizedBox());
    await t.pumpWidget(shown('https://p.store.test/a.png'));
    await t.pump();
    expect(find.byType(Image), findsOneWidget);
    expect(asked, 1);
    // One that cannot be read: its placeholder.
    await t.pumpWidget(shown('https://p.store.test/gone.png'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pump();
    expect(find.text('P'), findsOneWidget);
  });
}
