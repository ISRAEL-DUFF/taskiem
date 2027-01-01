// Signing in, in the open look: Taskiem's mark at the top, the title, the
// fields under it ([WayIn], which every page of the way in is drawn on).
// Two ways, as on the web (web/src/pages/Login.tsx): email and password, and
// a code sent to the person's WhatsApp or Telegram.

import 'dart:math' as math;

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter/material.dart' show InputDecoration, Material, MaterialType, TextField;
import 'package:flutter_svg/flutter_svg.dart';

import '../theme/look.dart' show TkLook;

import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart' show openInBrowser;
import '../app/phone.dart';
import '../app/passkey.dart';
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/motion.dart' show tkStill;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkQuiet;
import '../kit/open_settings.dart' show TkMiddleWords;
import '../kit/sheet.dart' show TkCta;
import '../kit/open_pages.dart' show TkSoftCta;
import '../kit/tap_area.dart';
import '../kit/way_in.dart';
import '../theme/theme.dart';

class SignInScreen extends StatefulWidget {
  const SignInScreen({super.key, this.auth, this.signup = true, this.onSignUp, this.onForgot, this.onPasskey, this.passkeys = true, this.onPhone});

  /// Back to the phone way in (the app's first screen), when it is.
  final VoidCallback? onPhone;

  /// Signing in; none in a picture of the screen alone.
  final Auth? auth;

  /// Whether self-serve signup is open (GET /v1/signup): "New to Taskiem?".
  final bool signup;
  final VoidCallback? onSignUp;

  /// Forgot password?, with what was typed in Email to start from.
  final ValueChanged<String>? onForgot;
  final VoidCallback? onPasskey;

  /// Whether the server has passkeys on (GET /v1/app/config): off, the
  /// passkey button is not offered.
  final bool passkeys;

  @override
  State<SignInScreen> createState() => _SignInScreenState();
}

class _SignInScreenState extends State<SignInScreen> {
  bool _withChat = false;

  @override
  Widget build(BuildContext context) => _withChat
      // Back to the phone way in (the web's "Use your phone number
      // instead", shown under either way).
      ? _ChatSignIn(auth: widget.auth, onBack: () => setState(() => _withChat = false), onPhone: widget.onPhone)
      : _EmailSignIn(
          auth: widget.auth,
          onChat: () => setState(() => _withChat = true),
          onForgot: widget.onForgot,
          onPasskey: widget.onPasskey,
          passkeys: widget.passkeys,
          onPhone: widget.onPhone,
          signup: widget.signup,
          onSignUp: widget.onSignUp,
        );
}

/// A sign-in or sign-up action's run: busy while it runs, its error kept to
/// show (the web's useAction).
mixin AuthActing<T extends StatefulWidget> on State<T> {
  bool busy = false;
  String? error;
  bool passkeyRequired = false;

  /// The server's answer in the words shown (its own, unless a screen has
  /// plainer ones).
  String words(ApiError e) => e.status == 429 ? tooManyWords(e.message) : sentence(e.message);

  Future<void> act(Future<void> Function() f) async {
    // Pressing a button takes the cursor out of the field, as in a browser.
    FocusManager.instance.primaryFocus?.unfocus();
    setState(() {
      busy = true;
      error = null;
      passkeyRequired = false;
    });
    try {
      await f();
    } on PasskeyCancelled {
      // Closed the phone's passkey sheet: nothing to say.
    } on ApiError catch (e) {
      error = words(e);
      passkeyRequired = e.has('passkey_required');
    } on Offline {
      error = 'You’re offline. Check your connection and try again.';
    } catch (_) {
      // Anything else (an answer the app could not read): said, never lost.
      error = 'Something went wrong. Try again.';
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }
}

class _EmailSignIn extends StatefulWidget {
  const _EmailSignIn({this.auth, this.onChat, this.onForgot, this.onPasskey, this.passkeys = true, this.onPhone, this.signup = true, this.onSignUp});
  final Auth? auth;
  final VoidCallback? onChat;
  final ValueChanged<String>? onForgot;
  final VoidCallback? onPasskey;
  final bool passkeys;

  /// To the phone way in; to the email sign-up, where it is open.
  final VoidCallback? onPhone, onSignUp;
  final bool signup;

  @override
  State<_EmailSignIn> createState() => _EmailSignInState();
}

class _EmailSignInState extends State<_EmailSignIn> with AuthActing {
  final _email = TextEditingController();
  final _password = TextEditingController();

  @override
  void dispose() {
    _email.dispose();
    _password.dispose();
    super.dispose();
  }

  void _submit() {
    final a = widget.auth;
    if (a == null || busy) return;
    act(() => a.signIn(_email.text.trim(), _password.text));
  }

  @override
  Widget build(BuildContext context) => WayIn(
    title: 'Sign in to Taskiem',
    children: [
      TkField(
        label: 'Email',
        hint: 'you@business.com',
        controller: _email,
        autofocus: true,
        keyboard: TextInputType.emailAddress,
        autofill: const [AutofillHints.username, AutofillHints.email],
      ),
      const SizedBox(height: 17),
      TkField(
        label: 'Password',
        hint: 'Your password',
        controller: _password,
        obscure: true,
        autofill: const [AutofillHints.password],
        onSubmitted: (_) => _submit(),
      ),
      WayInError(error),
      if (passkeyRequired) const Padding(padding: EdgeInsets.only(bottom: 14), child: TkQuiet('Sign in with your passkey.')),
      AuthButton(label: busy ? 'Signing in…' : 'Sign in', enabled: !busy, onTap: _submit),
      const SizedBox(height: 6),
      AuthLink(label: 'Forgot password?', onTap: widget.onForgot == null ? null : () => widget.onForgot!(_email.text.trim())),
      Builder(
        builder: (context) {
          // As drawn: a line, "or", a line.
          final line = Expanded(child: Container(height: 1, color: TkLook.of(context).line));
          return Padding(
            padding: const EdgeInsets.fromLTRB(0, 16, 0, 20),
            child: Row(
              children: [
                line,
                Padding(padding: const EdgeInsets.symmetric(horizontal: 14), child: Text('or', style: tkText(size: 14, color: TkTheme.tokens(context).muted))),
                line,
              ],
            ),
          );
        },
      ),
      // As drawn: the other ways as rounds, one filled button on the page. The
      // phone's own passkey (lib/app/passkey.dart; M4 N6); either app asks for
      // the number, and the code goes to whichever the person has.
      Wrap(
        alignment: WrapAlignment.center,
        spacing: widget.passkeys ? 34 : 40,
        runSpacing: 14,
        children: [
          if (widget.passkeys)
            _OtherWay(
              name: 'Passkey',
              label: 'Sign in with a passkey',
              onTap: widget.onPasskey ?? (widget.auth == null || busy ? null : () => act(() => signInWithPasskey(widget.auth!))),
            ),
          _OtherWay(name: 'WhatsApp', label: 'Sign in with a code on WhatsApp', onTap: widget.onChat),
          _OtherWay(name: 'Telegram', label: 'Sign in with a code on Telegram', onTap: widget.onChat),
        ],
      ),
      const SizedBox(height: 12),
      Builder(builder: (context) => ExcludeSemantics(child: Text(widget.passkeys ? 'A passkey, or a code in your chat app' : 'A code on WhatsApp or Telegram', textAlign: TextAlign.center, style: tkText(size: 15, color: TkTheme.tokens(context).muted)))),
      if (widget.onPhone != null)
        WayInOther(words: 'New to Taskiem?', label: 'Use your phone number', semantics: 'Use your phone number instead', onTap: widget.onPhone)
      else if (widget.signup)
        WayInOther(words: 'New to Taskiem?', label: 'Create an account', onTap: widget.onSignUp),
    ],
  );
}

/// Another way in, a round with its [name] under it: WhatsApp's or Telegram's
/// logo in its own colour, a passkey's key in the page's green (as drawn).
class _OtherWay extends StatelessWidget {
  const _OtherWay({required this.name, required this.label, this.onTap});
  final String name;

  /// What a screen reader hears.
  final String label;
  final VoidCallback? onTap;

  static const _wa = '<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path d="M12 3.2a8.8 8.8 0 00-7.6 13.2L3.3 20.7l4.4-1.1A8.8 8.8 0 1012 3.2z" fill="#fff"/>'
      '<path d="M9.2 7.9c.2 0 .4 0 .5.4l.7 1.6c.1.2 0 .4-.1.6l-.5.6c.6 1.2 1.6 2.2 2.8 2.8l.6-.6c.2-.2.4-.2.6-.1l1.6.7c.3.1.4.3.4.5 0 1.1-.9 1.9-2 1.9-3.2-.2-6-3-6.3-6.3 0-1.1.8-2.1 1.7-2.1z" fill="#25d366"/></svg>';
  static const _tg = '<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path d="M5 11.6l12.6-4.9c.6-.2 1.1.1.9 1l-2.1 10c-.2.7-.6.9-1.2.5l-3.2-2.4-1.6 1.5c-.2.2-.3.3-.6.3l.2-3.3 6-5.4c.3-.2-.1-.4-.4-.2l-7.4 4.7-3.2-1c-.7-.2-.7-.7.1-1z" fill="#fff"/></svg>';

  @override
  Widget build(BuildContext context) {
    final wa = name == 'WhatsApp', key = name == 'Passkey';
    return TapArea(
      child: Semantics(
        button: true,
        label: label,
        enabled: onTap != null,
        onTap: onTap,
        excludeSemantics: true,
        child: TkPress(
          onTap: onTap,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 58,
                height: 58,
                alignment: Alignment.center,
                decoration: BoxDecoration(color: key ? tkMarkGround(context) : (wa ? const Color(0xFF25D366) : const Color(0xFF2AABEE)), shape: BoxShape.circle),
                child: key ? TkIcon('b-key', size: 27, stroke: 1.9, color: TkLook.of(context).accent) : SvgPicture.string(wa ? _wa : _tg, width: 33, height: 33),
              ),
              const SizedBox(height: 9),
              Text(name, style: tkText(size: 14, weight: 550, lineHeight: 1.3, color: TkTheme.tokens(context).text)),
            ],
          ),
        ),
      ),
    );
  }
}

/// The way in's buttons: the page's own ([TkCta]), or a soft one for another
/// way ([soft]).
class AuthButton extends StatelessWidget {
  const AuthButton({super.key, required this.label, this.onTap, this.enabled = true, this.soft = false});
  final String label;
  final VoidCallback? onTap;
  final bool enabled;
  final bool soft;

  @override
  Widget build(BuildContext context) {
    final on = enabled && onTap != null;
    if (!soft) return TkCta(label: label, onTap: on ? onTap : null);
    return TkSoftCta(label: label, onTap: on ? onTap : null);
  }
}

/// Another way, or a way out, in words in the middle.
class AuthLink extends StatelessWidget {
  const AuthLink({super.key, required this.label, this.onTap});
  final String label;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => TkMiddleWords(label, onTap: onTap);
}

/// A quiet question and the words that answer it on one line ("New to
/// Taskiem? Use your phone number"); it wraps when the words are large.
class WayInOther extends StatelessWidget {
  const WayInOther({super.key, required this.words, required this.label, this.semantics, this.onTap});
  final String words, label;
  final String? semantics;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 15),
    child: Wrap(
      alignment: WrapAlignment.center,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        Text(words, style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).muted)),
        TkInWords(label: label, semantics: semantics, size: 15, room: const EdgeInsets.fromLTRB(0, 9, 8, 9), onTap: onTap),
      ],
    ),
  );
}

/// What is wrong, over the button; the same room when nothing is.
class WayInError extends StatelessWidget {
  const WayInError(this.error, {super.key});
  final String? error;

  @override
  Widget build(BuildContext context) => error == null ? const SizedBox(height: 26) : Padding(padding: const EdgeInsets.fromLTRB(0, 8, 0, 14), child: TkErrorBox(error!));
}

/// Quiet words under a field.
class WayInHint extends StatelessWidget {
  const WayInHint(this.words, {super.key, this.top = 8});
  final String words;
  final double top;

  @override
  Widget build(BuildContext context) => Padding(
    padding: EdgeInsets.only(top: top),
    child: Text(words, style: tkText(size: 14, lineHeight: 1.42, color: TkTheme.tokens(context).muted)),
  );
}

/// Something to say yes to, its tick before it.
class WayInTick extends StatelessWidget {
  const WayInTick({super.key, required this.on, this.words = '', this.label, required this.onTap});
  final bool on;
  final String words;
  final Widget? label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => TkChoiceRow(
    radio: false,
    control: TkCheckbox(checked: on, deep: true),
    label: label ?? Text(words, style: tkText(size: 15.5, lineHeight: 1.42, color: TkTheme.tokens(context).text)),
    onTap: onTap,
  );
}

/// "I agree to Taskiem's terms and privacy notice", its words opening the
/// terms ([url]) where the server gives them.
class WayInTerms extends StatelessWidget {
  const WayInTerms({super.key, required this.on, required this.url, required this.onTap});
  final bool on;
  final String? url;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final words = tkText(size: 15.5, lineHeight: 1.42, color: TkTheme.tokens(context).text);
    final link = url;
    return WayInTick(
      on: on,
      onTap: onTap,
      label: Text.rich(
        TextSpan(
          style: words,
          children: [
            const TextSpan(text: 'I agree to Taskiem\'s '),
            WidgetSpan(
              alignment: PlaceholderAlignment.baseline,
              baseline: TextBaseline.alphabetic,
              child: GestureDetector(
                onTap: link == null ? null : () => openInBrowser(Uri.parse(link)),
                child: Text('terms and privacy notice', style: words.merge(tkStandOut(TkLook.of(context).accent))),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Signing in with the chat (docs/spec/chat-sign-in.md): the phone number of
/// the person's WhatsApp or Telegram, then the six-digit code sent there.
class _ChatSignIn extends StatefulWidget {
  const _ChatSignIn({this.auth, required this.onBack, this.onPhone});
  final Auth? auth;
  final VoidCallback onBack;
  final VoidCallback? onPhone;

  @override
  State<_ChatSignIn> createState() => _ChatSignInState();
}

class _ChatSignInState extends State<_ChatSignIn> with AuthActing {
  final _phone = TextEditingController();
  final _code = TextEditingController();
  String? _sent;

  @override
  void dispose() {
    _phone.dispose();
    _code.dispose();
    super.dispose();
  }

  void _send() {
    final a = widget.auth;
    if (a == null || busy) return;
    act(() async {
      final s = await a.sendCode(_phone.text.trim());
      if (mounted) setState(() => _sent = s);
    });
  }

  void _verify() {
    final a = widget.auth;
    if (a == null || busy || _code.text.length != 6) return;
    act(() => a.signInWithCode(_phone.text.trim(), _code.text));
  }

  @override
  Widget build(BuildContext context) {
    final sent = _sent;
    return WayIn(
      small: true,
      title: sent == null ? 'Sign in with a code' : 'Enter the code',
      line: sent ?? 'We send a code to the WhatsApp or Telegram on your Taskiem account.',
      live: sent != null,
      children: [
        if (sent == null) ...[
          TkField(
            key: const ValueKey('phone'),
            label: 'Phone number',
            hint: '0803 123 4567',
            controller: _phone,
            autofocus: true,
            keyboard: TextInputType.phone,
            autofill: const [AutofillHints.telephoneNumber],
            onSubmitted: (_) => _send(),
          ),
          WayInError(error),
          AuthButton(label: busy ? 'Sending…' : 'Send me a code', enabled: !busy, onTap: _send),
          const SizedBox(height: 6),
        ] else ...[
          CodeBoxes(
            key: const ValueKey('code'),
            lined: true,
            wrong: error != null,
            controller: _code,
            onChanged: (_) => setState(() => error = null),
            onSubmitted: (_) => _verify(),
          ),
          WayInError(error),
          AuthButton(
            label: busy ? 'Signing in…' : 'Sign in',
            enabled: !busy && _code.text.length == 6,
            onTap: _verify,
          ),
          const SizedBox(height: 6),
          AuthLink(
            label: 'Send a new code',
            onTap: () => setState(() {
              _sent = null;
              _code.clear();
              error = null;
            }),
          ),
        ],
        AuthLink(label: 'Sign in with your email instead', onTap: widget.onBack),
        if (widget.onPhone != null) AuthLink(label: 'Use your phone number instead', onTap: widget.onPhone),
      ],
    );
  }
}

/// The code as drawn: six boxes, a digit in each. One field under them
/// takes the typing, a paste and the phone's offer of the code from a
/// message; read as one field, "Code". [obscure] shows a dot for each
/// digit (a PIN), and the field is read as [hint].
class CodeBoxes extends StatefulWidget {
  const CodeBoxes({super.key, required this.controller, this.onChanged, this.onSubmitted, this.length = 6, this.obscure = false, this.hint = 'Code', this.lined = false, this.wrong = false});

  /// The open look: each on a line of its own, no box round it; [wrong], the
  /// lines in red.
  final bool lined, wrong;
  final TextEditingController controller;
  final bool obscure;
  final String hint;
  final ValueChanged<String>? onChanged;
  final ValueChanged<String>? onSubmitted;
  final int length;

  @override
  State<CodeBoxes> createState() => _CodeBoxesState();
}

class _CodeBoxesState extends State<CodeBoxes> {
  final _focus = FocusNode();

  @override
  void initState() {
    super.initState();
    _focus.addListener(_redraw);
    widget.controller.addListener(_redraw);
  }

  void _redraw() => setState(() {});

  @override
  void dispose() {
    widget.controller.removeListener(_redraw);
    _focus.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final text = widget.controller.text;
    final focused = _focus.hasFocus;
    // On lines, a short code keeps its digits together, not spread over the
    // page.
    final short = widget.lined && widget.length < 6;
    final boxes = SizedBox(
      height: 54,
      child: Stack(
        children: [
          ExcludeSemantics(
            child: Row(
              children: [
                for (var i = 0; i < widget.length; i++) ...[
                  if (i > 0) SizedBox(width: short ? 14 : 8),
                  Expanded(
                    // Every box drawn as a field (tkFieldBox): no ring on
                    // the one typed in next, only its caret.
                    child: Container(
                      height: 54,
                      alignment: Alignment.center,
                      decoration: widget.lined
                          ? BoxDecoration(
                              border: Border(
                                bottom: BorderSide(
                                  color: widget.wrong ? t.danger : (focused && i == math.min(text.length, widget.length - 1) ? TkLook.of(context).accent : tkOpenEdge(context)),
                                  width: 2,
                                ),
                              ),
                            )
                          : tkFieldBox(context, radius: 12),
                      child: focused && i == text.length && !TkField.debugHideCaret
                          ? Container(width: 2, height: 26, color: t.text)
                          : Text(i < text.length ? (widget.obscure ? '•' : text[i]) : '', style: tkDisplay(size: widget.lined ? 27 : 22, weight: widget.lined ? 700 : 600, color: t.text)),
                    ),
                  ),
                ],
              ],
            ),
          ),
          Positioned.fill(
            child: Opacity(
              opacity: 0.011,
              child: Material(
                type: MaterialType.transparency,
                child: TextField(
                  controller: widget.controller,
                  focusNode: _focus,
                  autofocus: true,
                  keyboardType: TextInputType.number,
                  autofillHints: widget.obscure ? null : const [AutofillHints.oneTimeCode],
                  obscureText: widget.obscure,
                  showCursor: false,
                  enableInteractiveSelection: false,
                  onChanged: widget.onChanged,
                  onSubmitted: widget.onSubmitted,
                  style: tkText(size: 1, color: t.text),
                  decoration: InputDecoration.collapsed(hintText: widget.hint),
                  inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(widget.length)],
                ),
              ),
            ),
          ),
        ],
      ),
    );
    return short ? Align(alignment: Alignment.centerLeft, child: ConstrainedBox(constraints: BoxConstraints(maxWidth: widget.length * 72 - 14), child: boxes)) : boxes;
  }
}

/// A page of the way in, in the open look: Taskiem's mark in the middle at the
/// top, what the page is under it, then what is asked. The first page of a way
/// in has life on Taskiem over its title ([art], `TkLifeArt`); the pages after
/// it are quiet. As one step gives way to the next, the new one comes in.
class WayIn extends StatefulWidget {
  const WayIn({super.key, required this.title, this.line = 'Orders, payments and approvals for your business, in one place.', this.small = false, this.art = false, this.busy = false, this.mark, this.live = false, this.bare = false, required this.children});
  final String title;

  /// The line under the title; none when "".
  final String line;

  /// A step after a first page: its title a little smaller.
  final bool small;

  /// Life on Taskiem over the title.
  final bool art;

  /// What was typed is being sent: [art] folded for the keyboard stays so.
  final bool busy;

  /// No title at all: the page is about who it shows first (a business
  /// that takes no chats here).
  final bool bare;

  /// A round mark over the title (Check your email, Password saved): its
  /// icon.
  final String? mark;

  /// The [line] says what was just done: read out as it comes.
  final bool live;
  final List<Widget> children;

  @override
  State<WayIn> createState() => _WayInState();
}

class _WayInState extends State<WayIn> with SingleTickerProviderStateMixin {
  // One entrance, played again for each step: the fields under it are kept as
  // they are, with what is typed in them.
  late final _a = AnimationController(vsync: this, duration: const Duration(milliseconds: 340));
  late final _in = CurvedAnimation(parent: _a, curve: Tk.ease);
  final _scroll = ScrollController();

  void _enter() {
    if (tkStill(context)) {
      _a.value = 1;
    } else {
      _a.forward(from: 0);
    }
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_a.value == 0 && !_a.isAnimating) _enter();
  }

  @override
  void didUpdateWidget(WayIn old) {
    super.didUpdateWidget(old);
    if (old.title == widget.title && old.bare == widget.bare) return;
    // Another step: from its top.
    if (_scroll.hasClients) _scroll.jumpTo(0);
    _enter();
  }

  @override
  void dispose() {
    _in.dispose();
    _a.dispose();
    _scroll.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final w = widget;
    final pad = MediaQuery.paddingOf(context);
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: TkTheme.of(context).mode == TkMode.dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      child: TkAppLook(
        child: TkOpen(
          child: Builder(
            builder: (context) {
              final t = TkTheme.tokens(context);
              return ColoredBox(
                color: TkLook.of(context).ground,
                child: SingleChildScrollView(
                  controller: _scroll,
                  child: Padding(
                    padding: EdgeInsets.fromLTRB(24, math.max(44, pad.top + 20), 24, 36 + pad.bottom),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        TkWayMark(named: w.art || w.mark != null),
                        if (w.art) TkLifeArt(busy: w.busy),
                        SizedBox(height: w.mark != null ? 34 : (w.art ? 20 : 22)),
                        AnimatedBuilder(
                          animation: _in,
                          builder: (context, child) => Opacity(
                            alwaysIncludeSemantics: true,
                            opacity: _in.value.clamp(0.0, 1.0),
                            child: Transform.translate(offset: Offset(0, 10 * (1 - _in.value)), child: child),
                          ),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              if (w.mark case final mark?)
                                Padding(padding: const EdgeInsets.only(bottom: 18), child: Center(child: TkMark(mark, ink: TkLook.of(context).accent, ground: tkMarkGround(context)))),
                              if (!w.bare) ...[
                                Semantics(header: true, child: Text(w.title, textAlign: TextAlign.center, style: tkOpenType(w.title, size: w.small ? 28 : 32, lineHeight: 1.15, color: t.text))),
                                if (w.line.isNotEmpty)
                                  Padding(
                                    padding: const EdgeInsets.fromLTRB(12, 9, 12, 0),
                                    child: Semantics(liveRegion: w.live, child: Text(w.line, textAlign: TextAlign.center, style: tkText(size: 16, lineHeight: 1.45, color: t.muted))),
                                  ),
                              ],
                              const SizedBox(height: 30),
                              ...w.children,
                            ],
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              );
            },
          ),
        ),
      ),
    );
  }
}
