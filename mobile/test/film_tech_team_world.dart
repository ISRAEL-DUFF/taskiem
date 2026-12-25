// The stand-in server and phones for the Techline Gadgets film `gadgets-tasks-and-handover`
// (Episode 6): Ikenna's chat (the owner) and Maryam's chat (staff, a shift
// manager, so the Handover tool is hers), on one set of answers: the tasks
// given and done, and the shift's totals for the handover. Same set-up as
// film_tech_ep45_world.dart (fixture chat-tools), with the signed-in person
// changeable. Not a test.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film_tech_ep45_world.dart';
import 'support.dart';

class TechTeamWorld extends TechWorld {
  /// Whose phone: 'ikenna' (gives tasks) or 'maryam' (does them).
  String viewer = 'ikenna';
  final tasks = <Map<String, dynamic>>[];

  @override
  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    if (req.method == 'GET') {
      if (p == '/v1/staff/tasks') {
        final all = req.url.queryParameters['all'] == 'true';
        return ok({
          'give': viewer == 'ikenna',
          'people': [
            {'id': 'U1', 'name': 'Ikenna Nwachukwu', 'roles': ['owner']},
            {'id': 'U2', 'name': 'Maryam', 'roles': ['shift_manager']},
          ],
          'tasks': [
            for (final x in tasks)
              if (all || (viewer == 'maryam' ? x['to_user'] == 'U2' : x['to_user'] == 'U1')) x,
          ],
          'repeats': <Object>[],
        });
      }
      if (p == '/v1/chat-handover') {
        return ok({
          'day': '2026-11-12',
          'sales': {
            'total_kobo': 42850000,
            'count': 11,
            'by_how': {'cash': 18600000, 'transfer': 24250000},
            'waiting': 0,
          },
          'low': ['Nova X5, 128 GB, Blue'],
        });
      }
      return super.answer(req);
    }
    if (p == '/v1/staff/tasks') {
      final b = jsonDecode(req.body) as Map<String, dynamic>;
      sent.add('POST $p ${req.body}');
      tasks.add({
        'id': 'T1',
        'what': b['what'],
        'given_by': 'U1',
        'giver': 'Ikenna',
        'to_user': b['to_user'],
        'person': 'Maryam',
        'photo': false,
        'state': 'open',
        'created_at': '2026-11-12T12:00:00Z',
        'late': false,
      });
      return ok({'id': 'T1'});
    }
    if (p == '/v1/staff/tasks/T1/done') {
      sent.add('POST $p');
      tasks.first
        ..['state'] = 'done'
        ..['done_at'] = '2026-11-12T12:30:00Z';
      return ok({});
    }
    if (p == '/v1/chat-handover') sent.add('POST $p ${req.body}');
    return super.answer(req);
  }
}

/// The Taskiem chat of Techline Gadgets as Ikenna (the owner) has it, or as Maryam
/// (staff, a shift manager) has it, on [world].
Future<ChatsData> openTechChatAs(WidgetTester t, TechWorld world, {bool maryam = false}) async {
  await t.pumpWidget(const SizedBox());
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final f = Fixture('chat-tools');
  final prefs = Prefs(MemoryKeyStore());
  await t.runAsync(prefs.load);
  final auth = f.auth(also: world.answer);
  final me = f.json('/v1/me');
  me['tenant_name'] = 'Techline Gadgets';
  (me['user'] as Map)
    ..['name'] = maryam ? 'Maryam' : 'Ikenna Nwachukwu'
    ..['email'] = maryam ? 'maryam@techline.example' : 'ikenna@techline.example';
  if (maryam) {
    me['roles'] = ['shift_manager'];
    me['permissions'] = [
      for (final x in (me['permissions'] as List)) if (x != 'member.manage' && x != 'workflow.edit') x,
    ];
  }
  auth.me = Me.fromJson(me);
  final chats = ChatsData(auth, now: () => f.at, prefs: prefs)..load();
  await t.pumpWidget(
    TaskiemApp(
      mode: TkMode.light,
      home: TaskiemScreen(data: TaskiemData(chats, follow: false)),
    ),
  );
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
    await t.pump();
  }
  await t.pump(const Duration(seconds: 1));
  return chats;
}
