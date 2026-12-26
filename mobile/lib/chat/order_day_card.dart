// The day of orders in the Taskiem chat (a busy day, phase 4;
// docs/spec/busy-day.md; api/order_days.go): the pinned bar under the
// chat's head ("214 orders today · 3 need you ›", from GET
// /v1/orders/today, opening the Orders tab) and the one day card a day
// (kind order_day): today's as it goes, live from the bar's counts; once
// the day has ended, its record. No order has a card of its own here.

import 'dart:async';
import 'dart:convert' show jsonDecode;

import 'package:flutter/widgets.dart';

import '../api/transport.dart' show Offline;
import '../app/auth.dart';
import '../kit/kit.dart' show TkPress;
import '../kit/look.dart' show tkTabular;
import '../kit/tap_area.dart' show TapArea;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'cards.dart' show CardButton, CardPill;
import 'live.dart' show LiveEvent, LiveMessage, LiveTaskiem;
import 'words.dart' show CardTone, naira;

/// One stage the business uses, with its orders on the day.
typedef OrderDayStage = ({String stage, String name, int orders, int totalKobo});

/// The stages counted apart from the tiles: to accept is Need you, done
/// and cancelled their own line.
const _notTiles = {'to_accept', 'awaiting', 'done', 'cancelled'};

/// A day of orders: the day card's text (OrderDayCard) and GET
/// /v1/orders/today's answer, which share their counts.
class OrderDayData {
  const OrderDayData({
    required this.day,
    this.gone = false,
    this.closed = false,
    this.stages = const [],
    this.orders = 0,
    this.totalKobo = 0,
    this.needYou = 0,
    this.done = 0,
    this.cancelled = 0,
    this.needRider = 0,
    this.toMake = false,
    this.raw = '',
  });

  /// The business day, as 2026-12-17.
  final String day;

  /// The person may no longer work the orders: the card is one line.
  final bool gone;

  /// The day has ended: the card is its record.
  final bool closed;
  final List<OrderDayStage> stages;

  /// Every order not cancelled, and their total.
  final int orders;
  final int totalKobo;

  /// The orders to accept.
  final int needYou;
  final int done;
  final int cancelled;

  /// Paid delivery orders waiting for a rider (GET /v1/orders/today).
  final int needRider;

  /// The business has items made daily or to order: To make today's way
  /// in on the Orders tab (GET /v1/orders/today).
  final bool toMake;

  /// The text it was read from: the same text is the same card.
  final String raw;

  /// The orders still to be dealt with: every stage's but done and
  /// cancelled; at least those waiting for a rider.
  int get open {
    final n = stages.where((s) => s.stage != 'done' && s.stage != 'cancelled').fold(0, (n, s) => n + s.orders);
    return n > needRider ? n : needRider;
  }

  /// The stages between accepting and done, as the business names them.
  List<OrderDayStage> get middle => [for (final s in stages) if (!_notTiles.contains(s.stage)) s];

  @override
  bool operator ==(Object other) => other is OrderDayData && other.raw == raw;

  @override
  int get hashCode => raw.hashCode;

  /// Read from JSON (a card's text, or the day's answer); null without a day.
  static OrderDayData? fromJson(Map<String, dynamic> j, {String raw = ''}) {
    final day = j['day'];
    if (day is! String || day.isEmpty) return null;
    int n(Object? v) => v is num ? v.toInt() : 0;
    return OrderDayData(
      day: day,
      gone: j['gone'] == true,
      closed: j['closed'] == true,
      stages: [
        for (final s in (j['stages'] as List? ?? const []).whereType<Map>())
          (
            stage: s['stage'] is String ? s['stage'] as String : '',
            name: s['name'] is String ? s['name'] as String : '',
            orders: n(s['orders']),
            totalKobo: n(s['total_kobo']),
          ),
      ],
      orders: n(j['orders']),
      totalKobo: n(j['total_kobo']),
      needYou: n(j['need_you']),
      done: n(j['done']),
      cancelled: n(j['cancelled']),
      needRider: n(j['need_rider']),
      toMake: j['to_make'] == true,
      raw: raw,
    );
  }

  /// A day card's text: null when it cannot be read.
  static OrderDayData? parse(String text) {
    try {
      return fromJson((jsonDecode(text) as Map).cast<String, dynamic>(), raw: text);
    } on Object {
      return null;
    }
  }
}

const _weekdays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
const _months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

DateTime? _date(String day) {
  final p = day.split('-');
  if (p.length != 3) return null;
  final y = int.tryParse(p[0]), m = int.tryParse(p[1]), d = int.tryParse(p[2]);
  if (y == null || m == null || d == null || m < 1 || m > 12) return null;
  return DateTime(y, m, d);
}

/// "Monday" for 2026-12-14.
String dayWeekday(String day) {
  final d = _date(day);
  return d == null ? 'The day' : _weekdays[d.weekday - 1];
}

/// "17 December" for 2026-12-17.
String dayWords(String day) {
  final d = _date(day);
  return d == null ? day : '${d.day} ${_months[d.month - 1]}';
}

String _orders(int n) => n == 1 ? '1 order' : '$n orders';

/// "214 orders · ₦1,284,000".
String dayFigure(OrderDayData c) => '${_orders(c.orders)} · ${naira(c.totalKobo)}';

/// "143 done · 4 cancelled" (cancelled only when there are some).
String dayDoneLine(OrderDayData c) => c.cancelled > 0 ? '${c.done} done · ${c.cancelled} cancelled' : '${c.done} done';

/// Whether the person works the orders (as the Orders tab's queue): those
/// who run the shop or handle its orders, never You.
bool worksOrders(Auth auth) => !auth.isYou && auth.can('storefront.manage|order.handle');

/// How often the bar reads the day again while the chat is seen (its
/// screen polls: kit/polling.dart).
const ordersTodayEvery = Duration(seconds: 15);

/// The least time between two reads the live stream asks for.
const ordersTodayGap = Duration(seconds: 2);

/// "1 needs you", "3 need you".
String needYouWords(int n) => n == 1 ? '1 needs you' : '$n need you';

/// "1 needs a rider", "2 need a rider".
String needRiderWords(int n) => n == 1 ? '1 needs a rider' : '$n need a rider';

/// The day so far (GET /v1/orders/today), read as the chat opens, every
/// [ordersTodayEvery] while it is seen (the chat's screen polls) and when
/// its stream tells of an order ([changed]: at most once in
/// [ordersTodayGap], and once more after it for what came during it);
/// [now] is null until read, and when it could not be (the bar then
/// hides).
class OrdersToday extends ChangeNotifier {
  OrdersToday(this.auth);
  final Auth auth;
  OrderDayData? now;
  bool _reading = false;
  bool _disposed = false;

  /// Since the last read began: a change waits for its end.
  Timer? _cool;

  /// A change came while reading or cooling: read once more after.
  bool _again = false;

  bool get works => worksOrders(auth);

  /// Whether a live event may change the day's orders: Taskiem's
  /// conversation (its order notifications) or a linked business's
  /// message (its order); not a read mark's settings, a payroll.
  static bool about(LiveEvent e) => e is LiveTaskiem || e is LiveMessage;

  /// The stream told of a change: read now, or once the last read is
  /// [ordersTodayGap] old (never dropped).
  void changed() {
    if (!works || _disposed) return;
    if (_reading || _cool != null) {
      _again = true;
      return;
    }
    unawaited(read());
  }

  void _cooled() {
    _cool = null;
    if (_again && !_reading) {
      _again = false;
      unawaited(read());
    }
  }

  Future<void> read() async {
    if (!works || _reading || _disposed) return;
    _reading = true;
    _again = false;
    _cool?.cancel();
    _cool = Timer(ordersTodayGap, _cooled);
    try {
      final r = await auth.transport.send('GET', '/v1/orders/today');
      final got = r is Map ? OrderDayData.fromJson(r.cast<String, dynamic>()) : null;
      if (_disposed) return;
      now = got;
    } on Offline {
      // Offline: the last read stands.
    } on Object {
      if (_disposed) return;
      now = null;
    } finally {
      _reading = false;
    }
    if (_disposed) return;
    notifyListeners();
    // A change during the read, its gap over: read it now.
    if (_again && _cool == null) {
      _again = false;
      unawaited(read());
    }
  }

  @override
  void dispose() {
    _disposed = true;
    _cool?.cancel();
    super.dispose();
  }
}

/// The pinned bar under the chat's head: "214 orders today · 3 need you ·
/// 2 need a rider ›" (the dot, need you and need a rider only when some
/// do), opening the Orders tab; nothing while no order is open.
class OrdersTodayBar extends StatelessWidget {
  const OrdersTodayBar({super.key, required this.today, required this.onOpen, this.onRider});
  final OrdersToday today;
  final VoidCallback onOpen;

  /// "1 needs a rider": the orders to give one, where only that is
  /// waiting (else the Orders tab, which has them all).
  final VoidCallback? onRider;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: today,
    builder: (context, _) {
      final c = today.now;
      if (c == null || c.open == 0) return const SizedBox.shrink();
      final t = TkTheme.tokens(context);
      final look = TkLook.of(context);
      final more = [if (c.needYou > 0) needYouWords(c.needYou), if (c.needRider > 0) needRiderWords(c.needRider)];
      final need = more.isNotEmpty;
      final what = '${_orders(c.orders)} today';
      final rider = onRider != null && c.needRider > 0 && c.needYou == 0;
      final open = rider ? onRider! : onOpen;
      return Semantics(
        container: true,
        button: true,
        label: '${[what, ...more].join(', ')}. ${rider ? 'Give to a rider' : 'Open orders'}',
        excludeSemantics: true,
        onTap: open,
        child: TapArea(
          child: TkPress(
            onTap: open,
            scale: 1,
            child: Container(
              constraints: const BoxConstraints(minHeight: 48),
              padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
              decoration: BoxDecoration(color: t.panel, border: Border(top: BorderSide(color: t.border), bottom: BorderSide(color: t.border))),
              child: Row(
                children: [
                  if (need) ...[
                    Container(width: 8, height: 8, decoration: BoxDecoration(color: look.orange, shape: BoxShape.circle)),
                    const SizedBox(width: 10),
                  ],
                  Expanded(
                    child: Text.rich(
                      TextSpan(
                        children: [
                          TextSpan(text: what, style: tkText(size: 14.5, weight: 600, color: t.text)),
                          for (final m in more) TextSpan(text: ' · $m', style: tkText(size: 14.5, color: t.muted)),
                        ],
                      ),
                      // Three lines at the largest text: nothing cut.
                      maxLines: 3,
                    ),
                  ),
                  const SizedBox(width: 8),
                  Text('›', style: tkText(size: 20, lineHeight: 1, color: t.muted)),
                ],
              ),
            ),
          ),
        ),
      );
    },
  );
}

/// The card's frame: the money card's (money_week_card.dart).
BoxDecoration _frame(BuildContext context) {
  final t = TkTheme.tokens(context);
  final dark = TkTheme.of(context).mode == TkMode.dark;
  return BoxDecoration(
    color: t.panel,
    borderRadius: BorderRadius.circular(22),
    border: dark ? Border.all(color: t.border) : null,
    boxShadow: dark ? null : [BoxShadow(color: t.brand.withValues(alpha: 0.45), offset: const Offset(0, 10), blurRadius: 30, spreadRadius: -18)],
  );
}

/// The day card (kind order_day): today's with its stages and Open
/// orders, the live counts of [today] in place of its own while its day
/// is the bar's; a day before the bar's not closed yet (the day ended,
/// the server not yet closed it), "Monday's orders" with its own counts;
/// once closed, the day's record; gone, one line.
class OrderDayChatCard extends StatelessWidget {
  const OrderDayChatCard({super.key, required this.card, this.today, this.onOpen});
  final OrderDayData card;
  final OrdersToday? today;
  final VoidCallback? onOpen;

  @override
  Widget build(BuildContext context) {
    final live = today;
    if (live == null || card.closed || card.gone) return _card(context, card);
    return ListenableBuilder(
      listenable: live,
      builder: (context, _) {
        final n = live.now;
        if (n != null && n.day != card.day) return _card(context, card, past: true);
        return _card(context, n != null && n.day == card.day && !n.closed ? n : card);
      },
    );
  }

  /// [past]: no longer today's, not closed yet.
  Widget _card(BuildContext context, OrderDayData c, {bool past = false}) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    if (card.gone) {
      final words = 'Orders of ${dayWords(card.day)}';
      return Align(
        alignment: Alignment.centerLeft,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 4),
          child: Text(words, style: tkText(size: 13.5, color: t.muted)),
        ),
      );
    }
    // A day gone by, closed or not yet: its record, no tiles, no Open orders.
    final closed = card.closed || past;
    final head = closed ? "${dayWeekday(card.day)}'s orders" : "Today's orders · updates live";
    final figure = dayFigure(c);
    final tiles = <({String label, int count, bool warn})>[
      if (!closed) (label: 'Need you', count: c.needYou, warn: c.needYou > 0),
      if (!closed)
        for (final s in c.middle.take(3)) (label: s.name.isEmpty ? s.stage : s.name, count: s.orders, warn: false),
    ];
    final line = dayDoneLine(c);
    Widget tile(({String label, int count, bool warn}) x, double inner) => Semantics(
      container: true,
      label: '${x.label}: ${x.count}',
      excludeSemantics: true,
      child: Container(
        padding: const EdgeInsets.fromLTRB(8, 9, 6, 9),
        decoration: BoxDecoration(color: x.warn ? look.orange.withValues(alpha: 0.14) : look.soft, borderRadius: BorderRadius.circular(14)),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            FittedBox(
              fit: BoxFit.scaleDown,
              alignment: Alignment.centerLeft,
              child: Text('${x.count}', maxLines: 1, style: tkText(size: 18, weight: 700, lineHeight: 1.15, color: x.warn ? look.orangeInk : t.text).copyWith(fontFeatures: tkTabular)),
            ),
            const SizedBox(height: 2),
            _TileLabel(x.label, width: inner, style: tkText(size: 12, lineHeight: 1.25, color: x.warn ? look.orangeInk : t.muted)),
          ],
        ),
      ),
    );
    return Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: card.closed
            ? "${dayWeekday(card.day)}'s orders, closed: $figure, $line"
            : past
            ? "${dayWeekday(card.day)}'s orders: $figure, $line"
            : "Today's orders: $figure",
        child: Container(
          constraints: const BoxConstraints(maxWidth: 420),
          padding: const EdgeInsets.fromLTRB(14, 16, 14, 16),
          decoration: _frame(context),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Expanded(child: Text(head, maxLines: 2, style: tkText(size: 13, weight: 600, color: t.muted))),
                  if (card.closed) ...[const SizedBox(width: 8), const CardPill('Closed', CardTone.plain)],
                ],
              ),
              const SizedBox(height: 6),
              Text(figure, style: tkText(size: 22, weight: 700, lineHeight: 1.25, color: t.text).copyWith(fontFeatures: tkTabular)),
              if (tiles.isNotEmpty) ...[
                const SizedBox(height: 12),
                LayoutBuilder(
                  builder: (context, box) {
                    // Each tile's width, less its padding: what its name has.
                    final inner = (box.maxWidth - 3 * 6) / 4 - 14;
                    return IntrinsicHeight(
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          for (var i = 0; i < 4; i++) ...[
                            if (i > 0) const SizedBox(width: 6),
                            Expanded(child: i < tiles.length ? tile(tiles[i], inner) : const SizedBox()),
                          ],
                        ],
                      ),
                    );
                  },
                ),
              ],
              const SizedBox(height: 10),
              Text(line, style: tkText(size: 13.5, color: t.muted)),
              if (!closed && onOpen != null) ...[
                const SizedBox(height: 12),
                CardButton(label: 'Open orders', primary: true, onTap: onOpen),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

/// A tile's name in up to two lines, never broken inside a word: smaller
/// (down to 10) when its longest word is wider than the tile.
class _TileLabel extends StatelessWidget {
  const _TileLabel(this.words, {required this.width, required this.style});
  final String words;

  /// The tile's width for its words.
  final double width;
  final TextStyle style;

  @override
  Widget build(BuildContext context) {
    final scaler = MediaQuery.textScalerOf(context);
    double widest(double s) {
      var w = 0.0;
      for (final word in words.split(' ')) {
        final p = TextPainter(text: TextSpan(text: word, style: style.copyWith(fontSize: s)), textDirection: TextDirection.ltr, textScaler: scaler, maxLines: 1)..layout();
        if (p.width > w) w = p.width;
        p.dispose();
      }
      return w;
    }

    var size = style.fontSize ?? 12;
    while (size > 10 && width.isFinite && widest(size) > width) {
      size -= 0.5;
    }
    return Text(words, maxLines: 2, style: style.copyWith(fontSize: size));
  }
}
