import { useState } from "react";
import { del, get, post, put } from "../api";
import { useAuth } from "../auth";
import { canSubmit, metaLine, statusWords, summaryLine, type TemplatesView, type TemplateView } from "../lib/whatsappTemplates";
import { ErrorBox, Field, fmtTime, useAction, useLoad, PasswordInput } from "../ui";

interface NumberView {
  connected: boolean;
  phone_number_id?: string;
  waba_id?: string;
  display_number?: string;
  own_app: boolean;
  status?: string;
  webhook_path?: string;
  flows_endpoint_path?: string;
  webhook_url?: string;
  flows_endpoint_url?: string;
  /** When Meta last brought a message here; absent when none ever came. */
  last_inbound_at?: string;
  flows_enabled: boolean;
  shared_number?: string;
  created_at?: string;
  flows_key_error?: string;
  stopped: boolean;
  problem?: string;
}

/** The organisation's own WhatsApp number (spec 11.4): people hear from it
 * instead of the shared number, and customers who write "menu" to it get
 * the business's tools for customers. */
export function WhatsAppNumber() {
  const view = useLoad(() => get<NumberView>("/v1/whatsapp/number"), []);
  const [form, setForm] = useState({ phone_number_id: "", waba_id: "", access_token: "", app_secret: "", verify_token: "", own_app: true });
  const [notice, setNotice] = useState("");
  const act = useAction();
  const { me } = useAuth();
  const owner = !!me?.roles?.includes("owner");
  const v = view.data;
  if (!v) return view.error ? <ErrorBox error={view.error} /> : null;
  const ownApp = owner && form.own_app;
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) => setForm({ ...form, [k]: e.target.type === "checkbox" ? e.target.checked : e.target.value });
  return (
    <section className="card" data-testid="whatsapp-own-number">
      <h2 style={{ marginTop: 0 }}>WhatsApp number</h2>
      <p className="hint">
        Messages to your people come from {v.shared_number ? <strong>{v.shared_number}</strong> : "Taskiem's shared number"} with your business's name in
        brackets, unless you connect your own WhatsApp Business number. Template messages count against your plan's allowance.
      </p>
      <ErrorBox error={act.error} />
      {notice && <p className="hint">{notice}</p>}
      {v.stopped && (
        <div className="warning" role="alert">
          Taskiem has switched off your own WhatsApp number, so messages go from Taskiem’s number and no other can be connected. Write to support if you think this is wrong.
        </div>
      )}
      {!v.stopped && v.problem && (
        <div className="warning" role="alert">
          Messages may not go from your number. Meta answered: {v.problem} Put it right in WhatsApp Manager, or disconnect the number and connect it again with a new key.
        </div>
      )}
      {!v.connected && !v.stopped && !owner && (
        <p data-testid="whatsapp-owner-only">Only an owner can connect a number that is on your own Meta app, which is the usual way. Ask an owner to do it here.</p>
      )}
      {!v.connected && !v.stopped && owner && <OwnNumberGuide />}
      {v.connected ? (
        <>
          <p>
            {v.stopped ? "Switched off" : "Connected"}: <strong>{v.display_number}</strong> <span className="hint">(phone number id {v.phone_number_id}, WABA {v.waba_id}{v.created_at && `, since ${fmtTime(v.created_at)}`})</span>
          </p>
          {!v.stopped &&
            (v.last_inbound_at ? (
              <p className="hint">The last message from WhatsApp came {fmtTime(v.last_inbound_at)}.</p>
            ) : (
              <div className="warning" role="status" data-testid="whatsapp-nothing-yet">
                No message has come from WhatsApp to this number yet. Write to it from another phone, then reload this page. If this line stays, the callback address or the verify token at Meta is wrong, and your customers' messages do not reach you.
              </div>
            ))}
          <p className="hint">
            In your Meta app, set the webhook callback to <code>{v.webhook_url ?? v.webhook_path}</code> and the WhatsApp Flows endpoint to <code>{v.flows_endpoint_url ?? v.flows_endpoint_path}</code>
            {!v.webhook_url && " on Taskiem's channel address (ask Taskiem for it)"}
            {v.own_app ? ", with the verify token you entered" : ""}. Publish the <code>taskiem_inputs</code> and <code>taskiem_pin</code> Flows
            and the templates in your WhatsApp Business Account.
          </p>
          <button className="danger" disabled={act.busy} onClick={() => confirm("Disconnect this number? Messages go from the shared number again.") && void act.run(async () => (await del("/v1/whatsapp/number"), view.reload()), "Disconnected")}>
            Disconnect
          </button>
          {!v.stopped && (
            <>
              <Templates />
              <CustomerMenu />
            </>
          )}
        </>
      ) : v.stopped ? null : (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (
              !confirm(
                "Connect this number? From now on Taskiem's messages to your team and your customers go from it, not from the shared number. Until Meta has accepted the message templates, and for anyone who has not written to this number in the last day, those messages wait and are not delivered. You can disconnect it at any time.",
              )
            )
              return;
            void act.run(async () => {
              const out = await put<NumberView>("/v1/whatsapp/number", { ...form, own_app: ownApp });
              setNotice(out.flows_key_error ?? "");
              setForm({ ...form, access_token: "", app_secret: "", verify_token: "" });
              view.reload();
            }, "Connected");
          }}
        >
          <div className="row">
            <Field label="Phone number id">
              <input value={form.phone_number_id} onChange={set("phone_number_id")} inputMode="numeric" required />
            </Field>
            <Field label="WhatsApp Business Account id">
              <input value={form.waba_id} onChange={set("waba_id")} inputMode="numeric" required />
            </Field>
          </div>
          <Field label="System user access token" hint="With whatsapp_business_messaging; kept in your vault">
            <PasswordInput what="key" value={form.access_token} onChange={set("access_token")} autoComplete="off" required />
          </Field>
          <label className="row">
            <input type="checkbox" checked={ownApp} disabled={!owner} onChange={set("own_app")} /> The number is on our own Meta app
          </label>
          {ownApp && (
            <div className="row">
              <Field label="App secret">
                <PasswordInput what="key" value={form.app_secret} onChange={set("app_secret")} autoComplete="off" required />
              </Field>
              <Field label="Verify token" hint="Any random string of 16 or more characters">
                <PasswordInput what="key" value={form.verify_token} onChange={set("verify_token")} autoComplete="off" required />
              </Field>
            </div>
          )}
          <button className="primary" type="submit" disabled={act.busy}>
            Connect
          </button>
        </form>
      )}
    </section>
  );
}

/** The templates in the number's WhatsApp Business Account: what Meta
 * approved, with Submit and Check now (docs/whatsapp.md#templates). */
function Templates() {
  const view = useLoad(() => get<TemplatesView>("/v1/whatsapp/number/templates"), []);
  const act = useAction();
  const v = view.data;
  if (!v) return view.error ? <ErrorBox error={view.error} /> : null;
  const waiting = v.templates.filter(canSubmit);
  const submit = (t: TemplateView) =>
    void act.run(async () => (await post(`/v1/whatsapp/number/templates/${encodeURIComponent(t.name)}/submit`), view.reload()), `Submitted ${t.name} to Meta`);
  return (
    <div data-testid="whatsapp-templates">
      <h3>Templates</h3>
      <p className="hint">
        A person who has not written to you in the last 24 hours can only be sent a message whose wording Meta approved in your WhatsApp Business Account: a
        template. "Outside the window" below means after those 24 hours. Submit them from here (the token needs whatsapp_business_management), or in WhatsApp Manager under the same name; Meta's answer arrives by itself, and <strong>Check now</strong> asks
        at once.
      </p>
      <p data-testid="whatsapp-templates-summary">{summaryLine(v)}</p>
      <ErrorBox error={act.error} />
      <div className="toolbar">
        <button disabled={act.busy} onClick={() => void act.run(async () => (await post("/v1/whatsapp/number/templates/check"), view.reload()), "Checked with Meta")}>
          Check now
        </button>
        {waiting.length > 1 && (
          <button
            data-testid="whatsapp-submit-all"
            disabled={act.busy}
            onClick={() =>
              void act.run(async () => {
                try {
                  for (const t of waiting) await post(`/v1/whatsapp/number/templates/${encodeURIComponent(t.name)}/submit`);
                } finally {
                  view.reload();
                }
              }, `Submitted ${waiting.length} templates to Meta`)
            }
          >
            Submit all {waiting.length}
          </button>
        )}
      </div>
      <table>
        <thead>
          <tr>
            <th>Message</th>
            <th>Status</th>
            <th />
          </tr>
        </thead>
        <tbody>
          {v.templates.map((t) => (
            <tr key={t.name} data-testid={`whatsapp-template-${t.name}`}>
              <td>
                {t.purpose}
                <div className="hint">
                  <code>{t.name}</code>
                </div>
              </td>
              <td>
                <span data-testid="status">{statusWords(t.status)}</span>
                {t.reason && <div className="hint">{t.reason}</div>}
                <MetaCategory t={t} />
                {t.checked_at && <div className="hint">checked {fmtTime(t.checked_at)}</div>}
              </td>
              <td>
                {canSubmit(t) && (
                  <button disabled={act.busy} onClick={() => submit(t)}>
                    Submit
                  </button>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

/** The category Meta gave a template in the account, and a warning when
 * it, or its words, are not ours. */
function MetaCategory({ t }: { t: TemplateView }) {
  const m = metaLine(t);
  if (!m) return null;
  return (
    <div className={m.warn ? "warn" : "hint"} data-testid="meta-category">
      {m.text}
    </div>
  );
}

/** What customers get on the number: the business's tools for customers,
 * each with its answer. There is no list to keep here: publishing a tool
 * for customers is what puts it on the menu (made tools §11). */
function CustomerMenu() {
  return (
    <div data-testid="whatsapp-customer-menu">
      <h3>Your menu for customers</h3>
      <p className="hint">
        Customers who write <strong>menu</strong> to this number see your tools for customers, fill in a WhatsApp form, say yes and get each tool's answer here.
        A tool is on the menu once you publish it for customers, and off it once you stop. They are the same tools customers see in the Taskiem app.
      </p>
    </div>
  );
}

/** How to get the details below from Meta, step by step (no-technical-steps N9). */
function OwnNumberGuide() {
  return (
    <details className="help">
      <summary>How to use your own WhatsApp number</summary>
      <p className="hint">Most businesses never need this: the shared number works from the start. Use your own number when customers should see your name as the sender. It takes about half an hour and a phone number not already on the WhatsApp app.</p>
      <ol>
        <li>Open business.facebook.com and sign in with the Facebook account that runs your business page. Create a business portfolio if it asks.</li>
        <li>Go to developers.facebook.com, choose My Apps, then Create App. Choose Business as the type and pick your business portfolio.</li>
        <li>In the app, add the WhatsApp product. Under WhatsApp, open API Setup, choose Add phone number, and follow the steps: your business name, the number, and the code Meta texts or calls it with.</li>
        <li>On the same API Setup page, copy the Phone number ID and the WhatsApp Business Account ID into the boxes below.</li>
        <li>In business.facebook.com, open Settings, then Users, then System users. Add a system user with the Admin role, choose Generate new token, pick your app, tick whatsapp_business_messaging and whatsapp_business_management, and choose Never for when it expires. Copy the token into the box below.</li>
        <li>In the app's Settings, then Basic, copy the App secret into the box below (Show reveals it). Type any long word you like as the Verify token.</li>
        <li>Press Connect. Taskiem then shows the two addresses to paste back into the app, under WhatsApp, then Configuration.</li>
        <li>Meta reviews your business name before messages show it; until then they come from the number alone.</li>
      </ol>
    </details>
  );
}
