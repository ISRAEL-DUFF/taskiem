import { useEffect, useState } from "react";
import { getBlob, put } from "../api";
import { Icon } from "../icons";
import type { BizApp } from "../lib/appmaker";
import { dateLabel } from "../lib/invoices";
import { dataURL } from "../lib/dataURL";
import { ErrorBox, Skeleton, useAction } from "../ui";
import { Copy } from "./Forms";

// Your app → Share (docs/spec/business-apps.md §6.9): its QR code and link,
// and the line in the business's chats with customers. The link is of the
// word people use now: the draft may already have another.
export function ShareTab({ a, onNow }: { a: BizApp; onNow: (a: BizApp) => void }) {
  const [qr, setQr] = useState<string>();
  const [error, setError] = useState<unknown>();
  const act = useAction();
  const wa = useAction();
  const word = a.live?.handle;
  const name = a.live?.name ?? a.document?.name ?? "";
  useEffect(() => {
    if (!word) return;
    let live = true;
    // A data: address: the page's Content Security Policy allows no blob: images.
    getBlob("/v1/app/qr")
      .then(dataURL)
      .then(
        (url) => live && (setQr(url), setError(undefined)),
        (e: unknown) => live && setError(e),
      );
    return () => {
      live = false;
    };
  }, [word]);
  if (!word || a.status === "closed")
    return <p className="hint">{a.status === "closed" ? "This app is closed, so its link opens nothing." : "Once your app is live, its QR code and link are here."}</p>;
  const link = `${window.location.origin}/a/${word}`;
  return (
    <>
      <section aria-labelledby="am-share-h">
        <h2 id="am-share-h">Share your app</h2>
        <p className="hint">{a.stopped_at ? "Taskiem stopped your app, so its link opens nothing now." : a.status === "paused" ? "Your app is paused, so its link opens nothing until you let it go on." : a.closes_on ? `Your app closes on ${dateLabel(a.closes_on)}. After that its link opens nothing.` : "Whoever opens it sees what it is, and adds it."}</p>
        <ErrorBox error={error} />
        <div className="am-share">
          <figure>
            {qr ? <img src={qr} alt={`QR code for ${link}`} width={220} height={220} /> : !error && <Skeleton rows={4} label="Loading the QR code…" />}
            <figcaption>/{word} on Taskiem</figcaption>
          </figure>
          <div>
            <h3>QR code</h3>
            <p className="hint">For your counter, a poster or a receipt.</p>
            <div className="row-actions">
              <a className="button primary" href="/v1/app/qr?format=svg" download={`${word}-qr.svg`}>
                Download to print
              </a>
              <a className="button" href="/v1/app/qr?format=png" download={`${word}-qr.png`}>
                Picture
              </a>
            </div>
            <h3>Link</h3>
            <p className="am-link">
              <a href={`/a/${word}`}>{link.replace(/^https?:\/\//, "")}</a>
              <Copy text={link} label="Copy your app’s link" />
            </p>
          </div>
        </div>
      </section>
      <section className="am-part" aria-labelledby="am-chats-h">
        <h2 id="am-chats-h">In your chats with customers</h2>
        <ErrorBox error={act.error} />
        <label className="am-switch">
          <Icon name="chat" />
          <span>
            <strong>Show “Add {name} to your chat”</strong>
            <span className="ba-row-sub">Under your name, to people who have not added it.</span>
          </span>
          <input
            type="checkbox"
            role="switch"
            checked={!!a.in_chats}
            disabled={act.busy || !a.can_publish}
            onChange={(e) => {
              const show = e.target.checked;
              void act.run(async () => onNow(await put<BizApp>("/v1/app/chats", { show })), show ? "They see it now" : "It is not shown any more");
            }}
          />
        </label>
      </section>
      <section className="am-part" aria-labelledby="am-wa-h">
        <h2 id="am-wa-h">On WhatsApp</h2>
        <ErrorBox error={wa.error} />
        <label className="am-switch">
          <Icon name="phone" />
          <span>
            <strong>Let people use {name} on WhatsApp</strong>
            <span className="ba-row-sub">They write to Taskiem there. Taskiem gives your answers and says they are yours.</span>
          </span>
          <input
            type="checkbox"
            role="switch"
            checked={!!a.on_whatsapp}
            disabled={wa.busy || !a.can_publish}
            onChange={(e) => {
              const on = e.target.checked;
              void wa.run(async () => onNow(await put<BizApp>("/v1/app/whatsapp", { on })), on ? "People can use it on WhatsApp now" : "It does not answer on WhatsApp any more");
            }}
          />
        </label>
        <p className="hint">Loans are not offered there: WhatsApp does not allow them. Full account and card numbers are not shown there. People do those in Taskiem.</p>
      </section>
    </>
  );
}
