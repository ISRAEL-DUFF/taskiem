import { useState } from "react";
import { del, get, post, put, uploadFile } from "../api";
import { sourceNames, type DeskForm, type SourceNames } from "../lib/desk";
import { codeLine, type ProfitView, type SourcesView } from "../lib/profit";
import {
  codeProblem,
  codeState,
  codeValue,
  codeWords,
  hookWords,
  importWords,
  koboTyped,
  type DiscountCode,
  type ImportResult,
  type InboundHook,
} from "../lib/deskMore";
import type { Sellable } from "../lib/sell";
import { ErrorBox, Field, Items, Modal, Row, fmtTime, useAction, useLoad } from "../ui";

// More on the order desk (docs/ecommerce.md): what a form offers beyond
// its packages (an extra, a code, a commitment fee), the business's
// discount codes, and orders that come from other tools.

const formName = (f: DeskForm) => f.front || "Your shop";

/** The names the business gave its sources, by word, for one who manages the desk; none for anyone else. */
export function useSourceNames(manages: boolean): SourceNames {
  const view = useLoad(() => (manages ? get<SourcesView>("/v1/desk/sources").then((v) => sourceNames(v.sources)).catch(() => ({})) : Promise.resolve({})), [manages]);
  return view.data ?? {};
}

/** One form's extra, codes and commitment fee. */
export function FormMoreSheet({ form, onClose, onDone }: { form: DeskForm; onClose: () => void; onDone: () => void }) {
  const items = useLoad(() => (form.front_id ? get<{ items: Sellable[] }>(`/v1/storefront/fronts/${form.front_id}/sellable`).catch(() => ({ items: [] })) : Promise.resolve({ items: [] })), [form.front_id]);
  const [item, setItem] = useState(form.extra?.item ?? "");
  const [price, setPrice] = useState(form.extra ? String(form.extra.price_kobo / 100) : "");
  const [label, setLabel] = useState(form.extra?.label ?? "");
  const [codes, setCodes] = useState(form.codes);
  const [fee, setFee] = useState(form.commitment_kobo > 0 ? String(form.commitment_kobo / 100) : "");
  const act = useAction();
  const list = items.data?.items ?? [];
  // An extra kept from before whose product the list no longer shows stays named.
  const known = item === "" || list.some((x) => x.id === item);
  const priceKobo = koboTyped(price);
  const feeKobo = koboTyped(fee);
  const extraProblem = item !== "" && priceKobo === null ? "Enter what the extra costs, in naira." : "";
  const feeProblem = fee.trim() !== "" && feeKobo === null ? "Enter an amount in naira, or leave it empty for none." : "";
  return (
    <Modal title={`More on ${formName(form)}`} onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            await put("/v1/desk/forms/more", {
              action_id: form.action_id,
              extra: item !== "" && priceKobo !== null ? { item, price_kobo: priceKobo, label: label.trim() } : null,
              codes,
              commitment_kobo: form.pay_on_delivery && feeKobo !== null ? feeKobo : 0,
            });
            onDone();
          }, "Saved. Buyers see it on the form now.");
        }}
      >
        <fieldset className="profit-rule">
          <legend>An extra</legend>
          <p className="sub">One more product offered as a tick box under the form's packages, at a price of its own.</p>
          <Field label="The extra product">
            <select value={item} onChange={(e) => setItem(e.target.value)}>
              <option value="">No extra</option>
              {!known && <option value={item}>The product chosen before</option>}
              {list.map((x) => (
                <option key={x.id} value={x.id}>
                  {x.name}
                </option>
              ))}
            </select>
          </Field>
          {item !== "" && (
            <>
              <Field label="Its price with an order (₦)" hint={extraProblem || undefined}>
                <input type="text" inputMode="decimal" value={price} onChange={(e) => setPrice(e.target.value)} required />
              </Field>
              <Field label="The words buyers read (optional)" hint="Such as: Add the carrying case. Left empty, it says Add and the product's name.">
                <input type="text" value={label} maxLength={60} onChange={(e) => setLabel(e.target.value)} />
              </Field>
            </>
          )}
        </fieldset>
        <label className="agent-keeps">
          <input type="checkbox" checked={codes} onChange={(e) => setCodes(e.target.checked)} />
          <span>
            Ask buyers for a discount code
            <span className="sub">The form shows Have a code? and takes your codes off the goods.</span>
          </span>
        </label>
        <fieldset className="profit-rule">
          <legend>A commitment fee</legend>
          {form.pay_on_delivery ? (
            <Field label="Paid when ordering, by buyers who pay on delivery (₦)" hint={feeProblem || "They pay this now to confirm the order and the rest at the door. Leave it empty for none: it lowers how many people order."}>
              <input type="text" inputMode="decimal" value={fee} onChange={(e) => setFee(e.target.value)} />
            </Field>
          ) : (
            <p className="sub">This is for a form whose buyers may pay at the door. Turn that on in the form's settings first.</p>
          )}
        </fieldset>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={act.busy || !!extraProblem || !!feeProblem}>
            Save
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** The business's discount codes. */
export function DeskCodes() {
  const view = useLoad(() => get<{ codes: DiscountCode[] }>("/v1/desk/codes"), []);
  // How each code's orders went in the last 30 days (the Profit page's figures).
  const went = useLoad(() => get<ProfitView>("/v1/desk/profit?days=30").catch(() => null), []);
  const codeRow = (code: string) => went.data?.profit.codes?.find((r) => r.key === code);
  const names = useSourceNames(true);
  const [adding, setAdding] = useState(false);
  const act = useAction();
  const codes = view.data?.codes;
  const save = (c: DiscountCode, active: boolean) =>
    void act.run(async () => {
      await post("/v1/desk/codes", { code: c.code, kind: c.kind, value: c.value, items: c.items, last_day: c.last_day, max_uses: c.max_uses, source: c.source, active });
      view.reload();
    }, active ? "On again." : "Off. Buyers can no longer use it.");
  return (
    <section aria-labelledby="desk-codes-h" className="desk-forms">
      <h2 id="desk-codes-h">Discount codes</h2>
      <p className="hint">A word buyers type on an order form that takes codes. It comes off the goods, never the delivery fee.</p>
      <ErrorBox error={view.error} />
      <ErrorBox error={act.error} />
      {codes && codes.length > 0 && (
        <Items label="Discount codes">
          {codes.map((c) => {
            const state = codeState(c);
            return (
              <Row key={c.code} icon="tag" title={c.code} tone={state.tone === "ok" ? "ok" : "muted"} testid="desk-code" side={<span className={`badge sf-status ${state.tone}`}>{state.label}</span>} sub={
                  <>
                    <span className="sub">{codeWords(c, undefined, names)}</span>
                    {codeLine(codeRow(c.code), 30) && (
                      <span className="sub" data-testid="desk-code-went">
                        {codeLine(codeRow(c.code), 30)}
                      </span>
                    )}
                  </>
                }>
                <button type="button" className="small" disabled={act.busy} aria-label={c.active ? `Switch off ${c.code}` : `Switch on ${c.code}`} onClick={() => save(c, !c.active)}>
                  {c.active ? "Switch off" : "Switch on"}
                </button>
                <button
                  type="button"
                  className="small"
                  disabled={act.busy}
                  aria-label={`Remove ${c.code}`}
                  onClick={() => {
                    if (window.confirm(`Remove ${c.code}? Orders that used it keep what came off.`)) void act.run(async () => (await del(`/v1/desk/codes/${c.code}`), view.reload()), "Removed.");
                  }}
                >
                  Remove
                </button>
              </Row>
            );
          })}
        </Items>
      )}
      {codes && (
        <p>
          <button type="button" onClick={() => setAdding(true)}>
            Add a code
          </button>
        </p>
      )}
      {adding && (
        <AddCode
          onClose={() => setAdding(false)}
          onDone={() => {
            setAdding(false);
            view.reload();
          }}
        />
      )}
    </section>
  );
}

function AddCode({ onClose, onDone }: { onClose: () => void; onDone: () => void }) {
  const [code, setCode] = useState("");
  const [kind, setKind] = useState<"percent" | "amount">("percent");
  const [raw, setRaw] = useState("");
  const [lastDay, setLastDay] = useState("");
  const [uses, setUses] = useState("");
  const act = useAction();
  const wordProblem = codeProblem(code);
  const value = codeValue(kind, raw);
  const usesN = Number(uses);
  const usesProblem = uses.trim() !== "" && !(Number.isInteger(usesN) && usesN > 0) ? "Enter a whole number, or leave it empty for no limit." : "";
  const ok = code.trim() !== "" && !wordProblem && raw.trim() !== "" && !value.problem && !usesProblem;
  return (
    <Modal title="Add a discount code" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            await post("/v1/desk/codes", { code: code.trim(), kind, value: value.value, last_day: lastDay || null, max_uses: uses.trim() ? usesN : null });
            onDone();
          }, "Added. Turn on codes for a form under More on this form.");
        }}
      >
        <Field label="The code" hint={wordProblem || "What buyers type, such as SAVE10."}>
          <input type="text" value={code} maxLength={20} autoCapitalize="characters" autoComplete="off" onChange={(e) => setCode(e.target.value.toUpperCase())} required />
        </Field>
        <Field label="What it takes off">
          <select value={kind} onChange={(e) => setKind(e.target.value as "percent" | "amount")}>
            <option value="percent">A percent of the goods</option>
            <option value="amount">An amount</option>
          </select>
        </Field>
        <Field label={kind === "percent" ? "Percent off" : "Amount off (₦)"} hint={raw.trim() !== "" && value.problem ? value.problem : undefined}>
          <input type="text" inputMode="decimal" value={raw} onChange={(e) => setRaw(e.target.value)} required />
        </Field>
        <Field label="Last day it works (optional)">
          <input type="date" value={lastDay} onChange={(e) => setLastDay(e.target.value)} />
        </Field>
        <Field label="How many orders may use it (optional)" hint={usesProblem || undefined}>
          <input type="text" inputMode="numeric" value={uses} onChange={(e) => setUses(e.target.value)} />
        </Field>
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={act.busy || !ok}>
            Add
          </button>
        </div>
      </form>
    </Modal>
  );
}

/** Orders from other tools: a link each tool sends to, and a file brought in. */
export function DeskInbound({ forms }: { forms: DeskForm[] }) {
  const view = useLoad(() => get<{ hooks: InboundHook[] }>("/v1/desk/inbound"), []);
  const [adding, setAdding] = useState(false);
  const [made, setMade] = useState<{ hook: InboundHook; secret: string } | null>(null);
  const [result, setResult] = useState<ImportResult | null>(null);
  const act = useAction();
  const hooks = view.data?.hooks;
  const bring = (file: File | undefined) => {
    if (!file) return;
    void act.run(async () => {
      setResult(await uploadFile<ImportResult>("/v1/desk/orders/import", new Blob([await file.text()], { type: "text/csv" })));
    }, false);
  };
  return (
    <section aria-labelledby="desk-outside-h" className="desk-forms">
      <h2 id="desk-outside-h">Orders from other tools</h2>
      <p className="hint">Sell on WooCommerce, or keep orders in a sheet? Send them here and they reach your desk like any other order.</p>
      <ErrorBox error={view.error} />
      <ErrorBox error={act.error} />
      {hooks && hooks.length > 0 && (
        <Items label="Links for other tools">
          {hooks.map((h) => (
            <Row key={h.id} icon="link" title={h.name} testid="desk-hook" sub={<span className="sub">{hookWords(h, fmtTime)}</span>}>
              <span className="sub profit-link">{h.url}</span>
              <button type="button" className="small" aria-label={`Copy link of ${h.name}`} onClick={() => void act.run(async () => navigator.clipboard.writeText(h.url), "Copied.")}>
                Copy link
              </button>
              <button
                type="button"
                className="small"
                disabled={act.busy}
                aria-label={`Remove ${h.name}`}
                onClick={() => {
                  if (window.confirm(`Remove ${h.name}? Its link stops taking orders. Orders it brought stay.`)) void act.run(async () => (await del(`/v1/desk/inbound/${h.id}`), view.reload()), "Removed.");
                }}
              >
                Remove
              </button>
            </Row>
          ))}
        </Items>
      )}
      {hooks && (
        <div className="desk-outside-actions">
          <button type="button" onClick={() => setAdding(true)}>
            Add a link for a tool
          </button>
          <label className="button desk-file">
            Bring in a file
            <input type="file" accept=".csv,text/csv" disabled={act.busy} onChange={(e) => (bring(e.target.files?.[0]), (e.target.value = ""))} />
          </label>
        </div>
      )}
      <p className="sub">A file is a CSV, one order a row (rows with the same ref and phone are one order), with a first row naming its columns: name, phone, address, area, item, quantity, price, delivery, paid, ref.</p>
      {result && (
        <div className="agent-owed" role="status" data-testid="desk-import">
          <strong>{importWords(result)}</strong>
          {result.problems.length > 0 && (
            <ul>
              {result.problems.map((x) => (
                <li key={x.row}>
                  Row {x.row}: {x.problem}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
      {adding && (
        <AddHook
          forms={forms}
          onClose={() => setAdding(false)}
          onDone={(m) => {
            setAdding(false);
            setMade(m);
            view.reload();
          }}
        />
      )}
      {made && (
        <Modal title="Your link is ready" onClose={() => setMade(null)}>
          <p>
            {made.hook.kind === "woocommerce"
              ? "In WooCommerce, open Settings, then Advanced, and add two new deliveries: one for the topic Order created and one for Order updated. Give both this link as the delivery URL and this secret. The E-commerce guide has each step."
              : "Give the link and the secret to whoever set up your other tool, with the E-commerce guide, which says how an order is sent."}
          </p>
          <ShownWhole label="Link" value={made.hook.url} testid="desk-hook-url" />
          <ShownWhole label="Secret" value={made.secret} hint="Copy it now. It is not shown again." testid="desk-hook-secret" />
          <div className="row-actions">
            <button type="button" className="primary" onClick={() => setMade(null)}>
              I have copied it
            </button>
          </div>
        </Modal>
      )}
    </section>
  );
}

/** A value to copy, shown whole on any screen (wrapped, never scrolled or
 * selected), with its own Copy button. */
function ShownWhole({ label, value, hint, testid }: { label: string; value: string; hint?: string; testid: string }) {
  const act = useAction();
  return (
    <div className="desk-once">
      <p className="desk-once-label">{label}</p>
      <pre className="secret-once" data-testid={testid}>
        {value}
      </pre>
      <div className="desk-once-foot">
        {hint && <span className="hint">{hint}</span>}
        <button type="button" className="small" aria-label={`Copy the ${label.toLowerCase()}`} onClick={() => void act.run(async () => navigator.clipboard.writeText(value), "Copied.")}>
          Copy
        </button>
      </div>
      <ErrorBox error={act.error} />
    </div>
  );
}

function AddHook({ forms, onClose, onDone }: { forms: DeskForm[]; onClose: () => void; onDone: (m: { hook: InboundHook; secret: string }) => void }) {
  const [name, setName] = useState("");
  const [kind, setKind] = useState<InboundHook["kind"]>("woocommerce");
  const [form, setForm] = useState(forms[0]?.action_id ?? "");
  const act = useAction();
  return (
    <Modal title="Add a link for a tool" onClose={onClose}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(async () => {
            onDone(await post<{ hook: InboundHook; secret: string }>("/v1/desk/inbound", { name: name.trim(), kind, action_id: form || null }));
          }, false);
        }}
      >
        <Field label="Name" hint="What you call the other shop or tool.">
          <input type="text" value={name} maxLength={80} onChange={(e) => setName(e.target.value)} required />
        </Field>
        <Field label="What sends the orders">
          <select value={kind} onChange={(e) => setKind(e.target.value as InboundHook["kind"])}>
            <option value="woocommerce">WooCommerce</option>
            <option value="plain">Another tool</option>
          </select>
        </Field>
        {forms.length > 1 && (
          <Field label="The form its orders join" hint="Its orders follow that form: on the desk when the form is.">
            <select value={form} onChange={(e) => setForm(e.target.value)}>
              {forms.map((f) => (
                <option key={f.action_id ?? "home"} value={f.action_id ?? ""}>
                  {formName(f)}
                </option>
              ))}
            </select>
          </Field>
        )}
        <ErrorBox error={act.error} />
        <div className="row-actions">
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={act.busy || !name.trim()}>
            Add
          </button>
        </div>
      </form>
    </Modal>
  );
}
