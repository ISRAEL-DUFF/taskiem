// What a second person reads before a partner is made or changed.

import type { PartnerMay } from "./client";
import { mayWords } from "./partners";

export type PartnerAsk = PartnerMay & { was?: PartnerMay; off?: boolean };

export function PartnerAsked({ d }: { d: PartnerAsk }) {
  return (
    <>
      <p>
        {!d.was
          ? "It becomes a partner: it may put Taskiem in its own app, and make businesses under it."
          : d.off
            ? "It is a partner again: its partner API and its apps work as before."
            : "What it may do as a partner changes."}
      </p>
      <dl className="kv">
        {mayWords(d, d.was).map((x) => (
          <div key={x.label}>
            <dt>{x.label}</dt>
            <dd>{x.text}</dd>
          </div>
        ))}
      </dl>
      <p>Because:</p>
    </>
  );
}
