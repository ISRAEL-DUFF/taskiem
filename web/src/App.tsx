import {
  BrowserRouter,
  Link,
  Navigate,
  NavLink,
  useNavigationType,
  Route,
  Routes,
  useLocation,
  useNavigate,
} from "react-router-dom";
import { AuthProvider, useAuth } from "./auth";
import { PageBoundary } from "./PageBoundary";
import { safeNext } from "./lib/safePath";
import { useOpenFromPush } from "./lib/pushOpen";
import { PushNotices } from "./pages/PushNotices";
import { Login } from "./pages/Login";
import { AppLinkPage } from "./pages/AppLinkPage";
import { AppMakerPage } from "./pages/AppMaker";

import { Workflows } from "./pages/Workflows";
import { NewWorkflow } from "./pages/NewWorkflow";
import { Editor } from "./pages/Editor";
import { RunsAndOne } from "./pages/Runs";
import { Approvals } from "./pages/Approvals";
import { Catalogue } from "./pages/Catalogue";
import { Connections } from "./pages/Connections";
import { Settings } from "./pages/Settings";
import { MoneyInSettings } from "./pages/MoneyInSettings";
import { PayoutsPage } from "./pages/MoneyPayouts";
import { MoneyTerminalDay, MoneyTerminalSale } from "./pages/MoneyTerminals";
import { Audit } from "./pages/Audit";
import { Alerts } from "./pages/Alerts";
import { Dashboard } from "./pages/Dashboard";
import { Members } from "./pages/Members";
import { Staff } from "./pages/Staff";
import { Tasks } from "./pages/Tasks";
import { Policies } from "./pages/Policies";
import { Account, Passkeys } from "./pages/Account";
import {
  ChatOnYou,
  MoneyOnYou,
  SecondProofElsewhere,
  SecondProofPage,
  YouApp,
} from "./pages/You";
import { BusinessWalletPage } from "./pages/Wallet";
import { AccountDeleted, SecurePage } from "./pages/YouAccount";
import { TransparencyPage } from "./pages/Transparency";
import { DeleteAccountPage, PrivacyPage } from "./pages/Legal";
import { HelpCase, HelpPage } from "./pages/Help";
import { SupportAccess } from "./pages/SupportAccess";
import { PeopleOnYou, PersonLinkPage } from "./pages/People";
import { AppsOnYou, YourAppPage, YourAppsPage } from "./pages/YourApps";
import { AppLinkInside } from "./pages/BizAppInside";
import { AgreementPage, AgreementsPage } from "./pages/BizAppRepeat";
import { WalletPayHost } from "./pages/WalletPay";
import { GroupLinkPage } from "./pages/Groups";
import { ChatLinkPage } from "./pages/ChatLinkPage";
import { CustomerChatSettings } from "./pages/CustomerChatSettings";
import { DiscoverSettings } from "./pages/DiscoverSettings";
import { signedInTo } from "./pages/WayIn";
import { StartSomething } from "./pages/StartSomething";
import { Switcher } from "./pages/Switch";
import { Fragment, lazy, Suspense, useEffect, useRef, useState, type ReactNode } from "react";
import { Icon } from "./icons";
import {
  EmptyState,
  PageHeader,
  ErrorBox,
  Skeleton,
  useAction,
  useFocusTrap,
  useScrollableTables,
} from "./ui";
import { Reports } from "./pages/Reports";
import { ForgotPassword, ResetPassword } from "./pages/Password";
import { AccountRecovery } from "./pages/AccountRecovery";
import { AccountBack, HeldPage } from "./pages/Reissued";
import { SignInLink } from "./pages/SignInLink";
import { AcceptInvitation } from "./pages/AcceptInvitation";
import { Handoff } from "./pages/Handoff";
import { Templates } from "./pages/Templates";
import { Billing, BillingBanner } from "./pages/Billing";
import { ConnectDone, ConnectPage, SlackAdded } from "./pages/Connect";
import { PayrollAddMiniApp } from "./pages/PayrollAddMiniApp";
import { TELEGRAM_APPS, TelegramApps } from "./pages/TelegramApps";
import { ConfirmEmail, LinkChat } from "./pages/ChatDoors";
import { SignInWayStep } from "./pages/SignInWay";
import { AnnouncementBanner } from "./pages/Announcement";
import { Signup, TermsBanner, VerifyEmail } from "./pages/Signup";
import { Guide, Start } from "./pages/Start";
import { OnboardingProvider, useOnboarding } from "./onboarding";
import { Keys } from "./pages/Keys";
import { TablePage, Tables } from "./pages/Tables";
import { NewTable } from "./pages/NewTable";
import { FormPage } from "./pages/FormPage";
import { PageScreen, Pages, pageIcon } from "./pages/Pages";
import { PageEditor } from "./pages/PageEditor";
import { Storefront } from "./pages/Storefront";
import { Look } from "./pages/Look";
import { StorefrontOrdersPage } from "./pages/StorefrontOrders";
import { OrdersPage } from "./pages/OrderBoard";
import { PayLaterPage } from "./pages/PayLater";
import { OrderSettingsPage } from "./pages/OrderSettings";
import { OrderPlacePage, OrderStaffPage } from "./pages/OrderPlaces";
import { ItemSoldPage, SendBackPage, ToMakePage } from "./pages/MadeDaily";
import { RidersPayPage, StorefrontDeliveries } from "./pages/Dispatch";
import { StorefrontRiders } from "./pages/StorefrontRiders";
import { StorefrontStock } from "./pages/StorefrontStock";
import { StorefrontLeft } from "./pages/StorefrontLeft";
import { StorefrontSuppliers } from "./pages/StorefrontSuppliers";
import {
  ChatPage,
  LinkCodePage,
  LinkCodeSignedOut,
  LinkedBusinessesPage,
} from "./pages/Links";
import { BillsPage } from "./pages/Bills";
import { SaleDetailPage, SalesListPage } from "./pages/Sales";
import {
  PurchasePage,
  TradeOrdersRoute,
} from "./pages/TradeOrders";
import { StorefrontPriceLists, SupplierPricesPage } from "./pages/PriceLists";
import { StatementPage } from "./pages/Statement";
import { StorefrontFront, StorefrontFronts } from "./pages/StorefrontFronts";
import { StorefrontBookings } from "./pages/StorefrontBookings";
import { invoiceAccess } from "./lib/invoices";
import { thingsOnly } from "./lib/things";
import {
  InvoiceEdit,
  InvoiceMatch,
  InvoiceNew,
  InvoiceSettingsPage,
  InvoicesPage,
} from "./pages/Invoices";
import {
  MoneyEntries,
  MoneyFees,
  MoneyLeaks,
  MoneyOverview,
  MoneyStatements,
} from "./pages/Money";
import { MoneyLabels } from "./pages/MoneyLabels";
import { TransactionsPage } from "./pages/Transactions";
import { ThingsAndOne } from "./pages/Things";
import {
  SchoolClasses,
  SchoolFamilies,
  SchoolImport,
  SchoolPromotionPage,
  SchoolSettingsPage,
  SchoolStudentNew,
  Schools,
} from "./pages/Schools";
import { SchoolTermFees, SchoolTermInvoices } from "./pages/SchoolFees";
import { SchoolAccountsPage } from "./pages/SchoolAccounts";
import { SchoolPaymentsPage } from "./pages/SchoolPayments";
import { SchoolReceiptsPage } from "./pages/SchoolReceipts";
import { SchoolDebtorsPage } from "./pages/SchoolDebtors";
import { RatingsPage } from "./pages/Ratings";
import { WhoOwesPage } from "./pages/WhoOwes";
import {
  GateHome,
  SchoolClearancePage,
  SchoolGatePage,
} from "./pages/SchoolClearance";
import { SchoolOverviewPage } from "./pages/SchoolOverview";
import { SchoolResultsSetup } from "./pages/SchoolResultsSetup";
import { SchoolResultsClass, SchoolResultsList } from "./pages/SchoolResults";
import { SchoolResultsStudent } from "./pages/SchoolResultsStudent";
import { SchoolResultsRecords } from "./pages/SchoolResultsRecords";
import { SchoolResultsHead } from "./pages/SchoolResultsCheck";
import { SchoolReadingPage } from "./pages/SchoolReading";
import { showSchools } from "./lib/schools";
import { areaOffFor, areaOn, AREA_NAMES, type AreaKey } from "./lib/areas";
import {
  groupHolding,
  groupNav,
  groupOpen,
  readFolds,
  writeFolds,
  type NavEntry,
  type NavGroupKey,
} from "./lib/navGroups";
import { inSettings, settingsAt, settingsGroups, settingsSide, type SettingsGroup } from "./lib/settingsMenu";
import { Areas } from "./pages/Areas";
import { DeskHome, DeskPage } from "./pages/Desk";
import { DeskProfitPage } from "./pages/DeskProfit";
import { DeskAgentsPage } from "./pages/DeskAgents";
import { FormSubmissions, Forms } from "./pages/Forms";
import {
  FormRequestPage,
  FormRequests,
  MemberForm,
  type FormRequest,
} from "./pages/FormFill";
import { get } from "./api";
import { AgentApp, AgentWorkspace, useAgentSession } from "./pages/Agent";
import { Home } from "./pages/Home";
import { SearchEverywhere } from "./pages/SearchEverywhere";
import { Bell, useBellCount } from "./Bell";
import { DeskBar, useSplit } from "./frame";
import { COLUMNS_FROM, pageKey } from "./lib/frame";
import { useMediaQuery } from "./kit";
import { ChatLook } from "./lib/look";
import { VoiceBar, VoiceMic, VoiceProvider } from "./voice";
import {
  VoiceAbout,
  VoiceAndOne,
  
  VoiceLanguagesPage,
  VoiceNamesPage,
  VoiceSettingsPage,
} from "./pages/Voice";
import { Toaster } from "./toast";
import { NotificationSettings } from "./pages/NotificationSettings";
import { PaymentsSettings } from "./pages/ReceiveMoney";
import { SavedPage } from "./pages/Saved";
import { PaymentsRoute } from "./pages/Payments";
import { ToolPage } from "./pages/MadeToolSheet";
import { BatchPage, PayListPage } from "./pages/PayBatch";
import { CollectedListPage } from "./pages/PayCollect";
import { PayrollPage, PayrollStaffPage } from "./pages/Payroll";
import { PayrollRunPage } from "./pages/PayrollRun";
import { MyPayslipPage, PayslipPage } from "./pages/Payslip";
import { PayrollSettingsPage } from "./pages/PayrollSettings";
import {
  PayrollSchedulePage,
  PayrollSchedulesPage,
} from "./pages/PayrollSchedules";
import {
  MyPayPage,
  PayrollChangesPage,
  PayrollTeamPage,
} from "./pages/PayrollTeam";
import { brandFile } from "./brand";
import { ChatLiveProvider, NotifyBanner, useChatLive } from "./pages/ChatLive";
import { PasskeyNudge } from "./pages/PasskeyNudge";
import { useCustomerUnread } from "./pages/CustomerChat";
import { useTaskiemUnread } from "./lib/taskiemSeen";
import { standalone, useInstall } from "./install";
import { BusinessProfilePage } from "./pages/BusinessProfile";
import { PULL_AT, insideScroller, pullRefreshes, pullShown } from "./lib/pull";

// Read by few, and it holds the whole contract and a sample.
const Developers = lazy(() => import("./pages/Developers"));

export function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Shell />
        <Toaster />
      </BrowserRouter>
    </AuthProvider>
  );
}

/** An administrator held to passkeys, signed in with a password, adds one
 * and then signs in with it; nothing else is open to them until then. */
/** A page of a part of Taskiem the business turned off: say so, and where to turn it on. */
function AreaOff({ area, owner }: { area: AreaKey; owner: boolean }) {
  return (
    <>
      <PageHeader title={AREA_NAMES[area]} />
      <EmptyState
        icon="settings"
        action={
          owner ? (
            <Link className="button primary" to="/settings/areas">
              Turn it on
            </Link>
          ) : undefined
        }
      >
        {AREA_NAMES[area]} is not turned on for your business.
        {owner ? "" : " Ask an owner to turn it on."}
      </EmptyState>
    </>
  );
}

function EnrolPasskey() {
  const { me, logout, loginWithPasskey } = useAuth();
  const [added, setAdded] = useState(false);
  const act = useAction();
  return (
    <div className="login card" style={{ maxWidth: 640 }}>
      <h1>Add a passkey</h1>
      <p>
        {me?.passkey_reason === "business"
          ? "This business requires its administrators to sign in with a passkey"
          : me?.passkey_reason === "personal"
            ? "You chose to sign in only with your passkey"
            : "Administrators sign in to this Taskiem with a passkey"}
        : your device's fingerprint, face or PIN. Add one to continue.
      </p>
      {added ? (
        <>
          <p>Passkey added. Sign in with it now.</p>
          <ErrorBox error={act.error} />
          <button
            className="primary"
            disabled={act.busy}
            onClick={() => void act.run(loginWithPasskey, false)}
          >
            Sign in with your passkey
          </button>
        </>
      ) : (
        <Passkeys onAdded={() => setAdded(true)} />
      )}
      <p>
        <button onClick={() => void logout()}>Sign out</button>
      </p>
    </div>
  );
}

function Shell() {
  const { me } = useAuth();
  const loc = useLocation();
  const agentSession = useAgentSession();
  // Signed-out pages are a single card; it is the page's main landmark.
  // Signed out: the brand on pine beside (on a phone, above) one card.
  const alone = (page: ReactNode) => (
    <div className="signed-out">
      <ChatLook />
      <aside className="auth-side">
        <div className="auth-brand">
          <img src={brandFile("mark.svg")} alt="" width={40} height={40} />
          <img
            className="auth-wordmark"
            src={brandFile("wordmark-reversed.svg")}
            alt="Taskiem"
            height={22}
          />
        </div>
        <p className="auth-line">
          Chat with the businesses you buy from, and run your own.
        </p>
        <ul className="auth-points">
          <li>Order, book and pay businesses in a chat</li>
          <li>Run your own business: orders, invoices, approvals</li>
          <li>Automate work with workflows</li>
        </ul>
      </aside>
      <main className="auth-main">{page}</main>
    </div>
  );
  // Password recovery works signed in or out.
  if (loc.pathname === "/forgot-password") return alone(<ForgotPassword />);
  if (loc.pathname === "/reset-password") return alone(<ResetPassword />);
  // A link "sign in" sends in chat: signs in after its button.
  if (loc.pathname === "/signin") return alone(<SignInLink />);
  // An emailed invitation link, for someone with no account yet.
  if (loc.pathname === "/accept-invitation") return alone(<AcceptInvitation />);
  // A connect link sent from chat: no sign-in, the link is the authority.
  if (loc.pathname === "/c/done") return alone(<ConnectDone />);
  // Add to Slack's outcome, when Slack could not open the bot.
  if (loc.pathname === "/slack/added") return alone(<SlackAdded />);
  // An email added from chat, confirmed signed in or not.
  if (loc.pathname === "/confirm-email") return alone(<ConfirmEmail />);
  // An account whose number went to someone else, taken back.
  if (loc.pathname === "/account-back") return alone(<AccountBack />);
  // The links of an account being recovered.
  if (loc.pathname === "/account-recovery") return alone(<AccountRecovery />);
  // A deleted account (You's settings): said signed in or, after it, out.
  if (loc.pathname === "/account-deleted") return alone(<AccountDeleted />);
  // The published count of lawful requests (people-chatting §8.5), for anyone.
  if (loc.pathname === "/transparency") return alone(<TransparencyPage />);
  // The privacy notice and how to delete an account (Google Play asks both), for anyone.
  if (loc.pathname === "/privacy") return alone(<PrivacyPage />);
  if (loc.pathname === "/delete-account") return alone(<DeleteAccountPage />);
  if (/^\/c\/[A-Za-z0-9_-]{32}$/.test(loc.pathname))
    return alone(
      <Routes>
        <Route path="/c/:token" element={<ConnectPage />} />
      </Routes>,
    );
  // The Add someone form as a Telegram Mini App: Telegram's signed data
  // is the authority, no sign-in (payroll_add.go).
  if (/^\/tg\/payroll-add\/[0-9a-f-]{36}$/.test(loc.pathname))
    return alone(
      <Routes>
        <Route path="/tg/payroll-add/:tenant" element={<PayrollAddMiniApp />} />
      </Routes>,
    );
  // A person's apps inside Telegram (docs/spec/business-apps.md §6.7).
  if (TELEGRAM_APPS.test(loc.pathname)) return <TelegramApps />;
  if (me === undefined) return alone(<Skeleton rows={3} />);
  // A business's chat link (taskiem-for-everyone §8.2, §9): its card,
  // signed out or in a business; on You it is You's own page.
  if (
    /^\/m\/[A-Za-z0-9]{4,40}\/?$/.test(loc.pathname) &&
    !(me && (me.personal || (me.tenant_id === null && !me.gate_only)))
  )
    return alone(
      <Routes>
        <Route path="/m/:code" element={<ChatLinkPage />} />
      </Routes>,
    );
  // A person's link (people-chatting §5.2): their card, signed out or in a
  // business; on You it is You's own page.
  if (
    /^\/p\/[A-Za-z0-9]{4,40}\/?$/.test(loc.pathname) &&
    !(me && (me.personal || (me.tenant_id === null && !me.gate_only)))
  )
    return alone(
      <Routes>
        <Route path="/p/:code" element={<PersonLinkPage />} />
      </Routes>,
    );
  // A group's link (people-chatting §9, A4): its name, photo and count,
  // signed out or in a business; on You it is You's own page.
  if (
    /^\/g\/[A-Za-z0-9]{4,40}\/?$/.test(loc.pathname) &&
    !(me && (me.personal || (me.tenant_id === null && !me.gate_only)))
  )
    return alone(
      <Routes>
        <Route path="/g/:code" element={<GroupLinkPage />} />
      </Routes>,
    );
  if (me === null) {
    // A company's app, by its link or QR code (business-apps.md §6.9).
    if (/^\/a\/[A-Za-z0-9]{3,20}\/?$/.test(loc.pathname))
      return alone(
        <Routes>
          <Route path="/a/:handle" element={<AppLinkPage />} />
        </Routes>,
      );
    if (loc.pathname === "/signup") return alone(<Signup />);
    // A second proof's link opened where nobody is signed in: it proves
    // only the browser that asked for it. Its token goes no further.
    if (loc.pathname === "/second-proof")
      return alone(<SecondProofElsewhere />);
    // A business's link code (business links): sign in, or sign up first.
    if (/^\/l\/[A-Za-z0-9]{8}$/.test(loc.pathname))
      return alone(<LinkCodeSignedOut />);
    return loc.pathname === "/login" ? (
      alone(<Login />)
    ) : (
      <Navigate
        to={`/login?next=${encodeURIComponent(loc.pathname + loc.search + loc.hash)}`}
        replace
      />
    );
  }
  // "It's still mine", not proved yet: the proofs, whatever the address.
  if (me.held) return alone(<HeldPage ways={me.second_proof?.ways ?? { passkey: false, email: false }} />);
  // The person's own side (You): a session in no business, invitations
  // waiting or not (taskiem-for-everyone §7).
  if (me.personal || (me.tenant_id === null && !me.gate_only)) {
    if (loc.pathname === "/login" || loc.pathname === "/signup")
      return <Navigate to={signedInTo(loc.search, "/you")} replace />;
    return <YouApp />;
  }
  // An enrol-only session may confirm its email: until then its password
  // adds no passkey.
  if (me.enrol_passkey)
    return alone(
      loc.pathname === "/verify-email" ? <VerifyEmail /> : <EnrolPasskey />,
    );
  // The gate role: one screen, whatever the address; the server refuses every other route.
  if (me.gate_only) return <GateHome />;
  // A sales person: the order desk and nothing else, as the gate.
  if (me.sales_only) return <DeskHome />;
  // New to the apps with no way to prove a new phone is theirs: one first,
  // before the business opens (taskiem-for-everyone §5.4).
  if (me.user?.sign_in_way_step) return alone(<SignInWayStep />);
  // Where this business or workspace starts (taskiem-for-everyone §18.2).
  const opens = me.tenant_kind === "workflows" ? "/workflows" : "/home";
  if (loc.pathname === "/login")
    return (
      <Navigate
        to={safeNext(
          new URLSearchParams(loc.search).get("next"),
          me.field_agent ? "/agent" : opens,
        )}
        replace
      />
    );
  // A field agent's home is the agent app, not the workspace's workflows (N6).
  if (
    me.field_agent &&
    !agentSession &&
    (loc.pathname === "/" ||
      loc.pathname === "/home" ||
      loc.pathname === "/workflows")
  )
    return <Navigate to="/agent" replace />;
  if (loc.pathname === "/signup")
    return (
      <Navigate
        to={signedInTo(
          loc.search,
          me.tenant_kind === "workflows" ? "/workflows" : "/start",
          false,
        )}
        replace
      />
    );
  // Field agents (docs/agents.md): their own pages, and a business's page
  // and tables while they work in it.
  if (loc.pathname === "/agent" || loc.pathname.startsWith("/agent/"))
    return <AgentApp />;
  if (agentSession) return <AgentWorkspace session={agentSession} />;
  return (
    <OnboardingProvider>
      <SignedIn />
    </OnboardingProvider>
  );
}

function SignedIn() {
  const { me, can, logout } = useAuth();
  const navigate = useNavigate();
  const onboarding = useOnboarding().data;
  // The drawer (narrow screens): closes on navigation and on Escape, keeps
  // Tab inside while open, and gives focus back to the menu button.
  const [drawer, setDrawer] = useState(false);
  const navRef = useRef<HTMLElement>(null);
  const mainRef = useRef<HTMLElement>(null);
  useScrollableTables(mainRef);
  const { pathname, search } = useLocation();
  const split = useSplit();
  const columns = useMediaQuery(COLUMNS_FROM);
  const off = areaOffFor(pathname, me?.areas);
  // A tapped notification: its page, in its business.
  const pushOpen = useOpenFromPush();
  useEffect(() => setDrawer(false), [pathname]);
  // A row of tabs wider than a phone scrolls sideways: bring the open one into view.
  useEffect(() => {
    const frame = requestAnimationFrame(() => {
      for (const tabs of Array.from(
        mainRef.current?.querySelectorAll<HTMLElement>(".tabs") ?? [],
      )) {
        const on = tabs.querySelector<HTMLElement>(
          '.active, [aria-current="page"], [aria-selected="true"], [aria-checked="true"]',
        );
        if (!on || tabs.scrollWidth <= tabs.clientWidth) continue;
        const box = tabs.getBoundingClientRect();
        const at = on.getBoundingClientRect();
        tabs.scrollLeft += at.left - box.left - (box.width - at.width) / 2;
      }
    });
    return () => cancelAnimationFrame(frame);
  }, [pathname]);
  // Widening the window past the drawer's breakpoint closes it.
  useEffect(() => {
    const wide = window.matchMedia("(min-width: 861px)");
    const close = () => wide.matches && setDrawer(false);
    wide.addEventListener("change", close);
    return () => wide.removeEventListener("change", close);
  }, []);
  useFocusTrap(navRef, drawer, () => setDrawer(false));
  // The menu's groups stay folded or open as the reader left them, in this
  // browser (lib/navGroups.ts). The group of the page on screen is open,
  // unless the reader folds it while there.
  const [folds, setFolds] = useState(readFolds);
  const [foldedHere, setFoldedHere] = useState(false);
  useEffect(() => setFoldedHere(false), [pathname]);
  // Form steps waiting for someone with my roles: an entry while there are any.
  const [toFill, setToFill] = useState(0);
  useEffect(() => {
    let live = true;
    get<{ requests: FormRequest[] }>("/v1/form-requests").then(
      (r) => live && setToFill(r.requests.length),
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [pathname]);
  // The business's own pages pinned to the menu, under Your pages (pages §9).
  const [pinned, setPinned] = useState<
    { name: string; title: string; icon: string }[]
  >([]);
  useEffect(() => {
    let live = true;
    get<{
      pages: { name: string; title: string; icon: string; pinned: boolean }[];
    }>("/v1/pages").then(
      (r) => live && setPinned(r.pages.filter((p) => p.pinned)),
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [pathname]);
  // The bell: a person's notifications and approvals waiting (N12).
  const bell = useBellCount(!!me?.user, pathname);
  const install = useInstall();
  // Pulling down from the top of a page draws it again with fresh data.
  const [fresh, setFresh] = useState(0);
  if (!me) return null;
  // The sidebar, in groups by business area (lib/navGroups.ts): each entry's
  // group, where it goes, its words, icon, whether this person sees it, and
  // a count. A group with nothing to show is left out.
  type Item = [string, string, string, boolean, string?];
  const entry = (
    group: NavGroupKey,
    to: string,
    label: string,
    icon: string,
    show: boolean,
    count?: string,
  ): NavEntry => ({ group, to, label, icon, show, count });
  const moneyOn = invoiceAccess(can).see && areaOn(me.areas, "money");
  const ecommerce = me.areas?.ecommerce === true;
  const ownMenu = settingsGroups(me, can);
  const groups = groupNav([
    // At the top, with no heading: what everyone opens every day.
    // For organisations that signed themselves up, until the checklist is
    // done or hidden (it stays at /start).
    entry(
      "top",
      "/start",
      `Get started (${onboarding?.done ?? 0}/${onboarding?.total ?? 0})`,
      "start",
      !!onboarding?.self_serve && !onboarding.complete && !onboarding.dismissed,
    ),
    entry("top", "/home", "Home", "home", true),
    entry("top", "/forms/requests", "To fill in", "inbox", toFill > 0, String(toFill)),
    entry("top", "/chat", "Chat", "chat", true),
    // Tasks for staff (pages/Tasks.tsx): everyone has their own.
    entry("top", "/tasks", "Tasks", "check", true),
    entry(
      "top",
      "/approvals",
      "Approvals",
      "approvals",
      can("approval.decide") || can("workflow.publish"),
      bell.approvals > 0 ? String(bell.approvals) : undefined,
    ),
    // Selling: the Online shop and Orders areas.
    entry(
      "selling",
      "/orders",
      "Orders",
      "orders",
      can("storefront.manage|order.handle") && areaOn(me.areas, "orders"),
    ),
    entry(
      "selling",
      "/storefront",
      "Storefront",
      "storefront",
      can("storefront.manage") && areaOn(me.areas, "storefront"),
    ),
    // The E-commerce area (pages/Desk.tsx): off unless the business turned it on.
    entry("ecommerce", "/desk", "Desk", "phone", ecommerce && can("desk.work|desk.manage")),
    entry("ecommerce", "/desk/agents", "Agents", "package", ecommerce && can("desk.manage")),
    entry("ecommerce", "/desk/profit", "Profit", "reports", ecommerce && can("desk.manage")),
    entry("schools", "/schools", "Schools", "schools", showSchools(me.schools, can)),
    // A teacher who does not see the rest of Schools sees their own classes' results.
    entry(
      "schools",
      "/schools/results",
      "Results",
      "schools",
      !!me.schools && !!me.teaches && !showSchools(me.schools, can),
    ),
    entry("money", "/money", "Money", "money", moneyOn),
    // Things we have, for those who may see stock but not the money
    // (what a business buys §5.3): Money shows them only this.
    entry(
      "money",
      "/money/things",
      "Things we have",
      "tag",
      thingsOnly(can) && areaOn(me.areas, "money"),
    ),
    entry("money", "/invoices", "Invoices", "invoices", moneyOn),
    // Under Money: every payment in and out (pages/Transactions.tsx).
    entry("money", "/money/transactions", "Transactions", "transactions", moneyOn),
    // Paying people from the business's payments account (pages/Payments.tsx).
    entry("money", "/payments", "Pay people", "send", can("money.pay")),
    // Linked suppliers' invoices (business links, pages/Bills.tsx).
    entry("money", "/bills", "Bills", "invoices", moneyOn),
    // Payroll, read from Payrolla (pages/Payroll.tsx).
    entry(
      "money",
      "/payroll",
      "Payroll",
      "billing",
      can("payroll.read") || can("payroll.prepare") || can("payroll.approve"),
    ),
    // A staff member's own salary account in Payrolla (pages/PayrollTeam.tsx).
    entry("money", "/payroll/me", "My pay", "billing", !can("payroll.read")),
    // The people of the business (pages/Staff.tsx), and their access.
    entry("team", "/staff", "Staff", "members", can("member.manage")),
    entry("team", "/members", "Members & keys", "members", can("member.manage")),
    // The business's own screens pinned to the menu (pages §9).
    ...pinned.map((p) =>
      entry("pages", `/pages/${p.name}`, p.title, pageIcon(p.icon), true),
    ),
    // Build: how the business's work is put together.
    entry("build", "/workflows", "Workflows", "workflows", can("workflow.read")),
    entry("build", "/forms", "Forms", "forms", can("workflow.read")),
    entry("build", "/runs", "Activity", "activity", can("run.read")),
    entry("build", "/tables", "Tables", "tables", can("table.read")),
    // The business's own screens (pages/Pages.tsx).
    entry("build", "/pages", "Pages", "dashboard", true),
    // The business's own /name in people's Taskiem chat (pages/AppMaker.tsx).
    entry("build", "/app", "Your app", "sparkle", can("app.edit")),
    entry("build", "/connections", "Connections", "connections", can("connection.manage")),
    entry("build", "/templates", "Templates", "templates", true),
    entry("build", "/dashboard", "Dashboard", "dashboard", can("run.read")),
    entry(
      "build",
      "/catalogue",
      "Connector catalogue",
      "catalogue",
      can("connector.manage") || can("workflow.read"),
    ),
    entry("build", "/policies", "Approval policies", "policies", can("workflow.read")),
    entry("build", "/alerts", "Alerts", "alerts", can("alert.manage")),
    // Settings, at the foot: the same pages as Settings' own menu.
    ...settingsSide(ownMenu).map((e) => entry("settings", e.to, e.label, e.icon, true)),
  ]);
  const here = groupHolding(groups, pathname);
  // Wide enough, Settings' pages stand beside a menu of their own, and the
  // side menu's Settings is one lit row in place of the same list twice.
  const ownMenuOn = columns && inSettings(pathname, me);
  const fold = {
    here,
    foldedHere,
    chosen: folds,
    advanced: !!me.advanced,
  };
  const toggle = (key: NavGroupKey) => {
    const open = groupOpen(key, fold);
    if (key === here) setFoldedHere(open);
    const next = { ...folds, [key]: open };
    setFolds(next);
    writeFolds(next);
  };
  const link = ([to, label, icon, , count]: Item) => (
    <NavLink
      key={to}
      to={to}
      end={
        to === "/settings" ||
        to === "/desk" ||
        to === "/forms" ||
        to === "/storefront" ||
        to === "/pages"
      }
      // Transactions has its own row under Money: Money is not lit there too.
      className={
        to === "/money"
          ? ({ isActive }) =>
              isActive && !pathname.startsWith("/money/transactions")
                ? "active"
                : ""
          : // One form, its answers: still Forms. To fill in has its own row.
            to === "/forms"
            ? ({ isActive }) =>
                isActive || /^\/forms\/[^/]+\/(manage|submissions)$/.test(pathname)
                  ? "active"
                  : ""
            : undefined
      }
    >
      <Icon name={icon} />
      {label}
      {count && <span className="count alert">{count}</span>}
    </NavLink>
  );
  // The tab bar on a phone: what an owner opens most, four at most, then Menu.
  // Chat is one of them, as WhatsApp's Chats is the first of its own.
  const quick = (
    [
      ["/home", "Home", "home", true],
      ["/chat", "Chat", "chat", true],
      [
        "/money",
        "Money",
        "money",
        invoiceAccess(can).see && areaOn(me.areas, "money"),
      ],
      [
        "/orders",
        "Orders",
        "orders",
        can("storefront.manage|order.handle") && areaOn(me.areas, "orders"),
      ],
      ["/workflows", "Workflows", "workflows", can("workflow.read")],
      ["/runs", "Activity", "activity", can("run.read")],
    ] as Item[]
  ).filter(([, , , ok]) => ok);
  const name = me.user?.name || me.user?.email || "API key";
  const business = me.tenant_name || "Taskiem";
  // The switcher: a person (not an API key or a field agent's business)
  // moves between You and their businesses (taskiem-for-everyone §6).
  const switcher = !!me.user && Array.isArray(me.businesses);
  const startSomething = () => navigate("/start-something");
  // The workflow builder fills the window: the menu shrinks to a rail of
  // icons on a computer, and the top and tab bars give way on a phone.
  const building =
    /^\/workflows\/[^/]+$/.test(pathname) && pathname !== "/workflows/new";
  // The chat fills the window the same way, as WhatsApp Web does.
  const chatting = pathname === "/chat";
  // On a phone the list and a conversation are separate screens: the tab bar
  // is the list's, and gives way to the conversation, as WhatsApp's does.
  const chatOpen = chatting && !!new URLSearchParams(search).get("with");
  return (
    <ChatLiveProvider>
      <VoiceProvider>
        <div
          className={
            chatting
              ? `shell builder-mode chat-mode${chatOpen ? " chat-open" : ""}`
              : building
                ? "shell builder-mode"
                : "shell"
          }
        >
          {chatting && <ChatLook />}
          <a className="skip-link" href="#main">
            Skip to content
          </a>
          {/* Narrow screens: a top bar, a tab bar, and the sidebar as a drawer. */}
          <header className="topbar" inert={drawer || undefined}>
            <span className="brand">
              <img
                className="brand-mark"
                src={brandFile("mark.svg")}
                alt=""
                width={26}
                height={26}
              />
              {switcher ? (
                <Switcher testid="switcher-top" onStart={startSomething} />
              ) : (
                <span>{business}</span>
              )}
            </span>
            <VoiceMic place="top" />
            {me.user && <Bell count={bell} onChange={bell.reload} />}
          </header>
          {drawer && (
            <div
              className="nav-scrim"
              aria-hidden="true"
              onClick={() => setDrawer(false)}
            />
          )}
          <nav
            id="main-nav"
            ref={navRef}
            className={`nav drawer${drawer ? " open" : ""}`}
            aria-label="Main"
            tabIndex={-1}
          >
            <div className="brand">
              <img
                className="brand-mark"
                src={brandFile("mark.svg")}
                alt=""
                width={26}
                height={26}
              />
              {switcher ? (
                <span className="brand-name">
                  {/* On a phone the top bar has the switcher; the drawer keeps the name. */}
                  <span className="nav-switcher">
                    <Switcher testid="switcher" onStart={startSomething} />
                  </span>
                  <strong className="nav-name-phone">{business}</strong>
                  <span>Taskiem</span>
                </span>
              ) : (
                <span className="brand-name">
                  <strong>{business}</strong>
                  <span>Taskiem</span>
                </span>
              )}
              <button
                className="icon-button nav-close"
                aria-label="Close menu"
                onClick={() => setDrawer(false)}
              >
                <Icon name="close" />
              </button>
            </div>
            {groups.map((g) => {
              const items = g.items.map((e) =>
                link([e.to, e.label, e.icon, true, e.count]),
              );
              if (g.key === "top") return items;
              const open = groupOpen(g.key, fold);
              if (g.key === "settings" && ownMenuOn)
                return (
                  <NavLink key={g.key} to={pathname} title={g.label}>
                    <Icon name={g.icon} />
                    {g.label}
                  </NavLink>
                );
              return (
                <Fragment key={g.key}>
                  <button
                    type="button"
                    className="nav-heading"
                    aria-expanded={open}
                    aria-controls={`nav-${g.key}`}
                    title={g.label}
                    onClick={() => toggle(g.key)}
                  >
                    <Icon name={g.icon} className="group-icon" />
                    <span>{g.label}</span>
                    <svg
                      className="chev"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth={2}
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      aria-hidden="true"
                    >
                      <path d="M9 6l6 6-6 6" />
                    </svg>
                  </button>
                  <div
                    id={`nav-${g.key}`}
                    className="nav-group"
                    hidden={!open}
                    style={{ display: open ? "contents" : undefined }}
                  >
                    {items}
                  </div>
                </Fragment>
              );
            })}
            {install && (
              <button
                type="button"
                className="nav-toggle nav-install"
                onClick={() => void install()}
              >
                <Icon name="plus" />
                Install the app
              </button>
            )}
            <div className="spacer" />
            <VoiceMic place="nav" />
            <NavLink to="/you/help">
              <Icon name="info" />
              Help
            </NavLink>
            <div className="who">
              <span className="avatar" aria-hidden="true">
                {initials(name)}
              </span>
              <div>
                <NavLink to="/account">{name}</NavLink>
                <div className="roles">{me.roles.join(", ")}</div>
              </div>
              <button className="signout" onClick={() => void logout()}>
                Sign out
              </button>
            </div>
          </nav>
          {!building && !chatting && <DeskBar bell={bell} />}
          <main
            className={building || chatting ? "main wide" : ownMenuOn ? "main settings-desk" : "main"}
            id="main"
            tabIndex={-1}
            ref={mainRef}
            inert={drawer || undefined}
          >
            <BillingBanner />
            <TermsBanner />
            <AnnouncementBanner />
            <PushNotices open={pushOpen} onSignOut={() => void logout()} />
            <NotifyBanner />
            <PasskeyNudge />
            {ownMenuOn && <SettingsMenu groups={ownMenu} at={settingsAt(ownMenu, pathname)} />}
            {/* Keyed by the address: a page for another :id (an invoice, a run)
              starts afresh, its keys, notices and streams with it. A list with the open
              one beside it is one page (lib/frame.ts). */}
            <div className="page" key={`${pageKey(pathname, split)}#${fresh}`}>
              <PageBoundary>
                {off ? (
                  <AreaOff area={off} owner={me.roles.includes("owner")} />
                ) : (
                  <Routes>
                    <Route
                      path="/"
                      element={
                        <Navigate
                          to={
                            me.tenant_kind === "workflows"
                              ? "/workflows"
                              : "/home"
                          }
                          replace
                        />
                      }
                    />
                    <Route path="/home" element={<Home />} />
                    <Route path="/search" element={<SearchEverywhere />} />
                    <Route
                      path="/start-something"
                      element={<StartSomething />}
                    />
                    <Route path="/second-proof" element={<SecondProofPage />} />
                    <Route path="/you/chats/:id" element={<ChatOnYou />} />
                    <Route path="/you/wallet/*" element={<MoneyOnYou />} />
                    <Route path="/you/pay" element={<MoneyOnYou />} />
                    <Route path="/you/payments/:id" element={<MoneyOnYou />} />
                    <Route path="/you/taskiem" element={<MoneyOnYou />} />
                    <Route path="/you/apps/*" element={<AppsOnYou />} />
                    <Route path="/you/repeated-payments/*" element={<AppsOnYou />} />
                    <Route path="/a/:handle" element={<AppLinkInside />} />
                    <Route path="/apps" element={<YourAppsPage />} />
                    <Route path="/apps/repeated-payments" element={<AgreementsPage />} />
                    <Route path="/apps/repeated-payments/:id" element={<AgreementPage />} />
                    <Route path="/apps/:handle" element={<YourAppPage />} />
                    <Route path="/support-access" element={<SupportAccess />} />
                    <Route path="/you/help" element={<HelpPage />} />
                    <Route path="/you/settings/secure" element={<SecurePage />} />
                    <Route path="/you/help/:id" element={<HelpCase />} />
                    <Route path="/you/people/*" element={<PeopleOnYou />} />
                    <Route path="/you/groups/*" element={<PeopleOnYou />} />
                    <Route
                      path="/you"
                      element={
                        <Navigate
                          to={
                            me.tenant_kind === "workflows"
                              ? "/workflows"
                              : "/home"
                          }
                          replace
                        />
                      }
                    />
                    <Route path="/workflows" element={<Workflows />} />
                    <Route path="/workflows/new" element={<NewWorkflow />} />
                    <Route path="/workflows/:id" element={<Editor />} />
                    <Route path="/templates" element={<Templates />} />
                    <Route path="/tables" element={<Tables />} />
                    <Route path="/tables/new" element={<NewTable />} />
                    <Route path="/tables/:id" element={<TablePage />} />
                    <Route path="/pages" element={<Pages />} />
                    <Route path="/app" element={<AppMakerPage />} />
                    <Route
                      path="/app/developers"
                      element={
                        <Suspense fallback={<Skeleton rows={6} />}>
                          <Developers />
                        </Suspense>
                      }
                    />
                    <Route path="/pages/:name" element={<PageScreen />} />
                    <Route path="/pages/:name/edit" element={<PageEditor />} />
                    <Route path="/storefront" element={<Storefront />} />
                    <Route path="/storefront/look" element={<Look />} />
                    <Route
                      path="/storefront/fronts"
                      element={<StorefrontFronts />}
                    />
                    <Route
                      path="/storefront/fronts/:id"
                      element={<StorefrontFront />}
                    />
                    <Route path="/orders" element={<OrdersPage />} />
                    <Route path="/orders/settings" element={<OrderSettingsPage />} />
                    <Route path="/orders/settings/places/:id" element={<OrderPlacePage />} />
                    <Route path="/orders/settings/pay-later/:link" element={<PayLaterPage />} />
                    <Route path="/orders/settings/staff" element={<OrderStaffPage />} />
                    <Route path="/orders/to-make" element={<ToMakePage />} />
                    <Route path="/orders/send-back" element={<SendBackPage />} />
                    <Route path="/orders/items/:id" element={<ItemSoldPage />} />
                    <Route
                      path="/storefront/orders/:reference?"
                      element={<StorefrontOrdersPage />}
                    />
                    <Route
                      path="/storefront/bookings"
                      element={<StorefrontBookings />}
                    />
                    <Route
                      path="/storefront/riders"
                      element={<StorefrontRiders />}
                    />
                    <Route
                      path="/storefront/riders/pay"
                      element={<RidersPayPage />}
                    />
                    <Route
                      path="/storefront/deliveries"
                      element={<StorefrontDeliveries />}
                    />
                    <Route
                      path="/storefront/left/:id"
                      element={<StorefrontLeft />}
                    />
                    <Route
                      path="/storefront/stock"
                      element={<StorefrontStock />}
                    />
                    <Route path="/chat" element={<WalletPayHost><ChatPage /></WalletPayHost>} />
                    <Route path="/chat/link/:link/sales" element={<SalesListPage />} />
                    <Route path="/chat/link/:link/sales/:sale" element={<SaleDetailPage />} />
                    <Route path="/chat/customer/:id/sales" element={<SalesListPage />} />
                    <Route path="/chat/customer/:id/sales/:sale" element={<SaleDetailPage />} />
                    <Route
                      path="/settings/links"
                      element={<LinkedBusinessesPage />}
                    />
                    <Route
                      path="/settings/links/profile"
                      element={<BusinessProfilePage />}
                    />
                    <Route path="/l/:code" element={<LinkCodePage />} />
                    <Route path="/bills/:id?" element={<BillsPage />} />
                    <Route path="/trade-orders/:id?" element={<TradeOrdersRoute />} />
                    <Route path="/purchases/:id" element={<PurchasePage />} />
                    <Route
                      path="/links/:id/statement"
                      element={<StatementPage />}
                    />
                    <Route
                      path="/storefront/price-lists"
                      element={<StorefrontPriceLists />}
                    />
                    <Route
                      path="/storefront/suppliers/:link/prices"
                      element={<SupplierPricesPage />}
                    />
                    <Route
                      path="/storefront/suppliers"
                      element={<StorefrontSuppliers />}
                    />
                    <Route path="/invoices/new" element={<InvoiceNew />} />
                    <Route
                      path="/invoices/settings"
                      element={<InvoiceSettingsPage />}
                    />
                    <Route path="/invoices/match" element={<InvoiceMatch />} />
                    <Route path="/invoices/:id?" element={<InvoicesPage />} />
                    <Route
                      path="/invoices/:id/edit"
                      element={<InvoiceEdit />}
                    />
                    <Route path="/money" element={<MoneyOverview />} />
                    <Route path="/money/leaks" element={<MoneyLeaks />} />
                    <Route
                      path="/money/statements"
                      element={<MoneyStatements />}
                    />
                    <Route path="/money/entries" element={<MoneyEntries />} />
                    <Route path="/money/wallet" element={<BusinessWalletPage />} />
                    <Route
                      path="/money/transactions/:id?"
                      element={<TransactionsPage />}
                    />
                    <Route path="/money/fees" element={<MoneyFees />} />
                    <Route path="/money/payouts/:id?" element={<PayoutsPage />} />
                    <Route path="/money/payouts/terminals/:day" element={<MoneyTerminalDay />} />
                    <Route path="/money/payouts/sales/:entry" element={<MoneyTerminalSale />} />
                    <Route path="/money/owed" element={<WhoOwesPage />} />
                    <Route path="/payments/:id?" element={<PaymentsRoute />} />
                    <Route path="/payments/several" element={<PayListPage />} />
                    <Route
                      path="/payments/several/list"
                      element={<CollectedListPage />}
                    />
                    <Route
                      path="/payments/batches/:id"
                      element={<BatchPage />}
                    />
                    <Route path="/payroll" element={<PayrollPage />} />
                    <Route
                      path="/payroll/runs/:run"
                      element={<PayrollRunPage />}
                    />
                    <Route
                      path="/payroll/staff"
                      element={<PayrollStaffPage />}
                    />
                    <Route
                      path="/payroll/settings"
                      element={<PayrollSettingsPage />}
                    />
                    <Route
                      path="/payroll/schedules"
                      element={<PayrollSchedulesPage />}
                    />
                    <Route
                      path="/payroll/schedules/:id"
                      element={<PayrollSchedulePage />}
                    />
                    <Route path="/payroll/team" element={<PayrollTeamPage />} />
                    <Route
                      path="/payroll/account-changes"
                      element={<PayrollChangesPage />}
                    />
                    <Route path="/payroll/me" element={<MyPayPage />} />
                    <Route
                      path="/payroll/me/payslips/:id"
                      element={<MyPayslipPage />}
                    />
                    <Route
                      path="/payroll/payslips/:id"
                      element={<PayslipPage />}
                    />
                    <Route path="/money/labels" element={<MoneyLabels />} />
                    <Route path="/money/settings" element={<MoneyInSettings />} />
                    <Route path="/money/things" element={<ThingsAndOne />} />
                    <Route path="/money/things/:id" element={<ThingsAndOne />} />
                    <Route path="/schools" element={<Schools />} />
                    <Route path="/schools/import" element={<SchoolImport />} />
                    <Route
                      path="/schools/students/new"
                      element={<SchoolStudentNew />}
                    />
                    <Route
                      path="/schools/students/:id"
                      element={<Schools />}
                    />
                    <Route
                      path="/schools/families"
                      element={<SchoolFamilies />}
                    />
                    <Route
                      path="/schools/classes"
                      element={<SchoolClasses />}
                    />
                    <Route
                      path="/schools/results"
                      element={<SchoolResultsList />}
                    />
                    <Route
                      path="/schools/results/setup"
                      element={<SchoolResultsSetup />}
                    />
                    <Route
                      path="/schools/results/readings/:id"
                      element={<SchoolReadingPage />}
                    />
                    <Route
                      path="/schools/results/:term/:class"
                      element={<SchoolResultsClass />}
                    />
                    <Route
                      path="/schools/results/:term/:class/records"
                      element={<SchoolResultsRecords />}
                    />
                    <Route
                      path="/schools/results/:term/:class/head"
                      element={<SchoolResultsHead />}
                    />
                    <Route
                      path="/schools/results/:term/:class/:student"
                      element={<SchoolResultsStudent />}
                    />
                    <Route
                      path="/schools/sessions/:id/promotion"
                      element={<SchoolPromotionPage />}
                    />
                    <Route
                      path="/schools/terms/:id/fees"
                      element={<SchoolTermFees />}
                    />
                    <Route
                      path="/schools/terms/:id/invoices"
                      element={<SchoolTermInvoices />}
                    />
                    <Route
                      path="/schools/accounts"
                      element={<SchoolAccountsPage />}
                    />
                    <Route
                      path="/schools/payments"
                      element={<SchoolPaymentsPage />}
                    />
                    <Route
                      path="/schools/receipts"
                      element={<SchoolReceiptsPage />}
                    />
                    <Route
                      path="/schools/debtors"
                      element={<SchoolDebtorsPage />}
                    />
                    <Route
                      path="/schools/clearance"
                      element={<SchoolClearancePage />}
                    />
                    <Route
                      path="/schools/overview"
                      element={<SchoolOverviewPage />}
                    />
                    <Route path="/schools/gate" element={<SchoolGatePage />} />
                    <Route path="/desk" element={<DeskPage />} />
                    <Route path="/desk/agents" element={<DeskAgentsPage />} />
                    <Route path="/desk/profit" element={<DeskProfitPage />} />
                    <Route
                      path="/settings/schools"
                      element={<SchoolSettingsPage />}
                    />
                    <Route path="/forms" element={<Forms />} />
                    <Route path="/forms/requests" element={<FormRequests />} />
                    <Route
                      path="/forms/requests/:id"
                      element={<FormRequestPage />}
                    />
                    <Route path="/forms/:id" element={<MemberForm />} />
                    <Route path="/forms/:id/manage" element={<FormPage />} />
                    <Route
                      path="/forms/:id/submissions"
                      element={<FormSubmissions />}
                    />
                    <Route path="/start" element={<Start />} />
                    <Route path="/start/guide" element={<Guide />} />
                    <Route path="/verify-email" element={<VerifyEmail />} />
                    <Route path="/link-chat" element={<LinkChat />} />
                    <Route path="/dashboard" element={<Dashboard />} />
                    <Route path="/runs" element={<RunsAndOne />} />
                    <Route path="/runs/:id" element={<RunsAndOne />} />
                    <Route path="/tools/:command" element={<ToolPage />} />
                    <Route path="/approvals" element={<Approvals />} />
                    <Route path="/connections" element={<Connections />} />
                    <Route path="/catalogue" element={<Catalogue />} />
                    <Route path="/settings" element={<Settings />} />
                    <Route path="/settings/billing" element={<Billing />} />
                    <Route
                      path="/settings/customers"
                      element={<CustomerChatSettings />}
                    />
                    <Route path="/ratings" element={<RatingsPage />} />
                    <Route
                      path="/settings/discover"
                      element={<DiscoverSettings />}
                    />
                    <Route path="/settings/areas" element={<Areas />} />
                    <Route
                      path="/settings/payments"
                      element={<PaymentsSettings />}
                    />
                    <Route path="/settings/saved" element={<SavedPage />} />
                    <Route path="/settings/keys" element={<Keys />} />
                    <Route
                      path="/settings/notifications"
                      element={<NotificationSettings />}
                    />
                    <Route
                      path="/settings/voice"
                      element={<VoiceSettingsPage />}
                    />
                    <Route
                      path="/settings/voice/names"
                      element={<VoiceNamesPage />}
                    />
                    <Route
                      path="/settings/voice/languages"
                      element={<VoiceLanguagesPage />}
                    />
                    <Route path="/voice" element={<VoiceAndOne />} />
                    <Route path="/voice/about" element={<VoiceAbout />} />
                    <Route path="/voice/:id" element={<VoiceAndOne />} />
                    <Route path="/alerts" element={<Alerts />} />
                    <Route path="/audit" element={<Audit />} />
                    <Route path="/members" element={<Members />} />
                    <Route path="/staff" element={<Staff />} />
                    <Route path="/staff/:user" element={<Staff />} />
                    <Route path="/tasks" element={<Tasks />} />
                    <Route path="/policies" element={<Policies />} />
                    <Route path="/account" element={<Account />} />
                    <Route path="/handoff" element={<Handoff />} />
                    <Route path="/reports" element={<Reports />} />
                    <Route
                      path="*"
                      element={
                        <EmptyState icon="search">
                          There is no page at this address.
                        </EmptyState>
                      }
                    />
                  </Routes>
                )}
              </PageBoundary>
            </div>
          </main>
          <VoiceBar />
          <PullToRefresh
            onRefresh={() => {
              setFresh((n) => n + 1);
              bell.reload();
            }}
          />
          <nav
            className="tabbar"
            aria-label="Quick"
            inert={drawer || undefined}
          >
            {quick.slice(0, 4).map(([to, label, icon]) => (
              <NavLink key={to} to={to}>
                <span className="tab-icon">
                  <Icon name={icon} />
                  {to === "/chat" && <ChatTabCount />}
                </span>
                {label}
              </NavLink>
            ))}
            <button
              type="button"
              aria-label="Open menu"
              aria-expanded={drawer}
              aria-controls="main-nav"
              onClick={() => setDrawer(true)}
            >
              <span className="tab-icon">
                <Icon name="menu" />
              </span>
              Menu
            </button>
          </nav>
        </div>
      </VoiceProvider>
    </ChatLiveProvider>
  );
}

/** The unread count on the Chat tab (conversations and Taskiem's own). */
function ChatTabCount() {
  const { me, can } = useAuth();
  const { unread } = useChatLive();
  const taskiem = useTaskiemUnread();
  // Customers waiting for an answer (customers' conversations).
  const customers = useCustomerUnread(
    can("storefront.manage|order.handle") && areaOn(me?.areas, "orders"),
  );
  const n = unread + taskiem + customers;
  if (n <= 0) return null;
  return (
    <span className="tab-count">
      <span aria-hidden="true">{n > 99 ? "99+" : n}</span>
      <span className="sr-only">{n} unread</span>
    </span>
  );
}

/** Up to two initials for an avatar: "Ada Obi" is AO, "ada@x.ng" is AD. */
export function initials(name: string): string {
  const [a = "", b = ""] = name.includes("@")
    ? []
    : name.split(/\s+/).filter(Boolean);
  return (a && b ? a.charAt(0) + b.charAt(0) : name.slice(0, 2)).toUpperCase();
}

/** Pull to refresh, in the installed app on a phone (a browser tab has its
 * own): pulling down from the top of a page past the mark draws the page
 * again, which loads its data afresh. */
function PullToRefresh({ onRefresh }: { onRefresh: () => void }) {
  const [on, setOn] = useState(false);
  const [shown, setShown] = useState(0);
  const [busy, setBusy] = useState(false);
  const refresh = useRef(onRefresh);
  refresh.current = onRefresh;
  useEffect(() => {
    if (
      !standalone() ||
      typeof window.matchMedia !== "function" ||
      !window.matchMedia("(pointer: coarse)").matches
    )
      return;
    setOn(true);
    let start: number | null = null;
    let dy = 0;
    const down = (e: TouchEvent) => {
      // Only from the very top, one finger, and not over a dialog or the canvas.
      const t = e.target instanceof Element ? e.target : null;
      start =
        window.scrollY <= 0 &&
        e.touches.length === 1 &&
        !t?.closest(".modal, .nav.drawer, .canvas, .bell-panel") &&
        !insideScroller(t)
          ? (e.touches[0]?.clientY ?? null)
          : null;
      dy = 0;
    };
    const move = (e: TouchEvent) => {
      const y = e.touches[0]?.clientY;
      if (start === null || y === undefined) return;
      dy = y - start;
      if (dy <= 0 || window.scrollY > 0) {
        start = null;
        setShown(0);
        return;
      }
      setShown(pullShown(dy));
    };
    const up = () => {
      if (start !== null && pullRefreshes(dy)) {
        setBusy(true);
        refresh.current();
        window.setTimeout(() => setBusy(false), 700);
      }
      start = null;
      setShown(0);
    };
    window.addEventListener("touchstart", down, { passive: true });
    window.addEventListener("touchmove", move, { passive: true });
    window.addEventListener("touchend", up);
    window.addEventListener("touchcancel", up);
    return () => {
      window.removeEventListener("touchstart", down);
      window.removeEventListener("touchmove", move);
      window.removeEventListener("touchend", up);
      window.removeEventListener("touchcancel", up);
    };
  }, []);
  // Nothing in a browser tab; in the installed app, a status for "Refreshing".
  if (!on) return null;
  if (!busy && shown === 0) return <span className="sr-only" role="status" />;
  const at = busy ? PULL_AT : shown;
  return (
    <>
      <div
        className={`pull${busy ? " busy" : at >= PULL_AT ? " ready" : ""}`}
        aria-hidden="true"
        style={{
          transform: `translateY(${at - 40}px)`,
          opacity: Math.min(1, at / PULL_AT),
        }}
      >
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth={2}
          strokeLinecap="round"
          style={{
            transform: busy ? undefined : `rotate(${(at / PULL_AT) * 270}deg)`,
          }}
        >
          <path d="M20 12a8 8 0 11-2.3-5.6M20 4v4h-4" />
        </svg>
      </div>
      <span className="sr-only" role="status">
        {busy ? "Refreshing" : ""}
      </span>
    </>
  );
}

/** Settings' own menu, at the left of its pages (desk.css). */
function SettingsMenu({ groups, at }: { groups: SettingsGroup[]; at?: string }) {
  const menu = useRef<HTMLElement>(null);
  const how = useNavigationType();
  // Come from the side menu, whose own row for this page has just gone: the
  // focus goes on from the row here.
  useEffect(() => {
    if (how !== "POP" && document.activeElement === document.body) menu.current?.querySelector<HTMLElement>("[aria-current]")?.focus({ preventScroll: true });
  }, []);
  return (
    <nav className="settings-menu" aria-label="Settings" ref={menu}>
      {groups.map((g) => (
        <div key={g.label} role="group" aria-label={g.label}>
          <p aria-hidden="true">{g.label}</p>
          {g.items.map((e) => (
            <Link key={e.to} to={e.to} className="settings-menu-link" aria-current={e.to === at ? "page" : undefined}>
              <Icon name={e.icon} />
              {e.label}
            </Link>
          ))}
        </div>
      ))}
    </nav>
  );
}
