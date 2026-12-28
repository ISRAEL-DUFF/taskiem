// The screenshot tests (mobile/CLAUDE.md, "When a screen is done"): how the
// app's redesigned screens look, kept as pictures in test/looks/ and
// compared on every run, so a change that spoils a screen's look fails.
//
// A test calls `await looks(t, 'name')` where its screen is as a person
// would see it, with the test's own data. The screen is taken in the theme
// the test shows, then the app is switched to the other theme, taken again,
// and switched back, so the test carries on as before: every picture is
// checked light and dark.
//
// After a change to a screen's look made on purpose, write its pictures
// again and look at them before committing:
//
//   flutter test --update-goldens test/today_tab_test.dart
//
// The pictures are lossless WebP: a third of the size of PNG and the same to
// the pixel. Every version of a picture stays in the repository's history,
// so one that has not changed is left as it is, not written again.
//
// Pictures are compared on Linux only (the CI's machine; macOS draws text
// with its own engine), as the parity test is. A pixel counts as different
// when any of its colours is more than a shade off, and a screen fails when
// more than [looksAllowed] pixels differ. On a failure
// the kept picture, the new one and one marking what differs are written to
// build/looks/, as PNG.

import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:flutter/foundation.dart' show listEquals;
import 'package:flutter/rendering.dart' show OffsetLayer, RenderParagraph;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:image/image.dart' as img;
import 'package:taskiem/kit/mobile.dart' show TkListRow;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

/// How many pixels may differ: a stray one or two. The same screen drawn
/// again differs by none; one letter added to a row's title, by 54.
const looksAllowed = 8;

/// The tallest picture kept: a long page is kept to its first screens.
const _tallest = 2000.0;

/// Takes the screen as it is now, in both themes, and compares each with
/// its picture in test/looks/ (or writes it, with --update-goldens). The
/// test's root widget must be the [TaskiemApp] it pumped.
Future<void> looks(WidgetTester t, String name) async {
  if (siteDir != null) return shot(t, name);
  final app = t.widget<TaskiemApp>(find.byType(TaskiemApp).first);
  final first = app.mode;
  final other = first == TkMode.light ? TkMode.dark : TkMode.light;
  final shadows = debugDisableShadows;
  // Shadows as the app draws them (flutter_test makes them solid otherwise).
  debugDisableShadows = false;
  try {
    await _settle(t);
    _fewWords(t, name);
    await _check(t, '$name-${first.name}');
    await t.pumpWidget(_withMode(app, other));
    await _settle(t);
    await _check(t, '$name-${other.name}');
  } finally {
    await t.pumpWidget(_withMode(app, first));
    await _settle(t);
    debugDisableShadows = shadows;
  }
}

TaskiemApp _withMode(TaskiemApp a, TkMode mode) => TaskiemApp(
      key: a.key,
      mode: mode,
      home: a.home,
      auth: a.auth,
      unlocker: a.unlocker,
      prefs: a.prefs,
      notify: a.notify,
      links: a.links,
      now: a.now,
    );

/// Long enough for what rises in and counts up to finish; not
/// pumpAndSettle, which a shimmer or a typing dot would never let end.
Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 4; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 20)));
    await t.pump(const Duration(milliseconds: 500));
  }
}

/// Store listings (mobile/README.md, "Releasing to Google Play"): with
/// STORE_DIR set, each screen is also written there at a phone's sharpness
/// (three pixels to a point), not compared with anything.
Future<void> _store(WidgetTester t, String name) async {
  final dir = Platform.environment['STORE_DIR'];
  if (dir == null || dir.isEmpty) return;
  await t.runAsync(() async {
    final view = t.binding.renderViews.first;
    final size = view.paintBounds;
    // ignore: invalid_use_of_protected_member
    final layer = view.debugLayer! as OffsetLayer;
    final image = await layer.toImage(Rect.fromLTWH(0, 0, size.width, size.height.clamp(0, _tallest)), pixelRatio: 3);
    final png = await image.toByteData(format: ui.ImageByteFormat.png);
    Directory(dir).createSync(recursive: true);
    File('$dir/$name.png').writeAsBytesSync(png!.buffer.asUint8List());
  });
}

Future<void> _check(WidgetTester t, String name) async {
  await _store(t, name);
  final file = File('test/looks/$name.webp');
  final shot = (await t.runAsync(() async {
    final view = t.binding.renderViews.first;
    final size = view.paintBounds;
    final bounds = Rect.fromLTWH(0, 0, size.width, size.height.clamp(0, _tallest));
    // ignore: invalid_use_of_protected_member
    final layer = view.debugLayer! as OffsetLayer;
    return _pixels(await layer.toImage(bounds));
  }))!;
  final kept = !file.existsSync()
      ? null
      : await t.runAsync(() async {
          final codec = await ui.instantiateImageCodec(file.readAsBytesSync());
          return _pixels((await codec.getNextFrame()).image);
        });
  final same = kept != null && kept.w == shot.w && kept.h == shot.h;
  if (autoUpdateGoldenFiles) {
    if (same && listEquals(kept.rgba, shot.rgba)) return;
    file.parent.createSync(recursive: true);
    file.writeAsBytesSync(img.encodeWebP(_image(shot)));
    return;
  }
  if (!Platform.isLinux) return;
  expect(kept, isNotNull, reason: 'no picture for $name in test/looks/: write it with `flutter test --update-goldens <this test>`, and look at it');
  final marks = same ? Uint8List.fromList(shot.rgba) : null;
  final n = same ? _differs(shot.rgba, kept.rgba, shot.w, shot.h, marks!) : shot.w * shot.h;
  if (n > looksAllowed) {
    final out = Directory('build/looks')..createSync(recursive: true);
    void write(String which, _Pixels p) => File('${out.path}/$name-$which.png').writeAsBytesSync(img.encodePng(_image(p)));
    write('new', shot);
    write('kept', kept!);
    if (marks != null) write('differs', (rgba: marks, w: shot.w, h: shot.h));
  }
  expect(
    n,
    lessThanOrEqualTo(looksAllowed),
    reason: same
        ? '$name looks different from its picture ($n pixels); see build/looks/. '
            'If the change is meant, write the picture again with --update-goldens and look at it.'
        : '$name is a different size (${shot.w}×${shot.h}, its picture ${kept!.w}×${kept.h}); see build/looks/',
  );
}

/// A picture's pixels, not premultiplied, as the files keep them.
typedef _Pixels = ({Uint8List rgba, int w, int h});

Future<_Pixels> _pixels(ui.Image image) async =>
    (rgba: (await image.toByteData(format: ui.ImageByteFormat.rawStraightRgba))!.buffer.asUint8List(), w: image.width, h: image.height);

img.Image _image(_Pixels p) => img.Image.fromBytes(width: p.w, height: p.h, bytes: p.rgba.buffer, bytesOffset: p.rgba.offsetInBytes, numChannels: 4);

/// How many pixels differ by more than a shade in any colour;
/// each one painted red in [marks]. The same engine drew both pictures, so
/// nothing near is let pass, as it is between the web and the app.
int _differs(Uint8List a, Uint8List b, int w, int h, Uint8List marks) {
  var n = 0;
  for (var k = 0; k < w * h * 4; k += 4) {
    if ((a[k] - b[k]).abs() > 8 || (a[k + 1] - b[k + 1]).abs() > 8 || (a[k + 2] - b[k + 2]).abs() > 8) {
      n++;
      marks
        ..[k] = 255
        ..[k + 1] = 0
        ..[k + 2] = 0
        ..[k + 3] = 255;
    }
  }
  return n;
}


/// Premium (docs/spec/mobile-app-look.md, "Premium: fewer words"): a row's
/// line is one short line, never cut with "…" (a cut line hides what the
/// page shows). More goes at the row's end
/// (`amountSub:`). With DENSE_OUT set, the rows over are written there
/// rather than failing (to list the work).
void _fewWords(WidgetTester t, String name) {
  final over = <String>[];
  for (final e in find.byType(TkListRow, skipOffstage: false).evaluate()) {
    final sub = (e.widget as TkListRow).sub;
    if (sub.isEmpty) continue;
    var cut = false;
    void walk(Element x) {
      final r = x.renderObject;
      if (x.widget is RichText && r is RenderParagraph && (x.widget as RichText).text.toPlainText() == sub && r.didExceedMaxLines) cut = true;
      x.visitChildren(walk);
    }
    e.visitChildren(walk);
    if (cut) over.add(sub);
  }
  if (over.isEmpty) return;
  final out = Platform.environment['DENSE_OUT'];
  if (out != null) {
    File(out).writeAsStringSync(over.map((x) => '$name\t${x.replaceAll('\n', ' / ')}\n').join(), mode: FileMode.append);
    return;
  }
  fail('$name: a row’s line is cut (put the rest at the row’s end, amountSub:):\n${over.join('\n')}');
}

final siteDir = Platform.environment['SITE_DIR'];
Future<void> shot(WidgetTester t, String name, {bool dark = true}) async {
  final app = t.widget<TaskiemApp>(find.byType(TaskiemApp).first);
  final first = app.mode;
  phoneView(t);
  debugDisableShadows = false;
  try {
    for (final m in dark ? [first, first == TkMode.light ? TkMode.dark : TkMode.light] : [first]) {
      if (m != first) await t.pumpWidget(_withMode(app, m));
      await _settle(t);
      await t.runAsync(() async {
        final view = t.binding.renderViews.first;
        // ignore: invalid_use_of_protected_member
        final layer = view.debugLayer! as OffsetLayer;
        final image = await layer.toImage(const Rect.fromLTWH(0, 0, 390, 844), pixelRatio: 3);
        final png = await image.toByteData(format: ui.ImageByteFormat.png);
        File('$siteDir/$name-${m.name}.png').writeAsBytesSync(png!.buffer.asUint8List());
      });
    }
  } finally {
    if (dark) await t.pumpWidget(_withMode(app, first));
    debugDisableShadows = true;
  }
}
void phoneView(WidgetTester t) {
  t.view.devicePixelRatio = 1;
  t.view.physicalSize = const Size(390, 844);
  t.view.padding = const FakeViewPadding(top: 54, bottom: 26);
  t.view.viewPadding = const FakeViewPadding(top: 54, bottom: 26);
}
