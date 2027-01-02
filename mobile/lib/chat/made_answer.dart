// A tool's answer as its slip in the conversation (docs/spec/
// workflow-app-screens.md, S4; docs/spec/made-tools.md §7): the business's
// own in Taskiem's chat, and its tools for customers in a person's chat
// with it. A card, where something is, its people, how far it is, a home of
// figures and what to do from it, its words, or a list; over them its
// photo, under them its buttons and Open, the longer answer on a page of
// its own. What they draw is the server's, never a layout of the business's.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../app/links.dart' show callPhone, openInBrowser;
import '../kit/list.dart' show TkEmpty;
import '../kit/look.dart' show TkFace, tkTabular;
import '../kit/mobile.dart';
import '../kit/modal.dart' show openOrSay;
import '../kit/open.dart';
import '../kit/open_money.dart' show tkOnLine;
import '../kit/open_saved.dart' show showTkActs;
import '../kit/page.dart' show TkPageScreen;
import '../kit/slip.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'biz_app_card.dart' show AppPairs, AppPhoto, AppSteps, AppTiles;
import 'biz_app_share.dart' show AppProgressBar;
import 'made_tools.dart';
import 'recipes.dart' show madeToolIcon;
import 'words.dart';

/// Whose tool it is, in a person's chat with a business: the chat and the
/// business's name. None in Taskiem's own chat.
typedef AnswerOf = ({String chat, String name});

/// Whose answer it is, small over its words.
class MadeAnswerName extends StatelessWidget {
  const MadeAnswerName(this.name, {super.key});
  final String name;

  @override
  Widget build(BuildContext context) => Text(name, style: tkText(size: 13, lineHeight: 1.35, color: TkTheme.tokens(context).muted));
}

/// What a tool says, in words.
class MadeAnswerSays extends StatelessWidget {
  const MadeAnswerSays(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 2, bottom: 6),
    child: Text(words, style: tkText(size: 15.5, lineHeight: 1.42, color: TkTheme.tokens(context).text)),
  );
}

/// A run's answer that is more than words, or how it failed, as a slip.
class MadeAnswerCard extends StatelessWidget {
  const MadeAnswerCard({super.key, required this.run, required this.onButton, required this.auth, required this.now, this.of, this.shownRows = 5});
  final MadeRun run;
  final Auth auth;
  final DateTime Function() now;
  final OnAnswerButton onButton;
  final AnswerOf? of;

  /// How many of a list's rows show in the chat; the rest on its page.
  final int shownRows;

  @override
  Widget build(BuildContext context) {
    final a = run.answer!;
    return a.status == 'failed' ? _failed(context, a) : (a.type == 'list' ? _list(context, a) : _card(context, a));
  }

  _Answer get _as => _Answer(run: run, auth: auth, of: of, onButton: onButton);

  TkSlipAnswer? _open(BuildContext context, ToolAnswer a) => a.full == null
      ? null
      : slipAnswer('Open', () => unawaited(tkPush<void>(context, MadeAnswerPage(run: run, auth: auth, of: of, onButton: onButton, now: now))), said: 'Open ${_titled(a.title, run.name)}');

  /// An answer's buttons as words, the first the way forward; more than two
  /// in pairs, and those of a home under the pictures of their tools. One
  /// used, or gone, is faint and not to press again.
  List<Widget> _buttons(BuildContext context, ToolAnswer a) {
    final open = _open(context, a);
    final all = [for (final (i, b) in pressableButtons(a.buttons)) (button: b, answer: _as.button(context, b, 'card:$i'))];
    final answers = [?open, for (final x in all) x.answer];
    if (answers.isEmpty) return const [SizedBox(height: 6)];
    if (answers.length <= 2) return [Wrap(spacing: 20, children: [for (final x in answers) TkSlipWord(x)])];
    return [
      const TkSlipRule(),
      a.type == 'home'
          ? TkSlipActs([
              if (open != null) (answer: open, icon: 'b-eye'),
              for (final x in all) (answer: x.answer, icon: x.button.call != null ? 'b-phone' : (x.button.link != null ? 'b-globe' : madeToolIcon(x.button.icon))),
            ], named: run.name)
          : TkSlipPairs(answers, named: run.name),
    ];
  }

  /// A receipt out of the tool: its number, the figure, what it is, how it
  /// stands as a stamp, what it shows, its facts.
  Widget _card(BuildContext context, ToolAnswer a) {
    final t = TkTheme.tokens(context);
    final home = a.type == 'home', text = a.type == 'text';
    final title = _titled(a.title, run.name), ref = a.ref ?? '', words = a.text ?? '';
    final amount = a.amountKobo;
    final lines = a.lines ?? const <ToolAnswerLinesItem>[];
    final state = a.state?.text ?? '';
    final shows = [if (words.isNotEmpty && !text) MadeAnswerSays(words), ..._as.body(context, a)];
    // A home is the tool's own, its title a line under it.
    final figure = home ? run.name : (amount == null ? title : naira(amount));
    final over = home ? ref : (ref.isNotEmpty ? ref : run.name);
    return TkSlipFrame(
      label: title == run.name ? run.name : '${run.name}: $title',
      width: home ? 324 : 304,
      child: TkSlip(
        torn: true,
        over: _as.photo(a.photo),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (text) ...[
              MadeAnswerName(run.name),
              if (words.isNotEmpty) MadeAnswerSays(words),
            ] else ...[
              TkSlipHead(
                label: over == figure ? '' : over,
                figure: figure,
                line: home && title != run.name ? title : '',
                title: home || amount == null,
                beside: home || amount == null,
                end: state.isEmpty ? null : TkStamp(stampWords(state), tone: _stampTone(a.state?.tone)),
              ),
              if (amount != null && !home) Text(title, style: tkText(size: 14.8, lineHeight: 1.35, color: t.text)),
            ],
            ...shows,
            if (lines.isNotEmpty) ...[const TkSlipRule(), for (final l in lines) TkSlipLine(l.label, l.value)] else if (shows.isNotEmpty) const SizedBox(height: 4),
            if (amount != null && home) TkSlipLine('Amount', naira(amount)),
            ..._buttons(context, a),
          ],
        ),
      ),
    );
  }

  /// A list as a page of a book: its first rows, the rest and what can be
  /// done with each on its own page.
  Widget _list(BuildContext context, ToolAnswer a) {
    final t = TkTheme.tokens(context);
    final rows = a.rows ?? const <ToolAnswerRowsItem>[];
    final title = _titled(a.title, run.name);
    final more = rows.length > shownRows || rows.any((r) => pressableButtons(r.actions).isNotEmpty);
    final words = a.text ?? '';
    final answers = [
      if (more)
        slipAnswer(
          rows.length > shownRows ? 'See all ${rows.length}' : 'See all',
          () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => MadeListPage(run: run, auth: auth, onButton: onButton, backLabel: of == null ? 'Back to Taskiem' : 'Back'))),
          said: 'See all of $title',
        ),
      ?_open(context, a),
      for (final (i, b) in pressableButtons(a.buttons)) _as.button(context, b, 'card:$i'),
    ];
    return TkSlipFrame(
      label: title == run.name ? title : '${run.name}: $title',
      width: 330,
      child: TkBookPage(
        rows: [
          if (_as.photo(a.photo) case final over?) Padding(padding: const EdgeInsets.symmetric(vertical: 12), child: ClipRRect(borderRadius: BorderRadius.circular(8), child: over)),
          TkBookHead(title, line: title == run.name ? '' : run.name, end: rows.isEmpty ? '' : (rows.length == 1 ? '1 row' : '${rows.length} rows')),
          if (words.isNotEmpty) Padding(padding: const EdgeInsets.symmetric(vertical: 5), child: MadeAnswerSays(words)),
          if (rows.isEmpty)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 12),
              child: Text((a.empty ?? '').isEmpty ? 'Nothing to show.' : a.empty!, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
            )
          else
            for (final r in rows.take(shownRows)) _as.row(context, r),
          if (answers.isNotEmpty) Wrap(spacing: 20, children: [for (final x in answers) TkSlipWord(x)]),
        ],
      ),
    );
  }

  Widget _failed(BuildContext context, ToolAnswer a) {
    final why = (a.error ?? '').isEmpty ? 'It stopped before it finished.' : madeSentence(a.error!);
    return TkSlipFrame(
      label: '${run.name} failed',
      child: TkSlip(
        answers: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkSlipHead(label: run.name, figure: '${run.name} didn’t finish', title: true, beside: true, end: const TkStamp('Failed', tone: TkStampTone.bad)),
            const SizedBox(height: 3),
            TkSlipSmall(why, size: 14),
            TkSlipAnswers([
              slipAnswer(
                'See the run',
                () => openOrSay(
                  context,
                  () => openInBrowser(Uri.parse('${auth.transport.base}/runs/${Uri.encodeComponent(run.id)}')),
                  'The run could not be opened.',
                ),
                said: 'See the run of ${run.name}',
              ),
            ], start: true),
          ],
        ),
      ),
    );
  }
}

String _titled(String? title, String name) => (title ?? '').isEmpty ? name : title!;

TkStampTone _stampTone(String? tone) => switch (answerTone(tone)) {
  CardTone.lime => TkStampTone.good,
  CardTone.warn => TkStampTone.warn,
  CardTone.danger => TkStampTone.bad,
  _ => TkStampTone.quiet,
};

/// What a slip and the longer answer's page both draw of [run].
class _Answer {
  const _Answer({required this.run, required this.auth, required this.of, required this.onButton});
  final MadeRun run;
  final Auth auth;
  final AnswerOf? of;
  final OnAnswerButton onButton;

  /// A photo of the answer, fetched beside it.
  Widget? photo(ToolAnswerPhoto? p) {
    if (p == null || p.token.isEmpty) return null;
    final chat = of == null ? '' : '/me/chats/${Uri.encodeComponent(of!.chat)}';
    return AppPhoto(auth: auth, photo: (words: p.words, token: p.token), path: '/v1$chat/runs/${Uri.encodeComponent(run.id)}/answer/photos/${Uri.encodeComponent(p.token)}');
  }

  /// A button as words to press: one that opens a page says whose it is.
  TkSlipAnswer button(BuildContext context, ToolButton b, String key, {bool quiet = false, String of = '', bool closes = false}) {
    final host = b.link == null ? '' : (Uri.tryParse(b.link!)?.host ?? '').replaceFirst(RegExp(r'^www\.'), '');
    final label = host.isEmpty ? b.label : '${b.label} · $host';
    final said = b.call == null ? label : '${b.label}, call ${b.call}';
    return slipAnswer(label, run.pressed.contains(key) ? null : () => press(context, b, key, closes: closes), quiet: quiet, said: of.isEmpty ? said : '$said: $of');
  }

  /// Calls, opens its page, or asks for the tool it opens ([closes]: from a
  /// page over the conversation, which is left first).
  void press(BuildContext context, ToolButton b, String key, {bool closes = false}) {
    if (b.call case final to?) {
      unawaited(openOrSay(context, () => callPhone(to), 'The phone could not be opened. Their number is $to.'));
    } else if (b.link case final to?) {
      unawaited(openOrSay(context, () => openInBrowser(Uri.parse(to)), 'The page could not be opened.'));
    } else {
      if (closes) Navigator.of(context).pop();
      onButton(run, b, key);
    }
  }

  /// Its figures, people, how far it is and its steps.
  List<Widget> body(BuildContext context, ToolAnswer a) => [
    if (a.tiles case final x? when x.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 11), child: AppTiles([for (final v in x) (label: v.label, value: v.value, sub: v.sub ?? '')])),
    if (a.people case final x? when x.isNotEmpty) ...[const SizedBox(height: 4), for (final p in x) _person(context, p), const SizedBox(height: 4)],
    if (a.progress case final p?) AppProgressBar((value: p.value, target: p.target, percent: p.percent)),
    if (a.steps case final x? when x.isNotEmpty) AppSteps([for (final v in x) (title: v.title, sub: v.sub ?? '', state: v.state)]),
  ];

  /// One of its people: their face and name, the business's own word for
  /// where they are at the end.
  Widget _person(BuildContext context, ToolAnswerPerson p) {
    final t = TkTheme.tokens(context), look = TkPaperLook.of(context);
    final turn = p.turn == true, word = p.word ?? '';
    final ink = switch (p.state) { 'done' => look.good, 'late' => look.warn, 'no' => look.bad, _ => t.muted };
    final under = saidTogether([if (turn) 'Their turn', p.sub]);
    final stands = Text(word, style: tkText(size: 14.5, weight: ink == t.muted ? 400 : 600, lineHeight: 1.3, color: ink));
    final large = MediaQuery.textScalerOf(context).scale(10) > 13;
    return MergeSemantics(
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 5),
        child: Row(
          children: [
            TkFace(initialsOf(p.name), size: 28, name: p.name),
            const SizedBox(width: 11),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(p.name, style: tkText(size: 15, weight: turn ? 650 : 400, lineHeight: 1.3, color: t.text)),
                  if (under.isNotEmpty) Text(under, style: tkText(size: 13, lineHeight: 1.3, color: t.muted)),
                  if (large && word.isNotEmpty) stands,
                ],
              ),
            ),
            if (!large && word.isNotEmpty) ...[const SizedBox(width: 10), ConstrainedBox(constraints: const BoxConstraints(maxWidth: 120), child: stands)],
          ],
        ),
      ),
    );
  }

  /// One of a list's rows: how much over how it stands, at its end.
  Widget row(BuildContext context, ToolAnswerRowsItem r) {
    final look = TkPaperLook.of(context);
    final ink = switch (answerTone(r.state?.tone)) { CardTone.lime => look.good, CardTone.warn => look.warn, CardTone.danger => look.bad, _ => null };
    return TkBookRow(title: r.title, line: r.sub ?? '', value: r.value ?? '', end: r.state?.text ?? '', endInk: ink);
  }

  /// A part of the longer answer, its [i]th: as on a slip, without the paper.
  Widget part(BuildContext context, ToolAnswer a, int i) {
    final t = TkTheme.tokens(context);
    final title = a.title ?? '', ref = a.ref ?? '', words = a.text ?? '', state = a.state?.text ?? '';
    final rows = a.rows ?? const <ToolAnswerRowsItem>[];
    final over = photo(a.photo);
    final heading = Semantics(header: true, child: Text(title, style: tkText(size: 17.5, weight: 650, lineHeight: 1.3, color: t.text)));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (over != null) Padding(padding: const EdgeInsets.only(bottom: 10), child: ClipRRect(borderRadius: BorderRadius.circular(16), child: over)),
        if (title.isNotEmpty || state.isNotEmpty)
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(child: title.isEmpty ? const SizedBox.shrink() : heading),
              if (state.isNotEmpty) ...[const SizedBox(width: 10), TkStamp(stampWords(state), tone: _stampTone(a.state?.tone), small: true)],
            ],
          ),
        if (ref.isNotEmpty) TkSlipSmall(ref, size: 14.5),
        if (a.amountKobo case final k?) FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(naira(k), style: tkText(size: 22, weight: 680, lineHeight: 1.3, letterSpacing: -0.4, color: t.text).copyWith(fontFeatures: tkTabular))),
        if (words.isNotEmpty) MadeAnswerSays(words),
        ...body(context, a),
        if (a.lines case final x? when x.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 4), child: AppPairs([for (final l in x) (l.label, l.value)])),
        if (a.type == 'list' && rows.isEmpty) TkSlipSmall((a.empty ?? '').isEmpty ? 'Nothing to show.' : a.empty!, size: 14.5),
        for (final (r, x) in rows.indexed) ...[
          if (r > 0) Container(height: 1, color: TkPaperLook.of(context).rule),
          row(context, x),
          if (pressableButtons(x.actions) case final acts when acts.isNotEmpty)
            Wrap(spacing: 20, children: [for (final (j, b) in acts) TkSlipWord(button(context, b, 'full$i:row$r:$j', of: x.title, closes: true), size: 14.5)]),
        ],
        if (pressableButtons(a.buttons) case final all when all.isNotEmpty) Wrap(spacing: 20, children: [for (final (j, b) in all) TkSlipWord(button(context, b, 'full$i:$j', closes: true))]),
      ],
    );
  }
}

/// The longer answer a slip's Open shows, on a page of its own: its parts
/// one under another, and the answer's buttons at its foot. A button that
/// opens a tool goes back to the conversation first.
class MadeAnswerPage extends StatelessWidget {
  const MadeAnswerPage({super.key, required this.run, required this.auth, required this.onButton, required this.now, this.of});
  final MadeRun run;
  final Auth auth;
  final DateTime Function() now;
  final OnAnswerButton onButton;
  final AnswerOf? of;

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final f = run.answer!.full!, as = _Answer(run: run, auth: auth, of: of, onButton: onButton);
    final name = of?.name ?? run.name;
    final all = pressableButtons(run.answer!.buttons);
    final foot = [for (final (n, (i, b)) in all.indexed) as.button(context, b, 'card:$i', quiet: n == 0 && all.length == 2, closes: true)];
    return TkPageScreen(
      title: name,
      backLabel: of == null ? 'Back to Taskiem' : 'Back',
      lead: of == null ? null : TkFace(initialsOf(name), size: 46, name: name),
      sub: whenWords(run.at, now()),
      foot: foot.isEmpty ? null : (foot.length > 2 ? TkSlipPairs(foot) : TkSlipAnswers(foot)),
      children: [
        tkOnLine(
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Semantics(header: true, child: Text(f.title, style: tkText(size: 21, weight: 650, lineHeight: 1.25, color: t.text))),
              if ((f.sub ?? '').isNotEmpty) Text(f.sub!, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
            ],
          ),
        ),
        for (final (i, s) in f.sections.indexed) tkOnLine(Padding(padding: const EdgeInsets.only(top: 3), child: as.part(context, s, i))),
      ],
    );
  }
}

/// A list answer's every row and its buttons ("See all").
class MadeListPage extends StatelessWidget {
  const MadeListPage({super.key, required this.run, required this.auth, required this.onButton, this.backLabel = 'Back to Taskiem'});
  final MadeRun run;
  final Auth auth;
  final OnAnswerButton onButton;
  final String backLabel;

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _screen));

  Widget _screen(BuildContext context) {
    final a = run.answer!;
    final rows = a.rows ?? const <ToolAnswerRowsItem>[];
    final look = TkLook.of(context);
    return TkPageScreen(
      title: _titled(a.title, run.name),
      backLabel: backLabel,
      titleSize: 30,
      children: [
        if (rows.isEmpty)
          TkEmpty(mark: 'b-list', ring: true, title: 'Nothing to show', line: a.empty)
        else
          TkSection(
            title: rows.length == 1 ? '1 row' : '${rows.length} rows',
            children: [
              for (final (i, r) in rows.indexed)
                () {
                  // Each with its place among the row's buttons; one
                  // used (or gone) is not offered again.
                  final acts = [
                    for (final (j, b) in pressableButtons(r.actions))
                      if (!run.pressed.contains('row$i:$j')) (j, b),
                  ];
                  return TkListRow(
                    title: r.title,
                    titleLines: 2,
                    letters: tkInitials(r.title),
                    sub: r.sub ?? '',
                    subLines: 2,
                    amount: (r.value ?? '').isEmpty ? null : r.value,
                    // The row's buttons at its end in the accent: its tap does them.
                    amountSub: acts.isEmpty ? null : acts.map((a) => a.$2.label).join(' · '),
                    amountSubColor: look.accent,
                    status: (r.state?.text ?? '').isEmpty ? null : r.state!.text,
                    statusTone: answerTone(r.state?.tone),
                    onTap: acts.isEmpty
                        ? null
                        : () async {
                            final key = acts.length == 1
                                ? '${acts.single.$1}'
                                : await showTkActs(
                                    context,
                                    title: r.title,
                                    goes: true,
                                    rows: [
                                      for (final (j, b) in acts)
                                        (key: '$j', words: b.label, sub: '', icon: b.call != null ? 'b-phone' : (b.link != null ? 'b-globe' : (b.icon == null ? 'b-bolt' : madeToolIcon(b.icon))), danger: false),
                                    ],
                                  );
                            if (key == null || !context.mounted) return;
                            final j = int.parse(key);
                            _Answer(run: run, auth: auth, of: null, onButton: onButton).press(context, acts.firstWhere((a) => a.$1 == j).$2, 'row$i:$j', closes: true);
                          },
                  );
                }(),
            ],
          ),
      ],
    );
  }
}
