// A step whose outcome is unknown, settled by a person: what the steps
// after it read of its answer, and what leaving one out does.

/** A field of a waiting step's answer that later steps read (RunDetail.parked). */
export interface ParkedField {
  name: string;
  title: string;
  type?: string;
  description?: string;
  /** The names of the steps that read it. */
  steps: string[];
}

/** What is still to fill in, and why it matters, a sentence for each field. */
export function missingReads(reads: ParkedField[], given: Record<string, unknown>): string[] {
  return reads
    .filter((f) => given[f.name] === undefined || given[f.name] === "")
    .map((f) => {
      const [first, ...more] = f.steps.map((s) => `“${s}”`);
      if (!first) return `${f.title} is empty. What this workflow gives back uses it.`;
      const by = more.length === 0 ? first : `${[first, ...more.slice(0, -1)].join(", ")} and ${more[more.length - 1] ?? ""}`;
      return `${f.title} is empty. ${by} ${more.length === 0 ? "uses" : "use"} it, and can go wrong without it.`;
    });
}
