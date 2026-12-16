// "I'm on it" on an order's own screen (docs/spec/busy-day.md, "Taking"):
// one row saying who is on the order, with I'm on it in green words, or Let
// go once it is the person's own. Only for an open order (its `stage` not
// done or cancelled); a customer's order and a linked business's alike, by
// the order's reference.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../theme/look.dart';

/// The stages an order is still open in.
const openOrderStages = {'to_accept', 'awaiting', 'working', 'working2', 'ready', 'on_the_way'};

/// Whether [order] (an order's own JSON) is open, by its `stage`; an order
/// with no stage (an older server) shows no row.
bool orderTakeShows(Map<String, dynamic> order) => openOrderStages.contains(order['stage']);

/// The row: "You're on it" with Let go, "Ada is on it" or "Nobody is on it
/// yet" with I'm on it.
class OrderTakeRow extends StatefulWidget {
  const OrderTakeRow({super.key, required this.auth, required this.reference, required this.order});
  final Auth auth;
  final String reference;

  /// The order's JSON: its `taken` ({name, mine}) when the server says.
  final Map<String, dynamic> order;

  @override
  State<OrderTakeRow> createState() => _OrderTakeRowState();
}

class _OrderTakeRowState extends State<OrderTakeRow> {
  /// Who is on it, as last known: null nobody; mine the person.
  ({String name, bool mine})? _taken;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _taken = _from(widget.order);
  }

  @override
  void didUpdateWidget(OrderTakeRow old) {
    super.didUpdateWidget(old);
    // The order read again: the server's word, always (it leaves taken
    // out when nobody is on it: let go, or left idle).
    if (!identical(widget.order, old.order)) _taken = _from(widget.order);
  }

  static ({String name, bool mine})? _from(Map<String, dynamic> o) {
    final t = o['taken'];
    if (t is! Map) return null;
    return (name: (t['name'] as String?) ?? '', mine: t['mine'] == true);
  }

  String get _ref => Uri.encodeComponent(widget.reference);

  Future<void> _take() async {
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '/v1/orders/$_ref/take', body: const {});
      if (mounted) setState(() => _taken = (name: '', mine: true));
      if (mounted) showTkToast(context, 'You’re on it');
    } on ApiError catch (e) {
      final by = e.body['taken_by'];
      if (mounted && by is Map) setState(() => _taken = (name: (by['name'] as String?) ?? '', mine: false));
      if (mounted) showTkToast(context, e.message, error: true);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _letGo() async {
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '/v1/orders/$_ref/let-go', body: const {});
      if (mounted) setState(() => _taken = null);
      if (mounted) showTkToast(context, 'Let go. Anyone can take it now');
    } on ApiError catch (e) {
      if (mounted) showTkToast(context, e.message, error: true);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final taken = _taken;
    final mine = taken?.mine ?? false;
    final first = (taken?.name ?? '').split(' ').first;
    final title = mine
        ? 'You’re on it'
        : taken == null
        ? 'Nobody is on it yet'
        : '${first.isEmpty ? 'Someone' : first} is on it';
    return TkSection(
      inset: 56,
      children: [
        TkListRow(
          title: title,
          titleLines: 3,
          icon: 'b-hand',
          square: look.teal,
          chevron: false,
          merge: false,
          trailing: TkTextButton(
            label: mine ? 'Let go' : 'I’m on it',
            semantics: mine ? 'Let go of order ${widget.reference}' : 'I’m on order ${widget.reference}',
            lines: 2,
            onTap: _busy ? null : () => unawaited(mine ? _letGo() : _take()),
          ),
        ),
      ],
    );
  }
}
