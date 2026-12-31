// Left without ordering (docs/spec/forms-that-sell.md §6.6): an order
// form's follow-ups and who left it this week, each contact masked as the
// server gives it ("… 4567"), never more. It is where the chat's alert
// "3 people left your order form today" opens, as the web's
// /storefront/left/<id> (StorefrontLeft.tsx, lib/left.ts).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show FormLeft, FormLeftLeftItem, PatchStorefrontActionRequest;
import '../app/auth.dart';
import '../kit/forms.dart' show TkSwitch, errorWords;
import '../kit/list.dart' show TkLoading;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart' show TkSmallButton;
import '../kit/mobile.dart' show TkListRow, TkRoute, TkSection;
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart' show TkOpen, TkPine, tkOpenFigure;
import '../kit/open_money.dart' show TkGoes, TkWrong;
import '../kit/open_settings.dart' show TkNotLoaded, showTkPick;
import '../kit/page.dart' show TkPageScreen;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'words.dart' show CardTone, whenWords;

/// Opens an order form's Left without ordering.
Future<void> openLeft(BuildContext context, Auth auth, String action, {String backLabel = 'Back'}) =>
    Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => LeftPage(auth: auth, action: action, backLabel: backLabel)));

/// left.ts WAITS: the waits the owner chooses from, in minutes.
const leftWaits = [10, 15, 20, 30, 60, 120, 240, 720, 1440];

/// left.ts waitWords: "30 minutes", "1 hour", "24 hours".
String waitWords(int minutes) {
  if (minutes < 60) return '$minutes minutes';
  final h = minutes / 60;
  return h == 1 ? '1 hour' : '${h == h.roundToDouble() ? h.round() : h.toStringAsFixed(1)} hours';
}

/// left.ts choiceWords: "Smart Ear Cleaner, 2 items, to Lekki".
String choiceWords(FormLeftLeftItem r) => [
  r.product.isEmpty ? 'Your order form' : r.product,
  if (r.package != null) r.package == 1 ? '1 item' : '${r.package} items',
  if (r.zone != null && r.zone!.isNotEmpty) 'to ${r.zone}',
].join(', ');

/// A row's title, short enough beside its pill: "2 items to Lekki", or
/// the product when no package was chosen.
String rowTitle(FormLeftLeftItem r) {
  final pkg = r.package == null ? '' : (r.package == 1 ? '1 item' : '${r.package} items');
  final zone = r.zone == null || r.zone!.isEmpty ? '' : 'to ${r.zone}';
  final t = [pkg, zone].where((s) => s.isNotEmpty).join(' ');
  return t.isEmpty ? (r.product.isEmpty ? 'Your order form' : r.product) : t;
}

/// left.ts channelWords: how a row was followed up (L4 adds WhatsApp).
String channelWords(String? channel) => switch (channel) {
  'whatsapp' => 'on WhatsApp',
  'email' => 'by email',
  _ => 'by text',
};

/// left.ts rowStatus: where a row is, in a pill.
(String, CardTone) leftStatus(FormLeftLeftItem r, bool held) {
  if (r.cameBackAt != null) return ('Came back', CardTone.lime);
  if (r.followedUpAt != null) {
    return (switch (r.channel) { 'whatsapp' => 'On WhatsApp', 'email' => 'Emailed', _ => 'Texted' }, CardTone.plain);
  }
  if (r.outcome != null) return (r.outcome == 'stopped' ? 'Stopped' : 'Not sent', CardTone.plain);
  if (r.waiting == true) return ('Not ordered yet', CardTone.plain);
  return (held ? 'Held' : 'Waiting', held ? CardTone.warn : CardTone.plain);
}

const _outcomeWords = {
  'capped': 'Messaged enough today',
  'stopped': 'They stopped your messages',
  'limit': 'Plan’s month used',
  'off': 'Follow-ups were off',
  'stale': 'Too long ago',
  'failed': 'Could not be sent',
};

class LeftPage extends StatefulWidget {
  const LeftPage({super.key, required this.auth, required this.action, this.backLabel = 'Back', this.now});
  final Auth auth;
  final String action;
  final String backLabel;

  /// The clock (a test sets it).
  final DateTime Function()? now;

  @override
  State<LeftPage> createState() => _LeftPageState();
}

class _LeftPageState extends State<LeftPage> {
  FormLeft? _left;
  String? _error;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.getStorefrontActionLeft(id: widget.action);
      if (mounted) setState(() => (_left = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _set(PatchStorefrontActionRequest body, String done) async {
    setState(() => _busy = true);
    try {
      await widget.auth.api.patchStorefrontAction(id: widget.action, body: body);
      if (mounted) showTkToast(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _pickWait(int now) async {
    final m = await showTkPick<int>(
      context,
      title: 'Wait before the message',
      choices: [for (final w in leftWaits) (w, waitWords(w), w == 30 ? 'As most sellers do' : '')],
      value: now,
    );
    if (m == null || !mounted) return;
    await _set(PatchStorefrontActionRequest(followupWait: m), 'They are followed up ${waitWords(m)} after they leave');
  }

  /// The week, on the green: how many left, whose form it is, and of them
  /// how many were followed up and came back.
  Widget _top(BuildContext context, FormLeft d) {
    final small = tkText(size: 15, lineHeight: 1.4, color: TkPine.soft);
    Widget of(int n, String words, Color ink) => Expanded(
      child: MergeSemantics(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('$n', style: tkOpenFigure(size: 28, color: ink)),
            const SizedBox(height: 2),
            Text(words, style: small),
          ],
        ),
      ),
    );
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            spacing: 10,
            children: [Text('This week', style: small), Text(d.label, style: small)],
          ),
          const SizedBox(height: 2),
          MergeSemantics(
            child: Wrap(
              crossAxisAlignment: WrapCrossAlignment.end,
              spacing: 10,
              children: [
                Text('${d.week.left}', style: tkOpenFigure(size: 38, color: TkPine.white)),
                Padding(padding: const EdgeInsets.only(bottom: 6), child: Text('left without ordering', style: tkText(size: 17, lineHeight: 1.35, color: TkPine.soft))),
              ],
            ),
          ),
          Container(height: 1, margin: const EdgeInsets.only(top: 16, bottom: 14), color: TkPine.white.withValues(alpha: 0.16)),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [of(d.week.followed, 'Followed up', TkPine.white), const SizedBox(width: 20), of(d.week.cameBack, 'Came back', tkLookOpenPine.limeInk)],
          ),
        ],
      ),
    );
  }

  /// Too many left at once: nothing goes out until the owner says so.
  Widget _held(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          TkIcon('b-alert', size: 26, color: TkLook.of(context).orangeInk),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('Follow-ups held', style: tkText(size: 16.5, weight: 550, lineHeight: 1.35, color: t.text)),
                Text('Many left at once. No messages go out until you release them.', style: tkText(size: 15, lineHeight: 1.45, color: t.muted)),
                const SizedBox(height: 10),
                TkSmallButton(
                  label: 'Release follow-ups',
                  primary: true,
                  onPressed: _busy ? null : () => _set(const PatchStorefrontActionRequest(releaseHold: true), 'Follow-ups released'),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final d = _left;
    final now = (widget.now ?? DateTime.now)();
    final held = d?.followups.heldAt != null;
    return TkPageScreen(
      title: 'Left without ordering',
      titleSize: 30,
      backLabel: widget.backLabel,
      description:
          'People who typed their phone or email into your order form and left without sending it. Taskiem keeps only how to reach them and what they chose, for 7 days, and sends them one message, by text, email or WhatsApp, with a link to finish.',
      onRefresh: _load,
      hero: d == null ? null : Builder(builder: (context) => _top(context, d)),
      children: [
        if (_error != null) d == null ? TkNotLoaded('Who left could not be read', why: _error!, onTry: _load) : TkWrong(_error!),
        if (d == null && _error == null) const TkLoading(rows: 3, label: 'Loading who left…'),
        if (d != null) ...[
          if (held) _held(context),
          TkSection(
            title: 'People who left',
            inset: 56,
            count: d.left.isEmpty ? null : d.left.length,
            empty: 'Nobody has left this form without ordering in the last 7 days.',
            children: [
              for (final r in d.left)
                TkListRow(
                  title: rowTitle(r),
                  subLines: 4,
                  semanticsLabel: '${choiceWords(r)}, ${leftStatus(r, held).$1}',
                  sub: [
                    '${maskedContact(r.contact)} · ${whenWords(r.at.toLocal(), now)}',
                    if (r.followedUpAt != null) 'Followed up ${channelWords(r.channel)}',
                    if (r.outcome != null && r.followedUpAt == null) _outcomeWords[r.outcome] ?? '',
                  ].where((s) => s.isNotEmpty).join('\n'),
                  icon: r.contactKind == 'email' ? 'b-mail' : 'b-phone',
                  status: leftStatus(r, held).$1,
                  statusTone: leftStatus(r, held).$2,
                  stateUp: true,
                  chevron: false,
                ),
            ],
          ),
          TkSection(
            title: 'Following up',
            inset: 56,
            children: [
              TkListRow(
                title: 'Follow up people who leave',
                sub: !d.followups.on
                    ? 'Off: your form keeps nothing of them'
                    : d.followups.whatsappOptIn == true
                    ? 'One text or email; WhatsApp if asked'
                    : d.followups.whatsapp == true
                    ? 'One text, email or WhatsApp'
                    : 'One text, or email if no number',
                subLines: 3,
                icon: 'b-send',
                square: look.teal,
                chevron: false,
                titleLines: 3,
                trailing: TkSwitch(
                  label: 'Follow up people who leave',
                  on: d.followups.on,
                  onChanged: _busy
                      ? null
                      : (on) => _set(PatchStorefrontActionRequest(followupOn: on), on ? 'Follow-ups are on' : 'Follow-ups are off'),
                ),
              ),
              if (d.followups.on && d.followups.whatsappReady == true)
                TkListRow(
                  title: 'Also follow up on WhatsApp from my number',
                  sub: !d.followups.whatsappOn
                      ? 'Off: by text or email only'
                      : d.followups.whatsappOptIn == true
                      ? 'Only to buyers who tick the box on your form'
                      : 'Meta approved the message',
                  subLines: 3,
                  icon: 'b-chat',
                  square: look.lime,
                  chevron: false,
                  titleLines: 4,
                  trailing: TkSwitch(
                    label: 'Also follow up on WhatsApp from my number',
                    on: d.followups.whatsappOn,
                    onChanged: _busy
                        ? null
                        : (on) => _set(
                            PatchStorefrontActionRequest(followupWhatsapp: on),
                            on ? 'Follow-ups may go on WhatsApp' : 'Follow-ups go by text or email only',
                          ),
                  ),
                ),
              if (d.followups.on)
                TkListRow(
                  title: 'Wait before the message',
                  sub: waitWords(d.followups.waitMinutes),
                  icon: 'b-clock',
                  trailing: const TkGoes(),
                  square: look.violet,
                  semanticsLabel: 'Wait before the message: ${waitWords(d.followups.waitMinutes)}',
                  onTap: _busy ? null : () => _pickWait(d.followups.waitMinutes),
                ),
            ],
          ),
        ],
      ],
    );
  }
}

/// A hidden contact as the app writes one: "•••1234", "•••@example.com",
/// not "... 1234", which reads as cut (the review, 22 December 2026).
String maskedContact(String c) => c.replaceFirstMapped(RegExp(r'^(?:\.\.\.|…)\s*'), (_) => '•••');
