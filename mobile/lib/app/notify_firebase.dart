// The phone's notifications through Firebase (lib/app/notify.dart's
// PushPlatform): started from the server's values, kept on Android for when
// the phone starts the app for a notification (TaskiemApplication.kt).

import 'dart:async';
import 'dart:io' show Platform;

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/services.dart';

import '../api/api.g.dart';
import 'config.dart';
import 'notify.dart';

class FirebasePush implements PushPlatform {
  static const _native = MethodChannel('taskiem/notify');

  bool _started = false;

  FirebaseMessaging get _m => FirebaseMessaging.instance;

  @override
  String get platform => Platform.isIOS ? 'ios' : 'android';

  @override
  int get draws => Platform.isAndroid ? 1 : 0;

  @override
  Future<bool> start(AppConfigPushFcm v) async {
    if (_started) return true;
    final appId = Platform.isIOS ? v.appIdIos : v.appIdAndroid;
    if (appId == null || appId.isEmpty) return false;
    try {
      if (Platform.isAndroid) {
        await _native.invokeMethod<void>('keep', {
          'api_key': v.apiKey,
          'app_id': appId,
          'project_id': v.projectId,
          'sender_id': v.senderId,
          // Where a notification's picture is read, and its Reply sent.
          'server': taskiemUrl,
        });
      }
      if (Firebase.apps.isEmpty) {
        try {
          await Firebase.initializeApp(
            options: FirebaseOptions(apiKey: v.apiKey, appId: appId, messagingSenderId: v.senderId, projectId: v.projectId),
          );
        } on FirebaseException catch (e) {
          // Started already at the app's start, from the values kept then
          // (the server's changed values take over at the next start).
          if (e.code != 'duplicate-app') rethrow;
        }
      }
      // An iPhone shows nothing itself while the app is in front, as Android does.
      await _m.setForegroundNotificationPresentationOptions(alert: false, badge: true, sound: false);
      _started = true;
      return true;
    } on Object {
      return false;
    }
  }

  // Android 13 and later says denied while it can still ask again (it stops
  // asking after the second no: deniedPermanently); an iPhone's denied is final.
  static PushPermission _of(AuthorizationStatus s) => switch (s) {
    AuthorizationStatus.authorized || AuthorizationStatus.provisional => PushPermission.granted,
    AuthorizationStatus.deniedPermanently => PushPermission.denied,
    AuthorizationStatus.denied => Platform.isIOS ? PushPermission.denied : PushPermission.notAsked,
    AuthorizationStatus.notDetermined => PushPermission.notAsked,
  };

  @override
  Future<PushPermission> permission() async {
    try {
      return _of((await _m.getNotificationSettings()).authorizationStatus);
    } on Object {
      return PushPermission.notAsked;
    }
  }

  @override
  Future<PushPermission> ask() async {
    try {
      return _of((await _m.requestPermission()).authorizationStatus);
    } on Object {
      return PushPermission.denied;
    }
  }

  @override
  Future<String?> token() async {
    try {
      // An iPhone has a token only once Apple has given the app its own.
      if (Platform.isIOS) {
        for (var i = 0; i < 10 && await _m.getAPNSToken() == null; i++) {
          await Future<void>.delayed(const Duration(milliseconds: 500));
        }
      }
      // The registration token FCM's HTTP v1 sends to (the server's
      // push.ValidToken); its newer installation ids are not taken there yet.
      // ignore: deprecated_member_use
      return await _m.getToken();
    } on Object {
      return null;
    }
  }

  @override
  // ignore: deprecated_member_use
  Stream<String> get tokenChanged => _m.onTokenRefresh;

  static Map<String, String> _data(RemoteMessage m) => {for (final e in m.data.entries) e.key: '${e.value}'};

  // A tap on a notification the app drew itself (Android: Notes.kt), kept by
  // MainActivity until taken.
  final _drawnTaps = StreamController<Map<String, String>>.broadcast();

  Future<Map<String, String>?> _takeTapped() async {
    if (!Platform.isAndroid) return null;
    return _native.invokeMapMethod<String, String>('take');
  }

  Future<void> _nativeCall(MethodCall call) async {
    if (call.method != 'tapped') return;
    final t = await _takeTapped();
    if (t != null) _drawnTaps.add(t);
  }

  @override
  Future<Map<String, String>?> openedFrom() async {
    try {
      _native.setMethodCallHandler(_nativeCall);
      final drawn = await _takeTapped();
      if (drawn != null) return drawn;
      final m = await _m.getInitialMessage();
      return m == null ? null : _data(m);
    } on Object {
      return null;
    }
  }

  @override
  Stream<Map<String, String>> get opened {
    late final StreamController<Map<String, String>> all;
    final subs = <StreamSubscription<Object?>>[];
    all = StreamController(
      onListen: () => subs
        ..add(FirebaseMessaging.onMessageOpenedApp.map(_data).listen(all.add))
        ..add(_drawnTaps.stream.listen(all.add)),
      onCancel: () => Future.wait([for (final s in subs) s.cancel()]),
    );
    return all.stream;
  }

  @override
  Stream<PushNote> get arrived => FirebaseMessaging.onMessage.map(
    // One the app would have drawn itself comes with its words in the data.
    (m) => PushNote(title: m.notification?.title ?? m.data['title'] as String? ?? 'Taskiem', body: m.notification?.body ?? m.data['body'] as String? ?? '', data: _data(m)),
  );

  @override
  Future<void> forget() async {
    // ignore: deprecated_member_use
    if (_started) await _m.deleteToken();
  }

  @override
  Future<void> clearShown() async {
    try {
      if (Platform.isAndroid) await _native.invokeMethod<void>('clear');
    } on Object {
      // Left in the tray.
    }
  }

  @override
  Future<void> seen(String tag) async {
    try {
      if (Platform.isAndroid && tag.isNotEmpty) await _native.invokeMethod<void>('seen', tag);
    } on Object {
      // Left in the tray.
    }
  }

  @override
  Future<void> unkeep() async {
    try {
      if (Platform.isAndroid) await _native.invokeMethod<void>('keep', null);
    } on Object {
      // Kept: Firebase starts with it and nothing comes.
    }
  }
}
