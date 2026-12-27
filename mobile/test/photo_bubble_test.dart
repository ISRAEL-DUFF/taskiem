// A photo in a chat's bubble with a customer, a person or a group
// (docs/spec/mobile-app-look.md, "A photo in a chat"): as wide as its bubble,
// what is over it and its words in the same width, the time on it when it has
// no words; one with no size kept, and one still on its way.

import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/chat/attachments.dart';
import 'package:taskiem/chat/door.dart';
import 'package:taskiem/chat/people_chat.dart';
import 'package:taskiem/chat/thread.dart' show BubbleFrame;
import 'package:taskiem/kit/kit.dart' show TkAppLook;
import 'package:taskiem/kit/photo_bubble.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

final _at = DateTime.utc(2026, 11, 12, 11, 40);

void main() {
  setUpAll(loadFonts);
  final rice = File('test/samples/rice.webp').readAsBytesSync();
  final form = File('test/samples/order-form.webp').readAsBytesSync();

  Future<void> show(WidgetTester t, {double scale = 1, Size size = const Size(360, 1090)}) async {
    t.view.physicalSize = size;
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final files = ChatFiles(
      Transport(base: 'http://localhost', token: 'x', client: MockFiles((id) => id == 'd1' ? form : rice)),
      pathOf: (m) => '/files/${m.id}',
    );
    PeopleMessage people(String id, {required bool mine, String body = 'Photo', int? w, int? h, String? status}) => PeopleMessage.fromJson({
      'id': id, 'kind': 'text', 'mine': mine, 'body': body, 'created_at': _at.toIso8601String(), 'status': ?status,
      'attachment': {'kind': 'photo', 'type': 'image/webp', 'size': 9000, 'w': ?w, 'h': ?h},
    });
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: TkAppLook(
        child: Builder(
          builder: (context) => MediaQuery(
            data: MediaQuery.of(context).copyWith(textScaler: TextScaler.linear(scale)),
            child: ColoredBox(
              color: TkTheme.tokens(context).chatIn.withValues(alpha: 0.2),
              child: ListView(
                padding: const EdgeInsets.all(12),
                children: [
                  // A customer's, with words and who wrote it.
                  DoorBubble(
                    id: 'd1', mine: true, first: true, last: true, sender: 'Funke', body: 'Fill this one for the order', at: _at, files: files, other: 'Tola',
                    stamp: StampInk(meta: TkTheme.tokens(context).chatOutMeta, builder: (c) => Text('12:40', style: tkText(size: 11, color: c))),
                    attachment: const ChatAttachment(kind: 'photo', type: 'image/webp', size: 9000, w: 546, h: 1132),
                  ),
                  const SizedBox(height: 8),
                  // A person's, read, with no words.
                  PeopleBubble(line: PeopleLine(people('p1', mine: true, w: 720, h: 480, status: 'read')), first: true, last: true, other: 'Bisi', files: files),
                  const SizedBox(height: 8),
                  // An answer, in a group, its size not kept.
                  PeopleBubble(
                    line: PeopleLine(people('p2', mine: false, body: 'These three')),
                    first: true, last: true, other: 'Bisi', files: files,
                    head: const Text('Bisi', key: ValueKey('head')),
                    quote: PeopleMessage.fromJson({'id': 'p0', 'kind': 'text', 'mine': true, 'body': 'Which ones do you want?', 'created_at': _at.toIso8601String()}),
                  ),
                  const SizedBox(height: 8),
                  // One still on its way, from this phone.
                  PeopleBubble(
                    line: PeopleLine(people('p3', mine: true), local: true, file: PickedFile(bytes: rice, name: 'rice.webp', type: 'image/webp')),
                    first: true, last: true, other: 'Bisi', files: files,
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    ));
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump(const Duration(milliseconds: 200));
    }
  }

  testWidgets('every chat: the photo fills its bubble, the time on it with no words', (t) async {
    await show(t);
    expect(t.takeException(), isNull);
    final photos = find.byType(ChatPhoto);
    expect(photos, findsNWidgets(4));
    for (var i = 0; i < 4; i++) {
      final photo = t.getRect(photos.at(i));
      expect(photo.width, closeTo(photoBubble(336) - 2 * photoEdge, 0.1));
      final bubble = t.getRect(find.ancestor(of: photos.at(i), matching: find.byType(IntrinsicWidth)).first);
      expect(bubble.width - photo.width, closeTo(2 * photoEdge, 0.1), reason: 'only a thin edge round it');
    }
    expect(find.byType(PhotoStamp), findsNWidgets(2));
    expect(find.descendant(of: find.byType(PhotoStamp), matching: find.bySemanticsLabel('Read')), findsOneWidget);
    expect(find.descendant(of: find.byType(PhotoStamp), matching: find.bySemanticsLabel('Sending')), findsOneWidget);
    expect(t.getTopLeft(find.text('Funke')).dx, t.getTopLeft(find.text('Fill this one for the order')).dx);
    expect(find.descendant(of: find.byType(BubbleFrame), matching: find.byKey(const ValueKey('head'))), findsOneWidget);
    await looks(t, 'chat-photos-people');
  });

  testWidgets('large text on a narrow phone', (t) async {
    await show(t, scale: 2, size: const Size(320, 1700));
    expect(t.takeException(), isNull);
  });
}

class MockFiles extends http.BaseClient {
  MockFiles(this.of);
  final List<int> Function(String id) of;

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async =>
      http.StreamedResponse(Stream.value(of(request.url.pathSegments.last)), 200, headers: {'content-type': 'image/webp'});
}
