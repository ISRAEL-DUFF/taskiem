// Payroll's web links in the app (docs/spec/mobile-app.md §9.3;
// docs/spec/chat-pay-people.md): the /payroll/… addresses the server sends
// in Taskiem's words, its menu, its notifications and links (an account
// change waiting, a run, My pay), each opening the app's own screen. One
// place, so the chat's link, a menu row's page and a notification's link
// open the same screen.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import 'live.dart' show ChatLive;
import 'payroll_page.dart' show PayrollPage, PayrollStaffPage;
import 'payroll_run.dart' show PayrollRunPage;
import 'payroll_schedules.dart' show PayrollSchedulesPage;
import 'payroll_settings.dart' show PayrollSettingsPage;
import 'payroll_team.dart' show MyPayPage, PayrollChangesPage, PayrollTeamPage;
import 'payslip.dart' show PayslipPage;

/// Which payroll screen a web path is, and its id (a run, a payslip).
enum PayrollScreen { payroll, staff, team, changes, settings, schedules, run, myPay, myPayslip }

typedef PayrollRoute = ({PayrollScreen screen, String id});

final _payrollPath = RegExp(r'^/payroll(?:/(staff|team|account-changes|settings|schedules|me|runs/([^/]+)|me/payslips/([^/]+)))?/?$');

/// The payroll screen [path] (a path, its question ignored) is, or null
/// for an address the app has no screen for.
PayrollRoute? payrollRouteOf(String path) {
  final p = Uri.tryParse(path)?.path;
  if (p == null) return null;
  final m = _payrollPath.firstMatch(p);
  if (m == null) return null;
  String id(String s) {
    try {
      return Uri.decodeComponent(s);
    } on FormatException {
      return '';
    }
  }

  if (m[2] != null) {
    final run = id(m[2]!);
    return run.isEmpty ? null : (screen: PayrollScreen.run, id: run);
  }
  if (m[3] != null) {
    final slip = id(m[3]!);
    return slip.isEmpty ? null : (screen: PayrollScreen.myPayslip, id: slip);
  }
  final screen = switch (m[1]) {
    null => PayrollScreen.payroll,
    'staff' => PayrollScreen.staff,
    'team' => PayrollScreen.team,
    'account-changes' => PayrollScreen.changes,
    'settings' => PayrollScreen.settings,
    'schedules' => PayrollScreen.schedules,
    _ => PayrollScreen.myPay,
  };
  return (screen: screen, id: '');
}

/// The app's screen for a payroll web path, or null when it has none.
/// [live] is the chat's stream, for Payroll and Account changes to follow.
Widget? payrollPageOf(Auth auth, String path, {String backLabel = 'Back', ChatLive? live}) {
  final r = payrollRouteOf(path);
  if (r == null) return null;
  return switch (r.screen) {
    PayrollScreen.payroll => PayrollPage(auth: auth, backLabel: backLabel, live: live),
    PayrollScreen.staff => PayrollStaffPage(auth: auth, backLabel: backLabel),
    PayrollScreen.team => PayrollTeamPage(auth: auth, backLabel: backLabel),
    PayrollScreen.changes => PayrollChangesPage(auth: auth, backLabel: backLabel, live: live),
    PayrollScreen.settings => PayrollSettingsPage(auth: auth, backLabel: backLabel),
    PayrollScreen.schedules => PayrollSchedulesPage(auth: auth, backLabel: backLabel),
    PayrollScreen.run => PayrollRunPage(auth: auth, run: r.id, backLabel: backLabel),
    PayrollScreen.myPay => MyPayPage(auth: auth, backLabel: backLabel),
    PayrollScreen.myPayslip => PayslipPage(auth: auth, payslip: r.id, own: true, backLabel: backLabel),
  };
}
