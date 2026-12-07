// A sales person's app (docs/ecommerce.md): someone with the Sales person
// role and nothing else has the order desk and nothing else, as the gate
// role has the gate; the server refuses every other route. This phase
// shows the orders given to them; calling and answering are on the web
// until the desk is built here (docs/spec/ecommerce.md, E1).

import 'package:flutter/services.dart' show SystemUiOverlayStyle;
import 'package:flutter/widgets.dart';

import '../chat/words.dart' show naira;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/mobile.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import '../school/school_words.dart' show kobo, mapOf, maps, str;
import 'auth.dart';

/// Where an order goes and where the buyer came from, as the web's desk
/// says it (web/src/lib/desk.ts whereWords).
String deskWhere(Map<String, dynamic> o) => [
  if (o['fulfilment'] == 'delivery')
    (str(o['zone']).isEmpty ? 'Delivery' : 'Delivery to ${str(o['zone'])}')
  else if (o['fulfilment'] == 'pickup')
    'Pickup',
  if (str(o['source']).isNotEmpty) 'From ${str(o['source'])}',
].join(' · ');

class SalesDeskScreen extends StatefulWidget {
  const SalesDeskScreen({
    super.key,
    required this.auth,
    required this.onSignOut,
  });
  final Auth auth;
  final VoidCallback onSignOut;

  @override
  State<SalesDeskScreen> createState() => _SalesDeskScreenState();
}

class _SalesDeskScreenState extends State<SalesDeskScreen> {
  List<Map<String, dynamic>>? _orders;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = mapOf(
        await widget.auth.transport.send(
          'GET',
          '/v1/desk/orders',
          query: {'state': 'new'},
        ),
      );
      if (mounted)
        setState(() => (_orders = maps(r?['orders']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final pad = MediaQuery.paddingOf(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final orders = _orders;
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      child: TkAppLook(
        child: ColoredBox(
          color: look.ground,
          child: Padding(
            padding: EdgeInsets.fromLTRB(16, pad.top + 10, 16, pad.bottom + 16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Semantics(
                        header: true,
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              widget.auth.me?.tenantName ?? 'Business',
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: tkText(
                                size: 20,
                                weight: 700,
                                color: t.text,
                              ),
                            ),
                            Text(
                              'Desk',
                              style: tkText(size: 14, color: t.muted),
                            ),
                          ],
                        ),
                      ),
                    ),
                    TkLink(label: 'Refresh', bold: true, onTap: _load),
                    const SizedBox(width: 16),
                    TkLink(
                      label: 'Sign out',
                      bold: true,
                      onTap: widget.onSignOut,
                    ),
                  ],
                ),
                const SizedBox(height: 14),
                Expanded(
                  child: ListView(
                    padding: EdgeInsets.zero,
                    children: [
                      if (_error != null) TkEmpty(icon: 'b-alert', title: 'Your orders could not be read', line: _error),
                      if (orders == null && _error == null) const TkLoading(),
                      if (orders != null && orders.isEmpty)
                        const TkEmpty(
                          icon: 'b-receipt',
                          title: 'No order is waiting for you',
                          line: 'An order given to you shows here.',
                        ),
                      if (orders != null && orders.isNotEmpty)
                        TkSection(
                          title: 'To call',
                          children: [
                            for (final o in orders)
                              TkListRow(
                                icon: 'b-receipt',
                                title: str(o['summary']).isEmpty
                                    ? str(o['reference'])
                                    : str(o['summary']),
                                sub: [
                                  naira(kobo(o['total_kobo'])),
                                  deskWhere(o),
                                ].where((x) => x.isNotEmpty).join(' · '),
                                chevron: false,
                              ),
                          ],
                        ),
                      if (orders != null && orders.isNotEmpty)
                        Padding(
                          padding: const EdgeInsets.only(top: 12),
                          child: Text(
                            'To call a buyer and answer an order, open Taskiem in your browser and sign in there.',
                            style: tkText(size: 14, color: t.muted),
                          ),
                        ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
