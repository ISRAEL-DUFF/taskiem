// What an Owner of ours reads before agreeing to a new owner of a business:
// apart from Owners.tsx, which needs Requests.tsx.

export const OWNER_PROOFS: Record<string, string> = {
  registration: "The business’s registration papers name them",
  lost: "Paper that the owner died, or the owner’s own letter handing it over",
  id: "A government ID in their name, shown on a video call",
  members: "Others who work there say so, from their own accounts",
  bank: "They can sign for the bank account it is paid into",
  history: "What only they would know of how it uses Taskiem",
};

export function OwnerAsked({ d }: { d: Record<string, unknown> }) {
  return (
    <>
      <p>
        <strong>{String(d.shown)}</strong> becomes an owner of it after 72 hours, unless one of its owners uses Taskiem again before then. Its present owners stay owners.
      </p>
      <p>How they proved they may speak for it:</p>
      <ul>
        {((d.proofs ?? []) as string[]).map((p) => (
          <li key={p}>{OWNER_PROOFS[p] ?? p}</li>
        ))}
      </ul>
    </>
  );
}
