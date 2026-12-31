// The storefront's bookings (M6 part O; web/src/pages/StorefrontBookings.
// tsx, lib/bookings.ts), opened from Services' "Open bookings": upcoming
// bookings by day with Move and Cancel; the services customers book; the
// hours and days off they book in; and the booking rules. Times are in
// Lagos time. Which table holds the services stays a set-up for the web
// or @Taskiem.

import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../app/auth.dart';
import 'package:flutter/material.dart' show showDatePicker;

import '../kit/forms.dart' show TkStepper, TkSwitch, errorWords;
import '../kit/kit.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/market.dart' show TkDay, TkDayStrip;
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_stock.dart' show TkTwoFields;
import 'groups.dart' show askSure;
import '../kit/page.dart';
import '../app/links.dart' show callPhone, textPhone;
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/sheet.dart' show TkCta, TkGhostButton, TkKitField, TkSheet;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../kit/icon.dart' show TkIcon;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'storefront_orders_page.dart' show groupedPhone;
import 'book_sheet.dart' show dayLabel, formatDuration, lagosDay, lagosTime, servicePrice, whenLabel;
import 'saved_fill.dart' show SavedButton, pickSavedDate;
import 'service_form.dart' show ServiceForm;
import 'words.dart' show Tone;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int? _int(Object? v) => (v as num?)?.toInt();

const days = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
const maxOpenings = 3;
const aheadDefault = 30;
final _hhmm = RegExp(r'^([01][0-9]|2[0-3]):[0-5][0-9]$');
final _date = RegExp(r'^\d{4}-\d{2}-\d{2}$');

/// A real day as typed, 2026-12-25 (not 2026-02-30).
bool isDay(String d) {
  if (!_date.hasMatch(d)) return false;
  final p = DateTime.tryParse('${d}T12:00:00Z');
  return p != null && addDays(d, 0) == d;
}

const _months = ['jan', 'feb', 'mar', 'apr', 'may', 'jun', 'jul', 'aug', 'sep', 'oct', 'nov', 'dec'];

/// A day typed as people write one ("14 Nov 2026", "14/11/2026",
/// "2026-11-14") as 2026-11-14; null when it is no real day.
String? dayTyped(String words) {
  final w = words.trim().toLowerCase();
  if (isDay(w)) return w;
  final named = RegExp(r'^(\d{1,2})\s+([a-z]{3,9})\.?,?\s+(\d{4})$').firstMatch(w);
  final plain = RegExp(r'^(\d{1,2})[/.-](\d{1,2})[/.-](\d{4})$').firstMatch(w);
  final m = named ?? plain;
  if (m == null) return null;
  final month = named != null ? _months.indexOf(m.group(2)!.substring(0, 3)) + 1 : int.parse(m.group(2)!);
  final d = '${m.group(3)}-${'$month'.padLeft(2, '0')}-${m.group(1)!.padLeft(2, '0')}';
  return isDay(d) ? d : null;
}

/// 2026-11-14 as "14 Nov 2026", as a box takes it back.
String dayWritten(String d) => '${int.parse(d.substring(8))} ${dayLabel(d).split(' ').last} ${d.substring(0, 4)}';

/// bookings.ts MAX_DAYS_OFF.
const maxDaysOff = 400;
int _minutes(String hhmm) => int.parse(hhmm.substring(0, 2)) * 60 + int.parse(hhmm.substring(3, 5));

/// orders.ts ORDER_STATUS: a booking's state in words, and its tone.
({String label, Tone tone}) orderStatus(String s) => switch (s) {
  'received' => (label: 'New', tone: Tone.warn),
  'awaiting_payment' => (label: 'Waiting for payment', tone: Tone.warn),
  'paid' => (label: 'Paid', tone: Tone.info),
  'accepted' => (label: 'Accepted', tone: Tone.info),
  'completed' => (label: 'Completed', tone: Tone.ok),
  'refund_due' => (label: 'Refund due', tone: Tone.danger),
  'price_changed' => (label: 'Waiting for the customer to confirm new prices', tone: Tone.warn),
  'no_show' => (label: 'No-show', tone: Tone.muted),
  'declined' => (label: 'Declined', tone: Tone.muted),
  'expired' => (label: 'Expired', tone: Tone.muted),
  'cancelled' => (label: 'Cancelled', tone: Tone.muted),
  'refunded' => (label: 'Refunded', tone: Tone.muted),
  'dispatched' => (label: 'With a rider', tone: Tone.info),
  'on_the_way' => (label: 'On the way', tone: Tone.info),
  'arrived' => (label: 'At the door', tone: Tone.info),
  'proposed' => (label: 'Waiting for the business to confirm', tone: Tone.info),
  'changed' => (label: 'Waiting for the business to accept your change', tone: Tone.info),
  _ => (label: s.replaceAll('_', ' '), tone: Tone.muted),
};

/// bookings.ts canChange: a booking that still holds its time.
bool canChange(Map<String, dynamic> b) => b['kind'] == 'booking' && const ['received', 'accepted', 'awaiting_payment', 'paid'].contains(b['status']);

/// bookings.ts timeSpan: "10:30–11:15".
String timeSpan(Map<String, dynamic> b) {
  final s = b['starts_at'] as String?;
  if (s == null) return '';
  final e = b['ends_at'] as String?;
  return e == null ? lagosTime(s) : '${lagosTime(s)}–${lagosTime(e)}';
}

/// bookings.ts addDays.
String addDays(String day, int n) {
  final d = DateTime.parse('${day}T12:00:00Z').add(Duration(days: n));
  return '${d.year}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';
}

/// bookings.ts groupByDay: bookings by Lagos day, soonest first.
List<({String day, String label, List<Map<String, dynamic>> bookings})> groupByDay(List<Map<String, dynamic>> list) {
  final timed = list.where((b) => b['starts_at'] is String).toList()
    ..sort((x, y) => DateTime.parse(x['starts_at'] as String).compareTo(DateTime.parse(y['starts_at'] as String)));
  final out = <({String day, String label, List<Map<String, dynamic>> bookings})>[];
  for (final b in timed) {
    final day = lagosDay(b['starts_at'] as String);
    if (out.isEmpty || out.last.day != day) out.add((day: day, label: dayLabel(day), bookings: []));
    out.last.bookings.add(b);
  }
  return out;
}

/// bookings.ts Notice: a length of time as typed, blank for the default.
class Notice {
  Notice(String value, this.hours) : text = TextEditingController(text: value);
  final TextEditingController text;
  bool hours;

  /// bookings.ts noticeToForm.
  factory Notice.of(int? minutes) =>
      minutes == null || minutes == 0 ? Notice('', true) : (minutes % 60 == 0 ? Notice('${minutes ~/ 60}', true) : Notice('$minutes', false));

  /// bookings.ts noticeMinutes: 0 when blank; null when not a number.
  int? get minutes {
    // Grouped as it is typed (1,440).
    final v = text.text.trim().replaceAll(',', '');
    if (v.isEmpty) return 0;
    if (!RegExp(r'^\d+(\.\d+)?$').hasMatch(v)) return null;
    return (double.parse(v) * (hours ? 60 : 1)).round();
  }
}

/// StorefrontBookings.tsx CancelDialog: asks first, with Keep it.
Future<bool> askCancelBooking(BuildContext context, Map<String, dynamic> b) => askSure(
  context,
  title: 'Cancel booking ${b['reference']}?',
  body:
      '${b['service_name'] ?? ''}${b['starts_at'] != null ? ', ${whenLabel(b['starts_at'] as String)}' : ''}. The time is freed and the customer is texted that you cancelled.'
      '${b['paid_at'] != null ? ' They have paid, so the booking shows as Refund due until you refund them, from the order\'s page.' : ''}',
  ok: 'Cancel the booking',
  cancel: 'Keep it',
  danger: true,
  icon: 'b-calendar',
);

/// Cancels [b]; answers what to say.
Future<String> cancelBooking(Auth auth, Map<String, dynamic> b, {String reason = ''}) async {
  final body = {if (reason.trim().isNotEmpty) 'reason': reason.trim()};
  final r = (await auth.transport.send('POST', '/v1/storefront/bookings/${Uri.encodeComponent(b['reference'] as String)}/cancel', body: body) as Map)['booking'] as Map;
  return r['status'] == 'refund_due' ? '${r['reference']} is cancelled. They had paid: refund them from the order\'s page.' : '${r['reference']} is cancelled; the customer is told.';
}

/// StorefrontBookings.tsx MoveDialog: a new day and time; answers what to
/// say, or null when it was not moved.
Future<String?> moveBooking(BuildContext context, Auth auth, Map<String, dynamic> b) => showTkOpenSheet<String>(context, (_) => BookingSheet(auth: auth, booking: b));

/// The move by a typed day and time, where the free times cannot be read.
Future<String?> typeMove(BuildContext context, Auth auth, Map<String, dynamic> b) async {
  final moved = await showTkOpenSheet<Map<String, dynamic>>(context, (_) => _MoveForm(auth: auth, booking: b));
  if (moved == null) return null;
  return movedLine(moved);
}

/// What a moved booking is told with. One not accepted yet: the customer
/// hears of the new time when it is.
String movedLine(Map<dynamic, dynamic> r) =>
    '${r['reference']} is moved to ${r['starts_at'] != null ? whenLabel(r['starts_at'] as String) : 'its new time'}; the customer is told${r['status'] == 'received' ? ' once you accept it' : ''}.';

/// A booking in its day, as a diary's line: its times, a bar in the colour of
/// how it stands, then who, what for, and that state in words. [end] at the
/// line's end (a call, a chevron); [money] what it is worth, where the page
/// says so.
class BookingRow extends StatelessWidget {
  const BookingRow({super.key, required this.booking, this.onTap, this.end, this.label, this.money = ''});
  final Map<String, dynamic> booking;
  final VoidCallback? onTap;
  final Widget? end;

  /// What a screen reader hears before its words ("Move or cancel …").
  final String? label;
  final String money;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final b = booking;
    final name = ((b['customer'] as Map?)?['name'] as String?) ?? '';
    final service = (b['service_name'] as String? ?? '').isEmpty ? 'Booking' : b['service_name'] as String;
    final starts = b['starts_at'] as String?, ends = b['ends_at'] as String?;
    final st = orderStatus(b['status'] as String? ?? '');
    final ref = b['reference'] as String? ?? '';
    // Amber when it waits on you, red when it did not go ahead, green when it holds.
    final (ink, bar) = switch (st.tone) {
      Tone.warn => (look.orangeInk, look.orange),
      Tone.danger => (look.redInk, look.red),
      Tone.muted => (t.muted, t.border),
      _ => (look.accent, look.on),
    };
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    final wide = MediaQuery.textScalerOf(context).scale(50);
    return Opacity(
      opacity: b['status'] == 'cancelled' ? 0.6 : 1,
      child: Row(
        children: [
          Expanded(
            child: MergeSemantics(
              child: Semantics(
                button: onTap != null,
                label: label,
                child: TkPress(
                  onTap: onTap,
                  scale: 0.985,
                  child: Padding(
                    padding: const EdgeInsets.fromLTRB(4, 11, 0, 11),
                    child: IntrinsicHeight(
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          SizedBox(
                            width: wide,
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.end,
                              children: [
                                if (starts != null) Text(lagosTime(starts), style: tkText(size: 16, weight: 650, lineHeight: 1.35, color: t.text).copyWith(fontFeatures: tkTabular)),
                                if (ends != null) Text(lagosTime(ends), style: small.copyWith(fontFeatures: tkTabular)),
                              ],
                            ),
                          ),
                          const SizedBox(width: 14),
                          Container(width: 3.5, decoration: BoxDecoration(color: bar, borderRadius: BorderRadius.circular(9))),
                          const SizedBox(width: 14),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(name.isEmpty ? service : name, style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text)),
                                if (name.isNotEmpty) Text(service, style: small),
                                // Its state, then its reference, for a customer who calls about it.
                                Text.rich(
                                  TextSpan(
                                    children: [
                                      TextSpan(text: st.label, style: tkStandOut(ink)),
                                      if (money.isNotEmpty) TextSpan(text: ' · $money'),
                                      if (ref.isNotEmpty) TextSpan(text: ' · $ref'),
                                    ],
                                  ),
                                  style: small,
                                ),
                              ],
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
          if (end != null) Padding(padding: const EdgeInsets.only(left: 10, right: 4), child: end),
        ],
      ),
    );
  }
}

/// A booking period as typed.
class _Span {
  _Span(String open, String close) : open = TextEditingController(text: open), close = TextEditingController(text: close);
  final TextEditingController open;
  final TextEditingController close;
}

class _Day {
  _Day(this.open, this.spans);
  bool open;
  final List<_Span> spans;
}

class BookingsPage extends StatelessWidget {
  const BookingsPage({super.key, required this.auth, this.now});
  final Auth auth;

  /// The clock, for tests; the device's when not given.
  final DateTime Function()? now;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _BookingsPageOpen(this));
}

class _BookingsPageOpen extends StatefulWidget {
  const _BookingsPageOpen(this.page);
  final BookingsPage page;

  @override
  State<_BookingsPageOpen> createState() => _BookingsPageState();
}

class _BookingsPageState extends State<_BookingsPageOpen> {
  BookingsPage get _page => widget.page;
  DateTime _now() => (_page.now ?? DateTime.now)();
  Map<String, dynamic>? _sf;
  bool _noStorefront = false;
  String? _error;
  String _range = 'month';
  List<Map<String, dynamic>>? _bookings;
  bool _noBookings = false;
  List<Map<String, dynamic>>? _services;
  String? _servicesError;
  String _notice = '';
  String _settingsNotice = '';
  bool _busy = false;
  String? _saveError;

  // The availability as the editor holds it (bookings.ts AvailabilityForm).
  bool _sameAsHours = true;
  List<_Day> _days = [];
  List<String> _off = [];
  final _ahead = TextEditingController();
  Notice _soonest = Notice.of(null);
  Notice _cutoff = Notice.of(null);
  bool _autoConfirm = false;
  final _newOff = TextEditingController();
  String _was = '';

  Transport get _t => _page.auth.transport;

  @override
  void initState() {
    super.initState();
    _ahead.addListener(() => setState(() {}));
    _newOff.addListener(() => setState(() {}));
    _load();
  }

  /// The editor's own boxes, let go of.
  List<TextEditingController> get _boxes => [
    for (final d in _days)
      for (final s in d.spans) ...[s.open, s.close],
    _soonest.text,
    _cutoff.text,
  ];

  @override
  void dispose() {
    for (final c in [..._boxes, _ahead, _newOff]) {
      c.dispose();
    }
    _tick.dispose();
    super.dispose();
  }

  String _why(Object e) => e is ApiError ? e.words : 'You’re offline. This shows when you’re back online.';

  Future<void> _load() async {
    setState(() => _error = null);
    try {
      final sf = (await _t.send('GET', '/v1/storefront') as Map).cast<String, dynamic>();
      if (!mounted) return;
      setState(() {
        _sf = sf;
        _fill(sf);
      });
      _loadServices();
    } on ApiError catch (e) {
      if (mounted) setState(() => e.status == 404 ? _noStorefront = true : _error = e.message);
    } on Offline catch (e) {
      if (mounted) setState(() => _error = _why(e));
    }
    await _loadBookings();
  }

  Future<void> _loadServices() async {
    if ((_sf?['services_table'] as String? ?? '').isEmpty) return;
    try {
      final r = await _t.send('GET', '/v1/storefront/services');
      if (mounted) setState(() => (_services = _maps((r as Map)['items']), _servicesError = null));
    } on Object catch (e) {
      if (mounted) setState(() => _servicesError = _why(e));
    }
  }

  Future<void> _loadBookings() async {
    final from = lagosDay(_now().toUtc().toIso8601String());
    // The other range picked meanwhile: its own answer is coming.
    final range = _range;
    try {
      final r = await _t.send('GET', '/v1/storefront/bookings', query: {'from': from, 'to': addDays(from, range == 'week' ? 7 : 31)});
      if (mounted && range == _range) setState(() => (_bookings = _maps((r as Map)['bookings']), _error = null));
    } on ApiError catch (e) {
      if (mounted && range == _range) setState(() => e.status == 404 ? _noBookings = true : _error = e.message);
    } on Offline catch (e) {
      if (mounted && range == _range) setState(() => _error = _why(e));
    }
  }

  /// bookings.ts availabilityToForm: with no hours of its own, the days
  /// start from the card's opening hours, to edit from.
  void _fill(Map<String, dynamic> sf) {
    // Those it replaces, once off the screen.
    final old = _boxes;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      for (final c in old) {
        c.dispose();
      }
    });
    final a = (sf['availability'] as Map?)?.cast<String, dynamic>() ?? const {};
    final own = ((a['days'] as List?) ?? const []).any((d) => d is List && d.isNotEmpty);
    final card = ((((sf['draft'] as Map?)?['hours'] as Map?)?['days']) as List?) ?? const [];
    List<Map<String, dynamic>> spansOf(Object? d) => _maps(d);
    _days = [
      for (var i = 0; i < 7; i++)
        () {
          final raw = own
              ? spansOf(((a['days'] as List?) ?? const []).elementAtOrNull(i))
              : spansOf(card.elementAtOrNull(i)).where((s) {
                  final o = s['open'] as String? ?? '', c = s['close'] as String? ?? '';
                  return _hhmm.hasMatch(o) && _hhmm.hasMatch(c) && _minutes(c) > _minutes(o);
                }).toList();
          return raw.isEmpty
              ? _Day(false, [_Span('09:00', '17:00')])
              : _Day(true, [for (final s in raw.take(maxOpenings)) _Span(s['open'] as String? ?? '', s['close'] as String? ?? '')]);
        }(),
    ];
    for (final d in _days) {
      for (final s in d.spans) {
        s.open.addListener(() => setState(() {}));
        s.close.addListener(() => setState(() {}));
      }
    }
    _sameAsHours = !own;
    _off = [...((a['off'] as List?) ?? const []).whereType<String>()]..sort();
    _ahead.text = (_int(a['ahead_days']) ?? 0) > 0 ? '${a['ahead_days']}' : '';
    _soonest = Notice.of(_int(a['soonest_minutes']))..text.addListener(() => setState(() {}));
    _cutoff = Notice.of(_int(a['cutoff_minutes']))..text.addListener(() => setState(() {}));
    _autoConfirm = a['auto_confirm'] == true;
    _was = '${_request()}';
  }

  /// bookings.ts availabilityFromForm, with the services as they are.
  Map<String, Object?> _request() {
    final sf = _sf ?? const {};
    final av = <String, Object?>{
      'days': [
        for (var i = 0; i < 7; i++)
          _sameAsHours || !_days[i].open
              ? <Object>[]
              : [
                  for (final s in _days[i].spans.take(maxOpenings)) {'open': s.open.text, 'close': s.close.text},
                ],
      ],
      if (_off.isNotEmpty) 'off': (_off.toSet().toList()..sort()),
      if ((int.tryParse(_ahead.text.trim()) ?? 0) > 0) 'ahead_days': int.parse(_ahead.text.trim()),
      if ((_soonest.minutes ?? 0) > 0) 'soonest_minutes': _soonest.minutes,
      if ((_cutoff.minutes ?? 0) > 0) 'cutoff_minutes': _cutoff.minutes,
      if (_autoConfirm) 'auto_confirm': true,
    };
    return {'services_table': sf['services_table'], 'services_columns': sf['services_columns'] ?? const {}, 'availability': av};
  }

  /// bookings.ts availabilityErrors.
  List<String> get _problems {
    final out = <String>[];
    if (!_sameAsHours) {
      for (var i = 0; i < 7; i++) {
        final d = _days[i];
        if (!d.open) continue;
        for (final s in d.spans) {
          if (!_hhmm.hasMatch(s.open.text) || !_hhmm.hasMatch(s.close.text)) {
            out.add('Give ${days[i]}’s start and end times.');
            break;
          }
          if (_minutes(s.close.text) <= _minutes(s.open.text)) {
            out.add('Booking hours on ${days[i]} must end after they start, the same day.');
            break;
          }
        }
        for (var a = 0; a < d.spans.length; a++) {
          if (d.spans.skip(a + 1).any((y) => _minutes(d.spans[a].open.text) < _minutes(y.close.text) && _minutes(y.open.text) < _minutes(d.spans[a].close.text))) {
            out.add('Two booking periods on ${days[i]} overlap. Give them times that do not cross.');
            break;
          }
        }
      }
      if (!_days.any((d) => d.open)) out.add('Open at least one day for bookings, or use your opening hours.');
    }
    final ahead = _ahead.text.trim();
    if (ahead.isNotEmpty && (int.tryParse(ahead) == null || int.parse(ahead) < 1 || int.parse(ahead) > 180)) out.add('How far ahead is 1 to 180 days.');
    for (final (n, name) in [(_soonest, 'How soon'), (_cutoff, 'The change cut-off')]) {
      final m = n.minutes;
      if (m == null || m > 7 * 24 * 60) {
        out.add('$name is at most a week (168 hours).');
      } else if (n.text.text.trim().isNotEmpty && m < 1) {
        out.add('$name is at least 1 minute; leave it empty for 2 hours.');
      }
    }
    return out;
  }

  /// Saves the set-up; false when it was not saved.
  Future<bool> _save() async {
    var saved = false;
    setState(() => (_busy = true, _saveError = null, _settingsNotice = ''));
    try {
      final out = (await _t.send('PUT', '/v1/storefront/bookings', body: _request()) as Map).cast<String, dynamic>();
      if (!mounted) return false;
      final published = (_int(_sf?['published_version']) ?? 0) > 0;
      setState(() {
        _sf = out;
        _fill(out);
        _settingsNotice = published ? 'Saved; your page is updated.' : 'Saved. Bookings show on your page once you publish it and switch on the booking form.';
      });
      saved = true;
    } on Object catch (e) {
      if (mounted) setState(() => _saveError = _why(e));
    }
    if (mounted) setState(() => _busy = false);
    return saved;
  }

  Future<void> _makeServices() async {
    setState(() => (_busy = true, _saveError = null));
    try {
      await _t.send('POST', '/v1/storefront/catalogue/make', body: {'kind': 'services'});
      final sf = (await _t.send('GET', '/v1/storefront') as Map).cast<String, dynamic>();
      if (!mounted) return;
      setState(() {
        _sf = sf;
        _fill(sf);
        _settingsNotice = 'Your services list is ready: add what customers can book from Services in the chat.';
      });
      await _loadServices();
    } on Object catch (e) {
      if (mounted) setState(() => _saveError = _why(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  /// One booking's sheet: moved or cancelled there, said here.
  Future<void> _open(Map<String, dynamic> b) async {
    final said = await moveBooking(context, _page.auth, b);
    if (said == null || !mounted) return;
    setState(() => _notice = said);
    await _loadBookings();
  }

  /// What the set-up's sheets listen to: they draw again with the page.
  final _tick = ValueNotifier(0);

  @override
  void setState(VoidCallback fn) {
    super.setState(fn);
    _tick.value++;
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final sf = _sf;
    // As drawn (24 December 2026): what is to come large, the range as words
    // over a line, each day's bookings as a diary; then how bookings are
    // taken, each a row that opens its own sheet.
    return TkPageScreen(
      title: 'Bookings',
      backLabel: 'Back to Services',
      onRefresh: () => Future.wait([_loadServices(), _loadBookings()]),
      description: 'Appointments customers book on your storefront, and the services and hours they book from. Tap a booking to move or cancel it.\n\nTimes are in Lagos time, offered in steps of each service’s duration plus its buffer. Days off are dates with no bookings, such as public holidays. Notice is the earliest a booking may start, from now; customers may move or cancel up to the cut-off before the start (2 hours each when left empty).\n\nYou confirm each booking in the approval request Taskiem sends you in WhatsApp or Telegram, unless bookings confirm by themselves.',
      children: [
        if (_error != null) TkWrong(_error!),
        if (_noStorefront) const TkQuiet('You have no storefront yet. Create your storefront first, then set up bookings here.'),
        if (sf == null && !_noStorefront && _error == null) const TkQuiet('Loading your storefront…'),
        if (sf != null) ...[..._list(t), _setup(sf)],
      ],
    );
  }

  List<Widget> _list(TkTokens t) {
    final look = TkLook.of(context);
    final groups = _bookings == null ? null : groupByDay(_bookings!);
    final all = _bookings ?? const <Map<String, dynamic>>[];
    final toCome = all.where(canChange).length;
    final waiting = all.where((b) => b['status'] == 'received').length;
    return [
      if (_bookings != null && !_noBookings)
        tkOnLine(
          MergeSemantics(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Wrap(
                  alignment: WrapAlignment.spaceBetween,
                  spacing: 10,
                  children: [
                    Text(_range == 'week' ? 'This week' : 'Next 30 days', style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
                    Text(all.length == 1 ? '1 booking' : '${all.length} bookings', style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
                  ],
                ),
                const SizedBox(height: 3),
                Text('$toCome to come', style: tkOpenFigure(size: 31, color: t.text)),
                if (waiting > 0) ...[
                  const SizedBox(height: 4),
                  Text('$waiting waiting for you to accept', style: tkText(size: 15, weight: 600, lineHeight: 1.4, color: look.orangeInk)),
                ],
              ],
            ),
          ),
        ),
      TkWide(
        child: TkChips<String>(
          label: 'Bookings in',
          chips: const [('week', 'This week'), ('month', 'Next 30 days')],
          on: _range,
          onPick: (v) {
            if (v == _range) return;
            // Not the last range's bookings under this one's name.
            setState(() => (_range = v, _bookings = null));
            _loadBookings();
          },
        ),
      ),
      if (_notice.isNotEmpty) TkSaid([_notice]),
      if (_noBookings)
        const TkQuiet('This Taskiem does not take storefront bookings yet.')
      else if (groups == null)
        TkQuiet(_error == null ? 'Loading bookings…' : 'Pull down to try again.')
      else if (groups.isEmpty)
        TkQuiet('No bookings ${_range == 'week' ? 'this week' : 'in the next 30 days'}.')
      else
        for (final g in groups)
          TkSection(
            title: g.label,
            // No line between them: the bars are the day's.
            children: [
              Column(children: [for (final b in g.bookings) _row(b)]),
            ],
          ),
    ];
  }

  Widget _row(Map<String, dynamic> b) {
    final c = (b['customer'] as Map?)?.cast<String, dynamic>() ?? const {};
    final phone = c['phone'] as String? ?? '';
    final service = (b['service_name'] as String? ?? '').isEmpty ? 'Booking' : b['service_name'] as String;
    final open = canChange(b);
    return BookingRow(
      booking: b,
      label: open ? 'Move or cancel $service ${b['reference']}' : null,
      onTap: open ? () => _open(b) : null,
      end: phone.isEmpty || phone.contains('•')
          ? null
          : TkInWords(
              label: 'Call',
              icon: 'b-phone',
              iconSize: 24,
              semantics: 'Call ${c['name'] ?? phone}',
              onTap: () => openOrSay(context, () => callPhone(phone), 'That number could not be called.'),
            ),
    );
  }

  // How bookings are taken: a row each, its sheet to change it.

  static const _short = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

  /// "Mon to Fri · 09:00 to 17:00", "Mon, Wed · 09:00 to 13:00", or the
  /// days each with their own times.
  String get _hoursLine {
    if (_sameAsHours) return 'Same as your opening hours';
    final open = [for (var i = 0; i < 7; i++) if (_days[i].open) i];
    if (open.isEmpty) return 'No days open';
    String spans(int i) => _days[i].spans.map((s) => '${s.open.text} to ${s.close.text}').join(', ');
    final same = open.every((i) => spans(i) == spans(open.first));
    String daysWords(List<int> ds) {
      if (ds.length == 1) return days[ds.single];
      final run = ds.length > 2 && ds.last - ds.first == ds.length - 1;
      return run ? '${_short[ds.first]} to ${_short[ds.last]}' : ds.map((i) => _short[i]).join(', ');
    }
    if (same) return '${daysWords(open)} ${spans(open.first)}';
    return open.map((i) => '${_short[i]} ${spans(i)}').join(' · ');
  }

  String _today() => lagosDay(_now().toUtc().toIso8601String());

  String get _offLine {
    final upcoming = _off.where((d) => d.compareTo(_today()) >= 0).toList();
    if (upcoming.isEmpty) return 'None coming up';
    return upcoming.length == 1 ? dayLabel(upcoming.first) : '${dayLabel(upcoming.first)} and ${upcoming.length - 1} more';
  }

  int get _aheadDays => int.tryParse(_ahead.text.trim()) ?? aheadDefault;

  String _length(Notice n) {
    final m = n.minutes;
    if (m == null || m == 0) return '2 hours';
    if (m % 60 == 0) return m == 60 ? '1 hour' : '${m ~/ 60} hours';
    return m == 1 ? '1 minute' : '$m minutes';
  }

  Widget _chevron() => TkIcon('chevron', size: 20, color: TkTheme.tokens(context).muted);

  Widget _setup(Map<String, dynamic> sf) {
    final has = (sf['services_table'] as String? ?? '').isNotEmpty;
    final services = _services ?? const <Map<String, dynamic>>[];
    final servicesLine = !has
        ? 'List what customers can book'
        : _services == null
        ? (_servicesError ?? 'Loading…')
        : services.isEmpty
        ? 'None yet'
        : services.length == 1
        ? [services.single['name'] as String? ?? '', formatDuration(_int(services.single['duration_minutes'])), servicePrice(services.single)].where((x) => x.isNotEmpty).join(' · ')
        : services.map((s) => s['name'] as String? ?? '').join(', ');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSection(
          title: 'How you take bookings',
          inset: 56,
          children: [
            TkListRow(
              title: 'Services',
              sub: servicesLine,
              icon: 'b-list',
              chevron: false,
              amount: has && services.length > 1 ? '${services.length}' : null,
              trailing: _chevron(),
              onTap: _openServices,
            ),
            TkListRow(title: 'Booking hours', sub: _hoursLine, subLines: 4, icon: 'b-clock', chevron: false, trailing: _chevron(), onTap: () => _edit('Booking hours', _hoursEditor)),
            TkListRow(title: 'Days off', sub: _offLine, icon: 'b-calendar', chevron: false, trailing: _chevron(), onTap: () => _edit('Days off', _offEditor)),
            TkListRow(title: 'How far ahead', amount: '$_aheadDays days', icon: 'b-arrow', chevron: false, onTap: () => _edit('How far ahead', _aheadEditor, sub: 'Days ahead customers may book')),
            TkListRow(
              title: 'Soonest a booking can start',
              titleLines: 2,
              sub: 'From now',
              amount: _length(_soonest),
              icon: 'b-bolt',
              chevron: false,
              onTap: () => _edit('Soonest a booking can start', (_) => _noticeBox('From now', _soonest), sub: 'From now'),
            ),
            TkListRow(
              title: 'Change or cancel',
              sub: 'Up to ${_length(_cutoff)} before the start',
              icon: 'b-swap',
              chevron: false,
              trailing: _chevron(),
              onTap: () => _edit('Change or cancel up to', (_) => _noticeBox('Before the start', _cutoff), sub: 'Before the start'),
            ),
            TkListRow(
              title: 'Confirm by themselves',
              sub: 'Without you accepting each one',
              icon: 'b-check-ring',
              chevron: false,
              trailing: TkSwitch(
                label: 'Confirm bookings automatically',
                on: _autoConfirm,
                onChanged: _busy
                    ? null
                    : (v) async {
                        setState(() => _autoConfirm = v);
                        // Not saved: the switch goes back, nothing left
                        // waiting to be saved with another sheet.
                        if (!await _save() && mounted) setState(() => _autoConfirm = !v);
                      },
              ),
            ),
          ],
        ),
        if (_settingsNotice.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 10), child: TkSaid([_settingsNotice])),
        if (_saveError != null) Padding(padding: const EdgeInsets.only(top: 10), child: TkWrong(_saveError!)),
      ],
    );
  }

  /// One part of the set-up in its sheet: Save sends the whole set-up;
  /// closed without saving, the part goes back as it was.
  Future<void> _edit(String title, Widget Function(TkTokens) body, {String? sub}) async {
    setState(() => (_saveError = null, _settingsNotice = ''));
    await showTkOpenSheet<void>(
      context,
      (sheet) => ListenableBuilder(
        listenable: _tick,
        builder: (ctx, _) {
          final t = TkTheme.tokens(ctx);
          final problems = _problems;
          final dirty = '${_request()}' != _was;
          final can = !_busy && dirty && problems.isEmpty;
          return TkFormSheet(
            title: title,
            sub: sub,
            fit: true,
            action: _busy ? 'Saving…' : 'Save',
            onAction: can
                ? () async {
                    await _save();
                    if (_saveError == null && sheet.mounted) Navigator.of(sheet).pop();
                  }
                : null,
            children: [
              body(t),
              for (final p in problems) TkWrong(p),
              if (_saveError != null) TkWrong(_saveError!),
            ],
          );
        },
      ),
    );
    if (mounted && _sf != null && '${_request()}' != _was) setState(() => _fill(_sf!));
  }

  Future<void> _openServices() async {
    final has = (_sf?['services_table'] as String? ?? '').isNotEmpty;
    if (!has) return _makeServices();
    await showTkOpenSheet<void>(
      context,
      (sheet) => ListenableBuilder(
        listenable: _tick,
        builder: (ctx, _) {
          // As the Services tool says who may change them (tool_sheet.dart).
          final can = _page.auth.can('table.edit') && _page.auth.can('storefront.manage');
          return TkFormSheet(
            title: 'Services',
            fit: true,
            action: 'Done',
            onAction: () => Navigator.of(sheet).pop(),
            children: [
              if (_services == null && _servicesError != null)
                TkWrong(_servicesError!)
              else if (_services == null)
                const TkQuiet('Loading your services…')
              else
                TkSection(
                  inset: 56,
                  children: [
                    if (_services!.isEmpty) TkQuiet(can ? 'No services yet.' : 'No services yet. They are added from Services in the chat.'),
                    for (final s in _services!)
                      TkListRow(
                        title: s['name'] as String? ?? '',
                        titleLines: 2,
                        sub: [formatDuration(_int(s['duration_minutes'])), servicePrice(s)].where((x) => x.isNotEmpty).join(' · '),
                        icon: 'b-clock',
                        chevron: false,
                        trailing: can ? _chevron() : null,
                        onTap: can ? () => _openService(ctx, s) : null,
                      ),
                    if (can) TkListRow(title: 'Add a service', icon: 'plus', accent: true, chevron: false, onTap: () => _openService(ctx, null)),
                  ],
                ),
              if (!can && (_services ?? const []).isNotEmpty) const TkQuiet('Add and change services from Services in the chat.'),
            ],
          );
        },
      ),
    );
  }

  /// One service, or a new one, on the Services tool's own form.
  Future<void> _openService(BuildContext context, Map<String, dynamic>? s) async {
    final said = await showTkOpenSheet<String>(
      context,
      (sheet) => TkSheet(
        title: s == null ? 'Add a service' : s['name'] as String? ?? 'Service',
        crumb: s == null ? null : 'Service',
        body: ServiceForm(auth: _page.auth, service: s, onSaved: (line) => Navigator.of(sheet).pop(line ?? '')),
      ),
    );
    if (said == null || !mounted) return;
    if (said.isNotEmpty) setState(() => _settingsNotice = said);
    await _loadServices();
  }

  // As wide as a time at the sheet's own size of text (not the page's, read
  // when it opened).
  Widget _timeBox(TextEditingController c, String label) => Builder(
    builder: (context) => SizedBox(
      width: MediaQuery.textScalerOf(context).scale(66) + 8,
      child: Semantics(
        label: label,
        child: TkTextBox(controller: c, hint: '09:00', height: 40, size: 19),
      ),
    ),
  );

  Widget _hoursEditor(TkTokens t) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      TkListRow(
        title: 'Same as opening hours',
        sub: 'Whenever your page shows you open',
        icon: 'b-store',
        chevron: false,
        trailing: TkSwitch(label: 'Same as opening hours', on: _sameAsHours, onChanged: (v) => setState(() => _sameAsHours = v)),
      ),
      if (_sameAsHours && !_days.any((d) => d.open)) const TkWrong('Your page has no opening hours, so no times can be booked.'),
      tkOnLine(const TkOpenLine()),
      TkSection(
        inset: 8,
        children: [
          for (var i = 0; i < 7; i++)
            if (_sameAsHours)
              TkListRow(
                title: days[i],
                leading: const SizedBox(width: 0),
                chevron: false,
                amount: _days[i].open ? _days[i].spans.map((s) => '${s.open.text} to ${s.close.text}').join(', ') : 'Closed',
                amountColor: _days[i].open ? null : t.muted,
              )
            else
              _dayRow(t, i),
        ],
      ),
    ],
  );

  /// A day customers may book in: its times under its name, its switch
  /// beside them.
  Widget _dayRow(TkTokens t, int i) {
    final d = _days[i];
    void flip(bool v) => setState(() => d.open = v);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 13),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                GestureDetector(
                  behavior: HitTestBehavior.opaque,
                  excludeFromSemantics: true,
                  onTap: () => flip(!d.open),
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(minWidth: 140),
                    child: Text(days[i], style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: d.open ? t.text : t.muted)),
                  ),
                ),
                if (d.open) ...[
                  for (var n = 0; n < d.spans.length; n++)
                    Padding(
                      padding: const EdgeInsets.only(top: 4),
                      child: Wrap(
                        crossAxisAlignment: WrapCrossAlignment.center,
                        children: [
                          _timeBox(d.spans[n].open, '${days[i]} bookings from${d.spans.length > 1 ? ' (period ${n + 1})' : ''}'),
                          Padding(padding: const EdgeInsets.fromLTRB(12, 0, 12, 9), child: Text('to', style: tkText(size: 15, color: t.muted))),
                          _timeBox(d.spans[n].close, '${days[i]} bookings until${d.spans.length > 1 ? ' (period ${n + 1})' : ''}'),
                          if (d.spans.length > 1)
                            Padding(
                              padding: const EdgeInsets.only(left: 14),
                              child: TapArea(
                                child: Semantics(
                                  button: true,
                                  label: 'Remove ${days[i]} period ${n + 1}',
                                  onTap: () => _dropSpan(d, n),
                                  excludeSemantics: true,
                                  child: GestureDetector(behavior: HitTestBehavior.opaque, onTap: () => _dropSpan(d, n), child: TkIcon('close', size: 19, color: t.muted)),
                                ),
                              ),
                            ),
                        ],
                      ),
                    ),
                  if (d.spans.length < maxOpenings)
                    Padding(
                      padding: const EdgeInsets.only(top: 11),
                      child: TkInWords(
                        label: 'Add a period',
                        size: 14.5,
                        flush: true,
                        semantics: 'Add a booking period on ${days[i]}',
                        onTap: () => setState(() {
                          final s = _Span('', '');
                          s.open.addListener(() => setState(() {}));
                          s.close.addListener(() => setState(() {}));
                          d.spans.add(s);
                        }),
                      ),
                    ),
                ],
              ],
            ),
          ),
          const SizedBox(width: 12),
          TkSwitch(label: '${days[i]} open for bookings', on: d.open, onChanged: flip),
        ],
      ),
    );
  }

  void _dropSpan(_Day d, int n) {
    final gone = d.spans[n];
    setState(() => d.spans.removeAt(n));
    WidgetsBinding.instance.addPostFrameCallback((_) {
      gone.open.dispose();
      gone.close.dispose();
    });
  }

  Widget _offEditor(TkTokens t) {
    final today = _today();
    final upcoming = _off.where((d) => d.compareTo(today) >= 0).toList();
    final past = _off.length - upcoming.length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSection(
          inset: 56,
          children: [
            if (upcoming.isEmpty) const Padding(padding: EdgeInsets.symmetric(vertical: 8), child: TkQuiet('No days off coming up.')),
            for (final d in upcoming)
              TkListRow(
                title: '${dayLabel(d)} ${d.substring(0, 4)}',
                icon: 'b-calendar',
                chevron: false,
                merge: false,
                trailing: TkInWords(
                  label: 'Remove',
                  size: 15,
                  danger: true,
                  semantics: 'Remove day off ${dayLabel(d)} ${d.substring(0, 4)}',
                  onTap: () => setState(() => _off.remove(d)),
                ),
              ),
            TkListRow(title: 'Add a day off', icon: 'plus', accent: true, chevron: false, onTap: _off.length >= maxDaysOff ? null : () => _addOff(today)),
          ],
        ),
        if (past > 0) ...[
          const SizedBox(height: 6),
          tkOnLine(const TkOpenLine()),
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 16, 4, 4),
            child: Wrap(
              alignment: WrapAlignment.spaceBetween,
              spacing: 12,
              runSpacing: 6,
              children: [
                Text(past == 1 ? '1 past day off' : '$past past days off', style: tkText(size: 15, lineHeight: 1.35, color: t.muted)),
                TkInWords(label: 'Remove past days off', size: 15, flush: true, onTap: () => setState(() => _off.removeWhere((d) => d.compareTo(today) < 0))),
              ],
            ),
          ),
        ],
      ],
    );
  }

  Future<void> _addOff(String today) async {
    final now = DateTime.parse('${today}T12:00:00');
    final d = await showDatePicker(context: context, initialDate: now, firstDate: now, lastDate: now.add(const Duration(days: 730)));
    if (d == null || !mounted) return;
    final key = '${d.year}-${'${d.month}'.padLeft(2, '0')}-${'${d.day}'.padLeft(2, '0')}';
    if (!_off.contains(key)) setState(() => _off = [..._off, key]..sort());
  }

  Widget _aheadEditor(TkTokens t) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 10),
    child: TkStepper(
      label: 'Days ahead',
      big: true,
      value: _aheadDays,
      max: 180,
      under: Text('${_aheadDays == 1 ? 'day' : 'days'} · up to 180', style: tkText(size: 14, color: t.muted)),
      onChanged: (v) => setState(() => _ahead.text = v < 1 ? '1' : '$v'),
    ),
  );

  Widget _noticeBox(String label, Notice n) => TkFormGroup(
    children: [
      const SizedBox.shrink(),
      TkKitField(
        label: 'Amount',
        child: Semantics(
          label: '$label, amount',
          child: TkTextBox(controller: n.text, money: true, figure: 31, autofocus: true, hint: n.hours ? '2' : '120'),
        ),
      ),
      TkChoiceChips<bool>(label: '$label, unit', chips: const [(false, 'Minutes'), (true, 'Hours')], on: n.hours, onPick: (v) => setState(() => n.hours = v)),
    ],
  );
}

/// StorefrontBookings.tsx MoveDialog: a new day and time, in Lagos time.
class _MoveForm extends StatefulWidget {
  const _MoveForm({required this.auth, required this.booking});
  final Auth auth;
  final Map<String, dynamic> booking;

  @override
  State<_MoveForm> createState() => _MoveFormState();
}

class _MoveFormState extends State<_MoveForm> with TkSending {
  late final _day = TextEditingController(
    text: dayWritten(widget.booking['starts_at'] != null ? lagosDay(widget.booking['starts_at'] as String) : lagosDay(DateTime.now().toUtc().toIso8601String())),
  )..addListener(() => setState(() {}));
  late final _time = TextEditingController(text: widget.booking['starts_at'] != null ? lagosTime(widget.booking['starts_at'] as String) : '')
    ..addListener(() => setState(() {}));

  @override
  void dispose() {
    _day.dispose();
    _time.dispose();
    super.dispose();
  }

  /// A date saved on one of the owner's things as the new date (saved
  /// objects §6.4), one picker at a time.
  bool _picking = false;
  Future<void> _dayFromSaved() async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      final d = await pickSavedDate(context, widget.auth);
      if (d != null && mounted) _day.text = isDay(d) ? dayWritten(d) : d;
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  /// bookings.ts moveProblem.
  String? get _problem {
    final d = dayTyped(_day.text);
    if (d == null) return 'Choose the new date.';
    if (d.compareTo(lagosDay(DateTime.now().toUtc().toIso8601String())) < 0) return 'Choose a date from today.';
    return !_hhmm.hasMatch(_time.text.trim()) ? 'Choose the new time.' : null;
  }

  bool get _same {
    final s = widget.booking['starts_at'] as String?;
    return s != null && lagosDay(s) == dayTyped(_day.text) && lagosTime(s) == _time.text.trim();
  }

  Future<void> _move() {
    final startsAt = '${dayTyped(_day.text)}T${_time.text.trim()}:00+01:00';
    return sending(() async {
      final r = (await widget.auth.transport.send(
        'POST',
        '/v1/storefront/bookings/${Uri.encodeComponent(widget.booking['reference'] as String)}/move',
        body: {'starts_at': startsAt},
      ) as Map)['booking'];
      return (r as Map).cast<String, dynamic>();
    });
  }

  @override
  Widget build(BuildContext context) {
    final b = widget.booking;
    final day = dayTyped(_day.text);
    final problem = _problem;
    // Not said while a day is still being typed.
    final wrong = day == null && _day.text.trim().length >= 10 ? 'That is not a date.' : (problem == 'Choose a date from today.' ? problem : null);
    // A time not written as it is read ("2pm"), said once it is more than begun.
    final time = _time.text.trim();
    final badTime = !_hhmm.hasMatch(time) && (time.length >= 5 || RegExp('[a-zA-Z]').hasMatch(time)) ? 'Write it as 14:00.' : null;
    return TkFormSheet(
      title: 'Move booking ${b['reference']}',
      fit: true,
      action: busy ? 'Moving…' : 'Move',
      onAction: busy || problem != null || _same ? null : _move,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkSheetWords(
          '${b['service_name'] ?? ''}${b['starts_at'] != null ? ', now ${whenLabel(b['starts_at'] as String)}' : ''}. Choose a free time in Lagos time; the customer is texted the new one.',
        ),
        TkFormGroup(
          children: [
            TkTwoFields(
              TkKitField(
                label: 'New date',
                error: wrong,
                hint: wrong == null && day != null ? dayLabel(day) : null,
                child: TkTextBox(controller: _day, hint: '14 Nov 2026'),
              ),
              TkKitField(
                label: 'New time',
                error: badTime,
                child: TkTextBox(controller: _time, hint: '10:30'),
              ),
              wide: 1.5,
            ),
            Align(
              alignment: Alignment.centerLeft,
              child: SavedButton(label: 'A saved date', semantics: 'Pick a date from your saved things', picking: _picking, busy: busy, onPressed: _dayFromSaved),
            ),
          ],
        ),
        if (error != null) TkWrong(error!),
      ],
    );
  }
}

/// One booking (docs/spec/mobile-app-look.md, "The remaining screens"):
/// the customer with Call and Text; Move to a free time, picked by day and
/// time; or Cancel booking. It closes with what to say.
class BookingSheet extends StatefulWidget {
  const BookingSheet({super.key, required this.auth, required this.booking});
  final Auth auth;
  final Map<String, dynamic> booking;

  @override
  State<BookingSheet> createState() => _BookingSheetState();
}

class _BookingSheetState extends State<BookingSheet> with TkSending {
  List<String>? _days;
  String _day = '';
  List<String>? _times;
  String _time = '';
  bool _cantRead = false;

  /// Who booked, in full, once asked for: a booking comes with its phone
  /// hidden, and seeing it is kept in the record (pii.reveal).
  Map<String, dynamic>? _customer;

  Future<void> _showNumber() async {
    if (busy) return;
    setState(() => (busy = true, error = null));
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/storefront/orders/${Uri.encodeComponent(_ref)}', query: {'reveal': 'true'}) as Map).cast<String, dynamic>();
      if (mounted) setState(() => _customer = ((r['order'] as Map?)?['customer'] as Map?)?.cast<String, dynamic>());
    } on Object catch (e) {
      if (mounted) setState(() => error = errorWords(e));
    }
    if (mounted) setState(() => busy = false);
  }

  Map<String, dynamic> get _b => widget.booking;
  String get _ref => _b['reference'] as String? ?? '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  /// The day asked for last: an earlier one's answer is dropped.
  int _asked = 0;

  Future<void> _load([String day = '']) async {
    final asked = ++_asked;
    setState(() {
      _times = null;
      _time = '';
      error = null;
      if (day.isNotEmpty) _day = day;
    });
    try {
      final r = (await widget.auth.transport.send(
        'GET',
        '/v1/storefront/bookings/${Uri.encodeComponent(_ref)}/times',
        query: {if (day.isNotEmpty) 'day': day},
      ) as Map).cast<String, dynamic>();
      if (!mounted || asked != _asked) return;
      setState(() {
        _days = [for (final d in (r['days'] as List? ?? const [])) '$d'];
        _day = r['day'] as String? ?? '';
        _times = [for (final t in (r['times'] as List? ?? const [])) '$t'];
        _cantRead = false;
      });
    } on Object catch (e) {
      // The days already read stay, to pick another or this one again.
      if (mounted && asked == _asked) setState(() => (error = errorWords(e), _cantRead = true, _days ??= const [], _times = const [], _day = ''));
    }
  }

  Future<void> _move() async {
    if (_time.isEmpty) return;
    final time = _time;
    await sending(() async {
      final r = (await widget.auth.transport.send('POST', '/v1/storefront/bookings/${Uri.encodeComponent(_ref)}/move', body: {'starts_at': time}) as Map)['booking'] as Map;
      return movedLine(r);
    });
  }

  Future<void> _cancel() async {
    if (!await askCancelBooking(context, _b) || !mounted) return;
    await sending(() => cancelBooking(widget.auth, _b));
  }

  /// The days across: those with a free time, and the others between them
  /// quiet, so a week reads as a week (a gap of over a week is left out).
  List<TkDay> _strip() {
    final free = _days ?? const <String>[];
    final out = <TkDay>[];
    TkDay day(String d, bool on) => (key: d, top: dayLabel(d).split(' ').first, number: '${int.parse(d.substring(8))}', said: dayLabel(d), free: on);
    for (final d in free) {
      if (out.isNotEmpty) {
        final gap = [for (var n = addDays(out.last.key, 1); n.compareTo(d) < 0 && n.compareTo(addDays(out.last.key, 9)) < 0; n = addDays(n, 1)) n];
        if (gap.length <= 7) out.addAll([for (final g in gap) day(g, false)]);
      }
      out.add(day(d, true));
    }
    return out;
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = _customer ?? (_b['customer'] as Map?)?.cast<String, dynamic>() ?? const {};
    final name = (c['name'] as String? ?? '').isEmpty ? 'The customer' : c['name'] as String;
    final phone = c['phone'] as String? ?? '';
    final shown = phone.isNotEmpty && !phone.contains('•');
    final service = (_b['service_name'] as String? ?? '').isEmpty ? 'Booking' : _b['service_name'] as String;
    final line = [service, if (_b['starts_at'] != null) whenLabel(_b['starts_at'] as String), 'Booking $_ref'].join(' · ');
    return TkSheet(
      title: 'Booking $_ref',
      head: false,
      fit: true,
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 4, 16, 16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            // Who it is, then Call and Text.
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const SizedBox(width: 44),
                Expanded(child: ExcludeSemantics(child: Center(child: Padding(padding: const EdgeInsets.only(top: 6), child: TkFace(tkInitials(name), size: 64))))),
                TkHeadButton(icon: 'close', label: 'Close', onTap: () => Navigator.of(context).pop()),
              ],
            ),
            const SizedBox(height: 12),
            Semantics(header: true, child: Text(name, textAlign: TextAlign.center, style: tkOpenType(name, size: 24, lineHeight: 1.2, color: t.text))),
            const SizedBox(height: 4),
            Text(line, textAlign: TextAlign.center, style: tkText(size: 15.5, lineHeight: 1.4, color: t.muted)),
            if (phone.isNotEmpty) Text(shown ? groupedPhone(phone) : phone, textAlign: TextAlign.center, style: tkText(size: 14, lineHeight: 1.45, color: t.muted)),
            if (shown) ...[
              const SizedBox(height: 14),
              Wrap(
                alignment: WrapAlignment.center,
                spacing: 38,
                runSpacing: 10,
                children: [
                  TkInWords(label: 'Call', icon: 'b-phone', worded: true, size: 15, semantics: 'Call $phone', onTap: () => openOrSay(context, () => callPhone(phone), 'That number could not be called.')),
                  TkInWords(label: 'Text', icon: 'b-chat', worded: true, size: 15, semantics: 'Text $phone', onTap: () => openOrSay(context, () => textPhone(phone), 'That number could not be texted.')),
                ],
              ),
            ],
            if (!shown && phone.isNotEmpty && widget.auth.can('pii.reveal')) ...[
              const SizedBox(height: 14),
              Center(child: TkInWords(label: 'Show number', icon: 'b-phone', worded: true, size: 15, onTap: busy ? null : _showNumber)),
            ],
            const SizedBox(height: 18),
            tkOnLine(const TkOpenLine()),
            const SizedBox(height: 16),
            tkOnLine(Semantics(header: true, child: Text('Move to', style: tkOpenType('Move to', size: 19, lineHeight: 1.25, color: t.text)))),
            const SizedBox(height: 10),
            if (_days == null)
              const TkLoading(rows: 1, label: 'Loading free times…')
            else if (_days!.isEmpty && !_cantRead)
              const TkQuiet('No free time to move it to in the days you take bookings.')
            else if (_days!.isNotEmpty) ...[
              TkWide(child: TkDayStrip(label: 'Days', plain: true, days: _strip(), on: _day, onPick: (d) => d == _day ? null : _load(d))),
              if (_times == null)
                const TkLoading(rows: 1, label: 'Loading free times…')
              else if (_times!.isNotEmpty)
                tkOnLine(
                  TkChoiceChips<String>(label: 'Times on ${dayLabel(_day)}', chips: [for (final x in _times!) (x, lagosTime(x))], on: _time, onPick: (x) => setState(() => _time = x)),
                ),
              const SizedBox(height: 12),
              TkQuiet('Free times only · the customer is texted the new time${_b['status'] == 'received' ? ' once you accept it' : ''}'),
            ],
            if (error != null) TkWrong(error!),
            TkWordsLine(
              top: 12,
              tkOnLine(
                TkInWords(
                  label: 'Type a day and time instead',
                  size: 15,
                  flush: true,
                  onTap: () async {
                    final said = await typeMove(context, widget.auth, _b);
                    if (said != null && context.mounted) Navigator.of(context).pop(said);
                  },
                ),
              ),
            ),
          ],
        ),
      ),
      bareFooter: true,
      footer: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkCta(label: busy ? 'Moving…' : (_time.isEmpty ? 'Move' : 'Move to ${whenLabel(_time)}'), onTap: busy || _time.isEmpty ? null : _move),
          const SizedBox(height: 6),
          TkGhostButton(label: 'Cancel booking', danger: true, onTap: busy ? null : _cancel),
        ],
      ),
    );
  }
}
