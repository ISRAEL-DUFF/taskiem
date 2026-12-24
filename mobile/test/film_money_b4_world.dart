// Money and stock, Episode 4 (Where the money went): the shared set-up of
// the Taskiem chat for Ada, and the stand-in server's answers the films use.

import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;

http.Response okJson(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});

/// Lets what the app waits for (answers from the stand-in server) arrive.
Future<void> loadAll(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}
