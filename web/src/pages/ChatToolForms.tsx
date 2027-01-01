import { Link } from "react-router-dom";
import { areaOn } from "../lib/areas";
import { itemPage } from "../lib/madeDaily";
import { useState } from "react";
import {
  del,
  get,
  patch,
  post,
  postForm,
  postOnce,
  put,
  sendWith,
} from "../api";
import { FormFrame, formKey as key, type Saver } from "./FormFrame";
import { GridStockIn, SizesEditor } from "./SizesForms";
import { OptionsEditor } from "./OptionsEditor";
import { optionForms, optionsProblem, optionsRequest } from "../lib/fronts";
import { hasSizes, sizesLine, sizesWords } from "../lib/variants";
import {
  PendingPhotos,
  PhotoFailures,
  ProductPhotos,
  sendAll,
  SendingLine,
  type Sending,
} from "./ProductPhotos";
import { type PhotoPick } from "../lib/photos";
import { useConfirm } from "./ConfirmSheet";
import { KitEmpty, KitField, KitLoading, Pill, useSheetStep } from "../kit";
import { serviceRow } from "../lib/bookings";
import type { Service, ServiceColumns } from "../lib/bookings";
import { DELIVERY_STEPS, ORDER_STEPS } from "../lib/cardframe";
import {
  HIDDEN_WORDS,
  itemsWithPrice,
  listFor,
  listLabel,
  ownSizePrices,
  sharedWords,
  type PriceList,
} from "../lib/pricelists";
import type { BusinessLink } from "../lib/links";
import { useAuth } from "../auth";
import {
  addRequest,
  countedByLine,
  emptyItem,
  itemProblem,
  quantity,
  rowCount,
  soldAsLine,
  usesWords,
  type StockItem,
  type StockItemRow,
  type StockItemsView,
  type StockView,
} from "../lib/stock";
import { categoriesOf } from "../lib/mentions";
import { formatPrice, type Storefront } from "../lib/storefront";
import { cellText, cellValue, isKept, KEPT_MESSAGE, type Row, type Table } from "../lib/tables";
import type { TradeOrder } from "../lib/tradeorders";
import {
  nairaKobo,
  nairaText,
  orderLine,
  productLine,
  serviceLine,
  stockInLine,
} from "../lib/toolforms";
import { ErrorBox, useLoad } from "../ui";
import { TableViewer } from "./TableViewer";
import { CouldNotSheet, NotHome, RiderSaid, useVoicePlace } from "./RiderDeliveries";
import { deliveryPlace, withSaid, type SaidLine } from "../lib/ridervoice";
import type { Prefill } from "../lib/intents";

// The chat tools' forms (docs/spec/chat-tools.md §4): each does the common
// task in the sheet and saves through the same API as the page; the
// server tells the change as a diary line (chat_changes.go). What a form
// gives back is the words for the toast. Someone who may not change it
// sees it, with no Save.

/** What a form does on Save: words for what changed, or null for nothing. */

/** A chat tool's write, marked so a table row added is told as a change. */
const toolPost = <T,>(path: string, body: unknown) =>
  sendWith<T>("POST", path, body, { "X-Taskiem-Diary": "1" });
const toolPatch = <T,>(path: string, body: unknown) =>
  sendWith<T>("PATCH", path, body, { "X-Taskiem-Diary": "1" });

/** − n + for a count. */
function Stepper({
  label,
  value,
  onChange,
}: {
  label: string;
  value: number;
  onChange: (n: number) => void;
}) {
  return (
    <div className="tk-stepper" role="group" aria-label={label}>
      <button
        type="button"
        aria-label="One fewer"
        onClick={() => onChange(Math.max(0, value - 1))}
      >
        −
      </button>
      <input
        inputMode="numeric"
        aria-label={label}
        value={String(value)}
        onChange={(e) =>
          onChange(Math.max(0, Number(e.target.value.replace(/\D/g, "")) || 0))
        }
      />
      <button
        type="button"
        aria-label="One more"
        onClick={() => onChange(value + 1)}
      >
        +
      </button>
    </div>
  );
}

/** Said where a price cannot be changed by who looks at it. */
const PRICES_WORDS = "An owner or an admin changes what things sell for.";

function Money({
  label,
  value,
  onChange,
  hint,
  off,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  hint?: string;
  off?: boolean;
}) {
  return (
    <KitField label={label} hint={hint}>
      <span className="tk-money">
        <span aria-hidden="true">₦</span>
        <input
          disabled={off}
          inputMode="decimal"
          value={value}
          aria-label={`${label} in naira`}
          onChange={(e) => onChange(e.target.value)}
        />
      </span>
    </KitField>
  );
}

/** An on/off switch with its words, as the designs draw it. */
function Switch({
  label,
  hint,
  on,
  onChange,
}: {
  label: string;
  hint?: string;
  on: boolean;
  onChange: (v: boolean) => void;
}) {
  return (
    <div className="tk-form-row">
      <span>
        <span className="tk-form-row-title">{label}</span>
        {hint && <span className="tk-form-row-sub">{hint}</span>}
      </span>
      <button
        type="button"
        role="switch"
        aria-checked={on}
        aria-label={label}
        className="tk-switch"
        onClick={() => onChange(!on)}
      >
        <span />
      </button>
    </div>
  );
}

/** A product's category (docs/spec/chat-categories-and-variants.md): any
 * word the owner types, with the categories already used offered as chips
 * ("Sneakers · 48"), so spellings don't drift. */
function CategoryField({
  value,
  onChange,
}: {
  value: string;
  onChange: (v: string) => void;
}) {
  const used = useLoad(
    () =>
      get<StockView>("/v1/stock").then(
        (r) => categoriesOf(r.items),
        () => [],
      ),
    [],
  );
  const q = value.trim().toLowerCase();
  const offer = (used.data ?? [])
    .filter(
      (c) =>
        c.name.toLowerCase() !== q &&
        (q === "" || c.name.toLowerCase().includes(q)),
    )
    .slice(0, 6);
  return (
    <div className="tk-category">
      <KitField
        label="Category"
        hint="Sneakers, Soft drinks… Search and the chips use it."
      >
        <input
          value={value}
          maxLength={60}
          placeholder="None"
          onChange={(e) => onChange(e.target.value)}
        />
      </KitField>
      {offer.length > 0 && (
        <div
          className="tk-chips tk-field-chips"
          role="group"
          aria-label="Categories you use"
        >
          {offer.map((c) => (
            <button key={c.name} type="button" onClick={() => onChange(c.name)}>
              {c.name} · {c.count}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

/** A product: its photo, price, count on the shelf, and whether it shows. */
export function ProductForm({
  item,
  onSaved,
  prefill,
  canEdit = true,
  onCancel,
  link,
}: {
  item: StockItem;
  onSaved: (line: string | null) => void;
  prefill?: Prefill;
  canEdit?: boolean;
  onCancel?: () => void;
  /** The business whose conversation it was opened from (its list first). */
  link?: string;
}) {
  // Its sizes and colours, set up in place of the form (chat categories
  // Part B).
  const [sizesOpen, setSizesOpen] = useState(false);
  // The sizes over the product's form: Back comes back to the form.
  useSheetStep(sizesOpen, () => setSizesOpen(false));
  // What it is counted by, chosen in place of the form, as its sizes are.
  const [countedOpen, setCountedOpen] = useState(false);
  useSheetStep(countedOpen, () => setCountedOpen(false));
  const [name, setName] = useState(item.name);
  // Its price on a price list, and who the list is shared with (the
  // DeskSeller board): for those who keep the storefront's prices.
  const { can, me } = useAuth();
  // A product sold in sizes and colours is listed once: its trade price is
  // each size's (unless one has its own), its lowest price too.
  const trade = can("storefront.manage");
  const lists = useLoad(
    () =>
      trade
        ? get<{ lists: PriceList[] }>("/v1/price-lists").then((r) => r.lists)
        : Promise.resolve([] as PriceList[]),
    [],
  );
  const linked = useLoad(
    () =>
      trade
        ? get<{ links: BusinessLink[] }>("/v1/links").then((r) =>
            r.links.filter((l) => l.state === "active"),
          )
        : Promise.resolve([] as BusinessLink[]),
    [],
  );
  // The lowest price staff may agree to (phase 7); under it, the owner's OK.
  const floors = useLoad(
    () =>
      trade
        ? get<{ floors: Record<string, number> }>("/v1/trade-floors").then(
            (r) => r.floors,
          )
        : Promise.resolve({} as Record<string, number>),
    [],
  );
  const floorWas = floors.data?.[item.id];
  const [floorText, setFloorText] = useState<string | null>(null);
  const floorShown =
    floorText ?? (floorWas !== undefined ? nairaText(floorWas) : "");
  const floorKobo = floorShown.trim() === "" ? 0 : nairaKobo(floorShown);
  const [listId, setListId] = useState<string>();
  const chosen =
    lists.data &&
    (lists.data.find((l) => l.id === listId) ??
      listFor(lists.data, item.id, link));
  const onList = chosen?.items.find((x) => x.item_id === item.id);
  const [tradePrice, setTradePrice] = useState<string | null>(null);
  const tradeShown = tradePrice ?? (onList ? nairaText(onList.price_kobo) : "");
  const tradeKobo = nairaKobo(tradeShown);
  const [share, setShare] = useState<string[] | null>(null);
  const sharing = share ?? chosen?.links ?? [];
  const [picking, setPicking] = useState(false);
  const names = new Map((linked.data ?? []).map((l) => [l.id, l.name]));
  const [price, setPrice] = useState(
    prefill?.priceKobo !== undefined
      ? nairaText(prefill.priceKobo)
      : item.price_kobo !== undefined
        ? nairaText(item.price_kobo)
        : "",
  );
  // The count is sent only when it was changed (an item may have none).
  const [count, setCount] = useState<number | null>(item.stock);
  const [shown, setShown] = useState(item.available);
  const [category, setCategory] = useState(item.category ?? "");
  // Its groups of choices (a size, extras; shopping plan P7), sent only
  // when changed.
  const [options, setOptions] = useState(() => optionForms(item.options));
  const optionsChanged =
    JSON.stringify(optionsRequest(options)) !==
    JSON.stringify(optionsRequest(optionForms(item.options)));
  const optionsWrong = optionsChanged ? optionsProblem(options) : "";
  const kobo = nairaKobo(price);
  const save: Saver = async () => {
    const said: string[] = [];
    const change: Record<string, unknown> = {};
    if (optionsChanged) change.options = optionsRequest(options);
    if (!Number.isNaN(kobo) && kobo !== item.price_kobo)
      change.price_kobo = kobo;
    if (name.trim() && name.trim() !== item.name) change.name = name.trim();
    if (shown !== item.available) change.available = shown;
    if (category.trim() !== (item.category ?? ""))
      change.category = category.trim();
    let shopNote = "";
    if (Object.keys(change).length) {
      const r = await patch<{ shop_note?: string }>(
        `/v1/stock/items/${encodeURIComponent(item.id)}`,
        change,
      );
      // A price saved that the shop does not show yet: said so.
      shopNote = r?.shop_note ?? "";
      said.push("Saved");
    }
    if (
      chosen &&
      tradePrice !== null &&
      tradeShown.trim() !== "" &&
      !Number.isNaN(tradeKobo) &&
      tradeKobo !== onList?.price_kobo
    ) {
      await put(`/v1/price-lists/${chosen.id}/items`, {
        items: itemsWithPrice(chosen, item.id, tradeKobo),
      });
      said.push("Priced");
    }
    if (
      chosen &&
      share !== null &&
      [...share].sort().join() !== [...chosen.links].sort().join()
    ) {
      await put(`/v1/price-lists/${chosen.id}/links`, { links: share });
      said.push("Shared");
    }
    if (
      floors.data &&
      floorText !== null &&
      !Number.isNaN(floorKobo) &&
      floorKobo !== (floorWas ?? 0)
    ) {
      await put("/v1/trade-floors", {
        item_id: item.id,
        floor_kobo: floorKobo,
      });
      said.push("Lowest price set");
    }
    if (count !== null && count !== item.stock) {
      await postOnce("/v1/stock/movements", key(), {
        item_id: item.id,
        reason: "count",
        count,
        note: "Counted in chat",
      });
      said.push("Counted");
    }
    if (shopNote) return shopNote;
    return said.length ? `${name.trim() || item.name}: saved` : null;
  };
  if (sizesOpen)
    return (
      <SizesEditor
        item={item}
        onSaved={onSaved}
        onCancel={() => setSizesOpen(false)}
      />
    );
  if (countedOpen)
    return (
      <CountedByForm
        item={item}
        onSaved={onSaved}
        onCancel={() => setCountedOpen(false)}
      />
    );
  return (
    <FormFrame
      save={save}
      onSaved={onSaved}
      canEdit={canEdit}
      onCancel={onCancel}
      ready={
        name.trim() !== "" &&
        optionsWrong === "" &&
        (price.trim() === "" || !Number.isNaN(kobo)) &&
        (tradeShown.trim() === "" || !Number.isNaN(tradeKobo)) &&
        !Number.isNaN(floorKobo)
      }
    >
      <ProductPhotos row={item.id} name={item.name} canEdit={canEdit} />
      <KitField label="Name">
        <input
          value={name}
          maxLength={120}
          onChange={(e) => setName(e.target.value)}
        />
      </KitField>
      <CategoryField value={category} onChange={setCategory} />
      {chosen ? (
        <>
          <div className="tk-form-two">
            <Money label="Storefront price" value={price} onChange={setPrice} />
            <Money
              label={listLabel(chosen.name)}
              value={tradeShown}
              onChange={setTradePrice}
            />
          </div>
          {(lists.data?.length ?? 0) > 1 && (
            <label className="tk-list-pick">
              Price list
              <select
                value={chosen.id}
                onChange={(e) => {
                  setListId(e.target.value);
                  setTradePrice(null);
                  setShare(null);
                  setPicking(false);
                }}
              >
                {lists.data?.map((l) => (
                  <option key={l.id} value={l.id}>
                    {l.name}
                  </option>
                ))}
              </select>
            </label>
          )}
          <div className="tk-share-box">
            <span>
              <span className="tk-form-row-title">Shared with</span>
              <span className="tk-form-row-sub" data-testid="shared-with">
                {sharedWords(sharing, names)}
              </span>
            </span>
            <button
              type="button"
              className="tk-share-change"
              aria-expanded={picking}
              onClick={() => setPicking(!picking)}
            >
              {picking ? "Done" : "Change"}
              <span className="sr-only"> who sees the {chosen.name} list</span>
            </button>
          </div>
          {picking && (
            <fieldset className="tk-share-pick">
              <legend className="sr-only">
                Who sees the {chosen.name} list
              </legend>
              {(linked.data ?? []).length === 0 ? (
                <p className="tk-form-row-sub">
                  No linked businesses yet. Link with a business to share a
                  list.
                </p>
              ) : (
                (linked.data ?? []).map((l) => (
                  <label key={l.id} className="tk-share-row">
                    <input
                      type="checkbox"
                      checked={sharing.includes(l.id)}
                      onChange={(e) =>
                        setShare(
                          e.target.checked
                            ? [...sharing, l.id]
                            : sharing.filter((x) => x !== l.id),
                        )
                      }
                    />
                    {l.name}
                  </label>
                ))
              )}
            </fieldset>
          )}
          {floors.data && (
            <Money
              label="Lowest price"
              value={floorShown}
              onChange={setFloorText}
              hint={
                floorKobo > 0 && tradeKobo > 0 && floorKobo > tradeKobo
                  ? "Higher than the trade price: every offer will wait for you."
                  : "Staff can agree offers down to this. Under it, an offer waits for your OK. Buyers never see it."
              }
            />
          )}
        </>
      ) : (
        <Money
          label="Price"
          value={price}
          onChange={setPrice}
          off={!trade}
          hint={trade ? undefined : PRICES_WORDS}
        />
      )}
      {hasSizes(item) ? null : (
        <div className="tk-form-row">
          <span>
            <span className="tk-form-row-title">In stock</span>
            <span className="tk-form-row-sub">
              {count === null
                ? "No count yet: set one"
                : "Counts down as orders are accepted"}
            </span>
          </span>
          <Stepper label="In stock" value={count ?? 0} onChange={setCount} />
        </div>
      )}
      <CountedByRow
        item={item}
        canEdit={canEdit}
        onOpen={() => setCountedOpen(true)}
      />
      <SizesRow
        item={item}
        canEdit={canEdit}
        onOpen={() => setSizesOpen(true)}
      />
      {can("storefront.manage|order.handle") && areaOn(me?.areas, "orders") && (
        <div className="tk-form-row">
          <span>
            <span className="tk-form-row-title">How it is sold</span>
            <span className="tk-form-row-sub">
              Counted, made daily or made to order; out for today
            </span>
          </span>
          <Link className="tk-btn soft" to={itemPage(item.id, item.name)}>
            Open<span className="sr-only"> how {item.name} is sold</span>
          </Link>
        </div>
      )}
      {trade && (
        <>
          <Switch
            label="Show on your storefront"
            hint="And on price lists you share"
            on={shown}
            onChange={setShown}
          />
          {/* Its choices to pick when ordering (shopping plan P7), after what
              it costs and whether it shows, as the app has them. */}
          <OptionsEditor kit value={options} onChange={setOptions} />
        </>
      )}
      {optionsWrong && <p className="error-text">{optionsWrong}</p>}
      {chosen && (
        <p className="tk-share-note">
          <b>Saving posts a line in this chat</b> and updates the price for
          every business on the {listLabel(chosen.name)}.
        </p>
      )}
    </FormFrame>
  );
}

/** A product's sizes and colours, in its form: how many, and the way to
 * set them up or change them. */
function SizesRow({
  item,
  canEdit,
  onOpen,
}: {
  item: StockItem;
  canEdit: boolean;
  onOpen: () => void;
}) {
  const all = useLoad(
    () =>
      hasSizes(item)
        ? get<StockView>("/v1/stock").then((r) => r.items)
        : Promise.resolve([] as StockItem[]),
    [item.id],
  );
  const line =
    hasSizes(item) && all.data ? sizesLine(all.data, item.id) : undefined;
  return (
    <div className="tk-form-row">
      <span>
        <span className="tk-form-row-title">Sizes and colours</span>
        <span className="tk-form-row-sub">
          {!hasSizes(item)
            ? "A count for each size and colour"
            : line
              ? `${sizesWords(line.count)}${line.stock !== null ? ` · ${line.stock} in stock` : ""}${line.low ? ` · ${line.low} low` : ""}`
              : "Loading…"}
        </span>
      </span>
      {canEdit && (
        <button type="button" className="tk-btn soft" onClick={onOpen}>
          {hasSizes(item) ? "Change" : "Set up"}
          <span className="sr-only"> sizes and colours</span>
        </button>
      )}
    </div>
  );
}

/** The stock items a business counts, for Counted by (all, not those
 * retired). */
const stockItems = () =>
  get<StockItemsView>("/v1/stock/stock-items?show=all").then((r) => r.items);

/** Counted by (what a business buys §4.5), in a product's form: its stock
 * item, how many one sale uses, and the count; or why it has none of its
 * own (sold in sizes and colours: each is counted by its own). */
function CountedByRow({
  item,
  canEdit,
  onOpen,
}: {
  item: StockItem;
  canEdit: boolean;
  onOpen: () => void;
}) {
  const rows = useLoad(
    () =>
      item.stock_item_id ? stockItems() : Promise.resolve([] as StockItemRow[]),
    [item.stock_item_id],
  );
  const sizes = hasSizes(item);
  return (
    <div className="tk-form-row" data-testid="counted-by">
      <span>
        <span className="tk-form-row-title">Counted by</span>
        <span className="tk-form-row-sub">
          {rows.error ? "Could not be loaded" : countedByLine(item, rows.data)}
        </span>
      </span>
      {canEdit && !sizes && (
        <button type="button" className="tk-btn soft" onClick={onOpen}>
          Change<span className="sr-only"> what it is counted by</span>
        </button>
      )}
    </div>
  );
}

/** Choose what a product is counted by: one of the stock items, and how
 * many of it one sale uses (a pack of 6 uses 6), or none. */
function CountedByForm({
  item,
  onSaved,
  onCancel,
}: {
  item: StockItem;
  onSaved: (line: string | null) => void;
  onCancel: () => void;
}) {
  const rows = useLoad(stockItems, []);
  const [chosen, setChosen] = useState<string>(item.stock_item_id ?? "");
  const [uses, setUses] = useState(item.uses ?? 1);
  const [find, setFind] = useState("");
  const q = find.trim().toLowerCase();
  const shown = (rows.data ?? []).filter(
    (r) => r.id === chosen || q === "" || r.name.toLowerCase().includes(q),
  );
  const picked = rows.data?.find((r) => r.id === chosen);
  const path = `/v1/stock/products/${encodeURIComponent(item.id)}/counted-by`;
  const save: Saver = async () => {
    if (!chosen) {
      if (!item.stock_item_id) return null;
      await del(path);
      return `${item.name}: not counted`;
    }
    if (chosen === item.stock_item_id && uses === (item.uses ?? 1)) return null;
    await put(path, { stock_item_id: chosen, uses });
    return `${item.name}: counted by ${picked?.name ?? "a stock item"}${uses > 1 ? `, ${usesWords(uses, picked?.unit)} a sale` : ""}`;
  };
  return (
    <FormFrame
      save={save}
      onSaved={onSaved}
      onCancel={onCancel}
      ready={!!rows.data && uses >= 1 && uses <= 1_000_000}
    >
      <p className="tk-form-now">
        What selling one {item.name} lowers, and by how many.
      </p>
      <KitField label="Find it">
        <input
          type="search"
          value={find}
          placeholder="Malt bottle"
          onChange={(e) => setFind(e.target.value)}
        />
      </KitField>
      {rows.error ? (
        <ErrorBox error={rows.error} />
      ) : !rows.data ? (
        <KitLoading label="Loading what you count…" />
      ) : (
        <fieldset className="tk-share-pick" data-testid="counted-pick">
          <legend className="sr-only">Counted by</legend>
          <label className="tk-share-row">
            <input
              type="radio"
              name="counted-by"
              checked={chosen === ""}
              onChange={() => setChosen("")}
            />
            <span>
              <span className="tk-form-row-title">None</span>
              <span className="tk-form-row-sub">
                Not counted: selling it changes no count
              </span>
            </span>
          </label>
          {shown.map((r) => (
            <label key={r.id} className="tk-share-row">
              <input
                type="radio"
                name="counted-by"
                checked={chosen === r.id}
                onChange={() => setChosen(r.id)}
              />
              <span>
                <span className="tk-form-row-title">{r.name}</span>
                <span className="tk-form-row-sub">
                  {rowCount(r)} · {soldAsLine(r)}
                </span>
              </span>
            </label>
          ))}
        </fieldset>
      )}
      {chosen && (
        <div className="tk-form-row">
          <span>
            <span className="tk-form-row-title">One sale uses</span>
            <span className="tk-form-row-sub">
              {picked
                ? `${quantity(uses, picked.unit)} of ${picked.name}. A pack of 6 uses 6.`
                : "A pack of 6 uses 6."}
            </span>
          </span>
          <Stepper
            label="One sale uses"
            value={uses}
            onChange={(n) => setUses(Math.max(1, n))}
          />
        </div>
      )}
    </FormFrame>
  );
}

/** Add something to count, from the Stock tool (what a business buys
 * §4.5): its name and how many, then Do you sell it? Yes adds its product
 * too, with its price; No, a material only. */
export function CountAdd({
  onSaved,
  onCancel,
}: {
  onSaved: (line: string | null) => void;
  onCancel?: () => void;
}) {
  const [name, setName] = useState("");
  const [unit, setUnit] = useState("");
  const [count, setCount] = useState(0);
  const [sells, setSells] = useState<boolean | null>(null);
  const [price, setPrice] = useState("");
  const prices = useAuth().can("storefront.manage"); // who sets selling prices
  const kobo = nairaKobo(price);
  const f = { ...emptyItem(), name, unit, quantity: String(count) };
  const ok =
    sells !== null &&
    itemProblem(f, true) === null &&
    (!sells || price.trim() === "" || (!Number.isNaN(kobo) && kobo > 0));
  const save: Saver = async () => {
    await postOnce("/v1/stock/items", key(), {
      ...addRequest(f, !!sells),
      ...(sells && price.trim() !== "" ? { price_kobo: kobo } : {}),
    });
    const what = `${quantity(count, unit.trim() || undefined)} of ${name.trim()}`;
    return sells
      ? `New product: ${name.trim()}, counting ${what}`
      : `Now counting ${what}`;
  };
  return (
    <FormFrame
      save={save}
      onSaved={onSaved}
      onCancel={onCancel}
      saveWords="Add it"
      ready={ok}
    >
      <KitField label="What is it">
        <input
          value={name}
          maxLength={120}
          onChange={(e) => setName(e.target.value)}
          placeholder="Ankara fabric"
        />
      </KitField>
      <KitField label="Counted in" hint="yard, bag, carton… Empty for pieces.">
        <input
          value={unit}
          maxLength={30}
          onChange={(e) => setUnit(e.target.value)}
        />
      </KitField>
      <div className="tk-form-row">
        <span className="tk-form-row-title">How many you have</span>
        <Stepper label="How many you have" value={count} onChange={setCount} />
      </div>
      <fieldset className="tk-share-pick">
        <legend className="tk-form-row-title">Do you sell it?</legend>
        <label className="tk-share-row">
          <input
            type="radio"
            name="sells"
            checked={sells === true}
            onChange={() => setSells(true)}
          />
          Yes, I sell it
        </label>
        <label className="tk-share-row">
          <input
            type="radio"
            name="sells"
            checked={sells === false}
            onChange={() => setSells(false)}
          />
          No, I don't
        </label>
      </fieldset>
      {sells === true && !prices && (
        <p className="tk-form-now">
          It is not on your page yet: an owner or an admin sets its price.
        </p>
      )}
      {sells === true && prices && (
        <Money
          label="Price"
          value={price}
          onChange={setPrice}
          hint="Without one, it is not shown on your page."
        />
      )}
      {sells === false && (
        <p className="tk-form-now">
          Only counted: it is not added to your products.
        </p>
      )}
    </FormFrame>
  );
}

/** A new product: its name, price, unit and how many there are. */
export function ProductAdd({
  onSaved,
}: {
  onSaved: (line: string | null) => void;
}) {
  const [name, setName] = useState("");
  const [price, setPrice] = useState("");
  const [unit, setUnit] = useState("");
  const [category, setCategory] = useState("");
  const [count, setCount] = useState(0);
  // Its photos (chat categories Part C): held until the product exists,
  // then sent to it. One that does not go leaves the product added and
  // the form open, to send it again.
  const { can } = useAuth();
  // Its photos and its price are for who manages the storefront.
  const photosOK = can("storefront.manage");
  const [picks, setPicks] = useState<PhotoPick[]>([]);
  const [added, setAdded] = useState<string>();
  const [failed, setFailed] = useState<{ pick: PhotoPick; why: string }[]>([]);
  const [sending, setSending] = useState<Sending>();
  const kobo = nairaKobo(price);
  const save: Saver = async () => {
    let id = added;
    if (!id) {
      const out = await postOnce<{ item: { id: string } }>(
        "/v1/stock/items",
        key(),
        {
          name: name.trim(),
          ...(photosOK ? { price_kobo: kobo } : {}),
          unit: unit.trim(),
          quantity: count,
          ...(category.trim() ? { category: category.trim() } : {}),
        },
      );
      id = out.item.id;
    }
    const todo = added ? failed.map((f) => f.pick) : photosOK ? picks : [];
    if (todo.length) {
      setSending({ done: 0, of: todo.length });
      const bad = await sendAll(
        id,
        todo,
        added ? picks.length - failed.length : 0,
        () => setSending((x) => x && { ...x, done: x.done + 1 }),
      ).finally(() => setSending(undefined));
      await post("/v1/storefront/catalogue/refresh").catch(() => undefined);
      if (bad.length) {
        setAdded(id);
        setFailed(bad);
        throw new Error(
          `${name.trim()} is added, but ${bad.length === 1 ? "a photo" : `${bad.length} photos`} did not go. Press Send the photos again, or close: the product stays.`,
        );
      }
    }
    return photosOK
      ? productLine(name.trim(), kobo, unit.trim() || undefined)
      : `New product: ${name.trim()}, with no price yet`;
  };
  return (
    <FormFrame
      save={save}
      onSaved={onSaved}
      saveWords={added ? "Send the photos again" : "Add product"}
      ready={name.trim() !== "" && (kobo > 0 || !photosOK)}
    >
      <SendingLine sending={sending} />
      {photosOK &&
        (added ? (
          <PhotoFailures failed={failed} onRetry={() => undefined} hideRetry />
        ) : (
          <PendingPhotos picks={picks} onChange={setPicks} />
        ))}
      {added ? (
        // Added: what is left is its photos, said above; nothing else to change here.
        <p className="tk-form-now">{name.trim()} is in your products.</p>
      ) : (
        <>
          <KitField label="Name">
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Rice, 50kg bag"
            />
          </KitField>
          <CategoryField value={category} onChange={setCategory} />
          {photosOK ? (
            <Money label="Price" value={price} onChange={setPrice} />
          ) : (
            <p className="tk-form-now">
              It is not on your page yet: an owner or an admin sets its price.
            </p>
          )}
          <KitField label="Sold by the" hint="bag, carton, piece…">
            <input value={unit} onChange={(e) => setUnit(e.target.value)} />
          </KitField>
          <div className="tk-form-row">
            <span>
              <span className="tk-form-row-title">In stock now</span>
              {count === 0 && photosOK && (
                <span className="tk-form-row-sub">
                  At 0, customers see it as sold out
                </span>
              )}
            </span>
            <Stepper label="In stock now" value={count} onChange={setCount} />
          </div>
        </>
      )}
    </FormFrame>
  );
}

/** Goods that came in. */
export function StockInForm({
  item,
  onSaved,
  prefill,
  canEdit = true,
}: {
  item: StockItem;
  onSaved: (line: string | null) => void;
  prefill?: Prefill;
  canEdit?: boolean;
}) {
  const [n, setN] = useState(prefill?.count ?? 1);
  const [note, setNote] = useState("");
  // A product with sizes and colours: goods received by its grid.
  if (hasSizes(item))
    return <GridStockIn item={item} onSaved={onSaved} canEdit={canEdit} />;
  const save: Saver = async () => {
    await postOnce("/v1/stock/movements", key(), {
      item_id: item.id,
      reason: "received",
      change: n,
      note: note.trim() || "Recorded in chat",
    });
    return stockInLine(item.name, n, item.stock, item.unit);
  };
  return (
    <FormFrame
      save={save}
      onSaved={onSaved}
      saveWords="Record stock in"
      ready={n > 0}
      canEdit={canEdit}
    >
      <p className="tk-form-now">
        Now:{" "}
        {item.stock === null ? "no count yet" : quantity(item.stock, item.unit)}
      </p>
      <div className="tk-form-row">
        <span className="tk-form-row-title">Came in</span>
        <Stepper label="Came in" value={n} onChange={setN} />
      </div>
      <KitField label="Note" hint="Who brought it, a delivery note…">
        <input value={note} onChange={(e) => setNote(e.target.value)} />
      </KitField>
    </FormFrame>
  );
}

type SF = { services_table?: string | null; services_columns?: ServiceColumns };

/** A service, new or as it is: its name, how long it takes and its price. */
export function ServiceForm({
  service,
  onSaved,
  prefill,
  canEdit = true,
}: {
  service?: Service;
  onSaved: (line: string | null) => void;
  prefill?: Prefill;
  canEdit?: boolean;
}) {
  const sf = useLoad(() => get<SF>("/v1/storefront"), []);
  const { confirm, node } = useConfirm();
  const [name, setName] = useState(service?.name ?? prefill?.name ?? "");
  const [minutes, setMinutes] = useState(
    service?.duration_minutes ?? prefill?.minutes ?? 30,
  );
  const [price, setPrice] = useState(
    service?.price_kobo != null
      ? nairaText(service.price_kobo)
      : prefill?.priceKobo !== undefined
        ? nairaText(prefill.priceKobo)
        : "",
  );
  if (!sf.data)
    return sf.error ? <ErrorBox error={sf.error} /> : <KitLoading />;
  const table = sf.data.services_table;
  if (!table)
    return (
      <KitEmpty icon="clock" title="Services are not set up yet">
        Open services to choose where your services are kept.
      </KitEmpty>
    );
  const cols = sf.data.services_columns ?? {};
  const save: Saver = async () => {
    const made = serviceRow(cols, name, String(minutes), price);
    if ("error" in made) throw new Error(made.error);
    if (!service) {
      const has = await get<{ items: Service[] }>("/v1/storefront/services");
      const same = has.items.find(
        (x) => x.name.trim().toLowerCase() === name.trim().toLowerCase(),
      );
      if (same)
        throw new Error(
          `${same.name} is in your services already. Open it to change it, or give this one another name.`,
        );
    }
    // Emptied, it has no price now: priced on the day.
    if (service && price.trim() === "" && cols.price)
      made.row[cols.price] = null;
    if (service)
      await patch(
        `/v1/tables/${table}/rows/${encodeURIComponent(service.id)}`,
        { set: made.row },
      );
    else await post(`/v1/tables/${table}/rows`, { row: made.row });
    await post("/v1/storefront/catalogue/refresh");
    const kobo = nairaKobo(price);
    return service
      ? `${name.trim()}: saved`
      : serviceLine(name.trim(), minutes, Number.isNaN(kobo) ? null : kobo);
  };
  const remove = async () => {
    if (
      !service ||
      !(await confirm({
        title: `Remove ${service.name}?`,
        body: "Customers can no longer book it.",
        ok: "Remove",
        danger: true,
      }))
    )
      return;
    await del(`/v1/tables/${table}/rows/${encodeURIComponent(service.id)}`);
    await post("/v1/storefront/catalogue/refresh");
    onSaved(`${service.name}: removed`);
  };
  return (
    <>
      <FormFrame
        save={save}
        onSaved={onSaved}
        saveWords={service ? "Save" : "Add service"}
        ready={name.trim() !== "" && minutes > 0}
        canEdit={canEdit}
      >
        <KitField label="Name">
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Rice milling, per bag"
          />
        </KitField>
        <div className="tk-form-row">
          <span>
            <span className="tk-form-row-title">Takes</span>
            <span className="tk-form-row-sub">Minutes</span>
          </span>
          <Stepper
            label="Minutes it takes"
            value={minutes}
            onChange={setMinutes}
          />
        </div>
        <Money label="Price" value={price} onChange={setPrice} />
        {service && canEdit && (
          <button
            type="button"
            className="tk-btn ghost tk-danger"
            onClick={() => void remove()}
          >
            Remove this service
          </button>
        )}
      </FormFrame>
      {node}
    </>
  );
}

/** A price list's prices. */
export function PriceListForm({
  list,
  onSaved,
  canEdit = true,
}: {
  list: PriceList;
  onSaved: (line: string | null) => void;
  canEdit?: boolean;
}) {
  const [prices, setPrices] = useState(() =>
    list.items.map((it) => nairaText(it.price_kobo)),
  );
  const bad = prices.some((p) => !(nairaKobo(p) > 0));
  const save: Saver = async () => {
    let changed = 0;
    const items = list.items.map((it, i) => {
      const to = nairaKobo(prices[i] ?? "");
      if (to !== it.price_kobo) changed++;
      return {
        item_id: it.item_id,
        price_kobo: to,
        min_quantity: it.min_quantity,
        available: it.available,
        // Lower prices for more stay as they are: set on the list's page.
        breaks: it.breaks ?? [],
        ...ownSizePrices(it),
      };
    });
    if (changed === 0) return null;
    await put(`/v1/price-lists/${list.id}/items`, { items });
    return `${list.name}: saved`;
  };
  if (list.items.length === 0)
    return (
      <KitEmpty icon="tag" title="Nothing on this list yet">
        Open price lists to add items to it.
      </KitEmpty>
    );
  return (
    <FormFrame save={save} onSaved={onSaved} ready={!bad} canEdit={canEdit}>
      {list.items.map((it, i) => (
        <Money
          key={it.item_id}
          label={`${it.name}${it.unit ? `, a ${it.unit}` : ""}`}
          hint={it.hidden ? HIDDEN_WORDS : undefined}
          value={prices[i] ?? ""}
          onChange={(v) =>
            setPrices((cur) => cur.map((p, j) => (j === i ? v : p)))
          }
        />
      ))}
    </FormFrame>
  );
}

const STATUS: Record<string, string> = {
  received: "New",
  changed: "Changed",
  proposed: "Draft",
  accepted: "Accepted",
  awaiting_payment: "Waiting for payment",
  ready: "Ready",
  dispatched: "On the way",
  delivered: "Delivered",
  declined: "Declined",
  cancelled: "Cancelled",
};
/** Where an order is on Placed, Accepted, On the way, Delivered. */
const STEP: Record<string, number> = {
  received: 0,
  changed: 0,
  proposed: 0,
  accepted: 1,
  awaiting_payment: 1,
  ready: 1,
  dispatched: 2,
  delivered: 3,
};

/** Where a delivery is on Offered, Accepted, Picked up, Arrived, Delivered. */
const DELIVERY_STEP: Record<string, number> = {
  received: 0,
  accepted: 1,
  dispatched: 2,
  arrived: 3,
  delivered: 4,
};
const DELIVERY_WORD: Record<string, string> = {
  received: "Offered",
  accepted: "Accepted",
  dispatched: "Picked up",
  arrived: "At the door",
  delivered: "Delivered",
  declined: "Passed",
  cancelled: "Taken back",
};

/** The rider's diary line for a step. */
function deliveryLine(
  step: string,
  reference: string,
  business: string,
): string {
  switch (step) {
    case "accept":
      return `Taking ${reference} for ${business}`;
    case "cant":
      return `Passed on ${reference} for ${business}`;
    case "picked_up":
      return `Picked up ${reference} from ${business}`;
    case "arrived":
      return `At the door with ${reference}`;
    case "cash":
      return `Delivered ${reference} for ${business}, cash received`;
    case "could_not":
      return `${business} is told ${reference} could not be delivered`;
    case "not_home":
      return `${reference}: the customer was told you’re at the door · ${business} told`;
    default:
      return `Delivered ${reference} for ${business}`;
  }
}

/** A delivery for a linked business (docs/spec/chat-riders.md): where to
 * pick up and where it goes, who it is for while we hold it, the fee, and
 * the next step; Delivered with a photo when the business asks for proof. */
export function DeliveryView({
  order,
  onSaved,
  canEdit = true,
}: {
  order: TradeOrder;
  onSaved: (line: string | null) => void;
  canEdit?: boolean;
}) {
  const { confirm, node } = useConfirm();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [photo, setPhoto] = useState<File>();
  const d = order.delivery;
  const step = DELIVERY_STEP[order.status];
  const [couldNot, setCouldNot] = useState(false);
  const c = d?.customer;
  useVoicePlace(deliveryPlace(order.order_reference));
  // What was said on it, and the cash, are on the delivery's own read.
  const full = useLoad(
    () =>
      get<{ order: TradeOrder; said?: SaidLine[] }>(
        `/v1/trade-orders/${encodeURIComponent(order.id)}`,
      )
        .then(withSaid)
        .catch(() => undefined),
    [order.id],
  ).data;
  // The cash still to take at the door: only the delivery's own read has it.
  const cash = full?.delivery?.cash_kobo ?? d?.cash_kobo ?? 0;
  const act = async (
    s: "accept" | "cant" | "picked_up" | "arrived" | "delivered" | "cash" | "could_not" | "not_home",
    reason?: string,
  ) => {
    if (
      s === "cash" &&
      !(await confirm({
        title: `You took ${formatPrice(cash)} in cash?`,
        body: `It marks ${order.order_reference} delivered and paid. You hand the cash to ${order.buyer_name}.`,
        ok: "Cash received",
      }))
    )
      return;
    if (
      s === "not_home" &&
      !(await confirm({
        title: "Customer not home?",
        body: `${c?.name || "The customer"} is sent: “Your rider is at your door and could not reach you”, with your number, and ${order.buyer_name} is told. The delivery stays at the door.`,
        ok: "Tell them",
      }))
    )
      return;
    if (
      s === "cant" &&
      !(await confirm({
        title: `Pass on ${order.order_reference}?`,
        body: "It goes to another rider.",
        ok: "Can't take it",
        danger: true,
      }))
    )
      return;
    setBusy(true);
    try {
      const path = `/v1/trade-orders/${encodeURIComponent(order.id)}/${s}`;
      if ((s === "delivered" || s === "cash") && photo) {
        const form = new FormData();
        form.append("photo", photo);
        await postForm(path, form);
      } else {
        await post(path, reason ? { reason } : undefined);
      }
      onSaved(deliveryLine(s, order.order_reference, order.buyer_name));
    } catch (e) {
      setError(e);
      setBusy(false);
    }
  };
  const next: { step: Parameters<typeof act>[0]; word: string } | undefined =
    order.status === "received"
      ? { step: "accept", word: "Accept" }
      : order.status === "accepted"
        ? { step: "picked_up", word: "Picked up" }
        : order.status === "dispatched"
          ? { step: "arrived", word: "Arrived" }
          : order.status === "arrived"
            ? cash > 0
              ? { step: "cash", word: "Cash received" }
              : { step: "delivered", word: "Delivered" }
            : undefined;
  const needsPhoto =
    !!d?.proof_required && order.status === "arrived" && !photo;
  return (
    <>
      <div className="tk-sheet-list tk-form-body">
        <p className="tk-form-now">
          {order.buyer_name} ·{" "}
          <Pill
            tone={
              order.status === "received"
                ? "warn"
                : order.status === "declined" || order.status === "cancelled"
                  ? "danger"
                  : order.status === "delivered"
                    ? "lime"
                    : "plain"
            }
          >
            {DELIVERY_WORD[order.status] ?? order.status}
          </Pill>
        </p>
        {step !== undefined && (
          <span className="tk-progress">
            <span
              className="tk-progress-bar"
              role="img"
              aria-label={`${DELIVERY_STEPS[step]}: step ${step + 1} of ${DELIVERY_STEPS.length}`}
            >
              {DELIVERY_STEPS.map((w, i) => (
                <span key={w} className={i <= step ? "done" : ""} />
              ))}
            </span>
            <span className="tk-progress-words" aria-hidden="true">
              {DELIVERY_STEPS.map((w, i) => (
                <span key={w} className={i === step ? "now" : ""}>
                  {w}
                </span>
              ))}
            </span>
          </span>
        )}
        <ul className="tk-lines">
          {d?.pickup && (
            <li>
              <span>Pick up</span>
              <b>
                {d.pickup}
                {d.pickup_link && (
                  <>
                    {" "}
                    <a href={d.pickup_link} target="_blank" rel="noreferrer">
                      Map
                    </a>
                  </>
                )}
              </b>
            </li>
          )}
          <li>
            <span>Deliver to</span>
            <b>
              {c?.address
                ? `${c.address}${d?.drop_area ? ` (${d.drop_area})` : ""}`
                : d?.drop_area || "The area is on the order"}
            </b>
          </li>
          {c?.landmark && (
            <li>
              <span>Landmark</span>
              <b>{c.landmark}</b>
            </li>
          )}
          {c?.pin && (
            <li>
              <span>Pin</span>
              <b>
                <a href={c.pin} target="_blank" rel="noreferrer">
                  Open the map
                </a>
              </b>
            </li>
          )}
          {c?.name && (
            <li>
              <span>Customer</span>
              <b>
                {c.name}
                {c.phone && (
                  <>
                    {" · "}
                    <a href={`tel:${c.phone}`}>{c.phone}</a>
                  </>
                )}
              </b>
            </li>
          )}
          {d?.door_payment && (
            <li>
              <span>Payment</span>
              <b>At the door</b>
            </li>
          )}
          <li className="tk-lines-total">
            <span>Your fee</span>
            <b>{formatPrice(order.total_kobo)}</b>
          </li>
        </ul>
        <NotHome o={full ?? order} />
        <RiderSaid
          said={full?.said}
          business={order.buyer_name}
          reference={order.order_reference}
        />
        {d?.proof_required && order.status === "arrived" && (
          <KitField
            label="Photo of the delivery"
            hint="The business asks for one."
          >
            <input
              type="file"
              accept="image/*"
              capture="environment"
              onChange={(e) => setPhoto(e.target.files?.[0])}
            />
          </KitField>
        )}
        {canEdit && (order.status === "dispatched" || order.status === "arrived") && (
          <button
            type="button"
            className="link"
            disabled={busy}
            onClick={() => setCouldNot(true)}
          >
            Could not deliver
          </button>
        )}
        <ErrorBox error={error} />
      </div>
      {canEdit && next && (
        <div className="tk-sheet-foot tk-foot-two">
          {order.status === "received" ? (
            <button
              type="button"
              className="tk-btn ghost"
              disabled={busy}
              onClick={() => void act("cant")}
            >
              Can&apos;t
            </button>
          ) : order.status === "arrived" ? (
            <button
              type="button"
              className="tk-btn ghost"
              disabled={busy}
              onClick={() => void act("not_home")}
            >
              Customer not home
            </button>
          ) : (
            <span />
          )}
          <button
            type="button"
            className="tk-cta"
            disabled={busy || needsPhoto}
            onClick={() => void act(next.step)}
          >
            {next.word}
          </button>
        </div>
      )}
      {couldNot && (
        <CouldNotSheet
          o={order}
          busy={busy}
          onClose={() => setCouldNot(false)}
          onWhy={(why) => {
            setCouldNot(false);
            void act("could_not", why);
          }}
        />
      )}
      {node}
    </>
  );
}

/** An order from a linked business: what it asks for, where it is, Accept or Decline. */
export function OrderView({
  order,
  onSaved,
  canEdit = true,
}: {
  order: TradeOrder;
  onSaved: (line: string | null) => void;
  canEdit?: boolean;
}) {
  if (order.delivery) {
    return <DeliveryView order={order} onSaved={onSaved} canEdit={canEdit} />;
  }
  return <TradeOrderView order={order} onSaved={onSaved} canEdit={canEdit} />;
}

function TradeOrderView({
  order,
  onSaved,
  canEdit = true,
}: {
  order: TradeOrder;
  onSaved: (line: string | null) => void;
  canEdit?: boolean;
}) {
  const { confirm, node } = useConfirm();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const open =
    canEdit && (order.status === "received" || order.status === "changed");
  const step = STEP[order.status];
  const act = async (s: "accept" | "decline") => {
    if (
      s === "decline" &&
      !(await confirm({
        title: `Decline ${order.order_reference}?`,
        ok: "Decline",
        danger: true,
      }))
    )
      return;
    setBusy(true);
    try {
      await post(`/v1/trade-orders/${encodeURIComponent(order.id)}/${s}`);
      onSaved(orderLine(s, order.order_reference, order.buyer_name));
    } catch (e) {
      setError(e);
      setBusy(false);
    }
  };
  return (
    <>
      <div className="tk-sheet-list tk-form-body">
        <p className="tk-form-now">
          {order.buyer_name} ·{" "}
          <Pill
            tone={
              order.status === "received"
                ? "lime"
                : order.status === "declined" || order.status === "cancelled"
                  ? "danger"
                  : "plain"
            }
          >
            {STATUS[order.status] ?? order.status}
          </Pill>
        </p>
        {step !== undefined && (
          <span className="tk-progress">
            <span
              className="tk-progress-bar"
              role="img"
              aria-label={`${ORDER_STEPS[step]}: step ${step + 1} of ${ORDER_STEPS.length}`}
            >
              {ORDER_STEPS.map((w, i) => (
                <span key={w} className={i <= step ? "done" : ""} />
              ))}
            </span>
            <span className="tk-progress-words" aria-hidden="true">
              {ORDER_STEPS.map((w, i) => (
                <span key={w} className={i === step ? "now" : ""}>
                  {w}
                </span>
              ))}
            </span>
          </span>
        )}
        <ul className="tk-lines">
          {order.lines.map((l, i) => (
            <li key={i}>
              <span>
                {l.quantity} × {l.item}
              </span>
              <b>
                {l.price_kobo
                  ? formatPrice(l.quantity * l.price_kobo)
                  : "No price"}
              </b>
            </li>
          ))}
          <li className="tk-lines-total">
            <span>Total</span>
            <b>{formatPrice(order.total_kobo)}</b>
          </li>
        </ul>
        {order.note && (
          <p className="tk-form-now">Their note: “{order.note}”</p>
        )}
        <ErrorBox error={error} />
      </div>
      {open && (
        <div className="tk-sheet-foot tk-foot-two">
          <button
            type="button"
            className="tk-btn ghost"
            disabled={busy}
            onClick={() => void act("decline")}
          >
            Decline
          </button>
          <button
            type="button"
            className="tk-cta"
            disabled={busy}
            onClick={() => void act("accept")}
          >
            Accept
          </button>
        </div>
      )}
      {node}
    </>
  );
}

/** Any data table: its latest rows, a row changed, a row added. */
export function TableTool({
  table,
  onSaved,
  canEdit: may = true,
}: {
  table: Table;
  onSaved: (line: string | null) => void;
  canEdit?: boolean;
}) {
  // A table Taskiem keeps is only read, whoever looks (as on its page).
  const canEdit = may && !isKept(table);
  const [editing, setEditing] = useState<Row | "new">();
  const [values, setValues] = useState<Record<string, string>>({});
  // The shop's products table: its photo column takes photos (the camera,
  // the device, a link), not a web address typed as text (chat categories
  // Part C). It is the storefront's to write, so it is left out of the row.
  const { can } = useAuth();
  const shop = useLoad(
    () => get<Storefront>("/v1/storefront").catch(() => null),
    [],
  );
  const photoCol =
    shop.data?.catalogue_table === table.id
      ? shop.data.catalogue_columns.photo
      : undefined;
  const nameCol =
    shop.data?.catalogue_table === table.id
      ? shop.data.catalogue_columns.name
      : undefined;
  const [picks, setPicks] = useState<PhotoPick[]>([]);
  const [addedRow, setAddedRow] = useState<string>();
  const [failed, setFailed] = useState<{ pick: PhotoPick; why: string }[]>([]);
  const [sending, setSending] = useState<Sending>();
  const title = table.title || table.name;
  if (editing) {
    const row = editing === "new" ? undefined : editing;
    const photosOK = !!photoCol && can("storefront.manage");
    const save: Saver = async () => {
      const set = Object.fromEntries(
        table.columns
          .filter((c) => c.name !== photoCol)
          .filter(
            (c) =>
              (values[c.name] ?? "") !== (row ? cellText(row[c.name]) : ""),
          )
          .map((c) => [c.name, cellValue(c.type, values[c.name] ?? "")]),
      );
      if (row) {
        if (Object.keys(set).length === 0) return null;
        await toolPatch(
          `/v1/tables/${encodeURIComponent(table.id)}/rows/${encodeURIComponent(String(row.id))}`,
          { set },
        );
        return `${title}: a row changed`;
      }
      let id = addedRow;
      if (!id) {
        const out = await toolPost<{ rows?: Row[] }>(
          `/v1/tables/${encodeURIComponent(table.id)}/rows`,
          { row: set },
        );
        id =
          out.rows?.[0]?.id !== undefined ? String(out.rows[0].id) : undefined;
      }
      const todo = addedRow ? failed.map((f) => f.pick) : photosOK ? picks : [];
      if (id && todo.length) {
        setSending({ done: 0, of: todo.length });
        const bad = await sendAll(
          id,
          todo,
          addedRow ? picks.length - failed.length : 0,
          () => setSending((x) => x && { ...x, done: x.done + 1 }),
        ).finally(() => setSending(undefined));
        await post("/v1/storefront/catalogue/refresh").catch(() => undefined);
        if (bad.length) {
          setAddedRow(id);
          setFailed(bad);
          throw new Error(
            `The row is added, but ${bad.length === 1 ? "a photo" : `${bad.length} photos`} did not go. Press Send the photos again, or close: the row stays.`,
          );
        }
      }
      return `${title}: a row added`;
    };
    const missing =
      !row &&
      table.columns.some(
        (c) => c.required && (values[c.name] ?? "").trim() === "",
      );
    return (
      <FormFrame
        save={save}
        onSaved={onSaved}
        saveWords={
          row ? "Save" : addedRow ? "Send the photos again" : "Add the row"
        }
        ready={!missing}
        canEdit={canEdit}
      >
        {table.columns.map((c) =>
          c.name === photoCol ? (
            <div key={c.name} className="tk-field">
              <span className="tk-field-label">{c.title || c.name}</span>
              {!photosOK ? (
                <p className="hint">
                  Photos are added by whoever looks after the shop&apos;s page.
                </p>
              ) : row ? (
                <ProductPhotos
                  row={String(row.id)}
                  name={(nameCol && values[nameCol]) || "this product"}
                  canEdit={canEdit}
                />
              ) : addedRow ? (
                <PhotoFailures
                  failed={failed}
                  onRetry={() => undefined}
                  hideRetry
                />
              ) : (
                <>
                  <SendingLine sending={sending} />
                  <PendingPhotos picks={picks} onChange={setPicks} />
                </>
              )}
            </div>
          ) : (
            <KitField
              key={c.name}
              label={`${c.title || c.name}${c.required ? "" : " (optional)"}`}
            >
              <input
                value={values[c.name] ?? ""}
                onChange={(e) =>
                  setValues({ ...values, [c.name]: e.target.value })
                }
              />
            </KitField>
          ),
        )}
      </FormFrame>
    );
  }
  const open = (r: Row | "new") => {
    setValues(
      r === "new"
        ? {}
        : Object.fromEntries(
            table.columns.map((c) => [c.name, cellText(r[c.name])]),
          ),
    );
    setPicks([]);
    setAddedRow(undefined);
    setFailed([]);
    setEditing(r);
  };
  return (
    <>
      <div className="tk-sheet-list tk-form-body">
        {isKept(table) && <p className="hint">{KEPT_MESSAGE}</p>}
        <TableViewer
          table={table}
          shop={
            shop.data?.catalogue_table === table.id
              ? shop.data.catalogue_columns
              : undefined
          }
          canEdit={canEdit}
          onOpen={open}
        />
      </div>
      {canEdit && (
        <div className="tk-sheet-foot">
          <button type="button" className="tk-cta" onClick={() => open("new")}>
            Add a row
          </button>
        </div>
      )}
    </>
  );
}
