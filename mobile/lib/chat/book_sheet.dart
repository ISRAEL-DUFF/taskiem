// Book in a business's conversation (M6 part B; web/src/pages/ChatBook.tsx,
// lib/linkbook.ts, lib/bookings.ts; business-chat-tools.md §3): their
// services as their storefront shows them, a day and a time from their
// availability, and a booking through their storefront's booking. Pick a
// service, then a time, then book.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../app/auth.dart';
import '../app/session.dart' show uuid4;
import '../kit/forms.dart' show CloseSoon, errorWords;
import '../kit/kit.dart';
import '../kit/list.dart';
import '../kit/market.dart' show TkDay, TkDayStrip;
import '../kit/mobile.dart' show TkFormGroup, TkListRow, TkPanel;
import '../kit/open.dart' show TkOpenLine, tkOpenEdge;
import '../kit/open_money.dart' show TkCtaWords, TkFactLines, TkQuiet, TkWide, TkWrong, showTkOpenSheet, tkOnLine;
import '../kit/open_pay.dart' show TkSheetName;
import '../kit/sheet.dart';
import '../kit/shop_art.dart' show TkGoodsArt;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'chats.dart' show ChatAvatar;
import 'tools.dart' show tileLetters;
import 'words.dart' show naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int? _int(Object? v) => (v as num?)?.toInt();

/// Lagos keeps one hour ahead of UTC all year.
DateTime _lagos(DateTime t) => t.toUtc().add(const Duration(hours: 1));

const _days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// bookings.ts lagosTime: "10:30".
String lagosTime(String iso) {
  final t = DateTime.tryParse(iso);
  if (t == null) return iso;
  final l = _lagos(t);
  return '${l.hour.toString().padLeft(2, '0')}:${l.minute.toString().padLeft(2, '0')}';
}

/// bookings.ts lagosDay: "2026-10-24".
String lagosDay(String iso) {
  final t = DateTime.tryParse(iso);
  if (t == null) return iso;
  final l = _lagos(t);
  return '${l.year}-${l.month.toString().padLeft(2, '0')}-${l.day.toString().padLeft(2, '0')}';
}

/// bookings.ts dayLabel: "2026-10-24" as "Sat 24 Oct".
String dayLabel(String day) {
  final d = DateTime.tryParse('${day}T12:00:00Z');
  if (d == null) return day;
  return '${_days[d.weekday - 1]} ${d.day} ${_months[d.month - 1]}';
}

/// bookings.ts whenLabel: "Sat 24 Oct, 10:30".
String whenLabel(String iso) => '${dayLabel(lagosDay(iso))}, ${lagosTime(iso)}';

/// bookings.ts formatDuration: "1 hour 30 min".
String formatDuration(int? minutes) {
  if (minutes == null || minutes <= 0) return '';
  final h = minutes ~/ 60;
  final m = minutes % 60;
  final hours = h == 0 ? '' : (h == 1 ? '1 hour' : '$h hours');
  return [hours, if (m != 0) '$m min'].where((x) => x.isNotEmpty).join(' ');
}

/// bookings.ts servicePrice.
String servicePrice(Map<String, dynamic> s) => _int(s['price_kobo']) == null ? 'Price on the day' : naira(_int(s['price_kobo'])!);

String _serviceLine(Map<String, dynamic> s) => [formatDuration(_int(s['minutes'])), servicePrice(s)].where((x) => x.isNotEmpty).join(' · ');

/// linkbook.ts bookLine: the tile's line.
String bookLine(Map<String, dynamic> s) {
  if (s['open'] != true) return 'Not taking bookings online';
  final n = _maps(s['services']).length;
  return '$n ${n == 1 ? 'service' : 'services'} · choose a time';
}

/// linkbook.ts bookPayWords: a linked business's booking.
String bookPayWords(String business) => 'You pay $business at the appointment, or as you agree with them.';

/// linkbook.ts linkServices: their services, read once a minute at most:
/// the panel's tile and the sheet share the answer.
final _cache = <String, ({DateTime at, Future<Map<String, dynamic>> got})>{};
/// Forgets the services read (signing out, a test's start).
void forgetServices() => _cache.clear();

Future<Map<String, dynamic>> linkServices(Transport t, String link) => servicesAt(t, '/v1/link-chats/${Uri.encodeComponent(link)}');

/// The services of the conversation at [base] (a linked business's, or a
/// customer's chat on You: /v1/me/chats/{id}).
Future<Map<String, dynamic>> servicesAt(Transport t, String base, {bool fresh = false}) {
  final hit = _cache[base];
  if (!fresh && hit != null && DateTime.now().difference(hit.at) < const Duration(minutes: 1)) return hit.got;
  final got = t.send('GET', '$base/services').then((r) => r is Map ? r.cast<String, dynamic>() : <String, dynamic>{});
  got.catchError((Object _) {
    _cache.remove(base);
    return <String, dynamic>{};
  });
  _cache[base] = (at: DateTime.now(), got: got);
  return got;
}

/// Opens Book; the future ends with what was booked, said.
Future<String?> showBookSheet(BuildContext context, {required Auth auth, required String link, required String business, ValueChanged<String>? onBooked, String? customer, String? service}) =>
    showTkOpenSheet<String>(context, (_) => BookSheet(auth: auth, link: link, business: business, onBooked: onBooked, customer: customer, service: service));

class BookSheet extends StatefulWidget {
  const BookSheet({super.key, required this.auth, required this.link, required this.business, this.onBooked, this.customer, this.service});

  /// Opened at this service (a booking offer's Book): its times at once,
  /// Back to the rest.
  final String? service;
  final Auth auth;
  final String link;
  final String business;

  /// Booking as a customer, in the person's chat with the business
  /// (taskiem-for-everyone §8.3): its path, /v1/me/chats/{id}. The
  /// business has the person's phone already, so none is asked.
  final String? customer;

  /// Booked: its words, at once (the sheet may be closed before it closes
  /// itself).
  final ValueChanged<String>? onBooked;

  @override
  State<BookSheet> createState() => _BookSheetState();
}

enum _Step { service, time, confirm }

class _BookSheetState extends State<BookSheet> with CloseSoon {
  int _asked = 0;
  Map<String, dynamic>? _data;
  String? _loadError;
  Map<String, dynamic>? _service;
  String? _day;
  String? _start;
  _Step _step = _Step.service;
  Map<String, dynamic>? _times;
  String? _timesError;
  final _note = TextEditingController();
  TextEditingController? _phone;
  bool _busy = false;
  String? _error;
  bool _taken = false;
  String? _done;
  final _keys = <String, String>{};

  Transport get _t => widget.auth.transport;
  String get _biz => widget.business;
  bool get _mayBook => widget.customer != null || widget.auth.can('chat.trade');
  String get _base => widget.customer ?? '/v1/link-chats/${Uri.encodeComponent(widget.link)}';
  bool get _asks => widget.customer == null;

  @override
  void initState() {
    super.initState();
    _read();
  }

  /// Their services; a booking offer's service not among those read in the
  /// last minute is read afresh (it may be new).
  void _read({bool fresh = false}) {
    servicesAt(_t, _base, fresh: fresh).then(
      (d) {
        final at = widget.service;
        if (!fresh && at != null && !_maps(d['services']).any((x) => x['id'] == at)) return _read(fresh: true);
        if (!mounted) return;
        _phone?.dispose();
        setState(() {
          _data = d;
          _phone = TextEditingController(text: d['phone'] as String? ?? '')..addListener(() => setState(() {}));
        });
        // A booking offer's service: straight to its times, while it books.
        final s = at == null || d['open'] != true ? null : _maps(d['services']).where((x) => x['id'] == at).firstOrNull;
        if (s != null) _pick(s);
      },
      onError: (Object e) {
        if (mounted) setState(() => _loadError = errorWords(e));
      },
    );
  }

  @override
  void dispose() {
    _note.dispose();
    _phone?.dispose();
    super.dispose();
  }

  Future<void> _loadTimes() async {
    final s = _service;
    if (s == null) return;
    // Only the last asked is shown: a day pressed after another, or the
    // service changed, answers last whatever answers first.
    final asked = ++_asked;
    setState(() => (_times = null, _timesError = null));
    try {
      final r = await _t.send(
        'GET',
        '$_base/services/${Uri.encodeComponent(s['id'] as String)}/times',
        query: {'day': ?_day},
      );
      if (mounted && asked == _asked) {
        final got = (r as Map).cast<String, dynamic>();
        setState(() {
          _times = got;
          _freeDays = [...((got['days'] as List?) ?? const []).whereType<String>()]..sort();
        });
      }
    } on Object catch (e) {
      if (mounted && asked == _asked) setState(() => _timesError = errorWords(e));
    }
  }

  void _pick(Map<String, dynamic> s) {
    setState(() {
      _service = s;
      _day = null;
      _start = null;
      _taken = false;
      _freeDays = const [];
      _step = _Step.time;
    });
    _loadTimes();
  }

  Future<void> _book() async {
    final s = _service;
    final start = _start;
    if (s == null || start == null) return;
    setState(() => (_busy = true, _error = null, _taken = false));
    final key = _keys['${s['id']} $start'] ??= 'book-${uuid4()}';
    try {
      final out = await _t.send(
        'POST',
        '$_base/bookings',
        body: {'service_id': s['id'], 'start': start, 'note': _note.text.trim(), if (_asks) 'phone': _phone?.text.trim() ?? ''},
        headers: {'Idempotency-Key': key},
      ) as Map<String, dynamic>;
      final b = (out['booking'] as Map).cast<String, dynamic>();
      final words = 'Booked with $_biz: ${b['service_name']}, ${whenLabel(b['starts_at'] as String)}';
      widget.onBooked?.call(words);
      if (!mounted) return;
      setState(() => _done = words);
      closeSoon(words);
    } on ApiError catch (e) {
      if (!mounted) return;
      if (e.body['code'] == 'slot_taken') {
        // Taken since: fresh times for the day, to choose another.
        setState(() {
          _busy = false;
          _taken = true;
          _start = null;
          _step = _Step.time;
        });
        _loadTimes();
        return;
      }
      setState(() => (_error = e.message, _busy = false));
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final s = _service;
    final title = _step == _Step.confirm ? 'Check your booking' : (_step == _Step.time && s != null ? s['name'] as String? ?? '' : 'Book with $_biz');
    return TkSheet(
      title: title,
      onBack: switch (_step) {
        _Step.confirm => () => setState(() => _step = _Step.time),
        _Step.time => () => setState(() => _step = _Step.service),
        _Step.service => null,
      },
      crumb: _step == _Step.service ? null : 'Book with $_biz',
      lead: _step == _Step.service ? ChatAvatar(name: _biz, size: 56, letterSize: 19) : null,
      sub: _step == _Step.service
          ? 'Their services, as their storefront shows them'
          : _step == _Step.time && s != null
          ? _serviceLine(s)
          : null,
      overlay: _done == null ? null : TkSavedTick(words: _done!),
      fit: true,
      bareFooter: true,
      footer: _step == _Step.time && _freeDays.isNotEmpty
          ? TkCta(
              label: 'Continue',
              semantics: _start == null ? null : '${dayLabel(_times?['day'] as String? ?? '')} at ${lagosTime(_start!)}',
              onTap: _start == null ? null : () => setState(() => (_step = _Step.confirm, _taken = false)),
            )
          : _step == _Step.confirm && _mayBook
          ? TkCtaWords(
              cta: TkCta(label: _busy ? 'Booking…' : 'Book', onTap: _busy || (_asks && (_phone?.text.trim() ?? '').isEmpty) ? null : _book),
              label: 'Change the time',
              onTap: _busy ? null : () => setState(() => _step = _Step.time),
            )
          : null,
      body: _body(t),
    );
  }

  /// The days with a free time, as last read (kept while another day's
  /// times are read, so the strip stays).
  List<String> _freeDays = const [];

  /// The strip from the first free day to the last, those with none quiet.
  List<TkDay> _strip() {
    final first = DateTime.tryParse('${_freeDays.first}T00:00:00Z');
    final last = DateTime.tryParse('${_freeDays.last}T00:00:00Z');
    if (first == null || last == null) return const [];
    return [
      for (var i = 0; i <= last.difference(first).inDays; i++)
        (() {
          final d = first.add(Duration(days: i));
          final key = lagosDay(d.toIso8601String());
          return (key: key, top: _days[d.weekday - 1], number: '${d.day}', said: dayLabel(key), free: _freeDays.contains(key));
        })(),
    ];
  }

  Widget _body(TkTokens t) {
    Widget page(List<Widget> children) => ListView(shrinkWrap: true, padding: EdgeInsets.fromLTRB(16, 4, 16, 20 + (_step == _Step.service ? MediaQuery.paddingOf(context).bottom : 0)), children: children);
    final data = _data;
    if (data == null) return page([if (_loadError != null) TkWrong(_loadError!) else const TkLoading(label: 'Loading their services…')]);
    final services = _maps(data['services']);
    if (services.isEmpty) return page([TkEmpty(mark: 'b-calendar', ring: true, title: '$_biz has no services to book', line: 'Ask them in the chat.')]);
    final open = data['open'] == true;
    switch (_step) {
      case _Step.service:
        return page([
          if (!open) ...[TkQuiet(data['closed'] as String? ?? ''), const SizedBox(height: 8)],
          TkPanel(
            children: [
              for (final s in services)
                TkListRow(
                  title: s['name'] as String? ?? '',
                  titleLines: 3,
                  sub: [formatDuration(_int(s['minutes'])), if ((s['description'] as String? ?? '').isNotEmpty) s['description'] as String].where((x) => x.isNotEmpty).join('\n'),
                  subLines: 4,
                  leading: TkGoodsArt(s['name'] as String? ?? '', letters: tileLetters(s['name'] as String? ?? ''), side: 46, faded: !open),
                  amount: _int(s['price_kobo']) == null ? null : servicePrice(s),
                  status: _int(s['price_kobo']) == null ? servicePrice(s) : null,
                  chevron: false,
                  onTap: open ? () => _pick(s) : null,
                ),
            ],
          ),
        ]);
      case _Step.time:
        final times = _times;
        final at = (times?['times'] as List? ?? const []).whereType<String>().toList();
        final day = times?['day'] as String? ?? _day;
        return page([
          if (_freeDays.isNotEmpty)
            TkWide(
              child: TkDayStrip(
                label: 'Day',
                plain: true,
                days: _strip(),
                on: day,
                onPick: (d) {
                  setState(() => (_day = d, _start = null, _taken = false));
                  _loadTimes();
                },
              ),
            ),
          if (_taken) Semantics(liveRegion: true, child: TkListRow(title: 'That time was just taken', titleLines: 3, sub: 'Please choose another.', icon: 'b-clock', waits: true, chevron: false)),
          if (times == null)
            if (_timesError != null) TkWrong(_timesError!) else const TkLoading(rows: 1, label: 'Loading free times…')
          else if (_freeDays.isEmpty)
            TkEmpty(mark: 'b-calendar', ring: true, title: 'No free times', line: '$_biz has no free time for this in the days they take bookings. Ask them in the chat.')
          else ...[
            if (day != null) tkOnLine(Semantics(header: true, child: Text(dayLabel(day), style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)))),
            const SizedBox(height: 10),
            if (at.isEmpty)
              const TkQuiet('No free time that day. Please choose another.')
            else
              tkOnLine(_Times(times: [for (final x in at) (x, lagosTime(x))], on: _start, onPick: (x) => setState(() => _start = x))),
          ],
        ]);
      case _Step.confirm:
        final s = _service!;
        final long = formatDuration(_int(s['minutes']));
        return page([
          TkSheetName(whenLabel(_start!), line: [s['name'] as String? ?? '', if (long.isNotEmpty) long].join(' · ')),
          const SizedBox(height: 14),
          const TkOpenLine(dashed: true),
          TkFactLines([(words: 'Price', note: '', end: servicePrice(s))]),
          const SizedBox(height: 6),
          // A person's chat says the business's own rule (the service's pays).
          TkQuiet(s['pays'] as String? ?? bookPayWords(_biz)),
          const SizedBox(height: 14),
          if (_mayBook)
            TkFormGroup(
              children: [
                if (_asks)
                  TkKitField(
                    label: 'Phone number they can reach you on',
                    hint: 'Given to $_biz with the booking.',
                    child: TkTextBox(controller: _phone!, phone: true, hint: '0803 123 4567'),
                  ),
                TkKitField(label: 'Note for them (optional)', child: TkTextBox(controller: _note, max: 500)),
              ],
            )
          else
            const TkQuiet('Your role cannot book with other businesses. Ask the owner.'),
          if (_error != null) TkWrong(_error!),
        ]);
    }
  }
}

/// The day's free times, three across (fewer as the words grow): each in a
/// line of its own, the one chosen filled.
class _Times extends StatelessWidget {
  const _Times({required this.times, required this.on, required this.onPick});
  final List<(String, String)> times;
  final String? on;
  final ValueChanged<String> onPick;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      label: 'Time',
      explicitChildNodes: true,
      child: LayoutBuilder(
        builder: (context, box) {
          final least = MediaQuery.textScalerOf(context).scale(84);
          final cols = ((box.maxWidth + 10) / (least + 10)).floor().clamp(1, 3);
          final w = (box.maxWidth - 10 * (cols - 1)) / cols;
          return Wrap(
            spacing: 10,
            runSpacing: 10,
            children: [
              for (final (v, words) in times)
                SizedBox(
                  width: w,
                  child: Semantics(
                    button: true,
                    selected: v == on,
                    label: words,
                    excludeSemantics: true,
                    onTap: () => onPick(v),
                    child: TkPress(
                      onTap: () => onPick(v),
                      scale: 0.95,
                      child: Container(
                        constraints: const BoxConstraints(minHeight: 46),
                        alignment: Alignment.center,
                        decoration: BoxDecoration(
                          color: v == on ? t.primary : null,
                          border: Border.all(color: v == on ? t.primary : tkOpenEdge(context), width: 1.4, strokeAlign: BorderSide.strokeAlignInside),
                          borderRadius: BorderRadius.circular(999),
                        ),
                        child: Text(words, maxLines: 1, style: tkText(size: 16, weight: 600, color: v == on ? t.primaryText : t.text)),
                      ),
                    ),
                  ),
                ),
            ],
          );
        },
      ),
    );
  }
}
