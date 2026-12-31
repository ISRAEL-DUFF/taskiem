// Buying airtime, data, electricity and TV (docs/spec/bills-airtime.md
// §2, §3, §6, and "As built: the familiar flows (web)"): from "Airtime,
// data and bills" (the Pay sheet, the Wallet, You's wallet), the kind, then
// each kind's own familiar flow, as Nigerian bank and fintech apps have it:
//
// - airtime: the phone number first (typed, "My number" or Saved), the
//   network its first digits show (changeable), then how much, from quick
//   amounts or typed;
// - data: the same number and network, then the plans by how long they
//   last (daily, weekly, monthly, other);
// - electricity: the company, prepaid or postpaid, the meter (typed or
//   Saved), its name and address checked, then how much;
// - TV: the provider, the smartcard (typed or Saved), its name and
//   bouquet checked, then "Renew <bouquet>" first and the others.
//
// Then the purchase prepared (POST /v1/bills/purchases), shown with the
// name the biller found large, and confirmed as any payment is
// (usePayConfirm). Once paid, a prepaid meter's token is shown large, in
// groups, with Copy.

import { useEffect, useId, useState, type ReactNode } from "react";
import { get, post } from "../api";
import { useAuth } from "../auth";
import { Icon } from "../icons";
import { KitField, Sheet } from "../kit";
import { ErrorBox } from "../ui";
import { naira } from "../lib/invoices";
import { payAmountKobo, type Payment } from "../lib/payments";
import {
  BILL_KINDS,
  NO_BILLS,
  billAmountProblem,
  billBody,
  billDigits,
  billKindTitle,
  billerForNumber,
  billerNamed,
  billerQuestion,
  billsNotAvailable,
  currentProductOf,
  customerProblem,
  customerLabel,
  customerWords,
  groupPlans,
  nameLabel,
  networkKey,
  noProvider,
  ownNumber,
  planDays,
  planGroup,
  planSize,
  productQuestion,
  quickAmounts,
  savedNumber,
  whichOf,
  type BillBiller,
  type BillCategory,
  type BillCheckAnswer,
  type BillProduct,
  type MeterType,
  type PlanGroup,
} from "../lib/billbuy";
import type { SavedList, SavedThing } from "../lib/saved";
import { whichChoices, whichTitle, type PayChoice } from "../lib/smartPay";
import { youMoneyOn } from "../lib/youMoney";
import { PayBalanceLine, Sent, payWords, usePayConfirm } from "./PaySheet";
import { BillCheck } from "./BillCard";
import { NetworkMark } from "./NetworkMark";
import { WhichAccountList } from "./SmartPay";


/** Choices as round buttons, one pressed: networks, plans, meter types,
 * saved things. */
function Choices<T>({
  label,
  items,
  chosen,
  keyOf,
  words,
  onPick,
  testid,
  error,
  hint,
}: {
  label: string;
  items: T[];
  chosen: (t: T) => boolean;
  keyOf: (t: T) => string;
  words: (t: T) => ReactNode;
  onPick: (t: T) => void;
  testid: string;
  error?: string;
  hint?: string;
}) {
  const id = useId();
  return (
    <div className="tk-field" data-testid={testid}>
      <span className="tk-field-label" id={id}>
        {label}
      </span>
      <span className="tk-chips tk-form-chips" role="group" aria-labelledby={id}>
        {items.map((t) => (
          <button key={keyOf(t)} type="button" aria-pressed={chosen(t)} onClick={() => onPick(t)}>
            {words(t)}
          </button>
        ))}
      </span>
      {error && (
        <span className="tk-field-error" role="alert">
          {error}
        </span>
      )}
      {hint && <span className="tk-field-hint">{hint}</span>}
    </div>
  );
}

/** The saved things a purchase of this kind can be for: an account with a
 * provider of its type, a person's phone for airtime and data, a Smarto
 * with such a part. */
export function savedFor(c: BillCategory, list: SavedThing[]): SavedThing[] {
  const type = c === "airtime" || c === "data" ? "phone" : c;
  return list.filter((x) => {
    if (x.kind === "provider_account") return x.details?.type === type;
    if (x.kind === "person") return type === "phone" && !!x.details?.phone;
    if (x.kind === "smart") return (x.parts ?? []).some((p) => p.kind === "provider_account" || (type === "phone" && p.kind === "person"));
    return false;
  });
}

type Step = { at: "kinds" } | { at: "form"; category: BillCategory };

/**
 * The sheet: the four kinds, then one kind's form, the purchase to
 * confirm, and where it went.
 */
export function BillSheet({ rect, onClose, onPaid }: { rect?: DOMRect | null; onClose: () => void; onPaid?: (x: Payment) => void }) {
  const [step, setStep] = useState<Step>({ at: "kinds" });
  if (step.at === "kinds")
    return (
      <Sheet title="Airtime, data and bills" from={rect} onClose={onClose} testid="bill-sheet">
        <div className="tk-form-body">
          <ul className="bill-kinds" aria-label="What to buy">
            {BILL_KINDS.map((k) => (
              <li key={k.category}>
                <button type="button" className="tk-row bill-kind" onClick={() => setStep({ at: "form", category: k.category })} data-testid={`bill-kind-${k.category}`}>
                  <span className="tk-row-tile" aria-hidden="true">
                    <Icon name={k.icon} />
                  </span>
                  <span className="tk-row-words">
                    <span className="tk-row-name">{k.title}</span>
                    <span className="tk-row-sub">{k.line}</span>
                  </span>
                  <Icon name="chevron" className="go" />
                </button>
              </li>
            ))}
          </ul>
        </div>
      </Sheet>
    );
  return <BillForm key={step.category} category={step.category} rect={rect} onClose={onClose} onBack={() => setStep({ at: "kinds" })} onPaid={onPaid} />;
}


/** The networks as marks, one pressed; "From the number" under them when
 * the number chose it. */
function NetworkPicker({
  billers,
  chosen,
  fromNumber,
  onPick,
  error,
}: {
  billers: BillBiller[];
  chosen?: BillBiller;
  fromNumber: boolean;
  onPick: (b: BillBiller) => void;
  error?: string;
}) {
  const id = useId();
  return (
    <div className="tk-field" data-testid="bill-billers">
      <span className="tk-field-label" id={id}>
        Which network?
      </span>
      <span className="bill-nets" role="group" aria-labelledby={id}>
        {billers.map((b) => (
          <button key={b.id} type="button" className="bill-net" aria-pressed={b.id === chosen?.id} onClick={() => onPick(b)}>
            <NetworkMark network={networkKey(b)} label={b.short_name || b.name} />
            <span className="bill-net-name">{b.short_name || b.name}</span>
          </button>
        ))}
      </span>
      {error && (
        <span className="tk-field-error" role="alert">
          {error}
        </span>
      )}
      {chosen && fromNumber && !error && (
        <span className="tk-field-hint" data-testid="bill-network-from-number">
          From the number
        </span>
      )}
    </div>
  );
}

/** The number's quick picks: the person's own phone and what they saved. */
function NumberPicks({ own, saved, payee, number, onOwn, onSaved }: { own: string; saved: SavedThing[]; payee: string; number: string; onOwn: () => void; onSaved: (s: SavedThing) => void }) {
  if (!own && saved.length === 0) return null;
  return (
    <span className="tk-chips tk-form-chips bill-picks" role="group" aria-label="Saved" data-testid="bill-saved">
      {own && (
        <button type="button" aria-pressed={!payee && billDigits(number) === own} onClick={onOwn} data-testid="bill-my-number">
          My number
        </button>
      )}
      {saved.map((s) => (
        <button key={s.id} type="button" aria-pressed={s.name === payee} onClick={() => onSaved(s)}>
          <span className="sr-only">Saved: </span>
          {s.title || `@${s.name}`}
        </button>
      ))}
    </span>
  );
}

/** How much: the box, and the quick amounts the biller sells. */
function AmountPicker({ category, biller, amount, setAmount, error }: { category: BillCategory; biller?: BillBiller; amount: string; setAmount: (s: string) => void; error?: string }) {
  const quick = quickAmounts(category, biller);
  const typed = payAmountKobo(amount);
  return (
    <>
      <KitField label="How much?" hint={biller && biller.min_amount_kobo > 0 && biller.max_amount_kobo > 0 ? `From ${naira(biller.min_amount_kobo)} to ${naira(biller.max_amount_kobo)}.` : undefined} error={error}>
        <span className="tk-money">
          <span aria-hidden="true">₦</span>
          <input inputMode="decimal" value={amount} autoComplete="off" aria-label="How much, in naira" onChange={(e) => setAmount(e.target.value)} data-testid="bill-amount" />
        </span>
      </KitField>
      {quick.length > 0 && (
        <span className="bill-amounts" role="group" aria-label="Quick amounts" data-testid="bill-quick-amounts">
          {quick.map((k) => (
            <button key={k} type="button" aria-pressed={typed === k} onClick={() => setAmount(String(k / 100))}>
              {naira(k)}
            </button>
          ))}
        </span>
      )}
    </>
  );
}

/** A data plan as a card: its size, how long it lasts, its price. */
function PlanCard({ p, chosen, onPick }: { p: BillProduct; chosen: boolean; onPick: () => void }) {
  const days = planDays(p);
  return (
    <li>
      <button type="button" className="bill-plan" aria-pressed={chosen} onClick={onPick} data-testid="bill-plan">
        <span className="bill-plan-size">{planSize(p.name)}</span>
        {days && <span className="bill-plan-days">{days}</span>}
        <span className="bill-plan-price">{naira(p.amount_kobo)}</span>
      </button>
    </li>
  );
}

/** Data plans in tabs by how long they last, each plan a card. */
function PlanPicker({ products, product, onPick, error }: { products: BillProduct[]; product?: BillProduct; onPick: (p: BillProduct) => void; error?: string }) {
  const groups = groupPlans(products);
  const [open, setOpen] = useState<PlanGroup>();
  const at = open ?? (product ? planGroup(product.validity_days) : groups[0]?.key);
  const shown = groups.find((g) => g.key === at) ?? groups[0];
  const id = useId();
  return (
    <div className="tk-field" data-testid="bill-products">
      <span className="tk-field-label" id={id}>
        Which plan?
      </span>
      {groups.length > 1 && (
        <span className="tk-chips tk-form-chips" role="group" aria-label="How long it lasts" data-testid="bill-plan-groups">
          {groups.map((g) => (
            <button key={g.key} type="button" aria-pressed={g.key === shown?.key} onClick={() => setOpen(g.key)}>
              {g.title}
            </button>
          ))}
        </span>
      )}
      <ul className="bill-plans" aria-labelledby={id}>
        {shown?.plans.map((p) => <PlanCard key={p.code} p={p} chosen={p.code === product?.code} onPick={() => onPick(p)} />)}
      </ul>
      {error && (
        <span className="tk-field-error" role="alert">
          {error}
        </span>
      )}
    </div>
  );
}

/** A TV provider's bouquets: the one the smartcard is on, to renew, first. */
function BouquetPicker({ products, current, product, onPick, error }: { products: BillProduct[]; current?: BillProduct; product?: BillProduct; onPick: (p: BillProduct) => void; error?: string }) {
  const id = useId();
  const others = products.filter((p) => p.code !== current?.code);
  return (
    <div className="tk-field" data-testid="bill-products">
      <span className="tk-field-label" id={id}>
        Which bouquet?
      </span>
      {current && (
        <button type="button" className="bill-renew" aria-pressed={product?.code === current.code} onClick={() => onPick(current)} data-testid="bill-renew">
          <span className="bill-renew-words">
            Renew {current.name} · {naira(current.amount_kobo)}
          </span>
          <span className="bill-renew-sub">What the smartcard is on now</span>
        </button>
      )}
      {current && others.length > 0 && <span className="bill-others">Or another bouquet</span>}
      <ul className="bill-bouquets" aria-labelledby={id}>
        {others.map((p) => (
          <li key={p.code}>
            <button type="button" className="bill-bouquet" aria-pressed={p.code === product?.code} onClick={() => onPick(p)}>
              <span className="bill-bouquet-name">{p.name}</span>
              <span className="bill-plan-price">{naira(p.amount_kobo)}</span>
            </button>
          </li>
        ))}
      </ul>
      {error && (
        <span className="tk-field-error" role="alert">
          {error}
        </span>
      )}
    </div>
  );
}

function BillForm({
  category,
  rect,
  onClose,
  onBack,
  onPaid,
}: {
  category: BillCategory;
  rect?: DOMRect | null;
  onClose: () => void;
  onBack: () => void;
  onPaid?: (x: Payment) => void;
}) {
  const title = billKindTitle(category);
  const phoneKind = category === "airtime" || category === "data";
  const { me } = useAuth();
  const own = phoneKind ? ownNumber(me?.user?.phone) : "";
  const [billers, setBillers] = useState<BillBiller[]>();
  const [loadError, setLoadError] = useState<unknown>();
  // The biller tapped (or a saved account's); for a phone, the number's
  // own network stands when none is.
  const [picked, setPicked] = useState<BillBiller>();
  const [products, setProducts] = useState<BillProduct[]>();
  const [product, setProduct] = useState<BillProduct>();
  const [meterType, setMeterType] = useState<MeterType>();
  const [saved, setSaved] = useState<SavedThing[]>([]);
  const [payee, setPayee] = useState("");
  const [number, setNumber] = useState("");
  const [amount, setAmount] = useState("");
  const [found, setFound] = useState<BillCheckAnswer & { for: string }>();
  const [checking, setChecking] = useState(false);
  const [tried, setTried] = useState(false);
  const [preparing, setPreparing] = useState(false);
  const [error, setError] = useState<unknown>();
  // What the server asked for: which biller, which plan.
  const [ask, setAsk] = useState<{ biller?: string; product?: string }>({});
  const [which, setWhich] = useState<{ name: string; choices: PayChoice[] }>();
  const [prepared, setPrepared] = useState<Payment>();
  const [sent, setSent] = useState<Payment>();

  useEffect(() => {
    let live = true;
    get<{ billers: BillBiller[] }>(`/v1/bills/billers?category=${category}`).then(
      (r) => live && setBillers(r.billers ?? []),
      (e: unknown) => live && setLoadError(e),
    );
    get<SavedList>("/v1/saved").then(
      (r) => live && setSaved(savedFor(category, r.saved ?? [])),
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [category]);

  const fromNumber = phoneKind ? billerForNumber(billers, number) : undefined;
  const biller = picked ?? fromNumber;

  // A biller sold by plan or bouquet: its products.
  const sellsProducts = !!biller && (biller.fixed_price || category === "data" || category === "tv");
  const productsOf = sellsProducts ? biller.id : "";
  useEffect(() => {
    setProducts(undefined);
    setProduct(undefined);
    if (!productsOf) return;
    let live = true;
    get<{ products: BillProduct[] }>(`/v1/bills/billers/${encodeURIComponent(productsOf)}/products`).then(
      (r) => live && setProducts(r.products ?? []),
      (e: unknown) => live && setError(e),
    );
    return () => {
      live = false;
    };
  }, [productsOf]);

  const field = biller?.customer_field ?? (category === "electricity" ? "meter_number" : category === "tv" ? "smartcard_number" : "phone");
  const digits = billDigits(number);
  const numberProblem = number.trim() ? customerProblem(field, number) : null;
  const byProduct = !!biller?.fixed_price || category === "data" || category === "tv";
  const amountProblem = !byProduct && biller ? billAmountProblem(biller, amount) : null;

  // A meter or smartcard typed or saved: checked with its company as soon
  // as it can be, so the name on it shows before anything is prepared.
  // A meter is checked on its side (its company's plan): once it is said.
  const sideNeeded = category === "electricity" && (biller?.meter_types?.length ?? 2) > 1;
  const sideOrPlan = meterType ?? (category === "electricity" ? product?.code : undefined);
  const checkKey = biller && field !== "phone" && digits && !numberProblem && (!sideNeeded || sideOrPlan) ? `${biller.id}/${digits}/${meterType ?? ""}/${category === "electricity" ? (product?.code ?? "") : ""}` : "";
  useEffect(() => {
    if (!checkKey || !biller) return;
    let live = true;
    setChecking(true);
    const t = window.setTimeout(() => {
      post<BillCheckAnswer>("/v1/bills/validate", {
        biller_id: biller.id,
        category,
        customer: digits,
        ...(meterType ? { meter_type: meterType } : {}),
        ...(category === "electricity" && product ? { product_code: product.code } : {}),
      })
        .then(
          (r) => {
            if (!live) return;
            setFound({ ...r, for: checkKey });
            if (r.meter_type && !meterType) setMeterType(r.meter_type);
          },
          (e: unknown) => {
            if (!live) return;
            // An electricity company whose plans don't say which side they
            // are: its plans are shown to pick from, then checked again.
            const w = whichOf(e);
            if (w?.code === "which_product" && w.products.length > 0) {
              setProducts(w.products);
              setAsk((a) => ({ ...a, product: w.message }));
              return;
            }
            setError(e);
          },
        )
        .finally(() => live && setChecking(false));
    }, 350);
    return () => {
      live = false;
      window.clearTimeout(t);
    };
    // checkKey says everything it hangs on.
  }, [checkKey]);
  const shownFound = found && checkKey && found.for.startsWith(`${biller?.id}/${digits}/`) ? found : undefined;
  const current = category === "tv" && shownFound?.valid ? currentProductOf(products, shownFound.current_product) : undefined;

  const missing = (() => {
    if (!phoneKind && !biller) return billerQuestion(category);
    if (!payee && !digits) return phoneKind ? "Type the phone number, or choose one you saved." : `Type the ${customerWords(field).toLowerCase()}, or choose one you saved.`;
    if (!payee && numberProblem) return numberProblem;
    if (byProduct && !biller) return billerQuestion(category);
    if (byProduct && !product) return productQuestion(category);
    if (sideNeeded && !sideOrPlan) return "Is it a prepaid or postpaid meter?";
    if (!byProduct && payAmountKobo(amount) === undefined) return "Type how much, or choose an amount.";
    if (amountProblem) return amountProblem;
    if (shownFound && !shownFound.valid) return "We couldn't find that number. Check it and type it again.";
    return null;
  })();

  // The number typed: a new network from its first digits replaces the
  // one tapped for the number before.
  const typeNumber = (v: string) => {
    if (phoneKind) {
      const was = billerForNumber(billers, number);
      const now = billerForNumber(billers, v);
      if (now && now.id !== was?.id) setPicked(undefined);
    }
    setNumber(v);
    setPayee("");
  };
  const pickSaved = (s: SavedThing) => {
    if (s.name === payee) {
      setPayee("");
      setNumber("");
      return;
    }
    setPayee(s.name);
    setNumber(savedNumber(s));
    // The provider it names: the network, the company, the TV provider.
    const named = billerNamed(billers, s.details?.provider);
    setPicked(named ?? (phoneKind ? undefined : picked));
    if (named?.meter_types?.length === 1) setMeterType(named.meter_types[0]);
    setAsk({});
  };
  const pickOwn = () => {
    setPayee("");
    setNumber(own);
    setPicked(undefined);
  };
  const pickBiller = (b: BillBiller) => {
    setPicked(b);
    setAsk((a) => ({ ...a, biller: undefined }));
    if (b.meter_types?.length === 1) setMeterType(b.meter_types[0]);
  };
  const pickProduct = (p: BillProduct) => {
    setProduct(p);
    setAsk((a) => ({ ...a, product: undefined }));
  };

  const prepare = async (who = payee) => {
    setTried(true);
    if (missing && who === payee) return;
    setPreparing(true);
    setError(undefined);
    setAsk({});
    try {
      const r = await post<{ payment: Payment }>("/v1/bills/purchases", billBody({ category, biller, product, payee: who, number, amount, meterType }));
      setWhich(undefined);
      setPrepared(r.payment);
    } catch (e) {
      const choices = whichChoices(e);
      const w = whichOf(e);
      if (choices && choices.length > 0) setWhich({ name: who, choices });
      else if (w?.code === "which_biller") {
        if (w.billers.length) setBillers(w.billers);
        setAsk({ biller: w.message });
      } else if (w?.code === "which_product") {
        setProducts(w.products);
        setAsk({ product: w.message });
      } else setError(e);
    } finally {
      setPreparing(false);
    }
  };

  const pay = usePayConfirm(prepared, (x) => {
    setSent(x);
    setPrepared(undefined);
    onPaid?.(x);
  });
  const cancelPrepared = () => {
    const x = prepared;
    setPrepared(undefined);
    if (x) void post(`/v1/payments/${encodeURIComponent(x.id)}/cancel`).catch(() => undefined);
  };
  const close = () => {
    // One that may have gone is left as it is, to be looked at.
    if (prepared && !pay.lost) void post(`/v1/payments/${encodeURIComponent(prepared.id)}/cancel`).catch(() => undefined);
    onClose();
  };

  if (which && !prepared)
    return (
      <Sheet title={whichTitle(which.name)} from={rect} onClose={onClose} onBack={() => setWhich(undefined)} testid="bill-sheet">
        <div className="tk-form-body">
          <WhichAccountList
            choices={which.choices}
            busy={preparing}
            error={error}
            onPick={(p) => {
              setPayee(p.name);
              void prepare(p.name);
            }}
          />
        </div>
      </Sheet>
    );

  if (sent)
    return (
      <Sheet title={title} from={rect} onClose={onClose} testid="bill-sheet">
        <div className="tk-form-body">
          <BillCheck x={sent} />
          <Sent x={sent} />
        </div>
        <div className="tk-sheet-foot">
          <button type="button" className="tk-cta" onClick={onClose}>
            Done
          </button>
        </div>
      </Sheet>
    );

  if (prepared)
    return (
      <Sheet title="Check and buy" from={rect} onClose={close} onBack={pay.lost ? undefined : cancelPrepared} testid="bill-sheet">
        <div className="tk-form-body">
          <BillCheck x={prepared} />
          {pay.view}
        </div>
        {!pay.lost && (
          <div className="tk-sheet-foot">
            <div className="tk-form-foot-two">
              <button type="button" className="tk-btn soft" onClick={cancelPrepared} disabled={pay.busy}>
                Change
              </button>
              <button type="button" className="tk-cta" onClick={() => void pay.confirm(pay.again)} disabled={pay.busy} data-testid="pay-confirm">
                {pay.busy ? "Confirming…" : payWords(prepared, pay.again)}
              </button>
            </div>
            <p className="pay-foot-hint">{youMoneyOn() ? "You confirm with your PIN or your passkey." : "You confirm with your passkey, or your PIN for small amounts."} Nothing is bought before.</p>
          </div>
        )}
      </Sheet>
    );

  const amountKobo = byProduct ? product?.amount_kobo : payAmountKobo(amount);
  const goWords = amountKobo && !Number.isNaN(amountKobo) ? `Continue · ${naira(amountKobo)}` : "Continue";

  // Nothing to buy just now (the list came back empty): said in words,
  // with nothing to pick and the button off.
  const none = billers?.length === 0;

  const numberField = (
    <>
      <KitField
        label={customerLabel(field, biller)}
        hint={field === "phone" ? "Such as 0803 123 4567." : undefined}
        error={tried || number.length >= 10 ? (numberProblem ?? undefined) : undefined}
      >
        <input inputMode="tel" autoComplete="off" maxLength={16} value={number} onChange={(e) => typeNumber(e.target.value)} data-testid="bill-number" />
      </KitField>
      <NumberPicks own={own} saved={saved} payee={payee} number={number} onOwn={pickOwn} onSaved={pickSaved} />
      {payee && !digits && (
        <p className="tk-field-hint" data-testid="bill-for-saved">
          For @{payee}: its number is used.
        </p>
      )}
    </>
  );

  const billerChips = billers && (
    <Choices
      label={billerQuestion(category)}
      items={billers}
      chosen={(b) => b.id === biller?.id}
      keyOf={(b) => b.id}
      words={(b) => b.short_name || b.name}
      onPick={pickBiller}
      testid="bill-billers"
      error={ask.biller ?? (tried && !biller ? billerQuestion(category) : undefined)}
    />
  );

  const check = field !== "phone" && checkKey && (checking || shownFound) && (
    <div className="bill-found" role="status" data-testid="bill-found">
      {checking && !shownFound ? (
        <span className="tk-field-hint">Asking {biller?.short_name} for the name on it…</span>
      ) : shownFound?.valid ? (
        <>
          <span className="pay-check-label">{nameLabel(field)}</span>
          <strong className="pay-check-name" data-testid="bill-found-name">
            {shownFound.customer_name || "Found"}
          </strong>
          {shownFound.address && <span className="pay-check-sub">{shownFound.address}</span>}
          {shownFound.meter_type && <span className="pay-check-sub">{shownFound.meter_type === "prepaid" ? "Prepaid meter" : "Postpaid meter"}</span>}
          {shownFound.outstanding_kobo ? <span className="pay-check-sub">Owes {naira(shownFound.outstanding_kobo)}</span> : null}
          {shownFound.current_product && (
            <span className="pay-check-sub" data-testid="bill-found-bouquet">
              On {current?.name ?? shownFound.current_product} now
            </span>
          )}
        </>
      ) : (
        <span className="pay-warn warn" data-testid="bill-not-found">
          We couldn't find that number with {biller?.short_name}. Check it and type it again.
        </span>
      )}
    </div>
  );

  const productError = ask.product ?? (tried && byProduct && biller && !product ? productQuestion(category) : undefined);

  return (
    <Sheet title={title} from={rect} onClose={onClose} onBack={onBack} crumb="Airtime, data and bills" testid="bill-sheet">
      {noProvider(loadError) ? (
        <div className="tk-form-body">
          <div className="pay-warn warn" role="note" data-testid="bill-no-provider">
            {NO_BILLS}
          </div>
        </div>
      ) : none ? (
        <>
          <div className="tk-form-body">
            <div className="pay-warn warn" role="note" data-testid="bill-not-available">
              {billsNotAvailable(category)}
            </div>
          </div>
          <div className="tk-sheet-foot">
            <button type="button" className="tk-cta" disabled data-testid="bill-prepare">
              Continue
            </button>
          </div>
        </>
      ) : (
        <form
          className="tk-form"
          onSubmit={(e) => {
            e.preventDefault();
            void prepare();
          }}
        >
          <fieldset className="tk-sheet-list tk-form-body bill-flow" data-kind={category}>
            <legend className="sr-only">{title}</legend>
            <PayBalanceLine />
            <ErrorBox error={noProvider(loadError) ? undefined : loadError} />
            {!billers && !loadError && <p className="tk-field-hint">Loading who sells it…</p>}
            {billers && phoneKind && (
              <>
                {numberField}
                <NetworkPicker billers={billers} chosen={biller} fromNumber={!picked && !!fromNumber} onPick={pickBiller} error={ask.biller} />
                {category === "airtime" && <AmountPicker category={category} biller={biller} amount={amount} setAmount={setAmount} error={tried || amount ? (amountProblem ?? undefined) : undefined} />}
                {category === "data" &&
                  (!biller ? (
                    <p className="tk-field-hint">Type the number or choose the network to see its plans.</p>
                  ) : !products ? (
                    <p className="tk-field-hint">Loading {biller.short_name}'s plans…</p>
                  ) : (
                    <PlanPicker key={biller.id} products={products} product={product} onPick={pickProduct} error={productError} />
                  ))}
              </>
            )}
            {billers && category === "electricity" && (
              <>
                {billerChips}
                {(biller?.meter_types?.length ?? 2) > 1 && (
                  <Choices
                    label="Prepaid or postpaid?"
                    items={["prepaid", "postpaid"] as MeterType[]}
                    chosen={(m) => m === meterType}
                    keyOf={(m) => m}
                    words={(m) => (m === "prepaid" ? "Prepaid" : "Postpaid")}
                    onPick={(m) => {
                      setMeterType(m);
                      setProduct(undefined);
                      setAsk((a) => ({ ...a, product: undefined }));
                    }}
                    testid="bill-meter-type"
                    error={tried && sideNeeded && !sideOrPlan ? "Is it a prepaid or postpaid meter?" : undefined}
                  />
                )}
                {ask.product && products && products.length > 0 && (
                  <Choices
                    label="Which plan?"
                    items={products}
                    chosen={(p) => p.code === product?.code}
                    keyOf={(p) => p.code}
                    words={(p) => p.name}
                    onPick={(p) => {
                      pickProduct(p);
                      setMeterType(p.meter_type);
                    }}
                    testid="bill-meter-plans"
                    error={ask.product}
                  />
                )}
                {numberField}
                {check}
                <AmountPicker category={category} biller={biller} amount={amount} setAmount={setAmount} error={tried || amount ? (amountProblem ?? undefined) : undefined} />
              </>
            )}
            {billers && category === "tv" && (
              <>
                {billerChips}
                {numberField}
                {check}
                {biller && !products && <p className="tk-field-hint">Loading {biller.short_name}'s bouquets…</p>}
                {products && products.length > 0 && <BouquetPicker products={products} current={current} product={product} onPick={pickProduct} error={productError} />}
              </>
            )}
            {tried && missing && !ask.biller && !ask.product && (
              <p className="tk-field-error" role="alert">
                {missing}
              </p>
            )}
            <ErrorBox error={error} />
          </fieldset>
          <div className="tk-sheet-foot">
            <button type="submit" className="tk-cta" disabled={preparing || !billers} data-testid="bill-prepare">
              {preparing ? "Checking…" : goWords}
            </button>
          </div>
        </form>
      )}
    </Sheet>
  );
}
