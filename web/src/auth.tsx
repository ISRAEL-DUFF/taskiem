import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { get, post, type Me } from "./api";
import { endSession, keepSigningOut, NOT_SIGNED_OUT } from "./lib/signout";
import { passkeyLogin } from "./passkeys";
import { toast } from "./toast";
import { claimTab, forgetTab } from "./lib/tabOwner";
import { setEditor } from "./lib/edits";
import { disablePush, setPushScope } from "./lib/push";
import { setAppBadge } from "./lib/badge";
import { forgetViewed } from "./lib/explore";
import { inTelegram } from "./lib/miniapp";
import { setYouMoney } from "./lib/youMoney";

interface Auth {
  me: Me | null | undefined; // undefined while loading
  can: (perm: string) => boolean;
  login: (email: string, password: string) => Promise<void>;
  loginWithPasskey: () => Promise<void>;
  logout: () => Promise<void>;
  /** The account was deleted: the server ended every session already, so
   * this tab forgets what it kept of the person, asking the server nothing
   * (the page that says so is then loaded afresh, signed out). */
  gone: () => void;
  refresh: () => Promise<void>;
}

const Ctx = createContext<Auth | null>(null);

/** Why the person is leaving what is open: signing out, or switching to
 * another business (or You). */
export type Leaving = "sign-out" | "switch";
const leaveChecks = new Set<(why: Leaving) => Promise<boolean>>();

/** Asked before signing out or switching (voice recordings not yet sent,
 * voice.tsx): false stays. Returns what removes the check. */
export function addLeaveCheck(
  check: (why: Leaving) => Promise<boolean>,
): () => void {
  leaveChecks.add(check);
  return () => {
    leaveChecks.delete(check);
  };
}

/** Whether every check lets the person leave. */
export async function mayLeave(why: Leaving): Promise<boolean> {
  for (const check of [...leaveChecks]) if (!(await check(why))) return false;
  return true;
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [me, setMe] = useState<Me | null | undefined>(undefined);
  // A sign-out the server has not answered yet: the session cookie may
  // still be good, so the sign-in page is not shown until it has.
  const [leaving, setLeaving] = useState<"no" | "trying" | "stuck">("no");
  const signedOut = useCallback(() => {
    setLeaving("no");
    setYouMoney(false);
    setMe(null);
  }, []);
  useEffect(() => {
    if (leaving !== "stuck") return;
    return keepSigningOut(endSession, signedOut);
  }, [leaving, signedOut]);
  const refresh = useCallback(
    () =>
      get<Me>("/v1/me").then(
        (m) => {
          // A session that ran out keeps the tab's drafts for the same
          // person; someone else signing in here does not see them.
          claimTab(m.user?.id ?? "");
          // Edit is offered on this person's own messages only (lib/edits.ts).
          setEditor(m.user?.id ?? "");
          // This browser's notification device is per business (lib/push.ts).
          setPushScope(m.tenant_id);
          // The person's own side (You): business money calls go to their
          // /v1/me/ addresses (lib/youMoney.ts), as App.tsx shows YouApp.
          setYouMoney(youSession(m));
          // A person's money space is never a business (personal-money.md
          // §4): not in the switcher, sign-in or You's lists, should the
          // server ever list one.
          setMe(businessesOnly(m));
        },
        () => (setYouMoney(false), setMe(null)),
      ),
    [],
  );
  useEffect(() => {
    // A page inside Telegram has no session to read (lib/miniapp.ts).
    if (!inTelegram()) void refresh();
    const onUnauthorised = () =>
      setMe((was) => {
        if (was)
          toast("You were signed out. Sign in again to carry on.", "info");
        return null;
      });
    window.addEventListener("taskiem:unauthorised", onUnauthorised);
    return () =>
      window.removeEventListener("taskiem:unauthorised", onUnauthorised);
  }, [refresh]);
  const value: Auth = {
    me,
    refresh,
    // "a|b" is either of them (storefront.manage|order.handle).
    can: (perm) => perm.split("|").some((p) => !!me?.permissions.includes(p)),
    login: async (email, password) => {
      await post("/v1/auth/login", { email, password });
      await refresh();
    },
    loginWithPasskey: async () => {
      await passkeyLogin();
      await refresh();
    },
    logout: async () => {
      // Recordings not yet sent (and the like) ask first.
      if (!(await mayLeave("sign-out"))) return;
      // This browser stops being notified for this person (it needs the session).
      await disablePush(true).catch(() => undefined);
      setAppBadge(0);
      setLeaving("trying");
      const ended = await endSession();
      // What the person had half written, what was not yet sent, the gate's
      // checks and a business session are theirs alone: they do not wait
      // for whoever signs in next in this tab. This much can be cleared
      // whether or not the server was reached.
      forgetTab();
      forgetViewed();
      if (ended) signedOut();
      else setLeaving("stuck");
    },
    gone: () => {
      setAppBadge(0);
      forgetTab();
      forgetViewed();
    },
  };
  if (leaving === "stuck")
    return (
      <Ctx.Provider value={value}>
        <div className="login card" role="alert">
          <h1>Not signed out yet</h1>
          <p>{NOT_SIGNED_OUT}.</p>
          <p className="hint">
            Until then, anyone who opens Taskiem on this device is still
            signed in as you. We will keep trying.
          </p>
          <button
            className="primary"
            onClick={() =>
              void endSession().then((ended) => {
                if (ended) signedOut();
              })
            }
          >
            Try again
          </button>
        </div>
      </Ctx.Provider>
    );
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

/** The embedded builder (src/embed) has no console session: the panels it
 * shares with the console see the end user's permissions, with the
 * technical parts shown (docs/embedding.md: end users build by hand). */
export function EmbeddedAuth({
  permissions,
  children,
}: {
  permissions: string[];
  children: ReactNode;
}) {
  const none = () => Promise.reject(new Error("not in the embedded builder"));
  const value: Auth = {
    me: { tenant_id: null, roles: [], permissions, advanced: true },
    can: (perm) => permissions.includes(perm),
    login: none,
    loginWithPasskey: none,
    logout: none,
    gone: () => undefined,
    refresh: none,
  };
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

export function useAuth(): Auth {
  const a = useContext(Ctx);
  if (!a) throw new Error("useAuth outside AuthProvider");
  return a;
}

/** Whether the business has Advanced on: the technical parts (expressions,
 * cron, JSON, a blank canvas, the dev environment) are shown only then. */
export function useAdvanced(): boolean {
  return !!useAuth().me?.advanced;
}

/** Inside a field agent's session in a business, the pages see what the
 * agent may do there rather than what they may do in their own workspace. */
export function AgentPermissions({
  allowed,
  children,
}: {
  allowed: string[];
  children: ReactNode;
}) {
  const outer = useAuth();
  const value: Auth = { ...outer, can: (perm) => allowed.includes(perm) };
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

/** A session on the person's own side (You): in no business. */
export const youSession = (m: Me) => !!(m.personal || (m.tenant_id === null && !m.gate_only));

/** What the person may do with their own money on You: they are its one
 * owner (personal-money.md §4), so paying, reading it, seeing who paid
 * them in full and saving their own accounts are theirs. */
export const YOU_MONEY_PERMISSIONS = ["money.pay", "run.start", "invoice.read", "pii.reveal", "saved.manage"];

/** The person as the owner of their own money (mobile's `auth.you`): the
 * business's money pages inside it work on the person's own wallet. The
 * session, signing out and refreshing stay the person's. */
export function YouMoneyAuth({ children }: { children: ReactNode }) {
  const outer = useAuth();
  const was = outer.me;
  const me = useMemo<Me | null | undefined>(() => (was
    ? {
        ...was,
        roles: ["owner"],
        permissions: YOU_MONEY_PERMISSIONS,
        areas: { storefront: false, orders: false, stock: false, links: false, schools: false, ecommerce: false, money: true },
        schools: false,
      }
    : was), [was]);
  const value: Auth = { ...outer, me, can: (perm) => perm.split("|").some((p) => YOU_MONEY_PERMISSIONS.includes(p)) };
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

/** The person's businesses, without a personal money space. */
export const businessesOnly = (m: Me): Me => (m.businesses?.some((b) => b.kind === "personal") ? { ...m, businesses: m.businesses.filter((b) => b.kind !== "personal") } : m);
