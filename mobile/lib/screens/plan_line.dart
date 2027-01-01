// The business's Taskiem plan, when it needs somebody: one quiet line over
// the home's bottom bar, as the web's bar on every page (GET
// /v1/billing/status). A tap says all of it and where it is paid: the web,
// or the word pay in the chat with Taskiem. Nothing is sold in the app.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/mobile.dart' show TkFormSheet;
import '../kit/open.dart' show TkOpen;
import '../kit/sheet.dart' show showTkSheet;
import '../theme/theme.dart';
import 'announcement.dart' show NewsLine;

/// The line for whoever pays for the plan (billing.manage), or [child].
class PlanLine extends StatefulWidget {
  const PlanLine({super.key, required this.auth, required this.child});
  final Auth auth;
  final Widget child;

  @override
  State<PlanLine> createState() => _PlanLineState();
}

class _PlanLineState extends State<PlanLine> with WidgetsBindingObserver {
  /// How long before the app, come back to, looks again.
  static const _again = Duration(minutes: 10);
  DateTime? _read;
  String? _says;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    unawaited(_load());
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    final r = _read;
    if (state == AppLifecycleState.resumed && r != null && DateTime.now().difference(r) > _again) unawaited(_load());
  }

  /// Read quietly: nothing shows when it cannot be.
  Future<void> _load() async {
    if (!widget.auth.can('billing.manage')) return;
    _read = DateTime.now();
    try {
      final r = await widget.auth.transport.send('GET', '/v1/billing/status');
      final banner = r is Map ? r['banner'] : null;
      final says = banner is Map ? banner['message'] : null;
      if (mounted) setState(() => _says = says is String && says.isNotEmpty ? says : null);
    } on Object {
      // Nothing shown.
    }
  }

  Future<void> _open(String says) => showTkSheet<void>(
    context,
    (context) => TkFormSheet(
      title: 'Your Taskiem plan',
      fit: true,
      action: 'Close',
      onAction: () => Navigator.of(context).pop(),
      children: [
        Text(
          '$says\n\nThe plan is paid for on the web, under Settings, then Billing. You can also type pay in your chat with Taskiem.',
          style: tkText(size: 16, lineHeight: 1.5, color: TkTheme.tokens(context).text),
        ),
      ],
    ),
  );

  @override
  Widget build(BuildContext context) {
    final says = _says;
    if (says == null) return widget.child;
    return TkOpen(child: NewsLine(icon: 'b-alert', words: says, label: 'Your Taskiem plan: $says', onTap: () => unawaited(_open(says))));
  }
}
