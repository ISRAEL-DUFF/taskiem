// The market's stand-in answers (docs/spec/taskiem-for-everyone.md §10.1):
// tiles, the first screen, a product's and a service's page and a
// service's free times, as the server sends them, for the market's tests
// and screenshots. Products and prices are the drawing's sample shops.

/// The market's clock in these tests: Saturday 12 December 2026, 11:00 in
/// Lagos.
final marketAt = DateTime.utc(2026, 12, 12, 10);

Map<String, dynamic> marketBiz(String id, String name, {double? km, bool open = true, bool checked = false, String area = 'Yaba'}) => {
  'id': id,
  'name': name,
  'area': area,
  'km': ?km,
  'open_now': open,
  'checked': checked,
  'photo': <String, dynamic>{},
};

Map<String, dynamic> product(String id, String name, int naira, {String business = 'b1', String bizName = 'Ada’s Kitchen', double? km = 1.2, String line = '', bool few = false, bool checked = false, double? stars, int? ratings}) => {
  'business': marketBiz(business, bizName, km: km, checked: checked),
  'item': {'id': id, 'kind': 'product', 'name': name, 'line': line, 'price_kobo': naira * 100, 'few_left': few, 'comes_to_you': false, 'rating_avg': ?stars, 'rating_count': ?ratings},
};

Map<String, dynamic> service(String id, String name, int naira, int minutes, {String business = 'b2', String bizName = 'Glow Beauty Lounge', double? km = 0.9, String? free, bool comes = false, double? stars, int? ratings}) => {
  'business': marketBiz(business, bizName, km: km),
  'item': {'id': id, 'kind': 'service', 'name': name, 'price_kobo': naira * 100, 'few_left': false, 'minutes': minutes, 'next_free': ?free, 'comes_to_you': comes, 'rating_avg': ?stars, 'rating_count': ?ratings},
};

final foodRow = [
  // Stars from 3 ratings: the small chops' 2 show none.
  product('p1', 'Jollof rice & chicken', 4500, line: 'Smoky party jollof, plantain', stars: 4.7, ratings: 128),
  product('p2', 'Zobo, 50cl', 800, business: 'b3', bizName: 'FreshPress Juices', km: 0.8, line: 'Chilled, with ginger', stars: 4.5, ratings: 12),
  product('p3', 'Small chops platter', 3500, business: 'b4', bizName: 'Kola’s Bakery', km: 2.1, line: 'Puff-puff, samosa, spring rolls', stars: 4.0, ratings: 2),
  product('p4', 'Goat meat pepper soup', 3500, line: 'Hot, peppery, with yam', few: true),
];

final fashionRow = [
  product('f1', 'Ankara kaftan', 25000, business: 'b5', bizName: 'Zuri Atelier', km: 3.4, line: 'Hand-cut Ankara print', few: true, checked: true),
  product('f2', 'Chef jacket', 18000, business: 'b5', bizName: 'Zuri Atelier', km: 3.4, line: 'Cotton, S to XL', checked: true),
  product('f3', 'Kitchen clogs, black', 12000, business: 'b5', bizName: 'Zuri Atelier', km: 3.4, line: 'Non-slip, sizes 38–44', checked: true),
];

final bookRow = [
  service('s1', 'Knotless braids, mid-back', 25000, 240, free: '2026-12-12T14:30:00Z', stars: 4.8, ratings: 64),
  service('s2', 'Men’s haircut and beard', 3500, 45, business: 'b6', bizName: 'Kings Cut Barbers', km: 1.4, free: '2026-12-12T12:00:00Z'),
  service('s3', 'Home deep clean, 3 rooms', 20000, 180, business: 'b7', bizName: 'Sparkle Cleaners', km: null, free: '2026-12-15T08:00:00Z', comes: true),
];

Map<String, dynamic> openNear(String id, String name) => {
  'business': id,
  'name': name,
  'photo': <String, dynamic>{},
  'category': 'food',
  'category_name': 'Food and drinks',
  'area': 'Yaba',
  'open_now': true,
  'line': 'Open now, closes at 21:00',
  'can_chat': true,
  'km': 1.2,
};

Map<String, dynamic> marketHome({String scope = 'area', String area = 'Yaba'}) => {
  'scope': scope,
  if (scope == 'area') 'area': area,
  'rows': [
    {'key': 'food', 'name': 'Food and drinks', 'items': foodRow},
    {'key': 'fashion', 'name': 'Fashion', 'items': fashionRow},
  ],
  'book': bookRow,
  'open_near': [openNear('b1', 'Ada’s Kitchen'), openNear('b3', 'FreshPress Juices')],
};

final _hours = {'days': List.filled(7, [
  {'open': '08:00', 'close': '21:00'},
])};

Map<String, dynamic> productPage({String? chat, String? connect}) => {
  'business': {
    'id': 'b1',
    'name': 'Ada’s Kitchen',
    'area': 'Yaba',
    'open_now': true,
    'line': 'Open now, closes at 21:00',
    'hours': _hours,
    'checked': false,
    'photo': <String, dynamic>{},
    'has_shop': true,
    'has_book': false,
    'chat': ?chat,
    'rating_avg': 4.6,
    'rating_count': 212,
  },
  'item': {
    'id': 'p1',
    'kind': 'product',
    'name': 'Jollof rice & chicken',
    'description': 'Smoky party jollof with a quarter chicken, plantain and coleslaw. Ready in about 25 minutes.',
    'price_kobo': 450000,
    'photos': <Object>[],
    'available': true,
    'few_left': 3,
    'choices': [
      {'name': 'Size', 'values': ['Small', 'Regular', 'Big']},
    ],
    'sizes': [
      {'id': 'p1-s', 'variant': {'Size': 'Small'}, 'price_kobo': 300000, 'available': true},
      {'id': 'p1-r', 'variant': {'Size': 'Regular'}, 'price_kobo': 450000, 'available': true},
      {'id': 'p1-b', 'variant': {'Size': 'Big'}, 'price_kobo': 600000, 'available': true},
      {'id': 'p1-x', 'variant': {'Size': 'Family'}, 'price_kobo': 900000, 'available': false},
    ],
    'comes_to_you': false,
    'open': true,
    'rating_avg': 4.7,
    'rating_count': 128,
    'reviews': [
      {'name': 'Chidi O.', 'stars': 5, 'words': 'Big portion, still hot when it came. The plantain was perfect.', 'date': '2026-12-10'},
      {'name': 'Funmi A.', 'stars': 4, 'words': 'Tasty, a little too much pepper for me.', 'date': '2026-12-08'},
    ],
  },
  'delivery': {
    'pickup': true,
    'pickup_address': '12 Herbert Macaulay Way, Yaba',
    'delivery': true,
    'zones': [
      {'name': 'Yaba', 'fee_kobo': 100000},
      {'name': 'Surulere, Ebute Metta', 'fee_kobo': 150000},
    ],
    'payment': 'after_accept',
  },
  'more': [foodRow[3], product('p5', 'Fried rice & turkey', 5200, line: 'With coleslaw and plantain')],
  'connect': ?connect,
};

Map<String, dynamic> servicePage({String? chat}) => {
  'business': {
    'id': 'b2',
    'name': 'Glow Beauty Lounge',
    'area': 'Yaba',
    'open_now': true,
    'line': 'Open now, closes at 19:00',
    'hours': _hours,
    'checked': true,
    'photo': <String, dynamic>{},
    'has_shop': false,
    'has_book': true,
    'chat': ?chat,
    'rating_avg': 4.7,
    'rating_count': 90,
  },
  'item': {
    'id': 's1',
    'kind': 'service',
    'name': 'Knotless braids, mid-back',
    'description': 'Neat knotless braids to mid-back, hair included in black or brown. Come with washed hair.',
    'price_kobo': 2500000,
    'photos': <Object>[],
    'available': true,
    'minutes': 240,
    'next_free': '2026-12-12T14:30:00Z',
    'comes_to_you': false,
    'open': true,
    'rating_avg': 4.8,
    'rating_count': 64,
    'reviews': [
      {'name': 'Ngozi E.', 'stars': 5, 'words': 'Neat and quick, done in under four hours.', 'date': '2026-12-05'},
    ],
  },
  'more': [bookRow[1]],
};

/// A service's free times: today's and Monday's.
Map<String, dynamic> serviceTimes(String? day) {
  final mon = day == '2026-12-14';
  return {
    'service': {'id': 's1', 'name': 'Knotless braids, mid-back', 'minutes': 240},
    'days': ['2026-12-12', '2026-12-14', '2026-12-15'],
    'day': mon ? '2026-12-14' : '2026-12-12',
    'times': mon
        ? ['2026-12-14T08:00:00Z', '2026-12-14T09:00:00Z', '2026-12-14T11:30:00Z', '2026-12-14T13:00:00Z']
        : ['2026-12-12T14:30:00Z', '2026-12-12T15:30:00Z'],
  };
}
