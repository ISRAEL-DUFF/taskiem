// Attach, under the message box (the founder, 26 December 2026; docs/spec/
// mobile-app-look.md, "Attach"): where the keyboard sits, as the Tools tray,
// the box over it and the chat still in view. Photo, Camera, Document, then
// what the chat adds, four to a row, each in its colour on a white square.
// A press on the chat, the clip again, back, or a pull down puts it away; a
// tile puts it away, then does what it does.

import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/services.dart' show HapticFeedback;
import 'package:flutter/widgets.dart';

import '../kit/keyboard.dart';
import '../kit/motion.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'tools_tray.dart' show TrayItem, TrayRoom, TrayTile, trayNameSizes, trayTileSide;

/// The kinds of thing to attach, each in its colour (the theme's `attach*`
/// tokens, shared with the web's `--attach-*`).
enum AttachColour {
  photo,
  camera,
  document,
  saved,
  order,
  invoice,
  offer,
  send,
  bill;

  Color of(TkTokens t) => switch (this) {
    photo => t.attachPhoto,
    camera => t.attachCamera,
    document => t.attachDocument,
    saved => t.attachSaved,
    order => t.attachOrder,
    invoice => t.attachInvoice,
    offer => t.attachOffer,
    send => t.attachSend,
    bill => t.attachBill,
  };
}

/// One thing to attach: its words, its `b-…` icon, its colour, what it does.
class AttachItem {
  const AttachItem({required this.label, required this.icon, required this.colour, required this.onTap});
  final String label;
  final String icon;
  final AttachColour colour;
  final VoidCallback onTap;
}

/// How the tray goes: to the chat, to the keyboard coming in its place, or
/// to the Tools tray coming in its place.
enum AttachGoes { away, typing, tools }

class AttachTray extends StatefulWidget {
  const AttachTray({super.key, required this.items, required this.open, this.goes = AttachGoes.away, required this.bottom, required this.onClose});
  final List<AttachItem> items;
  final bool open;
  final AttachGoes goes;

  /// The phone's own bar's room, kept under the box; none where the Tools
  /// tray, under this one, keeps it.
  final double bottom;
  final VoidCallback onClose;

  @override
  State<AttachTray> createState() => _AttachTrayState();
}

class _AttachTrayState extends State<AttachTray> with TickerProviderStateMixin {
  late final _up = AnimationController(vsync: this);
  late final _wave = AnimationController(vsync: this, duration: const Duration(milliseconds: 560), value: 1);

  /// As it opened: nothing moves under the finger, nor as it goes.
  List<AttachItem> _items = const [];
  double _height = 200;
  double _keys = 0;
  bool _dragging = false;

  @override
  void didUpdateWidget(AttachTray old) {
    super.didUpdateWidget(old);
    if (widget.open != old.open) {
      widget.open ? _rise() : _fall();
    } else if (widget.goes != old.goes && !widget.open && _up.value > 0) {
      _fall();
    }
  }

  @override
  void dispose() {
    _up.dispose();
    _wave.dispose();
    super.dispose();
  }

  void _rise() {
    _items = widget.items;
    // The keyboard goes, and the tray is there behind it: the box moves
    // once, straight to its place.
    if (_keys > 0) _up.value = math.max(_up.value, (_keys / _height).clamp(0.0, 1.0));
    unawaited(HapticFeedback.selectionClick());
    if (tkStill(context)) {
      _up.value = 1;
      _wave.value = 1;
      return;
    }
    unawaited(_up.animateTo(1, duration: const Duration(milliseconds: 340), curve: Tk.ease));
    unawaited(_wave.forward(from: 0));
  }

  void _fall() {
    if (tkStill(context)) {
      _up.value = 0;
      return;
    }
    unawaited(switch (widget.goes) {
      // Once the keyboard has come up over it.
      AttachGoes.typing => _up.animateBack(0, duration: const Duration(milliseconds: 620), curve: const Interval(0.55, 1, curve: Tk.ease)),
      AttachGoes.tools => _up.animateBack(0, duration: const Duration(milliseconds: 340), curve: Tk.ease),
      AttachGoes.away => _up.animateBack(0, duration: const Duration(milliseconds: 240), curve: Curves.easeOutCubic),
    });
  }

  void _pull(DragUpdateDetails d) {
    _dragging = true;
    _up.value = (_up.value - d.delta.dy / _height).clamp(0.0, 1.0);
  }

  void _letGo(double speed) {
    if (!_dragging) return;
    _dragging = false;
    if (speed > 500 || (_up.value < 0.7 && speed > -300)) {
      widget.onClose();
    } else {
      unawaited(_up.animateTo(1, duration: const Duration(milliseconds: 260), curve: Tk.ease));
    }
  }

  static const _top = 16.0, _gap = 16.0, _name = 7.0;

  @override
  Widget build(BuildContext context) {
    _keys = KeyboardRoom.heightOf(context);
    final screen = MediaQuery.sizeOf(context);
    final scaler = MediaQuery.textScalerOf(context);
    final items = widget.open || _up.value > 0 ? _items : widget.items;
    final wide = (math.min(480.0, screen.width) - 28) / 4 - 6;
    final asked = [for (final x in items) TrayItem(key: x.label, title: x.label, icon: x.icon, colour: (_) => x.colour.of(TkTheme.tokens(context)), onTap: () => _press(x))];
    final sizes = trayNameSizes(context, asked, wide);
    // Each row as tall as its names: one line, or two.
    double lines(int i) {
      final p = TextPainter(
        text: TextSpan(text: asked[i].title, style: tkText(size: sizes[i], weight: 500, lineHeight: 1.2)),
        textDirection: TextDirection.ltr,
        textScaler: scaler,
        maxLines: 2,
      )..layout(maxWidth: wide);
      final h = p.height;
      p.dispose();
      return h;
    }

    final rows = [
      for (var r = 0; r * 4 < asked.length; r++)
        trayTileSide + _name + [for (var i = r * 4; i < math.min(asked.length, r * 4 + 4); i++) lines(i)].reduce(math.max),
    ];
    final foot = math.max(16.0, MediaQuery.viewPaddingOf(context).bottom + 4);
    final want = _top + rows.fold(0.0, (a, b) => a + b) + _gap * math.max(0, rows.length - 1) + foot;
    _height = math.min(want, math.max(200, screen.height * 0.56)).ceilToDouble();
    return TrayRoom(
      up: _up,
      open: widget.open,
      height: _height,
      keys: _keys,
      bar: widget.bottom > 0 ? widget.bottom : MediaQuery.paddingOf(context).bottom,
      kept: widget.bottom == 0,
      child: Semantics(
        container: true,
        label: 'Things to attach',
        explicitChildNodes: true,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          excludeFromSemantics: true,
          onVerticalDragUpdate: _pull,
          onVerticalDragEnd: (d) => _letGo(d.velocity.pixelsPerSecond.dy),
          onVerticalDragCancel: () => _letGo(0),
          child: ColoredBox(
            color: TkTrayLook.of(context).ground,
            child: Center(
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 480),
                child: SingleChildScrollView(
                  primary: false,
                  physics: want > _height ? const ClampingScrollPhysics() : const NeverScrollableScrollPhysics(),
                  padding: EdgeInsets.fromLTRB(14, _top, 14, foot),
                  child: Column(
                    children: [
                      for (var r = 0; r < rows.length; r++) ...[
                        if (r > 0) const SizedBox(height: _gap),
                        Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            for (var c = 0; c < 4; c++)
                              Expanded(child: r * 4 + c >= asked.length ? const SizedBox.shrink() : _rising(r, c, TrayTile(item: asked[r * 4 + c], nameSize: sizes[r * 4 + c], pop: kAlwaysCompleteAnimation))),
                          ],
                        ),
                      ],
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }

  void _press(AttachItem x) {
    widget.onClose();
    x.onTap();
  }

  /// A wave from the top left, as the Tools tray's.
  Widget _rising(int r, int c, Widget tile) {
    final start = (20 + (c + r * 1.5) * 26) / 560;
    final rise = Interval(start, start + 330 / 560, curve: const Cubic(0.2, 0.9, 0.25, 1.12));
    final fade = Interval(start, start + 200 / 560, curve: Curves.easeOut);
    return AnimatedBuilder(
      animation: _wave,
      child: tile,
      builder: (context, child) {
        final v = rise.transform(_wave.value);
        return Opacity(
          opacity: fade.transform(_wave.value),
          alwaysIncludeSemantics: true,
          child: Transform.translate(
            offset: Offset(0, 16 * (1 - v)),
            child: Transform.scale(scale: 0.84 + 0.16 * v, child: child),
          ),
        );
      },
    );
  }
}
