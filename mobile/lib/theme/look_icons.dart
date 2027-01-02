// The icons of the pages away from the chat in their Direction B look
// (docs/spec/mobile-app-look.md), drawn by hand on the web's 24-unit grid
// as single paths, and named "b-…" beside the web's own (icons.g.dart).
// They are drawn with a stroke of 2, a little heavier than the web's 1.7.

const tkLookIcons = <String, String>{
  'b-box': 'M4 8l8-4 8 4v8l-8 4-8-4zM4 8l8 4 8-4M12 12v8',
  'b-receipt': 'M6 3h12v18l-3-2-3 2-3-2-3 2zM9 8h6M9 12h6',
  'b-money': 'M6 6h12a3 3 0 0 1 3 3v6a3 3 0 0 1-3 3H6a3 3 0 0 1-3-3V9a3 3 0 0 1 3-3zM14.5 12a2.5 2.5 0 1 1-5 0a2.5 2.5 0 1 1 5 0z',
  'b-cash': 'M5 7h14a2 2 0 0 1 2 2v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2zM14 12a2 2 0 1 1-4 0a2 2 0 1 1 4 0zM6 10v4M18 10v4',
  'b-bars': 'M4 20V10M10 20V4M16 20v-8M21 20H3',
  'b-list': 'M9 6h11M9 12h11M9 18h11M4 6h1M4 12h1M4 18h1',
  'b-bank': 'M3 10l9-6 9 6M5 10v8M10 10v8M14 10v8M19 10v8M3 20h18',
  'b-bolt': 'M13 3L5 14h6l-1 7 8-11h-6z',
  'b-gift': 'M4 11.5h16V20H4zM3 7.5h18v4H3zM12 7.5V20M12 7.5S10.6 3.5 8.2 3.5a2 2 0 0 0 0 4zM12 7.5s1.4-4 3.8-4a2 2 0 0 1 0 4z',
  'b-bus': 'M5 4.5h14V17H5zM5 11h14M8 17v2.5M16 17v2.5M8.2 14h.01M15.8 14h.01',
  'b-drop': 'M12 3.5s6.3 6.4 6.3 10.7a6.3 6.3 0 0 1-12.6 0C5.7 9.9 12 3.5 12 3.5z',
  // Bills: a TV with its aerial, and data (the signal's waves).
  'b-tv': 'M5 8h14a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2zM8 3.5l4 4 4-4',
  'b-data': 'M3 9.5Q12 2 21 9.5M6 13Q12 8 18 13M9 16.5Q12 14 15 16.5M12 20v.5',
  'b-truck': 'M3 6h11v10H3zM14 9h4l3 3v4h-7M8.6 18a1.6 1.6 0 1 1-3.2 0a1.6 1.6 0 1 1 3.2 0zM18.6 18a1.6 1.6 0 1 1-3.2 0a1.6 1.6 0 1 1 3.2 0z',
  'b-chat': 'M5 5h14v10H10l-5 4z',
  'b-home': 'M4 11l8-7 8 7v8.5H4z',
  'b-search': 'M17.5 11a6.5 6.5 0 1 1-13 0a6.5 6.5 0 1 1 13 0zM20 20l-4-4',
  'b-bell': 'M6 16V11a6 6 0 0 1 12 0v5l1.5 2h-15zM10 20.5h4',
  'b-refund': 'M9 14l-5-5 5-5M4 9h11a5 5 0 0 1 0 10h-3',
  // Transactions: money going both ways (the web's "transactions").
  'b-swap': 'M4 8h14M14 4l4 4-4 4M20 16H6M10 12l-4 4 4 4',
  // Money in and money out, as a bank's list draws them: an arrow down
  // into the account, and one up out of it.
  'b-money-in': 'M17 7L7 17M7 9v8h8',
  'b-money-out': 'M7 17L17 7M9 7h8v8',
  'b-check': 'M5 12.5l4.5 4.5L19 7',
  'b-cart': 'M3 5h3l2 11h10l2-8H7M11 20a1 1 0 1 1-2 0a1 1 0 1 1 2 0zM18 20a1 1 0 1 1-2 0a1 1 0 1 1 2 0z',
  'b-card': 'M5 5h14a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2zM3 10h18',
  'b-people': 'M16 8a4 4 0 1 1-8 0a4 4 0 1 1 8 0zM4 20a8 8 0 0 1 16 0',
  'b-flow': 'M5 6h6v4H5zM13 14h6v4h-6zM8 10v4h8M16 10V6h3',
  'b-share': 'M12 15V4M8 8l4-4 4 4M5 13v6h14v-6',
  'b-query': 'M21 12a9 9 0 1 1-18 0a9 9 0 1 1 18 0zM9.5 9.5a2.5 2.5 0 0 1 5 0c0 1.7-2.5 2-2.5 3.5M12 17v.5',
  // ⋮: the selection bar's "more", as WhatsApp's.
  'b-kebab': 'M13.3 5a1.3 1.3 0 1 1-2.6 0a1.3 1.3 0 1 1 2.6 0zM13.3 12a1.3 1.3 0 1 1-2.6 0a1.3 1.3 0 1 1 2.6 0zM13.3 19a1.3 1.3 0 1 1-2.6 0a1.3 1.3 0 1 1 2.6 0z',
  'b-more': 'M6.3 12a1.3 1.3 0 1 1-2.6 0a1.3 1.3 0 1 1 2.6 0zM13.3 12a1.3 1.3 0 1 1-2.6 0a1.3 1.3 0 1 1 2.6 0zM20.3 12a1.3 1.3 0 1 1-2.6 0a1.3 1.3 0 1 1 2.6 0z',
  'b-phone': 'M6 3h3l2 5-2.5 1.5a11 11 0 0 0 5 5L15 12l5 2v3a2 2 0 0 1-2 2A15 15 0 0 1 4 5a2 2 0 0 1 2-2z',
  'b-plus': 'M12 5v14M5 12h14',
  'b-up': 'M12 4.5l8.5 14h-17z',
  'b-down': 'M12 19.5l8.5-14h-17z',
  'b-sort': 'M8 4v16M4.5 16.5L8 20l3.5-3.5M16 20V4M12.5 7.5L16 4l3.5 3.5',
  'b-filter': 'M4 7h16M7 12h10M10 17h4',
  'b-plug': 'M9 3v5M15 3v5M6 8h12v3a6 6 0 0 1-12 0zM12 17v4',
  'b-leaf': 'M5 19C5 11 11 5 19 5c0 8-6 14-14 14zM5 19l7-7',
  'b-send': 'M21 3L10 14M21 3l-7 18-4-7-7-4z',
  'b-arrow': 'M5 12h14M13 6l6 6-6 6',
  'b-caret': 'M7 10l5 5 5-5',
  'b-warn': 'M12 4l9.5 16.5h-19zM12 10v4.5M12 17.5v.5',
  'b-pin': 'M12 21s-6-5.6-6-10a6 6 0 0 1 12 0c0 4.4-6 10-6 10zM14.2 11a2.2 2.2 0 1 1-4.4 0a2.2 2.2 0 1 1 4.4 0z',
  'b-bike': 'M9 17a3 3 0 1 1-6 0a3 3 0 1 1 6 0zM21 17a3 3 0 1 1-6 0a3 3 0 1 1 6 0zM6 17l4-8h5l3 8M10 9l-1-3H7',
  'b-clock': 'M20.5 12a8.5 8.5 0 1 1-17 0a8.5 8.5 0 1 1 17 0zM12 7.5V12l3 2',
  // Attach's Photo and Document (its arc, 9 December 2026).
  'b-link': 'M9.5 14.5l5-5M8 11l-2.2 2.2a3.8 3.8 0 0 0 5.4 5.4L13.4 16.4M10.6 7.6l2.2-2.2a3.8 3.8 0 0 1 5.4 5.4L16 13',
  'b-image': 'M6 4h12a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2zM4 16l5-5 4 4 2.5-2.5L20 17M16.5 8.5a1.5 1.5 0 1 1-3 0a1.5 1.5 0 1 1 3 0z',
  'b-file': 'M6 3h8l5 5v13H6zM14 3v5h5',
  'b-camera': 'M4 8h3l2-2.5h6L17 8h3v11H4zM15.4 13a3.4 3.4 0 1 1-6.8 0a3.4 3.4 0 1 1 6.8 0z',
  'b-eye': 'M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12zM14.6 12a2.6 2.6 0 1 1-5.2 0a2.6 2.6 0 1 1 5.2 0z',
  // The eye shut: a balance hidden (the Wallet).
  'b-eye-off': 'M3.5 3.5l17 17M10.4 6a9.7 9.7 0 0 1 1.6-.1c6 0 9.5 6.1 9.5 6.1a16 16 0 0 1-2.9 3.5M6.7 6.9C4 8.6 2.5 12 2.5 12S6 18.5 12 18.5a9 9 0 0 0 4.3-1.1M9.9 10.2a2.6 2.6 0 0 0 3.8 3.6',
  // A statement taken: down into a tray.
  'b-download': 'M12 4v11M7 10l5 5 5-5M5 15v4h14v-4',
  'b-wallet': 'M3 7.5a2.5 2.5 0 0 1 2.5-2.5H19v14H5.5A2.5 2.5 0 0 1 3 16.5zM3 9h16M15.5 13.5h2',
  'b-note': 'M7 3h7l4 4v14H7zM14 3v4h4M10 12h6M10 16h6',
  'b-calendar': 'M6.5 5.5h11a2.5 2.5 0 0 1 2.5 2.5v10a2.5 2.5 0 0 1-2.5 2.5h-11A2.5 2.5 0 0 1 4 18V8a2.5 2.5 0 0 1 2.5-2.5zM4 10h16M8.5 3.5v4M15.5 3.5v4',
  'b-mail': 'M4 6h16v12H4zM4 7l8 6 8-6',
  'b-x': 'M6.5 6.5l11 11M17.5 6.5l-11 11',
  // The school (docs/spec/mobile-app-look.md, "The school").
  'b-school': 'M3 9l9-5 9 5-9 5zM7 11v5c3 2 7 2 10 0v-5',
  'b-gate': 'M4 20V8l8-4 8 4v12M8 20v-7h8v7M4 20h16',
  'b-hand': 'M7 12V6a1.5 1.5 0 0 1 3 0v5V4a1.5 1.5 0 0 1 3 0v7V5.5a1.5 1.5 0 0 1 3 0V13l1-2a1.5 1.5 0 0 1 2.6 1.5L17 18a5 5 0 0 1-4.5 3H11a5 5 0 0 1-5-5v-3a1.5 1.5 0 0 1 3 0',
  'b-upload': 'M12 16V4M7 9l5-5 5 5M5 15v4h14v-4',
  'b-copy': 'M10 8h9a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1h-9a1 1 0 0 1-1-1V9a1 1 0 0 1 1-1zM15 8V5a1 1 0 0 0-1-1H5a1 1 0 0 0-1 1v10a1 1 0 0 0 1 1h4',
  'b-person': 'M16 8a4 4 0 1 1-8 0a4 4 0 1 1 8 0zM4 20a8 8 0 0 1 16 0',
  'b-fees': 'M6 3h9l3 3v15H6zM9 10h6M9 14h6M9 18h3',
  'b-family': 'M11 8a3 3 0 1 1-6 0a3 3 0 1 1 6 0zM19.4 9a2.4 2.4 0 1 1-4.8 0a2.4 2.4 0 1 1 4.8 0zM3 19a5 5 0 0 1 10 0M13.5 19a3.6 3.6 0 0 1 7 0',
  'b-term': 'M6 5.5h12a2 2 0 0 1 2 2v11a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-11a2 2 0 0 1 2-2zM4 10h16M8.5 3.5v4M15.5 3.5v4',
  'b-plan': 'M6.5 4h11A2.5 2.5 0 0 1 20 6.5v11a2.5 2.5 0 0 1-2.5 2.5h-11A2.5 2.5 0 0 1 4 17.5v-11A2.5 2.5 0 0 1 6.5 4zM8 9h8M8 13h8M8 17h5',
  // In a ring (as drawn on a sheet's tiles): cancel, done, a warning.
  'b-x-ring': 'M21 12a9 9 0 1 1-18 0a9 9 0 1 1 18 0zM9 9l6 6M15 9l-6 6',
  'b-check-ring': 'M21 12a9 9 0 1 1-18 0a9 9 0 1 1 18 0zM8 12.5l2.8 2.8L16 10',
  'b-alert': 'M21 12a9 9 0 1 1-18 0a9 9 0 1 1 18 0zM12 7.5v5.5M12 16.5v.5',
  // A shopping bag, and a route (signing up's kinds of business).
  'b-bag': 'M6 8h12l-1 12H7L6 8zM9 8V7a3 3 0 0 1 6 0v1',
  // The shop's heart: an item saved (filled when it is).
  'b-heart': 'M12 20s-7.5-4.6-7.5-10.2a4.3 4.3 0 0 1 7.5-2.9a4.3 4.3 0 0 1 7.5 2.9C19.5 15.4 12 20 12 20z',
  'b-minus': 'M5 12h14',
  'b-route': 'M8 6a2 2 0 1 1-4 0a2 2 0 1 1 4 0zM20 18a2 2 0 1 1-4 0a2 2 0 1 1 4 0zM8 6h7a3.5 3.5 0 0 1 0 7H9a3.5 3.5 0 0 0 0 7h7',
  'pause': 'M7 5h3.5v14H7zM13.5 5H17v14h-3.5z',
  'b-start': 'M6 4v16M6 5h11l-2 4 2 4H6',
  'b-qr': 'M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h2v2h-2zM18 14h2M14 18h2v2M18 18h2v2',
  'b-store': 'M4 9l1.5-5h13L20 9M4 9h16v11H4zM10 20v-5h4v5',
  'b-moon': 'M19 14.5A7.5 7.5 0 0 1 9.5 5a7.5 7.5 0 1 0 9.5 9.5z',
  'b-lock': 'M7.5 10.5h9a2.5 2.5 0 0 1 2.5 2.5v5a2.5 2.5 0 0 1-2.5 2.5h-9A2.5 2.5 0 0 1 5 18v-5a2.5 2.5 0 0 1 2.5-2.5zM8 10.5V8a4 4 0 0 1 8 0v2.5',
  'b-key': 'M12 15a4 4 0 1 1-8 0a4 4 0 1 1 8 0zM11 12l8-8M16 7l2.5 2.5M14 9l2 2',
  'b-device': 'M9.5 3h5A2.5 2.5 0 0 1 17 5.5v13a2.5 2.5 0 0 1-2.5 2.5h-5A2.5 2.5 0 0 1 7 18.5v-13A2.5 2.5 0 0 1 9.5 3zM11 18h2',
  'b-whatsapp': 'M5 19l1.2-3.6A8 8 0 1 1 12 20a8 8 0 0 1-3.6-.9z',
  'b-telegram': 'M20.5 4.5L3.5 11l5.5 2 2 6 3-4 4.5 3.5z',
  'b-hash': 'M9 4L7 20M17 4l-2 16M4 9h16M3.5 15h16',
  'b-tools': 'M14.5 6.5a4 4 0 0 0-5 5L4 17l3 3 5.5-5.5a4 4 0 0 0 5-5l-2.5 2.5-2.5-.5-.5-2.5z',
  'b-out': 'M14 5h5v14h-5M10 12h9M7 9l-3 3 3 3',
  'b-shield': 'M12 3l7 3v6c0 4.4-3 7.6-7 9-4-1.4-7-4.6-7-9V6z',
  'b-group': 'M13 8a3.5 3.5 0 1 1-7 0a3.5 3.5 0 1 1 7 0zM3 19a6.5 6.5 0 0 1 13 0M16 4.5a3.5 3.5 0 0 1 0 7M18 13.5a6.5 6.5 0 0 1 3 5.5',
  'b-table': 'M5 4h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2zM3 10h18M9 10v10',
  'b-checkbox': 'M6 4h12a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2zM8.5 12l2.5 2.5L16 9.5',
  // Voice (docs/spec/voice.md): the microphone, a recording's play, the
  // voice notes to sort, no network, a big figure's gauge and a language.
  'b-mic': 'M12 3a3 3 0 0 1 3 3v5a3 3 0 0 1-6 0V6a3 3 0 0 1 3-3zM5.5 11a6.5 6.5 0 0 0 13 0M12 17.5V21M8.5 21h7',
  'b-play': 'M8 5.5v13l10.5-6.5z',
  'b-inbox': 'M4 13h4l2 3h4l2-3h4M6.5 6h11L20 13v6H4v-6z',
  'b-cloud-off': 'M7 18h10a4 4 0 0 0 .6-7.95A6 6 0 0 0 6.1 9.2A4.5 4.5 0 0 0 7 18zM3 3l18 18',
  'b-gauge': 'M4 16a8 8 0 1 1 16 0M12 16l4-5',
  'b-globe': 'M21 12a9 9 0 1 1-18 0a9 9 0 1 1 18 0zM3 12h18M12 3c3 3.5 3 14.5 0 18M12 3c-3 3.5-3 14.5 0 18',
  'b-trash': 'M5 7h14M10 7V4h4v3M7 7l1 13h8l1-13',
  // The microphone's menu (docs/spec/mobile-app-look.md, "The mic's
  // menu"): Talk (the microphone with its sound), To sort (lines with a
  // tick), Recordings (a sound's bars) and Settings (a gear).
  'b-talk': 'M11 3a3 3 0 0 1 3 3v5a3 3 0 0 1-6 0V6a3 3 0 0 1 3-3zM4.5 11a6.5 6.5 0 0 0 13 0M11 17.5V21M18.5 5l2-2M19.5 9H22',
  'b-to-sort': 'M4 6h16M4 12h9M4 18h6M14 17.5l2.5 2.5 4.5-4.5',
  'b-wave': 'M4 10v4M8 7v10M12 4v16M16 8v8M20 10.5v3',
  // Attach's own (10 December 2026): Saved (a bookmark) and Make an
  // offer (a price tag), as the founder's demo drew them.
  'b-bookmark': 'M6 3h12v18l-6-4-6 4z',
  'b-tag': 'M20 12l-8 8-9-9V3h8zM7.5 7.5h.01',
  'b-gear': 'M15 12a3 3 0 1 1-6 0a3 3 0 1 1 6 0zM12 2.5v3M12 18.5v3M2.5 12h3M18.5 12h3M5.3 5.3l2.1 2.1M16.6 16.6l2.1 2.1M5.3 18.7l2.1-2.1M16.6 7.4l2.1-2.1',
  // A rating's star (12 December 2026): drawn filled, in the theme's
  // star colour when given and soft when not.
  'b-star': 'M12 3.2l2.7 5.6 6.1.8-4.5 4.2 1.1 6.1L12 17l-5.4 2.9 1.1-6.1-4.5-4.2 6.1-.8z',
};
