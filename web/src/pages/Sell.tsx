// The counter (docs/spec/counter.md §5, §6): one screen a cashier stays
// on. Items are added by a scan (the camera, or a handheld scanner typing
// the code), a search, or the most sold as buttons; payment is taken four
// ways; then the next buyer, with no list in between. The sale is the
// Stock page's own record (POST /v1/stock/sales, via counter).

import { useCallback, useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { ApiError, get, patch, post, postOnce, put } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { Sheet } from "../kit";
import {
  HOW_WORDS,
  ScanKeys,
  addItem,
  cashChoices,
  changeOf,
  codeForm,
  countWords,
  findByCode,
  itemName,
  repriced,
  saleBody,
  saleSignature,
  saleTotal,
  searchItems,
  sellable,
  setPrice,
  setQuantity,
  stockNote,
  topItems,
  typedKobo,
  withoutCode,
  type Counter,
  type CounterCustomer,
  type CounterHow,
  type CounterItem,
  type SaleRow,
} from "../lib/counter";
import { canScanWithCamera } from "../lib/forms";
import { naira } from "../lib/invoices";
import { phoneLooksRight, receiptWhen } from "../lib/receipt";
import type { Sale } from "../lib/stock";
import { EmptyState, ErrorBox, PageHeader, Skeleton, errorText, useLoad } from "../ui";

/** A sale as the counter's routes answer it: with what was given. */
type Sold = Sale & { tendered_kobo?: number; customer?: string };

type Step =
  | { kind: "pay" }
  | { kind: "cash" | "transfer" | "pos" | "credit" }
  | { kind: "unknown" | "new"; code: string }
  | { kind: "price"; id: string }
  | { kind: "settings" }
  | { kind: "receipt"; sale: Sold };

const newKey = () => `counter-${crypto.randomUUID()}`;

/** A short beep for a read, lower for a code the shop does not know. */
function beep(ok: boolean) {
  try {
    const A =
      window.AudioContext ??
      (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
    const ctx = ((beep as { ctx?: AudioContext }).ctx ??= new A());
    const o = ctx.createOscillator();
    const g = ctx.createGain();
    o.frequency.value = ok ? 1250 : 420;
    g.gain.value = 0.05;
    o.connect(g);
    g.connect(ctx.destination);
    o.start();
    o.stop(ctx.currentTime + (ok ? 0.07 : 0.18));
  } catch {
    // No sound on this device: the row's flash says it.
  }
  navigator.vibrate?.(ok ? 12 : [20, 40, 20]);
}

export function SellPage() {
  const { can } = useAuth();
  const counter = useLoad(() => get<Counter>("/v1/counter"), []);
  const [items, setItems] = useState<CounterItem[]>([]);
  const [rows, setRows] = useState<SaleRow[]>([]);
  const [q, setQ] = useState("");
  const [step, setStep] = useState<Step>();
  const [sold, setSold] = useState<Sold>();
  const [camera, setCamera] = useState(false);
  const [note, setNote] = useState("");
  const [flash, setFlash] = useState<string>();
  const [heard, setHeard] = useState(false);
  // One sale, one key: the same sale tried again is recorded once; a sale
  // changed after a try that did not answer is new, and has its own.
  const keys = useRef(new Map<string, string>());
  const keyOf = useCallback((sig: string) => {
    let k = keys.current.get(sig);
    if (!k) keys.current.set(sig, (k = newKey()));
    return k;
  }, []);
  // Codes put away with Not now: the camera does not ask about them again
  // while they stay in view.
  const putAway = useRef(new Set<string>());
  const search = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (counter.data) setItems(counter.data.items);
  }, [counter.data]);

  const may = counter.data?.may ?? { price: false, credit: false, add_item: false };
  const total = saleTotal(rows);

  const add = useCallback((it: CounterItem) => {
    setSold(undefined);
    setRows((r) => addItem(r, it));
    setQ("");
    setFlash(it.id);
    window.setTimeout(() => setFlash((f) => (f === it.id ? undefined : f)), 700);
  }, []);

  // A scan: the item with that code is added; a code the shop does not
  // know asks which item it is. Nothing is ever guessed.
  const stepRef = useRef(step);
  stepRef.current = step;
  const itemsRef = useRef(items);
  itemsRef.current = items;
  const scan = useCallback(
    (code: string, by: "camera" | "keys" = "keys") => {
      if (stepRef.current) {
        // A question is open: the scan is not taken, and says so.
        if (by === "keys") beep(false);
        return;
      }
      const it = findByCode(itemsRef.current, code);
      if (!it && by === "camera" && putAway.current.has(codeForm(code))) return;
      setNote("");
      beep(!!it);
      if (it) return add(it);
      setSold(undefined);
      setStep({ kind: "unknown", code });
    },
    [add],
  );

  // A handheld scanner types the code and presses Enter, wherever the
  // cursor is: it is a scan, never search text.
  useEffect(() => {
    const keys = new ScanKeys();
    const on = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      const code = keys.press(e.key, e.timeStamp);
      if (code === null) return;
      e.preventDefault();
      setHeard(true);
      // The scanner typed its code into whatever box had the cursor before
      // its Enter said it was a scan: it is taken back out.
      const box = document.activeElement;
      if (box === search.current) setQ((v) => withoutCode(v, code));
      else if (box instanceof HTMLInputElement && box.value.endsWith(code)) {
        const set = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")?.set;
        set?.call(box, withoutCode(box.value, code));
        box.dispatchEvent(new Event("input", { bubbles: true }));
      }
      scan(code);
    };
    window.addEventListener("keydown", on, true);
    return () => window.removeEventListener("keydown", on, true);
  }, [scan]);

  const next = () => {
    setSold(undefined);
    setRows([]);
    keys.current.clear();
    search.current?.focus();
  };

  const done = (sale: Sold, sent: SaleRow[]) => {
    // What was sold comes off the counts shown, until the list is read again.
    setItems((all) =>
      all.map((it) => {
        const r = sent.find((x) => x.id === it.id);
        return r && it.stock !== null
          ? { ...it, stock: Math.max(0, it.stock - r.quantity * (it.uses && it.uses > 1 ? it.uses : 1)) }
          : it;
      }),
    );
    setStep(undefined);
    setRows([]);
    keys.current.clear();
    setSold(sale);
  };

  // A price changed since the list was read: it is read again, the rows
  // follow the new prices, and the cashier sees the new total before
  // taking payment.
  const reprice = async () => {
    const fresh = await get<Counter>("/v1/counter");
    setRows((r) => repriced(r, itemsRef.current, fresh.items));
    setItems(fresh.items);
    setStep(undefined);
    setNote("A price changed since this sale was started. Check the total, then take payment again.");
  };

  if (counter.error) return <ErrorBox error={counter.error} />;
  if (!counter.data) return <Skeleton label="Opening the counter…" />;
  if (!counter.data.keeps_stock)
    return (
      <>
        <PageHeader title="Sell" />
        <EmptyState icon="box" action={<Link to="/storefront/stock">Open Stock</Link>}>
          Your stock is not kept on Taskiem yet. Turn it on from Stock, then sell here.
        </EmptyState>
      </>
    );

  const found = searchItems(items, q);
  const picking = q.trim() !== "";
  const tops = topItems({ items, top: counter.data.top });
  const toggleCamera = () => {
    if (camera) return setCamera(false);
    if (!canScanWithCamera())
      return setNote(
        "This browser cannot read barcodes with its camera. Use a handheld scanner, or the Taskiem app on a phone.",
      );
    setNote("");
    setCamera(true);
  };

  return (
    <div className={`sell${(rows.length > 0 || sold) && !picking ? " sell-has-rows" : ""}`} data-testid="sell">
      <PageHeader
        title="Sell"
        actions={
          can("storefront.manage") ? (
            <button type="button" onClick={() => setStep({ kind: "settings" })}>
              Settings
            </button>
          ) : undefined
        }
      />
      {heard && (
        <p className="sub sell-heard" data-testid="sell-heard">
          Scanner connected
        </p>
      )}
      {camera && <ScanCamera onCode={(c) => scan(c, "camera")} onClose={() => setCamera(false)} onProblem={setNote} />}
      <form
        className="sell-top"
        onSubmit={(e) => {
          // A code typed by hand (a barcode too worn to read), then Enter.
          e.preventDefault();
          const it = findByCode(items, q);
          if (it) add(it);
        }}
      >
        <label className="tk-search sell-search">
          <Icon name="search" />
          <span className="sr-only">Search items</span>
          <input
            ref={search}
            type="search"
            placeholder="Search items"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            data-testid="sell-search"
          />
        </label>
        <button
          type="button"
          className="sell-scan"
          aria-pressed={camera}
          onClick={toggleCamera}
          data-testid="sell-scan"
        >
          <Icon name="camera" /> Scan
        </button>
      </form>
      {note && (
        <p className="sell-note" role="status" data-testid="sell-note">
          {note}
        </p>
      )}
      <div className="sell-panes">
        <section className="sell-pick" aria-label="Items">
          {picking ? (
            found.length === 0 ? (
              <p className="sell-none">No item with that name.</p>
            ) : (
              <ul className="sell-results">
                {found.slice(0, 40).map((it) => (
                  <li key={it.id}>
                    <button type="button" onClick={() => add(it)} data-testid="sell-result">
                      <span>
                        <span className="sell-name">{itemName(it, items)}</span>
                        {it.stock !== null && <span className="sub">{it.stock} left</span>}
                      </span>
                      <span className="sell-money">{naira(it.price_kobo ?? 0)}</span>
                    </button>
                  </li>
                ))}
              </ul>
            )
          ) : tops.length === 0 ? (
            <EmptyState icon="box" action={<Link to="/storefront/stock">Open Stock</Link>}>
              Nothing with a price yet. Give your items a price in Stock to sell them here.
            </EmptyState>
          ) : (
            <>
              <h2 className="sell-label">Most sold</h2>
              <div className="sell-tops">
                {tops.map((it) => (
                  <button type="button" key={it.id} className="sell-tile" onClick={() => add(it)} data-testid="sell-top">
                    <span className="sell-name">{itemName(it, items)}</span>
                    <span className="sub">{naira(it.price_kobo ?? 0)}</span>
                  </button>
                ))}
              </div>
            </>
          )}
        </section>
        <section className="sell-sale" aria-label="The sale so far">
          {sold ? (
            <SoldCard sale={sold} onNext={next} onReceipt={() => setStep({ kind: "receipt", sale: sold })} />
          ) : rows.length === 0 ? (
            <p className="sell-none">Scan or pick an item to start a sale.</p>
          ) : (
            <ul className="sell-rows">
              {rows.map((r) => {
                const it = items.find((x) => x.id === r.id);
                if (!it) return null;
                const name = itemName(it, items);
                const warn = stockNote(it, r.quantity);
                const changed = r.price_kobo !== it.price_kobo;
                return (
                  <li key={r.id} className={flash === r.id ? "flash" : undefined} data-testid="sell-row">
                    <span className="sell-name">{name}</span>
                    <span className="sell-money sell-line">{naira(r.quantity * r.price_kobo)}</span>
                    {warn && (
                      <span className="sell-warn" role="status">
                        {warn}
                      </span>
                    )}
                    <button
                      type="button"
                      className="sell-price"
                      onClick={() => setStep({ kind: "price", id: r.id })}
                    >
                      <span className="sr-only">Price of {name}: </span>
                      {changed && <s>{naira(it.price_kobo ?? 0)}</s>} {naira(r.price_kobo)} each
                    </button>
                    <span className="tk-qty" role="group" aria-label={`How many ${name}`}>
                      <button
                        type="button"
                        aria-label={`One less ${name}`}
                        onClick={() => setRows(setQuantity(rows, r.id, r.quantity - 1))}
                      >
                        −
                      </button>
                      <span>{r.quantity}</span>
                      <button
                        type="button"
                        aria-label={`One more ${name}`}
                        onClick={() => setRows(setQuantity(rows, r.id, r.quantity + 1))}
                      >
                        +
                      </button>
                    </span>
                  </li>
                );
              })}
            </ul>
          )}
        </section>
      </div>
      {!sold && (
        <div className="sell-foot">
          <div className="sell-total">
            <span data-testid="sell-count">{countWords(rows)}</span>
            <b data-testid="sell-total">{naira(total)}</b>
          </div>
          <button
            type="button"
            className="tk-cta"
            disabled={rows.length === 0}
            onClick={() => setStep({ kind: "pay" })}
            data-testid="sell-pay"
          >
            {rows.length === 0 ? "Take payment" : `Take payment ${naira(total)}`}
          </button>
        </div>
      )}
      {step?.kind === "settings" && (
        <SettingsSheet onClose={() => setStep(undefined)} onSaved={counter.reload} />
      )}
      {step?.kind === "receipt" && <ReceiptSheet sale={step.sale} onClose={() => setStep(undefined)} />}
      {step && step.kind !== "settings" && step.kind !== "receipt" && (
        <Steps
          step={step}
          setStep={setStep}
          counter={counter.data}
          items={items}
          setItems={setItems}
          rows={rows}
          setRows={setRows}
          may={may}
          keyOf={keyOf}
          reprice={reprice}
          putAway={(code) => putAway.current.add(codeForm(code))}
          add={add}
          done={done}
          say={setNote}
        />
      )}
    </div>
  );
}

/** The camera, open across scans: each code read is one item, and the
 * same code is not read again for a second and a half, so one pass of the
 * camera is one item. */
function ScanCamera({
  onCode,
  onClose,
  onProblem,
}: {
  onCode: (code: string) => void;
  onClose: () => void;
  onProblem: (words: string) => void;
}) {
  const video = useRef<HTMLVideoElement>(null);
  const cb = useRef({ onCode, onClose, onProblem });
  cb.current = { onCode, onClose, onProblem };
  useEffect(() => {
    let stream: MediaStream | null = null;
    let timer = 0;
    let live = true;
    let last = { code: "", at: 0 };
    type Detector = { detect: (v: HTMLVideoElement) => Promise<{ rawValue: string; format: string }[]> };
    const D = (window as unknown as { BarcodeDetector: new (o?: { formats?: string[] }) => Detector })
      .BarcodeDetector;
    void (async () => {
      try {
        stream = await navigator.mediaDevices.getUserMedia({
          video: { facingMode: "environment" },
          audio: false,
        });
        const v = video.current;
        if (!live || !v) return;
        v.srcObject = stream;
        await v.play();
        // The formats the app reads too, of those this browser has.
        const want = ["ean_13", "ean_8", "upc_a", "upc_e", "code_128"];
        const have = await (D as unknown as { getSupportedFormats: () => Promise<string[]> })
          .getSupportedFormats()
          .catch(() => want);
        const detector = new D({ formats: want.filter((f) => have.includes(f)) });
        const look = async () => {
          if (!live) return;
          try {
            const hit = (await detector.detect(v)).find((c) => want.includes(c.format) && c.rawValue);
            const now = Date.now();
            if (hit && (hit.rawValue !== last.code || now - last.at > 1500)) {
              last = { code: hit.rawValue, at: now };
              cb.current.onCode(hit.rawValue);
            }
          } catch {
            // A frame not ready yet: the next one.
          }
          timer = window.setTimeout(() => void look(), 250);
        };
        void look();
      } catch (e) {
        cb.current.onProblem(
          (e as { name?: string }).name === "NotAllowedError"
            ? "The camera was not allowed. Allow it for this site, or use a handheld scanner."
            : "The camera could not start. Use a handheld scanner, or search for the item.",
        );
        cb.current.onClose();
      }
    })();
    return () => {
      live = false;
      window.clearTimeout(timer);
      stream?.getTracks().forEach((t) => t.stop());
    };
  }, []);
  return (
    <div className="sell-camera" data-testid="sell-camera">
      <video ref={video} playsInline muted aria-label="The camera's view: hold a barcode in front of it" />
      <button type="button" onClick={onClose}>
        Close the camera
      </button>
    </div>
  );
}

/** The counter's one setting, the owner's: whether those who sell but do
 * not manage the shop's invoices may sell on credit. */
function SettingsSheet({ onClose, onSaved }: { onClose: () => void; onSaved: () => void }) {
  const settings = useLoad(() => get<{ settings: { cashier_credit?: boolean } }>("/v1/stock/settings"), []);
  const [on, setOn] = useState<boolean>();
  const [error, setError] = useState<unknown>();
  const credit = on ?? settings.data?.settings.cashier_credit ?? false;
  return (
    <Sheet title="Counter settings" onClose={onClose} testid="sell-settings">
      <div className="sell-step">
        <label className="sell-switch">
          <input
            type="checkbox"
            checked={credit}
            disabled={!settings.data}
            onChange={(e) => {
              const next = e.target.checked;
              setOn(next);
              setError(undefined);
              put("/v1/stock/settings", { cashier_credit: next })
                .then(onSaved)
                .catch((err: unknown) => {
                  setOn(!next);
                  setError(err);
                });
            }}
          />
          <span>
            Cashiers may sell on credit
            <span className="sub">Managers always can. What a customer owes shows on their account.</span>
          </span>
        </label>
        {(!!error || !!settings.error) && (
          <p className="sell-error" role="alert">
            {errorText(error ?? settings.error)}
          </p>
        )}
      </div>
    </Sheet>
  );
}

/** A receipt for a buyer who asks for one: sent to their phone as a text
 * message, or written in WhatsApp on this device, or its link copied, or
 * opened as a PDF. The number is asked only here and kept nowhere else. */
function ReceiptSheet({ sale, onClose }: { sale: Sold; onClose: () => void }) {
  // The sale's receipt link is the one its card in the chat shares.
  const receipt = useLoad(() => get<{ receipt_url: string }>(`/v1/stock/sales/${sale.id}`), [sale.id]);
  const [phone, setPhone] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [said, setSaid] = useState("");
  const ok = phoneLooksRight(phone);
  const send = async (how: "sms" | "whatsapp") => {
    setBusy(true);
    setError(undefined);
    setSaid("");
    // WhatsApp opens in a tab of its own: asked for now, while the tap
    // still counts, and pointed at the chat once the number is checked.
    const tab = how === "whatsapp" ? window.open("", "_blank") : null;
    try {
      const r = await post<{ to: string; open?: string }>(`/v1/stock/sales/${sale.id}/receipt/send`, { phone: phone.trim(), how });
      if (how === "whatsapp" && r.open) {
        if (tab) tab.location.href = r.open;
        else window.location.href = r.open;
        setSaid("WhatsApp is open with the receipt written. Press send there.");
      } else setSaid(`Sent to ${r.to} as a text message.`);
    } catch (e) {
      tab?.close();
      setError(e);
    }
    setBusy(false);
  };
  const link = receipt.data?.receipt_url ?? "";
  return (
    <Sheet title="Send a receipt" onClose={onClose} testid="sell-receipt-sheet">
      <div className="sell-step">
        <p className="sub">
          {naira(sale.amount_kobo)} · {sale.reference}
        </p>
        <label className="sell-field">
          <span>The buyer's phone number</span>
          <input
            value={phone}
            onChange={(e) => setPhone(e.target.value)}
            inputMode="tel"
            autoComplete="off"
            placeholder="0803 123 4567"
            autoFocus
            data-testid="sell-receipt-phone"
          />
        </label>
        <button type="button" className="tk-cta" disabled={busy || !ok} onClick={() => void send("whatsapp")} data-testid="sell-receipt-whatsapp">
          Send on WhatsApp
        </button>
        <button type="button" className="sell-link" disabled={busy || !ok} onClick={() => void send("sms")} data-testid="sell-receipt-text">
          Send as a text message
        </button>
        {said && (
          <p className="sell-note" role="status" data-testid="sell-receipt-said">
            {said}
          </p>
        )}
        {!!error && (
          <p className="sell-error" role="alert">
            {errorText(error)}
          </p>
        )}
        <p className="sub">Or, with no number:</p>
        <div className="sell-chips">
          {link && (
            <button
              type="button"
              onClick={() =>
                void navigator.clipboard
                  .writeText(link)
                  .then(() => setSaid("The receipt's link is copied."))
                  .catch(() => setSaid(link))
              }
              data-testid="sell-receipt-copy"
            >
              Copy its link
            </button>
          )}
          {link && (
            <a className="sell-chip" href={`${link}/pdf`} target="_blank" rel="noreferrer">
              Open it as a PDF
            </a>
          )}
        </div>
      </div>
    </Sheet>
  );
}

/** Sold: what was taken and how, the change, and the next buyer. */
function SoldCard({ sale, onNext, onReceipt }: { sale: Sold; onNext: () => void; onReceipt: () => void }) {
  const facts: [string, string][] = [["Paid by", HOW_WORDS[sale.paid_how]]];
  if (sale.tendered_kobo !== undefined)
    facts.push(["Given", naira(sale.tendered_kobo)], ["Change", naira(sale.tendered_kobo - sale.amount_kobo)]);
  if (sale.status === "waiting") facts.push(["Money", "Waiting for it to come in"]);
  if (sale.status === "matched") facts.push(["Money", "It has come in"]);
  if (sale.customer) facts.push(["Customer", sale.customer]);
  return (
    <div className="sell-sold" data-testid="sell-sold">
      <span className="sell-tick" aria-hidden="true">
        <Icon name="check" />
      </span>
      <h2>Sold</h2>
      <p className="sell-amount">{naira(sale.amount_kobo)}</p>
      {!!sale.short?.length && (
        <p className="sell-note" role="status">
          More {sale.short.join(", ")} sold than the stock showed. The sale is recorded.
        </p>
      )}
      <dl>
        {facts.map(([k, v]) => (
          <div key={k}>
            <dt>{k}</dt>
            <dd>{v}</dd>
          </div>
        ))}
        {sale.lines.map((l, i) => (
          <div key={i}>
            <dt>
              {l.quantity} × {l.item}
            </dt>
            <dd>{naira(l.line_kobo)}</dd>
          </div>
        ))}
      </dl>
      <p className="sub">
        {sale.reference} · {receiptWhen(sale.sold_at)}
      </p>
      <button type="button" className="tk-cta" onClick={onNext} autoFocus data-testid="sell-next">
        Next sale
      </button>
      <button type="button" className="sell-link" onClick={onReceipt} data-testid="sell-receipt">
        Send a receipt
      </button>
    </div>
  );
}

/** The questions the counter asks in a sheet: how it is paid, which item a
 * new barcode is, a new item, a row's price. */
function Steps({
  step,
  setStep,
  counter,
  items,
  setItems,
  rows,
  setRows,
  may,
  keyOf,
  reprice,
  putAway,
  add,
  done,
  say,
}: {
  step: Exclude<Step, { kind: "settings" } | { kind: "receipt" }>;
  setStep: (s: Step | undefined) => void;
  counter: Counter;
  items: CounterItem[];
  setItems: (f: (all: CounterItem[]) => CounterItem[]) => void;
  rows: SaleRow[];
  setRows: (r: SaleRow[]) => void;
  may: Counter["may"];
  keyOf: (signature: string) => string;
  reprice: () => Promise<void>;
  putAway: (code: string) => void;
  add: (it: CounterItem) => void;
  done: (s: Sold, sent: SaleRow[]) => void;
  say: (words: string) => void;
}) {
  const total = saleTotal(rows);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();
  const [given, setGiven] = useState("");
  const [name, setName] = useState("");
  const [phone, setPhone] = useState("");
  const [price, setPriceText] = useState("");
  const [who, setWho] = useState("");
  const [customers, setCustomers] = useState<CounterCustomer[]>([]);
  // While a sale is being sent the sheet stays: nothing is added to a
  // sale that is on its way.
  const busyRef = useRef(false);
  busyRef.current = busy;
  const close = () => {
    if (!busyRef.current) setStep(undefined);
  };
  // The sheet's own work is done: it goes, busy or not.
  const shut = () => setStep(undefined);
  const go = (s: Step) => {
    setError(undefined);
    setStep(s);
  };

  useEffect(() => {
    if (step.kind === "price") {
      const r = rows.find((x) => x.id === step.id);
      setPriceText(r ? String(r.price_kobo / 100) : "");
    }
    // Only when the step changes: typing must not reset it.
  }, [step.kind]);

  // On credit: the customers a name finds, as it is typed.
  useEffect(() => {
    if (step.kind !== "credit" || !may.credit || who.trim().length < 2) return setCustomers([]);
    let live = true;
    const t = window.setTimeout(() => {
      get<{ customers: CounterCustomer[] }>(`/v1/counter/customers?q=${encodeURIComponent(who.trim())}`)
        .then((r) => live && setCustomers(r.customers))
        .catch(() => live && setCustomers([]));
    }, 250);
    return () => {
      live = false;
      window.clearTimeout(t);
    };
  }, [step.kind, who, may.credit]);

  const record = async (how: CounterHow, more: Parameters<typeof saleBody>[3] = {}, customer?: string) => {
    setBusy(true);
    setError(undefined);
    const sent = rows;
    const sig = saleSignature(sent, how, more.customer);
    try {
      const r = await postOnce<{ sale: Sold }>("/v1/stock/sales", keyOf(sig), saleBody(sent, items, how, more));
      done({ ...r.sale, customer }, sent);
    } catch (e) {
      if (e instanceof ApiError && e.status === 409 && e.body.code === "prices_changed") {
        try {
          await reprice();
          return;
        } catch {
          // The list could not be read again: the refusal is shown as it came.
        }
      }
      // No answer at all: the sale stays on screen under its own key, so
      // recording it again when the connection is back makes it once.
      setError(
        !(e instanceof ApiError && e.status === 0)
          ? e
          : new Error(
              "No connection, so this sale is not recorded yet. It is kept here: record it again when you are back online. The phone app keeps selling with no connection.",
            ),
      );
      setBusy(false);
    }
  };

  const teach = async (it: CounterItem, code: string) => {
    setBusy(true);
    setError(undefined);
    try {
      await patch(`/v1/stock/items/${encodeURIComponent(it.id)}`, { code });
      const taught = { ...it, code };
      setItems((all) =>
        all.map((x) =>
          x.id === it.id || (it.stock_item_id && x.stock_item_id === it.stock_item_id) ? { ...x, code } : x,
        ),
      );
      shut();
      add(taught);
      say("Barcode saved. Next time it sells with no question.");
    } catch (e) {
      setError(e);
      setBusy(false);
    }
  };

  const addNew = async (code: string) => {
    const kobo = typedKobo(price);
    if (!name.trim()) return setError(new Error("Give the item a name."));
    if (Number.isNaN(kobo) || kobo <= 0) return setError(new Error("The price is an amount, like 1500."));
    setBusy(true);
    setError(undefined);
    try {
      const made = await postOnce<{ item: CounterItem }>(
        "/v1/stock/items",
        `counter-item-${crypto.randomUUID()}`,
        { name: name.trim(), quantity: 0, price_kobo: kobo },
      );
      await patch(`/v1/stock/items/${encodeURIComponent(made.item.id)}`, { code });
      const it = { ...made.item, code, price_kobo: kobo };
      setItems((all) => [...all.filter((x) => x.id !== it.id), it]);
      shut();
      add(it);
      say("Item added with its barcode.");
    } catch (e) {
      setError(
        e instanceof ApiError && e.body.code === "item_exists"
          ? new Error("An item with that name is there already. Pick it from the list to give it this barcode.")
          : e,
      );
      setBusy(false);
    }
  };

  const problem = !!error && (
    <p className="sell-error" role="alert">
      {errorText(error)}
    </p>
  );
  const another = (
    <button type="button" className="sell-link" onClick={() => go({ kind: "pay" })}>
      Another way to pay
    </button>
  );

  if (step.kind === "unknown") {
    const open = sellable(items).filter((it) => !it.code);
    return (
      <Sheet title="This barcode is new. Which item is it?" onClose={close} testid="sell-unknown">
        <div className="sell-step">
          <p className="sub">{step.code}</p>
          {open.length === 0 ? (
            <p className="sub">Every item has a barcode already.</p>
          ) : (
            <ul className="sell-results">
              {open.map((it) => (
                <li key={it.id}>
                  <button type="button" disabled={busy} onClick={() => void teach(it, step.code)} data-testid="sell-teach">
                    <span className="sell-name">{itemName(it, items)}</span>
                    <span className="sell-money">{naira(it.price_kobo ?? 0)}</span>
                  </button>
                </li>
              ))}
            </ul>
          )}
          {problem}
          <button type="button" className="sell-link" onClick={() => go({ kind: "new", code: step.code })}>
            Add it as a new item
          </button>
          <button
            type="button"
            className="sell-link"
            onClick={() => {
              putAway(step.code);
              close();
            }}
          >
            Not now
          </button>
        </div>
      </Sheet>
    );
  }

  if (step.kind === "new")
    return may.add_item ? (
      <Sheet title="New item" onClose={close} onBack={() => go({ kind: "unknown", code: step.code })} testid="sell-new">
        <form
          className="sell-step"
          onSubmit={(e) => {
            e.preventDefault();
            void addNew(step.code);
          }}
        >
          <p className="sub">Barcode {step.code}</p>
          <label className="sell-field">
            <span>Name</span>
            <input value={name} onChange={(e) => setName(e.target.value)} maxLength={120} autoFocus />
          </label>
          <label className="sell-field">
            <span>Price</span>
            <input value={price} onChange={(e) => setPriceText(e.target.value)} inputMode="decimal" placeholder="1500" />
          </label>
          {problem}
          <button type="submit" className="tk-cta" disabled={busy}>
            {busy ? "Adding…" : "Add and sell"}
          </button>
        </form>
      </Sheet>
    ) : (
      <Sheet title="Ask a manager to add this item" onClose={close} testid="sell-new">
        <div className="sell-step">
          <p>Only a manager can add an item. You can sell it by name for now: search for it, or use its button.</p>
          <button type="button" className="tk-cta" onClick={close}>
            OK
          </button>
        </div>
      </Sheet>
    );

  if (step.kind === "price") {
    const it = items.find((x) => x.id === step.id);
    if (!it) return null;
    const listed = naira(it.price_kobo ?? 0);
    return may.price ? (
      <Sheet title={`Price of ${itemName(it, items)}`} onClose={close} testid="sell-price">
        <form
          className="sell-step"
          onSubmit={(e) => {
            e.preventDefault();
            const kobo = typedKobo(price);
            if (Number.isNaN(kobo) || kobo <= 0) return setError(new Error("The price is an amount, like 1500."));
            setRows(setPrice(rows, it.id, kobo));
            close();
          }}
        >
          <p className="sub">Listed price {listed}. The change is kept with the sale.</p>
          <label className="sell-field">
            <span>Price for one</span>
            <input value={price} onChange={(e) => setPriceText(e.target.value)} inputMode="decimal" autoFocus />
          </label>
          {problem}
          <button type="submit" className="tk-cta">
            Save price
          </button>
        </form>
      </Sheet>
    ) : (
      <Sheet title="Only a manager can change a price" onClose={close} testid="sell-price">
        <div className="sell-step">
          <p>
            {itemName(it, items)} sells at {listed}.
          </p>
          <button type="button" className="tk-cta" onClick={close}>
            OK
          </button>
        </div>
      </Sheet>
    );
  }

  if (step.kind === "pay")
    return (
      <Sheet title="Take payment" onClose={close} testid="sell-pay-sheet">
        <div className="sell-step">
          <p className="sub">To pay</p>
          <p className="sell-amount">{naira(total)}</p>
          <ul className="sell-results">
            {(
              [
                ["cash", "Cash", "Shows the change"],
                ["transfer", "Transfer", counter.account ? "Read out the shop's account" : "Matched when the money comes in"],
                ["pos", "Terminal", "The buyer pays by card"],
                ["credit", "On credit", "Goes on a customer's account"],
              ] as const
            ).map(([kind, title, sub]) => (
              <li key={kind}>
                <button type="button" onClick={() => go({ kind })} data-testid={`sell-how-${kind}`}>
                  <span>
                    <span className="sell-name">{title}</span>
                    <span className="sub">{sub}</span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </div>
      </Sheet>
    );

  const back = () => go({ kind: "pay" });
  if (step.kind === "cash") {
    const change = changeOf(total, given);
    return (
      <Sheet title="Cash" onClose={close} onBack={back} testid="sell-cash">
        <form
          className="sell-step"
          onSubmit={(e) => {
            e.preventDefault();
            if (change.kind === "short" || change.kind === "bad") return;
            void record("cash", change.kind === "change" ? { tenderedKobo: total + change.kobo } : {});
          }}
        >
          <p className="sub">To pay {naira(total)}. What did the buyer give?</p>
          <label className="sell-field">
            <span>Amount given (you can leave this empty)</span>
            <input
              value={given}
              onChange={(e) => setGiven(e.target.value)}
              inputMode="decimal"
              autoFocus
              data-testid="sell-given"
            />
          </label>
          <div className="sell-chips">
            {cashChoices(total).map((k) => (
              <button type="button" key={k} onClick={() => setGiven(String(k / 100))}>
                {naira(k)}
              </button>
            ))}
          </div>
          {change.kind === "change" && (
            <p className="sell-change" data-testid="sell-change">
              <span>Change</span>
              <b>{naira(change.kobo)}</b>
            </p>
          )}
          {change.kind === "short" && (
            <p className="sell-change short" role="status">
              <span>Short by</span>
              <b>{naira(change.kobo)}</b>
            </p>
          )}
          {change.kind === "bad" && <p className="sell-error">The amount given is an amount, like 2000.</p>}
          {problem}
          <button
            type="submit"
            className="tk-cta"
            disabled={busy || change.kind === "short" || change.kind === "bad"}
            data-testid="sell-record"
          >
            {busy ? "Recording…" : "Record sale"}
          </button>
          {another}
        </form>
      </Sheet>
    );
  }

  if (step.kind === "transfer" || step.kind === "pos") {
    const transfer = step.kind === "transfer";
    return (
      <Sheet title={transfer ? "Transfer" : "Terminal"} onClose={close} onBack={back} testid={`sell-${step.kind}`}>
        <div className="sell-step">
          {transfer ? (
            counter.account ? (
              <>
                <p className="sub">Read this out to the buyer. The sale is matched to the money when it comes in.</p>
                <p className="sell-account">
                  <span>{counter.account.name}</span>
                  <b>{counter.account.number}</b>
                  <span>{counter.account.bank}</span>
                </p>
              </>
            ) : (
              <p className="sub">The buyer sends the money to the shop's account. The sale is matched to it when it comes in.</p>
            )
          ) : (
            <p className="sub">Take this amount on the shop's terminal, then record the sale.</p>
          )}
          <p className="sell-amount">{naira(total)}</p>
          {problem}
          <button type="button" className="tk-cta" disabled={busy} onClick={() => void record(step.kind)} data-testid="sell-record">
            {busy ? "Recording…" : "Record sale"}
          </button>
          {another}
        </div>
      </Sheet>
    );
  }

  // On credit.
  if (!may.credit)
    return (
      <Sheet title="Only a manager can sell on credit here" onClose={close} onBack={back} testid="sell-credit">
        <div className="sell-step">
          <p>The owner can let cashiers sell on credit in the shop's stock settings.</p>
          <button type="button" className="tk-cta" onClick={back}>
            Another way to pay
          </button>
        </div>
      </Sheet>
    );
  const recordNew = () => {
    if (!who.trim()) return setError(new Error("Give the customer's name."));
    void record(
      "credit",
      { customer: phone.trim() ? { name: who.trim(), phone: phone.trim() } : { name: who.trim() } },
      who.trim(),
    );
  };
  return (
    <Sheet title="On credit: who is buying?" onClose={close} onBack={back} testid="sell-credit">
      <form
        className="sell-step"
        onSubmit={(e) => {
          // Enter with customers listed under the name picks nobody and
          // makes nobody: the cashier taps one, or the button for someone new.
          e.preventDefault();
          if (customers.length === 0) recordNew();
        }}
      >
        <p className="sub">{naira(total)} goes on their account.</p>
        <label className="sell-field">
          <span>Customer's name</span>
          <input value={who} onChange={(e) => setWho(e.target.value)} maxLength={120} autoFocus data-testid="sell-who" />
        </label>
        {customers.length > 0 && (
          <ul className="sell-results">
            {customers.map((c) => (
              <li key={c.key}>
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => void record("credit", { customer: { key: c.key } }, c.name)}
                  data-testid="sell-customer"
                >
                  <span>
                    <span className="sell-name">{c.name}</span>
                    <span className="sub">
                      {c.owes_kobo > 0 ? `Owes ${naira(c.owes_kobo)}` : "Owes nothing"}
                      {c.phone ? ` · ${c.phone}` : ""}
                    </span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
        <label className="sell-field">
          <span>Phone number, for someone new (you can leave this empty)</span>
          <input value={phone} onChange={(e) => setPhone(e.target.value)} inputMode="tel" />
        </label>
        {problem}
        <button type="button" className="tk-cta" disabled={busy} onClick={recordNew}>
          {busy ? "Recording…" : "Record for someone new"}
        </button>
        {another}
      </form>
    </Sheet>
  );
}
