// A bill the group pays together, as its card in the group
// (docs/spec/pay-together.md §10: S4, S9, S10), a paper slip that stays as
// the bill now is: who has paid while it is collected, the two yeses once
// it is complete, and what became of it. And the card that asks the flats
// of a building which one each person lives in.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../kit/icon.dart';
import '../kit/kit.dart' show TkPress;
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart' show tkInitials;
import '../kit/modal.dart' show showTkToast;
import '../kit/motion.dart' show tkStill;
import '../kit/slip.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'groups.dart' show pickOneOf;
import 'my_chat.dart' show sayFailure;
import 'together.dart';
import 'words.dart';

/// What a bill is for, on a faint round of its colour.
class TogetherMark extends StatelessWidget {
  const TogetherMark(this.what, {super.key, this.size = 42});
  final String what;
  final double size;

  @override
  Widget build(BuildContext context) => TogetherRound(icon: what == 'units' ? 'b-home' : togetherIcon(what), ink: what == 'units' ? TkPaperLook.of(context).warn : togetherInk(context, what), size: size);
}

class TogetherRound extends StatelessWidget {
  const TogetherRound({super.key, required this.icon, required this.ink, this.size = 42});
  final String icon;
  final Color ink;
  final double size;

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    child: Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(shape: BoxShape.circle, color: ink.withValues(alpha: 0.14)),
      child: TkIcon(icon, size: size * 0.5, stroke: 1.9, color: ink),
    ),
  );
}

/// Who has paid, a face for each flat with its number under it: those who
/// have not are faint, those who have carry a tick. More than eight: the
/// first seven, and how many more.
class TogetherFaces extends StatelessWidget {
  const TogetherFaces(this.homes, {super.key, required this.faceOf});
  final String Function(TogetherPerson p) faceOf;
  final List<TogetherHome> homes;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    final shown = homes.length > 8 ? homes.take(7).toList() : homes;
    final more = homes.length - shown.length;
    final all = homes.map((h) => h.name).toList();
    final paid = homes.where((h) => h.paid).map((h) => h.name).toList(), not = homes.where((h) => !h.paid).map((h) => h.name).toList();
    Widget under(String w) => Text(w, maxLines: 1, softWrap: false, overflow: TextOverflow.clip, textAlign: TextAlign.center, textScaler: TextScaler.noScaling, style: tkText(size: 11.5, lineHeight: 1.3, color: t.muted));
    return Semantics(
      container: true,
      label: [if (paid.isNotEmpty) 'Paid: ${paid.join(', ')}.', if (not.isNotEmpty) 'Not yet: ${not.join(', ')}.'].join(' '),
      excludeSemantics: true,
      child: LayoutBuilder(
        builder: (context, box) {
          final n = shown.length + (more > 0 ? 1 : 0);
          final wide = (box.maxWidth / n).clamp(0.0, 44.0);
          final face = (wide - 5).clamp(18.0, 34.0);
          return Row(
            children: [
              for (final h in shown)
                SizedBox(
                  width: wide,
                  child: Column(
                    children: [
                      SizedBox(
                        width: face + 3,
                        height: face + 3,
                        child: Stack(
                          children: [
                            AnimatedOpacity(
                              duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 320),
                              opacity: h.paid ? 1 : 0.42,
                              child: TkFace(h.people.isEmpty ? togetherShort(h.name, all) : tkInitials(faceOf(h.people.first)), size: face, name: h.people.isEmpty ? h.name : faceOf(h.people.first)),
                            ),
                            if (h.paid)
                              Positioned(
                                right: 0,
                                bottom: 0,
                                child: Container(
                                  width: 15,
                                  height: 15,
                                  alignment: Alignment.center,
                                  decoration: BoxDecoration(shape: BoxShape.circle, color: look.linked, border: Border.all(color: look.paper, width: 1.5)),
                                  child: TkIcon('b-check', size: 8.5, stroke: 3.4, color: look.linkedInk),
                                ),
                              ),
                          ],
                        ),
                      ),
                      const SizedBox(height: 2),
                      under(togetherShort(h.name, all)),
                    ],
                  ),
                ),
              if (more > 0)
                SizedBox(
                  width: wide,
                  child: Column(
                    children: [
                      SizedBox(
                        width: face + 3,
                        height: face + 3,
                        child: Center(child: Text('+$more', textScaler: TextScaler.noScaling, style: tkText(size: 13, weight: 600, color: t.muted))),
                      ),
                      const SizedBox(height: 2),
                      under('more'),
                    ],
                  ),
                ),
            ],
          );
        },
      ),
    );
  }
}

/// How much has come in, as a thin bar.
class TogetherBar extends StatelessWidget {
  const TogetherBar({super.key, required this.part, this.color, this.track, this.height = 6});
  final double part;
  final Color? color, track;
  final double height;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    return ExcludeSemantics(
      child: LayoutBuilder(
        builder: (context, box) => Container(
          height: height,
          alignment: Alignment.centerLeft,
          decoration: BoxDecoration(color: track ?? look.track, borderRadius: BorderRadius.circular(height)),
          child: AnimatedContainer(
            duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 520),
            curve: Tk.ease,
            width: box.maxWidth * part.clamp(0.0, 1.0),
            height: height,
            decoration: BoxDecoration(color: color ?? look.linked, borderRadius: BorderRadius.circular(height)),
          ),
        ),
      ),
    );
  }
}

/// Who agreed to send it and who is waited for: a face, the name, when.
class TogetherYeses extends StatelessWidget {
  const TogetherYeses(this.bill, {super.key});
  final Together bill;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    final b = bill;
    final mine = b.can.contains('yes') && !b.yeses.any((y) => y.mine);
    Widget row(Widget face, String name, String line, Widget end) => MergeSemantics(
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 7),
        child: Row(
          children: [
            face,
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(name, style: tkText(size: 15, weight: 560, lineHeight: 1.3, color: t.text)),
                  Text(line, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                ],
              ),
            ),
            const SizedBox(width: 10),
            end,
          ],
        ),
      ),
    );
    final wait = TkIcon('b-clock', size: 20, stroke: 1.9, color: look.warn);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final y in b.yeses)
          row(
            TkFace(tkInitials(y.name), size: 32, name: y.name),
            y.mine ? 'You' : y.name,
            '${y.yes ? 'Agreed' : 'Said no'}, ${clock(y.at)}',
            TkIcon(y.yes ? 'b-check' : 'b-x', size: 20, stroke: 2.4, color: y.yes ? look.good : look.bad),
          ),
        if (mine) row(TogetherRound(icon: 'b-person', ink: TkLook.of(context).accent, size: 32), 'You', 'Waiting for you', wait),
        if (b.yesNeeded > (mine ? 1 : 0))
          row(
            TogetherRound(icon: 'b-group', ink: look.stamped, size: 32),
            b.yesNeeded - (mine ? 1 : 0) == 1 ? 'One more' : 'Two people',
            b.building ? 'Anyone else whose ${togetherPlaceOf(b)} has paid' : 'Anyone else who has paid',
            wait,
          ),
      ],
    );
  }
}

/// The card itself, as the bill is now.
class TogetherSlip extends StatefulWidget {
  const TogetherSlip({super.key, required this.book, required this.id, required this.title, required this.time, this.over = const [], required this.onOpen, this.onPhoto, this.onChoose, required this.now, this.place = ''});
  final TogetherBook book;
  final String id;

  /// What the card was sent as, until the bill is read.
  final String title;
  final Widget? time;
  final List<Widget> over;
  final VoidCallback onOpen;

  /// The photo of the bill or the quote, a message of the group.
  final void Function(String message)? onPhoto;

  /// Opens what can be done with one that is not complete.
  final void Function(Together b)? onChoose;
  final DateTime Function() now;

  /// The group it is of, said on a card outside it.
  final String place;

  @override
  State<TogetherSlip> createState() => _TogetherSlipState();
}

class _TogetherSlipState extends State<TogetherSlip> {
  bool _busy = false;
  TogetherBook get _book => widget.book;

  @override
  void initState() {
    super.initState();
    _book.want(widget.id);
  }

  @override
  void didUpdateWidget(TogetherSlip old) {
    super.didUpdateWidget(old);
    _book.want(widget.id);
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
  Widget build(BuildContext context) => ListenableBuilder(listenable: _book, builder: (context, _) => _slip(context, _book[widget.id]));

  Widget _slip(BuildContext context, Together? b) {
    final (body, answers) = b == null ? _unread(context) : (b.state == 'waiting_yes' ? _yeses(context, b) : _collect(context, b));
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: b == null ? widget.title : 'Pay together: ${b.title}',
      child: TkSlipGrow(
        child: TkSlip(
          under: answers.isEmpty ? null : TkSlipStub([TkSlipAnswers(answers)]),
          child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, mainAxisSize: MainAxisSize.min, children: [...widget.over, ...body]),
        ),
      ),
    );
  }

  (List<Widget>, List<TkSlipAnswer>) _unread(BuildContext context) {
    final gone = _book.gone(widget.id);
    return ([
      TkSlipTop(label: 'Pay together', time: widget.time, title: widget.title.replaceFirst('Pay together: ', ''), big: true, under: gone ? 'Asked before you joined' : ''),
    ], [if (!gone) slipAnswer('See everyone', widget.onOpen, quiet: true)]);
  }

  Widget _top(Together b, String under) {
    final (words, stand) = togetherStamp(b);
    return TkSlipTop(
      label: widget.place.isEmpty ? 'Pay together' : widget.place,
      time: widget.time,
      title: b.title,
      big: true,
      lead: TogetherMark(b.what),
      under: under,
      stamp: words,
      tone: switch (stand) { TkStand.good => TkStampTone.good, TkStand.warn => TkStampTone.warn, TkStand.bad => TkStampTone.bad, TkStand.quiet => TkStampTone.quiet },
    );
  }

  TkSlipAnswer get _see => slipAnswer('See everyone', widget.onOpen, quiet: true, said: 'See everyone who has paid');

  /// While it is collected, and once it is over.
  (List<Widget>, List<TkSlipAnswer>) _collect(BuildContext context, Together b) {
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    final homes = togetherHomes(b);
    final paid = homes.where((h) => h.paid).length;
    final open = b.state == 'collecting' || b.state == 'short';
    final back = b.state == 'returning' || b.state == 'returned';
    final mine = b.can.contains('pay') ? togetherMine(b) : null;
    final says = togetherSays(b);
    final backs = togetherBackWords(b.back);
    final due = togetherDay(b.dueOn, widget.now());
    final acts = TogetherActs(_book);
    final left = homes.fold(0, (n, h) => n + h.shares.where((s) => s.state == 'asked').fold(0, (m, s) => m + s.amountKobo));
    return (
      [
        _top(b, b.state == 'collecting' ? '${b.mine ? 'You' : b.askedBy} asked · by $due' : b.state == 'short' ? '${b.mine ? 'You' : b.askedBy} asked · the day passed' : (back ? '${b.mine ? 'You' : b.askedBy} asked' : 'All ${togetherCount(homes.length, togetherPlaceOf(b))} paid')),
        const SizedBox(height: 8),
        Row(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            Expanded(
              child: FittedBox(
                fit: BoxFit.scaleDown,
                alignment: Alignment.centerLeft,
                child: Text(naira(b.totalKobo), maxLines: 1, style: tkText(size: 26, weight: 690, lineHeight: 1.25, letterSpacing: -0.6, color: back ? t.muted : t.text)),
              ),
            ),
            if (open) ...[const SizedBox(width: 10), Flexible(flex: 0, child: Padding(padding: const EdgeInsets.only(bottom: 4), child: Text(togetherEach([for (final h in homes) h.shares.first.amountKobo]), style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted))))],
          ],
        ),
        const SizedBox(height: 9),
        if (!back) TogetherFaces(homes, faceOf: widget.book.faceOf),
        if (open) ...[
          const SizedBox(height: 10),
          TogetherBar(part: b.totalKobo == 0 ? 0 : b.paidKobo / b.totalKobo, color: b.state == 'short' ? look.warn : null),
          const SizedBox(height: 7),
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            spacing: 12,
            children: [
              Text('$paid of ${homes.length} paid', style: tkText(size: 13.5, weight: 620, lineHeight: 1.4, color: t.text)),
              Text('${naira(left)} left', style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted)),
            ],
          ),
        ],
        if (says.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 8), child: TkSlipSmall(says, ink: b.state == 'stuck' ? look.bad : null)),
        if (backs.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 5), child: TkSlipSmall(backs, ink: t.text)),
      ],
      [
        _see,
        if (b.state == 'short' && b.can.contains('give_back') && widget.onChoose != null)
          slipAnswer('Choose what to do', _busy ? null : () => widget.onChoose!(b))
        else if (b.can.contains('again'))
          slipAnswer('Try again', _busy ? null : () => _do(() => acts.again(context, b)))
        else if (mine != null)
          slipAnswer('Pay my ${naira(mine.next!.amountKobo)}', _busy ? null : () => _do(() => acts.pay(context, b))),
      ],
    );
  }

  /// Complete, and money to a person needs two yeses (S9).
  (List<Widget>, List<TkSlipAnswer>) _yeses(BuildContext context, Together b) {
    final t = TkTheme.tokens(context);
    final homes = togetherHomes(b);
    final p = b.payee;
    final acts = TogetherActs(_book);
    final may = b.can.contains('yes') && !b.yeses.any((y) => y.mine && y.yes);
    final each = togetherEach(homes.map((h) => h.kobo));
    final photo = b.photoMessageId;
    return (
      [
        _top(b, 'All ${togetherCount(homes.length, togetherPlaceOf(b))} paid'),
        const SizedBox(height: 10),
        Text('Send to ${p?.name ?? 'them'}?', style: tkText(size: 14.5, lineHeight: 1.35, color: t.muted)),
        FittedBox(
          fit: BoxFit.scaleDown,
          alignment: Alignment.centerLeft,
          child: Text(naira(b.amountKobo), maxLines: 1, style: tkText(size: 26, weight: 690, lineHeight: 1.25, letterSpacing: -0.6, color: t.text)),
        ),
        const SizedBox(height: 5),
        if (p != null) TkSlipLine(p.kind == 'wallet' ? 'To their' : 'Bank', togetherWhere(p)),
        if (each.isNotEmpty) TkSlipLine(b.building ? 'Each ${togetherPlaceOf(b)} paid' : 'Each paid', each.replaceFirst(' each', '')),
        if (photo != null && widget.onPhoto != null)
          Row(
            children: [
              Expanded(child: Text('The bill or quote', style: tkText(size: 14.8, lineHeight: 1.32, color: t.text))),
              TkSlipWord(slipAnswer('See the photo', () => widget.onPhoto!(photo)), close: true, size: 14.4),
            ],
          ),
        const TkSlipRule(),
        TogetherYeses(b),
        TkSlipSmall(p?.asker == true ? 'This goes to ${b.mine ? 'you' : p!.name}, who asked. Two others must agree.' : 'Money to a person needs two yeses.'),
      ],
      [
        if (may) ...[
          if (b.can.contains('no')) slipAnswer('No', _busy ? null : () => _do(() => acts.no(context, b)), quiet: true, said: 'Say no'),
          slipAnswer('Agree and send', _busy ? null : () => _do(() => acts.yes(context, b)), said: 'Agree and send ${naira(b.amountKobo)} to ${p?.name ?? 'them'}'),
        ] else
          _see,
      ],
    );
  }
}

// --- which flat is yours? ---

/// A building's flats to pick from, four across: each with its number and
/// who is in it, the reader's own filled.
class TogetherFlats extends StatelessWidget {
  const TogetherFlats({super.key, required this.flats, required this.mine, required this.onPick});
  final List<({String id, String label, String who})> flats;
  final Set<String> mine;
  final ValueChanged<String>? onPick;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final all = flats.map((f) => f.label).toList();
    final across = MediaQuery.textScalerOf(context).scale(10) > 13 ? 2 : 4;
    Widget tile(({String id, String label, String who}) f) {
      final on = mine.contains(f.id);
      final who = on ? 'You' : (f.who.isEmpty ? 'No one yet' : f.who);
      final ink = on ? t.primaryText : t.text;
      return Semantics(
        button: true,
        selected: on,
        enabled: onPick != null,
        label: '${f.label}, $who',
        onTap: onPick == null ? null : () => onPick!(f.id),
        excludeSemantics: true,
        child: TkPress(
          scale: 0.95,
          onTap: onPick == null ? null : () => onPick!(f.id),
          child: AnimatedContainer(
            duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 160),
            constraints: const BoxConstraints(minHeight: 62),
            padding: const EdgeInsets.symmetric(horizontal: 3, vertical: 8),
            alignment: Alignment.center,
            decoration: BoxDecoration(
              color: on ? t.primary : null,
              borderRadius: BorderRadius.circular(13),
              border: Border.all(color: on ? t.primary : TkPaperLook.of(context).track, width: 1.3),
            ),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                FittedBox(fit: BoxFit.scaleDown, child: Text(togetherShort(f.label, all), maxLines: 1, style: tkText(size: 16.5, weight: 680, lineHeight: 1.25, color: ink))),
                const SizedBox(height: 1),
                FittedBox(fit: BoxFit.scaleDown, child: Text(who, maxLines: 1, style: tkText(size: 12, weight: on ? 560 : 450, lineHeight: 1.3, color: on || f.who.isNotEmpty ? ink : t.muted))),
              ],
            ),
          ),
        ),
      );
    }

    return Column(
      children: [
        for (var i = 0; i < flats.length; i += across)
          Padding(
            padding: EdgeInsets.only(top: i == 0 ? 0 : 8),
            child: Row(
              children: [
                for (var k = i; k < i + across; k++) ...[
                  if (k > i) const SizedBox(width: 8),
                  Expanded(child: k < flats.length ? tile(flats[k]) : const SizedBox.shrink()),
                ],
              ],
            ),
          ),
      ],
    );
  }
}

/// More flats than this are picked from a list, not from tiles.
const togetherTiles = 16;

/// A building's flats as tiles show them.
List<({String id, String label, String who})> togetherFlatsOf(GroupUnits u) => [
  for (final x in u.units) (id: x.id, label: x.label, who: x.people.isEmpty ? '' : (x.people.length == 1 ? x.people.first.name.split(' ').first : '${x.people.length} people')),
];

/// One of many flats, from a list with a search: its id, '' for none of
/// them; null when put away.
Future<String?> pickTogetherFlat(BuildContext context, GroupUnits u) => pickOneOf(
  context,
  title: 'Which ${togetherUnitsPlace(u)} is yours?',
  value: u.units.where((x) => x.mine).firstOrNull?.id,
  searchHint: 'Search',
  choices: [('', 'Not in a ${togetherUnitsPlace(u)}', ''), for (final f in togetherFlatsOf(u)) (f.id, f.label, f.who)],
);

/// The card that asks the others which flat is theirs.
class TogetherUnitsSlip extends StatefulWidget {
  const TogetherUnitsSlip({super.key, required this.book, required this.from, required this.time, this.over = const []});
  final TogetherBook book;

  /// Who set the building up.
  final String from;
  final Widget time;
  final List<Widget> over;

  @override
  State<TogetherUnitsSlip> createState() => _TogetherUnitsSlipState();
}

class _TogetherUnitsSlipState extends State<TogetherUnitsSlip> {
  /// What is picked here and not saved yet.
  Set<String>? _picked;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    widget.book.wantUnits();
  }

  Future<void> _save(Set<String> ids) async {
    setState(() => _busy = true);
    try {
      widget.book.putUnits(await widget.book.api.putMyUnits(id: widget.book.group, body: PutMyUnitsRequest(unitIds: ids.toList())));
      if (mounted) showTkToast(context, ids.isEmpty ? 'You are not in a ${togetherUnitsPlace(widget.book.units)}' : 'Saved');
      _picked = null;
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(listenable: widget.book, builder: (context, _) => _slip(context));

  Widget _slip(BuildContext context) {
    final u = widget.book.units;
    final place = u == null ? 'place' : togetherUnitsPlace(u);
    final flats = u == null ? const <({String id, String label, String who})>[] : togetherFlatsOf(u);
    final was = {for (final x in u?.units ?? const <GroupUnitsUnitsItem>[]) if (x.mine) x.id};
    final mine = _picked ?? was;
    final many = flats.length > togetherTiles;
    final changed = mine.length != was.length || !mine.containsAll(was);
    final names = [for (final f in flats) if (mine.contains(f.id)) f.label];
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: 'Which $place is yours?',
      child: TkSlipGrow(
        child: TkSlip(
          under: flats.isEmpty
              ? null
              : TkSlipStub([
                  TkSlipAnswers([
                    if (many)
                      slipAnswer(names.isEmpty ? 'Pick my $place' : 'Change it', _busy ? null : () async {
                        final v = await pickTogetherFlat(context, u!);
                        if (v != null) unawaited(_save({if (v.isNotEmpty) v}));
                      })
                    else ...[
                      if (was.isEmpty || changed) slipAnswer('Not in a $place', _busy ? null : () => _save(const {}), quiet: true),
                      slipAnswer(changed ? 'Done' : (was.isEmpty ? 'Pick yours' : 'Saved'), _busy || !changed ? null : () => _save(mine)),
                    ],
                  ]),
                ]),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              ...widget.over,
              TkSlipTop(label: 'Pay together', time: widget.time, title: 'Which $place is yours?', big: true, lead: const TogetherMark('units'), under: names.isNotEmpty && many ? 'You are in ${names.join(' and ')}' : 'So each $place is asked once'),
              if (flats.isNotEmpty && !many)
                Padding(
                  padding: const EdgeInsets.only(top: 12),
                  child: TogetherFlats(
                    flats: flats,
                    mine: mine,
                    onPick: _busy
                        ? null
                        : (id) => setState(() {
                            final next = {...mine};
                            _picked = next..remove(id);
                            if (!mine.contains(id)) next.add(id);
                          }),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
