// Someone at Taskiem asking to look inside the business
// (docs/operator-console.md#look-inside): the owner's yes and no, what was
// opened, and ending it.

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/applinks.dart' show appPageOf;
import 'package:taskiem/app/config.dart' show taskiemUrl;
import 'package:taskiem/app/route.dart';
import 'package:taskiem/chat/support_access.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'people_test.dart' show Api, answer, at, drain, phone, press, settle;
import 'support.dart' show loadFonts;

Map<String, Object?> access(String id, {String part = 'orders', String state = 'asked', String by = 'Tola', String reason = 'Order T10032: you asked us why it was not sent.', String? endedBy, List<String> looks = const []}) => {
  'id': id, 'by': by, 'part': part, 'reason': reason, 'state': state, 'mine': false,
  'asked_at': '2026-11-17T08:00:00Z', 'lapses_at': '2026-11-20T08:00:00Z',
  'decided_at': state == 'asked' ? null : '2026-11-17T09:00:00Z', 'ends_at': state == 'open' || state == 'ended' ? '2026-11-18T09:00:00Z' : null,
  'ended_at': endedBy == null ? null : '2026-11-17T12:00:00Z', 'ended_by': endedBy,
  'looks': [for (final l in looks) {'at': '2026-11-17T09:30:00Z', 'item': l}], 'looks_count': looks.length,
};

void main() {
  setUpAll(loadFonts);

  test('the link of the notification opens it', () {
    expect(appPageOf(Uri.parse('$taskiemUrl/support-access')), '/support-access');
    expect(routeOf('/support-access').screen, RouteScreen.supportAccess);
  });

  Future<void> show(WidgetTester t, Api api, {List<String> roles = const ['owner']}) async {
    final auth = api.auth();
    auth.me = Me.fromJson({'tenant_id': 't1', 'tenant_name': 'Ada Kitchen', 'auth_method': 'password', 'permissions': <String>[], 'roles': roles});
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SupportAccessScreen(auth: auth, now: () => at)));
    await settle(t);
  }

  testWidgets('an owner allows it, sees what was opened, and ends it', (t) async {
    phone(t, 900);
    final api = Api();
    final sent = <String>[];
    var first = access('a1');
    final past = [
      access('a2', part: 'messages', state: 'ended', endedBy: 'staff', reason: 'A customer said she never got your answer.', looks: ['m1', '']),
      access('a3', part: 'money', state: 'refused', reason: 'Invoice 14 looks unpaid.'),
    ];
    api.routes['GET /v1/support-access'] = (_) => {'access': [first, ...past]};
    api.routes['POST /v1/support-access/a1/allow'] = (r) {
      sent.add('${r.url.path}?${r.url.query}');
      return first = access('a1', state: 'open', looks: ['T10032', '']);
    };
    api.routes['POST /v1/support-access/a1/end'] = (r) {
      sent.add(r.url.path);
      return first = access('a1', state: 'ended', endedBy: 'owner', looks: ['T10032', '']);
    };
    await show(t, api);
    expect(find.text('Answer'), findsOneWidget);
    await looks(t, 'support-access');
    await press(t, find.byKey(const ValueKey('access a1')));
    expect(find.text('Asked by Tola at Taskiem'), findsOneWidget);
    await looks(t, 'support-access-asked');
    await press(t, find.text('Allow for 24 hours'));
    expect(sent, ['/v1/support-access/a1/allow?from=app']);
    expect(find.text('2 things were opened'), findsOneWidget);
    expect(find.text('T10032'), findsOneWidget);
    await looks(t, 'support-access-open');
    await press(t, find.text('End it now'));
    expect(sent.last, '/v1/support-access/a1/end');
    expect(find.text('End it now'), findsNothing);
    expect(find.textContaining('An owner ended it'), findsOneWidget);
    await drain(t);
  });

  testWidgets('one answered already says so, and shows how it stands', (t) async {
    phone(t, 900);
    final api = Api();
    var first = access('a1');
    api.routes['GET /v1/support-access'] = (_) => {'access': [first]};
    api.routes['POST /v1/support-access/a1/refuse'] = (_) {
      first = access('a1', state: 'withdrawn');
      return answer({'error': 'this was answered already, or is over'}, 409);
    };
    await show(t, api);
    await press(t, find.byKey(const ValueKey('access a1')));
    await press(t, find.text('No'));
    expect(find.textContaining('answered already'), findsOneWidget);
    expect(find.text('Allow for 24 hours'), findsNothing);
    await drain(t);
  });

  testWidgets('nobody asked; and someone who is not an owner', (t) async {
    phone(t, 800);
    final api = Api();
    api.routes['GET /v1/support-access'] = (_) => {'access': <Object?>[]};
    await show(t, api);
    expect(find.text('Nobody has asked'), findsOneWidget);
    await looks(t, 'support-access-none');
    api.routes.remove('GET /v1/support-access');
    await t.pumpWidget(const SizedBox());
    await show(t, api, roles: ['admin']);
    expect(find.text('For owners'), findsOneWidget);
    await drain(t);
  });
}
