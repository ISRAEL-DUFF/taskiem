// Tags in a business's conversation (web/src/lib/mentions.ts,
// pricelists.ts, stock.ts, links.ts linkedLine): "@" offers things and
// businesses (with chat tools, in groups, Taskiem last), "#" the items of
// the price list with their prices; a pick puts the name in the words and a
// structured reference beside them, sent with the message; a message's
// words are drawn with its tags marked.
// "/invoice", "/order" and the like tag a document (a card under the
// words); with chat tools "@" also finds businesses not linked (Explore).
//
// Not yet: categories (picking one opens the Products tool, M5).

import '../api/api.g.dart';
import 'words.dart';

/// mentions.ts Suggestion: a thing or a business to tag.
class TagSuggestion {
  const TagSuggestion({required this.kind, required this.id, required this.name, this.sub, this.category, this.words, this.mention, this.badge, this.explore, this.savedKind, this.body, this.savedOwner, this.savedSensitive = false, this.fileName, this.fileType, this.parts, this.partOf, this.partLabel, this.amount, this.state, this.colour});

  /// A business app's: the colour of its mark (biz_apps.dart).
  final String? colour;

  /// A record's figure and its state, at the row's end ("₦1,000", "Sent").
  final String? amount;
  final String? state;

  /// A Smarto's parts (saved-smart-objects §6.2, §12): "›" opens them
  /// under it, each picked by its own @name.
  final List<SavedPart>? parts;

  /// The Smarto a part was opened under: its @name.
  final String? partOf;

  /// A part opened under its Smarto: what it is called in it ("Opay").
  final String? partLabel;

  /// What a pick writes after its mark: its name; a part picked under its
  /// Smarto, the Smarto's name and the part's label ("adeyemi opay"), as
  /// the server reads a Smarto's part (said right after its name).
  String get tagName {
    final of = partOf, label = partLabel?.trim().toLowerCase() ?? '';
    return of == null || label.isEmpty ? name : '$of $label';
  }

  /// A saved thing (kind "saved", saved objects S1): its kind, and a
  /// text's words, which a pick puts in the box in place of what was typed.
  final String? savedKind;

  /// A saved thing's: mine (the person's own) or business.
  final String? savedOwner;

  /// A saved thing that holds what is sensitive (saved.MakeCard's rule):
  /// sharing it asks first.
  final bool savedSensitive;

  /// A saved file's name and type: picked, it is attached as itself.
  final String? fileName;
  final String? fileType;
  final String? body;

  /// A short word on the right ("Invoice").
  final String? badge;

  /// A saved thing's line without its title: what it holds.
  String get hintOnly {
    final line = sub ?? '', title = words ?? '';
    return title.isNotEmpty && line.startsWith('$title · ') ? line.substring(title.length + 3) : (line == title ? '' : line);
  }

  /// A business we are not linked with, found in Explore: picking it shows
  /// its card (with Connect) rather than tagging it.
  final ExploreCard? explore;

  /// "business", "item", "service", "taskiem", or what "/" tags:
  /// "invoice", "bill", "order", "purchase", "customer".
  final String kind;

  /// The link (a business), the seller's item id, or our service's.
  final String id;
  final String name;

  /// A second line: "₦9,500 a bag", or how we trade.
  final String? sub;

  /// An item's category and words (its description): search reads both.
  final String? category;
  final String? words;

  /// What a message stores of it, priced as now.
  final LinkMention? mention;
}

/// mentions.ts TASKIEM: always offered last with chat tools.
const taskiemTag = TagSuggestion(kind: 'taskiem', id: 'taskiem', name: 'Taskiem', sub: 'Ask Taskiem to do it for you');

/// mentions.ts MentionQuery: the mark, what follows it, and where it is;
/// for "/", what is being picked.
typedef TagQuery = ({String mark, String query, int start, String? kind});

/// mentions.ts REF_LABEL: the picker's heading for what "/" picks.
const refLabel = {
  'invoice': 'Invoices and bills',
  'bill': 'Bills',
  'order': 'Orders',
  'purchase': 'Your orders to suppliers',
  'product': 'Products',
  'customer': 'Customers',
};

/// mentions.ts mentionQuery: "@" or "#" at the start or after a space or
/// "(", then up to 40 characters on the line, before the caret; or
/// "/invoice ada" ("/invoices/ada"), looked for a little further back.
///
/// With [smarto] (the Taskiem chat), "/smarto" and what follows it as the
/// whole message (saved-smart-objects.md §16): kind smarto, its query what
/// was typed after it.
TagQuery? tagQuery(String text, int caret, {bool smarto = false}) {
  final before = text.substring(0, caret.clamp(0, text.length));
  if (smarto && before.startsWith('/')) {
    final m = RegExp(r'^/(?:sm|sma|smar|smart|smarto|smartos)$|^/smartos? (.*)$', caseSensitive: false).firstMatch(before);
    if (m != null) return (mark: '/', query: m[1] ?? '', start: 0, kind: 'smarto');
  }
  for (var i = before.length - 1; i >= 0 && before.length - i <= 51; i--) {
    final ch = before[i];
    if (ch == '\n') return null;
    final after = i == 0 || RegExp(r'[\s(]').hasMatch(before[i - 1]);
    if (ch == '/' && after) {
      final m = RegExp(r'^(invoice|bill|order|purchase|product|customer)s?[/ ](.*)$', caseSensitive: false).firstMatch(before.substring(i + 1));
      if (m != null) return (mark: '/', query: m[2] ?? '', start: i, kind: m[1]!.toLowerCase());
      // "/mum": a word that names no document looks for a saved thing
      // (saved objects §15 1); "/invoice" alone stays the tool's.
      final word = before.substring(i + 1);
      if (RegExp(r'^[a-z0-9][a-z0-9_-]{0,31}$', caseSensitive: false).hasMatch(word) &&
          !RegExp(r'^(invoice|bill|order|purchase|product|customer)s?$', caseSensitive: false).hasMatch(word)) {
        return (mark: '/', query: word, start: i, kind: null);
      }
      continue;
    }
    if (before.length - i > 41) continue;
    if ((ch == '@' || ch == '#') && after) {
      return (mark: ch, query: before.substring(i + 1), start: i, kind: null);
    }
  }
  return null;
}

/// mentions.ts alreadyPicked: the words after a name picked before ("@ade
/// for groceries" once ade was picked): the message going on, not a search.
/// The name itself changed ("@ad") is one again.
bool alreadyPicked(TagQuery q, Iterable<String> names) {
  if (q.mark == '/') return false;
  final said = q.query.toLowerCase();
  return names.any((n) => said.startsWith('${n.toLowerCase()} '));
}

/// mentions.ts ranPast: two words or more after "@" that nothing offered
/// has (the Taskiem row, always offered, aside): the message ran on past a
/// name typed by hand.
bool ranPast(TagQuery q, List<TagGroup> groups) =>
    q.mark == '@' && RegExp(r'\S\s+\S').hasMatch(q.query) && groups.every((g) => g.items.every((s) => s.kind == 'taskiem'));

bool _wordStarts(String text, String q) => text.startsWith(q) || text.split(RegExp(r'\s+')).any((w) => w.startsWith(q));

/// mentions.ts suggest: a word of the name starting with the query first,
/// then the name holding it, then its category or words holding it; six
/// at most (every one with [limit] null: a chip of the picker, shown six
/// at a time).
List<TagSuggestion> suggest(List<TagSuggestion> list, String query, {int? limit = 6}) {
  final q = query.trim().toLowerCase();
  final starts = <TagSuggestion>[], holds = <TagSuggestion>[], about = <TagSuggestion>[];
  for (final s in list) {
    final n = s.name.toLowerCase();
    if (q.isEmpty || _wordStarts(n, q)) {
      starts.add(s);
    } else if (n.contains(q)) {
      holds.add(s);
    } else if ((s.category ?? '').toLowerCase().contains(q) || (s.words ?? '').toLowerCase().contains(q)) {
      about.add(s);
    }
  }
  final all = [...starts, ...holds, ...about];
  return limit == null ? all : all.take(limit).toList();
}

/// "/smarto …" as a whole message: Taskiem's own, whatever a tool is called.
bool saysSmarto(String words) => RegExp(r'^\s*/smartos?(\s|$)', caseSensitive: false).hasMatch(words);

/// What "/smarto" offers: all of them and New Smarto, then the Smartos by
/// what was typed, the one by that very name first; after add, edit or delete, the Smartos to do it to. Each
/// is said in the chat as its [TagSuggestion.words]. Nothing once a new
/// one's details are being typed.
List<TagGroup> smartoGroups(String typed, List<TagSuggestion> saved) {
  final all = [for (final s in saved) if (s.savedKind == 'smart') s];
  final m = RegExp(r'^(add|edit|delete|remove|new|open|show)(?:\s+(.*))?$', caseSensitive: false).firstMatch(typed.trimLeft());
  final verb = m?[1]?.toLowerCase() ?? '';
  if (verb == 'new') return const [];
  final rest = verb.isEmpty ? typed.trim() : (m?[2] ?? '').trim();
  final said = rest.replaceFirst('@', '').toLowerCase();
  final found = suggest(all, said, limit: null);
  final first = [...found.where((s) => s.name == said), ...found.where((s) => s.name != said)].take(5);
  List<TagSuggestion> named(String verb) => [
    for (final s in first)
      TagSuggestion(kind: 'smarto', id: s.id, name: (s.words ?? '').isEmpty ? s.name : s.words!, sub: '@${s.name}${s.hintOnly.isEmpty ? '' : ' · ${s.hintOnly}'}', words: '/smarto ${verb.isEmpty ? '' : '$verb '}${s.name}'),
  ];
  if (verb.isNotEmpty) {
    final got = named(verb == 'open' || verb == 'show' ? '' : verb);
    final label = switch (verb) { 'add' => 'Add to', 'edit' => 'Change', 'delete' || 'remove' => 'Remove', _ => 'Open' };
    return [if (got.isNotEmpty) (label: label, items: got)];
  }
  final got = named('');
  final menu = [
    if (rest.isEmpty || 'list'.startsWith(rest.toLowerCase())) const TagSuggestion(kind: 'smarto-list', id: 'smarto-list', name: 'Your Smartos', sub: 'See everyone you have saved', words: '/smarto'),
    if (rest.isEmpty || 'new'.startsWith(rest.toLowerCase())) const TagSuggestion(kind: 'smarto-new', id: 'smarto-new', name: 'New Smarto', sub: 'One name for everything about someone', words: '/smarto new'),
  ];
  return [if (menu.isNotEmpty || got.isNotEmpty) (label: 'Smarto', items: [...menu, ...got])];
}

/// A group of the "@" picker: "Products", "Services", "Businesses", or the
/// Taskiem row (no heading).
typedef TagGroup = ({String label, List<TagSuggestion> items});

/// mentions.ts groupSuggestions: things first, then businesses, then
/// Taskiem; a few of each.
List<TagGroup> groupTags(
  String query, {
  required List<TagSuggestion> items,
  required List<TagSuggestion> services,
  required List<TagSuggestion> businesses,
  required bool taskiem,
  List<TagSuggestion> unlinked = const [],
  List<TagSuggestion> saved = const [],
}) {
  final out = <TagGroup>[];
  void add(String label, List<TagSuggestion> list, int n, [List<TagSuggestion> more = const []]) {
    final got = suggest(list, query).take(n).toList();
    final names = {for (final s in got) s.name.toLowerCase()};
    final all = [...got, ...more.where((s) => !names.contains(s.name.toLowerCase())).take(3)];
    if (all.isNotEmpty) out.add((label: label, items: all));
  }

  add('Products', items, 4);
  add('Services', services, 3);
  // The person's saved things, then the business's (saved objects S1).
  add('Saved', saved, 4);
  // Found in Explore for these words: not linked, after the linked.
  add('Businesses', businesses, 4, unlinked);
  if (taskiem) out.add((label: '', items: const [taskiemTag]));
  return out;
}

/// mentions.ts insertMention: the query replaced by the picked name and a
/// space; the text and where the caret goes.
({String text, int caret}) insertTag(String text, TagQuery q, int caret, String name, {String? kind}) {
  // A thing picked with "/" is written as "#" writes an item: "#INV-0104";
  // a saved thing found with "/mum" as its "@mum". Picked under another
  // chip of the picker (menus-everywhere.md §7): a business or a saved
  // thing as "@", an invoice or an order as "#" (a customer as typed: in a
  // group "@" names a member).
  final mark = switch (kind) {
    'business' || 'saved' => '@',
    'invoice' || 'bill' || 'order' || 'purchase' => '#',
    _ => q.mark == '/' ? (q.kind == null ? '@' : '#') : q.mark,
  };
  final head = '${text.substring(0, q.start)}$mark$name ';
  return (text: head + text.substring(caret.clamp(0, text.length)), caret: head.length);
}

/// mentions.ts insertWords: the query replaced by words (a saved text's),
/// nothing of the "@" left; the text and where the caret goes.
({String text, int caret}) insertWords(String text, TagQuery q, int caret, String words) {
  final head = '${text.substring(0, q.start)}$words';
  return (text: head + text.substring(caret.clamp(0, text.length)), caret: head.length);
}

/// mentions.ts stillNamed: the picks still named in the words (a name typed
/// over is gone), once each.
List<TagSuggestion> stillNamed(String text, List<TagSuggestion> picked) {
  final lower = text.toLowerCase();
  final out = <TagSuggestion>[];
  for (final p in picked) {
    final name = p.tagName.toLowerCase();
    final named = lower.contains('@$name') || (p.kind != 'business' && lower.contains('#$name'));
    if (named && !out.any((o) => o.kind == p.kind && o.name == p.name)) out.add(p);
  }
  return out;
}

/// What a message sends of its tags (useMentions refs).
List<SendLinkMessageRequestMentionsItem> tagRefs(String text, List<TagSuggestion> picked) => [
  for (final p in stillNamed(text, picked))
    // A customer is named in words only: never sent to another business.
    if (p.kind != 'customer')
      switch (p.kind) {
        'business' => SendLinkMessageRequestMentionsItem(kind: p.kind, link: p.id),
        'service' => SendLinkMessageRequestMentionsItem(kind: p.kind, serviceId: p.id),
        'invoice' || 'bill' || 'order' || 'purchase' => SendLinkMessageRequestMentionsItem(kind: p.kind, ref: p.id),
        'saved' => SendLinkMessageRequestMentionsItem(kind: p.kind, saved: SavedShare(id: p.id, owner: p.savedOwner ?? 'business', confirm: false)),
        _ => SendLinkMessageRequestMentionsItem(kind: p.kind, itemId: p.id),
      },
];

/// mentions.ts unlinkedSuggestion: a business found in Explore, as the
/// picker lists it ("Not linked · Yaba", or where asking stands); linked
/// ones and those we blocked are not offered.
TagSuggestion? unlinkedTag(ExploreCard c) {
  final where = (c.area ?? '').isNotEmpty ? ' · ${c.area}' : '';
  final sub = switch (c.state) {
    'none' || 'ended' || 'not_accepted' => 'Not linked$where',
    'requested' => 'Not linked · you asked to link',
    'asked_us' => 'Not linked · asked you to link',
    _ => null,
  };
  return sub == null ? null : TagSuggestion(kind: 'business', id: c.business, name: c.name, sub: sub, explore: c);
}

/// refs.ts refSuggestion: a row of the "/" picker ("Ada's Kitchen · 3 Nov ·
/// ₦45,000 · overdue").
TagSuggestion refTag(ChatRef r, DateTime now, {required String Function(DateTime, DateTime) date, required String Function(String) status}) {
  // The kind starts the line, the figure and its state at the row's end
  // (the review, 22 December 2026), not a pill on every row.
  const kindWords = {'invoice': 'Invoice', 'bill': 'Bill', 'order': 'Order', 'purchase': 'Your order'};
  final sub = r.kind == 'customer'
      ? [?r.party, 'last wrote ${date(r.when, now)}']
      : [?kindWords[r.kind], ?r.party, date(r.when, now)];
  final said = (r.status ?? '').isEmpty ? null : status(r.status!);
  return TagSuggestion(
    kind: r.kind,
    id: r.id,
    name: r.name,
    sub: sub.where((x) => x.isNotEmpty).join(' · '),
    words: r.party,
    amount: r.kind == 'customer' || r.totalKobo == null ? null : naira(r.totalKobo!),
    state: r.kind == 'customer' || said == null || said.isEmpty ? null : '${said[0].toUpperCase()}${said.substring(1)}',
  );
}

/// found.ts foundSuggestion (menus-everywhere §6, g-search-saved): a
/// service, with its price and minutes, or a saved thing, by its name, kind
/// and whose it is only, as search everywhere shows them; null for a ref.
/// [kindOne] is what one of a saved kind is called ("A bank account").
TagSuggestion? foundTag(ChatRef r, {required String? Function(String kind) kindOne}) {
  if (r.kind == 'service') {
    final sub = [r.totalKobo != null ? naira(r.totalKobo!) : 'Price on the day', if ((r.minutes ?? 0) > 0) '${r.minutes} min'];
    return TagSuggestion(kind: 'service', id: r.id, name: r.name, sub: sub.join(' · '));
  }
  if (r.kind == 'saved') {
    final kind = r.savedKind == 'custom'
        ? ((r.kindName ?? '').isNotEmpty ? 'A ${r.kindName!.toLowerCase()}' : 'One of your own kinds')
        : (kindOne(r.savedKind ?? '') ?? 'A saved thing');
    return TagSuggestion(
      kind: 'saved',
      id: r.id,
      name: '@${r.name}',
      sub: '$kind · ${r.owner == 'mine' ? 'Yours' : 'The business’s'}',
      savedKind: r.savedKind,
      savedOwner: r.owner,
    );
  }
  return null;
}

/// refs.ts refSources: what each "/" word offers: "/invoice" invoices and
/// bills, "/order" orders and purchases, the rest their own.
Map<String, List<TagSuggestion>> refSources(List<TagSuggestion> list) {
  List<TagSuggestion> of(Set<String> kinds) => list.where((r) => kinds.contains(r.kind)).toList();
  return {
    'invoice': of({'invoice', 'bill'}),
    'bill': of({'bill'}),
    'order': of({'order', 'purchase'}),
    'purchase': of({'purchase'}),
    'customer': of({'customer'}),
  };
}

/// mentions.ts mentionParts: a message's words in parts, its tags marked.
List<({String text, LinkMention? tag})> tagParts(String text, List<LinkMention>? mentions) {
  if (mentions == null || mentions.isEmpty) return [(text: text, tag: null)];
  final lower = text.toLowerCase();
  final found = <({int at, int len, LinkMention m})>[];
  for (final m in mentions) {
    final tokens = m.kind == 'business' ? ['@${m.name}'] : ['#${m.name}', '@${m.name}'];
    for (final token in tokens) {
      var from = 0;
      while (true) {
        final at = lower.indexOf(token.toLowerCase(), from);
        if (at < 0) break;
        if (!found.any((f) => at < f.at + f.len && f.at < at + token.length)) found.add((at: at, len: token.length, m: m));
        from = at + token.length;
      }
    }
  }
  found.sort((a, b) => a.at.compareTo(b.at));
  final out = <({String text, LinkMention? tag})>[];
  var pos = 0;
  for (final f in found) {
    if (f.at > pos) out.add((text: text.substring(pos, f.at), tag: null));
    out.add((text: text.substring(f.at, f.at + f.len), tag: f.m));
    pos = f.at + f.len;
  }
  if (pos < text.length) out.add((text: text.substring(pos), tag: null));
  return out;
}

/// stock.ts plural: "bag" is "bags", "box" is "boxes", "tray" is "trays".
String unitPlural(String unit) {
  final l = unit.toLowerCase();
  if (RegExp(r'(s|x|ch|sh)$').hasMatch(l)) return l.endsWith('s') && !l.endsWith('ss') ? unit : '${unit}es';
  if (RegExp(r'[^aeiou]y$').hasMatch(l)) return '${unit.substring(0, unit.length - 1)}ies';
  return '${unit}s';
}

/// stock.ts quantity: "12 bags", "1 carton", "4".
String quantity(num n, String? unit) {
  final u = unit?.trim() ?? '';
  final shown = n == n.roundToDouble() ? n.toInt().toString() : n.toString();
  if (u.isEmpty) return shown;
  return '$shown ${n.abs() == 1 ? u : unitPlural(u)}';
}

/// pricelists.ts priceWords: "₦9,500 a bag · at least 2".
String priceWords(PriceItem it) {
  final parts = ['${naira(it.priceKobo)}${(it.unit ?? '').isNotEmpty ? ' a ${it.unit}' : ''}'];
  if (it.minQuantity > 1) parts.add('at least ${it.minQuantity}');
  final breaks = it.breaks ?? const [];
  if (breaks.isNotEmpty) {
    // deals.ts breakWords.
    parts.add([
      for (var i = 0; i < breaks.length; i++)
        'from ${breaks[i].minQuantity}${i == 0 && (it.unit ?? '').isNotEmpty ? ' ${breaks[i].minQuantity == 1 || it.unit!.endsWith('s') ? it.unit : '${it.unit}s'}' : ''} ${naira(breaks[i].priceKobo)}',
    ].join(' · '));
  }
  if (!it.available) parts.add('not available now');
  return parts.join(' · ');
}

/// A line with a price in it ("₦9,500 a bag · at least 2"), as a price list
/// says it: the price, what of, and the rest.
({String price, String per, String rest})? pricedLine(String? line) {
  final all = (line ?? '').split(' · ');
  for (var i = 0; i < all.length; i++) {
    final m = RegExp(r'^(₦[\d,.]+)(?: (an? .+))?$').firstMatch(all[i]);
    if (m != null) return (price: m[1]!, per: m[2] ?? '', rest: ([...all]..removeAt(i)).join(' · '));
  }
  return null;
}

/// links.ts linkedLine: "Linked · supplies you".
String linkedLine(String? role) => switch (role) {
  'supplier' => 'Linked · supplies you',
  'customer' => 'Linked · buys from you',
  'both' => 'Linked · supplies you and buys from you',
  _ => 'Linked',
};

/// refs.ts productRefs: the business's own products (not their sizes), as
/// "#" and "/product" offer them in its Taskiem chat.
List<TagSuggestion> productRefs(List<StockItem> items) => [
  for (final it in items)
    if (it.variantOf == null)
      TagSuggestion(
        kind: 'item',
        id: 'own:${it.id}',
        name: it.name,
        sub: it.priceKobo != null ? 'Yours · ${naira(it.priceKobo!)}${(it.unit ?? '').isNotEmpty ? ' a ${it.unit}' : ''}' : 'Yours · no price yet',
        category: it.category,
        words: it.description,
      ),
];


/// The picker's chips (menus-everywhere.md §7): every kind it may offer,
/// in its order, and what each is called.
const tagChipLabels = {
  'all': 'All',
  'product': 'Products',
  'service': 'Services',
  'invoice': 'Invoices',
  'order': 'Orders',
  'customer': 'Customers',
  'business': 'Businesses',
  'saved': 'Saved',
};

/// The chip "/invoice" and the like open on.
String tagChipOf(String? kind) => switch (kind) {
  'bill' => 'invoice',
  'purchase' => 'order',
  null => 'all',
  _ => kind,
};

/// The kinds a ref chip searches on the server.
const tagChipKinds = {'invoice': 'invoice,bill', 'order': 'order,purchase', 'customer': 'customer'};
