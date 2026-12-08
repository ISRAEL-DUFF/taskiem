// Buying airtime, data, electricity and TV (docs/spec/bills-airtime.md
// §2, §3, §6): from the Pay sheet's "Airtime, data and bills", the kind,
// the biller (network, electricity company, TV provider), the plan or
// bouquet where there is one, who it is for (a saved thing or a number
// typed, a meter or smartcard checked and its name shown before
// anything is prepared) and the amount where it is not fixed; then the
// purchase prepared (POST /v1/bills/purchases), shown with the name the
// biller found large, and confirmed as any payment is (usePayConfirm).
// Once paid, a prepaid meter's token is shown large, in groups, with Copy.

import { useEffect, useId, useState, type ReactNode } from "react";
import { get, post } from "../api";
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
  billerQuestion,
  billsNotAvailable,
  customerProblem,
  customerWords,
  nameLabel,
  noProvider,
  productLine,
  productQuestion,
  whichOf,
  type BillBiller,
  type BillCategory,
  type BillCheckAnswer,
  type BillProduct,
  type MeterType,
} from "../lib/billbuy";
import type { SavedList, SavedThing } from "../lib/saved";
import { whichChoices, whichTitle, type PayChoice } from "../lib/smartPay";
import { PayBalanceLine, Sent, payWords, usePayConfirm } from "./PaySheet";
import { BillCheck } from "./BillCard";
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
  const [billers, setBillers] = useState<BillBiller[]>();
  const [loadError, setLoadError] = useState<unknown>();
  const [biller, setBiller] = useState<BillBiller>();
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

  // A biller sold by plan or bouquet: its products.
  useEffect(() => {
    setProducts(undefined);
    setProduct(undefined);
    if (!biller?.fixed_price) return;
    let live = true;
    get<{ products: BillProduct[] }>(`/v1/bills/billers/${encodeURIComponent(biller.id)}/products`).then(
      (r) => live && setProducts(r.products ?? []),
      (e: unknown) => live && setError(e),
    );
    return () => {
      live = false;
    };
  }, [biller]);

  const field = biller?.customer_field ?? (category === "electricity" ? "meter_number" : category === "tv" ? "smartcard_number" : "phone");
  const digits = billDigits(number);
  const numberProblem = number.trim() ? customerProblem(field, number) : null;
  const byProduct = !!biller?.fixed_price || category === "data" || category === "tv";
  const amountProblem = !byProduct && biller ? billAmountProblem(biller, amount) : null;

  // A meter or smartcard typed: checked with its company as soon as it can
  // be, so the name on it shows before anything is prepared.
  const checkKey = biller && field !== "phone" && !payee && digits && !numberProblem ? `${biller.id}/${digits}/${meterType ?? ""}` : "";
  useEffect(() => {
    if (!checkKey || !biller) return;
    let live = true;
    setChecking(true);
    const t = window.setTimeout(() => {
      post<BillCheckAnswer>("/v1/bills/validate", { biller_id: biller.id, customer: digits, ...(meterType ? { meter_type: meterType } : {}) })
        .then(
          (r) => {
            if (!live) return;
            setFound({ ...r, for: checkKey });
            if (r.meter_type && !meterType) setMeterType(r.meter_type);
          },
          (e: unknown) => live && setError(e),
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

  const missing = (() => {
    if (!payee && !digits) return `Choose who it is for, or type the ${customerWords(field).toLowerCase()}.`;
    if (!payee && numberProblem) return numberProblem;
    if (byProduct && biller && !product) return productQuestion(category);
    if (!byProduct && payAmountKobo(amount) === undefined) return "Type how much.";
    if (amountProblem) return amountProblem;
    if (shownFound && !shownFound.valid) return "Check the number: its company does not know it.";
    return null;
  })();

  const prepare = async (who = payee) => {
    setTried(true);
    if (missing && who === payee) return;
    setPreparing(true);
    setError(undefined);
    setAsk({});
    try {
      const r = await post<{ payment: Payment }>(
        "/v1/bills/purchases",
        billBody({ category, biller, product, payee: who, number, amount, meterType }),
      );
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
    if (prepared) void post(`/v1/payments/${encodeURIComponent(prepared.id)}/cancel`).catch(() => undefined);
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
      <Sheet title="Check and buy" from={rect} onClose={close} onBack={cancelPrepared} testid="bill-sheet">
        <div className="tk-form-body">
          <BillCheck x={prepared} />
          {pay.view}
        </div>
        <div className="tk-sheet-foot">
          <div className="tk-form-foot-two">
            <button type="button" className="tk-btn soft" onClick={cancelPrepared} disabled={pay.busy}>
              Change
            </button>
            <button type="button" className="tk-cta" onClick={() => void pay.confirm(pay.again)} disabled={pay.busy} data-testid="pay-confirm">
              {pay.busy ? "Confirming…" : payWords(prepared, pay.again)}
            </button>
          </div>
          <p className="pay-foot-hint">You confirm with your passkey, or your PIN for small amounts. Nothing is bought before.</p>
        </div>
      </Sheet>
    );

  const amountKobo = byProduct ? product?.amount_kobo : payAmountKobo(amount);
  const buyWords = amountKobo && !Number.isNaN(amountKobo) ? `Check and buy ${naira(amountKobo)}` : "Check and buy";

  // Nothing to buy just now (the list came back empty): said in words,
  // with nothing to pick and the button off.
  const none = billers?.length === 0;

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
              Check and buy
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
          <fieldset className="tk-sheet-list tk-form-body">
            <legend className="sr-only">{title}</legend>
            <PayBalanceLine />
            <ErrorBox error={noProvider(loadError) ? undefined : loadError} />
            {!billers && !loadError && <p className="tk-field-hint">Loading who sells it…</p>}
            {billers && (
              <Choices
                label={billerQuestion(category)}
                items={billers}
                chosen={(b) => b.id === biller?.id}
                keyOf={(b) => b.id}
                words={(b) => b.short_name || b.name}
                onPick={(b) => {
                  setBiller(b);
                  setAsk((a) => ({ ...a, biller: undefined }));
                  if (b.meter_types?.length === 1) setMeterType(b.meter_types[0]);
                }}
                testid="bill-billers"
                error={ask.biller}
                hint={category === "airtime" || category === "data" ? "Leave it for a number's own network." : undefined}
              />
            )}
            {category === "electricity" && (biller?.meter_types?.length ?? 2) > 1 && (
              <Choices
                label="Prepaid or postpaid?"
                items={["prepaid", "postpaid"] as MeterType[]}
                chosen={(m) => m === meterType}
                keyOf={(m) => m}
                words={(m) => (m === "prepaid" ? "Prepaid" : "Postpaid")}
                onPick={(m) => setMeterType(m)}
                testid="bill-meter-type"
                hint="Leave it and the meter says."
              />
            )}
            {products && products.length > 0 && (
              <Choices
                label={productQuestion(category)}
                items={products}
                chosen={(p) => p.code === product?.code}
                keyOf={(p) => p.code}
                words={(p) => productLine(p)}
                onPick={(p) => {
                  setProduct(p);
                  setAsk((a) => ({ ...a, product: undefined }));
                }}
                testid="bill-products"
                error={ask.product ?? (tried && byProduct && biller && !product ? productQuestion(category) : undefined)}
              />
            )}
            {saved.length > 0 && (
              <Choices
                label="Who is it for?"
                items={saved}
                chosen={(s) => s.name === payee}
                keyOf={(s) => s.id}
                words={(s) => `@${s.name}`}
                onPick={(s) => {
                  setPayee(s.name === payee ? "" : s.name);
                  setNumber("");
                }}
                testid="bill-saved"
                hint="One of your saved things, or type a number below."
              />
            )}
            <KitField
              label={saved.length > 0 ? `Or a ${customerWords(field).toLowerCase()}` : customerWords(field)}
              hint={field === "phone" ? "Such as 0803 123 4567." : undefined}
              error={tried || number.length >= 10 ? (numberProblem ?? undefined) : undefined}
            >
              <input
                inputMode="numeric"
                autoComplete="off"
                maxLength={16}
                value={number}
                onChange={(e) => {
                  setNumber(e.target.value);
                  if (e.target.value) setPayee("");
                }}
                data-testid="bill-number"
              />
            </KitField>
            {field !== "phone" && checkKey && (checking || shownFound) && (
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
                    {shownFound.current_product && <span className="pay-check-sub">On {shownFound.current_product} now</span>}
                  </>
                ) : (
                  <span className="pay-warn warn" data-testid="bill-not-found">
                    {biller?.short_name} does not know this number. Check it and type it again.
                  </span>
                )}
              </div>
            )}
            {!byProduct && (
              <KitField
                label="How much?"
                hint={biller ? `From ${naira(biller.min_amount_kobo)} to ${naira(biller.max_amount_kobo)}.` : "Such as 500 or 1k."}
                error={tried || amount ? (amountProblem ?? undefined) : undefined}
              >
                <span className="tk-money">
                  <span aria-hidden="true">₦</span>
                  <input inputMode="decimal" value={amount} autoComplete="off" aria-label="How much, in naira" onChange={(e) => setAmount(e.target.value)} data-testid="bill-amount" />
                </span>
              </KitField>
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
              {preparing ? "Checking…" : buyWords}
            </button>
          </div>
        </form>
      )}
    </Sheet>
  );
}
