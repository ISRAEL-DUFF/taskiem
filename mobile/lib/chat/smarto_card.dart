// Smarto in the Taskiem chat (docs/spec/saved-smart-objects.md §16;
// api/saved_smarto_chat.go; the web's pages/SmartoCard.tsx): what
// "/smarto" shows, as paper. All of the person's Smartos, a page of an
// address book, each opened with a tap; one, a slip with its account, phone,
// email and address as tiles, Pay, Airtime, Deliver and Invoice under its
// seam; and New Smarto. What a card holds is the
// server's, as it is now and masked, read again after a change. The
// buttons start the sentence in the message box, so a payment is read and
// asked about as when it is typed.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/kit.dart' show TkPress;
import '../kit/look.dart';
import '../kit/mobile.dart' show tkInitials;
import '../kit/slip.dart';
import '../kit/tiles.dart';
import '../theme/theme.dart';
import 'smarto_sheets.dart';

/// A part as a card shows it.
typedef SmartoCardPart = ({String id, String name, String kind, String group, String label, String hint, bool main});

/// A Smarto in a list.
typedef SmartoCardRow = ({String id, String owner, String name, String title, String hint, int count});

/// A `smarto` message's text.
class SmartoCardData {
  const SmartoCardData({required this.view, this.open, this.id, this.owner = 'mine', this.name = '', this.title = '', this.gone = false, this.toChange = false, this.parts = const [], this.can = const [], this.count = 0, this.smartos = const []});

  /// list, one, new, or add (a saved thing that is no Smarto yet).
  final String view;

  /// The sheet the answer opens: new, edit or add.
  final String? open;
  final String? id;
  final String owner, name, title;
  final bool gone, toChange;
  final List<SmartoCardPart> parts;

  /// What it can be used for here: pay, airtime, deliver, invoice.
  final List<String> can;
  final int count;
  final List<SmartoCardRow> smartos;

  static SmartoCardData? parse(String text) {
    try {
      final j = jsonDecode(text);
      if (j is! Map || j['view'] is! String) return null;
      String s(Map<dynamic, dynamic> m, String k) => m[k] is String ? m[k] as String : '';
      return SmartoCardData(
        view: j['view'] as String,
        open: j['open'] as String?,
        id: j['id'] as String?,
        owner: s(j, 'owner'),
        name: s(j, 'name'),
        title: s(j, 'title'),
        gone: j['gone'] == true,
        toChange: j['to_change'] == true,
        parts: [
          for (final p in (j['parts'] as List?) ?? const [])
            if (p is Map) (id: s(p, 'id'), name: s(p, 'name'), kind: s(p, 'kind'), group: s(p, 'group'), label: s(p, 'label'), hint: s(p, 'hint'), main: p['main'] == true),
        ],
        can: [for (final c in (j['can'] as List?) ?? const []) '$c'],
        count: (j['count'] as num?)?.toInt() ?? 0,
        smartos: [
          for (final x in (j['smartos'] as List?) ?? const [])
            if (x is Map) (id: s(x, 'id'), owner: s(x, 'owner'), name: s(x, 'name'), title: s(x, 'title'), hint: s(x, 'hint'), count: (x['count'] as num?)?.toInt() ?? 0),
        ],
      );
    } on Object {
      return null;
    }
  }
}

/// "GTB ••5432": what a tile says of a part. A number by its label and its
/// last digits; an email or an address as it is.
String smartoPartWords(SmartoCardPart p) {
  final digits = RegExp(r'••\s?\d+').firstMatch(p.hint)?.group(0);
  if ((p.group == 'account' || p.group == 'phone') && digits != null && p.label.isNotEmpty) return '${p.label} $digits';
  return p.hint.isNotEmpty ? p.hint : p.label;
}

/// The sentence a button starts: what goes before the caret, and after it.
(String, String) smartoSentence(String act, String name) => switch (act) {
  'pay' => ('Send ₦', ' to @$name'),
  'airtime' => ('Send ₦', ' airtime to @$name'),
  'deliver' => ('Deliver ', ' to @$name'),
  _ => ('Invoice @$name ', ''),
};

class SmartoChatCard extends StatefulWidget {
  const SmartoChatCard({super.key, required this.auth, required this.card, required this.onSay, required this.onStart, required this.onChanged});
  final Auth auth;
  final SmartoCardData card;

  /// Said in the chat ("/smarto ade").
  final ValueChanged<String> onSay;

  /// A sentence started in the message box, [name] the one it names.
  final void Function(String before, String after, String name) onStart;

  /// Something changed: the cards are read again.
  final VoidCallback onChanged;

  /// Rows before "See all".
  static const rows = 6;

  @override
  State<SmartoChatCard> createState() => _SmartoChatCardState();
}

class _SmartoChatCardState extends State<SmartoChatCard> {
  bool _all = false;

  Future<void> _new() async {
    final c = widget.card;
    final made = await newSmarto(context, widget.auth, title: c.view == 'new' ? (c.title.isEmpty ? c.name : c.title) : '');
    if (made != null && mounted) widget.onSay('/smarto $made');
  }

  Future<void> _add([String? group]) async {
    if (await addToSmarto(context, widget.auth, owner: widget.card.owner, id: widget.card.id ?? '', name: widget.card.name, title: widget.card.title, group: group, smart: widget.card.view == 'one') && mounted) widget.onChanged();
  }

  Future<void> _edit() async {
    if (await editSmarto(context, widget.auth, owner: widget.card.owner, id: widget.card.id ?? '') && mounted) widget.onChanged();
  }

  @override
  Widget build(BuildContext context) {
    final c = widget.card;
    final (String label, Widget paper) = switch (c.view) {
      'list' when c.smartos.isNotEmpty => ('Your Smartos: ${c.count}', _book(context)),
      'list' => (
        'Your Smartos: ${c.count}',
        _note('No Smarto yet', 'A Smarto is one name for everything about someone: accounts, phones, email, address. Then "send 5k to @ade" is all you type.', 'New Smarto', _new),
      ),
      'one' when c.gone => ('${c.title}: removed', TkSlip(child: TkSlipSmall('The Smarto @${c.name} has been removed.', size: 14.5))),
      'one' => ('${c.title}, a Smarto', _one(context)),
      'add' => ('Add to @${c.name}', _note(c.title, '@${c.name} is one saved thing. Add something to it and it becomes a Smarto.', 'Add to @${c.name}', _add)),
      _ => ('New Smarto', _note('New Smarto', 'One name for everything about someone: accounts, phones, email, address.', c.title.isEmpty ? 'Make a Smarto' : 'Make ${c.title}', _new)),
    };
    return TkSlipFrame(width: 324, label: label, child: TkSlipGrow(child: paper));
  }

  /// What there is to do, and why, its answer at the foot.
  Widget _note(String title, String words, String label, Future<void> Function() onTap) => TkSlip(
    answers: true,
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSlipHead(figure: title, title: true),
        const SizedBox(height: 2),
        TkSlipSmall(words, size: 14),
        TkSlipAnswers([slipAnswer(label, () => unawaited(onTap()), icon: 'b-plus')]),
      ],
    ),
  );

  Widget _book(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = widget.card;
    final shown = _all ? c.smartos : c.smartos.take(SmartoChatCard.rows).toList();
    final names = [for (final x in c.smartos) x.name];
    return TkBookPage(
      rows: [
        Padding(
          padding: const EdgeInsets.only(top: 11, bottom: 8),
          child: Text('Your Smartos · ${c.count}', style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
        ),
        for (final x in shown)
          _SmartoLine(
            key: ValueKey('smarto ${x.id}'),
            row: x,
            whose: names.where((n) => n == x.name).length > 1 ? (x.owner == 'mine' ? 'Yours' : 'The business’s') : null,
            onTap: () => widget.onSay('/smarto ${x.name}'),
          ),
        if (_all && c.count > c.smartos.length) const Padding(padding: EdgeInsets.symmetric(vertical: 10), child: TkSlipSmall('The rest are on the Saved page.')),
        TkSlipAnswers([
          if (shown.length < c.smartos.length) slipAnswer('See all ${c.smartos.length}', () => setState(() => _all = true)),
          slipAnswer('New Smarto', () => unawaited(_new()), icon: 'b-plus'),
        ]),
      ],
    );
  }

  Widget _one(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = widget.card;
    final others = [for (final p in c.parts) if (!smartoTiles.any((k) => k.group == p.group)) p];
    final body = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            TkFace(tkInitials(c.title), name: c.title, size: 44),
            const SizedBox(width: 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(c.title, style: tkText(size: 17, weight: 650, lineHeight: 1.25, color: t.text)),
                  Text('@${c.name}', style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                ],
              ),
            ),
            if (c.toChange) ...[const SizedBox(width: 10), TkSlipWord(slipAnswer('Edit', () => unawaited(_edit()), said: 'Edit ${c.title}'))],
          ],
        ),
        const SizedBox(height: 11),
        TkTileGrid([
          for (final k in smartoTiles)
            if (c.parts.where((p) => p.group == k.group).toList() case final ps when ps.isNotEmpty || c.toChange)
              TkFactTile(
                key: ValueKey('tile ${k.group}'),
                tone: k.tone,
                icon: k.icon,
                what: k.what,
                title: ps.isEmpty ? null : smartoPartWords(ps.where((p) => p.main).firstOrNull ?? ps.first),
                count: ps.length,
                onTap: () => unawaited(ps.isEmpty ? _add(k.group) : _edit()),
              ),
        ]),
        if (others.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 10),
            child: TkSlipSmall('Also: ${[for (final p in others) [p.label, p.hint].where((w) => w.isNotEmpty).join(' ')].join(' · ')}'),
          ),
      ],
    );
    if (c.can.isEmpty) return TkSlip(child: body);
    return TkSlip(
      under: TkDoRow([
        for (final (act, label, icon) in const [('pay', 'Pay', 'b-send'), ('airtime', 'Airtime', 'b-phone'), ('deliver', 'Deliver', 'b-box'), ('invoice', 'Invoice', 'b-receipt')])
          if (c.can.contains(act))
            (
              label: label,
              icon: icon,
              said: '$label, ${c.title}',
              onTap: () {
                final (before, after) = smartoSentence(act, c.name);
                widget.onStart(before, after, c.name);
              },
            ),
      ]),
      child: body,
    );
  }
}

/// A Smarto's line in the book: its face, title, the labels it holds and
/// how many (under them in large text).
class _SmartoLine extends StatelessWidget {
  const _SmartoLine({super.key, required this.row, required this.onTap, this.whose});
  final SmartoCardRow row;

  /// Said when two share a name.
  final String? whose;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final things = row.count == 1 ? '1 thing' : '${row.count} things';
    final sub = [?whose, if (row.hint.isNotEmpty) row.hint].join(' · ');
    final quiet = tkText(size: 13, lineHeight: 1.35, color: t.muted);
    final large = MediaQuery.textScalerOf(context).scale(10) > 13;
    return Semantics(
      container: true,
      button: true,
      label: [row.title, if (sub.isNotEmpty) sub, things].join(', '),
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.985,
        onTap: onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 54),
          padding: const EdgeInsets.symmetric(vertical: 7),
          child: Row(
            children: [
              TkFace(tkInitials(row.title), name: row.title, size: 36),
              const SizedBox(width: 11),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(row.title, style: tkText(size: 15.5, weight: 550, lineHeight: 1.3, color: t.text)),
                    if (sub.isNotEmpty) Text(sub, style: quiet),
                    if (large) Text(things, style: quiet),
                  ],
                ),
              ),
              if (!large) ...[const SizedBox(width: 10), Text(things, style: quiet)],
            ],
          ),
        ),
      ),
    );
  }
}
