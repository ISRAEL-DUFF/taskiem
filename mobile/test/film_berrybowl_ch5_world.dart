// The story's world for the four Berrybowl Kitchen films of chapter 5 (video/
// berrybowl): the recorded answers with the signed-in person renamed (Bisi
// Adeyemi the owner, Tunde the cashier, Sam the shift manager, of Berrybowl
// Kitchen), and the Taskiem chat's usual empty answers. Not a test.

import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart' show Auth;

import 'support.dart';

http.Response bbOk(Object body) => http.Response.bytes(utf8.encode(jsonEncode(body)), 200, headers: {'content-type': 'application/json; charset=utf-8'});

/// Who is signed in: their name, and the roles and permissions that role has
/// (owner: all the fixture's; cashier and shift manager: the counter's).
Map<String, dynamic> bbMe(Fixture f, {String person = 'Bisi Adeyemi', String role = 'owner'}) {
  final me = Map<String, dynamic>.from(f.json('/v1/me'));
  me['tenant_name'] = 'Berrybowl Kitchen';
  me['user'] = {...(me['user'] as Map<String, dynamic>), 'name': person, 'email': '${person.split(' ').first.toLowerCase()}@berrybowl.example'};
  if (role != 'owner') {
    me['roles'] = [role];
    me['permissions'] = ['table.edit', 'table.read', 'order.handle'];
  }
  return me;
}

void bbSignedIn(Auth a, Fixture f, {String person = 'Bisi Adeyemi', String role = 'owner'}) => a.me = Me.fromJson(bbMe(f, person: person, role: role));

/// The answers every film here shares; null for anything else.
http.Response? bbBase(http.Request req, Fixture f, {String person = 'Bisi Adeyemi', String role = 'owner'}) {
  if (req.method != 'GET') return null;
  switch (req.url.path) {
    case '/v1/me':
      return bbOk(bbMe(f, person: person, role: role));
    case '/v1/chat-alerts':
      return bbOk({'alerts': <Object>[]});
    case '/v1/chat-refs':
      return bbOk({'refs': <Object>[]});
  }
  return null;
}
