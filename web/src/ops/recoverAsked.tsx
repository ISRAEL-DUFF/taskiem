// What an Owner reads before agreeing to recover an account: apart from
// Recovery.tsx, which needs Requests.tsx.

import { showPhone } from "../lib/phone";

export const PROOFS: Record<string, string> = {
  id: "A government ID in their name, shown on a video call",
  history: "What only they would know: when they joined, whom they dealt with",
  email: "They wrote from the account’s confirmed email",
  business: "Another owner of their business says it is them",
  number: "The phone network’s paper that the account’s number is theirs",
  bank: "A bank account in their name that the account pays out to",
};

export function RecoverAsked({ d }: { d: Record<string, unknown> }) {
  const proofs = (d.proofs ?? []) as string[];
  const held = ((d.businesses ?? []) as string[]).length;
  return (
    <>
      <p>
        It opens with the number <strong>{showPhone(String(d.number))}</strong> after 72 hours, unless {d.email_only ? "whoever opens their email" : "any contact of theirs"} stops it.{" "}
        {d.keep_email ? "Their email stays on it." : "No email stays on it."}
        {held > 0 && ` Payments out of ${held === 1 ? "one business" : `${held} businesses`} of theirs stop meanwhile.`}
      </p>
      <p>How they proved who they are:</p>
      <ul>
        {proofs.map((p) => (
          <li key={p}>{PROOFS[p] ?? p}</li>
        ))}
      </ul>
    </>
  );
}
