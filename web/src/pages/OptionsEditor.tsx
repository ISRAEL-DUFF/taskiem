// An item's groups of choices, on its form (shopping plan P7): a size the
// customer picks one of, or extras they may take several of, up to a
// number, or none; each choice with what it adds to the price.

import { Field } from "../ui";
import { MAX_OPTION_CHOICES, MAX_OPTION_GROUPS, type OptionForm } from "../lib/fronts";

export function OptionsEditor({ value, onChange }: { value: OptionForm[]; onChange: (v: OptionForm[]) => void }) {
  const setGroup = (i: number, g: Partial<OptionForm>) => onChange(value.map((x, j) => (j === i ? { ...x, ...g } : x)));
  const setChoice = (i: number, c: number, patch: Partial<OptionForm["choices"][number]>) =>
    setGroup(i, { choices: (value[i]?.choices ?? []).map((x, j) => (j === c ? { ...x, ...patch } : x)) });
  return (
    <fieldset className="sf-options">
      <legend>Choices</legend>
      <p className="hint">Optional: a size to pick, or extras such as Plantain and Egg. What a choice adds is added to the price.</p>
      {value.map((g, i) => {
        // The group's name, so each field is heard in its group ("Choice
        // 1, Extras"), as the app says it.
        const named = g.name.trim() || `Group ${i + 1}`;
        return (
        <div className="sf-option-group" key={i} role="group" aria-label={named}>
          <Field label={`Group ${i + 1}`}>
            <input value={g.name} maxLength={40} placeholder="Size, or Extras" onChange={(e) => setGroup(i, { name: e.target.value })} />
          </Field>
          <Field label="Customers choose">
            <select value={g.pick} onChange={(e) => setGroup(i, { pick: e.target.value as OptionForm["pick"] })}>
              <option value="one">One of them</option>
              <option value="any">Any number, or none</option>
              <option value="most">Up to a number, or none</option>
            </select>
          </Field>
          {g.pick === "most" && (
            <Field label="Up to">
              <input value={g.most} inputMode="numeric" maxLength={2} placeholder="2" onChange={(e) => setGroup(i, { most: e.target.value })} />
            </Field>
          )}
          {g.choices.map((c, j) => (
            <div className="sf-option-choice" key={j}>
              <Field label={`Choice ${j + 1}`}>
                <input value={c.name} maxLength={40} onChange={(e) => setChoice(i, j, { name: e.target.value })} />
              </Field>
              <Field label="Adds (₦)">
                <input value={c.price} inputMode="decimal" placeholder="0" onChange={(e) => setChoice(i, j, { price: e.target.value })} />
              </Field>
              <button
                type="button"
                aria-label={`Remove ${c.name || `choice ${j + 1}`} from ${named}`}
                onClick={() => setGroup(i, { choices: g.choices.filter((_, k) => k !== j) })}
              >
                Remove
              </button>
            </div>
          ))}
          <div className="toolbar">
            {g.choices.length < MAX_OPTION_CHOICES && (
              <button type="button" aria-label={`Add a choice to ${named}`} onClick={() => setGroup(i, { choices: [...g.choices, { name: "", price: "" }] })}>
                Add a choice
              </button>
            )}
            <button type="button" onClick={() => onChange(value.filter((_, k) => k !== i))}>
              Remove {g.name.trim() || `group ${i + 1}`}
            </button>
          </div>
        </div>
        );
      })}
      {value.length < MAX_OPTION_GROUPS && (
        <button type="button" onClick={() => onChange([...value, { name: "", pick: "one", most: "", choices: [{ name: "", price: "" }] }])}>
          Add a group of choices
        </button>
      )}
    </fieldset>
  );
}
