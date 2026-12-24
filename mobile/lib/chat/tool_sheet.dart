// A tool's sheet (web/src/pages/ChatTools.tsx ToolSheet): its list, with
// the search, the chips (the tool's own, then its rows' categories), each
// row, and the line to the rest. A row's form and the Add buttons are the
// tool's own (M6 selling, M7 orders, M8 money); a tool without one says it
// is coming, as the panel's button did.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/motion.dart';
import '../kit/list.dart';
import '../kit/modal.dart' show showComingSoon;
import '../kit/open.dart' show TkOpen;
import '../kit/sheet.dart';
import '../kit/kit.dart';
import '../theme/theme.dart';
import 'sizes_forms.dart' show GroupForm;
import 'bills_page.dart' show BillsPage;
import 'bookings_page.dart' show BookingsPage;
import 'invoices_page.dart' show InvoicesPage;
import 'money_page.dart' show MoneyPage;
import 'purchases_page.dart' show SuppliersPage;
import 'price_lists_page.dart' show PriceListsPage;
import 'stock_page.dart' show StockPage;
import 'tools.dart';
import 'products_page.dart' show ProductsPage;
import 'tools_panel.dart';
import 'table_tool.dart' show TablesPage;
import 'trade_orders_page.dart' show TradeOrdersPage;
import '../kit/mobile.dart' show TkRoute;

/// A tool's "Open …": the page it leads to (tools.ts `page`), where the
/// app has it as a screen; the rest say they are coming.
void openToolPage(BuildContext context, Tool tool, Auth auth) {
  final Widget? page = switch (tool.key) {
    'products' => ProductsPage(auth: auth),
    'stock' || 'sell' || 'handover' => StockPage(auth: auth),
    'services' => BookingsPage(auth: auth),
    'prices' => PriceListsPage(auth: auth),
    'orders' => TradeOrdersPage(auth: auth),
    'tables' => TablesPage(auth: auth),
    'invoices' => InvoicesPage(auth: auth),
    'bills' => BillsPage(auth: auth),
    'money' => MoneyPage(auth: auth, backLabel: 'Back'),
    'purchases' => SuppliersPage(auth: auth),
    _ => null,
  };
  if (page == null) return showComingSoon(context);
  Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));
}

/// ChatTools.tsx mayEdit: whether the person may change what a tool shows.
bool mayEdit(String key, bool Function(String) can) => switch (key) {
  'products' || 'stock' || 'tables' || 'sell' => can('table.edit'),
  'services' => can('table.edit') && can('storefront.manage'),
  'purchases' => can('storefront.manage'),
  'orders' => can('storefront.manage|order.handle'),
  'order' => can('table.edit') && can('storefront.manage'),
  'bills' || 'invoices' || 'money' => can('invoice.manage'),
  _ => can('storefront.manage'),
};

/// Opens [tool]'s sheet over the conversation.
Future<void> showToolSheet(
  BuildContext context, {
  required ToolsController tools,
  required Tool tool,
  String? chip,
  void Function(BuildContext context, ToolRow row)? onRow,
  ToolDetail? detail,
  Widget? footer,
  String? openId,
  void Function(String words)? onSaved,
  bool add = false,
}) {
  tools.chats.prefs?.rememberTool(tool.key);
  return showTkSheet<void>(
    context,
    // Back from the list: the tools panel again (kit.tsx ToolSheet onTools).
    (_) => ToolSheet(tools: tools, tool: tool, chip: chip, onRow: onRow, detail: detail, footer: footer, openId: openId, onSaved: onSaved, onTools: tools.toggle, add: add),
  );
}

/// A row's detail in its sheet (ChatTools.tsx Detail): the body and its own
/// foot; [done] with the words to show, once saved (the sheet then closes).
typedef ToolDetail = Widget? Function(BuildContext context, Tool tool, ToolRow? row, ToolHost host);

/// What a row's form (or a tool's Add) is given by its sheet.
class ToolHost {
  const ToolHost({required this.done, required this.back, required this.canEdit});

  /// Saved: the tick, the list read again, the sheet closing; [line], the
  /// change in words for where it was opened (null: nothing to tell).
  final void Function(String? line) done;

  /// Back to the list (a form's Cancel).
  final VoidCallback back;

  /// ChatTools.tsx mayEdit: whether the person may change it.
  final bool canEdit;
}

/// A product not sold in sizes and colours already (ChatTools.tsx plainItem).
bool _plain(ToolRow r) => r.data != null && ((r.data!['choices'] as List?)?.length ?? 0) == 0 && r.data!['variant_of'] == null;

/// The tools whose forms are drawn in the open look, as their pages are
/// (docs/spec/mobile-app-look.md, "Products, stock, bookings and suppliers").
/// An order to a supplier in a chat (PurchaseView) stays as it is.
const _openForms = {'products', 'stock', 'services', 'prices'};

class ToolSheet extends StatefulWidget {
  const ToolSheet({super.key, required this.tools, required this.tool, this.chip, this.onRow, this.detail, this.footer, this.openId, this.onSaved, this.onTools, this.add = false});

  /// Opens on the tool's "add one" form (a menu's "Add a product"), where
  /// the tool has one.
  final bool add;

  /// Back from the list: the sheet goes and the tools panel opens again.
  final VoidCallback? onTools;
  final ToolsController tools;
  final Tool tool;

  /// A chip already on (a category picked in "@").
  final String? chip;

  /// A row pressed (its form, where the tool has one here).
  final void Function(BuildContext context, ToolRow row)? onRow;

  /// A row opened in the sheet, where the tool's detail is here (null:
  /// [onRow], else coming soon).
  final ToolDetail? detail;

  /// A row to open once the list is read (a card's View order): its id,
  /// else its number when one row of those here has it.
  final String? openId;

  /// Saved from a row's detail: where it was opened says where it went.
  final void Function(String words)? onSaved;

  /// The sheet's own button, in place of the tool's (New order).
  final Widget? footer;

  @override
  State<ToolSheet> createState() => _ToolSheetState();
}

class _ToolSheetState extends State<ToolSheet> {
  /// When the list was first shown: its rows rise only then.
  DateTime? _listedAt;

  final _search = TextEditingController();
  late String? _chip = widget.chip;
  ToolRow? _open;

  /// One sheet, whatever it shows and in which look: pulled up, it stays up.
  final _sheet = GlobalKey();
  late bool _adding = widget.add && widget.tool.add != null;

  // Make one product with sizes and colours: choosing, then its form.
  bool _picking = false;
  bool _grouping = false;
  final _picked = <String>[];
  bool _saved = false;
  late bool _opening = widget.openId != null;

  void _done(String? line) {
    widget.tools.refresh(widget.tool);
    if (line != null) widget.onSaved?.call(line);
    if (!mounted) return;
    // FormFrame's SavedTick: "Saved", whatever was saved.
    setState(() => _saved = true);
    Future<void>.delayed(const Duration(milliseconds: 1300), () {
      if (mounted) Navigator.of(context).pop();
    });
  }

  @override
  void initState() {
    super.initState();
    _search.addListener(() => setState(() {}));
    widget.tools.load([widget.tool], again: true);
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.tools,
      builder: (context, _) {
        final c = widget.tools;
        final tool = widget.tool;
        final list = c.rowsOf(tool);
        final title = tool.titleOf(list);
        final name = title.toLowerCase();
        final add = tool.add;
        final canAdd = add != null && mayEdit(tool.key, c.can);
        if (_opening && list != null) {
          _opening = false;
          // ChatTools.tsx startRow.
          final named = list.where((r) => r.data?['reference'] == widget.openId).toList();
          _open = list.where((r) => r.id == widget.openId).firstOrNull ?? (named.length == 1 ? named.single : null);
        }
        final open = _open;
        final host = ToolHost(done: _done, back: () => setState(() => (_open = null, _adding = false)), canEdit: mayEdit(tool.key, c.can));
        final detail = open == null && !_adding ? null : widget.detail?.call(context, widget.tool, open, host);
        if ((open != null || _adding) && detail != null) {
          final form = TkSheet(
            key: _sheet,
            // A row: its name, the tool's above; a new one: its Add's words.
            title: open?.name ?? add ?? title,
            crumb: open == null ? null : title,
            onBack: host.back,
            overlay: _saved ? const TkSavedTick() : null,
            body: detail,
          );
          // A form of the pages the open look has taken: in it too.
          return _openForms.contains(tool.key) ? TkOpen(child: form) : form;
        }
        if (_grouping && list != null) {
          return TkSheet(
            key: _sheet,
            title: 'Make one product',
            onBack: () => setState(() => _grouping = false),
            overlay: _saved ? const TkSavedTick() : null,
            body: GroupForm(
              auth: c.chats.auth,
              items: [
                // In the list's order, as the web's picked rows.
                for (final r in list)
                  if (_picked.contains(r.id) && r.data != null) r.data!,
              ],
              onSaved: (line) {
                setState(() {
                  _picking = false;
                  _grouping = false;
                  _picked.clear();
                });
                _done(line);
              },
              onCancel: () => setState(() => _grouping = false),
            ),
          );
        }
        final adds = canAdd && widget.detail?.call(context, widget.tool, null, host) != null;
        return TkSheet(
          key: _sheet,
          title: title,
          count: list?.length,
          onBack: _picking
              ? () => setState(() {
                  _picking = false;
                  _picked.clear();
                })
              : widget.onTools == null
              ? null
              : () {
                  Navigator.of(context).pop();
                  widget.onTools!();
                },
          overlay: _saved ? const TkSavedTick() : null,
          footer: _picking
              ? TkCta(
                  label: _picked.length < 2 ? 'Choose at least two' : 'Make one product of ${_picked.length}',
                  onTap: _picked.length < 2 ? null : () => setState(() => _grouping = true),
                )
              : widget.footer ??
                    TkCta(
                      label: canAdd ? add : tool.more,
                      icon: canAdd ? 'plus' : null,
                      onTap: adds ? () => setState(() => _adding = true) : () => openToolPage(context, tool, c.chats.auth),
                    ),
          body: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSearchBox(controller: _search, hint: 'Search $name'),
              if (list != null && (tool.chips.isNotEmpty || categoryChips(list, _chip).isNotEmpty))
                TkChipRow(
                  chips: [
                    for (final ch in [...tool.chips, ...categoryChips(list, _chip)])
                      (label: '${ch.label} · ${list.where((r) => r.tags.contains(ch.tag)).length}', tag: ch.tag),
                  ],
                  on: _chip,
                  onPick: (tag) => setState(() => _chip = tag),
                ),
              // Make one product with sizes and colours (Products, for those who
              // may change them, with two plain items): `.tk-group-bar`.
              if (tool.key == 'products' && mayEdit(tool.key, c.can) && (list ?? const []).where(_plain).length >= 2)
                Padding(
                  padding: const EdgeInsets.fromLTRB(20, 0, 20, 8),
                  child: _picking
                      ? Wrap(
                          spacing: 8,
                          runSpacing: 8,
                          crossAxisAlignment: WrapCrossAlignment.center,
                          children: [
                            Semantics(
                              liveRegion: true,
                              child: Text(
                                'Choose the items that are one product in sizes and colours.',
                                style: tkText(size: 15, color: TkTheme.tokens(context).muted),
                              ),
                            ),
                            TkSoftButton(
                              label: 'Cancel',
                              onTap: () => setState(() {
                                _picking = false;
                                _picked.clear();
                              }),
                            ),
                          ],
                        )
                      : Align(
                          alignment: Alignment.centerLeft,
                          child: TkSoftButton(label: 'Make one product with sizes and colours', onTap: () => setState(() => _picking = true)),
                        ),
                ),
              Expanded(child: _list(context, list, name)),
            ],
          ),
        );
      },
    );
  }

  Widget _list(BuildContext context, List<ToolRow>? list, String name) {
    final c = widget.tools;
    final tool = widget.tool;
    // `.tk-sheet-list { padding: 0 12px }`
    const pad = EdgeInsets.symmetric(horizontal: 12);
    if (c.failed(tool)) {
      return ListView(
        padding: pad,
        children: [
          TkEmpty(
            title: 'Your $name could not be loaded',
            line: 'Check your connection, then try again.',
            action: TkSoftButton(label: 'Try again', onTap: () => c.retry(tool)),
          ),
        ],
      );
    }
    if (list == null) {
      return ListView(padding: pad, children: [TkLoading(label: 'Loading $name…')]);
    }
    final shown = filterRows(list, _chip, _search.text);
    if (shown.isEmpty) {
      return ListView(
        padding: pad,
        children: [
          list.isEmpty
              ? TkEmpty(
                  icon: tool.icon,
                  title: 'No $name yet',
                  line: tool.add != null ? '${tool.add} to put the first one here.' : '${tool.more} to add the first.',
                )
              : const TkEmpty(icon: 'search', title: 'Nothing matches', line: 'Try another word, or show all.'),
        ],
      );
    }
    // ChatTools.tsx `.tk-stagger`: the rows follow the sheet up as it
    // opens; ones scrolled to later are simply there.
    final listedAt = _listedAt ??= DateTime.now();
    final rising = DateTime.now().difference(listedAt) < const Duration(milliseconds: 300);
    return ListView.builder(
      padding: pad,
      itemCount: shown.length + 1,
      itemBuilder: (context, i) {
        if (i == shown.length) {
          // The rest, for what the sheet does not do, after the list.
          return Padding(padding: const EdgeInsets.only(top: 6), child: TkSheetMore(label: tool.more, onTap: () => openToolPage(context, tool, c.chats.auth)));
        }
        final r = shown[i];
        if (_picking) return _pickRow(context, r);
        final row = TkRow(
          name: r.name,
          sub: r.sub,
          letters: tool.rowIcon == null ? tileLetters(r.name) : null,
          icon: tool.rowIcon,
          pill: r.pill == null ? null : TkPill(r.pill!.text, tone: r.pill!.tone),
          onTap: () => widget.detail?.call(context, widget.tool, r, ToolHost(done: _done, back: () {}, canEdit: false)) != null
              ? setState(() => _open = r)
              : widget.onRow != null
              ? widget.onRow!(context, r)
              : showComingSoon(context),
        );
        // The rows on one card (docs/spec/mobile-app-look.md, "The chat").
        final carded = TkCardSlice(first: i == 0, last: i == shown.length - 1, child: Padding(padding: const EdgeInsets.symmetric(horizontal: 12), child: row));
        return rising ? TkIn.sheetRow(key: ValueKey('rise ${r.id}'), index: i, child: carded) : carded;
      },
    );
  }

  /// `.tk-row.tk-pick`: a box to choose it; one sold in sizes already is
  /// shown, not to be chosen.
  Widget _pickRow(BuildContext context, ToolRow r) {
    final t = TkTheme.tokens(context);
    final ok = _plain(r);
    final on = _picked.contains(r.id);
    return Semantics(
      checked: on,
      enabled: ok,
      label: r.name,
      excludeSemantics: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: !ok ? null : () => setState(() => on ? _picked.remove(r.id) : _picked.add(r.id)),
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 10, horizontal: 8),
          child: Row(
            children: [
              TkCheckbox(checked: on),
              const SizedBox(width: 14),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(r.name, style: tkText(size: 16, weight: 600, color: ok ? t.text : t.muted)),
                    Text(ok ? r.sub : 'Already sold in sizes and colours', style: tkText(size: 14, color: t.muted)),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
