// The long boxes of one page or sheet, for its Save (docs/spec/voice.md
// §31): words typed by voice go in whole, even past a box's limit, so a
// box can be over it; and a box may be listening, or writing down what it
// heard. A page's Save waits while any box on it is over, and finishes the
// listening first (the words go in) before it saves. TkCta does this by
// itself; a screen whose Save is another button wraps it in [TkBoxesWait].

import 'package:flutter/scheduler.dart';
import 'package:flutter/widgets.dart';

/// One box, as its page's Save sees it ([TkTextBox] is one).
abstract class TkWaitingBox {
  /// Characters over its limit (0: within it).
  int get over;

  /// Listening, or writing down what it heard.
  bool get busy;

  /// Finishes the listening: the words go in. Done at once when idle.
  Future<void> settle();
}

/// The boxes on one route (a page or a sheet).
class TkBoxes extends ChangeNotifier {
  TkBoxes._();

  static final _byRoute = Expando<TkBoxes>();
  static final _none = TkBoxes._();

  /// The boxes of the page or sheet [context] is on.
  static TkBoxes of(BuildContext context) {
    final route = ModalRoute.of(context);
    return route == null ? _none : (_byRoute[route] ??= TkBoxes._());
  }

  final _boxes = <TkWaitingBox>{};

  /// Some box is over its limit: Save waits.
  bool get over => _boxes.any((b) => b.over > 0);

  /// Some box is listening or writing.
  bool get busy => _boxes.any((b) => b.busy);

  void add(TkWaitingBox box) {
    if (_boxes.add(box)) changed();
  }

  void remove(TkWaitingBox box) {
    if (_boxes.remove(box)) changed();
  }

  /// A box's over or busy changed: the buttons are drawn again (after the
  /// frame, when it changed while one is being drawn).
  void changed() {
    final phase = SchedulerBinding.instance.schedulerPhase;
    if (phase == SchedulerPhase.persistentCallbacks || phase == SchedulerPhase.midFrameMicrotasks) {
      SchedulerBinding.instance.addPostFrameCallback((_) => notifyListeners());
    } else {
      notifyListeners();
    }
  }

  /// Every listening box finished and its words in; true when none is
  /// over its limit then (Save may go on).
  Future<bool> settle() async {
    await Future.wait([for (final b in _boxes.toList()) if (b.busy) b.settle()]);
    return !over;
  }

  /// [onTap] as a page's Save honours its boxes: none while one is over;
  /// while one listens or writes, it finishes first, then saves unless the
  /// words took it over.
  VoidCallback? honour(VoidCallback? onTap) {
    if (onTap == null || over) return null;
    return () async {
      if (busy && !await settle()) return;
      onTap();
    };
  }
}

/// A Save that is not a TkCta (a small button, Next in words): drawn by
/// [builder] with [onTap] as it honours the boxes on its page.
class TkBoxesWait extends StatelessWidget {
  const TkBoxesWait({super.key, required this.onTap, required this.builder});
  final VoidCallback? onTap;
  final Widget Function(VoidCallback? onTap) builder;

  @override
  Widget build(BuildContext context) {
    final boxes = TkBoxes.of(context);
    return ListenableBuilder(listenable: boxes, builder: (_, _) => builder(boxes.honour(onTap)));
  }
}
