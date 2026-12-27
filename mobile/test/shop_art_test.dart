// The drawing a shop's item gets while it has no photo: never more than the
// item's own name says it is.

import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/shop_art.dart';

void main() {
  test('food by its name; meat and swallow only where the name says so', () {
    const drawn = {
      'Jollof rice': 'jollof',
      'Jollof rice & chicken': 'jollof-meat',
      'Party JOLLOF, turkey': 'jollof-meat',
      'Fried rice': 'fried-rice',
      'Fried rice & turkey': 'fried-rice-meat',
      'Egusi soup': 'soup',
      'Egusi soup & pounded yam': 'soup-swallow',
      'Small chops platter': 'bites',
      'Puff-puff': 'bites',
      'Chapman': 'drink-red',
      'Zobo': 'drink-dark',
    };
    for (final e in drawn.entries) {
      expect(shopArt(e.key)?.file, e.value, reason: e.key);
      expect(File('assets/shop/${e.value}.svg').existsSync(), isTrue, reason: e.value);
    }
  });

  test('what is not that plate keeps its letter', () {
    for (final n in ['Ground egusi', 'Egusi 500g', 'Zobo leaves', 'Jollof spice', 'Jollof spaghetti', 'Ankara gown', 'Yam', 'iPhone 13', 'Chicken', '']) {
      expect(shopArt(n), isNull, reason: n);
    }
  });
}
