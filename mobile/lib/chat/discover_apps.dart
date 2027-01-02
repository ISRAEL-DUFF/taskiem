// Apps in Discover (docs/spec/business-apps.md §6.10): companies' apps for
// the Taskiem chat, found by someone who has none of them yet. The strip on
// Discover's first screen, the rows of a search, the Apps page (search, the
// kinds, yours, those of businesses you know, the others) and one app's page:
// examples of its cards on the chat's wallpaper, what it can be asked, who
// runs it, and Add.

import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:share_plus/share_plus.dart';

import '../api/api.g.dart' show DiscoverFoundApp;
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/lock.dart' show stepOut;
import '../kit/kit.dart' show TkErrorBox, TkPress, TkTextButton;
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkQuiet, TkWide;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart' show TkCta;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'biz_app_card.dart' show AppCardData, AppChatCard, AppJson;
import 'biz_app_share.dart' show addOfferedApp;
import 'biz_apps.dart';
import 'biz_apps_page.dart' show AppPage;
import 'find_look.dart';
import 'my_chat.dart' show sayFailure;
import 'thread.dart' show WallpaperBox;
import 'you_taskiem.dart' show YouTaskiemScreen;

/// An app's page in Discover: as [app], with its examples as they came.
typedef AppFound = ({PersonApp app, String line, List<AppJson> examples});

/// A kind of app, to look through.
typedef AppKind = ({String key, String name});

/// What is found of apps.
typedef AppsFound = ({bool shown, List<AppKind> kinds, List<DiscoverFoundApp> apps, bool more});

extension DiscoverAppsApi on AppsApi {
  Future<AppsFound> discover({String q = '', String kind = '', int offset = 0}) async {
    final j = (await auth.transport.send('POST', '/v1/discover/apps', body: {if (q.isNotEmpty) 'q': q, if (kind.isNotEmpty) 'kind': kind, if (offset > 0) 'offset': offset}) as Map).cast<String, dynamic>();
    return (
      shown: j['shown'] == true,
      kinds: [for (final k in j['kinds'] as List? ?? const []) (key: '${(k as Map)['key']}', name: '${k['name']}')],
      apps: [for (final a in j['apps'] as List? ?? const []) DiscoverFoundApp.fromJson((a as Map).cast<String, dynamic>())],
      more: j['more'] == true,
    );
  }

  Future<AppFound> discovered(String handle) async {
    final j = (await auth.transport.send('GET', '/v1/discover/apps/${Uri.encodeComponent(handle)}') as Map).cast<String, dynamic>();
    return (
      app: PersonApp.fromJson((j['app']! as Map).cast<String, dynamic>()),
      line: j['line'] as String? ?? '',
      examples: [for (final e in j['examples'] as List? ?? const []) if ((e as Map)['answer'] case final Map<dynamic, dynamic> a) a.cast<String, dynamic>()],
    );
  }
}

/// Opens an app's page.
Future<void> openFoundApp(BuildContext context, Auth auth, DiscoverFoundApp a) =>
    tkPush<void>(context, DiscoverAppPage(auth: auth, handle: a.handle, name: a.name, colour: a.colour ?? ''));

/// Asks an app that is added: the Taskiem chat with its word typed.
Future<void> askFoundApp(BuildContext context, Auth auth, String handle) => tkPush<void>(context, YouTaskiemScreen(auth: auth, app: handle));

/// Its name with the shield, what it does, and what can be done with it.
class _AppWords extends StatelessWidget {
  const _AppWords(this.a);
  final DiscoverFoundApp a;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      AppName(a.name, style: tkText(size: 16.5, weight: 600, lineHeight: 1.3, color: TkTheme.tokens(context).text)),
      if (a.line.isNotEmpty) Text(a.line, style: tkText(size: 14, lineHeight: 1.4, color: TkTheme.tokens(context).muted)),
    ],
  );
}

String _said(DiscoverFoundApp a) => ['${a.name}, checked by Taskiem', a.line, if (a.added) 'Added'].where((s) => s.isNotEmpty).join('. ');

Widget _pressed(BuildContext context, DiscoverFoundApp a, VoidCallback onTap, Widget child) => Semantics(
  button: true,
  label: _said(a),
  excludeSemantics: true,
  onTap: onTap,
  child: TkPress(onTap: onTap, scale: 0.99, child: ColoredBox(color: TkLook.of(context).ground.withValues(alpha: 0), child: child)),
);

/// Apps one under another, each with Add, or Open once added.
class AppRows extends StatelessWidget {
  const AppRows({super.key, required this.auth, required this.apps, required this.onChanged});
  final Auth auth;
  final List<DiscoverFoundApp> apps;

  /// One was added, or its page put away: they are read again.
  final VoidCallback onChanged;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      for (final (i, a) in apps.indexed) ...[
        if (i > 0) Container(height: 1, margin: const EdgeInsets.only(left: 80, right: 20), color: TkLook.of(context).line),
        _row(context, a),
      ],
    ],
  );

  Widget _row(BuildContext context, DiscoverFoundApp a) {
    // Large text: the word under the rest, so a name keeps its room.
    final large = MediaQuery.textScalerOf(context).scale(10) > 14;
    final word = a.added
        ? TkInWords(label: 'Open', semantics: 'Open ${a.name}', size: 15.5, quiet: true, onTap: () => unawaited(askFoundApp(context, auth, a.handle)))
        : TkInWords(label: 'Add', semantics: 'Add ${a.name}', size: 15.5, onTap: () => unawaited(_add(context, a)));
    final body = Padding(
      padding: const EdgeInsets.fromLTRB(20, 13, 0, 13),
      child: Row(children: [AppMark(name: a.name, colour: a.colour ?? '', size: 46), const SizedBox(width: 14), Expanded(child: _AppWords(a))]),
    );
    final main = _pressed(context, a, () => unawaited(_open(context, a)), body);
    return large
        ? Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(padding: const EdgeInsets.only(right: 20), child: main),
              Padding(padding: const EdgeInsets.fromLTRB(80, 0, 20, 13), child: Align(alignment: Alignment.centerLeft, child: word)),
            ],
          )
        : Row(children: [Expanded(child: main), const SizedBox(width: 10), word, const SizedBox(width: 20)]);
  }

  Future<void> _open(BuildContext context, DiscoverFoundApp a) async {
    await openFoundApp(context, auth, a);
    onChanged();
  }

  Future<void> _add(BuildContext context, DiscoverFoundApp a) async {
    if (await addOfferedApp(context, auth, a.handle)) onChanged();
  }
}

/// Apps for your chat, across Discover's first screen.
class AppStrip extends StatelessWidget {
  const AppStrip({super.key, required this.auth, required this.apps, required this.onChanged});
  final Auth auth;
  final List<DiscoverFoundApp> apps;
  final VoidCallback onChanged;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final wide = 152 * (MediaQuery.textScalerOf(context).scale(10) / 10).clamp(1.0, 1.6);
    final rows = AppRows(auth: auth, apps: apps, onChanged: onChanged);
    return Semantics(
      container: true,
      label: 'Apps for your chat',
      explicitChildNodes: true,
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.symmetric(horizontal: 20),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            for (final (i, a) in apps.indexed) ...[
              if (i > 0) const SizedBox(width: 26),
              SizedBox(
                width: wide,
                child: Stack(
                  children: [
                    _pressed(
                      context,
                      a,
                      () => unawaited(rows._open(context, a)),
                      Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          Row(
                            children: [
                              AppMark(name: a.name, colour: a.colour ?? '', size: 50),
                              const Spacer(),
                              if (a.added) Text('Added', style: tkText(size: 15, weight: 500, color: t.muted)),
                            ],
                          ),
                          const SizedBox(height: 10),
                          _AppWords(a),
                        ],
                      ),
                    ),
                    if (!a.added)
                      Positioned(
                        right: 0,
                        top: 0,
                        height: 50,
                        child: Center(child: TkInWords(label: 'Add', semantics: 'Add ${a.name}', size: 15.5, onTap: () => unawaited(rows._add(context, a)))),
                      ),
                  ],
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// The Apps page.
class DiscoverAppsPage extends StatelessWidget {
  const DiscoverAppsPage({super.key, required this.auth, this.q = ''});
  final Auth auth;
  final String q;

  @override
  Widget build(BuildContext context) => TkOpen(child: _AppsOpen(this));
}

class _AppsOpen extends StatefulWidget {
  const _AppsOpen(this.page);
  final DiscoverAppsPage page;

  @override
  State<_AppsOpen> createState() => _AppsOpenState();
}

class _AppsOpenState extends State<_AppsOpen> {
  Auth get _auth => widget.page.auth;
  late final _q = TextEditingController(text: widget.page.q);
  late String _was = widget.page.q;
  String _kind = '';
  AppsFound? _got;
  String? _error;
  bool _moring = false;
  Timer? _wait;

  /// Each asking's number: an older one's answer is let go.
  int _asked = 0;

  @override
  void initState() {
    super.initState();
    _q.addListener(_typed);
    unawaited(_load());
  }

  @override
  void dispose() {
    _wait?.cancel();
    _q.dispose();
    super.dispose();
  }

  void _typed() {
    if (_q.text.trim() == _was) return;
    _was = _q.text.trim();
    _wait?.cancel();
    _wait = Timer(const Duration(milliseconds: 400), _load);
  }

  Future<void> _load() async {
    final n = ++_asked;
    try {
      final got = await AppsApi(_auth).discover(q: _was, kind: _kind);
      if (mounted && n == _asked) setState(() => (_got = got, _error = null, _moring = false));
    } on Object catch (e) {
      if (mounted && n == _asked) setState(() => (_error = sayFailure(e), _moring = false));
    }
  }

  Future<void> _more() async {
    final had = _got;
    if (had == null || _moring) return;
    final n = _asked;
    setState(() => _moring = true);
    try {
      final got = await AppsApi(_auth).discover(q: _was, kind: _kind, offset: had.apps.length);
      if (!mounted || n != _asked) return;
      final seen = {for (final a in had.apps) a.handle};
      setState(() => _got = (shown: got.shown, kinds: got.kinds, apps: [...had.apps, for (final a in got.apps) if (seen.add(a.handle)) a], more: got.more && got.apps.isNotEmpty));
    } on Object catch (e) {
      if (mounted && n == _asked) setState(() => _error = sayFailure(e));
    } finally {
      if (mounted && n == _asked) setState(() => _moring = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final got = _got;
    final apps = got?.apps ?? const <DiscoverFoundApp>[];
    final yours = [for (final a in apps) if (a.added) a];
    final known = [for (final a in apps) if (!a.added && a.known) a];
    final others = [for (final a in apps) if (!a.added && !a.known) a];
    final asked = _was.isNotEmpty || _kind.isNotEmpty;
    return FindPage(
      title: 'Apps',
      back: true,
      backLabel: 'Back to Discover',
      onRefresh: _load,
      search: FindSearch(controller: _q, label: 'Search apps', hint: 'Search apps', clears: true),
      children: [
        if (got != null && got.shown)
          FindChips(
            categories: [for (final k in got.kinds) (k.key, k.name)],
            on: {if (_kind.isNotEmpty) _kind},
            // One kind at a time: All, or the one pressed again, is none.
            onPick: (k) {
              setState(() => _kind = k == null || k == _kind ? '' : k);
              unawaited(_load());
            },
          ),
        if (_error != null) Padding(padding: const EdgeInsets.fromLTRB(16, 14, 16, 0), child: Semantics(liveRegion: true, child: TkErrorBox(_error!))),
        if (got == null && _error == null) const Padding(padding: EdgeInsets.symmetric(horizontal: 16), child: TkSkeleton(rows: 4, label: 'Finding apps…')),
        if (got != null && !got.shown)
          const FindEmpty(mark: 'b-plug', title: 'No apps yet', words: 'Companies are making theirs. When one gives you its word for Taskiem, type it after / in your Taskiem chat.')
        else if (got != null && apps.isEmpty)
          FindEmpty(mark: 'b-plug', title: 'No app found', words: asked ? 'Try another word, or All.' : 'Look again later.'),
        for (final (title, some) in [('Yours', yours), ('From businesses you know', known), (yours.isEmpty && known.isEmpty ? 'Apps for your chat' : 'More apps', others)])
          if (some.isNotEmpty) ...[
            FindSectionHead(title: title),
            AppRows(auth: _auth, apps: some, onChanged: () => unawaited(_load())),
          ],
        if (got?.more ?? false)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 8),
            child: Center(child: TkTextButton(label: _moring ? 'Loading…' : 'Show more apps', onTap: _moring ? null : _more)),
          ),
      ],
    );
  }
}

/// One app's page.
class DiscoverAppPage extends StatefulWidget {
  const DiscoverAppPage({super.key, required this.auth, required this.handle, required this.name, required this.colour});
  final Auth auth;
  final String handle, name, colour;

  @override
  State<DiscoverAppPage> createState() => _DiscoverAppPageState();
}

class _DiscoverAppPageState extends State<DiscoverAppPage> {
  AppFound? _got;
  String? _error;
  bool _gone = false, _busy = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final got = await AppsApi(widget.auth).discovered(widget.handle);
      if (mounted) setState(() => (_got = got, _error = null, _gone = false));
    } on Object catch (e) {
      final gone = e is ApiError && e.status == 404;
      if (mounted) setState(() => (_gone = gone, _error = gone ? '${widget.name} is not in Discover now.' : sayFailure(e), _got = gone ? null : _got));
    }
  }

  Future<void> _add() async {
    if (_busy) return;
    setState(() => _busy = true);
    final added = await addOfferedApp(context, widget.auth, widget.handle);
    if (!mounted) return;
    setState(() => _busy = false);
    if (added) unawaited(_load());
  }

  void _share(PersonApp a) => unawaited(stepOut(() => SharePlus.instance.share(ShareParams(text: '${widget.auth.transport.base}/a/${a.handle}', subject: '${a.name} on Taskiem'))));

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final got = _got, a = got?.app;
    final n = widget.name;
    final stands = a == null ? '' : appStands(a);
    return TkPageScreen(
      // The name is the page's own, large under the head.
      title: a == null ? n : '',
      backLabel: 'Back to Discover',
      onRefresh: _load,
      menu: [
        if (a != null && a.added) ('Your settings for $n', () async {
          await tkPush<void>(context, AppPage(auth: widget.auth.you, handle: a.handle, name: a.name, colour: a.colour));
          unawaited(_load());
        }),
        if (a != null) ('Report this app', () => unawaited(reportApp(context, widget.auth.you, a.handle, a.name))),
      ],
      action: a == null ? null : TkHeadButton(icon: 'b-share', label: 'Share $n', onTap: () => _share(a)),
      foot: a == null
          ? null
          : TkCta(
              label: a.added ? 'Open $n' : (_busy ? 'Adding…' : 'Add $n'),
              waits: false,
              onTap: a.added ? () => unawaited(askFoundApp(context, widget.auth, a.handle)) : (_busy || stands.isNotEmpty ? null : () => unawaited(_add())),
            ),
      children: [
        if (_error != null) a == null && !_gone ? TkNotLoaded('Couldn’t open $n', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (a == null && _error == null) const TkLoading(label: 'Loading…'),
        if (a != null) ...[
          _top(context, a, got!.line),
          if (stands.isNotEmpty) TkQuiet(stands),
          if (got.examples.isNotEmpty) TkWide(child: _Examples(auth: widget.auth.you, app: a, answers: got.examples)),
          TkSection(
            title: 'What you can ask',
            children: [for (final c in a.commands) TkListRow(title: c.title, titleLines: 2, sub: c.about, subLines: 3, icon: appIcon(c.title), chevron: false)],
          ),
          TkSection(
            title: 'Who runs it',
            children: [
              TkListRow(title: a.company, titleLines: 2, sub: a.checked ? 'Checked by Taskiem' : '', icon: 'b-shield', chevron: false),
              TkListRow(title: a.asks.isEmpty ? 'It asks for none of your details' : 'It asks for ${_lower(appSeesWords(a.asks))}', titleLines: 3, sub: a.asks.isEmpty ? '' : 'You agree when you add it', icon: 'b-person', chevron: false),
              TkListRow(title: '$n runs this, not Taskiem', titleLines: 2, sub: 'What you have there is with $n', subLines: 2, icon: 'b-store', chevron: false),
            ],
          ),
        ],
      ],
    );
  }

  static String _lower(String s) => s.isEmpty ? s : '${s[0].toLowerCase()}${s.substring(1)}';

  Widget _top(BuildContext context, PersonApp a, String line) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 0, 4, 2),
      child: Row(
        children: [
          AppMark(name: a.name, colour: a.colour, size: 68),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Semantics(header: true, child: AppName(a.name, checked: a.checked, style: tkOpenType(a.name, size: 27, lineHeight: 1.15, color: t.text))),
                const SizedBox(height: 3),
                Text(line.isEmpty ? a.about : line, style: tkText(size: 15.5, lineHeight: 1.4, color: t.muted)),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Examples of its cards, as they look in the chat, on the chat's wallpaper:
/// made-up figures, and nothing on them can be pressed.
class _Examples extends StatelessWidget {
  const _Examples({required this.auth, required this.app, required this.answers});
  final Auth auth;
  final PersonApp app;
  final List<AppJson> answers;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final screen = MediaQuery.sizeOf(context).width;
    // One: across the page. More: the next one's edge is seen.
    final wide = answers.length == 1 ? screen - 40 : (262 * (MediaQuery.textScalerOf(context).scale(10) / 10).clamp(1.0, 1.3)).clamp(0, screen - 60).toDouble();
    return WallpaperBox(
      ground: t.chatWallpaper,
      doodle: t.chatDoodle,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            padding: const EdgeInsets.fromLTRB(20, 18, 20, 10),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                for (final (i, x) in answers.indexed) ...[
                  if (i > 0) const SizedBox(width: 12),
                  Container(
                    width: wide,
                    padding: const EdgeInsets.fromLTRB(15, 11, 15, 14),
                    decoration: BoxDecoration(color: TkPaperLook.of(context).paper, borderRadius: BorderRadius.circular(16)),
                    child: AppChatCard(
                      auth: auth,
                      card: AppCardData({'view': 'section', 'handle': app.handle, 'name': app.name, 'colour': app.colour, 'answer': x}),
                      now: DateTime.now,
                      onSaid: (_) {},
                      onChanged: () async {},
                    ),
                  ),
                ],
              ],
            ),
          ),
          Padding(padding: const EdgeInsets.fromLTRB(20, 0, 20, 12), child: Text('Examples from ${app.name}', style: tkText(size: 13, lineHeight: 1.4, color: t.muted))),
        ],
      ),
    );
  }
}
