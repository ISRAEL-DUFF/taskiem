// A storefront's other pages and their items on the phone (shopping plan
// P7; web/src/pages/FrontItems.tsx, OptionsEditor.tsx and FoodHours.tsx
// LineNotesCard): the pages that have a list (a Food menu, a Shop page,
// rentals, classes…), a page's items with whether each shows, and an
// item's own page: its name, price, words and category, and its groups of
// choices (a size; extras that take any number, or up to a number, each
// adding to the price). A Food or Shop page's "Notes on items" lets
// customers add a note to each item. Each saves through the same API as
// the web's pages.

import 'dart:async';
import 'dart:convert' show jsonEncode;

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show TkFormRow, TkMoneyField, TkStepper, TkSwitch, errorWords, nairaKobo, nairaText;
import '../kit/kit.dart';
import '../kit/list.dart' show TkSearchBox;
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure, pickOneOf;
import 'composer.dart' show Pickers;
import 'product_form.dart' show ProductPhotos;
import 'products_page.dart' show ProductPhoto;
import 'words.dart' show naira;

const frontsApi = '/v1/storefront/fronts';

/// The most groups of choices an item has, and choices in a group
/// (storefront.OptionsCell; web/src/lib/fronts.ts).
const maxOptionGroups = 5;
const maxOptionChoices = 10;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map>().map((m) => m.cast<String, dynamic>()).toList();
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};
String _str(Object? v) => v as String? ?? '';
int? _int(Object? v) => v is int ? v : (v is num ? v.round() : null);

/// Whether customers may add a note to each item of a front: on for a
/// Food page unless turned off, off for a Shop page until turned on
/// (storefront.LineNotes).
bool frontNotesOn(Map<String, dynamic> front) {
  final s = _map(front['settings']);
  return switch (_str(front['kind'])) {
    'food' => s['notes'] != false,
    'shop' => s['notes'] == true,
    _ => false,
  };
}

/// Whether a front has the Notes on items setting.
bool frontTakesNotes(Map<String, dynamic> front) => const {'food', 'shop'}.contains(_str(front['kind']));

/// The item's photo through the API, at its small size, or null.
String? frontItemPhoto(Map<String, dynamic> item) {
  final img = _map(item['photo']);
  final u = img['320'] ?? img['800'] ?? img['2000'];
  return u is String ? '/v1/storefront/image?src=${Uri.encodeQueryComponent(u)}' : null;
}

/// An item's line: its price and how many groups of choices it has.
String frontItemLine(Map<String, dynamic> item) {
  final kobo = _int(item['price_kobo']);
  final groups = _maps(item['options']).length;
  return [
    if (kobo != null) naira(kobo),
    if (groups == 1) '1 group of choices' else if (groups > 1) '$groups groups of choices',
    if (kobo == null && groups == 0 && _str(item['category']).isNotEmpty) _str(item['category']),
  ].join(' · ');
}

/// Saves a front's Notes on items at once; answers the front as saved.
Future<Map<String, dynamic>> saveFrontNotes(Auth auth, Map<String, dynamic> front, bool on) async {
  final settings = {..._map(front['settings']), 'notes': on};
  await auth.transport.send('PATCH', '$frontsApi/${_str(front['id'])}', body: {'settings': settings});
  return {...front, 'settings': settings};
}

// --- the pages ---

/// The storefront's pages with a list of items (its home page's are its
/// products), each opening its items.
class FrontsPage extends StatefulWidget {
  const FrontsPage({super.key, required this.auth, this.backLabel = 'Back'});
  final Auth auth;
  final String backLabel;

  @override
  State<FrontsPage> createState() => _FrontsPageState();
}

class _FrontsPageState extends State<FrontsPage> {
  List<Map<String, dynamic>>? _fronts;
  Map<String, String> _kinds = const {};
  String? _error;

  /// The shop's own page (its items are Products): its Notes on items.
  Map<String, dynamic>? _home;
  bool _homeBusy = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = _map(await widget.auth.transport.send('GET', frontsApi));
      if (!mounted) return;
      setState(() {
        _kinds = {for (final k in _maps(r['kinds'])) _str(k['name']): _str(k['title'])};
        final all = _maps(r['fronts']);
        _home = all.where((f) => _str(f['slug']).isEmpty && frontTakesNotes(f)).firstOrNull;
        _fronts = [
          for (final f in all)
            if (_str(f['slug']).isNotEmpty && f['table_id'] != null && _str(f['kind']) != 'one-product') f,
        ];
        _error = null;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _homeNotes(bool on) async {
    final home = _home;
    if (home == null) return;
    setState(() => _homeBusy = true);
    try {
      final f = await saveFrontNotes(widget.auth, home, on);
      if (!mounted) return;
      setState(() => _home = f);
      showTkToast(context, on ? 'Customers can add a note' : 'Notes turned off');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _homeBusy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final fronts = _fronts;
    final home = _home;
    return TkPageScreen(
      title: 'Other pages',
      backLabel: widget.backLabel,
      onRefresh: _load,
      children: [
        if (fronts == null && _error != null) TkSection(empty: _error, children: const []),
        if (fronts == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading your pages…'),
        if (fronts != null)
          TkSection(
            empty: 'No other pages yet. Add a menu or a page of rentals on the web.',
            children: [
              for (final f in fronts)
                TkListRow(
                  key: ValueKey('front ${_str(f['id'])}'),
                  title: _str(f['name']),
                  titleLines: 2,
                  sub: [
                    if ((_kinds[_str(f['kind'])] ?? '').isNotEmpty) _kinds[_str(f['kind'])]!,
                    switch (_int(f['items']) ?? 0) {
                      1 => '1 item',
                      final n => '$n items',
                    },
                    if (f['enabled'] != true) 'Off',
                  ].join(' · '),
                  icon: 'b-store',
                  onTap: () async {
                    await tkPush<void>(context, FrontItemsPage(auth: widget.auth, front: f));
                    if (mounted) unawaited(_load());
                  },
                ),
            ],
          ),
        // The shop's own page: its items are Products, its Notes on items
        // here (as the web's fronts page has it).
        if (fronts != null && home != null)
          TkSection(
            title: 'Your shop’s own page',
            inset: 56,
            children: [
              TkListRow(
                title: 'Notes on items',
                titleLines: 2,
                sub: 'A note on each item, as “Gift wrap”',
                subLines: 2,
                icon: 'b-note',
                chevron: false,
                trailing: TkSwitch(label: 'Notes on items on your shop’s own page', on: frontNotesOn(home), onChanged: _homeBusy ? null : (v) => unawaited(_homeNotes(v))),
              ),
            ],
          ),
      ],
    );
  }
}

// --- a page's items ---

/// A front's items: a search once there are many, the items in their
/// categories with whether each shows (saved at once, with Undo), and a
/// Food or Shop page's Notes on items.
class FrontItemsPage extends StatefulWidget {
  const FrontItemsPage({super.key, required this.auth, required this.front, this.pickers = const Pickers()});
  final Auth auth;
  final Map<String, dynamic> front;

  /// How a photo is chosen (tests give their own).
  final Pickers pickers;

  @override
  State<FrontItemsPage> createState() => _FrontItemsPageState();
}

class _FrontItemsPageState extends State<FrontItemsPage> {
  late Map<String, dynamic> _front = widget.front;
  List<Map<String, dynamic>>? _items;
  Map<String, bool> _takes = const {};
  String? _error;
  bool _notesBusy = false;
  final _search = TextEditingController();

  /// The items whose show or hide is being saved: their switches wait.
  final Set<String> _saving = {};

  String get _id => _str(_front['id']);
  String get _base => '$frontsApi/$_id/items';

  @override
  void initState() {
    super.initState();
    _search.addListener(() => setState(() {}));
    unawaited(_load());
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final r = _map(await widget.auth.transport.send('GET', _base));
      if (!mounted) return;
      setState(() {
        _items = _maps(r['items']);
        _takes = {for (final e in _map(r['takes']).entries) e.key: e.value == true};
        _error = null;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _open(Map<String, dynamic>? item) async {
    final saved = await tkPush<bool>(context, FrontItemPage(auth: widget.auth, front: _front, item: item, takes: _takes, pickers: widget.pickers));
    // Saved, or left by its back arrow (its photos change at once): read
    // again; left with nothing changed, as it is.
    if (saved != false && mounted) unawaited(_load());
  }

  /// Shows or hides an item at once; Undo puts it back.
  /// Undo works after the page is left too: it is sent, with nothing to
  /// redraw.
  Future<void> _show(Map<String, dynamic> item, bool on, {bool undo = true}) async {
    final id = _str(item['id']);
    void set(bool v) {
      if (!mounted) return;
      setState(
        () => _items = [
          for (final x in _items ?? const <Map<String, dynamic>>[]) _str(x['id']) == id ? {...x, 'available': v} : x,
        ],
      );
    }

    if (mounted) setState(() => _saving.add(id));
    set(on);
    try {
      await widget.auth.transport.send('PATCH', '$_base/${Uri.encodeComponent(id)}', body: {'available': on});
      if (mounted) setState(() => _saving.remove(id));
      if (!mounted) return;
      final name = _str(item['name']);
      showTkToast(
        context,
        on ? '$name is on the page again' : '$name is hidden from the page',
        action: undo ? 'Undo' : null,
        onAction: undo ? () => unawaited(_show(item, !on, undo: false)) : null,
      );
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _saving.remove(id));
      set(!on);
      showTkToast(context, errorWords(e), error: true);
    }
  }

  Future<void> _notes(bool on) async {
    setState(() => _notesBusy = true);
    try {
      final f = await saveFrontNotes(widget.auth, _front, on);
      if (!mounted) return;
      setState(() => _front = f);
      showTkToast(context, on ? 'Customers can add a note' : 'Notes turned off');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _notesBusy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final items = _items;
    final q = _search.text.trim().toLowerCase();
    final shown = [
      for (final it in items ?? const <Map<String, dynamic>>[])
        if (q.isEmpty || _str(it['name']).toLowerCase().contains(q) || _str(it['category']).toLowerCase().contains(q)) it,
    ];
    final byCategory = <String, List<Map<String, dynamic>>>{};
    for (final it in shown) {
      byCategory.putIfAbsent(_takes['category'] == true ? _str(it['category']) : '', () => []).add(it);
    }
    final cats = byCategory.keys.toList()..sort((a, b) => a.isEmpty ? 1 : (b.isEmpty ? -1 : a.compareTo(b)));
    final name = _str(_front['name']);
    return TkPageScreen(
      title: name,
      backLabel: 'Back to Other pages',
      onRefresh: _load,
      action: items == null ? null : TkHeadButton(icon: 'b-plus', label: 'Add an item', onTap: () => unawaited(_open(null))),
      under: (items?.length ?? 0) > 8 ? TkSearchBox(controller: _search, hint: 'Search ${items!.length} items') : null,
      children: [
        if (items == null && _error != null) TkSection(empty: _error, children: const []),
        if (items == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading the items…'),
        if (items != null && items.isEmpty) TkSection(empty: 'No items yet. Add the first with +.', children: const []),
        if (items != null && items.isNotEmpty && shown.isEmpty) TkSection(empty: 'No item matches “${_search.text.trim()}”', children: const []),
        for (final c in cats)
          TkSection(
            title: c.isEmpty ? (cats.length > 1 ? 'Other' : 'Items') : c,
            count: byCategory[c]!.length,
            inset: 72,
            children: [
              for (final it in byCategory[c]!)
                TkListRow(
                  key: ValueKey('item ${_str(it['id'])}'),
                  title: _str(it['name']),
                  titleLines: 2,
                  sub: frontItemLine(it),
                  leading: ProductPhoto(
                    transport: widget.auth.transport,
                    name: _str(it['name']),
                    photo: frontItemPhoto(it),
                    faded: _takes['available'] == true && it['available'] != true,
                  ),
                  chevron: false,
                  semanticsLabel: '${_str(it['name'])}${frontItemLine(it).isEmpty ? '' : ', ${frontItemLine(it)}'}. Change it',
                  onTap: () => unawaited(_open(it)),
                  trailing: _takes['available'] == true
                      ? TkSwitch(
                          label: 'Show ${_str(it['name'])} on the page',
                          on: it['available'] == true,
                          onChanged: _saving.contains(_str(it['id'])) ? null : (v) => unawaited(_show(it, v)),
                        )
                      : null,
                ),
            ],
          ),
        if (items != null && frontTakesNotes(_front))
          TkSection(
            title: 'Customers',
            inset: 56,
            children: [
              TkListRow(
                title: 'Notes on items',
                titleLines: 2,
                sub: 'A note on each item, as “No pepper”',
                subLines: 2,
                icon: 'b-note',
                chevron: false,
                trailing: TkSwitch(label: 'Notes on items', on: frontNotesOn(_front), onChanged: _notesBusy ? null : (v) => unawaited(_notes(v))),
              ),
            ],
          ),
      ],
    );
  }
}

// --- an item ---

/// How a group's choices are taken.
enum OptionPick { one, any, most }

/// The words for each way, as the web's OptionsEditor says them.
const optionPickWords = {OptionPick.one: 'One of them', OptionPick.any: 'Any number, or none', OptionPick.most: 'Up to a number, or none'};

/// One choice as typed: its name and what it adds in naira.
class OptionChoiceForm {
  OptionChoiceForm({String name = '', String price = ''}) : name = TextEditingController(text: name), price = TextEditingController(text: price);
  final TextEditingController name;
  final TextEditingController price;

  void dispose() {
    name.dispose();
    price.dispose();
  }
}

/// One group of choices as typed.
class OptionGroupForm {
  OptionGroupForm({String name = '', this.pick = OptionPick.one, this.most = 1, List<OptionChoiceForm>? choices})
    : name = TextEditingController(text: name),
      choices = choices ?? [OptionChoiceForm(), OptionChoiceForm()];
  final TextEditingController name;
  OptionPick pick;
  int most;
  final List<OptionChoiceForm> choices;

  /// The groups of an item as the API has them (web optionForms).
  static List<OptionGroupForm> of(Object? options) => [
    for (final g in _maps(options))
      () {
        final choices = _maps(g['choices']);
        final most = _int(g['most']) ?? 0;
        return OptionGroupForm(
          name: _str(g['name']),
          pick: g['any'] != true ? OptionPick.one : (most > 0 && most < choices.length ? OptionPick.most : OptionPick.any),
          most: most > 0 ? most : 1,
          choices: [
            for (final c in choices) OptionChoiceForm(name: _str(c['name']), price: (_int(c['price_kobo']) ?? 0) > 0 ? nairaText(_int(c['price_kobo'])!) : ''),
          ],
        );
      }(),
  ];

  void dispose() {
    name.dispose();
    for (final c in choices) {
      c.dispose();
    }
  }
}

/// The groups as the API takes them (web optionsRequest).
List<Map<String, dynamic>> optionsRequest(List<OptionGroupForm> groups) => [
  for (final g in groups)
    {
      'name': g.name.text.trim(),
      if (g.pick != OptionPick.one) 'any': true,
      if (g.pick == OptionPick.most) 'most': g.most,
      'choices': [
        for (final c in g.choices) {'name': c.name.text.trim(), if ((nairaKobo(c.price.text) ?? 0) > 0) 'price_kobo': nairaKobo(c.price.text)},
      ],
    },
];

/// What is wrong with the groups typed, in plain words, or null (web
/// optionsProblem).
String? optionsProblem(List<OptionGroupForm> groups) {
  for (final g in groups) {
    final name = g.name.text.trim();
    if (name.isEmpty) return 'Give each group of choices a name, such as Size or Extras.';
    if (name.runes.length > 40) return 'A group’s name is up to 40 characters.';
    if (g.choices.isEmpty) return 'Add a choice to $name.';
    final seen = <String>{};
    for (final c in g.choices) {
      final cn = c.name.text.trim();
      if (cn.isEmpty) return 'Give each choice of $name a name.';
      if (cn.runes.length > 40) return 'A choice’s name is up to 40 characters.';
      if (!seen.add(cn.toLowerCase())) return '$cn is in $name twice.';
      if (c.price.text.trim().isNotEmpty && nairaKobo(c.price.text) == null) return 'Type what $cn adds in naira, such as 500.';
    }
    if (g.pick == OptionPick.most && (g.most < 1 || g.most >= g.choices.length)) {
      return 'Say how many of $name a customer may choose: 1 to ${g.choices.length > 1 ? g.choices.length - 1 : 1}.';
    }
  }
  return null;
}

/// An item of a front, new ([item] null) or to change: what the list
/// takes of a name, price, description, category and whether it shows,
/// and its groups of choices. Pops true once saved or removed.
class FrontItemPage extends StatefulWidget {
  const FrontItemPage({super.key, required this.auth, required this.front, required this.takes, this.item, this.pickers = const Pickers()});
  final Auth auth;
  final Map<String, dynamic> front;
  final Map<String, bool> takes;
  final Map<String, dynamic>? item;

  /// How a photo is chosen (tests give their own).
  final Pickers pickers;

  @override
  State<FrontItemPage> createState() => _FrontItemPageState();
}

class _FrontItemPageState extends State<FrontItemPage> {
  Map<String, dynamic> get _it => widget.item ?? const {};
  bool get _new => widget.item == null;
  bool _takes(String what) => widget.takes[what] == true;

  late final _name = TextEditingController(text: _str(_it['name']));
  late final _price = TextEditingController(text: _int(_it['price_kobo']) != null ? nairaText(_int(_it['price_kobo'])!) : '');
  late final _description = TextEditingController(text: _str(_it['description']));
  late final _category = TextEditingController(text: _str(_it['category']));
  late bool _available = _new || _it['available'] == true;
  late final List<OptionGroupForm> _groups = OptionGroupForm.of(_it['options']);

  /// The groups as read, to send them only once changed.
  late final String _groupsWas;
  bool _busy = false;
  String? _error;

  /// Its photos changed here: the list reads again when the page closes.
  bool _photosChanged = false;

  @override
  void initState() {
    super.initState();
    _groupsWas = jsonEncode(optionsRequest(_groups));
    for (final c in [_name, _price]) {
      c.addListener(_changed);
    }
    for (final g in _groups) {
      _watch(g);
    }
  }

  void _changed() => setState(() {});

  /// A group's and its choices' names name their buttons ("Remove Egg from
  /// Extras"): typed, the page is drawn again.
  OptionGroupForm _watch(OptionGroupForm g) {
    g.name.addListener(_changed);
    for (final c in g.choices) {
      c.name.addListener(_changed);
    }
    return g;
  }

  OptionChoiceForm _watchChoice(OptionChoiceForm c) {
    c.name.addListener(_changed);
    return c;
  }

  /// The item as it is now, for its photos.
  Future<Map<String, dynamic>?> _readItem() async {
    final r = _map(await widget.auth.transport.send('GET', _base));
    return _maps(r['items']).where((x) => _str(x['id']) == _str(_it['id'])).firstOrNull;
  }

  @override
  void dispose() {
    for (final c in [_name, _price, _description, _category]) {
      c.dispose();
    }
    for (final g in _groups) {
      g.dispose();
    }
    super.dispose();
  }

  String get _base => '$frontsApi/${_str(widget.front['id'])}/items';

  /// What changed (all of it for a new item), as the API takes it.
  Map<String, dynamic> _body() {
    final body = <String, dynamic>{};
    final name = _name.text.trim();
    if (_new || name != _str(_it['name'])) body['name'] = name;
    if (_takes('price')) {
      final kobo = nairaKobo(_price.text);
      if (kobo != null && kobo != _int(_it['price_kobo'])) body['price_naira'] = kobo / 100;
    }
    if (_takes('description') && _description.text.trim() != _str(_it['description'])) body['description'] = _description.text.trim();
    if (_takes('category') && _category.text.trim() != _str(_it['category'])) body['category'] = _category.text.trim();
    if (_takes('available') && !_new && _available != (_it['available'] == true)) body['available'] = _available;
    if (_takes('available') && _new && !_available) body['available'] = false;
    if (_takes('options') && jsonEncode(optionsRequest(_groups)) != _groupsWas) body['options'] = optionsRequest(_groups);
    return body;
  }

  String? get _problem {
    if (_name.text.trim().isEmpty) return null;
    if (_takes('price') && _price.text.trim().isNotEmpty && nairaKobo(_price.text) == null) return 'Type the price in naira, such as 2,500.';
    return _takes('options') ? optionsProblem(_groups) : null;
  }

  Future<void> _save() async {
    final problem = _problem;
    if (problem != null) return setState(() => _error = problem);
    final body = _body();
    if (body.isEmpty) {
      Navigator.of(context).pop(_photosChanged);
      return;
    }
    setState(() => (_busy = true, _error = null));
    try {
      final id = Uri.encodeComponent(_str(_it['id']));
      await widget.auth.transport.send(_new ? 'POST' : 'PATCH', _new ? _base : '$_base/$id', body: body);
      if (!mounted) return;
      showTkToast(context, _new ? '${_name.text.trim()} added' : 'Saved');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = errorWords(e)));
    }
  }

  Future<void> _remove() async {
    final name = _str(_it['name']);
    final yes = await askSure(context, title: 'Remove $name?', body: 'It goes from ${_str(widget.front['name'])}.', ok: 'Remove', danger: true);
    if (!yes || !mounted) return;
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('DELETE', '$_base/${Uri.encodeComponent(_str(_it['id']))}');
      if (!mounted) return;
      showTkToast(context, '$name removed');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) {
        setState(() => _busy = false);
        showTkToast(context, errorWords(e), error: true);
      }
    }
  }

  Future<void> _pickWay(OptionGroupForm g) async {
    final name = g.name.text.trim().isEmpty ? 'these choices' : g.name.text.trim();
    final v = await pickOneOf(
      context,
      title: 'Customers choose',
      value: g.pick.name,
      choices: [
        (OptionPick.one.name, optionPickWords[OptionPick.one]!, 'One of $name, as a size'),
        (OptionPick.any.name, optionPickWords[OptionPick.any]!, 'As extras: none, one or all'),
        if (g.choices.length > 1) (OptionPick.most.name, optionPickWords[OptionPick.most]!, 'As up to 2 sauces'),
      ],
    );
    if (v == null || !mounted) return;
    setState(() {
      g.pick = OptionPick.values.byName(v);
      if (g.most >= g.choices.length) g.most = g.choices.length > 1 ? g.choices.length - 1 : 1;
      _error = null;
    });
  }

  Widget _group(BuildContext context, int i, OptionGroupForm g) {
    final label = g.name.text.trim().isEmpty ? 'Group ${i + 1}' : g.name.text.trim();
    return TkFormGroup(
      title: 'Choices ${i + 1}',
      children: [
        TkKitField(
          label: 'Name',
          child: TkTextBox(controller: g.name, max: 40, voice: false, hint: i == 0 ? 'Size' : 'Extras'),
        ),
        TkKitField(
          label: 'Customers choose',
          field: false,
          child: TkPickBox(label: 'Customers choose from $label', shown: optionPickWords[g.pick]!, onTap: () => unawaited(_pickWay(g))),
        ),
        if (g.pick == OptionPick.most)
          TkFormRow(
            title: 'Up to',
            trailing: TkStepper(
              label: 'How many of $label a customer may choose',
              what: 'choice',
              value: g.most,
              max: g.choices.length > 1 ? g.choices.length - 1 : 1,
              onChanged: (n) => setState(() => g.most = n < 1 ? 1 : n),
            ),
          ),
        for (final (j, c) in g.choices.indexed)
          Row(
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              Expanded(
                flex: 3,
                child: TkKitField(
                  label: 'Choice ${j + 1}',
                  child: TkTextBox(controller: c.name, max: 40, voice: false, hint: j == 0 ? 'Small' : 'Large'),
                ),
              ),
              const SizedBox(width: 10),
              Expanded(
                flex: 2,
                child: TkMoneyField(label: 'Adds (₦)', controller: c.price),
              ),
              if (g.choices.length > 1)
                TkHeadButton(
                  icon: 'b-x',
                  label: 'Remove ${c.name.text.trim().isEmpty ? 'choice ${j + 1}' : c.name.text.trim()} from $label',
                  onTap: () => setState(() => g.choices.removeAt(j).dispose()),
                )
              else
                const SizedBox(width: 48),
            ],
          ),
        Wrap(
          spacing: 16,
          children: [
            if (g.choices.length < maxOptionChoices)
              TkTextButton(label: 'Add a choice', semantics: 'Add a choice to $label', onTap: () => setState(() => g.choices.add(_watchChoice(OptionChoiceForm())))),
            TkTextButton(label: 'Remove this group', semantics: 'Remove $label', danger: true, onTap: () => setState(() => _groups.removeAt(i).dispose())),
          ],
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final name = _str(_it['name']);
    return TkPageScreen(
      title: _new ? 'New item' : name,
      backLabel: 'Back to ${_str(widget.front['name'])}',
      children: [
        // Its photos, as a product's (a new item's once it is added).
        if (_takes('photo') && !_new)
          TkFormGroup(
            children: [
              ProductPhotos(
                auth: widget.auth,
                row: _str(_it['id']),
                name: _str(_it['name']),
                canEdit: true,
                pickers: widget.pickers,
                path: '$_base/${Uri.encodeComponent(_str(_it['id']))}/photo',
                read: _readItem,
                onChanged: () => _photosChanged = true,
              ),
            ],
          ),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Name',
              child: TkTextBox(controller: _name, max: 120, voice: false, hint: 'Jollof rice'),
            ),
            if (_takes('price')) TkMoneyField(label: 'Price', controller: _price),
            if (_takes('category'))
              TkKitField(
                label: 'Category',
                child: TkTextBox(controller: _category, max: 60, voice: false, hint: 'None'),
              ),
            if (_takes('description'))
              TkKitField(
                label: 'Description',
                child: TkTextBox(controller: _description, lines: 3, max: 1000),
              ),
          ],
        ),
        if (_takes('available'))
          TkSection(
            inset: 56,
            children: [
              TkListRow(
                title: 'Show on the page',
                titleLines: 2,
                sub: _available ? 'Customers can order it' : 'Hidden from customers',
                icon: 'b-eye',
                chevron: false,
                trailing: TkSwitch(label: 'Show on the page', on: _available, onChanged: _busy ? null : (v) => setState(() => _available = v)),
              ),
            ],
          ),
        if (_takes('options')) ...[
          for (final (i, g) in _groups.indexed) _group(context, i, g),
          if (_groups.length < maxOptionGroups)
            TkSection(
              title: _groups.isEmpty ? 'Choices' : null,
              inset: 56,
              children: [
                TkListRow(
                  title: _groups.isEmpty ? 'Add choices' : 'Add another group of choices',
                  titleLines: 2,
                  sub: _groups.isEmpty ? 'A size, or extras that add to the price' : '',
                  icon: 'b-plus',
                  accent: true,
                  chevron: false,
                  onTap: _busy ? null : () => setState(() => _groups.add(_watch(OptionGroupForm()))),
                ),
              ],
            ),
        ],
        if (_error != null)
          Semantics(
            liveRegion: true,
            child: Text(_error!, style: tkText(size: 14, lineHeight: 1.4, color: t.danger)),
          ),
        TkCta(label: _busy ? 'Saving…' : (_new ? 'Add this item' : 'Save'), onTap: _busy || _name.text.trim().isEmpty ? null : () => unawaited(_save())),
        if (!_new)
          Center(
            child: TkTextButton(label: 'Remove this item', danger: true, onTap: _busy ? null : () => unawaited(_remove())),
          ),
      ],
    );
  }
}
