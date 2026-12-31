// Orders from customers' messages (web CustomerOrders.tsx,
// lib/customerorders.ts; docs/spec/chat-five-more-flows.md phase 2), on
// paper (docs/spec/mobile-app-look.md, "The order read from their message").
// A small slip above a customer's reply box: what the order comes to, where
// it stands, and what it waits for one question at a time. See the order
// brings the whole of it up over the chat, to change. Nothing goes to the
// customer until a person presses Ask them, Send to confirm, Send again or
// Confirm.

import 'dart:async';

import 'package:flutter/scheduler.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ItemOption;
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/boxes.dart' show TkBoxesWait;
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/motion.dart';
import '../kit/open.dart' show TkOpen;
import '../kit/paper_sheet.dart';
import '../kit/polling.dart';
import '../kit/sheet.dart' show showTkSheet;
import '../kit/slip.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure;
import 'option_groups.dart' show pickChoices;
import 'stock_page.dart' as stock show feeKobo;
import 'words.dart' show CardTone, naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

/// customerorders.ts workingOn: the order being worked on, one at a time.
Map<String, dynamic>? workingOn(List<Map<String, dynamic>> list) => list.where((d) => d['status'] == 'open' || d['status'] == 'asked').firstOrNull;

/// An order with nothing on it yet (Start an order): what to do is said,
/// not a warning (the founder, 27 December 2026).
bool _empty(Map<String, dynamic> d) => d['status'] == 'open' && _maps(d['lines']).isEmpty;

/// customerorders.ts orderPill: where the order stands, in plain words.
({String word, CardTone tone}) orderPill(Map<String, dynamic> d) {
  final q = _int(d['questions']);
  switch (d['status']) {
    case 'asked' when d['changed_since_sent'] == true:
      return (word: 'Changed', tone: CardTone.warn);
    case 'asked':
      return (word: 'Waiting for them', tone: CardTone.plain);
    case 'dropped':
      return (word: 'Dropped', tone: CardTone.plain);
    case 'open':
      // Just started: nothing is wrong with it, it waits for its items.
      if (_empty(d)) return (word: 'New', tone: CardTone.plain);
      if (q > 0) return (word: q == 1 ? '1 question' : '$q questions', tone: CardTone.warn);
      return d['ready'] == true ? (word: 'Ready to confirm', tone: CardTone.lime) : (word: 'Needs you', tone: CardTone.warn);
  }
  return switch (d['order_status']) {
    'awaiting_payment' => (word: 'Waiting for payment', tone: CardTone.warn),
    'paid' => (word: 'Paid', tone: CardTone.lime),
    'dispatched' || 'on_the_way' => (word: 'On the way', tone: CardTone.lime),
    'arrived' => (word: 'Arrived', tone: CardTone.lime),
    'completed' => (word: 'Delivered', tone: CardTone.lime),
    'expired' => (word: 'Not paid in time', tone: CardTone.danger),
    'cancelled' || 'declined' => (word: 'Cancelled', tone: CardTone.danger),
    _ => (word: 'Confirmed', tone: CardTone.lime),
  };
}

/// customerorders.ts sentState: an order sent to the customer to confirm,
/// as its card says it: sent (their yes confirms it), or changed since it
/// was sent (Send again); null for any other.
({bool changed, String words})? sentState(Map<String, dynamic> d, String? name) {
  if (d['status'] != 'asked') return null;
  if (d['changed_since_sent'] == true) return (changed: true, words: 'Changed since you sent it');
  if (d['to_confirm'] == true) return (changed: false, words: 'Sent to ${name == null || name.isEmpty ? 'them' : name}. Their yes confirms it');
  return null;
}

/// customerorders.ts saidWords: when, and the order's note: theirs or the
/// staff's, it is on the order they are sent.
String saidWords(Map<String, dynamic> d) => [_str(d['when']), if (_str(d['note']).isNotEmpty) 'Note: ${_str(d['note'])}'].where((x) => x.isNotEmpty).join(' · ');

/// customerorders.ts PAY_WORDS.
const payWords = {
  'transfer': 'They pay now, by bank transfer (we send them the page)',
  'on_delivery': 'They pay when it arrives',
  'later': 'I’ll arrange payment with them',
};

/// customerorders.ts CONFIRMED_PAY_WORDS: how a confirmed order is paid,
/// where staff said so on They've already agreed (New order).
const confirmedPayWords = {
  'cash': 'Paid in cash',
  'bank_transfer': 'Paying by transfer · matched when it comes in',
};

/// customerorders.ts payChoices: the page only when the business has one;
/// at the door only for a delivery.
List<String> payChoices(Map<String, dynamic> d, bool payPage) => [if (payPage) 'transfer', if (d['fulfilment'] == 'delivery') 'on_delivery', 'later'];

/// customerorders.ts payNow: as set, else the first choice.
String payNow(Map<String, dynamic> d, bool payPage) {
  final c = payChoices(d, payPage);
  return c.contains(d['pay']) ? d['pay'] as String : c.first;
}

/// customerorders.ts lineWords: "2 × Jollof rice plate", or their words.
/// A line that is an item, or a one-off line staff put on this order only
/// (`own`: a name, a price and how many, with no item).
bool lineIsItem(Map<String, dynamic> l) => _str(l['item_id']).isNotEmpty || l['own'] == true;

String lineWords(Map<String, dynamic> l) {
  if (!lineIsItem(l)) return '“${_str(l['said'])}”';
  final chose = lineChose(l);
  return '${_int(l['quantity']) > 0 ? '${_int(l['quantity'])} × ' : ''}${_str(l['name'])}${chose.isEmpty ? '' : ' ($chose)'}';
}

const _units = {
  'bag', 'bags', 'carton', 'cartons', 'ctn', 'ctns', 'crate', 'crates', 'piece', 'pieces', 'pcs', 'pc', 'pack', 'packs', 'packet', 'packets', //
  'tin', 'tins', 'bottle', 'bottles', 'box', 'boxes', 'sachet', 'sachets', 'roll', 'rolls', 'dozen', 'kg', 'kilo', 'kilos', 'litre', 'litres', //
  'tuber', 'tubers', 'basket', 'baskets', 'paint', 'mudu', 'derica', 'keg', 'kegs', 'tray', 'trays', 'plate', 'plates', 'wrap', 'wraps', //
  'loaf', 'loaves', 'bar', 'bars', 'cup', 'cups', 'gallon', 'gallons', 'portion', 'portions',
};
const _numberWords = {'a', 'an', 'one', 'two', 'three', 'four', 'five', 'six', 'seven', 'eight', 'nine', 'ten', 'eleven', 'twelve'};

/// customerorders.ts newProductName: a new product's name from what a
/// customer wrote ("3 crates of malt" is "Malt").
String newProductName(String? said) {
  final w = (said ?? '').trim().split(RegExp(r'\s+')).where((x) => x.isNotEmpty).toList();
  // How many is said once: a number after it is the name's ("3 crates of
  // 33 export" is "33 export").
  var counted = false;
  bool aside(String x) {
    final l = x.toLowerCase();
    if (RegExp(r'^\d+$').hasMatch(x) || _numberWords.contains(l)) {
      if (counted) return false;
      counted = true;
      return true;
    }
    return _units.contains(l) || l == 'of';
  }

  while (w.length > 1 && aside(w.first)) {
    w.removeAt(0);
  }
  final name = w.join(' ');
  return name.isEmpty ? '' : name[0].toUpperCase() + name.substring(1);
}

/// customerorders.ts MAX_PRICE_KOBO: the most a line's price is on an
/// order, ₦10,000,000, as the server takes it.
const maxPriceKobo = 1000000000;

/// customerorders.ts priceKobo: a typed price in kobo, read as the server
/// reads money ("1,500", "₦1,500.50", "1.5k", "2m"); a comma before one or
/// two digits and k or m is a decimal point ("1,5k" is ₦1,500), any other
/// comma groups thousands ("1,50" is no amount). null when empty, -1 when
/// it is not an amount.
int? priceKobo(String text) {
  var t = text.replaceAll(RegExp(r'[₦\s]'), '').replaceFirst(RegExp(r'^(NGN|N)', caseSensitive: false), '').toLowerCase();
  if (t.isEmpty) return null;
  if (RegExp(r'^\d+,\d{1,2}[km]$').hasMatch(t)) {
    t = t.replaceFirst(',', '.');
  } else if (t.contains(',')) {
    if (!RegExp(r'^\d{1,3}(,\d{3})+(\.\d+)?[km]?$').hasMatch(t)) return -1;
    t = t.replaceAll(',', '');
  }
  final m = RegExp(r'^(\d+(?:\.\d+)?)(k|m)?$').firstMatch(t);
  if (m == null) return -1;
  if (m.group(2) == null && RegExp(r'\.\d{3,}$').hasMatch(m.group(1)!)) return -1;
  final n = double.parse(m.group(1)!) * (m.group(2) == 'k' ? 1000 : (m.group(2) == 'm' ? 1000000 : 1));
  // Far past the most a price is: said as more than it, never rounded
  // past what a number holds.
  if (n * 100 > maxPriceKobo) return maxPriceKobo + 1;
  return (n * 100).round();
}

/// customerorders.ts priceProblem: why a typed price cannot be used yet,
/// or '' when it can (or nothing is typed).
String priceProblem(String text) {
  final k = priceKobo(text);
  if (k == null) return '';
  if (k < 0) return 'Type the price in naira, like 1500, 1,500 or 1.5k.';
  if (k < 1) return 'A price is more than ₦0.';
  if (k > maxPriceKobo) return 'A price is at most ₦10,000,000.';
  return '';
}

/// customerorders.ts askedFor: the customer's own unit, under a line whose
/// number came from it ("Asked for 2 cartons"); '' when they said none.
String askedFor(Map<String, dynamic> l) {
  if (_str(l['asked_for']).isNotEmpty) return 'Asked for ${_str(l['asked_for'])}';
  if (_str(l['said_unit']).isNotEmpty && _int(l['said_quantity']) > 0) return 'Asked for ${_int(l['said_quantity'])} ${_str(l['said_unit'])}';
  return '';
}

/// The choices a line has, as said: "Large, Extra beef"; '' for none.
String lineChose(Map<String, dynamic> l) => _maps(l['options']).map((o) => _str(o['choice'])).where((x) => x.isNotEmpty).join(', ');

/// customerorders.ts lineKobo: what a line comes to, if it can be said.
int? lineKobo(Map<String, dynamic> l) {
  if (!lineIsItem(l) || _int(l['quantity']) == 0 || l['no_price'] == true) return null;
  return _int(l['price_kobo']) * _int(l['quantity']);
}

/// customerorders.ts lineNote: why a line waits, or what is short. The web
/// goes on to say what to do about it; here the answers are right under it.
String lineNote(Map<String, dynamic> l) {
  if (!lineIsItem(l) && l['ask'] == null) return 'Not in your products yet.';
  if (l['no_price'] == true) return 'No price in your catalogue: give one.';
  if (l['out'] == true) return l['left'] != null && _int(l['left']) > 0 ? 'Only ${_int(l['left'])} left.' : 'Out of stock.';
  return '';
}

/// customerorders.ts orderSource: the card's kicker.
String orderSource(Map<String, dynamic> d) => d['by_reader'] == true ? 'Order from their message' : 'Order';

/// What the business sells, and its pickup places, as a pick's lines.
List<TkPaperChoice> _itemChoices(List<Map<String, dynamic>> items) => [for (final it in items) (id: _str(it['id']), name: _str(it['name']), sub: '', price: it['price_kobo'] == null ? '' : naira(_int(it['price_kobo'])))];
List<TkPaperChoice> _shopChoices(List<Map<String, dynamic>> shops) => [for (final p in shops) (id: _str(p['id']), name: _str(p['name']), sub: _str(p['address']).trim(), price: '')];

/// A line that waits for an answer: a question to the customer, a thing not
/// in the products, a price to give.
bool _waiting(Map<String, dynamic> l) => l['ask'] != null || !lineIsItem(l) || l['no_price'] == true;

/// What a waiting line asks.
String _question(Map<String, dynamic> l) => l['ask'] is Map ? _str((l['ask'] as Map)['text']) : lineNote(l);

/// What a line is called to a screen reader.
String _what(Map<String, dynamic> l) => _str(l['name']).isNotEmpty ? _str(l['name']) : (_str(l['said']).isNotEmpty ? _str(l['said']) : 'this line');

String _lineKey(Map<String, dynamic> l, int i) => '${l['id'] ?? '$i ${l['item_id'] ?? l['said']}'}';

String _count(Map<String, dynamic> d) {
  final n = _maps(d['lines']).length;
  return '$n item${n == 1 ? '' : 's'}';
}

TkStampTone _tone(CardTone c) => switch (c) {
  CardTone.warn => TkStampTone.warn,
  CardTone.lime => TkStampTone.good,
  CardTone.danger => TkStampTone.bad,
  _ => TkStampTone.quiet,
};

/// The orders of one customer's conversation, followed as the thread is.
class CustomerOrders extends StatefulWidget {
  const CustomerOrders({super.key, required this.auth, required this.chatId, required this.canSend, this.name, this.follow = true, this.maxHeight = double.infinity, this.reload});
  final Auth auth;

  /// The customer's name: "Sent to Bola. Their yes confirms it".
  final String? name;

  /// Read again when it changes: an order said by voice put in the form
  /// (Change it, voice V7).
  final Listenable? reload;
  final String chatId;

  /// The customer can be written to (not stopped, not erased).
  final bool canSend;

  /// Read again every 4 seconds: a customer's answer lands on the card.
  final bool follow;

  /// The most it takes of the conversation (the rest is the thread's); past
  /// it (large text, the keyboard up) it scrolls.
  final double maxHeight;

  @override
  State<CustomerOrders> createState() => _CustomerOrdersState();
}

class _CustomerOrdersState extends State<CustomerOrders> with Polling {
  Map<String, dynamic>? _data;
  String? _error;
  bool _busy = false;
  ({String id, String error})? _told;
  int _asked = 0;

  /// The order being worked on, if there is one.
  _Work? _work;

  Transport get _t => widget.auth.transport;

  @override
  void initState() {
    super.initState();
    _load();
    if (widget.follow) startPolling(const Duration(seconds: 4), _load);
    widget.reload?.addListener(_load);
  }

  @override
  void dispose() {
    widget.reload?.removeListener(_load);
    _work
      ?..finish()
      ..letGo();
    super.dispose();
  }

  @override
  void didUpdateWidget(CustomerOrders old) {
    super.didUpdateWidget(old);
    _work?.about(widget.name, widget.canSend);
  }

  /// What was read, before it is drawn.
  void _read(Map<String, dynamic> data) {
    final d = workingOn(_maps(data['orders']));
    final now = _work;
    if (now != null && d != null && now.d['id'] == d['id']) return now.read(d, data);
    now
      ?..finish()
      ..letGo();
    _work = d == null
        ? null
        : _Work(
            auth: widget.auth,
            d: d,
            data: data,
            name: widget.name,
            canSend: widget.canSend,
            onChanged: _load,
            onTold: (id, error) {
              if (mounted) setState(() => _told = error == null ? null : (id: id, error: error));
            },
          );
  }

  Future<void> _load() async {
    final asked = ++_asked;
    try {
      final r = (await _t.send('GET', '/v1/customer-chats/${Uri.encodeComponent(widget.chatId)}/orders') as Map).cast<String, dynamic>();
      if (!mounted || asked != _asked) return;
      _read(r);
      setState(() => (_data = r, _error = null));
    } on Object catch (e) {
      if (mounted && asked == _asked && _data == null) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _run(Future<void> Function() f, [String done = '']) async {
    setState(() => (_busy = true, _error = null));
    String? failed;
    try {
      await f();
      if (mounted && done.isNotEmpty) showTkToast(context, done);
    } on Object catch (e) {
      failed = errorWords(e);
    }
    // Read again, then say what went wrong: the read does not wipe it.
    await _load();
    if (mounted) setState(() => (_busy = false, _error = failed));
  }

  @override
  Widget build(BuildContext context) {
    final data = _data;
    final orders = _maps(data?['orders']);
    final working = _work;
    // A confirmed order is in Orders and the customer's Sales; here only when
    // it did not reach them (the founder, 27 December 2026).
    final told = _told;
    final unsent = working != null || told == null ? null : orders.where((d) => d['id'] == told.id && d['status'] == 'confirmed').firstOrNull;
    final slips = [
      if (_error != null) TkIn(key: const ValueKey('error'), duration: const Duration(milliseconds: 240), dy: 4, child: TkSlip(top: 12, child: _Wrong(_error!))),
      if (working != null) TkIn(key: ValueKey(working.d['id']), duration: const Duration(milliseconds: 320), dy: 10, child: _WorkingSlip(working)),
      if (told != null && unsent != null)
        TkIn(
          key: ValueKey('unsent ${unsent['id']}'),
          duration: const Duration(milliseconds: 320),
          dy: 10,
          child: _UnsentSlip(
            d: unsent,
            told: told.error,
            onAgain: _busy
                ? null
                : () => _run(() async {
                    await _t.send('POST', '/v1/order-drafts/${Uri.encodeComponent(_str(unsent['id']))}/tell', body: const {});
                    if (mounted) setState(() => _told = null);
                  }, 'Sent to them'),
          ),
        ),
      if (data != null && working == null && widget.canSend)
        StartOrderButton(
          key: const ValueKey('start'),
          onTap: _busy ? null : () => _run(() => _t.send('POST', '/v1/customer-chats/${Uri.encodeComponent(widget.chatId)}/orders', body: const {})),
        ),
    ];
    final body = SingleChildScrollView(
      padding: slips.isEmpty ? EdgeInsets.zero : const EdgeInsets.fromLTRB(8, 4, 8, 8),
      child: TkOpen(
        child: TkOnPaper(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final (i, s) in slips.indexed) Padding(key: s.key, padding: EdgeInsets.only(top: i == 0 ? 0 : 8), child: s),
            ],
          ),
        ),
      ),
    );
    return ConstrainedBox(
      constraints: BoxConstraints(maxHeight: widget.maxHeight),
      // Its top moves smoothly as a question is answered or it is confirmed.
      child: tkStill(context) ? body : AnimatedSize(duration: const Duration(milliseconds: 260), curve: Tk.ease, alignment: Alignment.topCenter, child: body),
    );
  }
}

/// What went wrong, in red on the paper.
class _Wrong extends StatelessWidget {
  const _Wrong(this.words);
  final String words;

  @override
  Widget build(BuildContext context) => TkSlipSays('b-warn', words, ink: TkPaperLook.of(context).bad, live: true, size: 14);
}

/// A confirmed order that did not reach the customer: why, and Send it again.
class _UnsentSlip extends StatelessWidget {
  const _UnsentSlip({required this.d, required this.told, required this.onAgain});
  final Map<String, dynamic> d;
  final String told;
  final VoidCallback? onAgain;

  @override
  Widget build(BuildContext context) {
    final pill = orderPill(d);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: 'Order ${_str(d['reference'])}',
      child: TkSlip(
        strips: [TkPaperStrip(answers: true, child: TkSlipAnswers([slipAnswer('Send it again', onAgain)]))],
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkSlipTop(label: 'Order ${_str(d['reference'])}', figure: naira(_int(d['total_kobo'])), after: '· ${_count(d)}', stamp: pill.word, tone: _tone(pill.tone), under: confirmedPayWords[d['pay']] ?? ''),
            Padding(padding: const EdgeInsets.only(top: 5), child: _Wrong('Not sent to them: $told')),
          ],
        ),
      ),
    );
  }
}

/// What is written for one line and not sent yet: how many, its price, a new
/// product. The same on the small slip and in the whole order.
class _Written {
  _Written(String said, VoidCallback changed) : name = TextEditingController(text: newProductName(said)) {
    for (final c in _all) {
      c.addListener(changed);
    }
  }
  final howMany = TextEditingController(), price = TextEditingController(), newPrice = TextEditingController();
  final TextEditingController name;
  bool adding = false;

  List<TextEditingController> get _all => [howMany, price, name, newPrice];

  void dispose() {
    for (final c in _all) {
      c.dispose();
    }
  }
}

/// The order being worked on: what is saved, what is written and not saved,
/// and what changes it. Held by its small slip, and by the whole order while
/// that is up.
class _Work extends ChangeNotifier {
  _Work({required this.auth, required this.d, required this.data, required this.name, required this.canSend, required this.onChanged, required this.onTold}) {
    address.text = _str(d['address']);
    fee.text = _feeOf(d);
    note.text = _str(d['note']);
    note.addListener(_say);
    address.addListener(_say);
    fee.addListener(_say);
  }

  final Auth auth;
  Map<String, dynamic> d, data;
  String? name;
  bool canSend;
  final Future<void> Function() onChanged;
  final void Function(String id, String? error) onTold;

  bool busy = false;

  /// It is no longer the order being worked on (confirmed, dropped).
  bool over = false;
  String? error;

  // The choices show at once; the saved order follows.
  String? _pay, _getBy;
  final address = TextEditingController(), fee = TextEditingController(), note = TextEditingController();
  final _written = <String, _Written>{};
  int _holders = 1;
  bool _gone = false;

  static String _feeOf(Map<String, dynamic> d) => _int(d['delivery_kobo']) > 0 ? naira(_int(d['delivery_kobo'])).replaceFirst('₦', '') : '';

  void hold() => _holders++;

  void letGo() {
    if (--_holders > 0) return;
    _gone = true;
    address.dispose();
    fee.dispose();
    note.dispose();
    for (final w in _written.values) {
      w.dispose();
    }
    dispose();
  }

  /// Drawn again: after the frame, when it changed while one was being drawn.
  void _say() {
    if (_gone) return;
    if (SchedulerBinding.instance.schedulerPhase == SchedulerPhase.persistentCallbacks) {
      SchedulerBinding.instance.addPostFrameCallback((_) => _say());
      SchedulerBinding.instance.ensureVisualUpdate();
    } else {
      notifyListeners();
    }
  }

  void about(String? name, bool canSend) {
    if (this.name == name && this.canSend == canSend) return;
    this.name = name;
    this.canSend = canSend;
    _say();
  }

  void finish() {
    over = true;
    _say();
  }

  /// Read again. What was saved since, each box on its own: an area picked
  /// (its fee saved) leaves an address typed and not saved as it is (the
  /// web's separate effects, CustomerOrders.tsx).
  void read(Map<String, dynamic> now, Map<String, dynamic> data) {
    final old = d;
    d = now;
    this.data = data;
    if (old['address'] != d['address']) address.text = _str(d['address']);
    if (old['note'] != d['note']) note.text = _str(d['note']);
    if (old['delivery_kobo'] != d['delivery_kobo']) fee.text = _feeOf(d);
    if (old['fulfilment'] != d['fulfilment']) _getBy = null;
    if (old['pay'] != d['pay'] || old['fulfilment'] != d['fulfilment']) _pay = null;
    _say();
  }

  _Written written(Map<String, dynamic> l, int i) => _written[_lineKey(l, i)] ??= _Written(_str(l['said']), _say);

  void adding(_Written w, bool on) {
    w.adding = on;
    _say();
  }

  List<Map<String, dynamic>> get lines => _maps(d['lines']);
  List<Map<String, dynamic>> get items => _maps(data['items']);
  List<Map<String, dynamic>> get zones => _maps(data['zones']);
  List<Map<String, dynamic>> get shops => _maps(data['pickup_places']);
  bool get ready => d['ready'] == true;
  bool get pickup => getBy == 'pickup';
  String get getBy => _getBy ?? _str(d['fulfilment']);
  bool get _payPage => data['pay_page'] == true;
  Map<String, dynamic> get _now => {...d, 'fulfilment': getBy};
  List<String> get payWays => payChoices(_now, _payPage);

  /// A way to pay this order no longer offers (at the door, then picked up):
  /// the first it offers, as the web's payNow.
  String get pay => payWays.contains(_pay) ? _pay! : payNow(_now, _payPage);
  bool get empty => _empty(d);
  String get waits => ready
      ? ''
      : empty
      ? (items.isEmpty ? 'You have no products yet. Add one in Products first' : 'Add items to the order')
      : _str(d['waits']);

  /// As typed: "1,500" and "₦1500" are amounts (orders.ts feeKobo); empty,
  /// none; not one, -1.
  int get feeKobo => fee.text.trim().isEmpty ? 0 : (stock.feeKobo(fee.text) ?? -1);
  bool get dirty => address.text != _str(d['address']) || feeKobo != _int(d['delivery_kobo']) || (feeAsk && fee.text.trim().isNotEmpty);

  /// The note as typed is not the one saved.
  bool get newNote => note.text.trim() != _str(d['note']);

  Future<void> saveNote() => change({'op': 'details', 'note': note.text.trim()});

  /// Its address is in none of the business's delivery areas: the fee is
  /// asked for, and an empty box is no answer ("0" is free).
  bool get feeAsk => d['fee_ask'] == true;

  String get _base => '/v1/order-drafts/${Uri.encodeComponent(_str(d['id']))}';

  /// One change on the version shown; a change someone made since reloads.
  Future<void> change(Map<String, Object?> body) async {
    if (busy || over) return;
    busy = true;
    error = null;
    _say();
    try {
      await auth.transport.send('PUT', _base, body: {'version': d['version'], ...body});
    } on Object catch (e) {
      // Refused (a change made since, say): the choices go back to what is
      // saved, not left showing what was not.
      error = errorWords(e);
      _getBy = null;
      _pay = null;
    }
    await onChanged();
    busy = false;
    _say();
  }

  /// One of a thing the business sells, put on the order.
  Future<void> addItem(String id) => change({'op': 'add', 'item_id': id, 'quantity': 1});

  /// The address and fee as typed, saved.
  Future<void> saveDetails() => change({'op': 'details', 'address': address.text, if (!feeAsk || fee.text.trim().isNotEmpty) 'delivery_kobo': feeKobo});

  /// Before the order goes to them: a note, an address or fee typed and not saved is
  /// saved first, so what is confirmed is what is on the slip. False: it
  /// could not be, and says why.
  Future<bool> _settled() async {
    if (newNote) {
      await saveNote();
      if (error != null) return false;
    }
    if (pickup || !dirty) return true;
    if (feeKobo < 0) {
      error = 'The delivery fee is an amount, like 1500.';
      _say();
      return false;
    }
    await saveDetails();
    return error == null;
  }

  void pickGetBy(String f) {
    if (busy || f == getBy) return;
    _getBy = f;
    unawaited(change({'op': 'details', 'fulfilment': f}));
  }

  void pickPay(String p) {
    if (busy) return;
    _pay = p;
    unawaited(change({'op': 'details', 'pay': p}));
  }

  /// Confirm: a pickup from a business with two or more pickup places needs
  /// its shop first (the server refuses it without): chosen here when none
  /// is on the order, then sent with it.
  Future<void> confirm(BuildContext context, {VoidCallback? sent}) async {
    var shop = _str(d['pickup_place_id']);
    final asks = pickup && shops.length > 1;
    if (asks && shop.isEmpty) {
      final pick = await showTkPaperPick(context, title: 'Where will they pick it up?', over: orderSource(d), choices: _shopChoices(shops));
      if (pick == null || !context.mounted) return;
      shop = pick;
    }
    final yes = await askSure(
      context,
      title: 'Confirm this order?',
      body: '${(name ?? '').isEmpty ? 'The customer' : name} is told now${pay == 'transfer' ? ', with the page to pay on' : ''}. Confirm it only if they have agreed to it.',
      ok: 'Confirm it',
      icon: 'b-check-ring',
    );
    if (!yes || !context.mounted) return;
    await step(context, 'confirm', 'Order confirmed', extra: {if (asks && shop.isNotEmpty) 'pickup_place_id': shop}, sent: sent);
  }

  /// Drop, asked first: it cannot be brought back.
  Future<void> drop(BuildContext context, {VoidCallback? sent}) async {
    final yes = await askSure(context, title: 'Drop this order?', body: 'It is gone for good. The customer is not told.', ok: 'Drop it', cancel: 'Keep it', danger: true, icon: 'b-trash');
    if (!yes || !context.mounted) return;
    await step(context, 'drop', 'Order dropped', sent: sent);
  }

  /// Ask them, Confirm, Drop; [sent] once the server has it.
  Future<void> step(BuildContext context, String path, String done, {Map<String, Object?> extra = const {}, VoidCallback? sent}) async {
    if (busy || over) return;
    if (path != 'drop' && !await _settled()) return;
    if (busy || over) return;
    busy = true;
    error = null;
    _say();
    try {
      final out = (await auth.transport.send('POST', '$_base/$path', body: {'version': d['version'], ...extra}) as Map?)?.cast<String, dynamic>() ?? const {};
      if (path == 'confirm') onTold(_str(d['id']), out['told'] == false ? _str(out['told_error']) : null);
      if (context.mounted) showTkToast(context, done);
      sent?.call();
    } on Object catch (e) {
      error = errorWords(e);
    }
    await onChanged();
    busy = false;
    _say();
  }

  /// What the order is answered with, at the foot of both slips: Ask them
  /// while questions wait, else Confirm (and Send again when it changed
  /// since it was sent, Send to confirm the first time on the whole order).
  /// [sent] closes the whole order.
  /// [add] takes the place of [see] on an order with nothing on it yet.
  List<TkSlipAnswer> answers(BuildContext context, {VoidCallback? see, VoidCallback? add, VoidCallback? sent}) {
    VoidCallback? go(String path, String done, [bool can = true]) => busy || over || !can ? null : () => unawaited(step(context, path, done, sent: sent));
    return [
      slipAnswer('Drop', busy || over ? null : () => unawaited(drop(context, sent: sent)), quiet: true),
      if (add != null && empty && items.isNotEmpty)
        slipAnswer('Add items', busy || over ? null : add)
      else if (see != null)
        slipAnswer('See the order', see),
      if (_int(d['questions']) > 0 && canSend)
        slipAnswer('Ask them', go('ask', 'Asked them'))
      else ...[
        if (sentState(d, name)?.changed == true && canSend) slipAnswer('Send again', go('ask', 'Sent again', ready)),
        if (see == null && add == null && ready && !empty && d['status'] == 'open' && canSend)
          slipAnswer('Send to confirm', go('ask', 'Sent to them to confirm'), said: 'Send to them to confirm'),
        slipAnswer('Confirm', busy || over || !ready || !canSend ? null : () => unawaited(confirm(context, sent: sent)), said: waits.isEmpty ? null : 'Confirm. $waits'),
      ],
    ];
  }
}

/// The order being worked on, small, above the message box.
class _WorkingSlip extends StatefulWidget {
  const _WorkingSlip(this.work);
  final _Work work;

  @override
  State<_WorkingSlip> createState() => _WorkingSlipState();
}

class _WorkingSlipState extends State<_WorkingSlip> {
  _Work get _work => widget.work;

  /// The line asked about, and where it was among those that wait: once it
  /// is answered, the next one takes its place.
  String? _on;
  int _at = 0;
  bool _up = false;

  Future<void> _see() async {
    if (_up) return;
    _up = true;
    FocusManager.instance.primaryFocus?.unfocus();
    await showTkSheet<void>(context, (_) => TkAppLook(child: TkOpen(child: _WholeOrder(_work))));
    _up = false;
  }

  /// The first item of an empty order: picked from what the business sells,
  /// then the whole order comes up as the item lands on it, to say how many
  /// or add more.
  Future<void> _add() async {
    if (_up) return;
    _up = true;
    FocusManager.instance.primaryFocus?.unfocus();
    final w = _work;
    final pick = await showTkPaperPick(context, title: 'Add an item', over: orderSource(w.d), choices: _itemChoices(w.items));
    _up = false;
    if (pick == null || !mounted || w.over) return;
    unawaited(w.addItem(pick));
    await _see();
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(listenable: _work, builder: (context, _) => _slip(context));

  Widget _slip(BuildContext context) {
    final t = TkTheme.tokens(context);
    final orange = TkLook.of(context).orangeInk;
    final w = _work;
    final d = w.d;
    final pill = orderPill(d);
    final sent = sentState(d, w.name);
    final wait = [for (final (i, l) in w.lines.indexed) if (_waiting(l)) (i: i, l: l, key: _lineKey(l, i))];
    if (wait.isNotEmpty) {
      final at = wait.indexWhere((x) => x.key == _on);
      _at = at >= 0 ? at : _at.clamp(0, wait.length - 1);
      _on = wait[_at].key;
    }
    final now = wait.isEmpty ? null : wait[_at];
    final address = _str(d['address']);
    final where = w.pickup ? ['They pick it up', if (_str(d['pickup_place']).isNotEmpty) _str(d['pickup_place'])].join(' · ') : (address.isEmpty ? '' : 'To $address');
    void next() => setState(() => _on = wait[(_at + 1) % wait.length].key);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: '${orderSource(d)}, ${pill.word}',
      child: TkSlip(
        strips: [
          if (now != null)
            Padding(
              padding: const EdgeInsets.fromLTRB(17, 12, 17, 10),
              child: AnimatedSwitcher(
                duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 300),
                reverseDuration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 120),
                // The next question takes the last one's place at once; the
                // slip's height follows.
                layoutBuilder: (now, before) => Stack(
                  children: [
                    for (final b in before) Positioned(left: 0, right: 0, top: 0, child: IgnorePointer(child: ExcludeSemantics(child: b))),
                    ?now,
                  ],
                ),
                transitionBuilder: (child, a) => FadeTransition(
                  opacity: CurvedAnimation(parent: a, curve: const Interval(0.15, 1)),
                  child: SlideTransition(position: Tween(begin: const Offset(0.05, 0), end: Offset.zero).animate(CurvedAnimation(parent: a, curve: Tk.ease)), child: child),
                ),
                child: Column(
                  key: ValueKey(now.key),
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              if (_str(now.l['said']).isNotEmpty) Text('They wrote “${_str(now.l['said'])}”', style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)) else if (_str(now.l['name']).isNotEmpty) Text(_str(now.l['name']), style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                              Semantics(liveRegion: true, child: Text(_question(now.l), style: tkText(size: 16, weight: 620, lineHeight: 1.35, color: orange))),
                            ],
                          ),
                        ),
                        if (wait.length > 1) Padding(padding: const EdgeInsets.only(left: 12, top: 1), child: _Next(onTap: next)),
                      ],
                    ),
                    const SizedBox(height: 4),
                    _Settle(w, now.l, now.i),
                  ],
                ),
              ),
            ),
          Padding(
            padding: const EdgeInsets.fromLTRB(17, 4, 17, 3),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (w.error != null) Padding(padding: const EdgeInsets.only(top: 8), child: _Wrong(w.error!)),
                TkSlipAnswers(w.answers(context, see: () => unawaited(_see()), add: () => unawaited(_add())), spacing: 12, size: sent?.changed == true ? 14.2 : 15),
              ],
            ),
          ),
        ],
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkSlipTop(label: orderSource(d), figure: naira(_int(d['total_kobo'])), after: '· ${_count(d)}', stamp: pill.word, tone: _tone(pill.tone)),
            if (sent != null && !sent.changed)
              Padding(padding: const EdgeInsets.only(top: 7), child: TkSlipWaits(sent.words))
            else if (sent != null)
              Padding(padding: const EdgeInsets.only(top: 6), child: TkSlipSays('b-clock', sent.words, ink: orange))
            else if (now == null) ...[
              const SizedBox(height: 6),
              if (where.isNotEmpty) TkSlipSays('b-pin', where),
              Padding(
                padding: const EdgeInsets.only(top: 3),
                child: w.empty
                    ? TkSlipSays('b-bag', w.waits, bold: true, live: true)
                    : w.waits.isNotEmpty
                    ? TkSlipSays('b-warn', w.waits, ink: orange)
                    : TkSlipSays('b-cash', payWords[w.pay] ?? ''),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// The next thing it waits for.
class _Next extends StatelessWidget {
  const _Next({required this.onTap});
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TapArea(
      child: Semantics(
        button: true,
        label: 'Next question',
        onTap: onTap,
        excludeSemantics: true,
        child: TkPress(
          onTap: onTap,
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text('Next', style: tkText(size: 14.5, weight: 560, color: t.muted)),
              const SizedBox(width: 3),
              TkIcon('chevron', size: 15, stroke: 2.2, color: t.muted),
            ],
          ),
        ),
      ),
    );
  }
}

/// What answers a line that waits: boxes to tick, a number or a price to
/// write, or what to do with a thing not in the products.
class _Settle extends StatefulWidget {
  const _Settle(this.work, this.l, this.i);
  final _Work work;
  final Map<String, dynamic> l;
  final int i;

  @override
  State<_Settle> createState() => _SettleState();
}

class _SettleState extends State<_Settle> {
  /// Ticked and being saved: shown at once.
  String? _picked;

  Future<void> _choose(String id) async {
    final w = widget.work;
    if (w.busy) return;
    setState(() => _picked = id);
    await w.change({'op': 'choose', 'line': widget.i, 'item_id': id});
    if (mounted) setState(() => _picked = null);
  }

  @override
  Widget build(BuildContext context) {
    final w = widget.work;
    final l = widget.l;
    final i = widget.i;
    final what = _what(l);
    final said = _str(l['said']);
    final typed = w.written(l, i);
    final ask = (l['ask'] as Map?)?.cast<String, dynamic>();
    Widget field(TextEditingController c, {required String label, required String hint, required String set, int? digits, String problem = '', VoidCallback? go}) => Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Semantics(
                label: label,
                child: TkSlipField(label: '', child: TkTextBox(controller: c, bare: true, digits: digits, money: digits == null, hint: hint)),
              ),
            ),
            const SizedBox(width: 18),
            TkSlipWord(slipAnswer('Set', go, said: set)),
          ],
        ),
        if (problem.isNotEmpty) Padding(padding: const EdgeInsets.only(bottom: 6), child: _Wrong(problem)),
      ],
    );
    if (ask?['kind'] == 'how_many') {
      final n = int.tryParse(typed.howMany.text) ?? 0;
      return field(typed.howMany, label: 'How many $what', hint: 'How many', set: 'Set how many $what', digits: 6, go: w.busy || n <= 0 ? null : () => unawaited(w.change({'op': 'quantity', 'line': i, 'quantity': n})));
    }
    if (ask != null) {
      return TkSlipBoxes<String>(
        label: _str(ask['text']),
        choices: [for (final c in _maps(ask['choices'])) (_str(c['item_id']), '${_str(c['name'])}${c['price_kobo'] != null ? '  ${naira(_int(c['price_kobo']))}' : ''}')],
        on: (id) => id == _picked,
        onPick: (id) => unawaited(_choose(id)),
      );
    }
    if (lineIsItem(l)) {
      final price = priceKobo(typed.price.text) ?? 0;
      final problem = priceProblem(typed.price.text);
      return field(typed.price, label: 'Price of $what, in naira', hint: 'Price for one, ₦', set: 'Set the price of $what', problem: problem, go: w.busy || problem.isNotEmpty || price <= 0 ? null : () => unawaited(w.change({'op': 'price', 'line': i, 'price_kobo': price})));
    }
    if (typed.adding) {
      final name = typed.name.text.trim();
      final price = priceKobo(typed.newPrice.text) ?? 0;
      final problem = priceProblem(typed.newPrice.text);
      return TkIn(
        key: const ValueKey('adding'),
        duration: const Duration(milliseconds: 240),
        dy: 5,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const SizedBox(height: 4),
            TkSlipField(label: 'Product name', child: TkTextBox(controller: typed.name, bare: true)),
            TkSlipField(label: 'Price for one, ₦', error: problem, child: TkTextBox(controller: typed.newPrice, money: true, bare: true)),
            TkSlipAnswers([
              slipAnswer('Cancel', w.busy ? null : () => w.adding(typed, false), quiet: true),
              slipAnswer(
                'Add',
                w.busy || name.isEmpty || price <= 0 || problem.isNotEmpty
                    ? null
                    : () async {
                        await w.change({'op': 'new_product', 'line': i, 'name': name, 'price_kobo': price});
                        if (w.error == null) w.adding(typed, false);
                      },
                said: 'Add $name to your products',
              ),
            ]),
          ],
        ),
      );
    }
    return SizedBox(
      width: double.infinity,
      child: Wrap(
        alignment: WrapAlignment.spaceBetween,
        spacing: 12,
        children: [
          TkSlipWord(
            slipAnswer(
              'Pick the item',
              w.busy
                  ? null
                  : () async {
                      // On the order as it was asked about: one that changed
                      // since is refused, not put on another line.
                      final version = w.d['version'];
                      final pick = await showTkPaperPick(context, title: 'Which item is it?', over: 'They wrote “$said”', choices: _itemChoices(w.items));
                      if (pick != null) await w.change({'op': 'choose', 'line': i, 'item_id': pick, 'version': version});
                    },
              said: 'The item for “$said”',
            ),
            size: 14.2,
          ),
          TkSlipWord(slipAnswer('Add as a product', w.busy ? null : () => w.adding(typed, true), said: 'Add “$said” to your products'), size: 14.2),
          TkSlipWord(slipAnswer('We don’t sell it', w.busy ? null : () => unawaited(w.change({'op': 'not_sold', 'line': i})), said: 'We don’t sell “$said”: take it off and tell them'), size: 14.2),
        ],
      ),
    );
  }
}

/// The whole order, up over the chat: its lines to change, how they get it
/// and pay, what it comes to. It goes once the order is asked, confirmed or
/// dropped, here or by someone else.
class _WholeOrder extends StatefulWidget {
  const _WholeOrder(this.work);
  final _Work work;

  @override
  State<_WholeOrder> createState() => _WholeOrderState();
}

class _WholeOrderState extends State<_WholeOrder> {
  _Work get _w => widget.work;

  /// The lines on it as it came up: one added since comes in.
  late final _first = {for (final (i, l) in _w.lines.indexed) _lineKey(l, i)};
  ModalRoute<Object?>? _route;
  bool _closing = false;

  @override
  void initState() {
    super.initState();
    _w
      ..hold()
      ..addListener(_changed);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _route = ModalRoute.of(context);
  }

  @override
  void dispose() {
    _w
      ..removeListener(_changed)
      ..letGo();
    super.dispose();
  }

  void _changed() {
    if (!mounted) return;
    if (_w.over) return _close();
    setState(() {});
  }

  /// Put away, and any list it has open over it first.
  void _close() {
    final route = _route;
    if (_closing || !mounted || route == null || !route.isActive) return;
    _closing = true;
    Navigator.of(context)
      ..popUntil((r) => r == route)
      ..pop();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final orange = TkLook.of(context).orangeInk;
    final w = _w;
    final d = w.d;
    final pill = orderPill(d);
    final sent = sentState(d, w.name);
    final notSold = (d['not_sold'] as List? ?? const []).join(', ');
    final when = _str(d['when']), note = _str(d['note']);
    final still = tkStill(context);
    Widget head(String s) => Padding(
      padding: const EdgeInsets.only(top: 20, bottom: 3),
      child: Semantics(
        header: true,
        child: Text(s, style: tkText(size: 15.5, weight: 660, lineHeight: 1.3, color: t.text)),
      ),
    );
    final rule = Container(height: 1, color: TkPaperLook.of(context).rule);
    return TkPaperSheet(
      over: orderSource(d),
      title: '${_count(d)} · ${naira(_int(d['total_kobo']))}',
      strips: [
        TkPaperStrip(
          answers: true,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (w.error != null) Padding(padding: const EdgeInsets.only(top: 7), child: _Wrong(w.error!)),
              if (sent != null && !sent.changed)
                Padding(padding: const EdgeInsets.only(top: 7), child: TkSlipWaits(sent.words))
              else if (w.empty)
                Padding(padding: const EdgeInsets.only(top: 7), child: TkSlipSays('b-bag', w.waits, bold: true, size: 14))
              else if (sent != null || w.waits.isNotEmpty)
                Padding(padding: const EdgeInsets.only(top: 7), child: TkSlipSays('b-warn', [?sent?.words, if (w.waits.isNotEmpty) w.waits].join(' · '), ink: orange, size: 14)),
              TkSlipAnswers(w.answers(context, sent: _close), size: 15.5),
            ],
          ),
        ),
      ],
      children: [
        Row(
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [if (when.isNotEmpty) TkSlipSays('b-clock', when), if (note.isNotEmpty) TkSlipSays('b-note', 'Note: $note')],
              ),
            ),
            const SizedBox(width: 8),
            TkSlipStamp(pill.word, tone: _tone(pill.tone)),
          ],
        ),
        const SizedBox(height: 4),
        TkSlipGrow(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final (i, l) in w.lines.indexed)
                KeyedSubtree(
                  key: ValueKey(_lineKey(l, i)),
                  child: _first.contains(_lineKey(l, i)) ? _line(l, i, rule) : TkIn(duration: const Duration(milliseconds: 300), dy: 8, child: _line(l, i, rule)),
                ),
            ],
          ),
        ),
        if (notSold.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 10), child: TkSlipSmall('Not sold here, they will be told: $notSold')),
        if (w.items.isNotEmpty)
          Align(
            alignment: Alignment.centerLeft,
            child: Padding(
              padding: const EdgeInsets.only(top: 3),
              child: TkSlipWord(
                slipAnswer(
                  'Add an item',
                  w.busy
                      ? null
                      : () async {
                          final pick = await showTkPaperPick(context, title: 'Add an item', over: orderSource(d), choices: _itemChoices(w.items));
                          if (pick != null) await w.addItem(pick);
                        },
                  icon: 'b-plus',
                ),
              ),
            ),
          ),
        head('How they get it'),
        TkSlipBoxes<String>(label: 'How they get it', choices: const [('delivery', 'Delivered'), ('pickup', 'They pick it up')], on: (f) => f == w.getBy, onPick: w.pickGetBy),
        TkSlipGrow(child: TkIn(key: ValueKey(w.getBy), duration: still ? Duration.zero : const Duration(milliseconds: 260), dy: 5, child: w.pickup ? _pickup() : _delivery())),
        head('How they pay'),
        TkSlipBoxes<String>(label: 'How they pay', choices: [for (final p in w.payWays) (p, payWords[p] ?? p)], on: (p) => p == w.pay, onPick: w.pickPay),
        const SizedBox(height: 8),
        _note(),
        const SizedBox(height: 12),
        rule,
        const SizedBox(height: 8),
        TkSlipLine('Items', naira(_int(d['items_kobo']))),
        if (!w.pickup) TkSlipLine('Delivery', naira(_int(d['delivery_kobo']))),
        TkSlipLine('Total', naira(_int(d['total_kobo'])), strong: true),
      ],
    );
  }

  /// Two or more pickup places (phase 7): which shop, chosen here or by the
  /// customer as they say yes.
  Widget _pickup() {
    final w = _w;
    final d = w.d;
    if (w.shops.length < 2) return const SizedBox(width: double.infinity);
    return Padding(
      padding: const EdgeInsets.only(top: 6),
      child: _PickField(
        label: 'Pick up from',
        value: _str(d['pickup_place']),
        none: 'Pick the shop',
        onTap: w.busy
            ? null
            : () async {
                final pick = await showTkPaperPick(context, title: 'Pick up from', over: orderSource(d), value: _str(d['pickup_place_id']), choices: _shopChoices(w.shops));
                if (pick != null) await w.change({'op': 'details', 'pickup_place_id': pick});
              },
      ),
    );
  }

  Widget _delivery() {
    final w = _w;
    final d = w.d;
    final zones = w.zones;
    final area = _PickField(
      label: 'Delivery area',
      value: _str(d['zone']),
      none: 'Pick the area',
      onTap: w.busy
          ? null
          : () async {
              final pick = await showTkPaperPick(
                context,
                title: 'Delivery area',
                over: orderSource(d),
                value: _str(d['zone']),
                choices: [for (final z in zones) (id: _str(z['name']), name: _str(z['name']), sub: '', price: naira(_int(z['fee_kobo'])))],
              );
              if (pick == null) return;
              final z = zones.where((x) => x['name'] == pick).firstOrNull;
              await w.change({'op': 'details', 'zone': pick, 'delivery_kobo': _int(z?['fee_kobo'])});
            },
    );
    final fee = TkSlipField(
      label: 'Delivery fee, ₦',
      error: w.feeKobo < 0
          ? 'Enter an amount, like 1500.'
          : w.feeAsk && w.fee.text.trim().isEmpty
              ? 'Not in your areas. Set it, 0 if free.'
              : '',
      child: TkTextBox(controller: w.fee, money: true, bare: true),
    );
    // Side by side, one over the other in large text.
    final narrow = MediaQuery.textScalerOf(context).scale(10) > 13;
    return Padding(
      padding: const EdgeInsets.only(top: 6),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkSlipField(label: 'Deliver to', child: TkTextBox(controller: w.address, max: 300, bare: true)),
          if (zones.isEmpty || narrow) ...[
            if (zones.isNotEmpty) area,
            fee,
          ] else
            Row(crossAxisAlignment: CrossAxisAlignment.start, children: [Expanded(child: area), const SizedBox(width: 22), Expanded(child: fee)]),
          if (w.dirty)
            TkIn(
              duration: const Duration(milliseconds: 220),
              dy: 4,
              child: Align(
                alignment: Alignment.centerRight,
                child: TkBoxesWait(
                  onTap: w.busy || w.feeKobo < 0 ? null : () => unawaited(w.saveDetails()),
                  builder: (go) => TkSlipWord(slipAnswer('Save', go, said: 'Save the address and fee')),
                ),
              ),
            ),
        ],
      ),
    );
  }

  /// Which choices of its item a line has (a dish's size, extras), changed
  /// on the sheet a shop's customer picks them on; on the order as shown.
  Future<void> _choices(Map<String, dynamic> l, int i, List<ItemOption> options) async {
    final version = _w.d['version'];
    final now = l['picks'] is List ? [for (final g in l['picks'] as List) [for (final n in (g as List? ?? const [])) (n as num).toInt()]] : <List<int>>[];
    final picks = await pickChoices(context, name: _what(l), options: options, now: now);
    if (picks != null) await _w.change({'op': 'options', 'line': i, 'options': picks, 'version': version});
  }

  /// The note on the order: they see it on what they are sent.
  Widget _note() {
    final w = _w;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSlipField(label: 'Note, they see it on the order', child: TkTextBox(controller: w.note, max: 500, bare: true)),
        if (w.newNote)
          Align(
            alignment: Alignment.centerRight,
            child: TkBoxesWait(
              onTap: w.busy ? null : () => unawaited(w.saveNote()),
              builder: (go) => TkSlipWord(slipAnswer('Save', go, said: 'Save the note')),
            ),
          ),
      ],
    );
  }

  /// A line, its price, what they wrote, why it waits and what answers it;
  /// how many between − and +, and the bin.
  Widget _line(Map<String, dynamic> l, int i, Widget rule) {
    final t = TkTheme.tokens(context);
    final orange = TkLook.of(context).orangeInk;
    final w = _w;
    final item = lineIsItem(l);
    final waits = _waiting(l);
    final kobo = lineKobo(l);
    final what = _what(l);
    final qty = _int(l['quantity']);
    final note = l['ask'] != null || !waits ? lineNote(l) : '';
    final options = l['own'] == true ? const <ItemOption>[] : [for (final o in _maps(w.items.where((x) => x['id'] == l['item_id']).firstOrNull?['options'])) ItemOption.fromJson(o)];
    final quiet = tkText(size: 13.5, lineHeight: 1.38, color: t.muted);
    final name = tkText(size: 16.5, weight: 600, lineHeight: 1.35, color: t.text);
    void change(String op, [Map<String, Object?> more = const {}]) => unawaited(w.change({'op': op, 'line': i, ...more}));

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 11),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Semantics(
                label: [lineWords(l), if (kobo != null) naira(kobo)].join(', '),
                excludeSemantics: true,
                child: kobo != null ? TkSlipDots(TextSpan(text: _str(l['name']), style: name), TextSpan(text: naira(kobo), style: name)) : Text(item ? _str(l['name']) : '“${_str(l['said'])}”', style: name),
              ),
              Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        if (_str(l['said']).isNotEmpty && item) Text('They wrote “${l['said']}”', style: quiet),
                        if (lineChose(l).isNotEmpty) Text(lineChose(l), style: quiet),
                        if (options.isNotEmpty)
                          Align(
                            alignment: Alignment.centerLeft,
                            child: TkSlipWord(
                              slipAnswer('Change the choices', w.busy ? null : () => unawaited(_choices(l, i, options)), said: 'Change the choices of $what'),
                              size: 14.2,
                            ),
                          ),
                        if (askedFor(l).isNotEmpty) Text(askedFor(l), style: quiet),
                        if (l['own'] == true) Text('On this order only', style: quiet),
                        if (note.isNotEmpty) Text(note, style: tkText(size: 13.5, weight: 600, lineHeight: 1.38, color: orange)),
                        if (waits) Text(_question(l), style: tkText(size: 14.5, weight: 600, lineHeight: 1.35, color: orange)),
                      ],
                    ),
                  ),
                  const SizedBox(width: 10),
                  if (item && qty > 0) ...[
                    _Round('minus', 'One fewer $what', qty <= 1 ? null : () => change('quantity', {'quantity': qty - 1})),
                    _HowMany(qty),
                    _Round('plus', 'One more $what', () => change('quantity', {'quantity': qty + 1})),
                    const SizedBox(width: 12),
                  ],
                  _Round('trash', 'Remove $what', () => change('remove'), bare: true),
                ],
              ),
              if (waits) _Settle(w, l, i),
            ],
          ),
        ),
        rule,
      ],
    );
  }
}

/// How many, between − and +: the new number rolls in from the side it came.
class _HowMany extends StatefulWidget {
  const _HowMany(this.n);
  final int n;

  @override
  State<_HowMany> createState() => _HowManyState();
}

class _HowManyState extends State<_HowMany> {
  double _from = 1;

  @override
  void didUpdateWidget(_HowMany old) {
    super.didUpdateWidget(old);
    if (old.n != widget.n) _from = widget.n > old.n ? 1 : -1;
  }

  @override
  Widget build(BuildContext context) => ConstrainedBox(
    constraints: const BoxConstraints(minWidth: 32),
    child: AnimatedSwitcher(
      duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 220),
      transitionBuilder: (child, a) {
        final coming = child.key == ValueKey(widget.n);
        return FadeTransition(
          opacity: a,
          child: SlideTransition(position: Tween(begin: Offset(0, coming ? 0.5 * _from : -0.5 * _from), end: Offset.zero).animate(CurvedAnimation(parent: a, curve: Tk.ease)), child: child),
        );
      },
      child: Text('${widget.n}', key: ValueKey(widget.n), textAlign: TextAlign.center, style: tkText(size: 16, weight: 650, color: TkTheme.tokens(context).text)),
    ),
  );
}

/// A round of the counter, or the bin ([bare]).
class _Round extends StatelessWidget {
  const _Round(this.icon, this.label, this.onTap, {this.bare = false});
  final String icon, label;
  final VoidCallback? onTap;
  final bool bare;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TapArea(
      child: Semantics(
        button: true,
        enabled: onTap != null,
        label: label,
        onTap: onTap,
        excludeSemantics: true,
        child: TkPress(
          scale: 0.9,
          onTap: onTap,
          child: Container(
            width: 32,
            height: 32,
            alignment: Alignment.center,
            decoration: bare ? null : BoxDecoration(shape: BoxShape.circle, border: Border.all(color: TkPaperLook.of(context).seam, width: 1.2)),
            child: TkIcon(icon, size: bare ? 18 : 15, stroke: 2, color: onTap == null || bare ? t.muted : t.text),
          ),
        ),
      ),
    );
  }
}

/// A place on the paper filled in from a list: its words, a caret, and the
/// dots a written one has.
class _PickField extends StatelessWidget {
  const _PickField({required this.label, required this.value, required this.none, required this.onTap});
  final String label, value, none;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      button: true,
      enabled: onTap != null,
      label: '$label: ${value.isEmpty ? 'none picked' : value}',
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.98,
        onTap: onTap,
        child: TkSlipField(
          label: label,
          // A written one's height; with its label, a finger's.
          child: ConstrainedBox(
            constraints: const BoxConstraints(minHeight: 42),
            child: Row(
              children: [
                Expanded(child: Text(value.isEmpty ? none : value, style: tkText(size: 16.5, weight: 550, lineHeight: 1.35, color: value.isEmpty ? t.muted : t.text))),
                const SizedBox(width: 6),
                TkIcon('b-caret', size: 16, stroke: 2, color: t.text),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Start an order: a small tab of paper with its +.
class StartOrderButton extends StatelessWidget {
  const StartOrderButton({super.key, required this.onTap});
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.centerLeft,
    child: IntrinsicWidth(child: TkSlip(top: 0, answers: true, child: TkSlipWord(slipAnswer('Start an order', onTap, icon: 'b-plus')))),
  );
}
