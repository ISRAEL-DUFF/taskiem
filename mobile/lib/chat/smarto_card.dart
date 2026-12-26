// Smarto in the Taskiem chat (docs/spec/saved-smart-objects.md §16;
// api/saved_smarto_chat.go; the web's pages/SmartoCard.tsx): what
// "/smarto" shows. All of the person's Smartos, each opened with a tap;
// one, its account, phone, email and address as tiles with Pay, Airtime,
// Deliver and Invoice under them; and New Smarto. What a card holds is the
// server's, as it is now and masked, read again after a change. The
// buttons start the sentence in the message box, so a payment is read and
// asked about as when it is typed.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/icon.dart';
import '../kit/kit.dart' show TkLink, TkPress;
import '../kit/look.dart';
import '../kit/tap_area.dart';
import '../kit/tiles.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'alerts.dart' show alertCardLook;
import 'smarto_sheets.dart';
import 'words.dart' show initialsOf;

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
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final c = widget.card;
    final (String label, List<Widget> children) = switch (c.view) {
      'list' => ('Your Smartos: ${c.count}', _list(context, t)),
      'one' when c.gone => ('${c.title}: removed', [_said(t, 'The Smarto @${c.name} has been removed.')]),
      'one' => ('${c.title}, a Smarto', _one(context, t)),
      'add' => ('Add to @${c.name}', [
        _head(t, c.title, '@${c.name} is one saved thing. Add something to it and it becomes a Smarto.'),
        const SizedBox(height: 8),
        _doIt(t, 'Add to @${c.name}', () => unawaited(_add())),
      ]),
      _ => ('New Smarto', [
        _head(t, 'New Smarto', 'One name for everything about someone: accounts, phones, email, address.'),
        const SizedBox(height: 8),
        _doIt(t, c.title.isEmpty ? 'Make a Smarto' : 'Make ${c.title}', () => unawaited(_new())),
      ]),
    };
    return Align(
      alignment: Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 480),
        padding: const EdgeInsets.symmetric(vertical: 4),
        child: Semantics(
          container: true,
          explicitChildNodes: true,
          label: label,
          child: Container(
            decoration: alertCardLook(t, dark),
            padding: const EdgeInsets.fromLTRB(14, 12, 14, 12),
            child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: children),
          ),
        ),
      ),
    );
  }

  Widget _said(TkTokens t, String words) => Text(words, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted));

  Widget _head(TkTokens t, String title, String words) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      Text(title, style: tkText(size: 17, weight: 600, lineHeight: 1.25, color: t.text)),
      const SizedBox(height: 3),
      Text(words, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
    ],
  );

  /// "+ New Smarto": a grey square with a plus, its words the accent.
  Widget _doIt(TkTokens t, String label, VoidCallback onTap) {
    final look = TkLook.of(context);
    return Semantics(
      button: true,
      label: label,
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 52),
          child: Row(
            children: [
              Container(
                width: 40,
                height: 40,
                alignment: Alignment.center,
                decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(12)),
                child: TkIcon('b-plus', size: 20, stroke: 2, color: look.accent),
              ),
              const SizedBox(width: 12),
              Expanded(child: Text(label, style: tkText(size: 15.5, weight: 600, lineHeight: 1.25, color: look.accent))),
            ],
          ),
        ),
      ),
    );
  }

  List<Widget> _list(BuildContext context, TkTokens t) {
    final c = widget.card;
    if (c.smartos.isEmpty) {
      return [
        _head(t, 'No Smarto yet', 'A Smarto is one name for everything about someone: accounts, phones, email, address. Then "send 5k to @ade" is all you type.'),
        const SizedBox(height: 8),
        _doIt(t, 'New Smarto', () => unawaited(_new())),
      ];
    }
    final shown = _all ? c.smartos : c.smartos.take(SmartoChatCard.rows).toList();
    final names = [for (final x in c.smartos) x.name];
    return [
      Text('Your Smartos · ${c.count}', style: tkText(size: 13, weight: 500, color: t.muted)),
      const SizedBox(height: 4),
      for (final x in shown)
        _SmartoLine(
          key: ValueKey('smarto ${x.id}'),
          row: x,
          whose: names.where((n) => n == x.name).length > 1 ? (x.owner == 'mine' ? 'Yours' : 'The business’s') : null,
          onTap: () => widget.onSay('/smarto ${x.name}'),
        ),
      if (shown.length < c.smartos.length)
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 8),
          child: TapArea(
            child: TkLink(label: 'See all ${c.smartos.length}', bold: true, onTap: () => setState(() => _all = true)),
          ),
        ),
      if (_all && c.count > c.smartos.length) Padding(padding: const EdgeInsets.symmetric(vertical: 8), child: _said(t, 'The rest are on the Saved page.')),
      const SizedBox(height: 4),
      _doIt(t, 'New Smarto', () => unawaited(_new())),
    ];
  }

  List<Widget> _one(BuildContext context, TkTokens t) {
    final c = widget.card;
    final others = [for (final p in c.parts) if (!smartoTiles.any((k) => k.group == p.group)) p];
    return [
      Row(
        children: [
          TkFace(initialsOf(c.title), size: 44),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(c.title, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 18, weight: 600, lineHeight: 1.2, color: t.text)),
                Text('@${c.name}', style: tkText(size: 13.5, lineHeight: 1.3, color: t.muted)),
              ],
            ),
          ),
          if (c.toChange) TapArea(child: TkLink(label: 'Edit', bold: true, onTap: () => unawaited(_edit()))),
        ],
      ),
      const SizedBox(height: 12),
      TkTileGrid([
        for (final k in smartoTiles)
          if (c.parts.where((p) => p.group == k.group).toList() case final ps when ps.isNotEmpty || c.toChange)
            TkFactTile(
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
          child: Text('Also: ${[for (final p in others) [p.label, p.hint].where((w) => w.isNotEmpty).join(' ')].join(' · ')}', style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
        ),
      if (c.can.isNotEmpty) ...[
        const SizedBox(height: 12),
        TkDoRow([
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
      ],
    ];
  }
}

/// A Smarto's row: its face, title, the labels it holds and how many, a
/// hairline under the words.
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
    return Semantics(
      button: true,
      label: '${row.title}, $sub, $things',
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: Row(
          children: [
            TkFace(initialsOf(row.title), size: 40),
            const SizedBox(width: 12),
            Expanded(
              child: Container(
                constraints: const BoxConstraints(minHeight: 60),
                padding: const EdgeInsets.symmetric(vertical: 8),
                decoration: BoxDecoration(border: Border(bottom: BorderSide(color: TkLook.of(context).line))),
                child: Row(
                  children: [
                    Expanded(
                      child: Column(
                        mainAxisAlignment: MainAxisAlignment.center,
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(row.title, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 16, weight: 500, lineHeight: 1.25, color: t.text)),
                          if (sub.isNotEmpty) Text(sub, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 13.5, lineHeight: 1.3, color: t.muted)),
                        ],
                      ),
                    ),
                    const SizedBox(width: 8),
                    Text(things, style: tkText(size: 13, weight: 500, color: t.muted)),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
