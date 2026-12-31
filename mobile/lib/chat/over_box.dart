// What floats over the message box: the list "@", "#" and "/" open, the
// tools "/" and a word find, and the shortcut a sentence opens. On paper,
// over the chat (nothing in it moves), as tall as there is room for between
// the box and the chat's head.

import 'package:flutter/widgets.dart';

import '../kit/keyboard.dart';
import '../theme/look.dart';
import '../theme/theme.dart';

/// Where the words start in the message box, past its tools button: what
/// rises from them (a shortcut, the tools "/" finds) starts by them.
const boxWordsAt = 56.0;

class OverBox extends StatefulWidget {
  const OverBox({super.key, this.left = 8, this.width, this.gap = 0, required this.child});

  /// From the screen's side, and how wide: to the other side by default.
  final double left;
  final double? width;

  /// Over the box's row, which has 8 of its own above it.
  final double gap;

  /// What is shown now; null for nothing.
  final Widget? child;

  /// The most one is tall here: between the chat's head and the box.
  static double roomOf(BuildContext context) {
    final h = MediaQuery.sizeOf(context).height, p = MediaQuery.viewPaddingOf(context);
    return (h - KeyboardRoom.heightOf(context) - p.top - 58 - 74 - 12).clamp(120.0, 440.0);
  }

  @override
  State<OverBox> createState() => _OverBoxState();
}

class _OverBoxState extends State<OverBox> {
  final _over = OverlayPortalController()..show();
  final _at = LayerLink();

  @override
  Widget build(BuildContext context) => OverlayPortal(
    controller: _over,
    overlayChildBuilder: (context) {
      final child = widget.child;
      if (child == null) return const SizedBox.shrink();
      return Positioned(
        left: 0,
        top: 0,
        child: CompositedTransformFollower(
          link: _at,
          showWhenUnlinked: false,
          targetAnchor: Alignment.topLeft,
          followerAnchor: Alignment.bottomLeft,
          offset: Offset(widget.left, -widget.gap),
          child: SizedBox(
            width: widget.width ?? MediaQuery.sizeOf(context).width - widget.left * 2,
            child: ConstrainedBox(constraints: BoxConstraints(maxHeight: OverBox.roomOf(context)), child: child),
          ),
        ),
      );
    },
    child: CompositedTransformTarget(link: _at, child: const SizedBox(width: double.infinity)),
  );
}

/// The paper it is on.
class OverPaper extends StatelessWidget {
  const OverPaper({super.key, this.padding = EdgeInsets.zero, required this.child});
  final EdgeInsets padding;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return Container(
      padding: padding,
      clipBehavior: Clip.antiAlias,
      decoration: BoxDecoration(
        color: TkPaperLook.of(context).paper,
        borderRadius: BorderRadius.circular(16),
        boxShadow: const [
          BoxShadow(color: Color(0x1A283228), offset: Offset(0, 1), blurRadius: 3),
          BoxShadow(color: Color(0x47283228), offset: Offset(0, 10), blurRadius: 26, spreadRadius: -8),
        ],
      ),
      foregroundDecoration: dark ? BoxDecoration(borderRadius: BorderRadius.circular(16), border: Border.all(color: TkPaperLook.of(context).seam, width: 0.8)) : null,
      child: child,
    );
  }
}

/// The light a bubble over the box casts (the shortcut's), in the light.
const tkBubbleShadows = [
  BoxShadow(color: Color(0x1F283228), offset: Offset(0, 1), blurRadius: 2.5),
  BoxShadow(color: Color(0x33283228), offset: Offset(0, 7), blurRadius: 18, spreadRadius: -6),
];
