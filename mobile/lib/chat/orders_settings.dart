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
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField, showTkSheet;
import 'approve.dart' show TkTextBox;
import 'groups.dart' show pickOneOf;
import 'order_places.dart' show PlacesPage;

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
  const OrdersSettingsPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<OrdersSettingsPage> createState() => _OrdersSettingsPageState();
}

class _OrdersSettingsPageState extends State<OrdersSettingsPage> {
  Map<String, dynamic>? _s;
  List<Map<String, dynamic>> _places = const [];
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
    try {
      final r = _map(await widget.auth.transport.send('GET', orderSettingsApi));
      if (mounted) setState(() => (_s = _map(r['settings']), _places = _maps(r['places']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// A place's auto-accept, saved at once; refused, the switch goes back.
  Future<void> _autoAccept(Map<String, dynamic> place, bool on) => _placeSwitch(place, 'auto_accept', on, on ? 'Auto-accept on' : 'Auto-accept off');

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
    final name = await showTkSheet<String>(context, (_) => _NameSheet(title: title, name: now, empty: empty));
    if (name == null || name == now) return;
    await _save({field: name});
  }

  Future<void> _dayEnd() async {
    final now = _str(_s?['day_end']).isEmpty ? '22:00' : _str(_s?['day_end']);
    final pick = await pickOneOf(
      context,
      title: 'The day ends at',
      value: now,
      choices: [for (final e in dayEnds) (e, dayEndWords(e), '')],
    );
    if (pick != null && pick != now) await _save({'day_end': pick});
  }

  Future<void> _idle() async {
    final now = _int(_s?['take_idle_minutes']);
    final pick = await pickOneOf(
      context,
      title: 'Let go of an order after',
      value: '$now',
      choices: [for (final m in idleTimes) ('$m', idleWords(m), '')],
    );
    if (pick != null && int.parse(pick) != now) await _save({'take_idle_minutes': int.parse(pick)});
  }

  @override
  Widget build(BuildContext context) {
    final s = _s;
    return TkPageScreen(
      title: 'Orders settings',
      backLabel: 'Back to Orders',
      onRefresh: _load,
      children: [
        if (_error != null && s == null) TkSection(empty: _error, children: const []),
        if (s == null && _error == null) const TkSection(empty: 'Loading…', children: []),
        if (s != null) ...[
          _placesSection(),
          // Several places: each one's switches are on its own page.
          if (_places.length == 1) _autoSection(),
          if (_places.length == 1) _waitSection(),
          _stagesSection(s),
          _daySection(s),
        ],
      ],
    );
  }

  /// Places: the way to add a second, and to each place's own page.
  Widget _placesSection() {
    final n = _places.length;
    return TkSection(
      inset: 56,
      children: [
        TkListRow(
          title: 'Places',
          titleLines: 3,
          sub: n > 1 ? '$n places' : 'Add a branch or pickup point',
          subLines: 3,
          icon: 'b-store',
          chevron: false,
          onTap: () => unawaited(_openPlaces()),
        ),
      ],
    );
  }

  Future<void> _openPlaces() async {
    await tkPush<void>(context, PlacesPage(auth: widget.auth));
    if (mounted) await _load();
  }

  /// One row per place; a one-place business never sees its place's name.
  Widget _autoSection() {
    final one = _places.length == 1;
    return TkSection(
      title: 'Auto-accept',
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
              sub: on ? 'Every order is accepted the moment it comes in' : 'Every order waits for someone',
              subLines: 4,
              icon: 'b-bolt',
              chevron: false,
              trailing: TkSwitch(
                label: one ? 'Accept every order by itself' : 'Accept every order at $name by itself',
                on: on,
                onChanged: _saving.contains(_str(p['id'])) ? null : (v) => unawaited(_autoAccept(p, v)),
              ),
            );
          }(),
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
              chevron: false,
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

  Widget _stage({required String name, required String sub, required String icon, required bool on, required String onField, required String nameField, required String what}) =>
      TkListRow(
        title: name,
        titleLines: 3,
        sub: sub,
        subLines: 4,
        icon: icon,
        chevron: false,
        merge: false,
        semanticsLabel: 'Rename $name',
        onTap: _busy ? null : () => unawaited(_rename(nameField, name, title: 'Name the $what stage')),
        trailing: TkSwitch(label: 'Use $name', on: on, onChanged: _busy ? null : (v) => unawaited(_save({onField: v}))),
      );

  Widget _stagesSection(Map<String, dynamic> s) {
    String named(String field, String fallback) => _str(s[field]).trim().isEmpty ? fallback : _str(s[field]);
    final working = s['working_on'] != false;
    final second = _str(s['working2_name']).trim();
    final workingName = named('working_name', 'Preparing');
    return TkSection(
      title: 'Stages you use',
      inset: 56,
      children: [
        _stage(
          name: workingName,
          sub: working ? 'After accepting' : 'Not used',
          icon: 'b-box',
          on: working,
          onField: 'working_on',
          nameField: 'working_name',
          what: 'working',
        ),
        if (working)
          TkListRow(
            title: 'Second step',
            titleLines: 3,
            sub: second.isEmpty ? 'None' : second,
            subLines: 4,
            icon: 'b-list',
            chevron: false,
            semanticsLabel: second.isEmpty ? 'Second step: none. Add one' : 'Second step: $second. Change it',
            onTap: _busy ? null : () => unawaited(_rename('working2_name', second, title: 'Second step after $workingName', empty: true)),
          ),
        _stage(
          name: named('ready_name', 'Ready'),
          sub: s['ready_on'] != false ? 'For pickup or a rider' : 'Not used',
          icon: 'b-check-ring',
          on: s['ready_on'] != false,
          onField: 'ready_on',
          nameField: 'ready_name',
          what: 'ready',
        ),
        _stage(
          name: named('on_the_way_name', 'On the way'),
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

  Widget _daySection(Map<String, dynamic> s) {
    final end = _str(s['day_end']).isEmpty ? '22:00' : _str(s['day_end']);
    final idle = _int(s['take_idle_minutes']) == 0 ? 30 : _int(s['take_idle_minutes']);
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
          amount: dayEndWords(end),
          chevron: false,
          semanticsLabel: 'The day ends at ${dayEndWords(end)}. Change it',
          onTap: _busy ? null : () => unawaited(_dayEnd()),
        ),
        TkListRow(
          title: 'Let go of an order after',
          titleLines: 3,
          sub: 'Left idle by whoever is on it',
          subLines: 4,
          icon: 'b-clock',
          amount: idleWords(idle),
          chevron: false,
          semanticsLabel: 'Let go of an order after ${idleWords(idle)}. Change it',
          onTap: _busy ? null : () => unawaited(_idle()),
        ),
      ],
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
      action: 'Save',
      onAction: _fits ? () => Navigator.of(context).pop(_typed) : null,
      second: remove ? 'Remove' : 'Cancel',
      onSecond: () => Navigator.of(context).pop(remove ? '' : null),
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Name',
              count: '${_typed.length} / 30',
              child: TkTextBox(controller: _name, max: 30, voice: false, autofocus: true, hint: widget.empty ? 'Sewing' : null),
            ),
          ],
        ),
      ],
    );
  }
}
