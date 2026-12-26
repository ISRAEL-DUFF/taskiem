// Worker D's additions to the Saved series world (film_saved_world.dart is
// shared and not edited): groups (Smartos), the 409 group offer, made kinds
// and the things of them (with what is sealed), and Taskiem's own chat on
// You (scripted with the server's exact words).
//
// SavedWorldD is a SavedWorld; its [also] answers the routes below first and
// lets the shared world answer the rest.
//
//   POST /v1/me/saved                 name taken -> 409 with group_offer (bank, person, place, provider)
//   POST /v1/me/saved/group           the thing saved and grouped with what has the name
//   PUT  /v1/me/saved/{id}/parts      a Smarto's parts set (Make main, Rename label, Remove from, Add a part)
//   POST /v1/me/saved/{id}/ungroup    a Smarto gone, its parts kept (name_to takes the name back)
//   POST/PUT /v1/me/saved-kinds       a kind made (count 0), changed
//   POST /v1/me/saved/{id}/reveal     a made kind's sealed values in full
//   GET/POST /v1/me/taskiem-chat      the chat on You, answered from a script of the server's own words
//   /v1/me/payments/p1…               a payment prepared to @ade, its accounts and Change

import 'dart:async';
import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/passkey.dart';

import 'film_saved_world.dart';
import 'passkey_test.dart' show FakePasskeys;
import 'pay_test.dart' show payment;
import 'saved_stub.dart' show savedKind, savedThing;

/// The phone's passkey check, held until the film lets it through (so the
/// phone's own prompt can be drawn first).
class FilmPasskeys extends FakePasskeys {
  Completer<void>? gate;
  @override
  Future<Map<String, dynamic>> get(Map<String, dynamic> publicKey) async {
    await gate?.future;
    return super.get(publicKey);
  }
}

/// Puts [FilmPasskeys] in place for the test (restored when it ends).
FilmPasskeys filmPasskeys() {
  final was = passkeys;
  addTearDown(() => passkeys = was);
  final k = FilmPasskeys();
  passkeys = k;
  return k;
}

const _shortBanks = {'guaranty trust bank': 'GTB', 'opay': 'Opay', 'access bank': 'Access', 'zenith bank': 'Zenith', 'kuda microfinance bank': 'Kuda'};

/// The label a part takes when it is grouped (engine/saved/smart.go Label).
String partLabel(Map<String, dynamic> x) {
  final d = (x['details'] as Map).cast<String, dynamic>();
  return switch (x['kind']) {
    'bank_account' => _shortBanks['${d['bank_name']}'.toLowerCase()] ?? '${d['bank_name']}',
    'person' => 'Phone',
    'provider_account' => '${d['provider']}',
    'text' => 'text',
    _ => '${x['title']}',
  };
}

/// A part as a Smarto lists it.
Map<String, dynamic> partOf(Map<String, dynamic> x, String label, bool main) => {
  'id': x['id'],
  'name': x['name'],
  'title': x['title'],
  'kind': x['kind'],
  'hint': x['hint'],
  'label': label,
  'main': main,
};

/// The things in the story that Bisi's own list holds besides the shared
/// ones: Ade's office, which Add a part can take.
Map<String, dynamic> adeOffice() => savedThing('m-ade-office', 'mine', 'place', 'ade-office', 'Ade’s office', 'Ikeja', {
  'line': '7 Obafemi Awolowo Way',
  'area': 'Ikeja',
  'landmark': 'Beside the bank',
});

/// A message of Taskiem's chat: [inbound] when Bisi said it.
Map<String, dynamic> chatMessage(String id, String text, {required bool inbound, String time = '11:55:00', Map<String, dynamic> extra = const {}}) => {
  'id': id,
  'channel': 'web',
  'inbound': inbound,
  'kind': 'text',
  'text': text,
  'created_at': '2026-11-24T${time}Z',
  ...extra,
};

class SavedWorldD extends SavedWorld {
  SavedWorldD({super.mine, super.business, super.passkeys}) {
    // Bisi has not chatted with anyone yet: the Chats list holds the Taskiem
    // chat and Start something (the shared shell's list is another story's).
    api.routes['GET /v1/me/conversations'] = (_) => {'chats': <Object>[], 'unread': 0, 'requests': 0, 'invites': 0, 'more': false};
  }

  /// A made kind's sealed values in full, by thing id.
  final Map<String, Map<String, String>> hidden = {};

  int _g = 0;

  // ---- Taskiem's chat on You

  /// What was said and answered so far.
  final history = <Map<String, dynamic>>[];

  /// Answers by what is said (lower case, trimmed): the messages Taskiem
  /// sends back, each [text] with the extras ('buttons', 'kind', 'payment'…).
  /// Called with the words typed; null = no answer.
  List<Map<String, dynamic>>? Function(String said)? chatAnswer;

  int _msg = 0;

  /// Installs the chat routes on the shell.
  void installChat() {
    api.routes['GET /v1/me/taskiem-chat'] = (r) => {'messages': r.url.queryParameters.containsKey('after') ? <Object>[] : history};
    api.routes['GET /v1/me/chat/actions'] = (_) => {'topics': <Object>[]};
    api.routes['POST /v1/me/taskiem-chat'] = (r) {
      final b = api.body(r);
      final said = '${b['text'] ?? b['reply'] ?? ''}'.trim();
      final secs = 10 + 12 * history.length;
      String at(int s) => '11:${(50 + (secs + s) ~/ 60).toString().padLeft(2, '0')}:${((secs + s) % 60).toString().padLeft(2, '0')}';
      final mine = chatMessage('c${++_msg}', said, inbound: true, time: at(0));
      final out = <Map<String, dynamic>>[mine];
      var i = 1;
      for (final m in chatAnswer?.call(said.toLowerCase()) ?? const <Map<String, dynamic>>[]) {
        out.add({
          'id': 'c${++_msg}',
          'channel': 'web',
          'inbound': false,
          'kind': 'text',
          'created_at': '2026-11-24T${at(i++)}Z',
          ...m,
        });
      }
      history.addAll(out);
      return {'messages': out};
    };
  }

  // ---- a payment prepared to @ade, and Change

  /// A payment to Ade from one of his accounts ([gtb]: the GTBank one).
  Map<String, dynamic> adePayment(String id, {required bool gtb}) => {
    ...payment(
      id,
      payee: 'Ade',
      name: 'ADE OLUWASEUN',
      bank: gtb ? 'Guaranty Trust Bank' : 'OPay',
      account: gtb ? '••5432' : '••4567',
      kobo: 2000000,
      purpose: 'other',
      at: '2026-11-24T11:57:00Z',
    ),
    'personal': true,
    'saved_id': gtb ? 'm-ade-gtb' : 'm-ade-opay',
    'smart': {'id': 'm-ade', 'name': 'ade', 'label': gtb ? 'GTB' : 'Opay'},
  };

  /// Routes for the card of a payment to @ade and its Change (GTBank first).
  void installAdePayment() {
    final gtbThing = byId(mine, 'm-ade-gtb')!;
    final opayThing = byId(mine, 'm-ade-opay')!;
    final parts = [partOf(gtbThing, 'GTB', true), partOf(opayThing, 'Opay', false)];
    var onGtb = true;
    api.routes['GET /v1/me/payments/p1'] = (_) => {'payment': adePayment('p1', gtb: true)};
    api.routes['GET /v1/me/payments/p2'] = (_) => {'payment': adePayment('p2', gtb: onGtb)};
    api.routes['GET /v1/me/payments/p1/choices'] = (_) => {
      'smart': {'id': 'm-ade', 'name': 'ade', 'label': 'GTB'},
      'choices': [
        {'part': parts[0], 'taken': true},
        {'part': parts[1], 'taken': false},
      ],
    };
    api.routes['POST /v1/me/payments/p1/change'] = (_) {
      onGtb = false;
      return {
        'payment': adePayment('p2', gtb: false),
        // The card's words written again for the account now taken.
        'card_text': 'Ready to pay ₦20,000 to Ade (ADE OLUWASEUN) · @ade Opay, OPay ••4567, for lunch.\nThe fee shows after paying.',
      };
    };
  }

  // ---- the shared world's routes, with the ones above first

  @override
  Future<http.Response?> also(http.Request req) async {
    final p = req.url.path;
    final m = req.method;
    Map<String, dynamic> body() => req.body.isEmpty ? <String, dynamic>{} : jsonDecode(req.body) as Map<String, dynamic>;

    // A name taken: the offer to group (409 group_offer).
    if (m == 'POST' && (p == '/v1/me/saved' || p == '/v1/saved')) {
      final me = p == '/v1/me/saved';
      final b = body();
      final holder = listOf(me).where((x) => x['name'] == b['name']).firstOrNull;
      if (holder != null && const {'bank_account', 'person', 'place', 'provider_account', 'smart'}.contains(holder['kind'])) {
        return SavedWorld.json({
          'error': '@${holder['name']} is taken. Group them under @${holder['name']}?',
          'name_taken': true,
          'group_offer': _offer(me, holder, b),
        }, 409);
      }
    }

    // Group: the new thing saved under its own name, grouped with the holder.
    final gm = RegExp(r'^/v1/(me/)?saved/group$').firstMatch(p);
    if (gm != null && m == 'POST') {
      final me = gm.group(1) != null;
      final b = body();
      final name = '${b['name']}';
      final list = listOf(me);
      final owner = me ? SavedOwner.mine : SavedOwner.business;
      final holder = list.where((x) => x['name'] == name).first;
      final saved = (b['saved'] as Map).cast<String, dynamic>();
      final offer = _offer(me, holder, saved);
      final added = make(owner, {...saved, 'name': offer['new_name']});
      list.add(added);
      Map<String, dynamic> smart;
      if (holder['kind'] == 'smart') {
        smart = holder;
        _setParts(smart, [
          for (final q in (holder['parts'] as List).cast<Map<String, dynamic>>()) {'id': q['id'], 'label': q['label'], 'main': q['main']},
          {'id': added['id']},
        ], list);
      } else {
        holder['name'] = offer['holder_name'];
        smart = savedThing('${me ? 'm' : 'b'}-g${++_g}', me ? 'mine' : 'business', 'smart', name, '${holder['title']}', '', <String, dynamic>{});
        _setParts(smart, [
          {'id': holder['id'], 'label': offer['holder_label'], 'main': true},
          {'id': added['id'], 'label': offer['new_label']},
        ], list);
        list.add(smart);
      }
      return SavedWorld.json({'saved': smart, 'added': added}, 201);
    }

    // A Smarto's parts set, and a Smarto ungrouped.
    final pm = RegExp(r'^/v1/(me/)?saved/([^/]+)/(parts|ungroup)$').firstMatch(p);
    if (pm != null && (m == 'PUT' || m == 'POST')) {
      final me = pm.group(1) != null;
      final list = listOf(me);
      final smart = byId(list, Uri.decodeComponent(pm.group(2)!));
      if (smart == null) return SavedWorld.json({'error': 'Not found'}, 404);
      if (pm.group(3) == 'parts') {
        final sent = (body()['parts'] as List).cast<Map<String, dynamic>>();
        if (sent.isEmpty) {
          list.remove(smart);
          return SavedWorld.json({'removed': true});
        }
        _setParts(smart, sent, list);
        if (sent.length == 1) {
          return SavedWorld.json({
            'saved': smart,
            'name_back': {'part': sent.single['id'], 'name': smart['name'], 'smart': smart['id']},
          });
        }
        return SavedWorld.json({'saved': smart});
      }
      final to = body()['name_to'];
      list.remove(smart);
      if (to != null) {
        final part = byId(list, '$to');
        if (part != null) {
          part['name'] = smart['name'];
          part['title'] = smart['title'];
        }
      }
      return SavedWorld.json({}, 204);
    }

    // A kind made: nothing is saved of it yet.
    final km = RegExp(r'^/v1/(me/)?saved-kinds$').firstMatch(p);
    if (km != null && m == 'POST') {
      final b = body();
      final k = savedKind('k-${++_g}', '${b['name']}', [
        for (final f in (b['fields'] as List)) {...(f as Map<String, dynamic>), 'key': f['key'] ?? '${f['label']}'.toLowerCase().replaceAll(' ', '_')},
      ]);
      k['count'] = 0;
      (km.group(1) != null ? myKinds : kinds).add(k);
      return SavedWorld.json({'kind': k}, 201);
    }

    // A made kind's sealed values, shown in full.
    final rm = RegExp(r'^/v1/(me/)?saved/([^/]+)/reveal$').firstMatch(p);
    if (rm != null && m == 'POST' && hidden.containsKey(rm.group(2))) {
      return SavedWorld.json({'values': hidden[rm.group(2)]});
    }

    return super.also(req);
  }

  /// A thing of a made kind: its sealed values kept apart and shown masked.
  @override
  Map<String, dynamic> make(SavedOwner owner, Map<String, dynamic> body) {
    if (body['kind'] != 'custom') return super.make(owner, body);
    final me = owner == SavedOwner.mine;
    final kind = (me ? myKinds : kinds).firstWhere((k) => k['id'] == body['kind_id']);
    final id = '${me ? 'm' : 'b'}-c${++_g}';
    final values = <String, dynamic>{};
    final sealed = <String, String>{};
    final shown = <String>[];
    for (final f in (kind['fields'] as List).cast<Map<String, dynamic>>()) {
      final v = '${(body['values'] as Map?)?[f['key']] ?? ''}';
      if (v.isEmpty) continue;
      if (f['sensitive'] == true) {
        sealed['${f['key']}'] = v;
        values['${f['key']}'] = '••${v.substring(v.length - 4)}';
      } else {
        values['${f['key']}'] = v;
        shown.add(v);
      }
    }
    hidden[id] = sealed;
    kind['count'] = ((kind['count'] as int?) ?? 0) + 1;
    return savedThing(id, owner.name, 'custom', '${body['name']}', '${body['title']}', shown.take(2).join(' · '), <String, dynamic>{}, kindId: '${kind['id']}', values: values);
  }

  /// The offer a taken name gets (api/saved_smart.go groupOfferTx).
  Map<String, dynamic> _offer(bool me, Map<String, dynamic> holder, Map<String, dynamic> body) {
    final name = '${holder['name']}';
    final newThing = {
      'kind': body['kind'],
      'title': body['title'],
      'details': {'bank_name': body['bank_name'], ...?(body['details'] as Map?)?.cast<String, dynamic>()},
    };
    String free(String label) => '$name-${label.toLowerCase().replaceAll(RegExp(r'[^a-z0-9]+'), '-')}';
    final newLabel = partLabel(newThing);
    final offer = <String, dynamic>{'name': name, 'holder': holder, 'new_label': newLabel, 'new_name': free(newLabel)};
    if (holder['kind'] == 'smart') {
      offer['parts'] = holder['parts'];
    } else {
      final l = partLabel(holder);
      offer['holder_label'] = l;
      offer['holder_name'] = free(l);
    }
    return offer;
  }

  /// A Smarto's parts set from [sent] ({id, label?, main?}): each part found
  /// in [list], one main of each kind, the hint the labels joined.
  void _setParts(Map<String, dynamic> smart, List<Map<String, dynamic>> sent, List<Map<String, dynamic>> list) {
    final had = {for (final q in ((smart['parts'] as List?) ?? const []).cast<Map<String, dynamic>>()) q['id']: q};
    final parts = <Map<String, dynamic>>[];
    for (final s in sent) {
      final x = byId(list, '${s['id']}')!;
      final label = (s['label'] ?? had[s['id']]?['label'] ?? partLabel(x)) as String;
      final main = (s['main'] ?? had[s['id']]?['main'] ?? !parts.any((q) => q['kind'] == x['kind'])) as bool;
      parts.add(partOf(x, label, main));
    }
    smart['parts'] = parts;
    smart['hint'] = parts.map((q) => q['label']).join(' · ');
  }
}
