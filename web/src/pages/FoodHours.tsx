// A Food front's own opening hours (shopping plan F10): its page is open
// and closed by them, and while it is closed its orders are made when it
// opens. Left unset, the front keeps the business's hours.

import { useState } from "react";
import { patch } from "../api";
import { ErrorBox, useAction } from "../ui";
import type { FoodSettings, Front } from "../lib/fronts";
import { hoursErrors, hoursFromForm, hoursToForm } from "../lib/storefront";
import { HoursEditor } from "./Storefront";

export function FoodHoursCard({ front, onSaved }: { front: Front; onSaved: () => void }) {
  const saved = (front.settings as FoodSettings | null | undefined)?.hours ?? null;
  const [own, setOwn] = useState(saved !== null);
  const [form, setForm] = useState(() => hoursToForm(saved));
  const act = useAction();
  const problems = own ? hoursErrors(form) : [];
  return (
    <section className="card" aria-labelledby="food-hours">
      <h2 id="food-hours" style={{ marginTop: 0 }}>
        Opening hours
      </h2>
      <p className="hint">
        When this page takes orders to make. Outside them it shows Closed now, and orders sent then are made when it opens.
      </p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void act.run(
            async () => (await patch(`/v1/storefront/fronts/${front.id}`, { settings: own ? { hours: hoursFromForm(form) } : {} }), onSaved()),
            "Saved",
          );
        }}
      >
        <label className="choice">
          <input type="checkbox" checked={own} onChange={(e) => setOwn(e.target.checked)} /> Its own hours, not the business's
        </label>
        {own && <HoursEditor value={form} onChange={setForm} />}
        {problems.map((p) => (
          <p key={p.day} className="error-text">
            {p.message}
          </p>
        ))}
        <ErrorBox error={act.error} />
        <div className="toolbar">
          <button type="submit" className="primary" disabled={act.busy || problems.length > 0}>
            Save the hours
          </button>
        </div>
      </form>
    </section>
  );
}
