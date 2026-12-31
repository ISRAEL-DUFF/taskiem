// Jump to a page by its name, from anywhere (Ctrl+K, or ⌘K on a Mac).

import { useEffect, useId, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { Icon } from "../icons";
import { useFocusTrap } from "../ui";
import { useCan } from "./can";
import { menuFor } from "./menu";
import { findPages } from "./jump";

export function Jump({ can: held, onClose }: { can: readonly string[]; onClose: () => void }) {
  const box = useRef<HTMLDivElement>(null);
  const list = useRef<HTMLUListElement>(null);
  const id = useId();
  const go = useNavigate();
  const can = useCan();
  const [q, setQ] = useState("");
  const [at, setAt] = useState(0);
  useFocusTrap(box, true, onClose);
  const found = findPages(menuFor(held), q).map((p) => ({ key: p.path, to: p.path, icon: p.icon, text: p.label, sub: p.group as string }));
  const name = q.trim();
  if (name && can("business.view")) found.push({ key: "business", to: `/ops/tenants?q=${encodeURIComponent(name)}`, icon: "search", text: `Find a business called “${name}”`, sub: "All businesses" });
  const on = Math.min(at, found.length - 1);
  useEffect(() => {
    list.current?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: "nearest" });
  }, [on]);
  const open = (to: string | undefined) => {
    if (!to) return;
    onClose();
    void go(to);
  };
  return (
    <div className="jump-veil" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className="jump" role="dialog" aria-modal="true" aria-label="Jump to a page" tabIndex={-1} ref={box}>
        <div className="jump-field">
          <Icon name="search" />
          <input
            autoFocus
            role="combobox"
            aria-expanded="true"
            aria-controls={id}
            aria-activedescendant={found[on] && `${id}-${on}`}
            aria-label="Page or business"
            placeholder="Where to?"
            autoComplete="off"
            value={q}
            onChange={(e) => (setQ(e.target.value), setAt(0))}
            onKeyDown={(e) => {
              if (e.key === "ArrowDown" || e.key === "ArrowUp") {
                e.preventDefault();
                if (found.length) setAt((on + (e.key === "ArrowDown" ? 1 : -1) + found.length) % found.length);
              } else if (e.key === "Enter") {
                e.preventDefault();
                open(found[on]?.to);
              }
            }}
          />
        </div>
        {found.length === 0 && <p className="hint jump-none">No page is called that.</p>}
        <ul id={id} role="listbox" aria-label="Pages" ref={list}>
          {found.map((f, i) => (
            <li key={f.key} id={`${id}-${i}`} role="option" aria-selected={i === on} onPointerMove={() => setAt(i)} onClick={() => open(f.to)}>
              <Icon name={f.icon} />
              <span>{f.text}</span>
              <small>{f.sub}</small>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}
