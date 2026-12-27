// What Taskiem can be asked (`GET /v1/chat/actions`), for the Tools tray's
// tab Ask Taskiem.

Map<String, dynamic> _act(String id, String title, String icon) => {'id': id, 'title': title, 'line': 'Its line', 'icon': icon, 'does': 'shows', 'opens': 'answer'};
Map<String, dynamic> _topic(String id, String name, String icon, [List<Map<String, dynamic>>? actions]) =>
    {'id': id, 'name': name, 'icon': icon, 'color': 'teal', 'actions': actions ?? [_act('$id.a', name, icon)]};

final topicsAnswer = {
  'topics': [
    _topic('sales', 'Sales', 'sell'),
    _topic('riders', 'Riders', 'rider', [
      _act('riders.list', 'Your riders, and who’s free', 'rider'),
      _act('riders.add', 'Add a rider', 'rider'),
      _act('riders.give', 'Give an order to a rider', 'rider'),
      _act('riders.today', 'Today’s deliveries', 'rider'),
      _act('riders.back', 'Take an order back', 'rider'),
      _act('riders.auto', 'Offer every order to riders', 'rider'),
    ]),
    _topic('stock', 'Stock', 'stock'),
    _topic('orders', 'Orders', 'orders'),
    _topic('money', 'Money', 'money'),
    _topic('owe', 'Who owes you', 'customers'),
    _topic('staff', 'Staff and tasks', 'tasks'),
    _topic('auto', 'Automations', 'workflows'),
    _topic('saved', 'Saved things', 'saved'),
  ],
};
