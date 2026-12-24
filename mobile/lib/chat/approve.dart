// Approve or Decline, confirmed (web/src/pages/ChatAlerts.tsx ApproveSheet):
// what it is, what the person was shown, a comment, and the confirmation
// its rules ask for (the phone's passkey, or a code from their
// authenticator; M4 N6); the server refuses a decision without it, and what
// it asks for is what the sheet asks next. POST /v1/approvals/{run}/{step}.

import 'dart:async';
import 'dart:math' as math;
import 'dart:math' show max;

import 'package:flutter/material.dart' show InputDecoration, Material, MaterialType, TextField;
import 'package:flutter/rendering.dart' show CustomSemanticsAction, RenderEditable;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../kit/boxes.dart';
import '../kit/forms.dart' show NairaGroups, RuneLimit;
import '../kit/kit.dart';
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart' show TkFormGroup;
import '../kit/open.dart' show TkOpen;
import '../kit/open.dart' show TkInWords;
import '../kit/sheet.dart';
import '../theme/look.dart' show TkLook;
import '../kit/tap_area.dart';
import '../theme/theme.dart';
import '../voice/voice_type.dart';
import 'alerts.dart';
import 'cards.dart' show CardPill;
import 'words.dart';

/// The approve sheet; it closes with true once decided.
/// The decision, as the sheet sends it (POST /v1/approvals/{run}/{step}):
/// approved or rejected, with its comment and the code a rule asks for.
Future<void> decideApproval(Auth auth, Approval ap, String decision, {String comment = '', String code = '', Map<String, dynamic>? passkey}) =>
    decideApprovalAt(auth, ap.runId, ap.stepId, decision, comment: comment, code: code, passkey: passkey);

/// The decision on an approval by its run and step (the Taskiem chat's
/// approval card, approval_card.dart).
Future<void> decideApprovalAt(Auth auth, String runId, String stepId, String decision, {String comment = '', String code = '', Map<String, dynamic>? passkey}) => auth.transport.send(
  'POST',
  '/v1/approvals/$runId/${Uri.encodeComponent(stepId)}',
  body: {
    'decision': decision,
    if (comment.trim().isNotEmpty) 'comment': comment.trim(),
    if (code.isNotEmpty) 'totp': code,
    'passkey': ?passkey,
  },
);

/// The phone's passkey for this decision (operation approval.decide, its
/// run, step and decision as the target).
Future<Map<String, dynamic>> approvalPasskey(Auth auth, Approval ap, String decision) =>
    passkeyProof(auth, 'approval.decide', '${ap.runId}/${ap.stepId}/$decision');

class ApproveSheet extends StatefulWidget {
  const ApproveSheet({super.key, required this.a, required this.decision, required this.auth});
  final ChatAlert a;

  /// "approved" or "rejected".
  final String decision;
  final Auth auth;

  @override
  State<ApproveSheet> createState() => _ApproveSheetState();
}

class _ApproveSheetState extends State<ApproveSheet> {
  final _comment = TextEditingController();
  final _code = TextEditingController();
  late String? _stepUp = widget.a.approval!.stepUp as String?;
  bool _busy = false;
  bool _saved = false;
  String? _error;

  /// As drawn: the authenticator's code behind a link, shown once asked
  /// for, when this phone has no passkey, or when the server asks again.
  bool _useCode = false;

  bool get _approve => widget.decision == 'approved';

  @override
  void initState() {
    super.initState();
    _code.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _comment.dispose();
    _code.dispose();
    super.dispose();
  }

  Future<void> _confirm() async {
    final ap = widget.a.approval!;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      // Asked for a confirmation and no code typed: the phone's passkey,
      // where the phone has one; else the code is what it needs.
      Map<String, dynamic>? passkey;
      if (_stepUp != null && _code.text.isEmpty) {
        if (!await passkeys.available()) {
          setState(() => (_useCode = true, _error = _stepUp == 'passkey'
              ? 'This needs your passkey, and this phone cannot use one. Decide it on the web, on a device with your passkey.'
              : 'This phone cannot use a passkey. Type a code from your authenticator app.'));
          return;
        }
        passkey = await approvalPasskey(widget.auth, ap, widget.decision);
      }
      await decideApproval(widget.auth, ap, widget.decision, comment: _comment.text, code: _code.text, passkey: passkey);
      setState(() => _saved = true);
      // The tick draws, then the sheet goes and the card with it.
      await Future<void>.delayed(const Duration(milliseconds: 1200));
      if (mounted) Navigator.of(context).pop(true);
    } on ApiError catch (e) {
      // What the server asks for now is what the sheet asks next.
      final up = e.body['step_up'];
      setState(() {
        if (up is String) (_stepUp = up, _useCode = true);
        _error = e.message;
      });
    } on PasskeyCancelled {
      // Closed the phone's passkey sheet: the decision waits.
    } on Offline {
      setState(() => _error = 'You’re offline. Try again when you’re back online.');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = widget.a;
    final ap = a.approval!;
    final w = subjectWords(ap.subject);
    final passkeyOnly = _stepUp == 'passkey';
    final rows = <(String, String)>[
      if (w.amount != null) ('Amount', w.amount!),
      if (w.to != null) ('To', w.to!),
      if (w.account != null) ('Account', w.account!),
      ...w.rest,
    ];
    final notes = <Widget>[
      if (ap.firstPayment == true) const CardPill('First payment to this account', CardTone.warn),
      if (ap.levels > 1) CardPill('Level ${ap.level} of ${ap.levels}', CardTone.plain),
      if (ap.required > 1) CardPill('${ap.approvals} of ${ap.required} approvals', CardTone.plain),
    ];
    // With a confirmation asked, the phone's passkey, or a whole code.
    final ready = !_busy && !(_stepUp != null && !passkeyOnly && _code.text.isNotEmpty && _code.text.length != 6);
    final look = TkLook.of(context);
    // In the app's own look, as drawn: what it is on cards, the first
    // payment as a warning, the code behind a link.
    return TkAppLook(child: TkSheet(
      title: _approve ? 'Approve it?' : 'Decline it?',
      overlay: _saved ? TkSavedTick(words: _approve ? 'Approved' : 'Declined') : null,
      body: TkFormBody(
        children: [
          // As drawn: who asks for what, and under it, small, from where.
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(a.who != null ? '${a.who} asks: ${a.title}' : a.title, style: tkText(size: 15.5, weight: 600, lineHeight: 1.3, color: t.text)),
              const SizedBox(height: 3),
              Text('From ${ap.workflow}. Your decision and what you were shown are recorded.', style: tkText(size: 13, lineHeight: 1.4, color: t.muted)),
            ],
          ),
          if (notes.isNotEmpty) Wrap(spacing: 6, runSpacing: 6, children: notes),
          if (rows.isNotEmpty) TkFormGroup(children: [TkLines(rows)]),
          if (ap.firstPayment == true && _approve)
            TkCallout(
              leading: TkSquare('b-alert', color: look.orange),
              title: 'First payment to this account',
              sub: 'Check the account number and name with them before you approve.',
              color: look.orange,
            ),
          TkFormGroup(
            children: [
              TkKitField(
                label: 'A comment (optional, recorded)',
                child: TkTextBox(controller: _comment, size: 15, height: 42),
              ),
            ],
          ),
          if (_stepUp != null && !passkeyOnly && _useCode)
            TkFormGroup(
              children: [
                TkKitField(
                  label: 'Or a code from your authenticator app',
                  hint: 'No passkey on this phone? Add one in Settings.',
                  child: TkTextBox(controller: _code, lines: 1, digits: 6),
                ),
              ],
            ),
          if (_error != null) TkErrorBox(_error!),
          if (_stepUp != null && !passkeyOnly && !_useCode)
            Center(
              child: TapArea(
                child: Semantics(
                  button: true,
                  label: 'Use a code from your authenticator instead',
                  onTap: () => setState(() => _useCode = true),
                  excludeSemantics: true,
                  child: GestureDetector(
                    behavior: HitTestBehavior.opaque,
                    onTap: () => setState(() => _useCode = true),
                    child: Padding(
                      padding: const EdgeInsets.symmetric(vertical: 10),
                      child: Text(
                        'Use a code from your authenticator instead',
                        style: tkText(size: 14, weight: 700, color: TkTheme.of(context).mode == TkMode.dark ? t.brandDark : t.brand),
                      ),
                    ),
                  ),
                ),
              ),
            ),
        ],
      ),
      footer: TkFootTwo(
        // `.tk-btn.ghost`: 18 px each side and its line; `.tk-cta`: 14 px.
        firstOwn: 38,
        secondOwn: 28,
        first: TkGhostButton(label: 'Not now', onTap: _busy ? null : () => Navigator.of(context).pop(false)),
        second: TkCta(
          label: _approve ? 'Approve' : 'Decline',
          danger: !_approve,
          // The passkey it asks for, on the button (as drawn).
          icon: _stepUp != null && _code.text.isEmpty ? 'fingerprint' : null,
          onTap: ready ? _confirm : null,
        ),
      ),
    ));
  }
}

/// `.tk-field textarea` / `input`: the soft filled box every field has
/// (`tkFieldBox`: no outline, nothing on focus but the caret), 17 px
/// semibold, and Chromium's resize grip in a text area's corner.
///
/// A long box (three lines or more, or a limit of 200 or more) has the
/// microphone for typing by voice in its corner (docs/spec/voice.md §31,
/// lib/voice/voice_type.dart) while voice is on; [voice] false keeps it
/// out (a reply composer, a code, pasted account numbers).
class TkTextBox extends StatefulWidget {
  const TkTextBox({
    super.key,
    required this.controller,
    this.lines = 1,
    this.digits,
    this.height = 54,
    this.size = 17,
    this.hint,
    this.money = false,
    this.decimal = false,
    this.signed = false,
    this.secret = false,
    this.secretWhat = 'password',
    this.plain = false,
    this.phone = false,
    this.email = false,
    this.theirs = false,
    this.max,
    this.enabled = true,
    this.prefix,
    this.voice = true,
    this.autofocus = false,
    this.grip = true,
    this.end,
    this.figure,
    this.bare = false,
    this.title,
  });

  /// The open look: the words a sheet is about, typed as its title would be
  /// drawn, this large (a task to give), on as many lines as they need.
  final double? title;

  /// At the box's end, beside what is typed: a short action (Saved, All of
  /// it). In the open look it sits on the field's own line.
  final Widget? end;

  /// The open look: the amount a page is about, typed this large (How
  /// much?), its thousands apart; smaller as it grows, never out of sight.
  final double? figure;

  /// The open look: no line under it (an amount on the page's green).
  final bool bare;
  final TextEditingController controller;

  /// The resize grip in a long box's corner; false where the page drew
  /// none (New order, the review of 22 December 2026).
  final bool grip;
  final int lines;

  /// Focused as it is first drawn (the next student's box, opened by Next).
  final bool autofocus;

  /// Quiet before the words ("₦"), as a money box is drawn; "@" before a
  /// name stays while it is empty.
  final String? prefix;

  /// `min-height` and the words' size: 54 and 17, or 44 and 16 in a
  /// card's form (`.tk-deal-form .tk-field input`).
  final double height;
  final double size;

  /// The words shown while it is empty (`placeholder`).
  final String? hint;

  /// A price typed (`inputmode="decimal"`).
  final bool money;

  /// A number that is no amount (a score): the decimal keypad and a money
  /// box's look, but a comma stays the comma typed, never taken for the
  /// thousands ("6,5" is six and a half).
  final bool decimal;

  /// A number that may be below nothing (`inputmode="text"` on the web):
  /// the keypad with its minus.
  final bool signed;

  /// A key (`type="password"`): hidden as typed, with the eye at its end
  /// to show it (`TkSecretEye`).
  final bool secret;

  /// What [secret] hides, for the eye's words: "Show password", "Show key".
  final String secretWhat;

  /// Pasted as it is (`autocomplete="off" spellcheck="false"`): no
  /// suggestions, no corrections.
  final bool plain;

  /// A phone number (`type="tel"`): the phone's dial pad.
  final bool phone;

  /// An email address: its keyboard, and the phone's own offered.
  final bool email;

  /// An [email] of someone else (the accountant's): your own is not offered.
  final bool theirs;

  /// `maxLength`: at most this many characters.
  final int? max;

  /// False: shown, not to be typed in (`disabled`).
  final bool enabled;

  /// Only digits, at most this many (a code).
  final int? digits;

  /// False: no typing by voice here, however long (a chat's composer keeps
  /// its own microphone for voice notes).
  final bool voice;

  /// Whether this box is one that types by voice (the rule, §31): long,
  /// and words rather than a number, a code, a key or a phone number.
  bool get long => voice && voiceTypeFits(lines: lines, max: max) && digits == null && !money && !decimal && !signed && !secret && !plain && !phone && !email;

  @override
  State<TkTextBox> createState() => _TkTextBoxState();
}

class _TkTextBoxState extends State<TkTextBox> implements TkWaitingBox {
  final _focus = FocusNode();
  final _stack = GlobalKey();
  VoiceTyper? _typer;

  /// A secret shown in clear (the eye pressed). Never kept.
  bool _shown = false;
  List<Rect> _marks = const [];
  TextRange? _marksFor;

  @override
  void initState() {
    super.initState();
    widget.controller.addListener(_typed);
    _focus.addListener(_focused);
    VoiceTyping.changes.addListener(_voiceChanged);
    if (widget.long) _typer = VoiceTyper(widget.controller)..addListener(_voiceChanged);
  }

  /// The boxes of this page or sheet, whose Save waits on this one
  /// (kit/boxes.dart): any box with a limit, or that types by voice.
  TkBoxes? _boxes;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final b = widget.max != null || widget.long ? TkBoxes.of(context) : null;
    if (!identical(b, _boxes)) {
      _boxes?.remove(this);
      _boxes = b?..add(this);
    }
  }

  @override
  int get over {
    final m = widget.max;
    return m == null ? 0 : max(0, widget.controller.text.runes.length - m);
  }

  @override
  bool get busy => (_typer?.phase ?? VoiceTypePhase.idle) != VoiceTypePhase.idle;

  @override
  Future<void> settle() async => _typer?.settle();

  @override
  void didUpdateWidget(TkTextBox old) {
    super.didUpdateWidget(old);
    if ((old.max != null || old.long) != (widget.max != null || widget.long)) {
      _boxes?.remove(this);
      _boxes = widget.max != null || widget.long ? (TkBoxes.of(context)..add(this)) : null;
    }
    if (!identical(old.controller, widget.controller)) {
      old.controller.removeListener(_typed);
      widget.controller.addListener(_typed);
      _typer?.controller = widget.controller;
    }
    if (widget.long && _typer == null) _typer = VoiceTyper(widget.controller)..addListener(_voiceChanged);
  }

  int _over = 0;
  bool _empty = true;

  /// Over the limit, or emptied: the box and the lines under it change.
  void _typed() {
    final m = widget.max;
    final over = m == null ? 0 : max(0, widget.controller.text.runes.length - m);
    final empty = widget.controller.text.isEmpty;
    if (over != _over) _boxes?.changed();
    if (over != _over || empty != _empty) setState(() => (_over = over, _empty = empty));
  }

  /// The open look draws the line under the box that is typed in.
  void _focused() {
    if (mounted && TkOpen.on(context)) setState(() {});
  }

  VoiceTypePhase _phase = VoiceTypePhase.idle;

  void _voiceChanged() {
    if (!mounted) return;
    final now = _typer?.phase ?? VoiceTypePhase.idle;
    // The words in: the caret after them, to go on typing.
    if (_phase != VoiceTypePhase.idle && now == VoiceTypePhase.idle && _typer?.typed == true) _focus.requestFocus();
    if (now != _phase) _boxes?.changed();
    _phase = now;
    setState(() {});
  }

  @override
  void dispose() {
    widget.controller.removeListener(_typed);
    VoiceTyping.changes.removeListener(_voiceChanged);
    _boxes?.remove(this);
    _typer?.dispose();
    _focus.dispose();
    super.dispose();
  }

  Future<void> _speak() async {
    final v = _typer;
    if (v == null) return;
    await v.start();
  }

  void _measureMarks() {
    final range = _typer?.mark;
    if (range == null || !mounted) return;
    RenderEditable? editable;
    void look(Element e) {
      if (editable != null) return;
      if (e is StatefulElement && e.state is EditableTextState) {
        editable = (e.state as EditableTextState).renderEditable;
        return;
      }
      e.visitChildren(look);
    }

    final stack = _stack.currentContext;
    if (stack is! Element) return;
    stack.visitChildren(look);
    final box = stack.findRenderObject();
    final ed = editable;
    if (ed == null || box is! RenderBox || !ed.attached || !box.attached) return;
    final to = ed.getTransformTo(box);
    final rects = [for (final b in ed.getBoxesForSelection(TextSelection(baseOffset: range.start, extentOffset: range.end))) MatrixUtils.transformRect(to, b.toRect())];
    setState(() => (_marks = rects, _marksFor = range));
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final area = widget.lines > 1;
    final title = TkOpen.on(context) ? widget.title : null;
    final v = _typer;
    final listening = v != null && v.phase != VoiceTypePhase.idle;
    // One box at a time: while another listens or writes, no microphone here.
    final other = VoiceTyping.active.value;
    final mic = v != null && widget.enabled && VoiceTyping.usable && !listening && (other == null || identical(other, v));
    // A secret never types by voice (`long`): the eye takes the
    // microphone's place.
    final eye = widget.secret && !area;
    final over = widget.max == null ? 0 : max(0, widget.controller.text.runes.length - widget.max!);
    if (over != _over) _boxes?.changed();
    _over = over;
    _empty = widget.controller.text.isEmpty;
    final mark = v?.mark;
    if (mark == null) {
      _marks = const [];
      _marksFor = null;
    } else if (mark != _marksFor) {
      WidgetsBinding.instance.addPostFrameCallback((_) => _measureMarks());
    }
    // Every field is drawn as the Chats search box (tkFieldBox): an outline
    // only to say it listens, or is over its limit, never for focus.
    final Color? border = listening ? look.accent : (over > 0 ? t.danger : null);
    final edge = border == null ? 1.5 : 0.0;
    if (listening && TkOpen.on(context)) {
      // The open look: what is typed stays in its box, and it listens on a
      // green panel under it. One node to a screen reader, as ever.
      final said = widget.controller.text;
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Semantics(
            customSemanticsActions: {if (v.phase == VoiceTypePhase.listening) const CustomSemanticsAction(label: 'Done'): () => unawaited(v.finish())},
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (said.trim().isNotEmpty)
                  Container(
                    constraints: const BoxConstraints(minHeight: 48),
                    padding: const EdgeInsets.fromLTRB(0, 6, 0, 10.5),
                    alignment: Alignment.centerLeft,
                    decoration: widget.bare ? null : tkFieldLine(context, on: true),
                    child: Text(said, style: title != null ? tkOpenType(said, size: title, lineHeight: 1.25, color: t.text) : tkText(size: area ? widget.size : 19, weight: 550, lineHeight: 1.4, color: t.text)),
                  ),
                Padding(padding: const EdgeInsets.only(top: 14), child: VoiceTypeListening(typer: v, size: widget.size)),
              ],
            ),
          ),
          VoiceTypeLines(typer: v, how: false, over: over),
        ],
      );
    }
    final open = TkOpen.on(context);
    final figure = open ? widget.figure : null;
    TextStyle words(double size) => !open
        ? tkText(size: size, weight: 600, lineHeight: 1.5, color: t.text)
        : title != null
        ? tkOpenType(widget.controller.text, size: size, lineHeight: 1.25, color: t.text)
        : figure != null
        ? tkDisplay(size: size, weight: 700, lineHeight: 1.15, color: t.text)
        : tkText(size: size, weight: widget.money || widget.decimal ? 650 : 550, lineHeight: 1.4, color: t.text);
    Widget typed(double size) => Material(
      type: MaterialType.transparency,
      child: _Prefixed(prefix: widget.prefix, style: open ? words(size).copyWith(color: look.accent) : tkText(size: size, weight: 600, lineHeight: 1.5, color: t.muted), close: open, empty: open && widget.prefix != '@' && RegExp('[A-Za-z]').hasMatch(widget.hint ?? '') ? widget.controller : null, child: TextField(
        controller: widget.controller,
        enabled: widget.enabled,
        focusNode: _focus,
        autofocus: widget.autofocus,
        minLines: widget.lines,
        maxLines: area || title != null ? null : 1,
        textInputAction: title != null ? TextInputAction.done : null,
        obscureText: widget.secret && !area && !_shown,
        autocorrect: !(widget.secret || widget.plain || widget.email),
        enableSuggestions: !(widget.secret || widget.plain || widget.email),
        keyboardType: widget.digits != null
            ? TextInputType.number
            : widget.phone
            ? TextInputType.phone
            : widget.email
            ? TextInputType.emailAddress
            : widget.signed
            ? const TextInputType.numberWithOptions(decimal: true, signed: true)
            : widget.money || widget.decimal
            ? const TextInputType.numberWithOptions(decimal: true)
            : (area ? TextInputType.multiline : TextInputType.text),
        autofillHints: widget.digits != null ? const [AutofillHints.oneTimeCode] : (widget.email && !widget.theirs ? const [AutofillHints.email] : null),
        inputFormatters: [
          if (widget.digits != null) ...[FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(widget.digits)],
          // A name in the large type wraps, but is one line: a line break
          // pasted in is a space.
          if (title != null && !area) FilteringTextInputFormatter.deny(RegExp(r'\s*[\r\n]+\s*'), replacementString: ' '),
          if (widget.max != null) RuneLimit(widget.max!),
          if (open && widget.money) NairaGroups(),
        ],
        cursorColor: open ? look.on : t.text,
        cursorWidth: figure != null ? 2.5 : 2,
        showCursor: !TkField.debugHideCaret,
        style: words(size),
        decoration: InputDecoration.collapsed(
          hintText: widget.hint,
          // Quieter than what is typed, and no larger than its label asks.
          // A large figure's hint as large, faint: it stands where the
          // figure will.
          hintStyle: figure != null || title != null ? words(size).copyWith(color: t.muted.withValues(alpha: 0.55)) : tkFieldHint(context, words(open ? math.min(size, 17) : size)),
        ),
      )),
    );
    final field = figure == null
        ? typed(open && title != null ? title : (open && !area ? 19 : widget.size))
        : ValueListenableBuilder(
            valueListenable: widget.controller,
            builder: (context, v, _) => LayoutBuilder(
              builder: (context, box) {
                final all = '${widget.prefix ?? ''}${v.text.isEmpty ? widget.hint ?? '' : v.text}';
                final p = TextPainter(text: TextSpan(text: all, style: words(figure)), textDirection: TextDirection.ltr, textScaler: MediaQuery.textScalerOf(context), maxLines: 1)..layout();
                final fits = (box.maxWidth - 8) / p.width;
                // The line keeps its height as the figure shrinks.
                final tall = p.height;
                p.dispose();
                return ConstrainedBox(constraints: BoxConstraints(minHeight: tall), child: Align(alignment: Alignment.centerLeft, heightFactor: 1, child: typed(figure * fits.clamp(math.min(1.0, 18 / MediaQuery.textScalerOf(context).scale(figure)), 1.0))));
              },
            ),
          );
    final at = widget.end;
    final acts = at is TkInWords && at.onTap != null;
    final box = TapField(
      child: Semantics(
        // The box is one node: typing by voice is its action.
        // So is what its words at the end do (Check the account): the field
        // is one node, and its own press is the field's.
        customSemanticsActions: v == null && !(open && acts)
            ? null
            : {
                if (open && acts) CustomSemanticsAction(label: at.semantics ?? at.label): at.onTap!,
                if (v != null && mic) const CustomSemanticsAction(label: 'Type by voice'): () => unawaited(_speak()),
                if (v != null && v.phase == VoiceTypePhase.listening) const CustomSemanticsAction(label: 'Done'): () => unawaited(v.finish()),
                if (v != null && v.typed) const CustomSemanticsAction(label: 'Take out the words typed by voice'): v.takeOut,
              },
        child: Container(
          constraints: BoxConstraints(minHeight: open ? 48 : widget.height),
          // Where the words sat inside the outline it had: the same place,
          // the outline drawn only while it listens or is over its limit.
          padding: open ? EdgeInsets.fromLTRB(0, 6, 0, widget.bare ? 6 : (_focus.hasFocus || border != null ? 10.5 : 11)) : EdgeInsets.fromLTRB(
            (listening ? 12 : 16) + edge,
            (area || listening ? (listening ? 12 : 14) : 0) + edge,
            (listening ? 12 : (eye ? 4 : 16)) + edge,
            (area || listening ? (listening ? 12 : 14) : 0) + edge,
          ),
          alignment: Alignment.centerLeft,
          decoration: open
              ? (widget.bare ? null : tkFieldLine(context, on: _focus.hasFocus, ink: border))
              : border == null ? tkFieldBox(context) : tkFieldBox(context).copyWith(border: Border.all(color: border, width: 1.5)),
          child: listening
              ? VoiceTypeListening(typer: v, size: widget.size)
              : _WithEnd(end: open ? widget.end : null, gap: 12, child: Stack(
                  key: _stack,
                  clipBehavior: Clip.none,
                  children: [
                    if (_marks.isNotEmpty) Positioned.fill(child: IgnorePointer(child: CustomPaint(painter: VoiceTypeMarks(_marks, look.chipOn)))),
                    Padding(
                      padding: EdgeInsets.only(right: mic && !area ? 30 : 0, bottom: mic && area ? 26 : 0),
                      child: eye
                          ? Row(children: [
                              Expanded(child: field),
                              TkSecretEye(what: widget.secretWhat, shown: _shown, onTap: () => setState(() => _shown = !_shown)),
                            ])
                          : field,
                    ),
                    if (mic && area)
                      Positioned(right: -8, bottom: -6, child: VoiceTypeMic(onTap: () => unawaited(_speak())))
                    else if (mic)
                      Positioned(right: -10, top: 0, bottom: 0, child: Center(child: VoiceTypeMic(onTap: () => unawaited(_speak()))))
                    else if (area && widget.grip)
                      Positioned(
                        right: -14,
                        bottom: -12,
                        child: CustomPaint(size: const Size(9, 9), painter: _Grip(t.muted)),
                      ),
                  ],
                )),
        ),
      ),
    );
    final row = _WithEnd(end: open ? null : widget.end, gap: 8, child: box);
    if (v == null && over == 0) return row;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        row,
        VoiceTypeLines(typer: v, how: mic && _focus.hasFocus && _empty, over: over),
      ],
    );
  }
}

/// What a text box holds beside its words, at the end.
class _WithEnd extends StatelessWidget {
  const _WithEnd({required this.end, required this.gap, required this.child});
  final Widget? end;
  final double gap;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    if (end == null) return child;
    // Larger text: under what is typed, which keeps its line.
    if (TkOpen.on(context) && MediaQuery.textScalerOf(context).scale(10) > 15) {
      return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [child, Align(alignment: Alignment.centerRight, child: end)]);
    }
    return Row(children: [Expanded(child: child), SizedBox(width: gap), end!]);
  }
}

/// A text box's field with its quiet prefix ("₦") before it, when it has one.
class _Prefixed extends StatelessWidget {
  const _Prefixed({required this.prefix, required this.style, required this.child, this.close = false, this.empty});

  /// What is typed, where the box says words while it is empty (None set):
  /// no ₦ before those.
  final TextEditingController? empty;

  /// Right against what is typed, as an amount is written (the open look).
  final bool close;
  final String? prefix;
  final TextStyle style;
  final Widget child;

  @override
  Widget build(BuildContext context) => prefix == null
      ? child
      : Row(
          children: [
            ExcludeSemantics(
              child: empty == null
                  ? Text(close ? prefix! : '${prefix!} ', style: style)
                  : ValueListenableBuilder(valueListenable: empty!, builder: (_, v, _) => Text(v.text.isEmpty ? '' : prefix!, style: style)),
            ),
            Expanded(child: child),
          ],
        );
}

/// Chromium's resize grip: two short diagonal strokes.
class _Grip extends CustomPainter {
  _Grip(this.ink);
  final Color ink;

  @override
  void paint(Canvas canvas, Size size) {
    final p = Paint()
      ..color = ink.withValues(alpha: 0.7)
      ..strokeWidth = 1;
    canvas.drawLine(Offset(size.width, 0), Offset(0, size.height), p);
    canvas.drawLine(Offset(size.width, size.height * 0.5), Offset(size.width * 0.5, size.height), p);
  }

  @override
  bool shouldRepaint(_Grip old) => old.ink != ink;
}
