// An amount typed in naira and kept in kobo (lib/kobo.ts), read back as it
// will be used: "₦4,500".
import { useState } from "react";
import { koboInput, naira } from "../lib/invoices";
import { typedKobo } from "../lib/kobo";

export function NairaBox({ label, value, onChange }: { label: string; value: number | undefined; onChange: (kobo: number | undefined) => void }) {
  const shown = value === undefined ? "" : koboInput(value);
  const [text, setText] = useState(shown);
  // The text as typed ("4,500.") while it still says the value kept.
  const kept = typedKobo(text);
  const typing = kept === value || (kept === "bad" && value === undefined);
  const now = typing ? text : shown;
  return (
    <>
      <span className="money-input">
        <span aria-hidden="true">₦</span>
        <input
          type="text"
          inputMode="decimal"
          autoComplete="off"
          aria-label={label}
          placeholder="e.g. 4,500"
          value={now}
          onChange={(e) => {
            setText(e.target.value);
            const k = typedKobo(e.target.value);
            onChange(k === "bad" ? undefined : k);
          }}
        />
      </span>
      {typing && kept === "bad" ? (
        <div className="error" role="alert">
          Type an amount in naira, like 4,500 or 4,500.50.
        </div>
      ) : (
        value !== undefined && <div className="hint">{naira(value)}</div>
      )}
    </>
  );
}
