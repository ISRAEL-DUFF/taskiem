// Pay several people (P3; docs/spec/chat-pay-people.md "Pay several
// people"): the Pay sheet with a list. Rows come from saved accounts,
// riders (what each is due, GET /v1/riders/pay), staff with an account
// linked (GET /v1/payments/staff) or a pasted list (read by
// POST /v1/payment-batches/read, a line that cannot be read kept to fix),
// or a photo of a list, read on the phone and sent as words (`from:
// "photo"`) through the same flow;
// each row is who, how much and what for. Check prepares the batch (POST
// /v1/payment-batches): each row as one payment is, those failing a check
// held out in amber with why. One passkey sends the rows shown (money.pay.
// batch on batch:<id>, POST …/{id}/confirm with the row ids), and each row
// fills in as it goes; the failed ones can be paid again, an owner gives
// the OK for every row that waits for it with one passkey, and a batch
// from before can be made again (copy_of).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../kit/forms.dart' show FormProblem, errorWords, nairaText;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/tap_area.dart' show TapArea;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pages.dart' show TkSoftCta;
import '../kit/open_saved.dart' show showTkGoRows;
import '../kit/open_school.dart' show TkPageFigure;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'deal.dart' show dealKobo;
import 'groups.dart' show pickOneOf;
import 'pay_collect.dart' show PayList, collectedRow, toPayWords;
import 'pay_confirm.dart' show confirmPaymentInApp, severalNeedPasskey;
import 'pay_sheet.dart';
import 'photo_text.dart' show PhotoAI, PhotoReadingLine, onePersonALine, readPhotoFromPhone, readPhotoWithAI, readingPhoto;
import 'saved_fill.dart' show readSaved;
import 'wallet_page.dart' show readWallet, showAddMoney;
import 'words.dart' show CardTone, naira;

/// The most people a batch takes, as the server does.
const payManyMost = 100;

/// "1 person", "3 people".
String peopleWords(int n) => '$n ${n == 1 ? 'person' : 'people'}';

/// What a purpose key says, in the Pay sheet's words ("a delivery").
String purposeSaid(String key) => payPurposes.where((p) => p.$2 == key).firstOrNull?.$1 ?? '';

String _capital(String w) => w.isEmpty ? w : w[0].toUpperCase() + w.substring(1);

/// One person to pay in the list being filled: who (and how they are
/// paid: a saved account, a rider, or an account number and bank), how
/// much and what for.
class PayRow {
  PayRow({required this.who, this.sub = '', required this.ask, int? kobo, this.purpose = '', this.purposeNote = '', this.bank = '', this.number = '', this.collected})
    : amount = TextEditingController(text: kobo == null || kobo <= 0 ? '' : nairaText(kobo)),
      keptKobo = kobo,
      keptPurpose = purpose;

  /// A row of the person's list collected from messages: its id there,
  /// and its amount and purpose as the server last kept them.
  final String? collected;
  int? keptKobo;
  String keptPurpose;

  /// Its amount kept on the server a moment after it is typed.
  Timer? keep;

  /// "@bayo", "Musa", "Account ••6789".
  final String who;
  final String sub;

  /// How the server finds them: saved_id (and mine), payee, rider_id.
  final Map<String, dynamic> ask;
  final TextEditingController amount;

  /// The server's key (delivery); empty while not chosen.
  String purpose;

  /// What it is for in the words of its line, while [purpose] is other.
  final String purposeNote;

  /// For an account number not saved: the number, and the bank chosen.
  final String number;
  String bank;

  /// Why the server held it out, when it did.
  String? held;

  int? get kobo => dealKobo(amount.text.trim());

  bool get needsBank => number.isNotEmpty && bank.isEmpty;

  Map<String, dynamic> body() => {
    ...ask,
    if (number.isNotEmpty) ...{'account_number': number, 'bank_name': bank},
    'amount_kobo': kobo,
    'purpose': purpose,
    if (purpose == 'other' && purposeNote.isNotEmpty) 'purpose_note': purposeNote,
  };
}

/// The riders due something, as rows to pay (to the bank kept for their
/// payouts, for deliveries); [noBank], how many are due with no bank
/// account, and [off], who they are, with why.
Future<({List<PayRow> rows, int noBank, List<(String, String)> off})> ridersDue(Auth auth) async {
  final r = (await auth.transport.send('GET', '/v1/riders/pay') as Map).cast<String, dynamic>();
  final rows = <PayRow>[];
  final off = <(String, String)>[];
  for (final l in (r['lines'] as List? ?? const []).whereType<Map<String, dynamic>>()) {
    final net = (l['net_kobo'] as num?)?.toInt() ?? 0;
    final id = l['rider_id'] as String? ?? '';
    if (net <= 0 || id.isEmpty) continue;
    final bank = l['bank'] as String? ?? '';
    if (bank.isEmpty) {
      off.add((l['rider'] as String? ?? 'A rider', 'No bank account yet. Add one in Pay riders.'));
      continue;
    }
    final n = (l['deliveries'] as num?)?.toInt() ?? 0;
    rows.add(
      PayRow(
        who: l['rider'] as String? ?? 'A rider',
        sub: ['$n ${n == 1 ? 'delivery' : 'deliveries'}', bank].join(' · '),
        ask: {'rider_id': id},
        kobo: net,
        purpose: 'delivery',
      ),
    );
  }
  return (rows: rows, noBank: off.length, off: off);
}

/// The staff with an account linked, as rows to pay (to that account, for
/// wages); [off], those without one, by name, with why.
Future<({List<PayRow> rows, List<(String, String)> off})> staffPayable(Auth auth) async {
  Map<String, dynamic> map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};
  String str(Object? v) => v as String? ?? '';
  // The payers' staff list (GET /v1/payments/staff): each with where they
  // are paid, for anyone who may pay.
  final pages = [for (final x in (map(await auth.transport.send('GET', '/v1/payments/staff'))['staff'] as List? ?? const [])) map(x)];
  final rows = <PayRow>[];
  final off = <(String, String)>[];
  for (final x in pages) {
    final id = str(x['user_id']);
    if (id.isEmpty) continue;
    final name = str(x['name']).isNotEmpty ? str(x['name']) : (str(x['email']).isNotEmpty ? str(x['email']) : 'Someone');
    if (x['unread'] == true) {
      off.add((name, 'Their page could not be read just now'));
      continue;
    }
    final a = x['pay_account'] is Map ? map(x['pay_account']) : null;
    if (a == null) {
      off.add((name, 'No account linked: an owner links one on their page'));
      continue;
    }
    final bank = [str(a['bank_name']), if (str(a['last4']).isNotEmpty) '••${str(a['last4'])}'].where((w) => w.isNotEmpty).join(' ');
    rows.add(PayRow(who: name, sub: ['Staff', bank].where((w) => w.isNotEmpty).join(' · '), ask: {'staff_id': id}, purpose: 'wages'));
  }
  return (rows: rows, off: off);
}

/// Opens Pay several people over [context], with [rows] in it already;
/// the batch once it is sent, or null.
Future<PaymentBatch?> openPayMany(BuildContext context, Auth auth, {List<PayRow> rows = const [], String kind = 'list', String title = '', String? note}) =>
    showTkOpenSheet<PaymentBatch>(context, (_) => PayManySheet(auth: auth, rows: rows, kind: kind, title: title, note: note));

/// Pay all riders: what each rider is due, as a batch to check and pay.
Future<PaymentBatch?> payAllRiders(BuildContext context, Auth auth) async {
  final ({List<PayRow> rows, int noBank, List<(String, String)> off}) due;
  try {
    due = await ridersDue(auth);
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return null;
  }
  if (!context.mounted) return null;
  if (due.rows.isEmpty) {
    showTkToast(context, due.noBank > 0 ? 'No rider due pay has a bank account yet: add one in Pay riders.' : 'No rider is due anything just now.');
    return null;
  }
  return openPayMany(
    context,
    auth,
    rows: due.rows,
    kind: 'riders',
    title: 'Riders’ pay',
    note: due.noBank == 0 ? null : '${due.noBank} ${due.noBank == 1 ? 'rider is' : 'riders are'} due pay with no bank account: add one in Pay riders.',
  );
}

/// Pay several people: the rows, each who, how much and what for; Check
/// prepares them as a batch.
class PayManySheet extends StatefulWidget {
  const PayManySheet({super.key, required this.auth, this.rows = const [], this.kind = 'list', this.title = '', this.note, this.follow = true, this.collected});
  final Auth auth;
  final List<PayRow> rows;

  /// The person's list collected from messages, as the server keeps it:
  /// its rows shown, each change kept there, and Check makes it a batch
  /// (POST /v1/pay-collection/batch).
  final PayCollection? collected;

  /// list, riders or messages.
  final String kind;
  final String title;

  /// Said over the rows (riders left out, and why).
  final String? note;

  /// Read the batch again while rows are sent (not in a test's pictures).
  final bool follow;

  @override
  State<PayManySheet> createState() => _PayManySheetState();
}

class _PayManySheetState extends State<PayManySheet> {
  late final List<PayRow> _rows = [...widget.rows, ...?widget.collected?.rows.map(collectedRow)];
  // The rows are the person's list from messages (kept on the server).
  late bool _collected = widget.collected != null;
  late final PayList _list = PayList.of(widget.auth);
  final _paste = TextEditingController();
  bool _pasting = false;
  bool _reading = false;
  // The box holds words read from a photo: sent with `from: "photo"`.
  bool _fromPhoto = false;
  // A photo the phone read no line of, being read with AI.
  bool _aiBusy = false;
  late final _ai = PhotoAI(widget.auth);
  bool _picking = false;
  bool _busy = false;
  // Lines of the pasted list that could not be read: kept in the box.
  List<ReadPaymentListResponseLinesItem> _unread = const [];
  // How many of the lines just read are in the list, said while others
  // are still to fix.
  int _readNow = 0;
  PaymentBatch? _batch;
  String? _error;

  Auth get _auth => widget.auth;

  bool get _owner => (_auth.me?.roles as List?)?.contains('owner') ?? false;

  @override
  void initState() {
    super.initState();
    _paste.addListener(
      () => setState(() {
        if (_paste.text.trim().isEmpty) _fromPhoto = false;
      }),
    );
    for (final r in _rows) {
      _listen(r);
    }
    // "From your list (3)" among the starting choices.
    _list.addListener(_changed);
    if (!_collected && _auth.can('money.pay')) unawaited(_list.refresh());
  }

  @override
  void dispose() {
    _list.removeListener(_changed);
    _paste.dispose();
    for (final r in _rows) {
      // An amount typed and not kept yet: kept now.
      if (r.keep?.isActive ?? false) {
        r.keep!.cancel();
        unawaited(_keep(r, quiet: true));
      }
      r.amount.dispose();
    }
    super.dispose();
  }

  void _changed() => setState(() {});

  void _listen(PayRow r) {
    r.amount.addListener(_changed);
    if (r.collected != null) {
      r.amount.addListener(() {
        r.keep?.cancel();
        r.keep = Timer(const Duration(milliseconds: 800), () => unawaited(_keep(r)));
      });
    }
  }

  /// A row of the list kept on the server as it now is (its amount and
  /// what it is for): false when the server said no (said, unless
  /// [quiet]).
  Future<bool> _keep(PayRow r, {bool quiet = false}) async {
    final id = r.collected;
    if (id == null) return true;
    r.keep?.cancel();
    final kobo = r.kobo;
    final amount = kobo != null && kobo >= 100 && kobo != r.keptKobo ? kobo : null;
    final purpose = r.purpose != r.keptPurpose ? r.purpose : null;
    if (amount == null && purpose == null) return true;
    try {
      final c = await _auth.api.patchPayCollection(
        id: id,
        body: PatchPayCollectionRequest(amountKobo: amount, purpose: purpose),
      );
      if (amount != null) r.keptKobo = amount;
      if (purpose != null) r.keptPurpose = purpose;
      _list.took(c);
      return true;
    } on Object catch (e) {
      if (!quiet && mounted) showTkToast(context, errorWords(e), error: true);
      return false;
    }
  }

  /// From your list: the rows collected from messages, as the list.
  Future<void> _fromList() async {
    setState(() => _picking = true);
    try {
      final c = await _auth.api.getPayCollection();
      _list.took(c);
      if (!mounted) return;
      if (_list.inBatch != null) {
        showTkToast(context, 'Your list waits on a list not sent yet: pay it or cancel it first.');
        return;
      }
      if (c.rows.isEmpty) {
        showTkToast(context, 'Your list is empty: add someone from a message.');
        return;
      }
      final rows = c.rows.map(collectedRow).toList();
      for (final r in rows) {
        _listen(r);
      }
      setState(() {
        _collected = true;
        _rows.addAll(rows);
        _pasting = false;
        _error = null;
      });
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  void _add(Iterable<PayRow> rows) {
    final room = payManyMost - _rows.length;
    final adding = rows.take(room < 0 ? 0 : room).toList();
    for (final r in adding) {
      _listen(r);
    }
    setState(() {
      _rows.addAll(adding);
      _error = null;
    });
    if (adding.length < rows.length && mounted) showTkToast(context, 'Up to $payManyMost people a list.');
  }

  void _remove(PayRow r) {
    if (r.collected != null) {
      unawaited(_removeKept(r));
      return;
    }
    setState(() => _rows.remove(r));
    r.amount.removeListener(_changed);
    // Disposed once the row's box is gone.
    WidgetsBinding.instance.addPostFrameCallback((_) => r.amount.dispose());
  }

  /// A row taken off the person's list (DELETE /v1/pay-collection/{id}).
  Future<void> _removeKept(PayRow r) async {
    r.keep?.cancel();
    try {
      _list.took(await _auth.api.removePayCollection(id: r.collected!));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
      return;
    }
    if (!mounted) return;
    setState(() => _rows.remove(r));
    WidgetsBinding.instance.addPostFrameCallback((_) => r.amount.dispose());
  }

  int get _total => _rows.fold(0, (n, r) => n + (r.kobo ?? 0));

  /// What is missing, for Check to wait on: '' for nothing in the list.
  String? get _problem {
    if (_rows.isEmpty) return '';
    if (_rows.any((r) => (r.kobo ?? 0) < 100)) return 'Say how much for each, like 45,000 or 45k.';
    if (_rows.any((r) => r.purpose.isEmpty)) return 'Say what each is for.';
    if (_rows.any((r) => r.needsBank)) return 'Choose the bank for each account number.';
    return null;
  }

  /// The business's saved accounts (an owner's own too), several picked.
  Future<void> _pickSaved() async {
    setState(() => _picking = true);
    try {
      final got = await readSaved(context, _auth, kind: 'bank_account', fits: (x) => x.kind == 'bank_account' && (x.owner != 'mine' || _owner));
      if (got == null || !mounted) return;
      final have = {
        for (final r in _rows)
          if (r.ask['saved_id'] != null) '${r.ask['saved_id']}',
      };
      final keys = await pickSeveral(
        context,
        title: 'Saved accounts',
        choices: [
          for (final x in got.all)
            if (!have.contains(x.id))
              (
                x.id,
                x.title.isEmpty ? '@${x.name}' : x.title,
                ['@${x.name}', x.hint, if (got.both) x.owner == 'mine' ? 'Yours' : 'The business’s'].where((w) => w.isNotEmpty).join(' · '),
              ),
        ],
      );
      if (keys == null || !mounted) return;
      _add([
        for (final x in got.all)
          if (keys.contains(x.id))
            PayRow(
              who: x.title.isEmpty ? '@${x.name}' : x.title,
              sub: ['@${x.name}', x.hint].where((w) => w.isNotEmpty).join(' · '),
              ask: {'saved_id': x.id, if (x.owner == 'mine') 'mine': true},
            ),
      ]);
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  /// The riders due pay, those not in the list yet, picked (all of them
  /// chosen to start with).
  Future<void> _pickRiders() async {
    setState(() => _picking = true);
    try {
      final due = await ridersDue(_auth);
      if (!mounted) return;
      final have = {
        for (final r in _rows)
          if (r.ask['rider_id'] != null) '${r.ask['rider_id']}',
      };
      final rows = due.rows.where((r) => !have.contains('${r.ask['rider_id']}')).toList();
      if (rows.isEmpty) {
        showTkToast(context, due.noBank > 0 ? 'No other rider due pay has a bank account.' : 'No other rider is due anything.');
        return;
      }
      // All of them to start with: a tap leaves one out.
      final all = {for (final r in rows) '${r.ask['rider_id']}'};
      final keys = await pickSeveral(
        context,
        title: 'Riders',
        choices: [for (final r in rows) ('${r.ask['rider_id']}', r.who, r.sub)],
        amounts: {for (final r in rows) '${r.ask['rider_id']}': r.kobo ?? 0},
        on: all,
        off: due.off,
      );
      if (keys == null || !mounted) return;
      _add([
        for (final r in rows)
          if (keys.contains('${r.ask['rider_id']}')) r,
      ]);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  /// Staff with an account linked, several picked; those without one
  /// shown as not payable, with why.
  Future<void> _pickStaff() async {
    setState(() => _picking = true);
    try {
      final got = await staffPayable(_auth);
      if (!mounted) return;
      final have = {
        for (final r in _rows)
          if (r.ask['staff_id'] != null) '${r.ask['staff_id']}',
      };
      final rows = got.rows.where((r) => !have.contains('${r.ask['staff_id']}')).toList();
      if (rows.isEmpty && got.off.isEmpty) {
        showTkToast(context, got.rows.isEmpty ? 'No staff to pay yet.' : 'All the staff with an account are in the list already.');
        return;
      }
      final keys = await pickSeveral(
        context,
        title: 'Staff',
        choices: [for (final r in rows) ('${r.ask['staff_id']}', r.who, r.sub)],
        off: got.off,
        empty: got.rows.isEmpty ? 'No one has an account linked yet.' : null,
      );
      if (keys == null || !mounted) return;
      _add([
        for (final r in rows)
          if (keys.contains('${r.ask['staff_id']}')) r,
      ]);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  /// The pasted list read: each line read becomes a row; those that
  /// could not be read stay in the box, with why, to fix and read again.
  /// How many lines were read; null when it failed (said).
  Future<int?> _read() async {
    setState(() => (_reading = true, _error = null));
    try {
      final r = await _auth.api.readPaymentList(
        body: ReadPaymentListRequest(text: _paste.text, from: _fromPhoto ? 'photo' : null),
      );
      if (!mounted) return null;
      final good = r.lines.where((l) => (l.problem ?? '').isEmpty).toList();
      final bad = r.lines.where((l) => (l.problem ?? '').isNotEmpty).toList();
      _add([
        for (final l in good)
          if ((l.payee ?? '').isNotEmpty)
            PayRow(
              who: '@${l.payee}',
              sub: [if ((l.name ?? '').isNotEmpty) l.name!, l.bankName ?? ''].where((w) => w.isNotEmpty).join(' · '),
              ask: {'payee': l.payee},
              kobo: l.amountKobo,
              purpose: l.purpose ?? '',
              purposeNote: l.purposeNote ?? '',
            )
          else
            PayRow(
              who: (l.name ?? '').isNotEmpty ? l.name! : 'Account ••${l.accountNumber!.substring(6)}',
              sub: (l.name ?? '').isNotEmpty ? 'Account ••${l.accountNumber!.substring(6)}' : 'Its name is checked with the bank at Check',
              ask: const {},
              number: l.accountNumber!,
              bank: l.bankName ?? '',
              kobo: l.amountKobo,
              purpose: l.purpose ?? '',
              purposeNote: l.purposeNote ?? '',
            ),
      ]);
      setState(() {
        _unread = bad;
        _paste.text = bad.map((l) => l.text).join('\n');
        _readNow = bad.isEmpty ? 0 : good.length;
        if (bad.isEmpty) {
          _pasting = false;
          _fromPhoto = false;
        }
      });
      return good.length;
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
      return null;
    } finally {
      if (mounted) setState(() => _reading = false);
    }
  }

  /// From a photo of a list: read on the phone, put in the box, and read
  /// as a pasted list is. No line read: read by Taskiem's AI (I3), and its
  /// words read the same way.
  Future<void> _photo() async {
    final photo = await readPhotoFromPhone(context, title: 'A photo of a list', ai: _ai);
    if (photo == null || !mounted) return;
    if (photo.words.isNotEmpty) {
      final n = await _readPhotoWords(photo.words);
      if (n == null || n > 0 || !mounted) return;
    }
    if (!await _ai.on()) {
      // The lines not read are shown to fix; no words at all is said.
      if (mounted && photo.words.isEmpty) showTkToast(context, photo.noWords);
      return;
    }
    if (!mounted) return;
    setState(() => _aiBusy = true);
    final words = await readPhotoWithAI(context, _auth, photo);
    if (!mounted) return;
    setState(() => _aiBusy = false);
    if (words != null) await _readPhotoWords(words);
  }

  /// A photo's words put in the box and read as a pasted list is.
  Future<int?> _readPhotoWords(String words) async {
    setState(() => (_pasting = true, _unread = const []));
    _paste.text = onePersonALine(words);
    _fromPhoto = true;
    return _read();
  }

  Future<void> _pickFor(PayRow r) async {
    final v = await pickOneOf(context, title: 'What is it for?', value: r.purpose, choices: [for (final (w, k) in payPurposes) (k, _capital(w), '')], open: true);
    if (v != null && mounted) {
      setState(() => r.purpose = v);
      unawaited(_keep(r));
    }
  }

  /// Every row's purpose at once.
  void _forAll(String key) {
    setState(() {
      for (final r in _rows) {
        r.purpose = key;
      }
    });
    for (final r in _rows) {
      unawaited(_keep(r));
    }
  }

  Future<void> _pickBank(PayRow r) async {
    try {
      final banks = (await _auth.api.listPayBanks(account: r.number)).banks;
      if (!mounted) return;
      final v = await pickPayBank(context, banks, value: r.bank.isEmpty ? null : r.bank);
      if (v != null && mounted) setState(() => r.bank = v);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  /// The rows prepared as a batch: nothing is sent. Those held out are
  /// marked on their row, with why.
  Future<void> _check() async {
    setState(() => (_busy = true, _error = null));
    for (final r in _rows) {
      r.held = null;
    }
    try {
      final PaymentBatch b;
      if (_collected) {
        // The list kept as shown, then made a batch on the server.
        for (final r in _rows) {
          if (!await _keep(r)) return;
        }
        b = (await _auth.api.payPayCollection(body: const PayPayCollectionRequest())).batch;
      } else {
        b = (await _auth.api.createPaymentBatch(
          body: CreatePaymentBatchRequest(
            rows: [for (final r in _rows) r.body()],
            kind: widget.kind,
            title: widget.title.isEmpty ? null : widget.title,
            from: 'tools',
          ),
        )).batch;
      }
      if (!mounted) return;
      for (final h in b.held ?? const <PaymentBatchHeldItem>[]) {
        final i = h.row ?? -1;
        if (i >= 0 && i < _rows.length) _rows[i].held = h.problem ?? 'It cannot be paid as it is.';
      }
      if (b.count == 0 && b.status != 'preparing') {
        // None can go: nothing is left waiting, and each says why.
        unawaited(_auth.api.cancelPaymentBatch(id: b.id).then((_) {}, onError: (Object _) {}));
        setState(() => _error = 'None of them can be paid as they are: see each one.');
        return;
      }
      setState(() => _batch = b);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Back from the list's batch: let go first, so its rows are back on
  /// the list before it is checked again.
  Future<void> _backFromList(PaymentBatch b) async {
    setState(() => _busy = true);
    try {
      await _auth.api.cancelPaymentBatch(id: b.id);
    } on Object {
      // Let go as the sheet closes, then.
    }
    if (mounted) setState(() => (_batch = null, _busy = false));
    unawaited(_list.refresh());
  }

  /// A person a row, as the app's lists: their face, name and account, the
  /// amount typed at the end on a line of its own, and what it is for (and
  /// the bank, when it is to choose) in the words under the name; Remove a
  /// grey ✕. Never a form of boxes repeated for each person.
  Widget _rowCard(PayRow r) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final what = r.purpose.isEmpty ? 'Say what for' : _capital(purposeSaid(r.purpose).isEmpty ? r.purpose : purposeSaid(r.purpose));
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    Widget pick(String words, String said, VoidCallback onTap) =>
        TkInWords(label: '$words ›', semantics: said, size: 14.5, flush: true, room: const EdgeInsets.symmetric(vertical: 7), onTap: onTap);
    final amount = Semantics(
      label: 'How much for ${r.who}',
      child: TkTextBox(controller: r.amount, money: true, prefix: '₦', size: 17, height: 44),
    );
    final remove = TapArea(
      child: Semantics(
        button: true,
        label: 'Remove ${r.who}',
        onTap: _busy ? null : () => _remove(r),
        excludeSemantics: true,
        child: TkPress(
          onTap: _busy ? null : () => _remove(r),
          child: SizedBox(width: 48, height: 48, child: Center(child: TkIcon('b-x', size: 19, color: look.icon))),
        ),
      ),
    );
    final words = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(r.who, maxLines: 3, style: tkText(size: 16.5, weight: 550, lineHeight: 1.3, color: t.text)),
        if (r.sub.isNotEmpty) Text(r.sub, maxLines: 4, style: small),
        if (r.needsBank) Text('Which bank?', style: small.merge(tkStandOut(look.orangeInk))),
        Wrap(
          spacing: 16,
          children: [
            pick(what, 'What ${r.who} is paid for', () => unawaited(_pickFor(r))),
            if (r.number.isNotEmpty) pick(r.bank.isEmpty ? 'Choose the bank' : r.bank, 'Bank for ${r.who}', () => unawaited(_pickBank(r))),
          ],
        ),
      ],
    );
    // Large text: the amount under the words, not squeezing them.
    final under = MediaQuery.textScalerOf(context).scale(10) > 12;
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 12, 0, 6),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              TkFace(tkInitials(r.who.replaceAll('@', '')), size: 46),
              const SizedBox(width: 14),
              Expanded(child: words),
              if (!under) ...[const SizedBox(width: 10), SizedBox(width: 112, child: amount)],
              remove,
            ],
          ),
          if (under) Padding(padding: const EdgeInsets.only(left: 60, right: 38), child: amount),
          if (r.held != null)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: TkCallout(leading: TkSquare('b-lock', color: look.orange), title: 'Held out', sub: r.held, subLines: 4, color: look.orange),
            ),
        ],
      ),
    );
  }

  /// Where people come from: rows on an empty list, a sheet from Add more
  /// once there are some.
  List<({String key, String words, String sub, String icon, String said})> get _from => [
    const (key: 'saved', words: 'Saved accounts', sub: 'The accounts you keep in Saved', icon: 'b-star', said: 'Add saved accounts'),
    // What riders are due is read by who manages the shop only.
    if (_auth.can('storefront.manage'))
      const (key: 'riders', words: 'Riders', sub: 'With what each is due', icon: 'b-bike', said: 'Add riders, with what each is due'),
    const (key: 'staff', words: 'Staff', sub: 'To the account linked to each', icon: 'b-people', said: 'Add staff, to the account linked to each'),
    const (key: 'paste', words: 'Paste a list', sub: 'One person a line', icon: 'b-list', said: 'Paste a list'),
    const (key: 'photo', words: 'From a photo of a list', sub: 'Printed or handwritten', icon: 'b-camera', said: 'Add people from a photo of a list'),
  ];

  bool _canGo(String key) => switch (key) {
    'paste' => !_busy,
    'photo' => !_busy && !_reading && !_aiBusy && !readingPhoto,
    _ => !_picking && !_busy,
  };

  void _go(String key) {
    if (!_canGo(key)) return;
    switch (key) {
      case 'saved':
        unawaited(_pickSaved());
      case 'riders':
        unawaited(_pickRiders());
      case 'staff':
        unawaited(_pickStaff());
      case 'paste':
        setState(() => _pasting = true);
      case 'photo':
        unawaited(_photo());
    }
  }

  Future<void> _addMore() async {
    final key = await showTkGoRows(
      context,
      title: 'Add more',
      crumb: 'Pay several people',
      rows: [for (final f in _from) (key: f.key, words: f.words, sub: f.sub, icon: f.icon)],
    );
    if (key != null && mounted) _go(key);
  }

  /// A photo the phone could not read, being read by Taskiem's AI.
  Widget? get _withAI => !_collected && _aiBusy ? const PhotoReadingLine() : null;

  /// Paste a list, a step of its own: the box, and the lines it could not
  /// read with why, to fix there and read again.
  Widget _pasteSheet(BuildContext context) {
    final look = TkLook.of(context);
    void back() => setState(() => (_pasting = false, _error = null));
    // The phone's back is back to the list, not out with everyone on it.
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (did, _) {
        if (!did) back();
      },
      child: TkFormSheet(
      fit: true,
      secondUnder: true,
      title: 'Paste a list',
      crumb: 'Pay several people',
      sub: _readNow == 0 ? null : '$_readNow added to the list. ${_unread.length == 1 ? 'One is' : '${_unread.length} are'} still to fix.',
      wrong: _error,
      action: _reading ? 'Reading…' : 'Read the list',
      onAction: _reading || _paste.text.trim().isEmpty ? null : () => unawaited(_read()),
      second: 'Back',
      onSecond: back,
      children: [
        tkOnLine(TkKitField(
          label: 'One person a line',
          hint: 'Like: Chidi 0123456789 GTBank 45k',
          child: TkTextBox(controller: _paste, lines: 5, size: 16, height: 46, plain: true),
        )),
        for (final l in _unread)
          TkCallout(
            leading: TkSquare('b-alert', color: look.orange),
            title: 'Line ${l.line}: ${l.text}',
            sub: '${l.problem} Fix it in the box and read it again.',
            subLines: 3,
            color: look.orange,
          ),
        ?_withAI,
      ],
      ),
    );
  }

  /// Before anyone is on the list: where people come from.
  Widget _emptySheet(BuildContext context) {
    final look = TkLook.of(context);
    final room = 18 + MediaQuery.paddingOf(context).bottom;
    return TkAppLook(
      child: TkSheet(
        fit: true,
        title: 'Pay several people',
        crumb: _collected ? 'Your list from messages' : 'Each checked with the bank before you pay',
        body: ListView(
          shrinkWrap: true,
          padding: EdgeInsets.fromLTRB(16, 0, 16, room),
          children: [
            if (widget.note != null) ...[TkCallout(leading: TkSquare('b-alert', color: look.orange), title: widget.note!, color: look.orange), const SizedBox(height: 8)],
            if (_collected)
              const TkEmpty(mark: 'b-chat', ring: true, title: 'Your list is empty', line: 'Add someone with Add to the list under a message.')
            else ...[
              TkSection(
                title: 'Add the people to pay',
                inset: 56,
                children: [
                  for (final f in _from)
                    Semantics(
                      button: true,
                      label: f.said,
                      enabled: _canGo(f.key),
                      onTap: _canGo(f.key) ? () => _go(f.key) : null,
                      excludeSemantics: true,
                      child: TkListRow(title: f.words, sub: f.sub, icon: f.icon, trailing: const TkGoes(), onTap: _canGo(f.key) ? () => _go(f.key) : null),
                    ),
                ],
              ),
              if (_withAI case final ai?) ...[const SizedBox(height: 12), ai],
              if (_error != null) Padding(padding: const EdgeInsets.only(top: 12), child: TkWrong(_error!)),
              if (_list.count > 0 && _list.inBatch == null) ...[
                const SizedBox(height: 16),
                TkSoftCta(
                  label: 'From your list (${_list.count})',
                  icon: 'b-chat',
                  semantics: 'From your list: ${toPayWords(_list.count)}, collected from messages',
                  onTap: _picking || _busy ? null : () => unawaited(_fromList()),
                ),
              ],
            ],
          ],
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final b = _batch;
    if (b != null) {
      return BatchSheet(
        key: ValueKey(b.id),
        auth: _auth,
        batch: b,
        fresh: true,
        follow: widget.follow,
        held: [
          for (final r in _rows)
            if (r.held != null) (who: r.who, problem: r.held!),
        ],
        onRemoveHeld: (who) {
          final r = _rows.where((r) => r.held != null && r.who == who).firstOrNull;
          if (r != null) _remove(r);
        },
        onBack: _collected ? () => unawaited(_backFromList(b)) : () => setState(() => _batch = null),
      );
    }
    if (_pasting && !_collected) return _pasteSheet(context);
    if (_rows.isEmpty) return _emptySheet(context);
    final look = TkLook.of(context);
    final problem = _problem;
    final purposes = {for (final r in _rows) r.purpose};
    return TkFormSheet(
      fit: true,
      secondUnder: true,
      title: 'Pay several people',
      crumb: _collected ? 'Your list from messages' : 'Each checked with the bank before you pay',
      foot: peopleWords(_rows.length),
      footTotal: naira(_total),
      wrong: _error,
      action: _busy ? 'Checking…' : 'Check',
      onAction: _busy || problem != null ? null : _check,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        if (widget.note != null) TkCallout(leading: TkSquare('b-alert', color: look.orange), title: widget.note!, color: look.orange),
        if (_rows.length > 1)
          tkOnLine(TkKitField(
            label: 'What it is for, for everyone',
            field: false,
            child: TkChoiceChips<String>(
              label: 'What it is for, for all',
              chips: [for (final (w, k) in payPurposes) (k, _capital(w))],
              on: purposes.length == 1 ? purposes.single : '',
              onPick: _forAll,
            ),
          )),
        TkPanel(inset: 64, children: [for (final r in _rows) KeyedSubtree(key: ObjectKey(r), child: _rowCard(r))]),
        if (!_collected)
          Align(
            alignment: Alignment.centerLeft,
            child: Padding(
              padding: const EdgeInsets.only(left: 4),
              child: TkInWords(label: 'Add more', icon: 'b-plus', worded: true, size: 15.5, room: const EdgeInsets.symmetric(vertical: 10), onTap: _busy || _picking ? null : () => unawaited(_addMore())),
            ),
          ),
        ?_withAI,
        if (problem != null && problem.isNotEmpty && (_collected || _rows.every((r) => r.amount.text.trim().isNotEmpty)))
          TkCallout(leading: TkSquare('b-alert', color: look.orange), title: problem, color: look.orange),
      ],
    );
  }
}

/// A batch's fees and its balance after, as lines (web lib/batches.ts
/// batchMoney): the fees quoted, those that show after paying.
List<(String, String)> batchMoneyLines(PaymentBatch b) {
  final rows = b.payments.where((p) => p.status == 'prepared');
  final total = rows.fold(0, (n, p) => n + p.amountKobo);
  final fees = b.feesKobo ?? 0;
  final unknown = b.feesUnknown ?? 0;
  final feeWords = unknown > 0 && fees == 0
      ? 'The fees show after paying'
      : unknown > 0
      ? '${naira(fees)}, and the rest show after paying'
      : naira(fees);
  final balance = b.balanceKobo is num ? (b.balanceKobo as num).toInt() : null;
  return [
    ('Fees', feeWords),
    if (balance != null) (b.shortKobo ?? 0) > 0 ? ('Balance', naira(balance)) : ('Balance after', naira(balance - total - fees)),
  ];
}

/// By how much the balance is short of a batch and how many rows fit, or
/// null when it is not (never one lump "failed").
String? batchShort(PaymentBatch b) {
  final short = b.shortKobo ?? 0;
  final balance = b.balanceKobo is num ? (b.balanceKobo as num).toInt() : null;
  if (short <= 0 || balance == null) return null;
  final rows = b.payments.where((p) => p.status == 'prepared').length;
  final fit = (b.fit ?? const []).length;
  return 'Not enough for all ${peopleWords(rows)}. '
      '${fit == 0 ? 'None fit: add money first.' : 'The first ${fit == 1 ? 'one fits' : '$fit fit'}: take some out, or add money first.'}';
}

/// How many can be paid again: failed, or refused as the list was confirmed
/// (paid the same in the last day), never sent.
int batchToRetry(PaymentBatch b) => b.payments.where((p) => p.status == 'failed' || (p.status == 'rejected' && p.runId == null)).length;

/// How many of a batch were refused (as it was sent, or by an owner): its
/// count and total leave them out.
int batchRefused(PaymentBatch b) => b.rejected ?? b.payments.where((p) => p.status == 'rejected').length;

/// A batch in words, and its tone: from the list's counts (its payments
/// are read when it is opened).
({String words, CardTone tone}) batchStatus(PaymentBatch b) {
  final refused = batchRefused(b);
  final live = b.payments.any((p) => p.status == 'sending' || p.status == 'unknown');
  return switch (b.status) {
    'cancelled' => (words: 'Cancelled', tone: CardTone.plain),
    'preparing' => (words: 'Being checked', tone: CardTone.plain),
    'prepared' => (words: 'Not sent yet', tone: CardTone.warn),
    _ when b.count == 0 => (words: 'Not paid', tone: CardTone.danger),
    _ when b.failed + refused > 0 => (words: '${b.failed + refused} not paid', tone: CardTone.danger),
    _ when b.waiting > 0 => (words: '${b.waiting} waiting for an OK', tone: CardTone.warn),
    _ when live || b.paidKobo < b.totalKobo => (words: 'Sending', tone: CardTone.plain),
    _ => (words: 'Paid', tone: CardTone.lime),
  };
}

/// A batch's rows to confirm, with one passkey for the batch (money.pay.
/// batch on `batch:<id>`): [payments] the rows the person saw, [again] the
/// rows they said to pay again. Asked first with no proof, so what stops
/// it is said before the passkey is asked for.
Future<PaymentBatch> confirmBatchWithProof(Auth auth, String id, {required List<String> payments, List<String> again = const []}) async {
  Future<PaymentBatch> send(Map<String, dynamic>? passkey) async {
    final r = await auth.transport.send(
      'POST',
      '/v1/payment-batches/${Uri.encodeComponent(id)}/confirm',
      body: {'passkey': ?passkey, 'payments': payments, if (again.isNotEmpty) 'again': again},
    );
    return ConfirmPaymentBatchResponse.fromJson((r as Map).cast<String, dynamic>()).batch;
  }

  try {
    return await send(null);
  } on ApiError catch (e) {
    if (e.status != 403 || e.body['step_up'] == null) rethrow;
  }
  return send(await passkeyProof(auth, payOpBatch, 'batch:$id'));
}

/// The owner's OK for [payments], the rows shown waiting, with one passkey
/// (money.pay.approve on `batch:<id>`).
Future<PaymentBatch> approveBatchWithProof(Auth auth, String id, {required List<String> payments}) async {
  Future<PaymentBatch> send(Map<String, dynamic>? passkey) async {
    final r = await auth.transport.send('POST', '/v1/payment-batches/${Uri.encodeComponent(id)}/approve', body: {'passkey': ?passkey, 'payments': payments});
    return ApprovePaymentBatchResponse.fromJson((r as Map).cast<String, dynamic>()).batch;
  }

  try {
    return await send(null);
  } on ApiError catch (e) {
    if (e.status != 403 || e.body['step_up'] == null) rethrow;
  }
  return send(await passkeyProof(auth, 'money.pay.approve', 'batch:$id'));
}

const payOpBatch = 'money.pay.batch';

/// A batch as a sheet: how many and the total, large; the rows held out
/// (amber, with why); a row per person filling in as each goes. Not sent
/// yet: Pay with one passkey, and Back or Cancel it. Sent: the failed ones
/// paid again, the owner's OK for those waiting, or the same again.
class BatchSheet extends StatefulWidget {
  const BatchSheet({
    super.key,
    required this.auth,
    required this.batch,
    this.fresh = false,
    this.held = const [],
    this.onRemoveHeld,
    this.onBack,
    this.follow = true,
  });
  final Auth auth;
  final PaymentBatch batch;

  /// Prepared in this sheet just now: let go if the sheet closes unpaid.
  final bool fresh;

  /// The rows held out when it was prepared, by who.
  final List<({String who, String problem})> held;
  final ValueChanged<String>? onRemoveHeld;

  /// Back to the list it was prepared from (the batch let go).
  final VoidCallback? onBack;

  /// Read again while rows are on their way.
  final bool follow;

  @override
  State<BatchSheet> createState() => _BatchSheetState();
}

class _BatchSheetState extends State<BatchSheet> with TkSending {
  late PaymentBatch _b = widget.batch;
  late List<({String who, String problem})> _held = [...widget.held];
  late String? _freshId = widget.fresh ? widget.batch.id : null;
  // What became of each row when sent or approved, by payment id.
  final Map<String, PaymentBatchResultsItem> _results = {};
  // Rows the person said to pay again (the same payment in the last day).
  final Set<String> _again = {};
  final List<String> _notes = [];
  bool _busy = false;
  bool _tried = false;
  bool _sent = false;
  // The answer to Pay was lost: they may have gone, read again until known.
  bool _maybe = false;
  String? _error;
  Timer? _timer;

  Auth get _auth => widget.auth;

  bool get _owner => (_auth.me?.roles as List?)?.contains('owner') ?? false;

  // Whether this phone can use a passkey: a list takes nothing else.
  bool _passkeyHere = true;

  @override
  void initState() {
    super.initState();
    _follow();
    unawaited(
      passkeys.available().then((v) {
        if (mounted) setState(() => _passkeyHere = v);
      }, onError: (Object _) {}),
    );
  }

  @override
  void dispose() {
    _timer?.cancel();
    if (_freshId == _b.id && !_tried && (_b.status == 'prepared' || _b.status == 'preparing')) {
      unawaited(_auth.api.cancelPaymentBatch(id: _b.id).then((_) {}, onError: (Object _) {}));
    }
    super.dispose();
  }

  /// Back to the list it was prepared from; not from a batch made here since
  /// (the failed ones again): that list has the people already paid.
  VoidCallback? get _back => _b.id == widget.batch.id ? widget.onBack : null;

  /// Everyone on it, one let go as it was sent (its account changed since)
  /// too, with why: never dropped without a word.
  List<Payment> get _rows => _b.payments.where((p) => p.status != 'cancelled' || _dropped(p)).toList();

  bool _dropped(Payment p) => p.status == 'cancelled' && (_results[p.id]?.problem ?? '').isNotEmpty;

  List<Payment> get _prepared => _b.payments.where((p) => p.status == 'prepared').toList();

  bool get _live => _maybe || _b.status == 'preparing' || _b.payments.any((p) => p.status == 'sending' || p.status == 'unknown' || p.status == 'waiting_ok');

  /// Read again in a while, while anything is on its way.
  void _follow() {
    _timer?.cancel();
    if (!widget.follow || !_live) return;
    _timer = Timer(Duration(seconds: _maybe || _b.payments.any((p) => p.status == 'sending' || p.status == 'unknown') || _b.status == 'preparing' ? 3 : 15), () async {
      await _reload();
      if (mounted) _follow();
    });
  }

  void _took(PaymentBatch b) {
    for (final r in b.results ?? const <PaymentBatchResultsItem>[]) {
      if (r.payment != null) _results[r.payment!] = r;
    }
    _b = b;
  }

  Future<void> _pay() async {
    setState(() => (_busy = true, _error = null));
    try {
      if (!await passkeys.available()) {
        if (mounted) setState(() => (_passkeyHere = false, _error = null));
        return;
      }
      if (!mounted) return;
      _tried = true;
      final ids = [for (final p in _prepared) p.id];
      final b = await keeping(
        _known(
          confirmBatchWithProof(
            _auth,
            _b.id,
            payments: ids,
            again: [
              for (final id in ids)
                if (_again.contains(id)) id,
            ],
          ),
        ),
      );
      if (!mounted) return;
      setState(() {
        for (final id in ids) {
          _results.remove(id);
        }
        _took(b);
        _again.removeAll(ids);
        _maybe = false;
        // Said only when something went: every row may have been refused.
        _sent = b.payments.any((p) => ids.contains(p.id) && p.awaitsYourOk != true && !const {'prepared', 'rejected', 'cancelled', 'failed'}.contains(p.status));
        if (!_sent) _error = 'None of them were paid: see each one.';
      });
      _follow();
      if (!_sent) return;
      await Future<void>.delayed(const Duration(milliseconds: 1200));
      if (mounted) setState(() => _sent = false);
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() => _error = e.message);
      if (e.body['code'] == 'changed' || e.body['code'] == 'not_prepared') unawaited(_reload());
    } on PasskeyCancelled {
      // The passkey sheet put away: the batch waits.
    } on FormProblem {
      _lost();
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// [f]'s answer; one that never came may have been acted on all the same,
  /// and is said so wherever it is said (the sheet may be gone by then).
  static Future<PaymentBatch> _known(Future<PaymentBatch> f) async {
    try {
      return await f;
    } on Offline {
      throw FormProblem(_notKnown);
    } on ApiError catch (e) {
      if (e.status >= 500) throw FormProblem(_notKnown);
      rethrow;
    }
  }

  /// No answer to Pay: never "not paid". The batch is read until what
  /// became of it is known; paid again, it is this same batch, which the
  /// server sends once.
  void _lost() {
    if (!mounted) return;
    setState(() => (_maybe = true, _error = _notKnown));
    unawaited(_reload().then((_) => _follow()));
  }

  static const _notKnown = 'Not known yet: they may have gone. Taskiem is asked again; nobody is paid twice.';

  Future<void> _reload() async {
    final id = _b.id;
    try {
      final b = (await _auth.api.getPaymentBatch(id: id)).batch;
      if (!mounted || _b.id != id) return;
      setState(() {
        _b = b;
        if (_maybe && b.status != 'prepared') {
          _maybe = false;
          if (_error == _notKnown) _error = null;
        }
      });
    } on Object {
      // Shown as it was.
    }
  }

  /// The rows waiting for an OK that this owner may give.
  List<Payment> get _toApprove =>
      _b.payments.where((p) => p.status == 'waiting_ok' && _results[p.id]?.code != 'own' && _results[p.id]?.code != 'changed').toList();

  Future<void> _approve() async {
    setState(() {
      _busy = true;
      _error = null;
      _notes.clear();
    });
    try {
      if (!await passkeys.available()) {
        if (mounted) setState(() => _error = 'Your OK for a list needs your passkey, and this phone can’t use one. Give it from the web with your passkey.');
        return;
      }
      if (!mounted) return;
      final b = await keeping(_known(approveBatchWithProof(_auth, _b.id, payments: [for (final p in _toApprove) p.id])));
      if (!mounted) return;
      final results = b.results ?? const <PaymentBatchResultsItem>[];
      final own = results.where((r) => r.code == 'own').length;
      final changed = results.where((r) => r.code == 'changed').length;
      setState(() {
        _took(b);
        if (own > 0) _notes.add('$own you confirmed yourself: another owner gives ${own == 1 ? 'its' : 'their'} OK.');
        if (changed > 0) {
          _notes.add('$changed to an account changed since it was last paid: give ${changed == 1 ? 'it' : 'each'} the OK on its own in Approvals.');
        }
      });
      showTkToast(context, 'Given the OK: on their way');
      _follow();
    } on PasskeyCancelled {
      // Put away: they still wait.
    } on FormProblem {
      _lost();
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// A new batch to check and pay: the failed rows again, or the whole of
  /// this one (the same as last time).
  Future<void> _anew(Future<PaymentBatch> Function() make) async {
    setState(() => (_busy = true, _error = null));
    try {
      final b = await make();
      if (!mounted) return;
      setState(() {
        _b = b;
        _freshId = b.id;
        _tried = false;
        _maybe = false;
        _results.clear();
        _again.clear();
        _notes.clear();
        _held = [for (final h in b.held ?? const <PaymentBatchHeldItem>[]) (who: h.payee ?? 'Someone', problem: h.problem ?? '')];
      });
      _follow();
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _cancel() async {
    setState(() => (_busy = true, _error = null));
    try {
      final b = (await _auth.api.cancelPaymentBatch(id: _b.id)).batch;
      _b = b;
      if (!mounted) return;
      final sent = b.payments.any((p) => p.status != 'cancelled');
      showTkToast(context, sent ? 'The rest let go: not paid' : 'Cancelled: nothing was paid');
      Navigator.of(context).pop(b);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// A row whose own OK did not reach it, confirmed again in the app's
  /// order (pay_confirm.dart): for a row of a list, the passkey, said why.
  Future<void> _confirmAgain(Payment p) async {
    setState(() => (_busy = true, _error = null));
    try {
      final done = await confirmPaymentInApp(context, _auth, p);
      if (done == null) return;
      if (mounted) showTkToast(context, 'Confirmed: ${paymentName(p)} is being paid.');
      await _reload();
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Paid the same in the last day, or on this list twice: said before Pay
  /// (the server marks it) and left out unless Pay again is chosen.
  bool _askedAgain(Payment p) => (_results[p.id]?.code == 'pay_again' || p.again == true) && p.status == 'prepared';

  Widget _row(Payment p) {
    final look = TkLook.of(context);
    final res = _results[p.id];
    final problem = (res?.problem ?? '').isNotEmpty && p.status == 'prepared' ? res!.problem! : '';
    final s = problem.isNotEmpty ? (words: 'Not sent', tone: CardTone.warn) : paymentStatus(p.status);
    final reason = _dropped(p) ? res!.problem! : (p.status == 'failed' || p.status == 'rejected') && p.reason is String ? p.reason as String : '';
    final sub = [purposeWords(p), if (p.bankName.isNotEmpty) p.bankName, p.account].join(' · ');
    final again = _askedAgain(p);
    final on = _again.contains(p.id);
    // How it stands, under the words: nothing where the sheet says it (Check
    // before you pay: none has gone).
    final (String state, String why, Color ink) = p.awaitsYourOk == true
        ? ('Not paid yet', 'Your OK did not reach it.', look.orangeInk)
        : again
        ? (on ? 'Paying again' : 'Paid the same in the last day', on ? 'It goes with the rest.' : (problem.isNotEmpty ? problem : 'Or on this list twice. Left out unless you pay again.'), look.orangeInk)
        : problem.isNotEmpty
        ? (s.words, problem, look.orangeInk)
        : p.status == 'prepared'
        ? ('', '', look.orangeInk)
        : (s.words, reason, switch (s.tone) { CardTone.danger => look.redInk, CardTone.warn => look.orangeInk, CardTone.lime => look.accent, _ => TkTheme.tokens(context).muted });
    final small = tkText(size: 14, lineHeight: 1.4, color: TkTheme.tokens(context).muted);
    Widget act(String label, String said, VoidCallback go, {bool quiet = false}) =>
        TkInWords(label: label, semantics: said, size: 15, quiet: quiet, flush: true, room: const EdgeInsets.symmetric(vertical: 10), onTap: _busy ? null : go);
    return TkListRow(
      leading: const SizedBox.shrink(),
      title: paymentName(p),
      titleLines: 2,
      sub: sub,
      subLines: 2,
      amountKobo: p.amountKobo,
      under: state.isEmpty
          ? null
          : Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(state, style: small.merge(tkStandOut(ink))),
                if (why.isNotEmpty) Text(why, style: small),
              ],
            ),
      underGap: 2,
      semanticsLabel: '${paymentName(p)}, ${naira(p.amountKobo)}, ${state.isEmpty ? s.words : state}. ${[if (why.isNotEmpty) why, sub].join('. ')}.',
      onTap: p.status == 'prepared' ? null : () => unawaited(openPay<Payment>(context, (_) => PaymentSheet(auth: _auth, payment: p))),
      foot: p.awaitsYourOk == true
          // Its run waits for this person's own OK, which did not reach it:
          // confirming it again (a passkey) gives it.
          ? act('Confirm again', 'Confirm paying ${paymentName(p)} again', () => unawaited(_confirmAgain(p)))
          : again
          ? (on
                ? act('Leave it', 'Do not pay ${paymentName(p)} again', () => setState(() => _again.remove(p.id)))
                : act('Pay again', 'Pay ${paymentName(p)} again', () => setState(() => _again.add(p.id))))
          : null,
    );
  }

  /// Add money: the wallet's own number, from any bank.
  Future<void> _addMoney() async {
    final w = await readWallet(_auth);
    if (!mounted) return;
    await showAddMoney(context, w);
    await _reload();
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final b = _b;
    final rows = _rows;
    final prepared = _prepared;
    // Those who go now: not one paid the same in the last day, unless Pay
    // again was said.
    final going = prepared.where((p) => _again.contains(p.id) || !_askedAgain(p)).length;
    final open = b.status == 'prepared';
    final preparing = b.status == 'preparing';
    final status = batchStatus(b);
    // Those refused are people on the list too, though its count and total
    // leave them out.
    final refused = batchRefused(b) + b.payments.where(_dropped).length;
    final everyone = b.count + refused;
    final notPaid = b.failed + refused;
    int sum(Iterable<Payment> ps) => ps.fold(0, (n, p) => n + p.amountKobo);
    final waiting = b.payments.where((p) => p.status == 'waiting_ok').toList();
    final paid = b.payments.where((p) => p.status == 'paid').length;
    final ok = !open && !preparing && _owner && _toApprove.isNotEmpty;
    // The one figure on top: what is to pay, what waits, or what has been
    // paid; under it, what the rest of the list came to.
    final facts = [
      if (b.paidKobo > 0) '${naira(b.paidKobo)} paid',
      if (b.waiting > 0) '${b.waiting} waiting for an OK',
      if (notPaid > 0) '$notPaid not paid',
    ];
    final whole = b.totalKobo + sum(b.payments.where((p) => p.status == 'rejected' || _dropped(p)));
    final all = 'Of ${naira(whole)} for ${peopleWords(everyone)}';
    final (String label, int figure, List<String> under) = preparing
        ? ('Paying ${peopleWords(b.count)}', b.totalKobo, facts)
        : open
        ? ('Paying ${peopleWords(prepared.length)}', sum(prepared), prepared.length == everyone ? facts : [all, ...facts])
        : waiting.isNotEmpty
        ? ('${waiting.length} ${waiting.length == 1 ? 'waits' : 'wait'} for an OK', sum(waiting), [
            if (waiting.length != everyone) all,
            if (b.paidKobo > 0) '${naira(b.paidKobo)} paid',
            if (notPaid > 0) '$notPaid not paid',
          ])
        : !_live && notPaid > 0 && paid > 0
        ? ('$paid of $everyone paid', b.paidKobo, [all, '$notPaid not paid'])
        : b.count == 0 && refused > 0
        ? ('Not paid: ${peopleWords(refused)}', whole, const <String>[])
        : ('${status.words}: ${peopleWords(b.count)}', b.totalKobo, b.paidKobo == b.totalKobo ? const <String>[] : facts);
    final needsPasskey = (open && prepared.isNotEmpty) || ok;
    final children = <Widget>[
      Semantics(
        container: true,
        label: '${peopleWords(everyone)}, ${naira(whole)}. ${open ? 'Not sent yet' : status.words}.',
        child: TkPageFigure(label: label, figure: naira(figure), line: under.join(' · ')),
      ),
      const TkOpenLine(dashed: true),
      for (final n in _notes)
        TkCallout(leading: TkSquare('b-alert', color: look.teal), title: n, subLines: 3, color: look.teal),
      if (preparing) TkCallout(leading: TkSquare('b-clock', color: look.teal), title: 'Checking each one with the bank…', color: look.teal),
      // The money (H7): the fees, the balance after, and when the balance is
      // short, by how much and how many fit.
      if (open && prepared.isNotEmpty && b.feesKobo != null) TkLines(batchMoneyLines(b)),
      if (open && batchShort(b) != null)
        TkCallout(
          leading: TkSquare('b-wallet', color: look.red),
          title: 'Your balance is short by ${naira(b.shortKobo ?? 0)}',
          sub: batchShort(b),
          subLines: 4,
          color: look.red,
          under: true,
          button: 'Add money',
          onPressed: _busy ? null : () => unawaited(_addMoney()),
        ),
      TkSection(title: 'Each person', inset: 12, children: [for (final p in rows) _row(p)]),
      if (_held.isNotEmpty)
        TkSection(
          title: 'Held out',
          inset: 12,
          children: [
            for (final h in _held)
              TkListRow(
                leading: const SizedBox.shrink(),
                title: h.who,
                titleLines: 2,
                sub: h.problem,
                subLines: 4,
                trailing: TkInWords(
                  label: 'Remove',
                  semantics: 'Remove ${h.who}',
                  size: 15,
                  room: const EdgeInsets.symmetric(horizontal: 4, vertical: 12),
                  onTap: () {
                    setState(() => _held.remove(h));
                    widget.onRemoveHeld?.call(h.who);
                  },
                ),
                merge: false,
              ),
          ],
        ),
      // A list takes the passkey (payment_batches.go): said before it is
      // asked for, and what to do when this phone cannot use one.
      if (needsPasskey)
        _passkeyHere
            ? TkCallout(leading: TkSquare('b-key', color: look.violet), title: 'Needs your passkey', sub: severalNeedPasskey, color: look.violet)
            : TkCallout(
                leading: TkSquare('b-key', color: look.orange),
                title: open ? 'Pay this list from the web' : 'Give the OK from the web',
                sub: open
                    ? '$severalNeedPasskey This phone can’t use one: pay the list from the web, or pay each person on their own with your fingerprint or PIN.'
                    : 'The OK for a list needs your passkey, and this phone can’t use one.',
                subLines: 4,
                color: look.orange,
              ),
    ];
    final overlay = _sent ? const TkSavedTick(words: 'Sent') : null;
    if (open || preparing) {
      final partly = b.payments.any((p) => p.status != 'prepared' && p.status != 'cancelled');
      return TkFormSheet(
        fit: true,
        secondUnder: true,
        title: 'Check before you pay',
        crumb: b.title.isEmpty ? 'Pay several people' : b.title,
        overlay: overlay,
        wrong: _error,
        action: _busy ? 'Paying…' : (going == 0 && prepared.isNotEmpty ? 'Nobody to pay yet' : 'Pay ${peopleWords(going)}'),
        actionIcon: 'fingerprint',
        onAction: _busy || preparing || going == 0 || !_passkeyHere ? null : _pay,
        second: _back != null && !_tried ? 'Back' : (partly ? 'Let the rest go' : 'Cancel it'),
        secondDanger: _back == null || _tried,
        onSecond: _busy ? null : (_back != null && !_tried ? _back : _cancel),
        children: children,
      );
    }
    // Those that failed, and those refused before they were sent (not one the
    // owner refused).
    final toRetry = batchToRetry(b);
    final failed = toRetry > 0;
    final (String action, VoidCallback? onAction) = ok
        ? (_busy ? 'Giving the OK…' : 'Give the OK for all', _busy ? null : _approve)
        : failed
        ? (
            _busy ? 'Preparing…' : (toRetry == 1 ? 'Pay the failed one again' : 'Pay the failed ones again'),
            _busy ? null : () => unawaited(_anew(() async => (await _auth.api.payBatchAgain(id: _b.id)).batch)),
          )
        : (
            _busy ? 'Preparing…' : 'Same as last time',
            // None of its rows went: there is nothing to do the same again.
            _busy || b.status == 'cancelled' || b.count == 0
                ? null
                : () => unawaited(
                    _anew(
                      () async => (await _auth.api.createPaymentBatch(
                        body: CreatePaymentBatchRequest(copyOf: _b.id, from: 'tools'),
                      )).batch,
                    ),
                  ),
          );
    return TkFormSheet(
      fit: true,
      secondUnder: true,
      title: 'Paid together',
      crumb: b.title.isEmpty ? 'Pay several people' : b.title,
      overlay: overlay,
      wrong: _error,
      // Fewer of them are this person's to give than wait.
      foot: ok && _toApprove.length != waiting.length ? '${_toApprove.length} waiting for your OK · ${naira(_toApprove.fold(0, (n, p) => n + p.amountKobo))}' : null,
      action: action,
      actionIcon: ok ? 'fingerprint' : null,
      onAction: onAction,
      second: 'Done',
      onSecond: () => Navigator.of(context).pop(_b),
      children: children,
    );
  }
}

/// Several of [choices] (key, title, sub) picked at once: the keys, or
/// null when put away. [amounts], at a row's end; [on], those chosen to
/// start with. [off] (title, why) are shown under them, not to be picked;
/// [empty] is said when there are no choices.
Future<Set<String>?> pickSeveral(
  BuildContext context, {
  required String title,
  required List<(String, String, String)> choices,
  Map<String, int> amounts = const {},
  Set<String> on = const {},
  List<(String, String)> off = const [],
  String? empty,
}) => showTkOpenSheet<Set<String>>(context, (_) => _PickSeveral(title: title, choices: choices, amounts: amounts, on: on, off: off, empty: empty));

class _PickSeveral extends StatefulWidget {
  const _PickSeveral({required this.title, required this.choices, required this.amounts, required this.on, this.off = const [], this.empty});
  final String title;
  final List<(String, String, String)> choices;
  final Map<String, int> amounts;
  final Set<String> on;
  final List<(String, String)> off;
  final String? empty;

  @override
  State<_PickSeveral> createState() => _PickSeveralState();
}

class _PickSeveralState extends State<_PickSeveral> {
  late final _picked = <String>{...widget.on};

  @override
  Widget build(BuildContext context) {
    final n = _picked.length;
    return TkFormSheet(
      fit: true,
      secondUnder: true,
      title: widget.title,
      crumb: n == 0 ? 'Choose who to pay' : '$n chosen',
      action: n == 0 ? 'Add' : 'Add $n',
      onAction: n == 0 ? null : () => Navigator.of(context).pop(_picked),
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkSection(
          inset: 66,
          empty: widget.empty ?? 'All of them are in the list already.',
          children: [
            for (final (key, title, sub) in widget.choices)
              Semantics(
                checked: _picked.contains(key),
                child: TkListRow(
                  title: title,
                  titleLines: 2,
                  letters: title.replaceAll('@', ''),
                  sub: sub,
                  subLines: 2,
                  amountKobo: widget.amounts[key],
                  trailing: TkRoundTick(_picked.contains(key)),
                  semanticsLabel: [title, if (widget.amounts[key] case final a?) naira(a), if (_picked.contains(key)) 'chosen'].join(', '),
                  onTap: () => setState(() => _picked.contains(key) ? _picked.remove(key) : _picked.add(key)),
                ),
              ),
          ],
        ),
        if (widget.off.isNotEmpty)
          TkSection(
            title: 'Not payable yet',
            inset: 66,
            children: [for (final (title, why) in widget.off) TkListRow(title: title, titleLines: 2, letters: title, quiet: true, sub: why, subLines: 3, chevron: false)],
          ),
      ],
    );
  }
}
