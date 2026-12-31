// How the person hears of orders (a busy day, phase 4; docs/spec/busy-day.md
// "Notifications"; api/order_days.go): every order, summaries when busy
// (the default) or only what needs them, chosen by each person at this
// business. In Settings for those who work the orders (storefront.manage
// or order.handle): one row, the choice now on its line, opening the three
// to pick from; saved at once.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/mobile.dart' show TkListRow, TkPanel, TkSection;
import '../kit/open_money.dart' show TkGoes, TkQuiet, showTkOpenSheet;
import '../kit/open_settings.dart' show TkPickRow;
import '../kit/sheet.dart' show TkSheet;
import '../kit/modal.dart' show showTkToast;
import 'order_day_card.dart' show worksOrders;

const orderNoticesApi = '/v1/order-notices';

/// The choices, in their order: the value, its name, what it sends.
const orderNoticeModes = [
  ('every', 'Every order', 'One message for each order'),
  ('busy', 'Summaries when busy', 'One message per order; every 5 minutes when more than 5 come in 5 minutes'),
  ('needs', 'Only what needs me', 'No message for new orders. Money to send back and low stock still come'),
];

/// A choice's name: "Summaries when busy".
String orderNoticeWords(String mode) => orderNoticeModes.where((m) => m.$1 == mode).firstOrNull?.$2 ?? 'Summaries when busy';

/// How the person hears of orders now, or null for those who do not work
/// the orders, and when it cannot be read (off on this server, offline):
/// Settings then shows no section for it.
Future<String?> readOrderNotices(Auth auth) async {
  if (!worksOrders(auth)) return null;
  try {
    final r = await auth.transport.send('GET', orderNoticesApi);
    final m = r is Map ? r['mode'] : null;
    return m is String && m.isNotEmpty ? m : 'busy';
  } on Object {
    return null;
  }
}

/// Settings' "Just for you" section with its Order notifications row,
/// [mode] the choice as read ([readOrderNotices]).
class OrderNoticesSection extends StatefulWidget {
  const OrderNoticesSection({super.key, required this.auth, required this.mode});
  final Auth auth;
  final String mode;

  @override
  State<OrderNoticesSection> createState() => _OrderNoticesSectionState();
}

class _OrderNoticesSectionState extends State<OrderNoticesSection> {
  late String _mode = widget.mode;
  bool _busy = false;

  @override
  void didUpdateWidget(OrderNoticesSection old) {
    super.didUpdateWidget(old);
    // Read again (Settings came back from a page): the server's.
    if (old.mode != widget.mode && !_busy) _mode = widget.mode;
  }

  Future<void> _pick() async {
    final now = _mode;
    if (_busy) return;
    final pick = await showTkOpenSheet<String>(context, (_) => _NoticesSheet(now));
    if (pick == null || pick == now || !mounted) return;
    setState(() => (_busy = true, _mode = pick));
    try {
      final r = await widget.auth.transport.send('PUT', orderNoticesApi, body: {'mode': pick});
      final m = r is Map ? r['mode'] : null;
      if (mounted && m is String && m.isNotEmpty) setState(() => _mode = m);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _mode = now);
      showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final mode = _mode;
    return TkSection(
      title: 'Just for you',
      inset: 56,
      children: [
        TkListRow(
          title: 'Order notifications',
          sub: orderNoticeWords(mode),
          icon: 'b-receipt',
          trailing: const TkGoes(),
          semanticsLabel: 'Order notifications: ${orderNoticeWords(mode)}. Change it',
          onTap: _busy ? null : () => unawaited(_pick()),
        ),
      ],
    );
  }
}

/// The three ways to hear of orders, the one in force ticked.
class _NoticesSheet extends StatelessWidget {
  const _NoticesSheet(this.now);
  final String now;

  @override
  Widget build(BuildContext context) => TkSheet(
    title: 'Order notifications',
    crumb: 'Just for you',
    fit: true,
    body: ListView(
      shrinkWrap: true,
      padding: EdgeInsets.fromLTRB(16, 0, 16, 22 + MediaQuery.paddingOf(context).bottom),
      children: [
        TkPanel(
          inset: 12,
          children: [for (final (v, words, what) in orderNoticeModes) TkPickRow(title: words, sub: what, on: v == now, onTap: () => Navigator.of(context).pop(v))],
        ),
        const SizedBox(height: 14),
        const TkQuiet('Just for you. Others here choose their own.'),
      ],
    ),
  );
}
