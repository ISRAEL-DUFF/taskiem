// A tool's sheet closes itself after the "Saved" tick; put away by the
// person just before, the chat under it stays open. Choosing the items of
// one product is a tap for a screen reader too.


import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/tool_sheet.dart';
import 'package:taskiem/chat/tools.dart' as catalogue;
import 'package:taskiem/chat/tools_panel.dart';
import 'package:taskiem/kit/mobile.dart' show tkPush;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('put away during the tick: the page under it stays', (t) async {
    final f = Fixture('explore');
    final tools = ToolsController(chats: ChatsData(f.auth(), now: () => f.at));
    late BuildContext page;
    Widget at(String words) => Builder(
      builder: (c) {
        page = c;
        return Text(words);
      },
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: at('Home')));
    tkPush<void>(page, at('The chat'));
    await t.pumpAndSettle();
    ToolHost? host;
    showToolSheet(
      page,
      tools: tools,
      tool: catalogue.tools.firstWhere((x) => x.key == 'products'),
      add: true,
      detail: (_, _, _, h) {
        host = h;
        return const Text('The form');
      },
    );
    await t.pump();
    await t.pump(const Duration(seconds: 1));
    host!.done(null);
    await t.pump();
    // Put away at 1.2 s: still sliding down as its own 1.3 s come.
    await t.pump(const Duration(milliseconds: 1200));
    Navigator.of(t.element(find.text('The form'))).pop();
    await t.pump();
    await t.pump(const Duration(milliseconds: 150));
    await t.pump(const Duration(seconds: 1));
    await t.pump(const Duration(seconds: 1));
    expect(find.text('The chat'), findsOneWidget);
  });
}
