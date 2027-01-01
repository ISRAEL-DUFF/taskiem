// Business apps inside a business (docs/spec/business-apps.md §14.6): an
// owner adds another company's app to the business, and chooses who of its
// people uses it. The company has one customer, the business; it is told who
// asked, by name. The web's BizAppInside.tsx says the same.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../app/prefs.dart' show Prefs;
import '../kit/forms.dart' show TkSwitch;
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/open_money.dart';
import '../theme/theme.dart';
import 'biz_apps.dart';
import 'give_task.dart' show roleWords;
import 'my_chat.dart' show sayFailure;
import 'taskiem.dart' show TaskiemData, TaskiemScreen;
import 'chats.dart' show ChatsData;
import 'you_taskiem.dart' show YouTaskiemScreen;

String _s(Object? v) => v is String ? v : '';

/// Whether the apps here are a business's: its own session, not You.
bool appsInside(Auth auth) => !auth.isYou && !auth.personal;

/// Whether they may add, change and remove the apps here: their own on You;
/// in a business, its owners.
bool appOwner(Auth auth) => !appsInside(auth) || ((auth.me?.roles as List?)?.contains('owner') ?? false);

/// What the business is called, here.
String appShop(Auth auth, [String knownAs = '']) => knownAs.isNotEmpty ? knownAs : auth.me?.tenantName ?? 'your business';

/// One of a business's people, and whether they use an app; [pin]: also what
/// needs the company's own PIN.
typedef AppStaffer = ({String id, String name, String role, bool owner, bool uses, bool pin});

class AppStaff {
  AppStaff(Map<String, dynamic> j)
    : people = [
        for (final p in j['people'] is List ? j['people'] as List : const [])
          if (p is Map) (id: _s(p['id']), name: _s(p['name']), role: _s(p['role']), owner: p['owner'] == true, uses: p['uses'] == true, pin: p['pin'] == true),
      ],
      asksPin = j['asks_pin'] == true;
  final List<AppStaffer> people;
  final bool asksPin;

  /// Who uses it, in a line: "You, Amaka and Tunde".
  String words(String me) {
    final names = [for (final p in people) if (p.uses) p.id == me ? 'You' : p.name.split(' ').first];
    final some = names.length > 4 ? [...names.take(3), '${names.length - 3} more'] : names;
    return some.length < 2 ? some.join() : '${some.sublist(0, some.length - 1).join(', ')} and ${some.last}';
  }
}

/// What a card says to one of a business's people who cannot use the app
/// there, or to a person whose app is for businesses only.
({String icon, String bold, String says, bool ask}) appNotYours(String name, String trouble) => switch (trouble) {
  'businesses' => (icon: 'b-store', bold: '$name is for businesses only.', says: 'Add it in your business’s Taskiem chat.', ask: false),
  'people' => (icon: 'b-person', bold: '$name is for people only.', says: 'Use it on your own side, under You.', ask: false),
  'owner' => (icon: 'b-lock', bold: '$name isn’t added here yet.', says: 'Only the owner can add it.', ask: true),
  'pin' => (icon: 'b-lock', bold: 'This needs the $name PIN.', says: 'The owner chooses who can use it.', ask: true),
  _ => (icon: 'b-lock', bold: 'You can’t use $name here yet.', says: 'Your business has it, and the owner chooses who uses it.', ask: true),
};

// --- who can use it ---

/// Who an owner has ticked so far.
class AppChosen extends ChangeNotifier {
  AppChosen(this.got) : on = {for (final p in got.people) if (p.uses && !p.owner) p.id}, pins = {for (final p in got.people) if (p.pin && !p.owner) p.id};
  final AppStaff got;
  final Set<String> on, pins;

  void pick(String id, bool yes) {
    yes ? on.add(id) : on.remove(id);
    if (!yes) pins.remove(id);
    notifyListeners();
  }

  void pin(String id, bool yes) {
    yes ? pins.add(id) : pins.remove(id);
    notifyListeners();
  }

  List<Map<String, dynamic>> get body => [for (final p in got.people) if (on.contains(p.id)) {'id': p.id, 'pin': pins.contains(p.id)}];
  int get count => on.length + got.people.where((p) => p.owner).length;
}

/// The business's people, each ticked or not; its owners always may.
class AppWho extends StatelessWidget {
  const AppWho({super.key, required this.name, required this.chosen, required this.me, this.busy = false});
  final String name, me;
  final AppChosen chosen;
  final bool busy;

  @override
  Widget build(BuildContext context) {
    final got = chosen.got;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSection(
          children: [
            for (final p in got.people) ...[
              Semantics(
                checked: p.owner || chosen.on.contains(p.id),
                enabled: !p.owner,
                child: TkListRow(
                  title: p.id == me ? 'You' : p.name,
                  titleLines: 2,
                  sub: roleWords(p.role),
                  leading: TkFace(tkInitials(p.name), name: p.name, size: 40),
                  trailing: Opacity(opacity: p.owner ? 0.45 : 1, child: TkRoundTick(p.owner || chosen.on.contains(p.id))),
                  onTap: p.owner || busy ? null : () => chosen.pick(p.id, !chosen.on.contains(p.id)),
                ),
              ),
              if (got.asksPin && !p.owner && chosen.on.contains(p.id))
                TkListRow(
                  title: 'Can use the $name PIN',
                  titleLines: 2,
                  leading: const SizedBox(width: 40),
                  chevron: false,
                  merge: false,
                  trailing: TkSwitch(label: 'Can use the $name PIN: ${p.name}', on: chosen.pins.contains(p.id), onChanged: busy ? null : (yes) => chosen.pin(p.id, yes)),
                ),
            ],
          ],
        ),
        if (got.asksPin) TkQuiet('$name has a PIN of its own for some things. It is one PIN for the business, so let only the people you trust with it use them.'),
        if (got.asksPin) const SizedBox(height: 10),
        const TkQuiet('Someone who leaves the business can no longer use it. The account stays yours.'),
      ],
    );
  }
}

/// Who can use [app], changed by an owner; who does now, once saved.
Future<AppStaff?> changeAppPeople(BuildContext context, Auth auth, PersonApp app, AppStaff got) => showTkOpenSheet<AppStaff>(context, (_) => AppPeopleSheet(auth: auth, app: app, got: got));

class AppPeopleSheet extends StatefulWidget {
  const AppPeopleSheet({super.key, required this.auth, required this.app, required this.got});
  final Auth auth;
  final PersonApp app;
  final AppStaff got;

  @override
  State<AppPeopleSheet> createState() => _AppPeopleSheetState();
}

class _AppPeopleSheetState extends State<AppPeopleSheet> with TkSending {
  late final _who = AppChosen(widget.got)..addListener(() => setState(() {}));

  @override
  void dispose() {
    _who.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() => (busy = true, error = null));
    try {
      final got = await keeping(AppsApi(widget.auth).setPeople(widget.app.handle, _who.body));
      if (mounted) Navigator.of(context).pop(got);
    } on Object catch (e) {
      if (mounted) setState(() => (busy = false, error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Who can use ${widget.app.name}?',
    action: busy ? 'Saving…' : 'Save',
    onAction: busy ? null : _save,
    wrong: error,
    children: [AppWho(name: widget.app.name, chosen: _who, me: widget.auth.me?.user?.id ?? '', busy: busy)],
  );
}

// --- adding it ---

/// Why it cannot be added here now; nothing when it can.
String _stops(PersonApp a, bool owner) {
  final stands = appStands(a);
  if (stands.isNotEmpty) return '$stands, so it cannot be added now.${a.note.isEmpty ? '' : ' ${a.note}'}';
  if (!a.forBusinesses) return '${a.name} is for people only. Use it on your own side, under You.';
  return owner ? '' : 'Only the owner can add it.';
}

/// Add it to the business: what it will see and means, then who uses it.
class AddShopAppSheet extends StatefulWidget {
  const AddShopAppSheet({super.key, required this.auth, required this.app});
  final Auth auth;
  final PersonApp app;

  @override
  State<AddShopAppSheet> createState() => _AddShopAppSheetState();
}

class _AddShopAppSheetState extends State<AddShopAppSheet> with TkSending {
  late final _api = AppsApi(widget.auth);
  late final bool _owner = appOwner(widget.auth);
  AppChosen? _who;
  bool _choosing = false, _asked = false;

  @override
  void initState() {
    super.initState();
    if (_stops(widget.app, _owner).isEmpty) unawaited(_people());
  }

  @override
  void dispose() {
    _who?.dispose();
    super.dispose();
  }

  Future<void> _people() async {
    if (error != null) setState(() => error = null);
    try {
      final got = await _api.people(widget.app.handle);
      if (mounted) setState(() => _who = AppChosen(got)..addListener(() => setState(() {})));
    } on Object catch (e) {
      if (mounted) setState(() => error = sayFailure(e));
    }
  }

  Future<void> _add() async {
    setState(() => (busy = true, error = null));
    try {
      final got = await keeping(_api.add(widget.app, reminders: true, people: _who!.body));
      AppPicks.changes++;
      if (mounted) Navigator.of(context).pop(got);
    } on Object catch (e) {
      if (mounted) setState(() => (busy = false, error = sayFailure(e)));
    }
  }

  Future<void> _ask() async {
    setState(() => (busy = true, error = null));
    try {
      await keeping(_api.askOwner(widget.app.handle).then((_) => true));
      if (mounted) setState(() => (busy = false, _asked = true));
    } on Object catch (e) {
      if (mounted) setState(() => (busy = false, error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final a = widget.app, n = a.name, who = _who, t = TkTheme.tokens(context);
    if (_choosing && who != null) {
      return TkFormSheet(
        title: 'Who can use $n?',
        action: busy ? 'Adding…' : 'Add for ${who.count == 1 ? '1 person' : '${who.count} people'}',
        onAction: busy ? null : _add,
        second: 'Back',
        secondUnder: true,
        onSecond: busy ? null : () => setState(() => (_choosing = false, error = null)),
        wrong: error,
        children: [AppWho(name: n, chosen: who, me: widget.auth.me?.user?.id ?? '', busy: busy)],
      );
    }
    final shop = appShop(widget.auth, a.knownAs.name);
    final not = _stops(a, _owner);
    final canAsk = !_owner && a.forBusinesses && appStands(a).isEmpty;
    final name = a.asks.contains('name'), phone = a.asks.contains('phone');
    return TkFormSheet(
      title: 'Add $n to $shop?',
      action: canAsk ? (_asked ? 'The owner has been asked' : busy ? 'Asking…' : 'Ask the owner') : error != null && who == null ? 'Try again' : 'Choose who can use it',
      onAction: busy || _asked
          ? null
          : canAsk
          ? _ask
          : not.isNotEmpty
          ? null
          : who != null
          ? () => setState(() => _choosing = true)
          : error != null
          ? _people
          : null,
      second: 'Report this app',
      secondUnder: true,
      onSecond: busy ? null : () => unawaited(reportApp(context, widget.auth, a.handle, n)),
      wrong: error ?? (not.isEmpty ? null : not),
      children: [
        _Whose(
          mark: AppMark(name: n, colour: a.colour, size: 50),
          name: AppName(n, checked: a.checked, style: tkText(size: 16.5, weight: 600, lineHeight: 1.3, color: t.text)),
          lines: [a.company, if (a.about.isNotEmpty) a.about],
        ),
        TkSection(
          title: 'It will see',
          children: [
            TkListRow(
              title: name || phone ? 'Your business’s ${[if (name) 'name', if (phone) 'phone'].join(' and ')}' : 'Nothing of your business’s details',
              titleLines: 2,
              sub: [if (name) shop, if (phone && a.knownAs.phone.isNotEmpty) a.knownAs.phone].join(' · '),
              subLines: 3,
              icon: 'b-store',
              chevron: false,
            ),
            const TkListRow(title: 'Which of your people asked', titleLines: 2, sub: 'Their name only, never their own account', subLines: 2, icon: 'b-person', chevron: false),
          ],
        ),
        TkSection(
          title: 'What it means',
          children: [
            if (a.pays) const TkListRow(title: 'Payments come from the business wallet', titleLines: 2, sub: 'Under your usual rules and approvals', subLines: 2, icon: 'b-wallet', chevron: false),
            const TkListRow(title: 'You choose who can use it', titleLines: 2, sub: 'The account there is the business’s', subLines: 2, icon: 'b-people', chevron: false),
            TkListRow(title: 'What $n never sees', titleLines: 2, sub: 'Your chats, customers and wallet balance', subLines: 2, icon: 'b-eye-off', chevron: false),
            if (a.notReceiving) const TkListRow(title: 'Not receiving payments right now', titleLines: 2, sub: 'Everything else works', icon: 'b-clock', chevron: false),
            if (a.closesOn case final day?) TkListRow(title: 'Closes on ${appDay(day)}', titleLines: 2, sub: 'You can use it until then', icon: 'b-clock', chevron: false),
          ],
        ),
      ],
    );
  }
}

/// Whose app it is: its mark, its name, and quiet lines under it.
class _Whose extends StatelessWidget {
  const _Whose({required this.mark, required this.name, required this.lines});
  final Widget mark, name;
  final List<String> lines;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.fromLTRB(4, 0, 4, 6),
    child: Row(
      children: [
        mark,
        const SizedBox(width: 13),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [name, for (final l in lines) Text(l, style: tkText(size: 14, lineHeight: 1.4, color: TkTheme.tokens(context).muted))],
          ),
        ),
      ],
    ),
  );
}

// --- its link ---

/// An app's link or QR code (/a/gorro) opened in a business's session: for
/// the business, for the person's own side, or for both, which is asked.
Future<void> openAppLink(BuildContext context, Auth auth, String handle, {Prefs? prefs, required ChatsData chats}) async {
  PersonApp? a;
  try {
    a = await AppsApi(auth).find(handle);
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
    return;
  }
  if (!context.mounted) return;
  var inside = a.forBusinesses;
  if (a.forBusinesses && a.forPeople) {
    final got = await showTkOpenSheet<bool>(context, (_) => AppLinkSheet(app: a!, shop: appShop(auth)));
    if (got == null || !context.mounted) return;
    inside = got;
  }
  unawaited(tkPush<void>(context, inside ? _ShopChat(chats: chats, app: handle) : YouTaskiemScreen(auth: auth, prefs: prefs, app: handle)));
}

/// For the business (true), or on You (false).
class AppLinkSheet extends StatelessWidget {
  const AppLinkSheet({super.key, required this.app, required this.shop});
  final PersonApp app;
  final String shop;

  @override
  Widget build(BuildContext context) => TkFormSheet(
    lead: AppMark(name: app.name, colour: app.colour, size: 50),
    title: app.name,
    sub: app.about,
    fit: true,
    action: 'Use it in $shop',
    onAction: () => Navigator.of(context).pop(true),
    second: 'Use it on You',
    secondUnder: true,
    onSecond: () => Navigator.of(context).pop(false),
    children: const [TkSheetWords('Your business can use it, and so can you, on your own side of Taskiem.')],
  );
}

/// The business's Taskiem chat with an app's word from a link.
class _ShopChat extends StatefulWidget {
  const _ShopChat({required this.chats, required this.app});
  final ChatsData chats;
  final String app;

  @override
  State<_ShopChat> createState() => _ShopChatState();
}

class _ShopChatState extends State<_ShopChat> {
  late final _data = TaskiemData(widget.chats);

  @override
  void dispose() {
    _data.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TaskiemScreen(data: _data, app: widget.app);
}
