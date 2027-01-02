// The gate's text test (no-technical-steps, point 2 of G-N; Appendix C):
// the words an owner never sees, checked against every piece of text the
// owner's pages show. Text under Details or Advanced (a <details>, or an
// element marked data-technical), and code (<code>, <pre>), are left out.
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import ts from "typescript";
import { describe, expect, it } from "vitest";

export const GLOSSARY: RegExp[] = [
  /\bJSON\b/,
  /\bschemas?\b/i,
  /wd\/v1/,
  /wd-test/,
  /\bexpressions?\b/i,
  /\bCEL\b/,
  /\bcron\b/i,
  /\bkobo\b/i,
  /\btokens?\b/i,
  /\bwebhooks?\b/i,
  /\bHMAC\b/,
  /\bendpoints?\b/i,
  /\bpayloads?\b/i,
  /\bAPI keys?\b/i,
  /secret_key/,
  /\bstep id\b/i,
  /trigger\.body/,
  /=steps/,
  /\bnull\b/,
  /\bundefined\b/,
  /\/steps\/[0-9a-z_]/,
  /\b(status|HTTP) [1-5]\d\d\b/,
  // Sizes and colours (chat categories Part B): never "variant" to an owner.
  /\bvariants?\b/i,
];

/** The owner's path: the pages of the gate's five tasks. */
const OWNER_FILES = [
  "pages/Start.tsx",
  // The order desk (docs/ecommerce.md).
  "pages/Desk.tsx",
  "lib/desk.ts",
  "pages/DeskAgents.tsx",
  "lib/agents.ts",
  "pages/DeskProfit.tsx",
  "lib/profit.ts",
  "pages/DeskMore.tsx",
  "lib/deskMore.ts",
  // A chat's sales (invoices-and-money-log.md §6.8): the list, a sale and their words.
  "pages/Sales.tsx",
  "lib/sales.ts",
  // Voice (docs/spec/voice.md): the microphone, its line, and its pages.
  "voice.tsx",
  "pages/Voice.tsx",
  "lib/voice.ts",
  // Scores read aloud (voice.md §29): the reading, the check and their words.
  "pages/SchoolReading.tsx",
  "lib/readings.ts",
  // Riders by voice (voice.md §33): a rider's Deliveries and its words.
  "pages/RiderDeliveries.tsx",
  "lib/ridervoice.ts",
  // A business's own app in people's Taskiem chat (business-apps.md).
  "pages/AppMaker.tsx",
  "pages/AppStart.tsx",
  "pages/AppVersions.tsx",
  "pages/AppShare.tsx",
  "pages/AppDiscover.tsx",
  "pages/DiscoverApps.tsx",
  "lib/discoverapps.ts",
  "pages/AppLinkPage.tsx",
  "lib/appmaker.ts",
  "pages/BizAppCard.tsx",
  "pages/YourApps.tsx",
  "lib/bizapps.ts",
  "pages/BizAppRepeat.tsx",
  "pages/BizAppInside.tsx",
  "pages/BizAppPay.tsx",
  "pages/AppPlans.tsx",
  "lib/apprepeat.ts",
  // Pages (decision 0072): the list, a page, the editor and their words.
  "pages/Pages.tsx",
  "pages/PageEditor.tsx",
  "pages/PageEditorParts.tsx",
  "pages/PageEditorG4.tsx",
  "pages/PageEditorG5.tsx",
  "pages/PageStarters.tsx",
  "pages/PageG4.tsx",
  "lib/pages.ts",
  // Your tools (made tools M1): the sheet, its answer, the tool's page,
  // and Use it from chat in the builder.
  "pages/MadeToolSheet.tsx",
  "lib/toolanswer.ts",
  "pages/UseFromChat.tsx",
  "pages/AnswerEditor.tsx",
  "lib/toolbuild.ts",
  "pages/SearchEverywhere.tsx",
  "pages/Saved.tsx",
  "pages/SavedSmart.tsx",
  "lib/saved.ts",
  "pages/Payments.tsx",
  "pages/PaySheet.tsx",
  // Buying airtime, data, electricity and TV (bills-airtime.md).
  "pages/BillBuy.tsx",
  "pages/NetworkMark.tsx",
  "pages/BillCard.tsx",
  "pages/PayDiary.tsx",
  "lib/billbuy.ts",
  // Adding a way to sign in on a new phone (taskiem-for-everyone §5.4).
  "pages/SignInWay.tsx",
  "pages/PhotoRead.tsx",
  "lib/photoAI.ts",
  "pages/AIPhotoReading.tsx",
  "pages/PayChip.tsx",
  "pages/SaveAsSheet.tsx",
  "lib/payments.ts",
  "lib/paymessage.ts",
  "pages/PayBatch.tsx",
  "lib/batches.ts",
  "pages/PayCollect.tsx",
  "lib/paycollect.ts",
  "pages/SavedImport.tsx",
  "lib/savedImport.ts",
  "lib/savedSources.ts",
  // School results (school-results R1 to R5).
  "pages/SchoolResultsSetup.tsx",
  "pages/SchoolResults.tsx",
  "pages/SchoolResultsStudent.tsx",
  "pages/SchoolResultsRecords.tsx",
  "pages/SchoolResultsCheck.tsx",
  "pages/SchoolResultsCards.tsx",
  "pages/SchoolResultsFamilies.tsx",
  "lib/schoolresults.ts",
  "pages/Storefront.tsx",
  "pages/StorefrontForms.tsx",
  "pages/SellForm.tsx",
  "pages/OneProductFront.tsx",
  // Forms left half-filled (forms that sell L3): who left, and the follow-ups.
  "pages/StorefrontLeft.tsx",
  "lib/left.ts",
  // One form's own page, the words for how a form stands, and a new table.
  "pages/FormPage.tsx",
  "lib/formList.ts",
  "pages/NewTable.tsx",
  "pages/StorefrontFronts.tsx",
  "pages/FrontItems.tsx",
  "pages/BookingWeek.tsx",
  "pages/StorefrontBookings.tsx",
  "pages/StorefrontOrders.tsx",
  // Waiting for the customer, above the Orders list.
  "pages/WaitingOrders.tsx",
  "lib/waitingorders.ts",
  // The order queue (busy day, phase 2): a desk's Orders page and its words.
  "pages/OrderQueue.tsx",
  "lib/orderQueue.ts",
  "pages/OrderBoard.tsx",
  "lib/orderBoard.ts",
  "pages/OrderSettings.tsx",
  "pages/PayLater.tsx",
  "lib/orderSettings.ts",
  // Places (busy-day.md, phase 7): Settings › Places, a place, Staff by place.
  "pages/OrderPlaces.tsx",
  "lib/orderPlaces.ts",
  // What is made daily (busy day, phase 5): an item's page, To make today, money to send back.
  "pages/MadeDaily.tsx",
  "lib/madeDaily.ts",
  // A busy day's Taskiem chat (busy day, phase 4): the pinned bar, the day card,
  // and Order notifications under Settings > Notifications.
  "pages/ChatOrderDay.tsx",
  "lib/orderDay.ts",
  "pages/NotificationSettings.tsx",
  "pages/StorefrontRiders.tsx",
  "pages/Dispatch.tsx",
  "pages/StorefrontStock.tsx",
  "pages/StockDaysLeft.tsx",
  "lib/daysleft.ts",
  "pages/StockPurchases.tsx",
  "pages/StockCounts.tsx",
  "pages/StorefrontSuppliers.tsx",
  "pages/TreatLine.tsx",
  "pages/MoneyLabels.tsx",
  "pages/Things.tsx",
  "pages/MoneySpending.tsx",
  "pages/Transactions.tsx",
  "lib/transactions.ts",
  // Money in that is not for an invoice (phase 2): the sheet, What it was, Money in by kind.
  "pages/MoneyIn.tsx",
  "lib/moneyIn.ts",
  "pages/MoneyInSettings.tsx",
  "lib/moneyRecognise.ts",
  // A family's claim beside money someone explained (phase 2 leftovers).
  "pages/SchoolFamily.tsx",
  "lib/schoolFamily.ts",
  "lib/things.ts",
  "lib/treat.ts",
  "pages/Areas.tsx",
  "pages/WayIn.tsx",
  "pages/EmailSignup.tsx",
  "pages/You.tsx",
  // Money on You (personal-money.md phase 4): the Wallet page, both kinds.
  "pages/Wallet.tsx",
  // Cut out of it, and out of Invoices, for the desktop (web-desktop-redesign.md, phase 3).
  "pages/Movements.tsx",
  "pages/InvoicePreview.tsx",
  "lib/youMoney.ts",
  // Pay from my wallet (personal-money.md phase 5).
  "pages/WalletPay.tsx",
  "lib/walletPay.ts",
  "pages/PersonChats.tsx",
  "pages/PersonTools.tsx",
  "pages/AppCards.tsx",
  // An order's card as it is now, on both sides of the chat (busy-day.md phase 6).
  "pages/OrderCard.tsx",
  "lib/orderCard.ts",
  "pages/ChatLinkPage.tsx",
  "pages/Discover.tsx",
  "pages/Ratings.tsx",
  "lib/ratings.ts",
  "pages/DiscoverSettings.tsx",
  "pages/YouOrders.tsx",
  "pages/YouAccount.tsx",
  "pages/YouStanding.tsx",
  "pages/PeopleSearch.tsx",
  "pages/PeopleLive.tsx",
  "pages/PeopleChat.tsx",
  "pages/People.tsx",
  "pages/GroupChat.tsx",
  "pages/Basket.tsx",
  "pages/Groups.tsx",
  "pages/Transparency.tsx",
  "pages/Legal.tsx",
  "pages/CustomerChatSettings.tsx",
  "pages/CustomerCards.tsx",
  "pages/Switch.tsx",
  "pages/ChangeNumber.tsx",
  "pages/StartSomething.tsx",
  "pages/Links.tsx",
  "pages/BusinessProfile.tsx",
  "pages/ChatPush.tsx",
  "pages/PushNotices.tsx",
  "pages/Bills.tsx",
  "pages/PayByTransfer.tsx",
  "lib/paybytransfer.ts",
  "pages/TradeOrders.tsx",
  "pages/Conversation.tsx",
  "pages/TaskiemChat.tsx",
  "pages/CustomerChat.tsx",
  "pages/CustomerOrders.tsx",
  "pages/ChatMoney.tsx",
  // Debtors: the chat's card and its page.
  "pages/ChatOwing.tsx",
  "pages/WhoOwes.tsx",
  "pages/ChatRefCard.tsx",
  "pages/ChatSaleCard.tsx",
  "lib/salecard.ts",
  "pages/Staff.tsx",
  "pages/StaffPerson.tsx",
  "pages/Payroll.tsx",
  "lib/payroll.ts",
  "pages/PayrollSettings.tsx",
  "pages/PayrollTeam.tsx",
  "pages/PayrollAddMiniApp.tsx",
  "lib/payrollteam.ts",
  "pages/PayrollRun.tsx",
  "lib/payrollrun.ts",
  "pages/PayrollSchedules.tsx",
  "lib/payrollreports.ts",
  "pages/Payslip.tsx",
  "lib/payslip.ts",
  "pages/TaskBoard.tsx",
  "pages/Tasks.tsx",
  "pages/ChatToolForms.tsx",
  "pages/ChatTools.tsx",
  "pages/ChatBuyer.tsx",
  "pages/BusinessShop.tsx",
  "pages/Shop.tsx",
  "lib/businessshop.ts",
  "pages/ProductPhotos.tsx",
  "pages/PhotoAdd.tsx",
  "pages/SizesForms.tsx",
  "pages/ChatStaff.tsx",
  "pages/PriceLists.tsx",
  "pages/Mentions.tsx",
  "pages/Statement.tsx",
  "pages/VoiceNote.tsx",
  "pages/Invoices.tsx",
  "pages/ReceiveMoney.tsx",
  "pages/MoneyPayouts.tsx",
  "lib/payouts.ts",
  "pages/StorefrontTrust.tsx",
  "pages/Readiness.tsx",
  "pages/Approvals.tsx",
  "pages/Templates.tsx",
  "pages/AIBuild.tsx",
  "pages/Run.tsx",
  "pages/Account.tsx",
  "pages/PayFingerprint.tsx",
  "pages/Connect.tsx",
  "pages/ChatDoors.tsx",
  "pages/ChatAvailability.tsx",
  "forms/ConnectionPicker.tsx",
  "forms/RolePicker.tsx",
  "forms/SheetChooser.tsx",
  "forms/ProblemLine.tsx",
  "forms/Pickers.tsx",
  "forms/RecipientField.tsx",
  "canvas/PlainPickers.tsx",
  "canvas/StepPanel.tsx",
  "canvas/FormEditor.tsx",
  "pages/Editor.tsx",
  "pages/MergeDialog.tsx",
  "pages/Workflows.tsx",
  "pages/Forms.tsx",
  "pages/StorefrontDomains.tsx",
  "pages/StorefrontEmbedSites.tsx",
  "pages/NewWorkflow.tsx",
  "builder/Canvas.tsx",
  "builder/Picker.tsx",
  "builder/StepWindow.tsx",
  "builder/ContainerSettings.tsx",
  "builder/PhoneSteps.tsx",
  "forms/FieldText.tsx",
];

const SHOWN_ATTRS = new Set(["label", "hint", "placeholder", "title", "aria-label", "description"]);

function technical(el: ts.JsxOpeningLikeElement): boolean {
  const tag = el.tagName.getText();
  if (["details", "code", "pre", "Json", "JsonInput"].includes(tag)) return true;
  return el.attributes.properties.some((a) => ts.isJsxAttribute(a) && a.name.getText() === "data-technical");
}

/** Every piece of text a file's JSX shows, outside Details, Advanced and code. */
export function shownText(file: string, src: string): string[] {
  const sf = ts.createSourceFile(file, src, ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX);
  const out: string[] = [];
  const visit = (n: ts.Node, hidden: boolean) => {
    // What only Advanced shows: `advanced && …`, and `advanced ? … : …`'s first branch.
    if (ts.isBinaryExpression(n) && n.operatorToken.kind === ts.SyntaxKind.AmpersandAmpersandToken && n.left.getText().split("&&").some((c) => c.trim() === "advanced")) {
      visit(n.left, hidden);
      visit(n.right, true);
      return;
    }
    if (ts.isConditionalExpression(n) && /^!?advanced$/.test(n.condition.getText().trim())) {
      const neg = n.condition.getText().trim().startsWith("!");
      visit(n.whenTrue, hidden || !neg);
      visit(n.whenFalse, hidden || neg);
      return;
    }
    if (ts.isJsxElement(n) && technical(n.openingElement)) hidden = true;
    if (ts.isJsxSelfClosingElement(n) && technical(n)) hidden = true;
    if (!hidden) {
      if (ts.isJsxText(n) && n.getText().trim()) out.push(n.getText().trim());
      if ((ts.isStringLiteral(n) || ts.isNoSubstitutionTemplateLiteral(n)) && n.parent) {
        const p = n.parent;
        const inAttr = ts.isJsxAttribute(p) && SHOWN_ATTRS.has(p.name.getText());
        const inJsx = ts.isJsxExpression(p) && !!p.parent && (ts.isJsxElement(p.parent) || ts.isJsxFragment(p.parent));
        const inAttrExpr = ts.isJsxExpression(p) && !!p.parent && ts.isJsxAttribute(p.parent) && SHOWN_ATTRS.has(p.parent.name.getText());
        if (inAttr || inJsx || inAttrExpr) out.push(n.text);
      }
    }
    ts.forEachChild(n, (c) => visit(c, hidden));
  };
  visit(sf, false);
  return out;
}

/** The one exception to "token": a prepaid meter's token, as people and
 * discos say it (bills-airtime.md, Settled with the founder, 5 December
 * 2026; no-technical-steps.md Appendix C): on the bill's card only, in
 * these exact words only. */
const ELECTRICITY_TOKEN: Record<string, string[]> = {
  "pages/BillCard.tsx": ["Token", "Token: type it into the meter"],
};

describe("an owner never sees technical words", () => {
  for (const f of OWNER_FILES) {
    it(f, () => {
      const src = readFileSync(resolve(__dirname, "..", f), "utf8");
      const bad = shownText(f, src).filter((t) => GLOSSARY.some((g) => g.test(t)) && !ELECTRICITY_TOKEN[f]?.includes(t));
      expect(bad).toEqual([]);
    });
  }
});

/** Every string in a file's code (not its comments): a lib file's words
 * are shown as they are returned. */
function allStrings(file: string, src: string): string[] {
  const sf = ts.createSourceFile(file, src, ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX);
  const out: string[] = [];
  const visit = (n: ts.Node) => {
    if (ts.isStringLiteral(n) || ts.isNoSubstitutionTemplateLiteral(n) || ts.isTemplateHead(n) || ts.isTemplateMiddle(n) || ts.isTemplateTail(n)) out.push(n.text);
    if (ts.isJsxText(n) && n.getText().trim()) out.push(n.getText().trim());
    ts.forEachChild(n, visit);
  };
  visit(sf);
  return out;
}

// Paying people (docs/spec/chat-pay-people.md, Tests and checks): "Pay",
// "Send money", "Beneficiary", the words bank apps use; never "payout" or
// "NUBAN" in the Pay sheet, the chip under a message, or their words.
describe("paying people says Pay, never payout", () => {
  const PAY_FILES = ["pages/PaySheet.tsx", "pages/BillBuy.tsx", "pages/BillCard.tsx", "lib/billbuy.ts", "pages/PayChip.tsx", "pages/SaveAsSheet.tsx","pages/Payments.tsx", "lib/payments.ts", "lib/paymessage.ts", "pages/PayBatch.tsx", "lib/batches.ts", "pages/PayCollect.tsx", "lib/paycollect.ts", "pages/StaffPerson.tsx", "lib/team.ts", "pages/Payroll.tsx", "lib/payroll.ts", "pages/PayrollSettings.tsx", "pages/PayrollTeam.tsx", "pages/PayrollAddMiniApp.tsx", "lib/payrollteam.ts", "pages/PayrollRun.tsx", "lib/payrollrun.ts", "pages/PayrollSchedules.tsx", "lib/payrollreports.ts", "pages/Payslip.tsx", "lib/payslip.ts"];
  for (const f of PAY_FILES) {
    it(f, () => {
      const src = readFileSync(resolve(__dirname, "..", f), "utf8");
      const bad = allStrings(f, src).filter((t) => /\bpayouts?\b|\bNUBAN\b/i.test(t));
      expect(bad).toEqual([]);
    });
  }
});

// The desk's figures (ecommerce §10.2): how fast, the average order, the
// extra, the codes and the cash with riders, as the owner reads them; never
// "median", "remittance" or "AOV".
describe("the desk's figures say it plainly", () => {
  it("in the words the pages show", async () => {
    const p = await import("./profit");
    const a = await import("./agents");
    const d = await import("./daysleft");
    const times = { first_call: { minutes: 25, of: 36 }, confirm: { minutes: 80, of: 30 }, delivery: { minutes: 55, of: 12 } };
    const fig = { orders: 54, confirmed: 36, delivered: 31, sales_kobo: 650000, goods_kobo: 0, delivery_kobo: 0, adverts_kobo: 0, commission_kobo: 0, made_kobo: 0, times, average_kobo: 20968, discount_kobo: 130000, rates: { delivery: 0.5 }, extra: { took: 3, of: 12, share: 0.25, added_kobo: 900000 } };
    const row = { ...fig, key: "SAVE10", name: "SAVE10" };
    const step = { key: "a", visits: 120, orders: 14, answered: 12, confirmed: 9, delivered: 6, rates: { ordered: 0.12, confirmation: 0.75, success: 0.43 } };
    const cash = { rider_id: "r", under_day_kobo: 650000, days_kobo: 650000, over_days_kobo: 650000, oldest: "2026-12-18T09:00:00Z", late: true };
    const words = [
      ...p.speedTiles(fig).flatMap((t) => [t.name, t.value, t.of]),
      p.timeWords(fig, "people"),
      p.timeWords(fig, "agents"),
      p.extraWords(fig),
      p.codeLine(row, 30),
      p.firstCallLine(fig),
      p.moneyWords(fig, true, "people"),
      a.cashAgeWords(cash),
      a.lateDaysWords(2),
      a.lateWords(2),
      a.lateDaysProblem("0"),
      // Phase 3 (§10.4): days left, stock lost, repeat buyers.
      ...[p.repeatTile({ ...fig, repeat: { buyers: 1, of: 4, share: 0.25 } })].flatMap((t) => (t ? [t.name, t.value, t.of] : [])),
      p.repeatWords({ ...fig, repeat: { buyers: 1, of: 4, share: 0.25 } }),
      d.daysLeftWords({ days: 3, count: 6 }),
      d.paceWords({ stock_item_id: "i", item: "Hair Growth Oil", count: 6, delivered: 28 }),
      d.lowDaysWords(5),
      d.lowDaysProblem("0"),
      d.heldDaysWords({ stock_item_id: "i", item: "Hair Growth Oil", count: 6, delivered: 28, days: 3 }),
      d.lostWords({ on_way: 1, at_counts: 2, units: 3, value_kobo: 450000 }),
      // Phase 4 (§10.5): from visit to delivered.
      ...p.funnelSteps(step).flatMap((x) => [x.name, x.share, x.of]).filter((x) => x !== ""),
      p.funnelWords(step),
      p.overWords({ ...step, over: true }),
      p.funnelFormName(step),
      p.orderedSide(step),
      p.funnelSourceName({ ...step, key: "~" }),
      p.countedFromWords({ from: "2026-12-20T00:00:00+01:00", to: "2026-12-22T00:00:00+01:00", began: "2026-12-20", total: { ...step, visits: 0, orders: 0 }, forms: [], sources: [] }, "2026-12-16"),
    ];
    expect(words.every((w) => w !== "")).toBe(true);
    const bad = words.filter((t) => GLOSSARY.some((g) => g.test(t)) || /\bmedian\b|\bremittances?\b|\bAOV\b|\bpercentile\b|\bfunnel\b|\bconversion\b|\bsessions?\b|\bpage ?views?\b|\btracking\b/i.test(t));
    expect(bad).toEqual([]);
  });
});
