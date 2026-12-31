// Two businesses that trade without being connected (docs/spec/
// business-links.md §16.12; the drawing of 28 December 2026): what a
// business new to us is known by, the slip at the start of its chat, asking
// to connect and answering, and blocking it. Special prices, offers, paying
// later and statements need a connection; an order at the shop's prices,
// paid once accepted, does not.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show BusinessLink;
import '../api/transport.dart' show Transport;
import '../kit/forms.dart' show errorWords;
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart' show TkListRow, tkInitials;
import '../kit/motion.dart' show tkStill;
import '../kit/notice.dart' show showTkToast;
import '../kit/open.dart' show TkInWords;
import '../kit/slip.dart';
import '../theme/theme.dart';
import 'groups.dart' show askSure;
import 'words.dart' show dayWords, naira;

/// How two that trade without a connection stand, in the head of the chat.
const notConnected = 'Not connected';

/// What a shop that takes no orders of ours now says, closed, paused or
/// blocked alike (which it is, is never said).
const notTaking = 'They are not taking orders right now';

const _months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

List<String> _words(Object? v) => [for (final x in v as List? ?? const []) '$x'];

/// `GET /v1/links/{id}/about`: what the other side of a link is known by,
/// the first order between us, and what blocking it does to the open ones.
class LinkFacts {
  LinkFacts(Map<String, dynamic> j)
    : business = j['business'] as String? ?? '',
      name = j['name'] as String? ?? '',
      category = j['category'] as String? ?? '',
      area = j['area'] as String? ?? '',
      since = DateTime.tryParse('${j['since']}'),
      connected = j['connected'] != false,
      connect = j['connect'] as String? ?? '',
      first = (j['first'] as Map?)?['reference'] as String? ?? '',
      firstAt = DateTime.tryParse('${(j['first'] as Map?)?['at']}'),
      bought = (j['first'] as Map?)?['bought'] == true,
      declined = _words((j['block'] as Map?)?['declined']),
      cancelled = _words((j['block'] as Map?)?['cancelled']),
      ours = _words((j['block'] as Map?)?['ours']),
      refundKobo = ((j['block'] as Map?)?['refund_kobo'] as num?)?.toInt() ?? 0;

  final String business, name, category, area;
  final DateTime? since, firstAt;
  final bool connected;

  /// How an ask to connect stands: 'requested', 'asked_us', or ''.
  final String connect;

  /// The first order between us (its reference), '' with none yet.
  final String first;

  /// It was ours from them; else theirs from us.
  final bool bought;

  /// Blocked now: theirs declined, theirs cancelled (with what goes back
  /// to them), ours called off, by their references.
  final List<String> declined, cancelled, ours;
  final int refundKobo;

  static Future<LinkFacts> read(Transport t, String link) async =>
      LinkFacts(((await t.send('GET', '/v1/links/${Uri.encodeComponent(link)}/about')) as Map).cast<String, dynamic>());

  /// "Restaurant · Surulere, Lagos"
  String get what => [category, area].where((x) => x.isNotEmpty).join(' · ');

  /// "On Taskiem since March 2026"
  String get sinceWords => since == null ? '' : 'On Taskiem since ${_months[since!.toLocal().month - 1]} ${since!.toLocal().year}';

  /// Both on one line, as a row's second line has them.
  String get line => [what, if (sinceWords.isNotEmpty) what.isEmpty ? sinceWords : 'on${sinceWords.substring(2)}'].where((x) => x.isNotEmpty).join(' · ');

  /// "first ordered today", "first ordered on 21 Dec"
  String firstWords(DateTime now) {
    if (firstAt == null) return '';
    final d = dayWords(firstAt!, now);
    return switch (d) { 'Today' || 'Yesterday' || 'Tomorrow' => 'first ordered ${d.toLowerCase()}', _ => 'first ordered on $d' };
  }

  static String _are(List<String> refs, {String own = ''}) => switch (refs.length) {
    1 => '${own.isEmpty ? 'Order' : 'Your order'} ${refs[0]} is',
    2 => '${own.isEmpty ? 'Orders' : 'Your orders'} ${refs[0]} and ${refs[1]} are',
    final n => own.isEmpty ? '$n orders are' : '$n of your orders are',
  };

  /// What blocking it does, before it is done.
  String get blockWords => [
    'They can’t order from you or message you, and they are not told.',
    if (declined.isNotEmpty) '${_are(declined)} declined.',
    if (cancelled.isNotEmpty) '${_are(cancelled)} cancelled${refundKobo > 0 ? ' and ${naira(refundKobo)} goes back to them' : ''}.',
    if (ours.isNotEmpty) '${_are(ours, own: 'your')} called off.',
  ].join(' ');
}

/// Asks to connect with a business, after a word on what it means: null
/// unless asked, else the ask as our side has it (Withdraw takes it back).
/// [buying]: we buy from them (else they buy from us).
Future<({BusinessLink? link})?> askToConnect(BuildContext context, Transport t, {required String business, required String name, required bool buying}) async {
  final yes = await askSure(
    context,
    title: 'Connect with $name?',
    body: buying
        ? 'They are asked first. Once they say yes, they can give you special prices, take your offers and let you pay later.'
        : 'They are asked first. Once they say yes, you can give them special prices, take offers and let them pay later.',
    ok: 'Ask to connect',
    mark: TkFace(tkInitials(name), size: 68, name: name),
  );
  if (!yes || !context.mounted) return null;
  BusinessLink? link;
  final asked = await _do(context, () async {
    final Object? out = await t.send('POST', '/v1/links', body: {'business': business, 'role': buying ? 'supplier' : 'customer'});
    if (out case {'link': final Map l}) link = BusinessLink.fromJson(l.cast<String, dynamic>());
    return out;
  }, 'Asked $name to connect');
  return asked ? (link: link) : null;
}

/// An ask to connect answered (accept, decline) or taken back (cancel).
Future<bool> answerConnect(BuildContext context, Transport t, {required String link, required String name, required String answer}) => _do(
  context,
  () => t.send('POST', '/v1/links/${Uri.encodeComponent(link)}/$answer', body: const {}),
  switch (answer) { 'accept' => 'Connected with $name', 'cancel' => 'Taken back', _ => 'Not connected. Orders carry on as they are' },
);

/// Blocks a business that trades with us, after saying what that does to
/// the orders open now.
Future<bool> blockBusiness(BuildContext context, Transport t, {required String link, required String name}) async {
  final LinkFacts f;
  try {
    // As they are now: an order may have come or been paid since.
    f = await LinkFacts.read(t, link);
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return false;
  }
  if (!context.mounted) return false;
  final yes = await askSure(context, title: 'Block $name?', body: f.blockWords, ok: 'Block', danger: true, mark: TkFace(tkInitials(name), size: 68, name: name));
  if (!yes || !context.mounted) return false;
  return _do(context, () => t.send('POST', '/v1/links/${Uri.encodeComponent(link)}/block', body: const {}), '$name is blocked');
}

Future<bool> _do(BuildContext context, Future<Object?> Function() f, String done) async {
  try {
    await f();
    if (context.mounted) showTkToast(context, done);
    return true;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return false;
  }
}

/// Which slip a chat with a business not connected has: who they are, at
/// the start of a seller's; that we are not connected, at the start of a
/// buyer's; and an ask to connect, ours or theirs, where it was made.
enum Meet { first, buying, asked, asks }

/// One of those slips, its answers in words at its foot ([onAct]: Block,
/// Connect, Withdraw, Not now, Accept; none for one who may not link).
class MeetSlip extends StatefulWidget {
  const MeetSlip({super.key, required this.what, required this.name, this.facts, this.face, this.asked = false, this.unfold = false, this.onAct});
  final Meet what;
  final String name;
  final LinkFacts? facts;
  final Widget? face;

  /// An ask to connect stands already, so the first slip asks no more.
  final bool asked;

  /// It came after the chat was drawn: it opens in place.
  final bool unfold;
  final Future<void> Function(String act)? onAct;

  @override
  State<MeetSlip> createState() => _MeetSlipState();
}

class _MeetSlipState extends State<MeetSlip> with SingleTickerProviderStateMixin {
  bool _busy = false;
  late final _open = AnimationController(vsync: this, duration: const Duration(milliseconds: 320), value: widget.unfold ? 0 : 1);

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_open.isCompleted || _open.isAnimating) return;
    if (tkStill(context)) {
      _open.value = 1;
    } else {
      _open.forward();
    }
  }

  @override
  void dispose() {
    _open.dispose();
    super.dispose();
  }

  Future<void> _act(String a) async {
    if (_busy) return;
    setState(() => _busy = true);
    await widget.onAct!(a);
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final quiet = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    final f = widget.facts;
    final (String title, List<String> lines, List<(String, bool)> acts) = switch (widget.what) {
      Meet.first => ('First order from them', [f?.what ?? '', f?.sinceWords ?? ''], [('Block', true), if (!widget.asked) ('Connect', false)]),
      Meet.buying => ('You are not connected yet', ['Connect to get special prices, make offers and ask to pay later'], [('Connect', false)]),
      Meet.asked => ('You asked to connect', ['Waiting for their answer. Orders carry on as they are'], [('Withdraw', true)]),
      Meet.asks => (
        'They asked to connect',
        [f?.bought == false ? 'Then you can give them special prices and let them pay later' : 'Then they can give you special prices and let you pay later'],
        [('Not now', true), ('Accept', false)],
      ),
    };
    final answers = widget.onAct == null
        ? null
        : TkSlipAnswers([for (final (a, still) in acts) slipAnswer(a, _busy ? null : () => _act(a), quiet: still)], named: widget.name);
    final slip = Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 312),
          child: AnimatedOpacity(
            opacity: _busy ? 0.6 : 1,
            duration: Duration(milliseconds: tkStill(context) ? 0 : 160),
            curve: Tk.ease,
            child: TkSlip(
              under: answers,
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  widget.face ?? TkFace(tkInitials(widget.name), size: 42, name: widget.name),
                  const SizedBox(width: 12),
                  Expanded(
                    child: MergeSemantics(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(title, style: tkText(size: 16, weight: 620, lineHeight: 1.3, color: t.text)),
                          const SizedBox(height: 2),
                          for (final l in lines)
                            if (l.isNotEmpty) Text(l, style: quiet),
                        ],
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
    // Folded only while it opens: its own shadow is not cut after.
    return AnimatedBuilder(
      animation: _open,
      child: slip,
      builder: (context, child) => _open.isCompleted
          ? child!
          : ClipRect(
              child: Align(
                alignment: Alignment.topCenter,
                heightFactor: Tk.ease.transform(_open.value),
                child: Opacity(opacity: _open.value, child: child),
              ),
            ),
    );
  }
}

/// Connecting as a row of a page (a product's, an order's): Connect with
/// what it is for; asked already, that, with Withdraw; asked by them, that,
/// with Accept. [may]: this person may link the business.
class ConnectRow extends StatefulWidget {
  const ConnectRow({super.key, required this.t, required this.business, required this.name, required this.connect, required this.link, required this.buying, required this.may, required this.onChanged});
  final Transport t;
  final String business, name;

  /// 'requested', 'asked_us', or '' with no ask standing.
  final String connect;

  /// The link the ask is on, once known.
  final String? link;
  final bool buying, may;

  /// Asked (with the ask), or answered or taken back (without).
  final void Function(String connect, BusinessLink? link) onChanged;

  @override
  State<ConnectRow> createState() => _ConnectRowState();
}

class _ConnectRowState extends State<ConnectRow> {
  bool _busy = false;

  Future<void> _run(Future<void> Function() f) async {
    if (_busy) return;
    setState(() => _busy = true);
    await f();
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _ask() => _run(() async {
    final out = await askToConnect(context, widget.t, business: widget.business, name: widget.name, buying: widget.buying);
    if (out != null) widget.onChanged('requested', out.link);
  });

  Future<void> _answer(String a) => _run(() async {
    if (await answerConnect(context, widget.t, link: widget.link!, name: widget.name, answer: a)) widget.onChanged(a == 'accept' ? 'accepted' : '', null);
  });

  @override
  Widget build(BuildContext context) {
    final can = widget.may && widget.link != null;
    final (String title, String sub, Widget? end, VoidCallback? tap) = switch (widget.connect) {
      'requested' => (
        'You asked to connect',
        widget.buying ? 'You can still order while you wait' : 'Orders carry on while you wait',
        can ? TkInWords(label: 'Withdraw', semantics: 'Withdraw: take back your ask to connect with ${widget.name}', size: 15, onTap: _busy ? null : () => _answer('cancel')) : null,
        null,
      ),
      'asked_us' => (
        'They asked to connect',
        widget.buying ? 'Then they can give you special prices and let you pay later' : 'Then you can give them special prices and let them pay later',
        can ? TkInWords(label: 'Accept', semantics: 'Accept: connect with ${widget.name}', size: 15, onTap: _busy ? null : () => _answer('accept')) : null,
        null,
      ),
      _ => (
        'Connect',
        !widget.may
            ? 'An owner or admin can connect'
            : widget.buying
            ? 'For special prices, offers and paying later'
            : 'To give them special prices or let them pay later',
        null,
        widget.may && !_busy ? _ask : null,
      ),
    };
    return AnimatedSwitcher(
      duration: Duration(milliseconds: tkStill(context) ? 0 : 220),
      switchInCurve: Tk.ease,
      layoutBuilder: (now, old) => Stack(alignment: Alignment.topCenter, children: [...old, ?now]),
      child: TkListRow(key: ValueKey(title), title: title, sub: sub, subLines: 2, icon: 'b-plus', chevron: false, trailing: end, onTap: tap),
    );
  }
}
