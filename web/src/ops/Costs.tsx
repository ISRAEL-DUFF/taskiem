// What Taskiem pays for AI, voice notes and messages, month by month, at the
// prices staff give here (docs/operator-console.md#costs).

import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { toast } from "../toast";
import { ErrorBox, Field, useAction, useLoad } from "../ui";
import { dayWords, many } from "./business";
import { useCan } from "./can";
import { opsGet, withStepUp, type OpsCosts, type OpsCostKind, type OpsPrice } from "./client";
import { costSummary, costWords, countryWords, itemWords, KINDS, monthWords, naira, priceOn, priceParts, priceWords, rateWords, readPrice, tokens, usedWords, useWords, wayWords } from "./costs";

type Priced = { kind: OpsCostKind; item: string; country: string };
const byCountry = (kind: OpsCostKind) => kind === "sms" || kind === "whatsapp";
const thingWords = (t: Priced) => itemWords(t.kind, t.item) + (byCountry(t.kind) && t.country ? `, ${countryWords(t.country)}` : "");

export function Costs() {
  const [month, setMonth] = useState("");
  const { data, error, reload } = useLoad(() => opsGet<OpsCosts>(`/costs${month ? `?month=${month}` : ""}`), [month]);
  const [pricing, setPricing] = useState<Priced | null>(null);
  const manage = useCan()("costs.manage");
  const done = () => {
    setPricing(null);
    reload();
  };
  const form = (t: Priced) => pricing && pricing.kind === t.kind && pricing.item === t.item && pricing.country === t.country && data && <PriceForm key={`${t.kind}/${t.item}/${t.country}`} of={t} d={data} onDone={done} onClose={() => setPricing(null)} />;
  const rate: Priced = { kind: "rate", item: "USD", country: "" };
  return (
    <>
      <h1>AI and message cost</h1>
      <p className="hint">What Taskiem used from others, at the prices given here. It is an estimate: their bills are what Taskiem pays. Email, and what failed, are not counted.</p>
      <ErrorBox error={error} />
      {!data && !error && <div className="empty">Loading…</div>}
      {data && (
        <>
          <Field label="Month">
            <select value={data.month} onChange={(e) => setMonth(e.target.value)}>
              {data.months.map((m) => (
                <option key={m.month} value={m.month}>
                  {monthWords(m.month)}
                </option>
              ))}
            </select>
          </Field>
          <p role="status" data-testid="ops-costs-summary">
            <strong>{costSummary(data)}</strong>
          </p>
          <p data-testid="ops-costs-rate">
            {rateWords(data)}{" "}
            {manage && (
              <button type="button" className="link" onClick={() => setPricing(rate)}>
                Set the rate
              </button>
            )}
          </p>
          {form(rate)}

          <section aria-labelledby="ops-costs-things">
            <h2 id="ops-costs-things">What was used</h2>
            {data.things.length === 0 && <div className="empty">Nothing in {monthWords(data.month)}.</div>}
            {data.things.map((t) => {
              const at = data.month === data.today.slice(0, 7) ? data.today : `${data.month}-31`;
              const p = priceOn(data.prices, t.kind, t.item, t.country, at);
              return (
                <article key={`${t.kind}/${t.item}/${t.country}`} className="card" data-testid="ops-cost">
                  <h3>
                    {thingWords(t)} {!t.whole && <span className="badge sf-status warn">No full price</span>}
                  </h3>
                  <p>
                    <strong>{costWords(t)}</strong>. {usedWords(t)}.
                  </p>
                  <p className="hint">{p ? `${priceWords(p)}, from ${dayWords(p.from)}` : "Nobody has said what it costs."}</p>
                  {manage && !(pricing && form(t)) && (
                    <p>
                      <button type="button" onClick={() => setPricing({ kind: t.kind, item: t.item, country: t.country })}>
                        Set its price
                      </button>
                    </p>
                  )}
                  {form(t)}
                </article>
              );
            })}
          </section>

          <section aria-labelledby="ops-costs-codes">
            <h2 id="ops-costs-codes">Sign-in codes</h2>
            <p className="hint">By the way they went and the country of the number. Their cost is part of what is above.</p>
            {data.codes.length === 0 && <div className="empty">None was sent.</div>}
            {data.codes.length > 0 && (
              <table className="cards" aria-label="Sign-in codes">
                <thead>
                  <tr>
                    <th>Way</th>
                    <th>Country</th>
                    <th>Sent</th>
                    <th>Failed</th>
                    <th>Cost</th>
                  </tr>
                </thead>
                <tbody>
                  {data.codes.map((c) => (
                    <tr key={`${c.way}/${c.country}`} data-testid="ops-cost-codes">
                      <td className="primary">{wayWords(c.way)}</td>
                      <td data-label="Country">{c.way === "telegram" ? "Any" : countryWords(c.country)}</td>
                      <td data-label="Sent">{c.done.toLocaleString("en-NG")}</td>
                      <td data-label="Failed">{c.failed.toLocaleString("en-NG")}</td>
                      <td data-label="Cost">{c.way === "telegram" ? "Free" : costWords(c)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </section>

          <AI d={data} />

          <section aria-labelledby="ops-costs-months">
            <h2 id="ops-costs-months">Month by month</h2>
            <table className="cards" aria-label="Month by month">
              <thead>
                <tr>
                  <th>Month</th>
                  {Object.values(KINDS).map((k) => (
                    <th key={k}>{k}</th>
                  ))}
                  <th>In all</th>
                </tr>
              </thead>
              <tbody>
                {data.months.map((m) => (
                  <tr key={m.month}>
                    <td className="primary">{monthWords(m.month)}</td>
                    {Object.entries(KINDS).map(([k, name]) => (
                      <td key={k} data-label={name}>
                        {naira(m.kinds[k] ?? 0)}
                      </td>
                    ))}
                    <td data-label="In all">
                      {naira(m.naira)}
                      {!m.whole && ", and part has no price"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            <p className="hint">Voice notes, WhatsApp and Taskiem’s own codes are counted from when this page was made.</p>
          </section>

          <Prices list={data.prices} manage={manage} onDone={reload} />
        </>
      )}
    </>
  );
}

function AI({ d }: { d: OpsCosts }) {
  const can = useCan();
  const others = [
    { key: "people", name: "People’s own spaces, together", c: d.people },
    { key: "own", name: "Of no business, such as checking reviews", c: d.own },
  ].filter((x) => x.c.units > 0);
  return (
    <section aria-labelledby="ops-costs-ai">
      <h2 id="ops-costs-ai">Who used AI, and for what</h2>
      {d.uses.length === 0 && others.length === 0 && <div className="empty">Nobody did.</div>}
      {d.uses.length > 0 && (
        <table className="cards" aria-label="AI by what it was for">
          <thead>
            <tr>
              <th>For</th>
              <th>Calls</th>
              <th>Used</th>
              <th>Cost</th>
            </tr>
          </thead>
          <tbody>
            {d.uses.map((u) => (
              <tr key={u.kind}>
                <td className="primary">{useWords(u.kind)}</td>
                <td data-label="Calls">{u.done.toLocaleString("en-NG")}</td>
                <td data-label="Used">{tokens(u.units)}</td>
                <td data-label="Cost">{costWords(u)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {(d.businesses.length > 0 || others.length > 0) && (
        <table className="cards" aria-label="AI by business" style={{ marginTop: 16 }}>
          <thead>
            <tr>
              <th>Business</th>
              <th>Used</th>
              <th>Cost</th>
            </tr>
          </thead>
          <tbody>
            {d.businesses.map((b) => (
              <tr key={b.tenant_id} data-testid="ops-cost-business">
                <td className="primary">{can("business.view") ? <Link to={`/ops/tenants/${b.tenant_id}`}>{b.name}</Link> : b.name}</td>
                <td data-label="Used">{tokens(b.units)}</td>
                <td data-label="Cost">{costWords(b)}</td>
              </tr>
            ))}
            {others.map((x) => (
              <tr key={x.key}>
                <td className="primary">{x.name}</td>
                <td data-label="Used">{tokens(x.c.units)}</td>
                <td data-label="Cost">{costWords(x.c)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {d.business_count > d.businesses.length && <p className="hint">The {d.businesses.length} that used most, of {many(d.business_count, "business", "businesses")}.</p>}
    </section>
  );
}

function PriceForm({ of, d, onDone, onClose }: { of: Priced; d: OpsCosts; onDone: () => void; onClose: () => void }) {
  const now = priceOn(d.prices, of.kind, of.item, of.country, d.today);
  const parts = priceParts(of.kind);
  const [typed, setTyped] = useState<Record<string, string>>(() => Object.fromEntries(parts.map((p) => [p.part, now ? String(now.prices[p.part] ?? "") : ""])));
  const [currency, setCurrency] = useState<string>(now?.currency ?? (of.kind === "ai" || of.kind === "speech" ? "USD" : "NGN"));
  const [from, setFrom] = useState(`${d.month}-01`);
  const [every, setEvery] = useState(!of.country || now?.country === "");
  const [reason, setReason] = useState("");
  const [wrong, setWrong] = useState("");
  const act = useAction();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    const prices: Record<string, number> = {};
    for (const p of parts) {
      const got = readPrice(typed[p.part] ?? "");
      if ("error" in got) return setWrong(got.error);
      prices[p.part] = got.value;
    }
    if (of.kind === "rate" && prices.unit === 0) return setWrong("The rate cannot be 0.");
    setWrong("");
    const country = every ? "" : of.country;
    void act.run(async () => {
      await withStepUp("ops.price.set", [of.kind, of.item, country, from].join("/"), "/costs/prices", { kind: of.kind, item: of.item, country, from, currency: of.kind === "rate" ? "NGN" : currency, prices, reason: reason.trim() });
      toast(of.kind === "rate" ? "The rate is set." : "The price is set.");
      onDone();
    }, false);
  };
  return (
    <form className="card" onSubmit={submit} aria-label={of.kind === "rate" ? "The rate" : "Its price"}>
      <p className="hint">What was used from that day on is counted again at this price. Take it from the provider’s price list or bill.</p>
      {of.kind !== "rate" && (
        <Field label="In">
          <select value={currency} onChange={(e) => setCurrency(e.target.value)}>
            <option value="NGN">Naira</option>
            <option value="USD">US dollars</option>
          </select>
        </Field>
      )}
      {parts.map((p, i) => (
        <Field key={p.part} label={p.label}>
          <input inputMode="decimal" value={typed[p.part] ?? ""} onChange={(e) => setTyped({ ...typed, [p.part]: e.target.value })} autoFocus={i === 0} required />
        </Field>
      ))}
      {of.country && (
        <Field label="For">
          <select value={every ? "" : of.country} onChange={(e) => setEvery(e.target.value === "")}>
            <option value={of.country}>{countryWords(of.country)} only</option>
            <option value="">Every country with no price of its own</option>
          </select>
        </Field>
      )}
      <Field label="From">
        <input type="date" value={from} onChange={(e) => setFrom(e.target.value)} required />
      </Field>
      <Field label="Why" hint="Such as where the price is from. It goes in the record of what staff do.">
        <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
      </Field>
      <ErrorBox error={wrong || act.error} />
      <p className="row">
        <button type="submit" className="primary" disabled={act.busy || !reason.trim() || !from}>
          Set it with passkey
        </button>
        <button type="button" onClick={onClose}>
          Cancel
        </button>
      </p>
    </form>
  );
}

function Prices({ list, manage, onDone }: { list: OpsPrice[]; manage: boolean; onDone: () => void }) {
  if (list.length === 0) return null;
  return (
    <section aria-labelledby="ops-costs-prices">
      <h2 id="ops-costs-prices">Every price given</h2>
      <p className="hint">Each holds until the next begins.</p>
      {list.map((p) => (
        <Given key={`${p.kind}/${p.item}/${p.country}/${p.from}`} p={p} manage={manage} onDone={onDone} />
      ))}
    </section>
  );
}

function Given({ p, manage, onDone }: { p: OpsPrice; manage: boolean; onDone: () => void }) {
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const act = useAction();
  const submit = (e: FormEvent) => {
    e.preventDefault();
    void act.run(async () => {
      await withStepUp("ops.price.set", [p.kind, p.item, p.country, p.from].join("/"), "/costs/prices", { kind: p.kind, item: p.item, country: p.country, from: p.from, currency: p.currency, prices: {}, reason: reason.trim() });
      toast("The price is taken away.");
      onDone();
    }, false);
  };
  return (
    <article className="card" data-testid="ops-price">
      <h3>{p.kind === "rate" ? "One US dollar" : thingWords(p)}</h3>
      <p>
        {priceWords(p)}, from {dayWords(p.from)}
        {byCountry(p.kind) && !p.country && ", for every country with no price of its own"}
      </p>
      {manage && !open && (
        <p>
          <button type="button" onClick={() => setOpen(true)}>
            Take it away
          </button>
        </p>
      )}
      {open && (
        <form onSubmit={submit} aria-label="Take the price away">
          <Field label="Why">
            <input value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} autoFocus />
          </Field>
          <ErrorBox error={act.error} />
          <p className="row">
            <button type="submit" className="danger" disabled={act.busy || !reason.trim()}>
              Take it away with passkey
            </button>
            <button type="button" onClick={() => setOpen(false)}>
              Cancel
            </button>
          </p>
        </form>
      )}
    </article>
  );
}
