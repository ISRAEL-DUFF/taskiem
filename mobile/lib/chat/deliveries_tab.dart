// A rider business's Deliveries (docs/spec/voice.md §33, V6; drawings
// v6-1 and v6-2): in the bar in Orders' place, with the microphone. The
// deliveries it holds, those offered and those done today, each with
// where it is; a question said by voice asked on top (which one, the
// cash), and "delivered" waiting for its photo. One delivery as a page:
// its steps, the pickup, the drop with the customer while it is held,
// the cash to collect, what was said by voice, the next step, Customer
// not home and Can't deliver. The deliveries are the rider business's
// link orders (GET /v1/trade-orders, those with a delivery), moved by the
// same steps as the Orders sheet's (order_view.dart DeliveryView).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../app/links.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show openOrSay, showTkToast;
import 'groups.dart' show askSure;
import '../kit/open_settings.dart' show showTkPick;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta;
import '../theme/look.dart';
import '../theme/theme.dart';
import '../voice/voice_queue.dart';
import '../voice/voice_riders.dart';
import 'attachments.dart' show PickedFile;
import 'availability_sheet.dart' show showAvailabilitySheet;
import 'book_sheet.dart' show lagosDay, lagosTime;
import 'composer.dart' show Pickers;
import 'customer.dart' show phoneWords;
import 'order_decide.dart' show askDelivery;
import 'order_view.dart' show askCashTaken, cashToTake, couldNotReasons, deliveryLine, sendDeliveryStep;
import 'pick_problem.dart' show sayPickProblem;
import 'tools.dart' show availabilityWord;
import 'words.dart' show naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

/// A delivery held: accepted, picked up or at the door.
bool deliveryHeld(Map<String, dynamic> o) => const {'accepted', 'dispatched', 'arrived'}.contains(o['status']);

/// "Delivered" said by voice, the photo still to take: the order says so
/// (`needs_photo`, whatever its status: at the door or only picked up), or,
/// at the door, a command waiting for it.
bool deliveryNeedsPhoto(Map<String, dynamic> o, List<VoiceCommand> said) =>
    o['needs_photo'] == true || (o['status'] == 'arrived' && said.any(voiceNeedsPhoto));

/// What a rider is told once they said the cash was short and the photo
/// still waits: never that all of it was taken. '' when it was not.
String shortCashWords(Map<String, dynamic> o) {
  final d = _map(o['delivery']);
  final (short, due) = (_int(d['short_kobo']), _int(d['cash_kobo']));
  if (short <= 0 || due <= 0) return '';
  return 'You said ${naira(short)} of ${naira(due)}. ${_str(o['buyer_name'])} records the cash first, then you take the photo. All of it now? Say “collected ${naira(due)}”.';
}

/// Its reference ("TK-Q7R8").
String deliveryRef(Map<String, dynamic> o) => riderRef(_str(o['order_reference']).isNotEmpty ? _str(o['order_reference']) : _str(o['reference']));

/// The rider's own order of a delivery ends in "-D", which nobody says or
/// writes: its reference as the business has it.
String riderRef(String ref) => ref.replaceFirstMapped(RegExp(r'^([a-z]+-[a-z0-9]+)-d[a-z0-9]{0,2}$', caseSensitive: false), (m) => m[1]!);

/// Delivered today, in Lagos.
bool deliveredToday(Map<String, dynamic> o, DateTime now) =>
    o['status'] == 'delivered' && _str(o['delivered_at']).isNotEmpty && lagosDay(_str(o['delivered_at'])) == lagosDay(now.toUtc().toIso8601String());

/// Where it is, in the rider's words, with the time it got there: "at the
/// door 11:40", "picked up 11:52".
String deliveryWhere(Map<String, dynamic> o) {
  final d = _map(o['delivery']);
  String at(Object? v) => _str(v).isEmpty ? '' : ' ${lagosTime(_str(v))}';
  return switch (_str(o['status'])) {
    'received' => 'offered',
    'accepted' => 'accepted${at(o['accepted_at'])}',
    'dispatched' => 'picked up${at(d['picked_up_at'])}',
    'arrived' => 'at the door${at(d['arrived_at'])}',
    'delivered' => 'delivered${at(o['delivered_at'])}',
    'declined' => 'passed',
    _ => 'taken back',
  };
}

/// The cash the customer pays at the door, when the business said it
/// (`cash_kobo` on the delivery); 0 when not.
int deliveryCash(Map<String, dynamic> o) {
  final d = _map(o['delivery']);
  return d['door_payment'] == true ? _int(d['cash_kobo']) : 0;
}

/// The voice commands said about this delivery, oldest first.
List<VoiceCommand> saidAbout(List<VoiceCommand> all, Map<String, dynamic> o) {
  final ref = deliveryRef(o);
  final id = _str(o['id']);
  return [
    for (final c in all)
      if (voiceIsDelivery(c) && (c.j['made_id'] == id || (ref.isNotEmpty && _sameRef(voiceDeliveryOf(c)?.ref ?? '', ref)))) c,
  ]..sort((a, b) => _str(a.j['said_at']).compareTo(_str(b.j['said_at'])));
}

/// "Q7R8" and "TK-Q7R8" are the same delivery.
bool _sameRef(String a, String b) {
  String bare(String x) => x.toUpperCase().replaceFirst(RegExp(r'^[A-Z]{2}-'), '');
  return a.isNotEmpty && bare(a) == bare(b);
}

/// Reads the voice commands a rider's pages show: what was said, and what
/// is asked.
Future<List<VoiceCommand>> _commands(Auth auth) async {
  final out = <String, VoiceCommand>{};
  // The newest, and those asking (which one, the cash) or waiting for a
  // photo, which are To sort's.
  for (final q in const [{'limit': '50'}, {'tab': 'to_sort', 'limit': '50'}]) {
    try {
      final res = await auth.transport.send('GET', voiceApi, query: q);
      for (final m in (res is Map ? res['commands'] as List? ?? const [] : const [])) {
        if (m is Map) out[m['id'] as String] = VoiceCommand(m.cast<String, dynamic>());
      }
    } on Object {
      // Voice off, or not for this person: the pages are whole without it.
    }
  }
  return out.values.toList()..sort((a, b) => _str(b.j['said_at']).compareTo(_str(a.j['said_at'])));
}

/// The rider's `said` lines on its order (GET /v1/trade-orders/{id}), as
/// the voice commands they are: words, when, the step, who was told, and
/// whether Wrong one? can still be sent.
List<VoiceCommand> saidOnOrder(Map<String, dynamic> o) => [
  for (final x in _maps(o['said']))
    VoiceCommand({
      'id': _str(x['command_id']),
      'said_at': _str(x['at']),
      'state': 'recorded',
      'words': _str(x['words']),
      'line': _str(x['line']),
      'made_kind': 'delivery_step',
      'made_id': _str(o['id']),
      'wrong': x['wrong'] == true,
      'can_sort': true,
      'delivery': {'ref': deliveryRef(o), 'business': _str(o['buyer_name']), 'step': _str(x['step']), 'told': _str(x['told'])},
    }),
]..sort((a, b) => _str(a.j['said_at']).compareTo(_str(b.j['said_at'])));

/// The rider business's Deliveries, in the bar in Orders' place.
class DeliveriesTab extends StatefulWidget {
  const DeliveriesTab({super.key, required this.auth, this.queue, this.now = DateTime.now, this.pickers = const Pickers()});
  final Auth auth;

  /// The microphone's queue: its lines read the list again, and the hint
  /// under the list shows while the microphone does.
  final VoiceQueue? queue;
  final DateTime Function() now;
  final Pickers pickers;

  @override
  State<DeliveriesTab> createState() => _DeliveriesTabState();
}

class _DeliveriesTabState extends State<DeliveriesTab> {
  List<Map<String, dynamic>>? _orders;
  List<VoiceCommand> _said = const [];
  Map<String, dynamic>? _availability;
  String? _error;
  String _show = 'held';
  StreamSubscription<VoiceNews>? _news;

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
    // A rider's word said by voice moves a delivery: read again.
    _news = widget.queue?.news.stream.listen((n) {
      if (voiceIsDelivery(n.command) && mounted) unawaited(_load());
    });
  }

  @override
  void dispose() {
    unawaited(_news?.cancel());
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final res = await _auth.transport.send('GET', '/v1/trade-orders');
      final orders = [
        for (final o in _maps(res is Map ? res['orders'] : null))
          if (o['delivery'] is Map) o,
      ];
      final said = await _commands(_auth);
      Map<String, dynamic>? a;
      try {
        final r = await _auth.transport.send('GET', '/v1/availability');
        if (r is Map) a = r.cast<String, dynamic>();
      } on Object {
        // Said without it.
      }
      if (!mounted) return;
      setState(() => (_orders = orders, _said = said, _availability = a, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _open(Map<String, dynamic> o, {bool askPhoto = false}) async {
    await tkPush<void>(context, DeliveryPage(auth: _auth, id: _str(o['id']), order: o, askPhoto: askPhoto, pickers: widget.pickers, now: widget.now));
    if (mounted) await _load();
  }

  Widget _row(BuildContext context, Map<String, dynamic> o) {
    final look = TkLook.of(context);
    final status = _str(o['status']);
    final d = _map(o['delivery']);
    final ref = deliveryRef(o);
    final byVoice = status == 'delivered' && saidAbout(_said, o).any((c) => voiceDeliveryOf(c)?.step == 'delivered');
    final cash = deliveryCash(o);
    final sub = [
      if (_str(d['drop_area']).isNotEmpty) 'to ${_str(d['drop_area'])}',
      if (status != 'received') deliveryWhere(o),
    ].join(' · ');
    // Premium: said by voice, or the cash to collect, at the row's end.
    final end = byVoice ? 'said by voice' : (deliveryHeld(o) && cash > 0 ? 'cash ${naira(cash)}' : null);
    final (String? words, ({Color fill, Color ink})? accent) = switch (status) {
      'received' => ('Offered', (fill: look.orange, ink: look.orangeInk)),
      'accepted' => ('Accepted', null),
      'dispatched' => ('Picked up', null),
      'arrived' => ('At the door', (fill: look.orange, ink: look.orangeInk)),
      _ => (null, null),
    };
    return TkListRow(
      title: [ref, _str(o['buyer_name'])].where((x) => x.isNotEmpty).join(' · '),
      sub: sub,
      icon: status == 'delivered' ? 'b-check' : 'b-bike',
      square: look.blue,
      chevron: false,
      status: words,
      statusAccent: accent,
      amountKobo: status == 'delivered' ? _int(o['total_kobo']) : null,
      amountSub: end,
      onTap: () => unawaited(_open(o)),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final now = widget.now();
    final all = _orders ?? const <Map<String, dynamic>>[];
    final held = all.where(deliveryHeld).toList()
      ..sort((a, b) {
        // At the door first, then picked up, then accepted.
        int rank(Map<String, dynamic> o) => switch (o['status']) {
          'arrived' => 0,
          'dispatched' => 1,
          _ => 2,
        };
        return rank(a).compareTo(rank(b));
      });
    final offered = all.where((o) => o['status'] == 'received').toList();
    final done = all.where((o) => deliveredToday(o, now)).toList()..sort((a, b) => _str(b['delivered_at']).compareTo(_str(a['delivered_at'])));
    final asked = [
      for (final c in _said)
        if (voiceIsDelivery(c) && c.answerable && c.canSort) c,
    ];
    final photos = [
      for (final c in _said)
        if (voiceNeedsPhoto(c)) c,
    ];
    // Held deliveries the server says wait for a photo (`needs_photo`), whose
    // command is not among those read.
    final photoOrders = [
      for (final o in held)
        if (o['needs_photo'] == true &&
            !photos.any((c) => c.j['id'] == o['needs_photo_command'] || c.j['made_id'] == o['id'] || _sameRef(voiceDeliveryOf(c)?.ref ?? '', deliveryRef(o))))
          o,
    ];
    final name = _str(widget.auth.me?.tenantName);
    final a = _availability;
    final head = [
      if (name.isNotEmpty) name,
      if (a != null) availabilityWord(a, now),
      '${held.length} held',
    ].join(' · ');
    final mic = widget.queue?.mic;
    Widget hint() => Padding(
      padding: const EdgeInsets.fromLTRB(12, 4, 12, 0),
      child: Text(
        'Say what happened: “delivered”, “I’m at the door”, “picked up ${held.length > 1 ? deliveryRef(held[1]) : 'TK-L4M5'}”, “customer not home”.',
        textAlign: TextAlign.center,
        style: tkText(size: 13, lineHeight: 1.35, color: t.muted),
      ),
    );
    return TkScreen(
      title: 'Deliveries',
      back: false,
      onRefresh: _load,
      actions: [
        TkHeadButton(icon: 'b-more', label: 'Your availability', onTap: () => unawaited(showAvailabilitySheet(context, auth: _auth, onChanged: () => unawaited(_load())))),
      ],
      under: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(20, 0, 20, 8),
            child: Text(head, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 14, color: t.muted)),
          ),
          TkChips<String>(
            label: 'Show',
            chips: [
              ('held', 'Held · ${held.length}'),
              ('offered', offered.isEmpty ? 'Offered' : 'Offered · ${offered.length}'),
              ('done', done.isEmpty ? 'Done today' : 'Done today · ${done.length}'),
            ],
            on: _show,
            onPick: (k) => setState(() => _show = k),
          ),
        ],
      ),
      children: [
        if (_error != null) TkSection(empty: _error!, children: const []),
        if (_orders == null && _error == null) const TkSection(empty: 'Loading your deliveries…', children: []),
        // Asked by voice: answered here, nothing recorded until then.
        for (final c in asked)
          VoiceRiderQuestion(
            auth: _auth,
            command: c,
            onAnswered: (_) => unawaited(_load()),
          ),
        // "delivered" said, the photo still to take.
        for (final c in photos)
          () {
            final dv = voiceDeliveryOf(c);
            final o = all.where((o) => c.j['made_id'] == o['id'] || _sameRef(dv?.ref ?? '', deliveryRef(o))).firstOrNull;
            return TkCallout(
              leading: TkIcon('b-camera', size: 20, color: look.orangeInk),
              title: '${dv?.ref ?? 'A delivery'}: delivered needs a photo',
              sub: c.question.isNotEmpty ? c.question : 'Nothing is done until the photo is taken.',
              color: look.orange,
              button: o == null ? null : 'Take the photo',
              semantics: 'Take the photo for ${dv?.ref ?? 'the delivery'}',
              onPressed: o == null ? null : () => unawaited(_open(o, askPhoto: true)),
            );
          }(),
        for (final o in photoOrders)
          TkCallout(
            leading: TkIcon('b-camera', size: 20, color: look.orangeInk),
            title: '${deliveryRef(o)}: delivered needs a photo',
            sub: 'Nothing is done until the photo is taken.',
            color: look.orange,
            button: 'Take the photo',
            semantics: 'Take the photo for ${deliveryRef(o)}',
            onPressed: () => unawaited(_open(o, askPhoto: true)),
          ),
        if (_orders != null) ...[
          if (_show == 'held') ...[
            TkSection(title: 'Held', inset: 56, empty: 'Nothing held. Offers come here when a business sends one.', children: [for (final o in held) _row(context, o)]),
            if (done.isNotEmpty) TkSection(title: 'Done today', inset: 56, children: [for (final o in done) _row(context, o)]),
          ],
          if (_show == 'offered') TkSection(title: 'Offered', inset: 56, empty: 'No offers now.', children: [for (final o in offered) _row(context, o)]),
          if (_show == 'done') TkSection(title: 'Done today', inset: 56, empty: 'Nothing delivered yet today.', children: [for (final o in done) _row(context, o)]),
          // A question asked: how to skip it next time (drawing 4).
          if (asked.isNotEmpty)
            Padding(
              padding: const EdgeInsets.fromLTRB(12, 4, 12, 0),
              child: Text(
                'Nothing is done until you tap. Say the reference to skip this: “delivered ${held.isEmpty ? 'Q7R8' : deliveryRef(held.first).replaceFirst(RegExp(r'^[A-Z]{2}-'), '')}”.',
                textAlign: TextAlign.center,
                style: tkText(size: 13, lineHeight: 1.35, color: t.muted),
              ),
            )
          else if (mic != null)
            ValueListenableBuilder<bool>(valueListenable: mic, builder: (_, on, _) => on ? hint() : const SizedBox.shrink()),
        ],
      ],
    );
  }
}

/// One delivery, as its rider sees it (§33 drawings 2, 3, 5 and 6).
class DeliveryPage extends StatefulWidget {
  const DeliveryPage({super.key, required this.auth, required this.id, this.order, this.askPhoto = false, this.pickers = const Pickers(), this.now = DateTime.now});
  final Auth auth;

  /// The order's id, or its reference.
  final String id;

  /// The order as the list had it, shown while it is read again.
  final Map<String, dynamic>? order;

  /// "delivered" was said and the business asks for a photo: the sheet
  /// asks for it as the page opens.
  final bool askPhoto;
  final Pickers pickers;
  final DateTime Function() now;

  @override
  State<DeliveryPage> createState() => _DeliveryPageState();
}

class _DeliveryPageState extends State<DeliveryPage> {
  late Map<String, dynamic>? _o = widget.order;
  List<VoiceCommand> _said = const [];
  String? _error;
  bool _busy = false;
  bool _asked = false;

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final res = await _auth.transport.send('GET', '/v1/trade-orders/${Uri.encodeComponent(widget.id)}');
      final o = res is Map ? _map(res['order']) : const <String, dynamic>{};
      final all = await _commands(_auth);
      if (!mounted) return;
      // What was said, from the order (`said`), else from the voice list;
      // what is asked about it always from the voice list.
      final about = o.isEmpty ? _said : saidAbout(all, o);
      final said = o['said'] is List ? [...saidOnOrder(o), ...about.where((c) => c.answerable || voiceNeedsPhoto(c))] : about;
      setState(() => (_o = o.isEmpty ? _o : o, _said = o.isEmpty ? _said : said, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
    if (mounted && widget.askPhoto && !_asked && _o != null && deliveryNeedsPhoto(_o!, _said)) {
      _asked = true;
      await _delivered();
    }
  }

  Future<void> _step(String step, {PickedFile? photo, String? reason}) async {
    final o = _o;
    if (o == null || _busy) return;
    setState(() => _busy = true);
    try {
      await sendDeliveryStep(_auth, o, step, photo: photo, reason: reason);
      if (mounted) showTkToast(context, deliveryLine(step, deliveryRef(o), _str(o['buyer_name'])));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
    if (mounted) await _load();
  }

  /// Taking a delivery asks first, as an order does: only the business can
  /// take it back afterwards.
  Future<void> _accept() async {
    final o = _o;
    if (o == null || !await askDelivery(context, o) || !mounted) return;
    await _step('accept');
  }

  /// Delivered: with the photo first when the business asks for one
  /// (drawing 3); Not yet leaves it at the door.
  /// Cash still due is what delivers it, asked first.
  Future<void> _delivered() async {
    final o = _o;
    if (o == null || shortCashWords(o).isNotEmpty) return;
    final cash = _int(_map(o['delivery'])['cash_kobo']) > 0;
    final step = cash ? 'cash' : 'delivered';
    if (cash && !await askCashTaken(context, o)) return;
    if (!mounted) return;
    if (_map(o['delivery'])['proof_required'] != true) return _step(step);
    if (!await askDeliveryPhoto(context, business: _str(o['buyer_name'])) || !mounted) return;
    PickedFile? p;
    try {
      p = await widget.pickers.camera(side: 1600);
    } on Object catch (e) {
      // Plain words, and the phone's settings when refused.
      if (mounted) sayPickProblem(context, e);
      return;
    }
    if (p != null && mounted) await _step(step, photo: p);
  }

  Future<void> _couldNot() async {
    final reason = await showTkPick<String>(context, crumb: deliveryRef(_o ?? const {}), goes: true, title: 'Why could you not deliver it?', choices: couldNotReasons);
    if (reason != null && mounted) await _step('could_not', reason: reason);
  }

  Future<void> _notHome() async {
    final o = _o;
    if (o == null) return;
    final c = _map(_map(o['delivery'])['customer']);
    final who = _str(c['name']).isEmpty ? 'The customer' : _str(c['name']);
    if (!await askSure(
      context,
      title: 'Customer not home?',
      body: '$who is sent: “Your rider is at your door and could not reach you.” ${_str(o['buyer_name'])} is told. The delivery stays at the door.',
      ok: 'Tell them',
      cancel: 'Not now',
      face: _str(c['name']),
      icon: 'b-home',
    )) {
      return;
    }
    await _step('not_home');
  }

  Future<void> _cant() async {
    final o = _o;
    if (o == null) return;
    final offered = o['status'] == 'received';
    if (!await askSure(
      context,
      title: offered ? 'Pass on ${deliveryRef(o)}?' : 'Can’t deliver ${deliveryRef(o)}?',
      body: offered ? 'It goes to another rider.' : '${_str(o['buyer_name'])} is told, and takes it back.',
      ok: offered ? 'Can’t take it' : 'Can’t deliver',
      cancel: 'Keep it',
      danger: true,
      icon: 'b-bike',
    )) {
      return;
    }
    await _step('cant');
  }

  Future<void> _wrong(VoiceCommand c) async {
    final now = await voiceSayWrong(context, _auth, c);
    if (now != null && mounted) setState(() => _said = [for (final x in _said) x.id == c.id ? now : x]);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final o = _o;
    final ref = o == null ? widget.id : deliveryRef(o);
    if (o == null) {
      return TkPageScreen(
        title: ref,
        backLabel: 'Back to Deliveries',
        children: [TkSection(empty: _error ?? 'Loading the delivery…', children: const [])],
      );
    }
    final status = _str(o['status']);
    final d = _map(o['delivery']);
    final c = _map(d['customer']);
    final phone = _str(c['phone']);
    final cash = deliveryCash(o);
    final held = deliveryHeld(o);
    final done = const {'delivered', 'declined', 'cancelled'}.contains(status);
    String at(Object? v) => _str(v).isEmpty ? '' : lagosTime(_str(v));
    final rank = switch (status) {
      'accepted' => 1,
      'dispatched' => 2,
      'arrived' => 3,
      'delivered' => 4,
      _ => 0,
    };
    final steps = [
      (label: 'Accepted', when: at(o['accepted_at']), done: rank >= 1),
      (label: 'Picked up', when: at(d['picked_up_at']), done: rank >= 2),
      (label: 'At the door', when: at(d['arrived_at']), done: rank >= 3),
      (label: 'Delivered', when: at(o['delivered_at']), done: rank >= 4),
    ];
    final short = shortCashWords(o);
    final next = switch (status) {
      'received' => ('accept', 'Accept'),
      'accepted' => ('picked_up', 'Picked up'),
      'dispatched' => ('arrived', 'At the door'),
      'arrived' => cashToTake(o) ? ('cash', 'Cash received') : ('delivered', 'Delivered'),
      _ => null,
    };
    final asked = [
      for (final x in _said)
        if (x.answerable && x.canSort) x,
    ];
    final said = [
      for (final x in _said)
        if (!x.answerable && !x.reading && !voiceNeedsPhoto(x) && x.words.isNotEmpty) x,
    ];
    // Customer not home said, and it is still at the door (drawing 5).
    final notHomeSaid = said.where((x) => voiceDeliveryOf(x)?.step == 'not_home').lastOrNull;
    final notHomeAt = _str(d['not_home_at']).isNotEmpty ? _str(d['not_home_at']) : _str(notHomeSaid?.j['said_at']);
    final notHome = status == 'arrived' && notHomeAt.isNotEmpty ? notHomeAt : null;
    final customer = _str(c['name']).isEmpty ? 'The customer' : _str(c['name']);
    final address = [_str(c['address']), _str(d['drop_area'])].where((x) => x.isNotEmpty).join(', ');
    return TkPageScreen(
      title: ref,
      backLabel: 'Back to Deliveries',
      description: 'One delivery: its steps, where to pick it up and take it, the cash to collect and what you said by voice. Each step tells the customer and ${_str(o['buyer_name'])}, as a tap does.',
      onRefresh: _load,
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: Text(
            [_str(o['buyer_name']), if (_int(o['total_kobo']) > 0) 'fee ${naira(_int(o['total_kobo']))}'].join(' · '),
            style: tkText(size: 14, color: t.muted),
          ),
        ),
        if (rank > 0 || status == 'received') TkSteps(steps: steps),
        if (notHome != null)
          TkCallout(
            leading: TkIcon('b-alert', size: 20, color: look.orangeInk),
            title: 'Customer not home, ${lagosTime(notHome)}',
            sub: '${notHomeSaid != null ? 'You said it. ' : ''}$customer was sent: “Your rider is at your door and could not reach you.” ${_str(o['buyer_name'])} was told.',
            subLines: 4,
            color: look.orange,
          ),
        // "delivered" said, the photo still to take (drawing 3).
        // Said short: nothing is recorded, and the photo waits for the cash.
        if (deliveryHeld(o) && short.isNotEmpty)
          TkCallout(leading: TkIcon('b-cash', size: 20, color: look.orangeInk), title: 'The cash was short', sub: short, subLines: 5, color: look.orange)
        else if (deliveryHeld(o) && deliveryNeedsPhoto(o, _said))
          TkCallout(
            leading: TkIcon('b-camera', size: 20, color: look.orangeInk),
            title: 'Waiting for the photo',
            sub: 'You said “delivered”. Nothing is done until the photo is taken.',
            color: look.orange,
            button: 'Take the photo',
            onPressed: _busy ? null : () => unawaited(_delivered()),
          ),
        for (final x in asked)
          VoiceRiderQuestion(
            auth: _auth,
            command: x,
            icon: x.ask == 'cash' || voiceDeliveryOf(x)?.step == 'cash' || x.ask == 'amount' ? 'b-cash' : 'b-query',
            onAnswered: (_) => unawaited(_load()),
          ),
        if (_str(d['pickup']).isNotEmpty && notHome == null)
          TkSection(
            title: 'Pick up',
            inset: 56,
            children: [
              TkListRow(
                title: _str(d['pickup']),
                sub: rank >= 2 && at(d['picked_up_at']).isNotEmpty ? 'picked up ${at(d['picked_up_at'])}' : '',
                icon: 'b-pin',
                square: look.blue,
                chevron: false,
                trailing: _str(d['pickup_link']).isEmpty
                    ? null
                    : TkTextButton(
                        label: 'Map',
                        semantics: 'Map of the pick-up',
                        onTap: () => openOrSay(context, () => openOutside(Uri.parse(_str(d['pickup_link']))), 'The map could not be opened.'),
                      ),
              ),
            ],
          ),
        TkSection(
          title: 'Drop',
          inset: 56,
          children: [
            if (held && (c.isNotEmpty))
              TkListRow(
                title: customer,
                sub: [if (phone.isNotEmpty) phone, if (address.isNotEmpty) address, if (_str(c['landmark']).isNotEmpty) _str(c['landmark'])].join(' · '),
                subLines: 3,
                icon: 'b-person',
                square: look.blue,
                chevron: false,
                trailing: phone.isEmpty
                    ? null
                    : TkTextButton(
                        label: 'Call',
                        semantics: 'Call ${phoneWords(phone)}',
                        onTap: () => openOrSay(context, () => callPhone(phone), 'That number could not be called.'),
                      ),
              )
            else
              TkListRow(
                title: _str(d['drop_area']).isEmpty ? 'The area is on the order' : _str(d['drop_area']),
                sub: done ? '' : 'Who and where, once you accept it',
                icon: 'b-pin',
                square: look.blue,
                chevron: false,
              ),
            if (d['door_payment'] == true && !done)
              TkListRow(
                title: 'Cash at the door',
                sub: cash > 0 ? '${naira(cash)} to collect' : 'The customer pays at the door',
                icon: 'b-cash',
                square: look.blue,
                chevron: false,
              ),
            if (d['proof_required'] == true && !done)
              TkListRow(title: 'A photo when you deliver', sub: '${_str(o['buyer_name'])} asks for one', icon: 'b-camera', square: look.blue, chevron: false),
          ],
        ),
        if (said.isNotEmpty)
          TkSection(
            title: 'Said',
            inset: 56,
            children: [
              for (final x in said)
                () {
                  final dv = voiceDeliveryOf(x);
                  final told = dv?.told ?? '';
                  final who = switch (dv?.step) {
                    // Premium: what was said is the title; who was told
                    // the line ("Ngozi told", "Ngozi, Mama Put told").
                    'not_home' => () {
                      final all = [if (told.isNotEmpty) told, if (_str(o['buyer_name']).isNotEmpty) _str(o['buyer_name'])];
                      return all.isEmpty ? '' : '${all.join(', ')} told';
                    }(),
                    _ when told.isNotEmpty => '$told told',
                    _ => 'by voice',
                  };
                  return TkListRow(
                    title: '“${x.words}”',
                    titleLines: 2,
                    sub: [lagosTime(_str(x.j['said_at'])), if (who.isNotEmpty) who].join(' · '),
                    icon: 'b-mic',
                    square: look.blue,
                    chevron: false,
                    trailing: voiceCanSayWrong(x) ? TkTextButton(label: 'Wrong one?', semantics: 'Wrong one? ${x.words}', onTap: () => unawaited(_wrong(x))) : null,
                  );
                }(),
            ],
          ),
        if (next != null)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (short.isEmpty) TkCta(label: next.$2, onTap: _busy ? null : () => unawaited(switch (next.$1) {
                'delivered' || 'cash' => _delivered(),
                'accept' => _accept(),
                _ => _step(next.$1),
              })),
              const SizedBox(height: 4),
              Wrap(
                spacing: 24,
                children: [
                  if (status == 'arrived' && notHome == null) TkTextButton(label: 'Customer not home', onTap: _busy ? null : () => unawaited(_notHome())),
                  if (status == 'dispatched' || status == 'arrived') TkTextButton(label: 'Could not deliver', onTap: _busy ? null : () => unawaited(_couldNot())),
                  if (status == 'received') TkTextButton(label: 'Can’t take it', onTap: _busy ? null : () => unawaited(_cant())),
                  // A held delivery is released by the business, not the
                  // rider: the server's Can't answers an offer only.
                ],
              ),
            ],
          ),
        if (_error != null) TkSection(empty: _error!, children: const []),
      ],
    );
  }
}
