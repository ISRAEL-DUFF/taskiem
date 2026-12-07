// Money › Settings › Money that is not for an invoice (docs/spec/money-in-
// not-for-an-invoice.md §8.4, "As built: phase 4 (server)"): Recognise my
// own money; our own accounts (the one the business withdraws to, and each
// saved bank account with This is our account); payers whose money is
// always treated the same way, each with Stop, stopped ones under a toggle;
// and the business's own words, each shown or hidden as a quick choice.
// Everyone with invoice.read sees it; an owner turns the switch, marks
// accounts and stops rules; invoice.manage hides words.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show TkSwitch, errorWords;
import '../kit/kit.dart' show TkTextButton;
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart' show TkListRow, TkRoute, TkSection;
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart' show TkPageScreen;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'groups.dart' show askSure;
import 'invoices_page.dart' show fmtTime;
import 'money_in.dart' show explainRefusal, isOwner, reasonIcon, stopInRule;
import 'saved_accounts.dart' show SavedAccountsPage;

const moneySettingsPath = '/v1/money/settings';
const ownAccountsPath = '/v1/money/own-accounts';
const inRulesPath = '/v1/money/in-rules';
const moneyWordsPath = '/v1/money/words';

int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';
List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};

/// "5 Dec 2026".
String _day(String iso) => fmtTime(iso).split(',').first;

/// How many payments a rule marked: "Marked 3 payments".
String ruleTimes(int n) => n == 0 ? 'Marked nothing yet' : (n == 1 ? 'Marked 1 payment' : 'Marked $n payments');

/// A rule's payer and what their money is: "M••• (••4445): A loan: From
/// Mama Bisi".
String ruleTitle(Map<String, dynamic> r) {
  final account = _str(r['payer_account']);
  return '${_str(r['payer'])}${account.isEmpty ? '' : ' ($account)'}: ${_str(r['what_it_was']).replaceAll("'", '’')}';
}

/// Under it: how many it marked, how the payer is known, who made it and
/// when; stopped, by whom and when.
String ruleLine(Map<String, dynamic> r) => [
  ruleTimes(_int(r['times'])),
  _str(r['by']) == 'account' ? 'by their account' : 'by their name',
  'made by ${_str(r['created_by_name']).isEmpty ? 'an owner' : _str(r['created_by_name'])}, ${_day(_str(r['created_at']))}',
  if (_str(r['stopped_at']).isNotEmpty) 'stopped${_str(r['stopped_by_name']).isEmpty ? '' : ' by ${_str(r['stopped_by_name'])}'}, ${_day(_str(r['stopped_at']))}',
].join(' · ');

/// How often words were said: "Said 6 times".
String wordUses(int n) => n == 1 ? 'Said once' : 'Said $n times';

/// Opens the page.
void openMoneyInSettings(BuildContext context, Auth auth) =>
    Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => MoneyInSettingsPage(auth: auth)));

class MoneyInSettingsPage extends StatefulWidget {
  const MoneyInSettingsPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<MoneyInSettingsPage> createState() => _MoneyInSettingsPageState();
}

class _MoneyInSettingsPageState extends State<MoneyInSettingsPage> {
  bool? _recognise;
  Map<String, dynamic>? _withdrawal;
  List<Map<String, dynamic>>? _accounts;
  List<Map<String, dynamic>>? _rules;
  List<Map<String, dynamic>>? _words;
  bool _stopped = false;
  String? _error;
  final _busy = <String>{};

  Auth get _auth => widget.auth;
  bool get _owner => isOwner(_auth);
  bool get _manage => _auth.can('invoice.manage');

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<Map<String, dynamic>> _get(String path) async => _map(await _auth.transport.send('GET', path));

  Future<void> _load() async {
    try {
      final r = await Future.wait([_get(moneySettingsPath), _get(ownAccountsPath), _get(_stopped ? '$inRulesPath?stopped=true' : inRulesPath), _get(moneyWordsPath)]);
      if (!mounted) return;
      setState(() {
        _recognise = r[0]['recognise'] != false;
        _withdrawal = r[1]['withdrawal'] == null ? null : _map(r[1]['withdrawal']);
        _accounts = _maps(r[1]['accounts']);
        _rules = _maps(r[2]['rules']);
        _words = _maps(r[3]['words']);
        _error = null;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// Sends a change; on a refusal a toast in plain words.
  Future<Object?> _send(String key, String method, String path, Map<String, Object> body) async {
    setState(() => _busy.add(key));
    try {
      return await _auth.transport.send(method, path, body: body);
    } on Object catch (e) {
      if (mounted) showTkToast(context, explainRefusal(e), error: true);
      return null;
    } finally {
      if (mounted) setState(() => _busy.remove(key));
    }
  }

  Future<void> _setRecognise(bool on) async {
    final r = await _send('recognise', 'PUT', moneySettingsPath, {'recognise': on});
    if (r == null || !mounted) return;
    setState(() => _recognise = _map(r)['recognise'] != false);
    showTkToast(context, on ? 'Taskiem recognises your own money again' : 'Taskiem no longer recognises your own money');
  }

  Future<void> _setOurs(Map<String, dynamic> a, bool on) async {
    final id = _str(a['id']);
    final r = await _send('ours $id', 'PUT', '$ownAccountsPath/${Uri.encodeComponent(id)}', {'ours': on});
    if (r == null || !mounted) return;
    setState(() => _accounts = [for (final x in _accounts ?? const <Map<String, dynamic>>[]) _str(x['id']) == id ? {...x, ..._map(r)} : x]);
    showTkToast(context, on ? '${_accountName(a)} is ours: money from it is ours' : '${_accountName(a)} is no longer marked as ours');
  }

  Future<void> _stop(Map<String, dynamic> rule) async {
    final yes = await askSure(
      context,
      title: 'Stop treating money from this payer this way?',
      body: 'Taskiem stops marking their money as ${_str(rule['what_it_was']).replaceAll("'", '’')}. What it marked before stays as it is.',
      ok: 'Stop the rule',
      cancel: 'Keep it',
      danger: true,
    );
    if (!yes || !mounted) return;
    if (await stopInRule(context, _auth, _str(rule['id']))) await _load();
  }

  Future<void> _setHidden(Map<String, dynamic> w, bool hidden) async {
    final words = _str(w['words']);
    final r = await _send('words $words', 'PUT', moneyWordsPath, {'words': words, 'hidden': hidden});
    if (r == null || !mounted) return;
    setState(() => _words = [for (final x in _words ?? const <Map<String, dynamic>>[]) _str(x['words']) == words ? {...x, 'hidden': hidden} : x]);
    showTkToast(context, hidden ? '“$words” is hidden from the quick choices' : '“$words” is a quick choice again');
  }

  Future<void> _toggleStopped() async {
    setState(() => _stopped = !_stopped);
    await _load();
  }

  String _accountName(Map<String, dynamic> a) => _str(a['title']).isNotEmpty ? _str(a['title']) : _str(a['name']);

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final on = _recognise;
    final accounts = _accounts;
    final rules = _rules;
    final words = _words;
    final w = _withdrawal;
    return TkPageScreen(
      title: 'Money not for an invoice',
      backLabel: 'Back to Money',
      description:
          'Taskiem marks money in on its own only when it is certain it is not owed: from an owner’s own wallet on You, from the business’s own accounts, or from a payer an owner said to always treat the same way. Each says why and can be undone.',
      onRefresh: _load,
      children: [
        if (_error != null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: _error!, color: look.red, subLines: 3),
        if (on == null && _error == null) const TkLoading(rows: 4, label: 'Loading the settings…'),
        if (on != null) ...[
          if (!_owner) Text('Only an owner changes what Taskiem recognises.', style: tkText(size: 13.5, color: t.muted)),
          TkSection(
            inset: 56,
            children: [
              TkListRow(
                key: const ValueKey('recognise'),
                title: 'Recognise my own money',
                sub: on ? 'Taskiem marks money from your own wallet and accounts' : 'Off: nothing is marked or suggested',
                icon: 'b-check-ring',
                square: look.teal,
                trailing: TkSwitch(label: 'Recognise my own money', on: on, onChanged: _owner && !_busy.contains('recognise') ? _setRecognise : null),
              ),
            ],
          ),
          TkSection(
            title: 'Our accounts',
            inset: 56,
            children: [
              if (w != null)
                TkListRow(
                  key: const ValueKey('withdrawal'),
                  title: _str(w['bank_name']).isEmpty ? 'The account you withdraw to' : _str(w['bank_name']),
                  sub: [_str(w['account']), 'The account you withdraw to, always ours'].where((x) => x.isNotEmpty).join(' · '),
                  icon: 'b-bank',
                  square: look.violet,
                  chevron: false,
                ),
              for (final a in accounts ?? const <Map<String, dynamic>>[])
                TkListRow(
                  key: ValueKey('account ${a['id']}'),
                  title: _accountName(a),
                  sub: [
                    [_str(a['bank_name']), _str(a['account'])].where((x) => x.isNotEmpty).join(' '),
                    if (a['ours'] == true && _str(a['marked_by_name']).isNotEmpty) 'marked by ${_str(a['marked_by_name'])}',
                  ].where((x) => x.isNotEmpty).join(' · '),
                  icon: 'b-bank',
                  square: look.violet,
                  trailing: TkSwitch(
                    label: 'This is our account: ${_accountName(a)}',
                    on: a['ours'] == true,
                    onChanged: _owner && !_busy.contains('ours ${a['id']}') ? (v) => _setOurs(a, v) : null,
                  ),
                ),
              if (w == null && (accounts ?? const []).isEmpty)
                TkListRow(title: 'No accounts yet', sub: 'Save your other bank accounts to mark them as ours', icon: 'b-bank', square: t.muted, chevron: false),
            ],
          ),
          if (_auth.can('saved.manage'))
            Align(
              alignment: Alignment.centerLeft,
              child: TkTextButton(
                label: 'Save another bank account',
                semantics: 'Save another bank account, in Saved',
                onTap: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => SavedAccountsPage(auth: _auth, mine: false))).then((_) => _load()),
              ),
            ),
          TkSection(
            title: 'Payers we always treat the same way',
            inset: 56,
            children: [
              for (final r in rules ?? const <Map<String, dynamic>>[])
                Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    TkListRow(
                      key: ValueKey('rule ${r['id']}'),
                      title: ruleTitle(r),
                      titleLines: 2,
                      sub: ruleLine(r),
                      subLines: 3,
                      icon: reasonIcon(_str(r['reason'])),
                      square: look.teal,
                      chevron: false,
                      status: _str(r['stopped_at']).isNotEmpty ? 'Stopped' : null,
                    ),
                    if (_owner && _str(r['stopped_at']).isEmpty)
                      Padding(
                        padding: const EdgeInsets.only(left: 50),
                        child: Align(
                          alignment: Alignment.centerLeft,
                          child: TkTextButton(label: 'Stop', semantics: 'Stop treating ${_str(r['payer'])}’s money this way', danger: true, onTap: () => _stop(r)),
                        ),
                      ),
                  ],
                ),
              if ((rules ?? const []).isEmpty)
                TkListRow(
                  title: _stopped ? 'No rules' : 'None yet',
                  sub: 'Tick Always when you say what a payment was',
                  icon: 'b-flow',
                  square: t.muted,
                  chevron: false,
                ),
            ],
          ),
          Align(
            alignment: Alignment.centerLeft,
            child: TkTextButton(label: _stopped ? 'Hide stopped' : 'Show stopped', semantics: _stopped ? 'Hide stopped rules' : 'Show stopped rules', onTap: _toggleStopped),
          ),
          TkSection(
            title: 'Your own words',
            inset: 56,
            children: [
              for (final x in words ?? const <Map<String, dynamic>>[])
                TkListRow(
                  key: ValueKey('words ${x['words']}'),
                  title: _str(x['words']),
                  sub: [wordUses(_int(x['uses'])), if (x['hidden'] == true) 'hidden from the quick choices'].join(' · '),
                  icon: 'b-note',
                  square: look.teal,
                  trailing: TkSwitch(
                    label: 'Show ${_str(x['words'])} as a quick choice',
                    on: x['hidden'] != true,
                    onChanged: _manage && !_busy.contains('words ${x['words']}') ? (v) => _setHidden(x, !v) : null,
                  ),
                ),
              if ((words ?? const []).isEmpty)
                TkListRow(title: 'None yet', sub: 'Words typed for Other show here', icon: 'b-note', square: t.muted, chevron: false),
            ],
          ),
        ],
      ],
    );
  }
}
