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
import '../kit/modal.dart';
import 'groups.dart' show askSure;
import '../kit/page.dart';
import '../app/links.dart' show callPhone, textPhone;
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox, showTkSheet;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'storefront_orders_page.dart' show groupedPhone;
import 'book_sheet.dart' show dayLabel, formatDuration, lagosDay, lagosTime, servicePrice, whenLabel;
import 'saved_fill.dart' show SavedButton, pickSavedDate;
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
    final v = text.text.trim();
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
      '${b['paid_at'] != null ? ' They have paid, so the booking shows as Refund due until you refund them in Paystack.' : ''}',
  ok: 'Cancel the booking',
  cancel: 'Keep it',
  danger: true,
  icon: 'b-calendar',
);

/// Cancels [b]; answers what to say.
Future<String> cancelBooking(Auth auth, Map<String, dynamic> b, {String reason = ''}) async {
  final body = {if (reason.trim().isNotEmpty) 'reason': reason.trim()};
  final r = (await auth.transport.send('POST', '/v1/storefront/bookings/${Uri.encodeComponent(b['reference'] as String)}/cancel', body: body) as Map)['booking'] as Map;
  return r['status'] == 'refund_due' ? '${r['reference']} is cancelled. They had paid: refund them in Paystack.' : '${r['reference']} is cancelled; the customer is told.';
}

/// StorefrontBookings.tsx MoveDialog: a new day and time; answers what to
/// say, or null when it was not moved.
Future<String?> moveBooking(BuildContext context, Auth auth, Map<String, dynamic> b) => showTkSheet<String>(context, (_) => BookingSheet(auth: auth, booking: b));

/// The move by a typed day and time, where the free times cannot be read.
Future<String?> typeMove(BuildContext context, Auth auth, Map<String, dynamic> b) async {
  final moved = await showTkModal<Map<String, dynamic>>(context, title: 'Move booking ${b['reference']}', builder: (_) => _MoveForm(auth: auth, booking: b));
  if (moved == null) return null;
  return '${moved['reference']} is moved to ${moved['starts_at'] != null ? whenLabel(moved['starts_at'] as String) : 'its new time'}; the customer is told.';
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

class BookingsPage extends StatefulWidget {
  const BookingsPage({super.key, required this.auth, this.now});
  final Auth auth;

  /// The clock, for tests; the device's when not given.
  final DateTime Function()? now;

  @override
  State<BookingsPage> createState() => _BookingsPageState();
}

class _BookingsPageState extends State<BookingsPage> {
  DateTime _now() => (widget.now ?? DateTime.now)();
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

  Transport get _t => widget.auth.transport;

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

  String _why(Object e) => e is ApiError ? e.message : 'You’re offline. This shows when you’re back online.';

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
    try {
      final r = await _t.send('GET', '/v1/storefront/bookings', query: {'from': from, 'to': addDays(from, _range == 'week' ? 7 : 31)});
      if (mounted) setState(() => (_bookings = _maps((r as Map)['bookings']), _error = null));
    } on ApiError catch (e) {
      if (mounted) setState(() => e.status == 404 ? _noBookings = true : _error = e.message);
    } on Offline catch (e) {
      if (mounted) setState(() => _error = _why(e));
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
    final said = await moveBooking(context, widget.auth, b);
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
    // As drawn (21 December 2026): what is to come large, the range as a
    // switch, each booking by day (who and the service, the time and its
    // state, a call icon); then how bookings are taken, each a row that
    // opens its own sheet.
    return TkPageScreen(
      title: 'Bookings',
      backLabel: 'Back to Services',
      onRefresh: () => Future.wait([_loadServices(), _loadBookings()]),
      description: 'Appointments customers book on your storefront, and the services and hours they book from. Tap a booking to move or cancel it.\n\nTimes are in Lagos time, offered in steps of each service’s duration plus its buffer. Days off are dates with no bookings, such as public holidays. Notice is the earliest a booking may start, from now; customers may move or cancel up to the cut-off before the start (2 hours each when left empty).\n\nYou confirm each booking in the approval request Taskiem sends you in WhatsApp or Telegram, unless bookings confirm by themselves.',
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (_noStorefront) Text('You have no storefront yet. Create your storefront first, then set up bookings here.', style: tkHint(t)),
        if (sf == null && !_noStorefront && _error == null) Text('Loading your storefront…', style: tkHint(t)),
        if (sf != null) ...[..._list(t), _setup(t, sf)],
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
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkEyebrow(_range == 'week' ? 'This week' : 'Next 30 days', color: t.muted, trailing: all.length == 1 ? '1 booking' : '${all.length} bookings'),
            const SizedBox(height: 4),
            Text('$toCome to come', style: tkFigure(context)),
            if (waiting > 0) Text('$waiting waiting for you to accept', style: tkText(size: 13.5, color: look.orangeInk)),
          ],
        ),
      TkChips<String>(
        label: 'Bookings in',
        padding: EdgeInsets.zero,
        chips: const [('week', 'This week'), ('month', 'Next 30 days')],
        on: _range,
        onPick: (v) {
          if (v == _range) return;
          setState(() => _range = v);
          _loadBookings();
        },
      ),
      if (_notice.isNotEmpty) Semantics(liveRegion: true, child: Text(_notice, style: tkText(size: 14, color: t.text))),
      if (_noBookings)
        Text('This Taskiem does not take storefront bookings yet.', style: tkHint(t))
      else if (groups == null)
        Text('Loading bookings…', style: tkHint(t))
      else if (groups.isEmpty)
        Text('No bookings ${_range == 'week' ? 'this week' : 'in the next 30 days'}.', style: tkHint(t))
      else
        for (final g in groups)
          TkSection(
            title: g.label,
            children: [for (final b in g.bookings) _row(t, b)],
          ),
    ];
  }

  Widget _row(TkTokens t, Map<String, dynamic> b) {
    final look = TkLook.of(context);
    final c = (b['customer'] as Map?)?.cast<String, dynamic>() ?? const {};
    final name = c['name'] as String? ?? '';
    final phone = c['phone'] as String? ?? '';
    final service = (b['service_name'] as String? ?? '').isEmpty ? 'Booking' : b['service_name'] as String;
    final st = orderStatus(b['status'] as String? ?? '');
    final open = canChange(b);
    // Its state in words: coloured only when it waits on you or did not go ahead.
    final ink = switch (st.tone) {
      Tone.warn => look.orangeInk,
      Tone.danger => look.redInk,
      _ => t.muted,
    };
    return MergeSemantics(
      child: Semantics(
        button: open,
        label: open ? 'Move or cancel $service ${b['reference']}' : null,
        child: TkPress(
          onTap: open ? () => _open(b) : null,
          scale: 0.985,
          child: Opacity(
            opacity: b['status'] == 'cancelled' ? 0.6 : 1,
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 10),
              child: Row(
                children: [
                  TkFace(tkInitials(name.isEmpty ? service : name), size: 44),
                  const SizedBox(width: 14),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text([if (name.isNotEmpty) name, service].join(' · '), style: tkText(size: 16, color: t.text)),
                        const SizedBox(height: 2),
                        Text.rich(
                          TextSpan(
                            children: [
                              TextSpan(text: timeSpan(b), style: tkText(size: 13.5, color: t.muted).copyWith(fontFeatures: tkTabular)),
                              TextSpan(text: ' · ', style: tkText(size: 13.5, color: t.muted)),
                              TextSpan(text: st.label, style: tkText(size: 13.5, color: ink)),
                              // Its reference, for a customer who calls about it.
                              if ((b['reference'] as String? ?? '').isNotEmpty) TextSpan(text: ' · ${b['reference']}', style: tkText(size: 13.5, color: t.muted)),
                            ],
                          ),
                        ),
                      ],
                    ),
                  ),
                  if (phone.isNotEmpty && !phone.contains('•'))
                    TkHeadButton(
                      icon: 'b-phone',
                      label: 'Call ${c['name'] ?? phone}',
                      onCard: true,
                      onTap: () => openOrSay(context, () => callPhone(phone), 'That number could not be called.'),
                    ),
                ],
              ),
            ),
          ),
        ),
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

  Widget _setup(TkTokens t, Map<String, dynamic> sf) {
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
          children: [
            TkListRow(
              title: 'Services',
              sub: servicesLine,
              icon: 'b-list',
              amount: has && services.length > 1 ? '${services.length}' : null,
              onTap: _openServices,
            ),
            TkListRow(title: 'Booking hours', sub: _hoursLine, icon: 'b-clock', onTap: () => _edit('Booking hours', _hoursEditor)),
            TkListRow(title: 'Days off', sub: _offLine, icon: 'b-calendar', onTap: () => _edit('Days off', _offEditor)),
            TkListRow(title: 'How far ahead', amount: '$_aheadDays days', icon: 'b-arrow', onTap: () => _edit('How far ahead', _aheadEditor)),
            TkListRow(
              title: 'Soonest a booking can start',
              amount: _length(_soonest),
              icon: 'b-bolt',
              onTap: () => _edit('Soonest a booking can start', (t) => _noticeBox(t, 'From now', _soonest)),
            ),
            TkListRow(
              title: 'Change or cancel',
              sub: 'Up to ${_length(_cutoff)} before the start',
              icon: 'b-swap',
              onTap: () => _edit('Change or cancel up to', (t) => _noticeBox(t, 'Before the start', _cutoff)),
            ),
            TkListRow(
              title: 'Confirm by themselves',
              sub: 'Without you accepting each one',
              icon: 'b-check',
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
        if (_settingsNotice.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 10),
            child: Semantics(liveRegion: true, child: Text(_settingsNotice, style: tkText(size: 13.5, color: t.muted))),
          ),
        if (_saveError != null) Padding(padding: const EdgeInsets.only(top: 10), child: TkErrorBox(_saveError!)),
      ],
    );
  }

  /// One part of the set-up in its sheet: Save sends the whole set-up;
  /// closed without saving, the part goes back as it was.
  Future<void> _edit(String title, Widget Function(TkTokens) body) async {
    setState(() => (_saveError = null, _settingsNotice = ''));
    await showTkSheet<void>(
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
            action: _busy ? 'Saving…' : 'Save',
            onAction: can
                ? () async {
                    await _save();
                    if (_saveError == null && sheet.mounted) Navigator.of(sheet).pop();
                  }
                : null,
            children: [
              body(t),
              for (final p in problems) Text(p, style: tkText(size: 13.5, weight: 600, color: t.danger)),
              if (_saveError != null) TkErrorBox(_saveError!),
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
    await showTkSheet<void>(
      context,
      (sheet) => ListenableBuilder(
        listenable: _tick,
        builder: (ctx, _) {
          final t = TkTheme.tokens(ctx);
          return TkFormSheet(
            title: 'Services',
            action: 'Done',
            onAction: () => Navigator.of(sheet).pop(),
            children: [
              if (_services == null && _servicesError != null)
                TkErrorBox(_servicesError!)
              else if (_services == null)
                Text('Loading your services…', style: tkHint(t))
              else if (_services!.isEmpty)
                Text('No services yet. Add them from Services in the chat.', style: tkHint(t))
              else
                for (final s in _services!)
                  TkListRow(
                    title: s['name'] as String? ?? '',
                    sub: [formatDuration(_int(s['duration_minutes'])), servicePrice(s)].where((x) => x.isNotEmpty).join(' · '),
                    icon: 'b-clock',
                    chevron: false,
                  ),
              Text('Add and change services from Services in the chat.', style: tkText(size: 13, color: t.muted)),
            ],
          );
        },
      ),
    );
  }

  Widget _timeBox(TextEditingController c, String label) => SizedBox(
    width: 96,
    child: Semantics(
      label: label,
      child: TkTextBox(controller: c, hint: '09:00', height: 44, size: 16),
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
      if (_sameAsHours && !_days.any((d) => d.open))
        Semantics(
          liveRegion: true,
          child: Text('Your page has no opening hours, so no times can be booked.', style: tkText(size: 13.5, color: t.danger)),
        ),
      for (var i = 0; i < 7; i++)
        if (_sameAsHours)
          TkListRow(title: days[i], leading: const SizedBox.shrink(), chevron: false, amount: _days[i].open ? _days[i].spans.map((s) => '${s.open.text} to ${s.close.text}').join(', ') : 'Closed')
        else ...[
          TkListRow(
            title: days[i],
            leading: const SizedBox.shrink(),
            chevron: false,
            onTap: () => setState(() => _days[i].open = !_days[i].open),
            trailing: TkSwitch(label: '${days[i]} open for bookings', on: _days[i].open, onChanged: (v) => setState(() => _days[i].open = v)),
          ),
          if (_days[i].open) ...[
            for (var n = 0; n < _days[i].spans.length; n++)
              Padding(
                padding: const EdgeInsets.only(bottom: 6),
                child: Wrap(
                  crossAxisAlignment: WrapCrossAlignment.center,
                  runSpacing: 6,
                  children: [
                    _timeBox(_days[i].spans[n].open, '${days[i]} bookings from${_days[i].spans.length > 1 ? ' (period ${n + 1})' : ''}'),
                    Padding(padding: const EdgeInsets.symmetric(horizontal: 8), child: Text('to', style: tkText(size: 15, color: t.text))),
                    _timeBox(_days[i].spans[n].close, '${days[i]} bookings until${_days[i].spans.length > 1 ? ' (period ${n + 1})' : ''}'),
                    if (_days[i].spans.length > 1)
                      TkTextButton(
                        label: 'Remove',
                        semantics: 'Remove ${days[i]} period ${n + 1}',
                        onTap: () {
                          final gone = _days[i].spans[n];
                          setState(() => _days[i].spans.removeAt(n));
                          WidgetsBinding.instance.addPostFrameCallback((_) {
                            gone.open.dispose();
                            gone.close.dispose();
                          });
                        },
                      ),
                  ],
                ),
              ),
            if (_days[i].spans.length < maxOpenings)
              Align(
                alignment: Alignment.centerLeft,
                child: TkTextButton(
                  label: 'Add a period',
                  semantics: 'Add a booking period on ${days[i]}',
                  onTap: () => setState(() {
                    final s = _Span('', '');
                    s.open.addListener(() => setState(() {}));
                    s.close.addListener(() => setState(() {}));
                    _days[i].spans.add(s);
                  }),
                ),
              ),
          ],
        ],
    ],
  );

  Widget _offEditor(TkTokens t) {
    final today = _today();
    final upcoming = _off.where((d) => d.compareTo(today) >= 0).toList();
    final past = _off.length - upcoming.length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (upcoming.isEmpty)
          Text('No days off coming up.', style: tkHint(t))
        else
          for (final d in upcoming)
            TkListRow(
              title: '${dayLabel(d)} ${d.substring(0, 4)}',
              icon: 'b-calendar',
              chevron: false,
              merge: false,
              trailing: TkTextButton(
                label: 'Remove',
                semantics: 'Remove day off ${dayLabel(d)} ${d.substring(0, 4)}',
                onTap: () => setState(() => _off.remove(d)),
              ),
            ),
        if (past > 0)
          TkListRow(
            title: past == 1 ? '1 past day off' : '$past past days off',
            icon: 'b-clock',
            chevron: false,
            merge: false,
            trailing: TkTextButton(label: 'Remove past days off', onTap: () => setState(() => _off.removeWhere((d) => d.compareTo(today) < 0))),
          ),
        Align(
          alignment: Alignment.centerLeft,
          child: TkTextButton(
            label: 'Add a day off',
            onTap: _off.length >= maxDaysOff ? null : () => _addOff(today),
          ),
        ),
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

  Widget _aheadEditor(TkTokens t) => TkListRow(
    title: 'Days ahead customers may book',
    sub: 'Up to 180',
    chevron: false,
    merge: false,
    trailing: TkStepper(
      label: 'Days ahead',
      value: _aheadDays,
      max: 180,
      onChanged: (v) => setState(() => _ahead.text = v < 1 ? '1' : '$v'),
    ),
  );

  Widget _noticeBox(TkTokens t, String label, Notice n) => Row(
    children: [
      SizedBox(
        width: 110,
        child: Semantics(
          label: '$label, amount',
          child: TkTextBox(controller: n.text, money: true, height: 44, size: 16, hint: n.hours ? '2' : '120'),
        ),
      ),
      const SizedBox(width: 8),
      SizedBox(
        width: 130,
        child: TkPickBox(
          label: '$label, unit: ${n.hours ? 'hours' : 'minutes'}',
          shown: n.hours ? 'hours' : 'minutes',
          onTap: () async {
            final u = await showTkModalChoices(
              context,
              title: '$label, unit',
              value: n.hours ? 'hours' : 'minutes',
              choices: const [('hours', 'hours'), ('minutes', 'minutes')],
            );
            if (u != null) setState(() => n.hours = u == 'hours');
          },
        ),
      ),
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

class _MoveFormState extends State<_MoveForm> {
  late final _day = TextEditingController(
    text: widget.booking['starts_at'] != null ? lagosDay(widget.booking['starts_at'] as String) : lagosDay(DateTime.now().toUtc().toIso8601String()),
  )..addListener(() => setState(() {}));
  late final _time = TextEditingController(text: widget.booking['starts_at'] != null ? lagosTime(widget.booking['starts_at'] as String) : '')
    ..addListener(() => setState(() {}));
  bool _busy = false;
  String? _error;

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
      if (d != null && mounted) _day.text = d;
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  /// bookings.ts moveProblem.
  String? get _problem {
    final d = _day.text.trim();
    if (!isDay(d)) return 'Choose the new date.';
    if (d.compareTo(lagosDay(DateTime.now().toUtc().toIso8601String())) < 0) return 'Choose a date from today.';
    return !_hhmm.hasMatch(_time.text.trim()) ? 'Choose the new time.' : null;
  }

  bool get _same {
    final s = widget.booking['starts_at'] as String?;
    return s != null && lagosDay(s) == _day.text.trim() && lagosTime(s) == _time.text.trim();
  }

  Future<void> _move() async {
    setState(() => (_busy = true, _error = null));
    try {
      final r = (await widget.auth.transport.send(
        'POST',
        '/v1/storefront/bookings/${Uri.encodeComponent(widget.booking['reference'] as String)}/move',
        body: {'starts_at': '${_day.text.trim()}T${_time.text.trim()}:00+01:00'},
      ) as Map)['booking'];
      if (mounted) Navigator.of(context).pop((r as Map).cast<String, dynamic>());
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final b = widget.booking;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          '${b['service_name'] ?? ''}${b['starts_at'] != null ? ', now ${whenLabel(b['starts_at'] as String)}' : ''}. Choose a free time in Lagos time; the customer is texted the new one.',
          style: tkHint(t),
        ),
        const SizedBox(height: 14),
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: TkKitField(
                label: 'New date',
                child: TkTextBox(controller: _day, hint: '2026-12-01'),
              ),
            ),
            const SizedBox(width: 10),
            SizedBox(
              width: 110,
              child: TkKitField(
                label: 'New time',
                child: TkTextBox(controller: _time, hint: '10:30'),
              ),
            ),
          ],
        ),
        const SizedBox(height: 8),
        Align(
          alignment: Alignment.centerLeft,
          child: SavedButton(label: 'A saved date', semantics: 'Pick a date from your saved things', picking: _picking, busy: _busy, onPressed: _dayFromSaved),
        ),
        if (_date.hasMatch(_day.text.trim()))
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Text(
              _problem == 'Choose the new date.' ? 'That is not a date.' : (_problem == 'Choose a date from today.' ? _problem! : dayLabel(_day.text.trim())),
              style: _problem == 'Choose the new time.' || _problem == null ? tkHint(t) : tkText(size: 13, weight: 600, color: t.danger),
            ),
          ),
        if (_error != null) Padding(padding: const EdgeInsets.only(top: 10), child: TkErrorBox(_error!)),
        const SizedBox(height: 14),
        Semantics(
          button: true,
          enabled: !(_busy || _problem != null || _same),
          label: 'Move',
          excludeSemantics: true,
          onTap: _busy || _problem != null || _same ? null : _move,
          child: TkCta(label: _busy ? 'Moving…' : 'Move', onTap: _busy || _problem != null || _same ? null : _move),
        ),
        Center(child: TkTextButton(label: 'Cancel', onTap: () => Navigator.of(context).pop())),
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

class _BookingSheetState extends State<BookingSheet> {
  List<String>? _days;
  String _day = '';
  List<String>? _times;
  String _time = '';
  String? _error;
  bool _busy = false;
  bool _cantRead = false;

  Map<String, dynamic> get _b => widget.booking;
  String get _ref => _b['reference'] as String? ?? '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load([String day = '']) async {
    setState(() => (_times = null, _time = ''));
    try {
      final r = (await widget.auth.transport.send(
        'GET',
        '/v1/storefront/bookings/${Uri.encodeComponent(_ref)}/times',
        query: {if (day.isNotEmpty) 'day': day},
      ) as Map).cast<String, dynamic>();
      if (!mounted) return;
      setState(() {
        _days = [for (final d in (r['days'] as List? ?? const [])) '$d'];
        _day = r['day'] as String? ?? '';
        _times = [for (final t in (r['times'] as List? ?? const [])) '$t'];
      });
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _cantRead = true, _days = const [], _times = const []));
    }
  }

  Future<void> _move() async {
    if (_time.isEmpty) return;
    setState(() => (_busy = true, _error = null));
    try {
      final r = (await widget.auth.transport.send('POST', '/v1/storefront/bookings/${Uri.encodeComponent(_ref)}/move', body: {'starts_at': _time}) as Map)['booking'] as Map;
      if (!mounted) return;
      Navigator.of(context).pop('${r['reference']} is moved to ${r['starts_at'] != null ? whenLabel(r['starts_at'] as String) : 'its new time'}; the customer is told.');
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  Future<void> _cancel() async {
    if (!await askCancelBooking(context, _b) || !mounted) return;
    setState(() => (_busy = true, _error = null));
    try {
      final said = await cancelBooking(widget.auth, _b);
      if (mounted) Navigator.of(context).pop(said);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final c = (_b['customer'] as Map?)?.cast<String, dynamic>() ?? const {};
    final name = c['name'] as String? ?? '';
    final phone = c['phone'] as String? ?? '';
    final shown = phone.isNotEmpty && !phone.contains('•');
    final service = (_b['service_name'] as String? ?? '').isEmpty ? 'Booking' : _b['service_name'] as String;
    Widget chip(String words, bool on, VoidCallback tap, {String? label}) => TapArea(
      child: Semantics(
        button: true,
        selected: on,
        label: label ?? words,
        excludeSemantics: true,
        onTap: tap,
        child: GestureDetector(
          onTap: tap,
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
            // As the app's chips (calm): the chosen one tinted green.
            decoration: BoxDecoration(color: on ? look.chipOn : look.soft, borderRadius: BorderRadius.circular(999)),
            child: Text(words, style: tkText(size: 14, weight: 500, color: on ? look.chipOnInk : look.icon)),
          ),
        ),
      ),
    );
    return TkFormSheet(
      title: 'Booking $_ref',
      crumb: '$service${_b['starts_at'] != null ? ' · ${whenLabel(_b['starts_at'] as String)}' : ''}',
      action: _busy ? 'Moving…' : 'Move',
      onAction: _busy || _time.isEmpty ? null : _move,
      second: 'Cancel booking',
      secondDanger: true,
      onSecond: _busy ? null : _cancel,
      children: [
        // The customer, with Call and Text as round icons beside them.
        TkPersonCard(
          name: name.isEmpty ? 'The customer' : name,
          sub: shown ? groupedPhone(phone) : phone,
          actions: const [],
          trailing: !shown
              ? null
              : Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    TkHeadButton(icon: 'b-phone', label: 'Call $phone', onCard: true, onTap: () => openOrSay(context, () => callPhone(phone), 'That number could not be called.')),
                    const SizedBox(width: 8),
                    TkHeadButton(icon: 'b-chat', label: 'Text $phone', onCard: true, onTap: () => openOrSay(context, () => textPhone(phone), 'That number could not be texted.')),
                  ],
                ),
        ),
        Text('Move to', style: tkText(size: 13.5, weight: 500, color: t.muted)),
        if (_days == null)
          const TkLoading(rows: 1, label: 'Loading free times…')
        else if (_days!.isEmpty && !_cantRead)
          Text('No free time to move it to in the days you take bookings.', style: tkHint(t))
        else ...[
          Wrap(spacing: 8, runSpacing: 8, children: [for (final d in _days!) chip(dayLabel(d), d == _day, () => d == _day ? null : _load(d))]),
          if (_times == null)
            const TkLoading(rows: 1, label: 'Loading free times…')
          else
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [for (final x in _times!) chip(lagosTime(x), x == _time, () => setState(() => _time = x), label: '${dayLabel(_day)}, ${lagosTime(x)}')],
            ),
          if (!_cantRead) Text('Free times only · the customer is texted the new time', style: tkText(size: 12.5, color: t.muted)),
        ],
        if (_error != null) TkErrorBox(_error!),
        if (_cantRead)
          Align(
            alignment: Alignment.centerLeft,
            child: TkTextButton(
              label: 'Type a day and time instead',
              onTap: () async {
                final said = await typeMove(context, widget.auth, _b);
                if (said != null && context.mounted) Navigator.of(context).pop(said);
              },
            ),
          ),
      ],
    );
  }
}
