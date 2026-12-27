// A photo in a chat, as WhatsApp's (docs/spec/mobile-app-look.md, "A photo in
// a chat"): it fills its bubble, a thin edge of the bubble's colour round it,
// the bubble as wide as the photo and its words under it in the same width.
// With no words the time and the ticks are on the photo, over a soft shade.

import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../theme/theme.dart';

/// The bubble's own colour round its photo.
const photoEdge = 3.0;

/// How wide a photo's bubble is in a chat [row] wide.
double photoBubble(double row) => (row * 0.75).clamp(0.0, 320.0);

/// The photo in its bubble, [width] wide: as tall as it is, a very tall one
/// (a phone's screen, a form) showing its top, a very wide one its middle.
Size photoSize(Size natural, double width) => Size(width, width * (natural.height / natural.width).clamp(0.4, 1.28));

/// How far the words over and under a photo are from its sides, so they
/// start where every bubble's do (12).
const photoWords = EdgeInsets.symmetric(horizontal: 12 - photoEdge);

/// The photo's corners inside a bubble's [radius]: under words, its own.
BorderRadius photoCorners(BorderRadius radius, {required bool words}) {
  Radius inside(Radius r) => Radius.circular(math.max(0, r.x - photoEdge));
  final top = inside(radius.topLeft);
  return BorderRadius.only(
    topLeft: top,
    topRight: inside(radius.topRight),
    bottomLeft: words ? top : inside(radius.bottomLeft),
    bottomRight: words ? top : inside(radius.bottomRight),
  );
}

/// The time and ticks in it are on a photo: white, whatever the bubble.
class OnPhoto extends InheritedWidget {
  const OnPhoto({super.key, required super.child});

  static bool of(BuildContext context) => context.dependOnInheritedWidgetOfExactType<OnPhoto>() != null;

  @override
  bool updateShouldNotify(OnPhoto old) => false;
}

/// A message's time and ticks, in [meta]; in white where they are on a photo.
class StampInk extends StatelessWidget {
  const StampInk({super.key, required this.meta, required this.builder});
  final Color meta;
  final Widget Function(Color meta) builder;

  @override
  Widget build(BuildContext context) => builder(OnPhoto.of(context) ? TkPhotoInk.words : meta);
}

abstract final class TkPhotoInk {
  static const words = Color(0xFFFFFFFF);

  /// The read ticks: the chat's blue, the dark look's on a photo's shade.
  static Color read(BuildContext context) => OnPhoto.of(context) ? tkDark.chatTickRead : TkTheme.tokens(context).chatTickRead;

  /// The mark of a message that did not go.
  static Color danger(BuildContext context) => OnPhoto.of(context) ? tkDark.danger : TkTheme.tokens(context).danger;
}

/// The time and ticks on a photo's foot, over a shade that keeps them
/// readable on any picture.
class PhotoStamp extends StatelessWidget {
  const PhotoStamp({super.key, required this.stamp, required this.corners});
  final Widget stamp;
  final BorderRadius corners;

  @override
  Widget build(BuildContext context) => IgnorePointer(
    child: Container(
      constraints: const BoxConstraints(minHeight: 46),
      alignment: Alignment.bottomRight,
      padding: const EdgeInsets.fromLTRB(11, 20, 11, 6),
      decoration: BoxDecoration(
        borderRadius: BorderRadius.only(bottomLeft: corners.bottomLeft, bottomRight: corners.bottomRight),
        gradient: const LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter, colors: [Color(0x00000000), Color(0x99000000)]),
      ),
      child: OnPhoto(child: stamp),
    ),
  );
}
