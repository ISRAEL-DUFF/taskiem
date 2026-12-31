// Every page of the operator console: where it is in the menu, and what
// someone needs to open it. A page is here or it does not exist, and it
// cannot be here without saying what it needs (docs/operator-console.md#roles).
// The server checks each request itself; this keeps the menu to what a
// person can use.

import type { ReactElement } from "react";
import { matchPath } from "react-router-dom";
import { Agents } from "./Agents";
import { Account, FindPerson } from "./Accounts";
import { Announcements } from "./Announcements";
import { OpsAppListings, OpsApps } from "./Apps";
import { Audit } from "./Audit";
import { Translations } from "./Translations";
import { WorkflowTemplates } from "./WorkflowTemplates";
import { Legal } from "./Legal";
import { Holidays } from "./Holidays";
import { PayoutReads } from "./PayoutReads";
import { AppVersions } from "./AppVersions";
import { Partners } from "./Partners";
import { Partner } from "./Partner";
import { ModerationFigures } from "./ModerationFigures";
import { WebsiteList } from "./Website";
import { Bills, Purchase, RiderPay } from "./Bills";
import { ContactStops } from "./Contact";
import { Keys } from "./Keys";
import { Records } from "./Records";
import { Business, Businesses } from "./Business";
import type { OpsMe } from "./client";
import { Case, Cases, NewCase } from "./Cases";
import { DataRequest, DataRequests } from "./DataRequests";
import { FindRun, Run, Work } from "./Work";
import { Wallet, Wallets } from "./Wallet";
import { FindForm, Reach } from "./Reach";
import { School, Signups } from "./Signups";
import { FindOrder, Order, Refunds } from "./Orders";
import { Featured } from "./Featured";
import { Growth } from "./Growth";
import { Home } from "./Home";
import { BillingEmails } from "./Credits";
import { Invoice, Invoices } from "./Invoices";
import { Months } from "./Months";
import { Payment, Payments } from "./Payments";
import { Subscriptions } from "./Subscriptions";
import { Channels } from "./Channels";
import { Costs } from "./Costs";
import { Templates } from "./Templates";
import { Jobs } from "./Jobs";
import { Services } from "./Services";
import { Stuck } from "./Stuck";
import { Switches } from "./Switches";
import { MyAccount } from "./MyAccount";
import { InsideAsk, InsideItem, InsideList } from "./Inside";
import { LawfulRequest, LawfulRequests } from "./Lawful";
import { MoneyAlarms } from "./MoneyAlarms";
import { Publishers, Reviewers, Status } from "./Pages";
import { Appeals, CustomerReport, GroupSafety, HeldMessage, HeldQueue, PeopleReport, PeopleReports, PeopleSafety, PersonStanding } from "./People";
import { Requests } from "./Requests";
import { Queue, Submission } from "./Review";
import { Staff } from "./Staff";
import { Photos } from "./Photos";
import { Reports, StorefrontReview, StorefrontReviews } from "./Trust";
import { Voice } from "./Voice";

/** The permissions a page can need (engine/ops/roles.go). */
export type Permission =
  | "account.lock"
  | "account.recover"
  | "audit"
  | "audit.money"
  | "billing.manage"
  | "billing.remind"
  | "refund.ask"
  | "refund"
  | "business.inside"
  | "business.suspend"
  | "business.suspend.ask"
  | "business.view"
  | "case.manage"
  | "case.view"
  | "connectors.manage"
  | "connectors.view"
  | "data.requests"
  | "announce"
  | "translate"
  | "templates"
  | "legal"
  | "holidays"
  | "payouts.reads"
  | "app.versions"
  | "partners"
  | "moderation.figures"
  | "website"
  | "growth.view"
  | "featured"
  | "home"
  | "costs.view"
  | "costs.manage"
  | "keys"
  | "health.manage"
  | "health.view"
  | "lawful"
  | "money.alarms"
  | "revenue.view"
  | "signed"
  | "trial.extend"
  | "plan.change"
  | "person.help"
  | "person.view"
  | "limit.raise"
  | "limit.approve"
  | "staff"
  | "status.manage"
  | "status.view"
  | "trust"
  | "wallet.help"
  | "payouts.hold"
  | "account.freeze"
  | "business.close"
  | "wallet.view"
  | "work.help"
  | "work.view";

export interface OpsPage {
  path: string;
  /** Any one of these opens it. */
  needs: readonly [Permission, ...Permission[]];
  element: (me: OpsMe) => ReactElement;
  /** Its place in the menu; a page opened from another has none. */
  menu?: { group: Group; label: string; icon: string };
}

/** The menu's groups, in order. */
export const GROUPS = ["Home", "Support", "Businesses and people", "Trust and safety", "Money", "Platform health", "Growth and content", "Staff and audit"] as const;
export type Group = (typeof GROUPS)[number];

export const PAGES: readonly OpsPage[] = [
  { path: "/ops/home", needs: ["home"], element: () => <Home />, menu: { group: "Home", label: "Home", icon: "dashboard" } },

  { path: "/ops/cases", needs: ["case.view"], element: () => <Cases />, menu: { group: "Support", label: "Cases", icon: "chat" } },
  { path: "/ops/cases/new", needs: ["case.manage"], element: () => <NewCase /> },
  { path: "/ops/cases/:id", needs: ["case.view"], element: () => <Case /> },
  { path: "/ops/orders", needs: ["work.view"], element: () => <FindOrder />, menu: { group: "Support", label: "Find an order", icon: "bag" } },
  { path: "/ops/orders/:reference", needs: ["work.view"], element: () => <Order /> },
  { path: "/ops/runs", needs: ["work.view"], element: () => <FindRun />, menu: { group: "Support", label: "Find a run", icon: "runs" } },
  { path: "/ops/runs/:id", needs: ["work.view"], element: () => <Run /> },
  { path: "/ops/forms", needs: ["work.view"], element: () => <FindForm />, menu: { group: "Support", label: "Find a form", icon: "forms" } },
  { path: "/ops/tenants/:id/reach", needs: ["work.view"], element: () => <Reach /> },
  { path: "/ops/refunds", needs: ["work.view"], element: () => <Refunds />, menu: { group: "Support", label: "Refunds owed", icon: "money" } },

  { path: "/ops/tenants", needs: ["business.view"], element: () => <Businesses />, menu: { group: "Businesses and people", label: "All businesses", icon: "store" } },
  { path: "/ops/tenants/:id", needs: ["business.view"], element: () => <Business /> },
  { path: "/ops/tenants/:id/wallet", needs: ["wallet.view"], element: () => <Wallet /> },
  { path: "/ops/tenants/:id/work", needs: ["work.view"], element: () => <Work /> },
  { path: "/ops/accounts", needs: ["person.view"], element: () => <FindPerson />, menu: { group: "Businesses and people", label: "Find a person", icon: "search" } },
  { path: "/ops/partners", needs: ["partners"], element: () => <Partners />, menu: { group: "Businesses and people", label: "Partners", icon: "connections" } },
  { path: "/ops/partners/:id", needs: ["partners"], element: () => <Partner /> },
  { path: "/ops/signups", needs: ["person.view"], element: () => <Signups />, menu: { group: "Businesses and people", label: "Sign-ups", icon: "plus" } },
  { path: "/ops/tenants/:id/inside", needs: ["business.inside"], element: () => <InsideAsk /> },
  { path: "/ops/tenants/:id/inside/:part", needs: ["business.inside"], element: () => <InsideList /> },
  { path: "/ops/tenants/:id/inside/:part/:item", needs: ["business.inside"], element: () => <InsideItem /> },
  { path: "/ops/tenants/:id/school", needs: ["work.view"], element: () => <School /> },
  { path: "/ops/accounts/:id", needs: ["person.view"], element: () => <Account /> },
  {
    path: "/ops/data-requests",
    needs: ["data.requests"],
    element: () => <DataRequests />,
    menu: { group: "Businesses and people", label: "Data requests", icon: "file" },
  },
  { path: "/ops/data-requests/:id", needs: ["data.requests"], element: () => <DataRequest /> },

  {
    path: "/ops/storefront-reviews",
    needs: ["trust"],
    element: () => <StorefrontReviews />,
    menu: { group: "Trust and safety", label: "Storefront reviews", icon: "storefront" },
  },
  { path: "/ops/storefront-reviews/:id", needs: ["trust"], element: () => <StorefrontReview /> },
  { path: "/ops/reports", needs: ["trust"], element: () => <Reports />, menu: { group: "Trust and safety", label: "Reports", icon: "inbox" } },
  { path: "/ops/apps", needs: ["trust"], element: () => <OpsApps />, menu: { group: "Trust and safety", label: "Business apps", icon: "sparkle" } },
  { path: "/ops/app-listings", needs: ["trust"], element: () => <OpsAppListings />, menu: { group: "Trust and safety", label: "Apps in Discover", icon: "search" } },
  { path: "/ops/photos", needs: ["trust"], element: () => <Photos />, menu: { group: "Trust and safety", label: "Photos", icon: "eye" } },
  {
    path: "/ops/contact-stops",
    needs: ["trust"],
    element: () => <ContactStops />,
    menu: { group: "Trust and safety", label: "Unwanted contact", icon: "mute" },
  },
  { path: "/ops/people", needs: ["trust"], element: () => <PeopleSafety />, menu: { group: "Trust and safety", label: "People safety", icon: "chat" } },
  { path: "/ops/people/reports", needs: ["trust"], element: () => <PeopleReports /> },
  { path: "/ops/people/reports/:id", needs: ["trust"], element: () => <PeopleReport /> },
  { path: "/ops/customer-reports/:id", needs: ["trust"], element: () => <CustomerReport /> },
  { path: "/ops/people/held", needs: ["trust"], element: () => <HeldQueue /> },
  { path: "/ops/people/held/:id", needs: ["trust"], element: () => <HeldMessage /> },
  { path: "/ops/people/persons/:id", needs: ["trust"], element: () => <PersonStanding /> },
  { path: "/ops/people/groups/:id", needs: ["trust"], element: () => <GroupSafety /> },
  { path: "/ops/people/appeals", needs: ["trust"], element: () => <Appeals /> },
  { path: "/ops/moderation-figures", needs: ["moderation.figures"], element: () => <ModerationFigures />, menu: { group: "Trust and safety", label: "Moderation figures", icon: "reports" } },
  { path: "/ops/lawful", needs: ["lawful"], element: () => <LawfulRequests />, menu: { group: "Trust and safety", label: "Lawful requests", icon: "policies" } },
  { path: "/ops/lawful/:id", needs: ["lawful"], element: (me) => <LawfulRequest me={me} /> },
  { path: "/ops/agents", needs: ["trust"], element: () => <Agents />, menu: { group: "Trust and safety", label: "Field agents", icon: "place" } },
  { path: "/ops/catalogue", needs: ["connectors.view"], element: () => <Queue />, menu: { group: "Trust and safety", label: "Connector reviews", icon: "catalogue" } },
  { path: "/ops/catalogue/:id", needs: ["connectors.view"], element: (me) => <Submission me={me} /> },
  {
    path: "/ops/publishers",
    needs: ["connectors.manage"],
    element: () => <Publishers />,
    menu: { group: "Trust and safety", label: "Connector publishers", icon: "connections" },
  },
  {
    path: "/ops/reviewers",
    needs: ["connectors.view"],
    element: (me) => <Reviewers me={me} />,
    menu: { group: "Trust and safety", label: "Connector reviewers", icon: "eye" },
  },

  { path: "/ops/subscriptions", needs: ["revenue.view"], element: () => <Subscriptions />, menu: { group: "Money", label: "Who pays Taskiem", icon: "store" } },
  { path: "/ops/invoices", needs: ["revenue.view"], element: () => <Invoices />, menu: { group: "Money", label: "Taskiem’s invoices", icon: "invoices" } },
  { path: "/ops/invoices/:id", needs: ["revenue.view"], element: () => <Invoice /> },
  { path: "/ops/billing-emails", needs: ["revenue.view"], element: () => <BillingEmails />, menu: { group: "Money", label: "Emails about plans", icon: "mail" } },
  { path: "/ops/payments", needs: ["revenue.view"], element: () => <Payments />, menu: { group: "Money", label: "Payments to Taskiem", icon: "card" } },
  { path: "/ops/payments/:id", needs: ["revenue.view"], element: () => <Payment /> },
  { path: "/ops/months", needs: ["billing.manage"], element: () => <Months />, menu: { group: "Money", label: "Month end and VAT", icon: "calendar" } },
  {
    path: "/ops/money",
    needs: ["money.alarms"],
    element: () => <MoneyAlarms />,
    menu: { group: "Money", label: "Money alarms", icon: "money" },
  },  { path: "/ops/records", needs: ["money.alarms"], element: () => <Records />, menu: { group: "Money", label: "Records check", icon: "check" } },
  { path: "/ops/wallets", needs: ["health.view"], element: () => <Wallets />, menu: { group: "Money", label: "Wallets", icon: "money" } },
  { path: "/ops/bills", needs: ["wallet.view"], element: () => <Bills />, menu: { group: "Money", label: "Airtime and bills", icon: "money" } },
  { path: "/ops/purchases/:id", needs: ["wallet.view"], element: () => <Purchase /> },
  { path: "/ops/rider-pay", needs: ["wallet.view"], element: () => <RiderPay />, menu: { group: "Money", label: "Rider pay", icon: "money" } },

  { path: "/ops/payout-reads", needs: ["payouts.reads"], element: () => <PayoutReads />, menu: { group: "Money", label: "Payouts and terminals", icon: "card" } },
  { path: "/ops/holidays", needs: ["holidays"], element: () => <Holidays />, menu: { group: "Money", label: "Public holidays", icon: "calendar" } },
  { path: "/ops/channels", needs: ["health.view"], element: () => <Channels />, menu: { group: "Platform health", label: "Message channels", icon: "chat" } },
  { path: "/ops/templates", needs: ["health.view"], element: () => <Templates />, menu: { group: "Platform health", label: "Message templates", icon: "templates" } },
  { path: "/ops/app-versions", needs: ["app.versions"], element: () => <AppVersions />, menu: { group: "Platform health", label: "App versions", icon: "phone" } },
  { path: "/ops/stuck", needs: ["health.view"], element: () => <Stuck />, menu: { group: "Platform health", label: "Stuck work", icon: "inbox" } },
  { path: "/ops/services", needs: ["health.view"], element: () => <Services />, menu: { group: "Platform health", label: "Connected services", icon: "connections" } },
  { path: "/ops/jobs", needs: ["health.view"], element: () => <Jobs />, menu: { group: "Platform health", label: "Background jobs", icon: "clock" } },
  { path: "/ops/costs", needs: ["costs.view"], element: () => <Costs />, menu: { group: "Platform health", label: "AI and message cost", icon: "reports" } },
  { path: "/ops/switches", needs: ["health.view"], element: () => <Switches />, menu: { group: "Platform health", label: "Emergency switches", icon: "lock" } },
  { path: "/ops/status", needs: ["status.view"], element: () => <Status />, menu: { group: "Platform health", label: "Status page", icon: "activity" } },

  { path: "/ops/keys", needs: ["keys"], element: () => <Keys />, menu: { group: "Platform health", label: "Leaked API keys", icon: "fingerprint" } },
  { path: "/ops/voice", needs: ["health.view"], element: () => <Voice />, menu: { group: "Platform health", label: "Voice", icon: "mic" } },

  { path: "/ops/growth", needs: ["growth.view"], element: () => <Growth />, menu: { group: "Growth and content", label: "Growth", icon: "reports" } },
  { path: "/ops/announcements", needs: ["announce"], element: () => <Announcements />, menu: { group: "Growth and content", label: "Announcements", icon: "bell" } },
  { path: "/ops/translations", needs: ["translate"], element: () => <Translations />, menu: { group: "Growth and content", label: "Translations", icon: "chat" } },
  { path: "/ops/workflow-templates", needs: ["templates"], element: () => <WorkflowTemplates />, menu: { group: "Growth and content", label: "Ready workflows", icon: "templates" } },
  { path: "/ops/legal", needs: ["legal"], element: () => <Legal />, menu: { group: "Growth and content", label: "Terms and privacy", icon: "note" } },
  { path: "/ops/waiting-list", needs: ["website"], element: () => <WebsiteList key="waiting-list" list="waiting-list" />, menu: { group: "Growth and content", label: "Waiting list", icon: "clock" } },
  { path: "/ops/website-messages", needs: ["website"], element: () => <WebsiteList key="messages" list="messages" />, menu: { group: "Growth and content", label: "Website messages", icon: "mail" } },
  { path: "/ops/featured", needs: ["featured"], element: () => <Featured />, menu: { group: "Growth and content", label: "Featured in Explore", icon: "star" } },

  {
    path: "/ops/requests",
    needs: ["staff", "business.suspend", "business.suspend.ask", "limit.raise", "limit.approve", "data.requests", "money.alarms", "announce", "legal", "app.versions", "partners"],
    element: () => <Requests />,
    menu: { group: "Staff and audit", label: "Requests", icon: "approvals" },
  },
  { path: "/ops/staff", needs: ["staff"], element: (me) => <Staff me={me} />, menu: { group: "Staff and audit", label: "Staff", icon: "members" } },
  { path: "/ops/account", needs: ["signed"], element: (me) => <MyAccount me={me} /> }, // from their name, under the menu
  { path: "/ops/audit", needs: ["audit", "audit.money"], element: () => <Audit />, menu: { group: "Staff and audit", label: "Platform audit", icon: "audit" } },
];

export const opens = (can: readonly string[], p: OpsPage) => p.needs.some((n) => can.includes(n));

/** Where signing in leads: the page they came for (an email's link, or where
 * the session ended) when they may open it, or the start. */
export function landing(from: unknown, can: readonly string[]): string {
  if (typeof from !== "string") return "/ops";
  const path = from.split("?")[0] ?? "";
  return PAGES.some((p) => opens(can, p) && matchPath(p.path, path)) ? from : "/ops";
}

/** The menu for someone with these permissions: no empty group. */
export function menuFor(can: readonly string[]): { group: Group; pages: OpsPage[] }[] {
  return GROUPS.map((group) => ({ group, pages: PAGES.filter((p) => p.menu?.group === group && opens(can, p)) })).filter((g) => g.pages.length > 0);
}
