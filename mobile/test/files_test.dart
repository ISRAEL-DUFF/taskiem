// Sending photos, PDFs and voice notes, as a person does: chosen from the
// clip's menu, waiting for a caption, sent (a multipart form with the
// client id, shown at once with a clock); a voice note held and released
// (sent at once) or tapped (kept for Done, then sent with a caption); a
// microphone the phone refuses.

import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/material.dart' show TextField;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/attachments.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/composer.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/file_card.dart' show PdfViewerScreen, pdfPages;
import 'package:taskiem/chat/quote.dart' show QuotePanel;
import 'package:taskiem/kit/photo_bubble.dart' show PhotoStamp;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

const _link = '828e255f-dc0f-4dd3-bb19-0ba2764778d3';

class _Pickers extends Pickers {
  _Pickers(this.photoBytes);
  final Uint8List photoBytes;
  @override
  Future<PickedFile?> photo({double? side}) async => PickedFile(bytes: photoBytes, name: 'tomatoes.jpg', type: 'image/jpeg');
  @override
  Future<PickedFile?> document() async => PickedFile(bytes: Uint8List.fromList(utf8.encode('%PDF-1.4 x')), name: 'List.pdf', type: 'application/pdf');
}

class _Recorder extends Recorder {
  _Recorder({this.allowed = true});
  final bool allowed;
  bool on = false;
  @override
  Future<bool> start() async => on = allowed;
  @override
  Future<PickedFile?> stop({required bool keep}) async {
    on = false;
    return keep ? PickedFile(bytes: Uint8List.fromList(List.filled(2048, 1)), name: 'Voice note.m4a', type: 'audio/mp4') : null;
  }
}

/// The phone's microphone, its start held until [go] (a slow phone, the
/// microphone question showing).
class _SlowRecorder extends Recorder {
  final go = Completer<void>();
  bool ended = false;
  @override
  Future<bool> mayRecord() async => true;
  @override
  Future<String> place() async => '/tmp/voice.m4a';
  @override
  Future<void> begin(String path) => go.future;
  @override
  Future<String?> end() async {
    ended = true;
    return path;
  }

  String get path => '/tmp/voice.m4a';
  @override
  Future<Uint8List?> take(String path, {required bool keep}) async => keep ? Uint8List.fromList(List.filled(2048, 1)) : null;
}

/// What the stand-in server was sent: each upload's fields and file.
class _Sent {
  final uploads = <({Map<String, String> fields, String filename, String type, int size})>[];
  final gate = <Completer<void>>[];
}

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
  }

  Future<(_Sent, ConversationData)> open(WidgetTester t, {Recorder? recorder, bool hold = false, Future<http.Response?> Function(http.Request req)? also}) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-files');
    final sent = _Sent();
    final chats = ChatsData(
      f.auth(also: (req) async {
        final own = await also?.call(req);
        if (own != null) return own;
        if (req.method == 'POST' && req.url.path == '/v1/link-chats/$_link/files') {
          final m = await _multipart(req);
          sent.uploads.add(m);
          if (hold) {
            final c = Completer<void>();
            sent.gate.add(c);
            await c.future;
          }
          final kind = m.type.startsWith('image/') ? 'photo' : m.type.startsWith('audio/') ? 'voice' : 'file';
          return http.Response(
            jsonEncode({
              'message': {
                'id': 'm-${sent.uploads.length}',
                'link': _link,
                'mine': true,
                'kind': 'text',
                if ((m.fields['text'] ?? '').isNotEmpty) 'body': m.fields['text'],
                'attachment': {'kind': kind, 'type': m.type, 'size': m.size, 'name': m.filename},
                'created_at': f.at.toIso8601String(),
              },
            }),
            201,
          );
        }
        if (req.method == 'POST') return http.Response('{}', 200);
        return null;
      }),
      now: () => f.at,
    )..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == _link);
    final data = ConversationData(chats, conv, follow: false);
    final photo = File('test/parity/fixtures/chat-files/025.img').readAsBytesSync();
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: ConversationScreen(data: data, pickers: _Pickers(photo), recorder: recorder ?? _Recorder()),
    ));
    await settle(t);
    return (sent, data);
  }

  testWidgets('G5: a photo they sent opens full size, and closes', (t) async {
    await open(t);
    final photo = find.bySemanticsLabel(RegExp(r'^Photo from '));
    await t.ensureVisible(photo.first);
    await t.pumpAndSettle();
    await t.tap(photo.first);
    await t.pumpAndSettle();
    expect(find.byType(InteractiveViewer), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Close'));
    await t.pumpAndSettle();
    expect(find.byType(InteractiveViewer), findsNothing);
  });

  testWidgets('G5: a PDF opens in Taskiem\'s viewer, from the file fetched once', (t) async {
    final was = pdfPages;
    pdfPages = (bytes, name, onPage) => Text(utf8.decode(bytes));
    addTearDown(() => pdfPages = was);
    var down = true;
    await open(
      t,
      also: (req) async => req.method == 'GET' && req.url.path.startsWith('/v1/link-chats/$_link/files/') && !req.url.queryParameters.containsKey('preview')
          ? (down ? http.Response('{"error":"not found"}', 404) : http.Response.bytes(utf8.encode('%PDF-1.4 the list'), 200))
          : null,
    );
    final pdf = find.bySemanticsLabel(RegExp(r'^Price list November\.pdf, '));
    await t.ensureVisible(pdf);
    await t.pumpAndSettle();
    await t.tap(pdf);
    await settle(t);
    expect(find.byType(PdfViewerScreen), findsNothing);
    expect(find.text('The file didn\'t load. Try again.'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();
    down = false;
    await t.tap(pdf);
    for (var i = 0; i < 40 && find.byType(PdfViewerScreen).evaluate().isEmpty; i++) {
      await settle(t);
    }
    expect(find.byType(PdfViewerScreen), findsOneWidget);
    expect(find.text('%PDF-1.4 the list'), findsOneWidget);
  });

  testWidgets('the camera folds away while there are words, Attach sliding into its place, and comes back', (t) async {
    await open(t, hold: true);
    double boxWidth() => t.getSize(find.byType(EditableText)).width;
    double attachX() => t.getCenter(find.bySemanticsLabel('Attach')).dx;
    expect(find.bySemanticsLabel('Take a photo'), findsOneWidget);
    final (box, attach) = (boxWidth(), attachX());
    await t.enterText(find.byType(EditableText), 'Good');
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel('Take a photo'), findsNothing, reason: 'folded: neither pressed nor heard');
    expect(attachX(), greaterThan(attach + 30), reason: "Attach slides into the camera's place");
    expect(boxWidth(), greaterThan(box + 30), reason: 'the box takes the room');
    await t.enterText(find.byType(EditableText), '');
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel('Take a photo'), findsOneWidget);
    expect(attachX(), attach);
    expect(boxWidth(), box);
  });

  testWidgets('a photo from the clip waits for its caption, then goes with it and the client id', (t) async {
    final (sent, data) = await open(t, hold: true);
    await t.tap(find.bySemanticsLabel('Attach'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Photo'));
    await settle(t);
    expect(find.text('Photo: tomatoes.jpg · 13 KB'), findsOneWidget);
    expect(find.bySemanticsLabel('Take a photo'), findsNothing, reason: 'the camera goes while a file waits');
    await t.enterText(find.byType(EditableText), 'For the soup');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    expect(find.text('Photo: tomatoes.jpg · 13 KB'), findsNothing);
    expect(find.bySemanticsLabel('Sending'), findsOneWidget, reason: 'shown at once, with a clock');
    expect(sent.uploads.single.fields['text'], 'For the soup');
    expect(sent.uploads.single.fields['client_id'], isNotEmpty);
    expect(sent.uploads.single.type, 'image/jpeg');
    sent.gate.single.complete();
    await settle(t);
    expect(find.bySemanticsLabel('Sending'), findsNothing);
    expect(data.messages!.last.attachment!.kind, 'photo');
    expect(find.bySemanticsLabel('Your photo'), findsWidgets);
  });

  testWidgets('a PDF from the clip goes as a file', (t) async {
    final (sent, _) = await open(t);
    await t.tap(find.bySemanticsLabel('Attach'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Document'));
    await settle(t);
    expect(find.text('List.pdf'), findsOneWidget);
    expect(find.text('PDF · 10 B'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    expect(sent.uploads.single.type, 'application/pdf');
    expect(sent.uploads.single.filename, 'List.pdf');
  });

  testWidgets('a voice note held and released goes at once', (t) async {
    final rec = _Recorder();
    final (sent, _) = await open(t, recorder: rec);
    final mic = find.bySemanticsLabel('Record a voice note');
    final g = await t.startGesture(t.getCenter(mic));
    await settle(t);
    expect(rec.on, isTrue);
    expect(find.textContaining('release to send,\nslide left to cancel', findRichText: true), findsOneWidget);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 450)));
    await g.up();
    await settle(t);
    expect(sent.uploads.single.type, 'audio/mp4');
    expect(sent.uploads.single.fields.containsKey('text'), isFalse);
  });

  testWidgets('a voice note let go before the microphone has started: nothing sent, nothing left recording', (t) async {
    final rec = _SlowRecorder();
    final (sent, _) = await open(t, recorder: rec);
    final g = await t.startGesture(t.getCenter(find.bySemanticsLabel('Record a voice note')));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 450)));
    await g.up();
    await settle(t);
    rec.go.complete();
    await settle(t);
    expect(sent.uploads, isEmpty);
    expect(rec.ended, isTrue, reason: 'the microphone stopped once it had started');
    expect(find.text('Recording 0:00', findRichText: true), findsNothing);
    expect(find.bySemanticsLabel('Record a voice note'), findsOneWidget);
  });

  testWidgets('a voice note held and slid left is thrown away', (t) async {
    final rec = _Recorder();
    final (sent, _) = await open(t, recorder: rec);
    final g = await t.startGesture(t.getCenter(find.bySemanticsLabel('Record a voice note')));
    await settle(t);
    await g.moveBy(const Offset(-100, 0));
    await settle(t);
    await g.up();
    await settle(t);
    expect(rec.on, isFalse);
    expect(sent.uploads, isEmpty);
    expect(find.bySemanticsLabel('Record a voice note'), findsOneWidget);
  });

  testWidgets('a voice note tapped records until Done, then waits for its caption', (t) async {
    final (sent, _) = await open(t);
    await t.tap(find.bySemanticsLabel('Record a voice note'));
    await settle(t);
    expect(find.text('Recording 0:00', findRichText: true), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Done'));
    await settle(t);
    expect(find.text('Voice note · 2 KB'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    expect(sent.uploads.single.type, 'audio/mp4');
  });

  testWidgets('recording: the bars live beside the time; Cancel leaves nothing', (t) async {
    final rec = _Recorder();
    final (sent, _) = await open(t, recorder: rec);
    await t.tap(find.bySemanticsLabel('Record a voice note'));
    await settle(t);
    await t.pump(const Duration(milliseconds: 700)); // the box as wide as it gets
    expect(find.byType(LiveBars), findsOneWidget);
    expect(find.text('Cancel'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Cancel the voice note'));
    await settle(t);
    await t.pump(const Duration(milliseconds: 700));
    await t.pump();
    expect(rec.on, isFalse);
    expect(sent.uploads, isEmpty);
    expect(find.byType(LiveBars), findsNothing);
    expect(find.textContaining('Voice note ·'), findsNothing);
    expect(find.bySemanticsLabel('Record a voice note'), findsOneWidget);
  });

  testWidgets('a microphone the phone refuses says so', (t) async {
    await open(t, recorder: _Recorder(allowed: false));
    await t.tap(find.bySemanticsLabel('Record a voice note'));
    await settle(t);
    expect(find.textContaining('may not use your microphone'), findsOneWidget);
    expect(find.text('Recording 0:00', findRichText: true), findsNothing);
  });

  test('what may be sent', () {
    PickedFile f(String type, int size) => PickedFile(bytes: Uint8List(size), name: 'x', type: type);
    expect(fileProblem(f('image/jpeg', 10)), isNull);
    expect(fileProblem(f('audio/mp4', 10)), isNull);
    expect(fileProblem(f('application/pdf', 10)), isNull);
    expect(fileProblem(f('image/gif', 10)), contains('Taskiem can send photos, voice notes, PDFs'));
    expect(fileProblem(f('image/jpeg', 11 * 1024 * 1024)), contains('larger than 10 MB'));
    expect(fileProblem(f('application/pdf', 11 * 1024 * 1024)), isNull);
    expect(fileProblem(f('application/pdf', 26 * 1024 * 1024)), contains('larger than 25 MB'));
    expect(fileSize(13050), '13 KB');
    expect(fileSize(1500000), '1.4 MB');
    expect(fileSize(10), '1 KB');
  });

  testWidgets('the message box: its tools inside it; a quoted message on its panel, in the box and in the bubble, a photo with its picture', (t) async {
    final rice = File('test/samples/rice.webp').readAsBytesSync();
    const long = 'No, the 100k left is for coming back. I sent this to you as evidence';
    const photo = {'kind': 'photo', 'type': 'image/webp', 'size': 90000, 'name': 'rice.webp', 'w': 720, 'h': 480};
    Map<String, dynamic> msg(String id, bool mine, int min, {String? body, bool pic = false, Map<String, dynamic>? reply}) => {
      'id': id, 'link': _link, 'mine': mine, 'kind': 'text', 'body': ?body, 'sender_name': mine ? 'Ada' : 'Funke', 'reply': ?reply,
      if (pic) 'attachment': photo,
      if (mine) 'read_at': '2026-11-11T12:58:00Z',
      'created_at': '2026-11-11T12:$min:00Z',
    };
    final asked = <String>[];
    await open(t, also: (req) async {
      if (req.method != 'GET') return null;
      final p = req.url.path;
      if (p.endsWith('/messages')) {
        return http.Response(jsonEncode({'messages': [
          msg('m1', false, 40, pic: true),
          msg('m2', false, 41, body: long),
          msg('m3', true, 44, body: 'Okay, I have seen it. Thank you.', reply: {'pair_id': 'm2', 'mine': false, 'kind': 'text', 'body': long}),
          msg('m4', true, 45, body: 'Three of these', reply: {'pair_id': 'm1', 'mine': false, 'kind': 'text', 'attachment': photo}),
          msg('m5', false, 46, body: 'Before Friday please', reply: {'pair_id': 'm0', 'mine': true, 'kind': 'text', 'body': 'We have the 50 kg'}),
        ]}), 200, headers: {'content-type': 'application/json; charset=utf-8'});
      }
      if (p.contains('/files/')) {
        asked.add(p);
        return http.Response.bytes(rice, 200, headers: {'content-type': 'image/webp'});
      }
      return null;
    });
    await settle(t);
    await t.pumpAndSettle();
    // The tools, the words, Attach and the camera in one box.
    final box = t.getRect(find.descendant(of: find.byType(Composer), matching: find.byType(TextField)));
    final tools = t.getRect(find.bySemanticsLabel(RegExp('^(Open|Chat) tools')));
    expect(tools.left, lessThan(14));
    expect(box.left - tools.right, inInclusiveRange(0, 12), reason: 'beside the words');
    expect(box.width, greaterThan(185), reason: 'the room for words');
    // In the bubbles: whose each is, once, and the photo's own picture.
    expect(find.byType(QuotePanel), findsNWidgets(3));
    expect(find.descendant(of: find.byType(QuotePanel), matching: find.byType(Image)), findsOneWidget);
    expect(asked.toSet(), {'/v1/link-chats/$_link/files/m1'}, reason: 'the same file, asked for once');
    expect(asked, hasLength(1));

    Future<void> swipe(Finder f) async {
      await t.drag(f, const Offset(90, 0));
      await settle(t);
      await t.pumpAndSettle();
    }

    await swipe(find.textContaining('No, the 100k left', findRichText: true).first);
    final quote = find.descendant(of: find.byType(Composer), matching: find.byType(QuotePanel));
    expect(quote, findsOneWidget);
    expect(find.descendant(of: quote, matching: find.textContaining(long, findRichText: true)), findsOneWidget);
    expect(find.descendant(of: find.byType(Composer), matching: find.bySemanticsLabel(RegExp('^Replying to '))), findsOneWidget);
    // Opened at the unread mark, read to its end: the box growing leaves the
    // newest message whole over it.
    expect(t.getRect(find.textContaining('Before Friday', findRichText: true)).bottom, lessThan(t.getRect(quote).top - 12));
    await looks(t, 'quoted-message');
    await swipe(find.textContaining('Okay, I have seen', findRichText: true));
    expect(find.descendant(of: quote, matching: find.text('You')), findsOneWidget);
    expect(find.descendant(of: find.byType(Composer), matching: find.bySemanticsLabel(RegExp('^Replying to your message'))), findsOneWidget);
    await swipe(find.byType(ChatPhoto).first);
    expect(find.descendant(of: quote, matching: find.byType(Image)), findsOneWidget);
    await looks(t, 'quoted-photo');
    await t.tap(find.bySemanticsLabel('Cancel the reply'));
    await t.pumpAndSettle();
    expect(quote, findsNothing);
  });

  testWidgets('a photo fills its bubble: its words under it as wide, the time on it with none, a tall one from its top; an answer says You once', (t) async {
    final form = File('test/samples/order-form.webp').readAsBytesSync(), rice = File('test/samples/rice.webp').readAsBytesSync();
    Map<String, dynamic> msg(String id, bool mine, int min, {String? body, (int, int)? photo, Map<String, dynamic>? reply}) => {
      'id': id, 'link': _link, 'mine': mine, 'kind': 'text', 'body': ?body, 'sender_name': mine ? 'Ada' : 'Funke', 'reply': ?reply,
      if (photo != null) 'attachment': {'kind': 'photo', 'type': 'image/webp', 'size': 90000, 'name': '$id.webp', 'w': photo.$1, 'h': photo.$2},
      if (mine) 'read_at': '2026-11-11T12:58:00Z',
      'created_at': '2026-11-11T12:$min:00Z',
    };
    await open(t, also: (req) async {
      if (req.method != 'GET') return null;
      final p = req.url.path;
      if (p.endsWith('/messages')) {
        return http.Response(jsonEncode({'messages': [
          msg('m1', false, 40, photo: (546, 1132), body: 'I don’t really understand what “Pick up only” means here.'),
          msg('m2', true, 44, photo: (720, 480)),
          msg('m3', false, 46, body: 'Send me three of these', reply: {'pair_id': 'm0', 'mine': true, 'kind': 'text', 'body': 'We have the 50 kg'}),
        ]}), 200, headers: {'content-type': 'application/json; charset=utf-8'});
      }
      if (p.contains('/files/')) return http.Response.bytes(p.endsWith('m1') ? form : rice, 200, headers: {'content-type': 'image/webp'});
      return null;
    });
    await settle(t);
    await settle(t);
    await t.pumpAndSettle();
    final photos = find.byType(ChatPhoto);
    expect(photos, findsNWidgets(2));
    final tall = t.getSize(photos.first), wide = t.getSize(photos.last);
    expect(tall.width, wide.width, reason: 'every photo as wide');
    expect(tall.height / tall.width, closeTo(1.28, 0.01), reason: 'a very tall one, its top');
    expect(wide.height / wide.width, closeTo(2 / 3, 0.01), reason: 'all of it');
    // Its words, in the photo's width.
    final words = t.getRect(find.textContaining('Pick up only'));
    final at = t.getRect(photos.first);
    expect(words.left, greaterThanOrEqualTo(at.left));
    expect(words.right, lessThanOrEqualTo(at.right));
    // The time: on the photo with no words, under the words with some.
    expect(find.descendant(of: photos.last, matching: find.bySemanticsLabel('Read')), findsOneWidget);
    expect(find.descendant(of: photos.first, matching: find.byType(PhotoStamp)), findsNothing);
    // The answer: whose it is once.
    expect(find.text('We have the 50 kg'), findsOneWidget);
    expect(find.text('You: We have the 50 kg'), findsNothing);
    await looks(t, 'chat-photos');
    await t.tap(photos.last);
    await t.pumpAndSettle();
    expect(find.byType(InteractiveViewer), findsOneWidget);
  });
}

/// Reads a multipart form as the server would: its fields and its file.
Future<({Map<String, String> fields, String filename, String type, int size})> _multipart(http.Request req) async {
  final boundary = req.headers['content-type']!.split('boundary=').last;
  final body = latin1.decode(req.bodyBytes);
  final fields = <String, String>{};
  var filename = '', type = '';
  var size = 0;
  for (final part in body.split('--$boundary')) {
    final at = part.indexOf('\r\n\r\n');
    if (at < 0) continue;
    final head = part.substring(0, at);
    final value = part.substring(at + 4, part.length - 2);
    final name = RegExp(r'name="([^"]*)"').firstMatch(head)?.group(1);
    final file = RegExp(r'filename="([^"]*)"').firstMatch(head)?.group(1);
    if (file != null) {
      filename = file;
      type = RegExp(r'content-type: ([^\r\n]*)', caseSensitive: false).firstMatch(head)?.group(1) ?? '';
      size = value.length;
    } else if (name != null) {
      fields[name] = utf8.decode(latin1.encode(value));
    }
  }
  return (fields: fields, filename: filename, type: type, size: size);
}
