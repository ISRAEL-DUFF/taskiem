// Money › Settings › Money that is not for an invoice (docs/spec/money-in-
// not-for-an-invoice.md §8.4, "As built: phase 4 (server)"): Recognise my
// own money; our own accounts (the one the business withdraws to, and each
// saved bank account with This is our account); payers whose money is
// always treated the same way, each with Stop, stopped ones under a toggle;
// and the business's own words, each shown or hidden as a quick choice.
// Everyone with invoice.read sees it; an owner turns the switch, marks
// accounts and stops rules; invoice.manage hides words.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show TkSwitch, errorWords, nairaKobo, nairaText;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart' show TkErrorBox;
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart' show TkFormSheet, TkListRow, TkRoute, TkSection;
import '../kit/open.dart' show TkInWords, TkOpen;
import '../kit/open_money.dart' show TkGoes, TkQuiet, showTkOpenSheet, tkOnLine;
import '../kit/open_saved.dart' show showTkAboutWords;
import '../kit/open_settings.dart' show TkEndWords, TkNotLoaded;
import '../kit/sheet.dart' show TkKitField;
import 'approve.dart' show TkTextBox;
import 'money_in_card.dart' show showMatchedWords;
import 'words.dart' show naira;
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

/// A rule's row title: the payer and their account alone ("M••• ••4445");
/// what their money is goes on the line under it (the review, 22 December 2026).
String rulePayer(Map<String, dynamic> r) {
  final account = _str(r['payer_account']);
  return [_str(r['payer']), account].where((x) => x.isNotEmpty).join(' ');
}

/// What a rule's payer's money is: "A loan: From Mama Bisi".
String ruleWhat(Map<String, dynamic> r) => _str(r['what_it_was']).replaceAll("'", '’');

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

  /// Money that matched by itself shows in the chat from this (kobo).
  int? _showFrom;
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
        _showFrom = r[0]['show_matched_from_kobo'] is num ? _int(r[0]['show_matched_from_kobo']) : null;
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

  Future<void> _changeShowFrom() async {
    final kobo = await showTkOpenSheet<int>(context, (_) => _ShowFromSheet(kobo: _showFrom ?? 5000000));
    if (kobo == null || !mounted) return;
    final r = await _send('show-from', 'PUT', moneySettingsPath, {'show_matched_from_kobo': kobo});
    if (r == null || !mounted) return;
    final now = _int(_map(r)['show_matched_from_kobo']);
    setState(() => _showFrom = now);
    showTkToast(context, showMatchedWords(now));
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
      icon: 'b-money-in',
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
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final accent = TkLook.of(context).accent;
    final on = _recognise;
    final accounts = _accounts ?? const <Map<String, dynamic>>[];
    final rules = _rules ?? const <Map<String, dynamic>>[];
    final words = _words ?? const <Map<String, dynamic>>[];
    final w = _withdrawal;
    final showFrom = _showFrom ?? 5000000;
    return TkPageScreen(
      title: 'Money not for an invoice',
      backLabel: 'Back to Money',
      menu: [
        (
          'About this page',
          () => unawaited(
            showTkAboutWords(
              context,
              title: 'Money not for an invoice',
              words: const [
                'Taskiem marks money in on its own only when it is certain it is not owed: from an owner’s own wallet on You, from the business’s own accounts, or from a payer an owner said to always treat the same way. Each says why and can be undone.',
              ],
            ),
          ),
        ),
      ],
      onRefresh: _load,
      children: [
        if (_error != null && on == null) TkNotLoaded('Couldn’t load the settings', why: _error!, onTry: _load),
        if (_error != null && on != null) TkErrorBox(_error!),
        if (on == null && _error == null) const TkLoading(rows: 4, label: 'Loading the settings…'),
        if (on != null) ...[
          if (!_owner) const TkQuiet('Only an owner changes what Taskiem recognises.'),
          TkSection(
            inset: 56,
            children: [
              TkListRow(
                key: const ValueKey('recognise'),
                title: 'Recognise my own money',
                titleLines: 3,
                sub: on ? 'From your own wallet and accounts' : 'Off: nothing is marked or suggested',
                subLines: 3,
                icon: 'b-check-ring',
                trailing: TkSwitch(label: 'Recognise my own money', on: on, onChanged: _owner && !_busy.contains('recognise') ? _setRecognise : null),
              ),
            ],
          ),
          // Money in the Taskiem chat (chat_money_in_card.go): what matched
          // by itself shows from an amount; what needs an answer always.
          TkSection(
            title: 'In the Taskiem chat',
            inset: 56,
            children: [
              TkListRow(
                key: const ValueKey('show-matched-from'),
                // One short line each (the whole sentence is the sheet's
                // and the toast's): "Show money that matched by itself
                // from ₦50,000".
                title: 'Matched by itself',
                sub: showFrom <= 0 ? 'Shows, whatever the amount' : 'Shows from ${naira(showFrom)}',
                icon: 'b-chat',
                semanticsLabel: _owner ? 'Change the amount' : null,
                onTap: _owner && !_busy.contains('show-from') ? _changeShowFrom : null,
                trailing: _owner ? const TkGoes() : null,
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
                  title: _str(w['bank_name']).isEmpty ? 'The account you withdraw to' : [_str(w['bank_name']), _str(w['account'])].where((x) => x.isNotEmpty).join(' '),
                  titleLines: 3,
                  sub: _str(w['bank_name']).isEmpty ? _str(w['account']) : 'Where you withdraw to',
                  subLines: 3,
                  icon: 'b-bank',
                  trailing: TkEndWords('Always ours', ink: accent),
                ),
              for (final a in accounts)
                TkListRow(
                  key: ValueKey('account ${a['id']}'),
                  title: _accountName(a),
                  titleLines: 3,
                  sub: [
                    [_str(a['bank_name']), _str(a['account'])].where((x) => x.isNotEmpty).join(' '),
                    if (a['ours'] == true && _str(a['marked_by_name']).isNotEmpty) 'marked by ${_str(a['marked_by_name'])}',
                  ].where((x) => x.isNotEmpty).join(' · '),
                  subLines: 4,
                  icon: 'b-bank',
                  trailing: TkSwitch(
                    label: 'This is our account: ${_accountName(a)}',
                    on: a['ours'] == true,
                    onChanged: _owner && !_busy.contains('ours ${a['id']}') ? (v) => _setOurs(a, v) : null,
                  ),
                ),
              if (w == null && accounts.isEmpty) const TkListRow(title: 'No accounts yet', sub: 'Save your other bank accounts to mark them as ours', subLines: 3, icon: 'b-bank'),
              if (_auth.can('saved.manage'))
                TkListRow(
                  title: 'Save another bank account',
                  titleLines: 3,
                  icon: 'b-plus',
                  accent: true,
                  semanticsLabel: 'Save another bank account, in Saved',
                  onTap: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => SavedAccountsPage(auth: _auth, mine: false))).then((_) => _load()),
                ),
            ],
          ),
          TkSection(
            title: 'Payers we always treat the same way',
            inset: 56,
            trailing: TkInWords(
              label: _stopped ? 'Hide stopped' : 'Show stopped',
              semantics: _stopped ? 'Hide stopped rules' : 'Show stopped rules',
              size: 15,
              room: const EdgeInsets.fromLTRB(10, 8, 4, 8),
              onTap: _toggleStopped,
            ),
            children: [
              for (final r in rules) _rule(context, r),
              if (rules.isEmpty) TkListRow(title: _stopped ? 'No rules' : 'None yet', sub: 'Tick Always when you say what a payment was', subLines: 3, icon: 'b-flow'),
            ],
          ),
          TkSection(
            title: 'Your own words',
            inset: 56,
            children: [
              for (final x in words)
                TkListRow(
                  key: ValueKey('words ${x['words']}'),
                  title: _str(x['words']),
                  titleLines: 3,
                  sub: [wordUses(_int(x['uses'])), x['hidden'] == true ? 'not a quick choice' : 'a quick choice'].join(' · '),
                  subLines: 3,
                  icon: 'b-note',
                  trailing: TkSwitch(
                    label: 'Show ${_str(x['words'])} as a quick choice',
                    on: x['hidden'] != true,
                    onChanged: _manage && !_busy.contains('words ${x['words']}') ? (v) => _setHidden(x, !v) : null,
                  ),
                ),
              if (words.isEmpty) const TkListRow(title: 'None yet', sub: 'Words typed for Other show here', subLines: 3, icon: 'b-note'),
            ],
          ),
        ],
      ],
    );
  }

  /// A payer always treated one way: who, with Stop at its line's end (or
  /// that it was stopped), what their money is, and how it came about.
  Widget _rule(BuildContext context, Map<String, dynamic> r) {
    final t = TkTheme.tokens(context);
    final stopped = _str(r['stopped_at']).isNotEmpty;
    final what = ruleWhat(r), line = ruleLine(r);
    // One stopped is quiet, its words still read.
    final ink = stopped ? t.muted : t.text;
    return KeyedSubtree(
      key: ValueKey('rule ${r['id']}'),
      child: Padding(
        // Over the words, room for a finger on Stop.
        padding: const EdgeInsets.fromLTRB(4, 0, 4, 15),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            ExcludeSemantics(child: Padding(padding: const EdgeInsets.only(top: 15), child: SizedBox(width: 28, child: Center(child: TkIcon(reasonIcon(_str(r['reason'])), size: 26, stroke: 1.7, duo: true, color: stopped ? t.muted : TkLook.of(context).icon))))),
            const SizedBox(width: 16),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Wrap(
                    alignment: WrapAlignment.spaceBetween,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    spacing: 12,
                    children: [
                      ExcludeSemantics(child: Padding(padding: const EdgeInsets.only(top: 15, bottom: 6), child: Text(rulePayer(r), style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: ink)))),
                      if (stopped)
                        ExcludeSemantics(child: Padding(padding: const EdgeInsets.only(top: 15, bottom: 6), child: Text('Stopped', style: tkText(size: 15, weight: 600, lineHeight: 1.35, color: t.muted))))
                      else if (_owner)
                        TkInWords(label: 'Stop', semantics: 'Stop treating ${_str(r['payer'])}’s money this way', danger: true, size: 15, room: const EdgeInsets.fromLTRB(14, 15, 0, 6), onTap: () => _stop(r)),
                    ],
                  ),
                  Semantics(
                    label: '${ruleTitle(r)}. $line${stopped ? '. Stopped' : ''}',
                    excludeSemantics: true,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        if (what.isNotEmpty) Text(what, style: tkText(size: 15, lineHeight: 1.45, color: ink)),
                        if (line.isNotEmpty) Text(line, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// The amount money that matched by itself shows in the chat from.
class _ShowFromSheet extends StatefulWidget {
  const _ShowFromSheet({required this.kobo});
  final int kobo;

  @override
  State<_ShowFromSheet> createState() => _ShowFromSheetState();
}

class _ShowFromSheetState extends State<_ShowFromSheet> {
  late final _amount = TextEditingController(text: nairaText(widget.kobo));
  String? _error;

  @override
  void initState() {
    super.initState();
    _amount.addListener(() => setState(() => _error = null));
  }

  @override
  void dispose() {
    _amount.dispose();
    super.dispose();
  }

  /// The amounts offered, in kobo; none is any amount.
  static const _quick = [0, 1000000, 5000000, 10000000];

  void _save() {
    final kobo = nairaKobo(_amount.text);
    if (kobo == null) {
      setState(() => _error = 'Type an amount in naira, such as 50,000');
      return;
    }
    Navigator.of(context).pop(kobo);
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Money in the chat',
    fit: true,
    action: 'Save',
    onAction: _save,
    children: [
      tkOnLine(
        TkKitField(
          label: 'Show money that matched by itself from',
          hint: 'Money that needs your answer always shows',
          error: _error,
          child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 31),
        ),
      ),
      tkOnLine(
        TkChoiceChips<int>(
          label: 'Amounts',
          chips: [for (final k in _quick) (k, k == 0 ? 'Any amount' : naira(k))],
          on: nairaKobo(_amount.text) ?? -1,
          onPick: (k) => _amount.text = nairaText(k),
        ),
      ),
    ],
  );
}
