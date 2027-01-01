// A company's own PIN is locked here, on the phone, with that company's
// public key and for one request alone (docs/contracts/app-v1.md, "Your
// PIN"): a JWE, ECDH-ES with A256GCM, that Taskiem's servers pass on and
// cannot open. The web's lib/lockpin.ts does the same.

import 'dart:convert';
import 'dart:math';
import 'dart:typed_data';

import 'package:crypto/crypto.dart' show sha256;
import 'package:pointycastle/api.dart' show AEADParameters, KeyParameter, ParametersWithRandom;
import 'package:pointycastle/block/aes.dart';
import 'package:pointycastle/block/modes/gcm.dart';
import 'package:pointycastle/ecc/api.dart';
import 'package:pointycastle/ecc/curves/prime256v1.dart';
import 'package:pointycastle/key_generators/api.dart' show ECKeyGeneratorParameters;
import 'package:pointycastle/key_generators/ec_key_generator.dart';
import 'package:pointycastle/random/fortuna_random.dart';

String _b64(List<int> b) => base64Url.encode(b).replaceAll('=', '');
Uint8List _word(int n) => Uint8List(4)..buffer.asByteData().setUint32(0, n);
List<int> _counted(String s) => [..._word(utf8.encode(s).length), ...utf8.encode(s)];

BigInt _number(List<int> b) => b.fold(BigInt.zero, (n, x) => (n << 8) | BigInt.from(x));
Uint8List _bytes32(BigInt n) {
  final out = Uint8List(32);
  for (var i = 31; i >= 0; i--, n >>= 8) {
    out[i] = (n & BigInt.from(255)).toInt();
  }
  return out;
}

Uint8List _random(int n) {
  final r = Random.secure();
  return Uint8List.fromList([for (var i = 0; i < n; i++) r.nextInt(256)]);
}

/// The company's key as the server passes it on: a point on P-256.
ECPoint _theirs(ECDomainParameters p, Map<String, dynamic> key) {
  final x = _number(base64Url.decode(base64Url.normalize('${key['x']}'))), y = _number(base64Url.decode(base64Url.normalize('${key['y']}')));
  final q = p.curve.createPoint(x, y);
  if (key['crv'] != 'P-256' || q.y! * q.y! != (q.x! * q.x! + p.curve.a!) * q.x! + p.curve.b!) throw const FormatException('not a key on P-256');
  return q;
}

/// [pin], locked with the company's [key] for the turn [request].
String lockPin(String pin, {required Map<String, dynamic> key, required String keyId, required String request}) {
  final p = ECCurve_prime256v1();
  final theirs = _theirs(p, key);
  final own = (ECKeyGenerator()..init(ParametersWithRandom(ECKeyGeneratorParameters(p), FortunaRandom()..seed(KeyParameter(_random(32)))))).generateKeyPair();
  final shared = _bytes32((theirs * own.privateKey.d)!.x!.toBigInteger()!);
  final mine = own.publicKey.Q!;
  // RFC 7518 §4.6.2, with nothing for who sends it and the request's number
  // for whom it is.
  final lock = sha256.convert([..._word(1), ...shared, ..._counted('A256GCM'), ..._word(0), ..._counted(request), ..._word(256)]).bytes;
  final head = _b64(
    utf8.encode(
      jsonEncode({
        'alg': 'ECDH-ES',
        'enc': 'A256GCM',
        'kid': keyId,
        'apv': _b64(utf8.encode(request)),
        'epk': {'kty': 'EC', 'crv': 'P-256', 'x': _b64(_bytes32(mine.x!.toBigInteger()!)), 'y': _b64(_bytes32(mine.y!.toBigInteger()!))},
      }),
    ),
  );
  final iv = _random(12);
  final gcm = GCMBlockCipher(AESEngine())..init(true, AEADParameters(KeyParameter(Uint8List.fromList(lock)), 128, iv, Uint8List.fromList(utf8.encode(head))));
  final out = gcm.process(Uint8List.fromList(utf8.encode(jsonEncode({'pin': pin, 'request': request}))));
  final at = out.length - 16;
  return [head, '', _b64(iv), _b64(out.sublist(0, at)), _b64(out.sublist(at))].join('.');
}
