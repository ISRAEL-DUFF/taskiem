// Places (a busy day, phase 7; the founder's drawing "Places for businesses
// with several", 17 December 2026): the business's branches and pickup
// points, from Orders settings. The list, in its order (the first serves
// an area two serve; Reorder puts it in order with up and down, the main
// place too: PUT /v1/order-places {order}) (each place's address, whether
// customers collect there, the delivery areas it serves and how many work
// there; Main on the main place; where a new order goes; Staff by place;
// Add a place), a place's own page (its name and address, Customers can
// pick up here, the areas it serves, its opening hours, Accept orders by
// itself and Show customers the usual wait, its staff, Close this place)
// and Staff by place (who works which places, chosen on a sheet of round
// ticks). The Orders tab's and To make today's place chip are
// [pickOrderPlace].

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show TkSwitch, errorWords;
import '../kit/kit.dart';
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, showTkSheet;
import '../kit/hours.dart' show tkHoursSummary, tkHoursWeek;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'discover_settings.dart' show DiscoverHoursSheet;
import 'give_task.dart' show TkPillChoice;
import '../kit/open.dart' show TkOpen;
import 'groups.dart' show askSure, pickOneOf;

const orderPlacesApi = '/v1/order-places';
const orderStaffApi = '/v1/order-staff';

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map>().map((m) => m.cast<String, dynamic>()).toList();
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};
String _str(Object? v) => v as String? ?? '';
List<String> _strs(Object? v) => (v as List? ?? const []).whereType<String>().toList();

/// The main place of [places], if any.
Map<String, dynamic>? mainPlace(List<Map<String, dynamic>> places) => places.where((p) => p['main'] == true).firstOrNull;

/// Whether a staff row works at [place]: who runs the shop and who is
/// limited to none work every place.
bool worksAt(Map<String, dynamic> staff, String place) => staff['every_place'] == true || _strs(staff['places']).isEmpty || _strs(staff['places']).contains(place);

/// A place's first line: its address and whether customers collect there
/// ("12 Allen Avenue · Pickup here", "Delivery only").
String placeLine(Map<String, dynamic> p) => [
  if (_str(p['address']).trim().isNotEmpty) _str(p['address']).trim(),
  p['pickup'] == true ? 'Pickup here' : 'Delivery only',
].join(' · ');

/// A place's second line: the areas it serves and how many work there
/// ("Ikeja, Maryland · 3 staff"); [staff] null when not read.
String placeAreasLine(Map<String, dynamic> p, List<Map<String, dynamic>>? staff) {
  final zones = _strs(p['zones']);
  final n = staff?.where((s) => worksAt(s, _str(p['id']))).length;
  return [
    if (zones.isNotEmpty) zones.join(', '),
    if (n != null) '$n staff',
  ].join(' · ');
}

/// A role as said: "Owner", "Manager", "Cashier".
String roleWords(String role) => role.isEmpty ? 'Staff' : role[0].toUpperCase() + role.substring(1).replaceAll('_', ' ');

/// Where a staff member works, said: "All places", "Lekki shop, Ikeja kitchen".
String staffPlacesWords(Map<String, dynamic> s, List<Map<String, dynamic>> places) {
  final ids = _strs(s['places']);
  if (s['every_place'] == true || ids.isEmpty) return 'All places';
  final names = [
    for (final p in places)
      if (ids.contains(_str(p['id']))) _str(p['name']),
  ];
  return names.isEmpty ? 'All places' : names.join(', ');
}

/// The place chip's choice (the Orders tab, To make today): one of
/// [places], or with [all] All places (''); each with its line from
/// [lines] (its count to accept). Null when put away.
Future<String?> pickOrderPlace(BuildContext context, {required List<Map<String, dynamic>> places, required String now, bool all = false, Map<String, String> lines = const {}}) => pickOneOf(
  context,
  title: 'Place',
  value: now,
  open: TkOpen.on(context),
  choices: [
    if (all) ('', 'All places', lines[''] ?? ''),
    for (final p in places) (_str(p['id']), _str(p['name']), lines[_str(p['id'])] ?? ''),
  ],
);

/// "2 to accept", "none" for the place chip's choices.
String toAcceptWords(int n) => n == 0 ? 'none' : '$n to accept';

// --- the list ---

class PlacesPage extends StatefulWidget {
  const PlacesPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<PlacesPage> createState() => _PlacesPageState();
}

class _PlacesPageState extends State<PlacesPage> {
  List<Map<String, dynamic>>? _places;
  List<String> _zones = const [];
  List<Map<String, dynamic>>? _staff;
  String? _error;

  /// Reorder: the places as moved so far (null: not reordering).
  List<Map<String, dynamic>>? _order;
  bool _saving = false;

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  /// One place moved up ([by] -1) or down (1) in the order being made.
  void _move(int i, int by) {
    final list = [...?_order];
    final j = i + by;
    if (j < 0 || j >= list.length) return;
    final p = list.removeAt(i);
    list.insert(j, p);
    setState(() => _order = list);
  }

  /// Done: the order saved (when it changed), the server's places shown.
  Future<void> _saveOrder() async {
    final order = _order;
    final before = _places ?? const <Map<String, dynamic>>[];
    if (order == null || _saving) return;
    final ids = [for (final p in order) _str(p['id'])];
    if (ids.join(',') == [for (final p in before) _str(p['id'])].join(',')) return setState(() => _order = null);
    setState(() => _saving = true);
    try {
      final r = _map(await _auth.transport.send('PUT', orderPlacesApi, body: {'order': ids}));
      if (!mounted) return;
      final fresh = _maps(r['places']);
      setState(() => (_places = fresh.isEmpty ? order : fresh, _order = null));
      showTkToast(context, 'Places put in order');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  Future<void> _load() async {
    await Future.wait([
      () async {
        try {
          final r = _map(await _auth.transport.send('GET', '/v1/order-settings'));
          if (mounted) setState(() => (_places = _maps(r['places']), _zones = _strs(r['zones']), _error = null));
        } on Object catch (e) {
          if (mounted) setState(() => _error = errorWords(e));
        }
      }(),
      () async {
        try {
          final r = _map(await _auth.transport.send('GET', orderStaffApi));
          if (mounted) setState(() => _staff = _maps(r['staff']));
        } on Object catch (_) {
          // No counts of staff.
        }
      }(),
    ]);
  }

  Future<void> _open(Map<String, dynamic>? place) async {
    await tkPush<void>(context, PlacePage(auth: _auth, place: place, places: _places ?? const [], zones: _zones, staff: _staff));
    if (mounted) await _load();
  }

  Future<void> _staffPage() async {
    await tkPush<void>(context, StaffByPlacePage(auth: _auth));
    if (mounted) await _load();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final order = _order;
    final places = order ?? _places;
    final main = places == null ? null : mainPlace(places);
    final several = (places?.length ?? 0) > 1;
    if (order != null) return _reorder(order);
    return TkPageScreen(
      title: 'Places',
      backLabel: 'Back to Orders settings',
      onRefresh: _load,
      action: places == null ? null : TkHeadButton(icon: 'b-plus', label: 'Add a place', onTap: () => unawaited(_open(null))),
      children: [
        if (places == null && _error != null) TkSection(empty: _error, children: const []),
        if (places == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading your places…'),
        if (places != null) ...[
          TkSection(
            title: 'Where you make and hand over orders',
            inset: 56,
            trailing: several ? TkTextButton(label: 'Reorder', semantics: 'Put your places in order', onTap: () => setState(() => _order = [...places])) : null,
            children: [
              for (final p in places)
                () {
                  final second = placeAreasLine(p, _staff);
                  return TkListRow(
                    key: ValueKey('place ${_str(p['id'])}'),
                    title: _str(p['name']),
                    titleLines: 2,
                    sub: placeLine(p),
                    subLines: 2,
                    under: second.isEmpty ? null : Text(second, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                    icon: 'b-store',
                    square: TkLook.of(context).teal,
                    status: p['main'] == true ? 'Main' : null,
                    chevron: false,
                    onTap: () => unawaited(_open(p)),
                  );
                }(),
            ],
          ),
          if (several && main != null)
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 0, 20, 4),
              child: Text(
                'A new order goes to the first place that serves the customer’s area, or to the pickup point they choose. Anything else goes to ${_str(main['name'])}.',
                style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted),
              ),
            ),
          if (several)
            TkSection(
              inset: 56,
              children: [
                TkListRow(
                  title: 'Staff by place',
                  sub: 'Who sees which place’s orders',
                  icon: 'b-people',
                  square: TkLook.of(context).teal,
                  chevron: false,
                  onTap: () => unawaited(_staffPage()),
                ),
              ],
            ),
          TkCta(label: 'Add a place', onTap: () => unawaited(_open(null))),
        ],
      ],
    );
  }

  /// Reorder: the places with up and down at each, the main place too;
  /// Done saves the order, Cancel leaves it.
  Widget _reorder(List<Map<String, dynamic>> order) {
    void cancel() {
      if (!_saving) setState(() => _order = null);
    }

    // Back (the head's or the phone's) leaves the order as it was.
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (popped, _) {
        if (!popped) cancel();
      },
      child: TkPageScreen(
      title: 'Reorder places',
      backLabel: 'Back to Places',
      onBack: cancel,
      children: [
        TkSection(
          title: 'First serves an area first',
          inset: 56,
          children: [
            for (final (i, p) in order.indexed)
              TkListRow(
                key: ValueKey('order ${_str(p['id'])}'),
                title: _str(p['name']),
                titleLines: 2,
                sub: i == 0 ? 'First' : '${i + 1}${_nth(i + 1)}',
                icon: 'b-store',
                status: p['main'] == true ? 'Main' : null,
                chevron: false,
                merge: false,
                trailing: TkUpDown(
                  what: _str(p['name']),
                  onUp: _saving || i == 0 ? null : () => _move(i, -1),
                  onDown: _saving || i == order.length - 1 ? null : () => _move(i, 1),
                ),
              ),
          ],
        ),
        TkCta(label: _saving ? 'Saving…' : 'Done', waits: false, onTap: _saving ? null : () => unawaited(_saveOrder())),
        Center(child: TkTextButton(label: 'Cancel', semantics: 'Leave the order as it was', onTap: _saving ? null : cancel)),
      ],
    ),
    );
  }
}

/// "nd", "rd", "th" after a place's number in the order.
String _nth(int n) => n % 100 >= 11 && n % 100 <= 13
    ? 'th'
    : switch (n % 10) {
        1 => 'st',
        2 => 'nd',
        3 => 'rd',
        _ => 'th',
      };

// --- a place ---


/// A place's page, or a new place's ([place] null): its name and address,
/// whether customers collect there, the delivery areas it serves and its
/// hours, saved with Save; its two switches saved at once.
class PlacePage extends StatefulWidget {
  const PlacePage({super.key, required this.auth, required this.place, required this.places, required this.zones, this.staff});
  final Auth auth;
  final Map<String, dynamic>? place;
  final List<Map<String, dynamic>> places;

  /// The shop's delivery areas, which a place may serve.
  final List<String> zones;
  final List<Map<String, dynamic>>? staff;

  @override
  State<PlacePage> createState() => _PlacePageState();
}

class _PlacePageState extends State<PlacePage> {
  late Map<String, dynamic>? _place = widget.place;
  late final _name = TextEditingController(text: _str(widget.place?['name']));
  late final _address = TextEditingController(text: _str(widget.place?['address']));
  late bool _pickup = widget.place == null ? true : widget.place!['pickup'] == true;
  late final Set<String> _zones = {..._strs(widget.place?['zones'])};

  /// Its own hours (null: the shop's), and whether they were changed here.
  late Map<String, dynamic>? _hours = (widget.place?['hours'] as Map?)?.cast<String, dynamic>();
  bool _hoursChanged = false;
  bool _busy = false;
  bool _switching = false;
  String? _error;

  Auth get _auth => widget.auth;
  bool get _new => widget.place == null;
  String get _id => _str(widget.place?['id']);

  @override
  void initState() {
    super.initState();
    _name.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _name.dispose();
    _address.dispose();
    super.dispose();
  }

  Future<void> _pickHours() async {
    final hours = await showTkSheet<Map<String, dynamic>>(context, (_) => DiscoverHoursSheet(hours: _hours, crumb: _name.text.trim().isEmpty ? 'Place' : _name.text.trim()));
    if (hours != null && mounted) setState(() => (_hours = hours, _hoursChanged = true));
  }

  Future<void> _save() async {
    final name = _name.text.trim();
    if (name.isEmpty) return setState(() => _error = 'Give the place a name.');
    setState(() => (_busy = true, _error = null));
    final body = <String, dynamic>{
      'name': name,
      'address': _address.text.trim(),
      'pickup': _pickup,
      'zones': [
        for (final z in widget.zones)
          if (_zones.contains(z)) z,
      ],
      if (_hoursChanged || _new) 'hours': _hours,
    };
    try {
      await _auth.transport.send(_new ? 'POST' : 'PUT', _new ? orderPlacesApi : '$orderPlacesApi/$_id', body: body);
      if (!mounted) return;
      showTkToast(context, _new ? '$name added' : 'Saved');
      Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = errorWords(e)));
    }
  }

  /// Accept orders by itself, or Show customers the usual wait: saved at
  /// once, said in a toast; refused, it goes back.
  Future<void> _switch(String field, bool on, String said) async {
    final before = _place;
    if (before == null || _switching) return;
    setState(() => (_switching = true, _place = {...before, field: on}));
    try {
      final r = _map(await _auth.transport.send('PUT', '$orderPlacesApi/$_id', body: {field: on}));
      final fresh = _maps(r['places']).where((p) => _str(p['id']) == _id).firstOrNull;
      if (!mounted) return;
      if (fresh != null) setState(() => _place = fresh);
      showTkToast(context, said);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _place = before);
      showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _switching = false);
    }
  }

  Future<void> _close() async {
    final main = mainPlace(widget.places);
    final name = _str(widget.place?['name']);
    final yes = await askSure(
      context,
      title: 'Close $name?',
      body: main == null ? null : 'Its open orders move to ${_str(main['name'])}.',
      ok: 'Close it',
      danger: true,
      icon: 'b-store',
      cancel: 'Keep it open',
    );
    if (!yes || !mounted) return;
    setState(() => _busy = true);
    try {
      await _auth.transport.send('DELETE', '$orderPlacesApi/$_id');
      if (!mounted) return;
      showTkToast(context, '$name closed');
      Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) {
        setState(() => _busy = false);
        showTkToast(context, errorWords(e), error: true);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final place = _place;
    final main = mainPlace(widget.places);
    final week = tkHoursSummary(tkHoursWeek(_hours));
    final here = [
      for (final s in widget.staff ?? const <Map<String, dynamic>>[])
        if (s['every_place'] != true && _strs(s['places']).contains(_id)) _str(s['name']).split(' ').first,
    ];
    final title = _new ? 'New place' : _str(widget.place?['name']);
    return TkPageScreen(
      title: title,
      backLabel: 'Back to Places',
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'Name', child: TkTextBox(controller: _name, max: 80, voice: false, hint: 'Lekki shop')),
            TkKitField(label: 'Address', child: TkTextBox(controller: _address, max: 200, voice: false, hint: '4 Admiralty Way, Lekki Phase 1')),
          ],
        ),
        TkSection(
          title: 'Orders it takes',
          inset: 56,
          children: [
            TkListRow(
              title: 'Customers can pick up here',
              titleLines: 3,
              sub: 'Shown as a pickup point at checkout',
              subLines: 3,
              icon: 'b-bag',
              chevron: false,
              trailing: TkSwitch(label: 'Customers can pick up here', on: _pickup, onChanged: _busy ? null : (v) => setState(() => _pickup = v)),
            ),
            TkListRow(
              title: 'Delivery areas it serves',
              titleLines: 3,
              sub: widget.zones.isEmpty ? 'Your shop has no delivery areas yet' : 'From your delivery areas',
              subLines: 3,
              icon: 'b-truck',
              chevron: false,
              merge: false,
              under: widget.zones.isEmpty
                  ? null
                  : Padding(
                      padding: const EdgeInsets.only(top: 8),
                      child: Wrap(
                        spacing: 8,
                        runSpacing: 8,
                        children: [
                          for (final z in widget.zones)
                            TkPillChoice(
                              label: z,
                              large: true,
                              on: _zones.contains(z),
                              semantics: '$z, ${_zones.contains(z) ? 'served here' : 'not served here'}',
                              onTap: () => setState(() => _zones.contains(z) ? _zones.remove(z) : _zones.add(z)),
                            ),
                        ],
                      ),
                    ),
            ),
          ],
        ),
        TkSection(
          title: 'How it runs',
          inset: 56,
          children: [
            TkListRow(
              title: 'Opening hours',
              sub: _hours == null ? 'Your shop’s hours' : (week.isEmpty ? 'Closed every day' : week),
              subLines: 3,
              icon: 'b-clock',
              square: look.teal,
              chevron: false,
              semanticsLabel: 'Opening hours: ${_hours == null ? 'your shop’s' : (week.isEmpty ? 'closed every day' : week)}. Change them',
              onTap: _busy ? null : () => unawaited(_pickHours()),
            ),
            if (_hours != null)
              TkListRow(
                title: 'Use your shop’s hours',
                icon: 'b-store',
                square: look.teal,
                chevron: false,
                onTap: _busy ? null : () => setState(() => (_hours = null, _hoursChanged = true)),
              ),
            if (place != null) ...[
              TkListRow(
                title: 'Accept orders by itself',
                titleLines: 3,
                sub: place['auto_accept'] == true ? 'Every order is accepted the moment it comes in' : 'Every order waits for someone',
                subLines: 4,
                icon: 'b-bolt',
                chevron: false,
                trailing: TkSwitch(
                  label: 'Accept orders by itself',
                  on: place['auto_accept'] == true,
                  onChanged: _switching ? null : (v) => unawaited(_switch('auto_accept', v, v ? 'Auto-accept on' : 'Auto-accept off')),
                ),
              ),
              TkListRow(
                title: 'Show customers the usual wait',
                titleLines: 3,
                sub: place['show_wait'] == true ? 'On: their order says how long it usually takes' : 'Off: customers see the stage only',
                subLines: 4,
                icon: 'b-eye',
                chevron: false,
                trailing: TkSwitch(
                  label: 'Show customers the usual wait',
                  on: place['show_wait'] == true,
                  onChanged: _switching
                      ? null
                      : (v) => unawaited(_switch('show_wait', v, v ? 'Customers see how long it usually takes' : 'Customers see the stage only')),
                ),
              ),
            ],
          ],
        ),
        if (!_new && widget.places.length > 1)
          TkSection(
            inset: 56,
            children: [
              TkListRow(
                title: 'Staff here',
                sub: here.isEmpty ? 'Everyone who works every place' : here.join(', '),
                subLines: 2,
                icon: 'b-people',
                square: look.teal,
                chevron: false,
                onTap: () => unawaited(tkPush<void>(context, StaffByPlacePage(auth: _auth))),
              ),
            ],
          ),
        if (_error != null) Semantics(liveRegion: true, child: Text(_error!, style: tkText(size: 14, lineHeight: 1.4, color: t.danger))),
        TkCta(label: _busy ? 'Saving…' : (_new ? 'Add this place' : 'Save'), onTap: _busy || _name.text.trim().isEmpty ? null : () => unawaited(_save())),
        if (!_new && widget.place?['main'] != true) ...[
          Center(child: TkTextButton(label: 'Close this place', danger: true, onTap: _busy ? null : () => unawaited(_close()))),
          if (main != null)
            Text(
              'Its open orders move to ${_str(main['name'])}. The main place can’t be closed.',
              textAlign: TextAlign.center,
              style: tkText(size: 13, lineHeight: 1.4, color: t.muted),
            ),
        ],
      ],
    );
  }
}

// --- staff by place ---

class StaffByPlacePage extends StatefulWidget {
  const StaffByPlacePage({super.key, required this.auth});
  final Auth auth;

  @override
  State<StaffByPlacePage> createState() => _StaffByPlacePageState();
}

class _StaffByPlacePageState extends State<StaffByPlacePage> {
  List<Map<String, dynamic>>? _staff;
  List<Map<String, dynamic>> _places = const [];
  String? _error;

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await Future.wait([_auth.transport.send('GET', orderStaffApi), _auth.transport.send('GET', '/v1/order-settings')]);
      if (mounted) setState(() => (_staff = _maps(_map(r[0])['staff']), _places = _maps(_map(r[1])['places']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _choose(Map<String, dynamic> s) async {
    final name = _str(s['name']).split(' ').first;
    final picked = await showTkSheet<List<String>>(context, (_) => StaffPlacesSheet(name: name, places: _places, now: _strs(s['places'])));
    if (picked == null || !mounted) return;
    final user = _str(s['user_id']);
    try {
      final r = _map(await _auth.transport.send('PUT', '$orderStaffApi/$user', body: {'place_ids': picked}));
      if (!mounted) return;
      setState(() => _staff = [
        for (final x in _staff ?? const <Map<String, dynamic>>[])
          _str(x['user_id']) == user ? (r.isEmpty ? {...x, 'places': picked} : r) : x,
      ]);
      showTkToast(context, '$name: ${staffPlacesWords(r.isEmpty ? {...s, 'places': picked} : r, _places)}');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final staff = _staff;
    final me = _auth.me?.user?.id;
    return TkPageScreen(
      title: 'Staff by place',
      sub: 'Each sees their places’ orders only',
      backLabel: 'Back to Places',
      onRefresh: _load,
      children: [
        if (staff == null && _error != null) TkSection(empty: _error, children: const []),
        if (staff == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading your staff…'),
        if (staff != null)
          TkSection(
            empty: 'No one else works the orders yet',
            children: [
              for (final s in staff)
                () {
                  final every = s['every_place'] == true;
                  final name = _str(s['name']);
                  final shown = _str(s['user_id']) == me ? '$name (you)' : name;
                  return TkListRow(
                    key: ValueKey('staff ${_str(s['user_id'])}'),
                    title: shown,
                    titleLines: 2,
                    sub: '${roleWords(_str(s['role']))} · ${staffPlacesWords(s, _places)}',
                    subLines: 3,
                    face: TkFace(tkInitials(name)),
                    chevron: false,
                    semanticsLabel: every ? null : '$shown, ${staffPlacesWords(s, _places)}. Choose their places',
                    onTap: every ? null : () => unawaited(_choose(s)),
                  );
                }(),
            ],
          ),
      ],
    );
  }
}

/// A member's places, chosen: All places (none chosen) or some, with a
/// round tick each; answers the ids ([] for every place).
class StaffPlacesSheet extends StatefulWidget {
  const StaffPlacesSheet({super.key, required this.name, required this.places, required this.now});
  final String name;
  final List<Map<String, dynamic>> places;
  final List<String> now;

  @override
  State<StaffPlacesSheet> createState() => _StaffPlacesSheetState();
}

class _StaffPlacesSheetState extends State<StaffPlacesSheet> {
  late final Set<String> _on = {...widget.now};

  @override
  Widget build(BuildContext context) {
    final all = _on.isEmpty;
    return TkFormSheet(
      title: '${widget.name}’s places',
      action: 'Save',
      onAction: () => Navigator.of(context).pop([
        for (final p in widget.places)
          if (_on.contains(_str(p['id']))) _str(p['id']),
      ]),
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: Text('Owners and managers always see every place', style: tkText(size: 13.5, lineHeight: 1.4, color: TkTheme.tokens(context).muted)),
        ),
        TkSection(
          inset: 16,
          children: [
            Semantics(
              selected: all,
              child: TkListRow(
                title: 'All places',
                leading: const SizedBox.shrink(),
                chevron: false,
                trailing: TkRoundTick(all),
                onTap: () => setState(_on.clear),
              ),
            ),
            for (final p in widget.places)
              Semantics(
                selected: _on.contains(_str(p['id'])),
                child: TkListRow(
                  title: _str(p['name']),
                  leading: const SizedBox.shrink(),
                  chevron: false,
                  trailing: TkRoundTick(_on.contains(_str(p['id']))),
                  onTap: () => setState(() => _on.contains(_str(p['id'])) ? _on.remove(_str(p['id'])) : _on.add(_str(p['id']))),
                ),
              ),
          ],
        ),
      ],
    );
  }
}

// --- an order handed to another place ---

/// Move to another place (phase 7): the business's places but the one the
/// order is at ([now], '' when not known), each with its address; picked,
/// POST /v1/orders/{reference}/place {place_id}, said in a toast. Gives
/// the place it went to, or null (put away, or refused: said).
Future<String?> moveOrderToPlace(BuildContext context, {required Auth auth, required String reference, required List<Map<String, dynamic>> places, String now = ''}) async {
  final others = [
    for (final p in places)
      if (_str(p['id']) != now) p,
  ];
  if (others.isEmpty) return null;
  final pick = await pickOneOf(
    context,
    title: 'Move to another place',
    // Places to take it to, not a setting: an icon each, no ticks.
    icon: 'b-store',
    choices: [for (final p in others) (_str(p['id']), _str(p['name']), _str(p['address']).trim())],
  );
  if (pick == null || !context.mounted) return null;
  final name = _str(others.where((p) => _str(p['id']) == pick).firstOrNull?['name']);
  try {
    await auth.transport.send('POST', '/v1/orders/${Uri.encodeComponent(reference)}/place', body: {'place_id': pick});
    if (context.mounted) showTkToast(context, 'Moved $reference to $name');
    return pick;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return null;
  }
}

/// On an open order's own page, for a business with two or more places:
/// where it is (when known) and Move to another place. The places are read
/// from Orders settings; with one, nothing shows. [onMoved] is told after
/// a move (the page reads the order again).
class OrderPlaceRow extends StatefulWidget {
  const OrderPlaceRow({super.key, required this.auth, required this.reference, this.placeId = '', this.onMoved});
  final Auth auth;
  final String reference;

  /// The place it is at, as the queue's row said ('' when not known).
  final String placeId;
  final VoidCallback? onMoved;

  @override
  State<OrderPlaceRow> createState() => _OrderPlaceRowState();
}

class _OrderPlaceRowState extends State<OrderPlaceRow> {
  List<Map<String, dynamic>> _places = const [];
  late String _at = widget.placeId;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  @override
  void didUpdateWidget(OrderPlaceRow old) {
    super.didUpdateWidget(old);
    // The order read again: where it is now, as the server says.
    if (widget.placeId != old.placeId && widget.placeId.isNotEmpty) _at = widget.placeId;
  }

  Future<void> _load() async {
    try {
      final r = _map(await widget.auth.transport.send('GET', '/v1/order-settings'));
      if (mounted) setState(() => _places = _maps(r['places']));
    } on Object catch (_) {
      // No places read: no row.
    }
  }

  Future<void> _move() async {
    if (_busy) return;
    setState(() => _busy = true);
    final to = await moveOrderToPlace(context, auth: widget.auth, reference: widget.reference, places: _places, now: _at);
    if (!mounted) return;
    setState(() => (_busy = false, _at = to ?? _at));
    if (to != null) widget.onMoved?.call();
  }

  @override
  Widget build(BuildContext context) {
    if (_places.length < 2) return const SizedBox.shrink();
    final name = _str(_places.where((p) => _str(p['id']) == _at).firstOrNull?['name']);
    return TkSection(
      inset: 56,
      children: [
        TkListRow(
          key: const ValueKey('order place'),
          title: 'Move to another place',
          titleLines: 2,
          sub: name.isEmpty ? '' : 'Now at $name',
          subLines: 2,
          icon: 'b-store',
          square: TkLook.of(context).teal,
          chevron: false,
          semanticsLabel: 'Move order ${widget.reference} to another place${name.isEmpty ? '' : ', now at $name'}',
          onTap: _busy ? null : () => unawaited(_move()),
        ),
      ],
    );
  }
}
