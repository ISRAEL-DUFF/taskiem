// Start something (docs/spec/taskiem-for-everyone.md §18.1): a business,
// with its name and what it does, or a workflows workspace, with an
// optional name. POST /v1/me/start makes it, its owner this person, and
// moves this phone's session into it, so the app opens on it.

import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../kit/mobile.dart';
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show TkQuiet, TkWrong;
import '../kit/open_pay.dart' show TkTaskRing;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField, TkCta;
import 'sign_up.dart' show signupKinds;

class StartSomethingScreen extends StatefulWidget {
  const StartSomethingScreen({super.key, required this.auth, this.kind});
  final Auth auth;

  /// Chosen already (a test, a picture): `business` or `workflows`.
  final String? kind;

  @override
  State<StartSomethingScreen> createState() => _StartSomethingScreenState();
}

class _StartSomethingScreenState extends State<StartSomethingScreen> {
  late String? _kind = widget.kind;
  String? _does;
  final _name = TextEditingController();
  bool _busy = false;
  String? _error;

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  Future<void> _start() async {
    final kind = _kind;
    if (kind == null || _busy) return;
    final name = _name.text.trim();
    if (kind == 'business' && name.isEmpty) return setState(() => _error = 'Give your business a name.');
    if (kind == 'business' && _does == null) return setState(() => _error = 'Choose what your business does.');
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await widget.auth.startSomething(kind: kind, name: name, kinds: kind == 'business' ? [_does!] : null);
      // The session is now the new one's: the app opens on it.
      return;
    } on ApiError catch (e) {
      _error = e.message;
    } on Offline {
      _error = 'You’re offline. Try again when you’re back online.';
    } on Object {
      _error = 'Something went wrong. Try again.';
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final person = widget.auth.me?.user?.name?.trim();
    Widget choice(String id, String title, String line, String icon) => TkListRow(
          title: title,
          sub: line,
          icon: icon,
          subLines: 3,
          chevron: false,
          semanticsLabel: '$title${_kind == id ? ', chosen' : ''}',
          trailing: TkTaskRing(done: _kind == id),
          onTap: () => setState(() {
            _kind = id;
            _error = null;
          }),
        );
    return TkPageScreen(
      title: 'Start something',
      backLabel: 'Back to You',
      children: [
        TkSection(
          title: 'What do you want to start?',
          inset: 56,
          children: [
            choice('business', 'A business', 'Sell, take orders and bookings, send invoices, with your staff.', 'b-store'),
            choice('workflows', 'Workflows', 'Forms, reminders, approvals, apps', 'b-flow'),
          ],
        ),
        if (_kind == 'business') ...[
          TkFormGroup(children: [TkKitField(key: const ValueKey('business-name'), label: 'Business name', child: TkTextBox(controller: _name, max: 80))]),
          TkSection(
            title: 'What does your business do?',
            inset: 56,
            children: [
              for (final k in signupKinds.where((k) => k.id != 'workflows'))
                TkListRow(
                  title: k.short,
                  icon: k.icon,
                  chevron: false,
                  semanticsLabel: '${k.label}${_does == k.id ? ', chosen' : ''}',
                  trailing: TkTaskRing(done: _does == k.id),
                  onTap: () => setState(() => (_does = k.id, _error = null)),
                ),
            ],
          ),
          const TkQuiet('This sets up what you see first. Workflows, forms and chat are always there, and you can change it any time.'),
        ],
        if (_kind == 'workflows')
          TkFormGroup(
            children: [
              TkKitField(
                key: const ValueKey('workflows-name'),
                label: 'Name (you can leave it empty)',
                hint: 'Left empty, it\'s called “${person == null || person.isEmpty ? 'My workflows' : '$person\'s workflows'}”. The name can\'t be changed later.',
                child: TkTextBox(controller: _name, max: 80),
              ),
            ],
          ),
        if (_error != null) TkWrong(_error!),
        if (_kind != null) TkCta(label: _busy ? 'Starting…' : (_kind == 'business' ? 'Start the business' : 'Start workflows'), onTap: _busy ? null : _start),
      ],
    );
  }
}
