// What Taskiem tells everyone (docs/operator-console.md#announcements): one
// quiet line over the home's bottom bar, as "No connection" is; a tap opens
// all of it, and closing that puts it away for good, on every device.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show Announcement, SeeAnnouncementRequest;
import '../app/auth.dart';
import '../app/links.dart';
import '../kit/icon.dart';
import '../kit/mobile.dart' show TkFormSheet;
import '../kit/modal.dart';
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';

/// The announcement showing now, or null. Read quietly: nothing shows when
/// it cannot be.
class Announcements extends ValueNotifier<Announcement?> {
  Announcements(this.auth) : super(null);
  final Auth auth;

  /// How long before the app, come back to, looks again.
  static const _again = Duration(minutes: 10);
  DateTime? _read;
  bool _gone = false;

  Future<void> load() async {
    _read = DateTime.now();
    try {
      final a = (await auth.api.myAnnouncement()).announcement;
      if (_gone) return;
      value = a;
      if (a != null && !a.seen) unawaited(_tell(a, closed: false));
    } on Object {
      // Nothing shown.
    }
  }

  /// The app is in front again.
  void again() {
    final r = _read;
    if (r == null || DateTime.now().difference(r) > _again) unawaited(load());
  }

  void close(Announcement a) {
    if (value?.id == a.id) value = null;
    unawaited(_tell(a, closed: true));
  }

  /// Not kept: shown again the next time it is read.
  Future<void> _tell(Announcement a, {required bool closed}) async {
    try {
      await auth.api.seeAnnouncement(id: a.id, body: SeeAnnouncementRequest(closed: closed));
    } on Object {
      // Told the next time.
    }
  }

  @override
  void dispose() {
    _gone = true;
    super.dispose();
  }
}

/// Its title over the bottom bar; nothing when there is none.
class AnnouncementLine extends StatelessWidget {
  const AnnouncementLine({super.key, required this.told});
  final Announcements told;

  @override
  Widget build(BuildContext context) => TkOpen(child: ValueListenableBuilder<Announcement?>(
    valueListenable: told,
    builder: (context, a, _) {
      if (a == null) return const SizedBox(width: double.infinity);
      return NewsLine(icon: 'bell', words: a.title, label: 'From Taskiem: ${a.title}', onTap: () => unawaited(_open(context, a)));
    },
  ));

  Future<void> _open(BuildContext context, Announcement a) async {
    final link = a.link == null ? null : Uri.tryParse(a.link!);
    await showTkOpenSheet<void>(context, (context) {
      final words = Text(a.words, style: tkText(size: 16, lineHeight: 1.5, color: TkTheme.tokens(context).text));
      // Only to read: the sheet's own × puts it away.
      if (link == null) return TkSheet(fit: true, title: a.title, body: SingleChildScrollView(padding: const EdgeInsets.fromLTRB(20, 0, 20, 34), child: words));
      return TkFormSheet(
        title: a.title,
        fit: true,
        action: 'Read more',
        onAction: () async {
          if (await openInBrowser(link)) {
            if (context.mounted) Navigator.of(context).pop();
          } else if (context.mounted) {
            showTkToast(context, 'That page could not be opened', error: true);
          }
        },
        children: [Padding(padding: const EdgeInsets.fromLTRB(4, 0, 4, 8), child: words)],
      );
    });
    told.close(a);
  }
}

/// One quiet line over the home's bottom bar; a tap opens all of it.
class NewsLine extends StatelessWidget {
  const NewsLine({super.key, required this.icon, required this.words, required this.label, required this.onTap});
  final String icon, words, label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      button: true,
      container: true,
      label: label,
      excludeSemantics: true,
      onTap: onTap,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 48),
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
          // The ground of the bar it sits on.
          decoration: BoxDecoration(color: Color.alphaBlend(TkLook.of(context).bar, TkLook.of(context).ground), border: Border(top: BorderSide(color: TkLook.of(context).line))),
          child: Row(
            children: [
              TkIcon(icon, size: 18, color: t.muted),
              const SizedBox(width: 10),
              Expanded(child: Text(words, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 15, weight: 500, color: t.text))),
            ],
          ),
        ),
      ),
    );
  }
}
