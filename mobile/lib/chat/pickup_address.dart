// "Where customers collect" (docs/spec/busy-day.md, phase 7, "Pick up
// from"; the founder's drawing of 24 December 2026): the address a
// business's pickups are collected from, asked for by the card in the
// Taskiem chat (alerts.dart) and by an order whose customer has been given
// none (page_order_card.dart). It starts from the shop page's address when
// there is one; "I have more than one place" opens Places; saved, the
// customers with an order to collect who did not know where are told.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/mobile.dart' show TkFormSheet, TkListRow, TkPanel, tkPush;
import '../kit/sheet.dart' show TkKitField, showTkSheet;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'order_places.dart' show PlacesPage;

const pickupAddressApi = '/v1/order-pickup-address';

/// "Address saved. 1 customer told where to collect".
String pickupSavedWords(int told) => told == 0 ? 'Address saved' : 'Address saved. $told ${told == 1 ? 'customer' : 'customers'} told where to collect';

/// The sheet; what to say once saved, null when put away. [place] is the
/// place an order is collected from (none: the main place).
Future<String?> askPickupAddress(BuildContext context, Auth auth, {String place = ''}) =>
    showTkSheet<String>(context, (_) => PickupAddressSheet(auth: auth, place: place));

class PickupAddressSheet extends StatefulWidget {
  const PickupAddressSheet({super.key, required this.auth, this.place = ''});
  final Auth auth;
  final String place;

  @override
  State<PickupAddressSheet> createState() => _PickupAddressSheetState();
}

class _PickupAddressSheetState extends State<PickupAddressSheet> {
  final _address = TextEditingController();

  /// The shop page's address, while the box still holds it.
  String _shop = '';
  int _waiting = 0;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _address.addListener(() => setState(() => _error = null));
    unawaited(_load());
  }

  @override
  void dispose() {
    _address.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final q = widget.place.isEmpty ? '' : '?place=${Uri.encodeQueryComponent(widget.place)}';
      final r = ((await widget.auth.transport.send('GET', '$pickupAddressApi$q')) as Map).cast<String, dynamic>();
      if (!mounted) return;
      final now = r['address'] as String? ?? '';
      // Not over what was typed while it was read.
      if (_address.text.isEmpty) _address.text = now;
      setState(() => (_shop = r['from_shop_page'] == true ? now : '', _waiting = (r['waiting'] as num?)?.toInt() ?? 0));
    } on Object catch (_) {
      // Nothing to start from: it is typed.
    }
  }

  Future<void> _save() async {
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.auth.transport.send('PUT', pickupAddressApi, body: {'address': _address.text.trim(), if (widget.place.isNotEmpty) 'place_id': widget.place});
      if (!mounted) return;
      Navigator.of(context).pop(pickupSavedWords((r as Map)['told'] is num ? (r['told'] as num).toInt() : 0));
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = errorWords(e)));
    }
  }

  Future<void> _places() async {
    await tkPush<void>(context, PlacesPage(auth: widget.auth));
    if (mounted) await _load();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkFormSheet(
      title: 'Where customers collect',
      action: _busy ? 'Saving…' : (_waiting == 0 ? 'Save' : 'Save and tell $_waiting ${_waiting == 1 ? 'customer' : 'customers'}'),
      onAction: _busy || _address.text.trim().isEmpty ? null : () => unawaited(_save()),
      children: [
        TkKitField(
          label: 'Address',
          hint: _shop.isNotEmpty && _address.text == _shop ? 'From your shop page. Change it if they collect somewhere else.' : 'Customers see this before they order.',
          child: TkTextBox(controller: _address, lines: 2, max: 300, hint: '14 Allen Avenue, Ikeja'),
        ),
        if (_error != null) Semantics(liveRegion: true, child: Text(_error!, style: tkText(size: 14, color: t.danger))),
        TkPanel(
          children: [TkListRow(title: 'I have more than one place', titleLines: 2, sub: 'Customers choose one', icon: 'b-store', onTap: _busy ? null : () => unawaited(_places()))],
        ),
      ],
    );
  }
}
