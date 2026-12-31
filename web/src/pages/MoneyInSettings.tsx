// Money > Settings > Money that is not for an invoice
// (docs/spec/money-in-not-for-an-invoice.md §8.4, phase 4): Recognise my own
// money, our own accounts, the payers we always treat the same way, and
// the business's own words. Everyone who may read invoices sees it; owners
// change the switch, the accounts and the rules; those who manage invoices
// hide words.

import { useState } from "react";
import { Link } from "react-router-dom";
import { del, get, put } from "../api";
import { useAuth } from "../auth";
import { useConfirm } from "./ConfirmSheet";
import { refusedPlainly } from "../lib/moneyIn";
import {
  OWN_ACCOUNTS_PATH,
  SETTINGS_PATH,
  WORDS_PATH,
  accountLine,
  isOwner,
  markedLine,
  oursLine,
  ownAccountPath,
  recogniseAccess,
  recogniseHint,
  ruleBy,
  ruleMade,
  rulePayer,
  rulesPath,
  rulesShown,
  stopRulePath,
  stoppedLine,
  timesWords,
  usesWords,
  wordsRequest,
  type InRule,
  type InWord,
  type OwnAccounts,
  type RecogniseSettings,
} from "../lib/moneyRecognise";
import { EmptyState, ErrorBox, Field, Items, PageHeader, Row, Skeleton, useAction, useLoad } from "../ui";
import { koboInput, toKobo } from "../lib/invoices";
import { showMatchedWords } from "../lib/moneyincard";
import { MoneyTabs } from "./Money";
import { useMemberNames } from "./MoneyIn";
import { AccountantSettings } from "./MoneyAccountant";

export function MoneyInSettings() {
  const { can, me } = useAuth();
  const access = recogniseAccess(can, isOwner(me?.roles));
  return (
    <>
      <PageHeader
        title="Money that is not for an invoice"
        description="How Taskiem recognises money that is not for an invoice: your own money, your own accounts, and payers you said to always treat the same way."
      />
      <MoneyTabs />
      <div className="money-settings desk-columns">
        {!access.change && (
          <p className="notice" data-testid="owners-change">
            Only an owner can change what Taskiem recognises on its own.
          </p>
        )}
        <MoneyInChat change={access.change} />
        <RecogniseSwitch change={access.change} />
        <OurAccounts change={access.change} />
        <PayerRules change={access.change} reveal={access.reveal} />
        <OwnWords manage={access.words} />
        <AccountantSettings />
      </div>
    </>
  );
}

/** Money in the Taskiem chat: money that needs an answer always shows;
 * money that matched by itself shows from the amount an owner sets. */
function MoneyInChat({ change }: { change: boolean }) {
  const r = useLoad(() => get<RecogniseSettings>(SETTINGS_PATH), []);
  const act = useAction();
  const [typed, setTyped] = useState<string>();
  const from = r.data?.show_matched_from_kobo;
  const text = typed ?? (from === undefined ? "" : koboInput(from));
  const kobo = toKobo(text);
  const ok = kobo !== undefined && !Number.isNaN(kobo) && kobo >= 0;
  return (
    <section className="card" aria-labelledby="money-in-chat-h" data-testid="money-in-chat">
      <h2 id="money-in-chat-h">Money in the chat</h2>
      <ErrorBox error={r.error} />
      {from === undefined && !r.error && <Skeleton rows={1} label="Loading…" />}
      {from !== undefined && (
        <>
          <p data-testid="money-in-chat-now">{showMatchedWords(from)}</p>
          {change && (
            <form
              className="money-in-chat-form"
              onSubmit={(e) => {
                e.preventDefault();
                if (!ok) return;
                void act
                  .run(async () => {
                    await refusedPlainly(put<RecogniseSettings>(SETTINGS_PATH, { show_matched_from_kobo: kobo }));
                    setTyped(undefined);
                    r.reload();
                  }, "Saved")
                  .then(() => undefined);
              }}
            >
              <Field label="Show money that matched by itself from (₦)">
                <input
                  inputMode="decimal"
                  value={text}
                  data-testid="money-in-chat-from"
                  onChange={(e) => setTyped(e.target.value)}
                />
              </Field>
              <button type="submit" className="btn" disabled={act.busy || !ok || kobo === from}>
                Save
              </button>
            </form>
          )}
          <p className="hint">Money that needs your answer always shows.</p>
        </>
      )}
      <ErrorBox error={act.error} />
    </section>
  );
}

function RecogniseSwitch({ change }: { change: boolean }) {
  const r = useLoad(() => get<RecogniseSettings>(SETTINGS_PATH), []);
  const act = useAction();
  const [on, setOn] = useState<boolean>();
  const value = on ?? r.data?.recognise;
  return (
    <section className="card" aria-labelledby="recognise-h" data-testid="recognise">
      <h2 id="recognise-h">Recognise my own money</h2>
      <ErrorBox error={r.error} />
      {value === undefined && !r.error && <Skeleton rows={1} label="Loading…" />}
      {value !== undefined && (
        <>
          {change ? (
            <label className="switch-line">
              <input
                type="checkbox"
                role="switch"
                checked={value}
                disabled={act.busy}
                aria-describedby="recognise-hint"
                data-testid="recognise-switch"
                onChange={(e) => {
                  const next = e.target.checked;
                  const was = value;
                  // Shown at once; put back when the server refuses.
                  setOn(next);
                  void act
                    .run(async () => {
                      const got = await refusedPlainly(put<RecogniseSettings>(SETTINGS_PATH, { recognise: next }));
                      setOn(got.recognise);
                    }, next ? "Taskiem recognises your own money again." : "Taskiem no longer recognises money on its own.")
                    .then((ok) => {
                      if (!ok) setOn(was);
                    });
                }}
              />
              <span>Recognise my own money: {value ? "On" : "Off"}</span>
            </label>
          ) : (
            <p>
              <span className={value ? "badge sf-status ok" : "badge sf-status muted"} data-testid="recognise-state">
                {value ? "On" : "Off"}
              </span>
            </p>
          )}
          <p className="hint" id="recognise-hint">
            {recogniseHint(value)}
          </p>
        </>
      )}
      <ErrorBox error={act.error} />
    </section>
  );
}

function OurAccounts({ change }: { change: boolean }) {
  const r = useLoad(() => get<OwnAccounts>(OWN_ACCOUNTS_PATH), []);
  const { names, me } = useMemberNames();
  const act = useAction();
  // A switch moved, shown at once until the list is read again.
  const [moved, setMoved] = useState<Record<string, boolean>>({});
  const accounts = (r.data?.accounts ?? []).map((a) => ({ ...a, ours: moved[a.id] ?? a.ours }));
  return (
    <section className="card" aria-labelledby="our-accounts-h" data-testid="our-accounts">
      <h2 id="our-accounts-h">Our accounts</h2>
      <p className="hint">Money from these is recognised as from our own account, not as income.</p>
      <ErrorBox error={r.error} />
      {!r.data && !r.error && <Skeleton rows={2} label="Loading your accounts…" />}
      {r.data && (
        <Items label="Our accounts">
          {r.data.withdrawal ? (
            <Row
              icon="money"
              tone="ok"
              title="The account you withdraw to"
              side={<span className="badge sf-status ok">Ours</span>}
              sub={<span className="sub">{accountLine(r.data.withdrawal)} · always ours</span>}
              testid="withdrawal-account"
            />
          ) : (
            <Row icon="money" tone="muted" title="The account you withdraw to" sub={<span className="sub">None set yet</span>} testid="withdrawal-account" />
          )}
          {accounts.map((a) => (
            <Row
              key={a.id}
              icon="money"
              tone={a.ours ? "ok" : "muted"}
              title={a.title || a.name}
              side={!change ? <span className={a.ours ? "badge sf-status ok" : "badge sf-status muted"}>{a.ours ? "Ours" : "Not ours"}</span> : undefined}
              sub={
                <span className="sub">
                  {accountLine(a)}
                  <br />
                  {markedLine(a, names, me)}
                </span>
              }
              testid="own-account"
            >
              {change && (
                <label className="switch-line">
                  <input
                    type="checkbox"
                    role="switch"
                    checked={a.ours}
                    disabled={act.busy}
                    aria-label={`This is our account: ${a.title || a.name}`}
                    onChange={(e) => {
                      const ours = e.target.checked;
                      setMoved((m) => ({ ...m, [a.id]: ours }));
                      void act
                        .run(async () => {
                          await refusedPlainly(put(ownAccountPath(a.id), { ours }));
                          r.reload();
                        }, oursLine(a, ours))
                        .then((ok) => {
                          if (!ok)
                            setMoved((m) => Object.fromEntries(Object.entries(m).filter(([k]) => k !== a.id)));
                        });
                    }}
                  />
                  <span>This is our account</span>
                </label>
              )}
            </Row>
          ))}
        </Items>
      )}
      {r.data && accounts.length === 0 && <p className="hint">No bank accounts saved yet.</p>}
      <p>
        <Link to="/settings/saved">Save another bank account</Link>
      </p>
      <ErrorBox error={act.error} />
    </section>
  );
}

function PayerRules({ change, reveal: mayReveal }: { change: boolean; reveal: boolean }) {
  const [stopped, setStopped] = useState(false);
  const [reveal, setReveal] = useState(false);
  const r = useLoad(() => get<{ rules: InRule[] | null; revealed: boolean }>(rulesPath({ stopped, reveal })), [stopped, reveal]);
  const { names, me } = useMemberNames();
  const act = useAction();
  const { confirm, node } = useConfirm();
  const rules = rulesShown(r.data?.rules, stopped);
  return (
    <section className="card" aria-labelledby="payer-rules-h" data-testid="payer-rules">
      {node}
      <div className="money-settings-head">
        <h2 id="payer-rules-h">Payers we always treat the same way</h2>
        <div className="toggles">
          <label className="switch-line">
            <input type="checkbox" checked={stopped} onChange={(e) => setStopped(e.target.checked)} data-testid="show-stopped" />
            <span>Show stopped</span>
          </label>
          {mayReveal && (
            <label className="switch-line">
              <input type="checkbox" checked={reveal} onChange={(e) => setReveal(e.target.checked)} />
              <span>Show payers' names</span>
            </label>
          )}
        </div>
      </div>
      <p className="hint">Made when an owner ticks Always on Not for an invoice. Taskiem marks the payer's next money the same way on its own.</p>
      <ErrorBox error={r.error} />
      {!r.data && !r.error && <Skeleton rows={2} label="Loading payers…" />}
      {r.data && rules.length === 0 && <EmptyState icon="tag">{stopped ? "No payers yet." : "No payers yet. Tick Always when you say what a payment was."}</EmptyState>}
      {rules.length > 0 && (
        <Items label="Payers we always treat the same way">
          {rules.map((x) => (
            <Row
              key={x.id}
              icon="tag"
              tone={x.stopped_at ? "muted" : "ok"}
              title={x.stopped_at ? <s>{x.what_it_was}</s> : x.what_it_was}
              side={x.stopped_at ? <span className="badge sf-status muted">Stopped</span> : undefined}
              sub={
                <span className="sub">
                  {rulePayer(x)} · {ruleBy(x)}
                  <br />
                  {timesWords(x.times)}
                  <br />
                  {ruleMade(x, names, me)}
                </span>
              }
              testid="payer-rule"
              attrs={{ "data-state": x.stopped_at ? "stopped" : "open" }}
            >
              {change && !x.stopped_at && (
                <button
                  type="button"
                  disabled={act.busy}
                  aria-label={`Stop: ${x.what_it_was}, ${rulePayer(x)}`}
                  onClick={() =>
                    void (async () =>
                      (await confirm({
                        title: "Stop this rule?",
                        body: `Money from ${rulePayer(x)} is no longer marked as ${x.what_it_was} on its own. What was marked already stays. To start it again, tick Always on their next payment.`,
                        ok: "Stop",
                        cancel: "Keep it",
                      })) &&
                      act.run(async () => {
                        await refusedPlainly(del(stopRulePath(x.id)));
                        r.reload();
                      }, stoppedLine(x)))()
                  }
                >
                  Stop
                </button>
              )}
            </Row>
          ))}
        </Items>
      )}
      <ErrorBox error={act.error} />
    </section>
  );
}

function OwnWords({ manage }: { manage: boolean }) {
  const r = useLoad(() => get<{ words: InWord[] | null }>(WORDS_PATH), []);
  const act = useAction();
  const words = r.data?.words ?? [];
  return (
    <section className="card" aria-labelledby="own-words-h" data-testid="own-words">
      <h2 id="own-words-h">Your own words</h2>
      <p className="hint">What you typed for Other, offered again as quick choices. Hide words you no longer want offered.</p>
      <ErrorBox error={r.error} />
      {!r.data && !r.error && <Skeleton rows={2} label="Loading your words…" />}
      {r.data && words.length === 0 && <EmptyState icon="note">No words yet. They are kept when you choose Other and type what money was.</EmptyState>}
      {words.length > 0 && (
        <Items label="Your own words">
          {words.map((w) => (
            <Row
              key={w.words}
              icon="note"
              tone={w.hidden ? "muted" : undefined}
              title={w.words}
              side={w.hidden ? <span className="badge sf-status muted">Hidden</span> : undefined}
              sub={<span className="sub">{usesWords(w.uses)}</span>}
              testid="own-word"
              attrs={{ "data-hidden": String(w.hidden) }}
            >
              {manage && (
                <button
                  type="button"
                  disabled={act.busy}
                  aria-label={`${w.hidden ? "Show" : "Hide"}: ${w.words}`}
                  onClick={() =>
                    void act.run(async () => {
                      await refusedPlainly(put(WORDS_PATH, wordsRequest(w, !w.hidden)));
                      r.reload();
                    }, w.hidden ? `${w.words} is offered again.` : `${w.words} is no longer offered.`)
                  }
                >
                  {w.hidden ? "Show" : "Hide"}
                </button>
              )}
            </Row>
          ))}
        </Items>
      )}
      <ErrorBox error={act.error} />
    </section>
  );
}
