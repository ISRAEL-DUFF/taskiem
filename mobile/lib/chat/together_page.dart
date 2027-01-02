// A bill the group pays together, on a page of its own
// (docs/spec/pay-together.md §10: S6), and what its asker chooses when the
// day passed and not everyone has paid (S10). And the flats of a building
// (Flats, from the group's info).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../kit/icon.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pay.dart';
import '../kit/open_settings.dart';
import '../kit/page.dart';
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure, pickAction;
import 'my_chat.dart' show sayFailure;
import 'together.dart';
import 'together_ask.dart';
import 'together_card.dart';
import 'words.dart';

/// Bill [id] of the group's [book], on its page.
Future<void> showTogether(BuildContext context, TogetherBook book, String id, {void Function(String message)? onPhoto, DateTime Function() now = DateTime.now}) =>
    tkPush<void>(context, TogetherPage(book: book, id: id, onPhoto: onPhoto, now: now));

class TogetherPage extends StatefulWidget {
  const TogetherPage({super.key, required this.book, required this.id, this.onPhoto, this.now = DateTime.now, this.every = const Duration(seconds: 8)});
  final TogetherBook book;
  final String id;
  final void Function(String message)? onPhoto;
  final DateTime Function() now;

  /// How often it is read again while the live connection is not open.
  final Duration every;

  @override
  State<TogetherPage> createState() => _TogetherPageState();
}

class _TogetherPageState extends State<TogetherPage> {
  TogetherBook get _book => widget.book;
  late final _acts = TogetherActs(_book);
  bool _busy = false;
  Timer? _poll;

  @override
  void initState() {
    super.initState();
    unawaited(_book.read(widget.id));
    _poll = Timer.periodic(widget.every, (_) {
      if (!(_book.live?.connected ?? false)) unawaited(_book.read(widget.id));
    });
  }

  @override
  void dispose() {
    _poll?.cancel();
    super.dispose();
  }

  Future<void> _do(Future<void> Function() f) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await f();
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(
    child: ListenableBuilder(
      listenable: _book,
      builder: (context, _) {
        final b = _book[widget.id];
        if (b == null) {
          return TkPageScreen(
            title: 'Pay together',
            children: [
              if (_book.gone(widget.id)) const TkEmpty(mark: 'b-group', ring: true, title: 'Not yours to see', line: 'This was asked before you joined, or is no longer here.') else const TkLoading(label: 'Loading…'),
            ],
          );
        }
        return TkPageScreen(
          title: b.title,
          hero: _hero(context, b),
          onRefresh: () => _book.read(b.id),
          menu: [
            if (b.can.contains('cant') && togetherMine(b) != null) ('I can’t pay yet', () => _do(() => _acts.cant(context, b))),
            if (b.can.contains('no') && b.can.contains('yes')) ('Say no', () => _do(() => _acts.no(context, b))),
            if (b.can.contains('cancel')) ('Cancel this', () => _do(() => _acts.cancel(context, b))),
          ],
          children: _view(context, b),
        );
      },
    ),
  );

  Widget _hero(BuildContext context, Together b) {
    final homes = togetherHomes(b);
    final paid = homes.where((h) => h.paid).length, left = homes.length - paid;
    final open = b.state == 'collecting' || b.state == 'short';
    final small = tkText(size: 14.5, lineHeight: 1.45, color: TkPine.soft);
    final back = b.state == 'returning' || b.state == 'returned';
    final mine = b.can.contains('pay') ? togetherMine(b) : null;
    final may = b.can.contains('yes') && !b.yeses.any((y) => y.mine && y.yes);
    final day = togetherDay(b.dueOn, widget.now());
    final (state, ink) = switch (b.state) {
      'collecting' => ('$paid of ${togetherCount(homes.length, togetherPlaceOf(b))} ${homes.length == 1 ? 'has' : 'have'} paid', tkLookOpenPine.limeInk),
      'short' => ('Not complete: $paid of ${togetherCount(homes.length, togetherPlaceOf(b))} paid', tkLookOpenPine.orangeInk),
      'waiting_yes' => (b.yesNeeded == 1 ? 'One more must agree' : 'Two must agree before it is sent', tkLookOpenPine.orangeInk),
      'stuck' => ('Not sent', tkLookOpenPine.redInk),
      'done' => ('Paid', tkLookOpenPine.limeInk),
      _ => (togetherStamp(b).$1, tkLookOpenPine.orangeInk),
    };
    final says = togetherSays(b);
    final backs = togetherBackWords(b.back);
    final main = <({String label, VoidCallback? onTap})>[
      if (b.state == 'short' && b.can.contains('give_back')) (label: 'Choose what to do', onTap: () => showTogetherChoices(context, _book, b)),
      if (mine != null) (label: 'Pay my ${naira(mine.next!.amountKobo)}', onTap: () => _do(() => _acts.pay(context, b))),
      if (may) (label: 'Agree and send', onTap: () => _do(() => _acts.yes(context, b))),
      if (b.can.contains('again')) (label: 'Try again', onTap: () => _do(() => _acts.again(context, b))),
      if (b.can.contains('remind')) (label: 'Remind ${togetherCount(left, togetherPlaceOf(b))}', onTap: () => _do(() => _acts.remind(context, b))),
      if (b.state == 'stuck' && b.can.contains('give_back')) (label: 'Give the money back', onTap: () => _do(() => _acts.giveBack(context, b))),
    ];
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 8, 20, 26),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(naira(b.totalKobo), style: tkOpenFigure(size: 44, color: TkPine.white))),
          const SizedBox(height: 3),
          Semantics(liveRegion: true, child: Text(state, style: tkText(size: 15.5, weight: 600, lineHeight: 1.4, color: ink))),
          if (open) ...[
            const SizedBox(height: 10),
            TogetherBar(part: b.totalKobo == 0 ? 0 : b.paidKobo / b.totalKobo, color: b.state == 'short' ? tkLookOpenPine.orangeInk : tkLookOpenPine.limeInk, track: TkPine.white.withValues(alpha: 0.2), height: 7),
            const SizedBox(height: 9),
            Text('${naira(b.paidKobo)} in · ${naira(b.totalKobo - b.paidKobo)} left · ${b.state == 'short' ? 'it was due $day' : 'by $day'}', style: small),
          ],
          if (says.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 4), child: Text(says, style: small)),
          if (backs.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 4), child: Text(backs, style: small.copyWith(color: TkPine.white))),
          if (b.endsAt != null && !back) Padding(padding: const EdgeInsets.only(top: 4), child: Text('If nothing is done by ${togetherDay(dayKey(b.endsAt!.toUtc().add(const Duration(hours: 1))), widget.now())}, the money goes back by itself.', style: small)),
          for (final (i, a) in main.take(2).indexed)
            Padding(
              padding: EdgeInsets.only(top: i == 0 ? 20 : 10),
              child: i == 0 ? TkCta(label: a.label, waits: false, onTap: _busy ? null : a.onTap) : TkPineQuietCta(label: a.label, onTap: _busy ? null : a.onTap),
            ),
        ],
      ),
    );
  }

  List<Widget> _view(BuildContext context, Together b) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final homes = togetherHomes(b);
    final not = homes.where((h) => !h.paid).toList(), paid = homes.where((h) => h.paid).toList();
    final pays = b.can.contains('pay');
    final p = b.payee;
    Widget face(TogetherHome h) => h.people.isEmpty ? TogetherRound(icon: 'b-home', ink: t.muted, size: 42) : TkFace(tkInitials(_book.faceOf(h.people.first)), size: 42, name: _book.faceOf(h.people.first));
    String title(TogetherHome h) => !b.building ? (h.mine ? 'You' : h.name) : (h.who.isEmpty ? h.name : '${h.name} · ${h.mine ? 'You' : h.who}');
    return [
      if (not.isNotEmpty)
        TkSection(
          title: b.state == 'returned' || b.state == 'returning' ? 'Did not pay' : 'Not yet',
          count: not.length,
          children: [
            for (final h in not)
              TkListRow(
                title: title(h),
                titleLines: 2,
                sub: h.cant ? 'Can’t pay yet' : (h.shares.length > 1 && h.shares.any((s) => s.state == 'paid') ? 'The rest of what was missing' : 'Not paid yet'),
                subColor: h.cant ? look.orangeInk : null,
                face: face(h),
                amountKobo: h.next!.amountKobo,
                onTap: !pays || _busy ? null : () => _do(() => _acts.pay(context, b, h)),
                semanticsLabel: pays ? '${title(h)}, not paid yet, ${naira(h.next!.amountKobo)}. Pay for ${h.mine ? 'yours' : 'them'}' : null,
              ),
          ],
        ),
      if (pays && not.any((h) => !h.mine))
        Padding(padding: const EdgeInsets.only(top: 8), child: TkQuiet(b.building ? 'Tap a ${togetherPlaceOf(b)} to pay for it yourself.' : 'Tap someone to pay for them.')),
      if (b.yeses.isNotEmpty || b.state == 'waiting_yes') ...[
        const TkSection(title: 'Who agreed', children: []),
        Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: TogetherYeses(b)),
      ],
      if (paid.isNotEmpty)
        TkSection(
          title: 'Paid',
          count: paid.length,
          children: [
            for (final h in paid)
              TkListRow(
                title: title(h),
                titleLines: 2,
                sub: _paidLine(b, h),
                subLines: 2,
                face: face(h),
                amountKobo: h.kobo,
                trailing: ExcludeSemantics(child: TkIcon('b-check', size: 19, stroke: 2.4, color: look.accent)),
              ),
          ],
        ),
      TkSection(
        title: 'About it',
        inset: 4,
        children: [
          if (p != null) _fact('Goes to', p.name, togetherWhere(p)),
          if (b.feeKobo > 0) ...[_fact('They get', naira(b.amountKobo)), _fact('The bank takes', naira(b.feeKobo), 'To send it. What is not used comes back to you all.')],
          if (b.photoMessageId != null && widget.onPhoto != null)
            TkListRow(title: 'The bill or the quote', icon: 'b-image', trailing: const TkGoes(), onTap: () => widget.onPhoto!(b.photoMessageId!)),
          _fact('Asked by', b.mine ? 'You' : b.askedBy, whenWords(b.createdAt, widget.now())),
          if (b.sentAt != null) _fact('Sent', whenWords(b.sentAt!, widget.now())),
        ],
      ),
    ];
  }

  Widget _fact(String words, String value, [String sub = '']) => Builder(
    builder: (context) {
      final t = TkTheme.tokens(context);
      return MergeSemantics(
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 11),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(words, style: tkText(size: 15.5, lineHeight: 1.4, color: t.muted)),
              const SizedBox(width: 18),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    Text(value, textAlign: TextAlign.end, style: tkText(size: 15.5, weight: 560, lineHeight: 1.4, color: t.text)),
                    if (sub.isNotEmpty) Text(sub, textAlign: TextAlign.end, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                  ],
                ),
              ),
            ],
          ),
        ),
      );
    },
  );

  /// "Today, 08:10", or who paid for them.
  String _paidLine(Together b, TogetherHome h) {
    final s = h.shares.where((s) => s.paidAt != null).lastOrNull;
    if (s == null) return '';
    final when = whenWords(s.paidAt!, widget.now());
    final by = s.paidBy ?? '';
    final own = by.isEmpty || h.people.any((p) => p.name == by) || (h.mine && by == 'You');
    return own ? when : 'Paid by $by · $when';
  }
}

// --- not everyone has paid ---

/// What the one who asked chooses once the day passed (S10).
Future<void> showTogetherChoices(BuildContext context, TogetherBook book, Together b) async {
  final v = await showTkOpenSheet<String>(context, (_) => TogetherChoicesSheet(bill: b));
  if (v == null || !context.mounted) return;
  final acts = TogetherActs(book);
  await switch (v) {
    'more_days' => acts.choose(context, b, v, '2 more days'),
    'share_gap' => acts.choose(context, b, v, 'Each is asked for their part'),
    _ => acts.giveBack(context, b),
  };
}

/// "Flat 4", "Flat 4 and Flat 7", "Flat 4, Flat 7 and 2 more".
String togetherNames(List<String> n) => switch (n.length) { 0 => '', 1 => n[0], 2 => '${n[0]} and ${n[1]}', 3 => '${n[0]}, ${n[1]} and ${n[2]}', final k => '${n[0]}, ${n[1]} and ${k - 2} more' };

class TogetherChoicesSheet extends StatelessWidget {
  const TogetherChoicesSheet({super.key, required this.bill});
  final Together bill;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final b = bill;
    final homes = togetherHomes(b);
    final not = homes.where((h) => !h.paid).toList(), paid = homes.length - not.length;
    final g = b.gap;
    final short = b.totalKobo - b.paidKobo;
    Widget row(String v, String icon, String title, String sub) => TkListRow(title: title, titleLines: 2, sub: sub, subLines: 3, icon: icon, trailing: const TkGoes(), onTap: () => Navigator.of(context).pop(v));
    return TkSheet(
      title: 'Not everyone has paid',
      sub: 'The group sees what you choose',
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 0, 16, 20 + MediaQuery.paddingOf(context).bottom),
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 8, 4, 0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Wrap(
                  alignment: WrapAlignment.spaceBetween,
                  crossAxisAlignment: WrapCrossAlignment.end,
                  spacing: 12,
                  children: [
                    Text('${naira(short)} short', style: tkOpenFigure(size: 30, color: t.text)),
                    Text('$paid of ${homes.length} paid', style: tkText(size: 15, lineHeight: 1.7, color: t.muted)),
                  ],
                ),
                const SizedBox(height: 10),
                TogetherBar(part: b.totalKobo == 0 ? 0 : b.paidKobo / b.totalKobo, color: TkPaperLook.of(context).warn, height: 7),
                const SizedBox(height: 10),
              ],
            ),
          ),
          TkPanel(
            inset: 56,
            children: [
              if (b.can.contains('more_days'))
                row('more_days', 'b-calendar', 'Give it 2 more days', '${togetherNames([for (final h in not) h.name])} ${not.length == 1 && !b.building ? 'is' : (not.length == 1 ? 'is' : 'are')} told${b.moreDaysLeft == 1 ? '. This is the last time' : ''}'),
              if (b.can.contains('share_gap') && g != null)
                row('share_gap', 'b-group', 'Share the ${naira(g.kobo)}', '${naira(g.eachKobo)} more from each of the ${g.payers}. Each one must pay it themselves'),
              if (b.can.contains('give_back')) row('give_back', 'b-refund', 'Give the money back', b.paidKobo == 0 ? 'Nobody has paid, so it just ends' : 'All ${naira(b.paidKobo)} goes back to those who paid'),
            ],
          ),
        ],
      ),
    );
  }
}

// --- the flats ---

/// A building's flats, from the group's info: what each is called, who
/// lives there, one added or taken off, and which is the reader's.
class TogetherFlatsPage extends StatefulWidget {
  const TogetherFlatsPage({super.key, required this.book, required this.name, required this.members, required this.admin});
  final TogetherBook book;
  final String name;
  final List<GroupMember> Function() members;
  final bool admin;

  @override
  State<TogetherFlatsPage> createState() => _TogetherFlatsPageState();
}

class _TogetherFlatsPageState extends State<TogetherFlatsPage> {
  bool _busy = false;
  TogetherBook get _book => widget.book;

  @override
  void initState() {
    super.initState();
    unawaited(_book.readUnits());
  }

  Future<void> _put(Future<GroupUnits> Function() f, String done) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      _book.putUnits(await f());
      if (mounted) showTkToast(context, done);
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  List<PutGroupUnitsRequestUnitsItem> _list(GroupUnits u, {String? without}) => [for (final x in u.units) if (x.id != without) PutGroupUnitsRequestUnitsItem(id: x.id, label: x.label)];

  Future<void> _save(List<PutGroupUnitsRequestUnitsItem> units, String done) => _put(() => _book.api.putGroupUnits(id: _book.group, body: PutGroupUnitsRequest(building: true, units: units)), done);

  Future<void> _mine(GroupUnits u, GroupUnitsUnitsItem x) =>
      _put(() => _book.api.putMyUnits(id: _book.group, body: PutMyUnitsRequest(unitIds: [for (final y in u.units) if (y.id == x.id ? !y.mine : y.mine) y.id])), x.mine ? '${x.label} is not yours' : '${x.label} is yours');

  Future<void> _tap(GroupUnits u, GroupUnitsUnitsItem x) async {
    final edit = u.canEdit && widget.admin;
    final v = await pickAction(
      context,
      title: x.label,
      actions: [
        ('mine', x.mine ? 'This is not mine' : 'This is mine', 'b-home', false),
        if (edit) ('name', 'Change its name', 'b-note', false),
        if (edit) ('who', 'Who is in it', 'b-group', false),
        if (edit && u.units.length > 2) ('off', 'Take it off', 'b-trash', true),
      ],
    );
    if (v == null || !mounted) return;
    switch (v) {
      case 'mine':
        await _mine(u, x);
      case 'name':
        final to = await _askName('What is it called?', x.label);
        if (to != null) await _save([for (final y in u.units) PutGroupUnitsRequestUnitsItem(id: y.id, label: y.id == x.id ? to : y.label)], 'Saved');
      case 'who':
        final who = await showTkOpenSheet<Set<String>>(context, (_) => _WhoLives(label: x.label, members: widget.members(), was: {for (final p in x.people) p.personId}));
        if (who != null) await _save([for (final y in u.units) PutGroupUnitsRequestUnitsItem(id: y.id, label: y.label, people: y.id == x.id ? who.toList() : null)], 'Saved');
      case 'off':
        if (await askSure(context, title: 'Take off ${x.label}?', icon: 'b-home', body: 'It is not asked for the next bills. Those it is in now stay as they are.', ok: 'Take it off', danger: true)) await _save(_list(u, without: x.id), '${x.label} is taken off');
    }
  }

  Future<String?> _askName(String title, String was) => showTkOpenSheet<String>(context, (_) => _FlatName(title: title, was: was));

  /// The next one's name: after "Flat 8", "Flat 9".
  String _next(GroupUnits u) {
    final last = u.units.isEmpty ? '' : u.units.last.label;
    final m = RegExp(r'^(.*?)(\d+)$').firstMatch(last);
    return m == null ? '' : '${m[1]}${int.parse(m[2]!) + 1}';
  }

  Future<void> _add(GroupUnits u) async {
    final to = await _askName('Add a ${togetherUnitsPlace(u)}', _next(u));
    if (to != null) await _save([..._list(u), PutGroupUnitsRequestUnitsItem(label: to)], '$to is added');
  }

  Future<void> _building() async {
    final f = await showTkOpenSheet<TogetherFlatsAnswer>(context, (_) => TogetherCountSheet(name: widget.name));
    if (f == null) return;
    await _put(() => _book.api.putGroupUnits(id: _book.group, body: PutGroupUnitsRequest(building: true, mine: f.$2.toList()..sort(), units: [for (final l in f.$1) PutGroupUnitsRequestUnitsItem(label: l)])), 'Saved');
  }

  @override
  Widget build(BuildContext context) => TkOpen(
    child: ListenableBuilder(
      listenable: _book,
      builder: (context, _) {
        final u = _book.units;
        final t = TkTheme.tokens(context);
        final edit = u != null && u.canEdit && widget.admin;
        final building = u?.building == true;
        return TkPageScreen(
          title: building ? togetherPlacesTitle(u) : 'Who shares a bill',
          sub: building ? '${u!.units.length} in ${widget.name}' : null,
          onRefresh: _book.readUnits,
          foot: !edit ? null : TkCta(label: building ? 'Add a ${togetherUnitsPlace(u)}' : 'Share by flat, shop or house', waits: false, onTap: _busy ? null : () => building ? _add(u) : _building()),
          children: [
            if (u == null) const TkLoading(label: 'Loading…'),
            if (u != null && !building) const TkEmpty(mark: 'b-group', ring: true, title: 'Each person has one share', line: 'Each flat, shop or house can have one share instead, whoever is in it.'),
            if (u != null && building)
              TkPanel(
                inset: 66,
                children: [
                  for (final x in u.units)
                    TkListRow(
                      title: x.label,
                      titleLines: 2,
                      sub: x.people.isEmpty ? 'No one yet' : [for (final p in x.people) p.personId == _you ? 'You' : p.name].join(', '),
                      subLines: 2,
                      face: x.people.isEmpty ? TogetherRound(icon: 'b-home', ink: t.muted, size: 42) : TkFace(tkInitials(_book.faceOf(x.people.first)), size: 42, name: _book.faceOf(x.people.first)),
                      trailing: x.mine ? TkEndWords('Yours', ink: TkLook.of(context).accent) : const TkGoes(),
                      onTap: _busy ? null : () => _tap(u, x),
                    ),
                ],
              ),
          ],
        );
      },
    ),
  );

  String get _you => widget.members().where((m) => m.you).firstOrNull?.personId ?? '';
}

class _FlatName extends StatefulWidget {
  const _FlatName({required this.title, required this.was});
  final String title, was;

  @override
  State<_FlatName> createState() => _FlatNameState();
}

class _FlatNameState extends State<_FlatName> {
  late final _c = TextEditingController(text: widget.was)..addListener(() => setState(() {}));

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: widget.title,
    fit: true,
    action: 'Save',
    onAction: _c.text.trim().isEmpty ? null : () => Navigator.of(context).pop(_c.text.trim()),
    children: [TkTextBox(controller: _c, max: togetherLabelMax, hint: 'Its name', autofocus: true, voice: false)],
  );
}

class _WhoLives extends StatefulWidget {
  const _WhoLives({required this.label, required this.members, required this.was});
  final String label;
  final List<GroupMember> members;
  final Set<String> was;

  @override
  State<_WhoLives> createState() => _WhoLivesState();
}

class _WhoLivesState extends State<_WhoLives> {
  late final _on = {...widget.was};

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Who is in ${widget.label}?',
    sub: 'Any of them can pay its share',
    action: 'Save',
    onAction: () => Navigator.of(context).pop({..._on}),
    children: [
      TkPanel(
        inset: 66,
        children: [
          for (final m in widget.members)
            Semantics(
              checked: _on.contains(m.personId),
              child: TkListRow(
                title: m.you ? 'You' : m.name,
                face: TkFace(tkInitials(m.name), size: 42, name: m.name),
                trailing: TkTaskRing(done: _on.contains(m.personId)),
                onTap: () => setState(() => _on.contains(m.personId) ? _on.remove(m.personId) : _on.add(m.personId)),
              ),
            ),
        ],
      ),
    ],
  );
}
