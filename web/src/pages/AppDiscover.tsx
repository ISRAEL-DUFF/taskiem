import { useState } from "react";
import { get, post, put } from "../api";
import { Icon } from "../icons";
import type { BizApp } from "../lib/appmaker";
import { exampleSays, EXAMPLES_MAX, LINE_MAX, listingStands, searchWords, ticksAfter, type AppListing } from "../lib/discoverapps";
import { ErrorBox, Field, Skeleton, useAction, useLoad } from "../ui";
import { AppExamples, AppTop } from "./DiscoverApps";

// Your app → In Discover (docs/spec/business-apps.md §6.10): whether people
// who do not know the business yet can find its app, what they read of it,
// and examples of its cards. Taskiem's people look at it before anyone sees it.

export function DiscoverListingTab({ a, onTouched, onClean }: { a: BizApp; onTouched: () => void; onClean: () => void }) {
  const got = useLoad(() => get<AppListing>("/v1/app/listing"), []);
  const [now, setNow] = useState<AppListing>();
  const l = now ?? got.data;
  if (a.status === "closed") return <p className="hint">This app is closed, so it is not in Discover.</p>;
  if (!l) return got.error ? <ErrorBox error={got.error} /> : <Skeleton rows={5} />;
  return <Listing a={a} l={l} onNow={setNow} onTouched={onTouched} onClean={onClean} />;
}

function Listing({ a, l, onNow, onTouched, onClean }: { a: BizApp; l: AppListing; onNow: (l: AppListing) => void; onTouched: () => void; onClean: () => void }) {
  const [kind, setKind] = useState(l.draft.kind);
  const [line, setLine] = useState(l.draft.line);
  const [words, setWords] = useState(l.draft.words.join(", "));
  const [shown, setShown] = useState(l.draft.shown);
  const [dirty, setDirty] = useState(false);
  const act = useAction();
  const may = l.can_publish;
  const touch = () => (setDirty(true), onTouched());
  const took = (n: AppListing, mine: boolean) => {
    onNow(n);
    if (!mine) return setShown((now) => ticksAfter(now, l.draft.shown, n));
    setShown(n.draft.shown);
    setKind(n.draft.kind);
    setLine(n.draft.line);
    setWords(n.draft.words.join(", "));
    setDirty(false);
    onClean();
  };
  const save = (on: boolean, send: boolean, done: string) =>
    void act.run(async () => took(await put<AppListing>("/v1/app/listing", { on, kind, line, words: searchWords(words), shown, send }), true), done);
  const examples = () => void act.run(async () => took(await post<AppListing>("/v1/app/listing/examples"), false), "Examples made");
  const stands = listingStands(l);
  const name = a.live?.name ?? a.document?.name ?? "";
  const chosen = l.examples.filter((e) => shown.includes(e.command));
  const canSend = may && l.on && l.app_live && (dirty || l.changed);
  return (
    <div className="am-two">
      <div className="am-main">
        <label className="am-switch am-disc-on">
          <span>
            <strong>In Discover</strong>
            <span className="ba-row-sub">People who do not know you yet can find your app.</span>
          </span>
          <input
            type="checkbox"
            role="switch"
            aria-label="In Discover"
            checked={l.on}
            disabled={act.busy || !may}
            onChange={(e) => save(e.target.checked, false, e.target.checked ? "On" : "Out of Discover")}
          />
        </label>
        {stands && (
          <div className={`am-note${stands.bad ? " bad" : ""}`} role="status">
            <Icon name={stands.bad ? "warn" : l.waiting ? "clock" : "info"} />
            <p>{stands.words}</p>
          </div>
        )}
        <ErrorBox error={act.error} />
        <fieldset className="am-kinds">
          <legend>Kind</legend>
          <div className="am-chips">
            {l.kinds.map((k) => (
              <button key={k.key} type="button" aria-pressed={kind === k.key} disabled={!may} onClick={() => (setKind(k.key), touch())}>
                {k.name}
              </button>
            ))}
          </div>
        </fieldset>
        <Field label="One line about it" hint={`Up to ${LINE_MAX} letters.`}>
          <input value={line} maxLength={LINE_MAX} disabled={!may} onChange={(e) => (setLine(e.target.value), touch())} />
        </Field>
        <Field label="Words people may search" hint="With a comma between them.">
          <input value={words} maxLength={400} disabled={!may} placeholder="save money, ajo, esusu" onChange={(e) => (setWords(e.target.value), touch())} />
        </Field>
        <section aria-labelledby="am-ex-h">
          <h2 id="am-ex-h">Examples to show</h2>
          {l.can_example ? (
            <p className="hint">Your system’s test address answers a made-up customer, so give it made-up figures. No customer’s details.</p>
          ) : (
            <p className="hint">Examples are made from commands your own system answers at once, and your app has none. It can be in Discover without them.</p>
          )}
          {l.examples.length > 0 && (
            <ul className="am-examples">
              {l.examples.map((e) => {
                const on = shown.includes(e.command);
                return (
                  <li key={e.command}>
                    <label>
                      <input
                        type="checkbox"
                        checked={on}
                        disabled={!may || (!on && shown.length >= EXAMPLES_MAX)}
                        onChange={() => (setShown(on ? shown.filter((x) => x !== e.command) : [...shown, e.command]), touch())}
                      />
                      <span>
                        <strong>{e.title}</strong>
                        <span className="ba-row-sub">{exampleSays(e)}</span>
                      </span>
                    </label>
                  </li>
                );
              })}
            </ul>
          )}
          {l.can_example && (
            <button type="button" className={l.examples.length > 0 ? "link" : ""} disabled={!may || act.busy} onClick={examples} data-testid="app-examples">
              {act.busy ? "One moment…" : l.examples.length > 0 ? "Make them again" : "Make examples"}
            </button>
          )}
        </section>
        <div className="row-actions">
          <button type="button" className="primary" disabled={!canSend || act.busy} onClick={() => save(true, true, "Sent to Taskiem to look at")} data-testid="app-listing-send">
            Send to be looked at
          </button>
          {dirty && (
            <button type="button" disabled={act.busy} onClick={() => save(l.on, false, "Saved")}>
              Save for later
            </button>
          )}
        </div>
        <p className="hint">{!may ? "Only someone who may publish the app can change this." : !l.on ? "Turn on In Discover to send it." : "Taskiem looks at it before people see it."}</p>
      </div>
      <section className="am-disc-see" aria-labelledby="am-see-h">
        <h2 id="am-see-h">What people will see</h2>
        <div className="am-disc-card" data-testid="app-listing-preview">
          <AppTop name={name} colour={a.document?.colour ?? ""} line={line || a.document?.about || ""} checked={!!a.checked_as} />
          <AppExamples name={name} examples={chosen} />
          <span className="am-disc-add" aria-hidden="true">
            Add {name}
          </span>
        </div>
      </section>
    </div>
  );
}
