// A tool in the message box (the founder, 25 December 2026; docs/spec/
// mobile-app-look.md, "A tool in the message box"): pressed in the tray, or
// found by "/", it glides into the box, highlighted, with a cross. A list's
// tool shows a few of its things over the box ([ToolFinds]), fewer as one
// types, each opening as its sheet does; one of the business's own takes
// the words that fill its form. The message being written waits, untouched.

import 'dart:async';
import 'dart:math' as math;
import 'dart:ui' show lerpDouble;

import 'package:flutter/foundation.dart' show defaultTargetPlatform;
import 'package:flutter/widgets.dart';

import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart' show TkFace;
import '../kit/motion.dart';
import '../kit/open.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'products_page.dart' show ProductPhoto, cataloguePhotos;
import 'tools.dart';
import 'tools_panel.dart' show HeldTool, ToolsController;
import 'words.dart' show CardTone, naira;

/// Whether [t] goes in the message box when it is pressed: it has things to
/// find. The others open at once, and so does a list with nothing in it.
bool toolHeld(ToolsController c, Tool t) {
  if (const {'customers', 'availability', 'handover'}.contains(t.key)) return false;
  final rows = c.rowsOf(t);
  return rows == null || rows.isNotEmpty;
}

/// The tool's height in the box, and the message box's own padding round it.
double heldHeight(TextScaler s) => math.max(31, s.scale(15) * 1.3 + 11);

const _iconSide = 17.0;

/// The words of the message box, and before them (over them for one of the
/// business's own, or where the two do not fit on a line) the tool in it.
class HeldBox extends StatefulWidget {
  const HeldBox({super.key, required this.tools, required this.onLetGo, required this.child});
  final ToolsController? tools;
  final VoidCallback onLetGo;
  final Widget child;

  @override
  State<HeldBox> createState() => _HeldBoxState();
}

class _HeldBoxState extends State<HeldBox> with TickerProviderStateMixin {
  /// The room made for it, and its glide from its tile.
  late final _in = AnimationController(vsync: this, duration: const Duration(milliseconds: 300), reverseDuration: const Duration(milliseconds: 200));
  late final _glide = AnimationController(vsync: this, duration: const Duration(milliseconds: 440), value: 1);

  /// Off gently, in softly.
  static const _path = Cubic(0.35, 0.1, 0.15, 1);
  final _chip = GlobalKey();
  OverlayEntry? _ghost;
  HeldTool? _held;

  @override
  void initState() {
    super.initState();
    _held = widget.tools?.held;
    if (_held != null) _in.value = 1;
    _glide.addStatusListener((s) {
      if (s == AnimationStatus.completed) _land();
    });
  }

  @override
  void didUpdateWidget(HeldBox oldWidget) {
    super.didUpdateWidget(oldWidget);
    final now = widget.tools?.held;
    if (now == null) {
      if (_ghost != null) _land();
      if (_in.value > 0 && !_leaving) tkStill(context) ? _in.value = 0 : unawaited(_in.reverse());
      _leaving = true;
      return;
    }
    if (identical(now, _held) && !_leaving) return;
    _leaving = false;
    _held = now;
    if (tkStill(context)) {
      _in.value = 1;
      return;
    }
    unawaited(_in.forward());
    if (now.from != null) WidgetsBinding.instance.addPostFrameCallback((_) => _fly(now));
  }

  bool _leaving = false;

  void _land() {
    _ghost?.remove();
    _ghost?.dispose();
    _ghost = null;
    if (mounted) setState(() {});
  }

  /// From its tile to its place in the box, wherever that is by then: the
  /// box is on its way down as the tray goes.
  void _fly(HeldTool x) {
    if (!mounted || !identical(widget.tools?.held, x)) return;
    final over = Overlay.maybeOf(context);
    final ground = over?.context.findRenderObject();
    if (over == null || ground is! RenderBox) return;
    if (_ghost != null) _land();
    final from = ground.globalToLocal(x.from!.topLeft) & x.from!.size;
    final l = TkTrayLook.of(context);
    final scaler = MediaQuery.textScalerOf(context);
    final safe = MediaQuery.paddingOf(context).bottom;
    _ghost = OverlayEntry(
      builder: (_) => IgnorePointer(
        child: ExcludeSemantics(
          child: AnimatedBuilder(
            animation: Listenable.merge([_glide, _in]),
            builder: (_, _) {
              final at = _chip.currentContext?.findRenderObject();
              if (at is! RenderBox || !at.attached || !at.hasSize) return const SizedBox.shrink();
              final now = at.localToGlobal(Offset.zero, ancestor: ground) & at.size;
              final v = _path.transform(_glide.value);
              // Straight to where the box comes to rest, at the bottom of the
              // screen, not after it as it goes down there. With the keyboard
              // coming in the tray's place it stays where it is.
              final mine = context.findRenderObject();
              var to = now;
              if (x.made == null && mine is RenderBox && mine.hasSize) {
                final under = ground.size.height - safe - 14 - (mine.localToGlobal(Offset.zero, ancestor: ground).dy + mine.size.height);
                to = now.translate(0, under * (1 - v));
              }
              final r = Rect.lerp(from, to, v)!;
              final icon = lerpDouble(28, _iconSide, v)!;
              final words = const Interval(0.35, 0.85, curve: Curves.easeOut).transform(_glide.value);
              return Stack(
                children: [
                  Positioned.fromRect(
                    rect: r,
                    child: Container(
                      clipBehavior: Clip.hardEdge,
                      decoration: BoxDecoration(
                        color: Color.lerp(l.tile, l.held, v),
                        borderRadius: BorderRadius.circular(lerpDouble(from.height * 0.32, to.height / 2, v)!),
                      ),
                      child: Stack(
                        children: [
                          Positioned(
                            left: lerpDouble((from.width - 28) / 2, 9, v),
                            top: (r.height - icon) / 2,
                            child: TkIcon(x.icon, size: icon, stroke: 1.75, tint: true, color: x.colour(l)),
                          ),
                          Positioned(
                            left: 0,
                            top: (r.height - to.height) / 2,
                            width: to.width,
                            height: to.height,
                            child: Opacity(
                              opacity: words,
                              child: MediaQuery.withNoTextScaling(child: _face(x, l, scaler, icon: false)),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ],
              );
            },
          ),
        ),
      ),
    );
    over.insert(_ghost!);
    unawaited(_glide.forward(from: 0));
    setState(() {});
  }

  @override
  void dispose() {
    _ghost?.remove();
    _ghost?.dispose();
    _in.dispose();
    _glide.dispose();
    super.dispose();
  }

  static Widget _face(HeldTool x, TkTrayLook l, TextScaler scaler, {bool icon = true}) => Padding(
    padding: const EdgeInsets.only(left: 9, right: 8),
    child: Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        icon ? TkIcon(x.icon, size: _iconSide, stroke: 1.75, tint: true, color: x.colour(l)) : const SizedBox(width: _iconSide),
        const SizedBox(width: 6),
        Flexible(
          child: Text(
            x.title,
            maxLines: 1,
            softWrap: false,
            overflow: TextOverflow.fade,
            textScaler: scaler,
            style: tkText(size: 15, weight: 600, lineHeight: 1.3, color: l.heldInk),
          ),
        ),
        const SizedBox(width: 6),
        TkIcon('b-x', size: 14, stroke: 2.3, color: l.heldInk),
      ],
    ),
  );

  @override
  Widget build(BuildContext context) {
    final x = _held;
    final scaler = MediaQuery.textScalerOf(context);
    final l = TkTrayLook.of(context);
    final high = heldHeight(scaler);
    // The words' first line, as the message box pads it.
    final line = 20 + scaler.scale(15.5) * 1.4;
    final p = TextPainter(
      text: TextSpan(text: x?.title ?? '', style: tkText(size: 15, weight: 600, lineHeight: 1.3)),
      textDirection: TextDirection.ltr,
      textScaler: scaler,
      maxLines: 1,
    )..layout();
    // The message box with nothing else in it: the buttons either side taken
    // off the screen.
    final room = MediaQuery.sizeOf(context).width - 146;
    final wide = math.min(room, p.width.ceilToDouble() + _iconSide + 14 + 12 + 17);
    p.dispose();
    final over = x?.made != null || room - wide < scaler.scale(98);
    return AnimatedBuilder(
      animation: _in,
      child: widget.child,
      builder: (context, child) {
        final v = Tk.ease.transform(_in.value);
        final shown = x != null && _in.value > 0;
        // The same widgets with a tool or without: the field keeps its caret
        // and the keyboard stays.
        return Stack(
          clipBehavior: Clip.none,
          children: [
            Padding(
              padding: EdgeInsets.only(left: over ? 0 : v * (wide + 4), top: over ? v * (high + 1) : 0),
              child: child,
            ),
            if (shown)
              Positioned(
                left: 3,
                top: over ? 5 : (line - high) / 2,
                height: high,
                child: Visibility.maintain(
                  visible: _ghost == null,
                  child: IgnorePointer(
                    ignoring: _leaving,
                    child: ExcludeSemantics(
                      excluding: _leaving,
                      child: Opacity(
                        opacity: _leaving ? _in.value : 1,
                        child: Transform.scale(
                          scale: x.from != null && !_leaving ? 1 : 0.9 + 0.1 * v,
                          alignment: Alignment.centerLeft,
                          child: _button(context, x, l, scaler, wide),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
          ],
        );
      },
    );
  }

  Widget _button(BuildContext context, HeldTool x, TkTrayLook l, TextScaler scaler, double wide) => TapArea(
    child: Semantics(
      button: true,
      label: '${x.title}. Put it away',
      excludeSemantics: true,
      onTap: widget.onLetGo,
      child: TkPress(
        onTap: widget.onLetGo,
        child: Container(
          key: _chip,
          constraints: BoxConstraints(maxWidth: wide),
          decoration: BoxDecoration(color: l.held, borderRadius: BorderRadius.circular(100)),
          child: _face(x, l, scaler),
        ),
      ),
    ),
  );
}

/// One of a tool's things as the short list says it.
typedef FoundRow = ({String name, String sub, String amount, String state, bool warn});

String _s(Object? v) => v is String ? v : '';
int? _n(Object? v) => v is num ? v.toInt() : null;
String _join(List<String> xs) => xs.where((x) => x.isNotEmpty).join(' · ');

FoundRow foundRow(String key, ToolRow r, DateTime now) {
  final d = r.data ?? const <String, dynamic>{};
  final pill = r.pill?.text ?? '';
  final warn = r.pill?.tone == CardTone.warn;
  String sum(String k) => _n(d[k]) == null ? '' : naira(_n(d[k])!);
  switch (key) {
    case 'sell' || 'products' || 'stock':
      return (name: r.name, sub: _join([pill, r.about ?? '', if (r.tags.contains('hidden')) 'Hidden']), amount: r.amount ?? '', state: r.amountSub ?? '', warn: warn);
    case 'invoices':
      final who = _s((d['customer'] as Map?)?['name']);
      final owed = r.tags.contains('owed');
      final due = DateTime.tryParse(_s(d['due_on']));
      final late = due == null ? 0 : DateTime.utc(now.year, now.month, now.day).difference(DateTime.utc(due.year, due.month, due.day)).inDays;
      final said = !owed || due == null
          ? pill
          : late > 0
          ? (late == 1 ? '1 day late' : '$late days late')
          : 'Due ${toolDay(_s(d['due_on']))}';
      return (
        name: who.isEmpty ? r.name : who,
        sub: _join([if (who.isNotEmpty) r.name, if (d['status'] == 'part_paid') 'Part-paid']),
        amount: sum(owed ? 'due_kobo' : 'total_kobo'),
        state: said,
        warn: owed && late > 0,
      );
    case 'bills':
      final due = r.tags.contains('due');
      final who = _s(d['supplier_name']);
      return (
        name: who.isEmpty ? r.name : who,
        sub: _join([if (who.isNotEmpty) r.name, if (due && _s(d['due_on']).isNotEmpty) 'due ${toolDay(_s(d['due_on']))}']),
        amount: sum(due ? 'due_kobo' : 'amount_kobo'),
        state: pill,
        warn: warn,
      );
    case 'orders':
      final who = _s(d['buyer_name']);
      final delivery = d['delivery'] as Map?;
      final area = _s(delivery?['drop_area']);
      return (
        name: who.isEmpty ? r.name : who,
        sub: _join([if (who.isNotEmpty) r.name, if (delivery != null) area.isEmpty ? 'Delivery' : 'To $area']),
        amount: sum('total_kobo'),
        state: pill,
        warn: warn,
      );
    case 'purchases':
      final who = _s(d['supplier']);
      return (name: who.isEmpty ? r.name : who, sub: _join([if (who.isNotEmpty) r.name, toolDay(_s(d['created_at']))]), amount: sum('total_kobo'), state: pill, warn: warn);
    case 'money':
      final amount = _n(d['amount_kobo']);
      // What the row says after its amount.
      final rest = r.sub.split(' · ').skip(1).join(' · ');
      return (name: r.name, sub: rest, amount: amount == null ? '' : '${d['direction'] == 'in' ? '+' : '−'}${naira(amount)}', state: pill, warn: warn);
  }
  return (name: r.name, sub: r.sub, amount: '', state: pill, warn: warn);
}

/// What waits for someone comes first in a list this short; else as the
/// tool's own.
List<ToolRow> foundRows(Tool tool, List<ToolRow> rows, String words) {
  final got = filterRows(rows, null, words);
  final first = const {
    'invoices': ['overdue', 'owed'],
    'bills': ['due'],
    'orders': ['new'],
    'purchases': ['quote', 'open'],
    'money': ['match'],
  }[tool.key];
  if (first == null || words.trim().isNotEmpty) return got;
  int at(ToolRow r) {
    final i = first.indexWhere(r.tags.contains);
    return i < 0 ? first.length : i;
  }

  return [for (var i = 0; i <= first.length; i++) ...got.where((r) => at(r) == i)];
}

/// "34", "9 to sell", "4 owed"; with words typed, "2 found".
String foundCount(Tool tool, List<ToolRow> rows, int found, String words) {
  if (words.trim().isNotEmpty) return found == 0 ? 'None found' : '$found found';
  if (tool.key == 'sell') return '${rows.length} to sell';
  if (tool.key == 'invoices' || tool.key == 'bills' || (tool.key == 'money' && rows.any((r) => r.tags.contains('match')))) return tool.line(rows);
  return '${rows.length}';
}

/// What the short list opens: one of its things, all of them, a new one
/// (its words and what it does), and the form of one of the business's own.
class ToolOpens {
  const ToolOpens({required this.row, required this.all, required this.add, this.form});
  final void Function(Tool tool, ToolRow row) row;
  final void Function(Tool tool) all;
  final ({String label, VoidCallback onTap})? Function(Tool tool) add;
  final VoidCallback? form;
}

/// The chat ([child]), and under it the short list of the tool in the box: it
/// takes the chat's room, never more than there is.
class ToolFindsUnder extends StatelessWidget {
  const ToolFindsUnder({super.key, required this.tools, required this.opens, required this.child});
  final ToolsController tools;
  final ToolOpens opens;
  final Widget child;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, box) => Column(
      children: [
        Expanded(child: child),
        ToolFinds(tools: tools, opens: opens, room: box.maxHeight),
      ],
    ),
  );
}

/// Over the message box while a tool is in it.
class ToolFinds extends StatefulWidget {
  const ToolFinds({super.key, required this.tools, required this.opens, required this.room});
  final ToolsController tools;
  final ToolOpens opens;

  /// The height there is for it and the chat together.
  final double room;

  @override
  State<ToolFinds> createState() => _ToolFindsState();
}

class _ToolFindsState extends State<ToolFinds> with SingleTickerProviderStateMixin {
  late final _up = AnimationController(vsync: this, duration: const Duration(milliseconds: 340), reverseDuration: const Duration(milliseconds: 200));
  final _scroll = ScrollController();
  HeldTool? _held;
  bool _on = false;
  String _words = '';
  DateTime? _cameAt;
  Map<String, String> _photos = const {};
  bool _askedPhotos = false;

  ToolsController get _c => widget.tools;

  @override
  void initState() {
    super.initState();
    _c.addListener(_changed);
  }

  @override
  void didUpdateWidget(ToolFinds oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.tools == _c) return;
    oldWidget.tools.removeListener(_changed);
    _c.addListener(_changed);
  }

  @override
  void dispose() {
    _c.removeListener(_changed);
    _up.dispose();
    _scroll.dispose();
    super.dispose();
  }

  void _changed() {
    if (!mounted) return;
    final on = _c.finding;
    if (!on && !_on) return;
    final x = _c.held;
    if (on && !identical(x, _held)) {
      _held = x;
      _cameAt = null;
      if (_scroll.hasClients) _scroll.jumpTo(0);
      final tool = x?.tool;
      if (tool != null) {
        // Read again, for what is there now.
        _c.load([tool], again: true);
        unawaited(_readPhotos(tool));
      }
    }
    if (_c.find.text != _words) {
      _words = _c.find.text;
      if (_scroll.hasClients) _scroll.jumpTo(0);
    }
    setState(() => _on = on);
    if (tkStill(context)) {
      _up.value = on ? 1 : 0;
    } else {
      on ? _up.forward() : _up.reverse();
    }
  }

  static bool _goods(Tool t) => const {'sell', 'products', 'stock'}.contains(t.key);

  Future<void> _readPhotos(Tool t) async {
    if (_askedPhotos || !_goods(t) || !_c.can('storefront.manage')) return;
    _askedPhotos = true;
    try {
      final by = await cataloguePhotos(_c.chats.auth.transport);
      if (mounted) setState(() => _photos = by);
    } on Object {
      // The drawings stay.
      _askedPhotos = false;
    }
  }

  @override
  Widget build(BuildContext context) {
    final x = _held;
    // As it was drawn: the tray, going first, brings the list back.
    final up = _on;
    return PopScope(
      // The phone's back puts the tool away before it leaves the chat (the
      // tray, when that is up, goes first).
      canPop: !_on || defaultTargetPlatform != TargetPlatform.android,
      onPopInvokedWithResult: (popped, _) {
        if (!popped && up) _c.letGo();
      },
      child: AnimatedBuilder(
        animation: _up,
        child: x == null ? null : TkOpen(child: _card(context, x)),
        builder: (context, child) {
          if (child == null || (!_on && _up.value == 0)) return const SizedBox(width: double.infinity);
          final v = Tk.ease.transform(_up.value);
          return ClipRect(
            // Up whole: its shadow falls on the wallpaper under it too.
            clipBehavior: _up.value == 1 ? Clip.none : Clip.hardEdge,
            clipper: const _Sides(),
            child: Align(
              alignment: Alignment.topCenter,
              heightFactor: v,
              child: IgnorePointer(ignoring: !_on, child: ExcludeSemantics(excluding: !_on, child: Opacity(opacity: v, child: child))),
            ),
          );
        },
      ),
    );
  }

  Widget _card(BuildContext context, HeldTool x) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: x.title,
      child: Center(
        heightFactor: 1,
        child: ConstrainedBox(
          constraints: BoxConstraints(maxWidth: 560, maxHeight: math.max(0, widget.room)),
          child: Container(
            margin: const EdgeInsets.fromLTRB(10, 8, 10, 4),
            clipBehavior: Clip.antiAlias,
            decoration: BoxDecoration(color: t.panel, borderRadius: BorderRadius.circular(22), boxShadow: t.tkLift),
            // A very small phone at large text: the whole of it scrolls.
            child: SingleChildScrollView(primary: false, child: x.made != null ? _form(t) : _found(context, t, x.tool!)),
          ),
        ),
      ),
    );
  }

  /// [on]: it goes to a sheet of its own, an arrow after it.
  Widget _link(String label, VoidCallback onTap, {String? semantics, bool on = false}) {
    final ink = TkLook.of(context).accent;
    return TapArea(
      child: Semantics(
        button: true,
        label: semantics ?? label,
        excludeSemantics: true,
        onTap: onTap,
        child: TkPress(
          onTap: onTap,
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Flexible(child: Text(label, style: tkText(size: 14.5, weight: 600, lineHeight: 1.35, color: ink))),
              if (on) Padding(padding: const EdgeInsets.only(left: 3), child: TkIcon('chevron', size: 15, stroke: 2.4, color: ink)),
            ],
          ),
        ),
      ),
    );
  }

  /// Over the words that fill a form: the form itself, for who would rather.
  Widget _form(TkTokens t) => Container(
    width: double.infinity,
    padding: const EdgeInsets.fromLTRB(17, 12, 17, 12),
    child: Wrap(
      alignment: WrapAlignment.spaceBetween,
      crossAxisAlignment: WrapCrossAlignment.center,
      spacing: 14,
      runSpacing: 6,
      children: [
        Text('Or fill it in yourself', style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
        _link('Open the form', () => widget.opens.form?.call(), on: true),
      ],
    ),
  );

  /// Its height follows what is found.
  Widget _grow(BuildContext context, Widget child) => tkStill(context)
      ? child
      : AnimatedSize(duration: const Duration(milliseconds: 220), curve: Tk.ease, alignment: Alignment.topCenter, child: child);

  Widget _found(BuildContext context, TkTokens t, Tool tool) {
    final rows = _c.rowsOf(tool);
    final title = tool.titleOf(rows);
    final name = title.toLowerCase();
    final scaler = MediaQuery.textScalerOf(context);
    final found = rows == null ? const <ToolRow>[] : foundRows(tool, rows, _words);
    final add = widget.opens.add(tool);
    final high = math.max(58.0, 18 + scaler.scale(15.5) * 1.3 + scaler.scale(13) * 1.35);
    // Four at most, some of the chat still over them where there is room.
    final free = widget.room - 60 - scaler.scale(40);
    final shown = math.min(found.length.toDouble(), (free / high).clamp(1.0, 4.0));
    // Only as it opens do they rise, one after another.
    final came = rows == null ? null : (_cameAt ??= DateTime.now());
    final rising = came != null && DateTime.now().difference(came) < const Duration(milliseconds: 300);
    Widget words(String w) => Padding(
      padding: const EdgeInsets.fromLTRB(17, 4, 17, 14),
      child: Semantics(liveRegion: true, child: Text(w, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted))),
    );
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(17, 12, 17, 4),
          child: Wrap(
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: 14,
            runSpacing: 4,
            children: [
              Semantics(
                liveRegion: _words.trim().isNotEmpty,
                child: Text.rich(
                  TextSpan(
                    children: [
                      TextSpan(text: title, style: tkText(size: 14.5, weight: 600, color: t.text)),
                      if (rows != null) TextSpan(text: '  ${foundCount(tool, rows, found.length, _words)}', style: tkText(size: 14.5, color: t.muted)),
                    ],
                  ),
                ),
              ),
              Wrap(
                spacing: 18,
                runSpacing: 4,
                children: [
                  if (add != null) _link(add.label, add.onTap),
                  _link('See all', () => widget.opens.all(tool), semantics: tool.key == 'sell' ? 'See all you sell' : 'See all $name', on: true),
                ],
              ),
            ],
          ),
        ),
        _grow(
          context,
          _c.failed(tool)
              ? Padding(
                  padding: const EdgeInsets.fromLTRB(17, 4, 17, 14),
                  child: Wrap(
                    spacing: 14,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: [
                      Text('Your $name could not be loaded.', style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
                      _link('Try again', () => _c.retry(tool)),
                    ],
                  ),
                )
              : rows == null
              ? words('Loading $name…')
              : found.isEmpty
              ? words(rows.isEmpty ? 'No $name yet.' : 'Nothing matches “${_words.trim()}”.')
              : SizedBox(
                  height: shown * high + 6,
                  child: ListView.builder(
                    controller: _scroll,
                    padding: const EdgeInsets.only(bottom: 6),
                    itemExtent: high,
                    itemCount: found.length,
                    itemBuilder: (context, i) {
                      final row = _Found(
                        key: ValueKey(found[i].id),
                        row: foundRow(tool.key, found[i], _c.chats.now()),
                        art: _goods(tool) ? ProductPhoto(transport: _c.chats.auth.transport, name: found[i].name, photo: _photos[found[i].id], size: 42) : null,
                        onTap: () => widget.opens.row(tool, found[i]),
                      );
                      return rising ? TkIn.sheetRow(key: ValueKey('rise ${found[i].id}'), index: i, child: row) : row;
                    },
                  ),
                ),
        ),
      ],
    );
  }
}

/// Clips the list as it comes from under the box, not its shadow either side.
class _Sides extends CustomClipper<Rect> {
  const _Sides();
  @override
  Rect getClip(Size size) => Rect.fromLTRB(-20, -20, size.width + 20, size.height);
  @override
  bool shouldReclip(_Sides old) => false;
}

class _Found extends StatelessWidget {
  const _Found({super.key, required this.row, required this.art, required this.onTap});
  final FoundRow row;
  final Widget? art;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final amber = TkLook.of(context).orangeInk;
    // Goods say how many are left under the name, the rest their state
    // under the amount.
    final goods = art != null;
    Text line(String w, bool warn) => Text(
      w,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: tkText(size: 13, weight: warn ? 500 : 400, lineHeight: 1.35, color: warn ? amber : t.muted),
    );
    return Semantics(
      button: true,
      label: [row.name, row.sub, row.amount, row.state].where((x) => x.isNotEmpty).join(', '),
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 14),
          child: LayoutBuilder(
            builder: (context, box) => Row(
              children: [
                art ?? TkFace(tileLetters(row.name), size: 42, name: row.name),
                const SizedBox(width: 13),
                Expanded(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(row.name, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 15.5, weight: 500, lineHeight: 1.3, color: t.text)),
                      if (row.sub.isNotEmpty) line(row.sub, goods && row.warn),
                    ],
                  ),
                ),
                if (row.amount.isNotEmpty || row.state.isNotEmpty) ...[
                  const SizedBox(width: 10),
                  ConstrainedBox(
                    constraints: BoxConstraints(maxWidth: box.maxWidth * 0.42),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: [
                        if (row.amount.isNotEmpty) FittedBox(fit: BoxFit.scaleDown, child: Text(row.amount, maxLines: 1, style: tkOpenAmount(color: t.text, size: 15))),
                        if (row.state.isNotEmpty) line(row.state, !goods && row.warn),
                      ],
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}
