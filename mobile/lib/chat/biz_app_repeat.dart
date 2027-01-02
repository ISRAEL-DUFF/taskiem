// Repeated payments (docs/spec/business-apps.md §14.5; the server's
// api/person_apps_repeat.go): what a person agreed to pay a business app
// again and again from their wallet. The cards of it in the Taskiem chat
// (asked to agree, the day before, paid, not paid, a new price), the yes
// with their PIN, and the pages "Repeated payments". The web's
// BizAppRepeat.tsx says the same.

import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart' show SvgPicture;

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/links.dart' show callPhone, mailTo;
import '../app/passkey.dart' show PasskeyCancelled, passkeyProof;
import '../app/pay_key.dart';
import '../kit/polling.dart' show appInFront;
import '../kit/icon.dart';
import '../kit/modal.dart' show openOrSay;
import '../kit/kit.dart' show TkAppLook, TkErrorBox, TkTextButton;
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/balance.dart' show TkAccount;
import '../kit/open.dart' show TkOpen, tkOpenFigure;
import '../kit/open_money.dart' show TkQuiet;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart';
import '../kit/sheet.dart' show showTkSheet;
import '../kit/slip.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'bill_pay_now.dart' show BillProofSheet;
import 'biz_app_card.dart' show AppCardData, AppHead, AppJson, AppPairs, appSlowSays;
import 'biz_app_inside.dart' show appsInside;
import 'biz_apps.dart';
import 'groups.dart' show askSure;
import 'my_chat.dart' show sayFailure;
import 'payments_page.dart' show openPayment;
import 'pin_pad.dart';
import 'wallet_page.dart' show showAddMoneyTo;
import 'words.dart' show clock, naira;
import 'you_wallet.dart' show YouWalletView;

String _s(Object? v) => v is String ? v : '';
int _n(Object? v) => v is int ? v : 0;
DateTime? _day(Object? v) => DateTime.tryParse(_s(v));
AppJson? _map(Object? v) => v is Map ? v.cast<String, dynamic>() : null;

/// One payment of it.
class AppRepeat {
  AppRepeat(AppJson j)
    : id = _s(j['id']),
      on = _day(j['on']) ?? DateTime(0),
      amountKobo = _n(j['amount_kobo']),
      what = _s(j['for']),
      state = _s(j['state']),
      covers = _day(j['covers']),
      tryUntil = _day(j['try_until']),
      why = _s(j['why']),
      payment = _s(j['payment']),
      canSkip = j['can_skip'] == true,
      canUndo = j['can_undo'] == true;
  final String id, what, state, why;

  /// The person's own payment, for its receipt.
  final String payment;
  final DateTime on;
  final int amountKobo;

  /// The last day it pays for; and until when one that failed is tried.
  final DateTime? covers, tryUntil;
  final bool canSkip, canUndo;

  String get amount => naira(amountKobo);

  /// "15 February".
  String get day => appDay(on);

  /// Why one was not made, in a sentence.
  String reason(String app, int? walletKobo, {bool shop = false}) => switch (why) {
    'no_money' => walletKobo == null ? 'There was too little in ${shop ? 'the business' : 'your'} wallet.' : '${shop ? 'The business' : 'Your'} wallet has ${naira(walletKobo)}.',
    'limit' => 'It is over a daily limit${shop ? '' : ' of yours'}.',
    'no_wallet' => '${shop ? 'The business' : 'Your'} wallet cannot pay now.',
    'not_receiving' => '$app can’t confirm payments right now.',
    _ => 'It could not be made.',
  };
}

/// What a card was sent for ([moment]), about which payment.
class AppRepeatMoment {
  AppRepeatMoment(AppJson j) : moment = _s(j['moment']), payment = _map(j['payment']) == null ? null : AppRepeat(_map(j['payment'])!), walletKobo = j['wallet_kobo'] is int ? j['wallet_kobo'] as int : null;
  final String moment;
  final AppRepeat? payment;

  /// What was in their wallet when it was sent.
  final int? walletKobo;
}

/// A new price the company asks for. [kept]: it took a higher one back, and
/// this is what they pay, as before; [over]: it is not asked for any more.
typedef AppPrice = ({int amountKobo, DateTime from, DateTime before, String why, bool? agreed, bool started, bool kept, bool over});

/// What they agreed to, or are asked to.
class AppAgreement {
  AppAgreement(AppJson j)
    : id = _s(j['id']),
      handle = _s(j['handle']),
      app = _s(j['app']),
      colour = _s(j['colour']),
      what = _s(j['for']),
      to = _s(j['to']),
      asks = j['by'] == 'ask',
      amountKobo = _n(j['amount_kobo']),
      every = _s(j['every']),
      often = _s(j['often']),
      on = _s(j['on']),
      state = _s(j['state']),
      first = _map(j['first']) == null ? null : AppRepeat(_map(j['first'])!),
      now = _map(j['now']) == null ? null : AppRepeat(_map(j['now'])!),
      next = _map(j['next']) == null ? null : AppRepeat(_map(j['next'])!),
      last = _day(j['last']) ?? DateTime(0),
      waiting = j['waiting'] == true,
      slow = j['slow'] == true,
      agreedAt = _day(j['agreed_at']),
      agreedWith = _s(j['agreed_with']),
      paidKobo = _n(j['paid_kobo']),
      paidTimes = _n(j['paid_times']),
      lastPaid = _day(j['last_paid']),
      endedAt = _day(j['ended_at']),
      endedWhy = _s(j['ended_why']),
      shop = j['shop'] == true,
      mayAgree = j['shop'] != true || j['may_agree'] == true,
      price = switch (_map(j['price'])) {
        final AppJson p => (amountKobo: _n(p['amount_kobo']), from: _day(p['from']) ?? DateTime(0), before: _day(p['before']) ?? DateTime(0), why: _s(p['why']), agreed: p['agreed'] is bool ? p['agreed'] as bool : null, started: p['started'] == true, kept: p['kept'] == true, over: p['over'] == true),
        null => null,
      },
      payments = [for (final p in j['payments'] is List ? j['payments'] as List : const []) if (_map(p) case final m?) AppRepeat(m)];
  final String id, handle, app, colour, what, every, often, on, state, agreedWith, endedWhy;

  /// A business's: its owners alone agree, skip and stop.
  final bool shop, mayAgree;

  /// The company's registered name.
  final String to;

  /// The company asks for each payment, and [amountKobo] is the most of one.
  final bool asks, waiting;

  /// Asked, and its system confirms no payment now: they may agree, and the
  /// first payment may take longer.
  final bool slow;
  final int amountKobo, paidKobo, paidTimes;

  /// The day of the last one that was paid.
  final DateTime? lastPaid;
  final AppRepeat? first, now, next;

  /// The next one that will be paid: one skipped is not.
  AppRepeat? get coming => now != null && now!.state != 'skipped' ? now : next;
  final DateTime last;
  final DateTime? agreedAt, endedAt;
  final AppPrice? price;

  /// The latest first; on its own page only.
  final List<AppRepeat> payments;

  String get amount => naira(amountKobo);
  String get upTo => asks ? 'Up to $amount' : amount;

  /// "Every month, on the 15th".
  String get how => on.isEmpty ? often : '$often, $on';

  /// The first payment is only for the days left before the day for all.
  bool get partFirst => !asks && first != null && first!.amountKobo != amountKobo;

  /// "15 December 2027".
  String get lastDay => '${appDay(last)} ${last.year}';

  /// "He who agrees pays today": what is big on the card, and under it.
  (String, String) get figure => asks
      ? (upTo, '$often, until $lastDay')
      : partFirst
      ? ('${first!.amount} today', 'Then $amount ${_inWords()}')
      : (amount, how);

  /// "on the 1st of every month", "every Friday".
  String _inWords() {
    final o = _low(often);
    return on.isEmpty ? o : '$on of $o';
  }

  /// Said before the yes.
  List<(String, String)> facts(DateTime today) => [
    if (first case final f?) if (partFirst) ('Today pays for', '${today.month == (f.covers ?? today).month ? '${today.day}' : appDay(today)} to ${appDay(f.covers ?? today)}') else ('First payment', asks ? '${f.amount} today' : 'Today'),
    if (asks) ('After that', 'What $app asks for'),
    if (next case final n?) ('Next', partFirst || n.amountKobo != amountKobo ? '${n.amount} on ${n.day}' : n.day),
    if (!asks) ('Last', lastDay),
    ('From', shop ? 'Business wallet' : 'Taskiem wallet'),
  ];

  String get promise => asks ? '$app asks for each payment. We refuse more than $amount, or a second one in a $every.' : 'We tell ${shop ? 'the owners' : 'you'} a day before each one. ${shop ? 'An owner' : 'You'} can skip one, or stop at any time.';

  /// Why it ended.
  String get ended => switch (endedWhy) {
    'stopped' => shop ? 'An owner stopped it' : 'You stopped it',
    'removed' => shop ? '$app was removed' : 'You removed $app',
    'new_price' => '${shop ? 'No owner agreed' : 'You did not agree'} to the new price',
    'company' => '$app ended it',
    'closed' => '$app closed its app',
    _ => 'It came to its end',
  };
}

String _low(String s) => s.isEmpty ? s : s[0].toLowerCase() + s.substring(1);

/// "tomorrow", "today" or "on 15 February".
String _soon(DateTime day, DateTime now) {
  final d = DateTime.utc(day.year, day.month, day.day).difference(DateTime.utc(now.year, now.month, now.day)).inDays;
  return d == 0 ? 'today' : d == 1 ? 'tomorrow' : 'on ${appDay(day)}';
}

// --- the yes ---

/// Their yes to [g], or to its new price: with their Taskiem PIN, their
/// fingerprint or a passkey. Null when they left it. What was refused is
/// thrown.
Future<AppAgreement?> agreeToPay(BuildContext context, Auth auth, AppAgreement g, DateTime today) async {
  final api = AppsApi(auth);
  final p = g.price;
  Future<AppAgreement> send(Map<String, dynamic> proof) => p == null ? api.agree(g.id, proof) : api.newPrice(g.id, p.amountKobo, agree: true, proof: proof);
  Set<String> methods;
  try {
    return await send(const {});
  } on ApiError catch (e) {
    if (e.status != 403 || e.body['step_up'] != 'required') rethrow;
    methods = {for (final m in e.body['methods'] is List ? e.body['methods'] as List : const []) if (m is String) m};
    final here = await payKeyHere(auth);
    if (here != null) methods.add('fingerprint');
    if (methods.isEmpty) rethrow;
  }
  final amount = p == null ? g.amount : naira(p.amountKobo);
  final title = p != null
      ? 'Agree to $amount a ${g.every}'
      : g.asks
      ? 'Agree to pay ${g.app} when it asks'
      : 'Agree to pay ${g.app} every ${g.every}';
  final facts = [
    if (p != null) ('Now', g.amount),
    if (p != null) ('From ${appDay(p.from)}', '$amount a ${g.every}'),
    if (p == null && g.first != null) ('Today', g.first!.amount),
    if (p == null) ('Then${g.asks ? '' : ', ${g.on.isEmpty ? _low(g.often) : g.on}'}', g.asks ? '${g.upTo}, ${_low(g.often)}' : '$amount a ${g.every}'),
    ('Until', g.lastDay),
  ];
  for (;;) {
    if (!context.mounted) return null;
    AppAgreement? got;
    Object? refused;
    final head = AgreeHead(to: g.to, facts: facts);
    final finger = methods.contains('fingerprint'), passkey = methods.contains('passkey');
    final outcome = methods.contains('pin')
        ? await askPin(
            context,
            PinAsk(
              line: title,
              head: head,
              tight: true,
              prompt: 'Enter your Taskiem PIN',
              fingerprint: finger,
              passkey: passkey,
              submit: (digits) async {
                try {
                  got = await send({'pin': digits});
                  return const PinOk();
                } on Object catch (e) {
                  if (e is ApiError && e.body['code'] == 'pin_wrong') return PinWrong(e.message);
                  refused = e;
                  return const PinStop();
                }
              },
            ),
          )
        : await showTkSheet<PinOutcome>(context, (_) => TkAppLook(child: TkOpen(child: BillProofSheet(title: title, line: '', head: head, passkey: passkey, fingerprint: finger, does: 'Agree')))) ?? PinOutcome.cancelled;
    if (refused != null) throw refused!;
    switch (outcome) {
      case PinOutcome.done || PinOutcome.cancelled:
        return got;
      case PinOutcome.forgot:
        if (context.mounted) openPinSettings(context, auth);
        return null;
      case PinOutcome.passkey:
        try {
          return await send({'passkey': await passkeyProof(auth, 'money.pay', 'agreement:${g.id}${p == null ? '' : ':price:${p.amountKobo}'}')});
        } on PasskeyCancelled {
          if (!methods.contains('pin')) return null;
        }
      case PinOutcome.fingerprint:
        try {
          return await send({'fingerprint': await agreementFingerprintProof(auth, g.id, priceKobo: p?.amountKobo, prompt: title)});
        } on FingerprintCancelled {
          if (!methods.contains('pin')) return null;
        } on Object catch (e) {
          // It cannot do this one: the PIN or a passkey still may.
          final code = e is ApiError ? e.body['code'] : '';
          if (e is! FingerprintGone && e is! FingerprintUnavailable && code != 'fingerprint_limit' && code != 'no_fingerprint') rethrow;
          methods.remove('fingerprint');
          if (methods.isEmpty) rethrow;
          if (context.mounted) showTkToast(context, switch (e) { FingerprintGone(:final message) || FingerprintUnavailable(:final message) => message, _ => sayFailure(e) }, error: true);
        }
    }
  }
}

/// What the PIN's sheet says of it: whom, how much and until when, and that
/// the rest go without a PIN.
class AgreeHead extends StatelessWidget {
  const AgreeHead({super.key, required this.to, required this.facts});
  final String to;
  final List<(String, String)> facts;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          AppName(to, style: tkText(size: 15, lineHeight: 1.35, color: t.muted)),
          const SizedBox(height: 8),
          AppPairs(facts, short: true),
          const SizedBox(height: 6),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Padding(padding: const EdgeInsets.only(top: 1), child: TkIcon('b-bell', size: 19, stroke: 1.9, color: TkLook.of(context).accent)),
              const SizedBox(width: 10),
              Expanded(child: Text('Later payments go by themselves, without your PIN.', style: tkText(size: 15, lineHeight: 1.38, color: t.text))),
            ],
          ),
        ],
      ),
    );
  }
}

/// Add money: their wallet's own number, from any bank.
Future<void> _addMoney(BuildContext context, Auth auth) async {
  TkAccount? a;
  String? problem;
  if (appsInside(auth)) {
    final m = _map(((await auth.transport.send('GET', '/v1/payments/balance')) as Map?)?['add_money']);
    if (m != null) a = (bank: _s(m['bank_name']), number: _s(m['account_number']), name: _s(m['account_name']));
  } else {
    final w = YouWalletView(await auth.you.api.getYouWallet());
    a = w.account;
    problem = w.accountProblem;
  }
  if (!context.mounted) return;
  if (a == null) return showTkToast(context, problem ?? 'Your account number is on its way. Try again in a minute.');
  await showAddMoneyTo(context, a, then: 'We try the payment again by ourselves.');
}

// --- the cards ---

/// A card of it in the Taskiem chat.
class AppAgreeCard extends StatefulWidget {
  const AppAgreeCard({super.key, required this.auth, required this.card, required this.agreement, required this.now, required this.onChanged});
  final Auth auth;
  final AppCardData card;
  final AppAgreement agreement;
  final DateTime Function() now;
  final Future<void> Function() onChanged;

  @override
  State<AppAgreeCard> createState() => _AppAgreeCardState();
}

class _AppAgreeCardState extends State<AppAgreeCard> {
  AppAgreement get g => widget.agreement;
  AppCardData get c => widget.card;
  late final _api = AppsApi(widget.auth);
  bool _busy = false;

  /// When one held off was tried again.
  DateTime? _triedAt;
  Timer? _look;
  int _looks = 0;
  AppLifecycleListener? _life;
  bool _front = true;

  @override
  void initState() {
    super.initState();
    _watch();
  }

  @override
  void didUpdateWidget(AppAgreeCard old) {
    super.didUpdateWidget(old);
    _watch();
  }

  @override
  void dispose() {
    _look?.cancel();
    _life?.dispose();
    super.dispose();
  }

  /// It waits for a yes, which may be given elsewhere: by another owner, or
  /// on another phone.
  bool get _toAnswer =>
      c.view == 'agree' && g.state == 'asked' || c.repeat?.moment == 'price' && g.state == 'agreed' && g.price != null && !g.price!.over && g.price!.agreed == null;

  /// A payment on its way is looked at again until it is there, while it is
  /// seen; what waits for a yes, once when the app comes back to the front.
  void _watch() {
    if (c.moving || _toAnswer) {
      _life ??= AppLifecycleListener(
        onStateChange: (s) {
          final back = !_front && s == AppLifecycleState.resumed;
          _front = s == AppLifecycleState.resumed;
          if (back && mounted && (c.moving || _toAnswer)) unawaited(widget.onChanged());
        },
      );
    }
    if (!c.moving || _look != null) return;
    _look = Timer(Duration(seconds: _looks++ < 10 ? 4 : 30), () async {
      // Another page over it, or another app: not seen now.
      if (!mounted) return;
      if (appInFront() && ModalRoute.of(context)?.isCurrent != false) await widget.onChanged();
      _look = null;
      if (mounted) _watch();
    });
  }

  Future<void> _do(Future<Object?> Function() what) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await what();
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
    // Done or refused, the card is what the server says it is now.
    await widget.onChanged();
    if (mounted) setState(() => _busy = false);
  }

  /// Asks the owners to agree, pressed once.
  bool _wasAsked = false;
  Future<Object?> _ask() async {
    await _api.askOwnerToAgree(g.id);
    _wasAsked = true;
    return null;
  }

  VoidCallback? _tap(Future<Object?> Function() what) => _busy ? null : () => unawaited(_do(what));
  TkSlipAnswer _plan({bool quiet = false}) => slipAnswer('See the plan', _busy ? null : () => unawaited(tkPush<void>(context, AgreementPage(auth: widget.auth, id: g.id, name: g.app, now: widget.now)).then((_) => widget.onChanged())), said: 'See your plan with ${g.app}', quiet: quiet);
  Color get _warn => TkPaperLook.of(context).warn;
  Widget _line(String words) => Padding(padding: const EdgeInsets.only(top: 9), child: TkSlipSmall(words, size: 14.5));
  Widget _pairs(List<(String, String)> pairs) => Padding(padding: const EdgeInsets.only(top: 9), child: AppPairs(pairs, short: true));
  Widget _says(String icon, Color ink, String bold, String rest) => Padding(
    padding: const EdgeInsets.only(top: 9),
    child: TkSlipSays(icon, '$bold $rest', iconInk: ink, bold: true, size: 15),
  );

  List<Widget> _figure(String big, String under) => [
    Padding(
      padding: const EdgeInsets.only(top: 9),
      child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(big, maxLines: 1, style: tkText(size: 26, weight: 680, lineHeight: 1.25, letterSpacing: -0.6, color: TkTheme.tokens(context).text))),
    ),
    TkSlipSmall(under, size: 14.5),
  ];

  Widget _head(String line, {Widget? end}) => AppHead(name: g.app, colour: c.colour, big: true, lines: [line], end: end);
  static Widget _stamp(String words, TkStampTone tone) => TkStamp(words, tone: tone, small: true);

  /// From Taskiem itself, not from the company.
  Widget _ours() {
    final t = TkTheme.tokens(context);
    return Row(
      children: [
        ExcludeSemantics(child: ClipOval(child: SvgPicture.asset('assets/brand/mark.svg', width: 26, height: 26))),
        const SizedBox(width: 9),
        Expanded(child: Text('Taskiem', style: tkText(size: 14.5, weight: 650, lineHeight: 1.3, color: t.text))),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final (children, foot) = c.view == 'agree' ? _asked() : _became(c.repeat!);
    return TkSlipFrame(
      width: 324,
      label: '${g.app}, ${g.what}',
      child: TkSlipGrow(
        child: TkSlip(
          under: foot.isEmpty ? null : TkSlipAnswers(foot, named: g.app),
          child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: children),
        ),
      ),
    );
  }

  (List<Widget>, List<TkSlipAnswer>) _asked() {
    final (big, under) = g.figure;
    final top = _figure(big, under);
    switch (g.state) {
      case 'asked':
        return (
          [_head(g.what), ...top, _pairs(g.facts(widget.now())), _line(g.promise), if (g.slow) ...appSlowSays(context, g.app), if (_wasAsked) Semantics(liveRegion: true, child: _line('The owner has been asked'))],
          [
            slipAnswer('Not now', _tap(() => _api.dontAgree(g.id)), quiet: true, said: 'Not now: ${g.what}, ${g.app}'),
            if (!g.mayAgree) ...[if (!_wasAsked) slipAnswer(_busy ? 'Asking…' : 'Ask the owner', _tap(_ask), said: 'Ask the owner to agree to pay ${g.app}')] else slipAnswer('Agree', _tap(() => agreeToPay(context, widget.auth, g, widget.now())), said: 'Agree to pay ${g.app}'),
          ],
        );
      case 'held':
        return (
          [_head(g.what), ...top, _says('b-clock', _warn, '${g.app} isn’t receiving payments right now.', g.shop ? 'Nothing has been paid.' : 'You have not been charged.'), if (_triedAt case final at?) _line('Still not receiving payments at ${clock(at)}.')],
          [
            slipAnswer('Try again', _tap(() async {
              _triedAt = widget.now();
              return null;
            }), said: 'Try again: ${g.app}'),
          ],
        );
      case 'agreed':
        final f = g.first;
        final paid = f?.state == 'paid';
        return (
          [
            _head(g.what, end: _stamp('Agreed', TkStampTone.good)),
            ...top,
            _pairs([
              if (f != null) ('Today', switch (f.state) { 'paid' => '${f.amount} paid', 'paying' => '${f.amount}, on its way', 'skipped' || 'missed' || 'cancelled' => 'Not paid', 'unpaid' => 'Not paid yet', _ => f.amount }),
              if (g.next case final n?) ('Next', n.day),
              ('Until', g.lastDay),
            ]),
            if (f != null && f.state == 'unpaid') _line('${f.reason(g.app, null, shop: g.shop)} Nothing was taken.${f.tryUntil == null ? '' : ' We try again until ${appDay(f.tryUntil!)}.'}'),
          ],
          [if (paid && f!.payment.isNotEmpty) _receipt(f), _plan()],
        );
      case 'ended':
        return ([_head(g.what), ...top, _line('${g.ended}. Nothing more is taken.')], [_plan()]);
    }
    return (
      [
        _head(g.what),
        ...top,
        _line(switch (g.state) {
          'declined' => '${g.shop ? 'Not now was said to this.' : 'You said not now.'} Nothing was paid.',
          'cancelled' => '${g.app} is not asking for this any more. Nothing was paid.',
          _ => 'The time to agree to this is over. Ask again if you still want it.',
        }),
      ],
      const [],
    );
  }

  TkSlipAnswer _receipt(AppRepeat d) => slipAnswer('Receipt', _busy ? null : () => unawaited(openPayment(context, g.shop ? widget.auth : widget.auth.you, d.payment)), quiet: true, said: 'Receipt for ${d.amount}');
  TkSlipAnswer _skip(AppRepeat d) => slipAnswer('Skip this one', _tap(() => _api.skip(d.id, true)), quiet: true, said: 'Skip ${d.day}, ${g.app}');
  List<(String, String)> get _next => [if (g.next case final n?) if (g.state == 'agreed') ('Next', '${n.amount} on ${n.day}')];

  (List<Widget>, List<TkSlipAnswer>) _became(AppRepeatMoment r) {
    final d = r.payment, p = g.price;
    if (r.moment == 'price' && p != null) return _priced(p);
    if (r.moment == 'ended' && g.endedWhy == 'company') return _theyEnded();
    if (r.moment == 'ended' || d == null) return ([_head(g.what), _line('${g.shop ? 'These' : 'Your'} payments have ended. ${g.ended}. Nothing more is taken.')], [_plan()]);
    final of = r.moment == 'notice' ? d.what : g.what;
    switch (d.state) {
      case 'told' || 'planned' when g.state == 'agreed':
        final has = r.walletKobo;
        final short = has != null && has < d.amountKobo;
        return (
          [
            _ours(),
            ..._figure(d.amount, 'To ${g.app} ${_soon(d.on, widget.now())}, for ${g.shop ? 'the' : 'your'} ${_low(of)}'),
            if (has != null) _pairs([(g.shop ? 'The business wallet has' : 'Your wallet has', naira(has)), if (!short) ('After this', naira(has - d.amountKobo))]),
            if (short) _says('b-alert', _warn, '${g.shop ? 'It needs' : 'You need'} ${naira(d.amountKobo - has)} more', 'in ${g.shop ? 'the business' : 'your'} wallet by then.'),
            if (g.waiting) _says('b-clock', _warn, '${g.app} can’t confirm payments right now.', 'This waits until it can.'),
          ],
          [if (d.canSkip && g.mayAgree) _skip(d), short ? _add() : _plan()],
        );
      case 'paying':
        return ([_head(g.what, end: _stamp('On its way', TkStampTone.warn)), ..._figure(d.amount, '${d.what}, to ${appDay(d.covers ?? d.on)}')], [_plan()]);
      case 'paid':
        return (
          [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [Expanded(child: TkSlipSmall(g.app, size: 14.5)), const SizedBox(width: 10), _stamp('Paid', TkStampTone.good)],
            ),
            ..._figure(d.amount, '${d.what}, to ${appDay(d.covers ?? d.on)}'),
            if (g.next case final n? when g.state == 'agreed') _pairs([('Next', n.day)]),
          ],
          [if (d.payment.isNotEmpty) _receipt(d), _plan()],
        );
      case 'skipped':
        return (
          [_head(g.what), _says('b-check', TkPaperLook.of(context).good, g.shop ? '${d.day} was skipped.' : 'You skipped ${d.day}.', 'Nothing will be taken. We have told ${g.app}.'), if (_next.isNotEmpty) _pairs(_next)],
          [if (d.canUndo && g.mayAgree) slipAnswer('Undo', _tap(() => _api.skip(d.id, false)), quiet: true, said: 'Undo skipping ${d.day}, ${g.app}'), _plan()],
        );
      case 'unpaid':
        return (
          [
            _head(g.what),
            _says('b-clock', _warn, '${d.amount} was not paid.', '${d.reason(g.app, r.walletKobo, shop: g.shop)} Nothing was taken.'),
            if (d.tryUntil case final u?) _line('We try again until ${appDay(u)}, then tell you and ${g.app}.'),
          ],
          [if (d.canSkip && g.mayAgree) _skip(d), d.why == 'no_money' || d.why.isEmpty ? _add() : _plan()],
        );
      case 'missed':
        return ([_head(g.what), _says('b-alert', _warn, '${d.amount} was not paid,', 'and we stopped trying. Nothing was taken. We have told ${g.app}.'), if (_next.isNotEmpty) _pairs(_next)], [_plan()]);
    }
    return ([_head(g.what), _line('${d.amount} for ${d.day} will not be taken.')], [_plan()]);
  }

  /// The company ended it: what was paid, and whom to ask why.
  (List<Widget>, List<TkSlipAnswer>) _theyEnded() {
    final h = c.help, last = g.lastPaid;
    final call = h.phone.isNotEmpty
        ? () => unawaited(openOrSay(context, () => callPhone(h.phone), 'The phone could not be opened. Their number is ${h.phone}.'))
        : () => unawaited(openOrSay(context, () => mailTo(h.email), 'Your email could not be opened. Their address is ${h.email}.'));
    final talks = h.phone.isNotEmpty || h.email.isNotEmpty;
    return (
      [
        _head(g.what),
        _says('b-alert', TkTheme.tokens(context).muted, '${g.app} ended ${g.shop ? 'the' : 'your'} ${g.every}ly payments.', 'Nothing more will be taken from ${g.shop ? 'the business' : 'your'} wallet.'),
        if (g.paidTimes > 0) _pairs([(g.shop ? 'Paid' : 'You paid', '${g.paidTimes == 1 ? 'Once' : '${g.paidTimes} times'}, ${naira(g.paidKobo)}'), if (last != null) ('Last one', appDay(last))]),
        _line('Your plan at ${g.app} may end too. Ask them.'),
      ],
      [
        slipAnswer('See payments', _busy ? null : () => unawaited(tkPush<void>(context, AgreementPage(auth: widget.auth, id: g.id, name: g.app, now: widget.now))), quiet: talks, said: 'See payments to ${g.app}'),
        if (talks) slipAnswer('Talk to ${g.app}', call),
      ],
    );
  }

  TkSlipAnswer _add() => slipAnswer('Add money', _tap(() async {
    await _addMoney(context, widget.auth);
    return null;
  }), said: 'Add money to ${g.shop ? 'the business' : 'your'} wallet');

  (List<Widget>, List<TkSlipAnswer>) _priced(AppPrice p) {
    final n = naira(p.amountKobo), less = p.amountKobo <= g.amountKobo;
    final waits = !less && !p.over && p.agreed == null && g.state == 'agreed', open = waits && g.mayAgree;
    // To one who cannot answer, said as what will be.
    final you = g.shop ? 'The business pays' : 'You pay', your = g.shop ? 'the' : 'your', yours = g.shop ? 'These' : 'Your';
    if (p.kept) {
      return (
        [_head('The old price stays'), ..._figure('${g.asks ? 'Up to ' : ''}$n a ${g.every}', 'The new price is off.'), _line(p.over ? '$you ${g.amount} now.' : '$you what ${g.shop ? 'it' : 'you'} paid before. There is nothing to do.')],
        [_plan()],
      );
    }
    // Once it started, both are the same.
    final was = p.over || p.amountKobo == g.amountKobo ? '' : ' $you ${g.amount} now.';
    return (
      [
        _head('New price'),
        ..._figure('${g.asks ? 'Up to ' : ''}$n a ${g.every}', 'From ${appDay(p.from)}.$was'),
        if (p.why.isNotEmpty) _pairs([('${g.app} says', p.why)]),
        _line(
          open
              ? 'Nothing changes unless you agree. If you don’t, $your payments end after ${appDay(p.before)}.'
              : waits
              ? 'An owner answers this. If nobody agrees, the payments end after ${appDay(p.before)}.'
              : p.started
              ? 'This is what ${g.shop ? 'the business pays' : 'you pay'} now.'
              : p.over
              ? 'This price is off. $you ${g.amount}.'
              : less
              ? '$you less, so there is nothing to agree to.'
              : p.agreed == true
              ? '${g.shop ? 'An owner' : 'You'} agreed to this.'
              : g.state == 'ended'
              ? '$yours payments have ended. Nothing more is taken.'
              : '${g.shop ? 'No owner agreed.' : 'You did not agree.'} $yours payments end after ${appDay(p.before)}.',
        ),
      ],
      [
        if (open) slipAnswer('Don’t agree', _tap(() => _api.newPrice(g.id, p.amountKobo, agree: false)), quiet: true, said: 'Don’t agree to $n, ${g.app}'),
        if (open || !p.over && p.agreed == false && g.state == 'agreed' && g.mayAgree) slipAnswer('Agree to $n', _tap(() => agreeToPay(context, widget.auth, g, widget.now()))) else _plan(),
      ],
    );
  }
}

// --- the pages ---

/// Repeated payments: what they agreed to, and what has ended.
class AgreementsPage extends StatefulWidget {
  const AgreementsPage({super.key, required this.auth, this.now = DateTime.now});
  final Auth auth;
  final DateTime Function() now;

  @override
  State<AgreementsPage> createState() => _AgreementsPageState();
}

class _AgreementsPageState extends State<AgreementsPage> {
  List<AppAgreement>? _all;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final got = await AppsApi(widget.auth).agreements();
      if (mounted) setState(() => (_all = got, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _row(AppAgreement g) {
    final now = widget.now(), on = g.coming?.on;
    final over = g.state == 'ended';
    final more = over ? '' : g.waiting ? 'Waiting: slow to confirm' : g.now?.state == 'unpaid' ? 'Not paid yet: we are trying again' : g.price != null && g.price!.agreed == null && g.price!.amountKobo > g.amountKobo ? 'New price: needs your answer' : '';
    return TkListRow(
      title: g.app,
      titleLines: 2,
      sub: over ? '${g.ended}${g.endedAt == null ? '' : ' on ${appDay(g.endedAt!.toLocal())}'}' : [g.often, if (on != null) _soon(on, now).replaceFirst('on ', '')].join(' · '),
      subLines: 2,
      under: more.isEmpty && (over || !g.asks) ? null : Text(more.isNotEmpty ? more : 'It asks for each payment', style: tkText(size: 14, lineHeight: 1.35, color: more.isNotEmpty ? TkLook.of(context).orangeInk : TkTheme.tokens(context).muted)),
      underGap: 1,
      amount: g.upTo,
      leading: AppMark(name: g.app, colour: g.colour, size: 40),
      chevron: false,
      onTap: () async {
        await tkPush<void>(context, AgreementPage(auth: widget.auth, id: g.id, name: g.app, now: widget.now));
        unawaited(_load());
      },
    );
  }

  Widget _page(BuildContext context) {
    final all = _all;
    final on = [for (final g in all ?? const <AppAgreement>[]) if (g.state != 'ended') g], over = [for (final g in all ?? const <AppAgreement>[]) if (g.state == 'ended') g];
    return TkPageScreen(
      title: 'Repeated payments',
      backLabel: 'Back',
      onRefresh: _load,
      children: [
        if (_error != null) all == null ? TkNotLoaded('Couldn’t load your repeated payments', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (all == null && _error == null) const TkLoading(label: 'Loading…'),
        if (all != null && all.isEmpty) TkEmpty(mark: 'b-calendar', ring: true, title: 'No repeated payments', line: appsInside(widget.auth) ? 'When an owner agrees to pay an app every month, it shows here, and here they stop it.' : 'When you agree to pay an app every month, it shows here, and here you stop it.'),
        if (on.isNotEmpty) ...[
          TkQuiet(appsInside(widget.auth) ? 'What an owner agreed to, paid from the business wallet' : 'What you agreed to, paid from your wallet'),
          TkSection(inset: 66, children: [for (final g in on) _row(g)]),
        ],
        if (over.isNotEmpty) TkSection(title: 'Ended', inset: 66, children: [for (final g in over) _row(g)]),
      ],
    );
  }
}

/// One of them: how it stands, each payment, and the way out.
class AgreementPage extends StatefulWidget {
  const AgreementPage({super.key, required this.auth, required this.id, required this.name, this.now = DateTime.now});
  final Auth auth;
  final String id, name;
  final DateTime Function() now;

  @override
  State<AgreementPage> createState() => _AgreementPageState();
}

class _AgreementPageState extends State<AgreementPage> {
  late final _api = AppsApi(widget.auth);
  AppAgreement? _g;
  String? _error;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final got = await _api.agreement(widget.id);
      if (mounted) setState(() => (_g = got, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _do(Future<AppAgreement?> Function() what) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await what();
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
    try {
      // Done or refused, as it stands now: read whole again.
      await _load();
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _stop(AppAgreement g) async {
    final yes = await askSure(context, title: 'Stop paying ${g.app}?', body: 'Nothing more is taken from ${g.shop ? 'the business' : 'your'} wallet. Your plan at ${g.app} may end too. Ask them.', ok: 'Stop these payments', cancel: 'Keep them', danger: true, face: g.app);
    if (yes && mounted) await _do(() => _api.stopAgreement(g.id));
  }

  static String _stands(AppRepeat d, String app, bool shop) => switch (d.state) {
    'paid' => 'Receipt',
    'paying' => 'On its way',
    'skipped' => shop ? 'Skipped' : 'You skipped it',
    'missed' => 'Not paid: ${_low(d.reason(app, null, shop: shop))}',
    'unpaid' => 'Not paid yet: ${_low(d.reason(app, null, shop: shop))}${d.tryUntil == null ? '' : ' We try until ${appDay(d.tryUntil!)}.'}',
    'cancelled' => 'Not taken',
    _ => 'To come',
  };

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final g = _g, t = TkTheme.tokens(context);
    return TkPageScreen(
      title: widget.name.isEmpty ? g?.app ?? '' : widget.name,
      backLabel: 'Back',
      onRefresh: _load,
      children: [
        if (_error != null) g == null ? TkNotLoaded('Couldn’t open this', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (g == null && _error == null) const TkLoading(label: 'Loading…'),
        if (g != null) ..._body(context, g, t),
      ],
    );
  }

  List<Widget> _body(BuildContext context, AppAgreement g, TkTokens t) {
    final on = g.state == 'agreed', now = widget.now();
    final coming = g.coming;
    final skip = [g.now, g.next].whereType<AppRepeat>().where((d) => d.canSkip).firstOrNull;
    final undo = g.now != null && g.now!.canUndo ? g.now : null;
    final p = g.price;
    final answer = on && p != null && p.agreed != true && p.amountKobo > g.amountKobo;
    String cap(String s) => s[0].toUpperCase() + s.substring(1);
    return [
      Padding(
        padding: const EdgeInsets.fromLTRB(4, 0, 4, 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                AppMark(name: g.app, colour: g.colour, size: 48),
                const SizedBox(width: 13),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      AppName(g.to, style: tkText(size: 16.5, weight: 600, lineHeight: 1.3, color: t.text)),
                      Text(g.what, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                    ],
                  ),
                ),
              ],
            ),
            const SizedBox(height: 16),
            FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(g.upTo, maxLines: 1, style: tkOpenFigure(size: 30, color: t.text))),
            Text(g.how, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
            const SizedBox(height: 10),
            AppPairs([
              if (on && coming != null) ('Next', switch (_soon(coming.on, now)) { 'today' || 'tomorrow' => '${cap(_soon(coming.on, now))}, ${coming.day}', _ => coming.day }),
              (g.asks ? 'Until' : 'Last', g.lastDay),
              if (g.agreedAt case final at?) ('Agreed', '${appDay(at.toLocal())}, with ${g.shop ? 'a' : 'your'} ${g.agreedWith == 'pin' || g.agreedWith.isEmpty ? 'PIN' : g.agreedWith}'),
              ('Paid so far', naira(g.paidKobo)),
              if (!on && g.endedAt != null) ('Ended', appDay(g.endedAt!.toLocal())),
            ]),
          ],
        ),
      ),
      if (g.state == 'ended') TkQuiet('${g.ended}. Nothing more is taken.'),
      if (on && g.waiting) TkQuiet('${g.app} can’t confirm payments right now. These wait until it can.'),
      if (on && g.asks) TkQuiet(g.promise),
      if (on && p != null)
        TkQuiet(
          '${naira(p.amountKobo)} a ${g.every} from ${appDay(p.from)}.${p.why.isEmpty ? '' : ' ${g.app} says: ${p.why}.'}${answer ? p.agreed == null ? ' If ${g.shop ? 'no owner agrees' : 'you don’t agree'}, ${g.shop ? 'the' : 'your'} payments end after ${appDay(p.before)}.' : ' ${g.shop ? 'No owner agreed' : 'You did not agree'}, so ${g.shop ? 'the' : 'your'} payments end after ${appDay(p.before)}.' : ''}',
        ),
      if (answer && g.mayAgree) TkTextButton(label: 'Agree to ${naira(p.amountKobo)}', onTap: _busy ? null : () => unawaited(_do(() => agreeToPay(context, widget.auth, g, now)))),
      TkSection(
        title: 'Payments',
        inset: 56,
        children: [
          if (g.payments.every((d) => d.state == 'planned')) const TkListRow(title: 'None yet', icon: 'b-clock', chevron: false),
          for (final d in g.payments)
            if (d.state != 'planned')
              TkListRow(
                title: d.day,
                sub: _stands(d, g.app, g.shop),
                subLines: 3,
                icon: switch (d.state) { 'paid' => 'b-check', 'missed' || 'unpaid' => 'b-alert', 'skipped' || 'cancelled' => 'b-x', _ => 'b-clock' },
                amount: d.amount,
                chevron: false,
                onTap: d.payment.isEmpty ? null : () => unawaited(openPayment(context, g.shop ? widget.auth : widget.auth.you, d.payment)),
              ),
        ],
      ),
      if (on && !g.mayAgree) const TkQuiet('An owner of the business can skip one or stop these payments.'),
      if (on && g.mayAgree) ...[
        const SizedBox(height: 8),
        if (undo != null)
          TkTextButton(label: 'Pay ${undo.day} after all', onTap: _busy ? null : () => unawaited(_do(() => _api.skip(undo.id, false))))
        else if (skip != null)
          TkTextButton(label: 'Skip ${skip.day}', onTap: _busy ? null : () => unawaited(_do(() => _api.skip(skip.id, true)))),
        TkTextButton(label: 'Stop these payments', danger: true, onTap: _busy ? null : () => unawaited(_stop(g))),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16),
          child: Text('Your plan at ${g.app} may end too. Ask them.', textAlign: TextAlign.center, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
        ),
      ],
    ];
  }
}
