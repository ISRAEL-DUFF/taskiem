// Who can pay later (docs/spec/business-links.md §16.11, the third step;
// the drawing of 28 December 2026): a linked business pays as soon as its
// order is accepted, unless the seller lets it pay later, up to a limit or
// with none. The list, from Orders settings; choosing another business; and
// one business's own page, opened from the list and from any of its orders.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../app/this_year.dart';
import '../kit/forms.dart' show TkSwitch, errorWords, nairaKobo, nairaText;
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart' show TkFormGroup, TkListRow, TkSection, TkSkeleton, tkInitials, tkPush;
import '../kit/notice.dart' show showTkToast;
import '../kit/open.dart' show TkInWords, TkOpen;
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkWrong;
import '../kit/open_settings.dart' show TkNotLoaded, TkPickRow, showTkPick;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField;
import '../theme/look.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure;
import 'order_day_card.dart' as day show dayWords;
import 'statement_page.dart' show openStatement;
import 'words.dart' show naira, wordsNow;

const payLaterApi = '/v1/pay-later';

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map>().map((m) => m.cast<String, dynamic>()).toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

/// Those who may pay later, and those who pay as soon as they are accepted.
typedef PayLaterRead = ({List<Map<String, dynamic>> later, List<Map<String, dynamic>> now});

Future<PayLaterRead> readPayLater(Auth auth) async {
  final r = await auth.transport.send('GET', payLaterApi) as Map;
  return (later: _maps(r['later']), now: _maps(r['now']));
}

/// The row on Orders settings: "3 businesses · 1 needs a limit".
String payLaterCount(List<Map<String, dynamic>> later) {
  if (later.isEmpty) return 'Everyone pays now';
  final asks = later.where((g) => g['needs_limit'] == true).length;
  return ['${later.length} ${later.length == 1 ? 'business' : 'businesses'}', if (asks > 0) '$asks ${asks == 1 ? 'needs' : 'need'} a limit'].join(' · ');
}

String _days(int n) => n == 1 ? '1 day' : '$n days';

/// "₦500,000 limit · 30 days", "No limit · 14 days"; what its orders do
/// while neither is chosen.
String payLaterTerms(Map<String, dynamic> g) {
  if (g['needs_limit'] == true) return 'No limit set. Their orders wait for you';
  return [g['limit_kobo'] == null ? 'No limit' : '${naira(_int(g['limit_kobo']))} limit', if (g['terms_days'] != null) _days(_int(g['terms_days']))].join(' · ');
}

/// How often one that pays now orders: "12 orders · last on 21 Dec".
String payNowOrders(Map<String, dynamic> g, DateTime now) {
  final n = _int(g['orders']);
  if (n == 0) return 'No orders yet';
  final at = DateTime.tryParse(_str(g['last_order_at']))?.toUtc().add(const Duration(hours: 1));
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  return ['$n ${n == 1 ? 'order' : 'orders'}', if (at != null) 'last on ${at.day} ${months[at.month - 1]}${at.year == thisYear(now) ? '' : ' ${at.year}'}'].join(' · ');
}

class PayLaterPage extends StatefulWidget {
  const PayLaterPage({super.key, required this.auth, this.backLabel = 'Back to Orders settings'});
  final Auth auth;
  final String backLabel;

  @override
  State<PayLaterPage> createState() => _PayLaterPageState();
}

class _PayLaterPageState extends State<PayLaterPage> {
  PayLaterRead? _read;
  String? _error;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await readPayLater(widget.auth);
      if (mounted) setState(() => (_read = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _open(Map<String, dynamic> g) async {
    await tkPush<void>(context, PayLaterTermsPage(auth: widget.auth, link: _str(g['link']), name: _str(g['name']), backLabel: 'Back to Who can pay later'));
    if (mounted) await _load();
  }

  Future<void> _another() async {
    await tkPush<void>(context, _WhichBusiness(auth: widget.auth, now: _read!.now));
    if (mounted) await _load();
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _row(BuildContext context, Map<String, dynamic> g) {
    final ask = g['needs_limit'] == true;
    final left = g['left_kobo'] as num?;
    final owed = _int(g['owed_kobo']);
    final amount = ask
        ? null
        : left != null
        ? (left.toInt(), 'left')
        : owed > 0
        ? (owed, 'owed')
        : null;
    // Nothing left: its next order waits, or is paid now.
    final amber = ask || left?.toInt() == 0 ? TkLook.of(context).orangeInk : null;
    return TkListRow(
      key: ValueKey('pays later ${_str(g['link'])}'),
      title: _str(g['name']),
      titleLines: 2,
      face: TkFace(tkInitials(_str(g['name'])), size: 46, name: _str(g['name'])),
      sub: payLaterTerms(g),
      subLines: 2,
      subColor: ask ? amber : null,
      amount: amount == null ? null : naira(amount.$1),
      amountSub: amount?.$2,
      amountColor: amber,
      amountSubColor: amber,
      trailing: amount == null ? const TkGoes() : null,
      onTap: () => unawaited(_open(g)),
    );
  }

  Widget _page(BuildContext context) {
    final r = _read;
    final asks = [...?r?.later.where((g) => g['needs_limit'] == true)];
    final rest = [...?r?.later.where((g) => g['needs_limit'] != true)];
    return TkPageScreen(
      title: 'Who can pay later',
      backLabel: widget.backLabel,
      onRefresh: _load,
      children: [
        if (r == null && _error != null) TkNotLoaded('Couldn’t load who can pay later', why: _error!, onTry: _load),
        if (r == null && _error == null) const TkLoading(rows: 3, label: 'Loading who can pay later…'),
        if (r != null && _error != null) TkWrong(_error!),
        if (r != null && r.later.isEmpty)
          TkEmpty(
            mark: 'b-clock',
            ring: true,
            title: 'Everyone pays now',
            line: 'Each business pays as soon as you accept its order. Let one you trust pay later, up to a limit you choose.',
            action: r.now.isEmpty ? null : TkInWords(label: 'Let a business pay later', size: 16, room: const EdgeInsets.all(12), onTap: () => unawaited(_another())),
          ),
        if (r != null && r.later.isNotEmpty) ...[
          const TkQuiet('They get the goods first, then pay. Every other business pays as soon as you accept.'),
          if (asks.isNotEmpty) TkSection(title: 'Need a limit', count: asks.length, children: [for (final g in asks) _row(context, g)]),
          if (rest.isNotEmpty) TkSection(title: 'Can pay later', count: rest.length, children: [for (final g in rest) _row(context, g)]),
          if (r.now.isNotEmpty) ...[
            const SizedBox(height: 10),
            TkListRow(title: 'Let another business pay later', titleLines: 2, accent: true, icon: 'b-plus', onTap: () => unawaited(_another())),
          ],
        ],
      ],
    );
  }
}

/// Which of the businesses that pay now to let pay later.
class _WhichBusiness extends StatelessWidget {
  const _WhichBusiness({required this.auth, required this.now});
  final Auth auth;
  final List<Map<String, dynamic>> now;

  @override
  Widget build(BuildContext context) => TkOpen(
    child: Builder(
      builder: (context) => TkPageScreen(
        title: 'Which business?',
        backLabel: 'Back to Who can pay later',
        children: [
          TkSection(
            title: 'Pay now today',
            children: [
              for (final g in now)
                TkListRow(
                  title: _str(g['name']),
                  titleLines: 2,
                  face: TkFace(tkInitials(_str(g['name'])), size: 46, name: _str(g['name'])),
                  sub: payNowOrders(g, wordsNow()),
                  subLines: 2,
                  trailing: const TkGoes(),
                  onTap: () async {
                    final let = await tkPush<bool>(context, PayLaterTermsPage(auth: auth, link: _str(g['link']), name: _str(g['name']), backLabel: 'Back to Which business?', start: true));
                    // Let: back to the list, with it on.
                    if (let == true && context.mounted) Navigator.of(context).pop();
                  },
                ),
            ],
          ),
        ],
      ),
    ),
  );
}

/// One linked business's orders: whether it can pay later, up to how much
/// and in how many days (saved with Save), when its invoices are raised and
/// its statement.
class PayLaterTermsPage extends StatefulWidget {
  const PayLaterTermsPage({super.key, required this.auth, required this.link, required this.name, this.backLabel = 'Back', this.start = false, this.onChanged, this.onStatement});
  final Auth auth;
  final String link, name, backLabel;

  /// Opened to let it pay later: the switch is on, to be saved with a limit;
  /// saved, the page answers true and goes.
  final bool start;
  final Future<void> Function()? onChanged;
  final void Function(BuildContext context, String link)? onStatement;

  @override
  State<PayLaterTermsPage> createState() => _PayLaterTermsPageState();
}

/// Up to how much: neither chosen, a limit, or any amount.
enum _UpTo { unsaid, limit, none }

class _PayLaterTermsPageState extends State<PayLaterTermsPage> {
  Map<String, dynamic>? _t;
  late bool _on = widget.start;
  _UpTo _upTo = _UpTo.unsaid;
  final _limit = TextEditingController(), _days = TextEditingController();
  bool _busy = false;

  /// Why it was not read, and why what was asked was refused.
  String? _error, _refused;

  String get _api => '/v1/links/${widget.link}/trade';

  @override
  void initState() {
    super.initState();
    for (final c in [_limit, _days]) {
      c.addListener(() => setState(() {}));
    }
    unawaited(_load());
  }

  @override
  void dispose() {
    _limit.dispose();
    _days.dispose();
    super.dispose();
  }

  /// Its terms, into what is on the page.
  void _fill(Map<String, dynamic> r) {
    _on = r['pay_later'] == true || widget.start;
    _limit.text = r['credit_limit_kobo'] == null ? '' : nairaText(_int(r['credit_limit_kobo']));
    _days.text = r['terms_days'] == null ? '' : '${_int(r['terms_days'])}';
    _upTo = r['credit_limit_kobo'] != null
        ? _UpTo.limit
        : r['no_limit'] == true
        ? _UpTo.none
        : _UpTo.unsaid;
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', _api) as Map).cast<String, dynamic>();
      if (!mounted) return;
      setState(() {
        // What is typed and not saved stays through a second read.
        if (_t == null) _fill(r);
        _t = r;
        _error = null;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// Saves [body]; what else is typed on the page and not saved stays,
  /// unless [fill].
  Future<bool> _put(Map<String, Object?> body, {String said = 'Saved', bool fill = false}) async {
    if (_busy) return false;
    setState(() => (_busy = true, _refused = null));
    try {
      final r = (await widget.auth.transport.send('PUT', _api, body: body) as Map).cast<String, dynamic>();
      if (!mounted) return true;
      setState(() {
        _t = r;
        if (fill) _fill(r);
      });
      showTkToast(context, said);
      await widget.onChanged?.call();
      return true;
    } on Object catch (e) {
      if (mounted) setState(() => _refused = errorWords(e));
      return false;
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Turned on, there is a limit to choose and save; turned off where it is
  /// saved, it is asked, and done at once.
  Future<void> _switch(bool on) async {
    if (on || _t?['pay_later'] != true) {
      setState(() => (_on = on, _refused = null));
      return;
    }
    final owed = _int(_t?['owed_kobo']);
    final yes = await askSure(
      context,
      title: 'Stop ${widget.name} paying later?',
      body: '${owed > 0 ? 'They still owe you ${naira(owed)}, due as agreed. ' : ''}From now on they pay as soon as you accept.',
      ok: 'Stop it',
      cancel: 'Keep it',
      danger: true,
      icon: 'b-clock',
    );
    if (!yes || !mounted) return;
    if (await _put({'pay_later': false}, said: 'They pay as soon as you accept') && mounted) setState(() => _on = false);
  }

  Future<void> _save(int? limit, int? days) async {
    FocusManager.instance.primaryFocus?.unfocus();
    final none = _upTo == _UpTo.none;
    final let = _t?['pay_later'] != true;
    final done = await _put({'pay_later': true, 'no_limit': none, 'credit_limit_kobo': none ? null : limit, 'terms_days': days}, said: let ? '${widget.name} can pay later' : 'Saved', fill: true);
    if (done && widget.start && mounted) Navigator.of(context).pop(true);
  }

  /// Its own switch, while it still works: turned off, it cannot be on again.
  Future<void> _ownOff() async {
    final yes = await askSure(
      context,
      title: 'Stop accepting ${widget.name}’s orders by themselves?',
      body: 'It can’t be turned on again here. The switch in Orders settings does it for every business.',
      ok: 'Stop it',
      cancel: 'Keep it',
      icon: 'b-bolt',
    );
    if (yes && mounted) await _put({'auto_accept': false});
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = _t;
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    final typed = _limit.text.trim();
    final limit = typed.isEmpty ? null : (nairaKobo(typed) ?? -1);
    final badLimit = limit != null && limit <= 0;
    final dayText = _days.text.trim();
    final days = dayText.isEmpty ? null : (int.tryParse(dayText) ?? -1);
    final badDays = days != null && (days < 0 || days > 365);
    final chosen = _upTo == _UpTo.none || (_upTo == _UpTo.limit && limit != null && !badLimit);
    final owed = _int(t?['owed_kobo']);
    final at = t?['invoice_at'] == 'accepted' ? 'accepted' : 'delivered';
    const ats = [('delivered', 'Once the delivery is received', ''), ('accepted', 'When I accept an order', '')];
    final own = t?['auto_accept'] == true ? DateTime.tryParse(_str(t?['auto_accept_until'])) : null;
    return TkPageScreen(
      title: '${widget.name}’s orders',
      backLabel: widget.backLabel,
      description: 'Each order’s invoice is raised by itself and becomes their bill on Taskiem.',
      foot: t != null && _on ? TkCta(label: 'Save', onTap: _busy || !chosen || badDays ? null : () => unawaited(_save(limit, days))) : null,
      children: [
        if (t == null && _error != null) TkNotLoaded('Couldn’t load their terms', why: _error!, onTry: _load),
        if (t == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading their terms…'),
        if (t != null) ...[
          if (_refused != null) TkWrong(_refused!),
          TkSection(
            inset: 56,
            children: [
              TkListRow(
                title: 'Can pay later',
                titleLines: 2,
                sub: _on ? 'They get the goods first, then pay' : 'They pay as soon as you accept',
                subLines: 3,
                icon: 'b-clock',
                trailing: TkSwitch(label: 'Can pay later', on: _on, onChanged: _busy ? null : (v) => unawaited(_switch(v))),
                alsoTaps: _busy ? null : () => unawaited(_switch(!_on)),
                merge: false,
              ),
            ],
          ),
          // Opens and closes softly as the switch does, and with the limit.
          AnimatedSize(
            duration: still ? Duration.zero : const Duration(milliseconds: 240),
            curve: Curves.easeOutCubic,
            alignment: Alignment.topCenter,
            child: !_on
                ? const SizedBox(width: double.infinity)
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      TkSection(
                        title: 'Up to how much',
                        inset: 12,
                        children: [
                          TkPickRow(title: 'A limit', sub: 'Past it, an order waits for you, or they pay now', on: _upTo == _UpTo.limit, ring: true, onTap: () => setState(() => _upTo = _UpTo.limit)),
                          if (_upTo == _UpTo.limit)
                            Padding(
                              padding: const EdgeInsets.only(top: 6, bottom: 8),
                              child: TkFormGroup(
                                children: [
                                  TkKitField(
                                    label: 'Limit',
                                    hint: badLimit || limit == null || owed == 0
                                        ? null
                                        : 'They owe ${naira(owed)} now, so ${limit > owed ? '${naira(limit - owed)} is left' : 'nothing is left'}',
                                    error: badLimit ? 'A limit in naira, like 500,000.' : null,
                                    child: TkTextBox(controller: _limit, money: true, prefix: '₦'),
                                  ),
                                ],
                              ),
                            ),
                          TkPickRow(title: 'No limit', sub: 'They can owe you any amount', on: _upTo == _UpTo.none, ring: true, onTap: () => setState(() => _upTo = _UpTo.none)),
                        ],
                      ),
                      if (_upTo == _UpTo.unsaid) const Padding(padding: EdgeInsets.only(top: 14), child: TkQuiet('Choose one of the two to save.')),
                      const SizedBox(height: 26),
                      TkFormGroup(
                        children: [
                          TkKitField(
                            label: 'Days to pay',
                            hint: badDays ? null : 'Counted from the day of each invoice',
                            error: badDays ? 'From 0 to 365 days.' : null,
                            child: TkTextBox(controller: _days, digits: 3, hint: 'Your usual'),
                          ),
                        ],
                      ),
                    ],
                  ),
          ),
          TkSection(
            inset: 56,
            children: [
              if (_on)
                TkListRow(
                  title: 'Raise the invoice',
                  sub: ats.firstWhere((x) => x.$1 == at).$2,
                  subLines: 2,
                  icon: 'b-receipt',
                  trailing: const TkGoes(),
                  onTap: _busy
                      ? null
                      : () async {
                          final pick = await showTkPick<String>(context, title: 'Raise the invoice', value: at, choices: ats);
                          if (pick != null && pick != at && mounted) await _put({'invoice_at': pick});
                        },
                ),
              if (own != null)
                TkListRow(
                  title: 'Accept their orders by themselves',
                  titleLines: 3,
                  sub: 'Until ${day.dayWords(own.toUtc().add(const Duration(hours: 1)).toIso8601String().substring(0, 10))}. Then the switch in Orders settings does it for everyone',
                  subLines: 4,
                  icon: 'b-bolt',
                  trailing: TkSwitch(label: 'Accept their orders by themselves', on: true, onChanged: _busy ? null : (_) => unawaited(_ownOff())),
                  alsoTaps: _busy ? null : () => unawaited(_ownOff()),
                  merge: false,
                ),
              TkListRow(
                title: 'Their statement',
                sub: 'What they bought, paid and owe',
                subLines: 2,
                icon: 'b-file',
                trailing: const TkGoes(),
                onTap: () => (widget.onStatement ?? (c, l) => openStatement(c, widget.auth, l))(context, widget.link),
              ),
            ],
          ),
        ],
      ],
    );
  }
}
