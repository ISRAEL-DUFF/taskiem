// The arc's layout by spacing (the founder's demo, 10 December 2026;
// docs/spec/mobile-app-look.md, "Attach's and Send's arcs"): up to five
// items sit about 78 px apart along the arc, centred on its middle angle,
// on a tighter radius for a few; six or more are two rows. Nothing runs
// off a narrow phone.

import 'dart:math' as math;

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/arc_menu.dart';
import 'package:taskiem/kit/fab.dart';

import 'support.dart' show loadFonts;

double _angle(Offset o) => math.atan2(-o.dy, o.dx) * 180 / math.pi;

/// The distance along the arc between two items on one radius.
double _along(Offset a, Offset b) {
  final r = a.distance;
  var d = (_angle(a) - _angle(b)).abs();
  if (d > 180) d = 360 - d;
  return r * d * math.pi / 180;
}

/// Short words ("Photo", "Talk"), which never reach the next disc.
const _short = [30.0, 30.0, 30.0, 30.0, 30.0, 30.0, 30.0, 30.0];

/// An item as drawn: its disc, and its words under it.
List<Rect> _drawn(Offset o, double w) => [
  Rect.fromCenter(center: o, width: tkArcDisc, height: tkArcDisc),
  Rect.fromLTWH(o.dx - w / 2, o.dy + tkArcDisc / 2 + 6, w, tkArcLabelHeight),
];

void main() {
  setUpAll(loadFonts);

  test('up to five: neighbours 78 apart along the arc, centred on its middle angle', () {
    for (final n in [2, 3, 4, 5]) {
      final s = tkArcSpots(n, from: 176, to: 4, most: 200, words: _short);
      expect(s, hasLength(n));
      final r = n <= 3 ? 104.0 : (n == 4 ? 116.0 : 132.0);
      for (final o in s) {
        expect(o.distance, closeTo(r, 0.01), reason: '$n items: radius $r');
      }
      for (var i = 1; i < n; i++) {
        expect(_along(s[i - 1], s[i]), closeTo(tkArcGap, 0.01), reason: '$n items: spacing');
        expect(s[i].dx, greaterThan(s[i - 1].dx), reason: 'left to right');
      }
      final mid = (_angle(s.first) + _angle(s.last)) / 2;
      expect(mid, closeTo(90, 0.01), reason: '$n items: centred on 90°');
      expect(s.first.dx + s.last.dx, closeTo(0, 0.01));
    }
  });

  test('long words: spread further where they would meet the next disc, never closer than 78', () {
    for (final n in [2, 3, 4, 5]) {
      // Send's narrower downward arc holds three (its most), Attach's up to five.
      for (final (from, to, most) in [(176.0, 4.0, 132.0), if (n <= 3) (-165.0, -15.0, 118.0)]) {
        final s = tkArcSpots(n, from: from, to: to, most: most, words: List.filled(n, tkArcItemWidth));
        final boxes = [for (final o in s) _drawn(o, tkArcItemWidth)];
        for (var i = 0; i < n; i++) {
          if (i > 0) expect(_along(s[i - 1], s[i]), greaterThanOrEqualTo(tkArcGap - 0.01));
          for (var j = i + 1; j < n; j++) {
            for (final a in boxes[i]) {
              for (final b in boxes[j]) {
                expect(a.overlaps(b), isFalse, reason: '$n items at $from→$to: $i and $j apart');
              }
            }
          }
        }
        expect((_angle(s.first) + _angle(s.last)) / 2, closeTo((from + to) / 2, 0.01), reason: 'still centred');
      }
    }
  });

  test('one item sits at the middle angle; none is nothing', () {
    expect(tkArcSpots(0), isEmpty);
    final one = tkArcSpots(1, from: 176, to: 4, most: 200).single;
    expect(_angle(one), closeTo(90, 0.01));
    expect(one.distance, closeTo(104, 0.01));
  });

  test('three no longer span the whole arc', () {
    final s = tkArcSpots(3, from: 176, to: 4, most: 118, words: _short);
    final span = _angle(s.first) - _angle(s.last);
    expect(span, lessThan(100), reason: 'compact: was 172°');
    expect(span, closeTo(2 * tkArcGap / 104 * 180 / math.pi, 0.01));
  });

  test('the radius is never above the caller\'s most', () {
    final s = tkArcSpots(5, from: 168, to: 12, most: 128, words: _short);
    for (final o in s) {
      expect(o.distance, closeTo(128, 0.01));
    }
    for (var i = 1; i < 5; i++) {
      expect(_along(s[i - 1], s[i]), closeTo(tkArcGap, 0.01));
    }
  });

  test('the span is capped at from–to: a corner arc keeps its direction, its radius grown to keep them apart', () {
    final s = tkArcSpots(4, from: tkFabArcFrom, to: tkFabArcTo, most: tkFabArcRadius, words: _short);
    expect(_angle(s.first), closeTo(tkFabArcFrom, 0.01), reason: 'starts on the left');
    expect(_angle(s.last), closeTo(tkFabArcTo, 0.01), reason: 'ends straight up');
    for (var i = 1; i < 4; i++) {
      expect(_along(s[i - 1], s[i]), greaterThanOrEqualTo(tkArcGap - 0.01));
      for (final a in _drawn(s[i - 1], 30)) {
        for (final b in _drawn(s[i], 30)) {
          expect(a.overlaps(b), isFalse, reason: 'the words clear of the next disc');
        }
      }
    }
    expect(s.first.distance, lessThanOrEqualTo(tkFabArcRadius));
  });

  test('a downward arc (Send) fans left to right under its centre', () {
    final s = tkArcSpots(3, from: -165, to: -15, most: 118);
    for (var i = 1; i < 3; i++) {
      expect(s[i].dx, greaterThan(s[i - 1].dx));
    }
    for (final o in s) {
      expect(o.dy, greaterThan(0), reason: 'under the centre');
    }
    expect(_angle(s[1]), closeTo(-90, 0.01));
    expect(s[1].dy, greaterThan(s[0].dy), reason: 'the middle one lowest');
  });

  test('six or more: two rows, the outer of half and one more at 150 from 156° to 24°, the inner at 62 nudged out', () {
    for (final n in [6, 7]) {
      final s = tkArcSpots(n, from: 176, to: 4, most: 118, words: _short);
      final outer = (n / 2).ceil() + 1;
      for (var i = 0; i < outer; i++) {
        expect(s[i].distance, closeTo(150, 0.01), reason: '$n: outer $i');
      }
      expect(_angle(s[0]), closeTo(156, 0.01));
      expect(_angle(s[outer - 1]), closeTo(24, 0.01));
      final inner = s.sublist(outer);
      expect(inner, hasLength(n - outer));
      for (final o in inner) {
        expect((o - const Offset(0, -6)).distance, closeTo(61, 1.01), reason: '$n: inner, about 62, 6 px up');
      }
      expect(_angle(inner.first - const Offset(0, -6)), closeTo(140, 0.01));
      expect(_angle(inner.last - const Offset(0, -6)), closeTo(40, 0.01));
    }
  });

  test('two rows downward: mirrored, the inner row nudged down', () {
    final s = tkArcSpots(6, from: -165, to: -15, words: _short);
    for (final o in s) {
      expect(o.dy, greaterThan(0));
    }
    expect(_angle(s[0]), closeTo(-156, 0.01));
    expect(_angle(s[3]), closeTo(-24, 0.01));
    expect((s[4] - const Offset(0, 6)).distance, closeTo(61, 1.01));
  });

  test('two rows on a narrow phone, a business chat\'s words: the inner row brought in, nothing over anything', () {
    const labels = ['Photo', 'Camera', 'Document', 'Order', 'Invoice them', 'Make an offer', 'Saved'];
    final widths = [for (final l in labels) tkArcLabelWidth(l)];
    for (final width in [360.0, 390.0]) {
      for (final n in [6, 7]) {
        final w = widths.sublist(7 - n);
        final s = tkArcSpots(n, from: 176, to: 4, most: 132, width: width, centre: width / 2, words: w);
        final boxes = [for (final (i, o) in s.indexed) _drawn(o, w[i])];
        for (var i = 0; i < n; i++) {
          for (var j = i + 1; j < n; j++) {
            for (final a in boxes[i]) {
              for (final b in boxes[j]) {
                expect(a.overlaps(b), isFalse, reason: '$n on $width: $i and $j');
              }
            }
          }
        }
      }
    }
  });

  test('nothing off a 360-wide screen (or a 340), centred or from a corner', () {
    for (final width in [340.0, 360.0]) {
      for (final n in [1, 2, 3, 4, 5, 6, 7, 8]) {
        for (final (from, to, most, centre) in [
          (176.0, 4.0, 118.0, width / 2),
          (168.0, 12.0, 128.0, width / 2),
          (-165.0, -15.0, 118.0, width / 2),
          (tkFabArcFrom, tkFabArcTo, tkFabArcRadius, width - 16 - 28),
        ]) {
          final s = tkArcSpots(n, from: from, to: to, most: most, width: width, centre: centre);
          for (final o in s) {
            final x = centre + o.dx;
            expect(x - tkArcItemWidth / 2, greaterThanOrEqualTo(-0.01), reason: '$n at $from→$to on $width');
            expect(x + tkArcItemWidth / 2, lessThanOrEqualTo(width + 0.01), reason: '$n at $from→$to on $width');
          }
        }
      }
    }
  });

  test('a compact arc is not shrunk needlessly on a narrow phone', () {
    // Three items reach far less wide than the whole 176°→4°: on 360 they
    // keep their 104.
    final s = tkArcSpots(3, from: 176, to: 4, most: 118, width: 360, centre: 180, words: _short);
    for (final o in s) {
      expect(o.distance, closeTo(104, 0.01));
    }
  });
}
