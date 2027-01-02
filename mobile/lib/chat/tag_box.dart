// Tags in a message box (web/src/pages/Mentions.tsx useMentions), shared by
// a business's conversation and Taskiem's: what is typed after "@", "#" or
// "/invoice" and the like; what was picked (sent with the words while they
// still name it); with chat tools, "@" asks Explore too after two letters,
// a business not linked shown by its card rather than tagged; and the
// list floating over the box: with its tabs for "@" and "/" with the
// tools, else one list. What is typed in the message box is its search.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import 'biz_apps.dart' show AppPicks, PersonApp;
import 'over_box.dart';
import 'saved_picks.dart';
import 'tag_picker.dart';
import 'tags.dart';

/// What the box's tags are drawn from.
typedef TagSources = ({
  List<TagSuggestion> items,
  List<TagSuggestion> services,
  List<TagSuggestion> businesses,
  Map<String, List<TagSuggestion>> refs,
});

/// [words] in the box, the caret after them: a box's text set alone has no
/// caret, and what is typed next would go in front.
void putWords(TextEditingController box, String words) => box.value = TextEditingValue(text: words, selection: TextSelection.collapsed(offset: words.length));

class TagBox {
  TagBox({required this.text, required this.sources, required this.grouped, required this.taskiem, required this.onChange, this.explore, this.onExplore, this.saved, this.onShareSaved, this.savedAsTags = false, this.onSaveNamed, this.onAttachSaved, this.searchRefs, this.priceList, this.onSmarto, this.toolCalled, this.apps, this.onApp});

  /// Business apps "/" and a word finds (the Taskiem chat on You,
  /// biz_apps.dart), and one that was picked: to add, or its words to say.
  final AppPicks? apps;
  final void Function(PersonApp? app, String words)? onApp;

  final TextEditingController text;
  final TagSources Function() sources;

  /// With chat tools: "@" in groups, floating; "/" too.
  final bool Function() grouped;

  /// The Taskiem row offered last (not in Taskiem's own conversation).
  final bool taskiem;
  final VoidCallback onChange;

  /// Explore's businesses for the words (chat tools phase 6).
  final Future<List<ExploreCard>> Function(String words)? explore;

  /// A business not linked, picked: its card.
  final ValueChanged<ExploreCard>? onExplore;

  /// Saved things "@" offers (saved objects S1; saved_picks.dart), read
  /// the first time "@" is typed.
  final SavedPicks? saved;

  /// A saved thing other than a text picked: shared as a card (S1 part 3),
  /// what was typed for it taken out of the box.
  final void Function(TagSuggestion)? onShareSaved;

  /// Saved things other than texts kept as tags, sent with the message (a
  /// business's chat with another business; S1 part 3).
  final bool savedAsTags;

  /// Save "@mum"… when nothing saved has the name typed (saved objects S1,
  /// part 4): the name, to save something as.
  final void Function(String name)? onSaveNamed;

  /// A saved file picked: attached to the message as itself (S1), what was
  /// typed for it taken out of the box.
  final void Function(TagSuggestion)? onAttachSaved;

  /// "/smarto" offered (Taskiem's own chat, saved-smart-objects.md §16): a
  /// row picked, its words to be said.
  final ValueChanged<String>? onSmarto;

  /// Whether "/" and this word, the whole message, finds a tool: it is the
  /// tools' then, not a saved thing's whose name starts so.
  final bool Function(String word)? toolCalled;

  /// Invoices, orders and customers searched on the server, every record
  /// and not only the newest (menus-everywhere.md §7): the words, the
  /// kinds ("invoice,bill"), where the last page ended; the next page and
  /// where it ends ("" for no more).
  final Future<({List<TagSuggestion> list, String cursor})> Function(String words, String kinds, String? cursor)? searchRefs;

  /// What "#" lists here, and whose ("Price list", "Bayo Rice Mills").
  final TagHead Function()? priceList;

  TagQuery? query;

  /// The picker's chip, when one other than the first was pressed.
  String? _chip;

  /// How many times "Show more" was pressed under this chip.
  int _more = 0;

  /// What the server found for a chip and its words, and where it ended.
  ({String key, List<TagSuggestion> list, String cursor})? _found2;
  bool _searching = false;

  /// The server could not be asked: what the phone keeps is searched.
  bool offline = false;
  Timer? _refSoon;

  final picked = <TagSuggestion>[];

  /// The words changed by a pick, not by typing: the picker stays shut
  /// until the next keystroke (the web reads the tag on input only).
  bool _picking = false;

  /// The names picked into these words: typing on after one is the message
  /// going on, not a search. Forgotten when the box is emptied.
  final _named = <String>{};

  ({String q, List<TagSuggestion> list})? _found;
  Timer? _soon;

  void dispose() {
    _soon?.cancel();
    _back?.cancel();
    _refSoon?.cancel();
    apps?.dispose();
  }

  /// "/smarto" is being typed.
  bool get smarto => query?.kind == 'smarto';

  /// Inside an app: "/gorro " and the start of what it does.
  bool get inApp => query?.kind == 'app';

  /// With its tabs (the tools' picker), not one list.
  bool get tabbed => query != null && !smarto && !inApp && grouped() && (query!.mark == '@' || query!.mark == '/');

  String get _words => query != null && grouped() && query!.mark == '@' ? query!.query.trim() : '';

  /// The message ran on past a name typed by hand, and nothing has those
  /// words: the floating picker is not drawn (it comes back should Explore
  /// find a business by them).
  bool hidden(List<TagGroup> groups) {
    final q = query;
    return q != null && (_chip == null || _chip == 'saved') && ranPast(q, groups);
  }

  String _was = '';

  /// Enter with the list open takes its first (the highlighted one), not a
  /// new line.
  bool _entered(String was, TextEditingValue v) {
    final at = v.selection.baseOffset;
    if (query == null || at < 1 || at > v.text.length || v.text[at - 1] != '\n' || v.text.replaceRange(at - 1, at, '') != was) return false;
    final now = groups();
    final f = first(now);
    if (f == null || (tabbed && hidden(now))) return false;
    text.value = TextEditingValue(text: was, selection: TextSelection.collapsed(offset: at - 1));
    pick(f);
    return true;
  }

  /// The text or the caret moved.
  void typed() {
    final was = _was;
    _was = text.text;
    _emptied(_was);
    if (_picking) return;
    final v = text.value;
    if (_entered(was, v)) return;
    if (v.text.isEmpty) _named.clear();
    final caret = v.selection.baseOffset < 0 ? v.text.length : v.selection.baseOffset;
    var q = tagQuery(v.text, caret, smarto: onSmarto != null);
    if (apps?.inside(v.text.substring(0, caret)) case final a?) q = (mark: '/', query: a.rest, start: 0, kind: 'app');
    apps?.typed(v.text);
    if (q != null && alreadyPicked(q, _named)) q = null;
    if (q == query) return;
    // Another tag begun: the picker starts again on its own chip.
    if (q == null || query == null || q.start != query!.start || q.mark != query!.mark || q.kind != query!.kind) {
      _chip = null;
      _more = 0;
      opened = null;
    }
    query = q;
    _askRefs();
    if (q?.mark == '@' || (q?.mark == '/' && (q?.kind == null || q?.kind == 'smarto'))) saved?.want();
    _ask();
    onChange();
  }

  void _ask() {
    _soon?.cancel();
    final words = _words;
    final look = explore;
    if (look == null || words.length < 2 || _found?.q == words) return;
    _soon = Timer(const Duration(milliseconds: 250), () async {
      List<TagSuggestion> list;
      try {
        list = [for (final c in await look(words)) ?unlinkedTag(c)];
      } on Object {
        list = const [];
      }
      _found = (q: words, list: list);
      if (_words == words) onChange();
    });
  }

  /// The Smarto whose parts are open under it ("›"), by its id.
  String? opened;

  /// "›" on a Smarto: its parts opened under it, or put away.
  void openParts(TagSuggestion s) {
    opened = opened == s.id ? null : s.id;
    onChange();
  }

  /// The picker's groups now: an open Smarto's parts under it.
  List<TagGroup> groups() => [
    for (final g in _groups())
      (
        label: g.label,
        items: [
          for (final s in g.items) ...[
            s,
            if (s.id == opened && s.parts != null) for (final p in s.parts!) partTag(s, p),
          ],
        ],
      ),
  ];

  List<TagGroup> _groups() {
    final q = query;
    if (q == null) return const [];
    if (smarto) return smartoGroups(q.query, saved?.list ?? const []);
    if (inApp) {
      final a = apps?.inside(text.text);
      return a == null ? const [] : AppPicks.commands(a.app, a.rest);
    }
    final src = sources();
    if (q.mark == '/' && q.kind == null) {
      // An app by its whole word first; one of the tools before the start of one.
      final whole = RegExp(r'^/\S*$').hasMatch(text.text);
      final named = whole ? apps?.named(q.query) ?? const <TagSuggestion>[] : const <TagSuggestion>[];
      if (named.isNotEmpty && (named.any((a) => a.id == q.query.toLowerCase() && apps?.of(a.id)?.ownWord != true) || !(toolCalled?.call(q.query) ?? false))) {
        return [(label: 'Apps', items: named)];
      }
      if (RegExp(r'^/\S*$').hasMatch(text.text) && (toolCalled?.call(q.query) ?? false)) return const [];
      // "/mum": the saved things by that name, if any.
      final found = suggest(saved?.list ?? const [], q.query).take(4).toList();
      return [if (found.isNotEmpty) (label: 'Saved', items: found)];
    }
    if (tabbed && chip != 'all') return [_chipGroup(q, chip)];
    if (q.mark == '/') {
      final kind = q.kind ?? '';
      return [(label: refLabel[kind] ?? '', items: suggest(src.refs[kind] ?? const [], q.query))];
    }
    if (grouped() && q.mark == '@') {
      final words = _words;
      final found = _found;
      return _withSaveNew(q, groupTags(
        q.query,
        items: src.items,
        services: src.services,
        businesses: src.businesses,
        taskiem: taskiem,
        unlinked: found != null && words.length >= 2 && found.q == words ? found.list : const [],
        saved: saved?.list ?? const [],
      ));
    }
    return _withSaveNew(q, [
      for (final g in <TagGroup>[
        (label: '', items: suggest(q.mark == '@' ? src.businesses : src.items, q.query)),
        if (q.mark == '@' && saved != null) (label: 'Saved', items: suggest(saved!.list, q.query).take(4).toList()),
      ])
        if (g.items.isNotEmpty) g,
    ]);
  }

  /// The chip the picker shows: the one pressed, else the tag's own.
  String get chip => _chip ?? (query?.mark == '@' ? 'all' : tagChipOf(query?.kind));

  /// The picker's chips here: the tag's own, and every kind with something
  /// to offer (menus-everywhere.md §7). None for "/mum".
  List<String> chips() {
    final q = query;
    if (q == null || !tabbed || (q.mark == '/' && q.kind == null)) return const [];
    final src = sources();
    return [
      for (final k in tagChipLabels.keys)
        if (k == chip ||
            switch (k) {
              'all' => q.mark == '@',
              'saved' => (saved?.list ?? const []).isNotEmpty,
              _ => _local(k, src).isNotEmpty,
            })
          k,
    ];
  }

  /// Attach's Saved (10 December 2026): an "@" put in the box at the
  /// caret, as typing it would, on its own word, so the picker opens on
  /// the saved things (its Saved chip, where the picker tabbed with chips).
  void beginSaved() {
    final v = text.value;
    final caret = v.selection.baseOffset < 0 ? v.text.length : v.selection.baseOffset.clamp(0, v.text.length);
    final before = v.text.substring(0, caret);
    final mark = before.isEmpty || RegExp(r'[\s(]$').hasMatch(before) ? '@' : ' @';
    text.value = TextEditingValue(text: before + mark + v.text.substring(caret), selection: TextSelection.collapsed(offset: caret + mark.length));
    typed();
    if (tabbed && saved != null) pickChip('saved');
  }

  /// A chip pressed: its list, from its first six.
  void pickChip(String k) {
    if (k == chip) return;
    _chip = k;
    _more = 0;
    if (k == 'saved') saved?.want();
    _askRefs();
    onChange();
  }

  /// "/bill" and "/purchase" keep to their own kind until a chip is pressed.
  String? get _narrow => _chip == null && (query?.kind == 'bill' || query?.kind == 'purchase') ? query!.kind : null;

  /// The kinds the chip searches on the server.
  String? get _kinds => _narrow ?? tagChipKinds[chip];

  /// What a chip offers from what is on the phone.
  List<TagSuggestion> _local(String k, TagSources src) => switch (k) {
    // "@" offers every item (suppliers' too); "/product" our own.
    'product' => query?.mark == '@' ? src.items : src.refs['product'] ?? src.items,
    'service' => src.services,
    'invoice' || 'order' => src.refs[_narrow ?? k] ?? const [],
    'customer' => src.refs['customer'] ?? const [],
    'business' => src.businesses,
    'saved' => saved?.list ?? const [],
    _ => const [],
  };

  /// The server's answer for the chip and the words now, when it came.
  ({String key, List<TagSuggestion> list, String cursor})? get _served {
    final q = query;
    final f = _found2;
    return q != null && f != null && f.key == '${_narrow ?? chip}|${q.query.trim().toLowerCase()}' ? f : null;
  }

  /// One chip's list: six, and six more for each "Show more".
  TagGroup _chipGroup(TagQuery q, String k) {
    final served = _served;
    final all = served != null ? served.list : suggest(_local(k, sources()), q.query, limit: null);
    // Headed as "/invoice" heads it ("Invoices and bills", "Bills").
    return (label: refLabel[_narrow ?? k] ?? tagChipLabels[k] ?? '', items: all.take(6 * (_more + 1)).toList());
  }

  /// Whether the chip has more than it shows.
  bool get hasMore {
    final q = query;
    if (q == null || !tabbed || chip == 'all') return false;
    final served = _served;
    final all = served != null ? served.list.length : suggest(_local(chip, sources()), q.query, limit: null).length;
    return all > 6 * (_more + 1) || (served != null && served.cursor.isNotEmpty);
  }

  /// "Show more": six more, the server's next page when they run out.
  Future<void> showMore() async {
    _more++;
    onChange();
    final served = _served;
    final look = searchRefs;
    if (look == null || served == null || served.cursor.isEmpty || served.list.length >= 6 * (_more + 1) || _searching) return;
    _searching = true;
    try {
      final next = await look(query!.query.trim(), _kinds!, served.cursor);
      if (identical(_found2, served)) _found2 = (key: served.key, list: [...served.list, ...next.list], cursor: next.cursor);
    } on Object {
      offline = true;
    } finally {
      _searching = false;
    }
    onChange();
  }

  /// Invoices, orders or customers under their chip: asked of the server
  /// for the words typed, a moment after the last key.
  void _askRefs() {
    _refSoon?.cancel();
    final look = searchRefs;
    final q = query;
    final kinds = _kinds;
    if (look == null || q == null || !tabbed || kinds == null) return;
    final words = q.query.trim().toLowerCase();
    final key = '${_narrow ?? chip}|$words';
    if (_found2?.key == key) return;
    _refSoon = Timer(const Duration(milliseconds: 250), () async {
      try {
        final got = await look(words, kinds, null);
        _found2 = (key: key, list: got.list, cursor: got.cursor);
        offline = false;
      } on Object {
        offline = true;
      }
      onChange();
    });
  }

  /// Save "@mum"… under Saved, once the saved things are read and none
  /// (nor anything else offered) has the name typed.
  List<TagGroup> _withSaveNew(TagQuery q, List<TagGroup> groups) {
    final name = q.query.toLowerCase();
    final picks = saved;
    if (q.mark != '@' || onSaveNamed == null || picks == null || !picks.loaded || !picks.complete || !RegExp(r'^[a-z0-9][a-z0-9_-]{0,31}$').hasMatch(name)) return groups;
    if (picks.list.any((s) => s.name.toLowerCase() == name) || groups.any((g) => g.items.any((s) => s.name.toLowerCase() == name))) return groups;
    final row = TagSuggestion(kind: 'save-new', id: 'save-new:$name', name: name, sub: 'Save something by this name');
    final i = groups.indexWhere((g) => g.label == 'Saved');
    if (i < 0) return [...groups, (label: 'Saved', items: [row])];
    return [for (var j = 0; j < groups.length; j++) j == i ? (label: groups[j].label, items: [...groups[j].items, row]) : groups[j]];
  }

  /// What Enter would take: the first; the Taskiem row only when "Taskiem"
  /// is what is being typed.
  TagSuggestion? first(List<TagGroup> groups) {
    final q = query;
    return [for (final g in groups) ...g.items]
        .where((s) => s.kind != 'save-new' && (s.kind != 'taskiem' || (q != null && q.query.isNotEmpty && 'taskiem'.startsWith(q.query.toLowerCase()))))
        .firstOrNull;
  }

  void pick(TagSuggestion s) {
    final q = query;
    if (q == null) return;
    final explored = s.explore;
    if (explored != null) {
      // Not linked: its card, with Connect; the words stay as typed.
      query = null;
        onChange();
      onExplore?.call(explored);
      return;
    }
    if (s.kind == 'app' || s.kind.startsWith('app-')) {
      final a = s.kind == 'app' ? apps?.of(s.id) : null;
      if (a != null && a.added && !a.ownWord && !a.barred) {
        // What it does, next.
        text.value = TextEditingValue(text: '/${a.handle} ', selection: TextSelection.collapsed(offset: a.handle.length + 2));
        typed();
        return;
      }
      _picking = true;
      text.clear();
      _picking = false;
      query = null;
      onChange();
      onApp?.call(a, s.words ?? '/${s.id}');
      return;
    }
    final say = onSmarto;
    if (smarto && say != null) {
      _picking = true;
      text.clear();
      _picking = false;
      query = null;
      onChange();
      say(s.words ?? '/smarto');
      return;
    }
    final v = text.value;
    final caret = v.selection.baseOffset < 0 ? v.text.length : v.selection.baseOffset;
    // Where what was typed for it ends: the mark, "invoice " for "/", the words.
    final head = q.mark == '/' ? RegExp(r'^[a-z]+[/ ]', caseSensitive: false).firstMatch(v.text.substring(q.start + 1))?.end ?? 0 : 0;
    final end = q.start + 1 + head + q.query.length;
    // A saved text's words in place of what was typed, to change before
    // sending; any other saved thing as its @name, which the words carry.
    final body = s.body;
    final attach = onAttachSaved;
    if (s.kind == 'saved' && s.fileName != null && attach != null) {
      final out = insertWords(v.text, q, caret < end ? end : caret, '');
      _picking = true;
      text.value = TextEditingValue(text: out.text, selection: TextSelection.collapsed(offset: out.caret));
      _picking = false;
      query = null;
        onChange();
      attach(s);
      return;
    }
    final named = onSaveNamed;
    if (s.kind == 'save-new' && named != null) {
      final out = insertWords(v.text, q, caret < end ? end : caret, '');
      _picking = true;
      text.value = TextEditingValue(text: out.text, selection: TextSelection.collapsed(offset: out.caret));
      _picking = false;
      query = null;
        onChange();
      named(s.name);
      return;
    }
    final share = onShareSaved;
    if (s.kind == 'saved' && body == null && share != null) {
      final out = insertWords(v.text, q, caret < end ? end : caret, '');
      _picking = true;
      text.value = TextEditingValue(text: out.text, selection: TextSelection.collapsed(offset: out.caret));
      _picking = false;
      query = null;
        onChange();
      share(s);
      return;
    }
    final next = s.kind == 'saved' && body != null ? insertWords(v.text, q, caret < end ? end : caret, body) : insertTag(v.text, q, caret < end ? end : caret, s.tagName, kind: s.kind);
    if (s.kind != 'saved' || body == null) _named.add(s.tagName);
    if (s.kind != 'taskiem' && (s.kind != 'saved' || (savedAsTags && body == null))) picked.add(s);
    _picking = true;
    text.value = TextEditingValue(text: next.text, selection: TextSelection.collapsed(offset: next.caret));
    _picking = false;
    query = null;
    onChange();
  }

  /// A sentence started in the box by a card's button ("Send ₦| to @ade"),
  /// the caret between: [name] is one it names, not a search.
  void start(String before, String after, String name) {
    // The message half written waits, its picks with it, till this one is
    // sent or cleared. One started over another just takes its place.
    if (!_started && text.text.trim().isNotEmpty) {
      _waits = (words: text.text, picked: [...picked]);
      picked.clear();
    }
    _started = true;
    _back?.cancel();
    _named.add(name);
    _picking = true;
    text.value = TextEditingValue(text: before + after, selection: TextSelection.collapsed(offset: before.length));
    _picking = false;
    query = null;
    onChange();
  }

  ({String words, List<TagSuggestion> picked})? _waits, _given;

  /// The box holds a sentence a card's button started.
  bool _started = false;
  Timer? _back;

  /// The message half written when a card's sentence took the box.
  String? get waiting => _waits?.words;

  /// The box emptied, sent or cleared: the message that waits comes back,
  /// a moment after, so a Delete still held does not eat it.
  void _emptied(String now) {
    if (now.isNotEmpty) return;
    _started = false;
    if (_waits == null) return;
    _back?.cancel();
    _back = Timer(const Duration(milliseconds: 400), () {
      final w = _waits;
      if (w == null || text.text.isNotEmpty) return;
      _waits = null;
      _given = w;
      picked.addAll(w.picked);
      _picking = true;
      putWords(text, w.words);
      _picking = false;
      query = null;
      onChange();
    });
  }

  /// The sentence was not sent after all, and the message that waited, put
  /// back, is as it was: it waits again, and the box is free (true).
  bool waitAgain() {
    final g = _given;
    if (g == null || text.text != g.words) return false;
    _waits = g;
    _given = null;
    _started = true;
    picked.clear();
    return true;
  }

  /// What the message sends of its tags, and the picks forgotten (kept in
  /// [taken], to give back if the message does not go).
  List<SendLinkMessageRequestMentionsItem> take(String words) {
    final out = tagRefs(words, picked);
    taken = [...picked];
    picked.clear();
    return out;
  }

  /// The picks of the last message taken.
  List<TagSuggestion> taken = const [];

  /// A message not sent after all: its picks back, with its words.
  void giveBack() {
    picked
      ..clear()
      ..addAll(taken);
  }

  /// Whether "/" is picking a thing to tag (a document, or a saved thing
  /// that has the name typed), not a tool.
  bool get tagging {
    final q = query;
    if (q == null || q.mark != '/') return false;
    return q.kind != null || groups().isNotEmpty;
  }

  /// What may be typed next, faint after the mark in the message box.
  String get ghost {
    final q = query;
    if (q == null || q.query.isNotEmpty || smarto) return '';
    if (q.mark == '#') {
      final whose = priceList?.call().whose ?? '';
      return whose.isEmpty ? 'a product' : (whose == 'Yours' ? 'from your price list' : 'from their price list');
    }
    if (inApp) return 'what to do';
    if (!tabbed) return q.mark == '@' ? (sources().businesses.isEmpty ? 'something saved' : 'a business') : 'its name';
    return switch (chip) {
      'all' => 'things and businesses',
      'invoice' || 'order' => 'its number',
      'customer' => 'a customer',
      'product' => 'a product',
      'service' => 'a service',
      'business' => 'a business',
      _ => 'its name',
    };
  }

  /// The list's place, put just above the box: it floats over the chat from
  /// there, nothing in the chat moving. Nothing with [shown] false (a tool
  /// in the box).
  Widget anchor(BuildContext context, {bool shown = true}) => OverBox(child: shown ? _list() : null);

  Widget? _list() {
    final q = query;
    if (q == null) return null;
    final now = groups();
    final none = now.every((g) => g.items.isEmpty);
    if (tabbed) {
      // Empty under the tag's own words with no tabs to try: nothing shown.
      if (hidden(now) || (none && chips().length < 2)) return null;
      return TagPicker(
        query: q.query,
        groups: now,
        first: first(now),
        onPick: pick,
        onParts: openParts,
        opened: opened,
        chips: chips(),
        chip: chip,
        onChip: pickChip,
        more: hasMore ? showMore : null,
        offline: offline && tagChipKinds.containsKey(chip),
      );
    }
    if (none) return null;
    // Only saved things to offer (a chat with no one else to name).
    final onlySaved = now.every((g) => g.items.every((s) => s.kind == 'saved' || s.kind == 'save-new'));
    return TagPicker(
      query: q.query,
      groups: now,
      first: first(now),
      onPick: pick,
      onParts: openParts,
      opened: opened,
      mark: q.mark,
      label: smarto ? 'Smarto' : inApp || now.every((g) => g.label == 'Apps') ? 'Apps' : onlySaved ? 'Saved things' : (q.mark == '@' ? 'Businesses to mention' : (q.mark == '/' ? 'Things to tag' : 'Items to mention')),
      head: q.mark == '#' ? (priceList?.call() ?? (title: 'Products', whose: '')) : null,
    );
  }
}
