// The accents of the pages away from the chat (docs/spec/mobile-app-look.md,
// "Direction B"): written here by hand, not generated from the web's CSS,
// as those pages are the app's own (tokens.g.dart stays the web chat's).
//
// Each accent has two colours: the graphic one for lines, bars, dots and
// filled squares, and the ink one for words, which keeps 4.5:1 on a card
// (light) or 7:1 (dark). The same accent means the same thing on every
// page: lime is the page's main figure, teal is what moves along, orange
// is what goes out or waits, red is a leak, blue is on its way.

import 'package:flutter/widgets.dart';

import 'theme.dart';

class TkLook {
  const TkLook({
    required this.lime,
    required this.teal,
    required this.orange,
    required this.red,
    required this.blue,
    required this.violet,
    required this.limeInk,
    required this.tealInk,
    required this.orangeInk,
    required this.redInk,
    required this.blueInk,
    required this.violetInk,
    required this.glow,
    required this.ground,
    required this.card,
    required this.line,
    required this.bar,
    required this.on,
    required this.chatPicked,
    required this.soft,
    required this.icon,
    required this.chipOn,
    required this.chipOnInk,
    required this.accent,
  });

  /// The one green of words and marks that act or say all is well (a
  /// green action in words, the unread count, a chart's money in):
  /// WhatsApp's, a shade darker so it keeps 4.5:1 on white; lime in the dark.
  final Color accent;

  /// A shade on the page (calm, docs/spec/mobile-app-look.md): a field's
  /// box, the search pill, a chip, a shortcut's square, a quiet note.
  final Color soft;

  /// A row's grey line icon, and the head's plain icons.
  final Color icon;

  /// The chosen chip and the open tab's pill, and the words on it.
  final Color chipOn, chipOnInk;

  /// The page's ground and the cards on it, one colour in the calm look
  /// (WhatsApp's flat pages: no card sets rows apart, a hairline does),
  /// the hairline between rows, the bottom bar's colour, and the open
  /// tab's colour.
  final Color ground, card, line, bar, on;

  final Color lime, teal, orange, red, blue, violet;
  final Color limeInk, tealInk, orangeInk, redInk, blueInk, violetInk;

  /// The top card's light, at its top left (dark only; none in light).
  final Color glow;

  /// A held message's row in the chat, tinted across the thread as
  /// WhatsApp's selection is.
  final Color chatPicked;

  /// Whether this is the look on your own pine bubble in the light.
  bool get onPine => identical(this, tkLookOnPine) || identical(this, tkLookOpenPine);

  /// The look in force.
  static TkLook of(BuildContext context) {
    final theme = TkTheme.of(context);
    return theme.look ?? (theme.mode == TkMode.dark ? tkLookDark : tkLookLight);
  }
}

/// The paper Taskiem's money cards are drawn on (docs/spec/mobile-app-look.md,
/// "Paper slips"; lib/kit/slip.dart): the paper, the holes' dashed seam, the
/// rules, a notebook's lines and margin, the sticky note, the stamps' inks.
class TkPaperLook {
  const TkPaperLook({
    required this.paper,
    required this.seam,
    required this.rule,
    required this.dots,
    required this.link,
    required this.linked,
    required this.linkedInk,
    required this.empty,
    required this.ruled,
    required this.margin,
    required this.note,
    required this.noteInk,
    required this.good,
    required this.warn,
    required this.bad,
    required this.stamped,
    required this.blue,
    required this.rail,
    required this.railFoot,
    required this.track,
    required this.low,
    required this.stages,
    required this.calendar,
    required this.tabs,
    this.inGround,
    this.inInk,
    this.outGround,
    this.outInk,
  });

  final Color paper, seam, rule, dots;

  /// The round on a seam: a question still, and joined.
  final Color link, linked, linkedInk;

  /// The empty place a payment's invoice goes.
  final Color empty;

  /// A notebook page's lines, and its red margin.
  final Color ruled, margin;
  final Color note, noteInk;

  /// Stamps and the red pen; [stamped] a stamp that only says how it is
  /// (Closed, Draft), [blue] one of a kind (Transfer).
  final Color good, warn, bad, stamped, blue;

  /// The kitchen's rail a ticket hangs from, its top and its foot.
  final Color rail, railFoot;

  /// A thin bar's empty part, and how much is left of a low item.
  final Color track, low;

  /// A day's orders by where they are: need you, then the stages in turn,
  /// each green paler (in the dark, deeper) than the one before.
  final List<Color> stages;

  /// A calendar page's month.
  final Color calendar;

  /// An index's tabs behind the paper (the list over the message box).
  final Color tabs;

  /// Last week's money: its In and Out boxes and their labels (the light
  /// alone; in the dark they are as any figure's box).
  final Color? inGround, inInk, outGround, outInk;

  /// A small line's pill in a chat: white, and in the dark the paper's
  /// green rather than a near-black lost on the wallpaper.
  static Color pill(BuildContext context) => TkTheme.of(context).mode == TkMode.dark ? of(context).paper : TkTheme.tokens(context).panel;

  static TkPaperLook of(BuildContext context) => TkTheme.of(context).mode == TkMode.dark ? tkPaperDark : tkPaperLight;
}

const tkPaperLight = TkPaperLook(
  paper: Color(0xFFFFFEFB),
  seam: Color(0xFFD6D9CF),
  rule: Color(0xFFDDE0D6),
  dots: Color(0xFFB9C0B5),
  link: Color(0xFFFFFFFF),
  linked: Color(0xFF1E8E4E),
  linkedInk: Color(0xFFFFFFFF),
  empty: Color(0x66FFFFFF),
  ruled: Color(0xFFDCE7EE),
  margin: Color(0xFFF0B7AE),
  note: Color(0xFFFFF1B8),
  noteInk: Color(0xFF4B3D05),
  good: Color(0xFF1E8E4E),
  warn: Color(0xFFC2500F),
  bad: Color(0xFFC5302B),
  stamped: Color(0xFF66756B),
  blue: Color(0xFF2F6FD6),
  rail: Color(0xFFD3D8D3),
  railFoot: Color(0xFFB5BDB6),
  track: Color(0xFFEDE7DC),
  low: Color(0xFFF08A3C),
  stages: [Color(0xFFF08A3C), Color(0xFF1E6B4A), Color(0xFF7DBB97), Color(0xFFBCDCC8)],
  calendar: Color(0xFFE4756E),
  tabs: Color(0xFFEDE8DB),
  inGround: Color(0xFFE1F4E6),
  inInk: Color(0xFF14663A),
  outGround: Color(0xFFFDECDD),
  outInk: Color(0xFF9A3F0C),
);

const tkPaperDark = TkPaperLook(
  paper: Color(0xFF1B2621),
  seam: Color(0xFF3A4841),
  rule: Color(0xFF36443D),
  dots: Color(0xFF52635A),
  link: Color(0xFF2A3832),
  linked: Color(0xFF8FD36B),
  linkedInk: Color(0xFF0B2A1D),
  empty: Color(0x0AFFFFFF),
  ruled: Color(0xFF2C3B3D),
  margin: Color(0xFF6A3B36),
  note: Color(0xFF4A4018),
  noteInk: Color(0xFFF6E6A6),
  good: Color(0xFF8FE0A8),
  warn: Color(0xFFFFB27A),
  bad: Color(0xFFFF9A93),
  stamped: Color(0xFFA3B2A9),
  blue: Color(0xFF8DB6FF),
  rail: Color(0xFF3B4942),
  railFoot: Color(0xFF2B3731),
  track: Color(0xFF2C3833),
  low: Color(0xFFFFA45C),
  stages: [Color(0xFFFFA45C), Color(0xFF8FD36B), Color(0xFF5C8F55), Color(0xFF3B5F43)],
  calendar: Color(0xFFB4544E),
  tabs: Color(0xFF141D19),
);

/// The message answered's panel (docs/spec/mobile-app-look.md, "A quoted
/// message"): a shade under what it is on: the message box, a bubble of
/// yours, one of theirs; and the round behind × on a photo.
class TkQuoteLook {
  const TkQuoteLook({required this.box, required this.mine, required this.theirs});
  final Color box, mine, theirs;

  static const scrim = Color(0x99000000), onScrim = Color(0xFFFFFFFF);

  static TkQuoteLook of(BuildContext context) => TkTheme.of(context).mode == TkMode.dark ? _dark : _light;

  static const _light = TkQuoteLook(box: Color(0xFFF1F4EF), mine: Color(0x0F0B3B2A), theirs: Color(0xFFF1F4EF));
  static const _dark = TkQuoteLook(box: Color(0x47000000), mine: Color(0x38000000), theirs: Color(0x38000000));
}

/// The Tools tray's colours (docs/spec/mobile-app-look.md, "The Tools
/// tray"): its ground where the keyboard sits, a tool's square, the chosen
/// tab's pill, the page dots, the count at a tool's corner, and one colour
/// for each kind of tool.
class TkTrayLook {
  const TkTrayLook({
    required this.ground,
    required this.tile,
    required this.pill,
    required this.dot,
    required this.dotOn,
    required this.count,
    required this.countInk,
    required this.quiet,
    required this.quietInk,
    required this.selling,
    required this.goods,
    required this.money,
    required this.work,
    required this.yours,
    required this.ask,
    required this.held,
    required this.heldInk,
  });

  final Color ground, tile, pill, dot, dotOn;

  /// The tool in the message box, highlighted.
  final Color held, heldInk;

  /// The count of what needs a look; [quiet] is a list that did not load.
  final Color count, countInk, quiet, quietInk;

  final Color selling, goods, money, work, yours, ask;

  static TkTrayLook of(BuildContext context) => TkTheme.of(context).mode == TkMode.dark ? tkTrayDark : tkTrayLight;
}

const tkTrayLight = TkTrayLook(
  ground: Color(0xFFE9EDE8),
  tile: Color(0xFFFFFFFF),
  pill: Color(0xFFFFFFFF),
  dot: Color(0xFFC3CCC5),
  dotOn: Color(0xFF4B5A51),
  count: Color(0xFFD9480F),
  countInk: Color(0xFFFFFFFF),
  quiet: Color(0xFF6B766F),
  quietInk: Color(0xFFFFFFFF),
  selling: Color(0xFF1E8E4E),
  goods: Color(0xFFD9730D),
  money: Color(0xFF1F6FD0),
  work: Color(0xFF7A4FD0),
  yours: Color(0xFF0B8A83),
  ask: Color(0xFF0B3B2A),
  held: Color(0xFFDDF0D0),
  heldInk: Color(0xFF14513A),
);

const tkTrayDark = TkTrayLook(
  ground: Color(0xFF121614),
  tile: Color(0xFF232A26),
  pill: Color(0xFF2A322D),
  dot: Color(0xFF3A453F),
  dotOn: Color(0xFFA9B8AE),
  count: Color(0xFFFF9A5C),
  countInk: Color(0xFF2B1200),
  quiet: Color(0xFF8A9790),
  quietInk: Color(0xFF0B0F0D),
  selling: Color(0xFF8FE0A8),
  goods: Color(0xFFFFB566),
  money: Color(0xFF8EC1FF),
  work: Color(0xFFC3AAFF),
  yours: Color(0xFF7FDCD5),
  ask: Color(0xFFC8F169),
  held: Color(0xFF2B4619),
  heldInk: Color(0xFFCDEFA0),
);

const tkLookLight = TkLook(
  lime: Color(0xFF7ED321),
  teal: Color(0xFF13C2A3),
  orange: Color(0xFFFF8A3D),
  red: Color(0xFFFF3B5C),
  blue: Color(0xFF4C8DFF),
  violet: Color(0xFF8E7CF0),
  limeInk: Color(0xFF3F7A0E),
  tealInk: Color(0xFF087A66),
  orangeInk: Color(0xFFB4510E),
  redInk: Color(0xFFC81E3C),
  blueInk: Color(0xFF2559C9),
  violetInk: Color(0xFF5B45C9),
  glow: Color(0x00000000),
  ground: Color(0xFFFFFFFF),
  card: Color(0xFFFFFFFF),
  line: Color(0xFFE9EDEF),
  bar: Color(0xFFFFFFFF),
  on: Color(0xFF0D3B2E),
  chatPicked: Color(0x2E13C2A3),
  soft: Color(0xFFF0F2F5),
  icon: Color(0xFF54656F),
  chipOn: Color(0xFFD8FDD2),
  chipOnInk: Color(0xFF0D3B2E),
  accent: Color(0xFF1A7F52),
);

/// The light look on pine (your own bubble in the light): the dark look's
/// bright accents and inks, so a pill or a tag's letters show on the deep
/// green as they do in the dark; the page's own colours stay the light's.
const tkLookOnPine = TkLook(
  lime: Color(0xFFB6F23A),
  teal: Color(0xFF2FE0C0),
  orange: Color(0xFFFF9A52),
  red: Color(0xFFFF5A74),
  blue: Color(0xFF7AA9FF),
  violet: Color(0xFFA99BFF),
  limeInk: Color(0xFFC8F169),
  tealInk: Color(0xFF2FE0C0),
  orangeInk: Color(0xFFFFB27A),
  redInk: Color(0xFFFF8FA0),
  blueInk: Color(0xFFA6C6FF),
  violetInk: Color(0xFFC9C0FF),
  glow: Color(0x00000000),
  // A card's plain buttons: a light veil on the green; its main one lime.
  ground: Color(0x29FFFFFF),
  card: Color(0xFFFFFFFF),
  line: Color(0x12000000),
  bar: Color(0xDBF8F9F7),
  on: Color(0xFFC8F169),
  chatPicked: Color(0x332FE0C0),
  soft: Color(0x29FFFFFF),
  icon: Color(0xFFC8F169),
  chipOn: Color(0xFF1D3A2D),
  chipOnInk: Color(0xFFC8F169),
  accent: Color(0xFFC8F169),
);

const tkLookDark = TkLook(
  lime: Color(0xFFB6F23A),
  teal: Color(0xFF2FE0C0),
  orange: Color(0xFFFF9A52),
  red: Color(0xFFFF5A74),
  blue: Color(0xFF7AA9FF),
  violet: Color(0xFFA99BFF),
  limeInk: Color(0xFFB6F23A),
  tealInk: Color(0xFF2FE0C0),
  orangeInk: Color(0xFFFF9A52),
  redInk: Color(0xFFFF7A8E),
  blueInk: Color(0xFF8DB6FF),
  violetInk: Color(0xFFBDB2FF),
  glow: Color(0x00000000),
  ground: Color(0xFF0B0D0C),
  card: Color(0xFF0B0D0C),
  line: Color(0xFF1F2622),
  bar: Color(0xFF0B0D0C),
  on: Color(0xFFC8F169),
  chatPicked: Color(0x332FE0C0),
  soft: Color(0xFF1F2622),
  icon: Color(0xFFAEBAC1),
  chipOn: Color(0xFF1D3A2D),
  chipOnInk: Color(0xFFC8F169),
  accent: Color(0xFFB6F23A),
);

/// The dark look inside a card on the chat's wallpaper (an invoice, an
/// order, a transfer number…), drawn in the incoming bubble's grey
/// (`--chat-in`, 15 December 2026): its card and ground that grey, so a dot
/// cut out of it matches; its soft fills (a plain button, the transfer
/// number's box) and its hairlines a step lighter, so they show on it as
/// the dark look's own show on the near-black page.
const tkLookDarkOnChatCard = TkLook(
  lime: Color(0xFFB6F23A),
  teal: Color(0xFF2FE0C0),
  orange: Color(0xFFFF9A52),
  red: Color(0xFFFF5A74),
  blue: Color(0xFF7AA9FF),
  violet: Color(0xFFA99BFF),
  limeInk: Color(0xFFB6F23A),
  tealInk: Color(0xFF2FE0C0),
  orangeInk: Color(0xFFFF9A52),
  redInk: Color(0xFFFF7A8E),
  blueInk: Color(0xFF8DB6FF),
  violetInk: Color(0xFFBDB2FF),
  glow: Color(0x00000000),
  ground: Color(0xFF1F2A26),
  card: Color(0xFF1F2A26),
  line: Color(0xFF3A4842),
  bar: Color(0xFF0B0D0C),
  on: Color(0xFFC8F169),
  chatPicked: Color(0x332FE0C0),
  soft: Color(0xFF2F3B36),
  icon: Color(0xFFAEBAC1),
  chipOn: Color(0xFF1D3A2D),
  chipOnInk: Color(0xFFC8F169),
  accent: Color(0xFFB6F23A),
);

/// The open look (docs/spec/mobile-app-look.md, "The open look", 23
/// December 2026): one family of green, no cards. In force inside
/// `TkOpen` (kit/open.dart).
const tkLookOpenLight = TkLook(
  lime: Color(0xFF12704A),
  teal: Color(0xFF13C2A3),
  orange: Color(0xFFFF8A3D),
  red: Color(0xFFFF3B5C),
  blue: Color(0xFF4C8DFF),
  violet: Color(0xFF8E7CF0),
  limeInk: Color(0xFF12704A),
  tealInk: Color(0xFF087A66),
  orangeInk: Color(0xFF9A4C06),
  redInk: Color(0xFFB92C27),
  blueInk: Color(0xFF2559C9),
  violetInk: Color(0xFF5B45C9),
  glow: Color(0x00000000),
  ground: Color(0xFFFFFFFF),
  card: Color(0xFFFFFFFF),
  line: Color(0xFFE8ECE6),
  bar: Color(0xFFFFFFFF),
  on: Color(0xFF0A3829),
  chatPicked: Color(0x2E13C2A3),
  soft: Color(0xFFF1F4EF),
  icon: Color(0xFF14513A),
  chipOn: Color(0xFFE6F2DA),
  chipOnInk: Color(0xFF14513A),
  accent: Color(0xFF12704A),
);

const tkLookOpenDark = TkLook(
  lime: Color(0xFFC8F169),
  teal: Color(0xFF2FE0C0),
  orange: Color(0xFFFF9A52),
  red: Color(0xFFFF5A74),
  blue: Color(0xFF7AA9FF),
  violet: Color(0xFFA99BFF),
  limeInk: Color(0xFFBDE95F),
  tealInk: Color(0xFF2FE0C0),
  orangeInk: Color(0xFFFFB45E),
  redInk: Color(0xFFFF8A80),
  blueInk: Color(0xFF8DB6FF),
  violetInk: Color(0xFFBDB2FF),
  glow: Color(0x00000000),
  ground: Color(0xFF080E0B),
  card: Color(0xFF080E0B),
  line: Color(0xFF1B2620),
  bar: Color(0xFF080E0B),
  on: Color(0xFFC8F169),
  chatPicked: Color(0x332FE0C0),
  soft: Color(0xFF131D18),
  icon: Color(0xFFC4E3D0),
  chipOn: Color(0xFF1A2C23),
  chipOnInk: Color(0xFFC4E3D0),
  accent: Color(0xFFBDE95F),
);

/// The open look's green top (`TkPine`): white words and icons, lime for
/// what acts, in both themes.
const tkLookOpenPine = TkLook(
  lime: Color(0xFFB6F23A),
  teal: Color(0xFF2FE0C0),
  orange: Color(0xFFFF9A52),
  red: Color(0xFFFF5A74),
  blue: Color(0xFF7AA9FF),
  violet: Color(0xFFA99BFF),
  limeInk: Color(0xFFC8F169),
  tealInk: Color(0xFFD6F78C),
  orangeInk: Color(0xFFFFB27A),
  redInk: Color(0xFFFF8FA0),
  blueInk: Color(0xFFA6C6FF),
  violetInk: Color(0xFFC9C0FF),
  glow: Color(0x00000000),
  // A card's plain buttons: a light veil on the green; its main one lime.
  ground: Color(0x00FFFFFF),
  card: Color(0x00FFFFFF),
  line: Color(0x24FFFFFF),
  bar: Color(0xDBF8F9F7),
  on: Color(0xFFC8F169),
  chatPicked: Color(0x332FE0C0),
  soft: Color(0x29FFFFFF),
  icon: Color(0xFFFFFFFF),
  chipOn: Color(0x24FFFFFF),
  chipOnInk: Color(0xFFFFFFFF),
  accent: Color(0xFFC8F169),
);

/// A person's or a business's letters on one of these, chosen by the name,
/// so the same name always has the same colour.
const tkFaces = <List<Color>>[
  [Color(0xFFFFB199), Color(0xFFE8634A)],
  [Color(0xFF9BE7C4), Color(0xFF2EA37A)],
  [Color(0xFFB9B4FF), Color(0xFF6B5BD6)],
  [Color(0xFFFFD98A), Color(0xFFE3A21A)],
  [Color(0xFFA8C8FF), Color(0xFF4C7FE0)],
];

List<Color> tkFaceFor(String name) => tkFaces[name.codeUnits.fold<int>(0, (a, c) => (a * 31 + c) & 0x7fffffff) % tkFaces.length];

/// The ground and ink of a Smarto's tiles (kit/tiles.dart, the founder's
/// drawing, December 2026): what is known of someone, a colour a kind, the
/// calm look's one exception beside the faces. The theme's `fact*` tokens,
/// the web's `--fact-*`.
(Color, Color) tkTile(TkTokens t, TkTileTone tone) => switch (tone) {
  TkTileTone.account => (t.factAccountBg, t.factAccountInk),
  TkTileTone.phone => (t.factPhoneBg, t.factPhoneInk),
  TkTileTone.email => (t.factEmailBg, t.factEmailInk),
  TkTileTone.address => (t.factAddressBg, t.factAddressInk),
};

/// The ground of a business app's mark, by the colour its company chose
/// (engine/bizapps Colours), its first letter in white on it: the same names
/// in light and dark, each dark enough for the letter to be read.
Color tkAppGround(String colour, {required bool dark}) => switch (colour) {
  'teal' => dark ? const Color(0xFF12807A) : const Color(0xFF0F766E),
  'blue' => dark ? const Color(0xFF2E6BE0) : const Color(0xFF1D5FD0),
  'purple' => dark ? const Color(0xFF6A5AEC) : const Color(0xFF4535C8),
  'pink' => dark ? const Color(0xFFC73A82) : const Color(0xFFB4246F),
  'red' => dark ? const Color(0xFFCF3A30) : const Color(0xFFB3261E),
  'orange' => dark ? const Color(0xFFBE4F18) : const Color(0xFFB4440E),
  'brown' => dark ? const Color(0xFF8A6248) : const Color(0xFF6B4A35),
  'grey' => dark ? const Color(0xFF64707E) : const Color(0xFF4B5563),
  _ => dark ? const Color(0xFF1F8743) : const Color(0xFF1B7F3B),
};

/// What a tile holds, by which it is coloured.
enum TkTileTone { account, phone, email, address }

/// A face with no photo, as WhatsApp's (founder, 2 December 2026): a pale
/// ground and a deep ink of one colour, the first three WhatsApp's own
/// (teal, peach, tan), then blue, violet, green. In the dark a deep ground
/// and a light ink.
const tkFaceTintsLight = <(Color, Color)>[
  (Color(0xFFCBF2EF), Color(0xFF046961)),
  (Color(0xFFFEE2D7), Color(0xFFC3522A)),
  (Color(0xFFF4DED1), Color(0xFF835436)),
  (Color(0xFFDBE9FB), Color(0xFF2A5B9C)),
  (Color(0xFFE9E0FB), Color(0xFF5B3FA3)),
  (Color(0xFFDCF5D6), Color(0xFF2E6B2A)),
];
const tkFaceTintsDark = <(Color, Color)>[
  (Color(0xFF0F3B38), Color(0xFF7FDAD0)),
  (Color(0xFF4A2A1F), Color(0xFFFFB59A)),
  (Color(0xFF3F3025), Color(0xFFE3B896)),
  (Color(0xFF1D3150), Color(0xFFA8C7F5)),
  (Color(0xFF2F2650), Color(0xFFC9B6F7)),
  (Color(0xFF203A1F), Color(0xFFA7E29D)),
];

/// A thing with no photo in the open look (a product, a stock item): a pale
/// ground and a deep ink of one colour, light and dark, chosen by its name.
const tkGoodsTintsLight = <(Color, Color)>[
  (Color(0xFFFFDCC7), Color(0xFF8A3A12)),
  (Color(0xFFC5EDE3), Color(0xFF0B5A49)),
  (Color(0xFFE1DAFB), Color(0xFF4A379B)),
  (Color(0xFFCFE5FB), Color(0xFF17508A)),
  (Color(0xFFFCE5A6), Color(0xFF6E4E00)),
  (Color(0xFFD5F0B4), Color(0xFF33600E)),
];
const tkGoodsTintsDark = <(Color, Color)>[
  (Color(0xFF4A2716), Color(0xFFFFC2A0)),
  (Color(0xFF123F36), Color(0xFF8FE5D0)),
  (Color(0xFF2B2554), Color(0xFFC6B9FF)),
  (Color(0xFF173452), Color(0xFFA5D2FF)),
  (Color(0xFF423309), Color(0xFFFFDE82)),
  (Color(0xFF25400F), Color(0xFFBDEB88)),
];
