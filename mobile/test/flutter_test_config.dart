// Every test file under test/: the motions that never end (a live dot's
// pulse) are off, so a screen settles (pumpAndSettle). test/motion_test.dart
// turns them on where it checks them. And this year is the one the tests' data
// is from, whatever year they run in.

import 'dart:async';

import 'package:taskiem/app/this_year.dart';
import 'package:taskiem/kit/motion.dart';

Future<void> testExecutable(FutureOr<void> Function() testMain) async {
  tkRepeatingMotion = false;
  testYear = 2026;
  await testMain();
}
