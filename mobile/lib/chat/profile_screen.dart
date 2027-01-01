// Your business in Explore (web/src/pages/BusinessProfile.tsx,
// /settings/links/profile; docs/spec/business-links.md "Business profile
// and gallery"): being found, the card as other businesses see it, the
// logo, the words, delivering for other businesses, and up to 12 photos
// (added from the phone, removed, moved, captioned). Opened from the
// chats' ⋯ menu and from Linked businesses.

import 'approve.dart' show TkTextBox;
import 'dart:async';
import 'dart:math' show max;

import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../kit/api_image.dart';
import '../kit/forms.dart' show TkSwitchRow;
import '../kit/kit.dart';
import '../kit/mobile.dart' show TkFormSheet, TkListRow, TkPanel, TkSection;
import '../kit/page.dart' show TkPageScreen;
import '../theme/look.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/modal.dart';
import '../kit/open.dart' show TkInWords, TkOpen, tkStandOut;
import '../kit/open_money.dart' show showTkOpenSheet, tkOnLine;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/sheet.dart' show TkCta, TkKitField;
import '../theme/theme.dart';
import 'chats.dart';
import 'attachments.dart' show PickedFile;
import 'composer.dart' show Pickers;
import 'door.dart' show BusinessFace;
import 'explore.dart' show CategoryPicker;
import 'groups.dart' show askSure;

const maxName = 80, maxTagline = 140, maxArea = 80, maxAbout = 1000, maxCaption = 120, maxVehicle = 40, maxDeliveryAreas = 20;

/// How many of its photos others see (businessProfile.ts SHOWN_PHOTOS).
const shownPhotos = 8;

/// businessProfile.ts splitAreas: "Lekki, Ajah, VI" as a list, each once.
List<String> splitAreas(String line) => _allAreas(line).take(maxDeliveryAreas).toList();

/// How many of the areas typed are too many to keep.
int areasOver(String line) => max(0, _allAreas(line).length - maxDeliveryAreas);

List<String> _allAreas(String line) {
  final out = <String>[];
  for (final raw in line.split(RegExp(r'[,\n;]'))) {
    final a = raw.trim();
    if (a.isNotEmpty && !out.any((x) => x.toLowerCase() == a.toLowerCase())) out.add(a);
  }
  return out;
}

/// The letter that stands where a logo would be.
String profileLetter(String name) => name.trim().isEmpty ? '?' : String.fromCharCode(name.trim().runes.first).toUpperCase();

/// BusinessProfile.tsx foundLine: what being found means, in a line.
String foundLine(Map<String, dynamic> s) {
  final f = s['findable'];
  if (f == null) {
    return s['findable_now'] == true
        ? 'On while your storefront is published'
        : 'Hidden until your storefront is published';
  }
  return f == true ? 'Found nearby and in Discover' : 'Hidden: linked businesses only';
}

/// A photo's address through the API (businessProfile.ts photoSrc).
String? photoPath(Map<String, dynamic>? p, [String size = '320']) {
  final urls = (p?['urls'] as Map?)?.cast<String, dynamic>();
  final u = urls?[size] ?? urls?['800'] ?? urls?['320'] ?? urls?['2000'];
  return u is String ? '/v1/business-profile/image?src=${Uri.encodeQueryComponent(u)}' : null;
}

class ProfileScreen extends StatefulWidget {
  const ProfileScreen({super.key, required this.chats, this.pickers = const Pickers(), this.backLabel = 'Back'});
  final ChatsData chats;
  final Pickers pickers;

  /// Where Back goes, said ("Back to Linked businesses").
  final String backLabel;

  @override
  State<ProfileScreen> createState() => _ProfileScreenState();
}

class _ProfileScreenState extends State<ProfileScreen> {
  Map<String, dynamic>? _data;
  Map<String, dynamic>? _settings;
  String? _error;
  bool _busy = false;
  int _uploading = 0;
  final _name = TextEditingController();
  final _tagline = TextEditingController();
  final _area = TextEditingController();
  final _about = TextEditingController();
  final _vehicle = TextEditingController();
  final _areas = TextEditingController();
  bool _delivers = false;

  /// The one or two categories it is found by in Explore.
  List<String> _cats = const [];

  Transport get _t => widget.chats.auth.transport;
  bool get _manage => widget.chats.auth.can('link.manage');

  @override
  void initState() {
    super.initState();
    for (final c in [_name, _tagline, _area, _about, _vehicle, _areas]) {
      c.addListener(() => setState(() {}));
    }
    _load();
  }

  @override
  void dispose() {
    for (final c in [_name, _tagline, _area, _about, _vehicle, _areas]) {
      c.dispose();
    }
    _changes.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    await _try(() async {
      final d = await _t.send('GET', '/v1/business-profile') as Map<String, dynamic>;
      _fill(d);
    });
    await _try(() async {
      final s = await _t.send('GET', '/v1/link-settings') as Map<String, dynamic>;
      if (mounted) setState(() => _settings = s);
    });
  }

  void _fill(Map<String, dynamic> d) {
    if (!mounted) return;
    setState(() {
      _data = d;
      _name.text = d['name'] as String? ?? '';
      _tagline.text = d['tagline'] as String? ?? '';
      _area.text = d['area'] as String? ?? '';
      _about.text = d['about'] as String? ?? '';
      _delivers = d['delivers'] == true;
      _cats = ((d['categories'] as List?) ?? const []).cast<String>();
      _vehicle.text = d['vehicle'] as String? ?? '';
      _areas.text = ((d['delivery_areas'] as List?) ?? const []).join(', ');
    });
  }

  Future<bool> _try(Future<void> Function() f) async {
    try {
      await f();
      return true;
    } on ApiError catch (e) {
      if (mounted) setState(() => _error = e.message);
    } on Offline {
      if (mounted) setState(() => _error = 'You’re offline. Try again when you’re back online.');
    }
    return false;
  }

  /// One step at a time, said when done.
  Future<bool> _act(Future<void> Function() f, [String? done]) async {
    if (_busy) return false;
    setState(() {
      _busy = true;
      _error = null;
    });
    final ok = await _try(f);
    if (!mounted) return ok;
    setState(() => _busy = false);
    if (ok && done != null) showTkToast(context, done);
    return ok;
  }

  /// What a change answers: the profile as it is now (only its photos and
  /// logo, the words being typed are left as they are).
  void _apply(Object? r) {
    if (r is Map<String, dynamic> && mounted) setState(() => _data = r);
  }

  Map<String, dynamic> get _words => {
    'name': _name.text,
    'tagline': _tagline.text,
    'area': _area.text,
    'about': _about.text,
    'delivers': _delivers,
    'vehicle': _delivers ? _vehicle.text : '',
    'delivery_areas': _delivers ? splitAreas(_areas.text) : <String>[],
    'categories': _cats,
  };

  bool get _dirty {
    final d = _data;
    if (d == null) return false;
    final w = _words;
    final was = ((d['delivery_areas'] as List?) ?? const []).cast<String>();
    final now = (w['delivery_areas'] as List).cast<String>();
    return w['name'] != d['name'] ||
        w['tagline'] != d['tagline'] ||
        w['area'] != d['area'] ||
        w['about'] != d['about'] ||
        w['delivers'] != (d['delivers'] == true) ||
        w['vehicle'] != (d['vehicle'] ?? '') ||
        _cats.join(',') != ((d['categories'] as List?) ?? const []).join(',') ||
        now.length != was.length ||
        !List.generate(now.length, (i) => now[i] == was[i]).every((x) => x);
  }

  void _save() => _act(() async {
    final r = await _t.send('PUT', '/v1/business-profile', body: _words);
    if (r is Map<String, dynamic>) _fill(r);
  }, 'Saved');

  void _findable(bool on) => _act(() async {
    await _t.send('PUT', '/v1/link-settings', body: {'findable': on});
    // Saved: as it is now; not read, as it was asked.
    try {
      final s = await _t.send('GET', '/v1/link-settings') as Map<String, dynamic>;
      if (mounted) setState(() => _settings = s);
    } on Object {
      if (mounted) setState(() => _settings = {...?_settings, 'findable': on, 'findable_now': on});
    }
  }, 'Saved');

  /// The phone's photos, or why they could not be opened.
  Future<List<PickedFile>> _pick(int limit) async {
    try {
      return await widget.pickers.photos(limit);
    } on Object {
      if (mounted) setState(() => _error = 'Taskiem could not open your photos. Allow it in your phone’s settings, then try again.');
      return const [];
    }
  }

  /// An upload refused, said plainly; one cut off is checked by reading
  /// the profile again (it may have gone through).
  Future<void> _upload(String path, PickedFile f) async {
    try {
      _apply(await _t.sendFile(path, bytes: f.bytes, type: f.type));
    } on ApiError catch (e) {
      throw ApiError(e.status, {'error': e.status == 413 ? 'That photo is too large. Try a smaller one.' : e.message});
    } on Offline {
      try {
        _apply(await _t.send('GET', '/v1/business-profile'));
      } on Object {
        // Still unreachable: said as offline.
      }
      rethrow;
    }
  }

  Future<void> _logo() async {
    final f = (await _pick(1)).firstOrNull;
    if (f == null || !mounted) return;
    await _act(() => _upload('/v1/business-profile/logo', f), 'Logo saved');
  }

  Future<void> _dropLogo() async {
    final yes = await askSure(context, title: 'Remove the logo?', body: 'Your card shows a letter until you add another.', ok: 'Remove', danger: true, icon: 'b-trash');
    if (yes && mounted) await _act(() async => _apply(await _t.send('DELETE', '/v1/business-profile/logo')), 'Logo removed');
  }

  /// BusinessProfile.tsx addPhotos: as many as there is room for, one
  /// after another.
  Future<void> _addPhotos() async {
    final d = _data;
    if (d == null) return;
    final room = ((d['max_gallery'] as num?)?.toInt() ?? 12) - ((d['gallery'] as List?)?.length ?? 0);
    final fs = await _pick(room);
    if (fs.isEmpty || !mounted) return;
    setState(() => _uploading = fs.length);
    await _act(() async {
      for (final f in fs) {
        await _upload('/v1/business-profile/gallery', f);
        if (mounted) setState(() => _uploading--);
      }
    });
    if (mounted) setState(() => _uploading = 0);
  }

  Future<bool> _remove(String id) => _act(() async => _apply(await _t.send('DELETE', '/v1/business-profile/gallery/${Uri.encodeComponent(id)}')), 'Photo removed');

  /// The photo at [i] goes to place [to].
  void _move(List<String> ids, int i, int to) {
    if (to < 0 || to >= ids.length || to == i) return;
    final next = [...ids];
    final x = next.removeAt(i);
    next.insert(to, x);
    _act(() async => _apply(await _t.send('PUT', '/v1/business-profile/gallery/order', body: {'ids': next})));
  }

  Future<void> _caption(String id, String text) async {
    final was = ((_data?['gallery'] as List?) ?? const []).whereType<Map>().where((g) => g['id'] == id).map((g) => g['caption'] as String? ?? '').firstOrNull;
    // Removed meanwhile, or the same: nothing to save.
    if (was == null || text == was) return;
    await _try(() async {
      await _t.send('PATCH', '/v1/business-profile/gallery/${Uri.encodeComponent(id)}', body: {'caption': text});
      final d = _data;
      if (d == null || !mounted) return;
      setState(() {
        _data = {
          ...d,
          'gallery': [
            for (final g in (d['gallery'] as List))
              if (g is Map && g['id'] == id) {...g.cast<String, dynamic>(), 'caption': text} else g,
          ],
        };
      });
    });
  }

  /// What an open photo's sheet redraws by.
  final _changes = ValueNotifier(0);

  @override
  void setState(VoidCallback fn) {
    super.setState(fn);
    _changes.value++;
  }

  List<Map<String, dynamic>> get _gallery => ((_data?['gallery'] as List?) ?? const []).whereType<Map<String, dynamic>>().toList();
  int get _most => (_data?['max_gallery'] as num?)?.toInt() ?? 12;

  @override
  Widget build(BuildContext context) => PopScope(
    // Words typed and not saved are asked about first.
    canPop: !_manage || !_dirty,
    onPopInvokedWithResult: (did, _) async {
      if (did || _busy) return;
      final leave = await askSure(context, title: 'Leave without saving?', body: 'What you changed on your card will be lost.', ok: 'Leave without saving', cancel: 'Stay', danger: true, icon: 'b-note');
      if (leave && context.mounted) Navigator.of(context).pop();
    },
    child: TkOpen(child: Builder(builder: _page)),
  );

  // As drawn (docs/spec/mobile-app-look.md, "The open look"): you as others
  // see you, being found, your card's words, then the photos.
  Widget _page(BuildContext context) {
    final d = _data;
    return TkPageScreen(
      title: 'Your business in Explore',
      backLabel: widget.backLabel,
      children: [
        if (_error != null && d != null) TkErrorBox(_error!),
        if (d == null && _error != null)
          TkNotLoaded(
            'Your profile did not load',
            why: _error!,
            onTry: () async {
              setState(() => _error = null);
              await _load();
            },
          )
        else if (d == null)
          const TkLoading(label: 'Loading your profile…')
        else ...[
          _AsSeen(
            transport: _t,
            name: _name.text.isNotEmpty ? _name.text : (widget.chats.auth.me?.tenantName ?? ''),
            tagline: _tagline.text,
            area: _area.text,
            logo: photoPath(d['logo'] as Map<String, dynamic>?),
            photos: [
              for (final g in _gallery)
                ?photoPath(g['photo'] as Map<String, dynamic>?, '800'),
            ],
          ),
          _found(),
          ..._card(d),
          _photos(context),
        ],
      ],
    );
  }

  /// Be found in Explore, what it means in a line, and its switch.
  Widget _found() => Semantics(
    container: true,
    label: 'Being found',
    explicitChildNodes: true,
    child: TkSwitchRow(
      label: 'Be found in Explore',
      hint: _settings == null ? 'Checking…' : foundLine(_settings!),
      on: _settings?['findable_now'] == true,
      onChanged: !_manage || _busy || _settings == null ? null : _findable,
    ),
  );

  List<Widget> _card(Map<String, dynamic> d) {
    final logo = photoPath(d['logo'] as Map<String, dynamic>?);
    final name = _name.text.trim();
    Widget face(double size) => logo != null ? ClipOval(child: ApiImage(transport: _t, path: logo, width: size, height: size)) : BusinessFace(name: name.isEmpty ? '?' : name, size: size);
    Widget field(String label, TextEditingController c, {int? max, String? hint, String? like, int lines = 1, bool count = false}) => tkOnLine(
      TkKitField(
        label: label,
        hint: hint,
        count: count ? '${c.text.runes.length} of ${max == 1000 ? '1,000' : max}' : null,
        child: TkTextBox(controller: c, max: max, hint: like, lines: lines, enabled: _manage),
      ),
    );
    return [
      TkSection(
        title: 'Your card',
        inset: 66,
        children: [
          TkListRow(
            leading: ExcludeSemantics(child: face(46)),
            title: 'Logo',
            sub: logo != null ? 'Shown on your card and in chats' : 'A letter shows until you add one',
            subLines: 2,
            semanticsLabel: _manage ? (logo != null ? 'Change logo' : 'Add a logo') : (logo != null ? 'Your logo' : null),
            chevron: false,
            trailing: _manage ? ExcludeSemantics(child: TkInWords(label: logo != null ? 'Change' : 'Add', size: 15.5, onTap: _busy ? null : _logo)) : null,
            onTap: _manage && !_busy ? _logo : null,
          ),
          if (_manage && logo != null)
            Align(
              alignment: Alignment.centerLeft,
              child: Padding(
                padding: const EdgeInsets.only(left: 66),
                child: TkInWords(label: 'Remove logo', danger: true, size: 15.5, room: const EdgeInsets.symmetric(vertical: 12), onTap: _busy ? null : _dropLogo),
              ),
            ),
        ],
      ),
      field('Name', _name, max: maxName, hint: 'Your storefront’s name, or your business’s'),
      field('One line about you', _tagline, max: maxTagline, like: 'Cement and sand, delivered', count: true),
      field('Area', _area, max: maxArea, like: 'Such as Ikeja or Wuse 2'),
      field('About', _about, max: maxAbout, lines: 3, count: true),
      tkOnLine(
        CategoryPicker(
          chosen: _cats,
          asked: _cats.isEmpty && (_settings?['findable_now'] == true),
          onChanged: _manage && !_busy ? (v) => setState(() => _cats = v) : null,
        ),
      ),
      // A rider: a business whose service is delivery.
      TkSwitchRow(label: 'I deliver for other businesses', on: _delivers, onChanged: _manage ? (v) => setState(() => _delivers = v) : null),
      if (_delivers) ...[
        field('What you deliver with', _vehicle, max: maxVehicle, like: 'Bike, van, on foot'),
        field('Areas you deliver to', _areas, like: 'Lekki, Ajah, Victoria Island'),
        if (areasOver(_areas.text) > 0) TkErrorBox('$maxDeliveryAreas areas at most: take ${areasOver(_areas.text)} out to save.'),
      ],
      if (_manage) tkOnLine(TkCta(label: 'Save', waits: false, onTap: _busy || !_dirty || (_delivers && areasOver(_areas.text) > 0) ? null : _save)),
    ];
  }

  /// The photos three across, the words under each; one tapped opens on
  /// its own, where it is moved, named and removed.
  Widget _photos(BuildContext context) {
    final t = TkTheme.tokens(context);
    final gallery = _gallery;
    final full = gallery.length >= _most;
    final add = _busy || _uploading > 0 || full ? null : _addPhotos;
    final quiet = tkText(size: 15, lineHeight: 1.42, color: t.muted);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      child: TkSection(
        title: 'Photos',
        countWords: '${gallery.length} of $_most',
        inset: 0,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 8, 4, 0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (gallery.isNotEmpty)
                  LayoutBuilder(
                    builder: (context, box) {
                      final across = MediaQuery.textScalerOf(context).scale(10) > 13 ? 2 : 3;
                      final w = (box.maxWidth - 12 * (across - 1)) / across;
                      return Wrap(
                        spacing: 12,
                        runSpacing: 16,
                        children: [
                          for (final (i, g) in gallery.indexed) SizedBox(key: ValueKey(g['id']), width: w, child: _tile(context, g, i, w)),
                        ],
                      );
                    },
                  )
                else if (_uploading == 0)
                  Text('Show your shop, your products and your team. Other businesses see a letter until you add one.', style: quiet),
                if (_uploading > 0)
                  Padding(
                    padding: const EdgeInsets.only(top: 14),
                    child: Semantics(liveRegion: true, child: Text('Adding $_uploading ${_uploading == 1 ? 'photo' : 'photos'}…', style: quiet)),
                  ),
                if (gallery.length > shownPhotos) Padding(padding: const EdgeInsets.only(top: 14), child: Text('Others see the first $shownPhotos. Move the ones you want seen to the front.', style: quiet)),
                if (_manage && full) Padding(padding: const EdgeInsets.only(top: 14), child: Text('That is the most photos.', style: quiet)),
                if (_manage && !full) TkInWords(label: 'Add a photo', icon: 'b-camera', worded: true, size: 16, room: const EdgeInsets.symmetric(vertical: 12), onTap: add),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _tile(BuildContext context, Map<String, dynamic> g, int i, double side) {
    final t = TkTheme.tokens(context);
    final caption = g['caption'] as String? ?? '';
    final path = photoPath(g['photo'] as Map<String, dynamic>?);
    final refused = _refused(g);
    void open() => unawaited(showTkOpenSheet<void>(context, (_) => _PhotoSheet(page: this, id: g['id'] as String)));
    return Semantics(
      container: true,
      button: true,
      image: true,
      label: ['Photo ${i + 1}', if (caption.isNotEmpty) caption, if (refused) _notAccepted].join(': '),
      onTap: open,
      excludeSemantics: true,
      child: TkPress(
        onTap: open,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            ClipRRect(
              borderRadius: BorderRadius.circular(18),
              child: SizedBox(
                width: side,
                height: side,
                child: Stack(
                  fit: StackFit.expand,
                  children: [
                    ColoredBox(color: TkLook.of(context).soft),
                    if (path != null) ApiImage(transport: _t, path: path),
                    if (i == 0)
                      Positioned(
                        left: 8,
                        top: 8,
                        child: Container(
                          padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
                          decoration: BoxDecoration(color: t.primary, borderRadius: BorderRadius.circular(999)),
                          child: Text('First', style: tkText(size: 12.5, weight: 650, lineHeight: 1.2, color: t.primaryText)),
                        ),
                      ),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 7),
            if (refused)
              Text('Not accepted', style: tkText(size: 14.5, lineHeight: 1.35, color: t.text).merge(tkStandOut(TkLook.of(context).redInk)))
            else
              Text(caption.isEmpty ? (_manage ? 'Add words' : '') : caption, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 14.5, lineHeight: 1.35, color: caption.isEmpty ? t.muted : t.text)),
          ],
        ),
      ),
    );
  }
}

const _notAccepted = 'Not accepted for a public page. Remove it.';
bool _refused(Map<String, dynamic> g) => (g['photo'] as Map?)?['moderation'] == 'rejected';

/// Your business as another sees it in Explore: its first photos wide, its
/// face over them, Connect as they have it, the name and the line under it.
class _AsSeen extends StatelessWidget {
  const _AsSeen({required this.transport, required this.name, required this.tagline, required this.area, this.logo, required this.photos});
  final Transport transport;
  final String name;
  final String tagline;
  final String area;
  final String? logo;
  final List<String> photos;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final line = [tagline, area].where((s) => s.isNotEmpty).join(' · ');
    final shown = photos.take(3).toList();
    final more = photos.length - shown.length;
    final called = name.isEmpty ? 'Your business' : name;
    const face = 72.0;
    return Semantics(
      container: true,
      label: 'How your card looks',
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('How other businesses see you', style: tkText(size: 15, lineHeight: 1.42, color: t.muted)),
            const SizedBox(height: 10),
            ExcludeSemantics(
              child: Stack(
                children: [
                  Column(
                    children: [
                      ClipRRect(
                        borderRadius: BorderRadius.circular(24),
                        child: Container(
                          height: 148,
                          color: look.soft,
                          alignment: Alignment.center,
                          child: shown.isEmpty
                              ? Text('Add your first photo', style: tkText(size: 15, weight: 550, color: t.muted))
                              : Row(
                                  crossAxisAlignment: CrossAxisAlignment.stretch,
                                  children: [
                                    for (final (i, src) in shown.indexed) ...[
                                      if (i > 0) const SizedBox(width: 3),
                                      Expanded(
                                        child: Stack(
                                          fit: StackFit.expand,
                                          children: [
                                            ApiImage(transport: transport, path: src),
                                            if (more > 0 && i == 2)
                                              Positioned(
                                                right: 10,
                                                top: 10,
                                                child: Container(
                                                  padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
                                                  decoration: BoxDecoration(color: t.tkPhotoChip, borderRadius: BorderRadius.circular(999)),
                                                  child: Text('+$more', style: tkText(size: 13, weight: 650, lineHeight: 1.2, color: t.tkPhotoInk)),
                                                ),
                                              ),
                                          ],
                                        ),
                                      ),
                                    ],
                                  ],
                                ),
                        ),
                      ),
                      const SizedBox(height: 46),
                    ],
                  ),
                  Positioned(
                    left: 8,
                    bottom: 2,
                    child: Container(
                      padding: const EdgeInsets.all(4),
                      decoration: BoxDecoration(color: look.ground, shape: BoxShape.circle),
                      child: logo != null
                          ? ClipOval(child: ApiImage(transport: transport, path: logo!, width: face, height: face))
                          : BusinessFace(name: called, size: face, letterSize: 24),
                    ),
                  ),
                  // Connect as they have it: a picture of it, not a button.
                  Positioned(
                    right: 0,
                    bottom: 2,
                    child: Container(
                      padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 11),
                      decoration: BoxDecoration(color: t.primary, borderRadius: BorderRadius.circular(999)),
                      child: Text('Connect', textScaler: MediaQuery.textScalerOf(context).clamp(maxScaleFactor: 1.4), style: tkText(size: 15, weight: 650, lineHeight: 1.2, color: t.primaryText)),
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 10),
            Text(called, style: tkOpenType(called, size: 24, lineHeight: 1.2, color: t.text)),
            const SizedBox(height: 3),
            Text(line.isEmpty ? 'A line about what you do' : line, style: tkText(size: 15.5, lineHeight: 1.42, color: t.muted)),
          ],
        ),
      ),
    );
  }
}

/// One photo on its own: the words under it (saved as they are typed),
/// where it stands among them, and taking it away.
class _PhotoSheet extends StatefulWidget {
  const _PhotoSheet({required this.page, required this.id});
  final _ProfileScreenState page;
  final String id;

  @override
  State<_PhotoSheet> createState() => _PhotoSheetState();
}

class _PhotoSheetState extends State<_PhotoSheet> {
  _ProfileScreenState get _p => widget.page;
  late final _text = TextEditingController(text: _mine?['caption'] as String? ?? '');
  late String _was = _text.text;
  Timer? _wait;

  Map<String, dynamic>? get _mine => _p._gallery.where((g) => g['id'] == widget.id).firstOrNull;

  /// Saved after a pause in typing, and when the sheet goes.
  void _save() {
    _wait?.cancel();
    _wait = null;
    unawaited(_p._caption(widget.id, _text.text.trim()));
  }

  @override
  void initState() {
    super.initState();
    _text.addListener(() {
      if (_text.text == _was) return;
      _was = _text.text;
      _wait?.cancel();
      _wait = Timer(const Duration(milliseconds: 1200), _save);
    });
  }

  @override
  void dispose() {
    // After this frame: the page redraws when it is saved.
    if (_wait != null) {
      _wait!.cancel();
      final page = _p, id = widget.id, words = _text.text.trim();
      scheduleMicrotask(() => unawaited(page._caption(id, words)));
    }
    _text.dispose();
    super.dispose();
  }

  Future<void> _remove() async {
    final yes = await askSure(context, title: 'Remove this photo?', body: 'To have it back, you add it again.', ok: 'Remove', danger: true, icon: 'b-trash');
    if (!yes || !mounted) return;
    _wait?.cancel();
    _wait = null;
    if (await _p._remove(widget.id) && mounted) Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) => ValueListenableBuilder(
    valueListenable: _p._changes,
    builder: (context, _, _) {
      final g = _mine;
      final ids = [for (final x in _p._gallery) x['id'] as String];
      final i = ids.indexOf(widget.id);
      // Gone meanwhile: the sheet is closing.
      if (g == null) return const SizedBox.shrink();
      final t = TkTheme.tokens(context);
      final look = TkLook.of(context);
      final path = photoPath(g['photo'] as Map<String, dynamic>?, '800');
      final caption = g['caption'] as String? ?? '';
      final free = !_p._busy;
      return TkFormSheet(
        fit: true,
        title: 'Photo ${i + 1} of ${ids.length}',
        wrong: _p._error,
        action: 'Done',
        onAction: () => Navigator.of(context).pop(),
        children: [
          tkOnLine(
            Semantics(
              image: true,
              label: caption.isEmpty ? 'Photo ${i + 1}' : caption,
              child: ClipRRect(
                borderRadius: BorderRadius.circular(22),
                child: SizedBox(
                  height: 210,
                  width: double.infinity,
                  child: Stack(
                    fit: StackFit.expand,
                    children: [
                      ColoredBox(color: look.soft),
                      if (path != null) ApiImage(transport: _p._t, path: path),
                    ],
                  ),
                ),
              ),
            ),
          ),
          if (_refused(g)) TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'Not accepted for a public page', sub: _p._manage ? 'Remove it.' : null, color: look.red),
          if (_p._manage) ...[
            tkOnLine(TkKitField(label: 'Words under it', child: TkTextBox(controller: _text, max: maxCaption, hint: 'Add words'))),
            TkPanel(
              inset: 56,
              children: [
                if (i > 0) TkListRow(title: 'Move earlier', icon: 'b-up', chevron: false, onTap: free ? () => _p._move(ids, i, i - 1) : null),
                if (i < ids.length - 1) TkListRow(title: 'Move later', icon: 'b-down', chevron: false, onTap: free ? () => _p._move(ids, i, i + 1) : null),
                if (i > 0) TkListRow(title: 'Make it the first', icon: 'b-star', chevron: false, onTap: free ? () => _p._move(ids, i, 0) : null),
                TkListRow(title: 'Remove this photo', icon: 'b-trash', danger: true, chevron: false, onTap: free ? () => unawaited(_remove()) : null),
              ],
            ),
          ] else if (caption.isNotEmpty)
            tkOnLine(Text(caption, style: tkText(size: 16, lineHeight: 1.45, color: t.text))),
        ],
      );
    },
  );
}
