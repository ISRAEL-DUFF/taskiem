// Settings > Discover, for a business (docs/spec/taskiem-for-everyone.md
// §10; "As built: stage 3, Discover"): **Found by the public in the
// Taskiem app**, apart from Explore's switch (on by default while the
// business is findable in Explore or its shop is published); what a
// listing could still add so customers see more (a category, an area, a
// photo and hours: it is shown without them); its own category, area and
// hours, each winning over the profile's and the shop's; why a listing
// that is on is hidden (taken out by the moderators, reported, the page
// suspended); why it shows without Chat; and the listing as customers see
// it (`GET`/`PUT /v1/settings/discover`). Its pin on the map is not here
// yet. Only for `storefront.manage`, as the web's: Settings lists it for
// them alone (the server reads it for no one else). In the open look
// (docs/spec/mobile-app-look.md, "Settings and voice"): the listing on the
// green; its hours sheet is also a place's (order_places.dart), in the calm
// look there.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/forms.dart' show TkSwitch;
import '../kit/hours.dart' show tkHoursDiffer, tkHoursSummary, tkHoursWeek, tkWeekDays;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_settings.dart' show TkEndWords, showTkPick;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'door.dart' show BusinessFace;
import 'explore.dart' show exploreCategoryNames;
import 'my_chat.dart' show sayFailure;

/// Why a listing that is on is not shown.
String? discoverHiddenWords(String? hidden) => switch (hidden) {
  'removed' => 'Taskiem’s moderators took your listing out of Discover.',
  'reported' => 'Your listing is hidden while Taskiem’s moderators look at reports about it.',
  'suspended' => 'Your shop page is suspended, so your listing is hidden.',
  _ => null,
};

/// The same in a few words, over [discoverHiddenWords].
String _hiddenTitle(String? hidden) => switch (hidden) {
  'removed' => 'Taken out of Discover',
  'reported' => 'Hidden while it is looked at',
  _ => 'Hidden with your shop page',
};

/// Why a listing shows without its Chat button, under those words.
String? discoverChatOffWords(String? off) => switch (off) {
  'orders_off' => 'Your Orders area is off.',
  'chats_off' => 'You aren’t taking chats in the app.',
  _ => null,
};

/// Where the listing stands: a tag and a line (the web's `standing`).
({String tag, String line}) discoverStanding(DiscoverSettings s) {
  if (!s.listed) return (tag: 'Off', line: 'Customers can’t find you in Discover.');
  if (s.hidden != null) return (tag: 'Hidden', line: 'Your listing is hidden for now.');
  if (!s.shown) return (tag: 'Not shown yet', line: 'Your listing shows in Discover in a minute or so.');
  return (tag: 'Listed', line: 'Customers can find you in Discover.');
}

class DiscoverSettingsPage extends StatefulWidget {
  const DiscoverSettingsPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<DiscoverSettingsPage> createState() => _DiscoverSettingsPageState();
}

class _DiscoverSettingsPageState extends State<DiscoverSettingsPage> {
  DiscoverSettings? _s;
  String? _error;
  bool _busy = false;
  final _area = TextEditingController();

  /// The area as last saved: what is typed and not saved yet stays when
  /// another setting is changed.
  String _savedArea = '';
  String? _areaError;

  /// The Area sheet is up: put away while it saves, a refusal is a toast.
  bool _areaOpen = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _area.dispose();
    super.dispose();
  }

  void _take(DiscoverSettings s, {bool area = false}) {
    _s = s;
    // Typed and not saved: left as typed.
    if (area || _area.text.trim() == _savedArea) _area.text = s.area ?? '';
    _savedArea = s.area ?? '';
    _error = null;
  }

  Future<void> _load() async {
    try {
      final s = await widget.auth.api.getDiscoverSettings();
      if (mounted) setState(() => _take(s));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  /// A change; refused, it is said where it was made: a toast, and the
  /// area's under its field ([area]).
  Future<bool> _put(PutDiscoverSettingsRequest body, {bool area = false}) async {
    if (_busy) return false;
    setState(() => (_busy = true, _areaError = area ? null : _areaError));
    try {
      final s = await widget.auth.api.putDiscoverSettings(body: body);
      if (mounted) {
        setState(() {
          _take(s, area: area);
          _busy = false;
        });
      }
      return true;
    } on Object catch (e) {
      if (!mounted) return false;
      final under = area && _areaOpen;
      setState(() => (_busy = false, _areaError = under ? sayFailure(e) : _areaError));
      if (!under) showTkToast(context, sayFailure(e), error: true);
      if (area && !_areaOpen) _area.text = _savedArea;
      return false;
    }
  }

  Future<void> _category() async {
    final s = _s!;
    final pick = await showTkPick<String>(
      context,
      title: 'Your category in Discover',
      value: s.category ?? '',
      // "From my profile": no category of its own ("" clears it).
      choices: [('', 'From my profile', 'The category on your Explore profile'), for (final e in exploreCategoryNames.entries) (e.key, e.value, '')],
    );
    if (pick != null && pick != (s.category ?? '') && mounted) await _put(PutDiscoverSettingsRequest(category: pick));
  }

  Future<bool> _saveArea() async {
    final ok = await _put(PutDiscoverSettingsRequest(area: _area.text.trim()), area: true);
    if (ok && mounted) showTkToast(context, 'Area saved');
    return ok;
  }

  Future<void> _areaSheet() async {
    _areaOpen = true;
    _areaError = null;
    await showTkOpenSheet<void>(
      context,
      (sheet) => StatefulBuilder(
        builder: (ctx, set) => TkFormSheet(
          title: 'Area',
          crumb: 'Discover',
          fit: true,
          action: _busy ? 'Saving…' : 'Save',
          onAction: _busy
              ? null
              : () async {
                  set(() {});
                  final ok = await _saveArea();
                  // Put away while it saved: the page under it is not closed too.
                  if (ok && sheet.mounted && ModalRoute.of(sheet)?.isCurrent == true) Navigator.of(sheet).pop();
                  if (ctx.mounted) set(() {});
                },
          second: 'Cancel',
          secondUnder: true,
          onSecond: () => Navigator.of(sheet).pop(),
          children: [
            tkOnLine(
              TkKitField(
                label: 'Where customers find you',
                error: _areaError,
                hint: 'Empty: your shop’s own area.',
                child: TkTextBox(controller: _area, max: 80, hint: _s?.listing.area ?? 'Yaba'),
              ),
            ),
          ],
        ),
      ),
    );
    _areaOpen = false;
    // Put away without Save: as it was saved (one still going says how it went).
    if (mounted && !_busy) _area.text = _savedArea;
  }

  Future<void> _hours() async {
    final s = _s!;
    final hours = await showTkOpenSheet<Map<String, dynamic>>(context, (_) => DiscoverHoursSheet(hours: s.hours ?? s.listing.hours));
    if (hours != null && mounted) await _put(PutDiscoverSettingsRequest(hours: hours));
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final s = _s;
    final workspace = s?.workspace == true;
    // What to know, each with its icon; amber when customers see nothing.
    Widget note(String icon, String title, String line, {bool wrong = false}) => Semantics(
      liveRegion: true,
      child: TkCallout(leading: TkSquare(icon, color: wrong ? look.orange : look.icon), title: title, sub: line, subLines: 8, color: wrong ? look.orange : look.icon),
    );
    return TkPageScreen(
      title: 'Discover',
      backLabel: 'Back to Settings',
      hero: s == null ? null : _Listing(s: s),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (s == null && _error == null) const TkLoading(label: 'Loading your listing…'),
        if (s != null) ...[
          if (discoverHiddenWords(s.hidden) != null)
            note('b-alert', _hiddenTitle(s.hidden), [discoverHiddenWords(s.hidden)!, if ((s.removedNote ?? '').isNotEmpty) '“${s.removedNote}”'].join(' '), wrong: true),
          if (discoverChatOffWords(s.chatOff) != null) note('b-chat', 'Shows without Chat', discoverChatOffWords(s.chatOff)!),
          // A suggestion: the listing is shown without these.
          if (s.listed && (s.missingLine ?? '').isNotEmpty) note('b-plus', _missing(s.missingLine!).$1, _missing(s.missingLine!).$2),
          TkSection(
            inset: 56,
            children: [
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  TkListRow(
                    title: 'Found by the public in the Taskiem app',
                    titleLines: 3,
                    sub: workspace ? 'A workflows workspace isn’t listed in Discover.' : 'Customers find you here and chat with you',
                    subLines: 3,
                    icon: 'b-search',
                    trailing: TkSwitch(label: 'Found by the public in the Taskiem app', on: s.listed, onChanged: _busy || workspace ? null : (v) => _put(PutDiscoverSettingsRequest(listed: v))),
                    onTap: _busy || workspace ? null : () => _put(PutDiscoverSettingsRequest(listed: !s.listed)),
                  ),
                  if (s.chosen != null && !workspace)
                    Padding(
                      // Under the row's own words.
                      padding: const EdgeInsets.only(left: 48, right: 4),
                      child: TkWordsLine(
                        TkInWords(
                          label: s.default_ ? 'Use the default: on while you’re found in Explore' : 'Use the default: off while you aren’t found in Explore',
                          size: 15,
                          flush: true,
                          onTap: _busy ? null : () => _put(const PutDiscoverSettingsRequest(default_: true)),
                        ),
                        top: 4,
                        bottom: 8,
                      ),
                    ),
                ],
              ),
            ],
          ),
          if (!workspace)
            TkSection(
              title: 'What it says',
              inset: 56,
              children: [
                TkListRow(title: 'Category', sub: _categoryWords(s), subLines: 2, icon: 'b-tag', trailing: const TkGoes(), onTap: _busy ? null : _category),
                TkListRow(title: 'Opening hours', sub: _hoursWords(s), subLines: 3, icon: 'b-clock', trailing: const TkGoes(), onTap: _busy ? null : _hours),
                if (s.hours != null)
                  TkListRow(
                    title: 'Use your shop’s hours',
                    sub: 'In place of these',
                    icon: 'b-store',
                    trailing: TkEndWords('Use', ink: look.accent),
                    onTap: _busy ? null : () => _put(const PutDiscoverSettingsRequest(clearHours: true)),
                  ),
                TkListRow(
                  title: 'Area',
                  sub: (s.area ?? '').isNotEmpty ? s.area! : ((s.listing.area ?? '').isEmpty ? 'Not set yet' : '${s.listing.area} · from your shop'),
                  subLines: 2,
                  icon: 'b-pin',
                  trailing: const TkGoes(),
                  onTap: _busy ? null : _areaSheet,
                ),
              ],
            ),
          if (s.missing.contains('photo')) note('b-image', 'No photo yet', 'Without a photo, customers see your initials. Your photo comes from your profile or your shop: add a logo there.'),
        ],
      ],
    );
  }

  /// "Add your category so customers can see more.", the server's, as a few
  /// words and the line under them.
  static (String, String) _missing(String line) {
    final at = line.indexOf(' so ');
    return at < 0 ? (line, '') : (line.substring(0, at), 'So ${line.substring(at + 4)}');
  }

  String _categoryWords(DiscoverSettings s) {
    final key = (s.category ?? '').isNotEmpty ? s.category : s.listing.category;
    if (key == null || key.isEmpty) return 'Not chosen yet';
    final name = exploreCategoryNames[key] ?? key;
    return (s.category ?? '').isEmpty ? 'From my profile: $name' : name;
  }

  /// The week in a line: "Mon to Sat, 08:00 to 18:30; Sun closed".
  String _hoursWords(DiscoverSettings s) {
    final week = tkHoursWeek(s.hours ?? s.listing.hours);
    var line = tkHoursSummary(week).replaceAll('–', ' to ');
    if (line.isEmpty) return 'Not set yet';
    // Too many different days for a line: the first one's, and how many more.
    if (line == tkHoursDiffer) {
      final open = [for (var i = 0; i < 7; i++) if (!week[i].closed) i];
      line = '${tkWeekDays[open.first]} ${week[open.first].words.replaceAll('–', ' to ')} and ${open.length - 1} more days';
    }
    final shut = [for (var i = 0; i < 7; i++) if (week[i].closed) tkWeekDays[i]];
    return '$line${shut.length == 1 ? '; ${shut.single} closed' : ''}${s.hours == null ? ' · from your shop' : ''}';
  }
}

/// On the green: the listing as customers see it in Discover (faint while it
/// is hidden), and where it stands.
class _Listing extends StatelessWidget {
  const _Listing({required this.s});
  final DiscoverSettings s;

  @override
  Widget build(BuildContext context) {
    final l = s.listing;
    final category = l.category == null ? null : exploreCategoryNames[l.category] ?? l.category;
    final now = discoverStanding(s);
    final small = tkText(size: 15, lineHeight: 1.4, color: TkPine.soft);
    final ink = now.tag == 'Listed' ? tkLookOpenPine.limeInk : (now.tag == 'Off' ? TkPine.soft : TkPine.late);
    Widget pill(String words) => Container(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 7),
      decoration: BoxDecoration(
        border: Border.all(color: TkPine.white.withValues(alpha: 0.28), width: 1.4),
        borderRadius: BorderRadius.circular(99),
      ),
      child: Text(words, style: tkText(size: 14, weight: 600, lineHeight: 1.4, color: TkPine.white)),
    );
    final offers = [
      if (l.canChat) 'Chat',
      if (l.hasShop) 'Their shop',
      if (l.hasBook) 'Book',
      if (l.photos.isNotEmpty) l.photos.length == 1 ? '1 photo' : '${l.photos.length} photos',
    ];
    final where = [?category, if ((l.area ?? '').isNotEmpty) l.area!].join(' · ');
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            spacing: 10,
            children: [
              Text('Your listing', style: small),
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Container(width: 8, height: 8, decoration: BoxDecoration(shape: BoxShape.circle, color: ink)),
                  const SizedBox(width: 7),
                  Flexible(child: Text(now.tag, style: small.merge(tkStandOut(ink)))),
                ],
              ),
            ],
          ),
          const SizedBox(height: 16),
          Opacity(
            opacity: s.hidden == null ? 1 : 0.6,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    ExcludeSemantics(child: BusinessFace(name: l.name, urls: l.photo?.urls, size: 66, letterSize: 22)),
                    const SizedBox(width: 15),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(l.name, style: tkOpenType(l.name, size: 23, lineHeight: 1.2, color: TkPine.white)),
                          if ((l.tagline ?? '').isNotEmpty) Padding(padding: const EdgeInsets.only(top: 3), child: Text(l.tagline!, maxLines: 2, overflow: TextOverflow.ellipsis, style: small)),
                          if (where.isNotEmpty) Text(where, style: small),
                        ],
                      ),
                    ),
                  ],
                ),
                if (offers.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 18), child: Wrap(spacing: 8, runSpacing: 8, children: [for (final o in offers) pill(o)])),
              ],
            ),
          ),
          Container(
            margin: const EdgeInsets.only(top: 16),
            padding: const EdgeInsets.only(top: 14),
            decoration: BoxDecoration(border: Border(top: BorderSide(color: TkPine.white.withValues(alpha: 0.16)))),
            child: Text(now.line, style: small),
          ),
        ],
      ),
    );
  }
}

/// The listing's own opening hours: each day open or closed, with every
/// opening it has (a lunch break makes two), each from and to (HH:MM).
class DiscoverHoursSheet extends StatefulWidget {
  const DiscoverHoursSheet({super.key, required this.hours, this.crumb = 'Discover'});
  final Map<String, dynamic>? hours;

  /// The page it is opened from (Discover; a place's, order_places.dart).
  final String crumb;

  @override
  State<DiscoverHoursSheet> createState() => _DiscoverHoursSheetState();
}

/// One opening, as typed.
typedef _Opening = ({TextEditingController from, TextEditingController to});

class _DiscoverHoursSheetState extends State<DiscoverHoursSheet> {
  static const _days = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];

  /// The most openings a day has here.
  static const _most = 4;
  late final List<bool> _open;
  late final List<List<_Opening>> _openings;
  String? _error;

  static _Opening _opening(String from, String to) => (from: TextEditingController(text: from), to: TextEditingController(text: to));

  @override
  void initState() {
    super.initState();
    final days = widget.hours?['days'];
    List<Map<String, dynamic>> of(int i) {
      if (days is! List || days.length != 7 || days[i] is! List) return const [];
      return [for (final s in days[i] as List) if (s is Map<String, dynamic>) s];
    }

    _open = [for (var i = 0; i < 7; i++) of(i).isNotEmpty];
    _openings = [
      for (var i = 0; i < 7; i++)
        of(i).isEmpty
            ? [_opening('09:00', '18:00')]
            : [for (final s in of(i)) _opening(s['open'] as String? ?? '09:00', s['close'] as String? ?? '18:00')],
    ];
  }

  @override
  void dispose() {
    for (final day in _openings) {
      for (final o in day) {
        o.from.dispose();
        o.to.dispose();
      }
    }
    super.dispose();
  }

  static final _time = RegExp(r'^([01]\d|2[0-3]):[0-5]\d$');

  void _add(int i) {
    final last = _openings[i].last;
    setState(() => _openings[i].add(_opening(last.to.text.trim(), '')));
  }

  void _remove(int i, int k) {
    final o = _openings[i].removeAt(k);
    setState(() {});
    WidgetsBinding.instance.addPostFrameCallback((_) {
      o.from.dispose();
      o.to.dispose();
    });
  }

  void _save() {
    for (var i = 0; i < 7; i++) {
      if (!_open[i]) continue;
      for (final o in _openings[i]) {
        final from = o.from.text.trim(), to = o.to.text.trim();
        if (!_time.hasMatch(from) || !_time.hasMatch(to) || from == to) {
          return setState(() => _error = 'Opening hours are times like 08:00 to 18:30 (${_days[i]}).');
        }
      }
    }
    if (!_open.contains(true)) return setState(() => _error = 'Open at least one day.');
    Navigator.of(context).pop(<String, dynamic>{
      'days': [
        for (var i = 0; i < 7; i++)
          if (!_open[i]) <Object>[] else [for (final o in _openings[i]) {'open': o.from.text.trim(), 'close': o.to.text.trim()}],
      ],
      if (widget.hours?['note'] is String && (widget.hours!['note'] as String).isNotEmpty) 'note': widget.hours!['note'],
    });
  }

  @override
  Widget build(BuildContext context) => TkOpen.on(context) ? _openSheet(context) : _calmSheet(context);

  /// As drawn over Discover: a line between the days, each time typed on a
  /// line of its own width.
  Widget _openSheet(BuildContext context) {
    final t = TkTheme.tokens(context);
    final wide = MediaQuery.textScalerOf(context).scale(19) * 3.1;
    Widget time(String said, TextEditingController c, String hint) => SizedBox(
      width: wide,
      child: MergeSemantics(child: Semantics(label: said, child: TkTextBox(controller: c, plain: true, hint: hint, max: 5))),
    );
    return TkFormSheet(
      title: 'Opening hours',
      crumb: widget.crumb,
      wrong: _error,
      action: 'Save',
      onAction: _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkPanel(
          inset: 12,
          children: [
            for (var i = 0; i < 7; i++)
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 13),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Row(
                      children: [
                        Expanded(child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(_days[i], style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: _open[i] ? t.text : t.muted)))),
                        Text(_open[i] ? 'Open' : 'Closed', style: tkText(size: 14, color: t.muted)),
                        const SizedBox(width: 12),
                        TkSwitch(label: '${_days[i]} open', on: _open[i], onChanged: (v) => setState(() => _open[i] = v)),
                      ],
                    ),
                    if (_open[i]) ...[
                      for (var k = 0; k < _openings[i].length; k++)
                        Row(
                          children: [
                            Expanded(
                              child: Wrap(
                                crossAxisAlignment: WrapCrossAlignment.center,
                                spacing: 11,
                                children: [
                                  time('${_days[i]} ${k == 0 ? 'opens' : 'opens again'}', _openings[i][k].from, '09:00'),
                                  Text('to', style: tkText(size: 14, color: t.muted)),
                                  time('${_days[i]} closes', _openings[i][k].to, '18:00'),
                                ],
                              ),
                            ),
                            if (_openings[i].length > 1) TkHeadButton(icon: 'b-x', label: 'Take away ${_days[i]}’s opening ${k + 1}', onTap: () => _remove(i, k)),
                          ],
                        ),
                      if (_openings[i].length < _most)
                        TkWordsLine(TkInWords(label: 'Add an opening', semantics: 'Add an opening on ${_days[i]}', size: 15, flush: true, onTap: () => _add(i)), top: 13, bottom: 4),
                    ],
                  ],
                ),
              ),
          ],
        ),
        const TkQuiet('A day can open more than once, as with a break at midday.'),
      ],
    );
  }

  Widget _calmSheet(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkFormSheet(
      title: 'Opening hours',
      crumb: widget.crumb,
      action: 'Save',
      onAction: _save,
      children: [
        TkFormGroup(
          children: [
            for (var i = 0; i < 7; i++)
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Row(
                    children: [
                      Expanded(child: Text(_days[i], style: tkText(size: 15, weight: 600, color: t.text))),
                      Text(_open[i] ? 'Open' : 'Closed', style: tkText(size: 13, color: t.muted)),
                      const SizedBox(width: 8),
                      TkSwitch(label: '${_days[i]} open', on: _open[i], onChanged: (v) => setState(() => _open[i] = v)),
                    ],
                  ),
                  if (_open[i]) ...[
                    for (var k = 0; k < _openings[i].length; k++)
                      Padding(
                        padding: const EdgeInsets.only(top: 6),
                        child: Row(
                          crossAxisAlignment: CrossAxisAlignment.end,
                          children: [
                            Expanded(
                              child: TkKitField(
                                label: k == 0 ? 'Opens' : 'Opens again',
                                child: TkTextBox(controller: _openings[i][k].from, height: 44, size: 16, hint: '09:00', max: 5),
                              ),
                            ),
                            const SizedBox(width: 10),
                            Expanded(
                              child: TkKitField(label: 'Closes', child: TkTextBox(controller: _openings[i][k].to, height: 44, size: 16, hint: '18:00', max: 5)),
                            ),
                            if (_openings[i].length > 1) ...[
                              const SizedBox(width: 4),
                              TkHeadButton(icon: 'b-x', label: 'Take away ${_days[i]}’s opening ${k + 1}', onCard: true, onTap: () => _remove(i, k)),
                            ],
                          ],
                        ),
                      ),
                    if (_openings[i].length < _most)
                      Align(
                        alignment: Alignment.centerLeft,
                        child: TkLinkButton(label: 'Add an opening on ${_days[i]}', onPressed: () => _add(i)),
                      ),
                  ],
                ],
              ),
          ],
        ),
        Text('A day can open more than once, as with a break at midday.', style: tkText(size: 13, color: t.muted)),
        if (_error != null) TkErrorBox(_error!),
      ],
    );
  }
}
