// An item's groups of choices, on its form (shopping plan P7): a size the
// customer picks one of, or extras they may take several of, up to a
// number, or none; each choice with what it adds to the price.

import type { ReactNode } from "react";
import { KitField } from "../kit";
import { Field } from "../ui";
import { MAX_OPTION_CHOICES, MAX_OPTION_GROUPS, type OptionForm } from "../lib/fronts";

/** A field of the editor: the chat's look in a chat's form. */
function F({ kit, label, children }: { kit: boolean; label: string; children: ReactNode }) {
  return kit ? <KitField label={label}>{children}</KitField> : <Field label={label}>{children}</Field>;
}

/** [kit]: in a chat's form, in the chat's look (KitField, its round
 * buttons, Add choices as a row as the form's other rows), as the app's
 * product form has it; else the owner pages' fields. */
export function OptionsEditor({ value, onChange, kit = false }: { value: OptionForm[]; onChange: (v: OptionForm[]) => void; kit?: boolean }) {
  const btn = kit ? "tk-btn soft" : undefined;
  const addGroup = () => onChange([...value, { name: "", pick: "one", most: "", choices: [{ name: "", price: "" }] }]);
  const setGroup = (i: number, g: Partial<OptionForm>) => onChange(value.map((x, j) => (j === i ? { ...x, ...g } : x)));
  const setChoice = (i: number, c: number, patch: Partial<OptionForm["choices"][number]>) =>
    setGroup(i, { choices: (value[i]?.choices ?? []).map((x, j) => (j === c ? { ...x, ...patch } : x)) });
  return (
    <fieldset className={kit ? "sf-options kit" : "sf-options"}>
      <legend className={kit && value.length === 0 ? "sr-only" : undefined}>Choices</legend>
      {!kit && <p className="hint">Optional: a size to pick, or extras such as Plantain and Egg. What a choice adds is added to the price.</p>}
      {value.map((g, i) => {
        // The group's name, so each field is heard in its group ("Choice
        // 1, Extras"), as the app says it.
        const named = g.name.trim() || `Group ${i + 1}`;
        return (
        <div className="sf-option-group" key={i} role="group" aria-label={named}>
          <F kit={kit} label={`Group ${i + 1}`}>
            <input value={g.name} maxLength={40} placeholder="Size, or Extras" onChange={(e) => setGroup(i, { name: e.target.value })} />
          </F>
          <F kit={kit} label="Customers choose">
            <select value={g.pick} onChange={(e) => setGroup(i, { pick: e.target.value as OptionForm["pick"] })}>
              <option value="one">One of them</option>
              <option value="any">Any number, or none</option>
              <option value="most">Up to a number, or none</option>
            </select>
          </F>
          {g.pick === "most" && (
            <F kit={kit} label="Up to">
              <input value={g.most} inputMode="numeric" maxLength={2} placeholder="2" onChange={(e) => setGroup(i, { most: e.target.value })} />
            </F>
          )}
          {g.choices.map((c, j) => (
            <div className="sf-option-choice" key={j}>
              <F kit={kit} label={`Choice ${j + 1}`}>
                <input value={c.name} maxLength={40} onChange={(e) => setChoice(i, j, { name: e.target.value })} />
              </F>
              <F kit={kit} label="Adds (₦)">
                <input value={c.price} inputMode="decimal" placeholder="0" onChange={(e) => setChoice(i, j, { price: e.target.value })} />
              </F>
              <button
                type="button"
                className={kit ? "tk-btn ghost" : undefined}
                aria-label={`Remove ${c.name || `choice ${j + 1}`} from ${named}`}
                onClick={() => setGroup(i, { choices: g.choices.filter((_, k) => k !== j) })}
              >
                Remove
              </button>
            </div>
          ))}
          <div className={kit ? "tk-option-acts" : "toolbar"}>
            {g.choices.length < MAX_OPTION_CHOICES && (
              <button type="button" className={btn} aria-label={`Add a choice to ${named}`} onClick={() => setGroup(i, { choices: [...g.choices, { name: "", price: "" }] })}>
                Add a choice
              </button>
            )}
            <button type="button" className={kit ? "tk-btn ghost tk-danger" : undefined} onClick={() => onChange(value.filter((_, k) => k !== i))}>
              Remove {g.name.trim() || `group ${i + 1}`}
            </button>
          </div>
        </div>
        );
      })}
      {value.length < MAX_OPTION_GROUPS &&
        (kit ? (
          <div className="tk-form-row">
            <span>
              <span className="tk-form-row-title">{value.length === 0 ? "Choices" : "Another group of choices"}</span>
              <span className="tk-form-row-sub">A size, or extras that add to the price</span>
            </span>
            <button type="button" className="tk-btn soft" onClick={addGroup}>
              {value.length === 0 ? "Add choices" : "Add"}
              <span className="sr-only">{value.length === 0 ? "" : " another group of choices"}</span>
            </button>
          </div>
        ) : (
          <button type="button" onClick={addGroup}>
            Add a group of choices
          </button>
        ))}
    </fieldset>
  );
}
