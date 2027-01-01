// The Taskiem chat on You (docs/spec/personal-money.md §6, §7): the
// business's Taskiem chat screen on the person's own money, at
// /v1/me/taskiem-chat (its history, what is said, its menus and their
// close), with its live stream (/v1/me/taskiem-chat/stream, Taskiem's
// messages only) and the actions the server lists for You
// (/v1/me/chat/actions: paying, saved things, reminders). Nothing of a
// business is read: `auth.you` refuses it on the phone. "That is for a
// business" comes with a Start something button, which opens Start
// something here.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../app/prefs.dart' show Prefs;
import '../kit/mobile.dart' show tkPush;
import '../screens/start_something.dart' show StartSomethingScreen;
import 'chats.dart' show ChatsData;
import 'live.dart' show ChatLive;
import 'taskiem.dart';

class YouTaskiemScreen extends StatefulWidget {
  const YouTaskiemScreen({super.key, required this.auth, this.prefs, this.follow = true, this.now, this.app});

  /// A business app's word, from its link: shown to add, or opened.
  final String? app;

  /// The person (the chat is on `auth.you`).
  final Auth auth;
  final Prefs? prefs;

  /// Follows the live stream and asks for what is newer (off in tests).
  final bool follow;
  final DateTime Function()? now;

  @override
  State<YouTaskiemScreen> createState() => _YouTaskiemScreenState();
}

class _YouTaskiemScreenState extends State<YouTaskiemScreen> {
  late final _live = widget.follow ? ChatLive(widget.auth.you.transport) : null;
  late final _chats = ChatsData(widget.auth.you, live: _live, prefs: widget.prefs, now: widget.now);
  late final _data = TaskiemData(_chats, follow: widget.follow)..onStartSomething = _start;

  @override
  void initState() {
    super.initState();
    _live?.start();
  }

  void _start() => tkPush<void>(context, StartSomethingScreen(auth: widget.auth));

  @override
  void dispose() {
    _data.dispose();
    _live?.stop();
    _chats.dispose();
    _live?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TaskiemScreen(data: _data, app: widget.app);
}
