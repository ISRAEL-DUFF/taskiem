import { expect, test, type Page } from "@playwright/test";
import { axe, describe } from "./a11y";

// "Is this a new number for you?" (docs/spec/taskiem-for-everyone.md §5.4),
// against stand-ins for the server (api/reissued_test.go tests the server):
// yes makes a new account and says so; no asks for a second proof before
// anything opens, or says there is no way to give one; the link that gives
// an account back. Both themes pass axe and fit a phone.

// axe is put into the page as a script (a11y.ts).
test.use({ bypassCSP: true });

const json = (body: unknown, status = 200) => ({ status, contentType: "application/json", body: JSON.stringify(body) });

async function ask(page: Page, scheme: "light" | "dark" = "light") {
  await page.setViewportSize({ width: 360, height: 800 });
  await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
  await page.route("**/v1/auth/phone/start", (r) => r.fulfill(json({ sent_via: "sms", expires_in: 600 }, 202)));
  await page.route("**/v1/auth/phone/verify", (r) => r.fulfill(json({ status: "ask_new", ticket: "t1", expires_in: 900 })));
  await page.goto("/login");
  await page.getByLabel("Your phone number").fill("0803 123 4567");
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByLabel("6-digit code").fill("123456");
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(page.getByRole("heading", { name: "Is this a new number for you?" })).toBeVisible();
}

async function check(page: Page, where: string) {
  const vs = await axe(page);
  expect(vs, describe(where, vs)).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth), where).toBeLessThanOrEqual(360);
}

for (const scheme of ["light", "dark"] as const)
  test(`the question, and it's new to me: a new account on the number, ${scheme} theme`, async ({ page }) => {
    let made: unknown;
    await page.route("**/v1/auth/phone/create", (r) => {
      made = r.request().postDataJSON();
      return r.fulfill(json({ error: "stop here" }, 500));
    });
    await ask(page, scheme);
    await expect(page.getByTestId("ask-new")).toContainText("+234 803 123 4567 is on a Taskiem account that has not been used for a long time.");
    await check(page, `the question (${scheme})`);
    await page.getByRole("button", { name: "Yes, it's new to me" }).click();
    await expect(page.getByText("A new account of your own, on this number.")).toBeVisible();
    await page.getByLabel("Your name").fill("Kemi Bello");
    await page.getByRole("checkbox", { name: "I'm 18 or over" }).check();
    await page.getByTestId("way-in-terms").getByRole("checkbox").check();
    await page.getByRole("button", { name: "Create" }).click();
    await expect.poll(() => made).toEqual({ ticket: "t1", name: "Kemi Bello", adult: true, terms: true, new_to_me: true });
  });

for (const scheme of ["light", "dark"] as const)
  test(`it's still mine, with no way to prove it, ${scheme} theme`, async ({ page }) => {
    await page.route("**/v1/auth/phone/mine", (r) => r.fulfill(json({ status: "no_way", support_email: "help@taskiem.test" })));
    await ask(page, scheme);
    await page.getByRole("button", { name: "No, it's still mine" }).click();
    await expect(page.getByTestId("no-way")).toContainText("Its chats and orders stay hidden until it has one.");
    await expect(page.getByRole("link", { name: "help@taskiem.test" })).toHaveAttribute("href", "mailto:help@taskiem.test");
    await check(page, `no way (${scheme})`);
    await page.getByRole("button", { name: "Back" }).click();
    await expect(page.getByRole("heading", { name: "Is this a new number for you?" })).toBeVisible();
  });

test("it's still mine: a second proof first, asked again after a reload, and the session let go on Not now", async ({ page }) => {
  const calls: string[] = [];
  const held = {
    tenant_id: null, personal: true, held: true, roles: [], permissions: [], businesses: [], auth_method: "phone_held",
    user: { id: "0192e2e0-0000-7000-8000-00000000c001", name: "", email: "", email_placeholder: true, email_verified: false },
    second_proof: { required: true, device_proved: false, ways: { passkey: false, email: true, password: false } },
  };
  let signedIn = false;
  await page.route("**/v1/me/announcement", (r) => r.fulfill({ status: 200, contentType: "application/json", body: "{}" }));
  await page.route("**/v1/me", (r) => (signedIn ? r.fulfill(json(held)) : r.fulfill(json({ error: "authentication required" }, 401))));
  await page.route("**/v1/auth/phone/mine", (r) => {
    signedIn = true;
    return r.fulfill(json({ status: "prove", ways: held.second_proof.ways, personal: true, tenant_id: null, tenants: [] }));
  });
  await page.route("**/v1/auth/logout", (r) => {
    calls.push("logout");
    signedIn = false;
    return r.fulfill({ status: 204 });
  });
  await page.route("**/v1/auth/second-proof/email/start", (r) => r.fulfill(json({ sent_to: "t•••@mail.test", expires_in: 900 }, 202)));
  await ask(page);
  await page.getByRole("button", { name: "No, it's still mine" }).click();
  const proof = page.getByTestId("second-proof");
  await expect(proof).toContainText("Your account has not been used for a long time");
  await check(page, "the proof");
  await page.getByRole("button", { name: "Not now" }).click();
  await expect(proof).toHaveCount(0);
  await expect.poll(() => calls).toEqual(["logout"]);

  await page.getByRole("button", { name: "No, it's still mine" }).click();
  await expect(proof).toBeVisible();
  // A held session opened again: the proofs, whatever the address.
  await page.goto("/you");
  await expect(proof).toContainText("Your account has not been used for a long time");
  await proof.getByRole("button", { name: "Email me a link" }).click();
  await expect(page.getByTestId("proof-link-sent")).toContainText("t•••@mail.test");

  // The email's link, in another tab.
  let token: unknown;
  await page.route("**/v1/auth/second-proof/email/verify", (r) => {
    token = r.request().postDataJSON();
    return r.fulfill(json({ error: "This link has been used." }, 400));
  });
  await page.goto("about:blank");
  await page.goto("/second-proof#token=abc");
  await expect(page.getByTestId("held-link")).toContainText("This link has been used.");
  expect(token).toEqual({ token: "abc" });
  expect(page.url()).not.toContain("abc");
});

for (const scheme of ["light", "dark"] as const)
  test(`an account taken back with the link in the email, ${scheme} theme`, async ({ page }) => {
    await page.setViewportSize({ width: 360, height: 800 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    const sent: unknown[] = [];
    await page.route("**/v1/auth/set-aside/claim", (r) => {
      sent.push(r.request().postDataJSON());
      return sent.length === 1 ? r.fulfill(json({ status: "signed_in", personal: true, tenant_id: null, tenants: [] })) : r.fulfill(json({ error: "used" }, 401));
    });
    await page.goto("/account-back#token=tok1");
    const card = page.getByTestId("account-back");
    await expect(card).toContainText("The phone number on your account now belongs to someone else.");
    expect(page.url()).not.toContain("tok1");
    // Opening the page uses nothing: only the button does.
    expect(sent).toEqual([]);
    await check(page, `take it back (${scheme})`);
    await page.getByRole("button", { name: "Take my account back" }).click();
    await expect(card).toContainText("Add the phone number you use now");
    await expect(page.getByRole("link", { name: "Add your number" })).toHaveAttribute("href", "/you/settings");
    await check(page, `taken back (${scheme})`);
    expect(sent).toEqual([{ token: "tok1" }]);

    await page.goto("about:blank");
    await page.goto("/account-back#token=tok1");
    await page.getByRole("button", { name: "Take my account back" }).click();
    await expect(card).toContainText("This link has been used or has expired.");
  });
