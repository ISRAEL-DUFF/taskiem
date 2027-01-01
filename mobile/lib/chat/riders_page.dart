// Riders (web StorefrontRiders.tsx; Dispatch.tsx RidersPayPage, RemitModal,
// BankModal, PaySetupModal; stepup.tsx; lib/riders.ts, lib/dispatch.ts):
// the business's own riders, the areas they cover, where Taskiem reaches
// them and whether they are free; added, changed, on leave, retired; the
// link for riders shared. Pay riders: the cash riders owe (handed in), what
// each is due, their bank accounts (a change confirmed with an
// authenticator code), the weekly payout, paying now, a payout not paid.

import 'dart:async' show unawaited;

import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';

import '../kit/polling.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/links.dart';
import '../kit/forms.dart' show TkSwitchRow, errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/modal.dart';
import 'groups.dart' show askSure;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField, TkPickBox;
import '../kit/open.dart' show TkInWords, TkOpen, TkOpenLine, TkPine;
import '../kit/open_money.dart' show TkGoes, TkMoneyTop, TkSending, TkSheetWords, TkWrong, showTkOpenSheet;
import '../kit/open_pay.dart' show TkFaceUnder, TkPineCta, TkPineFigure;
import '../kit/open_saved.dart' show showTkActs, showTkGoRows;
import '../kit/open_settings.dart' show TkNotLoaded, showTkPick;
import '../kit/open_stock.dart' show TkFieldNote, TkTwoFields;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import '../api/api.g.dart' show ListPayBanksResponseBanksItem, Payment;
import 'book_sheet.dart' show lagosTime, whenLabel;
import 'menu_card.dart' show catalogueOf;
import 'pay_many.dart' show payAllRiders, peopleWords;
import 'pay_sheet.dart' show openPay, PaySheet, paymentSentWords, pickPayBank, riderPayAction;
import 'product_form.dart' show SaveKey;
import 'saved_fill.dart' show SavedButton, bankCodeIn, pickSavedAccount, pickSavedPhone;
import 'step_up.dart' show withStepUp;
import 'stock_page.dart' show feeKobo, feeTyped;
import 'words.dart' show CardTone, naira;
import '../kit/mobile.dart';
import '../theme/look.dart';

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

void _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Opens Riders.
void openRiders(BuildContext context, Auth auth) => _push(context, RidersPage(auth: auth));

/// Opens Pay riders.
void openRidersPay(BuildContext context, Auth auth) => _push(context, RidersPayPage(auth: auth));

/// Riders need text messages: a Taskiem without them answers 409.
bool _off(Object? e) => e is ApiError && e.status == 409;

/// riders.ts stateLine.
String stateLine(Map<String, dynamic> r) {
  final p = (r['presence'] as Map?)?.cast<String, dynamic>() ?? const {};
  if (r['active'] != true) return 'On leave';
  if (p['state'] == 'off') return 'Off';
  if (p['state'] == 'busy') return _str(p['until']).isNotEmpty ? 'Busy till ${lagosTime(_str(p['until']))}' : 'Busy';
  // Reached by SMS alone, they can be told of an order and cannot take it.
  return notTapped(r) ? 'Link not tapped' : 'Free';
}

/// riders.ts notTapped: they have not tapped the link for riders, so an
/// offer cannot be accepted. One linked by their own business takes it there.
bool notTapped(Map<String, dynamic> r) => r['reached'] == 'sms' && _str(r['link_id']).isEmpty;

/// riders.ts stateTone.
CardTone stateTone(Map<String, dynamic> r) {
  final s = ((r['presence'] as Map?) ?? const {})['state'];
  if (r['active'] != true || s == 'off') return CardTone.plain;
  return s == 'busy' || notTapped(r) ? CardTone.warn : CardTone.lime;
}

/// riders.ts riderSub.
String riderSub(Map<String, dynamic> r) {
  final zones = ((r['zones'] as List?) ?? const []).whereType<String>().toList();
  return [
    zones.isNotEmpty ? zones.join(', ') : 'All areas',
    if (_int(r['fee_kobo']) > 0) '${naira(_int(r['fee_kobo']))} a delivery',
    switch (r['reached']) {
      'whatsapp' => 'On WhatsApp',
      'telegram' => 'On Telegram',
      _ => 'By SMS until they tap the link',
    },
    if (r['rating'] is num && _int(r['ratings']) > 0) 'rated ${(r['rating'] as num).toStringAsFixed(1)} of 5 (${_int(r['ratings'])})',
    if (r['not_answering'] == true) 'not answering offers today',
  ].join(' · ');
}

/// A rider on one line: their areas, how Taskiem reaches them and their
/// rating ("Lekki · WhatsApp · rated 4.5"); the fee sits at the row's end
/// ([riderFee]).
String riderLine(Map<String, dynamic> r) {
  final zones = ((r['zones'] as List?) ?? const []).whereType<String>().toList();
  return [
    zones.isNotEmpty ? zones.join(', ') : 'All areas',
    switch (r['reached']) {
      'whatsapp' => 'WhatsApp',
      'telegram' => 'Telegram',
      _ => 'text',
    },
    if (r['rating'] is num && _int(r['ratings']) > 0) 'rated ${(r['rating'] as num).toStringAsFixed(1)}',
    if (r['not_answering'] == true) 'not answering today',
  ].join(' · ');
}

/// A rider's fee at their row's end: "₦1,000 a trip", or null.
String? riderFee(Map<String, dynamic> r) => _int(r['fee_kobo']) > 0 ? '${naira(_int(r['fee_kobo']))} a trip' : null;

/// riders.ts riderProblem.
String? riderProblem({required String name, required String phone, required String fee, required bool adding}) {
  final n = name.trim();
  if (n.isEmpty) return 'Enter the rider’s name.';
  if (n.length > 60) return 'A name is up to 60 characters.';
  if (adding && phone.replaceAll(RegExp(r'\D'), '').length < 10) return 'Enter the rider’s mobile number, like 0803 123 4567.';
  final k = feeKobo(fee);
  if (k == null || k > 10000000) return 'The fee per delivery is an amount from ₦0 to ₦100,000.';
  return null;
}

/// orders.ts zoneLine.
String zoneLine(Map<String, dynamic> z) => '${z['name']}, ${_int(z['fee_kobo']) > 0 ? '${naira(_int(z['fee_kobo']))} delivery' : 'free delivery'}';

/// dispatch.ts payLineSub.
String payLineSub(Map<String, dynamic> l) {
  final n = _int(l['deliveries']);
  return [
    '$n ${n == 1 ? 'delivery' : 'deliveries'}, fees ${naira(_int(l['fees_kobo']))}',
    if (_int(l['owed_kobo']) > 0) 'less ${naira(_int(l['owed_kobo']))} cash they owe',
    _str(l['bank']).isNotEmpty ? _str(l['bank']) : 'No bank account yet',
  ].join(' · ');
}

/// dispatch.ts payoutSub.
String payoutSub(Map<String, dynamic> x) {
  final n = _int(x['deliveries']);
  var s = '$n ${n == 1 ? 'delivery' : 'deliveries'}';
  if (_int(x['owed_kobo']) > 0) s += ', ${naira(_int(x['owed_kobo']))} cash taken off';
  if (_str(x['created_at']).isNotEmpty) s += ' · started ${whenLabel(_str(x['created_at']))}';
  return s;
}

/// dispatch.ts PAYOUT_STATUS.
({String label, CardTone tone}) payoutStatus(String s) => switch (s) {
  'pending' => (label: 'Being paid', tone: CardTone.warn),
  'paid' => (label: 'Paid', tone: CardTone.lime),
  'failed' => (label: 'Not paid', tone: CardTone.danger),
  'cancelled' => (label: 'Not approved', tone: CardTone.plain),
  _ => (label: s, tone: CardTone.plain),
};

/// dispatch.ts bankProblem.
String? bankProblem(String code, String number) {
  if (!RegExp(r'^[0-9A-Za-z]{3,6}$').hasMatch(code.trim())) return 'Choose the rider’s bank.';
  if (!RegExp(r'^\d{10}$').hasMatch(number.trim())) return 'An account number is 10 digits.';
  return null;
}

/// dispatch.ts remitProblem.
String? remitProblem(String amount, int owed) {
  final k = feeKobo(amount);
  if (k == null || k <= 0) return 'Enter the amount, like 6500.';
  if (k > owed) return 'They owe ${naira(owed)}, less than that.';
  return null;
}

const _weekdays = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

// --- riders ---

/// The business's own riders.
class RidersPage extends StatefulWidget {
  const RidersPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<RidersPage> createState() => _RidersPageState();
}

class _RidersPageState extends State<RidersPage> with Polling {
  bool _retired = false;
  Map<String, dynamic>? _view;
  int? _due;
  int? _owedTotal;
  Object? _error;
  bool _busy = false;
  String? _actError;
  // Paying people is on here (money.pay and a payments account): Pay on a
  // rider with a bank account kept.
  bool _pays = false;

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 60), _load);
    if (_auth.can('money.pay')) {
      catalogueOf(_auth).then((topics) {
        final on = topics.any((t) => t.actions.any((a) => a.id == 'pay.person'));
        if (mounted && on) setState(() => _pays = true);
      }, onError: (Object _) {});
    }
  }

  Future<void> _load() async {
    final retired = _retired;
    try {
      final v = (await _auth.transport.send('GET', '/v1/riders', query: retired ? {'retired': 'true'} : null) as Map).cast<String, dynamic>();
      // Another filter was picked meanwhile: its own answer is coming.
      if (!mounted || retired != _retired) return;
      setState(() => (_view = v, _error = null));
    } on Object catch (e) {
      if (mounted && retired == _retired) setState(() => _error = e);
      return;
    }
    // What Pay riders says, on its row: due, and the cash owed.
    try {
      final r = (await _auth.transport.send('GET', '/v1/riders/pay') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _due = _maps(r['lines']).fold<int>(0, (n, l) => n + _int(l['net_kobo'])));
    } on Object {
      // The row says what it is for.
    }
    try {
      final r = (await _auth.transport.send('GET', '/v1/riders/owed') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _owedTotal = _maps(r['owed']).fold<int>(0, (n, o) => n + _int(o['owed_kobo'])));
    } on Object {
      // As above.
    }
  }

  Future<void> _run(Future<void> Function() f, String done) async {
    setState(() => (_busy = true, _actError = null));
    try {
      await f();
      if (mounted) showTkToast(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) setState(() => _actError = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  static String _state(Map<String, dynamic> r) => r['active'] != true ? 'leave' : (_str((r['presence'] as Map?)?['state']).ifEmpty('free'));

  /// Those free first, then those out, then those off or on leave.
  static List<Map<String, dynamic>> _inOrder(List<Map<String, dynamic>> riders) {
    const order = {'free': 0, 'busy': 1, 'off': 2, 'leave': 3};
    return [...riders]..sort((a, b) => (order[_state(a)] ?? 2) - (order[_state(b)] ?? 2));
  }

  /// The green: how many are free, each one's face and how they stand, and
  /// the link that gets them the deliveries.
  Widget _top(List<Map<String, dynamic>> riders, String url) {
    final free = riders.where((r) => _state(r) == 'free').length;
    final busy = riders.where((r) => _state(r) == 'busy').length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkPineFigure(
          semanticsLabel: 'Riders now',
          label: 'Free now',
          end: '${riders.length} ${riders.length == 1 ? 'rider' : 'riders'}',
          figure: '$free',
          after: 'free${busy > 0 ? ' · $busy out' : ''}',
          bottom: 14,
        ),
        // To the screen's edge, and past it as they scroll.
        SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          physics: const BouncingScrollPhysics(),
          padding: const EdgeInsets.fromLTRB(9, 0, 9, 22),
          child: Builder(
            builder: (context) => Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                for (final r in _inOrder(riders))
                  SizedBox(
                    width: MediaQuery.textScalerOf(context).scale(78),
                    child: TkFaceUnder(
                      name: _str(r['name']),
                      dot: switch (_state(r)) {
                        'free' => tkLookOpenPine.limeInk,
                        'busy' => tkLookOpenPine.blue,
                        _ => TkPine.soft.withValues(alpha: 0.7),
                      },
                      word: switch (_state(r)) {
                        'free' => 'free',
                        'busy' => _str((r['presence'] as Map?)?['until']).isNotEmpty ? 'till ${lagosTime(_str((r['presence'] as Map)['until']))}' : 'busy',
                        'leave' => 'on leave',
                        _ => 'off',
                      },
                    ),
                  ),
              ],
            ),
          ),
        ),
        if (url.isNotEmpty) ...[
          const Padding(padding: EdgeInsets.symmetric(horizontal: 16), child: TkOpenLine()),
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 0, 16, 8),
            child: TkListRow(
              title: 'The link for riders',
              sub: 'One tap gets them your deliveries on WhatsApp',
              icon: 'b-share',
              alsoTaps: () => unawaited(_share(url)),
              trailing: TkInWords(label: 'Share', semantics: 'Share the link for riders', size: 15.5, onTap: () => unawaited(_share(url))),
            ),
          ),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final v = _view;
    final riders = v == null ? const <Map<String, dynamic>>[] : _maps(v['riders']);
    final zones = v == null ? const <Map<String, dynamic>>[] : _maps(v['zones']);
    final url = _str(v?['tap_in_url']);
    final due = _due;
    final owed = _owedTotal;
    final off = _off(_error);
    return TkPageScreen(
      title: 'Riders',
      onRefresh: _load,
      action: v == null ? null : TkHeadButton(icon: 'b-plus', label: 'Add a rider', onTap: () => _edit(null)),
      under: TkChips<bool>(
        label: 'Show',
        chips: const [(false, 'Current'), (true, 'Retired')],
        on: _retired,
        onPick: (x) {
          if (x == _retired) return;
          setState(() => (_retired = x, _view = null));
          _load();
        },
      ),
      hero: _retired || (v == null ? _error != null : riders.isEmpty)
          ? null
          : (v == null ? const TkPineFigure(label: 'Free now', figure: '…') : _top(riders, url)),
      children: [
        if (off)
          const TkEmpty(mark: 'b-person', ring: true, title: 'Riders need text messages', line: 'Text messages are not set up on this Taskiem yet.')
        else if (_error != null)
          v == null ? TkNotLoaded('Couldn’t load your riders', why: errorWords(_error!), onTry: _load) : TkWrong(errorWords(_error!)),
        if (_actError != null) TkErrorBox(_actError!),
        if (v == null && _error == null) const TkLoading(rows: 4, label: 'Loading your riders…'),
        if (v != null && !_retired && riders.isEmpty)
          TkEmpty(
            mark: 'b-bike',
            ring: true,
            title: 'No riders yet',
            line: 'Add the people who deliver your orders.',
            action: TkSmallButton(label: 'Add a rider', primary: true, onPressed: () => _edit(null)),
          ),
        if (v != null && _retired && riders.isEmpty) const TkEmpty(mark: 'b-bike', ring: true, title: 'No retired riders', line: 'A rider you retire shows here.'),
        if (v != null && !_retired)
          TkSection(
            title: 'Pay',
            children: [
              TkListRow(
                title: 'Pay riders',
                sub: owed != null && owed > 0 ? '${naira(owed)} cash owed to you' : (due != null ? 'Due to riders' : 'What they are due, and the cash they owe'),
                subLines: 2,
                icon: 'b-cash',
                amount: due == null ? null : naira(due),
                trailing: const TkGoes(),
                onTap: () => openRidersPay(context, _auth),
                semanticsLabel: 'Pay riders',
              ),
              // Paying people is on: what each is due, as one batch to
              // check, paid with one passkey.
              if (_pays && (due ?? 0) > 0)
                TkListRow(
                  title: 'Pay all riders',
                  sub: 'What each is due, with one passkey',
                  subLines: 2,
                  icon: 'b-people',
                  trailing: const TkGoes(),
                  onTap: _payAll,
                  semanticsLabel: 'Pay all riders what each is due',
                ),
            ],
          ),
        if (v != null && riders.isNotEmpty)
          TkSection(
            title: _retired ? 'Retired riders' : 'Your riders',
            countWords: _retired ? '${riders.length}' : null,
            children: [
              for (final r in _inOrder(riders))
                TkListRow(
                  title: _str(r['name']),
                  sub: riderLine(r),
                  subLines: 3,
                  amount: riderFee(r),
                  status: _retired ? null : stateLine(r),
                  statusAccent: _retired
                      ? null
                      : switch (_state(r)) {
                          'free' => (fill: look.lime, ink: look.accent),
                          'busy' => (fill: look.blue, ink: look.blueInk),
                          _ => null,
                        },
                  onTap: _retired ? null : () => _more(r),
                  // Their bank account is kept: paid from here.
                  foot: !_retired && _pays && _str(r['bank']).isNotEmpty
                      ? TkInWords(label: 'Pay ${_str(r['name'])}', size: 15, room: const EdgeInsets.fromLTRB(2, 0, 20, 13), onTap: () => _pay(r))
                      : null,
                ),
            ],
          ),
        if (v != null && !_retired && zones.isNotEmpty)
          TkSection(
            title: 'Areas and fees',
            children: [
              for (final z in zones)
                TkListRow(
                  title: _str(z['name']),
                  icon: 'b-pin',
                  amount: _int(z['fee_kobo']) > 0 ? naira(_int(z['fee_kobo'])) : 'No fee',
                  semanticsLabel: zoneLine(z),
                ),
            ],
          ),
      ],
    );
  }

  /// Share pressed: copy the link, or send it on WhatsApp.
  Future<void> _share(String url) async {
    final pick = await showTkGoRows(
      context,
      title: 'The link for riders',
      rows: [
        (key: 'copy', words: 'Copy the link', sub: 'To send it any way you like', icon: 'b-link'),
        (key: 'wa', words: 'Share on WhatsApp', sub: 'Pick who gets it', icon: 'b-chat'),
      ],
    );
    if (!mounted) return;
    if (pick == 'copy') {
      await Clipboard.setData(ClipboardData(text: url));
      if (mounted) showTkToast(context, 'Copied');
      return;
    }
    if (pick == 'wa') {
      await openOrSay(
        context,
        () => openOutside(Uri.parse('https://wa.me/?text=${Uri.encodeComponent('Tap to get our deliveries on WhatsApp: $url')}')),
        'WhatsApp could not be opened.',
      );
    }
  }

  /// Pay all riders: a batch of what each is due, to check and pay.
  Future<void> _payAll() async {
    final b = await payAllRiders(context, _auth);
    if (b != null && b.status == 'sent' && mounted) {
      showTkToast(context, 'Sent: ${peopleWords(b.count)}, ${naira(b.totalKobo)}');
      await _load();
    }
  }

  /// Pay on a rider: the Pay sheet, to the bank account kept for their
  /// payouts, for a delivery unless changed.
  Future<void> _pay(Map<String, dynamic> r) async {
    final name = _str(r['name']);
    final paid = await openPay<Payment>(context, (_) => PaySheet(auth: _auth, action: riderPayAction(name), riderId: _str(r['id']), from: 'tools'),
    );
    if (paid != null && mounted) showTkToast(context, '${paymentSentWords(paid)}: ${naira(paid.amountKobo)} to $name');
  }

  /// A rider pressed: change them, send the link again, retire them.
  Future<void> _more(Map<String, dynamic> r) async {
    if (_busy) return;
    final name = _str(r['name']);
    final pick = await showTkActs(
      context,
      title: name,
      crumb: riderLine(r),
      goes: true,
      rows: [
        (key: 'change', words: 'Change', sub: '', icon: 'b-file', danger: false),
        if (r['reached'] == 'sms') (key: 'link', words: 'Send the link again', sub: 'They have not tapped it yet', icon: 'b-send', danger: false),
        (key: 'retire', words: 'Retire', sub: 'Offered no more deliveries', icon: 'b-out', danger: true),
      ],
    );
    if (!mounted) return;
    switch (pick) {
      case 'change':
        await _edit(r);
      case 'link':
        await _run(() => _auth.transport.send('POST', '/v1/riders/${Uri.encodeComponent(_str(r['id']))}/invite', body: const {}), 'Link sent to $name');
      case 'retire':
        final yes = await askSure(
          context,
          title: 'Retire $name?',
          body: 'They are offered no more deliveries, and keep the ones they made.',
          ok: 'Retire',
          cancel: 'Keep them',
          danger: true,
          face: name,
        );
        if (!yes) return;
        await _run(() => _auth.transport.send('POST', '/v1/riders/${Uri.encodeComponent(_str(r['id']))}/retire', body: const {}), '$name retired');
    }
  }

  Future<void> _edit(Map<String, dynamic>? r) async {
    final zones = _maps(_view?['zones']);
    final said = await showTkOpenSheet<String>(
      context,
      (_) => _RiderForm(auth: _auth, rider: r, zones: zones),
    );
    if (said == null || !mounted) return;
    showTkToast(context, said);
    if (_retired) setState(() => _retired = false);
    await _load();
  }
}

/// Add a rider, or change one: their name, areas, fee, and on leave.
class _RiderForm extends StatefulWidget {
  const _RiderForm({required this.auth, required this.rider, required this.zones});
  final Auth auth;
  final Map<String, dynamic>? rider;
  final List<Map<String, dynamic>> zones;

  @override
  State<_RiderForm> createState() => _RiderFormState();
}

class _RiderFormState extends State<_RiderForm> with TkSending {
  late final Map<String, dynamic>? _r = widget.rider;
  bool get _adding => _r == null;
  late final _name = TextEditingController(text: _str(_r?['name']));
  final _phone = TextEditingController();
  late final _fee = TextEditingController(text: _int(_r?['fee_kobo']) > 0 ? feeTyped(_int(_r?['fee_kobo'])) : '');
  late final _labels = TextEditingController(text: widget.zones.isEmpty ? ((_r?['zones'] as List?) ?? const []).join(', ') : '');
  late final Set<String> _zones = {...((_r?['zones'] as List?) ?? const []).whereType<String>()};
  late bool _leave = _r != null && _r['active'] != true;

  @override
  void initState() {
    super.initState();
    for (final c in [_name, _phone, _fee, _labels]) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    for (final c in [_name, _phone, _fee, _labels]) {
      c.dispose();
    }
    super.dispose();
  }

  /// A saved person's or place's phone (saved objects §6.4): the phone
  /// only, one picker at a time.
  bool _picking = false;
  Future<void> _phoneFromSaved() async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      final v = await pickSavedPhone(context, widget.auth);
      if (v != null && mounted) _phone.text = v;
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  List<String> get _chosen => widget.zones.isNotEmpty ? _zones.toList() : _labels.text.split(',').map((z) => z.trim()).where((z) => z.isNotEmpty).toList();

  Future<void> _save() => sending(() async {
    final name = _name.text.trim().replaceAll(RegExp(r'\s+'), ' ');
    final body = {'name': name, 'zones': _chosen, 'fee_kobo': feeKobo(_fee.text) ?? 0};
    if (_adding) {
      await widget.auth.transport.send('POST', '/v1/riders', body: {...body, 'phone': _phone.text.trim()});
      return '$name added; the link is on its way by SMS';
    }
    await widget.auth.transport.send('PATCH', '/v1/riders/${Uri.encodeComponent(_str(_r!['id']))}', body: {...body, 'active': !_leave});
    return 'Saved';
  });

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final problem = riderProblem(name: _name.text, phone: _phone.text, fee: _fee.text, adding: _adding);
    return TkFormSheet(
      title: _adding ? 'Add a rider' : 'Change ${_r!['name']}',
      fit: true,
      action: busy ? 'Saving…' : (_adding ? 'Add the rider' : 'Save'),
      onAction: busy || problem != null ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      wrong: error,
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'Name', child: TkTextBox(controller: _name, max: 60)),
            if (_adding)
              TkKitField(
                label: 'Mobile number',
                hint: 'They get the link to your deliveries by SMS on this number.',
                child: TkTextBox(
                  controller: _phone,
                  phone: true,
                  hint: '0803 123 4567',
                  end: SavedButton(semantics: 'Pick a saved phone number', picking: _picking, busy: busy, onPressed: _phoneFromSaved),
                ),
              )
            else
              TkFieldNote('Mobile number: ${_r!['phone']}. To use another number, retire ${_r['name']} and add the new one.'),
            if (widget.zones.isEmpty)
              TkKitField(
                label: 'Areas they cover',
                hint: 'Separated by commas. The areas you deliver to, with their fees, are on your order form.',
                child: TkTextBox(controller: _labels, hint: 'Lekki, Ajah'),
              ),
          ],
        ),
        if (widget.zones.isNotEmpty)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(padding: const EdgeInsets.fromLTRB(4, 8, 4, 0), child: Semantics(header: true, child: Text('Areas they cover', style: tkText(size: 15, weight: 500, lineHeight: 1.4, color: t.text)))),
              TkPanel(
                inset: 8,
                children: [
                  for (final z in widget.zones)
                    Semantics(
                      checked: _zones.contains(z['name']),
                      child: TkListRow(
                        title: _str(z['name']),
                        titleLines: 2,
                        leading: const SizedBox.shrink(),
                        status: _int(z['fee_kobo']) > 0 ? '${naira(_int(z['fee_kobo']))} delivery' : 'Free delivery',
                        trailing: TkCheckbox(checked: _zones.contains(z['name']), deep: true),
                        onTap: () => setState(() => _zones.contains(z['name']) ? _zones.remove(z['name']) : _zones.add(_str(z['name']))),
                      ),
                    ),
                ],
              ),
            ],
          ),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Fee per delivery',
              hint: 'What you pay them for each delivery. Leave it empty if you pay them another way.',
              child: TkTextBox(controller: _fee, money: true, prefix: '₦', hint: '1,000'),
            ),
          ],
        ),
        if (!_adding) TkSwitchRow(label: 'On leave', hint: 'Keep them, but offer them nothing', on: _leave, onChanged: (v) => setState(() => _leave = v)),
        if (problem != null && _name.text.isNotEmpty) TkWrong(problem),
      ],
    );
  }
}

// --- pay ---

/// Riders > Pay: the cash riders owe, what each is due, their bank
/// accounts, the weekly payout and paying now.
class RidersPayPage extends StatefulWidget {
  const RidersPayPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<RidersPayPage> createState() => _RidersPayPageState();
}

class _RidersPayPageState extends State<RidersPayPage> {
  List<Map<String, dynamic>>? _owed;
  Map<String, dynamic>? _pay;
  Object? _error;
  bool _busy = false;
  String? _actError;

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    // Each on its own: one that fails leaves the other shown.
    Object? failed;
    await Future.wait([
      () async {
        try {
          final r = (await _auth.transport.send('GET', '/v1/riders/owed') as Map).cast<String, dynamic>();
          if (mounted) setState(() => _owed = _maps(r['owed']));
        } on Object catch (e) {
          failed ??= e;
        }
      }(),
      () async {
        try {
          final r = (await _auth.transport.send('GET', '/v1/riders/pay') as Map).cast<String, dynamic>();
          if (mounted) setState(() => _pay = r);
        } on Object catch (e) {
          failed ??= e;
        }
      }(),
    ]);
    if (mounted) setState(() => _error = failed);
  }

  Future<void> _run(Future<void> Function() f, String done) async {
    setState(() => (_busy = true, _actError = null));
    try {
      await f();
      if (mounted) showTkToast(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) setState(() => _actError = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _payNow(int due) async {
    final yes = await askSure(
      context,
      title: 'Pay your riders now?',
      body: 'You approve it first, in Taskiem’s conversation.',
      ok: 'Pay them',
      cancel: 'Not now',
      icon: 'b-bike',
      sum: ('In all', naira(due)),
    );
    if (!yes) return;
    await _run(() => _auth.transport.send('POST', '/v1/riders/pay', body: const {}), 'Started: approve it in Taskiem’s conversation');
  }

  Future<void> _notPaid(Map<String, dynamic> x) async {
    final yes = await askSure(
      context,
      title: 'Mark ${x['rider']}’s payout as not paid?',
      body: 'Only once your bank shows it did not go: their deliveries are then paid in the next payout, so marking a payment that went through pays them twice.',
      ok: 'Mark not paid',
      cancel: 'Keep it',
      danger: true,
      face: _str(x['rider']),
      icon: 'b-bike',
      sum: ('Payout', naira(_int(x['amount_kobo']))),
    );
    if (!yes) return;
    await _run(
      () => _auth.transport.send('POST', '/v1/riders/payouts/${Uri.encodeComponent(_str(x['payout_id']))}/not-paid', body: const {}),
      'Marked not paid: paid in the next payout',
    );
  }

  /// The green: what the riders are due together, and paying it.
  Widget _top(Map<String, dynamic> p) {
    final lines = _maps(p['lines']);
    final due = lines.fold(0, (n, l) => n + _int(l['net_kobo']));
    final deliveries = lines.fold(0, (n, l) => n + _int(l['deliveries']));
    final ready = _str(p['workflow_id']).isNotEmpty;
    return TkMoneyTop(
      semanticsLabel: 'Riders’ pay',
      label: 'Due to riders now',
      end: '${lines.length} ${lines.length == 1 ? 'rider' : 'riders'}',
      kobo: due,
      sub: '$deliveries ${deliveries == 1 ? 'delivery' : 'deliveries'} · their fees, less cash they owe',
      subLate: ready ? '' : 'weekly pay not set up',
      children: [
        if (!ready)
          TkPineCta(label: 'Set up weekly pay', onTap: _setup)
        else if (due > 0)
          TkPineCta(label: 'Pay riders now', onTap: _busy ? null : () => _payNow(due), words: 'Weekly pay', wordsSemantics: 'Change the weekly pay', onWords: _setup)
        else
          Center(child: TkInWords(label: 'Weekly pay', semantics: 'Change the weekly pay', size: 15.5, room: const EdgeInsets.fromLTRB(16, 18, 20, 3), onTap: _setup)),
      ],
    );
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final p = _pay;
    final owed = _owed;
    final lines = p == null ? const <Map<String, dynamic>>[] : _maps(p['lines']);
    final payouts = p == null ? const <Map<String, dynamic>>[] : _maps(p['payouts']);
    final none = owed == null && p == null;
    return TkPageScreen(
      title: 'Pay riders',
      backLabel: 'Back to Riders',
      onRefresh: _load,
      hero: p != null ? _top(p) : (_error == null ? const TkMoneyTop(label: 'Due to riders now', kobo: null) : null),
      children: [
        if (_off(_error))
          const TkEmpty(mark: 'b-person', ring: true, title: 'Riders need text messages', line: 'Text messages are not set up on this Taskiem yet.')
        else if (_error != null)
          none ? TkNotLoaded('Couldn’t load riders’ pay', why: errorWords(_error!), onTry: _load) : TkErrorBox(errorWords(_error!)),
        if (_actError != null) TkErrorBox(_actError!),
        if (none && _error == null) const TkLoading(rows: 4, label: 'Loading riders’ pay…'),
        // Cash customers paid at the door, owed by the rider.
        if (owed != null && (owed.isNotEmpty || p != null))
          TkSection(
            title: 'Cash they owe you',
            empty: 'No rider owes you cash. A transfer from a rider naming the order counts by itself.',
            children: [
              for (final o in owed)
                TkListRow(
                  title: _str(o['rider']),
                  sub: 'From ${_int(o['deliveries'])} ${_int(o['deliveries']) == 1 ? 'delivery' : 'deliveries'} paid at the door${_str(o['since']).isNotEmpty ? ' since ${whenLabel(_str(o['since']))}' : ''}',
                  subLines: 3,
                  amountKobo: _int(o['owed_kobo']),
                  amountColor: look.orangeInk,
                  alsoTaps: () => _remit(o),
                  foot: TkInWords(label: 'Handed in', semantics: 'Record cash handed in by ${o['rider']}', size: 15, room: const EdgeInsets.fromLTRB(2, 0, 20, 13), onTap: () => _remit(o)),
                ),
            ],
          ),
        if (p != null)
          TkSection(
            title: 'Due to each rider',
            empty: 'Nothing is due: riders’ fees show here once they deliver.',
            children: [
              for (final l in lines)
                () {
                  final bank = _str(l['bank']).isNotEmpty;
                  final n = _int(l['deliveries']);
                  return TkListRow(
                    title: _str(l['rider']),
                    sub: [
                      '$n ${n == 1 ? 'delivery' : 'deliveries'}',
                      if (_int(l['owed_kobo']) > 0) 'less ${naira(_int(l['owed_kobo']))} cash',
                      bank ? _str(l['bank']) : 'no bank account',
                    ].join(' · '),
                    subLines: 3,
                    amountKobo: _int(l['net_kobo']),
                    status: bank ? null : 'Add bank',
                    statusTone: CardTone.warn,
                    onTap: () => _bank(l),
                    semanticsLabel: '${bank ? 'Change bank account' : 'Add bank account'} for ${l['rider']}',
                  );
                }(),
            ],
          ),
        if (payouts.isNotEmpty)
          TkSection(
            title: 'Recent payouts',
            children: [
              for (final x in payouts)
                TkListRow(
                  title: _str(x['rider']),
                  sub: payoutSub(x),
                  subLines: 3,
                  amountKobo: _int(x['amount_kobo']),
                  status: payoutStatus(_str(x['status'])).label,
                  statusTone: switch (payoutStatus(_str(x['status'])).tone) {
                    CardTone.warn => CardTone.warn,
                    CardTone.danger => CardTone.danger,
                    // Paid, or not approved: nothing more to do.
                    _ => CardTone.plain,
                  },
                  semanticsLabel: x['status'] == 'pending' ? 'Mark not paid for ${x['rider']}' : null,
                  onTap: x['status'] != 'pending' || _busy ? null : () => _notPaid(x),
                ),
            ],
          ),
      ],
    );
  }

  Future<void> _remit(Map<String, dynamic> o) async {
    final done = await showTkOpenSheet<bool>(
      context,
      (_) => _Remit(auth: _auth, owed: o),
    );
    if (done == true && mounted) {
      showTkToast(context, 'Recorded');
      await _load();
    }
  }

  Future<void> _bank(Map<String, dynamic> l) async {
    final done = await showTkOpenSheet<bool>(
      context,
      (_) => _Bank(auth: _auth, line: l),
    );
    if (done == true && mounted) {
      showTkToast(context, 'Saved');
      await _load();
    }
  }

  Future<void> _setup() async {
    final done = await showTkOpenSheet<bool>(
      context,
      (_) => _PaySetup(auth: _auth, now: _pay),
    );
    if (done == true && mounted) {
      showTkToast(context, 'Saved: riders are paid weekly after you approve');
      await _load();
    }
  }
}

class _Remit extends StatefulWidget {
  const _Remit({required this.auth, required this.owed});
  final Auth auth;
  final Map<String, dynamic> owed;

  @override
  State<_Remit> createState() => _RemitState();
}

class _RemitState extends State<_Remit> with TkSending {
  late final _amount = TextEditingController(text: feeTyped(_int(widget.owed['owed_kobo'])));

  @override
  void initState() {
    super.initState();
    _amount.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _amount.dispose();
    super.dispose();
  }

  /// One handing-in, counted once however often it is tried.
  final _key = SaveKey();

  Future<void> _save() {
    final body = {'amount_kobo': feeKobo(_amount.text), 'how': 'cash'};
    return sending(() async {
      await widget.auth.transport.send(
        'POST',
        '/v1/riders/${Uri.encodeComponent(_str(widget.owed['rider_id']))}/remit',
        body: body,
        headers: {'Idempotency-Key': _key.of(body)},
      );
      return true;
    });
  }

  @override
  Widget build(BuildContext context) {
    final owed = _int(widget.owed['owed_kobo']);
    final problem = remitProblem(_amount.text, owed);
    return TkFormSheet(
      title: 'Cash from ${widget.owed['rider']}',
      fit: true,
      action: busy ? 'Recording…' : 'Record it',
      onAction: busy || problem != null ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      wrong: error,
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Amount handed in',
              hint: 'They owe ${naira(owed)}. The cash is added to your money log.',
              child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 31),
            ),
          ],
        ),
        if (problem != null) TkWrong(problem),
      ],
    );
  }
}

class _Bank extends StatefulWidget {
  const _Bank({required this.auth, required this.line});
  final Auth auth;
  final Map<String, dynamic> line;

  @override
  State<_Bank> createState() => _BankState();
}

class _BankState extends State<_Bank> with TkSending {
  List<({String code, String name})>? _banks;
  String _code = '';
  final _codeBox = TextEditingController();
  final _number = TextEditingController();

  @override
  void initState() {
    super.initState();
    _codeBox.addListener(() => setState(() {}));
    _number.addListener(() => setState(() {}));
    widget.auth.transport
        .send('GET', '/v1/receive-money/banks')
        .then(
          (r) {
            final list = [
              for (final b in _maps((r as Map)['banks']))
                (
                  code: _str(b['code']).isNotEmpty ? _str(b['code']) : _str(b['bank_code']),
                  name: [_str(b['name']), _str(b['bank_name']), _str(b['code']), _str(b['bank_code'])].firstWhere((x) => x.isNotEmpty, orElse: () => ''),
                ),
            ].where((b) => b.code.isNotEmpty).toList();
            if (mounted) setState(() => _banks = list);
          },
          onError: (Object _) {
            if (mounted) setState(() => _banks = const []);
          },
        );
  }

  @override
  void dispose() {
    _codeBox.dispose();
    _number.dispose();
    super.dispose();
  }

  /// A saved bank account (saved objects §6.4): its bank, and its number
  /// once a passkey shows it; one picker at a time.
  bool _picking = false;
  Future<void> _fromSaved() async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      final a = await pickSavedAccount(context, widget.auth);
      if (a == null || !mounted) return;
      setState(() {
        final banks = _banks ?? const [];
        if (banks.isNotEmpty) {
          final c = bankCodeIn(banks, a);
          if (c.isNotEmpty) _code = c;
        } else if (a.bankCode.isNotEmpty) {
          _codeBox.text = a.bankCode;
        }
        _number.text = a.number;
      });
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  Future<void> _pickBank(List<({String code, String name})> banks) async {
    final v = await pickPayBank(context, [for (final b in banks) ListPayBanksResponseBanksItem(code: b.code, name: b.name)], value: _nameOf(_code), forNumber: false, backLabel: 'Back to the bank account');
    if (v != null && mounted) setState(() => _code = banks.firstWhere((b) => b.name == v).code);
  }

  String? _nameOf(String code) => _banks?.where((b) => b.code == code).map((b) => b.name).firstOrNull;

  Future<void> _save(String code, String number) => sending(() async {
    final body = {'bank_code': code, 'bank_name': _nameOf(code) ?? '', 'account_number': number};
    await withStepUp(
      context,
      '${_str(widget.line['rider'])}’s bank account',
      (proof) => widget.auth.transport.send('PUT', '/v1/riders/${Uri.encodeComponent(_str(widget.line['rider_id']))}/bank', body: {...body, ...proof}),
      auth: widget.auth,
    );
    return true;
  });

  @override
  Widget build(BuildContext context) {
    final banks = _banks;
    final code = banks != null && banks.isNotEmpty ? _code : _codeBox.text.trim();
    final number = _number.text.replaceAll(RegExp(r'\D'), '');
    final problem = bankProblem(code, number);
    return TkFormSheet(
      title: '${_str(widget.line['rider'])}’s bank account',
      fit: true,
      action: busy ? 'Saving…' : 'Save',
      onAction: busy || problem != null ? null : () => _save(code, number),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      wrong: error,
      children: [
        const TkSheetWords('Their payouts go here. You confirm it is you with your authenticator code. Their bank confirms the name before the first payout, and you see it when you approve.'),
        TkFormGroup(
          children: [
            if (banks == null)
              const TkLoading(rows: 1, label: 'Loading the banks…')
            else if (banks.isNotEmpty)
              TkKitField(
                field: false,
                label: 'Bank',
                child: TkPickBox(label: 'Bank', shown: _nameOf(_code) ?? 'Choose their bank', empty: _nameOf(_code) == null, onTap: () => _pickBank(banks)),
              )
            else
              TkKitField(
                label: 'Bank code',
                hint: 'The bank’s code, such as 058 for GTBank.',
                child: TkTextBox(controller: _codeBox, plain: true, max: 6),
              ),
            TkKitField(
              label: 'Account number',
              child: TkTextBox(
                controller: _number,
                digits: 10,
                end: SavedButton(semantics: 'Fill from a saved bank account', picking: _picking, busy: busy || banks == null, onPressed: _fromSaved),
              ),
            ),
          ],
        ),
        if (number.length == 10 && problem != null) TkWrong(problem),
      ],
    );
  }
}

class _PaySetup extends StatefulWidget {
  const _PaySetup({required this.auth, this.now});
  final Auth auth;

  /// Paying riders as it is set now: its pay_day and pay_time, once set.
  final Map<String, dynamic>? now;

  @override
  State<_PaySetup> createState() => _PaySetupState();
}

class _PaySetupState extends State<_PaySetup> with TkSending {
  late int _day = widget.now?['pay_day'] is num ? _int(widget.now!['pay_day']) : 5;
  late final _time = TextEditingController(text: _str(widget.now?['pay_time']).ifEmpty('17:00'));

  @override
  void initState() {
    super.initState();
    _time.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _time.dispose();
    super.dispose();
  }

  Future<void> _save() => sending(() async {
    await widget.auth.transport.send('PUT', '/v1/riders/pay/setup', body: {'pay_day': _day, 'pay_time': _time.text.trim()});
    return true;
  });

  Future<void> _pickDay() async {
    final v = await showTkPick<int>(context, title: 'Day', value: _day, choices: [for (var i = 0; i < 7; i++) (i, _weekdays[i], '')]);
    if (v != null && mounted) setState(() => _day = v);
  }

  @override
  Widget build(BuildContext context) {
    final ok = RegExp(r'^([01]\d|2[0-3]):[0-5]\d$').hasMatch(_time.text.trim());
    return TkFormSheet(
      title: 'Weekly pay',
      fit: true,
      action: busy ? 'Saving…' : 'Save',
      onAction: busy || !ok ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      wrong: error,
      children: [
        const TkSheetWords(
          'Each week, Taskiem adds up each rider’s fees, takes off the cash they owe, and checks their bank account names. You approve the list, then each rider is paid once from your Taskiem wallet.',
        ),
        TkFormGroup(
          children: [
            TkTwoFields(
              TkKitField(field: false, label: 'Day', child: TkPickBox(label: 'Day', shown: _weekdays[_day], onTap: _pickDay)),
              TkKitField(label: 'Time, Lagos', hint: 'As 17:00.', child: TkTextBox(controller: _time, hint: '17:00')),
            ),
          ],
        ),
      ],
    );
  }
}

extension on String {
  String ifEmpty(String other) => isEmpty ? other : this;
}
