import { expect, test, type Page } from "@playwright/test";
import { chooseMemberPassword } from "./confirm";

// Invitations: the members page lists pending ones and withdraws them; a
// person with an account but no organisation signs in to answer theirs,
// and joins on accepting.

const H = { "X-Taskiem-Request": "1" };

async function signIn(page: Page, email: string) {
  await page.goto("/login?with=email");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
}

/** Makes someone with an account who belongs nowhere, then invites them. */
async function inviteLeaver(page: Page, email: string) {
  const added = await page.request.post("/v1/members", { headers: H, data: { email, roles: ["viewer"] } });
  expect(added.status()).toBe(201);
  chooseMemberPassword(email);
  const { user_id } = (await added.json()) as { user_id: string };
  expect((await page.request.delete(`/v1/members/${user_id}/roles/viewer`, { headers: H })).status()).toBe(204);
  const invited = await page.request.post("/v1/members", { headers: H, data: { email, roles: ["builder"] } });
  expect(invited.status()).toBe(201);
}

test("pending invitations are listed and withdrawn; an invitee with no organisation signs in and joins", async ({ page }) => {
  const stamp = Date.now();
  const bob = `bob-${stamp}@e2e.test`;
  const carol = `carol-${stamp}@e2e.test`;
  await signIn(page, "owner@e2e.test");
  await expect(page.getByRole("heading", { level: 1, name: /^Good (morning|afternoon|evening)/ })).toBeVisible();
  await inviteLeaver(page, bob);
  await inviteLeaver(page, carol);

  await page.goto("/members");
  const pending = page.getByTestId("pending-invitations");
  await expect(pending.getByTestId("invitation").filter({ hasText: bob })).toBeVisible();
  await expect(pending.getByTestId("invitation").filter({ hasText: carol })).toBeVisible();
  page.once("dialog", (d) => void d.accept());
  await pending.getByTestId("invitation").filter({ hasText: carol }).getByRole("button", { name: "Withdraw" }).click();
  await expect(pending.getByTestId("invitation").filter({ hasText: carol })).toHaveCount(0);
  await page.request.post("/v1/auth/logout", { headers: H });
  await page.context().clearCookies();

  // Carol's invitation is gone: with no organisation she signs in to her
  // own side (You), with nothing waiting (taskiem-for-everyone §17).
  await signIn(page, carol);
  await expect(page.getByText("Your chats with businesses and people will show here.")).toBeVisible();
  await expect(page.getByTestId("my-invitations")).toHaveCount(0);
  await page.request.post("/v1/auth/logout", { headers: H });
  await page.context().clearCookies();

  // Bob signs in to his invitations only.
  await signIn(page, bob);
  const mine = page.getByTestId("my-invitations");
  // On their own side (You), the invitations waiting at the top.
  await expect(page.getByText("Your chats with businesses and people will show here.")).toBeVisible();
  await expect(mine.getByTestId("my-invitation").filter({ hasText: "E2E" })).toBeVisible();
  await expect(page.getByRole("navigation", { name: "Main" })).toHaveCount(0);
  expect((await page.request.get("/v1/workflows")).status()).toBe(403);
  await mine.getByRole("button", { name: "Accept" }).click();
  await expect(page.getByRole("heading", { level: 1, name: /^Good (morning|afternoon|evening)/ })).toBeVisible();
  await expect(page.getByRole("navigation", { name: "Main" }).getByText("builder")).toBeVisible();
  expect((await page.request.get("/v1/workflows")).status()).toBe(200);
});
