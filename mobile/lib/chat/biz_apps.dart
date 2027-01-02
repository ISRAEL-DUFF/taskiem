// Business apps on the person's side (docs/spec/business-apps.md): what a
// company hooked to Taskiem, used from the Taskiem chat on You. The app as
// the server says it, its calls (/v1/me/apps…), its mark, the sheet that
// adds one, a command's form, and what "/" and a word finds. In a business
// (§14.6) the same apps are the business's, at /v1/business/apps… (what is
// only there is in biz_app_inside.dart).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/forms.dart' show TkSwitch;
import '../kit/icon.dart';
import '../kit/kit.dart' show TkLink;
import '../kit/mobile.dart';
import '../kit/open_chats.dart' show TkMiddleSheet;
import '../kit/open_money.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'biz_app_card.dart' show AppCardData;
import 'biz_app_inside.dart';
import 'biz_app_repeat.dart' show AppAgreement;
import 'discover.dart' show discoverReportReasons;
import 'groups.dart' show pickOneOf;
import 'made_tools.dart' show FormValues, SchemaField, SchemaForm, schemaFields;
import 'my_chat.dart' show sayFailure;
import 'people.dart' show PeopleReportFields;
import 'tags.dart';
import 'words.dart' show calendarDayLabel;

String _s(Object? v) => v is String ? v : '';
List<Map<String, dynamic>> _maps(Object? v) => [for (final x in v is List ? v : const []) if (x is Map) x.cast<String, dynamic>()];
List<String> _words(Object? v) => [for (final x in v is List ? v : const []) if (x is String) x];
DateTime? _at(Object? v) => v is String ? DateTime.tryParse(v) : null;

/// How to reach the company itself.
typedef AppHelp = ({String phone, String email, String hours});
AppHelp appHelpOf(Object? v) => v is Map ? (phone: _s(v['phone']), email: _s(v['email']), hours: _s(v['hours'])) : (phone: '', email: '', hours: '');

/// One thing an app does.
typedef AppCommand = ({String name, String title, String about});

/// An app as one person has it (api/person_apps.go appOut).
class PersonApp {
  PersonApp.fromJson(Map<String, dynamic> j)
    : handle = _s(j['handle']),
      name = _s(j['name']),
      about = _s(j['about']),
      colour = _s(j['colour']),
      company = _s(j['company']),
      checked = j['checked_at'] != null,
      status = _s(j['status']),
      note = _s(j['note']),
      commands = [for (final c in _maps(j['commands'])) (name: _s(c['name']), title: _s(c['title']), about: _s(c['about']))],
      asks = _words(j['asks']),
      sees = _words(j['sees']),
      added = j['added'] == true,
      reminders = j['reminders'] == true,
      offers = j['offers'] == true,
      addedAt = _at(j['added_at']),
      accounts = j['accounts'] == true,
      linkedAt = _at(j['linked_at']),
      pays = j['pays'] == true,
      closesOn = DateTime.tryParse(_s(j['closes_on'])),
      slow = j['slow'] == true,
      waits = j['waits'] is int ? j['waits'] as int : 0,
      dayLimitKobo = j['day_limit_kobo'] is int ? j['day_limit_kobo'] as int : 0,
      help = appHelpOf(j['help']),
      who = _words(j['for']),
      barred = j['barred'] == true,
      ownWord = j['own_word'] == true,
      knownAs = j['known_as'] is Map ? (name: _s((j['known_as'] as Map)['name']), phone: _s((j['known_as'] as Map)['phone'])) : (name: '', phone: '');

  final String handle, name, about, colour;

  /// The registered name Taskiem checked.
  final String company;
  final bool checked;

  /// live, paused, closed or stopped (by Taskiem, why in [note]).
  final String status, note;
  final List<AppCommand> commands;

  /// What it asks to see of the person, and what they agreed to.
  final List<String> asks, sees;
  final bool added;

  /// It may write to them (false is muted), and with offers too.
  final bool reminders, offers;
  final DateTime? addedAt;

  /// One may have an account there already, and bring it; when they did.
  final bool accounts;
  final DateTime? linkedAt;

  /// The last day it answers, once its company said so.
  final DateTime? closesOn;

  /// Its system confirms no payment for anyone now; they can still pay.
  final bool slow;

  /// It takes payments, and the most this person lets it be paid in a day.
  final bool pays;
  final int dayLimitKobo;

  /// How many things wait for them there: a question, a PIN, a yes, a
  /// payment.
  final int waits;
  final AppHelp help;

  /// Who may add it: people, businesses; not said, people.
  final List<String> who;
  bool get forPeople => who.isEmpty || who.contains('people');
  bool get forBusinesses => who.isEmpty || who.contains('businesses');

  /// In a business: the owner has not chosen them to use it.
  final bool barred;

  /// In a business: a tool or page of its own has this name, and "/name"
  /// opens that.
  final bool ownWord;

  /// What the company is told the business is called, before it is added.
  final ({String name, String phone}) knownAs;
}

/// What an app sees, in words: "Your name and phone number".
String appSeesWords(List<String> sees) {
  const names = {'name': 'name', 'phone': 'phone number', 'email': 'email', 'wallet_account': 'wallet’s account number'};
  final w = [for (final k in names.keys) if (sees.contains(k)) names[k]!];
  if (w.isEmpty) return 'None of your details';
  return 'Your ${w.length == 1 ? w.first : '${w.sublist(0, w.length - 1).join(', ')} and ${w.last}'}';
}

/// What an app is now, when it is not simply live.
String appDay(DateTime day) => calendarDayLabel(day).split(' ').skip(1).take(2).join(' ');

String appStands(PersonApp a) => switch (a.status) { 'paused' => 'Paused by ${a.name}', 'closed' => 'Closed by ${a.name}', 'stopped' => 'Paused by Taskiem', _ => '' };

/// That something waits for the person there, in place of what it does.
String appWaits(PersonApp a) => a.waits < 1 ? '' : a.waits == 1 ? 'Waits for you' : '${a.waits} wait for you';

/// Something asked of an app before (GET …/sent); in a business, who asked,
/// what was paid (0 for nothing) and who approved it.
typedef AppSent = ({String by, int amountKobo, String approvedBy, String title, String state, String trouble, DateTime? at, List<(String, String)> values});

/// One to choose from a company's own list.
typedef AppChoice = ({String value, String label, String sub, String note});

/// The account number made for one payment an app asked for.
typedef AppPayAccount = ({String number, String bank, String name});

/// A person's apps on the server, or a business's in its own session.
class AppsApi {
  AppsApi(this.auth);
  final Auth auth;

  /// Where they are read and asked.
  late final String _base = appsInside(auth) ? '/v1/business' : '/v1/me';
  String _of(String handle) => '$_base/apps/${Uri.encodeComponent(handle)}';
  String photo(String token) => '$_base/app-photos/${Uri.encodeComponent(token)}';

  // In a business alone (biz_app_inside.dart).
  Future<AppStaff> people(String handle) async => AppStaff(await _send('GET', '${_of(handle)}/people'));
  Future<AppStaff> setPeople(String handle, List<Map<String, dynamic>> people) async => AppStaff(await _send('PUT', '${_of(handle)}/people', body: {'people': people}));

  /// One whose word opens something of the business's own: what it does.
  Future<List<TaskiemMessage>> open(String handle) async => _said(await _send('POST', '${_of(handle)}/open'));

  /// Asks the owners: to add or let them use [handle], to pay, or to agree.
  Future<void> askOwner(String handle) => _send('POST', '${_of(handle)}/ask-owner');
  Future<void> askOwnerToPay(String payment) => _send('POST', '$_base/app-payments/${Uri.encodeComponent(payment)}/ask-owner');
  Future<void> askOwnerToAgree(String id) => _send('POST', _agreed(id, '/ask-owner'));

  Future<Map<String, dynamic>> _send(String method, String path, {Object? body, Map<String, String>? query}) async =>
      ((await auth.transport.send(method, path, body: body, query: query)) as Map?)?.cast<String, dynamic>() ?? const {};

  /// The longer answer of request [id], read once.
  Future<AppCardData> openFull(String id) async => AppCardData(((await _send('POST', '$_base/app-requests/${Uri.encodeComponent(id)}/open'))['card']! as Map).cast<String, dynamic>());

  static List<TaskiemMessage> _said(Map<String, dynamic> j) => [for (final m in _maps(j['messages'])) TaskiemMessage.fromJson(m)];

  Future<List<PersonApp>> list() async => [for (final a in _maps((await _send('GET', '$_base/apps'))['apps'])) PersonApp.fromJson(a)];

  static PersonApp _app(Map<String, dynamic> j) => PersonApp.fromJson((j['app']! as Map).cast<String, dynamic>());

  /// One by its whole handle, added or not; an [ApiError] 404 when there is none.
  Future<PersonApp> find(String handle) async => _app(await _send('GET', '$_base/apps/find', query: {'handle': handle}));
  Future<PersonApp> get(String handle) async => _app(await _send('GET', _of(handle)));

  /// Added, with what they agreed it sees; its home card comes back.
  Future<List<TaskiemMessage>> add(PersonApp a, {required bool reminders, List<Map<String, dynamic>>? people}) async =>
      _said(await _send('POST', '$_base/apps', body: {'handle': a.handle, 'sees': a.asks, 'reminders': reminders, 'people': ?people}));
  Future<PersonApp> setReminders(String handle, bool on) async => _app(await _send('PATCH', _of(handle), body: {'reminders': on}));
  Future<PersonApp> setDayLimit(String handle, int kobo) async => _app(await _send('PATCH', _of(handle), body: {'day_limit_kobo': kobo}));

  /// An account number made for one payment it asked for.
  Future<AppPayAccount> payByBank(String payment) async {
    final j = await _send('POST', '$_base/app-payments/${Uri.encodeComponent(payment)}/transfer');
    return (number: _s(j['account_number']), bank: _s(j['bank_name']), name: _s(j['account_name']));
  }

  // Repeated payments (biz_app_repeat.dart).
  Future<List<AppAgreement>> agreements() async => [for (final a in _maps((await _send('GET', '$_base/app-agreements'))['agreements'])) AppAgreement(a)];
  static AppAgreement _agreement(Map<String, dynamic> j) => AppAgreement((j['agreement']! as Map).cast<String, dynamic>());
  String _agreed(String id, [String what = '']) => '$_base/app-agreements/${Uri.encodeComponent(id)}$what';
  Future<AppAgreement> agreement(String id) async => _agreement(await _send('GET', _agreed(id)));
  Future<AppAgreement> agree(String id, Map<String, dynamic> proof) async => _agreement(await _send('POST', _agreed(id, '/agree'), body: proof));
  Future<AppAgreement> dontAgree(String id) async => _agreement(await _send('POST', _agreed(id, '/decline')));
  Future<AppAgreement> stopAgreement(String id) async => _agreement(await _send('POST', _agreed(id, '/stop')));
  Future<AppAgreement> newPrice(String id, int kobo, {required bool agree, Map<String, dynamic> proof = const {}}) async =>
      _agreement(await _send('POST', _agreed(id, '/price'), body: {'agree': agree, 'amount_kobo': kobo, ...proof}));

  /// One payment of it not taken, or put back.
  Future<AppAgreement> skip(String payment, bool on) async => _agreement(await _send('POST', '$_base/app-agreement-payments/${Uri.encodeComponent(payment)}/${on ? 'skip' : 'unskip'}'));

  Future<PersonApp> setOffers(String handle, bool on) async => _app(await _send('PATCH', _of(handle), body: {'offers': on}));

  /// What it may see of them from now: some of what it asks for.
  Future<PersonApp> setSees(String handle, List<String> sees) async => _app(await _send('PATCH', _of(handle), body: {'sees': sees}));
  Future<void> remove(String handle) => _send('DELETE', _of(handle));

  Future<({List<AppSent> sent, List<(String, String)> person})> sent(String handle) async {
    final j = await _send('GET', '${_of(handle)}/sent');
    final c = (j['customer'] as Map?)?.cast<String, dynamic>() ?? const {};
    return (
      person: [
        for (final (k, label) in const [('name', 'Your name'), ('phone', 'Your phone number'), ('email', 'Your email'), ('wallet_account', 'Your wallet’s account number'), ('account', 'Your account there'), ('id', 'The number it knows you by')])
          if (switch (c[k]) {
                final String s => s,
                // The account: its number, bank and the name on it.
                final Map<dynamic, dynamic> m => [for (final x in const ['number', 'bank', 'name']) _s(m[x])].where((x) => x.isNotEmpty).join(', '),
                _ => '',
              }
              case final said when said.isNotEmpty)
            (label, said),
      ],
      sent: [
        for (final x in _maps(j['sent']))
          (by: _s(x['by']), amountKobo: x['amount_kobo'] is int ? x['amount_kobo'] as int : 0, approvedBy: _s(x['approved_by']), title: _s(x['title']), state: _s(x['state']), trouble: _s(x['trouble']), at: _at(x['at']), values: [for (final p in _maps(x['values'])) (_s(p['label']), _s(p['value']))]),
      ],
    );
  }

  /// A command asked with what was filled in: what it answered, as messages.
  /// [form]: filled in on a sheet still open, where what does not fit is said.
  Future<List<TaskiemMessage>> ask(String handle, String command, Map<String, dynamic> input, {bool form = false, Map<String, String> labels = const {}}) async =>
      _said(await _send('POST', '${_of(handle)}/commands/${Uri.encodeComponent(command)}', body: {'input': input, if (form) 'form': true, if (labels.isNotEmpty) 'labels': labels}));

  /// What a field may be chosen from, asked of the company's own system.
  Future<({List<AppChoice> choices, String empty})> choices(String handle, String command, String field, Map<String, dynamic> input) async {
    final j = await _send('POST', '${_of(handle)}/commands/${Uri.encodeComponent(command)}/choices/${Uri.encodeComponent(field)}', body: {'input': input});
    return (choices: [for (final x in _maps(j['choices'])) (value: _s(x['value']), label: _s(x['label']), sub: _s(x['sub']), note: _s(x['note']))], empty: _s(j['empty']));
  }

  /// A button of an app's card in a chat between people pressed: what it
  /// answered in the Taskiem chat, or the app to add first.
  Future<PersonApp?> pressShare({String? chat, String? group, required String message, required int button}) async {
    final j = await _send('POST', '/v1/me/app-shares', body: {'chat': ?chat, 'group': ?group, 'message': message, 'button': button});
    return j['add'] is Map ? PersonApp.fromJson((j['add'] as Map).cast<String, dynamic>()) : null;
  }

  /// Yes; or asked again, for one nobody knows the end of.
  Future<List<TaskiemMessage>> confirm(String request) async => _said(await _send('POST', '$_base/app-requests/${Uri.encodeComponent(request)}/confirm'));
  Future<void> cancel(String request) => _send('POST', '$_base/app-requests/${Uri.encodeComponent(request)}/cancel');

  String _request(String id, String what) => '$_base/app-requests/${Uri.encodeComponent(id)}/$what';

  /// The one more thing it asked; its own PIN, locked; the code it sent.
  Future<List<TaskiemMessage>> answer(String request, Object? value) async => _said(await _send('POST', _request(request, 'answer'), body: {'value': value}));
  Future<List<TaskiemMessage>> pin(String request, String locked) async => _said(await _send('POST', _request(request, 'pin'), body: {'pin': locked}));
  Future<List<TaskiemMessage>> code(String request, String code) async => _said(await _send('POST', _request(request, 'code'), body: {'code': code}));

  /// Yes or no to a message of the company's that asks.
  Future<List<TaskiemMessage>> say(String request, bool yes) async => _said(await _send('POST', _request(request, 'say'), body: {'yes': yes}));

  /// Has the company find the account they have there and send its code;
  /// [request]: what is asked again once it is here.
  Future<List<TaskiemMessage>> bring(String handle, [String request = '']) async => _said(await _send('POST', '${_of(handle)}/link', body: {if (request.isNotEmpty) 'request': request}));
  Future<List<TaskiemMessage>> press(String token) async => _said(await _send('POST', '$_base/app-buttons/${Uri.encodeComponent(token)}'));
  Future<String> report(String handle, String reason, String note) async => _s((await _send('POST', '${_of(handle)}/report', body: {'reason': reason, if (note.isNotEmpty) 'note': note}))['words']);
}

/// An app's mark: the colour its company chose, its first letter in white.
class AppMark extends StatelessWidget {
  const AppMark({super.key, required this.name, required this.colour, this.size = 42});
  final String name, colour;
  final double size;

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    child: Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(shape: BoxShape.circle, color: tkAppGround(colour, dark: TkTheme.of(context).mode == TkMode.dark)),
      child: Text(
        name.isEmpty ? '' : String.fromCharCode(name.runes.first).toUpperCase(),
        textScaler: TextScaler.noScaling,
        style: tkText(size: size * 0.46, weight: 700, lineHeight: 1, color: const Color(0xFFFFFFFF)),
      ),
    ),
  );
}

/// An app's name with the small shield of a company Taskiem checked.
class AppName extends StatelessWidget {
  const AppName(this.name, {super.key, required this.style, this.checked = true});
  final String name;
  final TextStyle style;
  final bool checked;

  @override
  Widget build(BuildContext context) => Text.rich(
    TextSpan(
      text: name,
      children: [
        if (checked)
          WidgetSpan(
            alignment: PlaceholderAlignment.middle,
            child: Padding(
              padding: const EdgeInsets.only(left: 5),
              child: TkIcon('b-shield', size: (style.fontSize ?? 15) * 0.95, stroke: 2.1, tint: true, color: TkPaperLook.of(context).good),
            ),
          ),
      ],
    ),
    semanticsLabel: checked ? '$name, checked by Taskiem' : name,
    style: style,
  );
}

/// The sheet that adds [app]: who runs it, what it sees and never sees. What
/// it answered (its home card, in the chat) once added; null when it was put
/// away.
Future<List<TaskiemMessage>?> addApp(BuildContext context, Auth auth, PersonApp app) => showTkOpenSheet<List<TaskiemMessage>>(context, (_) => appsInside(auth) ? AddShopAppSheet(auth: auth, app: app) : AddAppSheet(auth: auth, app: app));

class AddAppSheet extends StatefulWidget {
  const AddAppSheet({super.key, required this.auth, required this.app});
  final Auth auth;
  final PersonApp app;

  @override
  State<AddAppSheet> createState() => _AddAppSheetState();
}

class _AddAppSheetState extends State<AddAppSheet> with TkSending {
  bool _reminders = true;

  Future<void> _add() async {
    setState(() => (busy = true, error = null));
    try {
      final got = await keeping(AppsApi(widget.auth).add(widget.app, reminders: _reminders));
      AppPicks.changes++;
      if (mounted) Navigator.of(context).pop(got);
    } on Object catch (e) {
      if (mounted) setState(() => (busy = false, error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final a = widget.app, n = a.name;
    // Paused, closed or stopped: said, and not offered.
    final stands = appStands(a);
    return TkFormSheet(
      lead: AppMark(name: n, colour: a.colour, size: 50),
      title: 'Add $n',
      sub: a.about,
      action: busy ? 'Adding…' : 'Add $n',
      onAction: busy || stands.isNotEmpty ? null : _add,
      second: 'Report this app',
      secondUnder: true,
      onSecond: busy ? null : () => unawaited(reportApp(context, widget.auth, a.handle, n)),
      wrong: error ?? (stands.isEmpty ? null : '$stands, so it cannot be added now.${a.note.isEmpty ? '' : ' ${a.note}'}'),
      children: [
        TkSection(
          children: [
            TkListRow(title: a.checked ? 'Checked by Taskiem' : 'Who runs it', sub: a.company, subLines: 3, icon: 'b-shield', chevron: false),
            TkListRow(title: 'What $n will see', sub: appSeesWords(a.asks), subLines: 3, icon: 'b-person', chevron: false),
          ],
        ),
        TkSection(
          title: 'What $n never sees',
          children: const [TkListRow(title: 'Your chats, contacts and wallet balance', titleLines: 3, sub: 'Or anything you do with anyone else', subLines: 2, icon: 'b-eye-off', chevron: false)],
        ),
        TkSection(
          title: 'Good to know',
          children: [
            if (a.slow) const TkListRow(title: 'Slow to confirm payments right now', titleLines: 2, sub: 'You can still pay in it', icon: 'b-clock', chevron: false),
            if (a.closesOn case final day?) TkListRow(title: 'Closes on ${appDay(day)}', titleLines: 2, sub: 'You can use it until then', icon: 'b-clock', chevron: false),
            TkListRow(title: '$n runs this, not Taskiem', titleLines: 2, sub: 'What you have there is with $n', subLines: 2, icon: 'b-store', chevron: false),
            TkListRow(
              title: 'Messages from $n',
              titleLines: 2,
              sub: 'Reminders and news of what you have there, never offers unless you ask for them',
              subLines: 3,
              icon: 'b-bell',
              chevron: false,
              merge: false,
              trailing: TkSwitch(label: 'Messages from $n', on: _reminders, onChanged: busy ? null : (on) => setState(() => _reminders = on)),
            ),
          ],
        ),
      ],
    );
  }
}

/// Report an app to Taskiem's people: why, and a note.
Future<void> reportApp(BuildContext context, Auth auth, String handle, String name) => showTkOpenSheet<void>(context, (_) => AppReportSheet(auth: auth, handle: handle, name: name));

class AppReportSheet extends StatefulWidget {
  const AppReportSheet({super.key, required this.auth, required this.handle, required this.name});
  final Auth auth;
  final String handle, name;

  @override
  State<AppReportSheet> createState() => _AppReportSheetState();
}

class _AppReportSheetState extends State<AppReportSheet> with TkSending {
  final _note = TextEditingController();
  String? _reason, _done;

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final r = _reason;
    if (r == null) return setState(() => error = 'Choose why you are reporting it.');
    setState(() => (busy = true, error = null));
    try {
      final said = await keeping(AppsApi(widget.auth).report(widget.handle, r, _note.text.trim()));
      if (mounted) setState(() => _done = said);
    } on Object catch (e) {
      if (mounted) setState(() => (busy = false, error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_done case final said?) {
      return TkMiddleSheet(
        icon: 'b-check',
        title: 'Report sent',
        line: said,
        footer: TkCta(label: 'Done', waits: false, onTap: () => Navigator.of(context).maybePop()),
      );
    }
    return TkFormSheet(
      title: 'Report ${widget.name}',
      crumb: 'Taskiem’s people look at every report',
      fit: true,
      action: busy ? 'Sending…' : 'Send report',
      danger: true,
      onAction: busy ? null : _send,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      wrong: error,
      children: [PeopleReportFields(reasons: discoverReportReasons, max: 500, reason: _reason, onReason: (k) => setState(() => (_reason = k, error = null)), note: _note)],
    );
  }
}

/// A command's form, as the company wrote it, drawn by Taskiem; what was
/// answered once it is sent.
class AppFormSheet extends StatefulWidget {
  const AppFormSheet({super.key, required this.auth, required this.handle, required this.name, required this.colour, required this.command, required this.title, required this.form, this.values = const {}, this.note = ''});
  final Auth auth;

  /// What did not fit in what was heard, field by field.
  final String note;
  final String handle, name, colour, command, title;
  final Map<String, dynamic> form, values;

  @override
  State<AppFormSheet> createState() => _AppFormSheetState();
}

class _AppFormSheetState extends State<AppFormSheet> with TkSending {
  late final _values = FormValues(schemaFields(widget.form), widget.values, answers: true);

  @override
  void initState() {
    super.initState();
    for (final b in _values.boxes.values) {
      b.addListener(_changed);
    }
    _was = _values.input();
  }

  /// The words of what was chosen from the company's own lists.
  final _labels = <String, String>{};
  Map<String, dynamic> _was = const {};

  static List<String> _after(SchemaField f) => [for (final x in f.prop['choices_after'] is List ? f.prop['choices_after'] as List : const []) if (x is String) x];

  /// A list that depends on what changed is chosen from again.
  void _changed() {
    var now = _values.input();
    // One that depends on another list goes with it.
    for (var i = 0; i < _values.fields.length; i++) {
      final gone = [for (final f in _values.fields) if (f.kind == 'live' && _values.picked[f.name] != null && _after(f).any((k) => now[k] != _was[k])) f.name];
      if (gone.isEmpty) break;
      for (final k in gone) {
        _values.picked[k] = null;
      }
      now = _values.input();
    }
    setState(() => _was = now);
  }

  /// What must be filled in before [f]'s list can be read; null when all is.
  String? _firstBefore(SchemaField f) {
    final now = _values.input();
    for (final k in _after(f)) {
      if (now[k] == null) return _values.fields.where((x) => x.name == k).firstOrNull?.label ?? k;
    }
    return null;
  }

  /// What was wrong with what was heard, until it is put right.
  String? get _note => widget.note.isEmpty || _values.ready || _values.fields.any((f) => _values.problem(f) != null) ? null : widget.note;

  @override
  void dispose() {
    _values.dispose();
    super.dispose();
  }

  Future<void> _go() async {
    setState(() => (busy = true, error = null));
    try {
      final got = await keeping(AppsApi(widget.auth).ask(widget.handle, widget.command, _values.input(), form: true, labels: {for (final e in _labels.entries) if (_values.picked[e.key] != null) e.key: e.value}));
      if (mounted) Navigator.of(context).pop(got);
    } on Object catch (e) {
      if (mounted) setState(() => (busy = false, error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    lead: AppMark(name: widget.name, colour: widget.colour, size: 46),
    title: widget.title,
    sub: widget.name,
    fit: true,
    action: busy ? 'Asking ${widget.name}…' : 'Go on',
    onAction: busy || !_values.ready ? null : _go,
    wrong: error ?? _note,
    children: [
      Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: SchemaForm(
          values: _values,
          onChanged: _changed,
          busy: busy,
          live: (f) => AppLiveField(
            key: ValueKey(f.name),
            auth: widget.auth,
            handle: widget.handle,
            name: widget.name,
            command: widget.command,
            field: f,
            input: _values.input(),
            first: _firstBefore(f),
            on: _values.picked[f.name] as String?,
            shown: _labels[f.name],
            onPick: (c) {
              _values.picked[f.name] = c?.value;
              _labels[f.name] = c?.label ?? '';
              _changed();
            },
          ),
        ),
      ),
    ],
  );
}

/// A field chosen from a list only the company knows: read from its system
/// as the form opens, and again when what it depends on changes.
class AppLiveField extends StatefulWidget {
  const AppLiveField({super.key, required this.auth, required this.handle, required this.name, required this.command, required this.field, required this.input, required this.first, required this.on, required this.shown, required this.onPick});
  final Auth auth;
  final String handle, name, command;
  final SchemaField field;
  final Map<String, dynamic> input;

  /// What to fill in before it.
  final String? first;
  final String? on, shown;
  final void Function(AppChoice? c) onPick;

  @override
  State<AppLiveField> createState() => _AppLiveFieldState();
}

class _AppLiveFieldState extends State<AppLiveField> {
  ({List<AppChoice> choices, String empty})? _got;
  String? _wrong;
  int _turn = 0;
  Timer? _soon;
  String _asked = '';

  String get _asks => [for (final k in _AppFormSheetState._after(widget.field)) '${widget.input[k]}'].join('\n');

  @override
  void initState() {
    super.initState();
    _asked = _asks;
    if (widget.first == null) unawaited(_read());
  }

  @override
  void didUpdateWidget(AppLiveField old) {
    super.didUpdateWidget(old);
    if (_asks == _asked) return;
    _asked = _asks;
    _turn++;
    _soon?.cancel();
    _got = null;
    _wrong = null;
    // What they type is let settle first.
    if (widget.first == null) _soon = Timer(const Duration(milliseconds: 400), () => unawaited(_read()));
  }

  @override
  void dispose() {
    _soon?.cancel();
    super.dispose();
  }

  Future<void> _read() async {
    final mine = ++_turn;
    if (_wrong != null) setState(() => _wrong = null);
    try {
      final got = await AppsApi(widget.auth).choices(widget.handle, widget.command, widget.field.name, widget.input);
      if (mounted && mine == _turn) setState(() => _got = got);
    } on Object catch (e) {
      if (mounted && mine == _turn) setState(() => _wrong = sayFailure(e));
    }
  }

  Future<void> _pick() async {
    final all = _got!.choices;
    final f = widget.field;
    final got = await pickOneOf(
      context,
      title: f.label,
      value: widget.on,
      subLines: 2,
      searchHint: all.length > 8 ? 'Search' : null,
      choices: [
        for (final c in all) (c.value, c.label, [c.sub, c.note].where((x) => x.isNotEmpty).join(' · ')),
        if (!f.required && widget.on != null) ('', 'None', ''),
      ],
    );
    if (got == null || !mounted) return;
    widget.onPick(all.where((c) => c.value == got).firstOrNull);
  }

  @override
  Widget build(BuildContext context) {
    final f = widget.field;
    final got = _got;
    Widget says(String words) => Padding(
      padding: const EdgeInsets.symmetric(vertical: 12),
      child: Semantics(liveRegion: true, child: Text(words, style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).muted))),
    );
    return TkKitField(
      label: f.required ? f.label : '${f.label} (optional)',
      hint: f.hint,
      field: false,
      child: widget.first != null
          ? says('Fill in “${widget.first}” first.')
          : _wrong != null
          ? Row(
              children: [
                Expanded(child: says(_wrong!)),
                TkLink(label: 'Try again', bold: true, onTap: () => unawaited(_read())),
              ],
            )
          : got == null
          ? says('Asking ${widget.name}…')
          : got.choices.isEmpty
          ? says(got.empty)
          : TkPickBox(label: f.label, shown: widget.on == null ? 'Choose…' : widget.shown ?? 'Chosen', empty: widget.on == null, onTap: () => unawaited(_pick())),
    );
  }
}

/// What a command, or a button of a home card, is drawn with: read from its
/// words, a speech bubble when none of them is known (as the website's
/// appIcon, web/src/lib/appicon.ts).
String appIcon(String words) {
  final w = words.toLowerCase();
  for (final (match, icon) in const [
    ('balance|wallet|account', 'b-wallet'), ('withdraw|take out|cash out', 'b-money-out'), ('repay|pay|top up', 'b-card'), ('save|saving|deposit|add money', 'b-money-in'), ('loan|borrow|credit', 'b-cash'),
    ('ajo|esusu|cluster|group|team|member', 'b-group'), ('cancel', 'b-x-ring'), ('where|near|branch', 'b-pin'), ('ride|bike|dispatch', 'b-bike'), ('parcel|waybill|track|deliver', 'b-box'),
    ('book|visit|appointment|class|time', 'b-calendar'), ('statement|receipt|history|bill', 'b-receipt'), ('result|school|lesson', 'b-school'), (r'fees?\b', 'b-fees'), (r'cards?\b|plans?\b', 'b-plan'), ('help|talk|complain', 'b-talk'),
  ]) {
    if (RegExp('\\b(?:$match)').hasMatch(w)) return icon;
  }
  return 'b-chat';
}

/// What "/" and a word finds among the apps: those the person added, by
/// their handle or name, and one they have not by its whole handle only.
class AppPicks {
  AppPicks({required this.auth, required this.onChange});
  final Auth auth;
  final VoidCallback onChange;

  /// Added or removed somewhere: the list is read again.
  static int changes = 0;

  List<PersonApp> _mine = const [];
  int? _read;
  bool _reading = false;
  final _found = <String, PersonApp?>{};
  Timer? _soon;
  bool _gone = false;

  void dispose() {
    _gone = true;
    _soon?.cancel();
  }

  /// Those the person added, once read.
  List<PersonApp> get mine => _mine;

  /// Reads them, unless nothing changed since.
  Future<void> load() => _load();

  Future<void> _load() async {
    if (_reading || _read == changes) return;
    _reading = true;
    final at = changes;
    try {
      final got = await AppsApi(auth).list();
      _mine = got;
      _read = at;
      _found.clear();
      if (!_gone) onChange();
    } on Object {
      // None offered: "/name" sent still finds it.
    } finally {
      _reading = false;
    }
  }

  /// What is typed so far, "/gor" or "/gorro sa".
  void typed(String text) {
    final m = RegExp(r'^/([a-z][a-z0-9-]*)( \S*)?$', caseSensitive: false).firstMatch(text);
    _soon?.cancel();
    if (m == null) return;
    unawaited(_load());
    final h = m[1]!.toLowerCase();
    if (h.length < 3 || _found.containsKey(h) || _mine.any((a) => a.handle == h)) return;
    _soon = Timer(const Duration(milliseconds: 250), () async {
      try {
        _found[h] = await AppsApi(auth).find(h);
      } on ApiError catch (e) {
        if (e.status == 404) _found[h] = null;
        return;
      } on Object {
        return;
      }
      if (!_gone) onChange();
    });
  }

  /// "/gorro " and the start of a command, for an app that was added.
  ({PersonApp app, String rest})? inside(String text) {
    final m = RegExp(r'^/([a-z][a-z0-9-]*) (\S*)$', caseSensitive: false).firstMatch(text);
    // Its own tool or page by that name comes first: the app opens from the list.
    final app = m == null ? null : _mine.where((a) => a.handle == m[1]!.toLowerCase() && !a.ownWord && !a.barred).firstOrNull;
    return app == null ? null : (app: app, rest: m![2]!.toLowerCase());
  }

  /// The apps for a word after "/".
  List<TagSuggestion> named(String word) {
    final q = word.toLowerCase();
    final got = [
      for (final a in _mine)
        if (a.handle.startsWith(q) || a.name.toLowerCase().startsWith(q)) a,
      if (_found[q] case final f? when !_mine.any((a) => a.handle == f.handle)) f,
    ];
    return [for (final a in got.take(5)) TagSuggestion(kind: 'app', id: a.handle, name: a.name, colour: a.colour, sub: '${a.ownWord ? a.company : a.about}${a.barred ? ' · Ask the owner' : a.added ? '' : ' · Not added yet'}', words: '/${a.handle}')];
  }

  PersonApp? of(String handle) => _mine.where((a) => a.handle == handle).firstOrNull ?? _found[handle];

  /// What an app does, said in the chat as its words.
  static List<TagGroup> commands(PersonApp a, String rest) {
    final all = [
      if (rest.isEmpty) TagSuggestion(kind: 'app-home', id: a.handle, name: 'Your ${a.name}', colour: a.colour, sub: 'Open it', words: '/${a.handle}'),
      for (final c in a.commands)
        if (c.name.startsWith(rest) || c.title.toLowerCase().startsWith(rest)) TagSuggestion(kind: 'app-command', id: '${a.handle} ${c.name}', name: c.title, sub: c.about, words: '/${a.handle} ${c.name}'),
    ];
    // The one typed in full comes first.
    final whole = all.indexWhere((x) => x.id == '${a.handle} $rest');
    if (whole > 0) all.insert(0, all.removeAt(whole));
    return [if (all.isNotEmpty) (label: a.name, items: all)];
  }
}
