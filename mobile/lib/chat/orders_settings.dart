// Orders settings (a busy day, phase 3; docs/spec/busy-day.md, the drawing's
// "7 · Orders settings"): auto-accept for each place, whether its
// customers see how long its orders usually take (phase 6), the stages the
// business uses between accepting and done and what it calls them, when
// its day ends and how long an order someone is on stays theirs while
// idle. Opened from the Orders tab's head by those who run the shop
// (storefront.manage); each change is saved at once. Places (phase 7,
// order_places.dart) is a row here: a one-place business keeps its
// switches on this page; with several, each place's are on its own page.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show TkSwitch, errorWords;
import '../kit/icon.dart' show TkIcon;
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/open.dart' show TkOpen, TkPine;
import '../kit/open_money.dart' show TkGoes, TkQuiet, showTkOpenSheet, tkOnLine;
import '../kit/open_settings.dart' show TkNotLoaded, showTkPickChips;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure;
import 'order_places.dart' show PlacesPage, askAutoAccept;
import 'pay_later_page.dart' show PayLaterPage, PayLaterRead, payLaterCount, readPayLater;

const orderSettingsApi = '/v1/order-settings';

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map>().map((m) => m.cast<String, dynamic>()).toList();
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

/// Whether any of the business's places accepts by itself.
bool anyAutoAccept(List<Map<String, dynamic>> places) => places.any((p) => p['auto_accept'] == true);

/// "22:00" as said: "10:00 pm"; "00:00" "12:00 am".
String dayEndWords(String hhmm) {
  final parts = hhmm.split(':');
  final h = int.tryParse(parts.first) ?? 22;
  final m = parts.length > 1 ? (int.tryParse(parts[1]) ?? 0) : 0;
  final twelve = h % 12 == 0 ? 12 : h % 12;
  return '$twelve:${m.toString().padLeft(2, '0')} ${h < 12 ? 'am' : 'pm'}';
}

/// An idle time as said: "30 minutes", "1 hour", "2 hours".
String idleWords(int minutes) => switch (minutes) {
  60 => '1 hour',
  _ when minutes > 60 && minutes % 60 == 0 => '${minutes ~/ 60} hours',
  _ => '$minutes minutes',
};

/// The day's ends offered: whole hours from 6 pm to 3 am.
const dayEnds = ['18:00', '19:00', '20:00', '21:00', '22:00', '23:00', '00:00', '01:00', '02:00', '03:00'];

/// The idle times offered, in minutes.
const idleTimes = [15, 30, 45, 60, 90, 120];

class OrdersSettingsPage extends StatefulWidget {
  const OrdersSettingsPage({super.key, required this.auth, this.backLabel = 'Back to Orders'});
  final Auth auth;
  final String backLabel;

  @override
  State<OrdersSettingsPage> createState() => _OrdersSettingsPageState();
}

class _OrdersSettingsPageState extends State<OrdersSettingsPage> {
  Map<String, dynamic>? _s;
  List<Map<String, dynamic>> _places = const [];

  /// Who can pay later; null while not read, or not for them to choose.
  PayLaterRead? _payers;
  String? _error;

  /// A place's switch being saved: its id.
  final _saving = <String>{};
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    // On its own: not read, the page is whole without it.
    final payers = widget.auth.can('link.manage') ? readPayLater(widget.auth).then<PayLaterRead?>((r) => r).catchError((Object _) => _payers) : Future<PayLaterRead?>.value();
    try {
      final r = _map(await widget.auth.transport.send('GET', orderSettingsApi));
      final who = await payers;
      if (mounted) setState(() => (_payers = who, _s = _map(r['settings']), _places = _maps(r['places']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// A place's auto-accept, saved at once; refused, the switch goes back.
  Future<void> _autoAccept(Map<String, dynamic> place, bool on) async {
    if (on && (!await askAutoAccept(context) || !mounted)) return;
    await _placeSwitch(place, 'auto_accept', on, on ? 'Auto-accept on' : 'Auto-accept off');
  }

  /// Whether a place's customers see how long its orders usually take,
  /// saved at once; refused, the switch goes back.
  Future<void> _showWait(Map<String, dynamic> place, bool on) =>
      _placeSwitch(place, 'show_wait', on, on ? 'Customers see how long it usually takes' : 'Customers see the stage only');

  /// One of a place's switches ([field]), saved at once with [said] in the
  /// toast; refused, it goes back and the server's words are said.
  Future<void> _placeSwitch(Map<String, dynamic> place, String field, bool on, String said) async {
    final id = _str(place['id']);
    if (_saving.contains(id)) return;
    final before = _places;
    setState(() {
      _saving.add(id);
      _places = [
        for (final p in _places) _str(p['id']) == id ? {...p, field: on} : p,
      ];
    });
    try {
      final r = _map(await widget.auth.transport.send('PUT', '/v1/order-places/$id', body: {field: on}));
      final places = _maps(r['places']);
      if (!mounted) return;
      setState(() {
        if (places.isNotEmpty) _places = places;
      });
      showTkToast(context, said);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _places = before);
      showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _saving.remove(id));
    }
  }

  /// Saves [change] (what is left out stays as it is); refused, the page
  /// goes back and the server's words are said.
  Future<void> _save(Map<String, dynamic> change) async {
    final s = _s;
    if (s == null || _busy) return;
    setState(() => (_busy = true, _s = {...s, ...change}));
    try {
      final r = _map(await widget.auth.transport.send('PUT', orderSettingsApi, body: change));
      final saved = _map(r['settings']);
      if (mounted && saved.isNotEmpty) setState(() => _s = {...s, ...change, ...saved});
    } on Object catch (e) {
      if (mounted) {
        setState(() => _s = s);
        showTkToast(context, errorWords(e), error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// A stage's name, changed on its sheet.
  Future<void> _rename(String field, String now, {required String title, bool empty = false}) async {
    final name = await showTkOpenSheet<String>(context, (_) => _NameSheet(title: title, name: now, empty: empty));
    if (name == null || name == now) return;
    if (field == 'working2_name' && name.trim().isEmpty) {
      // Its unfinished orders move on: said before, as no press brings
      // them back.
      final s = _s ?? const <String, dynamic>{};
      final to = s['ready_on'] != false
          ? _named(s, 'ready_name', 'Ready')
          : s['on_the_way_on'] != false
          ? _named(s, 'on_the_way_name', 'On the way')
          : _named(s, 'working_name', 'Preparing');
      if (!mounted || !await askSure(context, title: 'Stop using $now?', body: 'Unfinished orders in $now move to $to. Nobody is told.', ok: 'Stop using it', cancel: 'Keep it', icon: 'b-list') || !mounted) return;
    }
    await _save({field: name});
  }

  String _endNow(Map<String, dynamic>? s) => _str(s?['day_end']).isEmpty ? '22:00' : _str(s?['day_end']);
  int _idleNow(Map<String, dynamic>? s) => _int(s?['take_idle_minutes']) == 0 ? 30 : _int(s?['take_idle_minutes']);

  Future<void> _dayEnd() async {
    final now = _endNow(_s);
    final pick = await showTkPickChips<String>(
      context,
      title: 'The day ends at',
      sub: 'Later orders count tomorrow.',
      value: now,
      chips: [for (final e in dayEnds) (e, dayEndWords(e))],
    );
    if (pick != null && pick != now) await _save({'day_end': pick});
  }

  Future<void> _idle() async {
    final now = _idleNow(_s);
    final pick = await showTkPickChips<int>(
      context,
      title: 'Let go of an order after',
      sub: 'Left idle by whoever is on it.',
      value: now,
      chips: [for (final m in idleTimes) (m, idleWords(m))],
    );
    if (pick != null && pick != now) await _save({'take_idle_minutes': pick});
  }

  /// A stage's name as the business calls it, or its own.
  static String _named(Map<String, dynamic> s, String field, String fallback) => _str(s[field]).trim().isEmpty ? fallback : _str(s[field]).trim();

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final s = _s;
    final several = _places.length > 1;
    return TkPageScreen(
      title: 'Orders settings',
      backLabel: widget.backLabel,
      onRefresh: _load,
      hero: s == null
          ? null
          : _Road(
              stages: [
                'To accept',
                if (s['working_on'] != false) ...[_named(s, 'working_name', 'Preparing'), if (_str(s['working2_name']).trim().isNotEmpty) _str(s['working2_name']).trim()],
                if (s['ready_on'] != false) _named(s, 'ready_name', 'Ready'),
                if (s['on_the_way_on'] != false) _named(s, 'on_the_way_name', 'On the way'),
                'Done',
              ],
              line: acceptingWords(_places),
            ),
      children: [
        if (_error != null && s == null) TkNotLoaded('Couldn’t load your settings', why: _error!, onTry: _load),
        if (s == null && _error == null) const TkLoading(rows: 4, label: 'Loading your settings…'),
        if (s != null) ...[
          // Several places: each one's switches are on its own page, so the
          // way to them comes first; with one it is only how to add another.
          if (several) _placesSection(),
          if (_places.length == 1) _autoSection(),
          if (_payers case final who? when who.later.isNotEmpty || who.now.isNotEmpty) _payLaterSection(who),
          if (_places.length == 1) _waitSection(),
          _stagesSection(context, s),
          _daySection(context, s),
          if (!several) _placesSection(),
        ],
      ],
    );
  }

  /// Places: the way to add a second, and to each place's own page.
  Widget _placesSection() {
    final n = _places.length;
    return TkSection(
      title: 'Places',
      inset: 56,
      children: [
        TkListRow(
          title: 'Places',
          titleLines: 3,
          sub: n > 1 ? '$n places · each has its own switches' : 'Add a branch or pickup point',
          subLines: 3,
          icon: 'b-store',
          trailing: const TkGoes(),
          onTap: () => unawaited(_openPlaces()),
        ),
      ],
    );
  }

  /// Who gets the goods first and pays after, on its own page.
  Widget _payLaterSection(PayLaterRead who) => TkSection(
    title: 'Paying later',
    inset: 56,
    children: [
      TkListRow(
        title: 'Who can pay later',
        titleLines: 2,
        sub: payLaterCount(who.later),
        subLines: 3,
        icon: 'b-clock',
        trailing: const TkGoes(),
        onTap: () async {
          await tkPush<void>(context, PayLaterPage(auth: widget.auth));
          if (mounted) await _load();
        },
      ),
    ],
  );

  Future<void> _openPlaces() async {
    await tkPush<void>(context, PlacesPage(auth: widget.auth));
    if (mounted) await _load();
  }

  /// One row per place; a one-place business never sees its place's name.
  Widget _autoSection() {
    final one = _places.length == 1;
    return TkSection(
      title: 'Accepting',
      inset: 56,
      children: [
        for (final p in _places)
          () {
            final on = p['auto_accept'] == true;
            final name = one ? 'Accept every order by itself' : _str(p['name']);
            return TkListRow(
              key: ValueKey('place ${_str(p['id'])}'),
              title: name,
              titleLines: 3,
              sub: on ? 'Customers and businesses' : 'Every order waits for someone',
              subLines: 4,
              icon: 'b-bolt',
                trailing: TkSwitch(
                label: one ? 'Accept every order by itself' : 'Accept every order at $name by itself',
                on: on,
                onChanged: _saving.contains(_str(p['id'])) ? null : (v) => unawaited(_autoAccept(p, v)),
              ),
            );
          }(),
        if (_places.any((p) => p['auto_accept'] == true)) const Padding(padding: EdgeInsets.only(top: 14), child: TkQuiet(businessWaitsWords)),
      ],
    );
  }

  /// What customers see on their order card: how long the place's orders
  /// usually take, a row per place (one place: no name).
  Widget _waitSection() {
    final one = _places.length == 1;
    return TkSection(
      title: 'Customers',
      inset: 56,
      children: [
        for (final p in _places)
          () {
            final on = p['show_wait'] == true;
            final name = one ? 'Show how long orders usually take' : _str(p['name']);
            return TkListRow(
              key: ValueKey('wait ${_str(p['id'])}'),
              title: name,
              titleLines: 3,
              sub: on ? 'On: their order says how long it usually takes' : 'Off: customers see the stage only',
              subLines: 4,
              icon: 'b-eye',
                trailing: TkSwitch(
                label: one ? 'Show how long orders usually take' : 'Show how long orders at $name usually take',
                on: on,
                onChanged: _saving.contains(_str(p['id'])) ? null : (v) => unawaited(_showWait(p, v)),
              ),
            );
          }(),
      ],
    );
  }

  Widget _stage(BuildContext context, {required String name, required String sub, required String icon, required bool on, required String onField, required String nameField, required String what}) =>
      TkListRow(
        title: name,
        titleLines: 3,
        sub: sub,
        // The whole row renames it; said where it can be seen.
        subEnd: 'Rename',
        subEndColor: TkLook.of(context).accent,
        subLines: 4,
        icon: icon,
        merge: false,
        semanticsLabel: 'Rename $name',
        onTap: _busy ? null : () => unawaited(_rename(nameField, name, title: 'Name the $what stage')),
        trailing: TkSwitch(label: 'Use $name', on: on, onChanged: _busy ? null : (v) => unawaited(_save({onField: v}))),
      );

  Widget _stagesSection(BuildContext context, Map<String, dynamic> s) {
    final working = s['working_on'] != false;
    final second = _str(s['working2_name']).trim();
    final workingName = _named(s, 'working_name', 'Preparing');
    void name2() => unawaited(_rename('working2_name', second, title: 'Second step after $workingName', empty: true));
    return TkSection(
      title: 'Stages you use',
      inset: 56,
      children: [
        _stage(
          context,
          name: workingName,
          sub: working ? 'After accepting' : 'Not used',
          icon: 'b-box',
          on: working,
          onField: 'working_on',
          nameField: 'working_name',
          what: 'working',
        ),
        if (working && second.isEmpty)
          TkListRow(
            title: 'Add a second step',
            titleLines: 3,
            sub: 'After $workingName, such as Sewing',
            subLines: 4,
            icon: 'b-plus',
            accent: true,
            semanticsLabel: 'Second step: none. Add one',
            onTap: _busy ? null : name2,
          ),
        if (working && second.isNotEmpty)
          TkListRow(
            title: second,
            titleLines: 3,
            sub: 'Second step',
            subEnd: 'Change',
            subEndColor: TkLook.of(context).accent,
            subLines: 4,
            icon: 'b-list',
            semanticsLabel: 'Second step: $second. Change it',
            onTap: _busy ? null : name2,
          ),
        _stage(
          context,
          name: _named(s, 'ready_name', 'Ready'),
          sub: s['ready_on'] != false ? 'For pickup or a rider' : 'Not used',
          icon: 'b-check-ring',
          on: s['ready_on'] != false,
          onField: 'ready_on',
          nameField: 'ready_name',
          what: 'ready',
        ),
        _stage(
          context,
          name: _named(s, 'on_the_way_name', 'On the way'),
          sub: s['on_the_way_on'] != false ? 'Out for delivery' : 'Not used',
          icon: 'b-truck',
          on: s['on_the_way_on'] != false,
          onField: 'on_the_way_on',
          nameField: 'on_the_way_name',
          what: 'on the way',
        ),
      ],
    );
  }

  Widget _daySection(BuildContext context, Map<String, dynamic> s) {
    final end = dayEndWords(_endNow(s)), idle = idleWords(_idleNow(s));
    final accent = TkLook.of(context).accent;
    return TkSection(
      title: 'Your day',
      inset: 56,
      children: [
        TkListRow(
          title: 'The day ends at',
          titleLines: 3,
          sub: 'Later orders count tomorrow',
          subLines: 4,
          icon: 'b-moon',
          amount: end,
          amountColor: accent,
          semanticsLabel: 'The day ends at $end. Change it',
          onTap: _busy ? null : () => unawaited(_dayEnd()),
        ),
        TkListRow(
          title: 'Let go of an order after',
          titleLines: 3,
          sub: 'Left idle by whoever is on it',
          subLines: 4,
          icon: 'b-clock',
          amount: idle,
          amountColor: accent,
          semanticsLabel: 'Let go of an order after $idle. Change it',
          onTap: _busy ? null : () => unawaited(_idle()),
        ),
      ],
    );
  }
}

/// Under a switch that accepts every order by itself: which orders of
/// businesses still wait (orderSettings.ts).
const businessWaitsWords =
    'A business’s order still waits for you when it goes over its limit, suggests another price, has an item with no price, or asks for more than you have left.';

/// Whether orders wait to be accepted or are at once, over all of the
/// business's [places].
String acceptingWords(List<Map<String, dynamic>> places) {
  final by = places.where((p) => p['auto_accept'] == true).length;
  if (by == 0) return 'Every order waits for someone to accept it.';
  return by == places.length ? 'Orders are accepted the moment they come in.' : 'Accepted by itself at $by of your ${places.length} places.';
}

/// On the green, the way an order goes here: each stage by the business's
/// own name for it, the ones it chooses bright between To accept and Done,
/// and whether an order waits to be accepted ([line]).
class _Road extends StatelessWidget {
  const _Road({required this.stages, required this.line});
  final List<String> stages;
  final String line;

  @override
  Widget build(BuildContext context) {
    final small = tkText(size: 15, lineHeight: 1.4, color: TkPine.soft);
    final last = stages.length - 1;
    bool own(int i) => i > 0 && i < last;
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 12, 20, 26),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text('How an order moves here', style: small),
          const SizedBox(height: 8),
          Semantics(
            label: stages.join(', then '),
            excludeSemantics: true,
            child: Wrap(
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: 8,
              runSpacing: 5,
              children: [
                for (final (i, s) in stages.indexed)
                  Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Flexible(child: Text(s, style: tkOpenType(s, size: 23, lineHeight: 1.25, color: own(i) ? TkPine.white : TkPine.soft))),
                      if (i < last) const Padding(padding: EdgeInsets.only(left: 8), child: TkIcon('chevron', size: 17, stroke: 2, color: TkPine.soft)),
                    ],
                  ),
              ],
            ),
          ),
          const SizedBox(height: 15),
          ExcludeSemantics(
            child: Row(
              children: [
                for (var i = 0; i <= last; i++) ...[
                  if (i > 0) const SizedBox(width: 5),
                  Expanded(
                    child: AnimatedContainer(
                      duration: const Duration(milliseconds: 200),
                      height: 7,
                      decoration: BoxDecoration(color: own(i) ? tkLookOpenPine.limeInk : TkPine.white.withValues(alpha: 0.28), borderRadius: BorderRadius.circular(9)),
                    ),
                  ),
                ],
              ],
            ),
          ),
          const SizedBox(height: 14),
          Text(line, style: small),
        ],
      ),
    );
  }
}

/// A stage's name, typed: 1 to 30 letters ([empty] allows none, for the
/// second step).
class _NameSheet extends StatefulWidget {
  const _NameSheet({required this.title, required this.name, this.empty = false});
  final String title;
  final String name;
  final bool empty;

  @override
  State<_NameSheet> createState() => _NameSheetState();
}

class _NameSheetState extends State<_NameSheet> {
  late final _name = TextEditingController(text: widget.name);

  @override
  void initState() {
    super.initState();
    _name.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  String get _typed => _name.text.trim();
  bool get _fits => _typed.length <= 30 && (widget.empty || _typed.isNotEmpty);

  @override
  Widget build(BuildContext context) {
    final remove = widget.empty && widget.name.isNotEmpty;
    return TkFormSheet(
      title: widget.title,
      fit: true,
      action: 'Save',
      onAction: _fits ? () => Navigator.of(context).pop(_typed) : null,
      second: remove ? 'Remove' : 'Cancel',
      secondDanger: remove,
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(remove ? '' : null),
      children: [
        tkOnLine(
          TkKitField(
            label: 'Name',
            count: '${_typed.length} / 30',
            child: TkTextBox(controller: _name, max: 30, voice: false, autofocus: true, title: 25, hint: widget.empty ? 'Sewing' : null),
          ),
        ),
      ],
    );
  }
}
