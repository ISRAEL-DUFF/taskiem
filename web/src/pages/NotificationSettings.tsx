import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { get, put } from "../api";
import {
  groupRows,
  type Choice,
  type NotificationSetting,
} from "../lib/notifications";
import { ErrorBox, Items, PageHeader, Row, useAction, useLoad } from "../ui";
import { onPrefs, readPrefs, writePrefs, playPing } from "../lib/chatNotify";
import { ChatPush } from "./ChatPush";
import { useAuth } from "../auth";
import { areaOn } from "../lib/areas";
import { isOwner } from "../lib/moneyRecognise";
import {
  NOTICE_MODES,
  noticeMode,
  noticeTitle,
  ORDER_NOTICES_PATH,
  type NoticeMode,
} from "../lib/orderDay";

/**
 * How a person hears beyond the app (no-technical-steps N12). The bell
 * always shows everything; chat is the WhatsApp or Telegram they linked,
 * and email is used when they linked neither. The money group (people who
 * can see invoices) is the daily money summary on chat and the monthly
 * money email. A group this page does not know is shown with plain labels.
 */
/**
 * Chat on this computer: a notification, and a short sound, when a business
 * writes while the tab is in the background. Each is a choice of this
 * browser, off until chosen; the browser has its own say on notifications.
 */
function ChatOnThisComputer() {
  const [prefs, setPrefs] = useState(readPrefs);
  useEffect(() => onPrefs(() => setPrefs(readPrefs())), []);
  const supported = typeof Notification !== "undefined";
  const [permission, setPermission] = useState<
    NotificationPermission | "unsupported"
  >(supported ? Notification.permission : "unsupported");
  const setBrowser = async (on: boolean) => {
    if (on && supported && Notification.permission === "default")
      setPermission(await Notification.requestPermission());
    const allowed = !supported ? false : Notification.permission === "granted";
    writePrefs({ ...readPrefs(), browser: on && allowed, asked: true });
  };
  return (
    <section aria-label="Chat on this computer">
      <h2>Chat on this computer</h2>
      <Items label="Chat on this computer">
        <Row
          icon="chat"
          title="When a business writes to you"
          sub={
            <span className="sub">
              For this browser only. Nothing is shown for a chat you muted or
              the one you are looking at, and a document says only what it is.
            </span>
          }
          testid="chat-notify-setting"
        >
          <label className="switch-line">
            <input
              type="checkbox"
              aria-label="Show a notification while this tab is in the background"
              checked={prefs.browser && permission === "granted"}
              disabled={!supported || permission === "denied"}
              onChange={(e) => void setBrowser(e.target.checked)}
            />
            <span>Show a notification while this tab is in the background</span>
          </label>
          {permission === "denied" && (
            <span className="hint">
              Your browser has blocked notifications from Taskiem. Allow them in
              the browser's settings for this site, then come back.
            </span>
          )}
          {!supported && (
            <span className="hint">
              This browser cannot show notifications.
            </span>
          )}
          <label className="switch-line">
            <input
              type="checkbox"
              aria-label="Play a short sound for a new message"
              checked={prefs.sound}
              onChange={(e) => {
                writePrefs({ ...readPrefs(), sound: e.target.checked });
                if (e.target.checked) playPing();
              }}
            />
            <span>Play a short sound for a new message</span>
          </label>
        </Row>
      </Items>
    </section>
  );
}

/**
 * Order notifications (busy-day phase 4): how this person hears of the
 * business's orders on the chat apps and the phone. Just for them; what
 * only they can answer goes at once whatever they choose.
 */
function OrderNotifications() {
  const view = useLoad(
    () =>
      get<{ mode: string }>(ORDER_NOTICES_PATH).then((r) => noticeMode(r.mode)),
    [],
  );
  const [mode, setMode] = useState<NoticeMode>();
  useEffect(() => {
    if (view.data) setMode(view.data);
  }, [view.data]);
  const act = useAction();
  const choose = (next: NoticeMode) => {
    const was = mode;
    setMode(next);
    void act
      .run(
        () => put(ORDER_NOTICES_PATH, { mode: next }),
        `Order notifications: ${noticeTitle(next)}`,
      )
      .then((ok) => {
        if (!ok) setMode(was);
      });
  };
  return (
    <section aria-labelledby="order-notices-h" data-testid="order-notices">
      <h2 id="order-notices-h">Order notifications</h2>
      <ErrorBox error={view.error ?? act.error} />
      <Items label="Order notifications">
        <Row
          icon="orders"
          title="Just for you"
          sub={
            <span className="sub">
              How you hear of new orders on WhatsApp, Telegram and the
              Taskiem app. What only you can answer comes at once, whatever
              you choose.
            </span>
          }
        >
          <fieldset
            className="sf-choices tk-notice-choices"
            disabled={!mode || act.busy}
          >
            <legend className="sr-only">Order notifications</legend>
            {NOTICE_MODES.map((m) => (
              <label
                key={m.mode}
                className="row"
                data-testid={`order-notice-${m.mode}`}
              >
                <input
                  type="radio"
                  name="order-notices"
                  value={m.mode}
                  checked={mode === m.mode}
                  onChange={() => choose(m.mode)}
                />
                <span>
                  <span className="tk-notice-title">{m.title}</span>
                  <span className="tk-notice-sub">{m.sub}</span>
                </span>
              </label>
            ))}
          </fieldset>
        </Row>
      </Items>
    </section>
  );
}

export function NotificationSettings() {
  const { can, me } = useAuth();
  const worksOrders =
    can("storefront.manage|order.handle") && areaOn(me?.areas, "orders");
  const view = useLoad(
    () =>
      get<{ settings: NotificationSetting[] }>("/v1/me/notification-settings"),
    [],
  );
  const act = useAction();
  const save = (next: NotificationSetting) =>
    void act.run(
      async () => (
        await put("/v1/me/notification-settings", { settings: [next] }),
        view.reload()
      ),
      "Saved",
    );
  const box = (
    c: Choice,
    fallback: string,
    checked: boolean,
    change: (on: boolean) => void,
  ) => (
    <label className="switch-line">
      <input
        type="checkbox"
        aria-label={c.label}
        checked={checked}
        disabled={act.busy}
        onChange={(e) => change(e.target.checked)}
      />
      <span>{c.caption ?? fallback}</span>
    </label>
  );
  return (
    <>
      <PageHeader
        title="Notifications"
        description="What you hear beyond the bell. The bell always shows everything."
      />
      <ErrorBox error={view.error ?? act.error} />
      <section>
        <Items label="Notifications">
          {groupRows(view.data?.settings, isOwner(me?.roles)).map((r) => (
            <Row
              key={r.setting.group}
              icon="bell"
              title={r.title}
              sub={r.hint ? <span className="sub">{r.hint}</span> : undefined}
              testid="notification-setting"
            >
              {box(r.chat, "On WhatsApp or Telegram", r.setting.chat, (on) =>
                save({ ...r.setting, chat: on }),
              )}
              {r.email &&
                box(r.email, "By email", r.setting.email, (on) =>
                  save({ ...r.setting, email: on }),
                )}
            </Row>
          ))}
        </Items>
        <p className="hint">
          Messages go to the WhatsApp or Telegram you linked under{" "}
          <Link to="/account">Account</Link>, at most once an hour for the same
          workflow. Email is used for what did not go there.
        </p>
      </section>
      {worksOrders && <OrderNotifications />}
      <ChatOnThisComputer />
      <ChatPush />
    </>
  );
}
