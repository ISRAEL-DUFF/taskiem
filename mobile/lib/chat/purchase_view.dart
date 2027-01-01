// An order sent to a linked business (M5 part O; web ChatBuyer.tsx
// PurchaseView), opened from Your orders: what it asks for, where it is,
// and what can be done now: confirm their quote (saying how each line is
// treated, what a business buys §6), accept their change, say all came or how many did,
// cancel, reorder; each as the person's leave allows.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../api/transport.dart';
import '../kit/list.dart';
import '../kit/look.dart' show TkBill, TkSteps;
import '../kit/mobile.dart' show TkListRow;
import '../kit/open.dart' show tkStandOut;
import '../kit/open_money.dart' show TkQuiet, TkSheetWords, TkWrong, tkOnLine;
import 'groups.dart' show askSure;
import '../kit/sheet.dart';
import '../theme/look.dart' show TkLook;
import '../theme/theme.dart';
import 'order_pay.dart' show ConfirmPays, OrderPayRows, confirmPay, orderToPay, payConfirmed, payOrder, paysOnConfirm, readPurchase;
import 'order_pay_words.dart' show askCancelPaid, payByLine, payOf, orderToBePaid, waysOf;
import 'purchases_page.dart' show showNotAllCame;
import 'tools.dart' show purchaseState;
import 'treat_line.dart';
import 'words.dart' show CardTone, naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;

/// purchases.ts answersDelivery: delivered, and not yet said what came.
bool answersDelivery(Map<String, dynamic> p) =>
    (p['link_id'] as String? ?? '').isNotEmpty && p['seller_status'] == 'delivered' && (p['short_at'] as String? ?? '').isEmpty && p['status'] != 'cancelled';

/// tradeorders.ts priceLapsed: whether the supplier's price in answer to our
/// offer has lapsed: it is asked for again.
bool priceLapsed(Map<String, dynamic> p) {
  final until = DateTime.tryParse(p['deal_until'] as String? ?? '');
  return p['seller_status'] == 'changed' && p['offer'] == true && until != null && until.isBefore(DateTime.now());
}

/// tradeorders.ts buyerSteps: what the buyer may do with it now.
({bool confirmProposed, bool acceptChange, bool cancel}) buyerSteps(Map<String, dynamic> p) {
  final linked = (p['link_id'] as String? ?? '').isNotEmpty;
  final open = p['status'] == 'sent' || p['status'] == 'confirmed';
  final proposed = linked && p['status'] == 'drafted' && p['seller_status'] == 'proposed';
  return (
    confirmProposed: proposed,
    acceptChange: linked && open && p['seller_status'] == 'changed' && p['change'] != null && !priceLapsed(p),
    cancel: proposed || (linked && open && p['cancel_asked_at'] == null && p['seller_status'] != 'delivered'),
  );
}

/// tradeorders.ts sameName: the buyer's item of the same name, "" if none.
String sameName(List<Map<String, dynamic>> items, String name) {
  final k = name.trim().toLowerCase();
  return items.where((it) => (it['name'] as String? ?? '').trim().toLowerCase() == k).map((it) => it['id'] as String).firstOrNull ?? '';
}

const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

class PurchaseView extends StatefulWidget {
  const PurchaseView({super.key, required this.auth, required this.purchase, required this.onSaved, this.onReorder});
  final Auth auth;
  final Map<String, dynamic> purchase;

  /// Something was done here, in words; null where it was said already.
  final void Function(String? words) onSaved;
  final void Function(Map<String, dynamic> purchase)? onReorder;

  @override
  State<PurchaseView> createState() => _PurchaseViewState();
}

enum _Mode { none, confirm }

class _PurchaseViewState extends State<PurchaseView> {
  Map<String, dynamic> get _p => widget.purchase;
  Transport get _t => widget.auth.transport;
  bool _busy = false;
  String? _error;
  _Mode _mode = _Mode.none;
  final Map<int, Treat> _chosen = {};

  /// Pay later chosen for their quote; until then, as it is paid when
  /// nobody says.
  bool? _payLater;
  bool get _later => _payLater ?? waysOf(_p)?.default_ == 'later';
  late final TreatChoices _choices = TreatChoices(widget.auth);

  @override
  void initState() {
    super.initState();
    _choices.addListener(_changed);
  }

  void _changed() {
    if (mounted) setState(() {});
  }

  @override
  void dispose() {
    _choices.removeListener(_changed);
    super.dispose();
  }

  String get _ref => _p['reference'] as String? ?? '';
  String get _supplier => _p['supplier'] as String? ?? '';

  Future<void> _act(String what, String words, [Object? body]) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await _t.send('POST', '/v1/stock/purchases/${Uri.encodeComponent(_p['id'] as String)}/$what', body: body ?? const {});
      widget.onSaved(words);
    } on ApiError catch (e) {
      if (mounted) setState(() => (_error = e.message, _busy = false));
    } on Offline {
      if (mounted) setState(() => (_error = 'You’re offline. Try again when you’re back online.', _busy = false));
    }
  }

  Future<void> _confirmMode() async {
    setState(() {
      _mode = _Mode.confirm;
      _error = null;
    });
    if (!_choices.ready) await _choices.load();
  }

  /// Confirms their quote with each line as asked; tracking many asks first.
  Future<void> _confirm(List<Map<String, dynamic>> lines, {Set<int> many = const {}}) async {
    setState(() => (_busy = true, _error = null));
    try {
      final body = await confirmLines(_choices, lines, _chosen);
      for (final i in many) {
        body[i] = {...body[i] ?? Treat.ofLine(lines[i], _choices).fields(), 'track_many': true};
      }
      final out = await _t.send('POST', '/v1/stock/purchases/${Uri.encodeComponent(_p['id'] as String)}/confirm-proposed', body: {'lines': body, ...confirmPay(_p, later: _later)});
      final now = (out is Map ? out['purchase'] as Map? : null)?.cast<String, dynamic>();
      // To be paid now: the ways to, over this one, before it closes.
      if (now != null && orderToBePaid(now) && mounted) {
        await payConfirmed(context, auth: widget.auth, purchase: now);
        widget.onSaved(null);
      } else {
        widget.onSaved('Confirmed $_ref');
      }
    } on ApiError catch (e) {
      final at = _int(e.body['line']);
      final code = treatCode(e);
      if (code == 'track_ask' && at < lines.length && mounted) {
        setState(() => _busy = false);
        final yes = await askTrackMany(context, e);
        if (yes == null || !mounted) return;
        if (!yes) setState(() => _chosen[at] = (_chosen[at] ?? Treat.ofLine(lines[at], _choices)).copyWith(how: 'record'));
        return _confirm(lines, many: {...many, if (yes) at});
      }
      if (code == 'track_too_many' && at < lines.length) _chosen[at] = (_chosen[at] ?? Treat.ofLine(lines[at], _choices)).copyWith(how: 'record');
      if (mounted) setState(() => (_error = code == null ? e.message : treatRefusal(e), _busy = false));
    } on Offline {
      if (mounted) setState(() => (_error = 'You’re offline. Try again when you’re back online.', _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final can = widget.auth.can;
    final manage = can('storefront.manage');
    final receive = can('table.edit');
    final st = purchaseState(_p);
    final steps = buyerSteps(_p);
    final delivery = answersDelivery(_p) && _p['status'] != 'received';
    final change = _maps(_p['change']);
    final lines = steps.acceptChange && change.isNotEmpty ? change : _maps(_p['lines']);
    // The delivery's fee, part of the total (business-links.md, "Pickup
    // or delivery"), and where it is picked up from.
    final fee = _int(_p['delivery_kobo']);
    final zone = _p['zone'] as String? ?? '';
    final pickupPlace = _p['pickup_place'] as String? ?? '';
    final total = steps.acceptChange && change.isNotEmpty
        ? change.fold<int>(0, (n, l) => n + _int(l['quantity']) * _int(l['cost_kobo'])) + fee
        : _int(_p['total_kobo']);
    final ordered = _maps(_p['lines']);
    // Accepted, and to be paid now: Pay is what is left to do.
    final pay = payOf(_p);
    final unpaid = orderToBePaid(_p);
    final paid = pay?.paidAt != null;
    final delivered = DateTime.tryParse(_p['delivered_at'] as String? ?? '')?.toLocal();
    // Under the one button, in words: the other things it may do.
    final Widget? main;
    final others = <Widget>[];
    if (_mode == _Mode.confirm) {
      main = TkCta(
        label: _busy ? 'Confirming…' : paysOnConfirm(widget.auth, _p, later: _later) ? 'Confirm and pay ${naira(total)}' : 'Confirm the order',
        onTap: _busy || !_choices.ready || [for (var i = 0; i < ordered.length; i++) _chosen[i] ?? Treat.ofLine(ordered[i], _choices)].any((x) => !x.ready)
            ? null
            : () => _confirm(ordered),
      );
      others.add(TkGhostButton(label: 'Not now', onTap: _busy ? null : () => setState(() => (_mode = _Mode.none, _error = null))));
    } else {
      final reorder = widget.onReorder != null && !delivery && !unpaid;
      main = manage && steps.confirmProposed
          ? TkCta(label: 'Confirm their quote', onTap: _busy ? null : _confirmMode)
          : manage && steps.acceptChange
          ? TkCta(label: 'Accept the change', onTap: _busy ? null : () => _act('accept-change', 'Accepted the change to $_ref'))
          : receive && delivery
          ? TkCta(label: 'All came', onTap: _busy ? null : () => _act('all-came', 'All of $_ref came'))
          : unpaid && can('invoice.manage')
          ? TkCta(label: 'Pay ${naira(_int(_p['total_kobo']))}', onTap: _busy ? null : _pay)
          : reorder
          ? TkCta(label: 'Reorder', onTap: () => widget.onReorder!(_p))
          : null;
      if (receive && delivery) others.add(TkGhostButton(label: 'Not all came', onTap: _busy ? null : _short));
      if (reorder && (steps.confirmProposed || steps.acceptChange)) others.add(TkGhostButton(label: 'Reorder', onTap: () => widget.onReorder!(_p)));
      if (manage && steps.cancel && !delivery) {
        others.add(
          TkGhostButton(
            label: steps.confirmProposed ? 'Decline' : 'Cancel the order',
            danger: true,
            onTap: _busy
                ? null
                : () async {
                    final ask = paid ? askCancelPaid(_ref, _supplier, _int(_p['total_kobo'])) : (title: 'Cancel $_ref?', body: '$_supplier is told.', ok: 'Cancel the order');
                    final yes = await askSure(context, title: ask.title, body: ask.body, ok: ask.ok, danger: true, icon: 'b-box', cancel: 'Keep it');
                    if (yes) await _act('cancel', paid ? 'Asked $_supplier to cancel $_ref' : 'Cancelled $_ref');
                  },
          ),
        );
      }
    }
    final quiet = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    const struck = TextStyle(decoration: TextDecoration.lineThrough);
    final note = _p['seller_note'] as String? ?? '';

    return TkSheetStep(
      open: _mode != _Mode.none,
      onBack: () => setState(() => (_mode = _Mode.none, _error = null)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Expanded(
            child: TkFormBody(
              children: [
                tkOnLine(
                  Text.rich(
                    TextSpan(
                      text: '$_supplier · ',
                      children: [
                        TextSpan(
                          text: st.word,
                          style: tkStandOut(st.tone == CardTone.danger ? look.redInk : st.tone == CardTone.warn ? look.orangeInk : look.accent),
                        ),
                      ],
                    ),
                    style: tkText(size: 15, lineHeight: 1.4, color: t.muted),
                  ),
                ),
                if (st.step != null) tkOnLine(TkSteps(steps: [for (final (i, s) in st.steps.indexed) (label: s, when: '', done: i <= st.step!)])),
                if (steps.acceptChange)
                  TkSheetWords('$_supplier changed it${(_p['counter'] as String? ?? '').isNotEmpty ? ': “${_p['counter']}”' : ''}. It comes to ${naira(total)} now, from ${naira(_int(_p['total_kobo']))}.'),
                if (_mode == _Mode.none) ...[
                  TkBill(
                    lines: [
                      for (final (i, l) in lines.indexed)
                        () {
                          final n = _int(l['quantity']);
                          final each = _int(l['cost_kobo']);
                          // Their change: what it was, struck through.
                          final was = identical(lines, change) ? ordered.where((o) => o['item_id'] == l['item_id'] && l['item_id'] != null).firstOrNull ?? (ordered.length == change.length ? ordered[i] : null) : null;
                          final fewer = was != null && _int(was['quantity']) != n;
                          final dearer = was != null && _int(was['cost_kobo']) != each;
                          return (
                            name: '$n × ${l['item'] ?? ''}',
                            sub: '',
                            under: each == 0
                                ? null
                                : Text.rich(
                                    TextSpan(
                                      children: [
                                        if (fewer) ...[TextSpan(text: '${_int(was['quantity'])}', style: struck), TextSpan(text: ' $n · ', style: tkStandOut(look.orangeInk))],
                                        if (dearer) TextSpan(text: naira(_int(was['cost_kobo'])), style: struck),
                                        TextSpan(text: '${dearer ? ' ' : ''}${naira(each)} each', style: dearer ? tkStandOut(look.orangeInk) : null),
                                      ],
                                    ),
                                    semanticsLabel: '${fewer ? 'not ${_int(was['quantity'])}, $n · ' : ''}${dearer ? 'not ${naira(_int(was['cost_kobo']))}, ' : ''}${naira(each)} each',
                                    style: quiet,
                                  ),
                            amount: each != 0 ? naira(n * each) : 'No price',
                          );
                        }(),
                      if (fee > 0) (name: zone.isEmpty ? 'Delivery' : 'Delivery · $zone', sub: '', under: null, amount: naira(fee)),
                    ],
                    total: naira(total),
                  ),
                  if (OrderPayRows.has(_p, seller: false)) OrderPayRows(auth: widget.auth, order: _p, seller: false),
                  if (unpaid) TkQuiet(payByLine(pay?.by, DateTime.now())),
                  if (pickupPlace.isNotEmpty) TkListRow(title: 'Pick up from $pickupPlace', titleLines: 3, icon: 'b-pin', chevron: false),
                  if (note.isNotEmpty) TkListRow(title: '“$note”', titleLines: 6, icon: 'b-chat', chevron: false),
                  if (delivered != null) TkSheetWords('Delivered ${delivered.day} ${_months[delivered.month - 1]}'),
                ] else if (!_choices.ready)
                  const TkLoading(rows: 2, label: 'Loading your stock items and labels…')
                else
                  for (var i = 0; i < ordered.length; i++)
                    TreatQuestion(
                      key: ValueKey('confirm:$i'),
                      item: ordered[i]['item'] as String? ?? '',
                      supplier: _supplier,
                      quantity: _int(ordered[i]['quantity']),
                      unit: ordered[i]['unit'] as String?,
                      value: _chosen[i] ?? Treat.ofLine(ordered[i], _choices),
                      choices: _choices,
                      asked: ordered[i]['unconfirmed'] == true,
                      onChanged: _busy ? null : (v) => setState(() => _chosen[i] = v),
                    ),
                if (_mode == _Mode.confirm && _choices.ready)
                  if (waysOf(_p) case final w?)
                    ConfirmPays(ways: w, later: _later, onLater: _busy ? null : (v) => setState(() => _payLater = v), total: total, seller: _supplier, pays: can('invoice.manage')),
                if (_error != null) TkWrong(_error!),
              ],
            ),
          ),
          if (main != null || others.isNotEmpty)
            TkSheetFoot(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  ?main,
                  if (others.isNotEmpty) ...[
                    if (main != null) const SizedBox(height: 6),
                    // Side by side; with large text one under another, so
                    // each keeps its words.
                    if (others.length > 1 && MediaQuery.textScalerOf(context).scale(10) <= 13)
                      Row(children: [for (final o in others) Expanded(child: o)])
                    else
                      ...others,
                  ],
                ],
              ),
            ),
        ],
      ),
    );
  }

  /// The ways to pay for it, over this one; paid, or on its way, it closes
  /// as any step done here does.
  Future<void> _pay() async {
    var landed = false;
    final done = await payOrder(context, auth: widget.auth, order: orderToPay(_p), onPaid: (_, r) => landed = r.state != 'failed');
    if (done && !landed) {
      // By transfer: it may have come while its sheet was open.
      try {
        landed = !orderToBePaid(await readPurchase(widget.auth, _p['id'] as String));
      } on Object {
        // It stays to be paid here till it is read again.
      }
    }
    if (landed && mounted) widget.onSaved(null);
  }

  /// How many of each came, in a sheet over this one.
  Future<void> _short() async {
    final done = await showNotAllCame(context, widget.auth, _p);
    if (done && mounted) widget.onSaved('Told $_supplier what came of $_ref');
  }
}
